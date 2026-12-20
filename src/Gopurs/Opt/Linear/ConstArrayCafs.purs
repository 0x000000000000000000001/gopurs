module Gopurs.Opt.Linear.ConstArrayCafs
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), isPureTopLevelConstantExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (anyGoExprChild)

-- | Emit on-demand native typed companions (`Get_<id>___nat`) for same-module
-- | boxed array and record CAFs (`IntArray`, `FloatArray`, `StringArray`,
-- | `BoxTypedSlice`, `BoxRec_*`), and rewrite same-module unboxing and boxed
-- | indexing sites (`Borrow*Array`, `UnboxIntArray`, `TryUnboxTypedSlice`,
-- | `UnboxRec_*`, `ArrayLength`/`ArrayAccess`) to read the native slice or
-- | struct value directly without `sync.Once` or runtime unboxing overhead.

type CafEntry =
  { baseName :: String
  , getterName :: String
  , natSym :: GoSymbol
  , natCall :: GoExpr
  , natType :: GoType
  , elemType :: Maybe GoType
  , inner :: GoExpr
  , wrap :: GoExpr -> GoExpr
  , isPureConst :: Boolean
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr reboxDecls decls =
  let
    ownerTag = "generated/" <> modNameStr
    recordBoxers = collectRecordBoxers reboxDecls
    recordUnboxers = collectRecordUnboxers reboxDecls
    cafs = Map.fromFoldable $ Array.mapMaybe (analyzeCaf modNameStr ownerTag recordBoxers) decls
  in
    if Map.isEmpty cafs then
      decls
    else
      let
        step acc decl = case decl of
          GoFunctionDecl fn ->
            let r = rewriteExpr cafs recordUnboxers acc.used fn.body
            in { used: r.used, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
          GoCachedValue b ->
            let
              selfGetter = "Get_" <> b.identifier.name
              -- Do not rewrite a CAF's own initializer with itself; its own
              -- wrapper is updated below when a non-constant companion is emitted.
              otherCafs = Map.delete selfGetter cafs
              r = rewriteExpr otherCafs recordUnboxers acc.used b.expression
            in
              { used: r.used, out: Array.snoc acc.out (GoCachedValue (b { expression = r.expr })) }
          other ->
            acc { out = Array.snoc acc.out other }

        rewritten = foldl step { used: Set.empty, out: [] } decls
      in
        if Set.isEmpty rewritten.used then
          decls
        else
          let
            -- For non-constant CAFs (e.g. `replicate 25 zeroLane`), delegate the
            -- boxed getter to `wrap (Get_X___nat())` so the initializer executes
            -- at most once. Pure constant literals keep their eager `var` in both.
            patchedOut = map
              (\decl -> case decl of
                GoCachedValue b
                  | Just entry <- Map.lookup ("Get_" <> b.identifier.name) cafs
                  , Set.member entry.getterName rewritten.used
                  , not entry.isPureConst ->
                      GoCachedValue (b { expression = entry.wrap entry.natCall })
                other -> other)
              rewritten.out
            natDecls = Array.mapMaybe
              (\getterName -> do
                entry <- Map.lookup getterName cafs
                pure $ GoCachedValue
                  { identifier: entry.natSym
                  , expression: entry.inner
                  , goType: entry.natType
                  })
              (Array.fromFoldable rewritten.used)
          in
            patchedOut <> natDecls

collectRecordBoxers :: Array GoDecl -> Map String GoType
collectRecordBoxers =
  Map.fromFoldable <<< Array.mapMaybe case _ of
    GoFunctionDecl { name, params: [ Tuple _ recTy@(TypeRecord _) ], result: TypeValue }
      | String.indexOf (Pattern "BoxRec_") name.name == Just 0 ->
          Just (Tuple name.name recTy)
    _ -> Nothing

collectRecordUnboxers :: Array GoDecl -> Map String GoType
collectRecordUnboxers =
  Map.fromFoldable <<< Array.mapMaybe case _ of
    GoFunctionDecl { name, params: [ Tuple _ TypeValue ], result: recTy@(TypeRecord _) }
      | String.indexOf (Pattern "UnboxRec_") name.name == Just 0 ->
          Just (Tuple name.name recTy)
    _ -> Nothing

analyzeCaf :: String -> String -> Map String GoType -> GoDecl -> Maybe (Tuple String CafEntry)
analyzeCaf modNameStr ownerTag recordBoxers = case _ of
  GoCachedValue { identifier, expression, goType: TypeValue }
    | identifier.owner == ownerTag ->
        let
          getterName = "Get_" <> identifier.name
          natName = identifier.name <> "___nat"
          natSym = generated modNameStr natName
          natCall = GoCall (GoRef (SymbolReference (generated modNameStr ("Get_" <> natName)))) []
          mkEntry natType elemType inner wrap =
            if mentionsSymbol getterName inner then Nothing
            else Just $ Tuple getterName
              { baseName: identifier.name
              , getterName
              , natSym
              , natCall
              , natType
              , elemType
              , inner
              , wrap
              , isPureConst: isPureTopLevelConstantExpr inner
              }
        in case expression of
          GoBoxIntArray inner ->
            mkEntry (TypeNativeArray TypeInt64) (Just TypeInt64) inner GoBoxIntArray
          GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ inner ] ->
            mkEntry (TypeNativeArray TypeFloat64) (Just TypeFloat64) inner
              (\e -> GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ e ])
          GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ inner ] ->
            mkEntry (TypeNativeArray TypeString) (Just TypeString) inner
              (\e -> GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ e ])
          GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ inner, boxFn@(GoRef (SymbolReference boxSym)) ]
            | Just recTy <- Map.lookup boxSym.name recordBoxers ->
                mkEntry (TypeNativeArray recTy) (Just recTy) inner
                  (\e -> GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ e, boxFn ])
          GoCall (GoRef (SymbolReference boxSym)) [ inner@(GoRecordDict recTy@(TypeRecord _) _) ]
            | Just expectedTy <- Map.lookup boxSym.name recordBoxers
            , expectedTy == recTy ->
                mkEntry recTy Nothing inner
                  (\e -> GoCall (GoRef (SymbolReference boxSym)) [ e ])
          _ -> Nothing
  _ -> Nothing

mentionsSymbol :: String -> GoExpr -> Boolean
mentionsSymbol target = go
  where
  go = case _ of
    GoRef (SymbolReference sym) -> sym.name == target
    GoRaw { text } -> String.contains (Pattern target) text
    other -> anyGoExprChild go other

matchCafGetterCall :: Map String CafEntry -> GoExpr -> Maybe CafEntry
matchCafGetterCall cafs = case _ of
  GoCall (GoRef (SymbolReference sym)) [] -> Map.lookup sym.name cafs
  _ -> Nothing

matchUnboxArrayIIFE :: Map String CafEntry -> GoExpr -> Maybe CafEntry
matchUnboxArrayIIFE cafs = case _ of
  GoCall (GoFuncBlock [] stmts (TypeNativeArray elemTy)) [] ->
    case Array.index stmts 0, Array.index stmts 1 of
      Just (GoAssign "_ua_src" srcExpr), Just (GoRaw { text })
        | String.indexOf (Pattern "if _ua_typed, _ua_ok := gopurs_runtime.TryUnboxTypedSlice[") text == Just 0 -> do
            entry <- matchCafGetterCall cafs srcExpr
            if entry.elemType == Just elemTy then Just entry else Nothing
      _, _ -> Nothing
  _ -> Nothing

type RewriteRes a = { used :: Set String, expr :: a }

rewriteExpr :: Map String CafEntry -> Map String GoType -> Set String -> GoExpr -> RewriteRes GoExpr
rewriteExpr cafs recordUnboxers used0 expr = case expr of
  GoUnboxIntArray inner
    | Just entry <- matchCafGetterCall cafs inner
    , entry.elemType == Just TypeInt64 ->
        { used: Set.insert entry.getterName used0, expr: entry.natCall }
  GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ inner ]
    | Just entry <- matchCafGetterCall cafs inner
    , entry.elemType == Just TypeInt64 ->
        { used: Set.insert entry.getterName used0, expr: entry.natCall }
  GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ inner ]
    | Just entry <- matchCafGetterCall cafs inner
    , entry.elemType == Just TypeFloat64 ->
        { used: Set.insert entry.getterName used0, expr: entry.natCall }
  GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ inner ]
    | Just entry <- matchCafGetterCall cafs inner
    , entry.elemType == Just TypeString ->
        { used: Set.insert entry.getterName used0, expr: entry.natCall }
  GoCall (GoRef (SymbolReference unboxSym)) [ inner ]
    | Just recTy <- Map.lookup unboxSym.name recordUnboxers
    , Just entry <- matchCafGetterCall cafs inner
    , entry.elemType == Nothing
    , entry.natType == recTy ->
        if entry.isPureConst then
          { used: used0, expr: entry.inner }
        else
          { used: Set.insert entry.getterName used0, expr: entry.natCall }
  _
    | Just entry <- matchUnboxArrayIIFE cafs expr ->
        { used: Set.insert entry.getterName used0, expr: entry.natCall }
  GoBlock stmts ->
    let r = rewriteStmtSeq cafs recordUnboxers used0 stmts
    in { used: r.used, expr: GoBlock r.expr }
  GoFuncBlock ps stmts ret ->
    let r = rewriteStmtSeq cafs recordUnboxers used0 stmts
    in { used: r.used, expr: GoFuncBlock ps r.expr ret }
  GoFuncLit ps stmts ret retTy ->
    let
      rStmts = rewriteStmtSeq cafs recordUnboxers used0 stmts
      rRet = rewriteExpr cafs recordUnboxers rStmts.used ret
    in
      { used: rRet.used, expr: GoFuncLit ps rStmts.expr rRet.expr retTy }
  GoFor lbl stmts ->
    let r = rewriteStmtSeq cafs recordUnboxers used0 stmts
    in { used: r.used, expr: GoFor lbl r.expr }
  GoForRange hdr stmts ->
    let r = rewriteStmtSeq cafs recordUnboxers used0 stmts
    in { used: r.used, expr: GoForRange hdr r.expr }
  GoIfElse cond yes no ->
    let
      rCond = rewriteExpr cafs recordUnboxers used0 cond
      rYes = rewriteStmtSeq cafs recordUnboxers rCond.used yes
      rNo = rewriteStmtSeq cafs recordUnboxers rYes.used no
    in
      { used: rNo.used, expr: GoIfElse rCond.expr rYes.expr rNo.expr }
  other ->
    rewriteChildren cafs recordUnboxers used0 other

rewriteChildren :: Map String CafEntry -> Map String GoType -> Set String -> GoExpr -> RewriteRes GoExpr
rewriteChildren cafs recordUnboxers used0 expr =
  case expr of
    GoCall fn args ->
      let
        rFn = rewriteExpr cafs recordUnboxers used0 fn
        rArgs = rewriteExprArray cafs recordUnboxers rFn.used args
      in { used: rArgs.used, expr: GoCall rFn.expr rArgs.expr }
    GoTypeApply fn tys ->
      let rFn = rewriteExpr cafs recordUnboxers used0 fn
      in { used: rFn.used, expr: GoTypeApply rFn.expr tys }
    GoSelector o f ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoSelector rO.expr f }
    GoReturn e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoReturn rE.expr }
    GoAssign v e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoAssign v rE.expr }
    GoMutate l e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoMutate l rE.expr }
    GoRecordDict ty ps ->
      let rPs = rewriteTupleArray cafs recordUnboxers used0 ps
      in { used: rPs.used, expr: GoRecordDict ty rPs.expr }
    GoRecordUpdateDict o ps ->
      let
        rO = rewriteExpr cafs recordUnboxers used0 o
        rPs = rewriteTupleArray cafs recordUnboxers rO.used ps
      in { used: rPs.used, expr: GoRecordUpdateDict rO.expr rPs.expr }
    GoRecordUpdateNative ty o ps ->
      let
        rO = rewriteExpr cafs recordUnboxers used0 o
        rPs = rewriteTupleArray cafs recordUnboxers rO.used ps
      in { used: rPs.used, expr: GoRecordUpdateNative ty rO.expr rPs.expr }
    GoRecordUpdateStatic o sz us fb ->
      let
        rO = rewriteExpr cafs recordUnboxers used0 o
        rUs = rewriteTupleArray cafs recordUnboxers rO.used us
        rFb = rewriteTupleArray cafs recordUnboxers rUs.used fb
      in { used: rFb.used, expr: GoRecordUpdateStatic rO.expr sz rUs.expr rFb.expr }
    GoIIFE k v b ->
      let
        rV = rewriteExpr cafs recordUnboxers used0 v
        rB = rewriteExpr cafs recordUnboxers rV.used b
      in { used: rB.used, expr: GoIIFE k rV.expr rB.expr }
    GoLetRec bs b ->
      let
        rBs = rewriteTupleArray cafs recordUnboxers used0 bs
        rB = rewriteExpr cafs recordUnboxers rBs.used b
      in { used: rB.used, expr: GoLetRec rBs.expr rB.expr }
    GoRecordAccess o f ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoRecordAccess rO.expr f }
    GoStructAccess o f ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoStructAccess rO.expr f }
    GoRecordFieldAccess o f ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoRecordFieldAccess rO.expr f }
    GoRecordAccessStatic o s i ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoRecordAccessStatic rO.expr s i }
    GoConstructor t s ts args ->
      let rA = rewriteExprArray cafs recordUnboxers used0 args
      in { used: rA.used, expr: GoConstructor t s ts rA.expr }
    GoConstructorDict t args ->
      let rA = rewriteExprArray cafs recordUnboxers used0 args
      in { used: rA.used, expr: GoConstructorDict t rA.expr }
    GoConstructorAccess o s ts i n ->
      let rO = rewriteExpr cafs recordUnboxers used0 o
      in { used: rO.used, expr: GoConstructorAccess rO.expr s ts i n }
    GoBranch arms def ->
      let
        rArms = foldl
          (\acc (Tuple c t) ->
            let
              rC = rewriteExpr cafs recordUnboxers acc.used c
              rT = rewriteExpr cafs recordUnboxers rC.used t
            in { used: rT.used, expr: Array.snoc acc.expr (Tuple rC.expr rT.expr) })
          { used: used0, expr: [] }
          arms
        rDef = rewriteExpr cafs recordUnboxers rArms.used def
      in { used: rDef.used, expr: GoBranch rArms.expr rDef.expr }
    GoBinOp op l r ->
      let
        rL = rewriteExpr cafs recordUnboxers used0 l
        rR = rewriteExpr cafs recordUnboxers rL.used r
      in { used: rR.used, expr: GoBinOp op rL.expr rR.expr }
    GoPrefixOp op e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoPrefixOp op rE.expr }
    GoTypeAssertion e t ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoTypeAssertion rE.expr t }
    GoIndex e i ->
      let
        rE = rewriteExpr cafs recordUnboxers used0 e
        rI = rewriteExpr cafs recordUnboxers rE.used i
      in { used: rI.used, expr: GoIndex rE.expr rI.expr }
    GoBoxStructPointer h e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoBoxStructPointer h rE.expr }
    GoBoxIntArray e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoBoxIntArray rE.expr }
    GoUnboxIntArray e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoUnboxIntArray rE.expr }
    GoFreshFilterArray e ->
      let rE = rewriteExpr cafs recordUnboxers used0 e
      in { used: rE.used, expr: GoFreshFilterArray rE.expr }
    GoStructValue n ts args ->
      let rA = rewriteExprArray cafs recordUnboxers used0 args
      in { used: rA.used, expr: GoStructValue n ts rA.expr }
    leaf -> { used: used0, expr: leaf }

rewriteExprArray :: Map String CafEntry -> Map String GoType -> Set String -> Array GoExpr -> RewriteRes (Array GoExpr)
rewriteExprArray cafs recordUnboxers used0 =
  foldl
    (\acc e ->
      let r = rewriteExpr cafs recordUnboxers acc.used e
      in { used: r.used, expr: Array.snoc acc.expr r.expr })
    { used: used0, expr: [] }

rewriteTupleArray :: forall k. Map String CafEntry -> Map String GoType -> Set String -> Array (Tuple k GoExpr) -> RewriteRes (Array (Tuple k GoExpr))
rewriteTupleArray cafs recordUnboxers used0 =
  foldl
    (\acc (Tuple k e) ->
      let r = rewriteExpr cafs recordUnboxers acc.used e
      in { used: r.used, expr: Array.snoc acc.expr (Tuple k r.expr) })
    { used: used0, expr: [] }

-- Rewrite a statement sequence: first rewrite expressions recursively, then
-- promote boxed `Index.purs` `ArrayLength`/`ArrayAccess` sequences on constant
-- array CAFs into direct native slice indexing (`uint64(idx) < uint64(len(v))`
-- and `v[idx]`).
rewriteStmtSeq :: Map String CafEntry -> Map String GoType -> Set String -> Array GoExpr -> RewriteRes (Array GoExpr)
rewriteStmtSeq cafs recordUnboxers used0 stmts0 =
  let
    rRec = rewriteExprArray cafs recordUnboxers used0 stmts0
  in
    rewriteBoxedIndexStmts cafs recordUnboxers rRec.used rRec.expr

-- Recognize local bindings initialized from a constant array CAF (`arg := Get_X()`
-- and optional alias `val := arg`) whose ONLY uses in the block are discards,
-- `ArrayLength(val)` in a bounds check, and unboxed `ArrayAccess(val, int(idx))`.
rewriteBoxedIndexStmts :: Map String CafEntry -> Map String GoType -> Set String -> Array GoExpr -> RewriteRes (Array GoExpr)
rewriteBoxedIndexStmts cafs recordUnboxers used0 stmts =
  let
    candidates = collectIndexCafBindings cafs stmts
  in
    if Array.null candidates then
      { used: used0, expr: stmts }
    else
      foldl applyCandidate { used: used0, expr: stmts } candidates
  where
  applyCandidate acc cand =
    case rewriteBlockForIndexCand recordUnboxers cand acc.expr of
      Just stmts' -> { used: Set.insert cand.entry.getterName acc.used, expr: stmts' }
      Nothing -> acc

type IndexCafCand =
  { argVar :: String
  , valVar :: Maybe String
  , entry :: CafEntry
  , elemTy :: GoType
  }

collectIndexCafBindings :: Map String CafEntry -> Array GoExpr -> Array IndexCafCand
collectIndexCafBindings cafs stmts =
  Array.mapMaybe inspect (Array.mapWithIndex Tuple stmts)
  where
  inspect (Tuple idx stmt) = case stmt of
    GoAssign argVar rhs
      | Just entry <- matchCafGetterCall cafs rhs
      , Just elemTy <- entry.elemType ->
          let
            mbValVar = findAliasVar argVar (Array.drop (idx + 1) stmts)
          in
            Just { argVar, valVar: mbValVar, entry, elemTy }
    _ -> Nothing

  findAliasVar argVar rest =
    Array.findMap
      (\s -> case s of
        GoAssign v (GoVar src) | src == argVar && v /= argVar -> Just v
        _ -> Nothing)
      rest

-- Fail-closed rewrite of a single `IndexCafCand` across a statement block.
-- Succeeds only if:
--   1. At least one `ArrayAccess` on the target variable is rewritten.
--   2. Every occurrence of `argVar` (and `valVar` if present) in `stmts` is
--      accounted for by init, discard `_ = v`, alias `valVar := argVar`,
--      `ArrayLength` bounds check, or unboxed `ArrayAccess`.
rewriteBlockForIndexCand :: Map String GoType -> IndexCafCand -> Array GoExpr -> Maybe (Array GoExpr)
rewriteBlockForIndexCand recordUnboxers cand stmts =
  let
    readVar = case cand.valVar of
      Just v -> v
      Nothing -> cand.argVar
    allOkAndRewritten = foldl
      (\acc stmt ->
        if not acc.ok then acc
        else case rewriteStmt readVar stmt of
          Nothing -> acc { ok = false }
          Just r -> { ok: true, count: acc.count + r.count, out: Array.snoc acc.out r.stmt })
      { ok: true, count: 0, out: [] }
      stmts
  in
    if allOkAndRewritten.ok && allOkAndRewritten.count > 0 then
      Just allOkAndRewritten.out
    else
      Nothing
  where
  isTracked v = v == cand.argVar || cand.valVar == Just v

  mentionsTracked :: GoExpr -> Boolean
  mentionsTracked = go
    where
    go = case _ of
      GoVar v -> isTracked v
      GoRaw { text } ->
        String.contains (Pattern cand.argVar) text
          || case cand.valVar of
              Just vv -> String.contains (Pattern vv) text
              Nothing -> false
      GoAssign v e -> isTracked v || go e
      GoMutate l e ->
        String.contains (Pattern cand.argVar) l
          || (case cand.valVar of
                Just vv -> String.contains (Pattern vv) l
                Nothing -> false)
          || go e
      GoForRange h ss ->
        String.contains (Pattern cand.argVar) h
          || (case cand.valVar of
                Just vv -> String.contains (Pattern vv) h
                Nothing -> false)
          || Array.any go ss
      other -> anyGoExprChild go other

  rewriteStmt :: String -> GoExpr -> Maybe { count :: Int, stmt :: GoExpr }
  rewriteStmt readVar stmt = case stmt of
    GoAssign v rhs | v == cand.argVar ->
      case matchCafGetterCall (Map.singleton cand.entry.getterName cand.entry) rhs of
        Just _ -> Just { count: 0, stmt: GoAssign v cand.entry.natCall }
        Nothing -> Nothing
    GoAssign v (GoVar src) | cand.valVar == Just v && src == cand.argVar ->
      Just { count: 0, stmt }
    GoMutate "_" (GoVar v) | isTracked v ->
      Just { count: 0, stmt }
    GoIfElse cond yes no | Just newCond <- rewriteBoundsCond readVar cond -> do
      rYes <- rewriteInnerStmts readVar yes
      rNo <- rewriteInnerStmts readVar no
      pure { count: rYes.count + rNo.count, stmt: GoIfElse newCond rYes.stmts rNo.stmts }
    other ->
      if not (mentionsTracked other) then
        Just { count: 0, stmt: other }
      else do
        r <- rewriteInnerExpr readVar other
        if r.count > 0 && not (mentionsTrackedOther readVar r.expr) then
          Just { count: r.count, stmt: r.expr }
        else Nothing

  rewriteInnerStmts :: String -> Array GoExpr -> Maybe { count :: Int, stmts :: Array GoExpr }
  rewriteInnerStmts readVar ss =
    foldl
      (\mAcc s -> do
        acc <- mAcc
        r <- rewriteStmt readVar s
        pure { count: acc.count + r.count, stmts: Array.snoc acc.stmts r.stmt })
      (Just { count: 0, stmts: [] })
      ss

  rewriteBoundsCond :: String -> GoExpr -> Maybe GoExpr
  rewriteBoundsCond readVar = case _ of
    GoBinOp "&&"
      (GoBinOp ">=" idx1 (GoRaw { text: "0" }))
      (GoBinOp "<" idx2 (GoCall (GoVar "int64") [ GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar v ] ]))
      | v == readVar && idx1 == idx2 && not (mentionsTracked idx1) ->
          Just (GoBinOp "<"
            (GoCall (GoVar "uint64") [ idx1 ])
            (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar readVar ] ]))
    _ -> Nothing

  matchUnboxedAccess :: String -> GoExpr -> Maybe GoExpr
  matchUnboxedAccess readVar e = case cand.elemTy, e of
    TypeInt64, GoSelector inner "IntVal" ->
      matchRawAccess readVar inner
    TypeFloat64, GoCall (GoSelector inner "FloatVal") [] ->
      matchRawAccess readVar inner
    TypeString, GoCall (GoSelector inner "StrVal") [] ->
      matchRawAccess readVar inner
    TypeBool, GoBinOp "!=" (GoSelector inner "IntVal") (GoInt 0) ->
      matchRawAccess readVar inner
    TypeRecord _, GoCall (GoRef (SymbolReference unboxSym)) [ inner ]
      | Map.lookup unboxSym.name recordUnboxers == Just cand.elemTy ->
          matchRawAccess readVar inner
    _, _ -> Nothing

  matchRawAccess :: String -> GoExpr -> Maybe GoExpr
  matchRawAccess readVar = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess")
      [ GoVar v, GoCall (GoVar "int") [ idx ] ]
      | v == readVar && not (mentionsTracked idx) ->
          Just (GoIndex (GoVar readVar) idx)
    _ -> Nothing

  -- Rewrite all unboxed `ArrayAccess` subexpressions inside `expr`.
  rewriteInnerExpr :: String -> GoExpr -> Maybe { count :: Int, expr :: GoExpr }
  rewriteInnerExpr readVar = go
    where
    go e = case matchUnboxedAccess readVar e of
      Just replacement -> Just { count: 1, expr: replacement }
      Nothing ->
        if not (mentionsTracked e) then
          Just { count: 0, expr: e }
        else case e of
          GoVar v | isTracked v -> Nothing
          GoRaw _ -> Nothing
          GoCall fn args -> do
            rFn <- go fn
            rArgs <- goArr args
            pure { count: rFn.count + rArgs.count, expr: GoCall rFn.expr rArgs.expr }
          GoSelector o f -> do
            rO <- go o
            pure { count: rO.count, expr: GoSelector rO.expr f }
          GoReturn x -> do
            rX <- go x
            pure { count: rX.count, expr: GoReturn rX.expr }
          GoAssign v x | not (isTracked v) -> do
            rX <- go x
            pure { count: rX.count, expr: GoAssign v rX.expr }
          GoMutate l x
            | not (String.contains (Pattern cand.argVar) l)
            , not (isJust (cand.valVar >>= \vv -> if String.contains (Pattern vv) l then Just unit else Nothing)) -> do
                rX <- go x
                pure { count: rX.count, expr: GoMutate l rX.expr }
          GoBinOp op l r -> do
            rL <- go l
            rR <- go r
            pure { count: rL.count + rR.count, expr: GoBinOp op rL.expr rR.expr }
          GoPrefixOp op x -> do
            rX <- go x
            pure { count: rX.count, expr: GoPrefixOp op rX.expr }
          GoStructValue n ts args -> do
            rA <- goArr args
            pure { count: rA.count, expr: GoStructValue n ts rA.expr }
          GoRecordDict ty ps -> do
            rPs <- goTuples ps
            pure { count: rPs.count, expr: GoRecordDict ty rPs.expr }
          GoConstructor t s ts args -> do
            rA <- goArr args
            pure { count: rA.count, expr: GoConstructor t s ts rA.expr }
          GoBlock ss -> do
            rSs <- rewriteInnerStmts readVar ss
            pure { count: rSs.count, expr: GoBlock rSs.stmts }
          GoIfElse c y n -> do
            rC <- go c
            rY <- rewriteInnerStmts readVar y
            rN <- rewriteInnerStmts readVar n
            pure { count: rC.count + rY.count + rN.count, expr: GoIfElse rC.expr rY.stmts rN.stmts }
          _ -> Nothing

    goArr xs =
      foldl
        (\mAcc x -> do
          acc <- mAcc
          r <- go x
          pure { count: acc.count + r.count, expr: Array.snoc acc.expr r.expr })
        (Just { count: 0, expr: [] })
        xs

    goTuples ps =
      foldl
        (\mAcc (Tuple k x) -> do
          acc <- mAcc
          r <- go x
          pure { count: acc.count + r.count, expr: Array.snoc acc.expr (Tuple k r.expr) })
        (Just { count: 0, expr: [] })
        ps

  -- After rewriting `ArrayAccess` to `GoIndex (GoVar readVar) idx`, verify no
  -- untracked/raw reference to `argVar` or `valVar` remains outside `GoIndex`.
  mentionsTrackedOther :: String -> GoExpr -> Boolean
  mentionsTrackedOther readVar = go
    where
    go = case _ of
      GoIndex (GoVar v) idx | v == readVar -> go idx
      GoVar v -> isTracked v
      GoRaw { text } ->
        String.contains (Pattern cand.argVar) text
          || case cand.valVar of
              Just vv -> String.contains (Pattern vv) text
              Nothing -> false
      other -> anyGoExprChild go other

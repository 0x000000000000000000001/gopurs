module Gopurs.Opt.Fusion.SliceProducerFusion.StackBuf
  ( bodyMutatesVar
  , callsSelf
  , exprMentionsWord
  , isDiscardOf
  , promoteStackBufProducers
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoCode (referencedImports)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, flattenBlocks, isSimpleIdent)

--------------------------------------------------------------------------------
-- Shared Slice / Identifier Helpers
--------------------------------------------------------------------------------

isDiscardOf :: String -> GoExpr -> Boolean
isDiscardOf v = case _ of
  GoMutate "_" (GoVar u) -> u == v
  GoRaw { text } -> String.trim text == ("_ = " <> v)
  _ -> false

callsSelf :: String -> Array GoExpr -> Boolean
callsSelf fnName = Array.any go
  where
  go = case _ of
    GoRef (SymbolReference sym) -> sym.name == fnName
    GoRaw { text } -> String.contains (Pattern fnName) text
    other -> anyGoExprChild go other

bodyMutatesVar :: String -> Array GoExpr -> Boolean
bodyMutatesVar v = Array.any go
  where
  go = case _ of
    GoMutate lhs _ -> lhs == v
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    _ -> false

exprMentionsWord :: String -> GoExpr -> Boolean
exprMentionsWord target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw { text } -> containsIdent target text
    GoForRange h ss -> containsIdent target h || Array.any go ss
    GoAssign v e -> v == target || go e
    GoMutate lhs e -> containsIdent target lhs || go e
    GoFuncBlock ps ss _ -> not (Array.any (\p -> fst p == target) ps) && Array.any go ss
    GoFuncLit ps ss ret _ -> not (Array.any (\p -> fst p == target) ps) && (Array.any go ss || go ret)
    GoIIFE k b bd -> go b || (k /= target && go bd)
    GoLetRec bs bd -> not (Array.any (\b -> fst b == target) bs) && (Array.any (go <<< snd) bs || go bd)
    other -> anyGoExprChild go other

--------------------------------------------------------------------------------
-- Stack-Backed Non-Escaping Slice Producers (`F___gopurs_into`)
--------------------------------------------------------------------------------

type StackBufProducer =
  { name :: String
  , intoSym :: GoSymbol
  , arity :: Int
  , elemTy :: GoType
  , elemTyStr :: String
  , elemImports :: Array String
  , intoDecl :: GoDecl
  }

promoteStackBufProducers :: String -> Array GoDecl -> Array GoDecl
promoteStackBufProducers modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    candidates :: Map String StackBufProducer
    candidates = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          map (Tuple fn.name.name) (analyzeStackBufProducer modNameStr fn)
        _ -> Nothing)
      decls
  in
    if Map.isEmpty candidates then
      decls
    else
      let
        step acc decl = case decl of
          GoFunctionDecl fn ->
            let r = rewriteStackBufExpr candidates acc.used 0 fn.body
            in { used: r.used, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
          GoCachedValue b ->
            let r = rewriteStackBufExpr candidates acc.used 0 b.expression
            in { used: r.used, out: Array.snoc acc.out (GoCachedValue (b { expression = r.expr })) }
          other ->
            acc { out = Array.snoc acc.out other }

        res = foldl step { used: Set.empty, out: [] } decls
        neededDecls = Array.mapMaybe
          (\name -> map _.intoDecl (Map.lookup name candidates))
          (Array.fromFoldable res.used)
      in
        if Array.null neededDecls then decls
        else res.out <> neededDecls

hasGenericParam :: GoType -> Boolean
hasGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeRecord fields -> Array.any (hasGenericParam <<< snd) fields
  TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
  TypePointer inner -> hasGenericParam inner
  TypeNativeArray inner -> hasGenericParam inner
  TypeFunc args ret -> hasGenericParam ret || Array.any hasGenericParam args
  TypeResults results -> Array.any hasGenericParam results
  TypeStructValue _ fields -> Array.any hasGenericParam fields
  _ -> false

isSmallStackElemTy :: GoType -> Boolean
isSmallStackElemTy ty
  | hasGenericParam ty = false
  | otherwise = case ty of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeString -> true
      TypeBool -> true
      TypeUint32 -> true
      TypeValue -> true
      TypeStructPointer _ -> true
      TypePointer _ -> true
      _ -> false

collectTypeImports :: GoType -> Set String -> Set String
collectTypeImports ty acc = case ty of
  TypeValue -> Set.insert "gopurs/output/gopurs_runtime" acc
  TypeStructPointer p -> foldl (flip collectTypeImports) acc p.typeArgs
  TypeRecord fields -> foldl (\a (Tuple _ t) -> collectTypeImports t a) acc fields
  TypeInterface name -> foldl (flip Set.insert) acc (referencedImports name)
  TypePointer inner -> collectTypeImports inner acc
  TypeNativeArray inner -> collectTypeImports inner acc
  TypeFunc args ret -> collectTypeImports ret (foldl (flip collectTypeImports) acc args)
  TypeResults results -> foldl (flip collectTypeImports) acc results
  TypeStructValue _ fields -> foldl (flip collectTypeImports) acc fields
  TypeChurchSum _ slots -> foldl (flip collectTypeImports) acc slots
  _ -> acc

isAppendFnExpr :: GoExpr -> Boolean
isAppendFnExpr = case _ of
  GoVar "append" -> true
  GoSelector (GoVar "gopurs_runtime") "AppendGrow" -> true
  GoSelector (GoVar "gopurs_runtime") "AppendGrow8" -> true
  _ -> false

-- | Match a top-level empty slice initialization for `[]<elemTyStr>`:
-- |   - `GoRaw "var <v> []<T> = []<T>{}"` or `([]<T>)(nil)`
-- |   - `GoAssign <v> (GoRaw "[]<T>{}" | "([]<T>)(nil)")`
-- |   - `GoMutate "var <v> []<T>" (GoRaw "[]<T>{}" | "([]<T>)(nil)")`
matchEmptySliceDecl :: String -> GoExpr -> Maybe { accVar :: String, isVarDecl :: Boolean }
matchEmptySliceDecl elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      sliceTy = "[]" <> elemTyStr
    in do
      rest <- String.stripPrefix (Pattern "var ") t
      let trimmed = String.trim rest
      sp <- String.indexOf (Pattern " ") trimmed
      let accVar = String.take sp trimmed
      if not (isSimpleIdent accVar) then Nothing
      else
        let
          afterName = String.trim (String.drop (sp + 1) trimmed)
          rhs1 = sliceTy <> " = " <> sliceTy <> "{}"
          rhs2 = sliceTy <> " = (" <> sliceTy <> ")(nil)"
        in
          if afterName == rhs1 || afterName == rhs2 then
            Just { accVar, isVarDecl: true }
          else
            Nothing
  GoAssign accVar rhs
    | isSimpleIdent accVar && isExactEmptySlice elemTyStr rhs ->
        Just { accVar, isVarDecl: false }
  GoMutate lhs rhs
    | isExactEmptySlice elemTyStr rhs -> do
        rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
        let trimmed = String.trim rest
        sp <- String.indexOf (Pattern " ") trimmed
        let accVar = String.take sp trimmed
        let tyPart = String.trim (String.drop (sp + 1) trimmed)
        if isSimpleIdent accVar && tyPart == ("[]" <> elemTyStr) then
          Just { accVar, isVarDecl: true }
        else
          Nothing
  _ -> Nothing

isExactEmptySlice :: String -> GoExpr -> Boolean
isExactEmptySlice elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      sliceTy = "[]" <> elemTyStr
    in t == (sliceTy <> "{}") || t == ("(" <> sliceTy <> ")(nil)")
  _ -> false

matchLoopShadowDecl :: String -> String -> GoExpr -> Maybe String
matchLoopShadowDecl accVar elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      suffix = " []" <> elemTyStr <> " = " <> accVar
    in do
      rest <- String.stripPrefix (Pattern "var ") t
      iterVar <- String.stripSuffix (Pattern suffix) rest
      if isSimpleIdent iterVar && iterVar /= accVar then Just iterVar else Nothing
  _ -> Nothing

analyzeStackBufProducer
  :: String
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe StackBufProducer
analyzeStackBufProducer modNameStr fn = case fn.result of
  TypeNativeArray elemTy
    | isSmallStackElemTy elemTy
    , not (Array.any (\p -> fst p == "__gopurs_sbuf") fn.params)
    , not (callsSelf fn.name.name [ fn.body ]) -> do
        let
          elemTyStr = goTypeToStr elemTy
          inits = collectTopLevelSliceInits elemTyStr fn.body
        initInfo <- case inits of
          [ one ] -> Just one
          _ -> Nothing
        let
          shadows = collectLoopShadows initInfo.accVar elemTyStr fn.body
        mbIterVar <- case shadows of
          [] -> Just Nothing
          [ one ] -> Just (Just one)
          _ -> Nothing
        if not (isLinearSliceBody initInfo.accVar mbIterVar elemTyStr fn.body) then
          Nothing
        else
          let
            intoName = fn.name.name <> "___gopurs_into"
            intoSym = generated modNameStr intoName
            elemImports = Array.fromFoldable (collectTypeImports elemTy Set.empty)
            newBody = replaceTopLevelSliceInit initInfo.accVar elemTyStr fn.body
            intoDecl = GoFunctionDecl
              { name: intoSym
              , params: Array.snoc fn.params (Tuple "__gopurs_sbuf" (TypeNativeArray elemTy))
              , result: fn.result
              , body: newBody
              }
          in
            Just
              { name: fn.name.name
              , intoSym
              , arity: Array.length fn.params
              , elemTy
              , elemTyStr
              , elemImports
              , intoDecl
              }
  _ -> Nothing

collectTopLevelSliceInits :: String -> GoExpr -> Array { accVar :: String, isVarDecl :: Boolean }
collectTopLevelSliceInits elemTyStr = go
  where
  go = case _ of
    GoBlock ss -> Array.concatMap go ss
    other -> case matchEmptySliceDecl elemTyStr other of
      Just m -> [ m ]
      Nothing -> []

replaceTopLevelSliceInit :: String -> String -> GoExpr -> GoExpr
replaceTopLevelSliceInit accVar elemTyStr = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (map go ss)
    other -> case matchEmptySliceDecl elemTyStr other of
      Just m | m.accVar == accVar ->
        if m.isVarDecl then
          rawGo ("var " <> accVar <> " []" <> elemTyStr <> " = __gopurs_sbuf")
        else
          GoAssign accVar (GoVar "__gopurs_sbuf")
      _ -> other

collectLoopShadows :: String -> String -> GoExpr -> Array String
collectLoopShadows accVar elemTyStr = Array.nub <<< go
  where
  go = case _ of
    GoBlock ss -> Array.concatMap go ss
    GoFor _ ss -> Array.concatMap go ss
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
    other -> case matchLoopShadowDecl accVar elemTyStr other of
      Just v -> [ v ]
      Nothing -> []

-- | Strict linear ownership verification for `accVar` (and its optional single
-- | TCO loop shadow `mbIterVar`). Guarantees at most one live slice header ever
-- | aliases `__gopurs_sbuf`, and `cap()` / `== nil` are never observed on it.
isLinearSliceBody :: String -> Maybe String -> String -> GoExpr -> Boolean
isLinearSliceBody accVar mbIterVar elemTyStr body =
  let
    tracked = case mbIterVar of
      Just iv -> Set.fromFoldable [ accVar, iv ]
      Nothing -> Set.singleton accVar
    mentionsTracked e = Array.any (\v -> exprMentionsWord v e) (Array.fromFoldable tracked)
    isTrackedVar = case _ of
      GoVar v -> Set.member v tracked
      _ -> false
    isSafeLinearRhs = case _ of
      GoVar v -> Set.member v tracked
      GoCall fn [ GoVar src, elemExpr ] ->
        isAppendFnExpr fn && Set.member src tracked && not (mentionsTracked elemExpr)
      _ -> false

    -- Collect any `__t*` branch-return temp assigned from tracked slice, and
    -- verify those temps are NEVER re-appended (only returned or copied to
    -- another `__t*` temp).
    badTempMutate = collectBadTempUses body
    collectBadTempUses = case _ of
      GoCall fn [ GoVar v, _ ] | isAppendFnExpr fn && String.take 3 v == "__t" -> true
      other -> anyGoExprChild collectBadTempUses other

    checkStmt = case _ of
      s | matchEmptySliceDecl elemTyStr s /= Nothing -> true
      s | matchLoopShadowDecl accVar elemTyStr s /= Nothing -> true
      s | Array.any (\v -> isDiscardOf v s) (Array.fromFoldable tracked) -> true
      GoBlock ss -> Array.all checkStmt ss
      GoFor _ ss -> Array.all checkStmt ss
      GoForRange hdr ss ->
        not (Array.any (\v -> containsIdent v hdr) (Array.fromFoldable tracked))
          && Array.all checkStmt ss
      GoIfElse c y n ->
        checkReadOnlyExpr c && Array.all checkStmt y && Array.all checkStmt n
      GoMutate lhs rhs
        | lhs == accVar -> isSafeLinearRhs rhs || not (mentionsTracked rhs)
        | String.take 3 lhs == "__t" -> isSafeLinearRhs rhs || checkReadOnlyExpr rhs
        | otherwise ->
            not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable tracked))
              && checkReadOnlyExpr rhs
      GoReturn rhs -> isSafeLinearRhs rhs || checkReadOnlyExpr rhs
      GoAssign lhs rhs ->
        not (Set.member lhs tracked) && checkReadOnlyExpr rhs
      other -> checkReadOnlyExpr other

    -- Inside non-mutating expressions, tracked vars may only appear in `len(v)`
    -- or `v[idx]`, never escaping to another variable, closure, or call.
    checkReadOnlyExpr e
      | not (mentionsTracked e) = true
      | otherwise = case e of
          GoCall (GoVar "len") [ arg ] -> isTrackedVar arg
          GoIndex base idx -> isTrackedVar base && not (mentionsTracked idx)
          GoCall fn args -> checkReadOnlyExpr fn && Array.all checkReadOnlyExpr args
          GoBinOp _ l r -> checkReadOnlyExpr l && checkReadOnlyExpr r
          GoPrefixOp _ inner -> checkReadOnlyExpr inner
          GoTypeAssertion inner _ -> checkReadOnlyExpr inner
          GoStructAccess inner _ -> checkReadOnlyExpr inner
          GoSelector inner _ -> checkReadOnlyExpr inner
          GoRecordFieldAccess inner _ -> checkReadOnlyExpr inner
          GoStructValue _ _ args -> Array.all checkReadOnlyExpr args
          GoRecordDict _ ps -> Array.all (checkReadOnlyExpr <<< snd) ps
          GoConstructor _ _ _ args -> Array.all checkReadOnlyExpr args
          GoBoxStructPointer _ inner -> checkReadOnlyExpr inner
          _ -> false
  in
    not badTempMutate && checkStmt body

-- ---- Caller Non-Escape Analysis & Rewriting ----

type StackRewriteRes =
  { used :: Set String
  , nextBuf :: Int
  , expr :: GoExpr
  }

rewriteStackBufExpr :: Map String StackBufProducer -> Set String -> Int -> GoExpr -> StackRewriteRes
rewriteStackBufExpr prods = go
  where
  goMany used bid xs = foldl
    (\acc x ->
      let r = go acc.used acc.nextBuf x
      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc acc.xs r.expr })
    { used, nextBuf: bid, xs: [] }
    xs

  goPairs :: forall k. Set String -> Int -> Array (Tuple k GoExpr) -> { used :: Set String, nextBuf :: Int, xs :: Array (Tuple k GoExpr) }
  goPairs used bid xs = foldl
    (\acc (Tuple k v) ->
      let r = go acc.used acc.nextBuf v
      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc acc.xs (Tuple k r.expr) })
    { used, nextBuf: bid, xs: [] }
    xs

  go :: Set String -> Int -> GoExpr -> StackRewriteRes
  go used bid expr = case expr of
    GoBlock ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBlock r.ss }
    GoFor lbl ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFor lbl r.ss }
    GoForRange hdr ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoForRange hdr r.ss }
    GoIfElse c y n ->
      let
        rc = go used bid c
        ry = rewriteStackStmtList prods rc.used rc.nextBuf y
        rn = rewriteStackStmtList prods ry.used ry.nextBuf n
      in { used: rn.used, nextBuf: rn.nextBuf, expr: GoIfElse rc.expr ry.ss rn.ss }
    GoFuncBlock ps ss rt ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFuncBlock ps r.ss rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = rewriteStackStmtList prods used bid ss
        rr = go rs.used rs.nextBuf ret
      in { used: rr.used, nextBuf: rr.nextBuf, expr: GoFuncLit ps rs.ss rr.expr rt }
    GoCall fn args ->
      let
        rf = go used bid fn
        ra = goMany rf.used rf.nextBuf args
      in { used: ra.used, nextBuf: ra.nextBuf, expr: GoCall rf.expr ra.xs }
    GoTypeApply f tys ->
      let r = go used bid f
      in { used: r.used, nextBuf: r.nextBuf, expr: GoTypeApply r.expr tys }
    GoSelector e f ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoSelector r.expr f }
    GoReturn e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoReturn r.expr }
    GoAssign k e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoMutate k r.expr }
    GoConstructor t s tys args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructor t s tys r.xs }
    GoConstructorDict t args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructorDict t r.xs }
    GoConstructorAccess o s tys i b ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructorAccess r.expr s tys i b }
    GoBoxStructPointer h e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBoxStructPointer h r.expr }
    GoBoxIntArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBoxIntArray r.expr }
    GoUnboxIntArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoUnboxIntArray r.expr }
    GoFreshFilterArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFreshFilterArray r.expr }
    GoStructValue n tys args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoStructValue n tys r.xs }
    GoRecordDict ty ps ->
      let r = goPairs used bid ps
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordDict ty r.xs }
    GoRecordUpdateNative ty o ps ->
      let
        ro = go used bid o
        rp = goPairs ro.used ro.nextBuf ps
      in { used: rp.used, nextBuf: rp.nextBuf, expr: GoRecordUpdateNative ty ro.expr rp.xs }
    GoRecordUpdateDict o ps ->
      let
        ro = go used bid o
        rp = goPairs ro.used ro.nextBuf ps
      in { used: rp.used, nextBuf: rp.nextBuf, expr: GoRecordUpdateDict ro.expr rp.xs }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = go used bid o
        r1 = goPairs ro.used ro.nextBuf u1
        r2 = goPairs r1.used r1.nextBuf u2
      in { used: r2.used, nextBuf: r2.nextBuf, expr: GoRecordUpdateStatic ro.expr sz r1.xs r2.xs }
    GoRecordAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordAccess r.expr f }
    GoStructAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoStructAccess r.expr f }
    GoRecordFieldAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordFieldAccess r.expr f }
    GoRecordAccessStatic o sz i ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordAccessStatic r.expr sz i }
    GoBinOp op l r ->
      let
        rl = go used bid l
        rr = go rl.used rl.nextBuf r
      in { used: rr.used, nextBuf: rr.nextBuf, expr: GoBinOp op rl.expr rr.expr }
    GoPrefixOp op e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoPrefixOp op r.expr }
    GoTypeAssertion e ty ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoTypeAssertion r.expr ty }
    GoIndex e i ->
      let
        re = go used bid e
        ri = go re.used re.nextBuf i
      in { used: ri.used, nextBuf: ri.nextBuf, expr: GoIndex re.expr ri.expr }
    GoIIFE k b bd ->
      let
        rb = go used bid b
        rbd = go rb.used rb.nextBuf bd
      in { used: rbd.used, nextBuf: rbd.nextBuf, expr: GoIIFE k rb.expr rbd.expr }
    GoLetRec bs bd ->
      let
        rbs = goPairs used bid bs
        rbd = go rbs.used rbs.nextBuf bd
      in { used: rbd.used, nextBuf: rbd.nextBuf, expr: GoLetRec rbs.xs rbd.expr }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go acc.used acc.nextBuf c
              rv = go rc.used rc.nextBuf v
            in { used: rv.used, nextBuf: rv.nextBuf, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
          { used, nextBuf: bid, xs: [] }
          bs
        rd = go rbs.used rbs.nextBuf d
      in { used: rd.used, nextBuf: rd.nextBuf, expr: GoBranch rbs.xs rd.expr }
    other ->
      { used, nextBuf: bid, expr: other }

rewriteStackStmtList
  :: Map String StackBufProducer
  -> Set String
  -> Int
  -> Array GoExpr
  -> { used :: Set String, nextBuf :: Int, ss :: Array GoExpr }
rewriteStackStmtList prods initUsed initBid stmts = step 0 initUsed initBid []
  where
  n = Array.length stmts
  step i used bid acc
    | i >= n = { used, nextBuf: bid, ss: acc }
    | otherwise = case Array.index stmts i of
        Nothing -> { used, nextBuf: bid, ss: acc }
        Just s -> case s of
          GoAssign sliceVar (GoCall (GoRef (SymbolReference sym)) callArgs)
            | Just prod <- Map.lookup sym.name prods
            , Array.length callArgs == prod.arity
            , isSliceNonEscaping sliceVar (Array.drop (i + 1) stmts) ->
                let
                  ra = foldl
                    (\a arg ->
                      let r = rewriteStackBufExpr prods a.used a.nextBuf arg
                      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc a.xs r.expr })
                    { used, nextBuf: bid, xs: [] }
                    callArgs
                  bufVar = "__sbuf_" <> show ra.nextBuf
                  declBuf = GoRaw { text: "var " <> bufVar <> " [8]" <> prod.elemTyStr, imports: prod.elemImports }
                  callInto = GoAssign sliceVar
                    (GoCall (GoRef (SymbolReference prod.intoSym)) (Array.snoc ra.xs (rawGo (bufVar <> "[:0]"))))
                in
                  step (i + 1) (Set.insert prod.name ra.used) (ra.nextBuf + 1) (acc <> [ declBuf, callInto ])
          _ ->
            let r = rewriteStackBufExpr prods used bid s
            in step (i + 1) r.used r.nextBuf (Array.snoc acc r.expr)

-- | Conservative non-escape proof for a local slice variable over the remaining
-- | statements of its lexical block. Tracks immutable local alias chains
-- | (e.g. `arrayIndex_arg_N := cols; arrayIndex_value := arrayIndex_arg_N`) and
-- | permits only `len(v)`, `v[idx]`, `for _, e := range v`, `_ = v`, and
-- | zero-arg IIFEs whose return value does not escape any alias.
isSliceNonEscaping :: String -> Array GoExpr -> Boolean
isSliceNonEscaping sliceVar afterStmts =
  checkSeq (Set.singleton sliceVar) afterStmts
  where
  mentionsAny aliases e = Array.any (\v -> exprMentionsWord v e) (Array.fromFoldable aliases)
  rawMentionsAny aliases t = Array.any (\v -> containsIdent v t) (Array.fromFoldable aliases)

  isAliasExpr aliases = case _ of
    GoVar v -> Set.member v aliases
    GoRaw { text } ->
      let t = String.trim text
      in Set.member t aliases
           || case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
                Just inner -> Set.member (String.trim inner) aliases
                Nothing -> false
    _ -> false

  -- Parse `_, elem := range src` or `idx, elem := range src` or `idx := range src`
  parseRangeSrc hdr = case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let src = String.trim rhs
      in if isSimpleIdent src then Just { lhs, src } else Nothing
    _ -> Nothing

  checkSeq aliases ss0 =
    let
      ss = flattenBlocks ss0
      step mbAliases stmt = do
        al <- mbAliases
        case stmt of
          s | Array.any (\v -> isDiscardOf v s) (Array.fromFoldable al) -> Just al
          GoAssign dst (GoVar src)
            | Set.member src al ->
                if bodyMutatesVar dst ss then Nothing
                else Just (Set.insert dst al)
          GoAssign dst rhs
            | Set.member dst al -> Nothing
            | checkSafeExpr al rhs -> Just al
            | otherwise -> Nothing
          GoMutate lhs rhs
            | rawMentionsAny al lhs -> Nothing
            | checkSafeExpr al rhs -> Just al
            | otherwise -> Nothing
          GoIfElse c y n ->
            if checkSafeExpr al c && checkSeq al y && checkSeq al n then Just al else Nothing
          GoFor _ inner ->
            if checkSeq al inner then Just al else Nothing
          GoForRange hdr inner ->
            case parseRangeSrc hdr of
              Just { lhs, src } | Set.member src al ->
                if rawMentionsAny al lhs then Nothing
                else if checkSeq al inner then Just al else Nothing
              _ ->
                if not (rawMentionsAny al hdr) && checkSeq al inner then Just al else Nothing
          GoReturn rhs ->
            if checkSafeExpr al rhs then Just al else Nothing
          other ->
            if checkSafeExpr al other then Just al else Nothing
    in
      case foldl step (Just aliases) ss of
        Just _ -> true
        Nothing -> false

  checkSafeExpr aliases e
    | not (mentionsAny aliases e) = true
    | otherwise = case e of
        GoCall (GoVar "len") [ arg ] -> isAliasExpr aliases arg
        GoIndex base idx -> isAliasExpr aliases base && checkSafeExpr aliases idx
        -- Zero-arg IIFE (e.g. `ArrayIntrinsics.Index.emitSafeIndex`)
        GoCall (GoFuncBlock [] iifeStmts _) [] -> checkSeq aliases iifeStmts
        GoCall (GoFuncLit [] iifeStmts ret _) [] -> checkSeq aliases (Array.snoc iifeStmts (GoReturn ret))
        GoCall fn args -> checkSafeExpr aliases fn && Array.all (checkSafeExpr aliases) args
        GoBinOp _ l r -> checkSafeExpr aliases l && checkSafeExpr aliases r
        GoPrefixOp _ inner -> checkSafeExpr aliases inner
        GoTypeAssertion inner _ -> checkSafeExpr aliases inner
        GoStructAccess inner _ -> checkSafeExpr aliases inner
        GoSelector inner _ -> checkSafeExpr aliases inner
        GoRecordFieldAccess inner _ -> checkSafeExpr aliases inner
        GoStructValue _ _ args -> Array.all (checkSafeExpr aliases) args
        GoRecordDict _ ps -> Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateNative _ o ps -> checkSafeExpr aliases o && Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateDict o ps -> checkSafeExpr aliases o && Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateStatic o _ u1 u2 ->
          checkSafeExpr aliases o
            && Array.all (checkSafeExpr aliases <<< snd) u1
            && Array.all (checkSafeExpr aliases <<< snd) u2
        GoConstructor _ _ _ args -> Array.all (checkSafeExpr aliases) args
        GoConstructorDict _ args -> Array.all (checkSafeExpr aliases) args
        GoConstructorAccess o _ _ _ _ -> checkSafeExpr aliases o
        GoBoxStructPointer _ inner -> checkSafeExpr aliases inner
        GoBoxIntArray inner -> checkSafeExpr aliases inner
        GoUnboxIntArray inner -> checkSafeExpr aliases inner
        GoFreshFilterArray inner -> checkSafeExpr aliases inner
        GoRecordAccess o _ -> checkSafeExpr aliases o
        GoRecordAccessStatic o _ _ -> checkSafeExpr aliases o
        _ -> false

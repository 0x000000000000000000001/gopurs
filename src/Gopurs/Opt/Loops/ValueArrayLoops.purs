module Gopurs.Opt.Loops.ValueArrayLoops
  ( optimizeDecls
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Printer (printGoExpr)

-- | Eliminate caller-side `[]int64` (`BorrowIntArray`/`UnboxIntArray`) and
-- | `[]GRec` (`make([]GRec, len(arr))`) heap copies when a same-module function
-- | only consumes an `Array Int` or scalar-record `Array { ... }` parameter via
-- | read-only `for ... := range` traversal.
-- |
-- | Emits a lightweight `___gopurs_valarr_*` entry dispatcher taking
-- | `gopurs_runtime.Value` directly and calling single-loop top-level helpers
-- | (`_i32`/`_val` or `_r2i32`/`_rec`/`_fb`), preserving each helper's Go
-- | inlining budget and keeping the original native `[]T` function ABI intact.

data ElemKind
  = ElemInt64
  | ElemRecord (Array (Tuple String GoType))

derive instance eqElemKind :: Eq ElemKind

type EligibleParam =
  { index :: Int
  , name :: String
  , kind :: ElemKind
  , aliases :: Set String
  }

type TargetInfo =
  { origName :: String
  , sym :: GoSymbol
  , arity :: Int
  , eligibleParams :: Map Int EligibleParam
  }

type CompanionSpec =
  { compName :: String
  , origName :: String
  , paramIdx :: Int
  , fallback :: Maybe GoExpr -- Just fallbackUnboxExpr (using `_ua_v`) for ElemRecord, Nothing for ElemInt64
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    targets :: Map String TargetInfo
    targets = Map.fromFoldable $ Array.mapMaybe (analyzeTarget ownerTag) decls
  in
    if Map.isEmpty targets then decls
    else
      let
        rewritten = foldl
          (\acc decl ->
            let r = rewriteDecl targets decl
            in { decls: Array.snoc acc.decls r.decl
               , companions: Map.union acc.companions r.companions
               })
          { decls: [], companions: Map.empty }
          decls
      in
        if Map.isEmpty rewritten.companions then decls
        else
          Array.concatMap (emitDeclWithCompanions targets rewritten.companions) rewritten.decls

-- ============================================================================
-- 1. Target analysis: prove an Array parameter is strictly read-only ranged
-- ============================================================================

analyzeTarget :: String -> GoDecl -> Maybe (Tuple String TargetInfo)
analyzeTarget ownerTag = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag
    , not (String.contains (Pattern "___gopurs_valarr") fn.name.name) ->
        let
          elig = Array.mapMaybe
            (\(Tuple idx (Tuple pName pTy)) -> do
              kind <- eligibleElemKind pTy
              aliases <- proveReadOnlyRanged pName fn.body
              Just (Tuple idx { index: idx, name: pName, kind, aliases }))
            (Array.mapWithIndex Tuple fn.params)
        in
          if Array.null elig then Nothing
          else Just $ Tuple fn.name.name
            { origName: fn.name.name
            , sym: fn.name
            , arity: Array.length fn.params
            , eligibleParams: Map.fromFoldable elig
            }
  _ -> Nothing

eligibleElemKind :: GoType -> Maybe ElemKind
eligibleElemKind = case _ of
  TypeNativeArray TypeInt64 -> Just ElemInt64
  TypeNativeArray (TypeRecord fields)
    | size <- Array.length fields
    , size >= 1 && size <= 5
    , keys <- map fst fields
    , Array.length (Array.nub keys) == size
    , Array.all (isScalarRecordField <<< snd) fields ->
        Just (ElemRecord fields)
  _ -> Nothing

isScalarRecordField :: GoType -> Boolean
isScalarRecordField = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  TypeValue -> true
  _ -> false

proveReadOnlyRanged :: String -> GoExpr -> Maybe (Set String)
proveReadOnlyRanged paramName body =
  let
    aliases = collectAliases (Set.singleton paramName) body
    check = verifyExpr aliases body
  in
    if check.ok && check.rangeCount >= 1 then Just aliases else Nothing

collectAliases :: Set String -> GoExpr -> Set String
collectAliases initial root = go initial
  where
  go cur =
    let next = scanExpr cur root
    in if Set.size next == Set.size cur then cur else go next

  scanStmts cur = foldl scanExpr cur
  scanExpr cur = case _ of
    GoAssign lhs (GoVar rhs) | Set.member rhs cur && lhs /= "_" -> Set.insert lhs cur
    GoBlock stmts -> scanStmts cur stmts
    GoFuncBlock _ stmts _ -> scanStmts cur stmts
    GoFuncLit _ stmts ret _ -> scanExpr (scanStmts cur stmts) ret
    GoIfElse c t f -> scanStmts (scanStmts (scanExpr cur c) t) f
    GoFor _ stmts -> scanStmts cur stmts
    GoForRange _ stmts -> scanStmts cur stmts
    GoCall fn args -> foldl scanExpr (scanExpr cur fn) args
    GoReturn e -> scanExpr cur e
    GoAssign _ e -> scanExpr cur e
    GoMutate _ e -> scanExpr cur e
    GoBinOp _ l r -> scanExpr (scanExpr cur l) r
    GoPrefixOp _ e -> scanExpr cur e
    GoSelector e _ -> scanExpr cur e
    GoIndex e i -> scanExpr (scanExpr cur e) i
    GoTypeAssertion e _ -> scanExpr cur e
    GoBoxStructPointer _ e -> scanExpr cur e
    GoBoxIntArray e -> scanExpr cur e
    GoUnboxIntArray e -> scanExpr cur e
    GoFreshFilterArray e -> scanExpr cur e
    GoStructValue _ _ args -> foldl scanExpr cur args
    GoConstructor _ _ _ args -> foldl scanExpr cur args
    GoConstructorDict _ args -> foldl scanExpr cur args
    GoConstructorAccess e _ _ _ _ -> scanExpr cur e
    GoRecordDict _ props -> foldl (\a (Tuple _ v) -> scanExpr a v) cur props
    GoRecordUpdateDict o props -> foldl (\a (Tuple _ v) -> scanExpr a v) (scanExpr cur o) props
    GoRecordUpdateNative _ o props -> foldl (\a (Tuple _ v) -> scanExpr a v) (scanExpr cur o) props
    GoRecordUpdateStatic o _ u fb ->
      foldl (\a (Tuple _ v) -> scanExpr a v)
        (foldl (\a (Tuple _ v) -> scanExpr a v) (scanExpr cur o) u)
        fb
    GoRecordAccess o _ -> scanExpr cur o
    GoStructAccess o _ -> scanExpr cur o
    GoRecordFieldAccess o _ -> scanExpr cur o
    GoRecordAccessStatic o _ _ -> scanExpr cur o
    GoIIFE _ v b -> scanExpr (scanExpr cur v) b
    GoLetRec binds b -> scanExpr (foldl (\a (Tuple _ v) -> scanExpr a v) cur binds) b
    GoBranch bs d -> scanExpr (foldl (\a (Tuple c v) -> scanExpr (scanExpr a c) v) cur bs) d
    GoTypeApply e _ -> scanExpr cur e
    _ -> cur

type VerifyRes = { ok :: Boolean, rangeCount :: Int }

vOk :: VerifyRes
vOk = { ok: true, rangeCount: 0 }

vFail :: VerifyRes
vFail = { ok: false, rangeCount: 0 }

vMerge :: VerifyRes -> VerifyRes -> VerifyRes
vMerge a b = { ok: a.ok && b.ok, rangeCount: a.rangeCount + b.rangeCount }

vAll :: Array VerifyRes -> VerifyRes
vAll = foldl vMerge vOk

parseRangeHeader :: String -> Maybe { idxVar :: String, elemVar :: String, srcVar :: String }
parseRangeHeader hdr =
  case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let src = String.trim rhs
      in case String.split (Pattern ",") lhs of
        [ a, b ] ->
          let idxV = String.trim a
              elV = String.trim b
          in if isSimpleIdent src && (idxV == "_" || isSimpleIdent idxV) && (elV == "_" || isSimpleIdent elV) then
               Just { idxVar: idxV, elemVar: elV, srcVar: src }
             else Nothing
        _ -> Nothing
    _ -> Nothing

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  not (String.null s)
    && not (String.contains (Pattern " ") s)
    && not (String.contains (Pattern ".") s)
    && not (String.contains (Pattern "(") s)
    && not (String.contains (Pattern "[") s)

verifyExpr :: Set String -> GoExpr -> VerifyRes
verifyExpr aliases = go
  where
  inAliases name = Set.member name aliases
  many xs = vAll (map go xs)
  noMentionInRaw text =
    not (Array.any (\a -> rawMentionsIdent a text) (Array.fromFoldable aliases))

  go = case _ of
    GoVar v -> if inAliases v then vFail else vOk
    GoRef (LocalReference v) -> if inAliases v then vFail else vOk
    GoRef _ -> vOk
    GoString _ -> vOk
    GoInt _ -> vOk
    GoContinue _ -> vOk
    GoRaw { text } ->
      let tr = String.trim text
      in if Array.any (\a -> tr == "_ = " <> a) (Array.fromFoldable aliases) then vOk
         else if noMentionInRaw text then vOk
         else vFail
    GoAssign lhs (GoVar rhs) | inAliases lhs && inAliases rhs -> vOk
    GoAssign lhs rhs ->
      if inAliases lhs then vFail else go rhs
    GoMutate "_" (GoVar rhs) | inAliases rhs -> vOk
    GoMutate lhs rhs ->
      if Array.any (\a -> rawMentionsIdent a lhs) (Array.fromFoldable aliases) then vFail
      else go rhs
    GoForRange hdr stmts ->
      case parseRangeHeader hdr of
        Just r | inAliases r.srcVar ->
          if inAliases r.idxVar || inAliases r.elemVar then vFail
          else
            let inner = many stmts
            in if inner.ok && inner.rangeCount == 0 then { ok: true, rangeCount: 1 } else vFail
        _ ->
          if noMentionInRaw hdr then many stmts else vFail
    GoBlock stmts -> many stmts
    GoFor _ stmts -> many stmts
    GoIfElse c t f -> vMerge (go c) (vMerge (many t) (many f))
    GoReturn e -> go e
    GoFuncBlock params stmts _ ->
      if Array.any (\(Tuple p _) -> inAliases p) params then vFail
      else many stmts
    GoFuncLit params stmts ret _ ->
      if Array.any (\(Tuple p _) -> inAliases p) params then vFail
      else vMerge (many stmts) (go ret)
    GoCall fn args -> vMerge (go fn) (many args)
    GoTypeApply fn _ -> go fn
    GoSelector o _ -> go o
    GoBinOp _ l r -> vMerge (go l) (go r)
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> vMerge (go e) (go i)
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> many args
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess o _ _ _ _ -> go o
    GoRecordDict _ props -> many (map snd props)
    GoRecordUpdateDict o props -> vMerge (go o) (many (map snd props))
    GoRecordUpdateNative _ o props -> vMerge (go o) (many (map snd props))
    GoRecordUpdateStatic o _ u fb -> vMerge (go o) (vMerge (many (map snd u)) (many (map snd fb)))
    GoRecordAccess o _ -> go o
    GoStructAccess o _ -> go o
    GoRecordFieldAccess o _ -> go o
    GoRecordAccessStatic o _ _ -> go o
    GoIIFE k v b -> if inAliases k then vFail else vMerge (go v) (go b)
    GoLetRec binds b ->
      if Array.any (\(Tuple k _) -> inAliases k) binds then vFail
      else vMerge (many (map snd binds)) (go b)
    GoBranch bs d ->
      vMerge (vAll (map (\(Tuple c v) -> vMerge (go c) (go v)) bs)) (go d)

rawMentionsIdent :: String -> String -> Boolean
rawMentionsIdent ident text =
  if not (String.contains (Pattern ident) text) then false
  else checkFrom 0
  where
  identLen = String.length ident
  textLen = String.length text
  isIdentChar c =
    (c >= "a" && c <= "z") || (c >= "A" && c <= "Z") || (c >= "0" && c <= "9") || c == "_"
  checkFrom pos =
    case String.indexOf' (Pattern ident) pos text of
      Nothing -> false
      Just idx ->
        let
          leftOk = idx == 0 || not (isIdentChar (String.take 1 (String.drop (idx - 1) text)))
          afterIdx = idx + identLen
          rightOk = afterIdx >= textLen || not (isIdentChar (String.take 1 (String.drop afterIdx text)))
        in
          if leftOk && rightOk then true
          else checkFrom (idx + 1)

-- ============================================================================
-- 2. Call-site rewriting: specialize one Value-boxed array argument per call
-- ============================================================================

matchValueArrayArg :: ElemKind -> GoExpr -> Maybe { valueExpr :: GoExpr, fallback :: Maybe GoExpr }
matchValueArrayArg kind expr = case kind, expr of
  ElemInt64, GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ valExpr ]
    | fnName == "BorrowIntArray" || fnName == "UnboxIntArray" ->
        Just { valueExpr: valExpr, fallback: Nothing }
  ElemInt64, GoUnboxIntArray valExpr ->
    Just { valueExpr: valExpr, fallback: Nothing }
  ElemRecord fields,
    GoCall
      (GoFuncBlock []
        [ GoAssign "_ua_src" valExpr
        , GoAssign "_ua_arr" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_ua_src" ])
        , GoRaw _
        , GoForRange "_ua_i, _ua_v := range _ua_arr" [ GoMutate "_ua_out[_ua_i]" fallbackCoerce ]
        , GoReturn (GoVar "_ua_out")
        ]
        (TypeNativeArray (TypeRecord fields')))
      []
    | fields == fields' ->
        Just { valueExpr: valExpr, fallback: Just fallbackCoerce }
  _, _ -> Nothing

type RewriteAcc =
  { expr :: GoExpr
  , companions :: Map String CompanionSpec
  }

rewriteDecl :: Map String TargetInfo -> GoDecl -> { decl :: GoDecl, companions :: Map String CompanionSpec }
rewriteDecl targets = case _ of
  GoFunctionDecl fn ->
    let r = rewriteExpr targets fn.body
    in { decl: GoFunctionDecl (fn { body = r.expr }), companions: r.companions }
  GoCachedValue binding ->
    let r = rewriteExpr targets binding.expression
    in { decl: GoCachedValue (binding { expression = r.expr }), companions: r.companions }
  GoInitDecl sym expr ->
    let r = rewriteExpr targets expr
    in { decl: GoInitDecl sym r.expr, companions: r.companions }
  other ->
    { decl: other, companions: Map.empty }

rewriteExpr :: Map String TargetInfo -> GoExpr -> RewriteAcc
rewriteExpr targets = go
  where
  goList :: Array GoExpr -> { exprs :: Array GoExpr, companions :: Map String CompanionSpec }
  goList = foldl
    (\acc e ->
      let r = go e
      in { exprs: Array.snoc acc.exprs r.expr, companions: Map.union acc.companions r.companions })
    { exprs: [], companions: Map.empty }

  goProps :: forall k. Array (Tuple k GoExpr) -> { props :: Array (Tuple k GoExpr), companions :: Map String CompanionSpec }
  goProps = foldl
    (\acc (Tuple k v) ->
      let r = go v
      in { props: Array.snoc acc.props (Tuple k r.expr), companions: Map.union acc.companions r.companions })
    { props: [], companions: Map.empty }

  go = case _ of
    GoCall (GoRef (SymbolReference sym)) args
      | Just target <- Map.lookup sym.name targets
      , Array.length args == target.arity ->
          let
            firstMatch = Array.findMap
              (\(Tuple idx arg) -> do
                ep <- Map.lookup idx target.eligibleParams
                hit <- matchValueArrayArg ep.kind arg
                Just { idx, valueExpr: hit.valueExpr, fallback: hit.fallback })
              (Array.mapWithIndex Tuple args)
          in
            case firstMatch of
              Nothing ->
                let ra = goList args
                in { expr: GoCall (GoRef (SymbolReference sym)) ra.exprs, companions: ra.companions }
              Just hit ->
                let
                  compName = sym.name <> "___gopurs_valarr_" <> show hit.idx
                  compSym = sym { name = compName }
                  newArgs = Array.mapWithIndex (\i a -> if i == hit.idx then hit.valueExpr else a) args
                  ra = goList newArgs
                  spec = { compName, origName: sym.name, paramIdx: hit.idx, fallback: hit.fallback }
                in
                  { expr: GoCall (GoRef (SymbolReference compSym)) ra.exprs
                  , companions: Map.insert compName spec ra.companions
                  }
    GoCall fn args ->
      let rf = go fn
          ra = goList args
      in { expr: GoCall rf.expr ra.exprs, companions: Map.union rf.companions ra.companions }
    GoBlock stmts ->
      let rs = goList stmts
      in { expr: GoBlock rs.exprs, companions: rs.companions }
    GoReturn e ->
      let r = go e
      in { expr: GoReturn r.expr, companions: r.companions }
    GoAssign v e ->
      let r = go e
      in { expr: GoAssign v r.expr, companions: r.companions }
    GoMutate lhs e ->
      let r = go e
      in { expr: GoMutate lhs r.expr, companions: r.companions }
    GoIfElse c t f ->
      let rc = go c
          rt = goList t
          rf = goList f
      in { expr: GoIfElse rc.expr rt.exprs rf.exprs
         , companions: Map.union rc.companions (Map.union rt.companions rf.companions) }
    GoFor lbl stmts ->
      let rs = goList stmts
      in { expr: GoFor lbl rs.exprs, companions: rs.companions }
    GoForRange hdr stmts ->
      let rs = goList stmts
      in { expr: GoForRange hdr rs.exprs, companions: rs.companions }
    GoFuncBlock params stmts retTy ->
      let rs = goList stmts
      in { expr: GoFuncBlock params rs.exprs retTy, companions: rs.companions }
    GoFuncLit params stmts ret retTy ->
      let rs = goList stmts
          rr = go ret
      in { expr: GoFuncLit params rs.exprs rr.expr retTy, companions: Map.union rs.companions rr.companions }
    GoBinOp op l r ->
      let rl = go l
          rr = go r
      in { expr: GoBinOp op rl.expr rr.expr, companions: Map.union rl.companions rr.companions }
    GoPrefixOp op e ->
      let r = go e
      in { expr: GoPrefixOp op r.expr, companions: r.companions }
    GoSelector o f ->
      let r = go o
      in { expr: GoSelector r.expr f, companions: r.companions }
    GoIndex e i ->
      let re = go e
          ri = go i
      in { expr: GoIndex re.expr ri.expr, companions: Map.union re.companions ri.companions }
    GoTypeApply fn ts ->
      let r = go fn
      in { expr: GoTypeApply r.expr ts, companions: r.companions }
    GoTypeAssertion e ty ->
      let r = go e
      in { expr: GoTypeAssertion r.expr ty, companions: r.companions }
    GoBoxStructPointer tag e ->
      let r = go e
      in { expr: GoBoxStructPointer tag r.expr, companions: r.companions }
    GoBoxIntArray e ->
      let r = go e
      in { expr: GoBoxIntArray r.expr, companions: r.companions }
    GoUnboxIntArray e ->
      let r = go e
      in { expr: GoUnboxIntArray r.expr, companions: r.companions }
    GoFreshFilterArray e ->
      let r = go e
      in { expr: GoFreshFilterArray r.expr, companions: r.companions }
    GoStructValue n ts args ->
      let ra = goList args
      in { expr: GoStructValue n ts ra.exprs, companions: ra.companions }
    GoConstructor tag sym ts args ->
      let ra = goList args
      in { expr: GoConstructor tag sym ts ra.exprs, companions: ra.companions }
    GoConstructorDict tag args ->
      let ra = goList args
      in { expr: GoConstructorDict tag ra.exprs, companions: ra.companions }
    GoConstructorAccess o sym ts idx b ->
      let r = go o
      in { expr: GoConstructorAccess r.expr sym ts idx b, companions: r.companions }
    GoRecordDict ty props ->
      let rp = goProps props
      in { expr: GoRecordDict ty rp.props, companions: rp.companions }
    GoRecordUpdateDict o props ->
      let ro = go o
          rp = goProps props
      in { expr: GoRecordUpdateDict ro.expr rp.props, companions: Map.union ro.companions rp.companions }
    GoRecordUpdateNative ty o props ->
      let ro = go o
          rp = goProps props
      in { expr: GoRecordUpdateNative ty ro.expr rp.props, companions: Map.union ro.companions rp.companions }
    GoRecordUpdateStatic o n u fb ->
      let ro = go o
          ru = goProps u
          rf = goProps fb
      in { expr: GoRecordUpdateStatic ro.expr n ru.props rf.props
         , companions: Map.union ro.companions (Map.union ru.companions rf.companions) }
    GoRecordAccess o f ->
      let r = go o
      in { expr: GoRecordAccess r.expr f, companions: r.companions }
    GoStructAccess o f ->
      let r = go o
      in { expr: GoStructAccess r.expr f, companions: r.companions }
    GoRecordFieldAccess o f ->
      let r = go o
      in { expr: GoRecordFieldAccess r.expr f, companions: r.companions }
    GoRecordAccessStatic o idx n ->
      let r = go o
      in { expr: GoRecordAccessStatic r.expr idx n, companions: r.companions }
    GoIIFE k v b ->
      let rv = go v
          rb = go b
      in { expr: GoIIFE k rv.expr rb.expr, companions: Map.union rv.companions rb.companions }
    GoLetRec binds b ->
      let rp = goProps binds
          rb = go b
      in { expr: GoLetRec rp.props rb.expr, companions: Map.union rp.companions rb.companions }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let rc = go c
                rv = go v
            in { items: Array.snoc acc.items (Tuple rc.expr rv.expr)
               , companions: Map.union acc.companions (Map.union rc.companions rv.companions) })
          { items: [], companions: Map.empty }
          bs
        rd = go d
      in { expr: GoBranch rbs.items rd.expr, companions: Map.union rbs.companions rd.companions }
    other ->
      { expr: other, companions: Map.empty }

-- ============================================================================
-- 3. Companion emission: single-loop top-level helpers + tiny entry dispatcher
-- ============================================================================

emitDeclWithCompanions :: Map String TargetInfo -> Map String CompanionSpec -> GoDecl -> Array GoDecl
emitDeclWithCompanions targets companions decl = case decl of
  GoFunctionDecl fn | Just target <- Map.lookup fn.name.name targets ->
    let
      matchingSpecs = Array.filter (\sp -> sp.origName == fn.name.name) (Array.fromFoldable (Map.values companions))
      emittedComps = Array.concatMap (buildCompanions fn target) matchingSpecs
    in emittedComps <> [ decl ]
  _ -> [ decl ]

buildCompanions
  :: { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> TargetInfo
  -> CompanionSpec
  -> Array GoDecl
buildCompanions fn target spec = case Map.lookup spec.paramIdx target.eligibleParams of
  Nothing -> []
  Just ep ->
    let
      p = ep.name
      aliases = ep.aliases
      dispatcherParams = Array.mapWithIndex
        (\i (Tuple pn pt) -> if i == spec.paramIdx then Tuple pn TypeValue else Tuple pn pt)
        fn.params
      passArgs replacement = Array.mapWithIndex
        (\i (Tuple pn _) -> if i == spec.paramIdx then replacement else GoVar pn)
        fn.params
      replaceParamType newTy = Array.mapWithIndex
        (\i (Tuple pn pt) -> if i == spec.paramIdx then Tuple pn newTy else Tuple pn pt)
        fn.params
    in case ep.kind of
      ElemInt64 ->
        let
          symI32 = fn.name { name = spec.compName <> "_i32" }
          symVal = fn.name { name = spec.compName <> "_val" }
          declI32 = GoFunctionDecl
            { name: symI32
            , params: replaceParamType (TypeNativeArray (TypeInterface "int32"))
            , result: fn.result
            , body: rewriteLoops aliases (\idxVar elemVar loopStmts ->
                GoForRange (idxVar <> ", _va_v32 := range " <> p)
                  ((if elemVar == "_" then [] else [ GoAssign elemVar (GoCall (GoVar "int64") [ GoVar "_va_v32" ]) ]) <> loopStmts)) fn.body
            }
          declVal = GoFunctionDecl
            { name: symVal
            , params: replaceParamType (TypeNativeArray TypeValue)
            , result: fn.result
            , body: rewriteLoops aliases (\idxVar elemVar loopStmts ->
                GoForRange (idxVar <> ", _va_vv := range " <> p)
                  ((if elemVar == "_" then [] else [ GoAssign elemVar (GoSelector (GoVar "_va_vv") "IntVal") ]) <> loopStmts)) fn.body
            }
          dispatcher = GoFunctionDecl
            { name: fn.name { name = spec.compName }
            , params: dispatcherParams
            , result: fn.result
            , body: GoBlock
                [ GoIfElse (rawGo (p <> ".Type == gopurs_runtime.TypeInt32Array"))
                    [ GoReturn (GoCall (GoRef (SymbolReference symI32)) (passArgs (rawGo ("gopurs_runtime.Int32Slice(" <> p <> ")")))) ]
                    []
                , GoIfElse (rawGo (p <> ".Type == gopurs_runtime.TypeIntArray"))
                    [ GoReturn (GoCall (GoRef (SymbolReference fn.name)) (passArgs (rawGo ("gopurs_runtime.Int64Slice(" <> p <> ")")))) ]
                    []
                , GoReturn (GoCall (GoRef (SymbolReference symVal)) (passArgs (rawGo ("gopurs_runtime.ValueSlice(" <> p <> ")"))))
                ]
            }
        in [ declI32, declVal, dispatcher ]

      ElemRecord fields ->
        let
          recType = goTypeToStr (TypeRecord fields)
          size = Array.length fields
          count = show size
          keys = map fst fields
          keyChecks kv = String.joinWith " && " (Array.mapWithIndex
            (\idx key -> kv <> ".K" <> show idx <> " == " <> printGoExpr (GoString key)) keys)
          fallbackExpr = case spec.fallback of
            Just fb -> replaceVar "_ua_v" "_va_rv" fb
            Nothing -> rawGo (recType <> "{}")
          fieldInit idx ft = case ft of
            TypeInt64 -> "_va_d.V" <> show idx <> ".IntVal"
            TypeFloat64 -> "_va_d.V" <> show idx <> ".FloatVal()"
            TypeString -> "_va_d.V" <> show idx <> ".StrVal()"
            TypeBool -> "(_va_d.V" <> show idx <> ".IntVal != 0)"
            TypeValue -> "_va_d.V" <> show idx
            _ -> "_va_d.V" <> show idx
          fieldInits = String.joinWith ", " (Array.mapWithIndex (\idx (Tuple _ ft) -> fieldInit idx ft) fields)
          bindOrAssign elemVar rhs =
            if elemVar == "_" then [ GoMutate "_" rhs ]
            else [ GoMutate elemVar rhs ]
          declElem elemVar =
            if elemVar == "_" then []
            else [ rawGo ("var " <> elemVar <> " " <> recType) ]
          keysPtrType n = TypePointer (TypeInterface ("gopurs_runtime.RecordKeys" <> n))

          symR2I32 = fn.name { name = spec.compName <> "_r2i32" }
          symRec = fn.name { name = spec.compName <> "_rec" }
          symFb = fn.name { name = spec.compName <> "_fb" }

          r2i32DeclsAndBranch = case fields of
            [ Tuple _ TypeInt64, Tuple _ TypeInt64 ] ->
              let
                declR2 = GoFunctionDecl
                  { name: symR2I32
                  , params: replaceParamType (TypeNativeArray TypeValue) <> [ Tuple "_va_keys0" (keysPtrType "2") ]
                  , result: fn.result
                  , body: rewriteLoops aliases (\idxVar elemVar loopStmts ->
                      GoForRange (idxVar <> ", _va_rv := range " <> p)
                        (declElem elemVar
                          <> [ GoIfElse (rawGo ("_va_rv.Type == gopurs_runtime.TypeRecord2Int32 && (*gopurs_runtime.RecordKeys2)(_va_rv.UnsafePtr) == _va_keys0"))
                                 ([ GoAssign "_va_u" (rawGo "uint64(_va_rv.IntVal)") ]
                                   <> bindOrAssign elemVar (rawGo (recType <> "{int64(int32(_va_u)), int64(int32(_va_u >> 32))}")))
                                 (bindOrAssign elemVar fallbackExpr)
                             ]
                          <> loopStmts)) fn.body
                  }
                branchR2 =
                  [ GoIfElse (rawGo ("len(_va_arr) > 0 && _va_arr[0].Type == gopurs_runtime.TypeRecord2Int32 && _va_arr[0].UnsafePtr != nil"))
                      [ GoAssign "_va_k2" (rawGo "(*gopurs_runtime.RecordKeys2)(_va_arr[0].UnsafePtr)")
                      , GoIfElse (rawGo ("_va_k2 != nil && " <> keyChecks "_va_k2"))
                          [ GoReturn (GoCall (GoRef (SymbolReference symR2I32)) (passArgs (GoVar "_va_arr") <> [ GoVar "_va_k2" ])) ]
                          []
                      ]
                      []
                  ]
              in { decls: [ declR2 ], branches: branchR2 }
            _ -> { decls: [], branches: [] }

          rec2LayoutGuard varName = if size == 2 then " && " <> varName <> ".IntVal == 0" else ""

          declRec = GoFunctionDecl
            { name: symRec
            , params: replaceParamType (TypeNativeArray TypeValue) <> [ Tuple "_va_keys0" (keysPtrType count) ]
            , result: fn.result
            , body: rewriteLoops aliases (\idxVar elemVar loopStmts ->
                GoForRange (idxVar <> ", _va_rv := range " <> p)
                  (declElem elemVar
                    <> [ GoIfElse (rawGo ("_va_rv.Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard "_va_rv" <> " && _va_rv.UnsafePtr != nil && (*gopurs_runtime.RecordData" <> count <> ")(_va_rv.UnsafePtr).RecordKeys" <> count <> " == _va_keys0"))
                           ([ GoAssign "_va_d" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(_va_rv.UnsafePtr)")) ]
                             <> bindOrAssign elemVar (rawGo (recType <> "{" <> fieldInits <> "}")))
                           (bindOrAssign elemVar fallbackExpr)
                       ]
                    <> loopStmts)) fn.body
            }

          declFb = GoFunctionDecl
            { name: symFb
            , params: replaceParamType (TypeNativeArray TypeValue)
            , result: fn.result
            , body: rewriteLoops aliases (\idxVar elemVar loopStmts ->
                GoForRange (idxVar <> ", _va_rv := range " <> p)
                  ((if elemVar == "_" then [ GoMutate "_" fallbackExpr ] else [ GoAssign elemVar fallbackExpr ]) <> loopStmts)) fn.body
            }

          branchRec =
            [ GoIfElse (rawGo ("len(_va_arr) > 0 && _va_arr[0].Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard "_va_arr[0]" <> " && _va_arr[0].UnsafePtr != nil"))
                [ GoAssign "_va_kn" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(_va_arr[0].UnsafePtr).RecordKeys" <> count))
                , GoIfElse (rawGo ("_va_kn != nil && " <> keyChecks "_va_kn"))
                    [ GoReturn (GoCall (GoRef (SymbolReference symRec)) (passArgs (GoVar "_va_arr") <> [ GoVar "_va_kn" ])) ]
                    []
                ]
                []
            ]

          dispatcher = GoFunctionDecl
            { name: fn.name { name = spec.compName }
            , params: dispatcherParams
            , result: fn.result
            , body: GoBlock
                ([ GoAssign "_va_arr" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar p ]) ]
                  <> r2i32DeclsAndBranch.branches
                  <> branchRec
                  <> [ GoReturn (GoCall (GoRef (SymbolReference symFb)) (passArgs (GoVar "_va_arr"))) ])
            }
        in r2i32DeclsAndBranch.decls <> [ declRec, declFb, dispatcher ]

rewriteLoops :: Set String -> (String -> String -> Array GoExpr -> GoExpr) -> GoExpr -> GoExpr
rewriteLoops aliases mkLoop = goExpr
  where
  goStmts xs = Array.concatMap (\stmt -> case stmt of
    GoAssign lhs (GoVar rhs) | Set.member lhs aliases && Set.member rhs aliases -> []
    GoMutate "_" (GoVar rhs) | Set.member rhs aliases -> []
    GoRaw { text } | Array.any (\a -> String.trim text == "_ = " <> a) (Array.fromFoldable aliases) -> []
    _ -> [ goExpr stmt ]) xs

  goExpr = case _ of
    GoForRange hdr stmts
      | Just parsed <- parseRangeHeader hdr
      , Set.member parsed.srcVar aliases ->
          mkLoop parsed.idxVar parsed.elemVar stmts
    GoBlock stmts -> GoBlock (goStmts stmts)
    GoFor lbl stmts -> GoFor lbl (goStmts stmts)
    GoForRange hdr stmts -> GoForRange hdr (goStmts stmts)
    GoIfElse c t f -> GoIfElse (goExpr c) (goStmts t) (goStmts f)
    GoFuncBlock params stmts retTy -> GoFuncBlock params (goStmts stmts) retTy
    GoFuncLit params stmts ret retTy -> GoFuncLit params (goStmts stmts) (goExpr ret) retTy
    GoReturn e -> GoReturn (goExpr e)
    GoAssign v e -> GoAssign v (goExpr e)
    GoMutate lhs e -> GoMutate lhs (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoSelector o f -> GoSelector (goExpr o) f
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoTypeAssertion e ty -> GoTypeAssertion (goExpr e) ty
    GoBoxStructPointer tag e -> GoBoxStructPointer tag (goExpr e)
    GoBoxIntArray e -> GoBoxIntArray (goExpr e)
    GoUnboxIntArray e -> GoUnboxIntArray (goExpr e)
    GoFreshFilterArray e -> GoFreshFilterArray (goExpr e)
    GoStructValue n ts args -> GoStructValue n ts (map goExpr args)
    GoConstructor tag sym ts args -> GoConstructor tag sym ts (map goExpr args)
    GoConstructorDict tag args -> GoConstructorDict tag (map goExpr args)
    GoConstructorAccess o sym ts idx b -> GoConstructorAccess (goExpr o) sym ts idx b
    other -> other

replaceVar :: String -> String -> GoExpr -> GoExpr
replaceVar from to = go
  where
  go = case _ of
    GoVar v | v == from -> GoVar to
    GoRef (LocalReference v) | v == from -> GoRef (LocalReference to)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoSelector o f -> GoSelector (go o) f
    GoBlock stmts -> GoBlock (map go stmts)
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate lhs e -> GoMutate lhs (go e)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIfElse c t f -> GoIfElse (go c) (map go t) (map go f)
    GoStructValue n ts args -> GoStructValue n ts (map go args)
    GoConstructor tag sym ts args -> GoConstructor tag sym ts (map go args)
    GoConstructorAccess o sym ts idx b -> GoConstructorAccess (go o) sym ts idx b
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o idx n -> GoRecordAccessStatic (go o) idx n
    GoRaw { text } -> rawGo (String.replaceAll (Pattern from) (Replacement to) text)
    other -> other

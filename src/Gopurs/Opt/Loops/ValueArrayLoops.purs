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
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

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

  scanExpr cur = case _ of
    GoAssign lhs (GoVar rhs) | Set.member rhs cur && lhs /= "_" -> Set.insert lhs cur
    other -> foldGoExprChildren scanExpr cur other

type VerifyRes = { ok :: Boolean, rangeCount :: Int }

vOk :: VerifyRes
vOk = { ok: true, rangeCount: 0 }

vFail :: VerifyRes
vFail = { ok: false, rangeCount: 0 }

vMerge :: VerifyRes -> VerifyRes -> VerifyRes
vMerge a b = { ok: a.ok && b.ok, rangeCount: a.rangeCount + b.rangeCount }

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

verifyExpr :: Set String -> GoExpr -> VerifyRes
verifyExpr aliases = go
  where
  inAliases name = Set.member name aliases
  noMentionInRaw text =
    not (Array.any (\a -> containsIdent a text) (Array.fromFoldable aliases))
  goAcc acc expr = vMerge acc (go expr)

  go = case _ of
    GoVar v -> if inAliases v then vFail else vOk
    GoRef (LocalReference v) -> if inAliases v then vFail else vOk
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
      if Array.any (\a -> containsIdent a lhs) (Array.fromFoldable aliases) then vFail
      else go rhs
    GoForRange hdr stmts ->
      case parseRangeHeader hdr of
        Just r | inAliases r.srcVar ->
          if inAliases r.idxVar || inAliases r.elemVar then vFail
          else
            let inner = foldl goAcc vOk stmts
            in if inner.ok && inner.rangeCount == 0 then { ok: true, rangeCount: 1 } else vFail
        _ ->
          if noMentionInRaw hdr then foldl goAcc vOk stmts else vFail
    GoFuncBlock params stmts _ ->
      if Array.any (\(Tuple p _) -> inAliases p) params then vFail
      else foldl goAcc vOk stmts
    GoFuncLit params stmts ret _ ->
      if Array.any (\(Tuple p _) -> inAliases p) params then vFail
      else vMerge (foldl goAcc vOk stmts) (go ret)
    GoIIFE k v b -> if inAliases k then vFail else vMerge (go v) (go b)
    GoLetRec binds b ->
      if Array.any (\(Tuple k _) -> inAliases k) binds then vFail
      else vMerge (foldl (\a (Tuple _ e) -> goAcc a e) vOk binds) (go b)
    other -> foldGoExprChildren goAcc vOk other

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

matchTargetCall
  :: Map String TargetInfo
  -> GoExpr
  -> Maybe { sym :: GoSymbol, compName :: String, newArgs :: Array GoExpr, spec :: CompanionSpec }
matchTargetCall targets = case _ of
  GoCall (GoRef (SymbolReference sym)) args
    | Just target <- Map.lookup sym.name targets
    , Array.length args == target.arity -> do
        hit <- Array.findMap
          (\(Tuple idx arg) -> do
            ep <- Map.lookup idx target.eligibleParams
            m <- matchValueArrayArg ep.kind arg
            Just { idx, valueExpr: m.valueExpr, fallback: m.fallback })
          (Array.mapWithIndex Tuple args)
        let
          compName = sym.name <> "___gopurs_valarr_" <> show hit.idx
          newArgs = Array.mapWithIndex (\i a -> if i == hit.idx then hit.valueExpr else a) args
          spec = { compName, origName: sym.name, paramIdx: hit.idx, fallback: hit.fallback }
        Just { sym, compName, newArgs, spec }
  _ -> Nothing

rewriteExpr :: Map String TargetInfo -> GoExpr -> RewriteAcc
rewriteExpr targets root =
  { expr: rw root
  , companions: collect Map.empty root
  }
  where
  rw expr = case matchTargetCall targets expr of
    Just m -> GoCall (GoRef (SymbolReference (m.sym { name = m.compName }))) (map rw m.newArgs)
    Nothing -> mapGoExprChildren rw expr

  collect acc expr = case matchTargetCall targets expr of
    Just m ->
      let childComps = foldl collect Map.empty m.newArgs
      in Map.union acc (Map.insert m.compName m.spec childComps)
    Nothing -> foldGoExprChildren collect acc expr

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
    other -> mapGoExprChildren goExpr other

replaceVar :: String -> String -> GoExpr -> GoExpr
replaceVar from to = go
  where
  go = case _ of
    GoVar v | v == from -> GoVar to
    GoRef (LocalReference v) | v == from -> GoRef (LocalReference to)
    GoRaw { text } -> rawGo (String.replaceAll (Pattern from) (Replacement to) text)
    other -> mapGoExprChildren go other

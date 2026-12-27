module Gopurs.Opt.Loops.ValueArrayLoops
  ( ExternalValArr
  , GeneratedValArr
  , valArrKey
  , valArrExecKey
  , parseExternalValArr
  , optimizeDecls
  , optimizeDeclsWith
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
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
-- | `[]GRec` (`make([]GRec, len(arr))`) heap copies when a function only
-- | consumes an `Array Int` parameter via read-only `range`, indexing, `len`,
-- | or forwarding to another read-only `Array Int` helper (same-module or
-- | cross-module), or consumes a scalar-record `Array { ... }` parameter via
-- | read-only `for ... := range` traversal.
-- |
-- | Emits a lightweight `___gopurs_valarr_*` entry dispatcher taking
-- | `gopurs_runtime.Value` directly and calling single-loop top-level helpers
-- | (`_u8`/`_i32`/`_val` or `_r2i32`/`_rec`/`_fb`), preserving each helper's Go
-- | inlining budget and keeping the original native `[]T` function ABI intact.

-- | Key prefix for cross-module `metadata.globalFunctions` entries advertising
-- | synthesized `___gopurs_valarr_*` companions. `$` cannot appear in PS idents.
valArrKey :: String -> String
valArrKey name = "$gopursValArr$" <> name

valArrExecKey :: String -> String
valArrExecKey name = "$gopursValArrExec$" <> name

parseExternalValArr :: GoSymbol -> Int -> Maybe ExternalValArr
parseExternalValArr sym arity =
  case String.split (Pattern "___gopurs_valarr_") sym.name of
    [ origName, idxStr ] -> do
      paramIdx <- Int.fromString idxStr
      Just { origName, paramIdx, arity, sym }
    _ -> Nothing

type ExternalValArr =
  { origName :: String
  , paramIdx :: Int
  , arity :: Int
  , sym :: GoSymbol
  }

type GeneratedValArr =
  { origName :: String
  , paramIdx :: Int
  , sym :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  }

data ElemKind
  = ElemInt64
  | ElemRecord (Array (Tuple String GoType))

derive instance eqElemKind :: Eq ElemKind

type Int64Dep =
  { calleeName :: String
  , paramIdx :: Int
  }

type EligibleParam =
  { index :: Int
  , name :: String
  , kind :: ElemKind
  , aliases :: Set String
  , deps :: Array Int64Dep
  }

type TargetInfo =
  { origName :: String
  , sym :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , arity :: Int
  , origBody :: GoExpr
  , eligibleParams :: Map Int EligibleParam
  }

type CompanionSpec =
  { compName :: String
  , origName :: String
  , paramIdx :: Int
  , fallback :: Maybe GoExpr -- Just fallbackUnboxExpr (using `_ua_v`) for ElemRecord, Nothing for ElemInt64
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls = (optimizeDeclsWith modNameStr Map.empty decls).decls

optimizeDeclsWith
  :: String
  -> Map String ExternalValArr
  -> Array GoDecl
  -> { decls :: Array GoDecl, generatedValArrs :: Map String GeneratedValArr }
optimizeDeclsWith modNameStr externalValArrs decls =
  let
    ownerTag = "generated/" <> modNameStr
    targets :: Map String TargetInfo
    targets = analyzeTargets ownerTag externalValArrs decls
  in
    if Map.isEmpty targets && Map.isEmpty externalValArrs then
      { decls, generatedValArrs: Map.empty }
    else
      let
        rewritten = foldl
          (\acc decl ->
            let r = rewriteDecl targets externalValArrs decl
            in { decls: Array.snoc acc.decls r.decl
               , companions: Map.union acc.companions r.companions
               })
          { decls: [], companions: Map.empty }
          decls
        allCompanions = expandTransitiveCompanions targets rewritten.companions
        outDecls =
          if Map.isEmpty allCompanions then rewritten.decls
          else Array.concatMap (emitDeclWithCompanions targets externalValArrs allCompanions) rewritten.decls
        generatedValArrs = collectGeneratedValArrs targets allCompanions
      in
        { decls: outDecls, generatedValArrs }

-- ============================================================================
-- 1. Target analysis: interprocedural read-only fixpoint for ElemInt64 +
--    intraprocedural ranged proof for ElemRecord
-- ============================================================================

type RawInt64Check =
  { aliases :: Set String
  , directUses :: Int
  , deps :: Array Int64Dep
  }

analyzeTargets :: String -> Map String ExternalValArr -> Array GoDecl -> Map String TargetInfo
analyzeTargets ownerTag externalValArrs decls =
  let
    localFns = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn
          | fn.name.owner == ownerTag
          , not (String.contains (Pattern "___gopurs_valarr") fn.name.name) -> Just fn
        _ -> Nothing)
      decls

    localFnNames = Set.fromFoldable (map (\f -> f.name.name) localFns)

    -- Step 1a: collect all candidate local (fnName, paramIdx) ElemInt64 proofs
    rawInt64 :: Map (Tuple String Int) RawInt64Check
    rawInt64 = Map.fromFoldable $ Array.concatMap
      (\fn -> Array.mapMaybe
        (\(Tuple idx (Tuple pName pTy)) -> case pTy of
          TypeNativeArray TypeInt64 ->
            map (Tuple (Tuple fn.name.name idx))
              (probeReadOnlyInt64 localFnNames externalValArrs pName fn.body)
          _ -> Nothing)
        (Array.mapWithIndex Tuple fn.params))
      localFns

    -- Step 1b: greatest fixpoint pruning any local (fn, p) whose callee dep is invalid
    depValid cur dep =
      Map.member (Tuple dep.calleeName dep.paramIdx) cur
        || case Map.lookup dep.calleeName externalValArrs of
          Just ext -> ext.paramIdx == dep.paramIdx
          Nothing -> false

    pruneFixpoint cur =
      let next = Map.filter (\r -> Array.all (depValid cur) r.deps) cur
      in if Map.size next == Map.size cur then cur else pruneFixpoint next

    pruned = pruneFixpoint rawInt64

    -- Step 1c: require at least one transitive read/len/index/external use
    hasUseFixpoint cur =
      let
        next = foldl
          (\acc (Tuple k r) ->
            if Set.member k acc then acc
            else if r.directUses >= 1 || Array.any (\d ->
              Set.member (Tuple d.calleeName d.paramIdx) acc
                || case Map.lookup d.calleeName externalValArrs of
                  Just ext -> ext.paramIdx == d.paramIdx
                  Nothing -> false) r.deps then
              Set.insert k acc
            else acc)
          cur
          (Map.toUnfoldable pruned :: Array (Tuple (Tuple String Int) RawInt64Check))
      in if Set.size next == Set.size cur then cur else hasUseFixpoint next

    usedKeys = hasUseFixpoint Set.empty
    validInt64 = Map.filterWithKey (\k _ -> Set.member k usedKeys) pruned

    -- Step 1d: assemble TargetInfo combining proven ElemInt64 and ElemRecord params
    buildTarget fn =
      let
        elig = Array.mapMaybe
          (\(Tuple idx (Tuple pName pTy)) -> case eligibleElemKind pTy of
            Just ElemInt64 -> do
              chk <- Map.lookup (Tuple fn.name.name idx) validInt64
              Just (Tuple idx { index: idx, name: pName, kind: ElemInt64, aliases: chk.aliases, deps: chk.deps })
            Just kind@(ElemRecord _) -> do
              aliases <- proveReadOnlyRanged pName fn.body
              Just (Tuple idx { index: idx, name: pName, kind, aliases, deps: [] })
            Nothing -> Nothing)
          (Array.mapWithIndex Tuple fn.params)
      in
        if Array.null elig then Nothing
        else Just $ Tuple fn.name.name
          { origName: fn.name.name
          , sym: fn.name
          , params: fn.params
          , result: fn.result
          , arity: Array.length fn.params
          , origBody: fn.body
          , eligibleParams: Map.fromFoldable elig
          }
  in
    Map.fromFoldable (Array.mapMaybe buildTarget localFns)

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
    aliases = collectAliases false (Set.singleton paramName) body
    check = verifyExpr aliases body
  in
    if check.ok && check.rangeCount >= 1 then Just aliases else Nothing

probeReadOnlyInt64
  :: Set String
  -> Map String ExternalValArr
  -> String
  -> GoExpr
  -> Maybe RawInt64Check
probeReadOnlyInt64 localFnNames externalValArrs paramName body =
  let
    aliases = collectAliases true (Set.singleton paramName) body
    check = verifyInt64Expr localFnNames externalValArrs aliases body
  in
    if check.ok && (check.rangeCount >= 1 || not (Array.null check.deps)) then
      Just { aliases, directUses: check.rangeCount, deps: check.deps }
    else Nothing

parseVarInt64SliceAlias :: String -> Maybe { lhs :: String, rhs :: String }
parseVarInt64SliceAlias txt = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim txt)
  case String.split (Pattern " []int64 = ") rest of
    [ lhsRaw, rhsRaw ] ->
      let
        lhs = String.trim lhsRaw
        rhs = String.trim rhsRaw
      in
        if isSimpleIdent lhs && isSimpleIdent rhs && lhs /= "_" then
          Just { lhs, rhs }
        else Nothing
    _ -> Nothing

collectAliases :: Boolean -> Set String -> GoExpr -> Set String
collectAliases allowVarInt64 initial root = go initial
  where
  go cur =
    let next = scanExpr cur root
    in if Set.size next == Set.size cur then cur else go next

  scanExpr cur = case _ of
    GoAssign lhs (GoVar rhs) | Set.member rhs cur && lhs /= "_" -> Set.insert lhs cur
    GoRaw { text }
      | allowVarInt64
      , Just a <- parseVarInt64SliceAlias text
      , Set.member a.rhs cur ->
          Set.insert a.lhs cur
    other -> foldGoExprChildren scanExpr cur other

stripOuterParens :: String -> String
stripOuterParens s =
  let tr = String.trim s
  in case String.stripPrefix (Pattern "(") tr >>= String.stripSuffix (Pattern ")") of
    Just inner -> stripOuterParens inner
    Nothing -> tr

extractAliasVar :: Set String -> GoExpr -> Maybe String
extractAliasVar aliases = case _ of
  GoVar v | Set.member v aliases -> Just v
  GoRef (LocalReference v) | Set.member v aliases -> Just v
  GoRaw { text } ->
    let inner = stripOuterParens text
    in if Set.member inner aliases then Just inner else Nothing
  _ -> Nothing

mentionsAnyAlias :: Set String -> GoExpr -> Boolean
mentionsAnyAlias aliases = go
  where
  aliasArr = Array.fromFoldable aliases
  inAliases name = Set.member name aliases
  go = case _ of
    GoVar v -> inAliases v
    GoRef (LocalReference v) -> inAliases v
    GoRaw { text } -> Array.any (\a -> containsIdent a text) aliasArr
    GoAssign lhs rhs -> inAliases lhs || go rhs
    GoMutate lhs rhs -> Array.any (\a -> containsIdent a lhs) aliasArr || go rhs
    GoForRange hdr stmts -> Array.any (\a -> containsIdent a hdr) aliasArr || Array.any go stmts
    other -> foldGoExprChildren (\acc e -> acc || go e) false other

type VerifyRes = { ok :: Boolean, rangeCount :: Int }

vOk :: VerifyRes
vOk = { ok: true, rangeCount: 0 }

vFail :: VerifyRes
vFail = { ok: false, rangeCount: 0 }

vMerge :: VerifyRes -> VerifyRes -> VerifyRes
vMerge a b = { ok: a.ok && b.ok, rangeCount: a.rangeCount + b.rangeCount }

type VerifyInt64Res = { ok :: Boolean, rangeCount :: Int, deps :: Array Int64Dep }

viOk :: VerifyInt64Res
viOk = { ok: true, rangeCount: 0, deps: [] }

viFail :: VerifyInt64Res
viFail = { ok: false, rangeCount: 0, deps: [] }

viMerge :: VerifyInt64Res -> VerifyInt64Res -> VerifyInt64Res
viMerge a b = { ok: a.ok && b.ok, rangeCount: a.rangeCount + b.rangeCount, deps: a.deps <> b.deps }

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

verifyInt64Expr :: Set String -> Map String ExternalValArr -> Set String -> GoExpr -> VerifyInt64Res
verifyInt64Expr localFnNames externalValArrs aliases = go
  where
  aliasArr = Array.fromFoldable aliases
  inAliases name = Set.member name aliases
  noMentionInRaw text = not (Array.any (\a -> containsIdent a text) aliasArr)
  goAcc acc expr = viMerge acc (go expr)

  canForwardTo symName pIdx =
    Set.member symName localFnNames
      || case Map.lookup symName externalValArrs of
        Just ext -> ext.paramIdx == pIdx
        Nothing -> false

  go = case _ of
    GoIndex arrExpr idxExpr ->
      case extractAliasVar aliases arrExpr of
        Just _ ->
          let r = go idxExpr
          in r { rangeCount = r.rangeCount + 1 }
        Nothing -> viMerge (go arrExpr) (go idxExpr)
    GoCall (GoVar "len") [ arg ] ->
      case extractAliasVar aliases arg of
        Just _ -> { ok: true, rangeCount: 1, deps: [] }
        Nothing -> go arg
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArray") [ arg ] ->
      case extractAliasVar aliases arg of
        Just _ -> { ok: true, rangeCount: 1, deps: [] }
        Nothing -> go arg
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArraySliceInt64") [ arrArg, loArg, hiArg ] ->
      case extractAliasVar aliases arrArg of
        Just _ ->
          let r = viMerge (go loArg) (go hiArg)
          in r { rangeCount = r.rangeCount + 1 }
        Nothing -> viMerge (go arrArg) (viMerge (go loArg) (go hiArg))
    GoCall (GoRef (SymbolReference sym)) args ->
      let
        hits = Array.mapMaybe
          (\(Tuple i arg) -> map (const i) (extractAliasVar aliases arg))
          (Array.mapWithIndex Tuple args)
      in
        case hits of
          [ pIdx ] | canForwardTo sym.name pIdx ->
            let
              otherRes = foldl
                (\acc (Tuple i e) -> if i == pIdx then acc else goAcc acc e)
                viOk
                (Array.mapWithIndex Tuple args)
            in
              if otherRes.ok then
                otherRes { deps = Array.snoc otherRes.deps { calleeName: sym.name, paramIdx: pIdx } }
              else viFail
          _ -> foldl goAcc viOk args
    GoPrefixOp "&" inner ->
      if mentionsAnyAlias aliases inner then viFail else go inner
    GoVar v -> if inAliases v then viFail else viOk
    GoRef (LocalReference v) -> if inAliases v then viFail else viOk
    GoRaw { text } ->
      let tr = String.trim text
      in case parseVarInt64SliceAlias tr of
        Just a | inAliases a.lhs && inAliases a.rhs -> viOk
        _ ->
          if Array.any (\a -> tr == "_ = " <> a) aliasArr then viOk
          else if noMentionInRaw text then viOk
          else viFail
    GoAssign lhs (GoVar rhs) | inAliases lhs && inAliases rhs -> viOk
    GoAssign lhs rhs ->
      if inAliases lhs then viFail else go rhs
    GoMutate "_" (GoVar rhs) | inAliases rhs -> viOk
    GoMutate lhs (GoVar rhs) | inAliases lhs && inAliases rhs -> viOk
    GoMutate lhs rhs ->
      if Array.any (\a -> containsIdent a lhs) aliasArr then viFail
      else go rhs
    GoForRange hdr stmts ->
      case parseRangeHeader hdr of
        Just r | inAliases r.srcVar ->
          if inAliases r.idxVar || inAliases r.elemVar then viFail
          else
            let inner = foldl goAcc viOk stmts
            in inner { rangeCount = inner.rangeCount + 1 }
        _ ->
          if noMentionInRaw hdr then foldl goAcc viOk stmts else viFail
    GoFuncBlock params stmts _ ->
      if Array.any (\(Tuple pn _) -> inAliases pn) params then viFail
      else foldl goAcc viOk stmts
    GoFuncLit params stmts ret _ ->
      if Array.any (\(Tuple pn _) -> inAliases pn) params then viFail
      else viMerge (foldl goAcc viOk stmts) (go ret)
    GoIIFE k v b -> if inAliases k then viFail else viMerge (go v) (go b)
    GoLetRec binds b ->
      if Array.any (\(Tuple k _) -> inAliases k) binds then viFail
      else viMerge (foldl (\a (Tuple _ e) -> goAcc a e) viOk binds) (go b)
    other -> foldGoExprChildren goAcc viOk other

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

rewriteDecl
  :: Map String TargetInfo
  -> Map String ExternalValArr
  -> GoDecl
  -> { decl :: GoDecl, companions :: Map String CompanionSpec }
rewriteDecl targets externalValArrs = case _ of
  GoFunctionDecl fn ->
    let r = rewriteExpr targets externalValArrs fn.body
    in { decl: GoFunctionDecl (fn { body = r.expr }), companions: r.companions }
  GoCachedValue binding ->
    let r = rewriteExpr targets externalValArrs binding.expression
    in { decl: GoCachedValue (binding { expression = r.expr }), companions: r.companions }
  GoInitDecl sym expr ->
    let r = rewriteExpr targets externalValArrs expr
    in { decl: GoInitDecl sym r.expr, companions: r.companions }
  other ->
    { decl: other, companions: Map.empty }

matchTargetCall
  :: Map String TargetInfo
  -> Map String ExternalValArr
  -> GoExpr
  -> Maybe { targetSym :: GoSymbol, newArgs :: Array GoExpr, localSpec :: Maybe CompanionSpec }
matchTargetCall targets externalValArrs = case _ of
  GoCall (GoRef (SymbolReference sym)) args ->
    case Map.lookup sym.name targets of
      Just target | Array.length args == target.arity -> do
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
        Just { targetSym: sym { name = compName }, newArgs, localSpec: Just spec }
      _ -> case Map.lookup sym.name externalValArrs of
        Just ext | Array.length args == ext.arity -> do
          arg <- Array.index args ext.paramIdx
          m <- matchValueArrayArg ElemInt64 arg
          let newArgs = Array.mapWithIndex (\i a -> if i == ext.paramIdx then m.valueExpr else a) args
          Just { targetSym: ext.sym, newArgs, localSpec: Nothing }
        _ -> Nothing
  _ -> Nothing

rewriteExpr :: Map String TargetInfo -> Map String ExternalValArr -> GoExpr -> RewriteAcc
rewriteExpr targets externalValArrs root =
  { expr: rw root
  , companions: collect Map.empty root
  }
  where
  rw expr = case matchTargetCall targets externalValArrs expr of
    Just m -> GoCall (GoRef (SymbolReference m.targetSym)) (map rw m.newArgs)
    Nothing -> mapGoExprChildren rw expr

  collect acc expr = case matchTargetCall targets externalValArrs expr of
    Just m ->
      let
        childComps = foldl collect Map.empty m.newArgs
        withSelf = case m.localSpec of
          Just sp -> Map.insert sp.compName sp childComps
          Nothing -> childComps
      in Map.union acc withSelf
    Nothing -> foldGoExprChildren collect acc expr

-- Transitive closure of local ElemInt64 helper companions demanded by calls
-- inside already-demanded companions (e.g. xxh32Slice -> xxhStripeLoop/xxhTail4).
expandTransitiveCompanions :: Map String TargetInfo -> Map String CompanionSpec -> Map String CompanionSpec
expandTransitiveCompanions targets initial = go (Array.fromFoldable (Map.values initial)) initial
  where
  go queue acc = case Array.uncons queue of
    Nothing -> acc
    Just { head: spec, tail } ->
      let
        depSpecs = case Map.lookup spec.origName targets >>= \t -> Map.lookup spec.paramIdx t.eligibleParams of
          Just ep | ep.kind == ElemInt64 ->
            Array.mapMaybe
              (\dep -> do
                dt <- Map.lookup dep.calleeName targets
                depEp <- Map.lookup dep.paramIdx dt.eligibleParams
                if depEp.kind /= ElemInt64 then Nothing
                else
                  let cname = dep.calleeName <> "___gopurs_valarr_" <> show dep.paramIdx
                  in if Map.member cname acc then Nothing
                     else Just { compName: cname, origName: dep.calleeName, paramIdx: dep.paramIdx, fallback: Nothing })
              ep.deps
          _ -> []
        nextAcc = foldl (\m sp -> Map.insert sp.compName sp m) acc depSpecs
      in go (tail <> depSpecs) nextAcc

collectGeneratedValArrs :: Map String TargetInfo -> Map String CompanionSpec -> Map String GeneratedValArr
collectGeneratedValArrs targets companions =
  foldl step Map.empty (Array.fromFoldable (Map.values companions))
  where
  step acc sp =
    case Map.lookup sp.origName targets >>= \t -> map (Tuple t) (Map.lookup sp.paramIdx t.eligibleParams) of
      Just (Tuple t ep) | ep.kind == ElemInt64 ->
        -- Export the smallest eligible paramIdx per function deterministically.
        let
          replace = case Map.lookup sp.origName acc of
            Nothing -> true
            Just prev -> sp.paramIdx < prev.paramIdx
        in
          if replace then
            let
              dispParams = Array.mapWithIndex
                (\i (Tuple pn pt) -> if i == sp.paramIdx then Tuple pn TypeValue else Tuple pn pt)
                t.params
            in
              Map.insert sp.origName
                { origName: sp.origName
                , paramIdx: sp.paramIdx
                , sym: t.sym { name = sp.compName }
                , params: dispParams
                , result: t.result
                }
                acc
          else acc
      _ -> acc

-- ============================================================================
-- 3. Companion emission: single-loop top-level helpers + tiny entry dispatcher
-- ============================================================================

emitDeclWithCompanions
  :: Map String TargetInfo
  -> Map String ExternalValArr
  -> Map String CompanionSpec
  -> GoDecl
  -> Array GoDecl
emitDeclWithCompanions targets externalValArrs companions decl = case decl of
  GoFunctionDecl fn | Just target <- Map.lookup fn.name.name targets ->
    let
      matchingSpecs = Array.filter (\sp -> sp.origName == fn.name.name) (Array.fromFoldable (Map.values companions))
      emittedComps = Array.concatMap (buildCompanions targets externalValArrs fn target) matchingSpecs
    in emittedComps <> [ decl ]
  _ -> [ decl ]

buildCompanions
  :: Map String TargetInfo
  -> Map String ExternalValArr
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> TargetInfo
  -> CompanionSpec
  -> Array GoDecl
buildCompanions targets externalValArrs fn target spec = case Map.lookup spec.paramIdx target.eligibleParams of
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
          symU8 = fn.name { name = spec.compName <> "_u8" }
          symI32 = fn.name { name = spec.compName <> "_i32" }
          symVal = fn.name { name = spec.compName <> "_val" }
          resolveDepSym tierSuffix sym pIdx =
            case Map.lookup sym.name targets >>= \t -> Map.lookup pIdx t.eligibleParams of
              Just depEp | depEp.kind == ElemInt64 ->
                Just (sym { name = sym.name <> "___gopurs_valarr_" <> show pIdx <> tierSuffix })
              _ -> case Map.lookup sym.name externalValArrs of
                Just ext | ext.paramIdx == pIdx ->
                  Just (ext.sym { name = ext.sym.name <> tierSuffix })
                _ -> Nothing
          declU8 = GoFunctionDecl
            { name: symU8
            , params: replaceParamType (TypeNativeArray (TypeInterface "byte"))
            , result: fn.result
            , body: (rewriteExpr targets externalValArrs
                (rewriteInt64Body (resolveDepSym "_u8") "Bytes" "[]byte" aliases
                  (\srcVar idxVar elemVar loopStmts ->
                    GoForRange (idxVar <> ", _va_v8 := range " <> srcVar)
                      ((if elemVar == "_" then [] else [ GoAssign elemVar (GoCall (GoVar "int64") [ GoVar "_va_v8" ]) ]) <> loopStmts))
                  (\arrVar idxExpr -> GoCall (GoVar "int64") [ GoIndex (GoVar arrVar) idxExpr ])
                  target.origBody)).expr
            }
          declI32 = GoFunctionDecl
            { name: symI32
            , params: replaceParamType (TypeNativeArray (TypeInterface "int32"))
            , result: fn.result
            , body: (rewriteExpr targets externalValArrs
                (rewriteInt64Body (resolveDepSym "_i32") "Int32" "[]int32" aliases
                  (\srcVar idxVar elemVar loopStmts ->
                    GoForRange (idxVar <> ", _va_v32 := range " <> srcVar)
                      ((if elemVar == "_" then [] else [ GoAssign elemVar (GoCall (GoVar "int64") [ GoVar "_va_v32" ]) ]) <> loopStmts))
                  (\arrVar idxExpr -> GoCall (GoVar "int64") [ GoIndex (GoVar arrVar) idxExpr ])
                  target.origBody)).expr
            }
          declVal = GoFunctionDecl
            { name: symVal
            , params: replaceParamType (TypeNativeArray TypeValue)
            , result: fn.result
            , body: (rewriteExpr targets externalValArrs
                (rewriteInt64Body (resolveDepSym "_val") "Values" "[]gopurs_runtime.Value" aliases
                  (\srcVar idxVar elemVar loopStmts ->
                    GoForRange (idxVar <> ", _va_vv := range " <> srcVar)
                      ((if elemVar == "_" then [] else [ GoAssign elemVar (GoSelector (GoVar "_va_vv") "IntVal") ]) <> loopStmts))
                  (\arrVar idxExpr -> GoSelector (GoIndex (GoVar arrVar) idxExpr) "IntVal")
                  target.origBody)).expr
            }
          dispatcher = GoFunctionDecl
            { name: fn.name { name = spec.compName }
            , params: dispatcherParams
            , result: fn.result
            , body: GoBlock
                [ GoIfElse (rawGo (p <> ".Type == gopurs_runtime.TypeByteArray"))
                    [ GoReturn (GoCall (GoRef (SymbolReference symU8)) (passArgs (rawGo ("gopurs_runtime.ByteSlice(" <> p <> ")")))) ]
                    []
                , GoIfElse (rawGo (p <> ".Type == gopurs_runtime.TypeInt32Array"))
                    [ GoReturn (GoCall (GoRef (SymbolReference symI32)) (passArgs (rawGo ("gopurs_runtime.Int32Slice(" <> p <> ")")))) ]
                    []
                , GoIfElse (rawGo (p <> ".Type == gopurs_runtime.TypeIntArray"))
                    [ GoReturn (GoCall (GoRef (SymbolReference fn.name)) (passArgs (rawGo ("gopurs_runtime.Int64Slice(" <> p <> ")")))) ]
                    []
                , GoReturn (GoCall (GoRef (SymbolReference symVal)) (passArgs (rawGo ("gopurs_runtime.ValueSlice(" <> p <> ")"))))
                ]
            }
        in [ declU8, declI32, declVal, dispatcher ]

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

rewriteInt64Body
  :: (GoSymbol -> Int -> Maybe GoSymbol)
  -> String
  -> String
  -> Set String
  -> (String -> String -> String -> Array GoExpr -> GoExpr)
  -> (String -> GoExpr -> GoExpr)
  -> GoExpr
  -> GoExpr
rewriteInt64Body resolveDepSym cpTierSuffix sliceTyStr aliases mkLoop mkIndex = goExpr
  where
  goExpr = case _ of
    GoRaw { text }
      | Just a <- parseVarInt64SliceAlias text
      , Set.member a.lhs aliases && Set.member a.rhs aliases ->
          rawGo ("var " <> a.lhs <> " " <> sliceTyStr <> " = " <> a.rhs)
    GoIndex arrExpr idxExpr
      | Just a <- extractAliasVar aliases arrExpr ->
          mkIndex a (goExpr idxExpr)
    GoCall (GoVar "len") [ arg ]
      | Just a <- extractAliasVar aliases arg ->
          GoCall (GoVar "len") [ GoVar a ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArray") [ arg ]
      | Just a <- extractAliasVar aliases arg ->
          GoCall (GoSelector (GoVar "gopurs_runtime") ("StringFromCodePointArray" <> cpTierSuffix)) [ GoVar a ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArraySliceInt64") [ arrArg, loArg, hiArg ]
      | Just a <- extractAliasVar aliases arrArg ->
          GoCall (GoSelector (GoVar "gopurs_runtime") ("StringFromCodePointArraySlice" <> cpTierSuffix)) [ GoVar a, goExpr loArg, goExpr hiArg ]
    GoCall (GoRef (SymbolReference sym)) args ->
      let
        hits = Array.mapMaybe
          (\(Tuple i arg) -> map (const i) (extractAliasVar aliases arg))
          (Array.mapWithIndex Tuple args)
      in
        case hits of
          [ pIdx ] | Just depSym <- resolveDepSym sym pIdx ->
            GoCall (GoRef (SymbolReference depSym))
              (Array.mapWithIndex (\i e -> if i == pIdx then e else goExpr e) args)
          _ -> GoCall (GoRef (SymbolReference sym)) (map goExpr args)
    GoForRange hdr stmts
      | Just parsed <- parseRangeHeader hdr
      , Set.member parsed.srcVar aliases ->
          mkLoop parsed.srcVar parsed.idxVar parsed.elemVar (map goExpr stmts)
    other -> mapGoExprChildren goExpr other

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

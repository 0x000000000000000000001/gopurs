module Gopurs.Opt.Linear.STArrayLoops.SliceParams
  ( optimizeDecls
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis
  ( FactoryKind(..)
  , FnAnalysis
  , FnDeclRec
  , Int32FnData
  , RootUsage
  , SliceElemKind(..)
  , analyzeFunction
  , collectInt32FnData
  , collectModuleFns
  , emptyRootUsage
  , factoryBaseKind
  , isGuardedMulCall
  , isInt32TypedExpr
  , isSignedInt32
  , isUncondInt32Runtime
  , proveModuleInt32
  )
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Rewrite (applySpecializations, cachedValueKey, pruneDeadLocals, wrapPhaseCallsInBody)

type FactoryEntry =
  { fac :: FactoryKind
  , kind :: SliceElemKind
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls0 =
  let decls1 = runCaseA modNameStr decls0
  in runCaseB modNameStr decls1

-- ============================================================================
-- Case A: Creator-Rooted Closed STArray Specialization
-- ============================================================================

allowedSliceFnsForKind :: SliceElemKind -> Set String
allowedSliceFnsForKind = case _ of
  ElemInt32 -> Set.fromFoldable [ "gopurs_runtime.STArrayInt32s", "gopurs_runtime.STArrayInts" ]
  ElemInt64 -> Set.fromFoldable [ "gopurs_runtime.STArrayInt32s", "gopurs_runtime.STArrayInts" ]
  ElemFloat64 -> Set.singleton "gopurs_runtime.STArrayFloats"
  ElemBool -> Set.singleton "gopurs_runtime.STArrayBools"
  ElemValue -> Set.singleton "gopurs_runtime.STArrayVals"

compatibleKind :: SliceElemKind -> RootUsage -> Boolean
compatibleKind kind u =
  u.safe && Set.subset u.sliceFns (allowedSliceFnsForKind kind)

kindGroup :: SliceElemKind -> Int
kindGroup = case _ of
  ElemInt32 -> 0
  ElemInt64 -> 0
  ElemFloat64 -> 1
  ElemBool -> 2
  ElemValue -> 3

collectCachedFns :: String -> Array GoDecl -> Map String FnDeclRec
collectCachedFns modNameStr decls =
  let ownerTag = "generated/" <> modNameStr
  in Map.fromFoldable $ Array.mapMaybe
    (\d -> case d of
      GoCachedValue b | b.identifier.owner == ownerTag ->
        Just (Tuple (cachedValueKey b.identifier.name) { name: b.identifier, params: [], result: b.goType, body: b.expression })
      _ -> Nothing)
    decls

-- A param `(fnName, paramVar)` is safe for `kind` if its own RootUsage is compatible with `kind`
-- and every transitive `passedTo` target (and `swappedWith` partner) is safe for `kind`.
computeSafeParamsForKind :: Map String FnAnalysis -> SliceElemKind -> Set (Tuple String String)
computeSafeParamsForKind analyses kind = fixSafe seed
  where
  seed = Set.fromFoldable $ Array.concatMap
    (\(Tuple fnName a) ->
      Array.mapMaybe
        (\(Tuple p _) ->
          case Map.lookup p a.usage of
            Just u | compatibleKind kind u -> Just (Tuple fnName p)
            _ -> Nothing)
        (Map.toUnfoldable a.valueParams :: Array (Tuple String Int)))
    (Map.toUnfoldable analyses :: Array (Tuple String FnAnalysis))

  fixSafe cur =
    let
      next = Set.filter
        (\(Tuple fnName p) ->
          case Map.lookup fnName analyses >>= \a -> Map.lookup p a.usage of
            Just u ->
              Array.all (\edge ->
                case Map.lookup edge.callee analyses >>= \ca -> Map.lookup edge.paramIdx ca.paramIdxToName of
                  Just pName -> Set.member (Tuple edge.callee pName) cur
                  Nothing -> false) u.passedTo
              && Array.all (\sw -> Set.member (Tuple fnName sw) cur) (Set.toUnfoldable u.swappedWith :: Array String)
            Nothing -> false)
        cur
    in if Set.size next == Set.size cur then cur else fixSafe next

collectInitialValidFactories
  :: Map String FnAnalysis
  -> Map SliceElemKind (Set (Tuple String String))
  -> Map (Tuple String String) FactoryEntry
collectInitialValidFactories analyses safeByKind =
  Map.fromFoldable $ Array.concatMap
    (\(Tuple fnName a) ->
      Array.mapMaybe
        (\(Tuple v fk) ->
          let bk = factoryBaseKind fk
          in if isRootValidForKind fnName v bk then Just (Tuple (Tuple fnName v) { fac: fk, kind: bk })
             else Nothing)
        (Map.toUnfoldable a.factories :: Array (Tuple String FactoryKind)))
    (Map.toUnfoldable analyses :: Array (Tuple String FnAnalysis))
  where
  isRootValidForKind fnName rootVar kind =
    let safeSet = fromMaybe Set.empty (Map.lookup kind safeByKind)
    in case Map.lookup fnName analyses >>= \a -> Map.lookup rootVar a.usage of
      Just u ->
        compatibleKind kind u
          && (u.hasAccess || not (Array.null u.passedTo))
          && Array.all (\edge ->
              case Map.lookup edge.callee analyses >>= \ca -> Map.lookup edge.paramIdx ca.paramIdxToName of
                Just pName -> Set.member (Tuple edge.callee pName) safeSet
                Nothing -> false) u.passedTo
          && Array.all (\sw ->
              case Map.lookup fnName analyses of
                Just a -> case Map.lookup sw a.factories of
                  Just fk2 -> compatibleKind kind (fromMaybe emptyRootUsage (Map.lookup sw a.usage)) && kindGroup (factoryBaseKind fk2) == kindGroup kind
                  Nothing -> false
                Nothing -> false) (Set.toUnfoldable u.swappedWith :: Array String)
      Nothing -> false

-- Compute transitive closure of `(fnName, rootVar)` reached by a set of factory roots.
reachableFromRoots :: Map String FnAnalysis -> Set (Tuple String String) -> Set (Tuple String String)
reachableFromRoots = reachableFromRootsWith true

-- Compute transitive closure following only `passedTo` call edges (not `swappedWith`).
-- Used to prove that every swapped parameter is actually supplied by a valid factory,
-- rather than merely reachable from its own swap partner.
reachableDirectFromRoots :: Map String FnAnalysis -> Set (Tuple String String) -> Set (Tuple String String)
reachableDirectFromRoots = reachableFromRootsWith false

reachableFromRootsWith :: Boolean -> Map String FnAnalysis -> Set (Tuple String String) -> Set (Tuple String String)
reachableFromRootsWith includeSwaps analyses seeds = expand seeds seeds
  where
  expand visited frontier
    | Set.isEmpty frontier = visited
    | otherwise =
        let
          nexts = foldl
            (\acc (Tuple fnName r) ->
              case Map.lookup fnName analyses >>= \a -> Map.lookup r a.usage of
                Just u ->
                  let
                    fromCalls = Array.mapMaybe
                      (\e -> map (\pName -> Tuple e.callee pName) (Map.lookup e.callee analyses >>= \ca -> Map.lookup e.paramIdx ca.paramIdxToName))
                      u.passedTo
                    fromSwaps =
                      if includeSwaps then map (\sw -> Tuple fnName sw) (Set.toUnfoldable u.swappedWith :: Array String)
                      else []
                  in foldl (\s n -> if Set.member n visited then s else Set.insert n s) acc (fromCalls <> fromSwaps)
                Nothing -> acc)
            Set.empty
            (Set.toUnfoldable frontier :: Array (Tuple String String))
        in expand (Set.union visited nexts) nexts

collectSwapNodes :: Map String FnAnalysis -> Set (Tuple String String)
collectSwapNodes analyses =
  Set.fromFoldable $ Array.concatMap
    (\(Tuple fnName a) ->
      Array.mapMaybe
        (\(Tuple r u) -> if Set.isEmpty u.swappedWith then Nothing else Just (Tuple fnName r))
        (Map.toUnfoldable a.usage :: Array (Tuple String RootUsage)))
    (Map.toUnfoldable analyses :: Array (Tuple String FnAnalysis))

-- A factory k1 is swap-linked to factory k2 if k1 reaches some (fn, p1)
-- that has a non-empty swappedWith set and k2 also reaches (fn, p1)
-- (since reachableFromRoots already follows swappedWith edges).
swapPartnersOf
  :: Map (Tuple String String) (Set (Tuple String String))
  -> Set (Tuple String String)
  -> Array (Tuple String String)
  -> Tuple String String
  -> Array (Tuple String String)
swapPartnersOf reachByFac swapNodes allRawFacKeys k =
  let mySwaps = Set.intersection (fromMaybe Set.empty (Map.lookup k reachByFac)) swapNodes
  in
    if Set.isEmpty mySwaps then []
    else Array.filter
      (\k2 ->
        k2 /= k
          && not (Set.isEmpty (Set.intersection mySwaps (fromMaybe Set.empty (Map.lookup k2 reachByFac)))))
      allRawFacKeys

-- Ensure swap-linked factory groups agree on kindGroup and that no call site
-- passes a valid factory into a swapped param paired with an unspecialized argument.
filterUnsoundSwapFactories
  :: Map String FnAnalysis
  -> Map (Tuple String String) (Set (Tuple String String))
  -> Map (Tuple String String) (Set (Tuple String String))
  -> Set (Tuple String String)
  -> Array (Tuple String String)
  -> Map (Tuple String String) FactoryEntry
  -> Map (Tuple String String) FactoryEntry
filterUnsoundSwapFactories analyses reachByFac directReachByFac swapNodes allRawFacKeys = go
  where
  go cur =
    let
      okFac k =
        let
          ps = swapPartnersOf reachByFac swapNodes allRawFacKeys k
          myGroup = map (kindGroup <<< _.kind) (Map.lookup k cur)
          partnersOk = Array.all (\p -> Map.member p cur && map (kindGroup <<< _.kind) (Map.lookup p cur) == myGroup) ps
          mySwaps = Set.intersection (fromMaybe Set.empty (Map.lookup k reachByFac)) swapNodes
          noOrphanSwap = Array.all
            (\(Tuple sFn sParam) ->
              case Map.lookup sFn analyses >>= \a -> Map.lookup sParam a.usage of
                Just u ->
                  Array.all
                    (\swP ->
                      Array.any (\k2 -> Set.member (Tuple sFn swP) (fromMaybe Set.empty (Map.lookup k2 directReachByFac)))
                        (Set.toUnfoldable (Map.keys cur) :: Array (Tuple String String)))
                    (Set.toUnfoldable u.swappedWith :: Array String)
                Nothing -> false)
            (Set.toUnfoldable mySwaps :: Array (Tuple String String))
        in partnersOk && noOrphanSwap
      next = Map.filterKeys okFac cur
    in if Map.size next == Map.size cur then cur else go next

-- Coinductive greatest-fixpoint refinement for ElemInt32 vs ElemInt64.
refineProvenInt32Factories
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String Int32FnData
  -> Map (Tuple String String) (Set (Tuple String String))
  -> Set (Tuple String String)
  -> Array (Tuple String String)
  -> Map (Tuple String String) FactoryEntry
  -> Set (Tuple String String)
  -> Set (Tuple String String)
refineProvenInt32Factories modNameStr allAnalyzedFns analyses fnDataMap reachByFac swapNodes allRawFacKeys validFacs = go
  where
  go candFacs
    | Set.isEmpty candFacs = candFacs
    | otherwise =
        let
          assumedAll = reachableFromRoots analyses candFacs
          proven = proveModuleInt32 modNameStr allAnalyzedFns analyses fnDataMap assumedAll
          exprOk fnName e = case e of
            GoInt n -> isSignedInt32 n
            GoCall (GoVar "int64") [ inner ] -> isInt32TypedExpr inner
            GoVar v -> Set.member v (fromMaybe Set.empty (Map.lookup fnName proven.provenVars))
            GoCall (GoSelector (GoVar "gopurs_runtime") m) args -> isUncondInt32Runtime m args
            GoCall (GoRef (SymbolReference sym)) _ | sym.owner == ("generated/" <> modNameStr) -> Set.member sym.name proven.provenRets
            _ -> isGuardedMulCall e

          nodePokesOk (Tuple fnName r) =
            case Map.lookup fnName analyses >>= \a -> Map.lookup r a.usage of
              Just u ->
                Array.all (\pv -> Set.member pv (fromMaybe Set.empty (Map.lookup fnName proven.provenVars))) u.pokeValVars
              Nothing -> false

          nodeHasFreeze (Tuple fnName r) =
            case Map.lookup fnName analyses >>= \a -> Map.lookup r a.usage of
              Just u -> u.hasFreeze
              Nothing -> false

          facOk k@(Tuple fnName _) =
            case Map.lookup k validFacs of
              Just { fac } ->
                let
                  initOk = case fac of
                    FacReplicateInt _ x -> exprOk fnName x
                    FacRangeInt lo hi -> exprOk fnName lo && exprOk fnName hi
                    _ -> false
                  reach = fromMaybe Set.empty (Map.lookup k reachByFac)
                  reachArr = Set.toUnfoldable reach :: Array (Tuple String String)
                  -- Keep constant GoCachedValue CAF lookup tables as []int64 so
                  -- repeated BorrowIntArray calls stay zero-copy; allow runtime-
                  -- allocated non-CAF frozen STArrays to stay compact []int32.
                  isCachedFac = String.stripPrefix (Pattern "__cached__:") fnName /= Nothing
                  freezeOk = not isCachedFac || not (Array.any nodeHasFreeze reachArr)
                  allReachOk = freezeOk && Array.all nodePokesOk reachArr
                  localSwapsIn = case Map.lookup fnName analyses >>= \a -> Map.lookup (snd k) a.usage of
                    Just u -> Array.all (\sw -> Set.member (Tuple fnName sw) candFacs) (Set.toUnfoldable u.swappedWith :: Array String)
                    Nothing -> false
                  -- Transitive swap partners (e.g. prev/curr ping-pong buffers) must agree on ElemInt32 vs ElemInt64.
                  partnersStillIn = Array.all (\p -> Set.member p candFacs) (swapPartnersOf reachByFac swapNodes allRawFacKeys k)
                in initOk && allReachOk && localSwapsIn && partnersStillIn
              Nothing -> false

          nextCands = Set.filter facOk candFacs
        in
          if Set.size nextCands == Set.size candFacs then candFacs
          else go nextCands

-- Read-only factories: zero pokes anywhere in the transitive reachable region (including swap partners).
-- Safe for STArrayThaw* to alias the immutable source slice directly without cloning.
collectReadOnlyLocals
  :: Map String FnAnalysis
  -> Map (Tuple String String) (Set (Tuple String String))
  -> Map (Tuple String String) FactoryEntry
  -> Map String (Set String)
collectReadOnlyLocals analyses reachByFac validFacs =
  foldl
    (\acc (Tuple k@(Tuple fnName localVar) _) ->
      let
        reach = fromMaybe Set.empty (Map.lookup k reachByFac)
        isRo = Array.all
          (\(Tuple rFn rRoot) -> case Map.lookup rFn analyses >>= \a -> Map.lookup rRoot a.usage of
            Just u -> not u.hasPoke
            Nothing -> false)
          (Set.toUnfoldable reach :: Array (Tuple String String))
      in
        if isRo then Map.alter (\cur -> Just (Set.insert localVar (fromMaybe Set.empty cur))) fnName acc
        else acc)
    Map.empty
    (Map.toUnfoldable validFacs :: Array (Tuple (Tuple String String) FactoryEntry))

buildFinalLocalSpecs
  :: Set (Tuple String String)
  -> Map (Tuple String String) FactoryEntry
  -> Map String (Map String SliceElemKind)
buildFinalLocalSpecs provenInt32Facs validFacs =
  foldl
    (\acc (Tuple k@(Tuple fnName localVar) entry) ->
      let
        finalKind =
          if entry.kind == ElemInt32 && not (Set.member k provenInt32Facs) then ElemInt64
          else entry.kind
      in Map.alter (\cur -> Just (Map.insert localVar finalKind (fromMaybe Map.empty cur))) fnName acc)
    Map.empty
    (Map.toUnfoldable validFacs :: Array (Tuple (Tuple String String) FactoryEntry))

runCaseA :: String -> Array GoDecl -> Array GoDecl
runCaseA modNameStr decls =
  let
    moduleFns = collectModuleFns modNameStr decls
    cachedFns = collectCachedFns modNameStr decls
    allAnalyzedFns = Map.union moduleFns cachedFns
    analyses = map (analyzeFunction modNameStr moduleFns) allAnalyzedFns
    hasAnyFactory = Array.any (\a -> not (Map.isEmpty a.factories)) (Array.fromFoldable (Map.values analyses))
  in
    if not hasAnyFactory then decls
    else
      let
        allKinds = [ ElemInt32, ElemInt64, ElemFloat64, ElemBool, ElemValue ]
        safeByKind = Map.fromFoldable (map (\k -> Tuple k (computeSafeParamsForKind analyses k)) allKinds)
        rawValidFacs = collectInitialValidFactories analyses safeByKind
        fnDataMap = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple fnName fn) ->
            map (\a -> Tuple fnName (collectInt32FnData modNameStr moduleFns a.rootMap fn)) (Map.lookup fnName analyses))
          (Map.toUnfoldable allAnalyzedFns :: Array (Tuple String FnDeclRec))
        rawFacKeys = Set.toUnfoldable (Map.keys rawValidFacs) :: Array (Tuple String String)
        reachByFac = Map.fromFoldable (map (\k -> Tuple k (reachableFromRoots analyses (Set.singleton k))) rawFacKeys)
        directReachByFac = Map.fromFoldable (map (\k -> Tuple k (reachableDirectFromRoots analyses (Set.singleton k))) rawFacKeys)
        swapNodes = collectSwapNodes analyses
        rawValidFacs1 = filterUnsoundSwapFactories analyses reachByFac directReachByFac swapNodes rawFacKeys rawValidFacs
        int32Candidates0 = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple k entry) -> if entry.kind == ElemInt32 then Just k else Nothing)
          (Map.toUnfoldable rawValidFacs1 :: Array (Tuple (Tuple String String) FactoryEntry))
        provenInt32Facs = refineProvenInt32Factories modNameStr allAnalyzedFns analyses fnDataMap reachByFac swapNodes rawFacKeys rawValidFacs1 int32Candidates0
        readOnlyLocals = collectReadOnlyLocals analyses reachByFac rawValidFacs1
        finalLocals = buildFinalLocalSpecs provenInt32Facs rawValidFacs1
      in
        if Map.isEmpty finalLocals then decls
        else pruneDeadLocals modNameStr (applySpecializations modNameStr decls moduleFns analyses finalLocals readOnlyLocals Map.empty)

-- ============================================================================
-- Case B: Non-Resizing Phase Call Specialization (e.g. Huffman merge, Sudoku empties)
-- ============================================================================

-- Compute which `(fnName, paramName)` transitively perform at least one STArray access of `kind`.
computeTransitiveAccessForKind
  :: Map String FnAnalysis
  -> SliceElemKind
  -> Set (Tuple String String)
  -> Set (Tuple String String)
computeTransitiveAccessForKind analyses kind safeSet = fixAcc seed
  where
  allowedFns = allowedSliceFnsForKind kind
  seed = Set.filter
    (\(Tuple fnName p) ->
      case Map.lookup fnName analyses >>= \a -> Map.lookup p a.usage of
        Just u -> not (Set.isEmpty (Set.intersection u.sliceFns allowedFns))
        Nothing -> false)
    safeSet

  fixAcc cur =
    let
      next = Set.filter
        (\k@(Tuple fnName p) ->
          Set.member k cur || case Map.lookup fnName analyses >>= \a -> Map.lookup p a.usage of
            Just u ->
              Array.any (\edge ->
                case Map.lookup edge.callee analyses >>= \ca -> Map.lookup edge.paramIdx ca.paramIdxToName of
                  Just pName -> Set.member (Tuple edge.callee pName) cur
                  Nothing -> false) u.passedTo
                || Array.any (\sw -> Set.member (Tuple fnName sw) cur) (Set.toUnfoldable u.swappedWith :: Array String)
            Nothing -> false)
        safeSet
    in if Set.size next == Set.size cur then cur else fixAcc next

-- For ElemInt32 in Case B, ensure no transitive poke can promote int32 -> int64.
computeInt32SafeCaseB
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String Int32FnData
  -> Set (Tuple String String)
computeInt32SafeCaseB modNameStr moduleFns analyses fnDataMap = fixNoPromote s0
  where
  s0 = computeSafeParamsForKind analyses ElemInt32
  proven = proveModuleInt32 modNameStr moduleFns analyses fnDataMap s0

  okNode (Tuple fnName p) =
    case Map.lookup fnName analyses >>= \a -> Map.lookup p a.usage of
      Just u ->
        not u.hasPoke
          || Array.all (\pv -> Set.member pv (fromMaybe Set.empty (Map.lookup fnName proven.provenVars))) u.pokeValVars
      Nothing -> false

  fixNoPromote cur =
    let
      next = Set.filter
        (\k@(Tuple fnName p) ->
          okNode k && case Map.lookup fnName analyses >>= \a -> Map.lookup p a.usage of
            Just u ->
              Array.all (\edge ->
                case Map.lookup edge.callee analyses >>= \ca -> Map.lookup edge.paramIdx ca.paramIdxToName of
                  Just pName -> Set.member (Tuple edge.callee pName) cur
                  Nothing -> false) u.passedTo
                && Array.all (\sw -> Set.member (Tuple fnName sw) cur) (Set.toUnfoldable u.swappedWith :: Array String)
            Nothing -> false)
        cur
    in if Set.size next == Set.size cur then cur else fixNoPromote next

runCaseB :: String -> Array GoDecl -> Array GoDecl
runCaseB modNameStr decls =
  let
    moduleFns = collectModuleFns modNameStr decls
    analyses = map (analyzeFunction modNameStr moduleFns) moduleFns
    fnDataMap = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple fnName fn) ->
        map (\a -> Tuple fnName (collectInt32FnData modNameStr moduleFns a.rootMap fn)) (Map.lookup fnName analyses))
      (Map.toUnfoldable moduleFns :: Array (Tuple String FnDeclRec))

    -- Determine which `(fnName, paramIdx)` can be specialized to a unique SliceElemKind by Case B.
    candidateKinds = [ ElemValue, ElemBool, ElemFloat64, ElemInt32 ]
    int32SafeCaseB = computeInt32SafeCaseB modNameStr moduleFns analyses fnDataMap

    caseBEligible :: Map (Tuple String Int) SliceElemKind
    caseBEligible = foldl
      (\acc kind ->
        let
          safeSet = if kind == ElemInt32 then int32SafeCaseB else computeSafeParamsForKind analyses kind
          activeSet = computeTransitiveAccessForKind analyses kind safeSet
        in foldl
          (\a (Tuple fnName pName) ->
            case Map.lookup fnName analyses >>= \an -> Map.lookup pName an.valueParams of
              Just idx | not (Map.member (Tuple fnName idx) a) -> Map.insert (Tuple fnName idx) kind a
              _ -> a)
          acc
          (Set.toUnfoldable activeSet :: Array (Tuple String String)))
      Map.empty
      candidateKinds
  in
    if Map.isEmpty caseBEligible then decls
    else
      let
        -- Only wrap top-level phase calls (outside loops) in non-specialized callers
        -- where the callee is not already called with a specialized slice for that param.
        ownerTag = "generated/" <> modNameStr
        wrapped = foldl
          (\st d -> case d of
            GoFunctionDecl fn | fn.name.owner == ownerTag && not (String.contains (Pattern "__gopurs_sl_") fn.name.name) ->
              let res = wrapPhaseCallsInBody ownerTag moduleFns analyses caseBEligible fn
              in
                { decls: Array.snoc st.decls (GoFunctionDecl (fn { body = res.body }))
                , seeds: Map.union st.seeds res.seeds
                }
            other -> st { decls = Array.snoc st.decls other })
          { decls: [], seeds: Map.empty }
          decls
      in
        if Map.isEmpty wrapped.seeds then decls
        else
          let
            moduleFns1 = collectModuleFns modNameStr wrapped.decls
            analyses1 = map (analyzeFunction modNameStr moduleFns1) moduleFns1
          in applySpecializations modNameStr wrapped.decls moduleFns1 analyses1 Map.empty Map.empty wrapped.seeds

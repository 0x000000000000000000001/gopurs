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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis
  ( FactoryKind(..)
  , FnAnalysis
  , FnDeclRec
  , MatchedSTOp(..)
  , RootUsage
  , SliceElemKind(..)
  , SpecKey
  , analyzeFunction
  , collectInt32FnData
  , collectModuleFns
  , collectNonCallFnRefs
  , elemKindSliceFn
  , elemKindTag
  , elemKindToGoType
  , emitFactoryExpr
  , emptyRootUsage
  , factoryBaseKind
  , isGuardedMulCall
  , isInt32TypedExpr
  , isLocalLiftedName
  , isSignedInt32
  , isUncondInt32Runtime
  , matchFactoryCall
  , matchSTArrayIfElse
  , matchVarValueCopy
  , proveModuleInt32
  )

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls0 =
  let
    decls1 = runCaseA modNameStr decls0
  in
    runCaseB modNameStr decls1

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

cachedValueKey :: String -> String
cachedValueKey name = "__cached__:" <> name

collectCachedFns :: String -> Array GoDecl -> Map String FnDeclRec
collectCachedFns modNameStr decls =
  let ownerTag = "generated/" <> modNameStr
  in Map.fromFoldable $ Array.mapMaybe
    (\d -> case d of
      GoCachedValue b | b.identifier.owner == ownerTag ->
        Just (Tuple (cachedValueKey b.identifier.name) { name: b.identifier, params: [], result: b.goType, body: b.expression })
      _ -> Nothing)
    decls

runCaseA :: String -> Array GoDecl -> Array GoDecl
runCaseA modNameStr decls =
  let
    moduleFns = collectModuleFns modNameStr decls
    cachedFns = collectCachedFns modNameStr decls
    allAnalyzedFns = Map.union moduleFns cachedFns
    analyses = map (analyzeFunction modNameStr moduleFns) allAnalyzedFns
    -- Check if any factory exists at all before doing heavier analysis.
    hasAnyFactory = Array.any (\a -> not (Map.isEmpty a.factories)) (Array.fromFoldable (Map.values analyses))
  in
    if not hasAnyFactory then decls
    else
      let
        -- Collect all (fnName, rootVar) nodes and check reachability/safety per SliceElemKind.
        -- A param (fnName, paramVar) is safe for `kind` if its own RootUsage is compatible with `kind`
        -- AND every transitive `passedTo` target (and `swappedWith` partner) is safe for `kind`.
        allKinds = [ ElemInt32, ElemInt64, ElemFloat64, ElemBool, ElemValue ]
        safeParamsFor :: SliceElemKind -> Set (Tuple String String)
        safeParamsFor kind = fixSafe seed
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

        safeByKind :: Map SliceElemKind (Set (Tuple String String))
        safeByKind = Map.fromFoldable (map (\k -> Tuple k (safeParamsFor k)) allKinds)

        -- Determine all valid Case A local factories (initially using baseKind; ElemInt32 may downgrade to ElemInt64).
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

        kindGroup = case _ of
          ElemInt32 -> 0
          ElemInt64 -> 0
          ElemFloat64 -> 1
          ElemBool -> 2
          ElemValue -> 3

        -- Collect initial valid factories: Map (Tuple fnName localVar) { fac, baseKind }
        rawValidFacs :: Map (Tuple String String) { fac :: FactoryKind, kind :: SliceElemKind }
        rawValidFacs = Map.fromFoldable $ Array.concatMap
          (\(Tuple fnName a) ->
            Array.mapMaybe
              (\(Tuple v fk) ->
                let bk = factoryBaseKind fk
                in if isRootValidForKind fnName v bk then Just (Tuple (Tuple fnName v) { fac: fk, kind: bk })
                   else Nothing)
              (Map.toUnfoldable a.factories :: Array (Tuple String FactoryKind)))
          (Map.toUnfoldable analyses :: Array (Tuple String FnAnalysis))

        -- Coinductive greatest-fixpoint refinement for ElemInt32 vs ElemInt64!
        fnDataMap = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple fnName fn) ->
            map (\a -> Tuple fnName (collectInt32FnData modNameStr moduleFns a.rootMap fn)) (Map.lookup fnName analyses))
          (Map.toUnfoldable allAnalyzedFns :: Array (Tuple String FnDeclRec))

        -- Compute transitive closure of (fnName, rootVar) reached by a set of factory roots.
        reachableFrom :: Set (Tuple String String) -> Set (Tuple String String)
        reachableFrom seeds = expand seeds seeds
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
                            fromSwaps = map (\sw -> Tuple fnName sw) (Set.toUnfoldable u.swappedWith :: Array String)
                          in foldl (\s n -> if Set.member n visited then s else Set.insert n s) acc (fromCalls <> fromSwaps)
                        Nothing -> acc)
                    Set.empty
                    (Set.toUnfoldable frontier :: Array (Tuple String String))
                in expand (Set.union visited nexts) nexts

        -- Compute reachability map per valid factory and swap-linked factory groups.
        reachByFac :: Map (Tuple String String) (Set (Tuple String String))
        reachByFac = Map.fromFoldable $ map
          (\k -> Tuple k (reachableFrom (Set.singleton k)))
          (Set.toUnfoldable (Map.keys rawValidFacs) :: Array (Tuple String String))

        -- A factory k1 is swap-linked to factory k2 if k1 reaches some (fn, p1)
        -- that has a non-empty swappedWith set and k2 also reaches (fn, p1)
        -- (since reachableFrom already follows swappedWith edges).
        swapNodes :: Set (Tuple String String)
        swapNodes = Set.fromFoldable $ Array.concatMap
          (\(Tuple fnName a) ->
            Array.mapMaybe
              (\(Tuple r u) -> if Set.isEmpty u.swappedWith then Nothing else Just (Tuple fnName r))
              (Map.toUnfoldable a.usage :: Array (Tuple String RootUsage)))
          (Map.toUnfoldable analyses :: Array (Tuple String FnAnalysis))

        swapPartnersOf :: Tuple String String -> Array (Tuple String String)
        swapPartnersOf k =
          let
            mySwaps = Set.intersection (fromMaybe Set.empty (Map.lookup k reachByFac)) swapNodes
          in
            if Set.isEmpty mySwaps then []
            else Array.filter
              (\k2 ->
                k2 /= k
                  && not (Set.isEmpty (Set.intersection mySwaps (fromMaybe Set.empty (Map.lookup k2 reachByFac)))))
              (Set.toUnfoldable (Map.keys rawValidFacs) :: Array (Tuple String String))

        -- Also check that no call site passes a valid factory into a swapped param
        -- paired with a non-valid / unspecialized argument.
        rawValidFacs1 :: Map (Tuple String String) { fac :: FactoryKind, kind :: SliceElemKind }
        rawValidFacs1 = filterUnsoundSwaps rawValidFacs
          where
          filterUnsoundSwaps cur =
            let
              okFac k =
                let
                  ps = swapPartnersOf k
                  myGroup = map (kindGroup <<< _.kind) (Map.lookup k cur)
                  partnersOk = Array.all (\p -> Map.member p cur && map (kindGroup <<< _.kind) (Map.lookup p cur) == myGroup) ps
                  -- Check every direct passedTo call inside fnName: if callee param i has swappedWith,
                  -- ensure swapped partner args at the same call site are also in cur.
                  mySwaps = Set.intersection (fromMaybe Set.empty (Map.lookup k reachByFac)) swapNodes
                  noOrphanSwap = Array.all
                    (\(Tuple sFn sParam) ->
                      case Map.lookup sFn analyses >>= \a -> Map.lookup sParam a.usage of
                        Just u ->
                          Array.all
                            (\swP ->
                              Array.any (\k2 -> Set.member (Tuple sFn swP) (fromMaybe Set.empty (Map.lookup k2 reachByFac)))
                                (Set.toUnfoldable (Map.keys cur) :: Array (Tuple String String)))
                            (Set.toUnfoldable u.swappedWith :: Array String)
                        Nothing -> false)
                    (Set.toUnfoldable mySwaps :: Array (Tuple String String))
                in partnersOk && noOrphanSwap
              next = Map.filterKeys okFac cur
            in if Map.size next == Map.size cur then cur else filterUnsoundSwaps next

        int32Candidates0 :: Set (Tuple String String)
        int32Candidates0 = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple k entry) -> if entry.kind == ElemInt32 then Just k else Nothing)
          (Map.toUnfoldable rawValidFacs1 :: Array (Tuple (Tuple String String) { fac :: FactoryKind, kind :: SliceElemKind }))

        refineInt32 :: Set (Tuple String String) -> Set (Tuple String String)
        refineInt32 candFacs
          | Set.isEmpty candFacs = candFacs
          | otherwise =
              let
                assumedAll = reachableFrom candFacs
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
                      not u.hasFreeze
                        && Array.all (\pv -> Set.member pv (fromMaybe Set.empty (Map.lookup fnName proven.provenVars))) u.pokeValVars
                    Nothing -> false

                facOk k@(Tuple fnName _) =
                  case Map.lookup k rawValidFacs1 of
                    Just { fac } ->
                      let
                        initOk = case fac of
                          FacReplicateInt _ x -> exprOk fnName x
                          FacRangeInt lo hi -> exprOk fnName lo && exprOk fnName hi
                          _ -> false
                        reach = fromMaybe Set.empty (Map.lookup k reachByFac)
                        allReachOk = Array.all nodePokesOk (Set.toUnfoldable reach :: Array (Tuple String String))
                        localSwapsIn = case Map.lookup fnName analyses >>= \a -> Map.lookup (snd k) a.usage of
                          Just u -> Array.all (\sw -> Set.member (Tuple fnName sw) candFacs) (Set.toUnfoldable u.swappedWith :: Array String)
                          Nothing -> false
                        -- Transitive swap partners (e.g. prev/curr ping-pong buffers) MUST agree on ElemInt32 vs ElemInt64!
                        partnersStillIn = Array.all (\p -> Set.member p candFacs) (swapPartnersOf k)
                      in initOk && allReachOk && localSwapsIn && partnersStillIn
                    Nothing -> false

                nextCands = Set.filter facOk candFacs
              in
                if Set.size nextCands == Set.size candFacs then candFacs
                else refineInt32 nextCands

        provenInt32Facs = refineInt32 int32Candidates0

        -- Read-only factories: zero pokes anywhere in the transitive reachable region (including swap partners).
        -- Safe for STArrayThaw* to alias the immutable source slice directly without cloning!
        readOnlyLocals :: Map String (Set String)
        readOnlyLocals = foldl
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
          (Map.toUnfoldable rawValidFacs1 :: Array (Tuple (Tuple String String) { fac :: FactoryKind, kind :: SliceElemKind }))

        -- Final local factory specializations: Map fnName (Map localVar SliceElemKind)
        finalLocals :: Map String (Map String SliceElemKind)
        finalLocals = foldl
          (\acc (Tuple k@(Tuple fnName localVar) entry) ->
            let
              finalKind =
                if entry.kind == ElemInt32 && not (Set.member k provenInt32Facs) then ElemInt64
                else entry.kind
            in Map.alter (\cur -> Just (Map.insert localVar finalKind (fromMaybe Map.empty cur))) fnName acc)
          Map.empty
          (Map.toUnfoldable rawValidFacs1 :: Array (Tuple (Tuple String String) { fac :: FactoryKind, kind :: SliceElemKind }))
      in
        if Map.isEmpty finalLocals then decls
        else pruneDeadLocals modNameStr (applySpecializations modNameStr decls moduleFns analyses finalLocals readOnlyLocals Map.empty)

-- ============================================================================
-- Case B: Non-Resizing Phase Call Specialization (e.g. Huffman merge, Sudoku empties)
-- ============================================================================

runCaseB :: String -> Array GoDecl -> Array GoDecl
runCaseB modNameStr decls =
  let
    moduleFns = collectModuleFns modNameStr decls
    analyses = map (analyzeFunction modNameStr moduleFns) moduleFns
    fnDataMap = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple fnName fn) ->
        map (\a -> Tuple fnName (collectInt32FnData modNameStr moduleFns a.rootMap fn)) (Map.lookup fnName analyses))
      (Map.toUnfoldable moduleFns :: Array (Tuple String FnDeclRec))

    -- Determine which (fnName, paramIdx) can be specialized to a unique SliceElemKind by Case B.
    -- Require: safe, resize-free, has at least one direct or transitive STArray access of a single kind,
    -- and for ElemInt32 require either read-only OR all transitive pokes proven int32.
    candidateKinds = [ ElemValue, ElemBool, ElemFloat64, ElemInt32 ]

    safeParamsFor :: SliceElemKind -> Set (Tuple String String)
    safeParamsFor kind = fixSafe seed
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

    -- Compute which (fnName, paramName) transitively perform at least one STArray access of `kind`.
    hasTransitiveAccessFor :: SliceElemKind -> Set (Tuple String String) -> Set (Tuple String String)
    hasTransitiveAccessFor kind safeSet = fixAcc seed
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
                Nothing -> false)
            safeSet
        in if Set.size next == Set.size cur then cur else fixAcc next

    -- For ElemInt32 in Case B, ensure no transitive poke can promote int32 -> int64.
    int32SafeCaseB =
      let
        s0 = safeParamsFor ElemInt32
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
                  Nothing -> false)
              cur
          in if Set.size next == Set.size cur then cur else fixNoPromote next
      in fixNoPromote s0

    -- Map (fnName, paramIdx) -> SliceElemKind for Case B eligible params.
    caseBEligible :: Map (Tuple String Int) SliceElemKind
    caseBEligible = foldl
      (\acc kind ->
        let
          safeSet = if kind == ElemInt32 then int32SafeCaseB else safeParamsFor kind
          activeSet = hasTransitiveAccessFor kind safeSet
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
        -- Only wrap top-level phase calls (outside loops!) in non-specialized callers
        -- where the callee is NOT already called with a specialized slice for that param.
        ownerTag = "generated/" <> modNameStr
        wrapped = foldl
          (\st d -> case d of
            GoFunctionDecl fn | fn.name.owner == ownerTag && not (String.contains (Pattern "__gopurs_sl_") fn.name.name) ->
              let
                res = wrapPhaseCallsInBody ownerTag moduleFns analyses caseBEligible fn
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

-- Wrap non-loop phase calls `res := Exec_callee(..., arrVar)` (or `return Exec_callee(...)`)
-- with `if __st_cs := r.STArray<Kind>(arrVar); len(__st_cs) > 0 { ... Exec_callee__gopurs_sl(...) } else { ... }`.
wrapPhaseCallsInBody
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map (Tuple String Int) SliceElemKind
  -> FnDeclRec
  -> { body :: GoExpr, seeds :: Map SpecKey (Map Int SliceElemKind) }
wrapPhaseCallsInBody ownerTag moduleFns analyses caseBEligible callerFn =
  let
    res = goStmt false 0 Map.empty callerFn.body
  in { body: res.expr, seeds: res.seeds }
  where
  callerName = callerFn.name.name
  callerAnalysis = Map.lookup callerName analyses
  callerRootMap = fromMaybe Map.empty (map _.rootMap callerAnalysis)
  callerValParams = fromMaybe Map.empty (map _.valueParams callerAnalysis)
  isCallerEligibleParam arrVar =
    case Map.lookup arrVar callerRootMap of
      Just root -> case Map.lookup root callerValParams of
        Just pIdx -> Map.member (Tuple callerName pIdx) caseBEligible
        Nothing -> false
      Nothing -> false
  nonValueParams = Set.fromFoldable $ Array.mapMaybe
    (\(Tuple p ty) -> if goTypeToStr ty /= "gopurs_runtime.Value" then Just p else Nothing)
    callerFn.params

  findWrappableCall calleeSym args =
    if calleeSym.owner /= ownerTag || calleeSym.name == callerName then Nothing
    else case Map.lookup calleeSym.name moduleFns of
      Nothing -> Nothing
      Just calleeFn ->
        let
          rawPairs = Array.mapMaybe
            (\(Tuple i arg) -> case arg of
              GoVar arrVar
                | not (Set.member arrVar nonValueParams)
                , not (isCallerEligibleParam arrVar) ->
                    case Map.lookup (Tuple calleeSym.name i) caseBEligible of
                      Just kind -> Just { idx: i, arrVar, kind }
                      Nothing -> Nothing
              _ -> Nothing)
            (Array.mapWithIndex Tuple args)
          -- Ensure swapped param pairs of callee agree on kind (or drop mismatched swap pairs).
          pairMap = Map.fromFoldable (map (\p -> Tuple p.idx p.kind) rawPairs)
          calleeAn = Map.lookup calleeSym.name analyses
          pairs = Array.filter
            (\p -> case calleeAn of
              Just ca -> case Map.lookup p.idx ca.paramIdxToName >>= \pName -> Map.lookup pName ca.usage of
                Just u -> Array.all
                  (\swName -> case Map.lookup swName ca.valueParams of
                    Just swIdx -> Map.lookup swIdx pairMap == Just p.kind
                    Nothing -> false)
                  (Set.toUnfoldable u.swappedWith :: Array String)
                Nothing -> true
              Nothing -> true)
            rawPairs
        in
          if Array.null pairs then Nothing
          else Just { calleeFn, pairs }

  buildWrappedCall id seeds calleeSym calleeFn args pairs emitCallStmt =
    let
      specList = map (\p -> Tuple p.idx p.kind) pairs
      specMap = Map.fromFoldable specList
      cloneName = calleeSym.name <> "__gopurs_sl_" <> specTag specList
      cloneSym = calleeSym { name = cloneName }
      -- Deduplicate by (arrVar, kind) so passing the same array twice extracts once.
      uniqueVars = foldl
        (\acc p ->
          let k = Tuple p.arrVar p.kind
          in if Array.any (\e -> Tuple e.arrVar e.kind == k) acc then acc else Array.snoc acc p)
        []
        pairs
      varMap = Map.fromFoldable $ Array.mapWithIndex
        (\j p -> Tuple (Tuple p.arrVar p.kind) ("__st_cs_" <> show id <> "_" <> show j))
        uniqueVars
      extractDecls = Array.mapWithIndex
        (\j p ->
          let slVar = "__st_cs_" <> show id <> "_" <> show j
          in [ rawGo (slVar <> " := " <> elemKindSliceFn p.kind <> "(" <> p.arrVar <> ")")
             , rawGo ("_ = " <> slVar)
             ])
        uniqueVars
      condText = String.joinWith " && " $ Array.mapWithIndex
        (\j _ -> "len(__st_cs_" <> show id <> "_" <> show j <> ") > 0")
        uniqueVars
      newArgs = Array.mapWithIndex
        (\i arg -> case Map.lookup i specMap, arg of
          Just kind, GoVar arrVar -> case Map.lookup (Tuple arrVar kind) varMap of
            Just slVar -> GoVar slVar
            Nothing -> arg
          _, _ -> arg)
        args
      fastCall = GoCall (GoRef (SymbolReference cloneSym)) newArgs
      slowCall = GoCall (GoRef (SymbolReference calleeSym)) args
      seeds' = Map.insert (Tuple calleeSym.name specList) specMap seeds
      _ = calleeFn
    in
      { stmts: Array.concat extractDecls <> [ GoIfElse (rawGo condText) [ emitCallStmt fastCall ] [ emitCallStmt slowCall ] ]
      , nextId: id + 1
      , seeds: seeds'
      }

  goStmts inLoop id seeds ss = foldl
    (\st s ->
      let r = goStmt inLoop st.id st.seeds s
      in { stmts: st.stmts <> r.stmts, id: r.id, seeds: r.seeds })
    { stmts: [], id, seeds }
    ss

  goStmt inLoop id seeds stmt = case stmt of
    GoBlock ss ->
      let r = goStmts inLoop id seeds ss
      in { expr: GoBlock r.stmts, stmts: [ GoBlock r.stmts ], id: r.id, seeds: r.seeds }
    GoFor lbl ss ->
      -- Never wrap inside a loop (avoid per-iteration STArray* extraction; wrap at loop caller instead).
      let r = goStmts true id seeds ss
      in { expr: GoFor lbl r.stmts, stmts: [ GoFor lbl r.stmts ], id: r.id, seeds: r.seeds }
    GoForRange hdr ss ->
      let r = goStmts true id seeds ss
      in { expr: GoForRange hdr r.stmts, stmts: [ GoForRange hdr r.stmts ], id: r.id, seeds: r.seeds }
    GoIfElse c y n ->
      let
        ry = goStmts inLoop id seeds y
        rn = goStmts inLoop ry.id ry.seeds n
        e = GoIfElse c ry.stmts rn.stmts
      in { expr: e, stmts: [ e ], id: rn.id, seeds: rn.seeds }
    GoAssign lhs (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , Just { calleeFn, pairs } <- findWrappableCall sym args ->
          let
            w = buildWrappedCall id seeds sym calleeFn args pairs (\c -> GoMutate lhs c)
            declStmt = rawGo ("var " <> lhs <> " " <> goTypeToStr calleeFn.result)
            outStmts = [ declStmt, rawGo ("_ = " <> lhs) ] <> w.stmts
          in { expr: GoBlock outStmts, stmts: outStmts, id: w.nextId, seeds: w.seeds }
    GoMutate lhs (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , lhs /= "_"
      , Just { calleeFn, pairs } <- findWrappableCall sym args ->
          let w = buildWrappedCall id seeds sym calleeFn args pairs (\c -> GoMutate lhs c)
          in { expr: GoBlock w.stmts, stmts: w.stmts, id: w.nextId, seeds: w.seeds }
    GoReturn (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , Just { calleeFn, pairs } <- findWrappableCall sym args ->
          let w = buildWrappedCall id seeds sym calleeFn args pairs GoReturn
          in { expr: GoBlock w.stmts, stmts: w.stmts, id: w.nextId, seeds: w.seeds }
    other -> { expr: other, stmts: [ other ], id, seeds }

-- Prune unreachable `___gopurs_local*` functions left dead after specialization.
pruneDeadLocals :: String -> Array GoDecl -> Array GoDecl
pruneDeadLocals modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    collectRefs e = go Set.empty e
      where
      go acc = case _ of
        GoRef (SymbolReference sym) | sym.owner == ownerTag -> Set.insert sym.name acc
        GoBlock ss -> foldl go acc ss
        GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
        GoFor _ ss -> foldl go acc ss
        GoForRange _ ss -> foldl go acc ss
        GoReturn x -> go acc x
        GoAssign _ x -> go acc x
        GoMutate _ x -> go acc x
        GoCall f as -> foldl go (go acc f) as
        GoTypeApply f _ -> go acc f
        GoSelector x _ -> go acc x
        GoFuncBlock _ ss _ -> foldl go acc ss
        GoFuncLit _ ss r _ -> go (foldl go acc ss) r
        GoConstructor _ _ _ as -> foldl go acc as
        GoConstructorDict _ as -> foldl go acc as
        GoConstructorAccess x _ _ _ _ -> go acc x
        GoBoxStructPointer _ x -> go acc x
        GoBoxIntArray x -> go acc x
        GoUnboxIntArray x -> go acc x
        GoFreshFilterArray x -> go acc x
        GoStructValue _ _ as -> foldl go acc as
        GoRecordDict _ ps -> foldl (\a (Tuple _ x) -> go a x) acc ps
        GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ x) -> go a x) (go acc o) ps
        GoRecordUpdateDict o ps -> foldl (\a (Tuple _ x) -> go a x) (go acc o) ps
        GoRecordUpdateStatic o _ u1 u2 -> foldl (\a (Tuple _ x) -> go a x) (foldl (\a (Tuple _ x) -> go a x) (go acc o) u1) u2
        GoRecordAccess x _ -> go acc x
        GoStructAccess x _ -> go acc x
        GoRecordFieldAccess x _ -> go acc x
        GoRecordAccessStatic x _ _ -> go acc x
        GoBinOp _ l r -> go (go acc l) r
        GoPrefixOp _ x -> go acc x
        GoTypeAssertion x _ -> go acc x
        GoIndex x i -> go (go acc x) i
        GoIIFE _ b bd -> go (go acc b) bd
        GoLetRec bs bd -> go (foldl (\a (Tuple _ x) -> go a x) acc bs) bd
        GoBranch bs d -> go (foldl (\a (Tuple c v) -> go (go a c) v) acc bs) d
        _ -> acc
    fnRefs = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag -> Just (Tuple fn.name.name (collectRefs fn.body))
        _ -> Nothing)
      decls
    rootSeeds = foldl
      (\acc d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag && not (isLocalLiftedName fn.name.name) ->
          Set.union (Set.insert fn.name.name acc) (collectRefs fn.body)
        GoCachedValue b -> Set.union acc (collectRefs b.expression)
        GoInitDecl _ e -> Set.union acc (collectRefs e)
        _ -> acc)
      Set.empty
      decls
    bfs visited frontier
      | Set.isEmpty frontier = visited
      | otherwise =
          let
            nexts = foldl
              (\acc n ->
                let rs = fromMaybe Set.empty (Map.lookup n fnRefs)
                in Set.union acc (Set.difference rs visited))
              Set.empty
              (Set.toUnfoldable frontier :: Array String)
          in bfs (Set.union visited nexts) nexts
    live = bfs rootSeeds rootSeeds
  in
    Array.filter
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag && isLocalLiftedName fn.name.name ->
          Set.member fn.name.name live
        _ -> true)
      decls

-- ============================================================================
-- Specialization Rewriter & Clone Generator
-- ============================================================================

specTag :: Array (Tuple Int SliceElemKind) -> String
specTag pairs = String.joinWith "_" (map (\(Tuple i k) -> "p" <> show i <> elemKindTag k) pairs)

applySpecializations
  :: String
  -> Array GoDecl
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map String SliceElemKind)
  -> Map String (Set String)
  -> Map SpecKey (Map Int SliceElemKind)
  -> Array GoDecl
applySpecializations modNameStr decls moduleFns analyses localSpecs readOnlyLocals initialClones =
  let
    ownerTag = "generated/" <> modNameStr
    nonCallRefs = collectNonCallFnRefs modNameStr decls

    -- Determine which local-lifted functions can be specialized IN-PLACE:
    -- Every call site to `fnName` across the ENTIRE module must agree on the same non-empty spec,
    -- and `fnName` must never be referenced as a non-call value, and no Case B seed targets `fnName`.
    inPlaceSpecs :: Map String (Map Int SliceElemKind)
    inPlaceSpecs = computeInPlaceSpecs ownerTag decls moduleFns analyses localSpecs initialClones nonCallRefs

    -- Rewrite all existing declarations (applying `localSpecs` and `inPlaceSpecs`),
    -- collecting any needed clones `(calleeName, specList)` in a worklist!
    initWork = foldl
      (\st d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          let
            myLocals = fromMaybe Map.empty (Map.lookup fn.name.name localSpecs)
            myRo = fromMaybe Set.empty (Map.lookup fn.name.name readOnlyLocals)
            myParams = fromMaybe Map.empty (Map.lookup fn.name.name inPlaceSpecs)
          in
            if Map.isEmpty myLocals && Map.isEmpty myParams then
              st { decls = Array.snoc st.decls d }
            else
              let
                rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs fn.name.name myParams myLocals myRo fn
              in
                { decls: Array.snoc st.decls (GoFunctionDecl rew.fn)
                , needed: Map.union st.needed rew.neededClones
                }
        GoCachedValue b | b.identifier.owner == ownerTag ->
          let
            key = cachedValueKey b.identifier.name
            myLocals = fromMaybe Map.empty (Map.lookup key localSpecs)
            myRo = fromMaybe Set.empty (Map.lookup key readOnlyLocals)
          in
            if Map.isEmpty myLocals then
              st { decls = Array.snoc st.decls d }
            else
              let
                pseudoFn = { name: b.identifier, params: [], result: b.goType, body: b.expression }
                rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs key Map.empty myLocals myRo pseudoFn
              in
                { decls: Array.snoc st.decls (GoCachedValue (b { expression = rew.fn.body }))
                , needed: Map.union st.needed rew.neededClones
                }
        other -> st { decls = Array.snoc st.decls other })
      { decls: [], needed: initialClones }
      decls

    -- Expand clone worklist until fixpoint (handles self- and mutual-recursion cleanly).
    expandClones emitted pending
      | Map.isEmpty pending = emitted
      | otherwise =
          let
            entries = Map.toUnfoldable pending :: Array (Tuple SpecKey (Map Int SliceElemKind))
            step = foldl
              (\acc (Tuple key@(Tuple origName specList) specMap) ->
                if Map.member key acc.emitted then acc
                else case Map.lookup origName moduleFns of
                  Nothing -> acc
                  Just origFn ->
                    let
                      cloneName = origName <> "__gopurs_sl_" <> specTag specList
                      cloneFn0 = origFn { name = generated modNameStr cloneName }
                      myLocals = fromMaybe Map.empty (Map.lookup origName localSpecs)
                      myRo = fromMaybe Set.empty (Map.lookup origName readOnlyLocals)
                      rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs origName specMap myLocals myRo cloneFn0
                    in
                      { emitted: Map.insert key (GoFunctionDecl rew.fn) acc.emitted
                      , nextPending: Map.union acc.nextPending rew.neededClones
                      })
              { emitted, nextPending: Map.empty }
              entries
            unseen = Map.filterKeys (\k -> not (Map.member k step.emitted)) step.nextPending
          in expandClones step.emitted unseen

    allClones = expandClones Map.empty initWork.needed
    cloneDecls = Array.fromFoldable (Map.values allClones)
  in
    initWork.decls <> cloneDecls

computeInPlaceSpecs
  :: String
  -> Array GoDecl
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map String SliceElemKind)
  -> Map SpecKey (Map Int SliceElemKind)
  -> Set String
  -> Map String (Map Int SliceElemKind)
computeInPlaceSpecs ownerTag decls moduleFns analyses localSpecs initialClones nonCallRefs =
  let
    seedTargetFns = Set.fromFoldable (map fst (Set.toUnfoldable (Map.keys initialClones) :: Array SpecKey))
    -- Iterative forward propagation of param specializations for local-lifted functions.
    -- Any call site passing an unspecialized arg or conflicting kind poisons that (fnName, paramIdx)
    -- from in-place specialization (it will simply use a clone instead!).
    collectCallsWithSpec :: Map String (Map Int SliceElemKind) -> Map String (Array (Map Int SliceElemKind))
    collectCallsWithSpec curInPlace = foldl goDecl Map.empty decls
      where
      goDecl acc = case _ of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          let
            a = Map.lookup fn.name.name analyses
            rootMap = fromMaybe Map.empty (map _.rootMap a)
            myLocals = fromMaybe Map.empty (Map.lookup fn.name.name localSpecs)
            myParams = fromMaybe Map.empty (Map.lookup fn.name.name curInPlace)
            paramKinds = case a of
              Just an -> Map.fromFoldable $ Array.mapMaybe
                (\(Tuple idx k) -> map (\pName -> Tuple pName k) (Map.lookup idx an.paramIdxToName))
                (Map.toUnfoldable myParams :: Array (Tuple Int SliceElemKind))
              Nothing -> Map.empty
            rootKinds = Map.union myLocals paramKinds
            varKind v = Map.lookup v rootMap >>= \r -> Map.lookup r rootKinds
          in goExpr varKind acc fn.body
        GoCachedValue b | b.identifier.owner == ownerTag ->
          let
            key = cachedValueKey b.identifier.name
            a = Map.lookup key analyses
            rootMap = fromMaybe Map.empty (map _.rootMap a)
            myLocals = fromMaybe Map.empty (Map.lookup key localSpecs)
            varKind v = Map.lookup v rootMap >>= \r -> Map.lookup r myLocals
          in goExpr varKind acc b.expression
        GoCachedValue b -> goExpr (const Nothing) acc b.expression
        GoInitDecl _ e -> goExpr (const Nothing) acc e
        _ -> acc

      goExpr varKind acc = case _ of
        GoCall (GoRef (SymbolReference sym)) args | sym.owner == ownerTag && Map.member sym.name moduleFns ->
          let
            callSpec = Map.fromFoldable $ Array.mapMaybe
              (\(Tuple i arg) -> case arg of
                GoVar v -> map (\k -> Tuple i k) (varKind v)
                _ -> Nothing)
              (Array.mapWithIndex Tuple args)
            acc1 = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) callSpec)) sym.name acc
          in foldl (goExpr varKind) acc1 args
        GoBlock ss -> foldl (goExpr varKind) acc ss
        GoIfElse c y n -> foldl (goExpr varKind) (foldl (goExpr varKind) (goExpr varKind acc c) y) n
        GoFor _ ss -> foldl (goExpr varKind) acc ss
        GoForRange _ ss -> foldl (goExpr varKind) acc ss
        GoReturn e -> goExpr varKind acc e
        GoAssign _ e -> goExpr varKind acc e
        GoMutate _ e -> goExpr varKind acc e
        GoCall f args -> foldl (goExpr varKind) (goExpr varKind acc f) args
        GoFuncBlock _ ss _ -> foldl (goExpr varKind) acc ss
        GoFuncLit _ ss ret _ -> goExpr varKind (foldl (goExpr varKind) acc ss) ret
        GoTypeApply f _ -> goExpr varKind acc f
        GoSelector e _ -> goExpr varKind acc e
        GoConstructor _ _ _ args -> foldl (goExpr varKind) acc args
        GoConstructorDict _ args -> foldl (goExpr varKind) acc args
        GoConstructorAccess e _ _ _ _ -> goExpr varKind acc e
        GoBoxStructPointer _ e -> goExpr varKind acc e
        GoBoxIntArray e -> goExpr varKind acc e
        GoUnboxIntArray e -> goExpr varKind acc e
        GoFreshFilterArray e -> goExpr varKind acc e
        GoStructValue _ _ args -> foldl (goExpr varKind) acc args
        GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> goExpr varKind a e) acc ps
        GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> goExpr varKind a e) (goExpr varKind acc o) ps
        GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> goExpr varKind a e) (goExpr varKind acc o) ps
        GoRecordUpdateStatic o _ u1 u2 ->
          foldl (\a (Tuple _ e) -> goExpr varKind a e) (foldl (\a (Tuple _ e) -> goExpr varKind a e) (goExpr varKind acc o) u1) u2
        GoRecordAccess e _ -> goExpr varKind acc e
        GoStructAccess e _ -> goExpr varKind acc e
        GoRecordFieldAccess e _ -> goExpr varKind acc e
        GoRecordAccessStatic e _ _ -> goExpr varKind acc e
        GoBinOp _ l r -> goExpr varKind (goExpr varKind acc l) r
        GoPrefixOp _ e -> goExpr varKind acc e
        GoTypeAssertion e _ -> goExpr varKind acc e
        GoIndex e i -> goExpr varKind (goExpr varKind acc e) i
        GoIIFE _ b bd -> goExpr varKind (goExpr varKind acc b) bd
        GoLetRec bs bd -> goExpr varKind (foldl (\a (Tuple _ e) -> goExpr varKind a e) acc bs) bd
        GoBranch bs d -> goExpr varKind (foldl (\a (Tuple c v) -> goExpr varKind (goExpr varKind a c) v) acc bs) d
        _ -> acc

    -- Start optimistic for local-lifted functions, converge cleanly.
    step cur =
      let
        callsMap = collectCallsWithSpec cur
        next = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple fnName specs) ->
            if not (isLocalLiftedName fnName)
              || Set.member fnName nonCallRefs
              || Set.member fnName seedTargetFns
              || Array.null specs
            then Nothing
            else
              -- Keep param indices where every call passes the SAME SliceElemKind.
              case Array.index specs 0 of
                Nothing -> Nothing
                Just firstSpec ->
                  let
                    agreed = Map.fromFoldable $ Array.mapMaybe
                      (\(Tuple idx k) ->
                        if Array.all (\s -> Map.lookup idx s == Just k) specs then Just (Tuple idx k)
                        else Nothing)
                      (Map.toUnfoldable firstSpec :: Array (Tuple Int SliceElemKind))
                  in if Map.isEmpty agreed then Nothing else Just (Tuple fnName agreed))
          (Map.toUnfoldable callsMap :: Array (Tuple String (Array (Map Int SliceElemKind))))
      in if next == cur then cur else step next
  in
    step Map.empty

rewriteFunction
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map Int SliceElemKind)
  -> String
  -> Map Int SliceElemKind
  -> Map String SliceElemKind
  -> Set String
  -> FnDeclRec
  -> { fn :: FnDeclRec, neededClones :: Map SpecKey (Map Int SliceElemKind) }
rewriteFunction ownerTag moduleFns analyses inPlaceSpecs origName specParams specLocals readOnlyLocals fn =
  let
    rootMap = fromMaybe Map.empty (map _.rootMap (Map.lookup origName analyses))
    paramKinds = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple i (Tuple p _)) -> map (\k -> Tuple p k) (Map.lookup i specParams))
      (Array.mapWithIndex Tuple fn.params)
    rootKinds = Map.union specLocals paramKinds
    varRootKind v = do
      r <- Map.lookup v rootMap
      k <- Map.lookup r rootKinds
      pure (Tuple r k)
    varKind v = map snd (varRootKind v)

    newParams = Array.mapWithIndex
      (\i (Tuple p ty) -> case Map.lookup i specParams of
        Just k -> Tuple p (elemKindToGoType k)
        Nothing -> Tuple p ty)
      fn.params

    replaceSl slVar arrVar txt = String.replaceAll (Pattern (slVar <> "[")) (Replacement (arrVar <> "[")) txt

    goList cl ss = foldl
      (\st s ->
        let r = goExpr st.cl s
        in { ss: Array.snoc st.ss r.e, cl: r.cl })
      { ss: [], cl }
      ss

    goExpr cl expr = case expr of
      GoAssign lhs rhs
        | Just k <- Map.lookup lhs specLocals
        , Just fac <- matchFactoryCall rhs ->
            { e: GoAssign lhs (emitFactoryExpr (Set.member lhs readOnlyLocals) k fac), cl }
      GoRaw { text }
        | Just (Tuple lhs rhsVar) <- matchVarValueCopy text
        , Just k <- varKind rhsVar ->
            { e: rawGo ("var " <> lhs <> " " <> goTypeToStr (elemKindToGoType k) <> " = " <> rhsVar), cl }
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ]
        | Just (Tuple r _) <- varRootKind v ->
            { e: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar r ] ], cl }
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ]
        | Just (Tuple r k) <- varRootKind v ->
            let
              boxFn = case k of
                ElemInt32 -> "Int32Array"
                ElemInt64 -> "Int64Array"
                ElemFloat64 -> "FloatArray"
                ElemBool -> "BoolArray"
                ElemValue -> "Array"
            in { e: GoCall (GoSelector (GoVar "gopurs_runtime") boxFn) [ GoVar r ], cl }
      GoIfElse c y n
        | Just op <- matchSTArrayIfElse c y n -> case op of
            OpIntPoke { arrVar, idxVar, valVar, okVar }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    rhsPoke = if k == ElemInt32 then GoCall (GoVar "int32") [ GoVar valVar ] else GoVar valVar
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate (r <> "[" <> idxVar <> "]") rhsPoke
                      , GoMutate okVar (rawGo "true")
                      ]
                      []
                  in { e: newIf, cl }
            OpSimplePoke { arrVar, idxVar, valExpr, okVar }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  let
                    rv = goExpr cl valExpr
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate (r <> "[" <> idxVar <> "]") rv.e
                      , GoMutate okVar (rawGo "true")
                      ]
                      []
                  in { e: newIf, cl: rv.cl }
            OpIntPeekMaybe { arrVar, idxVar, resVar, sl32Var, fast32Text, sl64Var, fast64Text }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    bodyTxt = if k == ElemInt32 then replaceSl sl32Var r fast32Text else replaceSl sl64Var r fast64Text
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate resVar (rawGo bodyTxt) ]
                      []
                  in { e: newIf, cl }
            OpSimplePeekMaybe { arrVar, idxVar, resVar, slVar, fastText }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  let
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate resVar (rawGo (replaceSl slVar r fastText)) ]
                      []
                  in { e: newIf, cl }
            OpIntPeekDefault { arrVar, idxVar, valVar, defaultStmts }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    rd = goList cl defaultStmts
                    fastRhs = if k == ElemInt32 then rawGo ("int64(" <> r <> "[" <> idxVar <> "])") else rawGo (r <> "[" <> idxVar <> "]")
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate valVar fastRhs ]
                      rd.ss
                  in { e: newIf, cl: rd.cl }
            OpSimplePeekDefault { arrVar, idxVar, valVar, defaultStmts }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  let
                    rd = goList cl defaultStmts
                    newIf = GoIfElse
                      (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                      [ GoMutate valVar (rawGo (r <> "[" <> idxVar <> "]")) ]
                      rd.ss
                  in { e: newIf, cl: rd.cl }
            _ ->
              let
                rc = goExpr cl c
                ry = goList rc.cl y
                rn = goList ry.cl n
              in { e: GoIfElse rc.e ry.ss rn.ss, cl: rn.cl }
      GoCall (GoRef (SymbolReference sym)) args
        | sym.owner == ownerTag && Map.member sym.name moduleFns ->
            let
              ra = goList cl args
              callSpecList = Array.mapMaybe
                (\(Tuple i arg) -> case arg of
                  GoVar v -> map (\k -> Tuple i k) (varKind v)
                  _ -> Nothing)
                (Array.mapWithIndex Tuple ra.ss)
              callSpecMap = Map.fromFoldable callSpecList
            in
              if Array.null callSpecList then
                { e: GoCall (GoRef (SymbolReference sym)) ra.ss, cl: ra.cl }
              else if Map.lookup sym.name inPlaceSpecs == Just callSpecMap then
                { e: GoCall (GoRef (SymbolReference sym)) ra.ss, cl: ra.cl }
              else
                let
                  cloneName = sym.name <> "__gopurs_sl_" <> specTag callSpecList
                  cloneSym = sym { name = cloneName }
                  cl' = Map.insert (Tuple sym.name callSpecList) callSpecMap ra.cl
                in { e: GoCall (GoRef (SymbolReference cloneSym)) ra.ss, cl: cl' }
      GoBlock ss ->
        let r = goList cl ss
        in { e: GoBlock r.ss, cl: r.cl }
      GoIfElse c y n ->
        let
          rc = goExpr cl c
          ry = goList rc.cl y
          rn = goList ry.cl n
        in { e: GoIfElse rc.e ry.ss rn.ss, cl: rn.cl }
      GoFor lbl ss ->
        let r = goList cl ss
        in { e: GoFor lbl r.ss, cl: r.cl }
      GoForRange hdr ss ->
        let r = goList cl ss
        in { e: GoForRange hdr r.ss, cl: r.cl }
      GoReturn e ->
        let r = goExpr cl e
        in { e: GoReturn r.e, cl: r.cl }
      GoAssign k e ->
        let r = goExpr cl e
        in { e: GoAssign k r.e, cl: r.cl }
      GoMutate k e ->
        let r = goExpr cl e
        in { e: GoMutate k r.e, cl: r.cl }
      GoCall f args ->
        let
          rf = goExpr cl f
          ra = goList rf.cl args
        in { e: GoCall rf.e ra.ss, cl: ra.cl }
      GoTypeApply f tys ->
        let rf = goExpr cl f
        in { e: GoTypeApply rf.e tys, cl: rf.cl }
      GoSelector e s ->
        let r = goExpr cl e
        in { e: GoSelector r.e s, cl: r.cl }
      GoFuncBlock ps ss rt ->
        let r = goList cl ss
        in { e: GoFuncBlock ps r.ss rt, cl: r.cl }
      GoFuncLit ps ss ret rt ->
        let
          rs = goList cl ss
          rr = goExpr rs.cl ret
        in { e: GoFuncLit ps rs.ss rr.e rt, cl: rr.cl }
      GoConstructor t s tys args ->
        let ra = goList cl args
        in { e: GoConstructor t s tys ra.ss, cl: ra.cl }
      GoConstructorDict t args ->
        let ra = goList cl args
        in { e: GoConstructorDict t ra.ss, cl: ra.cl }
      GoConstructorAccess o s tys i b ->
        let r = goExpr cl o
        in { e: GoConstructorAccess r.e s tys i b, cl: r.cl }
      GoBoxStructPointer h e ->
        let r = goExpr cl e
        in { e: GoBoxStructPointer h r.e, cl: r.cl }
      GoBoxIntArray e ->
        let r = goExpr cl e
        in { e: GoBoxIntArray r.e, cl: r.cl }
      GoUnboxIntArray e ->
        let r = goExpr cl e
        in { e: GoUnboxIntArray r.e, cl: r.cl }
      GoFreshFilterArray e ->
        let r = goExpr cl e
        in { e: GoFreshFilterArray r.e, cl: r.cl }
      GoStructValue n tys args ->
        let ra = goList cl args
        in { e: GoStructValue n tys ra.ss, cl: ra.cl }
      GoRecordDict ty ps ->
        let r = goPairs cl ps
        in { e: GoRecordDict ty r.ps, cl: r.cl }
      GoRecordUpdateNative ty o ps ->
        let
          ro = goExpr cl o
          rp = goPairs ro.cl ps
        in { e: GoRecordUpdateNative ty ro.e rp.ps, cl: rp.cl }
      GoRecordUpdateDict o ps ->
        let
          ro = goExpr cl o
          rp = goPairs ro.cl ps
        in { e: GoRecordUpdateDict ro.e rp.ps, cl: rp.cl }
      GoRecordUpdateStatic o sz u1 u2 ->
        let
          ro = goExpr cl o
          r1 = goPairs ro.cl u1
          r2 = goPairs r1.cl u2
        in { e: GoRecordUpdateStatic ro.e sz r1.ps r2.ps, cl: r2.cl }
      GoRecordAccess o f ->
        let r = goExpr cl o
        in { e: GoRecordAccess r.e f, cl: r.cl }
      GoStructAccess o f ->
        let r = goExpr cl o
        in { e: GoStructAccess r.e f, cl: r.cl }
      GoRecordFieldAccess o f ->
        let r = goExpr cl o
        in { e: GoRecordFieldAccess r.e f, cl: r.cl }
      GoRecordAccessStatic o sz i ->
        let r = goExpr cl o
        in { e: GoRecordAccessStatic r.e sz i, cl: r.cl }
      GoBinOp op l r ->
        let
          rl = goExpr cl l
          rr = goExpr rl.cl r
        in { e: GoBinOp op rl.e rr.e, cl: rr.cl }
      GoPrefixOp op e ->
        let r = goExpr cl e
        in { e: GoPrefixOp op r.e, cl: r.cl }
      GoTypeAssertion e ty ->
        let r = goExpr cl e
        in { e: GoTypeAssertion r.e ty, cl: r.cl }
      GoIndex e i ->
        let
          re = goExpr cl e
          ri = goExpr re.cl i
        in { e: GoIndex re.e ri.e, cl: ri.cl }
      GoIIFE k b bd ->
        let
          rb = goExpr cl b
          rbd = goExpr rb.cl bd
        in { e: GoIIFE k rb.e rbd.e, cl: rbd.cl }
      GoLetRec bs bd ->
        let
          rbs = goPairs cl bs
          rbd = goExpr rbs.cl bd
        in { e: GoLetRec rbs.ps rbd.e, cl: rbd.cl }
      GoBranch bs d ->
        let
          rbs = foldl
            (\st (Tuple c v) ->
              let
                rc = goExpr st.cl c
                rv = goExpr rc.cl v
              in { bs: Array.snoc st.bs (Tuple rc.e rv.e), cl: rv.cl })
            { bs: [], cl }
            bs
          rd = goExpr rbs.cl d
        in { e: GoBranch rbs.bs rd.e, cl: rd.cl }
      other -> { e: other, cl }

    goPairs :: forall k. Map SpecKey (Map Int SliceElemKind) -> Array (Tuple k GoExpr) -> { ps :: Array (Tuple k GoExpr), cl :: Map SpecKey (Map Int SliceElemKind) }
    goPairs cl ps = foldl
      (\st (Tuple k e) ->
        let r = goExpr st.cl e
        in { ps: Array.snoc st.ps (Tuple k r.e), cl: r.cl })
      { ps: [], cl }
      ps

    rewritten = goExpr Map.empty fn.body
  in
    { fn: fn { params = newParams, body = rewritten.e }
    , neededClones: rewritten.cl
    }

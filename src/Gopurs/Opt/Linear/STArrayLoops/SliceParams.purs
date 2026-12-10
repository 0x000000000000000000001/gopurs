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
import Gopurs.Ast.Walk (foldGoExprChildren, mapGoExprChildren)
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
    collectRefs = go Set.empty
      where
      go acc = case _ of
        GoRef (SymbolReference sym) | sym.owner == ownerTag -> Set.insert sym.name acc
        other -> foldGoExprChildren go acc other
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
        other -> foldGoExprChildren (goExpr varKind) acc other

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

    callSpecOfArgs args = Array.mapMaybe
      (\(Tuple i arg) -> case arg of
        GoVar v -> map (\k -> Tuple i k) (varKind v)
        _ -> Nothing)
      (Array.mapWithIndex Tuple args)

    rw expr = case expr of
      GoAssign lhs rhs
        | Just k <- Map.lookup lhs specLocals
        , Just fac <- matchFactoryCall rhs ->
            GoAssign lhs (emitFactoryExpr (Set.member lhs readOnlyLocals) k fac)
      GoRaw { text }
        | Just (Tuple lhs rhsVar) <- matchVarValueCopy text
        , Just k <- varKind rhsVar ->
            rawGo ("var " <> lhs <> " " <> goTypeToStr (elemKindToGoType k) <> " = " <> rhsVar)
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ]
        | Just (Tuple r _) <- varRootKind v ->
            GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar r ] ]
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ]
        | Just (Tuple r k) <- varRootKind v ->
            let
              boxFn = case k of
                ElemInt32 -> "Int32Array"
                ElemInt64 -> "Int64Array"
                ElemFloat64 -> "FloatArray"
                ElemBool -> "BoolArray"
                ElemValue -> "Array"
            in GoCall (GoSelector (GoVar "gopurs_runtime") boxFn) [ GoVar r ]
      GoIfElse c y n
        | Just op <- matchSTArrayIfElse c y n -> case op of
            OpIntPoke { arrVar, idxVar, valVar, okVar }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    rhsPoke = if k == ElemInt32 then GoCall (GoVar "int32") [ GoVar valVar ] else GoVar valVar
                  in GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate (r <> "[" <> idxVar <> "]") rhsPoke
                    , GoMutate okVar (rawGo "true")
                    ]
                    []
            OpSimplePoke { arrVar, idxVar, valExpr, okVar }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate (r <> "[" <> idxVar <> "]") (rw valExpr)
                    , GoMutate okVar (rawGo "true")
                    ]
                    []
            OpIntPeekMaybe { arrVar, idxVar, resVar, sl32Var, fast32Text, sl64Var, fast64Text }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    bodyTxt = if k == ElemInt32 then replaceSl sl32Var r fast32Text else replaceSl sl64Var r fast64Text
                  in GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate resVar (rawGo bodyTxt) ]
                    []
            OpSimplePeekMaybe { arrVar, idxVar, resVar, slVar, fastText }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate resVar (rawGo (replaceSl slVar r fastText)) ]
                    []
            OpIntPeekDefault { arrVar, idxVar, valVar, defaultStmts }
              | Just (Tuple r k) <- varRootKind arrVar ->
                  let
                    fastRhs = if k == ElemInt32 then rawGo ("int64(" <> r <> "[" <> idxVar <> "])") else rawGo (r <> "[" <> idxVar <> "]")
                  in GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate valVar fastRhs ]
                    (map rw defaultStmts)
            OpSimplePeekDefault { arrVar, idxVar, valVar, defaultStmts }
              | Just (Tuple r _) <- varRootKind arrVar ->
                  GoIfElse
                    (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
                    [ GoMutate valVar (rawGo (r <> "[" <> idxVar <> "]")) ]
                    (map rw defaultStmts)
            _ -> GoIfElse (rw c) (map rw y) (map rw n)
      GoCall (GoRef (SymbolReference sym)) args
        | sym.owner == ownerTag && Map.member sym.name moduleFns ->
            let
              args' = map rw args
              callSpecList = callSpecOfArgs args'
              callSpecMap = Map.fromFoldable callSpecList
            in
              if Array.null callSpecList || Map.lookup sym.name inPlaceSpecs == Just callSpecMap then
                GoCall (GoRef (SymbolReference sym)) args'
              else
                let
                  cloneName = sym.name <> "__gopurs_sl_" <> specTag callSpecList
                in GoCall (GoRef (SymbolReference (sym { name = cloneName }))) args'
      other -> mapGoExprChildren rw other

    collectClones acc expr = case expr of
      GoAssign lhs rhs
        | Map.member lhs specLocals && matchFactoryCall rhs /= Nothing -> acc
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ]
        | varRootKind v /= Nothing -> acc
      GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ]
        | varRootKind v /= Nothing -> acc
      GoIfElse c y n
        | Just op <- matchSTArrayIfElse c y n -> case op of
            OpIntPoke { arrVar } | varRootKind arrVar /= Nothing -> acc
            OpSimplePoke { arrVar, valExpr } | varRootKind arrVar /= Nothing -> collectClones acc valExpr
            OpIntPeekMaybe { arrVar } | varRootKind arrVar /= Nothing -> acc
            OpSimplePeekMaybe { arrVar } | varRootKind arrVar /= Nothing -> acc
            OpIntPeekDefault { arrVar, defaultStmts } | varRootKind arrVar /= Nothing -> foldl collectClones acc defaultStmts
            OpSimplePeekDefault { arrVar, defaultStmts } | varRootKind arrVar /= Nothing -> foldl collectClones acc defaultStmts
            _ -> foldGoExprChildren collectClones acc expr
      GoCall (GoRef (SymbolReference sym)) args
        | sym.owner == ownerTag && Map.member sym.name moduleFns ->
            let
              acc1 = foldl collectClones acc args
              callSpecList = callSpecOfArgs args
              callSpecMap = Map.fromFoldable callSpecList
            in
              if Array.null callSpecList || Map.lookup sym.name inPlaceSpecs == Just callSpecMap then acc1
              else Map.insert (Tuple sym.name callSpecList) callSpecMap acc1
      other -> foldGoExprChildren collectClones acc other
  in
    { fn: fn { params = newParams, body = rw fn.body }
    , neededClones: collectClones Map.empty fn.body
    }

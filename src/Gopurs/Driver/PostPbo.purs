-- | Whole-program 3-stage Post-PBO `Purlog.Demand` pipeline for Release
-- | `--main` builds:
-- |   Stage 1: Run PBO (reusing cached backends where valid) and collect
-- |            unpruned `BackendModule`s in canonical dependency order.
-- |   Stage 2: Extract unpruned post-PBO `declRefs` (from fresh modules and
-- |            persisted `postpbo.json` for cached modules), solve whole-program
-- |            demand via shared `PureScript.Backend.Optimizer.PostPboDemand`,
-- |            and wake any cached module whose live/export demand grew.
-- |   Stage 3: Prune active modules with `pruneBackendModule` right before Go
-- |            codegen/opt while preserving unpruned `0..2.json` and `postpbo.json`
-- |            in `ModuleCache` and keeping unchanged `headerSafe` modules on the
-- |            fast reuse path.
module Gopurs.Driver.PostPbo
  ( PostPboBuildEnv
  , runPostPboBuild
  ) where

import Prelude

import Data.Array as Array
import Data.Either (hush)
import Data.Foldable (foldl, for_)
import Data.List (List(..), (:))
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, attempt, throwError)
import Effect.Class (liftEffect)
import Effect.Exception (error)
import Effect.Ref as Ref
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Cache.Modules as ModuleCache
import Gopurs.Cache.Wire as Wire
import Gopurs.Codegen.CodeGen as CodeGen
import Gopurs.Codegen.Emission (withDagEmitter)
import Gopurs.Codegen.ExprContext (ModuleFunctions)
import Gopurs.Driver.Cache (FrozenFFI)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Driver.Preparation (mapPreparationJobs, runPreparationJobs)
import Gopurs.Driver.Prepare (PreparedModules)
import Gopurs.Host.Metrics as Metrics
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import PureScript.Backend.Optimizer.Builder (BuildEnv, BuildObservation, BuildOptions)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ann, Import(..), Module(..), ModuleName(..))
import PureScript.Backend.Optimizer.Semantics (OptimizationProfile(..))
import PureScript.Backend.Optimizer.Semantics.Foreign (coreForeignSemantics)
import Purlog.Demand (DemandResult)

type Stage1Entry =
  { name :: String
  , coreFnModule :: Module Ann
  , backendMod :: BackendModule
  , optimizedCached :: Boolean
  }

type PostPboEmitEntry =
  { coreFnModule :: Module Ann
  , backendMod :: BackendModule
  , optimizedCached :: Boolean
  , postPbo :: ModuleCache.PostPboEmitSpec
  }

type PostPboBuildEnv =
  { config :: CompilerConfig
  , cache :: ModuleCache.ModuleCache
  , prepared :: PreparedModules
  , ffi :: Map String FrozenFFI
  , scheduleWrite :: Maybe (Aff Unit -> Aff Unit)
  , moduleRanks :: Map String Int
  , reusable :: Maybe (Array BackendModule)
  , restoredHeaders :: Map String BackendModule
  , prepareFresh :: Module Ann -> Aff (Module Ann)
  , materializeFresh :: Module Ann -> Aff (Module Ann)
  , checkedLookup :: Module Ann -> Aff (Maybe BackendModule) -> Aff (Maybe BackendModule)
  , attemptsRef :: Ref.Ref Int
  , codegenRef :: Ref.Ref Int
  , emissionMillisRef :: Ref.Ref Number
  , workerOwnersRef :: Ref.Ref (Map String (Maybe ModuleFunctions))
  , runBuilder
      :: OptimizationProfile
      -> Int
      -> ModuleCache.ModuleCache
      -> Map String BackendModule
      -> (Module Ann -> Aff (Module Ann))
      -> BuildObservation Aff
      -> (BuildEnv -> Module Ann -> BackendModule -> Aff Unit)
      -> BuildOptions Aff
      -> List (Module Ann)
      -> Aff Unit
  , entryDeps :: Module Ann -> BackendModule -> Set ModuleName
  , cachedDeps :: Module Ann -> BackendModule -> Set ModuleName
  }

type CachedState =
  { postPboWhole :: Boolean
  , postPboLiveDecls :: Set String
  , postPboExtDecls :: Set String
  }

type SolveResult =
  { demand :: DemandResult
  , inputsMap :: Map String PurlogDemand.PostPboModuleInput
  , materializedMap :: Map String Stage1Entry
  , wokenSet :: Set String
  , downstreamOfWoken :: Set String
  }

runPostPboBuild :: String -> PostPboBuildEnv -> Aff Unit
runPostPboBuild mainModule env = do
  entries <- collectStage1 env
  solved <- Metrics.measureVerbose "purlog post-pbo demand" \_ -> solveAndWake mainModule env entries
  emitStage3 env entries solved

collectStage1 :: PostPboBuildEnv -> Aff (Array Stage1Entry)
collectStage1 env = do
  collectedRef <- liftEffect (Ref.new ([] :: Array Stage1Entry))
  let
    recordEntry entry = liftEffect (Ref.modify_ (flip Array.snoc entry) collectedRef)
    recordCached coreFnModule backendMod =
      recordEntry { name: unwrap backendMod.name, coreFnModule, backendMod, optimizedCached: true }
    options :: BuildOptions Aff
    options =
      { directives: env.prepared.directives
      , analyzeCustom: \_ _ -> Nothing
      , foreignSemantics: coreForeignSemantics
      , traceIdents: Set.empty
      , rewriteLimit: env.config.rewriteLimit
      , onPrepareModule: \_ m -> do
          liftEffect (Ref.modify_ (_ + 1) env.attemptsRef)
          pure m
      , onSkipModule: \_ coreFnModule -> env.checkedLookup coreFnModule (ModuleCache.lookupBackend env.cache coreFnModule)
      , onCodegenModule: \bEnv coreFnModule backendMod _ -> do
          liftEffect do
            Ref.modify_ (_ + 1) env.codegenRef
            ModuleCache.recordOptimizedExports env.cache (unwrap backendMod.name) backendMod
          when (bEnv.moduleIndex `mod` 100 == 0) $ liftEffect $ Metrics.logVerbose $
            "[gopurs] optimize + emit: module " <> show (bEnv.moduleIndex + 1)
              <> "/" <> show bEnv.moduleCount <> " (" <> unwrap backendMod.name <> ")"
          recordEntry { name: unwrap backendMod.name, coreFnModule, backendMod, optimizedCached: false }
      }
  case env.reusable of
    Just previousBackends -> do
      liftEffect $ Metrics.logSummary $ "[gopurs] PBO cache: all " <> show (Array.length previousBackends) <> " backends validated; optimizer not started"
      Metrics.measureVerbose "cached module producer" \_ ->
        for_ (Array.zip (Array.fromFoldable env.prepared.modules) previousBackends) \(Tuple coreFnModule backendMod) ->
          recordCached coreFnModule backendMod
    Nothing -> Metrics.measureVerbose "PBO producer" \_ ->
      env.runBuilder Release env.config.optimizerJobs env.cache env.restoredHeaders env.prepareFresh
        { onSkipModule: \_ mod view -> env.checkedLookup mod (ModuleCache.lookupBackendWithReads env.cache mod view)
        , onReads: \_ mod reads -> ModuleCache.captureReads env.cache mod reads
        }
        (\_ -> recordCached) options env.prepared.modules
  collected <- liftEffect (Ref.read collectedRef)
  pure (Array.sortWith (\e -> fromMaybe 0 (Map.lookup e.name env.moduleRanks)) collected)

decodePriorPostPbo :: String -> Maybe PurlogDemand.CachedPostPboInfo
decodePriorPostPbo text = case Wire.read text of
  Just info | info.schema == PurlogDemand.postPboCacheSchema -> Just info
  _ -> Nothing

loadPriorPostPbo :: CompilerConfig -> ModuleCache.ModuleCache -> Array String -> Aff (Map String PurlogDemand.CachedPostPboInfo)
loadPriorPostPbo config cache names
  | Array.null names = pure Map.empty
  | cache.lazyContributions = do
      parts <- Cache.readParts cache.session names [ "postpbo" ]
      decoded <- runPreparationJobs config.prepareJobs (map (\p _ -> Tuple p.name (decodePriorPostPbo p.text)) parts)
      pure (Map.fromFoldable (Array.mapMaybe (\(Tuple name mb) -> map (Tuple name) mb) decoded))
  | otherwise = do
      pairs <- mapPreparationJobs config.prepareJobs (\name -> do
        mb <- ModuleCache.readPart (ModuleCache.prior cache name <> "postpbo.json") :: Aff (Maybe PurlogDemand.CachedPostPboInfo)
        pure (Tuple name (mb >>= \info -> if info.schema == PurlogDemand.postPboCacheSchema then Just info else Nothing))) names
      pure (Map.fromFoldable (Array.mapMaybe (\(Tuple name mb) -> map (Tuple name) mb) pairs))

loadFullCachedEntry :: PostPboBuildEnv -> Stage1Entry -> Aff Stage1Entry
loadFullCachedEntry env entry = do
  fullCoreFn <- env.materializeFresh entry.coreFnModule
  bodyEntry <- ModuleCache.readBodyEntry env.cache fullCoreFn
  case bodyEntry of
    Nothing -> throwError (error ("incremental cache: missing cached body for post-pbo wakeup: " <> entry.name))
    Just saved -> do
      dirs <- ModuleCache.readHeaderDirectives env.cache entry.name
      let
        fullBackend = saved.body
          { implementations = entry.backendMod.implementations
          , directives = fromMaybe entry.backendMod.directives dirs
          }
      pure (entry { coreFnModule = fullCoreFn, backendMod = fullBackend })

readFfiTexts :: Map String FrozenFFI -> Aff (Array String)
readFfiTexts ffi = do
  let entries = Array.fromFoldable (Map.values ffi)
  Array.catMaybes <$> traverse (\entry ->
    if entry.found then hush <$> attempt (FS.readTextFile UTF8 entry.file) else pure Nothing) entries

computeDownstreamOfWoken
  :: Set String
  -> Array Stage1Entry
  -> Map String PurlogDemand.PostPboModuleInput
  -> Set String
computeDownstreamOfWoken wokenSet cachedEntries inputsMap
  | Set.isEmpty wokenSet = Set.empty
  | otherwise =
      let
        cachedNames = Set.fromFoldable (map _.name cachedEntries)
        addEdges acc entry =
          let
            Module cm = entry.coreFnModule
            importDeps = map (\(Import _ mn) -> unwrap mn) cm.imports
            refDeps = case Map.lookup entry.name inputsMap of
              Nothing -> []
              Just inp -> Array.concatMap (\refs -> Array.mapMaybe (\r -> if r.mod /= entry.name then Just r.mod else Nothing) refs) (Array.fromFoldable (Map.values inp.facts.declRefs))
            addOne m dep = Map.insertWith Set.union dep (Set.singleton entry.name) m
          in
            foldl addOne acc (importDeps <> refDeps)
        reverseDeps = foldl addEdges Map.empty cachedEntries
        go Nil seen = seen
        go (cur : pending) seen =
          let
            nexts = fromMaybe Set.empty (Map.lookup cur reverseDeps)
            step st n =
              if Set.member n st.seen || not (Set.member n cachedNames) then st
              else { pending: n : st.pending, seen: Set.insert n st.seen }
            res = foldl step { pending, seen } nexts
          in go res.pending res.seen
        reached = go (Set.toUnfoldable wokenSet :: List String) wokenSet
      in
        Set.difference reached wokenSet

solveAndWake :: String -> PostPboBuildEnv -> Array Stage1Entry -> Aff SolveResult
solveAndWake mainModule env entries = do
  ffiTexts <- readFfiTexts env.ffi
  let
    entryByName = Map.fromFoldable (map (\e -> Tuple e.name e) entries)
    orderedNames = map _.name entries
    freshEntries = Array.filter (not <<< _.optimizedCached) entries
    cachedEntries = Array.filter _.optimizedCached entries
  priorPostPbo <- loadPriorPostPbo env.config env.cache (map _.name cachedEntries)
  freshInputsArr <- runPreparationJobs env.config.prepareJobs
    (map (\e _ -> Tuple e.name (PurlogDemand.extractPostPboModuleInput e.coreFnModule e.backendMod)) freshEntries)
  let
    missingCached = Array.filter (\e -> not (Map.member e.name priorPostPbo)) cachedEntries
  missingLoaded <- traverse (\e -> do
    full <- loadFullCachedEntry env e
    pure (Tuple e.name { full, input: PurlogDemand.extractPostPboModuleInput full.coreFnModule full.backendMod })) missingCached
  let
    initialInputs = Map.union
      (Map.fromFoldable freshInputsArr)
      (Map.union
        (Map.mapMaybeWithKey (\name info -> Just (PurlogDemand.postPboModuleInputFromCached name info)) priorPostPbo)
        (Map.fromFoldable (map (\(Tuple name r) -> Tuple name r.input) missingLoaded)))
    initialMaterialized = Map.fromFoldable (map (\(Tuple name r) -> Tuple name r.full) missingLoaded)
    emptyState :: CachedState
    emptyState = { postPboWhole: false, postPboLiveDecls: Set.empty, postPboExtDecls: Set.empty }
    cachedStates :: Map String CachedState
    cachedStates = Map.fromFoldable $ map (\e -> case Map.lookup e.name priorPostPbo of
      Just info -> Tuple e.name
        { postPboWhole: info.postPboWhole
        , postPboLiveDecls: info.postPboLiveDecls
        , postPboExtDecls: info.postPboExtDecls
        }
      Nothing -> Tuple e.name emptyState) cachedEntries
    resolveLoop inputsMap materializedMap wokenSoFar = do
      let
        orderedInputs = Array.mapMaybe (\n -> Map.lookup n inputsMap) orderedNames
        demand = PurlogDemand.solvePostPboDemand mainModule ffiTexts orderedInputs
        wokenNow = Array.filter (\n -> not (Set.member n wokenSoFar)) (PurlogDemand.findWokenCachedModules demand cachedStates)
      if Array.null wokenNow then
        pure { demand, inputsMap, materializedMap, wokenSet: wokenSoFar }
      else do
        newlyLoaded <- traverse (\name -> case Map.lookup name materializedMap of
          Just already -> pure (Just (Tuple name { full: already, input: PurlogDemand.extractPostPboModuleInput already.coreFnModule already.backendMod }))
          Nothing -> case Map.lookup name entryByName of
            Nothing -> pure Nothing
            Just e -> do
              full <- loadFullCachedEntry env e
              pure (Just (Tuple name { full, input: PurlogDemand.extractPostPboModuleInput full.coreFnModule full.backendMod }))) wokenNow
        let
          loadedPairs = Array.catMaybes newlyLoaded
          nextMat = foldl (\m (Tuple n r) -> Map.insert n r.full m) materializedMap loadedPairs
          nextInputs = foldl (\m (Tuple n r) -> Map.insert n r.input m) inputsMap loadedPairs
          nextWoken = Set.union wokenSoFar (Set.fromFoldable wokenNow)
        resolveLoop nextInputs nextMat nextWoken
  solved <- resolveLoop initialInputs initialMaterialized Set.empty
  let
    downstream = computeDownstreamOfWoken solved.wokenSet cachedEntries solved.inputsMap
    needFull = Array.filter (\e ->
      not (Map.member e.name solved.materializedMap)
        && Set.member e.name downstream) cachedEntries
  extraFull <- traverse (\e -> Tuple e.name <$> loadFullCachedEntry env e) needFull
  let finalMat = foldl (\m (Tuple n full) -> Map.insert n full m) solved.materializedMap extraFull
  liftEffect $ Metrics.logVerbose (PurlogDemand.formatPostPboDemandSummary solved.demand)
  unless (Set.isEmpty solved.wokenSet) $ liftEffect $ Metrics.logVerbose $
    "[gopurs] purlog post-pbo wakeup: " <> show (Set.size solved.wokenSet)
      <> " cached module(s), downstream checked=" <> show (Set.size downstream)
  pure
    { demand: solved.demand
    , inputsMap: solved.inputsMap
    , materializedMap: finalMat
    , wokenSet: solved.wokenSet
    , downstreamOfWoken: downstream
    }

addRefDeps
  :: Map String Int
  -> Map String PurlogDemand.PostPboModuleInput
  -> String
  -> Set ModuleName
  -> Set ModuleName
addRefDeps moduleRanks inputsMap name base = case Map.lookup name inputsMap of
  Nothing -> base
  Just inp ->
    let
      myRank = fromMaybe 0 (Map.lookup name moduleRanks)
      addRef acc r =
        if r.mod /= name then
          case Map.lookup r.mod moduleRanks of
            Just rRank | rRank < myRank -> Set.insert (ModuleName r.mod) acc
            _ -> acc
        else acc
    in
      foldl (\acc refs -> foldl addRef acc refs) base (Map.values inp.facts.declRefs)

emitStage3 :: PostPboBuildEnv -> Array Stage1Entry -> SolveResult -> Aff Unit
emitStage3 env entries solved = do
  stubbed <- liftEffect (Ref.read env.cache.stubbedDynamic)
  let
    forceCheckSet = Set.union solved.wokenSet solved.downstreamOfWoken
    wokenArr = Set.toUnfoldable solved.wokenSet :: Array String
    rankAllowed myRank owner = case Map.lookup owner env.moduleRanks of
      Just r -> r < myRank
      Nothing -> false
    snapshotFor myRank allOwners owners =
      foldl
        (\acc owner ->
          if rankAllowed myRank owner then
            case Map.lookup owner allOwners of
              Just entry -> Map.insert owner entry acc
              Nothing -> acc
          else acc)
        Map.empty
        owners
    addWokenDeps name base =
      if Array.null wokenArr then base
      else
        let
          myRank = fromMaybe 0 (Map.lookup name env.moduleRanks)
          priorWoken = Array.mapMaybe (\w -> if rankAllowed myRank w then Just (ModuleName w) else Nothing) wokenArr
        in
          Set.union base (Set.fromFoldable priorWoken)
    emitOne :: PostPboEmitEntry -> Aff Unit
    emitOne entry = Metrics.accumulate env.emissionMillisRef \_ -> do
      let
        name = unwrap entry.backendMod.name
        myRank = fromMaybe 0 (Map.lookup name env.moduleRanks)
        targetBackend = entry.postPbo.emitBackend
      allOwners <- liftEffect (Ref.read env.workerOwnersRef)
      when (not entry.optimizedCached || entry.postPbo.forceReemit) do
        let initialOwners = snapshotFor myRank allOwners (CodeGen.workerOwners targetBackend)
        ModuleCache.warmWorkerSnapshot 1 env.cache initialOwners [ targetBackend ]
      let
        resolve backend = do
          let needed = CodeGen.workerOwners backend
          let filtered = snapshotFor myRank allOwners needed
          ModuleCache.resolveWorkerSnapshot (ModuleCache.readWorkerContribution env.cache) filtered backend
      result <- ModuleCache.emitWithPostPboAsync env.scheduleWrite resolve (Just entry.postPbo) env.cache env.ffi env.prepared.metadata "" entry.optimizedCached entry.coreFnModule entry.backendMod
      liftEffect (Ref.modify_ (Map.insert name (if result.deferred then Nothing else Just result.functions)) env.workerOwnersRef)
  withDagEmitter env.config.emission emitOne \enqueue ->
    for_ entries \entry -> do
      let
        resolved = fromMaybe entry (Map.lookup entry.name solved.materializedMap)
        isForceCheck = Set.member entry.name forceCheckSet
        input = fromMaybe (PurlogDemand.extractPostPboModuleInput resolved.coreFnModule resolved.backendMod) (Map.lookup entry.name solved.inputsMap)
        postPboInfo = PurlogDemand.cachedPostPboInfoFor solved.demand input
      if resolved.optimizedCached && not isForceCheck then do
        fastReused <-
          if Set.member entry.name env.cache.headerSafe then
            ModuleCache.tryReuseHeaderSafeFast env.cache resolved.backendMod
          else
            pure false
        if fastReused then
          liftEffect (Ref.modify_ (Map.insert entry.name Nothing) env.workerOwnersRef)
        else do
          let
            alreadyMaterialized = Map.member entry.name solved.materializedMap
            isHeaderStub =
              not alreadyMaterialized
                && (Set.member entry.name env.cache.headerSafe || Set.member entry.name stubbed)
            baseDeps = env.cachedDeps resolved.coreFnModule resolved.backendMod
            withRefs = addRefDeps env.moduleRanks solved.inputsMap entry.name baseDeps
          enqueue
            { name: resolved.backendMod.name
            , imports: addWokenDeps entry.name withRefs
            , value:
                { coreFnModule: resolved.coreFnModule
                , backendMod: resolved.backendMod
                , optimizedCached: true
                , postPbo:
                    { emitCoreFn: resolved.coreFnModule
                    , emitBackend: resolved.backendMod
                    , postPboKey: PurlogDemand.postPboStateHash solved.demand entry.name
                    , postPboInfo
                    , forceReemit: false
                    , needsLazyPrune: true
                    , needsBackendBody: isHeaderStub
                    , materializeCoreFn: if alreadyMaterialized then Nothing else Just env.materializeFresh
                    , pruneFallback: PurlogDemand.pruneBackendModule solved.demand
                    }
                }
            }
      else do
        let pruned = PurlogDemand.pruneBackendModule solved.demand resolved.coreFnModule resolved.backendMod
        let
          deps =
            if resolved.optimizedCached then env.cachedDeps pruned.coreFnMod pruned.backendMod
            else env.entryDeps pruned.coreFnMod pruned.backendMod
        enqueue
          { name: resolved.backendMod.name
          , imports: addWokenDeps entry.name deps
          , value:
              { coreFnModule: resolved.coreFnModule
              , backendMod: resolved.backendMod
              , optimizedCached: resolved.optimizedCached
              , postPbo:
                  { emitCoreFn: pruned.coreFnMod
                  , emitBackend: pruned.backendMod
                  , postPboKey: PurlogDemand.postPboStateHash solved.demand entry.name
                  , postPboInfo
                  , forceReemit: isForceCheck
                  , needsLazyPrune: false
                  , needsBackendBody: false
                  , materializeCoreFn: Nothing
                  , pruneFallback: PurlogDemand.pruneBackendModule solved.demand
                  }
              }
          }

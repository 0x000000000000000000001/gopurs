module Gopurs.Driver.Build (build, buildWithHeaders, buildWithHeadersAndWriter) where

import Prelude

import Data.Array as Array
import Data.Either (either)
import Data.Foldable (foldl, for_)
import Data.Int as Int
import Data.List (List)
import Data.List as List
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, attempt, forkAff, throwError)
import Effect.Exception (error)
import Effect.Aff.AVar as Avar
import Effect.Class (liftEffect)
import Effect.Ref as Ref
import Gopurs.Codegen.CodeGen as CodeGen
import Gopurs.Codegen.ExprContext (ModuleFunctions)
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Driver.Cache (FrozenFFI, Session, ReusedMemo)
import Gopurs.Cache.HeaderPreload as HeaderPreload
import Gopurs.Cache.Modules as ModuleCache
import Gopurs.Cache.Wire as Wire
import Gopurs.Driver.PostPbo as PostPbo
import Gopurs.Driver.Prepare (PreparedModules)
import Gopurs.Codegen.Emission (EmissionEntry, withDagEmitter)
import Gopurs.Host.Metrics as Metrics
import PureScript.Backend.Optimizer.Builder (BuildEnv, BuildOptions, BuildObservation, JobScheduler, ParallelStats, buildModulesWithObservationAndProfile, buildModulesParallelWithBindingLookupAndProfile)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ann, Import(..), Module(..), ModuleName(..))
import PureScript.Backend.Optimizer.Semantics.Foreign (coreForeignSemantics)
import PureScript.Backend.Optimizer.Semantics (OptimizationProfile(..))

type OptimizedModule =
  { coreFnModule :: Module Ann
  , backendMod :: BackendModule
  , optimizedCached :: Boolean
  }

build :: Session -> Map.Map String FrozenFFI -> CompilerConfig -> PreparedModules -> Set.Set String -> Maybe (String -> Aff (Maybe (Module Ann))) -> Set.Set String -> Ref.Ref (Map.Map String BackendModule) -> Map.Map String String -> Aff (Array ReusedMemo)
build = buildWithHeaders Nothing

buildWithHeaders :: Maybe (Aff (Maybe HeaderPreload.Reservoir)) -> Session -> Map.Map String FrozenFFI -> CompilerConfig -> PreparedModules -> Set.Set String -> Maybe (String -> Aff (Maybe (Module Ann))) -> Set.Set String -> Ref.Ref (Map.Map String BackendModule) -> Map.Map String String -> Aff (Array ReusedMemo)
buildWithHeaders = buildWithHeadersAndWriter Nothing

buildWithHeadersAndWriter :: Maybe (Aff Unit -> Aff Unit) -> Maybe (Aff (Maybe HeaderPreload.Reservoir)) -> Session -> Map.Map String FrozenFFI -> CompilerConfig -> PreparedModules -> Set.Set String -> Maybe (String -> Aff (Maybe (Module Ann))) -> Set.Set String -> Ref.Ref (Map.Map String BackendModule) -> Map.Map String String -> Aff (Array ReusedMemo)
buildWithHeadersAndWriter scheduleWrite pendingHeaders session ffi config preparedInput reusableModules materializePrepared headerSafe backends priorFfi = do
  initialized <- Metrics.measureVerbose "module cache keys" \_ -> ModuleCache.initialize config.prepareJobs session preparedInput reusableModules backends (Map.fromFoldable (map (\(Tuple name value) -> Tuple name value.digest) (Map.toUnfoldable ffi :: Array (Tuple String FrozenFFI)))) priorFfi headerSafe
  headerValues <- case pendingHeaders of
    Nothing -> pure Nothing
    Just pending -> Metrics.measureVerbose "module header preload join" \_ -> pending
  cache <- Metrics.measureVerbose "module header bytes" \_ ->
    ModuleCache.loadHeaderTextsWithPreload headerValues (initialized { lazyContributions = config.optimizerJobs > 1 })
  preparedReaders <- liftEffect (Ref.new Map.empty)
  readerMillis <- liftEffect (Ref.new 0.0)
  let prepared = preparedInput
  let
    moduleRanks = Map.fromFoldable (Array.mapWithIndex (\rank (Module m) -> Tuple (unwrap m.name) rank) (Array.fromFoldable prepared.modules))
    prepareFresh mod@(Module m) = do
      ModuleCache.warmImplementationInputs config.prepareJobs cache moduleRanks (unwrap m.name)
      materializeFresh mod
    materializeFresh mod@(Module m) = case materializePrepared of
      Nothing -> pure mod
      Just materialize | Set.member (unwrap m.name) reusableModules -> do
        let name = unwrap m.name
        previous <- liftEffect (Map.lookup name <$> Ref.read preparedReaders)
        case previous of
          Just value -> pure value
          Nothing -> Metrics.accumulate readerMillis \_ -> do
            unless (Map.member name cache.candidates) $ throwError (error ("incremental cache: missing prepared candidate: " <> name))
            restored <- materialize name
            case restored of
              Nothing -> throwError (error ("incremental cache: cannot prepare reader: " <> name))
              Just value
                -- Dev keys are TAST hashes and ``materialize`` already verified
                -- the source against one. Release keys remain the Wire hash of
                -- the prepared module and keep their stronger check.
                | prepared.devMode -> do
                    liftEffect (Ref.modify_ (Map.insert name value) preparedReaders)
                    pure value
                | otherwise -> do
                    fingerprint <- liftEffect (Wire.hashV2 value)
                    case Map.lookup name cache.keys of
                      Just keys | keys.prepared == fingerprint -> do
                        liftEffect (Ref.modify_ (Map.insert name value) preparedReaders)
                        pure value
                      _ -> throwError (error ("incremental cache: reader preparation changed: " <> name))
      _ -> pure mod
    checkedLookup (Module m) lookup = do
      value <- lookup
      case materializePrepared, value of
        Just _, Nothing | Set.member (unwrap m.name) reusableModules && Set.member (unwrap m.name) cache.headerSafe ->
          throwError (error ("incremental cache: unavailable prepared placeholder: " <> unwrap m.name))
        _, _ -> pure value
  reusable <- Metrics.measureVerbose "module cache all-hit lookup" \_ -> ModuleCache.lookupAll config.optimizerJobs cache prepared.modules
  restoredHeaders <- if config.optimizerJobs <= 1 then pure Map.empty else case reusable of
    Just _ -> pure Map.empty
    Nothing -> Metrics.measureVerbose "module header decode" \_ -> ModuleCache.lookupHeaders config.optimizerJobs cache prepared.modules
  workerOwnersRef <- liftEffect (Ref.new Map.empty)
  attemptsRef <- liftEffect (Ref.new 0)
  codegenRef <- liftEffect (Ref.new 0)
  emissionMillisRef <- liftEffect (Ref.new 0.0)
  let
    rankAllowed :: Int -> String -> Boolean
    rankAllowed myRank owner = case Map.lookup owner moduleRanks of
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

    emitOne :: OptimizedModule -> Aff Unit
    emitOne entry = Metrics.accumulate emissionMillisRef \_ -> do
      let
        name = unwrap entry.backendMod.name
        myRank = case Map.lookup name moduleRanks of
          Just r -> r
          Nothing -> 0
      allOwners <- liftEffect (Ref.read workerOwnersRef)
      let
        initialOwners = snapshotFor myRank allOwners (CodeGen.workerOwners entry.backendMod)
      unless entry.optimizedCached $
        ModuleCache.warmWorkerSnapshot 1 cache initialOwners [ entry.backendMod ]
      let
        resolve backend = do
          let needed = CodeGen.workerOwners backend
          let filtered = snapshotFor myRank allOwners needed
          ModuleCache.resolveWorkerSnapshot (ModuleCache.readWorkerContribution cache) filtered backend
      result <- ModuleCache.emitWithWorkerSnapshotAsync scheduleWrite resolve cache ffi prepared.metadata "" entry.optimizedCached entry.coreFnModule entry.backendMod
      liftEffect (Ref.modify_ (Map.insert name (if result.deferred then Nothing else Just result.functions)) workerOwnersRef)

    entryDeps :: Module Ann -> BackendModule -> Set.Set ModuleName
    entryDeps (Module cm) backendMod =
      let
        coreImports = Set.fromFoldable (map (\(Import _ mn) -> mn) cm.imports)
        workerDeps = Set.map ModuleName (CodeGen.workerOwners backendMod)
      in
        Set.union backendMod.imports (Set.union coreImports workerDeps)

    buildOptions :: (EmissionEntry OptimizedModule -> Aff Unit) -> BuildOptions Aff
    buildOptions enqueue =
      { directives: prepared.directives
      , analyzeCustom: \_ _ -> Nothing
      , foreignSemantics: coreForeignSemantics
      , traceIdents: Set.empty
      , rewriteLimit: config.rewriteLimit
      -- Attempts can be replayed; only finalised modules advance progress.
      , onPrepareModule: \_ m -> do
          liftEffect (Ref.modify_ (_ + 1) attemptsRef)
          pure m
       , onSkipModule: \_ coreFnModule -> checkedLookup coreFnModule (ModuleCache.lookupBackend cache coreFnModule)
      , onCodegenModule: \env coreFnModule backendMod _ -> do
          liftEffect do
            Ref.modify_ (_ + 1) codegenRef
            ModuleCache.recordOptimizedExports cache (unwrap backendMod.name) backendMod
          when (env.moduleIndex `mod` 100 == 0) $ liftEffect $ Metrics.logVerbose $
            "[gopurs] optimize + emit: module " <> show (env.moduleIndex + 1)
              <> "/" <> show env.moduleCount <> " (" <> unwrap backendMod.name <> ")"
          enqueue
            { name: backendMod.name
            , imports: entryDeps coreFnModule backendMod
            , value: { coreFnModule, backendMod, optimizedCached: false }
            }
      }

    changedList = Set.toUnfoldable cache.changedPrepared :: Array String
    cachedDeps coreFnModule backendMod =
      let
        name = unwrap backendMod.name
        base = entryDeps coreFnModule backendMod
      in
        if Set.member name cache.headerSafe || Array.null changedList then base
        else
          let
            myRank = case Map.lookup name moduleRanks of
              Just r -> r
              Nothing -> 0
            upstreamChanged = Array.mapMaybe
              (\c -> if rankAllowed myRank c then Just (ModuleName c) else Nothing)
              changedList
          in
            Set.union base (Set.fromFoldable upstreamChanged)
    postPboMain =
      if not config.devMode && config.explicitMain && not config.noPrune && not config.noPostPboDemand then
        config.mainModule
      else Nothing

  case postPboMain of
    Just mainModule ->
      PostPbo.runPostPboBuild mainModule
        { config, cache, prepared, ffi, scheduleWrite, moduleRanks, reusable, restoredHeaders
        , prepareFresh, materializeFresh, checkedLookup, attemptsRef, codegenRef, emissionMillisRef
        , workerOwnersRef, runBuilder, entryDeps, cachedDeps
        }
    Nothing ->
      runStandardBuild config cache prepared reusable restoredHeaders prepareFresh checkedLookup
        workerOwnersRef emitOne cachedDeps buildOptions

  attempts <- liftEffect (Ref.read attemptsRef)
  codegen <- liftEffect (Ref.read codegenRef)
  ModuleCache.report cache (List.length prepared.modules) codegen
  emissionMillis <- liftEffect (Ref.read emissionMillisRef)
  liftEffect $ Metrics.logVerbose $
    "[gopurs] generation + writes (cumulative batches): " <> show (Int.round emissionMillis) <> " ms"
  liftEffect $ Metrics.logSummary $
    "[gopurs] pbo module attempts: " <> show attempts <> ", codegen: " <> show codegen
  workerOwnerCount <- liftEffect (Map.size <$> Ref.read cache.priorWorkers)
  liftEffect $ Metrics.logVerbose $ "[gopurs] worker contributions: decoded=" <> show workerOwnerCount <> "/" <> show (List.length prepared.modules)
  readerCount <- liftEffect (Map.size <$> Ref.read preparedReaders)
  preparedMillis <- liftEffect (Ref.read readerMillis)
  liftEffect $ Metrics.logVerbose $ "[gopurs] prepare PBO readers: " <> show readerCount <> " modules, " <> show (Int.round preparedMillis) <> " ms"
  capsules <- liftEffect (Ref.read cache.priorCapsules)
  capsuleHits <- liftEffect (Ref.read cache.capsuleHits)
  capsuleCreated <- liftEffect (Ref.read cache.capsuleCreated)
  liftEffect $ Metrics.logVerbose $ "[gopurs] binding capsules: loaded=" <> show (Map.size (Map.mapMaybe identity capsules))
    <> ", attempted=" <> show (Map.size capsules) <> ", hits=" <> show capsuleHits <> ", created=" <> show capsuleCreated
  liftEffect (Array.fromFoldable <<< Map.values <$> Ref.read cache.reused)

runStandardBuild
  :: CompilerConfig
  -> ModuleCache.ModuleCache
  -> PreparedModules
  -> Maybe (Array BackendModule)
  -> Map.Map String BackendModule
  -> (Module Ann -> Aff (Module Ann))
  -> (Module Ann -> Aff (Maybe BackendModule) -> Aff (Maybe BackendModule))
  -> Ref.Ref (Map.Map String (Maybe ModuleFunctions))
  -> (OptimizedModule -> Aff Unit)
  -> (Module Ann -> BackendModule -> Set.Set ModuleName)
  -> ((EmissionEntry OptimizedModule -> Aff Unit) -> BuildOptions Aff)
  -> Aff Unit
runStandardBuild config cache prepared reusable restoredHeaders prepareFresh checkedLookup workerOwnersRef emitOne cachedDeps buildOptions =
  withDagEmitter config.emission emitOne \enqueue -> do
    let
      enqueueCached coreFnModule backendMod = do
        fastReused <- ModuleCache.tryReuseHeaderSafeFast cache backendMod
        if fastReused then
          liftEffect (Ref.modify_ (Map.insert (unwrap backendMod.name) Nothing) workerOwnersRef)
        else
          enqueue
            { name: backendMod.name, imports: cachedDeps coreFnModule backendMod, value: { coreFnModule, backendMod, optimizedCached: true } }
    case reusable of
      Just previousBackends -> do
        liftEffect $ Metrics.logSummary $ "[gopurs] PBO cache: all " <> show (Array.length previousBackends) <> " backends validated; optimizer not started"
        Metrics.measureVerbose "cached module producer" \_ ->
          for_ (Array.zip (Array.fromFoldable prepared.modules) previousBackends) \(Tuple coreFnModule backendMod) -> enqueueCached coreFnModule backendMod
      Nothing -> Metrics.measureVerbose "PBO producer" \_ ->
        runBuilder (if config.devMode then Dev else Release) config.optimizerJobs cache restoredHeaders prepareFresh
          { onSkipModule: \_ mod view -> checkedLookup mod (ModuleCache.lookupBackendWithReads cache mod view)
          , onReads: \_ mod reads -> ModuleCache.captureReads cache mod reads
          }
          (\_ -> enqueueCached) (buildOptions enqueue) prepared.modules

runBuilder :: OptimizationProfile -> Int -> ModuleCache.ModuleCache -> Map.Map String BackendModule -> (Module Ann -> Aff (Module Ann)) -> BuildObservation Aff -> (BuildEnv -> Module Ann -> BackendModule -> Aff Unit) -> BuildOptions Aff -> List (Module Ann) -> Aff Unit
runBuilder profile jobs cache restoredHeaders prepareFresh observer onReuse options modules
  | jobs <= 1 = buildModulesWithObservationAndProfile profile (Just observer) onReuse options modules
  | otherwise = do
      let edges = foldl (\count owners -> count + Array.length owners) 0 (Map.values cache.schedulingReads)
      liftEffect $ Metrics.logVerbose $ "[gopurs] PBO scheduling hints: owners=" <> show (Map.size cache.schedulingReads) <> ", edges=" <> show edges
      liftEffect $ Metrics.logVerbose $ "[gopurs] PBO restored headers: " <> show (Map.size restoredHeaders)
      scheduler <- createJobScheduler
      buildModulesParallelWithBindingLookupAndProfile profile (Just (ModuleCache.readCachedBinding cache)) restoredHeaders cache.schedulingReads prepareFresh (Just (ModuleCache.readImplementationsSync cache)) (Just observer) onReuse { jobs, scheduler, onStats: Just reportParallelStats } options modules

-- An AVar has a single result slot. A worker's put can remain suspended if the
-- coordinator fails before taking its result. Run this scheduler inside the
-- withEmitter supervision scope, which cancels and joins those workers too.
createJobScheduler :: Aff (JobScheduler Aff)
createJobScheduler = do
  results <- Avar.empty
  let
    fork job = void $ forkAff do
      outcome <- attempt (job unit)
      Avar.put outcome results
    await = do
      outcome <- Avar.take results
      either throwError pure outcome
  pure { fork, await }

reportParallelStats :: ParallelStats -> Aff Unit
reportParallelStats stats = liftEffect $ Metrics.logVerbose $
  "[gopurs] pbo stats: dispatched=" <> show stats.dispatched
    <> ", fallbackDispatched=" <> show stats.fallbackDispatched
    <> ", maxReady=" <> show stats.maxReady
    <> ", deferredAttempts=" <> show stats.deferredAttempts
    <> ", wakeups=" <> show stats.wakeups
    <> ", waitingPeak=" <> show stats.waitingPeak
    <> ", attemptMillis=" <> show (Int.round stats.attemptMillis)
    <> ", attemptMaxMillis=" <> show (Int.round stats.attemptMaxMillis)
    <> (if stats.attemptMaxModule == "" then "" else " (" <> stats.attemptMaxModule <> ")")
    <> ", coordinatorMillis=" <> show (Int.round stats.coordinatorMillis)
    <> ", awaitMillis=" <> show (Int.round stats.awaitMillis)
    <> ", emitMillis=" <> show (Int.round stats.emitMillis)

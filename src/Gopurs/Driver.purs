module Gopurs.Driver
  ( compile
  , compileWithConfig
  , compileWithConfigMeasured
  , compileWithConfigCache
  , compileWithConfigWarm
  ) where

import Prelude

import Data.Either (Either(..), hush)
import Data.Foldable (for_)
import Data.List as List
import Data.Map as Map
import Data.Newtype (unwrap)
import Data.Maybe (Maybe(..), fromMaybe, isJust, isNothing)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, Fiber, attempt, bracket, forkAff, joinFiber, killFiber, throwError)
import Effect.Aff.AVar as AVar
import Effect.Class (liftEffect)
import Effect.Ref as Ref
import Effect.Exception (Error, error, message)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Module(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (EvalRef(..), InlineAccessor(..), InlineDirective(..), InlineDirectiveMap)
import Gopurs.Driver.Build (buildWithHeadersAndWriter)
import Gopurs.Cache.HeaderPreload as HeaderPreload
import Gopurs.Driver.Cache as BuildCache
import Gopurs.Driver.Config (CompilerConfig, readConfig)
import Gopurs.Driver.Output (writeEntryPointsWithPprof, writeRuntime, writeGpuRuntimeIfNeeded, writePackageFilesWithPprof)
import Gopurs.Runtime.Gpu as Gpu
import Gopurs.Driver.Prepare (PreparedCache, prepareLoadedModulesWithUsageForProfile, prepareModulesDeltaForProfile, prepareModulesWithOptionsForProfile)
import Gopurs.Driver.Prepare.Persistent (PreloadedProjection, preloadProjection, preloadProjectionEarly, preloadProjectionWithEarly, preparePersistentWithMemoryForProfile, publishPersistent, publishPersistentWithOptions)
import Gopurs.Frontend.Compile (DaemonWarmState)
import Gopurs.Frontend.Compile as FrontendCompile
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Frontend.MuHost as MuHost
import Gopurs.Driver.Manifest as Manifest
import Gopurs.Driver.Preparation (mapPreparationJobs)
import Gopurs.Host.Metrics as Metrics
import Data.Array as Array
import Gopurs.Host.Diagnostics as Diagnostics
import PureScript.Backend.Optimizer.App (loadDirectives)
import PureScript.Backend.Optimizer.Cache as Cache
import PureScript.Backend.Optimizer.CoreFn.Sort (sortModules)

-- Protect gopurs-specific intrinsic dictionaries from PBO's synthesized
-- dictionary InlineAlways so RefLoopRegions, TailRecEffect, and DecoderSchemas
-- continue to see canonical dictionary applications after PBO.
gopursDirectives :: InlineDirectiveMap
gopursDirectives = Map.fromFoldable
  [ neverRef "Control.Monad.Rec.Class" "monadRecEffect"
  , neverRef "Control.Monad.ST.Internal" "monadRecST"
  , neverRef "Data.Traversable" "traversableArray"
  , neverRef "Data.TraversableWithIndex" "traversableWithIndexArray"
  , neverRef "Foreign.Object" "traversableWithIndexObject"
  , neverRef "Foreign.Object" "filter"
  , neverRef "Foreign.Object" "filterWithKey"
  , neverRef "Data.Map.Internal" "lookup"
  , neverRef "Data.Map.Internal" "member"
  , neverRef "Data.Map.Internal" "insert"
  , neverRef "Data.Map.Internal" "insertWith"
  , neverRef "Data.Map.Internal" "delete"
  , neverRef "Data.Map.Internal" "alter"
  , neverRef "Data.Map.Internal" "union"
  , neverRef "Data.Map.Internal" "unionWith"
  , neverRef "Data.Map.Internal" "intersection"
  , neverRef "Data.Map.Internal" "difference"
  , neverRef "Data.Map.Internal" "filterWithKey"
  , neverRef "Data.Map.Internal" "fromFoldableWith"
  , neverRef "Data.Array" "mapMaybe"
  , neverRef "Data.Array" "sortBy"
  , neverRef "Data.List" "sort"
  , neverRef "Data.List" "sortBy"
  , neverRef "Data.List" "group"
  , neverRef "Data.List" "groupBy"
  , neverRef "Data.List" "groupAll"
  , neverRef "Data.List" "groupAllBy"
  , neverRef "Data.Foldable" "find"
  , neverRef "Data.Foldable" "findMap"
  , neverRef "Data.Argonaut.Decode.Class" "decodeRecord"
  , neverRef "Data.Argonaut.Decode.Class" "decodeArray"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonInt"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonNumber"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonString"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonBoolean"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonJson"
  , neverRef "Data.Argonaut.Decode.Class" "decodeJsonMaybe"
  , neverRef "Data.Argonaut.Decode.Class" "gDecodeJsonCons"
  , neverRef "Data.Argonaut.Decode.Class" "gDecodeJsonNil"
  , neverRef "Data.Argonaut.Decode.Class" "decodeFieldId"
  , neverRef "Data.Argonaut.Decode.Class" "decodeFieldMaybe"
  ]
  where
  neverRef modName ident =
    Tuple (EvalExtern (Qualified (Just (ModuleName modName)) (Ident ident))) (Map.singleton InlineRef InlineNever)

-- The driver owns phase ordering; each phase owns its inputs and mutable state.
compile :: Aff Unit
compile = do
  config <- liftEffect readConfig
  compileWithConfig config

compileWithConfig :: CompilerConfig -> Aff Unit
compileWithConfig config = void (compileWithConfigMeasured config)

compileWithConfigMeasured :: CompilerConfig -> Aff Number
compileWithConfigMeasured config = do
  cache <- liftEffect (Ref.new Nothing)
  backends <- liftEffect (Ref.new Map.empty)
  ffiDigests <- liftEffect (Ref.new Map.empty)
  psMillisRef <- liftEffect (Ref.new 0.0)
  compileWithConfigWarmMeasured Nothing (Just psMillisRef) config cache backends ffiDigests
  liftEffect (Ref.read psMillisRef)

compileWithConfigCache :: CompilerConfig -> Ref.Ref (Maybe PreparedCache) -> Ref.Ref (Map.Map String BackendModule) -> Ref.Ref (Map.Map String String) -> Aff Unit
compileWithConfigCache config cacheRef backends ffiDigestsRef =
  compileWithConfigWarm Nothing config cacheRef backends ffiDigestsRef

compileWithConfigWarm
  :: Maybe (Ref.Ref DaemonWarmState)
  -> CompilerConfig
  -> Ref.Ref (Maybe PreparedCache)
  -> Ref.Ref (Map.Map String BackendModule)
  -> Ref.Ref (Map.Map String String)
  -> Aff Unit
compileWithConfigWarm mbWarmMu = compileWithConfigWarmMeasured mbWarmMu Nothing

compileWithConfigWarmMeasured
  :: Maybe (Ref.Ref DaemonWarmState)
  -> Maybe (Ref.Ref Number)
  -> CompilerConfig
  -> Ref.Ref (Maybe PreparedCache)
  -> Ref.Ref (Map.Map String BackendModule)
  -> Ref.Ref (Map.Map String String)
  -> Aff Unit
compileWithConfigWarmMeasured mbWarmMu mbPsMillisRef config cacheRef backends ffiDigestsRef = do
  outcome <- attempt (compileCached mbWarmMu mbPsMillisRef config cacheRef backends ffiDigestsRef)
  case outcome of
    Right _ -> pure unit
    Left err -> do
      -- A failed build may have emitted only part of its backend state. None
      -- of that uncommitted memory can justify a later disk-cache hit.
      liftEffect do
        Ref.write Nothing cacheRef
        Ref.write Map.empty backends
        Ref.write Map.empty ffiDigestsRef
      if not config.forceBuild && String.contains (Pattern "incremental cache:") (message err) then do
        liftEffect $ Metrics.logSummary ("[gopurs] full fallback: " <> message err)
        compileWithConfigWarmMeasured mbWarmMu mbPsMillisRef (config { forceBuild = true }) cacheRef backends ffiDigestsRef
      else throwError err

compileCached
  :: Maybe (Ref.Ref DaemonWarmState)
  -> Maybe (Ref.Ref Number)
  -> CompilerConfig
  -> Ref.Ref (Maybe PreparedCache)
  -> Ref.Ref (Map.Map String BackendModule)
  -> Ref.Ref (Map.Map String String)
  -> Aff Unit
compileCached mbWarmMu mbPsMillisRef config cacheRef backends ffiDigestsRef = Metrics.measure "backend total" \_ -> do
  liftEffect Diagnostics.reset
  psStart <- liftEffect Metrics.now
  liftEffect $ Metrics.logSummary $
    "[gopurs] workers: prepare=" <> show config.prepareJobs
      <> ", pbo=" <> show config.optimizerJobs
      <> ", emit=" <> show config.emission.jobs
      <> ", pipeline=" <> show (config.emission.pipelined && config.emission.jobs > 1)
  -- Keep allocation sampling disabled unless explicitly requested. The native
  -- compiler allocates heavily, and sampling itself has a measurable cost.
  case config.allocationProfile of
    Nothing -> liftEffect (Metrics.setMemProfileRate 0)
    Just _ -> pure unit

  -- Directive diagnostics are inexpensive and retain their normal behavior on
  -- hits too. Load them before the frontend so incremental projection preload
  -- can overlap with `mu` and `cache lookup + freeze`.
  loadedDirectives <- loadDirectives
  let
    directives = Map.unionWith Map.union gopursDirectives loadedDirectives
    canPreload = not config.forceBuild && not (isJust config.allocationProfile)
      && config.buildManifest && config.optimizerJobs > 1
    earlyCacheRoot = if config.devMode then config.outputDir <> "/.gopurs-cache/profiles/dev" else config.outputDir <> "/.gopurs-cache"

  -- When `--build` / `-o <bin>` is requested on a cold output dir, start
  -- compiling external & stdlib Go packages into the active GOCACHE in
  -- parallel with `mu + PBO + Go codegen` (zero daemon, 100% reproducible).
  let
    startPrewarm = case config.buildBinary of
      Just _ -> liftEffect (MuHost.startGoDepsPrewarm config.outputDir (fromMaybe "" config.ffiDirectory) config.devMode)
      Nothing -> pure 0
  bracket startPrewarm (\tok -> liftEffect (MuHost.waitGoDepsPrewarm tok)) \prewarmTok -> do
    goBuildFiberRef <- liftEffect (Ref.new (Nothing :: Maybe (Fiber { ok :: Boolean, error :: String })))
    -- Overlap incremental projection decoding with `mu` (on Cold builds, the
    -- proof file does not exist and this fiber finishes immediately).
    bracket
      (if config.memoryTast && canPreload
        then Just <$> forkAff (preloadProjectionEarly (min 4 config.prepareJobs) directives earlyCacheRoot)
        else pure Nothing)
      (\mbEarly -> for_ mbEarly \f -> void (attempt (killFiber (error "early projection preload cancelled") f)))
      \mbEarlyPreload ->
        -- When `--spago` or `--sources` is given, run the integrated `mu` frontend
        -- directly in memory before opening the backend build-cache session.
        bracket
          (if config.memoryTast then Just <$> FrontendCompile.runMuFrontendWithWarm mbWarmMu config else pure Nothing)
          (\mbMemory -> for_ mbMemory _.cancelBackground)
          \mbMemory -> do
            compileWithMemory config directives mbEarlyPreload prewarmTok goBuildFiberRef cacheRef backends ffiDigestsRef mbMemory
            for_ mbMemory _.awaitBackground
    psEnd <- liftEffect Metrics.now
    for_ mbPsMillisRef \ref -> liftEffect (Ref.write (psEnd - psStart) ref)
    mbBuildFiber <- liftEffect (Ref.read goBuildFiberRef)
    case mbBuildFiber of
      Just fiber -> do
        res <- joinFiber fiber
        when (not res.ok) $ throwError (error res.error)
      Nothing -> pure unit

  case config.allocationProfile of
    Just path -> liftEffect (Cache.writeAllocProfile path)
    Nothing -> pure unit

compileWithMemory
  :: CompilerConfig
  -> InlineDirectiveMap
  -> Maybe (Fiber (Maybe PreloadedProjection))
  -> Int
  -> Ref.Ref (Maybe (Fiber { ok :: Boolean, error :: String }))
  -> Ref.Ref (Maybe PreparedCache)
  -> Ref.Ref (Map.Map String BackendModule)
  -> Ref.Ref (Map.Map String String)
  -> Maybe MemoryTast
  -> Aff Unit
compileWithMemory config directives mbEarlyPreload prewarmTok goBuildFiberRef cacheRef backends ffiDigestsRef mbMemory = do
  let
    launchGoBuild = case config.buildBinary of
      Nothing -> pure unit
      Just outBin -> do
        fiber <- forkAff do
          liftEffect (MuHost.waitGoDepsPrewarm prewarmTok)
          liftEffect (MuHost.runGoBuild config.outputDir outBin config.devMode)
        liftEffect (Ref.write (Just fiber) goBuildFiberRef)
  let
    preload = if not config.forceBuild && not (isJust config.allocationProfile)
      && config.buildManifest && config.optimizerJobs > 1
      then Just case mbEarlyPreload of
        Just earlyFiber ->
          preloadProjectionWithEarly (fromMaybe Nothing <<< hush <$> attempt (joinFiber earlyFiber)) config.prepareJobs directives
        Nothing ->
          preloadProjection config.prepareJobs directives
      else Nothing
  BuildCache.withSession config preload \session projected -> do
    if session.status == "hit" then do
      for_ mbMemory _.awaitGoDeps
      launchGoBuild
      -- Another process may have published this generation while the resident
      -- was idle. Its unkeyed memory must not be paired with these disk keys.
      liftEffect do
        Ref.write Nothing cacheRef
        Ref.write Map.empty backends
        Ref.write Map.empty ffiDigestsRef
      liftEffect $ Metrics.logSummary "[gopurs] cache hit: inputs and outputs verified; 0 modules optimized/emitted"
    else HeaderPreload.withPreload session (isJust preload && isJust projected) \rawHeaders -> do
      liftEffect (Ref.write Map.empty backends)
      liftEffect $ Metrics.logSummary ("[gopurs] cache miss: " <> session.reason)
      cached <- liftEffect (Ref.read cacheRef)
      let declDce = if config.explicitMain && not config.noPrune then map (\m -> { mainModule: m, planFfi: BuildCache.plan session, usePurlog: not config.noPurlog }) config.mainModule else Nothing
      let
        loadMemoryFull :: MemoryTast -> Aff PreparedCache
        loadMemoryFull mem = do
          sortedModules <- Metrics.measureVerbose "load TAST + sort" \_ -> do
            fullMap <- mem.loadAll
            pure (sortModules (List.fromFoldable (Map.values fullMap)))
          prepareLoadedModulesWithUsageForProfile mem.sourceUsageCleared config.devMode declDce (Just mem.hashes) session.input config.prepareJobs config.mainModule directives sortedModules
      preparedBase <- Metrics.measure "prepare delta" \_ ->
        if config.forceBuild then case mbMemory of
          Just mem -> loadMemoryFull mem
          Nothing -> do
            BuildCache.materializeAllInputs session
            prepareModulesWithOptionsForProfile config.devMode declDce Nothing session.input session.count config.prepareJobs config.mainModule directives
        else if config.buildManifest && config.optimizerJobs > 1 then
          preparePersistentWithMemoryForProfile mbMemory config.devMode declDce cached projected session config.prepareJobs config.mainModule directives
        else case mbMemory of
          Just mem -> loadMemoryFull mem
          Nothing -> case cached of
            Just previous -> do
              BuildCache.materializeAllInputs session
              prepareModulesDeltaForProfile config.devMode session.input session.count config.prepareJobs config.mainModule directives previous
            Nothing -> do
              BuildCache.materializeAllInputs session
              prepareModulesWithOptionsForProfile config.devMode declDce Nothing session.input session.count config.prepareJobs config.mainModule directives
      -- The anchored compact proof already establishes this exact source
      -- delta. The optional manifest adds no evidence on that path; leave it
      -- for the next full preparation, where an older sidecar is conservative.
      let useManifest = config.buildManifest && case preparedBase.compactSourceDelta of
            Nothing -> true
            Just _ -> false
      previousManifest <- if useManifest
        then Metrics.measureVerbose "build manifest read" \_ -> Manifest.readManifest session.cacheRoot
        else pure Nothing
      -- On cold builds (no previous manifest to diff against), defer encoding
      -- and writing the manifest so it overlaps with FFI validation, Go
      -- package planning and publication instead of stalling optimize + emit.
      let deferColdManifest = useManifest && isNothing previousManifest && config.prepareJobs > 1
      manifest <- if useManifest && not deferColdManifest
        then Just <$> Metrics.measureVerbose "build manifest encode" \_ ->
          liftEffect (Manifest.buildManifestWithInterfaces preparedBase.sourceInterfaces previousManifest session.root session.context directives (Array.fromFoldable preparedBase.sourceModules) preparedBase.sourceHashes)
        else pure Nothing
      let
        manifestChanged = case manifest, previousManifest of
          Just current, Just saved
            | saved.context == current.context && saved.directives == current.directives ->
                Manifest.diffManifest saved current
          Just _, _ -> Map.singleton "manifest" "context-changed"
          Nothing, _ ->
            if deferColdManifest then Map.singleton "manifest" "context-changed"
            else case preparedBase.compactSourceDelta of
              Just name -> Map.singleton name "source"
              Nothing -> Map.empty
        -- A caller body can change another module's specialized bindings even
        -- when every source interface is identical. Only preparation itself
        -- can prove reuse of a prepared fingerprint.
        withCache = preparedBase
      case manifest of
        Just current -> do
          let
            interfaceChanged = Array.length (Array.filter (\(Tuple _ reason) -> reason == "interface" || reason == "source+interface") (Map.toUnfoldable manifestChanged :: Array _))
          liftEffect $ Metrics.logVerbose ("[gopurs] build manifest: " <> show (Map.size manifestChanged) <> " changed, " <> show interfaceChanged <> " interface, " <> show (Set.size withCache.reusable) <> " reusable")
          Metrics.measureVerbose "build manifest write" \_ -> Manifest.writeManifest session.stage session.cacheRoot current
        Nothing -> case withCache.compactSourceDelta of
          Just _ -> do
            let totalModules = Array.length (Array.fromFoldable withCache.prepared.modules)
            liftEffect $ Metrics.logVerbose ("[gopurs] build manifest: " <> show (totalModules - Set.size withCache.reusable) <> " changed, 0 interface, " <> show (Set.size withCache.reusable) <> " reusable (committed preparation proof)")
          Nothing -> pure unit
      let prepared = withCache.prepared
      HeaderPreload.withDecodedPreload config.prepareJobs rawHeaders \headers -> do
        frozen <- case prepared.frozenFfi of
          Just already -> pure already
          Nothing -> Metrics.measureVerbose "freeze FFI" \_ -> BuildCache.plan session prepared.sources
        let ffi = Map.fromFoldable (map (\source -> Tuple source.name source) frozen)
        let currentFfi = Map.fromFoldable (map (\source -> Tuple source.name source.digest) frozen)
        memoryFfi <- liftEffect (Ref.read ffiDigestsRef)
        diskFfi <- if config.buildManifest then Manifest.readFfiDigests session.cacheRoot else pure Nothing
        let priorFfi = if Map.isEmpty memoryFfi then fromMaybe Map.empty diskFfi else memoryFfi
        let
          ffiChanged = Array.mapMaybe
            (\(Tuple name digest) -> if Map.lookup name priorFfi == Just digest then Nothing else Just name)
            (Map.toUnfoldable currentFfi :: Array (Tuple String String))
          changedSource = Array.mapMaybe
            (\(Tuple name reason) -> if reason == "source" then Just name else Nothing)
            (Map.toUnfoldable manifestChanged :: Array (Tuple String String))
          onlySource = Array.all (\(Tuple _ reason) -> reason == "source") (Map.toUnfoldable manifestChanged :: Array (Tuple String String))
        let moduleNames = map (\(Module value) -> unwrap value.name) (Array.fromFoldable withCache.prepared.modules)
        let
          headerCandidates
            | not (Array.null ffiChanged) = Set.empty
            | otherwise = case withCache.compactSourceDelta of
                Just _ -> Set.fromFoldable moduleNames
                Nothing -> case manifest, previousManifest of
                  Just _, Just _ | onlySource -> case changedSource of
                    [ _ ] -> Set.fromFoldable moduleNames
                    _ -> Set.empty
                  _, _ -> Set.empty
        liftEffect Gpu.resetGpuUsed
        Metrics.measureVerbose "runtime" \_ -> writeRuntime session.output
        let
          writerWorkers = if config.emission.pipelined && config.emission.jobs > 1 then min 4 (max 1 (config.emission.jobs / 2)) else 0
          -- On cold builds, preparation data is immutable before optimize + emit
          -- and has no dynamic metadataDemandKeys. When `--build` is requested,
          -- defer cold manifest + proof serialization until right after `launchGoBuild`
          -- so it runs on idle cores during `go build` instead of contending with
          -- `optimize + emit` CPU and heap. In codegen-only mode, overlap it with
          -- PBO/emission as before.
          overlapColdMeta = config.buildManifest && deferColdManifest && isNothing withCache.proof && isNothing withCache.metadataDemandKeys
          deferColdMetaToGoBuild = overlapColdMeta && isJust config.buildBinary && Array.length (Array.fromFoldable preparedBase.sourceModules) >= 250
          runColdMeta metaJobs eagerProofs = do
            interfaces <- Metrics.measureVerbose "prepare source interfaces" \_ -> do
              pairs <- mapPreparationJobs metaJobs (\mod@(Module value) -> liftEffect (Tuple (unwrap value.name) <$> Manifest.moduleInterface mod)) (Array.fromFoldable preparedBase.sourceModules)
              pure (Map.fromFoldable pairs)
            current <- Metrics.measureVerbose "build manifest encode" \_ ->
              liftEffect (Manifest.buildManifestWithInterfaces interfaces Nothing session.root session.context directives (Array.fromFoldable preparedBase.sourceModules) preparedBase.sourceHashes)
            liftEffect $ Metrics.logVerbose ("[gopurs] build manifest: 1 changed, 0 interface, " <> show (Set.size withCache.reusable) <> " reusable")
            Metrics.measureVerbose "build manifest write" \_ -> Manifest.writeManifest session.stage session.cacheRoot current
            Metrics.measureVerbose "prepare proof publish" \_ -> publishPersistentWithOptions eagerProofs session metaJobs (withCache { sourceInterfaces = interfaces })
        withAsyncWriter writerWorkers \scheduleWrite drainWrites -> do
          coldMetaFiber <- if overlapColdMeta && not deferColdMetaToGoBuild
            then Just <$> forkAff (runColdMeta config.prepareJobs false)
            else pure Nothing
          reused <- Metrics.measure "optimize + emit" \_ -> buildWithHeadersAndWriter scheduleWrite headers session ffi config prepared withCache.reusable withCache.materialize headerCandidates backends priorFfi
          writeGpuRuntimeIfNeeded session.output
          -- Preparation proof & cold manifest serialization read immutable
          -- prepared data and write their own cache objects. Start them before
          -- FFI validation and Go package planning/publication, then join
          -- before the session closes.
          proofFiber <- if config.buildManifest && not overlapColdMeta
            then Just <$> forkAff (Metrics.measureVerbose "prepare proof publish" \_ -> publishPersistent session config.prepareJobs withCache)
            else pure Nothing
          manifestFiber <- if deferColdManifest && not overlapColdMeta
            then Just <$> forkAff do
              current <- Metrics.measureVerbose "build manifest encode" \_ ->
                liftEffect (Manifest.buildManifestWithInterfaces preparedBase.sourceInterfaces Nothing session.root session.context directives (Array.fromFoldable preparedBase.sourceModules) preparedBase.sourceHashes)
              liftEffect $ Metrics.logVerbose ("[gopurs] build manifest: 1 changed, 0 interface, " <> show (Set.size withCache.reusable) <> " reusable")
              Metrics.measureVerbose "build manifest write" \_ -> Manifest.writeManifest session.stage session.cacheRoot current
            else pure Nothing
          -- Automatic entry discovery also includes unrelated library and browser
          -- mains. Validate reachability for the explicitly selected application.
          when (config.explicitMain && isJust config.mainModule) $
            Metrics.measure "FFI validation" \_ -> BuildCache.validateFFI session prepared.mainModules
          for_ mbMemory _.awaitGoDeps
          if config.goPackages then do
            request <- Metrics.measureVerbose "Go exports" \_ -> BuildCache.packages session prepared.mainModules
            res <- attempt $ Metrics.measure "Go packages" \_ -> writePackageFilesWithPprof config.emitPprof session.output session.cacheRoot prepared.mainModules request (session.stage <> "/package-result.json") (session.stage <> "/package-overlay.json")
            case res of
              Right _ -> pure unit
              Left err | String.contains (Pattern "missing Go export data") (message err) -> do
                requestWithExports <- Metrics.measureVerbose "Go exports (fallback)" \_ -> BuildCache.packagesWithExports session prepared.mainModules
                Metrics.measure "Go packages (fallback)" \_ -> writePackageFilesWithPprof config.emitPprof session.output session.cacheRoot prepared.mainModules requestWithExports (session.stage <> "/package-result.json") (session.stage <> "/package-overlay.json")
              Left err -> throwError err
          else
            Metrics.measure "entry points" \_ -> writeEntryPointsWithPprof config.emitPprof session.output prepared.mainModules
          Metrics.measureVerbose "module cache flush" \_ -> drainWrites
          diagnostics <- liftEffect Diagnostics.recorded
          Metrics.measure "cache publish" \_ -> BuildCache.publish session prepared.mainModules diagnostics reused
          -- `output/` is now committed on disk; launch `go build` immediately so
          -- cache metadata joins, `ffi digests write`, `cache close`, and `prev-sources.pack`
          -- all overlap with Go compilation and linking.
          launchGoBuild
          when deferColdMetaToGoBuild $
            runColdMeta (min 4 config.prepareJobs) false
          when config.buildManifest $ do
            case coldMetaFiber of
              Just fiber -> void (joinFiber fiber)
              Nothing -> pure unit
            case manifestFiber of
              Just fiber -> void (joinFiber fiber)
              Nothing -> pure unit
            case proofFiber of
              Just fiber -> void (joinFiber fiber)
              Nothing -> pure unit
            Metrics.measureVerbose "ffi digests write" \_ -> Manifest.writeFfiDigests session.stage session.cacheRoot currentFfi
        liftEffect do
          let nextCache = case withCache.materialize, cached of
                Just _, Just prev | isNothing prev.materialize -> Just prev
                _, _ -> Just withCache
          Ref.write nextCache cacheRef
          Ref.write currentFfi ffiDigestsRef

-- Background worker pool owned outside `withDagEmitter`'s `supervise` block so
-- deferred cold-miss GW2 cache serialization overlaps with DAG emission,
-- preparation proof publication, FFI validation and Go package planning, and
-- drains cleanly before `BuildCache.publish` reads `stage/modules/`.
withAsyncWriter :: forall a. Int -> (Maybe (Aff Unit -> Aff Unit) -> Aff Unit -> Aff a) -> Aff a
withAsyncWriter workerCount body
  | workerCount <= 0 = body Nothing (pure unit)
  | otherwise = do
      stateRef <- liftEffect $ Ref.new
        { queue: ([] :: Array (Aff Unit))
        , waiters: ([] :: Array (AVar.AVar (Maybe (Aff Unit))))
        , closed: false
        , err: (Nothing :: Maybe Error)
        }
      let
        nextJob :: Aff (Maybe (Aff Unit))
        nextJob = do
          immediate <- liftEffect $ Ref.modify'
            (\s -> case Array.uncons s.queue of
              Just { head, tail } -> { state: s { queue = tail }, value: Just (Just head) }
              Nothing ->
                if s.closed then { state: s, value: Just Nothing }
                else { state: s, value: Nothing })
            stateRef
          case immediate of
            Just mbJob -> pure mbJob
            Nothing -> do
              waiter <- AVar.empty
              queued <- liftEffect $ Ref.modify'
                (\s -> case Array.uncons s.queue of
                  Just { head, tail } -> { state: s { queue = tail }, value: Right (Just head) }
                  Nothing ->
                    if s.closed then { state: s, value: Right Nothing }
                    else { state: s { waiters = Array.snoc s.waiters waiter }, value: Left waiter })
                stateRef
              case queued of
                Right mbJob -> pure mbJob
                Left w -> AVar.take w

        workerLoop :: Aff Unit
        workerLoop = do
          mbJob <- nextJob
          case mbJob of
            Nothing -> pure unit
            Just job -> do
              failed <- liftEffect (isJust <<< _.err <$> Ref.read stateRef)
              unless failed do
                res <- attempt job
                case res of
                  Left e -> liftEffect $ Ref.modify_
                    (\s -> case s.err of
                      Nothing -> s { err = Just e }
                      Just _ -> s)
                    stateRef
                  Right _ -> pure unit
              workerLoop

        closeWaiters :: Aff Unit
        closeWaiters = do
          waiters <- liftEffect $ Ref.modify'
            (\s -> { state: s { closed = true, waiters = [] }, value: s.waiters })
            stateRef
          for_ waiters (\w -> void (AVar.tryPut Nothing w))

        scheduleWrite :: Aff Unit -> Aff Unit
        scheduleWrite action = do
          decision <- liftEffect $ Ref.modify'
            (\s -> case Array.uncons s.waiters of
              Just { head, tail } -> { state: s { waiters = tail }, value: Right (Just head) }
              Nothing ->
                -- Bound queued BackendModule retention on multi-thousand-module
                -- builds (e.g. b8x) so heap and mheap.lock stay calm.
                if Array.length s.queue >= 32 then { state: s, value: Left unit }
                else { state: s { queue = Array.snoc s.queue action }, value: Right Nothing })
            stateRef
          case decision of
            Left _ -> action
            Right target -> for_ target (\w -> void (AVar.tryPut (Just action) w))

        spawnWorkers :: Aff (Array (Fiber Unit))
        spawnWorkers = traverse (\_ -> forkAff workerLoop) (Array.range 1 workerCount)

        cleanup :: Array (Fiber Unit) -> Aff Unit
        cleanup workers = do
          closeWaiters
          for_ workers \f -> void (attempt (killFiber (error "async module cache writer cancelled") f))

        drain :: Array (Fiber Unit) -> Aff Unit
        drain workers = do
          closeWaiters
          for_ workers joinFiber
          mbErr <- liftEffect (_.err <$> Ref.read stateRef)
          for_ mbErr throwError

      bracket spawnWorkers cleanup \workers ->
        body (Just scheduleWrite) (drain workers)

module Gopurs.Frontend.Compile
  ( DaemonWarmState
  , runMuFrontend
  , runMuFrontendWithWarm
  ) where

import Prelude

import Data.Argonaut.Core (stringify)
import Data.Argonaut.Encode (encodeJson)
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl, for_)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust, isNothing)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, Fiber, attempt, forkAff, joinFiber, killFiber, throwError)
import Effect.Class (liftEffect)
import Effect.Exception (error)
import Effect.Ref as Ref
import Gopurs.Cache.BuildCache as BuildCache
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Frontend.MuBridge (muModuleToCoreFn)
import Gopurs.Frontend.MuHost as Host
import Gopurs.Frontend.SpagoSources (SpagoProject, discoverSpagoProject)
import Gopurs.Host.Metrics as Metrics
import Mu.Api as Mu
import PureScript.Backend.Optimizer.CoreFn (Ann, Module)

type DaemonWarmState =
  { muCache :: Maybe Mu.WarmMuCache
  , project :: Maybe SpagoProject
  }

type MuRunPaths =
  { cacheDir :: String
  , manifestPath :: String
  , prevSourcesPackPath :: String
  , scopePath :: String
  , fastScopePath :: String
  , ffiDirStr :: String
  , scopeKey :: String
  , pkgNameStr :: String
  }

type MuRunContext =
  { proj :: SpagoProject
  , muRes :: Either (Array Mu.Diagnostic) Mu.CompileResult
  , usedFast :: Boolean
  , goModMatched :: Boolean
  }

type PrevPackPlan =
  { prevSourcesFiber :: Maybe (Fiber Unit)
  , deferredPrevPack :: Maybe (Aff Unit)
  }

-- | Run the integrated `mu` frontend directly in memory and return a `MemoryTast`
-- | provider ready for PBO + Go codegen with zero `corefn.json` I/O on the hot path.
runMuFrontend :: CompilerConfig -> Aff MemoryTast
runMuFrontend = runMuFrontendWithWarm Nothing

-- | Same as `runMuFrontend`, reusing and updating an optional in-memory warm
-- | `mu` interface/instance cache and pre-discovered Spago project (for daemon mode).
runMuFrontendWithWarm :: Maybe (Ref.Ref DaemonWarmState) -> CompilerConfig -> Aff MemoryTast
runMuFrontendWithWarm mbWarmRef config = Metrics.measure "mu frontend" \_ -> do
  warmState <- liftEffect case mbWarmRef of
    Nothing -> pure { muCache: Nothing, project: Nothing }
    Just r -> Ref.read r
  let
    paths = buildMuRunPaths config
    muOpts = buildMuCompileOptions config paths warmState.muCache
  runCtx <- compileWithFastScope config paths muOpts warmState.project
  let
    spagoProj = runCtx.proj
    censorSet = Set.fromFoldable (config.censorCodes <> spagoProj.censorWarnings)
  res <- requireCompileResult config censorSet runCtx.muRes
  liftEffect $ for_ mbWarmRef \r ->
    Ref.write { muCache: res.warmCache, project: Just runCtx.proj } r
  reachableEntries <- pruneReachableEntries config res.moduleEntries
  goDepsFiber <- startGoDepsTask config runCtx reachableEntries
  let reachablePaths = map _.path reachableEntries
  when
    ( config.spagoMode && Array.null config.sources && paths.scopeKey /= ""
        && (not runCtx.usedFast || not runCtx.goModMatched || Array.length reachablePaths /= Array.length spagoProj.files)
    )
    ( liftEffect
        ( void
            ( Host.saveFastSpagoScope paths.fastScopePath paths.scopeKey "spago.yaml" "spago.lock"
                (config.outputDir <> "/go.mod")
                config.spagoTest
                paths.pkgNameStr
                spagoProj.packageDirs
                spagoProj.censorWarnings
                reachablePaths
            )
        )
    )
  let
    reachableSet = Set.fromFoldable (map _.name reachableEntries)
    reachableCompiled = Array.filter (\entry -> Set.member entry.modKey reachableSet) res.compiled
    convertedPairs = Host.parMap (\entry -> Tuple entry.modKey (muModuleToCoreFn entry.coreModule)) reachableCompiled
    compiledMap = foldl (\acc (Tuple k v) -> Map.insert k v acc) Map.empty convertedPairs
    totalCount = Array.length reachableEntries
    allTotalCount = Array.length res.moduleEntries
    compiledCount = Map.size compiledMap
    cachedCount = Array.length (Array.filter (\k -> Set.member k reachableSet) res.cachedKeys)
    hashes = Map.fromFoldable (map (\e -> Tuple e.name e.digest) reachableEntries)
    manifestItems = map (\e -> { name: e.name, path: e.path, digest: e.digest }) reachableEntries
    manifestJson = stringify (encodeJson manifestItems)
    prunedNote =
      if totalCount < allTotalCount then
        " [pruned " <> show totalCount <> "/" <> show allTotalCount <> "]"
      else ""
  liftEffect do
    Metrics.logSummary
      ( "[gopurs] mu: " <> show compiledCount <> " compiled, " <> show cachedCount <> " cached (" <> show totalCount <> " total)"
          <> prunedNote
          <> (if config.emitTcorefn then " [+tcorefn]" else " [in-memory]")
      )
    writeManifestIfChanged paths.manifestPath manifestJson
  prevPackPlan <- schedulePrevSourcesPack config paths.prevSourcesPackPath compiledCount totalCount hashes reachableCompiled
  buildMemoryTast config muOpts paths.prevSourcesPackPath compiledMap hashes reachableEntries goDepsFiber prevPackPlan

buildMuRunPaths :: CompilerConfig -> MuRunPaths
buildMuRunPaths config =
  let
    cacheDir = config.outputDir <> "/.mu-cache"
    ffiDirStr = fromMaybe "" config.ffiDirectory
    scopeKey = case config.mainModule of
      Just mainMod | config.explicitMain && not config.noPrune -> mainMod <> "\n" <> ffiDirStr
      _ -> ""
  in
    { cacheDir
    , manifestPath: cacheDir <> "/tast-manifest.json"
    , prevSourcesPackPath: cacheDir <> "/prev-sources.pack"
    , scopePath: cacheDir <> "/prune-scope.txt"
    , fastScopePath: cacheDir <> "/spago-fast-v1.json"
    , ffiDirStr
    , scopeKey
    , pkgNameStr: fromMaybe "" config.spagoPackage
    }

buildMuCompileOptions :: CompilerConfig -> MuRunPaths -> Maybe Mu.WarmMuCache -> Mu.CompileOptions
buildMuCompileOptions config paths mbWarmCache =
  let
    prePruneFilter = case config.mainModule of
      Just mainMod | config.explicitMain && not config.noPrune ->
        Just
          { scopeKey: paths.scopeKey
          , select: \nodes -> do
              keepStr <- BuildCache.pruneReachableModules mainMod paths.ffiDirStr (map _.name nodes) (map _.path nodes) (map _.depsCsv nodes)
              let keepSet = Set.fromFoldable (Array.filter (_ /= "") (String.split (Pattern "\n") keepStr))
              when (Host.shouldReleaseProcessArena (Set.size keepSet) config.optimizerJobs) Host.releaseProcessArena
              pure keepSet
          }
      _ -> Nothing
  in
    (Mu.defaultCompileOptions config.outputDir)
      { cacheDir = Just paths.cacheDir
      , emitCoreFnJson = config.emitTcorefn
      , skipSourceUsage = not config.emitTcorefn
      , quiet = true
      , expandGlobs = false
      , forceAll = config.forceBuild
      , pruneFilter = prePruneFilter
      , warmCache = if config.forceBuild then Nothing else mbWarmCache
      }

discoverFullProject :: CompilerConfig -> Aff { proj :: SpagoProject, files :: Array String }
discoverFullProject config = do
  spagoProj <-
    if config.spagoMode then do
      res <- liftEffect (discoverSpagoProject { includeTests: config.spagoTest, packageName: config.spagoPackage, workspaceDir: "." })
      case res of
        Left err -> throwError (error err)
        Right proj -> pure proj
    else pure { files: [], packageDirs: [], censorWarnings: [] }
  explicitFiles <-
    if Array.null config.sources then pure []
    else liftEffect (Host.expandGlobs config.sources)
  let allFiles = dedupPreserve (spagoProj.files <> explicitFiles)
  when (Array.null allFiles) $
    throwError (error "gopurs: no PureScript source files found for --spago/--sources")
  pure { proj: spagoProj { files = allFiles }, files: allFiles }

compileFilesWithArenaGuard :: CompilerConfig -> Mu.CompileOptions -> Boolean -> Array String -> Aff (Either (Array Mu.Diagnostic) Mu.CompileResult)
compileFilesWithArenaGuard config muOpts alreadyPruned files = liftEffect do
  when ((alreadyPruned || isNothing muOpts.pruneFilter) && Host.shouldReleaseProcessArena (Array.length files) config.optimizerJobs)
    Host.releaseProcessArena
  Mu.compileFilesWithHost Host.gopursMuHost muOpts files

compileWithFastScope :: CompilerConfig -> MuRunPaths -> Mu.CompileOptions -> Maybe SpagoProject -> Aff MuRunContext
compileWithFastScope config paths muOpts mbCachedProj = do
  case mbCachedProj of
    Just cachedProj | not config.forceBuild && not (Array.null cachedProj.files) -> do
      resWarm <- compileFilesWithArenaGuard config muOpts true cachedProj.files
      case resWarm of
        Right res ->
          pure
            { proj: cachedProj
            , muRes: Right res
            , usedFast: false
            , goModMatched: false
            }
        Left _ -> do
          -- A deleted file, newly imported module outside cached scope, or real error:
          -- fall back to full discovery so diagnostics remain 100% exact.
          full <- discoverFullProject config
          resFull <- compileFilesWithArenaGuard config muOpts false full.files
          pure { proj: full.proj, muRes: resFull, usedFast: false, goModMatched: false }
    _ -> do
      fastHit <-
        if config.spagoMode && Array.null config.sources && not config.forceBuild && paths.scopeKey /= "" then
          liftEffect (Host.tryFastSpagoScope paths.fastScopePath paths.scopePath paths.scopeKey "spago.yaml" "spago.lock" (config.outputDir <> "/go.mod") config.spagoTest paths.pkgNameStr)
        else
          pure { ok: false, files: [], packageDirs: [], censorWarnings: [], goModMatched: false }
      if fastHit.ok then do
        resFast <- compileFilesWithArenaGuard config muOpts true fastHit.files
        case resFast of
          Right res ->
            pure
              { proj: { files: fastHit.files, packageDirs: fastHit.packageDirs, censorWarnings: fastHit.censorWarnings }
              , muRes: Right res
              , usedFast: true
              , goModMatched: fastHit.goModMatched
              }
          Left _ -> do
            -- A deleted file, newly imported module outside the cached scope, or real error:
            -- fall back to full Spago glob discovery so discovery and diagnostics remain 100% exact.
            full <- discoverFullProject config
            resFull <- compileFilesWithArenaGuard config muOpts false full.files
            pure { proj: full.proj, muRes: resFull, usedFast: false, goModMatched: false }
      else do
        full <- discoverFullProject config
        resFull <- compileFilesWithArenaGuard config muOpts false full.files
        pure { proj: full.proj, muRes: resFull, usedFast: false, goModMatched: false }

requireCompileResult :: CompilerConfig -> Set String -> Either (Array Mu.Diagnostic) Mu.CompileResult -> Aff Mu.CompileResult
requireCompileResult config censorSet = case _ of
  Left diags -> do
    liftEffect do
      if config.jsonErrors then
        Host.printLine (Mu.diagnosticsToPursJson [] diags)
      else
        for_ diags \d -> Host.printErrLine (Mu.formatDiagnosticText d)
    throwError (error ("mu frontend failed with " <> show (Array.length diags) <> " error(s)"))
  Right res -> do
    let
      isSpagoLibraryWarning :: Maybe String -> Boolean
      isSpagoLibraryWarning = case _ of
        Just fp ->
          String.indexOf (Pattern ".spago/p/") fp == Just 0
            || isJust (String.indexOf (Pattern "/.spago/p/") fp)
        Nothing -> false
      filteredWarnings =
        Array.filter (\w -> not (Set.member w.code censorSet) && not (isSpagoLibraryWarning w.filename)) res.warnings
    liftEffect do
      if config.jsonErrors then
        Host.printLine (Mu.diagnosticsToPursJson filteredWarnings [])
      else
        for_ filteredWarnings \w -> Host.printErrLine (Mu.formatDiagnosticText w)
    when (config.strictWarnings && not (Array.null filteredWarnings)) $
      throwError (error ("mu frontend failed under --strict with " <> show (Array.length filteredWarnings) <> " warning(s)"))
    pure res

-- | When `--main` is explicit (and pruning is enabled), prune to the exact reachable
-- | module subgraph before converting to PBO CoreFn or writing `tast-manifest.json`.
pruneReachableEntries :: CompilerConfig -> Array Mu.ModuleManifestEntry -> Aff (Array Mu.ModuleManifestEntry)
pruneReachableEntries config moduleEntries = case config.mainModule of
  Just mainMod | config.explicitMain && not config.noPrune -> do
    let
      allNames = map _.name moduleEntries
      allPaths = map _.path moduleEntries
      allDepsCsv = map (\e -> Host.joinStrings "," e.deps) moduleEntries
    keepStr <- liftEffect (BuildCache.pruneReachableModules mainMod (fromMaybe "" config.ffiDirectory) allNames allPaths allDepsCsv)
    let
      keepNames = Array.filter (_ /= "") (String.split (Pattern "\n") keepStr)
      keepSet = Set.fromFoldable keepNames
    pure (Array.filter (\e -> Set.member e.name keepSet) moduleEntries)
  _ -> pure moduleEntries

startGoDepsTask :: CompilerConfig -> MuRunContext -> Array Mu.ModuleManifestEntry -> Aff (Maybe (Fiber Unit))
startGoDepsTask config runCtx reachableEntries =
  if (Array.null runCtx.proj.packageDirs && Array.null reachableEntries) || (runCtx.usedFast && runCtx.goModMatched) then pure Nothing
  else do
    modExists <- liftEffect (Host.fileExists (config.outputDir <> "/go.mod"))
    let
      runGoDeps = do
        depRes <- liftEffect (Host.ensureGoDependencies config.outputDir runCtx.proj.packageDirs (map _.path reachableEntries))
        when (not depRes.ok) $
          throwError (error ("gopurs: " <> depRes.error))
    if modExists then do
      runGoDeps
      pure Nothing
    else
      Just <$> forkAff runGoDeps

-- | Write compact manifest only when missing or changed so stat/mtime stays stable on cache hits.
writeManifestIfChanged :: String -> String -> Effect Unit
writeManifestIfChanged manifestPath manifestJson = do
  prev <- Host.readTextFile manifestPath
  when (not prev.ok || prev.value /= manifestJson) do
    wr <- Host.writeTextFile manifestPath manifestJson
    when (not wr.ok) $ Host.printErrLine wr.error

-- | Snapshot raw `.purs` texts of compiled reachable modules so Cold builds can defer
-- | `Proof.moduleProofFull` and reconstruct any single pre-edit module lazily on edit.
-- | On Cold (`compiledCount == totalCount`), `loadPrevious` is never called in this build:
-- | when `--build` is active, defer the pack write to `awaitBackground` so it overlaps
-- | with `go build` instead of contending with prepare + PBO; in codegen-only mode,
-- | overlap it in the background during prepare + PBO as before.
schedulePrevSourcesPack
  :: CompilerConfig
  -> String
  -> Int
  -> Int
  -> Map String String
  -> Array Mu.CompiledModuleMem
  -> Aff PrevPackPlan
schedulePrevSourcesPack config prevSourcesPackPath compiledCount totalCount hashes reachableCompiled =
  if Array.null reachableCompiled then pure { prevSourcesFiber: Nothing, deferredPrevPack: Nothing }
  else do
    let
      resetPack = compiledCount == totalCount
      writePrevPack = liftEffect do
        rawItems <- Host.readTextFilesPar (map _.modulePath reachableCompiled)
        let
          packEntries =
            Array.mapMaybe
              (\(Tuple compiledMod it) ->
                if not it.ok then Nothing
                else case Map.lookup compiledMod.modKey hashes of
                  Just d -> Just { path: compiledMod.modKey <> ":" <> d, content: it.value }
                  Nothing -> Nothing
              )
              (Array.zip reachableCompiled rawItems)
        when (not (Array.null packEntries)) do
          void (Host.writePackEntries prevSourcesPackPath resetPack packEntries)
    if resetPack && isJust config.buildBinary && totalCount >= 250 then
      pure { prevSourcesFiber: Nothing, deferredPrevPack: Just writePrevPack }
    else if resetPack then do
      f <- forkAff writePrevPack
      pure { prevSourcesFiber: Just f, deferredPrevPack: Nothing }
    else do
      writePrevPack
      pure { prevSourcesFiber: Nothing, deferredPrevPack: Nothing }

openOrReuseSession :: Mu.CompileOptions -> Ref.Ref (Maybe Mu.CacheSession) -> Effect (Either String Mu.CacheSession)
openOrReuseSession muOpts sessionRef = do
  cur <- Ref.read sessionRef
  case cur of
    Just s -> pure (Right s)
    Nothing -> do
      resS <- Mu.openCacheSessionWithHost Host.gopursMuHost muOpts
      case resS of
        Right s -> do
          Ref.write (Just s) sessionRef
          pure (Right s)
        Left err -> pure (Left err)

buildMemoryTast
  :: CompilerConfig
  -> Mu.CompileOptions
  -> String
  -> Map String (Module Ann)
  -> Map String String
  -> Array Mu.ModuleManifestEntry
  -> Maybe (Fiber Unit)
  -> PrevPackPlan
  -> Aff MemoryTast
buildMemoryTast config muOpts prevSourcesPackPath compiledMap hashes reachableEntries goDepsFiber { prevSourcesFiber, deferredPrevPack } = do
  let
    totalCount = Array.length reachableEntries
    compiledCount = Map.size compiledMap
  -- Mutable cache of loaded modules & reusable mu CacheSession for lazy on-demand materialization.
  loadedRef <- liftEffect (Ref.new compiledMap)
  allLoadedRef <- liftEffect (Ref.new (compiledCount == totalCount))
  sessionRef <- liftEffect (Ref.new (Nothing :: Maybe Mu.CacheSession))
  let
    getSession = openOrReuseSession muOpts sessionRef

    loadPrevious :: String -> String -> Aff (Maybe (Module Ann))
    loadPrevious name oldHash = liftEffect do
      items <- Host.readPackEntries prevSourcesPackPath [ name <> ":" <> oldHash ]
      case Array.head items of
        Just it | it.ok -> do
          eSess <- getSession
          case eSess of
            Left _ -> pure Nothing
            Right sess -> do
              mat <- Mu.materializeFromSessionWithHost Host.gopursMuHost sess [ name ] (Map.singleton name it.value)
              case mat of
                Right r -> do
                  Ref.write (Just r.session) sessionRef
                  pure (map (\entry -> muModuleToCoreFn entry.coreModule) (Array.head r.modules))
                Left _ -> pure Nothing
        _ -> pure Nothing

    loadMany :: Array String -> Aff (Map String (Module Ann))
    loadMany names = do
      cur <- liftEffect (Ref.read loadedRef)
      let
        uniqueNames = dedupPreserve names
        missing = Array.filter (\n -> Map.member n hashes && not (Map.member n cur)) uniqueNames
      updated <-
        if Array.null missing then pure cur
        else do
          liftEffect $ Metrics.logVerbose ("[gopurs] mu: materializing " <> show (Array.length missing) <> " cached module(s) on demand")
          eSess <- liftEffect getSession
          case eSess of
            Left err -> throwError (error err)
            Right sess -> do
              matRes <- liftEffect (Mu.materializeFromSessionWithHost Host.gopursMuHost sess missing Map.empty)
              case matRes of
                Left errs -> throwError (error ("mu on-demand materialization failed: " <> show (Array.length errs) <> " error(s)"))
                Right r -> do
                  liftEffect (Ref.write (Just r.session) sessionRef)
                  let
                    pairs = Host.parMap (\entry -> Tuple entry.modKey (muModuleToCoreFn entry.coreModule)) r.modules
                    merged = foldl (\acc (Tuple k v) -> Map.insert k v acc) cur pairs
                  liftEffect (Ref.write merged loadedRef)
                  pure merged
      pure (foldl (\acc n -> case Map.lookup n updated of
        Just v -> Map.insert n v acc
        Nothing -> acc) Map.empty uniqueNames)

    loadOne :: String -> Aff (Maybe (Module Ann))
    loadOne name = do
      cur <- liftEffect (Ref.read loadedRef)
      case Map.lookup name cur of
        Just found -> pure (Just found)
        Nothing -> Map.lookup name <$> loadMany [ name ]

    loadAllFallback :: Aff (Map String (Module Ann))
    loadAllFallback = do
      alreadyAll <- liftEffect (Ref.read allLoadedRef)
      if alreadyAll then liftEffect (Ref.read loadedRef)
      else do
        let allNames = map _.name reachableEntries
        void (loadMany allNames)
        full <- liftEffect (Ref.read loadedRef)
        when (Map.size full == totalCount) $
          liftEffect (Ref.write true allLoadedRef)
        pure full

    awaitGoDeps :: Aff Unit
    awaitGoDeps = for_ goDepsFiber joinFiber

    awaitBackground :: Aff Unit
    awaitBackground = do
      awaitGoDeps
      for_ prevSourcesFiber joinFiber
      for_ deferredPrevPack identity

    cancelBackground :: Aff Unit
    cancelBackground = do
      for_ goDepsFiber \f -> void (attempt (killFiber (error "mu background go deps cancelled") f))
      for_ prevSourcesFiber \f -> void (attempt (killFiber (error "mu background prev-sources cancelled") f))

  pure
    { modules: compiledMap
    , hashes
    , sourceUsageCleared: not config.emitTcorefn
    , loadOne
    , loadMany
    , loadAll: loadAllFallback
    , loadPrevious
    , awaitGoDeps
    , awaitBackground
    , cancelBackground
    }

dedupPreserve :: Array String -> Array String
dedupPreserve xs =
  (foldl
    (\acc x ->
      if Set.member x acc.seen then acc
      else { seen: Set.insert x acc.seen, out: Array.snoc acc.out x }
    )
    { seen: Set.empty, out: [] }
    xs).out

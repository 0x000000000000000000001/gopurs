module Gopurs.Frontend.Compile
  ( runMuFrontend
  ) where

import Prelude

import Data.Argonaut.Core (stringify)
import Data.Argonaut.Encode (encodeJson)
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl, for_)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, throwError)
import Effect.Class (liftEffect)
import Effect.Console as Console
import Effect.Exception (error)
import Effect.Ref as Ref
import Gopurs.Cache.Wire as Wire
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Frontend.MuBridge (muModuleToCoreFn)
import Gopurs.Frontend.SpagoSources (discoverSpagoSources)
import Gopurs.Host.Metrics as Metrics
import Gopurs.Preparation (mapPreparationJobs)
import Mu.Api as Mu
import Mu.FFI.Host as Host
import PureScript.Backend.Optimizer.CoreFn (Ann, Module)

-- | Run the integrated `mu` frontend directly in memory and return a `MemoryTast`
-- | provider ready for PBO + Go codegen with zero `corefn.json` I/O on the hot path.
runMuFrontend :: CompilerConfig -> Aff MemoryTast
runMuFrontend config = Metrics.measure "mu frontend" \_ -> do
  spagoFiles <-
    if config.spagoMode then do
      res <- liftEffect (discoverSpagoSources { includeTests: config.spagoTest, packageName: config.spagoPackage, workspaceDir: "." })
      case res of
        Left err -> throwError (error err)
        Right fs -> pure fs
    else pure []
  explicitFiles <-
    if Array.null config.sources then pure []
    else liftEffect (Host.expandGlobs config.sources)
  let
    allFiles = dedupPreserve (spagoFiles <> explicitFiles)
  when (Array.null allFiles) $
    throwError (error "gopurs: no PureScript source files found for --spago/--sources")

  let
    outputDir = "output"
    cacheDir = outputDir <> "/.mu-cache"
    manifestPath = cacheDir <> "/tast-manifest.json"
    astPackPath = cacheDir <> "/tast-ast.pack"
    censorSet :: Set String
    censorSet = Set.fromFoldable config.censorCodes
    muOpts =
      (Mu.defaultCompileOptions outputDir)
        { cacheDir = Just cacheDir
        , emitCoreFnJson = config.emitTcorefn
        , quiet = true
        , expandGlobs = false
        , forceAll = config.forceBuild
        }

  convertedRef <- liftEffect (Ref.new (Map.empty :: Map String (Module Ann)))
  let
    onLevel :: Array Mu.CompiledModuleMem -> Effect Unit
    onLevel level = do
      let
        pairs = Host.parMap (\m -> Tuple m.modKey (muModuleToCoreFn m.coreModule)) level
      Ref.modify_ (\acc -> foldl (\m (Tuple k v) -> Map.insert k v m) acc pairs) convertedRef

  muRes <- liftEffect (Mu.compileFilesStreaming muOpts allFiles onLevel)
  case muRes of
    Left diags -> do
      liftEffect do
        if config.jsonErrors then
          Host.printLine (Mu.diagnosticsToPursJson [] diags)
        else
          for_ diags \d -> Host.printErrLine (Mu.formatDiagnosticText d)
      throwError (error ("mu frontend failed with " <> show (Array.length diags) <> " error(s)"))
    Right res -> do
      let
        filteredWarnings =
          Array.filter (\w -> not (Set.member w.code censorSet)) res.warnings
      liftEffect do
        if config.jsonErrors then
          when (not (Array.null filteredWarnings)) $
            Host.printLine (Mu.diagnosticsToPursJson filteredWarnings [])
        else
          for_ filteredWarnings \w -> Host.printErrLine (Mu.formatDiagnosticText w)
      when (config.strictWarnings && not (Array.null filteredWarnings)) $
        throwError (error ("mu frontend failed under --strict with " <> show (Array.length filteredWarnings) <> " warning(s)"))

      compiledMap <- liftEffect (Ref.read convertedRef)
      let
        totalCount = Array.length res.moduleEntries
        compiledCount = Map.size compiledMap
        cachedCount = Array.length res.cachedKeys
        hashes =
          Map.fromFoldable (map (\e -> Tuple e.name e.digest) res.moduleEntries)
        manifestJson = stringify (encodeJson res.moduleEntries)

      liftEffect $ Console.error
        ("[gopurs] mu: " <> show compiledCount <> " compiled, " <> show cachedCount <> " cached (" <> show totalCount <> " total)"
          <> (if config.emitTcorefn then " [+tcorefn]" else " [in-memory]"))

      -- Write compact manifest only when missing or changed so stat/mtime stays stable on cache hits.
      liftEffect do
        prev <- Host.readTextFile manifestPath
        when (not prev.ok || prev.value /= manifestJson) do
          wr <- Host.writeTextFile manifestPath manifestJson
          when (not wr.ok) $ Host.printErrLine wr.error

      -- Mutable cache of loaded modules for lazy on-demand materialization during this build.
      loadedRef <- liftEffect (Ref.new compiledMap)
      allLoadedRef <- liftEffect (Ref.new (compiledCount == totalCount))

      let
        packKeyFor name = case Map.lookup name hashes of
          Just d -> name <> ":" <> d
          Nothing -> name

        loadAllFallback :: Aff (Map String (Module Ann))
        loadAllFallback = do
          alreadyAll <- liftEffect (Ref.read allLoadedRef)
          if alreadyAll then liftEffect (Ref.read loadedRef)
          else do
            cur <- liftEffect (Ref.read loadedRef)
            let
              missingNames = Array.filter (\e -> not (Map.member e.name cur)) res.moduleEntries
              missingKeys = map (\e -> packKeyFor e.name) missingNames
            packItems <-
              if Array.null missingKeys then pure []
              else liftEffect (Host.readPackEntries astPackPath missingKeys)
            let
              okItems = Array.filter _.ok (Array.zipWith (\e it -> { name: e.name, ok: it.ok, value: it.value }) missingNames packItems)
            decodedPairs <-
              if Array.null okItems then pure []
              else
                mapPreparationJobs config.prepareJobs
                  (\it -> pure (map (Tuple it.name) (Wire.read it.value :: Maybe (Module Ann))))
                  okItems
            let
              fromPack = foldl (\m mb -> case mb of
                Just (Tuple k v) -> Map.insert k v m
                Nothing -> m) cur decodedPairs
            if Map.size fromPack == totalCount then do
              liftEffect do
                Ref.write fromPack loadedRef
                Ref.write true allLoadedRef
              pure fromPack
            else do
              liftEffect $ Console.error ("[gopurs] mu: materializing " <> show (totalCount - Map.size fromPack) <> " uncached AST(s) in memory")
              fullRes <- liftEffect (Mu.compileFiles (muOpts { forceAll = true, emitCoreFnJson = false }) allFiles)
              case fullRes of
                Left errs -> throwError (error ("mu materialization failed: " <> show (Array.length errs) <> " error(s)"))
                Right r -> do
                  let
                    pairs = Host.parMap (\m -> Tuple m.modKey (muModuleToCoreFn m.coreModule)) r.compiled
                    fullMap = foldl (\m (Tuple k v) -> Map.insert k v m) Map.empty pairs
                  liftEffect do
                    Ref.write fullMap loadedRef
                    Ref.write true allLoadedRef
                  pure fullMap

        loadOne :: String -> Aff (Maybe (Module Ann))
        loadOne name = do
          cur <- liftEffect (Ref.read loadedRef)
          case Map.lookup name cur of
            Just mod -> pure (Just mod)
            Nothing -> do
              items <- liftEffect (Host.readPackEntries astPackPath [ packKeyFor name ])
              case Array.head items of
                Just it | it.ok ->
                  case (Wire.read it.value :: Maybe (Module Ann)) of
                    Just mod -> do
                      liftEffect (Ref.modify_ (Map.insert name mod) loadedRef)
                      pure (Just mod)
                    Nothing -> do
                      full <- loadAllFallback
                      pure (Map.lookup name full)
                _ -> do
                  full <- loadAllFallback
                  pure (Map.lookup name full)

        publishAstPack :: Aff Unit
        publishAstPack = do
          when (not (Map.isEmpty compiledMap)) $ Metrics.measure "mu ast pack write" \_ -> do
            let
              entriesToEncode = Map.toUnfoldable compiledMap :: Array (Tuple String (Module Ann))
              resetPack = compiledCount == totalCount
            encodedItems <- mapPreparationJobs config.prepareJobs
              (\(Tuple name mod) -> liftEffect do
                wire <- Wire.writeV2 mod
                pure { path: packKeyFor name, content: wire })
              entriesToEncode
            wr <- liftEffect (Host.writePackEntries astPackPath resetPack encodedItems)
            when (not wr.ok) $ liftEffect (Host.printErrLine wr.error)

      pure
        { modules: compiledMap
        , hashes
        , loadOne
        , loadAll: loadAllFallback
        , publishAstPack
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

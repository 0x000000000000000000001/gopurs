module Gopurs.Frontend.Watch
  ( run
  ) where

import Prelude

import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Effect.Aff (Aff, attempt)
import Effect.Class (liftEffect)
import Effect.Console as Console
import Effect.Exception (message)
import Effect.Ref as Ref
import Gopurs.Driver (compileWithConfigCache)
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Frontend.MuHost as Host
import Gopurs.Frontend.SpagoSources (discoverSpagoProject)
import Gopurs.Host.Watch (waitForSourceChange)

-- | Explicit foreground `--watch` mode (zero background daemon).
-- | Keeps prepared caches, backend modules, and FFI digests warm in RAM
-- | while active, rebuilds incrementally on source changes, and exits cleanly on Ctrl+C.
run :: CompilerConfig -> Aff Unit
run config = do
  cacheRef <- liftEffect (Ref.new Nothing)
  backendsRef <- liftEffect (Ref.new Map.empty)
  ffiDigestsRef <- liftEffect (Ref.new Map.empty)

  let
    discoverWatchedFiles :: Aff (Array String)
    discoverWatchedFiles = do
      { spagoPurs, spagoGoGlobs } <-
        if config.spagoMode then do
          res <- liftEffect (discoverSpagoProject { includeTests: config.spagoTest, packageName: config.spagoPackage, workspaceDir: "." })
          pure case res of
            Right proj ->
              let
                localDirs = Array.filter (not <<< isSpagoCacheDir) proj.packageDirs
                goGlobs =
                  Array.concatMap
                    (\dir ->
                      [ joinWatchPath dir "src/**/*.go" ]
                        <> (if config.spagoTest then [ joinWatchPath dir "test/**/*.go" ] else [])
                    )
                    localDirs
              in
                { spagoPurs: proj.files, spagoGoGlobs: goGlobs }
            Left _ ->
              { spagoPurs: []
              , spagoGoGlobs:
                  [ "src/**/*.go" ] <> (if config.spagoTest then [ "test/**/*.go" ] else [])
              }
        else
          pure { spagoPurs: [], spagoGoGlobs: [] }

      spagoManifests <-
        if config.spagoMode then liftEffect do
          hasYaml <- Host.fileExists "spago.yaml"
          hasLock <- Host.fileExists "spago.lock"
          pure ((if hasYaml then [ "spago.yaml" ] else []) <> (if hasLock then [ "spago.lock" ] else []))
        else
          pure []

      explicitPurs <-
        if Array.null config.sources then pure []
        else liftEffect (Host.expandGlobs config.sources)

      explicitCompanionGo <-
        if Array.null explicitPurs then pure []
        else liftEffect do
          let candidates = Array.mapMaybe pursToGoPath explicitPurs
          checked <- traverse (\p -> map (\ex -> if ex then Just p else Nothing) (Host.fileExists p)) candidates
          pure (Array.catMaybes checked)

      let
        ffiGlobs = case config.ffiDirectory of
          Just dir | dir /= "" -> [ joinWatchPath dir "**/*.go" ]
          _ -> []
        allGoGlobs = dedupPreserve (spagoGoGlobs <> ffiGlobs)

      discoveredGo <-
        if Array.null allGoGlobs then pure []
        else liftEffect (Host.expandGlobs allGoGlobs)

      let
        allFiles = dedupPreserve (spagoPurs <> explicitPurs <> discoveredGo <> explicitCompanionGo <> spagoManifests)
      if Array.null allFiles then
        liftEffect (Host.expandGlobs [ "src/**/*.purs", "test/**/*.purs", "src/**/*.go", "test/**/*.go" ])
      else
        pure allFiles

    runOne :: Aff Unit
    runOne = do
      outcome <- attempt (compileWithConfigCache config cacheRef backendsRef ffiDigestsRef)
      case outcome of
        Right _ -> pure unit
        Left err ->
          liftEffect $ Console.error ("[gopurs] --watch build error: " <> message err)

    loop :: Aff Unit
    loop = do
      files <- discoverWatchedFiles
      liftEffect $ Console.error ("[gopurs] --watch: watching " <> show (Array.length files) <> " file(s) (Ctrl+C to stop)")
      changed <- liftEffect (waitForSourceChange files 150)
      if not changed then
        liftEffect $ Console.error "[gopurs] --watch: stopped cleanly"
      else do
        liftEffect $ Console.error "[gopurs] --watch: change detected, rebuilding..."
        runOne
        loop

  runOne
  loop

isSpagoCacheDir :: String -> Boolean
isSpagoCacheDir dir =
  String.contains (Pattern ".spago/") dir || String.contains (Pattern "/.spago") dir

joinWatchPath :: String -> String -> String
joinWatchPath dir rel =
  let
    clean = trimTrailingSlash dir
  in
    if clean == "" || clean == "." then rel else clean <> "/" <> rel
  where
  trimTrailingSlash s =
    if SCU.length s > 1 && SCU.takeRight 1 s == "/" then trimTrailingSlash (SCU.dropRight 1 s) else s

pursToGoPath :: String -> Maybe String
pursToGoPath p =
  if SCU.takeRight 5 p == ".purs" then Just (SCU.dropRight 5 p <> ".go")
  else Nothing

dedupPreserve :: Array String -> Array String
dedupPreserve xs =
  (foldl
    (\acc x ->
      if Set.member x acc.seen then acc
      else { seen: Set.insert x acc.seen, out: Array.snoc acc.out x }
    )
    { seen: Set.empty, out: [] }
    xs).out

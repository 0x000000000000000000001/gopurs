module Gopurs.Frontend.Watch
  ( run
  ) where

import Prelude

import Data.Array as Array
import Data.Either (Either(..))
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Effect.Aff (Aff, attempt)
import Effect.Class (liftEffect)
import Effect.Console as Console
import Effect.Exception (message)
import Effect.Ref as Ref
import Gopurs.Driver (compileWithConfigCache)
import Gopurs.Driver.Config (CompilerConfig)
import Gopurs.Frontend.MuHost as Host
import Gopurs.Frontend.SpagoSources (discoverSpagoSources)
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
      spagoFiles <-
        if config.spagoMode then do
          res <- liftEffect (discoverSpagoSources { includeTests: config.spagoTest, packageName: config.spagoPackage, workspaceDir: "." })
          pure case res of
            Right fs -> fs
            Left _ -> []
        else pure []
      explicitFiles <-
        if Array.null config.sources then pure []
        else liftEffect (Host.expandGlobs config.sources)
      let allFiles = spagoFiles <> explicitFiles
      if Array.null allFiles then
        liftEffect (Host.expandGlobs [ "src/**/*.purs", "test/**/*.purs" ])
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

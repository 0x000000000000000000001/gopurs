module Main (main) where

import Prelude

import Data.Array as Array
import Data.Either (Either(..))
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Effect (Effect)
import Effect.Aff (runAff_)
import Effect.Class (liftEffect)
import Effect.Console as Console
import Effect.Exception (message)
import Gopurs.Driver (compileWithConfigMeasured, compileWithConfigWarm)
import Gopurs.Driver.Config (CompilerConfig, readConfig)
import Gopurs.Frontend.MuHost as MuHost
import Gopurs.Frontend.Watch as Watch
import Gopurs.Host.Daemon as Daemon
import Gopurs.Host.Resident as Resident
import Gopurs.Host.Snapshot as Snapshot
import Gopurs.Runtime.Source (gopursVersion)
import Node.Process as Process

foreign import exitFailure :: Effect Unit
foreign import exitSuccess :: Effect Unit
foreign import cliArgs :: Effect (Array String)
foreign import initNativeDefaults :: Effect Unit

main :: Effect Unit
main = do
  args <- cliArgs
  if Array.elem "--help" args || Array.elem "-h" args then
    MuHost.printLine (helpText gopursVersion)
  else if Array.elem "--version" args || Array.elem "-V" args || Array.elem "-v" args then
    MuHost.printLine ("gopurs " <> gopursVersion)
  else case Array.uncons args of
    Just { head: "init", tail } ->
      runInit tail
    Just { head: "daemon", tail } ->
      Daemon.runDaemonCommand exitFailure initNativeDefaults runBuildForDaemon tail
    _ -> do
      resident <- MuHost.lookupEnv "GOPURS_RESIDENT"
      envDaemon <- Daemon.daemonEnvEnabled
      let
        hasDaemon = Array.elem "--daemon" args
        hasNoDaemon = Array.elem "--no-daemon" args
        hasWatch = Array.elem "--watch" args
        hasFromCorefn = Array.elem "--from-corefn" args
        mbSocket = extractSocketArg args
        useDaemon =
          resident /= Just "1"
            && not hasWatch
            && not hasNoDaemon
            && (hasDaemon || (envDaemon && not hasFromCorefn))
      if hasDaemon && hasNoDaemon then do
        Console.error "[gopurs] error: Choose either --daemon or --no-daemon, not both."
        exitFailure
      else if hasDaemon && hasWatch then do
        Console.error "[gopurs] error: --daemon cannot be combined with --watch."
        exitFailure
      else if useDaemon then do
        dRes <- Daemon.runViaDaemonClient mbSocket args
        if not dRes.fallback then
          Daemon.exitWithCode dRes.exitCode
        else
          runLocal false
      else
        runLocal true
  where
  runLocal :: Boolean -> Effect Unit
  runLocal allowDaemonTip = do
    initNativeDefaults
    Snapshot.withSnapshot $ runAff_ (onComplete allowDaemonTip) do
      config <- liftEffect readConfig
      resident <- liftEffect (MuHost.lookupEnv "GOPURS_RESIDENT")
      if resident == Just "1" then do
        Resident.run config
        pure { config, psMillis: 0.0, ranSingleBuild: false }
      else if config.watchMode then do
        Watch.run config
        pure { config, psMillis: 0.0, ranSingleBuild: false }
      else do
        liftEffect MuHost.enableBatchMode
        psMillis <- compileWithConfigMeasured config
        pure { config, psMillis, ranSingleBuild: true }

  runBuildForDaemon :: Daemon.DaemonBuildContext -> CompilerConfig -> Effect Int
  runBuildForDaemon ctx config =
    Daemon.runAffSync (compileWithConfigWarm ctx.warmMu config ctx.preparedCache ctx.backends ctx.ffiDigests) >>= case _ of
      Right _ -> pure 0
      Left err -> do
        Console.error ("[gopurs] error: " <> err)
        pure 1

  -- Observe the result only after the driver's brackets and supervision have
  -- finished. A discarded Aff fiber does not report failure to the native CLI.
  onComplete allowDaemonTip result = do
    Snapshot.release
    case result of
      Right outcome -> do
        when
          ( allowDaemonTip
              && outcome.ranSingleBuild
              && Daemon.isDaemonSupported
              && not outcome.config.quiet
              && not outcome.config.jsonErrors
              && not outcome.config.noDaemon
              && outcome.psMillis >= 250.0
          )
          do
            tty <- Daemon.isInteractiveStderr
            when tty $
              Console.error "[gopurs] tip: pass --daemon (or set GOPURS_DAEMON=1) for faster incremental rebuilds"
        exitSuccess
      Left err -> do
        Console.error ("[gopurs] error: " <> message err)
        exitFailure

extractSocketArg :: Array String -> Maybe String
extractSocketArg args = go 0
  where
  n = Array.length args
  go i
    | i >= n = Nothing
    | otherwise = case Array.index args i of
        Just "--socket" -> Array.index args (i + 1)
        Just a -> case String.stripPrefix (Pattern "--socket=") a of
          Just v -> Just v
          Nothing -> go (i + 1)
        Nothing -> Nothing

helpText :: String -> String
helpText version = String.joinWith "\n"
  [ "gopurs " <> version <> " - Autonomous PureScript-to-Go compiler (embedded mu + PBO + Go codegen)"
  , ""
  , "Usage:"
  , "  gopurs [options]                        Compile PureScript to Go (and optionally build executable)"
  , "  gopurs init [dir] [--force]             Create a ready-to-run starter project"
  , "  gopurs daemon <start|stop|status>       Manage the optional persistent build daemon"
  , ""
  , "Quick examples:"
  , "  gopurs init hello && cd hello && gopurs --main Main -o hello && ./hello"
  , "  gopurs --main Main -o app               Build a native executable from a Spago project"
  , "  gopurs --dev --daemon --main Main -o app  Fast incremental rebuild via persistent daemon"
  , "  gopurs --dev --watch --main Main -o app Fast incremental dev build + file watcher"
  , "  gopurs --sources \"src/**/*.purs\" --main Main -o app"
  , ""
  , "Common options:"
  , "  --main <Module>         Entry module (enables reachability FFI checks & tree-shaking)"
  , "  --output <dir>          Build and cache directory (default: output)"
  , "  -o, --out <path>        Build the final Go executable at <path>"
  , "  --build                 Build the final Go executable at <output>/app"
  , "  --dev                   Fast development profile (less specialization/inlining, go -N -l)"
  , "  --release               Optimized release profile (default)"
  , "  --daemon                Use the persistent Unix-socket build daemon (auto-starts on demand)"
  , "  --no-daemon             Run in-process (overrides GOPURS_DAEMON=1)"
  , "  --socket <path>         Custom Unix socket path for --daemon / gopurs daemon"
  , "  --watch                 Foreground watch mode: rebuild incrementally on source changes"
  , "  --force                 Bypass incremental caches and recompute everything"
  , "  --ffi <dir>             Additional directory to search for .go FFI files"
  , ""
  , "Frontend & input options:"
  , "  --spago                 Discover sources from spago.yaml / spago.lock (auto-enabled)"
  , "  --spago-test            Include test/**/*.purs and test dependencies"
  , "  --spago-package <name>  Select one package in a multi-package Spago workspace"
  , "  --sources <glob>        Compile explicit .purs file globs (repeatable)"
  , "  --from-corefn           Read pre-generated <output>/*/corefn.json instead of running mu"
  , "  --emit-tcorefn          Also write <output>/<Module>/corefn.json alongside in-memory IR"
  , "  --json-errors           Emit compiler diagnostics as PureScript-compatible JSON"
  , "  --censor-codes <codes>  Suppress comma-separated warning codes (repeatable)"
  , "  --strict                Treat warnings as errors"
  , "  --rewrite-limit <n>     Optimizer rewrite budget (default: 10000)"
  , ""
  , "Other options:"
  , "  --explain-routing       Print per-site Data.Array auto-parallelism routing decisions"
  , "  --no-gpu                Disable Tier-3 GPU WGSL kernel codegen (stay 2-tier CPU)"
  , "  --verbose               Print detailed internal phase and cache diagnostics"
  , "  -q, --quiet             Suppress progress and timing lines (errors/warnings only)"
  , "  -v, -V, --version       Print version and exit"
  , "  -h, --help              Show this help and exit"
  , ""
  , "Docs: https://github.com/0x000000000000000000001/gopurs/blob/main/docs/cli.md"
  ]

runInit :: Array String -> Effect Unit
runInit initArgs = do
  let
    force = Array.elem "--force" initArgs
    unknownFlags = Array.filter (\a -> a /= "--force" && SCU.take 1 a == "-") initArgs
    positionals = Array.filter (\a -> SCU.take 1 a /= "-") initArgs
  case Array.head unknownFlags of
    Just bad -> do
      Console.error ("[gopurs] error: unknown option for init: " <> bad <> " (expected: gopurs init [dir] [--force])")
      exitFailure
    Nothing ->
      if Array.length positionals > 1 then do
        Console.error "[gopurs] error: gopurs init accepts at most one directory argument"
        exitFailure
      else do
        cwd <- Process.cwd
        let
          rawDir = fromMaybe "." (Array.head positionals)
          dir = trimTrailingSlashes rawDir
          inCurrent = dir == "" || dir == "."
          joinDir rel = if inCurrent then rel else dir <> "/" <> rel
          pkgName = sanitizePackageName (baseName (if inCurrent then cwd else dir))
          srcDir = joinDir "src"
          files =
            [ { path: joinDir "spago.yaml", content: starterSpagoYaml pkgName }
            , { path: joinDir "src/Main.purs", content: starterMainPurs }
            , { path: joinDir "src/Main.go", content: starterMainGo }
            , { path: joinDir ".gitignore", content: starterGitignore pkgName }
            ]
        conflict <-
          if force then pure Nothing
          else findFirstExisting (map _.path files)
        case conflict of
          Just existing -> do
            Console.error ("[gopurs] error: " <> existing <> " already exists (pass --force to overwrite)")
            exitFailure
          Nothing -> do
            mkRes <- MuHost.mkdirAll srcDir
            if not mkRes.ok then do
              Console.error ("[gopurs] error: failed to create " <> srcDir <> ": " <> mkRes.error)
              exitFailure
            else do
              writeErr <- writeAllFiles files
              case writeErr of
                Just err -> do
                  Console.error ("[gopurs] error: " <> err)
                  exitFailure
                Nothing -> do
                  let
                    locLabel = if inCurrent then "current directory" else dir <> "/"
                    cdStep = if inCurrent then [] else [ "  cd " <> dir ]
                  MuHost.printLine $ String.joinWith "\n" $
                    [ "Initialized gopurs project in " <> locLabel
                    , "  " <> joinDir "spago.yaml"
                    , "  " <> joinDir "src/Main.purs"
                    , "  " <> joinDir "src/Main.go"
                    , "  " <> joinDir ".gitignore"
                    , ""
                    , "Next steps:"
                    ] <> cdStep <>
                    [ "  gopurs --main Main -o " <> pkgName
                    , "  ./" <> pkgName
                    , ""
                    , "Fast dev loop:"
                    , "  gopurs --dev --watch --main Main -o " <> pkgName
                    , "  gopurs --daemon --dev --main Main -o " <> pkgName
                    ]

findFirstExisting :: Array String -> Effect (Maybe String)
findFirstExisting paths = go 0
  where
  go i = case Array.index paths i of
    Nothing -> pure Nothing
    Just p -> do
      ex <- MuHost.fileExists p
      if ex then pure (Just p) else go (i + 1)

writeAllFiles :: Array { path :: String, content :: String } -> Effect (Maybe String)
writeAllFiles files = go 0
  where
  go i = case Array.index files i of
    Nothing -> pure Nothing
    Just f -> do
      res <- MuHost.writeTextFile f.path f.content
      if not res.ok then pure (Just ("failed to write " <> f.path <> ": " <> res.error))
      else go (i + 1)

trimTrailingSlashes :: String -> String
trimTrailingSlashes s =
  if SCU.length s > 1 && SCU.takeRight 1 s == "/" then
    trimTrailingSlashes (SCU.dropRight 1 s)
  else s

baseName :: String -> String
baseName p =
  let parts = Array.filter (_ /= "") (String.split (Pattern "/") p)
  in fromMaybe "hello" (Array.last parts)

sanitizePackageName :: String -> String
sanitizePackageName raw =
  let
    lower = String.toLower raw
    chars = SCU.toCharArray lower
    keep c =
      (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-'
    cleaned = SCU.fromCharArray (map (\c -> if keep c then c else '-') chars)
    trimmed = trimHyphens cleaned
  in
    if trimmed == "" then "hello" else trimmed
  where
  trimHyphens s =
    let
      s1 = if SCU.take 1 s == "-" then trimHyphens (SCU.drop 1 s) else s
    in
      if SCU.takeRight 1 s1 == "-" then trimHyphens (SCU.dropRight 1 s1) else s1

starterSpagoYaml :: String -> String
starterSpagoYaml name = String.joinWith "\n"
  [ "package:"
  , "  name: " <> name
  , "  dependencies: []"
  , ""
  ]

starterMainPurs :: String
starterMainPurs = String.joinWith "\n"
  [ "module Main where"
  , ""
  , "foreign import data Effect :: Type -> Type"
  , "data Unit = Unit"
  , ""
  , "-- Pure PureScript ADT and tail-recursive loop (compiled to unboxed Go)"
  , "data Greeting = Hello String"
  , ""
  , "message :: Greeting -> String"
  , "message (Hello target) = target"
  , ""
  , "fib :: Int -> Int"
  , "fib n = go n 0 1"
  , "  where"
  , "  go 0 a _ = a"
  , "  go k a b = go (subInt k 1) b (addInt a b)"
  , ""
  , "-- Ordinary Go FFI implemented in src/Main.go (zero runtime imports)"
  , "foreign import addInt :: Int -> Int -> Int"
  , "foreign import subInt :: Int -> Int -> Int"
  , "foreign import printReport :: String -> Int -> Effect Unit"
  , ""
  , "main :: Effect Unit"
  , "main = printReport (message (Hello \"Hello from gopurs!\")) (fib 35)"
  , ""
  ]

starterMainGo :: String
starterMainGo = String.joinWith "\n"
  [ "package main"
  , ""
  , "import \"fmt\""
  , ""
  , "func AddInt(a, b int64) int64 {"
  , "\treturn a + b"
  , "}"
  , ""
  , "func SubInt(a, b int64) int64 {"
  , "\treturn a - b"
  , "}"
  , ""
  , "func PrintReport(greeting string, fib35 int64) {"
  , "\tfmt.Println(greeting)"
  , "\tfmt.Printf(\"fib(35) = %d\\n\", fib35)"
  , "}"
  , ""
  ]

starterGitignore :: String -> String
starterGitignore binName = String.joinWith "\n"
  [ "output/"
  , binName
  , ""
  ]

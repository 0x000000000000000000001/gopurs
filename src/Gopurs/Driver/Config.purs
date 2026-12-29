module Gopurs.Driver.Config (CompilerConfig, readConfig, readConfigFromArgs) where

import Prelude

import Control.Alt ((<|>))
import Data.Array as Array
import Data.Int as Int
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Effect (Effect)
import Effect.Exception (throw)
import Gopurs.Codegen.Emission (EmissionOptions)
import Gopurs.Frontend.MuHost as MuHost
import Gopurs.Host.Metrics as Metrics
import Gopurs.Intrinsics.ArrayIntrinsics.ExplainRouting as ExplainRouting
import Gopurs.Runtime.Gpu as Gpu
import Node.Process as Process
import PureScript.Backend.Optimizer.App (parseCLIArgs)

-- Only options consumed by the Go backend belong here. The shared PBO parser
-- also recognises options used by other backends.
type CompilerConfig =
  { mainModule :: Maybe String
  , explicitMain :: Boolean
  , ffiDirectory :: Maybe String
  , rewriteLimit :: Int
  , devMode :: Boolean
  , prepareJobs :: Int
  , optimizerJobs :: Int
  , emission :: EmissionOptions
  , allocationProfile :: Maybe String
  , forceBuild :: Boolean
  , goPackages :: Boolean
  , buildManifest :: Boolean
  , noPrune :: Boolean
  , noPostPboDemand :: Boolean
  , emitPprof :: Boolean
  , sources :: Array String
  , spagoMode :: Boolean
  , spagoTest :: Boolean
  , spagoPackage :: Maybe String
  , emitTcorefn :: Boolean
  , jsonErrors :: Boolean
  , censorCodes :: Array String
  , strictWarnings :: Boolean
  , memoryTast :: Boolean
  , watchMode :: Boolean
  , buildBinary :: Maybe String
  , outputDir :: String
  , verbose :: Boolean
  , quiet :: Boolean
  , explainRouting :: Boolean
  , noGpu :: Boolean
  , daemonMode :: Boolean
  , noDaemon :: Boolean
  , daemonSocket :: Maybe String
  }

readConfig :: Effect CompilerConfig
readConfig = Process.argv >>= readConfigFromArgs

readConfigFromArgs :: Array String -> Effect CompilerConfig
readConfigFromArgs argv = do
  let args = parseCLIArgs argv
  let devMode = Array.elem "--dev" argv
  when (devMode && Array.elem "--release" argv) $
    throw "Choose either --dev or --release, not both."
  outputDirOpt <- readRequiredOptionValue "--output" argv
  daemonSocket <- readRequiredOptionValue "--socket" argv
  let
    outputDir = fromMaybe "output" outputDirOpt
    daemonMode = Array.elem "--daemon" argv
    noDaemon = Array.elem "--no-daemon" argv
    sources = collectOptionValues "--sources" argv
    spagoTest = Array.elem "--spago-test" argv
    explicitSpago = Array.elem "--spago" argv || spagoTest
    fromCorefn = Array.elem "--from-corefn" argv
    spagoPackage = firstOptionValue "--spago-package" argv
    emitTcorefn = Array.elem "--emit-tcorefn" argv || hasCodegenTcorefn argv
    jsonErrors = Array.elem "--json-errors" argv
    censorCodes =
      Array.concatMap
        (\v -> Array.filter (_ /= "") (map String.trim (String.split (Pattern ",") v)))
        (collectOptionValues "--censor-codes" argv)
    strictWarnings = Array.elem "--strict" argv
    watchMode = Array.elem "--watch" argv
    outBinOpt = firstOptionValue "-o" argv <|> firstOptionValue "--out" argv
    buildBinary =
      case outBinOpt of
        Just path -> Just path
        Nothing -> if Array.elem "--build" argv then Just (outputDir <> "/app") else Nothing
  -- Autonomous mode is the default in Spago projects whenever no pre-generated
  -- `<outputDir>/*/corefn.json` is present (and `--from-corefn` is not requested).
  autoSpago <-
    if explicitSpago || not (Array.null sources) || fromCorefn then
      pure false
    else do
      hasYaml <- MuHost.fileExists "spago.yaml"
      if not hasYaml then
        pure false
      else do
        hasLegacyCorefn <- MuHost.hasCorefnOutput outputDir
        pure (not hasLegacyCorefn)
  let
    spagoMode = explicitSpago || autoSpago
    memoryTast = spagoMode || not (Array.null sources)
  when (not memoryTast && not fromCorefn) do
    hasOutput <- MuHost.fileExists outputDir
    when (not hasOutput) $
      throw ("no spago.yaml, --sources, or pre-generated " <> outputDir <> "/ found in this directory. Run 'gopurs init <dir>' to create a starter project, or 'gopurs --help' for usage.")
  prepareJobs <- readJobs "GOPURS_PREPARE_JOBS" 2
  emitJobs <- readJobs "GOPURS_EMIT_JOBS" 8
  optimizerJobs <- readJobs "GOPURS_PBO_JOBS" 1
  pipeline <- MuHost.lookupEnv "GOPURS_PIPELINE"
  allocationProfile <- MuHost.lookupEnv "GOPURS_ALLOC_PROFILE"
  forceBuild <- MuHost.lookupEnv "GOPURS_FORCE_BUILD"
  goPackages <- MuHost.lookupEnv "GOPURS_GO_PACKAGES"
  buildManifest <- MuHost.lookupEnv "GOPURS_BUILD_MANIFEST"
  noPrune <- MuHost.lookupEnv "GOPURS_NO_PRUNE"
  noPostPboDemand <- MuHost.lookupEnv "GOPURS_NO_POST_PBO_DEMAND"
  emitPprof <- MuHost.lookupEnv "GOPURS_EMIT_PPROF"
  verboseEnv <- MuHost.lookupEnv "GOPURS_VERBOSE"
  quietEnv <- MuHost.lookupEnv "GOPURS_QUIET"
  noGpuEnv <- MuHost.lookupEnv "GOPURS_NO_GPU"
  let
    verbose = verboseEnv == Just "1" || Array.elem "--verbose" argv
    quiet = quietEnv == Just "1" || Array.elem "--quiet" argv || Array.elem "-q" argv
    explainRouting = Array.elem "--explain-routing" argv
    noGpu = noGpuEnv == Just "1" || Array.elem "--no-gpu" argv
  when (verbose && quiet) $
    throw "Choose either --verbose or --quiet, not both."
  when (daemonMode && noDaemon) $
    throw "Choose either --daemon or --no-daemon, not both."
  when (daemonMode && watchMode) $
    throw "--daemon cannot be combined with --watch."
  Metrics.setVerbosity quiet verbose
  ExplainRouting.setExplainRouting explainRouting
  Gpu.setNoGpu noGpu
  pure
    { mainModule: args.mbMainModule
    , explicitMain: Array.elem "--main" argv
    , ffiDirectory: args.mbFfiDir
    , rewriteLimit: fromMaybe 10_000 args.mbRewriteLimit
    , devMode
    -- Preparation partitions its own tasks and caps concurrency at eight.
    , prepareJobs: max 1 (min 8 prepareJobs)
    , optimizerJobs: boundedJobs optimizerJobs
    , emission: { jobs: boundedJobs emitJobs, pipelined: pipeline /= Just "0" }
    , allocationProfile
    , forceBuild: forceBuild == Just "1" || Array.elem "--force" argv || explainRouting
    , goPackages: goPackages == Just "1"
    , buildManifest: buildManifest == Just "1"
    , noPrune: noPrune == Just "1"
    , noPostPboDemand: noPostPboDemand == Just "1"
    , emitPprof: emitPprof == Just "1"
    , sources
    , spagoMode
    , spagoTest
    , spagoPackage
    , emitTcorefn
    , jsonErrors
    , censorCodes
    , strictWarnings
    , memoryTast
    , watchMode
    , buildBinary
    , outputDir
    , verbose
    , quiet
    , explainRouting
    , noGpu
    , daemonMode
    , noDaemon
    , daemonSocket
    }

collectOptionValues :: String -> Array String -> Array String
collectOptionValues flag argv = go 0 []
  where
  n = Array.length argv
  eqPrefix = Pattern (flag <> "=")
  go i acc =
    if i >= n then acc
    else case Array.index argv i of
      Just cur | cur == flag ->
        case Array.index argv (i + 1) of
          Just val -> go (i + 2) (Array.snoc acc val)
          Nothing -> acc
      Just cur -> case String.stripPrefix eqPrefix cur of
        Just val -> go (i + 1) (Array.snoc acc val)
        Nothing -> go (i + 1) acc
      Nothing -> acc

readRequiredOptionValue :: String -> Array String -> Effect (Maybe String)
readRequiredOptionValue flag argv = go 0 Nothing
  where
  n = Array.length argv
  eqPrefix = Pattern (flag <> "=")
  go i found =
    if i >= n then pure found
    else case Array.index argv i of
      Just cur | cur == flag ->
        case Array.index argv (i + 1) of
          Just val | val /= "" && String.indexOf (Pattern "-") val /= Just 0 ->
            go (i + 2) (Just val)
          _ -> throw ("Missing or invalid value for " <> flag <> ".")
      Just cur -> case String.stripPrefix eqPrefix cur of
        Just val ->
          if val == "" then throw ("Empty value for " <> flag <> ".")
          else go (i + 1) (Just val)
        Nothing -> go (i + 1) found
      Nothing -> pure found

firstOptionValue :: String -> Array String -> Maybe String
firstOptionValue flag argv = Array.head (collectOptionValues flag argv)

hasCodegenTcorefn :: Array String -> Boolean
hasCodegenTcorefn argv =
  Array.any
    (\v -> Array.any (\part -> String.trim part == "tcorefn" || String.trim part == "corefn") (String.split (Pattern ",") v))
    (collectOptionValues "--codegen" argv)

readJobs :: String -> Int -> Effect Int
readJobs variable fallback = do
  configured <- MuHost.lookupEnv variable
  pure (fromMaybe fallback (configured >>= Int.fromString))

boundedJobs :: Int -> Int
boundedJobs = max 1 <<< min 64

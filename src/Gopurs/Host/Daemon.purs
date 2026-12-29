-- | Persistent Unix-socket build daemon (`gopurs daemon` / `gopurs --daemon`).
-- | Keeps warm in-memory Spago project discovery, `WarmMuCache` interfaces,
-- | prepared PBO caches, and backend modules across invocations for fast no-op
-- | checks and incremental rebuilds with byte-exact parity against cold builds.
module Gopurs.Host.Daemon
  ( DaemonBuildContext
  , isDaemonSupported
  , daemonEnvEnabled
  , isInteractiveStderr
  , defaultSocketPath
  , runDaemonCommand
  , runViaDaemonClient
  , runAffSync
  , exitWithCode
  ) where

import Prelude

import Data.Argonaut.Decode (decodeJson)
import Data.Argonaut.Parser (jsonParser)
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust, isNothing)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, runAff_)
import Effect.Console as Console
import Effect.Exception (message, try)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Gopurs.Driver.Config (CompilerConfig, readConfigFromArgs)
import Gopurs.Driver.Prepare (PreparedCache)
import Gopurs.Frontend.Compile (DaemonWarmState)
import Gopurs.Frontend.MuHost as MuHost
import Gopurs.Frontend.SpagoSources (SpagoProject)
import Gopurs.Host.Metrics as Metrics
import Gopurs.Host.Snapshot as Snapshot
import Mu.Api (StatItem, WarmMuCache, emptyWarmMuCache)
import PureScript.Backend.Optimizer.Convert (BackendModule)

foreign import data DaemonServer :: Type
foreign import data DaemonConn :: Type
foreign import data DaemonLatch :: Type

type EnvEntry =
  { key :: String
  , value :: String
  }

type StartResult =
  { ok :: Boolean
  , alreadyRunning :: Boolean
  , message :: String
  }

type StopResult =
  { ok :: Boolean
  , wasRunning :: Boolean
  , message :: String
  }

type StatusResult =
  { running :: Boolean
  , message :: String
  }

type ClientBuildResult =
  { fallback :: Boolean
  , exitCode :: Int
  }

type BindServerResult =
  { ok :: Boolean
  , error :: String
  , server :: DaemonServer
  }

type DaemonReq =
  { kind :: String
  , cwd :: String
  , args :: Array String
  , env :: Array EnvEntry
  , conn :: DaemonConn
  }

type CaptureResult =
  { exitCode :: Int
  , stdout :: String
  , stderr :: String
  }

type LatchResult =
  { ok :: Boolean
  , error :: String
  }

-- | Per-workspace warm memory handed into the driver for a single daemon build.
type DaemonBuildContext =
  { warmMu :: Maybe (Ref DaemonWarmState)
  , preparedCache :: Ref (Maybe PreparedCache)
  , backends :: Ref (Map String BackendModule)
  , ffiDigests :: Ref (Map String String)
  }

foreign import isDaemonSupported :: Boolean
foreign import daemonEnvEnabled :: Effect Boolean
foreign import isInteractiveStderr :: Effect Boolean
foreign import exitProcessArena :: Effect Unit
foreign import currentWorkingDir :: Effect String
foreign import defaultSocketPath :: Effect String
foreign import daemonStart :: String -> Effect StartResult
foreign import daemonStop :: String -> Effect StopResult
foreign import daemonStatus :: String -> Effect StatusResult
foreign import daemonClientBuild :: String -> Array String -> Effect ClientBuildResult
foreign import daemonBind :: String -> Effect BindServerResult
foreign import daemonAccept :: DaemonServer -> Effect DaemonReq
foreign import daemonReplyStatus :: DaemonConn -> DaemonServer -> Int -> Effect Unit
foreign import daemonReplyStop :: DaemonConn -> Effect Unit
foreign import daemonReplyBuild :: DaemonConn -> Int -> String -> String -> Effect Unit
foreign import daemonCloseServer :: DaemonServer -> Effect Unit
foreign import setCurrentDir :: String -> Effect String
foreign import withDirAndEnvImpl :: forall a. String -> Array EnvEntry -> (Unit -> Effect a) -> Effect a
foreign import runCapturedInDirImpl :: String -> Array EnvEntry -> (Unit -> Effect Int) -> Effect CaptureResult
foreign import newLatch :: Effect DaemonLatch
foreign import signalLatch :: DaemonLatch -> Boolean -> String -> Effect Unit
foreign import waitLatch :: DaemonLatch -> Effect LatchResult
foreign import exitWithCode :: Int -> Effect Unit

maxCachedWorkspaces :: Int
maxCachedWorkspaces = 4

type CachedWorkspace =
  { outScopeKey :: String
  , structPaths :: Array String
  , structStats :: Array StatItem
  , watchedPaths :: Array String
  , watchedStats :: Array StatItem
  , cachedProject :: Maybe SpagoProject
  , cachedStdout :: String
  , cachedWarnings :: String
  , lastUsed :: Int
  }

type WarmWorkspaceEntry =
  { muCache :: WarmMuCache
  , preparedCache :: Ref (Maybe PreparedCache)
  , backends :: Ref (Map String BackendModule)
  , ffiDigests :: Ref (Map String String)
  , profileKey :: String
  , lastUsed :: Int
  }

type TastManifestEntry =
  { name :: String
  , path :: String
  , digest :: String
  }

-- | Block synchronously on an `Aff Unit` inside the daemon server thread.
runAffSync :: Aff Unit -> Effect (Either String Unit)
runAffSync aff = do
  latch <- newLatch
  runAff_
    ( case _ of
        Right _ -> signalLatch latch false ""
        Left err -> signalLatch latch true (message err)
    )
    aff
  res <- waitLatch latch
  pure (if res.ok then Right unit else Left res.error)

-- | Client fast path for `gopurs --daemon ...`: strips daemon flags, auto-starts
-- | the daemon if needed, forwards stdout/stderr, and returns whether the caller
-- | should fall back to an in-process build.
runViaDaemonClient
  :: Maybe String -> Array String -> Effect { fallback :: Boolean, exitCode :: Int }
runViaDaemonClient mbSocket rawArgs
  | not isDaemonSupported = pure { fallback: true, exitCode: 0 }
  | otherwise = do
      sockPath <- resolveSocket mbSocket
      let forwarded = stripDaemonFlags rawArgs
      daemonClientBuild sockPath forwarded

-- | Dispatch `gopurs daemon <start|stop|status|serve> [--socket <path>]`.
runDaemonCommand
  :: Effect Unit
  -> Effect Unit
  -> (DaemonBuildContext -> CompilerConfig -> Effect Int)
  -> Array String
  -> Effect Unit
runDaemonCommand exitFailure initServe runBuild rawTail =
  if not isDaemonSupported then do
    Console.error "[gopurs] error: persistent daemon mode requires the native gopurs-native binary on Unix"
    exitFailure
  else case parseDaemonSubcommand (expandSocketEq rawTail) of
    Left err -> do
      Console.error ("[gopurs] error: " <> err)
      exitFailure
    Right cmd -> do
      sockPath <- resolveSocket cmd.socket
      case cmd.action of
        "start" -> do
          res <- daemonStart sockPath
          if res.ok then MuHost.printLine res.message
          else do
            Console.error ("[gopurs] error: " <> res.message)
            exitFailure
        "stop" -> do
          res <- daemonStop sockPath
          if res.ok then MuHost.printLine res.message
          else do
            Console.error ("[gopurs] error: " <> res.message)
            exitFailure
        "status" -> do
          res <- daemonStatus sockPath
          MuHost.printLine res.message
          when (not res.running) exitFailure
        "serve" ->
          runServe exitFailure initServe runBuild sockPath
        other -> do
          Console.error ("[gopurs] error: unknown daemon action: " <> other)
          exitFailure

runServe
  :: Effect Unit
  -> Effect Unit
  -> (DaemonBuildContext -> CompilerConfig -> Effect Int)
  -> String
  -> Effect Unit
runServe exitFailure initServe runBuild sockPath = do
  exitProcessArena
  initServe
  Snapshot.withSnapshot do
    bindRes <- daemonBind sockPath
    if not bindRes.ok then do
      Snapshot.release
      Console.error ("[gopurs] error: " <> bindRes.error)
      exitFailure
    else do
      cacheRef <- Ref.new (Map.empty :: Map String CachedWorkspace)
      warmRef <- Ref.new (Map.empty :: Map String WarmWorkspaceEntry)
      tickRef <- Ref.new 0
      serveLoop bindRes.server cacheRef warmRef tickRef runBuild
      Snapshot.release

serveLoop
  :: DaemonServer
  -> Ref (Map String CachedWorkspace)
  -> Ref (Map String WarmWorkspaceEntry)
  -> Ref Int
  -> (DaemonBuildContext -> CompilerConfig -> Effect Int)
  -> Effect Unit
serveLoop server cacheRef warmRef tickRef runBuild = do
  req <- daemonAccept server
  case req.kind of
    "eof" ->
      daemonCloseServer server
    "stop" -> do
      daemonReplyStop req.conn
      daemonCloseServer server
    "status" -> do
      wsCount <- Map.size <$> Ref.read cacheRef
      daemonReplyStatus req.conn server wsCount
      serveLoop server cacheRef warmRef tickRef runBuild
    "build" -> do
      reply <- handleBuildRequest cacheRef warmRef tickRef runBuild req
      daemonReplyBuild req.conn reply.exitCode reply.stdout reply.stderr
      serveLoop server cacheRef warmRef tickRef runBuild
    _ ->
      serveLoop server cacheRef warmRef tickRef runBuild

handleBuildRequest
  :: Ref (Map String CachedWorkspace)
  -> Ref (Map String WarmWorkspaceEntry)
  -> Ref Int
  -> (DaemonBuildContext -> CompilerConfig -> Effect Int)
  -> DaemonReq
  -> Effect CaptureResult
handleBuildRequest cacheRef warmRef tickRef runBuild req = do
  t0 <- Metrics.now
  chdirErr <- setCurrentDir req.cwd
  if chdirErr /= "" then
    pure { exitCode: 1, stdout: "", stderr: "[gopurs] error: failed to chdir to " <> req.cwd <> ": " <> chdirErr <> "\n" }
  else do
    parsedCfg <- withDirAndEnvImpl req.cwd req.env (\_ -> try (readConfigFromArgs req.args))
    case parsedCfg of
      Left err ->
        pure { exitCode: 1, stdout: "", stderr: "[gopurs] error: " <> message err <> "\n" }
      Right config ->
        handleParsedBuildRequest cacheRef warmRef tickRef runBuild req t0 config

handleParsedBuildRequest
  :: Ref (Map String CachedWorkspace)
  -> Ref (Map String WarmWorkspaceEntry)
  -> Ref Int
  -> (DaemonBuildContext -> CompilerConfig -> Effect Int)
  -> DaemonReq
  -> Number
  -> CompilerConfig
  -> Effect CaptureResult
handleParsedBuildRequest cacheRef warmRef tickRef runBuild req t0 config = do
  let
    cwd = req.cwd
    absOut = resolveAgainst cwd config.outputDir
    outScopeKey = cwd <> "\x00" <> absOut
    bKey = buildKey cwd absOut req.env config
    eligibleNoOp =
      config.memoryTast
        && not config.forceBuild
        && not config.verbose
        && not config.explainRouting
        && isNothing config.allocationProfile
  mbPrev <-
    if not config.memoryTast || config.forceBuild then pure Nothing
    else Map.lookup bKey <$> Ref.read cacheRef
  hitOk <- case mbPrev of
    Just entry | eligibleNoOp -> do
      curStats <- MuHost.statFilesPar entry.watchedPaths
      pure (statsMatch entry.watchedStats curStats)
    _ -> pure false
  case mbPrev of
    Just entry | hitOk -> do
      tick <- Ref.modify (_ + 1) tickRef
      Ref.modify_ (Map.insert bKey (entry { lastUsed = tick })) cacheRef
      Ref.modify_
        ( \wm -> case Map.lookup outScopeKey wm of
            Just w -> Map.insert outScopeKey (w { lastUsed = tick }) wm
            Nothing -> wm
        )
        warmRef
      t1 <- Metrics.now
      let
        elapsedMs = show (Int.round (t1 - t0))
        progressBlock =
          if config.quiet then ""
          else
            "[gopurs] cache hit: inputs and outputs verified; 0 modules optimized/emitted\n"
              <> (if isJust config.buildBinary then "[gopurs] go build: 0 ms (cached binary)\n" else "")
              <> "[gopurs] backend total: " <> elapsedMs <> " ms\n"
      pure
        { exitCode: 0
        , stdout: entry.cachedStdout
        , stderr: entry.cachedWarnings <> progressBlock
        }
    _ -> do
      let
        muCacheDir = joinPath absOut ".mu-cache"
      manifestExists <- MuHost.fileExists (joinPath muCacheDir "manifest.txt")
      tastExists <- MuHost.fileExists (joinPath muCacheDir "tast-manifest.json")
      let outputCacheReady = manifestExists && tastExists
      canReusePaths <- case mbPrev of
        Just prev | outputCacheReady && not config.forceBuild && not (Array.null prev.structPaths) -> do
          curStruct <- MuHost.statFilesPar prev.structPaths
          pure (statsMatch prev.structStats curStruct)
        _ -> pure false
      -- Evict stale entries sharing this output directory before rebuilding.
      Ref.modify_ (evictOutScope outScopeKey) cacheRef
      let
        pKey = warmProfileKey config
        resetWarm = config.forceBuild || not outputCacheReady
      warmEntry <- obtainWarmEntry warmRef outScopeKey pKey resetWarm
      reqWarmMu <-
        if config.memoryTast then do
          let
            initMu = if resetWarm then emptyWarmMuCache else warmEntry.muCache
            initProj = case mbPrev of
              Just prev | canReusePaths -> prev.cachedProject
              _ -> Nothing
          Just <$> Ref.new { muCache: Just initMu, project: initProj }
        else
          pure Nothing
      let
        buildCtx :: DaemonBuildContext
        buildCtx =
          { warmMu: reqWarmMu
          , preparedCache: warmEntry.preparedCache
          , backends: warmEntry.backends
          , ffiDigests: warmEntry.ffiDigests
          }
      captured <- runCapturedInDirImpl cwd req.env (\_ -> runBuild buildCtx config)
      when (captured.exitCode == 0 && config.memoryTast) do
        tick <- Ref.modify (_ + 1) tickRef
        newProj <- case reqWarmMu of
          Just r -> do
            ws <- Ref.read r
            let updatedMu = fromMaybe warmEntry.muCache ws.muCache
            Ref.modify_
              ( enforceLruCap maxCachedWorkspaces <<< Map.insert outScopeKey
                  (warmEntry { muCache = updatedMu, profileKey = pKey, lastUsed = tick })
              )
              warmRef
            pure ws.project
          Nothing -> pure Nothing
        mbSnapshot <- snapshotWorkspace cwd absOut config newProj tick captured
        case mbSnapshot of
          Just entry ->
            Ref.modify_ (enforceLruCap maxCachedWorkspaces <<< Map.insert bKey entry) cacheRef
          Nothing -> pure unit
      pure captured

obtainWarmEntry
  :: Ref (Map String WarmWorkspaceEntry)
  -> String
  -> String
  -> Boolean
  -> Effect WarmWorkspaceEntry
obtainWarmEntry warmRef outScopeKey pKey forceBuild = do
  warmMap <- Ref.read warmRef
  case Map.lookup outScopeKey warmMap of
    Just existing -> do
      when (forceBuild || existing.profileKey /= pKey) do
        Ref.write Nothing existing.preparedCache
        Ref.write Map.empty existing.backends
        Ref.write Map.empty existing.ffiDigests
      pure (existing { profileKey = pKey })
    Nothing -> do
      preparedCache <- Ref.new Nothing
      backends <- Ref.new Map.empty
      ffiDigests <- Ref.new Map.empty
      pure
        { muCache: emptyWarmMuCache
        , preparedCache
        , backends
        , ffiDigests
        , profileKey: pKey
        , lastUsed: 0
        }

snapshotWorkspace
  :: String
  -> String
  -> CompilerConfig
  -> Maybe SpagoProject
  -> Int
  -> CaptureResult
  -> Effect (Maybe CachedWorkspace)
snapshotWorkspace cwd absOut config mbProj tick captured = do
  let
    muCacheDir = joinPath absOut ".mu-cache"
    tastManifestPath = joinPath muCacheDir "tast-manifest.json"
    muManifestPath = joinPath muCacheDir "manifest.txt"
  mRes <- MuHost.readTextFile tastManifestPath
  if not mRes.ok then pure Nothing
  else case decodeTastManifest mRes.value of
    Left _ -> pure Nothing
    Right entries ->
      if Array.null entries then pure Nothing
      else do
        let
          manifestFiles =
            if config.spagoMode then
              [ resolveAgainst cwd "spago.yaml"
              , resolveAgainst cwd "spago.lock"
              ]
            else []
          pursPaths = map (\e -> resolveAgainst cwd e.path) entries
          localDirs = collectLocalWatchPaths cwd config.spagoMode config.spagoTest config.sources mbProj pursPaths
          companionGoCandidates = Array.mapMaybe pursToGoPath pursPaths
        compStats <-
          if Array.null companionGoCandidates then pure []
          else MuHost.statFilesPar companionGoCandidates
        let
          existingCompGo = Array.mapMaybe (\s -> if s.exists then Just s.path else Nothing) compStats
          ffiDirPaths = case config.ffiDirectory of
            Just d | d /= "" -> [ resolveAgainst cwd d ]
            _ -> []
        ffiGoPaths <-
          if Array.null ffiDirPaths then pure []
          else MuHost.expandGlobs (map (\d -> joinPath d "**/*.go") ffiDirPaths)
        let
          ffiSubDirs = Array.concatMap (\d -> Array.concatMap (ancestorDirs d) ffiGoPaths) ffiDirPaths
          goDepsFiles = case mbProj of
            Just proj -> map (\d -> joinPath (resolveAgainst cwd d) "go-dependencies.json") proj.packageDirs
            Nothing -> []
          cacheDir =
            if config.devMode then joinPath absOut ".gopurs-cache/profiles/dev"
            else joinPath absOut ".gopurs-cache"
          firstMod = Array.head entries
          lastMod = Array.last entries
          mainVerify = case config.mainModule of
            Just m -> [ joinPath absOut (m <> "/main/main.go") ]
            Nothing -> []
          binVerify = case config.buildBinary of
            Just bin ->
              [ resolveAgainst cwd bin
              , joinPath absOut ".gopurs-cache/go-build-stamp-v1.json"
              ]
            Nothing -> []
          tcorefnVerify =
            if not config.emitTcorefn then []
            else Array.catMaybes
              [ map (\e -> joinPath absOut (e.name <> "/corefn.json")) firstMod
              , map (\e -> joinPath absOut (e.name <> "/corefn.json")) lastMod
              ]
          goLayoutVerify =
            if config.goPackages then
              [ joinPath cacheDir "go-packages/plan-v1/result.json"
              , joinPath absOut "purescript/init_all/init.go"
              ]
            else
              Array.catMaybes
                [ map (\e -> joinPath absOut ("purescript/" <> moduleGoName e.name <> ".go")) firstMod
                , map (\e -> joinPath absOut ("purescript/" <> moduleGoName e.name <> ".go")) lastMod
                ]
          outVerify =
            [ absOut
            , joinPath absOut "go.mod"
            , joinPath absOut "go.sum"
            , muManifestPath
            , tastManifestPath
            , joinPath cacheDir "current.json"
            , joinPath cacheDir "outputs-digest-v1"
            , joinPath absOut "gopurs_runtime/runtime.go"
            , joinPath absOut "purescript"
            , joinPath absOut "main/main.go"
            ]
              <> mainVerify
              <> binVerify
              <> tcorefnVerify
              <> goLayoutVerify
          structPaths = dedupPreserve
            (manifestFiles <> localDirs <> ffiDirPaths <> ffiSubDirs <> existingCompGo <> ffiGoPaths <> goDepsFiles)
          watchedPaths = dedupPreserve (structPaths <> pursPaths <> outVerify)
        watchedStats <- MuHost.statFilesPar watchedPaths
        let structStats = Array.take (Array.length structPaths) watchedStats
        pure $ Just
          { outScopeKey: cwd <> "\x00" <> absOut
          , structPaths
          , structStats
          , watchedPaths
          , watchedStats
          , cachedProject: mbProj
          , cachedStdout: captured.stdout
          , cachedWarnings: extractNonProgressStderr captured.stderr
          , lastUsed: tick
          }

decodeTastManifest :: String -> Either String (Array TastManifestEntry)
decodeTastManifest raw = do
  json <- jsonParser raw
  case decodeJson json of
    Left err -> Left (show err)
    Right arr -> Right arr

enforceLruCap
  :: forall r. Int -> Map String { lastUsed :: Int | r } -> Map String { lastUsed :: Int | r }
enforceLruCap cap cache =
  if Map.size cache <= cap then cache
  else case findOldest (Map.toUnfoldable cache :: Array (Tuple String { lastUsed :: Int | r })) of
    Nothing -> cache
    Just oldestKey -> enforceLruCap cap (Map.delete oldestKey cache)
  where
  findOldest entries =
    map _.key $ foldl
      ( \acc (Tuple k v) -> case acc of
          Nothing -> Just { key: k, used: v.lastUsed }
          Just best -> if v.lastUsed < best.used then Just { key: k, used: v.lastUsed } else acc
      )
      Nothing
      entries

evictOutScope :: String -> Map String CachedWorkspace -> Map String CachedWorkspace
evictOutScope scopeKey cache =
  foldl
    (\acc (Tuple k v) -> if v.outScopeKey == scopeKey then acc else Map.insert k v acc)
    Map.empty
    (Map.toUnfoldable cache :: Array (Tuple String CachedWorkspace))

statsMatch :: Array StatItem -> Array StatItem -> Boolean
statsMatch a b =
  Array.length a == Array.length b && go 0 (Array.length a)
  where
  go i n
    | i >= n = true
    | otherwise = case Array.index a i, Array.index b i of
        Just x, Just y ->
          x.exists == y.exists && x.mtimeNs == y.mtimeNs && x.size == y.size && go (i + 1) n
        _, _ -> false

-- | Preserve non-progress lines (such as compiler warnings) on stderr while
-- | dropping per-build `[gopurs] ...` progress and timing lines.
extractNonProgressStderr :: String -> String
extractNonProgressStderr s =
  if s == "" then ""
  else
    let
      lines = String.split (Pattern "\n") s
      kept = Array.filter
        (\l -> l /= "" && SCU.take 9 l /= "[gopurs] ")
        lines
    in
      if Array.null kept then ""
      else String.joinWith "\n" kept <> "\n"

warmProfileKey :: CompilerConfig -> String
warmProfileKey cfg =
  String.joinWith "\x1f"
    [ if cfg.devMode then "dev" else "rel"
    , if cfg.goPackages then "pkg" else "mono"
    , fromMaybe "" cfg.mainModule
    , if cfg.explicitMain then "em1" else "em0"
    , (if cfg.noPrune then "np1" else "np0") <> (if cfg.noPostPboDemand then "npp1" else "npp0")
    , if cfg.emitPprof then "pp1" else "pp0"
    , if cfg.noGpu then "ng1" else "ng0"
    , show cfg.rewriteLimit
    ]

buildKey :: String -> String -> Array EnvEntry -> CompilerConfig -> String
buildKey cwd absOut envEntries cfg =
  let
    sortedEnv = Array.sort (map (\e -> e.key <> "=" <> e.value) envEntries)
  in
    String.joinWith "\x1f"
      [ cwd
      , absOut
      , if cfg.devMode then "dev" else "rel"
      , if cfg.goPackages then "pkg" else "mono"
      , if cfg.buildManifest then "bm1" else "bm0"
      , (if cfg.noPrune then "np1" else "np0") <> (if cfg.noPostPboDemand then "npp1" else "npp0")
      , if cfg.emitPprof then "pp1" else "pp0"
      , if cfg.noGpu then "ng1" else "ng0"
      , if cfg.spagoMode then "sp1" else "sp0"
      , if cfg.spagoTest then "st1" else "st0"
      , fromMaybe "" cfg.spagoPackage
      , String.joinWith "\x1e" cfg.sources
      , fromMaybe "" (map (resolveAgainst cwd) cfg.ffiDirectory)
      , fromMaybe "" cfg.mainModule
      , if cfg.explicitMain then "em1" else "em0"
      , fromMaybe "" (map (resolveAgainst cwd) cfg.buildBinary)
      , if cfg.emitTcorefn then "tc1" else "tc0"
      , if cfg.strictWarnings then "sw1" else "sw0"
      , String.joinWith "," (Array.sort cfg.censorCodes)
      , if cfg.jsonErrors then "je1" else "je0"
      , if cfg.quiet then "q1" else "q0"
      , show cfg.rewriteLimit
      , String.joinWith "\x1e" sortedEnv
      ]

resolveSocket :: Maybe String -> Effect String
resolveSocket = case _ of
  Just s | s /= "" -> pure s
  _ -> defaultSocketPath

expandSocketEq :: Array String -> Array String
expandSocketEq = Array.concatMap \arg ->
  case String.stripPrefix (Pattern "--socket=") arg of
    Just val -> [ "--socket", val ]
    Nothing -> [ arg ]

parseDaemonSubcommand :: Array String -> Either String { action :: String, socket :: Maybe String }
parseDaemonSubcommand args = case Array.uncons args of
  Nothing -> Left "missing daemon action (expected: start, stop, status)"
  Just { head: action, tail } -> do
    sock <- parseFlags 0 Nothing tail
    pure { action, socket: sock }
  where
  parseFlags i sock arr
    | i >= Array.length arr = Right sock
    | otherwise = case Array.index arr i of
        Nothing -> Right sock
        Just "--socket" -> case Array.index arr (i + 1) of
          Just v | v /= "" -> parseFlags (i + 2) (Just v) arr
          _ -> Left "Missing value for --socket"
        Just other -> Left ("Unknown daemon option: " <> other)

stripDaemonFlags :: Array String -> Array String
stripDaemonFlags args = go 0 []
  where
  n = Array.length args
  go i acc
    | i >= n = acc
    | otherwise = case Array.index args i of
        Nothing -> acc
        Just "--daemon" -> go (i + 1) acc
        Just "--no-daemon" -> go (i + 1) acc
        Just "--socket" -> go (i + 2) acc
        Just a | SCU.take 9 a == "--socket=" -> go (i + 1) acc
        Just a -> go (i + 1) (Array.snoc acc a)

joinPath :: String -> String -> String
joinPath a b
  | a == "" || a == "." = b
  | b == "" = a
  | SCU.takeRight 1 a == "/" = a <> b
  | otherwise = a <> "/" <> b

resolveAgainst :: String -> String -> String
resolveAgainst cwd p
  | SCU.take 1 p == "/" = p
  | p == "." || p == "" = cwd
  | SCU.take 2 p == "./" = joinPath cwd (SCU.drop 2 p)
  | otherwise = joinPath cwd p

parentDirOf :: String -> Maybe String
parentDirOf p = case String.lastIndexOf (Pattern "/") p of
  Nothing -> Nothing
  Just idx | idx <= 0 -> Nothing
  Just idx -> Just (SCU.take idx p)

isUnderRoot :: String -> String -> Boolean
isUnderRoot root path =
  let prefix = if SCU.takeRight 1 root == "/" then root else root <> "/"
  in SCU.take (SCU.length prefix) path == prefix

-- | Collect directory ancestors strictly beneath `root` (or the immediate
-- | parent if `path` sits directly in `root` or outside `root`).
ancestorDirs :: String -> String -> Array String
ancestorDirs root path =
  if isUnderRoot root path then go path []
  else case parentDirOf path of
    Nothing -> []
    Just par -> [ par ]
  where
  go cur acc = case parentDirOf cur of
    Nothing -> acc
    Just par ->
      if par == root then
        if Array.null acc then [ par ] else acc
      else if isUnderRoot root par then
        go par (Array.snoc acc par)
      else
        Array.snoc acc par

collectLocalWatchPaths
  :: String
  -> Boolean
  -> Boolean
  -> Array String
  -> Maybe SpagoProject
  -> Array String
  -> Array String
collectLocalWatchPaths cwd spagoMode spagoTest sources mbProj pursPaths =
  let
    globRoots = Array.mapMaybe (globStaticRoot cwd) sources
    pkgLocalDirs = case mbProj of
      Nothing -> []
      Just proj ->
        Array.mapMaybe
          (\d -> if isSpagoCachePath d then Nothing else Just (resolveAgainst cwd d))
          proj.packageDirs
    pkgWatch = Array.concatMap
      ( \d ->
          [ joinPath d "spago.yaml", joinPath d "src" ]
            <> (if spagoTest then [ joinPath d "test" ] else [])
            <> (if d == cwd then [] else ancestorDirs cwd d)
      )
      pkgLocalDirs
    defaultRoots =
      (if spagoMode then [ resolveAgainst cwd "src" ] else [])
        <> (if spagoTest then [ resolveAgainst cwd "test" ] else [])
    localRoots = dedupPreserve (globRoots <> pkgLocalDirs)
    pursDirs = Array.concatMap
      ( \p ->
          if isSpagoCachePath p then []
          else
            ancestorDirs cwd p
              <> Array.concatMap (\r -> if isUnderRoot r p then ancestorDirs r p else []) localRoots
      )
      pursPaths
  in
    dedupPreserve (pursDirs <> defaultRoots <> globRoots <> pkgWatch)

globStaticRoot :: String -> String -> Maybe String
globStaticRoot cwd pat =
  let
    idxStar = String.indexOf (Pattern "*") pat
    idxQ = String.indexOf (Pattern "?") pat
    idxBr = String.indexOf (Pattern "[") pat
    cut = foldl minMaybe Nothing [ idxStar, idxQ, idxBr ]
  in
    case cut of
      Nothing -> parentDirOf (resolveAgainst cwd pat)
      Just i ->
        let prefix = trimTrailingSlash (SCU.take i pat)
        in if prefix == "" then Just cwd else Just (resolveAgainst cwd prefix)
  where
  minMaybe Nothing x = x
  minMaybe x Nothing = x
  minMaybe (Just a) (Just b) = Just (min a b)

  trimTrailingSlash s =
    if SCU.length s > 1 && SCU.takeRight 1 s == "/" then trimTrailingSlash (SCU.dropRight 1 s)
    else s

isSpagoCachePath :: String -> Boolean
isSpagoCachePath p =
  String.contains (Pattern "/.spago/") p || SCU.take 7 p == ".spago/"

pursToGoPath :: String -> Maybe String
pursToGoPath p =
  if SCU.takeRight 5 p == ".purs" then Just (SCU.dropRight 5 p <> ".go")
  else Nothing

moduleGoName :: String -> String
moduleGoName = String.replaceAll (Pattern ".") (Replacement "_")

dedupPreserve :: Array String -> Array String
dedupPreserve xs =
  (foldl
    (\acc x ->
      if Set.member x acc.seen then acc
      else { seen: Set.insert x acc.seen, out: Array.snoc acc.out x }
    )
    { seen: Set.empty, out: [] }
    xs).out

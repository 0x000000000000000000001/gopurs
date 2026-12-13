module Gopurs.Frontend.SpagoSources
  ( SpagoOptions
  , SpagoProject
  , discoverSpagoSources
  , discoverSpagoProject
  ) where

import Prelude

import Data.Argonaut.Core (Json)
import Data.Argonaut.Decode (decodeJson, getField, getFieldOptional)
import Data.Argonaut.Decode.Error (JsonDecodeError(..), printJsonDecodeError)
import Data.Argonaut.Parser (jsonParser)
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Foreign.Object (Object)
import Foreign.Object as Object
import Gopurs.Frontend.MuHost as Host

type SpagoOptions =
  { includeTests :: Boolean
  , packageName :: Maybe String
  , workspaceDir :: String
  }

type WsPkg =
  { path :: String
  , coreDeps :: Array String
  , testDeps :: Array String
  }

type LockPkg =
  { pkgType :: String
  , version :: Maybe String
  , rev :: Maybe String
  , path :: Maybe String
  , subdir :: Maybe String
  , dependencies :: Array String
  }

type SpagoProject =
  { files :: Array String
  , packageDirs :: Array String
  , censorWarnings :: Array String
  }

data DepResolution
  = DepFound { root :: String, glob :: String }
  | DepMissingSpago String
  | DepMissingLocal String String
  | DepSkipped

-- | Pure PureScript source discovery from `spago.lock` + `spago.yaml` (zero `spago` CLI process).
-- | Expands all workspace + transitive dependency `.purs` globs directly via `Gopurs.Frontend.MuHost.expandGlobs`.
discoverSpagoSources :: SpagoOptions -> Effect (Either String (Array String))
discoverSpagoSources opts = map (map _.files) (discoverSpagoProject opts)

-- | Discover Spago sources, package root directories (for `go-dependencies.json`),
-- | and `package.build.censorProjectWarnings` directly from `spago.yaml` + `spago.lock`.
discoverSpagoProject :: SpagoOptions -> Effect (Either String SpagoProject)
discoverSpagoProject opts = do
  let
    wsDir = trimTrailingSlash opts.workspaceDir
    prefix p =
      if wsDir == "" || wsDir == "." then p
      else if isAbsPath p then p
      else wsDir <> "/" <> p
    yamlPath = prefix "spago.yaml"
    lockPath = prefix "spago.lock"

  yamlRes <- Host.readTextFile yamlPath
  let
    yamlExtraPaths = if yamlRes.ok then parseYamlExtraPaths yamlRes.value else Map.empty
    censorWarnings = if yamlRes.ok then parseYamlCensorWarnings yamlRes.value else []

  lockRes <- Host.readTextFile lockPath
  if not lockRes.ok then
    if not yamlRes.ok then
      pure (Left ("gopurs: neither spago.lock nor spago.yaml found in " <> (if wsDir == "" then "." else wsDir)))
    else do
      let
        yamlDeps = parseYamlDependencies opts.includeTests yamlRes.value
        unresolvedDeps = Array.filter (\d -> not (Map.member d yamlExtraPaths)) yamlDeps
      if not (Array.null unresolvedDeps) then
        pure (Left ("gopurs: spago.yaml declares dependencies (" <> formatDepPreview unresolvedDeps <> ") without a spago.lock file. Run 'spago fetch' to download dependencies, or configure local workspace.extraPackages.<pkg>.path overrides."))
      else do
        let extraEntries = Map.toUnfoldable yamlExtraPaths :: Array (Tuple String String)
        missingExtra <- Array.catMaybes <$> traverse
          (\(Tuple name p) -> do
            let full = prefix p
            ex <- Host.fileExists full
            pure (if ex then Nothing else Just { name, path: full })
          )
          extraEntries
        case Array.head missingExtra of
          Just m ->
            pure (Left ("gopurs: workspace.extraPackages." <> m.name <> ".path (" <> m.path <> ") does not exist."))
          Nothing -> do
            let
              extraDirs = map (\(Tuple _ p) -> prefix p) extraEntries
              baseGlobs =
                [ prefix "src/**/*.purs" ]
                  <> (if opts.includeTests then [ prefix "test/**/*.purs" ] else [])
                  <> map (\dir -> joinPath dir "src/**/*.purs") extraDirs
            files <- Host.expandGlobs baseGlobs
            pure (Right { files, packageDirs: [ prefix "." ] <> extraDirs, censorWarnings })
  else
    case decodeLockFile lockRes.value of
      Left err -> pure (Left ("gopurs: failed to parse " <> lockPath <> ": " <> err))
      Right lock -> do
        let
          selectedWs = case opts.packageName of
            Just name ->
              case Object.lookup name lock.workspacePackages of
                Just pkg -> [ Tuple name pkg ]
                Nothing -> []
            Nothing ->
              Object.toUnfoldable lock.workspacePackages :: Array (Tuple String WsPkg)
        if Array.null selectedWs then
          pure (Left ("gopurs: no matching workspace package found in " <> lockPath))
        else do
          let
            rootDeps =
              Array.concatMap
                (\(Tuple _ pkg) ->
                  pkg.coreDeps <> (if opts.includeTests then pkg.testDeps else [])
                )
                selectedWs
            reachable = collectTransitiveDeps lock.workspacePackages lock.packages rootDeps
            wsRoots =
              map (\(Tuple _ pkg) -> cleanRelPath wsDir pkg.path) selectedWs
            wsGlobs =
              Array.concatMap
                (\base ->
                  [ joinPath base "src/**/*.purs" ]
                    <> (if opts.includeTests then [ joinPath base "test/**/*.purs" ] else [])
                )
                wsRoots
          resolutions <- traverse (resolveDepEntry wsDir yamlExtraPaths lock.workspacePackages lock.packages) (Array.fromFoldable reachable)
          let
            missingSpago = Array.mapMaybe (\r -> case r of
              DepMissingSpago name -> Just name
              _ -> Nothing) resolutions
            missingLocal = Array.mapMaybe (\r -> case r of
              DepMissingLocal name p -> Just { name, path: p }
              _ -> Nothing) resolutions
            depEntries = Array.mapMaybe (\r -> case r of
              DepFound e -> Just e
              _ -> Nothing) resolutions
          if not (Array.null missingSpago) then
            let
              sortedMissing = Array.sort missingSpago
              count = Array.length sortedMissing
            in
              pure (Left ("gopurs: .spago/ is missing " <> show count <> " package(s) referenced in " <> lockPath <> " (" <> formatDepPreview sortedMissing <> "). Run 'spago fetch' to download dependencies."))
          else case Array.head missingLocal of
            Just m ->
              pure (Left ("gopurs: local package path for '" <> m.name <> "' (" <> m.path <> ") does not exist."))
            Nothing -> do
              let
                depGlobs = map _.glob depEntries
                depDirs = map _.root depEntries
                normDir d = if d == "" then "." else d
              files <- Host.expandGlobs (wsGlobs <> depGlobs)
              pure (Right { files, packageDirs: map normDir (wsRoots <> depDirs), censorWarnings })

resolveDepEntry
  :: String
  -> Map String String
  -> Object WsPkg
  -> Object LockPkg
  -> String
  -> Effect DepResolution
resolveDepEntry wsDir yamlExtraPaths wsPkgs lockPkgs depName =
  case Object.lookup depName wsPkgs of
    Just pkg ->
      let root = cleanRelPath wsDir pkg.path
      in pure (DepFound { root, glob: joinPath root "src/**/*.purs" })
    Nothing ->
      case Map.lookup depName yamlExtraPaths of
        Just localPath -> do
          let root = cleanRelPath wsDir localPath
          ex <- Host.fileExists root
          pure (if ex then DepFound { root, glob: joinPath root "src/**/*.purs" } else DepMissingLocal depName root)
        Nothing ->
          case Object.lookup depName lockPkgs of
            Nothing -> pure DepSkipped
            Just lp ->
              case lp.pkgType of
                "local" ->
                  case lp.path of
                    Just p -> do
                      let root = cleanRelPath wsDir p
                      ex <- Host.fileExists root
                      pure (if ex then DepFound { root, glob: joinPath root "src/**/*.purs" } else DepMissingLocal depName root)
                    Nothing -> pure DepSkipped
                "registry" ->
                  case lp.version of
                    Just ver -> do
                      let root = cleanRelPath wsDir (".spago/p/" <> depName <> "-" <> ver)
                      ex <- Host.fileExists root
                      pure (if ex then DepFound { root, glob: joinPath root "src/**/*.purs" } else DepMissingSpago depName)
                    Nothing -> pure DepSkipped
                "git" ->
                  case lp.rev of
                    Just rev -> do
                      let
                        sub = case lp.subdir of
                          Just s | s /= "" -> s <> "/src"
                          _ -> "src"
                        root1 = cleanRelPath wsDir (".spago/p/" <> depName <> "/" <> rev)
                        root2 = cleanRelPath wsDir (".spago/p/" <> depName <> "-" <> rev)
                        cand1 = joinPath root1 sub
                        cand2 = joinPath root2 sub
                      ex1 <- Host.fileExists cand1
                      if ex1 then pure (DepFound { root: root1, glob: cand1 <> "/**/*.purs" })
                      else do
                        ex2 <- Host.fileExists cand2
                        if ex2 then pure (DepFound { root: root2, glob: cand2 <> "/**/*.purs" })
                        else do
                          r1 <- Host.fileExists root1
                          if r1 then pure (DepFound { root: root1, glob: cand1 <> "/**/*.purs" })
                          else do
                            r2 <- Host.fileExists root2
                            if r2 then pure (DepFound { root: root2, glob: cand2 <> "/**/*.purs" })
                            else pure (DepMissingSpago depName)
                    Nothing -> pure DepSkipped
                _ -> pure DepSkipped

collectTransitiveDeps :: Object WsPkg -> Object LockPkg -> Array String -> Set String
collectTransitiveDeps wsPkgs lockPkgs seeds = go Set.empty seeds
  where
  go visited queue =
    case Array.uncons queue of
      Nothing -> visited
      Just { head: name, tail } ->
        if Set.member name visited then go visited tail
        else
          let
            nextVisited = Set.insert name visited
            deps = case Object.lookup name wsPkgs of
              Just ws -> ws.coreDeps
              Nothing -> case Object.lookup name lockPkgs of
                Just lp -> lp.dependencies
                Nothing -> []
            unseen = Array.filter (\d -> not (Set.member d nextVisited)) deps
          in
            go nextVisited (tail <> unseen)

decodeLockFile :: String -> Either String { workspacePackages :: Object WsPkg, packages :: Object LockPkg }
decodeLockFile text = do
  json <- jsonParser text
  case decodeRoot json of
    Left err -> Left (printJsonDecodeError err)
    Right ok -> Right ok
  where
  decodeRoot json = do
    rootObj <- decodeJson json :: _ (Object Json)
    wsObj <- getField rootObj "workspace" :: _ (Object Json)
    wsPkgsRaw <- getField wsObj "packages" :: _ (Object Json)
    wsPkgs <- traverse decodeWsPkg wsPkgsRaw
    pkgsRaw <- getField rootObj "packages" :: _ (Object Json)
    pkgs <- traverse decodeLockPkg pkgsRaw
    pure { workspacePackages: wsPkgs, packages: pkgs }

  decodeDepName :: Json -> Either JsonDecodeError String
  decodeDepName j = case decodeJson j :: _ String of
    Right s -> Right s
    Left _ -> case decodeJson j :: _ (Object Json) of
      Right o -> case Array.head (Object.keys o) of
        Just k -> Right k
        Nothing -> Left (TypeMismatch "String or single-key dependency object")
      Left err -> Left err

  decodeDepArray :: Maybe (Array Json) -> Either JsonDecodeError (Array String)
  decodeDepArray = case _ of
    Nothing -> Right []
    Just arr -> traverse decodeDepName arr

  decodeWsPkg json = do
    obj <- decodeJson json :: _ (Object Json)
    path <- fromMaybe "./" <$> (getFieldOptional obj "path" :: _ (Maybe String))
    coreObj <- getFieldOptional obj "core" :: _ (Maybe (Object Json))
    coreDeps <- case coreObj of
      Nothing -> pure []
      Just co -> do
        bp <- fromMaybe [] <$> (getFieldOptional co "build_plan" :: _ (Maybe (Array String)))
        if Array.null bp then
          decodeDepArray =<< (getFieldOptional co "dependencies" :: _ (Maybe (Array Json)))
        else pure bp
    testObj <- getFieldOptional obj "test" :: _ (Maybe (Object Json))
    testDeps <- case testObj of
      Nothing -> pure []
      Just to -> do
        bp <- fromMaybe [] <$> (getFieldOptional to "build_plan" :: _ (Maybe (Array String)))
        if Array.null bp then
          decodeDepArray =<< (getFieldOptional to "dependencies" :: _ (Maybe (Array Json)))
        else pure bp
    pure { path, coreDeps, testDeps }

  decodeLockPkg json = do
    obj <- decodeJson json :: _ (Object Json)
    pkgType <- getField obj "type" :: _ String
    version <- getFieldOptional obj "version" :: _ (Maybe String)
    rev <- getFieldOptional obj "rev" :: _ (Maybe String)
    path <- getFieldOptional obj "path" :: _ (Maybe String)
    subdir <- getFieldOptional obj "subdir" :: _ (Maybe String)
    dependencies <- decodeDepArray =<< (getFieldOptional obj "dependencies" :: _ (Maybe (Array Json)))
    pure { pkgType, version, rev, path, subdir, dependencies }

-- | Minimal line-oriented extractor for `package.dependencies` (and `package.test.dependencies`) in `spago.yaml`.
parseYamlDependencies :: Boolean -> String -> Array String
parseYamlDependencies includeTests content =
  let
    lines = String.split (Pattern "\n") content
    cleanDep raw =
      let
        t = String.trim raw
        beforeColon = case String.indexOf (Pattern ":") t of
          Just idx -> SCU.take idx t
          Nothing -> t
      in
        String.trim (unquoteYaml (String.trim beforeColon))
    parseInlineList raw =
      let
        t = String.trim raw
      in
        if SCU.take 1 t == "[" && SCU.takeRight 1 t == "]" then
          let inner = String.trim (SCU.drop 1 (SCU.dropRight 1 t))
          in
            if inner == "" then []
            else Array.filter (_ /= "") (map cleanDep (String.split (Pattern ",") inner))
        else []
    step st rawLine =
      let
        line = stripCarriage rawLine
        trimmed = String.trim line
        indent = leadingSpaces line
      in
        if trimmed == "" || SCU.take 1 trimmed == "#" then st
        else if indent == 0 then
          st { inPkg = trimmed == "package:", inTest = false, testIndent = 0, inDeps = false, depsIndent = 0 }
        else if not st.inPkg then st
        else if st.inDeps && indent > st.depsIndent then
          if SCU.take 2 trimmed == "- " then
            let dep = cleanDep (SCU.drop 2 trimmed)
            in if dep /= "" then st { out = Array.snoc st.out dep } else st
          else st
        else
          let
            st1 = st { inDeps = false }
            st2 = if st1.inTest && indent <= st1.testIndent then st1 { inTest = false } else st1
          in
            if not st2.inTest && trimmed == "test:" then
              st2 { inTest = true, testIndent = indent }
            else if trimmed == "dependencies:" && (not st2.inTest || includeTests) then
              st2 { inDeps = true, depsIndent = indent }
            else case String.stripPrefix (Pattern "dependencies:") trimmed of
              Just rest | not st2.inTest || includeTests ->
                let items = parseInlineList rest
                in st2 { out = st2.out <> items }
              _ -> st2
  in
    (foldl step { inPkg: false, inTest: false, testIndent: 0, inDeps: false, depsIndent: 0, out: [] } lines).out

formatDepPreview :: Array String -> String
formatDepPreview deps =
  let
    shown = Array.take 5 deps
    suffix = if Array.length deps > 5 then ", ..." else ""
  in
    String.joinWith ", " shown <> suffix

-- | Minimal line-oriented extractor for `package.build.censorProjectWarnings` in `spago.yaml`.
parseYamlCensorWarnings :: String -> Array String
parseYamlCensorWarnings content =
  let
    lines = String.split (Pattern "\n") content
    step st rawLine =
      let
        line = stripCarriage rawLine
        trimmed = String.trim line
        indent = leadingSpaces line
      in
        if trimmed == "" || SCU.take 1 trimmed == "#" then st
        else if indent == 0 then
          st { inPkg = trimmed == "package:", inBuild = false, inCensor = false }
        else if not st.inPkg then st
        else if indent == 2 then
          st { inBuild = trimmed == "build:", inCensor = false }
        else if not st.inBuild then st
        else if indent == 4 then
          if trimmed == "censorProjectWarnings:" then
            st { inCensor = true }
          else
            st { inCensor = false }
        else if st.inCensor && indent >= 6 && SCU.take 2 trimmed == "- " then
          let code = unquoteYaml (String.trim (SCU.drop 2 trimmed))
          in if code /= "" then st { out = Array.snoc st.out code } else st
        else st
  in
    (foldl step { inPkg: false, inBuild: false, inCensor: false, out: [] } lines).out

-- | Minimal line-oriented extractor for `workspace.extraPackages.<name>.path` in `spago.yaml`.
parseYamlExtraPaths :: String -> Map String String
parseYamlExtraPaths content =
  let
    lines = String.split (Pattern "\n") content
    step st rawLine =
      let
        line = stripCarriage rawLine
        trimmed = String.trim line
        indent = leadingSpaces line
      in
        if trimmed == "" || SCU.take 1 trimmed == "#" then st
        else if indent == 0 then
          st { inWorkspace = trimmed == "workspace:", inExtra = false, curPkg = Nothing }
        else if not st.inWorkspace then st
        else if indent == 2 then
          st { inExtra = trimmed == "extraPackages:", curPkg = Nothing }
        else if not st.inExtra then st
        else if indent == 4 && SCU.takeRight 1 trimmed == ":" then
          let pkg = SCU.dropRight 1 trimmed
          in st { curPkg = Just pkg }
        else if indent >= 6 then
          case st.curPkg of
            Just pkg | SCU.take 5 trimmed == "path:" ->
              let val = unquoteYaml (String.trim (SCU.drop 5 trimmed))
              in st { out = Map.insert pkg val st.out }
            _ -> st
        else st
  in
    (foldl step { inWorkspace: false, inExtra: false, curPkg: Nothing, out: Map.empty } lines).out

leadingSpaces :: String -> Int
leadingSpaces s = go 0
  where
  n = SCU.length s
  go i =
    if i >= n then i
    else if SCU.slice i (i + 1) s == " " then go (i + 1)
    else i

stripCarriage :: String -> String
stripCarriage s =
  if SCU.takeRight 1 s == "\r" then SCU.dropRight 1 s else s

unquoteYaml :: String -> String
unquoteYaml s =
  let
    n = SCU.length s
    first = SCU.take 1 s
    lastCh = SCU.takeRight 1 s
  in
    if n >= 2 && ((first == "\"" && lastCh == "\"") || (first == "'" && lastCh == "'")) then
      SCU.slice 1 (n - 1) s
    else s

isAbsPath :: String -> Boolean
isAbsPath p = SCU.take 1 p == "/"

trimTrailingSlash :: String -> String
trimTrailingSlash s =
  if SCU.length s > 1 && SCU.takeRight 1 s == "/" then trimTrailingSlash (SCU.dropRight 1 s)
  else s

cleanRelPath :: String -> String -> String
cleanRelPath wsDir raw =
  let
    p0 = trimTrailingSlash raw
    p = if p0 == "./" || p0 == "." then "" else if SCU.take 2 p0 == "./" then SCU.drop 2 p0 else p0
  in
    if isAbsPath p then p
    else if wsDir == "" || wsDir == "." then p
    else if p == "" then wsDir
    else wsDir <> "/" <> p

joinPath :: String -> String -> String
joinPath a b =
  if a == "" || a == "." then b
  else trimTrailingSlash a <> "/" <> b

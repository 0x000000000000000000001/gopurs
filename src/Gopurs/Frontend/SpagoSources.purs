module Gopurs.Frontend.SpagoSources
  ( SpagoOptions
  , discoverSpagoSources
  ) where

import Prelude

import Data.Argonaut.Core (Json)
import Data.Argonaut.Decode (decodeJson, getField, getFieldOptional)
import Data.Argonaut.Decode.Error (printJsonDecodeError)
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
import Mu.FFI.Host as Host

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

-- | Pure PureScript source discovery from `spago.lock` + `spago.yaml` (zero `spago` CLI process).
-- | Expands all workspace + transitive dependency `.purs` globs directly via `Mu.FFI.Host.expandGlobs`.
discoverSpagoSources :: SpagoOptions -> Effect (Either String (Array String))
discoverSpagoSources opts = do
  let
    wsDir = trimTrailingSlash opts.workspaceDir
    prefix p =
      if wsDir == "" || wsDir == "." then p
      else if isAbsPath p then p
      else wsDir <> "/" <> p
    yamlPath = prefix "spago.yaml"
    lockPath = prefix "spago.lock"

  yamlRes <- Host.readTextFile yamlPath
  let yamlExtraPaths = if yamlRes.ok then parseYamlExtraPaths yamlRes.value else Map.empty

  lockRes <- Host.readTextFile lockPath
  if not lockRes.ok then
    if not yamlRes.ok then
      pure (Left ("gopurs: neither spago.lock nor spago.yaml found in " <> (if wsDir == "" then "." else wsDir)))
    else do
      let
        baseGlobs =
          [ prefix "src/**/*.purs" ]
            <> (if opts.includeTests then [ prefix "test/**/*.purs" ] else [])
            <> map (\dir -> joinPath (prefix dir) "src/**/*.purs") (Array.fromFoldable (Map.values yamlExtraPaths))
      files <- Host.expandGlobs baseGlobs
      pure (Right files)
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
            wsGlobs =
              Array.concatMap
                (\(Tuple _ pkg) ->
                  let base = cleanRelPath wsDir pkg.path
                  in
                    [ joinPath base "src/**/*.purs" ]
                      <> (if opts.includeTests then [ joinPath base "test/**/*.purs" ] else [])
                )
                selectedWs
          depGlobs <- Array.catMaybes <$> traverse (resolveDepGlob wsDir yamlExtraPaths lock.workspacePackages lock.packages) (Array.fromFoldable reachable)
          files <- Host.expandGlobs (wsGlobs <> depGlobs)
          pure (Right files)

resolveDepGlob
  :: String
  -> Map String String
  -> Object WsPkg
  -> Object LockPkg
  -> String
  -> Effect (Maybe String)
resolveDepGlob wsDir yamlExtraPaths wsPkgs lockPkgs depName =
  case Object.lookup depName wsPkgs of
    Just pkg ->
      pure (Just (joinPath (cleanRelPath wsDir pkg.path) "src/**/*.purs"))
    Nothing ->
      case Map.lookup depName yamlExtraPaths of
        Just localPath ->
          pure (Just (joinPath (cleanRelPath wsDir localPath) "src/**/*.purs"))
        Nothing ->
          case Object.lookup depName lockPkgs of
            Nothing -> pure Nothing
            Just lp ->
              case lp.pkgType of
                "local" ->
                  case lp.path of
                    Just p -> pure (Just (joinPath (cleanRelPath wsDir p) "src/**/*.purs"))
                    Nothing -> pure Nothing
                "registry" ->
                  case lp.version of
                    Just ver ->
                      let dir = joinPath (cleanRelPath wsDir (".spago/p/" <> depName <> "-" <> ver)) "src/**/*.purs"
                      in pure (Just dir)
                    Nothing -> pure Nothing
                "git" ->
                  case lp.rev of
                    Just rev -> do
                      let
                        sub = case lp.subdir of
                          Just s | s /= "" -> s <> "/src"
                          _ -> "src"
                        cand1 = joinPath (cleanRelPath wsDir (".spago/p/" <> depName <> "/" <> rev)) sub
                        cand2 = joinPath (cleanRelPath wsDir (".spago/p/" <> depName <> "-" <> rev)) sub
                      ex1 <- Host.fileExists cand1
                      if ex1 then pure (Just (cand1 <> "/**/*.purs"))
                      else do
                        ex2 <- Host.fileExists cand2
                        if ex2 then pure (Just (cand2 <> "/**/*.purs"))
                        else pure (Just (cand1 <> "/**/*.purs"))
                    Nothing -> pure Nothing
                _ -> pure Nothing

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

  decodeWsPkg json = do
    obj <- decodeJson json :: _ (Object Json)
    path <- fromMaybe "./" <$> (getFieldOptional obj "path" :: _ (Maybe String))
    coreObj <- getFieldOptional obj "core" :: _ (Maybe (Object Json))
    coreDeps <- case coreObj of
      Nothing -> pure []
      Just co -> do
        bp <- fromMaybe [] <$> (getFieldOptional co "build_plan" :: _ (Maybe (Array String)))
        ds <- fromMaybe [] <$> (getFieldOptional co "dependencies" :: _ (Maybe (Array String)))
        pure (if Array.null bp then ds else bp)
    testObj <- getFieldOptional obj "test" :: _ (Maybe (Object Json))
    testDeps <- case testObj of
      Nothing -> pure []
      Just to -> do
        bp <- fromMaybe [] <$> (getFieldOptional to "build_plan" :: _ (Maybe (Array String)))
        ds <- fromMaybe [] <$> (getFieldOptional to "dependencies" :: _ (Maybe (Array String)))
        pure (if Array.null bp then ds else bp)
    pure { path, coreDeps, testDeps }

  decodeLockPkg json = do
    obj <- decodeJson json :: _ (Object Json)
    pkgType <- getField obj "type" :: _ String
    version <- getFieldOptional obj "version" :: _ (Maybe String)
    rev <- getFieldOptional obj "rev" :: _ (Maybe String)
    path <- getFieldOptional obj "path" :: _ (Maybe String)
    subdir <- getFieldOptional obj "subdir" :: _ (Maybe String)
    dependencies <- fromMaybe [] <$> (getFieldOptional obj "dependencies" :: _ (Maybe (Array String)))
    pure { pkgType, version, rev, path, subdir, dependencies }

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

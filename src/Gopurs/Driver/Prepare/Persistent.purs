module Gopurs.Driver.Prepare.Persistent (Projected, CapturedProof, PreloadedProjection, preloadProjection, preloadProjectionEarly, preloadProjectionWithEarly, preparePersistent, preparePersistentForProfile, preparePersistentWithProjection, preparePersistentWithProjectionForProfile, preparePersistentWithResidentForProfile, preparePersistentWithMemoryForProfile, sessionSnapshotStamp, publishPersistent, publishPersistentWithOptions) where

import Prelude
import Data.Argonaut.Core (stringify)
import Data.Argonaut.Decode (class DecodeJson, decodeJson)
import Data.Argonaut.Encode (encodeJson)
import Data.Argonaut.Parser (jsonParser)
import Data.Array as Array
import Data.Either (Either(..), hush)
import Data.Foldable (any, foldl)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.List as List
import Data.Lazy (defer)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust, isNothing)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (sequence, traverse)
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, attempt)
import Effect.Class (liftEffect)
import Effect.Console as Console
import Effect.Ref as Ref
import Gopurs.BuildCache as BuildCache
import Gopurs.Cache.Wire as Wire
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.ClassMetadata (addClassDataDeclarations)
import Gopurs.Driver.Cache (Session)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Prepare (DeclDceConfig, PreparedCache, prepareModulesWithOptionsForProfile, prepareLoadedModulesWithOptionsForProfile, prepareLoadedModulesWithUsageForProfile, selectMainModules)
import Gopurs.Driver.Manifest (moduleInterface)
import Gopurs.Driver.Prepare.Proof as Proof
import Gopurs.Driver.Prepare.Projection (Projection, ProjectionDelta)
import Gopurs.Driver.Prepare.Projection as Projection
import Gopurs.Driver.Prepare.ProjectionCapsule as ProjectionCapsule
import Gopurs.Driver.TreeShake as TreeShake
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Frontend.MuHost as Host
import Gopurs.GlobalTypes (buildGlobalTypes)
import Gopurs.Preparation (mapPreparationJobs, runPreparationJobs)
import Gopurs.Host.Metrics as Metrics
import Gopurs.Monomorphization (buildGlobalAstMap, hasUninstantiatedTypeVars, isEligibleInModule, rawSpecHashesForInstantiations, trackMissedLookup)
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import PureScript.Backend.Optimizer.CoreFn.Json.Text (parseModule)
import PureScript.Backend.Optimizer.CoreFn (Ann, Bind(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), Guard(..), Import(..), Module(..), Prop(..), Qualified(..), ReExport(..))
import PureScript.Backend.Optimizer.CoreFn.Sort (sortModules)
import PureScript.Backend.Optimizer.CoreFn.Usage (invalidateSourceUsageModule)
import PureScript.Backend.Optimizer.Monomorphize (Instantiation, InstantiationMap, collectInstantiations, monomorphizeWithReads, normalizeInstantiation, SpecializationLookup, transitiveCollectEligibleWithReads)
import PureScript.Backend.Optimizer.Semantics (InlineDirectiveMap)

directory :: String -> String
directory root = root <> "/preparation-literals-v1"

proofPath :: String -> String
proofPath root = directory root <> "/proof.json"

payloadPath :: String -> String -> String
payloadPath root digest = directory root <> "/" <> digest <> ".json"

owner :: String -> String
owner name = String.joinWith "." (fromMaybe [] (Array.init (String.split (Pattern ".") name)))

readJSON :: forall a. DecodeJson a => String -> Aff (Maybe a)
readJSON path = do
  text <- hush <$> attempt (FS.readTextFile UTF8 path)
  pure (text >>= hush <<< jsonParser >>= hush <<< decodeJson)

-- Bind the preparation base to the exact committed TAST generation, rather
-- than an independently updated sidecar manifest. FFI has its separate proof.
snapshotStamp :: String -> Aff (Maybe String)
snapshotStamp path = do
  direct <- liftEffect (BuildCache.readSnapshotStamp path)
  if direct /= "" then pure (Just direct)
  else do
    parsed <- readJSON path :: Aff (Maybe { snapshot :: { compiler :: String, inputs :: Array { name :: String, kind :: String, digest :: String } } })
    pure do
      document <- parsed
      case Array.filter (\input -> input.name == "tast" && input.kind == "tast") document.snapshot.inputs of
        [ tast ] -> Just (Wire.hash (document.snapshot.compiler <> "/" <> tast.digest))
        _ -> Nothing

sessionSnapshotStamp :: Session -> Aff (Maybe String)
sessionSnapshotStamp session = snapshotStamp (session.stage <> "/session.json")

writeAtomicIfMissing :: String -> String -> String -> Aff Unit
writeAtomicIfMissing stage path text = do
  existing <- hush <$> attempt (FS.readTextFile UTF8 path)
  case existing of
    Just current | Wire.hash current == Wire.hash text -> pure unit
    _ -> writeAtomic stage path text

type CapturedProof = { hash :: String, value :: Proof.State }

readCapturedProof :: String -> Aff (Maybe CapturedProof)
readCapturedProof root = do
  envelope <- readJSON (proofPath root) :: Aff (Maybe { hash :: String, payload :: String })
  pure do
    saved <- envelope
    if Wire.hash saved.payload /= saved.hash then Nothing
    else do
      value <- hush (jsonParser saved.payload) >>= hush <<< decodeJson
      Just { hash: saved.hash, value }

readProof :: String -> Aff (Maybe Proof.State)
readProof root = map _.value <$> readCapturedProof root

writeAtomic :: String -> String -> String -> Aff Unit
writeAtomic stage path text = do
  let temporary = stage <> "/preparation-" <> Wire.hash path <> ".next"
  FS.writeTextFile UTF8 temporary text
  FS.rename temporary path

readObject :: String -> String -> Aff (Maybe String)
readObject root digest = do
  text <- hush <$> attempt (FS.readTextFile UTF8 (payloadPath root digest))
  pure (text >>= \value -> if Wire.hash value == digest then Just value else Nothing)

-- Only the freeze's complete, distinct inventory can skip global TAST loading.
-- Old sessions and malformed inventories retain the complete preparation path.
readFrozenHashes :: Session -> Aff (Maybe (Map String String))
readFrozenHashes session = do
  frozen <- readJSON (session.stage <> "/source-hashes.json") :: Aff (Maybe (Array Proof.NamedHash))
  pure do
    entries <- frozen
    let hashes = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) entries)
    if Array.length entries == session.count && Map.size hashes == session.count
      && Array.all (\entry -> entry.name /= "" && entry.hash /= "") entries
      then Just hashes else Nothing

readSource :: Maybe MemoryTast -> Session -> Map String String -> String -> Aff (Maybe (Module Ann))
readSource (Just mem) _ _ name = mem.loadOne name
readSource Nothing session hashes name = case Map.lookup name hashes of
  Nothing -> pure Nothing
  Just digest -> do
    direct <- liftEffect (BuildCache.readFrozenInput session.stage name)
    text <- if direct /= "" then pure (Just direct)
      else do
        Cache.materializeInputs session [ name ]
        hush <$> attempt (FS.readTextFile UTF8 (session.input <> "/" <> name <> "/corefn.json"))
    pure do
      encoded <- text
      if Wire.hash encoded /= digest then Nothing
      else do
        source@(Module value) <- hush (parseModule encoded)
        if unwrap value.name == name then Just source else Nothing

-- A preload is private data, never a reusable proof on its own. Keep the exact
-- envelope identity so another publication cannot silently re-anchor it.
type PreloadedProjection =
  { root :: String, cacheRoot :: String, context :: String, count :: Int, proofHash :: String
  , captured :: CapturedProof, directivesKey :: String
  , projected :: Projected
  }

proofSchema :: Int
proofSchema = 8

maxProjectionDeltas :: Int
maxProjectionDeltas = 8

upsertDelta :: String -> String -> Array Proof.NamedHash -> Array Proof.NamedHash
upsertDelta name hash existing =
  let kept = Array.filter (\entry -> entry.name /= name) existing
  in Array.snoc kept { name, hash }

preloadProjection :: Int -> InlineDirectiveMap -> String -> Aff (Maybe PreloadedProjection)
preloadProjection jobs directives encodedSeed = case hush (jsonParser encodedSeed) >>= hush <<< decodeJson of
  Nothing -> pure Nothing
  Just (seed :: { root :: String, cacheRoot :: String, context :: String }) -> do
    captured <- readCapturedProof seed.cacheRoot
    directivesKey <- liftEffect (Wire.hashV2 directives)
    case captured of
      Just saved | saved.value.schema == proofSchema && saved.value.context == seed.context
        && saved.value.directives == directivesKey -> do
          let count = Array.length saved.value.sources
          result <- readProjection { cacheRoot: seed.cacheRoot, count } jobs saved.value.projection saved.value.projectionDeltas saved.value.capsule
          pure (map (\projected -> { root: seed.root, cacheRoot: seed.cacheRoot, context: seed.context, count, proofHash: saved.hash, captured: saved, directivesKey, projected }) result)
      _ -> pure Nothing

preloadProjectionEarly :: Int -> InlineDirectiveMap -> String -> Aff (Maybe PreloadedProjection)
preloadProjectionEarly jobs directives cacheRoot = do
  captured <- readCapturedProof cacheRoot
  case captured of
    Just saved | saved.value.schema == proofSchema -> do
      directivesKey <- liftEffect (Wire.hashV2 directives)
      if saved.value.directives /= directivesKey then pure Nothing
      else do
        let count = Array.length saved.value.sources
        result <- readProjection { cacheRoot, count } jobs saved.value.projection saved.value.projectionDeltas saved.value.capsule
        pure (map (\projected -> { root: "", cacheRoot, context: saved.value.context, count, proofHash: saved.hash, captured: saved, directivesKey, projected }) result)
    _ -> pure Nothing

preloadProjectionWithEarly :: Aff (Maybe PreloadedProjection) -> Int -> InlineDirectiveMap -> String -> Aff (Maybe PreloadedProjection)
preloadProjectionWithEarly awaitEarly jobs directives encodedSeed = case hush (jsonParser encodedSeed) >>= hush <<< decodeJson of
  Nothing -> pure Nothing
  Just (seed :: { root :: String, cacheRoot :: String, context :: String }) -> do
    early <- awaitEarly
    case early of
      Just preloaded | preloaded.context == seed.context ->
        pure (Just (preloaded { root = seed.root, cacheRoot = seed.cacheRoot }))
      _ -> preloadProjection jobs directives encodedSeed

preparePersistent :: Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistent = preparePersistentWithProjection Nothing

preparePersistentForProfile :: Boolean -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistentForProfile devMode = preparePersistentWithProjectionForProfile devMode Nothing

preparePersistentWithProjection :: Maybe PreloadedProjection -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistentWithProjection = preparePersistentWithProjectionForProfile false

preparePersistentWithProjectionForProfile :: Boolean -> Maybe PreloadedProjection -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistentWithProjectionForProfile devMode preloaded session jobs mainModule directives =
  preparePersistentWithResidentForProfile devMode Nothing Nothing preloaded session jobs mainModule directives

preparePersistentWithResidentForProfile :: Boolean -> Maybe DeclDceConfig -> Maybe PreparedCache -> Maybe PreloadedProjection -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistentWithResidentForProfile = preparePersistentWithMemoryForProfile Nothing

preparePersistentWithMemoryForProfile :: Maybe MemoryTast -> Boolean -> Maybe DeclDceConfig -> Maybe PreparedCache -> Maybe PreloadedProjection -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
preparePersistentWithMemoryForProfile mbMem devMode declDce resident preloaded session jobs mainModule directives = do
  candidate <- Metrics.measure "compact preparation probe" \_ -> case preloaded of
    Nothing -> probe mbMem devMode session jobs mainModule directives
    Just _ -> probeWithProjection mbMem devMode preloaded session jobs mainModule directives
  case candidate of
    Just prepared -> do
      liftEffect $ Console.error ("[gopurs] compact preparation: " <> show (Set.size prepared.reusable) <> " modules proven reusable; TAST loaded on demand")
      pure prepared
    Nothing -> do
      frozen <- readFrozenHashes session
      residentResult <- case resident, frozen of
        Just prev, Just sourceHashes
          | prev.devMode == devMode && isNothing prev.materialize
            && Map.keys prev.sourceHashes == Map.keys sourceHashes
            && Map.size prev.sourceHashes == session.count -> do
              let changed = Array.filter (\(Tuple name hash) -> Map.lookup name prev.sourceHashes /= Just hash) (Map.toUnfoldable sourceHashes :: Array _)
              if Array.null changed then
                pure (Just (prev
                  { prepared = prev.prepared
                      { directives = directives
                      , frozenFfi = Nothing
                      , mainModules = selectMainModules mainModule (Array.fromFoldable prev.sourceModules)
                      }
                  , reusable = Map.keys sourceHashes
                  , compactSourceDelta = Nothing
                  }))
              else if Array.length changed <= 16 then do
                loaded <- traverse (\(Tuple name _) -> map (Tuple name) <$> readSource mbMem session sourceHashes name) changed
                case traverse identity loaded of
                  Just pairs -> do
                    let updatedMap = Map.fromFoldable pairs
                    let spliced = map (\mod@(Module m) -> fromMaybe mod (Map.lookup (unwrap m.name) updatedMap)) prev.sourceModules
                    let sorted = sortModules spliced
                    liftEffect $ Console.error ("[gopurs] resident TAST splice: " <> show (Array.length pairs) <> " changed, " <> show (session.count - Array.length pairs) <> " kept in memory")
                    let usageCleared = case mbMem of
                          Just mem -> mem.sourceUsageCleared
                          Nothing -> false
                    Just <$> prepareLoadedModulesWithUsageForProfile usageCleared devMode declDce (Just sourceHashes) session.input jobs mainModule directives sorted
                  Nothing -> pure Nothing
              else pure Nothing
        _, _ -> pure Nothing
      case residentResult of
        Just prepared -> pure prepared
        Nothing -> case mbMem of
          Just mem -> do
            sortedModules <- Metrics.measure "load TAST + sort" \_ -> do
              fullMap <- mem.loadAll
              pure (sortModules (List.fromFoldable (Map.values fullMap)))
            prepareLoadedModulesWithUsageForProfile mem.sourceUsageCleared devMode declDce (Just mem.hashes) session.input jobs mainModule directives sortedModules
          Nothing -> do
            hasDirect <- liftEffect (BuildCache.hasDirectFrozenInputs session.stage)
            loadedDirect <- case frozen of
              Just sourceHashes | hasDirect -> Metrics.measure "load TAST + sort" \_ -> do
                let names = Array.fromFoldable (Map.keys sourceHashes)
                parsed <- mapPreparationJobs jobs (\name -> liftEffect do
                  raw <- BuildCache.readFrozenInput session.stage name
                  if raw == "" then pure Nothing
                  else pure do
                    source@(Module value) <- hush (parseModule raw)
                    if unwrap value.name == name then Just source else Nothing) names
                pure (map (sortModules <<< List.fromFoldable) (traverse identity parsed))
              _ -> pure Nothing
            case loadedDirect of
              Just sortedModules | Array.length (Array.fromFoldable sortedModules) == session.count ->
                prepareLoadedModulesWithOptionsForProfile devMode declDce frozen session.input jobs mainModule directives sortedModules
              _ -> do
                Cache.materializeAllInputs session
                prepareModulesWithOptionsForProfile devMode declDce frozen session.input session.count jobs mainModule directives

probe :: Maybe MemoryTast -> Boolean -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff (Maybe PreparedCache)
probe mbMem devMode = probeWithProjection mbMem devMode Nothing

probeWithProjection :: Maybe MemoryTast -> Boolean -> Maybe PreloadedProjection -> Session -> Int -> Maybe String -> InlineDirectiveMap -> Aff (Maybe PreparedCache)
probeWithProjection mbMem devMode preloaded session jobs mainModule directives = do
  saved <- case preloaded of
    Just pending | pending.root == session.root && pending.cacheRoot == session.cacheRoot
      && pending.context == session.context && pending.count == session.count -> do
        envHash <- liftEffect (BuildCache.readProofEnvelopeHash (proofPath session.cacheRoot))
        if envHash /= "" && envHash == pending.proofHash then pure (Just pending.captured)
        else readCapturedProof session.cacheRoot
    _ -> readCapturedProof session.cacheRoot
  frozen <- readFrozenHashes session
  committed <- snapshotStamp (session.stage <> "/prior/manifest.json")
  currentStamp <- snapshotStamp (session.stage <> "/session.json")
  directivesKey <- liftEffect (Wire.hashV2 directives)
  case saved, frozen, committed, currentStamp of
    Just captured@{ value: old }, Just sourceHashes, Just stamp, Just current
      | old.schema == proofSchema && old.context == session.context && old.directives == directivesKey && old.snapshot == stamp -> do
          let
            previousHashes = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.sources)
            changed = Array.filter (\(Tuple name hash) -> Map.lookup name previousHashes /= Just hash) (Map.toUnfoldable sourceHashes :: Array _)
            sameInventory = Map.keys previousHashes == Map.keys sourceHashes && Array.length old.sources == session.count
            bodyReads = Set.fromFoldable old.bodyReads
            watched = Set.union bodyReads (Set.fromFoldable (map _.name old.index))
            loadProjected = case preloaded of
              Just pending | pending.proofHash == captured.hash && pending.root == session.root && pending.cacheRoot == session.cacheRoot
                && pending.context == session.context && pending.count == session.count ->
                  pure (Just pending.projected)
              _ -> readProjection session jobs old.projection old.projectionDeltas old.capsule
          case changed of
            [ Tuple changedName _ ] | sameInventory -> do
              changedSource <- readSource mbMem session sourceHashes changedName
              case changedSource of
                Just source -> do
                  currentProof <- liftEffect (Proof.moduleProofWithReads watched source)
                  let previousProofRaw = Array.find (\entry -> entry.name == changedName) old.modules
                  previousProof <- case previousProofRaw of
                    Just prev | prev.shape == "" -> case Map.lookup changedName previousHashes of
                      Just oldHash -> case mbMem of
                        Just mem -> do
                          mbOld <- mem.loadPrevious changedName oldHash
                          case mbOld of
                            Just oldSource -> liftEffect (Just <$> Proof.moduleProofFull watched prev.rawSpecs prev.missedSpecs prev.liveExternalRefs oldSource)
                            Nothing -> pure Nothing
                        Nothing -> liftEffect do
                          raw <- BuildCache.readSharedInput session.root oldHash
                          if raw == "" || Wire.hash raw /= oldHash then pure Nothing
                          else case hush (parseModule raw) of
                            Just oldSource@(Module value) | unwrap value.name == changedName ->
                              Just <$> Proof.moduleProofFull watched prev.rawSpecs prev.missedSpecs prev.liveExternalRefs oldSource
                            _ -> pure Nothing
                      Nothing -> pure Nothing
                    other -> pure other
                  case previousProof of
                    Just previous | Proof.permitsLiteralEdit bodyReads previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result | validProjection sourceHashes result.projection -> do
                          let preservedProof = currentProof
                                { rawSpecs = previous.rawSpecs
                                , missedSpecs = previous.missedSpecs
                                , liveExternalRefs = previous.liveExternalRefs
                                }
                          prepareProjected mbMem devMode session mainModule directives sourceHashes (old { capsule = result.capsule }) current source preservedProof result.projection result.coverage
                        _ -> pure Nothing
                    Just previous | Proof.permitsStructuralEdit watched previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result | validProjection sourceHashes result.projection ->
                          prepareProjectedStructural mbMem devMode session jobs mainModule directives sourceHashes (old { capsule = result.capsule }) current source previous currentProof result.projection result.coverage
                        _ -> pure Nothing
                    Just previous | Proof.permitsUnimportedStructuralEdit watched previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result
                          | validProjection sourceHashes result.projection
                              && isUnimportedModule changedName source mainModule old result.projection ->
                                prepareProjectedStructural mbMem devMode session jobs mainModule directives sourceHashes (old { capsule = result.capsule }) current source previous currentProof result.projection result.coverage
                        _ -> pure Nothing
                    _ -> pure Nothing
                _ -> pure Nothing
            _ -> pure Nothing
    _, _, _, _ -> pure Nothing

-- Hash every private fragment before scheduling its pure decoder. A missing or
-- corrupt fragment takes the existing full preparation path.
validFragmentDigests :: Int -> Array String -> Boolean
validFragmentDigests count digests = Array.length digests == Projection.fragmentCount count
  && Set.size (Set.fromFoldable digests) == Array.length digests

type Projected =
  { projection :: Projection
  , coverage :: Maybe (Set.Set String)
  , capsule :: Maybe (Array String)
  }

validDeltaEntries :: Array Proof.NamedHash -> Boolean
validDeltaEntries deltas =
  Array.length deltas <= maxProjectionDeltas
    && Array.all (\entry -> entry.name /= "" && entry.hash /= "") deltas
    && Set.size (Set.fromFoldable (map _.name deltas)) == Array.length deltas

readProjection :: forall r. { cacheRoot :: String, count :: Int | r } -> Int -> Array String -> Array Proof.NamedHash -> Maybe (Array String) -> Aff (Maybe Projected)
readProjection session jobs digests deltas capsule
  | not (validFragmentDigests session.count digests) || not (validDeltaEntries deltas) = pure Nothing
  | otherwise = do
      encoded <- mapPreparationJobs jobs (readObject session.cacheRoot) digests
      rawDeltas <- if Array.null deltas then pure (Just [])
        else traverse (\entry -> do
          text <- readObject session.cacheRoot entry.hash
          pure do
            raw <- text
            decoded <- (Wire.read raw :: Maybe ProjectionDelta)
            if decoded.moduleName == entry.name then Just decoded else Nothing) deltas <#> traverse identity
      case traverse identity encoded, rawDeltas of
        Just texts, Just decodedDeltas -> do
          -- Immutable full bytes are verified even on a capsule hit. No I/O is
          -- hidden in the Lazy; malformed complete data stays an explicit Left.
          -- Decode full fragments in parallel on a capsule miss (e.g. editing a
          -- different module than the previous incremental build) instead of
          -- stalling emission on a serial decode of all fragments.
          let delayed = defer \_ -> case sequence (Host.parMap Wire.read texts) >>= Projection.merge of
                Nothing -> Left "complete projection codec"
                Just projection -> LookupTable.complete projection.metadata.globalTypes
          partial <- case capsule of
            Just refs | validFragmentDigests session.count refs -> do
              saved <- mapPreparationJobs jobs (readObject session.cacheRoot) refs
              case traverse identity saved of
                Nothing -> pure Nothing
                Just bytes -> do
                  decoded <- runPreparationJobs jobs (map (\text _ -> Wire.read text) bytes)
                  pure (traverse identity decoded >>= flip ProjectionCapsule.open delayed)
            _ -> pure Nothing
          let applyAll base = foldl (flip Projection.applyDelta) base decodedDeltas
          case partial of
            Just value -> pure (Just { projection: applyAll value.projection, coverage: Just value.coverage, capsule })
            Nothing -> do
              decoded <- runPreparationJobs jobs (map (\text _ -> Wire.read text) texts)
              pure (map (\projection -> { projection: applyAll projection, coverage: Nothing, capsule: Nothing })
                (traverse identity decoded >>= Projection.merge))
        _, _ -> pure Nothing

validProjection :: Map String String -> Projection -> Boolean
validProjection hashes projection =
  let names = map (\(Module value) -> unwrap value.name) (Array.fromFoldable projection.modules)
  in Array.length names == Map.size hashes && Set.fromFoldable names == Map.keys hashes
    && Map.keys projection.interfaces == Map.keys hashes

-- Prove that no other PureScript module imports, re-exports, or references
-- `changedName`, no Go FFI root outside `main` references it, and any import
-- change in `source` preserves the exact canonical `sortModules` order.
isUnimportedModule :: String -> Module Ann -> Maybe String -> Proof.State -> Projection -> Boolean
isUnimportedModule changedName source mainModule old projection =
  let
    importedOrReExportedByOther = any (\(Module m) ->
      unwrap m.name /= changedName &&
        (any (\(Import _ name) -> unwrap name == changedName) m.imports
          || any (\(ReExport origMod _) -> unwrap origMod == changedName) m.reExports))
      projection.modules
    referencedExternallyByOther = Array.any (\mp ->
      mp.name /= changedName && Array.any (\ref -> owner ref == changedName) mp.liveExternalRefs)
      old.modules
    ffiSafe = case old.entryRoots of
      Just entries ->
        let
          rootsForMod = case Array.find (\e -> e.name == changedName) entries of
            Just e -> Set.fromFoldable e.idents
            Nothing -> Set.empty
        in
          Set.isEmpty rootsForMod || (mainModule == Just changedName && rootsForMod == Set.singleton "main")
      Nothing ->
        -- Without --main entryRoots, another module's Go FFI could reference an
        -- unimported module directly; only allow when no other module has foreigns.
        not (any (\(Module m) -> unwrap m.name /= changedName && not (Map.isEmpty m.foreign)) projection.modules)
    updatedHeaders = map (\header@(Module m) -> if unwrap m.name == changedName then Proof.compactHeader source else header) projection.modules
    oldOrder = map (\(Module m) -> unwrap m.name) (Array.fromFoldable projection.modules)
    newOrder = map (\(Module m) -> unwrap m.name) (Array.fromFoldable (sortModules updatedHeaders))
  in
    not importedOrReExportedByOther && not referencedExternallyByOther && ffiSafe && oldOrder == newOrder

prepareProjected :: Maybe MemoryTast -> Boolean -> Session -> Maybe String -> InlineDirectiveMap -> Map String String -> Proof.State -> String -> Module Ann -> Proof.ModuleProof -> Projection -> Maybe (Set.Set String) -> Aff (Maybe PreparedCache)
prepareProjected mbMem devMode session mainModule directives sourceHashes old current source@(Module changed) currentProof projection coverage = do
  demands <- liftEffect (Ref.new Set.empty)
  let
    index = Map.fromFoldable (map (\entry -> Tuple entry.name (Set.fromFoldable entry.keys)) old.index)
    payloads = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.payloads)
    bodyReads = Set.fromFoldable old.bodyReads
    mbLiveMap = map (\entries -> Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) entries)) old.liveDecls
    filterLive name mod = case mbLiveMap of
      Nothing -> mod
      Just lm -> TreeShake.filterModuleDecls (fromMaybe Set.empty (Map.lookup name lm)) mod
    usageCleared = case mbMem of
      Just mem -> mem.sourceUsageCleared
      Nothing -> false
    stripUsage = if usageCleared then identity else invalidateSourceUsageModule
    enrich name = stripUsage <<< addClassDataDeclarations <<< filterLive name
  sources <- liftEffect (Ref.new (Map.singleton (unwrap changed.name) (enrich (unwrap changed.name) source)))
  let
    load name = do
      available <- liftEffect (Ref.read sources)
      case Map.lookup name available of
        Just value -> pure (Just value)
        Nothing -> do
          loaded <- map (enrich name) <$> readSource mbMem session sourceHashes name
          case loaded of
            Just value -> liftEffect (Ref.modify_ (Map.insert name value) sources)
            Nothing -> pure unit
          pure loaded
    -- A missed lookup is itself recorded. Load its owner and replay the pure
    -- transformation until all lookups have the same answers as the full AST.
    -- A lookup not covered by the committed full-preparation proof fails shut.
    rewrite own actual = do
      available <- liftEffect (Ref.read sources)
      let
        ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values available)))
        Tuple result reads = monomorphizeWithReads ast (hashedLookup index) own actual
        pending = Set.filter (\name -> Map.member name sourceHashes && not (Map.member name available)) (Set.map owner reads)
      if not (Set.isEmpty (Set.difference reads bodyReads)) then pure Nothing
      else if Set.isEmpty pending then pure (Just result)
      else do
        loaded <- traverse load (Set.toUnfoldable pending :: Array String)
        if Array.all (case _ of
          Just _ -> true
          _ -> false) loaded then rewrite own actual
        else pure Nothing
    materialize name = do
      actual <- load name
      own <- readOwn session.cacheRoot index payloads name
      case actual, own of
        Just value, Just instantiations ->
          if Map.isEmpty index then pure (Just value) else rewrite instantiations value
        _, _ -> pure Nothing
  rewritten <- materialize (unwrap changed.name)
  pure do
    changedPrepared <- rewritten
    let
      preparedModules = map (\header@(Module value) -> if value.name == changed.name then changedPrepared else header) projection.modules
      preparedSourceHashes = case mbLiveMap of
        Just lm -> TreeShake.prunedSourceHashes lm sourceHashes
        Nothing -> sourceHashes
      mbEntryRoots = map (\entries -> Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) entries)) old.entryRoots
      prepared =
        { directives, modules: preparedModules, metadata: projection.metadata, exportedGlobalTypes: Nothing, metadataUnchanged: true
        , metadataDemands: Just (\keys -> Ref.modify_ (Set.union keys) demands)
        , mainModules: case mainModule of
            Just name -> [ name ]
            Nothing -> projection.mainModules
        , sources: map (\(Module value) -> { name: unwrap value.name, path: value.path, hasForeign: not (Map.isEmpty value.foreign) }) (Array.fromFoldable projection.modules)
        , frozenFfi: Nothing
        , devMode, sourceHashes: preparedSourceHashes
        }
      proof = old
        { snapshot = current
        , sources = map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable sourceHashes :: Array _)
        , modules = map (\entry -> if entry.name == currentProof.name then currentProof else entry) old.modules
        }
    Just
      { prepared, devMode, sourceHashes, sourceModules: projection.modules, sourceInterfaces: projection.interfaces
      , compactSourceDelta: Just (unwrap changed.name)
      , mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads, rawSpecs: Map.empty, missedSpecs: Map.empty }
      , reusable: Set.delete (unwrap changed.name) (Map.keys sourceHashes)
      , proof: Just proof, metadataDemandKeys: Just demands, metadataCoverage: coverage
      , metadataProjection: Just projection, projectionDirty: false, projectionDelta: Nothing, updatedPayloads: Map.empty, materialize: Just materialize, liveDecls: mbLiveMap, entryRoots: mbEntryRoots
      }

referencedModules :: Module Ann -> Set String
referencedModules (Module m) =
  let curMod = unwrap m.name
  in foldl (collectBind curMod) Set.empty m.decls
  where
  addMod curMod acc targetMod =
    let name = unwrap targetMod
    in if name == curMod then acc else Set.insert name acc
  collectBind curMod acc = case _ of
    NonRec (Binding _ _ e) -> go curMod acc e
    Rec bs -> foldl (\a (Binding _ _ e) -> go curMod a e) acc bs
  go curMod acc = case _ of
    ExprVar _ (Qualified (Just targetMod) _) -> addMod curMod acc targetMod
    ExprVar _ _ -> acc
    ExprLit _ lit -> foldl (go curMod) acc lit
    ExprConstructor _ _ _ _ -> acc
    ExprAccessor _ e _ -> go curMod acc e
    ExprUpdate _ e props -> foldl (\a (Prop _ v) -> go curMod a v) (go curMod acc e) props
    ExprAbs _ _ body -> go curMod acc body
    ExprApp _ f a -> go curMod (go curMod acc f) a
    ExprTypeApp _ e _ -> go curMod acc e
    ExprLet _ binds body -> foldl (collectBind curMod) (go curMod acc body) binds
    ExprCase _ exprs alts -> foldl (goAlt curMod) (foldl (go curMod) acc exprs) alts
  goAlt curMod acc (CaseAlternative _ guard) = case guard of
    Unconditional e -> go curMod acc e
    Guarded gs -> foldl (\a (Guard g e) -> go curMod (go curMod a g) e) acc gs

identOf :: String -> String
identOf name = fromMaybe "" (Array.last (String.split (Pattern ".") name))

mergeInstantiationMaps :: InstantiationMap -> InstantiationMap -> InstantiationMap
mergeInstantiationMaps = Map.unionWith (Map.unionWith mergeInst)
  where
  mergeInst :: Instantiation -> Instantiation -> Instantiation
  mergeInst first next = first { callers = Set.union first.callers next.callers }

prepareProjectedStructural
  :: Maybe MemoryTast
  -> Boolean
  -> Session
  -> Int
  -> Maybe String
  -> InlineDirectiveMap
  -> Map String String
  -> Proof.State
  -> String
  -> Module Ann
  -> Proof.ModuleProof
  -> Proof.ModuleProof
  -> Projection
  -> Maybe (Set String)
  -> Aff (Maybe PreparedCache)
prepareProjectedStructural mbMem devMode session jobs mainModule directives sourceHashes old current source@(Module changed) previousProof currentProof projection coverage = do
  let
    changedName = unwrap changed.name
    oldIndex = Map.fromFoldable (map (\entry -> Tuple entry.name (Set.fromFoldable entry.keys)) old.index)
    oldPayloads = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.payloads)
    oldBodyReads = Set.fromFoldable old.bodyReads
    mbOldEntryRoots = map (\entries -> Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) entries)) old.entryRoots
    liveCheck = case old.liveDecls, mbOldEntryRoots of
      Nothing, _ -> Just { mbLiveMap: Nothing, liveExtRefs: [] }
      Just oldLiveEntries, Just rootMap ->
        let
          oldLiveMap = Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) oldLiveEntries)
          rootsM = fromMaybe Set.empty (Map.lookup changedName rootMap)
          localLiveM = TreeShake.localLiveDecls rootsM source
          newExtRefsM = TreeShake.moduleExternalRefs localLiveM source
          oldExtSet = Set.fromFoldable previousProof.liveExternalRefs
          newExtSet = Set.fromFoldable newExtRefsM
          addedExt = Set.difference newExtSet oldExtSet
          removedExt = Set.difference oldExtSet newExtSet
          allForeigns =
            if Set.isEmpty addedExt then Set.empty
            else foldl (\acc (Module m) ->
              foldl (\a ident -> Set.insert (unwrap m.name <> "." <> unwrap ident) a) acc (Map.keys m.foreign))
              Set.empty projection.modules
          addedValid = Array.all (\ref ->
            let
              dstMod = owner ref
              dstIdent = identOf ref
            in
              Set.member dstIdent (fromMaybe Set.empty (Map.lookup dstMod oldLiveMap))
                || Set.member ref allForeigns)
            (Set.toUnfoldable addedExt :: Array String)
        in
          if Set.isEmpty removedExt && addedValid then
            Just { mbLiveMap: Just (Map.insert changedName localLiveM oldLiveMap), liveExtRefs: newExtRefsM }
          else Nothing
      _, _ -> Nothing
  case liveCheck of
    Nothing -> pure Nothing
    Just { mbLiveMap, liveExtRefs } -> do
      demands <- liftEffect (Ref.new Set.empty)
      changedInterface <- liftEffect (moduleInterface source)
      let
        filterLive name mod = case mbLiveMap of
          Nothing -> mod
          Just lm -> TreeShake.filterModuleDecls (fromMaybe Set.empty (Map.lookup name lm)) mod
        usageCleared = case mbMem of
          Just mem -> mem.sourceUsageCleared
          Nothing -> false
        stripUsage = if usageCleared then identity else invalidateSourceUsageModule
        enrich name = stripUsage <<< addClassDataDeclarations <<< filterLive name
        activeChanged = enrich changedName source
        projDelta =
          { moduleName: changedName
          , moduleHeader: Proof.compactHeader activeChanged
          , interfaceHash: changedInterface
          , globalTypes: buildGlobalTypes [ source ]
          }
        updatedProjection = Projection.applyDelta projDelta projection
        updatedMetadata = updatedProjection.metadata
        updatedInterfaces = updatedProjection.interfaces
        preparedSourceHashes = case mbLiveMap of
          Just lm -> TreeShake.prunedSourceHashes lm sourceHashes
          Nothing -> sourceHashes
        encodedLiveDecls = map (\lm -> map (\(Tuple name idents) -> { name, idents: Set.toUnfoldable idents }) (Map.toUnfoldable lm :: Array _)) mbLiveMap
      if devMode then do
        let
          materialize name = do
            loaded <- map (enrich name) <$> readSource mbMem session sourceHashes name
            pure loaded
          preparedModules = map (\header@(Module value) -> if value.name == changed.name then activeChanged else header) projection.modules
          updatedCurrentProof = currentProof { liveExternalRefs = liveExtRefs }
          prepared =
            { directives, modules: preparedModules, metadata: updatedMetadata, exportedGlobalTypes: Nothing, metadataUnchanged: true
            , metadataDemands: Just (\keys -> Ref.modify_ (Set.union keys) demands)
            , mainModules: case mainModule of
                Just name -> [ name ]
                Nothing -> projection.mainModules
            , sources: map (\(Module value) -> { name: unwrap value.name, path: value.path, hasForeign: not (Map.isEmpty value.foreign) }) (Array.fromFoldable projection.modules)
            , frozenFfi: Nothing
            , devMode, sourceHashes: preparedSourceHashes
            }
          proof = old
            { snapshot = current
            , sources = map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable sourceHashes :: Array _)
            , modules = map (\entry -> if entry.name == changedName then updatedCurrentProof else entry) old.modules
            , liveDecls = encodedLiveDecls
            }
        pure $ Just
          { prepared, devMode, sourceHashes, sourceModules: updatedProjection.modules, sourceInterfaces: updatedInterfaces
          , compactSourceDelta: Just changedName
          , mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads: Set.empty, rawSpecs: Map.empty, missedSpecs: Map.empty }
          , reusable: Set.delete changedName (Map.keys sourceHashes)
          , proof: Just proof, metadataDemandKeys: Just demands, metadataCoverage: coverage
          , metadataProjection: Just updatedProjection, projectionDirty: true, projectionDelta: Just projDelta, updatedPayloads: Map.empty, materialize: Just materialize, liveDecls: mbLiveMap, entryRoots: mbOldEntryRoots
          }
      else do
        -- Release structural delta + delta monomorphization
        rawSources <- liftEffect (Ref.new (Map.singleton changedName source))
        sources <- liftEffect (Ref.new (Map.singleton changedName activeChanged))
        let
          load name = do
            available <- liftEffect (Ref.read sources)
            case Map.lookup name available of
              Just value -> pure (Just value)
              Nothing -> do
                raw <- readSource mbMem session sourceHashes name
                case raw of
                  Just orig -> do
                    let enriched = enrich name orig
                    liftEffect do
                      Ref.modify_ (Map.insert name orig) rawSources
                      Ref.modify_ (Map.insert name enriched) sources
                    pure (Just enriched)
                  Nothing -> pure Nothing
          loadSet names = do
            available <- liftEffect (Ref.read sources)
            let pending = Set.filter (\n -> Map.member n sourceHashes && not (Map.member n available)) names
            if Set.isEmpty pending then pure true
            else case mbMem of
              Just mem -> do
                let pendingArr = Set.toUnfoldable pending :: Array String
                batch <- mem.loadMany pendingArr
                liftEffect do
                  Ref.modify_ (\m -> foldl (\acc (Tuple k v) -> Map.insert k v acc) m (Map.toUnfoldable batch :: Array _)) rawSources
                  Ref.modify_ (\m -> foldl (\acc (Tuple k v) -> Map.insert k (enrich k v) acc) m (Map.toUnfoldable batch :: Array _)) sources
                pure (Array.all (\n -> Map.member n batch) pendingArr)
              Nothing -> do
                loaded <- traverse load (Set.toUnfoldable pending :: Array String)
                pure (Array.all isJust loaded)
          inIndex idx qualName specKey = case Map.lookup qualName idx of
            Just keys -> Set.member (Wire.hash specKey) keys
            Nothing -> false
        -- Load modules directly referenced by the edited module so collectInstantiations has exact bAnn.type
        okRefs <- loadSet (referencedModules activeChanged)
        if not okRefs then pure Nothing
        else do
          available0 <- liftEffect (Ref.read sources)
          let
            ast0 = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values available0)))
            rawM = collectInstantiations ast0 Map.empty activeChanged
            curRawKeys = rawSpecHashesForInstantiations ast0 rawM
            oldRawSet = Set.fromFoldable previousProof.rawSpecs
            curRawSet = Set.fromFoldable curRawKeys
            removed = Set.difference oldRawSet curRawSet
            removedSafe =
              if Set.isEmpty removed then true
              else
                let otherRaw = foldl (\acc mp -> if mp.name == changedName then acc else foldl (flip Set.insert) acc mp.rawSpecs) Set.empty old.modules
                in Set.isEmpty (Set.difference removed otherRaw)
          if not removedSafe then pure Nothing
          else do
            let
              newKeyCandidates = Set.difference curRawSet oldRawSet
              added =
                if Set.isEmpty newKeyCandidates then Map.empty
                else
                  let
                    allOldRaw = foldl (\acc mp -> foldl (flip Set.insert) acc mp.rawSpecs) Set.empty old.modules
                  in
                    Map.mapMaybeWithKey (\qualName typeMap ->
                      if not (Map.member qualName ast0) then Nothing
                      else
                        let
                          kept = Map.mapMaybeWithKey (\specKey info ->
                            if hasUninstantiatedTypeVars info.instType
                              || inIndex oldIndex qualName specKey
                              || Set.member (Wire.hash (qualName <> "\x00" <> specKey)) allOldRaw
                              then Nothing
                            else Just info) typeMap
                        in if Map.isEmpty kept then Nothing else Just kept) rawM
              runDeltaTransitive initial = go initial
                where
                go currentInsts = do
                  avail <- liftEffect (Ref.read sources)
                  if Map.size avail > 256 then pure Nothing
                  else do
                    let ownerMods = Set.map owner (Map.keys currentInsts)
                    ok1 <- loadSet ownerMods
                    if not ok1 then pure Nothing
                    else do
                      avail1 <- liftEffect (Ref.read sources)
                      let ownerRefs = foldl (\acc mn -> case Map.lookup mn avail1 of
                            Just m -> Set.union acc (referencedModules m)
                            Nothing -> acc) Set.empty ownerMods
                      ok2 <- loadSet ownerRefs
                      if not ok2 then pure Nothing
                      else do
                        avail2 <- liftEffect (Ref.read sources)
                        if Map.size avail2 > 256 then pure Nothing
                        else do
                          let
                            ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values avail2)))
                            isElig qualName = case Map.lookup (owner qualName) avail2 of
                              Just mod -> isEligibleInModule mod qualName
                              Nothing -> false
                          collected <- transitiveCollectEligibleWithReads isElig (runPreparationJobs jobs) ast currentInsts
                          let
                            extraMods = Set.union (Set.map owner collected.bodyReads) (Set.map owner (Map.keys collected.instantiations))
                            pending = Set.filter (\n -> Map.member n sourceHashes && not (Map.member n avail2)) extraMods
                          if Set.isEmpty pending then
                            pure (Just { instantiations: collected.instantiations, bodyReads: collected.bodyReads, isElig })
                          else do
                            ok3 <- loadSet pending
                            if ok3 then go collected.instantiations else pure Nothing
            deltaOutcome <-
              if Map.isEmpty added then
                pure (Just { newEligible: Map.empty, deltaReads: Set.empty })
              else if Map.isEmpty oldIndex then
                -- If the previous build had zero specializations, unchanged modules
                -- skipped missedSpec tracking; fall back to full preparation.
                pure Nothing
              else do
                res <- runDeltaTransitive added
                pure do
                  { instantiations: collectedInsts, bodyReads: deltaReads, isElig } <- res
                  let
                    newEligible = Map.mapMaybeWithKey (\qualName typeMap ->
                      if not (isElig qualName) then Nothing
                      else
                        let
                          kept = Map.mapMaybeWithKey (\specKey info ->
                            if hasUninstantiatedTypeVars info.instType || inIndex oldIndex qualName specKey
                              then Nothing
                            else Just info) typeMap
                        in if Map.isEmpty kept then Nothing else Just kept) collectedInsts
                  Just { newEligible, deltaReads }
            case deltaOutcome of
              Nothing -> pure Nothing
              Just { newEligible, deltaReads } -> do
                let
                  newSpecHashes = Set.fromFoldable (foldlWithIndex (\qualName acc typeMap ->
                    foldlWithIndex (\specKey inner _ -> Set.insert (Wire.hash (qualName <> "\x00" <> specKey)) inner) acc typeMap) Set.empty newEligible)
                  missedHitModules =
                    if Set.isEmpty newSpecHashes then []
                    else Array.mapMaybe (\mp ->
                      if mp.name == changedName then Nothing
                      else if Array.any (\h -> Set.member h newSpecHashes) mp.missedSpecs then Just mp.name
                      else Nothing) old.modules
                if Array.length missedHitModules > 16 then pure Nothing
                else do
                  let
                    newOwners = Set.map owner (Map.keys newEligible)
                    affectedSet = Set.unions [ Set.singleton changedName, newOwners, Set.fromFoldable missedHitModules ]
                    updatedIndex = foldlWithIndex (\qualName idx typeMap ->
                      let addedKeys = Set.map Wire.hash (Map.keys typeMap)
                      in Map.alter (\prev -> Just (Set.union addedKeys (fromMaybe Set.empty prev))) qualName idx) oldIndex newEligible
                    newByOwner = foldlWithIndex (\qualName acc typeMap ->
                      Map.insertWith mergeInstantiationMaps (owner qualName) (Map.singleton qualName typeMap) acc) Map.empty newEligible
                  okAff <- loadSet affectedSet
                  if not okAff then pure Nothing
                  else do
                    -- Build updated own-instantiation maps for affected modules
                    ownPairs <- traverse (\name -> do
                      baseOwn <- readOwn session.cacheRoot oldIndex oldPayloads name
                      let extraOwn = fromMaybe Map.empty (Map.lookup name newByOwner)
                      pure (map (\b -> Tuple name (mergeInstantiationMaps extraOwn b)) baseOwn))
                      (Set.toUnfoldable affectedSet :: Array String)
                    case traverse identity ownPairs of
                      Nothing -> pure Nothing
                      Just ownList -> do
                        let
                          ownByAffected = Map.fromFoldable ownList
                          updatedPayloads = Map.filterKeys (\name -> Set.member name newOwners) ownByAffected
                          rewriteAffected own actual = do
                            avail <- liftEffect (Ref.read sources)
                            let
                              ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values avail)))
                              isElig qualName = case Map.lookup (owner qualName) avail of
                                Just mod -> isEligibleInModule mod qualName
                                Nothing -> false
                              res = trackMissedLookup isElig ast (hashedLookup updatedIndex) own actual
                              pending = Set.filter (\n -> Map.member n sourceHashes && not (Map.member n avail)) (Set.map owner res.bodyReads)
                            if Set.isEmpty pending then pure (Just res)
                            else do
                              ok <- loadSet pending
                              if ok then rewriteAffected own actual else pure Nothing
                        rewrittenAffected <- traverse (\name -> do
                          mod <- load name
                          let own = fromMaybe Map.empty (Map.lookup name ownByAffected)
                          case mod of
                            Nothing -> pure Nothing
                            Just actual ->
                              if Map.isEmpty updatedIndex then
                                pure (Just (Tuple name { mod: actual, bodyReads: Set.empty, missed: [] }))
                              else
                                map (Tuple name) <$> rewriteAffected own actual)
                          (Set.toUnfoldable affectedSet :: Array String)
                        case traverse identity rewrittenAffected of
                          Nothing -> pure Nothing
                          Just affResults -> do
                            -- Fixed-point closure self-check when Case 4B ran: verify no
                            -- affected rewritten module exposes an unindexed eligible spec.
                            availFinal <- liftEffect (Ref.read sources)
                            let
                              astFinal = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values availFinal)))
                              isEligFinal qualName = case Map.lookup (owner qualName) availFinal of
                                Just mod -> isEligibleInModule mod qualName
                                Nothing -> false
                              closureOK =
                                if Map.isEmpty newEligible then true
                                else Array.all (\(Tuple _ res) ->
                                  let
                                    postRaw = collectInstantiations astFinal Map.empty res.mod
                                  in
                                    foldlWithIndex (\qualName ok typeMap ->
                                      ok && (if not (isEligFinal qualName) then true
                                        else foldlWithIndex (\specKey ok2 info ->
                                          ok2 && (hasUninstantiatedTypeVars info.instType || inIndex updatedIndex qualName specKey)) true typeMap))
                                      true postRaw) affResults
                            if not closureOK then pure Nothing
                            else do
                              let
                                affPreparedMap = Map.fromFoldable (map (\(Tuple name res) -> Tuple name res.mod) affResults)
                                affMissedMap = Map.fromFoldable (map (\(Tuple name res) -> Tuple name res.missed) affResults)
                                allNewReads = foldl (\acc (Tuple _ res) -> Set.union acc res.bodyReads) deltaReads affResults
                                combinedBodyReads = Set.union oldBodyReads allNewReads
                                newlyAddedReads = Set.difference combinedBodyReads oldBodyReads
                                newWatched = Set.union combinedBodyReads (Set.fromFoldable (Map.keys updatedIndex))
                                newlyWatched = Set.difference newWatched (Set.union oldBodyReads (Set.fromFoldable (map _.name old.index)))
                              -- Ensure every newly watched binding owner is loaded so its binding hash enters proof.json
                              let newlyWatchedOwners = Set.filter (\n -> Map.member n sourceHashes) (Set.map owner newlyWatched)
                              okWatch <- loadSet newlyWatchedOwners
                              if not okWatch then pure Nothing
                              else do
                                rawMap <- liftEffect (Ref.read rawSources)
                                extraBindingHashes <- liftEffect $
                                  if Set.isEmpty newlyWatched then pure Map.empty
                                  else do
                                    pairs <- traverse (\ownerMod -> case Map.lookup ownerMod rawMap of
                                      Just origMod -> Tuple ownerMod <$> Proof.hashModuleBindings newlyWatched origMod
                                      Nothing -> pure (Tuple ownerMod [])) (Set.toUnfoldable newlyWatchedOwners :: Array String)
                                    pure (Map.fromFoldable pairs)
                                updatedChangedBindings <- liftEffect $
                                  if Set.isEmpty newlyAddedReads && Map.isEmpty newEligible then pure currentProof.bindings
                                  else Proof.hashModuleBindings newWatched source
                                let
                                  mergeBindings existing addedB =
                                    let existingMap = Map.fromFoldable (map (\b -> Tuple b.name b.hash) existing)
                                        mergedMap = foldl (\m b -> Map.insert b.name b.hash m) existingMap addedB
                                    in map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable mergedMap :: Array _)
                                  updatedProofModules = map (\entry ->
                                    if entry.name == changedName then
                                      currentProof
                                        { bindings = updatedChangedBindings
                                        , rawSpecs = curRawKeys
                                        , missedSpecs = fromMaybe [] (Map.lookup changedName affMissedMap)
                                        , liveExternalRefs = liveExtRefs
                                        }
                                    else
                                      let
                                        e1 = case Map.lookup entry.name extraBindingHashes of
                                          Just extra | not (Array.null extra) -> entry { bindings = mergeBindings entry.bindings extra }
                                          _ -> entry
                                        e2 = case Map.lookup entry.name affMissedMap of
                                          Just missed -> e1 { missedSpecs = missed }
                                          Nothing -> e1
                                      in e2) old.modules
                                  rewriteReusable own actual = do
                                    avail <- liftEffect (Ref.read sources)
                                    let
                                      ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values avail)))
                                      Tuple result reads = monomorphizeWithReads ast (hashedLookup updatedIndex) own actual
                                      pending = Set.filter (\n -> Map.member n sourceHashes && not (Map.member n avail)) (Set.map owner reads)
                                    if not (Set.isEmpty (Set.difference reads combinedBodyReads)) then pure Nothing
                                    else if Set.isEmpty pending then pure (Just result)
                                    else do
                                      ok <- loadSet pending
                                      if ok then rewriteReusable own actual else pure Nothing
                                  materialize name = case Map.lookup name affPreparedMap of
                                    Just ready -> pure (Just ready)
                                    Nothing -> do
                                      actual <- load name
                                      own <- readOwn session.cacheRoot updatedIndex oldPayloads name
                                      case actual, own of
                                        Just value, Just instantiations ->
                                          if Map.isEmpty updatedIndex then pure (Just value) else rewriteReusable instantiations value
                                        _, _ -> pure Nothing
                                  preparedModules = map (\header@(Module value) ->
                                    fromMaybe header (Map.lookup (unwrap value.name) affPreparedMap)) projection.modules
                                  updatedIndexEntries = map (\(Tuple name keys) -> { name, keys: Set.toUnfoldable keys }) (Map.toUnfoldable updatedIndex :: Array _)
                                  prepared =
                                    { directives, modules: preparedModules, metadata: updatedMetadata, exportedGlobalTypes: Nothing, metadataUnchanged: true
                                    , metadataDemands: Just (\keys -> Ref.modify_ (Set.union keys) demands)
                                    , mainModules: case mainModule of
                                        Just name -> [ name ]
                                        Nothing -> projection.mainModules
                                    , sources: map (\(Module value) -> { name: unwrap value.name, path: value.path, hasForeign: not (Map.isEmpty value.foreign) }) (Array.fromFoldable projection.modules)
                                    , frozenFfi: Nothing
                                    , devMode, sourceHashes: preparedSourceHashes
                                    }
                                  proof = old
                                    { snapshot = current
                                    , sources = map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable sourceHashes :: Array _)
                                    , modules = updatedProofModules
                                    , index = updatedIndexEntries
                                    , bodyReads = Set.toUnfoldable combinedBodyReads
                                    , liveDecls = encodedLiveDecls
                                    }
                                pure $ Just
                                  { prepared, devMode, sourceHashes, sourceModules: updatedProjection.modules, sourceInterfaces: updatedInterfaces
                                  , compactSourceDelta: Just changedName
                                  , mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads: combinedBodyReads, rawSpecs: Map.empty, missedSpecs: Map.empty }
                                  , reusable: Set.difference (Map.keys sourceHashes) affectedSet
                                  , proof: Just proof, metadataDemandKeys: Just demands, metadataCoverage: coverage
                                  , metadataProjection: Just updatedProjection, projectionDirty: true, projectionDelta: Just projDelta, updatedPayloads, materialize: Just materialize, liveDecls: mbLiveMap, entryRoots: mbOldEntryRoots
                                  }

-- Canonical specialization keys can contain very large nested type names.
-- Hash their complete strings with the same SHA-256 used by cache fingerprints.
hashedLookup :: Map String (Set.Set String) -> SpecializationLookup
hashedLookup index name = (\keys key -> Set.member (Wire.hash key) keys) <$> Map.lookup name index

readOwn :: String -> Map String (Set.Set String) -> Map String String -> String -> Aff (Maybe InstantiationMap)
readOwn root index payloads name = do
  let expected = Map.filterKeys (\global -> owner global == name) index
  case Map.lookup name payloads of
    Nothing -> pure (if Map.isEmpty expected then Just Map.empty else Nothing)
    Just digest -> do
      text <- hush <$> attempt (FS.readTextFile UTF8 (payloadPath root digest))
      pure do
        encoded <- text
        if Wire.hash encoded /= digest then Nothing
        else do
          decoded <- Wire.read encoded
          if map (Set.map Wire.hash <<< Map.keys) decoded == expected then Just decoded else Nothing

-- Call only after successful publication. Content-addressed own-payload files
-- are immutable; replacing the proof is one atomic rename. A failed later build
-- cannot pair this proof with different committed cache objects.
publishPersistent :: Session -> Int -> PreparedCache -> Aff Unit
publishPersistent = publishPersistentWithOptions false

publishPersistentWithOptions :: Boolean -> Session -> Int -> PreparedCache -> Aff Unit
publishPersistentWithOptions eagerProofs session jobs cache = do
  result <- attempt (publishPersistentImpl eagerProofs session jobs cache)
  case result of
    Left _ -> liftEffect $ Console.error "[gopurs] compact preparation publication skipped: cache write unavailable"
    Right _ -> pure unit

publishPersistentImpl :: Boolean -> Session -> Int -> PreparedCache -> Aff Unit
publishPersistentImpl eagerProofs session jobs cache = do
  stamp <- snapshotStamp (session.stage <> "/session.json")
  case stamp of
    Nothing -> pure unit
    Just snapshot -> do
      void $ attempt (FS.mkdir (directory session.cacheRoot))
      directives <- liftEffect (Wire.hashV2 cache.prepared.directives)
      previousProof <- case cache.proof of
        Just _ -> pure Nothing
        Nothing -> readProof session.cacheRoot
      reusable <- case cache.proof of
        Just proof -> pure (Just proof)
        Nothing -> case previousProof of
          Just proof | proof.schema == proofSchema && proof.snapshot == snapshot
            && validFragmentDigests session.count proof.projection
            && validDeltaEntries proof.projectionDeltas
            && proof.context == session.context && proof.directives == directives -> do
              valid <- Array.all identity <$> traverse (\entry -> do
                text <- hush <$> attempt (FS.readTextFile UTF8 (payloadPath session.cacheRoot entry.hash))
                pure (map Wire.hash text == Just entry.hash)) (proof.payloads <> proof.projectionDeltas <> map (\hash -> { name: "projection", hash }) proof.projection)
              pure (if valid then Just proof else Nothing)
          _ -> pure Nothing
      { state, readyCache, rebuiltProjection } <- case reusable of
        Just proof -> do
          payloads' <-
            if Map.isEmpty cache.updatedPayloads then pure proof.payloads
            else do
              written <- mapPreparationJobs jobs (\(Tuple name values) -> do
                encoded <- liftEffect (Wire.writeV2 (map (map normalizeInstantiation) values))
                let hash = Wire.hash encoded
                writeAtomicIfMissing session.stage (payloadPath session.cacheRoot hash) encoded
                pure { name, hash }) (Map.toUnfoldable cache.updatedPayloads :: Array _)
              let
                merged = foldl (\m entry -> Map.insert entry.name entry.hash m)
                  (Map.fromFoldable (map (\e -> Tuple e.name e.hash) proof.payloads))
                  written
              pure (map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable merged :: Array _))
          { projection: projection', projectionDeltas: deltas', capsule: capsule', nextProjection, rebuiltProjection } <-
            case cache.projectionDelta of
              Just delta | Array.length (upsertDelta delta.moduleName "" proof.projectionDeltas) <= maxProjectionDeltas -> do
                encoded <- liftEffect (Wire.writeV2 delta)
                let hash = Wire.hash encoded
                writeAtomicIfMissing session.stage (payloadPath session.cacheRoot hash) encoded
                pure
                  { projection: proof.projection
                  , projectionDeltas: upsertDelta delta.moduleName hash proof.projectionDeltas
                  , capsule: proof.capsule
                  , nextProjection: cache.metadataProjection
                  , rebuiltProjection: false
                  }
              _ | not cache.projectionDirty ->
                pure
                  { projection: proof.projection
                  , projectionDeltas: proof.projectionDeltas
                  , capsule: proof.capsule
                  , nextProjection: cache.metadataProjection
                  , rebuiltProjection: false
                  }
              _ -> case cache.metadataProjection of
                Nothing -> pure { projection: proof.projection, projectionDeltas: proof.projectionDeltas, capsule: proof.capsule, nextProjection: Nothing, rebuiltProjection: false }
                Just proj -> do
                  projReady <- Metrics.measure "prepare projection fragments" \_ -> do
                    -- Decode prior full fragments in parallel when globalTypes is
                    -- backed by a lazy capsule base, avoiding a serial decode inside
                    -- Projection.split -> LookupTable.completeOrFail.
                    rawPrior <- mapPreparationJobs jobs (readObject session.cacheRoot) proof.projection
                    case traverse identity rawPrior of
                      Nothing -> pure proj
                      Just texts -> do
                        decoded <- runPreparationJobs jobs (map (\text _ -> Wire.read text) texts)
                        pure case traverse identity decoded >>= Projection.merge >>= (hush <<< LookupTable.complete <<< _.metadata.globalTypes) of
                          Just baseGlobals ->
                            proj { metadata = proj.metadata { globalTypes = LookupTable.materializeWithBase baseGlobals proj.metadata.globalTypes } }
                          Nothing -> proj
                  fragments <- mapPreparationJobs jobs (\fragment -> do
                    encoded <- liftEffect (Wire.writeV2 fragment)
                    let hash = Wire.hash encoded
                    writeAtomicIfMissing session.stage (payloadPath session.cacheRoot hash) encoded
                    pure hash) (Projection.split projReady)
                  pure { projection: fragments, projectionDeltas: [], capsule: Nothing, nextProjection: Just projReady, rebuiltProjection: true }
          pure
            { state: proof { snapshot = snapshot, payloads = payloads', projection = projection', projectionDeltas = deltas', capsule = capsule' }
            , readyCache: cache { metadataProjection = nextProjection }
            , rebuiltProjection
            }
        Nothing -> do
          let
            index = map (\(Tuple name values) -> { name, keys: map Wire.hash (Set.toUnfoldable (Map.keys values) :: Array String) }) (Map.toUnfoldable cache.mono.instantiations :: Array _)
            watched = Set.union cache.mono.bodyReads (Set.fromFoldable (map _.name index))
            prevWatched = case previousProof of
              Just prev -> Set.union (Set.fromFoldable prev.bodyReads) (Set.fromFoldable (map _.name prev.index))
              Nothing -> Set.empty
            prevSources = case previousProof of
              Just prev | prev.schema == proofSchema && prevWatched == watched ->
                Map.fromFoldable (map (\e -> Tuple e.name e.hash) prev.sources)
              _ -> Map.empty
            prevModuleProofs = case previousProof of
              Just prev | prev.schema == proofSchema && prevWatched == watched ->
                Map.fromFoldable (map (\m -> Tuple m.name m) prev.modules)
              _ -> Map.empty
            liveExtFor name mod = case cache.liveDecls of
              Nothing -> []
              Just lm -> TreeShake.moduleExternalRefs (fromMaybe Set.empty (Map.lookup name lm)) mod
          -- Each proof owns its Wire encoder state. Join in source order before
          -- publishing any object, using the same bounded preparation workers.
          let deferMemoryProofs = session.inputLayout == "memory-v1" && not eagerProofs
          modules <- Metrics.measure "prepare source proofs" \_ ->
            mapPreparationJobs jobs (\mod@(Module m) ->
              let
                name = unwrap m.name
                curRaw = fromMaybe [] (Map.lookup name cache.mono.rawSpecs)
                curMissed = fromMaybe [] (Map.lookup name cache.mono.missedSpecs)
                curLiveExt = liveExtFor name mod
              in case Map.lookup name prevSources, Map.lookup name cache.sourceHashes, Map.lookup name prevModuleProofs of
                Just oldH, Just curH, Just savedProof
                  | oldH == curH && savedProof.rawSpecs == curRaw && savedProof.missedSpecs == curMissed && savedProof.liveExternalRefs == curLiveExt ->
                      if savedProof.shape /= "" || deferMemoryProofs then pure savedProof
                      else liftEffect do
                        shared <- if eagerProofs then pure false else BuildCache.hasSharedInput session.root curH
                        if shared then pure savedProof
                        else Proof.moduleProofFull watched curRaw curMissed curLiveExt mod
                _, Just curH, _ -> liftEffect do
                  shared <- if eagerProofs then pure false else if deferMemoryProofs then pure true else BuildCache.hasSharedInput session.root curH
                  if shared then
                    pure
                      { name, shape: "", bindings: [], metaHash: "", localMetaHash: "", barrierHash: ""
                      , rawSpecs: curRaw, missedSpecs: curMissed, liveExternalRefs: curLiveExt
                      }
                  else
                    Proof.moduleProofFull watched curRaw curMissed curLiveExt mod
                _, _, _ -> liftEffect (Proof.moduleProofFull watched curRaw curMissed curLiveExt mod))
              (Array.fromFoldable cache.sourceModules)
          let
            grouped = foldl
              (\groups (Tuple name values) -> Map.insertWith Map.union (owner name) (Map.singleton name values) groups)
              Map.empty (Map.toUnfoldable cache.mono.instantiations :: Array _)
          payloads <- Metrics.measure "prepare specialization payloads" \_ -> mapPreparationJobs jobs (\(Tuple name values) -> do
            encoded <- liftEffect (Wire.writeV2 (map (map normalizeInstantiation) values))
            let hash = Wire.hash encoded
            writeAtomicIfMissing session.stage (payloadPath session.cacheRoot hash) encoded
            pure { name, hash }) (Map.toUnfoldable grouped :: Array _)
          interfaces <- Metrics.measure "prepare source interfaces" \_ ->
            if not (Map.isEmpty cache.sourceInterfaces) then pure cache.sourceInterfaces
            else do
              pairs <- mapPreparationJobs jobs (\mod@(Module value) -> liftEffect (Tuple (unwrap value.name) <$> moduleInterface mod)) (Array.fromFoldable cache.sourceModules)
              pure (Map.fromFoldable pairs)
          projection <- Metrics.measure "prepare projection fragments" \_ -> mapPreparationJobs jobs (\fragment -> do
            encoded <- liftEffect (Wire.writeV2 fragment)
            let hash = Wire.hash encoded
            writeAtomicIfMissing session.stage (payloadPath session.cacheRoot hash) encoded
            pure hash) (Projection.split
              { modules: map Proof.compactHeader cache.prepared.modules
              , metadata: cache.prepared.metadata
              , interfaces
              , mainModules: selectMainModules Nothing (Array.fromFoldable cache.sourceModules)
              })
          let
            encodedLiveDecls = map (\lm -> map (\(Tuple name idents) -> { name, idents: Set.toUnfoldable idents }) (Map.toUnfoldable lm :: Array _)) cache.liveDecls
            encodedEntryRoots = map (\rm -> map (\(Tuple name idents) -> { name, idents: Set.toUnfoldable idents }) (Map.toUnfoldable rm :: Array _)) cache.entryRoots
          pure
            { state:
                { schema: proofSchema, context: session.context, directives, snapshot
                , sources: map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable cache.sourceHashes :: Array _)
                , modules, index, payloads, projection, projectionDeltas: [], capsule: Nothing, liveDecls: encodedLiveDecls, entryRoots: encodedEntryRoots, bodyReads: Set.toUnfoldable cache.mono.bodyReads
                }
            , readyCache: cache
            , rebuiltProjection: false
            }
      withCapsule <- publishCapsule session jobs rebuiltProjection readyCache state
      let payload = stringify (encodeJson withCapsule)
      writeAtomic session.stage (proofPath session.cacheRoot) (stringify (encodeJson { hash: Wire.hash payload, payload }))

-- Capsule references are committed in the same proof as their complete source
-- fragments. A full oracle preserves an existing capsule; only a compact run
-- with new explicit demands creates one from the verified complete table.
publishCapsule :: Session -> Int -> Boolean -> PreparedCache -> Proof.State -> Aff Proof.State
publishCapsule session jobs rebuiltProjection cache state = case cache.metadataDemandKeys, cache.metadataProjection of
  Just reference, Just projection -> do
    requested <- liftEffect (Ref.read reference)
    let deltaOwners = Set.fromFoldable (map _.name state.projectionDeltas)
    let nonDeltaRequested = if Set.isEmpty deltaOwners then requested else Set.filter (\key -> not (Set.member (owner key) deltaOwners)) requested
    let coverage = Set.union nonDeltaRequested (fromMaybe Set.empty cache.metadataCoverage)
    if Set.isEmpty coverage || (not rebuiltProjection && (Set.isEmpty nonDeltaRequested || case cache.metadataCoverage of
      Just known -> Set.isEmpty (Set.difference nonDeltaRequested known)
      Nothing -> false)) then pure state
    else do
      -- Join all encoders before writing any object or publishing its proof.
      -- Wire's mutable encoder state belongs to each independent invocation.
      encoded <- mapPreparationJobs jobs (liftEffect <<< Wire.writeV2)
        (ProjectionCapsule.create coverage projection)
      fragments <- mapPreparationJobs jobs (\text -> do
        let digest = Wire.hash text
        writeAtomicIfMissing session.stage (payloadPath session.cacheRoot digest) text
        pure digest) encoded
      pure (state { capsule = Just fragments })
  _, _ -> case state.capsule of
    Nothing -> pure state
    Just refs -> do
      objects <- traverse (readObject session.cacheRoot) refs
      pure (if validFragmentDigests session.count refs && Array.all (case _ of
        Just _ -> true
        Nothing -> false) objects then state else state { capsule = Nothing })

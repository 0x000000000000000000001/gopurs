module Gopurs.Driver.Prepare.Persistent
  ( Projected
  , CapturedProof
  , PreloadedProjection
  , preloadProjection
  , preloadProjectionEarly
  , preloadProjectionWithEarly
  , preparePersistent
  , preparePersistentForProfile
  , preparePersistentWithProjection
  , preparePersistentWithProjectionForProfile
  , preparePersistentWithResidentForProfile
  , preparePersistentWithMemoryForProfile
  , publishPersistent
  , publishPersistentWithOptions
  ) where

import Prelude

import Data.Argonaut.Core (stringify)
import Data.Argonaut.Decode (class DecodeJson, decodeJson)
import Data.Argonaut.Encode (encodeJson)
import Data.Argonaut.Parser (jsonParser)
import Data.Array as Array
import Data.Either (Either(..), hush)
import Data.Foldable (foldl)
import Data.Lazy (defer)
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isNothing)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.Traversable (sequence, traverse)
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, attempt)
import Effect.Class (liftEffect)
import Effect.Ref as Ref
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Cache.BuildCache as BuildCache
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Cache.Wire as Wire
import Gopurs.Driver.Cache (Session)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Manifest (moduleInterface)
import Gopurs.Driver.Preparation (mapPreparationJobs, runPreparationJobs)
import Gopurs.Driver.Prepare (DeclDceConfig, PreparedCache, prepareLoadedModulesWithOptionsForProfile, prepareLoadedModulesWithUsageForProfile, prepareModulesWithOptionsForProfile, selectMainModules)
import Gopurs.Driver.Prepare.Persistent.DemandCheck as DemandCheck
import Gopurs.Driver.Prepare.Persistent.Projected as Projected
import Gopurs.Driver.Prepare.Projection (Projection, ProjectionDelta)
import Gopurs.Driver.Prepare.Projection as Projection
import Gopurs.Driver.Prepare.ProjectionCapsule as ProjectionCapsule
import Gopurs.Driver.Prepare.Proof as Proof
import Gopurs.Driver.TreeShake as TreeShake
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Frontend.MuHost as Host
import Gopurs.Host.Metrics as Metrics
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import PureScript.Backend.Optimizer.CoreFn (Ann, Module(..))
import PureScript.Backend.Optimizer.CoreFn.Json.Text (parseModule)
import PureScript.Backend.Optimizer.CoreFn.Sort (sortModules)
import PureScript.Backend.Optimizer.Monomorphize (normalizeInstantiation)
import PureScript.Backend.Optimizer.Semantics (InlineDirectiveMap)

type CapturedProof = { hash :: String, value :: Proof.State }

-- A preload is private data, never a reusable proof on its own. Keep the exact
-- envelope identity so another publication cannot silently re-anchor it.
type PreloadedProjection =
  { root :: String, cacheRoot :: String, context :: String, count :: Int, proofHash :: String
  , captured :: CapturedProof, directivesKey :: String
  , projected :: Projected
  }

type Projected =
  { projection :: Projection
  , coverage :: Maybe (Set.Set String)
  , capsule :: Maybe (Array String)
  }

proofPath :: String -> String
proofPath root = Projected.directory root <> "/proof.json"

proofSchema :: Int
proofSchema = 9

maxProjectionDeltas :: Int
maxProjectionDeltas = 8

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

writeAtomicIfMissing :: String -> String -> String -> Aff Unit
writeAtomicIfMissing stage path text = do
  existing <- hush <$> attempt (FS.readTextFile UTF8 path)
  case existing of
    Just current | Wire.hash current == Wire.hash text -> pure unit
    _ -> writeAtomic stage path text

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
  text <- hush <$> attempt (FS.readTextFile UTF8 (Projected.payloadPath root digest))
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
  candidate <- Metrics.measureVerbose "compact preparation probe" \_ -> case preloaded of
    Nothing -> probe mbMem devMode session jobs mainModule directives
    Just _ -> probeWithProjection mbMem devMode preloaded session jobs mainModule directives
  case candidate of
    Just prepared -> do
      liftEffect $ Metrics.logVerbose ("[gopurs] compact preparation: " <> show (Set.size prepared.reusable) <> " modules proven reusable; TAST loaded on demand")
      pure prepared
    Nothing -> do
      frozen <- readFrozenHashes session
      residentResult <- tryResidentSplice mbMem devMode declDce resident frozen session jobs mainModule directives
      case residentResult of
        Just prepared -> pure prepared
        Nothing -> prepareFromFullSources mbMem devMode declDce frozen session jobs mainModule directives

tryResidentSplice
  :: Maybe MemoryTast
  -> Boolean
  -> Maybe DeclDceConfig
  -> Maybe PreparedCache
  -> Maybe (Map String String)
  -> Session
  -> Int
  -> Maybe String
  -> InlineDirectiveMap
  -> Aff (Maybe PreparedCache)
tryResidentSplice mbMem devMode declDce resident frozen session jobs mainModule directives = case resident, frozen of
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
          loaded <- traverse (\(Tuple name _) -> map (Tuple name) <$> Projected.readSource mbMem session sourceHashes name) changed
          case traverse identity loaded of
            Just pairs -> do
              let updatedMap = Map.fromFoldable pairs
              let spliced = map (\mod@(Module m) -> fromMaybe mod (Map.lookup (unwrap m.name) updatedMap)) prev.sourceModules
              let sorted = sortModules spliced
              liftEffect $ Metrics.logVerbose ("[gopurs] resident TAST splice: " <> show (Array.length pairs) <> " changed, " <> show (session.count - Array.length pairs) <> " kept in memory")
              let
                usageCleared = case mbMem of
                  Just mem -> mem.sourceUsageCleared
                  Nothing -> false
              Just <$> prepareLoadedModulesWithUsageForProfile usageCleared devMode declDce (Just sourceHashes) session.input jobs mainModule directives sorted
            Nothing -> pure Nothing
        else pure Nothing
  _, _ -> pure Nothing

prepareFromFullSources
  :: Maybe MemoryTast
  -> Boolean
  -> Maybe DeclDceConfig
  -> Maybe (Map String String)
  -> Session
  -> Int
  -> Maybe String
  -> InlineDirectiveMap
  -> Aff PreparedCache
prepareFromFullSources mbMem devMode declDce frozen session jobs mainModule directives = case mbMem of
  Just mem -> do
    sortedModules <- Metrics.measureVerbose "load TAST + sort" \_ -> do
      fullMap <- mem.loadAll
      pure (sortModules (List.fromFoldable (Map.values fullMap)))
    prepareLoadedModulesWithUsageForProfile mem.sourceUsageCleared devMode declDce (Just mem.hashes) session.input jobs mainModule directives sortedModules
  Nothing -> do
    hasDirect <- liftEffect (BuildCache.hasDirectFrozenInputs session.stage)
    loadedDirect <- case frozen of
      Just sourceHashes | hasDirect -> Metrics.measureVerbose "load TAST + sort" \_ -> do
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
              changedSource <- Projected.readSource mbMem session sourceHashes changedName
              case changedSource of
                Just source -> do
                  currentProof <- liftEffect (Proof.moduleProofWithReads watched source)
                  let previousProofRaw = Array.find (\entry -> entry.name == changedName) old.modules
                  previousProof <- resolvePreviousProof mbMem session watched changedName previousHashes previousProofRaw
                  case previousProof of
                    Just previous | Proof.permitsLiteralEdit bodyReads previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result | validProjection sourceHashes result.projection -> do
                          let
                            preservedProof = currentProof
                              { rawSpecs = previous.rawSpecs
                              , missedSpecs = previous.missedSpecs
                              , liveExternalRefs = previous.liveExternalRefs
                              , postMonoExternalRefs = previous.postMonoExternalRefs
                              , postMonoRootExtRefs = previous.postMonoRootExtRefs
                              }
                          Projected.prepareProjected mbMem devMode session mainModule directives sourceHashes (old { capsule = result.capsule }) current source preservedProof result.projection result.coverage
                        _ -> pure Nothing
                    Just previous | Proof.permitsStructuralEdit watched previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result | validProjection sourceHashes result.projection ->
                          Projected.prepareProjectedStructural mbMem devMode session jobs mainModule directives sourceHashes (old { capsule = result.capsule }) current source previous currentProof result.projection result.coverage
                        _ -> pure Nothing
                    Just previous | Proof.permitsUnimportedStructuralEdit watched previous currentProof -> do
                      projected <- loadProjected
                      case projected of
                        Just result
                          | validProjection sourceHashes result.projection
                              && Projected.isUnimportedModule changedName source mainModule old result.projection ->
                                Projected.prepareProjectedStructural mbMem devMode session jobs mainModule directives sourceHashes (old { capsule = result.capsule }) current source previous currentProof result.projection result.coverage
                        _ -> pure Nothing
                    _ -> pure Nothing
                _ -> pure Nothing
            _ -> pure Nothing
    _, _, _, _ -> pure Nothing

resolvePreviousProof
  :: Maybe MemoryTast
  -> Session
  -> Set.Set String
  -> String
  -> Map String String
  -> Maybe Proof.ModuleProof
  -> Aff (Maybe Proof.ModuleProof)
resolvePreviousProof mbMem session watched changedName previousHashes = case _ of
  Just prev | prev.shape == "" -> case Map.lookup changedName previousHashes of
    Just oldHash ->
      let
        extra =
          { rawSpecs: prev.rawSpecs
          , missedSpecs: prev.missedSpecs
          , liveExternalRefs: prev.liveExternalRefs
          , postMonoExternalRefs: prev.postMonoExternalRefs
          , postMonoRootExtRefs: prev.postMonoRootExtRefs
          }
      in case mbMem of
        Just mem -> do
          mbOld <- mem.loadPrevious changedName oldHash
          case mbOld of
            Just oldSource -> liftEffect (Just <$> Proof.moduleProofFull watched extra oldSource)
            Nothing -> pure Nothing
        Nothing -> liftEffect do
          raw <- BuildCache.readSharedInput session.root oldHash
          if raw == "" || Wire.hash raw /= oldHash then pure Nothing
          else case hush (parseModule raw) of
            Just oldSource@(Module value) | unwrap value.name == changedName ->
              Just <$> Proof.moduleProofFull watched extra oldSource
            _ -> pure Nothing
    Nothing -> pure Nothing
  other -> pure other

-- Hash every private fragment before scheduling its pure decoder. A missing or
-- corrupt fragment takes the existing full preparation path.
validFragmentDigests :: Int -> Array String -> Boolean
validFragmentDigests count digests = Array.length digests == Projection.fragmentCount count
  && Set.size (Set.fromFoldable digests) == Array.length digests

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

-- Call only after successful publication. Content-addressed own-payload files
-- are immutable; replacing the proof is one atomic rename. A failed later build
-- cannot pair this proof with different committed cache objects.
publishPersistent :: Session -> Int -> PreparedCache -> Aff Unit
publishPersistent = publishPersistentWithOptions false

publishPersistentWithOptions :: Boolean -> Session -> Int -> PreparedCache -> Aff Unit
publishPersistentWithOptions eagerProofs session jobs cache = do
  result <- attempt (publishPersistentImpl eagerProofs session jobs cache)
  case result of
    Left _ -> liftEffect $ Metrics.logVerbose "[gopurs] compact preparation publication skipped: cache write unavailable"
    Right _ -> pure unit

publishPersistentImpl :: Boolean -> Session -> Int -> PreparedCache -> Aff Unit
publishPersistentImpl eagerProofs session jobs cache = do
  stamp <- snapshotStamp (session.stage <> "/session.json")
  case stamp of
    Nothing -> pure unit
    Just snapshot -> do
      void $ attempt (FS.mkdir (Projected.directory session.cacheRoot))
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
                text <- hush <$> attempt (FS.readTextFile UTF8 (Projected.payloadPath session.cacheRoot entry.hash))
                pure (map Wire.hash text == Just entry.hash)) (proof.payloads <> proof.projectionDeltas <> map (\hash -> { name: "projection", hash }) proof.projection)
              pure (if valid then Just proof else Nothing)
          _ -> pure Nothing
      { state, readyCache, rebuiltProjection } <- case reusable of
        Just proof -> publishReusableProof session jobs cache snapshot proof
        Nothing -> publishFreshProof eagerProofs session jobs cache snapshot directives previousProof
      withCapsule <- publishCapsule session jobs rebuiltProjection readyCache state
      let payload = stringify (encodeJson withCapsule)
      writeAtomic session.stage (proofPath session.cacheRoot) (stringify (encodeJson { hash: Wire.hash payload, payload }))

publishReusableProof
  :: Session
  -> Int
  -> PreparedCache
  -> String
  -> Proof.State
  -> Aff { state :: Proof.State, readyCache :: PreparedCache, rebuiltProjection :: Boolean }
publishReusableProof session jobs cache snapshot proof = do
  payloads' <-
    if Map.isEmpty cache.updatedPayloads then pure proof.payloads
    else do
      written <- mapPreparationJobs jobs (\(Tuple name values) -> do
        encoded <- liftEffect (Wire.writeV2 (map (map normalizeInstantiation) values))
        let hash = Wire.hash encoded
        writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot hash) encoded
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
        writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot hash) encoded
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
          projReady <- Metrics.measureVerbose "prepare projection fragments" \_ -> do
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
            writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot hash) encoded
            pure hash) (Projection.split projReady)
          pure { projection: fragments, projectionDeltas: [], capsule: Nothing, nextProjection: Just projReady, rebuiltProjection: true }
  pure
    { state: proof { snapshot = snapshot, payloads = payloads', projection = projection', projectionDeltas = deltas', capsule = capsule' }
    , readyCache: cache { metadataProjection = nextProjection }
    , rebuiltProjection
    }

postMonoProofRefs
  :: PreparedCache
  -> Map String (Module Ann)
  -> String
  -> { postExt :: Array String, postRootExt :: Array Proof.LiveDeclsEntry }
postMonoProofRefs cache preparedMap name =
  case cache.postMonoLiveDecls, cache.postMonoEntryRoots, Map.lookup name preparedMap of
    Just postLiveMap, Just postRootMap, Just postMod ->
      let
        postLiveM = fromMaybe Set.empty (Map.lookup name postLiveMap)
        postRootsM = fromMaybe Set.empty (Map.lookup name postRootMap)
        preRootsM = fromMaybe Set.empty (cache.entryRoots >>= Map.lookup name)
        backRootsM = Set.difference postRootsM preRootsM
        entry = PurlogDemand.extractModuleFacts postMod
        postExt = PurlogDemand.externalRefsFromEntry postLiveM entry
        postRootExt =
          if Set.isEmpty backRootsM then []
          else PurlogDemand.rootExternalRefsFromEntry postRootsM entry
      in
        { postExt, postRootExt }
    _, _, _ ->
      { postExt: [], postRootExt: [] }

publishFreshProof
  :: Boolean
  -> Session
  -> Int
  -> PreparedCache
  -> String
  -> String
  -> Maybe Proof.State
  -> Aff { state :: Proof.State, readyCache :: PreparedCache, rebuiltProjection :: Boolean }
publishFreshProof eagerProofs session jobs cache snapshot directives previousProof = do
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
    preparedMap =
      if isNothing cache.postMonoLiveDecls then Map.empty
      else Map.fromFoldable (map (\mod@(Module m) -> Tuple (unwrap m.name) mod) (Array.fromFoldable cache.prepared.modules))
  -- Each proof owns its Wire encoder state. Join in source order before
  -- publishing any object, using the same bounded preparation workers.
  let deferMemoryProofs = session.inputLayout == "memory-v1" && not eagerProofs
  modules <- Metrics.measureVerbose "prepare source proofs" \_ ->
    mapPreparationJobs jobs (\mod@(Module m) ->
      let
        name = unwrap m.name
        curRaw = fromMaybe [] (Map.lookup name cache.mono.rawSpecs)
        curMissed = fromMaybe [] (Map.lookup name cache.mono.missedSpecs)
        curLiveExt = liveExtFor name mod
        postInfo = postMonoProofRefs cache preparedMap name
        extra =
          { rawSpecs: curRaw
          , missedSpecs: curMissed
          , liveExternalRefs: curLiveExt
          , postMonoExternalRefs: postInfo.postExt
          , postMonoRootExtRefs: postInfo.postRootExt
          }
      in case Map.lookup name prevSources, Map.lookup name cache.sourceHashes, Map.lookup name prevModuleProofs of
        Just oldH, Just curH, Just savedProof
          | oldH == curH && savedProof.rawSpecs == curRaw && savedProof.missedSpecs == curMissed
              && savedProof.liveExternalRefs == curLiveExt
              && savedProof.postMonoExternalRefs == postInfo.postExt
              && savedProof.postMonoRootExtRefs == postInfo.postRootExt ->
              if savedProof.shape /= "" || deferMemoryProofs then pure savedProof
              else liftEffect do
                shared <- if eagerProofs then pure false else BuildCache.hasSharedInput session.root curH
                if shared then pure savedProof
                else Proof.moduleProofFull watched extra mod
        _, Just curH, _ -> liftEffect do
          shared <- if eagerProofs then pure false else if deferMemoryProofs then pure true else BuildCache.hasSharedInput session.root curH
          if shared then
            pure
              { name, shape: "", bindings: [], metaHash: "", localMetaHash: "", barrierHash: ""
              , rawSpecs: curRaw, missedSpecs: curMissed, liveExternalRefs: curLiveExt
              , postMonoExternalRefs: postInfo.postExt, postMonoRootExtRefs: postInfo.postRootExt
              }
          else
            Proof.moduleProofFull watched extra mod
        _, _, _ -> liftEffect (Proof.moduleProofFull watched extra mod))
      (Array.fromFoldable cache.sourceModules)
  let
    grouped = foldl
      (\groups (Tuple name values) -> Map.insertWith Map.union (Projected.owner name) (Map.singleton name values) groups)
      Map.empty (Map.toUnfoldable cache.mono.instantiations :: Array _)
  payloads <- Metrics.measureVerbose "prepare specialization payloads" \_ -> mapPreparationJobs jobs (\(Tuple name values) -> do
    encoded <- liftEffect (Wire.writeV2 (map (map normalizeInstantiation) values))
    let hash = Wire.hash encoded
    writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot hash) encoded
    pure { name, hash }) (Map.toUnfoldable grouped :: Array _)
  interfaces <- Metrics.measureVerbose "prepare source interfaces" \_ ->
    if not (Map.isEmpty cache.sourceInterfaces) then pure cache.sourceInterfaces
    else do
      pairs <- mapPreparationJobs jobs (\mod@(Module value) -> liftEffect (Tuple (unwrap value.name) <$> moduleInterface mod)) (Array.fromFoldable cache.sourceModules)
      pure (Map.fromFoldable pairs)
  projection <- Metrics.measureVerbose "prepare projection fragments" \_ -> mapPreparationJobs jobs (\fragment -> do
    encoded <- liftEffect (Wire.writeV2 fragment)
    let hash = Wire.hash encoded
    writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot hash) encoded
    pure hash) (Projection.split
      { modules: map Proof.compactHeader cache.prepared.modules
      , metadata: cache.prepared.metadata
      , interfaces
      , mainModules: selectMainModules Nothing (Array.fromFoldable cache.sourceModules)
      })
  let
    encodedLiveDecls = map DemandCheck.encodeIdentMap cache.liveDecls
    encodedEntryRoots = map DemandCheck.encodeIdentMap cache.entryRoots
    encodedPostMonoLive = map DemandCheck.encodeIdentMap cache.postMonoLiveDecls
    encodedPostMonoRoots = map DemandCheck.encodeIdentMap cache.postMonoEntryRoots
  pure
    { state:
        { schema: proofSchema, context: session.context, directives, snapshot
        , sources: map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable cache.sourceHashes :: Array _)
        , modules, index, payloads, projection, projectionDeltas: [], capsule: Nothing, liveDecls: encodedLiveDecls, entryRoots: encodedEntryRoots, postMonoLiveDecls: encodedPostMonoLive, postMonoEntryRoots: encodedPostMonoRoots, bodyReads: Set.toUnfoldable cache.mono.bodyReads
        }
    , readyCache: cache
    , rebuiltProjection: false
    }

-- Capsule references are committed in the same proof as their complete source
-- fragments. A full oracle preserves an existing capsule; only a compact run
-- with new explicit demands creates one from the verified complete table.
publishCapsule :: Session -> Int -> Boolean -> PreparedCache -> Proof.State -> Aff Proof.State
publishCapsule session jobs rebuiltProjection cache state = case cache.metadataDemandKeys, cache.metadataProjection of
  Just reference, Just projection -> do
    requested <- liftEffect (Ref.read reference)
    let deltaOwners = Set.fromFoldable (map _.name state.projectionDeltas)
    let nonDeltaRequested = if Set.isEmpty deltaOwners then requested else Set.filter (\key -> not (Set.member (Projected.owner key) deltaOwners)) requested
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
        writeAtomicIfMissing session.stage (Projected.payloadPath session.cacheRoot digest) text
        pure digest) encoded
      pure (state { capsule = Just fragments })
  _, _ -> case state.capsule of
    Nothing -> pure state
    Just refs -> do
      objects <- traverse (readObject session.cacheRoot) refs
      pure (if validFragmentDigests session.count refs && Array.all (case _ of
        Just _ -> true
        Nothing -> false) objects then state else state { capsule = Nothing })

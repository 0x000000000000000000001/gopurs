module Gopurs.Cache.Modules
  ( module EmissionExport
  , initialize
  , loadHeaderTexts
  , loadHeaderTextsWithPreload
  , lookupAll
  , lookupHeaders
  , lookupBackend
  , lookupBackendWithReads
  , recordOptimizedExports
  , captureReads
  , report
  , loadReads
  , headerSafeFromReads
  , implementationOwners
  , warmImplementations
  , warmImplementationInputs
  , readCachedBinding
  , readImplementationsSync
  , readImplementations
  , readHeaderDirectives
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Argonaut.Core (Json, stringify)
import Data.Argonaut.Decode (decodeJson)
import Data.Argonaut.Encode (encodeJson)
import Data.Argonaut.Parser (jsonParser)
import Data.Array as Array
import Data.Either (Either(..), hush)
import Data.Foldable (foldM, foldl)
import Data.List (List(..), (:))
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust, maybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (sequence, traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, attempt, forkAff, throwError)
import Effect.Aff.AVar as AVar
import Effect.Class (liftEffect)
import Effect.Exception (error, throwException)
import Effect.Ref as Ref
import Gopurs.Cache.BindingCapsule as BindingCapsule
import Gopurs.Cache.HeaderPreload as HeaderPreload
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Cache.Modules.Emission
  ( Keys
  , Memo
  , ModuleCache
  , Part
  , PostPboEmitSpec
  , emit
  , emitWithWorkerSnapshot
  , emitWithWorkerSnapshotAsync
  , emitWithPostPboAsync
  , prior
  , readBodyEntry
  , readPart
  , readWorkerContribution
  , resolveWorkerSnapshot
  , tryReuseHeaderSafeFast
  , warmWorkerSnapshot
  ) as EmissionExport
import Gopurs.Cache.Modules.Emission
  ( devFilteredImplementations
  , ffiDigestFor
  , ffiMatches
  , keysFor
  , preparedMatches
  , prior
  , readBodyEntry
  , readCachedPart
  , readPart
  , readWorkers
  )
import Gopurs.Cache.Wire as Wire
import Gopurs.Driver.Cache (Session)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Preparation (mapPreparationJobs, runPreparationJobs)
import Gopurs.Driver.Prepare (PreparedModules)
import Gopurs.Host.Metrics as Metrics
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import Node.FS.Sync as Sync
import PureScript.Backend.Optimizer.Analysis (BackendAnalysis)
import PureScript.Backend.Optimizer.Convert (BackendImplementations, BackendModule, ExternLookup(..))
import PureScript.Backend.Optimizer.CoreFn (Ann, Ident(..), Module(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Observation as Observation
import PureScript.Backend.Optimizer.Semantics (EvalRef(..), ExternImpl, InlineDirectiveMap)

initialize :: Int -> Session -> PreparedModules -> Set String -> Ref.Ref (Map String BackendModule) -> Map String String -> Map String String -> Set String -> Aff EmissionExport.ModuleCache
initialize jobs session prepared reusableModules backends ffiDigests priorFfiDigests headerCandidates = do
  candidates <- Metrics.measureVerbose "module index" \_ -> do
    text <- FS.readTextFile UTF8 (session.stage <> "/prior/index.json")
    case hush (jsonParser text) >>= hush <<< decodeJson of
      Just values -> pure (Map.fromFoldable (map (\memo -> Tuple memo.name memo) (values :: Array EmissionExport.Memo)))
      Nothing -> throwError (error "Invalid private module cache index")
  seed <- Metrics.measureVerbose "optimizer seed" \_ -> liftEffect (Wire.hashV2 (Tuple session.context prepared.directives))
  let
    modules = Array.fromFoldable prepared.modules
    sameContext = case Array.head modules of
      Just (Module m) -> map _.optimizerEnvironment (Map.lookup (unwrap m.name) candidates) == Just seed
      Nothing -> false
  -- Source/interface equality does not prove that specializations are equal.
  -- Only identical TAST or an explicit preparation proof can reuse these keys.
  deltaReusable <- Metrics.measureVerbose "module reusable candidates" \_ -> pure $
    if Set.size reusableModules == 0 then Map.empty else Map.filterWithKey (\name _ -> Set.member name reusableModules) candidates
  let reusable = if session.sameTast then candidates else deltaReusable
  let sourceKeys = if prepared.devMode then Just prepared.sourceHashes else Nothing
  fingerprints <- Metrics.measureVerbose "prepared module keys" \_ -> computePreparedFingerprints jobs sourceKeys reusable modules
  let reused = Array.length (Array.filter (\(Module m) -> Map.member (unwrap m.name) reusable) modules)
  liftEffect $ Metrics.logSummary $ "[gopurs] prepared fingerprints: computed=" <> show (Array.length modules - reused) <> ", reused=" <> show reused
  metadata <-
    if Map.isEmpty candidates && jobs > 1 then do
      var <- AVar.empty
      void $ forkAff do
        value <- Metrics.measureVerbose "global metadata key" \_ -> liftEffect do
          let hashable = case prepared.exportedGlobalTypes of
                Just exported -> prepared.metadata { globalTypes = LookupTable.fromMap exported }
                Nothing -> prepared.metadata
          Wire.hashV2 hashable
        AVar.put value var
      pure (AVar.read var)
    else do
      value <- Metrics.measureVerbose "global metadata key" \_ -> do
        let previousMetadata = do
              guard (prepared.metadataUnchanged && sameContext)
              Module first <- Array.head modules
              memo <- Map.lookup (unwrap first.name) candidates
              v <- memo.metadata
              guard (Array.all (\(Module m) -> (Map.lookup (unwrap m.name) candidates >>= _.metadata) == Just v) modules)
              pure v
        case previousMetadata of
          Just v -> do
            liftEffect $ Metrics.logVerbose "[gopurs] global metadata fingerprint: reused"
            pure v
          Nothing -> liftEffect do
            let hashable = case prepared.exportedGlobalTypes of
                  Just exported -> prepared.metadata { globalTypes = LookupTable.fromMap exported }
                  Nothing -> prepared.metadata
            Wire.hashV2 hashable
      pure (pure value)
  keyed <- Metrics.measureVerbose "module prefix keys" \_ -> pure $ foldl add { prefix: seed, keys: Map.empty } fingerprints
  changedPrepared <- Metrics.measureVerbose "module changed keys" \_ -> pure $ Set.fromFoldable (Array.mapMaybe
      (\(Tuple name keys) -> case Map.lookup name candidates of
        Just previous | previous.prepared == keys.prepared && previous.callerDemands == keys.callerDemands -> Nothing
        _ -> Just name)
      (Map.toUnfoldable keyed.keys :: Array (Tuple String EmissionExport.Keys)))
  committedInputsMatch <- Metrics.measureVerbose "module committed inputs" \_ ->
    if Map.isEmpty candidates then pure false
    else do
      metaValue <- metadata
      pure $ Array.all (\(Module m) -> case Map.lookup (unwrap m.name) candidates of
        Just previous -> previous.metadata == Just metaValue && previous.ffiDigest == Just (ffiDigestFor ffiDigests (unwrap m.name))
        Nothing -> false) modules
    -- Complete optimizer keys prove the module and its canonical predecessor
    -- prefix independently of the read-owner closure. In particular, a read
    -- of a future module remains absent when only that future body changes.
    -- Global metadata and all FFI still gate direct emitted-source restoration.
  exactKeySafe <- Metrics.measureVerbose "module exact headers" \_ -> pure $
    if not sameContext || not committedInputsMatch then Set.empty
      else Set.fromFoldable (Array.mapMaybe
        (\(Tuple name keys) -> case Map.lookup name candidates of
          Just previous
            | previous.prepared == keys.prepared
                && previous.callerDemands == keys.callerDemands
                && previous.optimizerEnvironment == keys.optimizerEnvironment -> Just name
          _ -> Nothing)
        (Map.toUnfoldable keyed.keys :: Array (Tuple String EmissionExport.Keys)))
  readProof <- if not sameContext || not committedInputsMatch || Set.isEmpty headerCandidates then pure { safe: Set.empty, owners: Map.empty } else do
    -- Exact contributions are unchanged even when their old read-owner proof
    -- mentions a changed future module. They cannot propagate invalidation.
    -- Build the remaining read graph only for owners still requiring proof.
    let names = Array.filter (\name -> not (Set.member name exactKeySafe)) (map (\(Module m) -> unwrap m.name) modules)
    previousReads <- Metrics.measureVerbose "reads load" \_ -> loadReads (session.stage <> "/prior") names
    let decoded = Array.length (Array.filter (\(Tuple _ value) -> isJust value) (Map.toUnfoldable previousReads :: Array _))
    liftEffect $ Metrics.logVerbose ("[gopurs] reads decoded=" <> show decoded <> "/" <> show (Array.length names))
    safe <- Metrics.measureVerbose "module read closure" \_ -> pure $ headerSafeFromReads changedPrepared previousReads (Set.fromFoldable names)
    selected <- Metrics.measureVerbose "module read intersection" \_ -> pure $ Set.intersection headerCandidates safe
    pure { safe: selected, owners: previousReads }
  headerSafe <- Metrics.measureVerbose "module header union" \_ -> pure $ Set.union exactKeySafe readProof.safe
  -- These committed read owners are scheduling hints, never reuse evidence.
  -- Header hits need no lookup; only uncertain modules benefit from waiting
  -- for their prior dependencies before validating the current canonical snapshot.
  let schedulingReads = Map.mapMaybeWithKey (\name owners ->
        if Set.member name headerSafe then Nothing else owners) readProof.owners
  invalidations <- liftEffect (Ref.new Map.empty)
  restored <- liftEffect (Ref.new 0)
  reads <- liftEffect (Ref.new Map.empty)
  restoredPBO <- liftEffect (Ref.new Set.empty)
  priorImplementations <- liftEffect (Ref.new Map.empty)
  priorCapsules <- liftEffect (Ref.new Map.empty)
  capsuleHits <- liftEffect (Ref.new 0)
  capsuleCreated <- liftEffect (Ref.new 0)
  let implementationAnchors = Map.mapMaybe (\memo -> do
        part <- Array.index memo.parts 1
        guard (part.codec == "pbo/implementations-v1")
        pure part.object.sha256) candidates
  priorWorkers <- liftEffect (Ref.new Map.empty)
  currentDigests <- liftEffect (Ref.new Map.empty)
  priorDigests <- liftEffect (Ref.new Map.empty)
  reusedMemos <- liftEffect (Ref.new Map.empty)
  cleanWorkers <- liftEffect (Ref.new Set.empty)
  unchangedPboExports <- liftEffect (Ref.new Set.empty)
  stubbedDynamic <- liftEffect (Ref.new Set.empty)
  preEncodedExports <- liftEffect (Ref.new Map.empty)
  pure { session, candidates, keys: keyed.keys, metadata, metadataDemands: prepared.metadataDemands, invalidations, restored, sameContext, reads, restoredPBO, priorImplementations, implementationAnchors, priorCapsules, capsuleHits, capsuleCreated, priorWorkers, currentDigests, priorDigests, backends, ffiDigests, priorFfiDigests, headerSafe, schedulingReads, lazyContributions: false, priorHeaderDirectives: Map.empty, priorPartTexts: Map.empty, reused: reusedMemos, cleanWorkers, changedPrepared, unchangedPboExports, stubbedDynamic, preEncodedExports, devMode: prepared.devMode }
  where
  add acc (Tuple name preparedKey) =
    let
      keys =
        { prepared: preparedKey
        , optimizerEnvironment: acc.prefix
        , callerDemands: Wire.hash ("specialized-module-v1/" <> preparedKey)
        }
    in
      { prefix: Wire.hash (acc.prefix <> "/" <> preparedKey)
      , keys: Map.insert name keys acc.keys
      }

mapJobs :: forall a b. Int -> (a -> Aff b) -> Array a -> Aff (Array b)
mapJobs = mapPreparationJobs

preparedFingerprintFast :: Maybe (Map String String) -> Map String EmissionExport.Memo -> Module Ann -> Maybe (Tuple String String)
preparedFingerprintFast sourceKeys reusable (Module m) = case Map.lookup (unwrap m.name) reusable of
  Just previous -> Just (Tuple (unwrap m.name) previous.prepared)
  Nothing -> map (Tuple (unwrap m.name)) (sourceKeys >>= Map.lookup (unwrap m.name))

computePreparedFingerprints :: Int -> Maybe (Map String String) -> Map String EmissionExport.Memo -> Array (Module Ann) -> Aff (Array (Tuple String String))
computePreparedFingerprints jobs sourceKeys reusable modules =
  let
    resolved = map (\mod -> Tuple mod (preparedFingerprintFast sourceKeys reusable mod)) modules
    missing = Array.mapMaybe (\(Tuple mod mb) -> case mb of
      Nothing -> Just mod
      Just _ -> Nothing) resolved
  in
    if Array.null missing then
      pure (Array.mapMaybe (\(Tuple _ mb) -> mb) resolved)
    else do
      computed <- mapJobs jobs (preparedFingerprint sourceKeys reusable) missing
      let computedMap = Map.fromFoldable computed
      pure (Array.mapMaybe (\(Tuple (Module m) mb) -> case mb of
        Just pair -> Just pair
        Nothing -> map (Tuple (unwrap m.name)) (Map.lookup (unwrap m.name) computedMap)) resolved)

-- Release hashes the actual specialized module, including embedded static
-- arguments. Dev has no cross-module specialization, so the already-computed
-- TAST hash identifies the prepared module without another Wire traversal.
preparedFingerprint :: Maybe (Map String String) -> Map String EmissionExport.Memo -> Module Ann -> Aff (Tuple String String)
preparedFingerprint sourceKeys reusable mod@(Module m) = case Map.lookup (unwrap m.name) reusable of
  Just previous -> pure (Tuple (unwrap m.name) previous.prepared)
  Nothing -> case sourceKeys >>= Map.lookup (unwrap m.name) of
    Just digest -> pure (Tuple (unwrap m.name) digest)
    Nothing -> Tuple (unwrap m.name) <$> liftEffect (Wire.hashV2 mod)

-- When every complete optimizer key matches, no conversion reads the saved
-- implementations/directives. Validate only the business data consumed by the
-- emitter; the verified contribution bytes are copied unchanged at publication.
-- Any missing key or invalid body/worker falls back to the ordinary PBO builder,
-- which decodes contributions before making them visible to another module.
lookupAll :: Int -> EmissionExport.ModuleCache -> List (Module Ann) -> Aff (Maybe (Array BackendModule))
lookupAll jobs cache modules = do
  let ordered = Array.fromFoldable modules
  let matches (Module m) = case Map.lookup (unwrap m.name) cache.keys of
        Just keys -> invalidationReason cache (unwrap m.name) keys == ""
        Nothing -> false
  if Array.all matches ordered then sequence <$> mapJobs jobs (lookupHeader cache) ordered
  else pure Nothing

-- Decode only independently proven headers. The builder restores these at its
-- canonical publication front; this private map does not expose contributions.
-- An invalid business codec remains an ordinary miss, including the existing
-- placeholder check and full fallback when that module is attempted.
lookupHeaders :: Int -> EmissionExport.ModuleCache -> List (Module Ann) -> Aff (Map String BackendModule)
lookupHeaders jobs cache modules
  | not cache.lazyContributions = pure Map.empty
  | otherwise = do
      let selected = Array.filter (\(Module m) -> Set.member (unwrap m.name) cache.headerSafe) (Array.fromFoldable modules)
      let
        trySync mod@(Module m) =
          let name = unwrap m.name
          in case Map.lookup name cache.keys, Map.lookup name cache.priorHeaderDirectives of
            Just keys, Just dirs
              | ffiMatches cache name && preparedMatches cache name keys ->
                  let
                    owned = Array.all (case _ of
                      EvalExtern (Qualified mn _) -> mn == Just m.name
                      _ -> false) (Map.keys dirs # Array.fromFoldable)
                  in
                    if owned then Just (mkHeaderStub mod Map.empty dirs) else Nothing
            _, _ -> Nothing
        partitioned = map (\entry@(Module m) -> Tuple entry (Tuple (unwrap m.name) (trySync entry))) selected
        syncEntries = Array.mapMaybe (\(Tuple _ (Tuple name mb)) -> map (Tuple name) mb) partitioned
        slowModules = Array.mapMaybe (\(Tuple entry (Tuple _ mb)) -> case mb of
          Nothing -> Just entry
          Just _ -> Nothing) partitioned
      unless (Array.null syncEntries) $ liftEffect do
        let syncNames = map (\(Tuple name _) -> name) syncEntries
        Ref.modify_ (\s -> foldl (flip Set.insert) s syncNames) cache.restoredPBO
        Ref.modify_ (\m -> foldl (flip Map.delete) m syncNames) cache.invalidations
      slowEntries <-
        if Array.null slowModules then pure []
        else do
          decoded <- mapJobs jobs (lookupHeader cache) slowModules
          pure $ Array.mapMaybe identity $ Array.zipWith
            (\(Module m) backend -> Tuple (unwrap m.name) <$> backend) slowModules decoded
      pure $ Map.fromFoldable (syncEntries <> slowEntries)

mkHeaderStub :: Module Ann -> BackendImplementations -> InlineDirectiveMap -> BackendModule
mkHeaderStub (Module m) impls dirs =
  { name: m.name
  , comments: []
  , imports: Set.empty
  , dataTypes: Map.empty
  , bindings: []
  , exports: Set.empty
  , reExports: Set.empty
  , dataDecls: []
  , classDecls: []
  , foreign: m.foreign
  , implementations: impls
  , directives: dirs
  }

loadOwnedHeaderStub :: EmissionExport.ModuleCache -> Module Ann -> Aff (Maybe BackendModule)
loadOwnedHeaderStub cache mod@(Module m) = do
  let name = unwrap m.name
  implementations <- if cache.lazyContributions then pure (Just Map.empty) else readImplementations cache name
  directives <- readHeaderDirectives cache name
  workers <- if cache.lazyContributions then pure (Just Map.empty) else readWorkers cache name
  pure case implementations, directives, workers of
    Just impls, Just dirs, Just _
      | Array.all (\(Qualified mn _) -> mn == Just m.name) (Map.keys impls # Array.fromFoldable)
          && Array.all (case _ of
            EvalExtern (Qualified mn _) -> mn == Just m.name
            _ -> false) (Map.keys dirs # Array.fromFoldable) ->
          Just (mkHeaderStub mod impls dirs)
    _, _, _ -> Nothing

invalidationReason :: EmissionExport.ModuleCache -> String -> EmissionExport.Keys -> String
invalidationReason cache name keys = case Map.lookup name cache.candidates of
  Nothing -> "no-entry"
  Just old | old.prepared /= keys.prepared || old.callerDemands /= keys.callerDemands -> "prepared-or-callers"
  Just old | old.optimizerEnvironment /= keys.optimizerEnvironment -> "optimizer-prefix"
  _ -> ""

-- A cached module only needs its implementations, directives and a header.
-- The whole back-end body is not consumed by the emitter: files and workers
-- are restored by hash from the private cache. This avoids decoding megabytes
-- per unchanged module in a one-shot process.
lookupHeader :: EmissionExport.ModuleCache -> Module Ann -> Aff (Maybe BackendModule)
lookupHeader cache mod@(Module m) = do
  let name = unwrap m.name
  keys <- keysFor cache name
  let sameFfi = ffiMatches cache name
  if not sameFfi || not (preparedMatches cache name keys) || not (Set.member name cache.headerSafe) then pure Nothing
  else do
    mbStub <- loadOwnedHeaderStub cache mod
    case mbStub of
      Nothing -> pure Nothing
      Just stub -> do
        liftEffect do
          Ref.modify_ (Set.insert name) cache.restoredPBO
          Ref.modify_ (Map.delete name) cache.invalidations
        pure (Just stub)

lookupBackend :: EmissionExport.ModuleCache -> Module Ann -> Aff (Maybe BackendModule)
lookupBackend cache mod = lookupBackendIn cache mod Nothing

lookupBackendWithReads :: EmissionExport.ModuleCache -> Module Ann -> Observation.View -> Aff (Maybe BackendModule)
lookupBackendWithReads cache mod view = lookupBackendIn cache mod (Just view)

captureReads :: EmissionExport.ModuleCache -> Module Ann -> Observation.Reads -> Aff Unit
captureReads cache (Module m) reads = liftEffect (Ref.modify_ (Map.insert (unwrap m.name) reads) cache.reads)

-- Pre-encode 1.json & 2.json right after an incremental module finishes PBO.
-- When both digests match the prior build, downstream readers whose read-owners
-- are all headerSafe or unchangedPboExports can skip decoding 0.json completely.
recordOptimizedExports :: EmissionExport.ModuleCache -> String -> BackendModule -> Effect Unit
recordOptimizedExports cache name backend = case Map.lookup name cache.candidates of
  Nothing -> pure unit
  Just old -> do
    implText <- Wire.writeV2 (devFilteredImplementations cache.devMode backend)
    dirText <- Wire.writeV2 backend.directives
    let
      implHash = Wire.hash implText
      dirHash = Wire.hash dirText
    Ref.modify_ (Map.insert name { implText, implHash, dirText, dirHash }) cache.preEncodedExports
    case Array.index old.parts 1, Array.index old.parts 2 of
      Just p1, Just p2 | p1.object.sha256 == implHash && p2.object.sha256 == dirHash ->
        Ref.modify_ (Set.insert name) cache.unchangedPboExports
      _, _ -> pure unit

lookupHeaderForce :: EmissionExport.ModuleCache -> Module Ann -> Aff (Maybe BackendModule)
lookupHeaderForce cache mod@(Module m) = do
  let name = unwrap m.name
  mbStub <- loadOwnedHeaderStub cache mod
  case mbStub of
    Nothing -> pure Nothing
    Just stub -> do
      liftEffect do
        Ref.modify_ (Set.insert name) cache.restoredPBO
        Ref.modify_ (Set.insert name) cache.unchangedPboExports
        Ref.modify_ (Set.insert name) cache.stubbedDynamic
        Ref.modify_ (Map.delete name) cache.invalidations
      pure (Just stub)

lookupBackendIn :: EmissionExport.ModuleCache -> Module Ann -> Maybe Observation.View -> Aff (Maybe BackendModule)
lookupBackendIn cache coreFnModule@(Module m) view = do
  let name = unwrap m.name
  keys <- keysFor cache name
  let reason = invalidationReason cache name keys
  let sameFfi = ffiMatches cache name
  -- The resident map may contain a header stub from an earlier fast restore.
  -- Without today's header proof, decode the complete cached body instead.
  if sameFfi && Set.member name cache.headerSafe && (reason == "" || reason == "optimizer-prefix") then do
    previous <- liftEffect (Map.lookup name <$> Ref.read cache.backends)
    case previous of
      Just backend -> do
        liftEffect do
          Ref.modify_ (Set.insert name) cache.restoredPBO
          Ref.modify_ (Map.delete name) cache.invalidations
        pure (Just backend)
      Nothing -> lookupHeader cache coreFnModule
  else if sameFfi && cache.sameContext && reason == "optimizer-prefix" && preparedMatches cache name keys then do
    unchanged <- liftEffect (Ref.read cache.unchangedPboExports)
    let
      allOwnersUnchanged = case Map.lookup name cache.schedulingReads of
        Just owners -> Array.all (\o -> o == name || Set.member o cache.headerSafe || Set.member o unchanged) owners
        Nothing -> false
    if allOwnersUnchanged then do
      mbStub <- lookupHeaderForce cache coreFnModule
      case mbStub of
        Just stub -> pure (Just stub)
        Nothing -> lookupBackendFromDisk cache coreFnModule view
    else lookupBackendFromDisk cache coreFnModule view
  else lookupBackendFromDisk cache coreFnModule view

lookupBackendFromDisk :: EmissionExport.ModuleCache -> Module Ann -> Maybe Observation.View -> Aff (Maybe BackendModule)
lookupBackendFromDisk cache coreFnModule@(Module m) view = do
  let name = unwrap m.name
  keys <- keysFor cache name
  let reason = invalidationReason cache name keys
  if reason /= "" && not (reason == "optimizer-prefix" && cache.sameContext && isJust view) then do
    liftEffect (Ref.modify_ (Map.insert name reason) cache.invalidations)
    pure Nothing
  else do
    entry <- readBodyEntry cache coreFnModule
    accepted <- case entry of
      Nothing -> pure false
      Just _ | reason == "" -> pure true
      Just saved -> case view, saved.reads of
        Just inputs, Just reads -> validateReads cache inputs reads
        _, _ -> pure false
    implementations <-
      if not accepted then pure Nothing
      else if cache.lazyContributions then pure (Just Map.empty)
      else readImplementations cache name
    directives <- readHeaderDirectives cache name
    let
      decoded = do
        guard accepted
        mod <- map _.body entry
        impls <- implementations
        dirs <- directives
        guard (Array.all (\(Qualified mn _) -> mn == Just m.name) (Map.keys impls # Array.fromFoldable))
        guard (Array.all (case _ of
          EvalExtern (Qualified mn _) -> mn == Just m.name
          _ -> false) (Map.keys dirs # Array.fromFoldable))
        pure (mod { implementations = impls, directives = dirs })
    case decoded of
      Nothing -> liftEffect (Ref.modify_ (Map.insert name (if isJust entry && not accepted then "optimizer-reads" else "business-codec")) cache.invalidations)
      Just _ -> liftEffect do
        Ref.modify_ (Set.insert name) cache.restoredPBO
        Ref.modify_ (Map.delete name) cache.invalidations
    pure decoded

readImplementations :: EmissionExport.ModuleCache -> String -> Aff (Maybe BackendImplementations)
readImplementations cache name | cache.lazyContributions && Map.member name cache.candidates =
  Just <$> liftEffect (readImplementationsSync cache name)
readImplementations cache name = do
  previous <- liftEffect (Ref.read cache.priorImplementations)
  case Map.lookup name previous of
    Just value -> pure value
    Nothing -> do
      value <- if Map.member name cache.candidates then readPart (prior cache name <> "1.json") else pure Nothing
      liftEffect (Ref.modify_ (Map.insert name value) cache.priorImplementations)
      pure value

-- Read verified small objects directly from the pinned private manifest.
-- Their decoding and canonical visibility still happen at the usual points.
loadHeaderTexts :: EmissionExport.ModuleCache -> Aff EmissionExport.ModuleCache
loadHeaderTexts = loadHeaderTextsWithPreload Nothing

loadHeaderTextsWithPreload :: Maybe HeaderPreload.Reservoir -> EmissionExport.ModuleCache -> Aff EmissionExport.ModuleCache
loadHeaderTextsWithPreload pending cache
  | not cache.lazyContributions || Set.isEmpty cache.headerSafe = pure cache
  | otherwise =
      let
        preloadOwners =
          Set.union cache.headerSafe
            (Set.filter (\n -> Map.member n cache.candidates) (Set.fromFoldable (Map.keys cache.schedulingReads)))
      in
        case pending >>= HeaderPreload.select cache.session preloadOwners of
          Just headers ->
            pure (cache { priorHeaderDirectives = headers })
          Nothing -> do
            contributions <- Cache.readParts cache.session (Set.toUnfoldable cache.headerSafe) [ "2" ]
            texts <- foldM add Map.empty contributions
            unless (Array.length contributions == Set.size cache.headerSafe) $
              throwError (error "incremental cache: incomplete header contributions")
            pure (cache { priorPartTexts = texts })
  where
  add texts entry = do
    let parts = fromMaybe Map.empty (Map.lookup entry.name texts)
    unless (Set.member entry.name cache.headerSafe && entry.part == "2" && not (Map.member entry.part parts)) $
      throwError (error "incremental cache: unexpected header contribution")
    pure (Map.insert entry.name (Map.insert entry.part entry.text parts) texts)

readHeaderDirectives :: EmissionExport.ModuleCache -> String -> Aff (Maybe InlineDirectiveMap)
readHeaderDirectives cache name = case Map.lookup name cache.priorHeaderDirectives of
  Just value -> pure (Just value)
  Nothing -> readCachedPart cache name "2"

-- Observations are hints for private decoding, never evidence of visibility.
-- Only prior, unchanged owners can help this confirmed conversion miss.
implementationOwners :: EmissionExport.ModuleCache -> Map String Int -> String -> Array String
implementationOwners cache ranks reader = case Map.lookup reader ranks of
  Nothing -> []
  Just rank -> Set.toUnfoldable $ Set.fromFoldable $ Array.filter
    (\owner -> Set.member owner cache.headerSafe && case Map.lookup owner ranks of
      Just ownerRank -> ownerRank < rank
      Nothing -> false)
    (fromMaybe [] (Map.lookup reader cache.schedulingReads))

decodeImplementations :: String -> String -> Maybe BackendImplementations
decodeImplementations name text = do
  value <- Wire.read text
  guard (Array.all (\(Qualified owner _) -> map unwrap owner == Just name) (Map.keys value # Array.fromFoldable))
  pure value

-- Run only after a conversion miss. Validate and read every immutable object
-- before the pure parallel tasks, then join and validate the entire batch
-- before adding anything to the private memo. The builder still controls rank
-- and finality; this never publishes an optimizer contribution.
warmImplementations :: Int -> EmissionExport.ModuleCache -> Map String Int -> String -> Aff Unit
warmImplementations = warmImplementationOwners Set.empty

-- A capsule is a private hint for this confirmed miss. Uncovered new reads
-- still reach the complete owner loader after the builder's visibility guards.
warmImplementationInputs :: Int -> EmissionExport.ModuleCache -> Map String Int -> String -> Aff Unit
warmImplementationInputs jobs cache ranks reader = do
  capsule <- loadBindingCapsule cache reader
  warmImplementationOwners (maybe Set.empty (Map.keys <<< _.anchors) capsule) jobs cache ranks reader

loadBindingCapsule :: EmissionExport.ModuleCache -> String -> Aff (Maybe BindingCapsule.Capsule)
loadBindingCapsule cache reader
  | not cache.lazyContributions || not cache.sameContext = pure Nothing
  | otherwise = do
      previous <- liftEffect (Map.lookup reader <$> Ref.read cache.priorCapsules)
      case previous of
        Just value -> pure value
        Nothing -> do
          value <- case Map.lookup reader cache.candidates >>= _.capsule of
            Just part | part.codec == BindingCapsule.codec -> Metrics.measureVerbose "PBO binding capsule" \_ -> do
              text <- Cache.readCapsule cache.session reader
              pure (text >>= BindingCapsule.decode cache.session.context reader cache.implementationAnchors)
            _ -> pure Nothing
          liftEffect (Ref.modify_ (Map.insert reader value) cache.priorCapsules)
          pure value

warmImplementationOwners :: Set String -> Int -> EmissionExport.ModuleCache -> Map String Int -> String -> Aff Unit
warmImplementationOwners covered jobs cache ranks reader
  | not cache.lazyContributions = pure unit
  | otherwise = do
      previous <- liftEffect (Ref.read cache.priorImplementations)
      let owners = Array.filter (\owner -> not (Set.member owner covered) && case Map.lookup owner previous of
            Just (Just _) -> false
            _ -> true) (implementationOwners cache ranks reader)
      unless (Array.null owners) $ Metrics.measureVerbose "PBO implementation warm" \_ -> do
        Cache.materialize cache.session owners [ "1" ]
        encoded <- attempt $ traverse (\name -> Tuple name <$> FS.readTextFile UTF8 (prior cache name <> "1.json")) owners
        texts <- case encoded of
          Left _ -> throwError (error "incremental cache: unreadable warm implementation contribution")
          Right texts -> pure texts
        decoded <- runPreparationJobs jobs (map (\(Tuple name text) _ -> Tuple name (decodeImplementations name text)) texts)
        complete <- traverse (\(Tuple name value) -> case value of
          Nothing -> throwError (error ("incremental cache: invalid implementation contribution: " <> name))
          Just implementations -> pure (Tuple name (Just implementations))) decoded
        let additions = Map.fromFoldable complete
        liftEffect (Ref.modify_ (\current -> Map.union current additions) cache.priorImplementations)
        liftEffect $ Metrics.logVerbose ("[gopurs] warmed implementation owners: " <> show (Array.length owners))

-- The builder calls this only for a finalized reused owner. Complete maps win;
-- a capsule miss never stands for absence. Fresh contributions bypass it.
readCachedBinding :: EmissionExport.ModuleCache -> String -> String -> String -> Effect (Maybe (Maybe (Tuple BackendAnalysis ExternImpl)))
readCachedBinding cache reader owner ident = do
  let key = Qualified (Just (ModuleName owner)) (Ident ident)
  previous <- Ref.read cache.priorImplementations
  case Map.lookup owner previous of
    Just (Just implementations) -> pure (Just (Map.lookup key implementations))
    _ | Set.member owner cache.headerSafe -> do
      capsule <- map (\entries -> Map.lookup reader entries >>= identity) (Ref.read cache.priorCapsules)
      let covered = capsule >>= BindingCapsule.lookup key
      when (isJust covered) (Ref.modify_ (_ + 1) cache.capsuleHits)
      pure covered
    _ -> pure Nothing

-- Called only after the builder's rank/finality checks. These immutable bytes
-- belong to this session's committed manifest; never consult a public mirror.
readImplementationsSync :: EmissionExport.ModuleCache -> String -> Effect BackendImplementations
readImplementationsSync cache name = do
  previous <- Ref.read cache.priorImplementations
  case Map.lookup name previous of
    Just (Just value) -> pure value
    _ -> do
      Cache.materializeSync cache.session [ name ] [ "1" ]
      text <- Sync.readTextFile UTF8 (prior cache name <> "1.json")
      case decodeImplementations name text of
        Just value -> do
          Ref.modify_ (Map.insert name (Just value)) cache.priorImplementations
          pure value
        _ -> throwException (error ("incremental cache: invalid implementation contribution: " <> name))

implementationDigest :: Ref.Ref (Map (Qualified Ident) String) -> Qualified Ident -> Tuple BackendAnalysis ExternImpl -> Aff String
implementationDigest memo name value = liftEffect do
  entries <- Ref.read memo
  case Map.lookup name entries of
    Just digest -> pure digest
    Nothing -> do
      digest <- Wire.hashV2 value
      Ref.modify_ (Map.insert name digest) memo
      pure digest

validateReads :: EmissionExport.ModuleCache -> Observation.View -> Observation.Reads -> Aff Boolean
validateReads cache view reads = do
  implementations <- foldM (\ok entry -> if ok then implementation entry else pure false) true
    (Map.toUnfoldable reads.implementations :: Array _)
  let
    directives = Array.all (\(Tuple name expected) -> view.directive name == expected)
      (Map.toUnfoldable reads.directives :: Array _)
  -- Force the pure directive lookups before reading their pending dependency
  -- state. A pending predecessor is never equivalent to an absent declaration.
  if not implementations || not directives then pure false
  else not <$> liftEffect view.pending
  where
  implementation (Tuple name@(Qualified (Just owner) (Ident ident)) present) = do
    restored <- liftEffect (Ref.read cache.restoredPBO)
    -- A saved positive read belongs to the same immutable contribution when
    -- its owner was restored and is visible in this attempt's snapshot. Avoid
    -- decoding that contribution just to prove its value unchanged. Absences
    -- still need a lookup: the old read may have hidden a future owner.
    if present && Set.member (unwrap owner) restored && view.availableOwner (unwrap owner) then pure true
    else case view.implementation (unwrap owner) ident of
      ExternPending -> pure false
      ExternMissing -> pure (not present)
      ExternFound _ | not present -> pure false
      ExternFound current -> do
        if Set.member (unwrap owner) restored then pure true
        else do
          previous <- readImplementations cache (unwrap owner)
          case previous >>= Map.lookup name of
            Nothing -> pure false
            Just expected -> do
              before <- implementationDigest cache.priorDigests name expected
              after <- implementationDigest cache.currentDigests name current
              pure (before == after)
  implementation _ = pure false

-- Read only the hash-verified objects frozen from the committed module
-- manifest. The public reads-v1 mirror may belong to a different publication.
loadReads :: String -> Array String -> Aff (Map String (Maybe (Array String)))
loadReads directory names = do
  let grouped = directory <> "/owners.json"
  content <- attempt (FS.readTextFile UTF8 grouped)
  case content of
    Left _ -> do
      exists <- liftEffect (Sync.exists grouped)
      if exists then throwError (error "incremental cache: unreadable read-owner index")
      else Map.fromFoldable <$> traverse read names
    Right text -> case hush (jsonParser text) >>= hush <<< decodeJson of
      Nothing -> throwError (error "incremental cache: invalid read-owner index")
      Just entries -> do
        decoded <- foldM add Map.empty (entries :: Array { name :: String, text :: Json })
        pure (Map.fromFoldable (map (\name -> Tuple name (fromMaybe Nothing (Map.lookup name decoded))) names))
  where
  owners = Array.filter (_ /= "") <<< String.split (Pattern "\n")
  add acc entry = do
    when (entry.name == "" || Map.member entry.name acc) $
      throwError (error "incremental cache: duplicate or empty read-owner name")
    -- Decode the required JSON field separately: null is unknown, whereas an
    -- empty string is a known empty proof. An omitted field is invalid above.
    case hush (decodeJson entry.text) :: Maybe (Maybe String) of
      Nothing -> throwError (error "incremental cache: invalid read-owner text")
      Just text -> pure (Map.insert entry.name (map owners text) acc)
  read name = do
    text <- attempt (FS.readTextFile UTF8 (directory <> "/" <> name <> "/reads.json"))
    pure (Tuple name (case text of
      Left _ -> Nothing
      Right value -> Just (owners value)))

headerSafeFromReads :: Set String -> Map String (Maybe (Array String)) -> Set String -> Set String
headerSafeFromReads changed reads names =
  let
    providers (Tuple name value) = case value of
      Nothing -> []
      Just owners -> map (\owner -> Tuple owner (Set.singleton name)) owners
    reverse = Map.fromFoldableWith Set.union (Array.concatMap providers (Map.toUnfoldable reads :: Array (Tuple String (Maybe (Array String)))))
    missing = Set.filter (\name -> case Map.lookup name reads of
      Just (Just _) -> false
      _ -> true) names
    initial = Set.union changed missing
    dependents = go (Set.toUnfoldable initial :: List String) initial
    -- Mark on enqueue: each owner enters the list once and each reverse edge
    -- is examined once. Rebuilding the pending Set on every pop was quadratic.
    go Nil seen = seen
    go (name : pending) seen =
      let
        next = fromMaybe Set.empty (Map.lookup name reverse)
        queued = foldl
          (\acc reader -> if Set.member reader acc.seen then acc
            else { pending: reader : acc.pending, seen: Set.insert reader acc.seen })
          { pending, seen } next
      in go queued.pending queued.seen
  in
    Set.difference names dependents

-- Keep the flat mirror for diagnostics and older tooling. Reuse reads only
-- the committed, hash-verified objects frozen under the private prior tree.
report :: EmissionExport.ModuleCache -> Int -> Int -> Aff Unit
report cache total optimized = do
  invalidations <- liftEffect (Ref.read cache.invalidations)
  restored <- liftEffect (Ref.read cache.restored)
  let reasons = Map.fromFoldableWith (+) (map (\reason -> Tuple reason 1) (Array.fromFoldable (Map.values invalidations)))
  liftEffect $ Metrics.logSummary $
    "[gopurs] module cache: optimized=" <> show optimized <> ", reused=" <> show (total - optimized)
      <> ", emitted=" <> show (total - restored) <> ", restored=" <> show restored
      <> "; invalidations=" <> stringify (encodeJson (Map.toUnfoldable reasons :: Array (Tuple String Int)))

module Gopurs.Cache.Modules.Emission
  ( Part
  , Keys
  , Memo
  , ModuleCache
  , CachedBackend
  , PostPboEmitSpec
  , keysFor
  , prior
  , readPart
  , readCachedPart
  , preparedMatches
  , ffiDigestFor
  , ffiMatches
  , devFilteredImplementations
  , readBodyEntry
  , readWorkers
  , warmWorkerSnapshot
  , readWorkerContribution
  , resolveWorkerSnapshot
  , tryReuseHeaderSafeFast
  , emit
  , emitWithWorkerSnapshot
  , emitWithWorkerSnapshotAsync
  , emitWithPostPboAsync
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Argonaut.Core (stringify)
import Data.Argonaut.Encode (encodeJson)
import Data.Array as Array
import Data.Either (Either(..), hush)
import Data.Foldable (foldl, foldM, for_)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (sequence, traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, attempt, throwError)
import Effect.Class (liftEffect)
import Effect.Exception (error)
import Effect.Ref as Ref
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Ast.GoAst (GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Cache.BindingCapsule as BindingCapsule
import Gopurs.Cache.BuildCache as BuildCache
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Cache.Wire as Wire
import Gopurs.Codegen.CodeGen as CodeGen
import Gopurs.Codegen.CodegenState (CodegenMetadata, FunctionInfo)
import Gopurs.Codegen.ExprContext (ModuleFunctions)
import Gopurs.Driver.Cache (FrozenFFI, Session)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Output as Output
import Gopurs.Driver.Preparation (runPreparationJobs)
import Gopurs.Opt.Fusion.ClosedIndexedFolds as ClosedIndexedFolds
import Gopurs.Opt.Fusion.CodePointFold as CodePointFold
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import PureScript.Backend.Optimizer.Convert (BackendImplementations, BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ann, Ident, Module(..), Qualified(..))
import PureScript.Backend.Optimizer.Observation as Observation
import PureScript.Backend.Optimizer.Semantics (EvalRef(..), InlineAccessor(..), InlineDirective(..), InlineDirectiveMap)

type Part = { codec :: String, object :: { sha256 :: String, bytes :: Number } }

type Keys = { prepared :: String, optimizerEnvironment :: String, callerDemands :: String }

type Memo =
  { name :: String, prepared :: String, optimizerEnvironment :: String
  , callerDemands :: String, emitterEnvironment :: String, parts :: Array Part
  , metadata :: Maybe String, ffiDigest :: Maybe String
  , capsule :: Maybe Part
  }

type ModuleCache =
  { session :: Session
  , candidates :: Map String Memo
  , keys :: Map String Keys
  , metadata :: Aff String
  , metadataDemands :: Maybe (Set String -> Effect Unit)
  , invalidations :: Ref.Ref (Map String String)
  , restored :: Ref.Ref Int
  , sameContext :: Boolean
  , reads :: Ref.Ref (Map String Observation.Reads)
  , restoredPBO :: Ref.Ref (Set String)
  , priorImplementations :: Ref.Ref (Map String (Maybe BackendImplementations))
  , implementationAnchors :: Map String String
  , priorCapsules :: Ref.Ref (Map String (Maybe BindingCapsule.Capsule))
  , capsuleHits :: Ref.Ref Int
  , capsuleCreated :: Ref.Ref Int
  , priorWorkers :: Ref.Ref (Map String (Maybe ModuleFunctions))
  , currentDigests :: Ref.Ref (Map (Qualified Ident) String)
  , priorDigests :: Ref.Ref (Map (Qualified Ident) String)
  , backends :: Ref.Ref (Map String BackendModule)
  , ffiDigests :: Map String String
  , priorFfiDigests :: Map String String
  , headerSafe :: Set String
  , schedulingReads :: Map String (Array String)
  , lazyContributions :: Boolean
  , priorHeaderDirectives :: Map String InlineDirectiveMap
  , priorPartTexts :: Map String (Map String String)
  , reused :: Ref.Ref (Map String Cache.ReusedMemo)
  , cleanWorkers :: Ref.Ref (Set String)
  , changedPrepared :: Set String
  , unchangedPboExports :: Ref.Ref (Set String)
  , stubbedDynamic :: Ref.Ref (Set String)
  , preEncodedExports :: Ref.Ref (Map String { implText :: String, implHash :: String, dirText :: String, dirHash :: String })
  , devMode :: Boolean
  }

-- Versioned backend-v2 envelope: keep one durable object for the body and the
-- reads which justify reuse when the conservative prepared prefix has changed.
type CachedBackend = { body :: BackendModule, reads :: Maybe Observation.Reads }

type PostPboEmitSpec =
  { emitCoreFn :: Module Ann
  , emitBackend :: BackendModule
  , postPboKey :: Effect String
  , postPboInfo :: PurlogDemand.CachedPostPboInfo
  , forceReemit :: Boolean
  , needsLazyPrune :: Boolean
  , needsBackendBody :: Boolean
  , materializeCoreFn :: Maybe (Module Ann -> Aff (Module Ann))
  , pruneFallback :: Module Ann -> BackendModule -> { coreFnMod :: Module Ann, backendMod :: BackendModule }
  }

type EmitResult = { functions :: ModuleFunctions, workers :: String, deferred :: Boolean }

type PreparedEmission =
  { preparedModule :: CodeGen.PreparedModule
  , combinedDemands :: Set String
  , contained :: Boolean
  }

keysFor :: ModuleCache -> String -> Aff Keys
keysFor cache name = case Map.lookup name cache.keys of
  Just keys -> pure keys
  Nothing -> throwError (error ("Missing prepared cache key: " <> name))

prior :: ModuleCache -> String -> String
prior cache name = cache.session.stage <> "/prior/" <> name <> "/"

target :: ModuleCache -> String -> String
target cache name = cache.session.stage <> "/modules/" <> name <> "/"

-- Private staging files can share the cached inode. Publication only reads
-- them; a missing hard-link support (cross-device) falls back to a copy.
linkOrCopy :: String -> String -> Aff Unit
linkOrCopy source destination = do
  linked <- attempt (FS.link source destination)
  case linked of
    Right _ -> pure unit
    Left _ -> FS.copyFile source destination

readPart :: forall a. Wire.Codec a => String -> Aff (Maybe a)
readPart path = do
  text <- hush <$> attempt (FS.readTextFile UTF8 path)
  pure (text >>= Wire.read)

readCachedPart :: forall a. Wire.Codec a => ModuleCache -> String -> String -> Aff (Maybe a)
readCachedPart cache name part = case Map.lookup name cache.priorPartTexts >>= Map.lookup part of
  Just text -> pure (Wire.read text)
  Nothing -> do
    ensureParts cache name [ part ]
    readPart (prior cache name <> part <> ".json")

ensureParts :: ModuleCache -> String -> Array String -> Aff Unit
ensureParts cache name parts = when (cache.lazyContributions && Map.member name cache.candidates) $
  Cache.materialize cache.session [ name ] parts

preparedMatches :: ModuleCache -> String -> Keys -> Boolean
preparedMatches cache name keys = case Map.lookup name cache.candidates of
  Just old -> old.prepared == keys.prepared && old.callerDemands == keys.callerDemands
  Nothing -> false

ffiDigestFor :: Map String String -> String -> String
ffiDigestFor digests name = fromMaybe "no-foreign-v1" (Map.lookup name digests)

ffiMatches :: ModuleCache -> String -> Boolean
ffiMatches cache name =
  Map.lookup name cache.ffiDigests == Map.lookup name cache.priorFfiDigests
    && case Map.lookup name cache.candidates of
      Just previous -> previous.ffiDigest == Just (ffiDigestFor cache.ffiDigests name)
      Nothing -> false

-- In --dev mode, Convert.purs skips cross-module lookupImpl for any binding
-- marked `$gopurs$devOpaque = InlineNever` in backend.directives. Filtering
-- them out of 1.json avoids serializing ~85% of ASTs and keeps 1.json digests
-- invariant to body edits of opaque functions.
devFilteredImplementations :: Boolean -> BackendModule -> BackendImplementations
devFilteredImplementations devMode backend
  | not devMode = backend.implementations
  | otherwise = Map.filterKeys isExposed backend.implementations
  where
  isExposed qual = case Map.lookup (EvalExtern qual) backend.directives of
    Just dirs -> Map.lookup (InlineProp "$gopurs$devOpaque") dirs /= Just InlineNever
    Nothing -> true

writeStagedModuleFile :: ModuleCache -> String -> String -> String -> Aff Unit
writeStagedModuleFile cache modName fileName content = do
  stored <- liftEffect (BuildCache.writeStagedFile cache.session.stage ("modules/" <> modName <> "/" <> fileName) content)
  unless stored do
    void $ attempt (FS.mkdir (target cache modName))
    FS.writeTextFile UTF8 (target cache modName <> fileName) content

publishBindingCapsule :: ModuleCache -> String -> Observation.Reads -> Aff Unit
publishBindingCapsule cache reader reads
  | not cache.lazyContributions || not cache.sameContext || not (Map.member reader cache.candidates) = pure unit
  | otherwise = do
      complete <- liftEffect (Ref.read cache.priorImplementations)
      capsule <- liftEffect (map (\entries -> Map.lookup reader entries >>= identity) (Ref.read cache.priorCapsules))
      let entries = BindingCapsule.select cache.headerSafe cache.implementationAnchors complete capsule reads
      encoded <- liftEffect (BindingCapsule.encode cache.session.context reader cache.implementationAnchors entries)
      for_ encoded \text -> do
        writeStagedModuleFile cache reader "capsule.json" text
        liftEffect (Ref.modify_ (_ + 1) cache.capsuleCreated)

readBodyEntry :: ModuleCache -> Module Ann -> Aff (Maybe CachedBackend)
readBodyEntry cache (Module m) = do
  let name = unwrap m.name
  ensureParts cache name [ "0" ]
  body <- case Map.lookup name cache.candidates >>= \memo -> Array.head memo.parts of
    Just part | part.codec == "pbo/backend-v2" -> readPart (prior cache name <> "0.json")
    _ -> pure Nothing
  workers <-
    if cache.lazyContributions then
      pure case Map.lookup name cache.candidates >>= \memo -> Array.index memo.parts 3 of
        Just part | part.codec == "gopurs/workers-v5" -> Just Map.empty
        _ -> Nothing
    else readWorkers cache (unwrap m.name)
  pure do
    entry <- body
    _ <- workers
    let mod = entry.body
    guard (mod.name == m.name && Map.isEmpty mod.implementations && Map.isEmpty mod.directives)
    pure entry

validateWorkers :: String -> ModuleFunctions -> Maybe ModuleFunctions
validateWorkers name functions = do
  guard (Array.all (isJust <<< String.stripPrefix (Pattern (name <> "."))) (Array.fromFoldable (Map.keys functions)))
  guard (Array.all (\info -> info.arity >= 0 && case info.reference of
    SymbolReference symbol -> symbol.owner /= "" && symbol.name /= ""
    LocalReference _ -> false) (Array.fromFoldable (Map.values functions)))
  guard (Array.all (\info -> case info.arrayFold of
    Nothing -> true
    Just descriptor -> info.arity == 1 && ClosedIndexedFolds.validDescriptor descriptor) (Array.fromFoldable (Map.values functions)))
  guard (Array.all (\info -> case info.codePointFold of
    Nothing -> true
    Just descriptor -> info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeInt64 && CodePointFold.validDescriptor descriptor) (Array.fromFoldable (Map.values functions)))
  guard (Array.all (\info -> case info.pureWorker of
    Nothing -> true
    Just pw -> pw.ops >= 0) (Array.fromFoldable (Map.values functions)))
  pure functions

-- Decode only cached owners already visible in the captured emission snapshot.
-- Populate the private memo after the entire response is validated; visibility
-- still belongs to resolveWorkerSnapshot, including current and future absences.
warmWorkerSnapshot :: Int -> ModuleCache -> Map String (Maybe ModuleFunctions) -> Array BackendModule -> Aff Unit
warmWorkerSnapshot jobs cache snapshot backends
  | not cache.lazyContributions = pure unit
  | otherwise = do
      previous <- liftEffect (Ref.read cache.priorWorkers)
      let requested = Set.filter (\owner -> case Map.lookup owner snapshot of
            Just Nothing -> not (Map.member owner previous)
            _ -> false) (foldl (\owners backend -> Set.union owners (CodeGen.workerOwners backend)) Set.empty backends)
      unless (Set.isEmpty requested) $ do
        let owners = Set.toUnfoldable requested :: Array String
        for_ owners \name -> case Map.lookup name cache.candidates >>= \memo -> Array.index memo.parts 3 of
          Just part | part.codec == "gopurs/workers-v5" -> pure unit
          _ -> throwError (error ("incremental cache: unreadable workers for " <> name))
        contributions <- Cache.readParts cache.session owners [ "3" ]
        texts <- foldM (\values entry -> do
          unless (entry.part == "3" && Set.member entry.name requested && not (Map.member entry.name values)) $
            throwError (error "incremental cache: unexpected worker contribution")
          pure (Map.insert entry.name entry.text values)) Map.empty contributions
        unless (Map.size texts == Set.size requested) $
          throwError (error "incremental cache: incomplete worker contributions")
        decoded <- runPreparationJobs jobs (map (\(Tuple name text) _ -> Tuple name (Wire.read text >>= validateWorkers name)) (Map.toUnfoldable texts :: Array (Tuple String String)))
        complete <- traverse (\(Tuple name value) -> case value of
          Nothing -> throwError (error ("incremental cache: unreadable workers for " <> name))
          Just functions -> pure (Tuple name (Just functions))) decoded
        let additions = Map.fromFoldable complete
        liftEffect (Ref.modify_ (\current -> Map.union current additions) cache.priorWorkers)

readWorkers :: ModuleCache -> String -> Aff (Maybe ModuleFunctions)
readWorkers cache name = do
  previous <- liftEffect (Ref.read cache.priorWorkers)
  case Map.lookup name previous of
    Just value -> pure value
    Nothing -> do
      workers <- case Map.lookup name cache.candidates >>= \memo -> Array.index memo.parts 3 of
        Just part | part.codec == "gopurs/workers-v5" -> readCachedPart cache name "3"
        _ -> pure Nothing
      let value = workers >>= validateWorkers name
      liftEffect (Ref.modify_ (Map.insert name value) cache.priorWorkers)
      pure value

readWorkerContribution :: ModuleCache -> String -> Aff ModuleFunctions
readWorkerContribution cache name = do
  functions <- readWorkers cache name
  case functions of
    Nothing -> throwError (error ("incremental cache: unreadable workers for " <> name))
    Just value -> pure value

-- Each owner enters this table only after its emission batch completes. A
-- missing owner therefore remains absent even when its cache object exists.
-- Nothing is an immutable, proved cached contribution; Just is today's result.
resolveWorkerSnapshot
  :: (String -> Aff ModuleFunctions)
  -> Map String (Maybe ModuleFunctions)
  -> BackendModule
  -> Aff ModuleFunctions
resolveWorkerSnapshot load snapshot backend =
  foldM resolve Map.empty (Set.toUnfoldable (CodeGen.workerOwners backend) :: Array String)
  where
  resolve functions owner = case Map.lookup owner snapshot of
    Nothing -> pure functions
    Just (Just current) -> pure (Map.union current functions)
    Just Nothing -> (\previous -> Map.union previous functions) <$> load owner

emit
  :: ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Boolean
  -> Module Ann -> BackendModule -> Aff { functions :: ModuleFunctions, workers :: String }
emit cache ffi metadata environment optimizedCached coreFnModule backend = do
  result <- emitWithWorkers Nothing Nothing Nothing cache ffi metadata environment optimizedCached coreFnModule backend
  pure { functions: result.functions, workers: result.workers }

-- The resolver captures the worker table before this emission batch. It must
-- never expose signatures from the current batch or a later canonical rank.
emitWithWorkerSnapshot
  :: (BackendModule -> Aff ModuleFunctions)
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Boolean
  -> Module Ann -> BackendModule -> Aff EmitResult
emitWithWorkerSnapshot resolve = emitWithWorkers Nothing (Just resolve) Nothing

emitWithWorkerSnapshotAsync
  :: Maybe (Aff Unit -> Aff Unit)
  -> (BackendModule -> Aff ModuleFunctions)
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Boolean
  -> Module Ann -> BackendModule -> Aff EmitResult
emitWithWorkerSnapshotAsync scheduleWrite resolve = emitWithWorkers scheduleWrite (Just resolve) Nothing

emitWithPostPboAsync
  :: Maybe (Aff Unit -> Aff Unit)
  -> (BackendModule -> Aff ModuleFunctions)
  -> Maybe PostPboEmitSpec
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Boolean
  -> Module Ann -> BackendModule -> Aff EmitResult
emitWithPostPboAsync scheduleWrite resolve = emitWithWorkers scheduleWrite (Just resolve)

-- Fast-path reuse for header-safe cached modules under lazy contributions:
-- avoids `CodeGen.workerOwners` AST traversal and `withDagEmitter` scheduling
-- overhead when the module's prior artifacts are already proven reusable.
tryReuseHeaderSafeFast :: ModuleCache -> BackendModule -> Aff Boolean
tryReuseHeaderSafeFast cache backend =
  let name = unwrap backend.name
  in
    if not cache.lazyContributions || not (Set.member name cache.headerSafe) then
      pure false
    else
      case Map.lookup name cache.keys, Map.lookup name cache.candidates of
        Just keys, Just old
          | old.prepared == keys.prepared && old.callerDemands == keys.callerDemands ->
              case Array.index old.parts 3 of
                Just part | part.codec == "gopurs/workers-v5" -> do
                  cacheMeta <- cache.metadata
                  let
                    ffiDigest = ffiDigestFor cache.ffiDigests name
                    memo =
                      { name
                      , prepared: keys.prepared
                      , optimizerEnvironment: keys.optimizerEnvironment
                      , callerDemands: keys.callerDemands
                      , emitterEnvironment: old.emitterEnvironment
                      , metadata: cacheMeta
                      , ffiDigest
                      }
                  liftEffect do
                    Ref.modify_ (Map.insert name memo) cache.reused
                    Ref.modify_ (_ + 1) cache.restored
                    Ref.modify_ (Map.insert name backend) cache.backends
                    Ref.modify_ (Set.insert name) cache.cleanWorkers
                  pure true
                _ -> pure false
        _, _ -> pure false

emitWithWorkers
  :: Maybe (Aff Unit -> Aff Unit)
  -> Maybe (BackendModule -> Aff ModuleFunctions)
  -> Maybe PostPboEmitSpec
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Boolean
  -> Module Ann -> BackendModule -> Aff EmitResult
emitWithWorkers scheduleWrite resolver mbPostPbo cache ffi metadata _ optimizedCached coreFnModule backend = do
  let
    name = unwrap backend.name
    directory = target cache name
    ffiDigest = ffiDigestFor cache.ffiDigests name
    forceReemit = case mbPostPbo of
      Just spec -> spec.forceReemit
      Nothing -> false
  keys <- keysFor cache name
  cleanW <- liftEffect (Ref.read cache.cleanWorkers)
  isDynamicStub <- liftEffect (Set.member name <$> Ref.read cache.stubbedDynamic)
  cacheMetaFast <- if optimizedCached then Just <$> cache.metadata else pure Nothing
  let
    ownerClean owner = not (Map.member owner cache.keys) || Set.member owner cache.headerSafe || Set.member owner cleanW
    allChangedClean = not (Set.isEmpty cache.changedPrepared)
      && Array.all (\c -> Set.member c cleanW) (Set.toUnfoldable cache.changedPrepared :: Array String)
    workersProvenClean = optimizedCached && preparedMatches cache name keys && ffiMatches cache name && cache.sameContext
      && (case Map.lookup name cache.candidates, cacheMetaFast of
            Just old, Just meta -> old.metadata == Just meta
            _, _ -> false)
      && (if isDynamicStub then allChangedClean else Array.all ownerClean (Set.toUnfoldable (CodeGen.workerOwners backend) :: Array String))
  if not forceReemit && optimizedCached && preparedMatches cache name keys && (Set.member name cache.headerSafe || workersProvenClean) then
    emitCleanCachedReuse resolver cache name directory keys ffiDigest backend
  else if not optimizedCached && not (Map.member name cache.candidates) && isJust scheduleWrite then
    emitColdWithAsyncWrite scheduleWrite resolver mbPostPbo cache ffi metadata name keys ffiDigest coreFnModule backend
  else
    emitCheckedModule resolver mbPostPbo cache ffi metadata name directory keys ffiDigest optimizedCached isDynamicStub coreFnModule backend

emitCleanCachedReuse
  :: Maybe (BackendModule -> Aff ModuleFunctions)
  -> ModuleCache -> String -> String -> Keys -> String -> BackendModule -> Aff EmitResult
emitCleanCachedReuse resolver cache name directory keys ffiDigest backend = do
  old <- case Map.lookup name cache.candidates of
    Nothing -> throwError (error "Lost module cache candidate")
    Just candidate -> pure candidate
  part <- case Array.index old.parts 3 of
    Nothing -> throwError (error ("Missing cached workers for " <> name))
    Just value | value.codec == "gopurs/workers-v5" -> pure value
    _ -> throwError (error ("incremental cache: invalid worker codec for " <> name))
  functions <- case resolver of
    Just _ -> pure (Just Map.empty)
    Nothing -> readWorkers cache name
  case functions of
    Nothing -> throwError (error ("incremental cache: unreadable workers for " <> name))
    Just value -> do
      cacheMeta <- cache.metadata
      let memo = { name, prepared: keys.prepared, optimizerEnvironment: keys.optimizerEnvironment, callerDemands: keys.callerDemands, emitterEnvironment: old.emitterEnvironment, metadata: cacheMeta, ffiDigest }
      if cache.lazyContributions then liftEffect (Ref.modify_ (Map.insert name memo) cache.reused)
      else do
        FS.mkdir directory
        for_ [ 0, 1, 2, 3 ] \i -> linkOrCopy (prior cache name <> show i <> ".json") (directory <> show i <> ".json")
        void $ attempt (linkOrCopy (prior cache name <> "reads.json") (directory <> "reads.json"))
        void $ attempt (linkOrCopy (prior cache name <> "postpbo.json") (directory <> "postpbo.json"))
        let goName = String.replaceAll (Pattern ".") (Replacement "_") name
        linkOrCopy (prior cache name <> "module.go") (cache.session.output <> "/purescript/" <> goName <> ".go")
        unless (Map.isEmpty backend.foreign) $
          linkOrCopy (prior cache name <> "ffi.go") (cache.session.output <> "/purescript/" <> goName <> "_ffi.go")
        FS.writeTextFile UTF8 (directory <> "memo.json") (stringify (encodeJson memo))
      liftEffect do
        Ref.modify_ (_ + 1) cache.restored
        Ref.modify_ (Map.insert name backend) cache.backends
        Ref.modify_ (Set.insert name) cache.cleanWorkers
      pure { functions: value, workers: part.object.sha256, deferred: isJust resolver }

formatReadsOwners :: Observation.Reads -> String
formatReadsOwners owned =
  let
    ownerName (Qualified modOwner _) = case modOwner of
      Just moduleName -> unwrap moduleName
      Nothing -> ""
    owners =
      map ownerName (Array.fromFoldable (Map.keys owned.implementations) <> Array.fromFoldable (Map.keys owned.directives))
  in
    if Array.null owners then "" else String.joinWith "\n" owners <> "\n"

prepareModuleForEmission
  :: Maybe (BackendModule -> Aff ModuleFunctions)
  -> ModuleCache -> CodegenMetadata -> BackendModule -> ModuleFunctions -> Map String (Maybe FunctionInfo) -> Set String
  -> Aff PreparedEmission
prepareModuleForEmission resolver cache metadata modBackend available inputWorkers inputDemands =
  if cache.devMode then do
    liftEffect $ for_ cache.metadataDemands \record ->
      record inputDemands
    pure
      { preparedModule: { devMode: true, module: modBackend, declarations: [], functions: Map.empty, workers: inputWorkers }
      , combinedDemands: inputDemands
      , contained: true
      }
  else do
    let
      transformed = CodeGen.prepareModuleWithProfile false (metadata { globalFunctions = available }) modBackend
      combined = Set.union inputDemands (CodeGen.globalTypeDemands transformed.module)
    liftEffect $ for_ cache.metadataDemands \record ->
      record combined
    transformedWorkers <- case resolver of
      Just resolve -> CodeGen.workerInputs <$> resolve transformed.module <*> pure transformed.module
      Nothing -> pure transformed.workers
    let
      pm = transformed { workers = transformedWorkers }
      isContained =
        Array.all (\key -> Map.member key inputWorkers) (Array.fromFoldable (Map.keys pm.workers))
          && Set.subset combined inputDemands
    pure { preparedModule: pm, combinedDemands: combined, contained: isContained }

computeEmitterEnvironment
  :: ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Array String
  -> String -> String -> Map String (Maybe FunctionInfo) -> Set String -> Aff { emitterEnvironment :: String, cacheMeta :: String }
computeEmitterEnvironment cache ffi metadata name digests proof postPboKey workers demandKeys = do
  cacheMeta <- cache.metadata
  let
    fullProof = if postPboKey == "" then proof else proof <> "/postpbo-v1/" <> postPboKey
    demandedTypes =
      Map.fromFoldable (Array.mapMaybe (\k -> Tuple k <$> LookupTable.lookup k metadata.globalTypes) (Array.fromFoldable demandKeys))
  emitterEnvironment <- liftEffect do
    workerKey <- Wire.hashV2 workers
    demandedKey <- Wire.hashV2 demandedTypes
    Wire.hashV2
      { context: cache.session.context, metadata: cacheMeta, workers: workerKey, demandedTypes: demandedKey, backend: digests
      , ffi: fromMaybe "no-foreign" (map _.digest (Map.lookup name ffi)), workerProof: fullProof
      }
  pure { emitterEnvironment, cacheMeta }

-- Cold miss with async cache writer: emit Go and return worker signatures
-- immediately to unlock dependent DAG modules, while deferring GW2 cache
-- serialization (reads.json, 0..3.json, postpbo.json, emitterEnvironment,
-- memo.json) to the background worker pool drained before BuildCache.publish.
emitColdWithAsyncWrite
  :: Maybe (Aff Unit -> Aff Unit)
  -> Maybe (BackendModule -> Aff ModuleFunctions)
  -> Maybe PostPboEmitSpec
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> Keys -> String
  -> Module Ann -> BackendModule -> Aff EmitResult
emitColdWithAsyncWrite scheduleWrite resolver mbPostPbo cache ffi metadata name keys ffiDigest coreFnModule backend = do
  mbObs <- liftEffect do
    observations <- Ref.read cache.reads
    Ref.modify_ (Map.delete name) cache.reads
    pure (Map.lookup name observations)
  let
    emitCoreFn = case mbPostPbo of
      Just spec -> spec.emitCoreFn
      Nothing -> coreFnModule
    emitBackend = case mbPostPbo of
      Just spec -> spec.emitBackend
      Nothing -> backend
  available <- case resolver of
    Just resolve -> resolve emitBackend
    Nothing -> pure metadata.globalFunctions
  let
    inputWorkers = CodeGen.workerInputs available emitBackend
    inputDemands = CodeGen.globalTypeDemands emitBackend
  { preparedModule, combinedDemands, contained } <-
    prepareModuleForEmission resolver cache metadata emitBackend available inputWorkers inputDemands
  functions <- Output.emitPreparedModuleForProfile cache.devMode cache.session.output ffi metadata emitCoreFn emitBackend preparedModule
  liftEffect (Ref.modify_ (Map.insert name backend) cache.backends)
  for_ scheduleWrite \enqueueWrite -> enqueueWrite do
    let
      emptyReads = { implementations: Map.empty, directives: Map.empty } :: Observation.Reads
      owned = fromMaybe emptyReads mbObs
    writeStagedModuleFile cache name "reads.json" (formatReadsOwners owned)
    parts <- liftEffect $ sequence
      [ Wire.writeV2 ({ body: backend { implementations = Map.empty, directives = Map.empty }, reads: mbObs } :: CachedBackend)
      , Wire.writeV2 (devFilteredImplementations cache.devMode backend)
      , Wire.writeV2 backend.directives
      ]
    digests <- traverse (\(Tuple i text) -> writeStagedModuleFile cache name (show i <> ".json") text $> Wire.hash text)
      (Array.mapWithIndex Tuple parts)
    workersText <- liftEffect (Wire.writeV2 functions)
    writeStagedModuleFile cache name "3.json" workersText
    postPboKey <- case mbPostPbo of
      Just spec -> do
        postPboText <- liftEffect (Wire.writeV2 spec.postPboInfo)
        writeStagedModuleFile cache name "postpbo.json" postPboText
        liftEffect spec.postPboKey
      Nothing -> pure ""
    let
      envProof = if contained then "input-workers-contained-v2" else "prepared-workers-v2"
      envWorkers = if contained then inputWorkers else preparedModule.workers
      envDemands = if contained then inputDemands else combinedDemands
    { emitterEnvironment, cacheMeta } <- computeEmitterEnvironment cache ffi metadata name digests envProof postPboKey envWorkers envDemands
    let memo = { name, prepared: keys.prepared, optimizerEnvironment: keys.optimizerEnvironment, callerDemands: keys.callerDemands, emitterEnvironment, metadata: cacheMeta, ffiDigest, parts: [] :: Array Part }
    writeStagedModuleFile cache name "memo.json" (stringify (encodeJson memo))
  pure { functions, workers: "", deferred: false }

stagePboParts :: ModuleCache -> String -> String -> Boolean -> BackendModule -> Aff (Array String)
stagePboParts cache name directory optimizedCached fullBackend =
  -- An unsafe cached module keeps the previous emitter-environment proof:
  -- copy its PBO parts, then compare the full environment below.
  if optimizedCached then do
    FS.mkdir directory
    ensureParts cache name [ "0", "1", "2", "reads" ]
    old <- case Map.lookup name cache.candidates of
      Nothing -> throwError (error "Lost module cache candidate")
      Just candidate -> pure candidate
    for_ [ 0, 1, 2 ] \i -> linkOrCopy (prior cache name <> show i <> ".json") (directory <> show i <> ".json")
    void $ attempt (linkOrCopy (prior cache name <> "reads.json") (directory <> "reads.json"))
    pure (map (_.object.sha256) (Array.take 3 old.parts))
  else do
    -- Keep the three PBO parts distinct; the backend part has empty contribution
    -- maps. A hit copies their verified private bytes instead of re-encoding them.
    observations <- liftEffect (Ref.read cache.reads)
    let
      emptyReads = { implementations: Map.empty, directives: Map.empty } :: Observation.Reads
      owned = fromMaybe emptyReads (Map.lookup name observations)
    writeStagedModuleFile cache name "reads.json" (formatReadsOwners owned)
    publishBindingCapsule cache name owned
    preEncoded <- liftEffect do
      m <- Ref.read cache.preEncodedExports
      Ref.modify_ (Map.delete name) cache.preEncodedExports
      pure (Map.lookup name m)
    bodyText <- liftEffect (Wire.writeV2 ({ body: fullBackend { implementations = Map.empty, directives = Map.empty }, reads: Map.lookup name observations } :: CachedBackend))
    Tuple implPair dirPair <- case preEncoded of
      Just pre -> pure (Tuple (Tuple pre.implText pre.implHash) (Tuple pre.dirText pre.dirHash))
      Nothing -> liftEffect do
        it <- Wire.writeV2 (devFilteredImplementations cache.devMode fullBackend)
        dt <- Wire.writeV2 fullBackend.directives
        pure (Tuple (Tuple it (Wire.hash it)) (Tuple dt (Wire.hash dt)))
    liftEffect (Ref.modify_ (Map.delete name) cache.reads)
    let
      Tuple implText implHash = implPair
      Tuple dirText dirHash = dirPair
    writeStagedModuleFile cache name "0.json" bodyText
    writeStagedModuleFile cache name "1.json" implText
    writeStagedModuleFile cache name "2.json" dirText
    pure [ Wire.hash bodyText, implHash, dirHash ]

restoreEmittedModule
  :: ModuleCache -> String -> String -> BackendModule
  -> { functions :: ModuleFunctions, workers :: String }
  -> Aff { functions :: ModuleFunctions, workers :: String }
restoreEmittedModule cache name directory fullBackend result = do
  void $ attempt (FS.mkdir directory)
  ensureParts cache name [ "module", "ffi", "3" ]
  let goName = String.replaceAll (Pattern ".") (Replacement "_") name
  linkOrCopy (prior cache name <> "module.go") (cache.session.output <> "/purescript/" <> goName <> ".go")
  unless (Map.isEmpty fullBackend.foreign) $
    linkOrCopy (prior cache name <> "ffi.go") (cache.session.output <> "/purescript/" <> goName <> "_ffi.go")
  linkOrCopy (prior cache name <> "3.json") (directory <> "3.json")
  liftEffect (Ref.modify_ (_ + 1) cache.restored)
  pure result

emitCheckedModule
  :: Maybe (BackendModule -> Aff ModuleFunctions)
  -> Maybe PostPboEmitSpec
  -> ModuleCache -> Map String FrozenFFI -> CodegenMetadata -> String -> String -> Keys -> String
  -> Boolean -> Boolean -> Module Ann -> BackendModule -> Aff EmitResult
emitCheckedModule resolver mbPostPbo cache ffi metadata name directory keys ffiDigest optimizedCached isDynamicStub coreFnModule backend = do
  let
    needBody = case mbPostPbo of
      Just spec -> spec.needsBackendBody
      Nothing -> isDynamicStub
  fullBackend <-
    if needBody then do
      entry <- readBodyEntry cache coreFnModule
      case entry of
        Just saved -> pure (saved.body { implementations = backend.implementations, directives = backend.directives })
        Nothing -> throwError (error ("incremental cache: missing cached body for dynamic stub: " <> name))
    else pure backend
  let
    prunedFast = case mbPostPbo of
      Just spec ->
        if spec.needsLazyPrune then spec.pruneFallback coreFnModule fullBackend
        else { coreFnMod: spec.emitCoreFn, backendMod: spec.emitBackend }
      Nothing -> { coreFnMod: coreFnModule, backendMod: fullBackend }
    fastBackend = prunedFast.backendMod
  postPboKey <- case mbPostPbo of
    Just spec -> liftEffect spec.postPboKey
    Nothing -> pure ""
  digests <- stagePboParts cache name directory optimizedCached fullBackend
  available <- case resolver of
    Just resolve -> resolve fastBackend
    Nothing -> pure metadata.globalFunctions
  let
    cached environmentKey = case Map.lookup name cache.candidates of
      Just old | old.emitterEnvironment == environmentKey -> case Array.index old.parts 3 of
        Just part -> map (\functions -> { functions, workers: part.object.sha256 }) <$> readWorkers cache name
        Nothing -> pure Nothing
      _ -> pure Nothing
    inputWorkers = CodeGen.workerInputs available fastBackend
    inputDemands = CodeGen.globalTypeDemands fastBackend
  -- A key in this domain is committed only after checking containment below.
  -- Equal backend/metadata/compiler inputs reproduce the same transformations;
  -- all their imported signatures are then covered by this conservative view.
  -- PrepareModule's transformations do not consume imported worker signatures.
  { emitterEnvironment: inputEnvironment } <-
    computeEmitterEnvironment cache ffi metadata name digests "input-workers-contained-v2" postPboKey inputWorkers inputDemands
  early <- cached inputEnvironment
  Tuple emitterEnvironment result <- case early of
    Just previous -> Tuple inputEnvironment <$> restoreEmittedModule cache name directory fullBackend previous
    Nothing -> do
      -- Defer full CoreFn materialization until after the early emitter-environment
      -- cache check misses, so cached readers hitting early reuse incur zero TAST loads.
      prunedFull <- case mbPostPbo of
        Just spec | spec.needsLazyPrune -> case spec.materializeCoreFn of
          Just materialize -> do
            fullCoreFn <- materialize coreFnModule
            pure (spec.pruneFallback fullCoreFn fullBackend)
          Nothing -> pure prunedFast
        _ -> pure prunedFast
      let
        emitCoreFn = prunedFull.coreFnMod
        emitBackend = prunedFull.backendMod
      { preparedModule, combinedDemands, contained } <-
        prepareModuleForEmission resolver cache metadata emitBackend available inputWorkers inputDemands
      environmentKey <-
        if contained then pure inputEnvironment
        else _.emitterEnvironment <$> computeEmitterEnvironment cache ffi metadata name digests "prepared-workers-v2" postPboKey preparedModule.workers combinedDemands
      -- A transformation may introduce an external reference. In that case the
      -- existing post-transformation proof remains available, after preparation.
      late <- if contained then pure Nothing else cached environmentKey
      emitted <- case late of
        Just previous -> restoreEmittedModule cache name directory fullBackend previous
        Nothing -> do
          functions <- Output.emitPreparedModuleForProfile cache.devMode cache.session.output ffi metadata emitCoreFn emitBackend preparedModule
          text <- liftEffect (Wire.writeV2 functions)
          writeStagedModuleFile cache name "3.json" text
          pure { functions, workers: Wire.hash text }
      pure (Tuple environmentKey emitted)
  for_ mbPostPbo \spec -> do
    postPboText <- liftEffect (Wire.writeV2 spec.postPboInfo)
    writeStagedModuleFile cache name "postpbo.json" postPboText
  cacheMeta <- cache.metadata
  let memo = { name, prepared: keys.prepared, optimizerEnvironment: keys.optimizerEnvironment, callerDemands: keys.callerDemands, emitterEnvironment, metadata: cacheMeta, ffiDigest, parts: [] :: Array Part }
  writeStagedModuleFile cache name "memo.json" (stringify (encodeJson memo))
  liftEffect do
    Ref.modify_ (Map.insert name fullBackend) cache.backends
    case Map.lookup name cache.candidates >>= \old -> Array.index old.parts 3 of
      Just part | part.object.sha256 == result.workers ->
        Ref.modify_ (Set.insert name) cache.cleanWorkers
      _ -> pure unit
  pure { functions: result.functions, workers: result.workers, deferred: false }

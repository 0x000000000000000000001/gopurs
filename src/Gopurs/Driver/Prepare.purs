module Gopurs.Driver.Prepare (PreparedModules, PreparedCache, DeclDceConfig, prepareModulesWithCache, prepareModulesWithCacheForProfile, prepareModulesWithHashesForProfile, prepareModulesWithOptionsForProfile, prepareModulesDelta, prepareModulesDeltaForProfile, prepareLoadedModulesForProfile, prepareLoadedModulesWithOptionsForProfile, prepareLoadedModulesWithUsageForProfile, sourceMetadata, selectMainModules) where

import Prelude

import Data.Array as Array
import Data.Either (hush)
import Data.Foldable (foldl)
import Data.List (List)
import Data.List as List
import Data.Map as Map
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Data.String as Data.String
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Effect (Effect)
import Gopurs.Cache.LookupTable as LookupTable
import Effect.Aff (Aff, attempt, throwError)
import Effect.Class (liftEffect)
import Effect.Exception (error)
import Effect.Ref as Ref
import Gopurs.Metadata.AdtMetadata (buildEnumAdtMetadata, buildFlatSumAdtMetadata, buildPointerAdtMetadata)
import Gopurs.Metadata.ClassMetadata (addClassDataDeclarations, buildClassFields)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Metadata.ConstructorMetadata (buildConstructorTypes, collectElidedConstructors)
import Gopurs.Driver.Cache (FrozenFFI, SourceModule)
import Gopurs.Driver.Prepare.Proof as Proof
import Gopurs.Driver.Prepare.Projection (Projection, ProjectionDelta)
import Gopurs.Driver.TreeShake as TreeShake
import Gopurs.Metadata.GlobalTypes (buildGlobalTypes, buildExportedGlobalTypes)
import Gopurs.Host.Metrics as Metrics
import Gopurs.Cache.Wire as Wire
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import Gopurs.Frontend.MuHost as MuHost
import Gopurs.Codegen.Monomorphization (MonoCache, monomorphizeModulesWithCache)
import Gopurs.Driver.Preparation (runPreparationJobs)
import Gopurs.Metadata.ReboxMetadata (buildReboxFieldIndex)
import Gopurs.Metadata.SharedRecordLayout (buildRecordShapeDeclarations, collectSharedUsageChunk)
import PureScript.Backend.Optimizer.App (coreFnModulesFromOutput)
import PureScript.Backend.Optimizer.CoreFn (Ann, ExprType, Ident(..), Module(..))
import PureScript.Backend.Optimizer.CoreFn.Usage (invalidateSourceUsageModule)
import PureScript.Backend.Optimizer.Monomorphize (InstantiationMap, transitiveCollectEligibleWithReads)
import PureScript.Backend.Optimizer.Semantics (InlineDirectiveMap)

type DeclDceConfig =
  { mainModule :: String
  , planFfi :: Array SourceModule -> Aff (Array FrozenFFI)
  }

type PreparedModules =
  { directives :: InlineDirectiveMap
  -- Specialized CoreFn for PBO; metadata below still describes source layouts.
  , modules :: List (Module Ann)
  , mainModules :: Array String
  , metadata :: CodegenMetadata
  , exportedGlobalTypes :: Maybe (Map.Map String ExprType)
  -- A committed preparation proof covers every source input of sourceMetadata.
  -- Consumers still bind a reused metadata fingerprint to the committed memos.
  , metadataUnchanged :: Boolean
  , metadataDemands :: Maybe (Set String -> Effect Unit)
  , sources :: Array SourceModule
  , frozenFfi :: Maybe (Array FrozenFFI)
  -- Dev preparation is source-local, so the TAST hash is a sufficient module
  -- key and avoids re-encoding every prepared module on a cold build.
  , devMode :: Boolean
  , sourceHashes :: Map.Map String String
  }

type PreparedCache =
  { prepared :: PreparedModules
  -- Resident memory is unkeyed; source equality cannot justify profile reuse.
  , devMode :: Boolean
  , sourceHashes :: Map.Map String String
  , sourceModules :: List (Module Ann)
  , sourceInterfaces :: Map.Map String String
  -- A single literal edit proved against the committed preparation snapshot,
  -- with the same inventory, interfaces, context and directives. Per-run only.
  , compactSourceDelta :: Maybe String
  , mono :: MonoCache
  , reusable :: Set String
  , proof :: Maybe Proof.State
  , metadataDemandKeys :: Maybe (Ref.Ref (Set String))
  , metadataCoverage :: Maybe (Set String)
  , metadataProjection :: Maybe Projection
  , projectionDirty :: Boolean
  , projectionDelta :: Maybe ProjectionDelta
  , updatedPayloads :: Map.Map String InstantiationMap
  , materialize :: Maybe (String -> Aff (Maybe (Module Ann)))
  , liveDecls :: Maybe (Map.Map String (Set String))
  , entryRoots :: Maybe (Map.Map String (Set String))
  , postMonoLiveDecls :: Maybe (Map.Map String (Set String))
  , postMonoEntryRoots :: Maybe (Map.Map String (Set String))
  }

sourceFileHash :: String -> Module Ann -> Aff (Tuple String String)
sourceFileHash input (Module m) = do
  text <- FS.readTextFile UTF8 (input <> "/" <> unwrap m.name <> "/corefn.json")
  pure (Tuple (unwrap m.name) (Wire.hash text))

prepareModulesWithCache :: String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
prepareModulesWithCache = prepareModulesWithCacheForProfile false

prepareModulesWithCacheForProfile :: Boolean -> String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
prepareModulesWithCacheForProfile devMode = prepareModulesWithHashesForProfile devMode Nothing

prepareModulesWithHashesForProfile :: Boolean -> Maybe (Map.Map String String) -> String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
prepareModulesWithHashesForProfile devMode = prepareModulesWithOptionsForProfile devMode Nothing

prepareModulesWithOptionsForProfile :: Boolean -> Maybe DeclDceConfig -> Maybe (Map.Map String String) -> String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> Aff PreparedCache
prepareModulesWithOptionsForProfile devMode declDce knownHashes input expectedCount jobs mainModule directives = do
  sortedModules <- Metrics.measureVerbose "load TAST + sort" \_ -> coreFnModulesFromOutput input
  when (Array.length (Array.fromFoldable sortedModules) /= expectedCount) $
    throwError (error "TAST decoding did not produce every inventoried module")
  prepareLoadedModulesWithOptionsForProfile devMode declDce knownHashes input jobs mainModule directives sortedModules

-- Reuse the decoded inventory on a resident fallback. A source edit can change
-- another module's specializations even when every interface remains identical.
prepareLoadedModulesForProfile :: Boolean -> String -> Int -> Maybe String -> InlineDirectiveMap -> List (Module Ann) -> Aff PreparedCache
prepareLoadedModulesForProfile devMode = prepareLoadedModulesWithOptionsForProfile devMode Nothing Nothing

prepareLoadedModulesWithOptionsForProfile :: Boolean -> Maybe DeclDceConfig -> Maybe (Map.Map String String) -> String -> Int -> Maybe String -> InlineDirectiveMap -> List (Module Ann) -> Aff PreparedCache
prepareLoadedModulesWithOptionsForProfile = prepareLoadedModulesWithUsageForProfile false

prepareLoadedModulesWithUsageForProfile :: Boolean -> Boolean -> Maybe DeclDceConfig -> Maybe (Map.Map String String) -> String -> Int -> Maybe String -> InlineDirectiveMap -> List (Module Ann) -> Aff PreparedCache
prepareLoadedModulesWithUsageForProfile sourceUsageCleared devMode declDce knownHashes input jobs mainModule directives sortedModules =
  Metrics.measureVerbose "prepare + monomorphize" \_ -> do
    let
      sourceModules = Array.fromFoldable sortedModules
      sources = map (\(Module m) -> { name: unwrap m.name, path: m.path, hasForeign: not (Map.isEmpty m.foreign) }) sourceModules
      modulesWithClasses = map addClassDataDeclarations sortedModules
    metadata <- Metrics.measureVerbose "source metadata" \_ -> sourceMetadataParallelForProfile devMode jobs sourceModules modulesWithClasses

    { activeModules, frozenFfi, ffiTexts, liveDecls, entryRoots } <- case declDce of
      Nothing -> pure { activeModules: modulesWithClasses, frozenFfi: Nothing, ffiTexts: [], liveDecls: Nothing, entryRoots: Nothing }
      Just dce -> do
        frozen <- Metrics.measureVerbose "freeze FFI" \_ -> dce.planFfi sources
        ffiTexts <- Array.catMaybes <$> traverse (\entry ->
          if entry.found then hush <$> attempt (FS.readTextFile UTF8 entry.file) else pure Nothing) frozen
        shaken <- Metrics.measureVerbose "tree-shake declarations" \_ ->
          TreeShake.pruneModulesParallel (runPreparationJobs jobs) dce.mainModule ffiTexts sortedModules
        let
          extCount = foldl (\n s -> n + Set.size s) 0 (Map.values shaken.entryRoots)
        liftEffect $ Metrics.logVerbose
          ("[gopurs] tree-shake (purlog): kept " <> show shaken.keptDecls <> "/" <> show shaken.totalDecls
            <> " declarations, exports " <> show shaken.keptExports <> "/" <> show shaken.totalExports
            <> " (extDemanded " <> show extCount <> ") for --main " <> dce.mainModule)
        pure
          { activeModules: map addClassDataDeclarations shaken.modules
          , frozenFfi: Just frozen
          , ffiTexts
          , liveDecls: Just shaken.liveByModule
          , entryRoots: Just shaken.entryRoots
          }

    { mono, modules, postMonoLiveDecls, postMonoEntryRoots } <- if devMode then do
      -- Keep the same typed modules as the no-specialization path. Class
      -- layouts remain available, without consulting other definitions for
      -- specialization or generating new bindings. PBO normalizes the generic IR.
      invalidated <-
        if sourceUsageCleared then pure activeModules
        else if jobs <= 1 then pure (map invalidateSourceUsageModule activeModules)
        else do
          let activeArray = Array.fromFoldable activeModules
          List.fromFoldable <$> runPreparationJobs jobs (map (\mod _ -> invalidateSourceUsageModule mod) activeArray)
      pure
        { mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads: Set.empty, rawSpecs: Map.empty, missedSpecs: Map.empty }
        , modules: invalidated
        , postMonoLiveDecls: Nothing
        , postMonoEntryRoots: Nothing
        }
    else do
      -- The final per-module rewrite joins the same preparation pool as the
      -- transitive rounds, using ordered results over immutable snapshots.
      transitiveReads <- liftEffect (Ref.new Set.empty)
      Tuple monoBase rewritten <- monomorphizeModulesWithCache
        (\isEligible ast instantiations -> Metrics.measureVerbose "transitive specializations" \_ -> do
          collected <- transitiveCollectEligibleWithReads isEligible (runPreparationJobs jobs) ast instantiations
          liftEffect (Ref.write collected.bodyReads transitiveReads)
          pure collected.instantiations)
        (runPreparationJobs jobs)
        (LookupTable.completeOrFail metadata.globalTypes)
        activeModules
      transitiveBodyReads <- liftEffect (Ref.read transitiveReads)
      let monoFull = monoBase { bodyReads = Set.union monoBase.bodyReads transitiveBodyReads }
      case declDce of
        Just dce | not (Map.isEmpty monoBase.instantiations) -> do
          postShaken <- Metrics.measureVerbose "post-mono tree-shake" \_ ->
            TreeShake.pruneModulesParallel (runPreparationJobs jobs) dce.mainModule ffiTexts rewritten
          let postExtCount = foldl (\n s -> n + Set.size s) 0 (Map.values postShaken.entryRoots)
          liftEffect $ Metrics.logVerbose
            ("[gopurs] post-mono tree-shake (purlog): kept " <> show postShaken.keptDecls <> "/" <> show postShaken.totalDecls
              <> " declarations, exports " <> show postShaken.keptExports <> "/" <> show postShaken.totalExports
              <> " (extDemanded " <> show postExtCount <> ") for --main " <> dce.mainModule)
          pure
            { mono: monoFull
            , modules: postShaken.modules
            , postMonoLiveDecls: Just postShaken.liveByModule
            , postMonoEntryRoots: Just postShaken.entryRoots
            }
        _ ->
          pure
            { mono: monoFull
            , modules: rewritten
            , postMonoLiveDecls: Nothing
            , postMonoEntryRoots: Nothing
            }
    -- Entry selection is also source-based. Generated bindings do not export
    -- additional mains; an explicit request keeps its original CLI semantics.
    dump <- liftEffect (MuHost.lookupEnv "GOPURS_DUMP_PREPARED")
    case dump of
      Nothing -> pure unit
      Just file -> do
        hashes <- liftEffect $ traverse (\(Module m) -> do
          digest <- Wire.hashV2 (Module m)
          pure (unwrap m.name <> " " <> digest)) (Array.fromFoldable modules)
        FS.writeTextFile UTF8 file (Data.String.joinWith "\n" hashes <> "\n")
    rawSourceHashes <- case knownHashes of
      Just hashes | Map.size hashes == Array.length sourceModules
        && Map.keys hashes == Set.fromFoldable (map (\(Module m) -> unwrap m.name) sourceModules) -> pure hashes
      _ -> Map.fromFoldable <$> traverse (sourceFileHash input) (Array.fromFoldable sourceModules)
    let
      preparedSourceHashes = case liveDecls, entryRoots of
        Just live, Just roots -> TreeShake.prunedSourceHashesWithExports live roots rawSourceHashes
        _, _ -> rawSourceHashes
      -- Project exportedGlobalTypes from pruned/narrowed activeModules when
      -- declaration DCE is active so dead or unreferenced exports never churn
      -- the shared metadata fingerprint across unrelated cached modules.
      exportedTypesModules = case declDce of
        Just _ -> Array.fromFoldable activeModules
        Nothing -> sourceModules
    let prepared =
          { directives, modules, metadata, exportedGlobalTypes: Just (buildExportedGlobalTypes exportedTypesModules), metadataUnchanged: false, metadataDemands: Nothing, mainModules: selectMainModules mainModule sourceModules
          , sources, frozenFfi
          , devMode, sourceHashes: preparedSourceHashes
          }
    pure { prepared, devMode, sourceHashes: rawSourceHashes, sourceModules: sortedModules, sourceInterfaces: Map.empty, compactSourceDelta: Nothing, mono, reusable: Set.empty, proof: Nothing, metadataDemandKeys: Nothing, metadataCoverage: Nothing, metadataProjection: Nothing, projectionDirty: false, projectionDelta: Nothing, updatedPayloads: Map.empty, materialize: Nothing, liveDecls, entryRoots, postMonoLiveDecls, postMonoEntryRoots }

-- Metadata comes from source declarations and typed higher-order uses,
-- independently of specialization. It never depends on transformed mono bodies.
sourceMetadata :: Array (Module Ann) -> List (Module Ann) -> CodegenMetadata
sourceMetadata = sourceMetadataForProfile false

sourceMetadataForProfile :: Boolean -> Array (Module Ann) -> List (Module Ann) -> CodegenMetadata
sourceMetadataForProfile devMode sourceModules modulesWithClasses =
  let
    elidedCtors = collectElidedConstructors sourceModules
    ctorTypes = buildConstructorTypes sourceModules
    globalTypes = LookupTable.fromMap (buildGlobalTypes sourceModules)
    classDeclsFields = buildClassFields sourceModules
    reboxFields = buildReboxFieldIndex ctorTypes classDeclsFields
    pointerMetadata = buildPointerAdtMetadata (Array.fromFoldable modulesWithClasses)
    { enumAdts, enumCtors } = buildEnumAdtMetadata sourceModules
    flatSumAdts = if devMode then Map.empty else buildFlatSumAdtMetadata sourceModules
    { pointerAdtPaths, sharedRecords } =
      if devMode then
        -- Dev skips the Release-only shared record/tuple layout analysis (~2.1s on b8x)
        -- and keeps records boxed (`*` sentinel) to avoid emitting thousands of native
        -- record structs, inline projection IIFEs, and Rebox/generic instantiations.
        { pointerAdtPaths: pointerMetadata.pointerAdtPaths
        , sharedRecords: Set.singleton "*"
        }
      else
        let
          declarations = buildRecordShapeDeclarations pointerMetadata.pointerAdtPaths enumAdts sourceModules
          usage = collectSharedUsageChunk declarations sourceModules
          sharedPairs = Set.toUnfoldable usage.pairs
        in
          { pointerAdtPaths: Map.update (\info -> Just (info { sharedPairs = sharedPairs }))
              "Data.Tuple.Tuple" pointerMetadata.pointerAdtPaths
          , sharedRecords: Set.difference usage.selected usage.nativeLoops
          }
  in
    { elidedCtors, ctorTypes, globalTypes, globalFunctions: Map.empty
    , ffiFunctions: Map.empty, classDeclsFields, reboxFields
    , pointerAdtPaths, pointerAdtNodes: pointerMetadata.pointerAdtNodes
    , pointerAdtLeaves: pointerMetadata.pointerAdtLeaves, enumAdts, enumCtors, flatSumAdts, sharedRecords
    }

sourceMetadataParallelForProfile :: Boolean -> Int -> Array (Module Ann) -> List (Module Ann) -> Aff CodegenMetadata
sourceMetadataParallelForProfile devMode jobs sourceModules modulesWithClasses
  | devMode || jobs <= 1 || Array.length sourceModules < 16 = pure (sourceMetadataForProfile devMode sourceModules modulesWithClasses)
  | otherwise = do
      let
        elidedCtors = collectElidedConstructors sourceModules
        ctorTypes = buildConstructorTypes sourceModules
        globalTypes = LookupTable.fromMap (buildGlobalTypes sourceModules)
        classDeclsFields = buildClassFields sourceModules
        reboxFields = buildReboxFieldIndex ctorTypes classDeclsFields
        pointerMetadata = buildPointerAdtMetadata (Array.fromFoldable modulesWithClasses)
        { enumAdts, enumCtors } = buildEnumAdtMetadata sourceModules
        flatSumAdts = buildFlatSumAdtMetadata sourceModules
        declarations = buildRecordShapeDeclarations pointerMetadata.pointerAdtPaths enumAdts sourceModules
      partials <- runPreparationJobs jobs (map (\mod _ -> collectSharedUsageChunk declarations [ mod ]) sourceModules)
      let
        allPairs = foldl (\acc part -> Set.union acc part.pairs) Set.empty partials
        allSelected = foldl (\acc part -> Set.union acc part.selected) Set.empty partials
        allNativeLoops = foldl (\acc part -> Set.union acc part.nativeLoops) Set.empty partials
        sharedPairs = Set.toUnfoldable allPairs
        pointerAdtPaths = Map.update (\info -> Just (info { sharedPairs = sharedPairs }))
          "Data.Tuple.Tuple" pointerMetadata.pointerAdtPaths
        sharedRecords = Set.difference allSelected allNativeLoops
      pure
        { elidedCtors, ctorTypes, globalTypes, globalFunctions: Map.empty
        , ffiFunctions: Map.empty, classDeclsFields, reboxFields
        , pointerAdtPaths, pointerAdtNodes: pointerMetadata.pointerAdtNodes
        , pointerAdtLeaves: pointerMetadata.pointerAdtLeaves, enumAdts, enumCtors, flatSumAdts, sharedRecords
        }

prepareModulesDelta :: String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> PreparedCache -> Aff PreparedCache
prepareModulesDelta = prepareModulesDeltaForProfile false

prepareModulesDeltaForProfile :: Boolean -> String -> Int -> Int -> Maybe String -> InlineDirectiveMap -> PreparedCache -> Aff PreparedCache
prepareModulesDeltaForProfile devMode input expectedCount jobs mainModule directives cache = do
  loaded <- Metrics.measureVerbose "load TAST + sort" \_ -> coreFnModulesFromOutput input
  when (Array.length (Array.fromFoldable loaded) /= expectedCount) $
    throwError (error "TAST decoding did not produce every inventoried module")
  hashes <- Map.fromFoldable <$> traverse (sourceFileHash input) (Array.fromFoldable loaded)
  let changed = Array.filter (\(Module m) -> Map.lookup (unwrap m.name) cache.sourceHashes /= Just (fromMaybe "" (Map.lookup (unwrap m.name) hashes))) (Array.fromFoldable loaded)
  if cache.devMode == devMode && Array.null changed && Map.size hashes == Map.size cache.sourceHashes then
    pure (cache
      { prepared = cache.prepared
          { directives = directives
          , mainModules = selectMainModules mainModule (Array.fromFoldable loaded)
          }
      , reusable = Map.keys hashes
      , compactSourceDelta = Nothing
      })
  else
    -- No durable contribution/AST-read proof currently covers this edit. Keep
    -- the daemon protocol and backend caches, but rebuild preparation before
    -- deciding which prepared modules and PBO results are actually unchanged.
    prepareLoadedModulesForProfile devMode input jobs mainModule directives loaded

selectMainModules :: Maybe String -> Array (Module Ann) -> Array String
selectMainModules requested modules = case requested of
  Just name -> [ name ]
  Nothing -> Array.mapMaybe exportedMain modules
  where
  exportedMain (Module m)
    | Array.elem (Ident "main") m.exports = Just (unwrap m.name)
    | otherwise = Nothing

module Gopurs.Driver.Prepare.Persistent.Projected
  ( directory
  , payloadPath
  , owner
  , readSource
  , isUnimportedModule
  , prepareProjected
  , prepareProjectedStructural
  ) where

import Prelude

import Data.Array as Array
import Data.Either (hush)
import Data.Foldable (any, foldl)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.List (List)
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff, attempt)
import Effect.Class (liftEffect)
import Effect.Ref as Ref
import Gopurs.Cache.BuildCache as BuildCache
import Gopurs.Cache.Wire as Wire
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Codegen.Monomorphization (GlobalAstMap, buildGlobalAstMap, hasUninstantiatedTypeVars, isEligibleInModule, rawSpecHashesForInstantiations, trackMissedLookup)
import Gopurs.Driver.Cache (Session)
import Gopurs.Driver.Cache as Cache
import Gopurs.Driver.Manifest (moduleInterface)
import Gopurs.Driver.Preparation (runPreparationJobs)
import Gopurs.Driver.Prepare (PreparedCache, PreparedModules)
import Gopurs.Driver.Prepare.Projection (Projection, ProjectionDelta)
import Gopurs.Driver.Prepare.Projection as Projection
import Gopurs.Driver.Prepare.Proof as Proof
import Gopurs.Driver.TreeShake as TreeShake
import Gopurs.Frontend.MemoryTast (MemoryTast)
import Gopurs.Metadata.ClassMetadata (addClassDataDeclarations)
import Gopurs.Metadata.GlobalTypes (buildGlobalTypes)
import Node.Encoding (Encoding(..))
import Node.FS.Aff as FS
import PureScript.Backend.Optimizer.CoreFn (Ann, Bind(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), Guard(..), Import(..), Module(..), Prop(..), Qualified(..), ReExport(..))
import PureScript.Backend.Optimizer.CoreFn.Json.Text (parseModule)
import PureScript.Backend.Optimizer.CoreFn.Sort (sortModules)
import PureScript.Backend.Optimizer.CoreFn.Usage (invalidateSourceUsageModule)
import PureScript.Backend.Optimizer.Monomorphize (Instantiation, InstantiationMap, SpecializationLookup, collectInstantiations, monomorphizeWithReads, transitiveCollectEligibleWithReads)
import PureScript.Backend.Optimizer.Semantics (InlineDirectiveMap)

type LiveCheckResult =
  { mbLiveMap :: Maybe (Map String (Set String)), liveExtRefs :: Array String }

type StructuralInput =
  { mbMem :: Maybe MemoryTast, devMode :: Boolean, usePurlog :: Boolean, session :: Session, jobs :: Int
  , mainModule :: Maybe String, directives :: InlineDirectiveMap, sourceHashes :: Map String String
  , old :: Proof.State, current :: String, source :: Module Ann
  , previousProof :: Proof.ModuleProof, currentProof :: Proof.ModuleProof
  , projection :: Projection, coverage :: Maybe (Set String)
  }

type StructuralSetup =
  { changedName :: String, mbOldEntryRoots :: Maybe (Map String (Set String))
  , mbLiveMap :: Maybe (Map String (Set String)), liveExtRefs :: Array String
  , enrich :: String -> Module Ann -> Module Ann, activeChanged :: Module Ann
  , projDelta :: ProjectionDelta, updatedProjection :: Projection
  , preparedSourceHashes :: Map String String, encodedLiveDecls :: Maybe (Array Proof.LiveDeclsEntry)
  }

type SourcePool =
  { rawSources :: Ref.Ref (Map String (Module Ann)), sources :: Ref.Ref (Map String (Module Ann))
  , mbMem :: Maybe MemoryTast, session :: Session, sourceHashes :: Map String String
  , enrich :: String -> Module Ann -> Module Ann
  }

type AffectedRewrite = { mod :: Module Ann, bodyReads :: Set String, missed :: Array String }

type AffectedOutcome =
  { affectedSet :: Set String, updatedIndex :: Map String (Set String)
  , updatedPayloads :: Map String InstantiationMap, affResults :: Array (Tuple String AffectedRewrite)
  }

directory :: String -> String
directory root = root <> "/preparation-literals-v1"

payloadPath :: String -> String -> String
payloadPath root digest = directory root <> "/" <> digest <> ".json"

owner :: String -> String
owner name = String.joinWith "." (fromMaybe [] (Array.init (String.split (Pattern ".") name)))

readSource :: Maybe MemoryTast -> Session -> Map String String -> String -> Aff (Maybe (Module Ann))
readSource (Just mem) _ _ name = mem.loadOne name
readSource Nothing session hashes name = case Map.lookup name hashes of
  Nothing -> pure Nothing
  Just digest -> do
    direct <- liftEffect (BuildCache.readFrozenInput session.stage name)
    text <-
      if direct /= "" then pure (Just direct)
      else do
        Cache.materializeInputs session [ name ]
        hush <$> attempt (FS.readTextFile UTF8 (session.input <> "/" <> name <> "/corefn.json"))
    pure do
      encoded <- text
      if Wire.hash encoded /= digest then Nothing
      else do
        source@(Module value) <- hush (parseModule encoded)
        if unwrap value.name == name then Just source else Nothing

buildAstMap :: Map String (Module Ann) -> GlobalAstMap
buildAstMap available = Map.delete "Data.Ring.negate" (buildGlobalAstMap (List.fromFoldable (Map.values available)))

toIdentMap :: Array Proof.LiveDeclsEntry -> Map String (Set String)
toIdentMap entries = Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) entries)

buildPreparedModules
  :: InlineDirectiveMap -> List (Module Ann) -> CodegenMetadata -> Ref.Ref (Set String)
  -> Maybe String -> Projection -> Boolean -> Map String String -> PreparedModules
buildPreparedModules directives preparedModules metadata demands mainModule projection devMode preparedSourceHashes =
  { directives, modules: preparedModules, metadata, exportedGlobalTypes: Nothing, metadataUnchanged: true
  , metadataDemands: Just (\keys -> Ref.modify_ (Set.union keys) demands)
  , mainModules: case mainModule of
      Just name -> [ name ]
      Nothing -> projection.mainModules
  , sources: map (\(Module value) -> { name: unwrap value.name, path: value.path, hasForeign: not (Map.isEmpty value.foreign) }) (Array.fromFoldable projection.modules)
  , frozenFfi: Nothing
  , devMode, sourceHashes: preparedSourceHashes
  }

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

prepareProjected
  :: Maybe MemoryTast -> Boolean -> Boolean -> Session -> Maybe String -> InlineDirectiveMap
  -> Map String String -> Proof.State -> String -> Module Ann -> Proof.ModuleProof
  -> Projection -> Maybe (Set String) -> Aff (Maybe PreparedCache)
prepareProjected mbMem devMode usePurlog session mainModule directives sourceHashes old current source@(Module changed) currentProof projection coverage = do
  demands <- liftEffect (Ref.new Set.empty)
  let
    index = Map.fromFoldable (map (\entry -> Tuple entry.name (Set.fromFoldable entry.keys)) old.index)
    payloads = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.payloads)
    bodyReads = Set.fromFoldable old.bodyReads
    mbLiveMap = map toIdentMap old.liveDecls
    mbEntryRoots = map toIdentMap old.entryRoots
    mbPostLiveMap = map toIdentMap old.postMonoLiveDecls
    mbPostEntryRoots = map toIdentMap old.postMonoEntryRoots
    filterLive name mod = case mbLiveMap of
      Nothing -> mod
      Just lm ->
        let live = fromMaybe Set.empty (Map.lookup name lm)
        in if usePurlog then
          let ext = fromMaybe Set.empty (mbEntryRoots >>= Map.lookup name)
          in TreeShake.filterModuleDeclsWithExports live ext mod
        else TreeShake.filterModuleDecls live mod
    filterPostMono name mod = case mbPostLiveMap of
      Nothing -> mod
      Just plm ->
        let
          live = fromMaybe Set.empty (Map.lookup name plm)
          ext = fromMaybe Set.empty (mbPostEntryRoots >>= Map.lookup name)
        in TreeShake.filterModuleDeclsWithExports live ext mod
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
        ast = buildAstMap available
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
          if Map.isEmpty index then pure (Just value)
          else map (filterPostMono name) <$> rewrite instantiations value
        _, _ -> pure Nothing
  rewritten <- materialize (unwrap changed.name)
  pure do
    changedPrepared <- rewritten
    let
      preparedModules = map (\header@(Module value) -> if value.name == changed.name then changedPrepared else header) projection.modules
      preparedSourceHashes = case mbLiveMap, mbEntryRoots of
        Just lm, Just er | usePurlog -> TreeShake.prunedSourceHashesWithExports lm er sourceHashes
        Just lm, _ -> TreeShake.prunedSourceHashes lm sourceHashes
        _, _ -> sourceHashes
      prepared = buildPreparedModules directives preparedModules projection.metadata demands mainModule projection devMode preparedSourceHashes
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
      , metadataProjection: Just projection, projectionDirty: false, projectionDelta: Nothing, updatedPayloads: Map.empty, materialize: Just materialize, liveDecls: mbLiveMap, entryRoots: mbEntryRoots, postMonoLiveDecls: mbPostLiveMap, postMonoEntryRoots: mbPostEntryRoots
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

-- Canonical specialization keys can contain very large nested type names.
-- Hash their complete strings with the same SHA-256 used by cache fingerprints.
hashedLookup :: Map String (Set String) -> SpecializationLookup
hashedLookup index name = (\keys key -> Set.member (Wire.hash key) keys) <$> Map.lookup name index

inIndex :: Map String (Set String) -> String -> String -> Boolean
inIndex idx qualName specKey = case Map.lookup qualName idx of
  Just keys -> Set.member (Wire.hash specKey) keys
  Nothing -> false

readOwn :: String -> Map String (Set String) -> Map String String -> String -> Aff (Maybe InstantiationMap)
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

prepareProjectedStructural
  :: Maybe MemoryTast -> Boolean -> Boolean -> Session -> Int -> Maybe String -> InlineDirectiveMap
  -> Map String String -> Proof.State -> String -> Module Ann -> Proof.ModuleProof -> Proof.ModuleProof
  -> Projection -> Maybe (Set String) -> Aff (Maybe PreparedCache)
prepareProjectedStructural mbMem devMode usePurlog session jobs mainModule directives sourceHashes old current source@(Module changed) previousProof currentProof projection coverage =
  if not devMode && isJust old.postMonoLiveDecls then pure Nothing
  else do
  let
    input :: StructuralInput
    input =
      { mbMem, devMode, usePurlog, session, jobs, mainModule, directives, sourceHashes
      , old, current, source, previousProof, currentProof, projection, coverage
      }
    changedName = unwrap changed.name
    oldIndex = Map.fromFoldable (map (\entry -> Tuple entry.name (Set.fromFoldable entry.keys)) old.index)
    oldPayloads = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.payloads)
    oldBodyReads = Set.fromFoldable old.bodyReads
    mbOldEntryRoots = map toIdentMap old.entryRoots
  case checkLiveDeclPreservation usePurlog changedName source previousProof old mbOldEntryRoots projection of
    Nothing -> pure Nothing
    Just liveCheck -> do
      demands <- liftEffect (Ref.new Set.empty)
      setup <- buildStructuralSetup input changedName mbOldEntryRoots liveCheck
      if devMode then
        pure (Just (prepareStructuralDev input demands setup))
      else do
        -- Release structural delta + delta monomorphization
        rawSources <- liftEffect (Ref.new (Map.singleton changedName source))
        sources <- liftEffect (Ref.new (Map.singleton changedName setup.activeChanged))
        let pool = { rawSources, sources, mbMem, session, sourceHashes, enrich: setup.enrich }
        mbAdded <- computeAddedInstantiations pool oldIndex changedName setup.activeChanged previousProof old
        case mbAdded of
          Nothing -> pure Nothing
          Just { curRawKeys, added } -> do
            deltaOutcome <- collectDeltaEligible pool jobs oldIndex added
            case deltaOutcome of
              Nothing -> pure Nothing
              Just { newEligible, deltaReads } -> do
                mbAffected <- rewriteAffectedModules pool changedName old oldIndex oldPayloads newEligible
                case mbAffected of
                  Nothing -> pure Nothing
                  Just affected ->
                    finalizeStructuralRelease input demands setup pool oldPayloads oldBodyReads curRawKeys newEligible deltaReads affected

checkLiveDeclPreservation :: Boolean -> String -> Module Ann -> Proof.ModuleProof -> Proof.State -> Maybe (Map String (Set String)) -> Projection -> Maybe LiveCheckResult
checkLiveDeclPreservation usePurlog changedName source previousProof old mbOldEntryRoots projection =
  case old.liveDecls, mbOldEntryRoots of
    Nothing, _ -> Just { mbLiveMap: Nothing, liveExtRefs: [] }
    Just oldLiveEntries, Just rootMap ->
      let
        oldLiveMap = toIdentMap oldLiveEntries
        rootsM = fromMaybe Set.empty (Map.lookup changedName rootMap)
        localLiveM = TreeShake.localLiveDeclsWith usePurlog rootsM source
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
        targetMap = if usePurlog then rootMap else oldLiveMap
        addedValid = Array.all (\ref ->
          let
            dstMod = owner ref
            dstIdent = identOf ref
          in
            Set.member dstIdent (fromMaybe Set.empty (Map.lookup dstMod targetMap))
              || Set.member ref allForeigns)
          (Set.toUnfoldable addedExt :: Array String)
      in
        if Set.isEmpty removedExt && addedValid then
          Just { mbLiveMap: Just (Map.insert changedName localLiveM oldLiveMap), liveExtRefs: newExtRefsM }
        else Nothing
    _, _ -> Nothing

buildStructuralSetup :: StructuralInput -> String -> Maybe (Map String (Set String)) -> LiveCheckResult -> Aff StructuralSetup
buildStructuralSetup input changedName mbOldEntryRoots { mbLiveMap, liveExtRefs } = do
  changedInterface <- liftEffect (moduleInterface input.source)
  let
    filterLive name mod = case mbLiveMap of
      Nothing -> mod
      Just lm ->
        let live = fromMaybe Set.empty (Map.lookup name lm)
        in if input.usePurlog then
          let ext = fromMaybe Set.empty (mbOldEntryRoots >>= Map.lookup name)
          in TreeShake.filterModuleDeclsWithExports live ext mod
        else TreeShake.filterModuleDecls live mod
    usageCleared = case input.mbMem of
      Just mem -> mem.sourceUsageCleared
      Nothing -> false
    stripUsage = if usageCleared then identity else invalidateSourceUsageModule
    enrich name = stripUsage <<< addClassDataDeclarations <<< filterLive name
    activeChanged = enrich changedName input.source
    projDelta =
      { moduleName: changedName
      , moduleHeader: Proof.compactHeader activeChanged
      , interfaceHash: changedInterface
      , globalTypes: buildGlobalTypes [ input.source ]
      }
    updatedProjection = Projection.applyDelta projDelta input.projection
    preparedSourceHashes = case mbLiveMap, mbOldEntryRoots of
      Just lm, Just er | input.usePurlog -> TreeShake.prunedSourceHashesWithExports lm er input.sourceHashes
      Just lm, _ -> TreeShake.prunedSourceHashes lm input.sourceHashes
      _, _ -> input.sourceHashes
    encodedLiveDecls = map (\lm -> map (\(Tuple name idents) -> { name, idents: Set.toUnfoldable idents }) (Map.toUnfoldable lm :: Array _)) mbLiveMap
  pure
    { changedName, mbOldEntryRoots, mbLiveMap, liveExtRefs, enrich, activeChanged
    , projDelta, updatedProjection, preparedSourceHashes, encodedLiveDecls
    }

prepareStructuralDev :: StructuralInput -> Ref.Ref (Set String) -> StructuralSetup -> PreparedCache
prepareStructuralDev input demands setup =
  let
    Module changed = input.source
    materialize name = map (setup.enrich name) <$> readSource input.mbMem input.session input.sourceHashes name
    preparedModules = map (\header@(Module value) -> if value.name == changed.name then setup.activeChanged else header) input.projection.modules
    updatedCurrentProof = input.currentProof { liveExternalRefs = setup.liveExtRefs }
    prepared = buildPreparedModules input.directives preparedModules setup.updatedProjection.metadata demands input.mainModule input.projection input.devMode setup.preparedSourceHashes
    proof = input.old
      { snapshot = input.current
      , sources = map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable input.sourceHashes :: Array _)
      , modules = map (\entry -> if entry.name == setup.changedName then updatedCurrentProof else entry) input.old.modules
      , liveDecls = setup.encodedLiveDecls
      }
  in
    { prepared, devMode: input.devMode, sourceHashes: input.sourceHashes, sourceModules: setup.updatedProjection.modules, sourceInterfaces: setup.updatedProjection.interfaces
    , compactSourceDelta: Just setup.changedName
    , mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads: Set.empty, rawSpecs: Map.empty, missedSpecs: Map.empty }
    , reusable: Set.delete setup.changedName (Map.keys input.sourceHashes)
    , proof: Just proof, metadataDemandKeys: Just demands, metadataCoverage: input.coverage
    , metadataProjection: Just setup.updatedProjection, projectionDirty: true, projectionDelta: Just setup.projDelta, updatedPayloads: Map.empty, materialize: Just materialize, liveDecls: setup.mbLiveMap, entryRoots: setup.mbOldEntryRoots, postMonoLiveDecls: Nothing, postMonoEntryRoots: Nothing
    }

loadIntoPool :: SourcePool -> String -> Aff (Maybe (Module Ann))
loadIntoPool pool name = do
  available <- liftEffect (Ref.read pool.sources)
  case Map.lookup name available of
    Just value -> pure (Just value)
    Nothing -> do
      raw <- readSource pool.mbMem pool.session pool.sourceHashes name
      case raw of
        Just orig -> do
          let enriched = pool.enrich name orig
          liftEffect do
            Ref.modify_ (Map.insert name orig) pool.rawSources
            Ref.modify_ (Map.insert name enriched) pool.sources
          pure (Just enriched)
        Nothing -> pure Nothing

loadSetIntoPool :: SourcePool -> Set String -> Aff Boolean
loadSetIntoPool pool names = do
  available <- liftEffect (Ref.read pool.sources)
  let pending = Set.filter (\n -> Map.member n pool.sourceHashes && not (Map.member n available)) names
  if Set.isEmpty pending then pure true
  else case pool.mbMem of
    Just mem -> do
      let pendingArr = Set.toUnfoldable pending :: Array String
      batch <- mem.loadMany pendingArr
      liftEffect do
        Ref.modify_ (\m -> foldl (\acc (Tuple k v) -> Map.insert k v acc) m (Map.toUnfoldable batch :: Array _)) pool.rawSources
        Ref.modify_ (\m -> foldl (\acc (Tuple k v) -> Map.insert k (pool.enrich k v) acc) m (Map.toUnfoldable batch :: Array _)) pool.sources
      pure (Array.all (\n -> Map.member n batch) pendingArr)
    Nothing -> do
      loaded <- traverse (loadIntoPool pool) (Set.toUnfoldable pending :: Array String)
      pure (Array.all isJust loaded)

computeAddedInstantiations :: SourcePool -> Map String (Set String) -> String -> Module Ann -> Proof.ModuleProof -> Proof.State -> Aff (Maybe { curRawKeys :: Array String, added :: InstantiationMap })
computeAddedInstantiations pool oldIndex changedName activeChanged previousProof old = do
  -- Load modules directly referenced by the edited module so collectInstantiations has exact bAnn.type
  okRefs <- loadSetIntoPool pool (referencedModules activeChanged)
  if not okRefs then pure Nothing
  else do
    available0 <- liftEffect (Ref.read pool.sources)
    let
      ast0 = buildAstMap available0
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
            let allOldRaw = foldl (\acc mp -> foldl (flip Set.insert) acc mp.rawSpecs) Set.empty old.modules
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
      pure (Just { curRawKeys, added })

collectDeltaEligible :: SourcePool -> Int -> Map String (Set String) -> InstantiationMap -> Aff (Maybe { newEligible :: InstantiationMap, deltaReads :: Set String })
collectDeltaEligible pool jobs oldIndex added
  | Map.isEmpty added = pure (Just { newEligible: Map.empty, deltaReads: Set.empty })
  -- If the previous build had zero specializations, unchanged modules
  -- skipped missedSpec tracking; fall back to full preparation.
  | Map.isEmpty oldIndex = pure Nothing
  | otherwise = do
      res <- go added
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
  where
  go currentInsts = do
    avail <- liftEffect (Ref.read pool.sources)
    if Map.size avail > 256 then pure Nothing
    else do
      let ownerMods = Set.map owner (Map.keys currentInsts)
      ok1 <- loadSetIntoPool pool ownerMods
      if not ok1 then pure Nothing
      else do
        avail1 <- liftEffect (Ref.read pool.sources)
        let
          ownerRefs = foldl (\acc mn -> case Map.lookup mn avail1 of
            Just m -> Set.union acc (referencedModules m)
            Nothing -> acc) Set.empty ownerMods
        ok2 <- loadSetIntoPool pool ownerRefs
        if not ok2 then pure Nothing
        else do
          avail2 <- liftEffect (Ref.read pool.sources)
          if Map.size avail2 > 256 then pure Nothing
          else do
            let
              ast = buildAstMap avail2
              isElig qualName = case Map.lookup (owner qualName) avail2 of
                Just mod -> isEligibleInModule mod qualName
                Nothing -> false
            collected <- transitiveCollectEligibleWithReads isElig (runPreparationJobs jobs) ast currentInsts
            let
              extraMods = Set.union (Set.map owner collected.bodyReads) (Set.map owner (Map.keys collected.instantiations))
              pending = Set.filter (\n -> Map.member n pool.sourceHashes && not (Map.member n avail2)) extraMods
            if Set.isEmpty pending then
              pure (Just { instantiations: collected.instantiations, bodyReads: collected.bodyReads, isElig })
            else do
              ok3 <- loadSetIntoPool pool pending
              if ok3 then go collected.instantiations else pure Nothing

rewriteAffectedModules :: SourcePool -> String -> Proof.State -> Map String (Set String) -> Map String String -> InstantiationMap -> Aff (Maybe AffectedOutcome)
rewriteAffectedModules pool changedName old oldIndex oldPayloads newEligible = do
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
    okAff <- loadSetIntoPool pool affectedSet
    if not okAff then pure Nothing
    else do
      -- Build updated own-instantiation maps for affected modules
      ownPairs <- traverse (\name -> do
        baseOwn <- readOwn pool.session.cacheRoot oldIndex oldPayloads name
        let extraOwn = fromMaybe Map.empty (Map.lookup name newByOwner)
        pure (map (\b -> Tuple name (mergeInstantiationMaps extraOwn b)) baseOwn))
        (Set.toUnfoldable affectedSet :: Array String)
      case traverse identity ownPairs of
        Nothing -> pure Nothing
        Just ownList -> do
          let
            ownByAffected = Map.fromFoldable ownList
            updatedPayloads = Map.filterKeys (\name -> Set.member name newOwners) ownByAffected
            rewriteOne own actual = do
              avail <- liftEffect (Ref.read pool.sources)
              let
                ast = buildAstMap avail
                isElig qualName = case Map.lookup (owner qualName) avail of
                  Just mod -> isEligibleInModule mod qualName
                  Nothing -> false
                res = trackMissedLookup isElig ast (hashedLookup updatedIndex) own actual
                pending = Set.filter (\n -> Map.member n pool.sourceHashes && not (Map.member n avail)) (Set.map owner res.bodyReads)
              if Set.isEmpty pending then pure (Just res)
              else do
                ok <- loadSetIntoPool pool pending
                if ok then rewriteOne own actual else pure Nothing
          rewrittenAffected <- traverse (\name -> do
            mod <- loadIntoPool pool name
            let own = fromMaybe Map.empty (Map.lookup name ownByAffected)
            case mod of
              Nothing -> pure Nothing
              Just actual ->
                if Map.isEmpty updatedIndex then
                  pure (Just (Tuple name { mod: actual, bodyReads: Set.empty, missed: [] }))
                else
                  map (Tuple name) <$> rewriteOne own actual)
            (Set.toUnfoldable affectedSet :: Array String)
          case traverse identity rewrittenAffected of
            Nothing -> pure Nothing
            Just affResults -> do
              -- Fixed-point closure self-check when new eligible specs were added:
              -- verify no affected rewritten module exposes an unindexed eligible spec.
              availFinal <- liftEffect (Ref.read pool.sources)
              let
                astFinal = buildAstMap availFinal
                isEligFinal qualName = case Map.lookup (owner qualName) availFinal of
                  Just mod -> isEligibleInModule mod qualName
                  Nothing -> false
                closureOK =
                  if Map.isEmpty newEligible then true
                  else Array.all (\(Tuple _ res) ->
                    let postRaw = collectInstantiations astFinal Map.empty res.mod
                    in
                      foldlWithIndex (\qualName ok typeMap ->
                        ok && (if not (isEligFinal qualName) then true
                          else foldlWithIndex (\specKey ok2 info ->
                            ok2 && (hasUninstantiatedTypeVars info.instType || inIndex updatedIndex qualName specKey)) true typeMap))
                        true postRaw) affResults
              if not closureOK then pure Nothing
              else pure (Just { affectedSet, updatedIndex, updatedPayloads, affResults })

finalizeStructuralRelease
  :: StructuralInput -> Ref.Ref (Set String) -> StructuralSetup -> SourcePool -> Map String String
  -> Set String -> Array String -> InstantiationMap -> Set String -> AffectedOutcome -> Aff (Maybe PreparedCache)
finalizeStructuralRelease input demands setup pool oldPayloads oldBodyReads curRawKeys newEligible deltaReads affected = do
  let
    affPreparedMap = Map.fromFoldable (map (\(Tuple name res) -> Tuple name res.mod) affected.affResults)
    affMissedMap = Map.fromFoldable (map (\(Tuple name res) -> Tuple name res.missed) affected.affResults)
    allNewReads = foldl (\acc (Tuple _ res) -> Set.union acc res.bodyReads) deltaReads affected.affResults
    combinedBodyReads = Set.union oldBodyReads allNewReads
    newlyAddedReads = Set.difference combinedBodyReads oldBodyReads
    newWatched = Set.union combinedBodyReads (Set.fromFoldable (Map.keys affected.updatedIndex))
    newlyWatched = Set.difference newWatched (Set.union oldBodyReads (Set.fromFoldable (map _.name input.old.index)))
    -- Ensure every newly watched binding owner is loaded so its binding hash enters proof.json
    newlyWatchedOwners = Set.filter (\n -> Map.member n input.sourceHashes) (Set.map owner newlyWatched)
  okWatch <- loadSetIntoPool pool newlyWatchedOwners
  if not okWatch then pure Nothing
  else do
    rawMap <- liftEffect (Ref.read pool.rawSources)
    extraBindingHashes <- liftEffect $
      if Set.isEmpty newlyWatched then pure Map.empty
      else do
        pairs <- traverse (\ownerMod -> case Map.lookup ownerMod rawMap of
          Just origMod -> Tuple ownerMod <$> Proof.hashModuleBindings newlyWatched origMod
          Nothing -> pure (Tuple ownerMod [])) (Set.toUnfoldable newlyWatchedOwners :: Array String)
        pure (Map.fromFoldable pairs)
    updatedChangedBindings <- liftEffect $
      if Set.isEmpty newlyAddedReads && Map.isEmpty newEligible then pure input.currentProof.bindings
      else Proof.hashModuleBindings newWatched input.source
    let
      mergeBindings existing addedB =
        let
          existingMap = Map.fromFoldable (map (\b -> Tuple b.name b.hash) existing)
          mergedMap = foldl (\m b -> Map.insert b.name b.hash m) existingMap addedB
        in
          map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable mergedMap :: Array _)
      updatedProofModules = map (\entry ->
        if entry.name == setup.changedName then
          input.currentProof
            { bindings = updatedChangedBindings
            , rawSpecs = curRawKeys
            , missedSpecs = fromMaybe [] (Map.lookup setup.changedName affMissedMap)
            , liveExternalRefs = setup.liveExtRefs
            }
        else
          let
            e1 = case Map.lookup entry.name extraBindingHashes of
              Just extra | not (Array.null extra) -> entry { bindings = mergeBindings entry.bindings extra }
              _ -> entry
            e2 = case Map.lookup entry.name affMissedMap of
              Just missed -> e1 { missedSpecs = missed }
              Nothing -> e1
          in e2) input.old.modules
      rewriteReusable own actual = do
        avail <- liftEffect (Ref.read pool.sources)
        let
          ast = buildAstMap avail
          Tuple result reads = monomorphizeWithReads ast (hashedLookup affected.updatedIndex) own actual
          pending = Set.filter (\n -> Map.member n input.sourceHashes && not (Map.member n avail)) (Set.map owner reads)
        if not (Set.isEmpty (Set.difference reads combinedBodyReads)) then pure Nothing
        else if Set.isEmpty pending then pure (Just result)
        else do
          ok <- loadSetIntoPool pool pending
          if ok then rewriteReusable own actual else pure Nothing
      materialize name = case Map.lookup name affPreparedMap of
        Just ready -> pure (Just ready)
        Nothing -> do
          actual <- loadIntoPool pool name
          own <- readOwn input.session.cacheRoot affected.updatedIndex oldPayloads name
          case actual, own of
            Just value, Just instantiations ->
              if Map.isEmpty affected.updatedIndex then pure (Just value) else rewriteReusable instantiations value
            _, _ -> pure Nothing
      preparedModules = map (\header@(Module value) ->
        fromMaybe header (Map.lookup (unwrap value.name) affPreparedMap)) input.projection.modules
      updatedIndexEntries = map (\(Tuple name keys) -> { name, keys: Set.toUnfoldable keys }) (Map.toUnfoldable affected.updatedIndex :: Array _)
      prepared = buildPreparedModules input.directives preparedModules setup.updatedProjection.metadata demands input.mainModule input.projection input.devMode setup.preparedSourceHashes
      proof = input.old
        { snapshot = input.current
        , sources = map (\(Tuple name hash) -> { name, hash }) (Map.toUnfoldable input.sourceHashes :: Array _)
        , modules = updatedProofModules
        , index = updatedIndexEntries
        , bodyReads = Set.toUnfoldable combinedBodyReads
        , liveDecls = setup.encodedLiveDecls
        }
    pure $ Just
      { prepared, devMode: input.devMode, sourceHashes: input.sourceHashes, sourceModules: setup.updatedProjection.modules, sourceInterfaces: setup.updatedProjection.interfaces
      , compactSourceDelta: Just setup.changedName
      , mono: { globalAstMap: Map.empty, instantiations: Map.empty, bodyReads: combinedBodyReads, rawSpecs: Map.empty, missedSpecs: Map.empty }
      , reusable: Set.difference (Map.keys input.sourceHashes) affected.affectedSet
      , proof: Just proof, metadataDemandKeys: Just demands, metadataCoverage: input.coverage
      , metadataProjection: Just setup.updatedProjection, projectionDirty: true, projectionDelta: Just setup.projDelta, updatedPayloads: affected.updatedPayloads, materialize: Just materialize, liveDecls: setup.mbLiveMap, entryRoots: setup.mbOldEntryRoots, postMonoLiveDecls: Nothing, postMonoEntryRoots: Nothing
      }

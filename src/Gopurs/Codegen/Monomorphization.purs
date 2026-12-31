module Gopurs.Codegen.Monomorphization
  ( GlobalAstMap
  , MonoCache
  , monomorphize
  , buildGlobalAstMap
  , monomorphizeModules
  , monomorphizeModulesWith
  , monomorphizeModulesWithDispatch
  , monomorphizeModulesWithCache
  , collectForeignForwarders
  , isEligibleInModule
  , moduleExportedBarriers
  , rawSpecHashesForInstantiations
  , trackMissedLookup
  , hasSpecializableVariables
  , hasUninstantiatedTypeVars
  , decoderReaderBarriers
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.Identity (Identity(..))
import Data.List (List)
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Cache.Wire as Wire
import Gopurs.Metadata.GlobalTypes (buildGlobalTypes)
import Gopurs.Codegen.Monomorphization.ForeignForwarders as ForeignForwarders
import Gopurs.Metadata.NativeRecordArgs (candidateToShare)
import PureScript.Backend.Optimizer.CoreFn (Ann(..), Bind(..), Binder(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), ExprType(..), Ident(..), Literal(..), Meta(..), Module(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn.Usage (invalidateSourceUsageModule)
import PureScript.Backend.Optimizer.Directives as Directives
import PureScript.Backend.Optimizer.Directives.Defaults as DefaultDirectives
import PureScript.Backend.Optimizer.Monomorphize (Instantiation, InstantiationMap, SpecializationLookup, collectInstantiations)
import PureScript.Backend.Optimizer.Monomorphize as PBOMono
import PureScript.Backend.Optimizer.NativeMaps (insertStringImpl, stringCompare, unionWithStringImpl)
import PureScript.Backend.Optimizer.Semantics (EvalRef(..), InlineAccessor(..), InlineDirective(..))

type GlobalAstMap = Map String (Binding Ann)

type MonoCache =
  { globalAstMap :: GlobalAstMap
  , instantiations :: InstantiationMap
  , bodyReads :: Set String
  , rawSpecs :: Map String (Array String)
  , missedSpecs :: Map String (Array String)
  }

monomorphize :: GlobalAstMap -> InstantiationMap -> Module Ann -> Module Ann
monomorphize = PBOMono.monomorphize

-- These are late barriers: available bodies still participate in dictionary
-- evaluation and transitive discovery. Only intrinsicGlobals is removed from
-- the AST index itself, before collection can unfold it.
type SpecializationBarriers =
  { foreignGlobals :: Set String
  , foreignForwarders :: Set String
  , classMethodAccessors :: Set String
  , trivialConstructors :: Set String
  , dictFactories :: Set String
  , genericConstrained :: Set String
  , inlineExports :: Set String
  , sharedRecordWorkers :: Set String
  , decoderReaders :: Set String
  }

-- Receive the original global types and modules enriched with class declarations.
monomorphizeModules :: Map String ExprType -> List (Module Ann) -> List (Module Ann)
monomorphizeModules globalTypes inputModules = runIdentity do
  Tuple _ modules <- monomorphizeModulesUsing
    (\isEligible ast instantiations -> _.instantiations <$> PBOMono.transitiveCollectEligibleWithReads isEligible (\jobs -> Identity (map (_ $ unit) jobs)) ast instantiations)
    (\tasks -> pure (map (_ $ unit) tasks))
    (\_ ast instantiations mod -> monomorphize ast instantiations mod)
    identity
    globalTypes
    inputModules
  pure modules
  where
  runIdentity (Identity result) = result

-- The sequential entry point and Aff preparation share the same barriers and
-- final module ordering. Only the transitive collector is supplied by callers.
-- The final per-module rewrite stays inside the same `m` action: the
-- sequential lane evaluates one pure thunk at a time through
-- `monomorphizeModulesWithDispatch`.
monomorphizeModulesWith
  :: forall m
   . Monad m
  => (GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> Map String ExprType
  -> List (Module Ann)
  -> m (List (Module Ann))
monomorphizeModulesWith collectTransitive =
  monomorphizeModulesWithDispatch collectTransitive sequentialDispatch
  where
  sequentialDispatch tasks = pure (map (_ $ unit) tasks)

-- Same preparation pipeline as `monomorphizeModulesWith`, but the final
-- per-module rewrite is handed to `dispatch`. Every task is a pure thunk over
-- the same immutable `globalAstMap`/`instantiations` snapshots; a dispatcher
-- may evaluate them concurrently, but must return results in input order and
-- must not run a task before its `m` action is executed (`Aff` lanes rely on
-- `defer`), so re-running the action recomputes every module. Errors surface
-- through that action.
monomorphizeModulesWithDispatch
  :: forall m
   . Monad m
  => (GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> (Array (Unit -> Module Ann) -> m (Array (Module Ann)))
  -> Map String ExprType
  -> List (Module Ann)
  -> m (List (Module Ann))
monomorphizeModulesWithDispatch collectTransitive dispatch globalTypes inputModules = do
  Tuple _ modules <- monomorphizeModulesUsing (\_ ast instantiations -> collectTransitive ast instantiations) dispatch (\_ ast instantiations mod -> monomorphize ast instantiations mod) identity globalTypes inputModules
  pure modules

monomorphizeModulesWithCache
  :: forall m
   . Monad m
  => ((String -> Boolean) -> GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> (Array (Unit -> { mod :: Module Ann, bodyReads :: Set String, missed :: Array String }) -> m (Array { mod :: Module Ann, bodyReads :: Set String, missed :: Array String }))
  -> Map String ExprType
  -> List (Module Ann)
  -> m (Tuple MonoCache (List (Module Ann)))
monomorphizeModulesWithCache collectTransitive dispatch globalTypes inputModules = do
  Tuple mono rewritten <- monomorphizeModulesUsing collectTransitive dispatch
    (\isEligible ast instantiations mod -> trackMissedLookup isEligible ast (PBOMono.specializationLookup instantiations) instantiations mod)
    (\mod -> { mod, bodyReads: Set.empty, missed: [] })
    globalTypes inputModules
  let
    bodyReads = foldl (\reads result -> Set.union reads result.bodyReads) Set.empty rewritten
    missedSpecs = foldl (\acc result ->
      if Array.null result.missed then acc
      else case result.mod of
        Module m -> Map.insert (unwrap m.name) result.missed acc) Map.empty rewritten
  pure (Tuple (mono { bodyReads = bodyReads, missedSpecs = missedSpecs }) (map _.mod rewritten))

trackMissedLookup
  :: (String -> Boolean)
  -> GlobalAstMap
  -> SpecializationLookup
  -> InstantiationMap
  -> Module Ann
  -> { mod :: Module Ann, bodyReads :: Set String, missed :: Array String }
trackMissedLookup isEligible ast baseLookup ownInstantiations mod = unsafePerformEffect do
  missedRef <- Ref.new Set.empty
  let
    lookup name =
      if not (isEligible name) then Nothing
      else case baseLookup name of
        Just hasSpec -> Just \specKey ->
          if hasSpec specKey then true
          else unsafePerformEffect do
            Ref.modify_ (Set.insert (Wire.hash (name <> "\x00" <> specKey))) missedRef
            pure false
        Nothing -> Just \specKey -> unsafePerformEffect do
          Ref.modify_ (Set.insert (Wire.hash (name <> "\x00" <> specKey))) missedRef
          pure false
  case PBOMono.monomorphizeWithReads ast lookup ownInstantiations mod of
    Tuple result bodyReads -> do
      missed <- Ref.read missedRef
      pure { mod: result, bodyReads, missed: Set.toUnfoldable missed }

positiveInlineRefNames :: Map EvalRef (Map InlineAccessor InlineDirective) -> Set String
positiveInlineRefNames = foldlWithIndex addRef Set.empty
  where
  addRef ref acc accMap = case ref, Map.lookup InlineRef accMap of
    EvalExtern (Qualified (Just (ModuleName mn)) (Ident name)), Just InlineAlways ->
      Set.insert (mn <> "." <> name) acc
    EvalExtern (Qualified (Just (ModuleName mn)) (Ident name)), Just (InlineArity _) ->
      Set.insert (mn <> "." <> name) acc
    _, _ -> acc

-- Bindings with positive PBO @inline directives (always / arity=N) must remain
-- un-cloned so PBO retains their directive key and inlines them at call sites
-- rather than pulling downstream caller dictionaries backward into upstream modules.
defaultInlineDirectiveBarriers :: Set String
defaultInlineDirectiveBarriers =
  positiveInlineRefNames (Directives.parseDirectiveFile DefaultDirectives.defaultDirectives).directives

collectInlineExportBarriers :: List (Module Ann) -> Set String
collectInlineExportBarriers = foldl addMod Set.empty
  where
  addMod acc (Module mod) =
    let parsed = Directives.parseDirectiveHeader mod.name mod.comments
    in Set.union acc (positiveInlineRefNames parsed.exports)

decoderReaderBarriers :: Set String
decoderReaderBarriers = Set.union defaultInlineDirectiveBarriers $ Set.fromFoldable
  [ "Data.Argonaut.Decode.Combinators.getField"
  , "Data.Argonaut.Decode.Combinators.getFieldOptional"
  , "Data.Argonaut.Decode.Combinators.getFieldOptional'"
  -- Keep Argonaut decoder dictionary builders un-specialized so DecoderSchemas
  -- recognizes standard schemas and emits streaming decoders.
  , "Data.Argonaut.Decode.Class.decodeRecord"
  , "Data.Argonaut.Decode.Class.decodeArray"
  , "Data.Argonaut.Decode.Class.decodeJsonInt"
  , "Data.Argonaut.Decode.Class.decodeJsonNumber"
  , "Data.Argonaut.Decode.Class.decodeJsonString"
  , "Data.Argonaut.Decode.Class.decodeJsonBoolean"
  , "Data.Argonaut.Decode.Class.decodeJsonJson"
  , "Data.Argonaut.Decode.Class.decodeJsonMaybe"
  , "Data.Argonaut.Decode.Class.gDecodeJsonCons"
  , "Data.Argonaut.Decode.Class.gDecodeJsonNil"
  , "Data.Argonaut.Decode.Class.decodeFieldId"
  , "Data.Argonaut.Decode.Class.decodeFieldMaybe"
  -- Inline-always class-method accessors and primitive comparison wrappers
  -- must stay at call sites so same-module dictionary dependencies remain
  -- visible to BindingGroups topological sorting and foreignSemantics fires.
  , "Data.Ord.compare"
  , "Data.Ord.lessThan"
  , "Data.Ord.greaterThan"
  , "Data.Ord.lessThanOrEq"
  , "Data.Ord.greaterThanOrEq"
  , "Data.Eq.eq"
  , "Data.Eq.notEq"
  , "Data.Semiring.add"
  , "Data.Semiring.mul"
  , "Data.Semiring.zero"
  , "Data.Semiring.one"
  , "Data.Ring.sub"
  -- Keep container/monadic bulk intrinsics at call sites so explicit
  -- Ord/Foldable/Monad/Traversable/MonadRec dictionaries remain visible to
  -- FoldableOps/MapOps/ArrayTraverse/RefLoopRegions.
  , "Data.Foldable.foldM"
  , "Data.Traversable.traverse"
  , "Data.TraversableWithIndex.traverseWithIndex"
  , "Control.Monad.Rec.Class.tailRecM"
  , "Effect.Exception.try"
  , "Data.Map.Internal.compareInt"
  , "Data.Map.Internal.lookup"
  , "Data.Map.Internal.member"
  , "Data.Map.Internal.insert"
  , "Data.Map.Internal.insertWith"
  , "Data.Map.Internal.delete"
  , "Data.Map.Internal.union"
  , "Data.Map.Internal.unionWith"
  , "Data.Map.Internal.intersection"
  , "Data.Map.Internal.difference"
  , "Data.Map.Internal.filterWithKey"
  , "Data.Map.Internal.fromFoldableWith"
  , "Data.Map.Internal.alter"
  , "Data.Set.member"
  , "Data.Set.insert"
  , "Data.Set.delete"
  , "Data.Set.union"
  , "Data.Set.intersection"
  , "Data.Set.difference"
  -- Keep Generic and Data.List bulk operations visible to GenericFusion/ListOps.
  , "Data.Eq.Generic.genericEq"
  , "Data.Ord.Generic.genericCompare"
  , "Data.Show.Generic.genericShow"
  , "Data.List.sortBy"
  , "Data.List.sort"
  , "Data.List.nub"
  , "Data.List.nubBy"
  , "Data.List.nubEq"
  , "Data.List.nubByEq"
  , "Data.List.groupBy"
  , "Data.List.group"
  , "Data.List.groupAll"
  , "Data.List.groupAllBy"
  , "Data.List.zipWith"
  , "Data.List.filter"
  , "Data.List.reverse"
  , "Data.List.Types.listMap"
  , "Data.Array.mapMaybe"
  , "Data.Array.nub"
  , "Data.Array.nubBy"
  , "Data.Array.nubEq"
  , "Data.Array.sort"
  , "Data.Array.sortBy"
  , "Data.Foldable.find"
  , "Data.Foldable.findMap"
  , "Foreign.Object.filter"
  , "Foreign.Object.filterWithKey"
  -- Keep Semigroupoid composition at call sites so CallExprs, RecordBuilderFusion
  -- and CodePointFold fuse them directly instead of pulling hundreds of downstream
  -- references into module #1 (Control.Semigroupoid), and avoid cloning the
  -- always-inlined IsSymbol$Dict constructor for every record field symbol.
  , "Control.Semigroupoid.compose"
  , "Control.Semigroupoid.composeFlipped"
  , "Data.Symbol.IsSymbol$Dict"
  , "Record.Builder.build"
  , "Record.Builder.insert"
  , "Record.Builder.modify"
  , "Record.Builder.delete"
  , "Record.Builder.rename"
  , "Record.Builder.merge"
  , "Record.Builder.union"
  , "Record.Builder.disjointUnion"
  ]

monomorphizeModulesUsing
  :: forall m result
   . Monad m
  => ((String -> Boolean) -> GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> (Array (Unit -> result) -> m (Array result))
  -> ((String -> Boolean) -> GlobalAstMap -> InstantiationMap -> Module Ann -> result)
  -> (Module Ann -> result)
  -> Map String ExprType
  -> List (Module Ann)
  -> m (Tuple MonoCache (List result))
monomorphizeModulesUsing collectTransitive dispatch rewrite unchanged globalTypes inputModules = do
  let
    -- Source identities and usage proofs belong to the exported CoreFn.
    -- Specialization copies bindings; analyze the final IR afresh instead.
    modules = map invalidateSourceUsageModule inputModules
    -- Keep negate's dictionary until its signed-zero intrinsic is recognized.
    -- Other known definitions must remain available for static evaluation.
    intrinsicGlobals = Set.singleton "Data.Ring.negate"
    globalAstMap = Map.filterKeys (not <<< flip Set.member intrinsicGlobals) (buildGlobalAstMap modules)
    -- Row-only readers can share one native worker across record shapes. The
    -- emitter rechecks their uses after PBO; other polymorphism stays eligible.
    barriers =
      { foreignGlobals: Set.union intrinsicGlobals (collectForeignGlobals modules)
      , foreignForwarders: collectForeignForwarders modules
      , classMethodAccessors: collectClassMethodAccessors modules
      , trivialConstructors: collectTrivialConstructors modules
      , dictFactories: collectDictFactories modules
      , genericConstrained: collectGenericConstrained modules
      , inlineExports: collectInlineExportBarriers modules
      , sharedRecordWorkers: Map.keys (Map.filter candidateToShare globalAstMap)
      -- These canonical Argonaut wrappers expose the actual decoder dictionary
      -- to PBO, BorrowedObjects and DecoderSchemas. Cloning them embeds closed
      -- dictionaries in imported workers and hides that proof from callers.
      -- Keep their bodies available during collection and ordinary inlining.
      , decoderReaders: decoderReaderBarriers
      }
    -- Preserve exact fold order while recording each module's raw specialization keys.
    mergeInst :: Instantiation -> Instantiation -> Instantiation
    mergeInst first next = first { callers = Set.union first.callers next.callers }
    rawCollected = foldl
      (\acc mod@(Module m) ->
        let
          modRaw = collectInstantiations globalAstMap Map.empty mod
          modKeys = rawSpecHashesForInstantiations globalAstMap modRaw
          merged = unionWithStringImpl stringCompare (unionWithStringImpl stringCompare mergeInst) modRaw acc.insts
        in
          { insts: merged
          , rawSpecs: if Array.null modKeys then acc.rawSpecs else Map.insert (unwrap m.name) modKeys acc.rawSpecs
          })
      { insts: Map.empty, rawSpecs: Map.empty }
      modules
    rawInstantiations = rawCollected.insts
    rawSpecs = rawCollected.rawSpecs
  -- PBO owns the immutable round snapshots, ordered merge and fixed point. Do
  -- not filter its inputs: excluded definitions can expose eligible callees,
  -- while `isEligible` prevents embedding excluded names as specialized callees
  -- inside other specializations' static arguments.
  let isEligible = eligible globalTypes barriers
  transitiveInstantiations <- collectTransitive isEligible globalAstMap rawInstantiations
  -- Normalize instantiations before cold-build rewriting so Cold builds and
  -- lazy Projected.materialize (which reloads normalized on-disk payloads)
  -- produce identical CoreFn trees and Wire.hashV2 fingerprints even when
  -- static arguments carry phantom Row types (e.g. Run, Variant).
  let instantiations = map (map PBOMono.normalizeInstantiation) (Map.filterKeys isEligible transitiveInstantiations)
  if Map.isEmpty instantiations then
    pure (Tuple { globalAstMap, instantiations, bodyReads: Set.empty, rawSpecs, missedSpecs: Map.empty } (map unchanged modules))
  else do
    -- One independent task per module, in the caller's order. The dispatcher
    -- owns scheduling only; it must return the array in this same order.
    rewritten <- dispatch
      ( map
          (\coreFnModule _ -> rewrite isEligible globalAstMap instantiations coreFnModule)
          (Array.fromFoldable modules)
      )
    pure (Tuple { globalAstMap, instantiations, bodyReads: Set.empty, rawSpecs, missedSpecs: Map.empty } (List.fromFoldable rewritten))

hasUninstantiatedTypeVars :: ExprType -> Boolean
hasUninstantiatedTypeVars = go Set.empty
  where
  go bound = case _ of
    TypeVar v -> not (Set.member v bound) && String.take 1 v == String.toLower (String.take 1 v) && v /= "gopurs_runtime.Value"
    Func args ret -> Array.any (go bound) args || go bound ret
    Array t -> go bound t
    Record row -> go bound row
    Row props tail ->
      let tailHas = case tail of
            Nothing -> false
            Just t -> go bound t
      in Array.any (\(Tuple _ v) -> go bound v) props || tailHas
    TypeApp c args -> go bound c || Array.any (go bound) args
    ForAll _ body -> go bound body
    TypeLam vars body -> go (foldl (flip Set.insert) bound vars) body
    ConstrainedType constraints body -> Array.any (\(Tuple _ a) -> Array.any (go bound) a) constraints || go bound body
    ADT _ _ args -> Array.any (go bound) args
    Any -> true
    _ -> false

rawSpecHashesForInstantiations :: GlobalAstMap -> InstantiationMap -> Array String
rawSpecHashesForInstantiations ast insts =
  Set.toUnfoldable $ foldlWithIndex
    (\qualName acc typeMap ->
      if not (Map.member qualName ast) then acc
      else foldlWithIndex
        (\specKey inner info ->
          if hasUninstantiatedTypeVars info.instType then inner
          else Set.insert (Wire.hash (qualName <> "\x00" <> specKey)) inner)
        acc typeMap)
    Set.empty insts

-- Per-module specialization barrier summary for exported bindings: if an
-- exported binding enters or leaves foreignForwarders/sharedRecordWorkers,
-- callers in other modules could change eligibility.
moduleExportedBarriers :: Module Ann -> { forwarders :: Array String, classAccessors :: Array String, trivialConstructors :: Array String, dictFactories :: Array String, genericConstrained :: Array String, inlineExports :: Array String, sharedWorkers :: Array String }
moduleExportedBarriers mod@(Module m) =
  let
    exported = Set.fromFoldable (map (\ident -> unwrap m.name <> "." <> unwrap ident) m.exports)
    single = List.singleton mod
    forwarders = Set.intersection exported (collectForeignForwarders single)
    classAccessors = Set.intersection exported (collectClassMethodAccessors single)
    trivialConstructors = Set.intersection exported (collectTrivialConstructors single)
    dictFactories = Set.intersection exported (collectDictFactories single)
    genericConstrained = Set.intersection exported (collectGenericConstrained single)
    inlineExports = Set.intersection exported (collectInlineExportBarriers single)
    ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap single)
    sharedWorkers = Set.intersection exported (Map.keys (Map.filter candidateToShare ast))
  in
    { forwarders: Set.toUnfoldable forwarders
    , classAccessors: Set.toUnfoldable classAccessors
    , trivialConstructors: Set.toUnfoldable trivialConstructors
    , dictFactories: Set.toUnfoldable dictFactories
    , genericConstrained: Set.toUnfoldable genericConstrained
    , inlineExports: Set.toUnfoldable inlineExports
    , sharedWorkers: Set.toUnfoldable sharedWorkers
    }

-- Exact local specialization eligibility for a binding owned by the given module.
-- Derives types directly from the owner module so lazy globalTypes capsules are
-- never forced during structural delta preparation.
isEligibleInModule :: Module Ann -> String -> Boolean
isEligibleInModule mod name =
  let
    single = List.singleton mod
    ast = Map.delete "Data.Ring.negate" (buildGlobalAstMap single)
    modTypes = buildGlobalTypes [ mod ]
    foreignGlobals = Set.insert "Data.Ring.negate" (collectForeignGlobals single)
    foreignForwarders = collectForeignForwarders single
    classMethodAccessors = collectClassMethodAccessors single
    trivialConstructors = collectTrivialConstructors single
    dictFactories = collectDictFactories single
    genericConstrained = collectGenericConstrained single
    inlineExports = collectInlineExportBarriers single
    sharedRecordWorkers = Map.keys (Map.filter candidateToShare ast)
  in
    not (Set.member name sharedRecordWorkers)
      && not (Set.member name decoderReaderBarriers)
      && not (Set.member name foreignForwarders)
      && not (Set.member name classMethodAccessors)
      && not (Set.member name trivialConstructors)
      && not (Set.member name dictFactories)
      && not (Set.member name genericConstrained)
      && not (Set.member name inlineExports)
      && not (Set.member name foreignGlobals)
      && case Map.lookup name modTypes of
        Just ty -> hasSpecializableVariables ty
        Nothing -> false

buildGlobalAstMap :: List (Module Ann) -> GlobalAstMap
buildGlobalAstMap = foldl addModuleBindings Map.empty

addModuleBindings :: GlobalAstMap -> Module Ann -> GlobalAstMap
addModuleBindings bindings (Module mod) =
  Array.foldl (addBind (unwrap mod.name)) bindings mod.decls

addBind :: String -> GlobalAstMap -> Bind Ann -> GlobalAstMap
addBind moduleName bindings = case _ of
  NonRec binding -> addBinding moduleName bindings binding
  Rec group -> Array.foldl (addBinding moduleName) bindings group

addBinding :: String -> GlobalAstMap -> Binding Ann -> GlobalAstMap
addBinding moduleName bindings binding@(Binding _ ident _) =
  insertStringImpl stringCompare (moduleName <> "." <> unwrap ident) binding bindings

collectForeignGlobals :: List (Module Ann) -> Set String
collectForeignGlobals = foldl addModuleForeignGlobals Set.empty

addModuleForeignGlobals :: Set String -> Module Ann -> Set String
addModuleForeignGlobals globals (Module mod) =
  let
    foreigns = Map.toUnfoldable mod.foreign :: Array (Tuple Ident (Maybe ExprType))
  in
    Array.foldl (addForeignGlobal (unwrap mod.name)) globals foreigns

addForeignGlobal :: String -> Set String -> Tuple Ident (Maybe ExprType) -> Set String
addForeignGlobal moduleName globals (Tuple (Ident name) _) =
  Set.insert (moduleName <> "." <> name) globals

-- Admission uses the original source type, never a use-site instantiation or
-- an annotation from a specialized copy. Missing types and explicit Any reject.
eligible :: Map String ExprType -> SpecializationBarriers -> String -> Boolean
eligible globalTypes barriers name =
  not (Set.member name barriers.sharedRecordWorkers)
    && not (Set.member name barriers.decoderReaders)
    && not (Set.member name barriers.foreignForwarders)
    && not (Set.member name barriers.classMethodAccessors)
    && not (Set.member name barriers.trivialConstructors)
    && not (Set.member name barriers.dictFactories)
    && not (Set.member name barriers.genericConstrained)
    && not (Set.member name barriers.inlineExports)
    && not (Set.member name barriers.foreignGlobals)
    && case Map.lookup name globalTypes of
      Just ty -> hasSpecializableVariables ty
      Nothing -> false

collectTrivialConstructors :: List (Module Ann) -> Set String
collectTrivialConstructors = foldl addModule Set.empty
  where
  addModule acc (Module mod) =
    let modName = unwrap mod.name
    in Array.foldl (addBind' modName) acc mod.decls
  addBind' modName acc = case _ of
    NonRec b -> addBinding' modName acc b
    Rec bs -> Array.foldl (addBinding' modName) acc bs
  addBinding' modName acc b@(Binding _ (Ident name) _) =
    if PBOMono.isPureConstructorOrNewtype b then Set.insert (modName <> "." <> name) acc else acc

-- Parameterized typeclass dictionary factories (`instance (C1, ...) => D (T ...)`)
-- construct a dictionary record from constraint arguments. Cloning them into
-- their upstream owner module pulls downstream dictionaries backward across the
-- module DAG and multiplies inductive instances (`Sum`, `Constructor`, `Cons`)
-- by O(constructors * types). Callers already materialize concrete dictionaries
-- locally and PBO/ClosedDictionaries specialize dictionary projections directly.
collectDictFactories :: List (Module Ann) -> Set String
collectDictFactories = foldl addModule Set.empty
  where
  addModule acc (Module mod) =
    let modName = unwrap mod.name
    in Array.foldl (addBind' modName) acc mod.decls
  addBind' modName acc = case _ of
    NonRec b -> addBinding' modName acc b
    Rec bs -> Array.foldl (addBinding' modName) acc bs
  addBinding' modName acc b@(Binding _ (Ident name) _) =
    if isDictFactory b then Set.insert (modName <> "." <> name) acc else acc

isDictFactory :: Binding Ann -> Boolean
isDictFactory (Binding (Ann bAnn) _ expr) = case bAnn.type of
  Nothing -> false
  Just ty -> case peelConstrainedAdt ty of
    Just nConstraints | nConstraints > 0 -> returnsDictLiteral nConstraints expr
    _ -> false
  where
  peelConstrainedAdt = case _ of
    ForAll _ inner -> peelConstrainedAdt inner
    ConstrainedType cs ret -> case ret of
      ADT _ _ _ -> Just (Array.length cs)
      TypeApp (ADT _ _ _) _ -> Just (Array.length cs)
      _ -> Nothing
    _ -> Nothing

  returnsDictLiteral 0 e = isDictCtorExpr e
  returnsDictLiteral n e = case e of
    ExprTypeApp _ inner _ -> returnsDictLiteral n inner
    ExprAbs _ _ body -> returnsDictLiteral (n - 1) body
    ExprLet _ _ body -> returnsDictLiteral n body
    _ -> false

  isDictCtorExpr = case _ of
    ExprTypeApp _ inner _ -> isDictCtorExpr inner
    ExprLet _ _ body -> isDictCtorExpr body
    ExprLit _ (LitRecord _) -> true
    ExprApp _ head (ExprLit _ (LitRecord _)) -> isDictConstructorHead head
    _ -> false

  isDictConstructorHead = case _ of
    ExprTypeApp _ inner _ -> isDictConstructorHead inner
    ExprConstructor _ _ _ _ -> true
    ExprVar (Ann hAnn) (Qualified _ (Ident n)) ->
      hAnn.meta == Just IsTypeClassConstructor || String.contains (Pattern "$Dict") n
    _ -> false

-- Functions constrained by `Data.Generic.Rep.Generic` receive inductive sum/product
-- representations (`Sum (Constructor ...) ...`). Keeping them at call sites
-- preserves visibility for GenericFusion and avoids pulling caller-specific
-- Generic trees backward into upstream library modules.
collectGenericConstrained :: List (Module Ann) -> Set String
collectGenericConstrained = foldl addModule Set.empty
  where
  addModule acc (Module mod) =
    let modName = unwrap mod.name
    in Array.foldl (addBind' modName) acc mod.decls
  addBind' modName acc = case _ of
    NonRec b -> addBinding' modName acc b
    Rec bs -> Array.foldl (addBinding' modName) acc bs
  addBinding' modName acc b@(Binding _ (Ident name) _) =
    if hasGenericConstraint b then Set.insert (modName <> "." <> name) acc else acc

hasGenericConstraint :: Binding Ann -> Boolean
hasGenericConstraint (Binding (Ann bAnn) _ _) = case bAnn.type of
  Just ty -> go ty
  Nothing -> false
  where
  go = case _ of
    ForAll _ inner -> go inner
    ConstrainedType cs _ -> Array.any (\(Tuple path _) -> path == [ "Data", "Generic", "Rep", "Generic" ]) cs
    _ -> false

-- Pure single-dictionary class-method accessors (`\dict -> dict.m` or
-- `\dict -> case dict of Dict r -> r.m`) are always inlined by PBO directly to
-- the concrete dictionary method. Cloning them into specialized wrappers hides
-- underlying foreign/intrinsic methods (e.g. `concatString`, `intAdd`, `ordInt`)
-- from downstream PBO foreignSemantics and Go intrinsic recognizers.
collectClassMethodAccessors :: List (Module Ann) -> Set String
collectClassMethodAccessors = foldl addAccessorModule Set.empty
  where
  addAccessorModule acc (Module mod) =
    let modName = unwrap mod.name
    in Array.foldl (addAccessorBind modName) acc mod.decls
  addAccessorBind modName acc = case _ of
    NonRec b -> addAccessorBinding modName acc b
    Rec bs -> Array.foldl (addAccessorBinding modName) acc bs
  addAccessorBinding modName acc (Binding _ (Ident name) body) =
    if isClassMethodAccessor body then Set.insert (modName <> "." <> name) acc else acc

isClassMethodAccessor :: Expr Ann -> Boolean
isClassMethodAccessor = case _ of
  ExprAbs _ dict body -> case body of
    ExprAccessor _ (ExprVar _ (Qualified Nothing v)) _ -> v == dict
    ExprCase _ [ ExprVar _ (Qualified Nothing scrut) ]
      [ CaseAlternative [ BinderConstructor _ _ _ [ BinderVar _ inner ] ]
          (Unconditional (ExprAccessor _ (ExprVar _ (Qualified Nothing v)) _))
      ] -> scrut == dict && v == inner
    _ -> false
  _ -> false

-- Retain the public recognition entry point for callers and contract tests.
collectForeignForwarders :: List (Module Ann) -> Set String
collectForeignForwarders = ForeignForwarders.collectForeignForwarders

-- Keep the source naming convention: uppercase opaque names and the runtime
-- Value placeholder are not specialization variables. Quantifiers alone do not
-- suffice; a variable must occur in the body, a row tail or a constraint argument.
hasSpecializableVariables :: ExprType -> Boolean
hasSpecializableVariables = go Set.empty
  where
  go bound = case _ of
    TypeVar v -> not (Set.member v bound) && String.take 1 v == String.toLower (String.take 1 v) && v /= "gopurs_runtime.Value"
    Func args ret -> anyTy bound args || go bound ret
    Array t -> go bound t
    Record row -> go bound row
    Row props tail ->
      let tailHas = case tail of
            Nothing -> false
            Just t -> go bound t
      in anyProp bound props || tailHas
    TypeApp c args -> go bound c || anyTy bound args
    ForAll _ body -> go bound body
    TypeLam vars body -> go (foldl (flip Set.insert) bound vars) body
    ConstrainedType constraints body -> anyCon bound constraints || go bound body
    Int -> false
    String -> false
    Char -> false
    Number -> false
    Boolean -> false
    Unit -> false
    TypeLevelString _ -> false
    ADT _ _ args -> anyTy bound args
    Any -> false

  anyTy bound xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just x -> if go bound x then true else loop (i + 1)

  anyProp bound xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just (Tuple _ v) -> if go bound v then true else loop (i + 1)

  anyCon bound xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just (Tuple _ a) -> if anyTy bound a then true else loop (i + 1)

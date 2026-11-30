module Gopurs.Monomorphization
  ( GlobalAstMap
  , MonoCache
  , monomorphize
  , buildGlobalAstMap
  , monomorphizeModules
  , monomorphizeModulesWith
  , monomorphizeModulesWithDispatch
  , monomorphizeModulesWithCache
  , collectForeignForwarders
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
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
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Monomorphization.ForeignForwarders as ForeignForwarders
import Gopurs.NativeRecordArgs (candidateToShare)
import PureScript.Backend.Optimizer.CoreFn (Ann, Bind(..), Binding(..), ExprType(..), Ident(..), Module(..))
import PureScript.Backend.Optimizer.CoreFn.Usage (invalidateSourceUsageModule)
import PureScript.Backend.Optimizer.Monomorphize (InstantiationMap, collectInstantiations, transitiveCollect)
import PureScript.Backend.Optimizer.Monomorphize as PBOMono
import PureScript.Backend.Optimizer.NativeMaps (insertStringImpl, stringCompare)

type GlobalAstMap = Map String (Binding Ann)

type MonoCache =
  { globalAstMap :: GlobalAstMap
  , instantiations :: InstantiationMap
  , bodyReads :: Set String
  }

monomorphize :: GlobalAstMap -> InstantiationMap -> Module Ann -> Module Ann
monomorphize = PBOMono.monomorphize

-- These are late barriers: available bodies still participate in dictionary
-- evaluation and transitive discovery. Only intrinsicGlobals is removed from
-- the AST index itself, before collection can unfold it.
type SpecializationBarriers =
  { foreignGlobals :: Set String
  , foreignForwarders :: Set String
  , sharedRecordWorkers :: Set String
  , decoderReaders :: Set String
  }

-- Receive the original global types and modules enriched with class declarations.
monomorphizeModules :: Map String ExprType -> List (Module Ann) -> List (Module Ann)
monomorphizeModules globalTypes inputModules = runIdentity $
  monomorphizeModulesWith (\ast instantiations -> pure (transitiveCollect ast instantiations)) globalTypes inputModules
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
  Tuple _ modules <- monomorphizeModulesUsing collectTransitive dispatch monomorphize identity globalTypes inputModules
  pure modules

monomorphizeModulesWithCache
  :: forall m
   . Monad m
  => (GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> (Array (Unit -> Tuple (Module Ann) (Set String)) -> m (Array (Tuple (Module Ann) (Set String))))
  -> Map String ExprType
  -> List (Module Ann)
  -> m (Tuple MonoCache (List (Module Ann)))
monomorphizeModulesWithCache collectTransitive dispatch globalTypes inputModules = do
  Tuple mono rewritten <- monomorphizeModulesUsing collectTransitive dispatch
    (\ast instantiations -> PBOMono.monomorphizeWithReads ast (PBOMono.specializationLookup instantiations) instantiations)
    (\mod -> Tuple mod Set.empty)
    globalTypes inputModules
  let bodyReads = foldl (\reads result -> Set.union reads (snd result)) Set.empty rewritten
  pure (Tuple (mono { bodyReads = bodyReads }) (map fst rewritten))

monomorphizeModulesUsing
  :: forall m result
   . Monad m
  => (GlobalAstMap -> InstantiationMap -> m InstantiationMap)
  -> (Array (Unit -> result) -> m (Array result))
  -> (GlobalAstMap -> InstantiationMap -> Module Ann -> result)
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
      , sharedRecordWorkers: Map.keys (Map.filter candidateToShare globalAstMap)
      -- These canonical Argonaut wrappers expose the actual decoder dictionary
      -- to PBO, BorrowedObjects and DecoderSchemas. Cloning them embeds closed
      -- dictionaries in imported workers and hides that proof from callers.
      -- Keep their bodies available during collection and ordinary inlining.
      , decoderReaders: Set.fromFoldable
          [ "Data.Argonaut.Decode.Combinators.getField"
          , "Data.Argonaut.Decode.Combinators.getFieldOptional"
          , "Data.Argonaut.Decode.Combinators.getFieldOptional'"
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
          -- Ord/Foldable/Monad dictionaries remain visible to FoldableOps/MapOps.
          , "Data.Foldable.foldM"
          , "Effect.Exception.try"
          , "Data.Map.Internal.fromFoldableWith"
          , "Data.Map.Internal.alter"
          -- Keep Generic and Data.List bulk operations visible to GenericFusion/ListOps.
          , "Data.Eq.Generic.genericEq"
          , "Data.Ord.Generic.genericCompare"
          , "Data.Show.Generic.genericShow"
          , "Data.List.sortBy"
          , "Data.List.sort"
          , "Data.List.groupBy"
          , "Data.List.group"
          , "Data.List.groupAll"
          , "Data.List.groupAllBy"
          , "Data.List.zipWith"
          , "Data.List.filter"
          , "Data.List.reverse"
          , "Data.List.Types.listMap"
          ]
      }
    rawInstantiations = foldl (collectInstantiations globalAstMap) Map.empty modules
  -- PBO owns the immutable round snapshots, ordered merge and fixed point. Do
  -- not filter its inputs: excluded definitions can expose eligible callees.
  transitiveInstantiations <- collectTransitive globalAstMap rawInstantiations
  let instantiations = Map.filterKeys (eligible globalTypes barriers) transitiveInstantiations
  if Map.isEmpty instantiations then
    pure (Tuple { globalAstMap, instantiations, bodyReads: Set.empty } (map unchanged modules))
  else do
    -- One independent task per module, in the caller's order. The dispatcher
    -- owns scheduling only; it must return the array in this same order.
    rewritten <- dispatch
      ( map
          (\coreFnModule _ -> rewrite globalAstMap instantiations coreFnModule)
          (Array.fromFoldable modules)
      )
    pure (Tuple { globalAstMap, instantiations, bodyReads: Set.empty } (List.fromFoldable rewritten))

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
    && not (Set.member name barriers.foreignGlobals)
    && case Map.lookup name globalTypes of
      Just ty -> hasSpecializableVariables ty
      Nothing -> false

-- Retain the public recognition entry point for callers and contract tests.
collectForeignForwarders :: List (Module Ann) -> Set String
collectForeignForwarders = ForeignForwarders.collectForeignForwarders

-- Keep the source naming convention: uppercase opaque names and the runtime
-- Value placeholder are not specialization variables. Quantifiers alone do not
-- suffice; a variable must occur in the body, a row tail or a constraint argument.
hasSpecializableVariables :: ExprType -> Boolean
hasSpecializableVariables (TypeVar v) = String.take 1 v == String.toLower (String.take 1 v) && v /= "gopurs_runtime.Value"

hasSpecializableVariables (Func args ret) = Array.any hasSpecializableVariables args || hasSpecializableVariables ret
hasSpecializableVariables (Array t) = hasSpecializableVariables t
hasSpecializableVariables (Record row) = hasSpecializableVariables row
hasSpecializableVariables (Row props tail) =
  let tailHas = case tail of
        Nothing -> false
        Just t -> hasSpecializableVariables t
  in Array.any (\(Tuple _ v) -> hasSpecializableVariables v) props || tailHas
hasSpecializableVariables (TypeApp c args) = hasSpecializableVariables c || Array.any hasSpecializableVariables args
hasSpecializableVariables (ForAll _ body) = hasSpecializableVariables body
hasSpecializableVariables (ConstrainedType constraints body) = Array.any (\(Tuple _ a) -> Array.any hasSpecializableVariables a) constraints || hasSpecializableVariables body
hasSpecializableVariables Int = false
hasSpecializableVariables String = false
hasSpecializableVariables Char = false
hasSpecializableVariables Number = false
hasSpecializableVariables Boolean = false
hasSpecializableVariables Unit = false
hasSpecializableVariables (TypeLevelString _) = false
hasSpecializableVariables (ADT _ _ args) = Array.any hasSpecializableVariables args
hasSpecializableVariables Any = false

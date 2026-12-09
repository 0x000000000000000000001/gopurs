module Gopurs.Opt.Calls.ClosedDictionaries (cacheClosedDictionaries) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Opt.Calls.ClosedDictionaries.Admission as Admission
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import PureScript.Backend.Optimizer.Convert (BackendBindingGroup, BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..))

type RewriteContext =
  { moduleName :: ModuleName
  , metadata :: CodegenMetadata
  , shared :: Admission.SharedDictionaries
  , allowedLocalTypes :: Map.Map String ExprType
  , strictRefs :: Boolean
  }

type LiftState =
  { next :: Int
  , names :: Set.Set String
  , lifted :: Array (Tuple Ident NeutralExpr)
  , liftedByKey :: Map.Map Admission.ApplicationKey { ident :: Ident, type :: ExprType }
  }

-- Closed dictionary constructions belong in lazy module-level cached getters.
-- Reuse proven original bindings first, then lift the outermost admissible sites.
-- Recursive groups and LetRec bodies may only lift constructions referencing
-- imported modules or strictly earlier non-recursive local bindings so generated
-- sync.Once getters can never form init cycles.
cacheClosedDictionaries :: CodegenMetadata -> BackendModule -> BackendModule
cacheClosedDictionaries metadata mod =
  let
    existing = foldl
      (\acc (Tuple (Ident name) _) -> Set.insert name acc)
      Set.empty
      (Array.concatMap _.bindings mod.bindings)

    baseContext =
      { moduleName: mod.name
      , metadata
      , shared: Admission.sharedDictionaries metadata mod
      , allowedLocalTypes: Map.empty
      , strictRefs: false
      }
    initial = { next: 0, names: existing, lifted: [], liftedByKey: Map.empty }

    Tuple rewritten liftedState = unsafePerformEffect do
      stateRef <- Ref.new initial
      groups' <- rewriteGroups stateRef baseContext mod.bindings
      finalState <- Ref.read stateRef
      pure (Tuple groups' finalState)
  in
    if Array.null liftedState.lifted then mod { bindings = rewritten }
    else mod
      { bindings = rewritten <> [ { recursive: false, bindings: liftedState.lifted } ]
      }

rewriteGroups :: Ref LiftState -> RewriteContext -> Array (BackendBindingGroup Ident NeutralExpr) -> Effect (Array (BackendBindingGroup Ident NeutralExpr))
rewriteGroups stateRef context groups = go context.allowedLocalTypes groups []
  where
  go allowed rest acc = case Array.uncons rest of
    Nothing -> pure acc
    Just { head: group, tail } ->
      if group.recursive then do
        -- Strictly earlier local bindings cannot depend on this group (even when
        -- this group is recursive), so referencing them inside a sync.Once getter
        -- is guaranteed cycle-free. After finishing this SCC, publish its own
        -- bindings to strictly later topological groups (which cannot be reached
        -- from this SCC, e.g. a function after a self-referencing Traversable dict).
        let groupCtx = context { allowedLocalTypes = allowed, strictRefs = true }
        group' <- rewriteGroupRec stateRef groupCtx group
        let
          nextAllowed = foldl
            (\accAllowed (Tuple (Ident name) expr) ->
              let ty = case Admission.inferBindingType context.metadata context.moduleName accAllowed expr of
                    Just inferred -> inferred
                    Nothing -> Any
              in Map.insert name ty accAllowed)
            allowed
            group.bindings
        go nextAllowed tail (Array.snoc acc group')
      else do
        Tuple nextAllowed bindings' <- rewriteNonRecBindings stateRef context allowed group.bindings []
        go nextAllowed tail (Array.snoc acc (group { bindings = bindings' }))

rewriteGroupRec :: Ref LiftState -> RewriteContext -> BackendBindingGroup Ident NeutralExpr -> Effect (BackendBindingGroup Ident NeutralExpr)
rewriteGroupRec stateRef context group = do
  bindings' <- traverse (\(Tuple ident expr) -> Tuple ident <$> rewriteBelowRoot stateRef context expr) group.bindings
  pure (group { bindings = bindings' })

-- Inside a non-recursive binding group, PBO orders bindings topologically
-- (earlier bindings never depend on later ones). Thread `allowedLocalTypes`
-- sequentially across bindings so later bindings in the same group (e.g.
-- `stepVm` after `monadExceptT`) can lift closed dictionaries referencing
-- strictly earlier bindings in the same group.
rewriteNonRecBindings
  :: Ref LiftState
  -> RewriteContext
  -> Map.Map String ExprType
  -> Array (Tuple Ident NeutralExpr)
  -> Array (Tuple Ident NeutralExpr)
  -> Effect (Tuple (Map.Map String ExprType) (Array (Tuple Ident NeutralExpr)))
rewriteNonRecBindings stateRef context allowed rest acc = case Array.uncons rest of
  Nothing -> pure (Tuple allowed acc)
  Just { head: Tuple ident@(Ident name) expr, tail } -> do
    let bindCtx = context { allowedLocalTypes = allowed, strictRefs = false }
    expr' <- rewriteBelowRoot stateRef bindCtx expr
    let
      nextAllowed = case Admission.inferBindingType context.metadata context.moduleName allowed expr of
        Just ty -> Map.insert name ty allowed
        Nothing -> allowed
    rewriteNonRecBindings stateRef context nextAllowed tail (Array.snoc acc (Tuple ident expr'))

isLeafSyntax :: forall a. BackendSyntax a -> Boolean
isLeafSyntax = case _ of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  Fail _ -> true
  CtorDef _ _ _ _ -> true
  _ -> false

-- A top-level body already has a getter. A rejected annotation also protects
-- its root from being reconsidered without that annotation. Inside LetRec,
-- restrict lifting to imported + strictly earlier non-recursive local refs.
rewriteBelowRoot :: Ref LiftState -> RewriteContext -> NeutralExpr -> Effect NeutralExpr
rewriteBelowRoot stateRef context orig@(NeutralExpr syn) =
  case syn of
    _ | isLeafSyntax syn -> pure orig
    LetRec level bindings body -> do
      let recCtx = context { strictRefs = true }
      bindings' <- traverse (\(Tuple ident expr) -> Tuple ident <$> rewriteExpr stateRef recCtx expr) bindings
      body' <- rewriteExpr stateRef recCtx body
      pure (NeutralExpr (LetRec level bindings' body'))
    Typed ty body -> NeutralExpr <<< Typed ty <$> rewriteBelowRoot stateRef context body
    TypeApp body ty -> NeutralExpr <<< flip TypeApp ty <$> rewriteBelowRoot stateRef context body
    Accessor target prop@(GetProp "eq") | Admission.isScalarEqArray target ->
      pure (NeutralExpr (Accessor target prop))
    Accessor target prop@(GetProp "show") | Admission.isShowRecord target ->
      pure (NeutralExpr (Accessor target prop))
    App fn args | isEqGlobal fn ->
      case Array.uncons (NEA.toArray args) of
        Just { head: dict, tail: rest } | Admission.isScalarEqArray dict -> do
          rest' <- traverse (rewriteExpr stateRef context) rest
          pure (NeutralExpr (App fn (NEA.cons' dict rest')))
        _ -> NeutralExpr <$> traverse (rewriteExpr stateRef context) syn
    App fn args | isShowGlobal fn ->
      case Array.uncons (NEA.toArray args) of
        Just { head: dict, tail: rest } | Admission.isShowRecord dict -> do
          rest' <- traverse (rewriteExpr stateRef context) rest
          pure (NeutralExpr (App fn (NEA.cons' dict rest')))
        _ -> NeutralExpr <$> traverse (rewriteExpr stateRef context) syn
    App fn args
      | Just { prefixCount } <- Admission.liftableMethodPrefix context.metadata context.moduleName context.allowedLocalTypes context.strictRefs fn (NEA.toArray args) -> do
          let argsArr = NEA.toArray args
          dictArgs <- traverse (rewriteExpr stateRef context) (Array.take prefixCount argsArr)
          restArgs <- traverse (rewriteExpr stateRef context) (Array.drop prefixCount argsArr)
          fn' <- rewriteExpr stateRef context fn
          case NEA.fromArray dictArgs, NEA.fromArray restArgs of
            Just dictNea, Just restNea -> do
              let prefixExpr = NeutralExpr (App fn' dictNea)
              lifted <- liftDictionary stateRef context.moduleName Any prefixExpr
              pure (NeutralExpr (App lifted restNea))
            _, _ -> NeutralExpr <$> traverse (rewriteExpr stateRef context) syn
    _ -> NeutralExpr <$> traverse (rewriteExpr stateRef context) syn

isEqGlobal :: NeutralExpr -> Boolean
isEqGlobal (NeutralExpr syn) = case syn of
  Typed _ inner -> isEqGlobal inner
  TypeApp inner _ -> isEqGlobal inner
  Var (Qualified (Just (ModuleName "Data.Eq")) (Ident "eq")) -> true
  _ -> false

isShowGlobal :: NeutralExpr -> Boolean
isShowGlobal (NeutralExpr syn) = case syn of
  Typed _ inner -> isShowGlobal inner
  TypeApp inner _ -> isShowGlobal inner
  Var (Qualified (Just (ModuleName "Data.Show")) (Ident name)) ->
    name == "show" || String.take 6 name == "show__"
  _ -> false

rewriteExpr :: Ref LiftState -> RewriteContext -> NeutralExpr -> Effect NeutralExpr
rewriteExpr stateRef context expr = case Admission.reusable context.shared expr of
  Just known -> pure (reference context.moduleName known.ident known.type)
  Nothing -> case Admission.liftable context.metadata context.moduleName context.allowedLocalTypes context.strictRefs expr of
    Just ty -> liftDictionary stateRef context.moduleName ty expr
    Nothing -> rewriteBelowRoot stateRef context expr

reference :: ModuleName -> Ident -> ExprType -> NeutralExpr
reference moduleName ident ty = NeutralExpr (Typed ty (NeutralExpr (Var (Qualified (Just moduleName) ident))))

-- Deduplicate structurally identical imported/closed dictionary applications
-- so repeated uses inside loops share a single cached sync.Once getter.
-- Identical ApplicationKeys evaluate to the exact same runtime dictionary value
-- regardless of parametric type-variable renaming at different call sites.
liftDictionary :: Ref LiftState -> ModuleName -> ExprType -> NeutralExpr -> Effect NeutralExpr
liftDictionary stateRef moduleName ty expr = do
  st <- Ref.read stateRef
  case Admission.applicationKey (stripOuterTyped expr) of
    Just key | Just prev <- Map.lookup key st.liftedByKey ->
      pure (reference moduleName prev.ident ty)
    mbKey -> do
      let
        allocated = allocate st.names st.next
        ident = Ident allocated.name
        nextMap = case mbKey of
          Just key -> Map.insert key { ident, type: ty } st.liftedByKey
          Nothing -> st.liftedByKey
      Ref.write st
        { next = allocated.next
        , names = Set.insert allocated.name st.names
        , lifted = Array.snoc st.lifted (Tuple ident expr)
        , liftedByKey = nextMap
        } stateRef
      pure (reference moduleName ident ty)

stripOuterTyped :: NeutralExpr -> NeutralExpr
stripOuterTyped (NeutralExpr (Typed _ inner)) = stripOuterTyped inner
stripOuterTyped (NeutralExpr (TypeApp inner _)) = stripOuterTyped inner
stripOuterTyped expr = expr

allocate :: Set.Set String -> Int -> { name :: String, next :: Int }
allocate names index =
  let
    candidate = "__cached_dict_" <> show index
  in
    if Set.member candidate names then allocate names (index + 1)
    else { name: candidate, next: index + 1 }

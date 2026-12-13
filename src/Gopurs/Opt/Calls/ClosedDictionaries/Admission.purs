module Gopurs.Opt.Calls.ClosedDictionaries.Admission
  ( ApplicationKey
  , SharedDictionaries
  , applicationKey
  , sharedDictionaries
  , reusable
  , liftable
  , liftableMethodPrefix
  , inferBindingType
  , isScalarEqArray
  , isShowRecord
  ) where

import Prelude
import Gopurs.Cache.LookupTable as LookupTable

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty (toArray)
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Opt.Calls.ClosedDictionaries.Scope (closedConstruction, safeModuleRefs)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType, Ident(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Substitute (unify)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..))
import PureScript.Backend.Optimizer.TypeSubstitution (substitute)
import Gopurs.Opt.IrSyntax (strip)

-- Reuse and lifting have different proofs. Reuse recovers a missing annotation
-- from an existing imported application; lifting trusts the site's class
-- annotation and proves that the whole construction is closed and synchronous.
newtype SharedDictionaries = SharedDictionaries
  (Map.Map ApplicationKey { ident :: Ident, type :: ExprType })

-- Keep qualifications, curried/uncurried conventions and spine grouping exact.
-- Locals, type applications and annotated children cannot form keys: erasing
-- them could conflate different instantiations or coercions.
data ApplicationKey
  = GlobalKey (Qualified Ident)
  | AccessorKey ApplicationKey String
  | CurriedKey ApplicationKey (Array ApplicationKey)
  | UncurriedKey ApplicationKey (Array ApplicationKey)

derive instance eqApplicationKey :: Eq ApplicationKey
derive instance ordApplicationKey :: Ord ApplicationKey

applicationKey :: NeutralExpr -> Maybe ApplicationKey
applicationKey (NeutralExpr syn) = case syn of
  Var name -> Just (GlobalKey name)
  Accessor target (GetProp prop) -> AccessorKey <$> applicationKey target <*> pure prop
  App fn args -> CurriedKey <$> applicationKey fn <*> traverse applicationKey (toArray args)
  UncurriedApp fn args -> UncurriedKey <$> applicationKey fn <*> traverse applicationKey args
  _ -> Nothing

-- Collect once from the original module, preserving the first admissible
-- binding in source order. Newly lifted sites never join this reuse index.
sharedDictionaries :: CodegenMetadata -> BackendModule -> SharedDictionaries
sharedDictionaries metadata mod = SharedDictionaries (foldl addGroup Map.empty mod.bindings)
  where
  addGroup entries group
    | group.recursive = entries
    | otherwise = foldl addBinding entries group.bindings

  addBinding entries (Tuple ident expr) = case expr of
    NeutralExpr (Typed ty body) -> case dictionaryClass ty, applicationKey body of
      Just name, Just key | Map.member name metadata.classDeclsFields && isApplication body
        && monomorphic ty && importedApplicationType metadata mod.name key == Just ty ->
        if Map.member key entries then entries
        else Map.insert key { ident, type: ty } entries
      _, _ -> entries
    _ -> entries

reusable :: SharedDictionaries -> NeutralExpr -> Maybe { ident :: Ident, type :: ExprType }
reusable (SharedDictionaries entries) expr = applicationKey expr >>= flip Map.lookup entries

-- This is intentionally not general inference. Missing types, local-module or
-- unqualified globals, higher-rank arguments, unresolved variables and dynamic
-- Any decline reuse. Imported globals avoid new local initialization dependencies.
importedApplicationType :: CodegenMetadata -> ModuleName -> ApplicationKey -> Maybe ExprType
importedApplicationType metadata current = case _ of
  GlobalKey (Qualified (Just moduleName@(CoreFn.ModuleName name)) (Ident ident)) -> do
    guard (moduleName /= current)
    LookupTable.lookup (name <> "." <> ident) metadata.globalTypes
  CurriedKey fn args -> infer fn args
  UncurriedKey fn args -> infer fn args
  _ -> Nothing
  where
  infer fn args = do
    fnType <- importedApplicationType metadata current fn
    argTypes <- traverse (importedApplicationType metadata current) args
    guard (Array.all monomorphic argTypes)
    applicationResult fnType argTypes

applicationResult :: ExprType -> Array ExprType -> Maybe ExprType
applicationResult ty args = case Array.uncons args of
  Nothing -> Just ty
  Just { head: arg, tail: rest } -> case ty of
    CoreFn.ForAll _ body -> applicationResult body args
    CoreFn.ConstrainedType constraints body -> applicationResult
      (CoreFn.Func (map (\(Tuple path types) -> CoreFn.ADT (String.joinWith "." path) path types) constraints) body) args
    CoreFn.Func params result -> do
      { head: param, tail: remaining } <- Array.uncons params
      let
        normParam = normalizeTypeApp param
        normArg = normalizeTypeApp arg
        substitution = unify normParam normArg Map.empty
      guard (normalizeTypeApp (substitute substitution normParam) == normArg)
      let next = if Array.null remaining then result else CoreFn.Func remaining result
      applicationResult (substitute substitution next) rest
    _ -> Nothing

-- Flatten left-nested TypeApp chains onto ADT heads so `TypeApp (ADT C []) [T]`
-- (e.g. `Control.Category.categoryFn`) matches `ADT C [T]` from constraints.
normalizeTypeApp :: ExprType -> ExprType
normalizeTypeApp = case _ of
  CoreFn.TypeApp fn args ->
    let normArgs = map normalizeTypeApp args
    in case normalizeTypeApp fn of
      CoreFn.ADT name path existing -> CoreFn.ADT name path (existing <> normArgs)
      CoreFn.TypeApp inner existing -> CoreFn.TypeApp inner (existing <> normArgs)
      other -> CoreFn.TypeApp other normArgs
  CoreFn.ADT name path args -> CoreFn.ADT name path (map normalizeTypeApp args)
  CoreFn.Array item -> CoreFn.Array (normalizeTypeApp item)
  CoreFn.Func params ret -> CoreFn.Func (map normalizeTypeApp params) (normalizeTypeApp ret)
  CoreFn.ForAll vars body -> CoreFn.ForAll vars (normalizeTypeApp body)
  CoreFn.TypeLam vars body -> CoreFn.TypeLam vars (normalizeTypeApp body)
  CoreFn.ConstrainedType cs body ->
    CoreFn.ConstrainedType (map (\(Tuple p ts) -> Tuple p (map normalizeTypeApp ts)) cs) (normalizeTypeApp body)
  CoreFn.Record row -> CoreFn.Record (normalizeTypeApp row)
  CoreFn.Row fields tail ->
    CoreFn.Row (map (\(Tuple k v) -> Tuple k (normalizeTypeApp v)) fields) (map normalizeTypeApp tail)
  other -> other

monomorphic :: ExprType -> Boolean
monomorphic = go Set.empty
  where
  go bound = case _ of
    CoreFn.Any -> false
    CoreFn.TypeVar v -> Set.member v bound
    CoreFn.ForAll _ _ -> false
    CoreFn.TypeLam vars body -> go (foldl (flip Set.insert) bound vars) body
    CoreFn.ConstrainedType _ _ -> false
    CoreFn.ADT _ _ args -> Array.all (go bound) args
    CoreFn.Array item -> go bound item
    CoreFn.Func args result -> Array.all (go bound) args && go bound result
    CoreFn.TypeApp fn args -> go bound fn && Array.all (go bound) args
    CoreFn.Record row -> go bound row
    CoreFn.Row fields tail -> Array.all (\(Tuple _ field) -> go bound field) fields
      && case tail of
        Nothing -> true
        Just row -> go bound row
    _ -> true

-- Reject dynamic Any, higher-rank ForAll/ConstrainedType, and open Any rows,
-- while permitting free parametric type variables (such as `s` in `Bind (StateT s Effect)`).
noHigherRankOrAny :: ExprType -> Boolean
noHigherRankOrAny = case _ of
  CoreFn.Any -> false
  CoreFn.ForAll _ _ -> false
  CoreFn.TypeLam _ body -> noHigherRankOrAny body
  CoreFn.ConstrainedType _ _ -> false
  CoreFn.ADT _ _ args -> Array.all noHigherRankOrAny args
  CoreFn.Array item -> noHigherRankOrAny item
  CoreFn.Func args result -> Array.all noHigherRankOrAny args && noHigherRankOrAny result
  CoreFn.TypeApp fn args -> noHigherRankOrAny fn && Array.all noHigherRankOrAny args
  CoreFn.Record row -> noHigherRankOrAny row
  CoreFn.Row fields tail -> Array.all (\(Tuple _ field) -> noHigherRankOrAny field) fields
    && case tail of
      Nothing -> true
      Just row -> noHigherRankOrAny row
  _ -> true

-- Prefix free type variables in an argument type so unifying a polymorphic
-- function parameter cannot capture an argument's own type variable names.
freshenTypeVars :: String -> ExprType -> ExprType
freshenTypeVars prefix = go
  where
  go = case _ of
    CoreFn.TypeVar v -> CoreFn.TypeVar (prefix <> v)
    CoreFn.ADT n p args -> CoreFn.ADT n p (map go args)
    CoreFn.Array item -> CoreFn.Array (go item)
    CoreFn.Func args res -> CoreFn.Func (map go args) (go res)
    CoreFn.TypeApp fn args -> CoreFn.TypeApp (go fn) (map go args)
    CoreFn.Record row -> CoreFn.Record (go row)
    CoreFn.Row fields tail -> CoreFn.Row (map (\(Tuple k v) -> Tuple k (go v)) fields) (map go tail)
    other -> other

-- Strip outer rank-1 ForAll quantifiers (e.g. `equalFieldsNil :: forall row. EqualFields Nil row`).
peelForAll :: ExprType -> ExprType
peelForAll (CoreFn.ForAll _ body) = peelForAll body
peelForAll ty = ty

-- Saturated dictionary type: peel outer ForAll quantifiers only; reject
-- remaining ConstrainedType or Func (which are partial applications, not dicts).
saturatedDictionaryClass :: ExprType -> Maybe String
saturatedDictionaryClass = case _ of
  CoreFn.ADT name _ _ -> Just name
  CoreFn.ForAll _ ty -> saturatedDictionaryClass ty
  CoreFn.TypeApp ty _ -> saturatedDictionaryClass ty
  _ -> Nothing

-- A new getter requires either an outer class annotation or an inferred
-- saturated dictionary application, plus a closed, cycle-free construction.
-- When `strictRefs` is true (recursive groups / LetRec), every Var reference
-- must be strictly imported or in `allowedLocals`.
liftable :: CodegenMetadata -> ModuleName -> Map.Map String ExprType -> Boolean -> NeutralExpr -> Maybe ExprType
liftable metadata current allowedLocalTypes strictRefs expr = do
  let allowedLocals = Map.keys allowedLocalTypes
  guard (isApplication expr)
  guard (closedConstruction expr)
  guard (not strictRefs || safeModuleRefs current allowedLocals expr)
  case annotatedType expr of
    Just annotated -> do
      className <- dictionaryClass annotated
      guard (Map.member className metadata.classDeclsFields)
      pure annotated
    Nothing -> do
      inferred <- inferredLiftableType metadata current allowedLocalTypes expr
      let peeled = peelForAll inferred
      guard (noHigherRankOrAny peeled)
      className <- saturatedDictionaryClass peeled
      guard (Map.member className metadata.classDeclsFields)
      pure peeled

-- Detect a closed dictionary-parameterized method prefix in a multi-argument
-- application, e.g. `traversableSyntax.traverse applicativeStateT rewrite node`,
-- so `traversableSyntax.traverse applicativeStateT` is hoisted once into a
-- sync.Once getter instead of re-resolving superclasses on every call.
liftableMethodPrefix
  :: CodegenMetadata
  -> ModuleName
  -> Map.Map String ExprType
  -> Boolean
  -> NeutralExpr
  -> Array NeutralExpr
  -> Maybe { prefixCount :: Int }
liftableMethodPrefix metadata current allowedLocalTypes strictRefs fn args = do
  guard (Array.length args >= 2)
  let allowedLocals = Map.keys allowedLocalTypes
  case strip fn of
    Accessor target (GetProp prop) -> do
      guard (not (isScalarEqArray target) && not (isShowRecord target))
      guard (not (isSpecializedArrayMethod target prop))
      guard (closedConstruction fn && (not strictRefs || safeModuleRefs current allowedLocals fn))
      let
        isClosedDictArg arg =
          closedConstruction arg
            && (not strictRefs || safeModuleRefs current allowedLocals arg)
            && isDictValue arg
        prefixCount = Array.length (Array.takeWhile isClosedDictArg args)
      guard (prefixCount > 0 && prefixCount < Array.length args)
      pure { prefixCount }
    _ -> Nothing
  where
  isDictValue arg = case annotatedType arg >>= dictionaryClass of
    Just cls -> Map.member cls metadata.classDeclsFields
    Nothing -> case inferredLiftableType metadata current allowedLocalTypes arg of
      Just inferred ->
        let peeled = peelForAll inferred
        in noHigherRankOrAny peeled && case saturatedDictionaryClass peeled of
          Just cls -> Map.member cls metadata.classDeclsFields
          Nothing -> false
      Nothing -> false
  isSpecializedArrayMethod target prop =
    (prop == "traverse" || prop == "traverseWithIndex") && case strip target of
      Var (Qualified (Just (CoreFn.ModuleName m)) (Ident i)) ->
        (m == "Data.Traversable" && i == "traversableArray")
          || (m == "Data.TraversableWithIndex" && i == "traversableWithIndexArray")
      _ -> false

-- Infer the type of a strictly earlier non-recursive local binding in the
-- current module (using either its outer TAST annotation or closed inference)
-- so subsequent bindings can lift dictionary constructions that reference it.
inferBindingType :: CodegenMetadata -> ModuleName -> Map.Map String ExprType -> NeutralExpr -> Maybe ExprType
inferBindingType metadata current allowedLocalTypes expr =
  case annotatedType expr of
    Just ty -> Just ty
    Nothing -> inferredLiftableType metadata current allowedLocalTypes expr

inferredLiftableType :: CodegenMetadata -> ModuleName -> Map.Map String ExprType -> NeutralExpr -> Maybe ExprType
inferredLiftableType metadata current allowedLocalTypes expr = case strip expr of
  Var (Qualified (Just moduleName@(CoreFn.ModuleName name)) (Ident ident)) ->
    if moduleName == current then
      case Map.lookup ident allowedLocalTypes of
        Just ty -> Just ty
        Nothing -> Nothing
    else
      LookupTable.lookup (name <> "." <> ident) metadata.globalTypes
  Var (Qualified Nothing (Ident ident)) ->
    Map.lookup ident allowedLocalTypes
  App fn args -> infer fn (toArray args)
  UncurriedApp fn args -> infer fn args
  _ -> Nothing
  where
  -- Compiler-synthesized constraint arguments (`PrimUndefined` for erased
  -- Row.Cons/Row.Union/RowToList, and closed record literals for IsSymbol /
  -- Reflectable) match their declared constraint parameter positionally.
  argSpec idx argExpr = case strip argExpr of
    PrimUndefined -> Just Nothing
    Lit (CoreFn.LitRecord _) | closedConstruction argExpr -> Just Nothing
    _ -> do
      t <- peelForAll <$> inferredLiftableType metadata current allowedLocalTypes argExpr
      guard (noHigherRankOrAny t)
      pure (Just (freshenTypeVars ("__cd_" <> show idx <> "_") t))
  infer fn args = do
    fnType <- inferredLiftableType metadata current allowedLocalTypes fn
    specs <- traverse (\(Tuple i a) -> argSpec i a) (Array.mapWithIndex Tuple args)
    applySpecs fnType specs
  applySpecs ty specs = case Array.uncons specs of
    Nothing -> Just ty
    Just { head: mbArg, tail: rest } -> case ty of
      CoreFn.ForAll _ body -> applySpecs body specs
      CoreFn.ConstrainedType constraints body -> applySpecs
        (CoreFn.Func (map (\(Tuple path types) -> CoreFn.ADT (String.joinWith "." path) path types) constraints) body) specs
      CoreFn.Func params result -> do
        { head: param, tail: remaining } <- Array.uncons params
        let next = if Array.null remaining then result else CoreFn.Func remaining result
        case mbArg of
          Nothing -> applySpecs next rest
          Just arg -> do
            let
              normParam = normalizeTypeApp param
              normArg = normalizeTypeApp arg
              substitution = unify normParam normArg Map.empty
            guard (normalizeTypeApp (substitute substitution normParam) == normArg)
            applySpecs (substitute substitution next) rest
      _ -> Nothing

isApplication :: NeutralExpr -> Boolean
isApplication expr = case strip expr of
  App _ _ -> true
  UncurriedApp _ _ -> true
  _ -> false

annotatedType :: NeutralExpr -> Maybe ExprType
annotatedType (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  _ -> Nothing

dictionaryClass :: ExprType -> Maybe String
dictionaryClass = case _ of
  CoreFn.ADT name _ _ -> Just name
  CoreFn.ForAll _ ty -> dictionaryClass ty
  CoreFn.ConstrainedType _ ty -> dictionaryClass ty
  CoreFn.TypeApp ty _ -> dictionaryClass ty
  _ -> Nothing

isScalarEqArray :: NeutralExpr -> Boolean
isScalarEqArray expr = case strip expr of
  App fn args -> isEqArrayFn fn && case toArray args of
    [ arg ] -> isScalarEqDict arg
    _ -> false
  UncurriedApp fn args -> isEqArrayFn fn && case args of
    [ arg ] -> isScalarEqDict arg
    _ -> false
  _ -> false
  where
  isEqArrayFn fn = case strip fn of
    Var (Qualified (Just (CoreFn.ModuleName "Data.Eq")) (Ident "eqArray")) -> true
    _ -> false
  isScalarEqDict arg = case strip arg of
    Var (Qualified (Just (CoreFn.ModuleName "Data.Eq")) (Ident name)) ->
      name == "eqInt" || name == "eqNumber" || name == "eqString" || name == "eqBoolean" || name == "eqChar"
    _ -> false

-- Data.Show.showRecord applied to a closed showRecordFields chain is lowered
-- directly by RecordOps.emitShowRecord into an unboxed strings.Builder block.
-- Lifting it to a cached dictionary getter hides the spine from RecordOps.
isShowRecord :: NeutralExpr -> Boolean
isShowRecord expr = case collectApp expr of
  Tuple fn args ->
    isShowRecordFn fn && Array.length args == 3
  where
  collectApp e = case strip e of
    App f as ->
      let Tuple root prev = collectApp f
      in Tuple root (prev <> toArray as)
    UncurriedApp f as ->
      let Tuple root prev = collectApp f
      in Tuple root (prev <> as)
    _ -> Tuple e []
  isShowRecordFn fn = case strip fn of
    Var (Qualified (Just (CoreFn.ModuleName "Data.Show")) (Ident name)) ->
      name == "showRecord" || String.take 12 name == "showRecord__"
    _ -> false

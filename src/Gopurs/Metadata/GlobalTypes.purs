module Gopurs.Metadata.GlobalTypes
  ( buildGlobalTypes
  , buildExportedGlobalTypes
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import PureScript.Backend.Optimizer.CoreFn (Ann(..), Bind(..), Binding(..), Expr(..), ExprType(..), Ident(..), Module(..))
import PureScript.Backend.Optimizer.Monomorphize (getExprAnn)

-- Index every original name, including declarations without a usable type and
-- foreign declarations. Unknown entries carry Any: absence then proves that a
-- name was not declared in the source, rather than merely lacking annotation.
-- This is the original-program table: specialization eligibility consults it
-- after transitive collection, and codegen keeps it for original global names.
buildGlobalTypes :: Array (Module Ann) -> Map String ExprType
buildGlobalTypes = Array.foldl addModuleTypes Map.empty

-- Public interface projection: only exported declarations and foreign imports
-- enter the shared metadata fingerprint so private edits never invalidate
-- unrelated modules.
buildExportedGlobalTypes :: Array (Module Ann) -> Map String ExprType
buildExportedGlobalTypes = Array.foldl addExportedModuleTypes Map.empty

addExportedModuleTypes :: Map String ExprType -> Module Ann -> Map String ExprType
addExportedModuleTypes types (Module mod) =
  let
    moduleName = unwrap mod.name
    exported = Set.fromFoldable mod.exports
    addExportedBind acc = case _ of
      NonRec binding@(Binding _ ident _) ->
        if Set.member ident exported then addBindingType moduleName acc binding else acc
      Rec bindings ->
        Array.foldl (\a b@(Binding _ ident _) -> if Set.member ident exported then addBindingType moduleName a b else a) acc bindings
    withDefinitions = Array.foldl addExportedBind types mod.decls
    foreignTypes = Map.toUnfoldable mod.foreign :: Array (Tuple Ident (Maybe ExprType))
  in
    foldl (addForeignType moduleName) withDefinitions foreignTypes

addModuleTypes :: Map String ExprType -> Module Ann -> Map String ExprType
addModuleTypes types (Module mod) =
  let
    moduleName = unwrap mod.name
    withDefinitions = Array.foldl (addBindTypes moduleName) types mod.decls
    foreignTypes = Map.toUnfoldable mod.foreign :: Array (Tuple Ident (Maybe ExprType))
  in
    foldl (addForeignType moduleName) withDefinitions foreignTypes

addBindTypes :: String -> Map String ExprType -> Bind Ann -> Map String ExprType
addBindTypes moduleName types = case _ of
  NonRec binding -> addBindingType moduleName types binding
  Rec bindings -> Array.foldl (addBindingType moduleName) types bindings

addBindingType :: String -> Map String ExprType -> Binding Ann -> Map String ExprType
addBindingType moduleName types binding@(Binding _ (Ident name) _) =
  Map.insert (moduleName <> "." <> name) (fromMaybe Any (bindingType binding)) types

-- Prefer the binding annotation, then the expression annotation, then the
-- existing fallback for application results. An explicit Any is preserved.
bindingType :: Binding Ann -> Maybe ExprType
bindingType (Binding (Ann annotation) _ expr) = case annotation.type of
  Just ty -> Just ty
  Nothing -> case getExprAnn expr of
    Ann { type: Just ty } -> Just ty
    _ -> inferExprType expr

addForeignType :: String -> Map String ExprType -> Tuple Ident (Maybe ExprType) -> Map String ExprType
addForeignType moduleName types (Tuple (Ident name) mbType) = case mbType of
  Just ty -> Map.insert (moduleName <> "." <> name) ty types
  Nothing -> let key = moduleName <> "." <> name
    in if Map.member key types then types else Map.insert key Any types

inferExprType :: Expr Ann -> Maybe ExprType
inferExprType (ExprApp _ fn _) = case getExprAnn fn of
  Ann { type: Just ty } -> getReturnType ty
  _ -> case inferExprType fn of
    Just ty -> getReturnType ty
    Nothing -> Nothing
inferExprType (ExprTypeApp _ fn _) = inferExprType fn
inferExprType _ = Nothing

getReturnType :: ExprType -> Maybe ExprType
getReturnType (ForAll _ ty) = getReturnType ty
getReturnType (ConstrainedType _ ty) = getReturnType ty
getReturnType (Func _ ret) = Just ret
getReturnType _ = Nothing

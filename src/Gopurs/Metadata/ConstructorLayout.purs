module Gopurs.Metadata.ConstructorLayout
  ( ConstructorIdentity
  , ConstructorFields
  , ConstructorLayout
  , ConstructionForm(..)
  , PreparedConstructor
  , layout
  , typeArguments
  , prepare
  , fieldType
  , withExpectedRepresentation
  ) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Metadata.ConstructorMetadata as ConstructorMetadata
import Gopurs.Ast.GoAst (GoType(..), constructorNames, structPointer)
import Gopurs.Ast.GoConversions.NativeAdts (unboxableADTs)
import Gopurs.Ast.GoSymbol (GoSymbol)
import Gopurs.Ast.GoTypes (appliedAdt, exprTypeToGoType, exprTypeToGenericGoType, instantiateGenericGoType)
import Gopurs.Metadata.SharedContainerLayout (canonicalContainerArguments)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))

type ConstructorIdentity =
  { moduleName :: String
  , structName :: String
  , symbol :: GoSymbol
  , baseStructName :: String
  , key :: String
  , fullName :: String
  }

type ConstructorFields = ConstructorMetadata.ConstructorFields

type ConstructorLayout =
  { identity :: ConstructorIdentity
  , constructorFields :: Maybe ConstructorFields
  , fields :: ConstructorFields
  }

-- Construction can recover the defining module from a native result type.
-- Field access supplies Nothing and keeps the explicitly qualified constructor.
layout :: CodegenMetadata -> String -> String -> Maybe GoType -> ConstructorLayout
layout metadata fallbackModule name expectedType =
  let
    identity = constructorIdentity fallbackModule name expectedType
    constructorFields = Map.lookup identity.key metadata.ctorTypes
    -- Original constructor fields take precedence over dictionary metadata.
    fields = case constructorFields of
      Just info -> info
      Nothing -> case Map.lookup identity.fullName metadata.classDeclsFields of
        Just info -> { vars: info.vars, fields: map _."type" info.fields }
        Nothing -> { vars: [], fields: [] }
  in
    { identity, constructorFields, fields }

constructorIdentity :: String -> String -> Maybe GoType -> ConstructorIdentity
constructorIdentity fallbackModule name expectedType =
  let
    moduleName = String.replaceAll (Pattern ".") (Replacement "_") case expectedType of
      Just (TypeStructPointer { fullName: typeName }) ->
        let parts = String.split (Pattern ".") typeName
        in String.joinWith "." (Array.take (Array.length parts - 1) parts)
      _ -> fallbackModule
    key = moduleName <> "." <> name
    fullName = case expectedType of
      Just (TypeStructPointer pointer) -> pointer.fullName
      -- Historical type hint for the empty RBTree constructor.
      _ -> if key == "Test_RBTree.E" then "Test.RBTree.Tree" else key
    names = constructorNames moduleName name
  in
    { moduleName, key, fullName, structName: names.structName, symbol: names.symbol, baseStructName: names.baseStructName }

-- The layout's explicit arity wins over pointer metadata, then the annotation's
-- own argument count. Only plain ADTs use those arguments; other annotations
-- erase the supplied variables. Definition TypeApps are handled separately.
typeArguments :: CodegenMetadata -> String -> Maybe Int -> Array String -> ExprType -> Array GoType
typeArguments metadata modNameStr layoutArity vars = case _ of
  ADT name _ args ->
    let
      arity = fromMaybe
        (case Map.lookup name metadata.pointerAdtPaths of
          Just info -> info.arity
          Nothing -> Array.length args)
        layoutArity
    in
      if Set.member "*" metadata.sharedRecords then Array.replicate arity TypeValue
      else
        let
          mapped = canonicalContainerArguments metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors name args
            (map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) args)
        in
          -- An opaque type introduced by unsafeCoerce can hide constructor
          -- parameters. Its shorter argument list cannot instantiate this layout.
          if Array.length mapped < arity then Array.replicate arity TypeValue
          else Array.take arity mapped
  _ -> map (const TypeValue) vars

data ConstructionForm = Definition | Saturated

constructionTypeArguments :: ConstructionForm -> CodegenMetadata -> String -> ConstructorFields -> ExprType -> Array GoType
constructionTypeArguments form metadata modNameStr fields ctorType
  | Set.member "*" metadata.sharedRecords = map (const TypeValue) fields.vars
  | otherwise = case form, ctorType of
  -- Definitions retain the available prefix of a TypeApp, without padding.
  -- Saturated TypeApps use the ordinary erased fallback in typeArguments.
  Definition, TypeApp _ _ -> case appliedAdt ctorType of
    Just adt -> Array.take (Array.length fields.vars)
      (canonicalContainerArguments metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors adt.fullName adt.args
        (map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) adt.args))
    Nothing -> map (const TypeValue) fields.vars
  _, _ -> typeArguments metadata modNameStr (Just (Array.length fields.vars)) fields.vars ctorType

type PreparedConstructor =
  { layout :: ConstructorLayout
  , fieldTypeArgs :: Array GoType
  , typeArgs :: Array GoType
  , pointerType :: GoType
  , leafPointerType :: Maybe GoType
  , adtFullName :: Maybe String
  }

prepare :: ConstructionForm -> CodegenMetadata -> String -> String -> String -> ExprType -> PreparedConstructor
prepare form metadata modNameStr fallbackModule name ctorType =
  let
    expectedType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr ctorType
    ctorLayout = layout metadata fallbackModule name (Just expectedType)
    { identity, fields } = ctorLayout
    adtFullName = case ctorType of
      ADT fullName _ _ -> Just fullName
      _ -> case identity.key of
        "Data_Tuple.Tuple" -> Just "Data.Tuple.Tuple"
        "Data_Maybe.Just" -> Just "Data.Maybe.Maybe"
        "Data_Maybe.Nothing" -> Just "Data.Maybe.Maybe"
        "Data_Either.Left" -> Just "Data.Either.Either"
        "Data_Either.Right" -> Just "Data.Either.Either"
        _ -> Nothing
    -- Boxed-only multi-constructor sum ADTs (e.g. `Control.Monad.Rec.Class.Step`)
    -- are always represented as `gopurs_runtime.Value`, whose payloads mandate
    -- erased `Value` type arguments. Allocate them erased directly instead of
    -- specializing nested containers only to deep-rebox them back to `Value`
    -- (which turns `tailRec` list accumulators quadratic).
    isBoxedOnlySum = case form, expectedType, adtFullName of
      Saturated, TypeValue, Just fullName ->
        not (Map.member fullName unboxableADTs) && not (Set.member identity.structName metadata.elidedCtors)
      _, _, _ -> false
    typeArgs =
      if isBoxedOnlySum then map (const TypeValue) fields.vars
      else constructionTypeArguments form metadata modNameStr fields ctorType
    pointerType = structPointer identity typeArgs
    leafPointerType = map
      (\leaf ->
        let
          -- Definitions historically resolve leaf workers in the current
          -- module; saturated constructors use the resolved defining module.
          leafModule = case form of
            Definition -> modNameStr
            Saturated -> identity.moduleName
        in
          structPointer
            { baseStructName: leaf.nodeBaseStruct
            , fullName: identity.fullName
             , structName: (constructorNames leafModule leaf.nodeCtor).structName
             , symbol: (constructorNames leafModule leaf.nodeCtor).symbol
            }
            typeArgs)
      (Map.lookup identity.baseStructName metadata.pointerAdtLeaves)
  in
    { layout: ctorLayout, fieldTypeArgs: typeArgs, typeArgs, pointerType, leafPointerType, adtFullName }

-- Construction is free to choose the representation its consumer already
-- requires. This changes allocation only; the source type still supplies the
-- declaration and callback annotations.
withExpectedRepresentation :: Maybe GoType -> PreparedConstructor -> PreparedConstructor
withExpectedRepresentation expected prepared =
  let
    withStructAdt = case expected, prepared.adtFullName of
      Just (TypeStructValue adtName _), Nothing ->
        let
          parts = String.split (Pattern ".") adtName
          adtMod = String.joinWith "_" (Array.take (Array.length parts - 1) parts)
        in
          if adtMod == prepared.layout.identity.moduleName then
            prepared { adtFullName = Just adtName }
          else prepared
      _, _ -> prepared
    chosen = case expected of
      Just TypeValue -> Just (map (const TypeValue) withStructAdt.typeArgs)
      Just (TypeStructPointer pointer)
        | pointer.baseStructName == withStructAdt.layout.identity.baseStructName
            || (case withStructAdt.leafPointerType of
              Just (TypeStructPointer leaf) -> pointer.baseStructName == leaf.baseStructName
              _ -> false) -> Just pointer.typeArgs
      _ -> Nothing
  in
    case chosen of
      Just args | Array.length args == Array.length withStructAdt.typeArgs -> withStructAdt
        { typeArgs = args
        , fieldTypeArgs = args
        , pointerType = structPointer withStructAdt.layout.identity args
        , leafPointerType = map (case _ of
            TypeStructPointer pointer -> structPointer pointer args
            other -> other) withStructAdt.leafPointerType
        }
      _ -> withStructAdt

fieldType :: CodegenMetadata -> String -> ConstructorFields -> Array GoType -> Int -> GoType
fieldType metadata modNameStr info args index = case Array.index info.fields index of
  Just ty ->
    let
      genericType = exprTypeToGenericGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors info.vars modNameStr ty
      env = Map.fromFoldable (Array.zip info.vars args)
    in
      instantiateGenericGoType env genericType
  Nothing -> TypeValue

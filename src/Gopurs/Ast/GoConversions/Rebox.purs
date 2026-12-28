module Gopurs.Ast.GoConversions.Rebox
  ( request
  , requestRef
  , generate
  , functionName
  , CoerceField
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Effect (Effect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState)
import Gopurs.Host.Diagnostics as Diagnostics
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), StructPointer, rawGo, structTypeIdentity)
import Gopurs.Ast.GoSymbol as Symbol
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.GoTypes as GoTypes
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Metadata.ReboxMetadata (ReboxFields)
import PureScript.Backend.Optimizer.FfiSupport (hashString)

type CoerceField = GoExpr -> GoType -> GoType -> GoExpr

functionName :: String -> StructPointer -> StructPointer -> String
functionName moduleName source target =
  "Rebox_" <> moduleName <> "_" <> hashString (structTypeIdentity source.structName source.typeArgs)
    <> "_" <> hashString (structTypeIdentity target.structName target.typeArgs)

-- The converter has already established equal runtime constructor identities.
-- Requesting a helper records the directed pair; it does not render fields yet.
request :: Ref CodegenState -> String -> GoExpr -> StructPointer -> StructPointer -> GoExpr
request stateRef moduleName expr source target =
  GoCall (requestRef stateRef moduleName source target) [ expr ]

requestRef :: Ref CodegenState -> String -> StructPointer -> StructPointer -> GoExpr
requestRef stateRef moduleName source target = unsafePerformEffect do
  registerPair stateRef (TypeStructPointer source) (TypeStructPointer target)
  pure (GoRef (SymbolReference (Symbol.generated moduleName (functionName moduleName source target))))

registerPair :: Ref CodegenState -> GoType -> GoType -> Effect Unit
registerPair stateRef source target = do
  state <- Ref.read stateRef
  let pairs = state.reboxPairs
  if Set.member (Tuple source target) pairs then pure unit
  else Ref.modify_ (\s -> s { reboxPairs = Set.insert (Tuple source target) pairs }) stateRef

-- Keep the existing diagnostic and omission when no field metadata is known.
findFields :: CodegenMetadata -> String -> Maybe ReboxFields
findFields metadata baseStructName =
  case Map.lookup baseStructName metadata.reboxFields of
    Just info -> Just info
    Nothing -> unsafePerformEffect do
      Diagnostics.log ("ERROR: Rebox missing! b1=" <> baseStructName <> " keysCtor: " <> String.joinWith ", " (map fst (Map.toUnfoldable metadata.ctorTypes :: Array (Tuple String _))))
      pure Nothing

-- Instantiating a field in both environments chooses its conversion. Calling
-- coerceField may request another helper, including this same recursive pair.
convertFields :: String -> CoerceField -> CodegenMetadata -> String -> ReboxFields -> Array GoType -> Array GoType -> Array (Tuple String GoExpr)
convertFields inputVar coerceField metadata moduleName info sourceArgs targetArgs =
  let
    sourceEnv = Map.fromFoldable (Array.zip info.vars sourceArgs)
    targetEnv = Map.fromFoldable (Array.zip info.vars targetArgs)
  in
    Array.mapWithIndex
      (\index fieldType ->
        let
          fieldName = "V" <> show index
          genericType = GoTypes.structFieldGoTypeOf metadata info.vars moduleName fieldType
          sourceType = GoTypes.instantiateGenericGoType sourceEnv genericType
          targetType = GoTypes.instantiateGenericGoType targetEnv genericType
        in
          Tuple fieldName (coerceField (GoStructAccess (GoVar inputVar) fieldName) sourceType targetType))
      info.fields

findSingleTailSelfRec :: String -> String -> Array (Tuple String GoExpr) -> Maybe String
findSingleTailSelfRec fnName inputVar fields =
  let
    isSelfRec (Tuple fieldName expr) = case expr of
      GoCall (GoRef (SymbolReference sym)) [ GoStructAccess (GoVar v) argField ]
        | sym.name == fnName && v == inputVar && argField == fieldName -> true
      _ -> false
    selfRecFields = Array.filter isSelfRec fields
    otherFields = Array.filter (not <<< isSelfRec) fields
  in
    case selfRecFields of
      [ Tuple recField _ ]
        | Array.all (\(Tuple _ expr) -> not (String.contains (Pattern fnName) (printGoExpr expr))) otherFields ->
            Just recField
      _ -> Nothing

renderIterativeBody :: String -> String -> Array (Tuple String GoExpr) -> String
renderIterativeBody targetPath recField otherFields =
  let
    assignments = String.joinWith "\n" (map (\(Tuple fieldName expr) -> "\t\t_node." <> fieldName <> " = " <> printGoExpr expr) otherFields)
  in
    "\tif in == nil { return nil }\n"
      <> "\tvar _head, _tail *" <> targetPath <> "\n"
      <> "\tvar _slab []" <> targetPath <> "\n"
      <> "\tvar _sidx int\n"
      <> "\t_scap := 64\n"
      <> "\tfor _cur := in; _cur != nil; _cur = _cur." <> recField <> " {\n"
      <> "\t\tvar _node *" <> targetPath <> "\n"
      <> "\t\tif _sidx < len(_slab) {\n"
      <> "\t\t\t_node = &_slab[_sidx]\n"
      <> "\t\t\t_sidx++\n"
      <> "\t\t} else {\n"
      <> "\t\t\t_slab = make([]" <> targetPath <> ", _scap)\n"
      <> "\t\t\t_node = &_slab[0]\n"
      <> "\t\t\t_sidx = 1\n"
      <> "\t\t\tif _scap < 4096 { _scap <<= 1 }\n"
      <> "\t\t}\n"
      <> assignments <> "\n"
      <> "\t\tif _tail == nil {\n"
      <> "\t\t\t_head = _node\n"
      <> "\t\t\t_tail = _node\n"
      <> "\t\t} else {\n"
      <> "\t\t\t_tail." <> recField <> " = _node\n"
      <> "\t\t\t_tail = _node\n"
      <> "\t\t}\n"
      <> "\t}\n"
      <> "\treturn _head"

renderBody :: String -> Array (Tuple String GoExpr) -> String
renderBody targetPath fields =
  let
    -- Preserve the printed-identity check: phantom parameters can share the
    -- same immutable layout. Rc is not read by these conversions.
    allIdentity = Array.all (\(Tuple fieldName expr) -> printGoExpr expr == "in." <> fieldName) fields
  in
    if allIdentity then
      "\tif in == nil { return nil }\n\treturn (*" <> targetPath <> ")(unsafe.Pointer(in))"
    else
      let assignments = String.joinWith "\n" (map (\(Tuple fieldName expr) -> "\t\tout." <> fieldName <> " = " <> printGoExpr expr) fields)
      in "\tif in == nil { return nil }\n\tout := &" <> targetPath <> "{}\n" <> assignments <> "\n\treturn out"

renderFunction :: CoerceField -> CodegenMetadata -> String -> Map String GoDecl -> Tuple GoType GoType -> Maybe (Tuple String GoDecl)
renderFunction coerceField metadata moduleName generated (Tuple sourceType targetType) =
  case sourceType, targetType of
    TypeStructPointer source, TypeStructPointer target | source.baseStructName == target.baseStructName ->
      let name = functionName moduleName source target
      in
        if Map.member name generated then Nothing
        else case findFields metadata source.baseStructName of
          Just info ->
            let
              fields = convertFields "in" coerceField metadata moduleName info source.typeArgs target.typeArgs
              bodyText = case findSingleTailSelfRec name "in" fields of
                Just recField ->
                  let
                    curFields = convertFields "_cur" coerceField metadata moduleName info source.typeArgs target.typeArgs
                    otherFields = Array.filter (\(Tuple fieldName _) -> fieldName /= recField) curFields
                  in
                    renderIterativeBody target.fullPath recField otherFields
                Nothing ->
                  renderBody target.fullPath fields
              declaration = GoFunctionDecl
                { name: Symbol.generated moduleName name, params: [ Tuple "in" sourceType ], result: targetType
                , body: rawGo bodyText
                }
            in
              Just (Tuple name declaration)
          Nothing -> Nothing
    _, _ -> Nothing

-- Each wave reads the ordered set of requested pairs. Field conversions can
-- extend it; keep rendering until a wave adds no declaration. Deduplicate and
-- return by helper name, preserving the existing Map order and collision rules.
generate :: CodegenMetadata -> Ref CodegenState -> String -> CoerceField -> Effect (Array GoDecl)
generate metadata stateRef moduleName coerceField = loop Map.empty
  where
  loop generated = do
    state <- Ref.read stateRef
    let
      newFunctions = Map.fromFoldable
        (Array.mapMaybe (renderFunction coerceField metadata moduleName generated) (Array.fromFoldable state.reboxPairs))
      nextGenerated = Map.union generated newFunctions
    if Map.isEmpty newFunctions then
      pure (Array.fromFoldable (Map.values nextGenerated))
    else
      loop nextGenerated

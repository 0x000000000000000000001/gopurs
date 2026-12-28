module Gopurs.Ast.GoTypes
  ( isClosedRowTail
  , flattenRow
  , closedRowFields
  , isCompositeGoType
  , visibleRecordFields
  , printExprType
  , AppliedAdt
  , appliedAdt
  , isBytesExprType
  , exprTypeToGoType
  , exprTypeToGoTypeWith
  , goTypeOf
  , exprTypeToGenericGoType
  , exprTypeToGenericGoTypeWith
  , genericGoTypeOf
  , structFieldGoType
  , structFieldGoTypeWith
  , structFieldGoTypeOf
  , instantiateGenericGoType
  ) where

import Prelude

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Metadata.AdtMetadata (FlatSumAdts, PointerAdtPaths)
import Gopurs.Ast.ChurchSum as ChurchSum
import Gopurs.Ast.GoAst (GoType(..), constructorNames, structPointer)
import Gopurs.Ast.GoConversions.NativeAdts (isFlatSumSlots, nativeSlot)
import Gopurs.Ast.GoSymbol (GoSymbol)
import Gopurs.Metadata.SharedContainerLayout (canonicalContainerArguments)
import Gopurs.Metadata.SharedRecordLayout (isListFieldShared, isSharedRecord)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))

-- Diagnostic rendering of TAST annotations, shared by codegen and FFI comments.
printExprType :: ExprType -> String
printExprType = case _ of
  Int -> "Int"
  Number -> "Number"
  String -> "String"
  Char -> "Char"
  Boolean -> "Boolean"
  Unit -> "Unit"
  TypeLevelString s -> "(TypeLevelString " <> s <> ")"
  Array e -> "(Array " <> printExprType e <> ")"
  Func args ret -> "(Func [" <> String.joinWith ", " (map printExprType args) <> "] " <> printExprType ret <> ")"
  Record row -> "(Record " <> printExprType row <> ")"
  Row props tail ->
    let
      tailStr = case tail of
        Nothing -> "Empty"
        Just t -> printExprType t
    in
      "(Row [" <> String.joinWith ", " (map (\(Tuple k v) -> k <> ": " <> printExprType v) props) <> "] " <> tailStr <> ")"
  TypeApp c args -> "(TypeApp " <> printExprType c <> " [" <> String.joinWith ", " (map printExprType args) <> "])"
  ForAll vars body -> "(ForAll [" <> String.joinWith ", " vars <> "] " <> printExprType body <> ")"
  TypeLam vars body -> "(TypeLam [" <> String.joinWith ", " vars <> "] " <> printExprType body <> ")"
  ConstrainedType _ body -> "(ConstrainedType " <> printExprType body <> ")"
  ADT _ path args -> "(ADT " <> show path <> " [" <> String.joinWith ", " (map printExprType args) <> "])"
  TypeVar v -> "(TypeVar " <> v <> ")"
  Any -> "Any"

-- Only an absent tail (possibly through nested Row chains) proves that a row
-- is closed. An unknown tail (Any or TypeVar) may contain additional fields,
-- which a native struct would discard.
isClosedRowTail :: Maybe ExprType -> Boolean
isClosedRowTail Nothing = true
isClosedRowTail (Just (Row _ tail)) = isClosedRowTail tail
isClosedRowTail _ = false

-- Flatten nested Row chains (e.g. Row [] (Just (Row [a: Int] Nothing))
-- produced by row-variable substitution) into a single field array and final tail.
flattenRow :: ExprType -> { fields :: Array (Tuple String ExprType), tail :: Maybe ExprType }
flattenRow = case _ of
  Row fields Nothing -> { fields, tail: Nothing }
  Row fields (Just rest@(Row _ _)) ->
    let flat = flattenRow rest
    in { fields: fields <> flat.fields, tail: flat.tail }
  Row fields tail -> { fields, tail }
  other -> { fields: [], tail: Just other }

closedRowFields :: ExprType -> Maybe (Array (Tuple String ExprType))
closedRowFields row = case flattenRow row of
  { fields, tail: Nothing } -> Just fields
  _ -> Nothing

-- Composite annotations describe a value's shape, not a requirement to copy
-- it into a native representation. A boxed producer can remain boxed until a
-- consumer explicitly requests fields, elements or a concrete worker ABI.
-- In particular this does not authorize mutating or reinterpreting its storage.
isCompositeGoType :: GoType -> Boolean
isCompositeGoType = case _ of
  TypeRecord _ -> true
  TypeNativeArray _ -> true
  TypeStructPointer _ -> true
  _ -> false

-- Row.Union can retain duplicate labels in the TAST. Only the first
-- occurrence is visible in the runtime record, including its field type.
visibleRecordFields :: forall a. Array (Tuple String a) -> Array (Tuple String a)
visibleRecordFields = Array.nubBy (comparing \(Tuple label _) -> label)

type AppliedAdt = { fullName :: String, path :: Array String, args :: Array ExprType }

-- Read nested applications from the inside out, after the arguments already
-- carried by the ADT. This does not unwrap ForAll or constrained annotations.
appliedAdt :: ExprType -> Maybe AppliedAdt
appliedAdt ty = go ty []
  where
  go (TypeApp fn args) applied = go fn (args <> applied)
  go (ADT fullName path args) applied = Just { fullName, path, args: args <> applied }
  go _ _ = Nothing

-- Standard PureScript binary types mapped canonically to Go `[]byte`:
-- `Data.ArrayBuffer.Types.ArrayBuffer` and `Data.ArrayBuffer.Types.Uint8Array`
-- (`Data.ArrayBuffer.Types.ArrayView Data.ArrayBuffer.Types.Uint8`).
isBytesExprType :: ExprType -> Boolean
isBytesExprType ty = case appliedAdt ty of
  Just { fullName, path, args } ->
    ((fullName == "Data.ArrayBuffer.Types.ArrayBuffer" || path == [ "Data", "ArrayBuffer", "Types", "ArrayBuffer" ]) && Array.null args)
      || ((fullName == "Data.ArrayBuffer.Types.Uint8Array" || path == [ "Data", "ArrayBuffer", "Types", "Uint8Array" ]) && Array.null args)
      || ((fullName == "Data.ArrayBuffer.Types.ArrayView" || path == [ "Data", "ArrayBuffer", "Types", "ArrayView" ])
          && case args of
            [ elem ] -> case appliedAdt elem of
              Just e -> (e.fullName == "Data.ArrayBuffer.Types.Uint8" || e.path == [ "Data", "ArrayBuffer", "Types", "Uint8" ]) && Array.null e.args
              Nothing -> false
            _ -> false)
  Nothing -> false

-- TAST annotations and ADT metadata select the internal Go representation.
-- FFI wrappers separately reconcile it with the declared foreign Go signature.
exprTypeToGoType :: Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> String -> ExprType -> GoType
exprTypeToGoType = exprTypeToGoTypeWith Map.empty

goTypeOf
  :: forall r
   . { sharedRecords :: Set.Set String
     , pointerAdtPaths :: PointerAdtPaths
     , enumAdts :: Set.Set String
     , elidedCtors :: Set.Set String
     , flatSumAdts :: FlatSumAdts
     | r
     }
  -> String
  -> ExprType
  -> GoType
goTypeOf m = exprTypeToGoTypeWith m.flatSumAdts m.sharedRecords m.pointerAdtPaths m.enumAdts m.elidedCtors

exprTypeToGoTypeWith :: FlatSumAdts -> Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> String -> ExprType -> GoType
exprTypeToGoTypeWith _ _ _ _ _ _ Int = TypeInt64
exprTypeToGoTypeWith _ _ _ _ _ _ Number = TypeFloat64
exprTypeToGoTypeWith _ _ _ _ _ _ String = TypeString
exprTypeToGoTypeWith _ _ _ _ _ _ Char = TypeString
exprTypeToGoTypeWith _ _ _ _ _ _ Boolean = TypeBool
exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr (Array ty) =
  TypeNativeArray (exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr ty)
exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr (Record row) | Just fields <- closedRowFields row =
  recordGoType sharedRecords elided (exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr) fields
exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr ty@(ForAll _ _)
  | not (Set.member "*" sharedRecords)
  , Just churchTy <- ChurchSum.churchSumGoType (exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr) ty =
      churchTy
exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr ty = case appliedAdt ty of
  Just { fullName, path, args } ->
    if isBytesExprType ty then TypeBytes
    else if (fullName == "Data.Float32.Float32" || path == [ "Data", "Float32", "Float32" ]) && Array.null args then TypeFloat32
    else
    let
      -- Value annotations test elision using the ADT path, before looking up
      -- its payload constructor. Generic fields below use that constructor.
      annotationNames = adtConstructorNames path (fromMaybe "" (Array.last path))
      toGoType = exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr
    in
      if Set.member annotationNames.structName elided then TypeValue
      else if Set.member fullName enumAdts then TypeUint32
      else case Map.lookup fullName flatSumAdts of
        Just info -> TypeStructValue fullName info.slots
        Nothing -> case lookupPointerAdt fullName ptrPaths of
          Just info ->
            let names = adtConstructorNames path info.ctorName
            in structPointer { baseStructName: names.baseStructName, fullName, structName: names.structName, symbol: names.symbol }
              (if Set.member "*" sharedRecords then Array.replicate info.arity TypeValue
               else canonicalContainerArguments ptrPaths enumAdts elided fullName args
                 (valueTypeArguments info.arity (map toGoType args)))
          Nothing -> TypeValue
  Nothing -> TypeValue

-- Ordinary type variables fall back to Value. In a generic declaration,
-- variables listed in typeVars can instead become Go type parameters.
exprTypeToGenericGoType :: Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> Array String -> String -> ExprType -> GoType
exprTypeToGenericGoType = exprTypeToGenericGoTypeWith Map.empty

genericGoTypeOf
  :: forall r
   . { sharedRecords :: Set.Set String
     , pointerAdtPaths :: PointerAdtPaths
     , enumAdts :: Set.Set String
     , elidedCtors :: Set.Set String
     , flatSumAdts :: FlatSumAdts
     | r
     }
  -> Array String
  -> String
  -> ExprType
  -> GoType
genericGoTypeOf m = exprTypeToGenericGoTypeWith m.flatSumAdts m.sharedRecords m.pointerAdtPaths m.enumAdts m.elidedCtors

exprTypeToGenericGoTypeWith :: FlatSumAdts -> Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> Array String -> String -> ExprType -> GoType
exprTypeToGenericGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided typeVars modNameStr (Record row) | Just fields <- closedRowFields row =
  recordGoType sharedRecords elided (exprTypeToGenericGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided typeVars modNameStr) fields
exprTypeToGenericGoTypeWith _ _ _ _ _ typeVars _ (TypeVar v) | Array.elem v typeVars = TypeGenericParam v
exprTypeToGenericGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided typeVars modNameStr ty = case appliedAdt ty of
  Just { fullName, path, args } ->
    if isBytesExprType ty then TypeBytes
    else if (fullName == "Data.Float32.Float32" || path == [ "Data", "Float32", "Float32" ]) && Array.null args then TypeFloat32
    else if Set.member fullName enumAdts then TypeUint32
    else case Map.lookup fullName flatSumAdts of
      Just info -> TypeStructValue fullName info.slots
      Nothing -> case lookupPointerAdt fullName ptrPaths of
        Just info ->
          let
            names = adtConstructorNames path info.ctorName
            toGoType = exprTypeToGenericGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided typeVars modNameStr
          in
            if Set.member names.structName elided then TypeValue
            else structPointer { baseStructName: names.baseStructName, fullName, structName: names.structName, symbol: names.symbol }
              (if Set.member "*" sharedRecords then Array.replicate info.arity TypeValue
               else canonicalContainerArguments ptrPaths enumAdts elided fullName args
                 (genericTypeArguments toGoType typeVars info.arity args))
        Nothing -> TypeValue
  -- Arrays and other annotations retain the ordinary value representation.
  Nothing -> exprTypeToGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elided modNameStr ty

recordGoType :: Set.Set String -> Set.Set String -> (ExprType -> GoType) -> Array (Tuple String ExprType) -> GoType
recordGoType sharedRecords elided toGoType fields
  | isSharedRecord sharedRecords fields = TypeValue
  | otherwise =
      let
        eraseLists = isListFieldShared sharedRecords fields
      in
        TypeRecord (map (\(Tuple name ty) -> Tuple name (recordFieldGoType sharedRecords elided eraseLists toGoType ty))
          (Array.sortBy (comparing \(Tuple name _) -> name) (visibleRecordFields fields)))

-- Closed non-shared records can store concrete Data.Either.Either and small
-- scalar/flat-sum Data.Maybe.Maybe payloads inline as value structs instead of
-- heap-allocating pointers or boxing through gopurs_runtime.Value. When the
-- enclosing record shape crosses a function-value boundary with List fields,
-- keep List fields in *Cons[Value] so BoxRec/UnboxRec stay O(1).
recordFieldGoType :: Set.Set String -> Set.Set String -> Boolean -> (ExprType -> GoType) -> ExprType -> GoType
recordFieldGoType sharedRecords elided eraseLists toGoType ty
  | eraseLists
  , Just { fullName: "Data.List.Types.List", args } <- appliedAdt ty
  , Array.length args == 1 =
      case toGoType ty of
        TypeStructPointer ptr | ptr.fullName == "Data.List.Types.List" ->
          structPointer ptr (map (const TypeValue) ptr.typeArgs)
        other -> other
  | not (Set.member "*" sharedRecords)
  , Just { fullName: "Data.Either.Either", path, args: [ leftTy, rightTy ] } <- appliedAdt ty
  , not (Set.member (adtConstructorNames path "Left").structName elided)
  , not (Set.member (adtConstructorNames path "Right").structName elided) =
      let
        leftSlot = nativeSlot (toGoType leftTy)
        rightSlot = nativeSlot (toGoType rightTy)
      in
        if (leftSlot /= TypeValue || rightSlot /= TypeValue)
          && not (containsGenericParam leftSlot)
          && not (containsGenericParam rightSlot) then
          TypeStructValue "Data.Either.Either" [ leftSlot, rightSlot, TypeBool ]
        else toGoType ty
  | not (Set.member "*" sharedRecords)
  , Just { fullName: "Data.Maybe.Maybe", path, args: [ elemTy ] } <- appliedAdt ty
  , not (Set.member (adtConstructorNames path "Just").structName elided)
  , not (Set.member (adtConstructorNames path "Nothing").structName elided) =
      let
        slot = nativeSlot (toGoType elemTy)
      in
        if isSmallInlineMaybeSlot slot then
          TypeStructValue "Data.Maybe.Maybe" [ slot, TypeBool ]
        else toGoType ty
  | otherwise = toGoType ty

isSmallInlineMaybeSlot :: GoType -> Boolean
isSmallInlineMaybeSlot = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeFloat32 -> true
  TypeBool -> true
  TypeString -> true
  TypeUint32 -> true
  TypeBytes -> true
  TypeStructValue _ slots -> isFlatSumSlots slots
  _ -> false

containsGenericParam :: GoType -> Boolean
containsGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeStructPointer { typeArgs } -> Array.any containsGenericParam typeArgs
  TypeRecord fields -> Array.any (\(Tuple _ t) -> containsGenericParam t) fields
  TypePointer inner -> containsGenericParam inner
  TypeNativeArray inner -> containsGenericParam inner
  TypeFunc args ret -> Array.any containsGenericParam args || containsGenericParam ret
  TypeResults types -> Array.any containsGenericParam types
  TypeStructValue _ fields -> Array.any containsGenericParam fields
  TypeChurchSum variants slots -> Array.any (\(Tuple _ t) -> containsGenericParam t) variants || Array.any containsGenericParam slots
  _ -> false

lookupPointerAdt :: String -> PointerAdtPaths -> Maybe { ctorName :: String, arity :: Int, sharedPairs :: Array (Array ExprType) }
lookupPointerAdt fullName paths = case Map.lookup fullName paths of
  Just info -> Just info
  Nothing -> Map.lookup (fullName <> "$Dict") paths

adtConstructorNames :: Array String -> String -> { baseStructName :: String, structName :: String, symbol :: GoSymbol }
adtConstructorNames path =
  let
    moduleName = String.joinWith "." (Array.take (Array.length path - 1) path)
    modulePrefix = String.replaceAll (Pattern ".") (Replacement "_") moduleName
  in
    constructorNames modulePrefix

-- A value keeps the supplied prefix, pads missing slots with Value, and drops
-- excess arguments. Its pointer always has the metadata's declared arity.
valueTypeArguments :: Int -> Array GoType -> Array GoType
valueTypeArguments arity args =
  let supplied = Array.take arity args
  in supplied <> Array.replicate (arity - Array.length supplied) TypeValue

-- A generic field needs a complete instantiation. Otherwise it inherits all
-- declaration parameters when their count fits, or erases every slot to Value.
genericTypeArguments :: (ExprType -> GoType) -> Array String -> Int -> Array ExprType -> Array GoType
genericTypeArguments toGoType vars arity args
  | arity == 0 = []
  | Array.length args == arity = map toGoType args
  | Array.length vars == arity = map TypeGenericParam vars
  | otherwise = Array.replicate arity TypeValue

structFieldGoType :: Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> Array String -> String -> ExprType -> GoType
structFieldGoType = structFieldGoTypeWith Map.empty

structFieldGoTypeOf
  :: forall r
   . { sharedRecords :: Set.Set String
     , pointerAdtPaths :: PointerAdtPaths
     , enumAdts :: Set.Set String
     , elidedCtors :: Set.Set String
     , flatSumAdts :: FlatSumAdts
     | r
     }
  -> Array String
  -> String
  -> ExprType
  -> GoType
structFieldGoTypeOf m = structFieldGoTypeWith m.flatSumAdts m.sharedRecords m.pointerAdtPaths m.enumAdts m.elidedCtors

structFieldGoTypeWith :: FlatSumAdts -> Set.Set String -> PointerAdtPaths -> Set.Set String -> Set.Set String -> Array String -> String -> ExprType -> GoType
structFieldGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elidedCtors typeVars modStr ty =
  case exprTypeToGenericGoTypeWith flatSumAdts sharedRecords ptrPaths enumAdts elidedCtors typeVars modStr ty of
    TypeInterface _ -> TypeValue
    TypeStructValue _ _ -> TypeValue
    TypeChurchSum _ _ -> TypeValue
    other -> other

instantiateGenericGoType :: Map.Map String GoType -> GoType -> GoType
instantiateGenericGoType env (TypeGenericParam v) = fromMaybe TypeValue (Map.lookup v env)
instantiateGenericGoType env (TypeRecord fields) = TypeRecord (map (\(Tuple k v) -> Tuple k (instantiateGenericGoType env v)) fields)
instantiateGenericGoType env (TypeNativeArray ty) = TypeNativeArray (instantiateGenericGoType env ty)
instantiateGenericGoType env (TypeStructPointer pointer) =
  structPointer pointer (map (instantiateGenericGoType env) pointer.typeArgs)
instantiateGenericGoType env (TypeFunc args ret) = TypeFunc (map (instantiateGenericGoType env) args) (instantiateGenericGoType env ret)
instantiateGenericGoType env (TypeResults results) = TypeResults (map (instantiateGenericGoType env) results)
instantiateGenericGoType env (TypeStructValue name fields) = TypeStructValue name (map (instantiateGenericGoType env) fields)
instantiateGenericGoType env (TypeChurchSum variants slots) =
  TypeChurchSum (map (\(Tuple k v) -> Tuple k (instantiateGenericGoType env v)) variants) (map (instantiateGenericGoType env) slots)
instantiateGenericGoType _ t = t

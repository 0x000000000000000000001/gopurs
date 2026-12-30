module Gopurs.Metadata.SharedContainerLayout (canonicalContainerArguments) where

import Prelude

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Ast.GoAst (GoType(..), constructorNames)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))

-- Source preparation selects products observed at higher-order boundaries.
-- Sharing their generic payloads avoids recursive copies of containing lists.
-- Purely native products retain their native fields. This selects a calling
-- representation; it is not an ownership or escape proof.
canonicalContainerArguments :: PointerAdtPaths -> Set.Set String -> Set.Set String -> String -> Array ExprType -> Array GoType -> Array GoType
canonicalContainerArguments paths enums elided name args mapped =
  if Array.length args /= Array.length mapped then mapped
  else if sharedPair name args || deepReboxTuple name mapped || deepReboxList name mapped || nestedBoxedList name mapped then map (const TypeValue) mapped
  else case args of
    [ element ] | name == "Data.List.Types.List" && pointer name 1 -> case applied element [] of
      Just pair | sharedPair pair.name pair.args -> map (const TypeValue) mapped
      _ -> mapped
    _ -> mapped
  where
  -- A Tuple carrying a deep-reboxing payload (typed slice of structs/records,
  -- or a nested/array-bearing record such as CST SourceToken) triggers O(N) or
  -- multi-allocation Rebox loops on every Value boundary. Likewise a Tuple
  -- whose slots are already boxed (Value / []Value) avoids repeated
  -- heap-allocating Rebox pairs at polymorphic boundaries (e.g. Writer Array).
  -- Keep flat scalar records and primitive/scalar tuples native.
  deepReboxTuple fullName goArgs = fullName == "Data.Tuple.Tuple"
    && pointer fullName 2
    && not (Array.any hasGenericParam goArgs)
    && (Array.any isDeepReboxPayload goArgs || allBoxedArrayTuple goArgs)

  -- A List carrying a deep-reboxing payload (composite record, typed slice of
  -- records/structs, or a non-Tuple parameterized pointer ADT with typed args)
  -- would otherwise trigger O(N) deep-copy Rebox + BoxRec/UnboxRec on every
  -- Value, STRef, or polymorphic boundary. Keep scalar lists and unselected
  -- flat-Tuple lists native.
  deepReboxList fullName goArgs = fullName == "Data.List.Types.List"
    && pointer fullName 1
    && not (Array.any hasGenericParam goArgs)
    && case goArgs of
      [ elem ] -> isDeepReboxPayload elem || isNonTupleTypedPointer elem
      _ -> false

  isNonTupleTypedPointer = case _ of
    TypeStructPointer sp | sp.fullName /= "Data.Tuple.Tuple" && sp.fullName /= "Data.List.Types.List" ->
      Array.any (_ /= TypeValue) sp.typeArgs
    _ -> false

  isDeepReboxPayload = case _ of
    TypeNativeArray (TypeStructPointer _) -> true
    TypeNativeArray (TypeRecord _) -> true
    TypeRecord fields -> Array.any (\(Tuple _ fieldTy) -> isCompositeRecordField fieldTy) fields
    _ -> false

  isCompositeRecordField = case _ of
    TypeRecord _ -> true
    TypeNativeArray _ -> true
    TypeStructPointer sp -> Array.any (_ /= TypeValue) sp.typeArgs
    _ -> false

  allBoxedArrayTuple goArgs =
    Array.any (_ == TypeNativeArray TypeValue) goArgs
      && Array.all (\ty -> ty == TypeValue || ty == TypeNativeArray TypeValue) goArgs

  -- A List whose elements are already boxed Cons[Value] pointers otherwise
  -- triggers O(N) outer-list Rebox copies at polymorphic Data.List boundaries
  -- (e.g. Dodo.Internal.Buffer), while List (List Int) stays native.
  nestedBoxedList fullName goArgs = fullName == "Data.List.Types.List"
    && pointer fullName 1
    && case goArgs of
      [ TypeStructPointer { fullName: "Data.List.Types.List", typeArgs: [ TypeValue ] } ] -> true
      _ -> false

  hasGenericParam = case _ of
    TypeGenericParam _ -> true
    TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
    TypeRecord fields -> Array.any (\(Tuple _ t) -> hasGenericParam t) fields
    TypePointer inner -> hasGenericParam inner
    TypeNativeArray inner -> hasGenericParam inner
    TypeFunc argTypes ret -> Array.any hasGenericParam argTypes || hasGenericParam ret
    TypeResults types -> Array.any hasGenericParam types
    TypeStructValue _ fields -> Array.any hasGenericParam fields
    _ -> false
  pointer fullName arity = case Map.lookup fullName paths of
    Just info | info.arity == arity ->
      let
        parts = String.split (Pattern ".") fullName
        moduleName = String.joinWith "." (Array.take (Array.length parts - 1) parts)
        prefix = String.replaceAll (Pattern ".") (Replacement "_") moduleName
        names = constructorNames prefix info.ctorName
        legacyNames = constructorNames moduleName info.ctorName
      in not (Set.member names.structName elided || Set.member legacyNames.structName elided)
    _ -> false

  sharedPair fullName elements = fullName == "Data.Tuple.Tuple"
    && pointer fullName 2
    && case elements of
      [ record, tag ] -> scalarRecord record && enum tag && selected elements
      _ -> false

  selected elements = case Map.lookup "Data.Tuple.Tuple" paths of
    Just info -> Array.any (samePair elements) info.sharedPairs
    _ -> false

  samePair left right = case pairShape left, pairShape right of
    Just a, Just b -> a == b
    _, _ -> false

  pairShape [ Record (Row fields Nothing), tag ] = case applied tag [] of
    Just adt | Array.null adt.args -> Just
      { fields: Array.sortBy (comparing \(Tuple label _) -> label)
          (Array.nubBy (comparing \(Tuple label _) -> label) fields)
      , tag: adt.name
      }
    _ -> Nothing
  pairShape _ = Nothing

  enum ty = case applied ty [] of
    Just adt -> Array.null adt.args && Set.member adt.name enums
    _ -> false

  scalarRecord (Record (Row fields Nothing)) = not (Array.null fields)
    && Array.all (\(Tuple _ ty) -> scalar ty) fields
  scalarRecord _ = false

  scalar Int = true
  scalar Number = true
  scalar Boolean = true
  scalar Char = true
  scalar String = true
  scalar _ = false

  applied (TypeApp fn extra) collected = applied fn (extra <> collected)
  applied (ADT fullName _ original) collected = Just { name: fullName, args: original <> collected }
  applied _ _ = Nothing

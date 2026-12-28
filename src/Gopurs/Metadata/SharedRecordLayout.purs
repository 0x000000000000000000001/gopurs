module Gopurs.Metadata.SharedRecordLayout (RecordShapeDeclarations, buildRecordShapeDeclarations, collectSharedUsageChunk, collectSharedRecordShapes, isSharedRecord, isListFieldShared, moduleRecordObservations) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Metadata.SharedContainerUsage (collectPairs, foldFunctionTypes)
import PureScript.Backend.Optimizer.CoreFn (Ann, ExprType(..), Module(..))

type Fields = Array (Tuple String ExprType)
type RecordShapeDeclarations = Map.Map String { arity :: Int, boxed :: Boolean }

buildRecordShapeDeclarations :: PointerAdtPaths -> Set String -> Array (Module Ann) -> RecordShapeDeclarations
buildRecordShapeDeclarations pointers enums modules =
  Map.fromFoldable (Array.concatMap moduleDeclarations modules)
  where
  moduleDeclarations (Module mod) = Array.mapMaybe (\declaration ->
    let name = unwrap mod.name <> "." <> declaration.name
    in
      if Map.member name pointers then Nothing
      else Just (Tuple name
        { arity: Array.length declaration.vars
        , boxed: not (Set.member name enums)
        })) mod.dataDecls

-- Fused single-pass observation of both shared container pairs and shared
-- record shapes for a chunk of modules. Safe to run in parallel over disjoint
-- module chunks and merge with Set.union / Set.difference.
collectSharedUsageChunk
  :: RecordShapeDeclarations
  -> Array (Module Ann)
  -> { pairs :: Set (Array ExprType), selected :: Set String, nativeLoops :: Set String }
collectSharedUsageChunk declarations modules =
  foldFunctionTypes
    { value: \ty acc ->
        { pairs: collectPairs ty acc.pairs
        , selected: collectShapes declarations ty acc.selected
        , nativeLoops: acc.nativeLoops
        }
    , recursive: \ty acc -> acc { nativeLoops = collectNativeLoop ty acc.nativeLoops }
    }
    { pairs: Set.empty, selected: Set.empty, nativeLoops: Set.empty }
    modules

-- A source function-value boundary is evidence of repeated record conversion,
-- not a proof of escape, ownership or a gain for every program. Restrict the
-- policy to flat nested records surrounding already boxed ADT payloads. Scalar
-- aggregates, native pointers, arrays and unknown fields retain native layouts.
collectSharedRecordShapes :: PointerAdtPaths -> Set String -> Array (Module Ann) -> Set String
collectSharedRecordShapes pointers enums modules =
  let
    declarations = buildRecordShapeDeclarations pointers enums modules
    observed = foldFunctionTypes
      { value: \ty acc -> acc { selected = collectShapes declarations ty acc.selected }
      , recursive: \ty acc -> acc { nativeLoops = collectNativeLoop ty acc.nativeLoops }
      }
      { selected: Set.empty, nativeLoops: Set.empty }
      modules
  in Set.difference observed.selected observed.nativeLoops

collectShapes :: RecordShapeDeclarations -> ExprType -> Set String -> Set String
collectShapes declarations = collect
  where
  leaf ty | scalar ty = Just false
  leaf ty = case applied ty [] of
    Just adt -> case Map.lookup adt.name declarations of
      Just declaration | declaration.arity == Array.length adt.args -> Just declaration.boxed
      _ -> Nothing
    Nothing -> Nothing

  fieldAllowed (Tuple _ (Record (Row fields Nothing))) =
    let visible = visibleFields fields
    in not (Array.null visible) && allVisibleLeaf visible
  fieldAllowed (Tuple _ ty) = isJust (leaf ty)

  allVisibleLeaf xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = true
      | otherwise = case Array.index xs i of
          Nothing -> true
          Just (Tuple _ ty) -> if isJust (leaf ty) then loop (i + 1) else false

  anyVisibleBoxedLeaf xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just (Tuple _ ty) -> if leaf ty == Just true then true else loop (i + 1)

  hasBoxedNestedField (Tuple _ (Record (Row fields Nothing))) =
    anyVisibleBoxedLeaf (visibleFields fields)
  hasBoxedNestedField _ = false

  allFieldsAllowed xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = true
      | otherwise = case Array.index xs i of
          Nothing -> true
          Just f -> if fieldAllowed f then loop (i + 1) else false

  anyBoxedNestedField xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just f -> if hasBoxedNestedField f then true else loop (i + 1)

  selectVisible visible selected
    | not (hasClosedRecordField visible) = selected
    | allFieldsAllowed visible && anyBoxedNestedField visible =
        case recordKeyVisible visible of
          Just key -> Set.insert key selected
          Nothing -> selected
    | otherwise = selected

  collect ty selected = case ty of
    Func args result -> collect result (foldExprTypes args selected)
    ForAll _ body -> collect body selected
    ConstrainedType _ body -> collect body selected
    Array element -> collect element selected
    Record (Row fields Nothing) ->
      let
        visible = visibleFields fields
        withList =
          if hasListField visible then
            case listFieldKeyVisible visible of
              Just key -> Set.insert key selected
              Nothing -> selected
          else selected
      in
        if hasNoNestedType fields then withList
        else if not (hasClosedRecordField fields) then collectFieldsNoSort fields withList
        else collectFieldsVisible visible (selectVisible visible withList)
    Record row -> collect row selected
    Row fields _ ->
      if hasNoNestedType fields then selected
      else collectFieldsNoSort fields selected
    ADT _ _ args -> foldExprTypes args selected
    TypeApp fn extra | isAdtHead fn -> foldExprTypes extra (collect fn selected)
    _ -> selected

  foldExprTypes xs acc0 = loop 0 acc0
    where
    n = Array.length xs
    loop i acc
      | i >= n = acc
      | otherwise = case Array.index xs i of
          Nothing -> acc
          Just x -> loop (i + 1) (collect x acc)

  isAdtHead (ADT _ _ _) = true
  isAdtHead (TypeApp fn _) = isAdtHead fn
  isAdtHead _ = false

  collectFieldsNoSort fields selected =
    if hasNoDuplicateLabels fields then collectFieldsVisible fields selected
    else collectFieldsVisible (visibleFields fields) selected

  collectFieldsVisible visible selected = loop 0 selected
    where
    n = Array.length visible
    loop i acc
      | i >= n = acc
      | otherwise = case Array.index visible i of
          Nothing -> acc
          Just (Tuple _ ty) -> loop (i + 1) (collect ty acc)

-- A recursive worker carrying both a scalar control/state parameter and a
-- direct record argument may perform many native updates after one callback.
-- Preserve that family's native ABI even if a function-value use selected it.
-- This conservative guard is independent of the result type; it protects
-- reductions and loops returning their accumulator. It is not a complete
-- frequency analysis or a universal performance guarantee.
collectNativeLoop :: ExprType -> Set String -> Set String
collectNativeLoop ty selected =
  let args = directArguments ty
  in
    if Array.any scalar args then foldl collectDirectRecord selected args
    else selected
  where
  collectDirectRecord acc (Record (Row fields Nothing)) = case recordKey fields of
    Just key -> Set.insert key acc
    Nothing -> acc
  collectDirectRecord acc _ = acc

  directArguments (ForAll _ body) = directArguments body
  directArguments (ConstrainedType _ body) = directArguments body
  directArguments (Func args result) = args <> directArguments result
  directArguments _ = []

-- Per-module invariant for collectSharedRecordShapes: independent of cross-module
-- declarations, captures every recordKey observed in function-value or recursive
-- scalar-loop contexts. Equal observations + equal dataDecls/classDecls prove
-- identical sharedRecords without rescanning unchanged modules.
moduleRecordObservations :: Module Ann -> { value :: Array String, recursive :: Array String }
moduleRecordObservations mod =
  let
    observed = foldFunctionTypes
      { value: \ty acc -> acc { selected = collectValue ty acc.selected }
      , recursive: \ty acc -> acc { nativeLoops = collectLoop ty acc.nativeLoops }
      }
      { selected: Set.empty, nativeLoops: Set.empty }
      [ mod ]
  in
    { value: Set.toUnfoldable observed.selected
    , recursive: Set.toUnfoldable observed.nativeLoops
    }
  where
  collectValue ty selected = case ty of
    Func args result -> collectValue result (foldl (flip collectValue) selected args)
    ForAll _ body -> collectValue body selected
    ConstrainedType _ body -> collectValue body selected
    Array element -> collectValue element selected
    Record (Row fields Nothing) ->
      let
        visible = visibleFields fields
        next0 = case recordKeyVisible visible of
          Just key -> Set.insert key selected
          Nothing -> selected
        next =
          if hasListField visible then
            case listFieldKeyVisible visible of
              Just key -> Set.insert key next0
              Nothing -> next0
          else next0
      in foldl (\acc (Tuple _ fty) -> collectValue fty acc) next visible
    Record row -> collectValue row selected
    Row fields _ -> foldl (\acc (Tuple _ fty) -> collectValue fty acc) selected (visibleFields fields)
    _ -> case applied ty [] of
      Just adt -> foldl (flip collectValue) selected adt.args
      Nothing -> selected

  collectLoop ty selected =
    let args = directArgs ty
    in
      if Array.any scalar args then foldl collectDirectRec selected args
      else selected

  collectDirectRec selected (Record (Row fields Nothing)) = case recordKey fields of
    Just key -> Set.insert key selected
    Nothing -> selected
  collectDirectRec selected _ = selected

  directArgs (ForAll _ body) = directArgs body
  directArgs (ConstrainedType _ body) = directArgs body
  directArgs (Func args result) = args <> directArgs result
  directArgs _ = []

isSharedRecord :: Set String -> Fields -> Boolean
isSharedRecord selected fields =
  if Set.isEmpty selected then false
  else if Set.member "*" selected then true
  else case recordKey fields of
    Just key -> Set.member key selected
    Nothing -> false

-- A closed record carrying a recursive Data.List.Types.List field observed at
-- a function-value boundary keeps its native Go struct layout, while erasing
-- its List fields to *Cons[Value] so BoxRec/UnboxRec stay O(1) instead of
-- deep-copying the entire list on every boundary crossing.
isListFieldShared :: Set String -> Fields -> Boolean
isListFieldShared selected fields =
  if Set.isEmpty selected || Set.member "*" selected then false
  else
    let visible = visibleFields fields
    in hasListField visible && case listFieldKeyVisible visible of
      Just key -> Set.member key selected
      Nothing -> false

isListField :: ExprType -> Boolean
isListField ty = case applied ty [] of
  Just adt -> adt.name == "Data.List.Types.List" && Array.length adt.args == 1
  Nothing -> false

hasListField :: Fields -> Boolean
hasListField fields = loop 0
  where
  n = Array.length fields
  loop i
    | i >= n = false
    | otherwise = case Array.index fields i of
        Nothing -> false
        Just (Tuple _ ty) -> if isListField ty then true else loop (i + 1)

listFieldKeyVisible :: Fields -> Maybe String
listFieldKeyVisible visible =
  if Array.null visible then Nothing
  else Just ("l(" <> String.joinWith "," (map (\(Tuple name ty) -> atom name <> if isListField ty then ":L" else "") visible) <> ")")

-- The selection above proves the declaration and exact arity of every ADT
-- leaf. Its boxed/enum representation is independent of the arguments, so the
-- key keeps the ADT identity and arity rather than scoped type variables. Bare
-- unknown fields cannot form a key. Length prefixes keep arbitrary labels and
-- type names distinct without depending on a host-specific hash.
recordKey :: Fields -> Maybe String
recordKey fields = recordKeyVisible (visibleFields fields)

recordKeyVisible :: Fields -> Maybe String
recordKeyVisible = fieldsKeyVisible true

fieldsKeyVisible :: Boolean -> Fields -> Maybe String
fieldsKeyVisible nested visible =
  if Array.null visible then Nothing
  else map (\parts -> "r(" <> String.joinWith "" parts <> ")") (traverse fieldKey visible)
  where
  fieldKey (Tuple name ty) = map (\key -> atom name <> key) (valueKey ty)
  valueKey (Record (Row innerFields Nothing)) | nested = fieldsKeyVisible false (visibleFields innerFields)
  valueKey ty = case scalarKey ty of
    Just key -> Just key
    Nothing -> case applied ty [] of
      Just adt -> Just ("a" <> atom adt.name <> show (Array.length adt.args) <> ";")
      Nothing -> Nothing

atom :: String -> String
atom value = show (String.length value) <> ":" <> value

hasClosedRecordField :: Fields -> Boolean
hasClosedRecordField fields = loop 0
  where
  n = Array.length fields
  loop i
    | i >= n = false
    | otherwise = case Array.index fields i of
        Nothing -> false
        Just (Tuple _ (Record (Row _ Nothing))) -> true
        Just _ -> loop (i + 1)

isLeafWithoutRecords :: ExprType -> Boolean
isLeafWithoutRecords = case _ of
  Int -> true
  Number -> true
  Boolean -> true
  Char -> true
  String -> true
  TypeVar _ -> true
  Any -> true
  ADT _ _ args -> Array.null args
  _ -> false

hasNoNestedType :: Fields -> Boolean
hasNoNestedType = Array.all (\(Tuple _ ty) -> isLeafWithoutRecords ty)

hasNoDuplicateLabels :: Fields -> Boolean
hasNoDuplicateLabels fields =
  let n = Array.length fields
  in
    if n <= 1 then true
    else if isStrictlySorted fields then true
    else if n <= 8 then checkSmall 0 n
    else false
  where
  checkSmall i n
    | i >= n = true
    | otherwise = case Array.index fields i of
        Nothing -> true
        Just (Tuple a _) ->
          if existsFrom (i + 1) n a then false
          else checkSmall (i + 1) n
  existsFrom j n a
    | j >= n = false
    | otherwise = case Array.index fields j of
        Just (Tuple b _) | a == b -> true
        _ -> existsFrom (j + 1) n a

isStrictlySorted :: Fields -> Boolean
isStrictlySorted fields = go 1
  where
  n = Array.length fields
  go i
    | i >= n = true
    | otherwise = case Array.index fields (i - 1), Array.index fields i of
        Just (Tuple a _), Just (Tuple b _) | a < b -> go (i + 1)
        _, _ -> false

-- Fast O(N) zero-alloc path when labels are already strictly ascending (no
-- duplicates, already sorted); single O(N log N) Map pass otherwise, keeping
-- the first occurrence of any shadowed duplicate label and sorting ascending.
visibleFields :: Fields -> Fields
visibleFields fields
  | Array.length fields <= 1 = fields
  | isStrictlySorted fields = fields
  | otherwise = Map.toUnfoldable $
      foldl (\acc (Tuple label ty) -> if Map.member label acc then acc else Map.insert label ty acc) Map.empty fields

scalar :: ExprType -> Boolean
scalar = isJust <<< scalarKey

scalarKey :: ExprType -> Maybe String
scalarKey Int = Just "i"
scalarKey Number = Just "n"
scalarKey Boolean = Just "b"
scalarKey Char = Just "c"
scalarKey String = Just "s"
scalarKey _ = Nothing

applied :: ExprType -> Array ExprType -> Maybe { name :: String, args :: Array ExprType }
applied (TypeApp fn extra) collected = applied fn (extra <> collected)
applied (ADT name _ original) collected = Just { name, args: original <> collected }
applied _ _ = Nothing

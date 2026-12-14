module Gopurs.Metadata.SharedContainerUsage (collectSharedContainerPairs, collectPairs, foldFunctionValueTypes, foldFunctionTypes) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Cache.TypeMemo as TypeMemo
import PureScript.Backend.Optimizer.CoreFn (Ann(..), Bind(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), ExprType(..), Guard(..), Module(..), Prop(..), exprAnn)

type Pairs = Set.Set (Array ExprType)

-- A source higher-order boundary can retain the generic calling ABI after
-- specialization. Share only concrete product families observed there, rather
-- than changing every native list with the same structural shape. This is a
-- representation heuristic: it proves neither escape nor exclusive ownership.
-- Codegen still validates the enum, pointer declarations and complete layout.
collectSharedContainerPairs :: Array (Module Ann) -> Pairs
collectSharedContainerPairs = foldFunctionValueTypes collectPairs Set.empty

-- Visit each annotation observed in a function-value context. Consumers decide
-- which nested type families matter to their own representation policy.
foldFunctionValueTypes :: forall a. (ExprType -> a -> a) -> a -> Array (Module Ann) -> a
foldFunctionValueTypes collect = foldFunctionTypes { value: collect, recursive: \_ result -> result }

-- The same walk also exposes recursive binding signatures, including local
-- groups. Consumers can combine positive boundary evidence with loop guards
-- without walking expressions a second time or reinterpreting usage counts.
foldFunctionTypes
  :: forall a
   . { value :: ExprType -> a -> a, recursive :: ExprType -> a -> a }
  -> a
  -> Array (Module Ann)
  -> a
foldFunctionTypes visitors initial modules = unsafePerformEffect do
  memo <- TypeMemo.create
  pure (foldl (collectModule memo) initial modules)
  where
  collectModule memo result (Module mod) =
    foldl (\acc ty -> case ty of
      Just value -> collectType memo false value acc
      Nothing -> acc)
      (foldl (collectBind memo) result mod.decls)
      (Map.values mod.foreign)

  collectBind memo result = case _ of
    NonRec binding -> collectBinding memo result binding
    Rec bindings -> foldl (collectRecursiveBinding memo) result bindings

  collectRecursiveBinding memo result binding@(Binding (Ann ann) _ _) =
    let
      withSignature = case ann.type of
        Just ty ->
          if TypeMemo.markBit memo ty 4 then result
          else visitors.recursive ty result
        Nothing -> result
    in collectBinding memo withSignature binding

  collectBinding memo result (Binding ann _ body) =
    let value = not (leadingLambda body)
    in collectExpr memo value body (collectAnn memo value ann result)

  leadingLambda (ExprAbs _ _ _) = true
  leadingLambda (ExprTypeApp _ body _) = leadingLambda body
  leadingLambda _ = false

  collectAnn memo value (Ann ann) result = case ann.type of
    Just ty -> collectType memo value ty result
    Nothing -> result

  collectExpr memo value expression result =
    let withType = collectAnn memo value (exprAnn expression) result
    in case expression of
      ExprLit _ literal -> foldl (flip (collectExpr memo true)) withType literal
      ExprApp _ fn argument -> collectExpr memo true argument (collectExpr memo false fn withType)
      ExprAbs _ _ body -> collectExpr memo (not (leadingLambda body)) body withType
      ExprLet _ bindings body -> collectExpr memo value body (foldl (collectBind memo) withType bindings)
      ExprTypeApp _ body _ -> collectExpr memo value body withType
      ExprCase _ scrutinees alternatives -> foldl (collectAlternative memo value)
        (foldl (flip (collectExpr memo true)) withType scrutinees) alternatives
      ExprAccessor _ record _ -> collectExpr memo true record withType
      ExprUpdate _ record props -> foldl (\acc (Prop _ field) -> collectExpr memo true field acc)
        (collectExpr memo true record withType) props
      ExprVar _ _ -> withType
      ExprConstructor _ _ _ _ -> withType

  collectAlternative memo value result (CaseAlternative _ alternative) = case alternative of
    Unconditional body -> collectExpr memo value body result
    Guarded guards -> foldl (\acc (Guard condition body) -> collectExpr memo value body (collectExpr memo true condition acc)) result guards

  -- Ordinary curried arrows describe one direct function. A function in an
  -- argument/container slot is a value; returned functions are also observed
  -- at their expression uses.
  collectType memo value ty result = case ty of
    Int -> result
    Number -> result
    String -> result
    Char -> result
    Boolean -> result
    Unit -> result
    Any -> result
    TypeVar _ -> result
    TypeLevelString _ -> result
    _ ->
      let bit = if value then 2 else 1
      in if TypeMemo.markBit memo ty bit then result
         else case ty of
           ForAll _ body -> collectType memo value body result
           ConstrainedType _ body -> collectType memo value body result
           Func _ _ | value -> visitors.value ty result
           Func args output -> collectDirectResult memo output (foldl (flip (collectType memo true)) result args)
           Array element -> collectType memo true element result
           Record row -> collectType memo true row result
           Row fields _ -> foldl (\acc (Tuple _ field) -> collectType memo true field acc) result fields
           ADT _ _ args -> foldl (flip (collectType memo true)) result args
           TypeApp fn extra | isAdtHead fn -> foldl (flip (collectType memo true)) (collectType memo true fn result) extra
           _ -> result

  isAdtHead (ADT _ _ _) = true
  isAdtHead (TypeApp fn _) = isAdtHead fn
  isAdtHead _ = false

  collectDirectResult memo (Func args output) result = collectDirectResult memo output (foldl (flip (collectType memo true)) result args)
  collectDirectResult memo (ForAll _ body) result = collectDirectResult memo body result
  collectDirectResult memo (ConstrainedType _ body) result = collectDirectResult memo body result
  collectDirectResult memo output result = collectType memo true output result

-- Once a function value is observed, retain concrete product arguments nested
-- in its inputs/results. Unknown, open or polymorphic products are excluded.
collectPairs :: ExprType -> Pairs -> Pairs
collectPairs ty pairs = case ty of
  Func args result -> collectPairs result (foldl (flip collectPairs) pairs args)
  ForAll _ body -> collectPairs body pairs
  ConstrainedType _ body -> collectPairs body pairs
  Array element -> collectPairs element pairs
  Record row -> collectPairs row pairs
  Row fields _ -> foldl (\acc (Tuple _ field) -> collectPairs field acc) pairs fields
  _ -> case applied ty [] of
    Just adt ->
      let
        selected = case adt.args of
          [ record, tag ] | adt.name == "Data.Tuple.Tuple" && scalarRecord record -> case applied tag [] of
            Just enum | Array.null enum.args -> Set.insert [ orderedRecord record, ADT enum.name enum.path [] ] pairs
            _ -> pairs
          _ -> pairs
      in foldl (flip collectPairs) selected adt.args
    Nothing -> pairs

scalarRecord :: ExprType -> Boolean
scalarRecord (Record (Row fields Nothing)) = not (Array.null fields)
  && Array.all (\(Tuple _ field) -> scalar field) fields
  where
  scalar Int = true
  scalar Number = true
  scalar Boolean = true
  scalar Char = true
  scalar String = true
  scalar _ = false
scalarRecord _ = false

-- The native record layout also orders labels; row spelling must not produce
-- duplicate decisions for the same product family.
orderedRecord :: ExprType -> ExprType
orderedRecord (Record (Row fields Nothing)) = Record (Row (Array.sortBy (comparing \(Tuple name _) -> name) fields) Nothing)
orderedRecord other = other

applied :: ExprType -> Array ExprType -> Maybe { name :: String, path :: Array String, args :: Array ExprType }
applied (TypeApp fn extra) collected = applied fn (extra <> collected)
applied (ADT name path original) collected = Just { name, path, args: original <> collected }
applied _ _ = Nothing

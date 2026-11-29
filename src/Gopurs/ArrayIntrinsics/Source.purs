module Gopurs.ArrayIntrinsics.Source
  ( arraySource
  , borrowedArraySource
  ) where

import Data.Maybe (Maybe(..))
import Gopurs.GoAst (GoExpr(..), GoType(..))

-- Bind an already evaluated array without copying its elements. Native slices
-- retain their element type; boxed arrays expose their existing Value buffer.
-- Callers own the value binding and when this source binding is emitted.
arraySource :: String -> String -> GoType -> { assignment :: GoExpr, target :: String, elementType :: GoType }
arraySource valueName arrayName = case _ of
  TypeNativeArray inner ->
    { assignment: GoAssign arrayName (GoVar valueName), target: arrayName, elementType: inner }
  _ ->
    { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar valueName ])
    , target: arrayName, elementType: TypeValue
    }

-- Read-only scalar view for fold consumers: borrows packed []int64, []string,
-- or []float64 directly without allocating a []Value copy.
borrowedArraySource :: Maybe GoType -> String -> String -> GoType -> { assignment :: GoExpr, target :: String, elementType :: GoType }
borrowedArraySource requestedElement valueName arrayName = case _ of
  TypeNativeArray inner ->
    { assignment: GoAssign arrayName (GoVar valueName), target: arrayName, elementType: inner }
  _ -> case requestedElement of
    Just TypeInt64 ->
      { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ GoVar valueName ])
      , target: arrayName, elementType: TypeInt64
      }
    Just TypeString ->
      { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoVar valueName ])
      , target: arrayName, elementType: TypeString
      }
    Just TypeFloat64 ->
      { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ GoVar valueName ])
      , target: arrayName, elementType: TypeFloat64
      }
    _ ->
      { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar valueName ])
      , target: arrayName, elementType: TypeValue
      }

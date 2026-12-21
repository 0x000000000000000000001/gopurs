module Gopurs.Intrinsics.ArrayIntrinsics.Source
  ( arraySource
  , borrowedArraySource
  , borrowedArraySourceWith
  ) where

import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))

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

-- Read-only view for array consumers: borrows packed []int64, []string,
-- []float64, or TypeTypedArray record slices directly without allocating
-- a boxed []Value copy.
borrowedArraySource :: Maybe GoType -> String -> String -> GoType -> { assignment :: GoExpr, target :: String, elementType :: GoType }
borrowedArraySource = borrowedArraySourceWith (\_ -> Nothing)

borrowedArraySourceWith
  :: (Array (Tuple String GoType) -> Maybe GoExpr)
  -> Maybe GoType
  -> String
  -> String
  -> GoType
  -> { assignment :: GoExpr, target :: String, elementType :: GoType }
borrowedArraySourceWith recordUnboxer requestedElement valueName arrayName = case _ of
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
    Just TypeFloat32 ->
      { assignment: GoAssign arrayName
          (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowTypedSlice")
            [ GoVar valueName
            , GoFuncLit [ Tuple "_f32v" TypeValue ] []
                (GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Unbox") [ TypeFloat32 ]) [ GoVar "_f32v" ])
                TypeFloat32
            ])
      , target: arrayName, elementType: TypeFloat32
      }
    Just (TypeRecord fields)
      | Just unboxFn <- recordUnboxer fields ->
          { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowTypedSlice") [ GoVar valueName, unboxFn ])
          , target: arrayName, elementType: TypeRecord fields
          }
    _ ->
      { assignment: GoAssign arrayName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar valueName ])
      , target: arrayName, elementType: TypeValue
      }

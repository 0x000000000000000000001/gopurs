module Gopurs.Intrinsics.ArrayEquality (emit) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ModuleName(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(Accessor))

-- Only canonical scalar Eq dictionaries justify native equality. An arbitrary
-- Eq instance, even for a newtype over the same scalar, retains its callback.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args =
  case emitEqArrayDict translate context nextId fn args of
    Just result -> Just result
    Nothing -> emitEqArrayImpl translate context nextId fn args

emitEqArrayImpl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEqArrayImpl translate context nextId fn args = do
  guard (isEqName context "eqArrayImpl" fn)
  case args of
    [ eqFn ] ->
      case scalarEqImpl context eqFn of
        Just TypeString ->
          Just { stmts: StmtEmpty, expr: GoSelector (GoVar "gopurs_runtime") "EqualStrArrayFunc", exprType: TypeValue, nextId }
        Just TypeInt64 ->
          Just { stmts: StmtEmpty, expr: GoSelector (GoVar "gopurs_runtime") "EqualIntArrayFunc", exprType: TypeValue, nextId }
        Just TypeFloat64 ->
          Just { stmts: StmtEmpty, expr: GoSelector (GoVar "gopurs_runtime") "EqualFloatArrayFunc", exprType: TypeValue, nextId }
        _ ->
          let
            res = translate (childContext context Nothing) nextId eqFn
            eqBox = coerceGoExpr context.codegenStateRef context.modNameStr res.expr res.exprType TypeValue
          in
            Just
              { stmts: res.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "EqualArrayFunc") [ eqBox ]
              , exprType: TypeValue
              , nextId: res.nextId
              }
    [ eqFn, left, right ] ->
      case scalarEqImpl context eqFn of
        Just scalarType ->
          Just (emitScalarArrayEq translate context nextId scalarType [ left, right ])
        Nothing ->
          let
            captured = CallArguments.capture { prefix: "arrayEqImpl_arg_", markUsed: false }
              (\_ currentId value -> translate (childContext context Nothing) currentId value)
              nextId [ eqFn, left, right ]
            arg index = fromMaybe (rawGo "gopurs_runtime.Value{}") (Array.index captured.exprs index)
            argType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
            boxed index = coerceGoExpr context.codegenStateRef context.modNameStr (arg index) (argType index) TypeValue
          in
            Just
              { stmts: captured.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "EqualArrayWith") [ boxed 0, boxed 1, boxed 2 ]
              , exprType: TypeBool
              , nextId: captured.nextId
              }
    _ -> Nothing

emitEqArrayDict :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEqArrayDict translate context nextId fn args = do
  { dictionary, inputs } <- case unwrapTcoExpr fn, args of
    Accessor dictionary (GetProp "eq"), [ left, right ] ->
      Just { dictionary, inputs: [ left, right ] }
    _, [ dictionary, left, right ] | isEqName context "eq" fn ->
      Just { dictionary, inputs: [ left, right ] }
    _, _ -> Nothing
  let Tuple arrayEq spine = collectGoSpine dictionary
  guard (isEqName context "eqArray" arrayEq)
  scalar <- case getGoSpineArgs spine of
    [ scalar ] -> Just scalar
    _ -> Nothing
  scalarType <- scalarEquality context scalar
  pure (emitScalarArrayEq translate context nextId scalarType inputs)

emitScalarArrayEq :: TranslateExpr -> ExprContext -> Int -> GoType -> Array TcoExpr -> ExprResult
emitScalarArrayEq translate context@{ codegenStateRef, modNameStr } nextId scalarType inputs =
  let
    -- Canonical scalar Eq dictionaries are pure library instances whose runtime
    -- representation is unused by the native equality loop. Capture only the
    -- two array operands in source order.
    captured = CallArguments.capture { prefix: "arrayEq_arg_", markUsed: true }
      (\_ currentId value ->
        let result = translate (childContext context Nothing) currentId value
        in case scalarType, result.expr of
          TypeInt64, GoUnboxIntArray source -> result { expr = source, exprType = TypeValue }
          _, _ -> result)
      nextId inputs
    arg index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    suffix = show captured.nextId
    leftName = "arrayEq_left_" <> suffix
    rightName = "arrayEq_right_" <> suffix
    indexName = "arrayEq_index_" <> suffix
    left = arraySource "arrayEq_leftValue" leftName (argType 0)
    right = arraySource "arrayEq_rightValue" rightName (argType 1)
    element source = coerceGoExpr codegenStateRef modNameStr
      (GoIndex (rawGo ("(" <> source.target <> ")")) (GoVar indexName)) source.elementType scalarType
    length source = GoCall (GoVar "len") [ rawGo source.target ]
    bothNative = left.elementType == scalarType && right.elementType == scalarType
    slicesEqual = GoRaw { text: "slices.Equal", imports: [ "slices" ] }
    equalIntSlices = GoSelector (GoVar "gopurs_runtime") "EqualIntArray"
    nativeEqual = if scalarType == TypeInt64 then equalIntSlices else slicesEqual
    leftIsValue = argType 0 == TypeValue
    rightIsValue = argType 1 == TypeValue
    fastPath =
      if scalarType == TypeInt64 && not bothNative then
        if left.elementType == TypeInt64 && rightIsValue && right.elementType == TypeValue then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualIntArrayWithValue") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
        else if leftIsValue && left.elementType == TypeValue && right.elementType == TypeInt64 then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualIntArrayWithValue") [ GoVar "arrayEq_rightValue", GoVar "arrayEq_leftValue" ]) ]
        else if leftIsValue && rightIsValue && left.elementType == TypeValue && right.elementType == TypeValue then
          [ GoIfElse (rawGo "arrayEq_leftValue.Type == gopurs_runtime.TypeByteArray && arrayEq_rightValue.Type == gopurs_runtime.TypeByteArray")
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualByteArray")
                  [ rawGo "gopurs_runtime.ByteSlice(arrayEq_leftValue)", rawGo "gopurs_runtime.ByteSlice(arrayEq_rightValue)" ]) ]
              [ GoIfElse (rawGo "arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array")
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualInt32Array")
                      [ rawGo "gopurs_runtime.Int32Slice(arrayEq_leftValue)", rawGo "gopurs_runtime.Int32Slice(arrayEq_rightValue)" ]) ]
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualIntArrayValues") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
              ]
          ]
        else []
      else if scalarType == TypeString && not bothNative then
        if left.elementType == TypeString && rightIsValue && right.elementType == TypeValue then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualStrArrayWithValue") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
        else if leftIsValue && left.elementType == TypeValue && right.elementType == TypeString then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualStrArrayWithValue") [ GoVar "arrayEq_rightValue", GoVar "arrayEq_leftValue" ]) ]
        else if leftIsValue && rightIsValue && left.elementType == TypeValue && right.elementType == TypeValue then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualStrArrayValues") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
        else []
      else if scalarType == TypeFloat64 && not bothNative then
        if left.elementType == TypeFloat64 && rightIsValue && right.elementType == TypeValue then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualFloatArrayWithValue") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
        else if leftIsValue && left.elementType == TypeValue && right.elementType == TypeFloat64 then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualFloatArrayWithValue") [ GoVar "arrayEq_rightValue", GoVar "arrayEq_leftValue" ]) ]
        else if leftIsValue && rightIsValue && left.elementType == TypeValue && right.elementType == TypeValue then
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "EqualFloatArrayValues") [ GoVar "arrayEq_leftValue", GoVar "arrayEq_rightValue" ]) ]
        else []
      else []
    compareBody = if bothNative then
      [ left.assignment
      , right.assignment
      , GoReturn (GoCall nativeEqual [ rawGo left.target, rawGo right.target ])
      ]
      else if not (Array.null fastPath) then
      fastPath
      else
      [ left.assignment
      , right.assignment
      , GoIfElse (GoBinOp "!=" (length left) (length right)) [ GoReturn (rawGo "false") ] []
      , GoForRange (indexName <> " := range " <> left.target)
          [ GoIfElse (GoBinOp "!=" (element left) (element right)) [ GoReturn (rawGo "false") ] [] ]
      ]
    expr = GoCall (GoFuncLit []
      ([ GoAssign "arrayEq_leftValue" (arg 0)
       , GoAssign "arrayEq_rightValue" (arg 1)
       ] <> compareBody) (rawGo "true") TypeBool) []
  in { stmts: captured.stmts, expr, exprType: TypeBool, nextId: captured.nextId }

isEqName :: ExprContext -> String -> TcoExpr -> Boolean
isEqName { modNameStr } name expression = case qualifiedTarget expression of
  Just target -> target.name == name && case target.mbMod of
    Just (ModuleName "Data.Eq") -> true
    Nothing -> modNameStr == "Data_Eq" || modNameStr == "Data.Eq"
    _ -> false
  Nothing -> false

scalarEquality :: ExprContext -> TcoExpr -> Maybe GoType
scalarEquality context scalar
  | isEqName context "eqInt" scalar = Just TypeInt64
  | isEqName context "eqNumber" scalar = Just TypeFloat64
  | isEqName context "eqBoolean" scalar = Just TypeBool
  | isEqName context "eqChar" scalar || isEqName context "eqString" scalar = Just TypeString
  | otherwise = Nothing

scalarEqImpl :: ExprContext -> TcoExpr -> Maybe GoType
scalarEqImpl context fn
  | isEqName context "eqIntImpl" fn = Just TypeInt64
  | isEqName context "eqNumberImpl" fn = Just TypeFloat64
  | isEqName context "eqBooleanImpl" fn = Just TypeBool
  | isEqName context "eqCharImpl" fn || isEqName context "eqStringImpl" fn = Just TypeString
  | otherwise = case unwrapTcoExpr fn of
      Accessor dict (GetProp "eq") -> scalarEquality context dict
      _ -> Nothing

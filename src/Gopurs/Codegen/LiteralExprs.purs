module Gopurs.Codegen.LiteralExprs
  ( array
  , record
  ) where

import Prelude

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.Tuple (Tuple(..), fst)
import Gopurs.Codegen.ExprAnalysis (bindFieldFunctionParameters)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoConversions.NativeAdts (isFlatSumSlots)
import Gopurs.Ast.GoTypes (closedRowFields, genericGoTypeOf, goTypeOf)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Codegen.RecordExprs as RecordExprs
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Prop(..))

-- Array elements are translated in source order without an expected child type.
-- Choose their common representation only afterwards, then adapt every element.
array :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ExprResult
array translateExpr context@{ metadata, codegenStateRef, modNameStr, mbExpectedExprType, mbExpectedGoType } nextId elements =
  let
    expectedChurchElem = case mbExpectedGoType of
      Just (TypeNativeArray elem@(TypeChurchSum _ _)) -> Just elem
      _ -> case mbExpectedExprType of
        Just ty -> case genericGoTypeOf metadata [] modNameStr ty of
          TypeNativeArray elem@(TypeChurchSum _ _) -> Just elem
          _ -> Nothing
        Nothing -> Nothing
    child = (childContext context Nothing) { mbExpectedGoType = expectedChurchElem }
    values = Array.foldl
      (\acc element ->
        let result = translateExpr child acc.nextId element
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      elements
  in
    case nativeElementType context values.exprTypes of
      Just elementType ->
        let
          arrayType = TypeNativeArray elementType
          converted = Array.zipWith (\expr ty -> coerceGoExpr codegenStateRef modNameStr expr ty elementType)
            values.exprs values.exprTypes
        in
          { stmts: values.stmts
          , expr: rawGo (goTypeToStr arrayType <> "{" <> String.joinWith ", " (map printGoExpr converted) <> "}")
          , exprType: arrayType
          , nextId: values.nextId
          }
      Nothing ->
        let
          boxed = Array.zipWith (boxGoExpr codegenStateRef modNameStr) values.exprs values.exprTypes
          arrExpr = case Array.length boxed of
            0 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ rawGo "nil" ]
            n | n <= 4 -> GoCall (GoSelector (GoVar "gopurs_runtime") ("Array" <> show n)) boxed
            _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "Array")
              [ rawGo ("[]gopurs_runtime.Value{" <> String.joinWith ", " (map printGoExpr boxed) <> "}") ]
        in
          { stmts: values.stmts
          , expr: arrExpr
          , exprType: TypeValue
          , nextId: values.nextId
          }

-- An annotation may specialize a uniform layout, including an empty array.
-- Mixed source representations still use Value even with an expected type.
nativeElementType :: ExprContext -> Array GoType -> Maybe GoType
nativeElementType { metadata, modNameStr, mbExpectedExprType } elementTypes =
  let
    first = Array.head elementTypes
    uniform = Array.all (\ty -> Just ty == first) elementTypes
    expected = case mbExpectedExprType of
      Just ty -> case genericGoTypeOf metadata [] modNameStr ty of
        TypeNativeArray elementType -> Just elementType
        _ -> Nothing
      Nothing -> Nothing
    selected = case expected of
      Just ty -> Just ty
      Nothing -> if uniform then first else Nothing
  in
    case selected of
      Just ty@(TypeChurchSum _ _)
        | Array.all (\t -> t == ty || t == TypeValue) elementTypes -> Just ty
      Just ty | uniform && ty /= TypeValue -> Just ty
      _ -> Nothing

-- Record labels determine translation order. Bind callback parameters from the
-- field annotation, then translate and coerce that field before the next one:
-- coercion may register Rebox helpers in the shared state.
record :: TranslateExpr -> ExprContext -> Int -> ExprType -> Array (Prop TcoExpr) -> ExprResult
record translateExpr context@{ metadata, codegenStateRef, modNameStr, bound, mbExpectedExprType, mbExpectedGoType } nextId baseType props =
  let
    child = childContext context Nothing
    toGoType = goTypeOf metadata modNameStr
    sourceInfo = RecordExprs.prepareLiteral metadata modNameStr baseType mbExpectedExprType
    recordType = case mbExpectedGoType of
      Just TypeValue -> TypeValue
      Just target@(TypeRecord targetFields)
        | Array.sort (map fst targetFields) == Array.sort (map (\(Prop key _) -> key) props) -> target
      _ -> sourceInfo.recordType
    sortedProps = Array.sortBy (comparing \(Prop key _) -> key) props
    inferNativeFromFields =
      recordType == TypeValue
        && mbExpectedGoType == Nothing
        && not (Set.member "*" metadata.sharedRecords)
        && not (Array.null sortedProps)
        && hasUniqueLabels sortedProps
        && isErasedRecordHint baseType mbExpectedExprType
  in
    if inferNativeFromFields then
      let
        translated = Array.foldl
          (\acc (Prop key value) ->
            let
              valueResult = translateExpr (child { bound = bound, mbExpectedGoType = Nothing }) acc.nextId value
            in
              { stmts: acc.stmts <> valueResult.stmts
              , entries: Array.snoc acc.entries { key, expr: valueResult.expr, exprType: valueResult.exprType }
              , nextId: valueResult.nextId
              })
          { stmts: StmtEmpty, entries: [], nextId }
          sortedProps
        inferredFields = map (\e -> Tuple e.key (normalizeInferredRecordField e.exprType)) translated.entries
        hasConcreteField = Array.any (\(Tuple _ ft) -> ft /= TypeValue) inferredFields
        finalRecordType = if hasConcreteField then TypeRecord inferredFields else TypeValue
        coercedFields = map (\e -> RecordExprs.coerceLiteralField codegenStateRef modNameStr e.key finalRecordType { expr: e.expr, exprType: e.exprType }) translated.entries
        result = RecordExprs.literal finalRecordType coercedFields
      in
        { stmts: translated.stmts, expr: result.expr, exprType: result.exprType, nextId: translated.nextId }
    else
      let
        info = sourceInfo { recordType = recordType }
        expectedField key = case recordType of
          TypeRecord fieldTypes -> fromMaybe TypeValue (Map.lookup key (Map.fromFoldable fieldTypes))
          _ -> TypeValue
        fields = Array.foldl
          (\acc (Prop key value) ->
            let
              expected = fromMaybe Any (Map.lookup key info.fields)
              fieldBound = bindFieldFunctionParameters toGoType bound expected value
              valueResult = translateExpr (child { bound = fieldBound, mbExpectedGoType = Just (expectedField key) }) acc.nextId value
              field = RecordExprs.coerceLiteralField codegenStateRef modNameStr key info.recordType
                { expr: valueResult.expr, exprType: valueResult.exprType }
            in
              { stmts: acc.stmts <> valueResult.stmts, exprs: Array.snoc acc.exprs field, nextId: valueResult.nextId })
          { stmts: StmtEmpty, exprs: [], nextId }
          sortedProps
        result = RecordExprs.literal info.recordType fields.exprs
      in
        { stmts: fields.stmts, expr: result.expr, exprType: result.exprType, nextId: fields.nextId }

hasUniqueLabels :: Array (Prop TcoExpr) -> Boolean
hasUniqueLabels props = Array.length (Array.nub (map (\(Prop k _) -> k) props)) == Array.length props

-- Only infer a native struct when the record literal had no closed-row TAST
-- annotation (e.g. a record materialized by PBO from polymorphic Record.Builder).
-- Closed records deliberately kept boxed by `sharedRecords` remain boxed.
isErasedRecordHint :: ExprType -> Maybe ExprType -> Boolean
isErasedRecordHint baseType mbExpected =
  let
    effective = case baseType of
      Record _ -> baseType
      _ -> fromMaybe baseType mbExpected
  in
    case effective of
      Record row -> case closedRowFields row of
        Just _ -> false
        Nothing -> true
      Any -> true
      TypeVar _ -> true
      TypeApp _ _ -> true
      ForAll _ _ -> true
      ConstrainedType _ _ -> true
      _ -> false

normalizeInferredRecordField :: GoType -> GoType
normalizeInferredRecordField ty = case ty of
  TypeInt64 -> TypeInt64
  TypeFloat64 -> TypeFloat64
  TypeFloat32 -> TypeFloat32
  TypeBool -> TypeBool
  TypeString -> TypeString
  TypeUint32 -> TypeUint32
  TypeBytes -> TypeBytes
  TypeRecord _ -> ty
  TypeChurchSum _ _ -> ty
  TypeNativeArray _ -> ty
  TypeStructValue "Data.Maybe.Maybe" [ slot, TypeBool ] ->
    if isSmallInlineMaybe slot then ty else TypeValue
  TypeStructValue "Data.Either.Either" [ l, r, TypeBool ] ->
    if l /= TypeValue || r /= TypeValue then ty else TypeValue
  TypeStructValue _ slots | isFlatSumSlots slots -> ty
  _ -> TypeValue
  where
  isSmallInlineMaybe = case _ of
    TypeInt64 -> true
    TypeFloat64 -> true
    TypeFloat32 -> true
    TypeBool -> true
    TypeString -> true
    TypeUint32 -> true
    TypeBytes -> true
    TypeStructValue _ slots -> isFlatSumSlots slots
    _ -> false

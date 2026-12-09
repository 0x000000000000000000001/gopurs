module Gopurs.Codegen.RecordExprs
  ( RecordExpr
  , prepareLiteral
  , coerceLiteralField
  , literal
  , getProp
  , update
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..), fst)
import Effect.Ref (Ref)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo, recordFieldName, structPointer)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr, unboxGoExpr)
import Gopurs.Ast.GoTypes (closedRowFields, exprTypeToGoType, flattenRow, instantiateGenericGoType, structFieldGoType, visibleRecordFields)
import Gopurs.Opt.Records.RecordShapeGuard as RecordShapeGuard
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))

type RecordExpr =
  { expr :: GoExpr
  , exprType :: GoType
  }

prepareLiteral :: CodegenMetadata -> String -> ExprType -> Maybe ExprType -> { recordType :: GoType, fields :: Map String ExprType }
prepareLiteral metadata modNameStr baseExprType mbExpectedExprType =
  let
    exprType = case baseExprType of
      Record _ -> baseExprType
      _ -> fromMaybe baseExprType mbExpectedExprType
    mbRecordType = case exprType of
      Record row -> Just (flattenRow row).fields
      _ -> Nothing
    recordType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr exprType
    recordFields = case mbRecordType of
      Just fields -> Map.fromFoldable (visibleRecordFields fields)
      Nothing -> Map.empty
  in
    { recordType, fields: recordFields }

-- LiteralExprs calls this immediately after translating each field. Delaying these
-- conversions until all fields are translated would change reboxing state.
coerceLiteralField :: Ref CodegenState -> String -> String -> GoType -> RecordExpr -> Tuple String GoExpr
coerceLiteralField codegenStateRef modNameStr key recordType value =
  let
    expectedGoType = case recordType of
      TypeRecord fields -> fromMaybe TypeValue (Map.lookup key (Map.fromFoldable fields))
      _ -> TypeValue
    coercedVal = coerceGoExpr codegenStateRef modNameStr value.expr value.exprType expectedGoType
  in
    Tuple key coercedVal

literal :: GoType -> Array (Tuple String GoExpr) -> RecordExpr
literal recordType fields = { expr: GoRecordDict recordType fields, exprType: recordType }

getProp :: CodegenMetadata -> Ref CodegenState -> String -> String -> ExprType -> RecordExpr -> RecordExpr
getProp metadata codegenStateRef modNameStr prop sourceExprType obj = case obj.exprType of
  TypeRecord fields ->
    let
      fieldGoType = fromMaybe TypeValue (Map.lookup prop (Map.fromFoldable fields))
    in
      { expr: GoRecordFieldAccess obj.expr prop, exprType: fieldGoType }
  TypeStructPointer { fullName, typeArgs } ->
    case Map.lookup fullName metadata.classDeclsFields of
      Just info ->
        case Array.find (\(Tuple _ field) -> field.name == prop) (Array.mapWithIndex Tuple info.fields) of
          Just (Tuple idx field) ->
            let
              typeEnv = Map.fromFoldable (Array.zip info.vars typeArgs)
              genericFieldType = structFieldGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors info.vars modNameStr field."type"
              fieldGoType = instantiateGenericGoType typeEnv genericFieldType
              unboxedObj = unboxGoExpr codegenStateRef modNameStr obj.expr obj.exprType obj.exprType
              fieldExpr = GoStructAccess unboxedObj ("V" <> show idx)
              boxedFieldExpr = boxGoExpr codegenStateRef modNameStr fieldExpr fieldGoType
            in
              { expr: boxedFieldExpr, exprType: TypeValue }
          Nothing -> genericGetProp codegenStateRef modNameStr prop obj
      Nothing -> genericGetProp codegenStateRef modNameStr prop obj
  TypeValue ->
    case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr (peelClassType sourceExprType) of
      TypeStructPointer pointer ->
        case Map.lookup pointer.fullName metadata.classDeclsFields of
          Just info
            | Array.all
                (\field -> structFieldGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors info.vars modNameStr field."type" == TypeValue)
                info.fields ->
                case Array.find (\(Tuple _ field) -> field.name == prop) (Array.mapWithIndex Tuple info.fields) of
                  Just (Tuple idx _) ->
                    let
                      valPointer = structPointer pointer (Array.replicate (Array.length info.vars) TypeValue)
                      unboxedObj = unboxGoExpr codegenStateRef modNameStr obj.expr TypeValue valPointer
                    in
                      { expr: GoStructAccess unboxedObj ("V" <> show idx), exprType: TypeValue }
                  Nothing -> genericGetProp codegenStateRef modNameStr prop obj
          _ -> genericGetProp codegenStateRef modNameStr prop obj
      _ -> closedRecordGetProp codegenStateRef modNameStr prop (peelClassType sourceExprType) obj
  _ -> genericGetProp codegenStateRef modNameStr prop obj
  where
  peelClassType = case _ of
    ForAll _ inner -> peelClassType inner
    ConstrainedType _ inner -> peelClassType inner
    ty -> ty

closedRecordGetProp :: Ref CodegenState -> String -> String -> ExprType -> RecordExpr -> RecordExpr
closedRecordGetProp codegenStateRef modNameStr prop sourceExprType obj = case sourceExprType of
  Record row ->
    case closedRowFields row of
      Just rawFields ->
        let
          unique = visibleRecordFields rawFields
          sorted = Array.sortBy (comparing fst) unique
          size = Array.length sorted
          isBareVarInt = case obj.expr of
            GoVar _ -> Array.all (\(Tuple _ ty) -> ty == Int) sorted
            _ -> false
        in
          if size >= 1 && size <= 5 && Array.length unique == Array.length rawFields && not isBareVarInt then
            case Array.findIndex (\(Tuple k _) -> k == prop) sorted of
              Just idx ->
                let
                  keys = map fst sorted
                  keysExpr = RecordShapeGuard.internKeysExpr codegenStateRef modNameStr keys
                  count = show size
                  fastStmts =
                    if size == 2 then
                      [ GoIfElse
                          (rawGo "(_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil")
                          [ rawGo (if idx == 0 then "_k, _v, _ := gopurs_runtime.RecordFields2(_rec)" else "_k, _, _v := gopurs_runtime.RecordFields2(_rec)")
                          , GoIfElse (GoBinOp "==" (GoVar "_k") keysExpr)
                              [ GoReturn (GoVar "_v") ]
                              []
                          ]
                          []
                      , GoReturn (GoRecordAccess (GoVar "_rec") prop)
                      ]
                    else
                      [ GoIfElse
                          (rawGo ("_rec.Type == gopurs_runtime.TypeRecord" <> count <> " && _rec.UnsafePtr != nil"))
                          [ rawGo ("_d := (*gopurs_runtime.RecordData" <> count <> ")(_rec.UnsafePtr)")
                          , GoIfElse (GoBinOp "==" (GoSelector (GoVar "_d") ("RecordKeys" <> count)) keysExpr)
                              [ GoReturn (GoSelector (GoVar "_d") ("V" <> show idx)) ]
                              []
                          ]
                          []
                      , GoReturn (GoRecordAccess (GoVar "_rec") prop)
                      ]
                in
                  { expr: GoCall (GoFuncBlock [ Tuple "_rec" TypeValue ] fastStmts TypeValue) [ obj.expr ], exprType: TypeValue }
              Nothing -> genericGetProp codegenStateRef modNameStr prop obj
          else if size > 5 && Array.length unique == Array.length rawFields && not isBareVarInt then
            case Array.findIndex (\(Tuple k _) -> k == prop) sorted of
              Just idx ->
                let
                  keys = map fst sorted
                  shapeExpr = RecordShapeGuard.internShapeExpr codegenStateRef modNameStr keys
                  fastStmts =
                    [ GoIfElse
                        (rawGo "_rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil")
                        [ rawGo "_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)"
                        , GoIfElse (GoBinOp "&&" (GoBinOp "==" (GoSelector (GoVar "_d") "Shape") shapeExpr) (rawGo (show idx <> " < len(_d.Vals)")))
                            [ GoReturn (GoIndex (GoSelector (GoVar "_d") "Vals") (GoInt idx)) ]
                            []
                        ]
                        []
                    , GoReturn (GoRecordAccess (GoVar "_rec") prop)
                    ]
                in
                  { expr: GoCall (GoFuncBlock [ Tuple "_rec" TypeValue ] fastStmts TypeValue) [ obj.expr ], exprType: TypeValue }
              Nothing -> genericGetProp codegenStateRef modNameStr prop obj
          else genericGetProp codegenStateRef modNameStr prop obj
      Nothing -> genericGetProp codegenStateRef modNameStr prop obj
  _ -> genericGetProp codegenStateRef modNameStr prop obj

genericGetProp :: Ref CodegenState -> String -> String -> RecordExpr -> RecordExpr
genericGetProp codegenStateRef modNameStr prop obj =
  { expr: GoRecordAccess (boxGoExpr codegenStateRef modNameStr obj.expr obj.exprType) prop, exprType: TypeValue }

-- Updates reach this emitter only after CodeGen translates the object and every
-- new value. Keep the supplied order, including duplicate labels.
update :: Ref CodegenState -> String -> ExprType -> Maybe GoType -> RecordExpr -> Array { key :: String, expr :: GoExpr, goType :: GoType } -> RecordExpr
update codegenStateRef modNameStr sourceExprType expectedType obj props = case obj.exprType of
  TypeRecord fields ->
    let
      resultFields = case expectedType of
        Just (TypeRecord targetFields) -> targetFields
        _ -> map (\(Tuple key ty) -> Tuple key
          (fromMaybe ty (map _.goType (Array.last (Array.filter (\p -> p.key == key) props))))) fields
      allPropsPresent = Array.all (\p -> Array.any (\(Tuple k _) -> k == p.key) resultFields) props
    in
      if not allPropsPresent then
        let
          boxedExprs = map (\p -> Tuple p.key (boxGoExpr codegenStateRef modNameStr p.expr p.goType)) props
        in
          { expr: GoRecordUpdateDict (boxGoExpr codegenStateRef modNameStr obj.expr obj.exprType) boxedExprs, exprType: TypeValue }
      else
        let
          resultType = TypeRecord resultFields
          coercedUpdates = map
            ( \p ->
                let
                  expectedGoType = fromMaybe TypeValue (Map.lookup p.key (Map.fromFoldable resultFields))
                  coercedVal = coerceGoExpr codegenStateRef modNameStr p.expr p.goType expectedGoType
                in
                  Tuple p.key coercedVal
            )
            props
          unchangedFields = Array.filter (\(Tuple key _) -> not (Array.any (\p -> p.key == key) props)) resultFields
          copyField (Tuple key targetType) =
            let sourceType = fromMaybe TypeValue (Map.lookup key (Map.fromFoldable fields))
            in GoMutate ("clone." <> recordFieldName key)
              (coerceGoExpr codegenStateRef modNameStr (GoRecordFieldAccess (GoVar "originalRecord") key) sourceType targetType)
          -- A type-changing update needs a new native layout. Do not convert the
          -- overwritten fields through their old types while copying the record.
          changedLayout = GoCall (GoFuncLit []
            ([ GoAssign "originalRecord" obj.expr
             , rawGo "_ = originalRecord"
             , rawGo ("var clone " <> goTypeToStr resultType)
             ] <> map copyField unchangedFields
               <> map (\(Tuple key value) -> GoMutate ("clone." <> recordFieldName key) value) coercedUpdates)
            (GoVar "clone") resultType) []
        in
          { expr: if resultType == obj.exprType then GoRecordUpdateNative resultType obj.expr coercedUpdates else changedLayout
          , exprType: resultType
          }
  _ ->
    let
      boxedExprs = map (\p -> Tuple p.key (boxGoExpr codegenStateRef modNameStr p.expr p.goType)) props
      boxedObj = boxGoExpr codegenStateRef modNameStr obj.expr obj.exprType
      peelType = case _ of
        ForAll _ inner -> peelType inner
        ConstrainedType _ inner -> peelType inner
        ty -> ty
      mbShapeUpdate = case obj.exprType, peelType sourceExprType of
        TypeValue, Record row ->
          case closedRowFields row of
            Just rawFields ->
              let
                unique = visibleRecordFields rawFields
                sorted = Array.sortBy (comparing fst) unique
                size = Array.length sorted
              in
                if size > 5 && Array.length unique == Array.length rawFields then
                  case boxedExprs of
                    [ Tuple k1 v1 ] ->
                      case Array.findIndex (\(Tuple k _) -> k == k1) sorted of
                        Just idx1 ->
                          let shapeExpr = RecordShapeGuard.internShapeExpr codegenStateRef modNameStr (map fst sorted)
                          in Just (GoCall (GoSelector (GoVar "gopurs_runtime") "RecordUpdateShape1")
                              [ boxedObj, shapeExpr, GoInt idx1, GoString k1, v1 ])
                        Nothing -> Nothing
                    [ Tuple k1 v1, Tuple k2 v2 ] | k1 /= k2 ->
                      case Array.findIndex (\(Tuple k _) -> k == k1) sorted, Array.findIndex (\(Tuple k _) -> k == k2) sorted of
                        Just idx1, Just idx2 ->
                          let shapeExpr = RecordShapeGuard.internShapeExpr codegenStateRef modNameStr (map fst sorted)
                          in Just (GoCall (GoSelector (GoVar "gopurs_runtime") "RecordUpdateShape2")
                              [ boxedObj, shapeExpr, GoInt idx1, GoString k1, v1, GoInt idx2, GoString k2, v2 ])
                        _, _ -> Nothing
                    _ -> Nothing
                else Nothing
            Nothing -> Nothing
        _, _ -> Nothing
    in case mbShapeUpdate of
      Just fastUpdate -> { expr: fastUpdate, exprType: TypeValue }
      Nothing -> { expr: GoRecordUpdateDict boxedObj boxedExprs, exprType: TypeValue }

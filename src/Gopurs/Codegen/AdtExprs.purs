module Gopurs.Codegen.AdtExprs
  ( AdtExpr
  , definition
  , SaturatedConstructor
  , prepareSaturated
  , prepareSaturatedAs
  , saturatedFieldType
  , isRefinableUnboxedField
  , refineSaturatedField
  , saturated
  , getField
  , isTag
  , constructorReuse
  ) where

import Prelude

import Control.Alternative (guard)

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect.Ref (Ref)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState)
import Gopurs.Codegen.ExprContext (ExprResult, LocalEnv, StmtTree(..))
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr, sanitizeName, getStructName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr, unboxGoExpr)
import Gopurs.Ast.GoConversions.NativeAdts (adtPayloadTypes, flatSumToUnboxedAdt, lookupUnboxedAdt, nativeSlot)
import Gopurs.Ast.GoTypes (goTypeOf, instantiateGenericGoType, structFieldGoTypeOf)
import Gopurs.Metadata.ConstructorLayout (PreparedConstructor)
import Gopurs.Metadata.ConstructorLayout as ConstructorLayout
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), ModuleName(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)

type AdtExpr =
  { expr :: GoExpr
  , exprType :: GoType
  }

-- The caller supplies the constructor's result type after resolving annotations
-- and function wrappers; metadata determines its native representation.
definition :: CodegenMetadata -> Ref CodegenState -> String -> String -> Array String -> ExprType -> AdtExpr
definition metadata codegenStateRef modNameStr name fields ctorType =
  let
    prepared = ConstructorLayout.prepare ConstructorLayout.Definition metadata modNameStr modNameStr name ctorType
    { identity, fields: fieldInfo } = prepared.layout
    { structName, baseStructName } = identity
    typeArgs = prepared.typeArgs
    coercedFields = Array.mapWithIndex
      (\i f -> coerceGoExpr codegenStateRef modNameStr (GoVar (sanitizeName f)) TypeValue
        (ConstructorLayout.fieldType metadata modNameStr fieldInfo prepared.fieldTypeArgs i))
      fields
    isElided = Set.member structName metadata.elidedCtors
    isEnum = Set.member baseStructName metadata.enumCtors
    mbFlatSumNullary =
      if Array.null fields then
        prepared.adtFullName >>= flip Map.lookup metadata.flatSumAdts
      else Nothing
    boxedCtor = boxGoExpr codegenStateRef modNameStr
      (GoConstructor (hashString baseStructName) identity.symbol typeArgs coercedFields) prepared.pointerType
    finalExprType = case mbFlatSumNullary of
      Just flatSum -> TypeStructValue flatSum.adtPath flatSum.slots
      Nothing ->
        if isEnum then TypeUint32
        else case prepared.leafPointerType of
          Just pointer -> pointer
          Nothing -> if Array.null fields then prepared.pointerType else TypeValue

    funcExpr = case mbFlatSumNullary of
      Just flatSum ->
        let adt = flatSumToUnboxedAdt flatSum
        in GoStructValue flatSum.adtPath flatSum.slots (adt.mapConstructor flatSum.slots name [])
      Nothing ->
        if isElided then
          case Array.head fields of
            Just f -> GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncLit [ Tuple (sanitizeName f) TypeValue ] [] (coerceGoExpr codegenStateRef modNameStr (GoVar (sanitizeName f)) TypeValue TypeValue) TypeValue ]
            Nothing -> Array.foldr (\f inner -> GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncLit [ Tuple (sanitizeName f) TypeValue ] [] inner TypeValue ]) boxedCtor fields
        else case prepared.leafPointerType of
          Just pointer -> rawGo ("(" <> goTypeToStr pointer <> ")(nil)")
          Nothing ->
            if isEnum then rawGo (hashString baseStructName)
            else if Array.null fields then GoConstructor (hashString baseStructName) identity.symbol typeArgs coercedFields
            else Array.foldr (\f inner -> GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncLit [ Tuple (sanitizeName f) TypeValue ] [] inner TypeValue ]) boxedCtor fields

  in
    { expr: funcExpr, exprType: finalExprType }

-- Opaque preparation shared by field typing and final construction. The
-- immutable metadata is shared while child expressions register conversions.
newtype SaturatedConstructor = SaturatedConstructor
  { metadata :: CodegenMetadata
  , modNameStr :: String
  , name :: String
  , prepared :: PreparedConstructor
  , nativeTuplePointer :: Boolean
  , nativeArrayMaybePointer :: Boolean
  , unboxedSignature :: Maybe (Array GoType)
  }

prepareSaturated :: CodegenMetadata -> String -> Maybe ModuleName -> String -> ExprType -> SaturatedConstructor
prepareSaturated metadata modNameStr mbMod name ctorType =
  prepareSaturatedAs metadata modNameStr mbMod name ctorType Nothing

prepareSaturatedAs :: CodegenMetadata -> String -> Maybe ModuleName -> String -> ExprType -> Maybe GoType -> SaturatedConstructor
prepareSaturatedAs metadata modNameStr mbMod name ctorType expected =
  let
    fallbackModule = case mbMod of
      Just (ModuleName mn) -> mn
      Nothing -> modNameStr
    prepared = ConstructorLayout.withExpectedRepresentation expected
      (ConstructorLayout.prepare ConstructorLayout.Saturated metadata modNameStr fallbackModule name ctorType)
    -- A Tuple consumer can require a typed pointer rather than the ordinary
    -- struct-value ABI. Preserve that choice through field translation and
    -- construction, so composite fields are not boxed and traversed again.
    nativeTuplePointer = case expected, prepared.pointerType of
      Just (TypeStructPointer target), TypeStructPointer source ->
        prepared.adtFullName == Just "Data.Tuple.Tuple" && name == "Tuple"
          && Array.length source.typeArgs == 2
          && source.baseStructName == target.baseStructName
          && source.fullPath == target.fullPath
          && source.symbol == target.symbol
          && source.typeArgs == target.typeArgs
      _, _ -> false
    -- An explicitly requested typed Maybe pointer keeps composite payloads
    -- native (e.g. Maybe (Array Int) or Maybe (Tuple a b)) without boxing and
    -- reboxing nested lists/tuples across the Value boundary.
    nativeArrayMaybePointer = case expected, fromMaybe prepared.pointerType prepared.leafPointerType of
      Just (TypeStructPointer target), TypeStructPointer source ->
        prepared.adtFullName == Just "Data.Maybe.Maybe"
          && (name == "Just" || name == "Nothing")
          && Array.length source.typeArgs == 1
          && source.baseStructName == target.baseStructName
          && source.fullPath == target.fullPath
          && source.symbol == target.symbol
          && source.fullName == target.fullName
          && source.typeArgs == target.typeArgs
      _, _ -> false
    toGoType = goTypeOf metadata modNameStr
    unboxedSignature = case prepared.adtFullName >>= \fn -> lookupUnboxedAdt metadata.flatSumAdts fn >>= \adt -> Just (Tuple fn adt) of
      Just (Tuple fn adt) -> Just case expected of
        Just (TypeStructValue targetAdt targetSig) | targetAdt == fn -> targetSig
        Nothing ->
          let
            payloadTypes = adtPayloadTypes toGoType ctorType
            slotInputs = if Array.length payloadTypes >= Array.length prepared.typeArgs && not (Array.null payloadTypes)
              then payloadTypes
              else prepared.typeArgs
          in adt.signature slotInputs
        _ -> adt.signature prepared.typeArgs
      Nothing -> Nothing
  in
    SaturatedConstructor { metadata, modNameStr, name, prepared, nativeTuplePointer, nativeArrayMaybePointer, unboxedSignature }

saturatedFieldType :: SaturatedConstructor -> Int -> { exprType :: ExprType, goType :: GoType }
saturatedFieldType (SaturatedConstructor { metadata, modNameStr, prepared, nativeTuplePointer, nativeArrayMaybePointer, unboxedSignature }) fieldIdx =
  let
    expectedExprType = fromMaybe Any (Array.index prepared.layout.fields.fields fieldIdx)
    fallbackType = ConstructorLayout.fieldType metadata modNameStr prepared.layout.fields prepared.fieldTypeArgs fieldIdx
    expectedType = if nativeTuplePointer || nativeArrayMaybePointer then fallbackType else case prepared.adtFullName >>= lookupUnboxedAdt metadata.flatSumAdts of
      Just adt ->
        let
          signature = fromMaybe (adt.signature prepared.typeArgs) unboxedSignature
        in
          case adt.fieldIndex prepared.layout.identity.baseStructName fieldIdx >>= \slot -> Array.index signature slot of
            Just slotType -> slotType
            Nothing -> fallbackType
      Nothing -> fallbackType
  in
    { exprType: expectedExprType, goType: expectedType }

isRefinableUnboxedField :: SaturatedConstructor -> Int -> Boolean
isRefinableUnboxedField (SaturatedConstructor r) fieldIdx =
  not r.nativeTuplePointer
    && not r.nativeArrayMaybePointer
    && not (Set.member r.prepared.layout.identity.structName r.metadata.elidedCtors)
    && case r.unboxedSignature, r.prepared.adtFullName >>= lookupUnboxedAdt r.metadata.flatSumAdts of
      Just sig, Just adt -> case adt.fieldIndex r.prepared.layout.identity.baseStructName fieldIdx >>= Array.index sig of
        Just TypeValue -> true
        _ -> false
      _, _ -> false

refineSaturatedField :: SaturatedConstructor -> Int -> GoType -> Maybe { prepared :: SaturatedConstructor, goType :: GoType }
refineSaturatedField (SaturatedConstructor r) fieldIdx actualGoType = do
  guard (not r.nativeTuplePointer && not r.nativeArrayMaybePointer)
  guard (not (Set.member r.prepared.layout.identity.structName r.metadata.elidedCtors))
  sig <- r.unboxedSignature
  adtName <- r.prepared.adtFullName
  adt <- lookupUnboxedAdt r.metadata.flatSumAdts adtName
  slotIdx <- adt.fieldIndex r.prepared.layout.identity.baseStructName fieldIdx
  guard (Array.index sig slotIdx == Just TypeValue)
  let slot = nativeSlot actualGoType
  guard (slot /= TypeValue && not (hasGenericParam slot))
  updatedSig <- Array.updateAt slotIdx slot sig
  pure { prepared: SaturatedConstructor (r { unboxedSignature = Just updatedSig }), goType: slot }
  where
  hasGenericParam = case _ of
    TypeGenericParam _ -> true
    TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
    TypeRecord fields -> Array.any (\(Tuple _ t) -> hasGenericParam t) fields
    TypePointer inner -> hasGenericParam inner
    TypeNativeArray inner -> hasGenericParam inner
    TypeFunc args ret -> Array.any hasGenericParam args || hasGenericParam ret
    TypeResults types -> Array.any hasGenericParam types
    TypeStructValue _ fields -> Array.any hasGenericParam fields
    _ -> false

-- Fields arrive in source order, already translated and immediately coerced.
-- ConstructorExprs owns reuse and statement assembly after field translation.
saturated :: Ref CodegenState -> SaturatedConstructor -> { exprs :: Array GoExpr, exprTypes :: Array GoType } -> AdtExpr
saturated codegenStateRef (SaturatedConstructor { metadata, modNameStr, name, prepared, nativeTuplePointer, nativeArrayMaybePointer, unboxedSignature }) accProps =
  let
    { structName, baseStructName } = prepared.layout.identity
    native =
      { expr: GoConstructor (hashString baseStructName) prepared.layout.identity.symbol prepared.typeArgs accProps.exprs
      , exprType: prepared.pointerType
      }
  in
    if Set.member structName metadata.elidedCtors then
      case Array.head accProps.exprs of
        -- Fields have already been coerced to their instantiated representation.
        Just expr -> { expr: boxGoExpr codegenStateRef modNameStr expr (fromMaybe TypeValue (Array.head accProps.exprTypes)), exprType: TypeValue }
        Nothing -> native
    else if nativeTuplePointer then native
    else if nativeArrayMaybePointer then case prepared.leafPointerType of
      Just pointer -> { expr: rawGo ("(" <> goTypeToStr pointer <> ")(nil)"), exprType: pointer }
      Nothing -> native
    else case prepared.adtFullName >>= \fn -> lookupUnboxedAdt metadata.flatSumAdts fn >>= \adt -> Just (Tuple fn adt) of
      Just (Tuple fn adt) ->
        let
          signature = fromMaybe (adt.signature prepared.typeArgs) unboxedSignature
        in
          { expr: GoStructValue fn signature (adt.mapConstructor signature name accProps.exprs)
          , exprType: TypeStructValue fn signature
          }
      Nothing -> case prepared.leafPointerType of
        Just pointer -> { expr: rawGo ("(" <> goTypeToStr pointer <> ")(nil)"), exprType: pointer }
        Nothing ->
          if Set.member baseStructName metadata.enumCtors then { expr: rawGo ("uint32(" <> hashString baseStructName <> ")"), exprType: TypeUint32 }
          else native

-- The object's statements and identifiers remain with the caller.
getField
  :: CodegenMetadata
  -> Ref CodegenState
  -> String
  -> { moduleName :: Maybe ModuleName, ctorName :: String, index :: Int }
  -> { expr :: GoExpr, exprType :: GoType, sourceType :: ExprType }
  -> AdtExpr
getField metadata codegenStateRef modNameStr { moduleName: mbMod, ctorName, index: idx } object =
  let
    nativeField = case object.exprType of
      TypeStructValue adtName signature -> do
        adt <- lookupUnboxedAdt metadata.flatSumAdts adtName
        slot <- adt.fieldIndex (getStructName modNameStr mbMod ctorName) idx
        fieldType <- Array.index signature slot
        pure { expr: GoSelector object.expr ("V" <> show slot), exprType: fieldType }
      _ -> Nothing
  in
    case nativeField of
      Just result -> result
      Nothing -> getBoxedField
  where
  getBoxedField =
    let
      defMod = case mbMod of
        Just (ModuleName mod) -> mod
        Nothing -> modNameStr
      ctorLayout = ConstructorLayout.layout metadata defMod ctorName Nothing
      { structName } = ctorLayout.identity
    in if Set.member structName metadata.elidedCtors then
      { expr: coerceGoExpr codegenStateRef modNameStr object.expr object.exprType TypeValue, exprType: TypeValue }
    else
      let
        fields = fromMaybe [] (map _.fields ctorLayout.constructorFields)
        monoStructName = ctorLayout.identity.symbol

        expectedType = case Array.index fields idx of
          Just ty -> goTypeOf metadata modNameStr ty
          Nothing -> TypeValue

        isNative = case object.exprType of
          TypeStructPointer { baseStructName } -> baseStructName == ctorLayout.identity.baseStructName
          _ -> false

        -- Boxed `gopurs_runtime.Value` payloads always carry erased `Value`
        -- type arguments (enforced by `boxGoExpr` and `NativeAdts.boxExpr`).
        -- Only a matching native constructor pointer uses specialized typeArgs.
        typeArgs = case object.exprType of
          TypeStructPointer { baseStructName, typeArgs: tArgs }
            | baseStructName == ctorLayout.identity.baseStructName -> tArgs
          _ -> map (const TypeValue) (fromMaybe [] (map _.vars ctorLayout.constructorFields))

        actualFieldType = case ctorLayout.constructorFields of
          Just ctorInfo ->
            let
              env = Map.fromFoldable (Array.zip ctorInfo.vars typeArgs)
              genericTy = structFieldGoTypeOf metadata ctorInfo.vars modNameStr (fromMaybe (TypeVar "") (Array.index fields idx))
            in
              instantiateGenericGoType env genericTy
          Nothing -> expectedType

        exprAccess =
          if isNative then
            GoConstructorAccess object.expr monoStructName typeArgs idx true
          else
            GoConstructorAccess (boxGoExpr codegenStateRef modNameStr object.expr object.exprType) monoStructName typeArgs idx false
      in
        { expr: exprAccess, exprType: actualFieldType }

-- Reuse an unchanged constructor without mutating it. Restrict this to direct
-- projections of one typed local, with exactly one constant field replaced.
-- Comparing Number fields would be unsound for observable signed zero.
constructorReuse :: LocalEnv -> GoType -> Array Boolean -> GoExpr -> Maybe { source :: GoExpr, condition :: GoExpr }
constructorReuse bound resultType constants constructor = case resultType, constructor of
  TypeStructPointer _, GoConstructor _ ctor typeArgs fields ->
    case Array.catMaybes (Array.mapWithIndex (\index constant -> if constant then Just index else Nothing) constants) of
      [ changedIndex ] -> do
        guard (Array.length constants == Array.length fields)
        sourceName <- Array.head
          ( Array.mapMaybe
              ( \(Tuple index field) -> case field of
                  GoConstructorAccess (GoVar name) sourceCtor sourceTypeArgs sourceIndex true
                    | index /= changedIndex && sourceCtor == ctor
                        && sourceTypeArgs == typeArgs
                        && sourceIndex == index -> Just name
                  _ -> Nothing
              )
              (Array.mapWithIndex Tuple fields)
          )
        sourceBinding <- Array.find (\binding -> binding.name == sourceName)
          (Array.fromFoldable (Map.values bound))
        guard (sourceBinding.goType == resultType)
        let
          source = GoVar sourceName
          projection index = GoConstructorAccess source ctor typeArgs index true
        guard
          ( Array.all identity
              ( Array.mapWithIndex
                  (\index field -> index == changedIndex || field == projection index)
                  fields
              )
          )
        replacement <- Array.index fields changedIndex
        pure
          { source
          , condition: GoBinOp "&&" (GoBinOp "!=" source (rawGo "nil"))
              (GoBinOp "==" (projection changedIndex) replacement)
          }
      _ -> Nothing
  _, _ -> Nothing

-- The operand has already been translated. A temporary keeps non-variable
-- operands evaluated exactly once, including constant native tag tests.
isTag :: CodegenMetadata -> Ref CodegenState -> String -> Maybe ModuleName -> String -> ExprResult -> ExprResult
isTag metadata codegenStateRef modNameStr mbMod tag resE =
  let
    baseStructName = getStructName modNameStr mbMod tag
    hashStr = hashString baseStructName
    nativeTagTest = case resE.exprType of
      TypeStructValue adtName _ -> map (\adt -> adt.isConstructor baseStructName) (lookupUnboxedAdt metadata.flatSumAdts adtName)
      _ -> Nothing

    isNativePointer = case resE.exprType of
      TypeStructPointer { baseStructName: typedBaseStructName } ->
        typedBaseStructName == baseStructName ||
          ( case Map.lookup baseStructName metadata.pointerAdtLeaves of
              Just nodeInfo -> typedBaseStructName == nodeInfo.nodeBaseStruct
              Nothing -> false
          )
      _ -> false
    isPureTagPath = case _ of
      GoVar _ -> true
      GoRecordFieldAccess inner _ -> isPureTagPath inner
      GoSelector inner _ -> isPureTagPath inner
      _ -> false
  in
    case nativeTagTest of
      Just test | isPureTagPath resE.expr ->
        { stmts: resE.stmts, expr: test resE.expr, exprType: TypeBool, nextId: resE.nextId }
      _ | isNativePointer && isPureTagPath resE.expr ->
        let
          exprStr = case Map.lookup baseStructName metadata.pointerAdtLeaves of
            Just _ -> "(" <> printGoExpr resE.expr <> " == nil)"
            Nothing -> "(" <> printGoExpr resE.expr <> " != nil)"
        in
          { stmts: resE.stmts, expr: rawGo exprStr, exprType: TypeBool, nextId: resE.nextId }
      _ -> case resE.expr of
        GoVar _ ->
          let
            exprStr = case Map.lookup baseStructName metadata.pointerAdtLeaves of
              Just nodeInfo -> "(" <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".Type == 9 && " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".IntVal == " <> hashString nodeInfo.nodeBaseStruct <> " && " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".UnsafePtr == nil)"
              Nothing ->
                if Set.member baseStructName metadata.pointerAdtNodes then
                  "(" <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".Type == 9 && " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".IntVal == " <> hashStr <> " && " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".UnsafePtr != nil)"
                else if Set.member baseStructName metadata.enumCtors then
                  "(" <> printGoExpr (unboxGoExpr codegenStateRef modNameStr resE.expr resE.exprType TypeUint32) <> " == " <> hashStr <> ")"
                else
                  "(" <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".Type == 9 && " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType) <> ".IntVal == " <> hashStr <> ")"
          in
            { stmts: resE.stmts, expr: rawGo exprStr, exprType: TypeBool, nextId: resE.nextId }
        _ ->
          let
            tmpVar = "__t_tag_" <> show resE.nextId
            declTmp =
              if isNativePointer || resE.exprType /= TypeValue then
                StmtLeaf (rawGo ("var " <> tmpVar <> " " <> goTypeToStr resE.exprType <> " = " <> printGoExpr resE.expr))
              else
                StmtLeaf (rawGo ("var " <> tmpVar <> " gopurs_runtime.Value = " <> printGoExpr (boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType)))

            exprStr = case nativeTagTest of
              Just test -> printGoExpr (test (GoVar tmpVar))
              Nothing ->
                if isNativePointer then
                  case Map.lookup baseStructName metadata.pointerAdtLeaves of
                    Just _ -> "(" <> tmpVar <> " == nil)"
                    Nothing -> "(" <> tmpVar <> " != nil)"
                else if resE.exprType /= TypeValue then
                  "(uint32(" <> tmpVar <> ") == " <> hashStr <> ")"
                else case Map.lookup baseStructName metadata.pointerAdtLeaves of
                  Just nodeInfo -> "(" <> tmpVar <> ".Type == 9 && " <> tmpVar <> ".IntVal == " <> hashString nodeInfo.nodeBaseStruct <> " && " <> tmpVar <> ".UnsafePtr == nil)"
                  Nothing ->
                    if Set.member baseStructName metadata.pointerAdtNodes then
                      "(" <> tmpVar <> ".Type == 9 && " <> tmpVar <> ".IntVal == " <> hashStr <> " && " <> tmpVar <> ".UnsafePtr != nil)"
                    else if Set.member baseStructName metadata.enumCtors then
                      "(" <> printGoExpr (unboxGoExpr codegenStateRef modNameStr (GoVar tmpVar) TypeValue TypeUint32) <> " == " <> hashStr <> ")"
                    else
                      "(" <> tmpVar <> ".Type == 9 && " <> tmpVar <> ".IntVal == " <> hashStr <> ")"
          in
            -- A single-constructor native value has a constant test,
            -- but its operand must still be evaluated exactly once.
            { stmts: resE.stmts <> declTmp <> StmtLeaf (rawGo ("_ = " <> tmpVar)), expr: rawGo exprStr, exprType: TypeBool, nextId: resE.nextId + 1 }

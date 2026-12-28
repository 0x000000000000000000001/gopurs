module Gopurs.Ast.GoConversions
  ( module NativeAdts
  , coerceGoExpr
  , boxGoExpr
  , unboxGoExpr
  , canBoxTypedRecord
  , registerRecordBoxer
  , registerRecordUnboxer
  , generateReboxFunctions
  ) where

import Prelude

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.CodeUnits as CodeUnits
import Data.String.Pattern (Pattern(..))
import Data.Traversable (sequence)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState)
import Gopurs.Ast.ChurchSum as ChurchSum
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoDecl(..), GoType(..), StructPointer, goTypeIdentity, goTypeToStr, structPointer, recordFieldName)
import Gopurs.Ast.GoConversions.NativeAdts (UnboxedADT, unboxableADTs, lookupUnboxedAdt, getUnboxedADT, getUnboxedADTWith, adtPayloadTypes, workerResultType) as NativeAdts
import Gopurs.Ast.GoConversions.NativeAdts (isFlatSumSlots, slotType, zeroGoExpr)
import Gopurs.Ast.GoConversions.Rebox as Rebox
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.GoSymbol as Symbol
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Records.RecordShapeGuard as RecordShapeGuard
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- Select a conversion before crossing Value. Record projection, native ADT
-- slots and same-constructor pointers have their own representation contracts.
coerceGoExpr :: Ref CodegenState -> String -> GoExpr -> GoType -> GoType -> GoExpr
coerceGoExpr _ _ expr from to | from == to = expr
coerceGoExpr stateRef moduleName expr (TypeRecord sourceFields) (TypeRecord targetFields)
  | canProjectRecord sourceFields targetFields =
      projectRecord (coerceGoExpr stateRef moduleName) expr sourceFields targetFields
coerceGoExpr stateRef moduleName expr (TypeNativeArray sourceElem) (TypeNativeArray targetElem)
  | sourceElem /= targetElem
  , not (containsGenericParam sourceElem)
  , not (containsGenericParam targetElem) =
      let
        elemConv = coerceGoExpr stateRef moduleName (GoVar "_ca_v") sourceElem targetElem
        dstSliceTy = TypeNativeArray targetElem
        srcSliceTy = TypeNativeArray sourceElem
      in
        GoCall (GoFuncBlock [ Tuple "_ca_src" srcSliceTy ]
          [ GoAssign "_ca_out" (GoCall (GoVar "make") [ rawGo (goTypeToStr dstSliceTy), GoCall (GoVar "len") [ GoVar "_ca_src" ] ])
          , GoForRange "_ca_i, _ca_v := range _ca_src"
              [ GoMutate "_ca_out[_ca_i]" elemConv ]
          , GoReturn (GoVar "_ca_out")
          ] dstSliceTy) [ expr ]
coerceGoExpr stateRef moduleName expr source target@(TypeStructValue adtName fields) = case expr, source of
  GoConstructor _ structName typeArgs args, TypeStructPointer pointer | pointer.fullName == adtName ->
    let
      parts = String.split (Pattern "_") structName.name
      ctorName = fromMaybe "" (Array.last parts)
    in
      case lookupStateUnboxedAdt stateRef adtName of
        Just adt ->
          let
            -- fieldIndex uses the canonical constructor identity; the short
            -- name belongs to mapConstructor, which also preserves sum tags.
            converted = sequence (Array.mapWithIndex (\i arg -> do
              slot <- adt.fieldIndex pointer.baseStructName i
              pure (coerceGoExpr stateRef moduleName arg (slotType typeArgs slot) (slotType fields slot))) args)
          in
            case converted of
              Just constructorFields -> GoStructValue adtName fields (adt.mapConstructor fields ctorName constructorFields)
              Nothing -> fallback unit
        Nothing -> fallback unit
  _, TypeStructValue srcAdt srcFields | srcAdt == adtName && Array.length srcFields == Array.length fields ->
    case adtName, srcFields, fields of
      "Data.Either.Either", [ s0, s1, TypeBool ], [ t0, t1, TypeBool ] ->
        case expr of
          GoStructValue "Data.Either.Either" _ [ e0, _, GoRaw { text: "false" } ] ->
            GoStructValue adtName fields [ coerceGoExpr stateRef moduleName e0 s0 t0, zeroGoExpr t1, rawGo "false" ]
          GoStructValue "Data.Either.Either" _ [ _, e1, GoRaw { text: "true" } ] ->
            GoStructValue adtName fields [ zeroGoExpr t0, coerceGoExpr stateRef moduleName e1 s1 t1, rawGo "true" ]
          _ ->
            GoCall (GoFuncBlock []
              [ GoAssign "_sv" expr
              , GoIfElse (GoSelector (GoVar "_sv") "V2")
                  [ GoReturn (GoStructValue adtName fields [ zeroGoExpr t0, coerceGoExpr stateRef moduleName (GoSelector (GoVar "_sv") "V1") s1 t1, rawGo "true" ]) ]
                  []
              , GoReturn (GoStructValue adtName fields [ coerceGoExpr stateRef moduleName (GoSelector (GoVar "_sv") "V0") s0 t0, zeroGoExpr t1, rawGo "false" ])
              ] target) []
      "Data.Maybe.Maybe", [ s0, TypeBool ], [ t0, TypeBool ] ->
        case expr of
          GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ] ->
            GoStructValue adtName fields [ zeroGoExpr t0, rawGo "false" ]
          GoStructValue "Data.Maybe.Maybe" _ [ e0, GoRaw { text: "true" } ] ->
            GoStructValue adtName fields [ coerceGoExpr stateRef moduleName e0 s0 t0, rawGo "true" ]
          _ ->
            GoCall (GoFuncBlock []
              [ GoAssign "_sv" expr
              , GoIfElse (GoSelector (GoVar "_sv") "V1")
                  [ GoReturn (GoStructValue adtName fields [ coerceGoExpr stateRef moduleName (GoSelector (GoVar "_sv") "V0") s0 t0, rawGo "true" ]) ]
                  []
              , GoReturn (GoStructValue adtName fields [ zeroGoExpr t0, rawGo "false" ])
              ] target) []
      "Data.Tuple.Tuple", [ s0, s1 ], [ t0, t1 ] ->
        GoCall (GoFuncLit []
          [ GoAssign "_sv" expr ]
          (GoStructValue adtName fields
            [ coerceGoExpr stateRef moduleName (GoSelector (GoVar "_sv") "V0") s0 t0
            , coerceGoExpr stateRef moduleName (GoSelector (GoVar "_sv") "V1") s1 t1
            ])
          target) []
      _, _, _ -> fallback unit
  _, TypeStructPointer { fullName: "Data.Maybe.Maybe", baseStructName: "Data_Data_Maybe_Just", typeArgs: [ s0 ] } | adtName == "Data.Maybe.Maybe" ->
    case fields of
      [ t0, TypeBool ] ->
        GoCall (GoFuncBlock []
          [ GoAssign "_mp" expr
          , GoIfElse (GoBinOp "==" (GoVar "_mp") (rawGo "nil"))
              [ GoReturn (zeroGoExpr target) ]
              []
          , GoReturn (GoStructValue adtName fields
              [ coerceGoExpr stateRef moduleName (GoSelector (GoVar "_mp") "V0") s0 t0
              , rawGo "true"
              ])
          ] target) []
      _ -> fallback unit
  _, TypeStructPointer { fullName: "Data.Tuple.Tuple", typeArgs: [ s0, s1 ] } | adtName == "Data.Tuple.Tuple" ->
    case fields of
      [ t0, t1 ] ->
        GoCall (GoFuncBlock []
          [ GoAssign "_tp" expr
          , GoIfElse (GoBinOp "==" (GoVar "_tp") (rawGo "nil"))
              [ GoReturn (zeroGoExpr target) ]
              []
          , GoReturn (GoStructValue adtName fields
              [ coerceGoExpr stateRef moduleName (GoSelector (GoVar "_tp") "V0") s0 t0
              , coerceGoExpr stateRef moduleName (GoSelector (GoVar "_tp") "V1") s1 t1
              ])
          ] target) []
      _ -> fallback unit
  _, _ -> fallback unit
  where
  fallback _ = unboxGoExpr stateRef moduleName (boxGoExpr stateRef moduleName expr source) TypeValue target
-- Pointer identity ignores the PureScript fullName when the instantiated Go
-- layout and runtime tag are already identical.
coerceGoExpr _ _ expr (TypeStructPointer source) (TypeStructPointer target)
  | source.baseStructName == target.baseStructName && source.fullPath == target.fullPath && source.typeArgs == target.typeArgs = expr
coerceGoExpr stateRef moduleName expr (TypeStructPointer source) (TypeStructPointer target)
  | source.baseStructName == target.baseStructName =
      case expr of
        GoCall (GoRef (SymbolReference sym)) [ inner ]
          | sym == Symbol.generated moduleName (Rebox.functionName moduleName target source) -> inner
        GoConstructor tag sym _ args
          | Just convertedArgs <- directCoerceCtorArgs stateRef moduleName source target args ->
              GoConstructor tag sym target.typeArgs convertedArgs
        _ -> Rebox.request stateRef moduleName expr source target
coerceGoExpr stateRef moduleName expr source@(TypeStructPointer _) target@(TypeStructPointer _) =
  unboxGoExpr stateRef moduleName (boxGoExpr stateRef moduleName expr source) TypeValue target

-- Boxed generic pointers carry Value payloads. Rebox fields before boxing, or
-- read that erased layout first and Rebox afterwards when recovering a pointer.
coerceGoExpr stateRef moduleName expr source@(TypeStructPointer pointer) TypeValue | hasTypedArguments pointer =
  let target = boxedPointerType pointer
  in boxGoExpr stateRef moduleName (coerceGoExpr stateRef moduleName expr source target) target
coerceGoExpr stateRef moduleName expr TypeValue target@(TypeStructPointer pointer) | hasTypedArguments pointer =
  let source = boxedPointerType pointer
  in coerceGoExpr stateRef moduleName (unboxGoExpr stateRef moduleName expr TypeValue source) source target
coerceGoExpr stateRef moduleName expr (TypeStructValue "Data.Maybe.Maybe" sourceFields) (TypeStructPointer { fullName: "Data.Maybe.Maybe", baseStructName: "Data_Data_Maybe_Just", fullPath, typeArgs }) =
  let
    sourceSlot = slotType sourceFields 0
    targetArg = slotType typeArgs 0
  in
    case expr of
      GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ] ->
        rawGo ("(*" <> fullPath <> ")(nil)")
      GoStructValue "Data.Maybe.Maybe" _ [ inner, GoRaw { text: "true" } ] ->
        let converted = coerceGoExpr stateRef moduleName inner sourceSlot targetArg
        in rawGo ("(&" <> fullPath <> "{Rc: 1, V0: " <> printGoExpr converted <> "})")
      _ ->
        let converted = coerceGoExpr stateRef moduleName (GoSelector (GoVar "_v") "V0") sourceSlot targetArg
        in rawGo ("func() *" <> fullPath <> " {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.V1 {\n\t\t\t\t\treturn &" <> fullPath <> "{Rc: 1, V0: " <> printGoExpr converted <> "}\n\t\t\t\t}\n\t\t\t\treturn nil\n\t\t\t}()")
coerceGoExpr stateRef moduleName expr (TypeStructValue "Data.Tuple.Tuple" [ s0, s1 ]) (TypeStructPointer { fullName: "Data.Tuple.Tuple", fullPath, typeArgs: [ t0, t1 ] }) =
  case expr of
    GoStructValue "Data.Tuple.Tuple" _ [ e0, e1 ] ->
      let
        c0 = coerceGoExpr stateRef moduleName e0 s0 t0
        c1 = coerceGoExpr stateRef moduleName e1 s1 t1
      in
        rawGo ("(&" <> fullPath <> "{Rc: 1, V0: " <> printGoExpr c0 <> ", V1: " <> printGoExpr c1 <> "})")
    _ ->
      let
        c0 = coerceGoExpr stateRef moduleName (GoSelector (GoVar "_v") "V0") s0 t0
        c1 = coerceGoExpr stateRef moduleName (GoSelector (GoVar "_v") "V1") s1 t1
      in
        rawGo ("func() *" <> fullPath <> " {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\treturn &" <> fullPath <> "{Rc: 1, V0: " <> printGoExpr c0 <> ", V1: " <> printGoExpr c1 <> "}\n\t\t\t}()")
coerceGoExpr stateRef moduleName expr source@(TypeStructValue sourceAdt _) target@(TypeStructPointer { fullName: targetAdt }) | sourceAdt == targetAdt =
  -- Native sums also box to Value payloads. Use the coercion above, rather
  -- than interpreting those fields directly as the target's typed arguments.
  coerceGoExpr stateRef moduleName (boxGoExpr stateRef moduleName expr source) TypeValue target
coerceGoExpr stateRef moduleName expr from TypeValue = boxGoExpr stateRef moduleName expr from
coerceGoExpr stateRef moduleName expr TypeValue to = unboxGoExpr stateRef moduleName expr TypeValue to
coerceGoExpr stateRef moduleName expr from to =
  unboxGoExpr stateRef moduleName (boxGoExpr stateRef moduleName expr from) TypeValue to

-- Retarget a freshly constructed generic pointer ADT directly to the target
-- type arguments so nested Rebox(tail) cancels in O(1) instead of copying.
directCoerceCtorArgs :: Ref CodegenState -> String -> StructPointer -> StructPointer -> Array GoExpr -> Maybe (Array GoExpr)
directCoerceCtorArgs stateRef moduleName source target args = case source.fullName, source.typeArgs, target.typeArgs, args of
  "Data.List.Types.List", [ s0 ], [ t0 ], [ e0, e1 ] | source.baseStructName == "Data_Data_List_Types_Cons" ->
    Just
      [ coerceGoExpr stateRef moduleName e0 s0 t0
      , coerceGoExpr stateRef moduleName e1 (TypeStructPointer source) (TypeStructPointer target)
      ]
  "Data.Tuple.Tuple", [ s0, s1 ], [ t0, t1 ], [ e0, e1 ] ->
    Just
      [ coerceGoExpr stateRef moduleName e0 s0 t0
      , coerceGoExpr stateRef moduleName e1 s1 t1
      ]
  "Data.Maybe.Maybe", [ s0 ], [ t0 ], [ e0 ] | source.baseStructName == "Data_Data_Maybe_Just" ->
    Just [ coerceGoExpr stateRef moduleName e0 s0 t0 ]
  "Data.Either.Either", [ s0, _ ], [ t0, _ ], [ e0 ] | source.baseStructName == "Data_Data_Either_Left" ->
    Just [ coerceGoExpr stateRef moduleName e0 s0 t0 ]
  "Data.Either.Either", [ _, s1 ], [ _, t1 ], [ e0 ] | source.baseStructName == "Data_Data_Either_Right" ->
    Just [ coerceGoExpr stateRef moduleName e0 s1 t1 ]
  _, _, _, _ -> Nothing

hasTypedArguments :: StructPointer -> Boolean
hasTypedArguments pointer = Array.any (_ /= TypeValue) pointer.typeArgs

boxedPointerType :: StructPointer -> GoType
boxedPointerType pointer = structPointer pointer (map (const TypeValue) pointer.typeArgs)

canProjectRecord :: Array (Tuple String GoType) -> Array (Tuple String GoType) -> Boolean
canProjectRecord sourceFields targetFields =
  let sourceTypes = Map.fromFoldable sourceFields
  in Array.all (\(Tuple key _) -> Map.member key sourceTypes) targetFields

-- Evaluate the whole source once, including extra fields the worker drops.
projectRecord :: (GoExpr -> GoType -> GoType -> GoExpr) -> GoExpr -> Array (Tuple String GoType) -> Array (Tuple String GoType) -> GoExpr
projectRecord coerceField expr sourceFields targetFields =
  let
    sourceTypes = Map.fromFoldable sourceFields
    target = TypeRecord targetFields
    fields = map
      (\(Tuple key targetType) -> Tuple key
        (coerceField (GoRecordFieldAccess (GoVar "record") key)
          (fromMaybe TypeValue (Map.lookup key sourceTypes)) targetType))
      targetFields
  in
    GoCall (GoFuncLit [ Tuple "record" (TypeRecord sourceFields) ] [] (GoRecordDict target fields) target) [ expr ]

-- Normalize generic pointer payloads before emitting the box itself. Keeping
-- this step outside boxNativeExpr prevents repeated Rebox requests.
-- When boxing a freshly constructed generic Tuple/Maybe/Either literal directly
-- into Value, construct the erased Value-instantiated struct once instead of
-- allocating a typed struct and immediately copying it via Rebox.
boxGoExpr :: Ref CodegenState -> String -> GoExpr -> GoType -> GoExpr
boxGoExpr stateRef moduleName (GoConstructor tag sym _ args) (TypeStructPointer pointer)
  | hasTypedArguments pointer
  , Just boxedArgs <- directBoxCtorArgs stateRef moduleName pointer args =
      GoBoxStructPointer (hashString pointer.baseStructName)
        (GoConstructor tag sym (map (const TypeValue) pointer.typeArgs) boxedArgs)
boxGoExpr stateRef moduleName expr source@(TypeStructPointer pointer) | hasTypedArguments pointer =
  coerceGoExpr stateRef moduleName expr source TypeValue
boxGoExpr stateRef moduleName expr source = boxNativeExpr stateRef moduleName expr source

directBoxCtorArgs :: Ref CodegenState -> String -> StructPointer -> Array GoExpr -> Maybe (Array GoExpr)
directBoxCtorArgs stateRef moduleName pointer args = case pointer.fullName, pointer.typeArgs, args of
  "Data.List.Types.List", [ t0 ], [ e0, e1 ] | pointer.baseStructName == "Data_Data_List_Types_Cons" ->
    let
      listFrom = structPointer pointer [ t0 ]
      listTo = structPointer pointer [ TypeValue ]
    in
      Just [ boxGoExpr stateRef moduleName e0 t0, coerceGoExpr stateRef moduleName e1 listFrom listTo ]
  "Data.Tuple.Tuple", [ t0, t1 ], [ e0, e1 ] ->
    Just [ boxGoExpr stateRef moduleName e0 t0, boxGoExpr stateRef moduleName e1 t1 ]
  "Data.Maybe.Maybe", [ t0 ], [ e0 ] ->
    Just [ boxGoExpr stateRef moduleName e0 t0 ]
  "Data.Either.Either", [ t0, _ ], [ e0 ] | pointer.baseStructName == "Data_Data_Either_Left" ->
    Just [ boxGoExpr stateRef moduleName e0 t0 ]
  "Data.Either.Either", [ _, t1 ], [ e0 ] | pointer.baseStructName == "Data_Data_Either_Right" ->
    Just [ boxGoExpr stateRef moduleName e0 t1 ]
  _, _, _ -> Nothing

boxNativeExpr :: Ref CodegenState -> String -> GoExpr -> GoType -> GoExpr
boxNativeExpr _ _ expr TypeValue = expr
boxNativeExpr _ _ expr TypeInt64 = GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ expr ]
boxNativeExpr _ _ expr TypeFloat64 = GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ expr ]
boxNativeExpr _ _ expr TypeFloat32 = GoCall (GoSelector (GoVar "gopurs_runtime") "Box") [ expr ]
boxNativeExpr _ _ expr TypeString = boxStringExpr expr
boxNativeExpr _ _ expr TypeBool = GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ expr ]
boxNativeExpr _ _ expr TypeBytes = GoCall (GoSelector (GoVar "gopurs_runtime") "Bytes") [ expr ]
boxNativeExpr _ _ expr (TypeStructPointer { baseStructName }) = GoBoxStructPointer (hashString baseStructName) expr
boxNativeExpr stateRef moduleName expr (TypeRecord fields) = boxRecord stateRef moduleName (boxGoExpr stateRef moduleName) expr fields
boxNativeExpr _ _ expr (TypeInterface _) = expr
boxNativeExpr _ _ expr (TypeNamed _) = GoCall (GoSelector (GoVar "gopurs_runtime") "Box") [ expr ]
boxNativeExpr _ _ expr (TypePointer _) = GoCall (GoSelector (GoVar "gopurs_runtime") "Box") [ expr ]
boxNativeExpr _ _ expr (TypeNativeArray TypeValue) = boxValueArray expr
boxNativeExpr _ _ expr (TypeNativeArray TypeInt64) = boxIntArray expr
boxNativeExpr _ _ expr (TypeNativeArray TypeString) = GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ expr ]
boxNativeExpr _ _ expr (TypeNativeArray TypeFloat64) = GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ expr ]
boxNativeExpr stateRef moduleName expr (TypeNativeArray inner) = boxArray stateRef moduleName (boxGoExpr stateRef moduleName) expr inner
boxNativeExpr _ _ expr TypeUint32 = rawGo ("gopurs_runtime.Value{Type: 9, IntVal: int64(" <> printGoExpr expr <> "), UnsafePtr: nil}")
boxNativeExpr _ _ expr (TypeGenericParam _) = expr
boxNativeExpr stateRef moduleName expr fnTy@(TypeFunc argTypes retType) | Array.length argTypes >= 1 && Array.length argTypes <= 5 =
  let
    boxParams = Array.mapWithIndex (\i _ -> Tuple ("boxFnArg" <> show i) TypeValue) argTypes
    unboxedArgs = Array.mapWithIndex (\i t -> coerceGoExpr stateRef moduleName (GoVar ("boxFnArg" <> show i)) TypeValue t) argTypes
    called = GoCall (GoVar "nativeFn") unboxedArgs
    boxedRet = coerceGoExpr stateRef moduleName called retType TypeValue
    funcName = case Array.length argTypes of
      1 -> "Func"
      n -> "Func" <> show n
    boxedClosure = GoCall (GoSelector (GoVar "gopurs_runtime") funcName) [ GoFuncLit boxParams [] boxedRet TypeValue ]
  in
    GoCall (GoFuncLit [ Tuple "nativeFn" fnTy ] []
      (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedClosure, GoVar "nativeFn" ])
      TypeValue) [ expr ]
boxNativeExpr _ _ expr (TypeFunc _ _) = expr
-- Multiple results describe declarations, never a boxed PureScript value.
boxNativeExpr _ _ _ (TypeResults _) = rawGo "func() gopurs_runtime.Value { panic(\"cannot box multiple Go results\") }()"
boxNativeExpr stateRef moduleName expr (TypeStructValue adtName fields) =
  case lookupStateUnboxedAdt stateRef adtName of
    Just adt -> adt.boxExpr (boxGoExpr stateRef moduleName) fields expr
    Nothing -> rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t_ = " <> printGoExpr expr <> "\n\t\t\t\tpanic(\"boxTypeStructValue not implemented yet for " <> adtName <> "\")\n\t\t\t}()")
boxNativeExpr stateRef moduleName expr (TypeChurchSum variants slots) =
  GoCall (registerChurchBoxer stateRef moduleName variants slots) [ expr ]

-- These identity conversions retain optional immutable string metadata. A
-- genuinely native string still uses the ordinary constant-time Str box.
boxStringExpr :: GoExpr -> GoExpr
boxStringExpr expr = case expr of
  GoCall (GoSelector source "StrVal") [] ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "NormalizeStringValue") [ source ]
  GoString literal ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ expr, GoInt (CodeUnits.length literal) ]
  _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ expr ]

-- Normalize the source to Value once. The destination reader below never sees
-- a native source; typed pointer payload adaptation belongs to coerceGoExpr.
unboxGoExpr :: Ref CodegenState -> String -> GoExpr -> GoType -> GoType -> GoExpr
unboxGoExpr stateRef moduleName expr currentType desiredType
  | currentType == desiredType = expr
  | currentType /= TypeValue =
      unboxValue stateRef moduleName (boxGoExpr stateRef moduleName expr currentType) desiredType
  | otherwise = unboxValue stateRef moduleName expr desiredType

unboxValue :: Ref CodegenState -> String -> GoExpr -> GoType -> GoExpr
unboxValue stateRef moduleName expr desiredType = case desiredType of
  TypeValue -> expr
  TypeRecord fields -> unboxRecord stateRef moduleName (coerceGoExpr stateRef moduleName) expr fields
  TypeInt64 -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> inner
    _ -> GoSelector expr "IntVal"
  TypeFloat64 -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ inner ] -> inner
    _ -> GoCall (GoSelector expr "FloatVal") []
  TypeFloat32 -> GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Unbox") [ TypeFloat32 ]) [ expr ]
  TypeString -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ inner ] -> inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ inner, _ ] -> inner
    _ -> GoCall (GoSelector expr "StrVal") []
  TypeBool -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ inner ] -> inner
    _ -> GoBinOp "!=" (GoSelector expr "IntVal") (GoInt 0)
  TypeUint32 -> rawGo ("uint32(" <> printGoExpr (GoSelector expr "IntVal") <> ")")
  TypeBytes -> GoCall (GoSelector (GoVar "gopurs_runtime") "BytesValue") [ expr ]
  TypeStructPointer { fullPath } -> GoCall (rawGo ("gopurs_runtime.CoerceToStruct[" <> fullPath <> "]")) [ expr ]
  TypeInterface _ -> expr
  TypeNamed _ -> GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Unbox") [ desiredType ]) [ expr ]
  TypePointer _ -> GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Unbox") [ desiredType ]) [ expr ]
  -- Value arrays borrow their immutable slice; IntArray materializes on demand.
  TypeNativeArray TypeValue -> unboxValueArray expr
  TypeNativeArray TypeInt64 -> case expr of
    GoBoxIntArray source -> GoCall copyIntArray [ source ]
    _ -> GoUnboxIntArray expr
  TypeNativeArray TypeFloat64 -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ inner ] -> inner
    _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ expr ]
  TypeNativeArray TypeString -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ inner ] -> inner
    _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ expr ]
  TypeNativeArray inner -> unboxArray stateRef moduleName (coerceGoExpr stateRef moduleName) expr inner
  TypeGenericParam _ -> expr
  TypeFunc argTypes retType | Array.length argTypes >= 1 && Array.length argTypes <= 3 ->
    let
      params = Array.mapWithIndex (\i t -> Tuple ("fnArg" <> show i) t) argTypes
      boxedArgs = Array.mapWithIndex (\i t -> coerceGoExpr stateRef moduleName (GoVar ("fnArg" <> show i)) t TypeValue) argTypes
      applyName = case Array.length argTypes of
        1 -> "Apply"
        n -> "Apply" <> show n
      applied = GoCall (GoSelector (GoVar "gopurs_runtime") applyName) (Array.cons (GoVar "boxedFn") boxedArgs)
      unboxedRet = coerceGoExpr stateRef moduleName applied TypeValue retType
      typeStr = goTypeToStr desiredType
    in
      GoCall (GoFuncBlock [ Tuple "boxedFn" TypeValue ]
        [ rawGo ("if _native, _ok := gopurs_runtime.FunctionData[" <> typeStr <> "](boxedFn); _ok { return _native }")
        , GoReturn (GoFuncLit params [] unboxedRet retType)
        ] desiredType) [ expr ]
  TypeFunc _ _ -> expr
  TypeResults _ -> rawGo ("func() " <> goTypeToStr desiredType <> " { panic(\"cannot unbox multiple Go results\") }()")
  TypeStructValue adtName fields ->
    case lookupStateUnboxedAdt stateRef adtName of
      Just adt -> adt.unboxExpr (\value fieldType -> unboxGoExpr stateRef moduleName value TypeValue fieldType) fields expr
      Nothing -> rawGo ("func() " <> goTypeToStr desiredType <> " {\n\t\t\t\t_ = " <> printGoExpr expr <> "\n\t\t\t\tpanic(\"unboxTypeStructValue not implemented yet for " <> adtName <> "\")\n\t\t\t}()")
  TypeChurchSum variants slots ->
    GoCall (registerChurchUnboxer stateRef moduleName variants slots) [ expr ]

lookupStateUnboxedAdt :: Ref CodegenState -> String -> Maybe NativeAdts.UnboxedADT
lookupStateUnboxedAdt stateRef adtName =
  case Map.lookup adtName NativeAdts.unboxableADTs of
    Just adt -> Just adt
    Nothing -> unsafePerformEffect do
      state <- Ref.read stateRef
      pure (NativeAdts.lookupUnboxedAdt state.flatSumAdts adtName)

-- Array/extract only changes the slice header when its operand is already a
-- proven runtime Array. Unknown Values retain the original tag normalization.
boxValueArray :: GoExpr -> GoExpr
boxValueArray expression = case expression of
  GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ source ]
    | constructedArray source -> source
  _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ expression ]
  where
  constructedArray (GoBoxIntArray _) = true
  constructedArray (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ _ ]) = true
  constructedArray (GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ _ ]) = true
  constructedArray (GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ _ ]) = true
  constructedArray (GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ _, _ ]) = true
  constructedArray (GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocTyped") [ _, _, _ ]) = true
  constructedArray _ = false

-- Cancel direct ArrayValues(Array(slice)) round-trips (including empty Array(nil)).
unboxValueArray :: GoExpr -> GoExpr
unboxValueArray = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoRaw { text: "nil" } ] ->
    rawGo "([]gopurs_runtime.Value)(nil)"
  GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ source ] ->
    source
  other ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ other ]

-- Int(v).IntVal is exactly v, including values outside Int32. The roundtrip
-- still returns fresh storage: a native copy replaces the two element buffers.
-- Use make/copy instead of slices.Clone so nil inputs still yield nonnil [].
copyIntArray :: GoExpr
copyIntArray = GoFuncLit [ Tuple "arrayCopy_input" (TypeNativeArray TypeInt64) ]
  [ GoAssign "arrayCopy_output" (GoCall (GoVar "make")
      [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arrayCopy_input" ] ])
  , GoCall (GoVar "copy") [ GoVar "arrayCopy_output", GoVar "arrayCopy_input" ]
  ] (GoVar "arrayCopy_output") (TypeNativeArray TypeInt64)

boxIntArray :: GoExpr -> GoExpr
boxIntArray expression = case expression of
  -- The final box itself copies every scalar into a fresh Value buffer; an
  -- immediately preceding private copy cannot be observed. No variables,
  -- stored values or arbitrary calls are searched through for this identity.
  GoCall copier [ source ] | copier == copyIntArray -> GoBoxIntArray source
  _ -> GoBoxIntArray expression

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

-- Records and arrays capture their operand once, then adapt fields/elements in
-- source order. Concrete records (>= 2 fields) hoist into deduplicated module
-- helpers so Go compiles each shape once instead of duplicating giant IIFEs.
boxRecordBody :: (GoExpr -> GoType -> GoExpr) -> Array (Tuple String GoType) -> String
boxRecordBody boxField fields =
  let
    keys = map (\(Tuple key _) -> key) fields
    keysStr = String.joinWith ", " (map (printGoExpr <<< GoString) keys)
    valsStr = String.joinWith ", " (map (\(Tuple key fieldType) -> printGoExpr (boxField (GoStructAccess (GoVar "orig") (recordFieldName key)) fieldType)) fields)
    boxedRecord = case Array.length fields of
      0 -> "gopurs_runtime.RecordDict0()"
      size | size <= 5 -> "gopurs_runtime.RecordDict" <> show size <> "(" <> keysStr <> ", " <> valsStr <> ")"
      _ -> "gopurs_runtime.RecordDictInterned([]string{" <> keysStr <> "}, []gopurs_runtime.Value{" <> valsStr <> "})"
  in
    "\t_ = orig\n\treturn " <> boxedRecord

registerRecordBoxer :: Ref CodegenState -> String -> Array (Tuple String GoType) -> GoExpr
registerRecordBoxer stateRef moduleName fields =
  let
    name = "BoxRec_" <> moduleName <> "_" <> hashString (goTypeToStr (TypeRecord fields))
  in
    unsafePerformEffect do
      state <- Ref.read stateRef
      unless (Map.member name state.recordBoxers) $
        Ref.modify_ (\s -> s { recordBoxers = Map.insert name fields s.recordBoxers }) stateRef
      pure (GoRef (SymbolReference (Symbol.generated moduleName name)))

registerChurchBoxer :: Ref CodegenState -> String -> Array (Tuple String GoType) -> Array GoType -> GoExpr
registerChurchBoxer stateRef moduleName variants slots =
  let
    csType = TypeChurchSum variants slots
    name = "BoxChurch_" <> moduleName <> "_" <> hashString (goTypeIdentity csType)
    sym = Symbol.generated moduleName name
  in
    unsafePerformEffect do
      state <- Ref.read stateRef
      let exists = Array.any (\d -> case d of
            GoFunctionDecl f -> f.name.name == name
            _ -> false) state.declarations
      unless exists do
        let
          bodyExpr = case ChurchSum.boxChurchExpr (boxGoExpr stateRef moduleName) variants slots (GoVar "_cs") of
            GoCall (GoFuncBlock _ stmts _) _ -> GoBlock stmts
            other -> GoReturn other
          decl = GoFunctionDecl
            { name: sym
            , params: [ Tuple "_cs" csType ]
            , result: TypeValue
            , body: bodyExpr
            }
        Ref.modify_ (\s -> s { declarations = Array.snoc s.declarations decl }) stateRef
      pure (GoRef (SymbolReference sym))

registerChurchUnboxer :: Ref CodegenState -> String -> Array (Tuple String GoType) -> Array GoType -> GoExpr
registerChurchUnboxer stateRef moduleName variants slots =
  let
    csType = TypeChurchSum variants slots
    name = "UnboxChurch_" <> moduleName <> "_" <> hashString (goTypeIdentity csType)
    sym = Symbol.generated moduleName name
  in
    unsafePerformEffect do
      state <- Ref.read stateRef
      let exists = Array.any (\d -> case d of
            GoFunctionDecl f -> f.name.name == name
            _ -> false) state.declarations
      unless exists do
        let
          bodyExpr = case ChurchSum.unboxChurchExpr variants slots (GoVar "_v") of
            GoCall (GoFuncBlock _ stmts _) _ -> GoBlock stmts
            other -> GoReturn other
          decl = GoFunctionDecl
            { name: sym
            , params: [ Tuple "_v" TypeValue ]
            , result: csType
            , body: bodyExpr
            }
        Ref.modify_ (\s -> s { declarations = Array.snoc s.declarations decl }) stateRef
      pure (GoRef (SymbolReference sym))

boxRecord :: Ref CodegenState -> String -> (GoExpr -> GoType -> GoExpr) -> GoExpr -> Array (Tuple String GoType) -> GoExpr
boxRecord stateRef moduleName boxField expr fields
  | Array.length fields >= 2 && not (Array.any (\(Tuple _ t) -> containsGenericParam t) fields) =
      GoCall (registerRecordBoxer stateRef moduleName fields) [ expr ]
  | otherwise =
      rawGo ("func() gopurs_runtime.Value {\n\t\t\t\torig := " <> printGoExpr expr <> "\n" <> boxRecordBody boxField fields <> "\n\t\t\t\t}()")

isPureScalarField :: GoType -> Boolean
isPureScalarField = case _ of
  TypeInt64 -> true
  TypeUint32 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  TypeBytes -> true
  TypeValue -> true
  TypeNativeArray TypeInt64 -> true
  _ -> false

unboxRecordField :: (GoExpr -> GoType -> GoType -> GoExpr) -> GoExpr -> GoType -> GoExpr
unboxRecordField _ value (TypeNativeArray TypeInt64) =
  GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ value ]
unboxRecordField coerceField value fieldType =
  coerceField value TypeValue fieldType

unboxRecordBody :: Boolean -> Ref CodegenState -> String -> (GoExpr -> GoType -> GoType -> GoExpr) -> Array (Tuple String GoType) -> String
unboxRecordBody allowInternShape stateRef moduleName coerceField fields =
  let
    recordType = goTypeToStr (TypeRecord fields)
    assignments = String.joinWith "\n" (map (\(Tuple key fieldType) -> "\tclone." <> recordFieldName key <> " = " <> printGoExpr (unboxRecordField coerceField (GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ GoVar "orig", GoString key ]) fieldType)) fields)
    keys = map (\(Tuple key _) -> key) fields
    size = Array.length fields
    uniqueKeys = size > 0 && Array.length (Array.nub keys) == size
    mbShape =
      if allowInternShape && uniqueKeys && size >= 1 && size <= 5 then
        Just (RecordShapeGuard.internKeysExpr stateRef moduleName keys)
      else if allowInternShape && uniqueKeys && size > 5 && Array.all (\(Tuple _ fieldType) -> isPureScalarField fieldType) fields then
        Just (RecordShapeGuard.internShapeExpr stateRef moduleName keys)
      else Nothing
    -- TAST gives the target layout, not the layout of an opaque boxed value.
    -- Validate the complete runtime shape before using positions. Exact unique
    -- keys also preserve RecordGet's first-match semantics for duplicate keys.
    guardedProjection =
      if uniqueKeys && Array.all (\(Tuple _ fieldType) -> fieldType == TypeInt64) fields then
        RecordShapeGuard.integerReadsWithShape mbShape "recordProjection" "orig" keys (\values ->
          String.joinWith "\n" (Array.zipWith (\(Tuple key _) value ->
            "clone." <> recordFieldName key <> " = " <> printGoExpr value) fields values)
            <> "\nreturn clone")
      else if uniqueKeys && Array.all (\(Tuple _ fieldType) -> isPureScalarField fieldType) fields then
        RecordShapeGuard.valueReadsWithShape mbShape "recordProjection" "orig" keys (\values ->
          String.joinWith "\n" (Array.zipWith (\(Tuple key fieldType) value ->
            "clone." <> recordFieldName key <> " = " <> printGoExpr (unboxRecordField coerceField value fieldType)) fields values)
            <> "\nreturn clone")
      else ""
  in
    "\t_ = orig\n\tclone := " <> recordType <> "{}\n" <> guardedProjection <> assignments <> "\n\treturn clone"

canBoxTypedRecord :: Array (Tuple String GoType) -> Boolean
canBoxTypedRecord fields =
  Array.length fields >= 2 && not (Array.any (\(Tuple _ t) -> containsGenericParam t) fields)

registerRecordUnboxer :: Ref CodegenState -> String -> Array (Tuple String GoType) -> GoExpr
registerRecordUnboxer stateRef moduleName fields =
  let
    name = "UnboxRec_" <> moduleName <> "_" <> hashString (goTypeToStr (TypeRecord fields))
  in
    unsafePerformEffect do
      state <- Ref.read stateRef
      unless (Map.member name state.recordUnboxers) $
        Ref.modify_ (\s -> s { recordUnboxers = Map.insert name fields s.recordUnboxers }) stateRef
      pure (GoRef (SymbolReference (Symbol.generated moduleName name)))

unboxRecord :: Ref CodegenState -> String -> (GoExpr -> GoType -> GoType -> GoExpr) -> GoExpr -> Array (Tuple String GoType) -> GoExpr
unboxRecord stateRef moduleName coerceField expr fields
  | canBoxTypedRecord fields =
      let expectedBoxer = "BoxRec_" <> moduleName <> "_" <> hashString (goTypeToStr (TypeRecord fields))
      in case expr of
        GoCall (GoRef (SymbolReference sym)) [ inner ] | sym.name == expectedBoxer -> inner
        _ -> GoCall (registerRecordUnboxer stateRef moduleName fields) [ expr ]
  | otherwise =
      let recordType = goTypeToStr (TypeRecord fields)
      in rawGo ("func() " <> recordType <> " {\n\t\t\t\t\torig := " <> printGoExpr expr <> "\n" <> unboxRecordBody false stateRef moduleName coerceField fields <> "\n\t\t\t\t}()")

extractUnboxedArraySource :: GoExpr -> Maybe GoExpr
extractUnboxedArraySource = case _ of
  GoCall (GoFuncBlock [] stmts _) [] -> case Array.index stmts 0, Array.index stmts 1 of
    Just (GoAssign "_ua_src" srcVal), Just (GoAssign "_ua_arr" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_ua_src" ])) ->
      Just srcVal
    Just (GoAssign "_ua_src" srcVal), Just (GoRaw { text })
      | String.indexOf (Pattern "if _ua_typed, _ua_ok := gopurs_runtime.TryUnboxTypedSlice[") text == Just 0 ->
        Just srcVal
    _, _ -> Nothing
  GoCall (GoRaw { text }) [ srcVal ]
    | String.indexOf (Pattern "gopurs_runtime.UnboxStructPtrSlice[") text == Just 0 ->
      Just srcVal
  GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxReboxedStructPtrSlice") [ srcVal, _ ] ->
    Just srcVal
  _ -> Nothing

matchUnboxedSnoc :: GoExpr -> Maybe { srcVal :: GoExpr, elemExpr :: GoExpr }
matchUnboxedSnoc = case _ of
  GoCall (GoRef (SymbolReference sym)) [ arrArg, elemExpr ]
    | sym.name == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") sym.name == Just 0
    , Just srcVal <- extractUnboxedArraySource arrArg ->
        Just { srcVal, elemExpr }
  _ -> Nothing

boxArray :: Ref CodegenState -> String -> (GoExpr -> GoType -> GoExpr) -> GoExpr -> GoType -> GoExpr
boxArray stateRef moduleName _ expr (TypeStructPointer pointer) | not (hasTypedArguments pointer) =
  case matchUnboxedSnoc expr of
    Just { srcVal, elemExpr } ->
      GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocVal")
        [ srcVal, boxGoExpr stateRef moduleName elemExpr (TypeStructPointer pointer) ]
    Nothing ->
      GoCall (GoSelector (GoVar "gopurs_runtime") "BoxStructPtrSlice") [ expr, rawGo (hashString pointer.baseStructName) ]
boxArray stateRef moduleName _ expr (TypeStructPointer pointer)
  | hasTypedArguments pointer && not (containsGenericParam (TypeStructPointer pointer)) =
      case matchUnboxedSnoc expr of
        Just { srcVal, elemExpr } ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocVal")
            [ srcVal, boxGoExpr stateRef moduleName elemExpr (TypeStructPointer pointer) ]
        Nothing ->
          case boxedPointerType pointer of
            TypeStructPointer target ->
              let reboxFn = Rebox.requestRef stateRef moduleName pointer target
              in GoCall (GoSelector (GoVar "gopurs_runtime") "BoxReboxedStructPtrSlice") [ expr, rawGo (hashString pointer.baseStructName), reboxFn ]
            _ ->
              rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t\tarr := " <> printGoExpr expr <> "\n\t\t\t\t\tboxed := make([]gopurs_runtime.Value, len(arr))\n\t\t\t\t\tfor i, v := range arr { boxed[i] = " <> printGoExpr (boxGoExpr stateRef moduleName (GoVar "v") (TypeStructPointer pointer)) <> " }\n\t\t\t\t\treturn gopurs_runtime.Array(boxed)\n\t\t\t\t}()")
boxArray stateRef moduleName _ expr (TypeRecord fields)
  | Array.length fields >= 2 && not (Array.any (\(Tuple _ t) -> containsGenericParam t) fields) =
      case matchUnboxedSnoc expr of
        Just { srcVal, elemExpr } ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocTyped")
            [ srcVal, elemExpr, registerRecordBoxer stateRef moduleName fields ]
        Nothing ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ expr, registerRecordBoxer stateRef moduleName fields ]
boxArray _ _ boxElement expr inner@(TypeStructValue _ slots)
  | isFlatSumSlots slots && not (containsGenericParam inner) =
      let
        boxerFn = GoFuncLit [ Tuple "_v" inner ] [] (boxElement (GoVar "_v") inner) TypeValue
      in
        case matchUnboxedSnoc expr of
          Just { srcVal, elemExpr } ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocTyped") [ srcVal, elemExpr, boxerFn ]
          Nothing ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ expr, boxerFn ]
boxArray stateRef moduleName _ expr inner@(TypeChurchSum variants slots)
  | not (containsGenericParam inner) =
      let
        boxerFn = registerChurchBoxer stateRef moduleName variants slots
      in
        case matchUnboxedSnoc expr of
          Just { srcVal, elemExpr } ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySnocTyped") [ srcVal, elemExpr, boxerFn ]
          Nothing ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ expr, boxerFn ]
boxArray _ _ boxElement expr inner =
  rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t\tarr := " <> printGoExpr expr <> "\n\t\t\t\t\tboxed := make([]gopurs_runtime.Value, len(arr))\n\t\t\t\t\tfor i, v := range arr { boxed[i] = " <> printGoExpr (boxElement (GoVar "v") inner) <> " }\n\t\t\t\t\treturn gopurs_runtime.Array(boxed)\n\t\t\t\t}()")

unboxArray :: Ref CodegenState -> String -> (GoExpr -> GoType -> GoType -> GoExpr) -> GoExpr -> GoType -> GoExpr
unboxArray _ _ _ expr (TypeStructPointer pointer) | not (hasTypedArguments pointer) =
  case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "BoxStructPtrSlice") [ inner, GoRaw { text } ]
      | text == hashString pointer.baseStructName -> inner
    _ -> GoCall (rawGo ("gopurs_runtime.UnboxStructPtrSlice[" <> pointer.fullPath <> "]")) [ expr ]
unboxArray stateRef moduleName _ expr (TypeStructPointer pointer)
  | hasTypedArguments pointer && not (containsGenericParam (TypeStructPointer pointer)) =
      case boxedPointerType pointer of
        TypeStructPointer source ->
          case expr of
            GoCall (GoSelector (GoVar "gopurs_runtime") "BoxReboxedStructPtrSlice") [ inner, _, GoRef (SymbolReference sym) ]
              | sym == Symbol.generated moduleName (Rebox.functionName moduleName pointer source) -> inner
            _ ->
              let reboxFn = Rebox.requestRef stateRef moduleName source pointer
              in GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxReboxedStructPtrSlice") [ expr, reboxFn ]
        _ ->
          let arrayType = goTypeToStr (TypeNativeArray (TypeStructPointer pointer))
          in rawGo ("func() " <> arrayType <> " {\n\t\t\t\t\tarr := gopurs_runtime.ArrayValues(" <> printGoExpr expr <> ")\n\t\t\t\t\tunboxed := make(" <> arrayType <> ", len(arr))\n\t\t\t\t\tfor i, v := range arr { unboxed[i] = " <> printGoExpr (coerceGoExpr stateRef moduleName (GoVar "v") TypeValue (TypeStructPointer pointer)) <> " }\n\t\t\t\t\treturn unboxed\n\t\t\t\t}()")
unboxArray _ moduleName coerceElement expr inner =
  let
    arrayType = goTypeToStr (TypeNativeArray inner)
    recTypeStr = goTypeToStr inner
    canUseTypedSlice = case inner of
      TypeRecord fields -> Array.length fields >= 2 && not (Array.any (\(Tuple _ t) -> containsGenericParam t) fields)
      TypeStructValue _ slots -> isFlatSumSlots slots && not (containsGenericParam inner)
      TypeChurchSum _ _ -> not (containsGenericParam inner)
      _ -> false
    isTypedRecordSlice = case inner of
      TypeRecord _ -> canUseTypedSlice
      _ -> false
    expectedBoxerName = "BoxRec_" <> moduleName <> "_" <> hashString recTypeStr
    typedFastCheck =
      [ rawGo ("if _ua_typed, _ua_ok := gopurs_runtime.TryUnboxTypedSlice[" <> recTypeStr <> "](_ua_src); _ua_ok {\n\t\t\t\t\treturn _ua_typed\n\t\t\t\t}") ]
    mbHoistedRecordFastPath = case inner of
      TypeRecord fields | Array.length fields >= 1 && Array.length fields <= 5 ->
        let
          keys = map (\(Tuple k _) -> k) fields
          size = Array.length fields
          count = show size
          uniqueKeys = Array.length (Array.nub keys) == size
        in
          if uniqueKeys && Array.all (\(Tuple _ ft) -> isPureScalarField ft) fields then
            let
              keyChecks = String.joinWith " && " (Array.mapWithIndex
                (\idx key -> "_keys0.K" <> show idx <> " == " <> printGoExpr (GoString key)) keys)
              fieldInits = String.joinWith ", " (Array.mapWithIndex
                (\idx (Tuple _ ft) -> printGoExpr (coerceElement (GoSelector (GoVar "_d") ("V" <> show idx)) TypeValue ft)) fields)
              recType = goTypeToStr inner
              int32PairFastPath = case fields of
                [ Tuple _ TypeInt64, Tuple _ TypeInt64 ] ->
                  "if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord2Int32 && _ua_arr[0].UnsafePtr != nil {\n"
                    <> "\t\t\t\t\t\t_keys0 := (*gopurs_runtime.RecordKeys2)(_ua_arr[0].UnsafePtr)\n"
                    <> "\t\t\t\t\t\tif _keys0 != nil && " <> keyChecks <> " {\n"
                    <> "\t\t\t\t\t\t\tfor _ua_i, _ua_v := range _ua_arr {\n"
                    <> "\t\t\t\t\t\t\t\tif _ua_v.Type == gopurs_runtime.TypeRecord2Int32 && (*gopurs_runtime.RecordKeys2)(_ua_v.UnsafePtr) == _keys0 {\n"
                    <> "\t\t\t\t\t\t\t\t\t_u := uint64(_ua_v.IntVal)\n"
                    <> "\t\t\t\t\t\t\t\t\t_ua_out[_ua_i] = " <> recType <> "{int64(int32(_u)), int64(int32(_u >> 32))}\n"
                    <> "\t\t\t\t\t\t\t\t\tcontinue\n"
                    <> "\t\t\t\t\t\t\t\t}\n"
                    <> "\t\t\t\t\t\t\t\t_ua_out[_ua_i] = " <> printGoExpr (coerceElement (GoVar "_ua_v") TypeValue inner) <> "\n"
                    <> "\t\t\t\t\t\t\t}\n"
                    <> "\t\t\t\t\t\t\treturn _ua_out\n"
                    <> "\t\t\t\t\t\t}\n"
                    <> "\t\t\t\t\t}\n"
                _ -> ""
              intValGuard varName = if size == 2 then " && " <> varName <> ".IntVal == 0" else ""
            in
              Just $
                int32PairFastPath
                  <> "if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord" <> count <> intValGuard "_ua_arr[0]" <> " && _ua_arr[0].UnsafePtr != nil {\n"
                  <> "\t\t\t\t\t\t_keys0 := (*gopurs_runtime.RecordData" <> count <> ")(_ua_arr[0].UnsafePtr).RecordKeys" <> count <> "\n"
                  <> "\t\t\t\t\t\tif _keys0 != nil && " <> keyChecks <> " {\n"
                  <> "\t\t\t\t\t\t\tfor _ua_i, _ua_v := range _ua_arr {\n"
                  <> "\t\t\t\t\t\t\t\tif _ua_v.Type == gopurs_runtime.TypeRecord" <> count <> intValGuard "_ua_v" <> " && _ua_v.UnsafePtr != nil {\n"
                  <> "\t\t\t\t\t\t\t\t\t_d := (*gopurs_runtime.RecordData" <> count <> ")(_ua_v.UnsafePtr)\n"
                  <> "\t\t\t\t\t\t\t\t\tif _d.RecordKeys" <> count <> " == _keys0 {\n"
                  <> "\t\t\t\t\t\t\t\t\t\t_ua_out[_ua_i] = " <> recType <> "{" <> fieldInits <> "}\n"
                  <> "\t\t\t\t\t\t\t\t\t\tcontinue\n"
                  <> "\t\t\t\t\t\t\t\t\t}\n"
                  <> "\t\t\t\t\t\t\t\t}\n"
                  <> "\t\t\t\t\t\t\t\t_ua_out[_ua_i] = " <> printGoExpr (coerceElement (GoVar "_ua_v") TypeValue inner) <> "\n"
                  <> "\t\t\t\t\t\t\t}\n"
                  <> "\t\t\t\t\t\t\treturn _ua_out\n"
                  <> "\t\t\t\t\t\t}\n"
                  <> "\t\t\t\t\t}\n"
          else Nothing
      _ -> Nothing
  in case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ innerExpr, GoRef (SymbolReference sym) ]
      | isTypedRecordSlice && sym.name == expectedBoxerName ->
          innerExpr
    _ -> case mbHoistedRecordFastPath of
      Just hoistedRecordFastPath ->
        GoCall
          (GoFuncBlock []
            ( [ GoAssign "_ua_src" expr ]
                <> (if canUseTypedSlice then typedFastCheck else [])
                <> [ GoAssign "_ua_arr" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_ua_src" ])
                   , rawGo ("_ua_out := make(" <> arrayType <> ", len(_ua_arr))\n" <> hoistedRecordFastPath)
                   , GoForRange "_ua_i, _ua_v := range _ua_arr"
                       [ GoMutate "_ua_out[_ua_i]" (coerceElement (GoVar "_ua_v") TypeValue inner) ]
                   , GoReturn (GoVar "_ua_out")
                   ]
            )
            (TypeNativeArray inner))
          []
      Nothing
        | canUseTypedSlice ->
            GoCall
              (GoFuncBlock []
                ( [ GoAssign "_ua_src" expr ]
                    <> typedFastCheck
                    <> [ GoAssign "_ua_arr" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_ua_src" ])
                       , rawGo ("_ua_out := make(" <> arrayType <> ", len(_ua_arr))")
                       , GoForRange "_ua_i, _ua_v := range _ua_arr"
                           [ GoMutate "_ua_out[_ua_i]" (coerceElement (GoVar "_ua_v") TypeValue inner) ]
                       , GoReturn (GoVar "_ua_out")
                       ]
                )
                (TypeNativeArray inner))
              []
        | otherwise ->
            let
              elemExpr = case inner of
                TypeNativeArray TypeInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ GoVar "v" ]
                _ -> coerceElement (GoVar "v") TypeValue inner
            in
              rawGo ("func() " <> arrayType <> " {\n\t\t\t\t\tarr := gopurs_runtime.ArrayValues(" <> printGoExpr expr <> ")\n\t\t\t\t\tunboxed := make(" <> arrayType <> ", len(arr))\n\t\t\t\t\tfor i, v := range arr { unboxed[i] = " <> printGoExpr elemExpr <> " }\n\t\t\t\t\treturn unboxed\n\t\t\t\t}()")

-- Field rendering re-enters this converter with the same module-local state.
-- Run a joint fixpoint over Rebox, UnboxRec, and BoxRec helpers so nested
-- conversions (e.g. ADT inside Record inside ADT) all converge cleanly.
generateReboxFunctions :: CodegenMetadata -> Ref CodegenState -> String -> Effect (Array GoDecl)
generateReboxFunctions metadata stateRef moduleName = do
  initial <- Ref.read stateRef
  let beforeDeclCount = Array.length initial.declarations
  loop beforeDeclCount Map.empty Map.empty []
  where
  loop beforeDeclCount unboxedDecls boxedDecls prevRebox = do
    state <- Ref.read stateRef
    let
      newUnboxers = Map.fromFoldable $ Array.mapMaybe
        (\(Tuple name fields) ->
          if Map.member name unboxedDecls then Nothing
          else Just $ Tuple name $ GoFunctionDecl
            { name: Symbol.generated moduleName name
            , params: [ Tuple "orig" TypeValue ]
            , result: TypeRecord fields
            , body: rawGo (unboxRecordBody true stateRef moduleName (coerceGoExpr stateRef moduleName) fields)
            })
        (Map.toUnfoldable state.recordUnboxers :: Array (Tuple String (Array (Tuple String GoType))))
      newBoxers = Map.fromFoldable $ Array.mapMaybe
        (\(Tuple name fields) ->
          if Map.member name boxedDecls then Nothing
          else Just $ Tuple name $ GoFunctionDecl
            { name: Symbol.generated moduleName name
            , params: [ Tuple "orig" (TypeRecord fields) ]
            , result: TypeValue
            , body: rawGo (boxRecordBody (boxGoExpr stateRef moduleName) fields)
            })
        (Map.toUnfoldable state.recordBoxers :: Array (Tuple String (Array (Tuple String GoType))))
      nextUnboxed = Map.union unboxedDecls newUnboxers
      nextBoxed = Map.union boxedDecls newBoxers
    if not (Map.isEmpty newUnboxers) || not (Map.isEmpty newBoxers) then
      loop beforeDeclCount nextUnboxed nextBoxed prevRebox
    else do
      reboxDecls <- Rebox.generate metadata stateRef moduleName (coerceGoExpr stateRef moduleName)
      after <- Ref.read stateRef
      if Map.size after.recordUnboxers > Map.size nextUnboxed || Map.size after.recordBoxers > Map.size nextBoxed then
        loop beforeDeclCount nextUnboxed nextBoxed reboxDecls
      else
        pure (Array.drop beforeDeclCount after.declarations <> reboxDecls <> Array.fromFoldable (Map.values nextUnboxed) <> Array.fromFoldable (Map.values nextBoxed))

module Gopurs.Ast.GoConversions.NativeAdts
  ( UnboxedADT
  , unboxableADTs
  , lookupUnboxedAdt
  , flatSumToUnboxedAdt
  , getUnboxedADT
  , getUnboxedADTWith
  , nativeSlot
  , isFlatSumSlots
  , adtPayloadTypes
  , workerResultType
  , slotType
  , zeroGoExpr
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Metadata.AdtMetadata (FlatSumAdt, FlatSumAdts)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- Native value layouts supported by the expression generator. These rules
-- also define how their payloads cross the runtime Value boundary. A payload
-- slot whose instantiated type is a closed record stays native across direct
-- worker calls; every other payload remains a Value, so existing traversals,
-- array fusion and dynamic boundaries keep their representation.
type UnboxedADT =
  { signature :: Array GoType -> Array GoType
  , mapConstructor :: Array GoType -> String -> Array GoExpr -> Array GoExpr
  , isConstructor :: String -> GoExpr -> GoExpr
  , fieldIndex :: String -> Int -> Maybe Int
  , boxExpr :: (GoExpr -> GoType -> GoExpr) -> Array GoType -> GoExpr -> GoExpr
  , unboxExpr :: (GoExpr -> GoType -> GoExpr) -> Array GoType -> GoExpr -> GoExpr
  }

isFlatSumSlots :: Array GoType -> Boolean
isFlatSumSlots slots = case Array.unsnoc slots of
  Just { init, last: TypeUint32 } -> not (Array.null init) && Array.all isScalarPrimitive init
  _ -> false
  where
  isScalarPrimitive = case _ of
    TypeInt64 -> true
    TypeFloat64 -> true
    TypeFloat32 -> true
    TypeBool -> true
    TypeString -> true
    _ -> false

-- Scalar primitives, enums, flat scalar sum ADTs, closed records, nested Tuples,
-- and concrete unary functions stay unboxed by value inside Maybe/Either/Tuple.
-- Other payloads remain Value so existing traversals and dynamic boundaries keep
-- their representation.
nativeSlot :: GoType -> GoType
nativeSlot t = case t of
  TypeInt64 -> TypeInt64
  TypeFloat64 -> TypeFloat64
  TypeFloat32 -> TypeFloat32
  TypeBool -> TypeBool
  TypeString -> TypeString
  TypeUint32 -> TypeUint32
  TypeBytes -> TypeBytes
  TypeRecord _ -> t
  TypeStructPointer { fullName: "Data.Tuple.Tuple", typeArgs: [ a, b ] } ->
    TypeStructValue "Data.Tuple.Tuple" [ nativeSlot a, nativeSlot b ]
  TypeStructValue "Data.Tuple.Tuple" [ a, b ] ->
    TypeStructValue "Data.Tuple.Tuple" [ nativeSlot a, nativeSlot b ]
  TypeStructValue _ slots | isFlatSumSlots slots -> t
  TypeChurchSum _ _ -> t
  TypeFunc [ a ] r | a /= TypeValue && r /= TypeValue && isConcreteSlot a && isConcreteSlot r -> t
  _ -> TypeValue
  where
  isConcreteSlot = case _ of
    TypeResults _ -> false
    TypeGenericParam _ -> false
    TypePointer inner -> isConcreteSlot inner
    TypeNativeArray inner -> isConcreteSlot inner
    TypeRecord fields -> Array.all (\(Tuple _ ft) -> isConcreteSlot ft) fields
    TypeFunc args ret -> Array.all isConcreteSlot args && isConcreteSlot ret
    TypeStructValue _ args -> Array.all isConcreteSlot args
    TypeChurchSum variants slots -> Array.all (\(Tuple _ ft) -> isConcreteSlot ft) variants && Array.all isConcreteSlot slots
    _ -> true

slotExprToGoType :: (ExprType -> GoType) -> ExprType -> GoType
slotExprToGoType toGoType = case _ of
  Func [ a ] r ->
    let
      aGo = toGoType a
      rGo = toGoType r
    in if aGo /= TypeValue && rGo /= TypeValue then TypeFunc [ aGo ] rGo else TypeValue
  -- Erased `Endo Function t` (or any binary `c a a` applied to Prim.Function and t).
  TypeApp (TypeApp (TypeVar c) [ TypeVar a, TypeVar b ]) [ ADT "Prim.Function" _ [], t ]
    | a == b && c /= a ->
        let tGo = toGoType t
        in if tGo /= TypeValue then TypeFunc [ tGo ] tGo else TypeValue
  other -> toGoType other

workerResultType :: (ExprType -> GoType) -> ExprType -> GoType
workerResultType toGoType result =
  let native = toGoType result
  in case native, getUnboxedADT result of
    TypeStructPointer pointer, Just (Tuple "Data.Tuple.Tuple" _)
      | Array.any erasedCompositeSlot pointer.typeArgs -> native
    TypeStructPointer pointer, Just (Tuple "Data.Maybe.Maybe" _)
      | Array.any erasedCompositeSlot pointer.typeArgs -> native
    _, Just (Tuple adtName adt) -> TypeStructValue adtName (adt.signature (adtPayloadTypes toGoType result))
    _, Nothing -> native
  where
  erasedCompositeSlot = case _ of
    TypeNativeArray _ -> true
    TypeStructPointer { fullName: "Data.Tuple.Tuple", typeArgs } -> Array.any erasedCompositeSlot typeArgs
    TypeStructPointer _ -> true
    _ -> false

slotType :: Array GoType -> Int -> GoType
slotType types index = fromMaybe TypeValue (Array.index types index)

zeroGoExpr :: GoType -> GoExpr
zeroGoExpr t = case t of
  TypeValue -> rawGo "gopurs_runtime.Value{}"
  TypeInt64 -> rawGo "int64(0)"
  TypeFloat64 -> rawGo "float64(0)"
  TypeFloat32 -> rawGo "float32(0)"
  TypeString -> rawGo "\"\""
  TypeBool -> rawGo "false"
  TypeUint32 -> rawGo "uint32(0)"
  TypeBytes -> rawGo "[]byte(nil)"
  TypeStructPointer _ -> rawGo ("(" <> goTypeToStr t <> ")(nil)")
  TypeRecord _ -> GoRecordDict t []
  TypeStructValue adtName slots -> GoStructValue adtName slots []
  TypeChurchSum _ _ -> rawGo (goTypeToStr t <> "{}")
  TypeNativeArray _ -> rawGo "nil"
  TypeInterface _ -> rawGo "nil"
  TypePointer _ -> rawGo "nil"
  TypeNamed _ -> rawGo ("func() " <> goTypeToStr t <> " { var zero " <> goTypeToStr t <> "; return zero }()")
  TypeFunc _ _ -> rawGo "nil"
  TypeResults results -> rawGo ("func() " <> goTypeToStr t <> " { return "
    <> String.joinWith ", " (map (printGoExpr <<< zeroGoExpr) results) <> " }()")
  TypeGenericParam _ -> rawGo "gopurs_runtime.Value{}"

-- Payload argument types of a known Maybe/Either/Tuple instantiation.
adtPayloadTypes :: (ExprType -> GoType) -> ExprType -> Array GoType
adtPayloadTypes toGoType = case _ of
  ADT _ _ args -> map (slotExprToGoType toGoType) args
  TypeApp fn args -> adtPayloadTypes toGoType fn <> map (slotExprToGoType toGoType) args
  _ -> []

-- Slot callbacks belong to GoConversions. Keeping them explicit lets native
-- layouts recurse through records and pointers without importing the converter.
unboxableADTs :: Map String UnboxedADT
unboxableADTs = Map.fromFoldable
  [ Tuple "Data.Maybe.Maybe"
      { signature: \types -> [ nativeSlot (slotType types 0), TypeBool ]
      , mapConstructor: \types ctorName args ->
          case ctorName of
            "Just" -> [ fromMaybe (zeroGoExpr (nativeSlot (slotType types 0))) (Array.index args 0), rawGo "true" ]
            _ -> [ zeroGoExpr (nativeSlot (slotType types 0)), rawGo "false" ]
      , isConstructor: \ctor expr -> case ctor of
          "Data_Data_Maybe_Just" -> GoSelector expr "V1"
          "Data_Data_Maybe_Nothing" -> GoPrefixOp "!" (GoSelector expr "V1")
          _ -> rawGo "false"
      , fieldIndex: \ctor index -> if ctor == "Data_Data_Maybe_Just" && index == 0 then Just 0 else Nothing
      , boxExpr: \boxSlot types expr ->
          let
            slot = slotType types 0
            justTag = hashString "Data_Data_Maybe_Just"
          in
            case expr of
              GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ] ->
                rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> justTag <> "}")
              GoStructValue "Data.Maybe.Maybe" _ [ inner, GoRaw { text: "true" } ] ->
                GoBoxStructPointer justTag
                  (GoConstructor justTag (generated "Data_Maybe" "Constructor_Data_Maybe_Just") [ TypeValue ] [ boxSlot inner slot ])
              _ ->
                let payload = boxSlot (GoSelector (GoVar "_v") "V0") slot
                in rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.V1 {\n\t\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> justTag <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: " <> printGoExpr payload <> "})}\n\t\t\t\t}\n\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> justTag <> "}\n\t\t\t}()")
      , unboxExpr: \unboxSlot types expr ->
          let
            slot = slotType types 0
            signature = [ slot, TypeBool ]
            structType = goTypeToStr (TypeStructValue "Data.Maybe.Maybe" signature)
            payload = unboxSlot (rawGo "(*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0") slot
          in
            rawGo ("func() " <> structType <> " {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.Type == 9 && _v.IntVal == " <> hashString "Data_Data_Maybe_Just" <> " && _v.UnsafePtr != nil {\n\t\t\t\t\treturn " <> structType <> "{V0: " <> printGoExpr payload <> ", V1: true}\n\t\t\t\t}\n\t\t\t\treturn " <> structType <> "{V0: " <> printGoExpr (zeroGoExpr slot) <> ", V1: false}\n\t\t\t}()")
      }
  , Tuple "Data.Tuple.Tuple"
      { signature: \types -> [ nativeSlot (slotType types 0), nativeSlot (slotType types 1) ]
      , mapConstructor: \_ _ args -> args
      , isConstructor: \ctor _ -> rawGo (if ctor == "Data_Data_Tuple_Tuple" then "true" else "false")
      , fieldIndex: \ctor index -> if ctor == "Data_Data_Tuple_Tuple" && index >= 0 && index < 2 then Just index else Nothing
      , boxExpr: \boxSlot types expr ->
          let
            t0 = slotType types 0
            t1 = slotType types 1
            tupleTag = hashString "Data_Data_Tuple_Tuple"
          in
            case expr of
              GoStructValue "Data.Tuple.Tuple" _ [ e0, e1 ] ->
                GoBoxStructPointer tupleTag
                  (GoConstructor tupleTag (generated "Data_Tuple" "Constructor_Data_Tuple_Tuple") [ TypeValue, TypeValue ] [ boxSlot e0 t0, boxSlot e1 t1 ])
              _ ->
                let
                  v0 = boxSlot (GoSelector (GoVar "_v") "V0") t0
                  v1 = boxSlot (GoSelector (GoVar "_v") "V1") t1
                in
                  rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> tupleTag <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: " <> printGoExpr v0 <> ", V1: " <> printGoExpr v1 <> "})}\n\t\t\t}()")
      , unboxExpr: \unboxSlot types expr ->
          let
            signature = [ nativeSlot (slotType types 0), nativeSlot (slotType types 1) ]
            structType = goTypeToStr (TypeStructValue "Data.Tuple.Tuple" signature)
            v0 = unboxSlot (rawGo "(*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0") (slotType signature 0)
            v1 = unboxSlot (rawGo "(*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1") (slotType signature 1)
          in
            rawGo ("func() " <> structType <> " {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.UnsafePtr == nil {\n\t\t\t\t\treturn " <> structType <> "{}\n\t\t\t\t}\n\t\t\t\treturn " <> structType <> "{V0: " <> printGoExpr v0 <> ", V1: " <> printGoExpr v1 <> "}\n\t\t\t}()")
      }
  , Tuple "Data.Either.Either"
      { signature: \types -> [ nativeSlot (slotType types 0), nativeSlot (slotType types 1), TypeBool ]
      , mapConstructor: \types ctorName args ->
          let
            left = nativeSlot (slotType types 0)
            right = nativeSlot (slotType types 1)
          in
            case ctorName of
              "Left" -> [ fromMaybe (zeroGoExpr left) (Array.index args 0), zeroGoExpr right, rawGo "false" ]
              "Right" -> [ zeroGoExpr left, fromMaybe (zeroGoExpr right) (Array.index args 0), rawGo "true" ]
              _ -> [ zeroGoExpr left, zeroGoExpr right, rawGo "false" ]
      , isConstructor: \ctor expr -> case ctor of
          "Data_Data_Either_Right" -> GoSelector expr "V2"
          "Data_Data_Either_Left" -> GoPrefixOp "!" (GoSelector expr "V2")
          _ -> rawGo "false"
      , fieldIndex: \ctor index -> if index /= 0 then Nothing else case ctor of
          "Data_Data_Either_Left" -> Just 0
          "Data_Data_Either_Right" -> Just 1
          _ -> Nothing
      , boxExpr: \boxSlot types expr ->
          let
            left = nativeSlot (slotType types 0)
            right = nativeSlot (slotType types 1)
            rightTag = hashString "Data_Data_Either_Right"
            leftTag = hashString "Data_Data_Either_Left"
          in
            case expr of
              GoStructValue "Data.Either.Either" _ [ e0, _, GoRaw { text: "false" } ] ->
                GoBoxStructPointer leftTag
                  (GoConstructor "" (generated "Data_Either" "Constructor_Data_Either_Left") [ TypeValue, TypeValue ] [ boxSlot e0 left ])
              GoStructValue "Data.Either.Either" _ [ _, e1, GoRaw { text: "true" } ] ->
                GoBoxStructPointer rightTag
                  (GoConstructor "" (generated "Data_Either" "Constructor_Data_Either_Right") [ TypeValue, TypeValue ] [ boxSlot e1 right ])
              _ ->
                let
                  v0 = boxSlot (GoSelector (GoVar "_v") "V0") left
                  v1 = boxSlot (GoSelector (GoVar "_v") "V1") right
                in
                  rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.V2 {\n\t\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> rightTag <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: " <> printGoExpr v1 <> "})}\n\t\t\t\t}\n\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> leftTag <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: " <> printGoExpr v0 <> "})}\n\t\t\t}()")
      , unboxExpr: \unboxSlot types expr ->
          let
            left = nativeSlot (slotType types 0)
            right = nativeSlot (slotType types 1)
            structType = goTypeToStr (TypeStructValue "Data.Either.Either" [ left, right, TypeBool ])
            leftValue = unboxSlot (rawGo "(*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0") left
            rightValue = unboxSlot (rawGo "(*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0") right
          in
            rawGo ("func() " <> structType <> " {\n\t\t\t\t_v := " <> printGoExpr expr <> "\n\t\t\t\tif _v.Type == 9 && _v.IntVal == " <> hashString "Data_Data_Either_Right" <> " && _v.UnsafePtr != nil {\n\t\t\t\t\treturn " <> structType <> "{V0: " <> printGoExpr (zeroGoExpr left) <> ", V1: " <> printGoExpr rightValue <> ", V2: true}\n\t\t\t\t}\n\t\t\t\tif _v.UnsafePtr == nil {\n\t\t\t\t\treturn " <> structType <> "{}\n\t\t\t\t}\n\t\t\t\treturn " <> structType <> "{V0: " <> printGoExpr leftValue <> ", V1: " <> printGoExpr (zeroGoExpr right) <> ", V2: false}\n\t\t\t}()")
      }
  ]

getUnboxedADT :: ExprType -> Maybe (Tuple String UnboxedADT)
getUnboxedADT = getUnboxedADTWith Map.empty

getUnboxedADTWith :: FlatSumAdts -> ExprType -> Maybe (Tuple String UnboxedADT)
getUnboxedADTWith flatSumAdts = case _ of
  ADT fullName _ _ -> do
    adt <- lookupUnboxedAdt flatSumAdts fullName
    pure (Tuple fullName adt)
  TypeApp f _ -> getUnboxedADTWith flatSumAdts f
  _ -> Nothing

lookupUnboxedAdt :: FlatSumAdts -> String -> Maybe UnboxedADT
lookupUnboxedAdt flatSumAdts fullName = case Map.lookup fullName unboxableADTs of
  Just adt -> Just adt
  Nothing -> map flatSumToUnboxedAdt (Map.lookup fullName flatSumAdts)

flatSumToUnboxedAdt :: FlatSumAdt -> UnboxedADT
flatSumToUnboxedAdt adt =
  let
    tagIdx = Array.length adt.slots - 1
    tagField = "V" <> show tagIdx
    structType = goTypeToStr (TypeStructValue adt.adtPath adt.slots)
  in
    { signature: \_ -> adt.slots
    , mapConstructor: \_ ctorName args ->
        case Array.find (\c -> c.ctorName == ctorName) adt.ctors of
          Just c ->
            let
              initSlots = map zeroGoExpr adt.slots
              withTag = fromMaybe initSlots (Array.updateAt tagIdx (rawGo ("uint32(" <> c.tagHash <> ")")) initSlots)
            in
              Array.foldl
                (\acc (Tuple slotIdx argExpr) -> fromMaybe acc (Array.updateAt slotIdx argExpr acc))
                withTag
                (Array.zip c.fieldSlots args)
          Nothing -> map zeroGoExpr adt.slots
    , isConstructor: \baseStructName expr ->
        case Array.find (\c -> c.baseStructName == baseStructName) adt.ctors of
          Just c -> GoBinOp "==" (GoSelector expr tagField) (rawGo ("uint32(" <> c.tagHash <> ")"))
          Nothing -> rawGo "false"
    , fieldIndex: \baseStructName index ->
        Array.find (\c -> c.baseStructName == baseStructName) adt.ctors >>= \c -> Array.index c.fieldSlots index
    , boxExpr: \_ _ expr ->
        let
          directLiteral = case expr of
            GoStructValue _ _ args -> do
              tagArg <- Array.index args tagIdx
              c <- Array.find (\ctor -> tagArg == rawGo ("uint32(" <> ctor.tagHash <> ")")) adt.ctors
              if Array.null c.fieldSlots then
                Just (rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> c.tagHash <> "}"))
              else
                let
                  ctorArgs = map (\slotIdx -> fromMaybe (zeroGoExpr TypeValue) (Array.index args slotIdx)) c.fieldSlots
                in
                  Just (GoBoxStructPointer c.tagHash (GoConstructor c.tagHash (generated c.modPrefix c.structName) [] ctorArgs))
            _ -> Nothing
        in
          case directLiteral of
            Just direct -> direct
            Nothing ->
              let
                payloadCases = Array.mapMaybe
                  (\c ->
                    if Array.null c.fieldSlots then Nothing
                    else
                      let
                        fieldInits = String.joinWith ", "
                          (Array.mapWithIndex (\i slotIdx -> "V" <> show i <> ": _fv.V" <> show slotIdx) c.fieldSlots)
                      in
                        Just ("\t\t\t\tcase " <> c.tagHash <> ":\n\t\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: " <> c.tagHash <> ", UnsafePtr: unsafe.Pointer(&" <> c.structName <> "{Rc: 1, " <> fieldInits <> "})}")
                  )
                  adt.ctors
              in
                rawGo ("func() gopurs_runtime.Value {\n\t\t\t\t_fv := " <> printGoExpr expr <> "\n\t\t\t\tswitch _fv." <> tagField <> " {\n"
                  <> String.joinWith "\n" payloadCases
                  <> "\n\t\t\t\tdefault:\n\t\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: int64(_fv." <> tagField <> ")}\n\t\t\t\t}\n\t\t\t}()")
    , unboxExpr: \_ _ expr ->
        let
          payloadCases = Array.mapMaybe
            (\c ->
              if Array.null c.fieldSlots then Nothing
              else
                let
                  slotInits = String.joinWith ", "
                    (Array.mapWithIndex (\i slotIdx -> "V" <> show slotIdx <> ": _fc.V" <> show i) c.fieldSlots
                      <> [ tagField <> ": uint32(" <> c.tagHash <> ")" ])
                in
                  Just ("\t\t\t\tcase " <> c.tagHash <> ":\n\t\t\t\t\tif _fv.UnsafePtr != nil {\n\t\t\t\t\t\t_fc := (*" <> c.structName <> ")(_fv.UnsafePtr)\n\t\t\t\t\t\treturn " <> structType <> "{" <> slotInits <> "}\n\t\t\t\t\t}")
            )
            adt.ctors
        in
          rawGo ("func() " <> structType <> " {\n\t\t\t\t_fv := " <> printGoExpr expr <> "\n\t\t\t\tswitch _fv.IntVal {\n"
            <> String.joinWith "\n" payloadCases
            <> "\n\t\t\t\t}\n\t\t\t\treturn " <> structType <> "{" <> tagField <> ": uint32(_fv.IntVal)}\n\t\t\t}()")
    }

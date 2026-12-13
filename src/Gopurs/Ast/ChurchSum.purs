module Gopurs.Ast.ChurchSum
  ( ChurchSumVariant
  , ChurchSumLayout
  , isConcreteChurchSumExprType
  , extractChurchSumVariants
  , computeLayout
  , churchSumGoType
  , flattenPayloadType
  , packIntoStruct
  , packFallback
  , unpackFromStruct
  , boxChurchExpr
  , unboxChurchExpr
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (any, foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions.NativeAdts (workerResultType, zeroGoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))

-- | Layout of one variant in a defunctionalized closed-row Church sum
-- | `forall r. Record (k_1 :: t_1 -> r, ..., k_n :: t_n -> r) -> r`.
type ChurchSumVariant =
  { label :: String
  , tag :: Int
  , payloadType :: GoType
  , flatLeaves :: Maybe (Array GoType)
  , slotIndices :: Array Int
  }

-- | Union-shared flat value struct layout for a closed-row Church sum.
-- | Tag 0 designates an open-world fallback closure stored in `fallbackSlot`;
-- | tags 1..n designate known variants sorted alphabetically by record label.
type ChurchSumLayout =
  { variants :: Array ChurchSumVariant
  , slots :: Array GoType
  , fallbackSlot :: Int
  , tagSlot :: Int
  }

-- | Peel leading nested `ForAll` quantifiers into `(boundVars, body)`.
peelForAlls :: ExprType -> Tuple (Array String) ExprType
peelForAlls = go []
  where
  go acc (ForAll vars body) = go (acc <> vars) body
  go acc other = Tuple acc other

-- | Flatten nested `Row` chains into a closed list of fields, returning
-- | `Nothing` if any open row tail remains.
closedFields :: ExprType -> Maybe (Array (Tuple String ExprType))
closedFields = go []
  where
  go acc = case _ of
    Row fields Nothing -> Just (acc <> fields)
    Row fields (Just rest@(Row _ _)) -> go (acc <> fields) rest
    _ -> Nothing

visibleFields :: Array (Tuple String ExprType) -> Array (Tuple String ExprType)
visibleFields = Array.nubBy (comparing fst)

hasFreeTypeVar :: ExprType -> Boolean
hasFreeTypeVar = case _ of
  TypeVar _ -> true
  Any -> true
  TypeApp fn args -> hasFreeTypeVar fn || any hasFreeTypeVar args
  Array inner -> hasFreeTypeVar inner
  Func args ret -> any hasFreeTypeVar args || hasFreeTypeVar ret
  Record row -> hasFreeTypeVar row
  Row fields tail -> any (\(Tuple _ t) -> hasFreeTypeVar t) fields || case tail of
    Nothing -> false
    Just t -> hasFreeTypeVar t
  ADT _ _ args -> any hasFreeTypeVar args
  ForAll _ _ -> true
  TypeLam _ _ -> true
  ConstrainedType _ _ -> true
  _ -> false

hasGenericParam :: GoType -> Boolean
hasGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeStructPointer { typeArgs } -> any hasGenericParam typeArgs
  TypeRecord fields -> any (\(Tuple _ t) -> hasGenericParam t) fields
  TypePointer inner -> hasGenericParam inner
  TypeNativeArray inner -> hasGenericParam inner
  TypeFunc args ret -> any hasGenericParam args || hasGenericParam ret
  TypeResults types -> any hasGenericParam types
  TypeStructValue _ fields -> any hasGenericParam fields
  TypeChurchSum variants slots -> any (\(Tuple _ t) -> hasGenericParam t) variants || any hasGenericParam slots
  _ -> false

-- | Match a closed-row Church-encoded sum type:
-- | `forall r. Record (k_1 :: t_1 -> r, ..., k_n :: t_n -> r) -> r`
-- | where `2 <= n <= 16` and every payload `t_i` is monomorphic/concrete
-- | (no free type variables, so layout is identical across modules).
extractRawVariants :: ExprType -> Maybe (Array (Tuple String ExprType))
extractRawVariants ty = case peelForAlls ty of
  Tuple vars (Func [ Record row ] (TypeVar r))
    | Array.elem r vars
    , Just rawFields <- closedFields row ->
        let
          sorted = Array.sortBy (comparing fst) (visibleFields rawFields)
          count = Array.length sorted
        in
          if count < 2 || count > 16 then Nothing
          else
            traverse
              ( \(Tuple label handlerTy) -> case handlerTy of
                  Func [ payloadTy ] (TypeVar r')
                    | r' == r && not (hasFreeTypeVar payloadTy) ->
                        Just (Tuple label payloadTy)
                  _ -> Nothing
              )
              sorted
  _ -> Nothing

isConcreteChurchSumExprType :: ExprType -> Boolean
isConcreteChurchSumExprType ty = case extractRawVariants ty of
  Just _ -> true
  Nothing -> false

extractChurchSumVariants :: (ExprType -> GoType) -> ExprType -> Maybe (Array (Tuple String GoType))
extractChurchSumVariants toGoType ty = do
  raw <- extractRawVariants ty
  traverse
    ( \(Tuple label payloadTy) ->
        let
          goTy = workerResultType toGoType payloadTy
        in
          if hasGenericParam goTy then Nothing
          else Just (Tuple label goTy)
    )
    raw

-- | Compute the canonical `TypeChurchSum` Go representation for an `ExprType`,
-- | returning `Nothing` if the type is not a supported closed-row Church sum.
churchSumGoType :: (ExprType -> GoType) -> ExprType -> Maybe GoType
churchSumGoType toGoType ty = do
  variants <- extractChurchSumVariants toGoType ty
  layout <- computeLayout variants
  pure (TypeChurchSum variants layout.slots)

-- | Flatten a payload Go type into up to 4 primitive scalar leaf slots.
-- | Composites that do not flatten cleanly (e.g. pointers, arrays, functions,
-- | large structs) return `Nothing` and are stored in a `TypeValue` slot.
flattenPayloadType :: GoType -> Maybe (Array GoType)
flattenPayloadType ty = do
  leaves <- go ty
  if Array.length leaves <= 4 then Just leaves else Nothing
  where
  go = case _ of
    TypeInt64 -> Just [ TypeInt64 ]
    TypeFloat64 -> Just [ TypeFloat64 ]
    TypeBool -> Just [ TypeBool ]
    TypeString -> Just [ TypeString ]
    TypeUint32 -> Just [ TypeUint32 ]
    TypeRecord fields | not (Array.null fields) ->
      map Array.concat (traverse (\(Tuple _ ft) -> go ft) fields)
    TypeStructValue _ fields | not (Array.null fields) ->
      map Array.concat (traverse go fields)
    _ -> Nothing

-- | Deterministically compute the union-shared struct layout for a sorted list
-- | of `(label, payloadGoType)` variants.
computeLayout :: Array (Tuple String GoType) -> Maybe ChurchSumLayout
computeLayout variants =
  let
    n = Array.length variants
  in
    if n < 2 || n > 16 then Nothing
    else
      let
        analyzed = Array.mapWithIndex
          ( \idx (Tuple label payloadType) ->
              let
                flatLeaves = flattenPayloadType payloadType
                needed = fromMaybe [ TypeValue ] flatLeaves
              in
                { label, tag: idx + 1, payloadType, flatLeaves, needed }
          )
          variants
        countKind k ts = Array.length (Array.filter (_ == k) ts)
        maxKind k = foldl (\acc v -> max acc (countKind k v.needed)) 0 analyzed
        maxInt = maxKind TypeInt64
        maxFloat = maxKind TypeFloat64
        maxBool = maxKind TypeBool
        maxStr = maxKind TypeString
        maxUint32 = maxKind TypeUint32
        maxVal = maxKind TypeValue
      in
        if maxInt + maxFloat + maxBool + maxStr + maxUint32 > 6 || maxVal > 2 then
          Nothing
        else
          let
            intOff = 0
            floatOff = intOff + maxInt
            strOff = floatOff + maxFloat
            valOff = strOff + maxStr
            fallbackSlot = valOff + maxVal
            u32Off = fallbackSlot + 1
            tagSlot = u32Off + maxUint32
            boolOff = tagSlot + 1
            slots = Array.replicate maxInt TypeInt64
              <> Array.replicate maxFloat TypeFloat64
              <> Array.replicate maxStr TypeString
              <> Array.replicate maxVal TypeValue
              <> [ TypePointer TypeValue ]
              <> Array.replicate maxUint32 TypeUint32
              <> [ TypeUint32 ]
              <> Array.replicate maxBool TypeBool
            assignSlots ts =
              ( foldl
                  ( \acc t -> case t of
                      TypeInt64 -> acc { out = Array.snoc acc.out (intOff + acc.i), i = acc.i + 1 }
                      TypeFloat64 -> acc { out = Array.snoc acc.out (floatOff + acc.f), f = acc.f + 1 }
                      TypeBool -> acc { out = Array.snoc acc.out (boolOff + acc.b), b = acc.b + 1 }
                      TypeString -> acc { out = Array.snoc acc.out (strOff + acc.s), s = acc.s + 1 }
                      TypeUint32 -> acc { out = Array.snoc acc.out (u32Off + acc.u), u = acc.u + 1 }
                      _ -> acc { out = Array.snoc acc.out (valOff + acc.v), v = acc.v + 1 }
                  )
                  { out: [], i: 0, f: 0, b: 0, s: 0, u: 0, v: 0 }
                  ts
              ).out
            finalVariants = map
              ( \v ->
                  { label: v.label
                  , tag: v.tag
                  , payloadType: v.payloadType
                  , flatLeaves: v.flatLeaves
                  , slotIndices: assignSlots v.needed
                  }
              )
              analyzed
          in
            Just { variants: finalVariants, slots, fallbackSlot, tagSlot }

-- | Extract leaf Go expressions matching `flattenPayloadType`. The caller must
-- | supply an already-bound variable or pure scalar expression when the payload
-- | has more than one leaf so evaluation happens once.
extractPayloadLeaves :: GoExpr -> GoType -> Array GoExpr
extractPayloadLeaves expr = case _ of
  TypeRecord fields ->
    Array.concatMap (\(Tuple k ft) -> extractPayloadLeaves (GoRecordFieldAccess expr k) ft) fields
  TypeStructValue _ fields ->
    Array.concat (Array.mapWithIndex (\i ft -> extractPayloadLeaves (GoSelector expr ("V" <> show i)) ft) fields)
  _ -> [ expr ]

-- | Reconstruct a native payload value from the struct's union-shared slots.
rebuildFromSlots :: GoExpr -> GoType -> Array Int -> GoExpr
rebuildFromSlots csExpr targetTy indices = (go 0 targetTy).expr
  where
  slotExpr idx = GoSelector csExpr ("V" <> show (fromMaybe 0 (Array.index indices idx)))
  go pos = case _ of
    ty@(TypeRecord fields) ->
      let
        acc = foldl
          ( \st (Tuple k ft) ->
              let r = go st.pos ft
              in { pos: r.pos, props: Array.snoc st.props (Tuple k r.expr) }
          )
          { pos, props: [] }
          fields
      in { pos: acc.pos, expr: GoRecordDict ty acc.props }
    TypeStructValue adtName fields ->
      let
        acc = foldl
          ( \st ft ->
              let r = go st.pos ft
              in { pos: r.pos, vals: Array.snoc st.vals r.expr }
          )
          { pos, vals: [] }
          fields
      in { pos: acc.pos, expr: GoStructValue adtName fields acc.vals }
    _ -> { pos: pos + 1, expr: slotExpr pos }

-- | Pack a native payload expression into a flat `GoStructValue` for `variant`.
packIntoStruct :: (GoExpr -> GoType -> GoExpr) -> ChurchSumLayout -> ChurchSumVariant -> GoExpr -> GoExpr
packIntoStruct boxSlot layout variant payloadExpr =
  let
    initSlots = map zeroGoExpr layout.slots
    withTag = fromMaybe initSlots
      (Array.updateAt layout.tagSlot (rawGo ("uint32(" <> show variant.tag <> ")")) initSlots)
    leafExprs = case variant.flatLeaves of
      Just _ -> extractPayloadLeaves payloadExpr variant.payloadType
      Nothing -> [ boxSlot payloadExpr variant.payloadType ]
    packed = foldl
      (\acc (Tuple slotIdx leaf) -> fromMaybe acc (Array.updateAt slotIdx leaf acc))
      withTag
      (Array.zip variant.slotIndices leafExprs)
  in
    GoStructValue "__ChurchSum__" layout.slots packed

-- | Pack an arbitrary boxed closure (`gopurs_runtime.Value`) into tag 0.
-- | Takes an addressable Go local variable name holding the closure value.
packFallbackFromVar :: ChurchSumLayout -> String -> GoExpr
packFallbackFromVar layout varName =
  let
    initSlots = map zeroGoExpr layout.slots
    withFallback = fromMaybe initSlots (Array.updateAt layout.fallbackSlot (rawGo ("&" <> varName)) initSlots)
  in
    GoStructValue "__ChurchSum__" layout.slots withFallback

packFallback :: ChurchSumLayout -> GoExpr -> GoExpr
packFallback layout closureExpr =
  let
    csType = TypeStructValue "__ChurchSum__" layout.slots
  in
    GoCall
      ( GoFuncBlock [ Tuple "_fb" TypeValue ]
          [ GoReturn (packFallbackFromVar layout "_fb") ]
          csType
      )
      [ closureExpr ]

-- | Unpack a variant's native payload from an already-bound struct variable.
unpackFromStruct :: (GoExpr -> GoType -> GoExpr) -> ChurchSumLayout -> ChurchSumVariant -> GoExpr -> GoExpr
unpackFromStruct unboxSlot _ variant csExpr = case variant.flatLeaves of
  Just _ -> rebuildFromSlots csExpr variant.payloadType variant.slotIndices
  Nothing ->
    let
      slotIdx = fromMaybe 0 (Array.index variant.slotIndices 0)
      valExpr = GoSelector csExpr ("V" <> show slotIdx)
    in
      if variant.payloadType == TypeValue then valExpr
      else unboxSlot valExpr variant.payloadType

-- | Box a `TypeChurchSum` value into a callable `gopurs_runtime.Value` closure
-- | tagged via `WithFunctionData` so round-tripping back to `TypeChurchSum` is O(1).
boxChurchExpr
  :: (GoExpr -> GoType -> GoExpr)
  -> Array (Tuple String GoType)
  -> Array GoType
  -> GoExpr
  -> GoExpr
boxChurchExpr boxSlot variants slots expr = case computeLayout variants of
  Nothing -> rawGo ("func() gopurs_runtime.Value { _ = " <> show (Array.length slots) <> "; return gopurs_runtime.Value{} }()")
  Just layout ->
    let
      csType = TypeChurchSum variants slots
      csVar = GoVar "_cs"
      tagExpr = GoSelector csVar ("V" <> show layout.tagSlot)
      fallbackPtr = GoSelector csVar ("V" <> show layout.fallbackSlot)
      fallbackDeref = GoPrefixOp "*" fallbackPtr
      variantCase v =
        let
          boxedPayload = case v.flatLeaves of
            Just _ -> boxSlot (rebuildFromSlots csVar v.payloadType v.slotIndices) v.payloadType
            Nothing -> GoSelector csVar ("V" <> show (fromMaybe 0 (Array.index v.slotIndices 0)))
          handlerLookup = GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ GoVar "_h", GoString v.label ]
          applied = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ handlerLookup, boxedPayload ]
        in
          [ rawGo ("case " <> show v.tag <> ":")
          , GoReturn applied
          ]
      switchStmts =
        [ rawGo ("switch _cs.V" <> show layout.tagSlot <> " {") ]
          <> Array.concatMap variantCase layout.variants
          <> [ rawGo "}"
             , GoReturn (rawGo "gopurs_runtime.Fail[gopurs_runtime.Value](\"Invalid Church sum tag\")")
             ]
      dispatchFn = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncBlock [ Tuple "_h" TypeValue ] switchStmts TypeValue ]
      wrapped = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ dispatchFn, csVar ]
    in
      GoCall
        ( GoFuncBlock [ Tuple "_cs" csType ]
            [ GoIfElse (GoBinOp "==" tagExpr (rawGo "uint32(0)"))
                [ GoIfElse (GoBinOp "!=" fallbackPtr (rawGo "nil")) [ GoReturn fallbackDeref ] []
                , GoReturn (rawGo "gopurs_runtime.Value{}")
                ]
                []
            , GoReturn wrapped
            ]
            TypeValue
        )
        [ expr ]

-- | Unbox a `gopurs_runtime.Value` into `TypeChurchSum`, recovering the flat
-- | struct via `FunctionData` when boxed from a Church sum and otherwise
-- | wrapping the arbitrary closure into the tag-0 fallback slot.
unboxChurchExpr :: Array (Tuple String GoType) -> Array GoType -> GoExpr -> GoExpr
unboxChurchExpr variants slots expr = case computeLayout variants of
  Nothing -> zeroGoExpr (TypeChurchSum variants slots)
  Just layout ->
    let
      csType = TypeChurchSum variants slots
      typeStr = goTypeToStr csType
    in
      GoCall
        ( GoFuncBlock [ Tuple "_v" TypeValue ]
            [ rawGo ("if _cs, _ok := gopurs_runtime.FunctionData[" <> typeStr <> "](_v); _ok { return _cs }")
            , GoReturn (packFallbackFromVar layout "_v")
            ]
            csType
        )
        [ expr ]

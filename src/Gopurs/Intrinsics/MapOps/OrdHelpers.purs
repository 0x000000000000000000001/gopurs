module Gopurs.Intrinsics.MapOps.OrdHelpers
  ( analyzeLocalOrdKinds
  , emitOrdCmpFunc
  , emitTupleIIBoxFunc
  , emitTupleIIExtractFunc
  , emitTupleISExtractFunc
  , extractCompareIntDict
  , extractInlineOrdCompare
  , extractInlineTupleII
  , extractOrdKind
  , extractOrdKindIn
  , extractOrdKindWith
  , isCanonicalJust
  , isCanonicalNothing
  , isLocalLevel
  , isPureAdtMap
  , named
  , namedIn
  , namedPrefix
  , namedPrefixIn
  , ordCmpClosure
  , typedMapValSpec
  , typedMapValSpecForExprType
  , typedMapValSpecForGoType
  , unpackTupleIIKey
  , unpackTupleISKey
  , usesLevel
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, coerceGoExpr, registerRecordBoxer, registerRecordUnboxer)
import Gopurs.Ast.GoTypes (appliedAdt, goTypeOf)
import Gopurs.Ast.GoSymbol (generated)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType, Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp, GetCtorField), BackendOperator(Op1), BackendOperator1(OpIsTag), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

isPureAdtMap :: ExprContext -> Boolean
isPureAdtMap context =
  Map.member "Data_Map_Internal.Node" context.metadata.ctorTypes
    || Map.member "Data_Map_Internal.Leaf" context.metadata.ctorTypes
namedIn :: String -> String -> String -> TcoExpr -> Boolean
namedIn currentMod modName name expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName modName) || (target.mbMod == Nothing && currentMod == String.replaceAll (Pattern ".") (Replacement "_") modName))
      && target.name == name
  Nothing -> false
named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false
namedPrefixIn :: String -> String -> String -> TcoExpr -> Boolean
namedPrefixIn currentMod modName base expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName modName) || (target.mbMod == Nothing && currentMod == String.replaceAll (Pattern ".") (Replacement "_") modName))
      && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false
namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false
isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr
isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr
isOrderingCtor :: String -> TcoExpr -> Boolean
isOrderingCtor ctorName expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Ordering")) _) _ _ (Ident name) [] -> name == ctorName
  _ -> named "Data.Ordering" ctorName expr
isOrderingTagCheck :: String -> Level -> TcoExpr -> Boolean
isOrderingTagCheck tagName targetLvl expr = case unwrapTcoExpr expr of
  PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName "Data.Ordering")) (Ident name))) scrut) ->
    name == tagName && isLocalLevel targetLvl scrut
  _ -> false
isTupleFieldAccess :: Int -> Level -> TcoExpr -> Boolean
isTupleFieldAccess fieldIdx targetLvl expr = case unwrapTcoExpr expr of
  Accessor base (GetCtorField (Qualified (Just (ModuleName "Data.Tuple")) _) _ _ (Ident "Tuple") _ idx) ->
    idx == fieldIdx && isLocalLevel targetLvl base
  _ -> false
-- Unwrap identity Ordering case wrappers emitted by inlined Ord combinators,
-- such as `let c = cmp in case c of EQ -> EQ; _ -> c` or `LT -> LT; GT -> GT; _ -> EQ`.
unwrapIdentityOrderingCase :: TcoExpr -> TcoExpr
unwrapIdentityOrderingCase expr = case unwrapTcoExpr expr of
  Let _ vLvl scrut rest | isIdentityOrderingBranch vLvl rest ->
    unwrapIdentityOrderingCase scrut
  _ -> expr
  where
  matchIdentityArm vLvl (Pair cond body) =
    if isOrderingTagCheck "LT" vLvl cond && isOrderingCtor "LT" body then Just "LT"
    else if isOrderingTagCheck "EQ" vLvl cond && isOrderingCtor "EQ" body then Just "EQ"
    else if isOrderingTagCheck "GT" vLvl cond && isOrderingCtor "GT" body then Just "GT"
    else Nothing

  remainingTag a b
    | (a == "LT" && b == "EQ") || (a == "EQ" && b == "LT") = Just "GT"
    | (a == "LT" && b == "GT") || (a == "GT" && b == "LT") = Just "EQ"
    | (a == "EQ" && b == "GT") || (a == "GT" && b == "EQ") = Just "LT"
    | otherwise = Nothing

  isIdentityOrderingBranch vLvl body = case unwrapTcoExpr body of
    Branch branches fallback -> case NEA.toArray branches of
      [ b1 ] -> case matchIdentityArm vLvl b1 of
        Just _ -> isLocalLevel vLvl fallback
        Nothing -> false
      [ b1, b2 ] -> case matchIdentityArm vLvl b1, matchIdentityArm vLvl b2 of
        Just t1, Just t2 | t1 /= t2 ->
          isLocalLevel vLvl fallback
            || case remainingTag t1 t2 of
              Just t3 -> isOrderingCtor t3 fallback
              Nothing -> false
        _, _ -> false
      [ b1, b2, b3 ] -> case matchIdentityArm vLvl b1, matchIdentityArm vLvl b2, matchIdentityArm vLvl b3 of
        Just t1, Just t2, Just t3 -> t1 /= t2 && t1 /= t3 && t2 /= t3
        _, _, _ -> false
      _ -> false
    _ -> false
matchScalarOrdCompareOn :: KeyOrd -> Int -> Level -> Level -> TcoExpr -> Boolean
matchScalarOrdCompareOn expectedKind fieldIdx xLvl yLvl expr =
  let
    Tuple fn spine = collectGoSpine (unwrapIdentityOrderingCase expr)
    args = getGoSpineArgs spine
    checkPair a b = isTupleFieldAccess fieldIdx xLvl a && isTupleFieldAccess fieldIdx yLvl b
    implName = case expectedKind of
      OrdInt -> "ordIntImpl"
      OrdString -> "ordStringImpl"
      _ -> ""
    dictName = case expectedKind of
      OrdInt -> "ordInt"
      OrdString -> "ordString"
      _ -> ""
  in case unwrapTcoExpr fn, args of
    _, [ ltArg, eqArg, gtArg, a, b ]
      | named "Data.Ord" implName fn && isOrderingCtor "LT" ltArg && isOrderingCtor "EQ" eqArg && isOrderingCtor "GT" gtArg ->
          checkPair a b
    Accessor dict (GetProp "compare"), [ a, b ]
      | named "Data.Ord" dictName dict -> checkPair a b
    _, [ dict, a, b ]
      | named "Data.Ord" "compare" fn && named "Data.Ord" dictName dict -> checkPair a b
    _, _ -> false
isInlineOrdTupleIntStr :: TcoExpr -> Boolean
isInlineOrdTupleIntStr expr = case extractInlineOrdCompare expr of
  Just { lets, xParam: Tuple _ xLvl, yParam: Tuple _ yLvl, body }
    | Array.null lets -> matchTupleIntStrBody xLvl yLvl body
  _ -> false
isInlineOrdTupleIntInt :: TcoExpr -> Boolean
isInlineOrdTupleIntInt expr = case extractInlineOrdCompare expr of
  Just { lets, xParam: Tuple _ xLvl, yParam: Tuple _ yLvl, body }
    | Array.null lets -> matchTupleIntIntBody xLvl yLvl body
  _ -> false
matchTupleIntIntBody :: Level -> Level -> TcoExpr -> Boolean
matchTupleIntIntBody xLvl yLvl body = case unwrapTcoExpr (unwrapIdentityOrderingCase body) of
  Let _ vLvl cmp0 rest | matchScalarOrdCompareOn OrdInt 0 xLvl yLvl cmp0 ->
    case unwrapTcoExpr rest of
      Branch branches fallback -> case NEA.toArray branches of
        [ Pair c1 t1, Pair c2 t2 ] ->
          ((isOrderingTagCheck "LT" vLvl c1 && isOrderingCtor "LT" t1 && isOrderingTagCheck "GT" vLvl c2 && isOrderingCtor "GT" t2)
            || (isOrderingTagCheck "GT" vLvl c1 && isOrderingCtor "GT" t1 && isOrderingTagCheck "LT" vLvl c2 && isOrderingCtor "LT" t2))
            && matchScalarOrdCompareOn OrdInt 1 xLvl yLvl fallback
        [ Pair c1 t1 ] ->
          isOrderingTagCheck "EQ" vLvl c1
            && matchScalarOrdCompareOn OrdInt 1 xLvl yLvl t1
            && isLocalLevel vLvl fallback
        _ -> false
      _ -> false
  _ -> false
matchTupleIntStrBody :: Level -> Level -> TcoExpr -> Boolean
matchTupleIntStrBody xLvl yLvl body = case unwrapTcoExpr (unwrapIdentityOrderingCase body) of
  Let _ vLvl cmp0 rest | matchScalarOrdCompareOn OrdInt 0 xLvl yLvl cmp0 ->
    case unwrapTcoExpr rest of
      Branch branches fallback -> case NEA.toArray branches of
        [ Pair c1 t1, Pair c2 t2 ] ->
          ((isOrderingTagCheck "LT" vLvl c1 && isOrderingCtor "LT" t1 && isOrderingTagCheck "GT" vLvl c2 && isOrderingCtor "GT" t2)
            || (isOrderingTagCheck "GT" vLvl c1 && isOrderingCtor "GT" t1 && isOrderingTagCheck "LT" vLvl c2 && isOrderingCtor "LT" t2))
            && matchScalarOrdCompareOn OrdString 1 xLvl yLvl fallback
        [ Pair c1 t1 ] ->
          isOrderingTagCheck "EQ" vLvl c1
            && matchScalarOrdCompareOn OrdString 1 xLvl yLvl t1
            && isLocalLevel vLvl fallback
        _ -> false
      _ -> false
  _ -> false
matchDirectScalarOrd :: KeyOrd -> Level -> Level -> TcoExpr -> Boolean
matchDirectScalarOrd expectedKind xLvl yLvl expr =
  let
    Tuple fn spine = collectGoSpine (unwrapIdentityOrderingCase expr)
    args = getGoSpineArgs spine
    checkPair a b = isLocalLevel xLvl a && isLocalLevel yLvl b
    implName = case expectedKind of
      OrdInt -> "ordIntImpl"
      OrdString -> "ordStringImpl"
      _ -> ""
    dictName = case expectedKind of
      OrdInt -> "ordInt"
      OrdString -> "ordString"
      _ -> ""
  in case unwrapTcoExpr fn, args of
    _, [ ltArg, eqArg, gtArg, a, b ]
      | named "Data.Ord" implName fn && isOrderingCtor "LT" ltArg && isOrderingCtor "EQ" eqArg && isOrderingCtor "GT" gtArg ->
          checkPair a b
    Accessor dict (GetProp "compare"), [ a, b ]
      | named "Data.Ord" dictName dict -> checkPair a b
    _, [ dict, a, b ]
      | named "Data.Ord" "compare" fn && named "Data.Ord" dictName dict -> checkPair a b
    _, _ -> false
-- Recognize inlined `Data.Map.Internal.compareInt ordDict`:
--   \a b -> let v = <canonical Ord compare a b> in case v of LT -> -1 | EQ -> 0 | GT -> 1
extractInlineCompareIntKind :: TcoExpr -> Maybe KeyOrd
extractInlineCompareIntKind expr = case unwrapTcoExpr expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ Tuple _ xLvl, Tuple _ yLvl ] -> case unwrapTcoExpr grouped.body of
        Let _ vLvl cmpExpr rest | isCanonicalOrderingToInt vLvl rest ->
          if matchDirectScalarOrd OrdInt xLvl yLvl cmpExpr then Just OrdInt
          else if matchDirectScalarOrd OrdString xLvl yLvl cmpExpr then Just OrdString
          else if matchTupleIntStrBody xLvl yLvl cmpExpr then Just OrdTupleIntStr
          else if matchTupleIntIntBody xLvl yLvl cmpExpr then Just OrdTupleIntInt
          else Nothing
        _ -> Nothing
      _ -> Nothing
  _ -> Nothing
  where
  isIntLit n e = case unwrapTcoExpr e of
    Lit (LitInt k) -> k == n
    _ -> false
  isCanonicalOrderingToInt vLvl rest = case unwrapTcoExpr rest of
    Branch branches fallback ->
      let
        arr = NEA.toArray branches
        matchTagBranch expectedTag expectedInt (Pair c b) =
          isOrderingTagCheck expectedTag vLvl c && isIntLit expectedInt b
      in case arr of
        [ b1, b2 ] ->
          (matchTagBranch "LT" (-1) b1 && matchTagBranch "EQ" 0 b2 && isIntLit 1 fallback)
            || (matchTagBranch "LT" (-1) b1 && matchTagBranch "GT" 1 b2 && isIntLit 0 fallback)
            || (matchTagBranch "EQ" 0 b1 && matchTagBranch "LT" (-1) b2 && isIntLit 1 fallback)
            || (matchTagBranch "EQ" 0 b1 && matchTagBranch "GT" 1 b2 && isIntLit (-1) fallback)
            || (matchTagBranch "GT" 1 b1 && matchTagBranch "LT" (-1) b2 && isIntLit 0 fallback)
            || (matchTagBranch "GT" 1 b1 && matchTagBranch "EQ" 0 b2 && isIntLit (-1) fallback)
        [ b1, b2, b3 ] ->
          let has tag n = Array.any (matchTagBranch tag n) [ b1, b2, b3 ]
          in has "LT" (-1) && has "EQ" 0 && has "GT" 1
        _ -> false
    _ -> false
isCurrentModuleTarget :: String -> Maybe ModuleName -> Boolean
isCurrentModuleTarget modNameStr = case _ of
  Nothing -> true
  Just (ModuleName mn) -> String.replaceAll (Pattern ".") (Replacement "_") mn == modNameStr
extractOrdKindWith :: String -> Map.Map String KeyOrd -> TcoExpr -> Maybe KeyOrd
extractOrdKindWith modNameStr localOrdKinds expr
  | named "Data.Ord" "ordInt" expr = Just OrdInt
  | named "Data.Ord" "ordString" expr = Just OrdString
  | named "Data.Ord" "ordNumber" expr = Just OrdNumber
  | isInlineOrdTupleIntStr expr = Just OrdTupleIntStr
  | isInlineOrdTupleIntInt expr = Just OrdTupleIntInt
  | Just kind <- extractInlineCompareIntKind expr = Just kind
  | Just target <- qualifiedTarget expr
  , isCurrentModuleTarget modNameStr target.mbMod
  , Just kind <- Map.lookup target.name localOrdKinds = Just kind
  | otherwise = case collectGoSpine expr of
      Tuple fn spine ->
        let args = getGoSpineArgs spine
        in case args of
          [ ordDict ] | namedPrefixIn "Data_Map_Internal" "Data.Map.Internal" "compareInt" fn -> extractOrdKindWith modNameStr localOrdKinds ordDict
          [ ordA, ordB ] | namedPrefix "Data.Tuple" "ordTuple" fn ->
            case extractOrdKindWith modNameStr localOrdKinds ordA, extractOrdKindWith modNameStr localOrdKinds ordB of
              Just OrdInt, Just OrdString -> Just OrdTupleIntStr
              Just OrdInt, Just OrdInt -> Just OrdTupleIntInt
              _, _ -> Nothing
          _ -> Nothing
extractOrdKindIn :: ExprContext -> TcoExpr -> Maybe KeyOrd
extractOrdKindIn context = extractOrdKindWith context.modNameStr context.localOrdKinds
extractOrdKind :: TcoExpr -> Maybe KeyOrd
extractOrdKind = extractOrdKindWith "" Map.empty
analyzeLocalOrdKinds :: String -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) } -> Map.Map String KeyOrd
analyzeLocalOrdKinds modNameStr = Foldable.foldl
  (\acc group ->
    if group.recursive then acc
    else Foldable.foldl
      (\m (Tuple (Ident rawName) expr) -> case extractOrdKindWith modNameStr m expr of
        Just kind -> Map.insert rawName kind m
        Nothing -> m)
      acc
      group.bindings)
  Map.empty
emitTupleISExtractFunc :: GoExpr
emitTupleISExtractFunc =
  let
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    k0Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 0 false
    k1Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 1 false
  in
    GoFuncBlock [ Tuple "_v" TypeValue ]
      [ GoAssign "_k0" (GoSelector k0Acc "IntVal")
      , GoAssign "_k1" (GoCall (GoSelector k1Acc "StrVal") [])
      , GoReturn (rawGo "_k0, _k1")
      ] (TypeResults [ TypeInt64, TypeString ])
unpackTupleISKey :: ExprContext -> GoExpr -> GoType -> { k0 :: GoExpr, k1 :: GoExpr, kBox :: GoExpr }
unpackTupleISKey { codegenStateRef, modNameStr } kExpr kTy = case kTy of
  TypeStructPointer ptr
    | ptr.structName == "Constructor_Data_Tuple_Tuple"
    , [ TypeInt64, TypeString ] <- ptr.typeArgs ->
        { k0: GoSelector kExpr "V0"
        , k1: GoSelector kExpr "V1"
        , kBox: boxGoExpr codegenStateRef modNameStr kExpr kTy
        }
  _ ->
    let
      tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
      kBox = boxGoExpr codegenStateRef modNameStr kExpr kTy
      k0Acc = GoConstructorAccess kBox tupleSym [ TypeValue, TypeValue ] 0 false
      k1Acc = GoConstructorAccess kBox tupleSym [ TypeValue, TypeValue ] 1 false
    in
      { k0: GoSelector k0Acc "IntVal"
      , k1: GoCall (GoSelector k1Acc "StrVal") []
      , kBox
      }
emitTupleIIExtractFunc :: GoExpr
emitTupleIIExtractFunc =
  let
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    k0Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 0 false
    k1Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 1 false
  in
    GoFuncBlock [ Tuple "_v" TypeValue ]
      [ GoAssign "_k0" (GoSelector k0Acc "IntVal")
      , GoAssign "_k1" (GoSelector k1Acc "IntVal")
      , GoReturn (rawGo "_k0, _k1")
      ] (TypeResults [ TypeInt64, TypeInt64 ])
emitTupleIIBoxFunc :: GoExpr
emitTupleIIBoxFunc =
  let
    tupleTag = hashString "Data_Data_Tuple_Tuple"
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    ctor = GoConstructor tupleTag tupleSym [ TypeValue, TypeValue ]
      [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_a" ]
      , GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_b" ]
      ]
  in
    GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64 ]
      [ GoReturn (GoBoxStructPointer tupleTag ctor) ]
      TypeValue
type TypedMapValSpec =
  { goType :: GoType
  , boxFn :: GoExpr
  , unboxFn :: GoExpr
  }
isScalarMapValType :: GoType -> Boolean
isScalarMapValType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  TypeUint32 -> true
  _ -> false
emitTupleStructBoxFunc :: ExprContext -> GoType -> GoType -> GoExpr
emitTupleStructBoxFunc { codegenStateRef, modNameStr } t0 t1 =
  let
    tupleTag = hashString "Data_Data_Tuple_Tuple"
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    structTy = TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ]
    ctor = GoConstructor tupleTag tupleSym [ TypeValue, TypeValue ]
      [ boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V0") t0
      , boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V1") t1
      ]
  in
    GoFuncBlock [ Tuple "_p" structTy ]
      [ GoReturn (GoBoxStructPointer tupleTag ctor) ]
      TypeValue
emitTupleStructUnboxFunc :: ExprContext -> GoType -> GoType -> GoExpr
emitTupleStructUnboxFunc { codegenStateRef, modNameStr } t0 t1 =
  let
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    structTy = TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ]
    v0Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 0 false
    v1Acc = GoConstructorAccess (GoVar "_v") tupleSym [ TypeValue, TypeValue ] 1 false
  in
    GoFuncBlock [ Tuple "_v" TypeValue ]
      [ GoAssign "_a" (coerceGoExpr codegenStateRef modNameStr v0Acc TypeValue t0)
      , GoAssign "_b" (coerceGoExpr codegenStateRef modNameStr v1Acc TypeValue t1)
      , GoReturn (GoStructValue "Data.Tuple.Tuple" [ t0, t1 ] [ GoVar "_a", GoVar "_b" ])
      ]
      structTy
typedMapValSpecForGoType :: ExprContext -> GoType -> Maybe TypedMapValSpec
typedMapValSpecForGoType context@{ codegenStateRef, modNameStr } = case _ of
  ty@(TypeRecord fields) | canBoxTypedRecord fields ->
    Just
      { goType: ty
      , boxFn: registerRecordBoxer codegenStateRef modNameStr fields
      , unboxFn: registerRecordUnboxer codegenStateRef modNameStr fields
      }
  ty@(TypeNativeArray (TypeRecord fields)) | canBoxTypedRecord fields ->
    Just
      { goType: ty
      , boxFn: GoFuncBlock [ Tuple "_s" ty ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ GoVar "_s", registerRecordBoxer codegenStateRef modNameStr fields ]) ]
          TypeValue
      , unboxFn: GoFuncBlock [ Tuple "_v" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowTypedSlice") [ GoVar "_v", registerRecordUnboxer codegenStateRef modNameStr fields ]) ]
          ty
      }
  ty@(TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ])
    | Map.member "Data_Tuple.Tuple" context.metadata.ctorTypes
    , isScalarMapValType t0 && isScalarMapValType t1 ->
      Just
        { goType: ty
        , boxFn: emitTupleStructBoxFunc context t0 t1
        , unboxFn: emitTupleStructUnboxFunc context t0 t1
        }
  _ -> Nothing
typedMapValSpecForExprType :: ExprContext -> ExprType -> Maybe TypedMapValSpec
typedMapValSpecForExprType context@{ metadata, modNameStr } valExprTy =
  let
    toGo = goTypeOf metadata modNameStr
  in
    case appliedAdt valExprTy of
      Just { fullName: "Data.Tuple.Tuple", args: [ aTy, bTy ] }
        | Map.member "Data_Tuple.Tuple" metadata.ctorTypes ->
            let
              t0 = toGo aTy
              t1 = toGo bTy
            in
              if isScalarMapValType t0 && isScalarMapValType t1 then
                typedMapValSpecForGoType context (TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ])
              else Nothing
      _ ->
        typedMapValSpecForGoType context (toGo valExprTy)
typedMapValSpec :: ExprContext -> TcoExpr -> Maybe TypedMapValSpec
typedMapValSpec context mapArg = do
  adt <- appliedAdt (getExprType mapArg)
  guard (adt.fullName == "Data.Map.Internal.Map")
  valExprTy <- Array.index adt.args 1
  typedMapValSpecForExprType context valExprTy
extractInlineTupleII :: TcoExpr -> Maybe (Tuple TcoExpr TcoExpr)
extractInlineTupleII expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Tuple")) _) _ _ (Ident "Tuple") [ Tuple _ a, Tuple _ b ] ->
    Just (Tuple a b)
  _ -> Nothing
unpackTupleIIKey :: ExprContext -> GoExpr -> GoType -> { k0 :: GoExpr, k1 :: GoExpr, kBox :: GoExpr }
unpackTupleIIKey { codegenStateRef, modNameStr } kExpr kTy = case kTy of
  TypeStructPointer ptr
    | ptr.structName == "Constructor_Data_Tuple_Tuple"
    , [ TypeInt64, TypeInt64 ] <- ptr.typeArgs ->
        { k0: GoSelector kExpr "V0"
        , k1: GoSelector kExpr "V1"
        , kBox: boxGoExpr codegenStateRef modNameStr kExpr kTy
        }
  _ ->
    let
      tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
      kBox = boxGoExpr codegenStateRef modNameStr kExpr kTy
      k0Acc = GoConstructorAccess kBox tupleSym [ TypeValue, TypeValue ] 0 false
      k1Acc = GoConstructorAccess kBox tupleSym [ TypeValue, TypeValue ] 1 false
    in
      { k0: GoSelector k0Acc "IntVal"
      , k1: GoSelector k1Acc "IntVal"
      , kBox
      }
extractCompareIntDict :: String -> TcoExpr -> Maybe TcoExpr
extractCompareIntDict currentMod expr = case collectGoSpine expr of
  Tuple fn spine -> case getGoSpineArgs spine of
    [ ordDict ] | namedPrefixIn currentMod "Data.Map.Internal" "compareInt" fn -> Just ordDict
    _ -> Nothing
orderingLtHash :: String
orderingLtHash = hashString "Data_Data_Ordering_LT"
orderingEqHash :: String
orderingEqHash = hashString "Data_Data_Ordering_EQ"
ordCmpClosure :: String
ordCmpClosure =
  "func(_a, _b gopurs_runtime.Value) int { switch uint32(gopurs_runtime.Apply2(_cmpFn, _a, _b).IntVal) { case "
    <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 } }"
usesLevel :: Level -> TcoExpr -> Boolean
usesLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  syntax -> Syn.anySyntaxChild (usesLevel target) syntax
-- Extract an inline Ord dictionary's `compare` lambda directly (stripping
-- unused outer lets such as Eq superclass dictionaries) so Map/Set operations
-- avoid allocating Ord$Dict/Eq$Dict/Rebox and calling RecordGet + Apply2.
extractInlineOrdCompare
  :: TcoExpr
  -> Maybe
       { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
       , xParam :: Tuple (Maybe Ident) Level
       , yParam :: Tuple (Maybe Ident) Level
       , body :: TcoExpr
       }
extractInlineOrdCompare = go []
  where
  go acc expr = case unwrapTcoExpr expr of
    Let ident lvl val rest -> go (Array.snoc acc { ident, lvl, val }) rest
    CtorSaturated (Qualified (Just (ModuleName "Data.Ord")) _) _ _ _ fields -> case fields of
      [ _, Tuple _ cmp ] -> fromCmp acc cmp
      [ Tuple _ rec ] -> fromRec acc rec
      _ -> Nothing
    Lit (LitRecord props) -> fromProps acc props
    _ -> Nothing
  fromRec acc rec = case unwrapTcoExpr rec of
    Lit (LitRecord props) -> fromProps acc props
    _ -> Nothing
  fromProps acc props = do
    Prop _ cmp <- Array.find (\(Prop k _) -> k == "compare") props
    fromCmp acc cmp
  fromCmp acc cmp = case unwrapTcoExpr cmp of
    Abs p b ->
      let grouped = collectCurriedAbs p b
      in case NEA.toArray grouped.args of
        [ xP, yP ] ->
          -- Keep only lets actually referenced by the compare body (transitively).
          let
            usedLets = Array.foldr
              (\item st ->
                if Foldable.any (usesLevel item.lvl) st.roots then
                  { kept: Array.cons item st.kept, roots: Array.cons item.val st.roots }
                else st)
              { kept: [], roots: [ grouped.body ] }
              acc
          in Just { lets: usedLets.kept, xParam: xP, yParam: yP, body: grouped.body }
        _ -> Nothing
    _ -> Nothing
-- Emit a native Go `func(Value, Value) int` comparator from an Ord dictionary
-- (or compareInt closure). Inlines literal Ord$Dict.compare directly when visible;
-- otherwise extracts `RecordGet(dict, "compare")` once.
emitOrdCmpFunc
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe TcoExpr
  -> TcoExpr
  -> { stmts :: StmtTree, cmpExpr :: GoExpr, nextId :: Int }
emitOrdCmpFunc translate context@{ codegenStateRef, modNameStr } nextId mbDict cmpArg =
  case mbDict >>= extractInlineOrdCompare of
    Just info ->
      let
        suffix = show nextId
        aVar = "ordCmp_a_" <> suffix
        bVar = "ordCmp_b_" <> suffix
        Tuple mbX xLvl = info.xParam
        Tuple mbY yLvl = info.yParam
        letAcc = Foldable.foldl
          (\st item ->
            let
              rl = translate (childContext st.ctx Nothing) st.nid item.val
              vName = localId item.ident item.lvl <> "_oc_" <> show rl.nextId
              b2 = Map.insert (localId item.ident item.lvl) { name: vName, goType: rl.exprType } st.ctx.bound
            in
              { ctx: st.ctx { bound = b2 }
              , stmts: st.stmts <> rl.stmts <> StmtLeaf (GoAssign vName rl.expr) <> StmtLeaf (GoMutate "_" (GoVar vName))
              , nid: rl.nextId + 1
              })
          { ctx: context, stmts: StmtEmpty, nid: nextId + 1 }
          info.lets
        bodyBound = Map.insert (localId mbY yLvl) { name: bVar, goType: TypeValue }
          (Map.insert (localId mbX xLvl) { name: aVar, goType: TypeValue } letAcc.ctx.bound)
        bodyCtx = (childContext (letAcc.ctx { bound = bodyBound }) Nothing) { mbExpectedGoType = Just TypeUint32 }
        rBody = translate bodyCtx letAcc.nid info.body
        tagVar = "ordCmp_tag_" <> suffix
        tagExpr = case rBody.exprType of
          TypeUint32 -> rBody.expr
          _ -> GoCall (GoVar "uint32") [ GoSelector (boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType) "IntVal" ]
        cmpBody = flattenStmts rBody.stmts
          <> [ GoAssign tagVar tagExpr
             , rawGo ("switch " <> tagVar <> " { case " <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 }")
             ]
      in
        { stmts: letAcc.stmts
        , cmpExpr: GoFuncBlock [ Tuple aVar TypeValue, Tuple bVar TypeValue ] cmpBody (TypeInterface "int")
        , nextId: rBody.nextId
        }
    Nothing ->
      let
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      in case mbDict of
        Just dictArg ->
          let
            rc = translate boxedCtx nextId dictArg
            cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
            fnVar = "ordCmp_fn_" <> show rc.nextId
            closure = GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
              [ rawGo ("switch uint32(gopurs_runtime.Apply2(" <> fnVar <> ", _a, _b).IntVal) { case " <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 }") ]
              (TypeInterface "int")
          in
            { stmts: rc.stmts
                <> StmtLeaf (GoAssign fnVar (GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ cBox, GoString "compare" ]))
                <> StmtLeaf (GoMutate "_" (GoVar fnVar))
            , cmpExpr: closure
            , nextId: rc.nextId + 1
            }
        Nothing ->
          let
            rc = translate (childContext context Nothing) nextId cmpArg
            cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
            fnVar = "ordCmp_i_" <> show rc.nextId
            closure = GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
              [ rawGo ("return int(gopurs_runtime.Apply2(" <> fnVar <> ", _a, _b).IntVal)") ]
              (TypeInterface "int")
          in
            { stmts: rc.stmts
                <> StmtLeaf (GoAssign fnVar cBox)
                <> StmtLeaf (GoMutate "_" (GoVar fnVar))
            , cmpExpr: closure
            , nextId: rc.nextId + 1
            }
isLocalLevel :: Level -> TcoExpr -> Boolean
isLocalLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  _ -> false

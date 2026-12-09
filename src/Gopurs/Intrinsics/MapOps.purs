module Gopurs.Intrinsics.MapOps
  ( module KeyOrdExport
  , emit
  , emitUncurried
  , emitLetSetFromFoldable
  , analyzeLocalOrdKinds
  , analyzeLocalInsertWithOrd
  , fromFoldableWithWorker
  , findMinMaxWorker
  , toUnfoldableWorker
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, extractUncurriedAbs, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Codegen.ExprContext (KeyOrd(..)) as KeyOrdExport
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo, sanitizeName, structTypeName)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, coerceGoExpr, registerRecordBoxer, registerRecordUnboxer)
import Gopurs.Ast.GoTypes (appliedAdt, exprTypeToGoType)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendOperator(Op1, Op2), BackendOperator1(OpIsTag), BackendOperator2(OpIntOrd, OpStringOrd), BackendOperatorOrd(OpEq), BackendSyntax(..), Level, Pair(..))

isPureAdtMap :: ExprContext -> Boolean
isPureAdtMap context =
  Map.member "Data_Map_Internal.Node" context.metadata.ctorTypes
    || Map.member "Data_Map_Internal.Leaf" context.metadata.ctorTypes

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args
  | isPureAdtMap context = Nothing
  | otherwise =
      case emitLookup translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitMember translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitInsert translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitInsertWith translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitDelete translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitAlter translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitFromFoldableWith translate context nextId fn args of
                    Just r -> Just r
                    Nothing -> case emitSetOp translate context nextId fn args of
                      Just r -> Just r
                      Nothing -> case emitFilterWithKey translate context nextId fn args of
                        Just r -> Just r
                        Nothing -> case emitMapValues translate context nextId fn args of
                          Just r -> Just r
                          Nothing -> case emitSingleton translate context nextId fn args of
                            Just r -> Just r
                            Nothing -> case emitSize translate context nextId fn args of
                              Just r -> Just r
                              Nothing -> case emitIsEmpty translate context nextId fn args of
                                Just r -> Just r
                                Nothing -> case emitEq translate context nextId fn args of
                                  Just r -> Just r
                                  Nothing -> case emitFoldl translate context nextId fn args of
                                    Just r -> Just r
                                    Nothing -> case emitFromFoldableCurried translate context nextId fn args of
                                      Just r -> Just r
                                      Nothing -> emitArrayFoldBatch translate context nextId fn args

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

matchScalarOrdCompareOn :: KeyOrd -> Int -> Level -> Level -> TcoExpr -> Boolean
matchScalarOrdCompareOn expectedKind fieldIdx xLvl yLvl expr =
  let
    Tuple fn spine = collectGoSpine expr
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
matchTupleIntIntBody xLvl yLvl body = case unwrapTcoExpr body of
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
matchTupleIntStrBody xLvl yLvl body = case unwrapTcoExpr body of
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
    Tuple fn spine = collectGoSpine expr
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
    toGo = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr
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
  syntax -> Foldable.any (usesLevel target) syntax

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

-- ---- 1. Data.Map.Internal.lookupImpl / lookup ----

emitLookup :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLookup translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ justArg, nothingArg, cmpArg, k, m ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          case extractOrdKindIn context cmpArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ justArg, nothingArg, cmpArg ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          Just (emitPartialLookup (extractOrdKindIn context cmpArg) (extractCompareIntDict modNameStr cmpArg) cmpArg)
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "lookup" fn ->
          case extractOrdKindIn context ordArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
  emitPartialLookup mbKind mbDict cmpArg = case mbKind of
    Just kind | kind /= OrdTupleIntStr && kind /= OrdTupleIntInt ->
      let
        helperName = case kind of
          OrdInt -> "OrdMapLookupInt"
          OrdString -> "OrdMapLookupStr"
          _ -> "OrdMapLookupNum"
        keyRead = case kind of
          OrdInt -> "_k.IntVal"
          OrdString -> "_k.StrVal()"
          _ -> "_k.FloatVal()"
        bodyStmts =
          [ rawGo ("_v, _ok := gopurs_runtime." <> helperName <> "(" <> keyRead <> ", _m)")
          , GoIfElse (GoVar "_ok")
              [ GoReturn (rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v})}")) ]
              [ GoReturn (rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> "}")) ]
          ]
      in
        { stmts: StmtEmpty
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
            [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ] bodyStmts TypeValue ]
        , exprType: TypeValue
        , nextId
        }
    _ ->
      let
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        rc = case mbDict of
          Just dictArg -> translate boxedCtx nextId dictArg
          Nothing -> translate (childContext context Nothing) nextId cmpArg
        cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
        justRet = rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v})}")
        nothingRet = rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> "}")
        closureExpr = case mbDict of
          Just _ ->
            GoCall (GoFuncBlock [ Tuple "_dict" TypeValue ]
              [ rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
              , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
                  [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
                      [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
                      , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn nothingRet ] []
                      , rawGo ("_v, _ok := _om.LookupCmp(_k, " <> ordCmpClosure <> ")")
                      , GoIfElse (GoVar "_ok") [ GoReturn justRet ] [ GoReturn nothingRet ]
                      ] TypeValue ])
              ] TypeValue) [ cBox ]
          Nothing ->
            GoCall (GoFuncBlock [ Tuple "_cmp" TypeValue ]
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
                  [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
                      [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
                      , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn nothingRet ] []
                      , rawGo "_v, _ok := _om.LookupCmp(_k, func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_cmp, _a, _b).IntVal) })"
                      , GoIfElse (GoVar "_ok") [ GoReturn justRet ] [ GoReturn nothingRet ]
                      ] TypeValue ])
              ] TypeValue) [ cBox ]
      in
        { stmts: rc.stmts
        , expr: closureExpr
        , exprType: TypeValue
        , nextId: rc.nextId
        }
  emitTypedLookup kind keyArg mapArg =
    let
      mbValSpec = typedMapValSpec context mapArg
    in case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rm = translate (childContext context Nothing) rb.nextId mapArg
          aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let
              typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
              lookupCall = GoCall (GoFuncBlock [ Tuple "_k0" TypeInt64, Tuple "_k1" TypeInt64, Tuple "_m" TypeValue ]
                [ GoAssign "_ext" emitTupleIIExtractFunc
                , GoAssign "_unbox" spec.unboxFn
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] typedMaybeTy) [ aInt, bInt, mBox ]
            in
              { stmts: ra.stmts <> rb.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: typedMaybeTy
              , nextId: rm.nextId
              }
          Nothing ->
            let
              lookupCall = GoCall (GoFuncBlock [ Tuple "_k0" TypeInt64, Tuple "_k1" TypeInt64, Tuple "_m" TypeValue ]
                [ GoAssign "_ext" emitTupleIIExtractFunc
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] maybeStructTy) [ aInt, bInt, mBox ]
            in
              { stmts: ra.stmts <> rb.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: maybeStructTy
              , nextId: rm.nextId
              }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapLkTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let
              typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
              lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
                [ GoAssign "_k0" unpacked.k0
                , GoAssign "_k1" unpacked.k1
                , GoAssign "_ext" emitTupleIIExtractFunc
                , GoAssign "_unbox" spec.unboxFn
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] typedMaybeTy) [ rk.expr, mBox ]
            in
              { stmts: rk.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: typedMaybeTy
              , nextId: rm.nextId + 1
              }
          Nothing ->
            let
              lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
                [ GoAssign "_k0" unpacked.k0
                , GoAssign "_k1" unpacked.k1
                , GoAssign "_ext" emitTupleIIExtractFunc
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] maybeStructTy) [ rk.expr, mBox ]
            in
              { stmts: rk.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: maybeStructTy
              , nextId: rm.nextId + 1
              }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapLkT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoAssign "_k0" unpacked.k0
          , GoAssign "_k1" unpacked.k1
          , GoAssign "_ext" emitTupleISExtractFunc
          , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntStr(_k0, _k1, _m, _ext)"
          , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ] maybeStructTy) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: lookupCall
        , exprType: maybeStructTy
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapLookupInt"
          OrdString -> "OrdMapLookupStr"
          _ -> "OrdMapLookupNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in case kind, mbValSpec of
        OrdInt, Just spec ->
          let
            typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" TypeInt64, Tuple "_m" TypeValue ]
              [ GoAssign "_unbox" spec.unboxFn
              , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)"
              , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
              ] typedMaybeTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: typedMaybeTy
            , nextId: rm.nextId
            }
        OrdString, Just spec ->
          let
            typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" TypeString, Tuple "_m" TypeValue ]
              [ GoAssign "_unbox" spec.unboxFn
              , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupStrTyped(_k, _m, _unbox)"
              , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
              ] typedMaybeTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: typedMaybeTy
            , nextId: rm.nextId
            }
        _, _ ->
          let
            lookupStmts = case kind of
              OrdInt ->
                [ rawGo "_v, _ok, _done := gopurs_runtime.OrdMapLookupIntFast(_k, _m)"
                , rawGo "if !_done { _v, _ok = gopurs_runtime.OrdMapLookupInt(_k, _m) }"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ]
              _ ->
                [ rawGo ("_v, _ok := gopurs_runtime." <> helperName <> "(_k, _m)")
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" keyGoTy, Tuple "_m" TypeValue ] lookupStmts maybeStructTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: maybeStructTy
            , nextId: rm.nextId
            }
  emitCustomCmpLookup mbDict cmpArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      lookupCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0")
            [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]) ] []
        , rawGo "_v, _ok := _om.LookupCmp(_k, _cmp)"
        , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ] maybeStructTy) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: lookupCall
      , exprType: maybeStructTy
      , nextId: rm.nextId
      }

-- ---- 1b. Data.Map.Internal.member / Data.Set.member ----

emitMember :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMember translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "member" fn || namedPrefixIn modNameStr "Data.Set" "member" fn ->
          case extractOrdKindIn context ordArg of
            Just kind -> Just (emitTypedMember kind k m)
            Nothing -> Just (emitCustomCmpMember ordArg k m)
    _ -> Nothing
  where
  emitTypedMember kind keyArg mapArg = case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rm = translate (childContext context Nothing) rb.nextId mapArg
          aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in
          { stmts: ra.stmts <> rb.stmts <> rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntInt") [ aInt, bInt, mBox, emitTupleIIExtractFunc ]
          , exprType: TypeBool
          , nextId: rm.nextId
          }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapMemTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
            [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntInt") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleIIExtractFunc ])
            ] TypeBool) [ rk.expr, mBox ]
        in
          { stmts: rk.stmts <> rm.stmts
          , expr: call
          , exprType: TypeBool
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapMemT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntStr") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleISExtractFunc ])
          ] TypeBool) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeBool
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapMemberInt"
          OrdString -> "OrdMapMemberStr"
          _ -> "OrdMapMemberNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, mBox ]
        , exprType: TypeBool
        , nextId: rm.nextId
        }
  emitCustomCmpMember ordArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId (Just ordArg) ordArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      memberCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "false") ] []
        , rawGo "_, _ok := _om.LookupCmp(_k, _cmp)"
        , GoReturn (GoVar "_ok")
        ] TypeBool) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: memberCall
      , exprType: TypeBool
      , nextId: rm.nextId
      }

-- ---- 2. Data.Map.Internal.insertImpl / insert ----

emitInsert :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInsert translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, v, m ] | namedIn modNameStr "Data.Map.Internal" "insertImpl" fn ->
      case extractOrdKindIn context cmpArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (extractCompareIntDict modNameStr cmpArg) cmpArg k v m)
    [ ordArg, k, v, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "insert" fn ->
      case extractOrdKindIn context ordArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (Just ordArg) ordArg k v m)
    _ -> Nothing
  where
  emitTypedInsert kind keyArg valArg mapArg =
    let
      mbValSpec = case typedMapValSpec context mapArg of
        Just spec -> Just spec
        Nothing -> case appliedAdt (getExprType mapArg) of
          Just { fullName: "Data.Map.Internal.Map", args: [ _, Any ] } ->
            typedMapValSpecForExprType context (getExprType valArg)
          _ -> Nothing
      valCtx = case mbValSpec of
        Just spec -> (childContext context Nothing) { mbExpectedGoType = Just spec.goType }
        Nothing -> childContext context Nothing
    in case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rv = translate valCtx rb.nextId valArg
          rm = translate (childContext context Nothing) rv.nextId mapArg
          aCoerced = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bCoerced = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
            in
              { stmts: ra.stmts <> rb.stmts <> rv.stmts <> rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                  [ aCoerced, bCoerced, vTyped, mBox, emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ]
              , exprType: TypeValue
              , nextId: rm.nextId
              }
          Nothing ->
            let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
            in
              { stmts: ra.stmts <> rb.stmts <> rv.stmts <> rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntLazy")
                  [ aCoerced, bCoerced, vBox, mBox, emitTupleIIBoxFunc, emitTupleIIExtractFunc ]
              , exprType: TypeValue
              , nextId: rm.nextId
              }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rv = translate valCtx rk.nextId valArg
          rm = translate (childContext context Nothing) rv.nextId mapArg
          kVar = "mapInsTII_k_" <> show rm.nextId
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = case mbValSpec of
            Just spec ->
              let
                vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
              in case rk.exprType of
                TypeStructPointer ptr
                  | ptr.structName == "Constructor_Data_Tuple_Tuple"
                  , [ TypeInt64, TypeInt64 ] <- ptr.typeArgs ->
                      GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" spec.goType, Tuple "_m" TypeValue ]
                        [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                            [ GoSelector (GoVar kVar) "V0", GoSelector (GoVar kVar) "V1", GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ])
                        ] TypeValue) [ rk.expr, vTyped, mBox ]
                _ ->
                  let unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" spec.goType, Tuple "_m" TypeValue ]
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                          [ unpacked.k0, unpacked.k1, GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ])
                      ] TypeValue) [ rk.expr, vTyped, mBox ]
            Nothing ->
              let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
              in case rk.exprType of
                TypeStructPointer ptr
                  | ptr.structName == "Constructor_Data_Tuple_Tuple"
                  , [ TypeInt64, TypeInt64 ] <- ptr.typeArgs ->
                      GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
                        [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntLazy")
                            [ GoSelector (GoVar kVar) "V0", GoSelector (GoVar kVar) "V1", GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc ])
                        ] TypeValue) [ rk.expr, vBox, mBox ]
                _ ->
                  let unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntInt")
                          [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_v", GoVar "_m", emitTupleIIExtractFunc ])
                      ] TypeValue) [ rk.expr, vBox, mBox ]
        in
          { stmts: rk.stmts <> rv.stmts <> rm.stmts
          , expr: call
          , exprType: TypeValue
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rv = translate (childContext context Nothing) rk.nextId valArg
        rm = translate (childContext context Nothing) rv.nextId mapArg
        kVar = "mapInsT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_v", GoVar "_m", emitTupleISExtractFunc ])
          ] TypeValue) [ rk.expr, vBox, mBox ]
      in
        { stmts: rk.stmts <> rv.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapInsertInt"
          OrdString -> "OrdMapInsertStr"
          _ -> "OrdMapInsertNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rv = translate valCtx rk.nextId valArg
        rm = translate (childContext context Nothing) rv.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in case kind, mbValSpec of
        OrdInt, Just spec ->
          let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertIntTyped") [ kCoerced, vTyped, mBox, spec.boxFn ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
        OrdString, Just spec ->
          let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStrTyped") [ kCoerced, vTyped, mBox, spec.boxFn ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
        _, _ ->
          let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, vBox, mBox ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
  emitCustomCmpInsert mbDict cmpArg keyArg valArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rv = translate boxedCtx rk.nextId valArg
      rm = translate (childContext context Nothing) rv.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      insertCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
        [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).InsertCmp(_k, _v, _cmp))")
        ] TypeValue) [ cmp.cmpExpr, kBox, vBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rv.stmts <> rm.stmts
      , expr: insertCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }

-- ---- 2b. Data.Map.Internal.mapImpl / Functor map ----

emitMapValues :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMapValues translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ fArg, mArg ] | namedIn modNameStr "Data.Map.Internal" "mapImpl" fn ->
      Just (emitMap fArg mArg)
    [ dictArg, fArg, mArg ] | named "Data.Functor" "map" fn && named "Data.Map.Internal" "functorMap" dictArg ->
      Just (emitMap fArg mArg)
    [ fArg, mArg ] | isFunctorMapGetProp fn ->
      Just (emitMap fArg mArg)
    _ -> Nothing
  where
  isFunctorMapGetProp e = case unwrapTcoExpr e of
    Accessor dict (GetProp "map") -> named "Data.Map.Internal" "functorMap" dict
    _ -> false
  emitMap fArg mArg =
    let
      mbSameTyped = do
        spec <- typedMapValSpec context mArg
        Tuple mbV (Tuple vLvl body) <- case unwrapTcoExpr fArg of
          Abs p b ->
            let grouped = collectCurriedAbs p b
            in case NEA.toArray grouped.args of
              [ Tuple mv lv ] -> Just (Tuple mv (Tuple lv grouped.body))
              _ -> Nothing
          UncurriedAbs [ Tuple mv lv ] body -> Just (Tuple mv (Tuple lv body))
          _ -> Nothing
        let
          retMatches = case extractFuncType fArg of
            Just { fRet } ->
              fRet == Any || case typedMapValSpecForExprType context fRet of
                Just outSpec -> outSpec.goType == spec.goType
                Nothing -> false
            Nothing -> true
        guard retMatches
        let
          vVar = localId mbV vLvl <> "_mv_" <> show nextId
          bodyBound = Map.insert (localId mbV vLvl) { name: vVar, goType: spec.goType } context.bound
          bodyCtx = (childContext (context { bound = bodyBound }) Nothing) { mbExpectedGoType = Just spec.goType }
          rb = translate bodyCtx (nextId + 1) body
        guard (rb.exprType == spec.goType)
        let
          fnExpr = GoFuncBlock [ Tuple vVar spec.goType ] (flattenStmts rb.stmts <> [ GoReturn rb.expr ]) spec.goType
          rm = translate (childContext context Nothing) rb.nextId mArg
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          mbKeyKind = do
            adt <- appliedAdt (getExprType mArg)
            guard (adt.fullName == "Data.Map.Internal.Map")
            keyTy <- Array.index adt.args 0
            case keyTy of
              Int -> Just OrdInt
              String -> Just OrdString
              _ -> Nothing
          optBody = TailReturnPass.optimizeWithParams (Set.singleton vVar) (GoBlock (flattenStmts rb.stmts <> [ GoReturn rb.expr ]))
          optStmts = case optBody of
            GoBlock ss -> ss
            other -> [ other ]
          fallbackCall = GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") [ fnExpr, GoVar "_m", spec.boxFn, spec.unboxFn ]
          mapExpr = case mbKeyKind, rewriteSlotReturns vVar "_slots[_i].Val" optStmts of
            Just OrdInt, Just fastStmts ->
              let
                slotsCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedIntTypedSlots") [ spec.goType ]) [ GoVar "_m" ]
              in
                GoCall (GoFuncBlock [ Tuple "_m" TypeValue ]
                  [ GoIfElse (rawGo ("_slots, _ok := " <> printGoExpr slotsCall <> "; _ok"))
                      [ GoForRange "_i := range _slots"
                          [ GoIfElse (rawGo "_slots[_i].Used == 1")
                              ([ GoAssign vVar (rawGo "_slots[_i].Val"), rawGo ("_ = " <> vVar) ] <> fastStmts)
                              []
                          ]
                      , GoReturn (GoVar "_m")
                      ]
                      []
                  , GoReturn fallbackCall
                  ] TypeValue) [ mBox ]
            Just OrdString, Just fastStmts ->
              let
                slotsCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedStrTypedSlots") [ spec.goType ]) [ GoVar "_m" ]
              in
                GoCall (GoFuncBlock [ Tuple "_m" TypeValue ]
                  [ GoIfElse (rawGo ("_slots, _ok := " <> printGoExpr slotsCall <> "; _ok"))
                      [ GoForRange "_i := range _slots"
                          [ GoIfElse (rawGo "_slots[_i].Hash != 0")
                              ([ GoAssign vVar (rawGo "_slots[_i].Val"), rawGo ("_ = " <> vVar) ] <> fastStmts)
                              []
                          ]
                      , GoReturn (GoVar "_m")
                      ]
                      []
                  , GoReturn fallbackCall
                  ] TypeValue) [ mBox ]
            _, _ ->
              GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") [ fnExpr, mBox, spec.boxFn, spec.unboxFn ]
        pure
          { stmts: rm.stmts
          , expr: mapExpr
          , exprType: TypeValue
          , nextId: rm.nextId
          }
    in case mbSameTyped of
      Just res -> res
      Nothing ->
        let
          mapFn = case unwrapTcoExpr fArg of
            Abs p b ->
              let grouped = collectCurriedAbs p b
              in case NEA.toArray grouped.args of
                [ Tuple mbV vLvl ] -> translateMapBody mbV vLvl grouped.body
                _ -> fallbackFn fArg
            UncurriedAbs [ Tuple mbV vLvl ] body -> translateMapBody mbV vLvl body
            _ -> fallbackFn fArg
          rm = translate (childContext context Nothing) mapFn.nextId mArg
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in
          { stmts: mapFn.stmts <> rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValues") [ mapFn.fnExpr, mBox ]
          , exprType: TypeValue
          , nextId: rm.nextId
          }
  translateMapBody mbV vLvl body =
    let
      vVar = localId mbV vLvl <> "_mv_" <> show nextId
      bodyBound = Map.insert (localId mbV vLvl) { name: vVar, goType: TypeValue } context.bound
      bodyCtx = (childContext (context { bound = bodyBound }) Nothing) { mbExpectedGoType = Just TypeValue }
      rb = translate bodyCtx (nextId + 1) body
      resBox = boxGoExpr codegenStateRef modNameStr rb.expr rb.exprType
    in
      { stmts: StmtEmpty
      , fnExpr: GoFuncBlock [ Tuple vVar TypeValue ] (flattenStmts rb.stmts <> [ GoReturn resBox ]) TypeValue
      , nextId: rb.nextId
      }
  fallbackFn fArg =
    let
      rf = translate (childContext context Nothing) nextId fArg
      fBox = boxGoExpr codegenStateRef modNameStr rf.expr rf.exprType
      fVar = "mapVal_fn_" <> show rf.nextId
    in
      { stmts: rf.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
      , fnExpr: GoFuncBlock [ Tuple "_v" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, GoVar "_v" ]) ]
          TypeValue
      , nextId: rf.nextId + 1
      }

-- ---- 2b2. Data.Map.Internal.singleton ----

emitSingleton :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSingleton translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ kArg, vArg ] | namedIn modNameStr "Data.Map.Internal" "singleton" fn ->
      let
        rk = translate (childContext context Nothing) nextId kArg
        rv = translate (childContext context Nothing) rk.nextId vArg
        vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
        emptyMap = GoSelector (GoVar "gopurs_runtime") "OrdMapEmptyVal"
      in case rk.exprType of
        TypeString -> Just
          { stmts: rk.stmts <> rv.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStr") [ rk.expr, vBox, emptyMap ]
          , exprType: TypeValue
          , nextId: rv.nextId
          }
        TypeInt64 -> Just
          { stmts: rk.stmts <> rv.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertInt") [ rk.expr, vBox, emptyMap ]
          , exprType: TypeValue
          , nextId: rv.nextId
          }
        _ -> Nothing
    _ -> Nothing

-- ---- 2c. Data.Map.Internal.insertWithImpl / insertWith ----

emitCombineCallback :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> { stmts :: StmtTree, expr :: GoExpr, nextId :: Int }
emitCombineCallback translate context@{ codegenStateRef, modNameStr } nextId combArg
  | named "Data.Semiring" "intAdd" combArg =
      { stmts: StmtEmpty
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int")
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd")
                  [ GoSelector (GoVar "_a") "IntVal", GoSelector (GoVar "_b") "IntVal" ] ]) ] TypeValue
      , nextId
      }
  | named "Data.Function" "const" combArg =
      { stmts: StmtEmpty
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_" TypeValue ] [ GoReturn (GoVar "_a") ] TypeValue
      , nextId
      }
  | otherwise = case unwrapTcoExpr combArg of
      Abs p b ->
        let grouped = collectCurriedAbs p b
        in case NEA.toArray grouped.args of
          [ Tuple mbA aLvl, Tuple mbB bLvl ] ->
            let
              suffix = show nextId
              aVar = "mapComb_a_" <> suffix
              bVar = "mapComb_b_" <> suffix
              bodyCtx = (childContext context Nothing)
                { bound = Map.insert (localId mbB bLvl) { name: bVar, goType: TypeValue }
                    (Map.insert (localId mbA aLvl) { name: aVar, goType: TypeValue } context.bound)
                }
              rBody = translate bodyCtx (nextId + 1) grouped.body
              bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
            in
              { stmts: StmtEmpty
              , expr: GoFuncBlock [ Tuple aVar TypeValue, Tuple bVar TypeValue ]
                  (flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
              , nextId: rBody.nextId
              }
          _ -> fallback
      _ -> fallback
  where
  fallback =
    let
      rComb = translate (childContext context Nothing) nextId combArg
      cVar = "mapComb_fn_" <> show rComb.nextId
      cBox = boxGoExpr codegenStateRef modNameStr rComb.expr rComb.exprType
    in
      { stmts: rComb.stmts <> StmtLeaf (GoAssign cVar cBox) <> StmtLeaf (GoMutate "_" (GoVar cVar))
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar cVar, GoVar "_a", GoVar "_b" ]) ] TypeValue
      , nextId: rComb.nextId + 1
      }

emitInsertWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInsertWith translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { kind, combArg, k, v, m } <- case args of
    [ cmpArg, comb, key, val, mp ] | namedIn modNameStr "Data.Map.Internal" "insertWithImpl" fn -> do
      kind <- extractOrdKindIn context cmpArg
      guard (kind == OrdInt || kind == OrdString)
      pure { kind, combArg: comb, k: key, v: val, m: mp }
    [ ordArg, comb, key, val, mp ] | namedPrefixIn modNameStr "Data.Map.Internal" "insertWith" fn -> do
      kind <- extractOrdKindIn context ordArg
      guard (kind == OrdInt || kind == OrdString)
      pure { kind, combArg: comb, k: key, v: val, m: mp }
    _ -> Nothing
  let
    Tuple keyExpected keyGoTy = case kind of
      OrdInt -> Tuple Int TypeInt64
      _ -> Tuple String TypeString
    Tuple lookupFn insertFn = case kind of
      OrdInt -> Tuple "OrdMapLookupInt" "OrdMapInsertInt"
      _ -> Tuple "OrdMapLookupStr" "OrdMapInsertStr"
    rComb = emitCombineCallback translate context nextId combArg
    rk = translate (childContext context (Just keyExpected)) rComb.nextId k
    rv = translate (childContext context Nothing) rk.nextId v
    rm = translate (childContext context Nothing) rv.nextId m
    kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
    vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    block = GoCall (GoFuncBlock [ Tuple "_k" keyGoTy, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
      [ rawGo ("if _old, _ok := gopurs_runtime." <> lookupFn <> "(_k, _m); _ok { return gopurs_runtime." <> insertFn <> "(_k, _comb(_old, _v), _m) }")
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") insertFn) [ GoVar "_k", GoVar "_v", GoVar "_m" ])
      ] TypeValue) [ kCoerced, vBox, mBox ]
    wrapped = GoCall (GoFuncBlock [ Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ] [ GoReturn block ] TypeValue) [ rComb.expr ]
  pure
    { stmts: rComb.stmts <> rk.stmts <> rv.stmts <> rm.stmts
    , expr: wrapped
    , exprType: TypeValue
    , nextId: rm.nextId
    }

-- ---- 3. Data.Map.Internal.deleteImpl / delete ----

emitDelete :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDelete translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, m ] | namedIn modNameStr "Data.Map.Internal" "deleteImpl" fn ->
      case extractOrdKindIn context cmpArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "delete" fn ->
      case extractOrdKindIn context ordArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  emitTypedDelete kind keyArg mapArg = case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rm = translate (childContext context Nothing) rb.nextId mapArg
          aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in
          { stmts: ra.stmts <> rb.stmts <> rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntInt") [ aInt, bInt, mBox, emitTupleIIExtractFunc ]
          , exprType: TypeValue
          , nextId: rm.nextId
          }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapDelTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
            [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntInt") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleIIExtractFunc ])
            ] TypeValue) [ rk.expr, mBox ]
        in
          { stmts: rk.stmts <> rm.stmts
          , expr: call
          , exprType: TypeValue
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapDelT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleISExtractFunc ])
          ] TypeValue) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapDeleteInt"
          OrdString -> "OrdMapDeleteStr"
          _ -> "OrdMapDeleteNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, mBox ]
        , exprType: TypeValue
        , nextId: rm.nextId
        }
  emitCustomCmpDelete mbDict cmpArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      deleteCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om)") ] []
        , GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om.DeleteCmp(_k, _cmp))")
        ] TypeValue) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: deleteCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }

-- ---- 3a. Data.Map.Internal.alter & Data.Map.Internal.fromFoldableWith ----

emitAlterCallback
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> { stmts :: StmtTree, expr :: GoExpr, nextId :: Int }
emitAlterCallback translate context@{ codegenStateRef, modNameStr } nextId fnArg =
  let
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    maybeExprTy = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ Any ]
    retTy = TypeResults [ TypeValue, TypeBool ]
  in case unwrapTcoExpr fnArg of
    Abs p b | NEA.length p == 1 ->
      let
        Tuple mbCur curLvl = NEA.head p
        suffix = show nextId
        curVar = "mapAlt_cur_" <> suffix
        resVar = "mapAlt_res_" <> suffix
        curBind = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_oldV", GoVar "_ok" ]
        bodyCtx = (childContext context (Just maybeExprTy))
          { bound = Map.insert (localId mbCur curLvl) { name: curVar, goType: maybeStructTy } context.bound
          , mbExpectedGoType = Just maybeStructTy
          }
        rBody = translate bodyCtx (nextId + 1) b
        bodyStmts = case rBody.exprType of
          TypeStructValue "Data.Maybe.Maybe" [ jTy, _ ] ->
            [ GoAssign curVar curBind
            , GoMutate "_" (GoVar curVar)
            ] <> flattenStmts rBody.stmts
              <> [ GoAssign resVar rBody.expr
                 , GoReturn (rawGo (printGoExpr (boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar resVar) "V0") jTy) <> ", " <> resVar <> ".V1"))
                 ]
          _ ->
            let
              vBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
              justHash = hashString "Data_Data_Maybe_Just"
              justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
              v0 = GoConstructorAccess (GoVar resVar) justSym [ TypeValue ] 0 false
              unboxedVar = "mapAlt_v0_" <> suffix
            in
              [ GoAssign curVar curBind
              , GoMutate "_" (GoVar curVar)
              ] <> flattenStmts rBody.stmts
                <> [ GoAssign resVar vBox
                   , GoIfElse (rawGo (resVar <> ".Type == 9 && " <> resVar <> ".IntVal == " <> justHash <> " && " <> resVar <> ".UnsafePtr != nil"))
                       [ GoAssign unboxedVar v0
                       , GoReturn (rawGo (unboxedVar <> ", true"))
                       ]
                       [ GoReturn (rawGo "gopurs_runtime.Value{}, false") ]
                   ]
      in
        { stmts: StmtEmpty
        , expr: GoFuncBlock [ Tuple "_oldV" TypeValue, Tuple "_ok" TypeBool ] bodyStmts retTy
        , nextId: rBody.nextId
        }
    _ ->
      let
        rf = translate (childContext context Nothing) nextId fnArg
        fVar = "mapAlt_fn_" <> show rf.nextId
        fBox = boxGoExpr codegenStateRef modNameStr rf.expr rf.exprType
        resVar = "mapAlt_res_" <> show rf.nextId
        unboxedVar = "mapAlt_v0_" <> show rf.nextId
        justHash = hashString "Data_Data_Maybe_Just"
        justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
        inBox = boxGoExpr codegenStateRef modNameStr
          (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_oldV", GoVar "_ok" ])
          maybeStructTy
        v0 = GoConstructorAccess (GoVar resVar) justSym [ TypeValue ] 0 false
        cb = GoFuncBlock [ Tuple "_oldV" TypeValue, Tuple "_ok" TypeBool ]
          [ GoAssign resVar (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, inBox ])
          , GoIfElse (rawGo (resVar <> ".Type == 9 && " <> resVar <> ".IntVal == " <> justHash <> " && " <> resVar <> ".UnsafePtr != nil"))
              [ GoAssign unboxedVar v0
              , GoReturn (rawGo (unboxedVar <> ", true"))
              ]
              [ GoReturn (rawGo "gopurs_runtime.Value{}, false") ]
          ] retTy
      in
        { stmts: rf.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
        , expr: cb
        , nextId: rf.nextId + 1
        }

emitAlter :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitAlter translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "alter" fn)
  { ordArg, fnArg, kArg, mArg } <- case args of
    [ o, f, k, m ] -> Just { ordArg: o, fnArg: f, kArg: k, mArg: m }
    _ -> Nothing
  case extractOrdKindIn context ordArg of
    Just OrdTupleIntInt ->
      let
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context Nothing) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kVar = "mapAltTII_k_" <> show rm.nextId
        unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapAlterTupleIntInt") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleIIExtractFunc, GoVar "_f" ]) ] TypeValue)
          [ rk.expr, mBox, rFn.expr ]
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    Just OrdTupleIntStr ->
      let
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context Nothing) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kVar = "mapAltT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapAlterTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleISExtractFunc, GoVar "_f" ]) ] TypeValue)
          [ rk.expr, mBox, rFn.expr ]
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    Just kind | kind == OrdInt || kind == OrdString ->
      let
        Tuple keyExpected keyGoTy = case kind of
          OrdInt -> Tuple Int TypeInt64
          _ -> Tuple String TypeString
        helper = case kind of
          OrdInt -> "OrdMapAlterInt"
          _ -> "OrdMapAlterStr"
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context (Just keyExpected)) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ kCoerced, mBox, rFn.expr ]
        , exprType: TypeValue
        , nextId: rm.nextId
        }
    _ ->
      let
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        cmp = emitOrdCmpFunc translate context nextId (Just ordArg) ordArg
        rFn = emitAlterCallback translate context cmp.nextId fnArg
        rk = translate boxedCtx rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).AlterCmp(_k, _cmp, _f))") ] TypeValue)
          [ cmp.cmpExpr, kBox, mBox, rFn.expr ]
      in Just
        { stmts: cmp.stmts <> rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId
        }

emitFromFoldableWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromFoldableWith translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "fromFoldableWith" fn)
  { ordArg, combArg, arrArg } <- case args of
    [ o, foldDict, c, a ] | named "Data.Foldable" "foldableArray" foldDict ->
      Just { ordArg: o, combArg: c, arrArg: a }
    _ -> Nothing
  kind <- extractOrdKindIn context ordArg
  guard (kind == OrdInt || kind == OrdString)
  let
    rComb = emitCombineCallback translate context nextId combArg
    rArr = translate (childContext context Nothing) rComb.nextId arrArg
    suffix = show rArr.nextId
    valsVar = "mapFFW_vals_" <> suffix
    helperName = case kind of
      OrdInt -> "OrdMapFromPairsIntWith"
      _ -> "OrdMapFromPairsStrWith"
    kRetTy = case kind of
      OrdInt -> TypeResults [ TypeInt64, TypeValue ]
      _ -> TypeResults [ TypeString, TypeValue ]
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    resultExpr = case kind, rArr.exprType of
      OrdString, TypeNativeArray (TypeStructPointer ptr)
        | ptr.structName == "Constructor_Data_Tuple_Tuple", [ TypeString, vGoTy ] <- ptr.typeArgs ->
            let
              pVar = "mapFFW_p_" <> suffix
              vBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar pVar) "V1") vGoTy
              getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                [ GoAssign pVar (GoIndex (GoVar valsVar) (GoVar "_i"))
                , GoAssign "_v" vBox
                , GoReturn (rawGo (pVar <> ".V0, _v"))
                ] kRetTy
            in GoCall (GoFuncBlock [ Tuple valsVar rArr.exprType ]
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                    [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ]) ] TypeValue)
                [ rArr.expr ]
      OrdInt, TypeNativeArray (TypeStructPointer ptr)
        | ptr.structName == "Constructor_Data_Tuple_Tuple", [ TypeInt64, vGoTy ] <- ptr.typeArgs ->
            let
              pVar = "mapFFW_p_" <> suffix
              vBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar pVar) "V1") vGoTy
              getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                [ GoAssign pVar (GoIndex (GoVar valsVar) (GoVar "_i"))
                , GoAssign "_v" vBox
                , GoReturn (rawGo (pVar <> ".V0, _v"))
                ] kRetTy
            in GoCall (GoFuncBlock [ Tuple valsVar rArr.exprType ]
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                    [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ]) ] TypeValue)
                [ rArr.expr ]
      _, _ ->
        let
          arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
          kAccess = GoConstructorAccess (GoIndex (GoVar valsVar) (GoVar "_i")) tupleSym [ TypeValue, TypeValue ] 0 false
          vAccess = GoConstructorAccess (GoIndex (GoVar valsVar) (GoVar "_i")) tupleSym [ TypeValue, TypeValue ] 1 false
          kRead = case kind of
            OrdInt -> GoSelector kAccess "IntVal"
            _ -> GoCall (GoSelector kAccess "StrVal") []
          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
            [ GoAssign "_k" kRead
            , GoAssign "_v" vAccess
            , GoReturn (rawGo "_k, _v")
            ] kRetTy
        in GoCall (GoFuncBlock [ Tuple "_arr" TypeValue ]
            [ GoAssign valsVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_arr" ])
            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ])
            ] TypeValue) [ arrBox ]
  pure
    { stmts: rComb.stmts <> rArr.stmts
    , expr: resultExpr
    , exprType: TypeValue
    , nextId: rArr.nextId + 1
    }

-- ---- 3b. Data.Map.Internal / Data.Set linear merge operations (union / intersection / difference) ----

data SetMergeOp
  = MergeUnion
  | MergeUnionWith TcoExpr
  | MergeIntersection
  | MergeIntersectionWith TcoExpr
  | MergeDifference

emitSetOp :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSetOp translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { op, ordArg, isCompareInt, m1, m2 } <- case args of
    [ ordA, a, b ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "union" fn || namedPrefixIn modNameStr "Data.Set" "union" fn ->
          Just { op: MergeUnion, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "intersection" fn || namedPrefixIn modNameStr "Data.Set" "intersection" fn ->
          Just { op: MergeIntersection, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "difference" fn || namedPrefixIn modNameStr "Data.Set" "difference" fn ->
          Just { op: MergeDifference, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "differenceImpl" fn ->
          Just { op: MergeDifference, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
    [ ordA, comb, a, b ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "unionWith" fn ->
          Just { op: MergeUnionWith comb, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "unionWithImpl" fn ->
          Just { op: MergeUnionWith comb, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "intersectionWith" fn ->
          Just { op: MergeIntersectionWith comb, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "intersectionWithImpl" fn ->
          Just { op: MergeIntersectionWith comb, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
    _ -> Nothing
  case extractOrdKindIn context ordArg of
    Just kind | kind == OrdInt || kind == OrdString -> do
      let
        rt name = GoSelector (GoVar "gopurs_runtime") name
        rm1 = translate (childContext context Nothing) nextId m1
        rm2 = translate (childContext context Nothing) rm1.nextId m2
        aBox = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
        bBox = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
      case op of
        MergeUnion ->
          let fnName = if kind == OrdInt then "OrdMapUnionInt" else "OrdMapUnionStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeIntersection ->
          let fnName = if kind == OrdInt then "OrdMapIntersectionInt" else "OrdMapIntersectionStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeDifference ->
          let fnName = if kind == OrdInt then "OrdMapDifferenceInt" else "OrdMapDifferenceStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeUnionWith comb ->
          let
            rComb = emitCombineCallback translate context rm2.nextId comb
            fnName = if kind == OrdInt then "OrdMapUnionWithInt" else "OrdMapUnionWithStr"
          in Just { stmts: rm1.stmts <> rm2.stmts <> rComb.stmts, expr: GoCall (rt fnName) [ aBox, bBox, rComb.expr ], exprType: TypeValue, nextId: rComb.nextId }
        MergeIntersectionWith comb ->
          let
            rComb = emitCombineCallback translate context rm2.nextId comb
            fnName = if kind == OrdInt then "OrdMapIntersectionWithInt" else "OrdMapIntersectionWithStr"
          in Just { stmts: rm1.stmts <> rm2.stmts <> rComb.stmts, expr: GoCall (rt fnName) [ aBox, bBox, rComb.expr ], exprType: TypeValue, nextId: rComb.nextId }
    _ -> do
      -- Custom Ord comparator: still uses O(N + M) linear 2-pointer merge + bulk load!
      let
        mbDict = if isCompareInt then extractCompareIntDict modNameStr ordArg else Just ordArg
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        rc = case mbDict of
          Just dictArg -> translate boxedCtx nextId dictArg
          Nothing -> translate (childContext context Nothing) nextId ordArg
        rm1 = translate (childContext context Nothing) rc.nextId m1
        rm2 = translate (childContext context Nothing) rm1.nextId m2
        cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
        aBox = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
        bBox = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
        cmpSetup = case mbDict of
          Just _ ->
            [ rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
            , rawGo ("_cmp := " <> ordCmpClosure)
            ]
          Nothing ->
            [ rawGo "_cmp := func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_dict, _a, _b).IntVal) }" ]
      case op of
        MergeUnion ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).UnionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, func(_x, _ gopurs_runtime.Value) gopurs_runtime.Value { return _x }, true))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeIntersection ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).IntersectionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, func(_x, _ gopurs_runtime.Value) gopurs_runtime.Value { return _x }))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeDifference ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).DifferenceCmp(gopurs_runtime.AsOrdMap(_b), _cmp))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeUnionWith comb ->
          let rComb = emitCombineCallback translate context rm2.nextId comb
          in Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts <> rComb.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue, Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).UnionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, _comb, true))") ]) TypeValue)
                [ cBox, aBox, bBox, rComb.expr ]
            , exprType: TypeValue
            , nextId: rComb.nextId
            }
        MergeIntersectionWith comb ->
          let rComb = emitCombineCallback translate context rm2.nextId comb
          in Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts <> rComb.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue, Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).IntersectionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, _comb))") ]) TypeValue)
                [ cBox, aBox, bBox, rComb.expr ]
            , exprType: TypeValue
            , nextId: rComb.nextId
            }

-- ---- 3c. Data.Map.Internal.filterWithKey (linear O(N) collect + bulk load, Ord-independent!) ----

isSpecializedFilterWithKey :: String -> TcoExpr -> Boolean
isSpecializedFilterWithKey currentMod expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName "Data.Map.Internal") || (target.mbMod == Nothing && currentMod == "Data_Map_Internal"))
      && String.indexOf (Pattern "filterWithKey__") target.name == Just 0
  Nothing -> false

emitFilterWithKey :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFilterWithKey translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "filterWithKey" fn)
  Tuple predArg mapArg <- case args of
    [ _, pred, mp ] -> Just (Tuple pred mp)
    [ pred, mp ] | isSpecializedFilterWithKey modNameStr fn -> Just (Tuple pred mp)
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    suffix = show rm.nextId
    isStrKey = case getExprType mapArg of
      ADT _ _ [ String, _ ] -> true
      _ -> false
    kParamTy = if isStrKey then TypeString else TypeValue
    filterHelper = if isStrKey then "OrdMapFilterWithKeyStr" else "OrdMapFilterWithKey"
    inlinePred = case unwrapTcoExpr predArg of
      Abs p b ->
        let grouped = collectCurriedAbs p b
        in case NEA.toArray grouped.args of
          [ Tuple mbK kLvl, Tuple mbV vLvl ] ->
            let
              kVar = "mapFilt_k_" <> suffix
              vVar = "mapFilt_v_" <> suffix
              bodyCtx = (childContext context (Just Boolean))
                { bound = Map.insert (localId mbV vLvl) { name: vVar, goType: TypeValue }
                    (Map.insert (localId mbK kLvl) { name: kVar, goType: kParamTy } context.bound)
                }
              rBody = translate bodyCtx (rm.nextId + 1) grouped.body
              bExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
              cb = GoFuncBlock [ Tuple kVar kParamTy, Tuple vVar TypeValue ]
                (flattenStmts rBody.stmts <> [ GoReturn bExpr ]) TypeBool
            in Just { stmts: StmtEmpty, cb, nextId: rBody.nextId }
          _ -> Nothing
      _ -> Nothing
  case inlinePred of
    Just p ->
      pure
        { stmts: rm.stmts <> p.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") filterHelper) [ mBox, p.cb ]
        , exprType: TypeValue
        , nextId: p.nextId
        }
    Nothing ->
      let
        rp = translate (childContext context Nothing) rm.nextId predArg
        pVar = "mapFilt_fn_" <> show rp.nextId
        pBox = boxGoExpr codegenStateRef modNameStr rp.expr rp.exprType
        cb = GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_v" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar pVar, GoVar "_k", GoVar "_v" ]) "BoolVal") []) ] TypeBool
      in
        pure
          { stmts: rm.stmts <> rp.stmts <> StmtLeaf (GoAssign pVar pBox) <> StmtLeaf (GoMutate "_" (GoVar pVar))
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFilterWithKey") [ mBox, cb ]
          , exprType: TypeValue
          , nextId: rp.nextId + 1
          }

-- ---- 4. Data.Map.Internal.sizeImpl / size & isEmpty ----

emitSize :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSize translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Map.Internal" "sizeImpl" fn || namedPrefix "Data.Map.Internal" "size" fn)
  mapArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  pure
    { stmts: rm.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapSize") [ mBox ]
    , exprType: TypeInt64
    , nextId: rm.nextId
    }

emitIsEmpty :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIsEmpty translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Map.Internal" "isEmpty" fn)
  mapArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  pure
    { stmts: rm.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapIsEmpty") [ mBox ]
    , exprType: TypeBool
    , nextId: rm.nextId
    }

-- ---- 5. Data.Map.Internal.foldableMap.foldl / Data.Set.foldableSet.foldl / Data.Map.Internal.foldableWithIndexMap.foldlWithIndex ----

data MapFoldKind = FoldMapValues | FoldSetKeys | FoldMapWithKey | FoldMapImpl

extractSetToList :: TcoExpr -> Maybe TcoExpr
extractSetToList expr =
  let Tuple fn spine = collectGoSpine expr
  in case unwrapTcoExpr fn, getGoSpineArgs spine of
    _, [ s ] | namedPrefix "Data.Set" "toList" fn -> Just s
    _, [ consArg, nilArg, arrArg ]
      | named "Data.Foldable" "foldrArray" fn && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    Accessor dict (GetProp "foldr"), [ consArg, nilArg, arrArg ]
      | named "Data.Foldable" "foldableArray" dict && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    _, [ dict, consArg, nilArg, arrArg ]
      | namedPrefix "Data.Foldable" "foldr" fn && named "Data.Foldable" "foldableArray" dict
          && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    _, _ -> Nothing
  where
  isCanonicalListCons e = case unwrapTcoExpr e of
    Var (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Cons")) -> true
    CtorDef _ (ProperName "List") (Ident "Cons") _ -> true
    _ -> false
  isCanonicalListNil e = case unwrapTcoExpr e of
    Var (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Nil")) -> true
    CtorSaturated (Qualified (Just (ModuleName "Data.List.Types")) _) _ _ (Ident "Nil") [] -> true
    _ -> false
  extractKeysImpl arrExpr =
    let Tuple kFn kSpine = collectGoSpine arrExpr
    in case getGoSpineArgs kSpine of
      [ s ] | named "Data.Map.Internal" "keysImpl" kFn -> Just s
      _ -> Nothing

emitFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldl translate context nextId fn args = do
  { foldKind, stepArg, initArg, mapArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
      | named "Data.List.Types" "foldableList" dict
      , Just s <- extractSetToList m ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: s }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict
      , Just s <- extractSetToList m ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: s }
    Accessor dict (GetProp "foldlWithIndex"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.FoldableWithIndex" "foldlWithIndex" fn && named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, [ step, init, m ]
      | named "Data.Map.Internal" "foldlImpl" fn ->
        Just { foldKind: FoldMapImpl, stepArg: step, initArg: init, mapArg: m }
    _, _ -> Nothing
  case foldKind of
    FoldMapWithKey -> emitFoldlWithKey translate context nextId stepArg initArg mapArg
    FoldMapImpl -> do
      { args: params, body } <- case unwrapTcoExpr stepArg of
        Abs p b -> Just (collectCurriedAbs p b)
        _ -> Nothing
      case NEA.toArray params of
        [ accP, kP@(Tuple _ kLvl), vP ] ->
          if tcoMentionsLevel kLvl body then
            emitFoldlWithKeyParts translate context nextId { kParam: kP, lets: [], accParam: accP, vParam: vP, body } initArg mapArg
          else
            emitFoldl2 translate context nextId FoldMapValues accP vP body stepArg initArg mapArg
        _ -> Nothing
    _ -> do
      { args: params, body } <- case unwrapTcoExpr stepArg of
        Abs p b -> Just (collectCurriedAbs p b)
        _ -> Nothing
      case NEA.toArray params of
        [ accP, valP ] -> emitFoldl2 translate context nextId foldKind accP valP body stepArg initArg mapArg
        _ -> Nothing

tcoMentionsLevel :: Level -> TcoExpr -> Boolean
tcoMentionsLevel target (TcoExpr _ syn) = case syn of
  Local _ lvl -> lvl == target
  Abs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  UncurriedAbs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  UncurriedEffectAbs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  Let _ lvl val body -> tcoMentionsLevel target val || (lvl /= target && tcoMentionsLevel target body)
  EffectBind _ lvl val body -> tcoMentionsLevel target val || (lvl /= target && tcoMentionsLevel target body)
  LetRec lvl binds body -> lvl /= target && (Foldable.any (\(Tuple _ v) -> tcoMentionsLevel target v) binds || tcoMentionsLevel target body)
  _ -> Foldable.any (tcoMentionsLevel target) syn

emitFoldl2
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> MapFoldKind
  -> Tuple (Maybe Ident) Level
  -> Tuple (Maybe Ident) Level
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitFoldl2 translate context@{ codegenStateRef, modNameStr } nextId foldKind (Tuple mbAccIdent accLvl) (Tuple mbValIdent valLvl) body stepArg initArg mapArg = do
  let
    Tuple intHelper valHelper = case foldKind of
      FoldSetKeys -> Tuple "OrdMapFoldlKeysInt" "OrdMapFoldlKeysVal"
      _ -> Tuple "OrdMapFoldlInt" "OrdMapFoldlVal"
    rInit = translate (childContext context Nothing) nextId initArg
    rMap = translate (childContext context Nothing) rInit.nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
    suffix = show rMap.nextId
    accId = localId mbAccIdent accLvl
    valId = localId mbValIdent valLvl
    accVar = "mapFold_acc_" <> suffix
    valVar = "mapFold_val_" <> suffix
  if rInit.exprType == TypeInt64 then do
    let
      isIntSet = case foldKind of
        FoldSetKeys -> case getExprType mapArg of
          ADT _ _ [ Int, _ ] -> true
          ADT _ _ [ Int ] -> true
          _ -> case extractFuncType stepArg of
            Just { fArgs: [ _, Int ] } -> true
            _ -> false
        _ -> false
      Tuple helperFn valGoTy = if isIntSet
        then Tuple "OrdMapFoldlIntKeys" TypeInt64
        else Tuple intHelper TypeValue
      bodyCtx = (childContext context (Just Int))
        { bound = Map.insert valId { name: valVar, goType: valGoTy }
            (Map.insert accId { name: accVar, goType: TypeInt64 } context.bound)
        }
      rBody = translate bodyCtx (rMap.nextId + 1) body
      bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
      cb = GoFuncBlock [ Tuple accVar TypeInt64, Tuple valVar valGoTy ]
        (flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperFn) [ mBox, rInit.expr, cb ]
      , exprType: TypeInt64
      , nextId: rBody.nextId
      }
  else do
    let
      initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
      bodyCtx = (childContext context Nothing)
        { bound = Map.insert valId { name: valVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeValue } context.bound)
        }
      rBody = translate bodyCtx (rMap.nextId + 1) body
      bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
      cb = GoFuncBlock [ Tuple accVar TypeValue, Tuple valVar TypeValue ]
        (flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") valHelper) [ mBox, initBox, cb ]
      , exprType: TypeValue
      , nextId: rBody.nextId
      }

type FoldWithKeyParts =
  { kParam :: Tuple (Maybe Ident) Level
  , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  , accParam :: Tuple (Maybe Ident) Level
  , vParam :: Tuple (Maybe Ident) Level
  , body :: TcoExpr
  }

peelLetsToAbs2 :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr } -> TcoExpr -> Maybe { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }, accParam :: Tuple (Maybe Ident) Level, vParam :: Tuple (Maybe Ident) Level, body :: TcoExpr }
peelLetsToAbs2 acc expr = case unwrapTcoExpr expr of
  Let ident lvl val rest -> peelLetsToAbs2 (Array.snoc acc { ident, lvl, val }) rest
  Abs p b ->
    let grouped = collectCurriedAbs p b
    in case NEA.toArray grouped.args of
      [ accP, vP ] -> Just { lets: acc, accParam: accP, vParam: vP, body: grouped.body }
      _ -> Nothing
  _ -> Nothing

extractFoldlWithIndexStep :: TcoExpr -> Maybe FoldWithKeyParts
extractFoldlWithIndexStep stepArg = case unwrapTcoExpr stepArg of
  Abs p b ->
    let grouped = collectCurriedAbs p b
    in case NEA.toArray grouped.args of
      [ kP, accP, vP ] -> Just { kParam: kP, lets: [], accParam: accP, vParam: vP, body: grouped.body }
      [ kP ] -> do
        rest <- peelLetsToAbs2 [] grouped.body
        pure { kParam: kP, lets: rest.lets, accParam: rest.accParam, vParam: rest.vParam, body: rest.body }
      _ -> Nothing
  _ -> Nothing

emitFoldlWithKey :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitFoldlWithKey translate context nextId stepArg initArg mapArg = do
  parts <- extractFoldlWithIndexStep stepArg
  emitFoldlWithKeyParts translate context nextId parts initArg mapArg

emitFoldlWithKeyParts :: TranslateExpr -> ExprContext -> Int -> FoldWithKeyParts -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitFoldlWithKeyParts translate context@{ codegenStateRef, modNameStr } nextId parts initArg mapArg = do
  let
    rInit = translate (childContext context Nothing) nextId initArg
    rMap = translate (childContext context Nothing) rInit.nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
    suffix = show rMap.nextId
    Tuple mbK kLvl = parts.kParam
    Tuple mbAcc accLvl = parts.accParam
    Tuple mbV vLvl = parts.vParam
    kId = localId mbK kLvl
    accId = localId mbAcc accLvl
    vId = localId mbV vLvl
    kVar = "mapFoldI_k_" <> suffix
    accVar = "mapFoldI_acc_" <> suffix
    vVar = "mapFoldI_v_" <> suffix
    translateLets initCtx startId = Foldable.foldl
      (\st l ->
        let
          rl = translate st.ctx st.nid l.val
          lName = localId l.ident l.lvl <> "_mfi_" <> show rl.nextId
          lBound = Map.insert (localId l.ident l.lvl) { name: lName, goType: rl.exprType } st.ctx.bound
        in
          { ctx: st.ctx { bound = lBound }
          , stmts: st.stmts <> flattenStmts rl.stmts <> [ GoAssign lName rl.expr, GoMutate "_" (GoVar lName) ]
          , nid: rl.nextId + 1
          })
      { ctx: initCtx, stmts: [], nid: startId }
      parts.lets
  if rInit.exprType == TypeInt64 then do
    let
      isStrKey = case getExprType mapArg of
        ADT _ _ [ String, _ ] -> true
        _ -> false
      kParamTy = if isStrKey then TypeString else TypeValue
      foldHelper = if isStrKey then "OrdMapFoldlWithKeyStrInt" else "OrdMapFoldlWithKeyInt"
      kCtx = (childContext context Nothing) { bound = Map.insert kId { name: kVar, goType: kParamTy } context.bound }
      letRes = translateLets kCtx (rMap.nextId + 1)
      bodyCtx = (letRes.ctx { mbExpectedExprType = Just Int })
        { bound = Map.insert vId { name: vVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeInt64 } letRes.ctx.bound)
        }
      rBody = translate bodyCtx letRes.nid parts.body
      bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
      cb = GoFuncBlock [ Tuple kVar kParamTy, Tuple accVar TypeInt64, Tuple vVar TypeValue ]
        (letRes.stmts <> flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") foldHelper) [ mBox, rInit.expr, cb ]
      , exprType: TypeInt64
      , nextId: rBody.nextId
      }
  else do
    let
      initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
      kCtx = (childContext context Nothing) { bound = Map.insert kId { name: kVar, goType: TypeValue } context.bound }
      letRes = translateLets kCtx (rMap.nextId + 1)
      bodyCtx = letRes.ctx
        { bound = Map.insert vId { name: vVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeValue } letRes.ctx.bound)
        }
      rBody = translate bodyCtx letRes.nid parts.body
      bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
      -- Note: OrdMapFoldlWithKeyVal callback signature is (acc, k, v) -> acc.
      cb = GoFuncBlock [ Tuple accVar TypeValue, Tuple kVar TypeValue, Tuple vVar TypeValue ]
        (letRes.stmts <> flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFoldlWithKeyVal") [ mBox, initBox, cb ]
      , exprType: TypeValue
      , nextId: rBody.nextId
      }

-- ---- 6. General Linear-Accumulator Transient COW Batch Loops ----
-- Recognizes Array.foldl (\m x -> Map.insert/delete/alter ... m) initMap arr
-- (including conditional lookup-then-mutate branches) when intermediate maps
-- are linearly owned (m only passed to read-only lookup or tail mutation).

data BatchOrd
  = BatchInt
  | BatchStr
  | BatchTupleIntStr
  | BatchTupleIntInt
  | BatchCmp (Maybe TcoExpr) TcoExpr

data BatchLeafOp
  = BatchNoOp
  | BatchInsert BatchOrd TcoExpr TcoExpr
  | BatchSetInsert BatchOrd TcoExpr
  | BatchDelete BatchOrd TcoExpr
  | BatchAlter BatchOrd TcoExpr TcoExpr
  | BatchUnion BatchOrd TcoExpr
  | BatchUnionWith BatchOrd TcoExpr TcoExpr

data BatchMapBody
  = BatchSingle BatchLeafOp
  | BatchCondLookup
      { ord :: BatchOrd
      , condLets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
      , lookupIdent :: Maybe Ident
      , lookupLvl :: Level
      , lookupKey :: TcoExpr
      , condBody :: TcoExpr
      , thenOp :: BatchLeafOp
      , elseOp :: BatchLeafOp
      }

extractBatchOrd :: String -> Map.Map String KeyOrd -> Boolean -> TcoExpr -> Maybe BatchOrd
extractBatchOrd modNameStr localOrdKinds isCompareInt expr = case extractOrdKindWith modNameStr localOrdKinds expr of
  Just OrdInt -> Just BatchInt
  Just OrdString -> Just BatchStr
  Just OrdTupleIntStr -> Just BatchTupleIntStr
  Just OrdTupleIntInt -> Just BatchTupleIntInt
  Just OrdNumber -> Nothing
  Nothing ->
    if isCompareInt then Just (BatchCmp (extractCompareIntDict modNameStr expr) expr)
    else Just (BatchCmp (Just expr) expr)

batchOrdOfLeaf :: BatchLeafOp -> Maybe BatchOrd
batchOrdOfLeaf = case _ of
  BatchNoOp -> Nothing
  BatchInsert o _ _ -> Just o
  BatchSetInsert o _ -> Just o
  BatchDelete o _ -> Just o
  BatchAlter o _ _ -> Just o
  BatchUnion o _ -> Just o
  BatchUnionWith o _ _ -> Just o

sameBatchOrdKind :: BatchOrd -> BatchOrd -> Boolean
sameBatchOrdKind BatchInt BatchInt = true
sameBatchOrdKind BatchStr BatchStr = true
sameBatchOrdKind BatchTupleIntStr BatchTupleIntStr = true
sameBatchOrdKind BatchTupleIntInt BatchTupleIntInt = true
sameBatchOrdKind (BatchCmp _ _) (BatchCmp _ _) = true
sameBatchOrdKind _ _ = false

matchBatchLeaf :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe BatchLeafOp
matchBatchLeaf modNameStr localOrdKinds mapLvl rawBody =
  let body = peelLets rawBody
  in if isLocalLevel mapLvl body then Just BatchNoOp
  else case collectGoSpine body of
    Tuple fn spine ->
      let args = getGoSpineArgs spine
      in case args of
        [ cmpArg, k, v, m ] | namedIn modNameStr "Data.Map.Internal" "insertImpl" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v) && not (usesLevel mapLvl cmpArg))
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just (BatchInsert ord k v)
        [ ordArg, k, v, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "insert" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchInsert ord k v)
        [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Set" "insert" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchSetInsert ord k)
        [ cmpArg, k, m ] | namedIn modNameStr "Data.Map.Internal" "deleteImpl" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl cmpArg))
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just (BatchDelete ord k)
        [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "delete" fn || namedPrefixIn modNameStr "Data.Set" "delete" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchDelete ord k)
        [ ordArg, f, k, m ] | namedPrefix "Data.Map.Internal" "alter" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl f) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchAlter ord f k)
        [ ordArg, m, other ]
          | namedPrefixIn modNameStr "Data.Map.Internal" "union" fn || namedPrefixIn modNameStr "Data.Set" "union" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl ordArg))
              ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnion ord other)
        [ ordArg, comb, m, other ]
          | namedPrefixIn modNameStr "Data.Map.Internal" "unionWith" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl comb) && not (usesLevel mapLvl ordArg))
              ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnionWith ord comb other)
        [ cmpArg, comb, m, other ]
          | namedIn modNameStr "Data.Map.Internal" "unionWithImpl" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl comb) && not (usesLevel mapLvl cmpArg))
              ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnionWith ord comb other)
        _ -> Nothing
  where
  peelLets e = case unwrapTcoExpr e of
    Let _ lvl val rest | not (usesLevel mapLvl val) && (not (usesLevel lvl rest) || isUnusedEqLet lvl rest) -> peelLets rest
    _ -> e
  isUnusedEqLet lvl rest = case collectGoSpine rest of
    Tuple _ sp ->
      let as = getGoSpineArgs sp
      in case Array.head as of
        Just firstArg -> case extractInlineOrdCompare firstArg of
          Just info -> not (Foldable.any (usesLevel lvl) (Array.cons info.body (map _.val info.lets)))
            && not (Foldable.any (usesLevel lvl) (Array.drop 1 as))
          Nothing -> false
        Nothing -> false

extractLookupCall :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe { ord :: BatchOrd, key :: TcoExpr }
extractLookupCall modNameStr localOrdKinds mapLvl expr = case collectGoSpine expr of
  Tuple fn spine -> case getGoSpineArgs spine of
    [ justArg, nothingArg, cmpArg, k, m ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg
      && isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl cmpArg) -> do
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just { ord, key: k }
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "lookup" fn
      && isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg) -> do
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just { ord, key: k }
    _ -> Nothing

extractCondLookup
  :: String
  -> Map.Map String KeyOrd
  -> Level
  -> Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  -> TcoExpr
  -> Maybe
       { ord :: BatchOrd
       , condLets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
       , lookupIdent :: Maybe Ident
       , lookupLvl :: Level
       , lookupKey :: TcoExpr
       , condBody :: TcoExpr
       }
extractCondLookup modNameStr localOrdKinds mapLvl acc expr = case unwrapTcoExpr expr of
  Let ident lvl val rest ->
    case extractLookupCall modNameStr localOrdKinds mapLvl val of
      Just lk | not (usesLevel mapLvl rest) ->
        let
          -- Drop lets that are not referenced by lookupKey or rest (e.g. Eq superclass dicts).
          usedLets = Array.foldr
            (\item st ->
              if Foldable.any (usesLevel item.lvl) st.roots then
                { kept: Array.cons item st.kept, roots: Array.cons item.val st.roots }
              else st)
            { kept: [], roots: [ lk.key, rest ] }
            acc
        in Just
          { ord: lk.ord
          , condLets: usedLets.kept
          , lookupIdent: ident
          , lookupLvl: lvl
          , lookupKey: lk.key
          , condBody: rest
          }
      _ | not (usesLevel mapLvl val) ->
        extractCondLookup modNameStr localOrdKinds mapLvl (Array.snoc acc { ident, lvl, val }) rest
      _ -> Nothing
  _ -> Nothing

matchBatchBody :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe BatchMapBody
matchBatchBody modNameStr localOrdKinds mapLvl body =
  case matchBatchLeaf modNameStr localOrdKinds mapLvl body of
    Just BatchNoOp -> Nothing
    Just op -> Just (BatchSingle op)
    Nothing -> case unwrapTcoExpr body of
      Branch branches fallback -> case NEA.toArray branches of
        [ Pair cond thenExpr ] -> do
          lk <- extractCondLookup modNameStr localOrdKinds mapLvl [] cond
          thenOp <- matchBatchLeaf modNameStr localOrdKinds mapLvl thenExpr
          elseOp <- matchBatchLeaf modNameStr localOrdKinds mapLvl fallback
          let
            checkOrd op = case batchOrdOfLeaf op of
              Nothing -> true
              Just o -> sameBatchOrdKind lk.ord o
          guard (checkOrd thenOp && checkOrd elseOp)
          guard (case thenOp, elseOp of
            BatchNoOp, BatchNoOp -> false
            _, _ -> true)
          Just (BatchCondLookup
            { ord: lk.ord
            , condLets: lk.condLets
            , lookupIdent: lk.lookupIdent
            , lookupLvl: lk.lookupLvl
            , lookupKey: lk.lookupKey
            , condBody: lk.condBody
            , thenOp
            , elseOp
            })
        _ -> Nothing
      _ -> Nothing

isLocalLevel :: Level -> TcoExpr -> Boolean
isLocalLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  _ -> false

isFreshOwnedMap :: String -> Map.Map String KeyOrd -> TcoExpr -> Boolean
isFreshOwnedMap modNameStr localOrdKinds expr =
  isEmptyMapOrSet modNameStr expr
    || case extractArrayFoldl expr of
      Just { stepArg } -> case unwrapTcoExpr stepArg of
        Abs p b ->
          let grouped = collectCurriedAbs p b
          in case NEA.toArray grouped.args of
            [ Tuple _ mapLvl, Tuple _ _ ] -> case matchBatchBody modNameStr localOrdKinds mapLvl grouped.body of
              Just _ -> true
              Nothing -> false
            _ -> false
        _ -> false
      Nothing -> case collectGoSpine expr of
        Tuple fn spine ->
          let nArgs = Array.length (getGoSpineArgs spine)
          in (namedPrefixIn modNameStr "Data.Map.Internal" "fromFoldableWith" fn && nArgs == 4)
            || (namedIn modNameStr "Data.Map.Internal" "filterWithKey" fn && nArgs == 3)
            || (isSpecializedFilterWithKey modNameStr fn && nArgs == 2)

emitArrayFoldBatch :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitArrayFoldBatch translate context@{ codegenStateRef, modNameStr, localOrdKinds } nextId fn args = do
  { stepArg, initArg, arrArg } <- case unwrapTcoExpr fn, args of
    _, [ step, init, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { stepArg: step, initArg: init, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ step, init, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, [ dict, step, init, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, _ -> Nothing
  { args: params, body } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray params of
    [ Tuple _ mapLvl, Tuple mbElemIdent elemLvl ] -> do
      batchBody <- matchBatchBody modNameStr localOrdKinds mapLvl body
      let
        directSetOrd =
          if isEmptyMapOrSet modNameStr initArg then
            case batchBody of
              BatchSingle (BatchSetInsert BatchInt kExpr) | isLocalLevel elemLvl kExpr -> Just OrdInt
              BatchSingle (BatchSetInsert BatchStr kExpr) | isLocalLevel elemLvl kExpr -> Just OrdString
              BatchSingle (BatchInsert BatchInt kExpr vExpr)
                | isLocalLevel elemLvl kExpr && namedIn modNameStr "Data.Unit" "unit" vExpr -> Just OrdInt
              BatchSingle (BatchInsert BatchStr kExpr vExpr)
                | isLocalLevel elemLvl kExpr && namedIn modNameStr "Data.Unit" "unit" vExpr -> Just OrdString
              _ -> Nothing
          else Nothing
      case directSetOrd of
        Just kind -> Just (emitArrayToSet translate context nextId kind arrArg)
        Nothing -> emitBatchTx translate context nextId initArg arrArg elemLvl mbElemIdent batchBody
    _ -> Nothing
  where
  emitBatchTx :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Level -> Maybe Ident -> BatchMapBody -> Maybe ExprResult
  emitBatchTx _ _ _ initArg arrArg elemLvl mbElemIdent batchBody = do
      let
        batchOrd = case batchBody of
          BatchSingle op -> case batchOrdOfLeaf op of
            Just o -> o
            Nothing -> BatchInt
          BatchCondLookup rec -> rec.ord
        -- Ensure comparator does not depend on loop element variable so we hoist it once.
        cmpDependsOnElem = case batchOrd of
          BatchCmp mbD cArg -> usesLevel elemLvl cArg || Foldable.any (usesLevel elemLvl) mbD
          _ -> false
      guard (not cmpDependsOnElem)
      let
        rInit = translate (childContext context Nothing) nextId initArg
        rArr = translate (childContext context Nothing) rInit.nextId arrArg
        initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
        suffix = show rArr.nextId
        elemId = localId mbElemIdent elemLvl
        elemVar = "mapBatch_el_" <> suffix
        elemsVar = "mapBatch_elems_" <> suffix
        txVar = "mapBatch_tx_" <> suffix
        takeStr = if isFreshOwnedMap modNameStr localOrdKinds initArg then "true" else "false"
        arrSpec = case rArr.exprType of
          TypeNativeArray elemGoTy ->
            { arrParamTy: TypeNativeArray elemGoTy
            , arrArgExpr: rArr.expr
            , elemGoTy
            , rangeExpr: "_arr"
            }
          _ ->
            let arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
            in if getExprType arrArg == Array Int then
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeInt64
              , rangeExpr: "gopurs_runtime.BorrowIntArray(_arr)"
              }
            else if getExprType arrArg == Array String then
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeString
              , rangeExpr: "gopurs_runtime.BorrowStringArray(_arr)"
              }
            else
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeValue
              , rangeExpr: "gopurs_runtime.ArrayValues(_arr)"
              }
        Tuple keyExpected keyGoTy = case batchOrd of
          BatchInt -> Tuple (Just Int) TypeInt64
          BatchStr -> Tuple (Just String) TypeString
          BatchTupleIntStr -> Tuple Nothing TypeValue
          BatchTupleIntInt -> Tuple Nothing TypeValue
          BatchCmp _ _ -> Tuple Nothing TypeValue
        elemCtx = (childContext context keyExpected)
          { bound = Map.insert elemId { name: elemVar, goType: arrSpec.elemGoTy } context.bound }
        boxedElemCtx = (childContext (context { bound = elemCtx.bound }) Nothing) { mbExpectedGoType = Just TypeValue }
        translateKey ctx nid kExpr = case batchOrd of
          BatchCmp _ _ ->
            let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid kExpr
            in { stmts: rk.stmts, expr: boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType, exprType: TypeValue, nextId: rk.nextId }
          BatchTupleIntStr ->
            let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid kExpr
            in { stmts: rk.stmts, expr: rk.expr, exprType: rk.exprType, nextId: rk.nextId }
          BatchTupleIntInt ->
            let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid kExpr
            in { stmts: rk.stmts, expr: rk.expr, exprType: rk.exprType, nextId: rk.nextId }
          _ ->
            let rk = translate (ctx { mbExpectedExprType = keyExpected, mbExpectedGoType = Nothing }) nid kExpr
            in { stmts: rk.stmts, expr: coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy, exprType: keyGoTy, nextId: rk.nextId }
        mbTypedBatchSpec = case batchOrd, batchBody of
          BatchInt, BatchSingle (BatchInsert _ _ vExpr) ->
            case typedMapValSpecForExprType context (getExprType vExpr) of
              Just spec -> Just spec
              Nothing -> case unwrapTcoExpr vExpr of
                Local mbV vLvl | localId mbV vLvl == elemId -> typedMapValSpecForGoType context arrSpec.elemGoTy
                _ -> Nothing
          BatchStr, BatchSingle (BatchInsert _ _ vExpr) ->
            case typedMapValSpecForExprType context (getExprType vExpr) of
              Just spec -> Just spec
              Nothing -> case unwrapTcoExpr vExpr of
                Local mbV vLvl | localId mbV vLvl == elemId -> typedMapValSpecForGoType context arrSpec.elemGoTy
                _ -> Nothing
          _, _ -> Nothing
        emitLeaf ctx nid = case _ of
          BatchNoOp -> { stmts: [], nextId: nid }
          BatchDelete _ kExpr ->
            let rk = translateKey ctx nid kExpr
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_dk_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Delete") [ u.k0, u.k1 ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_dk_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Delete") [ u.k0, u.k1 ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Delete") [ rk.expr ] ]
                , nextId: rk.nextId
                }
          BatchInsert _ kExpr vExpr ->
            let
              rk = translateKey ctx nid kExpr
              valCtx = case mbTypedBatchSpec of
                Just spec -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just spec.goType }
                Nothing -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
              rv = translate valCtx rk.nextId vExpr
            in case mbTypedBatchSpec of
              Just spec ->
                let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
                in
                  { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, vTyped ] ]
                  , nextId: rv.nextId
                  }
              Nothing ->
                let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
                in case batchOrd of
                  BatchTupleIntStr ->
                    let
                      kVar = "mapBatch_ik_" <> show rv.nextId
                      u = unpackTupleISKey context (GoVar kVar) rk.exprType
                    in
                      { stmts: flattenStmts (rk.stmts <> rv.stmts)
                          <> [ GoAssign kVar rk.expr
                             , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, vBox ]
                             ]
                      , nextId: rv.nextId + 1
                      }
                  BatchTupleIntInt ->
                    let
                      kVar = "mapBatch_ik_" <> show rv.nextId
                      u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                    in
                      { stmts: flattenStmts (rk.stmts <> rv.stmts)
                          <> [ GoAssign kVar rk.expr
                             , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, vBox ]
                             ]
                      , nextId: rv.nextId + 1
                      }
                  _ ->
                    { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, vBox ] ]
                    , nextId: rv.nextId
                    }
          BatchSetInsert _ kExpr ->
            let
              rk = translateKey ctx nid kExpr
              unitVal = rawGo "gopurs_runtime.Value{}"
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_sk_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, unitVal ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_sk_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, unitVal ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, unitVal ] ]
                , nextId: rk.nextId
                }
          BatchAlter _ fExpr kExpr ->
            let
              rf = emitAlterCallback translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid fExpr
              rk = translateKey ctx rf.nextId kExpr
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_ak_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts (rf.stmts <> rk.stmts)
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Alter") [ u.k0, u.k1, u.kBox, rf.expr ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_ak_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts (rf.stmts <> rk.stmts)
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Alter") [ u.k0, u.k1, u.kBox, rf.expr ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts (rf.stmts <> rk.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Alter") [ rk.expr, rf.expr ] ]
                , nextId: rk.nextId
                }
          BatchUnion _ otherExpr ->
            let
              ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
              oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
            in
              { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar txVar) "UnionStr") [ oBox ] ]
              , nextId: ro.nextId
              }
          BatchUnionWith _ combExpr otherExpr ->
            let
              ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
              oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
            in
              if named "Data.Semiring" "intAdd" combExpr then
                { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar txVar) "UnionWithStrIntAdd") [ oBox ] ]
                , nextId: ro.nextId
                }
              else
                let rc = emitCombineCallback translate ctx ro.nextId combExpr
                in
                  { stmts: flattenStmts (ro.stmts <> rc.stmts) <> [ GoCall (GoSelector (GoVar txVar) "UnionWithStr") [ oBox, rc.expr ] ]
                  , nextId: rc.nextId
                  }
        cmpSetup = case batchOrd of
          BatchInt ->
            case mbTypedBatchSpec of
              Just spec ->
                let boxVar = "mapBatch_box_" <> suffix
                in
                  { preStmts: StmtEmpty
                  , txInit:
                      [ GoAssign boxVar spec.boxFn
                      , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginIntTyped(_init, len(" <> elemsVar <> "), " <> boxVar <> ")")
                      ]
                  , nextId: rArr.nextId + 1
                  }
              Nothing ->
                { preStmts: StmtEmpty
                , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginInt(_init)") ]
                , nextId: rArr.nextId + 1
                }
          BatchStr ->
            case mbTypedBatchSpec of
              Just spec ->
                let boxVar = "mapBatch_box_" <> suffix
                in
                  { preStmts: StmtEmpty
                  , txInit:
                      [ GoAssign boxVar spec.boxFn
                      , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginStrTyped(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> boxVar <> ")")
                      ]
                  , nextId: rArr.nextId + 1
                  }
              Nothing ->
                { preStmts: StmtEmpty
                , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ")") ]
                , nextId: rArr.nextId + 1
                }
          BatchTupleIntStr ->
            let extVar = "mapBatch_ext_" <> suffix
            in
              { preStmts: StmtEmpty
              , txInit:
                  [ GoAssign extVar emitTupleISExtractFunc
                  , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginTupleIntStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> extVar <> ")")
                  ]
              , nextId: rArr.nextId + 1
              }
          BatchTupleIntInt ->
            let extVar = "mapBatch_ext_" <> suffix
            in
              { preStmts: StmtEmpty
              , txInit:
                  [ GoAssign extVar emitTupleIIExtractFunc
                  , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginTupleIntInt(_init, " <> extVar <> ")")
                  ]
              , nextId: rArr.nextId + 1
              }
          BatchCmp mbD cArg ->
            let
              cmp = emitOrdCmpFunc translate context (rArr.nextId + 1) mbD cArg
              cmpVar = "mapBatch_cmp_" <> suffix
            in
              { preStmts: cmp.stmts <> StmtLeaf (GoAssign cmpVar cmp.cmpExpr) <> StmtLeaf (GoMutate "_" (GoVar cmpVar))
              , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginCmp(_init, " <> cmpVar <> ")") ]
              , nextId: cmp.nextId
              }
        loopRes = case batchBody of
          BatchSingle op -> emitLeaf boxedElemCtx cmpSetup.nextId op
          BatchCondLookup rec ->
            let
              letAcc = Foldable.foldl
                (\st item ->
                  let
                    rl = translate (childContext st.ctx Nothing) st.nid item.val
                    vName = localId item.ident item.lvl <> "_mbc_" <> show rl.nextId
                    b2 = Map.insert (localId item.ident item.lvl) { name: vName, goType: rl.exprType } st.ctx.bound
                  in
                    { ctx: st.ctx { bound = b2 }
                    , stmts: st.stmts <> flattenStmts rl.stmts <> [ GoAssign vName rl.expr, GoMutate "_" (GoVar vName) ]
                    , nid: rl.nextId + 1
                    })
                { ctx: elemCtx, stmts: [], nid: cmpSetup.nextId }
                rec.condLets
              rk = translateKey letAcc.ctx letAcc.nid rec.lookupKey
              lkSuffix = show rk.nextId
              lkValVar = "mapBatch_lv_" <> lkSuffix
              lkOkVar = "mapBatch_ok_" <> lkSuffix
              lkStructVar = "mapBatch_lk_" <> lkSuffix
              maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
              condBound = Map.insert (localId rec.lookupIdent rec.lookupLvl) { name: lkStructVar, goType: maybeStructTy } letAcc.ctx.bound
              rCond = translate (childContext (letAcc.ctx { bound = condBound }) (Just Boolean)) (rk.nextId + 1) rec.condBody
              condBool = coerceGoExpr codegenStateRef modNameStr rCond.expr rCond.exprType TypeBool
              rThen = emitLeaf boxedElemCtx rCond.nextId rec.thenOp
              rElse = emitLeaf boxedElemCtx rThen.nextId rec.elseOp
              lkStmts = case batchOrd of
                BatchTupleIntStr ->
                  let
                    kVar = "mapBatch_k_" <> lkSuffix
                    u = unpackTupleISKey context (GoVar kVar) rk.exprType
                  in flattenStmts rk.stmts
                    <> [ GoAssign kVar rk.expr
                       , GoAssign ("mapBatch_k0_" <> lkSuffix) u.k0
                       , GoAssign ("mapBatch_k1_" <> lkSuffix) u.k1
                       , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k0_" <> lkSuffix <> ", mapBatch_k1_" <> lkSuffix <> ")")
                       , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                       , GoMutate "_" (GoVar lkStructVar)
                       ]
                BatchTupleIntInt ->
                  let
                    kVar = "mapBatch_k_" <> lkSuffix
                    u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in flattenStmts rk.stmts
                    <> [ GoAssign kVar rk.expr
                       , GoAssign ("mapBatch_k0_" <> lkSuffix) u.k0
                       , GoAssign ("mapBatch_k1_" <> lkSuffix) u.k1
                       , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k0_" <> lkSuffix <> ", mapBatch_k1_" <> lkSuffix <> ")")
                       , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                       , GoMutate "_" (GoVar lkStructVar)
                       ]
                _ -> flattenStmts rk.stmts
                  <> [ GoAssign ("mapBatch_k_" <> lkSuffix) rk.expr
                     , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k_" <> lkSuffix <> ")")
                     , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                     , GoMutate "_" (GoVar lkStructVar)
                     ]
            in
              { stmts: letAcc.stmts <> lkStmts <> flattenStmts rCond.stmts <> [ GoIfElse condBool rThen.stmts rElse.stmts ]
              , nextId: rElse.nextId
              }
        blockStmts =
          [ rawGo (elemsVar <> " := " <> arrSpec.rangeExpr) ]
          <> cmpSetup.txInit
          <> [ GoForRange ("_, " <> elemVar <> " := range " <> elemsVar)
                (Array.cons (GoMutate "_" (GoVar elemVar)) loopRes.stmts)
             , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
             ]
      pure
        { stmts: rInit.stmts <> rArr.stmts <> cmpSetup.preStmts
        , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" arrSpec.arrParamTy ] blockStmts TypeValue) [ initBox, arrSpec.arrArgExpr ]
        , exprType: TypeValue
        , nextId: loopRes.nextId
        }

-- ---- 7. Let-bound Set.fromFoldable bulk construction & Data.Map.Internal.fromFoldableWith worker ----

extractArrayFoldl :: TcoExpr -> Maybe { stepArg :: TcoExpr, initArg :: TcoExpr, arrArg :: TcoExpr }
extractArrayFoldl expr = case collectGoSpine expr of
  Tuple fn spine -> case unwrapTcoExpr fn, getGoSpineArgs spine of
    _, [ step, init, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { stepArg: step, initArg: init, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ step, init, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, [ dict, step, init, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, _ -> Nothing

isEmptyMapOrSet :: String -> TcoExpr -> Boolean
isEmptyMapOrSet modNameStr expr =
  namedIn modNameStr "Data.Set" "empty" expr || namedIn modNameStr "Data.Map.Internal" "empty" expr

emitArrayToSet :: TranslateExpr -> ExprContext -> Int -> KeyOrd -> TcoExpr -> ExprResult
emitArrayToSet translate context@{ codegenStateRef, modNameStr } nextId kind arrArg =
  let
    rArr = translate (childContext context Nothing) nextId arrArg
    Tuple runtimeFn nativeArg = case kind of
      OrdInt ->
        let argExpr = case rArr.exprType of
              TypeNativeArray TypeInt64 -> rArr.expr
              _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray")
                [ boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType ]
        in Tuple "OrdMapFromIntArraySet" argExpr
      _ ->
        let argExpr = case rArr.exprType of
              TypeNativeArray TypeString -> rArr.expr
              _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray")
                [ boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType ]
        in Tuple "OrdMapFromStrArraySet" argExpr
  in
    { stmts: rArr.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") runtimeFn) [ nativeArg ]
    , exprType: TypeValue
    , nextId: rArr.nextId
    }

emitLetSetFromFoldable :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetSetFromFoldable translate context@{ modNameStr } nextId _mbIdent insertLvl binding body = do
  guard (not (isPureAdtMap context))
  kind <- case collectGoSpine binding of
    Tuple fn spine -> case getGoSpineArgs spine of
      [ ordArg ] | namedPrefixIn modNameStr "Data.Set" "insert" fn -> do
        k <- extractOrdKindIn context ordArg
        guard (k == OrdInt || k == OrdString)
        pure k
      _ -> Nothing
  { stepArg, initArg, arrArg } <- extractArrayFoldl body
  guard (isEmptyMapOrSet modNameStr initArg)
  { args: params, body: stepBody } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray params of
    [ Tuple _ mapLvl, Tuple _ elemLvl ] -> do
      let Tuple sFn sSpine = collectGoSpine stepBody
      guard (isLocalLevel insertLvl sFn)
      case getGoSpineArgs sSpine of
        [ aArg, mArg ] | isLocalLevel elemLvl aArg && isLocalLevel mapLvl mArg ->
          Just (emitArrayToSet translate context nextId kind arrArg)
        _ -> Nothing
    _ -> Nothing

analyzeLocalInsertWithOrd :: String -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) } -> Map.Map String KeyOrd
analyzeLocalInsertWithOrd modNameStr groups
  | modNameStr /= "Data_Map_Internal" = Map.empty
  | otherwise = Map.fromFoldable (Array.concatMap (Array.mapMaybe inspect <<< _.bindings) groups)
  where
  inspect (Tuple (Ident rawName) expr) = do
    guard (String.indexOf (Pattern "insertWith__") rawName == Just 0)
    abs <- extractUncurriedAbs expr
    let Tuple fn spine = collectGoSpine abs.body
    guard (namedIn modNameStr "Data.Map.Internal" "insertWithImpl" fn)
    cmpArg <- Array.index (getGoSpineArgs spine) 0
    kind <- extractOrdKind cmpArg
    guard (kind == OrdInt || kind == OrdString)
    pure (Tuple (sanitizeName rawName) kind)

fromFoldableWithWorker
  :: ExprContext
  -> Map.Map String KeyOrd
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> TcoExpr
  -> Maybe ExprResult
fromFoldableWithWorker context@{ codegenStateRef, modNameStr } localInsertWithOrd ident params resultType body = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  guard (String.indexOf (Pattern "fromFoldableWith__") ident == Just 0 && resultType == TypeValue)
  Tuple combName arrParam <- case params of
    [ Tuple c TypeValue, a ] -> Just (Tuple c a)
    _ -> Nothing
  let Tuple arrName arrTy = arrParam
  { fLvl, insertWithTarget, foldBody } <- case unwrapTcoExpr body of
    Let _ fLvl fBind fRest -> do
      let Tuple iFn iSpine = collectGoSpine fBind
      iTarget <- qualifiedTarget iFn
      -- Verify flip combArg
      case getGoSpineArgs iSpine of
        [ flipFn ] -> case unwrapTcoExpr flipFn of
          Abs fp fb ->
            let g = collectCurriedAbs fp fb
            in case NEA.toArray g.args of
              [ Tuple _ bLvl, Tuple _ aLvl ] ->
                let Tuple cFn cSpine = collectGoSpine g.body
                in case unwrapTcoExpr cFn, getGoSpineArgs cSpine of
                  Local cIdent cLvl, [ aArg, bArg ]
                    | localId cIdent cLvl == combName && isLocalLevel aLvl aArg && isLocalLevel bLvl bArg ->
                        Just { fLvl, insertWithTarget: iTarget, foldBody: fRest }
                  _, _ -> Nothing
              _ -> Nothing
          _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  kind <- Map.lookup (sanitizeName insertWithTarget.name) localInsertWithOrd
  { stepArg, initArg, arrArg } <- extractArrayFoldl foldBody
  guard (isEmptyMapOrSet modNameStr initArg)
  case unwrapTcoExpr arrArg of
    Local aIdent aLvl | localId aIdent aLvl == arrName -> pure unit
    _ -> Nothing
  { args: sParams, body: sBody } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray sParams of
    [ Tuple _ mLvl, Tuple _ pairLvl ] -> do
      let Tuple callFn callSpine = collectGoSpine sBody
      guard (isLocalLevel fLvl callFn)
      case getGoSpineArgs callSpine of
        [ kAcc, vAcc, mArg ]
          | isLocalLevel mLvl mArg && isTupleField pairLvl 0 kAcc && isTupleField pairLvl 1 vAcc -> do
              let
                combClosure = GoFuncBlock [ Tuple "_newV" TypeValue, Tuple "_oldV" TypeValue ]
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar combName, GoVar "_newV", GoVar "_oldV" ]) ]
                  TypeValue
              case kind, arrTy of
                OrdString, TypeNativeArray (TypeStructPointer ptr)
                  | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
                      [ TypeString, vGoTy ] ->
                        let
                          vExpr = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V1") vGoTy
                          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                            [ rawGo ("_p := " <> arrName <> "[_i]")
                            , GoAssign "_v" vExpr
                            , GoReturn (rawGo "_p.V0, _v")
                            ] (TypeInterface "(string, gopurs_runtime.Value)")
                        in Just
                          { stmts: StmtEmpty
                          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFromPairsStrWith")
                              [ GoCall (GoVar "len") [ GoVar arrName ], getFn, combClosure ]
                          , exprType: TypeValue
                          , nextId: 0
                          }
                      _ -> Nothing
                OrdInt, TypeNativeArray (TypeStructPointer ptr)
                  | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
                      [ TypeInt64, vGoTy ] ->
                        let
                          vExpr = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V1") vGoTy
                          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                            [ rawGo ("_p := " <> arrName <> "[_i]")
                            , GoAssign "_v" vExpr
                            , GoReturn (rawGo "_p.V0, _v")
                            ] (TypeInterface "(int64, gopurs_runtime.Value)")
                        in Just
                          { stmts: StmtEmpty
                          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFromPairsIntWith")
                              [ GoCall (GoVar "len") [ GoVar arrName ], getFn, combClosure ]
                          , exprType: TypeValue
                          , nextId: 0
                          }
                      _ -> Nothing
                _, TypeValue ->
                  let
                    Tuple helperName kRet = case kind of
                      OrdInt -> Tuple "OrdMapFromPairsIntWith" (Tuple "int64" "_p.V0.IntVal")
                      _ -> Tuple "OrdMapFromPairsStrWith" (Tuple "string" "_p.V0.StrVal()")
                    Tuple kTyStr kRead = kRet
                    block = GoCall (GoFuncBlock []
                      [ rawGo ("_vals := gopurs_runtime.ArrayValues(" <> arrName <> ")")
                      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                          [ GoCall (GoVar "len") [ GoVar "_vals" ]
                          , GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                              [ rawGo "_p := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_vals[_i].UnsafePtr)"
                              , GoReturn (rawGo (kRead <> ", _p.V1"))
                              ] (TypeInterface ("(" <> kTyStr <> ", gopurs_runtime.Value)"))
                          , combClosure
                          ])
                      ] TypeValue) []
                  in Just { stmts: StmtEmpty, expr: block, exprType: TypeValue, nextId: 0 }
                _, _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  where
  isTupleField pairLvl idx expr = case unwrapTcoExpr expr of
    Accessor base (GetCtorField _ _ _ (Ident "Tuple") _ fIdx) -> fIdx == idx && isLocalLevel pairLvl base
    _ -> false

-- ---- 8. O(1)/O(log_32 N) Data.Map.Internal.findMin / findMax workers ----

findMinMaxWorker
  :: ExprContext
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> Maybe ExprResult
findMinMaxWorker context@{ codegenStateRef, modNameStr } ident params resultType = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  isMin <-
    if ident == "findMin" || String.indexOf (Pattern "findMin__") ident == Just 0 then Just true
    else if ident == "findMax" || String.indexOf (Pattern "findMax__") ident == Just 0 then Just false
    else Nothing
  mParam <- case params of
    [ Tuple p TypeValue ] -> Just p
    _ -> Nothing
  case resultType of
    TypeStructValue "Data.Maybe.Maybe" [ recTy@(TypeRecord fields), TypeBool ] -> do
      Tuple _ kTy <- Array.find (\(Tuple k _) -> k == "key") fields
      Tuple _ vTy <- Array.find (\(Tuple k _) -> k == "value") fields
      let
        mbTypedSpec = case kTy of
          TypeInt64 -> typedMapValSpecForGoType context vTy
          _ -> Nothing
        block = case mbTypedSpec of
          Just spec ->
            let
              helperName = if isMin then "OrdMapFindMinIntTyped" else "OrdMapFindMaxIntTyped"
              orderedProps = map (\(Tuple fieldName _) ->
                if fieldName == "key" then Tuple fieldName (GoVar "_k") else Tuple fieldName (GoVar "_v")) fields
              recExpr = GoRecordDict recTy orderedProps
              justVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] [ recExpr, rawGo "true" ]
              nothingVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] []
            in
              GoCall (GoFuncBlock []
                [ GoAssign "_unbox" spec.unboxFn
                , rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ", _unbox)")
                , GoIfElse (rawGo "!_ok") [ GoReturn nothingVal ] []
                , GoReturn justVal
                ] resultType) []
          Nothing ->
            let
              Tuple helperName kSourceTy = case kTy of
                TypeInt64 -> Tuple (if isMin then "OrdMapFindMinInt" else "OrdMapFindMaxInt") TypeInt64
                _ -> Tuple (if isMin then "OrdMapFindMin" else "OrdMapFindMax") TypeValue
              kCoerced = coerceGoExpr codegenStateRef modNameStr (GoVar "_k") kSourceTy kTy
              vCoerced = coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy
              orderedProps = map (\(Tuple fieldName _) ->
                if fieldName == "key" then Tuple fieldName kCoerced else Tuple fieldName vCoerced) fields
              recExpr = GoRecordDict recTy orderedProps
              justVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] [ recExpr, rawGo "true" ]
              nothingVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] []
            in
              GoCall (GoFuncBlock []
                [ rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ")")
                , GoIfElse (rawGo "!_ok") [ GoReturn nothingVal ] []
                , GoReturn justVal
                ] resultType) []
      pure { stmts: StmtEmpty, expr: block, exprType: resultType, nextId: 0 }
    TypeValue ->
      let
        helperName = if isMin then "OrdMapFindMin" else "OrdMapFindMax"
        recTy = TypeRecord [ Tuple "key" TypeValue, Tuple "value" TypeValue ]
        recBox = boxGoExpr codegenStateRef modNameStr
          (GoRecordDict recTy [ Tuple "key" (GoVar "_k"), Tuple "value" (GoVar "_v") ]) recTy
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
        justVal = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ recBox, rawGo "true" ]
        nothingVal = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] []
        block = GoCall (GoFuncBlock []
          [ rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ")")
          , GoIfElse (rawGo "!_ok") [ GoReturn nothingVal ] []
          , GoReturn justVal
          ] maybeStructTy) []
      in Just { stmts: StmtEmpty, expr: block, exprType: maybeStructTy, nextId: 0 }
    _ -> Nothing

-- ---- 9. Direct Array.fromFoldable over Map / Set (OrdMapValues / OrdMapKeys) ----

emitFromFoldableCurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromFoldableCurried translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Data.Array" "fromFoldable" fn)
  Tuple helperName mapArg <- case args of
    [ dict, m ]
      | named "Data.Map.Internal" "foldableMap" dict -> Just (Tuple "OrdMapValues" m)
      | named "Data.Set" "foldableSet" dict -> Just (Tuple "OrdMapKeys" m)
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  case helperName of
    "OrdMapValues" -> case typedMapValSpec context mapArg of
      Just spec ->
        pure
          { stmts: rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapValuesTyped") [ mBox, spec.unboxFn ]
          , exprType: TypeNativeArray spec.goType
          , nextId: rm.nextId
          }
      Nothing ->
        pure
          { stmts: rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
          , exprType: TypeNativeArray TypeValue
          , nextId: rm.nextId
          }
    _ ->
      pure
        { stmts: rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
        , exprType: TypeNativeArray TypeValue
        , nextId: rm.nextId
        }

-- ---- 9b. Direct Data.Map.Internal.eqImpl (OrdMapEq / OrdMapEqStr / OrdMapEqInt) ----

emitEq :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEq translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedIn modNameStr "Data.Map.Internal" "eqImpl" fn)
  { eqKArg, eqVArg, m1Arg, m2Arg } <- case args of
    [ eqK, eqV, m1, m2 ] -> Just { eqKArg: eqK, eqVArg: eqV, m1Arg: m1, m2Arg: m2 }
    _ -> Nothing
  let
    isStrEq e =
      named "Data.Eq" "eqStringImpl" e
        || case unwrapTcoExpr e of
            Accessor d (GetProp "eq") -> named "Data.Eq" "eqString" d
            Abs ps body -> case NEA.toArray (collectCurriedAbs ps body).args of
              [ Tuple _ l1, Tuple _ l2 ] -> case unwrapTcoExpr (collectCurriedAbs ps body).body of
                PrimOp (Op2 (OpStringOrd OpEq) a b) ->
                  (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
                _ -> false
              _ -> false
            UncurriedAbs [ Tuple _ l1, Tuple _ l2 ] body -> case unwrapTcoExpr body of
              PrimOp (Op2 (OpStringOrd OpEq) a b) ->
                (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
              _ -> false
            _ -> false
    isIntEq e =
      named "Data.Eq" "eqIntImpl" e
        || case unwrapTcoExpr e of
            Accessor d (GetProp "eq") -> named "Data.Eq" "eqInt" d
            Abs ps body -> case NEA.toArray (collectCurriedAbs ps body).args of
              [ Tuple _ l1, Tuple _ l2 ] -> case unwrapTcoExpr (collectCurriedAbs ps body).body of
                PrimOp (Op2 (OpIntOrd OpEq) a b) ->
                  (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
                _ -> false
              _ -> false
            UncurriedAbs [ Tuple _ l1, Tuple _ l2 ] body -> case unwrapTcoExpr body of
              PrimOp (Op2 (OpIntOrd OpEq) a b) ->
                (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
              _ -> false
            _ -> false
  if isStrEq eqKArg then
    let
      rv = translate (childContext context Nothing) nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEqStr") [ eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }
  else if isIntEq eqKArg then
    let
      rv = translate (childContext context Nothing) nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEqInt") [ eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }
  else
    let
      rk = translate (childContext context Nothing) nextId eqKArg
      rv = translate (childContext context Nothing) rk.nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqKBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rk.stmts <> rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEq") [ eqKBox, eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }

emitUncurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUncurried translate context@{ codegenStateRef, modNameStr } nextId fn args
  | isPureAdtMap context = Nothing
  | otherwise = do
      guard (named "Data.Array" "fromFoldableImpl" fn)
      Tuple foldrArg mapArg <- case args of
        [ f, m ] -> Just (Tuple f m)
        _ -> Nothing
      helperName <- matchMapOrSetFoldr foldrArg
      let
        rm = translate (childContext context Nothing) nextId mapArg
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      case helperName of
        "OrdMapValues" -> case typedMapValSpec context mapArg of
          Just spec ->
            pure
              { stmts: rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapValuesTyped") [ mBox, spec.unboxFn ]
              , exprType: TypeNativeArray spec.goType
              , nextId: rm.nextId
              }
          Nothing ->
            pure
              { stmts: rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
              , exprType: TypeNativeArray TypeValue
              , nextId: rm.nextId
              }
        _ ->
          pure
            { stmts: rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
            , exprType: TypeNativeArray TypeValue
            , nextId: rm.nextId
            }
  where
  matchMapOrSetFoldr expr = case unwrapTcoExpr expr of
    Accessor dict (GetProp "foldr")
      | named "Data.Map.Internal" "foldableMap" dict -> Just "OrdMapValues"
      | named "Data.Set" "foldableSet" dict -> Just "OrdMapKeys"
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ Tuple _ fLvl, Tuple _ zLvl, Tuple _ mLvl ] ->
          let Tuple innerFn innerSpine = collectGoSpine grouped.body
          in case getGoSpineArgs innerSpine of
            [ stepArg, zArg, mArg ]
              | named "Data.Map.Internal" "foldrImpl" innerFn && isLocalLevel zLvl zArg && isLocalLevel mLvl mArg ->
                  case unwrapTcoExpr stepArg of
                    Abs sp sb ->
                      let sg = collectCurriedAbs sp sb
                      in case NEA.toArray sg.args of
                        [ Tuple _ accLvl, Tuple _ kLvl, Tuple _ vLvl ] ->
                          let Tuple appFn appSpine = collectGoSpine sg.body
                          in case getGoSpineArgs appSpine of
                            [ arg0, arg1 ] | isLocalLevel fLvl appFn && isLocalLevel accLvl arg1 ->
                              if isLocalLevel vLvl arg0 then Just "OrdMapValues"
                              else if isLocalLevel kLvl arg0 then Just "OrdMapKeys"
                              else Nothing
                            _ -> Nothing
                        _ -> Nothing
                    _ -> Nothing
            _ -> Nothing
        _ -> Nothing
    _ -> Nothing

-- ---- 10. Direct Data.Map.Internal.toUnfoldable__* worker (single O(N) pass) ----

toUnfoldableWorker
  :: ExprContext
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> Maybe ExprResult
toUnfoldableWorker context@{ codegenStateRef, modNameStr } ident params resultType = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  guard (String.indexOf (Pattern "toUnfoldable__") ident == Just 0)
  mParam <- case params of
    [ Tuple p TypeValue ] -> Just p
    _ -> Nothing
  Tuple kTy vTy <- case resultType of
    TypeNativeArray (TypeStructPointer ptr)
      | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
          [ k, v ] -> Just (Tuple k v)
          _ -> Nothing
    _ -> Nothing
  let
    tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ kTy, vTy ]
    isTypedVal = case vTy of
      TypeRecord _ -> true
      TypeStructValue _ _ -> true
      TypeNativeArray _ -> true
      TypeStructPointer _ -> true
      _ -> false
    unboxFn = GoFuncBlock [ Tuple "_v" TypeValue ] [ GoReturn (coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy) ] vTy
    itemsStmts = case kTy of
      TypeInt64 | isTypedVal ->
        [ GoAssign "_unbox" unboxFn
        , rawGo ("_items := gopurs_runtime.OrdMapItemsIntTyped(" <> mParam <> ", _unbox)")
        ]
      TypeString | isTypedVal ->
        [ GoAssign "_unbox" unboxFn
        , rawGo ("_items := gopurs_runtime.OrdMapItemsStrTyped(" <> mParam <> ", _unbox)")
        ]
      _ ->
        [ rawGo ("_items := gopurs_runtime.OrdMapItems(" <> mParam <> ")") ]
    kExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar "_it") "Key"
      TypeString | isTypedVal -> GoSelector (GoVar "_it") "Key"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_it") "Key") TypeValue kTy
    vExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar "_it") "Val"
      TypeString | isTypedVal -> GoSelector (GoVar "_it") "Val"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_it") "Val") TypeValue vTy
    block = GoCall (GoFuncBlock []
      (itemsStmts <>
        [ GoAssign "_nodes" (GoCall (GoVar "make") [ rawGo ("[]" <> tupleStructStr), GoCall (GoVar "len") [ GoVar "_items" ] ])
        , GoAssign "_out" (GoCall (GoVar "make") [ rawGo (goTypeToStr resultType), GoCall (GoVar "len") [ GoVar "_items" ] ])
        , GoForRange "_i, _it := range _items"
            [ rawGo "_nodes[_i].Rc = 1"
            , GoMutate "_nodes[_i].V0" kExpr
            , GoMutate "_nodes[_i].V1" vExpr
            , rawGo "_out[_i] = &_nodes[_i]"
            ]
        , GoReturn (GoVar "_out")
        ]) resultType) []
  pure { stmts: StmtEmpty, expr: block, exprType: resultType, nextId: 0 }

-- | Rewrite top-level `GoReturn` statements of an inline map-values callback
-- | into in-place slot updates (`_slots[_i].Val = e; continue`), eliding both
-- | copy and GC write barrier when the branch returns the input parameter
-- | unchanged (`return vVar` -> `continue`). Fails closed on inner loops or
-- | raw `return` statements.
rewriteSlotReturns :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteSlotReturns vVar slotVal = goArr
  where
  goArr ss = Foldable.foldl
    (\mbAcc s -> do
      acc <- mbAcc
      s' <- goStmt s
      pure (acc <> s'))
    (Just [])
    ss
  goStmt = case _ of
    GoReturn (GoVar v) | v == vVar -> Just [ rawGo "continue" ]
    GoReturn e -> Just [ GoMutate slotVal e, rawGo "continue" ]
    GoBlock inner -> map (\ss -> [ GoBlock ss ]) (goArr inner)
    GoIfElse c y n -> do
      y' <- goArr y
      n' <- goArr n
      Just [ GoIfElse c y' n' ]
    GoFor _ _ -> Nothing
    GoForRange _ _ -> Nothing
    GoRaw code ->
      let t = String.trim code.text
      in if t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing then Nothing
         else Just [ GoRaw code ]
    other -> Just [ other ]

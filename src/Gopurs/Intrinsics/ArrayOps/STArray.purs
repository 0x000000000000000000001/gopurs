module Gopurs.Intrinsics.ArrayOps.STArray
  ( emitEffectST
  , emitBindST
  , emitLetBindST
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractExprFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, LocalEnv, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Effects.ImmediateEffectCombinators as ImmediateEffectCombinators
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..)) as CoreFn
import PureScript.Backend.Optimizer.CoreFn (ExprType(ADT, Boolean, Int, Number, String), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendOperator(Op1), BackendOperator1(OpIsTag), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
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

isNamedComparator :: String -> String -> TcoExpr -> Boolean
isNamedComparator dictName implName expr = case unwrapTcoExpr expr of
  Accessor dict (GetProp "compare") -> named "Data.Ord" dictName dict
  _ ->
    let Tuple fn spine = collectGoSpine expr
    in (named "Data.Ord" "compare" fn && case getGoSpineArgs spine of
          [ dict ] -> named "Data.Ord" dictName dict
          _ -> false)
      || ArraySort.isCanonicalOrdImpl implName expr

stSortFnFromOrd :: TcoExpr -> Maybe String
stSortFnFromOrd dict
  | named "Data.Ord" "ordInt" dict = Just "STArraySortInt"
  | named "Data.Ord" "ordString" dict = Just "STArraySortString"
  | named "Data.Ord" "ordNumber" dict = Just "STArraySortFloat"
  | otherwise = Nothing

stSortFnFromComp :: TcoExpr -> Maybe String
stSortFnFromComp comp
  | ArraySort.intComparator comp = Just "STArraySortInt"
  | isNamedComparator "ordString" "ordStringImpl" comp = Just "STArraySortString"
  | isNamedComparator "ordNumber" "ordNumberImpl" comp = Just "STArraySortFloat"
  | otherwise = Nothing

isTypedRecordGo :: GoType -> Boolean
isTypedRecordGo = case _ of
  TypeRecord fields -> Array.all (DirectEffects.isNoFuncDirectType <<< snd) fields
  _ -> false

boxElemFn :: ExprContext -> GoType -> GoExpr
boxElemFn { codegenStateRef, modNameStr } elemGo =
  GoFuncLit [ Tuple "_stElem" elemGo ] [] (boxGoExpr codegenStateRef modNameStr (GoVar "_stElem") elemGo) TypeValue

unboxElemFn :: ExprContext -> GoType -> GoExpr
unboxElemFn { codegenStateRef, modNameStr } elemGo =
  GoFuncLit [ Tuple "_stVal" TypeValue ] [] (coerceGoExpr codegenStateRef modNameStr (GoVar "_stVal") TypeValue elemGo) elemGo

classifySTArrayElem :: ExprContext -> CoreFn.ExprType -> Maybe GoType
classifySTArrayElem context@{ modNameStr } = case _ of
  Int -> Just TypeInt64
  Number -> Just TypeFloat64
  Boolean -> Just TypeBool
  String -> Just TypeString
  ty -> case goTypeOf context.metadata modNameStr ty of
    TypeInt64 -> Just TypeInt64
    TypeFloat64 -> Just TypeFloat64
    TypeBool -> Just TypeBool
    TypeString -> Just TypeString
    gt | isTypedRecordGo gt -> Just gt
    _ -> Nothing

resolveExprTypeDeep :: ExprContext -> TcoExpr -> CoreFn.ExprType
resolveExprTypeDeep context expr = case getExprType expr of
  CoreFn.Any -> case unwrapTcoExpr expr of
    Local ident lvl -> case Map.lookup (localId ident lvl) context.localExprTypes of
      Just ty -> ty
      Nothing -> CoreFn.Any
    Accessor obj (GetProp prop) ->
      case lookupRecordFieldType prop (resolveExprTypeDeep context obj) of
        Just fieldTy -> fieldTy
        Nothing -> CoreFn.Any
    _ -> CoreFn.Any
  ty -> ty

lookupRecordFieldType :: String -> CoreFn.ExprType -> Maybe CoreFn.ExprType
lookupRecordFieldType prop = go
  where
  go = case _ of
    CoreFn.Record row -> go row
    CoreFn.Row fields tail -> case Array.find (\p -> fst p == prop) fields of
      Just (Tuple _ ty) -> Just ty
      Nothing -> tail >>= go
    CoreFn.ForAll _ inner -> go inner
    CoreFn.ConstrainedType _ inner -> go inner
    _ -> Nothing

stArrayElemFromArr :: ExprContext -> TcoExpr -> Maybe CoreFn.ExprType
stArrayElemFromArr context arrExpr =
  let
    fromArrType = case _ of
      ADT "Data.Array.ST.STArray" _ [ _, elem ] -> Just elem
      CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ [ _ ]) [ elem ] -> Just elem
      CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ []) [ _, elem ] -> Just elem
      CoreFn.ForAll _ inner -> fromArrType inner
      CoreFn.ConstrainedType _ inner -> fromArrType inner
      _ -> Nothing
  in fromArrType (resolveExprTypeDeep context arrExpr)

stArrayElemGo :: ExprContext -> TcoExpr -> TcoExpr -> Maybe GoType
stArrayElemGo context arrExpr justExpr =
  let
    fromJust = case extractExprFuncType (getExprType justExpr) of
      Just { fArgs: [ elem ] } -> Just elem
      _ -> Nothing
  in case stArrayElemFromArr context arrExpr >>= classifySTArrayElem context of
    Just gt -> Just gt
    Nothing -> fromJust >>= classifySTArrayElem context

stArrayPartialElemGo :: ExprContext -> TcoExpr -> TcoExpr -> Maybe GoType
stArrayPartialElemGo context arrExpr fnExpr =
  let
    fromSTFn2 = case _ of
      ADT "Control.Monad.ST.Uncurried.STFn2" _ [ _, _, _, ret ] -> Just ret
      CoreFn.TypeApp (ADT "Control.Monad.ST.Uncurried.STFn2" _ _) [ _, _, _, ret ] -> Just ret
      CoreFn.ForAll _ inner -> fromSTFn2 inner
      CoreFn.ConstrainedType _ inner -> fromSTFn2 inner
      _ -> Nothing
    fromFnRet = case fromSTFn2 (getExprType fnExpr) of
      Just r -> Just r
      Nothing -> case extractExprFuncType (getExprType fnExpr) of
        Just { fRet } -> DirectEffects.effectInnerType fRet
        Nothing -> Nothing
  in case stArrayElemFromArr context arrExpr >>= classifySTArrayElem context of
    Just gt -> Just gt
    Nothing -> fromFnRet >>= classifySTArrayElem context

matchReplicate :: TcoExpr -> Maybe (Tuple TcoExpr TcoExpr)
matchReplicate expr = case unwrapTcoExpr expr of
  UncurriedApp rFn [ countArg, valArg ] | named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
  _ ->
    let Tuple rFn rSpine = collectGoSpine expr
    in case getGoSpineArgs rSpine of
      [ countArg, valArg ] | named "Data.Array" "replicate" rFn || named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
      _ -> Nothing

matchRange :: TcoExpr -> Maybe (Tuple TcoExpr TcoExpr)
matchRange expr = case unwrapTcoExpr expr of
  UncurriedApp rFn [ loArg, hiArg ] | named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
  _ ->
    let Tuple rFn rSpine = collectGoSpine expr
    in case getGoSpineArgs rSpine of
      [ loArg, hiArg ] | named "Data.Array" "range" rFn || named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
      _ -> Nothing

rtCall :: String -> GoExpr
rtCall fnName = GoSelector (GoVar "gopurs_runtime") fnName

-- ---- Direct Data.Array.ST uncurried effect calls ----

emitEffectST :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEffectST translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget fn
  case target.mbMod of
    Just (ModuleName "Data.Array.ST.Partial") ->
      case target.name, args of
        "peekImpl", [ idx, arr ] ->
          Just (emitSTPartialPeek translate context nextId fn idx arr)
        "pokeImpl", [ idx, val, arr ] ->
          Just (emitSTPartialPoke translate context nextId idx val arr)
        _, _ -> Nothing
    Just (ModuleName "Data.Array.ST") -> do
      let
        tr1 a = translate (childContext context Nothing) nextId a
        box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
        asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
      case target.name, args of
        "newImpl", [] ->
          Just { stmts: StmtEmpty, expr: GoCall (rtCall "STArrayNew") [], exprType: TypeValue, nextId }
        "new", [] ->
          Just { stmts: StmtEmpty, expr: GoCall (rtCall "STArrayNew") [], exprType: TypeValue, nextId }
        "thawImpl", [ xs ] ->
          Just (emitSTThaw translate context nextId xs)
        "unsafeThawImpl", [ xs ] ->
          Just (emitSTUnsafeThaw translate context nextId xs)
        "freezeImpl", [ arr ] ->
          let r = tr1 arr
          in Just { stmts: r.stmts, expr: GoCall (rtCall "STArrayFreeze") [ box r ], exprType: TypeValue, nextId: r.nextId }
        "unsafeFreezeImpl", [ arr ] ->
          let r = tr1 arr
          in Just { stmts: r.stmts, expr: GoCall (rtCall "STArrayUnsafeFreeze") [ box r ], exprType: TypeValue, nextId: r.nextId }
        "cloneImpl", [ arr ] ->
          let r = tr1 arr
          in Just { stmts: r.stmts, expr: GoCall (rtCall "STArrayClone") [ box r ], exprType: TypeValue, nextId: r.nextId }
        "lengthImpl", [ arr ] ->
          let r = tr1 arr
          in Just { stmts: r.stmts, expr: GoCall (rtCall "STArrayLength") [ box r ], exprType: TypeInt64, nextId: r.nextId }
        "pushImpl", [ val, arr ] ->
          Just (emitSTPush translate context nextId val arr)
        "pokeImpl", [ idx, val, arr ] ->
          Just (emitSTPoke translate context nextId idx val arr)
        "peekImpl", [ justFn, nothingVal, idx, arr ] | isCanonicalJust justFn && isCanonicalNothing nothingVal ->
          Just (emitSTPeek translate context nextId justFn idx arr)
        "popImpl", [ justFn, nothingVal, arr ] | isCanonicalJust justFn && isCanonicalNothing nothingVal ->
          Just (emitSTPop translate context nextId justFn arr)
        "spliceImpl", [ start, count, xs, arr ] ->
          let
            rs = translate (childContext context Nothing) nextId start
            rc = translate (childContext context Nothing) rs.nextId count
            rx = translate (childContext context Nothing) rc.nextId xs
            ra = translate (childContext context Nothing) rx.nextId arr
          in Just
            { stmts: rs.stmts <> rc.stmts <> rx.stmts <> ra.stmts
            , expr: GoCall (rtCall "STArraySplice") [ asInt rs, asInt rc, box rx, box ra ]
            , exprType: TypeValue
            , nextId: ra.nextId
            }
        "sortByImpl", [ comp, toInt, arr ] -> do
          sortFn <- stSortFnFromComp comp
          conv <- ArraySort.staticOrderingConversion toInt
          guard (conv.lt < 0 && conv.eq == 0 && conv.gt > 0)
          let r = tr1 arr
          pure { stmts: r.stmts, expr: GoCall (rtCall sortFn) [ box r ], exprType: TypeValue, nextId: r.nextId }
        _, _ -> Nothing
    _ -> Nothing

emitSTUnsafeThaw :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
emitSTUnsafeThaw translate context@{ codegenStateRef, modNameStr } nextId xs =
  let
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
  in case matchReplicate xs of
    Just (Tuple countArg valArg) ->
      let
        rc = translate (childContext context Nothing) nextId countArg
        rv = translate (childContext context Nothing) rc.nextId valArg
        callExpr = case rv.exprType of
          TypeInt64 -> GoCall (rtCall "STArrayReplicateInt") [ asInt rc, rv.expr ]
          TypeFloat64 -> GoCall (rtCall "STArrayReplicateFloat") [ asInt rc, rv.expr ]
          TypeBool -> GoCall (rtCall "STArrayReplicateBool") [ asInt rc, rv.expr ]
          TypeString -> GoCall (rtCall "STArrayReplicateString") [ asInt rc, rv.expr ]
          elemGo | isTypedRecordGo elemGo ->
            GoCall (GoTypeApply (rtCall "STArrayReplicateTyped") [ elemGo ]) [ asInt rc, rv.expr, boxElemFn context elemGo ]
          _ -> GoCall (rtCall "STArrayReplicate") [ asInt rc, box rv ]
      in { stmts: rc.stmts <> rv.stmts, expr: callExpr, exprType: TypeValue, nextId: rv.nextId }
    Nothing -> case matchRange xs of
      Just (Tuple loArg hiArg) ->
        let
          rl = translate (childContext context Nothing) nextId loArg
          rh = translate (childContext context Nothing) rl.nextId hiArg
        in { stmts: rl.stmts <> rh.stmts, expr: GoCall (rtCall "STArrayRangeInt") [ asInt rl, asInt rh ], exprType: TypeValue, nextId: rh.nextId }
      Nothing ->
        let
          r = translate (childContext context Nothing) nextId xs
          callExpr = case r.exprType of
            TypeNativeArray TypeInt64 ->
              GoCall (rtCall "STArrayUnsafeThawInts") [ r.expr ]
            TypeNativeArray TypeFloat64 ->
              GoCall (rtCall "STArrayUnsafeThawFloats") [ r.expr ]
            TypeNativeArray TypeBool ->
              GoCall (rtCall "STArrayUnsafeThawBools") [ r.expr ]
            TypeNativeArray TypeString ->
              GoCall (rtCall "STArrayUnsafeThawStrings") [ r.expr ]
            TypeNativeArray elemGo | isTypedRecordGo elemGo ->
              GoCall (GoTypeApply (rtCall "STArrayUnsafeThawTyped") [ elemGo ]) [ r.expr, boxElemFn context elemGo ]
            _ -> GoCall (rtCall "STArrayUnsafeThaw") [ box r ]
        in { stmts: r.stmts, expr: callExpr, exprType: TypeValue, nextId: r.nextId }

emitSTThaw :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
emitSTThaw translate context@{ codegenStateRef, modNameStr } nextId xs =
  let
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
  in case matchReplicate xs of
    Just (Tuple countArg valArg) ->
      let
        rc = translate (childContext context Nothing) nextId countArg
        rv = translate (childContext context Nothing) rc.nextId valArg
        callExpr = case rv.exprType of
          TypeInt64 -> GoCall (rtCall "STArrayReplicateInt") [ asInt rc, rv.expr ]
          TypeFloat64 -> GoCall (rtCall "STArrayReplicateFloat") [ asInt rc, rv.expr ]
          TypeBool -> GoCall (rtCall "STArrayReplicateBool") [ asInt rc, rv.expr ]
          TypeString -> GoCall (rtCall "STArrayReplicateString") [ asInt rc, rv.expr ]
          elemGo | isTypedRecordGo elemGo ->
            GoCall (GoTypeApply (rtCall "STArrayReplicateTyped") [ elemGo ]) [ asInt rc, rv.expr, boxElemFn context elemGo ]
          _ -> GoCall (rtCall "STArrayReplicate") [ asInt rc, box rv ]
      in { stmts: rc.stmts <> rv.stmts, expr: callExpr, exprType: TypeValue, nextId: rv.nextId }
    Nothing -> case matchRange xs of
      Just (Tuple loArg hiArg) ->
        let
          rl = translate (childContext context Nothing) nextId loArg
          rh = translate (childContext context Nothing) rl.nextId hiArg
        in { stmts: rl.stmts <> rh.stmts, expr: GoCall (rtCall "STArrayRangeInt") [ asInt rl, asInt rh ], exprType: TypeValue, nextId: rh.nextId }
      Nothing ->
        let
          r = translate (childContext context Nothing) nextId xs
          callExpr = case r.exprType of
            TypeNativeArray TypeInt64 ->
              GoCall (rtCall "STArrayThawInts") [ r.expr ]
            TypeNativeArray TypeFloat64 ->
              GoCall (rtCall "STArrayThawFloats") [ r.expr ]
            TypeNativeArray TypeBool ->
              GoCall (rtCall "STArrayThawBools") [ r.expr ]
            TypeNativeArray TypeString ->
              GoCall (rtCall "STArrayThawStrings") [ r.expr ]
            TypeNativeArray elemGo | isTypedRecordGo elemGo ->
              GoCall (GoTypeApply (rtCall "STArrayThawTyped") [ elemGo ]) [ r.expr, boxElemFn context elemGo ]
            _ -> GoCall (rtCall "STArrayThaw") [ box r ]
        in { stmts: r.stmts, expr: callExpr, exprType: TypeValue, nextId: r.nextId }

emitSTPush :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
emitSTPush translate context@{ codegenStateRef, modNameStr } nextId val arr =
  let
    rv = translate (childContext context Nothing) nextId val
    ra = translate (childContext context Nothing) rv.nextId arr
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    arrBoxed = box ra
    targetElem = case rv.exprType of
      TypeInt64 -> Just TypeInt64
      TypeFloat64 -> Just TypeFloat64
      TypeBool -> Just TypeBool
      TypeString -> Just TypeString
      elemGo | isTypedRecordGo elemGo -> Just elemGo
      _ -> stArrayElemFromArr context arr >>= classifySTArrayElem context
    suffix = show ra.nextId
    valVar = "__stPuVal_" <> suffix
    arrVar = "__stPuArr_" <> suffix
    lenVar = "__stPuN_" <> suffix
    isSimpleArg = case _ of
      GoVar _ -> true
      GoInt _ -> true
      GoString _ -> true
      _ -> false
    emitInlinePush valExpr fastCall slowCall =
      let
        Tuple valBind valRef =
          if isSimpleArg valExpr then Tuple StmtEmpty valExpr
          else Tuple (StmtLeaf (GoAssign valVar valExpr)) (GoVar valVar)
        Tuple arrBind arrRef =
          if isSimpleArg arrBoxed then Tuple StmtEmpty arrBoxed
          else Tuple (StmtLeaf (GoAssign arrVar arrBoxed)) (GoVar arrVar)
        pre = rv.stmts <> ra.stmts <> valBind <> arrBind
          <> StmtLeaf (GoAssign lenVar (fastCall arrRef valRef))
          <> StmtLeaf (GoIfElse (GoBinOp "<" (GoVar lenVar) (GoInt 0))
                [ GoMutate lenVar (slowCall arrRef valRef) ]
                [])
      in { stmts: pre, expr: GoVar lenVar, exprType: TypeInt64, nextId: ra.nextId + 1 }
  in case targetElem of
    Just TypeInt64 ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeInt64
      in emitInlinePush v
        (\a x -> GoCall (rtCall "STArrayPushIntFast") [ a, x ])
        (\a x -> GoCall (rtCall "STArrayPushInt") [ a, x ])
    Just TypeFloat64 ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeFloat64
      in emitInlinePush v
        (\a x -> GoCall (rtCall "STArrayPushFloatFast") [ a, x ])
        (\a x -> GoCall (rtCall "STArrayPushFloat") [ a, x ])
    Just TypeBool ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeBool
      in emitInlinePush v
        (\a x -> GoCall (rtCall "STArrayPushBoolFast") [ a, x ])
        (\a x -> GoCall (rtCall "STArrayPushBool") [ a, x ])
    Just TypeString ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeString
      in emitInlinePush v
        (\a x -> GoCall (rtCall "STArrayPushStringFast") [ a, x ])
        (\a x -> GoCall (rtCall "STArrayPushString") [ a, x ])
    Just elemGo | isTypedRecordGo elemGo ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType elemGo
      in emitInlinePush v
        (\a x -> GoCall (GoTypeApply (rtCall "STArrayPushTypedFast") [ elemGo ]) [ a, x ])
        (\a x -> GoCall (GoTypeApply (rtCall "STArrayPushTyped") [ elemGo ]) [ a, x, boxElemFn context elemGo ])
    _ ->
      emitInlinePush (box rv)
        (\a x -> GoCall (rtCall "STArrayPushFast") [ a, x ])
        (\a x -> GoCall (rtCall "STArrayPush") [ a, x ])

emitSTPoke :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitSTPoke translate context@{ codegenStateRef, modNameStr } nextId idx val arr =
  let
    ri = translate (childContext context Nothing) nextId idx
    rv = translate (childContext context Nothing) ri.nextId val
    rarr = translate (childContext context Nothing) rv.nextId arr
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    suffix = show rarr.nextId
    arrVar = "__stPoArr_" <> suffix
    idxVar = "__stPoIdx_" <> suffix
    valVar = "__stPoVal_" <> suffix
    slVar = "__stPoSl_" <> suffix
    okVar = "__stPoOk_" <> suffix
    targetElem = case rv.exprType of
      TypeInt64 -> Just TypeInt64
      TypeFloat64 -> Just TypeFloat64
      TypeBool -> Just TypeBool
      TypeString -> Just TypeString
      elemGo | isTypedRecordGo elemGo -> Just elemGo
      _ -> stArrayElemFromArr context arr >>= classifySTArrayElem context
    emitInlinePoke valExpr sliceFn slowCall =
      let
        pre = ri.stmts <> rv.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign valVar valExpr)
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := " <> sliceFn <> "(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate (slVar <> "[" <> idxVar <> "]") (GoVar valVar)
                , GoMutate okVar (rawGo "true")
                ]
                [ GoMutate okVar slowCall ])
      in { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }
  in case targetElem of
    Just TypeInt64 ->
      let
        slBVar = "__stPoSlB_" <> suffix
        sl64Var = "__stPoSl64_" <> suffix
        v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeInt64
        pre = ri.stmts <> rv.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign valVar v)
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := gopurs_runtime.STArrayInt32s(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> ")) && int64(int32(" <> valVar <> ")) == " <> valVar))
                [ GoMutate (slVar <> "[" <> idxVar <> "]") (GoCall (GoVar "int32") [ GoVar valVar ])
                , GoMutate okVar (rawGo "true")
                ]
                [ GoIfElse
                    (rawGo (slBVar <> " := gopurs_runtime.STArrayBytes(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slBVar <> ")) && uint64(" <> valVar <> ") <= 255"))
                    [ GoMutate (slBVar <> "[" <> idxVar <> "]") (GoCall (GoVar "byte") [ GoVar valVar ])
                    , GoMutate okVar (rawGo "true")
                    ]
                    [ GoIfElse
                        (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                        [ GoMutate (sl64Var <> "[" <> idxVar <> "]") (GoVar valVar)
                        , GoMutate okVar (rawGo "true")
                        ]
                        [ GoMutate okVar (GoCall (rtCall "STArrayPokeIntSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ]) ]
                    ]
                ])
      in { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }
    Just TypeFloat64 ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeFloat64
      in emitInlinePoke v "gopurs_runtime.STArrayFloats"
        (GoCall (rtCall "STArrayPokeFloatSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ])
    Just TypeBool ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeBool
      in emitInlinePoke v "gopurs_runtime.STArrayBools"
        (GoCall (rtCall "STArrayPokeBoolSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ])
    Just TypeString ->
      let v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType TypeString
      in emitInlinePoke v "gopurs_runtime.STArrayStrs"
        (GoCall (rtCall "STArrayPokeStringSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ])
    Just elemGo | isTypedRecordGo elemGo ->
      let
        tyStr = goTypeToStr elemGo
        v = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType elemGo
      in emitInlinePoke v ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
        (GoCall (GoTypeApply (rtCall "STArrayPokeTypedSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, GoVar valVar, boxElemFn context elemGo ])
    _ ->
      let
        pre = ri.stmts <> rv.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign valVar (box rv))
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := gopurs_runtime.STArrayVals(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate (slVar <> "[" <> idxVar <> "]") (GoVar valVar)
                , GoMutate okVar (rawGo "true")
                ]
                [ GoMutate okVar (GoCall (rtCall "STArrayPokeValueSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ]) ])
      in { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }

emitSTPeek :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitSTPeek translate context@{ codegenStateRef, modNameStr } nextId justFn idx arr =
  let
    ri = translate (childContext context Nothing) nextId idx
    rarr = translate (childContext context Nothing) ri.nextId arr
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    suffix = show rarr.nextId
    arrVar = "__stPkArr_" <> suffix
    idxVar = "__stPkIdx_" <> suffix
    slVar = "__stPkSl_" <> suffix
    resVar = "__stPkRes_" <> suffix
    emitInlinePeek elemGo sliceFn slowCall =
      let
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ elemGo, TypeBool ]
        structStr = goTypeToStr maybeStructTy
        pre = ri.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> resVar <> " " <> structStr))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := " <> sliceFn <> "(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate resVar (rawGo (structStr <> "{" <> slVar <> "[" <> idxVar <> "], true}")) ]
                [ GoMutate resVar slowCall ])
      in { stmts: pre, expr: GoVar resVar, exprType: maybeStructTy, nextId: rarr.nextId + 1 }
  in case stArrayElemGo context arr justFn of
    Just TypeInt64 ->
      let
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeInt64, TypeBool ]
        structStr = goTypeToStr maybeStructTy
        slBVar = "__stPkSlB_" <> suffix
        sl64Var = "__stPkSl64_" <> suffix
        pre = ri.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> resVar <> " " <> structStr))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := gopurs_runtime.STArrayInt32s(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate resVar (rawGo (structStr <> "{int64(" <> slVar <> "[" <> idxVar <> "]), true}")) ]
                [ GoIfElse
                    (rawGo (slBVar <> " := gopurs_runtime.STArrayBytes(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slBVar <> "))"))
                    [ GoMutate resVar (rawGo (structStr <> "{int64(" <> slBVar <> "[" <> idxVar <> "]), true}")) ]
                    [ GoIfElse
                        (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                        [ GoMutate resVar (rawGo (structStr <> "{" <> sl64Var <> "[" <> idxVar <> "], true}")) ]
                        [ GoMutate resVar (GoCall (rtCall "STArrayPeekIntMaybeSlow") [ GoVar arrVar, GoVar idxVar ]) ]
                    ]
                ])
      in { stmts: pre, expr: GoVar resVar, exprType: maybeStructTy, nextId: rarr.nextId + 1 }
    Just TypeFloat64 ->
      emitInlinePeek TypeFloat64 "gopurs_runtime.STArrayFloats"
        (GoCall (rtCall "STArrayPeekFloatMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
    Just TypeBool ->
      emitInlinePeek TypeBool "gopurs_runtime.STArrayBools"
        (GoCall (rtCall "STArrayPeekBoolMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
    Just TypeString ->
      emitInlinePeek TypeString "gopurs_runtime.STArrayStrs"
        (GoCall (rtCall "STArrayPeekStringMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
    Just elemGo | isTypedRecordGo elemGo ->
      let tyStr = goTypeToStr elemGo
      in emitInlinePeek elemGo ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
        (GoCall (GoTypeApply (rtCall "STArrayPeekTypedMaybeSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, unboxElemFn context elemGo ])
    _ ->
      emitInlinePeek TypeValue "gopurs_runtime.STArrayVals"
        (GoCall (rtCall "STArrayPeekValueMaybeSlow") [ GoVar arrVar, GoVar idxVar ])

emitSTPartialPoke :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitSTPartialPoke translate context nextId idx val arr =
  let r = emitSTPoke translate context nextId idx val arr
  in { stmts: r.stmts <> StmtLeaf (GoMutate "_" r.expr), expr: rawGo "gopurs_runtime.Value{}", exprType: TypeValue, nextId: r.nextId }

emitSTPartialPeek :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitSTPartialPeek translate context@{ codegenStateRef, modNameStr } nextId fnExpr idx arr =
  let
    ri = translate (childContext context Nothing) nextId idx
    rarr = translate (childContext context Nothing) ri.nextId arr
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    suffix = show rarr.nextId
    arrVar = "__stPkArr_" <> suffix
    idxVar = "__stPkIdx_" <> suffix
    slVar = "__stPkSl_" <> suffix
    resVar = "__stPkRes_" <> suffix
    emitInlinePartialPeek elemGo sliceFn slowCall =
      let
        tyStr = goTypeToStr elemGo
        pre = ri.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> resVar <> " " <> tyStr))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := " <> sliceFn <> "(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate resVar (rawGo (slVar <> "[" <> idxVar <> "]")) ]
                [ GoMutate resVar slowCall ])
      in { stmts: pre, expr: GoVar resVar, exprType: elemGo, nextId: rarr.nextId + 1 }
  in case stArrayPartialElemGo context arr fnExpr of
    Just TypeInt64 ->
      let
        slBVar = "__stPkSlB_" <> suffix
        sl64Var = "__stPkSl64_" <> suffix
        pre = ri.stmts <> rarr.stmts
          <> StmtLeaf (GoAssign idxVar (asInt ri))
          <> StmtLeaf (GoAssign arrVar (box rarr))
          <> StmtLeaf (rawGo ("var " <> resVar <> " int64"))
          <> StmtLeaf (GoIfElse
                (rawGo (slVar <> " := gopurs_runtime.STArrayInt32s(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                [ GoMutate resVar (rawGo ("int64(" <> slVar <> "[" <> idxVar <> "])")) ]
                [ GoIfElse
                    (rawGo (slBVar <> " := gopurs_runtime.STArrayBytes(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slBVar <> "))"))
                    [ GoMutate resVar (rawGo ("int64(" <> slBVar <> "[" <> idxVar <> "])")) ]
                    [ GoIfElse
                        (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                        [ GoMutate resVar (rawGo (sl64Var <> "[" <> idxVar <> "]")) ]
                        [ GoMutate resVar (GoCall (rtCall "STArrayPartialPeekIntSlow") [ GoVar arrVar, GoVar idxVar ]) ]
                    ]
                ])
      in { stmts: pre, expr: GoVar resVar, exprType: TypeInt64, nextId: rarr.nextId + 1 }
    Just TypeFloat64 ->
      emitInlinePartialPeek TypeFloat64 "gopurs_runtime.STArrayFloats"
        (GoCall (rtCall "STArrayPartialPeekFloatSlow") [ GoVar arrVar, GoVar idxVar ])
    Just TypeBool ->
      emitInlinePartialPeek TypeBool "gopurs_runtime.STArrayBools"
        (GoCall (rtCall "STArrayPartialPeekBoolSlow") [ GoVar arrVar, GoVar idxVar ])
    Just TypeString ->
      emitInlinePartialPeek TypeString "gopurs_runtime.STArrayStrs"
        (GoCall (rtCall "STArrayPartialPeekStringSlow") [ GoVar arrVar, GoVar idxVar ])
    Just elemGo | isTypedRecordGo elemGo ->
      let tyStr = goTypeToStr elemGo
      in emitInlinePartialPeek elemGo ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
        (GoCall (GoTypeApply (rtCall "STArrayPartialPeekTypedSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, unboxElemFn context elemGo ])
    _ ->
      emitInlinePartialPeek TypeValue "gopurs_runtime.STArrayVals"
        (GoCall (rtCall "STArrayPartialPeekValueSlow") [ GoVar arrVar, GoVar idxVar ])

emitSTPop :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
emitSTPop translate context@{ codegenStateRef, modNameStr } nextId justFn arr =
  let
    rarr = translate (childContext context Nothing) nextId arr
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    Tuple callExpr maybeStructTy = case stArrayElemGo context arr justFn of
      Just TypeInt64 ->
        Tuple (GoCall (rtCall "STArrayPopIntMaybe") [ box rarr ])
          (TypeStructValue "Data.Maybe.Maybe" [ TypeInt64, TypeBool ])
      Just TypeFloat64 ->
        Tuple (GoCall (rtCall "STArrayPopFloatMaybe") [ box rarr ])
          (TypeStructValue "Data.Maybe.Maybe" [ TypeFloat64, TypeBool ])
      Just TypeBool ->
        Tuple (GoCall (rtCall "STArrayPopBoolMaybe") [ box rarr ])
          (TypeStructValue "Data.Maybe.Maybe" [ TypeBool, TypeBool ])
      Just TypeString ->
        Tuple (GoCall (rtCall "STArrayPopStringMaybe") [ box rarr ])
          (TypeStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ])
      Just elemGo | isTypedRecordGo elemGo ->
        Tuple (GoCall (GoTypeApply (rtCall "STArrayPopTypedMaybe") [ elemGo ]) [ box rarr, unboxElemFn context elemGo ])
          (TypeStructValue "Data.Maybe.Maybe" [ elemGo, TypeBool ])
      _ ->
        Tuple (GoCall (rtCall "STArrayPopValueMaybe") [ box rarr ])
          (TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ])
  in { stmts: rarr.stmts, expr: callExpr, exprType: maybeStructTy, nextId: rarr.nextId }

-- ---- Direct ST EffectBind lowering: ST.for / ST.splice / ST.sort / ST.sortBy ----

runSTContinuation :: TranslateExpr -> ExprContext -> LocalEnv -> Map String CoreFn.ExprType -> Int -> TcoExpr -> ExprResult
runSTContinuation translate context@{ codegenStateRef, depth, modNameStr, options: { isTail } } newBound newLocalExprTypes contNextId continuation =
  let
    bodyContext = context { depth = depth + 1, bound = newBound, localExprTypes = newLocalExprTypes, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
    executedBody = ImmediateEffectBranches.emit translate bodyContext contNextId continuation
    opaqueCont = case executedBody of
      Just _ -> false
      Nothing -> not (isEffectNode continuation)
    resBody = case executedBody of
      Just r -> r
      Nothing ->
        let effBodyCtx = if opaqueCont then bodyContext { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyContext
        in translate effBodyCtx contNextId continuation
    bodyExpr = case executedBody of
      Just _ -> resBody.expr
      Nothing ->
        if opaqueCont then executeIfOpaque continuation (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType)
        else resBody.expr
    bodyType = if opaqueCont then TypeValue else resBody.exprType
  in
    { stmts: resBody.stmts, expr: bodyExpr, exprType: bodyType, nextId: resBody.nextId }

emitLetBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetBindST translate context nextId actionIdent actionLevel factory body =
  case matchTargetEffectBind body of
    Just { resIdent, resLevel, action, continuation, targetCtx } ->
      case unwrapDefer action of
        Local ident level | ident == actionIdent && level == actionLevel -> do
          guard (not (usesLocalST actionIdent actionLevel continuation))
          emitBindST translate targetCtx nextId resIdent resLevel factory continuation
        UncurriedEffectApp thawFn [ arg ]
          | named "Data.Array.ST" "thawImpl" thawFn || named "Data.Array.ST" "unsafeThawImpl" thawFn
          , case unwrapTcoExpr arg of
              Local ident level -> ident == actionIdent && level == actionLevel
              _ -> false
          , not (usesLocalST actionIdent actionLevel continuation) ->
              case matchReplicate factory of
                Just (Tuple countArg valArg) ->
                  emitBindSTReplicate translate targetCtx nextId resIdent resLevel (getExprType action) countArg valArg continuation
                Nothing -> do
                  Tuple loArg hiArg <- matchRange factory
                  emitBindSTRange translate targetCtx nextId resIdent resLevel (getExprType action) loArg hiArg continuation
        _ -> Nothing
    Nothing -> Nothing
  where
  unwrapDefer e = case unwrapTcoExpr e of
    EffectDefer inner -> unwrapDefer inner
    other -> other

  matchTargetEffectBind expr = case unwrapTcoExpr expr of
    EffectBind resIdent resLevel action continuation ->
      Just { resIdent, resLevel, action, continuation, targetCtx: context }
    _ ->
      let Tuple fn spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ stAction ] | named "Control.Monad.ST.Internal" "run" fn ->
          case unwrapDefer stAction of
            EffectBind resIdent resLevel action continuation ->
              let
                runCtx = (childContext context Nothing)
                  { options = { isTail: false, inEffectBlock: true }
                  , mbExpectedGoType = context.mbExpectedGoType
                  }
              in Just { resIdent, resLevel, action, continuation, targetCtx: runCtx }
            _ -> Nothing
        _ -> Nothing

  usesLocalST ident level (TcoExpr _ syntax) = case syntax of
    Local otherIdent otherLevel -> ident == otherIdent && level == otherLevel
    _ -> Syn.anySyntaxChild (usesLocalST ident level) syntax

emitBindSTRange :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> CoreFn.ExprType -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindSTRange translate context@{ codegenStateRef, modNameStr, bound } nextId mbIdent lvl actionExprTy loArg hiArg continuation =
  let
    rl = translate (childContext context (Just Int)) (nextId + 1) loArg
    rh = translate (childContext context (Just Int)) rl.nextId hiArg
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    callExpr = GoCall (rtCall "STArrayRangeInt") [ asInt rl, asInt rh ]
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    newBound = Map.insert originalName { name, goType: TypeValue } bound
    newLocalExprTypes = case DirectEffects.effectInnerType actionExprTy of
      Just innerTy -> Map.insert originalName innerTy context.localExprTypes
      Nothing -> Map.insert originalName (ADT "Data.Array.ST.STArray" [] [ CoreFn.Any, Int ]) context.localExprTypes
    contRes = runSTContinuation translate context newBound newLocalExprTypes rh.nextId continuation
  in
    Just (contRes { stmts = rl.stmts <> rh.stmts <> StmtLeaf (GoAssign name callExpr) <> contRes.stmts })

emitBindSTReplicate :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> CoreFn.ExprType -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindSTReplicate translate context@{ codegenStateRef, modNameStr, bound } nextId mbIdent lvl actionExprTy countArg valArg continuation =
  let
    rc = translate (childContext context (Just Int)) (nextId + 1) countArg
    rv = translate (childContext context Nothing) rc.nextId valArg
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    callExpr = case rv.exprType of
      TypeInt64 -> GoCall (rtCall "STArrayReplicateInt") [ asInt rc, rv.expr ]
      TypeFloat64 -> GoCall (rtCall "STArrayReplicateFloat") [ asInt rc, rv.expr ]
      TypeBool -> GoCall (rtCall "STArrayReplicateBool") [ asInt rc, rv.expr ]
      TypeString -> GoCall (rtCall "STArrayReplicateString") [ asInt rc, rv.expr ]
      elemGo | isTypedRecordGo elemGo ->
        GoCall (GoTypeApply (rtCall "STArrayReplicateTyped") [ elemGo ]) [ asInt rc, rv.expr, boxElemFn context elemGo ]
      _ -> GoCall (rtCall "STArrayReplicate") [ asInt rc, box rv ]
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    newBound = Map.insert originalName { name, goType: TypeValue } bound
    inferredElemTy = case rv.exprType of
      TypeInt64 -> Just Int
      TypeFloat64 -> Just Number
      TypeBool -> Just Boolean
      TypeString -> Just String
      _ -> Nothing
    newLocalExprTypes = case DirectEffects.effectInnerType actionExprTy of
      Just innerTy -> Map.insert originalName innerTy context.localExprTypes
      Nothing -> case inferredElemTy of
        Just elemTy -> Map.insert originalName (ADT "Data.Array.ST.STArray" [] [ CoreFn.Any, elemTy ]) context.localExprTypes
        Nothing -> context.localExprTypes
    contRes = runSTContinuation translate context newBound newLocalExprTypes rv.nextId continuation
  in
    Just (contRes { stmts = rc.stmts <> rv.stmts <> StmtLeaf (GoAssign name callExpr) <> contRes.stmts })

emitBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindST translate context nextId mbIdent lvl binding continuation = do
  case emitBindPeekFromMaybe translate context nextId mbIdent lvl binding continuation of
    Just r -> Just r
    Nothing -> emitBindSTGeneral translate context nextId mbIdent lvl binding continuation

-- Fuse `mb <- STArray.peek idx arr; pure (fromMaybe def mb)` (and
-- `mb <- STArray.peek idx arr; let x = fromMaybe def mb in rest`) directly into
-- a single bounds-checked load without constructing `struct{V0 T; V1 bool}` or
-- executing a second `if !mb.V1` branch on the hot path.
emitBindPeekFromMaybe :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindPeekFromMaybe translate context@{ codegenStateRef, modNameStr, bound } nextId mbIdent lvl binding continuation = do
  let
    unwrapBinding e = case unwrapTcoExpr e of
      EffectDefer inner -> unwrapBinding inner
      other -> other
  Tuple justFn (Tuple idx arr) <- case unwrapBinding binding of
    UncurriedEffectApp fn [ j, n, i, a ]
      | named "Data.Array.ST" "peekImpl" fn && isCanonicalJust j && isCanonicalNothing n ->
          Just (Tuple j (Tuple i a))
    _ -> Nothing
  Tuple defExpr mbRest <- case extractPureFromMaybe mbIdent lvl continuation of
    Just d -> Just (Tuple d Nothing)
    Nothing -> case unwrapTcoExpr continuation of
      Let xIdent xLvl valExpr restExpr -> do
        d <- extractPureFromMaybeExpr mbIdent lvl valExpr
        guard (not (DirectEffects.usesLocal mbIdent lvl restExpr))
        Just (Tuple d (Just { xIdent, xLvl, restExpr }))
      _ -> Nothing
  guard (not (DirectEffects.usesLocal mbIdent lvl defExpr))
  let
    elemGo = case stArrayElemGo context arr justFn of
      Just gt -> gt
      Nothing -> case getExprType defExpr of
        Int -> TypeInt64
        Number -> TypeFloat64
        Boolean -> TypeBool
        String -> TypeString
        _ -> TypeValue
    ri = translate (childContext context (Just Int)) nextId idx
    rarr = translate (childContext context Nothing) ri.nextId arr
    rdef = translate ((childContext context Nothing) { mbExpectedGoType = Just elemGo }) rarr.nextId defExpr
    idxGo = coerceGoExpr codegenStateRef modNameStr ri.expr ri.exprType TypeInt64
    arrGo = boxGoExpr codegenStateRef modNameStr rarr.expr rarr.exprType
    defGo = coerceGoExpr codegenStateRef modNameStr rdef.expr rdef.exprType elemGo
    suffix = show rdef.nextId
    arrVar = "__stPkArr_" <> suffix
    idxVar = "__stPkIdx_" <> suffix
    slVar = "__stPkSl_" <> suffix
    valVar = "__stPkVal_" <> suffix
    slowVar = "__stPkSlow_" <> suffix
    tyStr = goTypeToStr elemGo
    Tuple sliceFn slowCall = case elemGo of
      TypeInt64 -> Tuple "gopurs_runtime.STArrayInt32s" (GoCall (rtCall "STArrayPeekIntMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeFloat64 -> Tuple "gopurs_runtime.STArrayFloats" (GoCall (rtCall "STArrayPeekFloatMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeBool -> Tuple "gopurs_runtime.STArrayBools" (GoCall (rtCall "STArrayPeekBoolMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeString -> Tuple "gopurs_runtime.STArrayStrs" (GoCall (rtCall "STArrayPeekStringMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeValue -> Tuple "gopurs_runtime.STArrayVals" (GoCall (rtCall "STArrayPeekValueMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      _ -> Tuple ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
        (GoCall (GoTypeApply (rtCall "STArrayPeekTypedMaybeSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, unboxElemFn context elemGo ])
    fastElemExpr =
      if elemGo == TypeInt64 then rawGo ("int64(" <> slVar <> "[" <> idxVar <> "])")
      else rawGo (slVar <> "[" <> idxVar <> "]")
    slowFallback =
      [ GoAssign slowVar slowCall
      , GoIfElse (GoSelector (GoVar slowVar) "V1")
          [ GoMutate valVar (GoSelector (GoVar slowVar) "V0") ]
          (flattenStmts rdef.stmts <> [ GoMutate valVar defGo ])
      ]
    elseBranch =
      if elemGo == TypeInt64 then
        let
          slBVar = "__stPkSlB_" <> suffix
          sl64Var = "__stPkSl64_" <> suffix
        in [ GoIfElse
              (rawGo (slBVar <> " := gopurs_runtime.STArrayBytes(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slBVar <> "))"))
              [ GoMutate valVar (rawGo ("int64(" <> slBVar <> "[" <> idxVar <> "])")) ]
              [ GoIfElse
                  (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                  [ GoMutate valVar (rawGo (sl64Var <> "[" <> idxVar <> "]")) ]
                  slowFallback
              ]
           ]
      else slowFallback
    prefixStmts = ri.stmts <> rarr.stmts
      <> StmtLeaf (GoAssign idxVar idxGo)
      <> StmtLeaf (GoAssign arrVar arrGo)
      <> StmtLeaf (rawGo ("var " <> valVar <> " " <> tyStr))
      <> StmtLeaf (GoIfElse
            (rawGo (slVar <> " := " <> sliceFn <> "(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
            [ GoMutate valVar fastElemExpr ]
            elseBranch)
  case mbRest of
    Nothing ->
      pure { stmts: prefixStmts, expr: GoVar valVar, exprType: elemGo, nextId: rdef.nextId + 1 }
    Just { xIdent, xLvl, restExpr } ->
      let
        origKey = localId xIdent xLvl
        newBound = Map.insert origKey { name: valVar, goType: elemGo } bound
        contRes = runSTContinuation translate context newBound context.localExprTypes (rdef.nextId + 1) restExpr
      in
        pure (contRes { stmts = prefixStmts <> contRes.stmts })

extractPureFromMaybe :: Maybe Ident -> Level -> TcoExpr -> Maybe TcoExpr
extractPureFromMaybe mbIdent lvl cont = case unwrapTcoExpr cont of
  EffectPure inner -> extractPureFromMaybeExpr mbIdent lvl inner
  Branch branches fallback -> matchMaybeBranch mbIdent lvl branches fallback true
  _ -> Nothing

extractPureFromMaybeExpr :: Maybe Ident -> Level -> TcoExpr -> Maybe TcoExpr
extractPureFromMaybeExpr mbIdent lvl expr = case unwrapTcoExpr expr of
  Branch branches fallback -> matchMaybeBranch mbIdent lvl branches fallback false
  _ -> Nothing

matchMaybeBranch :: Maybe Ident -> Level -> NEA.NonEmptyArray (Pair TcoExpr) -> TcoExpr -> Boolean -> Maybe TcoExpr
matchMaybeBranch mbIdent lvl branches fallback expectPure = case NEA.toArray branches of
  [ Pair cond arm ]
    | isMaybeTag "Nothing" mbIdent lvl cond -> do
        fbInner <- unwrapOptPure expectPure fallback
        guard (isJustField0OrLet mbIdent lvl fbInner)
        unwrapOptPure expectPure arm
    | isMaybeTag "Just" mbIdent lvl cond -> do
        armInner <- unwrapOptPure expectPure arm
        guard (isJustField0OrLet mbIdent lvl armInner)
        unwrapOptPure expectPure fallback
  [ Pair c1 a1, Pair c2 a2 ]
    | isMaybeTag "Nothing" mbIdent lvl c1 && isMaybeTag "Just" mbIdent lvl c2 -> do
        a2Inner <- unwrapOptPure expectPure a2
        guard (isJustField0OrLet mbIdent lvl a2Inner)
        unwrapOptPure expectPure a1
    | isMaybeTag "Just" mbIdent lvl c1 && isMaybeTag "Nothing" mbIdent lvl c2 -> do
        a1Inner <- unwrapOptPure expectPure a1
        guard (isJustField0OrLet mbIdent lvl a1Inner)
        unwrapOptPure expectPure a2
  _ -> Nothing
  where
  unwrapOptPure expectP e =
    if expectP then case unwrapTcoExpr e of
      EffectPure inner -> Just inner
      Let vIdent vLvl valExpr bodyExpr -> case unwrapTcoExpr bodyExpr of
        EffectPure inner -> Just (TcoExpr (case e of TcoExpr ann _ -> ann) (Let vIdent vLvl valExpr inner))
        _ -> Nothing
      _ -> Nothing
    else Just e
  isLocalRef ident l expr = case unwrapTcoExpr expr of
    Local i l' -> i == ident && l' == l
    _ -> false
  isMaybeTag ctorName ident l expr = case unwrapTcoExpr expr of
    PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName "Data.Maybe")) (Ident n))) e) ->
      n == ctorName && isLocalRef ident l e
    _ -> false
  isJustField0 ident l expr = case unwrapTcoExpr expr of
    Accessor e (GetCtorField (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Just") _ 0) ->
      isLocalRef ident l e
    _ -> false
  isJustField0OrLet ident l expr =
    isJustField0 ident l expr || case unwrapTcoExpr expr of
      Let vIdent vLvl valExpr bodyExpr ->
        isJustField0 ident l valExpr && isLocalRef vIdent vLvl bodyExpr
      _ -> false

emitBindSTGeneral :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindSTGeneral translate context@{ codegenStateRef, depth, modNameStr, bound } nextId mbIdent lvl binding continuation = do
  let Tuple fn spine = collectGoSpine binding
      args = getGoSpineArgs spine
      finishWith prefixStmts resultExpr resultGoTy contNextId =
        let
          originalName = localId mbIdent lvl
          name = originalName <> "_" <> show nextId
          newBound = Map.insert originalName { name, goType: resultGoTy } bound
          newLocalExprTypes = case DirectEffects.effectInnerType (getExprType binding) of
            Just innerTy -> Map.insert originalName innerTy context.localExprTypes
            Nothing -> context.localExprTypes
          contRes = runSTContinuation translate context newBound newLocalExprTypes contNextId continuation
        in
          contRes { stmts = prefixStmts <> StmtLeaf (GoAssign name resultExpr) <> contRes.stmts }
      stripDefer (TcoExpr a syn) = case unwrapTcoExpr (TcoExpr a syn) of
        EffectDefer inner -> let Tuple _ i = stripDefer inner in Tuple true i
        Abs _ inner -> let Tuple _ i = stripDefer inner in Tuple true i
        Let ident l val b -> let Tuple stripped i = stripDefer b in Tuple stripped (TcoExpr a (Let ident l val i))
        LetRec l bs b -> let Tuple stripped i = stripDefer b in Tuple stripped (TcoExpr a (LetRec l bs i))
        _ -> Tuple false (TcoExpr a syn)
  let
    unwrapDefer e = case unwrapTcoExpr e of
      EffectDefer inner -> unwrapDefer inner
      _ -> e
    unwrappedBind = unwrapDefer binding
  if ImmediateEffectCombinators.isSTLoop modNameStr unwrappedBind then do
    let
      loopCtx = context
        { depth = depth + 1
        , tcoIdent = Nothing
        , loopCtx = []
        , options = { isTail: false, inEffectBlock: true }
        , mbExpectedExprType = Nothing
        , mbExpectedGoType = Nothing
        }
    rLoop <- ImmediateEffectBranches.emit translate loopCtx (nextId + 1) unwrappedBind
    pure (finishWith rLoop.stmts rLoop.expr rLoop.exprType rLoop.nextId)
  else case args of
    [] | named "Data.Array.ST" "newImpl" fn || named "Data.Array.ST" "new" fn ->
      pure (finishWith StmtEmpty (GoCall (rtCall "STArrayNew") []) TypeValue (nextId + 1))
    [ _dict, idx, arr ] | named "Data.Array.ST.Partial" "peek" fn ->
      let r = emitSTPartialPeek translate context (nextId + 1) fn idx arr
      in Just (finishWith r.stmts r.expr r.exprType r.nextId)
    [ _dict, idx, val, arr ] | named "Data.Array.ST.Partial" "poke" fn ->
      let r = emitSTPartialPoke translate context (nextId + 1) idx val arr
      in Just (finishWith r.stmts r.expr r.exprType r.nextId)
    [ start, count, xs, arr ]
      | namedPrefix "Data.Array.ST" "splice" fn || named "Data.Array.ST" "spliceImpl" fn ->
          let
            rs = translate (childContext context (Just Int)) (nextId + 1) start
            rc = translate (childContext context (Just Int)) rs.nextId count
            rx = translate (childContext context Nothing) rc.nextId xs
            ra = translate (childContext context Nothing) rx.nextId arr
            sInt = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeInt64
            cInt = coerceGoExpr codegenStateRef modNameStr rc.expr rc.exprType TypeInt64
            xBox = boxGoExpr codegenStateRef modNameStr rx.expr rx.exprType
            aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
            callExpr = GoCall (rtCall "STArraySplice") [ sInt, cInt, xBox, aBox ]
          in Just (finishWith (rs.stmts <> rc.stmts <> rx.stmts <> ra.stmts) callExpr TypeValue ra.nextId)
    [ ordArg, arr ]
      | namedPrefix "Data.Array.ST" "sort" fn -> do
          sortFn <- stSortFnFromOrd ordArg
          let
            ra = translate (childContext context Nothing) (nextId + 1) arr
            aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
          pure (finishWith ra.stmts (GoCall (rtCall sortFn) [ aBox ]) TypeValue ra.nextId)
    [ compArg, arr ]
      | namedPrefix "Data.Array.ST" "sortBy" fn -> do
          sortFn <- stSortFnFromComp compArg
          let
            ra = translate (childContext context Nothing) (nextId + 1) arr
            aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
          pure (finishWith ra.stmts (GoCall (rtCall sortFn) [ aBox ]) TypeValue ra.nextId)
    _ -> Nothing

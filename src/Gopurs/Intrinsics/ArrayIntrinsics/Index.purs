module Gopurs.Intrinsics.ArrayIntrinsics.Index
  ( safeIndex
  , safeIndexCurried
  , unsafeIndex
  , unsafeIndexCurried
  , unsafeIndexUncurried
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (CallTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoConversions.NativeAdts (isFlatSumSlots, zeroGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))

type IndexCall =
  { justArg :: TcoExpr, nothingArg :: TcoExpr, arrayArg :: TcoExpr, indexArg :: TcoExpr }

-- indexImpl's FFI bridge converts its entire array to []any. Retain the
-- source representation and convert only the element passed to Just.
safeIndex :: TranslateExpr -> ExprContext -> Int -> Maybe CallTarget -> Array TcoExpr -> Maybe ExprResult
safeIndex translate context nextId target args =
  emitSafeIndex translate context nextId <$> recognizeSafeIndex context.modNameStr target args

-- Lower curried `Data.Array.index arr idx` directly so `--dev` and non-inlined
-- `--release` call sites index native slices (`[]int64`, `[]float64`, `[]string`,
-- `[]Record`, etc.) and boxed arrays in O(1) without boxing the entire array
-- via `ArrayValues` to call `Call_Data_Array_index([]Value, int64)`.
safeIndexCurried :: TranslateExpr -> ExprContext -> Int -> Maybe CallTarget -> Array TcoExpr -> Maybe ExprResult
safeIndexCurried translate context nextId target args = case target, args of
  Just { mbMod, name: "index" }, [ arrayArg, indexArg ]
    | mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && context.modNameStr == "Data_Array") ->
        Just (emitCanonicalSafeIndex translate context nextId arrayArg indexArg)
  _, _ -> Nothing

-- Lower curried `Data.Array.unsafeIndex dict arr idx` directly in O(1) without
-- boxing the array into `[]Value` for `Call_Data_Array_unsafeIndex`.
unsafeIndexCurried :: TranslateExpr -> ExprContext -> Int -> Maybe CallTarget -> Array TcoExpr -> Maybe ExprResult
unsafeIndexCurried translate context@{ codegenStateRef, modNameStr } nextId target args = case target of
  Just { mbMod, name: "unsafeIndex" }
    | mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && context.modNameStr == "Data_Array")
    , Just dictArg <- Array.index args 0
    , Just arrayArg <- Array.index args 1
    , Just indexArg <- Array.index args 2 ->
        let
          dictRes = translate (childContext context Nothing) nextId dictArg
          dictDiscard = case dictRes.expr of
            GoVar _ -> StmtEmpty
            _ -> StmtLeaf (GoMutate "_" dictRes.expr)
          indexed = unsafeIndex translate context dictRes.nextId arrayArg indexArg
          baseResult = indexed { stmts = dictRes.stmts <> dictDiscard <> indexed.stmts }
          remaining = Array.drop 3 args
        in
          Just $
            if Array.null remaining then baseResult
            else
              let
                name = "arrayUnsafe_result_" <> show baseResult.nextId
                extras = CallArguments.capture { prefix: "arrayUnsafe_extra_", markUsed: false }
                  (\_ currentId arg ->
                    let value = translate (childContext context Nothing) currentId arg
                    in value { expr = boxGoExpr codegenStateRef modNameStr value.expr value.exprType, exprType = TypeValue })
                  (baseResult.nextId + 1) remaining
              in
                { stmts: baseResult.stmts <> StmtLeaf (GoAssign name (boxGoExpr codegenStateRef modNameStr baseResult.expr baseResult.exprType)) <> extras.stmts
                , expr: applyBoxed (GoVar name) extras.exprs
                , exprType: TypeValue
                , nextId: extras.nextId
                }
  _ -> Nothing

-- Lower uncurried `Data.Array.unsafeIndexImpl arr idx` directly in O(1).
unsafeIndexUncurried :: TranslateExpr -> ExprContext -> Int -> Maybe CallTarget -> Array TcoExpr -> Maybe ExprResult
unsafeIndexUncurried translate context nextId target args = case target, args of
  Just { mbMod, name: "unsafeIndexImpl" }, [ arrayArg, indexArg ]
    | mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && context.modNameStr == "Data_Array") ->
        Just (unsafeIndex translate context nextId arrayArg indexArg)
  _, _ -> Nothing

recognizeSafeIndex :: String -> Maybe CallTarget -> Array TcoExpr -> Maybe IndexCall
recognizeSafeIndex modNameStr target args = case target, args of
  Just { mbMod, name: "indexImpl" }, [ justArg, nothingArg, arrayArg, indexArg ]
    | mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && modNameStr == "Data_Array") ->
      Just { justArg, nothingArg, arrayArg, indexArg }
  _, _ -> Nothing

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = case unwrapTcoExpr expr of
  Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just")) -> true
  _ -> false

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")) -> true
  _ -> false

emitSafeIndex :: TranslateExpr -> ExprContext -> Int -> IndexCall -> ExprResult
emitSafeIndex translate context nextId { justArg, nothingArg, arrayArg, indexArg }
  | isCanonicalJust justArg && isCanonicalNothing nothingArg =
      emitCanonicalSafeIndex translate context nextId arrayArg indexArg
emitSafeIndex translate context@{ codegenStateRef, modNameStr } nextId { justArg, nothingArg, arrayArg, indexArg } =
  let
    captured = CallArguments.capture { prefix: "arrayIndex_arg_", markUsed: false }
      (\idx cid a ->
        let r = translate (childContext context Nothing) cid a
        in if idx == 2 then unwrapBoxedArray r else r
      ) nextId
      [ justArg, nothingArg, withoutArrayAnnotation arrayArg, indexArg ]
    arg n = fromMaybe (rawGo "nil") (Array.index captured.exprs n)
    argType n = fromMaybe TypeValue (Array.index captured.exprTypes n)
    boxed n = boxGoExpr codegenStateRef modNameStr (arg n) (argType n)
    arrayName = "arrayIndex_source_" <> show captured.nextId
    -- Native arrays index directly; boxed arrays use O(1) ArrayLength/ArrayAccess
    -- so both TypeArray and TypeIntArray avoid copying the container.
    isNative = case argType 2 of
      TypeNativeArray _ -> true
      _ -> false
    source = arraySource "arrayIndex_value" arrayName (argType 2)
    elementType = selectedType context arrayArg source.elementType
    index = coerceGoExpr codegenStateRef modNameStr (arg 3) (argType 3) TypeInt64
    element = if isNative then GoIndex (rawGo ("(" <> source.target <> ")")) index
      else GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ GoVar "arrayIndex_value", GoCall (GoVar "int") [ index ] ]
    converted = coerceGoExpr codegenStateRef modNameStr element source.elementType elementType
    selected = boxGoExpr codegenStateRef modNameStr converted elementType
    onFound = case argType 0 of
      TypeFunc [ inputType ] outputType -> boxGoExpr codegenStateRef modNameStr
        (GoCall (arg 0) [ coerceGoExpr codegenStateRef modNameStr converted elementType inputType ]) outputType
      _ -> applyBoxed (boxed 0) [ selected ]
    arrayLen = if isNative then GoCall (GoVar "len") [ rawGo source.target ]
      else GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar "arrayIndex_value" ]
    inBounds = GoBinOp "&&"
      (GoBinOp ">=" index (rawGo "0"))
      (GoBinOp "<" index (GoCall (GoVar "int64") [ arrayLen ]))
    setupStmts = if isNative then [ GoAssign "arrayIndex_value" (arg 2), source.assignment ]
      else [ GoAssign "arrayIndex_value" (arg 2) ]
    expr = GoCall (GoFuncLit []
      (setupStmts <> [ GoIfElse inBounds [ GoReturn onFound ] [] ]) (boxed 1) TypeValue) []
  in
    { stmts: captured.stmts, expr, exprType: TypeValue, nextId: captured.nextId }

emitCanonicalSafeIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
emitCanonicalSafeIndex translate context@{ codegenStateRef, modNameStr } nextId arrayArg indexArg
  | Lit (LitArray elems) <- unwrapTcoExpr (withoutArrayAnnotation arrayArg)
  , Array.length elems <= 32 =
      let
        n = Array.length elems
        child = childContext context Nothing
        elemRes = foldl (\acc el ->
          let r = translate child acc.cid el
          in { stmts: acc.stmts <> r.stmts, pairs: Array.snoc acc.pairs (Tuple r.expr r.exprType), cid: r.nextId }
        ) { stmts: StmtEmpty, pairs: [], cid: nextId } elems
        idxRes = translate child elemRes.cid indexArg
        idxName = "arrayLitIdx_" <> show idxRes.nextId
        resName = "arrayLitRes_" <> show idxRes.nextId
        idxVal = coerceGoExpr codegenStateRef modNameStr idxRes.expr idxRes.exprType TypeInt64
        uniformElemTy = case Array.head elemRes.pairs of
          Just (Tuple _ t0) | Array.all (\(Tuple _ t) -> t == t0) elemRes.pairs -> t0
          _ -> TypeValue
        elementType = selectedType context arrayArg uniformElemTy
        slotTy = case elementType of
          TypeRecord _ -> elementType
          TypeNativeArray _ -> elementType
          TypeInt64 -> TypeInt64
          TypeFloat64 -> TypeFloat64
          TypeBool -> TypeBool
          TypeString -> TypeString
          TypeUint32 -> TypeUint32
          TypeStructValue _ slots | isFlatSumSlots slots -> elementType
          TypeChurchSum _ _ -> elementType
          _ -> TypeValue
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
        nothingVal = GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ] [ zeroGoExpr slotTy, rawGo "false" ]
        arrName = "arrayLitStack_" <> show idxRes.nextId
        elemVars = Array.mapWithIndex (\i (Tuple e t) ->
          let v = arrName <> "_e" <> show i
          in Tuple v (GoAssign v (coerceGoExpr codegenStateRef modNameStr e t slotTy))
        ) elemRes.pairs
        elemAssignStmts = foldl (\acc (Tuple _ s) -> acc <> StmtLeaf s) StmtEmpty elemVars
        arrLitExpr = rawGo ("[" <> show n <> "]" <> goTypeToStr slotTy <> "{" <> String.joinWith ", " (map (\(Tuple v _) -> v) elemVars) <> "}")
        inBounds = GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar idxName ]) (rawGo ("uint64(" <> show n <> ")"))
        justVal = GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ] [ GoIndex (GoVar arrName) (GoVar idxName), rawGo "true" ]
        bodyStmts =
          if n == 0 then
            idxRes.stmts <> StmtLeaf (GoAssign idxName idxVal) <> StmtLeaf (GoMutate "_" (GoVar idxName)) <> StmtLeaf (GoAssign resName nothingVal)
          else
            elemRes.stmts
              <> elemAssignStmts
              <> idxRes.stmts
              <> StmtLeaf (GoAssign arrName arrLitExpr)
              <> StmtLeaf (GoAssign idxName idxVal)
              <> StmtLeaf (GoAssign resName nothingVal)
              <> StmtLeaf (GoIfElse inBounds [ GoMutate resName justVal ] [])
      in
        { stmts: bodyStmts, expr: GoVar resName, exprType: maybeStructTy, nextId: idxRes.nextId + 1 }
emitCanonicalSafeIndex translate context@{ codegenStateRef, modNameStr } nextId arrayArg indexArg =
  let
    captured = CallArguments.capture { prefix: "arrayIndex_arg_", markUsed: false }
      (\idx cid a ->
        let r = translate (childContext context Nothing) cid a
        in if idx == 0 then unwrapBoxedArray r else r
      ) nextId
      [ withoutArrayAnnotation arrayArg, indexArg ]
    arg n = fromMaybe (rawGo "nil") (Array.index captured.exprs n)
    argType n = fromMaybe TypeValue (Array.index captured.exprTypes n)
    valName = "arrayIndex_val_" <> show captured.nextId
    arrayName = "arrayIndex_source_" <> show captured.nextId
    resName = "arrayIndex_res_" <> show captured.nextId
    isNative = case argType 0 of
      TypeNativeArray _ -> true
      _ -> false
    source = arraySource valName arrayName (argType 0)
    elementType = selectedType context arrayArg source.elementType
    slotTy = case elementType of
      TypeRecord _ -> elementType
      TypeNativeArray _ -> elementType
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeBool -> TypeBool
      TypeString -> TypeString
      TypeUint32 -> TypeUint32
      TypeStructValue _ slots | isFlatSumSlots slots -> elementType
      TypeChurchSum _ _ -> elementType
      _ -> TypeValue
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
    index = coerceGoExpr codegenStateRef modNameStr (arg 1) (argType 1) TypeInt64
    element = if isNative then GoIndex (arg 0) index
      else GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ GoVar valName, GoCall (GoVar "int") [ index ] ]
    converted = coerceGoExpr codegenStateRef modNameStr element source.elementType elementType
    payload = coerceGoExpr codegenStateRef modNameStr converted elementType slotTy
    arrayLen = if isNative then GoCall (GoVar "len") [ arg 0 ]
      else GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar valName ]
    inBounds = if isNative then
      GoBinOp "<" (GoCall (GoVar "uint64") [ index ]) (GoCall (GoVar "uint64") [ arrayLen ])
      else GoBinOp "&&"
        (GoBinOp ">=" index (rawGo "0"))
        (GoBinOp "<" index (GoCall (GoVar "int64") [ arrayLen ]))
    setupStmts = if isNative then [] else [ GoAssign valName (arg 0) ]
    justVal = GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ] [ payload, rawGo "true" ]
    nothingVal = GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ] [ zeroGoExpr slotTy, rawGo "false" ]
    indexStmts = foldl (\acc s -> acc <> StmtLeaf s) StmtEmpty
      (setupStmts <> [ GoAssign resName nothingVal, GoIfElse inBounds [ GoMutate resName justVal ] [] ])
  in
    { stmts: captured.stmts <> indexStmts, expr: GoVar resName, exprType: maybeStructTy, nextId: captured.nextId + 1 }

-- OpArrayIndex requires an in-bounds index. Its source binding precedes the
-- index's statements; unlike safeIndex, it does not defer both into an IIFE.
unsafeIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
unsafeIndex translate context@{ codegenStateRef, modNameStr } nextId arrayArg indexArg =
  let
    child = childContext context Nothing
    array = unwrapBoxedArray (translate child nextId (withoutArrayAnnotation arrayArg))
    arrayName = "arrayUnsafe_value_" <> show array.nextId
    sourceName = "arrayUnsafe_source_" <> show array.nextId
    isNative = case array.exprType of
      TypeNativeArray _ -> true
      _ -> false
    source = arraySource arrayName sourceName array.exprType
    index = translate child (array.nextId + 1) indexArg
    indexName = "arrayUnsafe_index_" <> show index.nextId
    elementType = selectedType context arrayArg source.elementType
    selected = if isNative then GoIndex (rawGo ("(" <> source.target <> ")")) (GoVar indexName)
      else GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ GoVar arrayName, GoCall (GoVar "int") [ GoVar indexName ] ]
    converted = coerceGoExpr codegenStateRef modNameStr selected source.elementType elementType
  in
    { stmts: array.stmts
        <> StmtLeaf (GoAssign arrayName array.expr)
        <> (if isNative then StmtLeaf source.assignment else StmtEmpty)
        <> index.stmts
        <> StmtLeaf (GoAssign indexName (coerceGoExpr codegenStateRef modNameStr index.expr index.exprType TypeInt64))
    , expr: converted
    , exprType: elementType
    , nextId: index.nextId + 1
    }

unwrapBoxedArray :: ExprResult -> ExprResult
unwrapBoxedArray r = case r.expr of
  GoUnboxIntArray inner -> r { expr = inner, exprType = TypeValue }
  _ -> r

-- Typed array coercions are element-wise. Moving this coercion onto the
-- selected element preserves its TAST type without copying the container.
withoutArrayAnnotation :: TcoExpr -> TcoExpr
withoutArrayAnnotation (TcoExpr _ (Typed (Array _) inner)) = withoutArrayAnnotation inner
withoutArrayAnnotation arg = arg

selectedType :: ExprContext -> TcoExpr -> GoType -> GoType
selectedType { metadata, modNameStr } arrayArg fallback = case getExprType arrayArg of
  Array inner -> goTypeOf metadata modNameStr inner
  _ -> fallback

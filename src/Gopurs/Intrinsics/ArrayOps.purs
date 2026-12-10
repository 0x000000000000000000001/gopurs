module Gopurs.Intrinsics.ArrayOps
  ( emit
  , emitEffectST
  , emitBindST
  , emitLetBindST
  , stringComparator
  , numberComparator
  , MapMaybePlan(..)
  , analyzeMapMaybe
  , UnfoldStepPlan(..)
  , analyzeUnfoldr
  , analyzeUnfoldr1
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractExprFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..)) as CoreFn
import PureScript.Backend.Optimizer.CoreFn (ExprType(ADT, Any, Array, Boolean, Int, Number), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendOperator(Op1), BackendOperator1(OpIsTag), BackendSyntax(..), Level, Pair(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args =
  case emitNub translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitSortDirect translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitPartition translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitMapMaybe translate context nextId expression fn args of
          Just r -> Just r
          Nothing -> case emitUnzipZip translate context nextId expression fn args of
            Just r -> Just r
            Nothing -> case emitEnumFromTo translate context nextId expression fn args of
              Just r -> Just r
              Nothing -> emitUnfoldr translate context nextId expression fn args

-- Native typed Data.Array.partition / partitionImpl for inline 1-arg predicate
-- lambdas, avoiding boxed closure calls and boxed record construction.
emitPartition :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitPartition translate context@{ codegenStateRef, metadata, modNameStr } nextId fn args = do
  guard (namedPrefix "Data.Array" "partition" fn || named "Data.Array" "partitionImpl" fn)
  Tuple predArg xsArg <- case args of
    [ p, xs ] -> Just (Tuple p xs)
    _ -> Nothing
  Tuple param predBody <- case unwrapTcoExpr predArg of
    Abs params body | NEA.length params == 1 -> Just (Tuple (NEA.head params) body)
    UncurriedAbs [ p ] body -> Just (Tuple p body)
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    srcValVar = "part_in_" <> suffix
    srcVar = "part_src_" <> suffix
    elemVar = "part_x_" <> suffix
    yesVar = "part_yes_" <> suffix
    noVar = "part_no_" <> suffix
    hintedElemTy = case getExprType xsArg of
      Array inner ->
        let gt = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr inner
        in case gt of
          TypeInt64 -> Just TypeInt64
          TypeFloat64 -> Just TypeFloat64
          TypeString -> Just TypeString
          _ -> Nothing
      _ -> Nothing
    { setupStmts, elemGoTy } = case rXs.exprType, hintedElemTy of
      TypeNativeArray inner, _ ->
        { setupStmts: [ GoAssign srcVar rXs.expr ], elemGoTy: inner }
      TypeValue, Just TypeInt64 ->
        { setupStmts: [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ rXs.expr ]) ], elemGoTy: TypeInt64 }
      TypeValue, Just TypeFloat64 ->
        { setupStmts: [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ rXs.expr ]) ], elemGoTy: TypeFloat64 }
      TypeValue, Just TypeString ->
        { setupStmts: [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ rXs.expr ]) ], elemGoTy: TypeString }
      _, _ ->
        let s = arraySource srcValVar srcVar rXs.exprType
        in { setupStmts: [ GoAssign srcValVar rXs.expr, s.assignment ], elemGoTy: s.elementType }
    Tuple pIdent pLvl = param
    predCtx = (childContext context (Just Boolean))
      { bound = Map.insert (localId pIdent pLvl) { name: elemVar, goType: elemGoTy } context.bound
      , mbExpectedGoType = Just TypeBool
      }
    rPred = translate predCtx (rXs.nextId + 1) predBody
    condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
    sliceTy = TypeNativeArray elemGoTy
    sliceTyStr = goTypeToStr sliceTy
    recTy = TypeRecord [ Tuple "no" sliceTy, Tuple "yes" sliceTy ]
    bodyStmts =
      setupStmts
      <> [ GoAssign yesVar (GoCall (GoVar "make") [ rawGo sliceTyStr, GoInt 0, rawGo ("len(" <> srcVar <> ")/2") ])
         , GoAssign noVar (GoCall (GoVar "make") [ rawGo sliceTyStr, GoInt 0, rawGo ("len(" <> srcVar <> ")/2") ])
         , GoForRange ("_, " <> elemVar <> " := range " <> srcVar)
             ([ GoMutate "_" (GoVar elemVar) ]
               <> flattenStmts rPred.stmts
               <> [ GoIfElse condExpr
                      [ GoMutate yesVar (GoCall (GoVar "append") [ GoVar yesVar, GoVar elemVar ]) ]
                      [ GoMutate noVar (GoCall (GoVar "append") [ GoVar noVar, GoVar elemVar ]) ]
                  ])
         ]
    resExpr = GoCall (GoFuncLit [] bodyStmts (GoRecordDict recTy [ Tuple "no" (GoVar noVar), Tuple "yes" (GoVar yesVar) ]) recTy) []
  pure
    { stmts: rXs.stmts
    , expr: resExpr
    , exprType: recTy
    , nextId: rPred.nextId
    }

-- ---- Canonical primitive dictionary & comparator checks ----

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

stringComparator :: TcoExpr -> Boolean
stringComparator expr = case unwrapTcoExpr expr of
  Accessor dict (GetProp "compare") -> named "Data.Ord" "ordString" dict
  _ ->
    let Tuple fn spine = collectGoSpine expr
    in (named "Data.Ord" "compare" fn && case getGoSpineArgs spine of
          [ dict ] -> named "Data.Ord" "ordString" dict
          _ -> false)
      || ArraySort.isCanonicalOrdImpl "ordStringImpl" expr

numberComparator :: TcoExpr -> Boolean
numberComparator expr = case unwrapTcoExpr expr of
  Accessor dict (GetProp "compare") -> named "Data.Ord" "ordNumber" dict
  _ ->
    let Tuple fn spine = collectGoSpine expr
    in (named "Data.Ord" "compare" fn && case getGoSpineArgs spine of
          [ dict ] -> named "Data.Ord" "ordNumber" dict
          _ -> false)
      || ArraySort.isCanonicalOrdImpl "ordNumberImpl" expr

data PrimKind = PrimInt | PrimString | PrimNumber

primFromOrd :: TcoExpr -> Maybe PrimKind
primFromOrd dict
  | named "Data.Ord" "ordInt" dict = Just PrimInt
  | named "Data.Ord" "ordString" dict = Just PrimString
  | named "Data.Ord" "ordNumber" dict = Just PrimNumber
  | otherwise = Nothing

primFromComp :: TcoExpr -> Maybe PrimKind
primFromComp comp
  | ArraySort.intComparator comp = Just PrimInt
  | stringComparator comp = Just PrimString
  | numberComparator comp = Just PrimNumber
  | otherwise = Nothing

primFromEq :: TcoExpr -> Maybe PrimKind
primFromEq dict
  | named "Data.Eq" "eqInt" dict = Just PrimInt
  | named "Data.Eq" "eqString" dict = Just PrimString
  | named "Data.Eq" "eqNumber" dict = Just PrimNumber
  | otherwise = Nothing

-- ---- 1. Data.Array.nub / nubBy / nubEq on canonical primitive Ord/Eq ----

emitNub :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitNub translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple kind arrArg <- case args of
    [ a0, a1 ]
      | namedPrefix "Data.Array" "nub" fn -> (\k -> Tuple k a1) <$> primFromOrd a0
      | namedPrefix "Data.Array" "nubBy" fn -> (\k -> Tuple k a1) <$> primFromComp a0
      | namedPrefix "Data.Array" "nubEq" fn -> (\k -> Tuple k a1) <$> primFromEq a0
    _ -> Nothing
  let
    resArr = translate (childContext context Nothing) nextId arrArg
    Tuple runtimeFn goElem = case kind of
      PrimInt -> Tuple "NubIntArray" TypeInt64
      PrimString -> Tuple "NubStringArray" TypeString
      PrimNumber -> Tuple "NubFloatArray" TypeFloat64
    nativeArg = case kind, resArr.exprType of
      PrimInt, TypeNativeArray TypeInt64 -> resArr.expr
      PrimInt, TypeValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ resArr.expr ]
      _, _ -> coerceGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType (TypeNativeArray goElem)
  pure
    { stmts: resArr.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") runtimeFn) [ nativeArg ]
    , exprType: TypeNativeArray goElem
    , nextId: resArr.nextId
    }

-- ---- 2. Data.Array.sort / sortBy on canonical Int / String / Number ----

emitSortDirect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSortDirect translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple kind arrArg <- case args of
    [ a0, a1 ]
      | namedPrefix "Data.Array" "sort" fn -> (\k -> Tuple k a1) <$> primFromOrd a0
      | namedPrefix "Data.Array" "sortBy" fn -> (\k -> Tuple k a1) <$> primFromComp a0
    _ -> Nothing
  -- Keep Int sorting on ArraySort / slices.Sort cleanly; here we handle String, Number, and Int directly
  let
    resArr = translate (childContext context Nothing) nextId arrArg
    goElem = case kind of
      PrimInt -> TypeInt64
      PrimString -> TypeString
      PrimNumber -> TypeFloat64
    sliceTyStr = goTypeToStr (TypeNativeArray goElem)
    srcExpr = case kind, resArr.exprType of
      PrimInt, TypeValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ resArr.expr ]
      PrimString, TypeValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resArr.expr ]
      PrimNumber, TypeValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ resArr.expr ]
      _, _ -> coerceGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType (TypeNativeArray goElem)
    suffix = show resArr.nextId
    inName = "arraySortDirect_in_" <> suffix
    outName = "arraySortDirect_out_" <> suffix
    slices name = GoRaw { text: "slices." <> name, imports: [ "slices" ] }
    body =
      [ GoAssign inName srcExpr
      , GoAssign outName (GoCall (GoVar "make") [ rawGo sliceTyStr, GoCall (GoVar "len") [ GoVar inName ] ])
      , GoCall (GoVar "copy") [ GoVar outName, GoVar inName ]
      , GoIfElse (GoBinOp ">=" (GoCall (GoVar "len") [ GoVar outName ]) (GoInt 2))
          [ GoCall (slices "Sort") [ GoVar outName ] ] []
      ]
  pure
    { stmts: resArr.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar outName) (TypeNativeArray goElem)) []
    , exprType: TypeNativeArray goElem
    , nextId: resArr.nextId + 1
    }

-- ---- 3. Data.Array.mapMaybe on lambda returning Maybe T ----

data MapMaybePlan
  = MMNothing
  | MMJust TcoExpr
  | MMFail String
  | MMLet (Maybe Ident) Level TcoExpr MapMaybePlan
  | MMBranch (Array (Tuple TcoExpr MapMaybePlan)) MapMaybePlan

analyzeMapMaybe :: TcoExpr -> Maybe MapMaybePlan
analyzeMapMaybe expr = case unwrapTcoExpr expr of
  Branch branches def ->
    MMBranch
      <$> traverse (\(Pair c b) -> Tuple c <$> analyzeMapMaybe b) (NEA.toArray branches)
      <*> analyzeMapMaybe def
  Let ident lvl val body -> MMLet ident lvl val <$> analyzeMapMaybe body
  CtorSaturated (Qualified owner _) _ _ (Ident name) fields | owner == Just (ModuleName "Data.Maybe") ->
    case name, fields of
      "Nothing", [] -> Just MMNothing
      "Just", [ Tuple _ val ] -> Just (MMJust val)
      _, _ -> Nothing
  Fail msg -> Just (MMFail msg)
  _ -> Nothing

firstJustType :: MapMaybePlan -> Maybe ExprType
firstJustType = case _ of
  MMJust val -> case getExprType val of
    Any -> Nothing
    t -> Just t
  MMLet _ _ _ body -> firstJustType body
  MMBranch branches def ->
    case Array.findMap (\(Tuple _ b) -> firstJustType b) branches of
      Just t -> Just t
      Nothing -> firstJustType def
  _ -> Nothing

emitMapMaybePlan :: TranslateExpr -> ExprContext -> Int -> String -> GoType -> MapMaybePlan -> { stmts :: Array GoExpr, nextId :: Int }
emitMapMaybePlan translate context@{ codegenStateRef, modNameStr } nextId outName outElemTy = case _ of
  MMNothing -> { stmts: [], nextId }
  MMJust val ->
    let r = translate (childContext context Nothing) nextId val
        coerced = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType outElemTy
    in { stmts: flattenStmts r.stmts <> [ GoMutate outName (GoCall (GoVar "append") [ GoVar outName, coerced ]) ], nextId: r.nextId }
  MMFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId }
  MMLet ident lvl val body ->
    let r = translate (childContext context Nothing) nextId val
        origKey = localId ident lvl
        varName = origKey <> "_mm_" <> show r.nextId
        bound' = Map.insert origKey { name: varName, goType: r.exprType } context.bound
        rest = emitMapMaybePlan translate (context { bound = bound' }) (r.nextId + 1) outName outElemTy body
    in { stmts: flattenStmts r.stmts <> [ GoAssign varName r.expr ] <> rest.stmts, nextId: rest.nextId }
  MMBranch branches def ->
    let
      step acc (Tuple cond body) =
        let tc = translate (childContext context Nothing) acc.nextId cond
            tb = emitMapMaybePlan translate context tc.nextId outName outElemTy body
        in { stmts: tc.stmts, cond: coerceGoExpr codegenStateRef modNameStr tc.expr tc.exprType TypeBool, body: tb.stmts, nextId: tb.nextId }
      buildChain idx nid = case Array.index branches idx of
        Nothing -> emitMapMaybePlan translate context nid outName outElemTy def
        Just br ->
          let res = step { nextId: nid } br
              elseRes = buildChain (idx + 1) res.nextId
          in { stmts: flattenStmts res.stmts <> [ GoIfElse res.cond res.body elseRes.stmts ], nextId: elseRes.nextId }
    in buildChain 0 nextId

emitMapMaybe :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMapMaybe translate context@{ metadata, modNameStr } nextId expression fn args = do
  guard (namedPrefix "Data.Array" "mapMaybe" fn && Array.length args == 2)
  cb <- Array.index args 0
  arrArg <- Array.index args 1
  Tuple paramKey bodyPlan <- case unwrapTcoExpr cb of
    Abs params body | NEA.length params == 1 -> do
      let Tuple ident lvl = NEA.head params
      plan <- analyzeMapMaybe body
      pure (Tuple (localId ident lvl) plan)
    _ -> Nothing
  let
    outElemExprTy = case getExprType expression of
      Array t -> t
      _ -> Any
    outElemGoTy = case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr outElemExprTy of
      TypeValue -> case context.mbExpectedGoType of
        Just (TypeNativeArray t) -> t
        _ -> case firstJustType bodyPlan of
          Just t -> exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr t
          Nothing -> TypeValue
      t -> t
    inElemExprTy = case getExprType arrArg of
      Array t -> t
      _ -> Any
    inElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr inElemExprTy
    resArr = translate (childContext context Nothing) nextId arrArg
    suffix = show resArr.nextId
    inName = "mapMaybe_in_" <> suffix
    srcName = "mapMaybe_src_" <> suffix
    outName = "mapMaybe_out_" <> suffix
    elemName = "mapMaybe_v_" <> suffix
    src = case resArr.exprType, inElemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcName (GoVar inName), elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ GoVar inName ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoVar inName ]), elemGo: TypeString }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ GoVar inName ]), elemGo: TypeFloat64 }
      _, _ ->
        let s = arraySource inName srcName resArr.exprType
        in { assign: s.assignment, elemGo: s.elementType }
    bodyBound = Map.insert paramKey { name: elemName, goType: src.elemGo } context.bound
    emitted = emitMapMaybePlan translate (context { bound = bodyBound }) (resArr.nextId + 1) outName outElemGoTy bodyPlan
    outSliceStr = goTypeToStr (TypeNativeArray outElemGoTy)
    loopBody =
      [ GoAssign inName resArr.expr
      , src.assign
      , GoAssign outName (GoCall (GoVar "make") [ rawGo outSliceStr, GoInt 0, GoCall (GoVar "len") [ GoVar srcName ] ])
      , GoForRange ("_, " <> elemName <> " := range " <> srcName) emitted.stmts
      ]
  pure
    { stmts: resArr.stmts
    , expr: GoCall (GoFuncLit [] loopBody (GoVar outName) (TypeNativeArray outElemGoTy)) []
    , exprType: TypeNativeArray outElemGoTy
    , nextId: emitted.nextId
    }

-- ---- 4. Algebraic fusion: Data.Array.unzip (Data.Array.zip xs ys) ----

matchZipArgs :: TcoExpr -> Maybe (Tuple TcoExpr TcoExpr)
matchZipArgs expr = case unwrapTcoExpr expr of
  UncurriedApp fn args | named "Data.Array" "zipWithImpl" fn && Array.length args == 3 -> do
    f0 <- Array.index args 0
    guard (named "Data.Tuple" "Tuple" f0)
    Tuple <$> Array.index args 1 <*> Array.index args 2
  _ ->
    let Tuple fn spine = collectGoSpine expr
        args = getGoSpineArgs spine
    in case args of
      [ a, b ] | namedPrefix "Data.Array" "zip" fn -> Just (Tuple a b)
      [ f0, a, b ] | namedPrefix "Data.Array" "zipWith" fn && named "Data.Tuple" "Tuple" f0 -> Just (Tuple a b)
      _ -> Nothing

emitUnzipZip :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUnzipZip translate context@{ metadata, codegenStateRef, modNameStr } nextId expression fn args = do
  guard (namedPrefix "Data.Array" "unzip" fn && Array.length args == 1)
  arg0 <- Array.index args 0
  Tuple xsExpr ysExpr <- matchZipArgs arg0
  let
    Tuple leftFromExpr rightFromExpr = case getExprType expression of
      ADT _ [ "Data", "Tuple", "Tuple" ] [ Array l, Array r ] -> Tuple l r
      _ -> Tuple Any Any
    leftElemExprTy = case leftFromExpr, getExprType xsExpr of
      Any, Array l -> l
      l, _ -> l
    rightElemExprTy = case rightFromExpr, getExprType ysExpr of
      Any, Array r -> r
      r, _ -> r
    leftElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr leftElemExprTy
    rightElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr rightElemExprTy
    resX = translate (childContext context Nothing) nextId xsExpr
    resY = translate (childContext context Nothing) resX.nextId ysExpr
    suffix = show resY.nextId
    xSrc = "unzipZip_x_" <> suffix
    ySrc = "unzipZip_y_" <> suffix
    nName = "unzipZip_n_" <> suffix
    lOut = "unzipZip_l_" <> suffix
    rOut = "unzipZip_r_" <> suffix
    toSlice expr' exprTy elemGo = case exprTy, elemGo of
      TypeNativeArray _, _ -> expr'
      TypeValue, TypeInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ expr' ]
      TypeValue, TypeString -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ expr' ]
      TypeValue, TypeFloat64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ expr' ]
      _, _ -> coerceGoExpr codegenStateRef modNameStr expr' exprTy (TypeNativeArray elemGo)
    lSliceTy = TypeNativeArray leftElemGoTy
    rSliceTy = TypeNativeArray rightElemGoTy
    tupleExprTy = ADT "Data.Tuple.Tuple" [ "Data", "Tuple", "Tuple" ] [ Array leftElemExprTy, Array rightElemExprTy ]
    prepared = AdtExprs.prepareSaturated metadata modNameStr (Just (ModuleName "Data.Tuple")) "Tuple" tupleExprTy
    f0Ty = (AdtExprs.saturatedFieldType prepared 0).goType
    f1Ty = (AdtExprs.saturatedFieldType prepared 1).goType
    xIsRawVal = resX.exprType == TypeValue && f0Ty == TypeValue
    yIsRawVal = resY.exprType == TypeValue && f1Ty == TypeValue
    boxSlice isRaw varName sliceTy targetTy =
      if isRaw then GoVar varName
      else case sliceTy, targetTy of
        TypeNativeArray TypeInt64, TypeValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "IntArrayRaw") [ GoVar varName ]
        _, _ -> coerceGoExpr codegenStateRef modNameStr (GoVar varName) sliceTy targetTy
    ctorRes = AdtExprs.saturated codegenStateRef prepared
      { exprs: [ boxSlice xIsRawVal lOut lSliceTy f0Ty
               , boxSlice yIsRawVal rOut rSliceTy f1Ty
               ]
      , exprTypes: [ f0Ty, f1Ty ]
      }
    -- PureScript arrays are immutable; capping capacity at n (or SliceArrayCap
    -- for boxed Value arrays to preserve TypeInt32Array without copying) ensures
    -- no subsequent append can alias the backing array while avoiding all copies.
    xInit = if xIsRawVal then resX.expr else toSlice resX.expr resX.exprType leftElemGoTy
    yInit = if yIsRawVal then resY.expr else toSlice resY.expr resY.exprType rightElemGoTy
    xLen = if xIsRawVal then GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar xSrc ] else GoCall (GoVar "len") [ GoVar xSrc ]
    yLen = if yIsRawVal then GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar ySrc ] else GoCall (GoVar "len") [ GoVar ySrc ]
    lInit = if xIsRawVal then GoCall (GoSelector (GoVar "gopurs_runtime") "SliceArrayCap") [ GoVar xSrc, GoVar nName ] else rawGo (xSrc <> "[:" <> nName <> ":" <> nName <> "]")
    rInit = if yIsRawVal then GoCall (GoSelector (GoVar "gopurs_runtime") "SliceArrayCap") [ GoVar ySrc, GoVar nName ] else rawGo (ySrc <> "[:" <> nName <> ":" <> nName <> "]")
    body =
      [ GoAssign xSrc xInit
      , GoAssign ySrc yInit
      , GoAssign nName xLen
      , GoIfElse (GoBinOp "<" yLen (GoVar nName))
          [ GoMutate nName yLen ] []
      , GoAssign lOut lInit
      , GoAssign rOut rInit
      ]
  pure
    { stmts: resX.stmts <> resY.stmts
    , expr: GoCall (GoFuncLit [] body ctorRes.expr ctorRes.exprType) []
    , exprType: ctorRes.exprType
    , nextId: resY.nextId + 1
    }

-- ---- 5. Data.Enum.enumFromTo on Array Int ----

emitEnumFromTo :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEnumFromTo translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  guard (namedPrefix "Data.Enum" "enumFromTo" fn)
  let
    expectsIntArray = getExprType expression == Array Int
      || context.mbExpectedGoType == Just (TypeNativeArray TypeInt64)
      || context.mbExpectedExprType == Just (Array Int)
  Tuple fromArg toArg <- case args of
    [ a, b ] | expectsIntArray ->
      Just (Tuple a b)
    [ enumDict, unfoldDict, a, b ]
      | named "Data.Enum" "enumInt" enumDict
      && (named "Data.Unfoldable1" "unfoldable1Array" unfoldDict || named "Data.Unfoldable" "unfoldableArray" unfoldDict) ->
        Just (Tuple a b)
    _ -> Nothing
  let
    resA = translate (childContext context Nothing) nextId fromArg
    resB = translate (childContext context Nothing) resA.nextId toArg
    aInt = coerceGoExpr codegenStateRef modNameStr resA.expr resA.exprType TypeInt64
    bInt = coerceGoExpr codegenStateRef modNameStr resB.expr resB.exprType TypeInt64
  pure
    { stmts: resA.stmts <> resB.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "EnumFromToIntArray") [ aInt, bInt ]
    , exprType: TypeNativeArray TypeInt64
    , nextId: resB.nextId
    }

-- ---- 6. Data.Unfoldable.unfoldr / Data.Unfoldable1.unfoldr1 on Array ----

data UnfoldStepPlan
  = USStop
  | USYield TcoExpr TcoExpr
  | USYieldLast TcoExpr
  | USFail String
  | USLet (Maybe Ident) Level TcoExpr UnfoldStepPlan
  | USBranch (Array (Tuple TcoExpr UnfoldStepPlan)) UnfoldStepPlan

analyzeUnfoldr :: TcoExpr -> Maybe UnfoldStepPlan
analyzeUnfoldr expr = case unwrapTcoExpr expr of
  Branch branches def ->
    USBranch
      <$> traverse (\(Pair c b) -> Tuple c <$> analyzeUnfoldr b) (NEA.toArray branches)
      <*> analyzeUnfoldr def
  Let ident lvl val body -> USLet ident lvl val <$> analyzeUnfoldr body
  CtorSaturated (Qualified owner _) _ _ (Ident name) fields | owner == Just (ModuleName "Data.Maybe") ->
    case name, fields of
      "Nothing", [] -> Just USStop
      "Just", [ Tuple _ inner ] -> case unwrapTcoExpr inner of
        CtorSaturated (Qualified tOwner _) _ _ (Ident "Tuple") [ Tuple _ elemExpr, Tuple _ nextExpr ]
          | tOwner == Just (ModuleName "Data.Tuple") -> Just (USYield elemExpr nextExpr)
        _ -> Nothing
      _, _ -> Nothing
  Fail msg -> Just (USFail msg)
  _ -> Nothing

analyzeUnfoldr1 :: TcoExpr -> Maybe UnfoldStepPlan
analyzeUnfoldr1 expr = case unwrapTcoExpr expr of
  Branch branches def ->
    USBranch
      <$> traverse (\(Pair c b) -> Tuple c <$> analyzeUnfoldr1 b) (NEA.toArray branches)
      <*> analyzeUnfoldr1 def
  Let ident lvl val body -> USLet ident lvl val <$> analyzeUnfoldr1 body
  CtorSaturated (Qualified tOwner _) _ _ (Ident "Tuple") [ Tuple _ elemExpr, Tuple _ mbNext ]
    | tOwner == Just (ModuleName "Data.Tuple") -> case unwrapTcoExpr mbNext of
      CtorSaturated (Qualified mOwner _) _ _ (Ident "Nothing") [] | mOwner == Just (ModuleName "Data.Maybe") ->
        Just (USYieldLast elemExpr)
      CtorSaturated (Qualified mOwner _) _ _ (Ident "Just") [ Tuple _ nextExpr ] | mOwner == Just (ModuleName "Data.Maybe") ->
        Just (USYield elemExpr nextExpr)
      _ -> Nothing
  Fail msg -> Just (USFail msg)
  _ -> Nothing

firstYieldType :: UnfoldStepPlan -> Maybe ExprType
firstYieldType = case _ of
  USYield elemExpr _ -> case getExprType elemExpr of
    Any -> Nothing
    t -> Just t
  USYieldLast elemExpr -> case getExprType elemExpr of
    Any -> Nothing
    t -> Just t
  USLet _ _ _ body -> firstYieldType body
  USBranch branches def ->
    case Array.findMap (\(Tuple _ b) -> firstYieldType b) branches of
      Just t -> Just t
      Nothing -> firstYieldType def
  _ -> Nothing

emitUnfoldPlan :: TranslateExpr -> ExprContext -> Int -> String -> String -> GoType -> GoType -> UnfoldStepPlan -> { stmts :: Array GoExpr, nextId :: Int }
emitUnfoldPlan translate context@{ codegenStateRef, modNameStr } nextId outName stateName elemGoTy stateGoTy = case _ of
  USStop -> { stmts: [ rawGo "break" ], nextId }
  USYield elemExpr nextExpr ->
    let rE = translate (childContext context Nothing) nextId elemExpr
        rN = translate (childContext context Nothing) rE.nextId nextExpr
        eVal = coerceGoExpr codegenStateRef modNameStr rE.expr rE.exprType elemGoTy
        nVal = coerceGoExpr codegenStateRef modNameStr rN.expr rN.exprType stateGoTy
    in { stmts: flattenStmts rE.stmts <> flattenStmts rN.stmts <>
          [ GoMutate outName (GoCall (GoVar "append") [ GoVar outName, eVal ])
          , GoMutate stateName nVal
          ]
       , nextId: rN.nextId
       }
  USYieldLast elemExpr ->
    let rE = translate (childContext context Nothing) nextId elemExpr
        eVal = coerceGoExpr codegenStateRef modNameStr rE.expr rE.exprType elemGoTy
    in { stmts: flattenStmts rE.stmts <>
          [ GoMutate outName (GoCall (GoVar "append") [ GoVar outName, eVal ])
          , rawGo "break"
          ]
       , nextId: rE.nextId
       }
  USFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId }
  USLet ident lvl val body ->
    let r = translate (childContext context Nothing) nextId val
        origKey = localId ident lvl
        varName = origKey <> "_uf_" <> show r.nextId
        bound' = Map.insert origKey { name: varName, goType: r.exprType } context.bound
        rest = emitUnfoldPlan translate (context { bound = bound' }) (r.nextId + 1) outName stateName elemGoTy stateGoTy body
    in { stmts: flattenStmts r.stmts <> [ GoAssign varName r.expr ] <> rest.stmts, nextId: rest.nextId }
  USBranch branches def ->
    let
      buildChain idx nid = case Array.index branches idx of
        Nothing -> emitUnfoldPlan translate context nid outName stateName elemGoTy stateGoTy def
        Just (Tuple cond body) ->
          let tc = translate (childContext context Nothing) nid cond
              tb = emitUnfoldPlan translate context tc.nextId outName stateName elemGoTy stateGoTy body
              elseRes = buildChain (idx + 1) tb.nextId
          in { stmts: flattenStmts tc.stmts <>
                [ GoIfElse (coerceGoExpr codegenStateRef modNameStr tc.expr tc.exprType TypeBool) tb.stmts elseRes.stmts ]
             , nextId: elseRes.nextId
             }
    in buildChain 0 nextId

emitUnfoldr :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUnfoldr translate context@{ metadata, modNameStr } nextId expression fn args = do
  { isUnfold1, stepArg, initArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "unfoldr"), [ s, i ] | named "Data.Unfoldable" "unfoldableArray" dict ->
      Just { isUnfold1: false, stepArg: s, initArg: i }
    Accessor dict (GetProp "unfoldr1"), [ s, i ] | named "Data.Unfoldable1" "unfoldable1Array" dict ->
      Just { isUnfold1: true, stepArg: s, initArg: i }
    _, [ dict, s, i ] | namedPrefix "Data.Unfoldable" "unfoldr" fn && named "Data.Unfoldable" "unfoldableArray" dict ->
      Just { isUnfold1: false, stepArg: s, initArg: i }
    _, [ dict, s, i ] | namedPrefix "Data.Unfoldable1" "unfoldr1" fn && named "Data.Unfoldable1" "unfoldable1Array" dict ->
      Just { isUnfold1: true, stepArg: s, initArg: i }
    _, [ _, _, _, _, s, i ] | named "Data.Unfoldable" "unfoldrArrayImpl" fn ->
      Just { isUnfold1: false, stepArg: s, initArg: i }
    _, [ _, _, _, _, s, i ] | named "Data.Unfoldable1" "unfoldr1ArrayImpl" fn ->
      Just { isUnfold1: true, stepArg: s, initArg: i }
    _, _ -> Nothing
  Tuple paramKey plan <- case unwrapTcoExpr stepArg of
    Abs params body | NEA.length params == 1 -> do
      let Tuple ident lvl = NEA.head params
      p <- if isUnfold1 then analyzeUnfoldr1 body else analyzeUnfoldr body
      pure (Tuple (localId ident lvl) p)
    _ -> Nothing
  let
    elemExprTy = case getExprType expression of
      Array t -> t
      _ -> Any
    elemGoTy = case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr elemExprTy of
      TypeValue -> case context.mbExpectedGoType of
        Just (TypeNativeArray t) -> t
        _ -> case firstYieldType plan of
          Just t -> exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr t
          Nothing -> TypeValue
      t -> t
    resInit = translate (childContext context Nothing) nextId initArg
    stateGoTy = resInit.exprType
    suffix = show resInit.nextId
    stateName = "unfoldr_s_" <> suffix
    stateSnapName = "unfoldr_cur_" <> suffix
    outName = "unfoldr_out_" <> suffix
    -- Escaping closures must capture this iteration's immutable state snapshot.
    bodyBound = Map.insert paramKey { name: stateSnapName, goType: stateGoTy } context.bound
    emitted = emitUnfoldPlan translate (context { bound = bodyBound }) (resInit.nextId + 1) outName stateName elemGoTy stateGoTy plan
    outSliceStr = goTypeToStr (TypeNativeArray elemGoTy)
    loopBody =
      [ GoAssign stateName resInit.expr
      , rawGo ("var " <> outName <> " " <> outSliceStr)
      , GoFor ("unfoldr_loop_" <> suffix)
          ([ GoAssign stateSnapName (GoVar stateName)
           , GoMutate "_" (GoVar stateSnapName)
           ] <> emitted.stmts)
      ]
  pure
    { stmts: resInit.stmts
    , expr: GoCall (GoFuncLit [] loopBody (GoVar outName) (TypeNativeArray elemGoTy)) []
    , exprType: TypeNativeArray elemGoTy
    , nextId: emitted.nextId
    }

-- ---- 7. Direct Data.Array.ST uncurried effect calls ----

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

emitEffectST :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEffectST translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget fn
  guard (target.mbMod == Just (ModuleName "Data.Array.ST"))
  let
    rt fnName = GoSelector (GoVar "gopurs_runtime") fnName
    tr1 a = translate (childContext context Nothing) nextId a
    tr2 a b =
      let ra = translate (childContext context Nothing) nextId a
          rb = translate (childContext context Nothing) ra.nextId b
      in Tuple ra rb
    tr3 a b c =
      let ra = translate (childContext context Nothing) nextId a
          rb = translate (childContext context Nothing) ra.nextId b
          rc = translate (childContext context Nothing) rb.nextId c
      in { ra, rb, rc }
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    toGoTy = exprTypeToGoType context.metadata.sharedRecords context.metadata.pointerAdtPaths context.metadata.enumAdts context.metadata.elidedCtors modNameStr
    isTypedRecordGo = case _ of
      TypeRecord fields -> Array.all (DirectEffects.isNoFuncDirectType <<< snd) fields
      _ -> false
    boxElemFn elemGo =
      GoFuncLit [ Tuple "_stElem" elemGo ] [] (boxGoExpr codegenStateRef modNameStr (GoVar "_stElem") elemGo) TypeValue
    unboxElemFn elemGo =
      GoFuncLit [ Tuple "_stVal" TypeValue ] [] (coerceGoExpr codegenStateRef modNameStr (GoVar "_stVal") TypeValue elemGo) elemGo
    stArrayElemGo arrExpr justExpr =
      let
        fromArrType = case _ of
          ADT "Data.Array.ST.STArray" _ [ _, elem ] -> Just elem
          CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ [ _ ]) [ elem ] -> Just elem
          CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ []) [ _, elem ] -> Just elem
          _ -> Nothing
        fromArr = case fromArrType (getExprType arrExpr) of
          Just e -> Just e
          Nothing -> case unwrapTcoExpr arrExpr of
            Local ident lvl -> Map.lookup (localId ident lvl) context.localExprTypes >>= fromArrType
            _ -> Nothing
        fromJust = case extractExprFuncType (getExprType justExpr) of
          Just { fArgs: [ elem ] } -> Just elem
          _ -> Nothing
        classifyExprTy ty = case ty of
          Int -> Just TypeInt64
          Number -> Just TypeFloat64
          Boolean -> Just TypeBool
          _ -> case toGoTy ty of
            gt | isTypedRecordGo gt -> Just gt
            _ -> Nothing
      in case fromArr >>= classifyExprTy of
        Just gt -> Just gt
        Nothing -> fromJust >>= classifyExprTy
    replicateArgs xsExpr = case unwrapTcoExpr xsExpr of
      UncurriedApp rFn [ countArg, valArg ] | named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
      _ ->
        let Tuple rFn rSpine = collectGoSpine xsExpr
        in case getGoSpineArgs rSpine of
          [ countArg, valArg ] | named "Data.Array" "replicate" rFn || named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
          _ -> Nothing
    rangeArgs xsExpr = case unwrapTcoExpr xsExpr of
      UncurriedApp rFn [ loArg, hiArg ] | named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
      _ ->
        let Tuple rFn rSpine = collectGoSpine xsExpr
        in case getGoSpineArgs rSpine of
          [ loArg, hiArg ] | named "Data.Array" "range" rFn || named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
          _ -> Nothing
  case target.name, args of
    "newImpl", [] ->
      Just { stmts: StmtEmpty, expr: GoCall (rt "STArrayNew") [], exprType: TypeValue, nextId }
    "new", [] ->
      Just { stmts: StmtEmpty, expr: GoCall (rt "STArrayNew") [], exprType: TypeValue, nextId }
    "thawImpl", [ xs ] -> case replicateArgs xs of
      Just (Tuple countArg valArg) ->
        let
          Tuple rc rv = tr2 countArg valArg
          callExpr = case rv.exprType of
            TypeInt64 -> GoCall (rt "STArrayReplicateInt") [ asInt rc, rv.expr ]
            TypeFloat64 -> GoCall (rt "STArrayReplicateFloat") [ asInt rc, rv.expr ]
            TypeBool -> GoCall (rt "STArrayReplicateBool") [ asInt rc, rv.expr ]
            elemGo | isTypedRecordGo elemGo ->
              GoCall (GoTypeApply (rt "STArrayReplicateTyped") [ elemGo ]) [ asInt rc, rv.expr, boxElemFn elemGo ]
            _ -> GoCall (rt "STArrayReplicate") [ asInt rc, box rv ]
        in Just { stmts: rc.stmts <> rv.stmts, expr: callExpr, exprType: TypeValue, nextId: rv.nextId }
      Nothing -> case rangeArgs xs of
        Just (Tuple loArg hiArg) ->
          let Tuple rl rh = tr2 loArg hiArg
          in Just { stmts: rl.stmts <> rh.stmts, expr: GoCall (rt "STArrayRangeInt") [ asInt rl, asInt rh ], exprType: TypeValue, nextId: rh.nextId }
        Nothing ->
          let
            r = tr1 xs
            callExpr = case r.exprType of
              TypeNativeArray TypeInt64 ->
                GoCall (rt "STArrayThawInts") [ r.expr ]
              TypeNativeArray TypeFloat64 ->
                GoCall (rt "STArrayThawFloats") [ r.expr ]
              TypeNativeArray TypeBool ->
                GoCall (rt "STArrayThawBools") [ r.expr ]
              TypeNativeArray elemGo | isTypedRecordGo elemGo ->
                GoCall (GoTypeApply (rt "STArrayThawTyped") [ elemGo ]) [ r.expr, boxElemFn elemGo ]
              _ -> GoCall (rt "STArrayThaw") [ box r ]
          in Just { stmts: r.stmts, expr: callExpr, exprType: TypeValue, nextId: r.nextId }
    "unsafeThawImpl", [ xs ] ->
      let r = tr1 xs
      in Just { stmts: r.stmts, expr: GoCall (rt "STArrayUnsafeThaw") [ box r ], exprType: TypeValue, nextId: r.nextId }
    "freezeImpl", [ arr ] ->
      let r = tr1 arr
      in Just { stmts: r.stmts, expr: GoCall (rt "STArrayFreeze") [ box r ], exprType: TypeValue, nextId: r.nextId }
    "unsafeFreezeImpl", [ arr ] ->
      let r = tr1 arr
      in Just { stmts: r.stmts, expr: GoCall (rt "STArrayUnsafeFreeze") [ box r ], exprType: TypeValue, nextId: r.nextId }
    "cloneImpl", [ arr ] ->
      let r = tr1 arr
      in Just { stmts: r.stmts, expr: GoCall (rt "STArrayClone") [ box r ], exprType: TypeValue, nextId: r.nextId }
    "lengthImpl", [ arr ] ->
      let r = tr1 arr
      in Just { stmts: r.stmts, expr: GoCall (rt "STArrayLength") [ box r ], exprType: TypeInt64, nextId: r.nextId }
    "pushImpl", [ val, arr ] ->
      let Tuple rv ra = tr2 val arr
          callExpr = case rv.exprType of
            TypeInt64 -> GoCall (rt "STArrayPushInt") [ box ra, rv.expr ]
            TypeFloat64 -> GoCall (rt "STArrayPushFloat") [ box ra, rv.expr ]
            TypeBool -> GoCall (rt "STArrayPushBool") [ box ra, rv.expr ]
            elemGo | isTypedRecordGo elemGo ->
              GoCall (GoTypeApply (rt "STArrayPushTyped") [ elemGo ]) [ box ra, rv.expr, boxElemFn elemGo ]
            _ -> GoCall (rt "STArrayPush") [ box ra, box rv ]
      in Just { stmts: rv.stmts <> ra.stmts, expr: callExpr, exprType: TypeInt64, nextId: ra.nextId }
    "pokeImpl", [ idx, val, arr ] ->
      let
        { ra: ri, rb: rv, rc: rarr } = tr3 idx val arr
        suffix = show rarr.nextId
        arrVar = "__stPoArr_" <> suffix
        idxVar = "__stPoIdx_" <> suffix
        valVar = "__stPoVal_" <> suffix
        slVar = "__stPoSl_" <> suffix
        okVar = "__stPoOk_" <> suffix
        emitInlinePoke sliceFn slowCall =
          let
            pre = ri.stmts <> rv.stmts <> rarr.stmts
              <> StmtLeaf (GoAssign idxVar (asInt ri))
              <> StmtLeaf (GoAssign valVar rv.expr)
              <> StmtLeaf (GoAssign arrVar (box rarr))
              <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
              <> StmtLeaf (GoIfElse
                    (rawGo (slVar <> " := " <> sliceFn <> "(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                    [ GoMutate (slVar <> "[" <> idxVar <> "]") (GoVar valVar)
                    , GoMutate okVar (rawGo "true")
                    ]
                    [ GoMutate okVar slowCall ])
          in Just { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }
      in case rv.exprType of
        TypeInt64 ->
          let
            sl64Var = "__stPoSl64_" <> suffix
            pre = ri.stmts <> rv.stmts <> rarr.stmts
              <> StmtLeaf (GoAssign idxVar (asInt ri))
              <> StmtLeaf (GoAssign valVar rv.expr)
              <> StmtLeaf (GoAssign arrVar (box rarr))
              <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
              <> StmtLeaf (GoIfElse
                    (rawGo (slVar <> " := gopurs_runtime.STArrayInt32s(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> ")) && int64(int32(" <> valVar <> ")) == " <> valVar))
                    [ GoMutate (slVar <> "[" <> idxVar <> "]") (GoCall (GoVar "int32") [ GoVar valVar ])
                    , GoMutate okVar (rawGo "true")
                    ]
                    [ GoIfElse
                        (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                        [ GoMutate (sl64Var <> "[" <> idxVar <> "]") (GoVar valVar)
                        , GoMutate okVar (rawGo "true")
                        ]
                        [ GoMutate okVar (GoCall (rt "STArrayPokeIntSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ]) ]
                    ])
          in Just { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }
        TypeFloat64 ->
          emitInlinePoke "gopurs_runtime.STArrayFloats"
            (GoCall (rt "STArrayPokeFloatSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ])
        TypeBool ->
          emitInlinePoke "gopurs_runtime.STArrayBools"
            (GoCall (rt "STArrayPokeBoolSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ])
        elemGo | isTypedRecordGo elemGo ->
          let tyStr = goTypeToStr elemGo
          in emitInlinePoke ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
            (GoCall (GoTypeApply (rt "STArrayPokeTypedSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, GoVar valVar, boxElemFn elemGo ])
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
                    [ GoMutate okVar (GoCall (rt "STArrayPokeValueSlow") [ GoVar arrVar, GoVar idxVar, GoVar valVar ]) ])
          in Just { stmts: pre, expr: GoVar okVar, exprType: TypeBool, nextId: rarr.nextId + 1 }
    "peekImpl", [ justFn, nothingVal, idx, arr ] | isCanonicalJust justFn && isCanonicalNothing nothingVal ->
      let
        Tuple ri rarr = tr2 idx arr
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
          in Just { stmts: pre, expr: GoVar resVar, exprType: maybeStructTy, nextId: rarr.nextId + 1 }
      in case stArrayElemGo arr justFn of
        Just TypeInt64 ->
          let
            maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeInt64, TypeBool ]
            structStr = goTypeToStr maybeStructTy
            sl64Var = "__stPkSl64_" <> suffix
            pre = ri.stmts <> rarr.stmts
              <> StmtLeaf (GoAssign idxVar (asInt ri))
              <> StmtLeaf (GoAssign arrVar (box rarr))
              <> StmtLeaf (rawGo ("var " <> resVar <> " " <> structStr))
              <> StmtLeaf (GoIfElse
                    (rawGo (slVar <> " := gopurs_runtime.STArrayInt32s(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> slVar <> "))"))
                    [ GoMutate resVar (rawGo (structStr <> "{int64(" <> slVar <> "[" <> idxVar <> "]), true}")) ]
                    [ GoIfElse
                        (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
                        [ GoMutate resVar (rawGo (structStr <> "{" <> sl64Var <> "[" <> idxVar <> "], true}")) ]
                        [ GoMutate resVar (GoCall (rt "STArrayPeekIntMaybeSlow") [ GoVar arrVar, GoVar idxVar ]) ]
                    ])
          in Just { stmts: pre, expr: GoVar resVar, exprType: maybeStructTy, nextId: rarr.nextId + 1 }
        Just TypeFloat64 ->
          emitInlinePeek TypeFloat64 "gopurs_runtime.STArrayFloats"
            (GoCall (rt "STArrayPeekFloatMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
        Just TypeBool ->
          emitInlinePeek TypeBool "gopurs_runtime.STArrayBools"
            (GoCall (rt "STArrayPeekBoolMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
        Just elemGo | isTypedRecordGo elemGo ->
          let tyStr = goTypeToStr elemGo
          in emitInlinePeek elemGo ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
            (GoCall (GoTypeApply (rt "STArrayPeekTypedMaybeSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, unboxElemFn elemGo ])
        _ ->
          emitInlinePeek TypeValue "gopurs_runtime.STArrayVals"
            (GoCall (rt "STArrayPeekValueMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
    "popImpl", [ justFn, nothingVal, arr ] | isCanonicalJust justFn && isCanonicalNothing nothingVal ->
      let rarr = tr1 arr
          Tuple helper maybeStructTy = case stArrayElemGo arr justFn of
            Just TypeInt64 -> Tuple "STArrayPopIntMaybe" (TypeStructValue "Data.Maybe.Maybe" [ TypeInt64, TypeBool ])
            Just TypeFloat64 -> Tuple "STArrayPopFloatMaybe" (TypeStructValue "Data.Maybe.Maybe" [ TypeFloat64, TypeBool ])
            _ -> Tuple "STArrayPopValueMaybe" (TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ])
      in Just { stmts: rarr.stmts, expr: GoCall (rt helper) [ box rarr ], exprType: maybeStructTy, nextId: rarr.nextId }
    "spliceImpl", [ start, count, xs, arr ] ->
      let
        rs = translate (childContext context Nothing) nextId start
        rc = translate (childContext context Nothing) rs.nextId count
        rx = translate (childContext context Nothing) rc.nextId xs
        ra = translate (childContext context Nothing) rx.nextId arr
      in Just
        { stmts: rs.stmts <> rc.stmts <> rx.stmts <> ra.stmts
        , expr: GoCall (rt "STArraySplice") [ asInt rs, asInt rc, box rx, box ra ]
        , exprType: TypeValue
        , nextId: ra.nextId
        }
    "sortByImpl", [ comp, toInt, arr ] -> do
      kind <- primFromComp comp
      conv <- ArraySort.staticOrderingConversion toInt
      guard (conv.lt < 0 && conv.eq == 0 && conv.gt > 0)
      let
        r = tr1 arr
        sortFn = case kind of
          PrimInt -> "STArraySortInt"
          PrimString -> "STArraySortString"
          PrimNumber -> "STArraySortFloat"
      pure { stmts: r.stmts, expr: GoCall (rt sortFn) [ box r ], exprType: TypeValue, nextId: r.nextId }
    _, _ -> Nothing

-- ---- 8. Direct ST EffectBind lowering: ST.for / ST.splice / ST.sort / ST.sortBy ----

emitLetBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetBindST translate context nextId actionIdent actionLevel factory body = case unwrapTcoExpr body of
  EffectBind resIdent resLevel action continuation -> do
    guard context.options.inEffectBlock
    case unwrapTcoExpr action of
      Local ident level | ident == actionIdent && level == actionLevel -> do
        guard (not (usesLocalST actionIdent actionLevel continuation))
        emitBindST translate context nextId resIdent resLevel factory continuation
      UncurriedEffectApp thawFn [ arg ]
        | named "Data.Array.ST" "thawImpl" thawFn
        , case unwrapTcoExpr arg of
            Local ident level -> ident == actionIdent && level == actionLevel
            _ -> false
        , not (usesLocalST actionIdent actionLevel continuation) ->
            case matchReplicate factory of
              Just (Tuple countArg valArg) ->
                emitBindSTReplicate translate context nextId resIdent resLevel (getExprType action) countArg valArg continuation
              Nothing -> do
                Tuple loArg hiArg <- matchRange factory
                emitBindSTRange translate context nextId resIdent resLevel (getExprType action) loArg hiArg continuation
      _ -> Nothing
  _ -> Nothing
  where
  usesLocalST ident level (TcoExpr _ syntax) = case syntax of
    Local otherIdent otherLevel -> ident == otherIdent && level == otherLevel
    _ -> any (usesLocalST ident level) syntax
  matchReplicate expr = case unwrapTcoExpr expr of
    UncurriedApp rFn [ countArg, valArg ] | named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
    _ ->
      let Tuple rFn rSpine = collectGoSpine expr
      in case getGoSpineArgs rSpine of
        [ countArg, valArg ] | named "Data.Array" "replicate" rFn || named "Data.Array" "replicateImpl" rFn -> Just (Tuple countArg valArg)
        _ -> Nothing
  matchRange expr = case unwrapTcoExpr expr of
    UncurriedApp rFn [ loArg, hiArg ] | named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
    _ ->
      let Tuple rFn rSpine = collectGoSpine expr
      in case getGoSpineArgs rSpine of
        [ loArg, hiArg ] | named "Data.Array" "range" rFn || named "Data.Array" "rangeImpl" rFn -> Just (Tuple loArg hiArg)
        _ -> Nothing

emitBindSTRange :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> CoreFn.ExprType -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindSTRange translate context@{ codegenStateRef, depth, modNameStr, bound, options: { isTail } } nextId mbIdent lvl actionExprTy loArg hiArg continuation =
  let
    rt fnName = GoSelector (GoVar "gopurs_runtime") fnName
    rl = translate (childContext context (Just Int)) (nextId + 1) loArg
    rh = translate (childContext context (Just Int)) rl.nextId hiArg
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    callExpr = GoCall (rt "STArrayRangeInt") [ asInt rl, asInt rh ]
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    newBound = Map.insert originalName { name, goType: TypeValue } bound
    newLocalExprTypes = case DirectEffects.effectInnerType actionExprTy of
      Just innerTy -> Map.insert originalName innerTy context.localExprTypes
      Nothing -> context.localExprTypes
    bodyContext = context { depth = depth + 1, bound = newBound, localExprTypes = newLocalExprTypes, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
    executedBody = ImmediateEffectBranches.emit translate bodyContext rh.nextId continuation
    opaqueCont = case executedBody of
      Just _ -> false
      Nothing -> not (isEffectNode continuation)
    resBody = case executedBody of
      Just r -> r
      Nothing ->
        let effBodyCtx = if opaqueCont then bodyContext { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyContext
        in translate effBodyCtx rh.nextId continuation
    bodyExpr = case executedBody of
      Just _ -> resBody.expr
      Nothing ->
        if opaqueCont then executeIfOpaque continuation (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType)
        else resBody.expr
    bodyType = if opaqueCont then TypeValue else resBody.exprType
  in
    Just
      { stmts: rl.stmts <> rh.stmts <> StmtLeaf (GoAssign name callExpr) <> resBody.stmts
      , expr: bodyExpr
      , exprType: bodyType
      , nextId: resBody.nextId
      }

emitBindSTReplicate :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> CoreFn.ExprType -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindSTReplicate translate context@{ codegenStateRef, depth, modNameStr, bound, options: { isTail } } nextId mbIdent lvl actionExprTy countArg valArg continuation =
  let
    rt fnName = GoSelector (GoVar "gopurs_runtime") fnName
    rc = translate (childContext context (Just Int)) (nextId + 1) countArg
    rv = translate (childContext context Nothing) rc.nextId valArg
    asInt r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
    box r = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
    isTypedRecordGo = case _ of
      TypeRecord fields -> Array.all (DirectEffects.isNoFuncDirectType <<< snd) fields
      _ -> false
    boxElemFn elemGo =
      GoFuncLit [ Tuple "_stElem" elemGo ] [] (boxGoExpr codegenStateRef modNameStr (GoVar "_stElem") elemGo) TypeValue
    callExpr = case rv.exprType of
      TypeInt64 -> GoCall (rt "STArrayReplicateInt") [ asInt rc, rv.expr ]
      TypeFloat64 -> GoCall (rt "STArrayReplicateFloat") [ asInt rc, rv.expr ]
      TypeBool -> GoCall (rt "STArrayReplicateBool") [ asInt rc, rv.expr ]
      elemGo | isTypedRecordGo elemGo ->
        GoCall (GoTypeApply (rt "STArrayReplicateTyped") [ elemGo ]) [ asInt rc, rv.expr, boxElemFn elemGo ]
      _ -> GoCall (rt "STArrayReplicate") [ asInt rc, box rv ]
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    newBound = Map.insert originalName { name, goType: TypeValue } bound
    newLocalExprTypes = case DirectEffects.effectInnerType actionExprTy of
      Just innerTy -> Map.insert originalName innerTy context.localExprTypes
      Nothing -> context.localExprTypes
    bodyContext = context { depth = depth + 1, bound = newBound, localExprTypes = newLocalExprTypes, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
    executedBody = ImmediateEffectBranches.emit translate bodyContext rv.nextId continuation
    opaqueCont = case executedBody of
      Just _ -> false
      Nothing -> not (isEffectNode continuation)
    resBody = case executedBody of
      Just r -> r
      Nothing ->
        let effBodyCtx = if opaqueCont then bodyContext { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyContext
        in translate effBodyCtx rv.nextId continuation
    bodyExpr = case executedBody of
      Just _ -> resBody.expr
      Nothing ->
        if opaqueCont then executeIfOpaque continuation (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType)
        else resBody.expr
    bodyType = if opaqueCont then TypeValue else resBody.exprType
  in
    Just
      { stmts: rc.stmts <> rv.stmts <> StmtLeaf (GoAssign name callExpr) <> resBody.stmts
      , expr: bodyExpr
      , exprType: bodyType
      , nextId: resBody.nextId
      }

emitBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindST translate context nextId mbIdent lvl binding continuation = do
  guard context.options.inEffectBlock
  case emitBindPeekFromMaybe translate context nextId mbIdent lvl binding continuation of
    Just r -> Just r
    Nothing -> emitBindSTGeneral translate context nextId mbIdent lvl binding continuation

-- Fuse `mb <- STArray.peek idx arr; pure (fromMaybe def mb)` (and
-- `mb <- STArray.peek idx arr; let x = fromMaybe def mb in rest`) directly into
-- a single bounds-checked load without constructing `struct{V0 T; V1 bool}` or
-- executing a second `if !mb.V1` branch on the hot path.
emitBindPeekFromMaybe :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindPeekFromMaybe translate context@{ codegenStateRef, depth, modNameStr, bound, options: { isTail } } nextId mbIdent lvl binding continuation = do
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
    toGoTy = exprTypeToGoType context.metadata.sharedRecords context.metadata.pointerAdtPaths context.metadata.enumAdts context.metadata.elidedCtors modNameStr
    isTypedRecordGo = case _ of
      TypeRecord fields -> Array.all (DirectEffects.isNoFuncDirectType <<< snd) fields
      _ -> false
    fromArrType = case _ of
      ADT "Data.Array.ST.STArray" _ [ _, elem ] -> Just elem
      CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ [ _ ]) [ elem ] -> Just elem
      CoreFn.TypeApp (ADT "Data.Array.ST.STArray" _ []) [ _, elem ] -> Just elem
      _ -> Nothing
    fromArr = case fromArrType (getExprType arr) of
      Just e -> Just e
      Nothing -> case unwrapTcoExpr arr of
        Local ident l -> Map.lookup (localId ident l) context.localExprTypes >>= fromArrType
        _ -> Nothing
    fromJust = case extractExprFuncType (getExprType justFn) of
      Just { fArgs: [ elem ] } -> Just elem
      _ -> Nothing
    classifyExprTy ty = case ty of
      Int -> Just TypeInt64
      Number -> Just TypeFloat64
      Boolean -> Just TypeBool
      _ -> case toGoTy ty of
        gt | isTypedRecordGo gt -> Just gt
        _ -> Nothing
  let
    elemGo = case fromArr >>= classifyExprTy of
      Just gt -> gt
      Nothing -> case fromJust >>= classifyExprTy of
        Just gt -> gt
        Nothing -> TypeValue
    rt fnName = GoSelector (GoVar "gopurs_runtime") fnName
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
    unboxElemFn gt =
      GoFuncLit [ Tuple "_stVal" TypeValue ] [] (coerceGoExpr codegenStateRef modNameStr (GoVar "_stVal") TypeValue gt) gt
    Tuple sliceFn slowCall = case elemGo of
      TypeInt64 -> Tuple "gopurs_runtime.STArrayInt32s" (GoCall (rt "STArrayPeekIntMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeFloat64 -> Tuple "gopurs_runtime.STArrayFloats" (GoCall (rt "STArrayPeekFloatMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeBool -> Tuple "gopurs_runtime.STArrayBools" (GoCall (rt "STArrayPeekBoolMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      TypeValue -> Tuple "gopurs_runtime.STArrayVals" (GoCall (rt "STArrayPeekValueMaybeSlow") [ GoVar arrVar, GoVar idxVar ])
      _ -> Tuple ("gopurs_runtime.STArrayTyped[" <> tyStr <> "]")
        (GoCall (GoTypeApply (rt "STArrayPeekTypedMaybeSlow") [ elemGo ]) [ GoVar arrVar, GoVar idxVar, unboxElemFn elemGo ])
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
        let sl64Var = "__stPkSl64_" <> suffix
        in [ GoIfElse
              (rawGo (sl64Var <> " := gopurs_runtime.STArrayInts(" <> arrVar <> "); uint64(" <> idxVar <> ") < uint64(len(" <> sl64Var <> "))"))
              [ GoMutate valVar (rawGo (sl64Var <> "[" <> idxVar <> "]")) ]
              slowFallback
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
        bodyCtx = context { depth = depth + 1, bound = newBound, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
        executedBody = ImmediateEffectBranches.emit translate bodyCtx (rdef.nextId + 1) restExpr
        opaqueCont = case executedBody of
          Just _ -> false
          Nothing -> not (isEffectNode restExpr)
        resBody = case executedBody of
          Just r -> r
          Nothing ->
            let effBodyCtx = if opaqueCont then bodyCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyCtx
            in translate effBodyCtx (rdef.nextId + 1) restExpr
        bodyExpr = case executedBody of
          Just _ -> resBody.expr
          Nothing ->
            if opaqueCont then executeIfOpaque restExpr (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType)
            else resBody.expr
        bodyType = if opaqueCont then TypeValue else resBody.exprType
      in
        pure { stmts: prefixStmts <> resBody.stmts, expr: bodyExpr, exprType: bodyType, nextId: resBody.nextId }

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
emitBindSTGeneral translate context@{ codegenStateRef, depth, modNameStr, bound, options: { isTail } } nextId mbIdent lvl binding continuation = do
  let Tuple fn spine = collectGoSpine binding
      args = getGoSpineArgs spine
      rt fnName = GoSelector (GoVar "gopurs_runtime") fnName
      finishWith prefixStmts resultExpr resultGoTy contNextId =
        let
          originalName = localId mbIdent lvl
          name = originalName <> "_" <> show nextId
          newBound = Map.insert originalName { name, goType: resultGoTy } bound
          bodyContext = context { depth = depth + 1, bound = newBound, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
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
          { stmts: prefixStmts <> StmtLeaf (GoAssign name resultExpr) <> resBody.stmts
          , expr: bodyExpr
          , exprType: bodyType
          , nextId: resBody.nextId
          }
      stripDefer (TcoExpr a syn) = case unwrapTcoExpr (TcoExpr a syn) of
        EffectDefer inner -> let Tuple _ i = stripDefer inner in Tuple true i
        Abs _ inner -> let Tuple _ i = stripDefer inner in Tuple true i
        Let ident l val b -> let Tuple stripped i = stripDefer b in Tuple stripped (TcoExpr a (Let ident l val i))
        LetRec l bs b -> let Tuple stripped i = stripDefer b in Tuple stripped (TcoExpr a (LetRec l bs i))
        _ -> Tuple false (TcoExpr a syn)
  case args of
    [] | named "Data.Array.ST" "newImpl" fn || named "Data.Array.ST" "new" fn ->
      pure (finishWith StmtEmpty (GoCall (rt "STArrayNew") []) TypeValue (nextId + 1))
    [ loArg, hiArg, cbArg ]
      | named "Control.Monad.ST.Internal" "forImpl" fn || namedPrefix "Control.Monad.ST.Internal" "for" fn -> do
          Tuple (Tuple mbI iLvl) stepExpr <- case unwrapTcoExpr cbArg of
            Abs params b | NEA.length params == 1 -> Just (Tuple (NEA.head params) b)
            _ -> Nothing
          let
            rLo = translate (childContext context (Just Int)) (nextId + 1) loArg
            rHi = translate (childContext context (Just Int)) rLo.nextId hiArg
            loInt = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
            hiInt = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
            suffix = show rHi.nextId
            loVar = "stFor_lo_" <> suffix
            hiVar = "stFor_hi_" <> suffix
            idxVar = "stFor_i_" <> suffix
            Tuple wasStripped realStep = stripDefer stepExpr
            stepCtx = context
              { depth = depth + 1
              , bound = Map.insert (localId mbI iLvl) { name: idxVar, goType: TypeInt64 } bound
              , tcoIdent = Nothing
              , loopCtx = []
              , options = { isTail: false, inEffectBlock: true }
              , mbExpectedExprType = Nothing
              , mbExpectedGoType = Nothing
              }
            executedStep = if wasStripped then Nothing else ImmediateEffectBranches.emit translate stepCtx (rHi.nextId + 1) realStep
            stepDirect = case executedStep of
              Just _ -> true
              Nothing -> wasStripped || isEffectNode realStep
            rStep = case executedStep of
              Just r -> r
              Nothing ->
                let effStepCtx = if stepDirect then stepCtx else stepCtx { options = { isTail: false, inEffectBlock: false } }
                in translate effStepCtx (rHi.nextId + 1) realStep
            stepExec =
              if stepDirect then rStep.expr
              else executeIfOpaque realStep (boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType)
            loopStmt = GoForRange (idxVar <> " := " <> loVar <> "; " <> idxVar <> " < " <> hiVar <> "; " <> idxVar <> "++")
              (flattenStmts rStep.stmts <> [ GoMutate "_" stepExec ])
            prefixStmts = rLo.stmts <> rHi.stmts
              <> StmtLeaf (GoAssign loVar loInt)
              <> StmtLeaf (GoAssign hiVar hiInt)
              <> StmtLeaf loopStmt
          pure (finishWith prefixStmts (rawGo "gopurs_runtime.Value{}") TypeValue rStep.nextId)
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
            callExpr = GoCall (rt "STArraySplice") [ sInt, cInt, xBox, aBox ]
          in Just (finishWith (rs.stmts <> rc.stmts <> rx.stmts <> ra.stmts) callExpr TypeValue ra.nextId)
    [ ordArg, arr ]
      | namedPrefix "Data.Array.ST" "sort" fn -> do
          kind <- primFromOrd ordArg
          let
            ra = translate (childContext context Nothing) (nextId + 1) arr
            aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
            sortFn = case kind of
              PrimInt -> "STArraySortInt"
              PrimString -> "STArraySortString"
              PrimNumber -> "STArraySortFloat"
          pure (finishWith ra.stmts (GoCall (rt sortFn) [ aBox ]) TypeValue ra.nextId)
    [ compArg, arr ]
      | namedPrefix "Data.Array.ST" "sortBy" fn -> do
          kind <- primFromComp compArg
          let
            ra = translate (childContext context Nothing) (nextId + 1) arr
            aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
            sortFn = case kind of
              PrimInt -> "STArraySortInt"
              PrimString -> "STArraySortString"
              PrimNumber -> "STArraySortFloat"
          pure (finishWith ra.stmts (GoCall (rt sortFn) [ aBox ]) TypeValue ra.nextId)
    _ -> Nothing

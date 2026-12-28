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
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Intrinsics.ArrayOps.STArray as STArray
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoConversions.NativeAdts (zeroGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(ADT, Any, Array, Boolean, Int), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level, Pair(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args =
  case emitSlice translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitUpdateAt translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitReplicate translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitNub translate context nextId fn args of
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

-- Native typed Data.Array.slice / sliceImpl for native Go slices ([]int64,
-- []float64, []string, []bool, []Record, etc.), avoiding O(N) boxing/compaction
-- on every slice call while preserving exact JS Array.prototype.slice semantics.
emitSlice :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSlice translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Array" "sliceImpl" fn || named "Data.Array" "slice" fn)
  { sArg, eArg, xsArg } <- case args of
    [ s, e, xs ] -> Just { sArg: s, eArg: e, xsArg: xs }
    _ -> Nothing
  let
    rS = translate (childContext context (Just Int)) nextId sArg
    rE = translate (childContext context (Just Int)) rS.nextId eArg
    rXs = translate (childContext context Nothing) rE.nextId xsArg
    sExpr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeInt64
    eExpr = coerceGoExpr codegenStateRef modNameStr rE.expr rE.exprType TypeInt64
  case rXs.exprType of
    TypeNativeArray elemGoTy ->
      let
        sfx = show rXs.nextId
        srcVar = "sliceNat_src_" <> sfx
        nVar = "sliceNat_n_" <> sfx
        sVar = "sliceNat_s_" <> sfx
        eVar = "sliceNat_e_" <> sfx
        outVar = "sliceNat_out_" <> sfx
        sliceTy = TypeNativeArray elemGoTy
        sliceTyStr = goTypeToStr sliceTy
        bodyStmts =
          [ GoAssign srcVar rXs.expr
          , GoAssign nVar (GoCall (GoVar "len") [ GoVar srcVar ])
          , GoAssign sVar (GoCall (GoVar "int") [ sExpr ])
          , GoAssign eVar (GoCall (GoVar "int") [ eExpr ])
          , GoIfElse (rawGo (sVar <> " < 0")) [ GoMutate sVar (rawGo (nVar <> " + " <> sVar)) ] []
          , GoIfElse (rawGo (eVar <> " < 0")) [ GoMutate eVar (rawGo (nVar <> " + " <> eVar)) ] []
          , GoIfElse (rawGo (sVar <> " < 0")) [ GoMutate sVar (GoInt 0) ] []
          , GoIfElse (rawGo (eVar <> " < 0")) [ GoMutate eVar (GoInt 0) ] []
          , GoIfElse (rawGo (sVar <> " > " <> nVar)) [ GoMutate sVar (GoVar nVar) ] []
          , GoIfElse (rawGo (eVar <> " > " <> nVar)) [ GoMutate eVar (GoVar nVar) ] []
          , GoIfElse (rawGo (sVar <> " >= " <> eVar)) [ GoReturn (rawGo (sliceTyStr <> "{}")) ] []
          , GoAssign outVar (rawGo ("make(" <> sliceTyStr <> ", " <> eVar <> " - " <> sVar <> ")"))
          , rawGo ("copy(" <> outVar <> ", " <> srcVar <> "[" <> sVar <> ":" <> eVar <> "])")
          ]
      in
        pure
          { stmts: rS.stmts <> rE.stmts <> rXs.stmts
          , expr: GoCall (GoFuncLit [] bodyStmts (GoVar outVar) sliceTy) []
          , exprType: sliceTy
          , nextId: rXs.nextId + 1
          }
    _ ->
      pure
        { stmts: rS.stmts <> rE.stmts <> rXs.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySliceValue")
            [ sExpr, eExpr, boxGoExpr codegenStateRef modNameStr rXs.expr rXs.exprType ]
        , exprType: TypeValue
        , nextId: rXs.nextId
        }

isCanonicalMaybeJust :: TcoExpr -> Boolean
isCanonicalMaybeJust expr = case unwrapTcoExpr expr of
  Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just")) -> true
  _ -> false

isCanonicalMaybeNothing :: TcoExpr -> Boolean
isCanonicalMaybeNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")) -> true
  _ -> false

-- Native typed Data.Array._updateAt / updateAt for native Go slices ([]int64,
-- []float64, []string, []Record, etc.), avoiding boxing/unboxing the entire
-- slice into []Value on every functional single-element update.
emitUpdateAt :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUpdateAt translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { iArg, valArg, xsArg } <-
    if named "Data.Array" "_updateAt" fn then case args of
      [ justArg, nothingArg, i, v, xs ]
        | isCanonicalMaybeJust justArg && isCanonicalMaybeNothing nothingArg ->
            Just { iArg: i, valArg: v, xsArg: xs }
      _ -> Nothing
    else if named "Data.Array" "updateAt" fn then case args of
      [ i, v, xs ] -> Just { iArg: i, valArg: v, xsArg: xs }
      _ -> Nothing
    else Nothing
  let
    rI = translate (childContext context (Just Int)) nextId iArg
    rVal = translate (childContext context Nothing) rI.nextId valArg
    rXs = translate (childContext context Nothing) rVal.nextId xsArg
  elemGoTy <- case rXs.exprType of
    TypeNativeArray inner -> Just inner
    _ -> Nothing
  let
    sfx = show rXs.nextId
    srcVar = "updNat_src_" <> sfx
    idxVar = "updNat_i_" <> sfx
    valVar = "updNat_v_" <> sfx
    outVar = "updNat_out_" <> sfx
    iExpr = coerceGoExpr codegenStateRef modNameStr rI.expr rI.exprType TypeInt64
    vExpr = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType elemGoTy
    sliceTy = TypeNativeArray elemGoTy
    sliceTyStr = goTypeToStr sliceTy
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ sliceTy, TypeBool ]
    nothingVal = GoStructValue "Data.Maybe.Maybe" [ sliceTy, TypeBool ] [ zeroGoExpr sliceTy, rawGo "false" ]
    justVal = GoStructValue "Data.Maybe.Maybe" [ sliceTy, TypeBool ] [ GoVar outVar, rawGo "true" ]
    bodyStmts =
      [ GoAssign idxVar iExpr
      , GoAssign valVar vExpr
      , GoAssign srcVar rXs.expr
      , GoIfElse (rawGo ("uint64(" <> idxVar <> ") >= uint64(len(" <> srcVar <> "))"))
          [ GoReturn nothingVal ]
          []
      , GoAssign outVar (rawGo ("make(" <> sliceTyStr <> ", len(" <> srcVar <> "))"))
      , rawGo ("copy(" <> outVar <> ", " <> srcVar <> ")")
      , GoMutate (outVar <> "[" <> idxVar <> "]") (GoVar valVar)
      ]
  pure
    { stmts: rI.stmts <> rVal.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] bodyStmts justVal maybeStructTy) []
    , exprType: maybeStructTy
    , nextId: rXs.nextId + 1
    }

-- Native typed Data.Array.replicate / replicateImpl for concrete native element
-- types (`[]int64`, `[]float64`, `[]string`, `[]bool`, `[]RecordStruct`, etc.),
-- avoiding boxing into `Value` / `TypeInt32Array` followed by unboxing copies.
emitReplicate :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitReplicate translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Array" "replicate" fn || named "Data.Array" "replicateImpl" fn)
  { nArg, valArg } <- case args of
    [ n, v ] -> Just { nArg: n, valArg: v }
    _ -> Nothing
  let
    rN = translate (childContext context (Just Int)) nextId nArg
    rVal = translate (childContext context Nothing) rN.nextId valArg
  guard (isConcreteReplicateElem rVal.exprType)
  let
    sfx = show rVal.nextId
    nVar = "repNat_n_" <> sfx
    vVar = "repNat_v_" <> sfx
    outVar = "repNat_out_" <> sfx
    iVar = "repNat_i_" <> sfx
    nExpr = coerceGoExpr codegenStateRef modNameStr rN.expr rN.exprType TypeInt64
    sliceTy = TypeNativeArray rVal.exprType
    sliceTyStr = goTypeToStr sliceTy
    skipFill = case rVal.expr of
      GoInt 0 -> true
      GoCall (GoVar "int64") [ GoInt 0 ] -> true
      GoString "" -> true
      GoRaw { text: "false" } -> true
      _ -> false
    fillStmts =
      if skipFill then
        [ GoMutate "_" (GoVar vVar) ]
      else
        [ GoForRange (iVar <> " := range " <> outVar)
            [ GoMutate (outVar <> "[" <> iVar <> "]") (GoVar vVar) ]
        ]
    bodyStmts =
      [ GoAssign nVar nExpr
      , GoAssign vVar rVal.expr
      , GoIfElse (rawGo (nVar <> " < 1"))
          [ GoMutate "_" (GoVar vVar)
          , GoReturn (rawGo (sliceTyStr <> "{}"))
          ]
          []
      , GoAssign outVar (rawGo ("make(" <> sliceTyStr <> ", int(" <> nVar <> "))"))
      ] <> fillStmts
  pure
    { stmts: rN.stmts <> rVal.stmts
    , expr: GoCall (GoFuncLit [] bodyStmts (GoVar outVar) sliceTy) []
    , exprType: sliceTy
    , nextId: rVal.nextId + 1
    }
  where
  isConcreteReplicateElem = case _ of
    TypeInt64 -> true
    TypeFloat64 -> true
    TypeFloat32 -> true
    TypeString -> true
    TypeBool -> true
    TypeUint32 -> true
    TypeRecord fs -> not (Array.null fs) && Array.all (\(Tuple _ ft) -> isConcreteReplicateElem ft || ft == TypeValue) fs
    TypeNativeArray inner -> isConcreteReplicateElem inner
    _ -> false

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
        let gt = goTypeOf metadata modNameStr inner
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

firstJustType :: Map.Map String ExprType -> MapMaybePlan -> Maybe ExprType
firstJustType env = case _ of
  MMJust val -> case getExprType val of
    Any -> case unwrapTcoExpr val of
      Local ident lvl -> Map.lookup (localId ident lvl) env
      _ -> Nothing
    t -> Just t
  MMLet ident lvl val body ->
    let
      env' = case getExprType val of
        Any -> env
        t -> Map.insert (localId ident lvl) t env
    in
      firstJustType env' body
  MMBranch branches def ->
    case Array.findMap (\(Tuple _ b) -> firstJustType env b) branches of
      Just t -> Just t
      Nothing -> firstJustType env def
  _ -> Nothing

emitMapMaybePlan :: TranslateExpr -> ExprContext -> Int -> String -> String -> String -> GoType -> MapMaybePlan -> { stmts :: Array GoExpr, nextId :: Int }
emitMapMaybePlan translate context@{ codegenStateRef, modNameStr } nextId srcName outName outSliceStr outElemTy = case _ of
  MMNothing -> { stmts: [], nextId }
  MMJust val ->
    let r = translate (childContext context Nothing) nextId val
        coerced = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType outElemTy
        lazyReserve = GoIfElse (GoBinOp "==" (GoCall (GoVar "len") [ GoVar outName ]) (GoInt 0))
          [ GoMutate outName (GoCall (GoVar "make") [ rawGo outSliceStr, GoInt 0, GoCall (GoVar "min") [ GoInt 256, GoCall (GoVar "len") [ GoVar srcName ] ] ]) ]
          []
    in { stmts: flattenStmts r.stmts <> [ lazyReserve, GoMutate outName (GoCall (GoVar "append") [ GoVar outName, coerced ]) ], nextId: r.nextId }
  MMFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId }
  MMLet ident lvl val body ->
    let r = translate (childContext context Nothing) nextId val
        origKey = localId ident lvl
        varName = origKey <> "_mm_" <> show r.nextId
        bound' = Map.insert origKey { name: varName, goType: r.exprType } context.bound
        rest = emitMapMaybePlan translate (context { bound = bound' }) (r.nextId + 1) srcName outName outSliceStr outElemTy body
    in { stmts: flattenStmts r.stmts <> [ GoAssign varName r.expr ] <> rest.stmts, nextId: rest.nextId }
  MMBranch branches def ->
    let
      step acc (Tuple cond body) =
        let tc = translate (childContext context Nothing) acc.nextId cond
            tb = emitMapMaybePlan translate context tc.nextId srcName outName outSliceStr outElemTy body
        in { stmts: tc.stmts, cond: coerceGoExpr codegenStateRef modNameStr tc.expr tc.exprType TypeBool, body: tb.stmts, nextId: tb.nextId }
      buildChain idx nid = case Array.index branches idx of
        Nothing -> emitMapMaybePlan translate context nid srcName outName outSliceStr outElemTy def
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
    outElemGoTy = case goTypeOf metadata modNameStr outElemExprTy of
      TypeValue -> case context.mbExpectedGoType of
        Just (TypeNativeArray t) -> t
        _ -> case firstJustType context.localExprTypes bodyPlan of
          Just t -> goTypeOf metadata modNameStr t
          Nothing -> TypeValue
      t -> t
    inElemExprTy = case getExprType arrArg of
      Array t -> t
      _ -> Any
    inElemGoTy = goTypeOf metadata modNameStr inElemExprTy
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
    outSliceStr = goTypeToStr (TypeNativeArray outElemGoTy)
    emitted = emitMapMaybePlan translate (context { bound = bodyBound }) (resArr.nextId + 1) srcName outName outSliceStr outElemGoTy bodyPlan
    loopBody =
      [ GoAssign inName resArr.expr
      , src.assign
      , GoAssign outName (rawGo (outSliceStr <> "{}"))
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
    leftElemGoTy = goTypeOf metadata modNameStr leftElemExprTy
    rightElemGoTy = goTypeOf metadata modNameStr rightElemExprTy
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
    elemGoTy = case goTypeOf metadata modNameStr elemExprTy of
      TypeValue -> case context.mbExpectedGoType of
        Just (TypeNativeArray t) -> t
        _ -> case firstYieldType plan of
          Just t -> goTypeOf metadata modNameStr t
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

-- ---- 7. Direct Data.Array.ST intrinsics ----

emitEffectST :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEffectST = STArray.emitEffectST

emitBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitBindST = STArray.emitBindST

emitLetBindST :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetBindST = STArray.emitLetBindST

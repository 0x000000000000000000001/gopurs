module Gopurs.Opt.Fusion.ArrayProducerFold (emit, emitValueFold, emitIndexedFoldLanes, compatibleIntArray, onlyCurried) where

import Prelude

import Control.Alternative (guard)
import Control.Monad.State (evalState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Opt.Fusion.ArrayIndexedFold (integerCallback, readOnlyScalar, scalarType)
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Opt.Fusion.ClosedIndexedFolds (closedPrimitiveCallback, validDescriptor)
import Gopurs.Codegen.CodegenState (ArrayFoldDescriptor)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, maximumLevel)
import Gopurs.Opt.Fusion.ArrayProducerFold.Emit (ProducerPlan(..))
import Gopurs.Opt.Fusion.ArrayProducerFold.Emit as Emit
import Gopurs.Opt.Fusion.ArrayProducerFold.EmitGenerators (LinearUnfold)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.Codegen.Tco as Tco
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any, Array, Boolean, Int, TypeVar), Literal(LitInt), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

compatibleIntArray :: TcoExpr -> Boolean
compatibleIntArray expr = case getExprType expr of
  Array Int -> true
  Array Any -> true
  Array (TypeVar _) -> true
  Any -> true
  TypeVar _ -> true
  _ -> false

-- Only an immediate producer is removed. Callbacks are primitive scalar
-- lambdas; unknown calls and shared produced arrays keep their original path.
-- Input buffers are read without mutation or ownership claims.
emit :: TranslateExpr -> ExprContext -> Int -> ArrayFoldDescriptor -> TcoExpr -> Maybe ExprResult
emit translate context nextId descriptor producer = do
  guard (Array.null context.recVars && validDescriptor descriptor)
  guard (compatibleIntArray producer)
  plan <- recognizeProducer producer
  let
    planArgs = case plan of
      ConcatPlan args -> args
      MapPlan args -> args
      FilterPlan args -> args
      SortPlan args -> args
      NubPlan inputArg -> [ inputArg ]
      EnumFromToPlan fromArg toArg -> [ fromArg, toArg ]
      UnfoldrPlan _ _ _ initArg -> [ initArg ]
      MapMaybePlan _ _ arrArg -> [ arrArg ]
      ConcatManyPlan xssArg -> [ xssArg ]
    -- Imported levels are alpha-renamed independently for every insertion.
    -- The closed callback has no free references to reinterpret in this module.
    start = max (maximumLevel (neutral producer)) (maximumLevel descriptor.callback) + nextId + 1
    foldedCallback = Tco.analyze [] (evalState (freshen descriptor.callback) start)
    nativeLambda expectedExpr expectedGo currentId callback = case unwrapTcoExpr callback of
      Abs parameters callbackBody ->
        let
          grouped = collectCurriedAbs parameters callbackBody
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) (NEA.toArray grouped.args)
          callbackContext = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just expectedExpr, mbExpectedGoType = Just expectedGo }
          result = translate callbackContext currentId grouped.body
        in { stmts: StmtEmpty, expr: GoFuncLit params (flattenStmts result.stmts) (coerceGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType expectedGo) expectedGo
           , exprType: TypeFunc (map (const TypeInt64) params) expectedGo, nextId: result.nextId }
      _ -> { stmts: StmtEmpty, expr: rawGo "nil", exprType: TypeValue, nextId: currentId }
    -- An adjacent callback is captured before its input. Concat captures
    -- both input expressions before either source buffer is inspected.
    captured = CallArguments.capture { prefix: "arrayProducer_arg_", markUsed: false }
      (\index currentId argument -> case plan, index of
        MapPlan _, 0 -> nativeLambda Int TypeInt64 currentId argument
        FilterPlan _, 0 -> nativeLambda Boolean TypeBool currentId argument
        _, _ -> translate (childContext context Nothing) currentId argument) nextId planArgs
    folding = nativeLambda Int TypeInt64 captured.nextId foldedCallback
    contributionInfo = IndexedAddLanes.extractContribution foldedCallback
    contribLambda = case contributionInfo of
      Just info ->
        let
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) [ info.index, info.value ]
          cbCtx = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just Int, mbExpectedGoType = Just TypeInt64 }
          res = translate cbCtx folding.nextId info.body
        in Just { expr: GoFuncLit params (flattenStmts res.stmts) (integer res.expr res.exprType) TypeInt64, nextId: res.nextId }
      Nothing -> Nothing
    nextAfterContrib = case contribLambda of
      Just c -> c.nextId
      Nothing -> folding.nextId
    emitEnv =
      { core:
          { translate
          , context
          , captured
          , contributionInfo
          , contribExpr: map _.expr contribLambda
          , nextAfterContrib
          , suffix: show nextAfterContrib
          }
      , plan
      , planArgs
      , foldedCallback
      , foldingExpr: folding.expr
      }
  pure (Emit.emitPlan emitEnv descriptor.seed)
  where
  integer expression from = coerceGoExpr context.codegenStateRef context.modNameStr expression from TypeInt64

recognizeProducer :: TcoExpr -> Maybe ProducerPlan
recognizeProducer producer = case unwrapTcoExpr producer of
  UncurriedApp fn args@[ predicate, _ ] -> do
    target <- qualifiedTarget fn
    guard (target.mbMod == Just (ModuleName "Data.Array") && target.name == "filterImpl")
    guard (scalarPredicate predicate)
    pure (FilterPlan args)
  UncurriedApp fn [ comparator, conversion, input ] -> do
    target <- qualifiedTarget fn
    guard (target.mbMod == Just (ModuleName "Data.Array") && target.name == "sortByImpl")
    guard (ArraySort.intComparator comparator)
    { lt, eq, gt } <- ArraySort.staticOrderingConversion conversion
    guard (lt < 0 && eq == 0 && gt > 0)
    pure (SortPlan [ input ])
  UncurriedApp fn [ _, _, _, _, stepArg, initArg ] -> do
    target <- qualifiedTarget fn
    isUnfold1 <-
      if target.mbMod == Just (ModuleName "Data.Unfoldable") && target.name == "unfoldrArrayImpl" then Just false
      else if target.mbMod == Just (ModuleName "Data.Unfoldable1") && target.name == "unfoldr1ArrayImpl" then Just true
      else Nothing
    recognizeUnfoldStep isUnfold1 stepArg initArg
  _ -> do
    guard (onlyCurried producer)
    let Tuple function spine = collectGoSpine producer
    let arguments = getGoSpineArgs spine
    case unwrapTcoExpr function, arguments of
      Accessor dict (GetProp "unfoldr"), [ stepArg, initArg ] | isNamed "Data.Unfoldable" "unfoldableArray" dict ->
        recognizeUnfoldStep false stepArg initArg
      Accessor dict (GetProp "unfoldr1"), [ stepArg, initArg ] | isNamed "Data.Unfoldable1" "unfoldable1Array" dict ->
        recognizeUnfoldStep true stepArg initArg
      _, _ -> do
        target <- qualifiedTarget function
        if target.mbMod == Just (ModuleName "Data.Semigroup") && target.name == "concatArray" then do
          guard (Array.length arguments == 2)
          pure (ConcatPlan arguments)
        else if target.mbMod == Just (ModuleName "Data.Array") && hasPrefix "concat" target.name then do
          guard (Array.length arguments == 1)
          xssArg <- Array.head arguments
          pure (ConcatManyPlan xssArg)
        else if target.mbMod == Just (ModuleName "Data.Enum") && hasPrefix "enumFromTo" target.name then
          case arguments of
            [ a, b ] -> pure (EnumFromToPlan a b)
            [ enumDict, unfoldDict, a, b ]
              | isNamed "Data.Enum" "enumInt" enumDict
              && (isNamed "Data.Unfoldable1" "unfoldable1Array" unfoldDict || isNamed "Data.Unfoldable" "unfoldableArray" unfoldDict) ->
                pure (EnumFromToPlan a b)
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Unfoldable") && (hasPrefix "unfoldr" target.name || target.name == "unfoldrArrayImpl") then
          case arguments of
            [ dict, stepArg, initArg ] | isNamed "Data.Unfoldable" "unfoldableArray" dict ->
              recognizeUnfoldStep false stepArg initArg
            [ _, _, _, _, stepArg, initArg ] | target.name == "unfoldrArrayImpl" ->
              recognizeUnfoldStep false stepArg initArg
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Unfoldable1") && (hasPrefix "unfoldr1" target.name || target.name == "unfoldr1ArrayImpl") then
          case arguments of
            [ dict, stepArg, initArg ] | isNamed "Data.Unfoldable1" "unfoldable1Array" dict ->
              recognizeUnfoldStep true stepArg initArg
            [ _, _, _, _, stepArg, initArg ] | target.name == "unfoldr1ArrayImpl" ->
              recognizeUnfoldStep true stepArg initArg
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Array") && hasPrefix "mapMaybe" target.name then
          case arguments of
            [ cbArg, arrArg ] -> case unwrapTcoExpr cbArg of
              Abs params body | NEA.length params == 1 -> do
                let Tuple ident lvl = NEA.head params
                plan <- ArrayOps.analyzeMapMaybe body
                pure (MapMaybePlan (localId ident lvl) plan arrArg)
              _ -> Nothing
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Functor") && target.name == "arrayMap" then do
          guard (Array.length arguments == 2)
          callback <- Array.head arguments
          input <- Array.index arguments 1
          case unwrapTcoExpr callback of
            Abs parameters body -> do
              let grouped = collectCurriedAbs parameters body
              guard (NEA.length grouped.args == 1)
              let
                typedOk = case extractFuncType callback of
                  Just signature -> signature.fArgs == [ Int ] && signature.fRet == Int
                  Nothing -> compatibleIntArray input && getExprType grouped.body == Int
              guard (typedOk && closedPrimitiveCallback 1 (neutral callback) && readOnlyScalar (map (\(Tuple _ level) -> level) (NEA.toArray grouped.args)) grouped.body)
              pure (MapPlan arguments)
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Array") && target.name == "filter" then do
          guard (Array.length arguments == 2)
          predicate <- Array.head arguments
          guard (scalarPredicate predicate)
          pure (FilterPlan arguments)
        else if target.mbMod == Just (ModuleName "Data.Array") && (target.name == "sortBy" || String.indexOf (Pattern "sortBy__") target.name == Just 0) then do
          guard (Array.length arguments == 2)
          comparator <- Array.head arguments
          guard (ArraySort.intComparator comparator)
          input <- Array.index arguments 1
          pure (SortPlan [ input ])
        else if target.mbMod == Just (ModuleName "Data.Array") && target.name == "sort" then do
          guard (Array.length arguments == 2)
          dictionary <- Array.head arguments
          guard (isNamed "Data.Ord" "ordInt" dictionary)
          input <- Array.index arguments 1
          pure (SortPlan [ input ])
        else if target.mbMod == Just (ModuleName "Data.Array") && (hasPrefix "nub" target.name || hasPrefix "nubBy" target.name || hasPrefix "nubEq" target.name) then do
          guard (Array.length arguments == 2)
          dictOrComp <- Array.head arguments
          input <- Array.index arguments 1
          let ok = (hasPrefix "nub" target.name && isNamed "Data.Ord" "ordInt" dictOrComp)
                || (hasPrefix "nubEq" target.name && isNamed "Data.Eq" "eqInt" dictOrComp)
                || (hasPrefix "nubBy" target.name && ArraySort.intComparator dictOrComp)
          guard ok
          pure (NubPlan input)
        else Nothing
  where
  hasPrefix base name = name == base || String.indexOf (Pattern (base <> "__")) name == Just 0
  isNamed modName name expr = case qualifiedTarget expr of
    Just d -> d.mbMod == Just (ModuleName modName) && d.name == name
    Nothing -> false
  recognizeUnfoldStep isUnfold1 stepArg initArg = case unwrapTcoExpr stepArg of
    Abs params body | NEA.length params == 1 -> do
      let Tuple ident lvl = NEA.head params
      stepPlan <- if isUnfold1 then ArrayOps.analyzeUnfoldr1 body else ArrayOps.analyzeUnfoldr body
      pure (UnfoldrPlan (localId ident lvl) (recognizeLinearUnfold lvl stepPlan) stepPlan initArg)
    _ -> Nothing

recognizeLinearUnfold :: Level -> ArrayOps.UnfoldStepPlan -> Maybe LinearUnfold
recognizeLinearUnfold stateLvl = case _ of
  ArrayOps.USBranch [ Tuple cond ArrayOps.USStop ] (ArrayOps.USYield elemExpr nextExpr) | isState elemExpr ->
    case stepDir nextExpr of
      Just true -> stopAsc cond
      Just false -> stopDesc cond
      Nothing -> Nothing
  ArrayOps.USBranch [ Tuple cond (ArrayOps.USYield elemExpr nextExpr) ] ArrayOps.USStop | isState elemExpr ->
    case stepDir nextExpr of
      Just true -> contAsc cond
      Just false -> contDesc cond
      Nothing -> Nothing
  _ -> Nothing
  where
  isState expr = case unwrapTcoExpr expr of
    Local _ lvl -> lvl == stateLvl
    _ -> false
  absentState (TcoExpr _ syntax) = case syntax of
    Local _ lvl -> lvl /= stateLvl
    _ -> Syn.allSyntaxChild absentState syntax
  isLit n expr = case unwrapTcoExpr expr of
    Lit (LitInt v) -> v == n
    _ -> false
  stepDir expr = case unwrapTcoExpr expr of
    PrimOp (Op2 (OpIntNum OpAdd) a b)
      | (isState a && isLit 1 b) || (isLit 1 a && isState b) -> Just true
      | (isState a && isLit (-1) b) || (isLit (-1) a && isState b) -> Just false
    PrimOp (Op2 (OpIntNum OpSubtract) a b)
      | isState a && isLit 1 b -> Just false
      | isState a && isLit (-1) b -> Just true
    _ -> Nothing
  stopAsc cond = case unwrapTcoExpr cond of
    PrimOp (Op2 (OpIntOrd OpGt) a b) | isState a && absentState b -> Just { ascending: true, limitExpr: b, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpGte) a b) | isState a && absentState b -> Just { ascending: true, limitExpr: b, inclusive: false }
    PrimOp (Op2 (OpIntOrd OpLt) a b) | isState b && absentState a -> Just { ascending: true, limitExpr: a, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpLte) a b) | isState b && absentState a -> Just { ascending: true, limitExpr: a, inclusive: false }
    _ -> Nothing
  stopDesc cond = case unwrapTcoExpr cond of
    PrimOp (Op2 (OpIntOrd OpLt) a b) | isState a && absentState b -> Just { ascending: false, limitExpr: b, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpLte) a b) | isState a && absentState b -> Just { ascending: false, limitExpr: b, inclusive: false }
    PrimOp (Op2 (OpIntOrd OpGt) a b) | isState b && absentState a -> Just { ascending: false, limitExpr: a, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpGte) a b) | isState b && absentState a -> Just { ascending: false, limitExpr: a, inclusive: false }
    _ -> Nothing
  contAsc cond = case unwrapTcoExpr cond of
    PrimOp (Op2 (OpIntOrd OpLte) a b) | isState a && absentState b -> Just { ascending: true, limitExpr: b, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpLt) a b) | isState a && absentState b -> Just { ascending: true, limitExpr: b, inclusive: false }
    PrimOp (Op2 (OpIntOrd OpGte) a b) | isState b && absentState a -> Just { ascending: true, limitExpr: a, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpGt) a b) | isState b && absentState a -> Just { ascending: true, limitExpr: a, inclusive: false }
    _ -> Nothing
  contDesc cond = case unwrapTcoExpr cond of
    PrimOp (Op2 (OpIntOrd OpGte) a b) | isState a && absentState b -> Just { ascending: false, limitExpr: b, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpGt) a b) | isState a && absentState b -> Just { ascending: false, limitExpr: b, inclusive: false }
    PrimOp (Op2 (OpIntOrd OpLte) a b) | isState b && absentState a -> Just { ascending: false, limitExpr: a, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpLt) a b) | isState b && absentState a -> Just { ascending: false, limitExpr: a, inclusive: false }
    _ -> Nothing

-- Fast zero-alloc TypeInt32Array dispatch when a closed ArrayFoldDescriptor
-- function is called directly on a boxed TypeValue Array Int argument,
-- avoiding BorrowIntArray's []int32 -> []int64 heap copy.
emitValueFold :: TranslateExpr -> ExprContext -> Int -> ArrayFoldDescriptor -> GoExpr -> TcoExpr -> Maybe ExprResult
emitValueFold translate context nextId descriptor fnRef argExpr = do
  guard (Array.null context.recVars && validDescriptor descriptor)
  let
    resArg = translate (childContext context Nothing) nextId argExpr
  guard (resArg.exprType == TypeValue)
  let
    start = max (maximumLevel (neutral argExpr)) (maximumLevel descriptor.callback) + resArg.nextId + 1
    foldedCallback = Tco.analyze [] (evalState (freshen descriptor.callback) start)
  info <- IndexedAddLanes.extractContribution foldedCallback
  let
    valMags = Map.singleton (snd info.value) 31
  _ <- IndexedAddLanes.inlineInt32Expr valMags
    (Map.fromFoldable [ Tuple (snd info.index) (GoVar "__i"), Tuple (snd info.value) (GoVar "__v") ])
    info.body
  let
    step32 i val =
      fromMaybe (rawGo "int32(0)")
        (IndexedAddLanes.inlineInt32Expr valMags
          (Map.fromFoldable [ Tuple (snd info.index) (GoCall (GoVar "int32") [ i ]), Tuple (snd info.value) val ])
          info.body)
    foldLambda = case unwrapTcoExpr foldedCallback of
      Abs parameters callbackBody ->
        let
          grouped = collectCurriedAbs parameters callbackBody
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) (NEA.toArray grouped.args)
          cbCtx = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just Int, mbExpectedGoType = Just TypeInt64 }
          r = translate cbCtx (resArg.nextId + 1) grouped.body
        in { expr: GoFuncLit params (flattenStmts r.stmts) (integer r.expr r.exprType) TypeInt64, nextId: r.nextId }
      _ -> { expr: rawGo "nil", nextId: resArg.nextId + 1 }
    suffix = show foldLambda.nextId
    valName = "valFold_in_" <> suffix
    src32Name = "valFold_i32_" <> suffix
    src64Name = "valFold_i64_" <> suffix
    resName = "valFold_res_" <> suffix
    foldName = "valFold_cb_" <> suffix
    idxName = "valFold_i_" <> suffix
    vName = "valFold_v_" <> suffix
    fallbackLoop32 = GoForRange (idxName <> ", " <> vName <> " := range " <> src32Name)
      [ GoMutate resName (GoCall (GoVar foldName) [ GoCall (GoVar "int64") [ GoVar idxName ], GoVar resName, GoCall (GoVar "int64") [ GoVar vName ] ]) ]
    fallbackLoop64 = GoForRange (idxName <> ", " <> vName <> " := range " <> src64Name)
      [ GoMutate resName (GoCall (GoVar foldName) [ GoCall (GoVar "int64") [ GoVar idxName ], GoVar resName, GoVar vName ]) ]
    body =
      [ GoAssign valName resArg.expr
      , GoIfElse (rawGo (valName <> ".Type == gopurs_runtime.TypeInt32Array"))
          [ GoAssign src32Name (rawGo ("gopurs_runtime.Int32Slice(" <> valName <> ")"))
          , GoAssign foldName foldLambda.expr
          , GoAssign resName (GoCall (GoVar "int64") [ GoInt descriptor.seed ])
          , IndexedAddLanes.emitContribution32 { source: src32Name, prefix: "valFold_lane_" <> suffix, result: resName, offset: Nothing }
              step32 fallbackLoop32
          , GoReturn (GoVar resName)
          ]
          [ GoIfElse (rawGo (valName <> ".Type == gopurs_runtime.TypeIntArray"))
              [ GoAssign src64Name (rawGo ("gopurs_runtime.Int64Slice(" <> valName <> ")"))
              , GoAssign foldName foldLambda.expr
              , GoAssign resName (GoCall (GoVar "int64") [ GoInt descriptor.seed ])
              , IndexedAddLanes.emitContribution32 { source: src64Name, prefix: "valFold_lane64_" <> suffix, result: resName, offset: Nothing }
                  (\i v -> step32 i (GoCall (GoVar "int32") [ v ])) fallbackLoop64
              , GoReturn (GoVar resName)
              ]
              [ GoReturn (GoCall fnRef [ GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ GoVar valName ] ]) ]
          ]
      ]
  pure
    { stmts: resArg.stmts
    , expr: GoCall (GoFuncBlock [] body TypeInt64) []
    , exprType: TypeInt64
    , nextId: foldLambda.nextId + 1
    }
  where
  integer expression from = coerceGoExpr context.codegenStateRef context.modNameStr expression from TypeInt64

-- 8-lane unrolled counterpart of ArrayIndexedFold.emit for additive indexed
-- folds over Int arrays (handles both Call_* workers on []int64 and Get_*
-- boxed wrappers dispatching TypeInt32Array / TypeIntArray / TypeArray).
emitIndexedFoldLanes :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIndexedFoldLanes translate context nextId fn args = do
  target <- qualifiedTarget fn
  guard (target.mbMod == Just (ModuleName "Data.FoldableWithIndex") && target.name == "foldlWithIndexImpl")
  guard (Array.length args == 2 || Array.length args == 3)
  guard (Array.null context.recVars)
  callback <- Array.head args
  guard (integerCallback callback)
  contribInfo <- IndexedAddLanes.extractContribution callback
  case unwrapTcoExpr callback of
    Abs parameters result -> do
      let grouped = collectCurriedAbs parameters result
      guard (NEA.length grouped.args == 3)
      guard (readOnlyScalar (map (\(Tuple _ level) -> level) (NEA.toArray grouped.args)) grouped.body)
      let
        params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) (NEA.toArray grouped.args)
        callbackContext = context
          { depth = context.depth + 1
          , bound = bindParameters params context.bound
          , tcoIdent = Nothing
          , loopCtx = []
          , options = { isTail: true, inEffectBlock: false }
          , mbExpectedExprType = Just Int
          , mbExpectedGoType = Just TypeInt64
          }
        translateArgument index currentId value = if index == 0 then
          let translatedBody = translate callbackContext currentId grouped.body
          in { stmts: StmtEmpty
             , expr: GoFuncLit params (flattenStmts translatedBody.stmts) (integer translatedBody.expr translatedBody.exprType) TypeInt64
             , exprType: TypeFunc [ TypeInt64, TypeInt64, TypeInt64 ] TypeInt64
             , nextId: translatedBody.nextId
             }
          else translate (childContext context Nothing) currentId value
        captured = CallArguments.capture { prefix: "indexedFold_arg_", markUsed: true } translateArgument nextId args
        cParams = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) [ contribInfo.index, contribInfo.value ]
        cCtx = context
          { depth = context.depth + 1
          , bound = bindParameters cParams context.bound
          , tcoIdent = Nothing
          , loopCtx = []
          , options = { isTail: true, inEffectBlock: false }
          , mbExpectedExprType = Just Int
          , mbExpectedGoType = Just TypeInt64
          }
        cRes = translate cCtx captured.nextId contribInfo.body
        contribExpr = GoFuncLit cParams (flattenStmts cRes.stmts) (integer cRes.expr cRes.exprType) TypeInt64
        inline32 = do
          let valMags = Map.singleton (snd contribInfo.value) 31
          _ <- IndexedAddLanes.inlineInt32Expr valMags
            (Map.fromFoldable [ Tuple (snd contribInfo.index) (GoVar "__i"), Tuple (snd contribInfo.value) (GoVar "__v") ])
            contribInfo.body
          pure \i val ->
            fromMaybe (rawGo "int32(0)")
              (IndexedAddLanes.inlineInt32Expr valMags
                (Map.fromFoldable [ Tuple (snd contribInfo.index) (GoCall (GoVar "int32") [ i ]), Tuple (snd contribInfo.value) val ])
                contribInfo.body)
        argument index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
        argumentType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
        suffix = show cRes.nextId
        inputName = "indexedFold_input_" <> suffix
        valuesName = "indexedFold_values_" <> suffix
        resultName = "indexedFold_result_" <> suffix
        contribName = "indexedFold_contrib_" <> suffix
        indexName = "indexedFold_index_" <> suffix
        valueName = "indexedFold_value_" <> suffix
        complete = Array.length args == 3
        inputType = if complete then argumentType 2 else TypeValue
        loopOver sliceTarget elemExpr =
          GoForRange (indexName <> ", " <> valueName <> " := range " <> sliceTarget)
            [ GoMutate resultName (GoCall (argument 0)
                [ GoCall (GoVar "int64") [ GoVar indexName ], GoVar resultName, elemExpr ]) ]
        lanes64 sliceTarget label elemConv fallback =
          IndexedAddLanes.emitContribution
            { source: sliceTarget, prefix: "indexedFold_" <> label <> "_" <> suffix, result: resultName, offset: Nothing }
            (\i val -> GoCall (GoVar contribName) [ GoCall (GoVar "int64") [ i ], elemConv val ])
            fallback
        sourceLoop = case inputType of
          TypeNativeArray inner ->
            let source = arraySource inputName valuesName inputType
                fallback = loopOver source.target (integer (GoVar valueName) inner)
                nativeLoop = case inner, inline32 of
                  TypeInt64, Just step32 ->
                    IndexedAddLanes.emitContribution32
                      { source: source.target, prefix: "indexedFold_laneN32_" <> suffix, result: resultName, offset: Nothing }
                      (\i v -> step32 i (GoCall (GoVar "int32") [ v ])) fallback
                  _, _ -> lanes64 source.target "laneN" (\v -> integer v inner) fallback
            in [ source.assignment, nativeLoop ]
          _ ->
            let
              u8Slice = valuesName <> "_u8"
              i32Slice = valuesName <> "_i32"
              i64Slice = valuesName <> "_i64"
              u8Fallback = loopOver u8Slice (GoCall (GoVar "int64") [ GoVar valueName ])
              i32Fallback = loopOver i32Slice (GoCall (GoVar "int64") [ GoVar valueName ])
              i64Fallback = loopOver i64Slice (GoVar valueName)
              valFallback = loopOver valuesName (GoSelector (GoVar valueName) "IntVal")
              u8Loop = case inline32 of
                Just step32 ->
                  IndexedAddLanes.emitContribution32
                    { source: u8Slice, prefix: "indexedFold_lane8_" <> suffix, result: resultName, offset: Nothing }
                    (\i v -> step32 i (GoCall (GoVar "int32") [ v ])) u8Fallback
                Nothing -> lanes64 u8Slice "lane8" (\v -> GoCall (GoVar "int64") [ v ]) u8Fallback
              i32Loop = case inline32 of
                Just step32 ->
                  IndexedAddLanes.emitContribution32
                    { source: i32Slice, prefix: "indexedFold_lane32_" <> suffix, result: resultName, offset: Nothing }
                    step32 i32Fallback
                Nothing -> lanes64 i32Slice "lane32" (\v -> GoCall (GoVar "int64") [ v ]) i32Fallback
              i64Loop = case inline32 of
                Just step32 ->
                  IndexedAddLanes.emitContribution32
                    { source: i64Slice, prefix: "indexedFold_lane64_" <> suffix, result: resultName, offset: Nothing }
                    (\i v -> step32 i (GoCall (GoVar "int32") [ v ])) i64Fallback
                Nothing -> lanes64 i64Slice "lane64" identity i64Fallback
            in
              [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeByteArray"))
                  [ GoAssign u8Slice (rawGo ("gopurs_runtime.ByteSlice(" <> inputName <> ")"))
                  , u8Loop
                  ]
                  [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeInt32Array"))
                      [ GoAssign i32Slice (rawGo ("gopurs_runtime.Int32Slice(" <> inputName <> ")"))
                      , i32Loop
                      ]
                      [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeIntArray"))
                          [ GoAssign i64Slice (rawGo ("gopurs_runtime.Int64Slice(" <> inputName <> ")"))
                          , i64Loop
                          ]
                          [ GoAssign valuesName (rawGo ("gopurs_runtime.ValueSlice(" <> inputName <> ")"))
                          , lanes64 valuesName "laneV" (\v -> GoSelector v "IntVal") valFallback
                          ]
                      ]
                  ]
              ]
        usesContrib = case inputType, inline32 of
          TypeNativeArray TypeInt64, Just _ -> false
          _, _ -> true
        body =
          (if complete then [ GoAssign inputName (argument 2) ] else []) <>
          (if usesContrib then [ GoAssign contribName contribExpr ] else []) <>
          [ GoAssign resultName (integer (argument 1) (argumentType 1))
          ] <> sourceLoop
        resultExpr = GoVar resultName
        expression = if complete then GoCall (GoFuncLit [] body resultExpr TypeInt64) []
          else GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
            [ GoFuncLit [ Tuple inputName TypeValue ] body
                (boxGoExpr context.codegenStateRef context.modNameStr resultExpr TypeInt64) TypeValue ]
      pure { stmts: captured.stmts, expr: expression, exprType: if complete then TypeInt64 else TypeValue, nextId: cRes.nextId + 1 }
    _ -> Nothing
  where
  integer expression from = coerceGoExpr context.codegenStateRef context.modNameStr expression from TypeInt64

scalarPredicate :: TcoExpr -> Boolean
scalarPredicate predicate = case extractFuncType predicate of
  Just signature | signature.fArgs == [ Int ] && signature.fRet == Boolean -> case unwrapTcoExpr predicate of
    Abs parameters body ->
      let grouped = collectCurriedAbs parameters body
      in NEA.length grouped.args == 1 && case NEA.head grouped.args of
        Tuple _ level -> scalarType (Map.singleton level Int) grouped.body == Just Boolean
    _ -> false
  _ -> false

neutral :: TcoExpr -> NeutralExpr
neutral (TcoExpr _ syntax) = NeutralExpr (map neutral syntax)

-- An uncurried/staged invocation is a separate observable boundary. The broad
-- spine collector must not erase it when recognizing a saturated producer.
onlyCurried :: TcoExpr -> Boolean
onlyCurried (TcoExpr _ syntax) = case syntax of
  App function _ -> onlyCurried function
  Typed _ value -> onlyCurried value
  TypeApp value _ -> onlyCurried value
  UncurriedApp _ _ -> false
  UncurriedEffectApp _ _ -> false
  _ -> true

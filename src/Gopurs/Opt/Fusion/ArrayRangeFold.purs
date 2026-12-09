module Gopurs.Opt.Fusion.ArrayRangeFold (emit) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isNothing)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Opt.Fusion.ScalarArrayFold as ScalarArrayFold
import Gopurs.Opt.Loops.ScalarEvolution as SCEV
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data Stage
  = FilterStage TcoExpr TcoExpr -- predicate, original filterImpl node
  | MapStage TcoExpr TcoExpr    -- mapper, original mapImpl node

type RangePipeline =
  { callback :: TcoExpr
  , seed :: TcoExpr
  , stages :: Array Stage -- innermost (closest to rangeImpl) to outermost
  , start :: TcoExpr
  , end :: TcoExpr
  , range :: TcoExpr
  }

type FilterLoopPipeline =
  { callback :: TcoExpr
  , seed :: TcoExpr
  , predicate :: TcoExpr
  , start :: TcoExpr
  , end :: TcoExpr
  , range :: TcoExpr
  , filtered :: TcoExpr
  }

-- | Recognize `foldlArray callback seed (stages (rangeImpl start end))`:
-- | 1. When all stages & fold step reduce to a pure closed degree-<=1 SCEV
-- |    domain update (zero effects, zero captures), emit a compact hot/cold
-- |    SCEV helper pair via `Gopurs.Opt.Loops.ScalarEvolution`.
-- | 2. Otherwise, for `foldlArray intAdd seed (filterImpl pred (rangeImpl a b))`
-- |    (dynamic/opaque/effectful predicate), emit the zero-allocation 4-way
-- |    unrolled int32 loop preserving exact in-order predicate evaluation.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  pipeline <- recognizePipeline context fn args
  case analyzePurePipeline pipeline of
    Just update -> emitPureSCEV translate context nextId fn pipeline update
    Nothing -> case toFilterLoopPipeline pipeline of
      Just flp -> emitGeneral translate context nextId fn flp
      Nothing -> Nothing

toFilterLoopPipeline :: RangePipeline -> Maybe FilterLoopPipeline
toFilterLoopPipeline p = case p.stages of
  [ FilterStage predicate filtered ] | named "Data.Semiring" "intAdd" p.callback ->
    Just
      { callback: p.callback
      , seed: p.seed
      , predicate
      , start: p.start
      , end: p.end
      , range: p.range
      , filtered
      }
  _ -> Nothing

recognizePipeline :: ExprContext -> TcoExpr -> Array TcoExpr -> Maybe RangePipeline
recognizePipeline context fn args = do
  guard (named "Data.Foldable" "foldlArray" fn)
  Tuple callback (Tuple seed source) <- case args of
    [ callback, seed, source ] -> Just (Tuple callback (Tuple seed source))
    _ -> Nothing
  guard (integerTerm context seed && getExprType source == Array Int)
  { stages, start, end, range } <- peelStages 0 source
  guard (integerTerm context start && integerTerm context end)
  pure { callback, seed, stages, start, end, range }

peelStages :: Int -> TcoExpr -> Maybe { stages :: Array Stage, start :: TcoExpr, end :: TcoExpr, range :: TcoExpr }
peelStages depth expr = do
  guard (depth <= 4)
  case uncurried "rangeImpl" expr of
    Just (Tuple start end) ->
      Just { stages: [], start, end, range: expr }
    Nothing -> case uncurried "filterImpl" expr of
      Just (Tuple predicate inner) -> do
        guard (getExprType inner == Array Int && getExprType predicate == Func [ Int ] Boolean)
        rest <- peelStages (depth + 1) inner
        pure (rest { stages = Array.snoc rest.stages (FilterStage predicate expr) })
      Nothing -> case uncurried "mapImpl" expr of
        Just (Tuple mapper inner) -> do
          guard (getExprType inner == Array Int && getExprType mapper == Func [ Int ] Int)
          rest <- peelStages (depth + 1) inner
          pure (rest { stages = Array.snoc rest.stages (MapStage mapper expr) })
        Nothing -> Nothing

-- | Reduce a pure closed `range -> [filter/map]* -> foldl` pipeline to a single
-- | `SCEV.StepUpdate` on the range induction variable. Rejects any opaque call,
-- | capture, effect, or non-affine expression.
analyzePurePipeline :: RangePipeline -> Maybe SCEV.StepUpdate
analyzePurePipeline pipeline = do
  -- Compose stages from innermost (range element `x`) to outermost.
  let
    initState =
      { elem: { slope: 1, constTerm: 0, varTerm: Nothing, touchesAcc: true }
      , isIdentity: true
      , filter: Nothing :: Maybe SCEV.DomainFilter
      }
  stageState <- foldl applyStage (Just initState) pipeline.stages
  -- Now compose the fold callback `\acc y -> ...` with `stageState.elem` and `stageState.filter`.
  if named "Data.Semiring" "intAdd" pipeline.callback then
    case stageState.filter of
      Nothing -> Just (SCEV.Unconditional stageState.elem)
      Just f -> Just (SCEV.Conditional f stageState.elem (SCEV.zeroLinear false))
  else do
    { accKey, itemKey, body } <- extractTwoArgAbs pipeline.callback
    case unwrapTcoExpr body of
      Syn.Branch arms fallback -> case NEA.toArray arms of
        [ Pair condExpr yesExpr ] | stageState.isIdentity && isNothing stageState.filter -> do
          f <- SCEV.recognizeFilter itemKey Set.empty identity condExpr
          tContrib <- recognizeAccDelta accKey itemKey yesExpr
          eContrib <- recognizeAccDelta accKey itemKey fallback
          pure (SCEV.Conditional f tContrib eContrib)
        _ -> Nothing
      _ -> do
        cbContrib <- recognizeAccDelta accKey itemKey body
        composed <- composeLinear cbContrib stageState.elem
        case stageState.filter of
          Nothing -> Just (SCEV.Unconditional composed)
          Just f -> Just (SCEV.Conditional f composed (SCEV.zeroLinear false))
  where
  applyStage acc stage = do
    st <- acc
    case stage of
      FilterStage pred _ -> do
        -- Admit filters directly on the range variable (before any non-identity map).
        guard st.isIdentity
        { argKey, body } <- extractOneArgAbs pred
        f <- SCEV.recognizeFilter argKey Set.empty identity body
        combined <- case st.filter of
          Nothing -> Just f
          Just prev -> do
            guard (not prev.negated && not f.negated)
            let cs = prev.constraints <> f.constraints
            guard (Array.length cs <= 4)
            pure { constraints: cs, negated: false }
        pure (st { filter = Just combined })
      MapStage mapper _ -> do
        { argKey, body } <- extractOneArgAbs mapper
        m <- SCEV.recognizeLinear argKey Set.empty identity body
        composed <- composeLinear m st.elem
        let isId = composed.slope == 1 && composed.constTerm == 0 && composed.varTerm == Nothing
        pure (st { elem = composed, isIdentity = isId })

-- | Substitute `inner` (`a*x + b`) into `outer` (`c*y + d`): `c*(a*x + b) + d`.
composeLinear :: SCEV.LinearContrib -> SCEV.LinearContrib -> Maybe SCEV.LinearContrib
composeLinear outer inner = do
  scaled <- SCEV.scaleLinear outer.slope inner
  let constOnly = { slope: 0, constTerm: outer.constTerm, varTerm: outer.varTerm, touchesAcc: outer.touchesAcc }
  summed <- SCEV.addLinear scaled constOnly
  pure (summed { touchesAcc = outer.touchesAcc })

recognizeAccDelta :: String -> String -> TcoExpr -> Maybe SCEV.LinearContrib
recognizeAccDelta accKey itemKey expr =
  if isLocal accKey expr then Just (SCEV.zeroLinear false)
  else case unwrapTcoExpr expr of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) l r)
      | isLocal accKey l -> SCEV.recognizeLinear itemKey Set.empty identity r
      | isLocal accKey r -> SCEV.recognizeLinear itemKey Set.empty identity l
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) l r)
      | isLocal accKey l -> SCEV.recognizeLinear itemKey Set.empty identity r >>= SCEV.negateLinear
    _ -> Nothing

extractOneArgAbs :: TcoExpr -> Maybe { argKey :: String, body :: TcoExpr }
extractOneArgAbs expr = case unwrapTcoExpr expr of
  Syn.Abs params body -> case NEA.toArray params of
    [ Tuple ident level ] -> Just { argKey: localId ident level, body }
    _ -> Nothing
  _ -> Nothing

extractTwoArgAbs :: TcoExpr -> Maybe { accKey :: String, itemKey :: String, body :: TcoExpr }
extractTwoArgAbs expr = case unwrapTcoExpr expr of
  Syn.Abs params body -> case NEA.toArray params of
    [ Tuple id1 lvl1, Tuple id2 lvl2 ] ->
      Just { accKey: localId id1 lvl1, itemKey: localId id2 lvl2, body }
    [ Tuple id1 lvl1 ] -> case unwrapTcoExpr body of
      Syn.Abs params2 body2 -> case NEA.toArray params2 of
        [ Tuple id2 lvl2 ] ->
          Just { accKey: localId id1 lvl1, itemKey: localId id2 lvl2, body: body2 }
        _ -> Nothing
      _ -> Nothing
    _ -> Nothing
  _ -> Nothing

isLocal :: String -> TcoExpr -> Boolean
isLocal key expr = case unwrapTcoExpr expr of
  Syn.Local ident level -> localId ident level == key
  _ -> false

-- | Emit a clean hot/cold helper pair for any pure closed SCEV range pipeline.
-- | Arguments `[seed, start, end]` are evaluated strictly left-to-right at the
-- | call site; the hot helper stays under Go's inlining threshold for general
-- | progressions while delegating wide noncanonical int64 bounds to the cold
-- | materialized pipeline.
emitPureSCEV :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> RangePipeline -> SCEV.StepUpdate -> Maybe ExprResult
emitPureSCEV translate context@{ codegenStateRef, modNameStr } nextId fn pipeline update = do
  let
    values = [ pipeline.seed, pipeline.start, pipeline.end ]
    captured = CallArguments.capture { prefix: "rangeFold_arg_", markUsed: true }
      (\_ currentId value -> translate (childContext context Nothing) currentId value)
      nextId values
    arg index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    scalar index = coerceGoExpr codegenStateRef modNameStr (arg index) (argType index) TypeInt64

    -- Build the cold fallback function body using parameter locals `seed_c`,
    -- `start_c`, `end_c` so no call-site expression is ever re-evaluated.
    coldParamNames = [ "seed_c", "start_c", "end_c" ]
    coldRefs = Array.mapWithIndex (\index original ->
      let
        pName = fromMaybe "p" (Array.index coldParamNames index)
        name = Just (Ident ("rangeFoldCold" <> show index))
        level = Level (-1 - index)
        TcoExpr analysis _ = original
        local = TcoExpr analysis (Syn.Local name level)
        value = TcoExpr analysis (Syn.Typed (getExprType original) local)
      in { value, key: localId name level, binding: { name: pName, goType: TypeInt64 } }) values
    coldRef index = fromMaybe pipeline.seed (map _.value (Array.index coldRefs index))
    coldContext = (childContext context (Just Int))
      { bound = Array.foldl (\env entry -> Map.insert entry.key entry.binding env) context.bound coldRefs }
    coldRange = replaceArguments pipeline.range [ coldRef 1, coldRef 2 ]
    coldSource = foldl (\inner stage -> case stage of
      FilterStage pred orig -> replaceArguments orig [ pred, inner ]
      MapStage mapper orig -> replaceArguments orig [ mapper, inner ]) coldRange pipeline.stages
    coldResult = case ScalarArrayFold.emit translate coldContext 0 fn [ pipeline.callback, coldRef 0, coldSource ] of
      Just folded -> folded
      Nothing ->
        let
          TcoExpr analysis _ = fn
          callExpr = TcoExpr analysis (Syn.Typed Int (TcoExpr analysis (Syn.UncurriedApp fn [ pipeline.callback, coldRef 0, coldSource ])))
        in translate coldContext 0 callExpr
    coldBody = GoBlock
      (flattenStmts coldResult.stmts
        <> [ GoReturn (coerceGoExpr codegenStateRef modNameStr coldResult.expr coldResult.exprType TypeInt64) ])

  scevStmts <- SCEV.emitDomainSum "scev" (SCEV.MutableBound "start_h") (GoVar "end_h") 1 update (GoVar "seed_h")

  let
    coldParams = map (\n -> Tuple n TypeInt64) coldParamNames
    hotParams = [ Tuple "seed_h" TypeInt64, Tuple "start_h" TypeInt64, Tuple "end_h" TypeInt64 ]
    hotRef = unsafePerformEffect do
      state <- Ref.read codegenStateRef
      let
        coldName = "Call_" <> modNameStr <> "___gopurs_cold_range_" <> show state.globalId
        hotName = "Call_" <> modNameStr <> "___gopurs_hot_range_" <> show (state.globalId + 1)
        coldSym = generated modNameStr coldName
        hotSym = generated modNameStr hotName
        coldDecl = GoFunctionDecl { name: coldSym, params: coldParams, result: TypeInt64, body: coldBody }
        admitted = GoBinOp "&&" (SCEV.signed32 (GoVar "start_h")) (SCEV.signed32 (GoVar "end_h"))
        fastBranch =
          [ GoIfElse (GoBinOp ">" (GoVar "start_h") (GoVar "end_h"))
              [ rawGo "start_h, end_h = end_h, start_h" ] []
          ] <> scevStmts
        coldCall = GoCall (GoRef (SymbolReference coldSym)) [ GoVar "seed_h", GoVar "start_h", GoVar "end_h" ]
        hotBody = GoBlock [ GoIfElse admitted fastBranch [], GoReturn coldCall ]
        hotDecl = GoFunctionDecl { name: hotSym, params: hotParams, result: TypeInt64, body: hotBody }
      Ref.modify_ (\cur -> cur
        { globalId = cur.globalId + 2
        , declarations = cur.declarations <> [ coldDecl, hotDecl ]
        }) codegenStateRef
      pure (SymbolReference hotSym)
    callExpr = GoCall (GoRef hotRef) [ scalar 0, scalar 1, scalar 2 ]
  pure { stmts: captured.stmts, expr: callExpr, exprType: TypeInt64, nextId: captured.nextId }

emitGeneral :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> FilterLoopPipeline -> Maybe ExprResult
emitGeneral translate context@{ codegenStateRef, modNameStr } nextId fn pipeline = do
  let
    values = [ pipeline.callback, pipeline.seed, pipeline.predicate, pipeline.start, pipeline.end ]
    captured = CallArguments.capture { prefix: "rangeFold_arg_", markUsed: true }
      (\index currentId value -> case index of
        2 -> case Callback.nativeLambda translate context currentId 1 value of
          Just native -> native
          Nothing -> translate (childContext context Nothing) currentId value
        _ -> translate (childContext context Nothing) currentId value)
      nextId values
    arg index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    scalar index = coerceGoExpr codegenStateRef modNameStr (arg index) (argType index) TypeInt64
    references = Array.mapWithIndex (\index original ->
      let name = Just (Ident ("rangeFoldCaptured" <> show index))
          level = Level (-1)
          TcoExpr analysis _ = original
          local = TcoExpr analysis (Syn.Local name level)
          value = case index, argType index of
            2, TypeFunc _ _ -> local
            _, _ -> TcoExpr analysis (Syn.Typed (getExprType original) local)
      in { value, key: localId name level, binding: { name: variableName (arg index), goType: argType index } }) values
    ref index = fromMaybe pipeline.seed (map _.value (Array.index references index))
    fallbackContext = context { bound = Array.foldl (\env entry -> Map.insert entry.key entry.binding env) context.bound references }
    range = replaceArguments pipeline.range [ ref 3, ref 4 ]
    filtered = replaceArguments pipeline.filtered [ ref 2, range ]
    fallbackTranslate ctx currentId value =
      if named "Data.Semiring" "intAdd" value then
        { stmts: StmtEmpty, expr: arg 0, exprType: argType 0, nextId: currentId }
      else translate ctx currentId value
  fallback <- ScalarArrayFold.emit fallbackTranslate fallbackContext captured.nextId fn [ pipeline.callback, ref 1, filtered ]
  let
    predicateAt cur = case argType 2 of
      TypeFunc [ expected ] result ->
        coerceGoExpr codegenStateRef modNameStr (GoCall (arg 2)
          [ coerceGoExpr codegenStateRef modNameStr cur TypeInt64 expected ]) result TypeBool
      _ -> coerceGoExpr codegenStateRef modNameStr
        (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
          [ arg 2, GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ cur ] ]) TypeValue TypeBool
    start = scalar 3
    end = scalar 4
    fast = loop predicateAt (scalar 1) start end
    slow = [ GoReturn (GoCall (GoFuncBlock [] (flattenStmts fallback.stmts <>
      [ GoReturn (coerceGoExpr codegenStateRef modNameStr fallback.expr fallback.exprType TypeInt64) ]) TypeInt64) []) ]
    admitted = GoBinOp "&&" (SCEV.signed32 start) (SCEV.signed32 end)
    expr = GoCall (GoFuncBlock [] [ GoIfElse admitted fast slow ] TypeInt64) []
  pure { stmts: captured.stmts, expr, exprType: TypeInt64, nextId: fallback.nextId }

integerTerm :: ExprContext -> TcoExpr -> Boolean
integerTerm context value
  | getExprType value == Int = true
  | getExprType value /= Any = false
  | otherwise = case unwrapTcoExpr value of
      Syn.Lit (LitInt _) -> true
      Syn.Local name level -> case Map.lookup (localId name level) context.bound of
        Just binding -> binding.goType == TypeInt64
        Nothing -> false
      _ -> false

uncurried :: String -> TcoExpr -> Maybe (Tuple TcoExpr TcoExpr)
uncurried name value = case unwrapTcoExpr value of
  Syn.UncurriedApp fn [ a, b ] | named "Data.Array" name fn -> Just (Tuple a b)
  _ -> Nothing

named :: String -> String -> TcoExpr -> Boolean
named moduleName name value = case qualifiedTarget value of
  Just target -> target.mbMod == Just (ModuleName moduleName) && target.name == name
  Nothing -> false

replaceArguments :: TcoExpr -> Array TcoExpr -> TcoExpr
replaceArguments original@(TcoExpr analysis syntax) args = case syntax of
  Syn.Typed ty inner -> TcoExpr analysis (Syn.Typed ty (replaceArguments inner args))
  Syn.TypeApp inner ty -> TcoExpr analysis (Syn.TypeApp (replaceArguments inner args) ty)
  Syn.UncurriedApp fn _ -> TcoExpr analysis (Syn.UncurriedApp fn args)
  _ -> original

variableName :: GoExpr -> String
variableName (GoVar name) = name
variableName _ = "rangeFold_invalid_capture"

loop :: (GoExpr -> GoExpr) -> GoExpr -> GoExpr -> GoExpr -> Array GoExpr
loop predicateAt seed start end =
  let
    i64 k = GoCall (GoVar "int64") [ GoInt k ]
    i32 k = GoCall (GoVar "int32") [ GoInt k ]
    stepAcc accName curName =
      GoIfElse (predicateAt (GoVar curName))
        [ GoMutate accName (GoBinOp "+" (GoVar accName) (GoCall (GoVar "int32") [ GoVar curName ])) ] []
    unrolled label limitExpr stepOp doneOp =
      [ GoAssign "total0" (GoCall (GoVar "int32") [ GoVar "total" ])
      , GoAssign "total1" (i32 0)
      , GoAssign "total2" (i32 0)
      , GoAssign "total3" (i32 0)
      , GoAssign "limit4" limitExpr
      , GoFor (label <> "_4")
          [ GoIfElse (GoBinOp doneOp (GoVar "current") (GoVar "limit4"))
              [ rawGo "break" ] []
          , GoAssign "c0" (GoVar "current")
          , GoAssign "c1" (GoBinOp stepOp (GoVar "current") (i64 1))
          , GoAssign "c2" (GoBinOp stepOp (GoVar "current") (i64 2))
          , GoAssign "c3" (GoBinOp stepOp (GoVar "current") (i64 3))
          , stepAcc "total0" "c0"
          , stepAcc "total1" "c1"
          , stepAcc "total2" "c2"
          , stepAcc "total3" "c3"
          , GoMutate "current" (GoBinOp stepOp (GoVar "current") (i64 4))
          ]
      , GoMutate "total0"
          (GoBinOp "+"
            (GoBinOp "+" (GoVar "total0") (GoVar "total1"))
            (GoBinOp "+" (GoVar "total2") (GoVar "total3")))
      , GoFor label
          [ GoIfElse (GoBinOp doneOp (GoVar "current") (GoVar "last"))
              [ GoReturn (GoCall (GoVar "int64") [ GoVar "total0" ]) ] []
          , stepAcc "total0" "current"
          , GoMutate "current" (GoBinOp stepOp (GoVar "current") (i64 1))
          ]
      ]
  in
    [ GoAssign "current" start
    , GoAssign "last" end
    , GoAssign "total" seed
    , GoIfElse (SCEV.signed32 (GoVar "total"))
        [ GoIfElse (GoBinOp "<=" (GoVar "current") (GoVar "last"))
            (unrolled "range_filter_fold_up" (GoBinOp "-" (GoVar "last") (i64 3)) "+" ">")
            (unrolled "range_filter_fold_down" (GoBinOp "+" (GoVar "last") (i64 3)) "-" "<")
        ]
        []
    , GoAssign "step" (i64 1)
    , GoIfElse (GoBinOp ">" (GoVar "current") (GoVar "last"))
        [ GoMutate "step" (i64 (-1)) ] []
    , GoFor "range_filter_fold"
        [ GoIfElse (predicateAt (GoVar "current"))
            [ GoMutate "total" (GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar "total", GoVar "current" ]) ] []
        , GoIfElse (GoBinOp "==" (GoVar "current") (GoVar "last")) [ GoReturn (GoVar "total") ] []
        , GoMutate "current" (GoBinOp "+" (GoVar "current") (GoVar "step"))
        ]
    ]

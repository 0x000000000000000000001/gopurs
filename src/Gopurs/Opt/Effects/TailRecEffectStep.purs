module Gopurs.Opt.Effects.TailRecEffectStep (Capture, Plan, StepPlan, recognize, recognizeWithSeed, emit, emitFastSTLoop) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, maybe)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.FoldableOps as FoldableOps
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Effects.ImmediateFfiEffects as ImmediateFfiEffects
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- A syntactic lambda is an inert value. All of its terminal action paths must
-- expose the canonical Step constructor before any translation is attempted.
-- Opaque callbacks and opaque action results retain the ordinary runtime path.
type Capture =
  { key :: String
  , exprType :: ExprType
  , goType :: GoType
  , arg :: TcoExpr
  }

type Plan =
  { captures :: Array Capture
  , parameter :: String
  , paramLevel :: Level
  , stateExprType :: ExprType
  , stateType :: GoType
  , body :: StepPlan
  }

data StepPlan
  = Loop TcoExpr
  | Done TcoExpr
  | Branches (Array (Tuple TcoExpr StepPlan)) StepPlan
  | BindValue (Maybe Ident) Level TcoExpr StepPlan
  | BindAction (Maybe Ident) Level TcoExpr StepPlan
  | Failure String

recognize :: ExprContext -> TcoExpr -> Maybe Plan
recognize context callback = recognizeImpl context callback Nothing

recognizeWithSeed :: ExprContext -> TcoExpr -> TcoExpr -> Maybe Plan
recognizeWithSeed context callback seed = recognizeImpl context callback (Just seed)

recognizeImpl :: ExprContext -> TcoExpr -> Maybe TcoExpr -> Maybe Plan
recognizeImpl context@{ metadata, modNameStr } callback mbSeed =
  let
    toGo = goTypeOf metadata modNameStr
    safeGo ty =
      let gt = toGo ty
      in if DirectEffects.isConcreteDirectType gt then gt else TypeValue
    onlyCurried expr = case unwrapTcoExpr expr of
      App fn _ -> onlyCurried fn
      TypeApp fn _ -> onlyCurried fn
      Abs _ _ -> true
      _ -> false
    resolveArgExprType env arg = case getExprType arg of
      Any -> case unwrapTcoExpr arg of
        Local aId aLvl -> fromMaybe Any (Map.lookup (localId aId aLvl) env)
        _ -> Any
      ty -> ty
    resolveSeedType = maybe Any (resolveArgExprType context.localExprTypes) mbSeed
    peelLets acc env expr = case unwrapTcoExpr expr of
      Let ident lvl binding inner ->
        let
          key = localId ident lvl
          exprType = resolveArgExprType env binding
          nextEnv = case exprType of
            Any -> env
            ty -> Map.insert key ty env
          cap = { key, exprType, goType: safeGo exprType, arg: binding }
        in
          peelLets (Array.snoc acc cap) nextEnv inner
      _ -> { lets: acc, env, inner: expr }
    peeled = peelLets [] context.localExprTypes callback
  in case unwrapTcoExpr peeled.inner of
    Abs args body -> do
      Tuple ident level <- case NEA.toArray args of
        [ parameter ] -> Just parameter
        _ -> Nothing
      plan <- analyze true body
      let
        state = case extractFuncType peeled.inner >>= (\sig -> Array.head sig.fArgs) of
          Just ty | ty /= Any -> ty
          _ -> resolveSeedType
        stateType = safeGo state
      pure { captures: peeled.lets, parameter: localId ident level, paramLevel: level, stateExprType: state, stateType, body: plan }
    App _ _ | onlyCurried peeled.inner -> do
      let Tuple fn spine = collectGoSpine peeled.inner
          suppliedArgs = getGoSpineArgs spine
      Tuple params body <- case unwrapTcoExpr fn of
        Abs ps b ->
          let g = collectCurriedAbs ps b
          in Just (Tuple (NEA.toArray g.args) g.body)
        _ -> Nothing
      guard (Array.length params == Array.length suppliedArgs + 1)
      plan <- analyze true body
      let
        capCount = Array.length suppliedArgs
        mbFnType = extractFuncType fn
        mbCbType = extractFuncType peeled.inner
        stateExprType = case mbCbType >>= (\sig -> Array.head sig.fArgs) of
          Just ty | ty /= Any -> ty
          _ -> case mbFnType >>= (\sig -> Array.index sig.fArgs capCount) of
            Just ty | ty /= Any -> ty
            _ -> resolveSeedType
      Tuple stateIdent stateLevel <- Array.index params capCount
      let
        captures = Array.mapWithIndex
          (\idx arg ->
            let
              Tuple pIdent pLvl = fromMaybe (Tuple Nothing (Level 0)) (Array.index params idx)
              exprType = case mbFnType >>= (\sig -> Array.index sig.fArgs idx) of
                Just ty | ty /= Any -> ty
                _ -> resolveArgExprType peeled.env arg
            in { key: localId pIdent pLvl, exprType, goType: safeGo exprType, arg })
          suppliedArgs
      pure
        { captures: peeled.lets <> captures
        , parameter: localId stateIdent stateLevel
        , paramLevel: stateLevel
        , stateExprType
        , stateType: safeGo stateExprType
        , body: plan
        }
    _ -> Nothing

analyze :: Boolean -> TcoExpr -> Maybe StepPlan
analyze action expression = analyzeAt 0 Map.empty action expression

analyzeAt :: Int -> Map.Map Level (Tuple String TcoExpr) -> Boolean -> TcoExpr -> Maybe StepPlan
analyzeAt depth stepEnv isAction expression = case unwrapTcoExpr expression of
  Branch branches fallback -> Branches
    <$> traverse (\(Pair condition body) -> Tuple condition <$> analyzeAt depth stepEnv isAction body) (NEA.toArray branches)
    <*> analyzeAt depth stepEnv isAction fallback
  Let ident level binding body -> case unwrapTcoExpr body of
    EffectBind resIdent resLevel effExpr rest
      | isAction
      , isLocalRef ident level effExpr
      , not (DirectEffects.usesLocal ident level rest) ->
          BindAction resIdent resLevel binding <$> analyzeAt depth stepEnv true rest
    _ -> case matchStepCtor binding of
      Just (Tuple ctor val)
        | isTerminalLocalRef isAction level body ->
            Just (if ctor == "Loop" then Loop val else Done val)
        | onlyTerminalStepUses isAction level body ->
            let
              synthIdent = Just (Ident "tailRecStepVal")
              synthLevel = Level (910000 + depth)
              TcoExpr ann _ = binding
              synthRef = TcoExpr ann (Local synthIdent synthLevel)
            in BindValue synthIdent synthLevel val
              <$> analyzeAt (depth + 1) (Map.insert level (Tuple ctor synthRef) stepEnv) isAction body
      _ -> BindValue ident level binding <$> analyzeAt depth stepEnv isAction body
  EffectDefer body | isAction -> analyzeAt depth stepEnv true body
  EffectPure result | isAction -> analyzeAt depth stepEnv false result
  EffectBind ident level binding body | isAction -> BindAction ident level binding <$> analyzeAt depth stepEnv true body
  App _ _ | isAction -> analyzeMapStep depth stepEnv expression
  Local _ lvl | not isAction -> case Map.lookup lvl stepEnv of
    Just (Tuple "Loop" val) -> Just (Loop val)
    Just (Tuple "Done" val) -> Just (Done val)
    _ -> Nothing
  CtorSaturated (Qualified owner _) _ _ (Ident name) fields | not isAction -> do
    guard (owner == Just (ModuleName "Control.Monad.Rec.Class"))
    value <- case fields of
      [ Tuple _ value ] -> Just value
      _ -> Nothing
    case name of
      "Loop" -> Just (Loop value)
      "Done" -> Just (Done value)
      _ -> Nothing
  Fail message -> Just (Failure message)
  _ -> Nothing
  where
  isLocalRef ident lvl e = case unwrapTcoExpr e of
    Local i l -> i == ident && l == lvl
    _ -> false
  matchStepCtor e = case unwrapTcoExpr e of
    CtorSaturated (Qualified (Just (ModuleName "Control.Monad.Rec.Class")) _) _ _ (Ident name) [ Tuple _ val ]
      | name == "Loop" || name == "Done" -> Just (Tuple name val)
    _ -> Nothing
  isTerminalLocalRef act target e = case unwrapTcoExpr e of
    EffectDefer inner | act -> isTerminalLocalRef true target inner
    EffectPure inner | act -> isTerminalLocalRef false target inner
    Local _ lvl | not act -> lvl == target
    _ -> false
  absentLvl target (TcoExpr _ syn) = case syn of
    Local _ lvl -> lvl /= target
    _ -> Syn.allSyntaxChild (absentLvl target) syn
  onlyTerminalStepUses act target e = case unwrapTcoExpr e of
    Branch branches fallback ->
      all (\(Pair c b) -> absentLvl target c && onlyTerminalStepUses act target b) branches
        && onlyTerminalStepUses act target fallback
    Let _ lvl bnd rest ->
      absentLvl target bnd && (lvl == target || onlyTerminalStepUses act target rest)
    EffectDefer inner | act -> onlyTerminalStepUses true target inner
    EffectPure inner | act -> onlyTerminalStepUses false target inner
    EffectBind _ lvl bnd rest | act ->
      absentLvl target bnd && (lvl == target || onlyTerminalStepUses true target rest)
    Local _ lvl | not act -> lvl == target
    _ -> absentLvl target e

-- Recognize `Done <$> eff` / `Loop <$> eff` (lowered by PBO as `liftA1 applicativeEffect Done eff`
-- or `map functorEffect Done eff` or `mapEffect Done eff`) as `BindAction v eff (Done/Loop v)`.
analyzeMapStep :: Int -> Map.Map Level (Tuple String TcoExpr) -> TcoExpr -> Maybe StepPlan
analyzeMapStep depth stepEnv expression = do
  let Tuple fn spine = collectGoSpine expression
  let args = getGoSpineArgs spine
  Tuple mapper innerAction <- case qualifiedTarget fn, args of
    Just t, [ dict, f, act ]
      | t.mbMod == Just (ModuleName "Control.Applicative") && t.name == "liftA1" && isEffectDict "Effect" "applicativeEffect" dict ->
          Just (Tuple f act)
      | t.mbMod == Just (ModuleName "Data.Functor") && t.name == "map" && isEffectDict "Effect" "functorEffect" dict ->
          Just (Tuple f act)
      | t.mbMod == Just (ModuleName "Control.Applicative") && t.name == "liftA1" && isEffectDict "Control.Monad.ST.Internal" "applicativeST" dict ->
          Just (Tuple f act)
      | t.mbMod == Just (ModuleName "Data.Functor") && t.name == "map" && isEffectDict "Control.Monad.ST.Internal" "functorST" dict ->
          Just (Tuple f act)
    Just t, [ f, act ]
      | t.mbMod == Just (ModuleName "Effect") && t.name == "mapEffect" -> Just (Tuple f act)
      | t.mbMod == Just (ModuleName "Control.Monad.ST.Internal") && t.name == "map_" -> Just (Tuple f act)
    _, _ -> Nothing
  let synthIdent = Just (Ident "tailRecMap")
  let synthLevel = Level (900000 + depth)
  let TcoExpr ann _ = expression
  let synthRef = TcoExpr ann (Local synthIdent synthLevel)
  case stepCtorOf mapper of
    Just "Done" -> Just (BindAction synthIdent synthLevel innerAction (Done synthRef))
    Just "Loop" -> Just (BindAction synthIdent synthLevel innerAction (Loop synthRef))
    _ -> case unwrapTcoExpr mapper of
      Abs params body -> case NEA.toArray params of
        [ Tuple pIdent pLevel ] -> BindAction pIdent pLevel innerAction <$> analyzeAt (depth + 1) stepEnv false body
        _ -> Nothing
      _ -> Nothing
  where
  isEffectDict modName name dict = case qualifiedTarget dict of
    Just t -> t.mbMod == Just (ModuleName modName) && t.name == name
    Nothing -> false
  stepCtorOf expr = case unwrapTcoExpr expr of
    Var (Qualified (Just (ModuleName "Control.Monad.Rec.Class")) (Ident name))
      | name == "Done" || name == "Loop" -> Just name
    CtorDef _ (ProperName "Step") (Ident name) _
      | name == "Done" || name == "Loop" -> Just name
    _ -> Nothing

type Emission = { statements :: Array GoExpr, nextId :: Int }

emit :: TranslateExpr -> ExprContext -> Int -> String -> String -> Plan -> Emission
emit translate context nextId stateName loopName plan =
  let
    -- Escaping closures must capture this iteration's immutable parameter,
    -- never the mutable state used by the following iteration.
    parameterName = "tailRecEffect_parameter_" <> show nextId
    bound = Map.insert plan.parameter { name: parameterName, goType: plan.stateType } context.bound
    result = emitPlan translate (context { bound = bound }) (nextId + 1) stateName loopName plan.stateType plan.body
  in result { statements = Array.cons (GoAssign parameterName (GoVar stateName)) result.statements }

emitPlan :: TranslateExpr -> ExprContext -> Int -> String -> String -> GoType -> StepPlan -> Emission
emitPlan translate context@{ codegenStateRef, modNameStr } nextId stateName loopName stateType = case _ of
  Loop value ->
    let result = translate (childContext context Nothing) nextId value
    in { statements: flattenStmts result.stmts <>
          [ GoMutate stateName (coerceGoExpr codegenStateRef modNameStr result.expr result.exprType stateType)
          , GoContinue loopName ], nextId: result.nextId }
  Done value ->
    let result = translate (childContext context Nothing) nextId value
    in { statements: flattenStmts result.stmts <>
          [ GoReturn (boxGoExpr codegenStateRef modNameStr result.expr result.exprType) ], nextId: result.nextId }
  Failure message -> { statements: [ GoCall (GoVar "panic") [ GoString message ] ], nextId }
  BindValue ident level value body ->
    case emitDeferredBindValue translate context nextId stateName loopName stateType ident level value body of
      Just r -> r
      Nothing -> bind false ident level value body
  BindAction ident level action body -> bind true ident level action body
  Branches branches fallback ->
    let
      parts = foldl
        (\acc (Tuple condition body) ->
          let
            test = translate (childContext context Nothing) acc.nextId condition
            branch = emitPlan translate context test.nextId stateName loopName stateType body
          in
            { arms: Array.snoc acc.arms { cond: test, body: branch.statements }
            , nextId: branch.nextId
            }) { arms: [], nextId } branches
      emitSingle { cond, body } =
        [ GoBlock (flattenStmts cond.stmts <>
            [ GoIfElse (coerceGoExpr codegenStateRef modNameStr cond.expr cond.exprType TypeBool) body [] ]) ]
      branchStmts = ControlExprs.emitStmtBranchRuns emitSingle parts.nextId parts.arms
      final = emitPlan translate context parts.nextId stateName loopName stateType fallback
    in { statements: branchStmts <> [ GoBlock final.statements ], nextId: final.nextId }
  where
  bind action ident level value body =
    let
      -- EffectDefer explicitly wraps an action; other recognized effect nodes
      -- execute in effect context, and opaque actions keep their ordinary Apply.
      runAction expr = case unwrapTcoExpr expr of
        EffectDefer inner -> runAction inner
        _ -> case FoldableOps.emitRefModifyImmediate translate (childContext context Nothing) (nextId + 1) expr of
          Just imm -> imm
          Nothing -> case ImmediateFfiEffects.invokeBoundThunkExpr context expr of
            Just invoked ->
              { stmts: StmtEmpty
              , expr: boxGoExpr codegenStateRef modNameStr invoked.adapted.expr invoked.adapted.exprType
              , exprType: TypeValue
              , nextId: nextId + 1
              }
            Nothing ->
              let
                actionCtx = (childContext context Nothing) { options = { isTail: false, inEffectBlock: true } }
              in case ImmediateEffectBranches.emit translate actionCtx (nextId + 1) expr of
                Just immBranch -> immBranch
                Nothing ->
                  let
                    known = isEffectNode expr
                    effCtx = if known then actionCtx else actionCtx { options = { isTail: false, inEffectBlock: false } }
                    actionResult = translate effCtx (nextId + 1) expr
                  in if known then actionResult
                     else actionResult { expr = executeIfOpaque expr (boxGoExpr codegenStateRef modNameStr actionResult.expr actionResult.exprType), exprType = TypeValue }
      result = if action then runAction value else translate (childContext context Nothing) (nextId + 1) value
      origKey = localId ident level
      name = origKey <> "_" <> show nextId
      bound = Map.insert origKey { name, goType: result.exprType } context.bound
      newLocalExprTypes =
        let
          mbTy =
            if action then DirectEffects.effectInnerType (getExprType value)
            else case getExprType value of
              Any -> Nothing
              ty -> Just ty
        in case mbTy of
          Just ty -> Map.insert origKey ty context.localExprTypes
          Nothing -> context.localExprTypes
      rest = emitPlan translate (context { bound = bound, localExprTypes = newLocalExprTypes }) result.nextId stateName loopName stateType body
    in { statements: flattenStmts result.stmts <> [ GoAssign name result.expr ] <> rest.statements, nextId: rest.nextId }

stepPlanUsesOnlyAsEffectAction :: Maybe Ident -> Level -> StepPlan -> Boolean
stepPlanUsesOnlyAsEffectAction mbIdent lvl = go
  where
  noUse = not <<< DirectEffects.usesLocal mbIdent lvl
  go = case _ of
    Loop e -> noUse e
    Done e -> noUse e
    Failure _ -> true
    Branches bs fb -> all (\(Tuple c b) -> noUse c && go b) bs && go fb
    BindValue _ _ v rest -> noUse v && go rest
    BindAction _ _ a rest -> DirectEffects.usedOnlyAsEffectAction mbIdent lvl a && go rest

emitDeferredBindValue
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> String
  -> GoType
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> StepPlan
  -> Maybe Emission
emitDeferredBindValue translate context nextId stateName loopName stateType ident level value body
  | stepPlanUsesOnlyAsEffectAction ident level body = do
      prepared <- DirectEffects.prepareDeferredDirectCall translate context (nextId + 1) value
      let
        origKey = localId ident level
        defName = origKey <> "_def_" <> show nextId
        newBound = Map.insert origKey { name: defName, goType: TypeValue } context.bound
        newDirectEffects = Map.insert defName prepared.directInfo context.directEffects
        newLocalExprTypes = case getExprType value of
          Any -> context.localExprTypes
          ty -> Map.insert origKey ty context.localExprTypes
        rest = emitPlan translate (context { bound = newBound, directEffects = newDirectEffects, localExprTypes = newLocalExprTypes }) prepared.nextId stateName loopName stateType body
      pure { statements: flattenStmts prepared.stmts <> rest.statements, nextId: rest.nextId }
  | otherwise = Nothing

-- Hoisted counted int32 loops for TailRecEffect over loop-invariant STArray
-- push and peek+poke patterns. Falls through to the exact general TailRecEffect
-- loop if the STArray kind is not empty/int32 or bounds could wrap 32-bit Int.
emitFastSTLoop :: TranslateExpr -> ExprContext -> Int -> String -> Plan -> Maybe Emission
emitFastSTLoop translate context@{ codegenStateRef, modNameStr } nextId stateName plan = do
  guard (plan.stateType == TypeInt64)
  case emitFastSTPush translate context nextId stateName plan of
    Just r -> Just r
    Nothing -> emitFastSTPeekPoke translate context nextId stateName plan
  where
  stateLvl = plan.paramLevel
  stripDefer expr = case unwrapTcoExpr expr of
    EffectDefer inner -> stripDefer inner
    _ -> expr
  isLocal target expr = case unwrapTcoExpr expr of
    Local _ lvl -> lvl == target
    _ -> false
  absent target (TcoExpr _ syntax) = case syntax of
    Local _ lvl -> lvl /= target
    _ -> Syn.allSyntaxChild (absent target) syntax
  isLit n expr = case unwrapTcoExpr expr of
    Lit (LitInt v) -> v == n
    _ -> false
  named modName name expr = case qualifiedTarget expr of
    Just t -> t.mbMod == Just (ModuleName modName) && t.name == name
    Nothing -> false
  isStepPlusOne expr = case unwrapTcoExpr expr of
    PrimOp (Op2 (OpIntNum OpAdd) a b) -> (isLocal stateLvl a && isLit 1 b) || (isLit 1 a && isLocal stateLvl b)
    _ -> false
  matchExit cond = case unwrapTcoExpr cond of
    PrimOp (Op2 (OpIntOrd OpGt) a b) | isLocal stateLvl a && absent stateLvl b -> Just { limitExpr: b, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpGte) a b) | isLocal stateLvl a && absent stateLvl b -> Just { limitExpr: b, inclusive: false }
    PrimOp (Op2 (OpIntOrd OpLt) a b) | isLocal stateLvl b && absent stateLvl a -> Just { limitExpr: a, inclusive: true }
    PrimOp (Op2 (OpIntOrd OpLte) a b) | isLocal stateLvl b && absent stateLvl a -> Just { limitExpr: a, inclusive: false }
    _ -> Nothing
  isCanonicalJust expr = case unwrapTcoExpr expr of
    Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just")) -> true
    CtorDef _ (ProperName "Maybe") (Ident "Just") _ -> true
    _ -> false
  isCanonicalNothing expr = case unwrapTcoExpr expr of
    Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")) -> true
    CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")) _ _ (Ident "Nothing") [] -> true
    _ -> false
  isMaybeTag mbLvl tag cond = case unwrapTcoExpr cond of
    PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName "Data.Maybe")) (Ident name))) obj) ->
      name == tag && isLocal mbLvl obj
    _ -> false
  sameLocal a b = case unwrapTcoExpr a, unwrapTcoExpr b of
    Local _ la, Local _ lb -> la == lb
    _, _ -> false
  replaceJustField mbLvl vLvl (TcoExpr ann syntax) = case syntax of
    Accessor obj (GetCtorField (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just")) _ (ProperName "Maybe") (Ident "Just") _ 0)
      | isLocal mbLvl obj -> TcoExpr ann (Local Nothing vLvl)
    _ -> TcoExpr ann (map (replaceJustField mbLvl vLvl) syntax)

  emitFastSTPush _ _ _ _ p = case p.body of
    Branches [ Tuple cond (Done doneExpr) ] (BindAction _ pushResLvl pushAction (Loop nextExpr)) -> do
      { limitExpr, inclusive } <- matchExit cond
      guard (isStepPlusOne nextExpr && absent stateLvl doneExpr && absent pushResLvl nextExpr)
      Tuple valExpr arrExpr <- case unwrapTcoExpr (stripDefer pushAction) of
        UncurriedEffectApp fn [ v, a ] | named "Data.Array.ST" "pushImpl" fn -> Just (Tuple v a)
        _ -> Nothing
      guard (absent stateLvl arrExpr)
      let mags = Map.singleton stateLvl 31
      _ <- IndexedAddLanes.inlineInt32Expr mags (Map.singleton stateLvl (GoVar "__i")) valExpr
      let
        resLim = translate (childContext context Nothing) nextId limitExpr
        resArr = translate (childContext context Nothing) resLim.nextId arrExpr
        resDone = translate (childContext context Nothing) resArr.nextId doneExpr
        suffix = show resDone.nextId
        arrVar = "stFastPush_arr_" <> suffix
        toVar = "stFastPush_to_" <> suffix
        stVar = "stFastPush_st_" <> suffix
        cntVar = "stFastPush_cnt_" <> suffix
        baseVar = "stFastPush_base_" <> suffix
        dstVar = "stFastPush_dst_" <> suffix
        newVar = "stFastPush_new_" <> suffix
        curVar = "stFastPush_cur_" <> suffix
        kVar = "stFastPush_k_" <> suffix
        limInt = coerceGoExpr codegenStateRef modNameStr resLim.expr resLim.exprType TypeInt64
        toInit = if inclusive then limInt else GoBinOp "-" limInt (rawGo "int64(1)")
        arrBox = boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType
        doneBox = boxGoExpr codegenStateRef modNameStr resDone.expr resDone.exprType
        val32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags (Map.singleton stateLvl (GoVar curVar)) valExpr)
        guardCond = rawGo (arrVar <> ".Type == gopurs_runtime.TypeSTArray && " <> arrVar <> ".UnsafePtr != nil")
        kindAndBounds = rawGo ("(" <> stVar <> ".Kind == gopurs_runtime.STArrayEmptyKind || " <> stVar <> ".Kind == gopurs_runtime.STArrayInt32sKind) && "
          <> stateName <> " >= -2147483648 && " <> stateName <> " <= 2147483647 && " <> toVar <> " >= -2147483648 && " <> toVar <> " < 2147483647")
        fillBlock =
          [ GoAssign cntVar (rawGo ("int(" <> toVar <> " - " <> stateName <> " + 1)"))
          , GoAssign baseVar (rawGo ("len(" <> stVar <> ".Ints32)"))
          , GoIfElse (rawGo ("cap(" <> stVar <> ".Ints32) - " <> baseVar <> " < " <> cntVar))
              [ GoAssign newVar (rawGo ("make([]int32, " <> baseVar <> " + " <> cntVar <> ")"))
              , GoIfElse (rawGo (baseVar <> " > 0")) [ rawGo ("copy(" <> newVar <> ", " <> stVar <> ".Ints32)") ] []
              , GoMutate (stVar <> ".Ints32") (GoVar newVar)
              ]
              [ GoMutate (stVar <> ".Ints32") (rawGo (stVar <> ".Ints32[:" <> baseVar <> "+" <> cntVar <> "]")) ]
          , GoMutate (stVar <> ".Kind") (rawGo "gopurs_runtime.STArrayInt32sKind")
          , GoAssign dstVar (rawGo (stVar <> ".Ints32[" <> baseVar <> " : " <> baseVar <> "+" <> cntVar <> "]"))
          , GoAssign curVar (GoCall (GoVar "int32") [ GoVar stateName ])
          , GoForRange (kVar <> " := 0; " <> kVar <> " < len(" <> dstVar <> "); " <> kVar <> "++")
              [ GoMutate (dstVar <> "[" <> kVar <> "]") val32
              , GoMutate curVar (GoBinOp "+" (GoVar curVar) (rawGo "int32(1)"))
              ]
          ]
        stmts = flattenStmts resLim.stmts <> flattenStmts resArr.stmts <>
          [ GoAssign toVar toInit
          , GoAssign arrVar arrBox
          , GoIfElse guardCond
              [ GoAssign stVar (rawGo ("(*gopurs_runtime.STArray)(" <> arrVar <> ".UnsafePtr)"))
              , GoIfElse kindAndBounds
                  ([ GoIfElse (GoBinOp "<=" (GoVar stateName) (GoVar toVar)) fillBlock [] ]
                    <> flattenStmts resDone.stmts
                    <> [ GoReturn doneBox ])
                  []
              ] []
          ]
      pure { statements: stmts, nextId: resDone.nextId + 1 }
    _ -> Nothing

  emitFastSTPeekPoke _ _ _ _ p = case p.body of
    Branches [ Tuple cond (Done doneExpr) ]
      (BindAction _ mbLvl peekAction
        (Branches [ Tuple c1 b1, Tuple c2 b2 ] (Failure _))) -> do
      { limitExpr, inclusive } <- matchExit cond
      guard (absent stateLvl doneExpr)
      arrExpr1 <- case unwrapTcoExpr (stripDefer peekAction) of
        UncurriedEffectApp fn [ jf, nf, idxExpr, a ]
          | named "Data.Array.ST" "peekImpl" fn && isCanonicalJust jf && isCanonicalNothing nf && isLocal stateLvl idxExpr ->
            Just a
        _ -> Nothing
      guard (absent stateLvl arrExpr1)
      Tuple justBranch doneNothingExpr <-
        if isMaybeTag mbLvl "Just" c1 && isMaybeTag mbLvl "Nothing" c2 then case b2 of
          Done dn -> Just (Tuple b1 dn)
          _ -> Nothing
        else if isMaybeTag mbLvl "Nothing" c1 && isMaybeTag mbLvl "Just" c2 then case b1 of
          Done dn -> Just (Tuple b2 dn)
          _ -> Nothing
        else Nothing
      guard (absent stateLvl doneNothingExpr && absent mbLvl doneNothingExpr)
      Tuple newValExpr arrExpr2 <- case justBranch of
        BindAction _ pokeResLvl pokeAction (Loop nextExpr)
          | isStepPlusOne nextExpr && absent pokeResLvl nextExpr ->
            case unwrapTcoExpr (stripDefer pokeAction) of
              UncurriedEffectApp fn [ idxExpr, valExpr, a ]
                | named "Data.Array.ST" "pokeImpl" fn && isLocal stateLvl idxExpr ->
                  Just (Tuple valExpr a)
              _ -> Nothing
        _ -> Nothing
      guard (sameLocal arrExpr1 arrExpr2)
      let
        vLvl = Level (-999999)
        rewrittenVal = replaceJustField mbLvl vLvl newValExpr
      guard (absent mbLvl rewrittenVal)
      let mags = Map.fromFoldable [ Tuple stateLvl 31, Tuple vLvl 31 ]
      _ <- IndexedAddLanes.inlineInt32Expr mags (Map.fromFoldable [ Tuple stateLvl (GoVar "__i"), Tuple vLvl (GoVar "__v") ]) rewrittenVal
      let
        resLim = translate (childContext context Nothing) nextId limitExpr
        resArr = translate (childContext context Nothing) resLim.nextId arrExpr1
        resDone = translate (childContext context Nothing) resArr.nextId doneExpr
        resDoneN = translate (childContext context Nothing) resDone.nextId doneNothingExpr
        suffix = show resDoneN.nextId
        arrVar = "stFastPP_arr_" <> suffix
        toVar = "stFastPP_to_" <> suffix
        stVar = "stFastPP_st_" <> suffix
        sVar = "stFastPP_s_" <> suffix
        subVar = "stFastPP_sub_" <> suffix
        kVar = "stFastPP_k_" <> suffix
        vVar = "stFastPP_v_" <> suffix
        base32Var = "stFastPP_b_" <> suffix
        limInt = coerceGoExpr codegenStateRef modNameStr resLim.expr resLim.exprType TypeInt64
        toInit = if inclusive then limInt else GoBinOp "-" limInt (rawGo "int64(1)")
        arrBox = boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType
        doneBox = boxGoExpr codegenStateRef modNameStr resDone.expr resDone.exprType
        doneNBox = boxGoExpr codegenStateRef modNameStr resDoneN.expr resDoneN.exprType
        cVar = "stFastPP_c_" <> suffix
        mkVal32 idxExpr valExpr = fromMaybe (rawGo "int32(0)")
          (IndexedAddLanes.inlineInt32Expr mags (Map.fromFoldable [ Tuple stateLvl idxExpr, Tuple vLvl valExpr ]) rewrittenVal)
        idx32Off off =
          if off == 0 then GoBinOp "+" (GoVar base32Var) (GoCall (GoVar "int32") [ GoVar kVar ])
          else GoBinOp "+" (GoBinOp "+" (GoVar base32Var) (GoCall (GoVar "int32") [ GoVar kVar ])) (rawGo ("int32(" <> show off <> ")"))
        guardCond = rawGo (arrVar <> ".Type == gopurs_runtime.TypeSTArray && " <> arrVar <> ".UnsafePtr != nil")
        boundsCond = stateName <> " >= 0 && " <> stateName <> " <= 2147483647 && " <> toVar <> " >= -2147483648 && " <> toVar <> " < 2147483647"
        kind32AndBounds = rawGo (stVar <> ".Kind == gopurs_runtime.STArrayInt32sKind && " <> boundsCond)
        kind64AndBounds = rawGo (stVar <> ".Kind == gopurs_runtime.STArrayIntsKind && " <> boundsCond)
        constDelta = case unwrapTcoExpr rewrittenVal of
          PrimOp (Op2 (OpIntNum OpAdd) a b) -> case unwrapTcoExpr a, unwrapTcoExpr b of
            Local _ l, Lit (LitInt c) | l == vLvl -> Just c
            Lit (LitInt c), Local _ l | l == vLvl -> Just c
            _, _ -> Nothing
          PrimOp (Op2 (OpIntNum OpSubtract) a b) -> case unwrapTcoExpr a, unwrapTcoExpr b of
            Local _ l, Lit (LitInt c) | l == vLvl && c /= (-2147483648) -> Just (-c)
            _, _ -> Nothing
          _ -> Nothing
        loopSub is64 sliceExpr =
          case constDelta of
            Just delta ->
              if is64 then
                [ GoCall (GoSelector (GoVar "gopurs_runtime") "AddConstInt64Wrap32InPlace")
                    [ sliceExpr, GoCall (GoVar "int64") [ GoInt delta ] ]
                ]
              else
                [ GoCall (GoSelector (GoVar "gopurs_runtime") "AddConstInt32InPlace")
                    [ sliceExpr, GoCall (GoVar "int32") [ GoInt delta ] ]
                ]
            Nothing ->
              let
                e32 e = if is64 then GoCall (GoVar "int32") [ e ] else e
                w e = if is64 then GoCall (GoVar "int64") [ e ] else e
              in
              [ GoAssign subVar sliceExpr
              , GoAssign base32Var (GoCall (GoVar "int32") [ GoVar stateName ])
              , GoAssign kVar (GoInt 0)
              , GoForRange ("; " <> kVar <> " <= len(" <> subVar <> ")-4; " <> kVar <> " += 4")
                  [ GoAssign cVar (rawGo (subVar <> "[" <> kVar <> " : " <> kVar <> "+4]"))
                  , GoMutate (cVar <> "[0]") (w (mkVal32 (idx32Off 0) (e32 (rawGo (cVar <> "[0]")))))
                  , GoMutate (cVar <> "[1]") (w (mkVal32 (idx32Off 1) (e32 (rawGo (cVar <> "[1]")))))
                  , GoMutate (cVar <> "[2]") (w (mkVal32 (idx32Off 2) (e32 (rawGo (cVar <> "[2]")))))
                  , GoMutate (cVar <> "[3]") (w (mkVal32 (idx32Off 3) (e32 (rawGo (cVar <> "[3]")))))
                  ]
              , GoForRange ("; " <> kVar <> " < len(" <> subVar <> "); " <> kVar <> "++")
                  [ GoAssign vVar (rawGo (subVar <> "[" <> kVar <> "]"))
                  , GoMutate (subVar <> "[" <> kVar <> "]") (w (mkVal32 (idx32Off 0) (e32 (GoVar vVar))))
                  ]
              ]
        runFastKind is64 fieldName =
          [ GoIfElse (GoBinOp "<=" (GoVar stateName) (GoVar toVar))
              [ GoAssign sVar (rawGo (stVar <> "." <> fieldName))
              , GoIfElse (rawGo (toVar <> " < int64(len(" <> sVar <> "))"))
                  (loopSub is64 (rawGo (sVar <> "[" <> stateName <> " : " <> toVar <> "+1]")))
                  ([ GoIfElse (rawGo (stateName <> " < int64(len(" <> sVar <> "))"))
                       (loopSub is64 (rawGo (sVar <> "[" <> stateName <> ":]"))) []
                   ] <> flattenStmts resDoneN.stmts <> [ GoReturn doneNBox ])
              ] []
          ] <> flattenStmts resDone.stmts <> [ GoReturn doneBox ]
        stmts = flattenStmts resLim.stmts <> flattenStmts resArr.stmts <>
          [ GoAssign toVar toInit
          , GoAssign arrVar arrBox
          , GoIfElse guardCond
              [ GoAssign stVar (rawGo ("(*gopurs_runtime.STArray)(" <> arrVar <> ".UnsafePtr)"))
              , GoIfElse kind64AndBounds
                  (runFastKind true "Ints")
                  [ GoIfElse kind32AndBounds (runFastKind false "Ints32") [] ]
              ] []
          ]
      pure { statements: stmts, nextId: resDoneN.nextId + 1 }
    _ -> Nothing

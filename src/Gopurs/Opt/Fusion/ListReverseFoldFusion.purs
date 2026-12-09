module Gopurs.Opt.Fusion.ListReverseFoldFusion
  ( optimize
  ) where

import Prelude

import Control.Alt ((<|>))
import Control.Monad.State (State, evalState, get, put, runState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (class Foldable, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (occurrences)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Ref = Tuple (Maybe Ident) Level

type ReverseBuilder =
  { origName :: Ident
  , outerParams :: Array Ref
  , outerParamTypes :: Array ExprType
  , goLvl :: Level
  , goName :: Ident
  , goParams :: Array Ref
  , goParamTypes :: Array ExprType
  , goBody :: NeutralExpr
  , accIdx :: Int
  , suppliedArgs :: Array NeutralExpr
  , missingArity :: Int
  , totalArity :: Int
  , elemType :: ExprType
  }

type FusionState =
  { names :: { emitted :: Set String, source :: Set Ident }
  , nextId :: Int
  , helpers :: Array { name :: Ident, expr :: NeutralExpr }
  }

-- | General `foldl` <-> owned `List.reverse`-builder deforestation pass.
-- |
-- | Recognizes pure module-local list producers of the form:
-- |   f p1..pk = let rec go ... acc ... = ... in go ... Nil ...
-- | (including point-free partial applications like `f = go Nil`) where:
-- |   - `go` is strictly tail-recursive and pure (no Effect syntax),
-- |   - `acc` is seeded with `Data.List.Types.Nil`,
-- |   - `acc` never escapes non-tail positions,
-- |   - every recursive call updates `acc` solely to `acc` or `Cons item acc`,
-- |   - every non-`Fail` base exit returns `Data.List.reverse acc`.
-- |
-- | Because `List.reverse` restores FIFO emission order and `foldl` consumes
-- | that list left-to-right, `foldl step init (f args)` is observationally
-- | equivalent to threading `foldAcc` (seeded with `init`) directly through `go`,
-- | updating `foldAcc` via `step foldAcc item` at every `Cons item acc`, and
-- | returning `foldAcc` at every `List.reverse acc` exit — for ANY total, pure
-- | `step` (including non-commutative/non-associative folds and record folds).
-- |
-- | Synthesizes a specialized top-level helper `__gopurs_revfold_<f>_<n>` per
-- | matching call site, preserving `f` untouched for external or non-foldl callers.
optimize :: BackendModule -> BackendModule
optimize mod =
  let
    allBinds = Array.concatMap _.bindings mod.bindings
    builders = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple name expr) ->
        if Map.member name mod.foreign then Nothing
        else map (Tuple name) (recognizeBuilder name expr))
      allBinds
  in
    if Map.isEmpty builders then
      mod
    else
      let
        initSt =
          { names: WorkerNames.fromModule mod
          , nextId: 0
          , helpers: []
          }
        Tuple groups' finalSt = runState (traverse (rewriteGroup mod.name builders) mod.bindings) initSt
      in
        if Array.null finalSt.helpers then
          mod
        else
          let
            helperGroups = map (\h -> { recursive: false, bindings: [ Tuple h.name h.expr ] }) finalSt.helpers
          in
            mod { bindings = groups' <> helperGroups }

-- ---- 1. Producer recognition ----

recognizeBuilder :: Ident -> NeutralExpr -> Maybe ReverseBuilder
recognizeBuilder origName origExpr = do
  let outer = peelOuterAbs origExpr
  let outerArity = Array.length outer.params
  case strip outer.body of
    LetRec goLvl bindings entryExpr -> case NEA.toArray bindings of
      [ Tuple goName goAbs ] -> do
        let inner = peelOuterAbs goAbs
        let m = Array.length inner.params
        if m < 1 || m > 8 then Nothing else pure unit
        entry <- collectApp entryExpr
        case strip entry.head of
          Local (Just n) l | n == goName && l == goLvl -> pure unit
          _ -> Nothing
        let suppliedArgs = entry.args
        let missingArity = m - Array.length suppliedArgs
        let totalArity = outerArity + missingArity
        if missingArity < 0 || Array.null suppliedArgs || totalArity < 1 || totalArity > 8 then
          Nothing
        else pure unit
        if any hasEffectSyntax suppliedArgs || hasEffectSyntax inner.body || hasNestedLetRec inner.body then
          Nothing
        else pure unit
        let
          outerInfo = case annotation origExpr of
            Just ty -> peelFuncTypes outerArity ty
            Nothing -> { argTypes: Array.replicate outerArity Any, retType: Any }
          goInfo = case annotation goAbs of
            Just ty -> peelFuncTypes m ty
            Nothing -> { argTypes: Array.replicate m Any, retType: Any }
        accIdx <- Array.findMap
          (\i -> do
            seed <- Array.index suppliedArgs i
            if not (isNilExpr seed) then Nothing else pure unit
            Tuple _ accLvl <- Array.index inner.params i
            stats <- verifyBuilderBody goLvl goName m i accLvl inner.body
            if stats.consCount >= 1 && stats.exitCount >= 1 then Just i else Nothing)
          (Array.range 0 (Array.length suppliedArgs - 1))
        let
          accParamTy = fromMaybe Any (Array.index goInfo.argTypes accIdx)
          elemType = fromMaybe Any (extractListElemType accParamTy <|> extractListElemType goInfo.retType)
        Just
          { origName
          , outerParams: outer.params
          , outerParamTypes: outerInfo.argTypes
          , goLvl
          , goName
          , goParams: inner.params
          , goParamTypes: goInfo.argTypes
          , goBody: inner.body
          , accIdx
          , suppliedArgs
          , missingArity
          , totalArity
          , elemType
          }
      _ -> Nothing
    _ -> Nothing

verifyBuilderBody :: Level -> Ident -> Int -> Int -> Level -> NeutralExpr -> Maybe { consCount :: Int, exitCount :: Int }
verifyBuilderBody goLvl goName arity accIdx accLvl = goTail Map.empty
  where
  noForbidden tailConts e =
    not (mentionsLevel accLvl e)
      && not (mentionsLevel goLvl e)
      && Array.all (\kl -> not (mentionsLevel kl e)) (Array.fromFoldable (Map.keys tailConts))

  goTail tailConts expr = case strip expr of
    Fail _ -> Just { consCount: 0, exitCount: 0 }
    Branch cases fb -> do
      if any (\(Pair cond _) -> not (noForbidden tailConts cond)) cases then Nothing else pure unit
      armStats <- traverse (\(Pair _ b) -> goTail tailConts b) (NEA.toArray cases)
      fbStat <- goTail tailConts fb
      Just (foldl (\a b -> { consCount: a.consCount + b.consCount, exitCount: a.exitCount + b.exitCount }) fbStat armStats)
    Let _ lvl rhs body ->
      if lvl == accLvl || lvl == goLvl then Nothing
      else if noForbidden tailConts rhs then
        goTail tailConts body
      else
        -- Local tail-continuation thunk (e.g. pattern-guard fallback `let $pgfail_0 = \_ -> ...`).
        -- Admitted iff its body is tail-valid and every use of `lvl` in `body` is a saturated tail call.
        let peeled = peelOuterAbs rhs
        in
          if Array.null peeled.params || Array.any (\(Tuple _ pLvl) -> pLvl == accLvl || pLvl == goLvl || Map.member pLvl tailConts) peeled.params then
            Nothing
          else do
            kStats <- goTail tailConts peeled.body
            bStats <- goTail (Map.insert lvl (Array.length peeled.params) tailConts) body
            Just { consCount: kStats.consCount + bStats.consCount, exitCount: kStats.exitCount + bStats.exitCount }
    _ -> case collectApp expr of
      Just { head, args } -> case strip head of
        Local (Just name) lvl | name == goName && lvl == goLvl && Array.length args == arity -> do
          counts <- traverse
            (\(Tuple i arg) ->
              if i == accIdx then
                if isLocalLvl accLvl arg then Just 0
                else case matchConsExpr arg of
                  Just { item, tail } | isLocalLvl accLvl tail && noForbidden tailConts item -> Just 1
                  _ -> Nothing
              else if noForbidden tailConts arg then Just 0
              else Nothing)
            (Array.mapWithIndex Tuple args)
          Just { consCount: foldl (+) 0 counts, exitCount: 0 }
        Local _ lvl | Just kArity <- Map.lookup lvl tailConts, Array.length args == kArity ->
          if Array.all (noForbidden tailConts) args then Just { consCount: 0, exitCount: 0 }
          else Nothing
        _ -> case matchListReverse expr of
          Just revArg | isLocalLvl accLvl revArg -> Just { consCount: 0, exitCount: 1 }
          _ -> Nothing
      Nothing -> Nothing

-- ---- 2. Consumer call-site rewriting & worker synthesis ----

rewriteGroup
  :: ModuleName
  -> Map Ident ReverseBuilder
  -> { recursive :: Boolean, bindings :: Array (Tuple Ident NeutralExpr) }
  -> State FusionState { recursive :: Boolean, bindings :: Array (Tuple Ident NeutralExpr) }
rewriteGroup modName builders group = do
  bindings' <- traverse
    (\(Tuple name expr) ->
      if Map.member name builders then pure (Tuple name expr)
      else Tuple name <$> rewriteExpr modName builders expr)
    group.bindings
  pure (group { bindings = bindings' })

rewriteExpr :: ModuleName -> Map Ident ReverseBuilder -> NeutralExpr -> State FusionState NeutralExpr
rewriteExpr modName builders orig@(NeutralExpr syn) =
  case syn of
    -- Single-use `let xs = builder args in [EffectPure] (foldl step init xs)`
    Let mbIdent xsLvl rhs body -> do
      rhs' <- rewriteExpr modName builders rhs
      case tryFuseLet modName builders orig mbIdent xsLvl rhs' body of
        Just fuseAction -> fuseAction
        Nothing -> do
          body' <- rewriteExpr modName builders body
          pure (NeutralExpr (Let mbIdent xsLvl rhs' body'))
    _ -> case tryFuseDirect modName builders orig of
      Just fuseAction -> fuseAction
      Nothing -> NeutralExpr <$> traverse (rewriteExpr modName builders) syn

tryFuseLet
  :: ModuleName
  -> Map Ident ReverseBuilder
  -> NeutralExpr
  -> Maybe Ident
  -> Level
  -> NeutralExpr
  -> NeutralExpr
  -> Maybe (State FusionState NeutralExpr)
tryFuseLet modName builders _orig _mbIdent xsLvl rhs body = do
  if occurrences xsLvl body /= 1 then Nothing else pure unit
  { builder, callArgs } <- matchBuilderCall modName builders rhs
  case strip body of
    EffectPure inner -> do
      foldCall <- matchListFoldl inner
      if not (isLocalLvl xsLvl foldCall.source)
        || mentionsLevel xsLvl foldCall.step
        || mentionsLevel xsLvl foldCall.init then Nothing
      else pure unit
      let accTy = inferAccType inner foldCall
      spec <- analyzeStepAndInit foldCall.step foldCall.init accTy builder
      Just do
        fused <- synthesizeAndCall modName builder spec callArgs foldCall.init accTy
        pure (rewrapTyped body (NeutralExpr (EffectPure fused)))
    _ -> do
      foldCall <- matchListFoldl body
      if not (isLocalLvl xsLvl foldCall.source)
        || mentionsLevel xsLvl foldCall.step
        || mentionsLevel xsLvl foldCall.init then Nothing
      else pure unit
      let accTy = inferAccType body foldCall
      spec <- analyzeStepAndInit foldCall.step foldCall.init accTy builder
      Just (synthesizeAndCall modName builder spec callArgs foldCall.init accTy)

tryFuseDirect
  :: ModuleName
  -> Map Ident ReverseBuilder
  -> NeutralExpr
  -> Maybe (State FusionState NeutralExpr)
tryFuseDirect modName builders orig = do
  foldCall <- matchListFoldl orig
  { builder, callArgs } <- matchBuilderCall modName builders foldCall.source
  let accTy = inferAccType orig foldCall
  spec <- analyzeStepAndInit foldCall.step foldCall.init accTy builder
  Just do
    callArgs' <- traverse (rewriteExpr modName builders) callArgs
    init' <- rewriteExpr modName builders foldCall.init
    synthesizeAndCall modName builder spec callArgs' init' accTy

type StepSpec =
  { accLvl :: Level
  , elemLvl :: Level
  , stepBody :: NeutralExpr
  , freeLocals :: Array { ref :: Ref, ty :: ExprType }
  }

analyzeStepAndInit :: NeutralExpr -> NeutralExpr -> ExprType -> ReverseBuilder -> Maybe StepSpec
analyzeStepAndInit step init _accTy builder = do
  if hasEffectSyntax init || hasFailSyntax init then Nothing else pure unit
  let peeled = peelOuterAbs step
  case peeled.params of
    [ Tuple _ accLvl, Tuple _ elemLvl ] -> do
      if not (isTotalPureStep peeled.body) then Nothing else pure unit
      let bound = Set.fromFoldable [ accLvl, elemLvl ]
      let freeLocals = collectFreeLocals bound peeled.body
      -- Keep synthesized worker within gopurs's 10-arg native uncurried limit.
      if builder.totalArity + 1 + Array.length freeLocals > 9 then Nothing else pure unit
      Just { accLvl, elemLvl, stepBody: peeled.body, freeLocals }
    _ -> Nothing

synthesizeAndCall
  :: ModuleName
  -> ReverseBuilder
  -> StepSpec
  -> Array NeutralExpr
  -> NeutralExpr
  -> ExprType
  -> State FusionState NeutralExpr
synthesizeAndCall modName builder spec callArgs initExpr accTy = do
  st <- get
  let workerName = WorkerNames.fresh "__gopurs_revfold_" builder.origName st.names
  let { workerExpr, helperType } = buildFusedWorker builder spec accTy
  put
    { names: WorkerNames.reserve workerName st.names
    , nextId: st.nextId + 1
    , helpers: Array.snoc st.helpers { name: workerName, expr: workerExpr }
    }
  let
    capArgs = map (\fl -> wrapTyped fl.ty (NeutralExpr (Local (fstTuple fl.ref) (snd fl.ref)))) spec.freeLocals
    allCallArgs = capArgs <> callArgs <> [ initExpr ]
    workerVar = NeutralExpr (Typed helperType (NeutralExpr (Var (Qualified (Just modName) workerName))))
  pure (wrapTyped accTy (rebuildApp workerVar allCallArgs))
  where
  fstTuple (Tuple a _) = a

buildFusedWorker
  :: ReverseBuilder
  -> StepSpec
  -> ExprType
  -> { workerExpr :: NeutralExpr, helperType :: ExprType }
buildFusedWorker builder spec accTy = evalState go 1
  where
  freshLvl :: State Int Level
  freshLvl = do
    n <- get
    put (n + 1)
    pure (Level n)

  go :: State Int { workerExpr :: NeutralExpr, helperType :: ExprType }
  go = do
    -- Allocate fresh helper parameters: captured locals <> outerParams <> extraParams <> [init]
    capEntries <- traverse
      (\fl -> do
        l <- freshLvl
        let ref = Tuple (fstTuple fl.ref) l
        pure { oldLvl: snd fl.ref, ref, ty: fl.ty, expr: wrapTyped fl.ty (NeutralExpr (Local (fstTuple fl.ref) l)) })
      spec.freeLocals
    outerEntries <- traverse
      (\(Tuple (Tuple mbName oldLvl) ty) -> do
        l <- freshLvl
        let ref = Tuple mbName l
        pure { oldLvl, ref, ty, expr: wrapTyped ty (NeutralExpr (Local mbName l)) })
      (Array.zip builder.outerParams builder.outerParamTypes)
    let suppliedLen = Array.length builder.suppliedArgs
    let extraParamTypes = Array.drop suppliedLen builder.goParamTypes
    extraEntries <- traverse
      (\(Tuple i ty) -> do
        l <- freshLvl
        let mbName = Just (Ident ("__rf_arg_" <> show i))
        let ref = Tuple mbName l
        pure { ref, ty, expr: wrapTyped ty (NeutralExpr (Local mbName l)) })
      (Array.mapWithIndex Tuple extraParamTypes)
    initLvl <- freshLvl
    let initRef = Tuple (Just (Ident "__rf_init")) initLvl
    let initLocalExpr = wrapTyped accTy (NeutralExpr (Local (Just (Ident "__rf_init")) initLvl))

    -- Allocate fresh LetRec loop binder and loop parameters
    newGoLvl <- freshLvl
    let newGoParamTypes = Array.mapWithIndex (\j ty -> if j == builder.accIdx then accTy else ty) builder.goParamTypes
    goParamEntries <- traverse
      (\(Tuple j (Tuple (Tuple mbName oldLvl) ty)) -> do
        l <- freshLvl
        let ref = Tuple mbName l
        pure { idx: j, oldLvl, ref, ty, expr: wrapTyped ty (NeutralExpr (Local mbName l)) })
      (Array.mapWithIndex Tuple (Array.zip builder.goParams newGoParamTypes))

    let
      oldAccLvl = fromMaybe (Level (-1)) (map snd (Array.index builder.goParams builder.accIdx))
      newAccExpr = fromMaybe initLocalExpr (map _.expr (Array.index goParamEntries builder.accIdx))
      outerSubst = Map.fromFoldable (map (\e -> Tuple e.oldLvl e.expr) outerEntries)
      capSubst = Map.fromFoldable (map (\e -> Tuple e.oldLvl e.expr) capEntries)
      goNonAccSubst = Map.fromFoldable $ Array.mapMaybe
        (\e -> if e.idx == builder.accIdx then Nothing else Just (Tuple e.oldLvl e.expr))
        goParamEntries
      bodySubst = Map.union goNonAccSubst outerSubst
      newGoType = Func newGoParamTypes accTy
      newGoVar = NeutralExpr (Typed newGoType (NeutralExpr (Local (Just builder.goName) newGoLvl)))

    -- Rewrite loop body
    newGoBody <- rewriteTailBody
      { oldGoLvl: builder.goLvl
      , goName: builder.goName
      , arity: Array.length builder.goParams
      , accIdx: builder.accIdx
      , oldAccLvl
      , newGoVar
      , newAccExpr
      , accTy
      , elemType: builder.elemType
      , stepAccLvl: spec.accLvl
      , stepElemLvl: spec.elemLvl
      , stepBody: spec.stepBody
      , capSubst
      }
      bodySubst
      builder.goBody

    -- Rewrite supplied initial args (replacing accIdx Nil with __rf_init) + append extra args
    rewrittenSupplied <- traverse
      (\(Tuple i arg) ->
        if i == builder.accIdx then pure initLocalExpr
        else substAndFreshen outerSubst arg)
      (Array.mapWithIndex Tuple builder.suppliedArgs)
    let allInitArgs = rewrittenSupplied <> map _.expr extraEntries

    let
      goParamsRefs = map _.ref goParamEntries
      goAbs = case NEA.fromArray goParamsRefs of
        Just ps -> NeutralExpr (Typed newGoType (NeutralExpr (Abs ps (wrapTyped accTy newGoBody))))
        Nothing -> wrapTyped accTy newGoBody
      entryCall = wrapTyped accTy (rebuildApp newGoVar allInitArgs)
      letRecExpr = wrapTyped accTy (NeutralExpr (LetRec newGoLvl (NEA.singleton (Tuple builder.goName goAbs)) entryCall))
      helperParams = map _.ref capEntries <> map _.ref outerEntries <> map _.ref extraEntries <> [ initRef ]
      helperParamTypes = map _.ty capEntries <> map _.ty outerEntries <> map _.ty extraEntries <> [ accTy ]
      helperType = Func helperParamTypes accTy
      workerExpr = case NEA.fromArray helperParams of
        Just ps -> NeutralExpr (Typed helperType (NeutralExpr (Abs ps letRecExpr)))
        Nothing -> letRecExpr

    pure { workerExpr, helperType }

  fstTuple (Tuple a _) = a

type RewriteTailEnv =
  { oldGoLvl :: Level
  , goName :: Ident
  , arity :: Int
  , accIdx :: Int
  , oldAccLvl :: Level
  , newGoVar :: NeutralExpr
  , newAccExpr :: NeutralExpr
  , accTy :: ExprType
  , elemType :: ExprType
  , stepAccLvl :: Level
  , stepElemLvl :: Level
  , stepBody :: NeutralExpr
  , capSubst :: Map Level NeutralExpr
  }

type TailContInfo =
  { newLvl :: Level
  , mbIdent :: Maybe Ident
  , arity :: Int
  , fnType :: ExprType
  }

rewriteTailBody :: RewriteTailEnv -> Map Level NeutralExpr -> NeutralExpr -> State Int NeutralExpr
rewriteTailBody env = goTail Map.empty
  where
  freshLvl :: State Int Level
  freshLvl = do
    n <- get
    put (n + 1)
    pure (Level n)

  mentionsAnyTailCont :: Map Level TailContInfo -> NeutralExpr -> Boolean
  mentionsAnyTailCont tcs e =
    mentionsLevel env.oldAccLvl e
      || mentionsLevel env.oldGoLvl e
      || Array.any (\kl -> mentionsLevel kl e) (Array.fromFoldable (Map.keys tcs))

  goTail :: Map Level TailContInfo -> Map Level NeutralExpr -> NeutralExpr -> State Int NeutralExpr
  goTail tailConts subst expr = case strip expr of
    Fail msg -> pure (NeutralExpr (Fail msg))
    Branch cases fb -> do
      cases' <- traverse
        (\(Pair cond armBody) -> do
          cond' <- substAndFreshen subst cond
          armBody' <- goTail tailConts subst armBody
          pure (Pair cond' armBody'))
        cases
      fb' <- goTail tailConts subst fb
      pure (wrapTyped env.accTy (NeutralExpr (Branch cases' fb')))
    Let mbIdent lvl rhs body ->
      if mentionsAnyTailCont tailConts rhs then do
        -- Rewrite local tail-continuation thunk so its return type becomes `env.accTy`.
        let peeled = peelOuterAbs rhs
        let kArity = Array.length peeled.params
        let
          kParamTypes = case annotation rhs of
            Just ty -> (peelFuncTypes kArity ty).argTypes
            Nothing -> Array.replicate kArity Any
        kParamEntries <- traverse
          (\(Tuple (Tuple pIdent pOldLvl) pTy) -> do
            pNewLvl <- freshLvl
            pure { oldLvl: pOldLvl, ref: Tuple pIdent pNewLvl, expr: wrapTyped pTy (NeutralExpr (Local pIdent pNewLvl)) })
          (Array.zip peeled.params kParamTypes)
        let substK = foldl (\m e -> Map.insert e.oldLvl e.expr m) subst kParamEntries
        kBody' <- goTail tailConts substK peeled.body
        let kFnType = Func kParamTypes env.accTy
        let
          rhs' = case NEA.fromArray (map _.ref kParamEntries) of
            Just ps -> NeutralExpr (Typed kFnType (NeutralExpr (Abs ps (wrapTyped env.accTy kBody'))))
            Nothing -> wrapTyped env.accTy kBody'
        lvl' <- freshLvl
        let tailConts' = Map.insert lvl { newLvl: lvl', mbIdent, arity: kArity, fnType: kFnType } tailConts
        let subst' = Map.insert lvl (NeutralExpr (Typed kFnType (NeutralExpr (Local mbIdent lvl')))) subst
        body' <- goTail tailConts' subst' body
        pure (wrapTyped env.accTy (NeutralExpr (Let mbIdent lvl' rhs' body')))
      else do
        rhs' <- substAndFreshen subst rhs
        lvl' <- freshLvl
        let rhsTy = fromMaybe Any (annotation rhs)
        let subst' = Map.insert lvl (wrapTyped rhsTy (NeutralExpr (Local mbIdent lvl'))) subst
        body' <- goTail tailConts subst' body
        pure (wrapTyped env.accTy (NeutralExpr (Let mbIdent lvl' rhs' body')))
    _ -> case collectApp expr of
      Just { head, args } -> case strip head of
        Local (Just name) lvl | name == env.goName && lvl == env.oldGoLvl && Array.length args == env.arity -> do
          newArgs <- traverse
            (\(Tuple i arg) ->
              if i == env.accIdx then
                if isLocalLvl env.oldAccLvl arg then pure env.newAccExpr
                else case matchConsExpr arg of
                  Just { item } -> do
                    item' <- substAndFreshen subst item
                    itemLvl <- freshLvl
                    let itemTy = fromMaybe env.elemType (annotation item')
                    let itemLocal = wrapTyped itemTy (NeutralExpr (Local (Just (Ident "__rf_item")) itemLvl))
                    let
                      stepSubst = Map.insert env.stepAccLvl env.newAccExpr
                        (Map.insert env.stepElemLvl itemLocal env.capSubst)
                    stepped <- substAndFreshen stepSubst env.stepBody
                    pure (wrapTyped env.accTy (NeutralExpr (Let (Just (Ident "__rf_item")) itemLvl item' (wrapTyped env.accTy stepped))))
                  Nothing -> substAndFreshen subst arg
              else substAndFreshen subst arg)
            (Array.mapWithIndex Tuple args)
          pure (wrapTyped env.accTy (rebuildApp env.newGoVar newArgs))
        Local _ lvl | Just kc <- Map.lookup lvl tailConts, Array.length args == kc.arity -> do
          args' <- traverse (substAndFreshen subst) args
          let kVar = NeutralExpr (Typed kc.fnType (NeutralExpr (Local kc.mbIdent kc.newLvl)))
          pure (wrapTyped env.accTy (rebuildApp kVar args'))
        _ -> case matchListReverse expr of
          Just revArg | isLocalLvl env.oldAccLvl revArg -> pure env.newAccExpr
          _ -> substAndFreshen subst expr
      Nothing -> substAndFreshen subst expr

-- Substitute mapped free levels AND freshen every bound local level inside `expr`.
substAndFreshen :: Map Level NeutralExpr -> NeutralExpr -> State Int NeutralExpr
substAndFreshen subst (NeutralExpr syn) = case syn of
  Local _ lvl ->
    case Map.lookup lvl subst of
      Just rep -> pure rep
      Nothing -> pure (NeutralExpr syn)
  Abs refs body -> do
    renamed <- traverse renameRef refs
    let subst' = foldl (\m (Tuple (Tuple _ old) (Tuple mbN newL)) -> Map.insert old (NeutralExpr (Local mbN newL)) m) subst (NEA.zip refs renamed)
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (Abs renamed body'))
  UncurriedAbs refs body -> do
    renamed <- traverse renameRef refs
    let subst' = foldl (\m (Tuple (Tuple _ old) (Tuple mbN newL)) -> Map.insert old (NeutralExpr (Local mbN newL)) m) subst (Array.zip refs renamed)
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (UncurriedAbs renamed body'))
  UncurriedEffectAbs refs body -> do
    renamed <- traverse renameRef refs
    let subst' = foldl (\m (Tuple (Tuple _ old) (Tuple mbN newL)) -> Map.insert old (NeutralExpr (Local mbN newL)) m) subst (Array.zip refs renamed)
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (UncurriedEffectAbs renamed body'))
  Let mbIdent lvl val body -> do
    val' <- substAndFreshen subst val
    lvl' <- freshLvl
    let subst' = Map.insert lvl (NeutralExpr (Local mbIdent lvl')) subst
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (Let mbIdent lvl' val' body'))
  EffectBind mbIdent lvl val body -> do
    val' <- substAndFreshen subst val
    lvl' <- freshLvl
    let subst' = Map.insert lvl (NeutralExpr (Local mbIdent lvl')) subst
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (EffectBind mbIdent lvl' val' body'))
  LetRec baseLvl binds body -> do
    let arr = NEA.toArray binds
    let n = Array.length arr
    newBase <- allocContiguous n
    let
      subst' = foldl
        (\m (Tuple i (Tuple ident _)) ->
          Map.insert (Level (unwrapLevel baseLvl + i)) (NeutralExpr (Local (Just ident) (Level (newBase + i)))) m)
        subst
        (Array.mapWithIndex Tuple arr)
    binds' <- traverse (\(Tuple ident v) -> Tuple ident <$> substAndFreshen subst' v) binds
    body' <- substAndFreshen subst' body
    pure (NeutralExpr (LetRec (Level newBase) binds' body'))
  _ -> NeutralExpr <$> traverse (substAndFreshen subst) syn
  where
  freshLvl :: State Int Level
  freshLvl = do
    n <- get
    put (n + 1)
    pure (Level n)

  allocContiguous :: Int -> State Int Int
  allocContiguous count = do
    n <- get
    put (n + count)
    pure n

  renameRef :: Ref -> State Int Ref
  renameRef (Tuple ident _) = Tuple ident <$> freshLvl

  unwrapLevel (Level n) = n

-- ---- 3. Pattern matchers & purity / scope helpers ----

strip :: NeutralExpr -> BackendSyntax NeutralExpr
strip (NeutralExpr syn) = case syn of
  Typed _ inner -> strip inner
  Syn.TypeApp inner _ -> strip inner
  _ -> syn

annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing

wrapTyped :: ExprType -> NeutralExpr -> NeutralExpr
wrapTyped Any e = e
wrapTyped ty e = NeutralExpr (Typed ty e)

rewrapTyped :: NeutralExpr -> NeutralExpr -> NeutralExpr
rewrapTyped (NeutralExpr (Typed ty _)) inner = NeutralExpr (Typed ty inner)
rewrapTyped _ inner = inner

peelOuterAbs :: NeutralExpr -> { params :: Array Ref, body :: NeutralExpr }
peelOuterAbs expr = case strip expr of
  Abs refs body ->
    let rest = peelOuterAbs body
    in { params: NEA.toArray refs <> rest.params, body: rest.body }
  _ -> { params: [], body: expr }

peelFuncTypes :: Int -> ExprType -> { argTypes :: Array ExprType, retType :: ExprType }
peelFuncTypes = go []
  where
  go acc remaining ty
    | remaining <= 0 = { argTypes: acc, retType: ty }
    | otherwise = case ty of
        Func args ret ->
          let n = Array.length args
          in if n <= remaining then go (acc <> args) (remaining - n) ret
             else { argTypes: acc <> Array.take remaining args, retType: Func (Array.drop remaining args) ret }
        _ -> { argTypes: acc <> Array.replicate remaining Any, retType: Any }

collectApp :: NeutralExpr -> Maybe { head :: NeutralExpr, args :: Array NeutralExpr }
collectApp expr = case strip expr of
  App fn args -> case collectApp fn of
    Just prior -> Just { head: prior.head, args: prior.args <> NEA.toArray args }
    Nothing -> Just { head: fn, args: NEA.toArray args }
  _ -> Nothing

rebuildApp :: NeutralExpr -> Array NeutralExpr -> NeutralExpr
rebuildApp head args = case NEA.fromArray args of
  Just nonEmpty -> NeutralExpr (App head nonEmpty)
  Nothing -> head

isQual :: String -> String -> NeutralExpr -> Boolean
isQual modStr nameStr expr = case strip expr of
  Var (Qualified (Just (ModuleName m)) (Ident n)) -> m == modStr && n == nameStr
  _ -> false

isQualPrefix :: String -> String -> NeutralExpr -> Boolean
isQualPrefix modStr baseName expr = case strip expr of
  Var (Qualified (Just (ModuleName m)) (Ident n)) ->
    m == modStr && (n == baseName || String.indexOf (Pattern (baseName <> "__")) n == Just 0)
  _ -> false

isLocalLvl :: Level -> NeutralExpr -> Boolean
isLocalLvl target expr = case strip expr of
  Local _ lvl -> lvl == target
  _ -> false

isNilExpr :: NeutralExpr -> Boolean
isNilExpr expr = case strip expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Nil")) _ _ _ fields ->
    Array.null fields
  Var (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Nil")) -> true
  _ -> false

matchConsExpr :: NeutralExpr -> Maybe { item :: NeutralExpr, tail :: NeutralExpr }
matchConsExpr expr = case strip expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Cons")) _ _ _ [ Tuple _ item, Tuple _ tail ] ->
    Just { item, tail }
  _ -> case collectApp expr of
    Just { head, args: [ item, tail ] } | isQual "Data.List.Types" "Cons" head ->
      Just { item, tail }
    _ -> Nothing

matchListReverse :: NeutralExpr -> Maybe NeutralExpr
matchListReverse expr = case collectApp expr of
  Just { head, args: [ arg ] } | isQualPrefix "Data.List" "reverse" head -> Just arg
  _ -> Nothing

matchListFoldl :: NeutralExpr -> Maybe { step :: NeutralExpr, init :: NeutralExpr, source :: NeutralExpr }
matchListFoldl expr = do
  { head, args } <- collectApp expr
  case strip head, args of
    Accessor dict (GetProp "foldl"), [ step, init, source ]
      | isQual "Data.List.Types" "foldableList" dict ->
          Just { step, init, source }
    _, [ dict, step, init, source ]
      | isQualPrefix "Data.Foldable" "foldl" head && isQual "Data.List.Types" "foldableList" dict ->
          Just { step, init, source }
    _, [ step, init, source ]
      | isQualPrefix "Data.List" "foldl" head || isQualPrefix "Data.List.Types" "foldl" head ->
          Just { step, init, source }
    _, _ -> Nothing

matchBuilderCall
  :: ModuleName
  -> Map Ident ReverseBuilder
  -> NeutralExpr
  -> Maybe { builder :: ReverseBuilder, callArgs :: Array NeutralExpr }
matchBuilderCall modName builders expr = do
  { head, args } <- collectApp expr
  ident <- case strip head of
    Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just modName -> Just name
    _ -> Nothing
  builder <- Map.lookup ident builders
  if Array.length args == builder.totalArity then Just { builder, callArgs: args }
  else Nothing

extractListElemType :: ExprType -> Maybe ExprType
extractListElemType = case _ of
  ADT "Data.List.Types.List" _ [ elem ] -> Just elem
  ADT _ [ "Data", "List", "Types", "List" ] [ elem ] -> Just elem
  _ -> Nothing

inferAccType :: NeutralExpr -> { step :: NeutralExpr, init :: NeutralExpr, source :: NeutralExpr } -> ExprType
inferAccType foldExpr foldCall =
  let
    fromFold = annotation foldExpr
    fromInit = annotation foldCall.init
    fromStep = case annotation foldCall.step of
      Just (Func args _) -> Array.head args
      _ -> Nothing
  in
    fromMaybe Any (pickConcrete fromFold <|> pickConcrete fromInit <|> pickConcrete fromStep)
  where
  pickConcrete = case _ of
    Just Any -> Nothing
    Just (TypeVar _) -> Nothing
    other -> other

hasEffectSyntax :: NeutralExpr -> Boolean
hasEffectSyntax (NeutralExpr syn) = case syn of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  EffectDefer _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  UncurriedEffectAbs _ _ -> true
  _ -> any hasEffectSyntax syn

hasFailSyntax :: NeutralExpr -> Boolean
hasFailSyntax (NeutralExpr syn) = case syn of
  Fail _ -> true
  _ -> any hasFailSyntax syn

hasNestedLetRec :: NeutralExpr -> Boolean
hasNestedLetRec (NeutralExpr syn) = case syn of
  LetRec _ _ _ -> true
  _ -> any hasNestedLetRec syn

mentionsLevel :: Level -> NeutralExpr -> Boolean
mentionsLevel target = go
  where
  bindsTarget :: forall f. Foldable f => f Ref -> Boolean
  bindsTarget = any (\(Tuple _ l) -> l == target)

  go (NeutralExpr syn) = case syn of
    Local _ l -> l == target
    Abs refs b -> if bindsTarget refs then false else go b
    UncurriedAbs refs b -> if bindsTarget refs then false else go b
    UncurriedEffectAbs refs b -> if bindsTarget refs then false else go b
    Let _ l v b -> go v || (if l == target then false else go b)
    EffectBind _ l v b -> go v || (if l == target then false else go b)
    LetRec (Level base) bs b ->
      let
        n = NEA.length bs
        Level t = target
      in if t >= base && t < base + n then false
         else any (go <<< snd) bs || go b
    _ -> any go syn

-- Strict totality + purity proof for `step`: admits only expressions guaranteed
-- not to perform Effects, throw Fail, or diverge, so evaluating `step` eagerly
-- during list construction is observationally identical to folding after reverse.
isTotalPureStep :: NeutralExpr -> Boolean
isTotalPureStep expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  Lit (LitArray xs) -> Array.all isTotalPureStep xs
  Lit (LitRecord props) -> Array.all (\(Prop _ v) -> isTotalPureStep v) props
  PrimOp op -> allInOp op
  Accessor base _ -> isTotalPureStep base
  CtorSaturated _ _ _ _ fields -> Array.all (isTotalPureStep <<< snd) fields
  Update base props -> isTotalPureStep base && Array.all (\(Prop _ v) -> isTotalPureStep v) props
  Let _ _ val body -> isTotalPureStep val && isTotalPureStep body
  Branch cases fb ->
    Array.all (\(Pair c b) -> isTotalPureStep c && isTotalPureStep b) (NEA.toArray cases)
      && isTotalPureStep fb
  UncurriedApp fn args -> isKnownTotalStdlibFn fn && Array.all isTotalPureStep args
  App _ _ -> case collectApp expr of
    Just { head, args } -> isKnownTotalStdlibCall head args && Array.all isTotalPureStep args
    Nothing -> false
  _ -> false
  where
  allInOp op = not (any (not <<< isTotalPureStep) op)

isKnownTotalStdlibFn :: NeutralExpr -> Boolean
isKnownTotalStdlibFn fn = case strip fn of
  Var (Qualified (Just (ModuleName m)) (Ident n)) ->
    (m == "Data.EuclideanRing" && (n == "intMod" || n == "intDiv"))
      || (m == "Data.Semiring" && (n == "intAdd" || n == "intMul"))
      || (m == "Data.Ring" && n == "intSub")
      || (m == "Data.Int.Bits" && (n == "and" || n == "or" || n == "xor" || n == "shl" || n == "shr" || n == "zshr" || n == "complement"))
      || (m == "Data.Ord" && (n == "lessThan" || n == "greaterThan" || n == "lessThanOrEq" || n == "greaterThanOrEq" || n == "min" || n == "max"))
      || (m == "Data.Eq" && (n == "eqIntImpl" || n == "eqStringImpl" || n == "eqBooleanImpl"))
  Accessor dict (GetProp prop) ->
    (isQual "Data.EuclideanRing" "euclideanRingInt" dict && (prop == "mod" || prop == "div"))
      || (isQual "Data.Semiring" "semiringInt" dict && (prop == "add" || prop == "mul"))
      || (isQual "Data.Ring" "ringInt" dict && prop == "sub")
  _ -> false

isKnownTotalStdlibCall :: NeutralExpr -> Array NeutralExpr -> Boolean
isKnownTotalStdlibCall head args =
  isKnownTotalStdlibFn head
    || case strip head, args of
        Var (Qualified (Just (ModuleName "Data.EuclideanRing")) (Ident n)), [ dict, _, _ ]
          | (n == "mod" || n == "div") && isQual "Data.EuclideanRing" "euclideanRingInt" dict -> true
        Var (Qualified (Just (ModuleName "Data.Semiring")) (Ident n)), [ dict, _, _ ]
          | (n == "add" || n == "mul") && isQual "Data.Semiring" "semiringInt" dict -> true
        Var (Qualified (Just (ModuleName "Data.Ring")) (Ident "sub")), [ dict, _, _ ]
          | isQual "Data.Ring" "ringInt" dict -> true
        _, _ -> false

collectFreeLocals :: Set Level -> NeutralExpr -> Array { ref :: Ref, ty :: ExprType }
collectFreeLocals initialBound expr =
  Array.fromFoldable (Map.values (go initialBound Any Map.empty expr))
  where
  go :: Set Level -> ExprType -> Map Level { ref :: Ref, ty :: ExprType } -> NeutralExpr -> Map Level { ref :: Ref, ty :: ExprType }
  go bound hint acc (NeutralExpr syn) = case syn of
    Typed ty inner -> go bound ty acc inner
    Syn.TypeApp inner _ -> go bound hint acc inner
    Local mbIdent lvl ->
      if Set.member lvl bound then acc
      else case Map.lookup lvl acc of
        Just existing | existing.ty /= Any -> acc
        _ -> Map.insert lvl { ref: Tuple mbIdent lvl, ty: hint } acc
    Let _ lvl val body ->
      let acc1 = go bound Any acc val
      in go (Set.insert lvl bound) hint acc1 body
    EffectBind _ lvl val body ->
      let acc1 = go bound Any acc val
      in go (Set.insert lvl bound) hint acc1 body
    Abs refs body ->
      let bound' = foldl (\s (Tuple _ l) -> Set.insert l s) bound refs
      in go bound' Any acc body
    UncurriedAbs refs body ->
      let bound' = foldl (\s (Tuple _ l) -> Set.insert l s) bound refs
      in go bound' Any acc body
    UncurriedEffectAbs refs body ->
      let bound' = foldl (\s (Tuple _ l) -> Set.insert l s) bound refs
      in go bound' Any acc body
    _ -> foldl (go bound Any) acc syn

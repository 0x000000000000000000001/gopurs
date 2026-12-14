module Gopurs.Opt.Calls.RecursiveEtaExpand.ArityPromotion
  ( inlineSingleUseDestructuredHelpers
  , promoteLocalLetRecBinding
  , promoteTopLevelRec
  , pruneAlwaysCtorBinding
  ) where

import Prelude
import Control.Alternative (guard)
import Control.Monad.State (State, evalState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, hasRecursion, maximumLevel, substitute)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Gopurs.Opt.Calls.RecursiveEtaExpand.CaseFusion (applyIntoLetLambda, isConcreteType, isTagMatchOn)
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (PromotedWorker, collectApp, exprSizeExceeds, freshLevel, isPureHoistable, isPureRhs, isPureTrivial, mapBindings, mentionsAnyLevel, peelOuterAbs, rebuildApp, rewrapTyped)
import Gopurs.Opt.IrSyntax (annotation, strip)

-- Determine how many uniform trailing `Abs` parameters `body` accepts through
-- `Branch`, pure `Let`, and `LetRec` wrappers.
trailingAbsArity :: NeutralExpr -> Maybe Int
trailingAbsArity = go 0
  where
  go depth expr
    | depth > 24 = Nothing
    | otherwise = case strip expr of
        Abs refs inner ->
          let n = NEA.length refs
          in Just (n + fromMaybe 0 (go (depth + 1) inner))
        Branch cases fb ->
          let
            branches = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb
            isNonFail b = case strip b of
              Fail _ -> false
              _ -> true
            nonFail = Array.filter isNonFail branches
          in
            if Array.null nonFail then Nothing
            else case traverse (go (depth + 1)) nonFail of
              Just arities -> case Array.uncons arities of
                Just { head, tail } ->
                  let m = foldl min head tail
                  in if m >= 1 then Just m else Nothing
                Nothing -> Nothing
              Nothing -> Nothing
        Let _ _ rhs inner | isPureRhs rhs -> go (depth + 1) inner
        LetRec _ _ inner -> go (depth + 1) inner
        _ -> Nothing
-- Extract parameter types from the first concrete `Abs` chain at the trailing
-- positions (using TAST `Typed (Func ...)` annotations) so promoted workers
-- receive concrete Go types (e.g. `int64`, `string`, native Go record structs).
extractTrailingTypes :: Int -> NeutralExpr -> { argTypes :: Array ExprType, retType :: ExprType }
extractTrailingTypes needed expr =
  let found = findFirst expr
  in
    { argTypes: Array.mapWithIndex (\i _ -> fromMaybe Any (Array.index found.argTypes i)) (Array.replicate needed unit)
    , retType: found.retType
    }
  where
  peelFunc n ty = case ty of
    ForAll _ inner -> peelFunc n inner
    Func args ret ->
      if Array.length args >= n then
        { argTypes: Array.take n args
        , retType:
            let rem = Array.drop n args
            in if Array.null rem then ret else Func rem ret
        }
      else
        let rest = peelFunc (n - Array.length args) ret
        in { argTypes: args <> rest.argTypes, retType: rest.retType }
    _ -> { argTypes: [], retType: Any }
  findFirst e = case strip e of
    Abs _ _ -> case annotation e of
      Just ty -> peelFunc needed ty
      Nothing -> { argTypes: [], retType: Any }
    Branch cases fb ->
      let candidates = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb
          good = Array.findMap (\b ->
            case strip b of
              Fail _ -> Nothing
              _ ->
                let r = findFirst b
                in if Array.any isConcreteType r.argTypes then Just r else Nothing) candidates
          fallback = case Array.head candidates of
            Just b -> findFirst b
            Nothing -> { argTypes: [], retType: Any }
      in fromMaybe fallback good
    Let _ _ _ inner -> findFirst inner
    LetRec _ _ inner -> findFirst inner
    _ -> { argTypes: [], retType: Any }
mentionsGroupMember :: ModuleName -> Set.Set Ident -> NeutralExpr -> Boolean
mentionsGroupMember modName targets (NeutralExpr syn) = case syn of
  Var (Qualified (Just m) ident) -> m == modName && Set.member ident targets
  _ -> Syn.anySyntaxChild (mentionsGroupMember modName targets) syn
peelExactFuncArgs :: Int -> ExprType -> { argTypes :: Array ExprType, restType :: ExprType }
peelExactFuncArgs n ty
  | n <= 0 = { argTypes: [], restType: ty }
  | otherwise = case ty of
      ForAll _ inner -> peelExactFuncArgs n inner
      Func args ret ->
        if Array.length args >= n then
          let rem = Array.drop n args
          in { argTypes: Array.take n args, restType: if Array.null rem then ret else Func rem ret }
        else
          let sub = peelExactFuncArgs (n - Array.length args) ret
          in { argTypes: args <> sub.argTypes, restType: sub.restType }
      _ -> { argTypes: Array.replicate n Any, restType: Any }
-- Push `extraArgs` (fresh `Local` expressions) down through `Branch`, pure `Let`,
-- `LetRec`, and beta-reduce each leaf's trailing `Abs`.
etaApplyBody :: NeutralExpr -> Array NeutralExpr -> State Int NeutralExpr
etaApplyBody expr extraArgs
  | Array.null extraArgs = pure expr
  | otherwise = case strip expr of
      Abs refs inner ->
        let
          paramArr = NEA.toArray refs
          nApply = min (Array.length paramArr) (Array.length extraArgs)
          pairs = Array.zip (Array.take nApply paramArr) (Array.take nApply extraArgs)
          substituted = foldl (\e (Tuple (Tuple _ paramLvl) argExpr) -> substitute paramLvl argExpr e) inner pairs
          leftoverParams = Array.drop nApply paramArr
          leftoverArgs = Array.drop nApply extraArgs
        in
          case NEA.fromArray leftoverParams of
            Just remParams -> pure (NeutralExpr (Abs remParams substituted))
            Nothing -> etaApplyBody substituted leftoverArgs
      Branch cases fb -> do
        cases' <- traverse (\(Pair c b) -> Pair c <$> etaApplyBody b extraArgs) cases
        fb' <- etaApplyBody fb extraArgs
        pure (NeutralExpr (Branch cases' fb'))
      Let mbId lvl rhs inner -> do
        inner' <- etaApplyBody inner extraArgs
        pure (NeutralExpr (Let mbId lvl rhs inner'))
      LetRec lvl bindings inner -> do
        inner' <- etaApplyBody inner extraArgs
        pure (NeutralExpr (LetRec lvl bindings inner'))
      Fail msg -> pure (NeutralExpr (Fail msg))
      _ -> pure (rebuildApp expr extraArgs)
-- Collect concrete argument ExprTypes passed at non-self saturated call sites
-- (both direct `f a1..a(k+m)` and partial aliases `let x = f a1..ak in ... x b1..bm`).
collectCallSiteExtraTypes :: ModuleName -> Ident -> Int -> Int -> BackendModule -> { hasCall :: Boolean, extraTypes :: Array ExprType }
collectCallSiteExtraTypes modName target origArity extraArity mod =
  let
    total = origArity + extraArity
    qual = Qualified (Just modName) target
    emptySlot = Array.replicate extraArity Nothing
    mergeSlot a b = case a, b of
      Nothing, x -> x
      x, Nothing -> x
      Just t1, Just t2 | t1 == t2 -> Just t1
      _, _ -> Just Any
    mergeSlots = Array.zipWith mergeSlot
    concreteAnn e = case annotation e of
      Just t | isConcreteType t -> Just t
      _ -> Nothing
    recordExtra args acc =
      let
        extras = Array.take extraArity (Array.drop origArity args)
        tys = map concreteAnn extras
      in { hasCall: true, slots: mergeSlots acc.slots tys }
    recordPartialExtra extraArgs acc =
      let
        extras = Array.take extraArity extraArgs
        tys = map concreteAnn extras
      in { hasCall: true, slots: mergeSlots acc.slots tys }
    visitExpr inSelf acc expr = case expr of
      NeutralExpr (Let _ lvl rhs body) ->
        let
          acc1 = visitExpr inSelf acc rhs
          acc2 = case collectApp rhs of
            Just { head, args } | isTarget head && Array.length args == origArity ->
              collectLocalCalls inSelf lvl acc1 body
            _ -> acc1
        in visitExpr inSelf acc2 body
      _ -> case collectApp expr of
        Just { head, args } ->
          let
            acc1 =
              if isTarget head && Array.length args >= total then
                if inSelf then acc { hasCall = true } else recordExtra args acc
              else acc
          in foldl (visitExpr inSelf) (visitExpr inSelf acc1 head) args
        Nothing -> case expr of
          NeutralExpr syn -> foldl (visitExpr inSelf) acc syn
    collectLocalCalls inSelf lvl acc expr = case collectApp expr of
      Just { head, args } ->
        let
          acc1 = case strip head of
            Local _ l | l == lvl && Array.length args >= extraArity ->
              if inSelf then acc { hasCall = true } else recordPartialExtra args acc
            _ -> acc
        in foldl (collectLocalCalls inSelf lvl) (collectLocalCalls inSelf lvl acc1 head) args
      Nothing -> case expr of
        NeutralExpr syn -> foldl (collectLocalCalls inSelf lvl) acc syn
    isTarget head = case strip head of
      Var q -> q == qual
      _ -> false
    finalAcc = foldl (\gAcc group ->
      foldl (\bAcc (Tuple bName bExpr) -> visitExpr (bName == target) bAcc bExpr) gAcc group.bindings)
      { hasCall: false, slots: emptySlot }
      mod.bindings
  in
    { hasCall: finalAcc.hasCall
    , extraTypes: map (fromMaybe Any) finalAcc.slots
    }
promoteTopLevelRec :: BackendModule -> BackendModule
promoteTopLevelRec mod =
  let
    initialNames = WorkerNames.fromModule mod
    stepGroup acc group =
      if not group.recursive then
        acc { groups = Array.snoc acc.groups group }
      else
        let
          isSingleton = Array.length group.bindings == 1
          groupNames = Set.fromFoldable (map fst group.bindings)
          stepBinding bAcc binding@(Tuple name expr) =
            if Map.member name mod.foreign then
              bAcc { bindings = Array.snoc bAcc.bindings binding }
            else
              let
                peeled = peelOuterAbs expr
                k = Array.length peeled.params
              in
                if not (mentionsGroupMember mod.name groupNames peeled.body) then
                  bAcc { bindings = Array.snoc bAcc.bindings binding }
                else
                  case if k >= 1 then trailingAbsArity peeled.body else Nothing of
                  Just m | m >= 1 && k + m <= 8 ->
                    let siteInfo = collectCallSiteExtraTypes mod.name name k m mod
                    in if not siteInfo.hasCall then
                      bAcc { bindings = Array.snoc bAcc.bindings binding }
                    else
                      let
                        workerName = WorkerNames.fresh "__gopurs_eta_" name bAcc.names
                        nextNames = WorkerNames.reserve workerName bAcc.names
                        startLvl = maximumLevel expr + 1
                        outerInfo = case annotation expr of
                          Just ty -> peelExactFuncArgs k ty
                          Nothing -> { argTypes: Array.replicate k Any, restType: Any }
                        trailingFromOuter = peelExactFuncArgs m outerInfo.restType
                        trailingFromBody = extractTrailingTypes m peeled.body
                        extraTypes = Array.mapWithIndex (\i _ ->
                          let tOuter = fromMaybe Any (Array.index trailingFromOuter.argTypes i)
                              tBody = fromMaybe Any (Array.index trailingFromBody.argTypes i)
                              tSite = fromMaybe Any (Array.index siteInfo.extraTypes i)
                          in if isConcreteType tOuter then tOuter
                             else if isConcreteType tBody then tBody
                             else tSite) (Array.replicate m unit)
                        retType =
                          if isConcreteType trailingFromOuter.restType then trailingFromOuter.restType
                          else trailingFromBody.retType
                        workerType = Func (outerInfo.argTypes <> extraTypes) retType
                        buildWorker = do
                          extraRefs <- traverse (\i -> do
                            l <- freshLevel
                            pure (Tuple (Just (Ident ("__eta_" <> show i))) l)) (Array.range 0 (m - 1))
                          let extraArgExprs = Array.zipWith (\ref ty ->
                                let localNode = NeutralExpr (Local (fst ref) (snd ref))
                                in if isConcreteType ty then NeutralExpr (Typed ty localNode) else localNode) extraRefs extraTypes
                          workerBody <- etaApplyBody peeled.body extraArgExprs
                          let allParams = fromMaybe (NEA.singleton (Tuple Nothing (Level 0))) (NEA.fromArray (peeled.params <> extraRefs))
                          let typedBody = if isConcreteType retType then NeutralExpr (Typed retType workerBody) else workerBody
                          let workerExpr = NeutralExpr (Typed workerType (NeutralExpr (Abs allParams typedBody)))
                          -- Build compatibility wrapper at `name`: \p1..pk -> \q1..qm -> worker p1..pk q1..qm
                          let cloneRef ref = Tuple (fst ref) <$> freshLevel
                          wrapP <- traverse cloneRef peeled.params
                          wrapQ <- traverse cloneRef extraRefs
                          let wrapArgs =
                                Array.zipWith (\ref ty ->
                                  let n = NeutralExpr (Local (fst ref) (snd ref))
                                  in if isConcreteType ty then NeutralExpr (Typed ty n) else n) wrapP outerInfo.argTypes
                                <> Array.zipWith (\ref ty ->
                                  let n = NeutralExpr (Local (fst ref) (snd ref))
                                  in if isConcreteType ty then NeutralExpr (Typed ty n) else n) wrapQ extraTypes
                          let workerVar = NeutralExpr (Typed workerType (NeutralExpr (Var (Qualified (Just mod.name) workerName))))
                          let callNode = rebuildApp workerVar wrapArgs
                          let innerCall = if isConcreteType retType then NeutralExpr (Typed retType callNode) else callNode
                          let qAbs = case NEA.fromArray wrapQ of
                                Just qs -> NeutralExpr (Typed (Func extraTypes retType) (NeutralExpr (Abs qs innerCall)))
                                Nothing -> innerCall
                          let wrapperBody = case NEA.fromArray wrapP of
                                Just ps -> rewrapTyped expr (NeutralExpr (Abs ps qAbs))
                                Nothing -> qAbs
                          pure { workerExpr, wrapperBody }
                        built = evalState buildWorker startLvl
                        info =
                          { origName: name
                          , workerName
                          , origArity: k
                          , extraArity: m
                          , totalArity: k + m
                          , workerType
                          }
                      in
                        { names: nextNames
                        , workers: Map.insert name info bAcc.workers
                        , bindings: Array.snoc bAcc.bindings (Tuple workerName built.workerExpr)
                        , wrappers: Array.snoc bAcc.wrappers (Tuple name built.wrapperBody)
                        }
                  _ ->
                    bAcc { bindings = Array.snoc bAcc.bindings binding }
          res = foldl stepBinding { names: acc.names, workers: acc.workers, bindings: [], wrappers: [] } group.bindings
          emittedGroups =
            if isSingleton && not (Array.null res.wrappers) then
              -- Keep the promoted singleton self-recursive (no SCC wrapper!) and emit its
              -- non-recursive compatibility wrapper in a separate NonRec group right after.
              [ { recursive: true, bindings: res.bindings }, { recursive: false, bindings: res.wrappers } ]
            else
              [ group { bindings = res.bindings <> res.wrappers } ]
        in
          { names: res.names
          , workers: res.workers
          , groups: acc.groups <> emittedGroups
          }
    collected = foldl stepGroup { names: initialNames, workers: Map.empty, groups: [] } mod.bindings
    -- Also index ALL top-level functions by their outer arity so partial aliases
    -- like `let a = atomP unit in ... a s j` inline directly into `atomP unit s j`!
    modWithWorkers = mod { bindings = collected.groups }
    topLevelArities = Map.fromFoldable $ Array.concatMap (\g ->
      Array.mapMaybe (\(Tuple bName bExpr) ->
        if Map.member bName mod.foreign then Nothing
        else
          let ar = Array.length (peelOuterAbs bExpr).params
          in if ar >= 2 then Just (Tuple bName { arity: ar, ty: fromMaybe Any (annotation bExpr) }) else Nothing) g.bindings) modWithWorkers.bindings
  in
    if Map.isEmpty collected.workers && Map.isEmpty topLevelArities then mod
    else
      let
        rewriteBinding (Tuple name expr) =
          -- Don't rewrite a compatibility wrapper's own body (it already calls workerName)
          if Map.member name collected.workers then Tuple name expr
          else Tuple name (rewriteCallsToWorkers mod.name collected.workers topLevelArities expr)
        rewrittenGroups = map (\group -> group { bindings = map rewriteBinding group.bindings }) modWithWorkers.bindings
        -- Once intra-group calls have been rewritten to promoted workers, peel
        -- non-recursive compatibility wrappers out of mutually-recursive groups
        -- when no remaining peer still mentions them. This avoids synthesizing
        -- needless MutualTailRec SCC trampolines for non-tail-recursive peers.
        splitRecWrappers group =
          if not group.recursive then [ group ]
          else
            let
              part = Array.partition (\(Tuple bName _) -> Map.member bName collected.workers) group.bindings
              wrapperNames = Set.fromFoldable (map fst part.yes)
            in
              if Array.null part.yes || Array.null part.no then [ group ]
              else if any (\b -> mentionsGroupMember mod.name wrapperNames (snd b)) part.no then [ group ]
              else [ { recursive: true, bindings: part.no }, { recursive: false, bindings: part.yes } ]
      in
        modWithWorkers
          { bindings = Array.concatMap splitRecWrappers rewrittenGroups }
-- Rewrite saturated calls `App (Var name) args` -> `App (Var workerName) args`
-- and partial aliases `Let x = App (Var f) pArgs in ... App (Local x) eArgs ...`
-- for both promoted workers and already-multi-arg top-level functions.
rewriteCallsToWorkers
  :: ModuleName
  -> Map.Map Ident PromotedWorker
  -> Map.Map Ident { arity :: Int, ty :: ExprType }
  -> NeutralExpr
  -> NeutralExpr
rewriteCallsToWorkers modName workers topArities = go
  where
  go orig@(NeutralExpr syn) = case syn of
    Let mbId lvl rhs body ->
      let
        rhs' = go rhs
        body' = go body
      in
        case matchPartialWorkerCall modName workers topArities rhs' of
          Just { targetName, targetType, extraArity, partialArgs }
            | all isPureTrivial partialArgs
            , allLocalUsesSaturated lvl extraArity body' ->
                rewritePartialAlias lvl targetName targetType extraArity modName partialArgs body'
          _ ->
            NeutralExpr (Let mbId lvl rhs' body')
    _ ->
      case collectApp orig of
        Just { head, args } -> case strip head of
          Var (Qualified (Just m) name)
            | m == modName
            , Just info <- Map.lookup name workers
            , Array.length args >= info.totalArity ->
                let
                  args' = map go args
                  workerVar = NeutralExpr (Typed info.workerType (NeutralExpr (Var (Qualified (Just modName) info.workerName))))
                in rewrapTyped orig (rebuildApp workerVar args')
          _ ->
            NeutralExpr (map go syn)
        Nothing ->
          NeutralExpr (map go syn)
matchPartialWorkerCall
  :: ModuleName
  -> Map.Map Ident PromotedWorker
  -> Map.Map Ident { arity :: Int, ty :: ExprType }
  -> NeutralExpr
  -> Maybe { targetName :: Ident, targetType :: ExprType, extraArity :: Int, partialArgs :: Array NeutralExpr }
matchPartialWorkerCall modName workers topArities expr = do
  { head, args } <- collectApp expr
  case strip head of
    Var (Qualified (Just m) name) | m == modName ->
      case Map.lookup name workers of
        Just worker | Array.length args == worker.origArity ->
          Just { targetName: worker.workerName, targetType: worker.workerType, extraArity: worker.extraArity, partialArgs: args }
        _ -> case Map.lookup name topArities of
          Just info | Array.length args >= 1 && Array.length args < info.arity ->
            Just { targetName: name, targetType: info.ty, extraArity: info.arity - Array.length args, partialArgs: args }
          _ -> Nothing
    _ -> Nothing
allLocalUsesSaturated :: Level -> Int -> NeutralExpr -> Boolean
allLocalUsesSaturated target minExtra = go
  where
  go expr = case collectApp expr of
    Just { head, args } -> case strip head of
      Local _ l | l == target ->
        Array.length args >= minExtra && all go args
      _ -> go head && all go args
    Nothing -> case expr of
      NeutralExpr syn -> case syn of
        Local _ l | l == target -> false
        Abs refs inner -> any (\r -> snd r == target) refs || go inner
        UncurriedAbs refs inner -> any (\r -> snd r == target) refs || go inner
        UncurriedEffectAbs refs inner -> any (\r -> snd r == target) refs || go inner
        Let _ l val inner -> go val && (l == target || go inner)
        EffectBind _ l val inner -> go val && (l == target || go inner)
        LetRec l bindings inner -> l == target || (all (go <<< snd) bindings && go inner)
        _ -> Syn.allSyntaxChild go syn
rewritePartialAlias :: Level -> Ident -> ExprType -> Int -> ModuleName -> Array NeutralExpr -> NeutralExpr -> NeutralExpr
rewritePartialAlias target targetName targetType extraArity modName partialArgs = go
  where
  targetVar = NeutralExpr (Typed targetType (NeutralExpr (Var (Qualified (Just modName) targetName))))
  go orig@(NeutralExpr syn) = case collectApp orig of
    Just { head, args } -> case strip head of
      Local _ l | l == target && Array.length args >= extraArity ->
        rewrapTyped orig (rebuildApp targetVar (partialArgs <> map go args))
      _ -> NeutralExpr (map go syn)
    Nothing -> case syn of
      Abs refs _ | any (\r -> snd r == target) refs -> orig
      UncurriedAbs refs _ | any (\r -> snd r == target) refs -> orig
      UncurriedEffectAbs refs _ | any (\r -> snd r == target) refs -> orig
      Let mbId l val inner -> NeutralExpr (Let mbId l (go val) (if l == target then inner else go inner))
      EffectBind mbId l val inner -> NeutralExpr (EffectBind mbId l (go val) (if l == target then inner else go inner))
      LetRec l _ _ | l == target -> orig
      _ -> NeutralExpr (map go syn)
inlineSingleUseDestructuredHelpers :: BackendModule -> BackendModule
inlineSingleUseDestructuredHelpers mod =
  let
    varCounts = foldl (\acc g ->
      foldl (\acc2 (Tuple _ expr) -> countModVars mod.name acc2 expr) acc g.bindings) Map.empty mod.bindings
    candidates = Map.fromFoldable $ Array.concatMap (\g ->
      if g.recursive then []
      else Array.mapMaybe (\(Tuple name expr) ->
        if Map.member name mod.foreign then Nothing
        else if fromMaybe 0 (Map.lookup name varCounts) /= 1 then Nothing
        else if hasRecursion expr || exprSizeExceeds 300 expr then Nothing
        else
          let peeled = peelOuterAbs expr
          in if Array.null peeled.params || not (hasCtorBranch 0 peeled.body) then Nothing
             else Just (Tuple name { arity: Array.length peeled.params, expr })
      ) g.bindings) mod.bindings
  in
    if Map.isEmpty candidates then mod
    else
      mapBindings (\expr -> evalState (rewriteDestructuredCalls mod.name candidates expr) (maximumLevel expr + 1)) mod
  where
  countModVars modName acc (NeutralExpr syn) = case syn of
    Var (Qualified (Just m) ident) | m == modName ->
      Map.alter (Just <<< (_ + 1) <<< fromMaybe 0) ident acc
    _ -> foldl (countModVars modName) acc syn

  hasCtorBranch depth e
    | depth > 6 = false
    | otherwise = case strip e of
        CtorSaturated _ _ _ _ _ -> true
        Let _ _ val inner | isPureRhs val -> hasCtorBranch (depth + 1) inner
        Branch cases fb ->
          any (\(Pair _ b) -> hasCtorBranch (depth + 1) b) cases || hasCtorBranch (depth + 1) fb
        _ -> false

  rewriteDestructuredCalls modName candidates (NeutralExpr syn) = case syn of
    Let mbId lvl rhs body -> do
      rhs' <- rewriteDestructuredCalls modName candidates rhs
      body' <- rewriteDestructuredCalls modName candidates body
      case if isTagMatchOn lvl body' then collectApp rhs' else Nothing of
        Just { head, args } -> case strip head of
          Var (Qualified (Just m) name)
            | m == modName
            , Just info <- Map.lookup name candidates
            , Array.length args == info.arity -> do
                freshFn <- freshen info.expr
                inlined <- applyIntoLetLambda freshFn args
                pure (NeutralExpr (Let mbId lvl inlined body'))
          _ -> pure (NeutralExpr (Let mbId lvl rhs' body'))
        Nothing -> pure (NeutralExpr (Let mbId lvl rhs' body'))
    _ -> NeutralExpr <$> traverse (rewriteDestructuredCalls modName candidates) syn
pruneAlwaysCtorBinding :: NeutralExpr -> NeutralExpr
pruneAlwaysCtorBinding = go
  where
  go (NeutralExpr syn) = case syn of
    LetRec lvl bindings scope ->
      let
        bindings' = map (\(Tuple ident rhs) -> Tuple ident (pruneLetRecRhs lvl ident (go rhs))) bindings
        scope' = go scope
      in NeutralExpr (LetRec lvl bindings' scope')
    _ -> NeutralExpr (map go syn)
pruneLetRecRhs :: Level -> Ident -> NeutralExpr -> NeutralExpr
pruneLetRecRhs recLvl recIdent rhs =
  let peeled = peelOuterAbs rhs
  in case inferAlwaysCtor recLvl recIdent peeled.body of
    Nothing -> rhs
    Just ctor ->
      let
        pruned = rewriteSelfCtorGuards Set.empty recLvl recIdent ctor peeled.body
      in case NEA.fromArray peeled.params of
        Just ps -> rewrapTyped rhs (NeutralExpr (Abs ps pruned))
        Nothing -> pruned
isSelfCall :: Level -> Ident -> NeutralExpr -> Boolean
isSelfCall recLvl recIdent expr = case collectApp expr of
  Just { head } -> case strip head of
    Local mbId l -> l == recLvl && (mbId == Nothing || mbId == Just recIdent)
    _ -> false
  Nothing -> false
isKnownCtorCall :: Set.Set Level -> NeutralExpr -> Boolean
isKnownCtorCall known expr = case collectApp expr of
  Just { head } -> case strip head of
    Local _ l -> Set.member l known
    _ -> false
  Nothing -> false
inferAlwaysCtor :: Level -> Ident -> NeutralExpr -> Maybe (Qualified Ident)
inferAlwaysCtor recLvl recIdent body = do
  cand <- findCandidateCtor body
  guard (alwaysReturns Set.empty recLvl recIdent cand body)
  pure cand
  where
  findCandidateCtor expr = case strip expr of
    CtorSaturated c _ _ _ _ -> Just c
    Let _ _ _ inner -> findCandidateCtor inner
    Branch cases fb ->
      case Array.findMap (\(Pair _ b) -> findCandidateCtor b) (NEA.toArray cases) of
        Just c -> Just c
        Nothing -> findCandidateCtor fb
    _ -> Nothing
alwaysReturns :: Set.Set Level -> Level -> Ident -> Qualified Ident -> NeutralExpr -> Boolean
alwaysReturns initKnown recLvl recIdent ctor = check initKnown
  where
  check known expr = case strip expr of
    CtorSaturated c _ _ _ _ -> c == ctor
    Fail _ -> true
    Let _ l val inner | isPureRhs val ->
      if isIdentityTagGuard l ctor inner then
        checkGuardFallback known l ctor inner && (isSelfCall recLvl recIdent val || isKnownCtorCall known val || check known val)
      else
        let
          nextKnown = case strip val of
            Abs _ _ ->
              let fnPeeled = peelOuterAbs val
              in if not (Array.null fnPeeled.params) && check known fnPeeled.body then Set.insert l known else known
            _ -> known
        in check nextKnown inner
    Branch cases fb ->
      all (\(Pair _ b) -> check known b) cases && check known fb
    _ -> isSelfCall recLvl recIdent expr || isKnownCtorCall known expr

  isIdentityTagGuard varLvl targetCtor expr = case strip expr of
    Branch cases _ ->
      any (\(Pair cond b) -> isTagOf varLvl targetCtor cond && isIdentityReturn varLvl targetCtor b) cases
    _ -> false

  checkGuardFallback known varLvl targetCtor expr = case strip expr of
    Branch cases fb ->
      all (\(Pair cond b) ->
        if isTagOf varLvl targetCtor cond && isIdentityReturn varLvl targetCtor b then true
        else check known b) cases && check known fb
    _ -> false

  isTagOf varLvl targetCtor cond = case strip cond of
    PrimOp (Op1 (OpIsTag c) arg) -> c == targetCtor && isLocalLvl varLvl arg
    _ -> false

  isIdentityReturn varLvl targetCtor e =
    isLocalLvl varLvl e || isIdentityCtorRebuild varLvl targetCtor e

  isIdentityCtorRebuild varLvl targetCtor e = case strip e of
    CtorSaturated c _ _ _ fields | c == targetCtor ->
      all (\(Tuple idx (Tuple _ fieldExpr)) -> case strip fieldExpr of
        Accessor target (GetCtorField c' _ _ _ _ fIdx) ->
          c' == targetCtor && fIdx == idx && isLocalLvl varLvl target
        _ -> false) (Array.mapWithIndex Tuple fields)
    _ -> false

  isLocalLvl varLvl e = case strip e of
    Local _ l -> l == varLvl
    _ -> false
rewriteSelfCtorGuards :: Set.Set Level -> Level -> Ident -> Qualified Ident -> NeutralExpr -> NeutralExpr
rewriteSelfCtorGuards initKnown recLvl recIdent ctor = go initKnown
  where
  go known orig@(NeutralExpr syn) = case strip orig of
    Let _ l val inner | isIdentityTagGuard l ctor inner && alwaysReturns known recLvl recIdent ctor val ->
      go known val
    Let mbId l val inner ->
      let
        val' = go known val
        nextKnown = case strip val' of
          Abs _ _ ->
            let fnPeeled = peelOuterAbs val'
            in if not (Array.null fnPeeled.params) && alwaysReturns known recLvl recIdent ctor fnPeeled.body then Set.insert l known else known
          _ -> known
      in rewrapTyped orig (NeutralExpr (Let mbId l val' (go nextKnown inner)))
    _ -> case syn of
      LetRec l _ _ | l == recLvl -> orig
      _ -> NeutralExpr (map (go known) syn)

  isIdentityTagGuard varLvl targetCtor expr = case strip expr of
    Branch cases _ ->
      any (\(Pair cond b) -> case strip cond of
        PrimOp (Op1 (OpIsTag c) arg) ->
          c == targetCtor && isLocalLvl varLvl arg && (isLocalLvl varLvl b || isIdentityCtorRebuild varLvl targetCtor b)
        _ -> false) cases
    _ -> false

  isIdentityCtorRebuild varLvl targetCtor e = case strip e of
    CtorSaturated c _ _ _ fields | c == targetCtor ->
      all (\(Tuple idx (Tuple _ fieldExpr)) -> case strip fieldExpr of
        Accessor target (GetCtorField c' _ _ _ _ fIdx) ->
          c' == targetCtor && fIdx == idx && isLocalLvl varLvl target
        _ -> false) (Array.mapWithIndex Tuple fields)
    _ -> false

  isLocalLvl varLvl e = case strip e of
    Local _ l -> l == varLvl
    _ -> false
promoteLocalLetRecBinding :: NeutralExpr -> NeutralExpr
promoteLocalLetRecBinding expr = evalState (promoteLocalLetRec expr) (maximumLevel expr + 1)
promoteLocalLetRec :: NeutralExpr -> State Int NeutralExpr
promoteLocalLetRec (NeutralExpr syn) = case syn of
  LetRec lvl bindings scope -> do
    bindings' <- traverse (\(Tuple ident rhs) -> Tuple ident <$> promoteLocalLetRec rhs) bindings
    scope' <- promoteLocalLetRec scope
    case NEA.toArray bindings' of
      [ Tuple ident rhs ] -> do
        let peeled = peelOuterAbs rhs
        let k = Array.length peeled.params
        let forbidden = Set.insert lvl (Set.fromFoldable (map snd peeled.params))
        let hoisted = hoistInvariantLets forbidden peeled.body
        let body0 = hoisted.inner
        let
          rebuildWith newRhs =
            let letRecNode = NeutralExpr (LetRec lvl (NEA.singleton (Tuple ident newRhs)) scope')
            in Array.foldr (\h acc -> NeutralExpr (Let h.mbId h.lvl h.val acc)) letRecNode hoisted.lets
        case if k >= 1 then trailingAbsArity body0 else Nothing of
          Just m
            | m >= 1
            , k + m <= 8
            , allLocalUsesSaturated lvl (k + m) body0
            , allLocalUsesSaturated lvl (k + m) scope' -> do
                let trailingInfo = extractTrailingTypes m body0
                extraRefs <- traverse (\i -> do
                  l <- freshLevel
                  pure (Tuple (Just (Ident ("__eta_loc_" <> show i))) l)) (Array.range 0 (m - 1))
                let extraArgExprs = Array.zipWith (\ref ty ->
                      let localNode = NeutralExpr (Local (fst ref) (snd ref))
                      in if isConcreteType ty then NeutralExpr (Typed ty localNode) else localNode) extraRefs trailingInfo.argTypes
                newBody <- etaApplyBody body0 extraArgExprs
                let allParams = fromMaybe (NEA.singleton (Tuple Nothing (Level 0))) (NEA.fromArray (peeled.params <> extraRefs))
                let outerInfo = case annotation rhs of
                      Just ty -> peelExactFuncArgs k ty
                      Nothing -> { argTypes: Array.replicate k Any, restType: Any }
                let newFnType = Func (outerInfo.argTypes <> trailingInfo.argTypes) trailingInfo.retType
                let newRhs = NeutralExpr (Typed newFnType (NeutralExpr (Abs allParams newBody)))
                pure (rebuildWith newRhs)
          _ ->
            if Array.null hoisted.lets then
              pure (NeutralExpr (LetRec lvl bindings' scope'))
            else
              let newRhs = case NEA.fromArray peeled.params of
                    Just ps -> rewrapTyped rhs (NeutralExpr (Abs ps body0))
                    Nothing -> body0
              in pure (rebuildWith newRhs)
      _ ->
        pure (NeutralExpr (LetRec lvl bindings' scope'))
  _ ->
    NeutralExpr <$> traverse promoteLocalLetRec syn
type HoistedLet = { mbId :: Maybe Ident, lvl :: Level, val :: NeutralExpr }
hoistInvariantLets :: Set.Set Level -> NeutralExpr -> { lets :: Array HoistedLet, inner :: NeutralExpr }
hoistInvariantLets forbidden = go []
  where
  go acc expr = case strip expr of
    Let mbId l val inner
      | isPureHoistable val
      , not (mentionsAnyLevel forbidden val) ->
          go (Array.snoc acc { mbId, lvl: l, val }) inner
    _ -> { lets: acc, inner: expr }

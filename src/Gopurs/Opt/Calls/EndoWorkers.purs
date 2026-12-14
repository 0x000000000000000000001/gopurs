module Gopurs.Opt.Calls.EndoWorkers
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel, substitute)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Gopurs.Opt.IrSyntax (strip)

type Ref = Tuple (Maybe Ident) Level

data EndoTarget
  = DirectEndo
  | ProductFieldEndo
      { ctorQual :: Qualified Ident
      , fieldIndex :: Int
      }

type PromotedEndo =
  { origName :: Ident
  , workerName :: Ident
  , origArity :: Int
  , target :: EndoTarget
  , workerType :: ExprType
  , accType :: ExprType
  , retType :: ExprType
  }

-- | General Endo / difference-list accumulator promotion pass.
-- |
-- | Recognizes pure singleton self-recursive functions `f p1..pk` whose result
-- | is either:
-- |   1. A single-constructor product (e.g. `Tuple` from `WriterT (Endo ...) Identity`)
-- |      whose field `j` is a function `t -> u` and every recursive call `r = f ...`
-- |      is consumed linearly via `r.field_j arg` (including through intermediate
-- |      linear `Let`-bound composition lambdas and newtype coercions, while other
-- |      projected fields are dead for field `j`); or
-- |   2. A direct function `t -> u` (e.g. `DList` / `ShowS` / `Endo`) where `Let`-bound
-- |      recursive calls `r = f ...` outside the returned lambda blocked standard
-- |      curried eta-expansion, and every `r` is consumed linearly as `r arg`.
-- |
-- | Synthesizes a direct `(k + 1)`-argument recursive worker `__gopurs_endo_<f>`
-- | threading the accumulator `acc :: t` without intermediate closure or product
-- | allocations, preserves the original `f` binding untouched for external or
-- | non-projected callers, and rewrites matching call sites across the module.
optimize :: BackendModule -> BackendModule
optimize mod =
  let
    initialNames = WorkerNames.fromModule mod
    stepGroup acc group =
      case group.recursive, group.bindings of
        true, [ Tuple name expr ] | not (Map.member name mod.foreign) ->
          case promoteBinding mod acc.names name expr of
            Just promoted ->
              { names: WorkerNames.reserve promoted.info.workerName acc.names
              , workers: Map.insert name promoted.info acc.workers
              , groups: acc.groups
                  <> [ group
                     , { recursive: true, bindings: [ Tuple promoted.info.workerName promoted.workerExpr ] }
                     ]
              }
            Nothing ->
              acc { groups = Array.snoc acc.groups group }
        _, _ ->
          acc { groups = Array.snoc acc.groups group }
    collected = foldl stepGroup { names: initialNames, workers: Map.empty, groups: [] } mod.bindings
  in
    if Map.isEmpty collected.workers then
      mod
    else
      let
        workerNames = Set.fromFoldable (map _.workerName (Array.fromFoldable (Map.values collected.workers)))
        origNames = Map.keys collected.workers
        rewriteGroup g = g
          { bindings = map
              (\(Tuple bName bExpr) ->
                if Set.member bName workerNames || Set.member bName origNames then
                  Tuple bName bExpr
                else
                  Tuple bName (rewriteCallSites mod.name collected.workers bExpr)
              )
              g.bindings
          }
      in
        mod { bindings = map rewriteGroup collected.groups }

-- ---- Candidate Analysis & Worker Synthesis ----

promoteBinding
  :: BackendModule
  -> { emitted :: Set String, source :: Set Ident }
  -> Ident
  -> NeutralExpr
  -> Maybe { info :: PromotedEndo, workerExpr :: NeutralExpr }
promoteBinding mod usedNames origName expr = do
  let peeled = peelOuterAbs expr
  let k = Array.length peeled.params
  if k < 1 || k > 7 then Nothing
  else if not (mentionsModVar mod.name origName peeled.body) then Nothing
  else if hasImpureSyntax peeled.body then Nothing
  else
    let
      candidates = findCandidateTargets mod.name origName k expr peeled.body
    in
      Array.findMap (\cand -> tryBuildWorker mod usedNames origName expr peeled k cand) candidates

type TargetCandidate =
  { target :: EndoTarget
  , accType :: ExprType
  , retType :: ExprType
  }

findCandidateTargets :: ModuleName -> Ident -> Int -> NeutralExpr -> NeutralExpr -> Array TargetCandidate
findCandidateTargets modName origName k fullExpr body =
  let
    productCandidates = case collectProductLeaves body of
      Just { ctorQual, arity, leaves } | arity >= 2 ->
        Array.mapMaybe
          (\idx ->
            let
              fieldExprs = Array.mapMaybe (\fields -> map snd (Array.index fields idx)) leaves
              fnTy = inferUnaryFnType fieldExprs
            in
              case fnTy of
                Just { accType, retType } ->
                  Just { target: ProductFieldEndo { ctorQual, fieldIndex: idx }, accType, retType }
                Nothing -> Nothing
          )
          (Array.range 0 (arity - 1))
      _ -> []
    directCandidates =
      if not (Array.null productCandidates) then []
      else
        let
          outerInfo = case annotation fullExpr of
            Just ty -> peelExactFuncArgs k ty
            Nothing -> { argTypes: Array.replicate k Any, restType: Any }
          fnTy = case extractUnaryFunc outerInfo.restType of
            Just ft -> Just ft
            Nothing -> inferUnaryFnType (collectBodyLeaves body)
        in
          case fnTy of
            Just { accType, retType } | hasLetBoundRecCall modName origName k body ->
              [ { target: DirectEndo, accType, retType } ]
            _ -> []
  in
    productCandidates <> directCandidates

tryBuildWorker
  :: BackendModule
  -> { emitted :: Set String, source :: Set Ident }
  -> Ident
  -> NeutralExpr
  -> { params :: Array Ref, body :: NeutralExpr }
  -> Int
  -> TargetCandidate
  -> Maybe { info :: PromotedEndo, workerExpr :: NeutralExpr }
tryBuildWorker mod usedNames origName fullExpr peeled k cand = do
  if not (hasMatchingCallSite mod.name origName k cand.target mod) then
    Nothing
  else
    let
      workerName = WorkerNames.fresh "__gopurs_endo_" origName usedNames
      outerInfo = case annotation fullExpr of
        Just ty -> peelExactFuncArgs k ty
        Nothing -> { argTypes: Array.replicate k Any, restType: Any }
      workerType = Func (outerInfo.argTypes <> [ cand.accType ]) cand.retType
      workerVar = NeutralExpr (Typed workerType (NeutralExpr (Var (Qualified (Just mod.name) workerName))))
      accLvl = Level (maximumLevel fullExpr + 1)
      accRef = Tuple (Just (Ident "__endo_acc")) accLvl
      accLocal = NeutralExpr (Local (Just (Ident "__endo_acc")) accLvl)
      accExpr = if isConcreteType cand.accType then NeutralExpr (Typed cand.accType accLocal) else accLocal
      env =
        { modName: mod.name
        , origName
        , origArity: k
        , target: cand.target
        , workerVar
        , accExpr
        , retType: cand.retType
        }
    in do
      transformedBody <- transformBody env Map.empty Map.empty Set.empty peeled.body
      if mentionsModVar mod.name origName transformedBody then
        Nothing
      else if not (mentionsModVar mod.name workerName transformedBody) then
        Nothing
      else do
        allParams <- NEA.fromArray (peeled.params <> [ accRef ])
        let typedBody = if isConcreteType cand.retType then NeutralExpr (Typed cand.retType transformedBody) else transformedBody
        let workerExpr = NeutralExpr (Typed workerType (NeutralExpr (Abs allParams typedBody)))
        let info =
              { origName
              , workerName
              , origArity: k
              , target: cand.target
              , workerType
              , accType: cand.accType
              , retType: cand.retType
              }
        Just { info, workerExpr }

type TransformEnv =
  { modName :: ModuleName
  , origName :: Ident
  , origArity :: Int
  , target :: EndoTarget
  , workerVar :: NeutralExpr
  , accExpr :: NeutralExpr
  , retType :: ExprType
  }

transformBody
  :: TransformEnv
  -> Map Level (Array NeutralExpr)
  -> Map Level NeutralExpr
  -> Set Level
  -> NeutralExpr
  -> Maybe NeutralExpr
transformBody env recVars localClosures deadVars expr = case strip expr of
  Fail msg ->
    if Map.isEmpty recVars && Map.isEmpty localClosures then Just (NeutralExpr (Fail msg))
    else Nothing
  Branch cases fb -> do
    let forbidden = Set.union (Set.union (Map.keys recVars) (Map.keys localClosures)) deadVars
    if any (\(Pair cond _) -> mentionsAnyLevel forbidden cond) cases then
      Nothing
    else do
      cases' <- traverse (\(Pair cond branchBody) -> Pair cond <$> transformBody env recVars localClosures deadVars branchBody) cases
      fb' <- case strip fb of
        Fail msg -> Just (NeutralExpr (Fail msg))
        _ -> transformBody env recVars localClosures deadVars fb
      Just (NeutralExpr (Branch cases' fb'))
  Let mbIdent lvl rhs body ->
    let
      forbidden = Set.union (Set.union (Map.keys recVars) (Map.keys localClosures)) deadVars
    in
      case matchSelfCall env.modName env.origName env.origArity rhs of
        Just callArgs ->
          if any (mentionsAnyLevel forbidden) callArgs || hasImpureOrFail rhs then
            Nothing
          else
            transformBody env (Map.insert lvl callArgs recVars) localClosures deadVars body
        Nothing ->
          case matchDeadProjection env.target recVars rhs of
            true ->
              transformBody env recVars localClosures (Set.insert lvl deadVars) body
            false ->
              if mentionsAnyLevel deadVars rhs || hasImpureOrFail rhs then
                Nothing
              else if mentionsAnyLevel (Set.union (Map.keys recVars) (Map.keys localClosures)) rhs then
                -- Allow pure single-use Let-bound composition lambdas (e.g. from right-associated
                -- `WriterT (Endo ...)` binds `Let c = \x -> r1.V1 (r2.V1 x) in ... c y`) and
                -- beta-reduce them linearly at their unique application site inside the leaf.
                case strip rhs of
                  Abs _ _ ->
                    transformBody env recVars (Map.insert lvl rhs localClosures) deadVars body
                  _ ->
                    Nothing
              else do
                body' <- transformBody env recVars localClosures deadVars body
                Just (NeutralExpr (Let mbIdent lvl rhs body'))
  _ ->
    transformLeaf env recVars localClosures deadVars expr

matchDeadProjection :: EndoTarget -> Map Level (Array NeutralExpr) -> NeutralExpr -> Boolean
matchDeadProjection target recVars rhs = case target of
  ProductFieldEndo { ctorQual, fieldIndex } -> case strip rhs of
    Accessor base (GetCtorField q _ _ _ _ idx) | q == ctorQual && idx /= fieldIndex ->
      case strip base of
        Local _ lvl -> Map.member lvl recVars
        _ -> false
    _ -> false
  DirectEndo -> false

transformLeaf
  :: TransformEnv
  -> Map Level (Array NeutralExpr)
  -> Map Level NeutralExpr
  -> Set Level
  -> NeutralExpr
  -> Maybe NeutralExpr
transformLeaf env recVars localClosures deadVars leaf = case env.target of
  ProductFieldEndo { ctorQual, fieldIndex } -> case strip leaf of
    CtorSaturated q ProductType _ _ fields | q == ctorQual -> do
      Tuple _ fnExpr <- Array.index fields fieldIndex
      let otherFields = Array.mapMaybe (\(Tuple i (Tuple _ e)) -> if i == fieldIndex then Nothing else Just e) (Array.mapWithIndex Tuple fields)
      if any hasImpureOrFail otherFields then
        Nothing
      else
        applyAndRewriteLeaf env recVars localClosures deadVars fnExpr
    _ -> Nothing
  DirectEndo ->
    applyAndRewriteLeaf env recVars localClosures deadVars leaf

applyAndRewriteLeaf
  :: TransformEnv
  -> Map Level (Array NeutralExpr)
  -> Map Level NeutralExpr
  -> Set Level
  -> NeutralExpr
  -> Maybe NeutralExpr
applyAndRewriteLeaf env recVars localClosures deadVars fnExpr = do
  let applied = applyUnaryFn fnExpr env.accExpr
  if mentionsAnyLevel deadVars applied then
    Nothing
  else do
    rewritten <- rewriteRecUses env recVars localClosures applied
    -- Verify linearity: every recVar and every inlined localClosure is consumed EXACTLY ONCE
    let recLinear = all (\lvl -> Map.lookup lvl rewritten.recCounts == Just 1) (Array.fromFoldable (Map.keys recVars))
    let clsLinear = all (\lvl -> Map.lookup lvl rewritten.clsCounts == Just 1) (Array.fromFoldable (Map.keys localClosures))
    if recLinear && clsLinear then
      Just (wrapRetType env.retType rewritten.expr)
    else
      Nothing

applyUnaryFn :: NeutralExpr -> NeutralExpr -> NeutralExpr
applyUnaryFn fnExpr accExpr = case strip fnExpr of
  Abs refs body -> case NEA.uncons refs of
    { head: Tuple _ paramLvl, tail: [] } ->
      substitute paramLvl accExpr body
    { head: Tuple _ paramLvl, tail } ->
      case NEA.fromArray tail of
        Just rest -> NeutralExpr (Abs rest (substitute paramLvl accExpr body))
        Nothing -> substitute paramLvl accExpr body
  _ ->
    rebuildApp fnExpr [ accExpr ]

type RewriteCounts =
  { expr :: NeutralExpr
  , recCounts :: Map Level Int
  , clsCounts :: Map Level Int
  }

rewriteRecUses
  :: TransformEnv
  -> Map Level (Array NeutralExpr)
  -> Map Level NeutralExpr
  -> NeutralExpr
  -> Maybe RewriteCounts
rewriteRecUses env recVars localClosures = go 0
  where
  trackedKeys = Set.union (Map.keys recVars) (Map.keys localClosures)
  mergeCounts = Map.unionWith (+)
  emptyRes expr = { expr, recCounts: Map.empty, clsCounts: Map.empty }

  go depth orig@(NeutralExpr syn)
    | depth > 64 = Nothing
    | otherwise = case syn of
        Typed ty inner -> do
          r <- go depth inner
          Just (r { expr = NeutralExpr (Typed ty r.expr) })
        Syn.TypeApp inner ty -> do
          r <- go depth inner
          Just (r { expr = NeutralExpr (Syn.TypeApp r.expr ty) })
        Local _ lvl | Map.member lvl recVars || Map.member lvl localClosures ->
          -- Bare/escaping reference to a recVar or local composition closure is forbidden!
          Nothing
        Abs refs body ->
          if mentionsAnyLevel trackedKeys body then Nothing
          else Just (emptyRes (NeutralExpr (Abs refs body)))
        UncurriedAbs refs body ->
          if mentionsAnyLevel trackedKeys body then Nothing
          else Just (emptyRes (NeutralExpr (UncurriedAbs refs body)))
        UncurriedEffectAbs refs body ->
          if mentionsAnyLevel trackedKeys body then Nothing
          else Just (emptyRes (NeutralExpr (UncurriedEffectAbs refs body)))
        LetRec lvl binds body ->
          if any (mentionsAnyLevel trackedKeys <<< snd) binds || mentionsAnyLevel trackedKeys body then Nothing
          else Just (emptyRes (NeutralExpr (LetRec lvl binds body)))
        App _ _ ->
          case matchRecUse env.target recVars orig of
            Just { lvl, recArgs, arg, extraArgs } -> do
              rArg <- go (depth + 1) arg
              rExtras <- traverse (go (depth + 1)) extraArgs
              let rec1 = Map.insertWith (+) lvl 1 rArg.recCounts
              let recAll = foldl (\c r -> mergeCounts c r.recCounts) rec1 rExtras
              let clsAll = foldl (\c r -> mergeCounts c r.clsCounts) rArg.clsCounts rExtras
              let baseCall = rebuildApp env.workerVar (recArgs <> [ rArg.expr ])
              let typedBase = wrapRetType env.retType baseCall
              let fullCall = rebuildApp typedBase (map _.expr rExtras)
              Just { expr: fullCall, recCounts: recAll, clsCounts: clsAll }
            Nothing ->
              case matchLocalClosureApp localClosures orig of
                Just { lvl, fnExpr, arg, extraArgs } -> do
                  rArg <- go (depth + 1) arg
                  let beta = applyUnaryFn fnExpr rArg.expr
                  rBeta <- go (depth + 1) beta
                  rExtras <- traverse (go (depth + 1)) extraArgs
                  let recAll = foldl (\c r -> mergeCounts c r.recCounts) (mergeCounts rArg.recCounts rBeta.recCounts) rExtras
                  let cls1 = Map.insertWith (+) lvl 1 (mergeCounts rArg.clsCounts rBeta.clsCounts)
                  let clsAll = foldl (\c r -> mergeCounts c r.clsCounts) cls1 rExtras
                  let fullExpr = rebuildApp rBeta.expr (map _.expr rExtras)
                  Just { expr: fullExpr, recCounts: recAll, clsCounts: clsAll }
                Nothing ->
                  case matchDirectSiteWithExtras env.modName env.origName env.origArity env.target orig of
                    Just { callArgs, initArg, extraArgs }
                      | not (any (mentionsAnyLevel trackedKeys) callArgs)
                      , not (any hasImpureOrFail callArgs) -> do
                          rArg <- go (depth + 1) initArg
                          rExtras <- traverse (go (depth + 1)) extraArgs
                          let recAll = foldl (\c r -> mergeCounts c r.recCounts) rArg.recCounts rExtras
                          let clsAll = foldl (\c r -> mergeCounts c r.clsCounts) rArg.clsCounts rExtras
                          let baseCall = rebuildApp env.workerVar (callArgs <> [ rArg.expr ])
                          let typedBase = wrapRetType env.retType baseCall
                          let fullCall = rebuildApp typedBase (map _.expr rExtras)
                          Just { expr: fullCall, recCounts: recAll, clsCounts: clsAll }
                    _ ->
                      goChildren depth orig
        _ ->
          goChildren depth orig

  goChildren depth (NeutralExpr syn) = case syn of
    App fn args -> do
      rFn <- go (depth + 1) fn
      rArgs <- traverse (go (depth + 1)) (NEA.toArray args)
      case NEA.fromArray (map _.expr rArgs) of
        Just args' ->
          Just
            { expr: NeutralExpr (App rFn.expr args')
            , recCounts: foldl (\c r -> mergeCounts c r.recCounts) rFn.recCounts rArgs
            , clsCounts: foldl (\c r -> mergeCounts c r.clsCounts) rFn.clsCounts rArgs
            }
        Nothing -> Nothing
    UncurriedApp fn args -> do
      rFn <- go (depth + 1) fn
      rArgs <- traverse (go (depth + 1)) args
      Just
        { expr: NeutralExpr (UncurriedApp rFn.expr (map _.expr rArgs))
        , recCounts: foldl (\c r -> mergeCounts c r.recCounts) rFn.recCounts rArgs
        , clsCounts: foldl (\c r -> mergeCounts c r.clsCounts) rFn.clsCounts rArgs
        }
    Let mbIdent lvl rhs body -> do
      rRhs <- go (depth + 1) rhs
      rBody <- go (depth + 1) body
      Just
        { expr: NeutralExpr (Let mbIdent lvl rRhs.expr rBody.expr)
        , recCounts: mergeCounts rRhs.recCounts rBody.recCounts
        , clsCounts: mergeCounts rRhs.clsCounts rBody.clsCounts
        }
    Branch _ _ ->
      if mentionsAnyLevel trackedKeys (NeutralExpr syn) then Nothing
      else Just (emptyRes (NeutralExpr syn))
    CtorSaturated q ct tn cn fields -> do
      rFields <- traverse (\(Tuple k v) -> (\r -> Tuple (Tuple k r.expr) r) <$> go (depth + 1) v) fields
      Just
        { expr: NeutralExpr (CtorSaturated q ct tn cn (map fst rFields))
        , recCounts: foldl (\c (Tuple _ r) -> mergeCounts c r.recCounts) Map.empty rFields
        , clsCounts: foldl (\c (Tuple _ r) -> mergeCounts c r.clsCounts) Map.empty rFields
        }
    Accessor base acc -> do
      rBase <- go (depth + 1) base
      Just (rBase { expr = NeutralExpr (Accessor rBase.expr acc) })
    PrimOp op -> do
      rOp <- traverse (go (depth + 1)) op
      Just
        { expr: NeutralExpr (PrimOp (map _.expr rOp))
        , recCounts: foldl (\c r -> mergeCounts c r.recCounts) Map.empty rOp
        , clsCounts: foldl (\c r -> mergeCounts c r.clsCounts) Map.empty rOp
        }
    Update base props -> do
      rBase <- go (depth + 1) base
      rProps <- traverse (\(Prop k v) -> (\r -> Tuple (Prop k r.expr) r) <$> go (depth + 1) v) props
      Just
        { expr: NeutralExpr (Update rBase.expr (map fst rProps))
        , recCounts: foldl (\c (Tuple _ r) -> mergeCounts c r.recCounts) rBase.recCounts rProps
        , clsCounts: foldl (\c (Tuple _ r) -> mergeCounts c r.clsCounts) rBase.clsCounts rProps
        }
    Lit lit -> do
      rLit <- traverse (go (depth + 1)) lit
      Just
        { expr: NeutralExpr (Lit (map _.expr rLit))
        , recCounts: foldl (\c r -> mergeCounts c r.recCounts) Map.empty rLit
        , clsCounts: foldl (\c r -> mergeCounts c r.clsCounts) Map.empty rLit
        }
    _ ->
      if mentionsAnyLevel trackedKeys (NeutralExpr syn) then Nothing
      else Just (emptyRes (NeutralExpr syn))

matchLocalClosureApp
  :: Map Level NeutralExpr
  -> NeutralExpr
  -> Maybe { lvl :: Level, fnExpr :: NeutralExpr, arg :: NeutralExpr, extraArgs :: Array NeutralExpr }
matchLocalClosureApp localClosures expr = do
  { head, args } <- collectCoercedApp expr
  { head: firstArg, tail: extraArgs } <- Array.uncons args
  case strip head of
    Local _ lvl -> do
      fnExpr <- Map.lookup lvl localClosures
      Just { lvl, fnExpr, arg: firstArg, extraArgs }
    _ -> Nothing

matchRecUse
  :: EndoTarget
  -> Map Level (Array NeutralExpr)
  -> NeutralExpr
  -> Maybe { lvl :: Level, recArgs :: Array NeutralExpr, arg :: NeutralExpr, extraArgs :: Array NeutralExpr }
matchRecUse target recVars expr = do
  { head, args } <- collectCoercedApp expr
  { head: firstArg, tail: extraArgs } <- Array.uncons args
  case target of
    ProductFieldEndo { ctorQual, fieldIndex } -> case strip head of
      Accessor base (GetCtorField q _ _ _ _ idx) | q == ctorQual && idx == fieldIndex ->
        case strip base of
          Local _ lvl -> do
            recArgs <- Map.lookup lvl recVars
            Just { lvl, recArgs, arg: firstArg, extraArgs }
          _ -> Nothing
      _ -> Nothing
    DirectEndo -> case strip head of
      Local _ lvl -> do
        recArgs <- Map.lookup lvl recVars
        Just { lvl, recArgs, arg: firstArg, extraArgs }
      _ -> Nothing

-- ---- Call-Site Detection & Rewriting ----

hasMatchingCallSite :: ModuleName -> Ident -> Int -> EndoTarget -> BackendModule -> Boolean
hasMatchingCallSite modName origName k target mod =
  any (\g -> any (\(Tuple bName bExpr) -> bName /= origName && scan bExpr) g.bindings) mod.bindings
  where
  scan expr@(NeutralExpr syn) =
    case matchDirectSite modName origName k target expr of
      Just _ -> true
      Nothing -> case syn of
        Let _ lvl rhs body ->
          case matchSelfCall modName origName k rhs of
            Just _ | isSingleUseProjectedSite target lvl body -> true
            _ -> scan rhs || scan body
        _ -> Syn.anySyntaxChild scan syn

rewriteCallSites :: ModuleName -> Map Ident PromotedEndo -> NeutralExpr -> NeutralExpr
rewriteCallSites modName workers = go
  where
  go orig@(NeutralExpr syn) = case syn of
    Typed ty inner -> NeutralExpr (Typed ty (go inner))
    Syn.TypeApp inner ty -> NeutralExpr (Syn.TypeApp (go inner) ty)
    Let mbIdent lvl rhs body ->
      let
        rhs' = go rhs
        body' = go body
      in
        case matchAnySelfCall modName workers rhs' of
          Just { info, callArgs } | isSingleUseProjectedSite info.target lvl body' ->
            let
              workerVar = NeutralExpr (Typed info.workerType (NeutralExpr (Var (Qualified (Just modName) info.workerName))))
            in
              replaceSingleProjectedUse info.target lvl workerVar info.retType callArgs body'
          _ ->
            NeutralExpr (Let mbIdent lvl rhs' body')
    App _ _ ->
      case matchAnyDirectSite modName workers orig of
        Just { info, callArgs, initArg, extraArgs } ->
          let
            workerVar = NeutralExpr (Typed info.workerType (NeutralExpr (Var (Qualified (Just modName) info.workerName))))
            baseCall = wrapRetType info.retType (rebuildApp workerVar (map go callArgs <> [ go initArg ]))
          in
            rebuildApp baseCall (map go extraArgs)
        Nothing ->
          NeutralExpr (map go syn)
    _ ->
      NeutralExpr (map go syn)

matchAnySelfCall
  :: ModuleName
  -> Map Ident PromotedEndo
  -> NeutralExpr
  -> Maybe { info :: PromotedEndo, callArgs :: Array NeutralExpr }
matchAnySelfCall modName workers expr = do
  { head, args } <- collectCoercedApp expr
  name <- matchModVar modName head
  info <- Map.lookup name workers
  if Array.length args == info.origArity then
    Just { info, callArgs: args }
  else
    Nothing

matchAnyDirectSite
  :: ModuleName
  -> Map Ident PromotedEndo
  -> NeutralExpr
  -> Maybe { info :: PromotedEndo, callArgs :: Array NeutralExpr, initArg :: NeutralExpr, extraArgs :: Array NeutralExpr }
matchAnyDirectSite modName workers expr = do
  { head, args } <- collectCoercedApp expr
  case strip head of
    Accessor base (GetCtorField q _ _ _ _ idx) -> do
      { head: initArg, tail: extraArgs } <- Array.uncons args
      { info, callArgs } <- matchAnySelfCall modName workers base
      case info.target of
        ProductFieldEndo pf | pf.ctorQual == q && pf.fieldIndex == idx ->
          Just { info, callArgs, initArg, extraArgs }
        _ -> Nothing
    _ -> do
      name <- matchModVar modName head
      info <- Map.lookup name workers
      case info.target of
        DirectEndo | Array.length args >= info.origArity + 1 ->
          let
            callArgs = Array.take info.origArity args
            rest = Array.drop info.origArity args
          in case Array.uncons rest of
            Just { head: initArg, tail: extraArgs } ->
              Just { info, callArgs, initArg, extraArgs }
            Nothing -> Nothing
        _ -> Nothing

matchDirectSiteWithExtras
  :: ModuleName
  -> Ident
  -> Int
  -> EndoTarget
  -> NeutralExpr
  -> Maybe { callArgs :: Array NeutralExpr, initArg :: NeutralExpr, extraArgs :: Array NeutralExpr }
matchDirectSiteWithExtras modName origName k target expr = do
  { head, args } <- collectCoercedApp expr
  case target of
    ProductFieldEndo { ctorQual, fieldIndex } -> case strip head of
      Accessor base (GetCtorField q _ _ _ _ idx) | q == ctorQual && idx == fieldIndex -> do
        { head: initArg, tail: extraArgs } <- Array.uncons args
        callArgs <- matchSelfCall modName origName k base
        Just { callArgs, initArg, extraArgs }
      _ -> Nothing
    DirectEndo -> do
      name <- matchModVar modName head
      if name == origName && Array.length args >= k + 1 then do
        let callArgs = Array.take k args
        { head: initArg, tail: extraArgs } <- Array.uncons (Array.drop k args)
        Just { callArgs, initArg, extraArgs }
      else Nothing

matchDirectSite
  :: ModuleName
  -> Ident
  -> Int
  -> EndoTarget
  -> NeutralExpr
  -> Maybe { callArgs :: Array NeutralExpr, initArg :: NeutralExpr }
matchDirectSite modName origName k target expr =
  map (\r -> { callArgs: r.callArgs, initArg: r.initArg }) (matchDirectSiteWithExtras modName origName k target expr)

isSingleUseProjectedSite :: EndoTarget -> Level -> NeutralExpr -> Boolean
isSingleUseProjectedSite target lvl expr =
  case countUses expr of
    Just 1 -> true
    _ -> false
  where
  targetSet = Set.singleton lvl
  countUses orig@(NeutralExpr syn) = case syn of
    Typed _ inner -> countUses inner
    Syn.TypeApp inner _ -> countUses inner
    Local _ l | l == lvl -> Nothing
    Abs _ body -> if mentionsAnyLevel targetSet body then Nothing else Just 0
    UncurriedAbs _ body -> if mentionsAnyLevel targetSet body then Nothing else Just 0
    UncurriedEffectAbs _ body -> if mentionsAnyLevel targetSet body then Nothing else Just 0
    LetRec _ binds body ->
      if any (mentionsAnyLevel targetSet <<< snd) binds || mentionsAnyLevel targetSet body then Nothing else Just 0
    Branch _ _ ->
      if mentionsAnyLevel targetSet orig then Nothing else Just 0
    App _ _ ->
      case matchLocalProjectedApp target lvl orig of
        Just { initArg, extraArgs } -> do
          c1 <- countUses initArg
          cs <- traverse countUses extraArgs
          Just (1 + c1 + foldl (+) 0 cs)
        Nothing -> countChildren syn
    _ -> countChildren syn

  countChildren syn =
    foldl (\mbAcc child -> (+) <$> mbAcc <*> countUses child) (Just 0) syn

replaceSingleProjectedUse
  :: EndoTarget
  -> Level
  -> NeutralExpr
  -> ExprType
  -> Array NeutralExpr
  -> NeutralExpr
  -> NeutralExpr
replaceSingleProjectedUse target lvl workerVar retType callArgs = go
  where
  go orig@(NeutralExpr syn) = case syn of
    Typed ty inner -> NeutralExpr (Typed ty (go inner))
    Syn.TypeApp inner ty -> NeutralExpr (Syn.TypeApp (go inner) ty)
    App _ _ ->
      case matchLocalProjectedApp target lvl orig of
        Just { initArg, extraArgs } ->
          let
            baseCall = wrapRetType retType (rebuildApp workerVar (callArgs <> [ go initArg ]))
          in
            rebuildApp baseCall (map go extraArgs)
        Nothing -> NeutralExpr (map go syn)
    _ -> NeutralExpr (map go syn)

matchLocalProjectedApp
  :: EndoTarget
  -> Level
  -> NeutralExpr
  -> Maybe { initArg :: NeutralExpr, extraArgs :: Array NeutralExpr }
matchLocalProjectedApp target lvl expr = do
  { head, args } <- collectCoercedApp expr
  { head: initArg, tail: extraArgs } <- Array.uncons args
  case target of
    ProductFieldEndo { ctorQual, fieldIndex } -> case strip head of
      Accessor base (GetCtorField q _ _ _ _ idx) | q == ctorQual && idx == fieldIndex ->
        case strip base of
          Local _ l | l == lvl -> Just { initArg, extraArgs }
          _ -> Nothing
      _ -> Nothing
    DirectEndo -> case strip head of
      Local _ l | l == lvl -> Just { initArg, extraArgs }
      _ -> Nothing

-- ---- Helpers ----

-- Peel through outer type-variable / Any / TypeApp annotations to recover the
-- first concrete ExprType (e.g. `Typed (TypeVar _) (Typed (Func ...) e)`).
annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty inner ->
    if isConcreteType ty then Just ty
    else case annotation inner of
      Just concrete -> Just concrete
      Nothing -> Just ty
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing

isConcreteType :: ExprType -> Boolean
isConcreteType = case _ of
  Any -> false
  TypeVar _ -> false
  _ -> true

wrapRetType :: ExprType -> NeutralExpr -> NeutralExpr
wrapRetType ty expr = if isConcreteType ty then NeutralExpr (Typed ty expr) else expr

peelOuterAbs :: NeutralExpr -> { params :: Array Ref, body :: NeutralExpr }
peelOuterAbs expr = case strip expr of
  Abs refs body ->
    let rest = peelOuterAbs body
    in { params: NEA.toArray refs <> rest.params, body: rest.body }
  _ -> { params: [], body: expr }

collectApp :: NeutralExpr -> Maybe { head :: NeutralExpr, args :: Array NeutralExpr }
collectApp expr = case strip expr of
  App fn args -> case collectApp fn of
    Just prior -> Just { head: prior.head, args: prior.args <> NEA.toArray args }
    Nothing -> Just { head: fn, args: NEA.toArray args }
  _ -> Nothing

-- Collect application spine, transparently unwrapping runtime-identity newtype
-- coercions (`Safe.Coerce.coerce _ f args...` and `Unsafe.Coerce.unsafeCoerce f args...`).
collectCoercedApp :: NeutralExpr -> Maybe { head :: NeutralExpr, args :: Array NeutralExpr }
collectCoercedApp expr = do
  { head, args } <- collectApp expr
  pure (unwrapCoerce head args)
  where
  unwrapCoerce fn as = case strip fn of
    Var (Qualified (Just (ModuleName "Safe.Coerce")) (Ident "coerce")) ->
      case Array.uncons as of
        Just { tail: rest1 } -> case Array.uncons rest1 of
          Just { head: innerFn, tail: rest2 } -> unwrapInner innerFn rest2
          Nothing -> { head: fn, args: as }
        Nothing -> { head: fn, args: as }
    Var (Qualified (Just (ModuleName "Unsafe.Coerce")) (Ident "unsafeCoerce")) ->
      case Array.uncons as of
        Just { head: innerFn, tail: rest1 } -> unwrapInner innerFn rest1
        Nothing -> { head: fn, args: as }
    _ -> { head: fn, args: as }

  unwrapInner innerFn extraArgs = case collectCoercedApp innerFn of
    Just inner -> { head: inner.head, args: inner.args <> extraArgs }
    Nothing -> { head: innerFn, args: extraArgs }

rebuildApp :: NeutralExpr -> Array NeutralExpr -> NeutralExpr
rebuildApp head args = case NEA.fromArray args of
  Just nonEmpty -> NeutralExpr (App head nonEmpty)
  Nothing -> head

peelExactFuncArgs :: Int -> ExprType -> { argTypes :: Array ExprType, restType :: ExprType }
peelExactFuncArgs n ty
  | n <= 0 = { argTypes: [], restType: ty }
  | otherwise = case ty of
      Func args ret ->
        let takeCount = min n (Array.length args)
        in if takeCount == Array.length args then
          let next = peelExactFuncArgs (n - takeCount) ret
          in { argTypes: args <> next.argTypes, restType: next.restType }
        else
          { argTypes: Array.take takeCount args, restType: Func (Array.drop takeCount args) ret }
      _ -> { argTypes: Array.replicate n Any, restType: Any }

extractUnaryFunc :: ExprType -> Maybe { accType :: ExprType, retType :: ExprType }
extractUnaryFunc = case _ of
  Func [ a ] r -> Just { accType: a, retType: r }
  Func args r -> case Array.uncons args of
    Just { head, tail } -> Just { accType: head, retType: Func tail r }
    Nothing -> Nothing
  _ -> Nothing

inferUnaryFnType :: Array NeutralExpr -> Maybe { accType :: ExprType, retType :: ExprType }
inferUnaryFnType exprs =
  case Array.findMap (\e -> annotation e >>= extractUnaryFunc) exprs of
    Just found -> Just found
    Nothing ->
      if any (\e -> case strip e of
          Abs _ _ -> true
          _ -> false) exprs then
        Just { accType: Any, retType: Any }
      else Nothing

matchModVar :: ModuleName -> NeutralExpr -> Maybe Ident
matchModVar modName expr = case strip expr of
  Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just modName -> Just name
  _ -> Nothing

matchSelfCall :: ModuleName -> Ident -> Int -> NeutralExpr -> Maybe (Array NeutralExpr)
matchSelfCall modName origName k expr = do
  { head, args } <- collectCoercedApp expr
  name <- matchModVar modName head
  if name == origName && Array.length args == k then Just args else Nothing

mentionsModVar :: ModuleName -> Ident -> NeutralExpr -> Boolean
mentionsModVar modName target = go
  where
  go (NeutralExpr syn) = case syn of
    Var (Qualified mbMod name) -> name == target && (mbMod == Nothing || mbMod == Just modName)
    _ -> Syn.anySyntaxChild go syn

mentionsAnyLevel :: Set Level -> NeutralExpr -> Boolean
mentionsAnyLevel targets (NeutralExpr syn) = case syn of
  Local _ lvl -> Set.member lvl targets
  Abs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  UncurriedAbs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  UncurriedEffectAbs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  Let _ lvl val body ->
    mentionsAnyLevel targets val || (let next = Set.delete lvl targets in not (Set.isEmpty next) && mentionsAnyLevel next body)
  EffectBind _ lvl val body ->
    mentionsAnyLevel targets val || (let next = Set.delete lvl targets in not (Set.isEmpty next) && mentionsAnyLevel next body)
  LetRec lvl bindings body ->
    let next = Set.delete lvl targets
    in not (Set.isEmpty next) && (any (mentionsAnyLevel next <<< snd) bindings || mentionsAnyLevel next body)
  _ -> Syn.anySyntaxChild (mentionsAnyLevel targets) syn

hasImpureSyntax :: NeutralExpr -> Boolean
hasImpureSyntax (NeutralExpr syn) = case syn of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  EffectDefer _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  UncurriedEffectAbs _ _ -> true
  _ -> Syn.anySyntaxChild hasImpureSyntax syn

hasImpureOrFail :: NeutralExpr -> Boolean
hasImpureOrFail (NeutralExpr syn) = case syn of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  EffectDefer _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  UncurriedEffectAbs _ _ -> true
  Fail _ -> true
  _ -> Syn.anySyntaxChild hasImpureOrFail syn

collectProductLeaves :: NeutralExpr -> Maybe { ctorQual :: Qualified Ident, arity :: Int, leaves :: Array (Array (Tuple String NeutralExpr)) }
collectProductLeaves root = do
  leaves <- go root
  first <- Array.head leaves
  let arity = Array.length first.fields
  if all (\l -> l.ctorQual == first.ctorQual && Array.length l.fields == arity) leaves then
    Just { ctorQual: first.ctorQual, arity, leaves: map _.fields leaves }
  else
    Nothing
  where
  go expr = case strip expr of
    Fail _ -> Just []
    Let _ _ _ body -> go body
    Branch cases fb -> do
      cs <- traverse (\(Pair _ b) -> go b) (NEA.toArray cases)
      f <- go fb
      Just (Array.concat cs <> f)
    CtorSaturated ctorQual ProductType _ _ fields ->
      Just [ { ctorQual, fields } ]
    _ -> Nothing

collectBodyLeaves :: NeutralExpr -> Array NeutralExpr
collectBodyLeaves expr = case strip expr of
  Fail _ -> []
  Let _ _ _ body -> collectBodyLeaves body
  Branch cases fb -> Array.concatMap (\(Pair _ b) -> collectBodyLeaves b) (NEA.toArray cases) <> collectBodyLeaves fb
  _ -> [ expr ]

hasLetBoundRecCall :: ModuleName -> Ident -> Int -> NeutralExpr -> Boolean
hasLetBoundRecCall modName origName k expr = case strip expr of
  Let _ _ rhs body ->
    case matchSelfCall modName origName k rhs of
      Just _ -> true
      Nothing -> hasLetBoundRecCall modName origName k body
  Branch cases fb ->
    any (\(Pair _ b) -> hasLetBoundRecCall modName origName k b) cases || hasLetBoundRecCall modName origName k fb
  _ -> false

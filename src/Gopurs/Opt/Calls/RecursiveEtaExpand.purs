module Gopurs.Opt.Calls.RecursiveEtaExpand (optimize) where

import Prelude

import Control.Alternative (guard)
import Control.Monad.State (State, evalState, get, put, runState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldM, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Effect (Effect)
import Effect.Ref as ERef
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Opt.Calls.EndoWorkers as EndoWorkers
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, hasRecursion, maximumLevel, substitute)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Ref = Tuple (Maybe Ident) Level

type PromotedWorker =
  { origName :: Ident
  , workerName :: Ident
  , origArity :: Int
  , extraArity :: Int
  , totalArity :: Int
  , workerType :: ExprType
  }

-- | General curried-arity promotion and constructor-continuation fusion:
-- | 1. Simplifies `EffectBind x <- EffectPure v; body` to `Let x = v in body`,
-- |    eliminates dead `CtorSaturated` bindings whose only uses are tag checks
-- |    and field projections, and performs bounded Case-of-Case fusion on
-- |    `Let x = Branch ... in Branch (OpIsTag _ x)`.
-- | 2. Promotes top-level recursive curried functions `f p1..pk = ... \q1..qm -> ...`
-- |    to a direct `(k + m)`-arg recursive worker `__gopurs_eta_f` (with a tiny
-- |    compatibility wrapper at `f`) and rewrites saturated call sites across
-- |    the module so TCO turns monad-transformer & parser loops into Go `for` loops.
-- | 3. Hoists loop-invariant pure `Let`s out of single-binding `LetRec`s and
-- |    eta-expands `LetRec` bindings when all call sites are saturated.
optimize :: BackendModule -> BackendModule
optimize mod =
  let
    stateDicts = collectLocalStateIdentityDicts mod
    simplified1 = mapBindings (simplifyBinding stateDicts) mod
    promotedTop = promoteTopLevelRec simplified1
    promotedEndo = EndoWorkers.optimize promotedTop
    inlinedHelpers = inlineSingleUseDestructuredHelpers promotedEndo
    promotedLocal = mapBindings promoteLocalLetRecBinding inlinedHelpers
    simplified2 = mapBindings (simplifyBindingUpTo stateDicts 3) promotedLocal
    prunedLocal = mapBindings pruneAlwaysCtorBinding simplified2
  in
    prunedLocal

collectLocalStateIdentityDicts :: BackendModule -> Set.Set String
collectLocalStateIdentityDicts mod =
  let
    allBinds = Array.concatMap _.bindings mod.bindings
    isQual m n e = case strip e of
      Var (Qualified (Just (ModuleName m')) (Ident n')) -> m' == m && n' == n
      _ -> false
    isLocalRef e = case strip e of
      Var (Qualified mbMod (Ident n)) ->
        if mbMod == Nothing || mbMod == Just mod.name then Just n else Nothing
      _ -> Nothing
    isApplyStateT e = case collectApp e of
      Just { head, args: [ inner ] } ->
        isQual "Control.Monad.State.Trans" "applyStateT" head && isQual "Data.Identity" "monadIdentity" inner
      _ -> false
    isApplicativeStateT e = case collectApp e of
      Just { head, args: [ inner ] } ->
        isQual "Control.Monad.State.Trans" "applicativeStateT" head && isQual "Data.Identity" "monadIdentity" inner
      _ -> false
    applyDicts = foldl
      (\acc (Tuple (Ident name) val) -> if isApplyStateT val then Set.insert name acc else acc)
      Set.empty
      allBinds
    isApply0Thunk e = case strip e of
      Abs params body ->
        let grouped = peelOuterAbs (NeutralExpr (Abs params body))
        in Array.length grouped.params == 1
          && (isApplyStateT grouped.body || case isLocalRef grouped.body of
                Just n -> Set.member n applyDicts
                Nothing -> false)
      _ -> false
    isStatePureFn e = case strip e of
      Abs params body ->
        let grouped = peelOuterAbs (NeutralExpr (Abs params body))
        in case grouped.params of
          [ Tuple _ aLvl, Tuple _ sLvl ] -> case strip grouped.body of
            CtorSaturated _ _ _ (Ident "Tuple") [ Tuple _ e0, Tuple _ e1 ] ->
              isLvl aLvl e0 && isLvl sLvl e1
            _ -> false
          _ -> false
      _ -> false
    isLvl l e = case strip e of
      Local _ l' -> l' == l
      _ -> false
    isInlinedStateApp val = case strip val of
      Lit (LitRecord props) ->
        let findProp k = Array.findMap (\(Prop p v) -> if p == k then Just v else Nothing) props
        in case findProp "Apply0", findProp "pure" of
          Just a0, Just p -> isApply0Thunk a0 && isStatePureFn p
          _, _ -> false
      CtorSaturated _ _ _ (Ident "Applicative") fields ->
        case map snd fields of
          [ a0, p ] -> isApply0Thunk a0 && isStatePureFn p
          _ -> false
      _ -> false
  in
    foldl
      (\acc (Tuple (Ident name) val) ->
        if isApplicativeStateT val || isInlinedStateApp val then Set.insert name acc else acc)
      Set.empty
      allBinds

mapBindings :: (NeutralExpr -> NeutralExpr) -> BackendModule -> BackendModule
mapBindings f mod = mod
  { bindings = map (\group -> group
      { bindings = map (\(Tuple name expr) -> Tuple name (f expr)) group.bindings }) mod.bindings
  }

-- ---- Utilities ----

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

rewrapTyped :: NeutralExpr -> NeutralExpr -> NeutralExpr
rewrapTyped (NeutralExpr (Typed ty _)) inner = NeutralExpr (Typed ty inner)
rewrapTyped _ inner = inner

freshLevel :: State Int Level
freshLevel = do
  n <- get
  put (n + 1)
  pure (Level n)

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

rebuildApp :: NeutralExpr -> Array NeutralExpr -> NeutralExpr
rebuildApp head args = case NEA.fromArray args of
  Just nonEmpty -> NeutralExpr (App head nonEmpty)
  Nothing -> head

isPureTrivial :: NeutralExpr -> Boolean
isPureTrivial expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  _ -> false

isPureRhs :: NeutralExpr -> Boolean
isPureRhs expr = case strip expr of
  EffectBind _ _ _ _ -> false
  EffectPure _ -> false
  EffectDefer _ -> false
  PrimEffect _ -> false
  UncurriedEffectApp _ _ -> false
  _ -> true

isPureHoistable :: NeutralExpr -> Boolean
isPureHoistable expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  Abs _ _ -> true
  Accessor base _ -> isPureHoistable base
  App fn args -> isPureHoistable fn && all isPureHoistable args
  CtorSaturated _ _ _ _ fields -> all (isPureHoistable <<< snd) fields
  _ -> false

exprSizeCapped :: Int -> NeutralExpr -> Int
exprSizeCapped limit = go 0
  where
  go acc _ | acc > limit = acc
  go acc (NeutralExpr syn) = case syn of
    Typed _ inner -> go acc inner
    Syn.TypeApp inner _ -> go acc inner
    _ -> foldl go (acc + 1) syn

exprSizeExceeds :: Int -> NeutralExpr -> Boolean
exprSizeExceeds limit expr = exprSizeCapped limit expr > limit

mentionsAnyLevel :: Set.Set Level -> NeutralExpr -> Boolean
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
  _ -> any (mentionsAnyLevel targets) syn

-- ============================================================================
-- PHASE 1: EffectBind(EffectPure) + Dead Constructor + Case-of-Case Fusion
-- ============================================================================

simplifyBinding :: Set.Set String -> NeutralExpr -> NeutralExpr
simplifyBinding stateDicts expr = (simplifyBindingStep stateDicts expr).expr

simplifyBindingUpTo :: Set.Set String -> Int -> NeutralExpr -> NeutralExpr
simplifyBindingUpTo stateDicts n expr
  | n <= 0 = expr
  | otherwise =
      let step = simplifyBindingStep stateDicts expr
      in if step.changed then simplifyBindingUpTo stateDicts (n - 1) step.expr else step.expr

simplifyBindingStep :: Set.Set String -> NeutralExpr -> { expr :: NeutralExpr, changed :: Boolean }
simplifyBindingStep stateDicts expr = unsafePerformEffect do
  levelRef <- ERef.new (maximumLevel expr + 1)
  changedRef <- ERef.new false
  res <- simplifyExprFast stateDicts levelRef changedRef expr
  changed <- ERef.read changedRef
  pure { expr: res, changed }

isLeafSyntax :: forall a. BackendSyntax a -> Boolean
isLeafSyntax = case _ of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  Fail _ -> true
  CtorDef _ _ _ _ -> true
  _ -> false

runStateWithRef :: forall a. ERef.Ref Int -> ERef.Ref Boolean -> State Int a -> Effect a
runStateWithRef levelRef changedRef action = do
  current <- ERef.read levelRef
  let Tuple out next = runState action current
  ERef.write next levelRef
  ERef.write true changedRef
  pure out

simplifyExpr :: NeutralExpr -> State Int NeutralExpr
simplifyExpr expr = do
  lvl <- get
  let
    Tuple res nextLvl = unsafePerformEffect do
      levelRef <- ERef.new lvl
      changedRef <- ERef.new false
      out <- simplifyExprFast Set.empty levelRef changedRef expr
      next <- ERef.read levelRef
      pure (Tuple out next)
  put nextLvl
  pure res

simplifyExprFast :: Set.Set String -> ERef.Ref Int -> ERef.Ref Boolean -> NeutralExpr -> Effect NeutralExpr
simplifyExprFast stateDicts levelRef changedRef original@(NeutralExpr syn) = case syn of
  _ | isLeafSyntax syn -> pure original
  EffectBind mbIdent lvl rhs body -> do
    rhs' <- simplifyExprFast stateDicts levelRef changedRef rhs
    body' <- simplifyExprFast stateDicts levelRef changedRef body
    case strip rhs' of
      EffectPure val -> do
        ERef.write true changedRef
        simplifyLetFast stateDicts levelRef changedRef original mbIdent lvl val body'
      _ ->
        case tryProjectEffectBindCtor mbIdent lvl rhs' body' of
          Just projected -> runStateWithRef levelRef changedRef projected
          Nothing -> pure (NeutralExpr (EffectBind mbIdent lvl rhs' body'))
  Let mbIdent lvl rhs body -> do
    rhs' <- simplifyExprFast stateDicts levelRef changedRef rhs
    body' <- simplifyExprFast stateDicts levelRef changedRef body
    simplifyLetFast stateDicts levelRef changedRef original mbIdent lvl rhs' body'
  Branch cases fb -> do
    cases' <- traverse (\(Pair c b) -> Pair <$> simplifyExprFast stateDicts levelRef changedRef c <*> simplifyExprFast stateDicts levelRef changedRef b) cases
    fb' <- simplifyExprFast stateDicts levelRef changedRef fb
    let
      hasConstCond = any (\(Pair c _) -> case strip c of
        Lit (LitBoolean _) -> true
        _ -> false) cases'
    if hasConstCond then do
      ERef.write true changedRef
      pure (simplifyBranch cases' fb')
    else pure (NeutralExpr (Branch cases' fb'))
  _ ->
    NeutralExpr <$> traverse (simplifyExprFast stateDicts levelRef changedRef) syn

simplifyBranch :: NEA.NonEmptyArray (Pair NeutralExpr) -> NeutralExpr -> NeutralExpr
simplifyBranch cases fb = go (NEA.toArray cases) []
  where
  go remaining kept = case Array.uncons remaining of
    Nothing -> case NEA.fromArray kept of
      Nothing -> fb
      Just nonEmpty -> NeutralExpr (Branch nonEmpty fb)
    Just { head: pair@(Pair cond body), tail } -> case strip cond of
      Lit (LitBoolean true) -> case NEA.fromArray kept of
        Nothing -> body
        Just nonEmpty -> NeutralExpr (Branch nonEmpty body)
      Lit (LitBoolean false) -> go tail kept
      _ -> go tail (Array.snoc kept pair)

hasTagTestOn :: Level -> NeutralExpr -> Boolean
hasTagTestOn target (NeutralExpr syn) = case syn of
  PrimOp (Op1 (OpIsTag _) arg) -> case strip arg of
    Local _ l -> l == target
    _ -> false
  Abs refs inner -> not (any (\r -> snd r == target) refs) && hasTagTestOn target inner
  UncurriedAbs refs inner -> not (any (\r -> snd r == target) refs) && hasTagTestOn target inner
  UncurriedEffectAbs refs inner -> not (any (\r -> snd r == target) refs) && hasTagTestOn target inner
  Let _ l val inner -> hasTagTestOn target val || (l /= target && hasTagTestOn target inner)
  EffectBind _ l val inner -> hasTagTestOn target val || (l /= target && hasTagTestOn target inner)
  LetRec l bindings inner -> l /= target && (any (hasTagTestOn target <<< snd) bindings || hasTagTestOn target inner)
  _ -> any (hasTagTestOn target) syn

simplifyLet :: NeutralExpr -> Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> State Int NeutralExpr
simplifyLet original mbIdent lvl rhs body = do
  current <- get
  let
    Tuple res nextLvl = unsafePerformEffect do
      levelRef <- ERef.new current
      changedRef <- ERef.new false
      out <- simplifyLetFast Set.empty levelRef changedRef original mbIdent lvl rhs body
      next <- ERef.read levelRef
      pure (Tuple out next)
  put nextLvl
  pure res

simplifyLetFast :: Set.Set String -> ERef.Ref Int -> ERef.Ref Boolean -> NeutralExpr -> Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> Effect NeutralExpr
simplifyLetFast stateDicts levelRef changedRef original mbIdent lvl rhs body =
  case strip rhs of
    CtorSaturated ctor _ _ _ fields ->
      case tryElimDeadCtor lvl ctor fields body of
        Just eliminated -> runStateWithRef levelRef changedRef eliminated
        Nothing ->
          if hasTagTestOn lvl body then do
            ERef.write true changedRef
            pure (NeutralExpr (Let mbIdent lvl rhs (rewriteDeadCtor lvl ctor Map.empty body)))
          else pure (NeutralExpr (Let mbIdent lvl rhs body))
    Let aId aLvl aVal aInner | isPureRhs aVal && canFloatLetRhs aInner -> do
      -- Float leading pure Let out of RHS with fresh level so dead-ctor & Case-of-Case cascade
      ERef.write true changedRef
      current <- ERef.read levelRef
      ERef.write (current + 1) levelRef
      let
        fl = Level current
        renamedInner = substitute aLvl (NeutralExpr (Local aId fl)) aInner
      innerSimplified <- simplifyLetFast stateDicts levelRef changedRef original mbIdent lvl renamedInner body
      pure (NeutralExpr (Let aId fl aVal innerSimplified))
    _ ->
      case tryElimProductIdentityCtor lvl rhs body of
        Just simplified -> do
          ERef.write true changedRef
          pure simplified
        Nothing -> case tryInlineSingleUseLambda stateDicts lvl rhs body of
          Just inlined -> runStateWithRef levelRef changedRef inlined
          Nothing -> case tryFuseCaseOfCase mbIdent lvl rhs body of
            Just fused -> runStateWithRef levelRef changedRef fused
            Nothing ->
              let _ = original
              in pure (NeutralExpr (Let mbIdent lvl rhs body))

-- Product-type eta law: `let x = e in Ctor x.0 ... x.(k-1)` where `Ctor` is a
-- ProductType constructor (e.g. `Tuple`, `StateT`, single-ctor record wrapper)
-- and `x` is only used in those exact field projections in order -> `e`.
tryElimProductIdentityCtor :: Level -> NeutralExpr -> NeutralExpr -> Maybe NeutralExpr
tryElimProductIdentityCtor target rhs body = case strip body of
  CtorSaturated _ ProductType _ ctorIdent fields | not (Array.null fields) ->
    let
      matchesAll = Array.all
        (\(Tuple idx (Tuple _ fieldExpr)) -> case strip fieldExpr of
          Accessor base (GetCtorField _ _ _ fCtor _ fIdx)
            | fCtor == ctorIdent && fIdx == idx ->
                case strip base of
                  Local _ l -> l == target
                  _ -> false
          _ -> false)
        (Array.mapWithIndex Tuple fields)
    in
      if matchesAll then Just (rewrapTyped body rhs) else Nothing
  _ -> Nothing

canFloatLetRhs :: NeutralExpr -> Boolean
canFloatLetRhs = go 0
  where
  go depth e
    | depth > 4 = false
    | otherwise = case strip e of
        CtorSaturated _ _ _ _ _ -> true
        Branch _ _ -> true
        Let _ _ val inner | isPureRhs val -> go (depth + 1) inner
        _ -> false

-- Inline a single-use Let-bound lambda directly into its sole application site,
-- beta-reducing its arguments.
-- - A bare lambda (`\p1..pk -> body`, with no outer Let doing work at the binding
--   site) does zero work when defined, so beta-reducing its sole saturated call
--   site is safe even inside a closure or LetRec (no code duplication, no work
--   moved into a loop), enabling Case-of-Case fusion across the call boundary.
-- - A lambda wrapped in <= 3 pure Lets (or a Branch of lambdas) is only inlined
--   outside closures/LetRecs so outer Let work is never sunk into a loop.
tryInlineSingleUseLambda :: Set.Set String -> Level -> NeutralExpr -> NeutralExpr -> Maybe (State Int NeutralExpr)
tryInlineSingleUseLambda stateDicts target rhs body =
  if isBareAbs rhs then do
    guard (not (exprSizeExceeds 160 rhs))
    guard (not (hasRecursion rhs))
    let arity = Array.length (peelOuterAbs rhs).params
    let stats = analyzeSingleApp target true arity body
    let okCount = stats.count == 1 || (stats.count == 2 && not (exprSizeExceeds 60 rhs))
    guard (okCount && stats.safe)
    pure (replaceSingleApp target rhs body)
  else if isPureLetLambda 0 rhs then do
    guard (not (exprSizeExceeds 80 rhs))
    guard (not (hasRecursion rhs))
    let stats = analyzeSingleApp target false 1 body
    guard (stats.count == 1 && stats.safe)
    pure (replaceSingleApp target rhs body)
  else if isPureStateArrayTraverse stateDicts rhs then do
    guard (not (exprSizeExceeds 120 rhs))
    guard (not (hasRecursion rhs))
    let stats = analyzeSingleApp target false 1 body
    guard (stats.count == 1 && stats.safe)
    pure (replaceSingleApp target rhs body)
  else do
    guard (isPureBranchLambda 0 rhs)
    guard (not (exprSizeExceeds 400 rhs))
    guard (not (hasRecursion rhs))
    guard (isImmediateTrivialAppOf target body)
    let stats = analyzeSingleApp target false 1 body
    guard (stats.count == 1 && stats.safe)
    pure (replaceSingleApp target rhs body)

isBareAbs :: NeutralExpr -> Boolean
isBareAbs expr = case strip expr of
  Abs _ _ -> true
  _ -> false

isPureStateArrayTraverse :: Set.Set String -> NeutralExpr -> Boolean
isPureStateArrayTraverse stateDicts expr = case collectApp expr of
  Just { head, args } ->
    let
      isTraverseArr = case strip head of
        Accessor dict (GetProp "traverse") ->
          isQual "Data.Traversable" "traversableArray" dict && Array.length args == 3
        _ ->
          (isQual "Data.Traversable" "traverse" head && Array.length args == 4 && maybe false (isQual "Data.Traversable" "traversableArray") (Array.index args 0))
            || ((isQual "Data.TraversableWithIndex" "traverseWithIndex" head || isQual "Data.TraversableWithIndex" "traverseWithIndexDefault" head)
                && Array.length args == 4 && maybe false (isQual "Data.TraversableWithIndex" "traversableWithIndexArray") (Array.index args 0))
      appDictIdx = Array.length args - 3
      isStateAppDict = case Array.index args appDictIdx of
        Just d -> isStateIdentityAppDict d
        Nothing -> false
    in
      isTraverseArr && isStateAppDict && all isPureHoistable args
  Nothing -> false
  where
  maybe def f = case _ of
    Just x -> f x
    Nothing -> def
  isQual modName ident e = case strip e of
    Var (Qualified (Just (ModuleName m)) (Ident n)) -> m == modName && n == ident
    _ -> false
  isStateIdentityAppDict d = case collectApp d of
    Just { head: h, args: [ inner ] } ->
      isQual "Control.Monad.State.Trans" "applicativeStateT" h && isQual "Data.Identity" "monadIdentity" inner
    _ -> case strip d of
      Var (Qualified _ (Ident n)) -> Set.member n stateDicts
      _ -> false

isPureLetLambda :: Int -> NeutralExpr -> Boolean
isPureLetLambda depth expr
  | depth > 3 = false
  | otherwise = case strip expr of
      Abs _ _ -> true
      Let _ _ val inner | isPureRhs val -> isPureLetLambda (depth + 1) inner
      _ -> false

isPureBranchLambda :: Int -> NeutralExpr -> Boolean
isPureBranchLambda depth expr
  | depth > 3 = false
  | otherwise = case strip expr of
      Branch cases fb ->
        let
          armOk e = case strip e of
            Fail _ -> true
            _ -> isPureLetLambda 0 e || isPureBranchLambda (depth + 1) e
        in
          all (\(Pair _ b) -> armOk b) cases && armOk fb
      Let _ _ val inner | isPureRhs val -> isPureBranchLambda (depth + 1) inner
      _ -> false

isImmediateTrivialAppOf :: Level -> NeutralExpr -> Boolean
isImmediateTrivialAppOf target expr = case collectApp expr of
  Just { head, args } -> case strip head of
    Local _ l | l == target -> not (Array.null args) && all isPureTrivial args
    _ -> false
  Nothing -> case strip expr of
    Let _ l val _ | l /= target -> isImmediateTrivialAppOf target val
    _ -> false

analyzeSingleApp :: Level -> Boolean -> Int -> NeutralExpr -> { count :: Int, safe :: Boolean }
analyzeSingleApp target allowInClosure minArityInClosure = go false
  where
  merge a b = { count: a.count + b.count, safe: a.safe && b.safe }
  go inClosure expr = case collectApp expr of
    Just { head, args } -> case strip head of
      Local _ l | l == target ->
        let
          argStats = foldl (\acc a -> merge acc (go inClosure a)) { count: 0, safe: true } args
          callOk =
            if inClosure then allowInClosure && Array.length args >= minArityInClosure
            else not (Array.null args)
        in { count: 1 + argStats.count, safe: callOk && argStats.safe }
      _ ->
        foldl (\acc a -> merge acc (go inClosure a)) (go inClosure head) args
    Nothing -> case expr of
      NeutralExpr syn -> case syn of
        Local _ l | l == target -> { count: 1, safe: false }
        Abs refs inner ->
          if any (\r -> snd r == target) refs then { count: 0, safe: true }
          else go true inner
        UncurriedAbs refs inner ->
          if any (\r -> snd r == target) refs then { count: 0, safe: true }
          else go true inner
        UncurriedEffectAbs refs inner ->
          if any (\r -> snd r == target) refs then { count: 0, safe: true }
          else go true inner
        Let _ l val inner ->
          let vRes = go inClosure val
          in if l == target then vRes else merge vRes (go inClosure inner)
        EffectBind _ l val inner ->
          let vRes = go inClosure val
          in if l == target then vRes else merge vRes (go inClosure inner)
        LetRec l bindings inner ->
          if l == target then { count: 0, safe: true }
          else foldl (\acc (Tuple _ v) -> merge acc (go true v)) (go inClosure inner) bindings
        _ ->
          foldl (\acc child -> merge acc (go inClosure child)) { count: 0, safe: true } syn

replaceSingleApp :: Level -> NeutralExpr -> NeutralExpr -> State Int NeutralExpr
replaceSingleApp target rhs = go
  where
  go orig@(NeutralExpr syn) = case syn of
    App _ _ -> case collectApp orig of
      Just { head, args } -> case strip head of
        Local _ l | l == target -> do
          args' <- traverse go args
          freshRhs <- freshen rhs
          applied <- applyIntoLetLambda freshRhs args'
          simplifyExpr applied
        _ -> NeutralExpr <$> traverse go syn
      Nothing -> NeutralExpr <$> traverse go syn
    Typed _ _ -> case collectApp orig of
      Just { head, args } -> case strip head of
        Local _ l | l == target -> do
          args' <- traverse go args
          freshRhs <- freshen rhs
          applied <- applyIntoLetLambda freshRhs args'
          simplifyExpr applied
        _ -> NeutralExpr <$> traverse go syn
      Nothing -> NeutralExpr <$> traverse go syn
    Abs refs _ | any (\r -> snd r == target) refs -> pure orig
    UncurriedAbs refs _ | any (\r -> snd r == target) refs -> pure orig
    UncurriedEffectAbs refs _ | any (\r -> snd r == target) refs -> pure orig
    Let mbId l val inner ->
      NeutralExpr <$> (Let mbId l <$> go val <*> (if l == target then pure inner else go inner))
    EffectBind mbId l val inner ->
      NeutralExpr <$> (EffectBind mbId l <$> go val <*> (if l == target then pure inner else go inner))
    LetRec l _ _ | l == target -> pure orig
    _ -> NeutralExpr <$> traverse go syn

-- Apply arguments to `(Let a = v1 in ... Abs [p1..pn] body)` preserving evaluation
-- order of non-trivial arguments via fresh Lets before substituting into the body.
applyIntoLetLambda :: NeutralExpr -> Array NeutralExpr -> State Int NeutralExpr
applyIntoLetLambda lam args
  | Array.null args = pure lam
  | otherwise = case strip lam of
      Let mbId l val inner -> do
        applied <- applyIntoLetLambda inner args
        pure (NeutralExpr (Let mbId l val applied))
      Branch cases fb -> do
        let
          bindBranchArg acc argExpr =
            if isPureTrivial argExpr then
              pure (acc { refs = Array.snoc acc.refs argExpr })
            else do
              al <- freshLevel
              let refNode = case annotation argExpr of
                    Just ty -> NeutralExpr (Typed ty (NeutralExpr (Local Nothing al)))
                    Nothing -> NeutralExpr (Local Nothing al)
              pure
                { lets: Array.snoc acc.lets { mbId: Nothing, lvl: al, val: argExpr }
                , refs: Array.snoc acc.refs refNode
                }
        bound <- foldM bindBranchArg { lets: [], refs: [] } args
        let
          applyArm arm = case strip arm of
            Fail _ -> pure arm
            _ -> applyIntoLetLambda arm bound.refs
        cases' <- traverse (\(Pair cond arm) -> Pair cond <$> applyArm arm) cases
        fb' <- applyArm fb
        let branched = NeutralExpr (Branch cases' fb')
        pure (Array.foldr (\h acc -> NeutralExpr (Let h.mbId h.lvl h.val acc)) branched bound.lets)
      Abs refs inner -> do
        let
          paramArr = NEA.toArray refs
          nApply = min (Array.length paramArr) (Array.length args)
          appliedArgs = Array.take nApply args
          appliedParams = Array.take nApply paramArr
          leftoverParams = Array.drop nApply paramArr
          leftoverArgs = Array.drop nApply args
          bindArg acc (Tuple (Tuple pId pLvl) argExpr) =
            if isPureTrivial argExpr then
              pure (acc { subst = Array.snoc acc.subst (Tuple pLvl argExpr) })
            else do
              al <- freshLevel
              let refNode = case annotation argExpr of
                    Just ty -> NeutralExpr (Typed ty (NeutralExpr (Local pId al)))
                    Nothing -> NeutralExpr (Local pId al)
              pure
                { lets: Array.snoc acc.lets { mbId: pId, lvl: al, val: argExpr }
                , subst: Array.snoc acc.subst (Tuple pLvl refNode)
                }
        bound <- foldM bindArg { lets: [], subst: [] } (Array.zip appliedParams appliedArgs)
        let innerSubst = foldl (\e (Tuple pLvl aExpr) -> substitute pLvl aExpr e) inner bound.subst
        result <- case NEA.fromArray leftoverParams of
          Just remParams -> pure (NeutralExpr (Abs remParams innerSubst))
          Nothing -> applyIntoLetLambda innerSubst leftoverArgs
        pure (Array.foldr (\h acc -> NeutralExpr (Let h.mbId h.lvl h.val acc)) result bound.lets)
      _ ->
        pure (rebuildApp lam args)

-- When `EffectBind v <- rhs; body` returns a uniform `EffectPure (Ctor ...)`
-- on every leaf of `rhs` (through Branch/Let/EffectBind/EffectDefer) and `body`
-- only inspects `OpIsTag` or accesses a single field `idx` of `v`, project
-- field `idx` directly at each `EffectPure` leaf to eliminate heap allocation
-- of the intermediate constructor (e.g. `StateT s Effect` `Tuple`).
tryProjectEffectBindCtor :: Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> Maybe (State Int NeutralExpr)
tryProjectEffectBindCtor mbIdent target rhs body = do
  let summary = analyzeCtorUses target 16 body
  guard (summary.safe && summary.total > 0)
  fieldIdx <- case Map.toUnfoldable summary.fieldCounts :: Array (Tuple Int Int) of
    [ Tuple idx _ ] -> Just idx
    _ -> Nothing
  ctor <- findUniformEffectCtor 0 fieldIdx rhs
  guard (allEffectLeavesCtor 0 ctor fieldIdx rhs)
  pure do
    rhsProjected <- projectEffectLeaves ctor fieldIdx rhs
    let fieldType = findEffectCtorFieldType 0 fieldIdx rhs
    let bodyRewritten = rewriteProjectedEffectBind target ctor fieldIdx mbIdent fieldType body
    pure (NeutralExpr (EffectBind mbIdent target rhsProjected bodyRewritten))
  where
  findUniformEffectCtor depth idx expr
    | depth > 8 = Nothing
    | otherwise = case strip expr of
        EffectPure val -> case strip val of
          CtorSaturated c _ _ _ fields | idx < Array.length fields -> Just c
          _ -> Nothing
        EffectDefer inner -> findUniformEffectCtor (depth + 1) idx inner
        EffectBind _ _ _ inner -> findUniformEffectCtor (depth + 1) idx inner
        Let _ _ _ inner -> findUniformEffectCtor (depth + 1) idx inner
        Branch cases fb ->
          case Array.findMap (\(Pair _ b) -> findUniformEffectCtor (depth + 1) idx b) (NEA.toArray cases) of
            Just c -> Just c
            Nothing -> findUniformEffectCtor (depth + 1) idx fb
        _ -> Nothing

  allEffectLeavesCtor depth ctor idx expr
    | depth > 8 = false
    | otherwise = case strip expr of
        EffectPure val -> case strip val of
          CtorSaturated c _ _ _ fields -> c == ctor && idx < Array.length fields
          _ -> false
        EffectDefer inner -> allEffectLeavesCtor (depth + 1) ctor idx inner
        EffectBind _ _ _ inner -> allEffectLeavesCtor (depth + 1) ctor idx inner
        Let _ _ _ inner -> allEffectLeavesCtor (depth + 1) ctor idx inner
        Branch cases fb ->
          all (\(Pair _ b) -> allEffectLeavesCtor (depth + 1) ctor idx b) cases && allEffectLeavesCtor (depth + 1) ctor idx fb
        Fail _ -> true
        _ -> false

  findEffectCtorFieldType depth idx expr
    | depth > 8 = Nothing
    | otherwise = case strip expr of
        EffectPure val -> case strip val of
          CtorSaturated _ _ _ _ fields -> Array.index fields idx >>= (annotation <<< snd)
          _ -> Nothing
        EffectDefer inner -> findEffectCtorFieldType (depth + 1) idx inner
        EffectBind _ _ _ inner -> findEffectCtorFieldType (depth + 1) idx inner
        Let _ _ _ inner -> findEffectCtorFieldType (depth + 1) idx inner
        Branch cases fb ->
          case Array.findMap (\(Pair _ b) -> findEffectCtorFieldType (depth + 1) idx b) (NEA.toArray cases) of
            Just ty -> Just ty
            Nothing -> findEffectCtorFieldType (depth + 1) idx fb
        _ -> Nothing

  projectEffectLeaves ctor idx orig@(NeutralExpr syn) = case syn of
    Typed _ inner -> projectEffectLeaves ctor idx inner
    Syn.TypeApp inner _ -> projectEffectLeaves ctor idx inner
    EffectPure val -> case strip val of
      CtorSaturated c _ _ _ fields | c == ctor, Just (Tuple _ keptExpr) <- Array.index fields idx -> do
        let
          bindDropped acc (Tuple i (Tuple _ fExpr)) =
            if i == idx || isPureTrivial fExpr then pure acc
            else do
              fl <- freshLevel
              pure (Array.snoc acc (Tuple fl fExpr))
        dropped <- foldM bindDropped [] (Array.mapWithIndex Tuple fields)
        let pureKept = NeutralExpr (EffectPure keptExpr)
        pure (Array.foldr (\(Tuple fl rhsE) acc -> NeutralExpr (Let Nothing fl rhsE acc)) pureKept dropped)
      _ -> pure orig
    EffectDefer inner -> NeutralExpr <<< EffectDefer <$> projectEffectLeaves ctor idx inner
    EffectBind mId l v inner -> NeutralExpr <<< EffectBind mId l v <$> projectEffectLeaves ctor idx inner
    Let mId l v inner -> NeutralExpr <<< Let mId l v <$> projectEffectLeaves ctor idx inner
    Branch cases fb -> do
      cases' <- traverse (\(Pair c b) -> Pair c <$> projectEffectLeaves ctor idx b) cases
      fb' <- projectEffectLeaves ctor idx fb
      pure (NeutralExpr (Branch cases' fb'))
    _ -> pure orig

  rewriteProjectedEffectBind varLvl ctor idx mId mbFieldTy = go
    where
    isTarget e = case strip e of
      Local _ l -> l == varLvl
      _ -> false
    replacement =
      let loc = NeutralExpr (Local mId varLvl)
      in case mbFieldTy of
        Just ty | isConcreteType ty -> NeutralExpr (Typed ty loc)
        _ -> loc
    go orig@(NeutralExpr syn) = case syn of
      Typed ty inner -> NeutralExpr (Typed ty (go inner))
      Syn.TypeApp inner ty -> NeutralExpr (Syn.TypeApp (go inner) ty)
      PrimOp (Op1 (OpIsTag testCtor) arg) | isTarget arg ->
        NeutralExpr (Typed Boolean (NeutralExpr (Lit (LitBoolean (testCtor == ctor)))))
      Accessor arg (GetCtorField _ _ _ _ _ i) | isTarget arg && i == idx ->
        replacement
      Branch cases fb ->
        simplifyBranch (map (\(Pair c b) -> Pair (go c) (go b)) cases) (go fb)
      Abs refs inner ->
        if any (\r -> snd r == varLvl) refs then orig else NeutralExpr (Abs refs (go inner))
      UncurriedAbs refs inner ->
        if any (\r -> snd r == varLvl) refs then orig else NeutralExpr (UncurriedAbs refs (go inner))
      UncurriedEffectAbs refs inner ->
        if any (\r -> snd r == varLvl) refs then orig else NeutralExpr (UncurriedEffectAbs refs (go inner))
      Let ident l val inner ->
        NeutralExpr (Let ident l (go val) (if l == varLvl then inner else go inner))
      EffectBind ident l val inner ->
        NeutralExpr (EffectBind ident l (go val) (if l == varLvl then inner else go inner))
      LetRec l bindings inner ->
        if l == varLvl then orig
        else NeutralExpr (LetRec l (map (\(Tuple i v) -> Tuple i (go v)) bindings) (go inner))
      _ -> NeutralExpr (map go syn)

-- Analyze uses of `lvl` in `body` to check whether every use is either
-- `OpIsTag _ (Local _ lvl)` or `Accessor (Local _ lvl) (GetCtorField ... idx)`.
type CtorUseSummary =
  { safe :: Boolean
  , total :: Int
  , fieldCounts :: Map.Map Int Int
  }

analyzeCtorUses :: Level -> Int -> NeutralExpr -> CtorUseSummary
analyzeCtorUses target numFields = go
  where
  emptySummary = { safe: true, total: 0, fieldCounts: Map.empty }
  unsafeSummary = { safe: false, total: 1, fieldCounts: Map.empty }
  merge a b =
    { safe: a.safe && b.safe
    , total: a.total + b.total
    , fieldCounts: Map.unionWith (+) a.fieldCounts b.fieldCounts
    }
  isTarget expr = case strip expr of
    Local _ l -> l == target
    _ -> false
  go (NeutralExpr syn) = case syn of
    Typed _ inner -> go inner
    Syn.TypeApp inner _ -> go inner
    Local _ l | l == target -> unsafeSummary
    PrimOp (Op1 (OpIsTag _) arg) | isTarget arg ->
      { safe: true, total: 1, fieldCounts: Map.empty }
    Accessor arg (GetCtorField _ _ _ _ _ idx) | isTarget arg ->
      if idx >= 0 && idx < numFields then
        { safe: true, total: 1, fieldCounts: Map.singleton idx 1 }
      else
        unsafeSummary
    Abs refs inner ->
      if any (\r -> snd r == target) refs then emptySummary else go inner
    UncurriedAbs refs inner ->
      if any (\r -> snd r == target) refs then emptySummary else go inner
    UncurriedEffectAbs refs inner ->
      if any (\r -> snd r == target) refs then emptySummary else go inner
    Let _ l val inner ->
      let vRes = go val
      in if l == target then vRes else merge vRes (go inner)
    EffectBind _ l val inner ->
      let vRes = go val
      in if l == target then vRes else merge vRes (go inner)
    LetRec l bindings inner ->
      if l == target then emptySummary
      else
        let bRes = foldl (\acc (Tuple _ v) -> merge acc (go v)) emptySummary bindings
        in merge bRes (go inner)
    _ ->
      foldl (\acc child -> merge acc (go child)) emptySummary syn

tryElimDeadCtor :: Level -> Qualified Ident -> Array (Tuple String NeutralExpr) -> NeutralExpr -> Maybe (State Int NeutralExpr)
tryElimDeadCtor target ctor fields body =
  let summary = analyzeCtorUses target (Array.length fields) body
  in
    if not summary.safe then Nothing
    else if summary.total == 0 then
      if all (isPureTrivial <<< snd) fields then Just (pure body)
      else Nothing
    else Just do
      -- Bind each field in original order if non-trivial or used > 1 time
      let
        bindField acc (Tuple idx (Tuple _ fieldExpr)) = do
          let count = fromMaybe 0 (Map.lookup idx summary.fieldCounts)
          if count == 0 then
            if isPureTrivial fieldExpr then pure acc
            else do
              fl <- freshLevel
              pure (acc { lets = Array.snoc acc.lets (Tuple fl fieldExpr) })
          else if count == 1 && isPureTrivial fieldExpr then
            pure (acc { replacements = Map.insert idx fieldExpr acc.replacements })
          else do
            fl <- freshLevel
            let refExpr = case annotation fieldExpr of
                  Just ty -> NeutralExpr (Typed ty (NeutralExpr (Local Nothing fl)))
                  Nothing -> NeutralExpr (Local Nothing fl)
            pure
              { lets: Array.snoc acc.lets (Tuple fl fieldExpr)
              , replacements: Map.insert idx refExpr acc.replacements
              }
      plan <- foldM bindField { lets: [], replacements: Map.empty }
        (Array.mapWithIndex Tuple fields)
      let replaced = rewriteDeadCtor target ctor plan.replacements body
      pure (Array.foldr (\(Tuple fl rhs) acc -> NeutralExpr (Let Nothing fl rhs acc)) replaced plan.lets)

rewriteDeadCtor :: Level -> Qualified Ident -> Map.Map Int NeutralExpr -> NeutralExpr -> NeutralExpr
rewriteDeadCtor target ctor replacements = go
  where
  isTarget expr = case strip expr of
    Local _ l -> l == target
    _ -> false
  go orig@(NeutralExpr syn) = case syn of
    Typed ty inner -> NeutralExpr (Typed ty (go inner))
    Syn.TypeApp inner ty -> NeutralExpr (Syn.TypeApp (go inner) ty)
    PrimOp (Op1 (OpIsTag testCtor) arg) | isTarget arg ->
      NeutralExpr (Typed Boolean (NeutralExpr (Lit (LitBoolean (testCtor == ctor)))))
    Accessor arg (GetCtorField _ _ _ _ _ idx) | isTarget arg ->
      fromMaybe orig (Map.lookup idx replacements)
    Branch cases fb ->
      let cases' = map (\(Pair c b) -> Pair (go c) (go b)) cases
          fb' = go fb
      in simplifyBranch cases' fb'
    Abs refs inner ->
      if any (\r -> snd r == target) refs then orig else NeutralExpr (Abs refs (go inner))
    UncurriedAbs refs inner ->
      if any (\r -> snd r == target) refs then orig else NeutralExpr (UncurriedAbs refs (go inner))
    UncurriedEffectAbs refs inner ->
      if any (\r -> snd r == target) refs then orig else NeutralExpr (UncurriedEffectAbs refs (go inner))
    Let ident l val inner ->
      NeutralExpr (Let ident l (go val) (if l == target then inner else go inner))
    EffectBind ident l val inner ->
      NeutralExpr (EffectBind ident l (go val) (if l == target then inner else go inner))
    LetRec l bindings inner ->
      if l == target then orig
      else NeutralExpr (LetRec l (map (\(Tuple i v) -> Tuple i (go v)) bindings) (go inner))
    _ -> NeutralExpr (map go syn)

-- Case-of-Case fusion: `Let x = (Branch ... [CtorSaturated ...]) in Branch [OpIsTag c x => ...]`
isTagMatchOn :: Level -> NeutralExpr -> Boolean
isTagMatchOn target body = case strip body of
  Branch cases _ | NEA.length cases <= 3 ->
    all (\(Pair cond _) -> case strip cond of
      PrimOp (Op1 (OpIsTag _) arg) -> case strip arg of
        Local _ l -> l == target
        _ -> false
      _ -> false) cases
  _ -> false

-- Check that `rhs` is a small Branch (optionally under <= 2 pure Lets) with at
-- least one CtorSaturated leaf and bounded non-constructor leaves.
type RhsBranchStats =
  { ctorLeaves :: Int
  , otherLeaves :: Int
  , ctorCounts :: Map.Map (Qualified Ident) Int
  , valid :: Boolean
  }

inspectRhsBranch :: Int -> NeutralExpr -> Maybe RhsBranchStats
inspectRhsBranch depth expr
  | depth > 12 = Nothing
  | otherwise = case strip expr of
      Branch cases fb | NEA.length cases <= 3 ->
        let
          leafStats d e
            | d > 12 = { ctorLeaves: 0, otherLeaves: 1, ctorCounts: Map.empty, valid: false }
            | otherwise = case strip e of
                CtorSaturated c _ _ _ _ ->
                  { ctorLeaves: 1, otherLeaves: 0, ctorCounts: Map.singleton c 1, valid: true }
                Fail _ ->
                  { ctorLeaves: 0, otherLeaves: 0, ctorCounts: Map.empty, valid: true }
                Let _ _ val inner | isPureRhs val -> leafStats (d + 1) inner
                Branch subCases subFb | NEA.length subCases <= 3 ->
                  foldl (\acc (Pair _ b) -> merge acc (leafStats (d + 1) b)) (leafStats (d + 1) subFb) subCases
                _ ->
                  { ctorLeaves: 0, otherLeaves: 1, ctorCounts: Map.empty, valid: true }
          merge s1 s2 =
            { ctorLeaves: s1.ctorLeaves + s2.ctorLeaves
            , otherLeaves: s1.otherLeaves + s2.otherLeaves
            , ctorCounts: Map.unionWith (+) s1.ctorCounts s2.ctorCounts
            , valid: s1.valid && s2.valid
            }
          total = foldl (\acc (Pair _ b) -> merge acc (leafStats (depth + 1) b)) (leafStats (depth + 1) fb) cases
        in if total.valid && total.ctorLeaves >= 1 then Just total else Nothing
      Let _ _ val inner | isPureRhs val -> inspectRhsBranch (depth + 1) inner
      _ -> Nothing

caseOfCaseAddedNodes :: RhsBranchStats -> NeutralExpr -> Int
caseOfCaseAddedNodes stats body = case strip body of
  Branch cases fb ->
    let
      armAdded acc (Pair cond armBody) =
        if acc > 120 then acc
        else case strip cond of
          PrimOp (Op1 (OpIsTag c) _) ->
            let uses = fromMaybe 0 (Map.lookup c stats.ctorCounts) + stats.otherLeaves
            in if uses > 1 then acc + (uses - 1) * exprSizeCapped 121 armBody else acc
          _ -> acc + 121
      fbAdded =
        if stats.otherLeaves > 1 then (stats.otherLeaves - 1) * exprSizeCapped 121 fb
        else 0
    in foldl armAdded fbAdded cases
  _ -> 121

tryFuseCaseOfCase :: Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> Maybe (State Int NeutralExpr)
tryFuseCaseOfCase mbIdent target rhs body = do
  guard (isTagMatchOn target body)
  guard (not (exprSizeExceeds 1200 body))
  guard (not (hasRecursion body))
  stats <- inspectRhsBranch 0 rhs
  guard (stats.ctorLeaves + stats.otherLeaves <= 10)
  guard (stats.otherLeaves <= 2)
  -- Strictly bound net AST duplication across all constructor arms and fallback
  guard (caseOfCaseAddedNodes stats body <= 120)
  pure (pushIntoRhs mbIdent target body rhs)

pushIntoRhs :: Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> State Int NeutralExpr
pushIntoRhs mbIdent target body rhs = case strip rhs of
  Let id' l' val' inner' -> do
    inner'' <- pushIntoRhs mbIdent target body inner'
    pure (NeutralExpr (Let id' l' val' inner''))
  Branch cases fb -> do
    cases' <- traverse (\(Pair c leaf) -> Pair c <$> applyToLeaf leaf) cases
    fb' <- applyToLeaf fb
    pure (simplifyBranch cases' fb')
  _ -> applyToLeaf rhs
  where
  applyToLeaf leaf = case strip leaf of
    Fail msg -> pure (NeutralExpr (Fail msg))
    Let id' l' val' inner' | isPureRhs val' -> do
      inner'' <- applyToLeaf inner'
      pure (NeutralExpr (Let id' l' val' inner''))
    Branch _ _ -> pushIntoRhs mbIdent target body leaf
    CtorSaturated ctor _ _ _ _ ->
      case selectMatchingBranch target ctor body of
        Just (Tuple true _) -> pure leaf
        Just (Tuple false selected) -> do
          freshSelected <- freshen selected
          simplifyLet freshSelected mbIdent target leaf freshSelected
        Nothing -> do
          freshBody <- freshen body
          simplifyLet leaf mbIdent target leaf freshBody
    _ -> do
      freshBody <- freshen body
      freshLvl <- freshLevel
      let renamed = substitute target (NeutralExpr (Local mbIdent freshLvl)) freshBody
      pure (NeutralExpr (Let mbIdent freshLvl leaf renamed))

-- When `leaf` is known to be `CtorSaturated ctor`, resolve the top-level
-- `Branch [OpIsTag c target => b]` immediately. The Boolean flag reports whether
-- the chosen branch simply returns `Local _ target` unchanged.
selectMatchingBranch :: Level -> Qualified Ident -> NeutralExpr -> Maybe (Tuple Boolean NeutralExpr)
selectMatchingBranch target ctor body = case strip body of
  Branch cases fb ->
    let
      pick remaining = case Array.uncons remaining of
        Nothing -> Just fb
        Just { head: Pair cond b, tail } -> case strip cond of
          PrimOp (Op1 (OpIsTag testCtor) arg) | isTarget arg ->
            if testCtor == ctor then Just b else pick tail
          _ -> Nothing
    in case pick (NEA.toArray cases) of
      Just chosen -> Just (Tuple (isTarget chosen) chosen)
      Nothing -> Nothing
  _ -> Nothing
  where
  isTarget expr = case strip expr of
    Local _ l -> l == target
    _ -> false

-- ============================================================================
-- PHASE 2: Top-Level Recursive Curried Arity Promotion
-- ============================================================================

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

isConcreteType :: ExprType -> Boolean
isConcreteType = case _ of
  Any -> false
  TypeVar _ -> false
  _ -> true

mentionsGroupMember :: ModuleName -> Set.Set Ident -> NeutralExpr -> Boolean
mentionsGroupMember modName targets (NeutralExpr syn) = case syn of
  Var (Qualified (Just m) ident) -> m == modName && Set.member ident targets
  _ -> any (mentionsGroupMember modName targets) syn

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
        _ -> all go syn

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

-- ============================================================================
-- PHASE 2B: Single-Caller ADT-Destructuring Helper Inlining
-- ============================================================================
-- When a small non-recursive top-level helper `f p1..pn = <Branch returning Ctor>`
-- is referenced at most once inside its own module, and that sole call site
-- immediately pattern-matches on the returned constructor (`let r = f args in
-- case r of ...`), inline a fresh copy of `f` into that call site so Phase 1's
-- Case-of-Case and Dead-Constructor elimination deforest the intermediate ADT,
-- Tuple, and Record allocations completely (keeping `f` intact for exports).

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

-- ============================================================================
-- PHASE 4: Inductive Always-Returns-Constructor Pruning on Local LetRec
-- ============================================================================
-- For a pure local recursive function `go` whose every base exit returns the
-- same constructor `C` (e.g. `Data.Either.Right`), inductively every terminating
-- call `go(...)` returns `C`. Any redundant wrapper `let r = go(...) in
-- case r of C -> r; Other -> fallback` simplifies directly to `go(...)`, putting
-- the recursive call in tail position so TCO emits a flat Go `for` loop!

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

-- ============================================================================
-- PHASE 3: Local Single-Binding LetRec Hoisting & Eta-Expansion
-- ============================================================================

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

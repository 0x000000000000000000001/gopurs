module Gopurs.Opt.Calls.RecursiveEtaExpand.CaseFusion
  ( applyIntoLetLambda
  , isConcreteType
  , isTagMatchOn
  , simplifyBinding
  , simplifyBindingUpTo
  ) where

import Prelude
import Control.Alternative (guard)
import Control.Monad.State (State, get, put, runState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldM, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Effect (Effect)
import Effect.Ref as ERef
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, hasRecursion, maximumLevel, substitute)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (annotation, collectApp, exprSizeCapped, exprSizeExceeds, freshLevel, isPureHoistable, isPureRhs, isPureTrivial, peelOuterAbs, rebuildApp, rewrapTyped, strip)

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
isConcreteType :: ExprType -> Boolean
isConcreteType = case _ of
  Any -> false
  TypeVar _ -> false
  _ -> true

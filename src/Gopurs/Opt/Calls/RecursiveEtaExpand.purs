module Gopurs.Opt.Calls.RecursiveEtaExpand (optimize) where

import Gopurs.Opt.Calls.EndoWorkers as EndoWorkers
import PureScript.Backend.Optimizer.Convert (BackendModule)
import Gopurs.Opt.Calls.RecursiveEtaExpand.ArityPromotion (inlineSingleUseDestructuredHelpers, promoteLocalLetRecBinding, promoteTopLevelRec, pruneAlwaysCtorBinding)
import Gopurs.Opt.Calls.RecursiveEtaExpand.CaseFusion (simplifyBinding, simplifyBindingUpTo)
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (collectLocalStateIdentityDicts, mapBindings)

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

module Gopurs.Opt.Linear.LinearOrdMapOwned
  ( optimizeDecls
  , hoistShortStrMemberDecls
  ) where

import Prelude
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Gopurs.Ast.GoAst (GoDecl)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (collectCandidateSlots, collectFnMap, computeMutatesFixpoint, computeReadOnlySlots, greatestFixpoint)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse (allSliceOrdMapInsertsFresh)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Rewrite (rewriteDecl)
import Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist as ShortStrHoist

hoistShortStrMemberDecls :: Array GoDecl -> Array GoDecl
hoistShortStrMemberDecls = ShortStrHoist.hoistShortStrMemberDecls

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls =
  let
    fnMap = collectFnMap decls
    readOnlySlots = computeReadOnlySlots fnMap
    initialCandidates = collectCandidateSlots fnMap
    allowed = greatestFixpoint readOnlySlots fnMap initialCandidates
    mutatesMap = computeMutatesFixpoint readOnlySlots fnMap allowed
    uniqueSliceOrdMaps = allSliceOrdMapInsertsFresh fnMap decls
    env = { fnMap, allowed, readOnlySlots, mutatesMap, uniqueSliceOrdMaps, enclosingRetTy: Nothing, enclosingOwnedParams: Set.empty }
  in
    map (rewriteDecl env) decls

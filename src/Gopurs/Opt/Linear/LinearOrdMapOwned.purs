module Gopurs.Opt.Linear.LinearOrdMapOwned
  ( optimizeDecls
  , hoistShortStrMemberDecls
  ) where

import Prelude
import Data.Maybe (Maybe(..))
import Gopurs.Ast.GoAst (GoDecl)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (collectCandidateSlots, collectFnMap, computeMutatesFixpoint, greatestFixpoint)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse (allSliceOrdMapInsertsFresh)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Rewrite (rewriteDecl)
import Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist as ShortStrHoist

hoistShortStrMemberDecls :: Array GoDecl -> Array GoDecl
hoistShortStrMemberDecls = ShortStrHoist.hoistShortStrMemberDecls

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls =
  let
    fnMap = collectFnMap decls
    initialCandidates = collectCandidateSlots fnMap
    allowed = greatestFixpoint fnMap initialCandidates
    mutatesMap = computeMutatesFixpoint fnMap allowed
    uniqueSliceOrdMaps = allSliceOrdMapInsertsFresh fnMap decls
    env = { allowed, mutatesMap, uniqueSliceOrdMaps, enclosingRetTy: Nothing }
  in
    map (rewriteDecl env) decls

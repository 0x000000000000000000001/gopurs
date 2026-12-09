module Gopurs.Opt.Fusion.CatamorphismFusion
  ( optimize
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldMap, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ident)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr)
import Gopurs.Opt.Fusion.CatamorphismFusion.Analysis (FusionPlan, closeReachable, recognizeConsumer)
import Gopurs.Opt.Fusion.CatamorphismFusion.Rewrite (buildFusionPlan, rewriteExprWithPlans)

-- | General catamorphism <-> closed-ADT producer deforestation (hylomorphism fusion).
-- |
-- | Recognizes pure, total structural catamorphisms `eval :: T -> Int` over a
-- | module-local recursive ADT `T` (every constructor covered exhaustively, every
-- | field consumed in left-to-right order by total integer primitives) and closed
-- | pure producer families (single functions, mutually recursive SCCs, non-recursive
-- | wrappers, local `LetRec` loops) returning `T` directly or wrapped in standard
-- | polymorphic containers (`Either`, `Maybe`, `Tuple`).
-- |
-- | When a call site consumes an entry-point producer exclusively through `eval`
-- | (either directly `eval (prod args)` or by destructuring a single-use `Let`
-- | wrapper binding whose `T` payloads only flow into `eval`), synthesizes
-- | specialized clones replacing `T` with `Int` and every `T` constructor with
-- | `eval`'s algebra — eliminating intermediate ADT allocation and traversal while
-- | preserving the original producer and consumer bindings untouched.
optimize :: BackendModule -> BackendModule
optimize mod =
  let
    allBindings = Array.concatMap _.bindings mod.bindings
    recursiveSingle = Array.mapMaybe
      (\group -> case group.recursive, group.bindings of
        true, [ binding ] | not (Map.member (fst binding) mod.foreign) -> Just binding
        _, _ -> Nothing)
      mod.bindings
    consumers = Array.mapMaybe (\(Tuple name value) -> recognizeConsumer mod name value) recursiveSingle
  in
    if Array.null consumers then
      mod
    else
      let
        built = foldl
          (\acc consumer ->
            case buildFusionPlan mod acc.names allBindings consumer of
              Nothing -> acc
              Just { plan, names } -> { names, plans: Array.snoc acc.plans plan })
          { names: WorkerNames.fromModule mod, plans: [] }
          consumers
      in
        if Array.null built.plans then
          mod
        else
          let
            rewritten = map
              (\group -> group
                { bindings = map (\(Tuple name value) ->
                    Tuple name (rewriteExprWithPlans mod.name built.plans value)) group.bindings
                })
              mod.bindings
            usedWorkers = foldMap (foldMap (_.used <<< snd) <<< _.bindings) rewritten
            emittedGroups = Array.concatMap (collectReachableGroups mod.bindings usedWorkers) built.plans
            originalGroups = map
              (\group -> group { bindings = map (\(Tuple name r) -> Tuple name r.expr) group.bindings })
              rewritten
          in
            if Array.null emittedGroups then
              mod
            else
              mod { bindings = emittedGroups <> originalGroups }
collectReachableGroups
  :: Array { recursive :: Boolean, bindings :: Array (Tuple Ident NeutralExpr) }
  -> Set Ident
  -> FusionPlan
  -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident NeutralExpr) }
collectReachableGroups origGroups usedWorkers plan =
  let
    workerToOrig :: Map Ident Ident
    workerToOrig = Map.fromFoldable $
      map (\p -> Tuple p.info.worker p.info.name) (Array.fromFoldable (Map.values plan.allProducers))

    seedOrigs :: Array Ident
    seedOrigs = Array.mapMaybe (\w -> Map.lookup w workerToOrig) (Array.fromFoldable usedWorkers)

    reachable :: Set Ident
    reachable = closeReachable plan.allProducers (Set.fromFoldable seedOrigs) seedOrigs
  in
    if Set.isEmpty reachable then
      []
    else
      Array.mapMaybe
        (\group ->
          let
            cloned = Array.mapMaybe
              (\(Tuple origName _) ->
                if Set.member origName reachable then
                  map (\p -> Tuple p.info.worker p.binding) (Map.lookup origName plan.allProducers)
                else
                  Nothing)
              group.bindings
          in
            if Array.null cloned then Nothing
            else Just { recursive: group.recursive, bindings: cloned })
        origGroups

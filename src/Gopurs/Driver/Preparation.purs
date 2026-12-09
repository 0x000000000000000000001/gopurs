module Gopurs.Driver.Preparation (mapPreparationJobs, runPreparationJobs) where

import Prelude

import Control.Lazy (defer)
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Parallel (parTraverse)
import Data.Array as Array
import Data.List (List(..), (:))
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..), fst, snd)
import Data.Traversable (traverse)
import Effect.Aff (Aff)
import Effect.Class (liftEffect)
import Effect.Ref as Ref

-- Each round reads a fixed snapshot. Only the caller merges returned results,
-- in input order, before allowing the next round to observe them.
-- PBO's transitiveCollectWith owns that merge, its cache and its stopping rule.
-- This dispatcher only schedules a round: constructing Aff must not run a job,
-- and running the same Aff again must recompute every result.
runPreparationJobs :: forall a. Int -> Array (Unit -> a) -> Aff (Array a)
runPreparationJobs configured tasks
  | configured <= 1 || Array.null tasks = defer \_ -> pure (map (_ $ unit) tasks)
  | otherwise = do
      let
        count = Array.length tasks
        workers = min count (min 8 configured)
        chunkSize = max 1 (min 16 ((count + workers * 8 - 1) / (workers * 8)))
        runChunk idx end acc
          | idx >= end = Array.reverse (Array.fromFoldable acc)
          | otherwise = case Array.index tasks idx of
              Nothing -> Array.reverse (Array.fromFoldable acc)
              Just fn -> runChunk (idx + 1) end (fn unit : acc)
      -- Late rounds contain many cheap cache hits and a few expensive rewrites.
      -- Claim small slices atomically instead of assigning one large contiguous
      -- slice to each worker. The reference is fresh on every execution of Aff.
      next <- liftEffect (Ref.new 0)
      let
        worker = tailRecM
          (\results -> do
            start <- liftEffect $ Ref.modify' (\index -> { state: index + chunkSize, value: index }) next
            if start >= count then pure (Done results)
            else defer \_ -> pure $ Loop
              (Tuple start (runChunk start (min count (start + chunkSize)) Nil) : results))
          Nil
      results <- parTraverse (\_ -> worker) (Array.range 0 (workers - 1))
      -- Completion order is deliberately unconstrained; publication order is not.
      pure (Array.concatMap snd (Array.sortWith fst (Array.concatMap Array.fromFoldable results)))

-- Effectful jobs share the bounded dispatcher used by cache reads. Results are
-- returned in input order, after the parallel traversal has joined its workers.
mapPreparationJobs :: forall a b. Int -> (a -> Aff b) -> Array a -> Aff (Array b)
mapPreparationJobs configured task values
  | configured <= 1 || Array.null values = traverse task values
  | otherwise = do
      let count = Array.length values
      let workers = min 8 (min configured count)
      let chunkSize = max 1 (min 8 ((count + workers * 8 - 1) / (workers * 8)))
      let
        -- Index directly instead of calling polymorphic Array.slice so monomorphized
        -- callers (e.g. Array (Module Ann)) avoid O(N) MapBoxSlice reboxing per chunk.
        runChunk start end = tailRecM
          (\st ->
            if st.idx >= end then pure (Done (Array.reverse (Array.fromFoldable st.acc)))
            else case Array.index values st.idx of
              Nothing -> pure (Done (Array.reverse (Array.fromFoldable st.acc)))
              Just val -> do
                res <- task val
                pure (Loop { idx: st.idx + 1, acc: res : st.acc }))
          { idx: start, acc: Nil }
      next <- liftEffect (Ref.new 0)
      let worker = tailRecM
            (\results -> do
              start <- liftEffect $ Ref.modify' (\index -> { state: index + chunkSize, value: index }) next
              if start >= count then pure (Done results)
              else do
                completed <- runChunk start (min count (start + chunkSize))
                pure (Loop (Tuple start completed : results)))
            Nil
      results <- parTraverse (\_ -> worker) (Array.range 0 (workers - 1))
      pure (Array.concatMap snd (Array.sortWith fst (Array.concatMap Array.fromFoldable results)))

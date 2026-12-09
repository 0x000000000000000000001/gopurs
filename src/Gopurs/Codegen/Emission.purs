module Gopurs.Codegen.Emission
  ( EmissionEntry
  , EmissionOptions
  , BatchEmitter
  , Emitter
  , withEmitter
  , withDagEmitter
  , createEmitter
  , createPipelinedEmitter
  ) where

import Prelude

import Data.Array as Array
import Data.Either (Either(..), either)
import Data.Foldable (for_, traverse_)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Effect (Effect)
import Effect.Aff (Aff, attempt, bracket, forkAff, invincible, joinFiber, supervise, throwError)
import Effect.Aff.AVar as AVar
import Effect.Class (liftEffect)
import Effect.Exception (Error, error)
import Effect.Ref as Ref
import Gopurs.Host.Metrics as Metrics
import PureScript.Backend.Optimizer.CoreFn (ModuleName)

type EmissionEntry a =
  { name :: ModuleName
  , imports :: Set ModuleName
  , value :: a
  }

type EmissionOptions =
  { jobs :: Int
  , pipelined :: Boolean
  }

type BatchEmitter a =
  { enqueue :: EmissionEntry a -> Aff Unit
  , finish :: Aff Unit
  }

type Emitter a =
  { enqueue :: EmissionEntry a -> Aff Unit
  , finish :: Aff Unit
  , cancel :: Aff Unit
  }

-- Own the whole build lifetime, including workers forked by the producer.
-- Flush the final batch on success. On failure, supervision cancels and joins
-- children before the bracket drains the emitter. Keep this nesting: producer
-- workers can be suspended publishing results that nobody will consume.
withEmitter
  :: forall a
   . EmissionOptions
  -> (Array a -> Aff Unit)
  -> ((EmissionEntry a -> Aff Unit) -> Aff Unit)
  -> Aff Unit
withEmitter options emit produce =
  bracket create _.cancel \emitter -> supervise do
    produce emitter.enqueue
    Metrics.measureVerbose "emitter drain" \_ -> emitter.finish
  where
  create = liftEffect do
    if options.pipelined then createPipelinedEmitter options.jobs emit
    else do
      emitter <- createEmitter options.jobs emit
      pure { enqueue: emitter.enqueue, finish: emitter.finish, cancel: pure unit }

-- Dependency-driven DAG parallel emitter: each module forks immediately upon
-- enqueue (never stalling the PBO producer), waits ONLY for the fibers of its
-- direct dependencies, and runs `emit` under a bounded worker semaphore.
withDagEmitter
  :: forall a
   . EmissionOptions
  -> (a -> Aff Unit)
  -> ((EmissionEntry a -> Aff Unit) -> Aff Unit)
  -> Aff Unit
withDagEmitter options emit produce
  | not options.pipelined || options.jobs <= 1 =
      withEmitter options (traverse_ emit) produce
  | otherwise =
      bracket create _.cancel \emitter -> supervise do
        produce emitter.enqueue
        Metrics.measureVerbose "emitter drain" \_ -> emitter.finish
  where
  makeSem :: Int -> Effect { acquire :: Aff Unit, release :: Aff Unit }
  makeSem initial = do
    semRef <- Ref.new { permits: initial, waiters: ([] :: Array (AVar.AVar Unit)) }
    let
      acquire :: Aff Unit
      acquire = do
        fast <- liftEffect $ Ref.modify'
          (\s -> if s.permits > 0 then { state: s { permits = s.permits - 1 }, value: true } else { state: s, value: false })
          semRef
        unless fast do
          waiter <- AVar.empty
          queued <- liftEffect $ Ref.modify'
            (\s -> if s.permits > 0
              then { state: s { permits = s.permits - 1 }, value: false }
              else { state: s { waiters = Array.snoc s.waiters waiter }, value: true })
            semRef
          when queued (void (AVar.take waiter))

      release :: Aff Unit
      release = do
        next <- liftEffect $ Ref.modify'
          (\s -> case Array.uncons s.waiters of
            Just { head, tail } -> { state: s { waiters = tail }, value: Just head }
            Nothing -> { state: s { permits = s.permits + 1 }, value: Nothing })
          semRef
        for_ next (\w -> void (AVar.tryPut unit w))
    pure { acquire, release }

  create = liftEffect do
    doneRef <- Ref.new (Map.empty :: Map.Map ModuleName (AVar.AVar (Either Error Unit)))
    allDonesRef <- Ref.new ([] :: Array (AVar.AVar (Either Error Unit)))
    workerSem <- makeSem options.jobs
    slotSem <- makeSem (max 64 (options.jobs * 16))
    cancelled <- Ref.new false
    failure <- Ref.new (Nothing :: Maybe Error)
    let
      waitDone :: AVar.AVar (Either Error Unit) -> Aff Unit
      waitDone done = AVar.read done >>= either throwError pure

      enqueue :: EmissionEntry a -> Aff Unit
      enqueue entry = do
        stopped <- liftEffect (Ref.read cancelled)
        when stopped (throwError (error "Go emission cancelled"))
        stored <- liftEffect (Ref.read failure)
        case stored of
          Just err -> throwError err
          Nothing -> do
            slotSem.acquire
            stoppedAfter <- liftEffect (Ref.read cancelled)
            storedAfter <- liftEffect (Ref.read failure)
            if stoppedAfter then do
              slotSem.release
              throwError (error "Go emission cancelled")
            else case storedAfter of
              Just err -> do
                slotSem.release
                throwError err
              Nothing -> do
                dones <- liftEffect (Ref.read doneRef)
                let
                  depDones = Array.mapMaybe
                    (\dep -> if dep == entry.name then Nothing else Map.lookup dep dones)
                    (Array.fromFoldable entry.imports)
                invincible do
                  done <- AVar.empty
                  outcomeRef <- liftEffect (Ref.new (Nothing :: Maybe (Either Error Unit)))
                  liftEffect do
                    Ref.modify_ (Map.insert entry.name done) doneRef
                    Ref.modify_ (flip Array.snoc done) allDonesRef
                  void $ forkAff $
                    bracket (pure unit)
                      (\_ -> do
                        out <- liftEffect (Ref.read outcomeRef)
                        let
                          final = case out of
                            Just r -> r
                            Nothing -> Left (error "Go emission cancelled")
                        void (AVar.tryPut final done)
                        slotSem.release
                      )
                      \_ -> do
                        result <- attempt do
                          traverse_ waitDone depDones
                          errBefore <- liftEffect (Ref.read failure)
                          case errBefore of
                            Just err -> throwError err
                            Nothing -> bracket workerSem.acquire (const workerSem.release) \_ -> emit entry.value
                        case result of
                          Left err -> liftEffect (Ref.modify_ (\prev -> case prev of
                            Nothing -> Just err
                            Just existing -> Just existing) failure)
                          Right _ -> pure unit
                        liftEffect (Ref.write (Just result) outcomeRef)

      joinAll :: Aff Unit
      joinAll = do
        dones <- liftEffect (Ref.read allDonesRef)
        liftEffect (Ref.write [] allDonesRef)
        traverse_ waitDone dones

      finish :: Aff Unit
      finish = do
        stopped <- liftEffect (Ref.read cancelled)
        unless stopped do
          joinAll
          stored <- liftEffect (Ref.read failure)
          case stored of
            Just err -> throwError err
            Nothing -> pure unit

      cancel :: Aff Unit
      cancel = do
        liftEffect (Ref.write true cancelled)
        void (attempt joinAll)
    pure { enqueue, finish, cancel }

-- Only the builder's coordinator accesses the queue, even when optimisation
-- runs in parallel. Workers receive a completed batch, and their results must
-- be published before a dependent batch starts.
createEmitter
  :: forall a
   . Int
  -> (Array a -> Aff Unit)
  -> Effect (BatchEmitter a)
createEmitter jobs emit = do
  pending <- Ref.new []
  let
    finish = do
      batch <- liftEffect (Ref.read pending)
      unless (Array.null batch) do
        emit (map _.value batch)
        liftEffect (Ref.write [] pending)
    enqueue entry
      | jobs <= 1 = emit [ entry.value ]
      | otherwise = do
          batch <- liftEffect (Ref.read pending)
          -- Optimizer imports include references introduced by cross-module
          -- inlining, so checking only the original TAST imports is insufficient.
          when (Array.any (\queued -> Set.member queued.name entry.imports) batch) finish
          next <- liftEffect (Ref.modify (flip Array.snoc entry) pending)
          when (Array.length next >= jobs) finish
  pure { enqueue, finish }

-- The producer owns the chain; batches are appended as fibers that first wait
-- for their predecessor, so emission stays strictly ordered while the producer
-- keeps converting. When `cap` batches are in flight, the producer
-- waits for the oldest one only (fine backpressure) instead of draining the
-- whole chain. Failures are sticky: the first error is stored and rethrown by
-- later enqueues and by `finish`.
createPipelinedEmitter
  :: forall a
   . Int
  -> (Array a -> Aff Unit)
  -> Effect (Emitter a)
createPipelinedEmitter jobs emit
  | jobs <= 1 = do
      emitter <- createEmitter jobs emit
      pure { enqueue: emitter.enqueue, finish: emitter.finish, cancel: pure unit }
  | otherwise = do
      tail <- Ref.new Nothing
      inFlight <- Ref.new []
      cancelled <- Ref.new false
      failure <- Ref.new Nothing
      let
        cap = max 2 (jobs * 2)

        -- A worker may fail before its owner joins it. Return its error as a
        -- value so Aff cannot rethrow it globally while the producer is busy.
        joinWorker fiber = joinFiber fiber >>= either throwError pure

        joinTail :: Aff Unit
        joinTail = do
          current <- liftEffect (Ref.read tail)
          case current of
            Nothing -> pure unit
            Just fiber -> do
              result <- attempt (joinWorker fiber)
              liftEffect (Ref.write Nothing tail)
              liftEffect (Ref.write [] inFlight)
              either throwError pure result

        waitForSlot = do
          queued <- liftEffect (Ref.read inFlight)
          when (Array.length queued >= cap) do
            case Array.uncons queued of
              Nothing -> pure unit
              Just { head: oldest, tail: rest } -> do
                result <- attempt (joinWorker oldest)
                liftEffect (Ref.write rest inFlight)
                case result of
                  Left err -> do
                    liftEffect (Ref.write (Just err) failure)
                    throwError err
                  Right _ -> pure unit
                waitForSlot

        launch batch = do
          waitForSlot
          previous <- liftEffect (Ref.read tail)
          invincible do
            fiber <- forkAff do
              result <- attempt do
                case previous of
                  Nothing -> pure unit
                  Just previousFiber -> joinWorker previousFiber
                emit batch
              case result of
                Left err -> liftEffect (Ref.write (Just err) failure)
                Right _ -> pure unit
              pure result
            liftEffect (Ref.write (Just fiber) tail)
            liftEffect (Ref.modify_ (flip Array.snoc fiber) inFlight)

      emitter <- createEmitter jobs launch
      let
        enqueue entry = do
          stopped <- liftEffect (Ref.read cancelled)
          when stopped (throwError (error "Go emission cancelled"))
          stored <- liftEffect (Ref.read failure)
          case stored of
            Just err -> throwError err
            Nothing -> emitter.enqueue entry
        finish = do
          stopped <- liftEffect (Ref.read cancelled)
          unless stopped do
            emitter.finish
            joinTail
        cancel = do
          liftEffect (Ref.write true cancelled)
          -- Best effort: drain whatever is already in flight, ignoring errors
          -- (the build is failing for another reason).
          void (attempt joinTail)
      pure { enqueue, finish, cancel }

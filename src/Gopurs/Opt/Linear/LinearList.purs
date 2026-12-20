-- | Consuming TRMC workers for singly-linked Int pointer lists.
-- |
-- | Recognizes module-local singly-linked list ADTs (monomorphic or polymorphic
-- | instantiated at Int) and self-recursive TRMC list transformers of the form
-- |
-- |   f Nil = Nil
-- |   f (Cons h t) = Cons (headExpr h) (f (nextList))
-- |
-- | where nextList is either `t` or `filter (\x -> pred x h) t` for a proven
-- | module-local list filter and a pure total scalar predicate.
-- |
-- | For each admitted transformer, emits a consuming worker that runs as a flat
-- | loop, reuses the dead input Cons cell in place, and (when filtering) relinks
-- | surviving cells in place with zero heap allocations. Only call sites whose
-- | argument is proven freshly constructed (no external aliases) are rewritten
-- | to the consuming worker; all other callers retain the persistent worker.
module Gopurs.Opt.Linear.LinearList (prepare) where

import Prelude
import Control.Alternative (guard)
import Control.Monad.State (State, get, put, runState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Either (Either(..))
import Data.Foldable (all, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Codegen.CodegenState (CodegenMetadata, FunctionInfo)
import Gopurs.Ast.GoAst (GoDecl, GoExpr, GoType(..), sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import Gopurs.Opt.Linear.LinearList.Analysis (abstractions, collectCandidate, collectFilters, collectListShapes, collectTopFolders, collectTopFreshProducers, collectTopRangeProducers, extendLocalFolders, extendLocalProducers, extendLocalRanges, isEmpty, isFreshListExpr, isHarmlessIntAdd, isSimpleInt, localGlobal, mentionsLevel, modulePrefix, spine)
import Gopurs.Opt.Linear.LinearList.Emit (emitFusedRangeFoldWorker, emitWorker)
import Gopurs.Opt.Linear.LinearList.Types (FoldLoop, FreshProducer, FusedWorker, LinearCandidate, ListShape, LocalRef, RangeLoop, RewriteState, TopFolder, TopRangeProducer)
import Gopurs.Opt.IrSyntax (strip)

prepare
  :: CodegenMetadata
  -> BackendModule
  -> { module :: BackendModule, declarations :: Array GoDecl, functions :: Map.Map String FunctionInfo }
prepare metadata mod =
  let
    bindings = Array.concatMap _.bindings mod.bindings
    shapes = collectListShapes metadata mod
    filters = collectFilters mod.name shapes bindings
    initialNames = WorkerNames.fromModule mod
    admitted = foldl (collectCandidate mod.name shapes filters) { names: initialNames, items: [] } mod.bindings
    candidates = Map.fromFoldable $ map (\c -> Tuple c.original c) admitted.items
  in
    if Map.isEmpty candidates then
      { module: mod, declarations: [], functions: Map.empty }
    else
      let
        unit = modulePrefix mod.name
        topProducers = collectTopFreshProducers mod.name shapes bindings
        topRanges = collectTopRangeProducers mod.name shapes bindings
        topFolders = collectTopFolders mod.name shapes bindings
        initState = { names: admitted.names, fusedByKey: Map.empty, fusedItems: [] }
        env =
          { current: mod.name
          , unit
          , shapes
          , topProducers
          , topRanges
          , topFolders
          , candidates
          , localProducers: Map.empty
          , localRanges: Map.empty
          , localFolders: Map.empty
          }
        Tuple rewrittenBindings finalState = runState
          (traverse (\group -> do
            bs <- traverse (\(Tuple name expr) -> Tuple name <$> rewriteExpr env expr) group.bindings
            pure (group { bindings = bs })) mod.bindings)
          initState
        workerDecls = map (emitWorker unit) admitted.items
        fusedDecls = map (emitFusedRangeFoldWorker unit) finalState.fusedItems
        workerFuncs = Map.fromFoldable $ map (\c -> Tuple (sanitizeName (unwrap c.worker))
          { arrayFold: Nothing
          , codePointFold: Nothing
          , pureWorker: Nothing
          , reference: SymbolReference (generated unit c.native)
          , fArgs: [ c.shape.goType ]
          , fRet: c.shape.goType
          , arity: 1
          }) admitted.items
        fusedFuncs = Map.fromFoldable $ map (\f -> Tuple (sanitizeName (unwrap f.worker))
          { arrayFold: Nothing
          , codePointFold: Nothing
          , pureWorker: Nothing
          , reference: SymbolReference (generated unit f.native)
          , fArgs: [ TypeInt64, TypeInt64, TypeInt64 ]
          , fRet: TypeInt64
          , arity: 3
          }) finalState.fusedItems
      in
        { module: mod { bindings = rewrittenBindings }
        , declarations: workerDecls <> fusedDecls
        , functions: Map.union workerFuncs fusedFuncs
        }
type RewriteEnv =
  { current :: ModuleName
  , unit :: String
  , shapes :: Array ListShape
  , topProducers :: Map.Map Ident ListShape
  , topRanges :: Map.Map Ident TopRangeProducer
  , topFolders :: Map.Map Ident TopFolder
  , candidates :: Map.Map Ident LinearCandidate
  , localProducers :: Map.Map LocalRef FreshProducer
  , localRanges :: Map.Map LocalRef RangeLoop
  , localFolders :: Map.Map LocalRef FoldLoop
  }
matchRangeExpr :: RewriteEnv -> ListShape -> NeutralExpr -> Maybe { lower :: NeutralExpr, upper :: NeutralExpr }
matchRangeExpr env shape expr = case strip expr of
  LetRec level bindings body ->
    let nextRanges = extendLocalRanges env.current [ shape ] level bindings env.localRanges
    in do
      res <- matchRangeExpr (env { localRanges = nextRanges }) shape body
      -- Ensure extracted lower/upper do not reference the dropped LetRec level.
      guard (not (mentionsLevel level res.lower) && not (mentionsLevel level res.upper))
      pure res
  _ ->
    let call = spine expr
    in case strip call.head of
      Local mbName lvl -> do
        rl <- Map.lookup (Tuple mbName lvl) env.localRanges
        guard (rl.shape.ty == shape.ty && Array.length call.args == 2)
        upper <- Array.index call.args rl.currIndex
        accInit <- Array.index call.args rl.accIndex
        guard (isEmpty env.current shape accInit && isSimpleInt upper && isSimpleInt rl.limitExpr)
        pure { lower: rl.limitExpr, upper }
      Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just env.current -> do
        tr <- Map.lookup name env.topRanges
        guard (tr.shape.ty == shape.ty && Array.length call.args == 2)
        lower <- Array.index call.args tr.startIndex
        upper <- Array.index call.args tr.endIndex
        guard (isSimpleInt lower && isSimpleInt upper)
        pure { lower, upper }
      _ -> Nothing
matchFoldCall
  :: RewriteEnv
  -> NeutralExpr
  -> Maybe
       { shape :: ListShape
       , listExpr :: NeutralExpr
       , seedExpr :: NeutralExpr
       , stepExpr :: GoExpr
       , isAddFold :: Boolean
       , stepKey :: String
       }
matchFoldCall env expr =
  let call = spine expr
  in case strip call.head of
    Local mbName lvl -> do
      fl <- Map.lookup (Tuple mbName lvl) env.localFolders
      guard (Array.length call.args == fl.arity)
      listExpr <- Array.index call.args fl.listIndex
      seedExpr <- Array.index call.args fl.accIndex
      guard (isSimpleInt seedExpr)
      pure { shape: fl.shape, listExpr, seedExpr, stepExpr: fl.stepExpr, isAddFold: fl.isAddFold, stepKey: fl.stepKey }
    Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just env.current -> do
      tf <- Map.lookup name env.topFolders
      guard (Array.length call.args == tf.arity)
      case tf.requireHarmlessAt of
        Just idx -> do
          fnArg <- Array.index call.args idx
          guard (isHarmlessIntAdd fnArg)
        Nothing -> pure unit
      listExpr <- Array.index call.args tf.listIndex
      seedExpr <- case tf.seedSource of
        Left idx -> Array.index call.args idx
        Right literalSeed -> Just literalSeed
      guard (isSimpleInt seedExpr)
      pure { shape: tf.shape, listExpr, seedExpr, stepExpr: tf.stepExpr, isAddFold: tf.isAddFold, stepKey: tf.stepKey }
    _ -> Nothing
getOrCreateFusedWorker
  :: RewriteEnv
  -> LinearCandidate
  -> GoExpr
  -> Boolean
  -> String
  -> State RewriteState FusedWorker
getOrCreateFusedWorker env cand stepExpr isAddFold stepKey = do
  st <- get
  let key = unwrap cand.original <> "\x00" <> stepKey <> "\x00" <> show isAddFold
  case Map.lookup key st.fusedByKey of
    Just existing -> pure existing
    Nothing -> do
      let worker = WorkerNames.fresh "__gopurs_linear_fold_" cand.original st.names
          native = "Call_" <> env.unit <> "_" <> sanitizeName (unwrap worker)
          fw = { worker, native, candidate: cand, stepExpr, isAddFold }
      put
        { names: WorkerNames.reserve worker st.names
        , fusedByKey: Map.insert key fw st.fusedByKey
        , fusedItems: Array.snoc st.fusedItems fw
        }
      pure fw
rewriteExpr :: RewriteEnv -> NeutralExpr -> State RewriteState NeutralExpr
rewriteExpr env original@(NeutralExpr syn) = case syn of
  LetRec level bindings body -> do
    let entries = NEA.toArray bindings
        allPureLambdas = all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries
        nextEnv = env
          { localProducers = extendLocalProducers env.current env.shapes level bindings env.localProducers
          , localRanges = extendLocalRanges env.current env.shapes level bindings env.localRanges
          , localFolders = extendLocalFolders env.current env.shapes level bindings env.localFolders
          }
    bindings' <- traverse (\(Tuple n rhs) -> Tuple n <$> rewriteExpr env rhs) bindings
    body' <- rewriteExpr nextEnv body
    if allPureLambdas && mentionsLevel level body && not (mentionsLevel level body') then
      pure body'
    else
      pure (NeutralExpr (LetRec level bindings' body'))
  _ ->
    case matchFusedPipeline env original of
      Just matched -> do
        fw <- getOrCreateFusedWorker env matched.candidate matched.stepExpr matched.isAddFold matched.stepKey
        let sig = Func [ Int, Int, Int ] Int
        pure $ NeutralExpr $ Typed Int $ NeutralExpr $ App
          (NeutralExpr $ Typed sig $ NeutralExpr $ Var $ Qualified (Just env.current) fw.worker)
          (NEA.cons' matched.lower [ matched.upper, matched.seed ])
      Nothing ->
        case matchFreshLinearCall env original of
          Just { candidate, arg } -> do
            arg' <- rewriteExpr env arg
            let sig = Func [ candidate.shape.ty ] candidate.shape.ty
            pure $ NeutralExpr $ Typed candidate.shape.ty $ NeutralExpr $ App
              (NeutralExpr $ Typed sig $ NeutralExpr $ Var $ Qualified (Just env.current) candidate.worker)
              (NEA.singleton arg')
          Nothing ->
            NeutralExpr <$> traverse (rewriteExpr env) syn
matchFusedPipeline
  :: RewriteEnv
  -> NeutralExpr
  -> Maybe
       { candidate :: LinearCandidate
       , lower :: NeutralExpr
       , upper :: NeutralExpr
       , seed :: NeutralExpr
       , stepExpr :: GoExpr
       , isAddFold :: Boolean
       , stepKey :: String
       }
matchFusedPipeline env expr = do
  foldInfo <- matchFoldCall env expr
  let transCall = spine foldInfo.listExpr
  target <- localGlobal env.current transCall.head
  cand <- Map.lookup target env.candidates
  guard (cand.shape.ty == foldInfo.shape.ty)
  rangeArg <- case transCall.args of
    [ a ] -> Just a
    _ -> Nothing
  { lower, upper } <- matchRangeExpr env cand.shape rangeArg
  pure
    { candidate: cand
    , lower
    , upper
    , seed: foldInfo.seedExpr
    , stepExpr: foldInfo.stepExpr
    , isAddFold: foldInfo.isAddFold
    , stepKey: foldInfo.stepKey
    }
matchFreshLinearCall :: RewriteEnv -> NeutralExpr -> Maybe { candidate :: LinearCandidate, arg :: NeutralExpr }
matchFreshLinearCall env expr = do
  let call = spine expr
  target <- localGlobal env.current call.head
  cand <- Map.lookup target env.candidates
  arg <- case call.args of
    [ a ] -> Just a
    _ -> Nothing
  guard (isFreshListExpr env.current cand.shape env.topProducers env.candidates env.localProducers arg)
  pure { candidate: cand, arg }

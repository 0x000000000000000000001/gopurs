module Gopurs.Opt.Fusion.FunctionFusion
  ( optimizeFunctionProducers
  , iteratorWorkerGuard
  , countedProducerHot
  , intAddFuncDelta
  , countedWorkerCallCount
  , countedCompositionOperands
  , countedAdditionOperands
  , countedSuccOperand
  , module CountedWorkersExport
  ) where

import Prelude hiding (one)

import Control.Alternative (guard, (<|>))
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), sanitizeName)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.WorkerNames as WorkerNames
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext)
import Gopurs.Opt.Fusion.FunctionFusion.CountedWorkers
  ( BaseGuard(..)
  , normalize
  , one
  , tcoIntLiteral
  , tcoLocalName
  , two
  )
import Gopurs.Opt.Fusion.FunctionFusion.CountedWorkers
  ( BaseGuard
  , CountedExpr
  , CountedSummary
  , analyzeCountedCombinators
  , countedCombinatorHot
  , isEndoIteratorType
  , isIntEndoIteratorCall
  , isOneIterator
  , isZeroIterator
  ) as CountedWorkersExport
import Gopurs.Opt.IrSyntax (integer, typed)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Convert (BackendBindingGroup, BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs, App, Branch, Let, Lit, Local, PrimOp, Typed, Var), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type LocalRef = Tuple (Maybe Ident) Level

type Group = BackendBindingGroup Ident NeutralExpr

type Producer =
  { elemTy :: ExprType
  , baseGuard :: BaseGuard
  , counter :: LocalRef
  , callback :: LocalRef
  , seed :: LocalRef
  , body :: NeutralExpr
  }

-- Run after PBO and before TCO. A nonnegative recursive function producer
-- (monomorphic Int, polymorphic forall a, or any concrete element type) can
-- capture its count instead of constructing a chain of closures. Its callback
-- still runs only when the returned function is applied. Keeping a branch
-- before that function preserves the producer's public arity and its original
-- negative path (for n == 0), including evaluation before partial application.
optimizeFunctionProducers :: BackendModule -> BackendModule
optimizeFunctionProducers mod =
  let
    names = WorkerNames.fromModule mod
    identities = Set.fromFoldable $ Array.concatMap
      (Array.mapMaybe (\(Tuple name expr) -> if isIdentity expr then Just name else Nothing) <<< _.bindings)
      mod.bindings
    rewritten = foldl (rewriteGroup mod.name identities) { names, bindings: [] } mod.bindings
  in mod { bindings = rewritten.bindings }

rewriteGroup
  :: ModuleName
  -> Set Ident
  -> { names :: WorkerNames.Names, bindings :: Array Group }
  -> Group
  -> { names :: WorkerNames.Names, bindings :: Array Group }
rewriteGroup moduleName identities acc group = case group.bindings of
  [ Tuple name expr ] | group.recursive -> case recognize moduleName identities name expr of
    Just producer ->
      let
        worker = WorkerNames.fresh "__gopurs_counted_function_" name acc.names
        qualifiedWorker = Qualified (Just moduleName) worker
        workerGroup = { recursive: true, bindings: [ Tuple worker (iteratorWorker producer.elemTy qualifiedWorker) ] }
        originalGroup = group { bindings = [ Tuple name (compactProducer qualifiedWorker producer) ] }
      in
        { names: WorkerNames.reserve worker acc.names
        , bindings: acc.bindings <> [ workerGroup, originalGroup ]
        }
    Nothing -> acc { bindings = Array.snoc acc.bindings group }
  _ -> acc { bindings = Array.snoc acc.bindings group }

-- Admission proves the complete recurrence before any worker is allocated or
-- emitted: identity at zero (or <= 0), decrement by one, then either
-- callback(previous f seed) or previous f (callback seed).
recognize :: ModuleName -> Set Ident -> Ident -> NeutralExpr -> Maybe Producer
recognize current identities name expr = do
  outerTy <- annotation expr
  elemTy <- extractProducerElemType outerTy
  let pTy = producerTypeOf elemTy
      fTy = functionTypeOf elemTy
      cbTy = callbackTypeOf elemTy
  lambda <- abstractions pTy expr
  counter <- one lambda.args
  branch <- zeroCase fTy counter lambda.body
  guard (identitySeed elemTy current identities branch.seed)
  previous <- recursiveStep pTy fTy current name counter branch.step
  returned <- callbackChain elemTy cbTy fTy previous.level previous.continuation
  pure
    { elemTy
    , baseGuard: branch.guardKind
    , counter
    , callback: returned.callback
    , seed: returned.seed
    , body: lambda.body
    }

extractProducerElemType :: ExprType -> Maybe ExprType
extractProducerElemType ty = case normalize ty of
  Func [ Int, Func [ a ] b, c ] d | a == b && b == c && c == d -> Just a
  _ -> Nothing

type ZeroCase = { guardKind :: BaseGuard, seed :: NeutralExpr, step :: NeutralExpr }

zeroCase :: ExprType -> LocalRef -> NeutralExpr -> Maybe ZeroCase
zeroCase fTy counter body = do
  branch <- case at fTy body of
    Just (Branch branches step) -> case NEA.toArray branches of
      [ Pair condition seed ] -> Just { condition, seed, step }
      _ -> Nothing
    _ -> Nothing
  guardKind <- case at Boolean branch.condition of
    Just (PrimOp (Syn.Op2 (Syn.OpIntOrd op) left right)) -> case op of
      Syn.OpEq | (local Int counter left && literal 0 right) || (literal 0 left && local Int counter right) ->
        Just ZeroExact
      Syn.OpLte | local Int counter left && literal 0 right -> Just ZeroOrLess
      Syn.OpGte | literal 0 left && local Int counter right -> Just ZeroOrLess
      Syn.OpLt | local Int counter left && literal 1 right -> Just ZeroOrLess
      Syn.OpGt | literal 1 left && local Int counter right -> Just ZeroOrLess
      _ -> Nothing
    _ -> Nothing
  pure { guardKind, seed: branch.seed, step: branch.step }

recursiveStep :: ExprType -> ExprType -> ModuleName -> Ident -> LocalRef -> NeutralExpr -> Maybe { level :: Level, continuation :: NeutralExpr }
recursiveStep pTy fTy current name counter expr = do
  step <- case at fTy expr of
    Just (Let _ previous built continuation) -> Just { previous, built, continuation }
    _ -> Nothing
  built <- application fTy step.built
  qualified <- case at pTy built.head of
    Just (Var qualifiedName) -> Just qualifiedName
    _ -> Nothing
  guard (sameBinding current name qualified)
  decrement <- one built.args
  Tuple n amount <- case at Int decrement of
    Just (PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) n amount)) -> Just (Tuple n amount)
    _ -> Nothing
  guard (local Int counter n && literal 1 amount)
  pure { level: step.previous, continuation: step.continuation }

callbackChain :: ExprType -> ExprType -> ExprType -> Level -> NeutralExpr -> Maybe { callback :: LocalRef, seed :: LocalRef }
callbackChain elemTy cbTy fTy previous continuation = do
  returned <- abstractions fTy continuation
  Tuple callback seed <- two returned.args
  applied <- application elemTy returned.body
  outerFirst applied callback seed <|> innerFirst applied callback seed
  where
  -- f (prev f x)
  outerFirst applied callback seed = do
    guard (local cbTy callback applied.head)
    inner <- one applied.args
    nested <- application elemTy inner
    guard (isPrev nested.head)
    Tuple passedCallback passedSeed <- two nested.args
    guard (local cbTy callback passedCallback && local elemTy seed passedSeed)
    pure { callback, seed }

  -- prev f (f x): observationally identical in strict call-by-value
  innerFirst applied callback seed = do
    guard (isPrev applied.head)
    Tuple passedCallback inner <- two applied.args
    guard (local cbTy callback passedCallback)
    nested <- application elemTy inner
    guard (local cbTy callback nested.head)
    passedSeed <- one nested.args
    guard (local elemTy seed passedSeed)
    pure { callback, seed }

  isPrev expr = case at fTy expr of
    Just (Local _ level) -> level == previous
    _ -> false

sameBinding :: ModuleName -> Ident -> Qualified Ident -> Boolean
sameBinding current ident (Qualified moduleName found) =
  ident == found && (moduleName == Nothing || moduleName == Just current)

identitySeed :: ExprType -> ModuleName -> Set Ident -> NeutralExpr -> Boolean
identitySeed elemTy current identities seed = case at (functionTypeOf elemTy) seed of
  Just (Var qualified@(Qualified _ ident)) -> sameBinding current ident qualified && Set.member ident identities
  _ -> isIdentity seed

callbackTypeOf :: ExprType -> ExprType
callbackTypeOf elemTy = Func [ elemTy ] elemTy

functionTypeOf :: ExprType -> ExprType
functionTypeOf elemTy = Func [ callbackTypeOf elemTy, elemTy ] elemTy

producerTypeOf :: ExprType -> ExprType
producerTypeOf elemTy = Func [ Int, callbackTypeOf elemTy, elemTy ] elemTy

reference :: ExprType -> LocalRef -> NeutralExpr
reference ty (Tuple ident level) = typed ty (NeutralExpr (Local ident level))

workerCall :: ExprType -> Qualified Ident -> NeutralExpr -> NeutralExpr -> NeutralExpr -> NeutralExpr
workerCall elemTy worker count callback seed = typed elemTy
  (NeutralExpr (App (typed (producerTypeOf elemTy) (NeutralExpr (Var worker))) (NEA.cons' count [ callback, seed ])))

compactProducer :: Qualified Ident -> Producer -> NeutralExpr
compactProducer worker producer =
  let
    elemTy = producer.elemTy
    cbTy = callbackTypeOf elemTy
    fTy = functionTypeOf elemTy
    pTy = producerTypeOf elemTy
    count = reference Int producer.counter
    loop = workerCall elemTy worker count (reference cbTy producer.callback) (reference elemTy producer.seed)
    compact = typed fTy (NeutralExpr (Abs (NEA.cons' producer.callback [ producer.seed ]) loop))
    identityFn = typed fTy (NeutralExpr (Abs (NEA.cons' producer.callback [ producer.seed ]) (reference elemTy producer.seed)))
    body = case producer.baseGuard of
      ZeroExact ->
        -- Preserve the entire negative path before the returned lambda, including
        -- its divergence and the evaluation boundary of a partial application.
        let condition = typed Boolean (NeutralExpr (PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpGte) count (integer 0))))
        in typed fTy (NeutralExpr (Branch (NEA.singleton (Pair condition compact)) producer.body))
      ZeroOrLess ->
        let condition = typed Boolean (NeutralExpr (PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpLte) count (integer 0))))
        in typed fTy (NeutralExpr (Branch (NEA.singleton (Pair condition identityFn)) compact))
  in typed pTy (NeutralExpr (Abs (NEA.singleton producer.counter) body))

iteratorWorker :: ExprType -> Qualified Ident -> NeutralExpr
iteratorWorker elemTy worker =
  let
    cbTy = callbackTypeOf elemTy
    pTy = producerTypeOf elemTy
    counter = Tuple (Just (Ident "remaining")) (Level 0)
    callback = Tuple (Just (Ident "callback")) (Level 1)
    seed = Tuple (Just (Ident "result")) (Level 2)
    count = reference Int counter
    fn = reference cbTy callback
    result = reference elemTy seed
    done = typed Boolean (NeutralExpr (PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpEq) count (integer 0))))
    nextCount = typed Int (NeutralExpr (PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) count (integer 1))))
    nextResult = typed elemTy (NeutralExpr (App fn (NEA.singleton result)))
    recurse = workerCall elemTy worker nextCount fn nextResult
    body = typed elemTy (NeutralExpr (Branch (NEA.singleton (Pair done result)) recurse))
  in typed pTy (NeutralExpr (Abs (NEA.cons' counter [ callback, seed ]) body))

at :: ExprType -> NeutralExpr -> Maybe (Syn.BackendSyntax NeutralExpr)
at expected (NeutralExpr syn) = case syn of
  Typed ty inner -> do
    guard (normalize ty == normalize expected)
    at expected inner
  Syn.TypeApp inner _ -> at expected inner
  _ -> Just syn

annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty _ -> Just (normalize ty)
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing

abstractions :: ExprType -> NeutralExpr -> Maybe { args :: Array LocalRef, body :: NeutralExpr }
abstractions ty expr = do
  syn <- at ty expr
  case syn of
    Abs parameters body -> do
      arrow <- case normalize ty of
        Func args result -> Just { args, result }
        _ -> Nothing
      let refs = NEA.toArray parameters
          count = Array.length refs
      guard (count <= Array.length arrow.args)
      let rest = Array.drop count arrow.args
          bodyType = if Array.null rest then arrow.result else Func rest arrow.result
      tail <- abstractions bodyType body
      pure { args: refs <> tail.args, body: tail.body }
    _ -> pure { args: [], body: expr }

isIdentity :: NeutralExpr -> Boolean
isIdentity expr = case check of
  Just _ -> true
  Nothing -> false
  where
  check = do
    ty <- annotation expr
    x <- case ty of
      Func [ Func [a] b, x ] result | a == x && b == x && result == x -> Just x
      _ -> Nothing
    lambda <- abstractions ty expr
    Tuple _ value <- two lambda.args
    guard (local x value lambda.body)

application :: ExprType -> NeutralExpr -> Maybe { head :: NeutralExpr, args :: Array NeutralExpr }
application ty expr = case at ty expr of
  Just (App head args) -> Just { head, args: NEA.toArray args }
  _ -> Nothing

local :: ExprType -> LocalRef -> NeutralExpr -> Boolean
local ty ref expr = case at ty expr of
  Just (Local _ found) -> found == snd ref
  _ -> false

literal :: Int -> NeutralExpr -> Boolean
literal value expr = case at Int expr of
  Just (Lit (LitInt found)) -> found == value
  _ -> false

-- Structural recognition of counted-iterator tail loops (both `(n, f, x)` and
-- `Data.Function.applyN`-style `(f, n, x)`, both monomorphic `Int` and
-- polymorphic `Value`, and both `n == 0` and `n <= 0`/`n < 1`).
iteratorWorkerGuard :: String -> Parameters -> GoType -> TcoExpr -> Maybe GoExpr
iteratorWorkerGuard workerIdent params resultType body = do
  guard (resultType == TypeInt64 || resultType == TypeValue)
  { rem, cb, res, countFirst } <- case params of
    [ Tuple rem TypeInt64, Tuple cb TypeValue, Tuple res rTy ]
      | rTy == resultType && rem /= cb && rem /= res && cb /= res ->
        Just { rem, cb, res, countFirst: true }
    [ Tuple cb TypeValue, Tuple rem TypeInt64, Tuple res rTy ]
      | rTy == resultType && rem /= cb && rem /= res && cb /= res ->
        Just { rem, cb, res, countFirst: false }
    _ -> Nothing
  { cond, base, step } <- case unwrapTcoExpr body of
    Syn.Branch branches step -> case NEA.toArray branches of
      [ Pair cond base ] -> Just { cond, base, step }
      _ -> Nothing
    _ -> Nothing
  guard (tcoLocalName base == Just res)
  guardKind <- case unwrapTcoExpr cond of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd op) left right) -> case op of
      Syn.OpEq | (tcoLocalName left == Just rem && tcoIntLiteral 0 right)
        || (tcoIntLiteral 0 left && tcoLocalName right == Just rem) -> Just ZeroExact
      Syn.OpLte | tcoLocalName left == Just rem && tcoIntLiteral 0 right -> Just ZeroOrLess
      Syn.OpGte | tcoIntLiteral 0 left && tcoLocalName right == Just rem -> Just ZeroOrLess
      Syn.OpLt | tcoLocalName left == Just rem && tcoIntLiteral 1 right -> Just ZeroOrLess
      Syn.OpGt | tcoIntLiteral 1 left && tcoLocalName right == Just rem -> Just ZeroOrLess
      _ -> Nothing
    _ -> Nothing
  let Tuple head spine = collectGoSpine step
      args = getGoSpineArgs spine
  guard case unwrapTcoExpr head of
    Syn.Var (Qualified _ (Ident target)) -> sanitizeName target == workerIdent
    _ -> false
  { dec, cbArg, nextRes } <- case args, countFirst of
    [ dec, cbArg, nextRes ], true -> Just { dec, cbArg, nextRes }
    [ cbArg, dec, nextRes ], false -> Just { dec, cbArg, nextRes }
    _, _ -> Nothing
  guard (tcoLocalName cbArg == Just cb)
  guard case unwrapTcoExpr dec of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right) ->
      tcoLocalName left == Just rem && tcoIntLiteral 1 right
    _ -> false
  let Tuple cbHead cbSpine = collectGoSpine nextRes
      cbArgs = getGoSpineArgs cbSpine
  guard (tcoLocalName cbHead == Just cb)
  guard (case cbArgs of
    [ arg ] -> tcoLocalName arg == Just res
    _ -> false)
  let remVar = GoVar (rem <> "_loop")
      cbVar = GoVar (cb <> "_loop")
      resVar = GoVar (res <> "_loop")
      helperName = if resultType == TypeInt64 then "CountedIntApply" else "CountedIterApply"
      applyCall = GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ remVar, cbVar, resVar ])
  pure case guardKind of
    ZeroExact ->
      GoIfElse (GoBinOp ">=" remVar (GoCall (GoVar "int64") [ GoInt 0 ])) [ applyCall ] []
    ZeroOrLess ->
      GoBlock
        [ GoIfElse (GoBinOp "<=" remVar (GoCall (GoVar "int64") [ GoInt 0 ])) [ GoReturn resVar ] []
        , applyCall
        ]

-- Recognize successor combinators `\f x -> f (n f x)` (outerFirst = true) and
-- `\f x -> n f (f x)` (outerFirst = false) where n is a bound Value local.
countedSuccOperand :: ExprContext -> Array String -> TcoExpr -> Maybe (Tuple GoExpr Boolean)
countedSuccOperand context params body = do
  Tuple fParam xParam <- two params
  let Tuple outerHead outerSpine = collectGoSpine body
      outerArgs = getGoSpineArgs outerSpine
  outerFirst fParam xParam outerHead outerArgs <|> innerFirst fParam xParam outerHead outerArgs
  where
  lookupIter fParam xParam expr = do
    key <- tcoLocalName expr
    binding <- Map.lookup key context.bound
    guard (binding.goType == TypeValue && binding.name /= fParam && binding.name /= xParam)
    pure (GoVar binding.name)

  outerFirst fParam xParam outerHead outerArgs = do
    guard (tcoLocalName outerHead == Just fParam)
    innerApp <- one outerArgs
    let Tuple innerHead innerSpine = collectGoSpine innerApp
        innerArgs = getGoSpineArgs innerSpine
    nExpr <- lookupIter fParam xParam innerHead
    Tuple fArg xArg <- two innerArgs
    guard (tcoLocalName fArg == Just fParam && tcoLocalName xArg == Just xParam)
    pure (Tuple nExpr true)

  innerFirst fParam xParam outerHead outerArgs = do
    nExpr <- lookupIter fParam xParam outerHead
    Tuple fArg innerApp <- two outerArgs
    guard (tcoLocalName fArg == Just fParam)
    let Tuple innerHead innerSpine = collectGoSpine innerApp
        innerArgs = getGoSpineArgs innerSpine
    guard (tcoLocalName innerHead == Just fParam)
    xArg <- one innerArgs
    guard (tcoLocalName xArg == Just xParam)
    pure (Tuple nExpr false)

-- Recognize the two-argument closure emitted by compactProducer around a
-- module-local counted iterator worker so CountedIntIterator can attach its
-- repetition metadata for partial applications and nested compositions.
countedWorkerCallCount :: ExprContext -> Array String -> TcoExpr -> Maybe GoExpr
countedWorkerCallCount context params body = do
  Tuple fParam xParam <- two params
  let Tuple head spine = collectGoSpine body
      args = getGoSpineArgs spine
  Qualified mbMod (Ident workerName) <- case unwrapTcoExpr head of
    Syn.Var qualified -> Just qualified
    _ -> Nothing
  let isLocal = mbMod == Nothing
        || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just context.modNameStr
  guard isLocal
  guard (String.contains (Pattern "__gopurs_counted_function_") workerName)
  info <- Map.lookup (sanitizeName workerName) context.moduleFunctions
  guard ((info.fArgs == [ TypeInt64, TypeValue, TypeInt64 ] && info.fRet == TypeInt64)
    || (info.fArgs == [ TypeInt64, TypeValue, TypeValue ] && info.fRet == TypeValue))
  { countExpr, fArg, xArg } <- case args of
    [ countExpr, fArg, xArg ] -> Just { countExpr, fArg, xArg }
    _ -> Nothing
  guard (tcoLocalName fArg == Just fParam && tcoLocalName xArg == Just xParam)
  countKey <- tcoLocalName countExpr
  binding <- Map.lookup countKey context.bound
  guard (binding.goType == TypeInt64 && binding.name /= fParam && binding.name /= xParam)
  pure (GoVar binding.name)

-- Recognize higher-order iterator composition (\f x -> m (n f) x) where m and
-- n are already-evaluated local values.
countedCompositionOperands :: ExprContext -> Array String -> TcoExpr -> Maybe (Tuple GoExpr GoExpr)
countedCompositionOperands context params body = do
  Tuple fParam xParam <- two params
  let Tuple outerHead outerSpine = collectGoSpine body
      outerArgs = getGoSpineArgs outerSpine
  mKey <- tcoLocalName outerHead
  mBinding <- Map.lookup mKey context.bound
  guard (mBinding.goType == TypeValue && mBinding.name /= fParam && mBinding.name /= xParam)
  Tuple innerApp xArg <- two outerArgs
  guard (tcoLocalName xArg == Just xParam)
  let Tuple innerHead innerSpine = collectGoSpine innerApp
      innerArgs = getGoSpineArgs innerSpine
  nKey <- tcoLocalName innerHead
  nBinding <- Map.lookup nKey context.bound
  guard (nBinding.goType == TypeValue && nBinding.name /= fParam && nBinding.name /= xParam)
  fArg <- one innerArgs
  guard (tcoLocalName fArg == Just fParam)
  pure (Tuple (GoVar mBinding.name) (GoVar nBinding.name))

-- Recognize pure total additive unary Int endomorphisms (\x -> x + delta,
-- \x -> delta + x, \x -> x - delta) where delta is a literal or an already
-- evaluated local Int64 variable, enabling zero-allocation IntAddFunc values
-- and O(1) exact modulo-2^32 iteration.
intAddFuncDelta :: ExprContext -> String -> TcoExpr -> Maybe GoExpr
intAddFuncDelta context param body = case unwrapTcoExpr body of
  Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right) ->
    if tcoLocalName left == Just param then pureIntOperand context param right
    else if tcoLocalName right == Just param then pureIntOperand context param left
    else Nothing
  Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right) | tcoLocalName left == Just param ->
    case unwrapTcoExpr right of
      Syn.Lit (LitInt k) ->
        let neg = if k == (-2147483648) then (-2147483648) else negate k
        in Just (GoCall (GoVar "int64") [ GoInt neg ])
      _ -> map (\delta -> GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ GoCall (GoVar "int64") [ GoInt 0 ], delta ])
        (pureIntOperand context param right)
  _ -> Nothing

pureIntOperand :: ExprContext -> String -> TcoExpr -> Maybe GoExpr
pureIntOperand context param expr = case unwrapTcoExpr expr of
  Syn.Lit (LitInt k) -> Just (GoCall (GoVar "int64") [ GoInt k ])
  Syn.Local ident level -> do
    let key = localId ident level
    binding <- Map.lookup key context.bound
    guard (binding.goType == TypeInt64 && binding.name /= param)
    pure (GoVar binding.name)
  _ -> Nothing

-- Recognize higher-order iterator addition (\f x -> m f (n f x)) where m and n
-- are already-evaluated local values.
countedAdditionOperands :: ExprContext -> Array String -> TcoExpr -> Maybe (Tuple GoExpr GoExpr)
countedAdditionOperands context params body = do
  Tuple fParam xParam <- two params
  let Tuple outerHead outerSpine = collectGoSpine body
      outerArgs = getGoSpineArgs outerSpine
  mKey <- tcoLocalName outerHead
  mBinding <- Map.lookup mKey context.bound
  guard (mBinding.goType == TypeValue && mBinding.name /= fParam && mBinding.name /= xParam)
  Tuple fArg1 innerApp <- two outerArgs
  guard (tcoLocalName fArg1 == Just fParam)
  let Tuple innerHead innerSpine = collectGoSpine innerApp
      innerArgs = getGoSpineArgs innerSpine
  nKey <- tcoLocalName innerHead
  nBinding <- Map.lookup nKey context.bound
  guard (nBinding.goType == TypeValue && nBinding.name /= fParam && nBinding.name /= xParam)
  Tuple fArg2 xArg <- two innerArgs
  guard (tcoLocalName fArg2 == Just fParam && tcoLocalName xArg == Just xParam)
  pure (Tuple (GoVar mBinding.name) (GoVar nBinding.name))

-- Split a compact counted-iterator producer into an inlineable fast wrapper
-- (and an out-of-line cold negative worker when the original had `n == 0`).
countedProducerHot :: ExprContext -> Parameters -> GoType -> TcoExpr -> GoExpr -> Maybe GoExpr
countedProducerHot context params resultType body fallback = do
  guard (resultType == TypeValue)
  counterName <- case params of
    [ Tuple n TypeInt64 ] -> Just n
    _ -> Nothing
  { cond, yes, no } <- case unwrapTcoExpr body of
    Syn.Branch branches no -> case NEA.toArray branches of
      [ Pair cond yes ] -> Just { cond, yes, no }
      _ -> Nothing
    _ -> Nothing
  let innerCtx = context { bound = Map.insert counterName { name: counterName, goType: TypeInt64 } context.bound }
      counterLoop = GoVar (counterName <> "_loop")
      matchWorkerLambda expr = do
        { fParam, xParam, innerBody } <- case unwrapTcoExpr expr of
          Syn.Abs ps b -> case NEA.toArray ps of
            [ a, c ] -> Just { fParam: localId (fst a) (snd a), xParam: localId (fst c) (snd c), innerBody: b }
            _ -> Nothing
          _ -> Nothing
        countExpr <- countedWorkerCallCount innerCtx [ fParam, xParam ] innerBody
        guard (countExpr == GoVar counterName)
        pure unit
      matchZeroLambda expr = do
        { fParam, xParam, innerBody } <- case unwrapTcoExpr expr of
          Syn.Abs ps b -> case NEA.toArray ps of
            [ a, c ] -> Just { fParam: localId (fst a) (snd a), xParam: localId (fst c) (snd c), innerBody: b }
            _ -> Nothing
          _ -> Nothing
        guard (CountedWorkersExport.isZeroIterator [ fParam, xParam ] innerBody)
        pure unit
  case unwrapTcoExpr cond of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpGte) left right)
      | tcoLocalName left == Just counterName && tcoIntLiteral 0 right -> do
          matchWorkerLambda yes
          pure $ GoBlock
            [ GoIfElse (GoBinOp ">=" counterLoop (GoCall (GoVar "int64") [ GoInt 0 ]))
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ counterLoop ]) ]
                []
            , GoReturn fallback
            ]
    Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpLte) left right)
      | tcoLocalName left == Just counterName && tcoIntLiteral 0 right -> do
          matchZeroLambda yes
          matchWorkerLambda no
          pure $ GoBlock
            [ GoIfElse (GoBinOp "<=" counterLoop (GoCall (GoVar "int64") [ GoInt 0 ]))
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ GoCall (GoVar "int64") [ GoInt 0 ] ]) ]
                []
            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ counterLoop ])
            ]
    _ -> Nothing

module Gopurs.Opt.Fusion.FunctionFusion
  ( optimizeFunctionProducers
  , iteratorWorkerGuard
  , countedProducerHot
  , BaseGuard
  , CountedExpr
  , CountedSummary
  , analyzeCountedCombinators
  , countedCombinatorHot
  , intAddFuncDelta
  , countedWorkerCallCount
  , countedCompositionOperands
  , countedAdditionOperands
  , countedSuccOperand
  , isZeroIterator
  , isOneIterator
  , isEndoIteratorType
  , isIntEndoIteratorCall
  ) where

import Prelude hiding (one)

import Control.Alternative (guard, (<|>))
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (FunctionType, extractExprFuncType, extractFuncType, functionResultAfter, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ModuleFunctions)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), sanitizeName)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Convert (BackendBindingGroup, BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs, App, Branch, Let, Lit, Local, PrimOp, Typed, Var), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type LocalRef = Tuple (Maybe Ident) Level
type Group = BackendBindingGroup Ident NeutralExpr

data BaseGuard = ZeroExact | ZeroOrLess

derive instance Eq BaseGuard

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

  -- prev f (f x) — observationally identical in strict call-by-value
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

typed :: ExprType -> NeutralExpr -> NeutralExpr
typed ty = NeutralExpr <<< Typed ty

reference :: ExprType -> LocalRef -> NeutralExpr
reference ty (Tuple ident level) = typed ty (NeutralExpr (Local ident level))

integer :: Int -> NeutralExpr
integer value = typed Int (NeutralExpr (Lit (LitInt value)))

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

-- Arrow grouping is irrelevant to this pattern. Representation-changing
-- annotations, dictionary constraints and opaque base expressions are not.
normalize :: ExprType -> ExprType
normalize (ForAll _ ty) = normalize ty
normalize (Func args ret) = case normalize ret of
  Func more result -> Func (map normalize args <> more) result
  result -> Func (map normalize args) result
normalize ty = ty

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

one :: forall a. Array a -> Maybe a
one = case _ of
  [ value ] -> Just value
  _ -> Nothing

two :: forall a. Array a -> Maybe (Tuple a a)
two = case _ of
  [ a, b ] -> Just (Tuple a b)
  _ -> Nothing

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

tcoLocalName :: TcoExpr -> Maybe String
tcoLocalName expr = case unwrapTcoExpr expr of
  Syn.Local ident level -> Just (localId ident level)
  _ -> Nothing

tcoIntLiteral :: Int -> TcoExpr -> Boolean
tcoIntLiteral expected expr = case unwrapTcoExpr expr of
  Syn.Lit (LitInt found) -> found == expected
  _ -> false

-- Strict TAST gate for 2-argument endo-iterators `(t -> t) -> t -> t` (where
-- `t` is any concrete type or type variable). Prevents polymorphic higher-order
-- functions like `foldMap :: (a -> m) -> f a -> m` or `over`/`traverse` from
-- ever emitting dead counted-iterator tag checks.
isEndoIteratorType :: Maybe FunctionType -> Boolean
isEndoIteratorType = case _ of
  Just { fArgs: [ fnArg, xArg ], fRet } ->
    case normalize fnArg of
      Func [ a ] b ->
        let na = normalize a
        in na == normalize b && na == normalize xArg && na == normalize fRet
      _ -> false
  _ -> false

-- Strict TAST gate for call sites applying a boxed function to `(IntAddFunc, seed)`.
-- Emits the inline TypeCountedIntIter fast path only when both the seed and
-- callee types are compatible with `(Int -> Int) -> Int -> Int`.
isIntEndoIteratorCall :: ExprType -> Array ExprType -> Boolean
isIntEndoIteratorCall fnTy argTys = case argTys of
  [ cbTy, seedTy ] ->
    let
      isIntLike = case _ of
        Int -> true
        TypeVar _ -> true
        _ -> false
      cbOk = case normalize cbTy of
        Func [ a ] b -> isIntLike a && isIntLike b
        Any -> true
        _ -> false
      fnOk = case normalize fnTy of
        Func [ Func [ a ] b, c ] d -> isIntLike a && isIntLike b && isIntLike c && isIntLike d
        Any -> true
        TypeVar _ -> true
        _ -> false
    in cbOk && isIntLike seedTy && fnOk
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

-- Recognize elementary counted iterators: `\_ x -> x` (0) and `\f x -> f x` (1).
isZeroIterator :: Array String -> TcoExpr -> Boolean
isZeroIterator params body = case two params of
  Just (Tuple _ xParam) -> tcoLocalName body == Just xParam
  Nothing -> false

isOneIterator :: Array String -> TcoExpr -> Boolean
isOneIterator params body = case two params of
  Just (Tuple fParam xParam) ->
    let Tuple head spine = collectGoSpine body
        args = getGoSpineArgs spine
    in tcoLocalName head == Just fParam && case one args of
      Just arg -> tcoLocalName arg == Just xParam
      Nothing -> false
  Nothing -> false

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
        guard (isZeroIterator [ fParam, xParam ] innerBody)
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

-- ---------------------------------------------------------------------------
-- General counted-iterator DAG specialization for non-recursive combinator
-- helpers (e.g., square, power, doubling, linear combinations over any
-- counted-iterator producer and combinators in the module).
-- ---------------------------------------------------------------------------

data CountedExpr
  = CConst Int
  | CParam Int BaseGuard
  | CSucc CountedExpr
  | CAdd CountedExpr CountedExpr
  | CMul CountedExpr CountedExpr

derive instance Eq BaseGuard => Eq CountedExpr
derive instance Ord BaseGuard => Ord CountedExpr

derive instance Ord BaseGuard

type CountedSummary =
  { arity :: Int
  , expr :: CountedExpr
  }

data CombinatorOp = OpSucc | OpAdd | OpMul

analyzeCountedCombinators
  :: String
  -> ModuleFunctions
  -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) }
  -> Map String CountedSummary
analyzeCountedCombinators modNameStr moduleFunctions groups =
  (foldl step { env: Map.empty, ops: Map.empty, combinators: Map.empty } groups).combinators
  where
  isLocalMod mbMod = mbMod == Nothing
    || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr

  step st group =
    if group.recursive then
      case group.bindings of
        [ Tuple (Ident rawName) val ] ->
          let ident = sanitizeName rawName
          in case recognizeProducerSummary modNameStr moduleFunctions ident val of
            Just guardKind ->
              st { env = Map.insert ident { arity: 1, expr: CParam 0 guardKind } st.env }
            Nothing -> st
        _ -> st
    else
      foldl analyzeNonRec st group.bindings

  analyzeNonRec st (Tuple (Ident rawName) val) =
    let
      ident = sanitizeName rawName
      mbInfo = Map.lookup ident moduleFunctions
      mbSig = extractFuncType val
      mbAbs = extractUncurriedAbs val
    in case mbAbs, mbSig of
      Just { args, body }, Just sig ->
        case args of
          -- 0-arg value exported as 2-arg endo-iterator (e.g. zeroC, oneC)
          [ fParam, xParam ] | isEndoIteratorType (Just sig) ->
            if isZeroIterator [ fParam, xParam ] body then
              st { env = Map.insert ident { arity: 0, expr: CConst 0 } st.env }
            else if isOneIterator [ fParam, xParam ] body then
              st { env = Map.insert ident { arity: 0, expr: CConst 1 } st.env }
            else st
          -- 3-arg succ combinator (n, f, x) -> f (n f x) or n f (f x)
          [ nParam, fParam, xParam ]
            | isEndoIteratorType (extractExprFuncType (functionResultAfter 1 sig)) ->
              case matchSuccCombinator nParam fParam xParam body of
                true -> st { ops = Map.insert ident OpSucc st.ops }
                false -> analyzeHelper st ident mbInfo args body sig
          -- 4-arg add / mul combinator (m, n, f, x)
          [ mParam, nParam, fParam, xParam ]
            | isEndoIteratorType (extractExprFuncType (functionResultAfter 2 sig)) ->
              case matchBinaryCombinator mParam nParam fParam xParam body of
                Just op -> st { ops = Map.insert ident op st.ops }
                Nothing -> analyzeHelper st ident mbInfo args body sig
          _ -> analyzeHelper st ident mbInfo args body sig
      _, _ -> st

  analyzeHelper st ident mbInfo args body sig =
    let
      k = Array.length args
    in case mbInfo of
      Just info
        | k >= 1 && k <= 4
        , info.arity == k
        , info.fRet == TypeValue
        , all (_ == TypeInt64) info.fArgs
        , isEndoIteratorType (extractExprFuncType (functionResultAfter k sig)) ->
          let paramMap = Map.fromFoldable (Array.mapWithIndex (\i p -> Tuple p i) args)
          in case evalCountedExpr isLocalMod st.env st.ops paramMap Map.empty body of
            Just expr | dagOpCount expr <= 8 ->
              let summary = { arity: k, expr }
                  st' = st { env = Map.insert ident summary st.env }
              in if dagOpCount expr >= 1 then
                st' { combinators = Map.insert ident summary st'.combinators }
              else st'
            _ -> st
      _ -> st

recognizeProducerSummary :: String -> ModuleFunctions -> String -> TcoExpr -> Maybe BaseGuard
recognizeProducerSummary modNameStr moduleFunctions ident val = do
  info <- Map.lookup ident moduleFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeInt64 ] && info.fRet == TypeValue)
  { args, body } <- extractUncurriedAbs val
  counterName <- one args
  { cond, yes, no } <- case unwrapTcoExpr body of
    Syn.Branch branches no -> case NEA.toArray branches of
      [ Pair cond yes ] -> Just { cond, yes, no }
      _ -> Nothing
    _ -> Nothing
  let
    isLocalMod mbMod = mbMod == Nothing
      || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr
    matchWorkerLambda expr = do
      { fParam, xParam, innerBody } <- case unwrapTcoExpr expr of
        Syn.Abs ps b -> case NEA.toArray ps of
          [ a, c ] -> Just { fParam: localId (fst a) (snd a), xParam: localId (fst c) (snd c), innerBody: b }
          _ -> Nothing
        _ -> Nothing
      let Tuple head spine = collectGoSpine innerBody
          callArgs = getGoSpineArgs spine
      Qualified mbMod (Ident workerName) <- case unwrapTcoExpr head of
        Syn.Var qualified -> Just qualified
        _ -> Nothing
      guard (isLocalMod mbMod && String.contains (Pattern "__gopurs_counted_function_") workerName)
      wInfo <- Map.lookup (sanitizeName workerName) moduleFunctions
      guard ((wInfo.fArgs == [ TypeInt64, TypeValue, TypeInt64 ] && wInfo.fRet == TypeInt64)
        || (wInfo.fArgs == [ TypeInt64, TypeValue, TypeValue ] && wInfo.fRet == TypeValue))
      case callArgs of
        [ countExpr, fArg, xArg ] ->
          guard (tcoLocalName countExpr == Just counterName && tcoLocalName fArg == Just fParam && tcoLocalName xArg == Just xParam)
        _ -> Nothing
    matchZeroLambda expr = do
      { fParam, xParam, innerBody } <- case unwrapTcoExpr expr of
        Syn.Abs ps b -> case NEA.toArray ps of
          [ a, c ] -> Just { fParam: localId (fst a) (snd a), xParam: localId (fst c) (snd c), innerBody: b }
          _ -> Nothing
        _ -> Nothing
      guard (isZeroIterator [ fParam, xParam ] innerBody)
  case unwrapTcoExpr cond of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpGte) left right)
      | tcoLocalName left == Just counterName && tcoIntLiteral 0 right -> do
          matchWorkerLambda yes
          pure ZeroExact
    Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd Syn.OpLte) left right)
      | tcoLocalName left == Just counterName && tcoIntLiteral 0 right -> do
          matchZeroLambda yes
          matchWorkerLambda no
          pure ZeroOrLess
    _ -> Nothing

matchSuccCombinator :: String -> String -> String -> TcoExpr -> Boolean
matchSuccCombinator nParam fParam xParam body =
  let Tuple outerHead outerSpine = collectGoSpine body
      outerArgs = getGoSpineArgs outerSpine
      outerFirst = case outerArgs of
        [ innerApp ] | tcoLocalName outerHead == Just fParam ->
          let Tuple innerHead innerSpine = collectGoSpine innerApp
          in tcoLocalName innerHead == Just nParam
            && case getGoSpineArgs innerSpine of
              [ fArg, xArg ] -> tcoLocalName fArg == Just fParam && tcoLocalName xArg == Just xParam
              _ -> false
        _ -> false
      innerFirst = case outerArgs of
        [ fArg, innerApp ] | tcoLocalName outerHead == Just nParam && tcoLocalName fArg == Just fParam ->
          let Tuple innerHead innerSpine = collectGoSpine innerApp
          in tcoLocalName innerHead == Just fParam
            && case getGoSpineArgs innerSpine of
              [ xArg ] -> tcoLocalName xArg == Just xParam
              _ -> false
        _ -> false
  in outerFirst || innerFirst

matchBinaryCombinator :: String -> String -> String -> String -> TcoExpr -> Maybe CombinatorOp
matchBinaryCombinator mParam nParam fParam xParam body =
  let Tuple outerHead outerSpine = collectGoSpine body
      outerArgs = getGoSpineArgs outerSpine
  in if tcoLocalName outerHead /= Just mParam then Nothing
     else case outerArgs of
       [ innerApp, xArg ] | tcoLocalName xArg == Just xParam ->
         let Tuple innerHead innerSpine = collectGoSpine innerApp
         in if tcoLocalName innerHead == Just nParam && case getGoSpineArgs innerSpine of
              [ fArg ] -> tcoLocalName fArg == Just fParam
              _ -> false
            then Just OpMul else Nothing
       [ fArg1, innerApp ] | tcoLocalName fArg1 == Just fParam ->
         let Tuple innerHead innerSpine = collectGoSpine innerApp
         in if tcoLocalName innerHead == Just nParam && case getGoSpineArgs innerSpine of
              [ fArg2, xArg ] -> tcoLocalName fArg2 == Just fParam && tcoLocalName xArg == Just xParam
              _ -> false
            then Just OpAdd else Nothing
       _ -> Nothing

evalCountedExpr
  :: (Maybe ModuleName -> Boolean)
  -> Map String CountedSummary
  -> Map String CombinatorOp
  -> Map String Int
  -> Map String CountedExpr
  -> TcoExpr
  -> Maybe CountedExpr
evalCountedExpr isLocalMod env ops paramMap localEnv expr = case unwrapTcoExpr expr of
  Syn.Let ident level bound cont -> do
    boundVal <- evalCountedExpr isLocalMod env ops paramMap localEnv bound
    evalCountedExpr isLocalMod env ops paramMap (Map.insert (localId ident level) boundVal localEnv) cont
  Syn.Local ident level ->
    Map.lookup (localId ident level) localEnv
  Syn.Var (Qualified mbMod (Ident v)) | isLocalMod mbMod -> do
    summary <- Map.lookup (sanitizeName v) env
    guard (summary.arity == 0)
    pure summary.expr
  Syn.Abs _ _ -> do
    { args, body: innerBody } <- extractUncurriedAbs expr
    Tuple fParam xParam <- two args
    if isZeroIterator [ fParam, xParam ] innerBody then pure (CConst 0)
    else if isOneIterator [ fParam, xParam ] innerBody then pure (CConst 1)
    else matchInlineSucc fParam xParam innerBody
      <|> matchInlineBinary fParam xParam innerBody
  Syn.UncurriedAbs _ _ -> do
    { args, body: innerBody } <- extractUncurriedAbs expr
    Tuple fParam xParam <- two args
    if isZeroIterator [ fParam, xParam ] innerBody then pure (CConst 0)
    else if isOneIterator [ fParam, xParam ] innerBody then pure (CConst 1)
    else matchInlineSucc fParam xParam innerBody
      <|> matchInlineBinary fParam xParam innerBody
  Syn.App _ _ -> evalApp expr
  Syn.UncurriedApp _ _ -> evalApp expr
  _ -> Nothing
  where
  evalApp appExpr = do
    let Tuple head spine = collectGoSpine appExpr
        args = getGoSpineArgs spine
    Qualified mbMod (Ident v) <- case unwrapTcoExpr head of
      Syn.Var q -> Just q
      _ -> Nothing
    guard (isLocalMod mbMod)
    let name = sanitizeName v
    case Map.lookup name ops of
      Just OpSucc -> do
        a <- one args
        CSucc <$> evalCountedExpr isLocalMod env ops paramMap localEnv a
      Just OpAdd -> do
        Tuple a b <- two args
        CAdd <$> evalCountedExpr isLocalMod env ops paramMap localEnv a
             <*> evalCountedExpr isLocalMod env ops paramMap localEnv b
      Just OpMul -> do
        Tuple a b <- two args
        CMul <$> evalCountedExpr isLocalMod env ops paramMap localEnv a
             <*> evalCountedExpr isLocalMod env ops paramMap localEnv b
      Nothing -> do
        summary <- Map.lookup name env
        guard (summary.arity > 0 && summary.arity == Array.length args)
        resolvedArgs <- traverse resolveIntArg args
        pure (substCountedParams resolvedArgs summary.expr)
  resolveIntArg arg = case unwrapTcoExpr arg of
    Syn.Lit (LitInt k) | k >= 0 -> Just (LeftArg k)
    Syn.Local ident level -> RightArg <$> Map.lookup (localId ident level) paramMap
    _ -> Nothing

  matchInlineSucc fParam xParam innerBody =
    let Tuple outerHead outerSpine = collectGoSpine innerBody
        outerArgs = getGoSpineArgs outerSpine
        outerFirst = do
          guard (tcoLocalName outerHead == Just fParam)
          innerApp <- one outerArgs
          let Tuple innerHead innerSpine = collectGoSpine innerApp
          nKey <- tcoLocalName innerHead
          guard (nKey /= fParam && nKey /= xParam)
          ce <- Map.lookup nKey localEnv
          Tuple fArg xArg <- two (getGoSpineArgs innerSpine)
          guard (tcoLocalName fArg == Just fParam && tcoLocalName xArg == Just xParam)
          pure (CSucc ce)
        innerFirst = do
          nKey <- tcoLocalName outerHead
          guard (nKey /= fParam && nKey /= xParam)
          ce <- Map.lookup nKey localEnv
          Tuple fArg innerApp <- two outerArgs
          guard (tcoLocalName fArg == Just fParam)
          let Tuple innerHead innerSpine = collectGoSpine innerApp
          guard (tcoLocalName innerHead == Just fParam)
          xArg <- one (getGoSpineArgs innerSpine)
          guard (tcoLocalName xArg == Just xParam)
          pure (CSucc ce)
    in outerFirst <|> innerFirst

  matchInlineBinary fParam xParam innerBody =
    let Tuple outerHead outerSpine = collectGoSpine innerBody
        outerArgs = getGoSpineArgs outerSpine
    in do
      mKey <- tcoLocalName outerHead
      guard (mKey /= fParam && mKey /= xParam)
      mVal <- Map.lookup mKey localEnv
      mulMatch mVal outerArgs <|> addMatch mVal outerArgs
    where
    mulMatch mVal outerArgs = do
      Tuple innerApp xArg <- two outerArgs
      guard (tcoLocalName xArg == Just xParam)
      let Tuple innerHead innerSpine = collectGoSpine innerApp
      nKey <- tcoLocalName innerHead
      guard (nKey /= fParam && nKey /= xParam)
      nVal <- Map.lookup nKey localEnv
      fArg <- one (getGoSpineArgs innerSpine)
      guard (tcoLocalName fArg == Just fParam)
      pure (CMul mVal nVal)

    addMatch mVal outerArgs = do
      Tuple fArg1 innerApp <- two outerArgs
      guard (tcoLocalName fArg1 == Just fParam)
      let Tuple innerHead innerSpine = collectGoSpine innerApp
      nKey <- tcoLocalName innerHead
      guard (nKey /= fParam && nKey /= xParam)
      nVal <- Map.lookup nKey localEnv
      Tuple fArg2 xArg <- two (getGoSpineArgs innerSpine)
      guard (tcoLocalName fArg2 == Just fParam && tcoLocalName xArg == Just xParam)
      pure (CAdd mVal nVal)

data IntArg = LeftArg Int | RightArg Int

substCountedParams :: Array IntArg -> CountedExpr -> CountedExpr
substCountedParams args = go
  where
  go = case _ of
    CConst k -> CConst k
    CParam i g -> case Array.index args i of
      Just (LeftArg k) -> CConst k
      Just (RightArg j) -> CParam j g
      Nothing -> CParam i g
    CSucc a -> CSucc (go a)
    CAdd a b -> CAdd (go a) (go b)
    CMul a b -> CMul (go a) (go b)

dagOpCount :: CountedExpr -> Int
dagOpCount root = Set.size (collectOps root Set.empty)
  where
  collectOps e seen = case e of
    CConst _ -> seen
    CParam _ _ -> seen
    CSucc a -> Set.insert e (collectOps a seen)
    CAdd a b -> Set.insert e (collectOps b (collectOps a seen))
    CMul a b -> Set.insert e (collectOps b (collectOps a seen))

data DagStep
  = StepClamp String String
  | StepOp { dst :: String, op :: String, lhs :: GoExpr, rhs :: GoExpr, guardVars :: Array String, guardShift :: Int }

countedCombinatorHot :: Parameters -> GoType -> CountedSummary -> GoExpr -> Maybe GoExpr
countedCombinatorHot params resultType summary fallback = do
  guard (resultType == TypeValue && Array.length params == summary.arity)
  guard (all (\p -> snd p == TypeInt64) params)
  let
    paramNames = map fst params
    exactParams = collectExactParams summary.expr Set.empty
    -- Hash-cons the DAG in topological order so repeated subexpressions
    -- (like `mulC (c100 n) (c100 n)`) are computed once.
    lowered = lowerDag paramNames summary.expr
    zeroOrLessClamps = Array.mapMaybe
      (\(Tuple idx name) ->
        if Set.member idx lowered.clampedParams
          then Just (StepClamp ("__ci_p" <> show idx) name)
          else Nothing)
      (Array.mapWithIndex Tuple paramNames)
    exactNames = Array.mapMaybe (Array.index paramNames) (Array.fromFoldable exactParams)
    -- Any ZeroExact param not already guarded by the first Mul/Add/Succ guard
    -- must still be checked >= 0 before returning so negative inputs keep
    -- their exact cold-path behavior.
    needNonNeg = Set.fromFoldable exactNames
    body = emitSteps zeroOrLessClamps needNonNeg Set.empty Set.empty lowered.steps lowered.result
  pure $ GoBlock [ body, GoReturn fallback ]
  where
  collectExactParams e acc = case e of
    CParam i ZeroExact -> Set.insert i acc
    CSucc a -> collectExactParams a acc
    CAdd a b -> collectExactParams b (collectExactParams a acc)
    CMul a b -> collectExactParams b (collectExactParams a acc)
    _ -> acc

  i64 k = GoCall (GoVar "int64") [ GoInt k ]
  u64 e = GoCall (GoVar "uint64") [ e ]
  shiftLimit bits = GoBinOp "<<" (GoInt 1) (GoInt bits)

  exprVarName = case _ of
    GoVar v -> Just v
    _ -> Nothing

  lowerDag paramNames root =
    let
      go e st = case Map.lookup e st.memo of
        Just ref -> Tuple ref st
        Nothing -> case e of
          CConst k -> Tuple (i64 k) st
          CParam i ZeroExact ->
            let ref = GoVar (case Array.index paramNames i of
                  Just n -> n
                  Nothing -> "")
            in Tuple ref (st { memo = Map.insert e ref st.memo })
          CParam i ZeroOrLess ->
            let ref = GoVar ("__ci_p" <> show i)
            in Tuple ref (st { memo = Map.insert e ref st.memo, clampedParams = Set.insert i st.clampedParams })
          CSucc a ->
            let Tuple va st1 = go a st
                dst = "__ci_" <> show st1.next
                ref = GoVar dst
                vars = case exprVarName va of
                  Just v -> [ v ]
                  Nothing -> []
                step = StepOp { dst, op: "+", lhs: va, rhs: i64 1, guardVars: vars, guardShift: 61 }
            in Tuple ref (st1 { next = st1.next + 1, memo = Map.insert e ref st1.memo, steps = Array.snoc st1.steps step })
          CAdd a b ->
            let Tuple va st1 = go a st
                Tuple vb st2 = go b st1
                dst = "__ci_" <> show st2.next
                ref = GoVar dst
                vars = Array.nub (Array.catMaybes [ exprVarName va, exprVarName vb ])
                step = StepOp { dst, op: "+", lhs: va, rhs: vb, guardVars: vars, guardShift: 61 }
            in Tuple ref (st2 { next = st2.next + 1, memo = Map.insert e ref st2.memo, steps = Array.snoc st2.steps step })
          CMul a b ->
            let Tuple va st1 = go a st
                Tuple vb st2 = go b st1
                dst = "__ci_" <> show st2.next
                ref = GoVar dst
                vars = Array.nub (Array.catMaybes [ exprVarName va, exprVarName vb ])
                step = StepOp { dst, op: "*", lhs: va, rhs: vb, guardVars: vars, guardShift: 31 }
            in Tuple ref (st2 { next = st2.next + 1, memo = Map.insert e ref st2.memo, steps = Array.snoc st2.steps step })
      Tuple result finalSt = go root { next: 0, memo: Map.empty, steps: [], clampedParams: Set.empty }
    in { steps: finalSt.steps, result, clampedParams: finalSt.clampedParams }

  emitSteps clamps needNonNeg lt31 lt61 steps result =
    let
      clampStmts = Array.concatMap (\c -> case c of
        StepClamp dst src ->
          [ GoAssign dst (GoVar src)
          , GoIfElse (GoBinOp "<" (GoVar dst) (i64 0)) [ GoMutate dst (i64 0) ] []
          ]
        _ -> []) clamps
      inner = emitOps needNonNeg lt31 lt61 steps result
    in if Array.null clampStmts then inner else GoBlock (clampStmts <> [ inner ])

  emitOps needNonNeg lt31 lt61 steps result = case Array.uncons steps of
    Nothing ->
      let remaining = Array.fromFoldable needNonNeg
          retStmt = GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ result ])
      in case remaining of
        [] -> retStmt
        _ ->
          let cond = foldl1 (\a b -> GoBinOp "&&" a b) (map (\v -> GoBinOp ">=" (GoVar v) (i64 0)) remaining)
          in GoIfElse cond [ retStmt ] []
    Just { head: StepOp op, tail } ->
      let
        isProved v = if op.guardShift == 31 then Set.member v lt31 else Set.member v lt61
        unchecked = Array.filter (not <<< isProved) op.guardVars
        lt31' = if op.guardShift == 31 then foldl (flip Set.insert) lt31 unchecked else lt31
        lt61' = foldl (flip Set.insert) lt61 unchecked
        needNonNeg' = foldl (flip Set.delete) needNonNeg unchecked
        isFinal = Array.null tail && Set.isEmpty needNonNeg' && result == GoVar op.dst
        rhsExpr = GoBinOp op.op op.lhs op.rhs
        bodyStmts = if isFinal
          then [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ rhsExpr ]) ]
          else [ GoAssign op.dst rhsExpr, emitOps needNonNeg' lt31' lt61' tail result ]
      in case unchecked of
        [] -> GoBlock bodyStmts
        _ ->
          let combined = foldl1 (\a b -> GoBinOp "|" a b) (map GoVar unchecked)
              cond = GoBinOp "<" (u64 combined) (shiftLimit op.guardShift)
          in GoIfElse cond bodyStmts []
    Just { head: StepClamp _ _, tail } ->
      emitOps needNonNeg lt31 lt61 tail result

  foldl1 f arr = case Array.uncons arr of
    Just { head, tail } -> foldl f head tail
    Nothing -> GoVar "true"

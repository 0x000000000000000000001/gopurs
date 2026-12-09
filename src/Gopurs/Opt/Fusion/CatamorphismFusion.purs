module Gopurs.Opt.Fusion.CatamorphismFusion
  ( optimize
  ) where

import Prelude

import Control.Alternative (guard)
import Control.Monad.State (StateT, evalStateT, get, modify_, put)
import Control.Monad.Trans.Class (lift)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldMap, foldl, foldr)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(Abs, Accessor, App, Branch, CtorDef, CtorSaturated, EffectBind, EffectDefer, EffectPure, Fail, Let, LetRec, Lit, Local, PrimEffect, PrimOp, Typed, UncurriedAbs, UncurriedApp, UncurriedEffectAbs, UncurriedEffectApp, Update, Var), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Ref = Tuple (Maybe Ident) Level

type Shape =
  { ty :: ExprType
  , name :: String
  , constructorType :: ConstructorType
  , constructors :: Map (Qualified Ident) (Array ExprType)
  }

data Algebra
  = Field Int
  | Constant Int
  | Unary BackendOperator1 Algebra
  | Binary BackendOperator2 Algebra Algebra

type Consumer =
  { name :: Ident
  , shape :: Shape
  , cases :: Map (Qualified Ident) Algebra
  }

type CandidateInfo =
  { name :: Ident
  , worker :: Ident
  , origType :: ExprType
  , argTypes :: Array ExprType
  , usedParams :: Array Boolean
  , keptParams :: Array Boolean
  , workerType :: ExprType
  , retType :: ExprType
  , isEntry :: Boolean
  , origExpr :: NeutralExpr
  }

type VerifiedProducer =
  { info :: CandidateInfo
  , binding :: NeutralExpr
  , ctorCount :: Int
  , callees :: Set Ident
  }

type FusionPlan =
  { consumer :: Consumer
  , entries :: Map Ident VerifiedProducer
  , allProducers :: Map Ident VerifiedProducer
  }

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

closeReachable :: Map Ident VerifiedProducer -> Set Ident -> Array Ident -> Set Ident
closeReachable producers visited queue = case Array.uncons queue of
  Nothing -> visited
  Just { head, tail } ->
    let
      next = case Map.lookup head producers of
        Nothing -> []
        Just p -> Array.filter (\c -> not (Set.member c visited) && Map.member c producers) (Array.fromFoldable p.callees)
      visited' = foldl (\s x -> Set.insert x s) visited next
    in
      closeReachable producers visited' (tail <> next)

-- ============================================================================
-- 1. Consumer recognition (pure, total structural Int catamorphism on closed ADT)
-- ============================================================================

strip :: NeutralExpr -> BackendSyntax NeutralExpr
strip (NeutralExpr syntax) = case syntax of
  Typed _ value -> strip value
  Syn.TypeApp value _ -> strip value
  _ -> syntax

annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syntax) = case syntax of
  Typed ty _ -> Just ty
  Syn.TypeApp value _ -> annotation value
  _ -> Nothing

compatible :: ExprType -> NeutralExpr -> Boolean
compatible ty value = case annotation value of
  Nothing -> true
  Just actual -> actual == ty

arrow :: ExprType -> { args :: Array ExprType, result :: ExprType }
arrow (Func args result) =
  let rest = arrow result
  in { args: args <> rest.args, result: rest.result }
arrow result = { args: [], result }

peelArrow :: Int -> ExprType -> { args :: Array ExprType, result :: ExprType }
peelArrow n ty
  | n <= 0 = { args: [], result: ty }
  | otherwise = case ty of
      Func args result ->
        let k = Array.length args
        in if k <= n then
          let rest = peelArrow (n - k) result
          in { args: args <> rest.args, result: rest.result }
        else
          { args: Array.take n args, result: Func (Array.drop n args) result }
      _ -> { args: Array.replicate n Any, result: Any }

abstractions :: NeutralExpr -> { args :: Array Ref, body :: NeutralExpr }
abstractions value = case strip value of
  Abs args body ->
    let rest = abstractions body
    in { args: NEA.toArray args <> rest.args, body: rest.body }
  UncurriedAbs args body ->
    let rest = abstractions body
    in { args: args <> rest.args, body: rest.body }
  _ -> { args: [], body: value }

application :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
application value = case strip value of
  App fn args ->
    let prior = application fn
    in { head: prior.head, args: prior.args <> NEA.toArray args }
  UncurriedApp fn args ->
    let prior = application fn
    in { head: prior.head, args: prior.args <> args }
  _ -> { head: value, args: [] }

globalIdent :: ModuleName -> NeutralExpr -> Maybe Ident
globalIdent owner value = case strip value of
  Var (Qualified actual name) | actual == Just owner || actual == Nothing -> Just name
  _ -> Nothing

typed :: ExprType -> NeutralExpr -> NeutralExpr
typed ty = NeutralExpr <<< Typed ty

localInt :: Ref -> NeutralExpr
localInt (Tuple name level) = typed Int (NeutralExpr (Local name level))

isLocal :: Ref -> NeutralExpr -> Boolean
isLocal ref value = case strip value of
  Local name level -> ref == Tuple name level
  _ -> false

integer :: Int -> NeutralExpr
integer value = typed Int (NeutralExpr (Lit (LitInt value)))

treeShape :: BackendModule -> ExprType -> Maybe Shape
treeShape mod ty = do
  info <- case ty of
    ADT full _ args -> Just { full, args }
    _ -> Nothing
  decl <- Array.find (\d -> unwrap mod.name <> "." <> d.name == info.full) mod.dataDecls
  guard (not (Array.null decl.constructors) && Array.length decl.vars == Array.length info.args)
  guard (all (_ == Int) info.args)
  let
    variables = Map.fromFoldable (Array.zip decl.vars info.args)
    substitute = case _ of
      TypeVar name -> fromMaybe (TypeVar name) (Map.lookup name variables)
      ADT full path args -> ADT full path (map substitute args)
      other -> other
    constructors = Map.fromFoldable
      (map (\ctor -> Tuple (Qualified (Just mod.name) (Ident ctor.name)) (map substitute ctor.fields)) decl.constructors)
    fields = Array.concatMap (map substitute <<< _.fields) decl.constructors
  guard (Map.size constructors == Array.length decl.constructors)
  guard (all (\field -> field == Int || field == ty) fields && any (_ == ty) fields)
  pure
    { ty
    , name: decl.name
    , constructors
    , constructorType: if Array.length decl.constructors == 1 then ProductType else SumType
    }

recognizeConsumer :: BackendModule -> Ident -> NeutralExpr -> Maybe Consumer
recognizeConsumer mod name value = do
  signature <- arrow <$> annotation value
  ty <- case signature.args, signature.result of
    [ arg ], Int -> Just arg
    _, _ -> Nothing
  shape <- treeShape mod ty
  let lambda = abstractions value
  input <- case lambda.args of
    [ ref ] -> Just ref
    _ -> Nothing
  branches <- case strip lambda.body of
    Branch cases failure -> case strip failure of
      Fail _ -> Just (NEA.toArray cases)
      _ -> Nothing
    _ -> Nothing
  cases <- traverse
    (\(Pair condition body) -> do
      ctor <- case strip condition of
        PrimOp (Op1 (OpIsTag ctor) source) | isLocal input source -> Just ctor
        _ -> Nothing
      fields <- Map.lookup ctor shape.constructors
      algebra <- recognizeAlgebra mod.name name shape ctor fields input body
      guard (fieldOrder algebra == Array.mapWithIndex (\index _ -> index) fields)
      pure (Tuple ctor algebra))
    branches
  let indexed = Map.fromFoldable cases
  guard (Map.size indexed == Array.length cases && Map.keys indexed == Map.keys shape.constructors)
  pure { name, shape, cases: indexed }

fieldIndex :: Shape -> Qualified Ident -> Array ExprType -> Ref -> NeutralExpr -> Maybe Int
fieldIndex shape ctor fields input value = case strip value of
  Accessor source (GetCtorField actual kind typeName ctorName label index) -> do
    guard (isLocal input source && actual == ctor && kind == shape.constructorType)
    guard (typeName == ProperName shape.name && Qualified (case ctor of Qualified owner _ -> owner) ctorName == ctor)
    guard (label == "value" <> show index)
    ty <- Array.index fields index
    guard (compatible ty value)
    pure index
  _ -> Nothing

recognizeAlgebra :: ModuleName -> Ident -> Shape -> Qualified Ident -> Array ExprType -> Ref -> NeutralExpr -> Maybe Algebra
recognizeAlgebra owner self shape ctor fields input value = do
  guard (compatible Int value)
  case strip value of
    Lit (LitInt n) -> Just (Constant n)
    Accessor _ _ -> do
      index <- fieldIndex shape ctor fields input value
      guard (Array.index fields index == Just Int)
      pure (Field index)
    App _ _ -> do
      let call = application value
      guard (globalIdent owner call.head == Just self)
      child <- case call.args of
        [ arg ] -> Just arg
        _ -> Nothing
      index <- fieldIndex shape ctor fields input child
      guard (Array.index fields index == Just shape.ty)
      pure (Field index)
    PrimOp (Op1 op child) | op == OpIntNegate || op == OpIntBitNot ->
      Unary op <$> go child
    PrimOp (Op2 op left right) | totalIntOperator op ->
      Binary op <$> go left <*> go right
    _ -> Nothing
  where
  go = recognizeAlgebra owner self shape ctor fields input

fieldOrder :: Algebra -> Array Int
fieldOrder = case _ of
  Field index -> [ index ]
  Constant _ -> []
  Unary _ child -> fieldOrder child
  Binary _ left right -> fieldOrder left <> fieldOrder right

totalIntOperator :: BackendOperator2 -> Boolean
totalIntOperator = case _ of
  OpIntNum OpAdd -> true
  OpIntNum OpSubtract -> true
  OpIntNum OpMultiply -> true
  OpIntBitAnd -> true
  OpIntBitOr -> true
  OpIntBitXor -> true
  OpIntBitShiftLeft -> true
  OpIntBitShiftRight -> true
  OpIntBitZeroFillShiftRight -> true
  _ -> false

instantiateAlgebra :: Array Ref -> Algebra -> Maybe NeutralExpr
instantiateAlgebra refs = case _ of
  Field index -> localInt <$> Array.index refs index
  Constant n -> Just (integer n)
  Unary op child -> typed Int <<< NeutralExpr <<< PrimOp <<< Op1 op <$> instantiateAlgebra refs child
  Binary op left right -> do
    a <- instantiateAlgebra refs left
    b <- instantiateAlgebra refs right
    pure (typed Int (NeutralExpr (PrimOp (Op2 op a b))))

-- ============================================================================
-- 2. Type helpers (target ADT T, standard polymorphic wrappers Either/Maybe/Tuple)
-- ============================================================================

mentionsType :: ExprType -> ExprType -> Boolean
mentionsType target ty
  | ty == target = true
  | otherwise = case ty of
      Array a -> mentionsType target a
      ADT _ _ args -> any (mentionsType target) args
      CoreFn.TypeApp f args -> mentionsType target f || any (mentionsType target) args
      Func args ret -> any (mentionsType target) args || mentionsType target ret
      Row props tail -> any (mentionsType target <<< snd) props || maybeFalse (mentionsType target) tail
      Record inner -> mentionsType target inner
      ForAll _ inner -> mentionsType target inner
      ConstrainedType cs inner -> any (any (mentionsType target) <<< snd) cs || mentionsType target inner
      _ -> false
  where
  maybeFalse f = case _ of
    Nothing -> false
    Just x -> f x

substType :: ExprType -> ExprType -> ExprType -> ExprType
substType target repl ty
  | ty == target = repl
  | otherwise = case ty of
      Array a -> Array (substType target repl a)
      ADT full path args -> ADT full path (map (substType target repl) args)
      CoreFn.TypeApp f args -> CoreFn.TypeApp (substType target repl f) (map (substType target repl) args)
      Func args ret -> Func (map (substType target repl) args) (substType target repl ret)
      Row props tail -> Row (map (\(Tuple k v) -> Tuple k (substType target repl v)) props) (map (substType target repl) tail)
      Record inner -> Record (substType target repl inner)
      ForAll vs inner -> ForAll vs (substType target repl inner)
      ConstrainedType cs inner ->
        ConstrainedType (map (\(Tuple c args) -> Tuple c (map (substType target repl) args)) cs) (substType target repl inner)
      other -> other

-- | A carrier type is either `T`-free, `T` itself, or built solely from standard
-- | polymorphic wrapper ADTs (`Either`, `Maybe`, `Tuple`) around carrier types.
isCarrierType :: ExprType -> ExprType -> Boolean
isCarrierType target ty
  | ty == target = true
  | not (mentionsType target ty) = true
  | otherwise = case ty of
      ADT "Data.Either.Either" _ [ l, r ] ->
        isCarrierType target l && isCarrierType target r
      ADT "Data.Maybe.Maybe" _ [ a ] ->
        isCarrierType target a
      ADT "Data.Tuple.Tuple" _ [ a, b ] ->
        isCarrierType target a && isCarrierType target b
      _ -> false

-- | A valid producer function type has carrier types on all used parameters
-- | and a carrier return type (with at least one used parameter or return mentioning `T`).
isProducerFnTypeWithUsage :: ExprType -> Array Boolean -> ExprType -> Boolean
isProducerFnTypeWithUsage target usedMask ty =
  let
    sig = arrow ty
    paired = Array.zip sig.args usedMask
    usedArgTypes = Array.mapMaybe (\(Tuple t u) -> if u then Just t else Nothing) paired
  in not (Array.null sig.args)
    && Array.length sig.args == Array.length usedMask
    && (mentionsType target sig.result || any (mentionsType target) usedArgTypes)
    && all (isCarrierType target) usedArgTypes
    && isCarrierType target sig.result

isProducerFnType :: ExprType -> ExprType -> Boolean
isProducerFnType target ty =
  let sig = arrow ty
  in not (Array.null sig.args)
    && mentionsType target ty
    && all (isCarrierType target) sig.args
    && isCarrierType target sig.result

-- Substitute `target -> repl` in a producer function's return type and kept
-- parameter types, dropping parameters whose `keptMask` entry is `false`.
buildWorkerFnType :: ExprType -> ExprType -> Array Boolean -> Array Boolean -> ExprType -> ExprType
buildWorkerFnType target repl usedMask keptMask origTy =
  let
    sig = arrow origTy
    keptArgs = Array.mapMaybe
      (\(Tuple i ty) ->
        if fromMaybe true (Array.index keptMask i) then
          Just (if fromMaybe true (Array.index usedMask i) then substType target repl ty else ty)
        else
          Nothing)
      (Array.mapWithIndex Tuple sig.args)
    ret' = substType target repl sig.result
  in
    if Array.null keptArgs then ret'
    else Func keptArgs ret'

isTrivialPureArg :: NeutralExpr -> Boolean
isTrivialPureArg expr = case strip expr of
  Lit (LitInt _) -> true
  Lit (LitBoolean _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitNumber _) -> true
  Local _ _ -> true
  Var _ -> true
  Syn.PrimUndefined -> true
  Abs _ _ -> true
  UncurriedAbs _ _ -> true
  CtorSaturated _ _ _ _ fields -> all (isTrivialPureArg <<< snd) fields
  _ -> false

-- Check across all module bindings whether unused parameter `paramIdx` of `fnName`
-- is always supplied with a trivially pure argument (at saturated call sites) and
-- never referenced bare as a value, so it can safely be stripped from the clone.
canStripParam :: ModuleName -> Array (Tuple Ident NeutralExpr) -> Ident -> Int -> Int -> Boolean
canStripParam modName allBindings fnName arity paramIdx =
  all (\b -> go (snd b)) allBindings
  where
  isTargetVar e = case strip e of
    Var (Qualified mbOwner n) -> (mbOwner == Just modName || mbOwner == Nothing) && n == fnName
    _ -> false

  go expr@(NeutralExpr syntax) = case syntax of
    App _ _ -> checkCall expr
    UncurriedApp _ _ -> checkCall expr
    Var _ -> not (isTargetVar expr)
    _ -> all go syntax

  checkCall expr =
    let call = application expr
    in if isTargetVar call.head then
      Array.length call.args == arity
        && (case Array.index call.args paramIdx of
              Just arg -> isTrivialPureArg arg
              Nothing -> false)
        && all go call.args
    else
      go call.head && all go call.args

-- Refine unknown (`Any` / `TypeVar`) slots in a type annotation when the
-- enclosing expected type concretely pins that exact slot.
refineWithExpected :: ExprType -> Maybe ExprType -> ExprType -> ExprType
refineWithExpected _ mbExpected ty = case mbExpected of
  Nothing -> ty
  Just expected -> go expected ty
  where
  isUnk = case _ of
    Any -> true
    TypeVar _ -> true
    _ -> false
  go exp t
    | isUnk t && not (isUnk exp) = exp
    | otherwise = case exp, t of
        ADT f1 p1 a1, ADT f2 _ a2 | f1 == f2 && Array.length a1 == Array.length a2 ->
          ADT f1 p1 (Array.zipWith go a1 a2)
        Func a1 r1, Func a2 r2 | Array.length a1 == Array.length a2 ->
          Func (Array.zipWith go a1 a2) (go r1 r2)
        _, _ -> t

projectExpectedField :: Qualified Ident -> Int -> Maybe ExprType -> Maybe ExprType
projectExpectedField ctor idx mbExp = mbExp >>= projectWrapperField ctor idx

mentionsRef :: Ref -> NeutralExpr -> Boolean
mentionsRef targetRef@(Tuple _ targetLvl) = go
  where
  go (NeutralExpr syntax) = case syntax of
    Local mb lvl -> Tuple mb lvl == targetRef
    Abs params body ->
      not (any (\p -> snd p == targetLvl) (NEA.toArray params)) && go body
    UncurriedAbs params body ->
      not (any (\p -> snd p == targetLvl) params) && go body
    UncurriedEffectAbs params body ->
      not (any (\p -> snd p == targetLvl) params) && go body
    Let _ lvl rhs body -> go rhs || (lvl /= targetLvl && go body)
    EffectBind _ lvl rhs body -> go rhs || (lvl /= targetLvl && go body)
    LetRec lvl binds body -> lvl /= targetLvl && (any (go <<< snd) (NEA.toArray binds) || go body)
    other -> any go other

isWrapperCtor :: Qualified Ident -> Boolean
isWrapperCtor (Qualified (Just (ModuleName m)) (Ident n)) = case m, n of
  "Data.Either", "Left" -> true
  "Data.Either", "Right" -> true
  "Data.Maybe", "Nothing" -> true
  "Data.Maybe", "Just" -> true
  "Data.Tuple", "Tuple" -> true
  _, _ -> false
isWrapperCtor _ = false

projectWrapperField :: Qualified Ident -> Int -> ExprType -> Maybe ExprType
projectWrapperField (Qualified (Just (ModuleName m)) (Ident n)) idx ty = case m, n, idx, ty of
  "Data.Either", "Left", 0, ADT "Data.Either.Either" _ [ l, _ ] -> Just l
  "Data.Either", "Right", 0, ADT "Data.Either.Either" _ [ _, r ] -> Just r
  "Data.Maybe", "Just", 0, ADT "Data.Maybe.Maybe" _ [ a ] -> Just a
  "Data.Tuple", "Tuple", 0, ADT "Data.Tuple.Tuple" _ [ a, _ ] -> Just a
  "Data.Tuple", "Tuple", 1, ADT "Data.Tuple.Tuple" _ [ _, b ] -> Just b
  _, _, _, _ -> Nothing
projectWrapperField _ _ _ = Nothing

-- ============================================================================
-- 3. Closed producer family discovery (fixpoint pruning) & cloning
-- ============================================================================

buildFusionPlan
  :: BackendModule
  -> WorkerNames.Names
  -> Array (Tuple Ident NeutralExpr)
  -> Consumer
  -> Maybe { plan :: FusionPlan, names :: WorkerNames.Names }
buildFusionPlan mod names0 allBindings consumer =
  let
    target = consumer.shape.ty
    rawCandidates = Array.mapMaybe
      (\(Tuple name expr) -> do
        guard (name /= consumer.name && not (Map.member name mod.foreign))
        ty <- annotation expr
        let lam = abstractions expr
        let sig = arrow ty
        guard (Array.length lam.args == Array.length sig.args)
        let usedParams = map (\ref -> mentionsRef ref lam.body) lam.args
        guard (isProducerFnTypeWithUsage target usedParams ty)
        guard (not (hasEffectSyntax expr))
        let
          usedArgTypes = Array.mapMaybe (\(Tuple t u) -> if u then Just t else Nothing) (Array.zip sig.args usedParams)
          isEntry = not (any (mentionsType target) usedArgTypes) && mentionsType target sig.result
          arity = Array.length sig.args
          keptCandidate = Array.mapWithIndex
            (\i isUsed -> isUsed || not (canStripParam mod.name allBindings name arity i))
            usedParams
          keptParams = if any identity keptCandidate then keptCandidate else Array.replicate arity true
          workerType = buildWorkerFnType target Int usedParams keptParams ty
        Just { name, origType: ty, argTypes: sig.args, usedParams, keptParams, workerType, retType: sig.result, isEntry, origExpr: expr })
      allBindings
  in
    if Array.null rawCandidates then
      Nothing
    else
      let
        named = foldl
          (\acc c ->
            let
              worker = WorkerNames.fresh "__gopurs_cata_" c.name acc.names
              info =
                { name: c.name
                , worker
                , origType: c.origType
                , argTypes: c.argTypes
                , usedParams: c.usedParams
                , keptParams: c.keptParams
                , workerType: c.workerType
                , retType: c.retType
                , isEntry: c.isEntry
                , origExpr: c.origExpr
                }
            in
              { names: WorkerNames.reserve worker acc.names
              , cands: Map.insert c.name info acc.cands
              })
          { names: names0, cands: Map.empty }
          rawCandidates

        verified = pruneFixpoint mod.name consumer named.cands
        productive = filterProductive verified
        entries = Map.filter (\p -> p.info.isEntry) productive
      in
        if Map.isEmpty entries then
          Nothing
        else
          Just
            { plan: { consumer, entries, allProducers: productive }
            , names: named.names
            }

-- Keep only bindings that transitively construct at least one `T` constructor.
filterProductive :: Map Ident VerifiedProducer -> Map Ident VerifiedProducer
filterProductive verified =
  let
    direct = Set.fromFoldable $
      Array.mapMaybe (\p -> if p.ctorCount > 0 then Just p.info.name else Nothing) (Array.fromFoldable (Map.values verified))
    go active =
      let
        added = Array.mapMaybe
          (\p ->
            if Set.member p.info.name active then Nothing
            else if any (\c -> Set.member c active) (Array.fromFoldable p.callees) then Just p.info.name
            else Nothing)
          (Array.fromFoldable (Map.values verified))
      in
        if Array.null added then active
        else go (foldl (\s x -> Set.insert x s) active added)
    keep = go direct
  in
    Map.filter (\p -> Set.member p.info.name keep) verified

pruneFixpoint :: ModuleName -> Consumer -> Map Ident CandidateInfo -> Map Ident VerifiedProducer
pruneFixpoint modName consumer cands =
  let
    results = Map.mapMaybe (verifyCandidate modName consumer cands) cands
  in
    if Map.size results == Map.size cands then
      results
    else if Map.isEmpty results then
      Map.empty
    else
      pruneFixpoint modName consumer (Map.filterWithKey (\k _ -> Map.member k results) cands)

type RewriteSt =
  { nextLevel :: Int
  , ctorCount :: Int
  , callees :: Set Ident
  }

type RewriteM = StateT RewriteSt Maybe

freshLevel :: RewriteM Level
freshLevel = do
  st <- get
  put (st { nextLevel = st.nextLevel + 1 })
  pure (Level st.nextLevel)

verifyCandidate :: ModuleName -> Consumer -> Map Ident CandidateInfo -> CandidateInfo -> Maybe VerifiedProducer
verifyCandidate modName consumer cands info =
  let
    initSt = { nextLevel: maximumLevel info.origExpr + 1, ctorCount: 0, callees: Set.empty }
  in
    case evalStateT (do
      rewritten <- rewriteProducerTop modName consumer cands info Map.empty info.origExpr
      st <- get
      pure { binding: rewritten, ctorCount: st.ctorCount, callees: st.callees }) initSt of
      Nothing -> Nothing
      Just res ->
        Just
          { info
          , binding: res.binding
          , ctorCount: res.ctorCount
          , callees: res.callees
          }

-- Rewrite top-level producer lambda spine, binding params into `env` from `Typed`
-- function types and stripping unused parameters marked `false` in `info.keptParams`.
rewriteProducerTop
  :: ModuleName
  -> Consumer
  -> Map Ident CandidateInfo
  -> CandidateInfo
  -> Map Ref ExprType
  -> NeutralExpr
  -> RewriteM NeutralExpr
rewriteProducerTop modName consumer cands info env origExpr =
  let
    lam = abstractions origExpr
    keptRefs = Array.mapMaybe
      (\(Tuple i r) -> if fromMaybe true (Array.index info.keptParams i) then Just r else Nothing)
      (Array.mapWithIndex Tuple lam.args)
    env' = bindParams env lam.args info.argTypes
  in do
    keptNE <- lift (NEA.fromArray keptRefs)
    body' <- rewriteProducerExpr modName consumer cands env' (Just info.retType) lam.body
    pure (typed info.workerType (NeutralExpr (Abs keptNE body')))

rewriteProducerWithType
  :: ModuleName
  -> Consumer
  -> Map Ident CandidateInfo
  -> Map Ref ExprType
  -> Maybe ExprType
  -> NeutralExpr
  -> RewriteM NeutralExpr
rewriteProducerWithType modName consumer cands env mbTy expr@(NeutralExpr syntax) =
  let target = consumer.shape.ty
  in case syntax of
    Typed ty inner -> do
      let refinedTy = refineFnType target mbTy ty
      inner' <- rewriteProducerWithType modName consumer cands env (Just refinedTy) inner
      pure (typed (substType target Int refinedTy) inner')
    Syn.TypeApp inner ty -> do
      inner' <- rewriteProducerWithType modName consumer cands env mbTy inner
      pure (NeutralExpr (Syn.TypeApp inner' (substType target Int ty)))
    Abs params body -> do
      let
        pArr = NEA.toArray params
        peeled = case mbTy of
          Just ty -> peelArrow (Array.length pArr) ty
          Nothing -> { args: Array.replicate (Array.length pArr) Any, result: Any }
      lift (guard (all (isCarrierType target) peeled.args))
      let env' = bindParams env pArr peeled.args
      body' <- rewriteProducerWithType modName consumer cands env' (Just peeled.result) body
      pure (NeutralExpr (Abs params body'))
    UncurriedAbs params body -> do
      let
        peeled = case mbTy of
          Just ty -> peelArrow (Array.length params) ty
          Nothing -> { args: Array.replicate (Array.length params) Any, result: Any }
      lift (guard (all (isCarrierType target) peeled.args))
      let env' = bindParams env params peeled.args
      body' <- rewriteProducerWithType modName consumer cands env' (Just peeled.result) body
      pure (NeutralExpr (UncurriedAbs params body'))
    _ -> rewriteProducerExpr modName consumer cands env mbTy expr

bindParams :: Map Ref ExprType -> Array Ref -> Array ExprType -> Map Ref ExprType
bindParams env params types =
  foldl
    (\m (Tuple ref@((Tuple _ lvl)) ty) -> Map.insert ref ty (deleteLevel lvl m))
    env
    (Array.zip params types)

deleteLevel :: forall v. Level -> Map Ref v -> Map Ref v
deleteLevel lvl = Map.filterWithKey (\(Tuple _ l) _ -> l /= lvl)

-- Infer original (pre-substitution) ExprType of an expression using Typed annotations and env.
inferOrigType :: ModuleName -> Consumer -> Map Ident CandidateInfo -> Map Ref ExprType -> NeutralExpr -> ExprType
inferOrigType modName consumer cands env = go
  where
  go (NeutralExpr syntax) = case syntax of
    Typed ty inner | ty /= Any ->
      -- Refine polymorphic `Tuple Any/TypeVar` annotations from concrete fields when possible
      case ty, strip inner of
        ADT "Data.Tuple.Tuple" _ [ t0, t1 ], CtorSaturated _ _ _ _ [ Tuple _ a, Tuple _ b ]
          | isUnknownTy t0 || isUnknownTy t1 ->
              let
                fa = if isUnknownTy t0 then go a else t0
                fb = if isUnknownTy t1 then go b else t1
              in ADT "Data.Tuple.Tuple" [ "Data", "Tuple", "Tuple" ] [ fa, fb ]
        _, _ -> ty
    Typed _ inner -> go inner
    Syn.TypeApp inner _ -> go inner
    Local mb lvl -> fromMaybe Any (Map.lookup (Tuple mb lvl) env)
    Var (Qualified mbOwner name) | mbOwner == Just modName || mbOwner == Nothing ->
      case Map.lookup name cands of
        Just info -> info.origType
        Nothing -> Any
    CtorSaturated ctor _ _ _ fields ->
      if Map.member ctor consumer.cases then
        consumer.shape.ty
      else case ctor, fields of
        Qualified (Just (ModuleName "Data.Tuple")) (Ident "Tuple"), [ Tuple _ a, Tuple _ b ] ->
          ADT "Data.Tuple.Tuple" [ "Data", "Tuple", "Tuple" ] [ go a, go b ]
        Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just"), [ Tuple _ a ] ->
          ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ go a ]
        Qualified (Just (ModuleName "Data.Either")) (Ident "Right"), [ Tuple _ a ] ->
          ADT "Data.Either.Either" [ "Data", "Either", "Either" ] [ Any, go a ]
        Qualified (Just (ModuleName "Data.Either")) (Ident "Left"), [ Tuple _ a ] ->
          ADT "Data.Either.Either" [ "Data", "Either", "Either" ] [ go a, Any ]
        _, _ -> Any
    Accessor src (GetCtorField ctor _ _ _ _ idx) ->
      fromMaybe Any (projectWrapperField ctor idx (go src))
    App fn args ->
      (peelArrow (NEA.length args) (go fn)).result
    UncurriedApp fn args ->
      (peelArrow (Array.length args) (go fn)).result
    Branch pairs _ ->
      go (case NEA.head pairs of Pair _ body -> body)
    Let mb lvl rhs body ->
      let rhsTy = go rhs
      in inferOrigType modName consumer cands (Map.insert (Tuple mb lvl) rhsTy (deleteLevel lvl env)) body
    Lit (LitInt _) -> Int
    Lit (LitBoolean _) -> Boolean
    Lit (LitString _) -> String
    Lit (LitChar _) -> Char
    Lit (LitNumber _) -> Number
    _ -> Any

  isUnknownTy = case _ of
    Any -> true
    TypeVar _ -> true
    _ -> false

-- Check whether an expression syntactically references `T`, a `T`-carrying local, or a `P` producer.
exprTouchesTarget :: ModuleName -> Consumer -> Map Ident CandidateInfo -> Map Ref ExprType -> NeutralExpr -> Boolean
exprTouchesTarget modName consumer cands env = go
  where
  target = consumer.shape.ty
  go (NeutralExpr syntax) = case syntax of
    Typed ty inner -> mentionsType target ty || go inner
    Syn.TypeApp inner ty -> mentionsType target ty || go inner
    Local mb lvl -> case Map.lookup (Tuple mb lvl) env of
      Just ty -> mentionsType target ty
      Nothing -> false
    Var (Qualified mbOwner name) | mbOwner == Just modName || mbOwner == Nothing ->
      Map.member name cands || name == consumer.name
    CtorSaturated ctor _ _ _ fields ->
      Map.member ctor consumer.cases || any (go <<< snd) fields
    Accessor src (GetCtorField ctor _ _ _ _ _) ->
      Map.member ctor consumer.cases || go src
    PrimOp (Op1 (OpIsTag ctor) src) ->
      Map.member ctor consumer.cases || go src
    Let mb lvl rhs body ->
      let
        rhsTy = inferOrigType modName consumer cands env rhs
        env' = Map.insert (Tuple mb lvl) rhsTy (deleteLevel lvl env)
      in go rhs || exprTouchesTarget modName consumer cands env' body
    LetRec lvl binds body ->
      let
        env' = foldl
          (\m (Tuple n rhs) -> Map.insert (Tuple (Just n) lvl) (fromMaybe Any (annotation rhs)) m)
          (deleteLevel lvl env)
          (NEA.toArray binds)
      in any (exprTouchesTarget modName consumer cands env' <<< snd) (NEA.toArray binds)
        || exprTouchesTarget modName consumer cands env' body
    Abs params body ->
      let env' = foldl (\m (Tuple _ l) -> deleteLevel l m) env (NEA.toArray params)
      in exprTouchesTarget modName consumer cands env' body
    UncurriedAbs params body ->
      let env' = foldl (\m (Tuple _ l) -> deleteLevel l m) env params
      in exprTouchesTarget modName consumer cands env' body
    other -> any go other

-- Core fail-closed producer expression rewriter.
rewriteProducerExpr
  :: ModuleName
  -> Consumer
  -> Map Ident CandidateInfo
  -> Map Ref ExprType
  -> Maybe ExprType
  -> NeutralExpr
  -> RewriteM NeutralExpr
rewriteProducerExpr modName consumer cands env mbExp expr@(NeutralExpr syntax) =
  let
    target = consumer.shape.ty
    recur = rewriteProducerExpr modName consumer cands env Nothing
    recurExp e = rewriteProducerExpr modName consumer cands env e
    touches = exprTouchesTarget modName consumer cands env
  in case syntax of
    Typed ty inner -> do
      let refinedTy = refineWithExpected target mbExp ty
      -- Allow `T`-free types, carrier types, and local producer function types.
      lift (guard (not (mentionsType target refinedTy) || isCarrierType target refinedTy || isProducerFnType target refinedTy))
      inner' <- case strip inner of
        Abs _ _ -> rewriteProducerWithType modName consumer cands env (Just refinedTy) inner
        UncurriedAbs _ _ -> rewriteProducerWithType modName consumer cands env (Just refinedTy) inner
        _ -> recurExp (Just refinedTy) inner
      pure (typed (substType target Int refinedTy) inner')

    Syn.TypeApp inner ty -> do
      lift (guard (not (mentionsType target ty) || isCarrierType target ty))
      inner' <- recurExp mbExp inner
      pure (NeutralExpr (Syn.TypeApp inner' (substType target Int ty)))

    Lit _ -> do
      lift (guard (not (touches expr)))
      pure expr

    Local mb lvl -> do
      case Map.lookup (Tuple mb lvl) env of
        Just ty -> lift (guard (isCarrierType target ty || isProducerFnType target ty))
        Nothing -> pure unit
      pure (NeutralExpr (Local mb lvl))

    Var (Qualified mbOwner name) ->
      if (mbOwner == Just modName || mbOwner == Nothing) && Map.member name cands then
        case Map.lookup name cands of
          Just info -> do
            -- Bare reference to a producer with stripped params cannot be rewritten safely.
            lift (guard (all identity info.keptParams))
            modify_ (\st -> st { callees = Set.insert name st.callees })
            pure (NeutralExpr (Var (Qualified (Just modName) info.worker)))
          Nothing -> lift Nothing
      else do
        -- Non-producer global (e.g. `natP`, `charAt`, `toCharCode`): must not be consumer itself.
        lift (guard (not ((mbOwner == Just modName || mbOwner == Nothing) && name == consumer.name)))
        pure expr

    CtorSaturated ctor kind typeName ctorName fields ->
      case Map.lookup ctor consumer.cases, Map.lookup ctor consumer.shape.constructors of
        Just algebra, Just fieldTypes -> do
          -- Replace target ADT constructor with `eval`'s pure total algebra!
          let shape = consumer.shape
          lift (guard (kind == shape.constructorType
            && typeName == ProperName shape.name
            && Qualified (Just modName) ctorName == ctor
            && Array.length fields == Array.length fieldTypes
            && map fst fields == Array.mapWithIndex (\i _ -> "value" <> show i) fieldTypes))
          case algebra, fields of
            Field 0, [ Tuple _ fExpr ] -> do
              f' <- recurExp (Array.index fieldTypes 0) fExpr
              modify_ (\st -> st { ctorCount = st.ctorCount + 1 })
              pure f'
            _, _ -> do
              boundFields <- traverse
                (\(Tuple fTy (Tuple _ fExpr)) -> do
                  f' <- recurExp (Just fTy) fExpr
                  lvl <- freshLevel
                  pure (Tuple (Tuple Nothing lvl) f'))
                (Array.zip fieldTypes fields)
              algExpr <- lift (instantiateAlgebra (map fst boundFields) algebra)
              modify_ (\st -> st { ctorCount = st.ctorCount + 1 })
              pure (foldr (\(Tuple (Tuple mb l) rhs) acc -> typed Int (NeutralExpr (Let mb l rhs acc))) algExpr boundFields)
        _, _ ->
          if isWrapperCtor ctor then do
            fields' <- traverse
              (\(Tuple idx (Tuple lbl fExpr)) ->
                Tuple lbl <$> recurExp (projectExpectedField ctor idx mbExp) fExpr)
              (Array.mapWithIndex Tuple fields)
            let ctorNode = NeutralExpr (CtorSaturated ctor kind typeName ctorName fields')
            pure (case mbExp of
              Just exp | mentionsType target exp -> typed (substType target Int exp) ctorNode
              _ -> ctorNode)
          else do
            lift (guard (not (touches expr)))
            pure expr

    Accessor src acc -> case acc of
      GetCtorField ctor _ _ _ _ _ ->
        if Map.member ctor consumer.cases then
          -- Producers must never inspect/deconstruct `T`.
          lift Nothing
        else if isWrapperCtor ctor then do
          src' <- recur src
          pure (NeutralExpr (Accessor src' acc))
        else do
          lift (guard (not (touches expr)))
          pure expr
      _ -> do
        lift (guard (not (touches expr)))
        pure expr

    PrimOp (Op1 (OpIsTag ctor) src) ->
      if Map.member ctor consumer.cases then
        lift Nothing
      else if isWrapperCtor ctor then do
        src' <- recur src
        pure (NeutralExpr (PrimOp (Op1 (OpIsTag ctor) src')))
      else do
        lift (guard (not (touches expr)))
        pure expr

    PrimOp _ -> do
      -- Non-tag primitive ops must not consume `T`-carrying values.
      lift (guard (not (touches expr)))
      pure expr

    App fn args ->
      rewriteCallApp modName consumer cands env false expr fn (NEA.toArray args)

    UncurriedApp fn args ->
      rewriteCallApp modName consumer cands env true expr fn args

    Let mb lvl rhs body ->
      case strip body of
        CtorSaturated ctor kind typeName ctorName [ Tuple lbl arg ]
          | isWrapperCtor ctor && isLocal (Tuple mb lvl) arg ->
              case strip rhs of
                CtorSaturated innerCtor _ _ _ _ | isWrapperCtor innerCtor ->
                  recurExp mbExp (NeutralExpr (CtorSaturated ctor kind typeName ctorName [ Tuple lbl rhs ]))
                _ -> do
                  let rhsOrigTy = inferOrigType modName consumer cands env rhs
                  lift (guard (isCarrierType target rhsOrigTy || isProducerFnType target rhsOrigTy))
                  rhs' <- recurExp (if mentionsType target rhsOrigTy then Just rhsOrigTy else Nothing) rhs
                  let env' = Map.insert (Tuple mb lvl) rhsOrigTy (deleteLevel lvl env)
                  body' <- rewriteProducerExpr modName consumer cands env' mbExp body
                  pure (collapseIdentityLet (Tuple mb lvl) rhs' body')
        _ -> do
          let rhsOrigTy = inferOrigType modName consumer cands env rhs
          lift (guard (isCarrierType target rhsOrigTy || isProducerFnType target rhsOrigTy))
          rhs' <- recurExp (if mentionsType target rhsOrigTy then Just rhsOrigTy else Nothing) rhs
          let env' = Map.insert (Tuple mb lvl) rhsOrigTy (deleteLevel lvl env)
          body' <- rewriteProducerExpr modName consumer cands env' mbExp body
          pure (collapseIdentityLet (Tuple mb lvl) rhs' body')

    LetRec lvl binds body -> do
      let bindArr = NEA.toArray binds
      typedBinds <- lift $ traverse
        (\(Tuple name rhs) -> do
          ty <- annotation rhs
          let expRet = if isTailCalledIn name lvl body then mbExp else Nothing
          let refined = refineFnType target expRet ty
          guard (isProducerFnType target refined || not (mentionsType target refined))
          pure (Tuple name { ty: refined, rhs }))
        bindArr
      let
        env' = foldl
          (\m (Tuple name info) -> Map.insert (Tuple (Just name) lvl) info.ty m)
          (deleteLevel lvl env)
          typedBinds
      binds' <- traverse
        (\(Tuple name info) -> do
          rhs' <- rewriteProducerWithType modName consumer cands env' (Just info.ty) info.rhs
          pure (Tuple name rhs'))
        typedBinds
      bindsNE <- lift (NEA.fromArray binds')
      body' <- rewriteProducerExpr modName consumer cands env' mbExp body
      pure (NeutralExpr (LetRec lvl bindsNE body'))

    Branch pairs fallback -> do
      pairs' <- traverse
        (\(Pair cond arm) -> do
          cond' <- recur cond
          arm' <- recurExp mbExp arm
          pure (Pair cond' arm'))
        pairs
      fallback' <- recurExp mbExp fallback
      let brNode = NeutralExpr (Branch pairs' fallback')
      pure (case mbExp of
        Just exp | mentionsType target exp -> typed (substType target Int exp) brNode
        _ -> brNode)

    Fail msg ->
      pure (NeutralExpr (Fail msg))

    Abs _ _ -> do
      -- Nested escaping closures are only admitted when completely `T`-free.
      lift (guard (not (touches expr)))
      pure expr

    UncurriedAbs _ _ -> do
      lift (guard (not (touches expr)))
      pure expr

    Update _ _ -> do
      lift (guard (not (touches expr)))
      pure expr

    CtorDef _ _ _ _ -> do
      lift (guard (not (touches expr)))
      pure expr

    -- Reject all Effect / PrimEffect syntax in producers.
    EffectBind _ _ _ _ -> lift Nothing
    EffectPure _ -> lift Nothing
    EffectDefer _ -> lift Nothing
    UncurriedEffectAbs _ _ -> lift Nothing
    UncurriedEffectApp _ _ -> lift Nothing
    PrimEffect _ -> lift Nothing
    Syn.PrimUndefined -> pure expr

isTailCalledIn :: Ident -> Level -> NeutralExpr -> Boolean
isTailCalledIn name lvl = go
  where
  go expr = case strip expr of
    App _ _ -> isSelfCall expr
    UncurriedApp _ _ -> isSelfCall expr
    Let _ l _ b -> l /= lvl && go b
    Branch pairs fallback -> any (\(Pair _ arm) -> go arm) pairs || go fallback
    _ -> false
  isSelfCall e = case strip (application e).head of
    Local (Just n) l -> n == name && l == lvl
    _ -> false

refineFnType :: ExprType -> Maybe ExprType -> ExprType -> ExprType
refineFnType target mbExp ty = case mbExp of
  Nothing -> ty
  Just expected -> go expected ty
  where
  go exp t = case exp, t of
    Func a1 r1, Func a2 r2 | Array.length a1 == Array.length a2 ->
      Func (Array.zipWith (\e x -> refineWithExpected target (Just e) x) a1 a2) (go r1 r2)
    Func _ r1, _ -> go r1 t
    _, Func a2 r2 -> Func a2 (go exp r2)
    _, _ -> refineWithExpected target (Just exp) t

-- Collapse identity wrapper reconstruction introduced when a catamorphism's leaf
-- constructor (e.g. `Lit n -> n`) becomes the identity:
--   let v = rhs in case v of Right (Tuple a b) -> Right (Tuple a b); _ -> v  ==>  rhs
collapseIdentityLet :: Ref -> NeutralExpr -> NeutralExpr -> NeutralExpr
collapseIdentityLet ref@(Tuple mb lvl) rhs body =
  if isIdentityReconstruct ref body then rhs
  else NeutralExpr (Let mb lvl rhs body)
  where
  unwrapLocal :: Map Ref NeutralExpr -> NeutralExpr -> NeutralExpr
  unwrapLocal aliases e = case strip e of
    Local m l -> case Map.lookup (Tuple m l) aliases of
      Just target -> unwrapLocal aliases target
      Nothing -> e
    _ -> e

  isFieldOf :: Map Ref NeutralExpr -> Qualified Ident -> Int -> NeutralExpr -> NeutralExpr -> Boolean
  isFieldOf aliases ctor idx target expr = case strip (unwrapLocal aliases expr) of
    Accessor src (GetCtorField c _ _ _ _ i) ->
      c == ctor && i == idx && sameLocalOrField aliases target src
    _ -> false

  sameLocalOrField :: Map Ref NeutralExpr -> NeutralExpr -> NeutralExpr -> Boolean
  sameLocalOrField aliases a b = case strip (unwrapLocal aliases a), strip (unwrapLocal aliases b) of
    Local m1 l1, Local m2 l2 -> m1 == m2 && l1 == l2
    Accessor s1 (GetCtorField c1 _ _ _ _ i1), Accessor s2 (GetCtorField c2 _ _ _ _ i2) ->
      c1 == c2 && i1 == i2 && sameLocalOrField aliases s1 s2
    _, _ -> false

  -- Peel trivial `let x = e in body` aliases inside a branch arm.
  peelAliases :: Map Ref NeutralExpr -> NeutralExpr -> { aliases :: Map Ref NeutralExpr, inner :: NeutralExpr }
  peelAliases aliases e = case strip e of
    Let m l r b -> peelAliases (Map.insert (Tuple m l) r aliases) b
    _ -> { aliases, inner: e }

  reconstructs :: Map Ref NeutralExpr -> Qualified Ident -> NeutralExpr -> NeutralExpr -> Boolean
  reconstructs aliases ctor src armExpr =
    let peeled = peelAliases aliases armExpr
    in case strip peeled.inner of
      CtorSaturated c _ _ _ []
        | c == ctor && c == Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing") ->
            true
      CtorSaturated c _ _ _ [ Tuple _ f0 ] | c == ctor ->
        isFieldOf peeled.aliases ctor 0 src f0
          || case strip (unwrapLocal peeled.aliases f0) of
               CtorSaturated tc _ _ _ [ Tuple _ t0, Tuple _ t1 ]
                 | tc == Qualified (Just (ModuleName "Data.Tuple")) (Ident "Tuple") ->
                     let
                       innerSrc = NeutralExpr (Accessor src (GetCtorField ctor SumType (ProperName "") (Ident "") "value0" 0))
                     in isFieldOf peeled.aliases tc 0 innerSrc t0
                       && isFieldOf peeled.aliases tc 1 innerSrc t1
               _ -> false
      _ -> false

  wrapperComplement :: Qualified Ident -> Maybe (Qualified Ident)
  wrapperComplement (Qualified (Just (ModuleName m)) (Ident n)) = case m, n of
    "Data.Either", "Right" -> Just (Qualified (Just (ModuleName "Data.Either")) (Ident "Left"))
    "Data.Either", "Left" -> Just (Qualified (Just (ModuleName "Data.Either")) (Ident "Right"))
    "Data.Maybe", "Just" -> Just (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing"))
    "Data.Maybe", "Nothing" -> Just (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just"))
    _, _ -> Nothing
  wrapperComplement _ = Nothing

  preservesArm :: Ref -> Qualified Ident -> NeutralExpr -> NeutralExpr -> Boolean
  preservesArm vRef ctor src arm = isLocal vRef arm || reconstructs Map.empty ctor src arm

  isIdentityReconstruct :: Ref -> NeutralExpr -> Boolean
  isIdentityReconstruct vRef e = case strip e of
    Branch pairs fallback -> case NEA.toArray pairs of
      [ Pair cond arm ] ->
        case strip cond of
          PrimOp (Op1 (OpIsTag ctor) src) | isLocal vRef src ->
            case wrapperComplement ctor of
              Just otherCtor ->
                preservesArm vRef ctor src arm && preservesArm vRef otherCtor src fallback
              Nothing -> false
          _ -> false
      [ Pair cond1 arm1, Pair cond2 arm2 ] ->
        case strip cond1, strip cond2 of
          PrimOp (Op1 (OpIsTag c1) s1), PrimOp (Op1 (OpIsTag c2) s2)
            | isLocal vRef s1 && isLocal vRef s2 && wrapperComplement c1 == Just c2 ->
                preservesArm vRef c1 s1 arm1 && preservesArm vRef c2 s2 arm2
          _, _ -> false
      _ -> false
    _ -> false

rewriteCallApp
  :: ModuleName
  -> Consumer
  -> Map Ident CandidateInfo
  -> Map Ref ExprType
  -> Boolean
  -> NeutralExpr
  -> NeutralExpr
  -> Array NeutralExpr
  -> RewriteM NeutralExpr
rewriteCallApp modName consumer cands env isUncurried wholeExpr fn args =
  let
    target = consumer.shape.ty
    recur = rewriteProducerExpr modName consumer cands env Nothing
    fullCall = application wholeExpr
    mbDirectCand = case strip fullCall.head of
      Var (Qualified mbOwner name)
        | (mbOwner == Just modName || mbOwner == Nothing) -> Map.lookup name cands
      _ -> Nothing
    mbKnownLocalTy = case strip fullCall.head of
      Local mb lvl -> case Map.lookup (Tuple mb lvl) env of
        Just ty | isProducerFnType target ty -> Just ty
        _ -> Nothing
      _ -> Nothing
    buildApp fn' args' =
      if isUncurried then
        pure (NeutralExpr (UncurriedApp fn' args'))
      else do
        ne <- lift (NEA.fromArray args')
        pure (NeutralExpr (App fn' ne))
  in
    case mbDirectCand of
      Just info | Array.length fullCall.args == Array.length info.argTypes -> do
        let
          paired = Array.mapWithIndex Tuple fullCall.args
          droppedOk = all
            (\(Tuple i a) -> fromMaybe true (Array.index info.keptParams i) || isTrivialPureArg a)
            paired
        lift (guard droppedOk)
        let keptArgs = Array.mapMaybe (\(Tuple i a) -> if fromMaybe true (Array.index info.keptParams i) then Just a else Nothing) paired
        args' <- traverse recur keptArgs
        modify_ (\st -> st { callees = Set.insert info.name st.callees })
        let workerFn = typed info.workerType (NeutralExpr (Var (Qualified (Just modName) info.worker)))
        buildApp workerFn args'
      _ ->
        case mbKnownLocalTy of
          Just localTy -> do
            fn' <- rewriteProducerExpr modName consumer cands env (Just localTy) fn
            args' <- traverse recur args
            buildApp fn' args'
          Nothing -> do
            -- External / T-free function call (e.g. `natP s i`, `charAt i s`, `toCharCode c`):
            -- neither callee nor any argument may touch `T`.
            lift (guard (not (exprTouchesTarget modName consumer cands env fn)))
            lift (guard (not (any (exprTouchesTarget modName consumer cands env) args)))
            fn' <- recur fn
            args' <- traverse recur args
            buildApp fn' args'

hasEffectSyntax :: NeutralExpr -> Boolean
hasEffectSyntax (NeutralExpr syntax) = case syntax of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  EffectDefer _ -> true
  UncurriedEffectAbs _ _ -> true
  UncurriedEffectApp _ _ -> true
  PrimEffect _ -> true
  other -> any hasEffectSyntax other

-- ============================================================================
-- 4. Call-site rewriting (direct composition & single-use wrapper destructuring)
-- ============================================================================

type SiteResult =
  { expr :: NeutralExpr
  , used :: Set Ident
  }

rewriteExprWithPlans :: ModuleName -> Array FusionPlan -> NeutralExpr -> SiteResult
rewriteExprWithPlans modName plans = go
  where
  go expr@(NeutralExpr syntax) =
    case tryFuseDirect modName plans expr of
      Just directRes -> directRes
      Nothing -> case tryFuseLetWrapper modName plans expr of
        Just letRes ->
          -- Also continue rewriting inside the fused expression for any nested sites
          let sub = go letRes.expr
          in { expr: sub.expr, used: Set.union letRes.used sub.used }
        Nothing ->
          let children = map go syntax
          in { expr: NeutralExpr (map _.expr children), used: foldMap _.used children }

-- Pattern A: `eval (prod args...)` where `prod` returns `T` directly.
tryFuseDirect :: ModuleName -> Array FusionPlan -> NeutralExpr -> Maybe SiteResult
tryFuseDirect modName plans expr = do
  let call = application expr
  consumerName <- globalIdent modName call.head
  arg <- case call.args of
    [ a ] -> Just a
    _ -> Nothing
  let prodCall = application arg
  prodName <- globalIdent modName prodCall.head
  plan <- Array.find (\p -> p.consumer.name == consumerName && Map.member prodName p.entries) plans
  prod <- Map.lookup prodName plan.entries
  guard (prod.info.retType == plan.consumer.shape.ty)
  guard (Array.length prodCall.args == Array.length prod.info.argTypes)
  guard (compatible Int expr)
  let
    paired = Array.mapWithIndex Tuple prodCall.args
  guard (all (\(Tuple i a) -> fromMaybe true (Array.index prod.info.keptParams i) || isTrivialPureArg a) paired)
  let
    keptArgs = Array.mapMaybe (\(Tuple i a) -> if fromMaybe true (Array.index prod.info.keptParams i) then Just a else Nothing) paired
    rewrittenArgs = map (rewriteExprWithPlans modName plans) keptArgs
    argExprs = map _.expr rewrittenArgs
    argUsed = foldMap _.used rewrittenArgs
  workerCallExpr <- buildWorkerApp modName prod.info.worker prod.info.workerType Int argExprs
  pure { expr: workerCallExpr, used: Set.insert prod.info.worker argUsed }

-- Pattern B: `let v = prod args... in body` where `prod` returns `T` or wrapper `W[T]`
-- and every `T`-typed projection of `v` in `body` flows solely into `eval`.
tryFuseLetWrapper :: ModuleName -> Array FusionPlan -> NeutralExpr -> Maybe SiteResult
tryFuseLetWrapper modName plans expr = case expr of
  NeutralExpr (Typed outerTy (NeutralExpr (Let mb lvl rhs body))) -> do
    res <- fuseLet modName plans mb lvl rhs body
    pure { expr: typed outerTy res.expr, used: res.used }
  NeutralExpr (Let mb lvl rhs body) ->
    fuseLet modName plans mb lvl rhs body
  _ -> Nothing

fuseLet :: ModuleName -> Array FusionPlan -> Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> Maybe SiteResult
fuseLet modName plans mb lvl rhs body = do
  let prodCall = application rhs
  prodName <- globalIdent modName prodCall.head
  Array.findMap
    (\plan -> do
      prod <- Map.lookup prodName plan.entries
      guard (Array.length prodCall.args == Array.length prod.info.argTypes)
      let paired = Array.mapWithIndex Tuple prodCall.args
      guard (all (\(Tuple i a) -> fromMaybe true (Array.index prod.info.keptParams i) || isTrivialPureArg a) paired)
      let target = plan.consumer.shape.ty
      let newRetTy = substType target Int prod.info.retType
      let initTracked = Map.singleton (Tuple mb lvl) prod.info.retType
      res <- rewriteConsumerBody modName plan.consumer initTracked body
      guard (res.evalCount >= 1)
      let
        keptArgs = Array.mapMaybe (\(Tuple i a) -> if fromMaybe true (Array.index prod.info.keptParams i) then Just a else Nothing) paired
        rewrittenArgs = map (rewriteExprWithPlans modName plans) keptArgs
        argExprs = map _.expr rewrittenArgs
        argUsed = foldMap _.used rewrittenArgs
      workerCallExpr <- buildWorkerApp modName prod.info.worker prod.info.workerType newRetTy argExprs
      pure
        { expr: NeutralExpr (Let mb lvl workerCallExpr res.expr)
        , used: Set.insert prod.info.worker argUsed
        })
    plans

buildWorkerApp :: ModuleName -> Ident -> ExprType -> ExprType -> Array NeutralExpr -> Maybe NeutralExpr
buildWorkerApp modName worker fnTy retTy args = do
  ne <- NEA.fromArray args
  let fn = typed fnTy (NeutralExpr (Var (Qualified (Just modName) worker)))
  pure (typed retTy (NeutralExpr (App fn ne)))

-- Tracked-value consumer body verifier & rewriter.
-- Guarantees fail-closed that no tracked `T`-carrying binding or `T`-typed
-- projection escapes un-consumed; every `T` payload must flow exclusively
-- into `consumer.name` (or be unused).
type BodyRes =
  { expr :: NeutralExpr
  , evalCount :: Int
  }

rewriteConsumerBody :: ModuleName -> Consumer -> Map Ref ExprType -> NeutralExpr -> Maybe BodyRes
rewriteConsumerBody modName consumer = go
  where
  target = consumer.shape.ty

  -- Check if `e` is a tracked local or a wrapper `GetCtorField` chain rooted at a tracked local,
  -- returning its original `ExprType` and rewritten expression (with `T -> Int` on Typed wrappers).
  matchTrackedPath :: Map Ref ExprType -> NeutralExpr -> Maybe { origTy :: ExprType, rewritten :: NeutralExpr }
  matchTrackedPath tracked (NeutralExpr syntax) = case syntax of
    Typed ty inner -> do
      r <- matchTrackedPath tracked inner
      pure { origTy: r.origTy, rewritten: typed (substType target Int ty) r.rewritten }
    Syn.TypeApp inner ty -> do
      r <- matchTrackedPath tracked inner
      pure { origTy: r.origTy, rewritten: NeutralExpr (Syn.TypeApp r.rewritten (substType target Int ty)) }
    Local mb lvl -> do
      ty <- Map.lookup (Tuple mb lvl) tracked
      pure { origTy: ty, rewritten: NeutralExpr (Local mb lvl) }
    Accessor src acc@(GetCtorField ctor _ _ _ _ idx) | isWrapperCtor ctor -> do
      r <- matchTrackedPath tracked src
      fieldTy <- projectWrapperField ctor idx r.origTy
      pure { origTy: fieldTy, rewritten: NeutralExpr (Accessor r.rewritten acc) }
    _ -> Nothing

  go :: Map Ref ExprType -> NeutralExpr -> Maybe BodyRes
  go tracked expr@(NeutralExpr syntax)
    | Map.isEmpty tracked = Just { expr, evalCount: 0 }
    | otherwise = case syntax of
        -- 1. Consumer call `eval <tracked-T-path>` -> `<rewritten-Int-path>`!
        App _ _ | Just fused <- tryConsumeCall tracked expr -> Just fused
        UncurriedApp _ _ | Just fused <- tryConsumeCall tracked expr -> Just fused
        Typed ty inner | Just fused <- tryConsumeCall tracked inner ->
          Just { expr: typed ty fused.expr, evalCount: fused.evalCount }

        -- 2. Wrapper tag inspection `OpIsTag Right/Left/Just/Nothing/Tuple <tracked-wrapper>`
        PrimOp (Op1 (OpIsTag ctor) src)
          | isWrapperCtor ctor
          , Just r <- matchTrackedPath tracked src
          , r.origTy /= target ->
              Just { expr: NeutralExpr (PrimOp (Op1 (OpIsTag ctor) r.rewritten)), evalCount: 0 }

        -- 3. Non-`T` projection from a tracked wrapper (e.g. `Left.value0`, `Tuple.value0` of `Tuple Int Expr`)
        Accessor _ (GetCtorField _ _ _ _ _ _)
          | Just r <- matchTrackedPath tracked expr ->
              if not (mentionsType target r.origTy) then
                Just { expr: r.rewritten, evalCount: 0 }
              else
                -- A `T`-carrying projection outside `eval` / `Let` RHS escapes!
                Nothing

        -- 4. Bare tracked local outside allowed positions -> escape!
        Local mb lvl ->
          if isJust (Map.lookup (Tuple mb lvl) tracked) then Nothing
          else Just { expr, evalCount: 0 }

        -- 5. `Let`: propagate tracked projections/aliases into `tracked` (respecting level shadowing)
        Let mb lvl rhs body ->
          case matchTrackedPath tracked rhs of
            Just r | mentionsType target r.origTy -> do
              let tracked' = Map.insert (Tuple mb lvl) r.origTy (deleteLevel lvl tracked)
              rb <- go tracked' body
              Just { expr: NeutralExpr (Let mb lvl r.rewritten rb.expr), evalCount: rb.evalCount }
            _ -> do
              rr <- go tracked rhs
              let tracked' = deleteLevel lvl tracked
              rb <- go tracked' body
              Just { expr: NeutralExpr (Let mb lvl rr.expr rb.expr), evalCount: rr.evalCount + rb.evalCount }

        LetRec lvl binds body -> do
          let tracked' = deleteLevel lvl tracked
          rBinds <- traverse (\(Tuple n rhs) -> (\r -> Tuple (Tuple n r.expr) r.evalCount) <$> go tracked' rhs) binds
          rb <- go tracked' body
          let binds' = map fst rBinds
          let cnt = foldl (\c x -> c + snd x) rb.evalCount (NEA.toArray rBinds)
          Just { expr: NeutralExpr (LetRec lvl binds' rb.expr), evalCount: cnt }

        Abs params body -> do
          let tracked' = foldl (\m (Tuple _ l) -> deleteLevel l m) tracked (NEA.toArray params)
          rb <- go tracked' body
          Just { expr: NeutralExpr (Abs params rb.expr), evalCount: rb.evalCount }

        UncurriedAbs params body -> do
          let tracked' = foldl (\m (Tuple _ l) -> deleteLevel l m) tracked params
          rb <- go tracked' body
          Just { expr: NeutralExpr (UncurriedAbs params rb.expr), evalCount: rb.evalCount }

        EffectBind mb lvl rhs body -> do
          rr <- go tracked rhs
          let tracked' = deleteLevel lvl tracked
          rb <- go tracked' body
          Just { expr: NeutralExpr (EffectBind mb lvl rr.expr rb.expr), evalCount: rr.evalCount + rb.evalCount }

        Branch pairs fallback -> do
          rPairs <- traverse
            (\(Pair c b) -> do
              rc <- go tracked c
              rb <- go tracked b
              Just { pair: Pair rc.expr rb.expr, count: rc.evalCount + rb.evalCount })
            pairs
          rf <- go tracked fallback
          let cnt = foldl (\acc x -> acc + x.count) rf.evalCount (NEA.toArray rPairs)
          Just { expr: NeutralExpr (Branch (map _.pair rPairs) rf.expr), evalCount: cnt }

        Typed ty inner -> do
          case matchTrackedPath tracked inner of
            Just r | not (mentionsType target r.origTy) ->
              Just { expr: typed ty r.rewritten, evalCount: 0 }
            _ -> do
              ri <- go tracked inner
              Just { expr: typed ty ri.expr, evalCount: ri.evalCount }

        Syn.TypeApp inner ty -> do
          ri <- go tracked inner
          Just { expr: NeutralExpr (Syn.TypeApp ri.expr ty), evalCount: ri.evalCount }

        -- Generic structural recursion for remaining nodes (App, PrimOp, CtorSaturated, Lit, EffectPure, etc.)
        _ -> do
          rChildren <- traverse (go tracked) syntax
          let cnt = foldl (\acc x -> acc + x.evalCount) 0 rChildren
          Just { expr: NeutralExpr (map _.expr rChildren), evalCount: cnt }

  tryConsumeCall :: Map Ref ExprType -> NeutralExpr -> Maybe BodyRes
  tryConsumeCall tracked e = do
    let call = application e
    callee <- globalIdent modName call.head
    guard (callee == consumer.name)
    arg <- case call.args of
      [ a ] -> Just a
      _ -> Nothing
    r <- matchTrackedPath tracked arg
    guard (r.origTy == target)
    Just { expr: typed Int r.rewritten, evalCount: 1 }

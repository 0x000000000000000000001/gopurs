module Gopurs.Opt.Fusion.CatamorphismFusion.Analysis
  ( Algebra(..)
  , CandidateInfo
  , Consumer
  , FusionPlan
  , Ref
  , Shape
  , VerifiedProducer
  , abstractions
  , annotation
  , application
  , arrow
  , buildWorkerFnType
  , canStripParam
  , closeReachable
  , compatible
  , globalIdent
  , instantiateAlgebra
  , isCarrierType
  , isLocal
  , isProducerFnType
  , isProducerFnTypeWithUsage
  , isTrivialPureArg
  , isWrapperCtor
  , mentionsRef
  , mentionsType
  , peelArrow
  , projectExpectedField
  , projectWrapperField
  , recognizeConsumer
  , refineWithExpected
  , strip
  , substType
  , typed
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(LetRec, EffectBind, Let, UncurriedEffectAbs, UncurriedAbs, Abs, Local, Var, UncurriedApp, App, CtorSaturated, Lit, PrimOp, Accessor, Fail, Branch, Typed), Level, Pair(..))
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

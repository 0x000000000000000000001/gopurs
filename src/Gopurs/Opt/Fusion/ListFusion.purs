module Gopurs.Opt.Fusion.ListFusion (optimize, optimizeWith) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Effect (Effect)
import Effect.Ref as ERef
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Ref = Tuple (Maybe Ident) Level
type Shape = { ty :: ExprType, empty :: Qualified Ident, cons :: Qualified Ident }
type Loop = { level :: Level, name :: Ident, args :: Array Ref, body :: NeutralExpr, initial :: Array NeutralExpr, signature :: { args :: Array ExprType, result :: ExprType } }
type Folder = { shape :: Shape, name :: Ident, accRef :: Ref, itemRef :: Ref, stepExpr :: NeutralExpr, requiresIntAdd :: Boolean }
type Filter = { shape :: Shape, name :: Ident, item :: Ref, predicate :: NeutralExpr }
type Mapper = { shape :: Shape, name :: Ident, item :: Ref, transform :: NeutralExpr }
type Scalar = { ty :: ExprType, expr :: NeutralExpr }

-- | Fuse closed, immediately consumed `range -> [filter/map]* -> fold` list
-- | pipelines into scalar tail-recursive loops that feed TCO, Int32Loops, and
-- | AffineLoops/ScalarEvolution. Supports:
-- | - module-local `List` ADTs and imported `Data.List.Types.List` (when metadata
-- |   is provided via `optimizeWith`)
-- | - optional `filter` and/or `map` stages (or direct `foldl f seed (range ...)`)
-- | - descending and ascending producers with arbitrary positive constant steps
-- |   and constant or enclosing-scope Int bounds
-- | - `Data.List.{range,filter,map,foldl}` / `Data.List.Types.{map,foldl}` pipelines
optimize :: BackendModule -> BackendModule
optimize = optimizeWith Nothing

optimizeWith :: Maybe CodegenMetadata -> BackendModule -> BackendModule
optimizeWith mbMetadata mod =
  let bindings = Array.concatMap _.bindings mod.bindings
      folders = Map.fromFoldable $ Array.mapMaybe (\(Tuple name value) ->
        map (Tuple name) (recognizeFolder mbMetadata mod name value)) bindings
      filters = Map.fromFoldable $ Array.mapMaybe (\(Tuple name value) ->
        map (Tuple name) (recognizeFilter mbMetadata mod name value)) bindings
      mappers = Map.fromFoldable $ Array.mapMaybe (\(Tuple name value) ->
        map (Tuple name) (recognizeMapper mbMetadata mod name value)) bindings
      ctx = { current: mod.name, folders, filters, mappers }
  in mod { bindings = map (\group -> group { bindings = map (\(Tuple name value) ->
    Tuple name (unsafePerformEffect do
      levelRef <- ERef.new (maximumLevel value + 1)
      rewrite levelRef ctx Set.empty value)) group.bindings }) mod.bindings }

type FusionCtx =
  { current :: ModuleName
  , folders :: Map.Map Ident Folder
  , filters :: Map.Map Ident Filter
  , mappers :: Map.Map Ident Mapper
  }

isLeafSyntax :: forall a. BackendSyntax a -> Boolean
isLeafSyntax = case _ of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  Fail _ -> true
  CtorDef _ _ _ _ -> true
  _ -> false

rewrite :: ERef.Ref Int -> FusionCtx -> Set Ref -> NeutralExpr -> Effect NeutralExpr
rewrite levelRef ctx inScope original@(NeutralExpr syntax)
  | isLeafSyntax syntax = pure original
  | otherwise = do
      base <- ERef.read levelRef
      case fuse ctx inScope base original of
        Just { expr: result, usedLevels } -> do
          ERef.write (base + usedLevels) levelRef
          pure result
        Nothing -> case syntax of
          Abs args body -> do
            let nextScope = foldl (\s ref -> Set.insert ref s) inScope (NEA.toArray args)
            body' <- rewrite levelRef ctx nextScope body
            pure (NeutralExpr (Abs args body'))
          Let ident level val body -> do
            val' <- rewrite levelRef ctx inScope val
            body' <- rewrite levelRef ctx (Set.insert (Tuple ident level) inScope) body
            pure (NeutralExpr (Let ident level val' body'))
          LetRec level bindings body -> do
            let nextScope = foldl (\s (Tuple ident _) -> Set.insert (Tuple (Just ident) level) s) inScope (NEA.toArray bindings)
            bindings' <- traverse (\(Tuple ident v) -> Tuple ident <$> rewrite levelRef ctx nextScope v) bindings
            body' <- rewrite levelRef ctx nextScope body
            pure (NeutralExpr (LetRec level bindings' body'))
          _ -> NeutralExpr <$> traverse (rewrite levelRef ctx inScope) syntax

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

arrow :: ExprType -> { args :: Array ExprType, result :: ExprType }
arrow (Func args result) = let rest = arrow result in { args: args <> rest.args, result: rest.result }
arrow ty = { args: [], result: ty }

abstractions :: NeutralExpr -> { args :: Array Ref, body :: NeutralExpr }
abstractions value = case strip value of
  Abs args body -> let rest = abstractions body in { args: NEA.toArray args <> rest.args, body: rest.body }
  _ -> { args: [], body: value }

application :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
application value = case strip value of
  App fn args -> let prior = application fn in { head: prior.head, args: prior.args <> NEA.toArray args }
  _ -> { head: value, args: [] }

typed :: ExprType -> NeutralExpr -> NeutralExpr
typed ty = NeutralExpr <<< Typed ty

local :: ExprType -> Ref -> NeutralExpr
local ty (Tuple name level) = typed ty (NeutralExpr (Local name level))

isLocal :: Ref -> NeutralExpr -> Boolean
isLocal ref value = case strip value of
  Local name level -> ref == Tuple name level
  _ -> false

global :: ModuleName -> NeutralExpr -> Maybe Ident
global current value = case strip value of
  Var (Qualified owner name) | owner == Just current || owner == Nothing -> Just name
  _ -> Nothing

qualifiedVar :: String -> String -> NeutralExpr -> Boolean
qualifiedVar owner name value = case strip value of
  Var (Qualified (Just (ModuleName foundOwner)) (Ident foundName)) ->
    foundOwner == owner && foundName == name
  _ -> false

integer :: Int -> NeutralExpr
integer value = typed Int (NeutralExpr (Lit (LitInt value)))

intLiteral :: NeutralExpr -> Maybe Int
intLiteral value = case strip value of
  Lit (LitInt found) -> Just found
  _ -> Nothing

-- | Resolve the concrete layout from TAST rather than constructor spelling.
-- | Admits module-local Nil/Cons ADTs instantiated at Int, plus imported
-- | singly-linked pointer ADTs (e.g. Data.List.Types.List) when metadata is given.
listShape :: Maybe CodegenMetadata -> BackendModule -> ExprType -> Maybe Shape
listShape mbMetadata mod ty = case ty of
  ADT full _ args -> case localListShape mod full args ty of
    Just shape -> Just shape
    Nothing -> mbMetadata >>= \meta -> importedListShape meta full args ty
  _ -> Nothing

localListShape :: BackendModule -> String -> Array ExprType -> ExprType -> Maybe Shape
localListShape mod full args ty = do
  decl <- Array.find (\decl -> unwrap mod.name <> "." <> decl.name == full) mod.dataDecls
  guard (Array.length decl.vars == Array.length args)
  guard (all (_ == Int) args)
  let variables = Map.fromFoldable (Array.zip decl.vars args)
      substitute = case _ of
        TypeVar name -> fromMaybe (TypeVar name) (Map.lookup name variables)
        ADT name path innerArgs -> ADT name path (map substitute innerArgs)
        other -> other
  Tuple empty cons <- case decl.constructors of
    [ a, b ] | Array.null a.fields -> Just (Tuple a b)
    [ a, b ] | Array.null b.fields -> Just (Tuple b a)
    _ -> Nothing
  guard (map substitute cons.fields == [ Int, ty ])
  pure { ty, empty: Qualified (Just mod.name) (Ident empty.name), cons: Qualified (Just mod.name) (Ident cons.name) }

importedListShape :: CodegenMetadata -> String -> Array ExprType -> ExprType -> Maybe Shape
importedListShape metadata full args ty = do
  guard (all (_ == Int) args)
  path <- Map.lookup full metadata.pointerAdtPaths
  guard (path.arity == Array.length args)
  let parts = String.split (Pattern ".") full
  { init: ownerParts } <- Array.unsnoc parts
  guard (not (Array.null ownerParts))
  let ownerModStr = String.joinWith "." ownerParts
      ownerMod = ModuleName ownerModStr
      ownerUnit = String.replaceAll (Pattern ".") (String.Replacement "_") ownerModStr
  consInfo <- Map.lookup (ownerUnit <> "." <> path.ctorName) metadata.ctorTypes
  guard (Array.length consInfo.vars == path.arity)
  let variables = Map.fromFoldable (Array.zip consInfo.vars args)
      substitute = case _ of
        TypeVar name -> fromMaybe (TypeVar name) (Map.lookup name variables)
        ADT name p innerArgs -> ADT name p (map substitute innerArgs)
        other -> other
  guard (map substitute consInfo.fields == [ Int, ty ])
  let consBase = "Constructor_" <> ownerUnit <> "_" <> path.ctorName
  Tuple leafKey _ <- Array.find (\(Tuple _ leaf) -> leaf.nodeBaseStruct == consBase && leaf.nodeCtor == path.ctorName)
    (Map.toUnfoldable metadata.pointerAdtLeaves)
  emptyName <- String.stripPrefix (Pattern ("Constructor_" <> ownerUnit <> "_")) leafKey
  pure { ty, empty: Qualified (Just ownerMod) (Ident emptyName), cons: Qualified (Just ownerMod) (Ident path.ctorName) }

emptyList :: Shape -> NeutralExpr -> Boolean
emptyList shape value = case strip value of
  CtorSaturated name _ _ _ fields -> name == shape.empty && Array.null fields
  Var name -> name == shape.empty
  _ -> false

field :: Shape -> Ref -> Int -> NeutralExpr -> Boolean
field shape ref index value = case strip value of
  Accessor base (GetCtorField name _ _ _ _ found) -> name == shape.cons && index == found && isLocal ref base
  _ -> false

consFields :: Shape -> NeutralExpr -> Maybe (Tuple NeutralExpr NeutralExpr)
consFields shape value = case strip value of
  CtorSaturated name _ _ _ [ Tuple _ head, Tuple _ tail ] | name == shape.cons -> Just (Tuple head tail)
  _ -> Nothing

tag :: Qualified Ident -> Ref -> NeutralExpr -> Boolean
tag expected ref value = case strip value of
  PrimOp (Op1 (OpIsTag name) input) -> name == expected && isLocal ref input
  _ -> false

listCases :: Shape -> Ref -> NeutralExpr -> Maybe { empty :: NeutralExpr, cons :: NeutralExpr }
listCases shape ref value = case strip value of
  Branch cases failure -> case NEA.toArray cases, strip failure of
    [ Pair nilTest nilBody, Pair consTest consBody ], Fail _
      | tag shape.empty ref nilTest && tag shape.cons ref consTest -> Just { empty: nilBody, cons: consBody }
    _, _ -> Nothing
  _ -> Nothing

two :: forall a. Array a -> Maybe (Tuple a a)
two [ a, b ] = Just (Tuple a b)
two _ = Nothing

single :: forall a. Array a -> Maybe a
single [ value ] = Just value
single _ = Nothing

-- | Recognize a local additive/counting left-fold worker over a list shape:
-- | `foldl _ acc Nil = acc; foldl f acc (Cons x xs) = foldl f (acc + expr(x)) xs`
-- | where `expr(x)` is a pure scalar Int expression in `x` (including `x` or `1`).
recognizeFolder :: Maybe CodegenMetadata -> BackendModule -> Ident -> NeutralExpr -> Maybe Folder
recognizeFolder mbMetadata mod name value = do
  signature <- arrow <$> annotation value
  shape <- case signature.args, signature.result of
    [ Func [ Int, Int ] Int, Int, ty ], Int -> listShape mbMetadata mod ty
    _, _ -> Nothing
  let lambda = abstractions value
  args <- case lambda.args of
    [ _, acc, input ] -> Just { acc, input }
    _ -> Nothing
  branches <- listCases shape args.input lambda.body
  guard (isLocal args.acc branches.empty)
  let recur = application branches.cons
  guard (global mod.name recur.head == Just name)
  step <- case recur.args of
    [ _, next, tail ] | field shape args.input 1 tail -> Just next
    _ -> Nothing
  -- Only commutative/associative Int addition (`acc + delta(x)` or `delta(x) + acc`)
  -- is order-independent across list reversal. Noncommutative ops like `-` are rejected.
  deltaExpr <- case strip step of
    PrimOp (Op2 (OpIntNum OpAdd) l r)
      | isLocal args.acc l -> Just r
      | isLocal args.acc r -> Just l
    _ -> Nothing
  probe <- scalar (\expr -> if field shape args.input 0 expr then Just (integer 0) else Nothing) deltaExpr
  guard (probe.ty == Int)
  ignored <- Array.head recur.args
  guard (harmlessFunction ignored)
  pure { shape, name, accRef: args.acc, itemRef: args.input, stepExpr: deltaExpr, requiresIntAdd: true }

harmlessFunction :: NeutralExpr -> Boolean
harmlessFunction value = case strip value of
  Var (Qualified (Just owner) (Ident name)) -> unwrap owner == "Data.Semiring" && name == "intAdd"
  _ -> false

localLoop :: NeutralExpr -> Maybe Loop
localLoop value = case strip value of
  LetRec level bindings body -> do
    let entry = application body
    name <- case strip entry.head of
      Local (Just name) found | found == level -> Just name
      _ -> Nothing
    selected <- snd <$> Array.find (\(Tuple ident _) -> ident == name) (NEA.toArray bindings)
    signature <- arrow <$> annotation selected
    guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) bindings)
    let lambda = abstractions selected
    pure { level, name, args: lambda.args, body: lambda.body, initial: entry.args, signature }
  _ -> Nothing

selfCall :: Loop -> NeutralExpr -> Maybe (Array NeutralExpr)
selfCall loop value = do
  let call = application value
  guard (isLocal (Tuple (Just loop.name) loop.level) call.head)
  pure call.args

recognizeFilter :: Maybe CodegenMetadata -> BackendModule -> Ident -> NeutralExpr -> Maybe Filter
recognizeFilter mbMetadata mod name value = do
  signature <- arrow <$> annotation value
  ty <- single signature.args
  guard (ty == signature.result)
  shape <- listShape mbMetadata mod ty
  let lambda = abstractions value
  input <- single lambda.args
  loop <- localLoop lambda.body
  { filter: flt, initial } <- recognizeFilterLoop shape name loop
  guard (isLocal input initial)
  pure flt

recognizeFilterLoop :: Shape -> Ident -> Loop -> Maybe { filter :: Filter, initial :: NeutralExpr }
recognizeFilterLoop shape name loop = do
  guard (loop.signature.args == [ shape.ty, shape.ty ] && loop.signature.result == shape.ty)
  Tuple item acc <- two loop.args
  Tuple initial seed <- two loop.initial
  guard (emptyList shape seed)
  branches <- listCases shape item loop.body
  guard (isLocal acc branches.empty)
  branch <- case strip branches.cons of
    Branch cases no -> case NEA.toArray cases of
      [ Pair predicate yes ] -> Just { predicate, yes, no }
      _ -> Nothing
    _ -> Nothing
  Tuple yesTail yesAcc <- selfCall loop branch.yes >>= two
  Tuple noTail noAcc <- selfCall loop branch.no >>= two
  Tuple head tail <- consFields shape yesAcc
  guard (field shape item 1 yesTail && field shape item 1 noTail && isLocal acc noAcc)
  guard (field shape item 0 head && isLocal acc tail)
  predicate <- scalar (\expr -> if field shape item 0 expr then Just (integer 0) else Nothing) branch.predicate
  guard (predicate.ty == Boolean)
  pure { filter: { shape, name, item, predicate: branch.predicate }, initial }

recognizeMapper :: Maybe CodegenMetadata -> BackendModule -> Ident -> NeutralExpr -> Maybe Mapper
recognizeMapper mbMetadata mod name value = do
  signature <- arrow <$> annotation value
  ty <- single signature.args
  guard (ty == signature.result)
  shape <- listShape mbMetadata mod ty
  let lambda = abstractions value
  input <- single lambda.args
  loop <- localLoop lambda.body
  { mapper: mp, initial } <- recognizeMapperLoop shape name loop
  guard (isLocal input initial)
  pure mp

recognizeMapperLoop :: Shape -> Ident -> Loop -> Maybe { mapper :: Mapper, initial :: NeutralExpr }
recognizeMapperLoop shape name loop = do
  guard (loop.signature.args == [ shape.ty, shape.ty ] && loop.signature.result == shape.ty)
  Tuple item acc <- two loop.args
  Tuple initial seed <- two loop.initial
  guard (emptyList shape seed)
  branches <- listCases shape item loop.body
  guard (isLocal acc branches.empty)
  Tuple nextTail nextAcc <- selfCall loop branches.cons >>= two
  Tuple mappedHead tail <- consFields shape nextAcc
  guard (field shape item 1 nextTail && isLocal acc tail)
  probe <- scalar (\expr -> if field shape item 0 expr then Just (integer 0) else Nothing) mappedHead
  guard (probe.ty == Int)
  pure { mapper: { shape, name, item, transform: mappedHead }, initial }

-- | Pure total scalar expressions over Int/Boolean. No arbitrary calls,
-- | effects, callbacks, partial matches, division, or zero-divisor modulo.
scalar :: (NeutralExpr -> Maybe NeutralExpr) -> NeutralExpr -> Maybe Scalar
scalar replace value = case replace value of
  Just expr -> Just { ty: Int, expr }
  Nothing -> case strip value of
    Lit (LitInt _) -> Just { ty: Int, expr: typed Int (NeutralExpr (strip value)) }
    Lit (LitBoolean _) -> Just { ty: Boolean, expr: typed Boolean (NeutralExpr (strip value)) }
    PrimOp (Op1 OpBooleanNot child) -> do
      next <- scalar replace child
      guard (next.ty == Boolean)
      pure { ty: Boolean, expr: typed Boolean (NeutralExpr (PrimOp (Op1 OpBooleanNot next.expr))) }
    PrimOp (Op1 OpIntNegate child) -> do
      next <- scalar replace child
      guard (next.ty == Int)
      pure { ty: Int, expr: typed Int (NeutralExpr (PrimOp (Op1 OpIntNegate next.expr))) }
    PrimOp (Op2 op left right) -> do
      a <- scalar replace left
      b <- scalar replace right
      result <- case op of
        OpIntNum OpAdd | a.ty == Int && b.ty == Int -> Just Int
        OpIntNum OpSubtract | a.ty == Int && b.ty == Int -> Just Int
        OpIntNum OpMultiply | a.ty == Int && b.ty == Int -> Just Int
        OpIntBitAnd | a.ty == Int && b.ty == Int -> Just Int
        OpIntNum OpMod | a.ty == Int && b.ty == Int -> case strip right of
          Lit (LitInt divisor) | divisor /= 0 -> Just Int
          _ -> Nothing
        OpIntOrd _ | a.ty == Int && b.ty == Int -> Just Boolean
        OpBooleanAnd | a.ty == Boolean && b.ty == Boolean -> Just Boolean
        OpBooleanOr | a.ty == Boolean && b.ty == Boolean -> Just Boolean
        _ -> Nothing
      pure { ty: result, expr: typed result (NeutralExpr (PrimOp (Op2 op a.expr b.expr))) }
    _ -> Nothing

type FuseResult = { expr :: NeutralExpr, usedLevels :: Int }

fuse :: FusionCtx -> Set Ref -> Int -> NeutralExpr -> Maybe FuseResult
fuse ctx inScope base original =
  case fuseLocalPipeline ctx inScope base original of
    Just r -> Just r
    Nothing -> fuseStdListPipeline inScope base original

-- | Fuse a module-local `foldl (+) seed ([filter|map]* (rangeProducer ...))` pipeline.
fuseLocalPipeline :: FusionCtx -> Set Ref -> Int -> NeutralExpr -> Maybe FuseResult
fuseLocalPipeline ctx inScope base original = do
  let call = application original
  folder <- global ctx.current call.head >>= flip Map.lookup ctx.folders
  args <- case call.args of
    [ callback, seed, input ] | not folder.requiresIntAdd || harmlessFunction callback -> Just { seed, input }
    _ -> Nothing
  guard (isEvaluatedInt inScope args.seed)
  -- Peel zero or more local filter/map wrappers around the range producer loop.
  { producerExpr, stages } <- peelLocalStages ctx folder.shape Map.empty 0 args.input
  loop <- localLoop producerExpr
  guard (loop.signature.args == [ Int, folder.shape.ty ] && loop.signature.result == folder.shape.ty)
  Tuple counter acc <- two loop.args
  Tuple initial nil <- two loop.initial
  guard (emptyList folder.shape nil)
  guard (isEvaluatedInt inScope initial)
  branch <- case strip loop.body of
    Branch cases step -> case NEA.toArray cases of
      [ Pair condition result ] | isLocal acc result -> Just { condition, step }
      _ -> Nothing
    _ -> Nothing
  -- Recognize exit condition: `counter < bound`, `counter <= bound`, `counter == bound`
  -- (descending) or `counter > bound`, `counter >= bound`, `counter == bound` (ascending),
  -- where `bound` is either an Int literal or an in-scope Int local variable.
  { boundOp, boundExpr } <- recognizeProducerCond counter inScope branch.condition
  Tuple next constructed <- selfCall loop branch.step >>= two
  { isUp, stepAmt } <- recognizeCounterStep counter next
  guard (compatibleDirection isUp boundOp)
  Tuple headExpr tailExpr <- consFields folder.shape constructed
  guard (isLocal acc tailExpr)
  -- Verify produced element is a pure scalar expression in `counter` (typically `counter` or `a*counter+b`).
  let
    worker = Tuple (Just (Ident "listFold")) (Level base)
    count = Tuple (Just (Ident "remaining")) (Level (base + 1))
    total = Tuple (Just (Ident "total")) (Level (base + 2))
    countExpr = local Int count
    totalExpr = local Int total
    replaceCounter value = if isLocal counter value then Just countExpr else Nothing
  elemInit <- scalar replaceCounter headExpr
  guard (elemInit.ty == Int)
  -- Apply stages from innermost (producer output) to outermost (folder input).
  { elemExpr, predicateOpt } <- applyLocalStages elemInit.expr stages
  -- Substitute `elemExpr` into the folder's additive delta expression.
  folderDelta <- scalar (\e -> if field folder.shape folder.itemRef 0 e then Just elemExpr else Nothing) folder.stepExpr
  guard (folderDelta.ty == Int)
  -- Check whether `boundExpr` is an enclosing local (passed as 3rd loop-invariant param
  -- so AffineLoops/SCEV can recognize it cleanly) or a literal (keeps 2-param loop).
  let
    boundParamOpt = case strip boundExpr of
      Local _ _ -> Just (Tuple (Just (Ident "bound")) (Level (base + 3)))
      _ -> Nothing
    boundInLoop = case boundParamOpt of
      Just bRef -> local Int bRef
      Nothing -> boundExpr
    condExpr = typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd boundOp) countExpr boundInLoop)))
    stepOp = if isUp then OpAdd else OpSubtract
    nextCounter = typed Int (NeutralExpr (PrimOp (Op2 (OpIntNum stepOp) countExpr (integer stepAmt))))
    added = typed Int (NeutralExpr (PrimOp (Op2 (OpIntNum OpAdd) totalExpr folderDelta.expr)))
    selected = case predicateOpt of
      Just predExpr -> typed Int (NeutralExpr (Branch (NEA.singleton (Pair predExpr added)) totalExpr))
      Nothing -> added
  case boundParamOpt of
    Nothing ->
      let
        workerType = Func [ Int, Int ] Int
        recur = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' nextCounter [ selected ])))
        body = typed Int (NeutralExpr (Branch (NEA.singleton (Pair condExpr totalExpr)) recur))
        function = typed workerType (NeutralExpr (Abs (NEA.cons' count [ total ]) body))
        entry = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' initial [ args.seed ])))
      in pure { expr: typed Int (NeutralExpr (LetRec (Level base) (NEA.singleton (Tuple (Ident "listFold") function)) entry)), usedLevels: 3 }
    Just bRef ->
      let
        workerType = Func [ Int, Int, Int ] Int
        recur = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' nextCounter [ selected, boundInLoop ])))
        body = typed Int (NeutralExpr (Branch (NEA.singleton (Pair condExpr totalExpr)) recur))
        function = typed workerType (NeutralExpr (Abs (NEA.cons' count [ total, bRef ]) body))
        entry = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' initial [ args.seed, boundExpr ])))
      in pure { expr: typed Int (NeutralExpr (LetRec (Level base) (NEA.singleton (Tuple (Ident "listFold") function)) entry)), usedLevels: 4 }

data LocalStage
  = LocalFilter Filter
  | LocalMap Mapper

type LetRecBindings = Map.Map Ref { level :: Level, bindings :: NEA.NonEmptyArray (Tuple Ident NeutralExpr), def :: NeutralExpr }

collectLetRecs :: LetRecBindings -> NeutralExpr -> { letRecs :: LetRecBindings, body :: NeutralExpr }
collectLetRecs acc expr = case strip expr of
  LetRec level bindings body
    | all (not <<< Array.null <<< _.args <<< abstractions <<< snd) bindings ->
        let
          next = foldl
            (\m (Tuple ident def) -> Map.insert (Tuple (Just ident) level) { level, bindings, def } m)
            acc
            (NEA.toArray bindings)
        in
          collectLetRecs next body
  _ -> { letRecs: acc, body: expr }

loopFromLetRec :: Ident -> { level :: Level, bindings :: NEA.NonEmptyArray (Tuple Ident NeutralExpr), def :: NeutralExpr } -> Array NeutralExpr -> Maybe Loop
loopFromLetRec name info entryArgs = do
  signature <- arrow <$> annotation info.def
  let lambda = abstractions info.def
  pure { level: info.level, name, args: lambda.args, body: lambda.body, initial: entryArgs, signature }

peelLocalStages :: FusionCtx -> Shape -> LetRecBindings -> Int -> NeutralExpr -> Maybe { producerExpr :: NeutralExpr, stages :: Array LocalStage }
peelLocalStages ctx shape outerLetRecs depth expr = do
  guard (depth <= 4)
  let
    { letRecs, body } = collectLetRecs outerLetRecs expr
    app = application body
  case global ctx.current app.head of
    Just name -> case Map.lookup name ctx.filters of
      Just flt | flt.shape.ty == shape.ty -> do
        inner <- single app.args
        rest <- peelLocalStages ctx shape letRecs (depth + 1) inner
        pure (rest { stages = Array.snoc rest.stages (LocalFilter flt) })
      _ -> case Map.lookup name ctx.mappers of
        Just mp | mp.shape.ty == shape.ty -> do
          inner <- single app.args
          rest <- peelLocalStages ctx shape letRecs (depth + 1) inner
          pure (rest { stages = Array.snoc rest.stages (LocalMap mp) })
        _ -> Just { producerExpr: expr, stages: [] }
    Nothing -> case strip app.head of
      Local (Just name) level ->
        let
          ref = Tuple (Just name) level
        in
          case Map.lookup ref letRecs of
            Just info ->
              let
                remaining = Map.delete ref letRecs
              in
                case loopFromLetRec name info app.args >>= recognizeFilterLoop shape name of
                  Just { filter: flt, initial } -> do
                    rest <- peelLocalStages ctx shape remaining (depth + 1) initial
                    pure (rest { stages = Array.snoc rest.stages (LocalFilter flt) })
                  Nothing -> case loopFromLetRec name info app.args >>= recognizeMapperLoop shape name of
                    Just { mapper: mp, initial } -> do
                      rest <- peelLocalStages ctx shape remaining (depth + 1) initial
                      pure (rest { stages = Array.snoc rest.stages (LocalMap mp) })
                    Nothing ->
                      Just { producerExpr: NeutralExpr (LetRec info.level info.bindings body), stages: [] }
            Nothing -> Just { producerExpr: expr, stages: [] }
      _ -> Just { producerExpr: expr, stages: [] }

applyLocalStages :: NeutralExpr -> Array LocalStage -> Maybe { elemExpr :: NeutralExpr, predicateOpt :: Maybe NeutralExpr }
applyLocalStages initialElem stages =
  foldl step (Just { elemExpr: initialElem, predicateOpt: Nothing }) stages
  where
  step acc stage = do
    st <- acc
    case stage of
      LocalFilter flt -> do
        pred <- scalar (\e -> if field flt.shape flt.item 0 e then Just st.elemExpr else Nothing) flt.predicate
        guard (pred.ty == Boolean)
        let combined = case st.predicateOpt of
              Nothing -> Just pred.expr
              Just prev -> Just (typed Boolean (NeutralExpr (PrimOp (Op2 OpBooleanAnd prev pred.expr))))
        pure (st { predicateOpt = combined })
      LocalMap mp -> do
        mapped <- scalar (\e -> if field mp.shape mp.item 0 e then Just st.elemExpr else Nothing) mp.transform
        guard (mapped.ty == Int)
        pure (st { elemExpr = mapped.expr })

-- | Fuse standard library `Data.List` / `Data.List.Types` pipelines:
-- | `foldl f seed ([filter|map]* (Data.List.range start end))`
-- | where `f` is `intAdd` or a pure additive lambda `\acc x -> acc + expr(x)`,
-- | `start`/`end`/`seed` are evaluated Ints, and every `filter`/`map` lambda
-- | is pure closed scalar.
fuseStdListPipeline :: Set Ref -> Int -> NeutralExpr -> Maybe FuseResult
fuseStdListPipeline inScope base original = do
  let call = application original
  { callback, seed, source } <- recognizeStdFoldl call
  guard (isEvaluatedInt inScope seed)
  { startExpr, endExpr, stages } <- peelStdStages 0 source
  guard (isEvaluatedInt inScope startExpr && isEvaluatedInt inScope endExpr)
  -- Validate callback as `intAdd` or closed pure additive lambda `\acc x -> acc + expr(x)`.
  foldDeltaFn <- recognizeStdAddCallback callback
  let
    worker = Tuple (Just (Ident "listFold")) (Level base)
    count = Tuple (Just (Ident "remaining")) (Level (base + 1))
    total = Tuple (Just (Ident "total")) (Level (base + 2))
    bound = Tuple (Just (Ident "bound")) (Level (base + 3))
    countExpr = local Int count
    totalExpr = local Int total
    boundExpr = local Int bound
  { elemExpr, predicateOpt } <- applyStdStages countExpr stages
  deltaExpr <- foldDeltaFn elemExpr
  let
    condExpr = typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpLt) countExpr boundExpr)))
    nextCounter = typed Int (NeutralExpr (PrimOp (Op2 (OpIntNum OpSubtract) countExpr (integer 1))))
    added = typed Int (NeutralExpr (PrimOp (Op2 (OpIntNum OpAdd) totalExpr deltaExpr)))
    selected = case predicateOpt of
      Just predExpr -> typed Int (NeutralExpr (Branch (NEA.singleton (Pair predExpr added)) totalExpr))
      Nothing -> added
    workerType = Func [ Int, Int, Int ] Int
    recur = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' nextCounter [ selected, boundExpr ])))
    body = typed Int (NeutralExpr (Branch (NEA.singleton (Pair condExpr totalExpr)) recur))
    function = typed workerType (NeutralExpr (Abs (NEA.cons' count [ total, bound ]) body))
    -- `Data.List.range start end` is inclusive in both directions; since addition
    -- is commutative & associative mod 2^32 and predicates/maps are pure, visit
    -- `[min(start,end)..max(start,end)]` downwards from `hi` to `lo`.
    cmp = typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpLte) startExpr endExpr)))
    loExpr = typed Int (NeutralExpr (Branch (NEA.singleton (Pair cmp startExpr)) endExpr))
    hiExpr = typed Int (NeutralExpr (Branch (NEA.singleton (Pair cmp endExpr)) startExpr))
    entry = typed Int (NeutralExpr (App (local workerType worker) (NEA.cons' hiExpr [ seed, loExpr ])))
  pure { expr: typed Int (NeutralExpr (LetRec (Level base) (NEA.singleton (Tuple (Ident "listFold") function)) entry)), usedLevels: 4 }

data StdStage
  = StdFilter Ref NeutralExpr
  | StdMap Ref NeutralExpr

recognizeStdFoldl :: { head :: NeutralExpr, args :: Array NeutralExpr } -> Maybe { callback :: NeutralExpr, seed :: NeutralExpr, source :: NeutralExpr }
recognizeStdFoldl { head, args } =
  case strip head of
    Accessor dict (GetProp "foldl") | qualifiedVar "Data.List.Types" "foldableList" dict ->
      case args of
        [ callback, seed, source ] -> Just { callback, seed, source }
        _ -> Nothing
    _ ->
      if qualifiedVar "Data.List" "foldl" head || qualifiedVar "Data.List.Types" "foldl" head then
        case args of
          [ callback, seed, source ] -> Just { callback, seed, source }
          _ -> Nothing
      else if qualifiedVar "Data.Foldable" "foldl" head then
        case args of
          [ dict, callback, seed, source ] | qualifiedVar "Data.List.Types" "foldableList" dict ->
            Just { callback, seed, source }
          _ -> Nothing
      else Nothing

peelStdStages :: Int -> NeutralExpr -> Maybe { startExpr :: NeutralExpr, endExpr :: NeutralExpr, stages :: Array StdStage }
peelStdStages depth expr = do
  guard (depth <= 4)
  let app = application expr
  if qualifiedVar "Data.List" "range" app.head then
    case app.args of
      [ startExpr, endExpr ] -> Just { startExpr, endExpr, stages: [] }
      _ -> Nothing
  else if qualifiedVar "Data.List" "filter" app.head then
    case app.args of
      [ predFn, inner ] -> do
        { args: pArgs, body: pBody } <- pure (abstractions predFn)
        argRef <- single pArgs
        rest <- peelStdStages (depth + 1) inner
        pure (rest { stages = Array.snoc rest.stages (StdFilter argRef pBody) })
      _ -> Nothing
  else if qualifiedVar "Data.List" "map" app.head || qualifiedVar "Data.List.Types" "map" app.head || qualifiedVar "Data.List.Types" "listMap" app.head then
    case app.args of
      [ mapFn, inner ] -> do
        { args: mArgs, body: mBody } <- pure (abstractions mapFn)
        argRef <- single mArgs
        rest <- peelStdStages (depth + 1) inner
        pure (rest { stages = Array.snoc rest.stages (StdMap argRef mBody) })
      _ -> Nothing
  else Nothing

applyStdStages :: NeutralExpr -> Array StdStage -> Maybe { elemExpr :: NeutralExpr, predicateOpt :: Maybe NeutralExpr }
applyStdStages initialElem stages =
  foldl step (Just { elemExpr: initialElem, predicateOpt: Nothing }) stages
  where
  step acc stage = do
    st <- acc
    case stage of
      StdFilter argRef pBody -> do
        pred <- scalar (\e -> if isLocal argRef e then Just st.elemExpr else Nothing) pBody
        guard (pred.ty == Boolean)
        let combined = case st.predicateOpt of
              Nothing -> Just pred.expr
              Just prev -> Just (typed Boolean (NeutralExpr (PrimOp (Op2 OpBooleanAnd prev pred.expr))))
        pure (st { predicateOpt = combined })
      StdMap argRef mBody -> do
        mapped <- scalar (\e -> if isLocal argRef e then Just st.elemExpr else Nothing) mBody
        guard (mapped.ty == Int)
        pure (st { elemExpr = mapped.expr })

recognizeStdAddCallback :: NeutralExpr -> Maybe (NeutralExpr -> Maybe NeutralExpr)
recognizeStdAddCallback callback
  | harmlessFunction callback = Just Just
  | otherwise = do
      let lam = abstractions callback
      Tuple accRef itemRef <- two lam.args
      deltaBody <- case strip lam.body of
        PrimOp (Op2 (OpIntNum OpAdd) l r)
          | isLocal accRef l -> Just r
          | isLocal accRef r -> Just l
        _ -> Nothing
      probe <- scalar (\e -> if isLocal itemRef e then Just (integer 0) else Nothing) deltaBody
      guard (probe.ty == Int)
      pure (\elemExpr -> map _.expr (scalar (\e -> if isLocal itemRef e then Just elemExpr else Nothing) deltaBody))

isEvaluatedInt :: Set Ref -> NeutralExpr -> Boolean
isEvaluatedInt inScope expr = case strip expr of
  Lit (LitInt _) -> true
  Local ident level ->
    annotation expr == Just Int && (Set.isEmpty inScope || Set.member (Tuple ident level) inScope)
  _ -> false

recognizeProducerCond :: Ref -> Set Ref -> NeutralExpr -> Maybe { boundOp :: BackendOperatorOrd, boundExpr :: NeutralExpr }
recognizeProducerCond counter inScope expr = case strip expr of
  PrimOp (Op2 (OpIntOrd op) left right) ->
    let
      admitBound e = case strip e of
        Lit (LitInt _) -> Just e
        Local ident level | annotation e == Just Int && Set.member (Tuple ident level) inScope -> Just e
        _ -> Nothing
      flipOp = case _ of
        OpLt -> OpGt
        OpLte -> OpGte
        OpGt -> OpLt
        OpGte -> OpLte
        OpEq -> OpEq
        OpNotEq -> OpNotEq
    in if isLocal counter left then
      (\b -> { boundOp: op, boundExpr: b }) <$> admitBound right
    else if isLocal counter right then
      (\b -> { boundOp: flipOp op, boundExpr: b }) <$> admitBound left
    else Nothing
  _ -> Nothing

recognizeCounterStep :: Ref -> NeutralExpr -> Maybe { isUp :: Boolean, stepAmt :: Int }
recognizeCounterStep counter expr = case strip expr of
  PrimOp (Op2 (OpIntNum OpSubtract) left right)
    | isLocal counter left -> do
        s <- intLiteral right
        guard (s >= 1 && s <= top)
        pure { isUp: false, stepAmt: s }
  PrimOp (Op2 (OpIntNum OpAdd) left right)
    | isLocal counter left -> do
        s <- intLiteral right
        guard (s >= 1 && s <= top)
        pure { isUp: true, stepAmt: s }
    | isLocal counter right -> do
        s <- intLiteral left
        guard (s >= 1 && s <= top)
        pure { isUp: true, stepAmt: s }
  _ -> Nothing

compatibleDirection :: Boolean -> BackendOperatorOrd -> Boolean
compatibleDirection isUp op =
  if isUp then op == OpGt || op == OpGte || op == OpEq
  else op == OpLt || op == OpLte || op == OpEq

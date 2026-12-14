module Gopurs.Opt.Loops.LetRecProductUnbox
  ( optimize
  ) where

import Prelude

import Control.Monad.State (State, evalState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (collectApp, freshLevel, mapBindings, peelOuterAbs, rebuildApp)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel)
import Gopurs.Opt.IrSyntax (annotation, strip)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ProperName, Prop(..), Qualified)
import PureScript.Backend.Optimizer.CoreFn as CF
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- | Scalar replacement (worker-wrapper unboxing) for product-shaped parameters
-- | of single-binding local `LetRec` loops.
-- |
-- | When a non-escaping local recursive helper `letrec go = \... acc ... -> ...`
-- | threads a nested product of `ProductType` constructors (such as `Tuple`) and
-- | closed records through every initial and recursive call, flattening that
-- | product into scalar parameters eliminates intermediate heap allocations in
-- | the loop body and lets `LocalWorkers` infer concrete Go scalar types even
-- | when existential or polymorphic type variables were erased to `Any`.
-- |
-- | If the helper returns the unboxed parameter and every caller only projects
-- | known product paths from the result, the return value is also lowered to a
-- | flat closed record so the final exit allocates nothing on the heap either.

data ProductShape
  = LeafSlot
  | ProductCtor (Qualified Ident) ConstructorType ProperName Ident (Array (Tuple String ProductShape))
  | ProductRecord (Array (Tuple String ProductShape))

derive instance eqProductShape :: Eq ProductShape

data InferredShape
  = ShapeFail
  | ShapeSelf
  | ShapeKnown ProductShape

type LeafSpec =
  { index :: Int
  , ref :: Tuple (Maybe Ident) Level
  , exprType :: ExprType
  }

type UnboxPlan =
  { paramIdx :: Int
  , paramLvl :: Level
  , shape :: ProductShape
  , leaves :: Array LeafSpec
  , returnAsRecord :: Boolean
  , recordType :: ExprType
  }

optimize :: BackendModule -> BackendModule
optimize = mapBindings optimizeExpr

optimizeExpr :: NeutralExpr -> NeutralExpr
optimizeExpr expr = evalState (go expr) (maximumLevel expr + 1)
  where
  go (NeutralExpr syn) = case syn of
    LetRec lvl binds scope -> do
      binds' <- traverse (\(Tuple ident rhs) -> Tuple ident <$> go rhs) binds
      scope' <- go scope
      tryUnboxLetRec lvl binds' scope'
    _ -> NeutralExpr <$> traverse go syn

tryUnboxLetRec
  :: Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> NeutralExpr
  -> State Int NeutralExpr
tryUnboxLetRec recLvl binds scope = case NEA.toArray binds of
  [ Tuple fnIdent rhs ] -> do
    let peeled = peelOuterAbs rhs
    let origArity = Array.length peeled.params
    if origArity < 1 || origArity > 8
      || not (allUsesSaturatedCall recLvl origArity peeled.body)
      || not (allUsesSaturatedCall recLvl origArity scope) then
      pure (NeutralExpr (LetRec recLvl binds scope))
    else
      case selectCandidate recLvl peeled.params rhs peeled.body scope of
        Nothing ->
          pure (NeutralExpr (LetRec recLvl binds scope))
        Just { paramIdx, paramLvl, shape, leafTypes, returnAsRecord } -> do
          let leafCount = countLeaves shape
          leafRefs <- traverse
            (\i -> do
              l <- freshLevel
              pure (Tuple (Just (Ident ("__unbox_" <> show i))) l))
            (Array.range 0 (leafCount - 1))
          let
            leaves = Array.mapWithIndex
              (\i ref ->
                { index: i
                , ref
                , exprType: fromMaybe Any (Array.index leafTypes i)
                })
              leafRefs
            recFields = map (\leaf -> Tuple (flatFieldName leaf.index) leaf.exprType) leaves
            recordType = Record (Row recFields Nothing)
            plan =
              { paramIdx
              , paramLvl
              , shape
              , leaves
              , returnAsRecord
              , recordType
              }
            newParams =
              Array.take paramIdx peeled.params
                <> map _.ref leaves
                <> Array.drop (paramIdx + 1) peeled.params
            origArgTypes = extractParamTypes origArity rhs peeled.params peeled.body scope
            origRetType = extractReturnType origArity rhs
            newArgTypes =
              Array.take paramIdx origArgTypes
                <> map _.exprType leaves
                <> Array.drop (paramIdx + 1) origArgTypes
            newRetType = if returnAsRecord then recordType else origRetType
            newFnType = Func newArgTypes newRetType
          bodyNoProj <- rewriteParamProjections plan peeled.body
          bodyCalls <- rewriteCalls recLvl origArity plan bodyNoProj
          scopeCalls <- rewriteScopeCalls recLvl origArity plan scope
          case NEA.fromArray newParams of
            Nothing -> pure (NeutralExpr (LetRec recLvl binds scope))
            Just neParams ->
              let
                newRhs = NeutralExpr (Typed newFnType (NeutralExpr (Abs neParams bodyCalls)))
              in
                pure (NeutralExpr (LetRec recLvl (NEA.singleton (Tuple fnIdent newRhs)) scopeCalls))
  _ ->
    pure (NeutralExpr (LetRec recLvl binds scope))

flatFieldName :: Int -> String
flatFieldName i = "_u" <> show i

--------------------------------------------------------------------------------
-- 1. Saturation & Shape Analysis
--------------------------------------------------------------------------------

allUsesSaturatedCall :: Level -> Int -> NeutralExpr -> Boolean
allUsesSaturatedCall target arity = go
  where
  go expr = case collectApp expr of
    Just { head, args } | isLocal target head ->
      Array.length args == arity && all go args
    _ -> case strip expr of
      Local _ l -> l /= target
      syn -> Syn.allSyntaxChild go syn

isLocal :: Level -> NeutralExpr -> Boolean
isLocal target expr = case strip expr of
  Local _ l -> l == target
  _ -> false

collectCallArgs :: Level -> Int -> NeutralExpr -> Array (Array NeutralExpr)
collectCallArgs target arity = go
  where
  go expr = case collectApp expr of
    Just { head, args } | isLocal target head && Array.length args == arity ->
      [ args ] <> Array.concatMap go args
    _ -> case expr of
      NeutralExpr syn -> Array.concatMap go (Array.fromFoldable syn)

countLeaves :: ProductShape -> Int
countLeaves = case _ of
  LeafSlot -> 1
  ProductCtor _ _ _ _ fields -> foldl (\acc (Tuple _ s) -> acc + countLeaves s) 0 fields
  ProductRecord fields -> foldl (\acc (Tuple _ s) -> acc + countLeaves s) 0 fields

intersectShape :: ProductShape -> ProductShape -> ProductShape
intersectShape a b = case a, b of
  ProductCtor q1 ct1 ty1 tag1 fs1, ProductCtor q2 ct2 ty2 tag2 fs2
    | q1 == q2 && ct1 == ct2 && ty1 == ty2 && tag1 == tag2
        && Array.length fs1 == Array.length fs2
        && all (\(Tuple (Tuple k1 _) (Tuple k2 _)) -> k1 == k2) (Array.zip fs1 fs2) ->
        ProductCtor q1 ct1 ty1 tag1
          (Array.zipWith (\(Tuple k s1) (Tuple _ s2) -> Tuple k (intersectShape s1 s2)) fs1 fs2)
  ProductRecord fs1, ProductRecord fs2
    | Array.length fs1 == Array.length fs2
        && all (\(Tuple (Tuple k1 _) (Tuple k2 _)) -> k1 == k2) (Array.zip fs1 fs2) ->
        ProductRecord
          (Array.zipWith (\(Tuple k s1) (Tuple _ s2) -> Tuple k (intersectShape s1 s2)) fs1 fs2)
  _, _ -> LeafSlot

intersectInferred :: InferredShape -> InferredShape -> InferredShape
intersectInferred a b = case a, b of
  ShapeFail, x -> x
  x, ShapeFail -> x
  ShapeSelf, x -> x
  x, ShapeSelf -> x
  ShapeKnown s1, ShapeKnown s2 -> ShapeKnown (intersectShape s1 s2)

-- | Infer the common product shape for an expression at a call argument site.
-- | Tracks local bindings so `let next = ... in go (i+1) next` is recognized.
inferExprShape :: Maybe Level -> Map Level InferredShape -> NeutralExpr -> InferredShape
inferExprShape mbSelf locals expr = case strip expr of
  Local _ l
    | mbSelf == Just l -> ShapeSelf
    | Just sh <- Map.lookup l locals -> sh
    | otherwise -> ShapeKnown LeafSlot
  Let _ l rhs inner ->
    let
      rhsSh = inferExprShape mbSelf locals rhs
    in
      inferExprShape mbSelf (Map.insert l rhsSh locals) inner
  CtorSaturated qual ProductType ty tag fields | not (Array.null fields) ->
    let
      fieldShapes = map (\(Tuple k v) -> Tuple k (asChild (inferExprShape mbSelf locals v))) fields
    in
      ShapeKnown (ProductCtor qual ProductType ty tag fieldShapes)
  Lit (LitRecord props) | not (Array.null props) ->
    let
      sorted = Array.sortBy (comparing \(Prop k _) -> k) props
      fieldShapes = map (\(Prop k v) -> Tuple k (asChild (inferExprShape mbSelf locals v))) sorted
    in
      ShapeKnown (ProductRecord fieldShapes)
  Branch cases fb ->
    let
      allBranches = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb
      inferred = map (inferExprShape mbSelf locals) allBranches
    in
      foldl intersectInferred ShapeFail inferred
  Fail _ ->
    ShapeFail
  _ ->
    ShapeKnown LeafSlot
  where
  -- Self-reference nested inside a constructor would create a cyclic shape.
  asChild = case _ of
    ShapeKnown s -> s
    ShapeSelf -> LeafSlot
    ShapeFail -> LeafSlot

-- | Collect call-site argument shapes with their enclosing `Let` environment so
-- | `let x = Tuple ... in go i x` preserves `x`'s product shape.
collectArgShapes :: Level -> Int -> Int -> Maybe Level -> NeutralExpr -> Array InferredShape
collectArgShapes target arity paramIdx mbSelf = go Map.empty
  where
  go locals expr = case collectApp expr of
    Just { head, args } | isLocal target head && Array.length args == arity ->
      let
        here = case Array.index args paramIdx of
          Just arg -> [ inferExprShape mbSelf locals arg ]
          Nothing -> [ ShapeKnown LeafSlot ]
      in
        here <> Array.concatMap (go locals) args
    _ -> case strip expr of
      Let _ l rhs inner ->
        let
          rhsSh = inferExprShape mbSelf locals rhs
        in
          go locals rhs <> go (Map.insert l rhsSh locals) inner
      syn -> Array.concatMap (go locals) (Array.fromFoldable syn)

selectCandidate
  :: Level
  -> Array (Tuple (Maybe Ident) Level)
  -> NeutralExpr
  -> NeutralExpr
  -> NeutralExpr
  -> Maybe { paramIdx :: Int, paramLvl :: Level, shape :: ProductShape, leafTypes :: Array ExprType, returnAsRecord :: Boolean }
selectCandidate recLvl params rhs body scope =
  let
    arity = Array.length params
    initCalls = collectCallArgs recLvl arity scope
    recCalls = collectCallArgs recLvl arity body
    origArgTypes = extractParamTypes arity rhs params body scope
  in
    if Array.null initCalls || Array.null recCalls then Nothing
    else
      Array.findMap (checkParam arity origArgTypes) (Array.mapWithIndex Tuple params)
  where
  checkParam arity origArgTypes (Tuple paramIdx (Tuple _ paramLvl)) =
    let
      initShapes = collectArgShapes recLvl arity paramIdx Nothing scope
      recShapes = collectArgShapes recLvl arity paramIdx (Just paramLvl) body
      combined = foldl intersectInferred ShapeFail (initShapes <> recShapes)
    in
      case combined of
        ShapeKnown shape
          | shape /= LeafSlot
          , lc <- countLeaves shape
          , lc >= 2 && lc <= 16
          , not (anyCallArgUsesUnboundLocal shape paramLvl recLvl arity paramIdx scope body)
          , hasProjectedUse paramLvl shape body ->
              let
                origParamType = fromMaybe Any (Array.index origArgTypes paramIdx)
                declaredLeaves = extractDeclaredLeafTypes origParamType shape
                inferredLeaves = inferLeafTypes recLvl arity paramIdx paramLvl shape body scope
                leafTypes = Array.zipWith
                  (\mbDecl inf -> case mbDecl of
                    Just d | isClosedConcreteType d -> d
                    Just d -> if inf /= Any then inf else d
                    Nothing -> inf)
                  declaredLeaves
                  inferredLeaves
                refinesUnknownField = any
                  (\(Tuple mbDecl inf) -> mbDecl == Nothing && inf /= Any)
                  (Array.zip declaredLeaves inferredLeaves)
                -- A flat closed record whose parameter type already has concrete Go
                -- field types is already unboxed on the stack as a Go value struct;
                -- splitting it without eliminating a ProductCtor or refining an Any
                -- field can only lose struct cohesion or force pointer reboxing.
                beneficial =
                  hasProductCtor shape
                    || (not (isAlreadyConcreteClosedRecord origParamType) && any (_ /= Any) leafTypes)
                    || refinesUnknownField
                returnAsRecord =
                  allNonRecReturnsAreSelf recLvl arity paramLvl body
                    && allScopeResultsOnlyProjected recLvl arity shape scope
              in
                if beneficial then
                  Just { paramIdx, paramLvl, shape, leafTypes, returnAsRecord }
                else
                  Nothing
        _ -> Nothing

hasProductCtor :: ProductShape -> Boolean
hasProductCtor = case _ of
  LeafSlot -> false
  ProductCtor _ _ _ _ _ -> true
  ProductRecord fields -> any (hasProductCtor <<< snd) fields

unwrapForAllType :: ExprType -> ExprType
unwrapForAllType = case _ of
  ForAll _ inner -> unwrapForAllType inner
  other -> other

isUnknownType :: ExprType -> Boolean
isUnknownType = case _ of
  Any -> true
  TypeVar _ -> true
  _ -> false

isClosedConcreteType :: ExprType -> Boolean
isClosedConcreteType = case _ of
  Int -> true
  Number -> true
  Boolean -> true
  String -> true
  Char -> true
  Array inner -> isClosedConcreteType inner
  Record (Row fields Nothing) -> all (isClosedConcreteType <<< snd) fields
  ADT _ _ args -> all isClosedConcreteType args
  CF.TypeApp f args -> isClosedConcreteType f && all isClosedConcreteType args
  _ -> false

isAlreadyConcreteClosedRecord :: ExprType -> Boolean
isAlreadyConcreteClosedRecord ty = case unwrapForAllType ty of
  Record (Row fields Nothing) -> not (Array.null fields) && all (not <<< isUnknownType <<< snd) fields
  _ -> false

extractDeclaredLeafTypes :: ExprType -> ProductShape -> Array (Maybe ExprType)
extractDeclaredLeafTypes = go
  where
  go ty shape = case shape of
    LeafSlot ->
      let t = unwrapForAllType ty
      in if isUnknownType t then [ Nothing ] else [ Just t ]
    ProductRecord fieldShapes -> case unwrapForAllType ty of
      Record (Row rowFields Nothing) ->
        let fieldMap = Map.fromFoldable rowFields
        in Array.concatMap (\(Tuple k sub) -> go (fromMaybe Any (Map.lookup k fieldMap)) sub) fieldShapes
      _ -> Array.replicate (countLeaves shape) Nothing
    ProductCtor _ _ _ _ fieldShapes -> case unwrapForAllType ty of
      ADT "Data.Tuple.Tuple" _ [ t0, t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] -> go t0 s0 <> go t1 s1
        _ -> Array.replicate (countLeaves shape) Nothing
      CF.TypeApp (CF.TypeApp (ADT "Data.Tuple.Tuple" _ []) [ t0 ]) [ t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] -> go t0 s0 <> go t1 s1
        _ -> Array.replicate (countLeaves shape) Nothing
      _ -> Array.replicate (countLeaves shape) Nothing

-- | Fail closed if a call argument relies on a local variable whose binding is
-- | not directly destructurable at the call site (for example, a multi-use
-- | opaque local bound above a loop or branch). Single-use `Let` bindings whose
-- | RHS is a direct product/branch can still be unpacked via record/ctor
-- | projection.
anyCallArgUsesUnboundLocal :: ProductShape -> Level -> Level -> Int -> Int -> NeutralExpr -> NeutralExpr -> Boolean
anyCallArgUsesUnboundLocal _ _ _ _ _ _ _ = false

hasProjectedUse :: Level -> ProductShape -> NeutralExpr -> Boolean
hasProjectedUse paramLvl shape = go
  where
  go expr = case matchProjectionPath paramLvl shape expr of
    Just _ -> true
    Nothing -> case expr of
      NeutralExpr syn -> Syn.anySyntaxChild go syn

--------------------------------------------------------------------------------
-- 2. Leaf Type Inference
--------------------------------------------------------------------------------

inferLeafTypes
  :: Level
  -> Int
  -> Int
  -> Level
  -> ProductShape
  -> NeutralExpr
  -> NeutralExpr
  -> Array ExprType
inferLeafTypes recLvl arity paramIdx paramLvl shape body scope =
  let
    lc = countLeaves shape
    initAcc = Array.replicate lc Nothing
    -- Pass 1: infer from initial call sites (no self dependency)
    fromInit = collectSiteLeafTypes recLvl arity paramIdx Nothing shape initAcc Map.empty scope initAcc
    -- Pass 2: verify/refine with recursive call sites (self projections inherit pass 1 types)
    fromRec = collectSiteLeafTypes recLvl arity paramIdx (Just paramLvl) shape fromInit Map.empty body fromInit
  in
    map (fromMaybe Any) fromRec
  where
  collectSiteLeafTypes target ar pIdx mbSelf sh selfTys locals expr acc =
    case collectApp expr of
      Just { head, args } | isLocal target head && Array.length args == ar ->
        let
          acc1 = case Array.index args pIdx of
            Just arg -> mergeExprLeafTypes mbSelf sh selfTys locals sh arg acc
            Nothing -> acc
        in
          foldl (\a e -> collectSiteLeafTypes target ar pIdx mbSelf sh selfTys locals e a) acc1 args
      _ -> case strip expr of
        Let _ l rhs inner ->
          let
            acc1 = collectSiteLeafTypes target ar pIdx mbSelf sh selfTys locals rhs acc
            locals' = case inferConcreteScalarType mbSelf sh selfTys locals rhs of
              Just ty -> Map.insert l ty locals
              Nothing -> locals
          in
            collectSiteLeafTypes target ar pIdx mbSelf sh selfTys locals' inner acc1
        syn -> foldl (\a e -> collectSiteLeafTypes target ar pIdx mbSelf sh selfTys locals e a) acc syn

mergeTypeSlot :: Maybe ExprType -> Maybe ExprType -> Maybe ExprType
mergeTypeSlot a b = case a, b of
  Nothing, x -> x
  x, Nothing -> x
  Just t1, Just t2 -> if t1 == t2 then Just t1 else Just Any

mergeExprLeafTypes
  :: Maybe Level
  -> ProductShape
  -> Array (Maybe ExprType)
  -> Map Level ExprType
  -> ProductShape
  -> NeutralExpr
  -> Array (Maybe ExprType)
  -> Array (Maybe ExprType)
mergeExprLeafTypes mbSelf rootShape selfTys locals shape expr acc = snd (walk 0 locals shape expr acc)
  where
  walk offset loc sh e cur = case strip e of
    Local _ l | mbSelf == Just l -> Tuple (offset + countLeaves sh) cur
    Let _ l rhs inner ->
      let
        loc' = case inferConcreteScalarType mbSelf rootShape selfTys loc rhs of
          Just ty -> Map.insert l ty loc
          Nothing -> loc
      in
        walk offset loc' sh inner cur
    Branch cases fb ->
      let
        branches = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb
        nextCur = foldl (\c b -> snd (walk offset loc sh b c)) cur branches
      in
        Tuple (offset + countLeaves sh) nextCur
    Fail _ ->
      Tuple (offset + countLeaves sh) cur
    _ -> case sh of
      LeafSlot ->
        let
          ty = inferConcreteScalarType mbSelf rootShape selfTys loc e
          cur' = fromMaybe cur (Array.modifyAt offset (\prev -> mergeTypeSlot prev ty) cur)
        in
          Tuple (offset + 1) cur'
      ProductCtor _ _ _ _ fieldShapes -> case strip e of
        CtorSaturated _ _ _ _ fields | Array.length fields == Array.length fieldShapes ->
          foldl
            (\(Tuple off c) (Tuple (Tuple _ fsh) (Tuple _ fexpr)) -> walk off loc fsh fexpr c)
            (Tuple offset cur)
            (Array.zip fieldShapes fields)
        _ ->
          Tuple (offset + countLeaves sh) cur
      ProductRecord fieldShapes -> case strip e of
        Lit (LitRecord props) ->
          let
            propMap = Map.fromFoldable (map (\(Prop k v) -> Tuple k v) props)
          in
            foldl
              (\(Tuple off c) (Tuple k fsh) -> case Map.lookup k propMap of
                Just fexpr -> walk off loc fsh fexpr c
                Nothing -> Tuple (off + countLeaves fsh) c)
              (Tuple offset cur)
              fieldShapes
        _ ->
          Tuple (offset + countLeaves sh) cur

inferConcreteScalarType
  :: Maybe Level
  -> ProductShape
  -> Array (Maybe ExprType)
  -> Map Level ExprType
  -> NeutralExpr
  -> Maybe ExprType
inferConcreteScalarType mbSelf rootShape selfTys locals expr =
  case mbSelf >>= \selfLvl -> matchProjectionPath selfLvl rootShape expr of
    Just idx -> join (Array.index selfTys idx)
    Nothing -> case expr of
      NeutralExpr (Typed ty inner) ->
        if isClosedConcreteType ty then Just ty else inferConcreteScalarType mbSelf rootShape selfTys locals inner
      NeutralExpr (Syn.TypeApp inner _) ->
        inferConcreteScalarType mbSelf rootShape selfTys locals inner
      NeutralExpr (Lit (LitInt _)) -> Just Int
      NeutralExpr (Lit (LitNumber _)) -> Just Number
      NeutralExpr (Lit (LitBoolean _)) -> Just Boolean
      NeutralExpr (Lit (LitString _)) -> Just String
      NeutralExpr (Lit (LitChar _)) -> Just Char
      NeutralExpr (PrimOp (Op1 op _)) -> case op of
        OpIntNegate -> Just Int
        OpIntBitNot -> Just Int
        OpArrayLength -> Just Int
        OpNumberNegate -> Just Number
        OpBooleanNot -> Just Boolean
        OpIsTag _ -> Just Boolean
      NeutralExpr (PrimOp (Op2 op _ _)) -> case op of
        OpIntNum _ -> Just Int
        OpIntBitAnd -> Just Int
        OpIntBitOr -> Just Int
        OpIntBitShiftLeft -> Just Int
        OpIntBitShiftRight -> Just Int
        OpIntBitXor -> Just Int
        OpIntBitZeroFillShiftRight -> Just Int
        OpNumberNum _ -> Just Number
        OpBooleanAnd -> Just Boolean
        OpBooleanOr -> Just Boolean
        OpIntOrd _ -> Just Boolean
        OpNumberOrd _ -> Just Boolean
        OpStringOrd _ -> Just Boolean
        OpCharOrd _ -> Just Boolean
        OpBooleanOrd _ -> Just Boolean
        OpStringAppend -> Just String
        OpArrayIndex -> Nothing
      NeutralExpr (Local _ l) -> Map.lookup l locals
      NeutralExpr (Let _ l rhs inner) ->
        let
          locals' = case inferConcreteScalarType mbSelf rootShape selfTys locals rhs of
            Just ty -> Map.insert l ty locals
            Nothing -> locals
        in
          inferConcreteScalarType mbSelf rootShape selfTys locals' inner
      NeutralExpr (Branch cases fb) ->
        let
          branches = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb
          nonFail = Array.filter (\b -> case strip b of
            Fail _ -> false
            _ -> true) branches
          inferred = Array.mapMaybe (inferConcreteScalarType mbSelf rootShape selfTys locals) nonFail
        in
          case Array.uncons inferred of
            Just { head, tail } | Array.length inferred == Array.length nonFail && all (_ == head) tail -> Just head
            _ -> Nothing
      _ -> Nothing

extractParamTypes :: Int -> NeutralExpr -> Array (Tuple (Maybe Ident) Level) -> NeutralExpr -> NeutralExpr -> Array ExprType
extractParamTypes arity rhs _params _body _scope =
  case annotation rhs of
    Just ty -> peelFunc arity ty
    Nothing -> Array.replicate arity Any
  where
  peelFunc n ty
    | n <= 0 = []
    | otherwise = case ty of
        ForAll _ inner -> peelFunc n inner
        Func args ret ->
          if Array.length args >= n then Array.take n args
          else args <> peelFunc (n - Array.length args) ret
        _ -> Array.replicate n Any

extractReturnType :: Int -> NeutralExpr -> ExprType
extractReturnType arity rhs = case annotation rhs of
  Just ty -> peelRet arity ty
  Nothing -> Any
  where
  peelRet n ty
    | n <= 0 = ty
    | otherwise = case ty of
        ForAll _ inner -> peelRet n inner
        Func args ret ->
          if Array.length args >= n then
            let rem = Array.drop n args
            in if Array.null rem then ret else Func rem ret
          else peelRet (n - Array.length args) ret
        _ -> Any

--------------------------------------------------------------------------------
-- 3. Return-as-Record Safety Check
--------------------------------------------------------------------------------

allNonRecReturnsAreSelf :: Level -> Int -> Level -> NeutralExpr -> Boolean
allNonRecReturnsAreSelf recLvl arity paramLvl = go
  where
  go expr = case collectApp expr of
    Just { head, args } | isLocal recLvl head && Array.length args == arity -> true
    _ -> case strip expr of
      Local _ l -> l == paramLvl
      Branch cases fb ->
        all (\(Pair _ b) -> go b) cases && go fb
      Let _ _ _ inner -> go inner
      LetRec _ _ inner -> go inner
      Fail _ -> true
      _ -> false

allScopeResultsOnlyProjected :: Level -> Int -> ProductShape -> NeutralExpr -> Boolean
allScopeResultsOnlyProjected recLvl arity shape = go
  where
  go expr = case strip expr of
    Let _ resLvl rhs inner ->
      case collectApp rhs of
        Just { head, args } | isLocal recLvl head && Array.length args == arity ->
          all go args && onlyProjected resLvl shape inner && go inner
        _ -> go rhs && go inner
    _ -> case matchCallProjection recLvl arity shape expr of
      Just args -> all go args
      Nothing -> case collectApp expr of
        Just { head } | isLocal recLvl head -> false
        _ -> case expr of
          NeutralExpr syn -> Syn.allSyntaxChild go syn

onlyProjected :: Level -> ProductShape -> NeutralExpr -> Boolean
onlyProjected targetLvl shape = go
  where
  go expr = case matchProjectionPath targetLvl shape expr of
    Just _ -> true
    Nothing -> case strip expr of
      Local _ l -> l /= targetLvl
      syn -> Syn.allSyntaxChild go syn

--------------------------------------------------------------------------------
-- 4. Path Matching & Projection Rewriting
--------------------------------------------------------------------------------

data AccessStep
  = StepCtor Int
  | StepProp String

-- | If `expr` is a chain of `Accessor` projections rooted at `Local _ targetLvl`
-- | that reaches a leaf of `shape`, return the leaf index (0 .. leafCount-1).
matchProjectionPath :: Level -> ProductShape -> NeutralExpr -> Maybe Int
matchProjectionPath targetLvl shape expr = do
  Tuple root steps <- unwindAccessors expr
  if isLocal targetLvl root && not (Array.null steps) then
    resolveLeafIndex 0 shape steps
  else
    Nothing

matchCallProjection :: Level -> Int -> ProductShape -> NeutralExpr -> Maybe (Array NeutralExpr)
matchCallProjection recLvl arity shape expr = do
  Tuple root steps <- unwindAccessors expr
  if not (Array.null steps) then
    case collectApp root of
      Just { head, args } | isLocal recLvl head && Array.length args == arity ->
        map (const args) (resolveLeafIndex 0 shape steps)
      _ -> Nothing
  else
    Nothing

unwindAccessors :: NeutralExpr -> Maybe (Tuple NeutralExpr (Array AccessStep))
unwindAccessors = go []
  where
  go acc expr = case strip expr of
    Accessor inner (GetCtorField _ _ _ _ _ idx) ->
      go (Array.cons (StepCtor idx) acc) inner
    Accessor inner (GetProp prop) ->
      go (Array.cons (StepProp prop) acc) inner
    _ ->
      if Array.null acc then Nothing else Just (Tuple expr acc)

resolveLeafIndex :: Int -> ProductShape -> Array AccessStep -> Maybe Int
resolveLeafIndex offset shape steps = case Array.uncons steps of
  Nothing -> case shape of
    LeafSlot -> Just offset
    _ -> Nothing
  Just { head, tail } -> case head, shape of
    StepCtor idx, ProductCtor _ _ _ _ fields ->
      let
        subOff = foldl (\acc (Tuple _ s) -> acc + countLeaves s) offset (Array.take idx fields)
      in
        case Array.index fields idx of
          Just (Tuple _ subShape) -> resolveLeafIndex subOff subShape tail
          Nothing -> Nothing
    StepProp prop, ProductRecord fields ->
      findRecordField offset fields prop tail
    _, _ -> Nothing
  where
  findRecordField off fields prop tail = case Array.uncons fields of
    Nothing -> Nothing
    Just { head: Tuple k subShape, tail: rest } ->
      if k == prop then resolveLeafIndex off subShape tail
      else findRecordField (off + countLeaves subShape) rest prop tail

leafExpr :: LeafSpec -> NeutralExpr
leafExpr leaf =
  let
    node = NeutralExpr (Local (fst leaf.ref) (snd leaf.ref))
  in
    if isClosedConcreteType leaf.exprType then NeutralExpr (Typed leaf.exprType node)
    else node

buildProduct :: ProductShape -> Array NeutralExpr -> NeutralExpr
buildProduct shape vals = fst (go 0 shape)
  where
  go off = case _ of
    LeafSlot ->
      Tuple (fromMaybe (NeutralExpr PrimUndefined) (Array.index vals off)) (off + 1)
    ProductCtor qual ct ty tag fields ->
      let
        res = foldl
          (\acc (Tuple k sub) ->
            let Tuple e nextOff = go acc.off sub
            in { off: nextOff, built: Array.snoc acc.built (Tuple k e) })
          { off, built: [] }
          fields
      in
        Tuple (NeutralExpr (CtorSaturated qual ct ty tag res.built)) res.off
    ProductRecord fields ->
      let
        res = foldl
          (\acc (Tuple k sub) ->
            let Tuple e nextOff = go acc.off sub
            in { off: nextOff, built: Array.snoc acc.built (Prop k e) })
          { off, built: [] }
          fields
      in
        Tuple (NeutralExpr (Lit (LitRecord res.built))) res.off

buildFlatRecord :: UnboxPlan -> NeutralExpr
buildFlatRecord plan =
  let
    props = map (\leaf -> Prop (flatFieldName leaf.index) (leafExpr leaf)) plan.leaves
  in
    NeutralExpr (Typed plan.recordType (NeutralExpr (Lit (LitRecord props))))

-- | Rewrite all projection chains rooted at `plan.paramLvl` inside `body` to
-- | direct leaf parameter references, and reconstruct any remaining bare uses
-- | (or emit a flat closed record at return positions when `returnAsRecord`).
rewriteParamProjections :: UnboxPlan -> NeutralExpr -> State Int NeutralExpr
rewriteParamProjections plan = go true
  where
  go inTail expr = case matchProjectionPath plan.paramLvl plan.shape expr of
    Just idx ->
      pure (fromMaybe expr (map leafExpr (Array.index plan.leaves idx)))
    Nothing -> case strip expr of
      Local _ l | l == plan.paramLvl ->
        pure $
          if inTail && plan.returnAsRecord then buildFlatRecord plan
          else buildProduct plan.shape (map leafExpr plan.leaves)
      Branch cases fb -> do
        cases' <- traverse (\(Pair c b) -> Pair <$> go false c <*> go inTail b) cases
        fb' <- go inTail fb
        pure (NeutralExpr (Branch cases' fb'))
      Let mbId l rhs inner -> do
        rhs' <- go false rhs
        inner' <- go inTail inner
        pure (NeutralExpr (Let mbId l rhs' inner'))
      LetRec l bs inner -> do
        bs' <- traverse (\(Tuple i r) -> Tuple i <$> go false r) bs
        inner' <- go inTail inner
        pure (NeutralExpr (LetRec l bs' inner'))
      _ -> case expr of
        NeutralExpr syn -> NeutralExpr <$> traverse (go false) syn

--------------------------------------------------------------------------------
-- 5. Call-Site Rewriting (Flattening Product Arguments & Pushing Tail Calls)
--------------------------------------------------------------------------------

rewriteCalls :: Level -> Int -> UnboxPlan -> NeutralExpr -> State Int NeutralExpr
rewriteCalls recLvl origArity plan = go
  where
  go expr = case collectApp expr of
    Just { head, args } | isLocal recLvl head && Array.length args == origArity -> do
      args' <- traverse go args
      emitFlattenedCall head plan args'
    _ -> case strip expr of
      Let mbId l rhs inner -> do
        rhs' <- go rhs
        inner' <- go inner
        -- If `let next = <branch/product> in go ... next ...` uses `next` only
        -- once as the unboxed argument of a direct call, push the call into `rhs'`.
        case collectApp inner' of
          Just { head, args }
            | isLocal recLvl head
            , Array.length args == origArity
            , Just targetArg <- Array.index args plan.paramIdx
            , isLocal l targetArg
            , countLocalUses l inner' == 1 ->
                emitFlattenedCall head plan (fromMaybe args (Array.updateAt plan.paramIdx rhs' args))
          _ ->
            pure (NeutralExpr (Let mbId l rhs' inner'))
      _ -> case expr of
        NeutralExpr syn -> NeutralExpr <$> traverse go syn

rewriteScopeCalls :: Level -> Int -> UnboxPlan -> NeutralExpr -> State Int NeutralExpr
rewriteScopeCalls recLvl origArity plan = go
  where
  go expr = case strip expr of
    Let mbId resLvl rhs inner | plan.returnAsRecord ->
      case collectApp rhs of
        Just { head, args } | isLocal recLvl head && Array.length args == origArity -> do
          args' <- traverse go args
          call' <- emitFlattenedCall head plan args'
          let innerRewritten = rewriteResultProjections resLvl plan inner
          inner' <- go innerRewritten
          pure (NeutralExpr (Let mbId resLvl (NeutralExpr (Typed plan.recordType call')) inner'))
        _ -> do
          rhs' <- go rhs
          inner' <- go inner
          pure (NeutralExpr (Let mbId resLvl rhs' inner'))
    _ ->
      if plan.returnAsRecord then
        case unwindAccessors expr of
          Just (Tuple root steps) -> case collectApp root of
            Just { head, args }
              | isLocal recLvl head
              , Array.length args == origArity
              , Just leafIdx <- resolveLeafIndex 0 plan.shape steps -> do
                  args' <- traverse go args
                  call' <- emitFlattenedCall head plan args'
                  pure (NeutralExpr (Accessor (NeutralExpr (Typed plan.recordType call')) (GetProp (flatFieldName leafIdx))))
            _ -> fallbackGo expr
          Nothing -> fallbackGo expr
      else
        fallbackGo expr

  fallbackGo expr = case collectApp expr of
    Just { head, args } | isLocal recLvl head && Array.length args == origArity -> do
      args' <- traverse go args
      emitFlattenedCall head plan args'
    _ -> case expr of
      NeutralExpr syn -> NeutralExpr <$> traverse go syn

rewriteResultProjections :: Level -> UnboxPlan -> NeutralExpr -> NeutralExpr
rewriteResultProjections resLvl plan = go
  where
  go expr = case matchProjectionPath resLvl plan.shape expr of
    Just leafIdx ->
      let
        propExpr = NeutralExpr (Accessor (NeutralExpr (Local Nothing resLvl)) (GetProp (flatFieldName leafIdx)))
      in
        case Array.index plan.leaves leafIdx of
          Just leaf | isClosedConcreteType leaf.exprType -> NeutralExpr (Typed leaf.exprType propExpr)
          _ -> propExpr
    Nothing -> case expr of
      NeutralExpr syn -> NeutralExpr (map go syn)

countLocalUses :: Level -> NeutralExpr -> Int
countLocalUses target (NeutralExpr syn) = case syn of
  Local _ l -> if l == target then 1 else 0
  _ -> foldl (\acc e -> acc + countLocalUses target e) 0 syn

-- | Emit a call to the flattened worker `head` by unpacking `args[paramIdx]`.
-- | Preserves strict left-to-right argument evaluation order: when `args[paramIdx]`
-- | is a `Branch` or `Let`, any non-trivial sibling arguments are bound in `Let`s
-- | before pushing the call into the branch leaves.
emitFlattenedCall :: NeutralExpr -> UnboxPlan -> Array NeutralExpr -> State Int NeutralExpr
emitFlattenedCall head plan args = do
  let beforeArgs = Array.take plan.paramIdx args
  let targetArg = fromMaybe (NeutralExpr PrimUndefined) (Array.index args plan.paramIdx)
  let afterArgs = Array.drop (plan.paramIdx + 1) args
  pushThroughControl beforeArgs targetArg afterArgs
  where
  pushThroughControl before target after = case strip target of
    Let mbId l rhs inner -> do
      res <- pushThroughControl before inner after
      pure (NeutralExpr (Let mbId l rhs res))
    Branch cases fb | NEA.length cases <= 7 -> do
      -- Bind non-trivial sibling args before branching so evaluation order and
      -- work-sharing are strictly preserved.
      beforeBound <- bindNonTrivial before
      afterBound <- bindNonTrivial after
      cases' <- traverse (\(Pair c b) -> Pair c <$> pushThroughControl beforeBound.exprs b afterBound.exprs) cases
      fb' <- pushThroughControl beforeBound.exprs fb afterBound.exprs
      pure (wrapLets (beforeBound.lets <> afterBound.lets) (NeutralExpr (Branch cases' fb')))
    Fail msg ->
      pure (NeutralExpr (Fail msg))
    _ -> do
      extracted <- extractLeaves 0 plan.shape target
      let flatArgs = before <> extracted.leaves <> after
      pure (wrapLets extracted.lets (rebuildApp head flatArgs))

  extractLeaves
    :: Int
    -> ProductShape
    -> NeutralExpr
    -> State Int { lets :: Array { mbId :: Maybe Ident, lvl :: Level, rhs :: NeutralExpr }, leaves :: Array NeutralExpr }
  extractLeaves offset shape expr = case strip expr of
    Local _ l | l == plan.paramLvl && offset == 0 && shape == plan.shape ->
      pure { lets: [], leaves: map leafExpr plan.leaves }
    Let mbId l rhs inner -> do
      rest <- extractLeaves offset shape inner
      pure { lets: Array.cons { mbId, lvl: l, rhs } rest.lets, leaves: rest.leaves }
    _ -> case shape of
      LeafSlot ->
        pure { lets: [], leaves: [ expr ] }
      ProductCtor _ _ _ _ fieldShapes -> case strip expr of
        CtorSaturated _ _ _ _ fields | Array.length fields == Array.length fieldShapes ->
          extractSequence offset fieldShapes (map snd fields)
        _ ->
          extractViaLocalTemp offset shape expr
      ProductRecord fieldShapes -> case strip expr of
        Lit (LitRecord props) ->
          let
            propMap = Map.fromFoldable (map (\(Prop k v) -> Tuple k v) props)
            ordered = map (\(Tuple k _) -> fromMaybe (NeutralExpr PrimUndefined) (Map.lookup k propMap)) fieldShapes
          in
            extractSequence offset fieldShapes ordered
        Branch _ _ ->
          -- Annotate a record-returning branch with its exact closed Record
          -- ExprType so Go allocates it on the stack (zero heap allocs) and
          -- projects fields directly.
          extractRecordBranch offset fieldShapes expr
        _ ->
          extractViaLocalTemp offset shape expr

  extractSequence offset fieldShapes exprs =
    foldl
      (\accM (Tuple (Tuple _ subShape) subExpr) -> do
        acc <- accM
        res <- extractLeaves acc.off subShape subExpr
        pure
          { off: acc.off + countLeaves subShape
          , lets: acc.lets <> res.lets
          , leaves: acc.leaves <> res.leaves
          })
      (pure { off: offset, lets: [], leaves: [] })
      (Array.zip fieldShapes exprs)
      <#> \r -> { lets: r.lets, leaves: r.leaves }

  -- Bind a branch returning a closed record to a native typed temp struct and
  -- project its leaves directly without duplicating the enclosing call.
  extractRecordBranch offset fieldShapes branchExpr = do
    tmpLvl <- freshLevel
    let
      mbRecTy = buildSubRecordType offset fieldShapes
      annotatedBranch = case mbRecTy of
        Just recTy -> NeutralExpr (Typed recTy (annotateBranchLeaves recTy branchExpr))
        Nothing -> branchExpr
      tmpLocal = case mbRecTy of
        Just recTy -> NeutralExpr (Typed recTy (NeutralExpr (Local (Just (Ident "__unbox_rec")) tmpLvl)))
        Nothing -> NeutralExpr (Local (Just (Ident "__unbox_rec")) tmpLvl)
    extracted <- extractViaProjections offset (ProductRecord fieldShapes) tmpLocal
    pure { lets: [ { mbId: Just (Ident "__unbox_rec"), lvl: tmpLvl, rhs: annotatedBranch } ], leaves: extracted }

  extractViaLocalTemp offset shape expr = do
    tmpLvl <- freshLevel
    let tmpLocal = NeutralExpr (Local (Just (Ident "__unbox_tmp")) tmpLvl)
    leaves <- extractViaProjections offset shape tmpLocal
    pure { lets: [ { mbId: Just (Ident "__unbox_tmp"), lvl: tmpLvl, rhs: expr } ], leaves }

  extractViaProjections offset shape base = case shape of
    LeafSlot ->
      let
        typed = case Array.index plan.leaves offset of
          Just leaf | isClosedConcreteType leaf.exprType -> NeutralExpr (Typed leaf.exprType base)
          _ -> base
      in
        pure [ typed ]
    ProductCtor qual ct ty tag fields ->
      foldl
        (\accM (Tuple idx (Tuple _ subShape)) -> do
          acc <- accM
          let proj = NeutralExpr (Accessor base (GetCtorField qual ct ty tag (fromMaybe "" (map fst (Array.index fields idx))) idx))
          sub <- extractViaProjections acc.off subShape proj
          pure { off: acc.off + countLeaves subShape, leaves: acc.leaves <> sub })
        (pure { off: offset, leaves: [] })
        (Array.mapWithIndex Tuple fields)
        <#> _.leaves
    ProductRecord fields ->
      foldl
        (\accM (Tuple k subShape) -> do
          acc <- accM
          let proj = NeutralExpr (Accessor base (GetProp k))
          sub <- extractViaProjections acc.off subShape proj
          pure { off: acc.off + countLeaves subShape, leaves: acc.leaves <> sub })
        (pure { off: offset, leaves: [] })
        fields
        <#> _.leaves

  buildSubRecordType offset fieldShapes =
    let
      res = foldl
        (\acc (Tuple k sub) -> case sub of
          LeafSlot ->
            let ty = fromMaybe Any (map _.exprType (Array.index plan.leaves acc.off))
            in { off: acc.off + 1, ok: acc.ok, fields: Array.snoc acc.fields (Tuple k ty) }
          _ -> { off: acc.off + countLeaves sub, ok: false, fields: acc.fields })
        { off: offset, ok: true, fields: [] }
        fieldShapes
    in
      if res.ok && not (Array.null res.fields) then Just (Record (Row res.fields Nothing))
      else Nothing

  annotateBranchLeaves recTy expr = case strip expr of
    Branch cases fb ->
      NeutralExpr (Branch (map (\(Pair c b) -> Pair c (annotateBranchLeaves recTy b)) cases) (annotateBranchLeaves recTy fb))
    Let mbId l rhs inner ->
      NeutralExpr (Let mbId l rhs (annotateBranchLeaves recTy inner))
    Lit (LitRecord _) ->
      NeutralExpr (Typed recTy expr)
    _ -> expr

  bindNonTrivial exprs =
    foldl
      (\accM e -> do
        acc <- accM
        if isSimpleArg e then
          pure { lets: acc.lets, exprs: Array.snoc acc.exprs e }
        else do
          l <- freshLevel
          let mbTy = annotation e
          let ref = case mbTy of
                Just ty -> NeutralExpr (Typed ty (NeutralExpr (Local (Just (Ident "__unbox_arg")) l)))
                Nothing -> NeutralExpr (Local (Just (Ident "__unbox_arg")) l)
          pure
            { lets: Array.snoc acc.lets { mbId: Just (Ident "__unbox_arg"), lvl: l, rhs: e }
            , exprs: Array.snoc acc.exprs ref
            })
      (pure { lets: [], exprs: [] })
      exprs

  isSimpleArg expr = case strip expr of
    Local _ _ -> true
    Var _ -> true
    Lit (LitInt _) -> true
    Lit (LitNumber _) -> true
    Lit (LitBoolean _) -> true
    Lit (LitString _) -> true
    Lit (LitChar _) -> true
    PrimUndefined -> true
    _ -> false

  wrapLets lets body =
    Array.foldr (\b acc -> NeutralExpr (Let b.mbId b.lvl b.rhs acc)) body lets

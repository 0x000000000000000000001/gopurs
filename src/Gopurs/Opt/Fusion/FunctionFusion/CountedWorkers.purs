module Gopurs.Opt.Fusion.FunctionFusion.CountedWorkers
  ( BaseGuard(..)
  , CountedExpr(..)
  , CountedSummary
  , analyzeCountedCombinators
  , countedCombinatorHot
  , isEndoIteratorType
  , isIntEndoIteratorCall
  , isOneIterator
  , isZeroIterator
  , normalize
  , one
  , tcoIntLiteral
  , tcoLocalName
  , two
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
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), sanitizeName)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (FunctionType, extractExprFuncType, extractFuncType, functionResultAfter, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ModuleFunctions)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data BaseGuard = ZeroExact | ZeroOrLess

derive instance Eq BaseGuard

derive instance Ord BaseGuard

-- Arrow grouping is irrelevant to this pattern. Representation-changing
-- annotations, dictionary constraints and opaque base expressions are not.
normalize :: ExprType -> ExprType
normalize (ForAll _ ty) = normalize ty
normalize (Func args ret) = case normalize ret of
  Func more result -> Func (map normalize args <> more) result
  result -> Func (map normalize args) result
normalize ty = ty

one :: forall a. Array a -> Maybe a
one = case _ of
  [ value ] -> Just value
  _ -> Nothing

two :: forall a. Array a -> Maybe (Tuple a a)
two = case _ of
  [ a, b ] -> Just (Tuple a b)
  _ -> Nothing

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

module Gopurs.Opt.Loops.AffineLoops (wrap, hot, globalTarget, localTarget) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Int as Int
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.ExprContext (ExprContext, LocalEnv, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), sanitizeName)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Opt.Records.RecordAffineLoops as RecordAffineLoops
import Gopurs.Opt.Loops.ScalarEvolution as SCEV
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data BoundExpr
  = BoundConst Int
  | BoundParam String

data LoopKind
  = DownEq BoundExpr
  | DownLt BoundExpr
  | DownLte BoundExpr
  | UpEq BoundExpr
  | UpGte BoundExpr
  | UpGt BoundExpr

type Recurrence =
  { counter :: String
  , accumulator :: String
  , kind :: LoopKind
  , step :: Int
  , update :: SCEV.StepUpdate
  , usedParams :: Array String
  , reads :: Array TcoExpr
  }

-- | Match a complete pure affine/degree-<=1 induction loop (unconditional or
-- | domain-filtered) before changing its execution count. The original loop
-- | remains the fallback for out-of-range and wide entry values.
wrap :: TranslateExpr -> ExprContext -> (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> GoExpr
wrap translate context self params result body original = case recognize self params body of
  Just recurrence | result == TypeInt64 ->
    case emitClosed true translate context recurrence of
      Just { earlyZero, admitted, bodyStmts } ->
        let
          stmts = case earlyZero of
            Just zeroCond ->
              [ GoIfElse zeroCond [ GoReturn (GoVar (recurrence.accumulator <> "_loop")) ] []
              , GoIfElse admitted bodyStmts []
              , original
              ]
            Nothing ->
              [ GoIfElse admitted bodyStmts []
              , original
              ]
        in GoBlock stmts
      Nothing -> RecordAffineLoops.wrap self params result body original
  _ -> RecordAffineLoops.wrap self params result body original

-- | Emit a compact hot wrapper (cost <= 80 for Go's inliner) delegating
-- | out-of-domain inputs to the out-of-line cold original loop.
hot :: TranslateExpr -> ExprContext -> (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> Maybe GoExpr
hot translate context self params result body fallback = case recognize self params body of
  Just recurrence | result == TypeInt64 ->
    let
      observableReads = Array.filter (not <<< isPureUnitRead) recurrence.reads
    in if Array.length observableReads <= 2 then
      -- Preserve ultra-compact uint64 fast path for countdown `n == 0` degree-0 loops.
      case recurrence.kind, recurrence.step, recurrence.update of
        DownEq (BoundConst 0), 1, SCEV.Unconditional contrib
          | contrib.slope == 0 && contrib.touchesAcc ->
            let
              counter = GoVar (recurrence.counter <> "_loop")
              accumulator = GoVar (recurrence.accumulator <> "_loop")
              readStmts = emitReads translate context observableReads
              paramGuards = map (\p -> SCEV.signed32 (GoVar (p <> "_loop"))) recurrence.usedParams
              baseAdmitted = GoBinOp "<" (cast "uint64" (GoBinOp "-" counter (GoInt 1))) (GoInt top)
              admitted = foldl (GoBinOp "&&") baseAdmitted paramGuards
              delta = SCEV.emitLinearDelta "scev" (cast "uint64" counter) counter 1 contrib
              value = cast "int64" (cast "int32" (GoBinOp "+" (cast "uint64" accumulator) delta.expr))
            in Just (GoBlock [ GoIfElse admitted (readStmts <> delta.stmts <> [ GoReturn value ]) [], GoReturn fallback ])
        _, _, _ -> do
          let requireSeed32 = not (Array.null observableReads)
          closed <- emitClosed requireSeed32 translate context recurrence
          let
            early = case closed.earlyZero of
              Just zeroCond -> [ GoIfElse zeroCond [ GoReturn (GoVar (recurrence.accumulator <> "_loop")) ] [] ]
              Nothing -> []
          pure (GoBlock (early <> [ GoIfElse closed.admitted closed.bodyStmts [], GoReturn fallback ]))
    else Nothing
  _ -> Nothing

type ClosedEmission =
  { earlyZero :: Maybe GoExpr
  , admitted :: GoExpr
  , bodyStmts :: Array GoExpr
  }

emitClosed :: Boolean -> TranslateExpr -> ExprContext -> Recurrence -> Maybe ClosedEmission
emitClosed requireSeed32 translate context recurrence = do
  let
    counter = GoVar (recurrence.counter <> "_loop")
    accumulator = GoVar (recurrence.accumulator <> "_loop")
    step = recurrence.step
  loopPlan <- planProgression counter recurrence.kind step
  let
    paramGuards = map (\p -> SCEV.signed32 (GoVar (p <> "_loop"))) recurrence.usedParams
    seedGuard = if requireSeed32 then [ SCEV.signed32 accumulator ] else []
    admitted = foldl (GoBinOp "&&") loopPlan.admitted (seedGuard <> paramGuards)
    readStmts = emitReads translate context recurrence.reads
  sumStmts <- SCEV.emitDomainSum "scev" loopPlan.loBound loopPlan.hiExpr step recurrence.update accumulator
  pure
    { earlyZero: loopPlan.earlyZero
    , admitted
    , bodyStmts: readStmts <> loopPlan.setupStmts <> sumStmts
    }

type ProgressionPlan =
  { admitted :: GoExpr
  , earlyZero :: Maybe GoExpr
  , loBound :: SCEV.ProgressionBound
  , hiExpr :: GoExpr
  , setupStmts :: Array GoExpr
  }

planProgression :: GoExpr -> LoopKind -> Int -> Maybe ProgressionPlan
planProgression counter kind step = case kind of
  DownEq bound ->
    let
      bExpr = boundGoExpr bound
      divGuard = stepDivisibleGuard (GoBinOp "-" counter bExpr) step
      bGuard = case bound of
        BoundConst _ -> []
        BoundParam _ -> [ SCEV.signed32 bExpr ]
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (GoBinOp ">" counter bExpr) (GoBinOp "<=" counter (integer top)))
        (bGuard <> divGuard)
      loBound = case bound of
        BoundConst k ->
          let loNum = Int.toNumber k + Int.toNumber step
          in case Int.fromNumber loNum of
            Just exact -> SCEV.ConstBound exact
            Nothing -> SCEV.ExprBound (GoBinOp "+" (integer k) (integer step))
        BoundParam _ -> SCEV.ExprBound (GoBinOp "+" bExpr (integer step))
    in Just
      { admitted
      , earlyZero: Nothing
      , loBound
      , hiExpr: counter
      , setupStmts: []
      }
  DownLt bound -> do
    let bExpr = boundGoExpr bound
        minSafe = bottom + step
    bGuards <- case bound of
      BoundConst k -> do
        guard (k >= minSafe)
        pure []
      BoundParam _ ->
        pure [ GoBinOp ">=" bExpr (integer minSafe), GoBinOp "<=" bExpr (integer top) ]
    let
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (GoBinOp ">=" counter bExpr) (GoBinOp "<=" counter (integer top)))
        bGuards
      earlyZero = Just (GoBinOp "<" counter bExpr)
    if step == 1 then
      let loBound = case bound of
            BoundConst k -> SCEV.ConstBound k
            BoundParam _ -> SCEV.ExprBound bExpr
      in Just { admitted, earlyZero, loBound, hiExpr: counter, setupStmts: [] }
    else
      let
        diff = GoBinOp "-" counter bExpr
        steps = divByPos diff step
        loInit = GoBinOp "-" counter (mulByPos steps step)
      in Just
        { admitted
        , earlyZero
        , loBound: SCEV.ExprBound (GoVar "scev_start")
        , hiExpr: counter
        , setupStmts: [ GoAssign "scev_start" loInit ]
        }
  DownLte bound -> do
    let bExpr = boundGoExpr bound
        minSafe = bottom + (step - 1)
    bGuards <- case bound of
      BoundConst k -> do
        guard (k >= minSafe && k < top)
        pure []
      BoundParam _ ->
        pure [ GoBinOp ">=" bExpr (integer minSafe), GoBinOp "<" bExpr (integer top) ]
    let
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (GoBinOp ">" counter bExpr) (GoBinOp "<=" counter (integer top)))
        bGuards
      earlyZero = Just (GoBinOp "<=" counter bExpr)
    if step == 1 then
      let loBound = case bound of
            BoundConst k -> SCEV.ConstBound (k + 1)
            BoundParam _ -> SCEV.ExprBound (GoBinOp "+" bExpr (integer 1))
      in Just { admitted, earlyZero, loBound, hiExpr: counter, setupStmts: [] }
    else
      let
        diff = GoBinOp "-" counter (GoBinOp "+" bExpr (integer 1))
        steps = divByPos diff step
        loInit = GoBinOp "-" counter (mulByPos steps step)
      in Just
        { admitted
        , earlyZero
        , loBound: SCEV.ExprBound (GoVar "scev_start")
        , hiExpr: counter
        , setupStmts: [ GoAssign "scev_start" loInit ]
        }
  UpEq bound ->
    let
      bExpr = boundGoExpr bound
      divGuard = stepDivisibleGuard (GoBinOp "-" bExpr counter) step
      bGuard = case bound of
        BoundConst _ -> []
        BoundParam _ -> [ SCEV.signed32 bExpr ]
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (SCEV.signed32 counter) (GoBinOp "<" counter bExpr))
        (bGuard <> divGuard)
      hiExpr = case bound of
        BoundConst k ->
          let hiNum = Int.toNumber k - Int.toNumber step
          in case Int.fromNumber hiNum of
            Just exact -> integer exact
            Nothing -> GoBinOp "-" (integer k) (integer step)
        BoundParam _ -> GoBinOp "-" bExpr (integer step)
    in Just
      { admitted
      , earlyZero: Just (GoBinOp "==" counter bExpr)
      , loBound: SCEV.ExprBound counter
      , hiExpr
      , setupStmts: []
      }
  UpGte bound -> do
    let bExpr = boundGoExpr bound
        maxSafe = top - (step - 1)
    bGuards <- case bound of
      BoundConst k -> do
        guard (k > bottom && k <= maxSafe)
        pure []
      BoundParam _ ->
        pure [ GoBinOp ">" bExpr (integer bottom), GoBinOp "<=" bExpr (integer maxSafe) ]
    let
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (SCEV.signed32 counter) (GoBinOp "<" counter bExpr))
        bGuards
      hiExpr = case bound of
        BoundConst k -> integer (k - 1)
        BoundParam _ -> GoBinOp "-" bExpr (integer 1)
    Just
      { admitted
      , earlyZero: Just (GoBinOp ">=" counter bExpr)
      , loBound: SCEV.ExprBound counter
      , hiExpr
      , setupStmts: []
      }
  UpGt bound -> do
    let bExpr = boundGoExpr bound
        maxSafe = top - step
    bGuards <- case bound of
      BoundConst k -> do
        guard (k >= bottom && k <= maxSafe)
        pure []
      BoundParam _ ->
        pure [ GoBinOp ">=" bExpr (integer bottom), GoBinOp "<=" bExpr (integer maxSafe) ]
    let
      admitted = foldl (GoBinOp "&&")
        (GoBinOp "&&" (SCEV.signed32 counter) (GoBinOp "<=" counter bExpr))
        bGuards
    Just
      { admitted
      , earlyZero: Just (GoBinOp ">" counter bExpr)
      , loBound: SCEV.ExprBound counter
      , hiExpr: bExpr
      , setupStmts: []
      }

stepDivisibleGuard :: GoExpr -> Int -> Array GoExpr
stepDivisibleGuard diffExpr step
  | step <= 1 = []
  | otherwise = case SCEV.powerOf2Shift step of
      Just _ -> [ GoBinOp "==" (GoBinOp "&" diffExpr (integer (step - 1))) (integer 0) ]
      Nothing -> [ GoBinOp "==" (GoBinOp "%" diffExpr (integer step)) (integer 0) ]

divByPos :: GoExpr -> Int -> GoExpr
divByPos expr step = case SCEV.powerOf2Shift step of
  Just shift -> GoBinOp ">>" expr (GoInt shift)
  Nothing -> GoBinOp "/" expr (integer step)

mulByPos :: GoExpr -> Int -> GoExpr
mulByPos expr step = case SCEV.powerOf2Shift step of
  Just shift -> GoBinOp "<<" expr (GoInt shift)
  Nothing -> GoBinOp "*" expr (integer step)

boundGoExpr :: BoundExpr -> GoExpr
boundGoExpr = case _ of
  BoundConst k -> integer k
  BoundParam name -> GoVar (name <> "_loop")

isPureUnitRead :: TcoExpr -> Boolean
isPureUnitRead expr = case syntax expr of
  Syn.Var (Qualified (Just (ModuleName "Data.Unit")) (Ident "unit")) -> true
  _ -> false

-- | Recognize a complete scalar induction loop from TCO IR. Supports:
-- | - Unconditional step: `Branch [ Pair exitCond acc ] (reads; self(...))`
-- | - Inline conditional accumulator (Shape 1, e.g. `ListFusion`)
-- | - Single pure `Let` for conditional accumulator
-- | - Conditional around two self-calls (Shape 2, standard manual style)
-- | - Flattened multi-arm `Branch [ Pair exitCond acc, Pair cond self1 ] self2` (Shape 3)
recognize :: (TcoExpr -> Boolean) -> Parameters -> TcoExpr -> Maybe Recurrence
recognize self params body = do
  guard (Array.length params >= 2)
  guard (all (\(Tuple _ ty) -> ty == TypeInt64) params)
  let names = map fst params
  guard (Array.length (Array.nub names) == Array.length names)
  decomposed <- decomposeBody self names body
  case decomposed of
    SingleBranch { condition, accumulator, stepBody } -> do
      prefix <- strictReads 64 stepBody
      case unwrapStepCall self names accumulator prefix.body of
        Just { args, accExpr } -> do
          guard (Array.length args == Array.length params)
          let pairs = Array.zip names args
          { counter, isUp, step } <- findCounter accumulator pairs
          let invariants = collectInvariants counter accumulator pairs
          guard (Set.size invariants == Array.length params - 2)
          kind <- recognizeCondition counter isUp step invariants condition
          { update, extraReads } <- recognizeAccExpr counter accumulator invariants (64 - Array.length prefix.reads) accExpr
          let usedParams = collectUsedParams invariants update
          pure { counter, accumulator, kind, step, update, usedParams, reads: prefix.reads <> extraReads }
        Nothing -> do
          -- Shape 2: `Branch [ Pair filterCond self1 ] self2` with zero prefix reads.
          guard (Array.null prefix.reads)
          inner <- case syntax prefix.body of
            Syn.Branch arms fallback -> case NEA.toArray arms of
              [ Pair filterCond yesCall ] -> Just { filterCond, yesCall, noCall: fallback }
              _ -> Nothing
            _ -> Nothing
          recognizeTwoCalls self names accumulator condition inner.filterCond inner.yesCall inner.noCall
    FlattenedBranch { condition, accumulator, filterCond, yesCall, noCall } ->
      recognizeTwoCalls self names accumulator condition filterCond yesCall noCall

data DecomposedBody
  = SingleBranch { condition :: TcoExpr, accumulator :: String, stepBody :: TcoExpr }
  | FlattenedBranch { condition :: TcoExpr, accumulator :: String, filterCond :: TcoExpr, yesCall :: TcoExpr, noCall :: TcoExpr }

decomposeBody :: (TcoExpr -> Boolean) -> Array String -> TcoExpr -> Maybe DecomposedBody
decomposeBody _ names body = case syntax body of
  Syn.Branch branches fallback -> case NEA.toArray branches of
    [ Pair condition seed ] -> do
      accumulator <- localName seed
      guard (Array.elem accumulator names)
      pure (SingleBranch { condition, accumulator, stepBody: fallback })
    [ Pair condition seed, Pair filterCond yesCall ] -> do
      accumulator <- localName seed
      guard (Array.elem accumulator names)
      pure (FlattenedBranch { condition, accumulator, filterCond, yesCall, noCall: fallback })
    _ -> Nothing
  _ -> Nothing

unwrapStepCall :: (TcoExpr -> Boolean) -> Array String -> String -> TcoExpr -> Maybe { args :: Array TcoExpr, accExpr :: TcoExpr }
unwrapStepCall self names accumulator expr = case selfArgs self expr of
  Just args -> do
    accExpr <- map snd (Array.find (\(Tuple n _) -> n == accumulator) (Array.zip names args))
    pure { args, accExpr }
  Nothing -> case syntax expr of
    -- Single pure `Let tmp nextAccExpr (self ... tmp ...)`
    Syn.Let ident level boundVal callExpr -> do
      args <- selfArgs self callExpr
      let tmpKey = localId ident level
      let pairs = Array.zip names args
      accArg <- map snd (Array.find (\(Tuple n _) -> n == accumulator) pairs)
      guard (local tmpKey accArg)
      guard (all (\(Tuple n arg) -> n == accumulator || not (usesLocal ident level arg)) pairs)
      pure { args, accExpr: boundVal }
    _ -> Nothing

recognizeTwoCalls
  :: (TcoExpr -> Boolean)
  -> Array String
  -> String
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> Maybe Recurrence
recognizeTwoCalls self names accumulator exitCond filterCond yesCall noCall = do
  yesArgs <- selfArgs self yesCall
  noArgs <- selfArgs self noCall
  guard (Array.length yesArgs == Array.length names && Array.length noArgs == Array.length names)
  let yesPairs = Array.zip names yesArgs
      noPairs = Array.zip names noArgs
  yesCounter <- findCounter accumulator yesPairs
  noCounter <- findCounter accumulator noPairs
  guard (yesCounter.counter == noCounter.counter && yesCounter.isUp == noCounter.isUp && yesCounter.step == noCounter.step)
  let invariantsYes = collectInvariants yesCounter.counter accumulator yesPairs
      invariantsNo = collectInvariants noCounter.counter accumulator noPairs
  guard (invariantsYes == invariantsNo && Set.size invariantsYes == Array.length names - 2)
  kind <- recognizeCondition yesCounter.counter yesCounter.isUp yesCounter.step invariantsYes exitCond
  let goVar n = n <> "_loop"
  filter <- SCEV.recognizeFilter yesCounter.counter invariantsYes goVar filterCond
  yesAccArg <- map snd (Array.find (\(Tuple n _) -> n == accumulator) yesPairs)
  noAccArg <- map snd (Array.find (\(Tuple n _) -> n == accumulator) noPairs)
  fTrue <- recognizeLinearUpdate yesCounter.counter accumulator invariantsYes yesAccArg
  fFalse <- recognizeLinearUpdate yesCounter.counter accumulator invariantsYes noAccArg
  let update = SCEV.Conditional filter fTrue fFalse
      usedParams = collectUsedParams invariantsYes update
  pure
    { counter: yesCounter.counter
    , accumulator
    , kind
    , step: yesCounter.step
    , update
    , usedParams
    , reads: []
    }

selfArgs :: (TcoExpr -> Boolean) -> TcoExpr -> Maybe (Array TcoExpr)
selfArgs self expr = case syntax expr of
  Syn.App target args | self target -> Just (NEA.toArray args)
  Syn.UncurriedApp target args | self target -> Just args
  _ -> Nothing

collectInvariants :: String -> String -> Array (Tuple String TcoExpr) -> Set String
collectInvariants counter accumulator pairs =
  Set.fromFoldable $ Array.mapMaybe (\(Tuple n arg) ->
    if n /= counter && n /= accumulator && local n arg then Just n else Nothing) pairs

recognizeAccExpr
  :: String
  -> String
  -> Set String
  -> Int
  -> TcoExpr
  -> Maybe { update :: SCEV.StepUpdate, extraReads :: Array TcoExpr }
recognizeAccExpr counter accumulator invariants readBudget accArg = case syntax accArg of
  -- Conditional accumulator (`if filterCond then acc + f1 else acc + f2`)
  Syn.Branch arms fallback -> case NEA.toArray arms of
    [ Pair filterCond yesExpr ] -> do
      let goVar n = n <> "_loop"
      filter <- SCEV.recognizeFilter counter invariants goVar filterCond
      fTrue <- recognizeLinearUpdate counter accumulator invariants yesExpr
      fFalse <- recognizeLinearUpdate counter accumulator invariants fallback
      pure { update: SCEV.Conditional filter fTrue fFalse, extraReads: [] }
    _ -> Nothing
  -- Unconditional accumulator with optional strict reads inside constant operand
  Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
    | local accumulator left -> do
        suffix <- strictReads readBudget right
        contrib <- SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") suffix.body
        pure { update: SCEV.Unconditional contrib, extraReads: suffix.reads }
    | local accumulator right -> do
        suffix <- strictReads readBudget left
        contrib <- SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") suffix.body
        pure { update: SCEV.Unconditional contrib, extraReads: suffix.reads }
  Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right)
    | local accumulator left -> do
        suffix <- strictReads readBudget right
        contrib <- SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") suffix.body >>= SCEV.negateLinear
        pure { update: SCEV.Unconditional contrib, extraReads: suffix.reads }
  _ -> Nothing

recognizeLinearUpdate :: String -> String -> Set String -> TcoExpr -> Maybe SCEV.LinearContrib
recognizeLinearUpdate counter accumulator invariants expr
  | local accumulator expr = Just (SCEV.zeroLinear false)
  | otherwise = case syntax expr of
      Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
        | local accumulator left -> SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") right
        | local accumulator right -> SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") left
      Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right)
        | local accumulator left -> SCEV.recognizeLinear counter invariants (\n -> n <> "_loop") right >>= SCEV.negateLinear
      _ -> Nothing

collectUsedParams :: Set String -> SCEV.StepUpdate -> Array String
collectUsedParams invariants update =
  let
    varNamesInLinear c = case c.varTerm of
      Just vt -> [ stripLoopSuffix vt.var ]
      Nothing -> []
    varNamesInFilter f = Array.mapMaybe (\c -> case c of
      SCEV.LowerBound (SCEV.BoundVar v) _ -> Just (stripLoopSuffix v)
      SCEV.UpperBound (SCEV.BoundVar v) _ -> Just (stripLoopSuffix v)
      _ -> Nothing) f.constraints
    raw = case update of
      SCEV.Unconditional c -> varNamesInLinear c
      SCEV.Conditional f t e -> varNamesInFilter f <> varNamesInLinear t <> varNamesInLinear e
  in Array.nub (Array.filter (\n -> Set.member n invariants) raw)

stripLoopSuffix :: String -> String
stripLoopSuffix s = case String.stripSuffix (String.Pattern "_loop") s of
  Just base -> base
  Nothing -> s

findCounter :: String -> Array (Tuple String TcoExpr) -> Maybe { counter :: String, isUp :: Boolean, step :: Int }
findCounter accumulator pairs =
  let
    positiveStep e = do
      s <- intLiteral e
      guard (s >= 1 && s <= top)
      pure s
    candidates = Array.mapMaybe (\(Tuple n arg) ->
      if n == accumulator then Nothing
      else case syntax arg of
        Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right)
          | local n left -> (\step -> { counter: n, isUp: false, step }) <$> positiveStep right
        Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
          | local n left -> (\step -> { counter: n, isUp: true, step }) <$> positiveStep right
          | local n right -> (\step -> { counter: n, isUp: true, step }) <$> positiveStep left
        _ -> Nothing) pairs
  in case candidates of
    [ single ] -> Just single
    _ -> Nothing

recognizeCondition :: String -> Boolean -> Int -> Set String -> TcoExpr -> Maybe LoopKind
recognizeCondition counter isUp step invariants expr = case syntax expr of
  Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd op) left right) ->
    let
      boundOf e = case intLiteral e of
        Just k | k >= bottom && k <= top -> Just (BoundConst k)
        _ -> do
          p <- localName e
          guard (Set.member p invariants)
          pure (BoundParam p)
    in if not isUp then case op of
      Syn.OpEq
        | local counter left -> DownEq <$> boundOf right
        | local counter right -> DownEq <$> boundOf left
        | otherwise -> Nothing
      Syn.OpLte
        | local counter left -> DownLte <$> boundOf right
        | otherwise -> Nothing
      Syn.OpGte
        | local counter right -> DownLte <$> boundOf left
        | otherwise -> Nothing
      Syn.OpLt
        | local counter left -> DownLt <$> boundOf right
        | otherwise -> Nothing
      Syn.OpGt
        | local counter right -> DownLt <$> boundOf left
        | otherwise -> Nothing
      _ -> Nothing
    else case op of
      Syn.OpEq ->
        let
          -- Keep constant non-positive targets out of `UpEq` when step == 1
          -- only if invalid; positive/signed targets are guarded by `counter < b`.
          eqBound e = case boundOf e of
            Just (BoundConst k) | k <= 0 && step == 1 -> Nothing
            other -> UpEq <$> other
        in if local counter left then eqBound right
          else if local counter right then eqBound left
          else Nothing
      Syn.OpGte
        | local counter left -> UpGte <$> boundOf right
        | otherwise -> Nothing
      Syn.OpLte
        | local counter right -> UpGte <$> boundOf left
        | otherwise -> Nothing
      Syn.OpGt
        | local counter left -> UpGt <$> boundOf right
        | otherwise -> Nothing
      Syn.OpLt
        | local counter right -> UpGt <$> boundOf left
        | otherwise -> Nothing
      _ -> Nothing
  _ -> Nothing

-- Match the whole suffix, including every local level, before discarding a
-- binding. Locals, projections and arbitrary initializers keep the old loop.
strictReads :: Int -> TcoExpr -> Maybe { reads :: Array TcoExpr, body :: TcoExpr }
strictReads remaining expression = case syntax expression of
  Syn.Let ident level value body -> do
    guard (remaining > 0)
    case syntax value of
      Syn.Var _ -> pure unit
      _ -> Nothing
    guard (not (usesLocal ident level body))
    suffix <- strictReads (remaining - 1) body
    pure { reads: Array.cons value suffix.reads, body: suffix.body }
  _ -> Just { reads: [], body: expression }

usesLocal :: Maybe Ident -> Syn.Level -> TcoExpr -> Boolean
usesLocal ident level (TcoExpr _ value) = case value of
  Syn.Local name at -> ident == name && level == at
  _ -> any (usesLocal ident level) value

-- Translate each demand normally so its representation and any strict
-- conversion remain intact. Never inherit the recurrence's Int result type.
emitReads :: TranslateExpr -> ExprContext -> Array TcoExpr -> Array GoExpr
emitReads translate context values =
  (foldl emit { next: 0, statements: [] } (Array.filter (not <<< isPureUnitRead) values)).statements
  where
  emit acc value =
    let result = translate (childContext context Nothing) acc.next value
    in { next: result.nextId
       , statements: acc.statements <> flattenStmts result.stmts <> [ GoMutate "_" result.expr ]
       }

syntax :: TcoExpr -> BackendSyntax TcoExpr
syntax (TcoExpr _ value) = case value of
  Syn.Typed _ inner -> syntax inner
  _ -> value

localName :: TcoExpr -> Maybe String
localName expr = case syntax expr of
  Syn.Local ident level -> Just (localId ident level)
  _ -> Nothing

local :: String -> TcoExpr -> Boolean
local name expr = localName expr == Just name

intLiteral :: TcoExpr -> Maybe Int
intLiteral expr = case syntax expr of
  Syn.Lit (LitInt value) -> Just value
  _ -> Nothing

globalTarget :: String -> String -> TcoExpr -> Boolean
globalTarget moduleName name expr = case syntax expr of
  Syn.Var (Qualified (Just owner) (Ident ident)) ->
    String.replaceAll (String.Pattern ".") (String.Replacement "_") (unwrap owner) == moduleName
      && sanitizeName ident == name
  _ -> false

localTarget :: LocalEnv -> String -> TcoExpr -> Boolean
localTarget bound name expr = case localName expr >>= flip Map.lookup bound of
  Just binding -> binding.name == name
  Nothing -> false

cast :: String -> GoExpr -> GoExpr
cast name value = GoCall (GoVar name) [ value ]

integer :: Int -> GoExpr
integer = cast "int64" <<< GoInt

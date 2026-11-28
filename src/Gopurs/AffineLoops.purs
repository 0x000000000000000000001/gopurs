module Gopurs.AffineLoops (wrap, hot, globalTarget, localTarget) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.ExprContext (ExprContext, LocalEnv, TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), sanitizeName)
import Gopurs.GoFunctions (Parameters)
import Gopurs.RecordAffineLoops as RecordAffineLoops
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data Increment
  = Constant Int
  | InvariantParam String

data BoundExpr
  = BoundConst Int
  | BoundParam String

data LoopKind
  = DownEqZero
  | DownLteZero
  | UpEq BoundExpr
  | UpGte BoundExpr
  | UpGt BoundExpr

type Recurrence =
  { counter :: String
  , accumulator :: String
  , kind :: LoopKind
  , increment :: Increment
  , reads :: Array TcoExpr
  }

-- Match the complete pure recurrence before changing its execution count. The
-- original loop remains the fallback for zero, negative and wide entry values.
-- Supports countdown (`n == 0`, `n <= 0`, `n < 1`), count-up (`i == limit`,
-- `i >= limit`, `i > limit`), constant literal deltas, and loop-invariant Int
-- parameters (for limit and/or delta).
wrap :: TranslateExpr -> ExprContext -> (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> GoExpr
wrap translate context self params result body original = case recognize self params body of
  Just recurrence | result == TypeInt64 ->
    let
      counter = GoVar (recurrence.counter <> "_loop")
      accumulator = GoVar (recurrence.accumulator <> "_loop")
      { admitted: loopAdmitted, countExpr, earlyZero } = loopGuards counter recurrence.kind
      admitted = GoBinOp "&&" loopAdmitted (signed32 accumulator)
      total = GoBinOp "+" accumulator (incrementSum countExpr recurrence.increment)
      value = cast "int64" (cast "int32" total)
      bodyStmts = case earlyZero of
        Just zeroCond ->
          [ GoIfElse zeroCond [ GoReturn accumulator ] []
          , GoIfElse admitted (emitReads translate context recurrence.reads <> [ GoReturn value ]) []
          , original
          ]
        Nothing ->
          [ GoIfElse admitted (emitReads translate context recurrence.reads <> [ GoReturn value ]) []
          , original
          ]
    in GoBlock bodyStmts
  _ -> RecordAffineLoops.wrap self params result body original

-- A small wrapper stays under Go's inline budget (cost <= 80) while the
-- complete original loop stays out-of-line as a cold helper. Because n >= 1
-- executes at least one IntAdd narrowing, modulo-2^32 two's-complement
-- arithmetic is exact for every int64 seed and delta.
hot :: TranslateExpr -> ExprContext -> (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> Maybe GoExpr
hot translate context self params result body fallback = case recognize self params body of
  Just { counter: counterName, accumulator: accName, kind, increment, reads }
    | result == TypeInt64 ->
      let
        observableReads = Array.filter (not <<< isPureUnitRead) reads
      in if Array.length observableReads <= 2 then
        let
          counter = GoVar (counterName <> "_loop")
          accumulator = GoVar (accName <> "_loop")
          readStmts = emitReads translate context observableReads
        in case kind of
          DownEqZero ->
            let
              admitted = GoBinOp "<" (cast "uint64" (GoBinOp "-" counter (GoInt 1))) (GoInt top)
              total = GoBinOp "+" accumulator (incrementSum counter increment)
              value = cast "int64" (cast "int32" total)
            in Just (GoBlock [ GoIfElse admitted (readStmts <> [ GoReturn value ]) [], GoReturn fallback ])
          DownLteZero ->
            let
              admitted = GoBinOp "<" (cast "uint64" (GoBinOp "-" counter (GoInt 1))) (GoInt top)
              total = GoBinOp "+" accumulator (incrementSum counter increment)
              value = cast "int64" (cast "int32" total)
            in Just (GoBlock
              [ GoIfElse (GoBinOp "<=" counter (integer 0)) [ GoReturn accumulator ] []
              , GoIfElse admitted (readStmts <> [ GoReturn value ]) []
              , GoReturn fallback
              ])
          _ ->
            let
              { admitted, countExpr, earlyZero } = loopGuards counter kind
              total = GoBinOp "+" accumulator (incrementSum countExpr increment)
              value = cast "int64" (cast "int32" total)
              early = case earlyZero of
                Just zeroCond -> [ GoIfElse zeroCond [ GoReturn accumulator ] [] ]
                Nothing -> []
            in Just (GoBlock (early <> [ GoIfElse admitted (readStmts <> [ GoReturn value ]) [], GoReturn fallback ]))
      else Nothing
  _ -> Nothing

loopGuards :: GoExpr -> LoopKind -> { admitted :: GoExpr, countExpr :: GoExpr, earlyZero :: Maybe GoExpr }
loopGuards counter = case _ of
  DownEqZero ->
    { admitted: GoBinOp "&&" (GoBinOp ">" counter (integer 0)) (GoBinOp "<=" counter (integer top))
    , countExpr: counter
    , earlyZero: Nothing
    }
  DownLteZero ->
    { admitted: GoBinOp "&&" (GoBinOp ">" counter (integer 0)) (GoBinOp "<=" counter (integer top))
    , countExpr: counter
    , earlyZero: Just (GoBinOp "<=" counter (integer 0))
    }
  UpEq bound ->
    let lim = boundGoExpr bound
        cnt = GoBinOp "-" lim counter
        admitted = GoBinOp "&&" (GoBinOp "&&" (signed32 counter) (signed32 lim)) (GoBinOp "<" counter lim)
    in { admitted, countExpr: cnt, earlyZero: Just (GoBinOp "==" counter lim) }
  UpGte bound ->
    let lim = boundGoExpr bound
        cnt = GoBinOp "-" lim counter
        admitted = GoBinOp "&&" (GoBinOp "&&" (signed32 counter) (signed32 lim)) (GoBinOp "<" counter lim)
    in { admitted, countExpr: cnt, earlyZero: Just (GoBinOp ">=" counter lim) }
  UpGt bound ->
    let lim = boundGoExpr bound
        cnt = GoBinOp "+" (GoBinOp "-" lim counter) (integer 1)
        -- Require lim < MaxInt32 so the final `counter + 1` exits without int32 wrap.
        admitted = GoBinOp "&&" (GoBinOp "&&" (signed32 counter) (GoBinOp "&&" (signed32 lim) (GoBinOp "<" lim (integer top)))) (GoBinOp "<=" counter lim)
    in { admitted, countExpr: cnt, earlyZero: Just (GoBinOp ">" counter lim) }

boundGoExpr :: BoundExpr -> GoExpr
boundGoExpr = case _ of
  BoundConst k -> integer k
  BoundParam name -> GoVar (name <> "_loop")

signed32 :: GoExpr -> GoExpr
signed32 value = GoBinOp "==" value (cast "int64" (cast "int32" value))

isPureUnitRead :: TcoExpr -> Boolean
isPureUnitRead expr = case syntax expr of
  Syn.Var (Qualified (Just (ModuleName "Data.Unit")) (Ident "unit")) -> true
  _ -> false

recognize :: (TcoExpr -> Boolean) -> Parameters -> TcoExpr -> Maybe Recurrence
recognize self params body = do
  guard (Array.length params >= 2)
  guard (all (\(Tuple _ ty) -> ty == TypeInt64) params)
  let names = map fst params
  guard (Array.length (Array.nub names) == Array.length names)
  branch <- case syntax body of
    Syn.Branch branches step -> case NEA.toArray branches of
      [ Pair condition seed ] -> Just { condition, seed, step }
      _ -> Nothing
    _ -> Nothing
  accumulator <- localName branch.seed
  guard (Array.elem accumulator names)
  prefix <- strictReads 64 branch.step
  args <- case syntax prefix.body of
    Syn.App target args | self target -> Just (NEA.toArray args)
    Syn.UncurriedApp target args | self target -> Just args
    _ -> Nothing
  guard (Array.length args == Array.length params)
  let pairs = Array.zip names args
  accArg <- map snd (Array.find (\(Tuple n _) -> n == accumulator) pairs)
  -- Identify counter and invariant parameters from the recursive call arguments.
  { counter, isUp } <- findCounter accumulator pairs
  let invariants :: Set String
      invariants = Set.fromFoldable $ Array.mapMaybe (\(Tuple n arg) ->
        if n /= counter && n /= accumulator && local n arg then Just n else Nothing) pairs
  -- Every parameter other than counter and accumulator must be loop-invariant.
  guard (Set.size invariants == Array.length params - 2)
  kind <- recognizeCondition counter isUp invariants branch.condition
  operand <- case syntax accArg of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
      | local accumulator left -> Just right
      | local accumulator right -> Just left
    _ -> Nothing
  -- Closed scalar evaluation may retain strict reads inside the increment
  -- operand. The other operand and counter update are already proven pure;
  -- these demands therefore follow the step prefix in either argument order.
  suffix <- strictReads (64 - Array.length prefix.reads) operand
  increment <- case intLiteral suffix.body of
    Just constant | constant >= bottom && constant <= top -> Just (Constant constant)
    _ -> do
      paramName <- localName suffix.body
      guard (Set.member paramName invariants)
      pure (InvariantParam paramName)
  pure { counter, accumulator, kind, increment, reads: prefix.reads <> suffix.reads }

findCounter :: String -> Array (Tuple String TcoExpr) -> Maybe { counter :: String, isUp :: Boolean }
findCounter accumulator pairs =
  let
    candidates = Array.mapMaybe (\(Tuple n arg) ->
      if n == accumulator then Nothing
      else case syntax arg of
        Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right)
          | local n left && literal 1 right -> Just { counter: n, isUp: false }
        Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
          | (local n left && literal 1 right) || (literal 1 left && local n right) -> Just { counter: n, isUp: true }
        _ -> Nothing) pairs
  in case candidates of
    [ single ] -> Just single
    _ -> Nothing

recognizeCondition :: String -> Boolean -> Set String -> TcoExpr -> Maybe LoopKind
recognizeCondition counter isUp invariants expr = case syntax expr of
  Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd op) left right) ->
    if not isUp then case op of
      Syn.OpEq | (local counter left && literal 0 right) || (literal 0 left && local counter right) ->
        Just DownEqZero
      Syn.OpLte | local counter left && literal 0 right -> Just DownLteZero
      Syn.OpGte | literal 0 left && local counter right -> Just DownLteZero
      Syn.OpLt | local counter left && literal 1 right -> Just DownLteZero
      Syn.OpGt | literal 1 left && local counter right -> Just DownLteZero
      _ -> Nothing
    else
      let
        boundOf e = case intLiteral e of
          Just k | k >= bottom && k <= top -> Just (BoundConst k)
          _ -> do
            p <- localName e
            guard (Set.member p invariants)
            pure (BoundParam p)
      in case op of
        Syn.OpEq ->
          let eqBound e = case boundOf e of
                Just (BoundConst k) | k <= 0 -> Nothing
                other -> UpEq <$> other
          in if local counter left then eqBound right
            else if local counter right then eqBound left
            else Nothing
        Syn.OpGte ->
          if local counter left then UpGte <$> boundOf right else Nothing
        Syn.OpLte ->
          if local counter right then UpGte <$> boundOf left else Nothing
        Syn.OpGt ->
          if local counter left then UpGt <$> boundOf right else Nothing
        Syn.OpLt ->
          if local counter right then UpGt <$> boundOf left else Nothing
        _ -> Nothing
  _ -> Nothing

incrementSum :: GoExpr -> Increment -> GoExpr
incrementSum countExpr = case _ of
  Constant value -> GoBinOp "*" countExpr (integer value)
  InvariantParam name -> GoBinOp "*" countExpr (GoVar (name <> "_loop"))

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

literal :: Int -> TcoExpr -> Boolean
literal value expr = intLiteral expr == Just value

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

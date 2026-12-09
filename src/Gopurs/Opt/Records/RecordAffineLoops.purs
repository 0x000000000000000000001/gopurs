-- Collapse pure countdown and count-up recurrences over immutable native
-- records. The complete update tree is proved before changing the number of
-- iterations. Supports `n == 0`, `n <= 0`, `n < 1`, ascending loops to a
-- constant or invariant parameter limit, and constant or invariant-parameter
-- field increments.
module Gopurs.Opt.Records.RecordAffineLoops (wrap, hot, flatAdditive, additiveTotal) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), recordFieldName)
import Gopurs.Ast.GoFunctions (Parameters)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Literal(..), Prop(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data Delta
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

data Change = Keep | Fields GoType (Array (Tuple String Change)) | Add Delta

type Recurrence =
  { counter :: String
  , record :: String
  , kind :: LoopKind
  , changes :: Change
  }

wrap :: (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> GoExpr
wrap self params result body original = case recognize self params result body of
  Just recurrence ->
    let counter = GoVar (recurrence.counter <> "_loop")
        record = GoVar (recurrence.record <> "_loop")
        { admitted, countExpr, earlyZero } = loopGuards counter recurrence.kind
        updated = emit countExpr record recurrence.changes
        stmts = case earlyZero of
          Just zeroCond ->
            [ GoIfElse zeroCond [ GoReturn record ] []
            , GoIfElse admitted [ GoReturn updated ] []
            , original
            ]
          Nothing ->
            [ GoIfElse admitted [ GoReturn updated ] []
            , original
            ]
    in GoBlock stmts
  Nothing -> original

-- A small native wrapper can inline at its callers while the complete old
-- worker remains the cold fallback. Only one flat field and a cheap constant
-- delta on a countdown loop are admitted; nested updates and larger expressions
-- keep their layout.
hot :: (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> GoExpr -> Maybe GoExpr
hot self params result body fallback = do
  recurrence <- recognize self params result body
  Tuple field delta <- case recurrence.changes of
    Fields _ [ Tuple field (Add (Constant delta)) ] | delta >= (-1) && delta <= 1 -> Just (Tuple field delta)
    _ -> Nothing
  let counter = GoVar (recurrence.counter <> "_loop")
      recordName = recurrence.record <> "_loop"
      record = GoVar recordName
      previous = GoRecordFieldAccess record field
      value = if delta == 0 then previous else GoBinOp (if delta == 1 then "+" else "-") previous counter
      admitted = GoBinOp "<" (GoBinOp "-" (GoCall (GoVar "uint64") [ counter ]) (GoInt 1)) (GoInt top)
  case recurrence.kind of
    DownEqZero ->
      pure (GoBlock
        [ GoIfElse admitted [ GoMutate (recordName <> "." <> recordFieldName field) (narrow value), GoReturn record ] []
        , GoReturn fallback
        ])
    DownLteZero ->
      pure (GoBlock
        [ GoIfElse (GoBinOp "<=" counter (integer 0)) [ GoReturn record ] []
        , GoIfElse admitted [ GoMutate (recordName <> "." <> recordFieldName field) (narrow value), GoReturn record ] []
        , GoReturn fallback
        ])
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
        admitted = GoBinOp "&&" (GoBinOp "&&" (signed32 counter) (GoBinOp "&&" (signed32 lim) (GoBinOp "<" lim (integer top)))) (GoBinOp "<=" counter lim)
    in { admitted, countExpr: cnt, earlyZero: Just (GoBinOp ">" counter lim) }

boundGoExpr :: BoundExpr -> GoExpr
boundGoExpr = case _ of
  BoundConst k -> integer k
  BoundParam name -> GoVar (name <> "_loop")

signed32 :: GoExpr -> GoExpr
signed32 value = GoBinOp "==" value (narrow value)

recognize :: (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> Maybe Recurrence
recognize self params result body = do
  guard (Array.length params >= 2)
  recTy <- case result of
    TypeRecord _ -> Just result
    _ -> Nothing
  let names = map fst params
  guard (Array.length (Array.nub names) == Array.length names)
  branch <- case syntax body of
    Syn.Branch branches step -> case NEA.toArray branches of
      [ Pair condition seed ] -> Just { condition, seed, step }
      _ -> Nothing
    _ -> Nothing
  record <- localName branch.seed
  guard (Array.any (\(Tuple n ty) -> n == record && ty == recTy) params)
  -- All parameters other than the record itself must be Int64.
  guard (Array.all (\(Tuple n ty) -> n == record || ty == TypeInt64) params)
  arguments <- case syntax branch.step of
    Syn.App target args | self target -> Just (NEA.toArray args)
    Syn.UncurriedApp target args | self target -> Just args
    _ -> Nothing
  guard (Array.length arguments == Array.length params)
  let pairs = Array.zip names arguments
  nextRecord <- map snd (Array.find (\(Tuple n _) -> n == record) pairs)
  { counter, isUp } <- findCounter record pairs
  let invariants :: Set String
      invariants = Set.fromFoldable $ Array.mapMaybe (\(Tuple n arg) ->
        if n /= counter && n /= record && local n arg then Just n else Nothing) pairs
  guard (Set.size invariants == Array.length params - 2)
  kind <- recognizeCondition counter isUp invariants branch.condition
  changes <- recordChanges invariants record [] recTy nextRecord
  pure { counter, record, kind, changes }

findCounter :: String -> Array (Tuple String TcoExpr) -> Maybe { counter :: String, isUp :: Boolean }
findCounter record pairs =
  let
    candidates = Array.mapMaybe (\(Tuple n arg) ->
      if n == record then Nothing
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

-- Every updated leaf reads its own previous value. Cross-field dependencies,
-- calls, effects, duplicate updates and layout changes retain the original loop.
-- Unchanged fields are copied by value, including any borrowed references.
recordChanges :: Set String -> String -> Array String -> GoType -> TcoExpr -> Maybe Change
recordChanges invariants record path ty expression
  | recordPath record expression == Just path = Just Keep
  | otherwise = case ty, syntax expression of
      recordType@(TypeRecord fields), Syn.Update source props -> do
        guard (recordPath record source == Just path)
        let keys = map (\(Prop key _) -> key) props
        guard (Array.length (Array.nub keys) == Array.length keys)
        guard (Array.length (Array.nub (map fst fields)) == Array.length fields)
        updates <- traverse (\(Prop key value) -> do
          Tuple _ fieldType <- Array.find (\(Tuple label _) -> label == key) fields
          change <- recordChanges invariants record (Array.snoc path key) fieldType value
          pure (Tuple key change)) props
        pure (Fields recordType updates)
      TypeInt64, Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right)
        | recordPath record left == Just path -> Add <$> increment invariants right
        | recordPath record right == Just path -> Add <$> increment invariants left
      _, _ -> Nothing

increment :: Set String -> TcoExpr -> Maybe Delta
increment invariants expression = case syntax expression of
  Syn.Lit (LitInt value) | value >= bottom && value <= top -> Just (Constant value)
  Syn.Local ident level ->
    let name = localId ident level
    in if Set.member name invariants then Just (InvariantParam name) else Nothing
  _ -> Nothing

emit :: GoExpr -> GoExpr -> Change -> GoExpr
emit counter original = case _ of
  Keep -> original
  Fields ty fields -> GoRecordUpdateNative ty original
    (map (\(Tuple key change) -> Tuple key (emit counter (GoRecordFieldAccess original key) change)) fields)
  Add delta ->
    -- At least one IntAdd executes on the admitted path. Signed int64 wrap
    -- modulo 2^64 followed by int32 narrowing is exact modulo 2^32 for all
    -- seeds and deltas (including negative constants and noncanonical inputs).
    narrow (GoBinOp "+" (narrow original) (total counter delta))

total :: GoExpr -> Delta -> GoExpr
total count = case _ of
  Constant value -> GoBinOp "*" count (integer value)
  InvariantParam name -> GoBinOp "*" count (GoVar (name <> "_loop"))

syntax :: TcoExpr -> BackendSyntax TcoExpr
syntax (TcoExpr _ value) = case value of
  Syn.Typed _ inner -> syntax inner
  Syn.TypeApp inner _ -> syntax inner
  _ -> value

localName :: TcoExpr -> Maybe String
localName expression = case syntax expression of
  Syn.Local ident level -> Just (localId ident level)
  _ -> Nothing

local :: String -> TcoExpr -> Boolean
local name expression = localName expression == Just name

recordPath :: String -> TcoExpr -> Maybe (Array String)
recordPath root expression = case syntax expression of
  Syn.Local ident level | localId ident level == root -> Just []
  Syn.Accessor source (Syn.GetProp key) -> map (flip Array.snoc key) (recordPath root source)
  _ -> Nothing

intLiteral :: TcoExpr -> Maybe Int
intLiteral expression = case syntax expression of
  Syn.Lit (LitInt value) -> Just value
  _ -> Nothing

literal :: Int -> TcoExpr -> Boolean
literal value expression = intLiteral expression == Just value

narrow :: GoExpr -> GoExpr
narrow value = GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ value ] ]

integer :: Int -> GoExpr
integer value = GoCall (GoVar "int64") [ GoInt value ]

-- Ephemeral consumers reuse this complete recurrence proof. No imported ABI
-- or usage count establishes the meaning of an arbitrary record function.
flatAdditive :: (TcoExpr -> Boolean) -> Parameters -> GoType -> TcoExpr -> Maybe { keys :: Array String, deltas :: Array Int, counterFirst :: Boolean }
flatAdditive self params result body = do
  recurrence <- recognize self params result body
  guard (case recurrence.kind of
    DownEqZero -> true
    _ -> false)
  guard (Array.length params == 2)
  fields <- case result of
    TypeRecord fields | Array.all (\(Tuple _ ty) -> ty == TypeInt64) fields -> Just fields
    _ -> Nothing
  changes <- case recurrence.changes of
    Fields _ changes | not (Array.null changes) -> Just changes
    _ -> Nothing
  deltas <- traverse (\(Tuple _ change) -> case change of
    Add (Constant delta) -> Just delta
    _ -> Nothing) changes
  pure { keys: map fst fields, deltas, counterFirst: case params of
    [ Tuple _ TypeInt64, _ ] -> true
    _ -> false }

additiveTotal :: GoExpr -> Array Int -> GoExpr
additiveTotal counter deltas =
  let
    summed = foldl (+) 0 deltas
  in
    if summed == 0 then GoInt 0
    else if summed == 1 then counter
    else if summed == (-1) then GoPrefixOp "-" counter
    else GoBinOp "*" counter (integer summed)

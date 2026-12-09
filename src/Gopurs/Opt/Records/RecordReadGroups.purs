module Gopurs.Opt.Records.RecordReadGroups (optimize, declaration) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Records.RecordShapeGuard as RecordShapeGuard

type Reads = { source :: Maybe String, keys :: Array String, variables :: Array String }

-- This pass runs after TAST-driven lowering. Only native Int operations and
-- their scalar leaves are admitted; an IntVal projection is the already chosen
-- Value -> Int representation, not an inference that arbitrary calls are pure.
-- Match the whole arithmetic tree before visiting children, so its fallback
-- remains exactly the original expression and is never optimized recursively.
optimize :: GoExpr -> GoExpr
optimize expression = case expression of
  GoCall (GoFuncBlock [ Tuple p TypeValue ] _ TypeInt64) [ GoVar _ ]
    | String.indexOf (Pattern "recordReadGroup") p == Just 0 -> expression
  _ -> case grouped expression of
    Just result -> result
    Nothing -> case groupedClosed expression of
      Just result -> result
      Nothing -> children optimize expression

declaration :: GoDecl -> GoDecl
declaration = case _ of
  GoCachedValue binding -> GoCachedValue (binding { expression = optimize binding.expression })
  GoFunctionDecl function -> GoFunctionDecl (function { body = optimize function.body })
  GoInitDecl name expression -> GoInitDecl name (optimize expression)
  other -> other

grouped :: GoExpr -> Maybe GoExpr
grouped original = do
  guard (case original of
    GoCall (GoVar "int64") [ _ ] -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") operation) [ _, _ ] ->
      Array.elem operation intReadGroupOps
    _ -> false)
  reads <- scalar original
  source <- reads.source
  let keys = Array.sort (Array.nub reads.keys)
  guard (Array.length reads.keys >= 2)
  let
    prefix = fresh "recordReadGroup" reads.variables
    input = prefix <> "_input"
  pure (rawGo
    ("func(" <> input <> " gopurs_runtime.Value) int64 {\n"
      <> RecordShapeGuard.integerReads prefix input keys (\values ->
        "return " <> printGoExpr (additions (replace source keys values original)))
      <> "return " <> printGoExpr original <> "\n}(" <> source <> ")"))

fresh :: String -> Array String -> String
fresh prefix variables = if Array.any (\suffix -> Array.elem (prefix <> suffix) variables)
  [ "_input", "_data", "_keys", "_value0", "_value1" ]
  then fresh (prefix <> "_") variables else prefix

empty :: Reads
empty = { source: Nothing, keys: [], variables: [] }

intReadGroupOps :: Array String
intReadGroupOps =
  [ "IntAdd", "IntSub", "IntMul", "IntDiv", "IntMod", "IntDivPos64", "IntModPos64"
  , "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr"
  ]

scalar :: GoExpr -> Maybe Reads
scalar = case _ of
  GoInt _ -> Just empty
  GoVar name -> Just (empty { variables = [ name ] })
  GoSelector (GoVar name) "IntVal" -> Just (empty { variables = [ name ] })
  GoSelector (GoRecordAccess (GoVar source) key) "IntVal" ->
    Just { source: Just source, keys: [ key ], variables: [ source ] }
  field@(GoRecordFieldAccess _ _) -> nativeField field
  GoCall (GoVar cast) [ value ] | cast == "int64" || cast == "int32" -> scalar value
  GoCall fn [ left, right ] | isGuardedMulFn fn -> do
    leftReads <- scalar left
    rightReads <- scalar right
    combine leftReads rightReads
  GoCall (GoSelector (GoVar "gopurs_runtime") operation) [ left, right ]
    | Array.elem operation intReadGroupOps -> do
        leftReads <- scalar left
        rightReads <- scalar right
        combine leftReads rightReads
  _ -> Nothing

isGuardedMulFn :: GoExpr -> Boolean
isGuardedMulFn = case _ of
  GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ] _ TypeInt64 -> true
  _ -> false

type ClosedReadKey =
  { source :: String
  , count :: String
  , keysExpr :: GoExpr
  }

type ClosedReads =
  { target :: Maybe ClosedReadKey
  , readCount :: Int
  , variables :: Array String
  }

emptyClosed :: ClosedReads
emptyClosed = { target: Nothing, readCount: 0, variables: [] }

matchClosedIntRead :: GoExpr -> Maybe { target :: ClosedReadKey, valField :: String, fieldName :: String }
matchClosedIntRead = case _ of
  GoSelector
    (GoCall
      (GoFuncBlock [ Tuple "_rec" TypeValue ]
        [ GoIfElse (GoRaw cond)
            [ GoRaw bodyStmt
            , GoIfElse (GoBinOp "==" lhs keysExpr)
                [ GoReturn retExpr ]
                []
            ]
            []
        , GoReturn (GoRecordAccess (GoVar "_rec") fieldName)
        ] TypeValue)
      [ GoVar source ])
    "IntVal" ->
      case lhs, retExpr of
        GoSelector (GoVar "_d") keysField, GoSelector (GoVar "_d") valField
          | Just count <- String.stripPrefix (Pattern "RecordKeys") keysField
          , cond.text == ("_rec.Type == gopurs_runtime.TypeRecord" <> count <> " && _rec.UnsafePtr != nil")
          , bodyStmt.text == ("_d := (*gopurs_runtime.RecordData" <> count <> ")(_rec.UnsafePtr)") ->
              Just { target: { source, count, keysExpr }, valField, fieldName }
        GoVar "_k", GoVar "_v"
          | cond.text == "(_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil" ->
              if bodyStmt.text == "_k, _v, _ := gopurs_runtime.RecordFields2(_rec)" then
                Just { target: { source, count: "2", keysExpr }, valField: "V0", fieldName }
              else if bodyStmt.text == "_k, _, _v := gopurs_runtime.RecordFields2(_rec)" then
                Just { target: { source, count: "2", keysExpr }, valField: "V1", fieldName }
              else Nothing
        _, _ -> Nothing
  _ -> Nothing

closedScalar :: GoExpr -> Maybe ClosedReads
closedScalar expr = case matchClosedIntRead expr of
  Just { target } ->
    Just { target: Just target, readCount: 1, variables: [ target.source ] }
  Nothing -> case expr of
    GoInt _ -> Just emptyClosed
    GoVar name -> Just (emptyClosed { variables = [ name ] })
    GoSelector (GoVar name) "IntVal" -> Just (emptyClosed { variables = [ name ] })
    field@(GoRecordFieldAccess _ _) -> (\r -> emptyClosed { variables = r.variables }) <$> nativeField field
    GoCall (GoVar cast) [ value ] | cast == "int64" || cast == "int32" -> closedScalar value
    GoCall fn [ left, right ] | isGuardedMulFn fn -> do
      l <- closedScalar left
      r <- closedScalar right
      combineClosed l r
    GoCall (GoSelector (GoVar "gopurs_runtime") operation) [ left, right ]
      | Array.elem operation intReadGroupOps -> do
          l <- closedScalar left
          r <- closedScalar right
          combineClosed l r
    _ -> Nothing

combineClosed :: ClosedReads -> ClosedReads -> Maybe ClosedReads
combineClosed l r = do
  target <- case l.target, r.target of
    Nothing, t -> Just t
    t, Nothing -> Just t
    Just a, Just b | a == b -> Just (Just a)
    _, _ -> Nothing
  pure { target, readCount: l.readCount + r.readCount, variables: l.variables <> r.variables }

replaceClosed :: ClosedReadKey -> String -> String -> GoExpr -> GoExpr
replaceClosed target dataName prefix expr = case matchClosedIntRead expr of
  Just { target: found, valField } | found == target ->
    if target.count == "2" then
      GoVar (if valField == "V0" then prefix <> "_value0" else prefix <> "_value1")
    else
      GoSelector (GoSelector (GoVar dataName) valField) "IntVal"
  _ -> children (replaceClosed target dataName prefix) expr

fallbackClosed :: ClosedReadKey -> String -> GoExpr -> GoExpr
fallbackClosed target input expr = case matchClosedIntRead expr of
  Just { target: found, fieldName } | found == target ->
    GoSelector (GoRecordAccess (GoVar input) fieldName) "IntVal"
  _ -> children (fallbackClosed target input) expr

-- Group >= 2 interned closed-record Int projections on the same variable and shape
-- (including reading a subset of fields from a mixed-type 1..5-field record)
-- under a single pointer comparison against its interned RecordKeysN.
-- On shape mismatch, fall back directly to RecordGet without repeating redundant
-- inner shape-guard closures (keeping the IIFE well within Go's inlining budget).
groupedClosed :: GoExpr -> Maybe GoExpr
groupedClosed original = do
  guard (case original of
    GoCall (GoVar "int64") [ _ ] -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") operation) [ _, _ ] ->
      Array.elem operation intReadGroupOps
    GoCall fn [ _, _ ] | isGuardedMulFn fn -> true
    _ -> false)
  reads <- closedScalar original
  target <- reads.target
  guard (reads.readCount >= 2)
  let
    prefix = fresh "recordReadGroup" reads.variables
    input = prefix <> "_input"
    dataName = prefix <> "_data"
    keysName = prefix <> "_keys"
    val0 = prefix <> "_value0"
    val1 = prefix <> "_value1"
    fastBody = GoReturn (additions (replaceClosed target dataName prefix original))
    fallbackBody = GoReturn (fallbackClosed target input original)
    guardStmt =
      if target.count == "2" then
        GoIfElse
          (rawGo ("(" <> input <> ".Type == gopurs_runtime.TypeRecord2 || " <> input <> ".Type == gopurs_runtime.TypeRecord2Int32) && " <> input <> ".UnsafePtr != nil"))
          [ rawGo (keysName <> ", " <> val0 <> ", " <> val1 <> " := gopurs_runtime.RecordIntFields2(" <> input <> ")")
          , GoIfElse (GoBinOp "==" (GoVar keysName) target.keysExpr)
              [ fastBody ]
              []
          ]
          []
      else
        GoIfElse
          (rawGo (input <> ".Type == gopurs_runtime.TypeRecord" <> target.count <> " && " <> input <> ".UnsafePtr != nil"))
          [ rawGo (dataName <> " := (*gopurs_runtime.RecordData" <> target.count <> ")(" <> input <> ".UnsafePtr)")
          , GoIfElse (GoBinOp "==" (GoSelector (GoVar dataName) ("RecordKeys" <> target.count)) target.keysExpr)
              [ fastBody ]
              []
          ]
          []
  pure (GoCall (GoFuncBlock [ Tuple input TypeValue ] [ guardStmt, fallbackBody ] TypeInt64) [ GoVar target.source ])

nativeField :: GoExpr -> Maybe Reads
nativeField = case _ of
  GoVar name -> Just (empty { variables = [ name ] })
  GoRecordFieldAccess object _ -> nativeField object
  _ -> Nothing

combine :: Reads -> Reads -> Maybe Reads
combine left right = do
  source <- case left.source, right.source of
    Nothing, source -> Just source
    source, Nothing -> Just source
    Just a, Just b | a == b -> Just (Just a)
    _, _ -> Nothing
  pure { source, keys: left.keys <> right.keys, variables: left.variables <> right.variables }

replace :: String -> Array String -> Array GoExpr -> GoExpr -> GoExpr
replace source keys values expression = case expression of
  GoSelector (GoRecordAccess (GoVar object) key) "IntVal" | object == source ->
    case Array.elemIndex key keys of
      Just index -> case Array.index values index of
        Just value -> value
        Nothing -> expression
      Nothing -> expression
  _ -> children (replace source keys values) expression

-- IntAdd is addition modulo 2^32, including noncanonical Int64 leaves.
-- Inside this validated read-only region, connected additions need only their
-- outer narrowing. Other arithmetic keeps its original narrowing boundary;
-- in particular IntMul's JS Number rounding is never treated as ring multiply.
additions :: GoExpr -> GoExpr
additions expression = case expression of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ _, _ ] ->
    if constantAddition expression then expression
    else GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ chain expression ] ]
  _ -> children additions expression
  where
  chain value = case value of
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ left, right ] ->
      if constantAddition value then value else GoBinOp "+" (chain left) (chain right)
    other -> additions other

-- Go rejects an overflowing constant conversion instead of applying runtime
-- Int32 wrapping. Keep constant-only islands as runtime calls, including when
-- they are nested inside a larger addition with dynamic leaves.
constantAddition :: GoExpr -> Boolean
constantAddition = case _ of
  GoInt _ -> true
  GoCall (GoVar cast) [ value ] | cast == "int64" || cast == "int32" -> constantAddition value
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ left, right ] ->
    constantAddition left && constantAddition right
  _ -> false

-- Walk inside existing containers only. No expression is moved into or out of
-- a branch, binding, callback, loop or argument position. Opaque generated code
-- is intentionally left alone, including the complete original fallback.
children :: (GoExpr -> GoExpr) -> GoExpr -> GoExpr
children visit = case _ of
  GoCall function args -> GoCall (visit function) (map visit args)
  GoTypeApply function types -> GoTypeApply (visit function) types
  GoSelector object key -> GoSelector (visit object) key
  GoBlock values -> GoBlock (map visit values)
  GoReturn value -> GoReturn (visit value)
  GoAssign name value -> GoAssign name (visit value)
  GoRecordDict ty fields -> GoRecordDict ty (map field fields)
  GoRecordUpdateDict object fields -> GoRecordUpdateDict (visit object) (map field fields)
  GoRecordUpdateStatic object size fields fallback -> GoRecordUpdateStatic (visit object) size (map field fields) (map field fallback)
  GoRecordUpdateNative ty object fields -> GoRecordUpdateNative ty (visit object) (map field fields)
  GoIIFE name value body -> GoIIFE name (visit value) (visit body)
  GoLetRec bindings body -> GoLetRec (map field bindings) (visit body)
  GoRecordAccess object key -> GoRecordAccess (visit object) key
  GoStructAccess object key -> GoStructAccess (visit object) key
  GoRecordFieldAccess object key -> GoRecordFieldAccess (visit object) key
  GoRecordAccessStatic object size index -> GoRecordAccessStatic (visit object) size index
  GoConstructor tag name types args -> GoConstructor tag name types (map visit args)
  GoConstructorDict tag args -> GoConstructorDict tag (map visit args)
  GoConstructorAccess object name types index native -> GoConstructorAccess (visit object) name types index native
  GoBranch branches otherwise -> GoBranch (map (\(Tuple condition value) -> Tuple (visit condition) (visit value)) branches) (visit otherwise)
  GoBinOp operation left right -> GoBinOp operation (visit left) (visit right)
  GoPrefixOp operation value -> GoPrefixOp operation (visit value)
  GoTypeAssertion value ty -> GoTypeAssertion (visit value) ty
  GoIndex object index -> GoIndex (visit object) (visit index)
  GoBoxStructPointer name value -> GoBoxStructPointer name (visit value)
  GoBoxIntArray value -> GoBoxIntArray (visit value)
  GoUnboxIntArray value -> GoUnboxIntArray (visit value)
  GoFreshFilterArray value -> GoFreshFilterArray (visit value)
  GoFor condition body -> GoFor condition (map visit body)
  GoForRange condition body -> GoForRange condition (map visit body)
  GoMutate name value -> GoMutate name (visit value)
  GoIfElse condition yes no -> GoIfElse (visit condition) (map visit yes) (map visit no)
  GoFuncBlock params body ty -> GoFuncBlock params (map visit body) ty
  GoFuncLit params statements result ty -> GoFuncLit params (map visit statements) (visit result) ty
  GoStructValue name types fields -> GoStructValue name types (map visit fields)
  other -> other
  where
  field :: forall a. Tuple a GoExpr -> Tuple a GoExpr
  field (Tuple key value) = Tuple key (visit value)

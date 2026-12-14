module Gopurs.Opt.Linear.LinearList.Analysis.RangeFold
  ( HoistedDivisor
  , ScalarEnv
  , ScalarVal(..)
  , abstractions
  , collectTopFolders
  , collectTopFreshProducers
  , collectTopRangeProducers
  , compileScalar
  , consFields
  , extendLocalFolders
  , extendLocalProducers
  , extendLocalRanges
  , isEmpty
  , isField
  , isFreshListExpr
  , isHarmlessIntAdd
  , isSimpleInt
  , listCases
  , localGlobal
  , mentionsLevel
  , sameLocal
  , spine
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Either (Either(..))
import Data.Foldable (all, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.IrSyntax (annotation, arrow, strip)
import Gopurs.Opt.Linear.LinearList.Types (FoldLoop, FreshProducer, LinearCandidate, ListShape, LocalRef, RangeLoop, TopFolder, TopRangeProducer)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type ScalarVal = { expr :: GoExpr, goType :: GoType }

type ScalarEnv = Map.Map Level ScalarVal

type HoistedDivisor = { varName :: String, divisorExpr :: GoExpr }

type ScalarValOut = { expr :: GoExpr, goType :: GoType, divisors :: Array HoistedDivisor }

type Mode32 = { predParamLvl :: Level, outerEnv :: ScalarEnv }

abstractions :: NeutralExpr -> { args :: Array LocalRef, body :: NeutralExpr }
abstractions expr = case strip expr of
  Abs args body -> let next = abstractions body in { args: NEA.toArray args <> next.args, body: next.body }
  UncurriedAbs args body | not (Array.null args) ->
    let next = abstractions body in { args: args <> next.args, body: next.body }
  _ -> { args: [], body: expr }

spine :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
spine expr = case strip expr of
  App fn args -> let prior = spine fn in prior { args = prior.args <> NEA.toArray args }
  UncurriedApp fn args -> let prior = spine fn in prior { args = prior.args <> args }
  _ -> { head: expr, args: [] }

qualify :: ModuleName -> Qualified Ident -> Qualified Ident
qualify current (Qualified mbMod ident) = Qualified (Just (fromMaybe current mbMod)) ident

sameLocal :: LocalRef -> NeutralExpr -> Boolean
sameLocal (Tuple _ lvl) expr = case strip expr of
  Local _ found -> found == lvl
  _ -> false

localGlobal :: ModuleName -> NeutralExpr -> Maybe Ident
localGlobal current expr = case strip expr of
  Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just current -> Just name
  _ -> Nothing

isEmpty :: ModuleName -> ListShape -> NeutralExpr -> Boolean
isEmpty current shape expr = case strip expr of
  CtorSaturated ctor _ _ _ fields -> qualify current ctor == shape.empty && Array.null fields
  Var ctor -> qualify current ctor == shape.empty
  _ -> false

consFields :: ModuleName -> ListShape -> NeutralExpr -> Maybe (Tuple NeutralExpr NeutralExpr)
consFields current shape expr = case strip expr of
  CtorSaturated ctor _ _ _ [ Tuple _ h, Tuple _ t ] | qualify current ctor == shape.cons -> Just (Tuple h t)
  _ -> Nothing

isField :: ModuleName -> ListShape -> LocalRef -> Int -> NeutralExpr -> Boolean
isField current shape ref index expr = case strip expr of
  Accessor base (GetCtorField ctor _ _ _ _ found) ->
    qualify current ctor == shape.cons && found == index && sameLocal ref base
  _ -> false

isTag :: ModuleName -> Qualified Ident -> LocalRef -> NeutralExpr -> Boolean
isTag current expected ref expr = case strip expr of
  PrimOp (Op1 (OpIsTag ctor) target) -> qualify current ctor == expected && sameLocal ref target
  _ -> false

listCases :: ModuleName -> ListShape -> LocalRef -> NeutralExpr -> Maybe { empty :: NeutralExpr, cons :: NeutralExpr }
listCases current shape ref expr = case strip expr of
  Branch choices failure -> case NEA.toArray choices, strip failure of
    [ Pair emptyTest emptyBody, Pair consTest consBody ], Fail _
      | isTag current shape.empty ref emptyTest && isTag current shape.cons ref consTest ->
        Just { empty: emptyBody, cons: consBody }
    [ Pair consTest consBody, Pair emptyTest emptyBody ], Fail _
      | isTag current shape.empty ref emptyTest && isTag current shape.cons ref consTest ->
        Just { empty: emptyBody, cons: consBody }
    _, _ -> Nothing
  _ -> Nothing

mentionsLevel :: Level -> NeutralExpr -> Boolean
mentionsLevel target (NeutralExpr syn) = case syn of
  Local _ lvl -> lvl == target
  _ -> Syn.anySyntaxChild (mentionsLevel target) syn

-- Compile pure total Int/Boolean scalar expressions. Any call, effect,
-- closure, or reference to the input list spine itself is rejected.
-- When mode32 is Just, input elements are proven to fit signed int32, so
-- loop-invariant modulo-zero checks hoist a Lemire Divisor32 reciprocal.
compileScalar :: ModuleName -> ListShape -> LocalRef -> String -> Maybe Mode32 -> ScalarEnv -> NeutralExpr -> Maybe ScalarValOut
compileScalar current shape input headVar mode32 env expr = case strip expr of
  Lit (LitInt n) -> Just { expr: GoCall (GoVar "int64") [ GoInt n ], goType: TypeInt64, divisors: [] }
  Lit (LitBoolean b) -> Just { expr: rawGo (if b then "true" else "false"), goType: TypeBool, divisors: [] }
  Local _ lvl -> map (\v -> { expr: v.expr, goType: v.goType, divisors: [] }) (Map.lookup lvl env)
  Accessor base (GetCtorField ctor _ _ _ _ 0)
    | qualify current ctor == shape.cons && sameLocal input base ->
      Just { expr: GoVar headVar, goType: TypeInt64, divisors: [] }
  PrimOp (Op1 OpBooleanNot child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeBool)
    pure { expr: GoPrefixOp "!" c.expr, goType: TypeBool, divisors: c.divisors }
  PrimOp (Op1 OpIntNegate child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeInt64)
    pure { expr: GoCall (GoVar "int64") [ GoPrefixOp "-" (GoCall (GoVar "int32") [ c.expr ]) ], goType: TypeInt64, divisors: c.divisors }
  PrimOp (Op1 OpIntBitNot child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeInt64)
    pure { expr: GoCall (GoVar "int64") [ GoPrefixOp "^" (GoCall (GoVar "int32") [ c.expr ]) ], goType: TypeInt64, divisors: c.divisors }
  PrimOp (Op2 op left right) -> compileBinOp current shape input headVar mode32 env op left right
  Branch branches fallback -> case NEA.toArray branches of
    [ Pair cond yes ] -> do
      c <- compileScalar current shape input headVar mode32 env cond
      guard (c.goType == TypeBool)
      case strip yes, strip fallback of
        Lit (LitBoolean false), Lit (LitBoolean true) ->
          Just { expr: GoPrefixOp "!" c.expr, goType: TypeBool, divisors: c.divisors }
        Lit (LitBoolean true), Lit (LitBoolean false) ->
          Just c
        _, _ -> Nothing
    _ -> Nothing
  _ -> Nothing

compileBinOp :: ModuleName -> ListShape -> LocalRef -> String -> Maybe Mode32 -> ScalarEnv -> BackendOperator2 -> NeutralExpr -> NeutralExpr -> Maybe ScalarValOut
compileBinOp current shape input headVar mode32 env op left right =
  case op of
    OpIntOrd OpEq -> case modZeroCheck left right of
      Just val -> Just val
      Nothing -> binOrd "==" left right
    OpIntOrd OpNotEq -> case modZeroCheck left right of
      Just val -> Just (val { expr = GoPrefixOp "!" val.expr })
      Nothing -> binOrd "!=" left right
    OpIntOrd OpLt -> binOrd "<" left right
    OpIntOrd OpLte -> binOrd "<=" left right
    OpIntOrd OpGt -> binOrd ">" left right
    OpIntOrd OpGte -> binOrd ">=" left right
    OpIntNum OpAdd -> binRuntime "IntAdd" left right
    OpIntNum OpSubtract -> binRuntime "IntSub" left right
    OpIntNum OpMultiply -> binRuntime "IntMul" left right
    OpIntNum OpDivide -> binRuntime "IntDiv" left right
    OpIntNum OpMod -> binRuntime "IntMod" left right
    OpBooleanAnd -> binBool "&&" left right
    OpBooleanOr -> binBool "||" left right
    OpBooleanOrd OpEq -> binBool "==" left right
    OpBooleanOrd OpNotEq -> binBool "!=" left right
    _ -> Nothing
  where
  binOrd sym a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeInt64 && rb.goType == TypeInt64)
    pure { expr: GoBinOp sym la.expr rb.expr, goType: TypeBool, divisors: la.divisors <> rb.divisors }
  binBool sym a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeBool && rb.goType == TypeBool)
    pure { expr: GoBinOp sym la.expr rb.expr, goType: TypeBool, divisors: la.divisors <> rb.divisors }
  binRuntime fn a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeInt64 && rb.goType == TypeInt64)
    pure { expr: GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ la.expr, rb.expr ], goType: TypeInt64, divisors: la.divisors <> rb.divisors }
  modZeroCheck a b = case strip a, strip b of
    PrimOp (Op2 (OpIntNum OpMod) x y), Lit (LitInt 0) -> compileModZero x y
    Lit (LitInt 0), PrimOp (Op2 (OpIntNum OpMod) x y) -> compileModZero x y
    _, _ -> Nothing
  compileModZero x y = do
    lx <- compileScalar current shape input headVar mode32 env x
    ry <- compileScalar current shape input headVar mode32 env y
    guard (lx.goType == TypeInt64 && ry.goType == TypeInt64)
    let
      directModZero =
        { expr: GoBinOp "||"
            (GoBinOp "==" (GoCall (GoVar "int32") [ ry.expr ]) (GoCall (GoVar "int32") [ GoInt 0 ]))
            (GoBinOp "==" (GoBinOp "%" (GoCall (GoVar "int32") [ lx.expr ]) (GoCall (GoVar "int32") [ ry.expr ])) (GoCall (GoVar "int32") [ GoInt 0 ]))
        , goType: TypeBool
        , divisors: lx.divisors <> ry.divisors
        }
    case mode32 of
      Just m | not (mentionsLevel m.predParamLvl y) ->
        let
          divName = "__div0"
          -- Only hoist when no earlier divisor was already named __div0;
          -- otherwise fall back to direct int32 modulo.
        in if Array.null lx.divisors && Array.null ry.divisors then
          pure
            { expr: GoCall (GoSelector (GoVar divName) "Divides") [ GoCall (GoVar "int32") [ lx.expr ] ]
            , goType: TypeBool
            , divisors: [ { varName: divName, divisorExpr: ry.expr } ]
            }
        else pure directModZero
      Just _ -> pure directModZero
      Nothing ->
        pure
          { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "IntModZero") [ lx.expr, ry.expr ]
          , goType: TypeBool
          , divisors: []
          }

isSimpleInt :: NeutralExpr -> Boolean
isSimpleInt expr = case strip expr of
  Lit (LitInt _) -> true
  Local _ _ -> annotation expr == Just Int
  _ -> false

isLitInt :: Int -> NeutralExpr -> Boolean
isLitInt expected expr = case strip expr of
  Lit (LitInt n) -> n == expected
  _ -> false

isHarmlessIntAdd :: NeutralExpr -> Boolean
isHarmlessIntAdd expr = case strip expr of
  Var (Qualified (Just owner) (Ident name)) -> unwrap owner == "Data.Semiring" && name == "intAdd"
  _ -> false

-- Recognize a descending range builder loop:
--   go curr acc = if curr < limit then acc else go (curr - 1) (Cons curr acc)
-- (with either parameter order for curr/acc and either `curr < limit` or `limit > curr`).
analyzeRangeLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe RangeLoop
analyzeRangeLoop current shapes selfLevel selfName expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  let lambda = abstractions expr
  guard (Array.length lambda.args == 2 && Array.length sig.args == 2)
  { currIndex, accIndex, currRef, accRef } <- case sig.args, lambda.args of
    [ Int, ty ], [ a, b ] | ty == shape.ty ->
      Just { currIndex: 0, accIndex: 1, currRef: a, accRef: b }
    [ ty, Int ], [ a, b ] | ty == shape.ty ->
      Just { currIndex: 1, accIndex: 0, currRef: b, accRef: a }
    _, _ -> Nothing
  guard (snd currRef /= snd accRef && snd currRef /= selfLevel && snd accRef /= selfLevel)
  { cond, step } <- case strip lambda.body of
    Branch choices step -> case NEA.toArray choices of
      [ Pair cond done ] | sameLocal accRef done -> Just { cond, step }
      _ -> Nothing
    _ -> Nothing
  limitExpr <- case strip cond of
    PrimOp (Op2 (OpIntOrd OpLt) lhs rhs) | sameLocal currRef lhs -> Just rhs
    PrimOp (Op2 (OpIntOrd OpGt) lhs rhs) | sameLocal currRef rhs -> Just lhs
    _ -> Nothing
  guard (isSimpleInt limitExpr && not (mentionsLevel selfLevel limitExpr) && not (mentionsLevel (snd currRef) limitExpr) && not (mentionsLevel (snd accRef) limitExpr))
  let recur = spine step
  guard case strip recur.head of
    Local mbName l -> l == selfLevel && (mbName == Nothing || mbName == Just selfName)
    _ -> false
  guard (Array.length recur.args == 2)
  nextCurr <- Array.index recur.args currIndex
  nextAcc <- Array.index recur.args accIndex
  guard case strip nextCurr of
    PrimOp (Op2 (OpIntNum OpSubtract) a b) -> sameLocal currRef a && isLitInt 1 b
    PrimOp (Op2 (OpIntNum OpAdd) a b) -> (sameLocal currRef a && isLitInt (-1) b) || (isLitInt (-1) a && sameLocal currRef b)
    _ -> false
  Tuple head tail <- consFields current shape nextAcc
  guard (sameLocal currRef head && sameLocal accRef tail)
  pure { currIndex, accIndex, shape, limitExpr }

collectTopRangeProducers :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident TopRangeProducer
collectTopRangeProducers current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (analyzeTopRange current shapes expr)) bindings

analyzeTopRange :: ModuleName -> Array ListShape -> NeutralExpr -> Maybe TopRangeProducer
analyzeTopRange current shapes expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  guard (sig.args == [ Int, Int ])
  let lambda = abstractions expr
  Tuple p0 p1 <- case lambda.args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
  case strip lambda.body of
    LetRec level bindings body -> do
      let entries = NEA.toArray bindings
      guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
      let call = spine body
      loopName <- case strip call.head of
        Local (Just n) l | l == level -> Just n
        _ -> Nothing
      rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
      rl <- analyzeRangeLoop current [ shape ] level loopName rhs
      guard (Array.length call.args == 2)
      initCurr <- Array.index call.args rl.currIndex
      initAcc <- Array.index call.args rl.accIndex
      guard (isEmpty current shape initAcc)
      if sameLocal p0 rl.limitExpr && sameLocal p1 initCurr then
        Just { startIndex: 0, endIndex: 1, shape }
      else if sameLocal p1 rl.limitExpr && sameLocal p0 initCurr then
        Just { startIndex: 1, endIndex: 0, shape }
      else
        Nothing
    _ -> Nothing

-- Recognize a tail-recursive scalar fold loop over a singly-linked Int list:
--   go Nil acc = acc
--   go (Cons x xs) acc = go xs (step acc x)
analyzeFoldLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe FoldLoop
analyzeFoldLoop current shapes selfLevel selfName expr = do
  sig <- arrow <$> annotation expr
  guard (sig.result == Int)
  let lambda = abstractions expr
      arity = Array.length lambda.args
  guard (arity == 2 && Array.length sig.args == 2)
  { shape, listIndex, accIndex, listRef, accRef } <- case sig.args, lambda.args of
    [ ty, Int ], [ a, b ] -> do
      s <- Array.find (\sh -> sh.ty == ty) shapes
      pure { shape: s, listIndex: 0, accIndex: 1, listRef: a, accRef: b }
    [ Int, ty ], [ a, b ] -> do
      s <- Array.find (\sh -> sh.ty == ty) shapes
      pure { shape: s, listIndex: 1, accIndex: 0, listRef: b, accRef: a }
    _, _ -> Nothing
  guard (snd listRef /= snd accRef && snd listRef /= selfLevel && snd accRef /= selfLevel)
  compileFoldBody current shape (\h -> case strip h of
    Local mbName l -> l == selfLevel && (mbName == Nothing || mbName == Just selfName)
    _ -> false) listIndex accIndex 2 listRef accRef lambda.body

compileFoldBody
  :: ModuleName
  -> ListShape
  -> (NeutralExpr -> Boolean)
  -> Int
  -> Int
  -> Int
  -> LocalRef
  -> LocalRef
  -> NeutralExpr
  -> Maybe FoldLoop
compileFoldBody current shape isSelfHead listIndex accIndex arity listRef accRef body = do
  cases <- listCases current shape listRef body
  guard (sameLocal accRef cases.empty)
  let recur = spine cases.cons
  guard (isSelfHead recur.head && Array.length recur.args == arity)
  nextList <- Array.index recur.args listIndex
  nextAcc <- Array.index recur.args accIndex
  guard (isField current shape listRef 1 nextList)
  let stepEnv = Map.singleton (snd accRef) { expr: GoVar "__acc", goType: TypeInt64 }
  stepVal <- compileScalar current shape listRef "__elem" Nothing stepEnv nextAcc
  guard (stepVal.goType == TypeInt64)
  let isAddFold = case strip nextAcc of
        PrimOp (Op2 (OpIntNum OpAdd) a b) ->
          (sameLocal accRef a && isField current shape listRef 0 b)
            || (isField current shape listRef 0 a && sameLocal accRef b)
        _ -> false
      stepKey = printGoExpr stepVal.expr
  pure { listIndex, accIndex, arity, shape, stepExpr: stepVal.expr, isAddFold, stepKey }

collectTopFolders :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident TopFolder
collectTopFolders current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (analyzeTopFolder current shapes name expr)) bindings

analyzeTopFolder :: ModuleName -> Array ListShape -> Ident -> NeutralExpr -> Maybe TopFolder
analyzeTopFolder current shapes name expr = do
  sig <- arrow <$> annotation expr
  guard (sig.result == Int)
  let lambda = abstractions expr
  guard (Array.length lambda.args == Array.length sig.args)
  case sig.args, lambda.args of
    -- 1-arg wrapper: `sumList lst = let go ... in go lst seed`
    [ ty ], [ listParam ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      case strip lambda.body of
        LetRec level bindings body -> do
          let entries = NEA.toArray bindings
          guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
          let call = spine body
          loopName <- case strip call.head of
            Local (Just n) l | l == level -> Just n
            _ -> Nothing
          rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
          fl <- analyzeFoldLoop current [ shape ] level loopName rhs
          guard (Array.length call.args == fl.arity)
          listArg <- Array.index call.args fl.listIndex
          seedArg <- Array.index call.args fl.accIndex
          guard (sameLocal listParam listArg)
          guard case strip seedArg of
            Lit (LitInt _) -> true
            _ -> false
          pure
            { shape
            , listIndex: 0
            , seedSource: Right seedArg
            , arity: 1
            , requireHarmlessAt: Nothing
            , stepExpr: fl.stepExpr
            , isAddFold: fl.isAddFold
            , stepKey: fl.stepKey
            }
        _ -> Nothing
    -- 2-arg direct tail-recursive folder OR 2-arg wrapper around local LetRec folder:
    [ ty, Int ], [ a, b ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      fl <- matchTwoArgFolder current shape name 0 1 a b lambda.body
      pure
        { shape
        , listIndex: 0
        , seedSource: Left 1
        , arity: 2
        , requireHarmlessAt: Nothing
        , stepExpr: fl.stepExpr
        , isAddFold: fl.isAddFold
        , stepKey: fl.stepKey
        }
    [ Int, ty ], [ a, b ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      fl <- matchTwoArgFolder current shape name 1 0 b a lambda.body
      pure
        { shape
        , listIndex: 1
        , seedSource: Left 0
        , arity: 2
        , requireHarmlessAt: Nothing
        , stepExpr: fl.stepExpr
        , isAddFold: fl.isAddFold
        , stepKey: fl.stepKey
        }
    -- 3-arg specialized foldl: `foldl intAdd acc lst = ...`
    [ Func [ Int, Int ] Int, Int, ty ], [ _, accParam, listParam ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      cases <- listCases current shape listParam lambda.body
      guard (sameLocal accParam cases.empty)
      let recur = spine cases.cons
      guard (localGlobal current recur.head == Just name)
      case recur.args of
        [ fnArg, _, nextList ] | isHarmlessIntAdd fnArg && isField current shape listParam 1 nextList -> do
          fl <- compileFoldBody current shape (\h -> localGlobal current h == Just name) 2 1 3 listParam accParam lambda.body
          pure
            { shape
            , listIndex: 2
            , seedSource: Left 1
            , arity: 3
            , requireHarmlessAt: Just 0
            , stepExpr: fl.stepExpr
            , isAddFold: fl.isAddFold
            , stepKey: fl.stepKey
            }
        _ -> Nothing
    _, _ -> Nothing

matchTwoArgFolder
  :: ModuleName
  -> ListShape
  -> Ident
  -> Int
  -> Int
  -> LocalRef
  -> LocalRef
  -> NeutralExpr
  -> Maybe FoldLoop
matchTwoArgFolder current shape name listIndex accIndex listParam seedParam body =
  case compileFoldBody current shape (\h -> localGlobal current h == Just name) listIndex accIndex 2 listParam seedParam body of
    Just fl -> Just fl
    Nothing -> case strip body of
      LetRec level bindings innerBody -> do
        let entries = NEA.toArray bindings
        guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
        let call = spine innerBody
        loopName <- case strip call.head of
          Local (Just n) l | l == level -> Just n
          _ -> Nothing
        rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
        fl <- analyzeFoldLoop current [ shape ] level loopName rhs
        guard (Array.length call.args == fl.arity)
        listArg <- Array.index call.args fl.listIndex
        seedArg <- Array.index call.args fl.accIndex
        guard (sameLocal listParam listArg && sameLocal seedParam seedArg)
        pure fl
      _ -> Nothing

-- Collect top-level functions proven to return a fresh, unaliased list.
collectTopFreshProducers :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident ListShape
collectTopFreshProducers current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (topFreshProducer current shapes expr)) bindings

topFreshProducer :: ModuleName -> Array ListShape -> NeutralExpr -> Maybe ListShape
topFreshProducer current shapes expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  -- Conservative: no input parameter may itself be a list of this type.
  guard (not (Array.elem shape.ty sig.args))
  let lambda = abstractions expr
  guard (isFreshListExpr current shape Map.empty Map.empty Map.empty lambda.body)
  pure shape

-- Check if a LetRec binding is an accumulator-style fresh list builder loop:
-- all parameters except `accIndex` are non-list types, and every return path
-- returns only `acc`, `Nil`, or newly allocated `Cons` chains ending in `acc`/`Nil`.
analyzeFreshLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe FreshProducer
analyzeFreshLoop current shapes level name expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  let lambda = abstractions expr
      arity = Array.length lambda.args
  guard (arity >= 1 && Array.length sig.args == arity)
  let listIndices = Array.mapMaybe (\(Tuple i ty) -> if ty == shape.ty then Just i else Nothing) (Array.mapWithIndex Tuple sig.args)
  accIndex <- case listIndices of
    [ idx ] -> Just idx
    _ -> Nothing
  accRef <- Array.index lambda.args accIndex
  guard (snd accRef /= level)
  guard (allFreshLoopReturns current shape level name accIndex accRef lambda.body)
  pure { accIndex, arity, shape }

allFreshLoopReturns :: ModuleName -> ListShape -> Level -> Ident -> Int -> LocalRef -> NeutralExpr -> Boolean
allFreshLoopReturns current shape selfLevel selfName accIndex accRef = go
  where
  go expr = case strip expr of
    Branch branches fallback ->
      all (\(Pair cond branch) -> not (mentionsLevel (snd accRef) cond) && go branch) branches
        && go fallback
    Let _ lvl rhs body ->
      not (mentionsLevel (snd accRef) rhs) && lvl /= snd accRef && go body
    _ ->
      isFreshTermFromAcc expr || isFreshSelfCall expr

  isFreshTermFromAcc expr =
    sameLocal accRef expr
      || isEmpty current shape expr
      || case consFields current shape expr of
           Just (Tuple h t) -> not (mentionsLevel (snd accRef) h) && isFreshTermFromAcc t
           Nothing -> false

  isFreshSelfCall expr =
    let call = spine expr
    in case strip call.head of
         Local mbName l | l == selfLevel && (mbName == Nothing || mbName == Just selfName) ->
           case Array.index call.args accIndex of
             Just accArg ->
               isFreshTermFromAcc accArg
                 && all (\(Tuple i a) -> i == accIndex || not (mentionsLevel (snd accRef) a))
                      (Array.mapWithIndex Tuple call.args)
             Nothing -> false
         _ -> false

isFreshListExpr
  :: ModuleName
  -> ListShape
  -> Map.Map Ident ListShape
  -> Map.Map Ident LinearCandidate
  -> Map.Map LocalRef FreshProducer
  -> NeutralExpr
  -> Boolean
isFreshListExpr current shape topProducers candidates localProducers expr =
  if isEmpty current shape expr then true
  else case consFields current shape expr of
    Just (Tuple _ t) -> isFreshListExpr current shape topProducers candidates localProducers t
    Nothing -> case strip expr of
      LetRec level bindings body ->
        let nextLocals = extendLocalProducers current [ shape ] level bindings localProducers
        in isFreshListExpr current shape topProducers candidates nextLocals body
      Let _ _ _ _ -> false
      _ ->
        let call = spine expr
        in case strip call.head of
          Local mbName lvl -> case Map.lookup (Tuple mbName lvl) localProducers of
            Just prod | prod.shape.ty == shape.ty && Array.length call.args == prod.arity ->
              case Array.index call.args prod.accIndex of
                Just accInit -> isFreshListExpr current shape topProducers candidates localProducers accInit
                Nothing -> false
            _ -> false
          Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just current ->
            case Map.lookup name topProducers of
              Just s | s.ty == shape.ty -> true
              _ -> case Map.lookup name candidates of
                Just cand | cand.shape.ty == shape.ty -> case call.args of
                  [ arg ] -> isFreshListExpr current shape topProducers candidates localProducers arg
                  _ -> false
                _ -> false
          _ -> false

extendLocalProducers
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef FreshProducer
  -> Map.Map LocalRef FreshProducer
extendLocalProducers current shapes level bindings localProducers =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeFreshLoop current shapes level name rhs of
      Just prod -> Map.insert (Tuple (Just name) level) prod acc
      Nothing -> acc) localProducers entries
  else localProducers

extendLocalRanges
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef RangeLoop
  -> Map.Map LocalRef RangeLoop
extendLocalRanges current shapes level bindings localRanges =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeRangeLoop current shapes level name rhs of
      Just rl -> Map.insert (Tuple (Just name) level) rl acc
      Nothing -> acc) localRanges entries
  else localRanges

extendLocalFolders
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef FoldLoop
  -> Map.Map LocalRef FoldLoop
extendLocalFolders current shapes level bindings localFolders =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeFoldLoop current shapes level name rhs of
      Just fl -> Map.insert (Tuple (Just name) level) fl acc
      Nothing -> acc) localFolders entries
  else localFolders

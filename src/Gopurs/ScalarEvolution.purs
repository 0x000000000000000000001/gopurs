module Gopurs.ScalarEvolution
  ( BoundRef(..)
  , DomainConstraint(..)
  , DomainFilter
  , LinearContrib
  , ProgressionBound(..)
  , StepUpdate(..)
  , VarTerm
  , addLinear
  , boundConstExpr
  , emitDomainSum
  , emitLinearDelta
  , negateLinear
  , powerOf2Shift
  , recognizeFilter
  , recognizeLinear
  , scaleLinear
  , signed32
  , subLinear
  , zeroLinear
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Int.Bits as Bits
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String.CodeUnits (toCharArray)
import Data.Tuple (Tuple(..))
import Gopurs.GoAst (GoExpr(..), rawGo)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Literal(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax)
import PureScript.Backend.Optimizer.Syntax as Syn

-- | Maximum absolute constant multiplier guaranteeing exact IEEE-754 float64
-- | multiplication for every signed Int32 operand:
-- | 4194303 * 2147483648 = 2^53 - 2^31 < 2^53.
maxExactFactorNum :: Number
maxExactFactorNum = 4194303.0

type VarTerm =
  { coeff :: Int
  , var :: String
  }

-- | Pure degree-<=1 expression in the induction variable `i`:
-- | `slope * i + constTerm + (coeff * var)` modulo 2^32.
-- | `touchesAcc` distinguishes an explicit `acc + 0` (which narrows a wide
-- | int64 seed to Int32) from leaving `acc` untouched.
type LinearContrib =
  { slope :: Int
  , constTerm :: Int
  , varTerm :: Maybe VarTerm
  , touchesAcc :: Boolean
  }

data BoundRef
  = BoundConst Int
  | BoundVar String

data DomainConstraint
  = LowerBound BoundRef Int -- i >= ref + delta (evaluated in int64)
  | UpperBound BoundRef Int -- i <= ref + delta (evaluated in int64)
  | Congruence Int Int      -- i mod m == r (1 <= m <= MaxInt32, 0 <= r < m)

type DomainFilter =
  { constraints :: Array DomainConstraint
  , negated :: Boolean
  }

data StepUpdate
  = Unconditional LinearContrib
  | Conditional DomainFilter LinearContrib LinearContrib

data ProgressionBound
  = ConstBound Int
  | ExprBound GoExpr
  | MutableBound String -- caller-owned mutable int64 var (avoids redundant local copy)

zeroLinear :: Boolean -> LinearContrib
zeroLinear touchesAcc =
  { slope: 0
  , constTerm: 0
  , varTerm: Nothing
  , touchesAcc
  }

negateLinear :: LinearContrib -> Maybe LinearContrib
negateLinear c = do
  let negSlopeNum = -(Int.toNumber c.slope)
  guard (negSlopeNum >= -maxExactFactorNum && negSlopeNum <= maxExactFactorNum)
  negSlope <- Int.fromNumber negSlopeNum
  negVar <- case c.varTerm of
    Nothing -> Just Nothing
    Just vt -> do
      let nc = -(Int.toNumber vt.coeff)
      guard (nc >= -maxExactFactorNum && nc <= maxExactFactorNum)
      c' <- Int.fromNumber nc
      pure (Just { coeff: c', var: vt.var })
  pure
    { slope: negSlope
    , constTerm: -c.constTerm
    , varTerm: negVar
    , touchesAcc: c.touchesAcc
    }

addLinear :: LinearContrib -> LinearContrib -> Maybe LinearContrib
addLinear a b = do
  let sumSlopeNum = Int.toNumber a.slope + Int.toNumber b.slope
  guard (sumSlopeNum >= -maxExactFactorNum && sumSlopeNum <= maxExactFactorNum)
  slope <- Int.fromNumber sumSlopeNum
  varTerm <- case a.varTerm, b.varTerm of
    Nothing, other -> Just other
    other, Nothing -> Just other
    Just va, Just vb | va.var == vb.var -> do
      let sc = Int.toNumber va.coeff + Int.toNumber vb.coeff
      guard (sc >= -maxExactFactorNum && sc <= maxExactFactorNum)
      coeff <- Int.fromNumber sc
      pure (if coeff == 0 then Nothing else Just { coeff, var: va.var })
    _, _ -> Nothing
  pure
    { slope
    , constTerm: a.constTerm + b.constTerm
    , varTerm
    , touchesAcc: a.touchesAcc || b.touchesAcc
    }

subLinear :: LinearContrib -> LinearContrib -> Maybe LinearContrib
subLinear a b = negateLinear b >>= addLinear a

scaleLinear :: Int -> LinearContrib -> Maybe LinearContrib
scaleLinear k c = do
  let fk = Int.toNumber k
  guard (fk >= -maxExactFactorNum && fk <= maxExactFactorNum)
  let slopeNum = fk * Int.toNumber c.slope
  guard (slopeNum >= -maxExactFactorNum && slopeNum <= maxExactFactorNum)
  slope <- Int.fromNumber slopeNum
  varTerm <- case c.varTerm of
    Nothing -> Just Nothing
    Just vt -> do
      let vc = fk * Int.toNumber vt.coeff
      guard (vc >= -maxExactFactorNum && vc <= maxExactFactorNum)
      coeff <- Int.fromNumber vc
      pure (if coeff == 0 then Nothing else Just { coeff, var: vt.var })
  -- Exact modulo-2^32 product: since |k| <= 2^22 - 1 and |constTerm| <= 2^31,
  -- |k * constTerm| < 2^53 so JS/PureScript Int multiply is exact mod 2^32.
  pure
    { slope
    , constTerm: k * c.constTerm
    , varTerm
    , touchesAcc: c.touchesAcc
    }

-- | Recognize a pure degree-<=1 Int expression in `counter` with optional
-- | loop-invariant Int32 parameters from `invariants`.
recognizeLinear :: String -> Set String -> (String -> String) -> TcoExpr -> Maybe LinearContrib
recognizeLinear counter invariants goVarName = go
  where
  go expr = case syntax expr of
    Syn.Lit (LitInt value) | value >= bottom && value <= top ->
      Just { slope: 0, constTerm: value, varTerm: Nothing, touchesAcc: true }
    Syn.Local ident level ->
      let key = localId ident level
      in if key == counter then
        Just { slope: 1, constTerm: 0, varTerm: Nothing, touchesAcc: true }
      else if Set.member key invariants then
        Just { slope: 0, constTerm: 0, varTerm: Just { coeff: 1, var: goVarName key }, touchesAcc: true }
      else Nothing
    Syn.PrimOp (Syn.Op1 Syn.OpIntNegate inner) ->
      go inner >>= negateLinear
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpAdd) left right) -> do
      l <- go left
      r <- go right
      addLinear l r
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpSubtract) left right) -> do
      l <- go left
      r <- go right
      subLinear l r
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpMultiply) left right) -> do
      l <- go left
      r <- go right
      if l.slope == 0 && l.varTerm == Nothing then
        scaleLinear l.constTerm r
      else if r.slope == 0 && r.varTerm == Nothing then
        scaleLinear r.constTerm l
      else Nothing
    _ -> Nothing

-- | Recognize a pure domain filter predicate on `counter`:
-- | - congruences: `i mod m == r`, `i mod m /= r` (m > 0, 0 <= r < m)
-- | - power-of-2 bitmasks: `(i & (2^k - 1)) == r`, `/= r`
-- | - interval bounds: `i >= K`, `i > K`, `i <= K`, `i < K`, `i == K`, `i /= K`
-- | - boolean negation (`not`), conjunction (`&&`), and De Morgan disjunction (`||`)
recognizeFilter :: String -> Set String -> (String -> String) -> TcoExpr -> Maybe DomainFilter
recognizeFilter counter invariants goVarName = go 0
  where
  go depth expr = do
    guard (depth < 6)
    case syntax expr of
      Syn.PrimOp (Syn.Op1 Syn.OpBooleanNot inner) -> do
        f <- go (depth + 1) inner
        pure (f { negated = not f.negated })
      Syn.PrimOp (Syn.Op2 Syn.OpBooleanAnd left right) -> do
        l <- go (depth + 1) left
        r <- go (depth + 1) right
        guard (not l.negated && not r.negated)
        let combined = l.constraints <> r.constraints
        guard (Array.length combined <= 4)
        pure { constraints: combined, negated: false }
      Syn.PrimOp (Syn.Op2 Syn.OpBooleanOr left right) -> do
        l <- go (depth + 1) left
        r <- go (depth + 1) right
        guard (l.negated && r.negated)
        let combined = l.constraints <> r.constraints
        guard (Array.length combined <= 4)
        pure { constraints: combined, negated: true }
      Syn.PrimOp (Syn.Op2 (Syn.OpIntOrd op) left right) ->
        recognizeComparison op left right
      _ -> Nothing

  boundOf expr = case syntax expr of
    Syn.Lit (LitInt k) | k >= bottom && k <= top -> Just (BoundConst k)
    Syn.Local ident level ->
      let key = localId ident level
      in if Set.member key invariants then Just (BoundVar (goVarName key)) else Nothing
    _ -> Nothing

  isCounter expr = case syntax expr of
    Syn.Local ident level -> localId ident level == counter
    _ -> false

  congruenceMod expr = case syntax expr of
    Syn.PrimOp (Syn.Op2 (Syn.OpIntNum Syn.OpMod) lhs rhs) | isCounter lhs -> do
      m <- intLiteral rhs
      guard (m >= 1 && m <= top)
      pure m
    Syn.PrimOp (Syn.Op2 Syn.OpIntBitAnd lhs rhs) ->
      let
        fromMask m = do
          guard (m >= 1 && m < top && Bits.and m (m + 1) == 0)
          pure (m + 1)
      in if isCounter lhs then intLiteral rhs >>= fromMask
        else if isCounter rhs then intLiteral lhs >>= fromMask
        else Nothing
    _ -> Nothing

  recognizeComparison op left right = case op of
    Syn.OpEq -> recognizeEq false left right
    Syn.OpNotEq -> recognizeEq true left right
    Syn.OpGte
      | isCounter left -> (\b -> { constraints: [ LowerBound b 0 ], negated: false }) <$> boundOf right
      | isCounter right -> (\b -> { constraints: [ UpperBound b 0 ], negated: false }) <$> boundOf left
      | otherwise -> Nothing
    Syn.OpGt
      | isCounter left -> (\b -> { constraints: [ LowerBound b 1 ], negated: false }) <$> boundOf right
      | isCounter right -> (\b -> { constraints: [ UpperBound b (-1) ], negated: false }) <$> boundOf left
      | otherwise -> Nothing
    Syn.OpLte
      | isCounter left -> (\b -> { constraints: [ UpperBound b 0 ], negated: false }) <$> boundOf right
      | isCounter right -> (\b -> { constraints: [ LowerBound b 0 ], negated: false }) <$> boundOf left
      | otherwise -> Nothing
    Syn.OpLt
      | isCounter left -> (\b -> { constraints: [ UpperBound b (-1) ], negated: false }) <$> boundOf right
      | isCounter right -> (\b -> { constraints: [ LowerBound b 1 ], negated: false }) <$> boundOf left
      | otherwise -> Nothing

  recognizeEq negated left right =
    case congruenceMod left, intLiteral right of
      Just m, Just r | r >= 0 && r < m ->
        Just { constraints: [ Congruence m r ], negated }
      _, _ -> case congruenceMod right, intLiteral left of
        Just m, Just r | r >= 0 && r < m ->
          Just { constraints: [ Congruence m r ], negated }
        _, _ ->
          if isCounter left then
            (\b -> { constraints: [ LowerBound b 0, UpperBound b 0 ], negated }) <$> boundOf right
          else if isCounter right then
            (\b -> { constraints: [ LowerBound b 0, UpperBound b 0 ], negated }) <$> boundOf left
          else Nothing

-- | Emit exact modulo-2^32 statements returning the closed-form sum of `update`
-- | over the ascending progression `{ lo, lo + baseStep, ..., <= hi }`.
-- | Caller guarantees `lo` and `hi` are signed Int32 values and `baseStep >= 1`.
-- | Returns `acc` untouched when zero modifying iterations execute.
emitDomainSum
  :: String
  -> ProgressionBound
  -> GoExpr
  -> Int
  -> StepUpdate
  -> GoExpr
  -> Maybe (Array GoExpr)
emitDomainSum prefix loBound hiExpr baseStep update accExpr = case update of
  Unconditional contrib ->
    if not contrib.touchesAcc then Just [ GoReturn accExpr ]
    else emitSingleProgReturn prefix loBound hiExpr baseStep [] contrib accExpr
  Conditional filter fTrue fFalse ->
    let
      Tuple onMatch onMiss = if filter.negated then Tuple fFalse fTrue else Tuple fTrue fFalse
    in case onMatch.touchesAcc, onMiss.touchesAcc of
      false, false -> Just [ GoReturn accExpr ]
      true, false ->
        -- Single filtered progression sum (`if cond then acc + f else acc`).
        emitSingleProgReturn prefix loBound hiExpr baseStep filter.constraints onMatch accExpr
      false, true -> do
        -- Complement sum (`if cond then acc else acc + f`, e.g. `mod m /= r`).
        full <- emitFilteredProg (prefix <> "_all") loBound hiExpr baseStep [] onMiss
        matched <- emitFilteredProg (prefix <> "_sub") loBound hiExpr baseStep filter.constraints onMiss
        pure (full.stmts <> matched.stmts <>
          [ GoIfElse (GoBinOp "==" (GoVar full.countVar) (GoVar matched.countVar)) [ GoReturn accExpr ] []
          , GoReturn (wrapAcc accExpr (GoBinOp "-" (GoVar full.sumVar) (GoVar matched.sumVar)))
          ])
      true, true -> do
        -- Two-branch affine update: `sum_all(onMiss) + sum_match(onMatch - onMiss)`.
        diff <- subLinear onMatch onMiss
        full <- emitFilteredProg (prefix <> "_all") loBound hiExpr baseStep [] onMiss
        matched <- emitFilteredProg (prefix <> "_sub") loBound hiExpr baseStep filter.constraints diff
        pure (full.stmts <> matched.stmts <>
          [ GoIfElse (GoBinOp "==" (GoVar full.countVar) (uint64Lit 0)) [ GoReturn accExpr ] []
          , GoReturn (wrapAcc accExpr (GoBinOp "+" (GoVar full.sumVar) (GoVar matched.sumVar)))
          ])

-- | Compact direct-return lowering for a single progression (unconditional or
-- | single-branch filtered): avoids extra zero-initialized mutable variables so
-- | Go's inliner easily inlines the general SCEV path for every modulus/bound.
emitSingleProgReturn
  :: String
  -> ProgressionBound
  -> GoExpr
  -> Int
  -> Array DomainConstraint
  -> LinearContrib
  -> GoExpr
  -> Maybe (Array GoExpr)
emitSingleProgReturn prefix loBound hiExpr baseStep constraints contrib accExpr = do
  prep <- prepareProg prefix loBound hiExpr baseStep constraints
  if prep.staticallyEmpty then
    pure [ GoReturn accExpr ]
  else do
    let
      countVar = prefix <> "_cnt"
      outOfRangeCond =
        let baseCond = GoBinOp ">" prep.loUse prep.hiUse
        in if prep.usesEmpty then GoBinOp "||" (GoVar prep.emptyVar) baseCond else baseCond
      zeroDelta = contrib.slope == 0 && contrib.constTerm == 0 && contrib.varTerm == Nothing
      delta = emitLinearDelta prefix (GoVar countVar) prep.loUse prep.step contrib
    pure
      ( prep.setupStmts
          <> [ GoIfElse outOfRangeCond [ GoReturn accExpr ] [] ]
          <> (if zeroDelta then
                [ GoReturn (wrapAcc accExpr (uint64Lit 0)) ]
              else
                [ GoAssign countVar prep.countExpr ]
                  <> delta.stmts
                  <> [ GoReturn (wrapAcc accExpr delta.expr) ])
      )

-- | Emit statements computing `<prefix>_cnt` (uint64) and `<prefix>_sum` (uint64)
-- | over the ascending progression `{ lo, lo + baseStep, ..., <= hi }` restricted
-- | by `constraints`. Returns `Nothing` if LCM of moduli overflows Int32.
emitFilteredProg
  :: String
  -> ProgressionBound
  -> GoExpr
  -> Int
  -> Array DomainConstraint
  -> LinearContrib
  -> Maybe { stmts :: Array GoExpr, countVar :: String, sumVar :: String }
emitFilteredProg prefix loBound hiExpr baseStep constraints contrib = do
  let
    countVar = prefix <> "_cnt"
    sumVar = prefix <> "_sum"
  prep <- prepareProg prefix loBound hiExpr baseStep constraints
  if prep.staticallyEmpty then
    pure
      { stmts: [ GoAssign countVar (uint64Lit 0), GoAssign sumVar (uint64Lit 0) ]
      , countVar
      , sumVar
      }
  else do
    let
      inRangeCond =
        let baseCond = GoBinOp "<=" prep.loUse prep.hiUse
        in if prep.usesEmpty then GoBinOp "&&" (GoBinOp "==" (GoVar prep.emptyVar) (rawGo "false")) baseCond else baseCond
      delta = emitLinearDelta prefix (GoVar countVar) prep.loUse prep.step contrib
      bodyStmts =
        [ GoMutate countVar prep.countExpr ]
          <> delta.stmts
          <> [ GoMutate sumVar delta.expr ]
      stmts =
        [ GoAssign countVar (uint64Lit 0)
        , GoAssign sumVar (uint64Lit 0)
        ]
          <> prep.setupStmts
          <> [ GoIfElse inRangeCond bodyStmts [] ]
    pure { stmts, countVar, sumVar }

type PreparedProg =
  { staticallyEmpty :: Boolean
  , usesEmpty :: Boolean
  , emptyVar :: String
  , loUse :: GoExpr
  , hiUse :: GoExpr
  , step :: Int
  , countExpr :: GoExpr
  , setupStmts :: Array GoExpr
  }

prepareProg
  :: String
  -> ProgressionBound
  -> GoExpr
  -> Int
  -> Array DomainConstraint
  -> Maybe PreparedProg
prepareProg prefix loBound hiExpr baseStep constraints = do
  let
    loVar = case loBound of
      MutableBound existing -> existing
      _ -> prefix <> "_lo"
    hiVar = prefix <> "_hi"
    emptyVar = prefix <> "_empty"
    lowerBounds = Array.mapMaybe (\c -> case c of
      LowerBound r d -> Just { ref: r, delta: d }
      _ -> Nothing) constraints
    upperBounds = Array.mapMaybe (\c -> case c of
      UpperBound r d -> Just { ref: r, delta: d }
      _ -> Nothing) constraints
    congruences = Array.mapMaybe (\c -> case c of
      Congruence m r -> Just { modulus: m, residue: r }
      _ -> Nothing) constraints
    hasLower = not (Array.null lowerBounds)
    hasUpper = not (Array.null upperBounds)
    initialConstLo = if hasLower then Nothing else case loBound of
      ConstBound k -> Just k
      ExprBound _ -> Nothing
      MutableBound _ -> Nothing

  folded <- foldCongruences loVar emptyVar initialConstLo baseStep congruences
  if folded.staticallyEmpty then
    pure
      { staticallyEmpty: true
      , usesEmpty: false
      , emptyVar
      , loUse: integer 0
      , hiUse: integer (-1)
      , step: folded.step
      , countExpr: uint64Lit 0
      , setupStmts: []
      }
  else do
    let
      isMutableExisting = case loBound of
        MutableBound _ -> true
        _ -> false
      needsLoVar = hasLower || not (Array.null folded.runtimeStmts)
      loInit = case loBound of
        ConstBound k -> integer k
        ExprBound e -> e
        MutableBound v -> GoVar v
      loSetup = if needsLoVar && not isMutableExisting then [ GoAssign loVar loInit ] else []
      hiSetup = if hasUpper then [ GoAssign hiVar hiExpr ] else []
      loUse = case folded.constLo of
        Just k | not needsLoVar -> integer k
        _ -> if needsLoVar then GoVar loVar else loInit
      hiUse = if hasUpper then GoVar hiVar else hiExpr

      lowerClampStmts = Array.concatMap (\lb ->
        let
          kExpr = boundRefExpr lb.ref lb.delta
          kVar = prefix <> "_lb"
          advance = if baseStep == 1 then
            GoMutate loVar (GoVar kVar)
          else
            let
              diff = GoBinOp "+" (GoBinOp "-" (GoVar kVar) (GoVar loVar)) (integer (baseStep - 1))
              q = case powerOf2Shift baseStep of
                Just shift -> GoBinOp ">>" diff (GoInt shift)
                Nothing -> GoBinOp "/" diff (integer baseStep)
              mul = case powerOf2Shift baseStep of
                Just shift -> GoBinOp "<<" q (GoInt shift)
                Nothing -> GoBinOp "*" q (integer baseStep)
            in GoMutate loVar (GoBinOp "+" (GoVar loVar) mul)
        in [ GoIfElse (GoBinOp ">" kExpr (GoVar loVar)) [ GoAssign kVar kExpr, advance ] [] ]) lowerBounds

      upperClampStmts = map (\ub ->
        let kExpr = boundRefExpr ub.ref ub.delta
        in GoIfElse (GoBinOp "<" kExpr (GoVar hiVar)) [ GoMutate hiVar kExpr ] []) upperBounds

      emptySetup = if folded.usesEmpty then [ GoAssign emptyVar (rawGo "false") ] else []
      spanExpr = cast "uint64" (GoBinOp "-" hiUse loUse)
      countExpr = case powerOf2Shift folded.step of
        Just 0 -> GoBinOp "+" spanExpr (uint64Lit 1)
        Just shift -> GoBinOp "+" (GoBinOp ">>" spanExpr (GoInt shift)) (uint64Lit 1)
        Nothing -> GoBinOp "+" (GoBinOp "/" spanExpr (uint64Lit folded.step)) (uint64Lit 1)

    pure
      { staticallyEmpty: false
      , usesEmpty: folded.usesEmpty
      , emptyVar
      , loUse
      , hiUse
      , step: folded.step
      , countExpr
      , setupStmts: loSetup <> hiSetup <> emptySetup <> lowerClampStmts <> upperClampStmts <> folded.runtimeStmts
      }

-- | Emit exact modulo-2^32 uint64 sum of `contrib` over `count` terms starting
-- | at `firstExpr` with constant `step >= 1`.
emitLinearDelta
  :: String
  -> GoExpr
  -> GoExpr
  -> Int
  -> LinearContrib
  -> { stmts :: Array GoExpr, expr :: GoExpr }
emitLinearDelta _prefix countExpr firstExpr step contrib =
  let
    varPart = case contrib.varTerm of
      Nothing -> Nothing
      Just { coeff: 0 } -> Nothing
      Just { coeff: 1, var } -> Just (cast "uint64" (GoVar var))
      Just { coeff: (-1), var } -> Just (GoBinOp "-" (uint64Lit 0) (cast "uint64" (GoVar var)))
      Just { coeff, var } -> Just (GoBinOp "*" (uint64Signed coeff) (cast "uint64" (GoVar var)))
    constPart = if contrib.constTerm == 0 then Nothing else Just (uint64Signed contrib.constTerm)
    interceptOpt = combineAdd constPart varPart
  in if contrib.slope == 0 then
    case interceptOpt of
      Nothing -> { stmts: [], expr: uint64Lit 0 }
      Just b ->
        let expr = if contrib.constTerm == 1 && contrib.varTerm == Nothing then countExpr
                   else GoBinOp "*" countExpr b
        in { stmts: [], expr }
  else
    let
      triExpr = GoBinOp ">>" (GoBinOp "*" countExpr (GoBinOp "-" countExpr (uint64Lit 1))) (GoInt 1)
      slopeFirst = case extractIntConst firstExpr of
        Just firstConst -> uint64Signed (contrib.slope * firstConst)
        Nothing -> case contrib.slope of
          1 -> toUint64Expr firstExpr
          (-1) -> GoBinOp "-" (uint64Lit 0) (toUint64Expr firstExpr)
          s -> GoBinOp "*" (uint64Signed s) (toUint64Expr firstExpr)
      baseTerm = fromMaybe slopeFirst (combineAdd (Just slopeFirst) interceptOpt)
      slopeStepNum = Int.toNumber contrib.slope * Int.toNumber step
      stepFactorExpr = case Int.fromNumber slopeStepNum of
        Just p -> uint64Signed p
        Nothing -> GoBinOp "*" (uint64Signed contrib.slope) (uint64Lit step)
      triTerm = case Int.fromNumber slopeStepNum of
        Just 1 -> triExpr
        Just (-1) -> GoBinOp "-" (uint64Lit 0) triExpr
        _ -> GoBinOp "*" stepFactorExpr triExpr
      linearPart = GoBinOp "*" countExpr baseTerm
    in
      { stmts: []
      , expr: GoBinOp "+" linearPart triTerm
      }

combineAdd :: Maybe GoExpr -> Maybe GoExpr -> Maybe GoExpr
combineAdd Nothing b = b
combineAdd a Nothing = a
combineAdd (Just a) (Just b) = Just (GoBinOp "+" a b)

type FoldedCongruences =
  { step :: Int
  , constLo :: Maybe Int
  , staticallyEmpty :: Boolean
  , usesEmpty :: Boolean
  , runtimeStmts :: Array GoExpr
  }

foldCongruences
  :: String
  -> String
  -> Maybe Int
  -> Int
  -> Array { modulus :: Int, residue :: Int }
  -> Maybe FoldedCongruences
foldCongruences loVar emptyVar initialConstLo baseStep congruences =
  foldl stepFn (Just { step: baseStep, constLo: initialConstLo, staticallyEmpty: false, usesEmpty: false, runtimeStmts: [] })
    (Array.mapWithIndex Tuple congruences)
  where
  stepFn acc (Tuple idx { modulus: m, residue: r }) = do
    st <- acc
    if st.staticallyEmpty then pure st
    else do
      let
        g = gcdInt st.step m
        s1 = st.step / g
        m1 = m / g
        lcmNum = Int.toNumber s1 * Int.toNumber m
      guard (lcmNum >= 1.0 && lcmNum <= 2147483647.0)
      lcm <- Int.fromNumber lcmNum
      let inv = modInverseInt s1 m1
      case st.constLo of
        Just loC ->
          let diffNum = Int.toNumber r - Int.toNumber loC
          in if euclidRemNum diffNum g /= 0 then
            pure (st { staticallyEmpty = true, step = lcm })
          else
            let
              qDiff = diffNum / Int.toNumber g
              qMod = euclidRemNum qDiff m1
              k0 = if m1 == 1 then 0 else mulModInt qMod inv m1
              nextLoNum = Int.toNumber loC + Int.toNumber k0 * Int.toNumber st.step
            in if nextLoNum > 2147483647.0 then
              pure (st { staticallyEmpty = true, step = lcm })
            else do
              nextLo <- Int.fromNumber nextLoNum
              pure (st { constLo = Just nextLo, step = lcm })
        Nothing ->
          let
            diffExpr = if r == 0 then rawGo ("-" <> loVar) else GoBinOp "-" (integer r) (GoVar loVar)
            gCheck = if g == 1 then [] else
              let remExpr = case powerOf2Shift g of
                    Just _ -> GoBinOp "&" diffExpr (integer (g - 1))
                    Nothing -> GoBinOp "%" diffExpr (integer g)
              in [ GoIfElse (GoBinOp "!=" remExpr (integer 0)) [ GoMutate emptyVar (rawGo "true") ] [] ]
            scaledDiff = if g == 1 then diffExpr else GoBinOp "/" diffExpr (integer g)
            advanceStmts = if m1 == 1 then []
              else case powerOf2Shift m1 of
                Just _ ->
                  let
                    numExpr = if inv == 1 then scaledDiff else GoBinOp "*" scaledDiff (integer inv)
                    k0Expr = GoBinOp "&" numExpr (integer (m1 - 1))
                    deltaExpr = if st.step == 1 then k0Expr else GoBinOp "*" k0Expr (integer st.step)
                  in [ GoMutate loVar (GoBinOp "+" (GoVar loVar) deltaExpr) ]
                Nothing ->
                  let
                    remVar = loVar <> "_rem_" <> show idx
                    rawRem = if inv == 1 then
                      GoBinOp "%" scaledDiff (integer m1)
                    else
                      GoBinOp "%" (GoBinOp "*" (GoBinOp "%" scaledDiff (integer m1)) (integer inv)) (integer m1)
                    deltaExpr = if st.step == 1 then GoVar remVar else GoBinOp "*" (GoVar remVar) (integer st.step)
                  in
                    [ GoAssign remVar rawRem
                    , GoIfElse (GoBinOp "<" (GoVar remVar) (integer 0))
                        [ GoMutate remVar (GoBinOp "+" (GoVar remVar) (integer m1)) ] []
                    , GoMutate loVar (GoBinOp "+" (GoVar loVar) deltaExpr)
                    ]
            guardedAdvance = if g == 1 then advanceStmts
              else if Array.null advanceStmts then []
              else [ GoIfElse (GoBinOp "==" (GoVar emptyVar) (rawGo "false")) advanceStmts [] ]
          in pure
            { step: lcm
            , constLo: Nothing
            , staticallyEmpty: false
            , usesEmpty: st.usesEmpty || g > 1
            , runtimeStmts: st.runtimeStmts <> gCheck <> guardedAdvance
            }

boundRefExpr :: BoundRef -> Int -> GoExpr
boundRefExpr ref delta = case ref, delta of
  BoundConst k, 0 -> integer k
  BoundConst k, d ->
    let sumNum = Int.toNumber k + Int.toNumber d
    in case Int.fromNumber sumNum of
      Just exact -> integer exact
      Nothing -> GoBinOp "+" (integer k) (integer d)
  BoundVar v, 0 -> GoVar v
  BoundVar v, d -> GoBinOp "+" (GoVar v) (integer d)

boundConstExpr :: BoundRef -> GoExpr
boundConstExpr = flip boundRefExpr 0

wrapAcc :: GoExpr -> GoExpr -> GoExpr
wrapAcc accExpr deltaExpr =
  cast "int64" (cast "int32" (GoBinOp "+" (cast "uint64" accExpr) deltaExpr))

signed32 :: GoExpr -> GoExpr
signed32 value = GoBinOp "==" value (cast "int64" (cast "int32" value))

powerOf2Shift :: Int -> Maybe Int
powerOf2Shift n
  | n <= 0 = Nothing
  | Bits.and n (n - 1) /= 0 = Nothing
  | otherwise = Just (countShift n 0)
  where
  countShift v k = if v <= 1 then k else countShift (Bits.zshr v 1) (k + 1)

gcdInt :: Int -> Int -> Int
gcdInt a b = go (absInt a) (absInt b)
  where
  go x 0 = x
  go x y = go y (mod x y)
  absInt x = if x < 0 then -x else x

-- | Multiplicative inverse of `a` modulo `m` (requires gcd(a, m) == 1, m >= 1).
-- | Uses Number intermediates to avoid any 32-bit overflow up to m = MaxInt32.
modInverseInt :: Int -> Int -> Int
modInverseInt a m
  | m <= 1 = 0
  | otherwise =
      let
        a0 = Int.toNumber (euclidRemNum (Int.toNumber a) m)
        m0 = Int.toNumber m
        go r0 r1 t0 t1 =
          if r1 == 0.0 then euclidRemNum t0 m
          else
            let q = Int.toNumber (Int.floor (r0 / r1))
            in go r1 (r0 - q * r1) t1 (t0 - q * t1)
      in go m0 a0 0.0 1.0

-- | Exact `(a * b) mod m` for `0 <= a, b < m <= MaxInt32` without float64
-- | mantissa loss (intermediates stay < 2*m < 2^32 << 2^53).
mulModInt :: Int -> Int -> Int -> Int
mulModInt a b m
  | m <= 1 = 0
  | otherwise = go (Int.toNumber a) b 0.0
      where
      fm = Int.toNumber m
      addMod x y = let s = x + y in if s >= fm then s - fm else s
      go cur mult acc
        | mult <= 0 = fromMaybe 0 (Int.fromNumber acc)
        | otherwise =
            let nextAcc = if Bits.and mult 1 /= 0 then addMod acc cur else acc
                nextCur = addMod cur cur
            in go nextCur (Bits.zshr mult 1) nextAcc

-- | Euclidean remainder of an exact integer Number `|x| <= 2^32` by positive Int `m`, in [0, m-1].
euclidRemNum :: Number -> Int -> Int
euclidRemNum x m
  | m <= 1 = 0
  | otherwise =
      let
        fm = Int.toNumber m
        q = Int.floor (x / fm)
        remNum = x - Int.toNumber q * fm
        r = fromMaybe 0 (Int.fromNumber remNum)
      in if r < 0 then r + m else if r >= m then r - m else r

syntax :: TcoExpr -> BackendSyntax TcoExpr
syntax (TcoExpr _ value) = case value of
  Syn.Typed _ inner -> syntax inner
  _ -> value

intLiteral :: TcoExpr -> Maybe Int
intLiteral expr = case syntax expr of
  Syn.Lit (LitInt value) -> Just value
  _ -> Nothing

cast :: String -> GoExpr -> GoExpr
cast name value = GoCall (GoVar name) [ value ]

integer :: Int -> GoExpr
integer = cast "int64" <<< GoInt

uint64Lit :: Int -> GoExpr
uint64Lit = cast "uint64" <<< GoInt

extractIntConst :: GoExpr -> Maybe Int
extractIntConst = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  _ -> Nothing

toUint64Expr :: GoExpr -> GoExpr
toUint64Expr expr = case extractIntConst expr of
  Just n -> uint64Signed n
  Nothing -> cast "uint64" expr

-- | Unsigned 32-bit two's-complement representation of a signed Int as a
-- | valid non-negative Go uint64 constant (exact modulo 2^32 for all Int32).
uint64Signed :: Int -> GoExpr
uint64Signed n
  | n >= 0 = uint64Lit n
  | otherwise =
      let
        hi = Bits.zshr n 16
        lo = Bits.and n 65535
        hex4 v = pad4 (Int.toStringAs Int.hexadecimal v)
        pad4 s = case Array.length (Array.fromFoldable (toCharArray s)) of
          1 -> "000" <> s
          2 -> "00" <> s
          3 -> "0" <> s
          _ -> s
      in rawGo ("uint64(0x" <> hex4 hi <> hex4 lo <> ")")

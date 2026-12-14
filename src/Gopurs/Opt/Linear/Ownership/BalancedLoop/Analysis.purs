-- | Automaton and structural recognition for balanced binary tree rebalancers,
-- | single-descent inserters, and root-normalizing wrappers.
module Gopurs.Opt.Linear.Ownership.BalancedLoop.Analysis
  ( BalancerSpec
  , DescentAction(..)
  , DescentTree(..)
  , InserterSpec
  , NormalizerSpec
  , RotationCase
  , recognizeBalancer
  , recognizeInserter
  , recognizeNormalizer
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Opt.IrSyntax (strip)
import Gopurs.Opt.Linear.Ownership.Analysis (leaves, pathValue, qualify, scalar, treeTerm)
import Gopurs.Opt.Linear.Ownership.Continuations (GuardState, evalStaticGuard, extractFalseGuardFacts, extractGuardFacts, fieldIndexOf, mergeGuardState, pathOfGoExpr)
import Gopurs.Opt.Linear.Ownership.Types (Argument(..), Candidate, Candidates, Context, Env, Path(..), TreeSpec, TreeTerm(..), Value(..))
import PureScript.Backend.Optimizer.CoreFn (Ident, ModuleName, Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type RotationCase =
  { childSlot :: Int
  , grandSlot :: Int
  , leftChild :: Array Argument
  , rightChild :: Array Argument
  , rootScalars :: Array (Tuple Int GoExpr)
  }

type BalancerSpec =
  { fn :: Candidate
  , leftIdx :: Int
  , rightIdx :: Int
  , tagIdx :: Int
  , guardTag :: GoExpr
  , triggerTag :: GoExpr
  , rotations :: Array RotationCase
  }

data DescentAction
  = DescendLeft
  | DescendRight
  | KeepUnchanged

data DescentTree
  = DescentLeaf DescentAction
  | DescentBranch GoExpr DescentTree DescentTree

type InserterSpec =
  { fn :: Candidate
  , treeArgIdx :: Int
  , scalarIndices :: Array Int
  , leafScalars :: Array (Tuple Int GoExpr)
  , descent :: DescentTree
  }

type NormalizerSpec =
  { fn :: Candidate
  , ins :: InserterSpec
  }

hasCandidateCall :: Context -> NeutralExpr -> Boolean
hasCandidateCall context (NeutralExpr syn) = case syn of
  Var qualified -> case qualify context.moduleName qualified of
    Qualified (Just mod) name -> mod == context.moduleName && Map.member name context.candidates
    _ -> false
  _ -> Syn.anySyntaxChild (hasCandidateCall context) syn

-- ============================================================================
-- Step A: Recognize a 2-color binary tree rebalancer
-- ============================================================================

recognizeBalancer :: CodegenMetadata -> ModuleName -> Candidates -> Candidate -> Maybe BalancerSpec
recognizeBalancer metadata moduleName candidates fn = do
  let spec = fn.spec
      context = { metadata, moduleName, candidates, candidate: fn }
  guard (isJust spec.leaf)
  guard (fn.argTypes == spec.fields)
  guard (not (hasCandidateCall context fn.body))
  case spec.goType of
    TypeStructPointer _ -> pure unit
    _ -> Nothing
  let treeIndices = Array.mapMaybe (\(Tuple i ty) -> if ty == spec.goType then Just i else Nothing)
        (Array.mapWithIndex Tuple spec.fields)
  Tuple leftIdx rightIdx <- case treeIndices of
    [ l, r ] -> Just (Tuple l r)
    _ -> Nothing
  let env = Map.fromFoldable $ Array.mapWithIndex (\index ref ->
        let ty = fromMaybe TypeValue (Array.index fn.argTypes index)
        in Tuple ref $
          if ty == spec.goType then Tree (Path "p" [ index ])
          else Scalar { expr: GoStructAccess (GoVar "p") ("V" <> show index), goType: ty, reads: [ Path "p" [] ] })
        fn.args
      initialGuards = { facts: [], nonNullPaths: [ Path "p" [] ], nullPaths: [] }
  collected <- collectDecisionLeaves context env initialGuards fn.body
  guard (Array.length collected >= 3)
  let
    -- Classify every leaf as either Identity or a candidate Rotation
    classifyLeaf leaf =
      if isIdentityConstruct context leaf.env spec leaf.expr then
        Just Nothing
      else
        Just <$> extractRotationLeaf context leaf.env spec leftIdx rightIdx leaf.guards leaf.expr
  classified <- traverse classifyLeaf collected
  let rawRotations = Array.mapMaybe identity classified
  guard (not (Array.null rawRotations))
  firstRot <- Array.head rawRotations
  let tagIdx = firstRot.tagIdx
      guardTag = firstRot.guardTag
      triggerTag = firstRot.triggerTag
  guard (all (\r -> r.tagIdx == tagIdx && r.guardTag == guardTag && r.triggerTag == triggerTag) rawRotations)
  -- Multiple fallback branches in a sequential decision tree can reach the same
  -- (childSlot, grandSlot) rotation; require identical rotation bodies and dedup.
  rotations <- dedupRotations (map _.rot rawRotations)
  -- Verify side-independence: every rotation must still fire when the unmodified
  -- sibling is either Empty (`nil`) or a valid trigger-colored node (`R_OK` with
  -- nil children). Rejects shadowed decision trees where a trigger-colored
  -- sibling blocks checking the modified side!
  guard (all (verifySideIndependent context env spec leftIdx rightIdx tagIdx guardTag triggerTag fn.body) rotations)
  pure { fn, leftIdx, rightIdx, tagIdx, guardTag, triggerTag, rotations }

verifySideIndependent
  :: Context
  -> Env
  -> TreeSpec
  -> Int
  -> Int
  -> Int
  -> GoExpr
  -> GoExpr
  -> NeutralExpr
  -> RotationCase
  -> Boolean
verifySideIndependent context env spec leftIdx rightIdx tagIdx guardTag triggerTag body rot =
  let
    otherSlot = if rot.childSlot == leftIdx then rightIdx else leftIdx
    otherGrand = if rot.grandSlot == leftIdx then rightIdx else leftIdx
    baseFacts =
      [ { path: Path "p" [], field: tagIdx, value: guardTag }
      , { path: Path "p" [ rot.childSlot ], field: tagIdx, value: triggerTag }
      , { path: Path "p" [ rot.childSlot, rot.grandSlot ], field: tagIdx, value: triggerTag }
      ]
    baseNonNull = [ Path "p" [], Path "p" [ rot.childSlot ], Path "p" [ rot.childSlot, rot.grandSlot ] ]
    baseNull = [ Path "p" [ rot.childSlot, otherGrand ] ]
    -- Case 1: unmodified sibling is Empty (nil)
    gEmpty = { facts: baseFacts, nonNullPaths: baseNonNull, nullPaths: Array.snoc baseNull (Path "p" [ otherSlot ]) }
    -- Case 2a: unmodified sibling is R_OK (triggerTag with nil children)
    gRedOk =
      { facts: Array.snoc baseFacts { path: Path "p" [ otherSlot ], field: tagIdx, value: triggerTag }
      , nonNullPaths: Array.snoc baseNonNull (Path "p" [ otherSlot ])
      , nullPaths: baseNull <> [ Path "p" [ otherSlot, leftIdx ], Path "p" [ otherSlot, rightIdx ] ]
      }
    -- Case 2b: unmodified sibling is R_OK (triggerTag with guardTag children)
    gRedOkBlackKids =
      { facts: baseFacts <>
          [ { path: Path "p" [ otherSlot ], field: tagIdx, value: triggerTag }
          , { path: Path "p" [ otherSlot, leftIdx ], field: tagIdx, value: guardTag }
          , { path: Path "p" [ otherSlot, rightIdx ], field: tagIdx, value: guardTag }
          ]
      , nonNullPaths: baseNonNull <>
          [ Path "p" [ otherSlot ]
          , Path "p" [ otherSlot, leftIdx ]
          , Path "p" [ otherSlot, rightIdx ]
          ]
      , nullPaths: baseNull
      }
    -- Case 3: unmodified sibling is B_OK (guardTag)
    gBlackOk =
      { facts: Array.snoc baseFacts { path: Path "p" [ otherSlot ], field: tagIdx, value: guardTag }
      , nonNullPaths: Array.snoc baseNonNull (Path "p" [ otherSlot ])
      , nullPaths: baseNull
      }
    checkCase g = case evalBalancedWithFacts context env g body of
      Just leaf -> case extractRotationLeaf context leaf.env spec leftIdx rightIdx g leaf.expr of
        Just found -> sameRotation found.rot rot
        Nothing -> false
      Nothing -> false
  in
    checkCase gEmpty && checkCase gRedOk && checkCase gRedOkBlackKids && checkCase gBlackOk

evalFactGuard :: GuardState -> GoExpr -> Maybe Boolean
evalFactGuard guards expr = case evalStaticGuard guards expr of
  Just b -> Just b
  Nothing -> case expr of
    GoBinOp "&&" l r -> case evalFactGuard guards l of
      Just false -> Just false
      Just true -> evalFactGuard guards r
      Nothing -> case evalFactGuard guards r of
        Just false -> Just false
        _ -> Nothing
    GoBinOp "==" lhs rhs -> checkEq lhs rhs
    _ -> Nothing
  where
  checkEq lhs rhs = case lhs of
    GoStructAccess base fieldName ->
      case pathOfGoExpr base, fieldIndexOf fieldName of
        Just path, Just idx ->
          case Array.find (\f -> f.path == path && f.field == idx) guards.facts of
            Just f -> Just (f.value == rhs)
            Nothing -> Nothing
        _, _ -> Nothing
    _ -> Nothing

evalBalancedWithFacts :: Context -> Env -> GuardState -> NeutralExpr -> Maybe DecisionLeaf
evalBalancedWithFacts context env guards expr = case strip expr of
  Branch branches fallback -> go (NEA.toArray branches) fallback
  Let name level val body ->
    case pathValue context env val of
      Just path -> evalBalancedWithFacts context (Map.insert (Tuple name level) (Tree path) env) guards body
      Nothing -> case scalar context env val of
        Just sc -> evalBalancedWithFacts context (Map.insert (Tuple name level) (Scalar sc) env) guards body
        Nothing -> Nothing
  Fail _ -> Nothing
  _ -> Just { env, guards, expr }
  where
  go branches fallback = case Array.uncons branches of
    Nothing -> evalBalancedWithFacts context env guards fallback
    Just { head: Pair cond yes, tail } -> do
      sc <- scalar context env cond
      case evalFactGuard guards sc.expr of
        Just true -> evalBalancedWithFacts context env guards yes
        Just false -> go tail fallback
        Nothing -> Nothing

dedupRotations :: Array RotationCase -> Maybe (Array RotationCase)
dedupRotations = foldl step (Just [])
  where
  step Nothing _ = Nothing
  step (Just acc) rot =
    case Array.find (\r -> r.childSlot == rot.childSlot && r.grandSlot == rot.grandSlot) acc of
      Nothing -> Just (Array.snoc acc rot)
      Just existing ->
        if sameRotation existing rot then Just acc else Nothing

sameRotation :: RotationCase -> RotationCase -> Boolean
sameRotation a b =
  a.childSlot == b.childSlot
    && a.grandSlot == b.grandSlot
    && a.rootScalars == b.rootScalars
    && Array.length a.leftChild == Array.length b.leftChild
    && Array.length a.rightChild == Array.length b.rightChild
    && all identity (Array.zipWith sameArg a.leftChild b.leftChild)
    && all identity (Array.zipWith sameArg a.rightChild b.rightChild)
  where
  sameArg (TreeArg (Keep p1)) (TreeArg (Keep p2)) = p1 == p2
  sameArg (ScalarArg s1) (ScalarArg s2) = s1.expr == s2.expr && s1.goType == s2.goType
  sameArg _ _ = false

type DecisionLeaf = { env :: Env, guards :: GuardState, expr :: NeutralExpr }

collectDecisionLeaves :: Context -> Env -> GuardState -> NeutralExpr -> Maybe (Array DecisionLeaf)
collectDecisionLeaves context env guards expr = case strip expr of
  Branch branches fallback -> collectBranches (NEA.toArray branches) fallback
  Let name level val body ->
    case pathValue context env val of
      Just path -> collectDecisionLeaves context (Map.insert (Tuple name level) (Tree path) env) guards body
      Nothing -> case scalar context env val of
        Just sc -> collectDecisionLeaves context (Map.insert (Tuple name level) (Scalar sc) env) guards body
        Nothing -> Nothing
  Fail _ -> Nothing
  _ -> Just [ { env, guards, expr } ]
  where
  collectBranches branches fallback = case Array.uncons branches of
    Nothing -> collectDecisionLeaves context env guards fallback
    Just { head: Pair cond body, tail } -> do
      sc <- scalar context env cond
      guard (sc.goType == TypeBool)
      case evalStaticGuard guards sc.expr of
        Just true -> collectDecisionLeaves context env (mergeGuardState guards (extractGuardFacts sc.expr)) body
        Just false -> collectBranches tail fallback
        Nothing -> do
          yes <- collectDecisionLeaves context env (mergeGuardState guards (extractGuardFacts sc.expr)) body
          no <- collectDecisionLeaves context env (mergeGuardState guards (extractFalseGuardFacts sc.expr)) (case NEA.fromArray tail of
            Just rest -> NeutralExpr (Branch rest fallback)
            Nothing -> fallback)
          pure (yes <> no)

isIdentityConstruct :: Context -> Env -> TreeSpec -> NeutralExpr -> Boolean
isIdentityConstruct = isIdentityConstructAt "p"

isIdentityConstructAt :: String -> Context -> Env -> TreeSpec -> NeutralExpr -> Boolean
isIdentityConstructAt rootName context env spec expr = case treeTerm context env expr of
  Just (Construct args) ->
    Array.length args == Array.length spec.fields && all identity (Array.mapWithIndex checkArg args)
  _ -> false
  where
  checkArg idx = case _ of
    TreeArg (Keep p) -> p == Path rootName [ idx ]
    ScalarArg sc -> sc.expr == GoStructAccess (GoVar rootName) ("V" <> show idx)
    _ -> false

unwindLets :: Context -> Env -> NeutralExpr -> Maybe { env :: Env, expr :: NeutralExpr }
unwindLets context env expr = case strip expr of
  Let name level val body ->
    case pathValue context env val of
      Just path -> unwindLets context (Map.insert (Tuple name level) (Tree path) env) body
      Nothing -> case scalar context env val of
        Just sc -> unwindLets context (Map.insert (Tuple name level) (Scalar sc) env) body
        Nothing -> Nothing
  _ -> Just { env, expr }

extractRotationLeaf
  :: Context
  -> Env
  -> TreeSpec
  -> Int
  -> Int
  -> GuardState
  -> NeutralExpr
  -> Maybe { tagIdx :: Int, guardTag :: GoExpr, triggerTag :: GoExpr, rot :: RotationCase }
extractRotationLeaf context env spec leftIdx rightIdx guards expr = do
  -- Find root tag fact: Path "p" [] with field tagIdx of TypeUint32
  rootFact <- Array.find (\f -> f.path == Path "p" [] && Array.index spec.fields f.field == Just TypeUint32) guards.facts
  let tagIdx = rootFact.field
      guardTag = rootFact.value
  -- Find grandchild tag fact: Path "p" [childSlot, grandSlot] with same tagIdx and value /= guardTag.
  -- Using the grandchild fact uniquely selects the active side even when an
  -- earlier failed branch in a sequential decision tree tested the other child.
  grandFact <- Array.find (\f -> f.field == tagIdx && f.value /= guardTag && case f.path of
    Path "p" [ s, g ] -> (s == leftIdx || s == rightIdx) && (g == leftIdx || g == rightIdx)
    _ -> false) guards.facts
  Tuple childSlot grandSlot <- case grandFact.path of
    Path "p" [ s, g ] -> Just (Tuple s g)
    _ -> Nothing
  let triggerTag = grandFact.value
      otherSlot = if childSlot == leftIdx then rightIdx else leftIdx
  -- Confirm child on that same side also has tag == triggerTag
  guard (any (\f -> f.path == Path "p" [ childSlot ] && f.field == tagIdx && f.value == triggerTag) guards.facts)
  -- Verify output Construct is: C(tag=triggerTag, left=C(tag=guardTag, ...), right=C(tag=guardTag, ...))
  rootArgs <- case treeTerm context env expr of
    Just (Construct args) -> Just args
    _ -> Nothing
  guard (argMatchesTag rootArgs tagIdx triggerTag)
  leftArgs <- case Array.index rootArgs leftIdx of
    Just (TreeArg (Construct args)) -> Just args
    _ -> Nothing
  rightArgs <- case Array.index rootArgs rightIdx of
    Just (TreeArg (Construct args)) -> Just args
    _ -> Nothing
  guard (argMatchesTag leftArgs tagIdx guardTag)
  guard (argMatchesTag rightArgs tagIdx guardTag)
  -- Check that every subtree leaf in leftArgs and rightArgs is an opaque Keep
  -- of one of the 4 unmodified subtrees (and all 4 are distinct).
  let otherGrandSlot = if grandSlot == leftIdx then rightIdx else leftIdx
      allowedLeaves =
        [ Path "p" [ otherSlot ]
        , Path "p" [ childSlot, otherGrandSlot ]
        , Path "p" [ childSlot, grandSlot, leftIdx ]
        , Path "p" [ childSlot, grandSlot, rightIdx ]
        ]
      checkChildTree idx arg =
        if idx == leftIdx || idx == rightIdx then
          case arg of
            TreeArg (Keep p) -> Array.elem p allowedLeaves
            _ -> false
        else case arg of
          ScalarArg sc -> all (\rp -> allowedReadPath childSlot grandSlot rp) sc.reads
          _ -> false
  guard (all identity (Array.mapWithIndex checkChildTree leftArgs))
  guard (all identity (Array.mapWithIndex checkChildTree rightArgs))
  let keptLeaves = leaves (Construct rootArgs)
  guard (Array.length keptLeaves == 4 && Array.length (Array.nub keptLeaves) == 4)
  -- Extract root scalar fields (excluding leftIdx, rightIdx)
  rootScalars <- traverse (\(Tuple i arg) -> case arg of
    ScalarArg sc -> do
      guard (all (\rp -> allowedReadPath childSlot grandSlot rp) sc.reads)
      pure (Tuple i sc.expr)
    _ -> Nothing) (Array.filter (\(Tuple i _) -> i /= leftIdx && i /= rightIdx) (Array.mapWithIndex Tuple rootArgs))
  pure
    { tagIdx
    , guardTag
    , triggerTag
    , rot: { childSlot, grandSlot, leftChild: leftArgs, rightChild: rightArgs, rootScalars }
    }

allowedReadPath :: Int -> Int -> Path -> Boolean
allowedReadPath childSlot grandSlot = case _ of
  Path "p" [] -> true
  Path "p" [ s ] -> s == childSlot
  Path "p" [ s, g ] -> s == childSlot && g == grandSlot
  _ -> false

argMatchesTag :: Array Argument -> Int -> GoExpr -> Boolean
argMatchesTag args tagIdx expected = case Array.index args tagIdx of
  Just (ScalarArg sc) -> sc.expr == expected
  _ -> false

-- ============================================================================
-- Step B: Recognize a single-descent recursive inserter calling `bal`
-- ============================================================================

recognizeInserter :: CodegenMetadata -> ModuleName -> Candidates -> BalancerSpec -> Candidate -> Maybe InserterSpec
recognizeInserter metadata moduleName candidates bal fn = do
  let spec = fn.spec
      context = { metadata, moduleName, candidates, candidate: fn }
      treeParamIndices = Array.mapMaybe (\(Tuple i ty) -> if ty == spec.goType then Just i else Nothing)
        (Array.mapWithIndex Tuple fn.argTypes)
  treeArgIdx <- case treeParamIndices of
    [ idx ] -> Just idx
    _ -> Nothing
  let scalarIndices = Array.filter (_ /= treeArgIdx) (Array.range 0 (Array.length fn.argTypes - 1))
      env = Map.fromFoldable $ Array.mapWithIndex (\index ref ->
        let ty = fromMaybe TypeValue (Array.index fn.argTypes index)
        in Tuple ref $
          if index == treeArgIdx then Tree (Path "__cur" [])
          else Scalar { expr: GoVar ("__arg" <> show index), goType: ty, reads: [] })
        fn.args
  -- Body must split on `__cur == nil` vs `__cur != nil`
  { nilExpr, nonNilExpr } <- matchRootNullSplit context env fn.body
  nilUnwound <- unwindLets context env nilExpr
  -- Nil branch: Construct(tag=triggerTag, left=Empty, right=Empty, pure scalars)
  leafArgs <- case treeTerm context nilUnwound.env nilUnwound.expr of
    Just (Construct args) -> Just args
    _ -> Nothing
  guard (argMatchesTag leafArgs bal.tagIdx bal.triggerTag)
  guard (case Array.index leafArgs bal.leftIdx of
    Just (TreeArg Empty) -> true
    _ -> false)
  guard (case Array.index leafArgs bal.rightIdx of
    Just (TreeArg Empty) -> true
    _ -> false)
  leafScalars <- traverse (\(Tuple i arg) -> case arg of
    ScalarArg sc -> do
      guard (Array.null sc.reads)
      pure (Tuple i sc.expr)
    _ -> Nothing) (Array.filter (\(Tuple i _) -> i /= bal.leftIdx && i /= bal.rightIdx) (Array.mapWithIndex Tuple leafArgs))
  descent <- parseDescentTree context env bal fn.original treeArgIdx scalarIndices nonNilExpr
  guard (hasDescentAction DescendLeft descent && hasDescentAction DescendRight descent)
  pure { fn, treeArgIdx, scalarIndices, leafScalars, descent }

isNullTest :: String -> GoExpr -> Maybe Boolean
isNullTest op = case _ of
  GoBinOp found (GoVar "__cur") (GoRaw { text: "nil" }) | found == op -> Just true
  GoBinOp found (GoRaw { text: "nil" }) (GoVar "__cur") | found == op -> Just true
  _ -> Nothing

matchRootNullSplit :: Context -> Env -> NeutralExpr -> Maybe { nilExpr :: NeutralExpr, nonNilExpr :: NeutralExpr }
matchRootNullSplit context env expr = case strip expr of
  Branch branches fallback -> case NEA.toArray branches of
    [ Pair cond yes ] -> do
      sc <- scalar context env cond
      if isJust (isNullTest "==" sc.expr) then Just { nilExpr: yes, nonNilExpr: fallback }
      else if isJust (isNullTest "!=" sc.expr) then Just { nilExpr: fallback, nonNilExpr: yes }
      else Nothing
    [ Pair c1 e1, Pair c2 e2 ] -> do
      sc1 <- scalar context env c1
      sc2 <- scalar context env c2
      if isJust (isNullTest "==" sc1.expr) && isJust (isNullTest "!=" sc2.expr) then
        Just { nilExpr: e1, nonNilExpr: e2 }
      else if isJust (isNullTest "!=" sc1.expr) && isJust (isNullTest "==" sc2.expr) then
        Just { nilExpr: e2, nonNilExpr: e1 }
      else Nothing
    _ -> Nothing
  _ -> Nothing

parseDescentTree
  :: Context
  -> Env
  -> BalancerSpec
  -> Ident
  -> Int
  -> Array Int
  -> NeutralExpr
  -> Maybe DescentTree
parseDescentTree context env bal insName treeArgIdx scalarIndices expr = case strip expr of
  Branch branches fallback -> goBranches (NEA.toArray branches) fallback
  Let name level val body ->
    case pathValue context env val of
      Just path -> parseDescentTree context (Map.insert (Tuple name level) (Tree path) env) bal insName treeArgIdx scalarIndices body
      Nothing -> case scalar context env val of
        Just sc -> parseDescentTree context (Map.insert (Tuple name level) (Scalar sc) env) bal insName treeArgIdx scalarIndices body
        Nothing -> Nothing
  _ -> DescentLeaf <$> parseDescentLeaf
  where
  goBranches branches fallback = case Array.uncons branches of
    Nothing -> parseDescentTree context env bal insName treeArgIdx scalarIndices fallback
    Just { head: Pair cond yes, tail } -> do
      sc <- scalar context env cond
      guard (sc.goType == TypeBool)
      -- Condition may only read __cur's own scalar fields (not dereference children)
      guard (all (\p -> p == Path "__cur" []) sc.reads)
      yesTree <- parseDescentTree context env bal insName treeArgIdx scalarIndices yes
      noTree <- goBranches tail fallback
      pure (DescentBranch sc.expr yesTree noTree)

  parseDescentLeaf =
    if isIdentityConstructAt "__cur" context env bal.fn.spec expr then
      Just KeepUnchanged
    else case treeTerm context env expr of
      Just (Keep (Path "__cur" [])) -> Just KeepUnchanged
      Just (Call callee balArgs) | callee == bal.fn.original && Array.length balArgs == Array.length bal.fn.spec.fields ->
        if isDescendThrough bal.leftIdx balArgs then Just DescendLeft
        else if isDescendThrough bal.rightIdx balArgs then Just DescendRight
        else Nothing
      _ -> Nothing

  isDescendThrough dirIdx balArgs =
    all identity (Array.mapWithIndex (\idx arg ->
      if idx == dirIdx then
        case arg of
          TreeArg (Call recName recArgs) ->
            recName == insName
              && Array.length recArgs == Array.length scalarIndices + 1
              && all identity (Array.mapWithIndex (\ai rArg ->
                if ai == treeArgIdx then
                  case rArg of
                    TreeArg (Keep p) -> p == Path "__cur" [ dirIdx ]
                    _ -> false
                else
                  case rArg of
                    ScalarArg sc -> sc.expr == GoVar ("__arg" <> show ai)
                    _ -> false) recArgs)
          _ -> false
      else if idx == bal.leftIdx || idx == bal.rightIdx then
        case arg of
          TreeArg (Keep p) -> p == Path "__cur" [ idx ]
          _ -> false
      else
        case arg of
          ScalarArg sc -> sc.expr == GoStructAccess (GoVar "__cur") ("V" <> show idx)
          _ -> false) balArgs)

hasDescentAction :: DescentAction -> DescentTree -> Boolean
hasDescentAction target = go
  where
  go (DescentLeaf a) = case target, a of
    DescendLeft, DescendLeft -> true
    DescendRight, DescendRight -> true
    KeepUnchanged, KeepUnchanged -> true
    _, _ -> false
  go (DescentBranch _ y n) = go y || go n

-- ============================================================================
-- Step C: Recognize root-normalizing wrapper (`insert` = `makeBlack . ins`)
-- ============================================================================

recognizeNormalizer
  :: CodegenMetadata
  -> ModuleName
  -> Candidates
  -> BalancerSpec
  -> InserterSpec
  -> Candidate
  -> Maybe NormalizerSpec
recognizeNormalizer metadata moduleName candidates bal ins fn = do
  let context = { metadata, moduleName, candidates, candidate: fn }
  guard (fn.argTypes == ins.fn.argTypes)
  let env = Map.fromFoldable $ Array.mapWithIndex (\index ref ->
        let ty = fromMaybe TypeValue (Array.index fn.argTypes index)
        in Tuple ref $
          if index == ins.treeArgIdx then Tree (Path "__tree" [])
          else Scalar { expr: GoVar ("__arg" <> show index), goType: ty, reads: [] })
        fn.args
      isSameInsCall val = case treeTerm context env val of
        Just (Call name args) | name == ins.fn.original ->
          Array.length args == Array.length fn.argTypes && all identity (Array.mapWithIndex (\i arg ->
            if i == ins.treeArgIdx then
              case arg of
                TreeArg (Keep (Path "__tree" [])) -> true
                _ -> false
            else
              case arg of
                ScalarArg sc -> sc.expr == GoVar ("__arg" <> show i)
                _ -> false) args)
        _ -> false
  case strip fn.body of
    Let name level val body -> do
      guard (isSameInsCall val)
      let env2 = Map.insert (Tuple name level) (Tree (Path "__cur" [])) env
      guard (isMakeGuardTag context env2 bal body)
      pure { fn, ins }
    _ -> case treeTerm context env fn.body of
      Just (Call mbName [ TreeArg (Call insName args) ]) | insName == ins.fn.original -> do
        guard (Array.length args == Array.length fn.argTypes && all identity (Array.mapWithIndex (\i arg ->
          if i == ins.treeArgIdx then
            case arg of
              TreeArg (Keep (Path "__tree" [])) -> true
              _ -> false
          else
            case arg of
              ScalarArg sc -> sc.expr == GoVar ("__arg" <> show i)
              _ -> false) args))
        mbFn <- Map.lookup mbName candidates
        guard (mbFn.argTypes == [ fn.spec.goType ])
        mbArg <- Array.head mbFn.args
        let mbCtx = context { candidate = mbFn }
            mbEnv = Map.singleton mbArg (Tree (Path "__cur" []))
        guard (isMakeGuardTag mbCtx mbEnv bal mbFn.body)
        pure { fn, ins }
      _ -> Nothing

isMakeGuardTag :: Context -> Env -> BalancerSpec -> NeutralExpr -> Boolean
isMakeGuardTag context env bal body = case matchRootNullSplit context env body of
  Just { nilExpr, nonNilExpr } ->
    let
      nilIsEmpty = case unwindLets context env nilExpr of
        Just u -> case treeTerm context u.env u.expr of
          Just Empty -> true
          _ -> false
        Nothing -> false
    in nilIsEmpty && case unwindLets context env nonNilExpr of
      Just u -> case treeTerm context u.env u.expr of
        Just (Construct args) ->
          Array.length args == Array.length bal.fn.spec.fields && all identity (Array.mapWithIndex (\i arg ->
            if i == bal.tagIdx then
              case arg of
                ScalarArg sc -> sc.expr == bal.guardTag
                _ -> false
            else if i == bal.leftIdx || i == bal.rightIdx then
              case arg of
                TreeArg (Keep p) -> p == Path "__cur" [ i ]
                _ -> false
            else
              case arg of
                ScalarArg sc -> sc.expr == GoStructAccess (GoVar "__cur") ("V" <> show i)
                _ -> false) args)
        _ -> false
      Nothing -> false
  Nothing -> false

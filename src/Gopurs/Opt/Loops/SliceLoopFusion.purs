module Gopurs.Opt.Loops.SliceLoopFusion
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent, exprMentionsIdent, isSimpleIdent, mapGoExprChildren)

-- | General same-slice loop fusion pass.
-- |
-- | 1. Disjoint pointwise mutation fusion: fuses two consecutive index-only
-- |    `for i := range s` loops updating strictly disjoint fields of `&s[i]`
-- |    (including when the second loop is the fast arm of a pure loop-invariant
-- |    branch `if invCond { for ... } else { ... }`).
-- | 2. Multi-reduction fold fusion: when two or more calls to pure module-local
-- |    single-pass slice reduction functions over the exact same slice expression
-- |    occur unconditionally within a single statement, fuses them into one loop.

type PureReductionFn =
  { sliceParamIdx :: Int
  , sliceField :: Maybe String
  , initExpr :: GoExpr
  , elemVar :: String
  , op :: String
  , elemExpr :: GoExpr
  , wrapInt64 :: Boolean
  }

type ReductionMap = Map String PureReductionFn

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    reductions = collectPureReductions decls
  in
    map (optimizeDecl modNameStr reductions) decls

--------------------------------------------------------------------------------
-- 1. Pure Single-Pass Reduction Function Summary
--------------------------------------------------------------------------------

collectPureReductions :: Array GoDecl -> ReductionMap
collectPureReductions decls =
  Map.fromFoldable $ Array.mapMaybe summarize decls
  where
  summarize = case _ of
    GoFunctionDecl fn -> do
      info <- matchPureReductionBody fn.params fn.body
      pure (Tuple fn.name.name info)
    _ -> Nothing

matchPureReductionBody :: Array (Tuple String GoType) -> GoExpr -> Maybe PureReductionFn
matchPureReductionBody params body = case body of
  GoBlock stmts -> case Array.filter (not <<< isDiscardStmt) stmts of
    [ GoReturn (GoCall (GoFuncLit [] inner ret _) []) ] -> matchStmts (Array.snoc inner (GoReturn ret))
    clean -> matchStmts clean
  GoReturn (GoCall (GoFuncLit [] stmts ret _) []) -> matchStmts (Array.snoc stmts (GoReturn ret))
  _ -> Nothing
  where
  matchStmts stmts =
    let
      clean = Array.filter (not <<< isDiscardStmt) stmts
    in
      case clean of
        [ GoAssign valsVar sliceExpr
        , GoAssign accVar initExpr
        , GoForRange hdr
            [ GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar valsVar2) (GoVar idxVar)))
            , GoMutate accVar2 (GoBinOp op (GoVar accVar3) elemExpr)
            ]
        , GoReturn retExpr
        ]
          | isSimpleIdent valsVar && isSimpleIdent accVar && isSimpleIdent elemVar
          , valsVar2 == valsVar && accVar2 == accVar && accVar3 == accVar
          , isPureAssociativeOp op
          , parseIndexOnlyRange hdr == Just { idxVar, rangeVar: valsVar } -> do
              Tuple sliceParamIdx sliceField <- matchParamSlice params sliceExpr
              let
                allowedElem = Set.singleton elemVar
              guardBool (isPureClosedExpr Set.empty initExpr)
              guardBool (isPureClosedExpr allowedElem elemExpr)
              wrapInt64 <- case retExpr of
                GoVar r | r == accVar -> Just false
                GoCall (GoVar "int64") [ GoVar r ] | r == accVar -> Just true
                _ -> Nothing
              pure { sliceParamIdx, sliceField, initExpr, elemVar, op, elemExpr, wrapInt64 }
        _ -> Nothing

  isDiscardStmt = case _ of
    GoMutate "_" (GoVar _) -> true
    GoRaw r -> String.indexOf (Pattern "_ = ") (String.trim r.text) == Just 0
    _ -> false

  matchParamSlice ps = case _ of
    GoVar v -> do
      idx <- Array.findIndex (\(Tuple pName _) -> pName == v) ps
      pure (Tuple idx Nothing)
    GoRecordFieldAccess (GoVar v) field -> do
      idx <- Array.findIndex (\(Tuple pName _) -> pName == v) ps
      pure (Tuple idx (Just field))
    _ -> Nothing

  isPureAssociativeOp op =
    op == "+" || op == "&" || op == "|" || op == "^"

--------------------------------------------------------------------------------
-- 2. Declaration Traversal (Disjoint Map Fusion + Multi-Reduction Fusion)
--------------------------------------------------------------------------------

optimizeDecl :: String -> ReductionMap -> GoDecl -> GoDecl
optimizeDecl modNameStr reductions = case _ of
  GoFunctionDecl fn ->
    GoFunctionDecl (fn { body = transformExpr modNameStr reductions 0 fn.body })
  other -> other

transformExpr :: String -> ReductionMap -> Int -> GoExpr -> GoExpr
transformExpr modNameStr reductions seed = go seed
  where
  go n = case _ of
    GoBlock stmts -> GoBlock (transformStmts modNameStr reductions n stmts)
    GoFor lbl stmts -> GoFor lbl (transformStmts modNameStr reductions n stmts)
    GoForRange hdr stmts -> GoForRange hdr (transformStmts modNameStr reductions n stmts)
    GoIfElse c y nStmts ->
      GoIfElse (go n c) (transformStmts modNameStr reductions (n + 1) y) (transformStmts modNameStr reductions (n + 2) nStmts)
    GoFuncBlock ps ss ty ->
      GoFuncBlock ps (transformStmts modNameStr reductions (n + 1) ss) ty
    GoFuncLit ps ss ret ty ->
      let
        ss' = transformStmts modNameStr reductions (n + 1) ss
        ret1 = go (n + 2) ret
        { preStmts, expr: ret2 } = fuseReductionsInExpr modNameStr reductions (n + 3) ret1
      in
        GoFuncLit ps (ss' <> preStmts) ret2 ty
    other -> mapGoExprChildren (go n) other

transformStmts :: String -> ReductionMap -> Int -> Array GoExpr -> Array GoExpr
transformStmts modNameStr reductions seed stmts0 =
  let
    -- Flatten nested GoBlock wrappers so adjacent slice loops are visible side-by-side.
    flat = flattenGoBlocks stmts0
    -- Pass 1: Fuse adjacent disjoint same-slice pointwise loops.
    afterPointwise = fusePointwiseLoops flat
    nextSeed base idx =
      let raw = base * 17 + idx + 1
      in if raw < 0 then 0 - raw else if raw > 999983 then raw `mod` 999983 else raw
    -- Pass 2: Recurse into sub-expressions and fuse multi-reduction calls in statements.
    afterRecurse = Array.concat $ Array.mapWithIndex
      (\i s ->
        let
          childSeed = nextSeed seed i
          s' = transformExpr modNameStr reductions childSeed s
        in fuseReductionsInStmt modNameStr reductions childSeed s')
      afterPointwise
  in
    afterRecurse

flattenGoBlocks :: Array GoExpr -> Array GoExpr
flattenGoBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenGoBlocks inner
  other -> [ other ]

--------------------------------------------------------------------------------
-- 3. Rule 1: Adjacent Disjoint Same-Slice Pointwise Mutation Fusion
--------------------------------------------------------------------------------

type PointwiseLoop =
  { valsVar :: String
  , sliceExpr :: GoExpr
  , idxVar :: String
  , elemVar :: String
  , fieldPath :: String
  , rhs :: GoExpr
  }

matchSimplePointwiseLoop :: GoExpr -> GoExpr -> Maybe PointwiseLoop
matchSimplePointwiseLoop assignStmt loopStmt = case assignStmt, loopStmt of
  GoAssign valsVar sliceExpr, GoForRange hdr [ GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar valsVar2) (GoVar idxVar))), GoMutate lhs rhs ]
    | valsVar2 == valsVar && isSimpleIdent valsVar2 && isSimpleIdent elemVar
    , isPureSliceSource sliceExpr
    , parseIndexOnlyRange hdr == Just { idxVar, rangeVar: valsVar }
    , Just fieldPath <- String.stripPrefix (Pattern (elemVar <> ".")) lhs
    , not (String.null fieldPath)
    , not (exprMentionsIdent valsVar rhs) && not (exprMentionsIdent idxVar rhs)
    , isPurePointwiseRhs elemVar rhs ->
        Just { valsVar, sliceExpr, idxVar, elemVar, fieldPath, rhs }
  _, _ -> Nothing

isPureSliceSource :: GoExpr -> Boolean
isPureSliceSource = case _ of
  GoVar _ -> true
  GoRecordFieldAccess inner _ -> isPureSliceSource inner
  GoSelector inner _ -> isPureSliceSource inner
  _ -> false

pathsDisjoint :: String -> String -> Boolean
pathsDisjoint a b =
  a /= b
    && String.indexOf (Pattern (a <> ".")) b /= Just 0
    && String.indexOf (Pattern (b <> ".")) a /= Just 0

-- True when `rhs` never reads any field path overlapping `forbiddenPath` on `elemVar`.
rhsDisjointFromPath :: String -> String -> GoExpr -> Boolean
rhsDisjointFromPath elemVar forbiddenPath = check
  where
  check expr = case extractElemFieldPath elemVar expr of
    Just readPath -> pathsDisjoint readPath forbiddenPath
    Nothing -> case expr of
      GoVar v -> v /= elemVar
      GoRaw r -> not (containsIdent elemVar r.text)
      other -> allGoExprChildren check other

extractElemFieldPath :: String -> GoExpr -> Maybe String
extractElemFieldPath elemVar = go
  where
  go = case _ of
    GoRecordFieldAccess (GoVar v) prop | v == elemVar -> Just (recordFieldName prop)
    GoSelector (GoVar v) f | v == elemVar -> Just f
    GoRecordFieldAccess inner prop -> map (\p -> p <> "." <> recordFieldName prop) (go inner)
    GoSelector inner f -> map (\p -> p <> "." <> f) (go inner)
    _ -> Nothing

isPurePointwiseRhs :: String -> GoExpr -> Boolean
isPurePointwiseRhs elemVar = isPureTotalExpr (Set.singleton elemVar)

fusePointwiseLoops :: Array GoExpr -> Array GoExpr
fusePointwiseLoops stmts = go 0 []
  where
  n = Array.length stmts

  go i acc
    | i >= n = acc
    | Just { nextIdx, fused } <- tryFuseAt i = go nextIdx (acc <> fused)
    | otherwise = case Array.index stmts i of
        Nothing -> acc
        Just s -> go (i + 1) (Array.snoc acc s)

  skipDiscards idx = case Array.index stmts idx of
    Just (GoMutate "_" (GoVar _)) -> skipDiscards (idx + 1)
    Just (GoRaw r) | String.indexOf (Pattern "_ = ") (String.trim r.text) == Just 0 -> skipDiscards (idx + 1)
    _ -> idx

  isDiscardStmt = case _ of
    GoMutate "_" (GoVar _) -> true
    GoRaw r -> String.indexOf (Pattern "_ = ") (String.trim r.text) == Just 0
    _ -> false

  -- Collect up to 8 pure mutations to strictly disjoint sibling fields of the
  -- same root record (`root.P_other = rhs`, where `P_other /= P_sliceField` and
  -- `rhs` is pure and independent of `root`/`valsA`) sitting between two
  -- same-slice loops so they can be placed right after the fused loop.
  collectIntervening sliceExpr valsA startIdx = case sliceExpr of
    GoRecordFieldAccess (GoVar root) field ->
      let
        slicePath = root <> "." <> recordFieldName field
        isSafe s = case s of
          GoMutate lhs rhs
            | not (exprMentionsIdent valsA rhs)
            , not (exprMentionsIdent root rhs)
            , not (containsIdent valsA lhs)
            , lhs /= root && lhs /= slicePath
            , String.indexOf (Pattern (slicePath <> ".")) lhs /= Just 0
            , String.indexOf (Pattern (root <> ".")) lhs == Just 0
            , isPureTotalExpr Set.empty rhs -> true
          _ -> false
        goInter idx acc
          | idx >= n || Array.length acc >= 8 = Tuple idx acc
          | otherwise = case Array.index stmts idx of
              Just s | isDiscardStmt s -> goInter (idx + 1) acc
              Just s | isSafe s -> goInter (idx + 1) (Array.snoc acc s)
              _ -> Tuple idx acc
      in goInter startIdx []
    _ -> Tuple (skipDiscards startIdx) []

  tryFuseAt i = do
    a0 <- Array.index stmts i
    let loopAIdx = skipDiscards (i + 1)
    a1 <- Array.index stmts loopAIdx
    loopA <- matchSimplePointwiseLoop a0 a1
    let Tuple b0Idx intervening = collectIntervening loopA.sliceExpr loopA.valsVar (loopAIdx + 1)
    b0 <- Array.index stmts b0Idx
    let b1Idx = skipDiscards (b0Idx + 1)
    b1 <- Array.index stmts b1Idx
    -- Ensure loopA.valsVar is not referenced after loopA.
    let restAfterB = Array.drop (b1Idx + 1) stmts
    guardBool (Array.all (not <<< exprMentionsIdent loopA.valsVar) restAfterB)
    -- Case 1: Direct second loop `valsB := sliceExpr; for iB := range valsB { ... }`
    case matchSimplePointwiseLoop b0 b1 of
      Just loopB
        | loopB.sliceExpr == loopA.sliceExpr
        , pathsDisjoint loopA.fieldPath loopB.fieldPath
        , rhsDisjointFromPath loopA.elemVar loopB.fieldPath loopA.rhs
        , rhsDisjointFromPath loopB.elemVar loopA.fieldPath loopB.rhs
        , Array.null intervening || (not (exprMentionsSliceRoot loopA.sliceExpr loopB.rhs) && Array.all (not <<< exprMentionsIdent loopB.valsVar) intervening)
        , Array.all (not <<< exprMentionsIdent loopB.valsVar) restAfterB ->
            let
              rhsB' = renameVar loopB.elemVar loopA.elemVar loopB.rhs
              fusedLoop = GoForRange (loopA.idxVar <> " := range " <> loopA.valsVar)
                [ GoAssign loopA.elemVar (GoPrefixOp "&" (GoIndex (GoVar loopA.valsVar) (GoVar loopA.idxVar)))
                , GoMutate (loopA.elemVar <> "." <> loopA.fieldPath) loopA.rhs
                , GoMutate (loopA.elemVar <> "." <> loopB.fieldPath) rhsB'
                ]
            in
              Just { nextIdx: b1Idx + 1, fused: [ a0, fusedLoop ] <> intervening }
      _ ->
        -- Case 2: Second statement is `valsB := sliceExpr; if invCond { for iB := range valsB { ... } } else { slowStmts }`
        case b0, b1 of
          GoAssign valsB sliceB, GoIfElse invCond [ fastLoopStmt ] slowStmts
            | isSimpleIdent valsB && sliceB == loopA.sliceExpr
            , Just loopB <- matchSimplePointwiseLoop (GoAssign valsB sliceB) fastLoopStmt
            , pathsDisjoint loopA.fieldPath loopB.fieldPath
            , rhsDisjointFromPath loopA.elemVar loopB.fieldPath loopA.rhs
            , rhsDisjointFromPath loopB.elemVar loopA.fieldPath loopB.rhs
            , isPureTotalExpr Set.empty invCond
            , not (exprMentionsSliceRoot loopA.sliceExpr invCond)
            , Array.null intervening
                || (not (exprMentionsSliceRoot loopA.sliceExpr loopB.rhs)
                    && Array.all (not <<< exprMentionsSliceRoot loopA.sliceExpr) slowStmts
                    && Array.all (not <<< exprMentionsIdent valsB) intervening)
            , Array.all (not <<< exprMentionsIdent valsB) restAfterB ->
                let
                  rhsB' = renameVar loopB.elemVar loopA.elemVar loopB.rhs
                  fusedFastLoop = GoForRange (loopA.idxVar <> " := range " <> loopA.valsVar)
                    [ GoAssign loopA.elemVar (GoPrefixOp "&" (GoIndex (GoVar loopA.valsVar) (GoVar loopA.idxVar)))
                    , GoMutate (loopA.elemVar <> "." <> loopA.fieldPath) loopA.rhs
                    , GoMutate (loopA.elemVar <> "." <> loopB.fieldPath) rhsB'
                    ]
                  slowWithA = [ a1, GoAssign valsB (GoVar loopA.valsVar) ] <> slowStmts
                in
                  Just { nextIdx: b1Idx + 1, fused: [ a0, GoIfElse invCond [ fusedFastLoop ] slowWithA ] <> intervening }
          _, _ -> Nothing

exprMentionsSliceRoot :: GoExpr -> GoExpr -> Boolean
exprMentionsSliceRoot sliceExpr target = case sliceRootVar sliceExpr of
  Just v -> exprMentionsIdent v target
  Nothing -> true
  where
  sliceRootVar = case _ of
    GoVar v -> Just v
    GoRecordFieldAccess inner _ -> sliceRootVar inner
    GoSelector inner _ -> sliceRootVar inner
    _ -> Nothing

--------------------------------------------------------------------------------
-- 4. Rule 2: Same-Slice Multi-Reduction Call Fusion
--------------------------------------------------------------------------------

type MatchedCall =
  { callIdx :: Int
  , baseVar :: String
  , sliceField :: Maybe String
  , info :: PureReductionFn
  }

fuseReductionsInStmt :: String -> ReductionMap -> Int -> GoExpr -> Array GoExpr
fuseReductionsInStmt modNameStr reductions seed stmt
  | Map.isEmpty reductions = [ stmt ]
  | otherwise = case stmt of
      GoReturn expr ->
        let r = fuseReductionsInExpr modNameStr reductions seed expr
        in Array.snoc r.preStmts (GoReturn r.expr)
      GoAssign dst expr ->
        let r = fuseReductionsInExpr modNameStr reductions seed expr
        in Array.snoc r.preStmts (GoAssign dst r.expr)
      GoMutate lhs expr ->
        let r = fuseReductionsInExpr modNameStr reductions seed expr
        in Array.snoc r.preStmts (GoMutate lhs r.expr)
      _ -> [ stmt ]

fuseReductionsInExpr :: String -> ReductionMap -> Int -> GoExpr -> { preStmts :: Array GoExpr, expr :: GoExpr }
fuseReductionsInExpr modNameStr reductions seed expr
  | Map.isEmpty reductions = { preStmts: [], expr }
  | otherwise =
      let
        collected = collectUnconditionalCalls modNameStr reductions expr
        -- Group calls by `Tuple baseVar sliceField`, keeping only groups with >= 2 calls.
        grouped :: Map (Tuple String (Maybe String)) (Array MatchedCall)
        grouped = foldl
          (\m mc ->
            let k = Tuple mc.baseVar mc.sliceField
            in Map.alter (\mb -> Just (Array.snoc (fromMaybe [] mb) mc)) k m)
          Map.empty
          collected
        fusibleGroups :: Array (Tuple (Tuple String (Maybe String)) (Array MatchedCall))
        fusibleGroups = Array.filter (\p -> Array.length (snd p) >= 2) (Map.toUnfoldable grouped)
      in
        if Array.null fusibleGroups then { preStmts: [], expr }
        else
          let
            built = foldl
              (\acc (Tuple (Tuple baseVar mbField) calls) ->
                let
                  gId = acc.groupIdx
                  valsVar = "__fr_vals_" <> show seed <> "_" <> show gId
                  idxVar = "__fr_i_" <> show seed <> "_" <> show gId
                  elemVar = "__fr_e_" <> show seed <> "_" <> show gId
                  sliceExpr = case mbField of
                    Nothing -> GoVar baseVar
                    Just f -> GoRecordFieldAccess (GoVar baseVar) f
                  initStmts = Array.mapWithIndex
                    (\k mc -> GoAssign ("__fr_acc_" <> show seed <> "_" <> show gId <> "_" <> show k) mc.info.initExpr)
                    calls
                  updateStmts = Array.mapWithIndex
                    (\k mc ->
                      let
                        accName = "__fr_acc_" <> show seed <> "_" <> show gId <> "_" <> show k
                        rhsElem = renameVar mc.info.elemVar elemVar mc.info.elemExpr
                      in GoMutate accName (GoBinOp mc.info.op (GoVar accName) rhsElem))
                    calls
                  loopStmt = GoForRange (idxVar <> " := range " <> valsVar)
                    (Array.cons (GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar valsVar) (GoVar idxVar)))) updateStmts)
                  replMap' = foldl
                    (\rm (Tuple k mc) ->
                      let
                        accName = "__fr_acc_" <> show seed <> "_" <> show gId <> "_" <> show k
                        replExpr = if mc.info.wrapInt64 then GoCall (GoVar "int64") [ GoVar accName ] else GoVar accName
                      in Map.insert mc.callIdx replExpr rm)
                    acc.replMap
                    (Array.mapWithIndex Tuple calls)
                in
                  { groupIdx: gId + 1
                  , preStmts: acc.preStmts <> [ GoAssign valsVar sliceExpr ] <> initStmts <> [ loopStmt ]
                  , replMap: replMap'
                  })
              { groupIdx: 0, preStmts: [], replMap: Map.empty }
              fusibleGroups
            rewrittenExpr = (replaceUnconditionalCalls modNameStr reductions built.replMap 0 expr).expr
          in
            { preStmts: built.preStmts, expr: rewrittenExpr }

collectUnconditionalCalls :: String -> ReductionMap -> GoExpr -> Array MatchedCall
collectUnconditionalCalls modNameStr reductions root = (go 0 [] root).calls
  where
  go nextId acc expr = case expr of
    GoCall fn args ->
      let
        afterArgs = foldl (\st a -> go st.nextId st.calls a) { nextId, calls: acc } args
      in
        case matchReductionCall modNameStr reductions fn args of
          Just { baseVar, sliceField, info } ->
            { nextId: afterArgs.nextId + 1
            , calls: Array.snoc afterArgs.calls { callIdx: afterArgs.nextId, baseVar, sliceField, info }
            }
          Nothing -> afterArgs
    GoBinOp op l r
      | op /= "&&" && op /= "||" ->
          let s1 = go nextId acc l
          in go s1.nextId s1.calls r
      | otherwise -> { nextId, calls: acc }
    GoPrefixOp _ inner -> go nextId acc inner
    GoTypeAssertion inner _ -> go nextId acc inner
    GoStructValue _ _ args -> foldl (\st a -> go st.nextId st.calls a) { nextId, calls: acc } args
    GoConstructor _ _ _ args -> foldl (\st a -> go st.nextId st.calls a) { nextId, calls: acc } args
    _ -> { nextId, calls: acc }

replaceUnconditionalCalls
  :: String
  -> ReductionMap
  -> Map Int GoExpr
  -> Int
  -> GoExpr
  -> { nextId :: Int, expr :: GoExpr }
replaceUnconditionalCalls modNameStr reductions replMap = go
  where
  go nextId expr = case expr of
    GoCall fn args ->
      let
        afterArgs = foldl
          (\st a ->
            let r = go st.nextId a
            in { nextId: r.nextId, args: Array.snoc st.args r.expr })
          { nextId, args: [] }
          args
      in
        case matchReductionCall modNameStr reductions fn args of
          Just _ ->
            let
              cid = afterArgs.nextId
              outExpr = case Map.lookup cid replMap of
                Just repl -> repl
                Nothing -> GoCall fn afterArgs.args
            in { nextId: cid + 1, expr: outExpr }
          Nothing -> { nextId: afterArgs.nextId, expr: GoCall fn afterArgs.args }
    GoBinOp op l r
      | op /= "&&" && op /= "||" ->
          let
            r1 = go nextId l
            r2 = go r1.nextId r
          in { nextId: r2.nextId, expr: GoBinOp op r1.expr r2.expr }
      | otherwise -> { nextId, expr }
    GoPrefixOp op inner ->
      let r1 = go nextId inner
      in { nextId: r1.nextId, expr: GoPrefixOp op r1.expr }
    GoTypeAssertion inner ty ->
      let r1 = go nextId inner
      in { nextId: r1.nextId, expr: GoTypeAssertion r1.expr ty }
    GoStructValue adt fields args ->
      let
        res = foldl (\st a -> let r = go st.nextId a in { nextId: r.nextId, args: Array.snoc st.args r.expr }) { nextId, args: [] } args
      in { nextId: res.nextId, expr: GoStructValue adt fields res.args }
    GoConstructor tag sym tArgs args ->
      let
        res = foldl (\st a -> let r = go st.nextId a in { nextId: r.nextId, args: Array.snoc st.args r.expr }) { nextId, args: [] } args
      in { nextId: res.nextId, expr: GoConstructor tag sym tArgs res.args }
    _ -> { nextId, expr }

matchReductionCall
  :: String
  -> ReductionMap
  -> GoExpr
  -> Array GoExpr
  -> Maybe { baseVar :: String, sliceField :: Maybe String, info :: PureReductionFn }
matchReductionCall modNameStr reductions fn args = do
  callee <- localCalleeName modNameStr fn
  info <- Map.lookup callee reductions
  sliceArg <- Array.index args info.sliceParamIdx
  baseVar <- case sliceArg of
    GoVar v -> Just v
    _ -> Nothing
  let
    otherArgsPure = Array.all identity
      (Array.mapWithIndex
        (\i a -> i == info.sliceParamIdx || isPureCallArg a)
        args)
  guardBool otherArgsPure
  pure { baseVar, sliceField: info.sliceField, info }

localCalleeName :: String -> GoExpr -> Maybe String
localCalleeName modNameStr = case _ of
  GoVar name -> Just name
  GoRef (LocalReference name) -> Just name
  GoRef (SymbolReference sym) | sym.owner == "generated/" <> modNameStr -> Just sym.name
  _ -> Nothing

isPureCallArg :: GoExpr -> Boolean
isPureCallArg = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoConstructor _ _ _ [] -> true
  GoRaw r ->
    let t = String.trim r.text
    in t == "nil" || t == "true" || t == "false" || t == "gopurs_runtime.Value{}"
  _ -> false

--------------------------------------------------------------------------------
-- 5. Pure Expression & Renaming Helpers
--------------------------------------------------------------------------------

isPureClosedExpr :: Set String -> GoExpr -> Boolean
isPureClosedExpr allowedVars = check
  where
  check = case _ of
    GoVar v -> Set.member v allowedVars
    GoInt _ -> true
    GoString _ -> true
    GoRaw r -> isPureRawLiteral (String.trim r.text)
    GoRecordFieldAccess inner _ -> check inner
    GoSelector inner _ -> check inner
    GoPrefixOp op inner | op == "!" || op == "-" || op == "^" -> check inner
    GoBinOp op l r
      | op == "+" || op == "-" || op == "*" || op == "&" || op == "|" || op == "^"
          || op == "<<" || op == ">>" || op == "==" || op == "!=" || op == "<" || op == "<="
          || op == ">" || op == ">=" || op == "&&" || op == "||" ->
          check l && check r
    GoCall (GoVar ty) [ arg ]
      | ty == "int64" || ty == "int32" || ty == "uint32" || ty == "uint64" || ty == "float64" ->
          check arg
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "IntAdd" || fn == "IntSub" || fn == "IntMul" || fn == "IntModPos64" || fn == "IntMod"
          || fn == "IntDiv" || fn == "IntDivPos64" || fn == "IntBitAnd" || fn == "IntBitOr"
          || fn == "IntBitXor" || fn == "IntShl" || fn == "IntShr" || fn == "IntZshr" ->
          Array.all check args
    _ -> false

isPureTotalExpr :: Set String -> GoExpr -> Boolean
isPureTotalExpr allowedVars = check
  where
  check = case _ of
    GoVar v -> Set.member v allowedVars || isSimpleIdent v
    GoInt _ -> true
    GoString _ -> true
    GoRaw r -> isPureRawLiteral (String.trim r.text)
    GoRecordFieldAccess inner _ -> check inner
    GoSelector inner _ -> check inner
    GoPrefixOp op inner | op == "!" || op == "-" || op == "^" -> check inner
    GoBinOp op l r
      | op == "+" || op == "-" || op == "*" || op == "&" || op == "|" || op == "^"
          || op == "<<" || op == ">>" || op == "==" || op == "!=" || op == "<" || op == "<="
          || op == ">" || op == ">=" || op == "&&" || op == "||" ->
          check l && check r
    GoCall (GoVar ty) [ arg ]
      | ty == "int64" || ty == "int32" || ty == "uint32" || ty == "uint64" || ty == "float64" ->
          check arg
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "IntAdd" || fn == "IntSub" || fn == "IntMul" || fn == "IntModPos64" || fn == "IntMod"
          || fn == "IntDiv" || fn == "IntDivPos64" || fn == "IntBitAnd" || fn == "IntBitOr"
          || fn == "IntBitXor" || fn == "IntShl" || fn == "IntShr" || fn == "IntZshr" ->
          Array.all check args
    _ -> false

isPureRawLiteral :: String -> Boolean
isPureRawLiteral t =
  t == "true" || t == "false" || isTypedNumLit "int64(" || isTypedNumLit "int32(" || isTypedNumLit "uint32(" || isTypedNumLit "float64("
  where
  isTypedNumLit prefix = case String.stripPrefix (Pattern prefix) t >>= String.stripSuffix (Pattern ")") of
    Just inner -> not (String.null inner) && Array.all isNumChar (String.split (Pattern "") inner)
    Nothing -> false
  isNumChar c = (c >= "0" && c <= "9") || c == "." || c == "-" || c == "+" || c == "e" || c == "E"

renameVar :: String -> String -> GoExpr -> GoExpr
renameVar oldName newName = go
  where
  go = case _ of
    GoVar v | v == oldName -> GoVar newName
    GoRef (LocalReference v) | v == oldName -> GoRef (LocalReference newName)
    other -> mapGoExprChildren go other

parseIndexOnlyRange :: String -> Maybe { idxVar :: String, rangeVar :: String }
parseIndexOnlyRange hdr =
  case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let
        idxVar = String.trim lhs
        rangeVar = String.trim rhs
      in
        if isSimpleIdent idxVar && isSimpleIdent rangeVar then Just { idxVar, rangeVar }
        else Nothing
    _ -> Nothing

guardBool :: Boolean -> Maybe Unit
guardBool true = Just unit
guardBool false = Nothing

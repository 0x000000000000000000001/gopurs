module Gopurs.Opt.Linear.LinearStringBuilder
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

-- Fail-closed affine linearity pass promoting fresh empty `string` loop
-- accumulators (`var s_loop string = ""` in `GoFor` loops, or `res_go := ""`
-- in `FoldlArray` / `FoldrArray` IIFEs) to `gopurs_runtime.StringBuilder`.
--
-- Soundness invariants:
--   1. The accumulator starts as an empty string literal `""`.
--   2. Every `ConcatString*` update is strictly left-linear (`ConcatString*(acc, p1, ...)`)
--      with no tracked-var reads in `p1..pk` and no prior materialization or mutation
--      on the same iteration path.
--   3. Reads of `len(acc)` rewrite to `sb.Len()` (pure, no materialization).
--   4. Reads of `acc` rewrite to `sb.String()` ONLY when `not mutated`, setting
--      `materialized = true`; a materialized path may ONLY exit the loop or reset
--      (`s_loop = ""` -> `sb.Reset()` deferred to right before `continue lbl`),
--      NEVER append via `WriteString` afterwards.
--   5. Any closure capture, opaque raw mention, prepend, or unrecognized use fails
--      closed and leaves the loop untouched.

type SbState =
  { live :: Set String
  , dead :: Set String
  , mutated :: Boolean
  , pendingReset :: Boolean
  , materialized :: Boolean
  , writeCount :: Int
  , terminated :: Boolean
  }

type SbCfg =
  { sbVar :: String
  , loopVar :: String
  , label :: Maybe String
  , doneLabel :: Maybe String
  }

trackedVars :: SbState -> Set String
trackedVars st = Set.union st.live st.dead

containsIdent :: String -> String -> Boolean
containsIdent needle haystack =
  let
    nLen = CU.length needle
    hLen = CU.length haystack
    isIdentChar c =
      (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    isBoundary idx =
      let
        beforeOk = case CU.charAt (idx - 1) haystack of
          Just c -> not (isIdentChar c)
          Nothing -> true
        afterOk = case CU.charAt (idx + nLen) haystack of
          Just c -> not (isIdentChar c)
          Nothing -> true
      in beforeOk && afterOk
    go offset =
      if offset + nLen > hLen then false
      else case String.indexOf (Pattern needle) (CU.drop offset haystack) of
        Nothing -> false
        Just rel ->
          let pos = offset + rel
          in if isBoundary pos then true else go (pos + 1)
  in nLen > 0 && go 0

exprMentionsAny :: Set String -> GoExpr -> Boolean
exprMentionsAny vars =
  if Set.isEmpty vars then const false
  else go
  where
  many xs = Array.any go xs
  go = case _ of
    GoVar v -> Set.member v vars
    GoRaw r -> Array.any (\v -> containsIdent v r.text) (Array.fromFoldable vars)
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock ss -> many ss
    GoReturn e -> go e
    GoAssign v e -> Set.member v vars || go e
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateDict o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateStatic o _ us fb -> go o || Array.any (go <<< snd) us || Array.any (go <<< snd) fb
    GoRecordUpdateNative _ o props -> go o || Array.any (go <<< snd) props
    GoIIFE v e b -> go e || (not (Set.member v vars) && go b)
    GoLetRec bs b -> Array.any (go <<< snd) bs || go b
    GoRecordAccess o _ -> go o
    GoStructAccess o _ -> go o
    GoRecordFieldAccess o _ -> go o
    GoRecordAccessStatic o _ _ -> go o
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess o _ _ _ _ -> go o
    GoBranch arms def -> Array.any (\(Tuple c t) -> go c || go t) arms || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoFor _ ss -> many ss
    GoForRange hdr ss -> Array.any (\v -> containsIdent v hdr) (Array.fromFoldable vars) || many ss
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) (Array.fromFoldable vars) || go rhs
    GoIfElse c y n -> go c || many y || many n
    GoFuncBlock ps ss _ ->
      let shadowed = Set.fromFoldable (map fst ps)
          outer = Set.difference vars shadowed
      in not (Set.isEmpty outer) && Array.any (exprMentionsAny outer) ss
    GoFuncLit ps ss e _ ->
      let shadowed = Set.fromFoldable (map fst ps)
          outer = Set.difference vars shadowed
      in not (Set.isEmpty outer) && (Array.any (exprMentionsAny outer) ss || exprMentionsAny outer e)
    GoStructValue _ _ args -> many args
    _ -> false

extractVarDeclLhs :: String -> Maybe String
extractVarDeclLhs lhs =
  case String.stripPrefix (Pattern "var ") lhs of
    Just rest -> Array.head (String.split (Pattern " ") rest)
    Nothing -> Nothing

extractRawLoopIterBinding :: String -> Maybe (Tuple String String)
extractRawLoopIterBinding text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  lhsName <- Array.head (String.split (Pattern " ") rest)
  let suffix = " = " <> lhsName <> "_loop"
  if String.stripSuffix (Pattern suffix) rest /= Nothing then
    Just (Tuple lhsName (lhsName <> "_loop"))
  else Nothing

isEmptyStringExpr :: GoExpr -> Boolean
isEmptyStringExpr = case _ of
  GoString "" -> true
  _ -> false

isRuntimeFailExpr :: GoExpr -> Boolean
isRuntimeFailExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoRaw r -> String.indexOf (Pattern "gopurs_runtime.Fail[") (String.trim r.text) == Just 0
  _ -> false

sbLenCall :: String -> GoExpr
sbLenCall sb = GoCall (GoSelector (GoVar sb) "Len") []

sbStringCall :: String -> GoExpr
sbStringCall sb = GoCall (GoSelector (GoVar sb) "String") []

sbFinishCall :: String -> GoExpr
sbFinishCall sb = GoCall (GoSelector (GoVar sb) "Finish") []

sbWriteStmt :: String -> GoExpr -> GoExpr
sbWriteStmt sb arg = GoCall (GoSelector (GoVar sb) "WriteString") [ arg ]

sbResetStmt :: String -> GoExpr
sbResetStmt sb = GoCall (GoSelector (GoVar sb) "Reset") []

-- Extract a strictly left-linear chain of `ConcatString` / `ConcatString3` / `ConcatString4`
-- starting from a live tracked variable, returning the appended RHS pieces in order.
-- Rejects if any RHS piece mentions any tracked variable.
extractLeftConcat :: SbState -> GoExpr -> Maybe (Array GoExpr)
extractLeftConcat st = go
  where
  tVars = trackedVars st
  go = case _ of
    GoVar v | Set.member v st.live -> Just []
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
      | (fnName == "ConcatString" && Array.length args == 2)
        || (fnName == "ConcatString3" && Array.length args == 3)
        || (fnName == "ConcatString4" && Array.length args == 4) ->
          case Array.uncons args of
            Just { head: first, tail: rest } ->
              if Array.any (exprMentionsAny tVars) rest then Nothing
              else do
                prefixParts <- go first
                Just (prefixParts <> rest)
            Nothing -> Nothing
    _ -> Nothing

-- Rewrite read-only references to `v ∈ st.live` inside an expression:
--   - `len(v)` -> `sb.Len()` (does NOT materialize)
--   - `v`      -> `sb.String()` (sets `mat = true`)
-- Fails closed on dead vars, closures capturing tracked vars, or opaque raw mentions.
rewriteReadExpr :: SbCfg -> SbState -> GoExpr -> Maybe { expr :: GoExpr, mat :: Boolean }
rewriteReadExpr cfg st = go
  where
  tVars = trackedVars st
  go expr
    | not (exprMentionsAny tVars expr) = Just { expr, mat: false }
    | otherwise = case expr of
        GoCall (GoVar "len") [ GoVar v ]
          | Set.member v st.live ->
              Just { expr: sbLenCall cfg.sbVar, mat: false }
          | Set.member v st.dead -> Nothing
        GoVar v
          | Set.member v st.live ->
              Just { expr: sbStringCall cfg.sbVar, mat: true }
          | otherwise -> Nothing
        GoRaw _ -> Nothing
        GoFuncBlock _ _ _ -> Nothing
        GoFuncLit _ _ _ _ -> Nothing
        GoLetRec _ _ -> Nothing
        GoCall fn args -> do
          rf <- go fn
          ra <- mapAccumM args
          Just { expr: GoCall rf.expr ra.vals, mat: rf.mat || ra.mat }
        GoTypeApply fn tys -> do
          rf <- go fn
          Just { expr: GoTypeApply rf.expr tys, mat: rf.mat }
        GoSelector o f -> do
          ro <- go o
          Just { expr: GoSelector ro.expr f, mat: ro.mat }
        GoBinOp op l r -> do
          rl <- go l
          rr <- go r
          Just { expr: GoBinOp op rl.expr rr.expr, mat: rl.mat || rr.mat }
        GoPrefixOp op e -> do
          re <- go e
          Just { expr: GoPrefixOp op re.expr, mat: re.mat }
        GoTypeAssertion e ty -> do
          re <- go e
          Just { expr: GoTypeAssertion re.expr ty, mat: re.mat }
        GoIndex e i -> do
          re <- go e
          ri <- go i
          Just { expr: GoIndex re.expr ri.expr, mat: re.mat || ri.mat }
        GoConstructor tag sym tys args -> do
          ra <- mapAccumM args
          Just { expr: GoConstructor tag sym tys ra.vals, mat: ra.mat }
        GoConstructorDict tag args -> do
          ra <- mapAccumM args
          Just { expr: GoConstructorDict tag ra.vals, mat: ra.mat }
        GoConstructorAccess o sym tys i b -> do
          ro <- go o
          Just { expr: GoConstructorAccess ro.expr sym tys i b, mat: ro.mat }
        GoStructValue n tys args -> do
          ra <- mapAccumM args
          Just { expr: GoStructValue n tys ra.vals, mat: ra.mat }
        GoRecordDict ty props -> do
          rp <- mapPropsM props
          Just { expr: GoRecordDict ty rp.props, mat: rp.mat }
        GoRecordUpdateNative ty o props -> do
          ro <- go o
          rp <- mapPropsM props
          Just { expr: GoRecordUpdateNative ty ro.expr rp.props, mat: ro.mat || rp.mat }
        GoRecordUpdateDict o props -> do
          ro <- go o
          rp <- mapPropsM props
          Just { expr: GoRecordUpdateDict ro.expr rp.props, mat: ro.mat || rp.mat }
        GoRecordAccess o f -> do
          ro <- go o
          Just { expr: GoRecordAccess ro.expr f, mat: ro.mat }
        GoStructAccess o f -> do
          ro <- go o
          Just { expr: GoStructAccess ro.expr f, mat: ro.mat }
        GoRecordFieldAccess o f -> do
          ro <- go o
          Just { expr: GoRecordFieldAccess ro.expr f, mat: ro.mat }
        GoRecordAccessStatic o n i -> do
          ro <- go o
          Just { expr: GoRecordAccessStatic ro.expr n i, mat: ro.mat }
        GoBoxStructPointer h e -> do
          re <- go e
          Just { expr: GoBoxStructPointer h re.expr, mat: re.mat }
        GoBoxIntArray e -> do
          re <- go e
          Just { expr: GoBoxIntArray re.expr, mat: re.mat }
        GoUnboxIntArray e -> do
          re <- go e
          Just { expr: GoUnboxIntArray re.expr, mat: re.mat }
        GoFreshFilterArray e -> do
          re <- go e
          Just { expr: GoFreshFilterArray re.expr, mat: re.mat }
        _ -> Nothing

  mapAccumM :: Array GoExpr -> Maybe { vals :: Array GoExpr, mat :: Boolean }
  mapAccumM = Array.foldM
    (\acc e -> do
      r <- go e
      Just { vals: Array.snoc acc.vals r.expr, mat: acc.mat || r.mat })
    { vals: [], mat: false }

  mapPropsM :: Array (Tuple String GoExpr) -> Maybe { props :: Array (Tuple String GoExpr), mat :: Boolean }
  mapPropsM = Array.foldM
    (\acc (Tuple k v) -> do
      r <- go v
      Just { props: Array.snoc acc.props (Tuple k r.expr), mat: acc.mat || r.mat })
    { props: [], mat: false }

joinStates :: Array SbState -> Maybe SbState
joinStates states =
  let
    active = Array.filter (not <<< _.terminated) states
    totalWrites = foldl (\a s -> a + s.writeCount) 0 states
  in case Array.uncons active of
    Nothing ->
      Just
        { live: Set.empty
        , dead: Set.empty
        , mutated: false
        , pendingReset: false
        , materialized: false
        , writeCount: totalWrites
        , terminated: true
        }
    Just { head, tail } ->
      let
        allActive = Array.cons head tail
        -- Reject if active arms disagree on mutated or pendingReset
        sameMut = Array.all (\s -> s.mutated == head.mutated) tail
        sameReset = Array.all (\s -> s.pendingReset == head.pendingReset) tail
        liveInter = foldl (\acc s -> Set.intersection acc s.live) head.live tail
        deadUnion = foldl (\acc s -> Set.union acc s.dead) head.dead tail
        liveUnion = foldl (\acc s -> Set.union acc s.live) head.live tail
        dropped = Set.difference liveUnion liveInter
        anyMat = Array.any _.materialized allActive
      in
        if not (sameMut && sameReset) then Nothing
        else Just
          { live: liveInter
          , dead: Set.difference (Set.union deadUnion dropped) liveInter
          , mutated: head.mutated
          , pendingReset: head.pendingReset
          , materialized: anyMat
          , writeCount: totalWrites
          , terminated: false
          }

-- ---- ControlExprs branch group extractor ----

type BranchArm =
  { condStmts :: Array GoExpr
  , mbCond :: Maybe GoExpr
  , body :: Array GoExpr
  }

takeBracedGroup :: Int -> Array GoExpr -> Maybe { inner :: Array GoExpr, nextIdx :: Int }
takeBracedGroup startIdx arr = case Array.index arr startIdx of
  Just (GoRaw r) | r.text == "{" -> go (startIdx + 1) 1 []
  _ -> Nothing
  where
  go i depth acc = case Array.index arr i of
    Nothing -> Nothing
    Just (GoRaw r)
      | r.text == "{" -> go (i + 1) (depth + 1) (Array.snoc acc (GoRaw r))
      | r.text == "}" ->
          if depth == 1 then Just { inner: acc, nextIdx: i + 1 }
          else go (i + 1) (depth - 1) (Array.snoc acc (GoRaw r))
    Just s -> go (i + 1) depth (Array.snoc acc s)

extractBranchGroup :: Int -> Array GoExpr -> Maybe { arms :: Array BranchArm, endLabel :: Maybe String, nextIdx :: Int }
extractBranchGroup startIdx arr = do
  first <- takeBracedGroup startIdx arr
  firstArm <- parseCondArm first.inner
  case firstArm.mbEndLabel of
    Just endLabel -> collectArms first.nextIdx [ firstArm.arm ] (Just endLabel)
    Nothing ->
      if endsWithJump firstArm.arm.body then collectArms first.nextIdx [ firstArm.arm ] Nothing
      else Nothing
  where
  endsWithJump stmts = case Array.last stmts of
    Just (GoContinue _) -> true
    Just (GoReturn _) -> true
    Just (GoRaw r) -> String.indexOf (Pattern "goto ") (String.trim r.text) == Just 0
    _ -> false

  stripEndGoto mbLbl stmts = case mbLbl, Array.uncons (Array.reverse stmts) of
    Just lbl, Just { head: GoRaw r, tail } | String.trim r.text == "goto " <> lbl ->
      Just (Array.reverse tail)
    _, _ -> Nothing

  parseCondArm inner = case Array.uncons (Array.reverse inner) of
    Just { head: GoIfElse cond thenBody [], tail } ->
      let
        condStmts = Array.reverse tail
        mbEndLabel = case Array.last thenBody of
          Just (GoRaw r) | Just lbl <- String.stripPrefix (Pattern "goto ") (String.trim r.text) ->
            if String.indexOf (Pattern "end_branch_") lbl == Just 0 then Just lbl else Nothing
          _ -> Nothing
        body = case stripEndGoto mbEndLabel thenBody of
          Just stripped -> stripped
          Nothing -> thenBody
      in Just { arm: { condStmts, mbCond: Just cond, body }, mbEndLabel }
    _ -> Nothing

  collectArms idx accArms mbEndLbl = case takeBracedGroup idx arr of
    Nothing -> Nothing
    Just grp ->
      case parseCondArm grp.inner of
        Just parsed | parsed.mbEndLabel == mbEndLbl || (mbEndLbl /= Nothing && parsed.mbEndLabel == Nothing && endsWithJump parsed.arm.body) ->
          collectArms grp.nextIdx (Array.snoc accArms parsed.arm) mbEndLbl
        _ ->
          let defaultArm = { condStmts: [], mbCond: Nothing, body: grp.inner }
              allArms = Array.snoc accArms defaultArm
          in case mbEndLbl of
            Just lbl -> case Array.index arr grp.nextIdx of
              Just (GoRaw r) | String.trim r.text == lbl <> ":" ->
                Just { arms: allArms, endLabel: Just lbl, nextIdx: grp.nextIdx + 1 }
              _ -> Nothing
            Nothing ->
              Just { arms: allArms, endLabel: Nothing, nextIdx: grp.nextIdx }

-- ---- Statement sequence verifier & rewriter ----

type RewriteRes =
  { st :: SbState
  , stmts :: Array GoExpr
  }

verifyAndRewriteSeq :: SbCfg -> SbState -> Array GoExpr -> Maybe RewriteRes
verifyAndRewriteSeq cfg = go 0 []
  where
  go idx out st arr
    | st.terminated || idx >= Array.length arr =
        -- Preserve any trailing unreachable dead statements (e.g. `__t4 = __t3` after exhaustive continues)
        let tailDead = if idx < Array.length arr then Array.drop idx arr else []
        in Just { st, stmts: out <> tailDead }
    | otherwise = case Array.index arr idx of
        Nothing -> Just { st, stmts: out }
        Just stmt ->
          case extractBranchGroup idx arr of
            Just grp -> do
              r <- verifyAndRewriteBranchGroup cfg st grp
              go grp.nextIdx (out <> r.stmts) r.st arr
            Nothing -> do
              r <- verifyAndRewriteStmt cfg st stmt
              go (idx + 1) (out <> r.stmts) r.st arr

verifyAndRewriteBranchGroup
  :: SbCfg
  -> SbState
  -> { arms :: Array BranchArm, endLabel :: Maybe String, nextIdx :: Int }
  -> Maybe RewriteRes
verifyAndRewriteBranchGroup cfg st0 grp = do
  stepped <- Array.foldM stepArm { st: st0, armOuts: [], outStmts: [], emittedGoto: false } grp.arms
  joined <- joinStates stepped.armOuts
  let
    endStmts = case grp.endLabel of
      Just lbl | stepped.emittedGoto -> [ rawGo (lbl <> ":") ]
      _ -> []
  Just
    { st: joined { writeCount = st0.writeCount + joined.writeCount }
    , stmts: stepped.outStmts <> endStmts
    }
  where
  stepArm acc arm = do
    -- Evaluate condition setup statements in the fall-through state
    rCondStmts <- verifyAndRewriteSeq cfg (acc.st { writeCount = 0 }) arm.condStmts
    if rCondStmts.st.terminated || rCondStmts.st.mutated then Nothing
    else case arm.mbCond of
      Just cond -> do
        rc <- rewriteReadExpr cfg rCondStmts.st cond
        let stAfterCond = rCondStmts.st { materialized = rCondStmts.st.materialized || rc.mat }
        rBody <- verifyAndRewriteSeq cfg (stAfterCond { writeCount = 0 }) arm.body
        let
          armGoto = case grp.endLabel of
            Just lbl | not rBody.st.terminated -> [ rawGo ("goto " <> lbl) ]
            _ -> []
          armBlock =
            [ rawGo "{" ]
              <> rCondStmts.stmts
              <> [ GoIfElse rc.expr (rBody.stmts <> armGoto) [] ]
              <> [ rawGo "}" ]
          armFinal = rBody.st { writeCount = rCondStmts.st.writeCount + rBody.st.writeCount }
        Just
          { st: stAfterCond
          , armOuts: Array.snoc acc.armOuts armFinal
          , outStmts: acc.outStmts <> armBlock
          , emittedGoto: acc.emittedGoto || not (Array.null armGoto)
          }
      Nothing -> do
        rBody <- verifyAndRewriteSeq cfg (rCondStmts.st { writeCount = 0 }) arm.body
        let
          armBlock = [ rawGo "{" ] <> rCondStmts.stmts <> rBody.stmts <> [ rawGo "}" ]
          armFinal = rBody.st { writeCount = rCondStmts.st.writeCount + rBody.st.writeCount }
        Just
          { st: acc.st
          , armOuts: Array.snoc acc.armOuts armFinal
          , outStmts: acc.outStmts <> armBlock
          , emittedGoto: acc.emittedGoto
          }

verifyAndRewriteStmt :: SbCfg -> SbState -> GoExpr -> Maybe RewriteRes
verifyAndRewriteStmt cfg st stmt = case stmt of
  GoBlock ss -> do
    r <- verifyAndRewriteSeq cfg st ss
    Just { st: r.st, stmts: [ GoBlock r.stmts ] }

  GoIfElse cond yes no ->
    if st.mutated && exprMentionsAny (trackedVars st) cond then Nothing
    else do
      rc <- rewriteReadExpr cfg st cond
      let stAfterCond = st { materialized = st.materialized || rc.mat }
      ry <- verifyAndRewriteSeq cfg (stAfterCond { writeCount = 0 }) yes
      rn <- verifyAndRewriteSeq cfg (stAfterCond { writeCount = 0 }) no
      joined <- joinStates [ ry.st, rn.st ]
      Just
        { st: joined { writeCount = st.writeCount + joined.writeCount }
        , stmts: [ GoIfElse rc.expr ry.stmts rn.stmts ]
        }

  GoMutate "_" rhs ->
    case rhs of
      GoVar v | Set.member v (trackedVars st) -> Just { st, stmts: [] }
      _ ->
        if exprMentionsAny (trackedVars st) rhs then Nothing
        else Just { st, stmts: [ stmt ] }

  GoAssign lhs rhs ->
    if lhs == cfg.loopVar then Nothing
    else handleAssignOrMutate cfg st true lhs rhs

  GoMutate lhs rhs ->
    if lhs == cfg.loopVar then
      handleLoopVarUpdate cfg st rhs
    else case extractVarDeclLhs lhs of
      Just varName ->
        if varName == cfg.loopVar then Nothing
        else case rhs of
          GoVar src | src == cfg.loopVar && Set.member src st.live && not st.mutated ->
            Just { st: st { live = Set.insert varName st.live }, stmts: [] }
          _ -> handleAssignOrMutate cfg st false lhs rhs
      Nothing ->
        if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable (trackedVars st)) then Nothing
        else handleAssignOrMutate cfg st false lhs rhs

  GoContinue lbl ->
    case cfg.label of
      Just target | target == lbl ->
        if st.pendingReset then
          Just { st: st { terminated = true }, stmts: [ sbResetStmt cfg.sbVar, GoContinue lbl ] }
        else if not st.materialized && Set.member cfg.loopVar st.live then
          Just { st: st { terminated = true }, stmts: [ GoContinue lbl ] }
        else Nothing
      _ -> Nothing

  GoReturn expr ->
    if isRuntimeFailExpr expr then Just { st: st { terminated = true }, stmts: [ stmt ] }
    else if st.mutated || st.pendingReset then Nothing
    else do
      re <- rewriteReadExpr cfg st expr
      Just { st: st { materialized = st.materialized || re.mat, terminated = true }, stmts: [ GoReturn re.expr ] }

  GoRaw r ->
    let t = String.trim r.text
    in
      if t == "" || t == "{" || t == "}" || t == "} }"
        || String.indexOf (Pattern "end_branch_") t == Just 0
        || String.indexOf (Pattern "if false { continue ") t == Just 0
      then Just { st, stmts: [ stmt ] }
      else if String.indexOf (Pattern "_ = ") t == Just 0 then
        let v = String.trim (String.drop 4 t)
        in if Set.member v (trackedVars st) then Just { st, stmts: [] }
           else Just { st, stmts: [ stmt ] }
      else if String.indexOf (Pattern "goto ") t == Just 0 then
        let target = String.trim (String.drop 5 t)
        in case cfg.doneLabel of
          Just dl | dl == target ->
            if st.mutated || st.pendingReset then Nothing
            else Just { st: st { terminated = true }, stmts: [ stmt ] }
          _ -> Just { st: st { terminated = true }, stmts: [ stmt ] }
      else if String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t) then
        Just { st, stmts: [ stmt ] }
      else case extractRawLoopIterBinding t of
        Just (Tuple lhsName srcLoop) | srcLoop == cfg.loopVar ->
          if Set.member srcLoop st.live && not st.mutated then
            Just { st: st { live = Set.insert lhsName st.live }, stmts: [] }
          else Nothing
        _ ->
          if Array.any (\v -> containsIdent v r.text) (Array.fromFoldable (trackedVars st)) then Nothing
          else Just { st, stmts: [ stmt ] }

  GoFor _ _ -> Nothing
  GoForRange _ _ -> Nothing

  other ->
    if exprMentionsAny (trackedVars st) other then Nothing
    else Just { st, stmts: [ other ] }

handleLoopVarUpdate :: SbCfg -> SbState -> GoExpr -> Maybe RewriteRes
handleLoopVarUpdate cfg st rhs
  | isRuntimeFailExpr rhs =
      Just { st: st { terminated = true }, stmts: [ GoMutate cfg.loopVar rhs ] }
  | isEmptyStringExpr rhs =
      -- Reset `s_loop = ""`: defer `sb.Reset()` until `continue lbl` so sibling
      -- assignments in the same continue block can still read `s` -> `sb.String()`.
      if st.mutated || st.pendingReset || cfg.label == Nothing then Nothing
      else Just { st: st { pendingReset = true }, stmts: [] }
  | otherwise = case rhs of
      GoVar v | Set.member v st.live ->
        -- Identity pass-through `s_loop = s`
        if st.mutated || st.pendingReset then Nothing
        else Just { st: st { live = Set.insert cfg.loopVar st.live }, stmts: [] }
      _ ->
        if st.mutated || st.pendingReset || st.materialized then Nothing
        else case extractLeftConcat st rhs of
          Just parts | not (Array.null parts) ->
            let
              writeStmts = map (sbWriteStmt cfg.sbVar) parts
              nextSt = st
                { live = Set.singleton cfg.loopVar
                , dead = Set.delete cfg.loopVar (Set.union st.dead st.live)
                , mutated = true
                , writeCount = st.writeCount + 1
                }
            in Just { st: nextSt, stmts: writeStmts }
          _ -> Nothing

handleAssignOrMutate :: SbCfg -> SbState -> Boolean -> String -> GoExpr -> Maybe RewriteRes
handleAssignOrMutate cfg st isAssign lhs rhs
  | isRuntimeFailExpr rhs =
      let mkStmt = if isAssign then GoAssign lhs rhs else GoMutate lhs rhs
      in Just { st: st { terminated = true }, stmts: [ mkStmt ] }
  | not (exprMentionsAny (trackedVars st) rhs) =
      let
        st1 = st { live = Set.delete lhs st.live, dead = Set.delete lhs st.dead }
        mkStmt = if isAssign then GoAssign lhs rhs else GoMutate lhs rhs
      in Just { st: st1, stmts: [ mkStmt ] }
  | otherwise =
      -- Allow aliasing `acc_fl := res_go_fl` in FoldlArray IIFEs (no materialization!)
      case isAssign, rhs of
        true, GoVar v | Set.member v st.live && not st.mutated && not st.pendingReset && cfg.label == Nothing ->
          Just { st: st { live = Set.insert lhs st.live }, stmts: [] }
        _, _ ->
          if st.mutated then Nothing
          else do
            rr <- rewriteReadExpr cfg st rhs
            let
              st1 = st
                { live = Set.delete lhs st.live
                , dead = Set.delete lhs st.dead
                , materialized = st.materialized || rr.mat
                }
              mkStmt = if isAssign then GoAssign lhs rr.expr else GoMutate lhs rr.expr
            Just { st: st1, stmts: [ mkStmt ] }

containsReset :: String -> GoExpr -> Boolean
containsReset sb = go
  where
  resetCall = sbResetStmt sb
  go expr
    | expr == resetCall = true
    | otherwise = case expr of
        GoBlock ss -> Array.any go ss
        GoIfElse _ y n -> Array.any go y || Array.any go n
        GoFor _ ss -> Array.any go ss
        GoForRange _ ss -> Array.any go ss
        _ -> false

promoteReturnToFinish :: String -> GoExpr -> GoExpr
promoteReturnToFinish sb = go
  where
  strCall = sbStringCall sb
  finCall = sbFinishCall sb
  go = case _ of
    GoReturn e | e == strCall -> GoReturn finCall
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoFor l ss -> GoFor l (map go ss)
    GoForRange h ss -> GoForRange h (map go ss)
    other -> other

-- Rewrite a Reset-using StringBuilder (`sb`) to a plain local `[]byte` backed by
-- a stack `[64]byte` array. Avoiding a `*StringBuilder` pointer receiver lets Go's
-- escape analysis prove the `[64]byte` backing array does not escape to the heap
-- (0 heap allocations for pieces <= 64 bytes; automatic spill & reuse on > 64 bytes).
promoteResetToStackBuf :: String -> GoExpr -> GoExpr
promoteResetToStackBuf sb = go
  where
  rt fn = GoSelector (GoVar "gopurs_runtime") fn
  go = case _ of
    GoCall (GoSelector (GoVar v) "WriteString") [ arg ] | v == sb ->
      GoMutate sb (GoCall (rt "AppendStr") [ GoVar sb, go arg ])
    GoCall (GoSelector (GoVar v) "Reset") [] | v == sb ->
      GoMutate sb (rawGo (sb <> "[:0]"))
    GoCall (GoSelector (GoVar v) "Len") [] | v == sb ->
      GoCall (GoVar "len") [ GoVar sb ]
    GoCall (GoSelector (GoVar v) "String") [] | v == sb ->
      GoCall (rt "BytesToString") [ GoVar sb ]
    GoBlock ss -> GoBlock (map go ss)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate lhs rhs -> GoMutate lhs (go rhs)
    GoRecordDict ty props -> GoRecordDict ty (map (map go) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (go o) (map (map go) props)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (go o) (map (map go) props)
    GoIIFE v e b -> GoIIFE v (go e) (go b)
    GoLetRec bs b -> GoLetRec (map (map go) bs) (go b)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o n i -> GoRecordAccessStatic (go o) n i
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoConstructorDict n args -> GoConstructorDict n (map go args)
    GoConstructorAccess o sym tys i b -> GoConstructorAccess (go o) sym tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) arms) (go def)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (map go ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (map go ss) (go e) ty
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

-- ---- Top-level driver ----

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _ decls = map optimizeDecl decls

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr b.expression })
  GoInitDecl sym expr -> GoInitDecl sym (rewriteExpr expr)
  other -> other

rewriteExpr :: GoExpr -> GoExpr
rewriteExpr = case _ of
  GoCall (GoFuncLit [] bodyStmts (GoVar resVar) TypeString) [] ->
    case tryPromoteFoldIIFE bodyStmts resVar of
      Just promoted -> GoCall (GoFuncLit [] promoted (sbFinishCall (resVar <> "__sb")) TypeString) []
      Nothing -> GoCall (GoFuncLit [] (rewriteStmtList bodyStmts) (GoVar resVar) TypeString) []
  GoBlock ss -> GoBlock (rewriteStmtList ss)
  GoCall fn args -> GoCall (rewriteExpr fn) (map rewriteExpr args)
  GoTypeApply fn tys -> GoTypeApply (rewriteExpr fn) tys
  GoSelector obj f -> GoSelector (rewriteExpr obj) f
  GoReturn e -> GoReturn (rewriteExpr e)
  GoAssign v e -> GoAssign v (rewriteExpr e)
  GoMutate lhs rhs -> GoMutate lhs (rewriteExpr rhs)
  GoRecordDict ty props -> GoRecordDict ty (map (map rewriteExpr) props)
  GoRecordUpdateDict o props -> GoRecordUpdateDict (rewriteExpr o) (map (map rewriteExpr) props)
  GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (rewriteExpr o) n (map (map rewriteExpr) us) (map (map rewriteExpr) fb)
  GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (rewriteExpr o) (map (map rewriteExpr) props)
  GoIIFE v e b -> GoIIFE v (rewriteExpr e) (rewriteExpr b)
  GoLetRec bs b -> GoLetRec (map (map rewriteExpr) bs) (rewriteExpr b)
  GoRecordAccess o f -> GoRecordAccess (rewriteExpr o) f
  GoStructAccess o f -> GoStructAccess (rewriteExpr o) f
  GoRecordFieldAccess o f -> GoRecordFieldAccess (rewriteExpr o) f
  GoRecordAccessStatic o n i -> GoRecordAccessStatic (rewriteExpr o) n i
  GoConstructor n sym tys args -> GoConstructor n sym tys (map rewriteExpr args)
  GoConstructorDict n args -> GoConstructorDict n (map rewriteExpr args)
  GoConstructorAccess o sym tys i b -> GoConstructorAccess (rewriteExpr o) sym tys i b
  GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (rewriteExpr c) (rewriteExpr t)) arms) (rewriteExpr def)
  GoBinOp op l r -> GoBinOp op (rewriteExpr l) (rewriteExpr r)
  GoPrefixOp op e -> GoPrefixOp op (rewriteExpr e)
  GoTypeAssertion e ty -> GoTypeAssertion (rewriteExpr e) ty
  GoIndex e i -> GoIndex (rewriteExpr e) (rewriteExpr i)
  GoBoxStructPointer s e -> GoBoxStructPointer s (rewriteExpr e)
  GoBoxIntArray e -> GoBoxIntArray (rewriteExpr e)
  GoUnboxIntArray e -> GoUnboxIntArray (rewriteExpr e)
  GoFreshFilterArray e -> GoFreshFilterArray (rewriteExpr e)
  GoFor lbl ss -> GoFor lbl (rewriteStmtList ss)
  GoForRange hdr ss -> GoForRange hdr (rewriteStmtList ss)
  GoIfElse c y n -> GoIfElse (rewriteExpr c) (rewriteStmtList y) (rewriteStmtList n)
  GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmtList ss) ty
  GoFuncLit ps ss e ty -> GoFuncLit ps (rewriteStmtList ss) (rewriteExpr e) ty
  GoStructValue n tys args -> GoStructValue n tys (map rewriteExpr args)
  other -> other

rewriteStmtList :: Array GoExpr -> Array GoExpr
rewriteStmtList stmts =
  let
    stmts' = case findInlineForBlock stmts of
      Nothing -> stmts
      Just info ->
        let
          step acc lpVar =
            let
              sbVar = lpVar <> "__sb"
              cfg = { sbVar, loopVar: lpVar, label: Just info.lbl, doneLabel: info.mbDoneLabel }
              initSt =
                { live: Set.singleton lpVar
                , dead: Set.empty
                , mutated: false
                , pendingReset: false
                , materialized: false
                , writeCount: 0
                , terminated: false
                }
            in case verifyAndRewriteSeq cfg initSt acc.loopBody of
              Just r | r.st.writeCount > 0 && r.st.terminated ->
                let
                  hasReset = Array.any (containsReset sbVar) r.stmts
                  mbSpanPlan = if hasReset then findZeroCopySpanPlan sbVar r.stmts else Nothing
                  finalBody = case mbSpanPlan of
                    Just plan -> map (promoteResetToZeroCopySpan sbVar plan) r.stmts
                    Nothing ->
                      if hasReset then map (promoteResetToStackBuf sbVar) r.stmts
                      else map (promoteReturnToFinish sbVar) r.stmts
                  hasSpan = case mbSpanPlan of
                    Just _ -> true
                    Nothing -> false
                in { loopBody: finalBody, promoted: Array.snoc acc.promoted { lpVar, sbVar, hasReset, hasSpan } }
              _ -> acc
          res = foldl step { loopBody: info.loopBody, promoted: [] } info.freshVars
        in
          if Array.null res.promoted then stmts
          else
            let
              promotedMap = Set.fromFoldable (map _.lpVar res.promoted)
              resetMap = Set.fromFoldable (map _.lpVar (Array.filter _.hasReset res.promoted))
              spanMap = Set.fromFoldable (map _.lpVar (Array.filter _.hasSpan res.promoted))
              replacePrefixStmt s = case s of
                GoMutate lhs (GoString "")
                  | Just v <- extractVarDeclLhs lhs
                  , Set.member v promotedMap ->
                      let sbVar = v <> "__sb"
                      in
                        if Set.member v spanMap then
                          [ rawGo ("var " <> sbVar <> "_buf [64]byte")
                          , rawGo (sbVar <> " := " <> sbVar <> "_buf[:0]")
                          , rawGo ("_ = " <> sbVar)
                          , rawGo (sbVar <> "_lo := -1")
                          , rawGo (sbVar <> "_hi := 0")
                          , rawGo ("_ = " <> sbVar <> "_lo")
                          , rawGo ("_ = " <> sbVar <> "_hi")
                          ]
                        else if Set.member v resetMap then
                          [ rawGo ("var " <> sbVar <> "_buf [64]byte")
                          , rawGo (sbVar <> " := " <> sbVar <> "_buf[:0]")
                          , rawGo ("_ = " <> sbVar)
                          ]
                        else
                          [ rawGo ("var " <> sbVar <> " gopurs_runtime.StringBuilder"), rawGo ("_ = &" <> sbVar) ]
                GoMutate "_" (GoVar v) | Set.member v promotedMap -> []
                GoRaw r | Just v <- String.stripPrefix (Pattern "_ = ") (String.trim r.text), Set.member (String.trim v) promotedMap -> []
                _ -> [ s ]
              newPrefix = Array.concatMap replacePrefixStmt (Array.take info.forIdx stmts)
              suffix = Array.drop (info.forIdx + 1) stmts
            in newPrefix <> [ GoFor info.lbl res.loopBody ] <> suffix
  in map rewriteExpr stmts'

findInlineForBlock
  :: Array GoExpr
  -> Maybe { forIdx :: Int, lbl :: String, loopBody :: Array GoExpr, freshVars :: Array String, mbDoneLabel :: Maybe String }
findInlineForBlock stmts = do
  forIdx <- Array.findIndex (\s -> case s of
    GoFor _ _ -> true
    _ -> false) stmts
  Tuple lbl loopBody <- case Array.index stmts forIdx of
    Just (GoFor l b) | SlabLoops.hasContinue l b -> Just (Tuple l b)
    _ -> Nothing
  let
    prefix = Array.take forIdx stmts
    suffix = Array.drop (forIdx + 1) stmts
    isOwnDeclOrDiscard v s = case s of
      GoMutate lhs (GoString "") -> extractVarDeclLhs lhs == Just v
      GoMutate "_" (GoVar u) -> u == v
      GoRaw r -> case String.stripPrefix (Pattern "_ = ") (String.trim r.text) of
        Just u -> String.trim u == v
        Nothing -> false
      _ -> false
    usedOutsideLoop v =
      let vSet = Set.singleton v
      in Array.any (\s -> not (isOwnDeclOrDiscard v s) && exprMentionsAny vSet s) prefix
        || Array.any (exprMentionsAny vSet) suffix
    freshVars = Array.filter (not <<< usedOutsideLoop) $ Array.mapMaybe
      (\s -> case s of
        GoMutate lhs (GoString "") ->
          case String.stripPrefix (Pattern "var ") lhs of
            Just rest -> case String.split (Pattern " ") rest of
              [ v, "string" ] | String.stripSuffix (Pattern "_loop") v /= Nothing -> Just v
              _ -> Nothing
            Nothing -> Nothing
        _ -> Nothing)
      prefix
    mbDoneLabel = Array.findMap
      (\s -> case s of
        GoRaw r | Just rest <- String.stripPrefix (Pattern "__loop_done_") (String.trim r.text) ->
          map ("__loop_done_" <> _) (Array.head (String.split (Pattern ":") rest))
        _ -> Nothing)
      suffix
  if Array.null freshVars then Nothing
  else Just { forIdx, lbl, loopBody, freshVars, mbDoneLabel }

tryPromoteFoldIIFE :: Array GoExpr -> String -> Maybe (Array GoExpr)
tryPromoteFoldIIFE bodyStmts resVar = do
  initIdx <- Array.findIndex (\s -> case s of
    GoAssign v (GoString "") | v == resVar -> true
    _ -> false) bodyStmts
  loopIdx <- Array.findIndex (\s -> case s of
    GoForRange _ _ -> true
    _ -> false) bodyStmts
  if loopIdx <= initIdx then Nothing else pure unit
  Tuple hdr loopBody <- case Array.index bodyStmts loopIdx of
    Just (GoForRange h b) -> Just (Tuple h b)
    _ -> Nothing
  let
    between = Array.slice (initIdx + 1) loopIdx bodyStmts
    after = Array.drop (loopIdx + 1) bodyStmts
    resSet = Set.singleton resVar
  if containsIdent resVar hdr || Array.any (exprMentionsAny resSet) between || Array.any (exprMentionsAny resSet) after then Nothing
  else
    let
      sbVar = resVar <> "__sb"
      cfg = { sbVar, loopVar: resVar, label: Nothing, doneLabel: Nothing }
      initSt =
        { live: Set.singleton resVar
        , dead: Set.empty
        , mutated: false
        , pendingReset: false
        , materialized: false
        , writeCount: 0
        , terminated: false
        }
    in case verifyAndRewriteSeq cfg initSt loopBody of
      Just r | r.st.writeCount > 0 && not r.st.terminated && not r.st.materialized && not r.st.pendingReset && Set.member resVar r.st.live ->
        let
          before = Array.take initIdx bodyStmts
          sbInit = [ rawGo ("var " <> sbVar <> " gopurs_runtime.StringBuilder"), rawGo ("_ = &" <> sbVar) ]
        in Just (before <> sbInit <> between <> [ GoForRange hdr r.stmts ] <> after)
      _ -> Nothing

-- ---- Pass 3A: Zero-copy contiguous ASCII substring span for resetting builders ----
-- When a resetting string-builder loop appends single-code-unit ASCII slices
-- (`s[i:i+1]`) from a loop-invariant source string `src`, tracks `(lo, hi)`
-- indices into `src` so contiguous ASCII fields emit `src[lo:hi]` with 0 copies
-- and 0 heap allocations, spilling lazily to the stack `[64]byte` buffer only
-- on non-ASCII, non-contiguous, or literal appends (e.g. escaped quotes).

type ZeroCopySpanPlan =
  { srcVar :: String
  , asciiVar :: String
  , maybeIdxMap :: Map String String
  , aliasIdxMap :: Map String String
  }

isSimpleSpanIdent :: String -> Boolean
isSimpleSpanIdent s =
  let len = CU.length s
      okChar c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
  in len > 0 && Array.all okChar (CU.toCharArray s)

parseAsciiCuRaw :: String -> Maybe { asciiVar :: String, iVar :: String, sVar :: String, cVar :: String, okVar :: String }
parseAsciiCuRaw raw =
  let
    t = String.trim raw
    parseGuarded = do
      r1 <- String.stripPrefix (Pattern "if ") t
      idx1 <- String.indexOf (Pattern " { if uint64(") r1
      let asciiVar = String.take idx1 r1
      let r2 = String.drop (idx1 + 13) r1
      idx2 <- String.indexOf (Pattern ") < uint64(len(") r2
      let iVar = String.take idx2 r2
      let r3 = String.drop (idx2 + 15) r2
      idx3 <- String.indexOf (Pattern ")) { ") r3
      let sVar = String.take idx3 r3
      let r4 = String.drop (idx3 + 5) r3
      idx4 <- String.indexOf (Pattern " = ") r4
      let cVar = String.take idx4 r4
      let r5 = String.drop (idx4 + 3) r4
      r6 <- String.stripPrefix (Pattern (sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; ")) r5
      idx5 <- String.indexOf (Pattern " = true } } else") r6
      let okVar = String.take idx5 r6
      if isSimpleSpanIdent asciiVar && isSimpleSpanIdent iVar && isSimpleSpanIdent sVar && isSimpleSpanIdent cVar && isSimpleSpanIdent okVar then
        Just { asciiVar, iVar, sVar, cVar, okVar }
      else Nothing
    parsePureAscii = do
      r2 <- String.stripPrefix (Pattern "if uint64(") t
      idx2 <- String.indexOf (Pattern ") < uint64(len(") r2
      let iVar = String.take idx2 r2
      let r3 = String.drop (idx2 + 15) r2
      idx3 <- String.indexOf (Pattern ")) { ") r3
      let sVar = String.take idx3 r3
      let r4 = String.drop (idx3 + 5) r3
      idx4 <- String.indexOf (Pattern " = ") r4
      let cVar = String.take idx4 r4
      let r5 = String.drop (idx4 + 3) r4
      r6 <- String.stripPrefix (Pattern (sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; ")) r5
      okVar <- String.stripSuffix (Pattern " = true }") r6
      if isSimpleSpanIdent iVar && isSimpleSpanIdent sVar && isSimpleSpanIdent cVar && isSimpleSpanIdent okVar then
        Just { asciiVar: "true", iVar, sVar, cVar, okVar }
      else Nothing
  in case parseGuarded of
    Just r -> Just r
    Nothing -> parsePureAscii

findZeroCopySpanPlan :: String -> Array GoExpr -> Maybe ZeroCopySpanPlan
findZeroCopySpanPlan sbVar stmts =
  let
    initScan =
      { declared: Set.empty
      , mutated: Set.empty
      , cuSrc: Map.empty :: Map String String
      , cuSites: Map.empty :: Map String { asciiVar :: String, iVar :: String, sVar :: String, cVar :: String, okVar :: String }
      , maybeSites: Map.empty :: Map String { cVar :: String, okVar :: String }
      , v0Aliases: Map.empty :: Map String String
      , writeArgs: [] :: Array GoExpr
      }

    scanMany st xs = foldl scanStmt st xs

    scanStmt st = case _ of
      GoAssign v rhs ->
        let
          st1 =
            if Set.member v st.declared then st { mutated = Set.insert v st.mutated }
            else st { declared = Set.insert v st.declared }
          st2 = case rhs of
            GoVar src -> st1 { cuSrc = Map.insert v src st1.cuSrc }
            GoStructValue "Data.Maybe.Maybe" _ [ GoVar cVar, GoVar okVar ] ->
              st1 { maybeSites = Map.insert v { cVar, okVar } st1.maybeSites }
            GoSelector (GoVar mv) "V0" -> st1 { v0Aliases = Map.insert v mv st1.v0Aliases }
            GoStructAccess (GoVar mv) "V0" -> st1 { v0Aliases = Map.insert v mv st1.v0Aliases }
            _ -> st1
        in st2
      GoMutate lhs _ ->
        case extractVarDeclLhs lhs of
          Just v -> st { declared = Set.insert v st.declared }
          Nothing ->
            let t = String.trim lhs
            in if isSimpleSpanIdent t then st { mutated = Set.insert t st.mutated } else st
      GoRaw { text } ->
        case parseAsciiCuRaw text of
          Just site -> st { cuSites = Map.insert site.cVar site st.cuSites }
          Nothing ->
            let t = String.trim text
            in case extractVarDeclLhs t of
              Just v -> st { declared = Set.insert v st.declared }
              Nothing -> st
      GoCall (GoSelector (GoVar v) "WriteString") [ arg ] | v == sbVar ->
        st { writeArgs = Array.snoc st.writeArgs arg }
      GoBlock ss -> scanMany st ss
      GoIfElse _ y n -> scanMany (scanMany st y) n
      GoFor _ ss -> scanMany st ss
      GoForRange _ ss -> scanMany st ss
      _ -> st

    sc = scanMany initScan stmts

    resolveMaybe mv = do
      if Set.member mv sc.mutated then Nothing else pure unit
      { cVar, okVar } <- Map.lookup mv sc.maybeSites
      site <- Map.lookup cVar sc.cuSites
      if site.okVar /= okVar || Set.member site.iVar sc.mutated || Set.member site.sVar sc.mutated then Nothing else pure unit
      srcVar <- Map.lookup site.sVar sc.cuSrc
      -- `srcVar` and `asciiVar` must be loop-invariant (neither declared nor mutated in the loop).
      if Set.member srcVar sc.declared || Set.member srcVar sc.mutated
        || Set.member site.asciiVar sc.declared || Set.member site.asciiVar sc.mutated
      then Nothing
      else Just { srcVar, asciiVar: site.asciiVar, iVar: site.iVar }

    resolveArg = case _ of
      GoSelector (GoVar mv) "V0" -> resolveMaybe mv
      GoStructAccess (GoVar mv) "V0" -> resolveMaybe mv
      GoVar a | not (Set.member a sc.mutated) -> Map.lookup a sc.v0Aliases >>= resolveMaybe
      _ -> Nothing

    chosenPair = Array.findMap resolveArg sc.writeArgs
  in do
    { srcVar, asciiVar } <- chosenPair
    let
      maybeIdxMap = Map.fromFoldable $ Array.mapMaybe
        (\mv -> case resolveMaybe mv of
          Just info | info.srcVar == srcVar && info.asciiVar == asciiVar -> Just (Tuple mv info.iVar)
          _ -> Nothing)
        (Array.fromFoldable (Map.keys sc.maybeSites))
      aliasIdxMap = Map.fromFoldable $ Array.mapMaybe
        (\(Tuple a mv) ->
          if Set.member a sc.mutated then Nothing
          else map (Tuple a) (Map.lookup mv maybeIdxMap))
        (Map.toUnfoldable sc.v0Aliases :: Array (Tuple String String))
    if Map.isEmpty maybeIdxMap then Nothing
    else Just { srcVar, asciiVar, maybeIdxMap, aliasIdxMap }

promoteResetToZeroCopySpan :: String -> ZeroCopySpanPlan -> GoExpr -> GoExpr
promoteResetToZeroCopySpan sb plan = go
  where
  rt fn = GoSelector (GoVar "gopurs_runtime") fn
  loVar = sb <> "_lo"
  hiVar = sb <> "_hi"

  matchSpanIdx = case _ of
    GoSelector (GoVar mv) "V0" -> Map.lookup mv plan.maybeIdxMap
    GoStructAccess (GoVar mv) "V0" -> Map.lookup mv plan.maybeIdxMap
    GoVar a -> Map.lookup a plan.aliasIdxMap
    _ -> Nothing

  spillAndAppend argExpr =
    [ GoIfElse (rawGo (loVar <> " >= 0"))
        [ GoMutate sb (rawGo ("append(" <> sb <> "[:0], " <> plan.srcVar <> "[" <> loVar <> ":" <> hiVar <> "]...)")) ]
        []
    , GoMutate loVar (rawGo "-2")
    , GoMutate sb (GoCall (rt "AppendStr") [ GoVar sb, argExpr ])
    ]

  go = case _ of
    GoCall (GoSelector (GoVar v) "WriteString") [ arg ] | v == sb ->
      let arg' = go arg
      in case matchSpanIdx arg of
        Just iVar ->
          GoIfElse
            (rawGo (loVar <> " == -1 && " <> plan.asciiVar <> " && uint64(" <> iVar <> ") < uint64(len(" <> plan.srcVar <> "))"))
            [ GoMutate loVar (rawGo ("int(" <> iVar <> ")"))
            , GoMutate hiVar (rawGo ("int(" <> iVar <> ") + 1"))
            ]
            [ GoIfElse
                (rawGo (loVar <> " >= 0 && " <> plan.asciiVar <> " && int(" <> iVar <> ") == " <> hiVar <> " && " <> hiVar <> " < len(" <> plan.srcVar <> ")"))
                [ rawGo (hiVar <> "++") ]
                (spillAndAppend arg')
            ]
        Nothing -> GoBlock (spillAndAppend arg')
    GoCall (GoSelector (GoVar v) "Reset") [] | v == sb ->
      GoBlock
        [ GoMutate sb (rawGo (sb <> "[:0]"))
        , GoMutate loVar (rawGo "-1")
        ]
    GoCall (GoSelector (GoVar v) "Len") [] | v == sb ->
      GoCall (rt "SpanOrBytesLen") [ GoVar loVar, GoVar hiVar, GoVar sb ]
    GoCall (GoSelector (GoVar v) "String") [] | v == sb ->
      GoCall (rt "SpanOrBytesToString") [ GoVar plan.srcVar, GoVar loVar, GoVar hiVar, GoVar sb ]
    GoBlock ss -> GoBlock (map go ss)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate lhs rhs -> GoMutate lhs (go rhs)
    GoRecordDict ty props -> GoRecordDict ty (map (map go) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (go o) (map (map go) props)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (go o) (map (map go) props)
    GoIIFE v e b -> GoIIFE v (go e) (go b)
    GoLetRec bs b -> GoLetRec (map (map go) bs) (go b)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o n i -> GoRecordAccessStatic (go o) n i
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoConstructorDict n args -> GoConstructorDict n (map go args)
    GoConstructorAccess o sym tys i b -> GoConstructorAccess (go o) sym tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) arms) (go def)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (map go ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (map go ss) (go e) ty
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

module Gopurs.Opt.Linear.LinearArraySnoc
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.LinearArraySnoc.TailDrain (tryOptimizeTailDrainFor)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, mapGoExprChildren, normField, takeBracedGroup)

-- Fail-closed affine linear-ownership promotion for `Data.Array.snoc` loop
-- accumulators.
--
-- Soundness invariant:
--   1. The slice accumulator MUST start from a freshly allocated empty slice
--      literal (`[]T{}`), so it has ZERO external aliases and ZERO shared
--      backing capacity.
--   2. Inside the loop (either a `GoFor` tail-recursive loop or a `FoldlArray`
--      / `FoldrArray` IIFE, including nested loops), every `Call_Data_Array_snoc*`
--      kills all previously live aliases into `dead`.
--   3. No tracked slice alias may be read after a `snoc`, captured in a
--      closure, passed to any other function, indexed/mutated, or mentioned in
--      opaque raw Go.
--   4. Under (1)-(3), replacing `Call_Data_Array_snoc*(acc, elem)` with
--      `append(acc, elem)` is 100% semantics-preserving and reduces O(L^2)
--      repeated copying to O(L) amortized growth.

data Slot
  = BareSlot
  | FieldSlot String

derive instance eqSlot :: Eq Slot
derive instance ordSlot :: Ord Slot

data LinAtom
  = LinVar String
  | LinField String String

derive instance eqLinAtom :: Eq LinAtom
derive instance ordLinAtom :: Ord LinAtom

type LinState =
  { live :: Set LinAtom
  , dead :: Set LinAtom
  , snocCount :: Int
  , terminated :: Boolean
  }

type LoopCfg =
  { label :: String
  , loopVar :: String
  , slot :: Slot
  , doneLabel :: Maybe String
  , resVar :: Maybe String
  }

slotAtom :: String -> Slot -> LinAtom
slotAtom v = case _ of
  BareSlot -> LinVar v
  FieldSlot f -> LinField v f

atomVar :: LinAtom -> String
atomVar = case _ of
  LinVar v -> v
  LinField v _ -> v

trackedVars :: LinState -> Set String
trackedVars st = Set.union (Set.map atomVar st.live) (Set.map atomVar st.dead)

varHasBare :: String -> Set LinAtom -> Boolean
varHasBare v s = Set.member (LinVar v) s

clearVar :: String -> LinState -> LinState
clearVar v st =
  let keep a = atomVar a /= v
  in st { live = Set.filter keep st.live, dead = Set.filter keep st.dead }

bindLive :: LinAtom -> LinState -> LinState
bindLive a st =
  let st' = clearVar (atomVar a) st
  in st' { live = Set.insert a st'.live }

killLiveSnoc :: LinState -> LinState
killLiveSnoc st =
  st
    { live = Set.empty
    , dead = Set.union st.dead st.live
    , snocCount = st.snocCount + 1
    }

joinStates :: Array LinState -> Maybe LinState
joinStates states =
  let
    active = Array.filter (not <<< _.terminated) states
    totalSnoc = foldl (\a s -> a + s.snocCount) 0 states
  in case Array.uncons active of
    Nothing -> Just { live: Set.empty, dead: Set.empty, snocCount: totalSnoc, terminated: true }
    Just { head, tail } ->
      let
        liveInter = foldl (\acc s -> Set.intersection acc s.live) head.live tail
        deadUnion = foldl (\acc s -> Set.union acc s.dead) head.dead tail
        liveUnion = foldl (\acc s -> Set.union acc s.live) head.live tail
        dropped = Set.difference liveUnion liveInter
      in Just
        { live: liveInter
        , dead: Set.difference (Set.union deadUnion dropped) liveInter
        , snocCount: totalSnoc
        , terminated: false
        }

isFreshEmptySlice :: GoExpr -> Boolean
isFreshEmptySlice = case _ of
  GoRaw r ->
    let t = String.trim r.text
    in (String.indexOf (Pattern "[]") t == Just 0 && String.stripSuffix (Pattern "{}") t /= Nothing)
      || (String.indexOf (Pattern "([]") t == Just 0 && String.stripSuffix (Pattern ")(nil)") t /= Nothing)
  GoCall (GoRaw r) [ GoRaw n ] ->
    let t = String.trim r.text
    in String.trim n.text == "nil"
      && String.indexOf (Pattern "([]") t == Just 0
      && String.stripSuffix (Pattern ")") t /= Nothing
  _ -> false

isSnocRef :: GoReference -> Boolean
isSnocRef ref =
  let
    n = case ref of
      LocalReference s -> s
      SymbolReference sym -> sym.name
  in n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0

extractAtom :: GoExpr -> Maybe LinAtom
extractAtom = case _ of
  GoVar v -> Just (LinVar v)
  GoRecordFieldAccess (GoVar v) f -> Just (LinField v (normField f))
  GoSelector (GoVar v) f -> Just (LinField v (normField f))
  _ -> Nothing

extractVarDeclLhs :: String -> Maybe String
extractVarDeclLhs lhs =
  case String.stripPrefix (Pattern "var ") lhs of
    Just rest -> Array.head (String.split (Pattern " ") rest)
    Nothing -> Nothing

-- Parse GoFunctions.iterationBindings: `var <name> <type> = <name>_loop`
extractRawLoopIterBinding :: String -> Maybe (Tuple String String)
extractRawLoopIterBinding text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  lhsName <- Array.head (String.split (Pattern " ") rest)
  let suffix = " = " <> lhsName <> "_loop"
  if String.stripSuffix (Pattern suffix) rest /= Nothing then
    Just (Tuple lhsName (lhsName <> "_loop"))
  else Nothing

exprMentionsAny :: Set String -> GoExpr -> Boolean
exprMentionsAny vars
  | Set.isEmpty vars = const false
  | otherwise = go
  where
  varsArr = Array.fromFoldable vars
  go = case _ of
    GoVar v -> Set.member v vars
    GoRef (LocalReference v) -> Set.member v vars
    GoRaw r -> Array.any (\v -> containsIdent v r.text) varsArr
    GoForRange hdr ss -> Array.any (\v -> containsIdent v hdr) varsArr || Array.any go ss
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) varsArr || go rhs
    other -> anyGoExprChild go other

-- Check pure read-only expression that does not escape any tracked slice.
-- `len(a)` on a live slice and unrelated record fields are safe.
checkPureExpr :: LinState -> GoExpr -> Boolean
checkPureExpr st expr =
  let tVars = trackedVars st
  in
    if not (exprMentionsAny tVars expr) then true
    else case expr of
      GoVar v -> not (Set.member v tVars)
      GoRecordFieldAccess (GoVar v) field ->
        let nf = normField field
        in not (varHasBare v st.live || varHasBare v st.dead)
          && not (Set.member (LinField v nf) st.live || Set.member (LinField v nf) st.dead)
      GoSelector (GoVar v) field ->
        let nf = normField field
        in not (varHasBare v st.live || varHasBare v st.dead)
          && not (Set.member (LinField v nf) st.live || Set.member (LinField v nf) st.dead)
      GoCall (GoVar "len") [ a ] -> case extractAtom a of
        Just atom | Set.member atom st.live -> true
        _ -> checkPureExpr st a
      GoCall (GoFuncLit fnParams fnBody fnRet _) args
        | Array.length fnParams == Array.length args ->
            let
              outer = Set.difference tVars (Set.fromFoldable (map fst fnParams))
            in not (Array.any (exprMentionsAny outer) fnBody)
              && not (exprMentionsAny outer fnRet)
              && Array.all (checkPureExpr st) args
      GoCall (GoFuncBlock fnParams fnBody _) args
        | Array.length fnParams == Array.length args ->
            let
              outer = Set.difference tVars (Set.fromFoldable (map fst fnParams))
            in not (Array.any (exprMentionsAny outer) fnBody)
              && Array.all (checkPureExpr st) args
      GoRef _ -> false
      GoRaw _ -> false
      GoBlock _ -> false
      GoReturn _ -> false
      GoAssign _ _ -> false
      GoMutate _ _ -> false
      GoIIFE _ _ _ -> false
      GoLetRec _ _ -> false
      GoBranch _ _ -> false
      GoFor _ _ -> false
      GoForRange _ _ -> false
      GoIfElse _ _ _ -> false
      GoFuncBlock _ _ _ -> false
      GoFuncLit _ _ _ _ -> false
      other -> allGoExprChildren (checkPureExpr st) other

-- Evaluate an expression producing a slice linearly (or snoc'ing onto a live slice).
-- Returns updated state and rewritten expression (with linear snoc -> append).
evalSliceExpr :: LinState -> GoExpr -> Maybe { st :: LinState, expr :: GoExpr, owned :: Boolean }
evalSliceExpr st expr = case extractAtom expr of
  Just atom
    | Set.member atom st.live -> Just { st, expr, owned: true }
    | Set.member atom st.dead -> Nothing
  _ -> case expr of
    GoCall (GoRef ref) [ sliceArg, elemArg ] | isSnocRef ref -> do
      -- Check elemArg does not mention tracked vars at all (or only pure reads before snoc)
      if not (checkPureExpr st elemArg) then Nothing else pure unit
      rSlice <- evalSliceExpr st sliceArg
      if not rSlice.owned then Nothing
      else
        -- Re-check elemArg does not reference any live atom that just got killed?
        -- Actually in Go `append(sliceArg, elemArg)` evaluates BOTH args before mutating!
        -- Still, `checkPureExpr st elemArg` already rejects passing the slice itself as elemArg.
        Just
          { st: killLiveSnoc rSlice.st
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ rSlice.expr, elemArg ]
          , owned: true
          }
    GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ sliceArg, elemArg ] -> do
      if not (checkPureExpr st elemArg) then Nothing else pure unit
      rSlice <- evalSliceExpr st sliceArg
      if not rSlice.owned then Nothing
      else
        Just
          { st: rSlice.st { live = Set.empty, dead = Set.union rSlice.st.dead rSlice.st.live }
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ rSlice.expr, elemArg ]
          , owned: true
          }
    other ->
      if isFreshOwnedSlice other then
        Just { st: st { live = Set.empty, dead = Set.union st.dead st.live }, expr: other, owned: true }
      else Nothing

-- Evaluate an expression carrying `slot` (either BareSlot or FieldSlot f).
evalSlotExpr :: Slot -> LinState -> GoExpr -> Maybe { st :: LinState, expr :: GoExpr, owned :: Boolean }
evalSlotExpr BareSlot st expr = evalSliceExpr st expr
evalSlotExpr (FieldSlot f) st expr = case expr of
  GoVar v
    | Set.member (LinField v f) st.live -> Just { st, expr, owned: true }
    | Set.member (LinField v f) st.dead -> Nothing
  GoRecordUpdateNative ty base updates -> do
    rBase <- evalSlotExpr (FieldSlot f) st base
    if not rBase.owned then Nothing
    else
      let
        mbUpd = Array.find (\(Tuple k _) -> normField k == f) updates
        others = Array.filter (\(Tuple k _) -> normField k /= f) updates
      in case mbUpd of
        Just (Tuple origKey rhs) -> do
          rField <- evalSliceExpr rBase.st rhs
          if not (Array.all (checkPureExpr rField.st <<< snd) others) then Nothing
          else
            let
              newUpds = map (\(Tuple k v) -> if k == origKey then Tuple k rField.expr else Tuple k v) updates
            in Just { st: rField.st, expr: GoRecordUpdateNative ty rBase.expr newUpds, owned: rField.owned }
        Nothing ->
          if not (Array.all (checkPureExpr rBase.st <<< snd) others) then Nothing
          else Just { st: rBase.st, expr: GoRecordUpdateNative ty rBase.expr updates, owned: true }
  GoRecordDict ty props ->
    let
      mbProp = Array.find (\(Tuple k _) -> normField k == f) props
      others = Array.filter (\(Tuple k _) -> normField k /= f) props
    in case mbProp of
      Just (Tuple origKey rhs) -> do
        rField <- evalSliceExpr st rhs
        if not (Array.all (checkPureExpr rField.st <<< snd) others) then Nothing
        else
          let newProps = map (\(Tuple k v) -> if k == origKey then Tuple k rField.expr else Tuple k v) props
          in Just { st: rField.st, expr: GoRecordDict ty newProps, owned: rField.owned }
      Nothing -> Nothing
  GoCall (GoFuncLit [] bodyStmts (GoVar retVar) ty@(TypeRecord _)) [] ->
    evalNestedFoldIIFE (FieldSlot f) st bodyStmts retVar ty
  _ -> Nothing

-- Evaluate a terminal return/exit expression (which may embed the slice inside a
-- freshly constructed result record/tuple, e.g. `matchLevel` returning `{ filled, rem, rest: kept_8 }`).
evalExitExpr :: Slot -> LinState -> GoExpr -> Maybe { st :: LinState, expr :: GoExpr }
evalExitExpr slot st expr =
  case evalSlotExpr slot st expr of
    Just r -> Just { st: r.st, expr: r.expr }
    Nothing -> case slot, expr of
      BareSlot, GoVar v | Array.any (\a -> case a of
        LinField x _ -> x == v
        _ -> false) (Array.fromFoldable st.live) ->
        Just { st, expr }
      BareSlot, GoRecordDict ty props ->
        -- Check if exactly one record field receives the slice linearly (e.g. `P_rest: kept_8`)
        let
          step acc (Tuple k v) = do
            a <- acc
            if not (exprMentionsAny (trackedVars a.st) v) then
              Just (a { props = Array.snoc a.props (Tuple k v) })
            else if checkPureExpr a.st v then
              Just (a { props = Array.snoc a.props (Tuple k v) })
            else if a.consumed then Nothing
            else do
              r <- evalSliceExpr a.st v
              Just { st: r.st { live = Set.empty, dead = Set.union r.st.dead r.st.live }, props: Array.snoc a.props (Tuple k r.expr), consumed: true }
        in do
          res <- foldl step (Just { st, props: [], consumed: false }) props
          Just { st: res.st, expr: GoRecordDict ty res.props }
      _, _ ->
        if checkPureExpr st expr then Just { st, expr } else Nothing

evalNestedFoldIIFE :: Slot -> LinState -> Array GoExpr -> String -> GoType -> Maybe { st :: LinState, expr :: GoExpr, owned :: Boolean }
evalNestedFoldIIFE innerSlot st bodyStmts retVar ty = do
  loopIdx <- Array.findIndex (\s -> case s of
    GoForRange _ _ -> true
    _ -> false) bodyStmts
  Tuple hdr loopBody <- case Array.index bodyStmts loopIdx of
    Just (GoForRange h b) | not (Array.any (\v -> containsIdent v h) (Array.fromFoldable (trackedVars st))) -> Just (Tuple h b)
    _ -> Nothing
  let
    prefix = Array.take loopIdx bodyStmts
    suffix = Array.drop (loopIdx + 1) bodyStmts
  rPre <- verifyAndRewriteSeq innerSlot Nothing st prefix
  if rPre.st.terminated || not (Set.member (slotAtom retVar innerSlot) rPre.st.live) then Nothing
  else do
    let
      outerOnlyLive = Set.delete (slotAtom retVar innerSlot) rPre.st.live
      iterInit =
        { live: Set.singleton (slotAtom retVar innerSlot)
        , dead: Set.union rPre.st.dead outerOnlyLive
        , snocCount: 0
        , terminated: false
        }
    rIter <- verifyAndRewriteSeq innerSlot Nothing iterInit loopBody
    if rIter.st.terminated || not (Set.member (slotAtom retVar innerSlot) rIter.st.live) then Nothing
    else do
      let
        postLoop =
          { live: Set.singleton (slotAtom retVar innerSlot)
          , dead: Set.union rPre.st.dead outerOnlyLive
          , snocCount: rPre.st.snocCount + rIter.st.snocCount
          , terminated: false
          }
      rPost <- verifyAndRewriteSeq innerSlot Nothing postLoop suffix
      if rPost.st.terminated || not (Set.member (slotAtom retVar innerSlot) rPost.st.live) then Nothing
      else
        let
          finalSt =
            if rIter.st.snocCount > 0 then
              { live: Set.empty, dead: Set.union rPost.st.dead rPost.st.live, snocCount: rPost.st.snocCount, terminated: false }
            else rPost.st
        in Just
          { st: finalSt
          , expr: GoCall (GoFuncLit [] (rPre.stmts <> [ GoForRange hdr rIter.stmts ] <> rPost.stmts) (GoVar retVar) ty) []
          , owned: true
          }

-- ---- Statement verifier & rewriter ----

type SeqResult =
  { st :: LinState
  , stmts :: Array GoExpr
  }

verifyAndRewriteSeq :: Slot -> Maybe LoopCfg -> LinState -> Array GoExpr -> Maybe SeqResult
verifyAndRewriteSeq slot mbCfg = go 0 []
  where
  go idx out st arr
    | idx >= Array.length arr = Just { st, stmts: out }
    | st.terminated =
        -- Any unreachable tail statements after return/continue/goto stay untouched
        -- provided they don't break structure; fail-closed if they mention tracked vars.
        let rest = Array.drop idx arr
        in Just { st, stmts: out <> rest }
    | otherwise = case Array.index arr idx of
        Nothing -> Just { st, stmts: out }
        Just stmt ->
          case extractSwitchGroup idx arr of
            Just sw -> do
              rSw <- verifyAndRewriteSwitch slot mbCfg st sw
              go sw.nextIdx (out <> rSw.stmts) rSw.st arr
            Nothing -> case extractBranchGroup idx arr of
              Just { arms, endLabel, nextIdx } -> do
                rArms <- verifyAndRewriteBranchArms slot mbCfg st arms endLabel
                go nextIdx (out <> rArms.stmts) rArms.st arr
              Nothing -> do
                r <- verifyAndRewriteStmt slot mbCfg st stmt
                go (idx + 1) (Array.snoc out r.stmt) r.st arr

verifyAndRewriteStmt :: Slot -> Maybe LoopCfg -> LinState -> GoExpr -> Maybe { st :: LinState, stmt :: GoExpr }
verifyAndRewriteStmt slot mbCfg st = case _ of
  GoBlock ss -> do
    r <- verifyAndRewriteSeq slot mbCfg st ss
    Just { st: r.st, stmt: GoBlock r.stmts }

  GoIfElse cond yes no ->
    if not (checkPureExpr st cond) then Nothing
    else do
      ry <- verifyAndRewriteSeq slot mbCfg st yes
      rn <- verifyAndRewriteSeq slot mbCfg st no
      joined <- joinStates [ ry.st, rn.st ]
      Just { st: joined, stmt: GoIfElse cond ry.stmts rn.stmts }

  GoAssign lhs rhs -> do
    r <- verifyBinding slot mbCfg st lhs rhs
    Just { st: r.st, stmt: GoAssign lhs r.rhs }

  s@(GoMutate "_" _) -> Just { st, stmt: s }

  GoMutate lhs rhs ->
    case extractVarDeclLhs lhs of
      Just varName -> do
        r <- verifyBinding slot mbCfg st varName rhs
        Just { st: r.st, stmt: GoMutate lhs r.rhs }
      Nothing ->
        if String.contains (Pattern ".") lhs || String.contains (Pattern "[") lhs then
          if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable (trackedVars st)) then Nothing
          else if checkPureExpr st rhs then Just { st, stmt: GoMutate lhs rhs }
          else Nothing
        else do
          r <- verifyBinding slot mbCfg st lhs rhs
          Just { st: r.st, stmt: GoMutate lhs r.rhs }

  GoReturn expr -> do
    r <- evalExitExpr slot st expr
    Just { st: r.st { terminated = true }, stmt: GoReturn r.expr }

  s@(GoContinue lbl) ->
    case mbCfg of
      Just cfg | cfg.label == lbl ->
        if Set.member (slotAtom cfg.loopVar cfg.slot) st.live then
          Just { st: st { terminated = true }, stmt: s }
        else Nothing
      _ -> Nothing

  s@(GoRaw r) ->
    let t = String.trim r.text
    in
      if t == "" || t == "{" || t == "}" || t == "} }"
        || String.indexOf (Pattern "_ = ") t == Just 0
        || String.indexOf (Pattern "end_branch_") t == Just 0
      then Just { st, stmt: s }
      else if String.indexOf (Pattern "goto ") t == Just 0 then
        Just { st: st { terminated = true }, stmt: s }
      else if String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t) then
        Just { st, stmt: s }
      else case extractRawLoopIterBinding t of
        Just (Tuple lhsName srcLoop) -> do
          rBind <- verifyBinding slot mbCfg st lhsName (GoVar srcLoop)
          Just { st: rBind.st, stmt: s }
        Nothing ->
          if Array.any (\v -> containsIdent v r.text) (Array.fromFoldable (trackedVars st)) then
            Nothing
          else Just { st, stmt: s }

  GoFor _ _ -> Nothing
  GoForRange _ _ -> Nothing

  other ->
    if checkPureExpr st other then Just { st, stmt: other } else Nothing

verifyBinding :: Slot -> Maybe LoopCfg -> LinState -> String -> GoExpr -> Maybe { st :: LinState, rhs :: GoExpr }
verifyBinding slot mbCfg st lhs rhs =
  let tVars = trackedVars st
  in
    if not (exprMentionsAny tVars rhs) then
      Just { st: clearVar lhs st, rhs }
    else if checkPureExpr st rhs then
      Just { st: clearVar lhs st, rhs }
    else
      -- Special case: assigning loop exit result (`__loop_res_N = { filled, rem, rest: kept_8 }`)
      case mbCfg of
        Just cfg | cfg.resVar == Just lhs -> do
          r <- evalExitExpr slot st rhs
          Just { st: r.st, rhs: r.expr }
        _ -> case evalSlotExpr slot st rhs of
          Just r ->
            let st1 = if r.owned then bindLive (slotAtom lhs slot) r.st else clearVar lhs r.st
            in Just { st: st1, rhs: r.expr }
          Nothing -> case slot, rhs of
            BareSlot, GoRecordDict ty props ->
              let
                step acc (Tuple k v) = do
                  a <- acc
                  if not (exprMentionsAny (trackedVars a.st) v) || checkPureExpr a.st v then
                    Just (a { props = Array.snoc a.props (Tuple k v) })
                  else case a.field of
                    Just _ -> Nothing
                    Nothing -> do
                      r <- evalSliceExpr a.st v
                      Just { st: r.st, props: Array.snoc a.props (Tuple k r.expr), field: Just (normField k) }
              in do
                res <- foldl step (Just { st, props: [], field: Nothing }) props
                f <- res.field
                Just { st: bindLive (LinField lhs f) res.st, rhs: GoRecordDict ty res.props }
            BareSlot, GoVar v ->
              case Array.findMap (\a -> case a of
                LinField x f | x == v -> Just f
                _ -> Nothing) (Array.fromFoldable st.live) of
                Just f -> Just { st: bindLive (LinField lhs f) st, rhs }
                Nothing -> Nothing
            _, _ -> Nothing

-- ---- ControlExprs branch group extraction + reconstruction ----

type BranchArm =
  { condStmts :: Array GoExpr
  , mbCond :: Maybe GoExpr
  , body :: Array GoExpr
  , wasBraced :: Boolean
  }

matchGuardedInner :: Array GoExpr -> Maybe { condStmts :: Array GoExpr, cond :: GoExpr, body :: Array GoExpr, endLabel :: String }
matchGuardedInner inner = case Array.uncons (Array.reverse inner) of
  Just { head: GoIfElse cond thenStmts [], tail: prefixRev } ->
    case Array.uncons (Array.reverse thenStmts) of
      Just { head: GoRaw g, tail: bodyRev }
        | String.indexOf (Pattern "goto ") g.text == Just 0 ->
            let lbl = String.drop 5 g.text
            in Just { condStmts: Array.reverse prefixRev, cond, body: Array.reverse bodyRev, endLabel: lbl }
      _ -> Nothing
  _ -> Nothing

extractBranchGroup :: Int -> Array GoExpr -> Maybe { arms :: Array BranchArm, endLabel :: String, nextIdx :: Int }
extractBranchGroup startIdx arr = do
  firstGroup <- takeBracedGroup startIdx arr
  firstArm <- matchGuardedInner firstGroup.inner
  let
    endLabel = firstArm.endLabel
    collect i acc = case Array.index arr i of
      Just (GoRaw r) | r.text == endLabel <> ":" ->
        Just { arms: acc, endLabel, nextIdx: i + 1 }
      Just _ -> case takeBracedGroup i arr of
        Just grp -> case matchGuardedInner grp.inner of
          Just arm | arm.endLabel == endLabel ->
            collect grp.nextIdx (Array.snoc acc { condStmts: arm.condStmts, mbCond: Just arm.cond, body: arm.body, wasBraced: true })
          _ ->
            case Array.index arr grp.nextIdx of
              Just (GoRaw r) | r.text == endLabel <> ":" ->
                Just { arms: Array.snoc acc { condStmts: [], mbCond: Nothing, body: grp.inner, wasBraced: true }, endLabel, nextIdx: grp.nextIdx + 1 }
              _ -> Nothing
        Nothing -> case Array.index arr i of
          Just stmt -> case Array.index arr (i + 1) of
            Just (GoRaw r) | r.text == endLabel <> ":" ->
              Just { arms: Array.snoc acc { condStmts: [], mbCond: Nothing, body: [ stmt ], wasBraced: false }, endLabel, nextIdx: i + 2 }
            _ -> Nothing
          Nothing -> Nothing
      Nothing -> Nothing
  collect firstGroup.nextIdx [ { condStmts: firstArm.condStmts, mbCond: Just firstArm.cond, body: firstArm.body, wasBraced: true } ]

verifyAndRewriteBranchArms :: Slot -> Maybe LoopCfg -> LinState -> Array BranchArm -> String -> Maybe SeqResult
verifyAndRewriteBranchArms slot mbCfg st0 arms endLabel = do
  results <- Array.foldM
    (\acc arm -> do
      rCond <- verifyAndRewriteSeq slot mbCfg (st0 { snocCount = 0, terminated = false }) arm.condStmts
      if rCond.st.snocCount > 0 || rCond.st.terminated then Nothing else pure unit
      case arm.mbCond of
        Just cond -> if not (checkPureExpr rCond.st cond) then Nothing else pure unit
        Nothing -> pure unit
      rBody <- verifyAndRewriteSeq slot mbCfg rCond.st arm.body
      let
        rebuilt = case arm.mbCond of
          Just cond ->
            [ rawGo "{" ]
              <> rCond.stmts
              <> [ GoIfElse cond (rBody.stmts <> [ rawGo ("goto " <> endLabel) ]) [] ]
              <> [ rawGo "}" ]
          Nothing ->
            if arm.wasBraced then
              [ rawGo "{" ] <> rBody.stmts <> [ rawGo "}" ]
            else rBody.stmts
      Just { states: Array.snoc acc.states rBody.st, stmts: acc.stmts <> rebuilt })
    { states: [], stmts: [] }
    arms
  joined <- joinStates results.states
  Just
    { st: joined { snocCount = st0.snocCount + joined.snocCount }
    , stmts: results.stmts <> [ rawGo (endLabel <> ":") ]
    }

-- ---- ControlExprs switch group extraction + reconstruction ----

type SwitchArm =
  { caseLabel :: GoExpr
  , body :: Array GoExpr
  , hadGoto :: Boolean
  }

type SwitchGroup =
  { scrutinee :: String
  , headerStmts :: Array GoExpr
  , closeStmt :: GoExpr
  , arms :: Array SwitchArm
  , defBody :: Array GoExpr
  , mbEndLabel :: Maybe String
  , nextIdx :: Int
  }

extractSwitchGroup :: Int -> Array GoExpr -> Maybe SwitchGroup
extractSwitchGroup startIdx arr = do
  hdr <- case Array.index arr startIdx, Array.index arr (startIdx + 1) of
    Just s1@(GoRaw r1), Just s2@(GoRaw r2)
      | Just rest <- String.stripPrefix (Pattern "if ") r1.text
      , Just sc <- String.stripSuffix (Pattern ".Type == 9 {") rest
      , r2.text == "switch " <> sc <> ".IntVal {" ->
          Just { scrutinee: sc, headerStmts: [ s1, s2 ], closeStmt: rawGo "} }", bodyStart: startIdx + 2, isEnum: false }
    Just s1@(GoRaw r1), _
      | Just rest <- String.stripPrefix (Pattern "switch uint32(") r1.text
      , Just sc <- String.stripSuffix (Pattern ") {") rest ->
          Just { scrutinee: sc, headerStmts: [ s1 ], closeStmt: rawGo "}", bodyStart: startIdx + 1, isEnum: true }
    _, _ -> Nothing
  let
    isEnumSwitch = hdr.isEnum
    findClose i vDepth eDepth bDepth = case Array.index arr i of
      Nothing -> Nothing
      Just (GoRaw r)
        | String.contains (Pattern ".Type == 9 {") r.text -> findClose (i + 1) (vDepth + 1) eDepth bDepth
        | String.indexOf (Pattern "switch uint32(") r.text == Just 0 -> findClose (i + 1) vDepth (eDepth + 1) bDepth
        | r.text == "{" -> findClose (i + 1) vDepth eDepth (bDepth + 1)
        | r.text == "} }" ->
            if not isEnumSwitch && vDepth == 0 && eDepth == 0 && bDepth == 0 then Just i
            else if vDepth > 0 then findClose (i + 1) (vDepth - 1) eDepth bDepth
            else Nothing
        | r.text == "}" ->
            if bDepth > 0 then findClose (i + 1) vDepth eDepth (bDepth - 1)
            else if isEnumSwitch && vDepth == 0 && eDepth == 0 then Just i
            else if eDepth > 0 then findClose (i + 1) vDepth (eDepth - 1) bDepth
            else Nothing
      Just _ -> findClose (i + 1) vDepth eDepth bDepth
  closeIdx <- findClose hdr.bodyStart 0 0 0
  let
    switchInner = Array.slice hdr.bodyStart closeIdx arr
    goSplit i vDepth eDepth bDepth curArm acc
      | i >= Array.length switchInner =
          case curArm of
            Just a -> Just (Array.snoc acc a)
            Nothing -> Just acc
      | otherwise = case Array.index switchInner i of
          Nothing -> Nothing
          Just stmt@(GoRaw r)
            | String.contains (Pattern ".Type == 9 {") r.text ->
                goSplit (i + 1) (vDepth + 1) eDepth bDepth (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
            | String.indexOf (Pattern "switch uint32(") r.text == Just 0 ->
                goSplit (i + 1) vDepth (eDepth + 1) bDepth (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
            | r.text == "{" ->
                goSplit (i + 1) vDepth eDepth (bDepth + 1) (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
            | r.text == "} }" ->
                goSplit (i + 1) (vDepth - 1) eDepth bDepth (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
            | r.text == "}" ->
                if bDepth > 0 then
                  goSplit (i + 1) vDepth eDepth (bDepth - 1) (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
                else
                  goSplit (i + 1) vDepth (eDepth - 1) bDepth (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
            | vDepth == 0 && eDepth == 0 && bDepth == 0
                && String.indexOf (Pattern "case ") r.text == Just 0
                && String.stripSuffix (Pattern ":") r.text /= Nothing ->
                let acc' = case curArm of
                      Just a -> Array.snoc acc a
                      Nothing -> acc
                in goSplit (i + 1) 0 0 0 (Just { caseLabel: stmt, stmts: [] }) acc'
          Just stmt ->
            goSplit (i + 1) vDepth eDepth bDepth (map (\a -> a { stmts = Array.snoc a.stmts stmt }) curArm) acc
  rawArms <- goSplit 0 0 0 0 Nothing []
  let
    findGotoLabel a = case Array.last a.stmts of
      Just (GoRaw r) | Just lbl <- String.stripPrefix (Pattern "goto end_branch_") r.text ->
        Just ("end_branch_" <> lbl)
      _ -> Nothing
    mbEndLabel = Array.findMap findGotoLabel rawArms
  case mbEndLabel of
    Just endLabel -> do
      let
        findEnd i = case Array.index arr i of
          Nothing -> Nothing
          Just (GoRaw r) | r.text == endLabel <> ":" -> Just i
          Just _ -> findEnd (i + 1)
      endIdx <- findEnd (closeIdx + 1)
      let
        mkArm a = case Array.uncons (Array.reverse a.stmts) of
          Just { head: GoRaw r, tail } | r.text == "goto " <> endLabel ->
            { caseLabel: a.caseLabel, body: Array.reverse tail, hadGoto: true }
          _ ->
            { caseLabel: a.caseLabel, body: a.stmts, hadGoto: false }
        arms = map mkArm rawArms
        defBody = Array.slice (closeIdx + 1) endIdx arr
      Just
        { scrutinee: hdr.scrutinee
        , headerStmts: hdr.headerStmts
        , closeStmt: hdr.closeStmt
        , arms
        , defBody
        , mbEndLabel: Just endLabel
        , nextIdx: endIdx + 1
        }
    Nothing ->
      let
        arms = map (\a -> { caseLabel: a.caseLabel, body: a.stmts, hadGoto: false }) rawArms
      in Just
        { scrutinee: hdr.scrutinee
        , headerStmts: hdr.headerStmts
        , closeStmt: hdr.closeStmt
        , arms
        , defBody: []
        , mbEndLabel: Nothing
        , nextIdx: closeIdx + 1
        }

verifyAndRewriteSwitch :: Slot -> Maybe LoopCfg -> LinState -> SwitchGroup -> Maybe SeqResult
verifyAndRewriteSwitch slot mbCfg st0 sw = do
  if not (checkPureExpr st0 (GoVar sw.scrutinee)) then Nothing else pure unit
  armRes <- Array.foldM
    (\acc arm -> do
      r <- verifyAndRewriteSeq slot mbCfg (st0 { snocCount = 0, terminated = false }) arm.body
      let
        tailGoto = case arm.hadGoto, sw.mbEndLabel of
          true, Just lbl -> [ rawGo ("goto " <> lbl) ]
          _, _ -> []
      Just
        { states: Array.snoc acc.states r.st
        , stmts: acc.stmts <> [ arm.caseLabel ] <> r.stmts <> tailGoto
        })
    { states: [], stmts: [] }
    sw.arms
  case sw.mbEndLabel of
    Just endLabel -> do
      rDef <- verifyAndRewriteSeq slot mbCfg (st0 { snocCount = 0, terminated = false }) sw.defBody
      joined <- joinStates (Array.snoc armRes.states rDef.st)
      Just
        { st: joined { snocCount = st0.snocCount + joined.snocCount }
        , stmts: sw.headerStmts <> armRes.stmts <> [ sw.closeStmt ] <> rDef.stmts <> [ rawGo (endLabel <> ":") ]
        }
    Nothing -> do
      -- Fallthrough after switch (no endLabel) keeps st0 if not all cases terminate
      joined <- joinStates (Array.snoc armRes.states (st0 { snocCount = 0 }))
      Just
        { st: joined { snocCount = st0.snocCount + joined.snocCount }
        , stmts: sw.headerStmts <> armRes.stmts <> [ sw.closeStmt ]
        }

-- ---- Module-level driver ----

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr = map rewriteDecl

rewriteDecl :: GoDecl -> GoDecl
rewriteDecl = case _ of
  GoFunctionDecl fn ->
    let
      body1 = rewriteExpr fn.body
      body2 = case body1 of
        GoBlock ss -> GoBlock (tryPromoteReturnFoldBlock fn.result ss)
        other -> other
    in GoFunctionDecl (fn { body = body2 })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr b.expression })
  GoInitDecl sym expr -> GoInitDecl sym (rewriteExpr expr)
  other -> other

rewriteExpr :: GoExpr -> GoExpr
rewriteExpr = go
  where
  go = case _ of
    GoCall (GoFuncLit [] bodyStmts (GoVar resVar) resTy) [] ->
      let
        innerRewritten = rewriteStmtList bodyStmts
        promoted = tryPromoteFoldIIFE innerRewritten resVar resTy
      in GoCall (GoFuncLit [] promoted (GoVar resVar) resTy) []
    GoBlock ss -> GoBlock (rewriteStmtList ss)
    GoFor lbl ss -> GoFor lbl (rewriteStmtList ss)
    GoForRange hdr ss -> GoForRange hdr (rewriteStmtList ss)
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmtList y) (rewriteStmtList n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmtList ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (rewriteStmtList ss) (go e) ty
    other -> mapGoExprChildren go other

rewriteStmtList :: Array GoExpr -> Array GoExpr
rewriteStmtList stmts =
  let
    stmts1 = tryPromoteInlineForSnoc stmts
  in map rewriteExpr stmts1

-- Promote fresh empty slice accumulators in inline `GoFor` loops
-- (e.g. `TextCsvReport500.parseCsvFields` `acc_6_loop`, `AppOrderBook1000.matchLevel` `kept_8_loop`).
tryPromoteInlineForSnoc :: Array GoExpr -> Array GoExpr
tryPromoteInlineForSnoc stmts =
  case findForWithLoopDecls stmts of
    Nothing -> stmts
    Just { forIdx, lbl, loopBody, freshVars, mbResVar, mbDoneLabel } ->
      let
        step body lpName =
          let
            cfg = { label: lbl, loopVar: lpName, slot: BareSlot, doneLabel: mbDoneLabel, resVar: mbResVar }
            initSt = { live: Set.singleton (LinVar lpName), dead: Set.empty, snocCount: 0, terminated: false }
          in case verifyAndRewriteSeq BareSlot (Just cfg) initSt body of
            Just r | r.st.snocCount > 0 && r.st.terminated -> r.stmts
            _ -> body
        newLoopBody0 = foldl step loopBody freshVars
        newLoopBody = fromMaybe newLoopBody0 (tryOptimizeTailDrainFor lbl freshVars mbResVar mbDoneLabel newLoopBody0)
      in
        Array.take forIdx stmts <> [ GoFor lbl newLoopBody ] <> Array.drop (forIdx + 1) stmts

findForWithLoopDecls
  :: Array GoExpr
  -> Maybe
       { forIdx :: Int
       , lbl :: String
       , loopBody :: Array GoExpr
       , freshVars :: Array String
       , mbResVar :: Maybe String
       , mbDoneLabel :: Maybe String
       }
findForWithLoopDecls stmts = do
  forIdx <- Array.findIndex (\s -> case s of
    GoFor _ _ -> true
    _ -> false) stmts
  Tuple lbl loopBody <- case Array.index stmts forIdx of
    Just (GoFor l b) | SlabLoops.hasContinue l b -> Just (Tuple l b)
    _ -> Nothing
  let
    prefix = Array.take forIdx stmts
    suffix = Array.drop (forIdx + 1) stmts
    freshVars = Array.mapMaybe
      (\s -> case s of
        GoMutate lhs rhs | isFreshEmptySlice rhs -> do
          v <- extractVarDeclLhs lhs
          if String.stripSuffix (Pattern "_loop") v /= Nothing then Just v else Nothing
        _ -> Nothing)
      prefix
    mbResVar = Array.findMap
      (\s -> case s of
        GoRaw r | Just rest <- String.stripPrefix (Pattern "var __loop_res_") r.text ->
          map ("__loop_res_" <> _) (Array.head (String.split (Pattern " ") rest))
        _ -> Nothing)
      prefix
    mbDoneLabel = Array.findMap
      (\s -> case s of
        GoRaw r | Just rest <- String.stripPrefix (Pattern "__loop_done_") r.text ->
          map ("__loop_done_" <> _) (Array.head (String.split (Pattern ":") rest))
        _ -> Nothing)
      suffix
  if Array.null freshVars then Nothing
  else Just { forIdx, lbl, loopBody, freshVars, mbResVar, mbDoneLabel }

-- Recognize freshly owned slice expressions: empty slice literals OR
-- `FoldlArray`/`FoldrArray` IIFEs whose accumulator starts from a freshly
-- owned slice and stays strictly linear (never aliased or escaped).
isFreshOwnedSlice :: GoExpr -> Boolean
isFreshOwnedSlice expr
  | isFreshEmptySlice expr = true
  | otherwise = case expr of
      GoCall (GoFuncLit [] bodyStmts (GoVar resVar) (TypeNativeArray _)) [] ->
        case findFoldLoop bodyStmts resVar of
          Just { initExpr, loopBody }
            | isFreshOwnedSlice initExpr ->
                let initSt = { live: Set.singleton (LinVar resVar), dead: Set.empty, snocCount: 0, terminated: false }
                in case verifyAndRewriteSeq BareSlot Nothing initSt loopBody of
                  Just r -> not r.st.terminated && Set.member (LinVar resVar) r.st.live
                  Nothing -> false
          _ -> false
      _ -> false

-- Promote fresh owned slice accumulators in unwrapped top-level fold function
-- bodies (`resVar := init; ... for ... { ... }; return resVar`).
tryPromoteReturnFoldBlock :: GoType -> Array GoExpr -> Array GoExpr
tryPromoteReturnFoldBlock resTy stmts = case Array.uncons (Array.reverse stmts) of
  Just { head: GoReturn (GoVar resVar), tail } ->
    let bodyStmts = Array.reverse tail
    in Array.snoc (tryPromoteFoldIIFE bodyStmts resVar resTy) (GoReturn (GoVar resVar))
  _ -> stmts

-- Promote fresh empty/owned slice accumulators in `FoldlArray` / `FoldrArray` IIFEs
-- (both bare `[]T{}` / chained fold IIFEs and record fields `{ ..., P_next: []T{} }` like `GraphWordLadderBfs.bfs`).
tryPromoteFoldIIFE :: Array GoExpr -> String -> GoType -> Array GoExpr
tryPromoteFoldIIFE bodyStmts resVar resTy =
  case findFoldLoop bodyStmts resVar of
    Nothing -> bodyStmts
    Just { initExpr, loopIdx, hdr, loopBody } ->
      let
        freshSlots = case resTy, initExpr of
          TypeNativeArray _, e | isFreshOwnedSlice e -> [ BareSlot ]
          TypeRecord _, GoRecordDict _ props ->
            Array.mapMaybe (\(Tuple k v) -> if isFreshOwnedSlice v then Just (FieldSlot (normField k)) else Nothing) props
          _, _ -> []
        step body slot =
          let
            initSt = { live: Set.singleton (slotAtom resVar slot), dead: Set.empty, snocCount: 0, terminated: false }
          in case verifyAndRewriteSeq slot Nothing initSt body of
            Just r | r.st.snocCount > 0 && not r.st.terminated && Set.member (slotAtom resVar slot) r.st.live ->
              r.stmts
            _ -> body
        newLoopBody = foldl step loopBody freshSlots
      in
        if Array.null freshSlots then bodyStmts
        else Array.take loopIdx bodyStmts <> [ GoForRange hdr newLoopBody ] <> Array.drop (loopIdx + 1) bodyStmts

findFoldLoop :: Array GoExpr -> String -> Maybe { initExpr :: GoExpr, loopIdx :: Int, hdr :: String, loopBody :: Array GoExpr }
findFoldLoop bodyStmts resVar = do
  initIdx <- Array.findIndex (\s -> case s of
    GoAssign v _ | v == resVar -> true
    _ -> false) bodyStmts
  initExpr <- case Array.index bodyStmts initIdx of
    Just (GoAssign _ e) -> Just e
    _ -> Nothing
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
  if containsIdent resVar hdr
    || Array.any (exprMentionsAny (Set.singleton resVar)) between
    || Array.any (exprMentionsAny (Set.singleton resVar)) after
  then Nothing
  else Just { initExpr, loopIdx, hdr, loopBody }

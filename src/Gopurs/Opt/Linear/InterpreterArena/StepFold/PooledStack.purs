module Gopurs.Opt.Linear.InterpreterArena.StepFold.PooledStack
  ( LoopModel
  , PopTarget
  , StateVar
  , StepRule(..)
  , analyzeLoopModel
  , optimizeSwitchArms
  , rewritePooledStack
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), rawGo)
import Gopurs.Ast.Walk (anyGoExprChild, flattenBlocks, mapGoExprChildren)

type StateVar =
  { iterVar :: String
  , loopVar :: String
  }

data StepRule
  = PushStepRule { nextField :: Int, pushField :: Int }
  | PopDispatchRule { argField :: Int, wrapInt :: Boolean }
  | DirectStateStep { updates :: Array (Tuple String GoExpr), nextProgField :: Int }
  | DirectApplyStep { calleeField :: Int, argExpr :: GoExpr, updates :: Array (Tuple String GoExpr) }
  | NestedSwitchRule { outerField :: Int, subRules :: Map String StepRule }

type LoopModel =
  { progIter :: String
  , progLoop :: String
  , mbStk :: Maybe String
  , loopLabel :: String
  , stateVars :: Array StateVar
  , iterToLoop :: Map String String
  , loopToIter :: Map String String
  , rules :: Map String StepRule
  }

type PopTarget =
  { popHash :: String
  , argField :: Int
  , wrapInt :: Boolean
  , popValVar :: String
  , popLoopLbl :: String
  , stkVar :: String
  }

type SwitchRewriteResult =
  { stmts :: Array GoExpr
  , count :: Int
  , used :: Set String
  }

--------------------------------------------------------------------------------
-- Analyze the unexpanded interpreter loop body into a LoopModel
--------------------------------------------------------------------------------

analyzeLoopModel
  :: String
  -> String
  -> String
  -> Maybe String
  -> Array GoExpr
  -> Maybe LoopModel
analyzeLoopModel loopLabel progLoop progIter mbStk loopStmts = do
  let
    stateVars = collectStateVars progLoop loopStmts
    iterToLoop = Map.fromFoldable (map (\s -> Tuple s.iterVar s.loopVar) stateVars)
    loopToIter = Map.fromFoldable (map (\s -> Tuple s.loopVar s.iterVar) stateVars)
    stateLoopSet = Set.fromFoldable (map _.loopVar stateVars)
  switchArms <- extractTopSwitch progIter loopStmts
  let
    rules = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple hash armStmts) ->
        map (Tuple hash) (classifyTopArm loopLabel progLoop progIter mbStk stateLoopSet iterToLoop armStmts))
      switchArms
  if Map.isEmpty rules then Nothing
  else Just { progIter, progLoop, mbStk, loopLabel, stateVars, iterToLoop, loopToIter, rules }

collectStateVars :: String -> Array GoExpr -> Array StateVar
collectStateVars progLoop = Array.mapMaybe parseStateDecl
  where
  parseStateDecl = case _ of
    GoRaw r -> do
      let t = String.trim r.text
      rest <- String.stripPrefix (Pattern "var ") t
      eqIdx <- String.indexOf (Pattern " = ") rest
      let
        lhs = String.trim (String.take eqIdx rest)
        rhs = String.trim (String.drop (eqIdx + 3) rest)
      iterVar <- Array.head (String.split (Pattern " ") lhs)
      if rhs /= progLoop && iterVar /= "" && String.stripSuffix (Pattern "_loop") rhs /= Nothing then
        Just { iterVar, loopVar: rhs }
      else Nothing
    _ -> Nothing

-- | Extract `case <hash>:` arms from `if <v>.Type == 9 { switch <v>.IntVal { ... } }`.
extractTopSwitch :: String -> Array GoExpr -> Maybe (Array (Tuple String (Array GoExpr)))
extractTopSwitch scrutVar stmts =
  let
    flat = flattenBlocks stmts
    hdr1 = "if " <> scrutVar <> ".Type == 9 {"
    hdr2 = "switch " <> scrutVar <> ".IntVal {"
  in do
    i1 <- Array.findIndex (rawTextEq hdr1) flat
    if rawTextEq hdr2 (fromMaybe (rawGo "") (Array.index flat (i1 + 1))) then
      let bodyAfter = Array.drop (i1 + 2) flat
      in Just (splitSwitchArms bodyAfter)
    else Nothing

-- | Split flat statements inside a `switch { case H: ... case H2: ... } }` respecting nested switches.
splitSwitchArms :: Array GoExpr -> Array (Tuple String (Array GoExpr))
splitSwitchArms stmts =
  let
    res = foldl step { depth: 0, done: false, curHash: Nothing, curArm: [], arms: [] } stmts
  in
    case res.curHash of
      Just h -> Array.snoc res.arms (Tuple h res.curArm)
      Nothing -> res.arms
  where
  flush st = case st.curHash of
    Just h -> st { curHash = Nothing, curArm = [], arms = Array.snoc st.arms (Tuple h st.curArm) }
    Nothing -> st

  step st stmt
    | st.done = st
    | otherwise = case stmt of
        GoRaw r ->
          let t = String.trim r.text
          in
            if t == "} }" then
              if st.depth == 0 then (flush st) { done = true }
              else st { depth = st.depth - 1, curArm = Array.snoc st.curArm stmt }
            else if String.stripPrefix (Pattern "switch ") t /= Nothing then
              st { depth = st.depth + 1, curArm = Array.snoc st.curArm stmt }
            else case parseCaseHash t of
              Just h | st.depth == 0 ->
                let st1 = flush st
                in st1 { curHash = Just h, curArm = [] }
              _ ->
                st { curArm = Array.snoc st.curArm stmt }
        _ ->
          case st.curHash of
            Just _ -> st { curArm = Array.snoc st.curArm stmt }
            Nothing -> st

parseCaseHash :: String -> Maybe String
parseCaseHash t = do
  rest <- String.stripPrefix (Pattern "case ") t
  h <- String.stripSuffix (Pattern ":") rest
  if h /= "" && not (String.contains (Pattern " ") h) then Just h else Nothing

classifyTopArm
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
classifyTopArm loopLabel progLoop progIter mbStk stateLoopSet iterToLoop armStmts =
  let flat = flattenBlocks armStmts
  in
    case matchPushStep loopLabel progLoop progIter mbStk stateLoopSet iterToLoop flat of
      Just r -> Just r
      Nothing -> case matchPopDispatch loopLabel progLoop progIter mbStk stateLoopSet iterToLoop flat of
        Just r -> Just r
        Nothing -> case matchNestedSwitch loopLabel progLoop progIter stateLoopSet iterToLoop flat of
          Just r -> Just r
          Nothing -> matchSingleLevelStep loopLabel progLoop progIter Nothing stateLoopSet flat

-- | Match `Bind`-like arm: identity state updates, `progLoop = progIter.V<next>`, `stk = append(stk, progIter.V<push>)`, `continue`.
matchPushStep
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchPushStep loopLabel progLoop progIter mbStk stateLoopSet iterToLoop stmts = do
  stk <- mbStk
  { init, last } <- Array.unsnoc stmts
  if last /= GoContinue loopLabel then Nothing else pure unit
  let
    step acc s = do
      st <- acc
      case s of
        GoMutate lhs rhs
          | lhs == progLoop -> case matchCtorField1 progIter rhs of
              Just fIdx | st.nextField == Nothing -> Just (st { nextField = Just fIdx })
              _ -> Nothing
          | lhs == stk -> case rhs of
              GoCall (GoVar "append") [ GoVar s0, pushed ] | s0 == stk ->
                case matchCtorField1 progIter pushed of
                  Just fIdx | st.pushField == Nothing -> Just (st { pushField = Just fIdx })
                  _ -> Nothing
              _ -> Nothing
          | Set.member lhs stateLoopSet ->
              if isIdentityStateMut iterToLoop lhs rhs then Just st else Nothing
          | otherwise -> Nothing
        _ -> Nothing
  res <- foldl step (Just { nextField: Nothing, pushField: Nothing }) init
  nextField <- res.nextField
  pushField <- res.pushField
  Just (PushStepRule { nextField, pushField })

-- | Match `Pure`-like arm: `if len(stk) == 0 { ... } else { id-state-updates; progLoop = Apply(stk[len-1], arg); stk = stk[:len-1]; continue }`.
matchPopDispatch
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchPopDispatch loopLabel progLoop progIter mbStk stateLoopSet iterToLoop stmts = do
  stk <- mbStk
  case stmts of
    [ GoIfElse (GoRaw cond) _ elseStmts ]
      | String.trim cond.text == ("(len(" <> stk <> ") == 0)") -> do
          let flatElse = flattenBlocks elseStmts
          { init, last } <- Array.unsnoc flatElse
          if last /= GoContinue loopLabel then Nothing else pure unit
          { init: beforePop, last: popStmt } <- Array.unsnoc init
          if not (isStkPop stk popStmt) then Nothing else pure unit
          let
            step acc s = do
              st <- acc
              case s of
                GoMutate lhs rhs
                  | lhs == progLoop -> case rhs of
                      GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ]
                        | isStkTop stk kExpr -> do
                            parsed <- matchPopArg progIter argExpr
                            Just (st { argInfo = Just parsed })
                      _ -> Nothing
                  | Set.member lhs stateLoopSet ->
                      if isIdentityStateMut iterToLoop lhs rhs then Just st else Nothing
                  | otherwise -> Nothing
                _ -> Nothing
          res <- foldl step (Just { argInfo: Nothing }) beforePop
          info <- res.argInfo
          Just (PopDispatchRule info)
    _ -> Nothing
  where
  isStkPop stk = case _ of
    GoRaw r -> String.trim r.text == (stk <> " = " <> stk <> "[:len(" <> stk <> ")-1]")
    GoMutate lhs (GoRaw r) -> lhs == stk && String.trim r.text == (stk <> "[:len(" <> stk <> ")-1]")
    _ -> false

  isStkTop stk = case _ of
    GoRaw r -> String.trim r.text == (stk <> "[len(" <> stk <> ")-1]")
    _ -> false

  matchPopArg v = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector inner "IntVal" ] ->
      map (\idx -> { argField: idx, wrapInt: true }) (matchCtorField1 v inner)
    other ->
      map (\idx -> { argField: idx, wrapInt: false }) (matchCtorField1 v other)

-- | Match `Impure`-like arm: `var __t_sw_... = (*Outer)(prog.UnsafePtr).V<k>; if __t_sw.Type == 9 { switch __t_sw.IntVal { ... } }`.
matchNestedSwitch
  :: String
  -> String
  -> String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchNestedSwitch loopLabel progLoop progIter stateLoopSet _iterToLoop stmts = do
  firstStmt <- Array.head stmts
  { tmpVar, outerField } <- parseSwitchTempDecl progIter firstStmt
  subArms <- extractTopSwitch tmpVar (Array.drop 1 stmts)
  let
    subRules = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple subHash subStmts) ->
        map (Tuple subHash) (matchSingleLevelStep loopLabel progLoop progIter (Just outerField) stateLoopSet (flattenBlocks subStmts)))
      subArms
  if Map.isEmpty subRules then Nothing
  else Just (NestedSwitchRule { outerField, subRules })

parseSwitchTempDecl :: String -> GoExpr -> Maybe { tmpVar :: String, outerField :: Int }
parseSwitchTempDecl progIter = case _ of
  GoRaw r -> do
    let t = String.trim r.text
    rest <- String.stripPrefix (Pattern "var ") t
    eqIdx <- String.indexOf (Pattern " gopurs_runtime.Value = ") rest
    let
      tmpVar = String.trim (String.take eqIdx rest)
      rhs = String.trim (String.drop (eqIdx + 24) rest)
    idxStr <- String.stripPrefix (Pattern ("(" <> progIter <> ".UnsafePtr).V")) (dropUntilParen rhs)
    outerField <- Int.fromString idxStr
    Just { tmpVar, outerField }
  _ -> Nothing
  where
  dropUntilParen s = case String.indexOf (Pattern ("(" <> progIter <> ".UnsafePtr).V")) s of
    Just i -> String.drop i s
    Nothing -> ""

-- | Match a straight-line state-update or Apply arm (either 1-level on progIter, or 2-level on progIter.V<outerField>).
matchSingleLevelStep
  :: String
  -> String
  -> String
  -> Maybe Int
  -> Set String
  -> Array GoExpr
  -> Maybe StepRule
matchSingleLevelStep loopLabel progLoop progIter mbOuter stateLoopSet stmts = do
  { init, last } <- Array.unsnoc stmts
  if last /= GoContinue loopLabel then Nothing else pure unit
  let
    matchField e = case mbOuter of
      Nothing -> matchCtorField1 progIter e
      Just outerIdx -> matchCtorField2 progIter outerIdx e

    step acc s = do
      st <- acc
      case s of
        GoMutate lhs rhs
          | lhs == progLoop -> case rhs of
              GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ]
                | Just cIdx <- matchField kExpr ->
                    Just (st { applyInfo = Just { calleeField: cIdx, argExpr } })
              _ -> case matchField rhs of
                Just fIdx -> Just (st { nextField = Just fIdx })
                Nothing -> Nothing
          | Set.member lhs stateLoopSet ->
              Just (st { updates = Array.snoc st.updates (Tuple lhs rhs) })
          | otherwise -> Nothing
        _ -> Nothing
  res <- foldl step (Just { updates: [], nextField: Nothing, applyInfo: Nothing }) init
  case res.applyInfo, res.nextField of
    Just { calleeField, argExpr }, Nothing ->
      Just (DirectApplyStep { calleeField, argExpr, updates: res.updates })
    Nothing, Just nextProgField ->
      Just (DirectStateStep { updates: res.updates, nextProgField })
    _, _ -> Nothing

rawTextEq :: String -> GoExpr -> Boolean
rawTextEq expected = case _ of
  GoRaw r -> String.trim r.text == expected
  _ -> false

isIdentityStateMut :: Map String String -> String -> GoExpr -> Boolean
isIdentityStateMut iterToLoop lhs = case _ of
  GoVar v -> Map.lookup v iterToLoop == Just lhs
  _ -> false

matchCtorField1 :: String -> GoExpr -> Maybe Int
matchCtorField1 varName = case _ of
  GoConstructorAccess (GoVar v) _ _ idx _ | v == varName -> Just idx
  _ -> Nothing

matchCtorField2 :: String -> Int -> GoExpr -> Maybe Int
matchCtorField2 varName outerIdx = case _ of
  GoConstructorAccess (GoConstructorAccess (GoVar v) _ _ oIdx _) _ _ iIdx _
    | v == varName && oIdx == outerIdx -> Just iIdx
  _ -> Nothing

--------------------------------------------------------------------------------
-- Switch-Arm Rewrites: Tight Push-Chain Unwind & PopDispatch Register Loop
--------------------------------------------------------------------------------

-- | Rewrite top-level `switch progIter.IntVal` arms of a modeled interpreter loop:
-- |   - PushStepRule arms drain consecutive left-nested push nodes in a tight inner loop.
-- |   - PopDispatchRule arms run an inner scalar-register loop (`__ia_pop_<H>`) whenever
-- |     at least one StepFold continuation arm stays in the same PopDispatch tag.
-- |   - All other arms delegate to `rewriteNormal`.
optimizeSwitchArms
  :: LoopModel
  -> (Int -> Array GoExpr -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String })
  -> (Int -> PopTarget -> GoExpr -> GoExpr -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String, hitPop :: Boolean })
  -> Array GoExpr
  -> SwitchRewriteResult
optimizeSwitchArms model rewriteNormal rewritePopApply stmts0 =
  let
    flat = flattenBlocks stmts0
    hdr1 = "if " <> model.progIter <> ".Type == 9 {"
    hdr2 = "switch " <> model.progIter <> ".IntVal {"
  in case Array.findIndex (rawTextEq hdr1) flat of
    Just i1
      | rawTextEq hdr2 (fromMaybe (rawGo "") (Array.index flat (i1 + 1))) ->
          let
            prefix = Array.take (i1 + 2) flat
            afterHdr = Array.drop (i1 + 2) flat
            split = splitTopSwitchWithSuffix afterHdr
            rew = foldl rewriteOneArm { stmts: [], nextId: 0, count: 0, used: Set.empty } split.arms
            -- Also run rewriteNormal on prefix/suffix in case any other Apply exists outside the switch.
            rPre = rewriteNormal rew.nextId prefix
            rSuf = rewriteNormal rPre.nextId split.suffix
          in
            { stmts: rPre.stmts <> rew.stmts <> rSuf.stmts
            , count: rew.count + rPre.count + rSuf.count
            , used: Set.union rew.used (Set.union rPre.used rSuf.used)
            }
    _ ->
      let r = rewriteNormal 0 stmts0
      in { stmts: r.stmts, count: r.count, used: r.used }
  where
  rewriteOneArm acc (Tuple hash armStmts) =
    let caseHdr = rawGo ("case " <> hash <> ":")
    in case Map.lookup hash model.rules of
      Just (PushStepRule _) ->
        case buildTightPushArm model hash armStmts of
          Just pushStmts ->
            acc { stmts = acc.stmts <> [ caseHdr ] <> pushStmts }
          Nothing ->
            let r = rewriteNormal acc.nextId armStmts
            in { stmts: acc.stmts <> [ caseHdr ] <> r.stmts, nextId: r.nextId, count: acc.count + r.count, used: Set.union acc.used r.used }

      Just (PopDispatchRule { argField, wrapInt }) ->
        case tryBuildPopRegisterArm model rewritePopApply acc.nextId hash argField wrapInt armStmts of
          Just r ->
            { stmts: acc.stmts <> [ caseHdr ] <> r.stmts
            , nextId: r.nextId
            , count: acc.count + r.count
            , used: Set.union acc.used r.used
            }
          Nothing ->
            let r = rewriteNormal acc.nextId armStmts
            in { stmts: acc.stmts <> [ caseHdr ] <> r.stmts, nextId: r.nextId, count: acc.count + r.count, used: Set.union acc.used r.used }

      _ ->
        let r = rewriteNormal acc.nextId armStmts
        in { stmts: acc.stmts <> [ caseHdr ] <> r.stmts, nextId: r.nextId, count: acc.count + r.count, used: Set.union acc.used r.used }

splitTopSwitchWithSuffix :: Array GoExpr -> { arms :: Array (Tuple String (Array GoExpr)), suffix :: Array GoExpr }
splitTopSwitchWithSuffix ss = go 0 0 Nothing [] []
  where
  n = Array.length ss
  flush mbH cur arms = case mbH of
    Just h -> Array.snoc arms (Tuple h cur)
    Nothing -> arms

  go idx depth mbH cur arms
    | idx >= n = { arms: flush mbH cur arms, suffix: [] }
    | otherwise = case Array.index ss idx of
        Nothing -> { arms: flush mbH cur arms, suffix: [] }
        Just stmt -> case stmt of
          GoRaw r ->
            let t = String.trim r.text
            in
              if t == "} }" then
                if depth == 0 then
                  { arms: flush mbH cur arms, suffix: Array.drop idx ss }
                else
                  go (idx + 1) (depth - 1) mbH (Array.snoc cur stmt) arms
              else if String.stripPrefix (Pattern "switch ") t /= Nothing then
                go (idx + 1) (depth + 1) mbH (Array.snoc cur stmt) arms
              else case parseCaseHash t of
                Just h | depth == 0 ->
                  go (idx + 1) depth (Just h) [] (flush mbH cur arms)
                _ ->
                  go (idx + 1) depth mbH (Array.snoc cur stmt) arms
          _ ->
            go (idx + 1) depth mbH (Array.snoc cur stmt) arms

-- | Drain consecutive left-nested PushStepRule nodes in a tight inner `for` loop.
buildTightPushArm :: LoopModel -> String -> Array GoExpr -> Maybe (Array GoExpr)
buildTightPushArm model hash armStmts = do
  stk <- model.mbStk
  let flat = flattenBlocks armStmts
  { init, last } <- Array.unsnoc flat
  if last /= GoContinue model.loopLabel then Nothing else pure unit
  let
    extract st s = case s of
      GoMutate lhs rhs
        | lhs == model.progLoop -> st { nextE = Just rhs }
        | lhs == stk -> case rhs of
            GoCall (GoVar "append") [ GoVar s0, pushed ] | s0 == stk -> st { pushE = Just pushed }
            _ -> st { ok = false }
        | Map.member lhs model.loopToIter -> st { idMuts = Array.snoc st.idMuts s }
        | otherwise -> st { ok = false }
      _ -> st { ok = false }
    ex = foldl extract { ok: true, nextE: Nothing, pushE: Nothing, idMuts: [] } init
  if not ex.ok then Nothing else pure unit
  nextE <- ex.nextE
  pushE <- ex.pushE
  let
    drainLoop = GoFor ""
      [ GoMutate stk (GoCall (GoVar "append") [ GoVar stk, pushE ])
      , GoMutate model.progIter nextE
      , GoIfElse (rawGo ("!(" <> model.progIter <> ".Type == 9 && " <> model.progIter <> ".IntVal == " <> hash <> ")"))
          [ rawGo "break" ]
          []
      ]
  Just ([ drainLoop ] <> ex.idMuts <> [ GoMutate model.progLoop (GoVar model.progIter), GoContinue model.loopLabel ])

-- | Wrap a PopDispatchRule arm in an inner register loop when >=1 StepFold arm stays in `popHash`.
tryBuildPopRegisterArm
  :: LoopModel
  -> (Int -> PopTarget -> GoExpr -> GoExpr -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String, hitPop :: Boolean })
  -> Int
  -> String
  -> Int
  -> Boolean
  -> Array GoExpr
  -> Maybe { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String }
tryBuildPopRegisterArm model rewritePopApply uid hash argField wrapInt armStmts = do
  stk <- model.mbStk
  if argField /= 0 then Nothing else pure unit
  case flattenBlocks armStmts of
    [ GoIfElse cond@(GoRaw condR) emptyStmts elseStmts ]
      | String.trim condR.text == ("(len(" <> stk <> ") == 0)") -> do
          let flatElse = flattenBlocks elseStmts
          { init, last } <- Array.unsnoc flatElse
          if last /= GoContinue model.loopLabel then Nothing else pure unit
          { init: beforePop, last: popStmt } <- Array.unsnoc init
          { kExpr, origArg } <- findPopApply model.progLoop beforePop
          let popValVar = "__ia_pv_" <> show uid
          let popLoopLbl = "__ia_pop_" <> show uid
          initPv <- extractInitPv wrapInt origArg
          let
            synthArg =
              if wrapInt then GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar popValVar ]
              else GoVar popValVar
            emptySub = map (substProgFieldInEmpty model.progIter argField wrapInt popValVar) emptyStmts
          if Array.any (exprMentionsSubstr model.progIter) emptySub
            || Array.any (exprMentionsSubstr model.progLoop) emptySub
          then Nothing
          else
            let
              pt = { popHash: hash, argField, wrapInt, popValVar, popLoopLbl, stkVar: stk }
              rw = rewritePopApply uid pt kExpr synthArg
            in
              if not rw.hitPop || rw.count == 0 then Nothing
              else
                let
                  stateSyncMuts = map (\s -> GoMutate s.loopVar (GoVar s.iterVar)) model.stateVars
                  innerLoop = GoFor popLoopLbl
                    [ GoIfElse cond
                        emptySub
                        (rw.stmts <> stateSyncMuts <> [ popStmt, GoContinue model.loopLabel ])
                    ]
                in
                  Just
                    { stmts: [ GoAssign popValVar initPv, rawGo ("_ = " <> popValVar), innerLoop ]
                    , nextId: rw.nextId
                    , count: rw.count
                    , used: rw.used
                    }
    _ -> Nothing

findPopApply :: String -> Array GoExpr -> Maybe { kExpr :: GoExpr, origArg :: GoExpr }
findPopApply progLoop = Array.findMap case _ of
  GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, origArg ])
    | lhs == progLoop -> Just { kExpr, origArg }
  _ -> Nothing

extractInitPv :: Boolean -> GoExpr -> Maybe GoExpr
extractInitPv wrapInt origArg =
  if wrapInt then case origArg of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> Just inner
    _ -> Nothing
  else Just origArg

substProgFieldInEmpty :: String -> Int -> Boolean -> String -> GoExpr -> GoExpr
substProgFieldInEmpty progIter argField wrapInt popValVar = rw
  where
  rw = case _ of
    GoSelector (GoConstructorAccess (GoVar v) _ _ idx _) "IntVal"
      | v == progIter && idx == argField && wrapInt -> GoVar popValVar
    GoConstructorAccess (GoVar v) _ _ idx _
      | v == progIter && idx == argField ->
          if wrapInt then GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar popValVar ]
          else GoVar popValVar
    other -> mapGoExprChildren rw other

exprMentionsSubstr :: String -> GoExpr -> Boolean
exprMentionsSubstr needle = chk
  where
  chk = case _ of
    GoVar v -> v == needle
    GoRaw r -> String.contains (Pattern needle) r.text
    GoMutate l e -> String.contains (Pattern needle) l || chk e
    other -> anyGoExprChild chk other

-- | Upgrade a function-local `[]gopurs_runtime.Value` interpreter overlay stack
-- | to use pooled overflow growth (`GrowValueStack` / `PutValueStack`) when its
-- | inline stack buffer overflows. Shallow stacks (`<= 64`) stay 100% on stack
-- | with zero pool overhead; deep stacks avoid repeated slice growth copies and
-- | heap allocations.
rewritePooledStack
  :: Maybe String
  -> Array GoExpr
  -> Array GoExpr
  -> Array GoExpr
  -> { extraPre :: Array GoExpr, loopStmts :: Array GoExpr, postStmts :: Array GoExpr }
rewritePooledStack mbStk preStmts loopStmts postStmts = case mbStk of
  Nothing -> { extraPre: [], loopStmts, postStmts }
  Just stk ->
    let
      hasValBuf = Array.any isValBufDecl preStmts
      rwLoop = rwStmts stk loopStmts
      rwPost = rwStmts stk postStmts
    in
      if not hasValBuf || rwLoop.pushes == 0 || rwLoop.unsafeRet || rwPost.unsafeRet then
        { extraPre: [], loopStmts, postStmts }
      else
        { extraPre: [ rawGo "var __ia_stk_pool *[]gopurs_runtime.Value" ]
        , loopStmts: rwLoop.stmts
        , postStmts: rwPost.stmts
        }
  where
  isValBufDecl = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in String.indexOf (Pattern "var __ov_buf_") t == Just 0
        && String.contains (Pattern "]gopurs_runtime.Value") t
    _ -> false

  poolReleaseStmt =
    GoIfElse
      (rawGo "__ia_stk_pool != nil")
      [ rawGo "gopurs_runtime.PutValueStack(__ia_stk_pool)" ]
      []

  rwStmts stk ss = foldl (step stk) { stmts: [], pushes: 0, unsafeRet: false } ss

  step stk acc stmt = case stmt of
    GoMutate lhs (GoCall (GoVar "append") [ GoVar s2, elem ]) | lhs == stk && s2 == stk ->
      let
        pushIf = GoIfElse
          (rawGo ("len(" <> stk <> ") < cap(" <> stk <> ")"))
          [ rawGo (stk <> " = " <> stk <> "[:len(" <> stk <> ")+1]")
          , GoMutate (stk <> "[len(" <> stk <> ")-1]") elem
          ]
          [ GoMutate stk (GoCall (GoSelector (GoVar "gopurs_runtime") "GrowValueStack") [ GoVar stk, rawGo "&__ia_stk_pool", elem ]) ]
      in acc { stmts = Array.snoc acc.stmts pushIf, pushes = acc.pushes + 1 }
    GoReturn e ->
      if exprMentionsSubstr stk e then acc { stmts = Array.snoc acc.stmts stmt, unsafeRet = true }
      else acc { stmts = acc.stmts <> [ poolReleaseStmt, GoReturn e ] }
    GoBlock inner ->
      let r = rwStmts stk inner
      in { stmts: Array.snoc acc.stmts (GoBlock r.stmts), pushes: acc.pushes + r.pushes, unsafeRet: acc.unsafeRet || r.unsafeRet }
    GoIfElse c y n ->
      let
        ry = rwStmts stk y
        rn = rwStmts stk n
      in { stmts: Array.snoc acc.stmts (GoIfElse c ry.stmts rn.stmts), pushes: acc.pushes + ry.pushes + rn.pushes, unsafeRet: acc.unsafeRet || ry.unsafeRet || rn.unsafeRet }
    GoFor lbl inner ->
      let r = rwStmts stk inner
      in { stmts: Array.snoc acc.stmts (GoFor lbl r.stmts), pushes: acc.pushes + r.pushes, unsafeRet: acc.unsafeRet || r.unsafeRet }
    GoForRange hdr inner ->
      let r = rwStmts stk inner
      in { stmts: Array.snoc acc.stmts (GoForRange hdr r.stmts), pushes: acc.pushes + r.pushes, unsafeRet: acc.unsafeRet || r.unsafeRet }
    other -> acc { stmts = Array.snoc acc.stmts other }

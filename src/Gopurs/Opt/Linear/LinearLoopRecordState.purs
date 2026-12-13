module Gopurs.Opt.Linear.LinearLoopRecordState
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Printer (flattenNativeRecordUpdates)
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, exprMentionsIdent, isSimpleIdent, mapGoExprChildren, takeBracedGroup)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Fail-closed single-threaded linear record-state in-place update for TCO loops.
-- |
-- | In Go, a closed record parameter `st_loop GRec` of a TCO function is passed
-- | by value and therefore exclusively owned by the function body. When a TCO
-- | `for` loop threads `st_loop` linearly through a sequence of aliases, record
-- | updates, and conditional branches back to `st_loop = finalVar`, with no
-- | earlier generation read after a subsequent update and no closure/address
-- | escape of any generation, every version in the chain denotes the same
-- | logical state cell `st_loop` at successive points in time.
-- |
-- | Rewriting the chain to mutate `st_loop` directly in place eliminates full
-- | struct copies and intermediate zero-initialized branch temporaries while
-- | preserving exact pre-update read semantics and evaluation order.

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls = map optimizeDecl decls

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn ->
    let
      candidates = Array.mapMaybe
        (\(Tuple pName pTy) -> case pTy of
          TypeRecord fields | isSimpleIdent pName && Array.length fields >= 2 -> Just pName
          _ -> Nothing)
        fn.params
    in
      if Array.null candidates then GoFunctionDecl fn
      else
        let
          paramSet = Set.fromFoldable (map fst fn.params)
          normBody = TailReturnPass.optimizeWithParams paramSet fn.body
          res = foldl
            (\acc stLoop -> case optimizeLoopRecordParam stLoop acc.body of
              Just body' -> { changed: true, body: body' }
              Nothing -> acc)
            { changed: false, body: normBody }
            candidates
        in
          if res.changed then GoFunctionDecl (fn { body = res.body })
          else GoFunctionDecl fn
  other -> other

--------------------------------------------------------------------------------
-- 1. Outer TCO Loop Splitting
--------------------------------------------------------------------------------

data StepWrapStyle = WrapRawBraces | WrapGoBlock | WrapFlat

splitOuterLoop :: GoExpr -> Maybe { prefix :: Array GoExpr, loopLabel :: String, loopStmts :: Array GoExpr }
splitOuterLoop = case _ of
  GoFor lbl ss -> Just { prefix: [], loopLabel: lbl, loopStmts: ss }
  GoBlock ss -> case Array.unsnoc ss of
    Just { init, last: GoFor lbl loopStmts } -> Just { prefix: init, loopLabel: lbl, loopStmts }
    _ -> Nothing
  _ -> Nothing

splitLoopBody :: String -> Array GoExpr -> Maybe { headerStmts :: Array GoExpr, stepStmts :: Array GoExpr, wrapStyle :: StepWrapStyle }
splitLoopBody loopLabel loopStmts = case Array.unsnoc loopStmts of
  Just { init, last: GoBlock stepStmts }
    | endsWithContinue loopLabel stepStmts ->
        Just { headerStmts: init, stepStmts, wrapStyle: WrapGoBlock }
  Just { init, last: GoRaw { text: "}" } } ->
    case findMatchingOpenBrace init of
      Just openIdx ->
        let
          headerStmts = Array.take openIdx init
          stepStmts = Array.drop (openIdx + 1) init
        in
          if endsWithContinue loopLabel stepStmts then
            Just { headerStmts, stepStmts, wrapStyle: WrapRawBraces }
          else Nothing
      Nothing -> Nothing
  _
    | endsWithContinue loopLabel loopStmts ->
        Just { headerStmts: [], stepStmts: loopStmts, wrapStyle: WrapFlat }
  _ -> Nothing
  where
  endsWithContinue lbl ss = case Array.last ss of
    Just (GoContinue l) -> l == lbl
    _ -> false

  findMatchingOpenBrace arr = go (Array.length arr - 1) 1
    where
    go i depth
      | i < 0 = Nothing
      | otherwise = case Array.index arr i of
          Just (GoRaw { text: "}" }) -> go (i - 1) (depth + 1)
          Just (GoRaw { text: "{" }) ->
            if depth == 1 then Just i else go (i - 1) (depth - 1)
          _ -> go (i - 1) depth

--------------------------------------------------------------------------------
-- 2. Header & Step Linearity Analysis + Rewriting
--------------------------------------------------------------------------------

type HeaderResult =
  { env :: Map String Int
  , aliases :: Set String
  , rewrittenHeader :: Array GoExpr
  , savedCopies :: Int
  }

type MutationPoint =
  { afterIdx :: Int
  , deadGen :: Int
  }

type StepState =
  { env :: Map String Int
  , curGen :: Int
  , mutationPoints :: Array MutationPoint
  , rewritten :: Array GoExpr
  , hasBackEdge :: Boolean
  , savedCopies :: Int
  , nextTempId :: Int
  }

optimizeLoopRecordParam :: String -> GoExpr -> Maybe GoExpr
optimizeLoopRecordParam stLoop body = do
  { prefix, loopLabel, loopStmts } <- splitOuterLoop body
  { headerStmts, stepStmts, wrapStyle } <- splitLoopBody loopLabel loopStmts
  hdr <- analyzeAndRewriteHeader stLoop headerStmts
  let
    initState :: StepState
    initState =
      { env: hdr.env
      , curGen: 0
      , mutationPoints: []
      , rewritten: []
      , hasBackEdge: false
      , savedCopies: hdr.savedCopies
      , nextTempId: 0
      }
  finalState <- analyzeAndRewriteSteps stLoop stepStmts initState
  if not finalState.hasBackEdge || finalState.savedCopies <= 0 then Nothing
  else if not (Array.all (mutationPointDead stLoop finalState.env stepStmts) finalState.mutationPoints) then Nothing
  else
    let
      promoted = promoteLinearFieldTemps stLoop finalState.nextTempId finalState.rewritten
      wrappedStep = case wrapStyle of
        WrapRawBraces -> [ rawGo "{" ] <> promoted <> [ rawGo "}" ]
        WrapGoBlock -> [ GoBlock promoted ]
        WrapFlat -> promoted
      newLoop = GoFor loopLabel (hdr.rewrittenHeader <> wrappedStep)
    in
      Just (if Array.null prefix then newLoop else GoBlock (Array.snoc prefix newLoop))

analyzeAndRewriteHeader :: String -> Array GoExpr -> Maybe HeaderResult
analyzeAndRewriteHeader stLoop stmts =
  go 0 { env: Map.singleton stLoop 0, aliases: Set.empty, rewrittenHeader: [], savedCopies: 0 }
  where
  n = Array.length stmts

  go i acc
    | i >= n = Just acc
    | Just { inner, nextIdx } <- takeBracedGroup i stmts =
        case inner of
          [ GoIfElse cond [ GoReturn retExpr ] [] ]
            | exprNoCaptureOrMutate (Map.keys acc.env) cond
            , exprNoCaptureOrMutate (Map.keys acc.env) retExpr ->
                let
                  s = substExpr stLoop acc.aliases
                  rewrittenGroup = [ rawGo "{", GoIfElse (s cond) [ GoReturn (s retExpr) ] [], rawGo "}" ]
                in go nextIdx (acc { rewrittenHeader = acc.rewrittenHeader <> rewrittenGroup })
          _ -> Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Just acc
        Just stmt -> case stepHeader acc stmt of
          Just acc' -> go (i + 1) acc'
          Nothing -> Nothing

  stepHeader acc = case _ of
    s@(GoIfElse (GoRaw { text: "false" }) [ GoContinue _ ] []) ->
      Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader s })
    GoMutate lhs (GoVar rhs)
      | Just dst <- parseVarDeclLhs lhs ->
          if dst == stLoop then Nothing
          else case Map.lookup rhs acc.env of
            Just 0 ->
              Just (acc
                { env = Map.insert dst 0 acc.env
                , aliases = Set.insert dst acc.aliases
                , savedCopies = acc.savedCopies + 1
                })
            _ ->
              if containsAnyIdent (Map.keys acc.env) lhs then Nothing
              else Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader (GoMutate lhs (GoVar rhs)) })
    s@(GoRaw r)
      | Just { dst, rhs } <- parseVarInitDecl r.text ->
          if dst == stLoop then Nothing
          else case Map.lookup rhs acc.env of
            Just 0 ->
              Just (acc
                { env = Map.insert dst 0 acc.env
                , aliases = Set.insert dst acc.aliases
                , savedCopies = acc.savedCopies + 1
                })
            _ ->
              if containsAnyIdent (Map.keys acc.env) r.text then Nothing
              else Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader s })
      | Just v <- parseDiscardVar r.text, Set.member v acc.aliases ->
          Just acc
      | Just v <- parseDiscardVar r.text, v == stLoop ->
          Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader s })
      | containsAnyIdent (Map.keys acc.env) r.text -> Nothing
      | otherwise -> Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader s })
    s@(GoMutate "_" (GoVar v))
      | Set.member v acc.aliases -> Just acc
      | v == stLoop -> Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader s })
    GoBlock [ GoIfElse cond [ GoReturn retExpr ] [] ]
      | exprNoCaptureOrMutate (Map.keys acc.env) cond
      , exprNoCaptureOrMutate (Map.keys acc.env) retExpr ->
          let s = substExpr stLoop acc.aliases
          in Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader (GoBlock [ GoIfElse (s cond) [ GoReturn (s retExpr) ] [] ]) })
    GoIfElse cond [ GoReturn retExpr ] []
      | exprNoCaptureOrMutate (Map.keys acc.env) cond
      , exprNoCaptureOrMutate (Map.keys acc.env) retExpr ->
          let s = substExpr stLoop acc.aliases
          in Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader (GoIfElse (s cond) [ GoReturn (s retExpr) ] []) })
    other ->
      if mentionsAny (Map.keys acc.env) other then Nothing
      else Just (acc { rewrittenHeader = Array.snoc acc.rewrittenHeader other })

analyzeAndRewriteSteps :: String -> Array GoExpr -> StepState -> Maybe StepState
analyzeAndRewriteSteps stLoop stmts initState = go 0 initState
  where
  n = Array.length stmts

  go idx st
    | idx >= n = Just st
    | otherwise = case Array.index stmts idx of
        Nothing -> Just st
        Just stmt ->
          -- 1. Conditional field-mutation pair: `tmp := src; if cond { tmp.P_f = rhs }`
          case tryConditionalFieldUpdate stLoop stmts idx st of
            Just { nextIdx, nextState } -> go nextIdx nextState
            Nothing ->
              -- 2. Label-terminated branch group: `var tmp ...; <arms>; end_branch_...:`
              case tryBranchGroup stLoop stmts idx st of
                Just { nextIdx, nextState } -> go nextIdx nextState
                Nothing ->
                  -- 3. Single statement
                  case stepSingle stLoop idx stmt st of
                    Just st' -> go (idx + 1) st'
                    Nothing -> Nothing

-- Shape C: `tmp := src; if cond { tmp.P_f = rhs }`
tryConditionalFieldUpdate :: String -> Array GoExpr -> Int -> StepState -> Maybe { nextIdx :: Int, nextState :: StepState }
tryConditionalFieldUpdate stLoop stmts idx st =
  if st.hasBackEdge then Nothing
  else case Array.index stmts idx, Array.index stmts (idx + 1) of
    Just (GoAssign tmp (GoVar src)), Just (GoIfElse cond [ GoMutate lhs rhs ] [])
      | isSimpleIdent tmp && tmp /= stLoop && not (Map.member tmp st.env)
      , Map.lookup src st.env == Just st.curGen -> do
          fieldSuffix <- String.stripPrefix (Pattern (tmp <> ".")) lhs
          guardBool (not (String.null fieldSuffix))
          let envKeys = Map.keys st.env
          guardBool (not (exprMentionsIdent tmp cond) && not (exprMentionsIdent tmp rhs))
          guardBool (exprNoCaptureOrMutate envKeys cond && exprNoCaptureOrMutate envKeys rhs)
          let
            aliasSet = Set.delete stLoop envKeys
            s = substExpr stLoop aliasSet
            rewrittenIf = GoIfElse (s cond) [ GoMutate (stLoop <> "." <> fieldSuffix) (s rhs) ] []
            newGen = st.curGen + 1
          pure
            { nextIdx: idx + 2
            , nextState: st
                { env = Map.insert tmp newGen st.env
                , curGen = newGen
                , mutationPoints = Array.snoc st.mutationPoints { afterIdx: idx + 1, deadGen: st.curGen }
                , rewritten = Array.snoc st.rewritten rewrittenIf
                , savedCopies = st.savedCopies + 1
                }
            }
    _, _ -> Nothing

-- Shape F: Branch group `var tmp ...; if ... else ...` or `var tmp ...; <arms>; end_branch_...:`
tryBranchGroup :: String -> Array GoExpr -> Int -> StepState -> Maybe { nextIdx :: Int, nextState :: StepState }
tryBranchGroup stLoop stmts startIdx st = do
  first <- Array.index stmts startIdx
  tmpVar <- case first of
    GoRaw r -> parseUninitVarDecl r.text
    _ -> Nothing
  guardBool (tmpVar /= stLoop && not (Map.member tmpVar st.env))
  let
    envKeys = Map.keys st.env
    aliasSet = Set.delete stLoop envKeys
  case Array.index stmts (startIdx + 1) of
    Just ifStmt@(GoIfElse cond yesStmts noStmts) ->
      case tryRewriteRecordIfElse stLoop st.env st.curGen tmpVar st.nextTempId cond yesStmts noStmts of
        Just { rewrittenIf, nextTempId } | not st.hasBackEdge ->
          let
            newGen = st.curGen + 1
          in
            Just
              { nextIdx: startIdx + 2
              , nextState: st
                  { env = Map.insert tmpVar newGen st.env
                  , curGen = newGen
                  , mutationPoints = Array.snoc st.mutationPoints { afterIdx: startIdx + 1, deadGen: st.curGen }
                  , rewritten = Array.snoc st.rewritten rewrittenIf
                  , savedCopies = st.savedCopies + 1
                  , nextTempId = nextTempId
                  }
              }
        _ ->
          if stmtNoCaptureOrMutate envKeys ifStmt then
            Just
              { nextIdx: startIdx + 2
              , nextState: st { rewritten = st.rewritten <> [ first, substExpr stLoop aliasSet ifStmt ] }
              }
          else Nothing
    _ ->
      let
        expectedLabel = map (\suffix -> "end_branch_" <> suffix) (String.stripPrefix (Pattern "__t") tmpVar)
        matchesEndLabel text = case expectedLabel of
          Just lbl -> String.trim text == (lbl <> ":")
          Nothing -> isEndBranchLabel text
        findEnd i
          | i >= Array.length stmts = Nothing
          | otherwise = case Array.index stmts i of
              Just (GoRaw r) | matchesEndLabel r.text -> Just i
              _ -> findEnd (i + 1)
      in do
        endIdx <- findEnd (startIdx + 1)
        endLabel <- case Array.index stmts endIdx of
          Just (GoRaw r) -> String.stripSuffix (Pattern ":") (String.trim r.text)
          _ -> Nothing
        let groupStmts = Array.slice (startIdx + 1) endIdx stmts
        -- Case F1: Branch group updates `tmpVar` with record updates of `st.curGen`.
        case tryRewriteRecordBranchGroup stLoop st.env st.curGen tmpVar endLabel st.nextTempId groupStmts of
          Just { rewrittenGroup, nextTempId } | not st.hasBackEdge ->
            let
              newGen = st.curGen + 1
              endLabelStmt = case Array.index stmts endIdx of
                Just s -> [ s ]
                Nothing -> []
            in
              Just
                { nextIdx: endIdx + 1
                , nextState: st
                    { env = Map.insert tmpVar newGen st.env
                    , curGen = newGen
                    , mutationPoints = Array.snoc st.mutationPoints { afterIdx: endIdx, deadGen: st.curGen }
                    , rewritten = st.rewritten <> rewrittenGroup <> endLabelStmt
                    , savedCopies = st.savedCopies + 1
                    , nextTempId = nextTempId
                    }
                }
          _ ->
            -- Case F2: Read-only branch group (e.g. computing a scalar from `st` without mutating `st`).
            if Array.all (stmtNoCaptureOrMutate envKeys) groupStmts then
              let
                fullSlice = Array.slice startIdx (endIdx + 1) stmts
                rewrittenReadOnly = map (substExpr stLoop aliasSet) fullSlice
              in
                Just
                  { nextIdx: endIdx + 1
                  , nextState: st { rewritten = st.rewritten <> rewrittenReadOnly }
                  }
            else Nothing

tryRewriteRecordIfElse
  :: String
  -> Map String Int
  -> Int
  -> String
  -> Int
  -> GoExpr
  -> Array GoExpr
  -> Array GoExpr
  -> Maybe { rewrittenIf :: GoExpr, nextTempId :: Int }
tryRewriteRecordIfElse stLoop env curGen tmpVar initTempId cond yesStmts noStmts = do
  let
    envKeys = Map.keys env
    aliasSet = Set.delete stLoop envKeys
  guardBool (not (exprMentionsIdent tmpVar cond) && exprNoCaptureOrMutate envKeys cond)
  yesRes <- rewriteBranchArmSeq stLoop env curGen tmpVar "" false initTempId yesStmts
  noRes <- rewriteBranchArmSeq stLoop env curGen tmpVar "" false yesRes.nextTempId noStmts
  guardBool (yesRes.wroteTmp && noRes.wroteTmp)
  pure
    { rewrittenIf: GoIfElse (substExpr stLoop aliasSet cond) yesRes.stmts noRes.stmts
    , nextTempId: noRes.nextTempId
    }

tryRewriteRecordBranchGroup
  :: String
  -> Map String Int
  -> Int
  -> String
  -> String
  -> Int
  -> Array GoExpr
  -> Maybe { rewrittenGroup :: Array GoExpr, nextTempId :: Int }
tryRewriteRecordBranchGroup stLoop env curGen tmpVar endLabel initTempId groupStmts = do
  arms <- splitTopBracedGroups groupStmts
  guardBool (not (Array.null arms))
  let
    numArms = Array.length arms
    stepArm acc (Tuple armIdx armStmts) = do
      { out, wroteAny, nextTempId } <- acc
      let isLastArm = armIdx == numArms - 1
      res <- rewriteBranchArmSeq stLoop env curGen tmpVar endLabel (not isLastArm) nextTempId armStmts
      let wrapped = [ rawGo "{" ] <> res.stmts <> [ rawGo "}" ]
      pure { out: out <> wrapped, wroteAny: wroteAny || res.wroteTmp, nextTempId: res.nextTempId }
  finalRes <- foldl stepArm (Just { out: [], wroteAny: false, nextTempId: initTempId }) (Array.mapWithIndex Tuple arms)
  guardBool finalRes.wroteAny
  pure { rewrittenGroup: finalRes.out, nextTempId: finalRes.nextTempId }

rewriteBranchArmSeq
  :: String
  -> Map String Int
  -> Int
  -> String
  -> String
  -> Boolean
  -> Int
  -> Array GoExpr
  -> Maybe { stmts :: Array GoExpr, wroteTmp :: Boolean, nextTempId :: Int }
rewriteBranchArmSeq stLoop env curGen tmpVar endLabel mustJumpOnWrite tid ss = go 0 false tid []
  where
  envKeys = Map.keys env
  aliasSet = Set.delete stLoop envKeys
  gotoText = "goto " <> endLabel
  len = Array.length ss

  go i wrote curTid acc
    | i >= len =
        if wrote && mustJumpOnWrite then Nothing
        else Just { stmts: acc, wroteTmp: wrote, nextTempId: curTid }
    | Just { inner, nextIdx } <- takeBracedGroup i ss =
        if wrote then Nothing
        else if Array.all (\s -> not (exprMentionsIdent tmpVar s) && stmtNoCaptureOrMutate envKeys s) inner then
          let rewrittenInner = map (substExpr stLoop aliasSet) inner
          in go nextIdx false curTid (acc <> [ rawGo "{" ] <> rewrittenInner <> [ rawGo "}" ])
        else Nothing
    | otherwise = case Array.index ss i of
        Nothing -> Just { stmts: acc, wroteTmp: wrote, nextTempId: curTid }
        Just stmt -> case stmt of
          GoMutate lhs rhs | lhs == tmpVar ->
            if wrote then Nothing
            else do
              { replStmts, nextTid, isTerminator } <- rewriteTmpAssign curTid rhs
              let rest = Array.drop (i + 1) ss
              case rest of
                [] ->
                  if mustJumpOnWrite && not isTerminator then Nothing
                  else Just { stmts: acc <> replStmts, wroteTmp: true, nextTempId: nextTid }
                [ g@(GoRaw r) ] | not (String.null endLabel) && String.trim r.text == gotoText ->
                  Just { stmts: acc <> replStmts <> [ g ], wroteTmp: true, nextTempId: nextTid }
                _ -> Nothing
          GoIfElse cond yes no | not wrote -> do
            guardBool (not (exprMentionsIdent tmpVar cond) && exprNoCaptureOrMutate envKeys cond)
            yesRes <- rewriteBranchArmSeq stLoop env curGen tmpVar endLabel mustJumpOnWrite curTid yes
            noRes <- rewriteBranchArmSeq stLoop env curGen tmpVar endLabel mustJumpOnWrite yesRes.nextTempId no
            let
              bothWrote = yesRes.wroteTmp && noRes.wroteTmp
              anyWrote = yesRes.wroteTmp || noRes.wroteTmp
            if anyWrote && not bothWrote && not mustJumpOnWrite && i + 1 < len then Nothing
            else
              let
                rewrittenIf = GoIfElse (substExpr stLoop aliasSet cond) yesRes.stmts noRes.stmts
              in
                go (i + 1) bothWrote noRes.nextTempId (Array.snoc acc rewrittenIf)
          other | not wrote ->
            if not (exprMentionsIdent tmpVar other) && stmtNoCaptureOrMutate envKeys other then
              go (i + 1) false curTid (Array.snoc acc (substExpr stLoop aliasSet other))
            else Nothing
          _ -> Nothing

  rewriteTmpAssign curTid = case _ of
    GoVar src | Map.lookup src env == Just curGen ->
      Just { replStmts: [], nextTid: curTid, isTerminator: false }
    GoRecordUpdateNative _ (GoVar src) updates
      | Map.lookup src env == Just curGen
      , Array.all (exprNoCaptureOrMutate envKeys <<< snd) updates ->
          let
            res = emitInPlaceRecordUpdate stLoop aliasSet curTid updates
          in Just { replStmts: res.stmts, nextTid: res.nextTempId, isTerminator: false }
    other | isFailExpr other && exprNoCaptureOrMutate envKeys other ->
      Just { replStmts: [ GoMutate "_" (substExpr stLoop aliasSet other) ], nextTid: curTid, isTerminator: true }
    _ -> Nothing

stepSingle :: String -> Int -> GoExpr -> StepState -> Maybe StepState
stepSingle stLoop stmtIdx stmt st =
  let
    envKeys = Map.keys st.env
    aliasSet = Set.delete stLoop envKeys
    s = substExpr stLoop aliasSet
  in
    case stmt of
      GoContinue _ ->
        Just (st { rewritten = Array.snoc st.rewritten stmt })
      GoMutate "_" (GoVar v)
        | Set.member v aliasSet -> Just st
        | v == stLoop -> Just (st { rewritten = Array.snoc st.rewritten stmt })
      GoRaw r
        | Just v <- parseDiscardVar r.text, Set.member v aliasSet -> Just st
        | Just v <- parseDiscardVar r.text, v == stLoop -> Just (st { rewritten = Array.snoc st.rewritten stmt })
        | isEndBranchLabel r.text -> Just (st { rewritten = Array.snoc st.rewritten stmt })
        | containsAnyIdent envKeys r.text -> Nothing
        | otherwise -> Just (st { rewritten = Array.snoc st.rewritten stmt })
      -- Shape B: Back-edge `stLoop = finalVar`
      GoMutate lhs (GoVar rhs) | lhs == stLoop ->
        if st.hasBackEdge || Map.lookup rhs st.env /= Just st.curGen then Nothing
        else Just (st { hasBackEdge = true, savedCopies = st.savedCopies + 1 })
      -- Shape D: Direct alias `dst := src`
      GoAssign dst (GoVar src)
        | isSimpleIdent dst && dst /= stLoop && not (Map.member dst st.env)
        , Map.lookup src st.env == Just st.curGen ->
            Just (st
              { env = Map.insert dst st.curGen st.env
              , savedCopies = st.savedCopies + 1
              })
      -- Shape E: Direct record update `dst := GoRecordUpdateNative _ (GoVar src) updates`
      GoAssign dst (GoRecordUpdateNative _ (GoVar src) updates)
        | not st.hasBackEdge
        , isSimpleIdent dst && dst /= stLoop && not (Map.member dst st.env)
        , Map.lookup src st.env == Just st.curGen
        , Array.all (exprNoCaptureOrMutate envKeys <<< snd) updates ->
            let
              upd = emitInPlaceRecordUpdate stLoop aliasSet st.nextTempId updates
              newGen = st.curGen + 1
            in
              Just (st
                { env = Map.insert dst newGen st.env
                , curGen = newGen
                , mutationPoints = Array.snoc st.mutationPoints { afterIdx: stmtIdx, deadGen: st.curGen }
                , rewritten = st.rewritten <> upd.stmts
                , savedCopies = st.savedCopies + 1
                , nextTempId = upd.nextTempId
                })
      -- Shape G: Read-only statement
      other ->
        if stmtNoCaptureOrMutate envKeys other then
          Just (st { rewritten = Array.snoc st.rewritten (s other) })
        else Nothing

--------------------------------------------------------------------------------
-- 3. In-Place Record Update Emission (Evaluation-Order & Aliasing Preserving)
--------------------------------------------------------------------------------

emitInPlaceRecordUpdate
  :: String
  -> Set String
  -> Int
  -> Array (Tuple String GoExpr)
  -> { stmts :: Array GoExpr, nextTempId :: Int }
emitInPlaceRecordUpdate stLoop aliasSet tempId updates =
  let
    subst = substExpr stLoop aliasSet
    substUpdates = map (\(Tuple k v) -> Tuple k (subst v)) updates
    flat = flattenNativeRecordUpdates (GoVar stLoop) substUpdates
    emitFieldUpdate (Tuple path rhs) = case rhs of
      -- In-place slice loop IIFE:
      -- `stLoop.P_f = func() []T { vals := stLoop.P_f; for ... {}; return vals }()`
      -- mutates the slice elements in place and returns the exact same slice header.
      GoCall (GoFuncLit [] [ a0@(GoAssign valsVar (GoRecordFieldAccess (GoVar s) f)), loop@(GoForRange _ _) ] (GoVar valsVar2) _) []
        | s == stLoop && valsVar2 == valsVar && recordFieldName f == path ->
            [ a0, loop ]
      _ ->
        [ GoMutate (stLoop <> "." <> path) rhs ]
    anyLaterReadsSt = Array.any (\p -> exprMentionsIdent stLoop (snd p)) (Array.drop 1 flat)
  in
    if Array.length flat <= 1 || not anyLaterReadsSt then
      { stmts: Array.concatMap emitFieldUpdate flat
      , nextTempId: tempId
      }
    else
      -- Evaluate every non-trivial / stLoop-reading RHS in left-to-right order
      -- into local temps BEFORE mutating any field of `stLoop`.
      let
        prep = foldl
          (\acc (Tuple path rhs) ->
            if isSimpleIndependentRhs stLoop rhs then
              acc { writes = Array.snoc acc.writes (GoMutate (stLoop <> "." <> path) rhs) }
            else
              let
                tName = "__ru_" <> show tempId <> "_" <> show acc.k
              in
                { k: acc.k + 1
                , pre: Array.snoc acc.pre (GoAssign tName rhs)
                , writes: Array.snoc acc.writes (GoMutate (stLoop <> "." <> path) (GoVar tName))
                })
          { k: 0, pre: [], writes: [] }
          flat
      in
        { stmts: prep.pre <> prep.writes
        , nextTempId: tempId + 1
        }

isSimpleIndependentRhs :: String -> GoExpr -> Boolean
isSimpleIndependentRhs stLoop = case _ of
  GoVar v -> v /= stLoop
  GoInt _ -> true
  GoString _ -> true
  GoCall (GoVar ty) [ GoInt _ ]
    | ty == "int64" || ty == "int32" || ty == "uint32" || ty == "float64" -> true
  GoRaw r ->
    let t = String.trim r.text
    in t == "true" || t == "false" || t == "nil"
      || t == "int64(0)" || t == "float64(0)" || t == "uint32(0)" || t == "\"\""
      || (String.indexOf (Pattern "{}") t == Just (String.length t - 2) && not (containsIdent stLoop t))
  _ -> false

--------------------------------------------------------------------------------
-- 4. Liveness, No-Capture/No-Mutation Checks, and Substitution
--------------------------------------------------------------------------------

mutationPointDead :: String -> Map String Int -> Array GoExpr -> MutationPoint -> Boolean
mutationPointDead stLoop env stmts { afterIdx, deadGen } =
  let
    deadVars = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple v g) -> if g <= deadGen then Just v else Nothing)
      (Map.toUnfoldable env :: Array (Tuple String Int))
  in
    Array.all (stmtNoReadOf stLoop deadVars) (Array.drop (afterIdx + 1) stmts)

stmtNoReadOf :: String -> Set String -> GoExpr -> Boolean
stmtNoReadOf stLoop deadVars = case _ of
  GoMutate lhs rhs | lhs == stLoop -> not (mentionsAny deadVars rhs)
  GoMutate "_" (GoVar v) | Set.member v deadVars -> true
  GoRaw r | Just v <- parseDiscardVar r.text, Set.member v deadVars -> true
  other -> not (mentionsAny deadVars other)

-- A statement is read-only / non-capturing on `envKeys` when it never mutates
-- or rebinds any tracked variable, never takes `&v` of a tracked variable,
-- never captures a tracked variable in a non-immediate closure, and never hides
-- a tracked variable inside opaque raw Go text.
stmtNoCaptureOrMutate :: Set String -> GoExpr -> Boolean
stmtNoCaptureOrMutate envKeys = check
  where
  check = case _ of
    GoRaw r
      | Just v <- parseDiscardVar r.text, Set.member v envKeys -> true
      | isEndBranchLabel r.text -> true
      | String.indexOf (Pattern "goto ") (String.trim r.text) == Just 0 -> true
      | String.trim r.text == "{" || String.trim r.text == "}" -> true
      | otherwise -> not (containsAnyIdent envKeys r.text)
    GoMutate "_" (GoVar v) | Set.member v envKeys -> true
    GoAssign lhs rhs -> not (Set.member lhs envKeys) && exprNoCaptureOrMutate envKeys rhs
    GoMutate lhs rhs -> not (containsAnyIdent envKeys lhs) && exprNoCaptureOrMutate envKeys rhs
    GoBlock ss -> Array.all check ss
    GoIfElse c y n ->
      exprNoCaptureOrMutate envKeys c && Array.all check y && Array.all check n
    GoForRange hdr ss ->
      not (containsAnyIdent envKeys hdr) && Array.all check ss
    GoFor _ ss -> Array.all check ss
    GoReturn e -> exprNoCaptureOrMutate envKeys e
    GoContinue _ -> true
    other -> exprNoCaptureOrMutate envKeys other

exprNoCaptureOrMutate :: Set String -> GoExpr -> Boolean
exprNoCaptureOrMutate envKeys = check
  where
  check expr
    | not (mentionsAny envKeys expr) = true
    | otherwise = case expr of
        -- Immediate zero-arg IIFEs run synchronously right here, not as escaping closures.
        GoCall (GoFuncLit [] ss ret _) [] ->
          Array.all (stmtNoCaptureOrMutate envKeys) ss && check ret
        GoCall (GoFuncBlock [] ss _) [] ->
          Array.all (stmtNoCaptureOrMutate envKeys) ss
        -- Non-immediate closures capture locals by reference in Go: forbid.
        GoFuncLit _ _ _ _ -> false
        GoFuncBlock _ _ _ -> false
        -- Taking `&v` directly (or `&v.P_...` of a field) would alias `stLoop`: forbid,
        -- EXCEPT `&((v.P_f)[i])` where `GoIndex` dereferences a slice header!
        GoPrefixOp "&" inner -> case inner of
          GoIndex base idx -> check base && check idx
          _ -> not (mentionsAny envKeys inner)
        GoRaw r -> not (containsAnyIdent envKeys r.text)
        GoAssign lhs rhs -> not (Set.member lhs envKeys) && check rhs
        GoMutate lhs rhs -> not (containsAnyIdent envKeys lhs) && check rhs
        GoForRange hdr ss -> not (containsAnyIdent envKeys hdr) && Array.all (stmtNoCaptureOrMutate envKeys) ss
        GoBlock ss -> Array.all (stmtNoCaptureOrMutate envKeys) ss
        other -> allGoExprChildren check other

substExpr :: String -> Set String -> GoExpr -> GoExpr
substExpr stLoop aliases = go
  where
  go = case _ of
    GoVar v | Set.member v aliases -> GoVar stLoop
    GoRef (LocalReference v) | Set.member v aliases -> GoRef (LocalReference stLoop)
    GoFuncLit ps ss ret ty ->
      let
        shadowed = Set.fromFoldable (map fst ps)
        rem = Set.difference aliases shadowed
      in
        if Set.isEmpty rem then GoFuncLit ps ss ret ty
        else GoFuncLit ps (map (substExpr stLoop rem) ss) (substExpr stLoop rem ret) ty
    GoFuncBlock ps ss ty ->
      let
        shadowed = Set.fromFoldable (map fst ps)
        rem = Set.difference aliases shadowed
      in
        if Set.isEmpty rem then GoFuncBlock ps ss ty
        else GoFuncBlock ps (map (substExpr stLoop rem) ss) ty
    GoIIFE bv e b ->
      let rem = Set.delete bv aliases
      in GoIIFE bv (go e) (if Set.isEmpty rem then b else substExpr stLoop rem b)
    other -> mapGoExprChildren go other

--------------------------------------------------------------------------------
-- 5. Small Syntactic Helpers
--------------------------------------------------------------------------------

guardBool :: Boolean -> Maybe Unit
guardBool true = Just unit
guardBool false = Nothing

splitTopBracedGroups :: Array GoExpr -> Maybe (Array (Array GoExpr))
splitTopBracedGroups arr = go 0 []
  where
  n = Array.length arr
  go i acc
    | i >= n = Just acc
    | Just { inner, nextIdx } <- takeBracedGroup i arr = go nextIdx (Array.snoc acc inner)
    | otherwise = case Array.index arr i of
        Just (GoBlock inner) -> go (i + 1) (Array.snoc acc inner)
        _ -> Nothing

parseVarDeclLhs :: String -> Maybe String
parseVarDeclLhs lhs = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
  spaceIdx <- String.indexOf (Pattern " ") rest
  let dst = String.trim (String.take spaceIdx rest)
  if isSimpleIdent dst then Just dst else Nothing

parseVarInitDecl :: String -> Maybe { dst :: String, rhs :: String }
parseVarInitDecl text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  eqIdx <- String.lastIndexOf (Pattern " = ") rest
  let
    lhs = String.trim (String.take eqIdx rest)
    rhs = String.trim (String.drop (eqIdx + 3) rest)
  spaceIdx <- String.indexOf (Pattern " ") lhs
  let dst = String.trim (String.take spaceIdx lhs)
  if isSimpleIdent dst && not (String.null rhs) then Just { dst, rhs }
  else Nothing

parseUninitVarDecl :: String -> Maybe String
parseUninitVarDecl text = do
  let t = String.trim text
  if String.contains (Pattern "=") t then Nothing
  else do
    rest <- String.stripPrefix (Pattern "var ") t
    spaceIdx <- String.indexOf (Pattern " ") rest
    let dst = String.trim (String.take spaceIdx rest)
    if isSimpleIdent dst then Just dst else Nothing

parseDiscardVar :: String -> Maybe String
parseDiscardVar text =
  map String.trim (String.stripPrefix (Pattern "_ = ") (String.trim text))

isEndBranchLabel :: String -> Boolean
isEndBranchLabel text =
  let t = String.trim text
  in String.indexOf (Pattern "end_branch_") t == Just 0
    && String.indexOf (Pattern ":") t == Just (String.length t - 1)

isFailExpr :: GoExpr -> Boolean
isFailExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoRaw r -> String.indexOf (Pattern "gopurs_runtime.Fail") (String.trim r.text) == Just 0
  _ -> false

containsAnyIdent :: Set String -> String -> Boolean
containsAnyIdent idents text =
  Array.any (\ident -> containsIdent ident text) (Array.fromFoldable idents)

mentionsAny :: Set String -> GoExpr -> Boolean
mentionsAny idents expr =
  if Set.isEmpty idents then false
  else case expr of
    GoVar v -> Set.member v idents
    GoRaw r -> containsAnyIdent idents r.text
    GoForRange hdr ss -> containsAnyIdent idents hdr || Array.any (mentionsAny idents) ss
    GoMutate lhs rhs -> containsAnyIdent idents lhs || mentionsAny idents rhs
    _ -> anyGoExprChild (mentionsAny idents) expr

--------------------------------------------------------------------------------
-- 6. Linear Field-Temporary In-Place Promotion
--------------------------------------------------------------------------------

-- | When a loop computes a replacement value for a field `stLoop.P_f` via a
-- | temporary branch (`var tmp T; if cond { ... tmp = rhs1 } else { ... tmp = rhs2 }`),
-- | optionally aliases it (`alias := tmp`), reads only `alias`/`tmp` (never
-- | `stLoop.P_f`), writes `stLoop.P_f = alias`, and never uses `tmp`/`alias`
-- | afterwards, mutate `stLoop.P_f` directly inside the branch arms and read
-- | `stLoop.P_f` in the intervening statements. This eliminates intermediate
-- | struct temporaries and full-struct copies for large record/ADT fields.
promoteLinearFieldTemps :: String -> Int -> Array GoExpr -> Array GoExpr
promoteLinearFieldTemps stLoop initTempId stmts0 = go 0 initTempId stmts0
  where
  go idx tid stmts
    | idx >= Array.length stmts = stmts
    | otherwise = case tryPromoteAt stLoop tid stmts idx of
        Just { nextStmts, nextTid } -> go idx nextTid nextStmts
        Nothing -> go (idx + 1) tid stmts

tryPromoteAt :: String -> Int -> Array GoExpr -> Int -> Maybe { nextStmts :: Array GoExpr, nextTid :: Int }
tryPromoteAt stLoop tid stmts declIdx = do
  first <- Array.index stmts declIdx
  tmpVar <- case first of
    GoRaw r -> parseUninitVarDecl r.text
    _ -> Nothing
  guardBool (tmpVar /= stLoop)
  second <- Array.index stmts (declIdx + 1)
  { cond, yesStmts, noStmts } <- case second of
    GoIfElse cond yesStmts noStmts -> Just { cond, yesStmts, noStmts }
    _ -> Nothing
  guardBool (not (exprMentionsIdent tmpVar cond))
  let
    Tuple afterAliases aliases = collectAliases (declIdx + 2) (Set.singleton tmpVar)
  { writeIdx, fieldProp } <- findFieldWrite afterAliases aliases
  let
    midStmts = Array.slice afterAliases writeIdx stmts
    postStmts = Array.drop (writeIdx + 1) stmts
  -- Fail-closed safety checks:
  -- 1. `stLoop.P_<fieldProp>` and whole `stLoop` are untouched in `midStmts`.
  guardBool (Array.all (stmtDisjointFromField stLoop fieldProp) midStmts)
  -- 2. No variable in `aliases` is mutated, address-taken, or captured in `midStmts`.
  guardBool (Array.all (stmtNoCaptureOrMutate aliases) midStmts)
  -- 3. No `GoRaw` statement in `midStmts` hides a reference to `aliases`.
  guardBool (Array.all (rawFreeOfAliases aliases) midStmts)
  -- 4. No variable in `aliases` is read strictly after `writeIdx`.
  guardBool (Array.all (stmtDeadOrDiscard aliases) postStmts)
  -- 5. Rewrite the tail `tmpVar = rhs` in both arms into in-place `stLoop.P_f` updates.
  yesRes <- rewriteFieldArm stLoop fieldProp tmpVar tid yesStmts
  noRes <- rewriteFieldArm stLoop fieldProp tmpVar yesRes.nextTid noStmts
  let
    fieldExpr = GoRecordFieldAccess (GoVar stLoop) fieldProp
    rewrittenIf = GoIfElse cond yesRes.stmts noRes.stmts
    rewrittenMid = Array.mapMaybe (substAliasToField aliases fieldExpr) midStmts
    rewrittenPost = Array.filter (not <<< isAliasDiscard aliases) postStmts
    nextStmts = Array.take declIdx stmts <> [ rewrittenIf ] <> rewrittenMid <> rewrittenPost
  pure { nextStmts, nextTid: noRes.nextTid }
  where
  n = Array.length stmts

  collectAliases idx aliases
    | idx >= n = Tuple idx aliases
    | otherwise = case Array.index stmts idx of
        Just (GoMutate "_" (GoVar v)) | Set.member v aliases ->
          collectAliases (idx + 1) aliases
        Just (GoRaw r) | Just v <- parseDiscardVar r.text, Set.member v aliases ->
          collectAliases (idx + 1) aliases
        Just (GoAssign alias (GoVar v))
          | isSimpleIdent alias && alias /= stLoop && Set.member v aliases ->
              collectAliases (idx + 1) (Set.insert alias aliases)
        _ -> Tuple idx aliases

  findFieldWrite idx aliases
    | idx >= n = Nothing
    | otherwise = case Array.index stmts idx of
        Just (GoMutate lhs (GoVar rhs))
          | Set.member rhs aliases
          , Just prop <- String.stripPrefix (Pattern (stLoop <> ".P_")) lhs
          , isSimpleIdent prop ->
              Just { writeIdx: idx, fieldProp: prop }
        _ -> findFieldWrite (idx + 1) aliases

  isAliasDiscard aliases = case _ of
    GoMutate "_" (GoVar v) -> Set.member v aliases
    GoRaw r -> case parseDiscardVar r.text of
      Just v -> Set.member v aliases
      Nothing -> false
    _ -> false

  stmtDeadOrDiscard aliases stmt =
    isAliasDiscard aliases stmt || not (mentionsAny aliases stmt)

  rawFreeOfAliases aliases = case _ of
    GoRaw r -> case parseDiscardVar r.text of
      Just v | Set.member v aliases -> true
      _ -> not (containsAnyIdent aliases r.text)
    GoForRange hdr ss -> not (containsAnyIdent aliases hdr) && Array.all (rawFreeOfAliases aliases) ss
    GoMutate lhs rhs -> not (containsAnyIdent aliases lhs) && rawFreeOfAliases aliases rhs
    other -> allGoExprChildren (rawFreeOfAliases aliases) other

  substAliasToField aliases fieldExpr stmt
    | isAliasDiscard aliases stmt = Nothing
    | otherwise = Just (substToExpr aliases fieldExpr stmt)

rewriteFieldArm
  :: String
  -> String
  -> String
  -> Int
  -> Array GoExpr
  -> Maybe { stmts :: Array GoExpr, nextTid :: Int }
rewriteFieldArm stLoop fieldProp tmpVar tid armStmts = do
  { init, last } <- Array.unsnoc armStmts
  guardBool (Array.all (not <<< exprMentionsIdent tmpVar) init)
  case last of
    GoMutate lhs rhs
      | lhs == tmpVar
      , not (exprMentionsIdent tmpVar rhs)
      , exprNoCaptureOrMutate (Set.singleton stLoop) rhs ->
          let
            upd = emitInPlaceRecordUpdate stLoop Set.empty tid [ Tuple fieldProp rhs ]
          in
            Just { stmts: init <> upd.stmts, nextTid: upd.nextTempId }
    _ -> Nothing

stmtDisjointFromField :: String -> String -> GoExpr -> Boolean
stmtDisjointFromField stLoop fieldProp = checkStmt
  where
  targetField = recordFieldName fieldProp
  targetPath = stLoop <> "." <> targetField

  lhsDisjoint lhs
    | not (containsIdent stLoop lhs) = true
    | Just rest <- String.stripPrefix (Pattern (stLoop <> ".")) lhs =
        lhs /= targetPath
          && String.indexOf (Pattern (targetPath <> ".")) lhs /= Just 0
          && not (containsIdent stLoop rest)
    | otherwise = false

  checkStmt = case _ of
    GoRaw r -> not (containsIdent stLoop r.text)
    GoMutate lhs rhs -> lhsDisjoint lhs && checkExpr rhs
    GoAssign lhs rhs -> lhs /= stLoop && checkExpr rhs
    GoBlock ss -> Array.all checkStmt ss
    GoIfElse c y n -> checkExpr c && Array.all checkStmt y && Array.all checkStmt n
    GoForRange hdr ss -> not (containsIdent stLoop hdr) && Array.all checkStmt ss
    GoFor _ ss -> Array.all checkStmt ss
    GoReturn e -> checkExpr e
    GoContinue _ -> true
    other -> checkExpr other

  checkExpr expr
    | not (exprMentionsIdent stLoop expr) = true
    | otherwise = case expr of
        GoRecordFieldAccess (GoVar v) prop | v == stLoop ->
          recordFieldName prop /= targetField
        GoVar v -> v /= stLoop
        GoRef (LocalReference v) -> v /= stLoop
        GoCall (GoFuncLit [] ss ret _) [] ->
          Array.all checkStmt ss && checkExpr ret
        GoCall (GoFuncBlock [] ss _) [] ->
          Array.all checkStmt ss
        GoFuncLit _ _ _ _ -> false
        GoFuncBlock _ _ _ -> false
        GoRaw r -> not (containsIdent stLoop r.text)
        GoMutate lhs rhs -> lhsDisjoint lhs && checkExpr rhs
        GoAssign lhs rhs -> lhs /= stLoop && checkExpr rhs
        GoForRange hdr ss -> not (containsIdent stLoop hdr) && Array.all checkStmt ss
        GoBlock ss -> Array.all checkStmt ss
        other -> allGoExprChildren checkExpr other

substToExpr :: Set String -> GoExpr -> GoExpr -> GoExpr
substToExpr aliases repl = go
  where
  go = case _ of
    GoVar v | Set.member v aliases -> repl
    GoRef (LocalReference v) | Set.member v aliases -> repl
    GoFuncLit ps ss ret ty ->
      let
        shadowed = Set.fromFoldable (map fst ps)
        rem = Set.difference aliases shadowed
      in
        if Set.isEmpty rem then GoFuncLit ps ss ret ty
        else GoFuncLit ps (map (substToExpr rem repl) ss) (substToExpr rem repl ret) ty
    GoFuncBlock ps ss ty ->
      let
        shadowed = Set.fromFoldable (map fst ps)
        rem = Set.difference aliases shadowed
      in
        if Set.isEmpty rem then GoFuncBlock ps ss ty
        else GoFuncBlock ps (map (substToExpr rem repl) ss) ty
    GoIIFE bv e b ->
      let rem = Set.delete bv aliases
      in GoIIFE bv (go e) (if Set.isEmpty rem then b else substToExpr rem repl b)
    other -> mapGoExprChildren go other

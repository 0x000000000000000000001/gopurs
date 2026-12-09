module Gopurs.Opt.Linear.LinearOrdMapLoops
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

-- General linear-ownership promotion for Int-keyed OrdMap/Set accumulators
-- threaded through tail-recursive `GoFor` loops (e.g. BFS/DFS visited sets,
-- graph/DP accumulators, stateful map builders).
--
-- Soundness invariant (fail-closed affine dataflow):
-- A `TypeValue` loop parameter `p_loop` is promoted to a loop-local transient
-- `gopurs_runtime.OrdMapIntTx` iff:
--   1. At least one Int-OrdMap mutation (`OrdMapInsertInt`, `OrdMapDeleteInt`,
--      `OrdMapAlterInt`) executes on the tracked token inside the loop.
--   2. Every mutation kills all previously live aliases except the single
--      destination carrier receiving the updated map.
--   3. No tracked carrier escapes into closures, external calls, or raw code.
--   4. Every `continue label` writes a live carrier back to `p_loop`, and any
--      `return` of a live carrier seals it via `tx.Finish()`.

data LinAtom
  = LinVar String
  | LinField String String

derive instance eqLinAtom :: Eq LinAtom
derive instance ordLinAtom :: Ord LinAtom

type Carriers =
  { vars :: Set String
  , fields :: Set (Tuple String String)
  }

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
  in
    nLen > 0 && go 0

normField :: String -> String
normField f =
  if String.indexOf (Pattern "P_") f == Just 0 then f
  else recordFieldName f

optimize :: Parameters -> GoExpr -> GoExpr
optimize params = case _ of
  GoFor label stmts -> optimizeFor params label stmts
  GoBlock stmts -> GoBlock (map (optimize params) stmts)
  GoIfElse cond yes no -> GoIfElse cond (map (optimize params) yes) (map (optimize params) no)
  other -> other

optimizeFor :: Parameters -> String -> Array GoExpr -> GoExpr
optimizeFor params label stmts =
  if not (SlabLoops.hasContinue label stmts) then
    GoFor label stmts
  else
    let
      candidates = Array.mapMaybe
        (\(Tuple name ty) -> case ty of
          TypeValue -> Just name
          _ -> Nothing)
        params
      step acc paramName = case tryPromoteParam label paramName acc.stmts of
        Nothing -> acc
        Just res -> { decls: acc.decls <> res.decls, stmts: res.stmts }
      final = foldl step { decls: [], stmts } candidates
    in
      if Array.null final.decls then
        GoFor label stmts
      else
        GoBlock (final.decls <> [ GoFor label final.stmts ])

tryPromoteParam :: String -> String -> Array GoExpr -> Maybe { decls :: Array GoExpr, stmts :: Array GoExpr }
tryPromoteParam label paramName stmts =
  let
    loopVar = paramName <> "_loop"
    initCarriers =
      { vars: Set.fromFoldable [ paramName, loopVar ]
      , fields: Set.empty
      }
    carriers = discoverFixpoint initCarriers stmts
    txVar = "__ordTx_" <> paramName
  in
    if not (hasMutOp carriers stmts) then Nothing
    else if verifyLoop label paramName loopVar carriers stmts then
      case tryFlagOverlayLowering paramName loopVar carriers stmts of
        Just flagRes -> Just flagRes
        Nothing ->
          Just
            { decls:
                [ GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar loopVar ])
                , GoMutate "_" (GoVar txVar)
                ]
            , stmts: rewriteStmts txVar carriers true stmts
            }
    else
      Nothing

-- ---- 1. Carrier discovery (fixpoint) ----

discoverFixpoint :: Carriers -> Array GoExpr -> Carriers
discoverFixpoint = go 0
  where
  go iter cur stmts =
    if iter >= 12 then cur
    else
      let next = discoverStmts cur stmts
      in if next.vars == cur.vars && next.fields == cur.fields then cur
         else go (iter + 1) next stmts

discoverStmts :: Carriers -> Array GoExpr -> Carriers
discoverStmts c stmts = foldl discoverStmt c stmts

discoverStmt :: Carriers -> GoExpr -> Carriers
discoverStmt c = case _ of
  GoAssign dst rhs -> propagateAssign c dst rhs
  GoMutate dst rhs | dst /= "_" -> propagateAssign c dst rhs
  GoBlock inner -> discoverStmts c inner
  GoIfElse _ yes no -> discoverStmts (discoverStmts c yes) no
  GoForRange _ inner -> discoverStmts c inner
  GoFor _ inner -> discoverStmts c inner
  _ -> c

propagateAssign :: Carriers -> String -> GoExpr -> Carriers
propagateAssign c dst rhs =
  let
    c0 = case rhs of
      GoCall (GoFuncBlock [] inner _) [] -> discoverStmts c inner
      GoCall (GoFuncLit [] inner _ _) [] -> discoverStmts c inner
      _ -> c
  in case rhs of
    GoVar y ->
      let
        c1 = if Set.member y c0.vars then c0 { vars = Set.insert dst c0.vars } else c0
        yFields = Array.mapMaybe (\(Tuple v f) -> if v == y then Just (Tuple dst f) else Nothing) (Array.fromFoldable c1.fields)
      in c1 { fields = Set.union c1.fields (Set.fromFoldable yFields) }
    _ | isLinExpr c0 rhs || isMutOpExpr c0 rhs ->
        c0 { vars = Set.insert dst c0.vars }
    GoRecordDict (TypeRecord _) props ->
      let
        added = Array.mapMaybe
          (\(Tuple lbl val) ->
            if isLinExpr c0 val || isMutOpExpr c0 val then Just (Tuple dst (normField lbl))
            else Nothing)
          props
      in c0 { fields = Set.union c0.fields (Set.fromFoldable added) }
    GoRecordUpdateNative (TypeRecord _) (GoVar orig) updates ->
      let
        updatedNames = Set.fromFoldable (map (normField <<< fst) updates)
        kept = Array.mapMaybe
          (\(Tuple v f) -> if v == orig && not (Set.member f updatedNames) then Just (Tuple dst f) else Nothing)
          (Array.fromFoldable c0.fields)
        added = Array.mapMaybe
          (\(Tuple lbl val) ->
            if isLinExpr c0 val || isMutOpExpr c0 val then Just (Tuple dst (normField lbl))
            else Nothing)
          updates
      in c0 { fields = Set.union c0.fields (Set.fromFoldable (kept <> added)) }
    GoCall (GoFuncBlock [] inner _) [] ->
      propagateIifeReturns c0 dst (collectTopReturns inner)
    GoCall (GoFuncLit [] inner ret _) [] ->
      propagateIifeReturns c0 dst (Array.snoc (collectTopReturns inner) ret)
    _ -> c0
  where
  fst (Tuple a _) = a

propagateIifeReturns :: Carriers -> String -> Array GoExpr -> Carriers
propagateIifeReturns c0 dst rets =
  case Array.head rets of
    Nothing -> c0
    Just _ ->
      if Array.all (\r -> isLinExpr c0 r || isMutOpExpr c0 r) rets then
        c0 { vars = Set.insert dst c0.vars }
      else
        let
          commonFields = foldl
            (\mbAcc r -> case r of
              GoVar rv ->
                let rf = Set.fromFoldable (Array.mapMaybe (\(Tuple v f) -> if v == rv then Just f else Nothing) (Array.fromFoldable c0.fields))
                in case mbAcc of
                  Nothing -> Just rf
                  Just acc -> Just (Set.intersection acc rf)
              _ -> Just Set.empty)
            Nothing
            rets
        in case commonFields of
          Just fs ->
            c0 { fields = Set.union c0.fields (Set.fromFoldable (map (Tuple dst) (Array.fromFoldable fs))) }
          Nothing -> c0

collectTopReturns :: Array GoExpr -> Array GoExpr
collectTopReturns = Array.concatMap go
  where
  go = case _ of
    GoReturn e -> [ e ]
    GoBlock inner -> collectTopReturns inner
    GoIfElse _ yes no -> collectTopReturns yes <> collectTopReturns no
    GoForRange _ inner -> collectTopReturns inner
    _ -> []

-- ---- 2. Expression classifiers ----

linAtomOf :: Carriers -> GoExpr -> Maybe LinAtom
linAtomOf c = case _ of
  GoVar v | Set.member v c.vars -> Just (LinVar v)
  GoRecordFieldAccess (GoVar v) lbl ->
    let f = normField lbl
    in if Set.member (Tuple v f) c.fields then Just (LinField v f) else Nothing
  GoStructAccess (GoVar v) f ->
    let nf = normField f
    in if Set.member (Tuple v nf) c.fields then Just (LinField v nf) else Nothing
  GoSelector (GoVar v) f ->
    let nf = normField f
    in if Set.member (Tuple v nf) c.fields then Just (LinField v nf) else Nothing
  _ -> Nothing

isLinExpr :: Carriers -> GoExpr -> Boolean
isLinExpr c e = case linAtomOf c e of
  Just _ -> true
  Nothing -> false

isRtCall :: String -> GoExpr -> Maybe (Array GoExpr)
isRtCall name = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args | fn == name -> Just args
  _ -> Nothing

data MutOp
  = MutInsert GoExpr GoExpr GoExpr
  | MutDelete GoExpr GoExpr
  | MutAlter GoExpr GoExpr GoExpr

matchMutOp :: Carriers -> GoExpr -> Maybe MutOp
matchMutOp c e = case isRtCall "OrdMapInsertInt" e of
  Just [ k, v, m ] | isLinExpr c m -> Just (MutInsert k v m)
  _ -> case isRtCall "OrdMapDeleteInt" e of
    Just [ k, m ] | isLinExpr c m -> Just (MutDelete k m)
    _ -> case isRtCall "OrdMapAlterInt" e of
      Just [ k, m, f ] | isLinExpr c m -> Just (MutAlter k m f)
      _ -> Nothing

isMutOpExpr :: Carriers -> GoExpr -> Boolean
isMutOpExpr c e = case matchMutOp c e of
  Just _ -> true
  Nothing -> false

matchReadOp :: Carriers -> GoExpr -> Maybe { args :: Array GoExpr, mapArg :: GoExpr }
matchReadOp c e = case isRtCall "OrdMapMemberInt" e of
  Just [ k, m ] | isLinExpr c m -> Just { args: [ k ], mapArg: m }
  _ -> case isRtCall "OrdMapSize" e of
    Just [ m ] | isLinExpr c m -> Just { args: [], mapArg: m }
    _ -> case isRtCall "OrdMapIsEmpty" e of
      Just [ m ] | isLinExpr c m -> Just { args: [], mapArg: m }
      _ -> matchLookupIife c e

matchLookupIife :: Carriers -> GoExpr -> Maybe { args :: Array GoExpr, mapArg :: GoExpr }
matchLookupIife c = case _ of
  GoCall (GoFuncBlock [ Tuple "_k" TypeInt64, Tuple "_m" TypeValue ] [ GoRaw rawStmt, GoReturn (GoStructValue "Data.Maybe.Maybe" _ _) ] _) [ k, m ]
    | rawStmt.text == "_v, _ok := gopurs_runtime.OrdMapLookupInt(_k, _m)" && isLinExpr c m ->
        Just { args: [ k ], mapArg: m }
  GoCall (GoFuncBlock [ Tuple "_k" TypeInt64, Tuple "_m" TypeValue ] [ GoRaw fastStmt, GoRaw slowStmt, GoReturn (GoStructValue "Data.Maybe.Maybe" _ _) ] _) [ k, m ]
    | fastStmt.text == "_v, _ok, _done := gopurs_runtime.OrdMapLookupIntFast(_k, _m)"
      && slowStmt.text == "if !_done { _v, _ok = gopurs_runtime.OrdMapLookupInt(_k, _m) }"
      && isLinExpr c m ->
        Just { args: [ k ], mapArg: m }
  _ -> Nothing

hasMutOp :: Carriers -> Array GoExpr -> Boolean
hasMutOp c = Array.any go
  where
  go e = isMutOpExpr c e || case e of
    GoAssign _ rhs -> go rhs
    GoMutate _ rhs -> go rhs
    GoBlock inner -> hasMutOp c inner
    GoIfElse cond yes no -> go cond || hasMutOp c yes || hasMutOp c no
    GoForRange _ inner -> hasMutOp c inner
    GoFor _ inner -> hasMutOp c inner
    GoCall fn args -> go fn || Array.any go args
    GoFuncBlock [] inner _ -> hasMutOp c inner
    GoFuncLit [] inner ret _ -> hasMutOp c inner || go ret
    GoRecordDict _ props -> Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateNative _ orig props -> go orig || Array.any (\(Tuple _ v) -> go v) props
    _ -> false

-- ---- 3. Strict affine dataflow verifier (fail-closed) ----

type FlowState =
  { live :: Set LinAtom
  , mutated :: Boolean
  , terminated :: Boolean
  , retAtoms :: Array (Maybe LinAtom)
  , retStructVars :: Array String
  }

structVarsOf :: Carriers -> Set String
structVarsOf c = Set.fromFoldable (map (\(Tuple v _) -> v) (Array.fromFoldable c.fields))

allTrackedOf :: Carriers -> Set String
allTrackedOf c = Set.union c.vars (structVarsOf c)

fieldsOfVar :: Carriers -> String -> Array String
fieldsOfVar c v = Array.mapMaybe (\(Tuple x f) -> if x == v then Just f else Nothing) (Array.fromFoldable c.fields)

verifyLoop :: String -> String -> String -> Carriers -> Array GoExpr -> Boolean
verifyLoop label paramName loopVar c stmts =
  let
    initState =
      { live: Set.singleton (LinVar loopVar)
      , mutated: false
      , terminated: false
      , retAtoms: []
      , retStructVars: []
      }
  in case verifyStmtSeq label paramName loopVar c true initState stmts of
    Just final -> final.mutated
    Nothing -> false

verifyStmtSeq :: String -> String -> String -> Carriers -> Boolean -> FlowState -> Array GoExpr -> Maybe FlowState
verifyStmtSeq label paramName loopVar c isOuter = go 0
  where
  go idx st arr
    | idx >= Array.length arr = Just st
    | otherwise = case Array.index arr idx of
        Nothing -> Just st
        Just stmt ->
          -- Recognize `ControlExprs` multi-arm branch sequence:
          -- one or more `GoBlock [ GoIfElse cond (arm <> [goto end_branch_X]) [] ]`,
          -- optional fallback `GoBlock fallback`, terminated by `GoRaw "end_branch_X:"`.
          case extractBranchGroup idx arr of
            Just { arms, nextIdx } ->
              verifyBranchArms label paramName loopVar c isOuter st arms >>= \st' ->
                go nextIdx st' arr
            Nothing ->
              verifyStmt label paramName loopVar c isOuter st stmt >>= \st' ->
                go (idx + 1) st' arr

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
    Just stmt -> go (i + 1) depth (Array.snoc acc stmt)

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

extractBranchGroup :: Int -> Array GoExpr -> Maybe { arms :: Array BranchArm, nextIdx :: Int }
extractBranchGroup startIdx arr = do
  firstGroup <- takeBracedGroup startIdx arr
  firstArm <- matchGuardedInner firstGroup.inner
  let
    endLabel = firstArm.endLabel
    collect i acc = case Array.index arr i of
      Just (GoRaw r) | r.text == endLabel <> ":" ->
        Just { arms: acc, nextIdx: i + 1 }
      Just _ -> case takeBracedGroup i arr of
        Just grp -> case matchGuardedInner grp.inner of
          Just arm | arm.endLabel == endLabel ->
            collect grp.nextIdx (Array.snoc acc { condStmts: arm.condStmts, mbCond: Just arm.cond, body: arm.body })
          _ ->
            case Array.index arr grp.nextIdx of
              Just (GoRaw r) | r.text == endLabel <> ":" ->
                Just { arms: Array.snoc acc { condStmts: [], mbCond: Nothing, body: grp.inner }, nextIdx: grp.nextIdx + 1 }
              _ -> Nothing
        Nothing -> case Array.index arr i of
          Just stmt -> case Array.index arr (i + 1) of
            Just (GoRaw r) | r.text == endLabel <> ":" ->
              Just { arms: Array.snoc acc { condStmts: [], mbCond: Nothing, body: [ stmt ] }, nextIdx: i + 2 }
            _ -> Nothing
          Nothing -> Nothing
      Nothing -> Nothing
  collect firstGroup.nextIdx [ { condStmts: firstArm.condStmts, mbCond: Just firstArm.cond, body: firstArm.body } ]

verifyBranchArms
  :: String
  -> String
  -> String
  -> Carriers
  -> Boolean
  -> FlowState
  -> Array BranchArm
  -> Maybe FlowState
verifyBranchArms label paramName loopVar c isOuter st0 arms =
  let
    step acc arm = do
      st <- acc
      stCond <- verifyStmtSeq label paramName loopVar c isOuter (st0 { mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) arm.condStmts
      if stCond.mutated || stCond.terminated then Nothing else pure unit
      case arm.mbCond of
        Just cond ->
          if not (verifyPureReadExpr c stCond.live cond) then Nothing else pure unit
        Nothing -> pure unit
      armOut <- verifyStmtSeq label paramName loopVar c isOuter stCond arm.body
      let
        mergedLive =
          if armOut.terminated then st.live
          else case st.live of
            Nothing -> Just armOut.live
            Just prev -> Just (Set.intersection prev armOut.live)
      Just
        { live: mergedLive
        , mutated: st.mutated || armOut.mutated
        , retAtoms: st.retAtoms <> armOut.retAtoms
        , retStructVars: st.retStructVars <> armOut.retStructVars
        }
  in do
    res <- foldl step (Just { live: Nothing, mutated: st0.mutated, retAtoms: st0.retAtoms, retStructVars: st0.retStructVars }) arms
    Just
      { live: case res.live of
          Just l -> l
          Nothing -> Set.empty
      , mutated: res.mutated
      , terminated: case res.live of
          Nothing -> true
          Just _ -> false
      , retAtoms: res.retAtoms
      , retStructVars: res.retStructVars
      }

verifyStmt :: String -> String -> String -> Carriers -> Boolean -> FlowState -> GoExpr -> Maybe FlowState
verifyStmt label paramName loopVar c isOuter st stmt
  | st.terminated = Just st
  | otherwise = case stmt of
      GoContinue target | target == label ->
        if Set.member (LinVar loopVar) st.live then
          Just (st { terminated = true })
        else Nothing
      GoContinue _ -> Nothing
      GoReturn e ->
        if isOuter then
          case linAtomOf c e of
            Just atom ->
              if Set.member atom st.live then
                Just (st { terminated = true })
              else Nothing
            Nothing ->
              if verifyPureReadExpr c st.live e then
                Just (st { terminated = true })
              else Nothing
        else
          -- Return from a 0-arg local IIFE
          case linAtomOf c e of
            Just atom | Set.member atom st.live ->
              Just (st { terminated = true, retAtoms = Array.snoc st.retAtoms (Just atom) })
            _ -> case e of
              GoVar sv | not (Array.null (fieldsOfVar c sv)) ->
                if Array.all (\f -> Set.member (LinField sv f) st.live) (fieldsOfVar c sv) then
                  Just (st { terminated = true, retStructVars = Array.snoc st.retStructVars sv })
                else Nothing
              _ ->
                if verifyPureReadExpr c st.live e then
                  Just (st { terminated = true, retAtoms = Array.snoc st.retAtoms Nothing })
                else Nothing
      GoMutate "_" (GoVar _) -> Just st
      GoMutate dst rhs -> verifyAssignLike label paramName loopVar c st dst rhs
      GoAssign dst rhs -> verifyAssignLike label paramName loopVar c st dst rhs
      GoBlock inner -> verifyStmtSeq label paramName loopVar c isOuter st inner
      GoIfElse cond yes no ->
        if not (verifyPureReadExpr c st.live cond) then Nothing
        else do
          ry <- verifyStmtSeq label paramName loopVar c isOuter (st { mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) yes
          rn <- verifyStmtSeq label paramName loopVar c isOuter (st { mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) no
          let
            live' = case ry.terminated, rn.terminated of
              true, true -> Set.empty
              true, false -> rn.live
              false, true -> ry.live
              false, false -> Set.intersection ry.live rn.live
          Just
            { live: live'
            , mutated: st.mutated || ry.mutated || rn.mutated
            , terminated: ry.terminated && rn.terminated
            , retAtoms: st.retAtoms <> ry.retAtoms <> rn.retAtoms
            , retStructVars: st.retStructVars <> ry.retStructVars <> rn.retStructVars
            }
      GoForRange rangeHeader inner ->
        let tracked = allTrackedOf c
        in if Array.any (\v -> containsIdent v rangeHeader) (Array.fromFoldable tracked) then Nothing
        else do
          -- Verify loop body once, then verify fixpoint from converged live set (1-2 passes).
          pass1 <- verifyStmtSeq label paramName loopVar c false (st { mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) inner
          if pass1.terminated || not (Array.null pass1.retAtoms) || not (Array.null pass1.retStructVars) then Nothing
          else do
            let converged = Set.intersection st.live pass1.live
            pass2 <- verifyStmtSeq label paramName loopVar c false (st { live = converged, mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) inner
            if pass2.terminated then Nothing
            else
              let finalLive = Set.intersection converged pass2.live
              in if Set.isEmpty finalLive then Nothing
                 else Just (st { live = finalLive, mutated = st.mutated || pass1.mutated || pass2.mutated })
      GoRaw code ->
        let
          txt = code.text
          trimmed = String.trim txt
          tracked = allTrackedOf c
          initLine = "var " <> paramName <> " gopurs_runtime.Value = " <> loopVar
          isComment = String.indexOf (Pattern "//") trimmed == Just 0
          isAllowedSuppress = Array.any (\v -> txt == "_ = " <> v) (Array.fromFoldable tracked)
          isAllowedVarDecl =
            String.indexOf (Pattern "var ") txt == Just 0
              && not (String.contains (Pattern "=") txt)
          mentionsAny = Array.any (\v -> containsIdent v txt) (Array.fromFoldable tracked)
        in
          if txt == initLine then
            if Set.member (LinVar loopVar) st.live then
              Just (st { live = Set.insert (LinVar paramName) st.live })
            else Nothing
          else if isComment || isAllowedSuppress || isAllowedVarDecl || not mentionsAny then
            Just st
          else Nothing
      _ ->
        if verifyPureReadExpr c st.live stmt then Just st else Nothing

verifyAssignLike :: String -> String -> String -> Carriers -> FlowState -> String -> GoExpr -> Maybe FlowState
verifyAssignLike label paramName loopVar c st dst rhs =
  case matchMutOp c rhs of
    Just mut -> do
      verifyMutArgs c st.live mut
      if Set.member dst c.vars then
        Just (st { live = Set.singleton (LinVar dst), mutated = true })
      else Nothing
    Nothing -> case linAtomOf c rhs of
      Just atom ->
        if Set.member atom st.live && Set.member dst c.vars then
          Just (st { live = Set.insert (LinVar dst) st.live })
        else Nothing
      Nothing -> case rhs of
        GoVar src | not (Array.null (fieldsOfVar c src)) ->
          let
            sFields = fieldsOfVar c src
            dFields = fieldsOfVar c dst
          in
            if Array.all (\f -> Set.member (LinField src f) st.live) sFields
              && Array.all (\f -> Array.elem f dFields) sFields then
              Just (st { live = Set.union st.live (Set.fromFoldable (map (LinField dst) sFields)) })
            else Nothing
        GoRecordDict (TypeRecord _) props ->
          verifyRecordBuild c st dst props
        GoRecordUpdateNative (TypeRecord _) (GoVar orig) updates ->
          let
            updatedNames = Set.fromFoldable (map (normField <<< fst) updates)
            origFields = fieldsOfVar c orig
            keptFields = Array.filter (\f -> not (Set.member f updatedNames)) origFields
          in
            if Array.all (\f -> Set.member (LinField orig f) st.live) keptFields then do
              res <- verifyRecordBuild c st dst updates
              if res.mutated && not (Array.null keptFields) then Nothing
              else Just (res { live = Set.union res.live (Set.fromFoldable (map (LinField dst) keptFields)) })
            else Nothing
        GoCall (GoFuncBlock [] inner _) [] ->
          verifyLocalIife label paramName loopVar c st dst inner
        GoCall (GoFuncLit [] inner ret _) [] ->
          verifyLocalIife label paramName loopVar c st dst (Array.snoc inner (GoReturn ret))
        _ ->
          if not (Set.member dst (allTrackedOf c)) && verifyPureReadExpr c st.live rhs then
            Just st
          else Nothing
  where
  fst (Tuple a _) = a

verifyLocalIife :: String -> String -> String -> Carriers -> FlowState -> String -> Array GoExpr -> Maybe FlowState
verifyLocalIife label paramName loopVar c st dst inner = do
  innerOut <- verifyStmtSeq label paramName loopVar c false (st { mutated = false, terminated = false, retAtoms = [], retStructVars = [] }) inner
  if not (Array.null innerOut.retStructVars) && Array.null innerOut.retAtoms then
    let
      dFields = fieldsOfVar c dst
      okAll = Array.all (\rv -> Array.all (\f -> Array.elem f (fieldsOfVar c rv)) dFields) innerOut.retStructVars
    in
      if okAll && not (Array.null dFields) then
        let
          dstAtoms = Set.fromFoldable (map (LinField dst) dFields)
          live' = if innerOut.mutated then dstAtoms else Set.union st.live dstAtoms
        in Just (st { live = live', mutated = st.mutated || innerOut.mutated })
      else Nothing
  else if not (Array.null innerOut.retAtoms) && Array.null innerOut.retStructVars then
    let
      isJustAtom = case _ of
        Just _ -> true
        Nothing -> false
    in
      if Array.all isJustAtom innerOut.retAtoms && Set.member dst c.vars then
        let live' = if innerOut.mutated then Set.singleton (LinVar dst) else Set.insert (LinVar dst) st.live
        in Just (st { live = live', mutated = st.mutated || innerOut.mutated })
      else if Array.all (not <<< isJustAtom) innerOut.retAtoms && not (Set.member dst (allTrackedOf c)) then
        if innerOut.mutated then Nothing else Just st
      else Nothing
  else Nothing

verifyRecordBuild :: Carriers -> FlowState -> String -> Array (Tuple String GoExpr) -> Maybe FlowState
verifyRecordBuild c st dst props =
  let
    step acc (Tuple lbl val) = do
      cur <- acc
      let f = normField lbl
      case matchMutOp c val of
        Just mut ->
          -- At most one mutation per record literal and no other linear read after/beside it.
          if cur.mut || cur.sawLinCopy then Nothing
          else do
            verifyMutArgs c st.live mut
            if Set.member (Tuple dst f) c.fields then
              Just { mut: true, sawLinCopy: false, added: Array.snoc cur.added (LinField dst f) }
            else Nothing
        Nothing -> case linAtomOf c val of
          Just atom ->
            if cur.mut || not (Set.member atom st.live) then Nothing
            else if Set.member (Tuple dst f) c.fields then
              Just { mut: cur.mut, sawLinCopy: true, added: Array.snoc cur.added (LinField dst f) }
            else Nothing
          Nothing ->
            if verifyPureReadExpr c st.live val then Just cur else Nothing
  in do
    res <- foldl step (Just { mut: false, sawLinCopy: false, added: [] }) props
    let
      addedSet = Set.fromFoldable res.added
      live' = if res.mut then addedSet else Set.union st.live addedSet
    Just (st { live = live', mutated = st.mutated || res.mut })

verifyMutArgs :: Carriers -> Set LinAtom -> MutOp -> Maybe Unit
verifyMutArgs c live = case _ of
  MutInsert k v m -> checkMap m *> checkPure k *> checkPure v
  MutDelete k m -> checkMap m *> checkPure k
  MutAlter k m f -> checkMap m *> checkPure k *> checkPure f
  where
  checkMap m = case linAtomOf c m of
    Just atom | Set.member atom live -> Just unit
    _ -> Nothing
  checkPure e = if verifyNoLinUse c live e then Just unit else Nothing

-- Verifies an expression that does NOT mutate the linear token and does NOT escape any tracked variable.
verifyPureReadExpr :: Carriers -> Set LinAtom -> GoExpr -> Boolean
verifyPureReadExpr c live e = case matchReadOp c e of
  Just { args, mapArg } ->
    (case linAtomOf c mapArg of
      Just atom -> Set.member atom live
      Nothing -> false)
      && Array.all (verifyPureReadExpr c live) args
  Nothing -> verifyNoLinUse c live e

-- Verifies an expression does not directly consume a linear value (only unrelated struct fields or nested read ops).
verifyNoLinUse :: Carriers -> Set LinAtom -> GoExpr -> Boolean
verifyNoLinUse c live = go
  where
  tracked = allTrackedOf c
  go e = case matchReadOp c e of
    Just { args, mapArg } ->
      (case linAtomOf c mapArg of
        Just atom -> Set.member atom live
        Nothing -> false)
        && Array.all go args
    Nothing -> case e of
      GoVar v -> not (Set.member v tracked)
      GoRecordFieldAccess (GoVar v) lbl ->
        let f = normField lbl
        in not (Set.member v c.vars) && not (Set.member (Tuple v f) c.fields)
      GoStructAccess (GoVar v) f ->
        let nf = normField f
        in not (Set.member v c.vars) && not (Set.member (Tuple v nf) c.fields)
      GoSelector (GoVar v) f ->
        let nf = normField f
        in not (Set.member v c.vars) && not (Set.member (Tuple v nf) c.fields)
      GoRef _ -> true
      GoString _ -> true
      GoInt _ -> true
      GoCall fn args -> go fn && Array.all go args
      GoTypeApply fn _ -> go fn
      GoSelector obj _ -> go obj
      GoRecordFieldAccess obj _ -> go obj
      GoStructAccess obj _ -> go obj
      GoRecordAccess obj _ -> go obj
      GoRecordAccessStatic obj _ _ -> go obj
      GoConstructor _ _ _ args -> Array.all go args
      GoConstructorDict _ args -> Array.all go args
      GoConstructorAccess obj _ _ _ _ -> go obj
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ x -> go x
      GoTypeAssertion x _ -> go x
      GoIndex a i -> go a && go i
      GoBoxStructPointer _ x -> go x
      GoBoxIntArray x -> go x
      GoUnboxIntArray x -> go x
      GoFreshFilterArray x -> go x
      GoStructValue _ _ args -> Array.all go args
      GoRecordDict _ props -> Array.all (\(Tuple _ v) -> go v) props
      GoRecordUpdateDict obj props -> go obj && Array.all (\(Tuple _ v) -> go v) props
      GoRecordUpdateStatic obj _ u1 u2 -> go obj && Array.all (\(Tuple _ v) -> go v) u1 && Array.all (\(Tuple _ v) -> go v) u2
      GoRecordUpdateNative _ orig props ->
        (case orig of
          GoVar v -> not (Set.member v tracked)
          _ -> go orig)
          && Array.all (\(Tuple _ v) -> go v) props
      GoFuncBlock [] inner _ -> Array.all goStmt inner
      GoFuncBlock _ _ _ -> not (mentionsTracked tracked e)
      GoFuncLit [] inner ret _ -> Array.all goStmt inner && go ret
      GoFuncLit _ _ _ _ -> not (mentionsTracked tracked e)
      GoRaw code ->
        String.indexOf (Pattern "//") (String.trim code.text) == Just 0
          || not (Array.any (\v -> containsIdent v code.text) (Array.fromFoldable tracked))
      GoBlock inner -> Array.all goStmt inner
      _ -> not (mentionsTracked tracked e)
  goStmt = case _ of
    GoAssign _ rhs -> go rhs
    GoMutate _ rhs -> go rhs
    GoReturn x -> go x
    GoIfElse cond y n -> go cond && Array.all goStmt y && Array.all goStmt n
    GoBlock inner -> Array.all goStmt inner
    other -> go other

mentionsTracked :: Set String -> GoExpr -> Boolean
mentionsTracked tracked = go
  where
  many xs = Array.any go xs
  go = case _ of
    GoVar v -> Set.member v tracked
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock stmts -> many stmts
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoRecordDict _ props -> Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateDict obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateStatic obj _ u1 u2 -> go obj || Array.any (\(Tuple _ v) -> go v) u1 || Array.any (\(Tuple _ v) -> go v) u2
    GoRecordUpdateNative _ obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoIIFE _ val b -> go val || go b
    GoLetRec binds b -> Array.any (\(Tuple _ v) -> go v) binds || go b
    GoRecordAccess obj _ -> go obj
    GoStructAccess obj _ -> go obj
    GoRecordFieldAccess obj _ -> go obj
    GoRecordAccessStatic obj _ _ -> go obj
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess obj _ _ _ _ -> go obj
    GoBranch bs def -> Array.any (\(Tuple a b) -> go a || go b) bs || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ x -> go x
    GoTypeAssertion x _ -> go x
    GoIndex a i -> go a || go i
    GoBoxStructPointer _ x -> go x
    GoBoxIntArray x -> go x
    GoUnboxIntArray x -> go x
    GoFreshFilterArray x -> go x
    GoRaw code -> Array.any (\v -> containsIdent v code.text) (Array.fromFoldable tracked)
    GoFor _ inner -> many inner
    GoForRange r inner -> Array.any (\v -> containsIdent v r) (Array.fromFoldable tracked) || many inner
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) (Array.fromFoldable tracked) || go rhs
    GoIfElse c y n -> go c || many y || many n
    GoFuncBlock _ inner _ -> many inner
    GoFuncLit _ inner e _ -> many inner || go e
    GoStructValue _ _ args -> many args
    _ -> false

-- ---- 4. AST Rewriter ----

rewriteStmts :: String -> Carriers -> Boolean -> Array GoExpr -> Array GoExpr
rewriteStmts txVar c isOuter stmts = map (rewriteStmt txVar c isOuter) stmts

rewriteStmt :: String -> Carriers -> Boolean -> GoExpr -> GoExpr
rewriteStmt txVar c isOuter = case _ of
  GoReturn e | isOuter && isLinExpr c e ->
    GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
  GoReturn e -> GoReturn (rewriteExpr txVar c e)
  GoAssign dst rhs -> GoAssign dst (rewriteExpr txVar c rhs)
  GoMutate dst rhs -> GoMutate dst (rewriteExpr txVar c rhs)
  GoBlock inner -> GoBlock (rewriteStmts txVar c isOuter inner)
  GoIfElse cond yes no -> GoIfElse (rewriteExpr txVar c cond) (rewriteStmts txVar c isOuter yes) (rewriteStmts txVar c isOuter no)
  GoForRange r inner -> GoForRange r (rewriteStmts txVar c false inner)
  GoFor l inner -> GoFor l (rewriteStmts txVar c false inner)
  other -> rewriteExpr txVar c other

isUnitValExpr :: GoExpr -> Boolean
isUnitValExpr = case _ of
  GoCall (GoRef (SymbolReference sym)) [] -> sym.name == "Get_Data_Unit_unit"
  GoCall (GoRef (LocalReference name)) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoVar name) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoSelector _ name) [] -> name == "Get_Data_Unit_unit"
  _ -> false

rewriteExpr :: String -> Carriers -> GoExpr -> GoExpr
rewriteExpr txVar c = go
  where
  go e = case matchMutOp c e of
    Just (MutInsert k v _) ->
      let
        fastMethod = if isUnitValExpr v then "InsertSmallBitsFast" else "InsertDenseFast"
      in
        GoCall (GoFuncBlock []
          [ GoAssign "_insK" (go k)
          , GoAssign "_insV" (go v)
          , GoIfElse (GoPrefixOp "!" (GoCall (GoSelector (GoVar txVar) fastMethod) [ GoVar "_insK", GoVar "_insV" ]))
              [ GoCall (GoSelector (GoVar txVar) "Insert") [ GoVar "_insK", GoVar "_insV" ] ]
              []
          , GoReturn (rawGo "gopurs_runtime.Value{}")
          ] TypeValue) []
    Just (MutDelete k _) ->
      GoCall (GoFuncBlock []
        [ GoCall (GoSelector (GoVar txVar) "Delete") [ go k ]
        , GoReturn (rawGo "gopurs_runtime.Value{}")
        ] TypeValue) []
    Just (MutAlter k _ f) ->
      GoCall (GoFuncBlock []
        [ GoCall (GoSelector (GoVar txVar) "Alter") [ go k, go f ]
        , GoReturn (rawGo "gopurs_runtime.Value{}")
        ] TypeValue) []
    Nothing -> case isRtCall "OrdMapMemberInt" e of
      Just [ k, m ] | isLinExpr c m ->
        GoCall (GoFuncBlock [ Tuple "_mk" TypeInt64 ]
          [ rawGo ("if _ok, _done := " <> txVar <> ".MemberFast(_mk); _done { return _ok }")
          , GoReturn (GoCall (GoSelector (GoVar txVar) "Member") [ GoVar "_mk" ])
          ] TypeBool) [ go k ]
      _ -> case isRtCall "OrdMapSize" e of
        Just [ m ] | isLinExpr c m ->
          GoCall (GoVar "int64") [ GoCall (GoSelector (GoVar txVar) "Size") [] ]
        _ -> case isRtCall "OrdMapIsEmpty" e of
          Just [ m ] | isLinExpr c m ->
            GoBinOp "==" (GoCall (GoSelector (GoVar txVar) "Size") []) (GoInt 0)
          _ -> case matchLookupIife c e of
            Just { args: [ k ] } ->
              GoCall (GoFuncBlock [ Tuple "_k" TypeInt64 ]
                [ rawGo ("_v, _ok, _done := " <> txVar <> ".LookupFast(_k)")
                , rawGo ("if !_done { _v, _ok = " <> txVar <> ".Lookup(_k) }")
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] (TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ])) [ go k ]
            _ -> case e of
              GoCall fn args -> GoCall (go fn) (map go args)
              GoTypeApply fn tys -> GoTypeApply (go fn) tys
              GoSelector obj f -> GoSelector (go obj) f
              GoBlock inner -> GoBlock (rewriteStmts txVar c false inner)
              GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple l v) -> Tuple l (go v)) props)
              GoRecordUpdateDict obj props -> GoRecordUpdateDict (go obj) (map (\(Tuple l v) -> Tuple l (go v)) props)
              GoRecordUpdateStatic obj sz u1 u2 ->
                GoRecordUpdateStatic (go obj) sz
                  (map (\(Tuple i v) -> Tuple i (go v)) u1)
                  (map (\(Tuple l v) -> Tuple l (go v)) u2)
              GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (go orig) (map (\(Tuple l v) -> Tuple l (go v)) props)
              GoRecordAccess obj f -> GoRecordAccess (go obj) f
              GoStructAccess obj f -> GoStructAccess (go obj) f
              GoRecordFieldAccess obj f -> GoRecordFieldAccess (go obj) f
              GoRecordAccessStatic obj sz i -> GoRecordAccessStatic (go obj) sz i
              GoConstructor n s tys args -> GoConstructor n s tys (map go args)
              GoConstructorDict n args -> GoConstructorDict n (map go args)
              GoConstructorAccess obj s tys i p -> GoConstructorAccess (go obj) s tys i p
              GoBinOp op l r -> GoBinOp op (go l) (go r)
              GoPrefixOp op x -> GoPrefixOp op (go x)
              GoTypeAssertion x ty -> GoTypeAssertion (go x) ty
              GoIndex a i -> GoIndex (go a) (go i)
              GoBoxStructPointer s x -> GoBoxStructPointer s (go x)
              GoBoxIntArray x -> GoBoxIntArray (go x)
              GoUnboxIntArray x -> GoUnboxIntArray (go x)
              GoFreshFilterArray x -> GoFreshFilterArray (go x)
              GoFuncBlock [] inner retTy -> GoFuncBlock [] (rewriteStmts txVar c false inner) retTy
              GoFuncLit [] inner ret retTy -> GoFuncLit [] (rewriteStmts txVar c false inner) (go ret) retTy
              GoStructValue n tys args -> GoStructValue n tys (map go args)
              other -> other

-- ---- 5. Dead-at-exit read-only map + monotone flag-bitset overlay ----
--
-- When an affine Int-keyed OrdMap loop parameter `p_loop`:
--   1. is dead at loop exit (no outer `return` returns the map or a tracked carrier),
--   2. performs ONLY guarded lookups `lu := lookup(k, m); if lu.V1 && !flag(lu.V0) { ... }`
--      where `lu` does not escape the guarded `then` branch (so `Nothing` and
--      `Just (Tuple true _)` follow the exact same fallthrough path), and
--   3. every mutation inside the guarded `then` branch is a monotone flag-flip
--      `OrdMapInsertInt(k, Tuple(true, payload(lu.V0)), m)` preserving the exact
--      original payload for the same pure key `k`,
-- we keep the input map strictly read-only (`__flagBase_<p>`) and track newly
-- marked keys in a zero-allocation stack bitset `[32]uint64` (keys `0..2047`)
-- with a lazy `map[int64]struct{}` overflow for negative or `>= 2048` keys.
-- This eliminates cloning the initial map via `OrdMapBeginInt`, eliminates all
-- updated `Tuple` allocations, and skips map lookups on already-marked keys.

type ActiveFlagGuard =
  { luVar :: String
  , keyExpr :: GoExpr
  , keyVar :: String
  , flagIdx :: Int
  , payloadIdx :: Int
  , payloadAliases :: Set String
  }

type FlagVars =
  { baseVar :: String
  , denseVar :: String
  , denseBaseVar :: String
  , bitsVar :: String
  , overVar :: String
  }

tryFlagOverlayLowering :: String -> String -> Carriers -> Array GoExpr -> Maybe { decls :: Array GoExpr, stmts :: Array GoExpr }
tryFlagOverlayLowering paramName loopVar c stmts =
  let
    fv =
      { baseVar: "__flagBase_" <> paramName
      , denseVar: "__flagDense_" <> paramName
      , denseBaseVar: "__flagDenseBase_" <> paramName
      , bitsVar: "__flagBits_" <> paramName
      , overVar: "__flagOver_" <> paramName
      }
  in
    case rewriteFlagStmts fv c true Nothing 0 stmts of
      Just res | res.mutCount > 0 ->
        Just
          { decls:
              [ GoAssign fv.baseVar (GoVar loopVar)
              , GoMutate "_" (GoVar fv.baseVar)
              , rawGo (fv.denseVar <> ", " <> fv.denseBaseVar <> " := gopurs_runtime.OrdMapDenseSlice(" <> fv.baseVar <> ")")
              , GoMutate "_" (GoVar fv.denseVar)
              , GoMutate "_" (GoVar fv.denseBaseVar)
              , rawGo ("var " <> fv.bitsVar <> " [32]uint64")
              , GoMutate "_" (GoVar fv.bitsVar)
              , rawGo ("var " <> fv.overVar <> " map[int64]struct{}")
              , GoMutate "_" (GoVar fv.overVar)
              ]
          , stmts: res.stmts
          }
      _ -> Nothing

type FlagRewriteResult =
  { stmts :: Array GoExpr
  , nextId :: Int
  , mutCount :: Int
  }

rewriteFlagStmts
  :: FlagVars
  -> Carriers
  -> Boolean
  -> Maybe ActiveFlagGuard
  -> Int
  -> Array GoExpr
  -> Maybe FlagRewriteResult
rewriteFlagStmts fv c isOuter = go 0 [] 0
  where
  go idx acc mutCount mbGuard nid arr
    | idx >= Array.length arr =
        Just { stmts: acc, nextId: nid, mutCount }
    | otherwise = case Array.index arr idx of
        Nothing -> Just { stmts: acc, nextId: nid, mutCount }
        Just stmt -> case stmt of
          -- Case 1: guarded `luVar := lookup(keyExpr, map)` followed by `if luVar.V1 && !flag(luVar.V0)`
          GoAssign luVar rhs | Just { args: [ keyExpr ] } <- matchLookupIife c rhs -> do
            if not (isPureKeyExpr keyExpr) || exprHasMapOp c keyExpr then Nothing else pure unit
            let bridged = collectBridgeStmts luVar (idx + 1) arr
            guardIf <- extractGuardedIf bridged.nextIdx arr
            let tailStmts = Array.drop guardIf.afterIdx arr
            if stmtsMentionIdent luVar tailStmts || stmtsMentionIdent luVar guardIf.elseStmts then
              Nothing
            else pure unit
            matched <- matchFlagGuardShape luVar guardIf.cond guardIf.thenStmts (Array.null guardIf.elseStmts)
            let keyVars = exprVarSet keyExpr
            if stmtsMutateAnyOf keyVars matched.innerThen then Nothing else pure unit
            let
              keyVar = "__flagK_" <> show nid
              skipVar = "__flagSkip_" <> show nid
              nid1 = nid + 1
              childGuard = Just
                { luVar
                , keyExpr
                , keyVar
                , flagIdx: matched.flagIdx
                , payloadIdx: matched.payloadIdx
                , payloadAliases: matched.initialPayloadAliases
                }
            innerRes <- rewriteFlagStmts fv c isOuter childGuard nid1 matched.innerThen
            elseRes <- rewriteFlagStmts fv c isOuter mbGuard innerRes.nextId guardIf.elseStmts
            let
              rebuiltThen = matched.rebuildThen innerRes.stmts
              rebuiltIf = wrapGuardedIf guardIf rebuiltThen elseRes.stmts
              varBridge = Array.filter isVarDeclStmt bridged.stmts
              otherBridge = Array.filter (not <<< isVarDeclStmt) bridged.stmts
              fusedStmts =
                if Array.null elseRes.stmts then
                  varBridge <> emitFlagGuardedLookup fv keyVar skipVar keyExpr luVar (otherBridge <> rebuiltIf)
                else
                  emitFlagLookup fv keyVar skipVar keyExpr luVar <> bridged.stmts <> rebuiltIf
            go guardIf.afterIdx (acc <> fusedStmts) (mutCount + innerRes.mutCount + elseRes.mutCount) mbGuard elseRes.nextId arr

          -- Case 2: monotone flag-flip mutation `dst = OrdMapInsertInt(k, Tuple(true, payload), m)`
          GoMutate dst rhs | Just (MutInsert insK insV _) <- matchMutOp c rhs -> do
            g <- mbGuard
            if insK == g.keyExpr && isMonotoneFlagTrueTuple g.luVar g.flagIdx g.payloadIdx g.payloadAliases insV then
              let markStmts = emitFlagMark fv.bitsVar fv.overVar g.keyVar <> [ GoMutate dst (rawGo "gopurs_runtime.Value{}") ]
              in go (idx + 1) (acc <> markStmts) (mutCount + 1) mbGuard nid arr
            else Nothing

          GoAssign dst rhs | Just (MutInsert insK insV _) <- matchMutOp c rhs -> do
            g <- mbGuard
            if insK == g.keyExpr && isMonotoneFlagTrueTuple g.luVar g.flagIdx g.payloadIdx g.payloadAliases insV then
              let
                markStmts = emitFlagMark fv.bitsVar fv.overVar g.keyVar
                  <> [ GoAssign dst (rawGo "gopurs_runtime.Value{}"), GoMutate "_" (GoVar dst) ]
              in go (idx + 1) (acc <> markStmts) (mutCount + 1) mbGuard nid arr
            else Nothing

          -- Case 3: structural recursion & fail-closed rejection of any other map op or return escape
          GoBlock inner -> do
            r <- rewriteFlagStmts fv c isOuter mbGuard nid inner
            go (idx + 1) (Array.snoc acc (GoBlock r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoIfElse cond yes no -> do
            if exprHasMapOp c cond then Nothing else pure unit
            ry <- rewriteFlagStmts fv c isOuter mbGuard nid yes
            rn <- rewriteFlagStmts fv c isOuter mbGuard ry.nextId no
            go (idx + 1) (Array.snoc acc (GoIfElse cond ry.stmts rn.stmts)) (mutCount + ry.mutCount + rn.mutCount) mbGuard rn.nextId arr

          GoForRange hdr inner -> do
            r <- rewriteFlagStmts fv c false Nothing nid inner
            go (idx + 1) (Array.snoc acc (GoForRange hdr r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoFor lbl inner -> do
            r <- rewriteFlagStmts fv c false Nothing nid inner
            go (idx + 1) (Array.snoc acc (GoFor lbl r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoReturn e ->
            if isOuter && (isLinExpr c e || mentionsTracked (allTrackedOf c) e) then Nothing
            else if exprHasMapOp c e then Nothing
            else go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard nid arr

          GoAssign dst rhs -> do
            if isMutOpExpr c rhs then Nothing else pure unit
            case rhs of
              GoCall (GoFuncBlock [] inner retTy) [] -> do
                r <- rewriteFlagStmts fv c false mbGuard nid inner
                let mbGuard' = updatePayloadAliasesAssign dst rhs mbGuard
                go (idx + 1) (Array.snoc acc (GoAssign dst (GoCall (GoFuncBlock [] r.stmts retTy) []))) (mutCount + r.mutCount) mbGuard' r.nextId arr
              _ ->
                if exprHasMapOp c rhs then Nothing
                else
                  let mbGuard' = updatePayloadAliasesAssign dst rhs mbGuard
                  in go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard' nid arr

          GoMutate dst rhs -> do
            if isMutOpExpr c rhs then Nothing else pure unit
            case rhs of
              GoCall (GoFuncBlock [] inner retTy) [] -> do
                r <- rewriteFlagStmts fv c false mbGuard nid inner
                let mbGuard' = dropPayloadAlias dst mbGuard
                go (idx + 1) (Array.snoc acc (GoMutate dst (GoCall (GoFuncBlock [] r.stmts retTy) []))) (mutCount + r.mutCount) mbGuard' r.nextId arr
              _ ->
                if exprHasMapOp c rhs then Nothing
                else
                  let mbGuard' = dropPayloadAlias dst mbGuard
                  in go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard' nid arr

          other ->
            if exprHasMapOp c other then Nothing
            else go (idx + 1) (Array.snoc acc other) mutCount mbGuard nid arr

updatePayloadAliasesAssign :: String -> GoExpr -> Maybe ActiveFlagGuard -> Maybe ActiveFlagGuard
updatePayloadAliasesAssign dst rhs = case _ of
  Nothing -> Nothing
  Just g ->
    if matchTupleField g.luVar rhs == Just g.payloadIdx then
      Just (g { payloadAliases = Set.insert dst g.payloadAliases })
    else
      Just (g { payloadAliases = Set.delete dst g.payloadAliases })

dropPayloadAlias :: String -> Maybe ActiveFlagGuard -> Maybe ActiveFlagGuard
dropPayloadAlias dst = map (\g -> g { payloadAliases = Set.delete dst g.payloadAliases })

isVarDeclStmt :: GoExpr -> Boolean
isVarDeclStmt = case _ of
  GoRaw { text } -> String.indexOf (Pattern "var ") (String.trim text) == Just 0
  _ -> false

emitFlagSkipCheck :: FlagVars -> String -> String -> GoExpr -> Array GoExpr
emitFlagSkipCheck fv keyVar skipVar keyExpr =
  [ GoAssign keyVar keyExpr
  , rawGo ("var " <> skipVar <> " bool")
  , GoIfElse (rawGo ("uint64(" <> keyVar <> ") < 2048"))
      [ rawGo (skipVar <> " = (" <> fv.bitsVar <> "[uint64(" <> keyVar <> ")>>6] & (uint64(1) << (uint64(" <> keyVar <> ") & 63))) != 0") ]
      [ rawGo ("_, " <> skipVar <> " = " <> fv.overVar <> "[" <> keyVar <> "]") ]
  ]

emitDenseOrSlowLookup :: FlagVars -> String -> String -> Array GoExpr
emitDenseOrSlowLookup fv keyVar luVar =
  [ GoIfElse (rawGo (fv.denseVar <> " != nil"))
      [ GoIfElse (rawGo ("_di := uint64(" <> keyVar <> " - " <> fv.denseBaseVar <> "); _di < uint64(len(" <> fv.denseVar <> "))"))
          [ GoMutate luVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo (fv.denseVar <> "[_di]"), rawGo "true" ]) ]
          []
      ]
      [ rawGo ("_v, _ok := gopurs_runtime.OrdMapLookupInt(" <> keyVar <> ", " <> fv.baseVar <> ")")
      , GoMutate luVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
      ]
  ]

-- Fast path when else branch is empty: already-marked keys skip luVar zero-init,
-- map lookup, and the outer `if luVar.V1 && ...` test completely.
emitFlagGuardedLookup :: FlagVars -> String -> String -> GoExpr -> String -> Array GoExpr -> Array GoExpr
emitFlagGuardedLookup fv keyVar skipVar keyExpr luVar guardedBody =
  emitFlagSkipCheck fv keyVar skipVar keyExpr
    <> [ GoIfElse (rawGo ("!" <> skipVar))
           ([ rawGo ("var " <> luVar <> " struct{V0 gopurs_runtime.Value; V1 bool}") ]
             <> emitDenseOrSlowLookup fv keyVar luVar
             <> guardedBody)
           []
       ]

emitFlagLookup :: FlagVars -> String -> String -> GoExpr -> String -> Array GoExpr
emitFlagLookup fv keyVar skipVar keyExpr luVar =
  emitFlagSkipCheck fv keyVar skipVar keyExpr
    <> [ rawGo ("var " <> luVar <> " struct{V0 gopurs_runtime.Value; V1 bool}")
       , GoIfElse (rawGo ("!" <> skipVar))
           (emitDenseOrSlowLookup fv keyVar luVar)
           []
       ]

emitFlagMark :: String -> String -> String -> Array GoExpr
emitFlagMark bitsVar overVar keyVar =
  [ GoIfElse (rawGo ("uint64(" <> keyVar <> ") < 2048"))
      [ rawGo (bitsVar <> "[uint64(" <> keyVar <> ")>>6] |= uint64(1) << (uint64(" <> keyVar <> ") & 63)") ]
      [ GoIfElse (rawGo (overVar <> " == nil"))
          [ rawGo (overVar <> " = make(map[int64]struct{})") ]
          []
      , rawGo (overVar <> "[" <> keyVar <> "] = struct{}{}")
      ]
  ]

collectBridgeStmts :: String -> Int -> Array GoExpr -> { stmts :: Array GoExpr, nextIdx :: Int }
collectBridgeStmts _ = go []
  where
  go acc i arr = case Array.index arr i of
    Just s@(GoMutate "_" (GoVar _)) ->
      go (Array.snoc acc s) (i + 1) arr
    Just s@(GoRaw { text })
      | String.indexOf (Pattern "_ = ") (String.trim text) == Just 0
          || (String.indexOf (Pattern "var ") text == Just 0 && not (String.contains (Pattern "=") text)) ->
        go (Array.snoc acc s) (i + 1) arr
    _ -> { stmts: acc, nextIdx: i }

type GuardedIfInfo =
  { cond :: GoExpr
  , thenStmts :: Array GoExpr
  , elseStmts :: Array GoExpr
  , braced :: Boolean
  , blockWrapped :: Boolean
  , afterIdx :: Int
  }

extractGuardedIf :: Int -> Array GoExpr -> Maybe GuardedIfInfo
extractGuardedIf idx arr = case Array.index arr idx of
  Just (GoRaw rOpen) | rOpen.text == "{" ->
    case Array.index arr (idx + 1), Array.index arr (idx + 2) of
      Just (GoIfElse cond thenStmts []), Just (GoRaw rClose) | rClose.text == "}" ->
        Just { cond, thenStmts, elseStmts: [], braced: true, blockWrapped: false, afterIdx: idx + 3 }
      _, _ -> Nothing
  Just (GoBlock [ GoIfElse cond thenStmts [] ]) ->
    Just { cond, thenStmts, elseStmts: [], braced: false, blockWrapped: true, afterIdx: idx + 1 }
  Just (GoIfElse cond thenStmts elseStmts) ->
    Just { cond, thenStmts, elseStmts, braced: false, blockWrapped: false, afterIdx: idx + 1 }
  _ -> Nothing

wrapGuardedIf :: GuardedIfInfo -> Array GoExpr -> Array GoExpr -> Array GoExpr
wrapGuardedIf info thenStmts elseStmts
  | info.braced = [ rawGo "{", GoIfElse info.cond thenStmts [], rawGo "}" ]
  | info.blockWrapped = [ GoBlock [ GoIfElse info.cond thenStmts [] ] ]
  | otherwise = [ GoIfElse info.cond thenStmts elseStmts ]

type MatchedFlagGuard =
  { flagIdx :: Int
  , payloadIdx :: Int
  , initialPayloadAliases :: Set String
  , innerThen :: Array GoExpr
  , rebuildThen :: Array GoExpr -> Array GoExpr
  }

matchFlagGuardShape :: String -> GoExpr -> Array GoExpr -> Boolean -> Maybe MatchedFlagGuard
matchFlagGuardShape luVar cond thenStmts outerElseEmpty = case cond of
  -- Form A: combined `if (lu.V1) && (!flag(lu.V0)) { thenStmts }`
  GoBinOp "&&" lhs rhs | isJustCheck luVar lhs -> do
    flagIdx <- matchFlagFalseCheck luVar [] rhs
    let payloadIdx = 1 - flagIdx
    Just
      { flagIdx
      , payloadIdx
      , initialPayloadAliases: Set.empty
      , innerThen: thenStmts
      , rebuildThen: identity
      }
  -- Form B: nested `if lu.V1 { [optional pure flag/payload binds]; if !flag { innerThen } }`
  -- Only sound when both outer and inner have no else/fallthrough code that distinguishes
  -- `Nothing` from `Just (Tuple true _)`.
  _ | outerElseEmpty && isJustCheck luVar cond ->
    matchNestedFlagIf luVar thenStmts
  _ -> Nothing

matchNestedFlagIf :: String -> Array GoExpr -> Maybe MatchedFlagGuard
matchNestedFlagIf luVar stmts = go 0 [] [] []
  where
  go i prefix visAliases payloadBinds = case Array.index stmts i of
    Nothing -> Nothing
    Just s -> case s of
      GoAssign v rhs ->
        case matchBoolOfTupleField luVar rhs of
          Just idx -> go (i + 1) (Array.snoc prefix s) (Array.snoc visAliases (Tuple v idx)) (Array.snoc payloadBinds (Tuple v idx))
          Nothing -> Nothing
      GoMutate "_" (GoVar _) ->
        go (i + 1) (Array.snoc prefix s) visAliases payloadBinds
      GoRaw { text }
        | String.indexOf (Pattern "_ = ") (String.trim text) == Just 0
            || (String.indexOf (Pattern "var ") text == Just 0 && not (String.contains (Pattern "=") text)) ->
          go (i + 1) (Array.snoc prefix s) visAliases payloadBinds
      _ -> do
        inner <- extractGuardedIf i stmts
        if inner.afterIdx /= Array.length stmts || not (Array.null inner.elseStmts) then
          Nothing
        else pure unit
        flagIdx <- matchFlagFalseCheck luVar visAliases inner.cond
        let payloadIdx = 1 - flagIdx
        let initAliases = Set.fromFoldable (Array.mapMaybe (\(Tuple v idx) -> if idx == payloadIdx then Just v else Nothing) payloadBinds)
        Just
          { flagIdx
          , payloadIdx
          , initialPayloadAliases: initAliases
          , innerThen: inner.thenStmts
          , rebuildThen: \xs -> prefix <> wrapGuardedIf inner xs []
          }

isJustCheck :: String -> GoExpr -> Boolean
isJustCheck luVar = case _ of
  GoRaw { text } -> String.trim text == luVar <> ".V1"
  GoSelector (GoVar v) "V1" -> v == luVar
  _ -> false

isTupleSym :: { owner :: String, name :: String } -> Boolean
isTupleSym sym = sym.name == "Constructor_Data_Tuple_Tuple"

matchTupleField :: String -> GoExpr -> Maybe Int
matchTupleField luVar = case _ of
  GoConstructorAccess (GoSelector (GoVar v) "V0") sym _ idx _
    | v == luVar && isTupleSym sym && (idx == 0 || idx == 1) -> Just idx
  GoSelector (GoSelector (GoVar v) "V0") "V0" | v == luVar -> Just 0
  GoSelector (GoSelector (GoVar v) "V0") "V1" | v == luVar -> Just 1
  _ -> Nothing

matchBoolOfTupleField :: String -> GoExpr -> Maybe Int
matchBoolOfTupleField luVar = case _ of
  GoBinOp "!=" (GoSelector inner "IntVal") (GoInt 0) -> matchTupleField luVar inner
  other -> matchTupleField luVar other

matchFlagFalseCheck :: String -> Array (Tuple String Int) -> GoExpr -> Maybe Int
matchFlagFalseCheck luVar visAliases = case _ of
  GoBinOp "!=" inner (GoRaw { text }) | String.trim text == "true" -> matchBoolOrAlias inner
  GoBinOp "==" inner (GoRaw { text }) | String.trim text == "false" -> matchBoolOrAlias inner
  GoPrefixOp "!" inner -> matchBoolOrAlias inner
  _ -> Nothing
  where
  matchBoolOrAlias e = case matchBoolOfTupleField luVar e of
    Just idx -> Just idx
    Nothing -> case e of
      GoVar v -> map (\(Tuple _ idx) -> idx) (Array.find (\(Tuple n _) -> n == v) visAliases)
      _ -> Nothing

isConstTrueExpr :: GoExpr -> Boolean
isConstTrueExpr = case _ of
  GoRaw { text } -> String.trim text == "true"
  GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ GoRaw { text } ] -> String.trim text == "true"
  _ -> false

isMonotoneFlagTrueTuple :: String -> Int -> Int -> Set String -> GoExpr -> Boolean
isMonotoneFlagTrueTuple luVar flagIdx payloadIdx payloadAliases expr =
  let
    unwrapped = case expr of
      GoBoxStructPointer _ inner -> inner
      other -> other
    checkFields f0 f1 =
      let
        flagExpr = if flagIdx == 0 then f0 else f1
        payloadExpr = if payloadIdx == 0 then f0 else f1
        payloadOk =
          matchTupleField luVar payloadExpr == Just payloadIdx
            || case payloadExpr of
              GoVar v -> Set.member v payloadAliases
              _ -> false
      in
        isConstTrueExpr flagExpr && payloadOk
  in
    case unwrapped of
      GoConstructor _ sym _ [ f0, f1 ] | isTupleSym sym -> checkFields f0 f1
      GoStructValue "Data.Tuple.Tuple" _ [ f0, f1 ] -> checkFields f0 f1
      _ -> false

isPureKeyExpr :: GoExpr -> Boolean
isPureKeyExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoSelector e _ -> isPureKeyExpr e
  GoConstructorAccess e _ _ _ _ -> isPureKeyExpr e
  GoRecordAccess e _ -> isPureKeyExpr e
  GoStructAccess e _ -> isPureKeyExpr e
  GoRecordFieldAccess e _ -> isPureKeyExpr e
  GoRecordAccessStatic e _ _ -> isPureKeyExpr e
  GoBinOp _ l r -> isPureKeyExpr l && isPureKeyExpr r
  GoPrefixOp _ e -> isPureKeyExpr e
  GoIndex a i -> isPureKeyExpr a && isPureKeyExpr i
  _ -> false

exprVarSet :: GoExpr -> Set String
exprVarSet = go
  where
  go = case _ of
    GoVar v -> Set.singleton v
    GoSelector e _ -> go e
    GoConstructorAccess e _ _ _ _ -> go e
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> Set.union (go l) (go r)
    GoPrefixOp _ e -> go e
    GoIndex a i -> Set.union (go a) (go i)
    _ -> Set.empty

stmtsMutateAnyOf :: Set String -> Array GoExpr -> Boolean
stmtsMutateAnyOf vars = Array.any go
  where
  varArr = Array.fromFoldable vars
  go = case _ of
    GoAssign dst rhs -> Set.member dst vars || go rhs
    GoMutate dst rhs ->
      (dst /= "_" && Array.any (\v -> containsIdent v dst) varArr) || go rhs
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    GoCall fn args -> go fn || Array.any go args
    GoRaw { text } ->
      let trimmed = String.trim text
      in String.indexOf (Pattern "//") trimmed /= Just 0
        && String.contains (Pattern "=") trimmed
        && String.indexOf (Pattern "_ = ") trimmed /= Just 0
        && Array.any (\v -> containsIdent v trimmed) varArr
    _ -> false

stmtsMentionIdent :: String -> Array GoExpr -> Boolean
stmtsMentionIdent name = Array.any (mentionsTracked (Set.singleton name))

exprHasMapOp :: Carriers -> GoExpr -> Boolean
exprHasMapOp c = go
  where
  isRead e = case matchReadOp c e of
    Just _ -> true
    Nothing -> false
  many xs = Array.any go xs
  go e = isMutOpExpr c e || isRead e || case e of
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock inner -> many inner
    GoReturn x -> go x
    GoAssign _ x -> go x
    GoMutate _ x -> go x
    GoRecordDict _ props -> Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateDict obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateStatic obj _ u1 u2 -> go obj || Array.any (\(Tuple _ v) -> go v) u1 || Array.any (\(Tuple _ v) -> go v) u2
    GoRecordUpdateNative _ obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoIIFE _ val b -> go val || go b
    GoLetRec binds b -> Array.any (\(Tuple _ v) -> go v) binds || go b
    GoRecordAccess obj _ -> go obj
    GoStructAccess obj _ -> go obj
    GoRecordFieldAccess obj _ -> go obj
    GoRecordAccessStatic obj _ _ -> go obj
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess obj _ _ _ _ -> go obj
    GoBranch bs def -> Array.any (\(Tuple a b) -> go a || go b) bs || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ x -> go x
    GoTypeAssertion x _ -> go x
    GoIndex a i -> go a || go i
    GoBoxStructPointer _ x -> go x
    GoBoxIntArray x -> go x
    GoUnboxIntArray x -> go x
    GoFreshFilterArray x -> go x
    GoFor _ inner -> many inner
    GoForRange _ inner -> many inner
    GoIfElse cond y n -> go cond || many y || many n
    GoFuncBlock _ inner _ -> many inner
    GoFuncLit _ inner ret _ -> many inner || go ret
    GoStructValue _ _ args -> many args
    _ -> false

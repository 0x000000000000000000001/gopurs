module Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis
  ( collectCandidateSlots
  , collectFnMap
  , computeMutatesFixpoint
  , computeReadOnlySlots
  , greatestFixpoint
  , verifyStmtSeq
  , module RecognizersExport
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.Walk (containsIdent, normField)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis.Recognizers
  ( BranchArm
  , checkPureExpr
  , extractAtom
  , extractRawLoopIterBinding
  , extractSwitchGroup
  , extractVarDeclLhs
  , matchMutatorMapIIFE
  , ordMapMutatorMapArgIdx
  )
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis.Recognizers
  ( exprMentionsAny
  , extractBranchGroup
  , isRuntimeFailExpr
  ) as RecognizersExport
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types
  ( AnalysisCtx
  , FnInfo
  , LinAtom(..)
  , LinState
  , Slot(..)
  , SlotKey
  , appendAtomPath
  , atomOverlapsAny
  , atomPath
  , atomVar
  , bindLive
  , calleeName
  , candidateSlotsForType
  , clearVar
  , isPrefixOf
  , isVarTracked
  , joinStates
  , killLive
  , pathsOverlap
  , refName
  , slotAtom
  , trackedVars
  , typeHasSlot
  )
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

collectFnMap :: Array GoDecl -> Map String FnInfo
collectFnMap = foldl
  (\acc decl -> case decl of
    GoFunctionDecl fn ->
      Map.insert fn.name.name { params: fn.params, result: fn.result, body: fn.body } acc
    _ -> acc)
  Map.empty

collectCandidateSlots :: Map String FnInfo -> Set SlotKey
collectCandidateSlots fnMap =
  foldl
    (\acc (Tuple fnName fn) ->
      if String.indexOf (Pattern "Get_") fnName == Just 0 then acc
      else
        foldl
          (\acc2 (Tuple idx (Tuple _ pTy)) ->
            let
              slots = Array.filter (\s -> typeHasSlot s fn.result) (candidateSlotsForType pTy)
            in foldl (\acc3 s -> Set.insert { fnName, paramIdx: idx, slot: s } acc3) acc2 slots)
          acc
          (Array.mapWithIndex Tuple fn.params))
    Set.empty
    (Map.toUnfoldable fnMap :: Array (Tuple String FnInfo))

-- Greatest fixpoint of module function parameter slots that are ONLY read
-- (via read-only OrdMap ops, unrelated field reads, or calls to other proven
-- read-only functions) and never mutated, stored, aliased, or returned.
computeReadOnlySlots :: Map String FnInfo -> Set SlotKey
computeReadOnlySlots fnMap =
  let
    initial = foldl
      (\acc (Tuple fnName fn) ->
        if String.indexOf (Pattern "Get_") fnName == Just 0 then acc
        else
          foldl
            (\acc2 (Tuple idx (Tuple _ pTy)) ->
              foldl (\acc3 s -> Set.insert { fnName, paramIdx: idx, slot: s } acc3) acc2 (candidateSlotsForType pTy))
            acc
            (Array.mapWithIndex Tuple fn.params))
      Set.empty
      (Map.toUnfoldable fnMap :: Array (Tuple String FnInfo))
    go current =
      let next = Set.filter (verifyReadOnlyFnSlot current fnMap) current
      in if Set.size next == Set.size current then current else go next
  in
    go initial

verifyReadOnlyFnSlot :: Set SlotKey -> Map String FnInfo -> SlotKey -> Boolean
verifyReadOnlyFnSlot readOnlySlots fnMap key = case Map.lookup key.fnName fnMap of
  Nothing -> false
  Just fn -> case Array.index fn.params key.paramIdx of
    Nothing -> false
    Just (Tuple pName _) ->
      let
        st =
          { live: Set.singleton (slotAtom pName key.slot)
          , dead: Set.empty
          , mutated: false
          , terminated: false
          }
        stmts = case fn.body of
          GoBlock ss -> ss
          other -> [ other ]
        checkStmt = case _ of
          GoBlock ss -> Array.all checkStmt ss
          GoIfElse c y n -> checkPureExpr readOnlySlots st c && Array.all checkStmt y && Array.all checkStmt n
          GoAssign lhs rhs -> lhs /= pName && checkPureExpr readOnlySlots st rhs
          GoMutate "_" rhs -> checkPureExpr readOnlySlots st rhs
          GoMutate lhs rhs -> not (containsIdent pName lhs) && checkPureExpr readOnlySlots st rhs
          GoReturn e -> RecognizersExport.isRuntimeFailExpr e || checkPureExpr readOnlySlots st e
          GoFor _ ss -> Array.all checkStmt ss
          GoForRange hdr ss -> not (containsIdent pName hdr) && Array.all checkStmt ss
          GoRaw r ->
            let t = String.trim r.text
            in t == "" || t == "{" || t == "}" || t == "} }"
              || t == ("_ = " <> pName)
              || String.indexOf (Pattern "end_branch_") t == Just 0
              || String.indexOf (Pattern "goto ") t == Just 0
              || not (containsIdent pName t)
          other -> checkPureExpr readOnlySlots st other
      in
        Array.all checkStmt stmts

greatestFixpoint :: Set SlotKey -> Map String FnInfo -> Set SlotKey -> Set SlotKey
greatestFixpoint readOnlySlots fnMap = go
  where
  go current =
    let next = Set.filter (verifyFnSlot readOnlySlots current Map.empty fnMap) current
    in
      if Set.size next == Set.size current then current
      else go next

verifyFnSlot :: Set SlotKey -> Set SlotKey -> Map SlotKey Boolean -> Map String FnInfo -> SlotKey -> Boolean
verifyFnSlot readOnlySlots allowed mutatesMap fnMap key =
  isJust (analyzeFnSlot readOnlySlots allowed mutatesMap fnMap key)

analyzeFnSlot :: Set SlotKey -> Set SlotKey -> Map SlotKey Boolean -> Map String FnInfo -> SlotKey -> Maybe Boolean
analyzeFnSlot readOnlySlots allowed mutatesMap fnMap key = do
  fn <- Map.lookup key.fnName fnMap
  Tuple pName _ <- Array.index fn.params key.paramIdx
  let
    stmts = case fn.body of
      GoBlock ss -> ss
      other -> [ other ]
    mbTopFor = do
      forIdx <- Array.findIndex (\s -> case s of
        GoFor _ _ -> true
        _ -> false) stmts
      Tuple lbl loopBody <- case Array.index stmts forIdx of
        Just (GoFor l b) | SlabLoops.hasContinue l b -> Just (Tuple l b)
        _ -> Nothing
      let
        prefix = Array.take forIdx stmts
        suffix = Array.drop (forIdx + 1) stmts
      if Array.null suffix && not (Array.any (RecognizersExport.exprMentionsAny (Set.singleton pName)) prefix) then
        Just { lbl, loopBody }
      else Nothing
  case mbTopFor of
    Just { lbl, loopBody } ->
      let
        cfg = { label: lbl, loopVar: pName, slot: key.slot, doneLabel: Nothing, resVar: Nothing, returnsSlot: true }
        ctx = { allowed, readOnlySlots, mutatesMap, slot: key.slot, loopCfg: Just cfg }
        initSt =
          { live: Set.singleton (slotAtom pName key.slot)
          , dead: Set.empty
          , mutated: false
          , terminated: false
          }
      in do
        finalSt <- verifyStmtSeq ctx initSt loopBody
        if finalSt.terminated then Just finalSt.mutated else Nothing
    Nothing ->
      let
        initSt =
          { live: Set.singleton (slotAtom pName key.slot)
          , dead: Set.empty
          , mutated: false
          , terminated: false
          }
        ctx = { allowed, readOnlySlots, mutatesMap, slot: key.slot, loopCfg: Nothing }
      in do
        finalSt <- verifyStmtSeq ctx initSt stmts
        if finalSt.terminated then Just finalSt.mutated else Nothing

computeMutatesFixpoint :: Set SlotKey -> Map String FnInfo -> Set SlotKey -> Map SlotKey Boolean
computeMutatesFixpoint readOnlySlots fnMap allowed = go (Map.fromFoldable (map (\k -> Tuple k false) (Array.fromFoldable allowed)))
  where
  go current =
    let
      step acc key =
        let
          prev = fromMaybe false (Map.lookup key current)
          now = prev || fromMaybe false (analyzeFnSlot readOnlySlots allowed current fnMap key)
        in Map.insert key now acc
      next = foldl step Map.empty (Array.fromFoldable allowed)
    in
      if next == current then current
      else go next

-- Check whether an expression produces a bare OrdMap `TypeValue` linearly.
evalOwnedMapExpr :: AnalysisCtx -> LinState -> GoExpr -> Maybe { st :: LinState, producesOwned :: Boolean }
evalOwnedMapExpr ctx st expr = case extractAtom expr of
  Just atom
    | Set.member atom st.live -> Just { st, producesOwned: true }
    | atomOverlapsAny atom st.dead -> Nothing
  _ -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoCall (GoRef ref) [], fnArg, mapArg ]
      | refName ref == "Get_Data_Map_Internal_mapImpl"
      , not (RecognizersExport.exprMentionsAny (trackedVars st) fnArg) -> do
          rMap <- evalOwnedMapExpr ctx st mapArg
          if not rMap.producesOwned then Nothing
          else Just { st: killLive true rMap.st, producesOwned: true }
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
      | Just mapIdx <- ordMapMutatorMapArgIdx fnName (Array.length args) -> do
          -- Go evaluates args left-to-right: args before mapIdx read `st`;
          -- args after mapIdx (e.g. tuple extractor func) must not touch tracked vars at all.
          mapArg <- Array.index args mapIdx
          let
            beforeOk = Array.all
              (\(Tuple i a) -> if i < mapIdx then checkPureExpr ctx.readOnlySlots st a else true)
              (Array.mapWithIndex Tuple args)
            tVars = trackedVars st
            afterOk = Array.all
              (\(Tuple i a) -> if i > mapIdx then not (RecognizersExport.exprMentionsAny tVars a) else true)
              (Array.mapWithIndex Tuple args)
          if not (beforeOk && afterOk) then Nothing
          else do
            rMap <- evalOwnedMapExpr ctx st mapArg
            if not rMap.producesOwned then Nothing
            else Just { st: killLive true rMap.st, producesOwned: true }
    GoCall fnExpr args
      | Just callee <- calleeName fnExpr ->
          let
            tVars = trackedVars st
            tryParamIdx (Tuple pIdx mapArg) =
              if not (Set.member { fnName: callee, paramIdx: pIdx, slot: BareSlot } ctx.allowed) then Nothing
              else
                let
                  beforeOk = Array.all (\(Tuple i a) -> if i < pIdx then checkPureExpr ctx.readOnlySlots st a else true) (Array.mapWithIndex Tuple args)
                  afterOk = Array.all (\(Tuple i a) -> if i > pIdx then not (RecognizersExport.exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
                in
                  if not (beforeOk && afterOk) then Nothing
                  else do
                    rMap <- evalOwnedMapExpr ctx st mapArg
                    if not rMap.producesOwned then Nothing
                    else
                      let
                        key = { fnName: callee, paramIdx: pIdx, slot: BareSlot }
                        didMut = fromMaybe false (Map.lookup key ctx.mutatesMap)
                      in Just { st: killLive didMut rMap.st, producesOwned: true }
          in case Array.findMap tryParamIdx (Array.mapWithIndex Tuple args) of
            Just res -> Just res
            Nothing ->
              -- Fresh map expression (e.g. `Get_Data_Map_Internal_empty()`) that doesn't touch tracked vars
              if checkPureExpr ctx.readOnlySlots st expr then
                Just { st: killLive false st, producesOwned: false }
              else Nothing
    GoCall (GoFuncBlock fnParams fnBody TypeValue) args
      | Array.length fnParams == Array.length args
      , Just mIdx <- matchMutatorMapIIFE (trackedVars st) fnParams fnBody -> do
          mapArg <- Array.index args mIdx
          let
            tVars = trackedVars st
            beforeOk = Array.all (\(Tuple i a) -> if i < mIdx then checkPureExpr ctx.readOnlySlots st a else true) (Array.mapWithIndex Tuple args)
            afterOk = Array.all (\(Tuple i a) -> if i > mIdx then not (RecognizersExport.exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
          if not (beforeOk && afterOk) then Nothing
          else do
            rMap <- evalOwnedMapExpr ctx st mapArg
            if not rMap.producesOwned then Nothing
            else Just { st: killLive true rMap.st, producesOwned: true }
    -- Immediate nested Foldl/Foldr IIFE returning bare TypeValue
    GoCall (GoFuncLit [] bodyStmts (GoVar retVar) TypeValue) [] ->
      evalNestedFoldIIFE ctx BareSlot st bodyStmts retVar
    _ ->
      if checkPureExpr ctx.readOnlySlots st expr then
        Just { st: killLive false st, producesOwned: false }
      else Nothing

-- Check whether copying `base` while overwriting `overwrittenField` touches any
-- live or dead tracked atom outside `base.<overwrittenField>`.
baseOverlapsOutside :: Set SlotKey -> GoExpr -> String -> LinState -> Boolean
baseOverlapsOutside readOnlySlots base overwrittenField st = case extractAtom base of
  Just baseAtom ->
    let
      v = atomVar baseAtom
      bp = atomPath baseAtom
      excluded = Array.snoc bp overwrittenField
      badAtom a =
        atomVar a == v
          && pathsOverlap (atomPath a) bp
          && not (isPrefixOf excluded (atomPath a))
    in
      Array.any badAtom (Array.fromFoldable st.live)
        || Array.any badAtom (Array.fromFoldable st.dead)
  Nothing -> not (checkPureExpr readOnlySlots st base)

-- Check whether an expression produces a value carrying `slot` linearly.
evalOwnedSlotExpr :: AnalysisCtx -> Slot -> LinState -> GoExpr -> Maybe { st :: LinState, producesOwned :: Boolean }
evalOwnedSlotExpr ctx BareSlot st expr = evalOwnedMapExpr ctx st expr
evalOwnedSlotExpr ctx (FieldPath path) st expr = case Array.uncons path of
  Nothing -> evalOwnedMapExpr ctx st expr
  Just { head: f, tail: rest } ->
    let
      subSlot = if Array.null rest then BareSlot else FieldPath rest
    in case extractAtom expr of
      Just atom ->
        let fullAtom = appendAtomPath atom path
        in
          if Set.member fullAtom st.live && not (atomOverlapsAny fullAtom st.dead) then
            Just { st, producesOwned: true }
          else Nothing
      Nothing -> case expr of
        GoRecordUpdateNative _ base updates ->
          let
            mbIdx = Array.findIndex (\(Tuple k _) -> normField k == f) updates
          in case mbIdx of
            Just fIdx -> do
              Tuple _ rhs <- Array.index updates fIdx
              if baseOverlapsOutside ctx.readOnlySlots base f st then Nothing
              else
                let
                  beforeOk = Array.all
                    (\(Tuple i (Tuple _ u)) -> if i < fIdx then checkPureExpr ctx.readOnlySlots st u else true)
                    (Array.mapWithIndex Tuple updates)
                in
                  if not beforeOk then Nothing
                  else do
                    rField <- evalOwnedSlotExpr ctx subSlot st rhs
                    let
                      afterOk = Array.all
                        (\(Tuple i (Tuple _ u)) -> if i > fIdx then checkPureExpr ctx.readOnlySlots rField.st u else true)
                        (Array.mapWithIndex Tuple updates)
                    if not afterOk then Nothing
                    else Just rField
            Nothing -> do
              -- Unrelated fields updated; field `f` copied unchanged from live `base`!
              rBase <- evalOwnedSlotExpr ctx (FieldPath path) st base
              if not rBase.producesOwned || not (Array.all (checkPureExpr ctx.readOnlySlots rBase.st <<< snd) updates) then Nothing
              else Just { st: rBase.st, producesOwned: true }
        GoRecordDict _ props ->
          let
            mbIdx = Array.findIndex (\(Tuple k _) -> normField k == f) props
          in case mbIdx of
            Just fIdx -> do
              Tuple _ rhs <- Array.index props fIdx
              let
                beforeOk = Array.all
                  (\(Tuple i (Tuple _ p)) -> if i < fIdx then checkPureExpr ctx.readOnlySlots st p else true)
                  (Array.mapWithIndex Tuple props)
              if not beforeOk then Nothing
              else do
                rField <- evalOwnedSlotExpr ctx subSlot st rhs
                let
                  afterOk = Array.all
                    (\(Tuple i (Tuple _ p)) -> if i > fIdx then checkPureExpr ctx.readOnlySlots rField.st p else true)
                    (Array.mapWithIndex Tuple props)
                if not afterOk then Nothing
                else Just rField
            Nothing -> Nothing
        GoCall fnExpr args
          | Just callee <- calleeName fnExpr ->
              let
                tVars = trackedVars st
                tryParamIdx (Tuple pIdx slotArg) =
                  if not (Set.member { fnName: callee, paramIdx: pIdx, slot: FieldPath path } ctx.allowed) then Nothing
                  else
                    let
                      beforeOk = Array.all (\(Tuple i a) -> if i < pIdx then checkPureExpr ctx.readOnlySlots st a else true) (Array.mapWithIndex Tuple args)
                      afterOk = Array.all (\(Tuple i a) -> if i > pIdx then not (RecognizersExport.exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
                    in
                      if not (beforeOk && afterOk) then Nothing
                      else do
                        rArg <- evalOwnedSlotExpr ctx (FieldPath path) st slotArg
                        if not rArg.producesOwned then Nothing
                        else
                          let
                            key = { fnName: callee, paramIdx: pIdx, slot: FieldPath path }
                            didMut = fromMaybe false (Map.lookup key ctx.mutatesMap)
                          in Just { st: killLive didMut rArg.st, producesOwned: true }
              in Array.findMap tryParamIdx (Array.mapWithIndex Tuple args)
        -- Immediate nested Foldl/Foldr IIFE returning a record containing `FieldPath path`
        GoCall (GoFuncLit [] bodyStmts (GoVar retVar) (TypeRecord _)) [] ->
          evalNestedFoldIIFE ctx (FieldPath path) st bodyStmts retVar
        _ -> Nothing

-- Trace a nested inline FoldlArray/FoldrArray IIFE inside a GoFor or FoldlArray
-- (e.g., `GraphWordLadderBfs.bfs` where an outer GoFor threads `dists_4` into
-- two nested `for _, v := range` IIFEs returning `{ P_dists, P_next }`).
evalNestedFoldIIFE :: AnalysisCtx -> Slot -> LinState -> Array GoExpr -> String -> Maybe { st :: LinState, producesOwned :: Boolean }
evalNestedFoldIIFE ctx innerSlot st bodyStmts retVar = do
  let
    mbLoopIdx = Array.findIndex (\s -> case s of
      GoForRange _ _ -> true
      _ -> false) bodyStmts
  loopIdx <- mbLoopIdx
  let
    prefix = Array.take loopIdx bodyStmts
    suffix = Array.drop (loopIdx + 1) bodyStmts
  loopBody <- case Array.index bodyStmts loopIdx of
    Just (GoForRange hdr body) | not (Array.any (\v -> containsIdent v hdr) (Array.fromFoldable (trackedVars st))) -> Just body
    _ -> Nothing
  -- Suffix after GoForRange must be empty (or pure) and not touch tracked vars except returning retVar
  let innerCtx = ctx { slot = innerSlot, loopCfg = Nothing }
  stPre <- verifyStmtSeq innerCtx st prefix
  if stPre.terminated || not (Set.member (slotAtom retVar innerSlot) stPre.live) then Nothing
  else do
    -- Verify the loop body preserves `slotAtom retVar innerSlot` linearly across iterations!
    -- Start the iteration with ONLY `slotAtom retVar innerSlot` live, and all outer live atoms moved to dead
    -- (so the loop body cannot keep reading an outer alias across iterations after mutating!).
    let
      outerOnlyLive = Set.delete (slotAtom retVar innerSlot) stPre.live
      iterInit =
        { live: Set.singleton (slotAtom retVar innerSlot)
        , dead: Set.union stPre.dead outerOnlyLive
        , mutated: false
        , terminated: false
        }
    iterEnd <- verifyStmtSeq innerCtx iterInit loopBody
    if iterEnd.terminated || not (Set.member (slotAtom retVar innerSlot) iterEnd.live) then Nothing
    else do
      -- Verify suffix (if any)
      let
        postLoop =
          { live: Set.singleton (slotAtom retVar innerSlot)
          , dead: Set.union stPre.dead outerOnlyLive
          , mutated: stPre.mutated || iterEnd.mutated
          , terminated: false
          }
      stPost <- verifyStmtSeq innerCtx postLoop suffix
      if stPost.terminated || not (Set.member (slotAtom retVar innerSlot) stPost.live) then Nothing
      else
        -- Return produces owned token; kill outer aliases if prefix or loop mutated
        let finalSt = if stPre.mutated || iterEnd.mutated then killLive true postLoop else postLoop
        in Just { st: finalSt, producesOwned: true }

verifyStmtSeq :: AnalysisCtx -> LinState -> Array GoExpr -> Maybe LinState
verifyStmtSeq ctx = go 0
  where
  go idx st arr
    | st.terminated || idx >= Array.length arr = Just st
    | otherwise = case Array.index arr idx of
        Nothing -> Just st
        Just stmt ->
          case extractSwitchGroup idx arr of
            Just { scrutinee, arms, defBody, nextIdx } ->
              if isVarTracked scrutinee st then Nothing
              else do
                st' <- verifySwitchArms ctx st arms defBody
                go nextIdx st' arr
            Nothing -> case RecognizersExport.extractBranchGroup idx arr of
              Just { arms, nextIdx } -> do
                st' <- verifyBranchArms ctx st arms
                go nextIdx st' arr
              Nothing -> do
                st' <- verifyStmt ctx st stmt
                go (idx + 1) st' arr

verifyStmt :: AnalysisCtx -> LinState -> GoExpr -> Maybe LinState
verifyStmt ctx st = case _ of
  GoBlock ss -> verifyStmtSeq ctx st ss

  GoIfElse cond yes no ->
    if not (checkPureExpr ctx.readOnlySlots st cond) then Nothing
    else do
      sy <- verifyStmtSeq ctx st yes
      sn <- verifyStmtSeq ctx st no
      joinStates [ sy, sn ]

  GoAssign lhs rhs -> verifyBinding ctx st lhs rhs

  GoMutate "_" _ -> Just st

  GoMutate lhs rhs ->
    case extractVarDeclLhs lhs of
      Just varName -> verifyBinding ctx st varName rhs
      Nothing ->
        -- Check `var.P_field = rhs` or `var = rhs`
        if String.contains (Pattern ".") lhs || String.contains (Pattern "[") lhs then
          if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable (trackedVars st)) then Nothing
          else if checkPureExpr ctx.readOnlySlots st rhs then Just st
          else Nothing
        else verifyBinding ctx st lhs rhs

  GoReturn expr ->
    if RecognizersExport.isRuntimeFailExpr expr then Just (st { terminated = true })
    else case ctx.loopCfg of
      Just cfg | not cfg.returnsSlot ->
        if checkPureExpr ctx.readOnlySlots st expr then Just (st { terminated = true })
        else Nothing
      Just _ -> do
        r <- evalOwnedSlotExpr ctx ctx.slot st expr
        Just (r.st { terminated = true })
      Nothing -> do
        r <- evalOwnedSlotExpr ctx ctx.slot st expr
        if r.producesOwned then Just (r.st { terminated = true })
        else Nothing

  GoContinue lbl ->
    case ctx.loopCfg of
      Just cfg | cfg.label == lbl ->
        if Set.member (slotAtom cfg.loopVar cfg.slot) st.live then
          Just (st { terminated = true })
        else Nothing
      _ -> Nothing

  GoRaw r ->
    let t = String.trim r.text
    in
      if t == "" || t == "{" || t == "}" || t == "} }"
        || String.indexOf (Pattern "_ = ") t == Just 0
        || String.indexOf (Pattern "end_branch_") t == Just 0
      then Just st
      else if String.indexOf (Pattern "goto ") t == Just 0 then
        let target = String.drop 5 t
        in case ctx.loopCfg of
          Just cfg | cfg.doneLabel == Just target ->
            case cfg.resVar of
              Just rv ->
                if cfg.returnsSlot then
                  if Set.member (slotAtom rv cfg.slot) st.live then Just (st { terminated = true })
                  else Nothing
                else
                  if not (isVarTracked rv st) then Just (st { terminated = true })
                  else Nothing
              Nothing -> Just (st { terminated = true })
          _ -> Just (st { terminated = true })
      else if String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t) then
        -- Uninitialized local declaration (`var __t13 struct{ ... }`)
        Just st
      else case extractRawLoopIterBinding t of
        Just (Tuple lhsName srcLoop) ->
          verifyBinding ctx st lhsName (GoVar srcLoop)
        Nothing ->
          if Array.any (\v -> containsIdent v r.text) (Array.fromFoldable (trackedVars st)) then
            Nothing
          else Just st

  GoFor _ _ -> Nothing
  GoForRange _ _ -> Nothing

  other ->
    if checkPureExpr ctx.readOnlySlots st other then Just st else Nothing

verifyBinding :: AnalysisCtx -> LinState -> String -> GoExpr -> Maybe LinState
verifyBinding ctx st lhs rhs =
  if RecognizersExport.isRuntimeFailExpr rhs then
    Just (st { terminated = true })
  else
  let tVars = trackedVars st
  in
    if not (RecognizersExport.exprMentionsAny tVars rhs) then
      -- Pure binding that does not mention any tracked var; clear `lhs` if it used to be tracked.
      Just (clearVar lhs st)
    else if checkPureExpr ctx.readOnlySlots st rhs then
      -- Read-only use of a tracked map (e.g. `OrdMapLookupStr`, `OrdMapSize`, reading unrelated field `st.P_tick`).
      Just (clearVar lhs st)
    else
      -- Try transferring/mutating the tracked slot
      case evalOwnedSlotExpr ctx ctx.slot st rhs of
        Just r ->
          let st1 = if r.producesOwned then bindLive (slotAtom lhs ctx.slot) r.st else clearVar lhs r.st
          in Just st1
        Nothing ->
          case transferCarrierAlias st lhs rhs of
            Just st1 -> Just st1
            Nothing ->
              case evalPackedCtorArgs ctx st lhs rhs of
                Just st1 -> Just st1
                Nothing ->
                  -- Also allow extracting/mutating the bare OrdMap into a local `TypeValue` variable
                  -- (e.g., `m2 := OrdMapInsertInt(..., st.P_bids)` before storing `m2` back into `clone.P_bids = m2`).
                  case ctx.slot of
                    FieldPath _ -> case evalOwnedMapExpr ctx st rhs of
                      Just r ->
                        let st1 = if r.producesOwned then bindLive (LinVar lhs) r.st else clearVar lhs r.st
                        in Just st1
                      Nothing -> Nothing
                    BareSlot ->
                      -- Also allow an inline nested FoldlArray IIFE returning a record
                      -- whose `TypeValue` field carries the bare OrdMap linearly
                      -- (e.g. `res := foldl (...) { dists: dists_4, next: [] } frontier`).
                      case rhs of
                        GoCall (GoFuncLit [] bodyStmts (GoVar retVar) (TypeRecord fields)) [] ->
                          Array.findMap
                            (\(Tuple k ft) -> case ft of
                              TypeValue ->
                                let nf = normField k
                                in case evalNestedFoldIIFE ctx (FieldPath [ nf ]) st bodyStmts retVar of
                                  Just r | r.producesOwned -> Just (bindLive (LinFieldPath lhs [ nf ]) r.st)
                                  _ -> Nothing
                              _ -> Nothing)
                            fields
                        _ -> Nothing

-- Transfer linear ownership across a temporary carrier alias (`__t5 = __t4`,
-- `local := __t5`) when the RHS variable uniquely owns a single tracked field path.
transferCarrierAlias :: LinState -> String -> GoExpr -> Maybe LinState
transferCarrierAlias st lhs = case _ of
  GoVar v ->
    let
      hasDeadOnV = Array.any (\a -> atomVar a == v) (Array.fromFoldable st.dead)
      liveOnV = Array.filter (\a -> atomVar a == v) (Array.fromFoldable st.live)
    in
      if hasDeadOnV then Nothing
      else case liveOnV of
        [ LinFieldPath _ path ] | not (Array.null path) ->
          Just (bindLive (LinFieldPath lhs path) (killLive false st))
        _ -> Nothing
  _ -> Nothing

-- Track linear ownership packed into a positional constructor/struct field
-- (`Tuple (Map.delete k m1) (Map.delete t m2)` -> `lhs.V0` or `lhs.V1`) so
-- branch-merged multi-map updates retain full linearity without aliasing.
evalPackedCtorArgs :: AnalysisCtx -> LinState -> String -> GoExpr -> Maybe LinState
evalPackedCtorArgs ctx st lhs rhs =
  let
    mbArgs = case rhs of
      GoConstructor _ _ _ args -> Just args
      GoStructValue _ _ args -> Just args
      _ -> Nothing
  in do
    args <- mbArgs
    let indexed = Array.mapWithIndex Tuple args
    Array.findMap
      (\(Tuple idx arg) ->
        let
          beforeOk = Array.all
            (\(Tuple i a) -> if i < idx then checkPureExpr ctx.readOnlySlots st a else true)
            indexed
        in
          if not beforeOk then Nothing
          else do
            r <- evalOwnedMapExpr ctx st arg
            if not r.producesOwned then Nothing
            else
              let
                stMid = killLive false r.st
                afterOk = Array.all
                  (\(Tuple i a) -> if i > idx then checkPureExpr ctx.readOnlySlots stMid a else true)
                  indexed
              in
                if not afterOk then Nothing
                else Just (bindLive (LinFieldPath lhs [ "V" <> show idx ]) stMid))
      indexed

verifyBranchArms :: AnalysisCtx -> LinState -> Array BranchArm -> Maybe LinState
verifyBranchArms ctx st0 arms = do
  results <- Array.foldM
    (\acc arm -> do
      stCond <- verifyStmtSeq ctx (st0 { mutated = false, terminated = false }) arm.condStmts
      if stCond.mutated || stCond.terminated then Nothing else pure unit
      case arm.mbCond of
        Just cond -> if not (checkPureExpr ctx.readOnlySlots stCond cond) then Nothing else pure unit
        Nothing -> pure unit
      stOut <- verifyStmtSeq ctx stCond arm.body
      Just (Array.snoc acc stOut))
    []
    arms
  -- `matchGuardedInner` already stripped the trailing `goto end_branch_X`, so non-returning arms have `terminated = false`.
  joined <- joinStates results
  Just (joined { mutated = st0.mutated || joined.mutated })

verifySwitchArms :: AnalysisCtx -> LinState -> Array (Array GoExpr) -> Array GoExpr -> Maybe LinState
verifySwitchArms ctx st0 arms defBody = do
  let allArms = if Array.null defBody then arms else Array.snoc arms defBody
  results <- Array.foldM
    (\acc armBody -> do
      stOut <- verifyStmtSeq ctx (st0 { mutated = false, terminated = false }) armBody
      Just (Array.snoc acc stOut))
    []
    allArms
  joined <- joinStates results
  Just (joined { mutated = st0.mutated || joined.mutated })

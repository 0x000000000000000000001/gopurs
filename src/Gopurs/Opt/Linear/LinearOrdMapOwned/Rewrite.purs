module Gopurs.Opt.Linear.LinearOrdMapOwned.Rewrite
  ( rewriteDecl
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
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis
  ( collectCandidateSlots
  , computeMutatesFixpoint
  , exprMentionsAny
  , greatestFixpoint
  , isRuntimeFailExpr
  , verifyStmtSeq
  )
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse (fuseConcatMemberExpr, fuseLookupInsertExpr)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types
  ( FnInfo
  , Slot(..)
  , SlotKey
  , calleeName
  , candidateSlotsForType
  , selectorChain
  , slotAtom
  , slotDottedPath
  , typeHasSlot
  )
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent, mapGoExprChildren)

type RewriteEnv =
  { fnMap :: Map String FnInfo
  , allowed :: Set SlotKey
  , readOnlySlots :: Set SlotKey
  , mutatesMap :: Map SlotKey Boolean
  , uniqueSliceOrdMaps :: Boolean
  , enclosingRetTy :: Maybe GoType
  , enclosingOwnedParams :: Set String
  }

rtCall :: String -> Array GoExpr -> GoExpr
rtCall fnName args = GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args

enterOwnedStmt :: String -> Slot -> GoExpr
enterOwnedStmt varName = case _ of
  BareSlot -> GoMutate varName (rtCall "OrdMapEnterOwned" [ GoVar varName ])
  FieldPath path -> GoMutate (slotDottedPath varName path) (rtCall "OrdMapEnterOwned" [ selectorChain (GoVar varName) path ])

sealOwnedStmt :: String -> Slot -> GoExpr
sealOwnedStmt varName = case _ of
  BareSlot -> GoMutate varName (rtCall "OrdMapSealOwned" [ GoVar varName ])
  FieldPath path -> GoMutate (slotDottedPath varName path) (rtCall "OrdMapSealOwned" [ selectorChain (GoVar varName) path ])

rewriteDecl :: RewriteEnv -> GoDecl -> GoDecl
rewriteDecl env = case _ of
  GoFunctionDecl fn ->
    let
      ownedParamNames = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple idx (Tuple pName _)) ->
          let
            hasMutSlot = Array.any
              (\k -> k.fnName == fn.name.name && k.paramIdx == idx && fromMaybe false (Map.lookup k env.mutatesMap))
              (Array.fromFoldable env.allowed)
          in if hasMutSlot then Just pName else Nothing)
        (Array.mapWithIndex Tuple fn.params)
      fnEnv = env { enclosingRetTy = Just fn.result, enclosingOwnedParams = ownedParamNames }
      body1 = tryPromoteWorkerForLoop fnEnv fn.params fn.result fn.body
      body2 = fuseOrdMapExpr fnEnv.uniqueSliceOrdMaps (rewriteExpr fnEnv body1)
    in GoFunctionDecl (fn { body = body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = fuseOrdMapExpr env.uniqueSliceOrdMaps (rewriteExpr env b.expression) })
  GoInitDecl sym expr ->
    GoInitDecl sym (fuseOrdMapExpr env.uniqueSliceOrdMaps (rewriteExpr env expr))
  other -> other

fuseOrdMapExpr :: Boolean -> GoExpr -> GoExpr
fuseOrdMapExpr uniqueSliceOrdMaps = fuseLookupInsertExpr uniqueSliceOrdMaps <<< fuseConcatMemberExpr

-- Promote top-level tail-recursive `GoFor` loops whose parameter `<p>_loop`
-- carries a linear OrdMap (or record with linear OrdMap field).
tryPromoteWorkerForLoop :: RewriteEnv -> Array (Tuple String GoType) -> GoType -> GoExpr -> GoExpr
tryPromoteWorkerForLoop env params retTy body = case body of
  GoBlock stmts ->
    let
      mbForIdx = Array.findIndex (\s -> case s of
        GoFor _ _ -> true
        _ -> false) stmts
    in case mbForIdx of
      Just forIdx | Just (GoFor lbl loopBody) <- Array.index stmts forIdx ->
        let
          prefix = Array.take forIdx stmts
          suffix = Array.drop (forIdx + 1) stmts
        in
          if not (Array.null suffix) || not (SlabLoops.hasContinue lbl loopBody) then body
          else
            let
              promoted = Array.concatMap
                (\(Tuple pName pTy) ->
                  if String.stripSuffix (Pattern "_loop") pName == Nothing then []
                  else
                    Array.mapMaybe
                      (\s ->
                        if verifyWorkerForSlot env lbl pName s retTy loopBody then Just (Tuple pName s)
                        else Nothing)
                      (candidateSlotsForType pTy))
                params
            in
              if Array.null promoted then body
              else
                let
                  enterStmts = map (\(Tuple p s) -> enterOwnedStmt p s) promoted
                  sealedBody = foldl (\b (Tuple _ s) -> if typeHasSlot s retTy then sealReturns s b else b) loopBody promoted
                in GoBlock (prefix <> enterStmts <> [ GoFor lbl sealedBody ])
      _ -> body
  _ -> body

verifyWorkerForSlot :: RewriteEnv -> String -> String -> Slot -> GoType -> Array GoExpr -> Boolean
verifyWorkerForSlot env lbl loopVar slot retTy loopBody =
  let
    returnsSlot = typeHasSlot slot retTy
    cfg = { label: lbl, loopVar, slot, doneLabel: Nothing, resVar: Nothing, returnsSlot }
    ctx = { allowed: env.allowed, readOnlySlots: env.readOnlySlots, mutatesMap: env.mutatesMap, slot, loopCfg: Just cfg }
    initSt =
      { live: Set.singleton (slotAtom loopVar slot)
      , dead: Set.empty
      , mutated: false
      , terminated: false
      }
  in case verifyStmtSeq ctx initSt loopBody of
    Just finalSt -> finalSt.mutated && finalSt.terminated
    Nothing -> false

-- Seal all `GoReturn` statements in a loop body for a promoted slot.
sealReturns :: Slot -> Array GoExpr -> Array GoExpr
sealReturns slot = map go
  where
  sealExpr expr = case slot of
    BareSlot -> rtCall "OrdMapSealOwned" [ expr ]
    FieldPath path ->
      GoCall
        (GoFuncLit []
          [ GoAssign "__ordSeal" expr
          , GoMutate (slotDottedPath "__ordSeal" path) (rtCall "OrdMapSealOwned" [ selectorChain (GoVar "__ordSeal") path ])
          ]
          (GoVar "__ordSeal")
          TypeValue)
        []
  go = case _ of
    GoReturn e
      | isRuntimeFailExpr e -> GoReturn e
      | otherwise -> case slot of
          BareSlot -> GoReturn (sealExpr e)
          FieldPath path ->
            GoBlock
              [ GoAssign "__ordSeal" e
              , GoMutate (slotDottedPath "__ordSeal" path) (rtCall "OrdMapSealOwned" [ selectorChain (GoVar "__ordSeal") path ])
              , GoReturn (GoVar "__ordSeal")
              ]
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoFor l ss -> GoFor l (map go ss)
    GoForRange h ss -> GoForRange h (map go ss)
    other -> other

-- Walk expressions & statements top-down to promote:
--   1. FoldlArray / FoldrArray IIFEs (`GoCall (GoFuncLit [] stmts (GoVar resVar) resTy) []`)
--   2. Inline `GoFor` blocks (`{ var p_loop T = init; _ = p_loop; lbl: for { ... } }`)
rewriteExpr :: RewriteEnv -> GoExpr -> GoExpr
rewriteExpr env = go
  where
  go = case _ of
    GoCall (GoFuncLit [] bodyStmts (GoVar resVar) resTy) [] ->
      case tryPromoteFoldIIFE env bodyStmts resVar resTy of
        Just promotedStmts ->
          -- Do NOT re-enter inner loops that carry the already-owned accumulator;
          -- still rewrite independent expressions outside the promoted loop if needed.
          GoCall (GoFuncLit [] promotedStmts (GoVar resVar) resTy) []
        Nothing ->
          GoCall (GoFuncLit [] (rewriteStmtList (env { enclosingRetTy = Just resTy }) bodyStmts) (GoVar resVar) resTy) []
    GoBlock ss -> GoBlock (rewriteStmtList env ss)
    GoFor lbl ss -> GoFor lbl (rewriteStmtList env ss)
    GoForRange hdr ss -> GoForRange hdr (rewriteStmtList env ss)
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmtList env y) (rewriteStmtList env n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmtList (env { enclosingRetTy = Just ty }) ss) ty
    GoFuncLit ps ss e ty ->
      let innerEnv = env { enclosingRetTy = Just ty }
      in GoFuncLit ps (rewriteStmtList innerEnv ss) (rewriteExpr innerEnv e) ty
    other -> mapGoExprChildren go other

rewriteStmtList :: RewriteEnv -> Array GoExpr -> Array GoExpr
rewriteStmtList env stmts =
  case tryPromoteInlineForBlock env stmts of
    Just promoted -> promoted
    Nothing -> case tryPromoteLocalRecGroup env stmts of
      Just promoted -> promoted
      Nothing -> map (rewriteExpr env) stmts

-- Promote a `FoldlArray` / `FoldrArray` IIFE body:
--   arr_val := ...
--   res_go := initExpr
--   arr_go := ...
--   for ... { ... }
-- returning `res_go`.
tryPromoteFoldIIFE :: RewriteEnv -> Array GoExpr -> String -> GoType -> Maybe (Array GoExpr)
tryPromoteFoldIIFE env bodyStmts resVar resTy = do
  let slots = candidateSlotsForType resTy
  if Array.null slots then Nothing else pure unit
  initIdx <- Array.findIndex (\s -> case s of
    GoAssign v _ | v == resVar -> true
    _ -> false) bodyStmts
  initRhs <- case Array.index bodyStmts initIdx of
    Just (GoAssign _ rhs) -> Just rhs
    _ -> Nothing
  -- Avoid nested OrdMapEnterOwned/OrdMapSealOwned on a fold seeded from a
  -- parameter that is already linearly owned by the enclosing function's caller.
  if exprMentionsAny env.enclosingOwnedParams initRhs then Nothing else pure unit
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
    mentionsRes = Array.any (exprMentionsAny (Set.singleton resVar))
  -- Ensure `resVar` is untouched between init and loop, and after loop.
  if containsIdent resVar hdr || mentionsRes between || mentionsRes after then Nothing
  else
    let
      promotedSlots = Array.filter (verifyFoldSlot env resVar loopBody) slots
    in
      if Array.null promotedSlots then Nothing
      else
        let
          prefix = Array.take loopIdx bodyStmts
          enterStmts = map (enterOwnedStmt resVar) promotedSlots
          sealStmts = map (sealOwnedStmt resVar) promotedSlots
        in Just (prefix <> enterStmts <> [ GoForRange hdr loopBody ] <> sealStmts <> after)

verifyFoldSlot :: RewriteEnv -> String -> Array GoExpr -> Slot -> Boolean
verifyFoldSlot env resVar loopBody slot =
  let
    ctx = { allowed: env.allowed, readOnlySlots: env.readOnlySlots, mutatesMap: env.mutatesMap, slot, loopCfg: Nothing }
    initSt =
      { live: Set.singleton (slotAtom resVar slot)
      , dead: Set.empty
      , mutated: false
      , terminated: false
      }
  in case verifyStmtSeq ctx initSt loopBody of
    Just finalSt ->
      not finalSt.terminated
        && finalSt.mutated
        && Set.member (slotAtom resVar slot) finalSt.live
    Nothing -> false

-- Promote an inline local `GoFor` loop block (like `GraphWordLadderBfs.bfs`):
--   var __loop_res_2 gopurs_runtime.Value
--   {
--       var dists_4_loop gopurs_runtime.Value = ...
--       _ = dists_4_loop
--       go__go_2_0_0:
--       for { ... }
--   }
--   __loop_done_2: ;
tryPromoteInlineForBlock :: RewriteEnv -> Array GoExpr -> Maybe (Array GoExpr)
tryPromoteInlineForBlock env stmts = do
  forIdx <- Array.findIndex (\s -> case s of
    GoFor _ _ -> true
    _ -> false) stmts
  Tuple lbl loopBody <- case Array.index stmts forIdx of
    Just (GoFor l b) | SlabLoops.hasContinue l b -> Just (Tuple l b)
    _ -> Nothing
  let
    prefix = Array.take forIdx stmts
    suffix = Array.drop (forIdx + 1) stmts
    -- Collect `var <name>_loop gopurs_runtime.Value = <init>` declarations in prefix
    loopDecls = Array.mapMaybe
      (\s -> case s of
        GoMutate lhs _ ->
          case String.stripPrefix (Pattern "var ") lhs of
            Just rest -> case String.split (Pattern " ") rest of
              [ lpName, "gopurs_runtime.Value" ]
                | String.stripSuffix (Pattern "_loop") lpName /= Nothing ->
                    Just (Tuple lpName BareSlot)
              _ -> Nothing
            Nothing -> Nothing
        _ -> Nothing)
      prefix
    -- Detect optional `__loop_done_<N>: ;` label emitted by CallExprs before TailReturnPass runs
    mbDoneInfo = Array.findMap
      (\(Tuple idx s) -> case s of
        GoRaw r ->
          let t = String.trim r.text
          in case String.stripPrefix (Pattern "__loop_done_") t >>= String.stripSuffix (Pattern ": ;") of
            Just digits | not (String.null digits) ->
              let
                doneLabel = "__loop_done_" <> digits
                resVar = "__loop_res_" <> digits
                resDeclPrefix = "var " <> resVar <> " "
                resTyStr = Array.findMap (\ps -> case ps of
                  GoRaw pr -> String.stripPrefix (Pattern resDeclPrefix) (String.trim pr.text)
                  _ -> Nothing) prefix
                resIsBareSlot = resTyStr == Just "gopurs_runtime.Value"
              in Just { doneIdx: idx, doneLabel, resVar, resIsBareSlot }
            _ -> Nothing
        _ -> Nothing)
      (Array.mapWithIndex Tuple suffix)
    mbDoneLabel = map _.doneLabel mbDoneInfo
    mbResVar = map _.resVar mbDoneInfo
    enclosingCanReturnBare = case env.enclosingRetTy of
      Just ty -> typeHasSlot BareSlot ty
      Nothing -> false
    canReturnBare = case mbDoneInfo of
      Just info -> info.resIsBareSlot
      Nothing -> enclosingCanReturnBare
    canSealLoopReturns =
      case mbDoneInfo of
        Nothing -> enclosingCanReturnBare
        Just _ -> enclosingCanReturnBare || not (stmtsHaveDirectReturn loopBody)
  if Array.null loopDecls then Nothing
  else
    let
      promoted = Array.mapMaybe
        (\(Tuple lpName slot) ->
          if verifyInlineForSlot env lbl lpName slot mbDoneLabel mbResVar false loopBody then
            Just { lpName, slot, returnsSlot: false }
          else if canReturnBare && canSealLoopReturns && verifyInlineForSlot env lbl lpName slot mbDoneLabel mbResVar true loopBody then
            Just { lpName, slot, returnsSlot: true }
          else Nothing)
        loopDecls
    in
      if Array.null promoted then Nothing
      else
        let
          enterStmts = map (\p -> enterOwnedStmt p.lpName p.slot) promoted
          sealedBody = foldl
            (\b p -> if p.returnsSlot && (mbDoneInfo == Nothing || enclosingCanReturnBare) then sealReturns p.slot b else b)
            loopBody
            promoted
          rewrittenPrefix = map (rewriteExpr env) prefix
          rewrittenSuffix = case mbDoneInfo of
            Just info ->
              let
                suffixBefore = Array.take (info.doneIdx + 1) suffix
                suffixAfter = Array.drop (info.doneIdx + 1) suffix
                sealAfter = Array.mapMaybe
                  (\p -> if p.returnsSlot then Just (sealOwnedStmt info.resVar p.slot) else Nothing)
                  promoted
              in suffixBefore <> sealAfter <> rewriteStmtList env suffixAfter
            Nothing ->
              rewriteStmtList env suffix
        in Just (rewrittenPrefix <> enterStmts <> [ GoFor lbl sealedBody ] <> rewrittenSuffix)

verifyInlineForSlot :: RewriteEnv -> String -> String -> Slot -> Maybe String -> Maybe String -> Boolean -> Array GoExpr -> Boolean
verifyInlineForSlot env lbl loopVar slot doneLabel resVar returnsSlot loopBody =
  let
    cfg = { label: lbl, loopVar, slot, doneLabel, resVar, returnsSlot }
    ctx = { allowed: env.allowed, readOnlySlots: env.readOnlySlots, mutatesMap: env.mutatesMap, slot, loopCfg: Just cfg }
    initSt =
      { live: Set.singleton (slotAtom loopVar slot)
      , dead: Set.empty
      , mutated: false
      , terminated: false
      }
  in case verifyStmtSeq ctx initSt loopBody of
    Just finalSt -> finalSt.mutated && finalSt.terminated
    Nothing -> false

stmtsHaveDirectReturn :: Array GoExpr -> Boolean
stmtsHaveDirectReturn = Array.any hasRet
  where
  hasRet = case _ of
    GoReturn _ -> true
    GoBlock ss -> Array.any hasRet ss
    GoIfElse _ y n -> Array.any hasRet y || Array.any hasRet n
    GoFor _ ss -> Array.any hasRet ss
    GoForRange _ ss -> Array.any hasRet ss
    _ -> false

-- Promote non-escaping local recursive closure groups (`var f func(...); f = func(...) { ... }; res := f(init, ...)`)
-- whose accumulator parameter carries one or more linear OrdMap slots (bare or nested record field paths).
-- Enters owned mode on a fresh value copy before the entry call and seals immediately after,
-- guaranteeing zero aliasing with outer persistent snapshots and zero escape across dead wrappers.
tryPromoteLocalRecGroup :: RewriteEnv -> Array GoExpr -> Maybe (Array GoExpr)
tryPromoteLocalRecGroup env stmts =
  let
    extractDeclVar = case _ of
      GoRaw r ->
        let t = String.trim r.text
        in case String.stripPrefix (Pattern "var ") t of
          Just rest | not (String.contains (Pattern "=") rest) ->
            Array.head (String.split (Pattern " ") rest)
          _ -> Nothing
      _ -> Nothing

    declaredVars :: Set String
    declaredVars = Set.fromFoldable (Array.mapMaybe extractDeclVar stmts)

    isPureClosureRhs = case _ of
      GoFuncBlock _ _ _ -> true
      GoFuncLit _ _ _ _ -> true
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoFuncBlock _ _ _ ]
        | String.indexOf (Pattern "Func") fn == Just 0 -> true
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoFuncLit _ _ _ _ ]
        | String.indexOf (Pattern "Func") fn == Just 0 -> true
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
        | (fn == "WithFunctionData" || fn == "WithFunctionDataPair") ->
            Array.all isPureClosureRhs args
      _ -> false

    extractFnInfo = case _ of
      GoFuncBlock params body result -> Just { params, result, body: GoBlock body }
      GoFuncLit params body retExpr result -> Just { params, result, body: GoBlock (Array.snoc body (GoReturn retExpr)) }
      _ -> Nothing

    -- Collect all `GoMutate name rhs` assignments to declared local vars.
    assignCounts :: Map String Int
    assignCounts = foldl
      (\m stmt -> case stmt of
        GoMutate lhs _ | Set.member lhs declaredVars ->
          Map.alter (\c -> Just (fromMaybe 0 c + 1)) lhs m
        _ -> m)
      Map.empty
      stmts

    localClosures :: Array { idx :: Int, name :: String, rhs :: GoExpr, mbFn :: Maybe FnInfo }
    localClosures = Array.mapMaybe
      (\(Tuple idx stmt) -> case stmt of
        GoMutate lhs rhs
          | Set.member lhs declaredVars
          , Map.lookup lhs assignCounts == Just 1
          , isPureClosureRhs rhs ->
              Just { idx, name: lhs, rhs, mbFn: extractFnInfo rhs }
        _ -> Nothing)
      (Array.mapWithIndex Tuple stmts)
  in
    if Array.null localClosures then Nothing
    else
      let
        isDeclOrDiscardOf name = case _ of
          GoRaw r ->
            let t = String.trim r.text
            in t == ("_ = " <> name)
              || (String.indexOf (Pattern ("var " <> name <> " ")) t == Just 0 && not (String.contains (Pattern "=") t))
          GoMutate "_" (GoVar v) | v == name -> true
          _ -> false

        isDeadWrapper c =
          Array.all
            (\(Tuple idx stmt) ->
              idx == c.idx
                || isDeclOrDiscardOf c.name stmt
                || not (exprMentionsAny (Set.singleton c.name) stmt))
            (Array.mapWithIndex Tuple stmts)

        deadWrapperIndices :: Set Int
        deadWrapperIndices = Set.fromFoldable (map _.idx (Array.filter isDeadWrapper localClosures))

        liveLocals = Array.mapMaybe
          (\c ->
            if Set.member c.idx deadWrapperIndices || Map.member c.name env.fnMap then Nothing
            else case c.mbFn of
              Just fn -> Just { idx: c.idx, name: c.name, fn }
              Nothing -> Nothing)
          localClosures
      in
        if Array.null liveLocals then Nothing
        else
          let
            liveNames = Set.fromFoldable (map _.name liveLocals)
            liveIndices = Set.fromFoldable (map _.idx liveLocals)
            maxDefIdx = foldl (\m c -> max m c.idx) (-1) liveLocals

            -- Ensure no local recursive closure mutates captured outer variables.
            noOuterMut fn =
              let
                localDeclared = collectLocalDecls (Set.fromFoldable (map fst fn.params)) fn.body
                checkExpr = case _ of
                  GoMutate "_" rhs -> checkExpr rhs
                  GoMutate lhs rhs ->
                    let
                      lhsBase = case String.stripPrefix (Pattern "var ") lhs of
                        Just rest -> fromMaybe "" (Array.head (String.split (Pattern " ") rest))
                        Nothing -> fromMaybe lhs (Array.head (String.split (Pattern ".") (fromMaybe lhs (Array.head (String.split (Pattern "[") lhs)))))
                    in
                      (String.indexOf (Pattern "var ") lhs == Just 0 || Set.member lhsBase localDeclared)
                        && checkExpr rhs
                  GoFuncBlock ps ss _ ->
                    let innerDecls = collectLocalDecls (Set.union localDeclared (Set.fromFoldable (map fst ps))) (GoBlock ss)
                    in Array.all (checkInner innerDecls) ss
                  GoFuncLit ps ss e _ ->
                    let innerDecls = collectLocalDecls (Set.union localDeclared (Set.fromFoldable (map fst ps))) (GoBlock (Array.snoc ss e))
                    in Array.all (checkInner innerDecls) ss && checkInner innerDecls e
                  other -> allGoExprChildren checkExpr other
                checkInner decls = case _ of
                  GoMutate "_" rhs -> checkInner decls rhs
                  GoMutate lhs rhs ->
                    let
                      lhsBase = case String.stripPrefix (Pattern "var ") lhs of
                        Just rest -> fromMaybe "" (Array.head (String.split (Pattern " ") rest))
                        Nothing -> fromMaybe lhs (Array.head (String.split (Pattern ".") (fromMaybe lhs (Array.head (String.split (Pattern "[") lhs)))))
                    in
                      (String.indexOf (Pattern "var ") lhs == Just 0 || Set.member lhsBase decls)
                        && checkInner decls rhs
                  other -> allGoExprChildren (checkInner decls) other
              in checkExpr fn.body

            -- Inside liveLocals' bodies, every mention of any live local must be a direct call callee.
            onlyDirectCallsInExpr = case _ of
              GoCall fnExpr args
                | Just cName <- calleeName fnExpr
                , Set.member cName liveNames ->
                    Array.all onlyDirectCallsInExpr args
              GoVar v -> not (Set.member v liveNames)
              GoRef (LocalReference v) -> not (Set.member v liveNames)
              GoRaw r -> not (Array.any (\n -> containsIdent n r.text) (Array.fromFoldable liveNames))
              GoForRange hdr ss ->
                not (Array.any (\n -> containsIdent n hdr) (Array.fromFoldable liveNames))
                  && Array.all onlyDirectCallsInExpr ss
              GoMutate lhs rhs ->
                not (Array.any (\n -> containsIdent n lhs) (Array.fromFoldable liveNames))
                  && onlyDirectCallsInExpr rhs
              other -> allGoExprChildren onlyDirectCallsInExpr other

            -- Outside liveLocals and deadWrappers, live locals may only appear in decl/discard or top-level call sites.
            outerUsesValid = Array.all
              (\(Tuple idx stmt) ->
                if Set.member idx liveIndices || Set.member idx deadWrapperIndices then true
                else if Array.any (\n -> isDeclOrDiscardOf n stmt) (Array.fromFoldable liveNames) then true
                else if not (exprMentionsAny liveNames stmt) then true
                else if idx <= maxDefIdx then false
                else case stmt of
                  GoAssign lhs (GoCall fnExpr args)
                    | lhs /= "_"
                    , not (Set.member lhs liveNames)
                    , Just cName <- calleeName fnExpr
                    , Set.member cName liveNames ->
                        not (Array.any (exprMentionsAny liveNames) args)
                  GoReturn (GoCall fnExpr args)
                    | Just cName <- calleeName fnExpr
                    , Set.member cName liveNames ->
                        not (Array.any (exprMentionsAny liveNames) args)
                  _ -> false)
              (Array.mapWithIndex Tuple stmts)

            allSafe =
              outerUsesValid
                && Array.all (\c -> noOuterMut c.fn && onlyDirectCallsInExpr c.fn.body) liveLocals
          in
            if not allSafe then Nothing
            else
              let
                localFnMap = Map.fromFoldable (map (\c -> Tuple c.name c.fn) liveLocals)
                combinedFnMap = Map.union env.fnMap localFnMap
                localCandidates = collectCandidateSlots localFnMap
                combinedCandidates = Set.union env.allowed localCandidates
                localAllowed = greatestFixpoint env.readOnlySlots combinedFnMap combinedCandidates
                localMutates = computeMutatesFixpoint env.readOnlySlots combinedFnMap localAllowed

                promotedByFn :: Map String { paramIdx :: Int, slots :: Array Slot }
                promotedByFn = Map.fromFoldable $ Array.mapMaybe
                  (\c ->
                    let
                      mutSlots = Array.mapMaybe
                        (\k ->
                          if k.fnName == c.name
                            && fromMaybe false (Map.lookup k localMutates)
                            && typeHasSlot k.slot c.fn.result
                          then Just { paramIdx: k.paramIdx, slot: k.slot }
                          else Nothing)
                        (Array.fromFoldable localAllowed)
                    in case Array.head mutSlots of
                      Nothing -> Nothing
                      Just first ->
                        let sameParamSlots = map _.slot (Array.filter (\m -> m.paramIdx == first.paramIdx) mutSlots)
                        in Just (Tuple c.name { paramIdx: first.paramIdx, slots: sameParamSlots }))
                  liveLocals

                hasPromotedCallSite = Array.any
                  (\(Tuple idx stmt) ->
                    not (Set.member idx liveIndices)
                      && not (Set.member idx deadWrapperIndices)
                      && case stmt of
                        GoAssign lhs (GoCall fnExpr _) | lhs /= "_" ->
                          case calleeName fnExpr >>= flip Map.lookup promotedByFn of
                            Just _ -> true
                            Nothing -> false
                        GoReturn (GoCall fnExpr _) ->
                          case calleeName fnExpr >>= flip Map.lookup promotedByFn of
                            Just _ -> true
                            Nothing -> false
                        _ -> false)
                  (Array.mapWithIndex Tuple stmts)
              in
                if not hasPromotedCallSite then Nothing
                else
                  let
                    rewriteSite idx stmt =
                      if Set.member idx liveIndices || Set.member idx deadWrapperIndices then [ stmt ]
                      else case stmt of
                        GoAssign lhs (GoCall fnExpr args)
                          | lhs /= "_"
                          , Just cName <- calleeName fnExpr
                          , Just promo <- Map.lookup cName promotedByFn
                          , promo.paramIdx < Array.length args ->
                              let
                                argVars = Array.mapWithIndex (\i _ -> "__ordLocArg_" <> show idx <> "_" <> show i) args
                                argBinds = Array.zipWith (\v a -> GoAssign v (rewriteExpr env a)) argVars args
                                targetArgVar = fromMaybe "" (Array.index argVars promo.paramIdx)
                                enterStmts = map (enterOwnedStmt targetArgVar) promo.slots
                                callStmt = GoAssign lhs (GoCall fnExpr (map GoVar argVars))
                                sealStmts = map (sealOwnedStmt lhs) promo.slots
                              in argBinds <> enterStmts <> [ callStmt ] <> sealStmts
                        GoReturn (GoCall fnExpr args)
                          | Just cName <- calleeName fnExpr
                          , Just promo <- Map.lookup cName promotedByFn
                          , promo.paramIdx < Array.length args ->
                              let
                                argVars = Array.mapWithIndex (\i _ -> "__ordLocArg_" <> show idx <> "_" <> show i) args
                                argBinds = Array.zipWith (\v a -> GoAssign v (rewriteExpr env a)) argVars args
                                targetArgVar = fromMaybe "" (Array.index argVars promo.paramIdx)
                                resVar = "__ordLocRes_" <> show idx
                                enterStmts = map (enterOwnedStmt targetArgVar) promo.slots
                                callStmt = GoAssign resVar (GoCall fnExpr (map GoVar argVars))
                                sealStmts = map (sealOwnedStmt resVar) promo.slots
                              in argBinds <> enterStmts <> [ callStmt ] <> sealStmts <> [ GoReturn (GoVar resVar) ]
                        _ -> [ rewriteExpr env stmt ]
                  in
                    Just (Array.concat (Array.mapWithIndex rewriteSite stmts))

collectLocalDecls :: Set String -> GoExpr -> Set String
collectLocalDecls = go
  where
  go acc = case _ of
    GoAssign lhs rhs -> go (Set.insert lhs acc) rhs
    GoMutate lhs rhs ->
      let acc1 = case String.stripPrefix (Pattern "var ") lhs of
            Just rest -> case Array.head (String.split (Pattern " ") rest) of
              Just v -> Set.insert v acc
              Nothing -> acc
            Nothing -> acc
      in go acc1 rhs
    GoRaw r ->
      let t = String.trim r.text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest -> case Array.head (String.split (Pattern " ") rest) of
          Just v -> Set.insert v acc
          Nothing -> acc
        Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
    GoFor _ ss -> foldl go acc ss
    GoForRange hdr ss ->
      let
        acc1 = case String.indexOf (Pattern ":=") hdr of
          Just i ->
            foldl (\s p -> let n = String.trim p in if n == "" || n == "_" then s else Set.insert n s)
              acc
              (String.split (Pattern ",") (String.take i hdr))
          Nothing -> acc
      in foldl go acc1 ss
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

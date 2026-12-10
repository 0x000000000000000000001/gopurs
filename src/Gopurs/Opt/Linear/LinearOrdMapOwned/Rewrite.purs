module Gopurs.Opt.Linear.LinearOrdMapOwned.Rewrite
  ( rewriteDecl
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny, isRuntimeFailExpr, verifyStmtSeq)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse (fuseConcatMemberExpr, fuseLookupInsertExpr)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (Slot(..), SlotKey, candidateSlotsForType, containsIdent, slotAtom, typeHasSlot)

type RewriteEnv =
  { allowed :: Set SlotKey
  , mutatesMap :: Map SlotKey Boolean
  , uniqueSliceOrdMaps :: Boolean
  , enclosingRetTy :: Maybe GoType
  }
rtCall :: String -> Array GoExpr -> GoExpr
rtCall fnName args = GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
enterOwnedStmt :: String -> Slot -> GoExpr
enterOwnedStmt varName = case _ of
  BareSlot -> GoMutate varName (rtCall "OrdMapEnterOwned" [ GoVar varName ])
  FieldSlot f -> GoMutate (varName <> "." <> f) (rtCall "OrdMapEnterOwned" [ GoSelector (GoVar varName) f ])
sealOwnedStmt :: String -> Slot -> GoExpr
sealOwnedStmt varName = case _ of
  BareSlot -> GoMutate varName (rtCall "OrdMapSealOwned" [ GoVar varName ])
  FieldSlot f -> GoMutate (varName <> "." <> f) (rtCall "OrdMapSealOwned" [ GoSelector (GoVar varName) f ])
rewriteDecl :: RewriteEnv -> GoDecl -> GoDecl
rewriteDecl env = case _ of
  GoFunctionDecl fn ->
    let
      fnEnv = env { enclosingRetTy = Just fn.result }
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
    ctx = { allowed: env.allowed, mutatesMap: env.mutatesMap, slot, loopCfg: Just cfg }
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
    FieldSlot f ->
      GoCall
        (GoFuncLit []
          [ GoAssign "__ordSeal" expr
          , GoMutate ("__ordSeal." <> f) (rtCall "OrdMapSealOwned" [ GoSelector (GoVar "__ordSeal") f ])
          ]
          (GoVar "__ordSeal")
          TypeValue)
        []
  go = case _ of
    GoReturn e
      | isRuntimeFailExpr e -> GoReturn e
      | otherwise -> case slot of
          BareSlot -> GoReturn (sealExpr e)
          FieldSlot f ->
            GoBlock
              [ GoAssign "__ordSeal" e
              , GoMutate ("__ordSeal." <> f) (rtCall "OrdMapSealOwned" [ GoSelector (GoVar "__ordSeal") f ])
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
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector obj f -> GoSelector (go obj) f
    GoBlock ss -> GoBlock (rewriteStmtList env ss)
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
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
    GoFor lbl ss -> GoFor lbl (rewriteStmtList env ss)
    GoForRange hdr ss -> GoForRange hdr (rewriteStmtList env ss)
    GoMutate lhs rhs -> GoMutate lhs (go rhs)
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmtList env y) (rewriteStmtList env n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmtList (env { enclosingRetTy = Just ty }) ss) ty
    GoFuncLit ps ss e ty ->
      let innerEnv = env { enclosingRetTy = Just ty }
      in GoFuncLit ps (rewriteStmtList innerEnv ss) (rewriteExpr innerEnv e) ty
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other
rewriteStmtList :: RewriteEnv -> Array GoExpr -> Array GoExpr
rewriteStmtList env stmts =
  case tryPromoteInlineForBlock env stmts of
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
    ctx = { allowed: env.allowed, mutatesMap: env.mutatesMap, slot, loopCfg: Nothing }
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
    ctx = { allowed: env.allowed, mutatesMap: env.mutatesMap, slot, loopCfg: Just cfg }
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

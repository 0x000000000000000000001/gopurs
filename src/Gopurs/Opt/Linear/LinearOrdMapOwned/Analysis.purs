module Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis
  ( collectCandidateSlots
  , collectFnMap
  , computeMutatesFixpoint
  , exprMentionsAny
  , extractBranchGroup
  , greatestFixpoint
  , isRuntimeFailExpr
  , verifyStmtSeq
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
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (AnalysisCtx, FnInfo, LinAtom(..), LinState, Slot(..), SlotKey, bindLive, candidateSlotsForType, clearVar, containsIdent, isVarTracked, joinStates, killLive, normField, refName, slotAtom, trackedVars, typeHasSlot, varHasBare)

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
greatestFixpoint :: Map String FnInfo -> Set SlotKey -> Set SlotKey
greatestFixpoint fnMap = go
  where
  go current =
    let
      next = Set.filter (verifyFnSlot current Map.empty fnMap) current
    in
      if Set.size next == Set.size current then current
      else go next
verifyFnSlot :: Set SlotKey -> Map SlotKey Boolean -> Map String FnInfo -> SlotKey -> Boolean
verifyFnSlot allowed mutatesMap fnMap key =
  isJust (analyzeFnSlot allowed mutatesMap fnMap key)
analyzeFnSlot :: Set SlotKey -> Map SlotKey Boolean -> Map String FnInfo -> SlotKey -> Maybe Boolean
analyzeFnSlot allowed mutatesMap fnMap key = do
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
      if Array.null suffix && not (Array.any (exprMentionsAny (Set.singleton pName)) prefix) then
        Just { lbl, loopBody }
      else Nothing
  case mbTopFor of
    Just { lbl, loopBody } ->
      let
        cfg = { label: lbl, loopVar: pName, slot: key.slot, doneLabel: Nothing, resVar: Nothing, returnsSlot: true }
        ctx = { allowed, mutatesMap, slot: key.slot, loopCfg: Just cfg }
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
        ctx = { allowed, mutatesMap, slot: key.slot, loopCfg: Nothing }
      in do
        finalSt <- verifyStmtSeq ctx initSt stmts
        if finalSt.terminated then Just finalSt.mutated else Nothing
computeMutatesFixpoint :: Map String FnInfo -> Set SlotKey -> Map SlotKey Boolean
computeMutatesFixpoint fnMap allowed = go (Map.fromFoldable (map (\k -> Tuple k false) (Array.fromFoldable allowed)))
  where
  go current =
    let
      step acc key =
        let
          prev = fromMaybe false (Map.lookup key current)
          now = prev || fromMaybe false (analyzeFnSlot allowed current fnMap key)
        in Map.insert key now acc
      next = foldl step Map.empty (Array.fromFoldable allowed)
    in
      if next == current then current
      else go next
isReadOnlyOrdMapFn :: String -> Boolean
isReadOnlyOrdMapFn = case _ of
  "OrdMapLookupInt" -> true
  "OrdMapLookupIntFast" -> true
  "OrdMapLookupIntTyped" -> true
  "OrdMapLookupStr" -> true
  "OrdMapLookupStrTyped" -> true
  "OrdMapLookupTupleIntInt" -> true
  "OrdMapLookupTupleIntIntTyped" -> true
  "OrdMapLookupTupleIntStr" -> true
  "OrdMapLookupNum" -> true
  "OrdMapMemberInt" -> true
  "OrdMapMemberStr" -> true
  "OrdMapMemberStr2Key" -> true
  "OrdMapMemberStr3Key" -> true
  "OrdMapMemberTupleIntInt" -> true
  "OrdMapMemberTupleIntStr" -> true
  "OrdMapSize" -> true
  "OrdMapIsEmpty" -> true
  "OrdMapFindMin" -> true
  "OrdMapFindMax" -> true
  "OrdMapFindMinInt" -> true
  "OrdMapFindMaxInt" -> true
  "OrdMapFindMinIntTyped" -> true
  "OrdMapFindMaxIntTyped" -> true
  "OrdMapValues" -> true
  "OrdMapValuesTyped" -> true
  "OrdMapKeys" -> true
  "OrdMapItems" -> true
  "OrdMapItemsIntTyped" -> true
  "OrdMapItemsStrTyped" -> true
  _ -> false
ordMapMutatorMapArgIdx :: String -> Int -> Maybe Int
ordMapMutatorMapArgIdx fnName argc = case fnName, argc of
  "OrdMapInsertInt", 3 -> Just 2
  "OrdMapInsertIntTyped", 4 -> Just 2
  "OrdMapDeleteInt", 2 -> Just 1
  "OrdMapInsertStr", 3 -> Just 2
  "OrdMapInsertStrTyped", 4 -> Just 2
  "OrdMapDeleteStr", 2 -> Just 1
  "OrdMapInsertNum", 3 -> Just 2
  "OrdMapDeleteNum", 2 -> Just 1
  "OrdMapInsertTupleIntInt", 6 -> Just 4
  "OrdMapInsertTupleIntIntLazy", 6 -> Just 3
  "OrdMapInsertTupleIntIntTyped", 7 -> Just 3
  "OrdMapDeleteTupleIntInt", 4 -> Just 2
  "OrdMapMapValues", 2 -> Just 1
  "OrdMapMapValuesTyped", 4 -> Just 1
  _, _ -> Nothing
ordMapReadMapArgIdx :: String -> Int -> Maybe Int
ordMapReadMapArgIdx fnName argc = case fnName, argc of
  "OrdMapLookupInt", 2 -> Just 1
  "OrdMapLookupIntFast", 2 -> Just 1
  "OrdMapLookupIntTyped", 3 -> Just 1
  "OrdMapLookupStr", 2 -> Just 1
  "OrdMapLookupStrTyped", 3 -> Just 1
  "OrdMapLookupNum", 2 -> Just 1
  "OrdMapLookupTupleIntInt", 4 -> Just 2
  "OrdMapLookupTupleIntIntTyped", 5 -> Just 2
  "OrdMapLookupTupleIntStr", 4 -> Just 2
  "OrdMapMemberInt", 2 -> Just 1
  "OrdMapMemberStr", 2 -> Just 1
  "OrdMapMemberTupleIntInt", 4 -> Just 2
  "OrdMapMemberTupleIntStr", 4 -> Just 2
  "OrdMapSize", 1 -> Just 0
  "OrdMapIsEmpty", 1 -> Just 0
  "OrdMapFindMin", 1 -> Just 0
  "OrdMapFindMax", 1 -> Just 0
  "OrdMapFindMinInt", 1 -> Just 0
  "OrdMapFindMaxInt", 1 -> Just 0
  "OrdMapFindMinIntTyped", 2 -> Just 0
  "OrdMapFindMaxIntTyped", 2 -> Just 0
  "OrdMapValues", 1 -> Just 0
  "OrdMapValuesTyped", 2 -> Just 0
  "OrdMapKeys", 1 -> Just 0
  "OrdMapItems", 1 -> Just 0
  "OrdMapItemsIntTyped", 2 -> Just 0
  "OrdMapItemsStrTyped", 2 -> Just 0
  _, _ -> Nothing
isReadOnlyDataMapWorker :: String -> Int -> Boolean
isReadOnlyDataMapWorker name argc =
  argc == 1 &&
    ( String.indexOf (Pattern "Call_Data_Map_Internal_findMin") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_findMax") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_size") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_isEmpty") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_keys") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_values") name == Just 0
        || String.indexOf (Pattern "Call_Data_Map_Internal_toUnfoldable") name == Just 0
    )
isRuntimeFailExpr :: GoExpr -> Boolean
isRuntimeFailExpr = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoRaw r -> String.indexOf (Pattern "gopurs_runtime.Fail[") (String.trim r.text) == Just 0
  _ -> false
-- Extract a bare variable or struct/record field atom.
extractAtom :: GoExpr -> Maybe LinAtom
extractAtom = case _ of
  GoVar v -> Just (LinVar v)
  GoRecordFieldAccess (GoVar v) f -> Just (LinField v (normField f))
  GoSelector (GoVar v) f -> Just (LinField v (normField f))
  _ -> Nothing
-- Check whether an expression mentions any variable in `vars` at all.
exprMentionsAny :: Set String -> GoExpr -> Boolean
exprMentionsAny vars
  | Set.isEmpty vars = const false
  | otherwise = go
  where
  many xs = Array.any go xs
  go = case _ of
    GoVar v -> Set.member v vars
    GoRef (LocalReference v) -> Set.member v vars
    GoRef _ -> false
    GoString _ -> false
    GoInt _ -> false
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock ss -> many ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateDict o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateStatic o _ us fb -> go o || Array.any (go <<< snd) us || Array.any (go <<< snd) fb
    GoRecordUpdateNative _ o props -> go o || Array.any (go <<< snd) props
    GoIIFE _ v b -> go v || go b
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
    GoRaw r -> Array.any (\v -> containsIdent v r.text) (Array.fromFoldable vars)
    GoFor _ ss -> many ss
    GoForRange hdr ss -> Array.any (\v -> containsIdent v hdr) (Array.fromFoldable vars) || many ss
    GoContinue _ -> false
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) (Array.fromFoldable vars) || go rhs
    GoIfElse c y n -> go c || many y || many n
    GoFuncBlock _ ss _ -> many ss
    GoFuncLit _ ss e _ -> many ss || go e
    GoStructValue _ _ args -> many args
-- Recognize MapOps read-only lookup/findMin/findMax IIFEs:
--   func(_k ..., _m gopurs_runtime.Value) ... {
--       _v, _ok := gopurs_runtime.OrdMapLookup*(..., _m)
--       return ...
--   }(kArg, mapArg)
-- Returns the index of the read-only map parameter if proven read-only.
matchReadOnlyMapIIFE :: Set String -> Array (Tuple String GoType) -> Array GoExpr -> Maybe GoExpr -> Maybe Int
matchReadOnlyMapIIFE outerVars fnParams fnBody mbRet =
  let
    paramNames = Set.fromFoldable (map fst fnParams)
    outerNonShadowed = Set.difference outerVars paramNames
    mentionsOuter = Array.any (exprMentionsAny outerNonShadowed) fnBody
      || case mbRet of
           Just r -> exprMentionsAny outerNonShadowed r
           Nothing -> false
  in
    if mentionsOuter then Nothing
    else
      let
        mCandidates = Array.mapMaybe
          (\(Tuple idx (Tuple nm ty)) ->
            if ty == TypeValue && nm == "_m" then Just idx else Nothing)
          (Array.mapWithIndex Tuple fnParams)
      in case mCandidates of
        [ mIdx ] ->
          let
            onlyReadOnlyRaw (GoRaw r) =
              not (containsIdent "_m" r.text)
                || String.contains (Pattern "OrdMapLookup") r.text
                || String.contains (Pattern "OrdMapMember") r.text
                || String.contains (Pattern "OrdMapFindMin") r.text
                || String.contains (Pattern "OrdMapFindMax") r.text
                || String.contains (Pattern "OrdMapSize") r.text
                || String.contains (Pattern "OrdMapIsEmpty") r.text
            onlyReadOnlyRaw _ = false
            bodyOk = Array.all (\s -> case s of
              GoRaw _ -> onlyReadOnlyRaw s
              GoAssign _ rhs -> isReadOnlyInnerCall rhs
              GoReturn ret -> not (exprMentionsAny (Set.singleton "_m") ret)
              GoIfElse _ y n -> Array.all (\x -> case x of
                GoRaw _ -> onlyReadOnlyRaw x
                _ -> not (exprMentionsAny (Set.singleton "_m") x)) (y <> n)
              _ -> not (exprMentionsAny (Set.singleton "_m") s)) fnBody
            retOk = case mbRet of
              Just r -> not (exprMentionsAny (Set.singleton "_m") r)
              Nothing -> true
          in if bodyOk && retOk then Just mIdx else Nothing
        _ -> Nothing
  where
  isReadOnlyInnerCall = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _ -> isReadOnlyOrdMapFn fn
    other -> not (exprMentionsAny (Set.singleton "_m") other)
-- Recognize MapOps mutator IIFEs (e.g. `OrdMapInsertTupleIntInt` / `OrdMapDeleteTupleIntInt`):
--   func(k ..., _m gopurs_runtime.Value) gopurs_runtime.Value {
--       return gopurs_runtime.OrdMapInsertTupleIntInt(..., _m, ...)
--   }(kArg, ..., mapArg)
matchMutatorMapIIFE :: Set String -> Array (Tuple String GoType) -> Array GoExpr -> Maybe Int
matchMutatorMapIIFE outerVars fnParams fnBody = case fnBody of
  [ GoIfElse (GoRaw { text: denseCond }) [ GoForRange denseHdr denseBody, GoReturn (GoVar "_m") ] []
  , GoIfElse (GoRaw { text: cond }) [ GoForRange "_i := range _slots" fastBody, GoReturn (GoVar "_m") ] []
  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") innerArgs)
  ]
    | fnParams == [ Tuple "_m" TypeValue ]
    , Array.length innerArgs == 4
    , Array.index innerArgs 1 == Just (GoVar "_m")
    , ((denseHdr == "_wi, _w := range _bits"
          && String.indexOf (Pattern "_bits, _vals, _ok := gopurs_runtime.OrdMapOwnedIntBitDense[") denseCond == Just 0
          && String.indexOf (Pattern "_slots, _ok := gopurs_runtime.OrdMapOwnedIntTypedSlots[") cond == Just 0)
       || (denseHdr == "_i, _pk := range _pks"
          && String.indexOf (Pattern "_pks, _vals, _ok := gopurs_runtime.OrdMapOwnedStrShortTyped[") denseCond == Just 0
          && String.indexOf (Pattern "_slots, _ok := gopurs_runtime.OrdMapOwnedStrTypedSlots[") cond == Just 0))
    , String.stripSuffix (Pattern "](_m); _ok") denseCond /= Nothing
    , String.stripSuffix (Pattern "](_m); _ok") cond /= Nothing ->
        let
          outerNonShadowed = Set.delete "_m" outerVars
          mentionsOuterDense = Array.any (exprMentionsAny outerNonShadowed) denseBody
          mentionsMDense = Array.any (exprMentionsAny (Set.singleton "_m")) denseBody
          mentionsOuterFast = Array.any (exprMentionsAny outerNonShadowed) fastBody
          mentionsMFast = Array.any (exprMentionsAny (Set.singleton "_m")) fastBody
          mentionsOuterFallback = Array.any (exprMentionsAny outerNonShadowed) innerArgs
          mentionsMOther = Array.any (\(Tuple i a) -> i /= 1 && exprMentionsAny (Set.singleton "_m") a) (Array.mapWithIndex Tuple innerArgs)
        in
          if not mentionsOuterDense && not mentionsMDense && not mentionsOuterFast && not mentionsMFast && not mentionsOuterFallback && not mentionsMOther then
            Just 0
          else
            Nothing
  [ GoIfElse (GoRaw { text: cond }) [ GoForRange "_i := range _slots" fastBody, GoReturn (GoVar "_m") ] []
  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") innerArgs)
  ]
    | fnParams == [ Tuple "_m" TypeValue ]
    , Array.length innerArgs == 4
    , Array.index innerArgs 1 == Just (GoVar "_m")
    , (String.indexOf (Pattern "_slots, _ok := gopurs_runtime.OrdMapOwnedIntTypedSlots[") cond == Just 0
        || String.indexOf (Pattern "_slots, _ok := gopurs_runtime.OrdMapOwnedStrTypedSlots[") cond == Just 0)
    , String.stripSuffix (Pattern "](_m); _ok") cond /= Nothing ->
        let
          outerNonShadowed = Set.delete "_m" outerVars
          mentionsOuterFast = Array.any (exprMentionsAny outerNonShadowed) fastBody
          mentionsMFast = Array.any (exprMentionsAny (Set.singleton "_m")) fastBody
          mentionsOuterFallback = Array.any (exprMentionsAny outerNonShadowed) innerArgs
          mentionsMOther = Array.any (\(Tuple i a) -> i /= 1 && exprMentionsAny (Set.singleton "_m") a) (Array.mapWithIndex Tuple innerArgs)
        in
          if not mentionsOuterFast && not mentionsMFast && not mentionsOuterFallback && not mentionsMOther then
            Just 0
          else
            Nothing
  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fnName) innerArgs) ]
    | Just innerMapIdx <- ordMapMutatorMapArgIdx fnName (Array.length innerArgs)
    , Array.index innerArgs innerMapIdx == Just (GoVar "_m") ->
        let
          paramNames = Set.fromFoldable (map fst fnParams)
          outerNonShadowed = Set.difference outerVars paramNames
          mentionsOuter = Array.any (exprMentionsAny outerNonShadowed) innerArgs
          mCandidates = Array.mapMaybe
            (\(Tuple idx (Tuple nm ty)) ->
              if ty == TypeValue && nm == "_m" then Just idx else Nothing)
            (Array.mapWithIndex Tuple fnParams)
        in case mCandidates of
          [ mIdx ]
            | not mentionsOuter
            && Array.all (\(Tuple i a) -> i == innerMapIdx || not (exprMentionsAny (Set.singleton "_m") a)) (Array.mapWithIndex Tuple innerArgs) ->
                Just mIdx
          _ -> Nothing
  _ -> Nothing
-- Parse GoFunctions.iterationBindings: `var <name> <type> = <name>_loop`
extractRawLoopIterBinding :: String -> Maybe (Tuple String String)
extractRawLoopIterBinding text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  lhsName <- Array.head (String.split (Pattern " ") rest)
  let suffix = " = " <> lhsName <> "_loop"
  if String.stripSuffix (Pattern suffix) rest /= Nothing then
    Just (Tuple lhsName (lhsName <> "_loop"))
  else Nothing
-- Verify an expression that must NOT mutate or escape any tracked atom.
-- Unrelated fields of a tracked record variable (e.g. `st.P_tick` when tracking
-- `st.P_byKey`) are always safe to read even if `st.P_byKey` is dead.
checkPureExpr :: LinState -> GoExpr -> Boolean
checkPureExpr st expr =
  let tVars = trackedVars st
  in
    if not (exprMentionsAny tVars expr) then true
    else case expr of
      GoVar v ->
        not (Set.member v tVars)
      GoRecordFieldAccess (GoVar v) field ->
        let nf = normField field
        in not (varHasBare v st.live || varHasBare v st.dead)
          && not (Set.member (LinField v nf) st.live || Set.member (LinField v nf) st.dead)
      GoSelector (GoVar v) field ->
        let nf = normField field
        in not (varHasBare v st.live || varHasBare v st.dead)
          && not (Set.member (LinField v nf) st.live || Set.member (LinField v nf) st.dead)
      GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
        | Just mapIdx <- ordMapReadMapArgIdx fnName (Array.length args) ->
            Array.all
              (\(Tuple i a) ->
                if i == mapIdx then
                  case extractAtom a of
                    Just atom | Set.member atom st.live -> true
                    _ -> checkPureExpr st a
                else checkPureExpr st a)
              (Array.mapWithIndex Tuple args)
      GoCall (GoRef ref) [ mapArg ]
        | isReadOnlyDataMapWorker (refName ref) 1 ->
            case extractAtom mapArg of
              Just atom | Set.member atom st.live -> true
              _ -> checkPureExpr st mapArg
      GoCall (GoFuncLit fnParams fnBody fnRet _) args
        | Array.length fnParams == Array.length args ->
            case matchReadOnlyMapIIFE tVars fnParams fnBody (Just fnRet) of
              Just mIdx ->
                Array.all
                  (\(Tuple i a) ->
                    if i == mIdx then
                      case extractAtom a of
                        Just atom | Set.member atom st.live -> true
                        _ -> checkPureExpr st a
                    else checkPureExpr st a)
                  (Array.mapWithIndex Tuple args)
              Nothing ->
                let
                  paramNames = Set.fromFoldable (map fst fnParams)
                  outer = Set.difference tVars paramNames
                in not (Array.any (exprMentionsAny outer) fnBody)
                  && not (exprMentionsAny outer fnRet)
                  && Array.all (checkPureExpr st) args
      GoCall (GoFuncBlock fnParams fnBody _) args
        | Array.length fnParams == Array.length args ->
            case matchReadOnlyMapIIFE tVars fnParams fnBody Nothing of
              Just mIdx ->
                Array.all
                  (\(Tuple i a) ->
                    if i == mIdx then
                      case extractAtom a of
                        Just atom | Set.member atom st.live -> true
                        _ -> checkPureExpr st a
                    else checkPureExpr st a)
                  (Array.mapWithIndex Tuple args)
              Nothing ->
                let
                  paramNames = Set.fromFoldable (map fst fnParams)
                  outer = Set.difference tVars paramNames
                in not (Array.any (exprMentionsAny outer) fnBody)
                  && Array.all (checkPureExpr st) args
      GoCall fn args ->
        checkPureExpr st fn && Array.all (checkPureExpr st) args
      GoTypeApply fn _ -> checkPureExpr st fn
      GoSelector obj _ -> checkPureExpr st obj
      GoRecordFieldAccess obj _ -> checkPureExpr st obj
      GoStructAccess obj _ -> checkPureExpr st obj
      GoRecordAccess obj _ -> checkPureExpr st obj
      GoRecordAccessStatic obj _ _ -> checkPureExpr st obj
      GoConstructor _ _ _ args -> Array.all (checkPureExpr st) args
      GoConstructorDict _ args -> Array.all (checkPureExpr st) args
      GoConstructorAccess obj _ _ _ _ -> checkPureExpr st obj
      GoRecordDict _ props -> Array.all (checkPureExpr st <<< snd) props
      GoRecordUpdateDict o props -> checkPureExpr st o && Array.all (checkPureExpr st <<< snd) props
      GoRecordUpdateStatic o _ us fb ->
        checkPureExpr st o
          && Array.all (checkPureExpr st <<< snd) us
          && Array.all (checkPureExpr st <<< snd) fb
      GoRecordUpdateNative _ o props ->
        checkPureExpr st o && Array.all (checkPureExpr st <<< snd) props
      GoBinOp _ l r -> checkPureExpr st l && checkPureExpr st r
      GoPrefixOp _ e -> checkPureExpr st e
      GoTypeAssertion e _ -> checkPureExpr st e
      GoIndex e i -> checkPureExpr st e && checkPureExpr st i
      GoBoxStructPointer _ e -> checkPureExpr st e
      GoBoxIntArray e -> checkPureExpr st e
      GoUnboxIntArray e -> checkPureExpr st e
      GoFreshFilterArray e -> checkPureExpr st e
      GoStructValue _ _ args -> Array.all (checkPureExpr st) args
      _ -> false
-- Check whether an expression produces a bare OrdMap `TypeValue` linearly.
evalOwnedMapExpr :: AnalysisCtx -> LinState -> GoExpr -> Maybe { st :: LinState, producesOwned :: Boolean }
evalOwnedMapExpr ctx st expr = case extractAtom expr of
  Just atom
    | Set.member atom st.live -> Just { st, producesOwned: true }
    | Set.member atom st.dead -> Nothing
  _ -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoCall (GoRef ref) [], fnArg, mapArg ]
      | refName ref == "Get_Data_Map_Internal_mapImpl"
      , not (exprMentionsAny (trackedVars st) fnArg) -> do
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
              (\(Tuple i a) -> if i < mapIdx then checkPureExpr st a else true)
              (Array.mapWithIndex Tuple args)
            tVars = trackedVars st
            afterOk = Array.all
              (\(Tuple i a) -> if i > mapIdx then not (exprMentionsAny tVars a) else true)
              (Array.mapWithIndex Tuple args)
          if not (beforeOk && afterOk) then Nothing
          else do
            rMap <- evalOwnedMapExpr ctx st mapArg
            if not rMap.producesOwned then Nothing
            else Just { st: killLive true rMap.st, producesOwned: true }
    GoCall (GoRef ref) args ->
      let
        callee = refName ref
        matchingIdx = Array.findIndex
          (\(Tuple i _) -> Set.member { fnName: callee, paramIdx: i, slot: BareSlot } ctx.allowed)
          (Array.mapWithIndex Tuple args)
      in case matchingIdx of
        Just pIdx -> do
          mapArg <- Array.index args pIdx
          let
            tVars = trackedVars st
            beforeOk = Array.all (\(Tuple i a) -> if i < pIdx then checkPureExpr st a else true) (Array.mapWithIndex Tuple args)
            afterOk = Array.all (\(Tuple i a) -> if i > pIdx then not (exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
          if not (beforeOk && afterOk) then Nothing
          else do
            rMap <- evalOwnedMapExpr ctx st mapArg
            if not rMap.producesOwned then Nothing
            else
              let
                key = { fnName: callee, paramIdx: pIdx, slot: BareSlot }
                didMut = fromMaybe false (Map.lookup key ctx.mutatesMap)
              in Just { st: killLive didMut rMap.st, producesOwned: true }
        Nothing ->
          -- Fresh map expression (e.g. `Get_Data_Map_Internal_empty()`) that doesn't touch tracked vars
          if checkPureExpr st expr then
            Just { st: killLive false st, producesOwned: false }
          else Nothing
    GoCall (GoFuncBlock fnParams fnBody TypeValue) args
      | Array.length fnParams == Array.length args
      , Just mIdx <- matchMutatorMapIIFE (trackedVars st) fnParams fnBody -> do
          mapArg <- Array.index args mIdx
          let
            tVars = trackedVars st
            beforeOk = Array.all (\(Tuple i a) -> if i < mIdx then checkPureExpr st a else true) (Array.mapWithIndex Tuple args)
            afterOk = Array.all (\(Tuple i a) -> if i > mIdx then not (exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
          if not (beforeOk && afterOk) then Nothing
          else do
            rMap <- evalOwnedMapExpr ctx st mapArg
            if not rMap.producesOwned then Nothing
            else Just { st: killLive true rMap.st, producesOwned: true }
    -- Immediate nested Foldl/Foldr IIFE returning bare TypeValue
    GoCall (GoFuncLit [] bodyStmts (GoVar retVar) TypeValue) [] ->
      evalNestedFoldIIFE ctx BareSlot st bodyStmts retVar
    _ ->
      if checkPureExpr st expr then
        Just { st: killLive false st, producesOwned: false }
      else Nothing
-- Check whether an expression produces a value carrying `slot` linearly.
evalOwnedSlotExpr :: AnalysisCtx -> Slot -> LinState -> GoExpr -> Maybe { st :: LinState, producesOwned :: Boolean }
evalOwnedSlotExpr ctx BareSlot st expr = evalOwnedMapExpr ctx st expr
evalOwnedSlotExpr ctx (FieldSlot f) st expr = case expr of
  GoVar v
    | Set.member (LinField v f) st.live -> Just { st, producesOwned: true }
    | Set.member (LinField v f) st.dead -> Nothing
  GoRecordUpdateNative _ base updates ->
    let
      mbFieldUpd = Array.find (\(Tuple k _) -> normField k == f) updates
      otherUpds = Array.filter (\(Tuple k _) -> normField k /= f) updates
    in case mbFieldUpd of
      Just (Tuple _ rhs) ->
        -- Field `f` is being overwritten, so `base` only provides unrelated fields!
        let
          baseUnrelatedOk = case base of
            GoVar v -> not (varHasBare v st.live || varHasBare v st.dead)
            _ -> checkPureExpr st base
        in
          if not baseUnrelatedOk then Nothing
          else do
            rField <- evalOwnedMapExpr ctx st rhs
            if not (Array.all (checkPureExpr rField.st <<< snd) otherUpds) then Nothing
            else Just rField
      Nothing -> do
        -- Unrelated fields updated; field `f` copied unchanged from live `base`!
        rBase <- evalOwnedSlotExpr ctx (FieldSlot f) st base
        if not rBase.producesOwned || not (Array.all (checkPureExpr rBase.st <<< snd) otherUpds) then Nothing
        else Just { st: rBase.st, producesOwned: true }
  GoRecordDict _ props ->
    let
      mbFieldProp = Array.find (\(Tuple k _) -> normField k == f) props
      otherProps = Array.filter (\(Tuple k _) -> normField k /= f) props
    in case mbFieldProp of
      Just (Tuple _ rhs) -> do
        rField <- evalOwnedMapExpr ctx st rhs
        if not (Array.all (checkPureExpr rField.st <<< snd) otherProps) then Nothing
        else Just rField
      Nothing -> Nothing
  GoCall (GoRef ref) args ->
    let
      callee = refName ref
      matchingIdx = Array.findIndex
        (\(Tuple i _) -> Set.member { fnName: callee, paramIdx: i, slot: FieldSlot f } ctx.allowed)
        (Array.mapWithIndex Tuple args)
    in case matchingIdx of
      Just pIdx -> do
        slotArg <- Array.index args pIdx
        let
          tVars = trackedVars st
          beforeOk = Array.all (\(Tuple i a) -> if i < pIdx then checkPureExpr st a else true) (Array.mapWithIndex Tuple args)
          afterOk = Array.all (\(Tuple i a) -> if i > pIdx then not (exprMentionsAny tVars a) else true) (Array.mapWithIndex Tuple args)
        if not (beforeOk && afterOk) then Nothing
        else do
          rArg <- evalOwnedSlotExpr ctx (FieldSlot f) st slotArg
          if not rArg.producesOwned then Nothing
          else
            let
              key = { fnName: callee, paramIdx: pIdx, slot: FieldSlot f }
              didMut = fromMaybe false (Map.lookup key ctx.mutatesMap)
            in Just { st: killLive didMut rArg.st, producesOwned: true }
      Nothing -> Nothing
  -- Immediate nested Foldl/Foldr IIFE returning a record containing `FieldSlot f`
  GoCall (GoFuncLit [] bodyStmts (GoVar retVar) (TypeRecord _)) [] ->
    evalNestedFoldIIFE ctx (FieldSlot f) st bodyStmts retVar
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
        -- Return produces owned token; kill outer aliases if inner loop mutated
        let finalSt = if iterEnd.mutated then killLive true postLoop else postLoop
        in Just { st: finalSt, producesOwned: true }
extractVarDeclLhs :: String -> Maybe String
extractVarDeclLhs lhs =
  case String.stripPrefix (Pattern "var ") lhs of
    Just rest -> Array.head (String.split (Pattern " ") rest)
    Nothing -> Nothing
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
            Nothing -> case extractBranchGroup idx arr of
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
    if not (checkPureExpr st cond) then Nothing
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
          else if checkPureExpr st rhs then Just st
          else Nothing
        else verifyBinding ctx st lhs rhs

  GoReturn expr ->
    if isRuntimeFailExpr expr then Just (st { terminated = true })
    else case ctx.loopCfg of
      Just cfg | not cfg.returnsSlot ->
        if checkPureExpr st expr then Just (st { terminated = true })
        else Nothing
      _ -> do
        r <- evalOwnedSlotExpr ctx ctx.slot st expr
        Just (r.st { terminated = true })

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
    if checkPureExpr st other then Just st else Nothing
verifyBinding :: AnalysisCtx -> LinState -> String -> GoExpr -> Maybe LinState
verifyBinding ctx st lhs rhs =
  if isRuntimeFailExpr rhs then
    Just (st { terminated = true })
  else
  let tVars = trackedVars st
  in
    if not (exprMentionsAny tVars rhs) then
      -- Pure binding that does not mention any tracked var; clear `lhs` if it used to be tracked.
      Just (clearVar lhs st)
    else if checkPureExpr st rhs then
      -- Read-only use of a tracked map (e.g. `OrdMapLookupStr`, `OrdMapSize`, reading unrelated field `st.P_tick`).
      Just (clearVar lhs st)
    else
      -- Try transferring/mutating the tracked slot
      case evalOwnedSlotExpr ctx ctx.slot st rhs of
        Just r ->
          let st1 = if r.producesOwned then bindLive (slotAtom lhs ctx.slot) r.st else clearVar lhs r.st
          in Just st1
        Nothing ->
          -- Also allow extracting/mutating the bare OrdMap into a local `TypeValue` variable
          -- (e.g., `m2 := OrdMapInsertInt(..., st.P_bids)` before storing `m2` back into `clone.P_bids = m2`).
          case ctx.slot of
            FieldSlot _ -> case evalOwnedMapExpr ctx st rhs of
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
                        in case evalNestedFoldIIFE ctx (FieldSlot nf) st bodyStmts retVar of
                          Just r | r.producesOwned -> Just (bindLive (LinField lhs nf) r.st)
                          _ -> Nothing
                      _ -> Nothing)
                    fields
                _ -> Nothing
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
verifyBranchArms :: AnalysisCtx -> LinState -> Array BranchArm -> Maybe LinState
verifyBranchArms ctx st0 arms = do
  results <- Array.foldM
    (\acc arm -> do
      stCond <- verifyStmtSeq ctx (st0 { mutated = false, terminated = false }) arm.condStmts
      if stCond.mutated || stCond.terminated then Nothing else pure unit
      case arm.mbCond of
        Just cond -> if not (checkPureExpr stCond cond) then Nothing else pure unit
        Nothing -> pure unit
      stOut <- verifyStmtSeq ctx stCond arm.body
      Just (Array.snoc acc stOut))
    []
    arms
  -- Note: `goto end_branch_X` inside an arm body sets `terminated = true` if we didn't strip it!
  -- `matchGuardedInner` ALREADY stripped the trailing `goto end_branch_X`, so non-returning arms have `terminated = false`.
  joined <- joinStates results
  Just (joined { mutated = st0.mutated || joined.mutated })
-- Extract ControlExprs ADT tag switch:
--   GoRaw "if <scrut>.Type == 9 {"
--   GoRaw "switch <scrut>.IntVal {"
--   GoRaw "case <hash>:" ... (ending in GoRaw "goto end_branch_X" or GoReturn/GoContinue)
--   ...
--   GoRaw "} }"
--   <default stmts>
--   GoRaw "end_branch_X:"
extractSwitchGroup :: Int -> Array GoExpr -> Maybe { scrutinee :: String, arms :: Array (Array GoExpr), defBody :: Array GoExpr, nextIdx :: Int }
extractSwitchGroup startIdx arr = do
  hdr <- case Array.index arr startIdx, Array.index arr (startIdx + 1) of
    Just (GoRaw r1), Just (GoRaw r2)
      | Just rest <- String.stripPrefix (Pattern "if ") r1.text
      , Just sc <- String.stripSuffix (Pattern ".Type == 9 {") rest
      , r2.text == "switch " <> sc <> ".IntVal {" ->
          Just { scrutinee: sc, bodyStart: startIdx + 2, isEnum: false }
    Just (GoRaw r1), _
      | Just rest <- String.stripPrefix (Pattern "switch uint32(") r1.text
      , Just sc <- String.stripSuffix (Pattern ") {") rest ->
          Just { scrutinee: sc, bodyStart: startIdx + 1, isEnum: true }
    _, _ -> Nothing
  let
    scrutinee = hdr.scrutinee
    isEnumSwitch = hdr.isEnum
    isNestedOpen txt =
      String.contains (Pattern ".Type == 9 {") txt
        || String.indexOf (Pattern "switch uint32(") txt == Just 0
    isClose txt =
      if isEnumSwitch then txt == "}" else txt == "} }"
    -- Track nesting depth for both value-switch (`if ... .Type == 9 { ... } }`) and enum-switch (`switch uint32(...) { ... }`).
    findClose i vDepth eDepth = case Array.index arr i of
      Nothing -> Nothing
      Just (GoRaw r)
        | String.contains (Pattern ".Type == 9 {") r.text -> findClose (i + 1) (vDepth + 1) eDepth
        | String.indexOf (Pattern "switch uint32(") r.text == Just 0 -> findClose (i + 1) vDepth (eDepth + 1)
        | r.text == "} }" ->
            if not isEnumSwitch && vDepth == 0 && eDepth == 0 then Just i
            else if vDepth > 0 then findClose (i + 1) (vDepth - 1) eDepth
            else Nothing
        | r.text == "}" ->
            if isEnumSwitch && vDepth == 0 && eDepth == 0 then Just i
            else if eDepth > 0 then findClose (i + 1) vDepth (eDepth - 1)
            else Nothing
      Just _ -> findClose (i + 1) vDepth eDepth
  closeIdx <- findClose hdr.bodyStart 0 0
  let
    switchInner = Array.slice hdr.bodyStart closeIdx arr
    splitCases = goSplit 0 0 0 Nothing []
    goSplit i vDepth eDepth curArm acc
      | i >= Array.length switchInner =
          case curArm of
            Just stmts -> Just (Array.snoc acc stmts)
            Nothing -> Just acc
      | otherwise = case Array.index switchInner i of
          Nothing -> Nothing
          Just (GoRaw r)
            | String.contains (Pattern ".Type == 9 {") r.text ->
                goSplit (i + 1) (vDepth + 1) eDepth (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | String.indexOf (Pattern "switch uint32(") r.text == Just 0 ->
                goSplit (i + 1) vDepth (eDepth + 1) (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | r.text == "} }" ->
                goSplit (i + 1) (vDepth - 1) eDepth (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | r.text == "}" ->
                goSplit (i + 1) vDepth (eDepth - 1) (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | vDepth == 0 && eDepth == 0 && String.indexOf (Pattern "case ") r.text == Just 0 && String.stripSuffix (Pattern ":") r.text /= Nothing ->
                let acc' = case curArm of
                      Just stmts -> Array.snoc acc stmts
                      Nothing -> acc
                in goSplit (i + 1) 0 0 (Just []) acc'
          Just stmt ->
            goSplit (i + 1) vDepth eDepth (map (\s -> Array.snoc s stmt) curArm) acc
    _ = isNestedOpen
    _ = isClose
  rawArms <- splitCases
  -- Find endLabel from the first arm that ends in `goto end_branch_X`, or check after closeIdx
  let
    findGotoLabel stmts = case Array.last stmts of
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
        stripGoto stmts = case Array.uncons (Array.reverse stmts) of
          Just { head: GoRaw r, tail } | r.text == "goto " <> endLabel -> Array.reverse tail
          _ -> stmts
        arms = map stripGoto rawArms
        defBody = Array.slice (closeIdx + 1) endIdx arr
      Just { scrutinee, arms, defBody, nextIdx: endIdx + 1 }
    Nothing ->
      -- Every case arm terminates via Return/Continue (no goto end_branch_X)
      -- Consume up to an optional immediate end_branch_ label, or just treat switch + empty defBody
      Just { scrutinee, arms: rawArms, defBody: [], nextIdx: closeIdx + 1 }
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

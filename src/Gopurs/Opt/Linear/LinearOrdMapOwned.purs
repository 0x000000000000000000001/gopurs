module Gopurs.Opt.Linear.LinearOrdMapOwned
  ( optimizeDecls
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
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- Module-level fail-closed affine ownership promotion for OrdMap/Set
-- accumulators across FoldlArray / FoldrArray loops, tail-recursive GoFor
-- loops, and module-local helper calls.
--
-- Soundness invariant:
--   1. `OrdMapEnterOwned` allocates a fresh `*OrdMap` header with a unique tx
--      token (cloning any `strOA` buffer), so caller-side persistent maps are
--      never mutated.
--   2. Inside the promoted loop (and across proven-linear module-local calls),
--      every OrdMap mutation kills all previously live aliases into `dead`.
--      Any subsequent read of a `dead` alias, or any escape into closures,
--      unknown/external calls, containers, or opaque raw Go immediately rejects
--      promotion (fail-closed).
--   3. `OrdMapSealOwned` clears `tx = 0` on every loop exit carrying the map,
--      restoring O(1) persistent immutability without traversing the tree.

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

type SlotKey =
  { fnName :: String
  , paramIdx :: Int
  , slot :: Slot
  }

type FnInfo =
  { params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

type LinState =
  { live :: Set LinAtom
  , dead :: Set LinAtom
  , mutated :: Boolean
  , terminated :: Boolean
  }

type LoopCheckCfg =
  { label :: String
  , loopVar :: String
  , slot :: Slot
  , doneLabel :: Maybe String
  , resVar :: Maybe String
  , returnsSlot :: Boolean
  }

type AnalysisCtx =
  { allowed :: Set SlotKey
  , mutatesMap :: Map SlotKey Boolean
  , slot :: Slot
  , loopCfg :: Maybe LoopCheckCfg
  }

normField :: String -> String
normField f =
  if String.indexOf (Pattern "P_") f == Just 0 then f
  else recordFieldName f

slotAtom :: String -> Slot -> LinAtom
slotAtom varName = case _ of
  BareSlot -> LinVar varName
  FieldSlot f -> LinField varName f

atomVar :: LinAtom -> String
atomVar = case _ of
  LinVar v -> v
  LinField v _ -> v

trackedVars :: LinState -> Set String
trackedVars st =
  Set.union (Set.map atomVar st.live) (Set.map atomVar st.dead)

varHasBare :: String -> Set LinAtom -> Boolean
varHasBare v s = Set.member (LinVar v) s

isVarTracked :: String -> LinState -> Boolean
isVarTracked v st =
  Set.member v (trackedVars st)

killLive :: Boolean -> LinState -> LinState
killLive didMutate st =
  st
    { live = Set.empty
    , dead = Set.union st.dead st.live
    , mutated = st.mutated || didMutate
    }

clearVar :: String -> LinState -> LinState
clearVar v st =
  let keep a = atomVar a /= v
  in st { live = Set.filter keep st.live, dead = Set.filter keep st.dead }

bindLive :: LinAtom -> LinState -> LinState
bindLive a st =
  let
    v = atomVar a
    st' = clearVar v st
  in st' { live = Set.insert a st'.live }

joinStates :: Array LinState -> Maybe LinState
joinStates states =
  let
    active = Array.filter (not <<< _.terminated) states
    anyMut = Array.any _.mutated states
  in
    case Array.uncons active of
      Nothing ->
        Just { live: Set.empty, dead: Set.empty, mutated: anyMut, terminated: true }
      Just { head, tail } ->
        let
          liveInter = foldl (\acc s -> Set.intersection acc s.live) head.live tail
          deadUnion = foldl (\acc s -> Set.union acc s.dead) head.dead tail
          -- Any atom live in one branch and dead/missing in another becomes conservatively dead.
          liveUnion = foldl (\acc s -> Set.union acc s.live) head.live tail
          droppedLive = Set.difference liveUnion liveInter
        in
          Just
            { live: liveInter
            , dead: Set.difference (Set.union deadUnion droppedLive) liveInter
            , mutated: anyMut
            , terminated: false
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

refName :: GoReference -> String
refName = case _ of
  LocalReference s -> s
  SymbolReference sym -> sym.name

candidateSlotsForType :: GoType -> Array Slot
candidateSlotsForType = case _ of
  TypeValue -> [ BareSlot ]
  TypeRecord fields ->
    Array.mapMaybe
      (\(Tuple fName fTy) -> case fTy of
        TypeValue -> Just (FieldSlot (normField fName))
        _ -> Nothing)
      fields
  _ -> []

typeHasSlot :: Slot -> GoType -> Boolean
typeHasSlot slot ty = case slot, ty of
  BareSlot, TypeValue -> true
  FieldSlot f, TypeRecord fields ->
    Array.any (\(Tuple k ft) -> normField k == f && ft == TypeValue) fields
  _, _ -> false

-- ---- Entry point ----

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls =
  let
    fnMap = collectFnMap decls
    initialCandidates = collectCandidateSlots fnMap
    allowed = greatestFixpoint fnMap initialCandidates
    mutatesMap = computeMutatesFixpoint fnMap allowed
    uniqueSliceOrdMaps = allSliceOrdMapInsertsFresh fnMap decls
    env = { allowed, mutatesMap, uniqueSliceOrdMaps }
  in
    map (rewriteDecl env) decls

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

-- ---- Read-only & mutating OrdMap runtime primitives ----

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

-- ---- Statement sequence verifier ----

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

-- ---- ControlExprs branch & ADT switch extractors ----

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

-- ---- Rewriting pass ----

type RewriteEnv =
  { allowed :: Set SlotKey
  , mutatesMap :: Map SlotKey Boolean
  , uniqueSliceOrdMaps :: Boolean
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
      body1 = tryPromoteWorkerForLoop env fn.params fn.result fn.body
      body2 = fuseOrdMapExpr env.uniqueSliceOrdMaps (rewriteExpr env body1)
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
          GoCall (GoFuncLit [] (rewriteStmtList env bodyStmts) (GoVar resVar) resTy) []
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
    GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmtList env ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (rewriteStmtList env ss) (go e) ty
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
    canReturnBare = case mbDoneInfo of
      Just info -> info.resIsBareSlot
      Nothing -> true
  if Array.null loopDecls then Nothing
  else
    let
      promoted = Array.mapMaybe
        (\(Tuple lpName slot) ->
          if canReturnBare && verifyInlineForSlot env lbl lpName slot mbDoneLabel mbResVar true loopBody then
            Just { lpName, slot, returnsSlot: true }
          else if verifyInlineForSlot env lbl lpName slot mbDoneLabel mbResVar false loopBody then
            Just { lpName, slot, returnsSlot: false }
          else Nothing)
        loopDecls
    in
      if Array.null promoted then Nothing
      else
        let
          enterStmts = map (\p -> enterOwnedStmt p.lpName p.slot) promoted
          sealedBody = foldl (\b p -> if p.returnsSlot then sealReturns p.slot b else b) loopBody promoted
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

-- ---- Zero-allocation ConcatString{2,3} + OrdMapMemberStr fusion ----
-- Rewrites:
--   v := gopurs_runtime.ConcatString3(a, b, c)
--   if gopurs_runtime.OrdMapMemberStr(v, m) { <thenStmts> }
-- into:
--   if v, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(a, b, c, m); __omk_ok {
--       _ = v
--       <thenStmts>
--   }
-- when `v` is not referenced in `m` or any statement after the `if`.
-- Both hits and misses allocate 0 bytes on stack-sized strings (<= 64 bytes)
-- because `OrdMapMemberStr*Key` returns the already-interned key from `strOA`.
fuseConcatMemberExpr :: GoExpr -> GoExpr
fuseConcatMemberExpr = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (fuseStmts ss)
    GoFor l ss -> GoFor l (fuseStmts ss)
    GoForRange h ss -> GoForRange h (fuseStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (fuseStmts y) (fuseStmts n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (fuseStmts ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (fuseStmts ss) (go e) ty
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate l r -> GoMutate l (go r)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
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
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

  fuseStmts :: Array GoExpr -> Array GoExpr
  fuseStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuse i of
          Just { fused, nextIdx } -> step nextIdx (Array.snoc acc fused)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) (Array.snoc acc (go s))
            Nothing -> acc
    tryFuse i = do
      s0 <- Array.index stmts i
      s1 <- Array.index stmts (i + 1)
      Tuple v (Tuple helper concatArgs) <- case s0 of
        GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString") [ a, b ]) ->
          Just (Tuple v (Tuple "OrdMapMemberStr2Key" [ a, b ]))
        GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString3") [ a, b, c ]) ->
          Just (Tuple v (Tuple "OrdMapMemberStr3Key" [ a, b, c ]))
        _ -> Nothing
      let
        vSet = Set.singleton v
        -- Also allow an intervening `_ = v` statement emitted by Go codegen
        Tuple ifIdx ifStmt = case s1 of
          GoMutate "_" (GoVar v') | v' == v ->
            case Array.index stmts (i + 2) of
              Just s2 -> Tuple (i + 2) s2
              Nothing -> Tuple (i + 1) s1
          GoRaw r | String.trim r.text == ("_ = " <> v) ->
            case Array.index stmts (i + 2) of
              Just s2 -> Tuple (i + 2) s2
              Nothing -> Tuple (i + 1) s1
          _ -> Tuple (i + 1) s1
      Tuple mExpr thenStmts <- case ifStmt of
        GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ GoVar v', mExpr ]) thenStmts []
          | v' == v -> Just (Tuple mExpr thenStmts)
        _ -> Nothing
      let rest = Array.drop (ifIdx + 1) stmts
      if exprMentionsAny vSet mExpr || Array.any (exprMentionsAny vSet) rest then
        Nothing
      else
        let
          argStrs = map (printGoExpr <<< go) (Array.snoc concatArgs mExpr)
          condRaw = rawGo (v <> ", __omk_ok := gopurs_runtime." <> helper <> "(" <> String.joinWith ", " argStrs <> "); __omk_ok")
          thenBody = Array.cons (GoMutate "_" (GoVar v)) (fuseStmts thenStmts)
        in
          Just { fused: GoIfElse condRaw thenBody [], nextIdx: ifIdx + 1 }

-- ---- Single-probe owned OrdMapLookup{Int,Str,TupleIntInt}Typed + OrdMapInsert*Typed fusion ----
-- Rewrites:
--   res := func(_k K, _m gopurs_runtime.Value) struct{V0 V; V1 bool} {
--       _unbox := ...
--       _v, _ok := gopurs_runtime.OrdMapLookup{Int,Str}Typed(_k, _m, _unbox)
--       return struct{V0 V; V1 bool}{_v, _ok}
--   }(k, m)
--   if res.V1 { ... OrdMapInsert{Int,Str}Typed(k, newV, m, boxV) ... } else { ... }
-- into a single-probe lookup returning `struct{V0 V; V1 bool; V2 *V}` via
-- `OrdMapLookupSlot{Int,Str}Typed`, and updating `*res.V2 = newV` in place on hit
-- whenever `res.V2 != nil` (owned map), falling back verbatim to `OrdMapInsert*Typed`
-- when `res.V2 == nil` (sealed/persistent map).
-- Fail-closed module-level proof that every slice value inserted into a typed
-- OrdMap in this module is freshly allocated (never aliased across keys or
-- from a live subslice). When true AND `OrdMapIsFreshOwned(m)` holds at
-- runtime (owned map started from `empty`), `*slot = snoc(v, x)` inside the
-- hit branch can safely use `*slot = AppendGrow(v, x)` without copying.
allSliceOrdMapInsertsFresh :: Map String FnInfo -> Array GoDecl -> Boolean
allSliceOrdMapInsertsFresh fnMap decls =
  let
    freshSlots = computeFreshSliceReturnSlots fnMap
  in
    Array.all (declOk freshSlots) decls
  where
  isFreshSliceExpr :: Set (Tuple String Slot) -> Map String String -> GoExpr -> Boolean
  isFreshSliceExpr freshSlots callBinds = case _ of
    GoRaw r ->
      let t = String.trim r.text
      in String.indexOf (Pattern "[]") t == Just 0 && String.stripSuffix (Pattern "}") t /= Nothing
    GoCall (GoVar "make") [ GoRaw r, _ ] ->
      String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
    GoCall (GoVar "make") [ GoRaw r, _, _ ] ->
      String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
    GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ _, _ ] -> true
    GoCall (GoRef ref) [ _, _ ] ->
      let n = refName ref
      in n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
    GoCall (GoVar n) [ _, _ ] ->
      n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
    GoVar v -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName BareSlot) freshSlots
      Nothing -> false
    GoRecordFieldAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoRecordAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoStructAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoSelector (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    _ -> false

  isSliceBoxer :: GoExpr -> Boolean
  isSliceBoxer = case _ of
    GoFuncBlock _ [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fn) _) ] _ ->
      fn == "BoxTypedSlice" || fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
    GoSelector (GoVar "gopurs_runtime") fn ->
      fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
    _ -> false

  declOk :: Set (Tuple String Slot) -> GoDecl -> Boolean
  declOk freshSlots = case _ of
    GoFunctionDecl fn -> checkExpr freshSlots Map.empty fn.body
    GoCachedValue b -> checkExpr freshSlots Map.empty b.expression
    GoInitDecl _ e -> checkExpr freshSlots Map.empty e
    _ -> true

  checkStmts :: Set (Tuple String Slot) -> Map String String -> Array GoExpr -> Boolean
  checkStmts freshSlots binds0 stmts =
    (foldl
      (\acc s ->
        if not acc.ok then acc
        else
          let
            ok' = checkExpr freshSlots acc.binds s
            binds' = case s of
              GoAssign v (GoCall (GoRef ref) _) -> Map.insert v (refName ref) acc.binds
              GoAssign v (GoCall (GoVar fn) _) -> Map.insert v fn acc.binds
              GoAssign v _ -> Map.delete v acc.binds
              _ -> acc.binds
          in { ok: ok', binds: binds' })
      { ok: true, binds: binds0 }
      stmts).ok

  checkExpr :: Set (Tuple String Slot) -> Map String String -> GoExpr -> Boolean
  checkExpr freshSlots binds = go
    where
    go = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, valArg, mArg, boxFn ]
        | (fnName == "OrdMapInsertIntTyped" || fnName == "OrdMapInsertStrTyped")
        , isSliceBoxer boxFn ->
            isFreshSliceExpr freshSlots binds valArg && go kArg && go valArg && go mArg
      GoBlock ss -> checkStmts freshSlots binds ss
      GoFor _ ss -> checkStmts freshSlots binds ss
      GoForRange _ ss -> checkStmts freshSlots binds ss
      GoIfElse c y n -> go c && checkStmts freshSlots binds y && checkStmts freshSlots binds n
      GoFuncBlock _ ss _ -> checkStmts freshSlots binds ss
      GoFuncLit _ ss e _ -> checkStmts freshSlots binds ss && go e
      GoCall fn args -> go fn && Array.all go args
      GoReturn e -> go e
      GoAssign _ e -> go e
      GoMutate _ e -> go e
      GoRecordDict _ ps -> Array.all (go <<< snd) ps
      GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
      GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
      GoStructValue _ _ args -> Array.all go args
      GoConstructor _ _ _ args -> Array.all go args
      GoBoxStructPointer _ e -> go e
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoIIFE _ e b -> go e && go b
      _ -> true

  -- Prove whether a same-module function returns a freshly allocated slice in `slot`
  -- (e.g. `matchLevel` returning `GRec{..., P_rest: kept_8}` where `kept_8` starts from `[]T{}`
  -- and is only ever mutated via `AppendGrow` or `append(kept_8, ...)`).
  computeFreshSliceReturnSlots :: Map String FnInfo -> Set (Tuple String Slot)
  computeFreshSliceReturnSlots fns =
    foldl
      (\acc (Tuple fnName fn) ->
        let
          slots = case fn.result of
            TypeNativeArray _ -> [ BareSlot ]
            TypeRecord fields -> Array.mapMaybe (\(Tuple k ty) -> case ty of
              TypeNativeArray _ -> Just (FieldSlot (normField k))
              _ -> Nothing) fields
            _ -> []
        in foldl (\s sl -> if fnReturnsFreshSlice sl fn then Set.insert (Tuple fnName sl) s else s) acc slots)
      Set.empty
      (Map.toUnfoldable fns :: Array (Tuple String FnInfo))

  fnReturnsFreshSlice :: Slot -> FnInfo -> Boolean
  fnReturnsFreshSlice slot fn =
    let
      normBody = TailReturnPass.optimizeWithParams (Set.fromFoldable (map fst fn.params)) fn.body
      -- Collect vars initialized from fresh empty/literal slice and only mutated via
      -- self-alias, `AppendGrow(v, _)`, or `append(v, _)`.
      freshVars0 = collectFreshSliceVars normBody
    in not (Set.isEmpty freshVars0) && allReturnsFresh freshVars0 normBody
    where
    isEmptyOrLitSlice = case _ of
      GoRaw r ->
        let t = String.trim r.text
        in String.indexOf (Pattern "[]") t == Just 0 && String.stripSuffix (Pattern "}") t /= Nothing
      GoCall (GoVar "make") [ GoRaw r, _ ] -> String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
      GoCall (GoVar "make") [ GoRaw r, _, _ ] -> String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
      _ -> false

    collectFreshSliceVars :: GoExpr -> Set String
    collectFreshSliceVars body =
      let
        seeds = collectSeeds Set.empty body
        withIter = expandIterAliases seeds body
      in Set.filter (\v -> onlyFreshMutations withIter v body) withIter

    collectSeeds acc = case _ of
      GoMutate lhs rhs | isEmptyOrLitSlice rhs ->
        case String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r)) of
          Just v -> Set.insert v acc
          Nothing -> acc
      GoAssign v rhs | isEmptyOrLitSlice rhs -> Set.insert v acc
      GoBlock ss -> foldl collectSeeds acc ss
      GoFor _ ss -> foldl collectSeeds acc ss
      GoForRange _ ss -> foldl collectSeeds acc ss
      GoIfElse _ y n -> foldl collectSeeds (foldl collectSeeds acc y) n
      _ -> acc

    expandIterAliases seeds = go seeds
      where
      go acc = case _ of
        GoMutate lhs (GoVar rhs) | Set.member rhs acc ->
          case String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r)) of
            Just v -> Set.insert v acc
            Nothing -> acc
        GoRaw { text } ->
          case String.stripPrefix (Pattern "var ") (String.trim text) of
            Just rest -> case Array.head (String.split (Pattern " ") rest) of
              Just v ->
                let lp = v <> "_loop"
                in if Set.member lp acc && String.stripSuffix (Pattern (" = " <> lp)) rest /= Nothing then
                     Set.insert v acc
                   else acc
              Nothing -> acc
            Nothing -> acc
        GoBlock ss -> foldl go acc ss
        GoFor _ ss -> foldl go acc ss
        GoForRange _ ss -> foldl go acc ss
        GoIfElse _ y n -> foldl go (foldl go acc y) n
        _ -> acc

    onlyFreshMutations :: Set String -> String -> GoExpr -> Boolean
    onlyFreshMutations freshSet v = check
      where
      check = case _ of
        GoMutate lhs rhs
          | lhs == v -> isFreshRhs rhs
          | Just declV <- String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r))
          , declV == v -> isFreshRhs rhs
        GoRaw { text }
          | containsIdent v text ->
              let t = String.trim text
              in t == ("_ = " <> v)
                || String.indexOf (Pattern ("var " <> v <> " ")) t == Just 0
                || String.contains (Pattern (v <> " = append(" <> v <> ", ")) t
                || (not (String.contains (Pattern (v <> " = ")) t) && not (String.contains (Pattern (v <> " :=")) t))
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoForRange _ ss -> Array.all check ss
        GoIfElse _ y n -> Array.all check y && Array.all check n
        _ -> true

      isFreshRhs = case _ of
        e | isEmptyOrLitSlice e -> true
        GoVar r -> Set.member r freshSet
        GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoVar r, _ ] -> Set.member r freshSet
        GoCall (GoVar "append") [ GoVar r, _ ] -> Set.member r freshSet
        _ -> false

    allReturnsFresh :: Set String -> GoExpr -> Boolean
    allReturnsFresh freshSet = check
      where
      check = case _ of
        GoReturn e -> returnExprMatches e
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoForRange _ ss -> Array.all check ss
        GoIfElse _ y n -> Array.all check y && Array.all check n
        -- Skip inner IIFEs (their returns are local to the IIFE)
        GoCall (GoFuncBlock _ _ _) _ -> true
        GoCall (GoFuncLit _ _ _ _) _ -> true
        _ -> true

      returnExprMatches = case slot of
        BareSlot -> case _ of
          GoVar v -> Set.member v freshSet
          e -> isEmptyOrLitSlice e
        FieldSlot f -> case _ of
          GoRecordDict _ props ->
            case Array.find (\(Tuple k _) -> normField k == f) props of
              Just (Tuple _ (GoVar v)) -> Set.member v freshSet
              Just (Tuple _ e) -> isEmptyOrLitSlice e
              Nothing -> false
          _ -> false

fuseLookupInsertExpr :: Boolean -> GoExpr -> GoExpr
fuseLookupInsertExpr uniqueSliceOrdMaps = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (fuseStmts ss)
    GoFor l ss -> GoFor l (fuseStmts ss)
    GoForRange h ss -> GoForRange h (fuseStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (fuseStmts y) (fuseStmts n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (fuseStmts ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (fuseStmts ss) (go e) ty
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate l r -> GoMutate l (go r)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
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
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

  fuseStmts :: Array GoExpr -> Array GoExpr
  fuseStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuseLookup i stmts of
          Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) (Array.snoc acc (go s))
            Nothing -> acc

  matchLookupTyped :: GoExpr -> Maybe
    { resVar :: String
    , valTy :: GoType
    , adtName :: String
    , insertHelper :: String
    , keyExpr :: GoExpr
    , mapExpr :: GoExpr
    , buildNewLookup :: GoType -> GoExpr
    }
  matchLookupTyped = case _ of
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
          [ GoAssign "_unbox" unboxFn
          , GoRaw rawCall
          , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ]
          (TypeStructValue _ [ _, TypeBool ]))
        [ keyExpr, mapExpr ])
      | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr ->
          case String.trim rawCall.text of
            "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)" ->
              Just
                { resVar, valTy, adtName, insertHelper: "OrdMapInsertIntTyped", keyExpr, mapExpr
                , buildNewLookup: \slotTy -> GoAssign resVar
                    (GoCall
                      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
                        [ GoAssign "_unbox" (go unboxFn)
                        , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotIntTyped(_k, _m, _unbox)"
                        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                        ]
                        slotTy)
                      [ go keyExpr, go mapExpr ])
                }
            "_v, _ok := gopurs_runtime.OrdMapLookupStrTyped(_k, _m, _unbox)" ->
              Just
                { resVar, valTy, adtName, insertHelper: "OrdMapInsertStrTyped", keyExpr, mapExpr
                , buildNewLookup: \slotTy -> GoAssign resVar
                    (GoCall
                      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
                        [ GoAssign "_unbox" (go unboxFn)
                        , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotStrTyped(_k, _m, _unbox)"
                        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                        ]
                        slotTy)
                      [ go keyExpr, go mapExpr ])
                }
            _ -> Nothing
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
          [ sK0@(GoAssign "_k0" _)
          , sK1@(GoAssign "_k1" _)
          , GoAssign "_ext" extFn
          , GoAssign "_unbox" unboxFn
          , GoRaw rawCall
          , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ]
          (TypeStructValue _ [ _, TypeBool ]))
        [ keyExpr, mapExpr ])
      | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr
      , String.trim rawCall.text == "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)" ->
          Just
            { resVar, valTy, adtName, insertHelper: "OrdMapInsertTupleIntIntTyped", keyExpr, mapExpr
            , buildNewLookup: \slotTy -> GoAssign resVar
                (GoCall
                  (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
                    [ sK0
                    , sK1
                    , GoAssign "_ext" (go extFn)
                    , GoAssign "_unbox" (go unboxFn)
                    , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                    , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                    ]
                    slotTy)
                  [ go keyExpr, go mapExpr ])
            }
    _ -> Nothing

  tryFuseLookup :: Int -> Array GoExpr -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryFuseLookup idx stmts = do
    s0 <- Array.index stmts idx
    lk <- matchLookupTyped s0
    let
      -- Skip optional `_ = resVar` or uninitialized `var __t...` decls between lookup and branch
      skipMid i acc = case Array.index stmts i of
        Just s | isBlankDiscard lk.resVar s || isTempVarDecl s ->
          skipMid (i + 1) (Array.snoc acc s)
        _ -> Tuple i acc
      Tuple branchIdx midStmts = skipMid (idx + 1) []
      restAll = Array.drop (idx + 1) stmts
    -- Soundness: resVar may ONLY be accessed via `.V0` / `.V1` (never passed/assigned whole)
    if not (Array.all (onlyFieldV0V1Use lk.resVar) restAll) then Nothing
    else
      let
        kStr = printGoExpr lk.keyExpr
        mStr = printGoExpr lk.mapExpr
        kmVars = Set.union (collectExprVars lk.keyExpr) (collectExprVars lk.mapExpr)
        slotTy = TypeStructValue lk.adtName [ lk.valTy, TypeBool, TypePointer lk.valTy ]
        newLookupAssign = lk.buildNewLookup slotTy
      in case Array.index stmts branchIdx of
        Just (GoIfElse cond yes no) -> do
          isHitThen <- matchBoolV1Cond lk.resVar cond
          let
            hitStmts = if isHitThen then yes else no
            missStmts = if isHitThen then no else yes
          res <- rewriteHitStmts lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
          if not res.changed then Nothing
          else
            let
              yes' = fuseStmts (if isHitThen then res.stmts else missStmts)
              no' = fuseStmts (if isHitThen then missStmts else res.stmts)
            in Just { emitted: [ newLookupAssign ] <> midStmts <> [ GoIfElse (go cond) yes' no' ], nextIdx: branchIdx + 1 }
        Just _ -> do
          grp <- extractBranchGroup branchIdx stmts
          case grp.arms of
            [ arm1, arm2 ]
              | Array.null arm1.condStmts
              , Array.null arm2.condStmts
              , Just cond <- arm1.mbCond
              , Nothing <- arm2.mbCond -> do
                  isHitArm1 <- matchBoolV1Cond lk.resVar cond
                  let
                    hitStmts = if isHitArm1 then arm1.body else arm2.body
                  res <- rewriteHitStmts lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
                  if not res.changed then Nothing
                  else
                    -- Reconstruct branch group preserving original end_branch label
                    case Array.index stmts (grp.nextIdx - 1) of
                      Just (GoRaw lblRaw) | Just endLbl <- String.stripSuffix (Pattern ":") lblRaw.text ->
                        let
                          arm1Body = fuseStmts (if isHitArm1 then res.stmts else arm1.body)
                          arm2Body = fuseStmts (if isHitArm1 then arm2.body else res.stmts)
                          rebuilt =
                            [ rawGo "{"
                            , GoIfElse (go cond) (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                            , rawGo "}"
                            , rawGo "{"
                            ] <> arm2Body <>
                            [ rawGo "}"
                            , rawGo (endLbl <> ":")
                            ]
                        in Just { emitted: [ newLookupAssign ] <> midStmts <> rebuilt, nextIdx: grp.nextIdx }
                      _ -> Nothing
            _ -> Nothing
        Nothing -> Nothing

  isTempVarDecl :: GoExpr -> Boolean
  isTempVarDecl = case _ of
    GoRaw r ->
      let t = String.trim r.text
      in String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t)
    _ -> false

  isBlankDiscard :: String -> GoExpr -> Boolean
  isBlankDiscard v = case _ of
    GoMutate "_" (GoVar v') -> v == v'
    GoRaw r -> String.trim r.text == ("_ = " <> v)
    _ -> false

  matchBoolV1Cond :: String -> GoExpr -> Maybe Boolean
  matchBoolV1Cond v = case _ of
    GoStructAccess (GoVar v') "V1" | v' == v -> Just true
    GoSelector (GoVar v') "V1" | v' == v -> Just true
    GoRecordFieldAccess (GoVar v') "V1" | v' == v -> Just true
    GoPrefixOp "!" (GoStructAccess (GoVar v') "V1") | v' == v -> Just false
    GoPrefixOp "!" (GoSelector (GoVar v') "V1") | v' == v -> Just false
    GoPrefixOp "!" (GoRecordFieldAccess (GoVar v') "V1") | v' == v -> Just false
    GoRaw r ->
      let t = String.trim r.text
      in
        if t == (v <> ".V1") || t == ("(" <> v <> ".V1)") then Just true
        else if t == ("!" <> v <> ".V1") || t == ("(!" <> v <> ".V1)") then Just false
        else Nothing
    _ -> Nothing

  rawOnlyFieldV0V1 :: String -> String -> Boolean
  rawOnlyFieldV0V1 v text =
    let
      vLen = CU.length v
      tLen = CU.length text
      isIdCh c =
        (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
      goPos pos
        | pos + vLen > tLen = true
        | CU.take vLen (CU.drop pos text) == v =
            let
              beforeOk = pos == 0 || case CU.charAt (pos - 1) text of
                Just c -> not (isIdCh c)
                Nothing -> true
              afterCh = CU.charAt (pos + vLen) text
              afterOk = case afterCh of
                Just c -> not (isIdCh c)
                Nothing -> true
            in
              if beforeOk && afterOk then
                let suffix = CU.drop (pos + vLen) text
                in
                  if CU.take 3 suffix == ".V0" || CU.take 3 suffix == ".V1" then
                    case CU.charAt 3 suffix of
                      Just c | isIdCh c -> false
                      _ -> goPos (pos + vLen + 3)
                  else false
              else goPos (pos + 1)
        | otherwise = goPos (pos + 1)
    in goPos 0

  onlyFieldV0V1Use :: String -> GoExpr -> Boolean
  onlyFieldV0V1Use v = check
    where
    check = case _ of
      GoVar v' -> v' /= v
      GoStructAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoSelector (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoRecordFieldAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoMutate "_" (GoVar v') | v' == v -> true
      GoRaw r ->
        let t = String.trim r.text
        in t == ("_ = " <> v) || rawOnlyFieldV0V1 v r.text
      GoBlock ss -> Array.all check ss
      GoFor _ ss -> Array.all check ss
      GoForRange h ss -> not (containsIdent v h) && Array.all check ss
      GoIfElse c y n -> check c && Array.all check y && Array.all check n
      GoFuncBlock ps ss _ ->
        if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss
      GoFuncLit ps ss e _ ->
        if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss && check e
      GoCall fn args -> check fn && Array.all check args
      GoTypeApply fn _ -> check fn
      GoSelector o _ -> check o
      GoStructAccess o _ -> check o
      GoRecordAccess o _ -> check o
      GoRecordFieldAccess o _ -> check o
      GoRecordAccessStatic o _ _ -> check o
      GoReturn e -> check e
      GoAssign lhs e -> lhs /= v && check e
      GoMutate lhs e -> not (containsIdent v lhs) && check e
      GoRecordDict _ ps -> Array.all (check <<< snd) ps
      GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
      GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
      GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
      GoIIFE bv e b -> check e && (bv == v || check b)
      GoLetRec bs b -> Array.all (check <<< snd) bs && check b
      GoConstructor _ _ _ args -> Array.all check args
      GoConstructorDict _ args -> Array.all check args
      GoConstructorAccess o _ _ _ _ -> check o
      GoBranch arms def -> Array.all (\(Tuple c t) -> check c && check t) arms && check def
      GoBinOp _ l r -> check l && check r
      GoPrefixOp _ e -> check e
      GoTypeAssertion e _ -> check e
      GoIndex e i -> check e && check i
      GoBoxStructPointer _ e -> check e
      GoBoxIntArray e -> check e
      GoUnboxIntArray e -> check e
      GoFreshFilterArray e -> check e
      GoStructValue _ _ args -> Array.all check args
      _ -> true

  -- Walk statements in `hit` branch, replacing matching `OrdMapInsert{Int,Str}Typed(k, newV, m, boxV)`
  -- before any invalidating operation on `m` or `k`.
  rewriteHitStmts
    :: String -> String -> String -> String -> GoExpr -> Set String
    -> Array GoExpr
    -> Maybe { stmts :: Array GoExpr, changed :: Boolean }
  rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars stmts =
    let
      r = step 0 false false []
    in Just { stmts: r.acc, changed: r.changed }
    where
    step idx inv ch acc
      | idx >= Array.length stmts = { acc, changed: ch }
      | otherwise = case Array.index stmts idx of
          Nothing -> { acc, changed: ch }
          Just s ->
            if inv then step (idx + 1) true ch (Array.snoc acc s)
            else
              let r = rwStmt s
              in step (idx + 1) r.inv (ch || r.ch) (Array.snoc acc r.stmt)

    rwStmt :: GoExpr -> { stmt :: GoExpr, inv :: Boolean, ch :: Boolean }
    rwStmt = case _ of
      GoReturn e ->
        let r = rwExpr e
        in { stmt: GoReturn r.expr, inv: true, ch: r.ch }
      GoAssign lhs e ->
        let
          r = rwExpr e
          inv' = r.inv || Set.member lhs kmVars
        in { stmt: GoAssign lhs r.expr, inv: inv', ch: r.ch }
      GoMutate lhs e ->
        let
          r = rwExpr e
          inv' = r.inv || Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars)
        in { stmt: GoMutate lhs r.expr, inv: inv', ch: r.ch }
      GoBlock ss ->
        case rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars ss of
          Just r -> { stmt: GoBlock r.stmts, inv: true, ch: r.changed }
          Nothing -> { stmt: GoBlock ss, inv: true, ch: false }
      GoIfElse c y n ->
        let
          rc = rwExpr c
        in
          if rc.inv then { stmt: GoIfElse rc.expr y n, inv: true, ch: rc.ch }
          else
            let
              ry = fromMaybe { stmts: y, changed: false } (rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars y)
              rn = fromMaybe { stmts: n, changed: false } (rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars n)
            in { stmt: GoIfElse rc.expr ry.stmts rn.stmts, inv: true, ch: rc.ch || ry.changed || rn.changed }
      other ->
        { stmt: other, inv: exprMayMutateMap mStr kmVars other, ch: false }

    isResV0 = case _ of
      GoStructAccess (GoVar v) "V0" | v == resVar -> true
      GoSelector (GoVar v) "V0" | v == resVar -> true
      GoRecordFieldAccess (GoVar v) "V0" | v == resVar -> true
      GoRaw { text } ->
        let t = String.trim text
        in t == (resVar <> ".V0") || t == ("(" <> resVar <> ".V0)")
      _ -> false

    isSnocFnName n =
      n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0

    matchSnocResV0 = case _ of
      GoCall (GoRef ref) [ sliceArg, elemArg ]
        | isResV0 sliceArg && isSnocFnName (refName ref) ->
            Just elemArg
      GoCall (GoVar n) [ sliceArg, elemArg ]
        | isResV0 sliceArg && isSnocFnName n ->
            Just elemArg
      _ -> Nothing

    buildSlotWriteStmts newVal = case newVal of
      GoRecordUpdateNative _ base updates | isResV0 base && not (Array.null updates) ->
        if Array.length updates == 1 then
          case Array.head updates of
            Just (Tuple f e) -> [ GoMutate (resVar <> ".V2." <> normField f) e ]
            Nothing -> [ GoMutate ("*" <> resVar <> ".V2") newVal ]
        else
          let
            indexed = Array.mapWithIndex Tuple updates
            assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__omf_" <> show i) e) indexed
            muts = map (\(Tuple i (Tuple f _)) -> GoMutate (resVar <> ".V2." <> normField f) (GoVar ("__omf_" <> show i))) indexed
          in assigns <> muts
      _ | uniqueSliceOrdMaps, Just elemArg <- matchSnocResV0 newVal ->
        [ GoIfElse
            (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapIsFreshOwned") [ mapExpr ])
            [ GoMutate ("*" <> resVar <> ".V2") (GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoStructAccess (GoVar resVar) "V0", elemArg ]) ]
            [ GoMutate ("*" <> resVar <> ".V2") newVal ]
        ]
      _ ->
        [ GoMutate ("*" <> resVar <> ".V2") newVal ]

    rwExpr :: GoExpr -> { expr :: GoExpr, inv :: Boolean, ch :: Boolean }
    rwExpr expr = case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ]
        | fnName == insertHelper
        , printGoExpr kArg == kStr
        , printGoExpr mArg == mStr
        , not (exprMayMutateMap mStr kmVars newVal) ->
            let
              inPlaceIIFE = GoCall
                (GoFuncBlock []
                  [ GoIfElse
                      (GoBinOp "!=" (GoStructAccess (GoVar resVar) "V2") (rawGo "nil"))
                      (buildSlotWriteStmts newVal <> [ GoReturn mapExpr ])
                      []
                  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ])
                  ]
                  TypeValue)
                []
            in { expr: inPlaceIIFE, inv: false, ch: true }
      GoCall
        (GoFuncBlock [ Tuple _ _, Tuple "_v" _, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped") _) ]
          TypeValue)
        [ kArg, newVal, mArg ]
        | insertHelper == "OrdMapInsertTupleIntIntTyped"
        , printGoExpr kArg == kStr
        , printGoExpr mArg == mStr
        , not (exprMayMutateMap mStr kmVars newVal) ->
            let
              inPlaceIIFE = GoCall
                (GoFuncBlock []
                  [ GoIfElse
                      (GoBinOp "!=" (GoStructAccess (GoVar resVar) "V2") (rawGo "nil"))
                      (buildSlotWriteStmts newVal <> [ GoReturn mapExpr ])
                      []
                  , GoReturn expr
                  ]
                  TypeValue)
                []
            in { expr: inPlaceIIFE, inv: false, ch: true }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rwExpr o
          rp = rwPairs ro.inv ro.ch ps
        in { expr: GoRecordUpdateNative ty ro.expr rp.pairs, inv: rp.inv, ch: rp.ch }
      GoRecordDict ty ps ->
        let rp = rwPairs false false ps
        in { expr: GoRecordDict ty rp.pairs, inv: rp.inv, ch: rp.ch }
      GoStructValue n tys args ->
        let ra = rwArgs false false args
        in { expr: GoStructValue n tys ra.args, inv: ra.inv, ch: ra.ch }
      GoConstructor n sym tys args ->
        let ra = rwArgs false false args
        in { expr: GoConstructor n sym tys ra.args, inv: ra.inv, ch: ra.ch }
      GoFuncBlock ps ss ty ->
        -- Zero-arg IIFE (like record update/clone blocks)
        if Array.null ps then
          case rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars ss of
            Just r -> { expr: GoFuncBlock ps r.stmts ty, inv: true, ch: r.changed }
            Nothing -> { expr, inv: true, ch: false }
        else { expr, inv: false, ch: false }
      GoCall (GoFuncBlock [] ss ty) [] ->
        case rewriteHitStmts resVar insertHelper kStr mStr mapExpr kmVars ss of
          Just r -> { expr: GoCall (GoFuncBlock [] r.stmts ty) [], inv: true, ch: r.changed }
          Nothing -> { expr, inv: true, ch: false }
      other ->
        { expr: other, inv: exprMayMutateMap mStr kmVars other, ch: false }

    rwPairs inv0 ch0 ps = goP 0 inv0 ch0 []
      where
      goP i inv ch acc
        | i >= Array.length ps = { pairs: acc, inv, ch }
        | otherwise = case Array.index ps i of
            Nothing -> { pairs: acc, inv, ch }
            Just (Tuple f e) ->
              if inv then goP (i + 1) true ch (Array.snoc acc (Tuple f e))
              else
                let r = rwExpr e
                in goP (i + 1) r.inv (ch || r.ch) (Array.snoc acc (Tuple f r.expr))

    rwArgs inv0 ch0 args = goA 0 inv0 ch0 []
      where
      goA i inv ch acc
        | i >= Array.length args = { args: acc, inv, ch }
        | otherwise = case Array.index args i of
            Nothing -> { args: acc, inv, ch }
            Just e ->
              if inv then goA (i + 1) true ch (Array.snoc acc e)
              else
                let r = rwExpr e
                in goA (i + 1) r.inv (ch || r.ch) (Array.snoc acc r.expr)

isPureKeyOrMapExpr :: GoExpr -> Boolean
isPureKeyOrMapExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoSelector o _ -> isPureKeyOrMapExpr o
  GoStructAccess o _ -> isPureKeyOrMapExpr o
  GoRecordAccess o _ -> isPureKeyOrMapExpr o
  GoRecordFieldAccess o _ -> isPureKeyOrMapExpr o
  GoConstructorAccess o _ _ _ _ -> isPureKeyOrMapExpr o
  _ -> false

collectExprVars :: GoExpr -> Set String
collectExprVars = case _ of
  GoVar v -> Set.singleton v
  GoSelector o _ -> collectExprVars o
  GoStructAccess o _ -> collectExprVars o
  GoRecordAccess o _ -> collectExprVars o
  GoRecordFieldAccess o _ -> collectExprVars o
  GoConstructorAccess o _ _ _ _ -> collectExprVars o
  _ -> Set.empty

isTotalPureExpr :: GoExpr -> Boolean
isTotalPureExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoSelector o _ -> isTotalPureExpr o
  GoStructAccess o _ -> isTotalPureExpr o
  GoRecordAccess o _ -> isTotalPureExpr o
  GoRecordFieldAccess o _ -> isTotalPureExpr o
  GoBinOp op l r -> op /= "/" && op /= "%" && isTotalPureExpr l && isTotalPureExpr r
  GoPrefixOp _ e -> isTotalPureExpr e
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
    Array.elem fn [ "Int", "Float", "Bool", "Str", "IntAdd", "IntSub", "IntMul", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ]
      && Array.all isTotalPureExpr args
  GoCall (GoVar fn) args ->
    (fn == "int64" || fn == "int32" || fn == "float64" || fn == "max" || fn == "min") && Array.all isTotalPureExpr args
  GoRecordDict _ ps -> Array.all (isTotalPureExpr <<< snd) ps
  GoStructValue _ _ args -> Array.all isTotalPureExpr args
  _ -> false

exprMayMutateMap :: String -> Set String -> GoExpr -> Boolean
exprMayMutateMap mStr kmVars = check
  where
  check = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      let
        isMut = Array.elem fn
          [ "OrdMapInsertInt", "OrdMapInsertIntTyped", "OrdMapDeleteInt"
          , "OrdMapInsertStr", "OrdMapInsertStrTyped", "OrdMapDeleteStr"
          , "OrdMapInsertTupleIntInt", "OrdMapInsertTupleIntIntLazy", "OrdMapInsertTupleIntIntTyped", "OrdMapDeleteTupleIntInt"
          , "OrdMapInsertNum", "OrdMapDeleteNum", "OrdMapInsertCmp", "OrdMapDeleteCmp"
          , "OrdMapEnterOwned", "OrdMapSealOwned", "OrdMapInsertStrIfAbsent"
          ]
      in (isMut && Array.any (\a -> printGoExpr a == mStr) args) || Array.any check args
    GoCall (GoVar fn) args ->
      if fn == "int64" || fn == "int32" || fn == "float64" || fn == "len" || fn == "max" || fn == "min" then
        Array.any check args
      else
        -- Unknown function call receiving the map or its container could mutate it
        Array.any (exprMentionsAny kmVars) args || Array.any check args
    GoCall fn args -> check fn || Array.any check args
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars) || check rhs
    GoAssign _ e -> check e
    GoReturn e -> check e
    GoBlock ss -> Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoRecordDict _ ps -> Array.any (check <<< snd) ps
    GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
    GoStructValue _ _ args -> Array.any check args
    GoConstructor _ _ _ args -> Array.any check args
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoRaw r -> Array.any (\v -> containsIdent v r.text) (Array.fromFoldable kmVars)
    _ -> false

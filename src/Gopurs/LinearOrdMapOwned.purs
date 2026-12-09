module Gopurs.LinearOrdMapOwned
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
import Gopurs.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.GoSymbol (GoReference(..))
import Gopurs.Printer (printGoExpr)
import Gopurs.SlabLoops as SlabLoops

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
    env = { allowed, mutatesMap }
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
  scrutinee <- case Array.index arr startIdx, Array.index arr (startIdx + 1) of
    Just (GoRaw r1), Just (GoRaw r2)
      | Just rest <- String.stripPrefix (Pattern "if ") r1.text
      , Just sc <- String.stripSuffix (Pattern ".Type == 9 {") rest
      , r2.text == "switch " <> sc <> ".IntVal {" ->
          Just sc
    _, _ -> Nothing
  -- Find matching `} }` at depth 0
  let
    findClose i depth = case Array.index arr i of
      Nothing -> Nothing
      Just (GoRaw r)
        | String.contains (Pattern ".Type == 9 {") r.text -> findClose (i + 1) (depth + 1)
        | r.text == "} }" ->
            if depth == 0 then Just i else findClose (i + 1) (depth - 1)
      Just _ -> findClose (i + 1) depth
  closeIdx <- findClose (startIdx + 2) 0
  let
    switchInner = Array.slice (startIdx + 2) closeIdx arr
    splitCases = goSplit 0 0 Nothing []
    goSplit i depth curArm acc
      | i >= Array.length switchInner =
          case curArm of
            Just stmts -> Just (Array.snoc acc stmts)
            Nothing -> Just acc
      | otherwise = case Array.index switchInner i of
          Nothing -> Nothing
          Just (GoRaw r)
            | String.contains (Pattern ".Type == 9 {") r.text ->
                goSplit (i + 1) (depth + 1) (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | r.text == "} }" ->
                goSplit (i + 1) (depth - 1) (map (\s -> Array.snoc s (GoRaw r)) curArm) acc
            | depth == 0 && String.indexOf (Pattern "case ") r.text == Just 0 && String.stripSuffix (Pattern ":") r.text /= Nothing ->
                let acc' = case curArm of
                      Just stmts -> Array.snoc acc stmts
                      Nothing -> acc
                in goSplit (i + 1) 0 (Just []) acc'
          Just stmt ->
            goSplit (i + 1) depth (map (\s -> Array.snoc s stmt) curArm) acc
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
      body2 = fuseConcatMemberExpr (rewriteExpr env body1)
    in GoFunctionDecl (fn { body = body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = fuseConcatMemberExpr (rewriteExpr env b.expression) })
  GoInitDecl sym expr ->
    GoInitDecl sym (fuseConcatMemberExpr (rewriteExpr env expr))
  other -> other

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

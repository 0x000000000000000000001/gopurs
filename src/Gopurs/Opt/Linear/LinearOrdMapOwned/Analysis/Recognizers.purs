module Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis.Recognizers
  ( BranchArm
  , checkPureExpr
  , exprMentionsAny
  , extractAtom
  , extractBranchGroup
  , extractRawLoopIterBinding
  , extractSwitchGroup
  , extractVarDeclLhs
  , isReadOnlyDataMapWorker
  , isReadOnlyOrdMapFn
  , isRuntimeFailExpr
  , matchMutatorMapIIFE
  , matchReadOnlyMapIIFE
  , ordMapMutatorMapArgIdx
  , ordMapReadMapArgIdx
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, normField, takeBracedGroup)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types
  ( LinAtom(..)
  , LinState
  , Slot(..)
  , SlotKey
  , appendAtomPath
  , atomOverlapsAny
  , calleeName
  , trackedVars
  )

type BranchArm =
  { condStmts :: Array GoExpr
  , mbCond :: Maybe GoExpr
  , body :: Array GoExpr
  }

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

-- Extract a bare variable or nested struct/record/constructor field path atom.
extractAtom :: GoExpr -> Maybe LinAtom
extractAtom = case _ of
  GoVar v -> Just (LinVar v)
  GoRecordFieldAccess base f -> map (\a -> appendAtomPath a [ normField f ]) (extractAtom base)
  GoSelector base f -> map (\a -> appendAtomPath a [ normField f ]) (extractAtom base)
  GoStructAccess base f -> map (\a -> appendAtomPath a [ normField f ]) (extractAtom base)
  GoConstructorAccess base _ _ idx _ -> map (\a -> appendAtomPath a [ "V" <> show idx ]) (extractAtom base)
  _ -> Nothing

-- Check whether an expression mentions any variable in `vars` at all.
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

extractVarDeclLhs :: String -> Maybe String
extractVarDeclLhs lhs =
  case String.stripPrefix (Pattern "var ") lhs of
    Just rest -> Array.head (String.split (Pattern " ") rest)
    Nothing -> Nothing

-- Verify an expression that must NOT mutate or escape any tracked atom.
-- Unrelated fields of a tracked record variable (e.g. `st.P_tick` when tracking
-- `st.P_byKey`, or `b.P_dag.P_dependencies` when tracking `b.P_dag.P_nodes`)
-- are always safe to read even if the tracked path is dead.
checkPureExpr :: Set SlotKey -> LinState -> GoExpr -> Boolean
checkPureExpr readOnlySlots st expr =
  let tVars = trackedVars st
  in
    if not (exprMentionsAny tVars expr) then true
    else case extractAtom expr of
      Just atom ->
        not (atomOverlapsAny atom st.live || atomOverlapsAny atom st.dead)
      Nothing -> case expr of
        GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
          | Just mapIdx <- ordMapReadMapArgIdx fnName (Array.length args) ->
              Array.all
                (\(Tuple i a) ->
                  if i == mapIdx then
                    case extractAtom a of
                      Just atom | Set.member atom st.live -> true
                      _ -> checkPureExpr readOnlySlots st a
                  else checkPureExpr readOnlySlots st a)
                (Array.mapWithIndex Tuple args)
        GoCall fnExpr args
          | Just fnName <- calleeName fnExpr ->
              let
                isKnownReadOnlySingle = Array.length args == 1 && isReadOnlyDataMapWorker fnName 1
                argOk (Tuple i a) =
                  if isKnownReadOnlySingle && i == 0 then
                    case extractAtom a of
                      Just atom | Set.member atom st.live -> true
                      _ -> checkPureExpr readOnlySlots st a
                  else if isReadOnlyCallArg readOnlySlots st fnName i a then
                    true
                  else
                    checkPureExpr readOnlySlots st a
              in
                Array.all argOk (Array.mapWithIndex Tuple args)
        GoCall (GoFuncLit [] fnBody fnRet _) [] ->
          checkPureBlock readOnlySlots st fnBody (Just fnRet)
        GoCall (GoFuncBlock [] fnBody _) [] ->
          checkPureBlock readOnlySlots st fnBody Nothing
        GoCall (GoFuncLit fnParams fnBody fnRet _) args
          | Array.length fnParams == Array.length args ->
              case matchReadOnlyMapIIFE tVars fnParams fnBody (Just fnRet) of
                Just mIdx ->
                  Array.all
                    (\(Tuple i a) ->
                      if i == mIdx then
                        case extractAtom a of
                          Just atom | Set.member atom st.live -> true
                          _ -> checkPureExpr readOnlySlots st a
                      else checkPureExpr readOnlySlots st a)
                    (Array.mapWithIndex Tuple args)
                Nothing ->
                  let
                    paramNames = Set.fromFoldable (map fst fnParams)
                    outer = Set.difference tVars paramNames
                  in not (Array.any (exprMentionsAny outer) fnBody)
                    && not (exprMentionsAny outer fnRet)
                    && Array.all (checkPureExpr readOnlySlots st) args
        GoCall (GoFuncBlock fnParams fnBody _) args
          | Array.length fnParams == Array.length args ->
              case matchReadOnlyMapIIFE tVars fnParams fnBody Nothing of
                Just mIdx ->
                  Array.all
                    (\(Tuple i a) ->
                      if i == mIdx then
                        case extractAtom a of
                          Just atom | Set.member atom st.live -> true
                          _ -> checkPureExpr readOnlySlots st a
                      else checkPureExpr readOnlySlots st a)
                    (Array.mapWithIndex Tuple args)
                Nothing ->
                  let
                    paramNames = Set.fromFoldable (map fst fnParams)
                    outer = Set.difference tVars paramNames
                  in not (Array.any (exprMentionsAny outer) fnBody)
                    && Array.all (checkPureExpr readOnlySlots st) args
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
        other -> allGoExprChildren (checkPureExpr readOnlySlots st) other

isReadOnlyCallArg :: Set SlotKey -> LinState -> String -> Int -> GoExpr -> Boolean
isReadOnlyCallArg readOnlySlots st fnName paramIdx arg = case extractAtom arg of
  Nothing -> false
  Just atom ->
    if atomOverlapsAny atom st.dead then false
    else if Set.member { fnName, paramIdx, slot: BareSlot } readOnlySlots && Set.member atom st.live then
      true
    else
      Array.any
        (\liveAtom ->
          case liveAtom of
            LinFieldPath lv lpath | lv == (case atom of
              LinVar v -> v
              LinFieldPath v _ -> v) ->
              let
                ap = case atom of
                  LinVar _ -> []
                  LinFieldPath _ p -> p
                apLen = Array.length ap
              in
                apLen < Array.length lpath
                  && Array.take apLen lpath == ap
                  && Set.member { fnName, paramIdx, slot: FieldPath (Array.drop apLen lpath) } readOnlySlots
            _ -> false)
        (Array.fromFoldable st.live)

-- Verify a synchronous zero-arg IIFE body does not mutate, alias, or escape
-- any tracked atom (only reading disjoint fields or live read-only OrdMap ops).
checkPureBlock :: Set SlotKey -> LinState -> Array GoExpr -> Maybe GoExpr -> Boolean
checkPureBlock readOnlySlots st body mbRet =
  let
    tVars = trackedVars st
    tVarsArr = Array.fromFoldable tVars
    checkStmt = case _ of
      GoAssign lhs rhs -> not (Set.member lhs tVars) && checkPureExpr readOnlySlots st rhs
      GoMutate "_" rhs -> checkPureExpr readOnlySlots st rhs
      GoMutate lhs rhs -> not (Array.any (\v -> containsIdent v lhs) tVarsArr) && checkPureExpr readOnlySlots st rhs
      GoReturn e -> checkPureExpr readOnlySlots st e
      GoBlock ss -> Array.all checkStmt ss
      GoIfElse c y n -> checkPureExpr readOnlySlots st c && Array.all checkStmt y && Array.all checkStmt n
      GoFor _ ss -> Array.all checkStmt ss
      GoForRange hdr ss -> not (Array.any (\v -> containsIdent v hdr) tVarsArr) && Array.all checkStmt ss
      GoRaw r -> not (Array.any (\v -> containsIdent v r.text) tVarsArr)
      other -> checkPureExpr readOnlySlots st other
    retOk = case mbRet of
      Just r -> checkPureExpr readOnlySlots st r
      Nothing -> true
  in
    Array.all checkStmt body && retOk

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
      Just { scrutinee, arms: rawArms, defBody: [], nextIdx: closeIdx + 1 }

module Gopurs.Opt.Linear.LinearLoopSlices
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, exprMentionsIdent, isSimpleIdent, mapGoExprChildren, normField, takeBracedGroup)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Fail-closed linear owned-slice optimization for pure TCO loops.
-- |
-- | When a pure TCO `for` loop threads a typed slice `[]T` (directly or inside
-- | a closed record field `st.P_f`) that never escapes the function:
-- |   1. Clone the slice once on loop entry before the `for` loop so the loop
-- |      uniquely owns its private backing array and never mutates caller data.
-- |   2. Length-preserving pure pointwise `map` loops (`out := make([]T, len(vals))`
-- |      over an owned generation whose prior aliases are dead afterwards) update
-- |      in place (`out := vals`), eliminating per-iteration slice allocations.
-- |   3. Transactional `Maybe []T` traversals followed by a rollback merge
-- |      (`if res.V1 { use res.V0 } else { keep old }` where `old` is dead after
-- |      the merge) reuse a single loop-hoisted scratch buffer and swap buffers
-- |      only on success, preserving exact rollback semantics with zero
-- |      per-iteration allocations.

data LoopSlot
  = DirectSlice String GoType
  | RecordFieldSlice String String GoType

slotLoopVar :: LoopSlot -> String
slotLoopVar = case _ of
  DirectSlice v _ -> v
  RecordFieldSlice v _ _ -> v

slotElemType :: LoopSlot -> GoType
slotElemType = case _ of
  DirectSlice _ t -> t
  RecordFieldSlice _ _ t -> t

data TrackedKind
  = TrackedSlice Int
  | TrackedRec Int
  | TrackedMaybeSlice Int Int
  | TrackedMaybeRec Int Int

derive instance eqTrackedKind :: Eq TrackedKind

trackedGen :: TrackedKind -> Int
trackedGen = case _ of
  TrackedSlice g -> g
  TrackedRec g -> g
  TrackedMaybeSlice _ outG -> outG
  TrackedMaybeRec _ outG -> outG

type InPlaceMapStep =
  { stmtIdx :: Int
  , inputGen :: Int
  , outputGen :: Int
  }

type SingleFieldInfo =
  { fieldPath :: String
  , fieldGoTy :: GoType
  }

type TailSplitCollapse =
  { splitStart :: Int
  , resVar :: String
  , oldRecVar :: String
  , noStmts :: Array GoExpr
  }

type ScratchTraverseStep =
  { stmtIdx :: Int
  , inputGen :: Int
  , outputGen :: Int
  , mergedAt :: Maybe Int
  , liftInfo :: Maybe { liftStart :: Int, liftEnd :: Int, liftTmpVar :: String, resVar :: String, oldRecVar :: String, fieldName :: String }
  , mergeCollapse :: Maybe { liftStart :: Int, mergeEnd :: Int, resVar :: String, oldRecVar :: String, fieldName :: String, mergeTmpVar :: String }
  , tailSplitCollapse :: Maybe TailSplitCollapse
  , singleField :: Maybe SingleFieldInfo
  }

type FlowState =
  { env :: Map String TrackedKind
  , cleanLocals :: Set String
  , nextGen :: Int
  , inPlaceMaps :: Array InPlaceMapStep
  , scratchTraverses :: Array ScratchTraverseStep
  , loopBackEdge :: Maybe Int
  }

type ReadOnlyFns = Map String (Set Int)

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls =
  let
    readOnlyFns = collectReadOnlyParamFns decls
  in
    map (optimizeDecl readOnlyFns) decls

--------------------------------------------------------------------------------
-- 1. Same-Module Read-Only Parameter Summary
--------------------------------------------------------------------------------

-- A parameter `p` of a module-local function is proven read-only & non-escaping
-- when every occurrence of `p` (and any direct slice alias of `p` / `p.P_f`)
-- only iterates `range`, reads scalar fields, or discards `_ = p`, and never
-- escapes through returns, calls, closures, or mutations.
collectReadOnlyParamFns :: Array GoDecl -> ReadOnlyFns
collectReadOnlyParamFns decls =
  Map.fromFoldable $ Array.mapMaybe summarize decls
  where
  summarize = case _ of
    GoFunctionDecl fn ->
      let
        paramSet = Set.fromFoldable (map fst fn.params)
        normBody = TailReturnPass.optimizeWithParams paramSet fn.body
        goodParams = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple idx (Tuple pName pTy)) ->
            if isSimpleIdent pName && hasSliceType pTy && isReadOnlyParam pName normBody then
              Just idx
            else Nothing)
          (Array.mapWithIndex Tuple fn.params)
      in
        if Set.isEmpty goodParams then Nothing
        else Just (Tuple fn.name.name goodParams)
    _ -> Nothing

  hasSliceType = case _ of
    TypeNativeArray _ -> true
    TypeRecord fields -> Array.any (\(Tuple _ ft) -> case ft of
      TypeNativeArray _ -> true
      _ -> false) fields
    _ -> false

isReadOnlyParam :: String -> GoExpr -> Boolean
isReadOnlyParam param body = case body of
  GoBlock stmts -> checkStmts (Set.singleton param) stmts
  GoReturn (GoCall (GoFuncLit [] stmts ret _) []) ->
    checkStmts (Set.singleton param) (Array.snoc stmts (GoReturn ret))
  _ -> false
  where
  checkStmts tracked stmts =
    (foldl step { ok: true, tracked } stmts).ok
    where
    step acc stmt
      | not acc.ok = acc
      | otherwise = case stmt of
          GoRaw r | isDiscardOf acc.tracked r.text -> acc
          GoMutate "_" (GoVar v) | Set.member v acc.tracked -> acc
          GoAssign dst (GoVar v) | isSimpleIdent dst && Set.member v acc.tracked ->
            acc { tracked = Set.insert dst acc.tracked }
          GoAssign dst (GoRecordFieldAccess (GoVar v) _) | isSimpleIdent dst && Set.member v acc.tracked ->
            acc { tracked = Set.insert dst acc.tracked }
          GoForRange hdr loopBody ->
            case parseRangeHeader hdr of
              Just { idxVar, rangeVar, valVar }
                | Set.member rangeVar acc.tracked ->
                    case valVar of
                      Just v | v /= "_" ->
                        let
                          noTracked = Array.all (\s -> not (mentionsAny acc.tracked s)) loopBody
                          valSafe = checkElemStmts (Set.singleton v) loopBody
                        in acc { ok = noTracked && valSafe }
                      _ ->
                        -- Index-only range: allow leading `elem := &rangeVar[idxVar]` or `elem := rangeVar[idxVar]`,
                        -- then verify `rangeVar` never appears elsewhere and `elem` stays read-only.
                        case Array.uncons loopBody of
                          Just { head: GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar))), tail }
                            | isSimpleIdent elemVar && rVar == rangeVar && iVar == idxVar ->
                                let
                                  noTracked = Array.all (\s -> not (mentionsAny acc.tracked s)) tail
                                  valSafe = checkElemStmts (Set.singleton elemVar) tail
                                in acc { ok = noTracked && valSafe }
                          Just { head: GoAssign elemVar (GoIndex (GoVar rVar) (GoVar iVar)), tail }
                            | isSimpleIdent elemVar && rVar == rangeVar && iVar == idxVar ->
                                let
                                  noTracked = Array.all (\s -> not (mentionsAny acc.tracked s)) tail
                                  valSafe = checkElemStmts (Set.singleton elemVar) tail
                                in acc { ok = noTracked && valSafe }
                          _ ->
                            let noTracked = Array.all (\s -> not (mentionsAny acc.tracked s)) loopBody
                            in acc { ok = noTracked }
              _ ->
                if containsAnyIdent acc.tracked hdr || Array.any (mentionsAny acc.tracked) loopBody then
                  acc { ok = false }
                else acc
          _ ->
            if mentionsAny acc.tracked stmt then acc { ok = false }
            else acc

  isDiscardOf tracked text =
    case String.stripPrefix (Pattern "_ = ") (String.trim text) of
      Just v -> Set.member (String.trim v) tracked
      Nothing -> false

  checkElemStmts initElems ss =
    (foldl elemStep { ok: true, elems: initElems } ss).ok
    where
    elemStep acc stmt
      | not acc.ok = acc
      | otherwise = case stmt of
          GoAssign dst (GoVar v) | isSimpleIdent dst && Set.member v acc.elems ->
            acc { elems = Set.insert dst acc.elems }
          GoMutate "_" (GoVar v) | Set.member v acc.elems -> acc
          GoRaw r | isDiscardOf acc.elems r.text -> acc
          GoMutate _ rhs -> acc { ok = not (escapesAnyElem acc.elems rhs) }
          GoAssign _ rhs -> acc { ok = not (escapesAnyElem acc.elems rhs) }
          GoRaw r -> acc { ok = not (containsAnyIdent acc.elems r.text) }
          other -> acc { ok = not (mentionsAny acc.elems other) }

  escapesAnyElem elems expr =
    Array.any (\v -> escapesElem v expr) (Array.fromFoldable elems)

  escapesElem elemVar expr = case expr of
    GoVar v -> v == elemVar
    GoRecordFieldAccess (GoVar v) _ | v == elemVar -> false
    GoSelector (GoVar v) _ | v == elemVar -> false
    GoRecordFieldAccess inner _ -> escapesElem elemVar inner
    GoSelector inner _ -> escapesElem elemVar inner
    GoCall (GoVar fnName) [ arg ]
      | fnName == "int32" || fnName == "int64" || fnName == "uint32" || fnName == "uint64" || fnName == "float64" ->
          escapesElem elemVar arg
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args
      | fnName == "IntAdd" || fnName == "IntSub" || fnName == "IntMul" || fnName == "IntModPos64" ->
          Array.any (escapesElem elemVar) args
    GoBinOp _ l r -> escapesElem elemVar l || escapesElem elemVar r
    GoPrefixOp _ inner -> escapesElem elemVar inner
    GoInt _ -> false
    GoString _ -> false
    _ -> exprMentionsIdent elemVar expr

--------------------------------------------------------------------------------
-- 2. Per-Function TCO Loop Candidate Selection & Rewriting
--------------------------------------------------------------------------------

optimizeDecl :: ReadOnlyFns -> GoDecl -> GoDecl
optimizeDecl readOnlyFns = case _ of
  GoFunctionDecl fn ->
    let
      slots = collectLoopSlots fn.params
    in
      if Array.null slots then GoFunctionDecl fn
      else
        let
          paramSet = Set.fromFoldable (map fst fn.params)
          normBody = TailReturnPass.optimizeWithParams paramSet fn.body
          res = foldl
            (\acc (Tuple idx slot) -> case optimizeFunctionSlot readOnlyFns idx slot acc.body of
              Just b' -> { changed: true, body: b' }
              Nothing -> acc)
            { changed: false, body: normBody }
            (Array.mapWithIndex Tuple slots)
        in
          if res.changed then GoFunctionDecl (fn { body = res.body })
          else GoFunctionDecl fn
  other -> other

collectLoopSlots :: Array (Tuple String GoType) -> Array LoopSlot
collectLoopSlots params =
  Array.concatMap extract params
  where
  extract (Tuple pName pTy)
    | not (isSimpleIdent pName) = []
    | otherwise = case pTy of
        TypeNativeArray elemTy -> [ DirectSlice pName elemTy ]
        TypeRecord fields ->
          Array.mapMaybe
            (\(Tuple fName fTy) -> case fTy of
              TypeNativeArray elemTy -> Just (RecordFieldSlice pName fName elemTy)
              _ -> Nothing)
            fields
        _ -> []

optimizeFunctionSlot :: ReadOnlyFns -> Int -> LoopSlot -> GoExpr -> Maybe GoExpr
optimizeFunctionSlot readOnlyFns slotIdx slot body = do
  { prefix, loopLabel, loopStmts } <- splitOuterLoop body
  let loopVar = slotLoopVar slot
  if Array.any (exprMentionsIdent loopVar) prefix then Nothing
  else do
    { headerStmts, stepStmts, wrapStyle } <- splitLoopBody loopLabel loopStmts
    plan <- analyzeLoop readOnlyFns slot loopLabel headerStmts stepStmts
    let
      ownedVar = "__owned_slice_" <> show slotIdx
      scratchVar = "__scratch_slice_" <> show slotIdx
      scratchBufVar = "__scratch_buf_" <> show slotIdx
      scratchDecl = case Array.head plan.scratchTraverses of
        Nothing -> []
        Just sc -> case sc.singleField of
          Just sf ->
            if isPointerlessScalar sf.fieldGoTy then
              [ rawGo ("var " <> scratchBufVar <> " [32]" <> goTypeToStr sf.fieldGoTy)
              , rawGo ("var " <> scratchVar <> " " <> goTypeToStr (TypeNativeArray sf.fieldGoTy) <> " = " <> scratchBufVar <> "[:]")
              ]
            else
              [ rawGo ("var " <> scratchVar <> " " <> goTypeToStr (TypeNativeArray sf.fieldGoTy)) ]
          Nothing ->
            [ rawGo ("var " <> scratchVar <> " " <> goTypeToStr (TypeNativeArray (slotElemType slot))) ]
      entryStmts = buildEntryClone slot slotIdx ownedVar plan.escapesOnExit <> scratchDecl
      rewrittenStep = rewriteStepStmts scratchVar (slotElemType slot) plan stepStmts
      wrappedStep = case wrapStyle of
        WrapRawBraces -> [ rawGo "{" ] <> rewrittenStep <> [ rawGo "}" ]
        WrapGoBlock -> [ GoBlock rewrittenStep ]
        WrapFlat -> rewrittenStep
      newLoopStmts = headerStmts <> wrappedStep
    Just (GoBlock (prefix <> entryStmts <> [ GoFor loopLabel newLoopStmts ]))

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
    -- Match trailing balanced raw `{ stepStmts... }` emitted by ControlExprs.branch.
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
    Just (GoRaw { text: "}" }) -> case Array.unsnoc ss of
      Just { init } -> case findMatchingOpenBrace init of
        Just openIdx -> endsWithContinue lbl (Array.drop (openIdx + 1) init)
        Nothing -> false
      Nothing -> false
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
-- 3. Fail-Closed Ownership & Liveness Analysis
--------------------------------------------------------------------------------

type Plan =
  { inPlaceMaps :: Array InPlaceMapStep
  , scratchTraverses :: Array ScratchTraverseStep
  , escapesOnExit :: Boolean
  }

analyzeLoop :: ReadOnlyFns -> LoopSlot -> String -> Array GoExpr -> Array GoExpr -> Maybe Plan
analyzeLoop readOnlyFns slot _loopLabel headerStmts stepStmts = do
  let
    loopVar = slotLoopVar slot
    initKind = case slot of
      DirectSlice _ _ -> TrackedSlice 0
      RecordFieldSlice _ _ _ -> TrackedRec 0
    initEnv = Map.singleton loopVar initKind
  -- Process header statements (var aliases + early-return exit guards).
  envAfterHeader <- analyzeHeader readOnlyFns slot initEnv headerStmts
  let
    initState =
      { env: envAfterHeader
      , cleanLocals: Set.empty
      , nextGen: 1
      , inPlaceMaps: []
      , scratchTraverses: []
      , loopBackEdge: Nothing
      }
  finalState <- analyzeStepStmts readOnlyFns slot stepStmts initState
  -- Require a valid back-edge writing the final owned generation to loopVar,
  -- at least one optimization step, and at most one scratch traversal.
  _ <- finalState.loopBackEdge
  if Array.null finalState.inPlaceMaps && Array.null finalState.scratchTraverses then Nothing
  else if Array.length finalState.scratchTraverses > 1 then Nothing
  else do
    -- Every scratch traversal must have been rollback-merged.
    if Array.any (\st -> not (isJust st.mergedAt)) finalState.scratchTraverses then Nothing
    else do
      -- Verify exact liveness after each in-place map and each merged scratch swap.
      let
        mapsLiveOk = Array.all
          (\m -> deadAfterStmt loopVar finalState.env m.inputGen m.stmtIdx stepStmts)
          finalState.inPlaceMaps
        scratchLiveOk = Array.all
          (\sc -> case sc.mergedAt of
            Just mergeIdx ->
              deadAfterStmt loopVar finalState.env sc.inputGen mergeIdx stepStmts
                && noMaybeEscapeAfter loopVar finalState.env sc.inputGen sc.outputGen mergeIdx stepStmts
            Nothing -> false)
          finalState.scratchTraverses
      if mapsLiveOk && scratchLiveOk then
        let
          escapesOnExit = Array.any (headerReturnMentions (Map.keys envAfterHeader)) headerStmts
        in
          Just { inPlaceMaps: finalState.inPlaceMaps, scratchTraverses: finalState.scratchTraverses, escapesOnExit }
      else Nothing
  where
  headerReturnMentions tracked = case _ of
    GoReturn e -> mentionsAny tracked e
    GoIfElse _ y n -> Array.any (headerReturnMentions tracked) y || Array.any (headerReturnMentions tracked) n
    GoBlock ss -> Array.any (headerReturnMentions tracked) ss
    _ -> false

analyzeHeader :: ReadOnlyFns -> LoopSlot -> Map String TrackedKind -> Array GoExpr -> Maybe (Map String TrackedKind)
analyzeHeader readOnlyFns slot initEnv stmts = go 0 initEnv
  where
  n = Array.length stmts

  go i env
    | i >= n = Just env
    | Just { inner, nextIdx } <- takeBracedGroup i stmts =
        case inner of
          [ GoIfElse cond [ GoReturn retExpr ] [] ]
            | exprIsReadOnly readOnlyFns slot env cond && exitReturnOk env retExpr ->
                go nextIdx env
          _ -> Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Just env
        Just stmt -> case stepStmt env stmt of
          Just env' -> go (i + 1) env'
          Nothing -> Nothing

  stepStmt env = case _ of
    GoIfElse (GoRaw { text: "false" }) [ GoContinue _ ] [] -> Just env
    GoMutate lhs (GoVar rhs)
      | Just dst <- parseVarDeclLhs lhs ->
          case Map.lookup rhs env of
            Just kind -> Just (Map.insert dst kind env)
            Nothing -> if containsAnyIdent (Map.keys env) lhs then Nothing else Just env
    GoRaw r
      | Just { dst, rhs } <- parseVarInitDecl r.text ->
          case Map.lookup rhs env of
            Just kind -> Just (Map.insert dst kind env)
            Nothing -> if containsAnyIdent (Map.keys env) r.text then Nothing else Just env
      | isDiscardStmt env r.text -> Just env
      | containsAnyIdent (Map.keys env) r.text -> Nothing
      | otherwise -> Just env
    GoMutate "_" (GoVar v) | Map.member v env -> Just env
    GoBlock [ GoIfElse cond [ GoReturn retExpr ] [] ] ->
      if exprIsReadOnly readOnlyFns slot env cond && exitReturnOk env retExpr then Just env
      else Nothing
    GoIfElse cond [ GoReturn retExpr ] [] ->
      if exprIsReadOnly readOnlyFns slot env cond && exitReturnOk env retExpr then Just env
      else Nothing
    other ->
      if mentionsAny (Map.keys env) other then Nothing
      else Just env

  parseVarDeclLhs lhs = do
    rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
    spaceIdx <- String.indexOf (Pattern " ") rest
    let dst = String.trim (String.take spaceIdx rest)
    if isSimpleIdent dst then Just dst else Nothing

  -- Returning a value that doesn't reference the tracked slice, or returning the
  -- owned generation-0 loop value itself on loop exit, is safe (entry clone
  -- already separated it from the caller, and scratch is disjoint).
  exitReturnOk env = case _ of
    GoVar v -> case Map.lookup v env of
      Nothing -> true
      Just (TrackedSlice 0) -> true
      Just (TrackedRec 0) -> true
      _ -> false
    other -> exprIsReadOnly readOnlyFns slot env other

analyzeStepStmts :: ReadOnlyFns -> LoopSlot -> Array GoExpr -> FlowState -> Maybe FlowState
analyzeStepStmts readOnlyFns slot stmts initState = go 0 initState
  where
  n = Array.length stmts

  go idx st
    | idx >= n = Just st
    | otherwise = case Array.index stmts idx of
        Nothing -> Just st
        Just stmt ->
          -- 1. Check trailing tail-split Maybe rollback continuation
          --    `{ if mb.V1 { ...; loopVar = upd; continue } } { ...; loopVar = old; continue }`.
          case tryTailSplitRollback readOnlyFns slot stmts idx st of
            Just finalSt -> Just finalSt
            Nothing ->
              -- 2. Check multi-statement branch blocks (`var __t ...; { if ... }; ...; end_branch_...:`).
              case tryBranchGroup readOnlyFns slot stmts idx st of
                Just { nextIdx, nextState } -> go nextIdx nextState
                Nothing -> case stepSingle readOnlyFns slot idx stmt st of
                  Just st' -> go (idx + 1) st'
                  Nothing -> Nothing

-- Handle a trailing tail-split Maybe rollback branch where PBO floated the
-- recursive tail call into both arms of `case traverseMaybe of Just ... -> ...; Nothing -> ...`.
tryTailSplitRollback
  :: ReadOnlyFns
  -> LoopSlot
  -> Array GoExpr
  -> Int
  -> FlowState
  -> Maybe FlowState
tryTailSplitRollback readOnlyFns slot stmts idx st = do
  let n = Array.length stmts
  { inner: yesGroup, nextIdx: midIdx } <- takeBracedGroup idx stmts
  { inner: noStmts, nextIdx: endIdx } <- takeBracedGroup midIdx stmts
  if endIdx /= n then Nothing
  else case yesGroup of
    [ GoIfElse cond yesStmts [] ] -> do
      mbVar <- matchSelectorField "V1" cond
      let loopVar = slotLoopVar slot
      Tuple inG outG <- case Map.lookup mbVar st.env of
        Just (TrackedMaybeSlice g1 g2) -> Just (Tuple g1 g2)
        Just (TrackedMaybeRec g1 g2) -> Just (Tuple g1 g2)
        _ -> Nothing
      let mergedGen = st.nextGen
      -- Validate yesStmts: must bind/produce the updated value from mbVar.V0,
      -- assign it to loopVar, perform only read-only work on it, never mention
      -- mbVar again, and end with GoContinue.
      yesInfo <- checkTailYesArm readOnlyFns slot loopVar mbVar inG mergedGen st.env yesStmts
      -- Validate noStmts: must not reference mbVar, assign an `inG` value to
      -- loopVar, perform only read-only work, and end with GoContinue.
      noOk <- checkTailNoArm readOnlyFns slot loopVar mbVar inG st.env noStmts
      if yesInfo.ok && noOk then
        let
          collapseInfo = case yesInfo.oldRecVar of
            Just oldRecVar
              | stmtsAlphaEq (Map.singleton yesInfo.updVar oldRecVar) yesInfo.yesRest noStmts ->
                  Just { splitStart: idx, resVar: mbVar, oldRecVar, noStmts }
            _ -> Nothing
          updatedTraverses = map
            (\sc -> if sc.inputGen == inG && sc.outputGen == outG && sc.mergedAt == Nothing then
              sc { mergedAt = Just (n - 1), tailSplitCollapse = collapseInfo }
            else sc)
            st.scratchTraverses
        in
          Just (st
            { nextGen = mergedGen + 1
            , scratchTraverses = updatedTraverses
            , loopBackEdge = Just mergedGen
            })
      else Nothing
    _ -> Nothing

checkTailYesArm
  :: ReadOnlyFns
  -> LoopSlot
  -> String
  -> String
  -> Int
  -> Int
  -> Map String TrackedKind
  -> Array GoExpr
  -> Maybe { ok :: Boolean, updVar :: String, oldRecVar :: Maybe String, yesRest :: Array GoExpr }
checkTailYesArm readOnlyFns slot loopVar mbVar inG mergedGen baseEnv yesStmts = do
  { init: bodyStmts, last } <- Array.unsnoc yesStmts
  case last of
    GoContinue _ -> do
      { yesEnv, updVar, oldRecVar, restStmts } <- case slot, Array.uncons bodyStmts of
        RecordFieldSlice _ fieldName _, Just { head: GoAssign updVar (GoRecordUpdateNative _ (GoVar oldRec) [ Tuple updField valExpr ]), tail }
          | isSimpleIdent updVar
          , normField updField == normField fieldName
          , matchSelectorField "V0" valExpr == Just mbVar
          , Map.lookup oldRec baseEnv == Just (TrackedRec inG) ->
              Just { yesEnv: Map.insert updVar (TrackedRec mergedGen) baseEnv, updVar, oldRecVar: Just oldRec, restStmts: tail }
        RecordFieldSlice _ _ _, Just { head: GoAssign updVar valExpr, tail }
          | isSimpleIdent updVar
          , matchSelectorField "V0" valExpr == Just mbVar
          , Just (TrackedMaybeRec _ _) <- Map.lookup mbVar baseEnv ->
              Just { yesEnv: Map.insert updVar (TrackedRec mergedGen) baseEnv, updVar, oldRecVar: Nothing, restStmts: tail }
        DirectSlice _ _, Just { head: GoAssign updVar valExpr, tail }
          | isSimpleIdent updVar
          , matchSelectorField "V0" valExpr == Just mbVar ->
              Just { yesEnv: Map.insert updVar (TrackedSlice mergedGen) baseEnv, updVar, oldRecVar: Nothing, restStmts: tail }
        _, _ -> Nothing
      let
        deadInG = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple v k) -> if trackedGen k <= inG || v == mbVar then Just v else Nothing)
          (Map.toUnfoldable baseEnv :: Array (Tuple String TrackedKind))
        trimmedRest = case Array.uncons restStmts of
          Just { head: GoMutate "_" (GoVar v), tail } | v == updVar -> tail
          Just { head: GoRaw r, tail } | String.trim r.text == ("_ = " <> updVar) -> tail
          _ -> restStmts
      ok <- checkRest yesEnv deadInG false restStmts
      Just { ok, updVar, oldRecVar, yesRest: Array.snoc trimmedRest last }
    _ -> Nothing
  where
  checkRest yesEnv deadVars sawBackEdge ss = case Array.uncons ss of
    Nothing -> Just sawBackEdge
    Just { head: stmt, tail } -> case stmt of
      GoMutate lhs (GoVar rhs) | lhs == loopVar ->
        case Map.lookup rhs yesEnv of
          Just k | trackedGen k == mergedGen -> checkRest yesEnv deadVars true tail
          _ -> Nothing
      GoMutate lhs rhs | not (Map.member lhs yesEnv) ->
        if not (mentionsAny deadVars rhs) && exprIsReadOnly readOnlyFns slot yesEnv rhs then
          checkRest yesEnv deadVars sawBackEdge tail
        else Nothing
      GoMutate "_" (GoVar v) | Map.member v yesEnv -> checkRest yesEnv deadVars sawBackEdge tail
      GoRaw r | isDiscardStmt yesEnv r.text -> checkRest yesEnv deadVars sawBackEdge tail
      other ->
        if not (mentionsAny deadVars other) && stmtIsReadOnly readOnlyFns slot yesEnv other then
          checkRest yesEnv deadVars sawBackEdge tail
        else Nothing

checkTailNoArm
  :: ReadOnlyFns
  -> LoopSlot
  -> String
  -> String
  -> Int
  -> Map String TrackedKind
  -> Array GoExpr
  -> Maybe Boolean
checkTailNoArm readOnlyFns slot loopVar mbVar inG baseEnv noStmts = do
  { init: bodyStmts, last } <- Array.unsnoc noStmts
  case last of
    GoContinue _ -> checkRest false bodyStmts
    _ -> Nothing
  where
  checkRest sawBackEdge ss = case Array.uncons ss of
    Nothing -> Just sawBackEdge
    Just { head: stmt, tail } ->
      if exprMentionsIdent mbVar stmt then Nothing
      else case stmt of
        GoMutate lhs (GoVar rhs) | lhs == loopVar ->
          case Map.lookup rhs baseEnv of
            Just k | trackedGen k == inG -> checkRest true tail
            _ -> Nothing
        GoMutate lhs rhs | not (Map.member lhs baseEnv) ->
          if exprIsReadOnly readOnlyFns slot baseEnv rhs then checkRest sawBackEdge tail
          else Nothing
        GoMutate "_" (GoVar v) | Map.member v baseEnv -> checkRest sawBackEdge tail
        GoRaw r | isDiscardStmt baseEnv r.text -> checkRest sawBackEdge tail
        other ->
          if stmtIsReadOnly readOnlyFns slot baseEnv other then checkRest sawBackEdge tail
          else Nothing

-- Handle `var tmp ...` followed by branch blocks writing `tmp` (either
-- preserving other-field record updates, lifting Maybe []T -> Maybe GRec,
-- or rollback-merging `if mb.V1 { tmp = mb.V0 } else { tmp = old }`).
tryBranchGroup
  :: ReadOnlyFns
  -> LoopSlot
  -> Array GoExpr
  -> Int
  -> FlowState
  -> Maybe { nextIdx :: Int, nextState :: FlowState }
tryBranchGroup readOnlyFns slot stmts startIdx st = do
  first <- Array.index stmts startIdx
  tmpVar <- case first of
    GoRaw r -> parseUninitVarDecl r.text
    _ -> Nothing
  -- Case A: Simple 2-way `if cond { ... } else { ... }` (no goto/label).
  case Array.index stmts (startIdx + 1) of
    Just ifStmt@(GoIfElse cond yesStmts noStmts) ->
      case matchRollbackMerge slot st.env cond yesStmts noStmts tmpVar of
        Just { inputGen, outputGen, newKind } ->
          let
            mergedGen = st.nextGen
            assignedKind = case newKind of
              TrackedRec _ -> TrackedRec mergedGen
              TrackedSlice _ -> TrackedSlice mergedGen
              other -> other
            updatedTraverses = map
              (\sc -> if sc.inputGen == inputGen && sc.outputGen == outputGen && sc.mergedAt == Nothing then
                let
                  collapse = case sc.liftInfo of
                    Just li
                      | li.liftEnd <= startIdx
                      , Array.all (\s -> case s of
                          GoAssign _ (GoVar src) | src == li.liftTmpVar -> true
                          GoMutate "_" (GoVar _) -> true
                          GoRaw r -> String.indexOf (Pattern "_ = ") (String.trim r.text) == Just 0
                          _ -> false) (Array.slice (li.liftEnd + 1) startIdx stmts) ->
                          Just
                            { liftStart: li.liftStart
                            , mergeEnd: startIdx + 1
                            , resVar: li.resVar
                            , oldRecVar: li.oldRecVar
                            , fieldName: li.fieldName
                            , mergeTmpVar: tmpVar
                            }
                    _ -> Nothing
                in sc { mergedAt = Just (startIdx + 1), mergeCollapse = collapse }
              else sc)
              st.scratchTraverses
          in
            Just
              { nextIdx: startIdx + 2
              , nextState: st
                  { env = Map.insert tmpVar assignedKind st.env
                  , nextGen = mergedGen + 1
                  , scratchTraverses = updatedTraverses
                  }
              }
        Nothing ->
          case matchPreservingBranch readOnlyFns slot st.env tmpVar [ ifStmt ] of
            Just kind ->
              Just
                { nextIdx: startIdx + 2
                , nextState: st { env = Map.insert tmpVar kind st.env }
                }
            Nothing ->
              if stmtIsReadOnly readOnlyFns slot st.env ifStmt then
                Just { nextIdx: startIdx + 2, nextState: st }
              else Nothing
    _ ->
      -- Case B: Label-terminated branch sequence `var tmp ...; <blocks...>; end_branch_...:`
      let
        expectedLabel = map (\suffix -> "end_branch_" <> suffix <> ":") (String.stripPrefix (Pattern "__t") tmpVar)
        matchesEndLabel text = case expectedLabel of
          Just lbl -> String.trim text == lbl
          Nothing -> isEndBranchLabel text
        findEnd i
          | i >= Array.length stmts = Nothing
          | otherwise = case Array.index stmts i of
              Just (GoRaw r) | matchesEndLabel r.text -> Just i
              _ -> findEnd (i + 1)
      in do
        endIdx <- findEnd (startIdx + 1)
        let groupStmts = Array.slice (startIdx + 1) endIdx stmts
        -- Subcase B0: Label-terminated rollback merge
        --   `{ if res.V1 { tmp = upd(old, f=res.V0); goto end_branch } } { tmp = old }`
        case matchLabelledRollbackMerge slot st.env tmpVar groupStmts of
          Just { inputGen, outputGen, newKind, resVar, oldRecVar, fieldName } ->
            let
              mergedGen = st.nextGen
              assignedKind = case newKind of
                TrackedRec _ -> TrackedRec mergedGen
                TrackedSlice _ -> TrackedSlice mergedGen
                other -> other
              updatedTraverses = map
                (\sc -> if sc.inputGen == inputGen && sc.outputGen == outputGen && sc.mergedAt == Nothing then
                  let
                    collapse = case oldRecVar, fieldName of
                      Just oRec, Just fName ->
                        Just
                          { liftStart: startIdx
                          , mergeEnd: endIdx
                          , resVar
                          , oldRecVar: oRec
                          , fieldName: fName
                          , mergeTmpVar: tmpVar
                          }
                      _, _ -> Nothing
                  in sc { mergedAt = Just endIdx, mergeCollapse = collapse }
                else sc)
                st.scratchTraverses
            in
              Just
                { nextIdx: endIdx + 1
                , nextState: st
                    { env = Map.insert tmpVar assignedKind st.env
                    , nextGen = mergedGen + 1
                    , scratchTraverses = updatedTraverses
                    }
                }
          Nothing ->
            -- Subcase B1: Lifting `Maybe []T` to `Maybe GRec` (`if res.V1 { y := res.V0; tmp = Just(upd(old, f=y)) } else { tmp = Nothing }`).
            case matchMaybeLiftBranch slot st.env tmpVar groupStmts of
              Just { inputGen, outputGen, resVar, oldRecVar, fieldName } ->
                let
                  updatedTraverses = map
                    (\sc -> if sc.inputGen == inputGen && sc.outputGen == outputGen && sc.liftInfo == Nothing then
                      sc { liftInfo = Just { liftStart: startIdx, liftEnd: endIdx, liftTmpVar: tmpVar, resVar, oldRecVar, fieldName } }
                    else sc)
                    st.scratchTraverses
                in
                  Just
                    { nextIdx: endIdx + 1
                    , nextState: st
                        { env = Map.insert tmpVar (TrackedMaybeRec inputGen outputGen) st.env
                        , scratchTraverses = updatedTraverses
                        }
                    }
              Nothing ->
                -- Subcase B2: Preserving branch where every write to `tmpVar` produces
                -- the same generation `TrackedRec g` (or `Fail`), and all other expressions
                -- in the branch are strictly read-only on `st.env`.
                case matchPreservingBranch readOnlyFns slot st.env tmpVar groupStmts of
                  Just kind ->
                    Just
                      { nextIdx: endIdx + 1
                      , nextState: st { env = Map.insert tmpVar kind st.env }
                      }
                  Nothing ->
                    -- Subcase B3: Pure scalar/unrelated branch that only reads `st.env` read-only.
                    if Array.all (stmtIsReadOnly readOnlyFns slot st.env) groupStmts then
                      Just { nextIdx: endIdx + 1, nextState: st }
                    else Nothing

matchRollbackMerge
  :: LoopSlot
  -> Map String TrackedKind
  -> GoExpr
  -> Array GoExpr
  -> Array GoExpr
  -> String
  -> Maybe { inputGen :: Int, outputGen :: Int, newKind :: TrackedKind }
matchRollbackMerge slot env cond yesStmts noStmts tmpVar = case matchSelectorField "V1" cond of
  Just mbVar -> case Map.lookup mbVar env of
    Just (TrackedMaybeRec inG outG) ->
      case yesStmts, noStmts of
        [ GoMutate t1 valExpr ], [ GoMutate t2 (GoVar oldVar) ]
          | t1 == tmpVar && t2 == tmpVar
          , matchSelectorField "V0" valExpr == Just mbVar
          , Map.lookup oldVar env == Just (TrackedRec inG) ->
              Just { inputGen: inG, outputGen: outG, newKind: TrackedRec inG }
        _, _ -> Nothing
    Just (TrackedMaybeSlice inG outG) ->
      case slot, yesStmts, noStmts of
        DirectSlice _ _, [ GoMutate t1 valExpr ], [ GoMutate t2 (GoVar oldVar) ]
          | t1 == tmpVar && t2 == tmpVar
          , matchSelectorField "V0" valExpr == Just mbVar
          , Map.lookup oldVar env == Just (TrackedSlice inG) ->
              Just { inputGen: inG, outputGen: outG, newKind: TrackedSlice inG }
        RecordFieldSlice _ fieldName _, [ GoMutate t1 (GoRecordUpdateNative _ (GoVar oldVar1) [ Tuple updField valExpr ]) ], [ GoMutate t2 (GoVar oldVar2) ]
          | t1 == tmpVar && t2 == tmpVar
          , matchSelectorField "V0" valExpr == Just mbVar
          , normField updField == normField fieldName
          , Map.lookup oldVar1 env == Just (TrackedRec inG)
          , Map.lookup oldVar2 env == Just (TrackedRec inG) ->
              Just { inputGen: inG, outputGen: outG, newKind: TrackedRec inG }
        RecordFieldSlice _ fieldName _, [ GoAssign yVar valExpr, GoMutate t1 (GoRecordUpdateNative _ (GoVar oldVar1) [ Tuple updField (GoVar yVar2) ]) ], [ GoMutate t2 (GoVar oldVar2) ]
          | t1 == tmpVar && t2 == tmpVar && yVar2 == yVar
          , matchSelectorField "V0" valExpr == Just mbVar
          , normField updField == normField fieldName
          , Map.lookup oldVar1 env == Just (TrackedRec inG)
          , Map.lookup oldVar2 env == Just (TrackedRec inG) ->
              Just { inputGen: inG, outputGen: outG, newKind: TrackedRec inG }
        _, _, _ -> Nothing
    _ -> Nothing
  Nothing -> Nothing

matchLabelledRollbackMerge
  :: LoopSlot
  -> Map String TrackedKind
  -> String
  -> Array GoExpr
  -> Maybe { inputGen :: Int, outputGen :: Int, newKind :: TrackedKind, resVar :: String, oldRecVar :: Maybe String, fieldName :: Maybe String }
matchLabelledRollbackMerge slot env tmpVar groupStmts = case splitTopBracedGroups groupStmts of
  Just [ [ GoIfElse condExpr yesStmts [] ], noStmts ]
    | Just mbVar <- matchSelectorField "V1" condExpr ->
        let
          stripTrailingGoto ss = case Array.unsnoc ss of
            Just { init, last: GoRaw r } | String.indexOf (Pattern "goto ") (String.trim r.text) == Just 0 -> init
            _ -> ss
          isDiscard = case _ of
            GoMutate "_" (GoVar _) -> true
            GoRaw r -> String.indexOf (Pattern "_ = ") (String.trim r.text) == Just 0
            _ -> false
          yesClean = Array.filter (not <<< isDiscard) (stripTrailingGoto yesStmts)
          noClean = Array.filter (not <<< isDiscard) (stripTrailingGoto noStmts)
        in
          case matchRollbackMerge slot env condExpr yesClean noClean tmpVar of
            Just { inputGen, outputGen, newKind } ->
              let
                Tuple oldRecVar fieldName = case slot, noClean of
                  RecordFieldSlice _ fName _, [ GoMutate _ (GoVar oldVar) ] ->
                    Tuple (Just oldVar) (Just fName)
                  _, _ -> Tuple Nothing Nothing
              in
                Just { inputGen, outputGen, newKind, resVar: mbVar, oldRecVar, fieldName }
            Nothing -> Nothing
  _ -> Nothing

matchMaybeLiftBranch
  :: LoopSlot
  -> Map String TrackedKind
  -> String
  -> Array GoExpr
  -> Maybe { inputGen :: Int, outputGen :: Int, resVar :: String, oldRecVar :: String, fieldName :: String }
matchMaybeLiftBranch slot env tmpVar groupStmts = case slot, splitTopBracedGroups groupStmts of
  RecordFieldSlice _ fieldName _,
    Just
      [ [ GoIfElse condExpr justStmts [] ]
      , [ GoMutate t2 (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ]) ]
      ]
    | t2 == tmpVar
    , Just resVar <- matchSelectorField "V1" condExpr
    , Just (TrackedMaybeSlice inG outG) <- Map.lookup resVar env ->
        case justStmts of
          [ GoAssign yVar valExpr
          , GoMutate t1 (GoStructValue "Data.Maybe.Maybe" _ [ GoRecordUpdateNative _ (GoVar oldVar) [ Tuple updField (GoVar yVar2) ], GoRaw { text: "true" } ])
          , GoRaw _
          ]
            | matchSelectorField "V0" valExpr == Just resVar
            , t1 == tmpVar && yVar2 == yVar
            , normField updField == normField fieldName
            , Map.lookup oldVar env == Just (TrackedRec inG) ->
                Just { inputGen: inG, outputGen: outG, resVar, oldRecVar: oldVar, fieldName }
          _ -> Nothing
  _, _ -> Nothing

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

matchSelectorField :: String -> GoExpr -> Maybe String
matchSelectorField field = case _ of
  GoSelector (GoVar v) f | f == field -> Just v
  GoRaw r ->
    let
      t = stripParens (String.trim r.text)
    in
      case String.stripSuffix (Pattern ("." <> field)) t of
        Just base | isSimpleIdent base -> Just base
        _ -> Nothing
  _ -> Nothing
  where
  stripParens s = case String.stripPrefix (Pattern "(") s >>= String.stripSuffix (Pattern ")") of
    Just inner -> stripParens (String.trim inner)
    Nothing -> s

matchPreservingBranch
  :: ReadOnlyFns
  -> LoopSlot
  -> Map String TrackedKind
  -> String
  -> Array GoExpr
  -> Maybe TrackedKind
matchPreservingBranch readOnlyFns slot env tmpVar groupStmts = case slot of
  DirectSlice _ _ -> Nothing
  RecordFieldSlice _ fieldName _ ->
    let
      step acc stmt
        | not acc.ok = acc
        | otherwise = checkStmt acc stmt

      checkStmt acc = case _ of
        GoMutate lhs rhs | lhs == tmpVar ->
          if isFailExpr rhs then acc
          else case preservingRecGen readOnlyFns slot fieldName env rhs of
            Just g -> case acc.gen of
              Nothing -> acc { gen = Just g }
              Just g0 | g0 == g -> acc
              _ -> acc { ok = false }
            Nothing -> acc { ok = false }
        GoBlock ss -> foldl step acc ss
        GoIfElse cond yes no ->
          if exprIsReadOnly readOnlyFns slot env cond then
            foldl step (foldl step acc yes) no
          else acc { ok = false }
        other ->
          if stmtIsReadOnly readOnlyFns slot env other then acc
          else acc { ok = false }

      res = foldl step { ok: true, gen: Nothing } groupStmts
    in
      if res.ok then map TrackedRec res.gen else Nothing

preservingRecGen :: ReadOnlyFns -> LoopSlot -> String -> Map String TrackedKind -> GoExpr -> Maybe Int
preservingRecGen readOnlyFns slot fieldName env = case _ of
  GoVar v -> case Map.lookup v env of
    Just (TrackedRec g) -> Just g
    _ -> Nothing
  GoRecordUpdateNative _ (GoVar src) updates
    | Just (TrackedRec g) <- Map.lookup src env
    , Array.all (\(Tuple k val) -> normField k /= normField fieldName && exprIsReadOnly readOnlyFns slot env val) updates ->
        Just g
  _ -> Nothing

stepSingle :: ReadOnlyFns -> LoopSlot -> Int -> GoExpr -> FlowState -> Maybe FlowState
stepSingle readOnlyFns slot stmtIdx stmt st =
  let
    loopVar = slotLoopVar slot
  in
    case stmt of
      GoContinue _ -> Just st
      GoMutate "_" (GoVar v) | Map.member v st.env -> Just st
      GoRaw r
        | isDiscardStmt st.env r.text -> Just st
        | isEndBranchLabel r.text -> Just st
        | containsAnyIdent (Map.keys st.env) r.text -> Nothing
        | otherwise -> Just st
      -- Back-edge mutation: `loopVar = finalVar`
      GoMutate lhs (GoVar rhs) | lhs == loopVar ->
        case slot, Map.lookup rhs st.env of
          DirectSlice _ _, Just (TrackedSlice g) -> Just (st { loopBackEdge = Just g })
          RecordFieldSlice _ _ _, Just (TrackedRec g) -> Just (st { loopBackEdge = Just g })
          _, _ -> Nothing
      -- Other loop variable mutation (must only read tracked vars read-only)
      GoMutate lhs rhs | not (Map.member lhs st.env) ->
        if exprIsReadOnly readOnlyFns slot st.env rhs then Just st else Nothing
      -- Local assignment `dst := rhs`
      GoAssign dst rhs | isSimpleIdent dst ->
        -- 1. Pure non-escaping closure / local callback definition (e.g. `traverseMaybe_arg_25 := func(...)`)
        if isCleanCallbackExpr st.env rhs then
          Just (st { cleanLocals = Set.insert dst st.cleanLocals })
        -- 2. Direct variable alias `dst := src`
        else case rhs of
          GoVar src | Just kind <- Map.lookup src st.env ->
            Just (st { env = Map.insert dst kind st.env })
          -- 3. Record slice projection `dst := src.P_f`
          GoRecordFieldAccess (GoVar src) prop
            | RecordFieldSlice _ fieldName _ <- slot
            , normField prop == normField fieldName
            , Just (TrackedRec g) <- Map.lookup src st.env ->
                Just (st { env = Map.insert dst (TrackedSlice g) st.env })
          -- 4. Record update with in-place pointwise map on `fieldName` (single- or multi-field):
          --    `dst := GoRecordUpdateNative recTy src updates` where `fieldName` maps
          --    its slice pointwise and all sibling updated fields are read-only.
          GoRecordUpdateNative _ (GoVar src) updates
            | RecordFieldSlice _ fieldName elemTy <- slot
            , Just (TrackedRec g) <- Map.lookup src st.env
            , [ Tuple _ mapExpr ] <- Array.filter (\(Tuple u _) -> normField u == normField fieldName) updates
            , otherUpdates <- Array.filter (\(Tuple u _) -> normField u /= normField fieldName) updates
            , Array.all (\(Tuple _ rhsExpr) -> exprIsReadOnly readOnlyFns slot st.env rhsExpr) otherUpdates
            , Just srcSliceExpr <- matchPointwiseMapIIFE st.env st.cleanLocals elemTy mapExpr
            , exprMatchesSliceGen slot st.env g srcSliceExpr ->
                let
                  outG = st.nextGen
                in
                  Just (st
                    { env = Map.insert dst (TrackedRec outG) st.env
                    , nextGen = outG + 1
                    , inPlaceMaps = Array.snoc st.inPlaceMaps { stmtIdx, inputGen: g, outputGen: outG }
                    })
          -- 5. Direct slice pointwise map `dst := mapIIFE`
          _ | DirectSlice _ elemTy <- slot
            , Just srcSliceExpr <- matchPointwiseMapIIFE st.env st.cleanLocals elemTy rhs
            , Just g <- sliceExprGen slot st.env srcSliceExpr ->
                let
                  outG = st.nextGen
                in
                  Just (st
                    { env = Map.insert dst (TrackedSlice outG) st.env
                    , nextGen = outG + 1
                    , inPlaceMaps = Array.snoc st.inPlaceMaps { stmtIdx, inputGen: g, outputGen: outG }
                    })
          -- 6. Transactional `Maybe []T` traverse `dst := traverseMaybeIIFE`
          _ | Just srcSliceExpr <- matchMaybeTraverseIIFE st.env st.cleanLocals (slotElemType slot) rhs
            , Just g <- sliceExprGen slot st.env srcSliceExpr ->
                let
                  outG = st.nextGen
                  sf = detectSingleFieldTraverse (slotElemType slot) rhs
                in
                  Just (st
                    { env = Map.insert dst (TrackedMaybeSlice g outG) st.env
                    , nextGen = outG + 1
                    , scratchTraverses = Array.snoc st.scratchTraverses { stmtIdx, inputGen: g, outputGen: outG, mergedAt: Nothing, liftInfo: Nothing, mergeCollapse: Nothing, tailSplitCollapse: Nothing, singleField: sf }
                    })
          -- 7. Record update preserving `fieldName`
          _ | RecordFieldSlice _ fieldName _ <- slot
            , Just g <- preservingRecGen readOnlyFns slot fieldName st.env rhs ->
                Just (st { env = Map.insert dst (TrackedRec g) st.env })
          -- 8. Read-only scalar / unrelated binding
          _ | exprIsReadOnly readOnlyFns slot st.env rhs ->
                Just st
          _ -> Nothing
      other ->
        if stmtIsReadOnly readOnlyFns slot st.env other then Just st else Nothing

isCleanCallbackExpr :: Map String TrackedKind -> GoExpr -> Boolean
isCleanCallbackExpr env expr = case expr of
  GoFuncLit _ _ _ _ -> not (mentionsAny (Map.keys env) expr)
  GoFuncBlock _ _ _ -> not (mentionsAny (Map.keys env) expr)
  _ -> false

--------------------------------------------------------------------------------
-- 4. Pure Pointwise Map & Maybe Traverse Pattern Matchers (AST-structural)
--------------------------------------------------------------------------------

-- Matches:
--   func() []T {
--     vals := <srcSlice>
--     out := make([]T, len(vals))
--     for i, v := range vals { ... out[i] = ... }
--     return out
--   }()
matchPointwiseMapIIFE :: Map String TrackedKind -> Set String -> GoType -> GoExpr -> Maybe GoExpr
matchPointwiseMapIIFE env _cleanLocals elemTy = case _ of
  GoCall (GoFuncLit []
    [ GoAssign valsVar srcSlice
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , GoForRange hdr loopBody
    ] (GoVar outVar2) (TypeNativeArray retElemTy)) []
    | valsVar2 == valsVar && outVar2 == outVar
    , goTypeToStr retElemTy == goTypeToStr elemTy
    , Just { idxVar, valVar, rangeVar } <- parseRangeHeader hdr
    , rangeVar == valsVar ->
        -- Verify the loop body writes only to `outVar[idxVar]` and never reads
        -- `valsVar`, `outVar`, or any tracked slice variable.
        let
          forbidden = Set.insert valsVar (Set.insert outVar (Map.keys env))
          bodyOk = Array.all (pointwiseStmtOk outVar idxVar valVar forbidden) loopBody
        in
          if bodyOk then Just srcSlice else Nothing
  _ -> Nothing
  where
  pointwiseStmtOk outVar idxVar _valVar forbidden = case _ of
    GoMutate lhs rhs
      | lhs == (outVar <> "[" <> idxVar <> "]") -> not (mentionsAny forbidden rhs)
      | otherwise -> not (Set.member lhs forbidden) && not (mentionsAny forbidden rhs)
    stmt -> not (mentionsAny forbidden stmt)

-- Matches:
--   func() struct{V0 []T; V1 bool} {
--     vals := <srcSlice>
--     out := make([]T, len(vals))
--     failed := false
--     for i, v := range vals { ... out[i] = ... }
--     if failed { return struct{V0 []T; V1 bool}{nil, false} }
--     return struct{V0 []T; V1 bool}{out, true}
--   }()
matchMaybeTraverseIIFE :: Map String TrackedKind -> Set String -> GoType -> GoExpr -> Maybe GoExpr
matchMaybeTraverseIIFE env _cleanLocals elemTy = case _ of
  GoCall (GoFuncLit []
    [ GoAssign valsVar srcSlice
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , GoAssign failedVar (GoRaw { text: "false" })
    , GoForRange hdr loopBody
    , GoIfElse (GoVar failedVar2) [ GoReturn (GoStructValue "Data.Maybe.Maybe" _ [ GoRaw { text: "nil" }, GoRaw { text: "false" } ]) ] []
    ] (GoStructValue "Data.Maybe.Maybe" _ [ GoVar outVar2, GoRaw { text: "true" } ]) (TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray retElemTy, TypeBool ])) []
    | valsVar2 == valsVar && outVar2 == outVar && failedVar2 == failedVar
    , goTypeToStr retElemTy == goTypeToStr elemTy
    , Just { idxVar, rangeVar } <- parseRangeHeader hdr
    , rangeVar == valsVar ->
        let
          forbidden = Set.insert valsVar (Set.insert outVar (Map.keys env))
          bodyOk = traverseStmtsOk valsVar outVar idxVar forbidden Set.empty loopBody
        in
          if bodyOk then Just srcSlice else Nothing
  _ -> Nothing
  where
  traverseStmtsOk valsVar outVar idxVar forbidden initDstPtrs stmts =
    (foldl step { ok: true, dstPtrs: initDstPtrs } stmts).ok
    where
    outSlot = outVar <> "[" <> idxVar <> "]"
    isOutSlotLhs dstPtrs lhs =
      lhs == outSlot
        || String.indexOf (Pattern (outSlot <> ".")) lhs == Just 0
        || Array.any (\d -> lhs == ("*" <> d) || String.indexOf (Pattern (d <> ".")) lhs == Just 0) (Array.fromFoldable dstPtrs)
    step acc stmt
      | not acc.ok = acc
      | otherwise = case stmt of
          GoAssign _ (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar)))
            | rVar == valsVar && iVar == idxVar -> acc
          GoAssign dst (GoPrefixOp "&" (GoIndex (GoVar oVar) (GoVar iVar)))
            | isSimpleIdent dst && oVar == outVar && iVar == idxVar ->
                acc { dstPtrs = Set.insert dst acc.dstPtrs }
          GoAssign _ (GoIndex (GoVar rVar) (GoVar iVar))
            | rVar == valsVar && iVar == idxVar -> acc
          GoMutate lhs rhs
            | isOutSlotLhs acc.dstPtrs lhs ->
                acc { ok = not (mentionsAny forbidden rhs) && not (mentionsAny acc.dstPtrs rhs) }
            | otherwise ->
                acc { ok = not (Set.member lhs forbidden) && not (Set.member lhs acc.dstPtrs) && not (mentionsAny forbidden rhs) && not (mentionsAny acc.dstPtrs rhs) }
          GoIfElse cond yes no ->
            let
              condOk = not (mentionsAny forbidden cond) && not (mentionsAny acc.dstPtrs cond)
              yesOk = traverseStmtsOk valsVar outVar idxVar forbidden acc.dstPtrs yes
              noOk = traverseStmtsOk valsVar outVar idxVar forbidden acc.dstPtrs no
            in acc { ok = condOk && yesOk && noOk }
          GoBlock ss -> acc { ok = traverseStmtsOk valsVar outVar idxVar forbidden acc.dstPtrs ss }
          GoRaw r -> acc { ok = not (containsAnyIdent forbidden r.text) && not (containsAnyIdent acc.dstPtrs r.text) }
          other -> acc { ok = not (mentionsAny forbidden other) && not (mentionsAny acc.dstPtrs other) }

--------------------------------------------------------------------------------
-- 5. Read-Only & Liveness Checks
--------------------------------------------------------------------------------

sliceExprGen :: LoopSlot -> Map String TrackedKind -> GoExpr -> Maybe Int
sliceExprGen slot env = case _ of
  GoVar v -> case Map.lookup v env of
    Just (TrackedSlice g) -> Just g
    _ -> Nothing
  GoRecordFieldAccess (GoVar v) prop
    | RecordFieldSlice _ fieldName _ <- slot
    , normField prop == normField fieldName ->
        case Map.lookup v env of
          Just (TrackedRec g) -> Just g
          _ -> Nothing
  _ -> Nothing

exprMatchesSliceGen :: LoopSlot -> Map String TrackedKind -> Int -> GoExpr -> Boolean
exprMatchesSliceGen slot env g expr = sliceExprGen slot env expr == Just g

stmtIsReadOnly :: ReadOnlyFns -> LoopSlot -> Map String TrackedKind -> GoExpr -> Boolean
stmtIsReadOnly readOnlyFns slot env = case _ of
  GoRaw r
    | isDiscardStmt env r.text -> true
    | isEndBranchLabel r.text -> true
    | Just { rhs } <- parseVarInitDecl r.text ->
        -- e.g. `var __t_tag_12 ... = o4_6_2.P_primary` (only reading a non-slice field!)
        rawRhsIsReadOnlyFieldRead slot env rhs
    | otherwise -> not (containsAnyIdent (Map.keys env) r.text)
  GoMutate "_" (GoVar v) | Map.member v env -> true
  GoAssign _ rhs -> exprIsReadOnly readOnlyFns slot env rhs
  GoMutate lhs rhs -> not (Map.member lhs env) && exprIsReadOnly readOnlyFns slot env rhs
  GoBlock ss -> Array.all (stmtIsReadOnly readOnlyFns slot env) ss
  GoIfElse c y n ->
    exprIsReadOnly readOnlyFns slot env c
      && Array.all (stmtIsReadOnly readOnlyFns slot env) y
      && Array.all (stmtIsReadOnly readOnlyFns slot env) n
  GoReturn e -> exprIsReadOnly readOnlyFns slot env e
  other -> exprIsReadOnly readOnlyFns slot env other

exprIsReadOnly :: ReadOnlyFns -> LoopSlot -> Map String TrackedKind -> GoExpr -> Boolean
exprIsReadOnly readOnlyFns slot env expr
  | not (mentionsAny (Map.keys env) expr) = true
  | otherwise = case expr of
      -- Reading ANY record field other than the tracked slice field is strictly read-only.
      GoRecordFieldAccess (GoVar v) prop
        | RecordFieldSlice _ fieldName _ <- slot
        , Map.member v env
        , normField prop /= normField fieldName -> true
      -- Calling a proven read-only module helper with a tracked var in a read-only arg slot.
      GoCall fn args
        | Just fnName <- callTargetName fn
        , Just roParams <- Map.lookup fnName readOnlyFns ->
            Array.all identity
              (Array.mapWithIndex
                (\i arg -> case arg of
                  GoVar v | Map.member v env -> Set.member i roParams
                  _ -> exprIsReadOnly readOnlyFns slot env arg)
                args)
      -- Calling `len(slice)` is read-only.
      GoCall (GoVar "len") [ arg ] -> case arg of
        GoVar v | Map.member v env -> true
        GoRecordFieldAccess (GoVar v) _ | Map.member v env -> true
        _ -> exprIsReadOnly readOnlyFns slot env arg
      -- Recurse into pure structural expressions (never into GoFuncLit/GoFuncBlock closures
      -- that capture a tracked var unless it's an immediate IIFE `GoCall (GoFuncLit [] ...) []`!).
      GoCall (GoFuncLit [] stmts ret _) [] ->
        readOnlyBlockWithSliceFolds readOnlyFns slot env (Array.snoc stmts (GoReturn ret))
      GoCall (GoFuncBlock [] stmts _) [] ->
        readOnlyBlockWithSliceFolds readOnlyFns slot env stmts
      GoFuncLit _ _ _ _ -> false
      GoFuncBlock _ _ _ -> false
      GoVar v -> not (Map.member v env)
      GoRaw r -> not (containsAnyIdent (Map.keys env) r.text)
      other -> allGoExprChildren (exprIsReadOnly readOnlyFns slot env) other

-- Verify an immediate IIFE block is strictly read-only on `env`, additionally
-- permitting local read-only `for range` folds that borrow the tracked slice
-- (`vals := v.P_field` or `vals := v`) without mutating or escaping it.
readOnlyBlockWithSliceFolds :: ReadOnlyFns -> LoopSlot -> Map String TrackedKind -> Array GoExpr -> Boolean
readOnlyBlockWithSliceFolds readOnlyFns slot env = go Set.empty
  where
  go roSlices ss = case Array.uncons ss of
    Nothing -> true
    Just { head: stmt, tail } -> case stmt of
      GoAssign sVar rhs
        | isSimpleIdent sVar
        , isJust (sliceExprGen slot env rhs) ->
            go (Set.insert sVar roSlices) tail
      GoMutate "_" (GoVar v) | Set.member v roSlices || Map.member v env ->
        go roSlices tail
      GoRaw r | isDiscardStmt env r.text || isDiscardSet roSlices r.text ->
        go roSlices tail
      GoForRange hdr body
        | Just { idxVar, valVar, rangeVar } <- parseRangeHeader hdr
        , Set.member rangeVar roSlices ->
            let
              forbidden = Set.union (Map.keys env) roSlices
              roPtrs = case Array.head body of
                Just (GoAssign pVar (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar))))
                  | isSimpleIdent pVar && rVar == rangeVar && iVar == idxVar -> Set.singleton pVar
                _ -> Set.empty
              bodyToCheck = if Set.isEmpty roPtrs then body else Array.drop 1 body
              roElems = case valVar of
                Just v -> Set.insert v roPtrs
                Nothing -> roPtrs
            in
              Array.all (rangeStmtIsReadOnly readOnlyFns slot env forbidden roSlices roElems) bodyToCheck
                && go roSlices tail
      GoReturn retExpr ->
        not (mentionsAny roSlices retExpr) && exprIsReadOnly readOnlyFns slot env retExpr && go roSlices tail
      other ->
        not (mentionsAny roSlices other) && stmtIsReadOnly readOnlyFns slot env other && go roSlices tail

  isDiscardSet s text = case String.stripPrefix (Pattern "_ = ") (String.trim text) of
    Just v -> Set.member (String.trim v) s
    Nothing -> false

rangeStmtIsReadOnly :: ReadOnlyFns -> LoopSlot -> Map String TrackedKind -> Set String -> Set String -> Set String -> GoExpr -> Boolean
rangeStmtIsReadOnly readOnlyFns slot env forbidden roSlices roElems = checkStmt
  where
  checkStmt = case _ of
    GoMutate lhs rhs
      | not (containsAnyIdent (Set.union forbidden roElems) lhs) -> checkExpr rhs
      | otherwise -> false
    GoAssign lhs rhs
      | isSimpleIdent lhs && not (Set.member lhs forbidden) -> checkExpr rhs
      | otherwise -> false
    GoIfElse c y n -> checkExpr c && Array.all checkStmt y && Array.all checkStmt n
    GoBlock ss -> Array.all checkStmt ss
    GoRaw r -> not (containsAnyIdent (Set.union forbidden roElems) r.text)
    other -> checkExpr other

  checkExpr = case _ of
    GoIndex (GoVar s) idx | Set.member s roSlices -> checkExpr idx
    GoRecordFieldAccess base _ | isRoElemRef base -> true
    GoSelector base _ | isRoElemRef base -> true
    GoStructAccess base _ | isRoElemRef base -> true
    GoCall (GoVar "len") [ GoVar s ] | Set.member s roSlices -> true
    GoVar v -> not (Set.member v forbidden) && not (Set.member v roElems)
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoRaw r -> not (containsAnyIdent (Set.union forbidden roElems) r.text)
    other ->
      if mentionsAny roElems other || mentionsAny roSlices other then
        allGoExprChildren checkExpr other
      else exprIsReadOnly readOnlyFns slot env other

  isRoElemRef = case _ of
    GoVar v -> Set.member v roElems
    GoRecordFieldAccess inner _ -> isRoElemRef inner
    GoSelector inner _ -> isRoElemRef inner
    GoStructAccess inner _ -> isRoElemRef inner
    _ -> false

rawRhsIsReadOnlyFieldRead :: LoopSlot -> Map String TrackedKind -> String -> Boolean
rawRhsIsReadOnlyFieldRead slot env rhs = case slot of
  DirectSlice _ _ -> not (containsAnyIdent (Map.keys env) rhs)
  RecordFieldSlice _ fieldName _ ->
    let
      trimmed = String.trim rhs
      parts = String.split (Pattern ".") trimmed
    in
      case Array.index parts 0, Array.index parts 1 of
        Just base, Just firstField
          | isSimpleIdent base && Map.member base env ->
              firstField /= normField fieldName
                && not (containsAnyIdent (Map.keys env) (String.joinWith "." (Array.drop 1 parts)))
        _, _ -> not (containsAnyIdent (Map.keys env) trimmed)

-- Verify that NO statement strictly after `afterIdx` reads any variable whose
-- generation <= `deadGen` (excluding the LHS of `loopVar = ...` at the back-edge).
deadAfterStmt :: String -> Map String TrackedKind -> Int -> Int -> Array GoExpr -> Boolean
deadAfterStmt loopVar env deadGen afterIdx stmts =
  let
    deadVars = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple v k) -> if trackedGen k <= deadGen then Just v else Nothing)
      (Map.toUnfoldable env :: Array (Tuple String TrackedKind))
  in
    Array.all (stmtNoReadOf loopVar deadVars) (Array.drop (afterIdx + 1) stmts)

noMaybeEscapeAfter :: String -> Map String TrackedKind -> Int -> Int -> Int -> Array GoExpr -> Boolean
noMaybeEscapeAfter loopVar env inG outG afterIdx stmts =
  let
    maybeVars = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple v k) -> case k of
        TrackedMaybeSlice g1 g2 | g1 == inG || g2 == outG -> Just v
        TrackedMaybeRec g1 g2 | g1 == inG || g2 == outG -> Just v
        _ -> Nothing)
      (Map.toUnfoldable env :: Array (Tuple String TrackedKind))
  in
    Array.all (stmtNoReadOf loopVar maybeVars) (Array.drop (afterIdx + 1) stmts)

stmtNoReadOf :: String -> Set String -> GoExpr -> Boolean
stmtNoReadOf loopVar deadVars = case _ of
  -- Back-edge assignment writes `loopVar`, never reads it; check only RHS.
  GoMutate lhs rhs | lhs == loopVar -> not (mentionsAny deadVars rhs)
  GoMutate "_" (GoVar v) | Set.member v deadVars -> true
  GoRaw r
    | Just v <- String.stripPrefix (Pattern "_ = ") (String.trim r.text)
    , Set.member (String.trim v) deadVars -> true
  GoBlock ss -> Array.all (stmtNoReadOf loopVar deadVars) ss
  GoIfElse cond yes no ->
    not (mentionsAny deadVars cond)
      && Array.all (stmtNoReadOf loopVar deadVars) yes
      && Array.all (stmtNoReadOf loopVar deadVars) no
  other -> not (mentionsAny deadVars other)

--------------------------------------------------------------------------------
-- 6. Rewriting Entry Clone, In-Place Maps, and Double-Buffered Scratch Swap
--------------------------------------------------------------------------------

buildEntryClone :: LoopSlot -> Int -> String -> Boolean -> Array GoExpr
buildEntryClone slot slotIdx ownedVar escapesOnExit =
  let
    elemTy = slotElemType slot
    elemTypeStr = goTypeToStr elemTy
    sliceTypeStr = goTypeToStr (TypeNativeArray elemTy)
    useSmallStackBuf = not escapesOnExit && estimatedGoTypeBytes elemTy <= 128
    bufVar = "__owned_buf_" <> show slotIdx
    emitClone lenExpr srcExpr assignBack =
      if useSmallStackBuf then
        [ rawGo ("var " <> bufVar <> " [16]" <> elemTypeStr)
        , GoIfElse (GoBinOp ">" lenExpr (GoInt 0))
            [ rawGo ("var " <> ownedVar <> " " <> sliceTypeStr)
            , GoIfElse (GoBinOp "<=" lenExpr (GoInt 16))
                [ GoMutate ownedVar (rawGo (bufVar <> "[:" <> renderLenExpr lenExpr <> "]")) ]
                [ GoMutate ownedVar (GoCall (GoVar "make") [ rawGo sliceTypeStr, lenExpr ]) ]
            , GoCall (GoVar "copy") [ GoVar ownedVar, srcExpr ]
            , assignBack
            ] []
        ]
      else
        [ GoIfElse (GoBinOp ">" lenExpr (GoInt 0))
            [ GoAssign ownedVar (GoCall (GoVar "make") [ rawGo sliceTypeStr, lenExpr ])
            , GoCall (GoVar "copy") [ GoVar ownedVar, srcExpr ]
            , assignBack
            ] []
        ]
  in
    case slot of
      DirectSlice loopVar _ ->
        emitClone (GoCall (GoVar "len") [ GoVar loopVar ]) (GoVar loopVar) (GoMutate loopVar (GoVar ownedVar))
      RecordFieldSlice loopVar fieldName _ ->
        let
          fieldAccess = GoRecordFieldAccess (GoVar loopVar) fieldName
          fieldTarget = loopVar <> "." <> recordFieldName fieldName
        in
          emitClone (GoCall (GoVar "len") [ fieldAccess ]) fieldAccess (GoMutate fieldTarget (GoVar ownedVar))
  where
  renderLenExpr = case _ of
    GoCall (GoVar "len") [ GoVar v ] -> "len(" <> v <> ")"
    GoCall (GoVar "len") [ GoRecordFieldAccess (GoVar v) f ] -> "len(" <> v <> "." <> recordFieldName f <> ")"
    _ -> "0"

isPointerlessScalar :: GoType -> Boolean
isPointerlessScalar = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  TypeUint32 -> true
  _ -> false

isScalarFieldType :: GoType -> Boolean
isScalarFieldType = case _ of
  TypeString -> true
  other -> isPointerlessScalar other

estimatedGoTypeBytes :: GoType -> Int
estimatedGoTypeBytes = case _ of
  TypeInt64 -> 8
  TypeFloat64 -> 8
  TypeBool -> 1
  TypeUint32 -> 4
  TypeString -> 16
  TypeNativeArray _ -> 24
  TypeStructPointer _ -> 8
  TypePointer _ -> 8
  TypeFunc _ _ -> 8
  TypeValue -> 24
  TypeRecord fields -> foldl (\acc (Tuple _ ft) -> acc + estimatedGoTypeBytes ft) 0 fields
  TypeStructValue _ slots -> foldl (\acc st -> acc + estimatedGoTypeBytes st) 0 slots
  _ -> 256

lookupRecordPathType :: GoType -> String -> Maybe GoType
lookupRecordPathType rootTy path =
  foldl step (Just rootTy) (String.split (Pattern ".") path)
  where
  step mbTy seg = do
    ty <- mbTy
    case ty of
      TypeRecord fields ->
        map (\(Tuple _ ft) -> ft) (Array.find (\(Tuple k _) -> recordFieldName k == seg) fields)
      _ -> Nothing

detectSingleFieldTraverse :: GoType -> GoExpr -> Maybe SingleFieldInfo
detectSingleFieldTraverse elemTy = case _ of
  GoCall (GoFuncLit []
    [ GoAssign valsVar _
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , GoAssign _ (GoRaw { text: "false" })
    , GoForRange hdr loopBody
    , GoIfElse _ _ []
    ] (GoStructValue "Data.Maybe.Maybe" _ [ GoVar outVar2, GoRaw { text: "true" } ]) (TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray _, TypeBool ])) []
    | TypeRecord fields <- elemTy
    , Array.length fields >= 2
    , valsVar2 == valsVar && outVar2 == outVar
    , Just { idxVar, valVar: Nothing, rangeVar } <- parseRangeHeader hdr
    , rangeVar == valsVar -> do
        Tuple elemVar restBody <- case loopBody of
          _ | Just { head: GoAssign eVar (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar))), tail } <- Array.uncons loopBody
            , isSimpleIdent eVar && rVar == valsVar && iVar == idxVar ->
                Just (Tuple eVar tail)
          _ -> Nothing
        res <- collectSingleFieldPath outVar idxVar elemVar restBody
        fieldPath <- res
        fieldGoTy <- lookupRecordPathType elemTy fieldPath
        if isScalarFieldType fieldGoTy then Just { fieldPath, fieldGoTy } else Nothing
  _ -> Nothing
  where
  collectSingleFieldPath outVar idxVar elemVar bodyStmts =
    goSeq Nothing bodyStmts
    where
    goSeq mbPath ss = case ss of
      [ GoAssign dstPtr (GoPrefixOp "&" (GoIndex (GoVar oVar) (GoVar iVar)))
      , GoMutate starLhs (GoPrefixOp "*" (GoVar eVar))
      , GoMutate fieldLhs rhs
      ]
        | isSimpleIdent dstPtr && oVar == outVar && iVar == idxVar
        , starLhs == ("*" <> dstPtr) && eVar == elemVar
        , Just fieldPath <- String.stripPrefix (Pattern (dstPtr <> ".")) fieldLhs
        , not (String.null fieldPath)
        , not (exprMentionsIdent dstPtr rhs) && not (exprMentionsIdent outVar rhs) ->
            case mbPath of
              Nothing -> Just (Just fieldPath)
              Just p0 | p0 == fieldPath -> Just (Just fieldPath)
              _ -> Nothing
      _ ->
        foldl
          (\acc stmt -> do
            cur <- acc
            case stmt of
              GoIfElse cond yes no
                | not (exprMentionsIdent outVar cond) -> do
                    p1 <- goSeq cur yes
                    goSeq p1 no
              GoBlock inner -> goSeq cur inner
              other | not (exprMentionsIdent outVar other) -> Just cur
              _ -> Nothing)
          (Just mbPath)
          ss

rewriteStepStmts :: String -> GoType -> Plan -> Array GoExpr -> Array GoExpr
rewriteStepStmts scratchVar elemTy plan stmts =
  let
    mapIndices = Set.fromFoldable (map _.stmtIdx plan.inPlaceMaps)
    scratchByIdx = Map.fromFoldable (map (\sc -> Tuple sc.stmtIdx sc) plan.scratchTraverses)
    step1 = Array.mapWithIndex
      (\idx stmt ->
        if Set.member idx mapIndices then rewriteInPlaceMapStmt stmt
        else case Map.lookup idx scratchByIdx of
          Just sc -> case sc.singleField of
            Just sf -> rewriteSingleFieldTraverseStmt scratchVar sf stmt
            Nothing -> rewriteScratchTraverseStmt scratchVar elemTy stmt
          Nothing -> stmt)
      stmts
  in
    case Array.head plan.scratchTraverses of
      Just sc | Just ts <- sc.tailSplitCollapse, Just sf <- sc.singleField
        , sc.stmtIdx < ts.splitStart
        , Array.all (isDiscardOfVar ts.resVar) (Array.slice (sc.stmtIdx + 1) ts.splitStart stmts)
        , Just originalTraverse <- Array.index stmts sc.stmtIdx
        , Just inlinedBlock <- inlineSingleFieldTraverseBlock scratchVar sf originalTraverse ->
            Array.take sc.stmtIdx step1 <> [ inlinedBlock ] <> ts.noStmts
      Just sc | Just c <- sc.mergeCollapse ->
        case sc.singleField of
          Just sf
            | sc.stmtIdx < c.liftStart
            , Array.all (isDiscardOfVar c.resVar) (Array.slice (sc.stmtIdx + 1) c.liftStart stmts)
            , Just originalTraverse <- Array.index stmts sc.stmtIdx
            , Just inlinedBlock <- inlineSingleFieldTraverseBlock scratchVar sf originalTraverse ->
                Array.take sc.stmtIdx step1
                  <> [ inlinedBlock, GoAssign c.mergeTmpVar (GoVar c.oldRecVar) ]
                  <> Array.drop (c.mergeEnd + 1) step1
          _ ->
            let
              replacement =
                [ GoAssign c.mergeTmpVar (GoVar c.oldRecVar)
                , GoIfElse (GoSelector (GoVar c.resVar) "V1")
                    [ GoMutate (c.mergeTmpVar <> "." <> recordFieldName c.fieldName) (GoSelector (GoVar c.resVar) "V0") ]
                    []
                ]
            in
              Array.take c.liftStart step1 <> replacement <> Array.drop (c.mergeEnd + 1) step1
      _ -> step1
  where
  isDiscardOfVar v = case _ of
    GoMutate "_" (GoVar x) -> x == v
    GoRaw r -> String.trim r.text == ("_ = " <> v)
    _ -> false

buildSingleFieldResize :: String -> String -> GoType -> GoExpr
buildSingleFieldResize scratchVar valsVar fieldGoTy =
  let
    sliceTypeStr = goTypeToStr (TypeNativeArray fieldGoTy)
  in
    if isPointerlessScalar fieldGoTy then
      GoIfElse
        (GoBinOp "<" (GoCall (GoVar "cap") [ GoVar scratchVar ]) (GoCall (GoVar "len") [ GoVar valsVar ]))
        [ GoMutate scratchVar (GoCall (GoVar "make") [ rawGo sliceTypeStr, GoCall (GoVar "len") [ GoVar valsVar ] ]) ]
        []
    else
      GoIfElse
        (GoBinOp "<" (GoCall (GoVar "cap") [ GoVar scratchVar ]) (GoCall (GoVar "len") [ GoVar valsVar ]))
        [ GoMutate scratchVar (GoCall (GoVar "make") [ rawGo sliceTypeStr, GoCall (GoVar "len") [ GoVar valsVar ] ]) ]
        [ GoIfElse
            (GoBinOp "<" (GoCall (GoVar "len") [ GoVar valsVar ]) (GoCall (GoVar "len") [ GoVar scratchVar ]))
            [ rawGo ("clear(" <> scratchVar <> "[len(" <> valsVar <> "):])") ]
            []
        , rawGo (scratchVar <> " = " <> scratchVar <> "[:len(" <> valsVar <> ")]")
        ]

rewriteSingleFieldLoopBody :: String -> String -> String -> String -> Array GoExpr -> Array GoExpr
rewriteSingleFieldLoopBody outVar idxVar elemVar fieldPath = goSeq
  where
  goSeq ss = case ss of
    [ GoAssign dstPtr (GoPrefixOp "&" (GoIndex (GoVar oVar) (GoVar iVar)))
    , GoMutate starLhs (GoPrefixOp "*" (GoVar eVar))
    , GoMutate fieldLhs rhs
    ]
      | oVar == outVar && iVar == idxVar && starLhs == ("*" <> dstPtr) && eVar == elemVar
      , fieldLhs == (dstPtr <> "." <> fieldPath) ->
          [ GoMutate (outVar <> "[" <> idxVar <> "]") rhs ]
    _ -> map goStmt ss
  goStmt = case _ of
    GoIfElse cond yes no -> GoIfElse cond (goSeq yes) (goSeq no)
    GoBlock inner -> GoBlock (goSeq inner)
    other -> other

isPureLoopInvariant :: Set String -> GoExpr -> Boolean
isPureLoopInvariant forbidden = check
  where
  check = case _ of
    GoVar v -> not (Set.member v forbidden)
    GoInt _ -> true
    GoString _ -> true
    GoRaw r ->
      let t = String.trim r.text
      in t == "true" || t == "false" || not (containsAnyIdent forbidden t) && isSimpleRawLiteral t
    GoRecordFieldAccess inner _ -> check inner
    GoSelector inner _ -> check inner
    GoPrefixOp op inner | op == "!" || op == "-" || op == "^" -> check inner
    GoBinOp op l r
      | op == "+" || op == "-" || op == "*" || op == "&" || op == "|" || op == "^"
          || op == "<<" || op == ">>" || op == "==" || op == "!=" || op == "<" || op == "<="
          || op == ">" || op == ">=" || op == "&&" || op == "||" ->
          check l && check r
    GoCall (GoVar ty) [ arg ]
      | ty == "int64" || ty == "int32" || ty == "uint32" || ty == "uint64" || ty == "float64" ->
          check arg
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "IntAdd" || fn == "IntSub" || fn == "IntMul" || fn == "IntModPos64" || fn == "IntMod"
          || fn == "IntDiv" || fn == "IntDivPos64" || fn == "IntBitAnd" || fn == "IntBitOr"
          || fn == "IntBitXor" || fn == "IntShl" || fn == "IntShr" || fn == "IntZshr" ->
          Array.all check args
    _ -> false

  isSimpleRawLiteral t = t == "int64(0)" || t == "float64(0)" || t == "uint32(0)"

tryUnswitchSingleField
  :: String -> String -> String -> String -> String -> String -> Array GoExpr
  -> Maybe { invCond :: GoExpr, depCond :: GoExpr, directUpdate :: GoExpr, rhs :: GoExpr }
tryUnswitchSingleField valsVar outVar idxVar elemVar failedVar fieldPath = case _ of
  [ GoIfElse (GoBinOp "&&" invCond depCond)
      [ GoMutate fLhs (GoRaw { text: "true" }) ]
      [ GoAssign dstPtr (GoPrefixOp "&" (GoIndex (GoVar oVar) (GoVar iVar)))
      , GoMutate starLhs (GoPrefixOp "*" (GoVar eVar))
      , GoMutate fieldLhs rhs
      ]
  ]
    | fLhs == failedVar && oVar == outVar && iVar == idxVar && starLhs == ("*" <> dstPtr) && eVar == elemVar
    , fieldLhs == (dstPtr <> "." <> fieldPath)
    , isPureLoopInvariant (Set.fromFoldable [ valsVar, outVar, idxVar, elemVar, failedVar, dstPtr ]) invCond ->
        Just { invCond, depCond, directUpdate: GoMutate (elemVar <> "." <> fieldPath) rhs, rhs }
  [ GoIfElse invCond
      [ GoMutate fLhs (GoRaw { text: "true" }) ]
      [ GoAssign dstPtr (GoPrefixOp "&" (GoIndex (GoVar oVar) (GoVar iVar)))
      , GoMutate starLhs (GoPrefixOp "*" (GoVar eVar))
      , GoMutate fieldLhs rhs
      ]
  ]
    | fLhs == failedVar && oVar == outVar && iVar == idxVar && starLhs == ("*" <> dstPtr) && eVar == elemVar
    , fieldLhs == (dstPtr <> "." <> fieldPath)
    , isPureLoopInvariant (Set.fromFoldable [ valsVar, outVar, idxVar, elemVar, failedVar, dstPtr ]) invCond ->
        Just { invCond, depCond: rawGo "true", directUpdate: GoMutate (elemVar <> "." <> fieldPath) rhs, rhs }
  _ -> Nothing

inlineSingleFieldTraverseBlock :: String -> SingleFieldInfo -> GoExpr -> Maybe GoExpr
inlineSingleFieldTraverseBlock scratchVar sf = case _ of
  GoAssign _ (GoCall (GoFuncLit []
    [ a0@(GoAssign valsVar _)
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , failedInit@(GoAssign failedVar (GoRaw { text: "false" }))
    , GoForRange hdr loopBody
    , GoIfElse (GoVar failedVar2) _ []
    ] (GoStructValue "Data.Maybe.Maybe" _ [ GoVar outVar2, GoRaw { text: "true" } ]) _) [])
    | valsVar2 == valsVar && outVar2 == outVar && failedVar2 == failedVar
    , Just { idxVar, valVar: Nothing, rangeVar } <- parseRangeHeader hdr
    , rangeVar == valsVar
    , Just { head: elemBind@(GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar)))), tail } <- Array.uncons loopBody
    , rVar == valsVar && iVar == idxVar ->
        let
          commitIdx = "__ci_" <> idxVar
          commitLoop = GoForRange (commitIdx <> " := range " <> valsVar)
            [ GoMutate (valsVar <> "[" <> commitIdx <> "]." <> sf.fieldPath) (GoIndex (GoVar outVar) (GoVar commitIdx)) ]
        in
          case tryUnswitchSingleField valsVar outVar idxVar elemVar failedVar sf.fieldPath tail of
            Just u ->
              let
                fastLoop = GoForRange hdr [ elemBind, u.directUpdate ]
                slowBody =
                  [ elemBind
                  , GoIfElse u.depCond
                      [ GoMutate failedVar (rawGo "true") ]
                      [ GoMutate (outVar <> "[" <> idxVar <> "]") u.rhs ]
                  ]
                slowStmts =
                  [ buildSingleFieldResize scratchVar valsVar sf.fieldGoTy
                  , GoAssign outVar (rawGo (scratchVar <> "[:len(" <> valsVar <> ")]"))
                  , failedInit
                  , GoForRange hdr slowBody
                  , GoIfElse (GoPrefixOp "!" (GoVar failedVar)) [ commitLoop ] []
                  ]
              in
                Just $ GoBlock [ a0, GoIfElse (GoPrefixOp "!" u.invCond) [ fastLoop ] slowStmts ]
            Nothing ->
              let
                rewrittenBody = Array.cons elemBind (rewriteSingleFieldLoopBody outVar idxVar elemVar sf.fieldPath tail)
              in
                Just $ GoBlock
                  [ a0
                  , buildSingleFieldResize scratchVar valsVar sf.fieldGoTy
                  , GoAssign outVar (rawGo (scratchVar <> "[:len(" <> valsVar <> ")]"))
                  , failedInit
                  , GoForRange hdr rewrittenBody
                  , GoIfElse (GoPrefixOp "!" (GoVar failedVar)) [ commitLoop ] []
                  ]
  _ -> Nothing

rewriteSingleFieldTraverseStmt :: String -> SingleFieldInfo -> GoExpr -> GoExpr
rewriteSingleFieldTraverseStmt scratchVar sf expr = case mapGoExprChildren (rewriteSingleFieldTraverseStmt scratchVar sf) expr of
  GoCall (GoFuncLit []
    [ a0@(GoAssign valsVar _)
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , failedInit@(GoAssign failedVar (GoRaw { text: "false" }))
    , GoForRange hdr loopBody
    , failCheck
    ] (GoStructValue "Data.Maybe.Maybe" retSlots [ GoVar outVar2, GoRaw { text: "true" } ]) retTy@(TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray _, TypeBool ])) []
    | valsVar2 == valsVar && outVar2 == outVar
    , Just { idxVar, valVar: Nothing, rangeVar } <- parseRangeHeader hdr
    , rangeVar == valsVar
    , Just { head: elemBind@(GoAssign elemVar (GoPrefixOp "&" (GoIndex (GoVar rVar) (GoVar iVar)))), tail } <- Array.uncons loopBody
    , rVar == valsVar && iVar == idxVar ->
        let
          commitIdx = "__ci_" <> idxVar
          commitLoop = GoForRange (commitIdx <> " := range " <> valsVar)
            [ GoMutate (valsVar <> "[" <> commitIdx <> "]." <> sf.fieldPath) (GoIndex (GoVar outVar) (GoVar commitIdx)) ]
          okRet = GoStructValue "Data.Maybe.Maybe" retSlots [ GoVar valsVar, rawGo "true" ]
        in
          case tryUnswitchSingleField valsVar outVar idxVar elemVar failedVar sf.fieldPath tail of
            Just u ->
              let
                fastLoop = GoForRange hdr [ elemBind, u.directUpdate ]
                slowBody =
                  [ elemBind
                  , GoIfElse u.depCond
                      [ GoMutate failedVar (rawGo "true") ]
                      [ GoMutate (outVar <> "[" <> idxVar <> "]") u.rhs ]
                  ]
                slowStmts =
                  [ buildSingleFieldResize scratchVar valsVar sf.fieldGoTy
                  , GoAssign outVar (rawGo (scratchVar <> "[:len(" <> valsVar <> ")]"))
                  , failedInit
                  , GoForRange hdr slowBody
                  , failCheck
                  , commitLoop
                  ]
              in
                GoCall (GoFuncLit []
                  [ a0
                  , GoIfElse (GoPrefixOp "!" u.invCond) [ fastLoop, GoReturn okRet ] slowStmts
                  ] okRet retTy) []
            Nothing ->
              let
                rewrittenBody = Array.cons elemBind (rewriteSingleFieldLoopBody outVar idxVar elemVar sf.fieldPath tail)
              in
                GoCall (GoFuncLit []
                  [ a0
                  , buildSingleFieldResize scratchVar valsVar sf.fieldGoTy
                  , GoAssign outVar (rawGo (scratchVar <> "[:len(" <> valsVar <> ")]"))
                  , failedInit
                  , GoForRange hdr rewrittenBody
                  , failCheck
                  , commitLoop
                  ] okRet retTy) []
  other -> other

rewriteInPlaceMapStmt :: GoExpr -> GoExpr
rewriteInPlaceMapStmt expr = case mapGoExprChildren rewriteInPlaceMapStmt expr of
  GoCall (GoFuncLit []
    [ a0@(GoAssign valsVar _)
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , loop@(GoForRange hdr loopBody)
    ] ret@(GoVar outVar2) retTy@(TypeNativeArray (TypeRecord _))) []
    | valsVar2 == valsVar && outVar2 == outVar ->
        case tryInPlaceFieldMutate valsVar outVar hdr loopBody of
          Just directLoop ->
            GoCall (GoFuncLit []
              [ a0
              , directLoop
              ] (GoVar valsVar) retTy) []
          Nothing ->
            GoCall (GoFuncLit []
              [ a0
              , GoAssign outVar (GoVar valsVar)
              , loop
              ] ret retTy) []
  GoCall (GoFuncLit []
    [ a0@(GoAssign valsVar _)
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , loop@(GoForRange _ _)
    ] ret@(GoVar outVar2) retTy@(TypeNativeArray _)) []
    | valsVar2 == valsVar && outVar2 == outVar ->
        GoCall (GoFuncLit []
          [ a0
          , GoAssign outVar (GoVar valsVar)
          , loop
          ] ret retTy) []
  other -> other

tryInPlaceFieldMutate :: String -> String -> String -> Array GoExpr -> Maybe GoExpr
tryInPlaceFieldMutate valsVar outVar hdr loopBody = do
  { idxVar, valVar: mbValVar, rangeVar } <- parseRangeHeader hdr
  valVar <- mbValVar
  if rangeVar /= valsVar then Nothing
  else case loopBody of
    [ GoAssign xVar (GoVar valVar2)
    , GoMutate lhs (GoRecordUpdateNative _ (GoVar xVar2) updates)
    ]
      | valVar2 == valVar && xVar2 == xVar && lhs == (outVar <> "[" <> idxVar <> "]") -> do
          flat <- flattenRecordUpdatePaths xVar updates
          if Array.null flat || not (Array.all (\u -> onlyFieldReadsOf xVar u.rhs) flat) then Nothing
          else
            let
              ptrBind = GoAssign xVar (GoPrefixOp "&" (GoIndex (GoVar valsVar) (GoVar idxVar)))
              writes = case flat of
                [ single ] ->
                  [ GoMutate (xVar <> "." <> single.path) single.rhs ]
                many ->
                  Array.mapWithIndex (\k u -> GoAssign ("__iu_" <> show k) u.rhs) many
                    <> Array.mapWithIndex (\k u -> GoMutate (xVar <> "." <> u.path) (GoVar ("__iu_" <> show k))) many
            in
              Just (GoForRange (idxVar <> " := range " <> valsVar) (Array.cons ptrBind writes))
    _ -> Nothing

onlyFieldReadsOf :: String -> GoExpr -> Boolean
onlyFieldReadsOf ident = go
  where
  go = case _ of
    GoVar v -> v /= ident
    GoRecordFieldAccess (GoVar v) _ | v == ident -> true
    GoRaw r -> not (containsIdent ident r.text)
    GoMutate lhs rhs -> not (containsIdent ident lhs) && go rhs
    GoForRange hdr ss -> not (containsIdent ident hdr) && Array.all go ss
    other -> allGoExprChildren go other

flattenRecordUpdatePaths :: String -> Array (Tuple String GoExpr) -> Maybe (Array { path :: String, rhs :: GoExpr })
flattenRecordUpdatePaths baseVar updates =
  let
    step acc (Tuple prop val) =
      if Set.member prop acc.seen then Nothing
      else do
        expanded <- expand (GoRecordFieldAccess (GoVar baseVar) prop) (recordFieldName prop) val
        Just { seen: Set.insert prop acc.seen, out: acc.out <> expanded }

    expand expectedOrig prefix = case _ of
      GoRecordUpdateNative _ innerOrig innerUpdates | innerOrig == expectedOrig ->
        map _.out $ foldl
          (\mbA (Tuple p v) -> do
            a <- mbA
            if Set.member p a.seen then Nothing
            else do
              ex <- expand (GoRecordFieldAccess expectedOrig p) (prefix <> "." <> recordFieldName p) v
              Just { seen: Set.insert p a.seen, out: a.out <> ex })
          (Just { seen: Set.empty, out: [] })
          innerUpdates
      other -> Just [ { path: prefix, rhs: other } ]
  in
    map _.out (foldl (\mbAcc u -> mbAcc >>= flip step u) (Just { seen: Set.empty, out: [] }) updates)

rewriteScratchTraverseStmt :: String -> GoType -> GoExpr -> GoExpr
rewriteScratchTraverseStmt scratchVar elemTy expr = case mapGoExprChildren (rewriteScratchTraverseStmt scratchVar elemTy) expr of
  GoCall (GoFuncLit []
    [ a0@(GoAssign valsVar _)
    , GoAssign outVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ GoVar valsVar2 ] ])
    , failedInit
    , loop@(GoForRange _ _)
    , failCheck
    ] okRet retTy@(TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray _, TypeBool ])) []
    | valsVar2 == valsVar ->
        let
          sliceTypeStr = goTypeToStr (TypeNativeArray elemTy)
          allocOrReuse = GoIfElse
            (GoBinOp "<" (GoCall (GoVar "cap") [ GoVar scratchVar ]) (GoCall (GoVar "len") [ GoVar valsVar ]))
            [ GoMutate scratchVar (GoCall (GoVar "make") [ rawGo sliceTypeStr, GoCall (GoVar "len") [ GoVar valsVar ] ]) ]
            [ GoIfElse
                (GoBinOp "<" (GoCall (GoVar "len") [ GoVar valsVar ]) (GoCall (GoVar "len") [ GoVar scratchVar ]))
                [ rawGo ("clear(" <> scratchVar <> "[len(" <> valsVar <> "):])") ]
                []
            , rawGo (scratchVar <> " = " <> scratchVar <> "[:len(" <> valsVar <> ")]")
            ]
        in
          GoCall (GoFuncLit []
            [ a0
            , allocOrReuse
            , GoAssign outVar (rawGo (scratchVar <> "[:len(" <> valsVar <> ")]"))
            , failedInit
            , loop
            , failCheck
            , GoMutate scratchVar (GoVar valsVar)
            ] okRet retTy) []
  other -> other

--------------------------------------------------------------------------------
-- 7. Small Syntactic Helpers
--------------------------------------------------------------------------------

parseRangeHeader :: String -> Maybe { idxVar :: String, valVar :: Maybe String, rangeVar :: String }
parseRangeHeader hdr =
  case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let
        rangeVar = String.trim rhs
      in
        if not (isSimpleIdent rangeVar) then Nothing
        else case map String.trim (String.split (Pattern ",") lhs) of
          [ idxVar, valVar ] | isSimpleIdent idxVar && isSimpleIdent valVar ->
            Just { idxVar, valVar: Just valVar, rangeVar }
          [ idxVar ] | isSimpleIdent idxVar ->
            Just { idxVar, valVar: Nothing, rangeVar }
          _ -> Nothing
    _ -> Nothing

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

isEndBranchLabel :: String -> Boolean
isEndBranchLabel text =
  let t = String.trim text
  in String.indexOf (Pattern "end_branch_") t == Just 0
    && String.indexOf (Pattern ":") t == Just (String.length t - 1)

isDiscardStmt :: Map String TrackedKind -> String -> Boolean
isDiscardStmt env text = case String.stripPrefix (Pattern "_ = ") (String.trim text) of
  Just v -> Map.member (String.trim v) env
  Nothing -> false

isFailExpr :: GoExpr -> Boolean
isFailExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoRaw r -> String.indexOf (Pattern "gopurs_runtime.Fail") (String.trim r.text) == Just 0
  _ -> false

callTargetName :: GoExpr -> Maybe String
callTargetName = case _ of
  GoRef (SymbolReference sym) -> Just sym.name
  GoRef (LocalReference name) -> Just name
  GoVar name -> Just name
  _ -> Nothing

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

-- Fail-closed alpha-equivalence check on two Go statement sequences under an
-- initial variable renaming `ren` (e.g. `updVar -> oldRecVar`). Used to prove
-- that both arms of a tail-split rollback execute the exact same continuation.
stmtsAlphaEq :: Map String String -> Array GoExpr -> Array GoExpr -> Boolean
stmtsAlphaEq initRen xs ys = go initRen 0
  where
  n = Array.length xs
  go ren i
    | n /= Array.length ys = false
    | i >= n = true
    | otherwise = case Array.index xs i, Array.index ys i of
        Just sx, Just sy -> case stepStmt ren sx sy of
          Just ren' -> go ren' (i + 1)
          Nothing -> false
        _, _ -> false

  lookupRen ren v = case Map.lookup v ren of
    Just v' -> v'
    Nothing -> v

  bindVar ren v1 v2 =
    let
      base = Map.insert v1 v2 ren
    in
      case String.stripPrefix (Pattern "__t") v1, String.stripPrefix (Pattern "__t") v2 of
        Just s1, Just s2 -> Map.insert ("end_branch_" <> s1) ("end_branch_" <> s2) base
        _, _ -> base

  parseUninitDeclWithType text = do
    let t = String.trim text
    if String.contains (Pattern "=") t then Nothing
    else do
      rest <- String.stripPrefix (Pattern "var ") t
      spaceIdx <- String.indexOf (Pattern " ") rest
      let
        dst = String.trim (String.take spaceIdx rest)
        tyStr = String.trim (String.drop (spaceIdx + 1) rest)
      if isSimpleIdent dst && not (String.null tyStr) then Just { dst, tyStr }
      else Nothing

  stepStmt ren sx sy = case sx, sy of
    GoRaw r1, GoRaw r2
      | Just d1 <- parseUninitDeclWithType r1.text
      , Just d2 <- parseUninitDeclWithType r2.text
      , d1.tyStr == d2.tyStr ->
          Just (bindVar ren d1.dst d2.dst)
      | Just v1 <- String.stripPrefix (Pattern "_ = ") (String.trim r1.text)
      , Just v2 <- String.stripPrefix (Pattern "_ = ") (String.trim r2.text)
      , lookupRen ren (String.trim v1) == String.trim v2 ->
          Just ren
      | Just l1 <- String.stripPrefix (Pattern "goto ") (String.trim r1.text)
      , Just l2 <- String.stripPrefix (Pattern "goto ") (String.trim r2.text)
      , lookupRen ren (String.trim l1) == String.trim l2 ->
          Just ren
      | Just l1 <- String.stripSuffix (Pattern ":") (String.trim r1.text)
      , Just l2 <- String.stripSuffix (Pattern ":") (String.trim r2.text)
      , lookupRen ren (String.trim l1) == String.trim l2 ->
          Just ren
      | r1.text == r2.text && not (containsAnyIdent (Map.keys ren) r1.text) ->
          Just ren
    GoAssign l1 r1, GoAssign l2 r2
      | isSimpleIdent l1 && isSimpleIdent l2 && exprAlphaEq ren r1 r2 ->
          Just (bindVar ren l1 l2)
    GoMutate l1 r1, GoMutate l2 r2
      | lhsAlphaEq ren l1 l2 && exprAlphaEq ren r1 r2 ->
          Just ren
    GoIfElse c1 y1 n1, GoIfElse c2 y2 n2
      | exprAlphaEq ren c1 c2 && stmtsAlphaEq ren y1 y2 && stmtsAlphaEq ren n1 n2 ->
          Just ren
    GoBlock s1, GoBlock s2
      | stmtsAlphaEq ren s1 s2 ->
          Just ren
    GoForRange h1 b1, GoForRange h2 b2
      | Just p1 <- parseRangeHeader h1
      , Just p2 <- parseRangeHeader h2
      , lookupRen ren p1.rangeVar == p2.rangeVar ->
          let
            ren1 = bindVar ren p1.idxVar p2.idxVar
            mbRen2 = case p1.valVar, p2.valVar of
              Nothing, Nothing -> Just ren1
              Just v1, Just v2 -> Just (bindVar ren1 v1 v2)
              _, _ -> Nothing
          in
            case mbRen2 of
              Just ren2 | stmtsAlphaEq ren2 b1 b2 -> Just ren
              _ -> Nothing
    GoReturn e1, GoReturn e2 | exprAlphaEq ren e1 e2 -> Just ren
    GoContinue l1, GoContinue l2 | l1 == l2 -> Just ren
    _, _ | exprAlphaEq ren sx sy -> Just ren
    _, _ -> Nothing

  lhsAlphaEq ren l1 l2
    | l1 == "_" && l2 == "_" = true
    | isSimpleIdent l1 && isSimpleIdent l2 = lookupRen ren l1 == l2
    | otherwise = l1 == l2 && not (containsAnyIdent (Map.keys ren) l1)

  arrayAlphaEq ren a1 a2 =
    Array.length a1 == Array.length a2
      && Array.all identity (Array.zipWith (exprAlphaEq ren) a1 a2)

  paramsBind ren ps1 ps2
    | Array.length ps1 /= Array.length ps2 = Nothing
    | otherwise =
        foldl
          (\mbR (Tuple (Tuple n1 t1) (Tuple n2 t2)) -> do
            r <- mbR
            if goTypeToStr t1 == goTypeToStr t2 then Just (bindVar r n1 n2) else Nothing)
          (Just ren)
          (Array.zip ps1 ps2)

  exprAlphaEq ren e1 e2 = case e1, e2 of
    GoVar v1, GoVar v2 -> lookupRen ren v1 == v2
    GoRef (LocalReference v1), GoRef (LocalReference v2) -> lookupRen ren v1 == v2
    GoRef r1, GoRef r2 -> r1 == r2
    GoInt a, GoInt b -> a == b
    GoString a, GoString b -> a == b
    GoBinOp op1 l1 r1, GoBinOp op2 l2 r2 -> op1 == op2 && exprAlphaEq ren l1 l2 && exprAlphaEq ren r1 r2
    GoPrefixOp op1 a1, GoPrefixOp op2 a2 -> op1 == op2 && exprAlphaEq ren a1 a2
    GoCall f1 a1, GoCall f2 a2 -> exprAlphaEq ren f1 f2 && arrayAlphaEq ren a1 a2
    GoRecordFieldAccess b1 f1, GoRecordFieldAccess b2 f2 -> normField f1 == normField f2 && exprAlphaEq ren b1 b2
    GoSelector b1 f1, GoSelector b2 f2 -> f1 == f2 && exprAlphaEq ren b1 b2
    GoStructAccess b1 i1, GoStructAccess b2 i2 -> i1 == i2 && exprAlphaEq ren b1 b2
    GoIndex b1 i1, GoIndex b2 i2 -> exprAlphaEq ren b1 b2 && exprAlphaEq ren i1 i2
    GoStructValue n1 ts1 as1, GoStructValue n2 ts2 as2 ->
      n1 == n2 && map goTypeToStr ts1 == map goTypeToStr ts2 && arrayAlphaEq ren as1 as2
    GoRecordUpdateNative t1 b1 u1, GoRecordUpdateNative t2 b2 u2 ->
      goTypeToStr t1 == goTypeToStr t2
        && exprAlphaEq ren b1 b2
        && Array.length u1 == Array.length u2
        && Array.all identity (Array.zipWith (\(Tuple k1 v1) (Tuple k2 v2) -> normField k1 == normField k2 && exprAlphaEq ren v1 v2) u1 u2)
    GoTypeApply f1 ts1, GoTypeApply f2 ts2 ->
      exprAlphaEq ren f1 f2 && map goTypeToStr ts1 == map goTypeToStr ts2
    GoFuncLit ps1 s1 ret1 ty1, GoFuncLit ps2 s2 ret2 ty2
      | goTypeToStr ty1 == goTypeToStr ty2
      , Just ren' <- paramsBind ren ps1 ps2 ->
          stmtsAlphaEq ren' (Array.snoc s1 (GoReturn ret1)) (Array.snoc s2 (GoReturn ret2))
    GoFuncBlock ps1 s1 ty1, GoFuncBlock ps2 s2 ty2
      | goTypeToStr ty1 == goTypeToStr ty2
      , Just ren' <- paramsBind ren ps1 ps2 ->
          stmtsAlphaEq ren' s1 s2
    GoRaw r1, GoRaw r2 ->
      r1.text == r2.text && not (containsAnyIdent (Map.keys ren) r1.text)
    _, _ -> false

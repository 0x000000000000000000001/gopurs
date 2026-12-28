module Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse
  ( allSliceOrdMapInsertsFresh
  , fuseConcatMemberExpr
  , fuseLookupInsertExpr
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
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent, isSimpleIdent, mapGoExprChildren, normField)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny, extractBranchGroup)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse.HitRewrite (collectExprVars, exprMayMutateMap, isPureKeyOrMapExpr)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse.LookupInsert (FuseCallbacks, tryFuseLookup)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (FnInfo, Slot(..), refName)

-- Zero-allocation ConcatString{2,3} + OrdMapMemberStr fusion.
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
    other -> mapGoExprChildren go other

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

-- Fail-closed module-level proof that every slice value inserted into a typed
-- OrdMap in this module is freshly allocated (never aliased across keys or
-- from a live subslice). When true AND `OrdMapIsFreshOwned(m)` holds at
-- runtime (owned map started from `empty`), `*slot = snoc(v, x)` inside the
-- hit branch can safely use `*slot = AppendGrow(v, x)` without copying.
allSliceOrdMapInsertsFresh :: Map String FnInfo -> Array GoDecl -> Boolean
allSliceOrdMapInsertsFresh fnMap decls =
  let freshSlots = computeFreshSliceReturnSlots fnMap
  in Array.all (declFreshOk freshSlots) decls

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
  GoCall (GoSelector (GoVar "gopurs_runtime") "PrependCopySlice") [ _, _ ] -> true
  GoCall (GoRef ref) [ _, _ ] ->
    let n = refName ref
    in n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
  GoCall (GoVar n) [ _, _ ] ->
    n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
  GoVar v -> case Map.lookup v callBinds of
    Just fnName -> Set.member (Tuple fnName BareSlot) freshSlots
    Nothing -> false
  GoRecordFieldAccess (GoVar v) f -> case Map.lookup v callBinds of
    Just fnName -> Set.member (Tuple fnName (FieldPath [ normField f ])) freshSlots
    Nothing -> false
  GoRecordAccess (GoVar v) f -> case Map.lookup v callBinds of
    Just fnName -> Set.member (Tuple fnName (FieldPath [ normField f ])) freshSlots
    Nothing -> false
  GoStructAccess (GoVar v) f -> case Map.lookup v callBinds of
    Just fnName -> Set.member (Tuple fnName (FieldPath [ normField f ])) freshSlots
    Nothing -> false
  GoSelector (GoVar v) f -> case Map.lookup v callBinds of
    Just fnName -> Set.member (Tuple fnName (FieldPath [ normField f ])) freshSlots
    Nothing -> false
  _ -> false

isSliceBoxer :: GoExpr -> Boolean
isSliceBoxer = case _ of
  GoFuncBlock _ [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fn) _) ] _ ->
    fn == "BoxTypedSlice" || fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
  GoSelector (GoVar "gopurs_runtime") fn ->
    fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
  _ -> false

declFreshOk :: Set (Tuple String Slot) -> GoDecl -> Boolean
declFreshOk freshSlots = case _ of
  GoFunctionDecl fn -> checkFreshSliceExpr freshSlots Map.empty fn.body
  GoCachedValue b -> checkFreshSliceExpr freshSlots Map.empty b.expression
  GoInitDecl _ e -> checkFreshSliceExpr freshSlots Map.empty e
  _ -> true

checkFreshSliceStmts :: Set (Tuple String Slot) -> Map String String -> Array GoExpr -> Boolean
checkFreshSliceStmts freshSlots binds0 stmts =
  (foldl
    (\acc s ->
      if not acc.ok then acc
      else
        let
          ok' = checkFreshSliceExpr freshSlots acc.binds s
          binds' = case s of
            GoAssign v (GoCall (GoRef ref) _) -> Map.insert v (refName ref) acc.binds
            GoAssign v (GoCall (GoVar fn) _) -> Map.insert v fn acc.binds
            GoAssign v _ -> Map.delete v acc.binds
            _ -> acc.binds
        in { ok: ok', binds: binds' })
    { ok: true, binds: binds0 }
    stmts).ok

checkFreshSliceExpr :: Set (Tuple String Slot) -> Map String String -> GoExpr -> Boolean
checkFreshSliceExpr freshSlots binds = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, valArg, mArg, boxFn ]
      | (fnName == "OrdMapInsertIntTyped" || fnName == "OrdMapInsertStrTyped")
      , isSliceBoxer boxFn ->
          isFreshSliceExpr freshSlots binds valArg && go kArg && go valArg && go mArg
    GoBlock ss -> checkFreshSliceStmts freshSlots binds ss
    GoFor _ ss -> checkFreshSliceStmts freshSlots binds ss
    GoForRange _ ss -> checkFreshSliceStmts freshSlots binds ss
    GoIfElse c y n -> go c && checkFreshSliceStmts freshSlots binds y && checkFreshSliceStmts freshSlots binds n
    GoFuncBlock _ ss _ -> checkFreshSliceStmts freshSlots binds ss
    GoFuncLit _ ss e _ -> checkFreshSliceStmts freshSlots binds ss && go e
    other -> allGoExprChildren go other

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
            TypeNativeArray _ -> Just (FieldPath [ normField k ])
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
      GoCall (GoSelector (GoVar "gopurs_runtime") "PrependCopySlice") [ _, _ ] -> true
      GoCall (GoVar "append") [ GoVar r, _ ] -> Set.member r freshSet
      GoRaw { text } -> isCappedThreeIndexSlice text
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
      FieldPath [ f ] -> case _ of
        GoRecordDict _ props ->
          case Array.find (\(Tuple k _) -> normField k == f) props of
            Just (Tuple _ (GoVar v)) -> Set.member v freshSet
            Just (Tuple _ e) -> isEmptyOrLitSlice e
            Nothing -> false
        _ -> false
      FieldPath _ -> const false

-- Single-probe owned OrdMapLookup{Int,Str,TupleIntInt}Typed + OrdMapInsert*Typed
-- and OrdMapMemberStr + OrdMapInsertStr fusion.
fuseLookupInsertExpr :: Boolean -> GoExpr -> GoExpr
fuseLookupInsertExpr uniqueSliceOrdMaps = go
  where
  cb :: FuseCallbacks
  cb = { goExpr: \e -> go e, fuseStmts: \ss -> fuseStmts ss }

  go = case _ of
    GoBlock ss -> GoBlock (fuseStmts ss)
    GoFor l ss -> GoFor l (fuseStmts ss)
    GoForRange h ss -> GoForRange h (fuseStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (fuseStmts y) (fuseStmts n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (fuseStmts ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (fuseStmts ss) (go e) ty
    other -> mapGoExprChildren go other

  fuseStmts :: Array GoExpr -> Array GoExpr
  fuseStmts stmts = step 0 []
    where
    n = Array.length stmts

    step i acc
      | i >= n = acc
      | otherwise = case tryFuseLookup uniqueSliceOrdMaps cb i stmts of
          Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
          Nothing -> case tryFuseMemberInsertStr cb i stmts of
            Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
            Nothing -> case Array.index stmts i of
              Just s -> step (i + 1) (Array.snoc acc (go s))
              Nothing -> acc

-- Single-probe owned OrdMapMemberStr + OrdMapInsertStr fusion.
-- Rewrites:
--   if OrdMapMemberStr(k, m) { <present> } else { ... OrdMapInsertStr(k, v, m) ... }
-- (both GoIfElse and 2-arm goto branch groups) into:
--   __omia_m, __omia_ok := gopurs_runtime.OrdMapInsertStrIfAbsent(k, v, m)
--   if !__omia_ok { <present> } else { ... __omia_m ... }
-- whenever `k` and `m` are pure, `v` is a total pure expression not mutating
-- `m`, `<present>` does not mutate `m`, and `<absent>` contains a single
-- matching `OrdMapInsertStr(k, v, m)` with no other mutation of `m`.
matchMemberStrCond :: GoExpr -> Maybe { kExpr :: GoExpr, mExpr :: GoExpr, negated :: Boolean }
matchMemberStrCond = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ kExpr, mExpr ] ->
    Just { kExpr, mExpr, negated: false }
  GoPrefixOp "!" (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ kExpr, mExpr ]) ->
    Just { kExpr, mExpr, negated: true }
  _ -> Nothing

tryFuseMemberInsertStr
  :: FuseCallbacks
  -> Int
  -> Array GoExpr
  -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
tryFuseMemberInsertStr cb idx stmts =
  let
    resMapVar = "__omia_m_" <> show idx
    resOkVar = "__omia_ok_" <> show idx
    tryBody kExpr mExpr presentStmts absentStmts =
      if not (isPureKeyOrMapExpr kExpr && isPureKeyOrMapExpr mExpr) then Nothing
      else
        let
          kStr = printGoExpr kExpr
          mStr = printGoExpr mExpr
          kmVars = Set.union (collectExprVars kExpr) (collectExprVars mExpr)
        in
          if Array.any (exprMayMutateMap mStr kmVars) presentStmts then Nothing
          else case rewriteSingleInsertStr kStr mStr kmVars resMapVar absentStmts of
            Just { valExpr, stmts: absentStmts' }
              | isTotalPureExpr valExpr
              , not (exprMayMutateMap mStr kmVars valExpr) ->
                  let
                    Tuple helperFn rawValExpr = case valExpr of
                      GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ innerInt ] ->
                        Tuple "OrdMapInsertStrIntIfAbsent" innerInt
                      _ ->
                        Tuple "OrdMapInsertStrIfAbsent" valExpr
                    callArgs = String.joinWith ", " [ printGoExpr (cb.goExpr kExpr), printGoExpr (cb.goExpr rawValExpr), printGoExpr (cb.goExpr mExpr) ]
                    bindStmt = rawGo (resMapVar <> ", " <> resOkVar <> " := gopurs_runtime." <> helperFn <> "(" <> callArgs <> ")")
                    discardStmt = GoMutate "_" (GoVar resMapVar)
                  in Just { bindStmts: [ bindStmt, discardStmt ], absentStmts: absentStmts' }
            _ -> Nothing
  in case Array.index stmts idx of
    Just (GoIfElse cond yes no) | not (Array.null no) -> do
      mc <- matchMemberStrCond cond
      let
        presentStmts = if mc.negated then no else yes
        absentStmts = if mc.negated then yes else no
      r <- tryBody mc.kExpr mc.mExpr presentStmts absentStmts
      let
        newCond = if mc.negated then GoVar resOkVar else GoPrefixOp "!" (GoVar resOkVar)
        yes' = cb.fuseStmts (if mc.negated then r.absentStmts else presentStmts)
        no' = cb.fuseStmts (if mc.negated then presentStmts else r.absentStmts)
      Just { emitted: r.bindStmts <> [ GoIfElse newCond yes' no' ], nextIdx: idx + 1 }
    Just _ -> do
      grp <- extractBranchGroup idx stmts
      case grp.arms of
        [ arm1, arm2 ]
          | Array.null arm1.condStmts
          , Array.null arm2.condStmts
          , Just cond <- arm1.mbCond
          , Nothing <- arm2.mbCond -> do
              mc <- matchMemberStrCond cond
              let
                presentStmts = if mc.negated then arm2.body else arm1.body
                absentStmts = if mc.negated then arm1.body else arm2.body
              r <- tryBody mc.kExpr mc.mExpr presentStmts absentStmts
              case Array.index stmts (grp.nextIdx - 1) of
                Just (GoRaw lblRaw) | Just endLbl <- String.stripSuffix (Pattern ":") lblRaw.text ->
                  let
                    newCond = if mc.negated then GoVar resOkVar else GoPrefixOp "!" (GoVar resOkVar)
                    arm1Body = cb.fuseStmts (if mc.negated then r.absentStmts else arm1.body)
                    arm2Body = cb.fuseStmts (if mc.negated then arm2.body else r.absentStmts)
                    rebuilt =
                      r.bindStmts <>
                      [ rawGo "{"
                      , GoIfElse newCond (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                      , rawGo "}"
                      , rawGo "{"
                      ] <> arm2Body <>
                      [ rawGo "}"
                      , rawGo (endLbl <> ":")
                      ]
                  in Just { emitted: rebuilt, nextIdx: grp.nextIdx }
                _ -> Nothing
        _ -> Nothing
    Nothing -> Nothing

rewriteSingleInsertStr
  :: String -> String -> Set String -> String -> Array GoExpr
  -> Maybe { valExpr :: GoExpr, stmts :: Array GoExpr }
rewriteSingleInsertStr kStr mStr kmVars replVar stmts =
  let
    step { found, bad, out } s =
      if bad then { found, bad: true, out }
      else case rwStmt found s of
        { found: f', bad: b', stmt: s' } -> { found: f', bad: b', out: Array.snoc out s' }
    res = foldl step { found: Nothing, bad: false, out: [] } stmts
  in case res.found of
    Just valExpr | not res.bad -> Just { valExpr, stmts: res.out }
    _ -> Nothing
  where
  rwStmt found s = case s of
    GoMutate lhs rhs ->
      if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars) then
        { found, bad: true, stmt: s }
      else
        let r = rwExpr found rhs
        in { found: r.found, bad: r.bad, stmt: GoMutate lhs r.expr }
    GoAssign v rhs ->
      if Set.member v kmVars then
        { found, bad: true, stmt: s }
      else
        let r = rwExpr found rhs
        in { found: r.found, bad: r.bad, stmt: GoAssign v r.expr }
    GoReturn rhs ->
      let r = rwExpr found rhs
      in { found: r.found, bad: r.bad, stmt: GoReturn r.expr }
    _ ->
      if exprMayMutateMap mStr kmVars s then { found, bad: true, stmt: s }
      else { found, bad: false, stmt: s }

  rwExpr found expr = case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStr") [ kArg, vArg, mArg ]
      | printGoExpr kArg == kStr
      , printGoExpr mArg == mStr ->
          case found of
            Nothing -> { found: Just vArg, bad: false, expr: GoVar replVar }
            Just _ -> { found, bad: true, expr }
    GoRecordDict ty ps ->
      let r = rwPairs found ps
      in { found: r.found, bad: r.bad, expr: GoRecordDict ty r.pairs }
    GoRecordUpdateNative ty o ps ->
      let
        ro = rwExpr found o
        rp = rwPairs ro.found ps
      in { found: rp.found, bad: ro.bad || rp.bad, expr: GoRecordUpdateNative ty ro.expr rp.pairs }
    GoStructValue n tys args ->
      let ra = rwArgs found args
      in { found: ra.found, bad: ra.bad, expr: GoStructValue n tys ra.args }
    GoConstructor n sym tys args ->
      let ra = rwArgs found args
      in { found: ra.found, bad: ra.bad, expr: GoConstructor n sym tys ra.args }
    other ->
      { found, bad: exprMayMutateMap mStr kmVars other, expr: other }

  rwPairs f0 ps = foldl
    (\acc (Tuple f e) ->
      if acc.bad then acc
      else
        let r = rwExpr acc.found e
        in { found: r.found, bad: r.bad, pairs: Array.snoc acc.pairs (Tuple f r.expr) })
    { found: f0, bad: false, pairs: [] }
    ps

  rwArgs f0 args = foldl
    (\acc e ->
      if acc.bad then acc
      else
        let r = rwExpr acc.found e
        in { found: r.found, bad: r.bad, args: Array.snoc acc.args r.expr })
    { found: f0, bad: false, args: [] }
    args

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

-- Recognize Go 3-index full-slice expressions `arr[lo:hi:hi]` whose capacity is
-- strictly capped at `len` (zero spare capacity, so downstream `AppendGrow` can
-- never overwrite elements past `hi` in the backing array).
isCappedThreeIndexSlice :: String -> Boolean
isCappedThreeIndexSlice raw =
  let t = String.trim raw
  in case String.indexOf (Pattern "[") t, String.stripSuffix (Pattern "]") t of
    Just openIdx, Just withoutClose ->
      let
        arrPart = String.trim (CU.take openIdx t)
        sliceSpec = CU.drop (openIdx + 1) withoutClose
        parts = map String.trim (String.split (Pattern ":") sliceSpec)
      in case parts of
        [ lo, hi1, hi2 ] ->
          isSimpleIdent arrPart && lo /= "" && hi1 /= "" && hi1 == hi2
        _ -> false
    _, _ -> false

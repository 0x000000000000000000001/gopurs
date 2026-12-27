-- | General Go-AST pass that:
-- |
-- | 1. Fuses `UnboxIntArray(ArraySliceValue(lo, hi, arr))` directly into
-- |    `gopurs_runtime.UnboxIntArraySlice(lo, hi, arr)`, eliminating the
-- |    intermediate sliced array allocation and copy.
-- | 2. Scalarizes local, provably non-escaping `STArray` handles
-- |    (`arr := gopurs_runtime.STArrayNew()`) whose only operations are typed
-- |    pushes (`STArrayPush{Int,Float,String,}{Fast,}`), `STArrayLength`, and
-- |    `STArrayUnsafeFreeze` / `STArrayFreeze` into plain Go slices
-- |    (`[]int64`, `[]float64`, `[]string`, `[]gopurs_runtime.Value`).
-- |    When a scalarized handle is never mutated after `STArrayUnsafeFreeze` and
-- |    the frozen result is consumed solely by its matching unboxer
-- |    (`UnboxIntArray`, `Float64Slice`, `StringSlice`, `ArrayValues`), the
-- |    frozen local transfers the Go slice directly with zero copy and zero
-- |    intermediate `[]int32` -> `[]int64` widening.
module Gopurs.Opt.Linear.LocalSTArrays
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, mapGoExprChildren)

data ArrKind
  = ArrInt64
  | ArrFloat64
  | ArrString
  | ArrValue
  | ArrStructPtr String String -- fullPath, tagHash

derive instance eqArrKind :: Eq ArrKind

type ArrPlan =
  { kind :: ArrKind
  , needsCopyOnFreeze :: Boolean
  }

optimizeDecls :: Array GoDecl -> Array GoDecl
optimizeDecls = map optimizeDecl

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn ->
    let
      params = Set.fromFoldable (map fst fn.params)
      paramPtrTypes = Map.fromFoldable $ Array.mapMaybe
        (\(Tuple p ty) -> case ty of
          TypeStructPointer sp | Array.null sp.typeArgs -> Just (Tuple p sp.fullPath)
          _ -> Nothing)
        fn.params
      body1 = fuseUnboxIntArraySlice fn.body
      body2 = optimizeBody params paramPtrTypes body1
    in
      GoFunctionDecl (fn { body = body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = optimizeBody Set.empty Map.empty (fuseUnboxIntArraySlice b.expression) })
  GoInitDecl sym expr ->
    GoInitDecl sym (optimizeBody Set.empty Map.empty (fuseUnboxIntArraySlice expr))
  other -> other

-- =============================================================================
-- 1. UnboxIntArray(ArraySliceValue(lo, hi, arr)) -> UnboxIntArraySlice(lo, hi, arr)
-- =============================================================================

fuseUnboxIntArraySlice :: GoExpr -> GoExpr
fuseUnboxIntArraySlice = go
  where
  go expr =
    let stepped = mapGoExprChildren go expr
    in case stepped of
      GoUnboxIntArray (GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySliceValue") [ lo, hi, arr ]) ->
        GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArraySlice") [ lo, hi, arr ]
      GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArray") [ GoCall (GoSelector (GoVar "gopurs_runtime") "ArraySliceValue") [ lo, hi, arr ] ] ->
        GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArraySlice") [ lo, hi, arr ]
      _ -> stepped

-- =============================================================================
-- 2. Non-escaping local STArrayNew() -> plain Go slice scalarization
-- =============================================================================

type Analysis =
  { declCounts :: Map String Int
  , newArrays :: Set String
  , kinds :: Map String ArrKind
  , badVars :: Set String
  , mutatedVars :: Set String
  , hasSafeFreeze :: Set String
  }

emptyAnalysis :: Analysis
emptyAnalysis =
  { declCounts: Map.empty
  , newArrays: Set.empty
  , kinds: Map.empty
  , badVars: Set.empty
  , mutatedVars: Set.empty
  , hasSafeFreeze: Set.empty
  }

incDecl :: String -> Analysis -> Analysis
incDecl v st = st { declCounts = Map.alter (\m -> Just (fromMaybe 0 m + 1)) v st.declCounts }

markBad :: String -> Analysis -> Analysis
markBad v st = st { badVars = Set.insert v st.badVars }

recordKind :: String -> ArrKind -> Analysis -> Analysis
recordKind v k st = case Map.lookup v st.kinds of
  Nothing -> st { kinds = Map.insert v k st.kinds }
  Just prev | prev == k -> st
  Just _ -> markBad v st

matchPushCall :: GoExpr -> Maybe { arrVar :: String, valExpr :: GoExpr, kind :: ArrKind, isFast :: Boolean }
matchPushCall = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ GoVar arrVar, valExpr ] ->
    case fnName of
      "STArrayPushIntFast" -> Just { arrVar, valExpr, kind: ArrInt64, isFast: true }
      "STArrayPushInt" -> Just { arrVar, valExpr, kind: ArrInt64, isFast: false }
      "STArrayPushFloatFast" -> Just { arrVar, valExpr, kind: ArrFloat64, isFast: true }
      "STArrayPushFloat" -> Just { arrVar, valExpr, kind: ArrFloat64, isFast: false }
      "STArrayPushStringFast" -> Just { arrVar, valExpr, kind: ArrString, isFast: true }
      "STArrayPushString" -> Just { arrVar, valExpr, kind: ArrString, isFast: false }
      "STArrayPushFast" -> Just { arrVar, valExpr, kind: ArrValue, isFast: true }
      "STArrayPush" -> Just { arrVar, valExpr, kind: ArrValue, isFast: false }
      _ -> Nothing
  _ -> Nothing

matchFreezeCall :: GoExpr -> Maybe { arrVar :: String, isUnsafe :: Boolean }
matchFreezeCall = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar arrVar ] ->
    Just { arrVar, isUnsafe: true }
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayFreeze") [ GoVar arrVar ] ->
    Just { arrVar, isUnsafe: false }
  _ -> Nothing

matchLengthCall :: GoExpr -> Maybe String
matchLengthCall = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrVar ] ->
    Just arrVar
  _ -> Nothing

optimizeBody :: Set String -> Map String String -> GoExpr -> GoExpr
optimizeBody paramNames paramPtrTypes body =
  let
    st = analyzeArrays paramNames body
    plans0 = buildPlans st body
    plans = promoteStructPtrPlans paramPtrTypes plans0 body
  in
    if Map.isEmpty plans then body
    else
      let
        directFrozen = findDirectUnboxedFreezes paramNames plans body
      in
        rewriteArrays plans directFrozen body

analyzeArrays :: Set String -> GoExpr -> Analysis
analyzeArrays paramNames root =
  let
    st0 = emptyAnalysis { badVars = paramNames, mutatedVars = paramNames }
    st1 = visitStmt false root st0
    rawTexts = collectRawTexts root
    cands = Array.fromFoldable st1.newArrays
    badFromRaw = foldl
      (\bad name ->
        if any (\t -> containsIdent name t) rawTexts then Set.insert name bad
        else bad)
      st1.badVars
      cands
  in
    st1 { badVars = badFromRaw }
  where
  visitStmt :: Boolean -> GoExpr -> Analysis -> Analysis
  visitStmt inClosure stmt st = case stmt of
    GoBlock ss -> visitStmts inClosure ss st
    GoFor _ ss -> visitStmts inClosure ss st
    GoForRange _ ss -> visitStmts inClosure ss st
    GoIfElse c y n ->
      visitStmts inClosure n (visitStmts inClosure y (visitExpr inClosure c st))
    GoAssign name (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") []) ->
      let st1 = incDecl name st
      in if inClosure then markBad name st1
         else st1 { newArrays = Set.insert name st1.newArrays }
    GoAssign name rhs ->
      let st1 = incDecl name st
      in case matchPushCall rhs of
        Just p ->
          let st2 = if inClosure then markBad p.arrVar st1 else recordKind p.arrVar p.kind st1
          in visitExpr inClosure p.valExpr st2
        Nothing -> visitExpr inClosure rhs st1
    GoMutate "_" (GoVar _) -> st
    GoMutate lhs rhs ->
      let st1 = if lhs == "_" then st else st { mutatedVars = Set.insert lhs st.mutatedVars, badVars = Set.insert lhs st.badVars }
      in case matchPushCall rhs of
        Just p ->
          let st2 = if inClosure then markBad p.arrVar st1 else recordKind p.arrVar p.kind st1
          in visitExpr inClosure p.valExpr st2
        Nothing -> visitExpr inClosure rhs st1
    GoReturn e -> visitExpr inClosure e st
    other -> visitExpr inClosure other st

  visitStmts :: Boolean -> Array GoExpr -> Analysis -> Analysis
  visitStmts inClosure ss st = foldl (\acc s -> visitStmt inClosure s acc) st ss

  visitExpr :: Boolean -> GoExpr -> Analysis -> Analysis
  visitExpr inClosure expr st = case expr of
    GoVar v -> markBad v st
    GoFuncBlock ps ss _ ->
      let st1 = foldl (\acc (Tuple p _) -> incDecl p (markBad p acc)) st ps
      in visitStmts true ss st1
    GoFuncLit ps ss ret _ ->
      let st1 = foldl (\acc (Tuple p _) -> incDecl p (markBad p acc)) st ps
      in visitExpr true ret (visitStmts true ss st1)
    GoBlock ss -> visitStmts inClosure ss st
    _ | Just arrVar <- matchLengthCall expr ->
        if inClosure then markBad arrVar st else st
    _ | Just f <- matchFreezeCall expr ->
        let st1 = if inClosure then markBad f.arrVar st else st
        in if f.isUnsafe then st1 else st1 { hasSafeFreeze = Set.insert f.arrVar st1.hasSafeFreeze }
    _ -> foldGoExprChildren (\acc child -> visitExpr inClosure child acc) st expr

collectRawTexts :: GoExpr -> Array String
collectRawTexts = go []
  where
  go acc = case _ of
    GoRaw { text } -> Array.snoc acc text
    GoForRange hdr ss -> foldl go (Array.snoc acc hdr) ss
    other -> foldGoExprChildren go acc other

buildPlans :: Analysis -> GoExpr -> Map String ArrPlan
buildPlans st body =
  foldl
    (\acc name ->
      if Map.lookup name st.declCounts == Just 1
        && not (Set.member name st.badVars)
        && not (Set.member name st.mutatedVars) then
        case Map.lookup name st.kinds of
          Just kind ->
            let needsCopy = Set.member name st.hasSafeFreeze || mutatesAfterFreeze name body
            in Map.insert name { kind, needsCopyOnFreeze: needsCopy } acc
          Nothing -> acc
      else acc)
    Map.empty
    (Array.fromFoldable st.newArrays)

-- Conservative sequential + loop check: true if `target` can ever be pushed to
-- after a `STArrayUnsafeFreeze(target)` (or in the same loop as a freeze).
mutatesAfterFreeze :: String -> GoExpr -> Boolean
mutatesAfterFreeze target = go
  where
  hasMut :: GoExpr -> Boolean
  hasMut expr = case matchPushCall expr of
    Just p -> p.arrVar == target
    Nothing -> case expr of
      GoBlock ss -> any hasMut ss
      GoFor _ ss -> any hasMut ss
      GoForRange _ ss -> any hasMut ss
      GoIfElse c y n -> hasMut c || any hasMut y || any hasMut n
      GoAssign _ rhs -> hasMut rhs
      GoMutate _ rhs -> hasMut rhs
      GoReturn e -> hasMut e
      _ -> false

  hasFreeze :: GoExpr -> Boolean
  hasFreeze expr = case matchFreezeCall expr of
    Just f -> f.arrVar == target
    Nothing -> foldGoExprChildren (\acc c -> acc || hasFreeze c) false expr

  goStmts :: Array GoExpr -> Boolean
  goStmts ss = (foldl step { seenFreeze: false, bad: false } ss).bad
    where
    step acc s =
      if acc.bad then acc
      else
        let
          b1 = go s
          b2 = acc.seenFreeze && hasMut s
          sf = acc.seenFreeze || hasFreeze s
        in { seenFreeze: sf, bad: b1 || b2 }

  go = case _ of
    GoBlock ss -> goStmts ss
    GoIfElse _ y n -> goStmts y || goStmts n
    GoFor _ ss ->
      goStmts ss || (any hasFreeze ss && any hasMut ss)
    GoForRange _ ss ->
      goStmts ss || (any hasFreeze ss && any hasMut ss)
    GoFuncBlock _ ss _ -> goStmts ss
    GoFuncLit _ ss _ _ -> goStmts ss
    _ -> false

matchUnboxStructPtrSlice :: GoExpr -> Maybe { fullPath :: String, inner :: GoExpr }
matchUnboxStructPtrSlice = case _ of
  GoCall (GoRaw { text }) [ inner ] -> do
    rest <- String.stripPrefix (Pattern "gopurs_runtime.UnboxStructPtrSlice[") (String.trim text)
    fullPath <- String.stripSuffix (Pattern "]") rest
    if fullPath /= "" && not (String.contains (Pattern "[") fullPath) then Just { fullPath, inner }
    else Nothing
  _ -> Nothing

-- Promote `ArrValue` local STArrays to typed `[]*StructName` when every push
-- boxes a `*StructName` with the same runtime tag and at least one freeze is
-- consumed directly by `gopurs_runtime.UnboxStructPtrSlice[StructName](...)`.
promoteStructPtrPlans :: Map String String -> Map String ArrPlan -> GoExpr -> Map String ArrPlan
promoteStructPtrPlans paramPtrTypes plans0 root =
  let
    valArrs = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple k p) -> if p.kind == ArrValue then Just k else Nothing)
      (Map.toUnfoldable plans0 :: Array (Tuple String ArrPlan))
  in
    if Set.isEmpty valArrs then plans0
    else
      let
        ptrTypes = collectPtrVarTypes paramPtrTypes root
        boxVars = collectBoxStructPtrVars root
        unboxTargets = collectUnboxStructPtrTargets valArrs root
        pushTags = collectPushStructPtrTags valArrs ptrTypes boxVars root
      in
        Map.mapMaybeWithKey
          (\arrVar plan -> Just $
            if plan.kind /= ArrValue then plan
            else case Map.lookup arrVar unboxTargets, Map.lookup arrVar pushTags of
              Just (Just fullPath), Just (Just { fullPath: pushFp, tag })
                | fullPath == pushFp -> plan { kind = ArrStructPtr fullPath tag }
              _, _ -> plan)
          plans0
  where
  -- Track single-assignment locals statically known to have Go type `*FullPath`.
  collectPtrVarTypes initMap expr =
    let
      step acc = case _ of
        GoAssign v (GoConstructor _ sym [] _) -> Map.insert v sym.name acc
        GoAssign v (GoVar u) -> case Map.lookup u acc of
          Just fp -> Map.insert v fp acc
          Nothing -> acc
        other -> foldGoExprChildren step acc other
    in step initMap expr

  -- Track single-assignment locals `v := GoBoxStructPointer tag ptrExpr` that are
  -- ONLY ever used as the value argument of `STArrayPush*` (never escaping elsewhere)
  -- and always immediately precede their push statement.
  collectBoxStructPtrVars expr =
    let
      stepStmt acc s = case s of
        GoAssign v (GoBoxStructPointer tag ptrExpr) ->
          let acc1 = acc { defs = Map.insert v { tag, ptrExpr } acc.defs, decls = Map.alter (\c -> Just (fromMaybe 0 c + 1)) v acc.decls }
          in stepExpr acc1 ptrExpr
        GoAssign v rhs -> case matchPushCall rhs of
          Just p -> case p.valExpr of
            GoVar _ -> acc { decls = Map.alter (\c -> Just (fromMaybe 0 c + 1)) v acc.decls }
            _ -> stepExpr (acc { decls = Map.alter (\c -> Just (fromMaybe 0 c + 1)) v acc.decls }) p.valExpr
          Nothing -> stepExpr (acc { decls = Map.alter (\c -> Just (fromMaybe 0 c + 1)) v acc.decls }) rhs
        GoMutate _ rhs -> case matchPushCall rhs of
          Just p -> case p.valExpr of
            GoVar _ -> acc
            _ -> stepExpr acc p.valExpr
          Nothing -> stepExpr acc rhs
        GoBlock ss -> stepStmts acc ss
        GoFor _ ss -> stepStmts acc ss
        GoForRange _ ss -> stepStmts acc ss
        GoIfElse c y n -> stepStmts (stepStmts (stepExpr acc c) y) n
        GoFuncBlock _ ss _ -> stepStmts acc ss
        GoFuncLit _ ss r _ -> stepExpr (stepStmts acc ss) r
        other -> stepExpr acc other
      stepStmts acc ss =
        let
          n = Array.length ss
          go i a
            | i >= n = a
            | otherwise = case Array.index ss i of
                Nothing -> a
                Just s ->
                  let
                    a1 = stepStmt a s
                    a2 = case s of
                      GoAssign v (GoBoxStructPointer _ _) ->
                        let
                          nextIsPush = case Array.index ss (i + 1) of
                            Just (GoAssign _ rhs) | Just p <- matchPushCall rhs, p.valExpr == GoVar v -> true
                            Just (GoMutate "_" rhs) | Just p <- matchPushCall rhs, p.valExpr == GoVar v -> true
                            _ -> false
                        in if nextIsPush then a1 else a1 { bad = Set.insert v a1.bad }
                      _ -> a1
                  in go (i + 1) a2
        in go 0 acc
      stepExpr acc = case _ of
        GoVar v -> acc { bad = Set.insert v acc.bad }
        other -> foldGoExprChildren stepExpr acc other
      res = stepStmt { defs: Map.empty, decls: Map.empty, bad: Set.empty } expr
    in
      Map.filterWithKey
        (\v _ -> Map.lookup v res.decls == Just 1 && not (Set.member v res.bad))
        res.defs

  exprPtrFullPath ptrTypes = case _ of
    GoConstructor _ sym [] _ -> Just sym.name
    GoVar v -> Map.lookup v ptrTypes
    _ -> Nothing

  -- Find `UnboxStructPtrSlice[FullPath](STArrayUnsafeFreeze(arr))` or via `f := STArrayUnsafeFreeze(arr)`.
  collectUnboxStructPtrTargets valArrs expr =
    let
      fMap = collectFrozenAliases valArrs expr
      mergeTarget arr fp m = Map.alter
        (\cur -> Just (case cur of
          Nothing -> Just fp
          Just (Just prev) | prev == fp -> Just fp
          _ -> Nothing))
        arr m
      step acc e = case matchUnboxStructPtrSlice e of
        Just { fullPath, inner } ->
          let
            mbArr = case matchFreezeCall inner of
              Just f | Set.member f.arrVar valArrs -> Just f.arrVar
              _ -> case inner of
                GoVar fv -> Map.lookup fv fMap
                _ -> Nothing
          in case mbArr of
            Just arr -> mergeTarget arr fullPath acc
            Nothing -> foldGoExprChildren step acc e
        Nothing -> foldGoExprChildren step acc e
    in step Map.empty expr

  collectFrozenAliases valArrs expr =
    let
      step acc = case _ of
        GoAssign fv rhs | Just f <- matchFreezeCall rhs, Set.member f.arrVar valArrs ->
          Map.insert fv f.arrVar acc
        other -> foldGoExprChildren step acc other
    in step Map.empty expr

  -- Every push to `arrVar` must push a `GoBoxStructPointer tag ptr` (direct or via single-use temp)
  -- with matching `(fullPath, tag)`.
  collectPushStructPtrTags valArrs ptrTypes boxVars expr =
    let
      recordPush arr info m = Map.alter
        (\cur -> Just (case cur of
          Nothing -> info
          Just (Just prev) | Just cur' <- info, prev.fullPath == cur'.fullPath && prev.tag == cur'.tag -> Just prev
          _ -> Nothing))
        arr m
      checkVal valExpr = case valExpr of
        GoBoxStructPointer tag ptrExpr ->
          map (\fp -> { fullPath: fp, tag }) (exprPtrFullPath ptrTypes ptrExpr)
        GoVar v -> case Map.lookup v boxVars of
          Just { tag, ptrExpr } ->
            map (\fp -> { fullPath: fp, tag }) (exprPtrFullPath ptrTypes ptrExpr)
          Nothing -> Nothing
        _ -> Nothing
      step acc e = case matchPushCall e of
        Just p | Set.member p.arrVar valArrs ->
          -- Ignore the slow-path fallback `STArrayPush(arr, puVal)` that reuses the same `puVal` as `STArrayPushFast`
          -- (checked uniformly: `checkVal` handles both!).
          recordPush p.arrVar (checkVal p.valExpr) acc
        _ -> foldGoExprChildren step acc e
    in step Map.empty expr

-- =============================================================================
-- 3. Detect `f := STArrayUnsafeFreeze(arr)` consumed ONLY by matching Unbox
-- =============================================================================

type FrozenInfo =
  { arrVar :: String
  , kind :: ArrKind
  }

findDirectUnboxedFreezes :: Set String -> Map String ArrPlan -> GoExpr -> Map String FrozenInfo
findDirectUnboxedFreezes paramNames plans root =
  let
    st0 = { declCounts: Map.empty, cands: Map.empty, bad: paramNames, unboxCount: Map.empty }
    st1 = scan root st0
    rawTexts = collectRawTexts root
  in
    Map.filterWithKey
      (\fVar _ ->
        Map.lookup fVar st1.declCounts == Just 1
          && not (Set.member fVar st1.bad)
          && fromMaybe 0 (Map.lookup fVar st1.unboxCount) >= 1
          && not (any (\t -> containsIdent fVar t) rawTexts))
      st1.cands
  where
  incM k m = Map.alter (\v -> Just (fromMaybe 0 v + 1)) k m

  matchMatchingUnbox :: GoExpr -> Maybe (Tuple String (ArrKind -> Boolean))
  matchMatchingUnbox = case _ of
    GoUnboxIntArray (GoVar v) -> Just (Tuple v (_ == ArrInt64))
    GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArray") [ GoVar v ] -> Just (Tuple v (_ == ArrInt64))
    GoCall (GoSelector (GoVar "gopurs_runtime") "Float64Slice") [ GoVar v ] -> Just (Tuple v (_ == ArrFloat64))
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringSlice") [ GoVar v ] -> Just (Tuple v (_ == ArrString))
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar v ] -> Just (Tuple v (_ == ArrValue))
    e | Just { fullPath, inner: GoVar v } <- matchUnboxStructPtrSlice e ->
        Just (Tuple v (\k -> case k of
          ArrStructPtr fp _ -> fp == fullPath
          _ -> false))
    _ -> Nothing

  scan expr st = case expr of
    GoAssign name rhs ->
      let st1 = st { declCounts = incM name st.declCounts }
      in case matchFreezeCall rhs of
        Just f | f.isUnsafe ->
          case Map.lookup f.arrVar plans of
            Just p | not p.needsCopyOnFreeze ->
              st1 { cands = Map.insert name { arrVar: f.arrVar, kind: p.kind } st1.cands }
            _ -> scan rhs st1
        _ -> scan rhs st1
    GoMutate "_" (GoVar _) -> st
    GoMutate lhs rhs ->
      let st1 = if lhs == "_" then st else st { bad = Set.insert lhs st.bad }
      in scan rhs st1
    _ | Just (Tuple fVar matchesKind) <- matchMatchingUnbox expr ->
        case Map.lookup fVar st.cands of
          Just info | matchesKind info.kind ->
            st { unboxCount = incM fVar st.unboxCount }
          _ -> st { bad = Set.insert fVar st.bad }
    GoVar v -> st { bad = Set.insert v st.bad }
    GoFuncBlock ps ss _ ->
      let st1 = foldl (\acc (Tuple p _) -> acc { declCounts = incM p acc.declCounts, bad = Set.insert p acc.bad }) st ps
      in foldl (\acc s -> scan s acc) st1 ss
    GoFuncLit ps ss ret _ ->
      let st1 = foldl (\acc (Tuple p _) -> acc { declCounts = incM p acc.declCounts, bad = Set.insert p acc.bad }) st ps
      in scan ret (foldl (\acc s -> scan s acc) st1 ss)
    _ -> foldGoExprChildren (\acc c -> scan c acc) st expr

-- =============================================================================
-- 4. Rewriting
-- =============================================================================

initSliceExpr :: ArrKind -> GoExpr
initSliceExpr = case _ of
  ArrInt64 -> rawGo "[]int64{}"
  ArrFloat64 -> rawGo "[]float64{}"
  ArrString -> rawGo "[]string{}"
  ArrValue -> rawGo "[]gopurs_runtime.Value{}"
  ArrStructPtr fullPath _ -> rawGo ("[]*" <> fullPath <> "{}")

copySliceCall :: ArrKind -> GoExpr -> GoExpr
copySliceCall kind arg = case kind of
  ArrStructPtr fullPath _ -> GoCall (rawGo ("gopurs_runtime.CopySlice[*" <> fullPath <> "]")) [ arg ]
  _ -> GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySlice") [ elemGoType kind ]) [ arg ]

elemGoType :: ArrKind -> GoType
elemGoType = case _ of
  ArrInt64 -> TypeInt64
  ArrFloat64 -> TypeFloat64
  ArrString -> TypeString
  ArrValue -> TypeValue
  ArrStructPtr _ _ -> TypeValue

boxSliceExpr :: ArrKind -> Boolean -> String -> GoExpr
boxSliceExpr kind copySlice arrVar =
  let
    sliceArg = if copySlice then copySliceCall kind (GoVar arrVar) else GoVar arrVar
  in case kind of
    ArrInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "IntArrayRaw") [ sliceArg ]
    ArrFloat64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "FloatArray") [ sliceArg ]
    ArrString -> GoCall (GoSelector (GoVar "gopurs_runtime") "StringArray") [ sliceArg ]
    ArrValue -> GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ sliceArg ]
    ArrStructPtr _ tag -> GoCall (GoSelector (GoVar "gopurs_runtime") "BoxStructPtrSlice") [ sliceArg, rawGo tag ]

rewriteArrays :: Map String ArrPlan -> Map String FrozenInfo -> GoExpr -> GoExpr
rewriteArrays plans directFrozen = rwExpr
  where
  -- For `ArrStructPtr`, unwrap `GoBoxStructPointer _ ptr` directly or peel the
  -- immediately preceding single-use `puVal := GoBoxStructPointer _ ptr` stmt from `acc`.
  unwrapStructPtrPush :: ArrKind -> Array GoExpr -> GoExpr -> Tuple (Array GoExpr) GoExpr
  unwrapStructPtrPush kind acc valExpr = case kind of
    ArrStructPtr _ _ -> case valExpr of
      GoBoxStructPointer _ ptrExpr -> Tuple acc (rwExpr ptrExpr)
      GoVar puVar -> case Array.unsnoc acc of
        Just { init, last: GoAssign v (GoBoxStructPointer _ ptrExpr) } | v == puVar ->
          Tuple init (rwExpr ptrExpr)
        _ -> Tuple acc (rwExpr valExpr)
      _ -> Tuple acc (rwExpr valExpr)
    _ -> Tuple acc (rwExpr valExpr)

  rwStmts :: Array GoExpr -> Array GoExpr
  rwStmts ss = go 0 []
    where
    n = Array.length ss
    go i acc
      | i >= n = acc
      | otherwise = case Array.index ss i of
          Nothing -> acc
          Just stmt -> case stmt of
            -- Fast push + slow fallback pair:
            --   lenVar := STArrayPush*Fast(arr, val)
            --   if lenVar < 0 { lenVar = STArrayPush*(arr, val) }
            -- becomes:
            --   arr = append(arr, val)
            --   lenVar := int64(len(arr))
            GoAssign lenVar rhs
              | Just p <- matchPushCall rhs
              , p.isFast
              , Just plan <- Map.lookup p.arrVar plans ->
                  let
                    Tuple acc' val' = unwrapStructPtrPush plan.kind acc p.valExpr
                    appendStmt = GoMutate p.arrVar (GoCall (GoVar "append") [ GoVar p.arrVar, val' ])
                    lenStmt = GoAssign lenVar (GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar p.arrVar ] ])
                    skipNext = case Array.index ss (i + 1) of
                      Just (GoIfElse (GoBinOp "<" (GoVar v) (GoInt 0)) [ GoMutate v2 slowRhs ] [])
                        | v == lenVar && v2 == lenVar
                        , Just p2 <- matchPushCall slowRhs
                        , not p2.isFast && p2.arrVar == p.arrVar -> true
                      _ -> false
                  in
                    go (if skipNext then i + 2 else i + 1) (acc' <> [ appendStmt, lenStmt ])

            -- Standalone push in GoAssign
            GoAssign lenVar rhs
              | Just p <- matchPushCall rhs
              , Just plan <- Map.lookup p.arrVar plans ->
                  let
                    Tuple acc' val' = unwrapStructPtrPush plan.kind acc p.valExpr
                    appendStmt = GoMutate p.arrVar (GoCall (GoVar "append") [ GoVar p.arrVar, val' ])
                    lenStmt = GoAssign lenVar (GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar p.arrVar ] ])
                  in
                    go (i + 1) (acc' <> [ appendStmt, lenStmt ])

            -- Standalone push in GoMutate "_"
            GoMutate "_" rhs
              | Just p <- matchPushCall rhs
              , Just plan <- Map.lookup p.arrVar plans ->
                  let
                    Tuple acc' val' = unwrapStructPtrPush plan.kind acc p.valExpr
                    appendStmt = GoMutate p.arrVar (GoCall (GoVar "append") [ GoVar p.arrVar, val' ])
                  in
                    go (i + 1) (Array.snoc acc' appendStmt)

            -- STArrayNew() -> empty typed Go slice
            GoAssign name (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") [])
              | Just plan <- Map.lookup name plans ->
                  go (i + 1) (Array.snoc acc (GoAssign name (initSliceExpr plan.kind)))

            -- Direct unboxed freeze binding: `fVar := STArrayUnsafeFreeze(arr)` -> `fVar := arr`
            GoAssign fVar rhs
              | Just fInfo <- Map.lookup fVar directFrozen
              , Just f <- matchFreezeCall rhs
              , f.arrVar == fInfo.arrVar ->
                  go (i + 1) (Array.snoc acc (GoAssign fVar (GoVar fInfo.arrVar)))

            other ->
              go (i + 1) (Array.snoc acc (rwExpr other))

  rwExpr :: GoExpr -> GoExpr
  rwExpr expr = case expr of
    GoBlock ss -> GoBlock (rwStmts ss)
    GoFor lbl ss -> GoFor lbl (rwStmts ss)
    GoForRange hdr ss -> GoForRange hdr (rwStmts ss)
    GoIfElse c y n -> GoIfElse (rwExpr c) (rwStmts y) (rwStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (rwStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (rwStmts ss) (rwExpr ret) rt
    -- Unbox of a direct-unboxed frozen var -> just the Go slice directly!
    GoUnboxIntArray (GoVar v) | Map.member v directFrozen -> GoVar v
    GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArray") [ GoVar v ]
      | Just info <- Map.lookup v directFrozen, info.kind == ArrInt64 -> GoVar v
    GoCall (GoSelector (GoVar "gopurs_runtime") "Float64Slice") [ GoVar v ]
      | Just info <- Map.lookup v directFrozen, info.kind == ArrFloat64 -> GoVar v
    GoCall (GoSelector (GoVar "gopurs_runtime") "StringSlice") [ GoVar v ]
      | Just info <- Map.lookup v directFrozen, info.kind == ArrString -> GoVar v
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar v ]
      | Just info <- Map.lookup v directFrozen, info.kind == ArrValue -> GoVar v
    _ | Just { fullPath, inner: GoVar v } <- matchUnboxStructPtrSlice expr
      , Just info <- Map.lookup v directFrozen
      , ArrStructPtr fp _ <- info.kind
      , fp == fullPath -> GoVar v
    -- Direct nested UnboxStructPtrSlice[T](STArrayUnsafeFreeze(arr)) -> arr / CopySlice
    _ | Just { fullPath, inner } <- matchUnboxStructPtrSlice expr
      , Just f <- matchFreezeCall inner
      , Just plan <- Map.lookup f.arrVar plans
      , ArrStructPtr fp _ <- plan.kind
      , fp == fullPath ->
          if f.isUnsafe && not plan.needsCopyOnFreeze then GoVar f.arrVar
          else copySliceCall plan.kind (GoVar f.arrVar)
    -- Direct nested UnboxIntArray(STArrayUnsafeFreeze(arr)) -> arr / CopySlice
    GoUnboxIntArray inner
      | Just f <- matchFreezeCall inner
      , Just plan <- Map.lookup f.arrVar plans
      , plan.kind == ArrInt64 ->
          if f.isUnsafe && not plan.needsCopyOnFreeze then GoVar f.arrVar
          else GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySlice") [ TypeInt64 ]) [ GoVar f.arrVar ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxIntArray") [ inner ]
      | Just f <- matchFreezeCall inner
      , Just plan <- Map.lookup f.arrVar plans
      , plan.kind == ArrInt64 ->
          if f.isUnsafe && not plan.needsCopyOnFreeze then GoVar f.arrVar
          else GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySlice") [ TypeInt64 ]) [ GoVar f.arrVar ]
    -- Length
    _ | Just arrVar <- matchLengthCall expr
      , Map.member arrVar plans ->
          GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar arrVar ] ]
    -- Freeze / UnsafeFreeze (when boxed Value is needed)
    _ | Just f <- matchFreezeCall expr
      , Just plan <- Map.lookup f.arrVar plans ->
          boxSliceExpr plan.kind (not f.isUnsafe || plan.needsCopyOnFreeze) f.arrVar
    _ -> mapGoExprChildren rwExpr expr

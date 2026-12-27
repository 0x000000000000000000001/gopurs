module Gopurs.Opt.Loops.SliceBce
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, collectLoopInfo, matchHoistedBoundsTop)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt.Analysis (collectDefinedLabels, mentionsVar)

-- | General sliding-window and masked-table Bounds Check Elimination (BCE) for Go loops.
-- |
-- | Runs after STArrayLoops, SimdLoops, and OwnedArrayPipelines so hoisted STArray slices
-- | and native slice parameters are uniformly plain Go slices.
-- |
-- | Handles three general loop shapes across all Go slice element types:
-- | 1. Counted `for iv := lo; iv < hi; iv++` (`GoForRange`) with affine/strided accesses
-- |    `sl[base + iv*S + off]` (`1 <= S <= 16`, `-16 <= off <= 16`) on native slices or
-- |    stripped hoisted STArray checks `if uint64(idx) < uint64(len(sl)) { ... }`.
-- | 2. Stride-K TCO `for` loops (`GoFor label`) with a leading guarded stride-S branch
-- |    `if cond(p) { ... continue label }` and one or more lockstep IVs.
-- | 3. `ST.while` loops (`GoFor ""`) with a scalarized STRef IV stepping by constant `+S`
-- |    on continuing paths and bounded by `k < lim` (plus optional exiting tail updates).
-- | 4. Masked invariant table lookups `tbl[idx]` where `idx` is statically bounded in `[0, M]`
-- |    via `& M` / `IntBitAnd(_, M)` / `IntZshr(_, s)`.
-- |
-- | Every transformed loop emits a single pre-loop guard validating index bounds and
-- | non-overflowing signed 32-bit arithmetic, falling back to the unmodified original loop
-- | whenever any guard fails.

type SliceSite =
  { slVar :: String
  , base :: Maybe String
  , ivName :: String
  , stride :: Int
  , offset :: Int
  , isHoistedIf :: Boolean
  }

type WindowKey =
  { slVar :: String
  , base :: Maybe String
  , ivName :: String
  , stride :: Int
  }

type WindowPlan =
  { key :: WindowKey
  , minOff :: Int
  , maxOff :: Int
  , winSpan :: Int
  , winVar :: String
  }

type MaskedPlan =
  { tblVar :: String
  , maxIdx :: Int
  , subVar :: String
  }

type Ctx =
  { sliceVars :: Set String
  , allFnLabels :: Set String
  , loopDepth :: Int
  }

optimizeDecls :: Array GoDecl -> Array GoDecl
optimizeDecls = map optimizeDecl

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn ->
    let
      paramSlices = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple p ty) -> case ty of
          TypeNativeArray _ -> Just p
          _ -> Nothing)
        fn.params
      allFnLabels = collectDefinedLabels fn.body
      res = optExpr { sliceVars: paramSlices, allFnLabels, loopDepth: 0 } 0 fn.body
    in GoFunctionDecl (fn { body = res.expr })
  other -> other

-- Cold fallback branches emitted by STArrayLoops still contain `STArray*Slow` calls.
-- Never duplicate or wrap those cold paths in additional BCE guards.
hasSlowSTArrayFallback :: Array GoExpr -> Boolean
hasSlowSTArrayFallback = Array.any go
  where
  isSlowFn m =
    String.stripSuffix (Pattern "Slow") m /= Nothing
      && String.stripPrefix (Pattern "STArray") m /= Nothing
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args -> isSlowFn m || Array.any go args
    GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _) args -> isSlowFn m || Array.any go args
    GoCall fn args -> go fn || Array.any go args
    GoRaw { text } ->
      String.contains (Pattern "STArrayPoke") text && String.contains (Pattern "Slow") text
        || String.contains (Pattern "STArrayPeek") text && String.contains (Pattern "Slow") text
        || String.contains (Pattern "STArrayPartialPeek") text && String.contains (Pattern "Slow") text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoReturn e -> go e
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    _ -> false

-- Collect slice variables declared directly in a statement list so nested loops
-- see outer hoisted STArray slices (`__st_h_*`, `__st_sl_*`) and `make([]T, ...)`.
collectBlockSlices :: Set String -> Array GoExpr -> Set String
collectBlockSlices = foldl step
  where
  step acc = case _ of
    GoRaw { text } -> case parseSliceRawDecl text of
      Just v -> Set.insert v acc
      Nothing -> acc
    GoAssign v rhs ->
      if isSliceProducer acc rhs then Set.insert v acc else acc
    _ -> acc

isSliceProducer :: Set String -> GoExpr -> Boolean
isSliceProducer known = case _ of
  GoVar v -> Set.member v known
  GoCall (GoVar "make") [ GoRaw { text }, _ ] -> String.stripPrefix (Pattern "[]") (String.trim text) /= Nothing
  GoCall (GoVar "make") [ GoRaw { text }, _, _ ] -> String.stripPrefix (Pattern "[]") (String.trim text) /= Nothing
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) _ ->
    fn == "STArrayBytes"
      || fn == "STArrayInt32s"
      || fn == "STArrayInts"
      || fn == "STArrayEnsureInt32s"
      || fn == "STArrayEnsureInt64s"
      || fn == "STArrayFloats"
      || fn == "STArrayBools"
      || fn == "STArrayStrs"
      || fn == "STArrayVals"
      || fn == "ByteSlice"
      || fn == "Int32Slice"
      || fn == "Int64Slice"
      || fn == "Float64Slice"
      || fn == "StringSlice"
      || fn == "ValueSlice"
      || fn == "MakeSliceByte"
      || fn == "MakeSliceInt32"
      || fn == "MakeSliceInt64"
      || fn == "MakeSliceFloat64"
      || fn == "MakeSliceBool"
      || fn == "CloneSliceInt64"
      || fn == "CloneSliceFloat64"
      || fn == "CloneSliceBool"
      || fn == "UnboxIntArray"
      || fn == "BorrowStringArray"
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "STArrayTyped") _) _ -> true
  _ -> false

parseSliceRawDecl :: String -> Maybe String
parseSliceRawDecl raw =
  case String.split (Pattern " := ") (String.trim raw) of
    [ lhs, rhs ] | isSimpleIdent (String.trim lhs) ->
      let r = String.trim rhs
      in if String.contains (Pattern "gopurs_runtime.STArrayBytes(") r
           || String.contains (Pattern "gopurs_runtime.STArrayInt32s(") r
           || String.contains (Pattern "gopurs_runtime.STArrayInts(") r
           || String.contains (Pattern "gopurs_runtime.STArrayEnsureInt32s(") r
           || String.contains (Pattern "gopurs_runtime.STArrayEnsureInt64s(") r
           || String.contains (Pattern "gopurs_runtime.STArrayFloats(") r
           || String.contains (Pattern "gopurs_runtime.STArrayBools(") r
           || String.contains (Pattern "gopurs_runtime.STArrayStrs(") r
           || String.contains (Pattern "gopurs_runtime.STArrayVals(") r
           || String.contains (Pattern "gopurs_runtime.STArrayTyped[") r
           || String.contains (Pattern "gopurs_runtime.ByteSlice(") r
           || String.contains (Pattern "gopurs_runtime.Int32Slice(") r
           || String.contains (Pattern "gopurs_runtime.Int64Slice(") r
           || String.contains (Pattern "gopurs_runtime.Float64Slice(") r
           || String.contains (Pattern "gopurs_runtime.StringSlice(") r
           || String.contains (Pattern "gopurs_runtime.ValueSlice(") r
         then Just (String.trim lhs)
         else Nothing
    _ -> Nothing

optStmts :: Ctx -> Int -> Array GoExpr -> { stmts :: Array GoExpr, nextId :: Int }
optStmts ctx0 nextId0 stmts =
  let
    ctx = ctx0 { sliceVars = collectBlockSlices ctx0.sliceVars stmts }
  in
    foldl
      (\acc stmt ->
        let r = optStmt ctx acc.nextId stmt
        in { stmts: acc.stmts <> r.stmts, nextId: r.nextId })
      { stmts: [], nextId: nextId0 }
      stmts

optStmt :: Ctx -> Int -> GoExpr -> { stmts :: Array GoExpr, nextId :: Int }
optStmt ctx nextId = case _ of
  GoForRange hdr body ->
    let
      sub = optStmts (ctx { loopDepth = ctx.loopDepth + 1 }) nextId body
    in if hasSlowSTArrayFallback sub.stmts then
         { stmts: [ GoForRange hdr sub.stmts ], nextId: sub.nextId }
       else case tryOptForRange ctx sub.nextId hdr sub.stmts of
         Just r -> r
         Nothing -> { stmts: [ GoForRange hdr sub.stmts ], nextId: sub.nextId }
  GoFor "" body ->
    let
      sub = optStmts (ctx { loopDepth = ctx.loopDepth + 1 }) nextId body
    in if ctx.loopDepth > 0 || hasSlowSTArrayFallback sub.stmts then
         { stmts: [ GoFor "" sub.stmts ], nextId: sub.nextId }
       else case tryOptWhileFor ctx sub.nextId sub.stmts of
         Just r -> r
         Nothing -> { stmts: [ GoFor "" sub.stmts ], nextId: sub.nextId }
  GoFor lbl body ->
    let
      sub = optStmts (ctx { loopDepth = ctx.loopDepth + 1 }) nextId body
    in if hasSlowSTArrayFallback sub.stmts then
         { stmts: [ GoFor lbl sub.stmts ], nextId: sub.nextId }
       else case tryOptTcoFor ctx sub.nextId lbl sub.stmts of
         Just r -> r
         Nothing -> { stmts: [ GoFor lbl sub.stmts ], nextId: sub.nextId }
  other ->
    let r = optExpr ctx nextId other
    in { stmts: [ r.expr ], nextId: r.nextId }

optExpr :: Ctx -> Int -> GoExpr -> { expr :: GoExpr, nextId :: Int }
optExpr ctx nextId = case _ of
  GoBlock ss ->
    let r = optStmts ctx nextId ss
    in { expr: GoBlock r.stmts, nextId: r.nextId }
  GoForRange hdr body ->
    let r = optStmt ctx nextId (GoForRange hdr body)
    in { expr: case r.stmts of
        [ single ] -> single
        many -> GoBlock many
       , nextId: r.nextId
       }
  GoFor lbl body ->
    let r = optStmt ctx nextId (GoFor lbl body)
    in { expr: case r.stmts of
        [ single ] -> single
        many -> GoBlock many
       , nextId: r.nextId
       }
  GoIfElse c y n ->
    let
      ry = optStmts ctx nextId y
      rn = optStmts ctx ry.nextId n
    in { expr: GoIfElse c ry.stmts rn.stmts, nextId: rn.nextId }
  GoFuncBlock ps ss rt ->
    let
      pSlices = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple p ty) -> case ty of
          TypeNativeArray _ -> Just p
          _ -> Nothing)
        ps
      subCtx = ctx { sliceVars = Set.union ctx.sliceVars pSlices }
      rs = optStmts subCtx nextId ss
    in { expr: GoFuncBlock ps rs.stmts rt, nextId: rs.nextId }
  GoFuncLit ps ss ret rt ->
    let
      pSlices = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple p ty) -> case ty of
          TypeNativeArray _ -> Just p
          _ -> Nothing)
        ps
      subCtx = ctx { sliceVars = Set.union ctx.sliceVars pSlices }
      rs = optStmts subCtx nextId ss
    in { expr: GoFuncLit ps rs.stmts ret rt, nextId: rs.nextId }
  other -> { expr: other, nextId }

-- ============================================================================
-- Shared Helpers: Int Literals, Local Expressions, Affine & Masked Analysis
-- ============================================================================

parseIntLit :: GoExpr -> Maybe Int
parseIntLit = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoCall (GoVar "int32") [ GoInt n ] -> Just n
  GoRaw { text } ->
    let t = String.trim text
    in case Int.fromString t of
      Just n -> Just n
      Nothing -> case String.stripPrefix (Pattern "int64(") t >>= String.stripSuffix (Pattern ")") of
        Just inner -> Int.fromString (String.trim inner)
        Nothing -> Nothing
  _ -> Nothing

extractSliceIdent :: GoExpr -> Maybe String
extractSliceIdent = case _ of
  GoVar v -> Just v
  GoRaw { text } -> stripParens (String.trim text)
  _ -> Nothing
  where
  stripParens s =
    case String.stripPrefix (Pattern "(") s >>= String.stripSuffix (Pattern ")") of
      Just inner -> stripParens (String.trim inner)
      Nothing -> if isSimpleIdent s then Just s else Nothing

collectImmutableLocals :: LoopInfo -> Array GoExpr -> Map String GoExpr
collectImmutableLocals info stmts =
  let
    step st = case _ of
      GoAssign v rhs ->
        if Set.member v st.seen || Map.member v info.mutates then
          st { poisoned = Set.insert v st.poisoned }
        else
          st { seen = Set.insert v st.seen, exprs = Map.insert v rhs st.exprs }
      GoBlock ss -> foldl step st ss
      GoIfElse _ y n -> foldl step (foldl step st y) n
      GoFor _ _ -> st
      GoForRange _ _ -> st
      GoFuncBlock _ _ _ -> st
      GoFuncLit _ _ _ _ -> st
      _ -> st
    res = foldl step { seen: Set.empty, poisoned: Set.empty, exprs: Map.empty } stmts
  in foldl (\m v -> Map.delete v m) res.exprs (Set.toUnfoldable res.poisoned :: Array String)

resolveSliceAlias :: Map String GoExpr -> (String -> String) -> Set String -> GoExpr -> Maybe String
resolveSliceAlias localExprs resolveRoot sliceVars expr = go 0 expr
  where
  go depth e
    | depth > 8 = Nothing
    | otherwise = case extractSliceIdent e of
        Just v ->
          if Set.member v sliceVars then Just (resolveRoot v)
          else case Map.lookup v localExprs of
            Just rhs -> go (depth + 1) rhs
            Nothing ->
              let r = resolveRoot v
              in if Set.member r sliceVars then Just r else Nothing
        Nothing -> Nothing

-- Evaluate static non-negative upper bound `M` (0 <= val <= M) for masked table indices.
evalMaskedBound :: Map String GoExpr -> GoExpr -> Maybe Int
evalMaskedBound localExprs = go 0
  where
  shiftRightNonNeg m s
    | s <= 0 || m <= 0 = m
    | otherwise = shiftRightNonNeg (m / 2) (s - 1)

  go depth e
    | depth > 8 = Nothing
    | otherwise = case e of
        GoVar v -> Map.lookup v localExprs >>= go (depth + 1)
        GoBinOp "&" _ rhs | Just m <- parseIntLit rhs, m >= 0 && m <= 65535 -> Just m
        GoBinOp "&" lhs _ | Just m <- parseIntLit lhs, m >= 0 && m <= 65535 -> Just m
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ _, rhs ]
          | Just m <- parseIntLit rhs, m >= 0 && m <= 65535 -> Just m
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ lhs, _ ]
          | Just m <- parseIntLit lhs, m >= 0 && m <= 65535 -> Just m
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntZshr") [ inner, sExpr ]
          | Just s <- parseIntLit sExpr, s >= 16 && s <= 31 ->
              let u32Bound = shiftRightNonNeg 2147483647 (s - 1)
              in Just $ case go (depth + 1) inner of
                Just m -> min (shiftRightNonNeg m s) u32Bound
                Nothing -> u32Bound
        _ -> Nothing

type AffineForm =
  { ivName :: String
  , stride :: Int
  , base :: Maybe String
  , offset :: Int
  }

-- Analyze index expression as `base + iv * stride + offset` where `iv` is one of `ivSet`,
-- `stride` in `[1, 16]`, `base` is an optional invariant variable, and `offset` in `[-16, 16]`.
analyzeAffine :: Set String -> (String -> Maybe String) -> Map String GoExpr -> GoExpr -> Maybe AffineForm
analyzeAffine ivSet resolveInv localExprs = go 0
  where
  okOff o = o >= (-16) && o <= 16
  okStride s = s >= 1 && s <= 16

  pow2 k = case k of
    0 -> Just 1
    1 -> Just 2
    2 -> Just 4
    3 -> Just 8
    4 -> Just 16
    _ -> Nothing

  go depth e
    | depth > 10 = Nothing
    | otherwise = case unwrapInt32 e of
        GoVar v
          | Set.member v ivSet -> Just { ivName: v, stride: 1, base: Nothing, offset: 0 }
          | otherwise -> Map.lookup v localExprs >>= go (depth + 1)
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> combineAdd (depth + 1) a b
        GoBinOp "+" a b -> combineAdd (depth + 1) a b
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ a, b ] -> combineSub (depth + 1) a b
        GoBinOp "-" a b -> combineSub (depth + 1) a b
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntShl") [ a, sExpr ] -> do
          k <- parseIntLit sExpr
          s <- pow2 k
          scaleAffine s (go (depth + 1) a)
        GoBinOp "<<" a sExpr -> do
          k <- parseIntLit sExpr
          s <- pow2 k
          scaleAffine s (go (depth + 1) a)
        GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b, _ ]
          | fn == "IntMulGuardedLeft" || fn == "IntMulGuardedRight" ->
              combineMul (depth + 1) a b
        GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b ]
          | fn == "IntMul" || fn == "IntMulExact32" ->
              combineMul (depth + 1) a b
        GoBinOp "*" a b -> combineMul (depth + 1) a b
        _ -> Nothing

  unwrapInt32 = case _ of
    GoCall (GoVar "int64") [ inner ] -> unwrapInt32 inner
    GoCall (GoVar "int32") [ inner ] -> unwrapInt32 inner
    other -> other

  scaleAffine s mbAff = do
    aff <- mbAff
    let s' = aff.stride * s
    let o' = aff.offset * s
    if aff.base == Nothing && okStride s' && okOff o' then
      Just (aff { stride = s', offset = o' })
    else Nothing

  combineMul d a b = case parseIntLit b of
    Just k | okStride k -> scaleAffine k (go d a)
    _ -> case parseIntLit a of
      Just k | okStride k -> scaleAffine k (go d b)
      _ -> Nothing

  combineAdd d a b = case parseIntLit b of
    Just c -> do
      aff <- go d a
      let o = aff.offset + c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> case parseIntLit a of
      Just c -> do
        aff <- go d b
        let o = aff.offset + c
        if okOff o then Just (aff { offset = o }) else Nothing
      Nothing -> case go d a, resolveInvExpr b of
        Just aff@{ base: Nothing }, Just bRoot -> Just (aff { base = Just bRoot })
        _, _ -> case go d b, resolveInvExpr a of
          Just aff@{ base: Nothing }, Just bRoot -> Just (aff { base = Just bRoot })
          _, _ -> Nothing

  combineSub d a b = case parseIntLit b of
    Just c -> do
      aff <- go d a
      let o = aff.offset - c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> Nothing

  resolveInvExpr expr = case unwrapInt32 expr of
    GoVar v ->
      if Set.member v ivSet then Nothing
      else case Map.lookup v localExprs of
        Just (GoVar u) -> resolveInvExpr (GoVar u)
        _ -> resolveInv v
    _ -> Nothing

-- Collect all affine slice sites and masked table accesses in `stmts` (not descending into nested loops/closures).
collectSites
  :: Set String
  -> Set String
  -> (String -> String)
  -> (String -> Boolean)
  -> (String -> Maybe String)
  -> Map String GoExpr
  -> Array GoExpr
  -> { affine :: Array SliceSite, masked :: Map String Int }
collectSites sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs =
  foldl goStmt { affine: [], masked: Map.empty }
  where
  addMasked tbl m acc =
    acc { masked = Map.alter (\cur -> Just (max m (fromMaybe 0 cur))) tbl acc.masked }

  goExpr acc = case _ of
    GoIndex arrE idxE ->
      let acc1 = goExpr (goExpr acc arrE) idxE
      in case resolveSliceAlias localExprs resolveRoot sliceVars arrE of
        Just slVar | isInvariantRoot slVar ->
          case analyzeAffine ivSet resolveInv localExprs idxE of
            Just aff ->
              acc1 { affine = Array.snoc acc1.affine
                { slVar, base: aff.base, ivName: aff.ivName, stride: aff.stride, offset: aff.offset, isHoistedIf: false } }
            Nothing ->
              case evalMaskedBound localExprs idxE of
                Just m -> addMasked slVar m acc1
                Nothing -> acc1
        _ -> acc1
    GoFor _ _ -> acc
    GoForRange _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    other -> foldGoExprChildren goExpr acc other

  goStmt acc = case _ of
    GoIfElse (GoRaw { text }) yes []
      | Just (Tuple idxVar hVar) <- matchHoistedBoundsTop text
      , Set.member hVar sliceVars
      , isInvariantRoot hVar ->
          let acc1 = foldl goStmt acc yes
          in case analyzeAffine ivSet resolveInv localExprs (GoVar idxVar) of
            Just aff ->
              acc1 { affine = Array.snoc acc1.affine
                { slVar: hVar, base: aff.base, ivName: aff.ivName, stride: aff.stride, offset: aff.offset, isHoistedIf: true } }
            Nothing -> acc1
    GoIfElse c y n ->
      foldl goStmt (foldl goStmt (goExpr acc c) y) n
    GoBlock ss -> foldl goStmt acc ss
    GoFor _ _ -> acc
    GoForRange _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    other -> goExpr acc other

buildWindowPlans :: Int -> Array SliceSite -> { plans :: Array WindowPlan, planMap :: Map WindowKey WindowPlan, nextId :: Int }
buildWindowPlans nextId sites =
  let
    groups :: Map WindowKey { minOff :: Int, maxOff :: Int, count :: Int, hasHoistedIf :: Boolean }
    groups = foldl
      (\m s ->
        let k = { slVar: s.slVar, base: s.base, ivName: s.ivName, stride: s.stride }
        in Map.alter
          (\cur -> case cur of
            Nothing -> Just { minOff: s.offset, maxOff: s.offset, count: 1, hasHoistedIf: s.isHoistedIf }
            Just g -> Just
              { minOff: min g.minOff s.offset
              , maxOff: max g.maxOff s.offset
              , count: g.count + 1
              , hasHoistedIf: g.hasHoistedIf || s.isHoistedIf
              })
          k m)
      Map.empty
      sites
    entries = Array.filter
      (\(Tuple k g) ->
        let span = g.maxOff - g.minOff + 1
        in span <= 32 && (g.count >= 1 && (g.hasHoistedIf || g.count >= 2 || k.stride >= 1)))
      (Map.toUnfoldable groups :: Array (Tuple WindowKey { minOff :: Int, maxOff :: Int, count :: Int, hasHoistedIf :: Boolean }))
    plans = Array.mapWithIndex
      (\i (Tuple k g) ->
        let
          span = g.maxOff - g.minOff + 1
          winSpan = max span k.stride
        in
          { key: k
          , minOff: g.minOff
          , maxOff: g.maxOff
          , winSpan
          , winVar: "__bce_w_" <> show (nextId + i)
          })
      entries
    planMap = Map.fromFoldable (map (\p -> Tuple p.key p) plans)
  in
    { plans, planMap, nextId: nextId + Array.length plans }

buildMaskedPlans :: Int -> Set String -> Map String Int -> { plans :: Array MaskedPlan, map :: Map String MaskedPlan, nextId :: Int }
buildMaskedPlans nextId excludedSlices maskedMap =
  let
    entries = Array.filter (\(Tuple tbl _) -> not (Set.member tbl excludedSlices))
      (Map.toUnfoldable maskedMap :: Array (Tuple String Int))
    plans = Array.mapWithIndex
      (\i (Tuple tbl maxIdx) -> { tblVar: tbl, maxIdx, subVar: "__bce_t_" <> show (nextId + i) })
      entries
  in
    { plans
    , map: Map.fromFoldable (map (\p -> Tuple p.tblVar p) plans)
    , nextId: nextId + Array.length plans
    }

-- Rewrite affine slice accesses and masked table accesses inside a body.
rewriteAccesses
  :: Set String
  -> Set String
  -> (String -> String)
  -> (String -> Boolean)
  -> (String -> Maybe String)
  -> Map String GoExpr
  -> Map WindowKey WindowPlan
  -> Map String MaskedPlan
  -> Array GoExpr
  -> Array GoExpr
rewriteAccesses sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs planMap maskedMap = map rwStmt
  where
  rwExpr = case _ of
    GoIndex arrE idxE ->
      case resolveSliceAlias localExprs resolveRoot sliceVars arrE of
        Just slVar | isInvariantRoot slVar ->
          case analyzeAffine ivSet resolveInv localExprs idxE of
            Just aff ->
              case Map.lookup { slVar, base: aff.base, ivName: aff.ivName, stride: aff.stride } planMap of
                Just p -> GoIndex (GoVar p.winVar) (GoInt (aff.offset - p.minOff))
                Nothing -> GoIndex (rwExpr arrE) (rwExpr idxE)
            Nothing ->
              case evalMaskedBound localExprs idxE, Map.lookup slVar maskedMap of
                Just _, Just mp -> GoIndex (GoVar mp.subVar) (rwExpr idxE)
                _, _ -> GoIndex (rwExpr arrE) (rwExpr idxE)
        _ -> GoIndex (rwExpr arrE) (rwExpr idxE)
    e@(GoFor _ _) -> e
    e@(GoForRange _ _) -> e
    e@(GoFuncBlock _ _ _) -> e
    e@(GoFuncLit _ _ _ _) -> e
    other -> mapGoExprChildren rwExpr other

  replaceHoistedSlot hVar idxVar winVar offInt = rep
    where
    oldStr = hVar <> "[" <> idxVar <> "]"
    newStr = winVar <> "[" <> show offInt <> "]"
    pat = Pattern oldStr
    repl = Replacement newStr
    rep = case _ of
      GoIndex arrE (GoVar iv) | extractSliceIdent arrE == Just hVar && iv == idxVar ->
        GoIndex (GoVar winVar) (GoInt offInt)
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoAssign k e -> GoAssign k (rep e)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoReturn e -> GoReturn (rep e)
      other -> mapGoExprChildren rep other

  rwStmt = case _ of
    GoIfElse (GoRaw { text }) yes []
      | Just (Tuple idxVar hVar) <- matchHoistedBoundsTop text
      , Set.member hVar sliceVars
      , isInvariantRoot hVar
      , Just aff <- analyzeAffine ivSet resolveInv localExprs (GoVar idxVar)
      , Just p <- Map.lookup { slVar: hVar, base: aff.base, ivName: aff.ivName, stride: aff.stride } planMap ->
          let yes' = map (rwStmt <<< replaceHoistedSlot hVar idxVar p.winVar (aff.offset - p.minOff)) yes
          in GoBlock yes'
    GoIfElse c y n -> GoIfElse (rwExpr c) (map rwStmt y) (map rwStmt n)
    GoBlock ss -> GoBlock (map rwStmt ss)
    e@(GoFor _ _) -> e
    e@(GoForRange _ _) -> e
    e@(GoFuncBlock _ _ _) -> e
    e@(GoFuncLit _ _ _ _) -> e
    other -> rwExpr other

-- ============================================================================
-- Dead Pure Local Pruning (prevents Go "declared and not used" after index elim)
-- ============================================================================

pruneDeadPureAssigns :: Array GoExpr -> Array GoExpr
pruneDeadPureAssigns = iterate 5
  where
  iterate n ss
    | n <= 0 = ss
    | otherwise =
        let
          varDecls = collectVarDecls ss
          assignMap = collectAssignMap ss
          used = collectUsedVars ss
          droppable = Set.fromFoldable $ Array.mapMaybe
            (\(Tuple v rhss) ->
              if not (Set.member v used)
                && Array.all (\rhs -> isPureRhs rhs && not (mentionsAny varDecls rhs)) rhss
              then Just v
              else Nothing)
            (Map.toUnfoldable assignMap :: Array (Tuple String (Array GoExpr)))
        in
          if Set.isEmpty droppable then ss
          else iterate (n - 1) (dropDroppable droppable ss)

  collectVarDecls = foldl go Set.empty
    where
    go acc = case _ of
      GoRaw { text } ->
        case String.stripPrefix (Pattern "var ") (String.trim text) of
          Just rest -> case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just v | isSimpleIdent v -> Set.insert v acc
            _ -> acc
          Nothing -> acc
      GoBlock ss -> foldl go acc ss
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      _ -> acc

  collectAssignMap = foldl go Map.empty
    where
    addA v rhs m = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) v m
    go acc = case _ of
      GoAssign v rhs | isSimpleIdent v -> addA v rhs acc
      GoBlock ss -> foldl go acc ss
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      _ -> acc

  mentionsAny vars expr = Array.any (\v -> mentionsVar v expr) (Array.fromFoldable vars)

  -- Count real uses (ignoring `_ = v` discards so dead pure assigns + discards can both vanish).
  collectUsedVars = foldl go Set.empty
    where
    go acc = case _ of
      GoRaw { text } ->
        case String.stripPrefix (Pattern "_ = ") (String.trim text) of
          Just v | isSimpleIdent (String.trim v) -> acc
          _ -> collectRawIdents text acc
      GoMutate "_" (GoVar _) -> acc
      GoVar v -> Set.insert v acc
      GoAssign _ rhs -> go acc rhs
      GoMutate lhs rhs -> collectRawIdents lhs (go acc rhs)
      GoBlock ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoFor _ ss -> foldl go acc ss
      GoForRange h ss -> collectRawIdents h (foldl go acc ss)
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss r _ -> go (foldl go acc ss) r
      other -> foldGoExprChildren go acc other

  collectRawIdents text acc =
    foldl (\s tok -> Set.insert tok s) acc (extractIdents text)

  isPureRhs = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoString _ -> true
    GoBinOp _ l r -> isPureRhs l && isPureRhs r
    GoPrefixOp _ e -> isPureRhs e
    GoCall (GoVar fn) args ->
      (fn == "int64" || fn == "int32" || fn == "uint64" || fn == "uint32" || fn == "int" || fn == "len" || fn == "min" || fn == "max")
        && Array.all isPureRhs args
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      Array.elem fn
        [ "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntMulGuardedLeft", "IntMulGuardedRight"
        , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot", "IntNegate"
        , "IntShl", "IntShr", "IntZshr", "IntModPos64", "IntDivPos64"
        ]
        && Array.all isPureRhs args
    _ -> false

  dropDroppable droppable = Array.concatMap go
    where
    go = case _ of
      GoAssign v _ | Set.member v droppable -> []
      GoRaw r ->
        case String.stripPrefix (Pattern "_ = ") (String.trim r.text) of
          Just v | Set.member (String.trim v) droppable -> []
          _ -> [ GoRaw r ]
      GoMutate "_" (GoVar v) | Set.member v droppable -> []
      GoBlock ss -> [ GoBlock (dropDroppable droppable ss) ]
      GoIfElse c y n -> [ GoIfElse c (dropDroppable droppable y) (dropDroppable droppable n) ]
      other -> [ other ]

extractIdents :: String -> Array String
extractIdents s =
  let
    n = String.length s
    isWord c = (c >= "a" && c <= "z") || (c >= "A" && c <= "Z") || (c >= "0" && c <= "9") || c == "_"
    step i cur acc
      | i >= n = if cur == "" then acc else Array.snoc acc cur
      | otherwise =
          let ch = String.take 1 (String.drop i s)
          in if isWord ch then step (i + 1) (cur <> ch) acc
             else if cur == "" then step (i + 1) "" acc
             else step (i + 1) "" (Array.snoc acc cur)
  in step 0 "" []

-- ============================================================================
-- Safe Label Renaming for Duplicated Fast Loops
-- ============================================================================

renameLoopLabelsSafe :: Set String -> String -> GoExpr -> Maybe GoExpr
renameLoopLabelsSafe allFnLabels suffix root =
  let defined = collectDefinedLabels root
  in if Set.isEmpty defined then Just root
     else
       let
         safeSuffix = pickSuffix 0
         pickSuffix k =
           let s = suffix <> show k
           in if Array.any (\l -> Set.member (l <> s) allFnLabels || Set.member (l <> s) defined) (Array.fromFoldable defined)
              then pickSuffix (k + 1)
              else s
       in rewrite defined safeSuffix root
  where
  rewrite defined suf = go
    where
    ren l = if l /= "" && Set.member l defined then l <> suf else l
    defList = Array.fromFoldable defined

    rewriteRaw text =
      let t = String.trim text
      in case String.stripSuffix (Pattern ": ;") t of
        Just lbl | Set.member lbl defined -> Just (lbl <> suf <> ": ;")
        _ -> case String.stripSuffix (Pattern ":;") t of
          Just lbl | Set.member lbl defined -> Just (lbl <> suf <> ":;")
          _ -> case String.stripSuffix (Pattern ":") t of
            Just lbl | Set.member lbl defined -> Just (lbl <> suf <> ":")
            _ -> case String.stripPrefix (Pattern "goto ") t of
              Just lbl | Set.member (String.trim lbl) defined -> Just ("goto " <> String.trim lbl <> suf)
              _ -> case String.stripPrefix (Pattern "continue ") t of
                Just lbl | Set.member (String.trim lbl) defined -> Just ("continue " <> String.trim lbl <> suf)
                _ -> case String.stripPrefix (Pattern "break ") t of
                  Just lbl | Set.member (String.trim lbl) defined -> Just ("break " <> String.trim lbl <> suf)
                  _ -> case String.stripPrefix (Pattern "if false { continue ") t >>= String.stripSuffix (Pattern " }") of
                    Just lbl | Set.member (String.trim lbl) defined -> Just ("if false { continue " <> String.trim lbl <> suf <> " }")
                    _ ->
                      if Array.any (\l -> containsIdent l text) defList then Nothing
                      else Just text

    go = case _ of
      GoFor lbl ss -> map (GoFor (ren lbl)) (traverse go ss)
      GoContinue lbl -> Just (GoContinue (ren lbl))
      GoRaw r -> map (\t -> GoRaw (r { text = t })) (rewriteRaw r.text)
      GoBlock ss -> map GoBlock (traverse go ss)
      GoForRange hdr ss ->
        if Array.any (\l -> containsIdent l hdr) defList then Nothing
        else map (GoForRange hdr) (traverse go ss)
      GoIfElse c y n -> GoIfElse <$> go c <*> traverse go y <*> traverse go n
      GoAssign k e -> map (GoAssign k) (go e)
      GoMutate k e -> map (GoMutate k) (go e)
      GoReturn e -> map GoReturn (go e)
      GoCall f as -> GoCall <$> go f <*> traverse go as
      GoFuncBlock ps ss rt -> Just (GoFuncBlock ps ss rt)
      GoFuncLit ps ss ret rt -> Just (GoFuncLit ps ss ret rt)
      other -> Just other

-- ============================================================================
-- Transform 1: Counted `GoForRange` (`for iv := lo; iv < hi; iv++`)
-- ============================================================================

hasTopLevelContinue :: Array GoExpr -> Boolean
hasTopLevelContinue = Array.any go
  where
  go = case _ of
    GoContinue _ -> true
    GoRaw { text } ->
      let t = String.trim text
      in t == "continue" || String.stripPrefix (Pattern "continue ") t /= Nothing
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

parseSimpleForRange :: String -> Maybe { iv :: String, loStr :: String, hiStr :: String }
parseSimpleForRange hdr =
  case map String.trim (String.split (Pattern ";") (String.trim hdr)) of
    [ initC, condC, postC ] -> do
      Tuple iv loStr <- case String.split (Pattern ":=") initC of
        [ l, r ] | isSimpleIdent (String.trim l) -> Just (Tuple (String.trim l) (String.trim r))
        _ -> Nothing
      hiStr <- case String.split (Pattern " < ") condC of
        [ l, r ] | String.trim l == iv -> Just (String.trim r)
        _ -> Nothing
      postIv <- map String.trim (String.stripSuffix (Pattern "++") postC)
      if postIv == iv && isSimpleBound loStr && isSimpleBound hiStr then
        Just { iv, loStr, hiStr }
      else Nothing
    _ -> Nothing
  where
  isSimpleBound s =
    isSimpleIdent s
      || Int.fromString s /= Nothing
      || case String.stripPrefix (Pattern "int64(") s >>= String.stripSuffix (Pattern ")") of
           Just inner -> Int.fromString (String.trim inner) /= Nothing
           Nothing -> false

tryOptForRange :: Ctx -> Int -> String -> Array GoExpr -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryOptForRange ctx nextId hdr bodyStmts = do
  if hasTopLevelContinue bodyStmts then Nothing else pure unit
  parsed <- parseSimpleForRange hdr
  let
    info0 = collectLoopInfo bodyStmts
    info = info0 { declared = Set.insert parsed.iv info0.declared }
    resolveRoot v = goRes 0 v
      where
      goRes d cur
        | d > 8 || Map.member cur info.mutates = cur
        | otherwise = case Map.lookup cur info.aliases of
            Just (Just p) | p /= cur -> goRes (d + 1) p
            _ -> cur
    isInvariantRoot r =
      not (Set.member r info.declared)
        && not (Map.member r info.mutates)
    resolveInv v =
      let r = resolveRoot v
      in if isInvariantRoot r && r /= parsed.iv then Just r else Nothing
  if Map.member parsed.iv info.mutates then Nothing else pure unit
  if isSimpleIdent parsed.loStr && not (isInvariantRoot parsed.loStr) then Nothing else pure unit
  if isSimpleIdent parsed.hiStr && not (isInvariantRoot parsed.hiStr) then Nothing else pure unit
  let
    localExprs = collectImmutableLocals info bodyStmts
    ivSet = Set.singleton parsed.iv
    collected = collectSites ctx.sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs bodyStmts
    wBuilt = buildWindowPlans nextId collected.affine
    winSlices = Set.fromFoldable (map (_.slVar <<< _.key) wBuilt.plans)
    mBuilt = buildMaskedPlans wBuilt.nextId winSlices collected.masked
  if Array.null wBuilt.plans && Array.null mBuilt.plans then Nothing
  else
    let
      loE = parsed.loStr
      hiE = parsed.hiStr
      maxStride = foldl (\m p -> max m p.key.stride) 1 wBuilt.plans
      maxPosOff = foldl (\m p -> max m (max 0 p.maxOff)) 0 wBuilt.plans
      ivGuards =
        if Array.null wBuilt.plans then []
        else
          [ loE <> " >= 0"
          , loE <> " < " <> hiE
          , hiE <> " <= " <> show ((2147483647 - maxPosOff) / maxStride)
          ]
      fmtScaled varName s = if s == 1 then varName else "(" <> varName <> " * " <> show s <> ")"
      fmtOff n =
        if n == 0 then ""
        else if n > 0 then " + " <> show n
        else " - " <> show (-n)
      windowBounds p =
        let
          basePfx = case p.key.base of
            Just b -> b <> " + "
            Nothing -> ""
          startE = basePfx <> fmtScaled loE p.key.stride <> fmtOff p.minOff
          endE = basePfx <> fmtScaled ("(" <> hiE <> " - 1)") p.key.stride <> fmtOff (p.minOff + p.winSpan)
          maxValE = basePfx <> fmtScaled ("(" <> hiE <> " - 1)") p.key.stride <> fmtOff (max 0 p.maxOff)
          baseGuards = case p.key.base of
            Just b ->
              [ "int64(int32(" <> b <> ")) == " <> b
              , "(" <> basePfx <> fmtScaled loE p.key.stride <> ") >= -2147483648"
              ]
            Nothing -> []
        in
          { guards: baseGuards <>
              [ "(" <> startE <> ") >= 0"
              , "(" <> maxValE <> ") <= 2147483647"
              , "(" <> endE <> ") <= int64(len(" <> p.key.slVar <> "))"
              ]
          , init:
              [ rawGo (p.winVar <> " := " <> p.key.slVar <> "[" <> startE <> ":" <> endE <> "]")
              , rawGo ("_ = " <> p.winVar)
              ]
          }
      wData = map windowBounds wBuilt.plans
      maskedGuards = map (\m -> "len(" <> m.tblVar <> ") > " <> show m.maxIdx) mBuilt.plans
      maskedInits = Array.concatMap (\m -> [ rawGo (m.subVar <> " := " <> m.tblVar <> "[:" <> show (m.maxIdx + 1) <> "]"), rawGo ("_ = " <> m.subVar) ]) mBuilt.plans
      allGuards = Array.nub (ivGuards <> Array.concatMap _.guards wData <> maskedGuards)
      preInits = Array.concatMap _.init wData <> maskedInits
      rewritten0 = rewriteAccesses ctx.sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs wBuilt.planMap mBuilt.map bodyStmts
      rewritten1 = pruneDeadPureAssigns rewritten0
      advances = map (\p -> rawGo (p.winVar <> " = " <> p.winVar <> "[" <> show p.key.stride <> ":]")) wBuilt.plans
      lenChecks = map (\p -> "len(" <> p.winVar <> ") >= " <> show p.winSpan) wBuilt.plans
      fastHdr =
        if Array.null lenChecks then hdr
        else parsed.iv <> " := " <> loE <> "; " <> parsed.iv <> " < " <> hiE <> " && " <> String.joinWith " && " lenChecks <> "; " <> parsed.iv <> "++"
      fastLoop0 = GoForRange fastHdr (rewritten1 <> advances)
      lblSuffix = "_bce" <> show mBuilt.nextId <> "_"
    in case renameLoopLabelsSafe ctx.allFnLabels lblSuffix fastLoop0 of
      Nothing -> Nothing
      Just fastLoop ->
        Just
          { stmts: [ GoIfElse (rawGo (String.joinWith " && " allGuards)) (preInits <> [ fastLoop ]) [ GoForRange hdr bodyStmts ] ]
          , nextId: mBuilt.nextId + 1
          }

-- ============================================================================
-- Transform 2: Stride-K TCO `GoFor label` Sliding-Window BCE
-- ============================================================================

data WrapKind = WrapNone | WrapBlock | WrapBraces

type TcoGuardInfo =
  { primaryIv :: String
  , limitVar :: String
  , hiBias :: Int        -- p <= limitVar + hiBias (e.g. p < lim => -1; p <= lim => 0; p + 8 <= lim => -8)
  , condExpr :: GoExpr
  , yesBody :: Array GoExpr
  , stmtStart :: Int
  , stmtEnd :: Int
  , wrapKind :: WrapKind
  }

parseTcoCond :: (String -> Boolean) -> GoExpr -> Maybe { primaryIv :: String, limitVar :: String, hiBias :: Int }
parseTcoCond isIv = case _ of
  GoBinOp "<" (GoVar iv) (GoVar lim) | isIv iv ->
    Just { primaryIv: iv, limitVar: lim, hiBias: -1 }
  GoBinOp "<=" (GoVar iv) (GoVar lim) | isIv iv ->
    Just { primaryIv: iv, limitVar: lim, hiBias: 0 }
  GoBinOp "<=" lhs (GoVar lim) -> do
    { iv, k } <- matchIvPlusPos isIv lhs
    Just { primaryIv: iv, limitVar: lim, hiBias: -k }
  GoBinOp "<" lhs (GoVar lim) -> do
    { iv, k } <- matchIvPlusPos isIv lhs
    Just { primaryIv: iv, limitVar: lim, hiBias: -(k + 1) }
  _ -> Nothing

matchIvPlusPos :: (String -> Boolean) -> GoExpr -> Maybe { iv :: String, k :: Int }
matchIvPlusPos isIv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar iv, cExpr ]
    | isIv iv, Just k <- parseIntLit cExpr, k >= 1 && k <= 32 -> Just { iv, k }
  GoBinOp "+" (GoVar iv) cExpr
    | isIv iv, Just k <- parseIntLit cExpr, k >= 1 && k <= 32 -> Just { iv, k }
  GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ inner ] ] -> matchIvPlusPos isIv inner
  _ -> Nothing

parseHeaderVars :: Array GoExpr -> { int64Map :: Map String String, anyMap :: Map String String }
parseHeaderVars = foldl step { int64Map: Map.empty, anyMap: Map.empty }
  where
  addVar acc v ty rhs =
    let acc1 = acc { anyMap = Map.insert v rhs acc.anyMap }
    in if ty == "int64" then acc1 { int64Map = Map.insert v rhs acc1.int64Map } else acc1

  step acc = case _ of
    GoMutate lhs (GoVar rhs) | isSimpleIdent rhs ->
      case String.stripPrefix (Pattern "var ") (String.trim lhs) of
        Just rest -> case String.split (Pattern " ") (String.trim rest) of
          [ v, ty ] | isSimpleIdent v -> addVar acc v ty rhs
          _ -> acc
        Nothing -> acc
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.split (Pattern " = ") rest of
            [ lhsPart, rhsPart ] ->
              let rhs = String.trim rhsPart
              in if not (isSimpleIdent rhs) then acc
                 else case String.split (Pattern " ") (String.trim lhsPart) of
                   [ v, ty ] | isSimpleIdent v -> addVar acc v ty rhs
                   _ -> acc
            _ -> acc
        Nothing -> acc
    _ -> acc

isRawOpenBrace :: GoExpr -> Boolean
isRawOpenBrace = case _ of
  GoRaw { text } -> String.trim text == "{"
  _ -> false

isRawCloseBrace :: GoExpr -> Boolean
isRawCloseBrace = case _ of
  GoRaw { text } -> String.trim text == "}"
  _ -> false

-- Given `stmts` and index `openIdx` where `stmts[openIdx]` is `GoRaw "{"`,
-- return the index of the matching `GoRaw "}"` and the enclosed statements.
extractBraceRange :: Int -> Array GoExpr -> Maybe { inner :: Array GoExpr, closeIdx :: Int }
extractBraceRange openIdx stmts =
  if map isRawOpenBrace (Array.index stmts openIdx) /= Just true then Nothing
  else go (openIdx + 1) 1
  where
  n = Array.length stmts
  go i depth
    | i >= n = Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Nothing
        Just s
          | isRawOpenBrace s -> go (i + 1) (depth + 1)
          | isRawCloseBrace s ->
              if depth == 1 then Just { inner: Array.slice (openIdx + 1) i stmts, closeIdx: i }
              else go (i + 1) (depth - 1)
          | otherwise -> go (i + 1) depth

findLeadingGuard :: (String -> Boolean) -> Array GoExpr -> Maybe TcoGuardInfo
findLeadingGuard isIv stmts = go 0
  where
  n = Array.length stmts
  go i
    | i >= n = Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Nothing
        Just s -> case s of
          GoRaw { text } ->
            let t = String.trim text
            in if t == "{" then
                 case Array.index stmts (i + 1), Array.index stmts (i + 2) of
                   Just (GoIfElse cond yes []), Just closeS | isRawCloseBrace closeS ->
                     case parseTcoCond isIv cond of
                       Just g -> Just { primaryIv: g.primaryIv, limitVar: g.limitVar, hiBias: g.hiBias, condExpr: cond, yesBody: yes, stmtStart: i, stmtEnd: i + 3, wrapKind: WrapBraces }
                       Nothing -> Nothing
                   _, _ -> Nothing
               else if String.stripPrefix (Pattern "var ") t /= Nothing
                 || String.stripPrefix (Pattern "_ = ") t /= Nothing
                 || String.stripPrefix (Pattern "if false { continue ") t /= Nothing
               then go (i + 1)
               else Nothing
          GoMutate "_" _ -> go (i + 1)
          GoMutate lhs _ | String.stripPrefix (Pattern "var ") (String.trim lhs) /= Nothing -> go (i + 1)
          GoIfElse cond yes [] ->
            case parseTcoCond isIv cond of
              Just g -> Just { primaryIv: g.primaryIv, limitVar: g.limitVar, hiBias: g.hiBias, condExpr: cond, yesBody: yes, stmtStart: i, stmtEnd: i + 1, wrapKind: WrapNone }
              Nothing -> Nothing
          GoBlock [ GoIfElse cond yes [] ] ->
            case parseTcoCond isIv cond of
              Just g -> Just { primaryIv: g.primaryIv, limitVar: g.limitVar, hiBias: g.hiBias, condExpr: cond, yesBody: yes, stmtStart: i, stmtEnd: i + 1, wrapKind: WrapBlock }
              Nothing -> Nothing
          _ -> Nothing

-- Collect all mutations to `targetSlot` inside `stmts` (not descending into nested loops/closures).
collectSlotMutations :: String -> Array GoExpr -> Array GoExpr
collectSlotMutations targetSlot = Array.concatMap go
  where
  go = case _ of
    GoMutate lhs rhs | lhs == targetSlot -> [ rhs ]
    GoBlock ss -> Array.concatMap go ss
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
    GoFor _ _ -> []
    GoForRange _ _ -> []
    GoFuncBlock _ _ _ -> []
    GoFuncLit _ _ _ _ -> []
    _ -> []

hasContinueLabel :: String -> Array GoExpr -> Boolean
hasContinueLabel label = Array.any go
  where
  go = case _ of
    GoContinue l -> l == label
    GoRaw { text } -> String.trim text == ("continue " <> label)
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

-- Check that every path reaching `continue label` inside `stmts` updates `slot` by `iv + step`.
checkUniformStep :: String -> String -> String -> Array GoExpr -> Maybe Int
checkUniformStep label iv slotName stmts =
  if not (hasContinueLabel label stmts) then Nothing
  else
    let muts = collectSlotMutations slotName stmts
    in case Array.uncons muts of
      Nothing -> Nothing
      Just { head, tail } -> do
        { k } <- matchIvPlusPos (\v -> v == iv) head
        if k >= 1 && k <= 16 && Array.all (\m -> matchIvPlusPos (\v -> v == iv) m == Just { iv, k }) tail then
          -- Also verify every `continue label` in `stmts` is preceded in its block by a mutation to `slotName`.
          if everyContinueUpdated label slotName stmts then Just k else Nothing
        else Nothing

insertBeforeContinue :: String -> Array GoExpr -> Array GoExpr -> Array GoExpr
insertBeforeContinue label extra = Array.concatMap go
  where
  go = case _ of
    GoContinue l | l == label -> extra <> [ GoContinue l ]
    GoRaw r | String.trim r.text == ("continue " <> label) -> extra <> [ GoRaw r ]
    GoBlock ss -> [ GoBlock (Array.concatMap go ss) ]
    GoIfElse c y n -> [ GoIfElse c (Array.concatMap go y) (Array.concatMap go n) ]
    other -> [ other ]

everyContinueUpdated :: String -> String -> Array GoExpr -> Boolean
everyContinueUpdated label slotName = checkBlock false
  where
  checkBlock updated ss =
    (foldl
      (\st s ->
        if not st.ok then st
        else case s of
          GoMutate lhs _ | lhs == slotName -> st { updated = true }
          GoContinue l | l == label -> st { ok = st.updated }
          GoRaw { text } | String.trim text == ("continue " <> label) -> st { ok = st.updated }
          GoBlock inner -> st { ok = checkBlock st.updated inner }
          GoIfElse _ y n -> st { ok = checkBlock st.updated y && checkBlock st.updated n }
          GoFor _ _ -> st
          GoForRange _ _ -> st
          _ -> st)
      { ok: true, updated }
      ss).ok

hasTopLevelBreak :: String -> Array GoExpr -> Boolean
hasTopLevelBreak label = Array.any go
  where
  go = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == "break" || t == ("break " <> label)
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

tryOptTcoFor :: Ctx -> Int -> String -> Array GoExpr -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryOptTcoFor ctx nextId label bodyStmts = do
  if label == "" || not (hasContinueLabel label bodyStmts) || hasTopLevelBreak label bodyStmts then Nothing else pure unit
  let
    info = collectLoopInfo bodyStmts
    hdrs = parseHeaderVars bodyStmts
    -- Map any local header copy back to its pre-loop `_loop` slot.
    toPreLoop v = fromMaybe v (Map.lookup v hdrs.anyMap)
    -- A variable `r` is loop-invariant if its pre-loop slot is never mutated to anything other than its own header copy or itself.
    isInvVar v =
      let pre = toPreLoop v
      in not (Set.member pre info.declared)
           && Array.all (\rhs -> case rhs of
                GoVar x -> toPreLoop x == pre
                _ -> false) (fromMaybe [] (Map.lookup pre info.mutates))
    -- Candidate IVs: either `(iv, ivLoop)` from `var iv int64 = ivLoop`, or direct mutated non-declared var `ivLoop`.
    directIvCands = Array.filter (\k -> not (Set.member k info.declared) && not (Array.elem k (Array.fromFoldable (Map.values hdrs.anyMap))))
      (Array.fromFoldable (Map.keys info.mutates))
    ivToSlot :: Map String String
    ivToSlot = Map.union hdrs.int64Map (Map.fromFoldable (map (\v -> Tuple v v) directIvCands))
    isCandIv v = Map.member v ivToSlot && not (Map.member v info.mutates && Map.lookup v ivToSlot /= Just v)
  guardInfo <- findLeadingGuard isCandIv bodyStmts
  primarySlot <- Map.lookup guardInfo.primaryIv ivToSlot
  if not (isInvVar guardInfo.limitVar) then Nothing else pure unit
  let limitPre = toPreLoop guardInfo.limitVar
  primaryStep <- checkUniformStep label guardInfo.primaryIv primarySlot guardInfo.yesBody
  -- Verify any `continue label` outside `yesBody` (e.g. a +1 tail loop) only advances `primarySlot` positively
  -- so control can never re-enter `yesBody` once `primaryIv > pHi`.
  let
    restStmts = Array.drop guardInfo.stmtEnd bodyStmts
    restContOk =
      if not (hasContinueLabel label restStmts) then true
      else
        let restMuts = collectSlotMutations primarySlot restStmts
        in not (Array.null restMuts)
             && Array.all (\m -> matchIvPlusPos (\v -> v == guardInfo.primaryIv) m /= Nothing) restMuts
  if not restContOk then Nothing else pure unit
  -- Find all lockstep IVs (including primaryIv) that step by a uniform positive constant inside `yesBody`.
  let
    lockstepIvs :: Map String { slot :: String, step :: Int }
    lockstepIvs = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple iv sl) ->
        case checkUniformStep label iv sl guardInfo.yesBody of
          Just st -> Just (Tuple iv { slot: sl, step: st })
          Nothing -> Nothing)
      (Map.toUnfoldable ivToSlot :: Array (Tuple String String))
    ivSet = Map.keys lockstepIvs
    -- Resolve slices: map header copy `raw_0` -> `raw_0_loop` if `raw_0_loop` is in `ctx.sliceVars` and invariant.
    allKnownSlices = Set.union ctx.sliceVars
      (Set.fromFoldable $ Array.mapMaybe
        (\(Tuple localV preV) -> if Set.member preV ctx.sliceVars && isInvVar localV then Just localV else Nothing)
        (Map.toUnfoldable hdrs.anyMap :: Array (Tuple String String)))
    resolveRoot v =
      let pre = toPreLoop v
      in if Set.member pre ctx.sliceVars then pre else v
    isInvSlice r = Set.member r ctx.sliceVars && isInvVar r
    resolveInv v =
      if Set.member v ivSet then Nothing
      else if isInvVar v then Just (toPreLoop v)
      else Nothing
    yesLocalExprs = collectImmutableLocals info guardInfo.yesBody
    collected = collectSites allKnownSlices ivSet resolveRoot isInvSlice resolveInv yesLocalExprs guardInfo.yesBody
    -- In TCO loops, IVs already step by `lockstep.step`, so we only match `aff.stride == 1`
    -- (i.e. `base + iv + off`), and advance each window by `lockstep.step`!
    tcoSites = Array.mapMaybe
      (\s ->
        if s.stride /= 1 then Nothing
        else case Map.lookup s.ivName lockstepIvs of
          Just ls -> Just (s { stride = ls.step })
          Nothing -> Nothing)
      collected.affine
    wBuilt = buildWindowPlans nextId tcoSites
    winSlices = Set.fromFoldable (map (_.slVar <<< _.key) wBuilt.plans)
    mBuilt = buildMaskedPlans wBuilt.nextId winSlices collected.masked
  if Array.null wBuilt.plans && Array.null mBuilt.plans then Nothing
  else
    let
      pHiExpr =
        if guardInfo.hiBias == 0 then limitPre
        else "(" <> limitPre <> " - " <> show (-guardInfo.hiBias) <> ")"
      maxStep = foldl (\m p -> max m p.key.stride) primaryStep wBuilt.plans
      maxPosOff = foldl (\m p -> max m (max 0 p.maxOff)) 0 wBuilt.plans
      limMargin = max maxStep (max 0 (-guardInfo.hiBias)) + maxPosOff
      baseGuard =
        if Array.null wBuilt.plans then []
        else
          [ primarySlot <> " >= 0"
          , primarySlot <> " <= " <> pHiExpr
          , limitPre <> " <= " <> show (2147483647 - limMargin)
          ]
      fmtOff n =
        if n == 0 then ""
        else if n > 0 then " + " <> show n
        else " - " <> show (-n)
      windowBounds p =
        case Map.lookup p.key.ivName lockstepIvs of
          Nothing -> { guards: [ "false" ], init: [] }
          Just ls ->
            let
              q0 = ls.slot
              basePfx = case p.key.base of
                Just b -> b <> " + "
                Nothing -> ""
              startE = basePfx <> q0 <> fmtOff p.minOff
              qGuards =
                if q0 == primarySlot then []
                else [ q0 <> " >= 0", q0 <> " <= 2147483615" ]
              baseGuards = case p.key.base of
                Just b ->
                  [ "int64(int32(" <> b <> ")) == " <> b
                  , "(" <> basePfx <> q0 <> ") >= -2147483648"
                  ]
                Nothing -> []
            in
              { guards: qGuards <> baseGuards <>
                  [ "(" <> startE <> ") >= 0"
                  , "((" <> startE <> ") + " <> show p.winSpan <> ") <= int64(len(" <> p.key.slVar <> "))"
                  , "int64(len(" <> p.key.slVar <> ")) <= 2147483615"
                  ]
              , init:
                  [ rawGo (p.winVar <> " := " <> p.key.slVar <> "[" <> startE <> ":]")
                  , rawGo ("_ = " <> p.winVar)
                  ]
              }
      wData = map windowBounds wBuilt.plans
      maskedGuards = map (\m -> "len(" <> m.tblVar <> ") > " <> show m.maxIdx) mBuilt.plans
      maskedInits = Array.concatMap (\m -> [ rawGo (m.subVar <> " := " <> m.tblVar <> "[:" <> show (m.maxIdx + 1) <> "]"), rawGo ("_ = " <> m.subVar) ]) mBuilt.plans
      -- Re-map planMap keys back to stride=1 for `rewriteAccesses` since `analyzeAffine` produces stride=1 for `iv + off`.
      rwPlanMap = Map.fromFoldable (map (\p -> Tuple (p.key { stride = 1 }) p) wBuilt.plans)
      yesRewritten0 = rewriteAccesses allKnownSlices ivSet resolveRoot isInvSlice resolveInv yesLocalExprs rwPlanMap mBuilt.map guardInfo.yesBody
      advances = map (\p -> rawGo (p.winVar <> " = " <> p.winVar <> "[" <> show p.key.stride <> ":]")) wBuilt.plans
      yesRewritten1 = pruneDeadPureAssigns (insertBeforeContinue label advances yesRewritten0)
      lenFailGuard =
        case Array.uncons (map (\p -> GoBinOp "<" (GoCall (GoVar "len") [ GoVar p.winVar ]) (GoInt p.winSpan)) wBuilt.plans) of
          Nothing -> []
          Just { head, tail } ->
            let failCond = foldl (\c lc -> GoBinOp "||" c lc) head tail
            in [ GoIfElse failCond [ rawGo ("break " <> label) ] [] ]
      yesWithBreak = lenFailGuard <> yesRewritten1
      newGuardStmts = case guardInfo.wrapKind of
        WrapNone -> [ GoIfElse guardInfo.condExpr yesWithBreak [] ]
        WrapBlock -> [ GoBlock [ GoIfElse guardInfo.condExpr yesWithBreak [] ] ]
        WrapBraces -> [ rawGo "{", GoIfElse guardInfo.condExpr yesWithBreak [], rawGo "}" ]
      fastBody = Array.take guardInfo.stmtStart bodyStmts <> newGuardStmts <> restStmts
      fastLoop0 = GoFor label fastBody
      allGuards = Array.nub (baseGuard <> Array.concatMap _.guards wData <> maskedGuards)
      preInits = Array.concatMap _.init wData <> maskedInits
      lblSuffix = "_bce" <> show mBuilt.nextId <> "_"
    in case renameLoopLabelsSafe ctx.allFnLabels lblSuffix fastLoop0 of
      Nothing -> Nothing
      Just fastLoop ->
        Just
          { stmts:
              [ GoIfElse (rawGo (String.joinWith " && " allGuards))
                  (preInits <> [ fastLoop ])
                  []
              , GoFor label bodyStmts
              ]
          , nextId: mBuilt.nextId + 1
          }

-- ============================================================================
-- Transform 3: `ST.while` (`GoFor ""`) with Scalarized STRef IV + Masked Tables
-- ============================================================================

-- Track which boolean variables are guaranteed `false` upon normal fallthrough of `stmts`,
-- properly intersecting with any `goto endLbl` early exits when `endLbl:` is reached.
type FalseState =
  { kf :: Set String
  , gotos :: Map String (Set String)
  , exited :: Boolean
  }

runGuaranteedFalseFrom :: FalseState -> Array GoExpr -> FalseState
runGuaranteedFalseFrom = foldl runOne
  where
  parseLbl raw =
    let t = String.trim raw
    in case String.stripSuffix (Pattern ": ;") t of
      Just l | isSimpleIdent l && l /= "default" -> Just l
      _ -> case String.stripSuffix (Pattern ":;") t of
        Just l | isSimpleIdent l && l /= "default" -> Just l
        _ -> case String.stripSuffix (Pattern ":") t of
          Just l | isSimpleIdent l && l /= "default" -> Just l
          _ -> Nothing

  parseGoto raw =
    case String.stripPrefix (Pattern "goto ") (String.trim raw) of
      Just l | isSimpleIdent (String.trim l) -> Just (String.trim l)
      _ -> Nothing

  recordGoto lbl kf gotos =
    Map.alter (\cur -> Just (case cur of
      Nothing -> kf
      Just prev -> Set.intersection prev kf)) lbl gotos

  runStmts st = foldl runOne st

  runOne st s
    | st.exited = case s of
        GoRaw { text } | Just lbl <- parseLbl text ->
          case Map.lookup lbl st.gotos of
            Just gkf -> { kf: gkf, gotos: Map.delete lbl st.gotos, exited: false }
            Nothing -> st
        GoBlock inner -> runStmts st inner
        _ -> st
    | otherwise = case s of
        GoMutate lhs (GoRaw { text })
          | isSimpleIdent lhs && String.trim text == "false" -> st { kf = Set.insert lhs st.kf }
          | isSimpleIdent lhs -> st { kf = Set.delete lhs st.kf }
        GoMutate lhs (GoVar rhs) | isSimpleIdent lhs ->
          if rhs == "false" || Set.member rhs st.kf then st { kf = Set.insert lhs st.kf }
          else st { kf = Set.delete lhs st.kf }
        GoMutate lhs _ | isSimpleIdent lhs -> st { kf = Set.delete lhs st.kf }
        GoAssign lhs (GoRaw { text })
          | isSimpleIdent lhs && String.trim text == "false" -> st { kf = Set.insert lhs st.kf }
        GoAssign lhs (GoVar rhs) | isSimpleIdent lhs ->
          if rhs == "false" || Set.member rhs st.kf then st { kf = Set.insert lhs st.kf }
          else st { kf = Set.delete lhs st.kf }
        GoRaw { text }
          | Just lbl <- parseGoto text ->
              st { gotos = recordGoto lbl st.kf st.gotos, exited = true }
          | Just lbl <- parseLbl text ->
              case Map.lookup lbl st.gotos of
                Just gkf -> st { kf = Set.intersection st.kf gkf, gotos = Map.delete lbl st.gotos }
                Nothing -> st
          | String.trim text == "break" -> st { exited = true }
        GoReturn _ -> st { exited = true }
        GoBlock inner -> runStmts st inner
        GoIfElse _ y n ->
          let
            ry = runStmts st y
            rn = runStmts (st { gotos = ry.gotos }) n
          in
            if ry.exited && rn.exited then rn { exited = true }
            else if ry.exited then rn
            else if rn.exited then ry { gotos = rn.gotos }
            else { kf: Set.intersection ry.kf rn.kf, gotos: rn.gotos, exited: false }
        _ -> st

-- Check if every execution path through `stmts` guarantees `flagVar == false` (or breaks/returns).
blockAlwaysExits :: String -> Array GoExpr -> Boolean
blockAlwaysExits flagVar stmts =
  let r = runGuaranteedFalseFrom { kf: Set.empty, gotos: Map.empty, exited: false } stmts
  in (r.exited && Map.isEmpty r.gotos)
       || (not r.exited && Set.member flagVar r.kf)
       || (r.exited && not (Map.isEmpty r.gotos) && Array.all (Set.member flagVar) (Array.fromFoldable (Map.values r.gotos)))

-- Check if entering `blk` and then executing `suffix` (up to `if !(flagVar) { break }`)
-- provably forces `flagVar == false` (or exits via break/return) with no unresolved gotos.
blockForcesExit :: String -> Array GoExpr -> Array GoExpr -> Boolean
blockForcesExit flagVar blk suffix =
  let
    r1 = runGuaranteedFalseFrom { kf: Set.empty, gotos: Map.empty, exited: false } blk
    r2 = runGuaranteedFalseFrom r1 suffix
  in
    Map.isEmpty r2.gotos && (r2.exited || Set.member flagVar r2.kf)

-- Match a direct `refVar = iv + k` OR a 0-arg `GoFuncBlock` IIFE write
-- `lhs = func() Value { refVar = iv + k; return Int(refVar) }().IntVal` (as emitted by LocalSTRefs).
matchWhileRefStepStmt :: String -> String -> GoExpr -> Maybe Int
matchWhileRefStepStmt iv refVar = case _ of
  GoMutate lhs rhs | lhs == refVar -> _.k <$> matchIvPlusPos (\v -> v == iv) rhs
  GoMutate lhs rhs | lhs /= refVar -> matchIifeRefWrite rhs
  GoAssign lhs rhs | lhs /= refVar -> matchIifeRefWrite rhs
  _ -> Nothing
  where
  unwrapIife = case _ of
    GoSelector inner "IntVal" -> unwrapIife inner
    GoCall (GoVar "int64") [ inner ] -> unwrapIife inner
    e -> e
  matchIifeRefWrite rhs = case unwrapIife rhs of
    GoCall (GoFuncBlock [] [ GoMutate r1 stepExpr, GoReturn retExpr ] _) []
      | r1 == refVar
      , not (containsMutateOf refVar retExpr) ->
          _.k <$> matchIvPlusPos (\v -> v == iv) stepExpr
    _ -> Nothing

containsMutateOf :: String -> GoExpr -> Boolean
containsMutateOf v = chk
  where
  chk = case _ of
    GoMutate lhs rhs -> lhs == v || chk rhs
    GoBlock ss -> Array.any chk ss
    GoIfElse c y n -> chk c || Array.any chk y || Array.any chk n
    GoFor _ ss -> Array.any chk ss
    GoForRange _ ss -> Array.any chk ss
    GoFuncBlock _ ss _ -> Array.any chk ss
    GoFuncLit _ ss r _ -> Array.any chk ss || chk r
    GoCall fn args -> chk fn || Array.any chk args
    GoSelector o _ -> chk o
    GoAssign _ e -> chk e
    GoReturn e -> chk e
    GoBinOp _ l r -> chk l || chk r
    GoPrefixOp _ e -> chk e
    GoIndex a i -> chk a || chk i
    _ -> false

containsIndexUsing :: String -> GoExpr -> Boolean
containsIndexUsing iv = chk
  where
  chk = case _ of
    GoIndex _ idx -> mentionsVar iv idx
    GoBlock ss -> Array.any chk ss
    GoIfElse c y n -> chk c || Array.any chk y || Array.any chk n
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoCall fn args -> chk fn || Array.any chk args
    GoSelector o _ -> chk o
    GoAssign _ e -> chk e
    GoMutate _ e -> chk e
    GoReturn e -> chk e
    GoBinOp _ l r -> chk l || chk r
    GoPrefixOp _ e -> chk e
    _ -> false

parseLblIdent :: String -> Maybe String
parseLblIdent raw =
  let t = String.trim raw
  in case String.stripSuffix (Pattern ": ;") t of
    Just l | isSimpleIdent l && l /= "default" -> Just l
    _ -> case String.stripSuffix (Pattern ":;") t of
      Just l | isSimpleIdent l && l /= "default" -> Just l
      _ -> case String.stripSuffix (Pattern ":") t of
        Just l | isSimpleIdent l && l /= "default" -> Just l
        _ -> Nothing

parseGotoIdent :: String -> Maybe String
parseGotoIdent raw =
  case String.stripPrefix (Pattern "goto ") (String.trim raw) of
    Just l | isSimpleIdent (String.trim l) -> Just (String.trim l)
    _ -> Nothing

-- Check that every mutation to `refVar` in `stmts` is EITHER `refVar = iv + k` (1 <= k <= 16,
-- direct or via a single-write 0-arg GoFuncBlock IIFE) occurring at most once per continuing
-- execution path with no subsequent `iv`-indexed slice reads after the write, OR inside a
-- block that provably forces `flagVar == false` at loop exit. Returns `maxStep`.
checkWhileRefStep :: String -> String -> String -> Array GoExpr -> Array GoExpr -> Maybe Int
checkWhileRefStep flagVar iv refVar outerSuffix stmts =
  let
    initSt = { ok: true, maxStep: 0, written: false, gotos: Map.empty, exited: false }
    res = scan outerSuffix initSt stmts
  in if res.ok && res.maxStep >= 1 && res.maxStep <= 16 then Just res.maxStep else Nothing
  where
  recordGoto lbl w gotos =
    Map.alter (\cur -> Just (fromMaybe false cur || w)) lbl gotos

  scan suffix st0 ss = go 0 st0
    where
    n = Array.length ss
    go i st
      | not st.ok || i >= n = st
      | otherwise = case Array.index ss i of
          Nothing -> st
          Just s -> case extractBraceRange i ss of
            Just { inner, closeIdx } ->
              let remSuffix = Array.drop (closeIdx + 1) ss <> suffix
              in if st.exited then
                   -- Still scan labels in case a goto lands inside this braced group
                   go (closeIdx + 1) (scan remSuffix st inner)
                 else if blockForcesExit flagVar inner remSuffix then
                   go (closeIdx + 1) st
                 else
                   go (closeIdx + 1) (scan remSuffix st inner)
            Nothing ->
              let remSuffix = Array.drop (i + 1) ss <> suffix
              in go (i + 1) (step remSuffix st s)

  step remSuffix st s
    | not st.ok = st
    | st.exited = case s of
        GoRaw { text } | Just lbl <- parseLblIdent text ->
          case Map.lookup lbl st.gotos of
            Just gw -> st { written = gw, gotos = Map.delete lbl st.gotos, exited = false }
            Nothing -> st
        GoBlock inner -> scan remSuffix st inner
        _ -> st
    | otherwise = case s of
        _ | Just k <- matchWhileRefStepStmt iv refVar s ->
          if st.written || k < 1 || k > 16 then st { ok = false }
          else st { written = true, maxStep = max st.maxStep k }
        GoRaw { text }
          | Just lbl <- parseGotoIdent text ->
              st { gotos = recordGoto lbl st.written st.gotos, exited = true }
          | Just lbl <- parseLblIdent text ->
              case Map.lookup lbl st.gotos of
                Just gw -> st { written = st.written || gw, gotos = Map.delete lbl st.gotos }
                Nothing -> st
          | String.trim text == "break" -> st { exited = true }
          | otherwise -> if st.written && containsIndexUsing iv s then st { ok = false } else st
        GoReturn _ -> st { exited = true }
        GoBlock inner ->
          if blockForcesExit flagVar inner remSuffix then st
          else scan remSuffix st inner
        GoIfElse c y n ->
          if containsMutateOf refVar c || (st.written && containsIndexUsing iv c) then st { ok = false }
          else
            let
              ry = if blockForcesExit flagVar y remSuffix then st { exited = true } else scan remSuffix st y
              rn = if blockForcesExit flagVar n remSuffix then st { maxStep = ry.maxStep, gotos = ry.gotos, exited = true } else scan remSuffix (st { maxStep = ry.maxStep, gotos = ry.gotos }) n
              ok' = ry.ok && rn.ok
              maxS = max ry.maxStep rn.maxStep
            in
              if not ok' then rn { ok = false, maxStep = maxS }
              else if ry.exited && rn.exited then rn { exited = true, maxStep = maxS }
              else if ry.exited then rn { maxStep = maxS }
              else if rn.exited then ry { maxStep = maxS, gotos = rn.gotos }
              else { ok: true, maxStep: maxS, written: ry.written || rn.written, gotos: rn.gotos, exited: false }
        GoFor _ _ -> if containsMutateOf refVar s then st { ok = false } else st
        GoForRange _ _ -> if containsMutateOf refVar s then st { ok = false } else st
        other ->
          if containsMutateOf refVar other || (st.written && containsIndexUsing iv other) then st { ok = false }
          else st

insertAfterRefStep :: String -> String -> String -> (Int -> Array GoExpr) -> Array GoExpr -> Array GoExpr -> Array GoExpr
insertAfterRefStep flagVar iv refVar mkExtra outerSuffix = goArr outerSuffix
  where
  goArr suffix ss = goIdx 0 []
    where
    n = Array.length ss
    goIdx i acc
      | i >= n = acc
      | otherwise = case Array.index ss i of
          Nothing -> acc
          Just s -> case extractBraceRange i ss of
            Just { inner, closeIdx } ->
              let remSuffix = Array.drop (closeIdx + 1) ss <> suffix
              in if blockForcesExit flagVar inner remSuffix then
                   goIdx (closeIdx + 1) (acc <> Array.slice i (closeIdx + 1) ss)
                 else
                   goIdx (closeIdx + 1) (acc <> [ rawGo "{" ] <> goArr remSuffix inner <> [ rawGo "}" ])
            Nothing ->
              let remSuffix = Array.drop (i + 1) ss <> suffix
              in goIdx (i + 1) (acc <> go remSuffix s)
  go remSuffix s = case matchWhileRefStepStmt iv refVar s of
    Just k -> [ s ] <> mkExtra k
    Nothing -> case s of
      GoBlock inner ->
        if blockForcesExit flagVar inner remSuffix then [ s ]
        else [ GoBlock (goArr remSuffix inner) ]
      GoIfElse c y n ->
        let
          y' = if blockForcesExit flagVar y remSuffix then y else goArr remSuffix y
          n' = if blockForcesExit flagVar n remSuffix then n else goArr remSuffix n
        in [ GoIfElse c y' n' ]
      other -> [ other ]

-- Match `if !(flagVar) { break }` (or `if !flagVar { break }`).
matchBreakOnNotFlag :: GoExpr -> Maybe String
matchBreakOnNotFlag = case _ of
  GoIfElse (GoPrefixOp "!" (GoVar flag)) [ GoRaw { text } ] [] | String.trim text == "break" -> Just flag
  GoIfElse (GoRaw { text: c }) [ GoRaw { text: b } ] [] | String.trim b == "break" ->
    case String.stripPrefix (Pattern "!(") (String.trim c) >>= String.stripSuffix (Pattern ")") of
      Just f | isSimpleIdent (String.trim f) -> Just (String.trim f)
      _ -> Nothing
  _ -> Nothing

-- Match `k := int64(kRef)` or `k := kRef`.
matchReadRef :: GoExpr -> Maybe { iv :: String, refVar :: String }
matchReadRef = case _ of
  GoAssign iv (GoCall (GoVar "int64") [ GoVar refVar ]) | isSimpleIdent iv && isSimpleIdent refVar ->
    Just { iv, refVar }
  GoAssign iv (GoVar refVar) | isSimpleIdent iv && isSimpleIdent refVar ->
    Just { iv, refVar }
  _ -> Nothing

-- Match `if (k) >= (lim) { flag = false; goto endLbl }` (or `if (k) > (lim) ...`).
matchWhileBoundCheck :: String -> String -> GoExpr -> Maybe { limVar :: String, hiBias :: Int, condExpr :: GoExpr, yesStmts :: Array GoExpr }
matchWhileBoundCheck iv flagVar = case _ of
  GoIfElse cond@(GoBinOp op (GoVar v) (GoVar lim)) yes [] | v == iv && isSimpleIdent lim && (op == ">=" || op == ">") ->
    if blockAlwaysExits flagVar yes then
      Just { limVar: lim, hiBias: if op == ">=" then -1 else 0, condExpr: cond, yesStmts: yes }
    else Nothing
  _ -> Nothing

tryOptWhileFor :: Ctx -> Int -> Array GoExpr -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryOptWhileFor ctx nextId bodyStmts =
  let
    info = collectLoopInfo bodyStmts
    resolveRoot v = goRes 0 v
      where
      goRes d cur
        | d > 8 || Map.member cur info.mutates = cur
        | otherwise = case Map.lookup cur info.aliases of
            Just (Just p) | p /= cur -> goRes (d + 1) p
            _ -> cur
    isInvariantRoot r = not (Set.member r info.declared) && not (Map.member r info.mutates)
    localExprs = collectImmutableLocals info bodyStmts
  in
    case tryWhileSlidingWindow ctx nextId info resolveRoot isInvariantRoot localExprs bodyStmts of
      Just r -> Just r
      Nothing -> tryMaskedOnlyLoop ctx nextId info resolveRoot isInvariantRoot localExprs (GoFor "") bodyStmts

tryWhileSlidingWindow
  :: Ctx
  -> Int
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> Array GoExpr
  -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryWhileSlidingWindow ctx nextId info resolveRoot isInvariantRoot localExprs bodyStmts = do
  -- 1. Leading `k := int64(kRef)`
  first <- Array.index bodyStmts 0
  { iv, refVar } <- matchReadRef first
  if Set.member refVar info.declared || Map.member iv info.mutates then Nothing else pure unit
  -- 2. Find `if !(flagVar) { break }` in top-level statements
  Tuple breakIdx flagVar <- Array.findMap
    (\i -> Array.index bodyStmts i >>= matchBreakOnNotFlag >>= \f -> Just (Tuple i f))
    (Array.range 0 (Array.length bodyStmts - 1))
  -- 3. Find bound check `if k >= lim { flag = false; goto end }` followed by work block
  foundBound <- findBoundAndWork iv flagVar bodyStmts
  if breakIdx < foundBound.workEnd || not (isInvariantRoot foundBound.limVar) then Nothing else pure unit
  -- Ensure `refVar` is not mutated anywhere in the loop body outside `foundBound.workBlock`.
  let
    outsideWork = Array.take foundBound.workStart bodyStmts <> Array.drop foundBound.workEnd bodyStmts
    outerSuffix = Array.slice foundBound.workEnd breakIdx bodyStmts
  if Array.any (containsMutateOf refVar) outsideWork then Nothing else pure unit
  -- 4. Verify `refVar` only updates by `k + S` (1 <= S <= 16, possibly varying per branch)
  --    at most once per continuing path inside `workBlock`.
  maxStep <- checkWhileRefStep flagVar iv refVar outerSuffix foundBound.workBlock
  let
    ivSet = Set.singleton iv
    resolveInv v =
      if v == iv || v == refVar then Nothing
      else
        let r = resolveRoot v
        in if isInvariantRoot r && r /= refVar then Just r else Nothing
    collected = collectSites ctx.sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs foundBound.workBlock
    whileSites = Array.mapMaybe
      (\s -> if s.stride == 1 then Just (s { stride = maxStep }) else Nothing)
      collected.affine
    wBuilt = buildWindowPlans nextId whileSites
    winSlices = Set.fromFoldable (map (_.slVar <<< _.key) wBuilt.plans)
    mBuilt = buildMaskedPlans wBuilt.nextId winSlices collected.masked
  if Array.null wBuilt.plans then Nothing
  else
    let
      fbVar = "__bce_fb_" <> show mBuilt.nextId
      pHiExpr =
        if foundBound.hiBias == 0 then foundBound.limVar
        else "(" <> foundBound.limVar <> " - " <> show (-foundBound.hiBias) <> ")"
      maxPosOff = foldl (\m p -> max m (max 0 p.maxOff)) 0 wBuilt.plans
      baseGuards =
        [ refVar <> " >= 0"
        , refVar <> " <= " <> pHiExpr
        , foundBound.limVar <> " <= " <> show (2147483647 - maxStep - maxPosOff)
        ]
      fmtOff n =
        if n == 0 then ""
        else if n > 0 then " + " <> show n
        else " - " <> show (-n)
      windowBounds p =
        let
          basePfx = case p.key.base of
            Just b -> b <> " + "
            Nothing -> ""
          startE = basePfx <> refVar <> fmtOff p.minOff
          baseGuards' = case p.key.base of
            Just b ->
              [ "int64(int32(" <> b <> ")) == " <> b
              , "(" <> basePfx <> refVar <> ") >= -2147483648"
              ]
            Nothing -> []
        in
          { guards: baseGuards' <>
              [ "(" <> startE <> ") >= 0"
              , "((" <> startE <> ") + " <> show p.winSpan <> ") <= int64(len(" <> p.key.slVar <> "))"
              , "int64(len(" <> p.key.slVar <> ")) <= 2147483615"
              ]
          , init:
              [ rawGo (p.winVar <> " := " <> p.key.slVar <> "[" <> startE <> ":]")
              , rawGo ("_ = " <> p.winVar)
              ]
          }
      wData = map windowBounds wBuilt.plans
      maskedGuards = map (\m -> "len(" <> m.tblVar <> ") > " <> show m.maxIdx) mBuilt.plans
      maskedInits = Array.concatMap (\m -> [ rawGo (m.subVar <> " := " <> m.tblVar <> "[:" <> show (m.maxIdx + 1) <> "]"), rawGo ("_ = " <> m.subVar) ]) mBuilt.plans
      rwPlanMap = Map.fromFoldable (map (\p -> Tuple (p.key { stride = 1 }) p) wBuilt.plans)
      mkAdvances k = map (\p -> rawGo (p.winVar <> " = " <> p.winVar <> "[" <> show k <> ":]")) wBuilt.plans
      workRewritten0 = rewriteAccesses ctx.sliceVars ivSet resolveRoot isInvariantRoot resolveInv localExprs rwPlanMap mBuilt.map foundBound.workBlock
      workRewritten1 = pruneDeadPureAssigns (insertAfterRefStep flagVar iv refVar mkAdvances outerSuffix workRewritten0)
      lenFailGuard =
        case Array.uncons (map (\p -> GoBinOp "<" (GoCall (GoVar "len") [ GoVar p.winVar ]) (GoInt p.winSpan)) wBuilt.plans) of
          Nothing -> []
          Just { head, tail } ->
            let failCond = foldl (\c lc -> GoBinOp "||" c lc) head tail
            in [ GoIfElse failCond [ GoMutate fbVar (rawGo "true"), rawGo "break" ] [] ]
      newWorkStmts = case foundBound.workWrap of
        WrapBlock -> [ GoBlock (lenFailGuard <> workRewritten1) ]
        _ -> [ rawGo "{" ] <> lenFailGuard <> workRewritten1 <> [ rawGo "}" ]
      fastBody =
        Array.take foundBound.workStart bodyStmts
          <> newWorkStmts
          <> Array.drop foundBound.workEnd bodyStmts
      fastLoop0 = GoFor "" fastBody
      allGuards = Array.nub (baseGuards <> Array.concatMap _.guards wData <> maskedGuards)
      preInits = [ GoMutate fbVar (rawGo "false") ] <> Array.concatMap _.init wData <> maskedInits
      lblSuffix = "_bce" <> show mBuilt.nextId <> "_"
    in case renameLoopLabelsSafe ctx.allFnLabels lblSuffix fastLoop0 of
      Nothing -> Nothing
      Just fastLoop ->
        Just
          { stmts:
              [ GoAssign fbVar (rawGo "true")
              , GoIfElse (rawGo (String.joinWith " && " allGuards))
                  (preInits <> [ fastLoop ])
                  []
              , GoIfElse (GoVar fbVar) [ GoFor "" bodyStmts ] []
              ]
          , nextId: mBuilt.nextId + 1
          }
  where
  findBoundAndWork iv flagVar ss = go 1
    where
    n = Array.length ss
    matchWork atIdx = case Array.index ss atIdx of
      Just (GoBlock ws) -> Just { workStart: atIdx, workEnd: atIdx + 1, workBlock: ws, workWrap: WrapBlock }
      _ -> case extractBraceRange atIdx ss of
        Just { inner, closeIdx } -> Just { workStart: atIdx, workEnd: closeIdx + 1, workBlock: inner, workWrap: WrapBraces }
        Nothing -> Nothing
    go i
      | i + 1 >= n = Nothing
      | otherwise = case Array.index ss i of
          Nothing -> Nothing
          Just s1 ->
            case matchWhileBoundCheck iv flagVar s1, matchWork (i + 1) of
              Just b, Just w ->
                Just { limVar: b.limVar, hiBias: b.hiBias, condExpr: b.condExpr, yesStmts: b.yesStmts, boundStart: i, boundWrap: WrapNone, workStart: w.workStart, workEnd: w.workEnd, workBlock: w.workBlock, workWrap: w.workWrap }
              _, _ -> case s1 of
                GoBlock [ inner ] -> case matchWhileBoundCheck iv flagVar inner, matchWork (i + 1) of
                  Just b, Just w ->
                    Just { limVar: b.limVar, hiBias: b.hiBias, condExpr: b.condExpr, yesStmts: b.yesStmts, boundStart: i, boundWrap: WrapBlock, workStart: w.workStart, workEnd: w.workEnd, workBlock: w.workBlock, workWrap: w.workWrap }
                  _, _ -> go (i + 1)
                _ -> case extractBraceRange i ss of
                  Just { inner: [ inner ], closeIdx } ->
                    case matchWhileBoundCheck iv flagVar inner, matchWork (closeIdx + 1) of
                      Just b, Just w ->
                        Just { limVar: b.limVar, hiBias: b.hiBias, condExpr: b.condExpr, yesStmts: b.yesStmts, boundStart: i, boundWrap: WrapBraces, workStart: w.workStart, workEnd: w.workEnd, workBlock: w.workBlock, workWrap: w.workWrap }
                      _, _ -> go (i + 1)
                  _ -> go (i + 1)

-- Fallback for loops with masked table lookups only (no sliding window).
tryMaskedOnlyLoop
  :: Ctx
  -> Int
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryMaskedOnlyLoop ctx nextId _info resolveRoot isInvariantRoot localExprs wrapLoop bodyStmts =
  let
    collected = collectSites ctx.sliceVars Set.empty resolveRoot isInvariantRoot (const Nothing) localExprs bodyStmts
    mBuilt = buildMaskedPlans nextId Set.empty collected.masked
  in
    if Array.null mBuilt.plans then Nothing
    else
      let
        maskedGuards = map (\m -> "len(" <> m.tblVar <> ") > " <> show m.maxIdx) mBuilt.plans
        maskedInits = Array.concatMap (\m -> [ rawGo (m.subVar <> " := " <> m.tblVar <> "[:" <> show (m.maxIdx + 1) <> "]"), rawGo ("_ = " <> m.subVar) ]) mBuilt.plans
        rewritten = rewriteAccesses ctx.sliceVars Set.empty resolveRoot isInvariantRoot (const Nothing) localExprs Map.empty mBuilt.map bodyStmts
        fastLoop0 = wrapLoop rewritten
        lblSuffix = "_bce" <> show mBuilt.nextId <> "_"
      in case renameLoopLabelsSafe ctx.allFnLabels lblSuffix fastLoop0 of
        Nothing -> Nothing
        Just fastLoop ->
          Just
            { stmts: [ GoIfElse (rawGo (String.joinWith " && " maskedGuards)) (maskedInits <> [ fastLoop ]) [ wrapLoop bodyStmts ] ]
            , nextId: mBuilt.nextId + 1
            }

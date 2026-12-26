module Gopurs.Opt.Linear.STArrayLoops.Hoist.FastBody
  ( eliminateMaskedBounds
  , stripSlowFallbacks
  , unboxDeadLocalMaybe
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
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), rawGo)
import Gopurs.Ast.Walk (isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, matchHoistedBoundsTop, matchHoistedInt32BoundsTop, slowPeekMaybeArrVar, slowPokeArrVar, unwrapInt64Else)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (mentionsVar)

-- | Static masked-shift bounds elimination inside non-empty fast STArray loops:
-- | When an index variable `idx` is provably in `[0, maxIdx]` via bitmask `& M`
-- | and optional logical right shift `IntZshr(_, S)` / `>> S` (with `M >= 0`),
-- | strengthen the loop entry guard to `len(sl) > maxIdx` and eliminate the
-- | per-access `if uint64(idx) < uint64(len(sl))` bounds check inside the loop.
eliminateMaskedBounds
  :: Set String
  -> LoopInfo
  -> Array GoExpr
  -> { stmts :: Array GoExpr, guards :: Array String }
eliminateMaskedBounds hoistedVars info stmts =
  let
    mutated = Map.keys info.mutates
    bounds = collectBounds mutated Map.empty stmts
    rw = rewriteStmts bounds stmts
    guards = map (\(Tuple hVar maxIdx) -> "len(" <> hVar <> ") > " <> show maxIdx)
      (Map.toUnfoldable rw.reqLen :: Array (Tuple String Int))
  in { stmts: rw.stmts, guards }
  where
  shiftRightNonNeg :: Int -> Int -> Int
  shiftRightNonNeg m s
    | s <= 0 || m <= 0 = m
    | otherwise = shiftRightNonNeg (m / 2) (s - 1)

  parseNonNegIntLit :: GoExpr -> Maybe Int
  parseNonNegIntLit = case _ of
    GoInt m | m >= 0 -> Just m
    GoCall (GoVar "int64") [ GoInt m ] | m >= 0 -> Just m
    GoRaw { text } -> case Int.fromString (String.trim text) of
      Just m | m >= 0 -> Just m
      _ -> Nothing
    _ -> Nothing

  evalBound :: Map String Int -> GoExpr -> Maybe Int
  evalBound env = case _ of
    GoVar v -> Map.lookup v env
    GoBinOp "&" _ rhs | Just m <- parseNonNegIntLit rhs -> Just m
    GoBinOp "&" lhs _ | Just m <- parseNonNegIntLit lhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ _, rhs ] | Just m <- parseNonNegIntLit rhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ lhs, _ ] | Just m <- parseNonNegIntLit lhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntZshr") [ e, sExpr ]
      | Just s <- parseNonNegIntLit sExpr, s >= 1 && s <= 31 ->
          let
            u32Bound = shiftRightNonNeg 2147483647 (s - 1)
          in
            Just $ case evalBound env e of
              Just m -> min (shiftRightNonNeg m s) u32Bound
              Nothing -> u32Bound
      | Just 0 <- parseNonNegIntLit sExpr ->
          evalBound env e
    GoBinOp ">>" e sExpr
      | Just s <- parseNonNegIntLit sExpr, s < 31 ->
          map (\m -> shiftRightNonNeg m s) (evalBound env e)
    _ -> Nothing

  collectBounds :: Set String -> Map String Int -> Array GoExpr -> Map String Int
  collectBounds mutated = foldl step
    where
    step env = case _ of
      GoAssign v rhs | not (Set.member v mutated) ->
        case evalBound env rhs of
          Just b -> Map.insert v b env
          Nothing -> env
      GoBlock ss -> collectBounds mutated env ss
      GoIfElse _ y n -> collectBounds mutated (collectBounds mutated env y) n
      _ -> env

  rewriteStmts :: Map String Int -> Array GoExpr -> { stmts :: Array GoExpr, reqLen :: Map String Int }
  rewriteStmts bounds = foldl step { stmts: [], reqLen: Map.empty }
    where
    recordReq hVar maxIdx m =
      Map.alter (\cur -> Just (max maxIdx (fromMaybe 0 cur))) hVar m

    step acc s = case s of
      GoIfElse (GoRaw { text }) yes _
        | Just (Tuple idxV hVar) <- matchHoistedBoundsTop text
        , Set.member hVar hoistedVars
        , Just maxIdx <- Map.lookup idxV bounds ->
            let ry = rewriteStmts bounds yes
            in
              { stmts: Array.snoc acc.stmts (GoBlock ry.stmts)
              , reqLen: Map.unionWith max (recordReq hVar maxIdx acc.reqLen) ry.reqLen
              }
      GoBlock ss ->
        let r = rewriteStmts bounds ss
        in { stmts: Array.snoc acc.stmts (GoBlock r.stmts), reqLen: Map.unionWith max acc.reqLen r.reqLen }
      GoIfElse c y n ->
        let
          ry = rewriteStmts bounds y
          rn = rewriteStmts bounds n
        in
          { stmts: Array.snoc acc.stmts (GoIfElse c ry.stmts rn.stmts)
          , reqLen: Map.unionWith max acc.reqLen (Map.unionWith max ry.reqLen rn.reqLen)
          }
      other -> acc { stmts = Array.snoc acc.stmts other }

-- | Eliminate dead local `BoxMaybe` IIFEs (`mb := func() Value { _v := src; if _v.V1 { return Just{_v.V0} }; return Nothing }()`)
-- | when `mb` is only consumed by `Just`/`Nothing` tag checks and `.V0` field extractions
-- | within the same lexical block (and `src` is never mutated afterward).
unboxDeadLocalMaybe :: GoExpr -> GoExpr
unboxDeadLocalMaybe = goExpr
  where
  parseBoxMaybeRaw :: String -> Maybe { srcVar :: String, elemTy :: String }
  parseBoxMaybeRaw raw = do
    let lines = map String.trim (String.split (Pattern "\n") (String.trim raw))
    case lines of
      [ "func() gopurs_runtime.Value {", bindLine, "if _v.V1 {", retJustLine, "}", "return gopurs_runtime.Value{Type: 9, IntVal: 930809136}", "}()" ] -> do
        srcVar <- String.stripPrefix (Pattern "_v := ") bindLine
        if not (isSimpleIdent srcVar) then Nothing else pure unit
        r1 <- String.stripPrefix (Pattern "return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[") retJustLine
        elemTy <- String.stripSuffix (Pattern "]{Rc: 1, V0: _v.V0})}") r1
        Just { srcVar, elemTy }
      _ -> Nothing

  goExpr = case _ of
    GoBlock ss -> GoBlock (goStmts ss)
    GoFor lbl ss -> GoFor lbl (goStmts ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts ss)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts ss) (goExpr ret) rt
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    other -> other

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts stmts = step 0 []
    where
    n = Array.length stmts

    step i acc
      | i >= n = acc
      | otherwise = case Array.index stmts i of
          Nothing -> acc
          Just s@(GoAssign mbVar (GoRaw { text }))
            | Just info <- parseBoxMaybeRaw text ->
                let rest = Array.drop (i + 1) stmts
                in if not (srcIsMutated info.srcVar rest) then
                     let rewrittenRest = map (replaceMaybeUses mbVar info.srcVar info.elemTy) rest
                     in if not (Array.any (mentionsVar mbVar) rewrittenRest) then
                          -- Recursively process remaining statements with mbVar eliminated
                          acc <> goStmts rewrittenRest
                        else
                          step (i + 1) (Array.snoc acc s)
                   else
                     step (i + 1) (Array.snoc acc s)
          Just s -> step (i + 1) (Array.snoc acc (goExpr s))

  srcIsMutated :: String -> Array GoExpr -> Boolean
  srcIsMutated src = Array.any check
    where
    check = case _ of
      GoAssign v _ | v == src -> true
      GoMutate lhs _ | lhs == src -> true
      GoBlock ss -> Array.any check ss
      GoFor _ ss -> Array.any check ss
      GoForRange _ ss -> Array.any check ss
      GoIfElse _ y n -> Array.any check y || Array.any check n
      _ -> false

  replaceMaybeUses :: String -> String -> String -> GoExpr -> GoExpr
  replaceMaybeUses mbVar srcVar elemTy = rw
    where
    justCheck = "(" <> mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr != nil)"
    justCheckBare = mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr != nil"
    nothingCheck = "(" <> mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr == nil)"
    nothingCheckBare = mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr == nil"
    unwrapPat = "(*Constructor_Data_Maybe_Just[" <> elemTy <> "])(" <> mbVar <> ".UnsafePtr).V0"
    unwrapPat2 = "(*Constructor_Data_Maybe_Just[" <> elemTy <> "])((" <> mbVar <> ").UnsafePtr).V0"

    rwRaw t =
      let trimmed = String.trim t
      in if trimmed == ("_ = " <> mbVar) then "_ = " <> srcVar
         else
           String.replaceAll (Pattern unwrapPat2) (Replacement (srcVar <> ".V0"))
             (String.replaceAll (Pattern unwrapPat) (Replacement (srcVar <> ".V0"))
               (String.replaceAll (Pattern justCheck) (Replacement ("(" <> srcVar <> ".V1)"))
                 (String.replaceAll (Pattern justCheckBare) (Replacement (srcVar <> ".V1"))
                   (String.replaceAll (Pattern nothingCheck) (Replacement ("(!" <> srcVar <> ".V1)"))
                     (String.replaceAll (Pattern nothingCheckBare) (Replacement ("!" <> srcVar <> ".V1")) t)))))

    rw = case _ of
      GoMutate "_" (GoVar v) | v == mbVar -> GoMutate "_" (GoVar srcVar)
      GoConstructorAccess (GoVar v) sym _ 0 _
        | v == mbVar && sym.name == "Constructor_Data_Maybe_Just" ->
            GoStructAccess (GoVar srcVar) "V0"
      GoRaw r -> GoRaw (r { text = rwRaw r.text })
      GoFuncBlock ps ss rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncBlock ps ss rt
        else GoFuncBlock ps (map rw ss) rt
      GoFuncLit ps ss ret rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncLit ps ss ret rt
        else GoFuncLit ps (map rw ss) (rw ret) rt
      other -> mapGoExprChildren rw other

type StripFallbackCfg =
  { resolveRoot :: String -> String
  , rootToVar :: Map String String
  , hoistedVars :: Set String
  , int32Proven :: Map String (Set String)
  , promoteAllInt32 :: Boolean
  }

type StripFallbackExprRes =
  { expr :: GoExpr
  , count :: Int
  , int32Checks :: Set String
  }

stripSlowFallbacks
  :: (String -> String)
  -> Map String String
  -> Set String
  -> Map String (Set String)
  -> Boolean
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int, int32Checks :: Set String }
stripSlowFallbacks resolveRoot rootToVar hoistedVars int32Proven promoteAllInt32 =
  stripFallbackArray { resolveRoot, rootToVar, hoistedVars, int32Proven, promoteAllInt32 }

stripFallbackArray
  :: StripFallbackCfg
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int, int32Checks :: Set String }
stripFallbackArray cfg = foldl
  (\acc s ->
    let r = stripFallbackExpr cfg s
    in { stmts: Array.snoc acc.stmts r.expr, count: acc.count + r.count, int32Checks: Set.union acc.int32Checks r.int32Checks })
  { stmts: [], count: 0, int32Checks: Set.empty }

stripFallbackIfElseRaw :: StripFallbackCfg -> GoExpr -> String -> Array GoExpr -> Array GoExpr -> StripFallbackExprRes
stripFallbackIfElseRaw cfg cond text yes no =
  let
    arrMatchesHoisted arrV hVar =
      Set.member hVar cfg.hoistedVars && Map.lookup (cfg.resolveRoot arrV) cfg.rootToVar == Just hVar
    fallbackBoth =
      let ry = stripFallbackArray cfg yes
          rn = stripFallbackArray cfg no
      in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
  in case matchHoistedInt32BoundsTop text of
    Just { idxV, hV, valV } | Set.member hV cfg.hoistedVars ->
      let
        mbChecks = if cfg.promoteAllInt32 then Just Set.empty else Map.lookup valV cfg.int32Proven
        isRefreshRaw = case _ of
          GoRaw { text: t } -> String.contains (Pattern " = gopurs_runtime.STArrayInt32s(") t
          _ -> false
        mbSlowPoke = case Array.uncons no of
          Just { head: GoMutate _ slowCall, tail } | not (Array.null tail) && Array.all isRefreshRaw tail ->
            Just slowCall
          Just { head: innerIf, tail } | not (Array.null tail) && Array.all isRefreshRaw tail ->
            case unwrapInt64Else [ innerIf ] of
              [ GoMutate _ slowCall ] -> Just slowCall
              _ -> Nothing
          _ -> Nothing
      in case mbSlowPoke, mbChecks of
        Just slowCall, Just reqChecks ->
          case slowPokeArrVar slowCall of
            Just arrV | arrMatchesHoisted arrV hV ->
              let
                ry = stripFallbackArray cfg yes
                cleanCond = rawGo ("uint64(" <> idxV <> ") < uint64(len(" <> hV <> "))")
              in { expr: GoIfElse cleanCond ry.stmts [], count: ry.count + 1, int32Checks: Set.union reqChecks ry.int32Checks }
            _ -> fallbackBoth
        _, _ -> fallbackBoth
    _ ->
      case matchHoistedBoundsTop text of
        Just (Tuple _ hVar) | Set.member hVar cfg.hoistedVars ->
          case unwrapInt64Else no of
            -- Inline Poke or Inline Peek Maybe: `else { ok/res = STArray*Slow(arr, ...) }`
            [ GoMutate _ slowCall ] ->
              let
                mbArr = case slowPokeArrVar slowCall of
                  Just a -> Just a
                  Nothing -> slowPeekMaybeArrVar slowCall
              in case mbArr of
                Just arrV | arrMatchesHoisted arrV hVar ->
                  let ry = stripFallbackArray cfg yes
                  in { expr: GoIfElse cond ry.stmts [], count: ry.count + 1, int32Checks: ry.int32Checks }
                _ -> fallbackBoth
            -- Inline Peek Default: `else { slow := STArrayPeek*MaybeSlow(...); if slow.V1 { v = slow.V0 } else { defStmts } }`
            [ GoAssign slowVar slowCall
            , GoIfElse (GoSelector (GoVar slowVar1) "V1")
                [ GoMutate _ (GoSelector (GoVar slowVar2) "V0") ]
                defStmts
            ] | slowVar == slowVar1 && slowVar == slowVar2 ->
              case slowPeekMaybeArrVar slowCall of
                Just arrV | arrMatchesHoisted arrV hVar ->
                  let ry = stripFallbackArray cfg yes
                      rd = stripFallbackArray cfg defStmts
                  in { expr: GoIfElse cond ry.stmts rd.stmts, count: ry.count + rd.count + 1, int32Checks: Set.union ry.int32Checks rd.int32Checks }
                _ -> fallbackBoth
            _ -> fallbackBoth
        _ -> fallbackBoth

stripFallbackExpr :: StripFallbackCfg -> GoExpr -> StripFallbackExprRes
stripFallbackExpr cfg = case _ of
  GoIfElse cond@(GoRaw { text }) yes no ->
    stripFallbackIfElseRaw cfg cond text yes no
  GoIfElse c y n ->
    let rc = stripFallbackExpr cfg c
        ry = stripFallbackArray cfg y
        rn = stripFallbackArray cfg n
    in { expr: GoIfElse rc.expr ry.stmts rn.stmts, count: rc.count + ry.count + rn.count, int32Checks: Set.union rc.int32Checks (Set.union ry.int32Checks rn.int32Checks) }
  GoBlock ss ->
    let rs = stripFallbackArray cfg ss
    in { expr: GoBlock rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
  GoFor lbl ss ->
    let rs = stripFallbackArray cfg ss
    in { expr: GoFor lbl rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
  GoForRange hdr ss ->
    let rs = stripFallbackArray cfg ss
    in { expr: GoForRange hdr rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ] ->
    case Map.lookup (cfg.resolveRoot arrV) cfg.rootToVar of
      Just hVar ->
        { expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar hVar ] ], count: 1, int32Checks: Set.empty }
      Nothing ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ], count: 0, int32Checks: Set.empty }
  GoCall fn args ->
    let rf = stripFallbackExpr cfg fn
        ra = stripFallbackArray cfg args
    in { expr: GoCall rf.expr ra.stmts, count: rf.count + ra.count, int32Checks: Set.union rf.int32Checks ra.int32Checks }
  GoAssign k e ->
    let re = stripFallbackExpr cfg e
    in { expr: GoAssign k re.expr, count: re.count, int32Checks: re.int32Checks }
  GoMutate k e ->
    let re = stripFallbackExpr cfg e
    in { expr: GoMutate k re.expr, count: re.count, int32Checks: re.int32Checks }
  GoReturn e ->
    let re = stripFallbackExpr cfg e
    in { expr: GoReturn re.expr, count: re.count, int32Checks: re.int32Checks }
  GoBinOp op l r ->
    let rl = stripFallbackExpr cfg l
        rr = stripFallbackExpr cfg r
    in { expr: GoBinOp op rl.expr rr.expr, count: rl.count + rr.count, int32Checks: Set.union rl.int32Checks rr.int32Checks }
  GoPrefixOp op e ->
    let re = stripFallbackExpr cfg e
    in { expr: GoPrefixOp op re.expr, count: re.count, int32Checks: re.int32Checks }
  GoIndex e i ->
    let re = stripFallbackExpr cfg e
        ri = stripFallbackExpr cfg i
    in { expr: GoIndex re.expr ri.expr, count: re.count + ri.count, int32Checks: Set.union re.int32Checks ri.int32Checks }
  GoSelector e f ->
    let re = stripFallbackExpr cfg e
    in { expr: GoSelector re.expr f, count: re.count, int32Checks: re.int32Checks }
  GoTypeAssertion e ty ->
    let re = stripFallbackExpr cfg e
    in { expr: GoTypeAssertion re.expr ty, count: re.count, int32Checks: re.int32Checks }
  GoRecordDict ty ps ->
    let
      step acc (Tuple k v) =
        let rv = stripFallbackExpr cfg v
        in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count, int32Checks: Set.union acc.int32Checks rv.int32Checks }
      r = foldl step { ps: [], count: 0, int32Checks: Set.empty } ps
    in { expr: GoRecordDict ty r.ps, count: r.count, int32Checks: r.int32Checks }
  GoRecordUpdateNative ty o ps ->
    let
      ro = stripFallbackExpr cfg o
      step acc (Tuple k v) =
        let rv = stripFallbackExpr cfg v
        in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count, int32Checks: Set.union acc.int32Checks rv.int32Checks }
      r = foldl step { ps: [], count: ro.count, int32Checks: ro.int32Checks } ps
    in { expr: GoRecordUpdateNative ty ro.expr r.ps, count: r.count, int32Checks: r.int32Checks }
  GoFuncBlock ps ss rt ->
    let rs = stripFallbackArray cfg ss
    in { expr: GoFuncBlock ps rs.stmts rt, count: rs.count, int32Checks: rs.int32Checks }
  GoFuncLit ps ss ret rt ->
    let rs = stripFallbackArray cfg ss
        rr = stripFallbackExpr cfg ret
    in { expr: GoFuncLit ps rs.stmts rr.expr rt, count: rs.count + rr.count, int32Checks: Set.union rs.int32Checks rr.int32Checks }
  GoStructValue n tys args ->
    let ra = stripFallbackArray cfg args
    in { expr: GoStructValue n tys ra.stmts, count: ra.count, int32Checks: ra.int32Checks }
  GoConstructor t s tys args ->
    let ra = stripFallbackArray cfg args
    in { expr: GoConstructor t s tys ra.stmts, count: ra.count, int32Checks: ra.int32Checks }
  other -> { expr: other, count: 0, int32Checks: Set.empty }

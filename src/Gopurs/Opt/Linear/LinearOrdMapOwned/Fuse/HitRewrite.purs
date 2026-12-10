module Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse.HitRewrite
  ( HitRewriteCfg
  , collectExprVars
  , exprMayMutateMap
  , isPureKeyOrMapExpr
  , rewriteHitStmts
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.Walk (containsIdent, normField)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (refName, safeReadAfterWrite)

type WriteTrack =
  { all :: Boolean
  , fields :: Set String
  }

type HitRewriteCfg =
  { uniqueSliceOrdMaps :: Boolean
  , ptrMode :: Boolean
  , resVar :: String
  , insertHelper :: String
  , kStr :: String
  , mStr :: String
  , mapExpr :: GoExpr
  , kmVars :: Set String
  }

type HitStmtRes =
  { stmt :: GoExpr
  , inv :: Boolean
  , ch :: Boolean
  , wt :: WriteTrack
  , safe :: Boolean
  }

type HitExprRes =
  { expr :: GoExpr
  , inv :: Boolean
  , ch :: Boolean
  , wt :: WriteTrack
  , safe :: Boolean
  }

type HitSeqRes =
  { stmts :: Array GoExpr
  , changed :: Boolean
  , inv :: Boolean
  , wt :: WriteTrack
  , ptrSafe :: Boolean
  }

-- WriteTrack encoded cleanly as:
--   all == true -> whole slot overwritten (*slot = ...)
--   all == false, Set.isEmpty fields -> no write yet
--   all == false, non-empty fields -> only those normalized fields mutated
noWt :: WriteTrack
noWt = { all: false, fields: Set.empty }

hasWt :: WriteTrack -> Boolean
hasWt w = w.all || not (Set.isEmpty w.fields)

mergeWt :: WriteTrack -> WriteTrack -> WriteTrack
mergeWt a b =
  if a.all || b.all then { all: true, fields: Set.empty }
  else { all: false, fields: Set.union a.fields b.fields }

endsWithExit :: Array GoExpr -> Boolean
endsWithExit ss = case Array.last ss of
  Just (GoReturn _) -> true
  Just (GoRaw { text }) ->
    let t = String.trim text
    in t == "return" || String.stripPrefix (Pattern "goto end_branch_") t /= Nothing
  Just (GoBlock inner) -> endsWithExit inner
  _ -> false

-- Walk statements in `hit` branch, replacing matching `OrdMapInsert{Int,Str}Typed(k, newV, m, boxV)`
-- before any invalidating operation on `m` or `k`.
-- Also tracks which fields of the live slot were mutated so zero-copy `ptrMode`
-- fails closed whenever a subsequent read overlaps a mutated field.
rewriteHitStmts
  :: HitRewriteCfg
  -> Array GoExpr
  -> { stmts :: Array GoExpr, changed :: Boolean, ptrSafe :: Boolean }
rewriteHitStmts cfg stmts =
  let r = rwHitSeq cfg stmts
  in { stmts: r.stmts, changed: r.changed, ptrSafe: r.ptrSafe }

rwHitSeq :: HitRewriteCfg -> Array GoExpr -> HitSeqRes
rwHitSeq cfg ss =
  let r = step 0 false false noWt true []
  in { stmts: r.acc, changed: r.changed, inv: r.inv, wt: r.wt, ptrSafe: r.ptrSafe }
  where
  step idx inv ch wt safe acc
    | idx >= Array.length ss = { acc, changed: ch, inv, wt, ptrSafe: safe }
    | otherwise = case Array.index ss idx of
        Nothing -> { acc, changed: ch, inv, wt, ptrSafe: safe }
        Just s ->
          if inv then
            let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar s)
            in step (idx + 1) true ch wt safe' (Array.snoc acc s)
          else
            let
              safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar s)
              r = rwHitStmt cfg s
              wt' = mergeWt wt r.wt
            in step (idx + 1) r.inv (ch || r.ch) wt' (safeBefore && r.safe) (Array.snoc acc r.stmt)

rwHitStmt :: HitRewriteCfg -> GoExpr -> HitStmtRes
rwHitStmt cfg = case _ of
  GoReturn e ->
    let r = rwHitExpr cfg e
    in { stmt: GoReturn r.expr, inv: true, ch: r.ch, wt: r.wt, safe: r.safe }
  GoAssign lhs e ->
    let
      r = rwHitExpr cfg e
      inv' = r.inv || r.ch || Set.member lhs cfg.kmVars
    in { stmt: GoAssign lhs r.expr, inv: inv', ch: r.ch, wt: r.wt, safe: r.safe }
  GoMutate lhs e ->
    let
      r = rwHitExpr cfg e
      inv' = r.inv || r.ch || Array.any (\v -> containsIdent v lhs) (Array.fromFoldable cfg.kmVars)
    in { stmt: GoMutate lhs r.expr, inv: inv', ch: r.ch, wt: r.wt, safe: r.safe }
  GoBlock ss ->
    let
      r = rwHitSeq cfg ss
      inv' = if endsWithExit ss then true else (r.inv || r.changed)
      wt' = if endsWithExit ss then noWt else r.wt
    in { stmt: GoBlock r.stmts, inv: inv', ch: r.changed, wt: wt', safe: r.ptrSafe }
  GoIfElse c y n ->
    let rc = rwHitExpr cfg c
    in
      if rc.inv || rc.ch then
        let
          safeBranches = not (hasWt rc.wt) || (Array.all (safeReadAfterWrite rc.wt cfg.resVar) y && Array.all (safeReadAfterWrite rc.wt cfg.resVar) n)
        in { stmt: GoIfElse rc.expr y n, inv: true, ch: rc.ch, wt: rc.wt, safe: rc.safe && safeBranches }
      else
        let
          ry = rwHitSeq cfg y
          rn = rwHitSeq cfg n
          yExit = endsWithExit y
          nExit = endsWithExit n
          yInvAfter = not yExit && (ry.inv || ry.changed)
          nInvAfter = not nExit && (rn.inv || rn.changed)
          wtAfter = mergeWt (if yExit then noWt else ry.wt) (if nExit then noWt else rn.wt)
        in { stmt: GoIfElse rc.expr ry.stmts rn.stmts, inv: yInvAfter || nInvAfter, ch: rc.ch || ry.changed || rn.changed, wt: wtAfter, safe: rc.safe && ry.ptrSafe && rn.ptrSafe }
  other@(GoRaw { text }) ->
    let
      t = String.trim text
      isControlRaw = String.contains (Pattern "goto ") t
        || String.stripSuffix (Pattern ":") t /= Nothing
    in { stmt: other, inv: isControlRaw || exprMayMutateMap cfg.mStr cfg.kmVars other, ch: false, wt: noWt, safe: true }
  other ->
    { stmt: other, inv: exprMayMutateMap cfg.mStr cfg.kmVars other, ch: false, wt: noWt, safe: true }

isResV0 :: String -> GoExpr -> Boolean
isResV0 resVar = case _ of
  GoStructAccess (GoVar v) "V0" | v == resVar -> true
  GoSelector (GoVar v) "V0" | v == resVar -> true
  GoRecordFieldAccess (GoVar v) "V0" | v == resVar -> true
  GoRaw { text } ->
    let t = String.trim text
    in t == (resVar <> ".V0") || t == ("(" <> resVar <> ".V0)")
  _ -> false

isSnocFnName :: String -> Boolean
isSnocFnName n =
  n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0

matchSnocResV0 :: String -> GoExpr -> Maybe GoExpr
matchSnocResV0 resVar = case _ of
  GoCall (GoRef ref) [ sliceArg, elemArg ]
    | isResV0 resVar sliceArg && isSnocFnName (refName ref) ->
        Just elemArg
  GoCall (GoVar n) [ sliceArg, elemArg ]
    | isResV0 resVar sliceArg && isSnocFnName n ->
        Just elemArg
  _ -> Nothing

buildSlotWriteStmts :: HitRewriteCfg -> GoExpr -> { stmts :: Array GoExpr, wt :: WriteTrack }
buildSlotWriteStmts cfg newVal =
  let slotPtrPrefix = if cfg.ptrMode then cfg.resVar <> ".V0" else cfg.resVar <> ".V2"
  in case newVal of
    GoRecordUpdateNative _ base updates | isResV0 cfg.resVar base && not (Array.null updates) ->
      let
        fs = Set.fromFoldable (map (normField <<< fst) updates)
        stmtsOut =
          if Array.length updates == 1 then
            case Array.head updates of
              Just (Tuple f e) -> [ GoMutate (slotPtrPrefix <> "." <> normField f) e ]
              Nothing -> [ GoMutate ("*" <> slotPtrPrefix) newVal ]
          else
            let
              indexed = Array.mapWithIndex Tuple updates
              assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__omf_" <> show i) e) indexed
              muts = map (\(Tuple i (Tuple f _)) -> GoMutate (slotPtrPrefix <> "." <> normField f) (GoVar ("__omf_" <> show i))) indexed
            in assigns <> muts
      in { stmts: stmtsOut, wt: { all: false, fields: fs } }
    _ | cfg.uniqueSliceOrdMaps, Just elemArg <- matchSnocResV0 cfg.resVar newVal ->
      { stmts:
          [ GoIfElse
              (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapIsFreshOwned") [ cfg.mapExpr ])
              [ GoMutate ("*" <> slotPtrPrefix) (GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoStructAccess (GoVar cfg.resVar) "V0", elemArg ]) ]
              [ GoMutate ("*" <> slotPtrPrefix) newVal ]
          ]
      , wt: { all: true, fields: Set.empty }
      }
    _ ->
      { stmts: [ GoMutate ("*" <> slotPtrPrefix) newVal ]
      , wt: { all: true, fields: Set.empty }
      }

rwHitExpr :: HitRewriteCfg -> GoExpr -> HitExprRes
rwHitExpr cfg expr =
  let
    slotMutGuard =
      if cfg.ptrMode then GoStructAccess (GoVar cfg.resVar) "V2"
      else GoBinOp "!=" (GoStructAccess (GoVar cfg.resVar) "V2") (rawGo "nil")
  in case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ]
      | fnName == cfg.insertHelper
      , printGoExpr kArg == cfg.kStr
      , printGoExpr mArg == cfg.mStr
      , not (exprMayMutateMap cfg.mStr cfg.kmVars newVal) ->
          let
            sw = buildSlotWriteStmts cfg newVal
            inPlaceIIFE = GoCall
              (GoFuncBlock []
                [ GoIfElse
                    slotMutGuard
                    (sw.stmts <> [ GoReturn cfg.mapExpr ])
                    []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ])
                ]
                TypeValue)
              []
          in { expr: inPlaceIIFE, inv: false, ch: true, wt: sw.wt, safe: true }
    GoCall
      (GoFuncBlock [ Tuple _ _, Tuple "_v" _, Tuple "_m" TypeValue ]
        [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped") _) ]
        TypeValue)
      [ kArg, newVal, mArg ]
      | cfg.insertHelper == "OrdMapInsertTupleIntIntTyped"
      , printGoExpr kArg == cfg.kStr
      , printGoExpr mArg == cfg.mStr
      , not (exprMayMutateMap cfg.mStr cfg.kmVars newVal) ->
          let
            sw = buildSlotWriteStmts cfg newVal
            inPlaceIIFE = GoCall
              (GoFuncBlock []
                [ GoIfElse
                    slotMutGuard
                    (sw.stmts <> [ GoReturn cfg.mapExpr ])
                    []
                , GoReturn expr
                ]
                TypeValue)
              []
          in { expr: inPlaceIIFE, inv: false, ch: true, wt: sw.wt, safe: true }
    GoRecordUpdateNative ty o ps ->
      let
        ro = rwHitExpr cfg o
        rp = rwHitPairs cfg ro.inv ro.ch ro.wt ro.safe ps
      in { expr: GoRecordUpdateNative ty ro.expr rp.pairs, inv: rp.inv, ch: rp.ch, wt: rp.wt, safe: rp.safe }
    GoRecordDict ty ps ->
      let rp = rwHitPairs cfg false false noWt true ps
      in { expr: GoRecordDict ty rp.pairs, inv: rp.inv, ch: rp.ch, wt: rp.wt, safe: rp.safe }
    GoStructValue n tys args ->
      let ra = rwHitArgs cfg false false noWt true args
      in { expr: GoStructValue n tys ra.args, inv: ra.inv, ch: ra.ch, wt: ra.wt, safe: ra.safe }
    GoConstructor n sym tys args ->
      let ra = rwHitArgs cfg false false noWt true args
      in { expr: GoConstructor n sym tys ra.args, inv: ra.inv, ch: ra.ch, wt: ra.wt, safe: ra.safe }
    GoFuncBlock ps ss ty ->
      -- Zero-arg IIFE (like record update/clone blocks)
      if Array.null ps then
        let r = rewriteHitStmts cfg ss
        in { expr: GoFuncBlock ps r.stmts ty, inv: true, ch: r.changed, wt: if r.changed then { all: true, fields: Set.empty } else noWt, safe: r.ptrSafe }
      else { expr, inv: false, ch: false, wt: noWt, safe: true }
    GoCall (GoFuncBlock [] ss ty) [] ->
      let r = rewriteHitStmts cfg ss
      in { expr: GoCall (GoFuncBlock [] r.stmts ty) [], inv: true, ch: r.changed, wt: if r.changed then { all: true, fields: Set.empty } else noWt, safe: r.ptrSafe }
    other ->
      { expr: other, inv: exprMayMutateMap cfg.mStr cfg.kmVars other, ch: false, wt: noWt, safe: true }

rwHitPairs
  :: HitRewriteCfg
  -> Boolean
  -> Boolean
  -> WriteTrack
  -> Boolean
  -> Array (Tuple String GoExpr)
  -> { pairs :: Array (Tuple String GoExpr), inv :: Boolean, ch :: Boolean, wt :: WriteTrack, safe :: Boolean }
rwHitPairs cfg inv0 ch0 wt0 safe0 ps = goP 0 inv0 ch0 wt0 safe0 []
  where
  goP i inv ch wt safe acc
    | i >= Array.length ps = { pairs: acc, inv, ch, wt, safe }
    | otherwise = case Array.index ps i of
        Nothing -> { pairs: acc, inv, ch, wt, safe }
        Just (Tuple f e) ->
          if inv then
            let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar e)
            in goP (i + 1) true ch wt safe' (Array.snoc acc (Tuple f e))
          else
            let
              safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar e)
              r = rwHitExpr cfg e
            in goP (i + 1) r.inv (ch || r.ch) (mergeWt wt r.wt) (safeBefore && r.safe) (Array.snoc acc (Tuple f r.expr))

rwHitArgs
  :: HitRewriteCfg
  -> Boolean
  -> Boolean
  -> WriteTrack
  -> Boolean
  -> Array GoExpr
  -> { args :: Array GoExpr, inv :: Boolean, ch :: Boolean, wt :: WriteTrack, safe :: Boolean }
rwHitArgs cfg inv0 ch0 wt0 safe0 args = goA 0 inv0 ch0 wt0 safe0 []
  where
  goA i inv ch wt safe acc
    | i >= Array.length args = { args: acc, inv, ch, wt, safe }
    | otherwise = case Array.index args i of
        Nothing -> { args: acc, inv, ch, wt, safe }
        Just e ->
          if inv then
            let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar e)
            in goA (i + 1) true ch wt safe' (Array.snoc acc e)
          else
            let
              safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt cfg.resVar e)
              r = rwHitExpr cfg e
            in goA (i + 1) r.inv (ch || r.ch) (mergeWt wt r.wt) (safeBefore && r.safe) (Array.snoc acc r.expr)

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
          , "OrdMapEnterOwned", "OrdMapSealOwned", "OrdMapInsertStrIfAbsent", "OrdMapInsertStrIntIfAbsent"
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

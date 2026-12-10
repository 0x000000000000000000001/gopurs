module Gopurs.Opt.Linear.STArrayLoops.Hoist
  ( bodyIsKindStable
  , rewriteExpr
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
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, collectLoopInfo, collectSliceSites, isSimpleIdent, loopIsResizeFree, matchHoistedBoundsTop, matchHoistedInt32BoundsTop, matchSliceCond, rawHasRiskyCall, resizeFreeBuiltins, resizeFreeRuntimeMethods, slowPeekMaybeArrVar, slowPokeArrVar, unwrapInt64Else)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (collectDefinedLabels, mentionsVar, optimizeCountedFastLoop, rawMentionsWord)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (analyzeFastInt32Pokes, int32ArraysPassedToCalls, rewriteInt32ToInt64Slice)

rewriteExpr :: Set String -> Set String -> Set String -> Map String String -> GoExpr -> GoExpr
rewriteExpr rfFns ksFns ks64Fns nativeSlices = go
  where
  go = case _ of
    GoBlock stmts -> GoBlock (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) stmts)
    GoFor label stmts ->
      let stmts0 = optimizeLoopRecordUpdates label stmts
      in case tryHoistFor rfFns ksFns ks64Fns nativeSlices label stmts0 of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoFor label (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) stmts0)
    GoForRange hdr stmts ->
      case tryHoistForRange rfFns ksFns ks64Fns nativeSlices hdr stmts of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) stmts)
    GoIfElse c y n -> GoIfElse (go c) (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) y) (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) ss) (go ret) rt
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector e f -> GoSelector (go e) f
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (map go) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (go o) (map (map go) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (go o) (map (map go) props)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec bs body -> GoLetRec (map (map go) bs) (go body)
    GoBranch bs def -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go def)
    other -> other
rewriteStmtInBlock :: Set String -> Set String -> Set String -> Map String String -> GoExpr -> Array GoExpr
rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices = case _ of
  GoFor label stmts ->
    let stmts0 = optimizeLoopRecordUpdates label stmts
    in case tryHoistFor rfFns ksFns ks64Fns nativeSlices label stmts0 of
      Just hoisted -> hoisted
      Nothing -> [ GoFor label (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) stmts0) ]
  GoForRange hdr stmts ->
    case tryHoistForRange rfFns ksFns ks64Fns nativeSlices hdr stmts of
      Just hoisted -> hoisted
      Nothing -> [ GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) stmts) ]
  other -> [ rewriteExpr rfFns ksFns ks64Fns nativeSlices other ]
tryHoistFor :: Set String -> Set String -> Set String -> Map String String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistFor rfFns ksFns ks64Fns nativeSlices label bodyStmts
  | not (SlabLoops.hasContinue label bodyStmts) = Nothing
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise =
      let
        info = collectLoopInfo bodyStmts
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        -- Collect unique (root, sliceFn) pairs in encounter order
        pairs = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.elem key acc) then
                 Array.snoc acc key
               else acc)
          []
          sites
      in
        if Array.null pairs then
          trySpecializeNativeCountedFor rfFns ksFns ks64Fns nativeSlices label info resolveRoot isInvariantRoot bodyStmts
        else
          let
            hoistMap :: Map (Tuple String String) String
            hoistMap = Map.fromFoldable $ Array.mapWithIndex
              (\i pair -> Tuple pair ("__st_sl_" <> label <> "_" <> show i))
              pairs
            decls = Array.mapWithIndex
              (\i (Tuple root sliceFn) ->
                let v = "__st_sl_" <> label <> "_" <> show i
                in [ rawGo (v <> " := " <> sliceFn <> "(" <> root <> ")")
                   , rawGo ("_ = " <> v)
                   ])
              pairs
            rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
            hoistedVars = Set.fromFoldable (Map.values hoistMap)
            inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
            -- Also recurse into any inner loops inside the rewritten body
            finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) inPlaceBody
            slowLoop = GoFor label finalBody
            loopStmts = specializeNonEmptyFastLoop rfFns ksFns ks64Fns nativeSlices (Just label) info resolveRoot isInvariantRoot pairs hoistMap (GoFor label) rewrittenBody slowLoop
          in
            Just (Array.concat decls <> loopStmts)
trySpecializeNativeCountedFor
  :: Set String
  -> Set String
  -> Set String
  -> Map String String
  -> String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Maybe (Array GoExpr)
trySpecializeNativeCountedFor rfFns ksFns ks64Fns nativeSlices label info resolveRoot isInvariantRoot bodyStmts =
  let
    finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) bodyStmts
    invNativeKinds = Map.filterKeys isInvariantRoot nativeSlices
    invNativeVars = Map.keys invNativeKinds
    counted = optimizeCountedFastLoop label info resolveRoot isInvariantRoot invNativeKinds invNativeVars finalBody
    slowLoop = GoFor label finalBody
    wrapFast beforeStmts guards preStmts optStmts =
      let
        fastLoop0 = GoFor label optStmts
        definedLabels = collectDefinedLabels fastLoop0
        suffix = pickFreshLabelSuffix definedLabels 0
      in case renameDefinedLabels definedLabels suffix fastLoop0 of
        Nothing -> Nothing
        Just fastLoop -> Just (beforeStmts <> [ GoIfElse (rawGo (String.joinWith " && " guards)) (preStmts <> [ fastLoop ]) [ slowLoop ] ])
  in
    if not (Array.null counted.preLoopStmts) && not (Array.null counted.extraGuards) then
      wrapFast counted.beforeGuard counted.extraGuards counted.preLoopStmts counted.optBody
    else if not (Set.isEmpty invNativeVars) then
      let masked = eliminateMaskedBounds invNativeVars info finalBody
      in if Array.null masked.guards then Nothing
         else wrapFast [] masked.guards [] masked.stmts
    else Nothing
extractForRangeHeaderVars :: String -> Maybe (Set String)
extractForRangeHeaderVars hdr =
  let
    trimmed = String.trim hdr
    clauses = map String.trim (String.split (Pattern ";") trimmed)
    parseDeclLhs clause = case String.split (Pattern ":=") clause of
      [ lhs, _ ] ->
        let vars = Array.filter (\v -> v /= "_" && isSimpleIdent v) (map String.trim (String.split (Pattern ",") lhs))
        in Just (Set.fromFoldable vars)
      _ -> Nothing
  in case clauses of
    [ rangeClause ] | String.contains (Pattern " range ") rangeClause -> parseDeclLhs rangeClause
    [ initClause, _, postClause ] -> do
      declVars <- parseDeclLhs initClause
      -- Only allow simple post-clause mutation of the declared loop index (e.g. `i++` or `i--`).
      let postTarget =
            case String.stripSuffix (Pattern "++") postClause of
              Just v -> Just (String.trim v)
              Nothing -> map String.trim (String.stripSuffix (Pattern "--") postClause)
      case postTarget of
        Just v | Set.member v declVars -> Just declVars
        _ -> Nothing
    _ -> Nothing
tryHoistForRange :: Set String -> Set String -> Set String -> Map String String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistForRange rfFns ksFns ks64Fns nativeSlices hdr bodyStmts
  | rawHasRiskyCall hdr = Nothing
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise = do
      hdrVars <- extractForRangeHeaderVars hdr
      let
        info0 = collectLoopInfo bodyStmts
        info = info0 { declared = Set.union hdrVars info0.declared }
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        entries = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.any (\e -> e.key == key) acc) then
                 Array.snoc acc { key, varName: "__st_h_" <> site.slVar }
               else acc)
          []
          sites
      if Array.null entries then
        let
          invNativeVars = Set.filter isInvariantRoot (Map.keys nativeSlices)
          finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) bodyStmts
          masked = eliminateMaskedBounds invNativeVars info finalBody
        in if Array.null masked.guards then Nothing
           else Just [ GoIfElse (rawGo (String.joinWith " && " masked.guards)) [ GoForRange hdr masked.stmts ] [ GoForRange hdr finalBody ] ]
      else
        let
          hoistMap :: Map (Tuple String String) String
          hoistMap = Map.fromFoldable (map (\e -> Tuple e.key e.varName) entries)
          decls = map
            (\e ->
              let Tuple root sliceFn = e.key
              in [ rawGo (e.varName <> " := " <> sliceFn <> "(" <> root <> ")")
                 , rawGo ("_ = " <> e.varName)
                 ])
            entries
          rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
          hoistedVars = Set.fromFoldable (Map.values hoistMap)
          inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
          finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) inPlaceBody
          slowLoop = GoForRange hdr finalBody
          pairs = map _.key entries
          loopStmts = specializeNonEmptyFastLoop rfFns ksFns ks64Fns nativeSlices Nothing info resolveRoot isInvariantRoot pairs hoistMap (GoForRange hdr) rewrittenBody slowLoop
        in
          Just (Array.concat decls <> loopStmts)
rewriteSliceChecks :: (String -> String) -> Map (Tuple String String) String -> GoExpr -> GoExpr
rewriteSliceChecks resolveRoot hoistMap = go
  where
  go = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchSliceCond text of
        Just site ->
          let root = resolveRoot site.arrVar
              key = Tuple root site.sliceFn
          in case Map.lookup key hoistMap of
            Just hVar ->
              let
                newCond = case site.int32ValVar of
                  Nothing -> rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> "))")
                  Just valV -> rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> ")) && int64(int32(" <> valV <> ")) == " <> valV)
                yes' = map (replaceSliceVar site.slVar hVar <<< go) yes
                no' = case site.int32ValVar of
                  Nothing -> map go no
                  Just _ -> map go no <> [ rawGo (hVar <> " = gopurs_runtime.STArrayInt32s(" <> root <> ")") ]
              in GoIfElse newCond yes' no'
            Nothing -> GoIfElse cond (map go yes) (map go no)
        Nothing -> GoIfElse cond (map go yes) (map go no)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoBlock ss -> GoBlock (map go ss)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) ret rt
    other -> other

  replaceSliceVar oldVar newVar = rep
    where
    pat = Pattern oldVar
    repl = Replacement newVar
    rep = case _ of
      GoVar v | v == oldVar -> GoVar newVar
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoAssign lhs rhs -> GoAssign lhs (rep rhs)
      GoIndex e i -> GoIndex (rep e) (rep i)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoReturn e -> GoReturn (rep e)
      other -> other
optimizeLoopRecordUpdates :: String -> Array GoExpr -> Array GoExpr
optimizeLoopRecordUpdates label stmts
  | not (SlabLoops.hasContinue label stmts) = stmts
  | otherwise = foldl (tryInPlaceLoopRecord label) stmts (findLoopRecordHeaders stmts)
findLoopRecordHeaders :: Array GoExpr -> Array { iterVar :: String, loopVar :: String }
findLoopRecordHeaders = Array.mapMaybe matchHeader
  where
  matchHeader = case _ of
    GoRaw { text } -> do
      rest <- String.stripPrefix (Pattern "var ") (String.trim text)
      spIdx <- String.indexOf (Pattern " ") rest
      let iterVar = String.take spIdx rest
      let afterName = String.trim (String.drop (spIdx + 1) rest)
      if not (isSimpleIdent iterVar) || String.stripPrefix (Pattern "struct{") afterName == Nothing then Nothing
      else do
        let eqSuffix = " = " <> iterVar <> "_loop"
        if String.stripSuffix (Pattern eqSuffix) afterName == Nothing then Nothing
        else Just { iterVar, loopVar: iterVar <> "_loop" }
    _ -> Nothing
tryInPlaceLoopRecord :: String -> Array GoExpr -> { iterVar :: String, loopVar :: String } -> Array GoExpr
tryInPlaceLoopRecord label stmts { iterVar, loopVar } =
  let
    isHeaderDecl = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in String.stripPrefix (Pattern ("var " <> iterVar <> " struct{")) t /= Nothing
             && String.stripSuffix (Pattern (" = " <> loopVar)) t /= Nothing
      _ -> false
    isDiscardIter = case _ of
      GoRaw { text } -> String.trim text == ("_ = " <> iterVar)
      _ -> false
    bodyOnly = Array.filter (\s -> not (isHeaderDecl s) && not (isDiscardIter s)) stmts
    checkState = checkLoopRecStmts label iterVar loopVar bodyOnly
  in
    if checkState.ok && checkState.hasRecordUpdate then
      rewriteLoopRecStmts iterVar loopVar bodyOnly
    else stmts
checkLoopRecStmts :: String -> String -> String -> Array GoExpr -> { ok :: Boolean, hasRecordUpdate :: Boolean }
checkLoopRecStmts label iterVar loopVar = goSeq
  where
  goSeq ss = goIdx 0 { ok: true, hasRecordUpdate: false }
    where
    goIdx idx acc
      | not acc.ok = acc
      | otherwise = case Array.index ss idx of
          Nothing -> acc
          Just (GoMutate lhs rhs) | lhs == loopVar ->
            -- Must be followed only by non-conflicting tail mutates before GoContinue label
            -- (any dead statements after GoContinue are unreachable).
            let
              rest = Array.drop (idx + 1) ss
              validTail = case Array.findIndex (\s -> s == GoContinue label) rest of
                Just contIdx ->
                  Array.all (\s -> case s of
                    GoMutate oLhs oRhs -> oLhs /= loopVar && oLhs /= iterVar && not (mentionsVar iterVar oRhs) && not (mentionsVar loopVar oRhs)
                    _ -> false) (Array.take contIdx rest)
                Nothing -> false
              validRhs = case rhs of
                GoVar v | v == iterVar -> Just false
                GoRecordUpdateNative _ (GoVar v) updates | v == iterVar && not (Array.null updates) ->
                  if Array.all (\u -> exprSafeForInPlace iterVar loopVar (snd u)) updates then Just true else Nothing
                _ -> Nothing
            in case validRhs of
              Just isUpd | validTail -> { ok: true, hasRecordUpdate: acc.hasRecordUpdate || isUpd }
              _ -> { ok: false, hasRecordUpdate: false }
          Just stmt ->
            let r = checkStmt stmt
            in goIdx (idx + 1) { ok: acc.ok && r.ok, hasRecordUpdate: acc.hasRecordUpdate || r.hasRecordUpdate }

  checkStmt = case _ of
    GoBlock ss -> goSeq ss
    GoIfElse c y n ->
      if not (exprSafeForInPlace iterVar loopVar c) then { ok: false, hasRecordUpdate: false }
      else
        let ry = goSeq y
            rn = goSeq n
        in { ok: ry.ok && rn.ok, hasRecordUpdate: ry.hasRecordUpdate || rn.hasRecordUpdate }
    GoFor _ ss -> goSeq ss
    GoForRange h ss ->
      if rawMentionsWord iterVar h || rawMentionsWord loopVar h then { ok: false, hasRecordUpdate: false }
      else goSeq ss
    GoMutate lhs rhs ->
      if lhs == iterVar || lhs == loopVar || rawMentionsWord iterVar lhs || rawMentionsWord loopVar lhs
        || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoAssign lhs rhs ->
      if lhs == iterVar || lhs == loopVar || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoReturn e -> { ok: exprSafeForInPlace iterVar loopVar e, hasRecordUpdate: false }
    GoContinue _ -> { ok: true, hasRecordUpdate: false }
    GoRaw { text } -> { ok: not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text), hasRecordUpdate: false }
    other -> { ok: exprSafeForInPlace iterVar loopVar other, hasRecordUpdate: false }
exprSafeForInPlace :: String -> String -> GoExpr -> Boolean
exprSafeForInPlace iterVar loopVar = go
  where
  go = case _ of
    GoVar v -> v /= loopVar
    GoRaw { text } -> not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar iterVar) ss) && not (Array.any (mentionsVar loopVar) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar iterVar) ss) && not (mentionsVar iterVar ret) && not (Array.any (mentionsVar loopVar) ss) && not (mentionsVar loopVar ret)
    GoLetRec _ _ -> false
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall fn args -> go fn && Array.all go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoReturn e -> go e
    GoAssign lhs e -> lhs /= iterVar && lhs /= loopVar && go e
    GoMutate lhs e -> lhs /= iterVar && lhs /= loopVar && not (rawMentionsWord iterVar lhs) && not (rawMentionsWord loopVar lhs) && go e
    GoBlock ss -> Array.all go ss
    GoIfElse c y n -> go c && Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange h ss -> not (rawMentionsWord iterVar h) && not (rawMentionsWord loopVar h) && Array.all go ss
    GoConstructor _ _ _ args -> Array.all go args
    GoConstructorDict _ args -> Array.all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.all go args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e && go i
    GoIIFE k b body -> k /= iterVar && k /= loopVar && go b && go body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
    _ -> true
rewriteLoopRecStmts :: String -> String -> Array GoExpr -> Array GoExpr
rewriteLoopRecStmts iterVar loopVar = Array.concatMap goStmt
  where
  ren = renameGoVar iterVar loopVar
  goStmt = case _ of
    GoMutate lhs (GoVar v) | lhs == loopVar && v == iterVar -> []
    GoMutate lhs (GoRecordUpdateNative _ (GoVar v) updates) | lhs == loopVar && v == iterVar ->
      case updates of
        [ Tuple f e ] -> [ GoMutate (loopVar <> "." <> recordFieldName f) (ren e) ]
        _ ->
          let
            evals = Array.mapWithIndex (\i (Tuple _ e) -> GoAssign ("__ru_" <> show i) (ren e)) updates
            writes = Array.mapWithIndex (\i (Tuple f _) -> GoMutate (loopVar <> "." <> recordFieldName f) (GoVar ("__ru_" <> show i))) updates
          in [ GoBlock (evals <> writes) ]
    GoBlock ss -> [ GoBlock (Array.concatMap goStmt ss) ]
    GoIfElse c y n -> [ GoIfElse (ren c) (Array.concatMap goStmt y) (Array.concatMap goStmt n) ]
    GoFor l ss -> [ GoFor l (Array.concatMap goStmt ss) ]
    GoForRange h ss -> [ GoForRange h (Array.concatMap goStmt ss) ]
    other -> [ ren other ]
renameGoVar :: String -> String -> GoExpr -> GoExpr
renameGoVar oldVar newVar = go
  where
  go = case _ of
    GoVar v | v == oldVar -> GoVar newVar
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor l ss -> GoFor l (map go ss)
    GoForRange h ss -> GoForRange h (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) (go ret) rt
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec bs body -> GoLetRec (map (map go) bs) (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other
optimizeInPlaceRecordSTArray :: (String -> String) -> Set String -> Array GoExpr -> Array GoExpr
optimizeInPlaceRecordSTArray resolveRoot hoistedVars = goBlock
  where
  goBlock stmts = goAt 0 (map recurseStmt stmts)
    where
    recurseStmt = case _ of
      GoBlock ss -> GoBlock (goBlock ss)
      GoIfElse c y n -> GoIfElse c (goBlock y) (goBlock n)
      GoFor l ss -> GoFor l (goBlock ss)
      GoForRange h ss -> GoForRange h (goBlock ss)
      other -> other

    goAt idx ss = case Array.index ss idx of
      Nothing -> ss
      Just _ -> case tryFuseAt idx ss of
        Just ss' -> goAt (idx + 1) ss'
        Nothing -> goAt (idx + 1) ss

    tryFuseAt idx ss = do
      -- Match:
      --   ss[idx]   = var <pkVal> struct{...}
      --   ss[idx+1] = if uint64(<pkIdx>) < uint64(len(<hVar>)) { <pkVal> = <hVar>[<pkIdx>] } else { <slowPeek> }
      --   ss[idx+2] = <recVar> := <pkVal>
      Tuple pkVal structTy <- case Array.index ss idx of
        Just (GoRaw { text }) -> do
          rest <- String.stripPrefix (Pattern "var ") (String.trim text)
          sp <- String.indexOf (Pattern " ") rest
          let v = String.take sp rest
          let ty = String.trim (String.drop (sp + 1) rest)
          if isSimpleIdent v && String.stripPrefix (Pattern "struct{") ty /= Nothing then Just (Tuple v ty) else Nothing
        _ -> Nothing
      { pkIdx, hVar, slowPeek } <- case Array.index ss (idx + 1) of
        Just (GoIfElse (GoRaw { text: cond }) [ GoMutate mLhs (GoRaw { text: mRhs }) ] slowBr)
          | mLhs == pkVal -> do
              Tuple pIdx hV <- matchHoistedBounds cond
              if Set.member hV hoistedVars && String.trim mRhs == (hV <> "[" <> pIdx <> "]") then
                Just { pkIdx: pIdx, hVar: hV, slowPeek: slowBr }
              else Nothing
        _ -> Nothing
      recVar <- case Array.index ss (idx + 2) of
        Just (GoAssign rV (GoVar pV)) | pV == pkVal -> Just rV
        _ -> Nothing
      let afterPeek = Array.drop (idx + 3) ss
      if Array.any (mentionsVar pkVal) afterPeek then Nothing else pure unit
      -- Scan forward for matching poke of `recVar { updates }` into `hVar[poIdx]`
      let pkRoot = resolveRoot pkIdx
      found <- findMatchingPoke hVar pkRoot recVar afterPeek
      let beforePoke = Array.take found.updIdx afterPeek
      let betweenUpdAndIf = Array.slice (found.updIdx + 1) found.ifIdx afterPeek
      let afterPoke = Array.drop (found.ifIdx + 1) afterPeek
      if Array.any (mentionsVar found.poVal) afterPoke then Nothing else pure unit
      -- Verify recVar is only ever accessed via field projections (no bare escapes/closures)
      -- and afterPoke never reads any field mutated by `found.updates`.
      let mutatedFields = Set.fromFoldable (map (recordFieldName <<< fst) found.updates)
      if not (Array.all (onlyFieldReadsOf recVar Set.empty) beforePoke)
        || not (Array.all (\u -> onlyFieldReadsOf recVar Set.empty (snd u)) found.updates)
        || not (Array.all (onlyFieldReadsOf recVar mutatedFields) afterPoke)
      then Nothing
      else
        let
          ptrVar = "__stPtr_" <> pkVal
          fbVar = "__stFb_" <> pkVal
          slowPeek' = map (renameSlowVar pkVal fbVar) slowPeek
          newPeekStmts =
            [ rawGo ("var " <> ptrVar <> " *" <> structTy)
            , GoIfElse (rawGo ("uint64(" <> pkIdx <> ") < uint64(len(" <> hVar <> "))"))
                [ GoMutate ptrVar (rawGo ("&" <> hVar <> "[" <> pkIdx <> "]")) ]
                ([ rawGo ("var " <> fbVar <> " " <> structTy) ] <> slowPeek' <> [ GoMutate ptrVar (rawGo ("&" <> fbVar)) ])
            ]
          renRec = renameGoVar recVar ptrVar
          stripDiscard v = Array.filter (\s -> case s of
            GoRaw { text } -> String.trim text /= ("_ = " <> v)
            _ -> true)
          beforePoke' = map renRec (stripDiscard recVar beforePoke)
          between' = stripDiscard found.poVal betweenUpdAndIf
          afterPoke' = map renRec (stripDiscard recVar afterPoke)
          updPrefix = "__stU_" <> found.poVal <> "_"
          evalTemps = Array.mapWithIndex
            (\i (Tuple _ e) -> GoAssign (updPrefix <> show i) (renRec e))
            found.updates
          fastWrites = Array.mapWithIndex
            (\i (Tuple f _) -> GoMutate (hVar <> "[" <> found.poIdx <> "]." <> recordFieldName f) (GoVar (updPrefix <> show i)))
            found.updates
          slowWrites = Array.mapWithIndex
            (\i (Tuple f _) -> GoMutate (found.poVal <> "." <> recordFieldName f) (GoVar (updPrefix <> show i)))
            found.updates
          newPokeIf = GoIfElse (rawGo ("uint64(" <> found.poIdx <> ") < uint64(len(" <> hVar <> "))"))
            (fastWrites <> [ GoMutate found.poOk (rawGo "true") ])
            (if Array.null found.slowPoke then []
             else [ GoAssign found.poVal (rawGo ("*" <> ptrVar)) ] <> slowWrites <> found.slowPoke)
          prefix = Array.take idx ss
        in Just (prefix <> newPeekStmts <> beforePoke' <> evalTemps <> between' <> [ newPokeIf ] <> afterPoke')

    matchHoistedBounds cond = do
      let t = String.trim cond
      rest <- String.stripPrefix (Pattern "uint64(") t
      mid <- String.indexOf (Pattern ") < uint64(len(") rest
      let idxV = String.take mid rest
      let after = String.drop (mid + 15) rest
      hV <- String.stripSuffix (Pattern "))") after
      if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing

    stmtWritesOrClobbers hVar pkRoot = case _ of
      GoMutate lhs _ -> rawMentionsWord hVar lhs || lhs == pkRoot
      GoIfElse _ y n -> Array.any (stmtWritesOrClobbers hVar pkRoot) y || Array.any (stmtWritesOrClobbers hVar pkRoot) n
      GoBlock ss -> Array.any (stmtWritesOrClobbers hVar pkRoot) ss
      GoFor _ _ -> true
      GoForRange _ _ -> true
      GoRaw { text } -> rawMentionsWord hVar text || rawHasRiskyCall text
      other -> exprHasWriteCall other

    exprHasWriteCall = case _ of
      GoCall fn args -> isWriteCallee fn || Array.any exprHasWriteCall args
      GoAssign _ e -> exprHasWriteCall e
      GoMutate _ e -> exprHasWriteCall e
      GoReturn e -> exprHasWriteCall e
      GoBinOp _ l r -> exprHasWriteCall l || exprHasWriteCall r
      GoRecordUpdateNative _ o ps -> exprHasWriteCall o || Array.any (exprHasWriteCall <<< snd) ps
      _ -> false

    isWriteCallee = case _ of
      GoSelector (GoVar "gopurs_runtime") m -> String.contains (Pattern "STArrayPoke") m
      GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> String.contains (Pattern "STArrayPoke") m
      GoRef (SymbolReference sym) ->
        String.stripPrefix (Pattern "Exec_") sym.name /= Nothing
          || String.stripPrefix (Pattern "Call_") sym.name /= Nothing
      _ -> false

    findMatchingPoke hVar pkRoot recVar afterPeek = goScan 0
      where
      goScan i = case Array.index afterPeek i of
        Nothing -> Nothing
        Just (GoAssign poVal (GoRecordUpdateNative _ (GoVar rV) updates))
          | rV == recVar && not (Array.null updates) ->
              -- Look up to 6 statements ahead for the hoisted poke `if`
              findPokeIf (i + 1) (min (Array.length afterPeek) (i + 7)) poVal updates
          where
          findPokeIf k limit poV upds
            | k >= limit = Nothing
            | otherwise = case Array.index afterPeek k of
                Just (GoIfElse (GoRaw { text: cond }) [ GoMutate sLhs (GoVar sRhs), GoMutate poOk (GoRaw { text: "true" }) ] slowPoke)
                  | sRhs == poV ->
                      case matchHoistedBounds cond of
                        Just (Tuple poIdx hV)
                          | hV == hVar
                          , resolveRoot poIdx == pkRoot
                          , String.trim sLhs == (hV <> "[" <> poIdx <> "]") ->
                              Just { updIdx: i, ifIdx: k, poVal: poV, poIdx, poOk, updates: upds, slowPoke }
                        _ -> Nothing
                Just (GoRaw { text }) | String.trim text == ("_ = " <> poV) || String.stripPrefix (Pattern "var ") (String.trim text) /= Nothing || String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing ->
                  findPokeIf (k + 1) limit poV upds
                Just (GoAssign _ rhs) | not (mentionsVar recVar rhs) && not (mentionsVar poV rhs) ->
                  findPokeIf (k + 1) limit poV upds
                _ -> Nothing
        Just s ->
          if stmtWritesOrClobbers hVar pkRoot s then Nothing
          else goScan (i + 1)

    onlyFieldReadsOf recVar forbiddenFields = go
      where
      go = case _ of
        GoVar v -> v /= recVar
        GoStructAccess (GoVar v) f | v == recVar -> not (Set.member f forbiddenFields)
        GoRecordFieldAccess (GoVar v) f | v == recVar -> not (Set.member (recordFieldName f) forbiddenFields)
        GoRaw { text } -> String.trim text == ("_ = " <> recVar) || not (rawMentionsWord recVar text)
        GoFuncBlock _ ss _ -> not (Array.any (mentionsVar recVar) ss)
        GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar recVar) ss) && not (mentionsVar recVar ret)
        GoLetRec _ _ -> false
        GoBlock ss -> Array.all go ss
        GoIfElse c y n -> go c && Array.all go y && Array.all go n
        GoFor _ ss -> Array.all go ss
        GoForRange h ss -> not (rawMentionsWord recVar h) && Array.all go ss
        GoReturn e -> go e
        GoAssign _ e -> go e
        GoMutate lhs e -> not (rawMentionsWord recVar lhs) && go e
        GoCall fn args -> go fn && Array.all go args
        GoTypeApply f _ -> go f
        GoSelector e _ -> go e
        GoConstructor _ _ _ args -> Array.all go args
        GoConstructorDict _ args -> Array.all go args
        GoConstructorAccess e _ _ _ _ -> go e
        GoBoxStructPointer _ e -> go e
        GoBoxIntArray e -> go e
        GoUnboxIntArray e -> go e
        GoFreshFilterArray e -> go e
        GoStructValue _ _ args -> Array.all go args
        GoRecordDict _ ps -> Array.all (go <<< snd) ps
        GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
        GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
        GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
        GoRecordAccess e _ -> go e
        GoStructAccess e _ -> go e
        GoRecordFieldAccess e _ -> go e
        GoRecordAccessStatic e _ _ -> go e
        GoBinOp _ l r -> go l && go r
        GoPrefixOp _ e -> go e
        GoTypeAssertion e _ -> go e
        GoIndex e i -> go e && go i
        GoIIFE _ b body -> go b && go body
        GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
        _ -> true

    renameSlowVar oldV newV = rep
      where
      rep = case _ of
        GoVar v | v == oldV -> GoVar newV
        GoMutate lhs rhs -> GoMutate (if lhs == oldV then newV else lhs) (rep rhs)
        GoAssign lhs rhs -> GoAssign lhs (rep rhs)
        GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
        GoBlock ss -> GoBlock (map rep ss)
        GoCall fn args -> GoCall (rep fn) (map rep args)
        GoRaw r -> GoRaw (r { text = String.replaceAll (Pattern oldV) (Replacement newV) r.text })
        other -> other
specializeNonEmptyFastLoop
  :: Set String
  -> Set String
  -> Set String
  -> Map String String
  -> Maybe String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array (Tuple String String)
  -> Map (Tuple String String) String
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> GoExpr
  -> Array GoExpr
specializeNonEmptyFastLoop rfFns ksFns ks64Fns nativeSlices mbForLabel info resolveRoot isInvariantRoot pairs hoistMap wrapLoop rewrittenBody slowLoop =
  let
    uniqueRoots = Set.size (Set.fromFoldable (map fst pairs)) == Array.length pairs
    hoistedVarList = Array.mapMaybe (\pair -> Map.lookup pair hoistMap) pairs
    hoistedVars = Set.fromFoldable hoistedVarList
    hoistedKinds = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple _ sliceFn) -> map (\hVar -> Tuple hVar sliceFn) (Map.lookup pair hoistMap)) pairs)
    int32HoistedVars = Set.fromFoldable
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInt32s" then Just h else Nothing)
        (Map.toUnfoldable hoistedKinds :: Array (Tuple String String)))
    rootToVar = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple root _) -> map (Tuple root) (Map.lookup pair hoistMap)) pairs)
  in
    if not uniqueRoots || Array.null hoistedVarList then [ slowLoop ]
    else
      let
        int32Proven = analyzeFastInt32Pokes int32HoistedVars info resolveRoot isInvariantRoot rewrittenBody
        stripped = stripSlowFallbacks resolveRoot rootToVar hoistedVars int32Proven false rewrittenBody
        int32Pairs = Array.filter (\(Tuple _ fn) -> fn == "gopurs_runtime.STArrayInt32s") pairs
        allPairsInt32 = Array.length int32Pairs == Array.length pairs
        buildFastBranch suffixStart varList kindsToUse varsToUse strippedStmts pokeCheckVars extraPreLoop fallbackStmts =
          let
            inPlaceFast = optimizeInPlaceRecordSTArray resolveRoot varsToUse strippedStmts
            fastFinalBody0 = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) inPlaceFast
            counted = case mbForLabel of
              Just lbl -> optimizeCountedFastLoop lbl info resolveRoot isInvariantRoot kindsToUse varsToUse fastFinalBody0
              Nothing -> { beforeGuard: [], extraGuards: [], preLoopStmts: [], optBody: fastFinalBody0 }
            masked = eliminateMaskedBounds varsToUse info counted.optBody
            fastLoop0 = wrapLoop masked.stmts
            definedLabels = collectDefinedLabels fastLoop0
            suffix = pickFreshLabelSuffix definedLabels suffixStart
          in
            case renameDefinedLabels definedLabels suffix fastLoop0 of
              Nothing -> fallbackStmts
              Just fastLoop ->
                let
                  baseGuards = map (\h -> "len(" <> h <> ") > 0") varList
                  pokeGuards = map (\v -> "int64(int32(" <> v <> ")) == " <> v)
                    (Set.toUnfoldable pokeCheckVars :: Array String)
                  guardCond = rawGo (String.joinWith " && " (baseGuards <> pokeGuards <> counted.extraGuards <> masked.guards))
                in
                  counted.beforeGuard <> [ GoIfElse guardCond (extraPreLoop <> counted.preLoopStmts <> [ fastLoop ]) fallbackStmts ]
        tryReadOnlyInt64Branch suffixStart fallback =
          if Set.isEmpty int32HoistedVars then Nothing
          else
            let
              stripped64 = stripSlowFallbacks resolveRoot rootToVar hoistedVars Map.empty true rewrittenBody
              stable64 = bodyIsKindStable false ksFns stripped64.stmts
                || (allPairsInt32 && bodyIsKindStable true ks64Fns stripped64.stmts)
            in
              if stripped64.count == 0 || not stable64 then Nothing
              else
                let
                  renameMap = Map.fromFoldable $ Array.mapMaybe
                    (\pair -> map (\h -> Tuple h (h <> "_i64")) (Map.lookup pair hoistMap))
                    int32Pairs
                  roDecls64 = Array.concatMap
                    (\pair@(Tuple root _) -> case Map.lookup pair hoistMap of
                      Just h ->
                        let h64 = h <> "_i64"
                        in [ rawGo (h64 <> " := gopurs_runtime.STArrayInts(" <> root <> ")"), rawGo ("_ = " <> h64) ]
                      Nothing -> [])
                    int32Pairs
                  varList64 = map (\h -> fromMaybe h (Map.lookup h renameMap)) hoistedVarList
                  kinds64 = Map.fromFoldable
                    (Array.mapMaybe
                      (\pair@(Tuple _ sliceFn) ->
                        map (\h ->
                          if sliceFn == "gopurs_runtime.STArrayInt32s" then Tuple (h <> "_i64") "gopurs_runtime.STArrayInts"
                          else Tuple h sliceFn)
                          (Map.lookup pair hoistMap))
                      pairs)
                  vars64 = Set.fromFoldable varList64
                  stmts64 = map (rewriteInt32ToInt64Slice renameMap) stripped64.stmts
                in
                  Just (roDecls64 <> buildFastBranch suffixStart varList64 kinds64 vars64 stmts64 Set.empty [] fallback)
      in
        if stripped.count > 0 && bodyIsKindStable false ksFns stripped.stmts then
          let fallbackStmts = fromMaybe [ slowLoop ] (tryReadOnlyInt64Branch 1 [ slowLoop ])
          in buildFastBranch 0 hoistedVarList hoistedKinds hoistedVars stripped.stmts stripped.int32Checks [] fallbackStmts
        else if not (Set.isEmpty int32HoistedVars) then
          let
            int32Roots = Set.fromFoldable (map fst int32Pairs)
            stripped64 = stripSlowFallbacks resolveRoot rootToVar hoistedVars Map.empty true rewrittenBody
            canPromote = stripped64.count > 0
              && bodyIsKindStable false ksFns stripped64.stmts
              && not (int32ArraysPassedToCalls resolveRoot int32Roots stripped64.stmts)
          in
            if canPromote then
              let
                renameMap = Map.fromFoldable $ Array.mapMaybe
                  (\pair -> map (\h -> Tuple h (h <> "_i64")) (Map.lookup pair hoistMap))
                  int32Pairs
                promoteDecls = Array.concatMap
                  (\pair@(Tuple root _) -> case Map.lookup pair hoistMap of
                    Just h ->
                      let h64 = h <> "_i64"
                      in [ rawGo (h64 <> " := gopurs_runtime.STArrayEnsureInt64s(" <> root <> ")"), rawGo ("_ = " <> h64) ]
                    Nothing -> [])
                  int32Pairs
                promotedStmts = map (rewriteInt32ToInt64Slice renameMap) stripped64.stmts
                promotedVars = Set.fromFoldable (map (\h -> fromMaybe h (Map.lookup h renameMap)) hoistedVarList)
                inPlaceFast = optimizeInPlaceRecordSTArray resolveRoot promotedVars promotedStmts
                fastFinalBody0 = Array.concatMap (rewriteStmtInBlock rfFns ksFns ks64Fns nativeSlices) inPlaceFast
                masked = eliminateMaskedBounds promotedVars info fastFinalBody0
                fastLoop0 = wrapLoop masked.stmts
                definedLabels = collectDefinedLabels fastLoop0
                suffix = pickFreshLabelSuffix definedLabels 0
                h64ToRoot = Array.mapMaybe
                  (\pair@(Tuple root _) -> map (\h -> Tuple (h <> "_i64") root) (Map.lookup pair hoistMap))
                  int32Pairs
                rewriteGuardToPre g =
                  foldl
                    (\acc (Tuple h64 root) ->
                      String.replaceAll (Pattern ("len(" <> h64 <> ")"))
                        (Replacement ("gopurs_runtime.STArrayIntLen(" <> root <> ")"))
                        acc)
                    g
                    h64ToRoot
              in
                case renameDefinedLabels definedLabels suffix fastLoop0 of
                  Nothing -> [ slowLoop ]
                  Just fastLoop ->
                    let
                      baseGuards = Array.mapMaybe
                        (\pair@(Tuple root fn) -> map (\h ->
                          if fn == "gopurs_runtime.STArrayInt32s" then
                            "gopurs_runtime.STArrayIntLen(" <> root <> ") > 0"
                          else
                            "len(" <> h <> ") > 0") (Map.lookup pair hoistMap))
                        pairs
                      maskedGuards = map rewriteGuardToPre masked.guards
                      guardCond = rawGo (String.joinWith " && " (baseGuards <> maskedGuards))
                    in
                      [ GoIfElse guardCond (promoteDecls <> [ fastLoop ]) [ slowLoop ] ]
            else
              fromMaybe [ slowLoop ] (tryReadOnlyInt64Branch 0 [ slowLoop ])
        else [ slowLoop ]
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
      | Just s <- parseNonNegIntLit sExpr, s < 31 ->
          map (\m -> shiftRightNonNeg m s) (evalBound env e)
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
      GoBlock ss -> GoBlock (map rw ss)
      GoFor lbl ss -> GoFor lbl (map rw ss)
      GoForRange hdr ss -> GoForRange hdr (map rw ss)
      GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
      GoAssign k e -> GoAssign k (rw e)
      GoMutate k e -> GoMutate k (rw e)
      GoReturn e -> GoReturn (rw e)
      GoCall fn args -> GoCall (rw fn) (map rw args)
      GoTypeApply fn tys -> GoTypeApply (rw fn) tys
      GoSelector o f -> GoSelector (rw o) f
      GoStructAccess o f -> GoStructAccess (rw o) f
      GoRecordAccess o f -> GoRecordAccess (rw o) f
      GoRecordFieldAccess o f -> GoRecordFieldAccess (rw o) f
      GoConstructorAccess o sym tys i b -> GoConstructorAccess (rw o) sym tys i b
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rw args)
      GoConstructorDict tag args -> GoConstructorDict tag (map rw args)
      GoBoxStructPointer h e -> GoBoxStructPointer h (rw e)
      GoStructValue n tys args -> GoStructValue n tys (map rw args)
      GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (rw e)) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rw o) (map (\(Tuple k e) -> Tuple k (rw e)) ps)
      GoBinOp op l r -> GoBinOp op (rw l) (rw r)
      GoPrefixOp op e -> GoPrefixOp op (rw e)
      GoIndex e i -> GoIndex (rw e) (rw i)
      GoFuncBlock ps ss rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncBlock ps ss rt
        else GoFuncBlock ps (map rw ss) rt
      GoFuncLit ps ss ret rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncLit ps ss ret rt
        else GoFuncLit ps (map rw ss) (rw ret) rt
      other -> other
stripSlowFallbacks
  :: (String -> String)
  -> Map String String
  -> Set String
  -> Map String (Set String)
  -> Boolean
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int, int32Checks :: Set String }
stripSlowFallbacks resolveRoot rootToVar hoistedVars int32Proven promoteAllInt32 = goArray
  where
  arrMatchesHoisted arrV hVar =
    Set.member hVar hoistedVars && Map.lookup (resolveRoot arrV) rootToVar == Just hVar

  goArray ss = foldl
    (\acc s ->
      let r = goExpr s
      in { stmts: Array.snoc acc.stmts r.expr, count: acc.count + r.count, int32Checks: Set.union acc.int32Checks r.int32Checks })
    { stmts: [], count: 0, int32Checks: Set.empty }
    ss

  goExpr = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchHoistedInt32BoundsTop text of
        Just { idxV, hV, valV } | Set.member hV hoistedVars ->
          let
            mbChecks = if promoteAllInt32 then Just Set.empty else Map.lookup valV int32Proven
            mbSlowPoke = case no of
              [ GoMutate _ slowCall, GoRaw _ ] -> Just slowCall
              [ innerIf, GoRaw _ ] -> case unwrapInt64Else [ innerIf ] of
                [ GoMutate _ slowCall ] -> Just slowCall
                _ -> Nothing
              _ -> Nothing
          in case mbSlowPoke, mbChecks of
            Just slowCall, Just reqChecks ->
              case slowPokeArrVar slowCall of
                Just arrV | arrMatchesHoisted arrV hV ->
                  let
                    ry = goArray yes
                    cleanCond = rawGo ("uint64(" <> idxV <> ") < uint64(len(" <> hV <> "))")
                  in { expr: GoIfElse cleanCond ry.stmts [], count: ry.count + 1, int32Checks: Set.union reqChecks ry.int32Checks }
                _ ->
                  let ry = goArray yes
                      rn = goArray no
                  in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
            _, _ ->
              let ry = goArray yes
                  rn = goArray no
              in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
        _ ->
          case matchHoistedBoundsTop text of
            Just (Tuple _ hVar) | Set.member hVar hoistedVars ->
              case unwrapInt64Else no of
                -- Inline Poke or Inline Peek Maybe: `else { ok/res = STArray*Slow(arr, ...) }`
                [ GoMutate _ slowCall ] ->
                  let
                    mbArr = case slowPokeArrVar slowCall of
                      Just a -> Just a
                      Nothing -> slowPeekMaybeArrVar slowCall
                  in case mbArr of
                    Just arrV | arrMatchesHoisted arrV hVar ->
                      let ry = goArray yes
                      in { expr: GoIfElse cond ry.stmts [], count: ry.count + 1, int32Checks: ry.int32Checks }
                    _ ->
                      let ry = goArray yes
                          rn = goArray no
                      in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
                -- Inline Peek Default: `else { slow := STArrayPeek*MaybeSlow(...); if slow.V1 { v = slow.V0 } else { defStmts } }`
                [ GoAssign slowVar slowCall
                , GoIfElse (GoSelector (GoVar slowVar1) "V1")
                    [ GoMutate _ (GoSelector (GoVar slowVar2) "V0") ]
                    defStmts
                ] | slowVar == slowVar1 && slowVar == slowVar2 ->
                  case slowPeekMaybeArrVar slowCall of
                    Just arrV | arrMatchesHoisted arrV hVar ->
                      let ry = goArray yes
                          rd = goArray defStmts
                      in { expr: GoIfElse cond ry.stmts rd.stmts, count: ry.count + rd.count + 1, int32Checks: Set.union ry.int32Checks rd.int32Checks }
                    _ ->
                      let ry = goArray yes
                          rn = goArray no
                      in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
                _ ->
                  let ry = goArray yes
                      rn = goArray no
                  in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
            _ ->
              let ry = goArray yes
                  rn = goArray no
              in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count, int32Checks: Set.union ry.int32Checks rn.int32Checks }
    GoIfElse c y n ->
      let rc = goExpr c
          ry = goArray y
          rn = goArray n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, count: rc.count + ry.count + rn.count, int32Checks: Set.union rc.int32Checks (Set.union ry.int32Checks rn.int32Checks) }
    GoBlock ss ->
      let rs = goArray ss
      in { expr: GoBlock rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
    GoFor lbl ss ->
      let rs = goArray ss
      in { expr: GoFor lbl rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
    GoForRange hdr ss ->
      let rs = goArray ss
      in { expr: GoForRange hdr rs.stmts, count: rs.count, int32Checks: rs.int32Checks }
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ] ->
      case Map.lookup (resolveRoot arrV) rootToVar of
        Just hVar ->
          { expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar hVar ] ], count: 1, int32Checks: Set.empty }
        Nothing ->
          { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ], count: 0, int32Checks: Set.empty }
    GoCall fn args ->
      let rf = goExpr fn
          ra = goArray args
      in { expr: GoCall rf.expr ra.stmts, count: rf.count + ra.count, int32Checks: Set.union rf.int32Checks ra.int32Checks }
    GoAssign k e ->
      let re = goExpr e
      in { expr: GoAssign k re.expr, count: re.count, int32Checks: re.int32Checks }
    GoMutate k e ->
      let re = goExpr e
      in { expr: GoMutate k re.expr, count: re.count, int32Checks: re.int32Checks }
    GoReturn e ->
      let re = goExpr e
      in { expr: GoReturn re.expr, count: re.count, int32Checks: re.int32Checks }
    GoBinOp op l r ->
      let rl = goExpr l
          rr = goExpr r
      in { expr: GoBinOp op rl.expr rr.expr, count: rl.count + rr.count, int32Checks: Set.union rl.int32Checks rr.int32Checks }
    GoPrefixOp op e ->
      let re = goExpr e
      in { expr: GoPrefixOp op re.expr, count: re.count, int32Checks: re.int32Checks }
    GoIndex e i ->
      let re = goExpr e
          ri = goExpr i
      in { expr: GoIndex re.expr ri.expr, count: re.count + ri.count, int32Checks: Set.union re.int32Checks ri.int32Checks }
    GoSelector e f ->
      let re = goExpr e
      in { expr: GoSelector re.expr f, count: re.count, int32Checks: re.int32Checks }
    GoTypeAssertion e ty ->
      let re = goExpr e
      in { expr: GoTypeAssertion re.expr ty, count: re.count, int32Checks: re.int32Checks }
    GoRecordDict ty ps ->
      let
        step acc (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count, int32Checks: Set.union acc.int32Checks rv.int32Checks }
        r = foldl step { ps: [], count: 0, int32Checks: Set.empty } ps
      in { expr: GoRecordDict ty r.ps, count: r.count, int32Checks: r.int32Checks }
    GoRecordUpdateNative ty o ps ->
      let
        ro = goExpr o
        step acc (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count, int32Checks: Set.union acc.int32Checks rv.int32Checks }
        r = foldl step { ps: [], count: ro.count, int32Checks: ro.int32Checks } ps
      in { expr: GoRecordUpdateNative ty ro.expr r.ps, count: r.count, int32Checks: r.int32Checks }
    GoFuncBlock ps ss rt ->
      let rs = goArray ss
      in { expr: GoFuncBlock ps rs.stmts rt, count: rs.count, int32Checks: rs.int32Checks }
    GoFuncLit ps ss ret rt ->
      let rs = goArray ss
          rr = goExpr ret
      in { expr: GoFuncLit ps rs.stmts rr.expr rt, count: rs.count + rr.count, int32Checks: Set.union rs.int32Checks rr.int32Checks }
    GoStructValue n tys args ->
      let ra = goArray args
      in { expr: GoStructValue n tys ra.stmts, count: ra.count, int32Checks: ra.int32Checks }
    GoConstructor t s tys args ->
      let ra = goArray args
      in { expr: GoConstructor t s tys ra.stmts, count: ra.count, int32Checks: ra.int32Checks }
    other -> { expr: other, count: 0, int32Checks: Set.empty }

-- Ensure no remaining operation in the stripped body can call `promoteToVals`
-- or mutate/resize any STArray's backing representation.
bodyIsKindStable :: Boolean -> Set String -> Array GoExpr -> Boolean
bodyIsKindStable allowIntPoke ksFns = Array.all go
  where
  go = case _ of
    GoBlock ss -> Array.all go ss
    GoIfElse c y n -> go c && Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange h ss -> not (rawHasKindRisk h) && Array.all go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall callee args -> isKindStableCallee callee && Array.all go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoConstructor _ _ _ args -> Array.all go args
    GoConstructorDict _ args -> Array.all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.all go args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e && go i
    GoIIFE _ b body -> go b && go body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
    GoFuncBlock _ ss _ -> Array.all go ss
    GoFuncLit _ ss ret _ -> Array.all go ss && go ret
    GoLetRec _ _ -> false
    GoRaw { text } -> not (rawHasKindRisk text)
    _ -> true

  rawHasKindRisk text =
    rawHasRiskyCall text
      || (String.contains (Pattern "STArrayPoke") text
            && not (allowIntPoke && isOnlyIntPokeSlowRaw text))

  isOnlyIntPokeSlowRaw text =
    String.contains (Pattern "STArrayPokeIntSlow") text
      && not (String.contains (Pattern "STArrayPokeFloat") text)
      && not (String.contains (Pattern "STArrayPokeBool") text)
      && not (String.contains (Pattern "STArrayPokeValue") text)
      && not (String.contains (Pattern "STArrayPokeTyped") text)
      && not (String.contains (Pattern "STArrayPoke(") text)

  isKindStableRuntime m =
    Set.member m resizeFreeRuntimeMethods
      && (not (String.contains (Pattern "STArrayPoke") m)
            || (allowIntPoke && m == "STArrayPokeIntSlow"))

  isKindStableCallee = case _ of
    GoVar v -> Set.member v resizeFreeBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> isKindStableRuntime m
    GoSelector (GoVar "math") _ -> true
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> isKindStableRuntime m
    GoRef (SymbolReference sym) ->
      Set.member sym.name ksFns
        || String.stripPrefix (Pattern "Get_") sym.name /= Nothing
        || String.stripPrefix (Pattern "UnboxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_min") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_max") sym.name /= Nothing
    _ -> false
pickFreshLabelSuffix :: Set String -> Int -> String
pickFreshLabelSuffix labels k =
  let suf = "_f" <> show k
      collision = Array.any (\l -> String.stripSuffix (Pattern suf) l /= Nothing) (Set.toUnfoldable labels)
  in if collision then pickFreshLabelSuffix labels (k + 1) else suf
renameDefinedLabels :: Set String -> String -> GoExpr -> Maybe GoExpr
renameDefinedLabels definedLabels suffix =
  if Set.isEmpty definedLabels then Just else go
  where
  labelList :: Array String
  labelList = Set.toUnfoldable definedLabels

  ren l = if Set.member l definedLabels then l <> suffix else l

  rewriteRawText text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ": ;")
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ":")
        _ -> case String.stripPrefix (Pattern "goto ") t of
          Just lbl | Set.member lbl definedLabels -> Just ("goto " <> lbl <> suffix)
          _ -> case String.stripPrefix (Pattern "continue ") t of
            Just lbl | Set.member lbl definedLabels -> Just ("continue " <> lbl <> suffix)
            _ -> case String.stripPrefix (Pattern "break ") t of
              Just lbl | Set.member lbl definedLabels -> Just ("break " <> lbl <> suffix)
              _ ->
                if Array.any (\l -> rawMentionsWord l text) labelList then Nothing
                else Just text

  go = case _ of
    GoFor lbl ss -> map (GoFor (ren lbl)) (traverse go ss)
    GoForRange hdr ss ->
      if Array.any (\l -> rawMentionsWord l hdr) labelList then Nothing
      else map (GoForRange hdr) (traverse go ss)
    GoContinue lbl -> Just (GoContinue (ren lbl))
    GoBlock ss -> map GoBlock (traverse go ss)
    GoIfElse c y n -> do
      c' <- go c
      y' <- traverse go y
      n' <- traverse go n
      pure (GoIfElse c' y' n')
    GoRaw r -> map (\t -> GoRaw (r { text = t })) (rewriteRawText r.text)
    GoFuncBlock ps ss rt -> Just (GoFuncBlock ps ss rt)
    GoFuncLit ps ss ret rt -> Just (GoFuncLit ps ss ret rt)
    GoReturn e -> map GoReturn (go e)
    GoAssign k e -> map (GoAssign k) (go e)
    GoMutate k e -> map (GoMutate k) (go e)
    GoCall fn args -> do
      fn' <- go fn
      args' <- traverse go args
      pure (GoCall fn' args')
    other -> Just other

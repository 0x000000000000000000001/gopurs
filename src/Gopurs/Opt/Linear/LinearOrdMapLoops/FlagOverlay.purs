module Gopurs.Opt.Linear.LinearOrdMapLoops.FlagOverlay
  ( tryFlagOverlayLowering
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Opt.Linear.LinearOrdMapLoops.Analysis (Carriers, MutOp(..), allTrackedOf, isLinExpr, isMutOpExpr, matchLookupIife, matchMutOp, matchReadOp, mentionsTracked)
import Gopurs.Ast.Walk (containsIdent)

type ActiveFlagGuard =
  { luVar :: String
  , keyExpr :: GoExpr
  , keyVar :: String
  , flagIdx :: Int
  , payloadIdx :: Int
  , payloadAliases :: Set String
  }
type FlagVars =
  { baseVar :: String
  , denseVar :: String
  , denseBaseVar :: String
  , bitsVar :: String
  , overVar :: String
  }
tryFlagOverlayLowering :: String -> String -> Carriers -> Array GoExpr -> Maybe { decls :: Array GoExpr, stmts :: Array GoExpr }
tryFlagOverlayLowering paramName loopVar c stmts =
  let
    fv =
      { baseVar: "__flagBase_" <> paramName
      , denseVar: "__flagDense_" <> paramName
      , denseBaseVar: "__flagDenseBase_" <> paramName
      , bitsVar: "__flagBits_" <> paramName
      , overVar: "__flagOver_" <> paramName
      }
  in
    case rewriteFlagStmts fv c true Nothing 0 stmts of
      Just res | res.mutCount > 0 ->
        Just
          { decls:
              [ GoAssign fv.baseVar (GoVar loopVar)
              , GoMutate "_" (GoVar fv.baseVar)
              , rawGo (fv.denseVar <> ", " <> fv.denseBaseVar <> " := gopurs_runtime.OrdMapDenseSlice(" <> fv.baseVar <> ")")
              , GoMutate "_" (GoVar fv.denseVar)
              , GoMutate "_" (GoVar fv.denseBaseVar)
              , rawGo ("var " <> fv.bitsVar <> " [32]uint64")
              , GoMutate "_" (GoVar fv.bitsVar)
              , rawGo ("var " <> fv.overVar <> " map[int64]struct{}")
              , GoMutate "_" (GoVar fv.overVar)
              ]
          , stmts: res.stmts
          }
      _ -> Nothing
type FlagRewriteResult =
  { stmts :: Array GoExpr
  , nextId :: Int
  , mutCount :: Int
  }
rewriteFlagStmts
  :: FlagVars
  -> Carriers
  -> Boolean
  -> Maybe ActiveFlagGuard
  -> Int
  -> Array GoExpr
  -> Maybe FlagRewriteResult
rewriteFlagStmts fv c isOuter = go 0 [] 0
  where
  go idx acc mutCount mbGuard nid arr
    | idx >= Array.length arr =
        Just { stmts: acc, nextId: nid, mutCount }
    | otherwise = case Array.index arr idx of
        Nothing -> Just { stmts: acc, nextId: nid, mutCount }
        Just stmt -> case stmt of
          -- Case 1: guarded `luVar := lookup(keyExpr, map)` followed by `if luVar.V1 && !flag(luVar.V0)`
          GoAssign luVar rhs | Just { args: [ keyExpr ] } <- matchLookupIife c rhs -> do
            if not (isPureKeyExpr keyExpr) || exprHasMapOp c keyExpr then Nothing else pure unit
            let bridged = collectBridgeStmts luVar (idx + 1) arr
            guardIf <- extractGuardedIf bridged.nextIdx arr
            let tailStmts = Array.drop guardIf.afterIdx arr
            if stmtsMentionIdent luVar tailStmts || stmtsMentionIdent luVar guardIf.elseStmts then
              Nothing
            else pure unit
            matched <- matchFlagGuardShape luVar guardIf.cond guardIf.thenStmts (Array.null guardIf.elseStmts)
            let keyVars = exprVarSet keyExpr
            if stmtsMutateAnyOf keyVars matched.innerThen then Nothing else pure unit
            let
              keyVar = "__flagK_" <> show nid
              skipVar = "__flagSkip_" <> show nid
              nid1 = nid + 1
              childGuard = Just
                { luVar
                , keyExpr
                , keyVar
                , flagIdx: matched.flagIdx
                , payloadIdx: matched.payloadIdx
                , payloadAliases: matched.initialPayloadAliases
                }
            innerRes <- rewriteFlagStmts fv c isOuter childGuard nid1 matched.innerThen
            elseRes <- rewriteFlagStmts fv c isOuter mbGuard innerRes.nextId guardIf.elseStmts
            let
              rebuiltThen = matched.rebuildThen innerRes.stmts
              rebuiltIf = wrapGuardedIf guardIf rebuiltThen elseRes.stmts
              varBridge = Array.filter isVarDeclStmt bridged.stmts
              otherBridge = Array.filter (not <<< isVarDeclStmt) bridged.stmts
              fusedStmts =
                if Array.null elseRes.stmts then
                  varBridge <> emitFlagGuardedLookup fv keyVar skipVar keyExpr luVar (otherBridge <> rebuiltIf)
                else
                  emitFlagLookup fv keyVar skipVar keyExpr luVar <> bridged.stmts <> rebuiltIf
            go guardIf.afterIdx (acc <> fusedStmts) (mutCount + innerRes.mutCount + elseRes.mutCount) mbGuard elseRes.nextId arr

          -- Case 2: monotone flag-flip mutation `dst = OrdMapInsertInt(k, Tuple(true, payload), m)`
          GoMutate dst rhs | Just (MutInsert insK insV _) <- matchMutOp c rhs -> do
            g <- mbGuard
            if insK == g.keyExpr && isMonotoneFlagTrueTuple g.luVar g.flagIdx g.payloadIdx g.payloadAliases insV then
              let markStmts = emitFlagMark fv.bitsVar fv.overVar g.keyVar <> [ GoMutate dst (rawGo "gopurs_runtime.Value{}") ]
              in go (idx + 1) (acc <> markStmts) (mutCount + 1) mbGuard nid arr
            else Nothing

          GoAssign dst rhs | Just (MutInsert insK insV _) <- matchMutOp c rhs -> do
            g <- mbGuard
            if insK == g.keyExpr && isMonotoneFlagTrueTuple g.luVar g.flagIdx g.payloadIdx g.payloadAliases insV then
              let
                markStmts = emitFlagMark fv.bitsVar fv.overVar g.keyVar
                  <> [ GoAssign dst (rawGo "gopurs_runtime.Value{}"), GoMutate "_" (GoVar dst) ]
              in go (idx + 1) (acc <> markStmts) (mutCount + 1) mbGuard nid arr
            else Nothing

          -- Case 3: structural recursion & fail-closed rejection of any other map op or return escape
          GoBlock inner -> do
            r <- rewriteFlagStmts fv c isOuter mbGuard nid inner
            go (idx + 1) (Array.snoc acc (GoBlock r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoIfElse cond yes no -> do
            if exprHasMapOp c cond then Nothing else pure unit
            ry <- rewriteFlagStmts fv c isOuter mbGuard nid yes
            rn <- rewriteFlagStmts fv c isOuter mbGuard ry.nextId no
            go (idx + 1) (Array.snoc acc (GoIfElse cond ry.stmts rn.stmts)) (mutCount + ry.mutCount + rn.mutCount) mbGuard rn.nextId arr

          GoForRange hdr inner -> do
            r <- rewriteFlagStmts fv c false Nothing nid inner
            go (idx + 1) (Array.snoc acc (GoForRange hdr r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoFor lbl inner -> do
            r <- rewriteFlagStmts fv c false Nothing nid inner
            go (idx + 1) (Array.snoc acc (GoFor lbl r.stmts)) (mutCount + r.mutCount) mbGuard r.nextId arr

          GoReturn e ->
            if isOuter && (isLinExpr c e || mentionsTracked (allTrackedOf c) e) then Nothing
            else if exprHasMapOp c e then Nothing
            else go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard nid arr

          GoAssign dst rhs -> do
            if isMutOpExpr c rhs then Nothing else pure unit
            case rhs of
              GoCall (GoFuncBlock [] inner retTy) [] -> do
                r <- rewriteFlagStmts fv c false mbGuard nid inner
                let mbGuard' = updatePayloadAliasesAssign dst rhs mbGuard
                go (idx + 1) (Array.snoc acc (GoAssign dst (GoCall (GoFuncBlock [] r.stmts retTy) []))) (mutCount + r.mutCount) mbGuard' r.nextId arr
              _ ->
                if exprHasMapOp c rhs then Nothing
                else
                  let mbGuard' = updatePayloadAliasesAssign dst rhs mbGuard
                  in go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard' nid arr

          GoMutate dst rhs -> do
            if isMutOpExpr c rhs then Nothing else pure unit
            case rhs of
              GoCall (GoFuncBlock [] inner retTy) [] -> do
                r <- rewriteFlagStmts fv c false mbGuard nid inner
                let mbGuard' = dropPayloadAlias dst mbGuard
                go (idx + 1) (Array.snoc acc (GoMutate dst (GoCall (GoFuncBlock [] r.stmts retTy) []))) (mutCount + r.mutCount) mbGuard' r.nextId arr
              _ ->
                if exprHasMapOp c rhs then Nothing
                else
                  let mbGuard' = dropPayloadAlias dst mbGuard
                  in go (idx + 1) (Array.snoc acc stmt) mutCount mbGuard' nid arr

          other ->
            if exprHasMapOp c other then Nothing
            else go (idx + 1) (Array.snoc acc other) mutCount mbGuard nid arr
updatePayloadAliasesAssign :: String -> GoExpr -> Maybe ActiveFlagGuard -> Maybe ActiveFlagGuard
updatePayloadAliasesAssign dst rhs = case _ of
  Nothing -> Nothing
  Just g ->
    if matchTupleField g.luVar rhs == Just g.payloadIdx then
      Just (g { payloadAliases = Set.insert dst g.payloadAliases })
    else
      Just (g { payloadAliases = Set.delete dst g.payloadAliases })
dropPayloadAlias :: String -> Maybe ActiveFlagGuard -> Maybe ActiveFlagGuard
dropPayloadAlias dst = map (\g -> g { payloadAliases = Set.delete dst g.payloadAliases })
isVarDeclStmt :: GoExpr -> Boolean
isVarDeclStmt = case _ of
  GoRaw { text } -> String.indexOf (Pattern "var ") (String.trim text) == Just 0
  _ -> false
emitFlagSkipCheck :: FlagVars -> String -> String -> GoExpr -> Array GoExpr
emitFlagSkipCheck fv keyVar skipVar keyExpr =
  [ GoAssign keyVar keyExpr
  , rawGo ("var " <> skipVar <> " bool")
  , GoIfElse (rawGo ("uint64(" <> keyVar <> ") < 2048"))
      [ rawGo (skipVar <> " = (" <> fv.bitsVar <> "[uint64(" <> keyVar <> ")>>6] & (uint64(1) << (uint64(" <> keyVar <> ") & 63))) != 0") ]
      [ rawGo ("_, " <> skipVar <> " = " <> fv.overVar <> "[" <> keyVar <> "]") ]
  ]
emitDenseOrSlowLookup :: FlagVars -> String -> String -> Array GoExpr
emitDenseOrSlowLookup fv keyVar luVar =
  [ GoIfElse (rawGo (fv.denseVar <> " != nil"))
      [ GoIfElse (rawGo ("_di := uint64(" <> keyVar <> " - " <> fv.denseBaseVar <> "); _di < uint64(len(" <> fv.denseVar <> "))"))
          [ GoMutate luVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo (fv.denseVar <> "[_di]"), rawGo "true" ]) ]
          []
      ]
      [ rawGo ("_v, _ok := gopurs_runtime.OrdMapLookupInt(" <> keyVar <> ", " <> fv.baseVar <> ")")
      , GoMutate luVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
      ]
  ]
-- Fast path when else branch is empty: already-marked keys skip luVar zero-init,
-- map lookup, and the outer `if luVar.V1 && ...` test completely.
emitFlagGuardedLookup :: FlagVars -> String -> String -> GoExpr -> String -> Array GoExpr -> Array GoExpr
emitFlagGuardedLookup fv keyVar skipVar keyExpr luVar guardedBody =
  emitFlagSkipCheck fv keyVar skipVar keyExpr
    <> [ GoIfElse (rawGo ("!" <> skipVar))
           ([ rawGo ("var " <> luVar <> " struct{V0 gopurs_runtime.Value; V1 bool}") ]
             <> emitDenseOrSlowLookup fv keyVar luVar
             <> guardedBody)
           []
       ]
emitFlagLookup :: FlagVars -> String -> String -> GoExpr -> String -> Array GoExpr
emitFlagLookup fv keyVar skipVar keyExpr luVar =
  emitFlagSkipCheck fv keyVar skipVar keyExpr
    <> [ rawGo ("var " <> luVar <> " struct{V0 gopurs_runtime.Value; V1 bool}")
       , GoIfElse (rawGo ("!" <> skipVar))
           (emitDenseOrSlowLookup fv keyVar luVar)
           []
       ]
emitFlagMark :: String -> String -> String -> Array GoExpr
emitFlagMark bitsVar overVar keyVar =
  [ GoIfElse (rawGo ("uint64(" <> keyVar <> ") < 2048"))
      [ rawGo (bitsVar <> "[uint64(" <> keyVar <> ")>>6] |= uint64(1) << (uint64(" <> keyVar <> ") & 63)") ]
      [ GoIfElse (rawGo (overVar <> " == nil"))
          [ rawGo (overVar <> " = make(map[int64]struct{})") ]
          []
      , rawGo (overVar <> "[" <> keyVar <> "] = struct{}{}")
      ]
  ]
collectBridgeStmts :: String -> Int -> Array GoExpr -> { stmts :: Array GoExpr, nextIdx :: Int }
collectBridgeStmts _ = go []
  where
  go acc i arr = case Array.index arr i of
    Just s@(GoMutate "_" (GoVar _)) ->
      go (Array.snoc acc s) (i + 1) arr
    Just s@(GoRaw { text })
      | String.indexOf (Pattern "_ = ") (String.trim text) == Just 0
          || (String.indexOf (Pattern "var ") text == Just 0 && not (String.contains (Pattern "=") text)) ->
        go (Array.snoc acc s) (i + 1) arr
    _ -> { stmts: acc, nextIdx: i }
type GuardedIfInfo =
  { cond :: GoExpr
  , thenStmts :: Array GoExpr
  , elseStmts :: Array GoExpr
  , braced :: Boolean
  , blockWrapped :: Boolean
  , afterIdx :: Int
  }
extractGuardedIf :: Int -> Array GoExpr -> Maybe GuardedIfInfo
extractGuardedIf idx arr = case Array.index arr idx of
  Just (GoRaw rOpen) | rOpen.text == "{" ->
    case Array.index arr (idx + 1), Array.index arr (idx + 2) of
      Just (GoIfElse cond thenStmts []), Just (GoRaw rClose) | rClose.text == "}" ->
        Just { cond, thenStmts, elseStmts: [], braced: true, blockWrapped: false, afterIdx: idx + 3 }
      _, _ -> Nothing
  Just (GoBlock [ GoIfElse cond thenStmts [] ]) ->
    Just { cond, thenStmts, elseStmts: [], braced: false, blockWrapped: true, afterIdx: idx + 1 }
  Just (GoIfElse cond thenStmts elseStmts) ->
    Just { cond, thenStmts, elseStmts, braced: false, blockWrapped: false, afterIdx: idx + 1 }
  _ -> Nothing
wrapGuardedIf :: GuardedIfInfo -> Array GoExpr -> Array GoExpr -> Array GoExpr
wrapGuardedIf info thenStmts elseStmts
  | info.braced = [ rawGo "{", GoIfElse info.cond thenStmts [], rawGo "}" ]
  | info.blockWrapped = [ GoBlock [ GoIfElse info.cond thenStmts [] ] ]
  | otherwise = [ GoIfElse info.cond thenStmts elseStmts ]
type MatchedFlagGuard =
  { flagIdx :: Int
  , payloadIdx :: Int
  , initialPayloadAliases :: Set String
  , innerThen :: Array GoExpr
  , rebuildThen :: Array GoExpr -> Array GoExpr
  }
matchFlagGuardShape :: String -> GoExpr -> Array GoExpr -> Boolean -> Maybe MatchedFlagGuard
matchFlagGuardShape luVar cond thenStmts outerElseEmpty = case cond of
  -- Form A: combined `if (lu.V1) && (!flag(lu.V0)) { thenStmts }`
  GoBinOp "&&" lhs rhs | isJustCheck luVar lhs -> do
    flagIdx <- matchFlagFalseCheck luVar [] rhs
    let payloadIdx = 1 - flagIdx
    Just
      { flagIdx
      , payloadIdx
      , initialPayloadAliases: Set.empty
      , innerThen: thenStmts
      , rebuildThen: identity
      }
  -- Form B: nested `if lu.V1 { [optional pure flag/payload binds]; if !flag { innerThen } }`
  -- Only sound when both outer and inner have no else/fallthrough code that distinguishes
  -- `Nothing` from `Just (Tuple true _)`.
  _ | outerElseEmpty && isJustCheck luVar cond ->
    matchNestedFlagIf luVar thenStmts
  _ -> Nothing
matchNestedFlagIf :: String -> Array GoExpr -> Maybe MatchedFlagGuard
matchNestedFlagIf luVar stmts = go 0 [] [] []
  where
  go i prefix visAliases payloadBinds = case Array.index stmts i of
    Nothing -> Nothing
    Just s -> case s of
      GoAssign v rhs ->
        case matchBoolOfTupleField luVar rhs of
          Just idx -> go (i + 1) (Array.snoc prefix s) (Array.snoc visAliases (Tuple v idx)) (Array.snoc payloadBinds (Tuple v idx))
          Nothing -> Nothing
      GoMutate "_" (GoVar _) ->
        go (i + 1) (Array.snoc prefix s) visAliases payloadBinds
      GoRaw { text }
        | String.indexOf (Pattern "_ = ") (String.trim text) == Just 0
            || (String.indexOf (Pattern "var ") text == Just 0 && not (String.contains (Pattern "=") text)) ->
          go (i + 1) (Array.snoc prefix s) visAliases payloadBinds
      _ -> do
        inner <- extractGuardedIf i stmts
        if inner.afterIdx /= Array.length stmts || not (Array.null inner.elseStmts) then
          Nothing
        else pure unit
        flagIdx <- matchFlagFalseCheck luVar visAliases inner.cond
        let payloadIdx = 1 - flagIdx
        let initAliases = Set.fromFoldable (Array.mapMaybe (\(Tuple v idx) -> if idx == payloadIdx then Just v else Nothing) payloadBinds)
        Just
          { flagIdx
          , payloadIdx
          , initialPayloadAliases: initAliases
          , innerThen: inner.thenStmts
          , rebuildThen: \xs -> prefix <> wrapGuardedIf inner xs []
          }
isJustCheck :: String -> GoExpr -> Boolean
isJustCheck luVar = case _ of
  GoRaw { text } -> String.trim text == luVar <> ".V1"
  GoSelector (GoVar v) "V1" -> v == luVar
  _ -> false
isTupleSym :: { owner :: String, name :: String } -> Boolean
isTupleSym sym = sym.name == "Constructor_Data_Tuple_Tuple"
matchTupleField :: String -> GoExpr -> Maybe Int
matchTupleField luVar = case _ of
  GoConstructorAccess (GoSelector (GoVar v) "V0") sym _ idx _
    | v == luVar && isTupleSym sym && (idx == 0 || idx == 1) -> Just idx
  GoSelector (GoSelector (GoVar v) "V0") "V0" | v == luVar -> Just 0
  GoSelector (GoSelector (GoVar v) "V0") "V1" | v == luVar -> Just 1
  _ -> Nothing
matchBoolOfTupleField :: String -> GoExpr -> Maybe Int
matchBoolOfTupleField luVar = case _ of
  GoBinOp "!=" (GoSelector inner "IntVal") (GoInt 0) -> matchTupleField luVar inner
  other -> matchTupleField luVar other
matchFlagFalseCheck :: String -> Array (Tuple String Int) -> GoExpr -> Maybe Int
matchFlagFalseCheck luVar visAliases = case _ of
  GoBinOp "!=" inner (GoRaw { text }) | String.trim text == "true" -> matchBoolOrAlias inner
  GoBinOp "==" inner (GoRaw { text }) | String.trim text == "false" -> matchBoolOrAlias inner
  GoPrefixOp "!" inner -> matchBoolOrAlias inner
  _ -> Nothing
  where
  matchBoolOrAlias e = case matchBoolOfTupleField luVar e of
    Just idx -> Just idx
    Nothing -> case e of
      GoVar v -> map (\(Tuple _ idx) -> idx) (Array.find (\(Tuple n _) -> n == v) visAliases)
      _ -> Nothing
isConstTrueExpr :: GoExpr -> Boolean
isConstTrueExpr = case _ of
  GoRaw { text } -> String.trim text == "true"
  GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ GoRaw { text } ] -> String.trim text == "true"
  _ -> false
isMonotoneFlagTrueTuple :: String -> Int -> Int -> Set String -> GoExpr -> Boolean
isMonotoneFlagTrueTuple luVar flagIdx payloadIdx payloadAliases expr =
  let
    unwrapped = case expr of
      GoBoxStructPointer _ inner -> inner
      other -> other
    checkFields f0 f1 =
      let
        flagExpr = if flagIdx == 0 then f0 else f1
        payloadExpr = if payloadIdx == 0 then f0 else f1
        payloadOk =
          matchTupleField luVar payloadExpr == Just payloadIdx
            || case payloadExpr of
              GoVar v -> Set.member v payloadAliases
              _ -> false
      in
        isConstTrueExpr flagExpr && payloadOk
  in
    case unwrapped of
      GoConstructor _ sym _ [ f0, f1 ] | isTupleSym sym -> checkFields f0 f1
      GoStructValue "Data.Tuple.Tuple" _ [ f0, f1 ] -> checkFields f0 f1
      _ -> false
isPureKeyExpr :: GoExpr -> Boolean
isPureKeyExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoSelector e _ -> isPureKeyExpr e
  GoConstructorAccess e _ _ _ _ -> isPureKeyExpr e
  GoRecordAccess e _ -> isPureKeyExpr e
  GoStructAccess e _ -> isPureKeyExpr e
  GoRecordFieldAccess e _ -> isPureKeyExpr e
  GoRecordAccessStatic e _ _ -> isPureKeyExpr e
  GoBinOp _ l r -> isPureKeyExpr l && isPureKeyExpr r
  GoPrefixOp _ e -> isPureKeyExpr e
  GoIndex a i -> isPureKeyExpr a && isPureKeyExpr i
  _ -> false
exprVarSet :: GoExpr -> Set String
exprVarSet = go
  where
  go = case _ of
    GoVar v -> Set.singleton v
    GoSelector e _ -> go e
    GoConstructorAccess e _ _ _ _ -> go e
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> Set.union (go l) (go r)
    GoPrefixOp _ e -> go e
    GoIndex a i -> Set.union (go a) (go i)
    _ -> Set.empty
stmtsMutateAnyOf :: Set String -> Array GoExpr -> Boolean
stmtsMutateAnyOf vars = Array.any go
  where
  varArr = Array.fromFoldable vars
  go = case _ of
    GoAssign dst rhs -> Set.member dst vars || go rhs
    GoMutate dst rhs ->
      (dst /= "_" && Array.any (\v -> containsIdent v dst) varArr) || go rhs
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    GoCall fn args -> go fn || Array.any go args
    GoRaw { text } ->
      let trimmed = String.trim text
      in String.indexOf (Pattern "//") trimmed /= Just 0
        && String.contains (Pattern "=") trimmed
        && String.indexOf (Pattern "_ = ") trimmed /= Just 0
        && Array.any (\v -> containsIdent v trimmed) varArr
    _ -> false
stmtsMentionIdent :: String -> Array GoExpr -> Boolean
stmtsMentionIdent name = Array.any (mentionsTracked (Set.singleton name))
exprHasMapOp :: Carriers -> GoExpr -> Boolean
exprHasMapOp c = go
  where
  isRead e = case matchReadOp c e of
    Just _ -> true
    Nothing -> false
  many xs = Array.any go xs
  go e = isMutOpExpr c e || isRead e || case e of
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock inner -> many inner
    GoReturn x -> go x
    GoAssign _ x -> go x
    GoMutate _ x -> go x
    GoRecordDict _ props -> Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateDict obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoRecordUpdateStatic obj _ u1 u2 -> go obj || Array.any (\(Tuple _ v) -> go v) u1 || Array.any (\(Tuple _ v) -> go v) u2
    GoRecordUpdateNative _ obj props -> go obj || Array.any (\(Tuple _ v) -> go v) props
    GoIIFE _ val b -> go val || go b
    GoLetRec binds b -> Array.any (\(Tuple _ v) -> go v) binds || go b
    GoRecordAccess obj _ -> go obj
    GoStructAccess obj _ -> go obj
    GoRecordFieldAccess obj _ -> go obj
    GoRecordAccessStatic obj _ _ -> go obj
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess obj _ _ _ _ -> go obj
    GoBranch bs def -> Array.any (\(Tuple a b) -> go a || go b) bs || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ x -> go x
    GoTypeAssertion x _ -> go x
    GoIndex a i -> go a || go i
    GoBoxStructPointer _ x -> go x
    GoBoxIntArray x -> go x
    GoUnboxIntArray x -> go x
    GoFreshFilterArray x -> go x
    GoFor _ inner -> many inner
    GoForRange _ inner -> many inner
    GoIfElse cond y n -> go cond || many y || many n
    GoFuncBlock _ inner _ -> many inner
    GoFuncLit _ inner ret _ -> many inner || go ret
    GoStructValue _ _ args -> many args
    _ -> false

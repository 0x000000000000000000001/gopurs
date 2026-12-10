module Gopurs.Opt.Linear.OwnedListLoops.FifoQueue.Rewrite
  ( PopSource(..)
  , QueueElemMode(..)
  , QueueIterVar
  , QueueMatch
  , alphaEqQueueArms
  , inlinePoppedQueueAliases
  , isPoppedHeadExpr
  , isPoppedQueueExpr
  , rewriteFifoQueueLoop
  , unwrapFieldAccess
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.OwnedListLoops.Common (isIgnorableBlankUse, isNilConsExpr)

type QueueIterVar =
  { varName :: String
  , loopName :: String
  , structTyStr :: String
  , fieldA :: String -- unprefixed PureScript field name (e.g. "back")
  , fieldB :: String -- unprefixed PureScript field name (e.g. "front")
  , consPtrTyStr :: String
  , elemTyStr :: String
  }

data QueueElemMode
  = QModePlain String
  | QModeTuple2 String String -- T0, T1 scalar types for *Constructor_Data_Tuple_Tuple[T0, T1]

data PopSource
  = PopInlineFront
  | PopInlineRev String
  | PopHelperRes String

type QueueMatch =
  { frontField :: String
  , backField :: String
  , prefixStmts :: Array GoExpr
  , arm1Body :: Array GoExpr
  , arm2NonEmpty :: Array GoExpr
  , arm2Empty :: Array GoExpr
  , popSrc :: PopSource
  , elemMode :: QueueElemMode
  , trailingStmts :: Array GoExpr
  }

type CanonState =
  { env :: Map String String
  , next :: Int
  }

unwrapFieldAccess :: GoExpr -> Maybe (Tuple GoExpr String)
unwrapFieldAccess = case _ of
  GoSelector inner f -> Just (Tuple inner f)
  GoStructAccess inner f -> Just (Tuple inner f)
  _ -> Nothing

isPoppedHeadExpr :: String -> String -> PopSource -> GoExpr -> Boolean
isPoppedHeadExpr q frontField src e = case src, e of
  PopInlineFront, GoConstructorAccess (GoRecordFieldAccess (GoVar x) f) sym _ 0 true ->
    x == q && f == frontField && sym.name == "Constructor_Data_List_Types_Cons"
  PopInlineRev rev, GoConstructorAccess (GoVar x) sym _ 0 true ->
    x == rev && sym.name == "Constructor_Data_List_Types_Cons"
  PopHelperRes resVar, _ ->
    case unwrapFieldAccess e of
      Just (Tuple mid "V0") -> case unwrapFieldAccess mid of
        Just (Tuple (GoVar x) "V0") -> x == resVar
        _ -> false
      _ -> false
  _, _ -> false

isPoppedQueueExpr :: String -> String -> String -> PopSource -> GoExpr -> Boolean
isPoppedQueueExpr q frontField backField src e = case src, e of
  PopInlineFront, GoRecordUpdateNative _ (GoVar x) [ Tuple f (GoConstructorAccess (GoRecordFieldAccess (GoVar x2) f2) sym _ 1 true) ] ->
    x == q && x2 == q && f == frontField && f2 == frontField && sym.name == "Constructor_Data_List_Types_Cons"
  PopInlineRev rev, GoRecordDict (TypeRecord _) props ->
    Array.length props == 2
      && Array.any (\(Tuple f v) -> f == backField && isNilConsExpr v) props
      && Array.any (\(Tuple f v) -> f == frontField && case v of
          GoConstructorAccess (GoVar x) sym _ 1 true -> x == rev && sym.name == "Constructor_Data_List_Types_Cons"
          _ -> false) props
  PopHelperRes resVar, _ ->
    case unwrapFieldAccess e of
      Just (Tuple mid "V1") -> case unwrapFieldAccess mid of
        Just (Tuple (GoVar x) "V0") -> x == resVar
        _ -> false
      _ -> false
  _, _ -> false

-- | Inline leading local `h := poppedHead` and `q1 := poppedQueue` alias bindings
-- | produced when PBO inlines an unexported `popQ` helper into the loop body.
-- | Each alias is checked independently so a safe popped-head alias unboxes Tuple2
-- | fields while any alias mentioned in GoRaw or mutated stays intact in prefix.
inlinePoppedQueueAliases :: QueueIterVar -> String -> String -> PopSource -> Array GoExpr -> Array GoExpr
inlinePoppedQueueAliases qv frontField backField popSrc stmts =
  let
    q = qv.varName
    -- Walk past contiguous leading head/queue bindings and blank discards.
    splitLeading idx acc = case Array.index stmts idx of
      Nothing -> acc
      Just s -> case s of
        GoAssign v rhs
          | not (Map.member v acc.candidates)
          , isPoppedQueueExpr q frontField backField popSrc rhs ->
              splitLeading (idx + 1)
                (acc { candidates = Map.insert v { rhs, isQueue: true, stmt: s } acc.candidates
                     , order = Array.snoc acc.order v })
        GoAssign v rhs
          | not (Map.member v acc.candidates)
          , isPoppedHeadExpr q frontField popSrc rhs ->
              splitLeading (idx + 1)
                (acc { candidates = Map.insert v { rhs, isQueue: false, stmt: s } acc.candidates
                     , order = Array.snoc acc.order v })
        other | isBlankDiscard other ->
              splitLeading (idx + 1) (acc { blanks = Array.snoc acc.blanks other })
        _ -> acc { rest = Array.drop idx stmts }

    isBlankDiscard = case _ of
      GoMutate "_" (GoVar _) -> true
      GoRaw { text } -> String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing
      _ -> false

    found = splitLeading 0 { candidates: Map.empty, order: [], blanks: [], rest: [] }
  in
    if Map.isEmpty found.candidates then stmts
    else
      let
        isEligible v info =
          not (varMutatedOrShadowed v found.rest)
            && (if info.isQueue then countVarUses v found.rest <= 1 else true)
        subs = foldl
          (\m v -> case Map.lookup v found.candidates of
            Just info | isEligible v info -> Map.insert v info.rhs m
            _ -> m)
          Map.empty
          found.order
        keptStmts = Array.mapMaybe
          (\v -> if Map.member v subs then Nothing
                 else map _.stmt (Map.lookup v found.candidates))
          found.order
        keptBlanks = Array.filter
          (\b -> not (Array.any (\v -> isIgnorableBlankUse v b) (Array.fromFoldable (Map.keys subs))))
          found.blanks
      in
        if Map.isEmpty subs then stmts
        else keptStmts <> keptBlanks <> map (substAliasExpr subs) found.rest
  where
  varMutatedOrShadowed v = Array.any check
    where
    check = case _ of
      GoAssign k e -> k == v || check e
      GoMutate k e -> k == v || containsIdent v k || check e
      GoRaw { text } -> containsIdent v text
      GoBlock ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoFor _ ss -> Array.any check ss
      GoForRange h ss -> containsIdent v h || Array.any check ss
      GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss
      GoFuncLit ps ss r _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss || check r
      GoCall fn args -> check fn || Array.any check args
      GoReturn e -> check e
      GoRecordDict _ ps -> Array.any (check <<< snd) ps
      GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
      GoConstructor _ _ _ args -> Array.any check args
      GoStructValue _ _ args -> Array.any check args
      GoBinOp _ l r -> check l || check r
      GoPrefixOp _ e -> check e
      GoSelector e _ -> check e
      GoConstructorAccess e _ _ _ _ -> check e
      GoRecordFieldAccess e _ -> check e
      GoStructAccess e _ -> check e
      _ -> false

  countVarUses v = foldl countExpr 0
    where
    countExpr acc = case _ of
      GoVar x -> if x == v then acc + 1 else acc
      GoRecordUpdateStatic _ _ _ _ -> acc
      GoRecordAccessStatic _ _ _ -> acc
      GoIIFE _ _ _ -> acc
      GoLetRec _ _ -> acc
      GoBranch _ _ -> acc
      other -> foldGoExprChildren countExpr acc other

  substAliasExpr subs = go
    where
    go = case _ of
      GoVar x -> fromMaybe (GoVar x) (Map.lookup x subs)
      e@(GoIIFE _ _ _) -> e
      e@(GoLetRec _ _) -> e
      e@(GoBranch _ _) -> e
      other -> mapGoExprChildren go other

-- | Structural alpha-equivalence between arm1 (`q.front != nil`) and arm2NonEmpty (`rev != nil`)
-- | after replacing `poppedHead -> __CANON_HEAD` and `poppedQueue -> __CANON_Q1` and normalizing
-- | locally introduced variable & branch label names in deterministic encounter order.
alphaEqQueueArms :: QueueIterVar -> String -> String -> String -> Array GoExpr -> Array GoExpr -> Boolean
alphaEqQueueArms qv frontField backField revVar arm1 arm2 =
  canonicalizeQueueArm qv frontField backField Nothing arm1
    == canonicalizeQueueArm qv frontField backField (Just revVar) arm2

bindCanonName :: CanonState -> String -> { st :: CanonState, canon :: String }
bindCanonName st name =
  let canon = "__c" <> show st.next
  in { st: { env: Map.insert name canon st.env, next: st.next + 1 }, canon }

lookupCanonName :: CanonState -> String -> String
lookupCanonName st name = fromMaybe name (Map.lookup name st.env)

canonRangeHeader :: CanonState -> String -> { st :: CanonState, header :: String }
canonRangeHeader st header = case String.indexOf (Pattern " := range ") header of
  Just idx ->
    let
      lhs = String.take idx header
      rhs = String.drop (idx + 10) header
      parts = map String.trim (String.split (Pattern ",") lhs)
      res = foldl (\acc p ->
        if p == "_" then { st: acc.st, ps: Array.snoc acc.ps "_" }
        else let b = bindCanonName acc.st p in { st: b.st, ps: Array.snoc acc.ps b.canon }) { st, ps: [] } parts
    in { st: res.st, header: String.joinWith ", " res.ps <> " := range " <> lookupCanonName res.st rhs }
  Nothing -> { st, header }

canonRawStmt :: CanonState -> String -> { st :: CanonState, stmt :: GoExpr }
canonRawStmt st text =
  case String.stripPrefix (Pattern "var ") text of
    Just rest -> case String.indexOf (Pattern " ") rest of
      Just spIdx ->
        let
          nm = String.take spIdx rest
          ty = String.drop (spIdx + 1) rest
          b = bindCanonName st nm
        in { st: b.st, stmt: rawGo ("var " <> b.canon <> " " <> ty) }
      Nothing -> { st, stmt: rawGo text }
    Nothing -> case String.stripPrefix (Pattern "goto ") text of
      Just lbl ->
        let
          r = case Map.lookup lbl st.env of
            Just c -> { st, canon: c }
            Nothing -> bindCanonName st lbl
        in { st: r.st, stmt: rawGo ("goto " <> r.canon) }
      Nothing -> case String.stripSuffix (Pattern ":") text of
        Just lbl | isSimpleIdent lbl ->
          let
            r = case Map.lookup lbl st.env of
              Just c -> { st, canon: c }
              Nothing -> bindCanonName st lbl
          in { st: r.st, stmt: rawGo (r.canon <> ":") }
        _ -> case String.stripPrefix (Pattern "_ = ") text of
          Just nm -> { st, stmt: rawGo ("_ = " <> lookupCanonName st nm) }
          Nothing -> { st, stmt: rawGo text }

canonRawExpr :: CanonState -> String -> GoExpr
canonRawExpr st text = case String.stripPrefix (Pattern "(!") text >>= String.stripSuffix (Pattern ")") of
  Just inner -> case String.indexOf (Pattern ".") inner of
    Just dotIdx ->
      let base = String.take dotIdx inner
          rest = String.drop dotIdx inner
      in rawGo ("(!" <> lookupCanonName st base <> rest <> ")")
    Nothing -> rawGo ("(!" <> lookupCanonName st inner <> ")")
  Nothing -> rawGo text

canonicalizeQueueArm :: QueueIterVar -> String -> String -> Maybe String -> Array GoExpr -> Array GoExpr
canonicalizeQueueArm qv frontField backField mbRev stmts =
  (goStmts { env: Map.empty, next: 0 } stmts).stmts
  where
  q = qv.varName
  popSrc = case mbRev of
    Nothing -> PopInlineFront
    Just rev -> PopInlineRev rev

  goStmts st xs =
    foldl
      (\acc s ->
        let r = goStmt acc.st s
        in { st: r.st, stmts: Array.snoc acc.stmts r.stmt })
      { st, stmts: [] }
      xs

  goExprs st xs =
    foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st, xs: [] } xs

  goProps st props =
    foldl (\acc (Tuple k v) -> let r = goExpr acc.st v in { st: r.st, ps: Array.snoc acc.ps (Tuple k r.expr) }) { st, ps: [] } props

  wrap1 st mk x =
    let res = goExpr st x
    in { st: res.st, expr: mk res.expr }

  goStmt st = case _ of
    GoAssign dst rhs ->
      let
        rr = goExpr st rhs
        b = bindCanonName rr.st dst
      in { st: b.st, stmt: GoAssign b.canon rr.expr }
    GoMutate dst rhs ->
      let rr = goExpr st rhs
      in { st: rr.st, stmt: GoMutate (lookupCanonName rr.st dst) rr.expr }
    GoForRange header inner ->
      let
        -- Normalize `_, v_fl_N := range arr_go_fl_N`
        rH = canonRangeHeader st header
        rI = goStmts rH.st inner
      in { st: rI.st, stmt: GoForRange rH.header rI.stmts }
    GoBlock inner ->
      let r = goStmts st inner
      in { st: r.st, stmt: GoBlock r.stmts }
    GoIfElse c y n ->
      let
        rc = goExpr st c
        ry = goStmts rc.st y
        rn = goStmts ry.st n
      in { st: rn.st, stmt: GoIfElse rc.expr ry.stmts rn.stmts }
    GoReturn e ->
      let r = goExpr st e
      in { st: r.st, stmt: GoReturn r.expr }
    GoRaw { text } ->
      canonRawStmt st text
    other ->
      let r = goExpr st other
      in { st: r.st, stmt: r.expr }

  goExpr st e
    | isPoppedHeadExpr q frontField popSrc e = { st, expr: GoVar "__CANON_HEAD" }
    | isPoppedQueueExpr q frontField backField popSrc e = { st, expr: GoVar "__CANON_Q1" }
    | otherwise = case e of
        GoVar v -> { st, expr: GoVar (lookupCanonName st v) }
        GoRaw { text } -> { st, expr: canonRawExpr st text }
        GoCall fn args ->
          let
            rf = goExpr st fn
            ra = goExprs rf.st args
          in { st: ra.st, expr: GoCall rf.expr ra.xs }
        GoTypeApply fn tys -> wrap1 st (\f -> GoTypeApply f tys) fn
        GoSelector x f -> wrap1 st (\e' -> GoSelector e' f) x
        GoFuncBlock ps body rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindCanonName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
          in { st: rb.st, expr: GoFuncBlock rp.ps rb.stmts rt }
        GoFuncLit ps body ret rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindCanonName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
            rr = goExpr rb.st ret
          in { st: rr.st, expr: GoFuncLit rp.ps rb.stmts rr.expr rt }
        GoConstructor tag sym tys args ->
          let ra = goExprs st args
          in { st: ra.st, expr: GoConstructor tag sym tys ra.xs }
        GoConstructorAccess x sym tys i b -> wrap1 st (\e' -> GoConstructorAccess e' sym tys i b) x
        GoBoxStructPointer h x -> wrap1 st (GoBoxStructPointer h) x
        GoStructValue n tys args ->
          let ra = goExprs st args
          in { st: ra.st, expr: GoStructValue n tys ra.xs }
        GoRecordDict ty props ->
          let rp = goProps st props
          in { st: rp.st, expr: GoRecordDict ty rp.ps }
        GoRecordUpdateNative ty orig props ->
          let
            ro = goExpr st orig
            rp = goProps ro.st props
          in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
        GoRecordFieldAccess x f -> wrap1 st (\e' -> GoRecordFieldAccess e' f) x
        GoRecordAccess x f -> wrap1 st (\e' -> GoRecordAccess e' f) x
        GoStructAccess x f -> wrap1 st (\e' -> GoStructAccess e' f) x
        GoBinOp op l r ->
          let
            rl = goExpr st l
            rr = goExpr rl.st r
          in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
        GoPrefixOp op x -> wrap1 st (GoPrefixOp op) x
        GoBlock inner ->
          let rb = goStmts st inner
          in { st: rb.st, expr: GoBlock rb.stmts }
        GoIfElse c y n ->
          let
            rc = goExpr st c
            ry = goStmts rc.st y
            rn = goStmts ry.st n
          in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
        other -> { st, expr: other }

rewriteFifoQueueLoop :: QueueIterVar -> QueueMatch -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
rewriteFifoQueueLoop qv m =
  let
    q = qv.varName
    lp = qv.loopName
    qBuf = "__q_buf_" <> q
    qData = "__q_data_" <> q
    qHead = "__q_head_" <> q
    qTail = "__q_tail_" <> q
    qLen = "__q_len_" <> q
    qCur = "__q_cur_" <> q
    frontGo = "P_" <> m.frontField
    backGo = "P_" <> m.backField

    ringElemTyStr = case m.elemMode of
      QModePlain t -> t
      QModeTuple2 t0 t1 -> "struct{ V0 " <> t0 <> "; V1 " <> t1 <> " }"

    unpackNodeVal nodeExpr = case m.elemMode of
      QModePlain _ -> nodeExpr
      QModeTuple2 _ _ -> ringElemTyStr <> "{" <> nodeExpr <> ".V0, " <> nodeExpr <> ".V1}"

    emitGrow =
      "if " <> qLen <> " == len(" <> qData <> ") {\n"
        <> "__qn := make([]" <> ringElemTyStr <> ", len(" <> qData <> ")<<1)\n"
        <> "__qk := copy(__qn, " <> qData <> "[" <> qHead <> ":])\n"
        <> "copy(__qn[__qk:], " <> qData <> "[:" <> qHead <> "])\n"
        <> qData <> " = __qn\n"
        <> qHead <> " = 0\n"
        <> qTail <> " = " <> qLen <> "\n"
        <> "}"

    emitEnqueueRaw valCode =
      emitGrow <> "\n"
        <> qData <> "[" <> qTail <> "] = " <> valCode <> "\n"
        <> qTail <> " = (" <> qTail <> " + 1) & (len(" <> qData <> ") - 1)\n"
        <> qLen <> "++"

    isSmallScalarGoTy t = t == "int64" || t == "float64" || t == "bool" || t == "int32"

    stackCapStr = case m.elemMode of
      QModePlain t | isSmallScalarGoTy t -> "256"
      QModeTuple2 t0 t1 | isSmallScalarGoTy t0 && isSmallScalarGoTy t1 -> "256"
      _ -> "64"

    preDecls =
      [ rawGo ("var " <> qBuf <> " [" <> stackCapStr <> "]" <> ringElemTyStr)
      , rawGo (qData <> " := " <> qBuf <> "[:]")
      , rawGo (qHead <> ", " <> qTail <> ", " <> qLen <> " := 0, 0, 0")
      , rawGo ("for __qc := " <> lp <> "." <> frontGo <> "; __qc != nil; __qc = __qc.V1 {\n" <> emitEnqueueRaw (unpackNodeVal "__qc.V0") <> "\n}")
      , rawGo ("if " <> lp <> "." <> backGo <> " != nil {\n"
          <> "var __qtmp [8]" <> ringElemTyStr <> "\n"
          <> "__qb := __qtmp[:0]\n"
          <> "for __qc := " <> lp <> "." <> backGo <> "; __qc != nil; __qc = __qc.V1 {\n"
          <> "__qb = append(__qb, " <> unpackNodeVal "__qc.V0" <> ")\n"
          <> "}\n"
          <> "for __qi := len(__qb) - 1; __qi >= 0; __qi-- {\n"
          <> emitEnqueueRaw "__qb[__qi]" <> "\n"
          <> "}\n"
          <> "}")
      ]

    iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
    iterUseText = "_ = " <> q
    loopUseText = "_ = " <> lp

    cleanPrefix = Array.filter (\s -> case s of
      GoRaw { text } -> text /= iterDeclText && text /= iterUseText && text /= loopUseText
      _ -> true) m.prefixStmts

    dummyQueue = rawGo (qv.structTyStr <> "{}")

    rewriteArmStmts :: Array GoExpr -> Array GoExpr
    rewriteArmStmts xs = Array.concatMap rewriteArmStmt xs

    rewriteArmStmt :: GoExpr -> Array GoExpr
    rewriteArmStmt = case _ of
      GoMutate target _ | target == lp -> []
      GoAssign dst rhs -> [ GoAssign dst (rewriteArmExpr rhs) ]
      GoMutate dst rhs -> [ GoMutate dst (rewriteArmExpr rhs) ]
      GoReturn e -> [ GoReturn (rewriteArmExpr e) ]
      GoBlock inner -> [ GoBlock (rewriteArmStmts inner) ]
      GoIfElse c y n -> [ GoIfElse (rewriteArmExpr c) (rewriteArmStmts y) (rewriteArmStmts n) ]
      GoForRange h inner -> [ GoForRange h (rewriteArmStmts inner) ]
      other -> [ rewriteArmExpr other ]

    rewritePushElem :: GoExpr -> String
    rewritePushElem elemExpr = case m.elemMode, elemExpr of
      QModeTuple2 _ _, GoConstructor _ _ _ [ e0, e1 ] ->
        ringElemTyStr <> "{" <> printGoExpr (rewriteArmExpr e0) <> ", " <> printGoExpr (rewriteArmExpr e1) <> "}"
      _, _ ->
        printGoExpr (rewriteArmExpr elemExpr)

    rewriteArmExpr :: GoExpr -> GoExpr
    rewriteArmExpr e
      | isPoppedQueueExpr q m.frontField m.backField m.popSrc e = dummyQueue
      | isPoppedHeadExpr q m.frontField m.popSrc e = GoVar qCur
      | otherwise = case e of
          GoConstructorAccess inner tSym _ idx true
            | isPoppedHeadExpr q m.frontField m.popSrc inner && tSym.name == "Constructor_Data_Tuple_Tuple" && (idx == 0 || idx == 1) ->
                GoSelector (GoVar qCur) ("V" <> show idx)
          _ | Just (Tuple inner f) <- unwrapFieldAccess e
            , isPoppedHeadExpr q m.frontField m.popSrc inner && (f == "V0" || f == "V1") ->
                GoSelector (GoVar qCur) f
          GoRecordUpdateNative _ (GoRecordFieldAccess (GoVar _) _)
            [ Tuple bf (GoConstructor _ sym _ [ pushedElem, GoRecordFieldAccess (GoRecordFieldAccess (GoVar _) _) bf2 ]) ]
            | bf == m.backField && bf2 == m.backField && sym.name == "Constructor_Data_List_Types_Cons" ->
                GoCall (GoFuncLit [] [ rawGo (emitEnqueueRaw (rewritePushElem pushedElem)) ] dummyQueue (TypeInterface qv.structTyStr)) []
          GoBlock inner -> GoBlock (rewriteArmStmts inner)
          GoIfElse c y n -> GoIfElse (rewriteArmExpr c) (rewriteArmStmts y) (rewriteArmStmts n)
          GoForRange h inner -> GoForRange h (rewriteArmStmts inner)
          GoFuncBlock ps body rt -> GoFuncBlock ps (rewriteArmStmts body) rt
          GoFuncLit ps body ret rt -> GoFuncLit ps (rewriteArmStmts body) (rewriteArmExpr ret) rt
          loopExpr@(GoFor _ _) -> loopExpr
          other -> mapGoExprChildren rewriteArmExpr other

    popHeadStmts =
      [ rawGo (qCur <> " := " <> qData <> "[" <> qHead <> "]")
      , rawGo (qHead <> " = (" <> qHead <> " + 1) & (len(" <> qData <> ") - 1)")
      , rawGo (qLen <> "--")
      , rawGo ("_ = " <> qCur)
      ]

    dispatchStmt =
      GoIfElse (rawGo (qLen <> " > 0"))
        (popHeadStmts <> rewriteArmStmts m.arm1Body)
        m.arm2Empty
  in
    { preDecls
    , stmts: cleanPrefix <> [ dispatchStmt ] <> m.trailingStmts
    }

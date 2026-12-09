module Gopurs.Opt.Linear.OwnedListLoops.LifoStack
  ( applyLifoOverlay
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoSymbol)
import Gopurs.Ast.GoTypes (structFieldGoType)
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import Gopurs.Opt.Linear.OwnedListLoops.Common (IterVar, NilInitInfo, containsIdent, exprMentions, isSimpleIdent, stmtsMentionIdent)

type Tag1Ctor =
  { tagStr :: String
  , structType :: String
  }
data OverlayMode
  = ModePlain
  | ModeTag1 String (Map String Tag1Ctor)
data PushBase = PushOnTail | PushOnWhole
type PushPlan =
  { base :: PushBase
  , emits :: GoExpr -> String -> Array GoExpr
  }
applyLifoOverlay
  :: CodegenMetadata
  -> Map String NilInitInfo
  -> String
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
  -> IterVar
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
applyLifoOverlay metadata nilInits _label acc iv =
  case analyzeLifoWorklist metadata iv acc.stmts of
    Nothing -> acc
    Just plan ->
      let
        baseIsNil = Map.member iv.loopName nilInits
        rewritten = rewriteLifoWorklist iv baseIsNil plan acc.stmts
      in
        { preDecls: acc.preDecls <> rewritten.preDecls
        , stmts: rewritten.stmts
        }
type LifoPlan =
  { mode :: OverlayMode
  , tagVars :: Set String
  , pushCount :: Int
  , alwaysPops :: Boolean
  }
analyzeLifoWorklist :: CodegenMetadata -> IterVar -> Array GoExpr -> Maybe LifoPlan
analyzeLifoWorklist metadata iv stmts = do
  let
    v = iv.varName
    lp = iv.loopName
    iterDeclText = "var " <> v <> " " <> iv.consPtrTyStr <> " = " <> lp
    iterUseText = "_ = " <> v
    loopUseText = "_ = " <> lp
    nonEmptyRaw = "(" <> v <> " != nil)"
    emptyRaw = "(" <> v <> " == nil)"
    headDeclSuffix = " gopurs_runtime.Value = (" <> v <> ").V0"

    -- Collect all `var __t_tag_N gopurs_runtime.Value = (v).V0` bindings.
    collectTagVars :: Set String -> Array GoExpr -> Set String
    collectTagVars acc = foldl (\s stmt -> case stmt of
      GoRaw { text } -> case parseTagDecl v headDeclSuffix text of
        Just tv -> Set.insert tv s
        Nothing -> s
      GoBlock inner -> collectTagVars s inner
      GoIfElse _ y n -> collectTagVars (collectTagVars s y) n
      GoForRange _ inner -> collectTagVars s inner
      _ -> s) acc

    tagVars = collectTagVars Set.empty stmts

    -- Validate all uses of v, lp, and count pushes + collect Tag1 eligibility.
    initInfo = { ok: true, pushCount: 0, alwaysPops: true, tag1Ok: iv.elemTyStr == "gopurs_runtime.Value", tag1V0Ty: Nothing :: Maybe String, ctors: Map.empty :: Map String Tag1Ctor }

    addCtor :: String -> GoSymbol -> Array GoType -> { ok :: Boolean, pushCount :: Int, alwaysPops :: Boolean, tag1Ok :: Boolean, tag1V0Ty :: Maybe String, ctors :: Map String Tag1Ctor } -> { ok :: Boolean, pushCount :: Int, alwaysPops :: Boolean, tag1Ok :: Boolean, tag1V0Ty :: Maybe String, ctors :: Map String Tag1Ctor }
    addCtor tagStr sym tys st =
      let structType = structTypeName sym.name tys
      in case resolveField0GoType metadata sym tys of
        Nothing -> st { tag1Ok = false }
        Just v0TyStr ->
          let
            tyOk = case st.tag1V0Ty of
              Nothing -> true
              Just prev -> prev == v0TyStr
          in
            if not tyOk then st { tag1Ok = false }
            else case Map.lookup tagStr st.ctors of
              Just existing ->
                if existing.structType == structType then st { tag1V0Ty = Just v0TyStr }
                else st { tag1Ok = false }
              Nothing ->
                st { tag1V0Ty = Just v0TyStr, ctors = Map.insert tagStr { tagStr, structType } st.ctors }

    checkTag1Elem :: GoExpr -> { ok :: Boolean, pushCount :: Int, alwaysPops :: Boolean, tag1Ok :: Boolean, tag1V0Ty :: Maybe String, ctors :: Map String Tag1Ctor } -> { ok :: Boolean, pushCount :: Int, alwaysPops :: Boolean, tag1Ok :: Boolean, tag1V0Ty :: Maybe String, ctors :: Map String Tag1Ctor }
    checkTag1Elem elemExpr st = case elemExpr of
      GoBoxStructPointer tagStr (GoConstructor _ sym tys [ _payload ]) ->
        addCtor tagStr sym tys st
      _ ->
        st { tag1Ok = false }

    checkPushStmts st xs = foldl checkStmt st xs

    checkStmt st stmt
      | not st.ok = st
      | otherwise = case stmt of
          GoRaw { text } ->
            if text == iterDeclText || text == iterUseText || text == loopUseText
              || text == nonEmptyRaw || text == emptyRaw
              || isJust (parseTagDecl v headDeclSuffix text)
              || isTagVarUse tagVars text then
              st
            else if containsIdent v text || containsIdent lp text then
              st { ok = false }
            else
              st
          GoMutate target rhs | target == lp ->
            checkLoopUpdate st rhs
          GoMutate target rhs ->
            if containsIdent v target || containsIdent lp target then st { ok = false }
            else checkExpr st rhs
          GoAssign target rhs ->
            if target == v || target == lp then st { ok = false }
            else checkExpr st rhs
          GoReturn rhs ->
            checkExpr st rhs
          GoBlock inner ->
            checkPushStmts st inner
          GoIfElse cond yes no ->
            let
              st1 = checkCond st cond
              st2 = checkPushStmts st1 yes
            in checkPushStmts st2 no
          GoForRange header inner ->
            if containsIdent v header || containsIdent lp header then st { ok = false }
            else checkPushStmts st inner
          GoFor _ inner ->
            if stmtsMentionIdent v inner || stmtsMentionIdent lp inner then st { ok = false }
            else st
          GoContinue _ -> st
          other -> checkExpr st other

    checkCond st = case _ of
      GoRaw { text } ->
        if text == nonEmptyRaw || text == emptyRaw || isTagVarTest tagVars text then st
        else if containsIdent v text || containsIdent lp text then st { ok = false }
        else st
      GoBinOp op l r | op == "&&" || op == "||" -> checkCond (checkCond st l) r
      GoPrefixOp "!" e -> checkCond st e
      other -> checkExpr st other

    checkLoopUpdate st = case _ of
      GoVar x | x == v -> st { alwaysPops = false }
      GoConstructorAccess (GoVar x) sym _ 1 true | x == v && sym.name == iv.consCtorName -> st
      rhs -> case analyzePushRhs iv.consCtorName v lp rhs of
        Nothing -> st { ok = false }
        Just info ->
          let
            pops = case info.base of
              PushOnTail -> true
              PushOnWhole -> false
            st1 = st { pushCount = st.pushCount + info.pushes, alwaysPops = st.alwaysPops && pops }
            st2 = foldl (\s e -> checkExpr s e) st1 info.otherExprs
          in
            foldl (\s e -> checkTag1Elem e (checkExpr s e)) st2 info.pushedElems

    checkExpr st expr
      | not st.ok = st
      | otherwise = case expr of
          -- Matched 1-field constructor access on head: (*Ctor)((v).V0.UnsafePtr).V0
          GoConstructorAccess (GoConstructorAccess (GoVar x) consSym _ 0 true) ctorSym ctorTys 0 false
            | x == v && consSym.name == iv.consCtorName ->
                case inferCtorTag ctorSym.name of
                  Just tagStr -> addCtor tagStr ctorSym ctorTys st
                  Nothing -> st { tag1Ok = false }
          -- General head read: (v).V0
          GoConstructorAccess (GoVar x) consSym _ 0 true
            | x == v && consSym.name == iv.consCtorName ->
                st { tag1Ok = false }
          GoVar x | x == v || x == lp ->
            st { ok = false }
          GoVar x | Set.member x tagVars ->
            st { tag1Ok = false }
          GoRaw { text } ->
            if text == nonEmptyRaw || text == emptyRaw || isTagVarTest tagVars text then st
            else if containsIdent v text || containsIdent lp text then st { ok = false }
            else if Array.any (\tv -> containsIdent tv text) (Array.fromFoldable tagVars) then st { tag1Ok = false }
            else st
          GoCall (GoFuncBlock [] body _) [] -> checkPushStmts st body
          GoCall (GoFuncLit [] body ret _) [] -> checkExpr (checkPushStmts st body) ret
          GoFuncBlock _ body _ ->
            if stmtsMentionIdent v body || stmtsMentionIdent lp body then st { ok = false } else st
          GoFuncLit _ body ret _ ->
            if stmtsMentionIdent v body || stmtsMentionIdent lp body || exprMentions v ret || exprMentions lp ret then st { ok = false } else st
          GoCall fn args -> foldl checkExpr (checkExpr st fn) args
          GoTypeApply fn _ -> checkExpr st fn
          GoSelector e _ -> checkExpr st e
          GoBlock inner -> checkPushStmts st inner
          GoReturn e -> checkExpr st e
          GoAssign _ e -> checkExpr st e
          GoMutate _ e -> checkExpr st e
          GoIfElse c y n -> checkPushStmts (checkPushStmts (checkCond st c) y) n
          GoForRange _ inner -> checkPushStmts st inner
          GoConstructor _ _ _ args -> foldl checkExpr st args
          GoConstructorDict _ args -> foldl checkExpr st args
          GoConstructorAccess e _ _ _ _ -> checkExpr st e
          GoBoxStructPointer _ e -> checkExpr st e
          GoBoxIntArray e -> checkExpr st e
          GoUnboxIntArray e -> checkExpr st e
          GoFreshFilterArray e -> checkExpr st e
          GoStructValue _ _ args -> foldl checkExpr st args
          GoRecordDict _ props -> foldl (\s (Tuple _ e) -> checkExpr s e) st props
          GoRecordUpdateNative _ orig props -> foldl (\s (Tuple _ e) -> checkExpr s e) (checkExpr st orig) props
          GoRecordUpdateDict orig props -> foldl (\s (Tuple _ e) -> checkExpr s e) (checkExpr st orig) props
          GoRecordUpdateStatic orig _ u1 u2 ->
            foldl (\s (Tuple _ e) -> checkExpr s e)
              (foldl (\s (Tuple _ e) -> checkExpr s e) (checkExpr st orig) u1)
              u2
          GoRecordAccess e _ -> checkExpr st e
          GoStructAccess e _ -> checkExpr st e
          GoRecordFieldAccess e _ -> checkExpr st e
          GoRecordAccessStatic e _ _ -> checkExpr st e
          GoBinOp _ l r -> checkExpr (checkExpr st l) r
          GoPrefixOp _ e -> checkExpr st e
          GoTypeAssertion e _ -> checkExpr st e
          GoIndex e i -> checkExpr (checkExpr st e) i
          GoIIFE _ b body -> checkExpr (checkExpr st b) body
          GoLetRec binds body ->
            if Array.any (\(Tuple _ b) -> exprMentions v b || exprMentions lp b) binds then st { ok = false }
            else checkExpr st body
          GoBranch bs d ->
            checkExpr (foldl (\s (Tuple c b) -> checkExpr (checkExpr s c) b) st bs) d
          _ -> st

    finalSt = checkPushStmts initInfo stmts
  if not finalSt.ok || finalSt.pushCount < 1 then
    Nothing
  else
    let
      mode = case finalSt.tag1V0Ty of
        Just v0TyStr | finalSt.tag1Ok && not (Map.isEmpty finalSt.ctors) ->
          ModeTag1 v0TyStr finalSt.ctors
        _ ->
          ModePlain
    in
      Just { mode, tagVars, pushCount: finalSt.pushCount, alwaysPops: finalSt.alwaysPops }
resolveField0GoType :: CodegenMetadata -> GoSymbol -> Array GoType -> Maybe String
resolveField0GoType metadata sym ctorTys = do
  ownerMod <- String.stripPrefix (Pattern "generated/") sym.owner
  ctorName <- String.stripPrefix (Pattern ("Constructor_" <> ownerMod <> "_")) sym.name
  info <- Map.lookup (ownerMod <> "." <> ctorName) metadata.ctorTypes
  f0 <- case info.fields of
    [ single ] -> Just single
    _ -> Nothing
  let
    rawTy = structFieldGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors info.vars ownerMod f0
    substMap = Map.fromFoldable (Array.zip info.vars ctorTys)
    resolved = case rawTy of
      TypeGenericParam p -> Map.lookup p substMap
      other -> Just other
  ty <- resolved
  case ty of
    TypeValue -> Just (goTypeToStr ty)
    TypeInt64 -> Just (goTypeToStr ty)
    TypeFloat64 -> Just (goTypeToStr ty)
    TypeBool -> Just (goTypeToStr ty)
    TypeString -> Just (goTypeToStr ty)
    _ -> Nothing
parseTagDecl :: String -> String -> String -> Maybe String
parseTagDecl _v suffix text = do
  rest <- String.stripPrefix (Pattern "var ") text
  tv <- String.stripSuffix (Pattern suffix) rest
  if isSimpleIdent tv then Just tv else Nothing
isTagVarUse :: Set String -> String -> Boolean
isTagVarUse tagVars text = case String.stripPrefix (Pattern "_ = ") text of
  Just tv -> Set.member tv tagVars
  Nothing -> false
parseTagVarTest :: Set String -> String -> Maybe { tagVar :: String, tagHash :: String }
parseTagVarTest tagVars text = do
  inner <- String.stripPrefix (Pattern "(") text >>= String.stripSuffix (Pattern ")")
  dotIdx <- String.indexOf (Pattern ".Type == 9 && ") inner
  let tv = String.take dotIdx inner
  if not (Set.member tv tagVars) then Nothing
  else do
    let expectedMid = tv <> ".Type == 9 && " <> tv <> ".IntVal == "
    tagHash <- String.stripPrefix (Pattern expectedMid) inner
    if isDigits tagHash then Just { tagVar: tv, tagHash } else Nothing
isTagVarTest :: Set String -> String -> Boolean
isTagVarTest tagVars text = isJust (parseTagVarTest tagVars text)
inferCtorTag :: String -> Maybe String
inferCtorTag structName = do
  suffix <- String.stripPrefix (Pattern "Constructor_") structName
  Just (hashString ("Data_" <> suffix))
-- Analyze an update RHS `stk_loop = rhs` into either a direct Cons chain or
-- a foldr-style zero-arg IIFE that initializes a local list var from a Cons
-- chain on `stk.V1`/`stk` and pushes additional Cons cells inside loops/ifs.
type PushRhsInfo =
  { base :: PushBase
  , pushes :: Int
  , pushedElems :: Array GoExpr
  , otherExprs :: Array GoExpr
  }
analyzePushRhs :: String -> String -> String -> GoExpr -> Maybe PushRhsInfo
analyzePushRhs consCtor v lp rhs = case peelConsChain consCtor v rhs of
  Just chain | not (Array.null chain.elems) ->
    Just { base: chain.base, pushes: Array.length chain.elems, pushedElems: chain.elems, otherExprs: [] }
  _ -> case rhs of
    GoCall (GoFuncLit [] iifeStmts (GoVar resVar) _) [] ->
      analyzePushIife consCtor v lp resVar iifeStmts
    _ -> Nothing
peelConsChain :: String -> String -> GoExpr -> Maybe { base :: PushBase, elems :: Array GoExpr }
peelConsChain consCtor v = go []
  where
  go acc = case _ of
    GoVar x | x == v -> Just { base: PushOnWhole, elems: acc }
    GoConstructorAccess (GoVar x) sym _ 1 true | x == v && sym.name == consCtor ->
      Just { base: PushOnTail, elems: acc }
    GoConstructor _ sym _ [ elemExpr, tailExpr ] | sym.name == consCtor ->
      -- Outer Cons is pushed LAST (top of stack), so prepend to push bottom-up.
      go (Array.cons elemExpr acc) tailExpr
    _ -> Nothing
analyzePushIife :: String -> String -> String -> String -> Array GoExpr -> Maybe PushRhsInfo
analyzePushIife consCtor v lp resVar stmts = do
  let
    step mbAcc stmt = do
      acc <- mbAcc
      case stmt of
        GoAssign k e | k == resVar ->
          if isJust acc.base then Nothing
          else do
            chain <- peelConsChain consCtor v e
            Just (acc { base = Just chain.base, pushes = acc.pushes + Array.length chain.elems, pushedElems = acc.pushedElems <> chain.elems })
        GoAssign k e | k /= v && k /= lp ->
          if exprMentions resVar e then Nothing
          else Just (acc { otherExprs = Array.snoc acc.otherExprs e })
        GoMutate "_" (GoVar x) ->
          if x == resVar then Nothing else Just acc
        GoIfElse cond yes no ->
          if exprMentions resVar cond || not (isJust acc.base) then Nothing
          else do
            acc1 <- checkPushBranch (acc { otherExprs = Array.snoc acc.otherExprs cond }) yes
            checkPushBranch acc1 no
        GoForRange header inner ->
          if containsIdent resVar header || not (isJust acc.base) then Nothing
          else checkPushLoop acc inner
        _ -> Nothing

    checkPushBranch acc branchStmts =
      foldl
        (\mbA s -> do
          a <- mbA
          case s of
            GoAssign k e | k /= resVar && k /= v && k /= lp ->
              if exprMentions resVar e then Nothing
              else Just (a { otherExprs = Array.snoc a.otherExprs e })
            GoMutate "_" (GoVar x) | x /= resVar -> Just a
            GoForRange header inner ->
              if containsIdent resVar header then Nothing
              else checkPushLoop a inner
            GoIfElse cond y n ->
              if exprMentions resVar cond then Nothing
              else do
                a1 <- checkPushBranch (a { otherExprs = Array.snoc a.otherExprs cond }) y
                checkPushBranch a1 n
            _ -> Nothing)
        (Just acc)
        branchStmts

    checkPushLoop acc innerStmts =
      let
        -- Expect optional `accSnap := resVar; _ = accSnap`, followed by pure bindings,
        -- followed by `resVar = Cons(elem, accSnap)` (or `resVar = Cons(elem, resVar)`).
        stepLoop mbState s = do
          st <- mbState
          case s of
            GoAssign snap (GoVar src) | src == resVar && snap /= resVar && st.snap == Nothing ->
              Just (st { snap = Just snap })
            GoMutate "_" (GoVar x) | Just x == st.snap || x /= resVar ->
              Just st
            GoAssign k e | k /= resVar && Just k /= st.snap && k /= v && k /= lp ->
              if exprMentions resVar e || maybeMentions st.snap e then Nothing
              else Just (st { acc = st.acc { otherExprs = Array.snoc st.acc.otherExprs e } })
            GoMutate target (GoConstructor _ sym _ [ elemExpr, GoVar tailVar ])
              | target == resVar
              , sym.name == consCtor
              , tailVar == resVar || Just tailVar == st.snap ->
                  if exprMentions resVar elemExpr || maybeMentions st.snap elemExpr then Nothing
                  else Just (st { acc = st.acc { pushes = st.acc.pushes + 1, pushedElems = Array.snoc st.acc.pushedElems elemExpr } })
            _ -> Nothing
      in do
        res <- foldl stepLoop (Just { snap: Nothing, acc }) innerStmts
        Just res.acc

    maybeMentions mbS e = case mbS of
      Just s -> exprMentions s e
      Nothing -> false

  res <- foldl step (Just { base: Nothing, pushes: 0, pushedElems: [], otherExprs: [] }) stmts
  base <- res.base
  if res.pushes < 1 then Nothing
  else Just { base, pushes: res.pushes, pushedElems: res.pushedElems, otherExprs: res.otherExprs }
rewriteLifoWorklist :: IterVar -> Boolean -> LifoPlan -> Array GoExpr -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
rewriteLifoWorklist iv baseIsNil plan stmts =
  let
    v = iv.varName
    lp = iv.loopName
    ovBuf = "__ov_buf_" <> v
    ovVar = "__ov_" <> v
    baseVar = "__base_" <> v
    nonEmptyVar = "__ov_ne_" <> v
    fromOvVar = "__ov_from_" <> v
    topVar = "__ov_top_" <> v
    tagVar = "__ov_tag_" <> v
    v0Var = "__ov_v0_" <> v

    iterDeclText = "var " <> v <> " " <> iv.consPtrTyStr <> " = " <> lp
    iterUseText = "_ = " <> v
    loopUseText = "_ = " <> lp
    nonEmptyRaw = "(" <> v <> " != nil)"
    emptyRaw = "(" <> v <> " == nil)"
    headDeclSuffix = " gopurs_runtime.Value = (" <> v <> ").V0"

    tag1ElemType v0TyStr = "struct{ tag int64; v0 " <> v0TyStr <> " }"

    -- Lazy peek skips copying the top element on every loop iteration when
    -- `__base` is statically nil and every `lp` update precedes no read of `v`.
    safeLazyBlock :: Array GoExpr -> Boolean
    safeLazyBlock xs = goBlock false xs
      where
      isCaseBoundary = case _ of
        GoRaw { text } ->
          let t = String.trim text
          in String.indexOf (Pattern "case ") t == Just 0
            || String.indexOf (Pattern "default:") t == Just 0
            || t == "} }"
            || t == "}"
        _ -> false

      goBlock mutated rest = case Array.uncons rest of
        Nothing -> true
        Just { head: s, tail } ->
          if isCaseBoundary s then
            goBlock false tail
          else if mutated && exprMentions v s then false
          else case s of
            GoContinue _ -> goBlock false tail
            GoReturn _ -> goBlock false tail
            GoMutate target rhs | target == lp ->
              let
                rhsOk = case rhs of
                  GoVar x | x == v -> true
                  GoConstructorAccess (GoVar x) sym _ 1 true | x == v && sym.name == iv.consCtorName -> true
                  other -> case peelConsChain iv.consCtorName v other of
                    Just chain -> not (Array.any (exprMentions v) chain.elems)
                    Nothing -> false
              in rhsOk && goBlock true tail
            GoBlock inner ->
              safeLazyBlock inner && goBlock (mutated || stmtsMutateLpOpen inner) tail
            GoIfElse c y n ->
              (not mutated || not (exprMentions v c))
                && safeLazyBlock y && safeLazyBlock n
                && goBlock (mutated || stmtsMutateLpOpen y || stmtsMutateLpOpen n) tail
            GoForRange _ inner ->
              safeLazyBlock inner && goBlock (mutated || stmtsMutateLpOpen inner) tail
            _ -> goBlock mutated tail

      -- True if executing `arr` can fall through having mutated `lp`.
      stmtsMutateLpOpen arr = goOpen false arr
        where
        goOpen m rs = case Array.uncons rs of
          Nothing -> m
          Just { head: s, tail } ->
            if isCaseBoundary s then goOpen false tail
            else case s of
              GoContinue _ -> goOpen false tail
              GoReturn _ -> goOpen false tail
              GoMutate target _ | target == lp -> goOpen true tail
              GoBlock inner -> goOpen (m || stmtsMutateLpOpen inner) tail
              GoIfElse _ y n -> goOpen (m || stmtsMutateLpOpen y || stmtsMutateLpOpen n) tail
              GoForRange _ inner -> goOpen (m || stmtsMutateLpOpen inner) tail
              _ -> goOpen m tail

    lazyPeek = baseIsNil && not plan.alwaysPops && Set.isEmpty plan.tagVars && case plan.mode of
      ModePlain -> safeLazyBlock stmts
      _ -> false

    bufCap = if baseIsNil then "64" else "16"

    preDecls = case plan.mode of
      ModePlain ->
        [ rawGo ("var " <> ovBuf <> " [" <> bufCap <> "]" <> iv.elemTyStr)
        , rawGo (ovVar <> " := " <> ovBuf <> "[:0]")
        ] <> if baseIsNil then [] else [ rawGo (baseVar <> " := " <> lp) ]
      ModeTag1 v0TyStr _ ->
        [ rawGo ("var " <> ovBuf <> " [" <> bufCap <> "]" <> tag1ElemType v0TyStr)
        , rawGo (ovVar <> " := " <> ovBuf <> "[:0]")
        ] <> if baseIsNil then [] else [ rawGo (baseVar <> " := " <> lp) ]

    peekStmts =
      if lazyPeek then []
      else case plan.mode of
        ModePlain ->
          if baseIsNil then
            if plan.alwaysPops then
              [ rawGo ("var " <> topVar <> " " <> iv.elemTyStr)
              , rawGo (nonEmptyVar <> " := false")
              , rawGo ("if __ov_n := len(" <> ovVar <> "); __ov_n > 0 { " <> topVar <> " = " <> ovVar <> "[__ov_n-1]; " <> ovVar <> " = " <> ovVar <> "[:__ov_n-1]; " <> nonEmptyVar <> " = true }")
              , rawGo ("_ = " <> topVar)
              , rawGo ("_ = " <> nonEmptyVar)
              ]
            else
              [ rawGo ("var " <> topVar <> " " <> iv.elemTyStr)
              , rawGo (nonEmptyVar <> " := false")
              , rawGo ("if __ov_n := len(" <> ovVar <> "); __ov_n > 0 { " <> topVar <> " = " <> ovVar <> "[__ov_n-1]; " <> nonEmptyVar <> " = true }")
              , rawGo ("_ = " <> topVar)
              , rawGo ("_ = " <> nonEmptyVar)
              ]
          else if plan.alwaysPops then
            [ rawGo ("var " <> topVar <> " " <> iv.elemTyStr)
            , rawGo (nonEmptyVar <> " := false")
            , rawGo ("if __ov_n := len(" <> ovVar <> "); __ov_n > 0 { " <> topVar <> " = " <> ovVar <> "[__ov_n-1]; " <> ovVar <> " = " <> ovVar <> "[:__ov_n-1]; " <> nonEmptyVar <> " = true } else if " <> baseVar <> " != nil { " <> topVar <> " = " <> baseVar <> ".V0; " <> baseVar <> " = " <> baseVar <> ".V1; " <> nonEmptyVar <> " = true }")
            , rawGo ("_ = " <> topVar)
            , rawGo ("_ = " <> nonEmptyVar)
            ]
          else
            [ rawGo ("var " <> topVar <> " " <> iv.elemTyStr)
            , rawGo (nonEmptyVar <> " := false")
            , rawGo (fromOvVar <> " := false")
            , rawGo ("if __ov_n := len(" <> ovVar <> "); __ov_n > 0 { " <> topVar <> " = " <> ovVar <> "[__ov_n-1]; " <> nonEmptyVar <> " = true; " <> fromOvVar <> " = true } else if " <> baseVar <> " != nil { " <> topVar <> " = " <> baseVar <> ".V0; " <> nonEmptyVar <> " = true }")
            , rawGo ("_ = " <> topVar)
            , rawGo ("_ = " <> nonEmptyVar)
            , rawGo ("_ = " <> fromOvVar)
            ]
        ModeTag1 v0TyStr ctorMap ->
          let
            caseArms = String.joinWith "\n" $ map
              (\c -> "case " <> c.tagStr <> ":\n" <> tagVar <> " = " <> c.tagStr <> "\n" <> v0Var <> " = (*" <> c.structType <> ")(__ov_raw.UnsafePtr).V0")
              (Array.fromFoldable (Map.values ctorMap))
            ovPopLine =
              if plan.alwaysPops then ovVar <> " = " <> ovVar <> "[:__ov_n-1]\n"
              else if baseIsNil then ""
              else fromOvVar <> " = true\n"
            basePopLine = if plan.alwaysPops then baseVar <> " = " <> baseVar <> ".V1\n" else ""
            needFrom = not plan.alwaysPops && not baseIsNil
            fromDecl = if needFrom then [ rawGo (fromOvVar <> " := false") ] else []
            fromUse = if needFrom then [ rawGo ("_ = " <> fromOvVar) ] else []
            baseElse =
              if baseIsNil then "}"
              else
                "} else if " <> baseVar <> " != nil {\n"
                <> "__ov_raw := " <> baseVar <> ".V0\n"
                <> basePopLine
                <> "if __ov_raw.Type == 9 {\n"
                <> "switch __ov_raw.IntVal {\n"
                <> caseArms <> "\n"
                <> "default:\n" <> tagVar <> " = __ov_raw.IntVal\n"
                <> "}\n"
                <> "} else {\n" <> tagVar <> " = -1\n}\n"
                <> nonEmptyVar <> " = true\n"
                <> "}"
          in
            [ rawGo ("var " <> tagVar <> " int64")
            , rawGo ("var " <> v0Var <> " " <> v0TyStr)
            , rawGo (nonEmptyVar <> " := false")
            ]
            <> fromDecl
            <> [ rawGo ("if __ov_n := len(" <> ovVar <> "); __ov_n > 0 {\n"
                <> "__ov_top := " <> ovVar <> "[__ov_n-1]\n"
                <> ovPopLine
                <> tagVar <> " = __ov_top.tag\n"
                <> v0Var <> " = __ov_top.v0\n"
                <> nonEmptyVar <> " = true\n"
                <> baseElse)
            , rawGo ("_ = " <> tagVar)
            , rawGo ("_ = " <> v0Var)
            , rawGo ("_ = " <> nonEmptyVar)
            ]
            <> fromUse

    popStmts =
      if plan.alwaysPops then []
      else if baseIsNil then [ rawGo (ovVar <> " = " <> ovVar <> "[:len(" <> ovVar <> ")-1]") ]
      else [ rawGo ("if " <> fromOvVar <> " { " <> ovVar <> " = " <> ovVar <> "[:len(" <> ovVar <> ")-1] } else { " <> baseVar <> " = " <> baseVar <> ".V1 }") ]

    emitPush :: GoExpr -> GoExpr
    emitPush elemExpr = case plan.mode of
      ModePlain ->
        GoMutate ovVar (GoCall (GoVar "append") [ GoVar ovVar, rewriteExpr elemExpr ])
      ModeTag1 v0TyStr _ -> case elemExpr of
        GoBoxStructPointer tagStr (GoConstructor _ _ _ [ payload ]) ->
          GoMutate ovVar (GoCall (GoVar "append")
            [ GoVar ovVar
            , rawGo (tag1ElemType v0TyStr <> "{" <> tagStr <> ", " <> printGoExpr (rewriteExpr payload) <> "}")
            ])
        _ ->
          GoMutate ovVar (GoCall (GoVar "append")
            [ GoVar ovVar
            , rawGo (tag1ElemType v0TyStr <> "{tag: -1}")
            ])

    rewritePushUpdate :: GoExpr -> Array GoExpr
    rewritePushUpdate = case _ of
      GoVar x | x == v -> []
      GoConstructorAccess (GoVar x) sym _ 1 true | x == v && sym.name == iv.consCtorName ->
        popStmts
      rhs -> case peelConsChain iv.consCtorName v rhs of
        Just chain ->
          (case chain.base of
            PushOnTail -> popStmts
            PushOnWhole -> [])
            <> map emitPush chain.elems
        Nothing -> case rhs of
          GoCall (GoFuncLit [] iifeStmts (GoVar resVar) _) [] ->
            [ GoBlock (rewritePushIifeStmts resVar iifeStmts) ]
          other ->
            [ GoMutate lp (rewriteExpr other) ]

    rewritePushIifeStmts :: String -> Array GoExpr -> Array GoExpr
    rewritePushIifeStmts resVar xs = Array.concatMap goS xs
      where
      goS = case _ of
        GoAssign k e | k == resVar ->
          case peelConsChain iv.consCtorName v e of
            Just chain ->
              (case chain.base of
                PushOnTail -> popStmts
                PushOnWhole -> [])
                <> map emitPush chain.elems
            Nothing -> []
        GoAssign k e -> [ GoAssign k (rewriteExpr e) ]
        GoMutate "_" (GoVar x) | x == resVar -> []
        GoMutate "_" e -> [ GoMutate "_" (rewriteExpr e) ]
        GoIfElse cond y n -> [ GoIfElse (rewriteExpr cond) (rewritePushIifeStmts resVar y) (rewritePushIifeStmts resVar n) ]
        GoForRange header inner -> [ GoForRange header (rewriteLoopInner resVar Nothing inner) ]
        other -> [ rewriteExpr other ]

    rewriteLoopInner :: String -> Maybe String -> Array GoExpr -> Array GoExpr
    rewriteLoopInner resVar mbSnap xs =
      (foldl step { snap: mbSnap, out: [] } xs).out
      where
      step st = case _ of
        GoAssign snap (GoVar src) | src == resVar && st.snap == Nothing ->
          st { snap = Just snap }
        GoMutate "_" (GoVar x) | Just x == st.snap || x == resVar ->
          st
        GoAssign k e ->
          st { out = Array.snoc st.out (GoAssign k (rewriteExpr e)) }
        GoMutate target (GoConstructor _ sym _ [ elemExpr, _ ])
          | target == resVar && sym.name == iv.consCtorName ->
              st { out = Array.snoc st.out (emitPush elemExpr) }
        other ->
          st { out = Array.snoc st.out (rewriteExpr other) }

    rewriteStmts :: Array GoExpr -> Array GoExpr
    rewriteStmts xs = Array.concatMap rewriteStmt xs

    rewriteStmt :: GoExpr -> Array GoExpr
    rewriteStmt = case _ of
      GoRaw { text } ->
        if text == iterDeclText then peekStmts
        else if text == iterUseText || text == loopUseText then []
        else if isJust (parseTagDecl v headDeclSuffix text) || isTagVarUse plan.tagVars text then
          case plan.mode of
            ModeTag1 _ _ -> []
            ModePlain -> [ rawGo (String.replaceAll (Pattern ("(" <> v <> ").V0")) (Replacement topVar) text) ]
        else [ rewriteRaw text ]
      GoMutate target rhs | target == lp ->
        rewritePushUpdate rhs
      GoMutate target rhs ->
        [ GoMutate target (rewriteExpr rhs) ]
      GoAssign target rhs ->
        [ GoAssign target (rewriteExpr rhs) ]
      GoReturn rhs ->
        [ GoReturn (rewriteExpr rhs) ]
      GoBlock inner ->
        [ GoBlock (rewriteStmts inner) ]
      GoIfElse cond yes no ->
        [ GoIfElse (rewriteExpr cond) (rewriteStmts yes) (rewriteStmts no) ]
      GoForRange header inner ->
        [ GoForRange header (rewriteStmts inner) ]
      other ->
        [ rewriteExpr other ]

    rewriteRaw :: String -> GoExpr
    rewriteRaw text =
      if text == nonEmptyRaw then
        if lazyPeek then rawGo ("(len(" <> ovVar <> ") > 0)") else GoVar nonEmptyVar
      else if text == emptyRaw then
        if lazyPeek then rawGo ("(len(" <> ovVar <> ") == 0)") else rawGo ("(!" <> nonEmptyVar <> ")")
      else case plan.mode, parseTagVarTest plan.tagVars text of
        ModeTag1 _ _, Just { tagHash } -> rawGo ("(" <> tagVar <> " == " <> tagHash <> ")")
        _, _ -> rawGo text

    topExpr :: GoExpr
    topExpr = if lazyPeek then rawGo (ovVar <> "[len(" <> ovVar <> ")-1]") else GoVar topVar

    rewriteExpr :: GoExpr -> GoExpr
    rewriteExpr = case _ of
      GoRaw { text } -> rewriteRaw text
      GoConstructorAccess (GoConstructorAccess (GoVar x) consSym _ 0 true) ctorSym ctorTys 0 false
        | x == v && consSym.name == iv.consCtorName ->
            case plan.mode of
              ModeTag1 _ _ -> GoVar v0Var
              ModePlain -> GoConstructorAccess topExpr ctorSym ctorTys 0 false
      GoConstructorAccess (GoVar x) consSym _ 0 true
        | x == v && consSym.name == iv.consCtorName ->
            topExpr
      GoCall fn args -> GoCall (rewriteExpr fn) (map rewriteExpr args)
      GoTypeApply fn tys -> GoTypeApply (rewriteExpr fn) tys
      GoSelector e f -> GoSelector (rewriteExpr e) f
      GoBlock inner -> GoBlock (rewriteStmts inner)
      GoReturn e -> GoReturn (rewriteExpr e)
      GoAssign k e -> GoAssign k (rewriteExpr e)
      GoMutate k e -> GoMutate k (rewriteExpr e)
      GoIfElse c y n -> GoIfElse (rewriteExpr c) (rewriteStmts y) (rewriteStmts n)
      GoForRange h inner -> GoForRange h (rewriteStmts inner)
      GoFuncBlock ps body rt -> GoFuncBlock ps (rewriteStmts body) rt
      GoFuncLit ps body ret rt -> GoFuncLit ps (rewriteStmts body) (rewriteExpr ret) rt
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rewriteExpr args)
      GoConstructorDict tag args -> GoConstructorDict tag (map rewriteExpr args)
      GoConstructorAccess e sym tys i b -> GoConstructorAccess (rewriteExpr e) sym tys i b
      GoBoxStructPointer h e -> GoBoxStructPointer h (rewriteExpr e)
      GoBoxIntArray e -> GoBoxIntArray (rewriteExpr e)
      GoUnboxIntArray e -> GoUnboxIntArray (rewriteExpr e)
      GoFreshFilterArray e -> GoFreshFilterArray (rewriteExpr e)
      GoStructValue n tys args -> GoStructValue n tys (map rewriteExpr args)
      GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) props)
      GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (rewriteExpr orig) (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) props)
      GoRecordUpdateDict orig props -> GoRecordUpdateDict (rewriteExpr orig) (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) props)
      GoRecordUpdateStatic orig sz u1 u2 ->
        GoRecordUpdateStatic (rewriteExpr orig) sz
          (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) u1)
          (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) u2)
      GoRecordAccess e f -> GoRecordAccess (rewriteExpr e) f
      GoStructAccess e f -> GoStructAccess (rewriteExpr e) f
      GoRecordFieldAccess e f -> GoRecordFieldAccess (rewriteExpr e) f
      GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (rewriteExpr e) sz idx
      GoBinOp op l r -> GoBinOp op (rewriteExpr l) (rewriteExpr r)
      GoPrefixOp op e -> GoPrefixOp op (rewriteExpr e)
      GoTypeAssertion e ty -> GoTypeAssertion (rewriteExpr e) ty
      GoIndex e i -> GoIndex (rewriteExpr e) (rewriteExpr i)
      GoIIFE k b body -> GoIIFE k (rewriteExpr b) (rewriteExpr body)
      GoLetRec binds body -> GoLetRec (map (\(Tuple k e) -> Tuple k (rewriteExpr e)) binds) (rewriteExpr body)
      GoBranch bs d -> GoBranch (map (\(Tuple c b) -> Tuple (rewriteExpr c) (rewriteExpr b)) bs) (rewriteExpr d)
      other -> other
  in
    { preDecls, stmts: rewriteStmts stmts }
isDigits :: String -> Boolean
isDigits s =
  String.length s > 0 && Array.all (\c -> c >= "0" && c <= "9") (String.split (Pattern "") s)

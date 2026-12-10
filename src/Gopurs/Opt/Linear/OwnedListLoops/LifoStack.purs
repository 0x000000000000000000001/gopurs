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
import Gopurs.Opt.Linear.OwnedListLoops.Common (IterVar, NilInitInfo, exprMentions, stmtsMentionIdent)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

type Tag1Ctor =
  { tagStr :: String
  , structType :: String
  }

data OverlayMode
  = ModePlain
  | ModeTag1 String (Map String Tag1Ctor)

data PushBase = PushOnTail | PushOnWhole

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
          GoBlock inner -> checkPushStmts st inner
          GoIfElse c y n -> checkPushStmts (checkPushStmts (checkCond st c) y) n
          GoForRange _ inner -> checkPushStmts st inner
          GoFor _ _ -> st
          GoLetRec binds body ->
            if Array.any (\(Tuple _ b) -> exprMentions v b || exprMentions lp b) binds then st { ok = false }
            else checkExpr st body
          other -> foldGoExprChildren checkExpr st other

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

type LifoNames =
  { ovBuf :: String
  , ovVar :: String
  , baseVar :: String
  , nonEmptyVar :: String
  , fromOvVar :: String
  , topVar :: String
  , tagVar :: String
  , v0Var :: String
  , iterDeclText :: String
  , iterUseText :: String
  , loopUseText :: String
  , nonEmptyRaw :: String
  , emptyRaw :: String
  , headDeclSuffix :: String
  }

type LifoRewriteCtx =
  { iv :: IterVar
  , plan :: LifoPlan
  , lazyPeek :: Boolean
  , names :: LifoNames
  , peekStmts :: Array GoExpr
  , popStmts :: Array GoExpr
  , topExpr :: GoExpr
  }

tag1ElemType :: String -> String
tag1ElemType v0TyStr = "struct{ tag int64; v0 " <> v0TyStr <> " }"

mkLifoNames :: IterVar -> LifoNames
mkLifoNames iv =
  let
    v = iv.varName
    lp = iv.loopName
  in
    { ovBuf: "__ov_buf_" <> v
    , ovVar: "__ov_" <> v
    , baseVar: "__base_" <> v
    , nonEmptyVar: "__ov_ne_" <> v
    , fromOvVar: "__ov_from_" <> v
    , topVar: "__ov_top_" <> v
    , tagVar: "__ov_tag_" <> v
    , v0Var: "__ov_v0_" <> v
    , iterDeclText: "var " <> v <> " " <> iv.consPtrTyStr <> " = " <> lp
    , iterUseText: "_ = " <> v
    , loopUseText: "_ = " <> lp
    , nonEmptyRaw: "(" <> v <> " != nil)"
    , emptyRaw: "(" <> v <> " == nil)"
    , headDeclSuffix: " gopurs_runtime.Value = (" <> v <> ").V0"
    }

rewriteLifoWorklist :: IterVar -> Boolean -> LifoPlan -> Array GoExpr -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
rewriteLifoWorklist iv baseIsNil plan stmts =
  let
    names = mkLifoNames iv
    lazyPeek = baseIsNil && not plan.alwaysPops && Set.isEmpty plan.tagVars && case plan.mode of
      ModePlain -> isSafeLazyBlock iv stmts
      _ -> false
    bufCap = if baseIsNil then "64" else "16"
    elemTy = case plan.mode of
      ModePlain -> iv.elemTyStr
      ModeTag1 v0TyStr _ -> tag1ElemType v0TyStr
    preDecls =
      [ rawGo ("var " <> names.ovBuf <> " [" <> bufCap <> "]" <> elemTy)
      , rawGo (names.ovVar <> " := " <> names.ovBuf <> "[:0]")
      ] <> if baseIsNil then [] else [ rawGo (names.baseVar <> " := " <> iv.loopName) ]
    peekStmts = buildLifoPeekStmts iv baseIsNil plan lazyPeek names
    popStmts =
      if plan.alwaysPops then []
      else if baseIsNil then [ rawGo (names.ovVar <> " = " <> names.ovVar <> "[:len(" <> names.ovVar <> ")-1]") ]
      else [ rawGo ("if " <> names.fromOvVar <> " { " <> names.ovVar <> " = " <> names.ovVar <> "[:len(" <> names.ovVar <> ")-1] } else { " <> names.baseVar <> " = " <> names.baseVar <> ".V1 }") ]
    topExpr = if lazyPeek then rawGo (names.ovVar <> "[len(" <> names.ovVar <> ")-1]") else GoVar names.topVar
    ctx = { iv, plan, lazyPeek, names, peekStmts, popStmts, topExpr }
  in
    { preDecls, stmts: rewriteLifoStmts ctx stmts }

-- | Lazy peek skips copying the top element on every loop iteration when
-- | `__base` is statically nil and every `lp` update precedes no read of `v`.
isSafeLazyBlock :: IterVar -> Array GoExpr -> Boolean
isSafeLazyBlock iv = goBlock false
  where
  v = iv.varName
  lp = iv.loopName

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
          isSafeLazyBlock iv inner && goBlock (mutated || stmtsMutateLpOpen inner) tail
        GoIfElse c y n ->
          (not mutated || not (exprMentions v c))
            && isSafeLazyBlock iv y && isSafeLazyBlock iv n
            && goBlock (mutated || stmtsMutateLpOpen y || stmtsMutateLpOpen n) tail
        GoForRange _ inner ->
          isSafeLazyBlock iv inner && goBlock (mutated || stmtsMutateLpOpen inner) tail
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

buildLifoPeekStmts :: IterVar -> Boolean -> LifoPlan -> Boolean -> LifoNames -> Array GoExpr
buildLifoPeekStmts iv baseIsNil plan lazyPeek names =
  if lazyPeek then []
  else case plan.mode of
    ModePlain ->
      let
        needFrom = not baseIsNil && not plan.alwaysPops
        bodyStmt =
          if baseIsNil then
            if plan.alwaysPops then
              "if __ov_n := len(" <> names.ovVar <> "); __ov_n > 0 { " <> names.topVar <> " = " <> names.ovVar <> "[__ov_n-1]; " <> names.ovVar <> " = " <> names.ovVar <> "[:__ov_n-1]; " <> names.nonEmptyVar <> " = true }"
            else
              "if __ov_n := len(" <> names.ovVar <> "); __ov_n > 0 { " <> names.topVar <> " = " <> names.ovVar <> "[__ov_n-1]; " <> names.nonEmptyVar <> " = true }"
          else if plan.alwaysPops then
            "if __ov_n := len(" <> names.ovVar <> "); __ov_n > 0 { " <> names.topVar <> " = " <> names.ovVar <> "[__ov_n-1]; " <> names.ovVar <> " = " <> names.ovVar <> "[:__ov_n-1]; " <> names.nonEmptyVar <> " = true } else if " <> names.baseVar <> " != nil { " <> names.topVar <> " = " <> names.baseVar <> ".V0; " <> names.baseVar <> " = " <> names.baseVar <> ".V1; " <> names.nonEmptyVar <> " = true }"
          else
            "if __ov_n := len(" <> names.ovVar <> "); __ov_n > 0 { " <> names.topVar <> " = " <> names.ovVar <> "[__ov_n-1]; " <> names.nonEmptyVar <> " = true; " <> names.fromOvVar <> " = true } else if " <> names.baseVar <> " != nil { " <> names.topVar <> " = " <> names.baseVar <> ".V0; " <> names.nonEmptyVar <> " = true }"
      in
        [ rawGo ("var " <> names.topVar <> " " <> iv.elemTyStr)
        , rawGo (names.nonEmptyVar <> " := false")
        ]
        <> (if needFrom then [ rawGo (names.fromOvVar <> " := false") ] else [])
        <> [ rawGo bodyStmt
           , rawGo ("_ = " <> names.topVar)
           , rawGo ("_ = " <> names.nonEmptyVar)
           ]
        <> (if needFrom then [ rawGo ("_ = " <> names.fromOvVar) ] else [])
    ModeTag1 v0TyStr ctorMap ->
      let
        caseArms = String.joinWith "\n" $ map
          (\c -> "case " <> c.tagStr <> ":\n" <> names.tagVar <> " = " <> c.tagStr <> "\n" <> names.v0Var <> " = (*" <> c.structType <> ")(__ov_raw.UnsafePtr).V0")
          (Array.fromFoldable (Map.values ctorMap))
        ovPopLine =
          if plan.alwaysPops then names.ovVar <> " = " <> names.ovVar <> "[:__ov_n-1]\n"
          else if baseIsNil then ""
          else names.fromOvVar <> " = true\n"
        basePopLine = if plan.alwaysPops then names.baseVar <> " = " <> names.baseVar <> ".V1\n" else ""
        needFrom = not plan.alwaysPops && not baseIsNil
        fromDecl = if needFrom then [ rawGo (names.fromOvVar <> " := false") ] else []
        fromUse = if needFrom then [ rawGo ("_ = " <> names.fromOvVar) ] else []
        baseElse =
          if baseIsNil then "}"
          else
            "} else if " <> names.baseVar <> " != nil {\n"
            <> "__ov_raw := " <> names.baseVar <> ".V0\n"
            <> basePopLine
            <> "if __ov_raw.Type == 9 {\n"
            <> "switch __ov_raw.IntVal {\n"
            <> caseArms <> "\n"
            <> "default:\n" <> names.tagVar <> " = __ov_raw.IntVal\n"
            <> "}\n"
            <> "} else {\n" <> names.tagVar <> " = -1\n}\n"
            <> names.nonEmptyVar <> " = true\n"
            <> "}"
      in
        [ rawGo ("var " <> names.tagVar <> " int64")
        , rawGo ("var " <> names.v0Var <> " " <> v0TyStr)
        , rawGo (names.nonEmptyVar <> " := false")
        ]
        <> fromDecl
        <> [ rawGo ("if __ov_n := len(" <> names.ovVar <> "); __ov_n > 0 {\n"
            <> "__ov_top := " <> names.ovVar <> "[__ov_n-1]\n"
            <> ovPopLine
            <> names.tagVar <> " = __ov_top.tag\n"
            <> names.v0Var <> " = __ov_top.v0\n"
            <> names.nonEmptyVar <> " = true\n"
            <> baseElse)
        , rawGo ("_ = " <> names.tagVar)
        , rawGo ("_ = " <> names.v0Var)
        , rawGo ("_ = " <> names.nonEmptyVar)
        ]
        <> fromUse

emitLifoPush :: LifoRewriteCtx -> GoExpr -> GoExpr
emitLifoPush ctx elemExpr = case ctx.plan.mode of
  ModePlain ->
    GoMutate ctx.names.ovVar (GoCall (GoVar "append") [ GoVar ctx.names.ovVar, rewriteLifoExpr ctx elemExpr ])
  ModeTag1 v0TyStr _ -> case elemExpr of
    GoBoxStructPointer tagStr (GoConstructor _ _ _ [ payload ]) ->
      GoMutate ctx.names.ovVar (GoCall (GoVar "append")
        [ GoVar ctx.names.ovVar
        , rawGo (tag1ElemType v0TyStr <> "{" <> tagStr <> ", " <> printGoExpr (rewriteLifoExpr ctx payload) <> "}")
        ])
    _ ->
      GoMutate ctx.names.ovVar (GoCall (GoVar "append")
        [ GoVar ctx.names.ovVar
        , rawGo (tag1ElemType v0TyStr <> "{tag: -1}")
        ])

rewriteLifoPushUpdate :: LifoRewriteCtx -> GoExpr -> Array GoExpr
rewriteLifoPushUpdate ctx = case _ of
  GoVar x | x == ctx.iv.varName -> []
  GoConstructorAccess (GoVar x) sym _ 1 true | x == ctx.iv.varName && sym.name == ctx.iv.consCtorName ->
    ctx.popStmts
  rhs -> case peelConsChain ctx.iv.consCtorName ctx.iv.varName rhs of
    Just chain ->
      (case chain.base of
        PushOnTail -> ctx.popStmts
        PushOnWhole -> [])
        <> map (emitLifoPush ctx) chain.elems
    Nothing -> case rhs of
      GoCall (GoFuncLit [] iifeStmts (GoVar resVar) _) [] ->
        [ GoBlock (rewritePushIifeStmts resVar iifeStmts) ]
      other ->
        [ GoMutate ctx.iv.loopName (rewriteLifoExpr ctx other) ]
  where
  rewritePushIifeStmts :: String -> Array GoExpr -> Array GoExpr
  rewritePushIifeStmts resVar = Array.concatMap goS
    where
    goS = case _ of
      GoAssign k e | k == resVar ->
        case peelConsChain ctx.iv.consCtorName ctx.iv.varName e of
          Just chain ->
            (case chain.base of
              PushOnTail -> ctx.popStmts
              PushOnWhole -> [])
              <> map (emitLifoPush ctx) chain.elems
          Nothing -> []
      GoAssign k e -> [ GoAssign k (rewriteLifoExpr ctx e) ]
      GoMutate "_" (GoVar x) | x == resVar -> []
      GoMutate "_" e -> [ GoMutate "_" (rewriteLifoExpr ctx e) ]
      GoIfElse cond y n -> [ GoIfElse (rewriteLifoExpr ctx cond) (rewritePushIifeStmts resVar y) (rewritePushIifeStmts resVar n) ]
      GoForRange header inner -> [ GoForRange header (rewriteLoopInner resVar Nothing inner) ]
      other -> [ rewriteLifoExpr ctx other ]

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
        st { out = Array.snoc st.out (GoAssign k (rewriteLifoExpr ctx e)) }
      GoMutate target (GoConstructor _ sym _ [ elemExpr, _ ])
        | target == resVar && sym.name == ctx.iv.consCtorName ->
            st { out = Array.snoc st.out (emitLifoPush ctx elemExpr) }
      other ->
        st { out = Array.snoc st.out (rewriteLifoExpr ctx other) }

rewriteLifoStmts :: LifoRewriteCtx -> Array GoExpr -> Array GoExpr
rewriteLifoStmts ctx = Array.concatMap (rewriteLifoStmt ctx)

rewriteLifoStmt :: LifoRewriteCtx -> GoExpr -> Array GoExpr
rewriteLifoStmt ctx = case _ of
  GoRaw { text } ->
    if text == ctx.names.iterDeclText then ctx.peekStmts
    else if text == ctx.names.iterUseText || text == ctx.names.loopUseText then []
    else if isJust (parseTagDecl ctx.iv.varName ctx.names.headDeclSuffix text) || isTagVarUse ctx.plan.tagVars text then
      case ctx.plan.mode of
        ModeTag1 _ _ -> []
        ModePlain -> [ rawGo (String.replaceAll (Pattern ("(" <> ctx.iv.varName <> ").V0")) (Replacement ctx.names.topVar) text) ]
    else [ rewriteLifoRaw ctx text ]
  GoMutate target rhs | target == ctx.iv.loopName ->
    rewriteLifoPushUpdate ctx rhs
  GoMutate target rhs ->
    [ GoMutate target (rewriteLifoExpr ctx rhs) ]
  GoAssign target rhs ->
    [ GoAssign target (rewriteLifoExpr ctx rhs) ]
  GoReturn rhs ->
    [ GoReturn (rewriteLifoExpr ctx rhs) ]
  GoBlock inner ->
    [ GoBlock (rewriteLifoStmts ctx inner) ]
  GoIfElse cond yes no ->
    [ GoIfElse (rewriteLifoExpr ctx cond) (rewriteLifoStmts ctx yes) (rewriteLifoStmts ctx no) ]
  GoForRange header inner ->
    [ GoForRange header (rewriteLifoStmts ctx inner) ]
  other ->
    [ rewriteLifoExpr ctx other ]

rewriteLifoRaw :: LifoRewriteCtx -> String -> GoExpr
rewriteLifoRaw ctx text =
  if text == ctx.names.nonEmptyRaw then
    if ctx.lazyPeek then rawGo ("(len(" <> ctx.names.ovVar <> ") > 0)") else GoVar ctx.names.nonEmptyVar
  else if text == ctx.names.emptyRaw then
    if ctx.lazyPeek then rawGo ("(len(" <> ctx.names.ovVar <> ") == 0)") else rawGo ("(!" <> ctx.names.nonEmptyVar <> ")")
  else case ctx.plan.mode, parseTagVarTest ctx.plan.tagVars text of
    ModeTag1 _ _, Just { tagHash } -> rawGo ("(" <> ctx.names.tagVar <> " == " <> tagHash <> ")")
    _, _ -> rawGo text

rewriteLifoExpr :: LifoRewriteCtx -> GoExpr -> GoExpr
rewriteLifoExpr ctx = case _ of
  GoRaw { text } -> rewriteLifoRaw ctx text
  GoConstructorAccess (GoConstructorAccess (GoVar x) consSym _ 0 true) ctorSym ctorTys 0 false
    | x == ctx.iv.varName && consSym.name == ctx.iv.consCtorName ->
        case ctx.plan.mode of
          ModeTag1 _ _ -> GoVar ctx.names.v0Var
          ModePlain -> GoConstructorAccess ctx.topExpr ctorSym ctorTys 0 false
  GoConstructorAccess (GoVar x) consSym _ 0 true
    | x == ctx.iv.varName && consSym.name == ctx.iv.consCtorName ->
        ctx.topExpr
  GoBlock inner -> GoBlock (rewriteLifoStmts ctx inner)
  GoIfElse c y n -> GoIfElse (rewriteLifoExpr ctx c) (rewriteLifoStmts ctx y) (rewriteLifoStmts ctx n)
  GoForRange h inner -> GoForRange h (rewriteLifoStmts ctx inner)
  GoFuncBlock ps body rt -> GoFuncBlock ps (rewriteLifoStmts ctx body) rt
  GoFuncLit ps body ret rt -> GoFuncLit ps (rewriteLifoStmts ctx body) (rewriteLifoExpr ctx ret) rt
  e@(GoFor _ _) -> e
  other -> mapGoExprChildren (rewriteLifoExpr ctx) other

isDigits :: String -> Boolean
isDigits s =
  String.length s > 0 && Array.all (\c -> c >= "0" && c <= "9") (String.split (Pattern "") s)

module Gopurs.Opt.Linear.OwnedListLoops
  ( optimizeDecls
  , optimizeExpr
  , versionAsciiLoops
  ) where

import Prelude

import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CodeUnits
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.GoTypes (structFieldGoType)
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- | General ownership and non-escaping worklist optimizations for TCO loops
-- | over singly-linked `Data.List.Types.Cons` pointer lists:
-- |
-- | 1. Owned in-place `Data.List.reverse`:
-- |    When a TCO loop parameter `acc` of type `*Cons[T]` is initialized to
-- |    `nil`, updated exclusively by prepending freshly allocated `Cons` nodes
-- |    onto `acc` (or leaving `acc` unchanged), and never escapes except as the
-- |    sole argument of `___gopurs_list_reverse_*(acc)` on non-continuing loop
-- |    exit paths, rewrite the allocating copy-reverse call to an in-place
-- |    pointer reversal loop (0 bytes allocated, 0 element copies).
-- |
-- | 2. Non-escaping LIFO `List` worklist overlay stack:
-- |    When a TCO loop parameter `stk` of type `*Cons[T]` never escapes the
-- |    loop and is only checked for nil, read at head `(stk).V0`, popped to
-- |    `(stk).V1`, or extended by pushing fresh `Cons` chains (including
-- |    `foldr` loops pushing onto `(stk).V1` or `stk`), lower `stk` to a
-- |    stack-buffered overlay slice `var __ov_buf [64]E` + read-only base
-- |    pointer `__base` (0 `Cons` heap allocations while overlay depth <= 64).
-- |    When `T == gopurs_runtime.Value` and every push/match exclusively uses
-- |    1-field boxed sum constructors (`GoBoxStructPointer tag (&Ctor{v0})`),
-- |    unbox the overlay elements directly into `struct{ tag int64; v0 Value }`,
-- |    eliminating all ephemeral sum-wrapper heap allocations as well.

type ConsStructCatalog =
  { mono :: Map String { ctorName :: String, elemTyStr :: String }
  , poly :: Array { prefix :: String, ctorName :: String }
  }

defaultConsStructCatalog :: ConsStructCatalog
defaultConsStructCatalog =
  { mono: Map.empty
  , poly: [ { prefix: "*Constructor_Data_List_Types_Cons[", ctorName: "Constructor_Data_List_Types_Cons" } ]
  }

collectConsStructCatalog :: Array GoDecl -> ConsStructCatalog
collectConsStructCatalog = foldl step defaultConsStructCatalog
  where
  step cat = case _ of
    GoStructDecl { name, typeParams, fields } ->
      let
        payloadFields = case Array.uncons fields of
          Just { head: Tuple "Rc" _, tail } -> tail
          _ -> fields
      in case typeParams, payloadFields of
        [], [ Tuple "V0" elemTy, Tuple "V1" tailTy ]
          | goTypeToStr tailTy == "*" <> name.name ->
              cat { mono = Map.insert ("*" <> name.name) { ctorName: name.name, elemTyStr: goTypeToStr elemTy } cat.mono }
        [ Tuple tp _ ], [ Tuple "V0" (TypeGenericParam tp'), Tuple "V1" tailTy ]
          | tp == tp' && goTypeToStr tailTy == "*" <> name.name <> "[" <> tp <> "]" ->
              cat { poly = Array.snoc cat.poly { prefix: "*" <> name.name <> "[", ctorName: name.name } }
        _, _ -> cat
    _ -> cat

matchConsPtrType :: ConsStructCatalog -> String -> Maybe { ctorName :: String, elemTyStr :: String }
matchConsPtrType cat tyStr = case Map.lookup tyStr cat.mono of
  Just info -> Just info
  Nothing -> Array.findMap
    (\entry -> do
      inner <- String.stripPrefix (Pattern entry.prefix) tyStr
      elemTyStr <- String.stripSuffix (Pattern "]") inner
      Just { ctorName: entry.ctorName, elemTyStr })
    cat.poly

optimizeDecls :: CodegenMetadata -> Array GoDecl -> Array GoDecl
optimizeDecls metadata decls =
  let
    consCatalog = collectConsStructCatalog decls
    fifoPopHelpers = collectFifoPopHelpers decls
    analyzed = map (optimizeDeclWithAscii metadata consCatalog fifoPopHelpers) decls
  in
    propagateAsciiDecls analyzed

type AsciiHoistResult =
  { hoistParams :: Array String
  , knownAscii :: Map String String
  , preamble :: Array GoExpr
  , bodyNoPreamble :: GoExpr
  }

type AnalyzedDecl =
  { decl :: GoDecl
  , ascii :: Maybe
      { name :: GoSymbol
      , params :: Array (Tuple String GoType)
      , result :: GoType
      , hoisted :: AsciiHoistResult
      }
  }

optimizeDeclWithAscii :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> GoDecl -> AnalyzedDecl
optimizeDeclWithAscii metadata consCatalog fifoPopHelpers = case _ of
  GoFunctionDecl fn ->
    let
      body1 = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty fn.body
      hoisted = hoistStringIsASCIIWithInfo fn.params body1
      finalBody =
        if Array.null hoisted.hoistParams then hoisted.bodyNoPreamble
        else prependStmts hoisted.preamble hoisted.bodyNoPreamble
    in
      { decl: GoFunctionDecl (fn { body = finalBody })
      , ascii:
          if Array.null hoisted.hoistParams then Nothing
          else Just { name: fn.name, params: fn.params, result: fn.result, hoisted }
      }
  GoCachedValue binding ->
    { decl: GoCachedValue (binding { expression = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty binding.expression })
    , ascii: Nothing
    }
  other ->
    { decl: other, ascii: Nothing }

prependStmts :: Array GoExpr -> GoExpr -> GoExpr
prependStmts prefix = case _ of
  GoBlock stmts -> GoBlock (prefix <> stmts)
  other -> GoBlock (prefix <> [ other ])

optimizeExpr :: CodegenMetadata -> GoExpr -> GoExpr
optimizeExpr metadata = optimizeExprWithInits metadata defaultConsStructCatalog Map.empty Map.empty

type NilInitInfo = { consPtrTyStr :: String }

optimizeExprWithInits :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> GoExpr -> GoExpr
optimizeExprWithInits metadata consCatalog fifoPopHelpers outerNilInits = go
  where
  go = case _ of
    GoBlock stmts ->
      GoBlock (optimizeBlockStmts metadata consCatalog fifoPopHelpers outerNilInits stmts)
    GoFor label stmts ->
      optimizeLoop metadata consCatalog fifoPopHelpers outerNilInits label stmts
    GoIfElse c y n ->
      GoIfElse (go c) (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty y) (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty n)
    GoForRange h inner ->
      GoForRange h (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty inner)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector e f -> GoSelector (go e) f
    GoFuncBlock ps body rt -> GoFuncBlock ps (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty body) rt
    GoFuncLit ps body ret rt -> GoFuncLit ps (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty body) (go ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
    GoConstructorDict tag args -> GoConstructorDict tag (map go args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateDict orig props -> GoRecordUpdateDict (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateStatic orig sz u1 u2 ->
      GoRecordUpdateStatic (go orig) sz
        (map (\(Tuple k v) -> Tuple k (go v)) u1)
        (map (\(Tuple k v) -> Tuple k (go v)) u2)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go e) sz idx
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) binds) (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

optimizeBlockStmts :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> Array GoExpr -> Array GoExpr
optimizeBlockStmts metadata consCatalog fifoPopHelpers initialNilInits stmts =
  fuseOrdMapSingletonInits ((foldl step { nilInits: initialNilInits, out: [] } stmts).out)
  where
  step acc stmt = case stmt of
    GoMutate lhs rhs ->
      let
        rhs' = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty rhs
        nilInits' = case parseNilLoopInit consCatalog lhs rhs' of
          Just (Tuple lpName info) -> Map.insert lpName info acc.nilInits
          Nothing -> case parseVarDeclName lhs of
            Just name -> Map.delete name acc.nilInits
            Nothing -> Map.delete lhs acc.nilInits
      in
        { nilInits: nilInits', out: Array.snoc acc.out (GoMutate lhs rhs') }
    GoFor label bodyStmts ->
      let
        -- Only allow in-place reverse when the loop variable is not read after the loop.
        afterIdx = Array.length acc.out + 1
        afterStmts = Array.drop afterIdx stmts
        safeInits = Map.filterWithKey (\lpName _ -> not (stmtsMentionIdent lpName afterStmts)) acc.nilInits
        opt = optimizeLoop metadata consCatalog fifoPopHelpers safeInits label bodyStmts
      in
        { nilInits: Map.empty, out: Array.snoc acc.out opt }
    other ->
      let
        afterIdx = Array.length acc.out + 1
        afterStmts = Array.drop afterIdx stmts
        safeInits = Map.filterWithKey (\lpName _ -> not (stmtsMentionIdent lpName afterStmts)) acc.nilInits
      in
        { nilInits: acc.nilInits, out: Array.snoc acc.out (optimizeExprWithInits metadata consCatalog fifoPopHelpers safeInits other) }

parseVarDeclName :: String -> Maybe String
parseVarDeclName lhs = do
  rest <- String.stripPrefix (Pattern "var ") lhs
  idx <- String.indexOf (Pattern " ") rest
  Just (String.take idx rest)

parseNilLoopInit :: ConsStructCatalog -> String -> GoExpr -> Maybe (Tuple String NilInitInfo)
parseNilLoopInit consCatalog lhs rhs = do
  rest <- String.stripPrefix (Pattern "var ") lhs
  idx <- String.indexOf (Pattern " ") rest
  let lpName = String.take idx rest
  let tyStr = String.trim (String.drop (idx + 1) rest)
  _ <- String.stripSuffix (Pattern "_loop") lpName
  _ <- matchConsPtrType consCatalog tyStr
  if isNilPtrExpr tyStr rhs then
    Just (Tuple lpName { consPtrTyStr: tyStr })
  else
    Nothing

isNilPtrExpr :: String -> GoExpr -> Boolean
isNilPtrExpr tyStr = case _ of
  GoRaw { text } ->
    text == "nil" || text == "(" <> tyStr <> ")(nil)"
  _ -> false

isNilConsExpr :: GoExpr -> Boolean
isNilConsExpr = case _ of
  GoRaw { text } ->
    text == "nil"
      || (String.indexOf (Pattern "(*Constructor_Data_List_Types_Cons[") text == Just 0
          && String.stripSuffix (Pattern ")(nil)") text /= Nothing)
  _ -> false

extractConsElemType :: String -> Maybe String
extractConsElemType tyStr = do
  inner <- String.stripPrefix (Pattern "*Constructor_Data_List_Types_Cons[") tyStr
  String.stripSuffix (Pattern "]") inner

-- ---- Loop-level orchestration ----

type IterVar =
  { varName :: String
  , loopName :: String
  , consPtrTyStr :: String
  , consCtorName :: String
  , elemTyStr :: String
  }

parseIterBinding :: ConsStructCatalog -> GoExpr -> Maybe IterVar
parseIterBinding consCatalog = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    tyStr <- String.stripSuffix (Pattern suffix) afterVar
    { ctorName, elemTyStr } <- matchConsPtrType consCatalog tyStr
    Just { varName, loopName: varName <> "_loop", consPtrTyStr: tyStr, consCtorName: ctorName, elemTyStr }
  _ -> Nothing

optimizeLoop :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> String -> Array GoExpr -> GoExpr
optimizeLoop metadata consCatalog fifoPopHelpers nilInits label rawStmts =
  let
    -- First recursively optimize any nested loops inside non-loop blocks/closures.
    stmts0 = map (\s -> case s of
      GoFor _ _ -> optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty s
      _ -> s) rawStmts
    iterVars = Array.mapMaybe (parseIterBinding consCatalog) (Array.take 24 stmts0)
    queueVars = Array.mapMaybe parseQueueIterBinding (Array.take 24 stmts0)
    -- Pass 1: Owned in-place List.reverse on nil-initialized accumulator lists.
    stmts1 = foldl (applyOwnedReverse nilInits label) stmts0 iterVars
    -- Pass 2: Non-escaping LIFO worklist overlay stack.
    res2 = foldl (applyLifoOverlay metadata nilInits label) { preDecls: [], stmts: stmts1 } iterVars
    -- Pass 3: Non-escaping 2-list FIFO queue ring buffer.
    res3 = foldl (applyFifoQueueRingBuffer fifoPopHelpers) res2 queueVars
    -- Pass 4: Eliminate dead record foldl accumulators left behind by linear tx / worklist passes.
    stmts4 = eliminateDeadFoldlAccs res3.stmts
  in
    if Array.null res3.preDecls then
      GoFor label stmts4
    else
      GoBlock (res3.preDecls <> [ GoFor label stmts4 ])

-- ============================================================================
-- Pass 1: Owned In-Place List.reverse
-- ============================================================================

applyOwnedReverse :: Map String NilInitInfo -> String -> Array GoExpr -> IterVar -> Array GoExpr
applyOwnedReverse nilInits label stmts iv =
  if iv.consCtorName /= "Constructor_Data_List_Types_Cons" then stmts
  else case Map.lookup iv.loopName nilInits of
    Nothing -> stmts
    Just _ ->
      if isOwnedConsAcc label iv stmts && hasReverseCall iv.varName stmts then
        rewriteReverseCalls iv stmts
      else
        stmts

isOwnedConsAcc :: String -> IterVar -> Array GoExpr -> Boolean
isOwnedConsAcc label iv stmts =
  let
    v = iv.varName
    lp = iv.loopName
    iterDeclText = "var " <> v <> " " <> iv.consPtrTyStr <> " = " <> lp
    iterUseText = "_ = " <> v
    loopUseText = "_ = " <> lp

    checkStmts :: Boolean -> Array GoExpr -> Boolean
    checkStmts canContinue xs =
      let
        canReachLaterContinue i =
          goTail (Array.drop (i + 1) xs)
        goTail tail = case Array.uncons tail of
          Nothing -> canContinue
          Just { head, tail: rest } ->
            if isUnconditionalExit head then false
            else if exprHasContinue label head then true
            else goTail rest
      in
        Array.all identity (Array.mapWithIndex (\i s -> checkStmt (canReachLaterContinue i) s) xs)

    isUnconditionalExit = case _ of
      GoReturn _ -> true
      GoRaw { text } -> String.indexOf (Pattern "goto ") (String.trim text) == Just 0
      _ -> false

    checkStmt :: Boolean -> GoExpr -> Boolean
    checkStmt canContinue = case _ of
      GoRaw { text } ->
        text == iterDeclText || text == iterUseText || text == loopUseText
          || (not (containsIdent v text) && not (containsIdent lp text))
      GoMutate target rhs | target == lp ->
        isValidAccUpdate rhs
      GoMutate target rhs ->
        not (containsIdent v target) && not (containsIdent lp target) && checkExpr canContinue rhs
      GoAssign target rhs ->
        target /= v && target /= lp && checkExpr canContinue rhs
      GoReturn rhs ->
        -- Return exits the function immediately, so acc is dead after reverse.
        checkExpr false rhs
      GoBlock inner ->
        checkStmts canContinue inner
      GoIfElse cond yes no ->
        not (exprMentions v cond) && not (exprMentions lp cond)
          && checkStmts canContinue yes
          && checkStmts canContinue no
      GoForRange header inner ->
        not (containsIdent v header) && not (containsIdent lp header)
          && checkStmts true inner
      GoFor _ inner ->
        not (stmtsMentionIdent v inner) && not (stmtsMentionIdent lp inner)
      other ->
        not (exprMentions v other) && not (exprMentions lp other)

    isValidAccUpdate = case _ of
      GoVar x -> x == v
      GoConstructor _ sym _ [ headExpr, GoVar tailVar ]
        | sym.name == "Constructor_Data_List_Types_Cons" && tailVar == v ->
            not (exprMentions v headExpr) && not (exprMentions lp headExpr)
      _ -> false

    checkExpr :: Boolean -> GoExpr -> Boolean
    checkExpr canContinue e = case e of
      GoCall (GoRef (SymbolReference sym)) [ GoVar arg ]
        | arg == v && isListReverseSym sym.name ->
            not canContinue
      _ -> not (exprMentions v e) && not (exprMentions lp e)
  in
    checkStmts false stmts

isListReverseSym :: String -> Boolean
isListReverseSym name = String.contains (Pattern "___gopurs_list_reverse_") name

hasReverseCall :: String -> Array GoExpr -> Boolean
hasReverseCall v = Array.any go
  where
  go = case _ of
    GoCall (GoRef (SymbolReference sym)) [ GoVar arg ] | arg == v && isListReverseSym sym.name -> true
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    _ -> false

rewriteReverseCalls :: IterVar -> Array GoExpr -> Array GoExpr
rewriteReverseCalls iv = map go
  where
  v = iv.varName
  ty = iv.consPtrTyStr
  inPlaceRev = rawGo
    ("func(_cur " <> ty <> ") " <> ty <> " {\n"
      <> "var _prev " <> ty <> "\n"
      <> "for _cur != nil {\n"
      <> "_next := _cur.V1\n"
      <> "_cur.V1 = _prev\n"
      <> "_prev = _cur\n"
      <> "_cur = _next\n"
      <> "}\n"
      <> "return _prev\n"
      <> "}(" <> v <> ")")
  go = case _ of
    GoCall (GoRef (SymbolReference sym)) [ GoVar arg ] | arg == v && isListReverseSym sym.name ->
      inPlaceRev
    GoBlock inner -> GoBlock (map go inner)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    other -> other

-- ============================================================================
-- Pass 2: Non-Escaping LIFO List Worklist Overlay Stack
-- ============================================================================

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

-- ---- Rewriter for Pass 2 ----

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

-- ---- Small pure AST utilities ----

exprHasContinue :: String -> GoExpr -> Boolean
exprHasContinue label = go
  where
  needle = Pattern ("continue " <> label)
  go = case _ of
    GoContinue target -> target == label
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoRaw { text } -> String.contains needle text
    _ -> false

stmtsMentionIdent :: String -> Array GoExpr -> Boolean
stmtsMentionIdent name = Array.any (exprMentions name)

exprMentions :: String -> GoExpr -> Boolean
exprMentions name = go
  where
  go = case _ of
    GoVar v -> v == name
    GoRef (LocalReference v) -> v == name
    GoRaw { text } -> containsIdent name text
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoBlock inner -> Array.any go inner
    GoReturn e -> go e
    GoAssign k e -> k == name || go e
    GoMutate k e -> containsIdent name k || go e
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> containsIdent name h || Array.any go inner
    GoFuncBlock _ body _ -> Array.any go body
    GoFuncLit _ body ret _ -> Array.any go body || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateDict orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateStatic orig _ u1 u2 -> go orig || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b body -> k == name || go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c b) -> go c || go b) bs || go d
    _ -> false

containsIdent :: String -> String -> Boolean
containsIdent name text = go 0
  where
  nLen = String.length name
  tLen = String.length text
  pat = Pattern name
  go pos =
    if pos >= tLen then false
    else case String.indexOf pat (String.drop pos text) of
      Nothing -> false
      Just rel ->
        let
          start = pos + rel
          end = start + nLen
          leftOk = start == 0 || not (isIdentChar (String.take 1 (String.drop (start - 1) text)))
          rightOk = end >= tLen || not (isIdentChar (String.take 1 (String.drop end text)))
        in
          if leftOk && rightOk then true
          else go (start + 1)

isIdentChar :: String -> Boolean
isIdentChar ch =
  (ch >= "a" && ch <= "z")
    || (ch >= "A" && ch <= "Z")
    || (ch >= "0" && ch <= "9")
    || ch == "_"

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  String.length s > 0 && Array.all isIdentChar (String.split (Pattern "") s)

isDigits :: String -> Boolean
isDigits s =
  String.length s > 0 && Array.all (\c -> c >= "0" && c <= "9") (String.split (Pattern "") s)

-- ============================================================================
-- Pass 3: Non-Escaping 2-List FIFO Queue Ring Buffer
-- ============================================================================

type QueueIterVar =
  { varName :: String
  , loopName :: String
  , structTyStr :: String
  , fieldA :: String -- unprefixed PureScript field name (e.g. "back")
  , fieldB :: String -- unprefixed PureScript field name (e.g. "front")
  , consPtrTyStr :: String
  , elemTyStr :: String
  }

parseQueueIterBinding :: GoExpr -> Maybe QueueIterVar
parseQueueIterBinding = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    structTyStr <- String.stripSuffix (Pattern suffix) afterVar
    body <- String.stripPrefix (Pattern "struct{") structTyStr >>= String.stripSuffix (Pattern "}")
    let
      lines = Array.filter (\l -> String.length l > 0) (map String.trim (String.split (Pattern "\n") body))
    Tuple line0 line1 <- case lines of
      [ l0, l1 ] -> Just (Tuple l0 l1)
      _ -> Nothing
    Tuple f0 ty0 <- parseStructFieldLine line0
    Tuple f1 ty1 <- parseStructFieldLine line1
    if ty0 /= ty1 then Nothing
    else do
      elemTyStr <- extractConsElemType ty0
      Just
        { varName
        , loopName: varName <> "_loop"
        , structTyStr
        , fieldA: f0
        , fieldB: f1
        , consPtrTyStr: ty0
        , elemTyStr
        }
  _ -> Nothing

parseStructFieldLine :: String -> Maybe (Tuple String String)
parseStructFieldLine line = do
  spIdx <- String.indexOf (Pattern " ") line
  let goField = String.take spIdx line
  let tyStr = String.trim (String.drop (spIdx + 1) line)
  psField <- String.stripPrefix (Pattern "P_") goField
  if isSimpleIdent psField then Just (Tuple psField tyStr) else Nothing

data QueueElemMode
  = QModePlain String
  | QModeTuple2 String String -- T0, T1 scalar types for *Constructor_Data_Tuple_Tuple[T0, T1]

data PopSource
  = PopInlineFront
  | PopInlineRev String
  | PopHelperRes String

type FifoPopHelper =
  { frontField :: String
  , backField :: String
  , returnsUnboxedTuple2 :: Boolean
  }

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

flattenGoBlocks :: Array GoExpr -> Array GoExpr
flattenGoBlocks = Array.concatMap go
  where
  go = case _ of
    GoBlock inner -> flattenGoBlocks inner
    other -> [ other ]

applyFifoQueueRingBuffer
  :: Map String FifoPopHelper
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
  -> QueueIterVar
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
applyFifoQueueRingBuffer fifoPopHelpers acc qv =
  let flatStmts = flattenGoBlocks acc.stmts
  in case matchFifoQueueLoop qv flatStmts of
    Just m ->
      let rewritten = rewriteFifoQueueLoop qv m
      in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
    Nothing -> case matchFifoPopHelperLoop fifoPopHelpers qv flatStmts of
      Just m ->
        let rewritten = rewriteFifoQueueLoop qv m
        in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
      Nothing -> acc

matchFifoQueueLoop :: QueueIterVar -> Array GoExpr -> Maybe QueueMatch
matchFifoQueueLoop qv stmts = do
  let
    q = qv.varName
    lp = qv.loopName
    -- Find the two consecutive queue pop blocks (either flat `rawGo "{" ... rawGo "}"`
    -- pairs emitted by ControlExprs, or structured `GoBlock` pairs).
    findPopPair idx =
      if idx >= Array.length stmts then Nothing
      else case tryPopPairAt qv stmts idx of
        Just found -> Just { idx, span: found.span, pair: found.pair }
        Nothing -> findPopPair (idx + 1)
  { idx, span, pair } <- findPopPair 0
  let
    prefixStmts = Array.take idx stmts
    trailingStmts = Array.drop (idx + span) stmts
    iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
    iterUseText = "_ = " <> q
    loopUseText = "_ = " <> lp
    -- Prefix must only contain loop header / iteration bindings and not leak q or q_loop.
    prefixSafe = Array.all (\s -> case s of
      GoRaw { text } ->
        text == iterDeclText || text == iterUseText || text == loopUseText
          || (not (containsIdent q text) && not (containsIdent lp text))
      other -> not (exprMentions q other) && not (exprMentions lp other)) prefixStmts
    -- Trailing statements (if any) must be dead/unreachable fail or not mention q/q_loop.
    trailingSafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s)) trailingStmts
    emptySafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions pair.revVar s)) pair.arm2Empty
  if not (prefixSafe && trailingSafe && emptySafe) then Nothing
  else do
    -- Validate arm1 uses q / q_loop exclusively via pop head, thread q1, push onto back, assign q_loop.
    arm1Check <- validateQueueArm qv pair.frontField pair.backField PopInlineFront pair.arm1Body
    arm2Check <- validateQueueArm qv pair.frontField pair.backField (PopInlineRev pair.revVar) pair.arm2NonEmpty
    if not (arm1Check.pushCount >= 1 && arm2Check.pushCount >= 1) then Nothing
    else if not (alphaEqQueueArms qv pair.frontField pair.backField pair.revVar pair.arm1Body pair.arm2NonEmpty) then Nothing
    else
      let
        elemMode = case parseScalarTuple2Ptr qv.elemTyStr of
          Just (Tuple t0 t1) | arm1Check.tuple2Ok && arm2Check.tuple2Ok ->
            QModeTuple2 t0 t1
          _ ->
            QModePlain qv.elemTyStr
      in
        Just
          { frontField: pair.frontField
          , backField: pair.backField
          , prefixStmts
          , arm1Body: pair.arm1Body
          , arm2NonEmpty: pair.arm2NonEmpty
          , arm2Empty: pair.arm2Empty
          , popSrc: PopInlineFront
          , elemMode
          , trailingStmts
          }

tryPopPairAt
  :: QueueIterVar
  -> Array GoExpr
  -> Int
  -> Maybe { span :: Int, pair :: { frontField :: String, backField :: String, arm1Body :: Array GoExpr, revVar :: String, arm2NonEmpty :: Array GoExpr, arm2Empty :: Array GoExpr } }
tryPopPairAt qv stmts idx =
  case Array.slice idx (idx + 10) stmts of
    [ GoRaw l1, GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [], GoRaw r1
    , GoRaw l2, GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [], GoRaw r2
    ] | l1.text == "{" && r1.text == "}" && l2.text == "{" && r2.text == "}" -> do
        { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenGoBlocks arm2Outer)
        matchPopPairFields qv d1.text u1.text c1.text (flattenGoBlocks arm1) d2.text u2.text c2.text revVar revCall cRev (flattenGoBlocks arm2NonEmpty) (flattenGoBlocks arm2Empty)
          <#> \pair -> { span: 10, pair }
    _ ->
      case Array.index stmts idx, Array.index stmts (idx + 1) of
        Just (GoBlock [ GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [] ]),
        Just (GoBlock [ GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [] ]) -> do
          { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenGoBlocks arm2Outer)
          matchPopPairFields qv d1.text u1.text c1.text (flattenGoBlocks arm1) d2.text u2.text c2.text revVar revCall cRev (flattenGoBlocks arm2NonEmpty) (flattenGoBlocks arm2Empty)
            <#> \pair -> { span: 2, pair }
        _, _ -> Nothing
  where
  extractRevBranch xs = case Array.uncons xs of
    Just { head: GoAssign revVar revCall, tail: rest0 } ->
      let
        rest1 = case Array.uncons rest0 of
          Just { head: u, tail } | isIgnorableBlankUse revVar u -> tail
          _ -> rest0
      in case rest1 of
        [ GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty ] ->
          Just { revVar, revCall, cRev: cRev.text, arm2NonEmpty, arm2Empty }
        [ GoRaw declInner, GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty, GoMutate outerTmp (GoVar innerTmp), GoRaw gotoStmt ]
          | parseVarDeclName declInner.text == Just innerTmp
          , String.indexOf (Pattern "goto ") gotoStmt.text == Just 0 ->
            Just
              { revVar, revCall, cRev: cRev.text, arm2NonEmpty
              , arm2Empty: [ GoRaw declInner ] <> arm2Empty <> [ GoMutate outerTmp (GoVar innerTmp), GoRaw gotoStmt ]
              }
        [ GoRaw declInner, GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty, GoReturn (GoVar innerTmp) ]
          | parseVarDeclName declInner.text == Just innerTmp ->
            Just
              { revVar, revCall, cRev: cRev.text, arm2NonEmpty
              , arm2Empty: [ GoRaw declInner ] <> arm2Empty <> [ GoReturn (GoVar innerTmp) ]
              }
        _ -> Nothing
    _ -> Nothing

matchPopPairFields
  :: QueueIterVar
  -> String -> String -> String -> Array GoExpr
  -> String -> String -> String -> String -> GoExpr -> String -> Array GoExpr -> Array GoExpr
  -> Maybe { frontField :: String, backField :: String, arm1Body :: Array GoExpr, revVar :: String, arm2NonEmpty :: Array GoExpr, arm2Empty :: Array GoExpr }
matchPopPairFields qv d1 u1 c1 arm1 d2 u2 c2 revVar revCall cRev arm2NonEmpty arm2Empty = do
  Tuple t1 f1 <- parseQueueFieldTagDecl qv d1
  Tuple t2 f2 <- parseQueueFieldTagDecl qv d2
  if f1 /= f2 || u1 /= ("_ = " <> t1) || u2 /= ("_ = " <> t2) then Nothing
  else if c1 /= ("(" <> t1 <> " != nil)") || c2 /= ("(" <> t2 <> " == nil)") then Nothing
  else if cRev /= ("(" <> revVar <> " != nil)") then Nothing
  else do
    let backField = if f1 == qv.fieldA then qv.fieldB else qv.fieldA
    case revCall of
      GoCall (GoRef (SymbolReference sym)) [ GoRecordFieldAccess (GoVar qvName) bf ]
        | isListReverseSym sym.name && qvName == qv.varName && bf == backField ->
            Just { frontField: f1, backField, arm1Body: arm1, revVar, arm2NonEmpty, arm2Empty }
      _ -> Nothing

parseQueueFieldTagDecl :: QueueIterVar -> String -> Maybe (Tuple String String)
parseQueueFieldTagDecl qv text = do
  rest <- String.stripPrefix (Pattern "var ") text
  spIdx <- String.indexOf (Pattern " ") rest
  let tv = String.take spIdx rest
  let afterTv = String.drop (spIdx + 1) rest
  let mid = qv.consPtrTyStr <> " = " <> qv.varName <> ".P_"
  field <- String.stripPrefix (Pattern mid) afterTv
  if isSimpleIdent tv && (field == qv.fieldA || field == qv.fieldB) then
    Just (Tuple tv field)
  else
    Nothing

parseScalarTuple2Ptr :: String -> Maybe (Tuple String String)
parseScalarTuple2Ptr tyStr = do
  inner <- String.stripPrefix (Pattern "*Constructor_Data_Tuple_Tuple[") tyStr >>= String.stripSuffix (Pattern "]")
  commaIdx <- String.indexOf (Pattern ", ") inner
  let t0 = String.take commaIdx inner
  let t1 = String.drop (commaIdx + 2) inner
  if isSimpleScalarGoType t0 && isSimpleScalarGoType t1 then Just (Tuple t0 t1) else Nothing
  where
  isSimpleScalarGoType t = t == "int64" || t == "float64" || t == "bool" || t == "string"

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

-- Validate a queue pop arm (`arm1Body` or `arm2NonEmpty`) and confirm:
--   1. `q` / `rev` ONLY appear as `poppedHead`, `poppedQueue` (initializing a
--      local carrier IIFE or direct queue var), and `q_loop = carrier.qField`.
--   2. Inside the carrier, the ONLY mutation to the queue is pushing onto
--      `backField` via `&Cons{elem, cur.backField}`.
--   3. `q`, `q_loop`, `rev`, and the queue carrier never escape.
validateQueueArm
  :: QueueIterVar
  -> String
  -> String
  -> PopSource
  -> Array GoExpr
  -> Maybe { pushCount :: Int, tuple2Ok :: Boolean }
validateQueueArm qv frontField backField popSrc stmts =
  let
    q = qv.varName
    lp = qv.loopName
    forbidden = case popSrc of
      PopInlineRev rev -> [ q, lp, rev ]
      PopInlineFront -> [ q, lp ]
      PopHelperRes resVar -> [ q, lp, resVar ]

    mentionsAny vars expr = Array.any (\v -> exprMentions v expr) vars

    -- Check a fold/carrier IIFE `resVar := func() RecTy { ... }()` whose
    -- accumulator record holds the queue in field `qField`.
    checkCarrierIife iifeStmts resGoVar =
      let
        -- Find `resGoVar := RecTy{..., qField: poppedQueue, ...}`
        initInfo = Array.findMap (\s -> case s of
          GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
            Array.findMap (\(Tuple f val) ->
              if isPoppedQueueExpr q frontField backField popSrc val then Just f else Nothing) props
          _ -> Nothing) iifeStmts
      in case initInfo of
        Nothing -> Nothing
        Just qField ->
          let
            -- Walk iifeStmts ensuring resGoVar / accSnap / tmp vars never leak qField
            -- and every update to qField is either identity or Cons-push onto backField.
            checkIifeStmts carriers st xs = foldl (checkIifeStmt carriers) st xs

            checkIifeStmt carriers st s
              | not st.ok = st
              | otherwise = case s of
                  GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
                    foldl (\acc (Tuple f val) ->
                      if f == qField then acc
                      else checkSafeExpr acc val) st props
                  GoAssign _ (GoVar src) | Set.member src carriers ->
                    -- Handled by passing updated carrier set in GoForRange below
                    st
                  GoAssign dst rhs ->
                    if Set.member dst carriers then st { ok = false }
                    else checkSafeExpr st rhs
                  GoMutate target rhs | Set.member target carriers ->
                    checkCarrierRhs carriers st rhs
                  GoMutate "_" (GoVar _) -> st
                  GoMutate target rhs ->
                    if Array.any (\v -> containsIdent v target) (forbidden <> Array.fromFoldable carriers) then
                      st { ok = false }
                    else checkSafeExpr st rhs
                  GoForRange header inner ->
                    if Array.any (\v -> containsIdent v header) (forbidden <> Array.fromFoldable carriers) then
                      st { ok = false }
                    else
                      -- Collect carrier aliases inside the loop (`accSnap := resGoVar`, `var __tN ...`)
                      let
                        innerCarriers = foldl (\cs is -> case is of
                          GoAssign snap (GoVar src) | Set.member src cs -> Set.insert snap cs
                          GoRaw { text } -> case parseVarDeclName text of
                            Just tv -> Set.insert tv cs
                            Nothing -> cs
                          _ -> cs) carriers inner
                      in checkIifeStmts innerCarriers st inner
                  GoBlock inner -> checkIifeStmts carriers st inner
                  GoIfElse cond y n ->
                    let
                      st1 = checkSafeExpr st cond
                      st2 = checkIifeStmts carriers st1 y
                    in checkIifeStmts carriers st2 n
                  GoRaw { text } ->
                    if Array.any (\v -> containsIdent v text) forbidden then st { ok = false }
                    else if text == "{" || text == "}" || String.indexOf (Pattern "var ") text == Just 0 || String.indexOf (Pattern "goto ") text == Just 0 || String.indexOf (Pattern "end_branch_") text == Just 0 || String.indexOf (Pattern "_ = ") text == Just 0 then
                      st
                    else if Array.any (\v -> containsIdent v text) (Array.fromFoldable carriers) then
                      st { ok = false }
                    else st
                  other -> checkSafeExpr st other

            checkCarrierRhs carriers st rhs = case rhs of
              GoVar x | Set.member x carriers -> st
              GoRecordDict (TypeRecord _) props ->
                foldl (\acc (Tuple f val) ->
                  if f == qField then checkQueueFieldPush carriers acc val
                  else checkSafeExpr acc val) st props
              _ -> st { ok = false }

            checkQueueFieldPush carriers st val = case val of
              GoRecordUpdateNative _ (GoRecordFieldAccess (GoVar c) qf)
                [ Tuple bf (GoConstructor _ sym _ [ pushedElem, GoRecordFieldAccess (GoRecordFieldAccess (GoVar c2) qf2) bf2 ]) ]
                | Set.member c carriers && c2 == c && qf == qField && qf2 == qField && bf == backField && bf2 == backField && sym.name == "Constructor_Data_List_Types_Cons" ->
                    let
                      st1 = checkSafeExpr st pushedElem
                      isT2 = case pushedElem of
                        GoConstructor _ tSym _ [ _, _ ] -> tSym.name == "Constructor_Data_Tuple_Tuple"
                        _ -> false
                    in
                      st1 { pushCount = st1.pushCount + 1, tuple2Ok = st1.tuple2Ok && isT2 }
              GoRecordFieldAccess (GoVar c) qf | Set.member c carriers && qf == qField -> st
              _ -> st { ok = false }

            res = checkIifeStmts (Set.singleton resGoVar) { ok: true, pushCount: 0, tuple2Ok: true } iifeStmts
          in
            if res.ok then Just { qField, pushCount: res.pushCount, tuple2Ok: res.tuple2Ok }
            else Nothing

    checkSafeExpr :: { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean } -> GoExpr -> { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean }
    checkSafeExpr st expr
      | not st.ok = st
      | otherwise = case expr of
          -- Tuple2 projection on popped head: ((head)).V0 / .V1 or popRes.V0.V0.V0 / .V1
          GoConstructorAccess inner tSym _ idx true
            | isPoppedHeadExpr q frontField popSrc inner && tSym.name == "Constructor_Data_Tuple_Tuple" && (idx == 0 || idx == 1) ->
                st
          _ | Just (Tuple inner f) <- unwrapFieldAccess expr
            , isPoppedHeadExpr q frontField popSrc inner && (f == "V0" || f == "V1") ->
                st
          -- Plain popped head read
          _ | isPoppedHeadExpr q frontField popSrc expr ->
                st { tuple2Ok = false }
          GoVar x | Array.elem x forbidden -> st { ok = false }
          GoRaw { text } ->
            if Array.any (\v -> containsIdent v text) forbidden then st { ok = false } else st
          GoCall (GoFuncBlock [] body _) [] -> foldl checkInnerStmt st body
          GoCall (GoFuncLit [] body ret _) [] -> checkSafeExpr (foldl checkInnerStmt st body) ret
          GoFuncBlock _ body _ ->
            if Array.any (\s -> mentionsAny forbidden s) body then st { ok = false } else st
          GoFuncLit _ body ret _ ->
            if Array.any (\s -> mentionsAny forbidden s) body || mentionsAny forbidden ret then st { ok = false } else st
          GoCall fn args -> foldl checkSafeExpr (checkSafeExpr st fn) args
          GoTypeApply fn _ -> checkSafeExpr st fn
          GoSelector e _ -> checkSafeExpr st e
          GoBlock inner -> foldl checkInnerStmt st inner
          GoReturn e -> checkSafeExpr st e
          GoAssign _ e -> checkSafeExpr st e
          GoMutate _ e -> checkSafeExpr st e
          GoIfElse c y n -> foldl checkInnerStmt (foldl checkInnerStmt (checkSafeExpr st c) y) n
          GoForRange _ inner -> foldl checkInnerStmt st inner
          GoConstructor _ _ _ args -> foldl checkSafeExpr st args
          GoConstructorDict _ args -> foldl checkSafeExpr st args
          GoConstructorAccess e _ _ _ _ -> checkSafeExpr st e
          GoBoxStructPointer _ e -> checkSafeExpr st e
          GoBoxIntArray e -> checkSafeExpr st e
          GoUnboxIntArray e -> checkSafeExpr st e
          GoFreshFilterArray e -> checkSafeExpr st e
          GoStructValue _ _ args -> foldl checkSafeExpr st args
          GoRecordDict _ props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) st props
          GoRecordUpdateNative _ orig props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) props
          GoRecordUpdateDict orig props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) props
          GoRecordUpdateStatic orig _ u1 u2 ->
            foldl (\s (Tuple _ e) -> checkSafeExpr s e)
              (foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) u1)
              u2
          GoRecordAccess e _ -> checkSafeExpr st e
          GoStructAccess e _ -> checkSafeExpr st e
          GoRecordFieldAccess e _ -> checkSafeExpr st e
          GoRecordAccessStatic e _ _ -> checkSafeExpr st e
          GoBinOp _ l r -> checkSafeExpr (checkSafeExpr st l) r
          GoPrefixOp _ e -> checkSafeExpr st e
          GoTypeAssertion e _ -> checkSafeExpr st e
          GoIndex e i -> checkSafeExpr (checkSafeExpr st e) i
          GoIIFE _ b body -> checkSafeExpr (checkSafeExpr st b) body
          GoLetRec binds body ->
            if Array.any (\(Tuple _ b) -> mentionsAny forbidden b) binds then st { ok = false }
            else checkSafeExpr st body
          GoBranch bs d ->
            checkSafeExpr (foldl (\s (Tuple c b) -> checkSafeExpr (checkSafeExpr s c) b) st bs) d
          _ -> st

    checkInnerStmt :: { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean } -> GoExpr -> { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean }
    checkInnerStmt st = case _ of
      GoAssign _ e -> checkSafeExpr st e
      GoMutate _ e -> checkSafeExpr st e
      GoReturn e -> checkSafeExpr st e
      GoBlock inner -> foldl checkInnerStmt st inner
      GoIfElse c y n -> foldl checkInnerStmt (foldl checkInnerStmt (checkSafeExpr st c) y) n
      GoForRange _ inner -> foldl checkInnerStmt st inner
      other -> checkSafeExpr st other

    -- Top-level arm walk: tracks carrier outer var `resOuter -> qField`.
    stepArm st stmt
      | not st.ok = st
      | otherwise = case stmt of
          GoAssign dst (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) _) []) ->
            case checkCarrierIife iifeStmts resGoVar of
              Just info ->
                st
                  { carriers = Map.insert dst info.qField st.carriers
                  , pushCount = st.pushCount + info.pushCount
                  , tuple2Ok = st.tuple2Ok && info.tuple2Ok
                  }
              Nothing ->
                let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) TypeValue) [])
                in st { ok = s1.ok, tuple2Ok = s1.tuple2Ok }
          GoMutate target (GoRecordFieldAccess (GoVar resVar) qf)
            | target == lp && Map.lookup resVar st.carriers == Just qf ->
                st { updatedLoop = true }
          GoMutate target _ | target == lp ->
            st { ok = false }
          GoAssign dst rhs ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } rhs
            in st { ok = s1.ok && not (Array.elem dst forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoMutate target rhs ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } rhs
            in st { ok = s1.ok && not (Array.any (\v -> containsIdent v target) forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoContinue _ -> st
          GoRaw { text } ->
            if Array.any (\v -> containsIdent v text) forbidden then st { ok = false } else st
          other ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } other
            in st { ok = s1.ok && not (exprMentionsCarrierQ st.carriers other), tuple2Ok = s1.tuple2Ok }

    exprMentionsCarrierQ :: Map String String -> GoExpr -> Boolean
    exprMentionsCarrierQ carriers = go
      where
      go = case _ of
        GoRecordFieldAccess (GoVar v) f -> Map.lookup v carriers == Just f
        GoVar v -> Map.member v carriers
        GoRaw { text } -> Array.any (\v -> containsIdent v text) (Array.fromFoldable (Map.keys carriers))
        GoCall fn args -> go fn || Array.any go args
        GoSelector e _ -> go e
        GoBinOp _ l r -> go l || go r
        GoPrefixOp _ e -> go e
        GoRecordDict _ ps -> Array.any (go <<< snd) ps
        GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
        GoConstructor _ _ _ args -> Array.any go args
        GoStructValue _ _ args -> Array.any go args
        GoBlock xs -> Array.any go xs
        GoIfElse c y n -> go c || Array.any go y || Array.any go n
        GoReturn e -> go e
        GoAssign _ e -> go e
        GoMutate _ e -> go e
        _ -> false

    final = foldl stepArm { ok: true, carriers: Map.empty, pushCount: 0, tuple2Ok: true, updatedLoop: false } stmts
  in
    if final.ok && final.updatedLoop then Just { pushCount: final.pushCount, tuple2Ok: final.tuple2Ok }
    else Nothing

-- Structural alpha-equivalence between arm1 (`q.front != nil`) and arm2NonEmpty (`rev != nil`)
-- after replacing `poppedHead -> __CANON_HEAD` and `poppedQueue -> __CANON_Q1` and normalizing
-- locally introduced variable & branch label names in deterministic encounter order.
alphaEqQueueArms :: QueueIterVar -> String -> String -> String -> Array GoExpr -> Array GoExpr -> Boolean
alphaEqQueueArms qv frontField backField revVar arm1 arm2 =
  canonicalizeQueueArm qv frontField backField Nothing arm1
    == canonicalizeQueueArm qv frontField backField (Just revVar) arm2

canonicalizeQueueArm :: QueueIterVar -> String -> String -> Maybe String -> Array GoExpr -> Array GoExpr
canonicalizeQueueArm qv frontField backField mbRev stmts =
  (goStmts { env: Map.empty, next: 0 } stmts).stmts
  where
  q = qv.varName
  bindName st name =
    let canon = "__c" <> show st.next
    in { st: { env: Map.insert name canon st.env, next: st.next + 1 }, canon }
  lookupName st name = fromMaybe name (Map.lookup name st.env)

  goStmts st xs =
    foldl
      (\acc s ->
        let r = goStmt acc.st s
        in { st: r.st, stmts: Array.snoc acc.stmts r.stmt })
      { st, stmts: [] }
      xs

  goStmt st = case _ of
    GoAssign dst rhs ->
      let
        rr = goExpr st rhs
        b = bindName rr.st dst
      in { st: b.st, stmt: GoAssign b.canon rr.expr }
    GoMutate dst rhs ->
      let
        rr = goExpr st rhs
      in { st: rr.st, stmt: GoMutate (lookupName rr.st dst) rr.expr }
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

  canonRangeHeader st header = case String.indexOf (Pattern " := range ") header of
    Just idx ->
      let
        lhs = String.take idx header
        rhs = String.drop (idx + 10) header
        parts = map String.trim (String.split (Pattern ",") lhs)
        res = foldl (\acc p ->
          if p == "_" then { st: acc.st, ps: Array.snoc acc.ps "_" }
          else let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps b.canon }) { st, ps: [] } parts
      in { st: res.st, header: String.joinWith ", " res.ps <> " := range " <> lookupName res.st rhs }
    Nothing -> { st, header }

  canonRawStmt st text =
    case String.stripPrefix (Pattern "var ") text of
      Just rest -> case String.indexOf (Pattern " ") rest of
        Just spIdx ->
          let
            nm = String.take spIdx rest
            ty = String.drop (spIdx + 1) rest
            b = bindName st nm
          in { st: b.st, stmt: rawGo ("var " <> b.canon <> " " <> ty) }
        Nothing -> { st, stmt: rawGo text }
      Nothing -> case String.stripPrefix (Pattern "goto ") text of
        Just lbl ->
          let
            r = case Map.lookup lbl st.env of
              Just c -> { st, canon: c }
              Nothing -> bindName st lbl
          in { st: r.st, stmt: rawGo ("goto " <> r.canon) }
        Nothing -> case String.stripSuffix (Pattern ":") text of
          Just lbl | isSimpleIdent lbl ->
            let
              r = case Map.lookup lbl st.env of
                Just c -> { st, canon: c }
                Nothing -> bindName st lbl
            in { st: r.st, stmt: rawGo (r.canon <> ":") }
          _ -> case String.stripPrefix (Pattern "_ = ") text of
            Just nm -> { st, stmt: rawGo ("_ = " <> lookupName st nm) }
            Nothing -> { st, stmt: rawGo text }

  popSrc = case mbRev of
    Nothing -> PopInlineFront
    Just rev -> PopInlineRev rev

  goExpr st e
    | isPoppedHeadExpr q frontField popSrc e = { st, expr: GoVar "__CANON_HEAD" }
    | isPoppedQueueExpr q frontField backField popSrc e = { st, expr: GoVar "__CANON_Q1" }
    | otherwise = case e of
        GoVar v -> { st, expr: GoVar (lookupName st v) }
        GoRaw { text } -> { st, expr: canonRawExpr st text }
        GoCall fn args ->
          let
            rf = goExpr st fn
            ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st: rf.st, xs: [] } args
          in { st: ra.st, expr: GoCall rf.expr ra.xs }
        GoTypeApply fn tys ->
          let rf = goExpr st fn in { st: rf.st, expr: GoTypeApply rf.expr tys }
        GoSelector x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoSelector rx.expr f }
        GoFuncBlock ps body rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
          in { st: rb.st, expr: GoFuncBlock rp.ps rb.stmts rt }
        GoFuncLit ps body ret rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
            rr = goExpr rb.st ret
          in { st: rr.st, expr: GoFuncLit rp.ps rb.stmts rr.expr rt }
        GoConstructor tag sym tys args ->
          let ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st, xs: [] } args
          in { st: ra.st, expr: GoConstructor tag sym tys ra.xs }
        GoConstructorAccess x sym tys i b ->
          let rx = goExpr st x in { st: rx.st, expr: GoConstructorAccess rx.expr sym tys i b }
        GoBoxStructPointer h x ->
          let rx = goExpr st x in { st: rx.st, expr: GoBoxStructPointer h rx.expr }
        GoStructValue n tys args ->
          let ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st, xs: [] } args
          in { st: ra.st, expr: GoStructValue n tys ra.xs }
        GoRecordDict ty props ->
          let rp = foldl (\acc (Tuple k v) -> let r = goExpr acc.st v in { st: r.st, ps: Array.snoc acc.ps (Tuple k r.expr) }) { st, ps: [] } props
          in { st: rp.st, expr: GoRecordDict ty rp.ps }
        GoRecordUpdateNative ty orig props ->
          let
            ro = goExpr st orig
            rp = foldl (\acc (Tuple k v) -> let r = goExpr acc.st v in { st: r.st, ps: Array.snoc acc.ps (Tuple k r.expr) }) { st: ro.st, ps: [] } props
          in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
        GoRecordFieldAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoRecordFieldAccess rx.expr f }
        GoRecordAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoRecordAccess rx.expr f }
        GoStructAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoStructAccess rx.expr f }
        GoBinOp op l r ->
          let
            rl = goExpr st l
            rr = goExpr rl.st r
          in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
        GoPrefixOp op x ->
          let rx = goExpr st x in { st: rx.st, expr: GoPrefixOp op rx.expr }
        GoBlock inner ->
          let rb = goStmts st inner in { st: rb.st, expr: GoBlock rb.stmts }
        GoIfElse c y n ->
          let
            rc = goExpr st c
            ry = goStmts rc.st y
            rn = goStmts ry.st n
          in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
        other -> { st, expr: other }

  canonRawExpr st text = case String.stripPrefix (Pattern "(!") text >>= String.stripSuffix (Pattern ")") of
    Just inner -> case String.indexOf (Pattern ".") inner of
      Just dotIdx ->
        let base = String.take dotIdx inner
            rest = String.drop dotIdx inner
        in rawGo ("(!" <> lookupName st base <> rest <> ")")
      Nothing -> rawGo ("(!" <> lookupName st inner <> ")")
    Nothing -> rawGo text

-- ---- Rewriter for Pass 3 (2-List FIFO Queue Ring Buffer) ----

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
          GoCall fn args -> GoCall (rewriteArmExpr fn) (map rewriteArmExpr args)
          GoTypeApply fn tys -> GoTypeApply (rewriteArmExpr fn) tys
          GoSelector x f -> GoSelector (rewriteArmExpr x) f
          GoBlock inner -> GoBlock (rewriteArmStmts inner)
          GoReturn x -> GoReturn (rewriteArmExpr x)
          GoAssign k x -> GoAssign k (rewriteArmExpr x)
          GoMutate k x -> GoMutate k (rewriteArmExpr x)
          GoIfElse c y n -> GoIfElse (rewriteArmExpr c) (rewriteArmStmts y) (rewriteArmStmts n)
          GoForRange h inner -> GoForRange h (rewriteArmStmts inner)
          GoFuncBlock ps body rt -> GoFuncBlock ps (rewriteArmStmts body) rt
          GoFuncLit ps body ret rt -> GoFuncLit ps (rewriteArmStmts body) (rewriteArmExpr ret) rt
          GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rewriteArmExpr args)
          GoConstructorDict tag args -> GoConstructorDict tag (map rewriteArmExpr args)
          GoConstructorAccess x sym tys i b -> GoConstructorAccess (rewriteArmExpr x) sym tys i b
          GoBoxStructPointer h x -> GoBoxStructPointer h (rewriteArmExpr x)
          GoBoxIntArray x -> GoBoxIntArray (rewriteArmExpr x)
          GoUnboxIntArray x -> GoUnboxIntArray (rewriteArmExpr x)
          GoFreshFilterArray x -> GoFreshFilterArray (rewriteArmExpr x)
          GoStructValue n tys args -> GoStructValue n tys (map rewriteArmExpr args)
          GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (rewriteArmExpr orig) (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateDict orig props -> GoRecordUpdateDict (rewriteArmExpr orig) (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateStatic orig sz u1 u2 ->
            GoRecordUpdateStatic (rewriteArmExpr orig) sz
              (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) u1)
              (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) u2)
          GoRecordAccess x f -> GoRecordAccess (rewriteArmExpr x) f
          GoStructAccess x f -> GoStructAccess (rewriteArmExpr x) f
          GoRecordFieldAccess x f -> GoRecordFieldAccess (rewriteArmExpr x) f
          GoRecordAccessStatic x sz idx -> GoRecordAccessStatic (rewriteArmExpr x) sz idx
          GoBinOp op l r -> GoBinOp op (rewriteArmExpr l) (rewriteArmExpr r)
          GoPrefixOp op x -> GoPrefixOp op (rewriteArmExpr x)
          GoTypeAssertion x ty -> GoTypeAssertion (rewriteArmExpr x) ty
          GoIndex x i -> GoIndex (rewriteArmExpr x) (rewriteArmExpr i)
          GoIIFE k b body -> GoIIFE k (rewriteArmExpr b) (rewriteArmExpr body)
          GoLetRec binds body -> GoLetRec (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) binds) (rewriteArmExpr body)
          GoBranch bs d -> GoBranch (map (\(Tuple c b) -> Tuple (rewriteArmExpr c) (rewriteArmExpr b)) bs) (rewriteArmExpr d)
          other -> other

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

-- ============================================================================
-- OrdMap Singleton Init Fusion
-- ============================================================================

type SingletonInitInfo =
  { declIdx :: Int
  , lpName :: String
  , kExpr :: GoExpr
  , vExpr :: GoExpr
  }

isSingletonFnExpr :: GoExpr -> Boolean
isSingletonFnExpr = case _ of
  GoRef (SymbolReference sym) -> sym.name == "Get_Data_Map_Internal_singleton"
  GoRef (LocalReference name) -> name == "Get_Data_Map_Internal_singleton"
  GoVar name -> name == "Get_Data_Map_Internal_singleton"
  GoSelector _ name -> name == "Get_Data_Map_Internal_singleton"
  _ -> false

isPureSingletonKey :: GoExpr -> Boolean
isPureSingletonKey = case _ of
  GoVar _ -> true
  GoInt _ -> true
  _ -> false

isPureSingletonVal :: GoExpr -> Boolean
isPureSingletonVal = case _ of
  GoCall (GoRef (SymbolReference sym)) [] -> sym.name == "Get_Data_Unit_unit"
  GoCall (GoRef (LocalReference name)) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoVar name) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoSelector _ name) [] -> name == "Get_Data_Unit_unit"
  GoInt _ -> true
  GoString _ -> true
  _ -> false

parseOrdMapSingletonDecl :: Int -> GoExpr -> Maybe SingletonInitInfo
parseOrdMapSingletonDecl declIdx = case _ of
  GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
    [ GoCall fn []
    , GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ kExpr ]
    , vExpr
    ])
    | isSingletonFnExpr fn && isPureSingletonKey kExpr && isPureSingletonVal vExpr -> do
        rest <- String.stripPrefix (Pattern "var ") lhs
        lpName <- String.stripSuffix (Pattern " gopurs_runtime.Value") rest
        Just { declIdx, lpName, kExpr, vExpr }
  _ -> Nothing

isIgnorableBlankUse :: String -> GoExpr -> Boolean
isIgnorableBlankUse name = case _ of
  GoRaw { text } -> text == "_ = " <> name
  GoMutate "_" (GoVar x) -> x == name
  _ -> false

fuseOrdMapSingletonInits :: Array GoExpr -> Array GoExpr
fuseOrdMapSingletonInits stmts =
  go 0 stmts
  where
  go :: Int -> Array GoExpr -> Array GoExpr
  go idx cur =
    if idx >= Array.length cur then cur
    else case Array.index cur idx >>= parseOrdMapSingletonDecl idx of
      Nothing -> go (idx + 1) cur
      Just info ->
        case findMatchingTxBlock (idx + 1) info cur of
          Nothing -> go (idx + 1) cur
          Just { blockIdx, newBlock } ->
            let
              cur1 = fromMaybe cur (Array.updateAt idx (rawGo ("var " <> info.lpName <> " gopurs_runtime.Value")) cur)
              cur2 = fromMaybe cur1 (Array.updateAt blockIdx newBlock cur1)
            in
              go (idx + 1) cur2

  findMatchingTxBlock :: Int -> SingletonInitInfo -> Array GoExpr -> Maybe { blockIdx :: Int, newBlock :: GoExpr }
  findMatchingTxBlock i info cur =
    if i >= Array.length cur then Nothing
    else case Array.index cur i of
      Nothing -> Nothing
      Just stmt ->
        case stmt of
          GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar x ])
            | x == info.lpName ->
                let
                  afterStmts = Array.drop (i + 1) cur
                  newAssign = GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginIntSingleton") [ info.kExpr, info.vExpr ])
                in
                  if stmtsMentionIdent info.lpName afterStmts then Nothing
                  else Just { blockIdx: i, newBlock: newAssign }
          GoBlock inner ->
            case rewriteOrdMapBeginInBlock info inner of
              Just newInner ->
                let afterStmts = Array.drop (i + 1) cur
                in if stmtsMentionIdent info.lpName afterStmts then Nothing
                   else Just { blockIdx: i, newBlock: GoBlock newInner }
              Nothing ->
                if stmtBlocksSingleton info stmt then Nothing
                else findMatchingTxBlock (i + 1) info cur
          _ ->
            if isIgnorableBlankUse info.lpName stmt then findMatchingTxBlock (i + 1) info cur
            else if stmtBlocksSingleton info stmt then Nothing
            else findMatchingTxBlock (i + 1) info cur

  stmtBlocksSingleton :: SingletonInitInfo -> GoExpr -> Boolean
  stmtBlocksSingleton info stmt =
    exprMentions info.lpName stmt || case info.kExpr of
      GoVar kv -> exprMutatesVar kv stmt
      _ -> false

  exprMutatesVar :: String -> GoExpr -> Boolean
  exprMutatesVar v = case _ of
    GoMutate dst _ -> dst == v
    GoBlock inner -> Array.any (exprMutatesVar v) inner
    GoIfElse _ y n -> Array.any (exprMutatesVar v) y || Array.any (exprMutatesVar v) n
    GoFor _ inner -> Array.any (exprMutatesVar v) inner
    GoForRange _ inner -> Array.any (exprMutatesVar v) inner
    _ -> false

  rewriteOrdMapBeginInBlock :: SingletonInitInfo -> Array GoExpr -> Maybe (Array GoExpr)
  rewriteOrdMapBeginInBlock info inner =
    case Array.findIndex isBeginStmt inner of
      Nothing -> Nothing
      Just bi ->
        let before = Array.take bi inner
        in if Array.any (\s -> not (isIgnorableBlankUse info.lpName s) && stmtBlocksSingleton info s) before then Nothing
           else case Array.index inner bi of
             Just (GoAssign txVar _) ->
               let
                 newAssign = GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginIntSingleton") [ info.kExpr, info.vExpr ])
               in
                 Array.updateAt bi newAssign inner
             _ -> Nothing
    where
    isBeginStmt :: GoExpr -> Boolean
    isBeginStmt = case _ of
      GoAssign _ (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar x ]) -> x == info.lpName
      _ -> false

-- ============================================================================
-- Pass 4: Dead Record Foldl Accumulator Elimination
-- ============================================================================

type LoopVarDecl =
  { varName :: String
  , loopName :: String
  , declText :: String
  }

parseAnyLoopVarDecl :: GoExpr -> Maybe LoopVarDecl
parseAnyLoopVarDecl = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    _ <- String.stripSuffix (Pattern suffix) afterVar
    Just { varName, loopName: varName <> "_loop", declText: text }
  _ -> Nothing

isZeroValueExpr :: GoExpr -> Boolean
isZeroValueExpr = case _ of
  GoRaw { text } ->
    let trimmed = String.trim text
    in trimmed == "gopurs_runtime.Value{}"
      || (String.stripSuffix (Pattern "{}") trimmed /= Nothing
          && String.indexOf (Pattern "struct{") trimmed == Just 0)
  GoStructValue _ _ args -> Array.null args
  _ -> false

extractDummySideStmts :: String -> GoExpr -> Maybe (Array GoExpr)
extractDummySideStmts snapVar = case _ of
  e | isZeroValueExpr e -> Just []
  GoRecordFieldAccess (GoVar s) _ | s == snapVar -> Just []
  GoCall (GoFuncLit [] sideStmts retExpr _) [] | isZeroValueExpr retExpr -> Just sideStmts
  GoCall (GoFuncBlock [] bodyStmts _) [] ->
    case Array.last bodyStmts of
      Just (GoReturn retExpr) | isZeroValueExpr retExpr -> Just (Array.dropEnd 1 bodyStmts)
      _ -> Nothing
  _ -> Nothing

type DeadFoldlRewrite =
  { resVar :: String
  , deadVars :: Array LoopVarDecl
  , replacement :: Array GoExpr
  }

tryMatchDeadFoldl :: Map String LoopVarDecl -> GoExpr -> Maybe DeadFoldlRewrite
tryMatchDeadFoldl loopVarMap = case _ of
  GoAssign resVar (GoCall (GoFuncLit [] iifeStmts (GoVar accVar) _) []) ->
    case iifeStmts of
      [ s0@(GoAssign arrValVar _), s1@(GoMutate "_" (GoVar arrValVar2)), GoAssign accVar2 (GoRecordDict (TypeRecord _) initProps), sourceAssign, GoForRange header rangeBody ]
        | arrValVar == arrValVar2 && accVar == accVar2 -> do
            deadVars <- collectDeadInitVars loopVarMap initProps
            rewrittenBody <- rewriteDeadFoldlRangeBody accVar rangeBody
            Just
              { resVar
              , deadVars
              , replacement: [ s0, s1, sourceAssign, GoForRange header rewrittenBody ]
              }
      _ -> Nothing
  _ -> Nothing

collectDeadInitVars :: Map String LoopVarDecl -> Array (Tuple String GoExpr) -> Maybe (Array LoopVarDecl)
collectDeadInitVars loopVarMap props =
  Array.concat <$> traverse checkProp props
  where
  checkProp :: Tuple String GoExpr -> Maybe (Array LoopVarDecl)
  checkProp (Tuple _ e)
    | isZeroValueExpr e = Just []
    | otherwise = case e of
        GoVar v -> case Map.lookup v loopVarMap of
          Just d -> Just [ d ]
          Nothing -> Nothing
        _ -> Nothing

rewriteDeadFoldlRangeBody :: String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteDeadFoldlRangeBody accVar rangeBody = do
  s0 <- Array.index rangeBody 0
  s1 <- Array.index rangeBody 1
  snapVar <- case s0, s1 of
    GoAssign sv (GoVar av), GoMutate "_" (GoVar sv2) | av == accVar && sv == sv2 -> Just sv
    _, _ -> Nothing
  let n = Array.length rangeBody
  if n < 5 then Nothing
  else do
    lastStmt <- Array.index rangeBody (n - 1)
    prevStmt <- Array.index rangeBody (n - 2)
    case lastStmt, prevStmt of
      GoMutate dst (GoVar tmpVar), GoRaw { text: lblText } | dst == accVar -> do
        endLabel <- String.stripSuffix (Pattern ":") lblText
        varDeclIdx <- Array.findIndex (isTmpVarDecl tmpVar) rangeBody
        if varDeclIdx < 2 || varDeclIdx >= n - 2 then Nothing
        else do
          let elemBindStmts = Array.slice 2 varDeclIdx rangeBody
          if stmtsMentionIdent accVar elemBindStmts || stmtsMentionIdent snapVar elemBindStmts || stmtsMentionIdent tmpVar elemBindStmts then Nothing
          else do
            let branchStmts = Array.slice (varDeclIdx + 1) (n - 2) rangeBody
            rewritten <- rewriteDeadBranchStmts false accVar snapVar tmpVar endLabel branchStmts
            Just (elemBindStmts <> rewritten)
      _, _ -> Nothing
  where
  isTmpVarDecl :: String -> GoExpr -> Boolean
  isTmpVarDecl tmpVar = case _ of
    GoRaw { text } -> parseVarDeclName text == Just tmpVar
    _ -> false

rewriteDeadBranchStmts :: Boolean -> String -> String -> String -> String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel xs =
  go 0 []
  where
  gotoText = "goto " <> endLabel
  mentionsAny :: GoExpr -> Boolean
  mentionsAny e = exprMentions accVar e || exprMentions snapVar e || exprMentions tmpVar e

  isGotoAt :: Int -> Boolean
  isGotoAt i = case Array.index xs i of
    Just (GoRaw { text }) -> text == gotoText
    _ -> false

  go :: Int -> Array GoExpr -> Maybe (Array GoExpr)
  go i acc =
    if i >= Array.length xs then Just acc
    else case Array.index xs i of
      Nothing -> Just acc
      Just stmt -> case stmt of
        GoMutate t (GoVar s) | t == tmpVar && s == snapVar ->
          if isGotoAt (i + 1) then
            if inNestedLoop then Nothing
            else go (i + 2) (Array.snoc acc (rawGo "continue"))
          else
            go (i + 1) acc
        GoMutate t (GoRecordDict _ props) | t == tmpVar -> do
          sideLists <- traverse (\(Tuple _ pe) -> extractDummySideStmts snapVar pe) props
          let sides = Array.concat sideLists
          if Array.any mentionsAny sides then Nothing
          else if isGotoAt (i + 1) then
            if inNestedLoop then Nothing
            else go (i + 2) (acc <> sides <> [ rawGo "continue" ])
          else
            go (i + 1) (acc <> sides)
        GoRaw { text } | text == gotoText ->
          if inNestedLoop then Nothing
          else go (i + 1) (Array.snoc acc (rawGo "continue"))
        GoRaw { text } | text == "{" || text == "}" ->
          go (i + 1) (Array.snoc acc stmt)
        GoIfElse c y n ->
          if mentionsAny c then Nothing
          else do
            y' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel y
            n' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel n
            go (i + 1) (Array.snoc acc (GoIfElse c y' n'))
        GoBlock inner -> do
          inner' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoBlock inner'))
        GoFor lbl inner -> do
          inner' <- rewriteDeadBranchStmts true accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoFor lbl inner'))
        GoForRange hdr inner -> do
          inner' <- rewriteDeadBranchStmts true accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoForRange hdr inner'))
        other ->
          if mentionsAny other then Nothing
          else go (i + 1) (Array.snoc acc other)

eliminateDeadFoldlAccs :: Array GoExpr -> Array GoExpr
eliminateDeadFoldlAccs stmts =
  let
    loopDecls = Array.mapMaybe parseAnyLoopVarDecl (Array.take 24 stmts)
    loopVarMap = Map.fromFoldable (map (\d -> Tuple d.varName d) loopDecls)
    candidates = findDeadFoldls loopVarMap stmts
  in
    foldl tryApplyDeadFoldl stmts candidates
  where
  findDeadFoldls :: Map String LoopVarDecl -> Array GoExpr -> Array DeadFoldlRewrite
  findDeadFoldls loopVarMap xs = Array.concatMap goS xs
    where
    goS :: GoExpr -> Array DeadFoldlRewrite
    goS s = case tryMatchDeadFoldl loopVarMap s of
      Just rw -> [ rw ]
      Nothing -> case s of
        GoBlock inner -> findDeadFoldls loopVarMap inner
        GoIfElse _ y n -> findDeadFoldls loopVarMap y <> findDeadFoldls loopVarMap n
        _ -> []

  tryApplyDeadFoldl :: Array GoExpr -> DeadFoldlRewrite -> Array GoExpr
  tryApplyDeadFoldl cur rw =
    let
      deadVarNames = Set.fromFoldable (map _.varName rw.deadVars)
      deadLoopNames = Set.fromFoldable (map _.loopName rw.deadVars)
      deadDeclTexts = Set.fromFoldable (map _.declText rw.deadVars)

      stripStmts :: Array GoExpr -> Array GoExpr
      stripStmts xs = Array.concatMap stripStmt xs

      stripStmt :: GoExpr -> Array GoExpr
      stripStmt s = case s of
        GoAssign rv _ | rv == rw.resVar -> rw.replacement
        GoMutate lp (GoRecordFieldAccess (GoVar rv) _)
          | rv == rw.resVar && Set.member lp deadLoopNames -> []
        GoMutate "_" (GoVar x)
          | x == rw.resVar || Set.member x deadVarNames || Set.member x deadLoopNames -> []
        GoRaw { text }
          | Set.member text deadDeclTexts -> []
          | isDeadBlank text -> []
        GoBlock inner -> [ GoBlock (stripStmts inner) ]
        GoIfElse c y n -> [ GoIfElse c (stripStmts y) (stripStmts n) ]
        other -> [ other ]

      isDeadBlank :: String -> Boolean
      isDeadBlank text = case String.stripPrefix (Pattern "_ = ") text of
        Just name -> name == rw.resVar || Set.member name deadVarNames || Set.member name deadLoopNames
        Nothing -> false

      rewritten = stripStmts cur
      checkNames = Array.cons rw.resVar (Array.concatMap (\d -> [ d.varName, d.loopName ]) rw.deadVars)
      allDead = Array.all (\nm -> not (stmtsMentionIdent nm rewritten)) checkNames
    in
      if allDead then rewritten else cur

-- ============================================================================
-- Pass 5: Hoist StringIsASCII for Immutable String Parameters
-- ============================================================================

hoistStringIsASCIIWithInfo :: Array (Tuple String GoType) -> GoExpr -> AsciiHoistResult
hoistStringIsASCIIWithInfo params body =
  let
    emptyRes = { hoistParams: [], knownAscii: Map.empty, preamble: [], bodyNoPreamble: body }
    strParams :: Array String
    strParams = Array.mapMaybe
      (\(Tuple p ty) -> case ty of
        TypeString | p /= "_" -> Just p
        _ -> Nothing)
      params
  in
    if Array.null strParams then emptyRes
    else
      let
        mutated :: Set String
        mutated = collectMutatedVars body

        loopAssigns :: Map String (Array GoExpr)
        loopAssigns = collectAllMutateRhs body

        -- Collect all `var x string = src` declarations in the body so both standard
        -- TCO params (`var s_0 string = s_0_loop`) and mutual-TCO SCC params
        -- (`var s_0 string = __scc_p0_loop`) are recognized as loop-invariant when
        -- every copy `x` is immutable and every reassignment of `p` is `p = x` / `p = p`.
        varCopySources :: Map String (Set String)
        varCopySources = collectStringVarCopies body

        aliasesOfParam :: String -> Set String
        aliasesOfParam p =
          let
            direct = Set.filter (\v -> not (Set.member v mutated)) (fromMaybe Set.empty (Map.lookup p varCopySources))
            byName = case String.stripSuffix (Pattern "_loop") p of
              Just baseName | not (Set.member baseName mutated) -> Set.singleton baseName
              _ -> Set.empty
          in Set.union direct byName

        isInvariantParam :: String -> Boolean
        isInvariantParam p =
          if not (Set.member p mutated) then true
          else if String.stripSuffix (Pattern "_loop") p /= Nothing then
            let validAliases = Set.insert p (aliasesOfParam p)
            in Array.all (\rhs -> case rhs of
              GoVar x -> Set.member x validAliases
              _ -> false) (fromMaybe [] (Map.lookup p loopAssigns))
          else false

        immutableParams :: Array String
        immutableParams = Array.filter isInvariantParam strParams
      in
        if Array.null immutableParams then emptyRes
        else
          let
            -- Map each immutable string param (and its invariant loop aliases) to the root param name.
            initAliases :: Map String String
            initAliases = Map.fromFoldable $ Array.concatMap
              (\p ->
                let xs = Array.fromFoldable (aliasesOfParam p)
                in Array.cons (Tuple p p) (map (\a -> Tuple a p) xs))
              immutableParams

            aliasMap :: Map String String
            aliasMap = discoverStringAliases mutated loopAssigns initAliases body

            cuToParam :: Map String String
            cuToParam = collectCuStringVars aliasMap body

            usage :: Map String { count :: Int, inLoop :: Boolean }
            usage = countCachedAsciiUses false cuToParam aliasMap body

            hoistParams :: Array String
            hoistParams = Array.filter
              (\p -> case Map.lookup p usage of
                Just u -> u.inLoop || u.count >= 2
                Nothing -> false)
              immutableParams
          in
            if Array.null hoistParams then emptyRes
            else
              let
                hoistSet = Set.fromFoldable hoistParams
                activeCuMap = Map.filter (\p -> Set.member p hoistSet) cuToParam
                knownAscii = Map.mapMaybe (\rootP -> if Set.member rootP hoistSet then Just ("__ascii_" <> rootP) else Nothing) aliasMap
                preamble = Array.concatMap
                  (\p ->
                    [ rawGo ("__ascii_" <> p <> " := gopurs_runtime.StringIsASCIIFast(" <> p <> ")")
                    , rawGo ("_ = __ascii_" <> p)
                    ])
                  hoistParams
                rewrittenBody = optimizeAsciiCharAtConsumers (rewriteCachedAsciiExpr activeCuMap knownAscii body)
              in
                { hoistParams, knownAscii, preamble, bodyNoPreamble: rewrittenBody }

collectMutatedVars :: GoExpr -> Set String
collectMutatedVars = go Set.empty
  where
  goMany :: Set String -> Array GoExpr -> Set String
  goMany acc xs = foldl go acc xs

  go :: Set String -> GoExpr -> Set String
  go acc = case _ of
    GoMutate dst rhs ->
      let acc1 = if dst /= "_" && String.indexOf (Pattern "var ") dst /= Just 0 then Set.insert dst acc else acc
      in go acc1 rhs
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc

-- Map each source var `src` to the set of local string vars `x` declared exclusively
-- via `var x string = src` (handles both standard TCO `var s string = s_loop` and
-- mutual-TCO SCC branches `var s string = __scc_p0_loop`).
collectStringVarCopies :: GoExpr -> Map String (Set String)
collectStringVarCopies body =
  let
    -- Map lhs -> Just src (consistent) | Nothing (conflicting non-var or different src)
    record lhs mbSrc m = case Map.lookup lhs m of
      Nothing -> Map.insert lhs mbSrc m
      Just existing -> if existing == mbSrc then m else Map.insert lhs Nothing m
    goMany acc xs = foldl go acc xs
    go acc = case _ of
      GoMutate lhs rhs ->
        let
          acc1 = case String.stripPrefix (Pattern "var ") lhs >>= String.stripSuffix (Pattern " string") of
            Just name -> case rhs of
              GoVar src -> record name (Just src) acc
              _ -> record name Nothing acc
            Nothing -> acc
        in go acc1 rhs
      GoRaw { text } ->
        let
          firstLine = fromMaybe text (Array.head (String.split (Pattern "\n") (String.trim text)))
        in case String.stripPrefix (Pattern "var ") firstLine of
          Just rest -> case String.split (Pattern " string = ") rest of
            [ name, src ] -> record (String.trim name) (Just (String.trim src)) acc
            _ -> acc
          Nothing -> acc
      GoAssign lhs rhs -> go (record lhs Nothing acc) rhs
      GoBlock inner -> goMany acc inner
      GoFor _ inner -> goMany acc inner
      GoForRange _ inner -> goMany acc inner
      GoIfElse c y n -> goMany (goMany (go acc c) y) n
      GoReturn e -> go acc e
      GoCall fn args -> goMany (go acc fn) args
      GoFuncBlock _ inner _ -> goMany acc inner
      GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
      _ -> acc
    byLhs = go Map.empty body
  in
    foldl
      (\m (Tuple lhs mbSrc) -> case mbSrc of
        Just src -> Map.alter (\cur -> Just (Set.insert lhs (fromMaybe Set.empty cur))) src m
        Nothing -> m)
      Map.empty
      (Map.toUnfoldable byLhs :: Array (Tuple String (Maybe String)))

discoverStringAliases :: Set String -> Map String (Array GoExpr) -> Map String String -> GoExpr -> Map String String
discoverStringAliases mutated loopAssigns initAliases body =
  let
    -- Collect `var x_loop string = src` and `var x string = x_loop` pairs,
    -- and keep only loop pairs where `x_loop` is solely reassigned `x_loop = x`.
    loopInits = collectStringLoopInits body
    validLoopAlias m { varName, loopName, initSrc } =
      case Map.lookup initSrc m of
        Nothing -> m
        Just rootParam ->
          let
            rhsList = fromMaybe [] (Map.lookup loopName loopAssigns)
            allSelf = Array.all (\rhs -> case rhs of
              GoVar x -> x == varName || x == loopName || x == initSrc
              _ -> false) rhsList
            varMutated = Set.member varName mutated
          in
            if allSelf && not varMutated then
              Map.insert varName rootParam (Map.insert loopName rootParam m)
            else m
  in
    foldl validLoopAlias initAliases loopInits

type StringLoopInit = { varName :: String, loopName :: String, initSrc :: String }

collectStringLoopInits :: GoExpr -> Array StringLoopInit
collectStringLoopInits = go
  where
  go :: GoExpr -> Array StringLoopInit
  go = case _ of
    GoMutate lhs (GoVar initSrc) ->
      case String.stripPrefix (Pattern "var ") lhs >>= String.stripSuffix (Pattern " string") of
        Just loopName -> case String.stripSuffix (Pattern "_loop") loopName of
          Just varName -> [ { varName, loopName, initSrc } ]
          Nothing -> []
        Nothing -> []
    GoBlock inner -> Array.concatMap go inner
    GoFor _ inner -> Array.concatMap go inner
    GoForRange _ inner -> Array.concatMap go inner
    GoIfElse c y n -> go c <> Array.concatMap go y <> Array.concatMap go n
    GoAssign _ e -> go e
    GoReturn e -> go e
    GoCall fn args -> go fn <> Array.concatMap go args
    GoFuncBlock _ inner _ -> Array.concatMap go inner
    GoFuncLit _ inner ret _ -> Array.concatMap go inner <> go ret
    _ -> []

collectAllMutateRhs :: GoExpr -> Map String (Array GoExpr)
collectAllMutateRhs = go Map.empty
  where
  goMany :: Map String (Array GoExpr) -> Array GoExpr -> Map String (Array GoExpr)
  goMany acc xs = foldl go acc xs

  go :: Map String (Array GoExpr) -> GoExpr -> Map String (Array GoExpr)
  go acc = case _ of
    GoMutate dst rhs ->
      let
        acc1 =
          if dst /= "_" && String.indexOf (Pattern "var ") dst /= Just 0 then
            Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) dst acc
          else acc
      in go acc1 rhs
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc

collectCuStringVars :: Map String String -> GoExpr -> Map String String
collectCuStringVars aliasMap = go Map.empty
  where
  goMany :: Map String String -> Array GoExpr -> Map String String
  goMany acc xs = foldl go acc xs

  go :: Map String String -> GoExpr -> Map String String
  go acc = case _ of
    GoAssign dst (GoVar src) | String.indexOf (Pattern "__cu_s_") dst == Just 0 ->
      case Map.lookup src aliasMap of
        Just rootParam -> Map.insert dst rootParam acc
        Nothing -> acc
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc

parseCuCachedAsciiVar :: String -> Maybe String
parseCuCachedAsciiVar text = do
  let prefix = "gopurs_runtime.StringIsCachedASCII("
  idx <- String.indexOf (Pattern prefix) text
  let rest = String.drop (idx + String.length prefix) text
  closeIdx <- String.indexOf (Pattern ")") rest
  Just (String.take closeIdx rest)

matchTakeOrDropCUCall :: GoExpr -> Maybe { isTake :: Boolean, nExpr :: GoExpr, sVar :: String }
matchTakeOrDropCUCall = case _ of
  GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] stmts TypeString) [ nExpr, GoVar sVar ] ->
    case Array.last stmts of
      Just (GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ])) ->
        Just { isTake: true, nExpr, sVar }
      Just (GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ])) ->
        Just { isTake: false, nExpr, sVar }
      _ -> Nothing
  _ -> Nothing

countCachedAsciiUses :: Boolean -> Map String String -> Map String String -> GoExpr -> Map String { count :: Int, inLoop :: Boolean }
countCachedAsciiUses inLoop0 cuMap0 aliasMap = go Map.empty inLoop0 cuMap0
  where
  addUse :: Boolean -> String -> Map String { count :: Int, inLoop :: Boolean } -> Map String { count :: Int, inLoop :: Boolean }
  addUse inLoop p m =
    Map.alter
      (\cur -> case cur of
        Nothing -> Just { count: 1, inLoop }
        Just u -> Just { count: u.count + 1, inLoop: u.inLoop || inLoop })
      p
      m

  goMany :: Map String { count :: Int, inLoop :: Boolean } -> Boolean -> Map String String -> Array GoExpr -> Map String { count :: Int, inLoop :: Boolean }
  goMany acc inLoop cuMap xs = foldl (\m s -> go m inLoop cuMap s) acc xs

  go :: Map String { count :: Int, inLoop :: Boolean } -> Boolean -> Map String String -> GoExpr -> Map String { count :: Int, inLoop :: Boolean }
  go acc inLoop cuMap expr = case matchTakeOrDropCUCall expr of
    Just { nExpr, sVar } ->
      let
        acc1 = case Map.lookup sVar aliasMap of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      in go acc1 inLoop cuMap nExpr
    Nothing -> case expr of
      GoRaw { text } ->
        case parseCuCachedAsciiVar text >>= (\v -> Map.lookup v cuMap) of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      GoBlock inner -> goMany acc inLoop cuMap inner
      GoFor _ inner -> goMany acc true cuMap inner
      GoForRange _ inner -> goMany acc true cuMap inner
      GoIfElse c y n -> goMany (goMany (go acc inLoop cuMap c) inLoop cuMap y) inLoop cuMap n
      GoAssign _ e -> go acc inLoop cuMap e
      GoMutate _ e -> go acc inLoop cuMap e
      GoReturn e -> go acc inLoop cuMap e
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar sVar ] ->
        case Map.lookup sVar aliasMap of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ aExpr, bExpr, GoVar sVar ] ->
        let
          acc1 = case Map.lookup sVar aliasMap of
            Just p -> addUse inLoop p acc
            Nothing -> acc
        in go (go acc1 inLoop cuMap aExpr) inLoop cuMap bExpr
      GoCall fn args -> goMany (go acc inLoop cuMap fn) inLoop cuMap args
      GoBinOp _ l r -> go (go acc inLoop cuMap l) inLoop cuMap r
      GoPrefixOp _ e -> go acc inLoop cuMap e
      GoStructValue _ _ args -> goMany acc inLoop cuMap args
      GoConstructor _ _ _ args -> goMany acc inLoop cuMap args
      GoBoxStructPointer _ e -> go acc inLoop cuMap e
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a inLoop cuMap e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a inLoop cuMap e) (go acc inLoop cuMap o) ps
      GoIIFE _ b e -> go (go acc inLoop cuMap b) inLoop cuMap e
      GoFuncBlock _ inner _ -> goMany acc inLoop cuMap inner
      GoFuncLit _ inner ret _ -> go (goMany acc inLoop cuMap inner) inLoop cuMap ret
      _ -> acc

rewriteCachedAsciiExpr :: Map String String -> Map String String -> GoExpr -> GoExpr
rewriteCachedAsciiExpr cuMap knownAscii = go
  where
  go :: GoExpr -> GoExpr
  go expr = case matchTakeOrDropCUCall expr of
    Just { isTake, nExpr, sVar }
      | Just asciiVar <- Map.lookup sVar knownAscii ->
          let
            fastBody =
              if isTake then
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoString "") ] []
                    , GoIfElse (rawGo "_n < int64(len(_s))") [ GoReturn (rawGo "_s[:int(_n)]") ] []
                    , GoReturn (GoVar "_s")
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ])
                ]
              else
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoVar "_s") ] []
                    , GoIfElse (rawGo "_n < int64(len(_s))") [ GoReturn (rawGo "_s[int(_n):]") ] []
                    , GoReturn (GoString "")
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ])
                ]
          in
            GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] fastBody TypeString) [ go nExpr, GoVar sVar ]
    _ -> case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar sVar ]
        | Just asciiVar <- Map.lookup sVar knownAscii ->
            let
              fastBody =
                [ GoIfElse (GoVar asciiVar)
                    [ GoReturn (rawGo "int64(len(_s))") ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar "_s" ])
                ]
            in
              GoCall (GoFuncBlock [ Tuple "_s" TypeString ] fastBody TypeInt64) [ GoVar sVar ]
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ aExpr, bExpr, GoVar sVar ]
        | Just asciiVar <- Map.lookup sVar knownAscii ->
            let
              fastBody =
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_a >= 0 && _b >= _a && _b <= int64(len(_s))")
                        [ GoReturn (rawGo "_s[_a:_b]") ] []
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ])
                ]
            in
              GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] fastBody TypeString) [ go aExpr, go bExpr, GoVar sVar ]
      GoRaw rec ->
        case parseCuCachedAsciiVar rec.text of
          Just v -> case Map.lookup v cuMap of
            Just p ->
              let
                oldCall = "gopurs_runtime.StringIsCachedASCII(" <> v <> ")"
                newVar = "__ascii_" <> p
              in
                GoRaw (rec { text = String.replaceAll (Pattern oldCall) (Replacement newVar) rec.text })
            Nothing -> GoRaw rec
          Nothing -> GoRaw rec
      GoBlock inner -> GoBlock (map go inner)
      GoFor lbl inner -> GoFor lbl (map go inner)
      GoForRange hdr inner -> GoForRange hdr (map go inner)
      GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
      GoAssign k e -> GoAssign k (go e)
      GoMutate k e -> GoMutate k (go e)
      GoReturn e -> GoReturn (go e)
      GoCall fn args -> GoCall (go fn) (map go args)
      GoBinOp op l r -> GoBinOp op (go l) (go r)
      GoPrefixOp op e -> GoPrefixOp op (go e)
      GoStructValue n tys args -> GoStructValue n tys (map go args)
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
      GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
      GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (go e)) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (\(Tuple k e) -> Tuple k (go e)) ps)
      GoIIFE k b e -> GoIIFE k (go b) (go e)
      GoFuncBlock ps inner rt -> GoFuncBlock ps (map go inner) rt
      GoFuncLit ps inner ret rt -> GoFuncLit ps (map go inner) (go ret) rt
      other -> other

-- ============================================================================
-- Pass 5b: Direct ASCII Byte Compare & CharCode Peephole on Hoisted charAt
-- ============================================================================

optimizeAsciiCharAtConsumers :: GoExpr -> GoExpr
optimizeAsciiCharAtConsumers = goExpr
  where
  goExpr :: GoExpr -> GoExpr
  goExpr = case _ of
    GoBlock stmts -> GoBlock (goStmts stmts)
    GoFor lbl inner -> GoFor lbl (goStmts inner)
    GoForRange hdr inner -> GoForRange hdr (goStmts inner)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    GoTypeApply fn tys -> GoTypeApply (goExpr fn) tys
    GoSelector e f -> GoSelector (goExpr e) f
    GoFuncBlock ps inner rt -> GoFuncBlock ps (goStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (goStmts inner) (goExpr ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map goExpr args)
    GoConstructorDict tag args -> GoConstructorDict tag (map goExpr args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr e)
    GoBoxIntArray e -> GoBoxIntArray (goExpr e)
    GoUnboxIntArray e -> GoUnboxIntArray (goExpr e)
    GoFreshFilterArray e -> GoFreshFilterArray (goExpr e)
    GoStructValue n tys args -> GoStructValue n tys (map goExpr args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (goExpr o) sz (map (\(Tuple k v) -> Tuple k (goExpr v)) u1) (map (\(Tuple k v) -> Tuple k (goExpr v)) u2)
    GoRecordAccess e f -> GoRecordAccess (goExpr e) f
    GoStructAccess e f -> GoStructAccess (goExpr e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr e) sz idx
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoTypeAssertion e ty -> GoTypeAssertion (goExpr e) ty
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoIIFE k b body -> GoIIFE k (goExpr b) (goExpr body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr v)) binds) (goExpr body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr c) (goExpr v)) bs) (goExpr d)
    GoRaw rec -> GoRaw (rec { text = rewriteGenericAsciiBounds rec.text })
    other -> other

  -- Avoid calling StringCharAtCU on out-of-bounds indices when __ascii_P is already true.
  rewriteGenericAsciiBounds :: String -> String
  rewriteGenericAsciiBounds text =
    case parseHoistedCuRaw text of
      Just { iVar, sVar, cVar, okVar, asciiVar } ->
        "if " <> asciiVar <> " { if uint64(" <> iVar <> ") < uint64(len(" <> sVar <> ")) { "
          <> cVar <> " = " <> sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; " <> okVar <> " = true } } else { "
          <> cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ") }"
      Nothing -> text

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts rawStmts = step 0 []
    where
    stmts = Array.concatMap (\s -> case s of
      GoBlock inner -> inner
      other -> [ other ]) rawStmts
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuseAt stmts i of
          Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) (Array.snoc acc (goExpr s))
            Nothing -> acc

  tryFuseAt :: Array GoExpr -> Int -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryFuseAt stmts i = do
    Tuple iVar iExpr <- case Array.index stmts i of
      Just (GoAssign v e) -> Just (Tuple v e)
      _ -> Nothing
    cuId <- String.stripPrefix (Pattern "__cu_i_") iVar
    Tuple sVar sExpr <- case Array.index stmts (i + 1) of
      Just (GoAssign v e) -> Just (Tuple v e)
      _ -> Nothing
    let cVar = "__cu_c_" <> cuId
    let okVar = "__cu_ok_" <> cuId
    if sVar /= "__cu_s_" <> cuId then Nothing else pure unit
    cDecl <- case Array.index stmts (i + 2) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    okDecl <- case Array.index stmts (i + 3) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    cuRaw <- case Array.index stmts (i + 4) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    if String.trim cDecl /= "var " <> cVar <> " string" || String.trim okDecl /= "var " <> okVar <> " bool" then
      Nothing
    else pure unit
    parsed <- parseHoistedCuRaw cuRaw
    if parsed.iVar /= iVar || parsed.sVar /= sVar || parsed.cVar /= cVar || parsed.okVar /= okVar then
      Nothing
    else pure unit
    vVar <- case Array.index stmts (i + 5) of
      Just (GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cUse, GoVar okUse ]))
        | cUse == cVar && okUse == okVar -> Just v
      _ -> Nothing
    let
      collectBridge idx acc = case Array.index stmts idx of
        Just (GoMutate "_" (GoVar v)) | v == vVar -> collectBridge (idx + 1) acc
        Just (GoRaw { text: t }) | String.trim t == "_ = " <> vVar -> collectBridge (idx + 1) acc
        Just s@(GoRaw { text: t })
          | String.stripPrefix (Pattern "var ") (String.trim t) /= Nothing
          , not (String.contains (Pattern vVar) t) ->
              collectBridge (idx + 1) (Array.snoc acc s)
        _ -> { consumerIdx: idx, bridgeStmts: acc }
      { consumerIdx, bridgeStmts } = collectBridge (i + 6) []
    case tryMatchAsciiEq stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar parsed.asciiVar vVar of
      Just res -> Just res
      Nothing -> tryMatchCharCode stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar parsed.asciiVar vVar

  tryMatchAsciiEq
    :: Array GoExpr -> Int -> Array GoExpr -> String -> String -> GoExpr -> String -> GoExpr
    -> String -> String -> String -> String
    -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryMatchAsciiEq stmts consumerIdx bridgeStmts _ iVar iExpr sVar sExpr cVar okVar asciiVar vVar = do
    { cond, yes, afterIdx, braced } <- case Array.index stmts consumerIdx, Array.index stmts (consumerIdx + 1), Array.index stmts (consumerIdx + 2) of
      Just (GoRaw { text: "{" }), Just (GoIfElse cond yes []), Just (GoRaw { text: "}" }) ->
        Just { cond, yes, afterIdx: consumerIdx + 3, braced: true }
      Just (GoIfElse cond yes []), _, _ ->
        Just { cond, yes, afterIdx: consumerIdx + 1, braced: false }
      _, _, _ -> Nothing
    { lit, byteCode } <- matchAsciiEqCond vVar cond
    if stmtsMentionVar vVar (Array.drop afterIdx stmts) then Nothing else pure unit
    yesSubst <- substMatchedCharStmts vVar lit yes
    let
      ifStmt = GoIfElse (GoVar okVar) (goStmts yesSubst) []
      wrappedIf = if braced then [ rawGo "{", ifStmt, rawGo "}" ] else [ ifStmt ]
      emitted =
        [ GoAssign iVar (goExpr iExpr)
        , GoAssign sVar (goExpr sExpr)
        , rawGo ("var " <> okVar <> " bool")
        , GoIfElse (GoVar asciiVar)
            [ GoIfElse
                (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar iVar ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar sVar ] ]))
                [ GoMutate okVar (GoBinOp "==" (GoIndex (GoVar sVar) (GoVar iVar)) (GoCall (GoVar "byte") [ GoInt byteCode ])) ]
                []
            ]
            [ rawGo ("var " <> cVar <> " string")
            , rawGo (cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ")")
            , GoMutate okVar (GoBinOp "&&" (GoVar okVar) (GoBinOp "==" (GoVar cVar) (GoString lit)))
            ]
        ]
        <> bridgeStmts
        <> wrappedIf
    Just { emitted, nextIdx: afterIdx }

  tryMatchCharCode
    :: Array GoExpr -> Int -> Array GoExpr -> String -> String -> GoExpr -> String -> GoExpr
    -> String -> String -> String -> String
    -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryMatchCharCode stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar asciiVar vVar = do
    { cond, yes, no, afterIdx, braced } <- case Array.index stmts consumerIdx, Array.index stmts (consumerIdx + 1), Array.index stmts (consumerIdx + 2) of
      Just (GoRaw { text: "{" }), Just (GoIfElse cond yes no), Just (GoRaw { text: "}" }) ->
        Just { cond, yes, no, afterIdx: consumerIdx + 3, braced: true }
      Just (GoIfElse cond yes no), _, _ ->
        Just { cond, yes, no, afterIdx: consumerIdx + 1, braced: false }
      _, _, _ -> Nothing
    if not (isJustCond vVar cond) then Nothing else pure unit
    { head: firstYes, tail: restYes } <- Array.uncons yes
    codeVar <- case firstYes of
      GoAssign cv (GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoSelector (GoVar vUse) "V0" ])
        | vUse == vVar -> Just cv
      _ -> Nothing
    if stmtsMentionVar vVar restYes || stmtsMentionVar vVar no || stmtsMentionVar vVar (Array.drop afterIdx stmts) then
      Nothing
    else pure unit
    let
      codeTmp = "__cu_code_" <> cuId
      ifStmt = GoIfElse (GoVar okVar)
        (Array.cons (GoAssign codeVar (GoVar codeTmp)) (goStmts restYes))
        (goStmts no)
      wrappedIf = if braced then [ rawGo "{", ifStmt, rawGo "}" ] else [ ifStmt ]
      emitted =
        [ GoAssign iVar (goExpr iExpr)
        , GoAssign sVar (goExpr sExpr)
        , rawGo ("var " <> codeTmp <> " int64")
        , rawGo ("var " <> okVar <> " bool")
        , GoIfElse (GoVar asciiVar)
            [ GoIfElse
                (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar iVar ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar sVar ] ]))
                [ GoMutate codeTmp (GoCall (GoVar "int64") [ GoIndex (GoVar sVar) (GoVar iVar) ])
                , GoMutate okVar (rawGo "true")
                ]
                []
            ]
            [ rawGo ("var " <> cVar <> " string")
            , rawGo (cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ")")
            , GoIfElse (GoVar okVar)
                [ GoMutate codeTmp (GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar cVar ]) ]
                []
            ]
        ]
        <> bridgeStmts
        <> wrappedIf
    Just { emitted, nextIdx: afterIdx }

parseHoistedCuRaw :: String -> Maybe { iVar :: String, sVar :: String, cVar :: String, okVar :: String, asciiVar :: String }
parseHoistedCuRaw rawText = do
  rest1 <- String.stripPrefix (Pattern "if uint64(") (String.trim rawText)
  idx1 <- String.indexOf (Pattern ") < uint64(len(") rest1
  let iVar = String.take idx1 rest1
  let rest2 = String.drop (idx1 + String.length ") < uint64(len(") rest1
  idx2 <- String.indexOf (Pattern ")) && ") rest2
  let sVar = String.take idx2 rest2
  let rest3 = String.drop (idx2 + String.length ")) && ") rest2
  idx3 <- String.indexOf (Pattern " { ") rest3
  let asciiVar = String.take idx3 rest3
  if String.stripPrefix (Pattern "__ascii_") asciiVar == Nothing then Nothing else pure unit
  let rest4 = String.drop (idx3 + String.length " { ") rest3
  idx4 <- String.indexOf (Pattern " = ") rest4
  let cVar = String.take idx4 rest4
  let expectedRest = cVar <> " = " <> sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; "
  rest5 <- String.stripPrefix (Pattern expectedRest) rest4
  idx5 <- String.indexOf (Pattern " = true } else { ") rest5
  let okVar = String.take idx5 rest5
  let expectedTail = okVar <> " = true } else { " <> cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ") }"
  if rest5 == expectedTail then Just { iVar, sVar, cVar, okVar, asciiVar } else Nothing

isJustCond :: String -> GoExpr -> Boolean
isJustCond vVar = case _ of
  GoSelector (GoVar v) "V1" -> v == vVar
  GoRaw { text } -> String.trim text == vVar <> ".V1"
  _ -> false

matchAsciiEqCond :: String -> GoExpr -> Maybe { lit :: String, byteCode :: Int }
matchAsciiEqCond vVar = case _ of
  GoBinOp "&&" l r
    | isJustCond vVar l -> matchEq r
    | isJustCond vVar r -> matchEq l
  _ -> Nothing
  where
  matchEq = case _ of
    GoBinOp "==" (GoSelector (GoVar v) "V0") (GoString lit) | v == vVar -> asciiByte lit
    GoBinOp "==" (GoString lit) (GoSelector (GoVar v) "V0") | v == vVar -> asciiByte lit
    _ -> Nothing
  asciiByte lit =
    if CodeUnits.length lit == 1 then
      case CodeUnits.charAt 0 lit of
        Just ch ->
          let code = Char.toCharCode ch
          in if code >= 0 && code < 128 then Just { lit, byteCode: code } else Nothing
        Nothing -> Nothing
    else Nothing

stmtsMentionVar :: String -> Array GoExpr -> Boolean
stmtsMentionVar vVar = Array.any (exprMentionsVar vVar)

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar vVar = go
  where
  pat = Pattern vVar
  go = case _ of
    GoVar v -> v == vVar
    GoRef (LocalReference v) -> v == vVar
    GoRaw { text } -> String.contains pat text
    GoBlock inner -> Array.any go inner
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> String.contains pat h || Array.any go inner
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign k e -> k == vVar || go e
    GoMutate k e -> String.contains pat k || go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateDict o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b body -> k == vVar || go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

substMatchedCharStmts :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
substMatchedCharStmts vVar lit stmts =
  Array.concat <$> traverse substStmt stmts
  where
  pat = Pattern vVar
  substStmt = case _ of
    GoMutate "_" (GoVar v) | v == vVar -> Just []
    GoRaw { text } | String.trim text == "_ = " <> vVar -> Just []
    other -> (\e -> [ e ]) <$> go other

  go = case _ of
    GoSelector (GoVar v) "V0" | v == vVar -> Just (GoString lit)
    GoSelector (GoVar v) "V1" | v == vVar -> Just (rawGo "true")
    GoRaw { text } | String.trim text == vVar <> ".V1" -> Just (rawGo "true")
    GoVar v | v == vVar -> Nothing
    GoRef (LocalReference v) | v == vVar -> Nothing
    GoRaw { text } | String.contains pat text -> Nothing
    GoBlock inner -> GoBlock <$> substMatchedCharStmts vVar lit inner
    GoFor lbl inner -> GoFor lbl <$> substMatchedCharStmts vVar lit inner
    GoForRange h inner ->
      if String.contains pat h then Nothing
      else GoForRange h <$> substMatchedCharStmts vVar lit inner
    GoIfElse c y n -> GoIfElse <$> go c <*> substMatchedCharStmts vVar lit y <*> substMatchedCharStmts vVar lit n
    GoAssign k e ->
      if k == vVar then Nothing else GoAssign k <$> go e
    GoMutate k e ->
      if String.contains pat k then Nothing else GoMutate k <$> go e
    GoReturn e -> GoReturn <$> go e
    GoCall fn args -> GoCall <$> go fn <*> traverse go args
    GoTypeApply fn tys -> (\f -> GoTypeApply f tys) <$> go fn
    GoSelector e f -> (\e' -> GoSelector e' f) <$> go e
    GoFuncBlock ps inner rt ->
      if Array.any (\(Tuple p _) -> p == vVar) ps then Just (GoFuncBlock ps inner rt)
      else (\inner' -> GoFuncBlock ps inner' rt) <$> substMatchedCharStmts vVar lit inner
    GoFuncLit ps inner ret rt ->
      if Array.any (\(Tuple p _) -> p == vVar) ps then Just (GoFuncLit ps inner ret rt)
      else (\inner' ret' -> GoFuncLit ps inner' ret' rt) <$> substMatchedCharStmts vVar lit inner <*> go ret
    GoConstructor tag sym tys args -> GoConstructor tag sym tys <$> traverse go args
    GoConstructorDict tag args -> GoConstructorDict tag <$> traverse go args
    GoConstructorAccess e sym tys i b -> (\e' -> GoConstructorAccess e' sym tys i b) <$> go e
    GoBoxStructPointer h e -> GoBoxStructPointer h <$> go e
    GoBoxIntArray e -> GoBoxIntArray <$> go e
    GoUnboxIntArray e -> GoUnboxIntArray <$> go e
    GoFreshFilterArray e -> GoFreshFilterArray <$> go e
    GoStructValue n tys args -> GoStructValue n tys <$> traverse go args
    GoRecordDict ty props -> GoRecordDict ty <$> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty <$> go o <*> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateDict o props -> GoRecordUpdateDict <$> go o <*> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic <$> go o <*> pure sz <*> traverse (\(Tuple k v) -> Tuple k <$> go v) u1 <*> traverse (\(Tuple k v) -> Tuple k <$> go v) u2
    GoRecordAccess e f -> (\e' -> GoRecordAccess e' f) <$> go e
    GoStructAccess e f -> (\e' -> GoStructAccess e' f) <$> go e
    GoRecordFieldAccess e f -> (\e' -> GoRecordFieldAccess e' f) <$> go e
    GoRecordAccessStatic e sz idx -> (\e' -> GoRecordAccessStatic e' sz idx) <$> go e
    GoBinOp op l r -> GoBinOp op <$> go l <*> go r
    GoPrefixOp op e -> GoPrefixOp op <$> go e
    GoTypeAssertion e ty -> (\e' -> GoTypeAssertion e' ty) <$> go e
    GoIndex e i -> GoIndex <$> go e <*> go i
    GoIIFE k b body ->
      if k == vVar then GoIIFE k <$> go b <*> pure body
      else GoIIFE k <$> go b <*> go body
    GoLetRec binds body -> GoLetRec <$> traverse (\(Tuple k v) -> Tuple k <$> go v) binds <*> go body
    GoBranch bs d -> GoBranch <$> traverse (\(Tuple c v) -> Tuple <$> go c <*> go v) bs <*> go d
    other -> Just other

-- ============================================================================
-- Pass 5c: Inter-procedural Same-Module __ascii Propagation
-- ============================================================================

type AsciiTarget =
  { asciiSym :: GoSymbol
  , arity :: Int
  , hoistParamIndices :: Array Int
  , hoistParams :: Array String
  }

propagateAsciiDecls :: Array AnalyzedDecl -> Array GoDecl
propagateAsciiDecls analyzed =
  let
    allFnNames :: Set String
    allFnNames = Set.fromFoldable $ Array.mapMaybe
      (\item -> case item.decl of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      analyzed

    directTargets :: Map String AsciiTarget
    directTargets = Map.fromFoldable $ Array.mapMaybe
      (\item -> do
        a <- item.ascii
        if String.stripSuffix (Pattern "___gopurs_ascii") a.name.name /= Nothing
          || Set.member (a.name.name <> "___gopurs_ascii") allFnNames
          || Array.any (\(Tuple p _) -> String.stripPrefix (Pattern "__ascii_") p /= Nothing) a.params then
          Nothing
        else do
          indices <- traverse (\p -> Array.findIndex (\(Tuple name _) -> name == p) a.params) a.hoisted.hoistParams
          Just $ Tuple a.name.name
            { asciiSym: a.name { name = a.name.name <> "___gopurs_ascii" }
            , arity: Array.length a.params
            , hoistParamIndices: indices
            , hoistParams: a.hoisted.hoistParams
            }
      )
      analyzed

    -- Also recognize 1-line forwarding wrappers (`func F(ps...) { return G(args...) }`)
    -- where `G` is in `directTargets` (e.g., MutualTailRec SCC wrappers `parseExpr`/`parseMul`/`parseAtom`).
    wrapperTargets :: Map String { target :: AsciiTarget, fn :: { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType }, calleeAsciiSym :: GoSymbol, callArgs :: Array GoExpr }
    wrapperTargets = Map.fromFoldable $ Array.mapMaybe
      (\item -> case item.decl of
        GoFunctionDecl fn
          | not (Map.member fn.name.name directTargets)
          , String.stripSuffix (Pattern "___gopurs_ascii") fn.name.name == Nothing
          , not (Set.member (fn.name.name <> "___gopurs_ascii") allFnNames) ->
              let
                retCall = case fn.body of
                  GoReturn (GoCall (GoRef (SymbolReference sym)) args) -> Just { sym, args }
                  GoBlock [ GoReturn (GoCall (GoRef (SymbolReference sym)) args) ] -> Just { sym, args }
                  _ -> Nothing
              in do
                { sym, args } <- retCall
                calleeTgt <- Map.lookup sym.name directTargets
                if Array.length args /= calleeTgt.arity then Nothing else pure unit
                mapped <- traverse
                  (\cIdx -> do
                    arg <- Array.index args cIdx
                    pName <- case arg of
                      GoVar v -> Just v
                      _ -> Nothing
                    pIdx <- Array.findIndex (\(Tuple nm _) -> nm == pName) fn.params
                    Just (Tuple pIdx pName))
                  calleeTgt.hoistParamIndices
                Just $ Tuple fn.name.name
                  { target:
                      { asciiSym: fn.name { name = fn.name.name <> "___gopurs_ascii" }
                      , arity: Array.length fn.params
                      , hoistParamIndices: map fst mapped
                      , hoistParams: map snd mapped
                      }
                  , fn: { name: fn.name, params: fn.params, result: fn.result }
                  , calleeAsciiSym: calleeTgt.asciiSym
                  , callArgs: args
                  }
        _ -> Nothing)
      analyzed

    asciiTargets :: Map String AsciiTarget
    asciiTargets = Map.union directTargets (map _.target wrapperTargets)
  in
    if Map.isEmpty asciiTargets then
      map _.decl analyzed
    else
      let
        rewritten = map
          (\item -> case item.ascii of
            Just a ->
              let r = rewriteAsciiCalls asciiTargets a.hoisted.knownAscii a.hoisted.bodyNoPreamble
              in { item, rewrittenBody: Just r.expr, used: r.used }
            Nothing ->
              { item, rewrittenBody: Nothing, used: Set.empty })
          analyzed

        usedDirectly :: Set String
        usedDirectly = foldl (\acc r -> Set.union acc r.used) Set.empty rewritten

        -- If a wrapper is used, its underlying direct target is also used!
        usedTargets :: Set String
        usedTargets = foldl
          (\acc wName -> case Map.lookup wName wrapperTargets of
            Just w | Set.member wName acc ->
              case String.stripSuffix (Pattern "___gopurs_ascii") w.calleeAsciiSym.name of
                Just origCallee -> Set.insert origCallee acc
                Nothing -> acc
            _ -> acc)
          usedDirectly
          (Array.fromFoldable usedDirectly)
        predMap = collectSimpleStringPredicates (map _.decl analyzed)
      in
        if Set.isEmpty usedTargets then
          map _.decl analyzed
        else
          Array.concatMap
            (\r -> case r.item.ascii, r.rewrittenBody of
              Just a, Just bodyNoPreamble ->
                case Map.lookup a.name.name asciiTargets of
                  Just target | Set.member a.name.name usedTargets ->
                    let
                      asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
                      -- Pure ASCII-specialized companion: no bool flag params, no `if __ascii_p`
                      -- branches, and no UTF-16 `StringCharAtCU` / `CharCode` fallback bloat.
                      companionDecl = GoFunctionDecl
                        { name: target.asciiSym
                        , params: a.params
                        , result: a.result
                        , body: simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble
                        }
                      wrapperParams = Array.mapWithIndex
                        (\i (Tuple p ty) -> Tuple (if p == "_" then "__ascii_arg_" <> show i else p) ty)
                        a.params
                      wrapperArgs = map (GoVar <<< fst) wrapperParams
                      asciiChecks = map (\p -> rawGo ("gopurs_runtime.StringIsASCIIFast(" <> p <> ")")) a.hoisted.hoistParams
                      asciiCond = case Array.uncons asciiChecks of
                        Just { head, tail } -> foldl (GoBinOp "&&") head tail
                        Nothing -> rawGo "false"
                      falseDecls = Array.concatMap
                        (\p ->
                          [ rawGo ("__ascii_" <> p <> " := false")
                          , rawGo ("_ = __ascii_" <> p)
                          ])
                        a.hoisted.hoistParams
                      fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                      wrapperDecl = GoFunctionDecl
                        { name: a.name
                        , params: wrapperParams
                        , result: a.result
                        , body: GoBlock
                            ([ GoIfElse asciiCond [ GoReturn (GoCall (GoRef (SymbolReference target.asciiSym)) wrapperArgs) ] [] ]
                              <> falseDecls
                              <> fallbackStmts)
                        }
                    in
                      [ companionDecl, wrapperDecl ]
                  _ | not (Set.isEmpty r.used) ->
                    let
                      asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
                      asciiChecks = map (\p -> rawGo ("gopurs_runtime.StringIsASCIIFast(" <> p <> ")")) a.hoisted.hoistParams
                      asciiCond = case Array.uncons asciiChecks of
                        Just { head, tail } -> foldl (GoBinOp "&&") head tail
                        Nothing -> rawGo "false"
                      falseDecls = Array.concatMap
                        (\p ->
                          [ rawGo ("__ascii_" <> p <> " := false")
                          , rawGo ("_ = __ascii_" <> p)
                          ])
                        a.hoisted.hoistParams
                      fastStmts = case simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                      fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                    in
                      [ GoFunctionDecl
                          { name: a.name
                          , params: a.params
                          , result: a.result
                          , body: GoBlock [ GoIfElse asciiCond fastStmts (falseDecls <> fallbackStmts) ]
                          }
                      ]
                  _ ->
                    [ GoFunctionDecl
                        { name: a.name
                        , params: a.params
                        , result: a.result
                        , body: prependStmts a.hoisted.preamble bodyNoPreamble
                        }
                    ]
              _, _ ->
                case r.item.decl of
                  GoFunctionDecl fn
                    | Just w <- Map.lookup fn.name.name wrapperTargets
                    , Set.member fn.name.name usedTargets ->
                        let
                          wComp = GoFunctionDecl
                            { name: w.target.asciiSym
                            , params: w.fn.params
                            , result: w.fn.result
                            , body: GoReturn (GoCall (GoRef (SymbolReference w.calleeAsciiSym)) w.callArgs)
                            }
                        in [ wComp, r.item.decl ]
                  _ -> [ r.item.decl ]
            )
            rewritten

parseLocalLabelDecl :: String -> Maybe String
parseLocalLabelDecl text =
  let
    t = String.trim text
    isPlainLbl lbl =
      lbl /= "" && lbl /= "default"
        && not (String.contains (Pattern " ") lbl)
        && not (String.contains (Pattern "\t") lbl)
        && not (String.contains (Pattern "\n") lbl)
  in case String.stripSuffix (Pattern ": ;") t of
    Just lbl | isPlainLbl lbl -> Just lbl
    _ -> case String.stripSuffix (Pattern ":;") t of
      Just lbl | isPlainLbl lbl -> Just lbl
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | isPlainLbl lbl -> Just lbl
        _ -> Nothing

collectDefinedLocalLabels :: GoExpr -> Set String
collectDefinedLocalLabels = go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss ->
      let acc1 = if lbl == "" then acc else Set.insert lbl acc
      in foldl go acc1 ss
    GoRaw { text } -> case parseLocalLabelDecl text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> foldl go (go acc fn) args
    -- Closures have their own Go label scope; do not descend into them.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

renameDefinedLocalLabels :: Set String -> String -> GoExpr -> GoExpr
renameDefinedLocalLabels labels suffix =
  if Set.isEmpty labels then identity else go
  where
  ren lbl = if Set.member lbl labels then lbl <> suffix else lbl

  rewriteRaw text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl labels -> lbl <> suffix <> ": ;"
      _ -> case String.stripSuffix (Pattern ":;") t of
        Just lbl | Set.member lbl labels -> lbl <> suffix <> ":;"
        _ -> case String.stripSuffix (Pattern ":") t of
          Just lbl | Set.member lbl labels -> lbl <> suffix <> ":"
          _ -> case String.stripPrefix (Pattern "goto ") t of
            Just lbl | Set.member lbl labels -> "goto " <> lbl <> suffix
            _ -> case String.stripPrefix (Pattern "continue ") t of
              Just lbl | Set.member lbl labels -> "continue " <> lbl <> suffix
              _ -> case String.stripPrefix (Pattern "break ") t of
                Just lbl | Set.member lbl labels -> "break " <> lbl <> suffix
                _ -> case String.stripPrefix (Pattern "if false { continue ") t >>= String.stripSuffix (Pattern " }") of
                  Just lbl | Set.member lbl labels -> "if false { continue " <> lbl <> suffix <> " }"
                  _ -> text

  go = case _ of
    GoFor lbl ss -> GoFor (ren lbl) (map go ss)
    GoContinue lbl -> GoContinue (ren lbl)
    GoRaw rec -> GoRaw (rec { text = rewriteRaw rec.text })
    GoBlock ss -> GoBlock (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    -- Closures have their own Go label scope; do not rename labels inside them.
    GoFuncBlock ps ss rt -> GoFuncBlock ps ss rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps ss ret rt
    other -> other

suffixAllLocalLabels :: String -> GoExpr -> GoExpr
suffixAllLocalLabels suffix expr = renameDefinedLocalLabels (collectDefinedLocalLabels expr) suffix expr

type SimpleStringPred = { param :: String, expr :: GoExpr }

collectSimpleStringPredicates :: Array GoDecl -> Map String SimpleStringPred
collectSimpleStringPredicates = foldl step Map.empty
  where
  step acc = case _ of
    GoFunctionDecl fn
      | [ Tuple param TypeString ] <- fn.params
      , fn.result == TypeBool ->
          case extractSingleReturn fn.body of
            Just expr | isPureStringPredExpr param expr ->
              Map.insert fn.name.name { param, expr } acc
            _ -> acc
    _ -> acc

  extractSingleReturn = case _ of
    GoReturn e -> Just e
    GoBlock [ GoReturn e ] -> Just e
    _ -> Nothing

  isPureStringPredExpr param = go
    where
    go = case _ of
      GoVar v -> v == param
      GoInt _ -> true
      GoString _ -> true
      GoRaw { text } ->
        let t = String.trim text
        in t == "true" || t == "false" || (String.stripPrefix (Pattern "byte(") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing)
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoIndex e i -> go e && go i
      GoCall (GoVar fn) [ a ] | fn == "len" || fn == "byte" -> go a
      GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ a ] -> go a
      _ -> false

substVarExpr :: String -> GoExpr -> GoExpr -> GoExpr
substVarExpr target repl = go
  where
  go = case _ of
    GoVar v | v == target -> repl
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoSelector o f -> GoSelector (go o) f
    other -> other

simplifyAsciiTrue :: Map String SimpleStringPred -> Set String -> GoExpr -> GoExpr
simplifyAsciiTrue predMap asciiVars rootExpr =
  optimizeDominatedAsciiChars predMap (goExpr rootExpr)
  where
  orderedVars = Array.sortBy (\a b -> compare (String.length b) (String.length a)) (Array.fromFoldable asciiVars)

  simplifyGuardedCharAt :: String -> String
  simplifyGuardedCharAt text =
    let t = String.trim text
    in case Array.findMap
        (\v -> do
          rest <- String.stripPrefix (Pattern ("if " <> v <> " { ")) t
          idx <- String.indexOf (Pattern " } else { ") rest
          Just (String.take idx rest))
        orderedVars of
      Just fastPart -> fastPart
      Nothing ->
        foldl
          (\acc v ->
            String.replaceAll (Pattern ("&& " <> v <> " && ")) (Replacement "&& ")
              (String.replaceAll (Pattern ("&& " <> v <> " {")) (Replacement "{") acc))
          text
          orderedVars

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts xs = Array.concatMap goStmt xs

  goStmt :: GoExpr -> Array GoExpr
  goStmt = case _ of
    GoIfElse (GoVar v) yes _ | Set.member v asciiVars -> goStmts yes
    GoBlock inner -> [ GoBlock (goStmts inner) ]
    other -> [ goExpr other ]

  goExpr :: GoExpr -> GoExpr
  goExpr = case _ of
    -- Collapse `func(_s string) int64 { if __ascii { return int64(len(_s)) }; return StringLengthCU(_s) }(sVar)` -> `int64(len(sVar))`
    GoCall (GoFuncBlock [ Tuple "_s" TypeString ] [ GoIfElse (GoVar v) [ GoReturn (GoRaw { text: "int64(len(_s))" }) ] [], _ ] TypeInt64) [ sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoVar "int64") [ GoCall (GoVar "len") [ goExpr sExpr ] ]
    GoIfElse (GoVar v) yes _ | Set.member v asciiVars -> GoBlock (goStmts yes)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoBlock inner -> GoBlock (goStmts inner)
    GoFor lbl inner -> GoFor lbl (goStmts inner)
    GoForRange hdr inner -> GoForRange hdr (goStmts inner)
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    GoTypeApply fn tys -> GoTypeApply (goExpr fn) tys
    GoSelector e f -> GoSelector (goExpr e) f
    GoFuncBlock ps inner rt -> GoFuncBlock ps (goStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (goStmts inner) (goExpr ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map goExpr args)
    GoConstructorDict tag args -> GoConstructorDict tag (map goExpr args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr e)
    GoBoxIntArray e -> GoBoxIntArray (goExpr e)
    GoUnboxIntArray e -> GoUnboxIntArray (goExpr e)
    GoFreshFilterArray e -> GoFreshFilterArray (goExpr e)
    GoStructValue n tys args -> GoStructValue n tys (map goExpr args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (goExpr o) sz
        (map (\(Tuple k v) -> Tuple k (goExpr v)) u1)
        (map (\(Tuple k v) -> Tuple k (goExpr v)) u2)
    GoRecordAccess e f -> GoRecordAccess (goExpr e) f
    GoStructAccess e f -> GoStructAccess (goExpr e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr e) sz idx
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoTypeAssertion e ty -> GoTypeAssertion (goExpr e) ty
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoIIFE k b body -> GoIIFE k (goExpr b) (goExpr body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr v)) binds) (goExpr body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr c) (goExpr v)) bs) (goExpr d)
    GoRaw rec -> GoRaw (rec { text = simplifyGuardedCharAt rec.text })
    other -> other

-- | Inside proven-ASCII blocks where `v := struct{V0 string; V1 bool}{c, ok}`
-- | comes from a 1-byte ASCII slice (`if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`),
-- | any use of `v.V0` dominated by `v.V1 == true` is guaranteed to have `len(v.V0) == 1`
-- | and `v.V0[0] < 0x80`. Lower `CharCode(v.V0)` -> `int64(v.V0[0])` and 6-branch
-- | string-ordered range checks (`c >= 'a' && c <= 'z'`) -> `(v.V0[0] >= byte(a)) && (v.V0[0] <= byte(z))`.
optimizeDominatedAsciiChars :: Map String SimpleStringPred -> GoExpr -> GoExpr
optimizeDominatedAsciiChars predMap = goExpr Set.empty Set.empty
  where
  -- Track `cVar -> okVar` pairs set by pure-ASCII `if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`.
  parsePureAsciiAssign :: String -> Maybe (Tuple String String)
  parsePureAsciiAssign text = do
    let t = String.trim text
    r1 <- String.stripPrefix (Pattern "if uint64(") t
    idx1 <- String.indexOf (Pattern ") < uint64(len(") r1
    let iVar = String.take idx1 r1
    let r2 = String.drop (idx1 + 15) r1
    idx2 <- String.indexOf (Pattern ")) { ") r2
    let sVar = String.take idx2 r2
    let r3 = String.drop (idx2 + 5) r2
    idx3 <- String.indexOf (Pattern " = ") r3
    let cVar = String.take idx3 r3
    let r4 = String.drop (idx3 + 3) r3
    r5 <- String.stripPrefix (Pattern (sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; ")) r4
    okVar <- String.stripSuffix (Pattern " = true }") r5
    Just (Tuple cVar okVar)

  stripOuterParens :: String -> String
  stripOuterParens s =
    let t = String.trim s
    in case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
      Just inner -> stripOuterParens inner
      Nothing -> t

  -- Helper to extract `(varName, field)` from GoSelector, GoStructAccess, or GoRaw (`v.V0` / `v.V1`).
  matchFieldOfVar :: GoExpr -> Maybe (Tuple String String)
  matchFieldOfVar = case _ of
    GoSelector (GoVar v) f -> Just (Tuple v f)
    GoStructAccess (GoVar v) f -> Just (Tuple v f)
    GoRaw { text } ->
      let t = stripOuterParens text
      in case String.split (Pattern ".") t of
        [ v, f ]
          | (f == "V0" || f == "V1")
          , v /= ""
          , not (String.contains (Pattern " ") v)
          , not (String.contains (Pattern "(") v)
          , not (String.contains (Pattern ")") v) ->
              Just (Tuple v f)
        _ -> Nothing
    _ -> Nothing

  -- Collect all `v` guaranteed `v.V1 == true` when `cond` evaluates to true.
  extractTrueConfirmed :: Set String -> GoExpr -> Set String
  extractTrueConfirmed asciiMaybes = go
    where
    go = case _ of
      e | Just (Tuple v "V1") <- matchFieldOfVar e, Set.member v asciiMaybes -> Set.singleton v
      GoBinOp "&&" l r -> Set.union (go l) (go r)
      _ -> Set.empty

  isByteLit :: GoExpr -> Boolean
  isByteLit = case _ of
    GoCall (GoVar "byte") [ GoInt _ ] -> true
    GoRaw { text } ->
      let t = String.trim text
      in String.stripPrefix (Pattern "byte(") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing
    _ -> false

  -- Match `(len(x) == 0 || x[0] < byte(lo)) != true` -> `x[0] >= byte(lo)` when `x = v.V0` and `v` is confirmed.
  matchGeByte :: Set String -> GoExpr -> Maybe GoExpr
  matchGeByte confirmed = case _ of
    GoBinOp "!="
      (GoBinOp "||"
        (GoBinOp "==" (GoCall (GoVar "len") [ x1 ]) (GoInt 0))
        (GoBinOp "<" (GoIndex x2 (GoInt 0)) loByte))
      (GoRaw { text: "true" })
      | isByteLit loByte
      , Just (Tuple v1 "V0") <- matchFieldOfVar x1
      , Just (Tuple v2 "V0") <- matchFieldOfVar x2
      , v1 == v2 && Set.member v1 confirmed ->
          Just (GoBinOp ">=" (GoIndex x1 (GoInt 0)) loByte)
    _ -> Nothing

  -- Match `(len(x) > 0 && (x[0] > byte(hi) || (x[0] == byte(hi) && len(x) > 1))) != true` -> `x[0] <= byte(hi)`
  matchLeByte :: Set String -> GoExpr -> Maybe GoExpr
  matchLeByte confirmed = case _ of
    GoBinOp "!="
      (GoBinOp "&&"
        (GoBinOp ">" (GoCall (GoVar "len") [ x1 ]) (GoInt 0))
        (GoBinOp "||"
          (GoBinOp ">" (GoIndex x2 (GoInt 0)) hiByte)
          (GoBinOp "&&"
            (GoBinOp "==" (GoIndex x3 (GoInt 0)) hiByte2)
            (GoBinOp ">" (GoCall (GoVar "len") [ x4 ]) (GoInt 1)))))
      (GoRaw { text: "true" })
      | isByteLit hiByte && hiByte == hiByte2
      , Just (Tuple v1 "V0") <- matchFieldOfVar x1
      , Just (Tuple v2 "V0") <- matchFieldOfVar x2
      , Just (Tuple v3 "V0") <- matchFieldOfVar x3
      , Just (Tuple v4 "V0") <- matchFieldOfVar x4
      , v1 == v2 && v1 == v3 && v1 == v4 && Set.member v1 confirmed ->
          Just (GoBinOp "<=" (GoIndex x1 (GoInt 0)) hiByte)
    _ -> Nothing

  goStmts :: Set String -> Set String -> Array GoExpr -> Array GoExpr
  goStmts asciiMaybes confirmed rawStmts =
    let
      stmts = Array.concatMap (\s -> case s of
        GoBlock inner -> inner
        other -> [ other ]) rawStmts
    in (foldl step { pairs: Map.empty, maybes: asciiMaybes, out: [] } stmts).out
    where
    step st stmt = case stmt of
      GoRaw { text } ->
        case parsePureAsciiAssign text of
          Just (Tuple cVar okVar) ->
            st { pairs = Map.insert cVar okVar st.pairs, out = Array.snoc st.out stmt }
          Nothing ->
            st { out = Array.snoc st.out stmt }
      GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cVar, GoVar okVar ])
        | Map.lookup cVar st.pairs == Just okVar ->
            st { maybes = Set.insert v st.maybes, out = Array.snoc st.out stmt }
      _ ->
        st { out = Array.snoc st.out (goExpr st.maybes confirmed stmt) }

  goExpr :: Set String -> Set String -> GoExpr -> GoExpr
  goExpr asciiMaybes confirmed expr =
    case matchGeByte confirmed expr of
      Just r -> r
      Nothing -> case matchLeByte confirmed expr of
        Just r -> r
        Nothing -> case expr of
          GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed ->
                GoCall (GoVar "int64") [ GoIndex x (GoInt 0) ]
          GoCall callee [ x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed
            , Just pred <- lookupPred callee ->
                goExpr asciiMaybes confirmed (substVarExpr pred.param x pred.expr)
          GoBinOp "&&" l r ->
            let
              l' = goExpr asciiMaybes confirmed l
              confirmedR = Set.union confirmed (extractTrueConfirmed asciiMaybes l)
            in GoBinOp "&&" l' (goExpr asciiMaybes confirmedR r)
          GoIfElse c y n ->
            let
              c' = goExpr asciiMaybes confirmed c
              confirmedYes = Set.union confirmed (extractTrueConfirmed asciiMaybes c)
              confirmedNo = case c of
                GoPrefixOp "!" inner -> Set.union confirmed (extractTrueConfirmed asciiMaybes inner)
                _ -> confirmed
            in GoIfElse c' (goStmts asciiMaybes confirmedYes y) (goStmts asciiMaybes confirmedNo n)
          GoBlock inner -> GoBlock (goStmts asciiMaybes confirmed inner)
          GoFor lbl inner -> GoFor lbl (goStmts asciiMaybes confirmed inner)
          GoForRange hdr inner -> GoForRange hdr (goStmts asciiMaybes confirmed inner)
          GoAssign k e -> GoAssign k (goExpr asciiMaybes confirmed e)
          GoMutate k e -> GoMutate k (goExpr asciiMaybes confirmed e)
          GoReturn e -> GoReturn (goExpr asciiMaybes confirmed e)
          GoCall fn args -> GoCall (goExpr asciiMaybes confirmed fn) (map (goExpr asciiMaybes confirmed) args)
          GoTypeApply fn tys -> GoTypeApply (goExpr asciiMaybes confirmed fn) tys
          GoSelector e f -> GoSelector (goExpr asciiMaybes confirmed e) f
          GoFuncBlock ps inner rt ->
            let
              shadow = Set.fromFoldable (map fst ps)
              m' = Set.difference asciiMaybes shadow
              c' = Set.difference confirmed shadow
            in GoFuncBlock ps (goStmts m' c' inner) rt
          GoFuncLit ps inner ret rt ->
            let
              shadow = Set.fromFoldable (map fst ps)
              m' = Set.difference asciiMaybes shadow
              c' = Set.difference confirmed shadow
            in GoFuncLit ps (goStmts m' c' inner) (goExpr m' c' ret) rt
          GoConstructor tag sym tys args -> GoConstructor tag sym tys (map (goExpr asciiMaybes confirmed) args)
          GoConstructorDict tag args -> GoConstructorDict tag (map (goExpr asciiMaybes confirmed) args)
          GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr asciiMaybes confirmed e) sym tys i b
          GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr asciiMaybes confirmed e)
          GoBoxIntArray e -> GoBoxIntArray (goExpr asciiMaybes confirmed e)
          GoUnboxIntArray e -> GoUnboxIntArray (goExpr asciiMaybes confirmed e)
          GoFreshFilterArray e -> GoFreshFilterArray (goExpr asciiMaybes confirmed e)
          GoStructValue n tys args -> GoStructValue n tys (map (goExpr asciiMaybes confirmed) args)
          GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr asciiMaybes confirmed o) (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr asciiMaybes confirmed o) (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateStatic o sz u1 u2 ->
            GoRecordUpdateStatic (goExpr asciiMaybes confirmed o) sz
              (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) u1)
              (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) u2)
          GoRecordAccess e f -> GoRecordAccess (goExpr asciiMaybes confirmed e) f
          GoStructAccess e f -> GoStructAccess (goExpr asciiMaybes confirmed e) f
          GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr asciiMaybes confirmed e) f
          GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr asciiMaybes confirmed e) sz idx
          GoBinOp op l r -> GoBinOp op (goExpr asciiMaybes confirmed l) (goExpr asciiMaybes confirmed r)
          GoPrefixOp op e -> GoPrefixOp op (goExpr asciiMaybes confirmed e)
          GoTypeAssertion e ty -> GoTypeAssertion (goExpr asciiMaybes confirmed e) ty
          GoIndex e i -> GoIndex (goExpr asciiMaybes confirmed e) (goExpr asciiMaybes confirmed i)
          GoIIFE k b body -> GoIIFE k (goExpr asciiMaybes confirmed b) (goExpr (Set.delete k asciiMaybes) (Set.delete k confirmed) body)
          GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) binds) (goExpr asciiMaybes confirmed body)
          GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr asciiMaybes confirmed c) (goExpr asciiMaybes confirmed v)) bs) (goExpr asciiMaybes confirmed d)
          other -> other

  lookupPred :: GoExpr -> Maybe SimpleStringPred
  lookupPred = case _ of
    GoRef (SymbolReference sym) -> Map.lookup sym.name predMap
    GoRef (LocalReference name) -> Map.lookup name predMap
    GoVar name -> Map.lookup name predMap
    _ -> Nothing

-- | Post-SliceProducerFusion loop-level ASCII versioning:
-- | When a function declares one or more `__ascii_<p>` booleans and contains a
-- | `GoFor` loop that tests them inside the loop body, split the `GoFor` into
-- | `if __ascii_p1 && ... { <ASCII-specialized fast loop> } else { <UTF-16 fallback loop> }`,
-- | renaming ONLY labels defined inside the duplicated loop so outer gotos stay intact.
versionAsciiLoops :: Array GoDecl -> Array GoDecl
versionAsciiLoops decls =
  let
    predMap = collectSimpleStringPredicates decls
  in
    map (rewriteDecl predMap) decls
  where
  rewriteDecl predMap = case _ of
    GoFunctionDecl fn ->
      let
        body1 = hoistConstBorrowArrays fn.body
        body2 = versionExpr predMap Set.empty body1
      in
        GoFunctionDecl (fn { body = body2 })
    other -> other

  -- Hoist loop-invariant `gopurs_runtime.Borrow{String,Int,Float}Array(Get_*())`
  -- calls out of enclosing `GoFor` / `GoForRange` loops (top-level pure cached
  -- getters are immutable, so hoisting avoids repeated `sync.Once` atomic loads).
  hoistConstBorrowArrays :: GoExpr -> GoExpr
  hoistConstBorrowArrays = goOuter 0 >>> _.expr
    where
    isBorrowConst = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") bfn) [ GoCall (GoRef (SymbolReference sym)) [] ]
        | (bfn == "BorrowStringArray" || bfn == "BorrowIntArray" || bfn == "BorrowFloatArray")
        , String.stripPrefix (Pattern "Get_") sym.name /= Nothing ->
            Just (bfn <> ":" <> sym.name)
      _ -> Nothing

    hoistInLoop :: Int -> GoExpr -> { nextId :: Int, decls :: Array GoExpr, byKey :: Map String String, expr :: GoExpr }
    hoistInLoop id0 root =
      let
        r = rw { nextId: id0, decls: [], byKey: Map.empty } root
      in { nextId: r.st.nextId, decls: r.st.decls, byKey: r.st.byKey, expr: r.expr }
      where
      rw st expr = case isBorrowConst expr of
        Just key -> case Map.lookup key st.byKey of
          Just v -> { st, expr: GoVar v }
          Nothing ->
            let
              v = "__hoist_arr_" <> show st.nextId
              st' =
                { nextId: st.nextId + 1
                , decls: st.decls <> [ GoAssign v expr, GoMutate "_" (GoVar v) ]
                , byKey: Map.insert key v st.byKey
                }
            in { st: st', expr: GoVar v }
        Nothing -> case expr of
          GoBlock ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoBlock r.xs }
          GoFor lbl ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoFor lbl r.xs }
          GoForRange hdr ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoForRange hdr r.xs }
          GoIfElse c y n ->
            let
              rc = rw st c
              ry = rwList rc.st y
              rn = rwList ry.st n
            in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
          GoAssign k e ->
            let r = rw st e
            in { st: r.st, expr: GoAssign k r.expr }
          GoMutate k e ->
            let r = rw st e
            in { st: r.st, expr: GoMutate k r.expr }
          GoReturn e ->
            let r = rw st e
            in { st: r.st, expr: GoReturn r.expr }
          GoCall (GoFuncBlock [] ss rt) [] ->
            let r = rwList st ss
            in { st: r.st, expr: GoCall (GoFuncBlock [] r.xs rt) [] }
          GoCall (GoFuncLit [] ss ret rt) [] ->
            let
              rs = rwList st ss
              re = rw rs.st ret
            in { st: re.st, expr: GoCall (GoFuncLit [] rs.xs re.expr rt) [] }
          GoCall fn args ->
            let
              rf = rw st fn
              ra = rwList rf.st args
            in { st: ra.st, expr: GoCall rf.expr ra.xs }
          GoBinOp op l r ->
            let
              rl = rw st l
              rr = rw rl.st r
            in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
          GoPrefixOp op e ->
            let r = rw st e
            in { st: r.st, expr: GoPrefixOp op r.expr }
          GoStructValue n tys args ->
            let r = rwList st args
            in { st: r.st, expr: GoStructValue n tys r.xs }
          GoRecordDict ty ps ->
            let r = foldl (\a (Tuple k e) -> let re = rw a.st e in { st: re.st, ps: Array.snoc a.ps (Tuple k re.expr) }) { st, ps: [] } ps
            in { st: r.st, expr: GoRecordDict ty r.ps }
          GoRecordUpdateNative ty o ps ->
            let
              ro = rw st o
              r = foldl (\a (Tuple k e) -> let re = rw a.st e in { st: re.st, ps: Array.snoc a.ps (Tuple k re.expr) }) { st: ro.st, ps: [] } ps
            in { st: r.st, expr: GoRecordUpdateNative ty ro.expr r.ps }
          other -> { st, expr: other }

      rwList st xs = foldl (\a x -> let r = rw a.st x in { st: r.st, xs: Array.snoc a.xs r.expr }) { st, xs: [] } xs

    goOuter id0 = case _ of
      loop@(GoFor _ _) ->
        let r = hoistInLoop id0 loop
        in if Array.null r.decls then { nextId: id0, expr: loop }
           else { nextId: r.nextId, expr: GoBlock (r.decls <> [ r.expr ]) }
      loop@(GoForRange _ _) ->
        let r = hoistInLoop id0 loop
        in if Array.null r.decls then { nextId: id0, expr: loop }
           else { nextId: r.nextId, expr: GoBlock (r.decls <> [ r.expr ]) }
      GoBlock ss ->
        let r = goOuterList id0 ss
        in { nextId: r.nextId, expr: GoBlock r.xs }
      GoIfElse c y n ->
        let
          ry = goOuterList id0 y
          rn = goOuterList ry.nextId n
        in { nextId: rn.nextId, expr: GoIfElse c ry.xs rn.xs }
      GoFuncBlock ps ss rt ->
        let r = goOuterList id0 ss
        in { nextId: r.nextId, expr: GoFuncBlock ps r.xs rt }
      GoFuncLit ps ss ret rt ->
        let
          rs = goOuterList id0 ss
          re = goOuter rs.nextId ret
        in { nextId: re.nextId, expr: GoFuncLit ps rs.xs re.expr rt }
      GoAssign k e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoAssign k r.expr }
      GoMutate k e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoMutate k r.expr }
      GoReturn e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoReturn r.expr }
      GoCall fn args ->
        let
          rf = goOuter id0 fn
          ra = goOuterList rf.nextId args
        in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
      other -> { nextId: id0, expr: other }

    goOuterList id0 xs = foldl (\a x -> let r = goOuter a.nextId x in { nextId: r.nextId, xs: Array.snoc a.xs r.expr }) { nextId: id0, xs: [] } xs

  parseDeclaredAsciiVar :: GoExpr -> Maybe String
  parseDeclaredAsciiVar = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "__ascii_") t of
        Just rest -> case String.indexOf (Pattern " := ") rest of
          Just idx ->
            let rhs = String.trim (String.drop (idx + 4) rest)
            in if rhs == "false" || rhs == "true" then Nothing
               else Just ("__ascii_" <> String.take idx rest)
          Nothing -> Nothing
        Nothing -> Nothing
    _ -> Nothing

  collectUsedAsciiVars :: Set String -> GoExpr -> Set String
  collectUsedAsciiVars avail = go Set.empty
    where
    availList = Array.fromFoldable avail
    go acc = case _ of
      GoVar v | Set.member v avail -> Set.insert v acc
      GoRaw { text } ->
        foldl (\a v -> if String.contains (Pattern v) text then Set.insert v a else a) acc availList
      GoBlock ss -> foldl go acc ss
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoAssign _ e -> go acc e
      GoMutate _ e -> go acc e
      GoReturn e -> go acc e
      GoCall fn args -> foldl go (go acc fn) args
      GoTypeApply fn _ -> go acc fn
      GoSelector e _ -> go acc e
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss ret _ -> go (foldl go acc ss) ret
      GoBinOp _ l r -> go (go acc l) r
      GoPrefixOp _ e -> go acc e
      GoIndex e i -> go (go acc e) i
      GoStructValue _ _ args -> foldl go acc args
      GoConstructor _ _ _ args -> foldl go acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
      _ -> acc

  versionExpr :: Map String SimpleStringPred -> Set String -> GoExpr -> GoExpr
  versionExpr predMap = go
    where
    versionLoop avail loop =
      let used = collectUsedAsciiVars avail loop
      in if Set.isEmpty used then loop
         else
           let
             cond = case Array.uncons (Array.fromFoldable used) of
               Just { head, tail } -> foldl (\a v -> GoBinOp "&&" a (GoVar v)) (GoVar head) tail
               Nothing -> rawGo "false"
             fastLoop = simplifyAsciiTrue predMap used loop
             slowLoop = suffixAllLocalLabels "__avfb" loop
           in GoIfElse cond [ fastLoop ] [ slowLoop ]

    goStmts :: Set String -> Array GoExpr -> Array GoExpr
    goStmts avail0 = _.out <<< foldl
      (\acc stmt ->
        let
          stmt' = go acc.avail stmt
          avail' = case parseDeclaredAsciiVar stmt of
            Just v -> Set.insert v acc.avail
            Nothing -> acc.avail
        in { avail: avail', out: Array.snoc acc.out stmt' })
      { avail: avail0, out: [] }

    go :: Set String -> GoExpr -> GoExpr
    go avail = case _ of
      loop@(GoFor lbl ss) ->
        let used = collectUsedAsciiVars avail loop
        in if Set.isEmpty used then GoFor lbl (goStmts avail ss)
           else versionLoop avail loop
      loop@(GoForRange hdr ss) ->
        let used = collectUsedAsciiVars avail loop
        in if Set.isEmpty used then GoForRange hdr (goStmts avail ss)
           else versionLoop avail loop
      GoBlock ss -> GoBlock (goStmts avail ss)
      GoIfElse c y n -> GoIfElse (go avail c) (goStmts avail y) (goStmts avail n)
      GoAssign k e -> GoAssign k (go avail e)
      GoMutate k e -> GoMutate k (go avail e)
      GoReturn e -> GoReturn (go avail e)
      GoCall fn args -> GoCall (go avail fn) (map (go avail) args)
      GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts avail ss) rt
      GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts avail ss) (go avail ret) rt
      other -> other

rewriteAsciiCalls :: Map String AsciiTarget -> Map String String -> GoExpr -> { expr :: GoExpr, used :: Set String }
rewriteAsciiCalls targets = go
  where
  goStmts known stmts =
    foldl
      (\acc stmt ->
        let
          r = go acc.known stmt
          nextKnown = case stmt of
            GoAssign k (GoVar src) -> case Map.lookup src acc.known of
              Just asciiVar -> Map.insert k asciiVar acc.known
              Nothing -> Map.delete k acc.known
            GoAssign k _ -> Map.delete k acc.known
            GoMutate k _ | String.indexOf (Pattern "var ") k /= Just 0 -> Map.delete k acc.known
            _ -> acc.known
        in
          { known: nextKnown, stmts: Array.snoc acc.stmts r.expr, used: Set.union acc.used r.used }
      )
      { known, stmts: [], used: Set.empty }
      stmts

  goExprs known exprs =
    foldl
      (\acc e ->
        let r = go known e
        in { exprs: Array.snoc acc.exprs r.expr, used: Set.union acc.used r.used })
      { exprs: [], used: Set.empty }
      exprs

  goProps :: forall k. Map String String -> Array (Tuple k GoExpr) -> { props :: Array (Tuple k GoExpr), used :: Set String }
  goProps known props =
    foldl
      (\acc (Tuple k v) ->
        let r = go known v
        in { props: Array.snoc acc.props (Tuple k r.expr), used: Set.union acc.used r.used })
      { props: [], used: Set.empty }
      props

  go :: Map String String -> GoExpr -> { expr :: GoExpr, used :: Set String }
  go known = case _ of
    GoCall (GoRef (SymbolReference sym)) args ->
      let ra = goExprs known args
      in case Map.lookup sym.name targets of
        Just target | Array.length ra.exprs == target.arity ->
          let
            allKnown = Array.all
              (\idx -> case Array.index ra.exprs idx of
                Just (GoVar v) -> Map.member v known
                _ -> false)
              target.hoistParamIndices
          in if allKnown then
              { expr: GoCall (GoRef (SymbolReference target.asciiSym)) ra.exprs
              , used: Set.insert sym.name ra.used
              }
            else
              { expr: GoCall (GoRef (SymbolReference sym)) ra.exprs, used: ra.used }
        _ ->
          { expr: GoCall (GoRef (SymbolReference sym)) ra.exprs, used: ra.used }
    GoCall fn args ->
      let
        rf = go known fn
        ra = goExprs known args
      in { expr: GoCall rf.expr ra.exprs, used: Set.union rf.used ra.used }
    GoBlock inner ->
      let r = goStmts known inner
      in { expr: GoBlock r.stmts, used: r.used }
    GoFor lbl inner ->
      let r = goStmts known inner
      in { expr: GoFor lbl r.stmts, used: r.used }
    GoForRange hdr inner ->
      let r = goStmts known inner
      in { expr: GoForRange hdr r.stmts, used: r.used }
    GoIfElse c y n ->
      let
        rc = go known c
        ry = goStmts known y
        rn = goStmts known n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, used: Set.union rc.used (Set.union ry.used rn.used) }
    GoAssign k e ->
      let r = go known e
      in { expr: GoAssign k r.expr, used: r.used }
    GoMutate k e ->
      let r = go known e
      in { expr: GoMutate k r.expr, used: r.used }
    GoReturn e ->
      let r = go known e
      in { expr: GoReturn r.expr, used: r.used }
    GoTypeApply fn tys ->
      let r = go known fn
      in { expr: GoTypeApply r.expr tys, used: r.used }
    GoSelector e f ->
      let r = go known e
      in { expr: GoSelector r.expr f, used: r.used }
    GoFuncBlock ps inner rt ->
      let
        known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
        r = goStmts known' inner
      in { expr: GoFuncBlock ps r.stmts rt, used: r.used }
    GoFuncLit ps inner ret rt ->
      let
        known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
        rb = goStmts known' inner
        rr = go rb.known ret
      in { expr: GoFuncLit ps rb.stmts rr.expr rt, used: Set.union rb.used rr.used }
    GoConstructor tag sym tys args ->
      let r = goExprs known args
      in { expr: GoConstructor tag sym tys r.exprs, used: r.used }
    GoConstructorDict tag args ->
      let r = goExprs known args
      in { expr: GoConstructorDict tag r.exprs, used: r.used }
    GoConstructorAccess e sym tys i b ->
      let r = go known e
      in { expr: GoConstructorAccess r.expr sym tys i b, used: r.used }
    GoBoxStructPointer h e ->
      let r = go known e
      in { expr: GoBoxStructPointer h r.expr, used: r.used }
    GoBoxIntArray e ->
      let r = go known e
      in { expr: GoBoxIntArray r.expr, used: r.used }
    GoUnboxIntArray e ->
      let r = go known e
      in { expr: GoUnboxIntArray r.expr, used: r.used }
    GoFreshFilterArray e ->
      let r = go known e
      in { expr: GoFreshFilterArray r.expr, used: r.used }
    GoStructValue n tys args ->
      let r = goExprs known args
      in { expr: GoStructValue n tys r.exprs, used: r.used }
    GoRecordDict ty props ->
      let r = goProps known props
      in { expr: GoRecordDict ty r.props, used: r.used }
    GoRecordUpdateNative ty o props ->
      let
        ro = go known o
        rp = goProps known props
      in { expr: GoRecordUpdateNative ty ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateDict o props ->
      let
        ro = go known o
        rp = goProps known props
      in { expr: GoRecordUpdateDict ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = go known o
        r1 = goProps known u1
        r2 = goProps known u2
      in { expr: GoRecordUpdateStatic ro.expr sz r1.props r2.props, used: Set.union ro.used (Set.union r1.used r2.used) }
    GoRecordAccess e f ->
      let r = go known e
      in { expr: GoRecordAccess r.expr f, used: r.used }
    GoStructAccess e f ->
      let r = go known e
      in { expr: GoStructAccess r.expr f, used: r.used }
    GoRecordFieldAccess e f ->
      let r = go known e
      in { expr: GoRecordFieldAccess r.expr f, used: r.used }
    GoRecordAccessStatic e sz idx ->
      let r = go known e
      in { expr: GoRecordAccessStatic r.expr sz idx, used: r.used }
    GoBinOp op l r ->
      let
        rl = go known l
        rr = go known r
      in { expr: GoBinOp op rl.expr rr.expr, used: Set.union rl.used rr.used }
    GoPrefixOp op e ->
      let r = go known e
      in { expr: GoPrefixOp op r.expr, used: r.used }
    GoTypeAssertion e ty ->
      let r = go known e
      in { expr: GoTypeAssertion r.expr ty, used: r.used }
    GoIndex e i ->
      let
        re = go known e
        ri = go known i
      in { expr: GoIndex re.expr ri.expr, used: Set.union re.used ri.used }
    GoIIFE k b body ->
      let
        rb = go known b
        rbody = go (Map.delete k known) body
      in { expr: GoIIFE k rb.expr rbody.expr, used: Set.union rb.used rbody.used }
    GoLetRec binds body ->
      let
        known' = foldl (\m (Tuple k _) -> Map.delete k m) known binds
        rb = goProps known' binds
        rbody = go known' body
      in { expr: GoLetRec rb.props rbody.expr, used: Set.union rb.used rbody.used }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go known c
              rv = go known v
            in { items: Array.snoc acc.items (Tuple rc.expr rv.expr), used: Set.union acc.used (Set.union rc.used rv.used) })
          { items: [], used: Set.empty }
          bs
        rd = go known d
      in { expr: GoBranch rbs.items rd.expr, used: Set.union rbs.used rd.used }
    other -> { expr: other, used: Set.empty }

-- ============================================================================
-- Pass 3b: Same-Module 2-List FIFO Pop Helper Recognition
-- ============================================================================

collectFifoPopHelpers :: Array GoDecl -> Map String FifoPopHelper
collectFifoPopHelpers decls =
  Map.fromFoldable (Array.mapMaybe matchDecl decls)
  where
  matchDecl :: GoDecl -> Maybe (Tuple String FifoPopHelper)
  matchDecl = case _ of
    GoFunctionDecl fn -> do
      helper <- matchFifoPopHelperFn fn.params fn.result fn.body
      Just (Tuple fn.name.name helper)
    _ -> Nothing

matchFifoPopHelperFn
  :: Array (Tuple String GoType)
  -> GoType
  -> GoExpr
  -> Maybe FifoPopHelper
matchFifoPopHelperFn params result body = do
  Tuple qParam qTy <- case params of
    [ p ] -> Just p
    _ -> Nothing
  Tuple f0 f1 <- case qTy of
    TypeRecord [ Tuple n0 (TypeStructPointer p0), Tuple n1 (TypeStructPointer p1) ]
      | p0.structName == "Constructor_Data_List_Types_Cons"
      , p1.structName == "Constructor_Data_List_Types_Cons"
      , p0.fullPath == p1.fullPath ->
          Just (Tuple n0 n1)
    _ -> Nothing
  returnsUnboxedTuple2 <- case result of
    TypeStructValue "Data.Maybe.Maybe" [ TypeStructValue "Data.Tuple.Tuple" [ elemRetTy, retQTy ], TypeBool ]
      | retQTy == qTy ->
          case elemRetTy of
            TypeStructValue "Data.Tuple.Tuple" [ _, _ ] -> Just true
            _ -> Just false
    _ -> Nothing
  let
    flat = flattenGoBlocks (case body of
      GoBlock xs -> xs
      other -> [ other ])
  -- Try both (front, back) field orientations.
  case matchHelperBody qParam f0 f1 returnsUnboxedTuple2 flat of
    Just h -> Just h
    Nothing -> matchHelperBody qParam f1 f0 returnsUnboxedTuple2 flat

matchHelperBody :: String -> String -> String -> Boolean -> Array GoExpr -> Maybe FifoPopHelper
matchHelperBody qParam frontField backField returnsUnboxedTuple2 stmts = do
  -- Expect `var tOut ...`, then branch 1 (`front != nil`), branch 2 (`front == nil`),
  -- optional Fail branch, `end_branch_*:`, `return tOut`.
  let n = Array.length stmts
  if n < 12 then Nothing
  else do
    s0 <- Array.index stmts 0
    tOut <- case s0 of
      GoRaw { text } -> parseVarDeclName text
      _ -> Nothing
    lastS <- Array.index stmts (n - 1)
    prevS <- Array.index stmts (n - 2)
    endLbl <- case prevS, lastS of
      GoRaw { text: lbl }, GoReturn (GoVar r) | r == tOut -> String.stripSuffix (Pattern ":") lbl
      _, _ -> Nothing
    let mid = Array.slice 1 (n - 2) stmts
    case Array.slice 0 10 mid of
      [ GoRaw l1, GoRaw d1, u1, GoIfElse (GoRaw c1) arm1 [], GoRaw r1
      , GoRaw l2, GoRaw d2, u2, GoIfElse (GoRaw c2) arm2 [], GoRaw r2
      ] | l1.text == "{" && r1.text == "}" && l2.text == "{" && r2.text == "}" -> do
          tag1 <- extractQueueFieldTagVar qParam frontField d1.text
          tag2 <- extractQueueFieldTagVar qParam frontField d2.text
          if not (isIgnorableBlankUse tag1 u1) || not (isIgnorableBlankUse tag2 u2) then Nothing
          else if c1.text /= ("(" <> tag1 <> " != nil)") || c2.text /= ("(" <> tag2 <> " == nil)") then Nothing
          else do
            checkFrontPopArm qParam frontField tOut endLbl (flattenGoBlocks arm1)
            checkBackRevPopArm qParam frontField backField tOut endLbl (flattenGoBlocks arm2)
            Just { frontField, backField, returnsUnboxedTuple2 }
      _ -> Nothing

extractQueueFieldTagVar :: String -> String -> String -> Maybe String
extractQueueFieldTagVar qParam field declText = do
  rest <- String.stripPrefix (Pattern "var ") declText
  spIdx <- String.indexOf (Pattern " ") rest
  let tagVar = String.take spIdx rest
  let afterTag = String.drop (spIdx + 1) rest
  _ <- String.stripSuffix (Pattern (" = " <> qParam <> ".P_" <> field)) afterTag
  Just tagVar

isHelperHeadExpr :: String -> String -> Maybe String -> GoExpr -> Boolean
isHelperHeadExpr qParam frontField mbRev e =
  let
    src = case mbRev of
      Nothing -> PopInlineFront
      Just rev -> PopInlineRev rev
  in
    if isPoppedHeadExpr qParam frontField src e then true
    else case e of
      -- Unbox Tuple2 IIFE: func() struct{V0 T0; V1 T1} { _tp := <head>; if _tp == nil { ... }; return Tuple{_tp.V0, _tp.V1} }()
      GoCall (GoFuncBlock [] [ GoAssign tpVar headExpr, GoIfElse _ _ _, GoReturn (GoStructValue "Data.Tuple.Tuple" _ [ GoSelector (GoVar t0) "V0", GoSelector (GoVar t1) "V1" ]) ] _) []
        | t0 == tpVar && t1 == tpVar -> isPoppedHeadExpr qParam frontField src headExpr
      _ -> false

checkFrontPopArm :: String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkFrontPopArm qParam frontField tOut endLbl arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ GoStructValue "Data.Tuple.Tuple" _ [ headExpr, qUpd ], GoRaw okLit ]), GoRaw gotoS ]
    | dst == tOut
    , okLit.text == "true"
    , gotoS.text == ("goto " <> endLbl)
    , isHelperHeadExpr qParam frontField Nothing headExpr
    , isPoppedQueueExpr qParam frontField "" PopInlineFront qUpd ->
        Just unit
  _ -> Nothing

checkBackRevPopArm :: String -> String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkBackRevPopArm qParam frontField backField tOut endLbl arm = case Array.uncons arm of
  Just { head: GoAssign revVar revCall, tail: rest0 } ->
    if not (isListReverseOfField qParam backField revCall) then Nothing
    else
      let
        rest1 = case Array.uncons rest0 of
          Just { head: u, tail } | isIgnorableBlankUse revVar u -> tail
          _ -> rest0
      in case rest1 of
        [ GoRaw declT, GoIfElse (GoRaw condRev) nonEmptyArm emptyArm, GoMutate dst (GoVar tIn), GoRaw gotoS ]
          | parseVarDeclName declT.text == Just tIn
          , condRev.text == ("(" <> revVar <> " != nil)")
          , dst == tOut
          , gotoS.text == ("goto " <> endLbl) -> do
              checkRevNonEmpty qParam frontField backField revVar tIn (flattenGoBlocks nonEmptyArm)
              checkRevEmpty tIn (flattenGoBlocks emptyArm)
        _ -> Nothing
  _ -> Nothing

isListReverseOfField :: String -> String -> GoExpr -> Boolean
isListReverseOfField qParam backField = case _ of
  GoCall fn [ arg ] -> isRevFn fn && isBackField arg
  _ -> false
  where
  isRevFn = case _ of
    GoRef (SymbolReference sym) -> String.contains (Pattern "___gopurs_list_reverse_") sym.name
    GoRef (LocalReference name) -> String.contains (Pattern "___gopurs_list_reverse_") name
    GoVar name -> String.contains (Pattern "___gopurs_list_reverse_") name
    _ -> false
  isBackField = case _ of
    GoRecordFieldAccess (GoVar x) f -> x == qParam && f == backField
    GoSelector (GoVar x) f -> x == qParam && (f == backField || f == ("P_" <> backField))
    _ -> false

checkRevNonEmpty :: String -> String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkRevNonEmpty qParam frontField backField revVar tIn arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ GoStructValue "Data.Tuple.Tuple" _ [ headExpr, qUpd ], GoRaw okLit ]) ]
    | dst == tIn
    , okLit.text == "true"
    , isHelperHeadExpr qParam frontField (Just revVar) headExpr
    , isPoppedQueueExpr qParam frontField backField (PopInlineRev revVar) qUpd ->
        Just unit
  _ -> Nothing

checkRevEmpty :: String -> Array GoExpr -> Maybe Unit
checkRevEmpty tIn arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw okLit ]) ]
    | dst == tIn && okLit.text == "false" -> Just unit
  _ -> Nothing

matchFifoPopHelperLoop :: Map String FifoPopHelper -> QueueIterVar -> Array GoExpr -> Maybe QueueMatch
matchFifoPopHelperLoop helpers qv stmts =
  if Map.isEmpty helpers then Nothing
  else do
    let
      q = qv.varName
      lp = qv.loopName
      findCall idx =
        if idx >= Array.length stmts then Nothing
        else case tryHelperCallAt idx of
          Just found -> Just found
          Nothing -> findCall (idx + 1)
      extractCallName = case _ of
        GoRef (SymbolReference sym) -> Just sym.name
        GoRef (LocalReference name) -> Just name
        GoVar name -> Just name
        _ -> Nothing
      tryHelperCallAt idx = case Array.index stmts idx of
        Just (GoAssign popResVar (GoCall fnExpr [ GoVar argQ ]))
          | argQ == q -> do
              fnName <- extractCallName fnExpr
              helper <- Map.lookup fnName helpers
              let
                scanNext i kept = case Array.index stmts i of
                  Just s | isIgnorableBlankUse popResVar s -> scanNext (i + 1) kept
                  Just s@(GoRaw { text })
                    | isJust (parseVarDeclName text)
                    , not (containsIdent q text)
                    , not (containsIdent lp text)
                    , not (containsIdent popResVar text) ->
                        scanNext (i + 1) (Array.snoc kept s)
                  _ -> { nextIdx: i, kept }
                scanned = scanNext (idx + 1) []
              case Array.index stmts scanned.nextIdx of
                Just (GoIfElse cond thenStmts elseStmts) ->
                  if isNotOkCond popResVar cond then
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenGoBlocks thenStmts, nonEmptyArm: flattenGoBlocks elseStmts }
                  else if isOkCond popResVar cond then
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenGoBlocks elseStmts, nonEmptyArm: flattenGoBlocks thenStmts }
                  else Nothing
                _ -> Nothing
        _ -> Nothing
    found <- findCall 0
    let
      prefixStmts = Array.take found.idx stmts <> found.keptPrefix
      trailingStmts = Array.drop (found.idx + found.span) stmts
      iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
      iterUseText = "_ = " <> q
      loopUseText = "_ = " <> lp
      prefixSafe = Array.all (\s -> case s of
        GoRaw { text } ->
          text == iterDeclText || text == iterUseText || text == loopUseText
            || (not (containsIdent q text) && not (containsIdent lp text))
        other -> not (exprMentions q other) && not (exprMentions lp other)) prefixStmts
      trailingSafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions found.popResVar s)) trailingStmts
      emptySafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions found.popResVar s)) found.emptyArm
    if not (prefixSafe && trailingSafe && emptySafe) then Nothing
    else do
      let popSrc = PopHelperRes found.popResVar
      armCheck <- validateQueueArm qv found.helper.frontField found.helper.backField popSrc found.nonEmptyArm
      if armCheck.pushCount < 1 then Nothing
      else do
        elemMode <-
          if found.helper.returnsUnboxedTuple2 then
            case parseScalarTuple2Ptr qv.elemTyStr of
              Just (Tuple t0 t1) -> Just (QModeTuple2 t0 t1)
              Nothing -> Nothing
          else
            Just (QModePlain qv.elemTyStr)
        Just
          { frontField: found.helper.frontField
          , backField: found.helper.backField
          , prefixStmts
          , arm1Body: found.nonEmptyArm
          , arm2NonEmpty: found.nonEmptyArm
          , arm2Empty: found.emptyArm
          , popSrc
          , elemMode
          , trailingStmts
          }
  where
  isOkCond :: String -> GoExpr -> Boolean
  isOkCond v = case _ of
    GoSelector (GoVar x) "V1" -> x == v
    GoStructAccess (GoVar x) "V1" -> x == v
    GoRaw { text } -> text == (v <> ".V1") || text == ("(" <> v <> ".V1)")
    _ -> false

  isNotOkCond :: String -> GoExpr -> Boolean
  isNotOkCond v = case _ of
    GoPrefixOp "!" inner -> isOkCond v inner
    GoRaw { text } -> text == ("(!" <> v <> ".V1)") || text == ("!" <> v <> ".V1")
    _ -> false

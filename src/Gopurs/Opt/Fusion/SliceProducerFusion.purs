module Gopurs.Opt.Fusion.SliceProducerFusion
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoCode (referencedImports)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)

-- | General producer-consumer slice deforestation and `String.split` streaming fusion.
-- |
-- | 1. Append-only local slice producers:
-- |    When a non-recursive module-local function `F(p...) []T` allocates a fresh
-- |    empty slice `res`, appends elements to `res` at a single site without ever
-- |    reading `res`, and returns `res`, any consumer loop `for _, v := range F(args...)`
-- |    in the same module (where the slice does not escape and the body has no
-- |    `return`/`break`/`continue`) inlines `F` and replaces `res = append(res, elem)`
-- |    with `{ v := elem; <consumerBody> }`, eliminating 100% of intermediate `[]T`
-- |    heap allocations. Also hoists pure `BorrowStringArray(Get_*())` out of inner
-- |    `GoForRange` loops inside producers.
-- |
-- | 2. `Data.String.Common.split` streaming fusion:
-- |    Rewrites `for _, v := range Data_String_Common_Split(nonEmptyLit, text)`
-- |    (when the split slice does not escape) into a zero-allocation `StringIndex`
-- |    streaming loop matching Go's `strings.Split` semantics identically.

type ProducerInfo =
  { name :: String
  , params :: Array String
  , resVar :: String
  , bodyStmts :: Array GoExpr
  , declaredVars :: Set String
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    producers = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          map (Tuple fn.name.name) (analyzeProducer fn)
        _ -> Nothing)
      decls
    afterFuse = map (optimizeDecl producers) decls
  in
    promoteStackBufProducers modNameStr afterFuse

optimizeDecl :: Map String ProducerInfo -> GoDecl -> GoDecl
optimizeDecl producers = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr producers fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr producers b.expression })
  GoInitDecl sym e -> GoInitDecl sym (rewriteExpr producers e)
  other -> other

-- ---- Producer analysis ----

analyzeProducer
  :: { name :: { name :: String, owner :: String }, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe ProducerInfo
analyzeProducer fn = case fn.result of
  TypeNativeArray _ -> do
    let
      rawStmts = case fn.body of
        GoBlock ss -> ss
        other -> [ other ]
      -- Unwrap trailing zero-arg GoFuncLit/GoFuncBlock IIFE (e.g. Array.bind / concatMap
      -- emitted before TailReturnPass runs in Printer.purs).
      stmts = case Array.unsnoc rawStmts of
        Just { init, last: GoReturn (GoCall (GoFuncLit [] iifeStmts retExpr _) []) } ->
          init <> iifeStmts <> [ GoReturn retExpr ]
        Just { init, last: GoReturn (GoCall (GoFuncBlock [] iifeStmts _) []) } ->
          init <> iifeStmts
        _ -> rawStmts
    { init: initStmts0, last: lastStmt } <- Array.unsnoc stmts
    resVar <- case lastStmt of
      GoReturn (GoVar v) -> Just v
      _ -> Nothing
    -- Must not be self-recursive, must have no other top-level returns or labels/gotos.
    if callsSelf fn.name.name initStmts0
      || hasTopLevelReturnOrLabel initStmts0
    then Nothing
    else do
      -- Find single top-level empty-slice declaration of `resVar`
      let
        isResDecl = case _ of
          GoAssign v rhs -> v == resVar && isEmptySliceInit rhs
          GoMutate lhs rhs -> isVarDeclOf resVar lhs && isEmptySliceInit rhs
          _ -> false
        declIndices = Array.mapMaybe
          (\(Tuple idx s) -> if isResDecl s then Just idx else Nothing)
          (Array.mapWithIndex Tuple initStmts0)
      declIdx <- case declIndices of
        [ idx ] -> Just idx
        _ -> Nothing
      let
        withoutDecl = Array.deleteAt declIdx initStmts0 # fromMaybe initStmts0
        withoutDiscards = Array.filter (not <<< isDiscardOf resVar) withoutDecl
      -- Verify `resVar` is ONLY used at a single `resVar = append(resVar, elem)` site
      appendCount <- countOnlySafeAppends resVar withoutDiscards
      if appendCount /= 1 then Nothing
      else
        let
          hoisted = hoistPureBorrowsInStmts withoutDiscards
          paramNames = map fst fn.params
          paramSet = Set.fromFoldable paramNames
          declaredVars = collectDeclaredVars hoisted
        in
          -- Reject if any producer local shadows a producer parameter (keeps renaming simple)
          if not (Set.isEmpty (Set.intersection paramSet declaredVars)) then Nothing
          else Just
            { name: fn.name.name
            , params: paramNames
            , resVar
            , bodyStmts: hoisted
            , declaredVars
            }
  _ -> Nothing

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let ok c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
  in CU.length s > 0 && Array.all ok (CU.toCharArray s)

isVarDeclOf :: String -> String -> Boolean
isVarDeclOf v lhs = case String.stripPrefix (Pattern "var ") (String.trim lhs) of
  Just rest -> Array.head (String.split (Pattern " ") (String.trim rest)) == Just v
  Nothing -> false

isEmptySliceInit :: GoExpr -> Boolean
isEmptySliceInit = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in (String.stripPrefix (Pattern "[]") t /= Nothing && String.stripSuffix (Pattern "{}") t /= Nothing)
         || (String.stripPrefix (Pattern "([]") t /= Nothing && String.stripSuffix (Pattern ")(nil)") t /= Nothing)
  _ -> false

isDiscardOf :: String -> GoExpr -> Boolean
isDiscardOf v = case _ of
  GoMutate "_" (GoVar u) -> u == v
  GoRaw { text } -> String.trim text == ("_ = " <> v)
  _ -> false

isAppendMutateOf :: String -> GoExpr -> Maybe GoExpr
isAppendMutateOf resVar = case _ of
  GoMutate lhs (GoCall fn [ GoVar sliceV, elemExpr ])
    | lhs == resVar && sliceV == resVar && isAppendFn fn && not (isVariadicSpread elemExpr) -> Just elemExpr
  _ -> Nothing
  where
  isVariadicSpread = case _ of
    GoRaw { text } -> String.stripSuffix (Pattern "...") (String.trim text) /= Nothing
    _ -> false
  isAppendFn = case _ of
    GoVar "append" -> true
    GoSelector (GoVar "gopurs_runtime") "AppendGrow" -> true
    GoSelector (GoVar "gopurs_runtime") "AppendGrow8" -> true
    _ -> false

callsSelf :: String -> Array GoExpr -> Boolean
callsSelf fnName = Array.any go
  where
  go = case _ of
    GoRef (SymbolReference sym) -> sym.name == fnName
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall f args -> go f || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss r _ -> Array.any go ss || go r
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoIndex e i -> go e || go i
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoConstructor _ _ _ args -> Array.any go args
    GoRaw { text } -> String.contains (Pattern fnName) text
    _ -> false

-- Check for top-level returns, loops with labels, or goto/label syntax
-- (does NOT descend into nested closures, which have their own return/label scope).
hasTopLevelReturnOrLabel :: Array GoExpr -> Boolean
hasTopLevelReturnOrLabel = Array.any go
  where
  go = case _ of
    GoReturn _ -> true
    GoFor _ _ -> true
    GoContinue _ -> true
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoRaw { text } ->
      let t = String.trim text
      in String.contains (Pattern "goto ") t
           || String.contains (Pattern "end_branch_") t
           || String.contains (Pattern "__loop_done_") t
           || String.stripPrefix (Pattern "return ") t /= Nothing
           || t == "return"
           || String.stripPrefix (Pattern "break") t /= Nothing
           || String.stripPrefix (Pattern "continue") t /= Nothing
           || (String.stripSuffix (Pattern ":") t /= Nothing && isSimpleIdent (String.take (String.length t - 1) t))
    _ -> false

countOnlySafeAppends :: String -> Array GoExpr -> Maybe Int
countOnlySafeAppends resVar = goArray
  where
  goArray ss = foldl
    (\mbAcc s -> do
      acc <- mbAcc
      n <- goStmt s
      pure (acc + n))
    (Just 0)
    ss

  goStmt stmt = case isAppendMutateOf resVar stmt of
    Just elemExpr ->
      if exprMentionsWord resVar elemExpr then Nothing else Just 1
    Nothing -> case stmt of
      GoBlock ss -> goArray ss
      GoIfElse c y n ->
        if exprMentionsWord resVar c then Nothing
        else do
          ny <- goArray y
          nn <- goArray n
          pure (ny + nn)
      GoForRange hdr ss ->
        if rawMentionsWord resVar hdr then Nothing
        else goArray ss
      other ->
        if exprMentionsWord resVar other then Nothing else Just 0

-- Hoist pure `v := gopurs_runtime.BorrowStringArray(Get_*())` out of a `GoForRange` loop.
hoistPureBorrowsInStmts :: Array GoExpr -> Array GoExpr
hoistPureBorrowsInStmts = Array.concatMap go
  where
  isPureBorrowStmt = case _ of
    GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoCall (GoRef (SymbolReference sym)) [] ])
      | String.stripPrefix (Pattern "Get_") sym.name /= Nothing -> Just v
    _ -> Nothing

  go = case _ of
    GoForRange hdr body ->
      let
        body' = hoistPureBorrowsInStmts body
        hoisted = Array.mapMaybe (\s -> case isPureBorrowStmt s of
          Just v -> Just (Tuple v s)
          Nothing -> Nothing) body'
      in
        if Array.null hoisted then [ GoForRange hdr body' ]
        else
          let
            hoistVars = Set.fromFoldable (map fst hoisted)
            isHoist s = case isPureBorrowStmt s of
              Just v -> Set.member v hoistVars
              Nothing -> false
            -- Only hoist if never mutated in body
            safe = Array.all (\v -> not (bodyMutatesVar v body')) (Array.fromFoldable hoistVars)
          in
            if not safe then [ GoForRange hdr body' ]
            else
              let
                pre = Array.concatMap (\(Tuple v s) -> [ s, rawGo ("_ = " <> v) ]) hoisted
                restBody = Array.filter (not <<< isHoist) body'
              in pre <> [ GoForRange hdr restBody ]
    GoBlock ss -> [ GoBlock (hoistPureBorrowsInStmts ss) ]
    GoIfElse c y n -> [ GoIfElse c (hoistPureBorrowsInStmts y) (hoistPureBorrowsInStmts n) ]
    other -> [ other ]

bodyMutatesVar :: String -> Array GoExpr -> Boolean
bodyMutatesVar v = Array.any go
  where
  go = case _ of
    GoMutate lhs _ -> lhs == v
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    _ -> false

-- ---- Consumer rewriting ----

rewriteExpr :: Map String ProducerInfo -> GoExpr -> GoExpr
rewriteExpr producers = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (rewriteStmtList producers 0 ss)
    GoFor lbl ss -> GoFor lbl (rewriteStmtList producers 0 ss)
    GoForRange hdr ss -> GoForRange hdr (rewriteStmtList producers 0 ss)
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmtList producers 0 y) (rewriteStmtList producers 0 n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (rewriteStmtList producers 0 ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (rewriteStmtList producers 0 ss) (go ret) rt
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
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
    GoIIFE k b bd -> GoIIFE k (go b) (go bd)
    GoLetRec bs bd -> GoLetRec (map (map go) bs) (go bd)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

rewriteStmtList :: Map String ProducerInfo -> Int -> Array GoExpr -> Array GoExpr
rewriteStmtList producers fuseId stmts = step 0 fuseId []
  where
  n = Array.length stmts
  step i fid acc
    | i >= n = acc
    | otherwise =
        case tryFuseAt producers fid i stmts of
          Just { emitted, nextIdx } -> step nextIdx (fid + 1) (acc <> emitted)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) fid (Array.snoc acc (rewriteExpr producers s))
            Nothing -> acc

type ConsumerMatch =
  { arrVal :: String
  , mbArrGo :: Maybe String
  , between :: Array GoExpr
  , elemVar :: String
  , consumerBody :: Array GoExpr
  , afterIdx :: Int
  }

matchRangeConsumer :: Int -> String -> Array GoExpr -> Maybe ConsumerMatch
matchRangeConsumer startIdx arrVal stmts =
  let
    n = Array.length stmts
    maxScan = min n (startIdx + 8)
    scan k mbArrGo between
      | k >= maxScan = Nothing
      | otherwise = case Array.index stmts k of
          Nothing -> Nothing
          Just s ->
            if isDiscardOf arrVal s || fromMaybe false (map (\g -> isDiscardOf g s) mbArrGo) then
              scan (k + 1) mbArrGo between
            else case s of
              GoAssign g (GoVar v) | v == arrVal && mbArrGo == Nothing ->
                scan (k + 1) (Just g) between
              GoForRange hdr body ->
                let expectedSrc = fromMaybe arrVal mbArrGo
                in case parseUnderscoreRange expectedSrc hdr of
                  Just elemVar ->
                    let
                      after = Array.drop (k + 1) stmts
                      deadVars = case mbArrGo of
                        Just g -> [ arrVal, g ]
                        Nothing -> [ arrVal ]
                      deadInBody = not (Array.any (\v -> Array.any (exprMentionsWord v) body) deadVars)
                      deadAfter = not (Array.any (\v -> Array.any (exprMentionsWord v) after) deadVars)
                      bodySafe = not (consumerHasUnsafeJump body)
                    in
                      if deadInBody && deadAfter && bodySafe then
                        Just { arrVal, mbArrGo, between, elemVar, consumerBody: body, afterIdx: k + 1 }
                      else Nothing
                  Nothing -> Nothing
              _ ->
                if isSafeIntervening arrVal mbArrGo s then
                  scan (k + 1) mbArrGo (Array.snoc between s)
                else Nothing
  in scan (startIdx + 1) Nothing []

parseUnderscoreRange :: String -> String -> Maybe String
parseUnderscoreRange expectedSrc hdr = do
  let t = String.trim hdr
  rest <- String.stripPrefix (Pattern "_, ") t
  elemVar <- String.stripSuffix (Pattern (" := range " <> expectedSrc)) rest
  if isSimpleIdent elemVar then Just elemVar else Nothing

isSafeIntervening :: String -> Maybe String -> GoExpr -> Boolean
isSafeIntervening arrVal mbArrGo s =
  let
    deadCheck e = not (exprMentionsWord arrVal e) && fromMaybe true (map (\g -> not (exprMentionsWord g e)) mbArrGo)
  in case s of
    GoAssign _ rhs -> deadCheck rhs && not (exprHasRiskySideEffect rhs)
    GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEnterOwned") [ GoVar v ]) ->
      lhs == v && deadCheck (GoVar v)
    GoRaw { text } ->
      let t = String.trim text
      in (String.stripPrefix (Pattern "_ = ") t /= Nothing || String.stripPrefix (Pattern "var ") t /= Nothing)
           && deadCheck s
    _ -> false

exprHasRiskySideEffect :: GoExpr -> Boolean
exprHasRiskySideEffect = case _ of
  GoVar _ -> false
  GoString _ -> false
  GoInt _ -> false
  GoRecordDict _ ps -> Array.any (exprHasRiskySideEffect <<< snd) ps
  GoStructValue _ _ args -> Array.any exprHasRiskySideEffect args
  GoSelector e _ -> exprHasRiskySideEffect e
  GoStructAccess e _ -> exprHasRiskySideEffect e
  GoRecordFieldAccess e _ -> exprHasRiskySideEffect e
  GoCall (GoRef (SymbolReference sym)) [] -> String.stripPrefix (Pattern "Get_") sym.name == Nothing
  GoRaw { text } -> not (isEmptySliceInit (rawGo text))
  _ -> true

consumerHasUnsafeJump :: Array GoExpr -> Boolean
consumerHasUnsafeJump = Array.any go
  where
  go = case _ of
    GoReturn _ -> true
    GoContinue _ -> true
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoRaw { text } ->
      let t = String.trim text
      in String.stripPrefix (Pattern "return ") t /= Nothing
           || t == "return"
           || String.stripPrefix (Pattern "break") t /= Nothing
           || String.stripPrefix (Pattern "continue") t /= Nothing
    _ -> false

tryFuseAt
  :: Map String ProducerInfo
  -> Int
  -> Int
  -> Array GoExpr
  -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
tryFuseAt producers fid i stmts = case Array.index stmts i of
  -- Pass 3E: `arrVal := Data_String_Common_Split(nonEmptyLit, textExpr)` + `for _, elemVar := range arrVal`
  Just (GoAssign arrVal (GoCall (GoRef (SymbolReference sym)) [ GoString sepLit, textExpr ]))
    | sym.name == "Data_String_Common_Split" && sepLit /= "" -> do
        m <- matchRangeConsumer i arrVal stmts
        let
          body' = rewriteStmtList producers (fid + 100) m.consumerBody
          pfx = "__sp_" <> show fid <> "_"
          remVar = pfx <> "rem"
          sepVar = pfx <> "sep"
          moreVar = pfx <> "more"
          idxVar = pfx <> "idx"
          between' = map (rewriteExpr producers) m.between
          textExpr' = rewriteExpr producers textExpr
          warmup = GoIfElse (rawGo ("len(" <> remVar <> ") >= 256"))
            [ GoMutate "_" (GoCall (GoSelector (GoVar "gopurs_runtime") "StringIsASCII") [ GoVar remVar ]) ]
            []
          loop = GoForRange (moreVar <> " := true; " <> moreVar <> ";")
            ([ rawGo ("var " <> m.elemVar <> " string")
             , GoIfElse
                 (rawGo (idxVar <> " := gopurs_runtime.StringIndex(" <> remVar <> ", " <> sepVar <> "); " <> idxVar <> " >= 0"))
                 [ GoMutate m.elemVar (rawGo (remVar <> "[:" <> idxVar <> "]"))
                 , GoMutate remVar (rawGo (remVar <> "[" <> idxVar <> "+len(" <> sepVar <> "):]"))
                 ]
                 [ GoMutate m.elemVar (GoVar remVar)
                 , GoMutate moreVar (rawGo "false")
                 ]
             ] <> body')
        pure
          { emitted:
              [ GoAssign remVar textExpr'
              , GoAssign sepVar (GoString sepLit)
              , warmup
              ] <> between' <> [ loop ]
          , nextIdx: m.afterIdx
          }

  -- Pass 3D: `arrVal := Call_M_producer(args...)` + `for _, elemVar := range arrVal`
  Just (GoAssign arrVal (GoCall (GoRef (SymbolReference sym)) callArgs)) -> do
    prod <- Map.lookup sym.name producers
    if Array.length callArgs /= Array.length prod.params then Nothing else pure unit
    m <- matchRangeConsumer i arrVal stmts
    let
      body' = rewriteStmtList producers (fid + 100) m.consumerBody
      between' = map (rewriteExpr producers) m.between
      -- Ensure `between` doesn't mutate any var read in `callArgs` (already guaranteed since `callArgs` evaluate BEFORE `between`)
      pfx = "__sf_" <> show fid <> "_"
      paramBindings = Array.zipWith
        (\pName argExpr -> Tuple (pfx <> pName) (rewriteExpr producers argExpr))
        prod.params
        callArgs
      paramRenameMap = Map.fromFoldable (map (\p -> Tuple p (pfx <> p)) prod.params)
      -- Fail closed if any producer local variable collides with any variable mentioned in consumerBody
      collision = Array.any (\v -> Array.any (exprMentionsWord v) body') (Array.fromFoldable prod.declaredVars)
        || Array.any (\(Tuple pv _) -> Array.any (exprMentionsWord pv) body') paramBindings
    if collision then Nothing
    else
      let
        renamedProdBody = map (renameVars paramRenameMap) prod.bodyStmts
        inlinedProd = replaceSingleAppend prod.resVar m.elemVar body' renamedProdBody
        paramStmts = Array.concatMap (\(Tuple pv e) -> [ GoAssign pv e, rawGo ("_ = " <> pv) ]) paramBindings
      in Just
        { emitted: paramStmts <> between' <> [ GoBlock inlinedProd ]
        , nextIdx: m.afterIdx
        }

  _ -> Nothing

replaceSingleAppend :: String -> String -> Array GoExpr -> Array GoExpr -> Array GoExpr
replaceSingleAppend resVar elemVar consumerBody = map go
  where
  go stmt = case isAppendMutateOf resVar stmt of
    Just elemExpr -> GoBlock ([ GoAssign elemVar elemExpr, rawGo ("_ = " <> elemVar) ] <> consumerBody)
    Nothing -> case stmt of
      GoBlock ss -> GoBlock (map go ss)
      GoIfElse c y n -> GoIfElse c (map go y) (map go n)
      GoForRange hdr ss -> GoForRange hdr (map go ss)
      other -> other

-- ---- Identifier collection & hygiene helpers ----

collectDeclaredVars :: Array GoExpr -> Set String
collectDeclaredVars = foldl go Set.empty
  where
  go acc = case _ of
    GoAssign v _ -> Set.insert v acc
    GoMutate lhs _ -> case String.stripPrefix (Pattern "var ") (String.trim lhs) of
      Just rest -> case Array.head (String.split (Pattern " ") (String.trim rest)) of
        Just v | isSimpleIdent v -> Set.insert v acc
        _ -> acc
      Nothing -> acc
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest -> case Array.head (String.split (Pattern " ") (String.trim rest)) of
          Just v | isSimpleIdent v -> Set.insert v acc
          _ -> acc
        Nothing -> case String.split (Pattern " := ") t of
          [ lhsPart, _ ] ->
            foldl (\s tok -> if tok /= "_" && isSimpleIdent tok then Set.insert tok s else s)
              acc
              (map String.trim (String.split (Pattern ",") lhsPart))
          _ -> acc
    GoBlock ss -> foldl go acc ss
    GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
    GoForRange hdr ss ->
      let
        acc1 = case String.split (Pattern " := ") (String.trim hdr) of
          [ lhsPart, _ ] ->
            foldl (\s tok -> if tok /= "_" && isSimpleIdent tok then Set.insert tok s else s)
              acc
              (map String.trim (String.split (Pattern ",") lhsPart))
          _ -> acc
      in foldl go acc1 ss
    _ -> acc

rawMentionsWord :: String -> String -> Boolean
rawMentionsWord word text =
  let
    wLen = String.length word
    isIdentChar ch =
      (ch >= "a" && ch <= "z")
        || (ch >= "A" && ch <= "Z")
        || (ch >= "0" && ch <= "9")
        || ch == "_"
    searchFrom s = case String.indexOf (Pattern word) s of
      Nothing -> false
      Just idx ->
        let
          prevOk = idx == 0 || not (isIdentChar (String.take 1 (String.drop (idx - 1) s)))
          afterStr = String.drop (idx + wLen) s
          nextOk = afterStr == "" || not (isIdentChar (String.take 1 afterStr))
        in
          if prevOk && nextOk then true
          else searchFrom (String.drop (idx + 1) s)
  in
    if word == "" then false else searchFrom text

exprMentionsWord :: String -> GoExpr -> Boolean
exprMentionsWord target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw { text } -> rawMentionsWord target text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange h ss -> rawMentionsWord target h || Array.any go ss
    GoReturn e -> go e
    GoAssign v e -> v == target || go e
    GoMutate lhs e -> rawMentionsWord target lhs || go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoFuncBlock ps ss _ -> not (Array.any (\p -> fst p == target) ps) && Array.any go ss
    GoFuncLit ps ss ret _ -> not (Array.any (\p -> fst p == target) ps) && (Array.any go ss || go ret)
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b bd -> go b || (k /= target && go bd)
    GoLetRec bs bd -> not (Array.any (\b -> fst b == target) bs) && (Array.any (go <<< snd) bs || go bd)
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

renameWordInRaw :: Map String String -> String -> String
renameWordInRaw m text =
  if Map.isEmpty m then text
  else go 0 "" ""
  where
  len = String.length text
  isId ch = (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch == "_"
  flush cur = fromMaybe cur (Map.lookup cur m)
  go i cur out
    | i >= len = out <> (if cur == "" then "" else flush cur)
    | otherwise =
        let ch = String.take 1 (String.drop i text)
        in if isId ch then go (i + 1) (cur <> ch) out
           else if cur == "" then go (i + 1) "" (out <> ch)
           else go (i + 1) "" (out <> flush cur <> ch)

renameVars :: Map String String -> GoExpr -> GoExpr
renameVars m = go
  where
  go = case _ of
    GoVar v -> GoVar (fromMaybe v (Map.lookup v m))
    GoRaw r -> GoRaw (r { text = renameWordInRaw m r.text })
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange (renameWordInRaw m hdr) (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate lhs e -> GoMutate (renameWordInRaw m lhs) (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoFuncBlock ps ss rt ->
      let m' = foldl (\acc (Tuple p _) -> Map.delete p acc) m ps
      in GoFuncBlock ps (map (renameVars m') ss) rt
    GoFuncLit ps ss ret rt ->
      let m' = foldl (\acc (Tuple p _) -> Map.delete p acc) m ps
      in GoFuncLit ps (map (renameVars m') ss) (renameVars m' ret) rt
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
    GoIIFE k b bd -> GoIIFE k (go b) (renameVars (Map.delete k m) bd)
    GoLetRec bs bd ->
      let m' = foldl (\acc (Tuple k _) -> Map.delete k acc) m bs
      in GoLetRec (map (map (renameVars m')) bs) (renameVars m' bd)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

--------------------------------------------------------------------------------
-- Pass 5C: Stack-Backed Non-Escaping Slice Producers (`F___gopurs_into`)
--------------------------------------------------------------------------------

type StackBufProducer =
  { name :: String
  , intoSym :: GoSymbol
  , arity :: Int
  , elemTy :: GoType
  , elemTyStr :: String
  , elemImports :: Array String
  , intoDecl :: GoDecl
  }

promoteStackBufProducers :: String -> Array GoDecl -> Array GoDecl
promoteStackBufProducers modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    candidates :: Map String StackBufProducer
    candidates = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          map (Tuple fn.name.name) (analyzeStackBufProducer modNameStr fn)
        _ -> Nothing)
      decls
  in
    if Map.isEmpty candidates then
      decls
    else
      let
        step acc decl = case decl of
          GoFunctionDecl fn ->
            let r = rewriteStackBufExpr candidates acc.used 0 fn.body
            in { used: r.used, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
          GoCachedValue b ->
            let r = rewriteStackBufExpr candidates acc.used 0 b.expression
            in { used: r.used, out: Array.snoc acc.out (GoCachedValue (b { expression = r.expr })) }
          other ->
            acc { out = Array.snoc acc.out other }

        res = foldl step { used: Set.empty, out: [] } decls
        neededDecls = Array.mapMaybe
          (\name -> map _.intoDecl (Map.lookup name candidates))
          (Array.fromFoldable res.used)
      in
        if Array.null neededDecls then decls
        else res.out <> neededDecls

hasGenericParam :: GoType -> Boolean
hasGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeRecord fields -> Array.any (hasGenericParam <<< snd) fields
  TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
  TypePointer inner -> hasGenericParam inner
  TypeNativeArray inner -> hasGenericParam inner
  TypeFunc args ret -> hasGenericParam ret || Array.any hasGenericParam args
  TypeResults results -> Array.any hasGenericParam results
  TypeStructValue _ fields -> Array.any hasGenericParam fields
  _ -> false

isSmallStackElemTy :: GoType -> Boolean
isSmallStackElemTy ty
  | hasGenericParam ty = false
  | otherwise = case ty of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeString -> true
      TypeBool -> true
      TypeUint32 -> true
      TypeValue -> true
      TypeStructPointer _ -> true
      TypePointer _ -> true
      _ -> false

collectTypeImports :: GoType -> Set String -> Set String
collectTypeImports ty acc = case ty of
  TypeValue -> Set.insert "gopurs/output/gopurs_runtime" acc
  TypeStructPointer p -> foldl (flip collectTypeImports) acc p.typeArgs
  TypeRecord fields -> foldl (\a (Tuple _ t) -> collectTypeImports t a) acc fields
  TypeInterface name -> foldl (flip Set.insert) acc (referencedImports name)
  TypePointer inner -> collectTypeImports inner acc
  TypeNativeArray inner -> collectTypeImports inner acc
  TypeFunc args ret -> collectTypeImports ret (foldl (flip collectTypeImports) acc args)
  TypeResults results -> foldl (flip collectTypeImports) acc results
  TypeStructValue _ fields -> foldl (flip collectTypeImports) acc fields
  _ -> acc

isAppendFnExpr :: GoExpr -> Boolean
isAppendFnExpr = case _ of
  GoVar "append" -> true
  GoSelector (GoVar "gopurs_runtime") "AppendGrow" -> true
  GoSelector (GoVar "gopurs_runtime") "AppendGrow8" -> true
  _ -> false

-- | Match a top-level empty slice initialization for `[]<elemTyStr>`:
-- |   - `GoRaw "var <v> []<T> = []<T>{}"` or `([]<T>)(nil)`
-- |   - `GoAssign <v> (GoRaw "[]<T>{}" | "([]<T>)(nil)")`
-- |   - `GoMutate "var <v> []<T>" (GoRaw "[]<T>{}" | "([]<T>)(nil)")`
matchEmptySliceDecl :: String -> GoExpr -> Maybe { accVar :: String, isVarDecl :: Boolean }
matchEmptySliceDecl elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      sliceTy = "[]" <> elemTyStr
    in do
      rest <- String.stripPrefix (Pattern "var ") t
      let trimmed = String.trim rest
      sp <- String.indexOf (Pattern " ") trimmed
      let accVar = String.take sp trimmed
      if not (isSimpleIdent accVar) then Nothing
      else
        let
          afterName = String.trim (String.drop (sp + 1) trimmed)
          rhs1 = sliceTy <> " = " <> sliceTy <> "{}"
          rhs2 = sliceTy <> " = (" <> sliceTy <> ")(nil)"
        in
          if afterName == rhs1 || afterName == rhs2 then
            Just { accVar, isVarDecl: true }
          else
            Nothing
  GoAssign accVar rhs
    | isSimpleIdent accVar && isExactEmptySlice elemTyStr rhs ->
        Just { accVar, isVarDecl: false }
  GoMutate lhs rhs
    | isExactEmptySlice elemTyStr rhs -> do
        rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
        let trimmed = String.trim rest
        sp <- String.indexOf (Pattern " ") trimmed
        let accVar = String.take sp trimmed
        let tyPart = String.trim (String.drop (sp + 1) trimmed)
        if isSimpleIdent accVar && tyPart == ("[]" <> elemTyStr) then
          Just { accVar, isVarDecl: true }
        else
          Nothing
  _ -> Nothing

isExactEmptySlice :: String -> GoExpr -> Boolean
isExactEmptySlice elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      sliceTy = "[]" <> elemTyStr
    in t == (sliceTy <> "{}") || t == ("(" <> sliceTy <> ")(nil)")
  _ -> false

matchLoopShadowDecl :: String -> String -> GoExpr -> Maybe String
matchLoopShadowDecl accVar elemTyStr = case _ of
  GoRaw { text } ->
    let
      t = String.trim text
      suffix = " []" <> elemTyStr <> " = " <> accVar
    in do
      rest <- String.stripPrefix (Pattern "var ") t
      iterVar <- String.stripSuffix (Pattern suffix) rest
      if isSimpleIdent iterVar && iterVar /= accVar then Just iterVar else Nothing
  _ -> Nothing

analyzeStackBufProducer
  :: String
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe StackBufProducer
analyzeStackBufProducer modNameStr fn = case fn.result of
  TypeNativeArray elemTy
    | isSmallStackElemTy elemTy
    , not (Array.any (\p -> fst p == "__gopurs_sbuf") fn.params)
    , not (callsSelf fn.name.name [ fn.body ]) -> do
        let
          elemTyStr = goTypeToStr elemTy
          inits = collectTopLevelSliceInits elemTyStr fn.body
        initInfo <- case inits of
          [ one ] -> Just one
          _ -> Nothing
        let
          shadows = collectLoopShadows initInfo.accVar elemTyStr fn.body
        mbIterVar <- case shadows of
          [] -> Just Nothing
          [ one ] -> Just (Just one)
          _ -> Nothing
        if not (isLinearSliceBody initInfo.accVar mbIterVar elemTyStr fn.body) then
          Nothing
        else
          let
            intoName = fn.name.name <> "___gopurs_into"
            intoSym = generated modNameStr intoName
            elemImports = Array.fromFoldable (collectTypeImports elemTy Set.empty)
            newBody = replaceTopLevelSliceInit initInfo.accVar elemTyStr fn.body
            intoDecl = GoFunctionDecl
              { name: intoSym
              , params: Array.snoc fn.params (Tuple "__gopurs_sbuf" (TypeNativeArray elemTy))
              , result: fn.result
              , body: newBody
              }
          in
            Just
              { name: fn.name.name
              , intoSym
              , arity: Array.length fn.params
              , elemTy
              , elemTyStr
              , elemImports
              , intoDecl
              }
  _ -> Nothing

collectTopLevelSliceInits :: String -> GoExpr -> Array { accVar :: String, isVarDecl :: Boolean }
collectTopLevelSliceInits elemTyStr = go
  where
  go = case _ of
    GoBlock ss -> Array.concatMap go ss
    other -> case matchEmptySliceDecl elemTyStr other of
      Just m -> [ m ]
      Nothing -> []

replaceTopLevelSliceInit :: String -> String -> GoExpr -> GoExpr
replaceTopLevelSliceInit accVar elemTyStr = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (map go ss)
    other -> case matchEmptySliceDecl elemTyStr other of
      Just m | m.accVar == accVar ->
        if m.isVarDecl then
          rawGo ("var " <> accVar <> " []" <> elemTyStr <> " = __gopurs_sbuf")
        else
          GoAssign accVar (GoVar "__gopurs_sbuf")
      _ -> other

collectLoopShadows :: String -> String -> GoExpr -> Array String
collectLoopShadows accVar elemTyStr = Array.nub <<< go
  where
  go = case _ of
    GoBlock ss -> Array.concatMap go ss
    GoFor _ ss -> Array.concatMap go ss
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
    other -> case matchLoopShadowDecl accVar elemTyStr other of
      Just v -> [ v ]
      Nothing -> []

-- | Strict linear ownership verification for `accVar` (and its optional single
-- | TCO loop shadow `mbIterVar`). Guarantees at most one live slice header ever
-- | aliases `__gopurs_sbuf`, and `cap()` / `== nil` are never observed on it.
isLinearSliceBody :: String -> Maybe String -> String -> GoExpr -> Boolean
isLinearSliceBody accVar mbIterVar elemTyStr body =
  let
    tracked = case mbIterVar of
      Just iv -> Set.fromFoldable [ accVar, iv ]
      Nothing -> Set.singleton accVar
    mentionsTracked e = Array.any (\v -> exprMentionsWord v e) (Array.fromFoldable tracked)
    isTrackedVar = case _ of
      GoVar v -> Set.member v tracked
      _ -> false
    isSafeLinearRhs = case _ of
      GoVar v -> Set.member v tracked
      GoCall fn [ GoVar src, elemExpr ] ->
        isAppendFnExpr fn && Set.member src tracked && not (mentionsTracked elemExpr)
      _ -> false

    -- Collect any `__t*` branch-return temp assigned from tracked slice, and
    -- verify those temps are NEVER re-appended (only returned or copied to
    -- another `__t*` temp).
    badTempMutate = collectBadTempUses body
    collectBadTempUses = case _ of
      GoCall fn [ GoVar v, _ ] | isAppendFnExpr fn && String.take 3 v == "__t" -> true
      GoBlock ss -> Array.any collectBadTempUses ss
      GoIfElse c y n -> collectBadTempUses c || Array.any collectBadTempUses y || Array.any collectBadTempUses n
      GoFor _ ss -> Array.any collectBadTempUses ss
      GoForRange _ ss -> Array.any collectBadTempUses ss
      GoReturn e -> collectBadTempUses e
      GoAssign _ e -> collectBadTempUses e
      GoMutate _ e -> collectBadTempUses e
      GoCall f args -> collectBadTempUses f || Array.any collectBadTempUses args
      GoFuncBlock _ ss _ -> Array.any collectBadTempUses ss
      GoFuncLit _ ss r _ -> Array.any collectBadTempUses ss || collectBadTempUses r
      _ -> false

    checkStmt = case _ of
      s | matchEmptySliceDecl elemTyStr s /= Nothing -> true
      s | matchLoopShadowDecl accVar elemTyStr s /= Nothing -> true
      s | Array.any (\v -> isDiscardOf v s) (Array.fromFoldable tracked) -> true
      GoBlock ss -> Array.all checkStmt ss
      GoFor _ ss -> Array.all checkStmt ss
      GoForRange hdr ss ->
        not (Array.any (\v -> rawMentionsWord v hdr) (Array.fromFoldable tracked))
          && Array.all checkStmt ss
      GoIfElse c y n ->
        checkReadOnlyExpr c && Array.all checkStmt y && Array.all checkStmt n
      GoMutate lhs rhs
        | lhs == accVar -> isSafeLinearRhs rhs || not (mentionsTracked rhs)
        | String.take 3 lhs == "__t" -> isSafeLinearRhs rhs || checkReadOnlyExpr rhs
        | otherwise ->
            not (Array.any (\v -> rawMentionsWord v lhs) (Array.fromFoldable tracked))
              && checkReadOnlyExpr rhs
      GoReturn rhs -> isSafeLinearRhs rhs || checkReadOnlyExpr rhs
      GoAssign lhs rhs ->
        not (Set.member lhs tracked) && checkReadOnlyExpr rhs
      other -> checkReadOnlyExpr other

    -- Inside non-mutating expressions, tracked vars may only appear in `len(v)`
    -- or `v[idx]`, never escaping to another variable, closure, or call.
    checkReadOnlyExpr e
      | not (mentionsTracked e) = true
      | otherwise = case e of
          GoCall (GoVar "len") [ arg ] -> isTrackedVar arg
          GoIndex base idx -> isTrackedVar base && not (mentionsTracked idx)
          GoCall fn args -> checkReadOnlyExpr fn && Array.all checkReadOnlyExpr args
          GoBinOp _ l r -> checkReadOnlyExpr l && checkReadOnlyExpr r
          GoPrefixOp _ inner -> checkReadOnlyExpr inner
          GoTypeAssertion inner _ -> checkReadOnlyExpr inner
          GoStructAccess inner _ -> checkReadOnlyExpr inner
          GoSelector inner _ -> checkReadOnlyExpr inner
          GoRecordFieldAccess inner _ -> checkReadOnlyExpr inner
          GoStructValue _ _ args -> Array.all checkReadOnlyExpr args
          GoRecordDict _ ps -> Array.all (checkReadOnlyExpr <<< snd) ps
          GoConstructor _ _ _ args -> Array.all checkReadOnlyExpr args
          GoBoxStructPointer _ inner -> checkReadOnlyExpr inner
          _ -> false
  in
    not badTempMutate && checkStmt body

-- ---- Caller Non-Escape Analysis & Rewriting ----

type StackRewriteRes =
  { used :: Set String
  , nextBuf :: Int
  , expr :: GoExpr
  }

rewriteStackBufExpr :: Map String StackBufProducer -> Set String -> Int -> GoExpr -> StackRewriteRes
rewriteStackBufExpr prods = go
  where
  goMany used bid xs = foldl
    (\acc x ->
      let r = go acc.used acc.nextBuf x
      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc acc.xs r.expr })
    { used, nextBuf: bid, xs: [] }
    xs

  goPairs :: forall k. Set String -> Int -> Array (Tuple k GoExpr) -> { used :: Set String, nextBuf :: Int, xs :: Array (Tuple k GoExpr) }
  goPairs used bid xs = foldl
    (\acc (Tuple k v) ->
      let r = go acc.used acc.nextBuf v
      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc acc.xs (Tuple k r.expr) })
    { used, nextBuf: bid, xs: [] }
    xs

  go :: Set String -> Int -> GoExpr -> StackRewriteRes
  go used bid expr = case expr of
    GoBlock ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBlock r.ss }
    GoFor lbl ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFor lbl r.ss }
    GoForRange hdr ss ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoForRange hdr r.ss }
    GoIfElse c y n ->
      let
        rc = go used bid c
        ry = rewriteStackStmtList prods rc.used rc.nextBuf y
        rn = rewriteStackStmtList prods ry.used ry.nextBuf n
      in { used: rn.used, nextBuf: rn.nextBuf, expr: GoIfElse rc.expr ry.ss rn.ss }
    GoFuncBlock ps ss rt ->
      let r = rewriteStackStmtList prods used bid ss
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFuncBlock ps r.ss rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = rewriteStackStmtList prods used bid ss
        rr = go rs.used rs.nextBuf ret
      in { used: rr.used, nextBuf: rr.nextBuf, expr: GoFuncLit ps rs.ss rr.expr rt }
    GoCall fn args ->
      let
        rf = go used bid fn
        ra = goMany rf.used rf.nextBuf args
      in { used: ra.used, nextBuf: ra.nextBuf, expr: GoCall rf.expr ra.xs }
    GoTypeApply f tys ->
      let r = go used bid f
      in { used: r.used, nextBuf: r.nextBuf, expr: GoTypeApply r.expr tys }
    GoSelector e f ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoSelector r.expr f }
    GoReturn e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoReturn r.expr }
    GoAssign k e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoMutate k r.expr }
    GoConstructor t s tys args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructor t s tys r.xs }
    GoConstructorDict t args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructorDict t r.xs }
    GoConstructorAccess o s tys i b ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoConstructorAccess r.expr s tys i b }
    GoBoxStructPointer h e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBoxStructPointer h r.expr }
    GoBoxIntArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoBoxIntArray r.expr }
    GoUnboxIntArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoUnboxIntArray r.expr }
    GoFreshFilterArray e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoFreshFilterArray r.expr }
    GoStructValue n tys args ->
      let r = goMany used bid args
      in { used: r.used, nextBuf: r.nextBuf, expr: GoStructValue n tys r.xs }
    GoRecordDict ty ps ->
      let r = goPairs used bid ps
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordDict ty r.xs }
    GoRecordUpdateNative ty o ps ->
      let
        ro = go used bid o
        rp = goPairs ro.used ro.nextBuf ps
      in { used: rp.used, nextBuf: rp.nextBuf, expr: GoRecordUpdateNative ty ro.expr rp.xs }
    GoRecordUpdateDict o ps ->
      let
        ro = go used bid o
        rp = goPairs ro.used ro.nextBuf ps
      in { used: rp.used, nextBuf: rp.nextBuf, expr: GoRecordUpdateDict ro.expr rp.xs }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = go used bid o
        r1 = goPairs ro.used ro.nextBuf u1
        r2 = goPairs r1.used r1.nextBuf u2
      in { used: r2.used, nextBuf: r2.nextBuf, expr: GoRecordUpdateStatic ro.expr sz r1.xs r2.xs }
    GoRecordAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordAccess r.expr f }
    GoStructAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoStructAccess r.expr f }
    GoRecordFieldAccess o f ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordFieldAccess r.expr f }
    GoRecordAccessStatic o sz i ->
      let r = go used bid o
      in { used: r.used, nextBuf: r.nextBuf, expr: GoRecordAccessStatic r.expr sz i }
    GoBinOp op l r ->
      let
        rl = go used bid l
        rr = go rl.used rl.nextBuf r
      in { used: rr.used, nextBuf: rr.nextBuf, expr: GoBinOp op rl.expr rr.expr }
    GoPrefixOp op e ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoPrefixOp op r.expr }
    GoTypeAssertion e ty ->
      let r = go used bid e
      in { used: r.used, nextBuf: r.nextBuf, expr: GoTypeAssertion r.expr ty }
    GoIndex e i ->
      let
        re = go used bid e
        ri = go re.used re.nextBuf i
      in { used: ri.used, nextBuf: ri.nextBuf, expr: GoIndex re.expr ri.expr }
    GoIIFE k b bd ->
      let
        rb = go used bid b
        rbd = go rb.used rb.nextBuf bd
      in { used: rbd.used, nextBuf: rbd.nextBuf, expr: GoIIFE k rb.expr rbd.expr }
    GoLetRec bs bd ->
      let
        rbs = goPairs used bid bs
        rbd = go rbs.used rbs.nextBuf bd
      in { used: rbd.used, nextBuf: rbd.nextBuf, expr: GoLetRec rbs.xs rbd.expr }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go acc.used acc.nextBuf c
              rv = go rc.used rc.nextBuf v
            in { used: rv.used, nextBuf: rv.nextBuf, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
          { used, nextBuf: bid, xs: [] }
          bs
        rd = go rbs.used rbs.nextBuf d
      in { used: rd.used, nextBuf: rd.nextBuf, expr: GoBranch rbs.xs rd.expr }
    other ->
      { used, nextBuf: bid, expr: other }

rewriteStackStmtList
  :: Map String StackBufProducer
  -> Set String
  -> Int
  -> Array GoExpr
  -> { used :: Set String, nextBuf :: Int, ss :: Array GoExpr }
rewriteStackStmtList prods initUsed initBid stmts = step 0 initUsed initBid []
  where
  n = Array.length stmts
  step i used bid acc
    | i >= n = { used, nextBuf: bid, ss: acc }
    | otherwise = case Array.index stmts i of
        Nothing -> { used, nextBuf: bid, ss: acc }
        Just s -> case s of
          GoAssign sliceVar (GoCall (GoRef (SymbolReference sym)) callArgs)
            | Just prod <- Map.lookup sym.name prods
            , Array.length callArgs == prod.arity
            , isSliceNonEscaping sliceVar (Array.drop (i + 1) stmts) ->
                let
                  ra = foldl
                    (\a arg ->
                      let r = rewriteStackBufExpr prods a.used a.nextBuf arg
                      in { used: r.used, nextBuf: r.nextBuf, xs: Array.snoc a.xs r.expr })
                    { used, nextBuf: bid, xs: [] }
                    callArgs
                  bufVar = "__sbuf_" <> show ra.nextBuf
                  declBuf = GoRaw { text: "var " <> bufVar <> " [8]" <> prod.elemTyStr, imports: prod.elemImports }
                  callInto = GoAssign sliceVar
                    (GoCall (GoRef (SymbolReference prod.intoSym)) (Array.snoc ra.xs (rawGo (bufVar <> "[:0]"))))
                in
                  step (i + 1) (Set.insert prod.name ra.used) (ra.nextBuf + 1) (acc <> [ declBuf, callInto ])
          _ ->
            let r = rewriteStackBufExpr prods used bid s
            in step (i + 1) r.used r.nextBuf (Array.snoc acc r.expr)

-- | Conservative non-escape proof for a local slice variable over the remaining
-- | statements of its lexical block. Tracks immutable local alias chains
-- | (e.g. `arrayIndex_arg_N := cols; arrayIndex_value := arrayIndex_arg_N`) and
-- | permits only `len(v)`, `v[idx]`, `for _, e := range v`, `_ = v`, and
-- | zero-arg IIFEs whose return value does not escape any alias.
isSliceNonEscaping :: String -> Array GoExpr -> Boolean
isSliceNonEscaping sliceVar afterStmts =
  checkSeq (Set.singleton sliceVar) afterStmts
  where
  mentionsAny aliases e = Array.any (\v -> exprMentionsWord v e) (Array.fromFoldable aliases)
  rawMentionsAny aliases t = Array.any (\v -> rawMentionsWord v t) (Array.fromFoldable aliases)

  isAliasExpr aliases = case _ of
    GoVar v -> Set.member v aliases
    GoRaw { text } ->
      let t = String.trim text
      in Set.member t aliases
           || case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
                Just inner -> Set.member (String.trim inner) aliases
                Nothing -> false
    _ -> false

  -- Parse `_, elem := range src` or `idx, elem := range src` or `idx := range src`
  parseRangeSrc hdr = case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let src = String.trim rhs
      in if isSimpleIdent src then Just { lhs, src } else Nothing
    _ -> Nothing

  flattenBlocks :: Array GoExpr -> Array GoExpr
  flattenBlocks = Array.concatMap case _ of
    GoBlock inner -> flattenBlocks inner
    other -> [ other ]

  checkSeq aliases ss0 =
    let
      ss = flattenBlocks ss0
      step mbAliases stmt = do
        al <- mbAliases
        case stmt of
          s | Array.any (\v -> isDiscardOf v s) (Array.fromFoldable al) -> Just al
          GoAssign dst (GoVar src)
            | Set.member src al ->
                if bodyMutatesVar dst ss then Nothing
                else Just (Set.insert dst al)
          GoAssign dst rhs
            | Set.member dst al -> Nothing
            | checkSafeExpr al rhs -> Just al
            | otherwise -> Nothing
          GoMutate lhs rhs
            | rawMentionsAny al lhs -> Nothing
            | checkSafeExpr al rhs -> Just al
            | otherwise -> Nothing
          GoIfElse c y n ->
            if checkSafeExpr al c && checkSeq al y && checkSeq al n then Just al else Nothing
          GoFor _ inner ->
            if checkSeq al inner then Just al else Nothing
          GoForRange hdr inner ->
            case parseRangeSrc hdr of
              Just { lhs, src } | Set.member src al ->
                if rawMentionsAny al lhs then Nothing
                else if checkSeq al inner then Just al else Nothing
              _ ->
                if not (rawMentionsAny al hdr) && checkSeq al inner then Just al else Nothing
          GoReturn rhs ->
            if checkSafeExpr al rhs then Just al else Nothing
          other ->
            if checkSafeExpr al other then Just al else Nothing
    in
      case foldl step (Just aliases) ss of
        Just _ -> true
        Nothing -> false

  checkSafeExpr aliases e
    | not (mentionsAny aliases e) = true
    | otherwise = case e of
        GoCall (GoVar "len") [ arg ] -> isAliasExpr aliases arg
        GoIndex base idx -> isAliasExpr aliases base && checkSafeExpr aliases idx
        -- Zero-arg IIFE (e.g. `ArrayIntrinsics.Index.emitSafeIndex`)
        GoCall (GoFuncBlock [] iifeStmts _) [] -> checkSeq aliases iifeStmts
        GoCall (GoFuncLit [] iifeStmts ret _) [] -> checkSeq aliases (Array.snoc iifeStmts (GoReturn ret))
        GoCall fn args -> checkSafeExpr aliases fn && Array.all (checkSafeExpr aliases) args
        GoBinOp _ l r -> checkSafeExpr aliases l && checkSafeExpr aliases r
        GoPrefixOp _ inner -> checkSafeExpr aliases inner
        GoTypeAssertion inner _ -> checkSafeExpr aliases inner
        GoStructAccess inner _ -> checkSafeExpr aliases inner
        GoSelector inner _ -> checkSafeExpr aliases inner
        GoRecordFieldAccess inner _ -> checkSafeExpr aliases inner
        GoStructValue _ _ args -> Array.all (checkSafeExpr aliases) args
        GoRecordDict _ ps -> Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateNative _ o ps -> checkSafeExpr aliases o && Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateDict o ps -> checkSafeExpr aliases o && Array.all (checkSafeExpr aliases <<< snd) ps
        GoRecordUpdateStatic o _ u1 u2 ->
          checkSafeExpr aliases o
            && Array.all (checkSafeExpr aliases <<< snd) u1
            && Array.all (checkSafeExpr aliases <<< snd) u2
        GoConstructor _ _ _ args -> Array.all (checkSafeExpr aliases) args
        GoConstructorDict _ args -> Array.all (checkSafeExpr aliases) args
        GoConstructorAccess o _ _ _ _ -> checkSafeExpr aliases o
        GoBoxStructPointer _ inner -> checkSafeExpr aliases inner
        GoBoxIntArray inner -> checkSafeExpr aliases inner
        GoUnboxIntArray inner -> checkSafeExpr aliases inner
        GoFreshFilterArray inner -> checkSafeExpr aliases inner
        GoRecordAccess o _ -> checkSafeExpr aliases o
        GoRecordAccessStatic o _ _ -> checkSafeExpr aliases o
        _ -> false

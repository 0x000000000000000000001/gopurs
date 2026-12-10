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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (containsIdent, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Fusion.SliceProducerFusion.StackBuf (bodyMutatesVar, callsSelf, exprMentionsWord, isDiscardOf, promoteStackBufProducers)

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
        if containsIdent resVar hdr then Nothing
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
    other -> mapGoExprChildren go other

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
  -- Streaming String.split fusion: `arrVal := Data_String_Common_Split(nonEmptyLit, textExpr)` + `for _, elemVar := range arrVal`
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

  -- Local slice producer fusion: `arrVal := Call_M_producer(args...)` + `for _, elemVar := range arrVal`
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
    GoForRange hdr ss -> GoForRange (renameWordInRaw m hdr) (map go ss)
    GoMutate lhs e -> GoMutate (renameWordInRaw m lhs) (go e)
    GoFuncBlock ps ss rt ->
      let m' = foldl (\acc (Tuple p _) -> Map.delete p acc) m ps
      in GoFuncBlock ps (map (renameVars m') ss) rt
    GoFuncLit ps ss ret rt ->
      let m' = foldl (\acc (Tuple p _) -> Map.delete p acc) m ps
      in GoFuncLit ps (map (renameVars m') ss) (renameVars m' ret) rt
    GoIIFE k b bd -> GoIIFE k (go b) (renameVars (Map.delete k m) bd)
    GoLetRec bs bd ->
      let m' = foldl (\acc (Tuple k _) -> Map.delete k acc) m bs
      in GoLetRec (map (map (renameVars m')) bs) (renameVars m' bd)
    other -> mapGoExprChildren go other

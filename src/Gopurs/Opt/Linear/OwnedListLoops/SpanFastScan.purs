module Gopurs.Opt.Linear.OwnedListLoops.SpanFastScan
  ( optimizeExpr
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), rawGo)

-- ---- Contiguous-span delimiter fast-scan for ASCII byte scanners ----
-- Inside ASCII-versioned `GoFor` loops that scan `src` byte-by-byte into a
-- `LinearStringBuilder` zero-copy span (`sb_lo`/`sb_hi`/`sb`), whenever every
-- guard arm before the default append arm requires the current byte `c` to
-- equal one of 1..8 constant delimiter bytes (`c == byte(K)`), rewrites the
-- default arm to scan forward in a tight inner loop across non-delimiter bytes
-- and advance `sb_hi` (or bulk-append `src[i:j]...` when spilled) in one step.

data ScopedItem
  = SingleStmt GoExpr
  | BraceGroup (Array GoExpr)

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

isOpenBrace :: GoExpr -> Boolean
isOpenBrace = case _ of
  GoRaw { text } -> String.trim text == "{"
  _ -> false

isCloseBrace :: GoExpr -> Boolean
isCloseBrace = case _ of
  GoRaw { text } -> String.trim text == "}"
  _ -> false

splitScopedItems :: Array GoExpr -> Maybe (Array ScopedItem)
splitScopedItems raw = go 0 []
  where
  stmts = flattenBlocks raw
  n = Array.length stmts
  go i acc
    | i >= n = Just acc
    | otherwise = case Array.index stmts i of
        Nothing -> Just acc
        Just s
          | isOpenBrace s -> do
              { inner, nextIdx } <- readBrace (i + 1) 1 []
              go nextIdx (Array.snoc acc (BraceGroup inner))
          | isCloseBrace s -> Nothing
          | otherwise -> go (i + 1) (Array.snoc acc (SingleStmt s))
  readBrace i depth inner
    | i >= n = Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Nothing
        Just s
          | isOpenBrace s -> readBrace (i + 1) (depth + 1) (Array.snoc inner s)
          | isCloseBrace s ->
              if depth == 1 then Just { inner, nextIdx: i + 1 }
              else readBrace (i + 1) (depth - 1) (Array.snoc inner s)
          | otherwise -> readBrace (i + 1) depth (Array.snoc inner s)

renderScopedItems :: Array ScopedItem -> Array GoExpr
renderScopedItems = Array.concatMap case _ of
  SingleStmt s -> [ s ]
  BraceGroup ss -> [ rawGo "{" ] <> ss <> [ rawGo "}" ]

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let len = CU.length s
  in len > 0 && checkStart (CU.charAt 0 s) && checkRest 1
  where
  checkStart = case _ of
    Just c -> (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
    Nothing -> false
  checkRest i
    | i >= CU.length s = true
    | otherwise = case CU.charAt i s of
        Just c | (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' -> checkRest (i + 1)
        _ -> false

isDiscardStmt :: GoExpr -> Boolean
isDiscardStmt = case _ of
  GoMutate "_" (GoVar _) -> true
  GoRaw { text } -> String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing
  _ -> false

isContinueLbl :: String -> GoExpr -> Boolean
isContinueLbl lbl = case _ of
  GoContinue l -> l == lbl
  GoRaw { text } -> String.trim text == ("continue " <> lbl)
  _ -> false

parseHeaderCopy :: GoExpr -> Maybe (Tuple String String)
parseHeaderCopy = case _ of
  GoMutate lhs (GoVar vLoop) -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
    v <- Array.head (String.split (Pattern " ") rest)
    if isSimpleIdent v && isSimpleIdent vLoop && v /= vLoop then Just (Tuple v vLoop) else Nothing
  GoRaw { text } -> do
    let t = String.trim text
    eqIdx <- String.lastIndexOf (Pattern " = ") t
    let
      lhs = String.trim (CU.take eqIdx t)
      vLoop = String.trim (CU.drop (eqIdx + 3) t)
    rest <- String.stripPrefix (Pattern "var ") lhs
    v <- Array.head (String.split (Pattern " ") rest)
    if isSimpleIdent v && isSimpleIdent vLoop && v /= vLoop then Just (Tuple v vLoop) else Nothing
  _ -> Nothing

isTempDeclItem :: ScopedItem -> Boolean
isTempDeclItem = case _ of
  SingleStmt (GoRaw { text }) -> String.stripPrefix (Pattern "var __t") (String.trim text) /= Nothing
  SingleStmt s -> isDiscardStmt s
  _ -> false

isTrailingBranchFooter :: ScopedItem -> Boolean
isTrailingBranchFooter = case _ of
  SingleStmt (GoRaw { text }) ->
    let t = String.trim text
    in String.stripPrefix (Pattern "end_branch_") t /= Nothing
      || String.stripPrefix (Pattern "goto __loop_done_") t /= Nothing
  SingleStmt (GoReturn (GoVar rv)) -> String.stripPrefix (Pattern "__t") rv /= Nothing
  SingleStmt (GoMutate lhs (GoVar rv)) ->
    (String.stripPrefix (Pattern "__t") lhs /= Nothing || String.stripPrefix (Pattern "__loop_res_") lhs /= Nothing)
      && String.stripPrefix (Pattern "__t") rv /= Nothing
  _ -> false

trimTrailingFooter :: Array ScopedItem -> { core :: Array ScopedItem, footer :: Array ScopedItem }
trimTrailingFooter items = go (Array.length items)
  where
  go end
    | end > 0 && maybe false isTrailingBranchFooter (Array.index items (end - 1)) = go (end - 1)
    | otherwise = { core: Array.take end items, footer: Array.drop end items }

parseAsciiByteLoad :: String -> Maybe { iVar :: String, sVar :: String, cVar :: String, okVar :: String }
parseAsciiByteLoad raw = do
  let t = String.trim raw
  r1 <- String.stripPrefix (Pattern "if uint64(") t
  idx1 <- String.indexOf (Pattern ") < uint64(len(") r1
  let
    iVar = CU.take idx1 r1
    r2 = CU.drop (idx1 + CU.length ") < uint64(len(") r1
  idx2 <- String.indexOf (Pattern ")) { ") r2
  let
    sVar = CU.take idx2 r2
    r3 = CU.drop (idx2 + CU.length ")) { ") r2
  idx3 <- String.indexOf (Pattern " = ") r3
  let
    cVar = CU.take idx3 r3
    r4 = CU.drop (idx3 + 3) r3
    expectedIdx = sVar <> "[" <> iVar <> "]; "
  r5 <- String.stripPrefix (Pattern expectedIdx) r4
  okVar <- String.stripSuffix (Pattern " = true }") r5
  if isSimpleIdent iVar && isSimpleIdent sVar && isSimpleIdent cVar && isSimpleIdent okVar then
    Just { iVar, sVar, cVar, okVar }
  else Nothing

parseByteLit :: GoExpr -> Maybe Int
parseByteLit = case _ of
  GoCall (GoVar "byte") [ GoInt n ] | n >= 0 && n <= 255 -> Just n
  GoRaw { text } -> do
    inner <- String.stripPrefix (Pattern "byte(") (String.trim text) >>= String.stripSuffix (Pattern ")")
    n <- Int.fromString (String.trim inner)
    if n >= 0 && n <= 255 then Just n else Nothing
  _ -> Nothing

isPureNoCallExpr :: GoExpr -> Boolean
isPureNoCallExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoRaw { text } ->
    let t = String.trim text
    in t == "true" || t == "false" || parseByteLit (rawGo t) /= Nothing
  GoBinOp op l r -> op /= "/" && op /= "%" && isPureNoCallExpr l && isPureNoCallExpr r
  GoPrefixOp _ e -> isPureNoCallExpr e
  GoStructAccess o _ -> isPureNoCallExpr o
  GoRecordFieldAccess o _ -> isPureNoCallExpr o
  GoRecordAccess o _ -> isPureNoCallExpr o
  GoSelector o _ -> isPureNoCallExpr o
  _ -> false

-- Extract the finite set of byte values that `cVar` MUST match for `cond` to
-- evaluate to `true` (and prove that for all other byte values, `cond` is
-- guaranteed `false` with zero side effects).
extractRequiredByteDelims :: String -> GoExpr -> Maybe (Array Int)
extractRequiredByteDelims cVar = go
  where
  go = case _ of
    GoBinOp "==" (GoVar v) rhs | v == cVar -> map (\b -> [ b ]) (parseByteLit rhs)
    GoBinOp "==" lhs (GoVar v) | v == cVar -> map (\b -> [ b ]) (parseByteLit lhs)
    GoBinOp "&&" l r ->
      case go l of
        Just bs -> Just bs
        Nothing -> if isPureNoCallExpr l then go r else Nothing
    GoBinOp "||" l r -> do
      bs1 <- go l
      bs2 <- go r
      pure (bs1 <> bs2)
    _ -> Nothing

parseSpanAppend :: String -> String -> String -> GoExpr -> Maybe { sb :: String, loVar :: String, hiVar :: String }
parseSpanAppend cuI srcVar cVar = case _ of
  GoIfElse (GoRaw { text: cond1 }) then1 [ GoIfElse (GoRaw { text: cond2 }) [ GoRaw { text: incHi } ] spillStmts ] -> do
    let t1 = String.trim cond1
    idxLo <- String.indexOf (Pattern " == -1 && uint64(") t1
    let
      loVar = String.trim (CU.take idxLo t1)
      expectedRest1 = " == -1 && uint64(" <> cuI <> ") < uint64(len(" <> srcVar <> "))"
    if CU.drop idxLo t1 /= expectedRest1 then Nothing else pure unit
    sb <- String.stripSuffix (Pattern "_lo") loVar
    let hiVar = sb <> "_hi"
    let expectedCond2 = loVar <> " >= 0 && int(" <> cuI <> ") == " <> hiVar <> " && " <> hiVar <> " < len(" <> srcVar <> ")"
    if String.trim cond2 /= expectedCond2 then Nothing else pure unit
    if String.trim incHi /= (hiVar <> "++") then Nothing else pure unit
    case then1 of
      [ GoMutate l1 (GoRaw { text: r1 }), GoMutate l2 (GoRaw { text: r2 }) ]
        | l1 == loVar && String.trim r1 == ("int(" <> cuI <> ")")
        , l2 == hiVar && String.trim r2 == ("int(" <> cuI <> ") + 1") -> pure unit
      _ -> Nothing
    case spillStmts of
      [ GoIfElse (GoRaw { text: sc }) [ GoMutate sb1 (GoRaw { text: sp }) ] []
      , GoMutate lo2 (GoRaw { text: neg2 })
      , GoMutate sb2 (GoCall (GoVar "append") [ GoVar sb3, GoVar c2 ])
      ]
        | String.trim sc == (loVar <> " >= 0")
        , sb1 == sb && sb2 == sb && sb3 == sb && lo2 == loVar
        , String.trim neg2 == "-2" && c2 == cVar
        , String.trim sp == ("append(" <> sb <> "[:0], " <> srcVar <> "[" <> loVar <> ":" <> hiVar <> "]...)") ->
            Just { sb, loVar, hiVar }
      _ -> Nothing
  _ -> Nothing

isOneIntExpr :: GoExpr -> Boolean
isOneIntExpr = case _ of
  GoInt 1 -> true
  GoCall (GoVar "int64") [ GoInt 1 ] -> true
  _ -> false

isIntAddOne :: String -> GoExpr -> Boolean
isIntAddOne iVar = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ] -> v == iVar && isOneIntExpr one
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ one, GoVar v ] -> v == iVar && isOneIntExpr one
  GoBinOp "+" (GoVar v) one -> v == iVar && isOneIntExpr one
  GoBinOp "+" one (GoVar v) -> v == iVar && isOneIntExpr one
  _ -> false

varMutatedInStmts :: String -> Array GoExpr -> Boolean
varMutatedInStmts v = Array.any check
  where
  check = case _ of
    GoAssign k e -> k == v || check e
    GoMutate lhs rhs -> lhs == v || String.indexOf (Pattern ("var " <> v <> " ")) (String.trim lhs) == Just 0 || check rhs
    GoBlock ss -> Array.any check ss
    GoFor _ ss -> Array.any check ss
    GoForRange _ ss -> Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoCall f as -> check f || Array.any check as
    GoFuncBlock _ ss _ -> Array.any check ss
    GoFuncLit _ ss e _ -> Array.any check ss || check e
    _ -> false

hasContinueLbl :: String -> Array GoExpr -> Boolean
hasContinueLbl lbl = Array.any check
  where
  check = case _ of
    GoContinue l -> l == lbl
    GoRaw { text } -> String.trim text == ("continue " <> lbl)
    GoBlock ss -> Array.any check ss
    GoFor _ ss -> Array.any check ss
    GoForRange _ ss -> Array.any check ss
    GoIfElse _ y n -> Array.any check y || Array.any check n
    _ -> false

optimizeExpr :: GoExpr -> GoExpr
optimizeExpr = go
  where
  go = case _ of
    GoFor lbl ss ->
      let
        ss1 = map go ss
        ss2 = fromMaybe ss1 (tryOptimizeFor lbl ss1)
      in GoFor lbl ss2
    GoBlock ss -> GoBlock (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (map go ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (map go ss) (go e) ty
    GoCall f as -> GoCall (go f) (map go as)
    GoAssign v e -> GoAssign v (go e)
    GoMutate l e -> GoMutate l (go e)
    GoReturn e -> GoReturn (go e)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoStructValue n tys as -> GoStructValue n tys (map go as)
    GoConstructor n sym tys as -> GoConstructor n sym tys (map go as)
    GoIIFE v e b -> GoIIFE v (go e) (go b)
    other -> other

tryOptimizeFor :: String -> Array GoExpr -> Maybe (Array GoExpr)
tryOptimizeFor lbl rawBody = do
  items <- splitScopedItems rawBody
  -- 1. Skip optional `if false { continue lbl }`
  let
    startIdx = case Array.index items 0 of
      Just (SingleStmt (GoRaw { text })) | String.trim text == ("if false { continue " <> lbl <> " }") -> 1
      _ -> 0
  -- 2. Parse loop header variable copies
  let
    collectHeaders i m
      | i >= Array.length items = { idx: i, iterToLoop: m }
      | otherwise = case Array.index items i of
          Just (SingleStmt s) | isDiscardStmt s -> collectHeaders (i + 1) m
          Just (SingleStmt s) | Just (Tuple v vLoop) <- parseHeaderCopy s ->
            collectHeaders (i + 1) (Map.insert v vLoop m)
          _ -> { idx: i, iterToLoop: m }
    hdr = collectHeaders startIdx Map.empty
  if Map.isEmpty hdr.iterToLoop then Nothing else pure unit
  -- 2b. Skip optional `var __tN ...` temp decl emitted by ControlExprs before branch arms
  let
    skipTopTemps i
      | i < Array.length items && maybe false isTempDeclItem (Array.index items i) = skipTopTemps (i + 1)
      | otherwise = i
    afterHdrIdx = skipTopTemps hdr.idx
  -- 3. Optional upper-bound exit `if (i) >= (n) { <non-continuing exit> }`
  let
    extractUpperExit item = case item of
      BraceGroup [ GoIfElse (GoBinOp ">=" (GoVar iV) (GoVar nV)) exitStmts [] ]
        | not (hasContinueLbl lbl exitStmts) && isSimpleIdent iV && isSimpleIdent nV ->
            Just { iVar: iV, nVar: nV }
      SingleStmt (GoIfElse (GoBinOp ">=" (GoVar iV) (GoVar nV)) exitStmts [])
        | not (hasContinueLbl lbl exitStmts) && isSimpleIdent iV && isSimpleIdent nV ->
            Just { iVar: iV, nVar: nV }
      _ -> Nothing
    { afterExitIdx, mbUpper } = case Array.index items afterHdrIdx >>= extractUpperExit of
      Just u -> { afterExitIdx: afterHdrIdx + 1, mbUpper: Just u }
      Nothing -> { afterExitIdx: afterHdrIdx, mbUpper: Nothing }
  -- 4. Expect the remaining core item (allowing trailing `end_branch_N:` / `return __tN`) to be the ASCII load + `if __cu_ok`
  let { core: tailItems, footer: loopFooter } = trimTrailingFooter (Array.drop afterExitIdx items)
  { wrappedLoad, loadStmts } <- case tailItems of
    [ BraceGroup ss ] -> Just { wrappedLoad: true, loadStmts: flattenBlocks ss }
    _ ->
      let
        unwrapped = Array.mapMaybe (\it -> case it of
          SingleStmt s -> Just s
          _ -> Nothing) tailItems
      in if Array.length unwrapped == Array.length tailItems && not (Array.null unwrapped) then
        Just { wrappedLoad: false, loadStmts: unwrapped }
      else Nothing
  -- 5. Parse ASCII byte load setup + `if okVar { thenStmts } else { elseStmts }` (+ optional trailing `__tA = __tB`)
  let
    isTrailingTmpAssign = case _ of
      GoMutate lhs (GoVar rv) -> String.stripPrefix (Pattern "__t") lhs /= Nothing && String.stripPrefix (Pattern "__t") rv /= Nothing
      s -> isDiscardStmt s
    trimLoadEnd idx
      | idx > 0 && maybe false isTrailingTmpAssign (Array.index loadStmts (idx - 1)) = trimLoadEnd (idx - 1)
      | otherwise = idx
    loadCoreLen = trimLoadEnd (Array.length loadStmts)
    loadSuffix = Array.drop loadCoreLen loadStmts
  if loadCoreLen < 6 then Nothing else pure unit
  Tuple okVar (Tuple thenStmts elseStmts) <- case Array.index loadStmts (loadCoreLen - 1) of
    Just (GoIfElse (GoVar okV) y n) -> Just (Tuple okV (Tuple y n))
    _ -> Nothing
  let setupStmts = Array.take (loadCoreLen - 1) loadStmts
  loadInfo <- Array.findMap
    (\s -> case s of
      GoRaw { text } -> parseAsciiByteLoad text
      _ -> Nothing)
    setupStmts
  if loadInfo.okVar /= okVar then Nothing else pure unit
  -- Resolve `cuI := iVar` and `cuS := srcVar`
  iVar <- Array.findMap
    (\s -> case s of
      GoAssign v (GoVar iv) | v == loadInfo.iVar && Map.member iv hdr.iterToLoop -> Just iv
      _ -> Nothing)
    setupStmts
  srcVar <- Array.findMap
    (\s -> case s of
      GoAssign v (GoVar sv) | v == loadInfo.sVar && isSimpleIdent sv -> Just sv
      _ -> Nothing)
    setupStmts
  iLoop <- Map.lookup iVar hdr.iterToLoop
  -- Verify optional upper exit matches `iVar` and `srcVar` is invariant
  case mbUpper of
    Just u -> if u.iVar /= iVar then Nothing else pure unit
    Nothing -> pure unit
  if varMutatedInStmts srcVar rawBody then Nothing else pure unit
  -- Verify `nVar` (if present and not a loop var) is not mutated in loop
  case mbUpper of
    Just u | not (Map.member u.nVar hdr.iterToLoop) && varMutatedInStmts u.nVar rawBody -> Nothing
    _ -> pure unit
  -- 6. Parse `thenStmts`: optional leading temp decls, 1+ guard arms, 1 default arm, optional dead return/assign footer
  thenItems <- splitScopedItems thenStmts
  let
    skipLeading idx
      | idx < Array.length thenItems && maybe false isTempDeclItem (Array.index thenItems idx) = skipLeading (idx + 1)
      | otherwise = idx
    guardStart = skipLeading 0
    { core: thenCore } = trimTrailingFooter thenItems
    endIdx = Array.length thenCore
    coreCount = endIdx - guardStart
  if coreCount < 2 then Nothing else pure unit
  let
    guardItems = Array.slice guardStart (endIdx - 1) thenItems
    defaultIdx = endIdx - 1
  -- Verify every guard item is `if cond { ... }` (no else) with required byte delimiters
  delimsNested <- traverseGuardDelims loadInfo.cVar guardItems
  let
    uniqueDelims = Array.fromFoldable (Set.fromFoldable (Array.concat delimsNested))
  if Array.null uniqueDelims || Array.length uniqueDelims > 8 then Nothing else pure unit
  -- Verify default item is a pure contiguous-span append arm ending in `continue lbl`
  defaultItem <- Array.index thenItems defaultIdx
  Tuple defaultWrapped defaultStmts <- case defaultItem of
    BraceGroup ss -> Just (Tuple true (flattenBlocks ss))
    _ -> Nothing
  { sb, loVar, hiVar, otherMuts } <- analyzeDefaultSpanArm lbl hdr.iterToLoop iVar iLoop loadInfo.iVar srcVar loadInfo.cVar defaultStmts
  -- Build the guarded delimiter fast-scan block + original 1-byte fallback
  let
    delimConds = map (\b -> srcVar <> "[__sfs_j] != byte(" <> show b <> ")") uniqueDelims
    limInit =
      [ rawGo ("__sfs_lim := int64(len(" <> srcVar <> "))")
      , rawGo "if __sfs_lim > 2147483647 { __sfs_lim = 2147483647 }"
      ] <> case mbUpper of
        Just u -> [ rawGo ("if " <> u.nVar <> " < __sfs_lim { __sfs_lim = " <> u.nVar <> " }") ]
        Nothing -> []
    fastScanIf = GoIfElse
      (rawGo (iVar <> " >= 0 && " <> iVar <> " < 2147483647"))
      (limInit <>
        [ rawGo ("__sfs_j := " <> iVar <> " + 1")
        , rawGo ("for __sfs_j < __sfs_lim && " <> String.joinWith " && " delimConds <> " { __sfs_j++ }")
        , GoIfElse (rawGo (loVar <> " == -1"))
            [ GoMutate loVar (rawGo ("int(" <> iVar <> ")"))
            , GoMutate hiVar (rawGo "int(__sfs_j)")
            ]
            [ GoIfElse (rawGo (loVar <> " >= 0 && int(" <> iVar <> ") == " <> hiVar))
                [ GoMutate hiVar (rawGo "int(__sfs_j)") ]
                [ GoIfElse (rawGo (loVar <> " >= 0"))
                    [ GoMutate sb (rawGo ("append(" <> sb <> "[:0], " <> srcVar <> "[" <> loVar <> ":" <> hiVar <> "]...)")) ]
                    []
                , GoMutate loVar (rawGo "-2")
                , GoMutate sb (rawGo ("append(" <> sb <> ", " <> srcVar <> "[" <> iVar <> ":__sfs_j]...)"))
                ]
            ]
        , GoMutate iLoop (GoVar "__sfs_j")
        ] <> otherMuts <> [ GoContinue lbl ])
      []
    newDefaultStmts = [ fastScanIf ] <> defaultStmts
    newDefaultItem = if defaultWrapped then BraceGroup newDefaultStmts else SingleStmt (GoBlock newDefaultStmts)
    newThenItems = Array.take defaultIdx thenItems <> [ newDefaultItem ] <> Array.drop (defaultIdx + 1) thenItems
    newIfOk = GoIfElse (GoVar okVar) (renderScopedItems newThenItems) elseStmts
    newLoadStmts = setupStmts <> [ newIfOk ] <> loadSuffix
    newTailItems =
      if wrappedLoad then [ BraceGroup newLoadStmts ]
      else map SingleStmt newLoadStmts
    newItems = Array.take afterExitIdx items <> newTailItems <> loopFooter
  Just (renderScopedItems newItems)

maybe :: forall a b. b -> (a -> b) -> Maybe a -> b
maybe def f = case _ of
  Nothing -> def
  Just a -> f a

traverseGuardDelims :: String -> Array ScopedItem -> Maybe (Array (Array Int))
traverseGuardDelims cVar = foldl step (Just [])
  where
  step mAcc item = do
    acc <- mAcc
    cond <- case item of
      BraceGroup [ GoIfElse c _ [] ] -> Just c
      SingleStmt (GoIfElse c _ []) -> Just c
      _ -> Nothing
    bs <- extractRequiredByteDelims cVar cond
    pure (Array.snoc acc bs)

analyzeDefaultSpanArm
  :: String
  -> Map String String
  -> String
  -> String
  -> String
  -> String
  -> String
  -> Array GoExpr
  -> Maybe { sb :: String, loVar :: String, hiVar :: String, otherMuts :: Array GoExpr }
analyzeDefaultSpanArm lbl iterToLoop iVar iLoop cuI srcVar cVar stmts = do
  lastStmt <- Array.last stmts
  if not (isContinueLbl lbl lastStmt) then Nothing else pure unit
  let
    body = Array.take (Array.length stmts - 1) stmts
    loopToIter = Map.fromFoldable (map (\(Tuple v lp) -> Tuple lp v) (Map.toUnfoldable iterToLoop :: Array (Tuple String String)))
  res <- foldl (step loopToIter) (Just { sawInc: false, span: Nothing, otherMuts: [] }) body
  sp <- res.span
  if res.sawInc then Just { sb: sp.sb, loVar: sp.loVar, hiVar: sp.hiVar, otherMuts: res.otherMuts }
  else Nothing
  where
  step loopToIter mAcc s = do
    acc <- mAcc
    if isDiscardStmt s then Just acc
    else case s of
      GoMutate lhs rhs
        | lhs == iLoop && isIntAddOne iVar rhs && not acc.sawInc ->
            Just (acc { sawInc = true })
        | Just v <- Map.lookup lhs loopToIter, lhs /= iLoop, rhs == GoVar v ->
            Just (acc { otherMuts = Array.snoc acc.otherMuts s })
      _ | Just sp <- parseSpanAppend cuI srcVar cVar s, acc.span == Nothing ->
            Just (acc { span = Just sp })
      _ -> Nothing

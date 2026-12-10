module Gopurs.Opt.Linear.LinearArraySnoc.TailDrain
  ( tryOptimizeTailDrainFor
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)

-- ---- Absorbing-branch bulk tail-drain for linear slice accumulators ----
-- When a `GoFor` loop iterates `i` up to `n` indexing an invariant slice `arr`,
-- and the first branch inside `if !mb.V1 { exit } else { ... }` has a pure
-- absorbing condition (guaranteed to remain `true` on every subsequent step)
-- that simply increments `i` by 1 and appends `arr[i]` via `AppendGrow` into a
-- fresh slice accumulator `acc`, replaces the element-by-element drain with a
-- guarded O(1) capped 3-index subslice (`arr[i:n:n]` when `len(acc) == 0`) or
-- single bulk `append(acc, arr[i:n]...)` followed by immediate loop exit.

data ScopedItem
  = SingleStmt GoExpr
  | BraceGroup (Array GoExpr)

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

splitScopedItems :: Array GoExpr -> Maybe (Array ScopedItem)
splitScopedItems raw = go 0 []
  where
  stmts = flattenBlocks raw
  n = Array.length stmts
  isOpen = case _ of
    GoRaw { text } -> String.trim text == "{"
    _ -> false
  isClose = case _ of
    GoRaw { text } -> String.trim text == "}"
    _ -> false
  go i acc
    | i >= n = Just acc
    | otherwise = case Array.index stmts i of
        Nothing -> Just acc
        Just s
          | isOpen s -> do
              { inner, nextIdx } <- readBrace (i + 1) 1 []
              go nextIdx (Array.snoc acc (BraceGroup inner))
          | isClose s -> Nothing
          | otherwise -> go (i + 1) (Array.snoc acc (SingleStmt s))
  readBrace i depth inner
    | i >= n = Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Nothing
        Just s
          | isOpen s -> readBrace (i + 1) (depth + 1) (Array.snoc inner s)
          | isClose s ->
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

extractVarDeclLhs :: String -> Maybe String
extractVarDeclLhs lhs = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
  v <- Array.head (String.split (Pattern " ") rest)
  if isSimpleIdent v then Just v else Nothing

isDiscardStmt :: GoExpr -> Boolean
isDiscardStmt = case _ of
  GoMutate "_" (GoVar _) -> true
  GoRaw { text } -> String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing
  _ -> false

parseHeaderCopy :: GoExpr -> Maybe (Tuple String String)
parseHeaderCopy = case _ of
  GoMutate lhs (GoVar vLoop) -> do
    v <- extractVarDeclLhs lhs
    if isSimpleIdent v && isSimpleIdent vLoop && v /= vLoop then Just (Tuple v vLoop) else Nothing
  GoRaw { text } -> do
    let t = String.trim text
    eqIdx <- String.lastIndexOf (Pattern " = ") t
    let
      lhs = String.trim (CU.take eqIdx t)
      vLoop = String.trim (CU.drop (eqIdx + 3) t)
    v <- extractVarDeclLhs lhs
    if isSimpleIdent v && isSimpleIdent vLoop && v /= vLoop then Just (Tuple v vLoop) else Nothing
  _ -> Nothing

isTempDeclItem :: ScopedItem -> Boolean
isTempDeclItem = case _ of
  SingleStmt (GoRaw { text }) -> String.stripPrefix (Pattern "var __t") (String.trim text) /= Nothing
  SingleStmt s -> isDiscardStmt s
  _ -> false

isBranchFooterItem :: ScopedItem -> Boolean
isBranchFooterItem = case _ of
  SingleStmt (GoRaw { text }) ->
    let t = String.trim text
    in String.stripPrefix (Pattern "end_branch_") t /= Nothing
      || String.stripPrefix (Pattern "goto __loop_done_") t /= Nothing
  SingleStmt (GoReturn (GoVar rv)) -> String.stripPrefix (Pattern "__t") rv /= Nothing
  SingleStmt (GoMutate lhs (GoVar rv)) ->
    (String.stripPrefix (Pattern "__t") lhs /= Nothing || String.stripPrefix (Pattern "__loop_res_") lhs /= Nothing)
      && String.stripPrefix (Pattern "__t") rv /= Nothing
  _ -> false

maybe :: forall a b. b -> (a -> b) -> Maybe a -> b
maybe def f = case _ of
  Nothing -> def
  Just a -> f a

trimTrailingFooter :: Array ScopedItem -> { core :: Array ScopedItem, footer :: Array ScopedItem }
trimTrailingFooter items = go (Array.length items)
  where
  go end
    | end > 0 && maybe false isBranchFooterItem (Array.index items (end - 1)) = go (end - 1)
    | otherwise = { core: Array.take end items, footer: Array.drop end items }

parseConstInt :: GoExpr -> Maybe Int
parseConstInt = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoPrefixOp "-" e -> map negate (parseConstInt e)
  GoRaw { text } ->
    let t = String.trim text
    in case String.stripPrefix (Pattern "int64(") t >>= String.stripSuffix (Pattern ")") of
      Just inner -> Int.fromString (String.trim inner)
      Nothing -> Int.fromString t
  _ -> Nothing

parseConstBool :: GoExpr -> Maybe Boolean
parseConstBool = case _ of
  GoRaw { text } -> case String.trim text of
    "true" -> Just true
    "false" -> Just false
    _ -> Nothing
  _ -> Nothing

isConstScalar :: GoExpr -> Boolean
isConstScalar e = parseConstInt e /= Nothing || parseConstBool e /= Nothing

evalConstBool :: GoExpr -> Maybe Boolean
evalConstBool e = case parseConstBool e of
  Just b -> Just b
  Nothing -> case e of
    GoPrefixOp "!" inner -> map not (evalConstBool inner)
    GoBinOp "&&" l r -> do
      bl <- evalConstBool l
      if not bl then Just false else evalConstBool r
    GoBinOp "||" l r -> do
      bl <- evalConstBool l
      if bl then Just true else evalConstBool r
    GoBinOp op l r -> case parseConstInt l, parseConstInt r of
      Just a, Just b -> case op of
        "<" -> Just (a < b)
        "<=" -> Just (a <= b)
        ">" -> Just (a > b)
        ">=" -> Just (a >= b)
        "==" -> Just (a == b)
        "!=" -> Just (a /= b)
        _ -> Nothing
      _, _ -> case parseConstBool l, parseConstBool r of
        Just a, Just b -> case op of
          "==" -> Just (a == b)
          "!=" -> Just (a /= b)
          _ -> Nothing
        _, _ -> Nothing
    _ -> Nothing

isPureCond :: GoExpr -> Boolean
isPureCond = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoCall (GoVar "int64") [ a ] -> isPureCond a
  GoRaw { text } ->
    let t = String.trim text
    in t == "true" || t == "false" || Int.fromString t /= Nothing
  GoBinOp op l r -> op /= "/" && op /= "%" && isPureCond l && isPureCond r
  GoPrefixOp _ a -> isPureCond a
  _ -> false

collectGoVars :: GoExpr -> Set String
collectGoVars = go Set.empty
  where
  go acc = case _ of
    GoVar v -> Set.insert v acc
    GoCall (GoVar "int64") [ a ] -> go acc a
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ a -> go acc a
    _ -> acc

substExprMap :: Map String GoExpr -> GoExpr -> GoExpr
substExprMap subst =
  if Map.isEmpty subst then identity else go
  where
  go = case _ of
    GoVar v -> case Map.lookup v subst of
      Just rep -> rep
      Nothing -> GoVar v
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    other -> other

isFieldOf :: String -> String -> GoExpr -> Boolean
isFieldOf v f = case _ of
  GoStructAccess (GoVar x) f' -> x == v && f' == f
  GoSelector (GoVar x) f' -> x == v && f' == f
  GoRecordFieldAccess (GoVar x) f' -> x == v && f' == f
  GoRaw { text } ->
    let t = String.trim text
    in t == (v <> "." <> f) || t == ("(" <> v <> "." <> f <> ")")
  _ -> false

isNotFieldV1 :: String -> GoExpr -> Boolean
isNotFieldV1 v = case _ of
  GoPrefixOp "!" inner -> isFieldOf v "V1" inner
  GoRaw { text } ->
    let t = String.trim text
    in t == ("!" <> v <> ".V1") || t == ("(!" <> v <> ".V1)") || t == ("!(" <> v <> ".V1)")
  _ -> false

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar target = check
  where
  check = case _ of
    GoVar v -> v == target
    GoRaw { text } -> String.contains (Pattern target) text
    GoCall f as -> check f || Array.any check as
    GoSelector o _ -> check o
    GoStructAccess o _ -> check o
    GoRecordAccess o _ -> check o
    GoRecordFieldAccess o _ -> check o
    GoRecordAccessStatic o _ _ -> check o
    GoRecordDict _ ps -> Array.any (\(Tuple _ e) -> check e) ps
    GoRecordUpdateNative _ o ps -> check o || Array.any (\(Tuple _ e) -> check e) ps
    GoRecordUpdateDict o ps -> check o || Array.any (\(Tuple _ e) -> check e) ps
    GoStructValue _ _ as -> Array.any check as
    GoConstructor _ _ _ as -> Array.any check as
    GoConstructorAccess o _ _ _ _ -> check o
    GoBoxStructPointer _ e -> check e
    GoBoxIntArray e -> check e
    GoUnboxIntArray e -> check e
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoIndex e i -> check e || check i
    GoBlock ss -> Array.any check ss
    GoFor _ ss -> Array.any check ss
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoAssign _ e -> check e
    GoMutate _ e -> check e
    GoReturn e -> check e
    GoFuncBlock _ ss _ -> Array.any check ss
    GoFuncLit _ ss e _ -> Array.any check ss || check e
    GoIIFE _ e b -> check e || check b
    _ -> false

varWrittenInBody :: String -> Array GoExpr -> Boolean
varWrittenInBody v = Array.any check
  where
  check = case _ of
    GoAssign k e -> k == v || check e
    GoMutate lhs rhs -> lhs == v || extractVarDeclLhs lhs == Just v || check rhs
    GoBlock ss -> Array.any check ss
    GoFor _ ss -> Array.any check ss
    GoForRange _ ss -> Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoCall f as -> check f || Array.any check as
    GoFuncBlock _ ss _ -> Array.any check ss
    GoFuncLit _ ss e _ -> Array.any check ss || check e
    _ -> false

data ExitKind
  = ReturnExit GoExpr
  | GotoExit String GoExpr String

parseExitStmts :: Maybe String -> Maybe String -> Array GoExpr -> Maybe ExitKind
parseExitStmts mbResVar mbDoneLabel stmts = case flattenBlocks stmts of
  [ GoReturn e ] -> Just (ReturnExit e)
  [ GoMutate resV e, GoRaw { text } ]
    | mbResVar == Just resV
    , Just doneL <- mbDoneLabel
    , String.trim text == ("goto " <> doneL) ->
        Just (GotoExit resV e doneL)
  [ GoMutate tmpV e, GoRaw { text } ]
    | String.stripPrefix (Pattern "__t") tmpV /= Nothing
    , Just endLbl <- String.stripPrefix (Pattern "goto ") (String.trim text)
    , String.stripPrefix (Pattern "end_branch_") endLbl /= Nothing ->
        Just (GotoExit tmpV e endLbl)
  _ -> Nothing

exitExpr :: ExitKind -> GoExpr
exitExpr = case _ of
  ReturnExit e -> e
  GotoExit _ e _ -> e

renderExitWith :: Map String GoExpr -> ExitKind -> Array GoExpr
renderExitWith subst = case _ of
  ReturnExit e -> [ GoReturn (substExprMap subst e) ]
  GotoExit resV e doneL -> [ GoMutate resV (substExprMap subst e), rawGo ("goto " <> doneL) ]

tryOptimizeTailDrainFor
  :: String
  -> Array String
  -> Maybe String
  -> Maybe String
  -> Array GoExpr
  -> Maybe (Array GoExpr)
tryOptimizeTailDrainFor lbl freshVars mbResVar mbDoneLabel rawBody = do
  items <- splitScopedItems rawBody
  let
    freshSet = Set.fromFoldable freshVars
    startIdx = case Array.index items 0 of
      Just (SingleStmt (GoRaw { text })) | String.trim text == ("if false { continue " <> lbl <> " }") -> 1
      _ -> 0
    collectHeaders i m
      | i >= Array.length items = { idx: i, iterToLoop: m }
      | otherwise = case Array.index items i of
          Just (SingleStmt s) | isDiscardStmt s -> collectHeaders (i + 1) m
          Just (SingleStmt s) | Just (Tuple v vLoop) <- parseHeaderCopy s ->
            collectHeaders (i + 1) (Map.insert v vLoop m)
          _ -> { idx: i, iterToLoop: m }
    hdr = collectHeaders startIdx Map.empty
  if Map.isEmpty hdr.iterToLoop then Nothing else pure unit
  -- Skip optional `var __tN ...` temp decl emitted by ControlExprs before branch arms
  let
    skipTemps i
      | i < Array.length items && maybe false isTempDeclItem (Array.index items i) = skipTemps (i + 1)
      | otherwise = i
    exitIdx = skipTemps hdr.idx
  -- Upper-bound exit `if (i) >= (n) { exit }`
  exitItem <- Array.index items exitIdx
  { iVar, nVar, exitKind } <- case exitItem of
    BraceGroup [ GoIfElse (GoBinOp ">=" (GoVar iV) (GoVar nV)) exStmts [] ] -> do
      ek <- parseExitStmts mbResVar mbDoneLabel exStmts
      if Map.member iV hdr.iterToLoop && isSimpleIdent nV then Just { iVar: iV, nVar: nV, exitKind: ek } else Nothing
    SingleStmt (GoIfElse (GoBinOp ">=" (GoVar iV) (GoVar nV)) exStmts []) -> do
      ek <- parseExitStmts mbResVar mbDoneLabel exStmts
      if Map.member iV hdr.iterToLoop && isSimpleIdent nV then Just { iVar: iV, nVar: nV, exitKind: ek } else Nothing
    _ -> Nothing
  -- For pre-TailReturnPass `GotoExit tmpV _ endLbl`, verify `endLbl:` + return/loop_res footer exists after the load block
  let { core: tailItems, footer: loopFooter } = trimTrailingFooter (Array.drop (exitIdx + 1) items)
  case exitKind of
    GotoExit tmpV _ endLbl | String.stripPrefix (Pattern "end_branch_") endLbl /= Nothing ->
      let
        hasLabel = Array.any (\it -> case it of
          SingleStmt (GoRaw { text }) -> String.trim text == (endLbl <> ":")
          _ -> false) loopFooter
        usesTmp = Array.any (\it -> case it of
          SingleStmt (GoReturn (GoVar rv)) -> rv == tmpV
          SingleStmt (GoMutate lhs (GoVar rv)) -> rv == tmpV && mbResVar == Just lhs
          _ -> false) loopFooter
      in if hasLabel && usesTmp then pure unit else Nothing
    _ -> pure unit
  iLoop <- Map.lookup iVar hdr.iterToLoop
  if exprMentionsVar iVar (exitExpr exitKind) then Nothing else pure unit
  -- Expect remaining tail item to be the safeIndex load + `if !mb.V1 { ... } else { ... }`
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
  let
    isTrailingLoadStmt = case _ of
      GoMutate lhs (GoVar rv) -> String.stripPrefix (Pattern "__t") lhs /= Nothing && String.stripPrefix (Pattern "__t") rv /= Nothing
      s -> isDiscardStmt s
    trimLoadEnd idx
      | idx > 0 && maybe false isTrailingLoadStmt (Array.index loadStmts (idx - 1)) = trimLoadEnd (idx - 1)
      | otherwise = idx
    loadCoreLen = trimLoadEnd (Array.length loadStmts)
    loadSuffix = Array.drop loadCoreLen loadStmts
  if loadCoreLen < 5 then Nothing else pure unit
  Tuple condNotV1 (Tuple exit2Stmts elseStmts) <- case Array.index loadStmts (loadCoreLen - 1) of
    Just (GoIfElse c y n) | not (Array.null n) -> Just (Tuple c (Tuple y n))
    _ -> Nothing
  let
    isSetupNoise = case _ of
      GoRaw { text } -> String.stripPrefix (Pattern "var __t") (String.trim text) /= Nothing
      s -> isDiscardStmt s
    setupStmts = Array.filter (not <<< isSetupNoise) (Array.take (loadCoreLen - 1) loadStmts)
  { arrVar, arrArg, idxArg, resName, mbVar } <- case setupStmts of
    [ GoAssign arrArg (GoVar arrVar)
    , GoAssign idxArg (GoVar iV')
    , GoAssign resName (GoStructValue "Data.Maybe.Maybe" [ _, TypeBool ] [ _, GoRaw { text: fLit } ])
    , GoIfElse (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar idxA1 ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar arrA1 ] ]))
        [ GoMutate resN1 (GoStructValue "Data.Maybe.Maybe" [ _, TypeBool ] [ GoIndex (GoVar arrA2) (GoVar idxA2), GoRaw { text: tLit } ]) ]
        []
    , GoAssign mbVar (GoVar resN2)
    ] | iV' == iVar && idxA1 == idxArg && idxA2 == idxArg && arrA1 == arrArg && arrA2 == arrArg
      && resN1 == resName && resN2 == resName && String.trim fLit == "false" && String.trim tLit == "true" ->
        Just { arrVar, arrArg, idxArg, resName, mbVar }
    [ GoAssign arrArg (GoVar arrVar)
    , GoAssign idxArg (GoVar iV')
    , GoAssign resName (GoStructValue "Data.Maybe.Maybe" [ _, TypeBool ] [ _, GoRaw { text: fLit } ])
    , GoIfElse (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar idxA1 ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar arrA1 ] ]))
        [ GoMutate resN1 (GoStructValue "Data.Maybe.Maybe" [ _, TypeBool ] [ GoIndex (GoVar arrA2) (GoVar idxA2), GoRaw { text: tLit } ]) ]
        []
    ] | iV' == iVar && idxA1 == idxArg && idxA2 == idxArg && arrA1 == arrArg && arrA2 == arrArg
      && resN1 == resName && String.trim fLit == "false" && String.trim tLit == "true" ->
        Just { arrVar, arrArg, idxArg, resName, mbVar: resName }
    _ -> Nothing
  if not (isNotFieldV1 mbVar condNotV1) then Nothing else pure unit
  if varWrittenInBody arrVar rawBody then Nothing else pure unit
  if not (Map.member nVar hdr.iterToLoop) && varWrittenInBody nVar rawBody then Nothing else pure unit
  -- Inspect first branch inside `elseStmts` (skipping optional leading `var __t...`)
  elseItems <- splitScopedItems elseStmts
  let
    skipElseTemps i
      | i < Array.length elseItems && maybe false isTempDeclItem (Array.index elseItems i) = skipElseTemps (i + 1)
      | otherwise = i
    firstElseIdx = skipElseTemps 0
  firstElse <- Array.index elseItems firstElseIdx
  { wrappedArm, cond, armBody } <- case firstElse of
    BraceGroup [ GoIfElse c body [] ] -> Just { wrappedArm: true, cond: c, armBody: flattenBlocks body }
    SingleStmt (GoIfElse c body []) -> Just { wrappedArm: false, cond: c, armBody: flattenBlocks body }
    _ -> Nothing
  lastArm <- Array.last armBody
  let
    endsCont = case lastArm of
      GoContinue l -> l == lbl
      GoRaw { text } -> String.trim text == ("continue " <> lbl)
      _ -> false
  if not endsCont then Nothing else pure unit
  let
    armCore = Array.take (Array.length armBody - 1) armBody
    loopToIter = Map.fromFoldable (map (\(Tuple v lp) -> Tuple lp v) (Map.toUnfoldable hdr.iterToLoop :: Array (Tuple String String)))
    isOneInt = case _ of
      GoInt 1 -> true
      GoCall (GoVar "int64") [ GoInt 1 ] -> true
      _ -> false
    isIncI = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ] -> v == iVar && isOneInt one
      GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ one, GoVar v ] -> v == iVar && isOneInt one
      GoBinOp "+" (GoVar v) one -> v == iVar && isOneInt one
      GoBinOp "+" one (GoVar v) -> v == iVar && isOneInt one
      _ -> false
    analyzeStep mAcc s = do
      acc <- mAcc
      if isDiscardStmt s then Just acc
      else case s of
        GoMutate lhs rhs
          | lhs == iLoop && isIncI rhs && not acc.sawInc ->
              Just (acc { sawInc = true })
          | Set.member lhs freshSet
          , Just accV <- Map.lookup lhs loopToIter
          , GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoVar accV', elemE ] <- rhs
          , accV' == accV && isFieldOf mbVar "V0" elemE && acc.accVar == Nothing ->
              Just (acc { accVar = Just accV })
          | Just v <- Map.lookup lhs loopToIter, lhs /= iLoop ->
              if rhs == GoVar v then Just acc
              else if isConstScalar rhs then Just (acc { constSubst = Map.insert v rhs acc.constSubst })
              else Nothing
        _ -> Nothing
  armRes <- foldl analyzeStep (Just { sawInc: false, accVar: Nothing, constSubst: Map.empty }) armCore
  accVar <- armRes.accVar
  if not armRes.sawInc || nVar == iVar || nVar == accVar || Map.member nVar armRes.constSubst then Nothing else pure unit
  -- Verify `cond` is pure and absorbing under `armRes.constSubst`
  if not (isPureCond cond) then Nothing else pure unit
  let
    condVars = collectGoVars cond
    forbidden = Set.fromFoldable [ iVar, accVar, mbVar, resName, arrVar, arrArg, idxArg ]
    condVarOk v = not (Set.member v forbidden)
      && (Map.member v hdr.iterToLoop || not (varWrittenInBody v rawBody))
  if not (Array.all condVarOk (Array.fromFoldable condVars)) then Nothing else pure unit
  let
    touchesConst = Array.any (\v -> Map.member v armRes.constSubst) (Array.fromFoldable condVars)
    isAbsorbing =
      if not touchesConst then true
      else evalConstBool (substExprMap armRes.constSubst cond) == Just true
  if not isAbsorbing then Nothing else pure unit
  -- Emit guarded bulk tail-drain before the original 1-element fallback
  let
    bulkGuard = rawGo ("(" <> iVar <> " >= 0) && (" <> nVar <> " <= int64(len(" <> arrVar <> "))) && (" <> nVar <> " <= 2147483647)")
    bulkUpdate = GoIfElse
      (rawGo ("len(" <> accVar <> ") == 0"))
      [ GoMutate accVar (rawGo (arrVar <> "[" <> iVar <> ":" <> nVar <> ":" <> nVar <> "]")) ]
      [ GoMutate accVar (GoCall (GoVar "append") [ GoVar accVar, rawGo (arrVar <> "[" <> iVar <> ":" <> nVar <> "]...") ]) ]
    bulkDrain = GoIfElse bulkGuard ([ bulkUpdate ] <> renderExitWith armRes.constSubst exitKind) []
    newArmIf = GoIfElse cond ([ bulkDrain ] <> armBody) []
    newFirstElse = if wrappedArm then BraceGroup [ newArmIf ] else SingleStmt newArmIf
    -- Also fuse any sibling transition arm that appends one element to `accVar`
    -- and unconditionally transitions into the absorbing tail-drain state
    -- (`evalConstBool (subst nextSubst cond) == Just true`) into a single
    -- `PrependCopySlice(elem, arr[i+1:n])` + immediate exit (avoiding cap-1
    -- heap alloc followed by a second tail-copy realloc on the next iteration).
    analyzeTransArm stmts = do
      lastS <- Array.last stmts
      let
        isCont = case lastS of
          GoContinue l -> l == lbl
          GoRaw { text } -> String.trim text == ("continue " <> lbl)
          _ -> false
      if not isCont then Nothing else pure unit
      let
        core = Array.take (Array.length stmts - 1) stmts
        stepS mAcc s = do
          acc <- mAcc
          if isDiscardStmt s then Just acc
          else case s of
            GoMutate lhs rhs
              | lhs == iLoop && isIncI rhs && not acc.sawInc ->
                  Just (acc { sawInc = true })
              | Set.member lhs freshSet
              , Just accV <- Map.lookup lhs loopToIter
              , accV == accVar
              , GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoVar accV', elemE ] <- rhs
              , accV' == accVar && acc.elemExpr == Nothing ->
                  Just (acc { elemExpr = Just elemE })
              | Just v <- Map.lookup lhs loopToIter, lhs /= iLoop ->
                  if rhs == GoVar v then Just acc
                  else if v == nVar then Nothing
                  else Just (acc { nextSubst = Map.insert v rhs acc.nextSubst })
            _ -> Nothing
      res <- foldl stepS (Just { sawInc: false, elemExpr: Nothing, nextSubst: Map.empty }) core
      elemE <- res.elemExpr
      if not res.sawInc then Nothing else pure unit
      let
        condSubst = Map.filter isConstScalar res.nextSubst
        condVarsTransOk = Array.all (\v -> Map.member v condSubst || not (Map.member v res.nextSubst)) (Array.fromFoldable condVars)
      if not condVarsTransOk then Nothing else pure unit
      if evalConstBool (substExprMap condSubst cond) /= Just true then Nothing else pure unit
      -- Ensure non-const expressions in nextSubst do not mention accVar or iVar after mutation
      -- (we bind each non-const updated loop var to a temp before mutating accVar).
      let
        bindAndSubst = foldl
          (\acc (Tuple v e) ->
            if isConstScalar e then
              { binds: acc.binds, subst: Map.insert v e acc.subst, idx: acc.idx }
            else
              let tmp = "__td_s_" <> show acc.idx
              in { binds: Array.snoc acc.binds (GoAssign tmp e), subst: Map.insert v (GoVar tmp) acc.subst, idx: acc.idx + 1 })
          { binds: [], subst: Map.empty, idx: 0 }
          (Map.toUnfoldable res.nextSubst :: Array (Tuple String GoExpr))
        transGuard = rawGo ("(" <> iVar <> " >= 0) && (" <> iVar <> " < " <> nVar <> ") && (" <> nVar <> " <= int64(len(" <> arrVar <> "))) && (" <> nVar <> " <= 2147483647) && (len(" <> accVar <> ") == 0)")
        prepCall = GoCall (GoSelector (GoVar "gopurs_runtime") "PrependCopySlice") [ elemE, rawGo (arrVar <> "[" <> iVar <> "+1:" <> nVar <> "]") ]
        fastBranch = GoIfElse transGuard (bindAndSubst.binds <> [ GoMutate accVar prepCall ] <> renderExitWith bindAndSubst.subst exitKind) []
      Just ([ fastBranch ] <> stmts)
    rewriteTransItem = case _ of
      BraceGroup ss -> case analyzeTransArm (flattenBlocks ss) of
        Just ss' -> BraceGroup ss'
        Nothing -> case splitScopedItems ss of
          Just sub -> BraceGroup (renderScopedItems (map rewriteTransItem sub))
          Nothing -> BraceGroup ss
      SingleStmt (GoIfElse c y n) ->
        let
          y' = case analyzeTransArm (flattenBlocks y) of
            Just r -> r
            Nothing -> y
          n' = case analyzeTransArm (flattenBlocks n) of
            Just r -> r
            Nothing -> n
        in SingleStmt (GoIfElse c y' n')
      other -> other
    tailElseItems = map rewriteTransItem (Array.drop (firstElseIdx + 1) elseItems)
    newElseItems = Array.take firstElseIdx elseItems <> [ newFirstElse ] <> tailElseItems
    newIfNotV1 = GoIfElse condNotV1 exit2Stmts (renderScopedItems newElseItems)
    newLoadStmts = Array.take (loadCoreLen - 1) loadStmts <> [ newIfNotV1 ] <> loadSuffix
    newTailItems =
      if wrappedLoad then [ BraceGroup newLoadStmts ]
      else map SingleStmt newLoadStmts
    newItems = Array.take (exitIdx + 1) items <> newTailItems <> loopFooter
  Just (renderScopedItems newItems)

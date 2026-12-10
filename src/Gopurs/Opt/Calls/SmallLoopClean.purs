module Gopurs.Opt.Calls.SmallLoopClean
  ( cleanSmallLoopDecl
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
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..))
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, flattenBlocks, isSimpleIdent, mapGoExprChildren)

-- | General cleanup for small single-loop self-tail-recursive functions so Go's
-- | mid-stack inliner (budget 80) can inline tight leaf helpers (such as array
-- | prefix-matchers, linear scanners, and small scalar loops):
-- | 1. Eliminates loop-invariant `var v T = v_loop` / `v_loop = v` copies.
-- | 2. Eliminates the header copy of a single tail-updating `acc_loop` variable.
-- | 3. Eliminates trivial single-assignment `tmp := src` aliases of invariant vars.
-- | 4. Merges `var tmp T; tmp = init` into `tmp := init`.
-- | 5. Inverts trailing `if cond { updates; continue lbl }; return ret` and drops
-- |    the loop label (and `if false { continue lbl }`) when no continue remains.
-- | 6. Lowers `gopurs_runtime.IntAdd`/`IntSub` to inline `int64(int32((a)+(b)))`
-- |    inside small cleaned loops (removing cross-package call inliner overhead).

cleanSmallLoopDecl :: GoDecl -> GoDecl
cleanSmallLoopDecl = case _ of
  GoFunctionDecl fn ->
    case tryClean fn.params fn.body of
      Just body' -> GoFunctionDecl (fn { body = body' })
      Nothing -> GoFunctionDecl fn
  other -> other

isDiscard :: GoExpr -> Boolean
isDiscard = case _ of
  GoMutate "_" (GoVar _) -> true
  GoRaw { text } -> String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing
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

parseVarDeclOnly :: GoExpr -> Maybe (Tuple String String)
parseVarDeclOnly = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in if String.contains (Pattern "=") t then Nothing
       else do
         rest <- String.stripPrefix (Pattern "var ") t
         let parts = Array.filter (_ /= "") (String.split (Pattern " ") rest)
         v <- Array.index parts 0
         let ty = String.trim (String.joinWith " " (Array.drop 1 parts))
         if isSimpleIdent v && ty /= "" then Just (Tuple v ty) else Nothing
  _ -> Nothing

isConcreteGoType :: String -> Boolean
isConcreteGoType ty =
  ty == "int64"
    || ty == "int32"
    || ty == "int"
    || ty == "byte"
    || ty == "uint8"
    || ty == "float64"
    || ty == "bool"
    || ty == "string"
    || ty == "gopurs_runtime.Value"
    || String.stripPrefix (Pattern "[]") ty /= Nothing
    || String.stripPrefix (Pattern "*") ty /= Nothing
    || String.stripPrefix (Pattern "gopurs_runtime.") ty /= Nothing

isTypedGoExpr :: String -> GoExpr -> Boolean
isTypedGoExpr varType = case _ of
  GoIndex _ _ -> true
  GoSelector _ _ -> true
  GoCall _ _ -> true
  GoVar v -> v /= "nil" && v /= "true" && v /= "false"
  GoStructAccess _ _ -> true
  GoRecordFieldAccess _ _ -> true
  GoRecordAccess _ _ -> true
  GoRecordAccessStatic _ _ _ -> true
  GoConstructorAccess _ _ _ _ _ -> true
  GoTypeAssertion _ _ -> true
  GoBinOp op l r ->
    if varType == "bool" && (op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=" || op == "&&" || op == "||") then true
    else isTypedGoExpr varType l || isTypedGoExpr varType r
  GoPrefixOp "!" _ -> varType == "bool"
  GoPrefixOp _ e -> isTypedGoExpr varType e
  _ -> false

hasUnsupportedControl :: Array GoExpr -> Boolean
hasUnsupportedControl = Array.any check
  where
  check = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoIIFE _ _ _ -> true
    GoLetRec _ _ -> true
    GoBranch _ _ -> true
    GoRaw { text } ->
      let t = String.trim text
      in String.contains (Pattern "goto ") t
        || String.contains (Pattern "break") t
        || String.contains (Pattern "switch ") t
        || String.stripSuffix (Pattern ":") t /= Nothing
        || String.stripSuffix (Pattern ": ;") t /= Nothing
    other -> anyGoExprChild check other

-- Unwrap balanced `{ ... }` brace groups when their inner statements declare
-- no variables that collide with any variable declared elsewhere in the loop
-- or with function parameters.
unwrapSafeBraces :: Set String -> Array GoExpr -> Maybe (Array GoExpr)
unwrapSafeBraces paramNames raw = do
  let ss = flattenBlocks raw
  groups <- splitGroups 0 [] ss
  let
    allDecls = Array.concatMap collectLocalDecls (Array.concat groups)
    uniqueDecls = Set.fromFoldable allDecls
    collidesParam = Array.any (\v -> Set.member v paramNames) allDecls
  if Array.length allDecls == Set.size uniqueDecls && not collidesParam then
    Just (Array.concat groups)
  else Nothing
  where
  isOpen = case _ of
    GoRaw { text } -> String.trim text == "{"
    _ -> false
  isClose = case _ of
    GoRaw { text } -> String.trim text == "}"
    _ -> false
  splitGroups i acc ss
    | i >= Array.length ss = Just acc
    | otherwise = case Array.index ss i of
        Nothing -> Just acc
        Just s
          | isOpen s -> do
              { inner, nextIdx } <- readBrace (i + 1) 1 [] ss
              splitGroups nextIdx (Array.snoc acc inner) ss
          | isClose s -> Nothing
          | otherwise -> splitGroups (i + 1) (Array.snoc acc [ s ]) ss
  readBrace i depth inner ss
    | i >= Array.length ss = Nothing
    | otherwise = case Array.index ss i of
        Nothing -> Nothing
        Just s
          | isOpen s -> readBrace (i + 1) (depth + 1) (Array.snoc inner s) ss
          | isClose s ->
              if depth == 1 then Just { inner, nextIdx: i + 1 }
              else readBrace (i + 1) (depth - 1) (Array.snoc inner s) ss
          | otherwise -> readBrace (i + 1) depth (Array.snoc inner s) ss
  collectLocalDecls = case _ of
    GoAssign v _ -> [ v ]
    GoMutate lhs _ -> case String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r)) of
      Just v -> [ v ]
      Nothing -> []
    s | Just (Tuple v _) <- parseVarDeclOnly s -> [ v ]
    _ -> []

anyRawMentions :: String -> Array GoExpr -> Boolean
anyRawMentions v = Array.any check
  where
  check = case _ of
    GoRaw { text } -> containsIdent v text
    other -> anyGoExprChild check other

varWritten :: String -> Array GoExpr -> Boolean
varWritten v = Array.any check
  where
  check = case _ of
    GoAssign lhs e -> lhs == v || check e
    GoMutate lhs e -> lhs == v || check e
    GoRaw { text } -> containsIdent v text
    other -> anyGoExprChild check other

varReadInExpr :: String -> GoExpr -> Boolean
varReadInExpr v = check
  where
  check = case _ of
    GoVar x -> x == v
    GoRaw { text } -> containsIdent v text
    other -> anyGoExprChild check other

renameVars :: Map String String -> GoExpr -> GoExpr
renameVars m = if Map.isEmpty m then identity else go
  where
  go = case _ of
    GoVar v -> GoVar (fromMaybe v (Map.lookup v m))
    other -> mapGoExprChildren go other

isContinueLbl :: String -> GoExpr -> Boolean
isContinueLbl lbl = case _ of
  GoContinue l -> l == lbl
  GoRaw { text } -> String.trim text == ("continue " <> lbl)
  _ -> false

hasAnyContinue :: String -> Array GoExpr -> Boolean
hasAnyContinue lbl = Array.any check
  where
  check = case _ of
    GoContinue l -> l == lbl
    GoRaw { text } -> containsIdent lbl text
    GoBlock ss -> Array.any check ss
    GoIfElse _ y n -> Array.any check y || Array.any check n
    _ -> false

-- Check that every mutation of `lp` in `stmts` is inside a trailing update group
-- immediately preceding `continue lbl` (and classify whether every update is a
-- self-copy `lp = v`).
analyzeLoopVarUses
  :: String
  -> String
  -> String
  -> Array GoExpr
  -> Maybe { allSelfCopy :: Boolean, updateCount :: Int }
analyzeLoopVarUses lbl v lp stmts =
  if anyRawMentions v stmts || anyRawMentions lp stmts then Nothing
  else if varWritten v stmts then Nothing
  else scanSeq stmts { allSelfCopy: true, updateCount: 0 }
  where
  isLoopMut = case _ of
    GoMutate lhs _ -> String.stripSuffix (Pattern "_loop") lhs /= Nothing
    _ -> false

  scanSeq ss st =
    let
      n = Array.length ss
      hasTrailingCont = case Array.last ss of
        Just s -> isContinueLbl lbl s
        Nothing -> false
      -- Split trailing loop-var mutations right before `continue lbl`
      isTailMutAt idx = case Array.index ss idx of
        Just s -> isLoopMut s || isDiscard s
        Nothing -> false
      splitTail idx
        | idx > 0 && isTailMutAt (idx - 1) = splitTail (idx - 1)
        | otherwise = idx
      tailStart = if hasTrailingCont then splitTail (n - 1) else n
      prefix = Array.take tailStart ss
      tailMuts = if hasTrailingCont then Array.slice tailStart (n - 1) ss else []
    in do
      st1 <- foldl (\m s -> m >>= scanNonTail s) (Just st) prefix
      foldl (\m s -> m >>= scanTailMut s) (Just st1) tailMuts

  scanNonTail s st = case s of
    GoMutate lhs _ | lhs == lp -> Nothing
    GoIfElse c y n ->
      if varReadInExpr lp c then Nothing
      else do
        st1 <- scanSeq y st
        scanSeq n st1
    GoBlock inner -> scanSeq inner st
    other ->
      if varReadInExpr lp other then Nothing else Just st

  scanTailMut s st = case s of
    GoMutate lhs rhs | lhs == lp ->
      if varReadInExpr lp rhs then Nothing
      else Just
        { allSelfCopy: st.allSelfCopy && rhs == GoVar v
        , updateCount: st.updateCount + 1
        }
    GoMutate _ rhs ->
      if varReadInExpr lp rhs then Nothing else Just st
    _ -> Just st

dropSelfCopyMuts :: Set String -> Array GoExpr -> Array GoExpr
dropSelfCopyMuts invLoops = goSeq
  where
  goSeq = Array.concatMap case _ of
    GoMutate lhs _ | Set.member lhs invLoops -> []
    GoIfElse c y n -> [ GoIfElse c (goSeq y) (goSeq n) ]
    GoBlock inner -> [ GoBlock (goSeq inner) ]
    other -> [ other ]

-- Eliminate trivial `tmp := src` aliases of non-mutated variables.
elimTrivialAliases :: Array GoExpr -> Array GoExpr
elimTrivialAliases = go 0 []
  where
  go i acc ss
    | i >= Array.length ss = acc
    | otherwise = case Array.index ss i of
        Nothing -> acc
        Just stmt -> case stmt of
          GoAssign tmp (GoVar src)
            | tmp /= src && isSimpleIdent tmp && isSimpleIdent src ->
                let rest = Array.drop (i + 1) ss
                in if not (varWritten tmp rest) && not (varWritten src rest) && not (anyRawMentions tmp rest) then
                    -- `GoAssign` synthesizes `_ = tmp` in Printer when `tmp` is unused, so there
                    -- may be no explicit discard statement in `rest`. If `src` has no remaining
                    -- read in `rest1`, emit `_ = src` so Go does not fail with "declared and not used".
                    let
                      rest1 = map (renameVars (Map.singleton tmp src)) rest
                      acc1 =
                        if Array.any (varReadInExpr src) rest1 then acc
                        else Array.snoc acc (GoMutate "_" (GoVar src))
                    in go 0 acc1 rest1
                  else
                    go (i + 1) (Array.snoc acc stmt) ss
          GoIfElse c y n ->
            go (i + 1) (Array.snoc acc (GoIfElse c (elimTrivialAliases y) (elimTrivialAliases n))) ss
          other ->
            go (i + 1) (Array.snoc acc other) ss

isNumericGoType :: String -> Boolean
isNumericGoType ty = ty == "int64" || ty == "int32" || ty == "int" || ty == "float64"

isNumericLiteral :: GoExpr -> Boolean
isNumericLiteral = case _ of
  GoInt _ -> true
  GoPrefixOp "-" (GoInt _) -> true
  _ -> false

-- Merge adjacent `var tmp T` followed by `tmp = init` into `tmp := init`
-- when `T` is concrete and `init` is typed (or wrap integer literals in `T(...)`).
mergeVarDeclInit :: Array GoExpr -> Array GoExpr
mergeVarDeclInit ss = go 0 []
  where
  n = Array.length ss
  go i acc
    | i >= n = acc
    | otherwise = case Array.index ss i, Array.index ss (i + 1) of
        Just s0, Just (GoMutate lhs rhs)
          | Just (Tuple v ty) <- parseVarDeclOnly s0
          , lhs == v
          , isConcreteGoType ty
          , not (varReadInExpr v rhs) ->
              if isTypedGoExpr ty rhs then
                go (i + 2) (Array.snoc acc (GoAssign v rhs))
              else if isNumericGoType ty && isNumericLiteral rhs then
                go (i + 2) (Array.snoc acc (GoAssign v (GoCall (GoVar ty) [ rhs ])))
              else
                go (i + 1) (Array.snoc acc s0)
        Just (GoIfElse c y n'), _ ->
          go (i + 1) (Array.snoc acc (GoIfElse c (mergeVarDeclInit y) (mergeVarDeclInit n')))
        Just s0, _ ->
          go (i + 1) (Array.snoc acc s0)
        Nothing, _ -> acc

-- Strip `_ = x` discards when `x` is already referenced in the remaining statements.
stripRedundantDiscards :: Array GoExpr -> Array GoExpr
stripRedundantDiscards ss = go 0 []
  where
  n = Array.length ss
  go i acc
    | i >= n = acc
    | otherwise = case Array.index ss i of
        Nothing -> acc
        Just s -> case s of
          GoMutate "_" (GoVar x) | isSimpleIdent x ->
            let rest = Array.drop (i + 1) ss
            in if Array.any (varReadInExpr x) rest then go (i + 1) acc
               else go (i + 1) (Array.snoc acc s)
          GoIfElse c y n' ->
            go (i + 1) (Array.snoc acc (GoIfElse c (stripRedundantDiscards y) (stripRedundantDiscards n')))
          other ->
            go (i + 1) (Array.snoc acc other)

invertCond :: GoExpr -> GoExpr
invertCond = case _ of
  GoBinOp "==" l r -> GoBinOp "!=" l r
  GoBinOp "!=" l r -> GoBinOp "==" l r
  GoBinOp "<" l r -> GoBinOp ">=" l r
  GoBinOp "<=" l r -> GoBinOp ">" l r
  GoBinOp ">" l r -> GoBinOp "<=" l r
  GoBinOp ">=" l r -> GoBinOp "<" l r
  GoPrefixOp "!" e -> e
  other -> GoPrefixOp "!" other

-- Invert trailing `if cond { updates...; continue lbl }; return ret` into
-- `if !cond { return ret }; updates...` when `updates` declare no new locals.
invertTrailingContinue :: String -> Array GoExpr -> Array GoExpr
invertTrailingContinue lbl ss =
  let n = Array.length ss
  in if n < 2 then ss
     else case Array.index ss (n - 2), Array.index ss (n - 1) of
       Just (GoIfElse cond yes []), Just ret@(GoReturn _)
         | Just lastY <- Array.last yes
         , isContinueLbl lbl lastY ->
             let updates = Array.take (Array.length yes - 1) yes
             in if Array.all isSafeHoistStmt updates then
                  Array.take (n - 2) ss <> [ GoIfElse (invertCond cond) [ ret ] [] ] <> updates
                else ss
       _, _ -> ss
  where
  isSafeHoistStmt = case _ of
    GoMutate lhs _ -> String.stripPrefix (Pattern "var ") (String.trim lhs) == Nothing
    _ -> false

lowerIntAddSub :: GoExpr -> GoExpr
lowerIntAddSub = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] ->
      GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "+" (go a) (go b) ] ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ a, b ] ->
      GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "-" (go a) (go b) ] ]
    other -> mapGoExprChildren go other

tryClean :: forall a. Array (Tuple String a) -> GoExpr -> Maybe GoExpr
tryClean params rawBody = do
  let paramSet = Set.fromFoldable (map fst params)
  let normBody = TailReturnPass.optimizeWithParams paramSet rawBody
  Tuple lbl loopBody <- case normBody of
    GoFor l ss | l /= "" -> Just (Tuple l ss)
    GoBlock [ GoFor l ss ] | l /= "" -> Just (Tuple l ss)
    _ -> Nothing
  if hasUnsupportedControl loopBody then Nothing else pure unit
  unwrapped <- unwrapSafeBraces paramSet loopBody
  if Array.length unwrapped > 36 then Nothing else pure unit
  -- Strip optional `if false { continue lbl }`
  let
    afterFalse = case Array.index unwrapped 0 of
      Just (GoRaw { text }) | String.trim text == ("if false { continue " <> lbl <> " }") -> Array.drop 1 unwrapped
      _ -> unwrapped
  -- Collect leading header copies `var v T = v_loop` + `_ = v`
  let
    collectHdr i pairs
      | i >= Array.length afterFalse = { idx: i, pairs }
      | otherwise = case Array.index afterFalse i of
          Just s | isDiscard s -> collectHdr (i + 1) pairs
          Just s | Just pair <- parseHeaderCopy s -> collectHdr (i + 1) (Array.snoc pairs pair)
          _ -> { idx: i, pairs }
    hdr = collectHdr 0 []
  if Array.null hdr.pairs then Nothing else pure unit
  let
    body0 = Array.drop hdr.idx afterFalse
    analyzed = map (\(Tuple v lp) -> { v, lp, info: analyzeLoopVarUses lbl v lp body0 }) hdr.pairs
    invPairs = Array.filter (\a -> case a.info of
      Just r -> r.allSelfCopy
      Nothing -> false) analyzed
    nonInv = Array.filter (\a -> case a.info of
      Just r -> not r.allSelfCopy
      Nothing -> true) analyzed
    -- Only eliminate the updating var's header copy when there is at most 1 non-invariant loop var
    -- (guarantees zero parallel-assignment conflict across multiple loop vars).
    singleUpd = case nonInv of
      [ u ] | Just _ <- u.info -> [ u ]
      _ -> []
    eliminated = invPairs <> singleUpd
  if Array.null eliminated then Nothing else pure unit
  let
    invLoopSet = Set.fromFoldable (map _.lp invPairs)
    renameMap = Map.fromFoldable (map (\a -> Tuple a.v a.lp) eliminated)
    keptHdrStmts = Array.concatMap
      (\(Tuple v lp) ->
        if Map.member v renameMap then []
        else
          Array.filter (\s -> case parseHeaderCopy s of
            Just (Tuple v' lp') -> v' == v && lp' == lp
            Nothing -> false) (Array.take hdr.idx afterFalse))
      hdr.pairs
    body1 = map (renameVars renameMap) (dropSelfCopyMuts invLoopSet body0)
    body2 = stripRedundantDiscards (elimTrivialAliases (mergeVarDeclInit body1))
    body3 = invertTrailingContinue lbl body2
    -- Only emit unlabeled `for` and lower IntAdd/IntSub if compact enough to aid Go inlining
    stillHasCont = hasAnyContinue lbl body3
    finalLbl = if stillHasCont then lbl else ""
    body4 =
      if Array.length (keptHdrStmts <> body3) <= 20 then map lowerIntAddSub (keptHdrStmts <> body3)
      else keptHdrStmts <> body3
  Just (GoFor finalLbl body4)

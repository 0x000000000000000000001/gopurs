module Gopurs.Opt.Calls.TailReturnPass
  ( optimize
  , optimizeWithParams
  , optimizeExpr
  , optimizeSelfTailDecls
  , flattenLoopIIFEsDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (all, any, foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String (Pattern(..))
import Data.String.CodeUnits as SCU
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, exprMentionsIdent, flattenBlocks, foldGoExprChildren, mapGoExprChildren)

-- | Eliminate redundant tail-position result temporaries (`var __tN T` /
-- | `var __loop_res_N T` followed by `return __tN`) in Go function bodies,
-- | rewriting tail assignments (`__tN = expr; goto end_branch_N` or trailing
-- | branch `__tN = expr`) directly into `return expr`.
-- |
-- | This avoids stack-allocating and zeroing large value-typed structs (e.g.
-- | 48-byte `Either Int (Tuple Int Value)`), eliminates cascading struct copies
-- | across nested branches, removes unused `goto`/`end_branch_N:` labels, and
-- | shrinks Go inline cost across all functions.
-- |
-- | Also flattens top-level zero-arg loop/closure IIFEs when provably safe
-- | (no early return, no defer, no outer goto, no variable/label collision),
-- | avoiding Go's cloned-closure inlining bug where inlining an outer IIFE
-- | leaves calls inside an inner loop IIFE completely uninlined.
optimize :: GoExpr -> GoExpr
optimize = optimizeWithParams Set.empty

optimizeWithParams :: Set String -> GoExpr -> GoExpr
optimizeWithParams paramNames = case _ of
  GoBlock stmts -> GoBlock (optimizeTopStmts paramNames stmts)
  GoReturn expr -> case optimizeTopStmts paramNames [ GoReturn expr ] of
    [ single ] -> single
    many -> GoBlock many
  GoFor lbl stmts -> GoFor lbl (optimizeStmts false stmts)
  other -> optimizeExpr other

optimizeTopStmts :: Set String -> Array GoExpr -> Array GoExpr
optimizeTopStmts paramNames rawStmts =
  let
    firstPass = optimizeStmts true rawStmts
    flattened = flattenLoopIIFEsLoop 4 paramNames firstPass
  in
    if flattened == firstPass then firstPass
    else optimizeStmts true flattened

optimizeExpr :: GoExpr -> GoExpr
optimizeExpr = case _ of
  GoFuncBlock params stmts ret ->
    GoFuncBlock params (optimizeStmts true stmts) ret
  GoFuncLit params stmts retExpr ret ->
    let
      combined = flattenBlocks stmts <> [ GoReturn retExpr ]
      opt = optimizeStmts true combined
    in
      case Array.unsnoc opt of
        Just { init, last: GoReturn e } -> GoFuncLit params init e ret
        _ -> GoFuncBlock params opt ret
  GoFor lbl stmts -> GoFor lbl (flattenLoopIIFEsLoop 4 Set.empty (optimizeStmts false stmts))
  GoForRange hdr stmts -> GoForRange hdr (flattenLoopIIFEsLoop 4 Set.empty (optimizeStmts false stmts))
  GoIfElse c y n -> GoIfElse (optimizeExpr c) (optimizeStmts false y) (optimizeStmts false n)
  other -> mapGoExprChildren optimizeExpr other

optimizeStmts :: Boolean -> Array GoExpr -> Array GoExpr
optimizeStmts atFuncEnd rawStmts =
  let
    flat = flattenBlocks rawStmts
    eliminated = eliminateLoop 16 atFuncEnd flat
    lastIdx = Array.length eliminated - 1
  in
    Array.mapWithIndex
      (\idx stmt ->
        let
          isLast = idx == lastIdx
        in
          case stmt of
            GoIfElse cond yes no ->
              let
                armAtEnd = atFuncEnd && isLast && not (Array.null no)
              in
                GoIfElse (optimizeExpr cond) (optimizeStmts armAtEnd yes) (optimizeStmts armAtEnd no)
            GoFor lbl body ->
              GoFor lbl (flattenLoopIIFEsLoop 4 Set.empty (optimizeStmts false body))
            GoForRange hdr body ->
              GoForRange hdr (flattenLoopIIFEsLoop 4 Set.empty (optimizeStmts false body))
            other ->
              optimizeExpr other
      )
      eliminated

eliminateLoop :: Int -> Boolean -> Array GoExpr -> Array GoExpr
eliminateLoop fuel atFuncEnd stmts
  | fuel <= 0 = stmts
  | otherwise =
      case tryEliminateOne atFuncEnd stmts of
        Just nextStmts -> eliminateLoop (fuel - 1) atFuncEnd (flattenBlocks nextStmts)
        Nothing -> stmts

tryEliminateOne :: Boolean -> Array GoExpr -> Maybe (Array GoExpr)
tryEliminateOne atFuncEnd stmts = findCandidate 0
  where
  len = Array.length stmts
  findCandidate idx
    | idx >= len = Nothing
    | otherwise = case Array.index stmts idx of
        Just (GoReturn (GoVar tmp)) ->
          case parseTailTemp tmp of
            Just tempInfo ->
              case tryEliminateAt atFuncEnd stmts idx tmp tempInfo of
                Just res -> Just res
                Nothing -> findCandidate (idx + 1)
            Nothing -> findCandidate (idx + 1)
        _ -> findCandidate (idx + 1)

type TailTempInfo =
  { labelName :: String
  , labelDecl :: String
  , labelColon :: String
  }

parseTailTemp :: String -> Maybe TailTempInfo
parseTailTemp name =
  case String.stripPrefix (Pattern "__t") name of
    Just digits | isAllDigits digits ->
      Just { labelName: "end_branch_" <> digits, labelDecl: "end_branch_" <> digits <> ":", labelColon: ":" }
    _ ->
      case String.stripPrefix (Pattern "__loop_res_") name of
        Just digits | isAllDigits digits ->
          Just { labelName: "__loop_done_" <> digits, labelDecl: "__loop_done_" <> digits <> ": ;", labelColon: ": ;" }
        _ -> Nothing

matchSuffixedLabel :: String -> String -> String -> Maybe String
matchSuffixedLabel baseName colonSuffix text
  | text == baseName <> colonSuffix = Just baseName
  | otherwise =
      case String.stripPrefix (Pattern (baseName <> "_f")) text >>= String.stripSuffix (Pattern colonSuffix) of
        Just tag | not (String.null tag) && all (\c -> (c >= '0' && c <= '9') || c == '_' || c == 'f') (SCU.toCharArray tag) ->
          Just (baseName <> "_f" <> tag)
        _ -> case String.stripPrefix (Pattern (baseName <> "__")) text >>= String.stripSuffix (Pattern colonSuffix) of
          Just tag | not (String.null tag) && all (\c -> (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') (SCU.toCharArray tag) ->
            Just (baseName <> "__" <> tag)
          _ -> Nothing

isAllDigits :: String -> Boolean
isAllDigits s =
  not (String.null s)
    && all (\c -> c >= '0' && c <= '9') (SCU.toCharArray s)

tryEliminateAt :: Boolean -> Array GoExpr -> Int -> String -> TailTempInfo -> Maybe (Array GoExpr)
tryEliminateAt atFuncEnd stmts retIdx tmp tempInfo = do
  declIdx <- findMatchingDecl stmts (retIdx - 1) tmp 0
  let
    mbLabel =
      if retIdx - 1 <= declIdx then Nothing
      else case Array.index stmts (retIdx - 1) of
        Just (GoRaw { text }) -> matchSuffixedLabel tempInfo.labelName tempInfo.labelColon text
        _ -> Nothing
    hasLabel = case mbLabel of
      Just _ -> true
      Nothing -> false
    bodyEnd = if hasLabel then retIdx - 2 else retIdx - 1
    rawInner = Array.slice (declIdx + 1) (bodyEnd + 1) stmts
    inner = case Array.uncons rawInner of
      Just { head: GoRaw { text }, tail } | text == ("_ = " <> tmp) -> tail
      _ -> rawInner
  if Array.null inner then Nothing
  else if not (notReadOrCapturedInStmts tmp inner) then Nothing
  else do
    rewritten <- rewriteTailSeq true tmp mbLabel inner
    let
      noDanglingGoto = case mbLabel of
        Nothing -> true
        Just lbl -> not (any (mentionsGoto lbl) rewritten)
      isAtFuncEnd = atFuncEnd && retIdx == Array.length stmts - 1
      exitOk =
        if isAtFuncEnd then isGoTerminating rewritten
        else everyPathExits rewritten
    if noDanglingGoto && exitOk then
      Just (Array.slice 0 declIdx stmts <> rewritten <> Array.slice (retIdx + 1) (Array.length stmts) stmts)
    else
      Nothing

findMatchingDecl :: Array GoExpr -> Int -> String -> Int -> Maybe Int
findMatchingDecl stmts idx tmp braceDepth
  | idx < 0 = Nothing
  | otherwise = case Array.index stmts idx of
      Nothing -> Nothing
      Just stmt -> case stmt of
        GoRaw { text } ->
          let
            delta = rawBraceDelta text
            nextDepth = braceDepth - delta
          in
            if braceDepth == 0 && isVarDeclOf tmp text then Just idx
            else if nextDepth < 0 then Nothing
            else if braceDepth == 0 && (String.indexOf (Pattern "case ") text == Just 0 || text == "default:") then Nothing
            else findMatchingDecl stmts (idx - 1) tmp nextDepth
        _ ->
          findMatchingDecl stmts (idx - 1) tmp braceDepth

isVarDeclOf :: String -> String -> Boolean
isVarDeclOf tmp text = case String.stripPrefix (Pattern ("var " <> tmp <> " ")) text of
  Just rest -> not (String.contains (Pattern "=") rest) && isSingleTypeExpr rest
  Nothing -> false

-- | Accept single-line types (`int64`, `*Foo`) and multi-line Go anonymous
-- | record struct types (`struct{\n\tP_a int64\n}`), while rejecting multi-statement
-- | raw fragments containing `\n` or `;` at brace depth 0.
isSingleTypeExpr :: String -> Boolean
isSingleTypeExpr rest = go 0 0
  where
  len = SCU.length rest
  go i depth
    | i >= len = depth == 0
    | otherwise = case SCU.charAt i rest of
        Just '{' -> go (i + 1) (depth + 1)
        Just '}' -> if depth == 0 then false else go (i + 1) (depth - 1)
        Just '\n' -> if depth == 0 then false else go (i + 1) depth
        Just ';' -> if depth == 0 then false else go (i + 1) depth
        _ -> go (i + 1) depth

rawBraceDelta :: String -> Int
rawBraceDelta text = go 0 0
  where
  len = SCU.length text
  go i acc
    | i >= len = acc
    | otherwise = case SCU.charAt i text of
        Just '{' -> go (i + 1) (acc + 1)
        Just '}' -> go (i + 1) (acc - 1)
        _ -> go (i + 1) acc

-- Safety invariant 1: `tmp` is never read anywhere and never referenced inside
-- any nested function literal; it may only appear as the LHS of `GoMutate tmp rhs`.
notReadOrCapturedInStmts :: String -> Array GoExpr -> Boolean
notReadOrCapturedInStmts tmp = all (notReadInStmt tmp)

notReadInStmt :: String -> GoExpr -> Boolean
notReadInStmt tmp = case _ of
  GoMutate target rhs ->
    not (exprMentionsIdent tmp rhs) && (target == tmp || not (containsIdent tmp target))
  GoBlock stmts -> notReadOrCapturedInStmts tmp stmts
  GoIfElse cond yes no ->
    not (exprMentionsIdent tmp cond)
      && notReadOrCapturedInStmts tmp yes
      && notReadOrCapturedInStmts tmp no
  GoFor _ body -> notReadOrCapturedInStmts tmp body
  GoForRange hdr body -> not (containsIdent tmp hdr) && notReadOrCapturedInStmts tmp body
  other -> not (exprMentionsIdent tmp other)

-- Rewrite every `GoMutate tmp rhs` (optionally followed by `goto label`) into
-- `GoReturn rhs`, failing with Nothing if any mutation to `tmp` is not in a
-- direct tail/goto position to the return statement.
rewriteTailSeq :: Boolean -> String -> Maybe String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteTailSeq isTailPos tmp mbLabel arr = go 0 []
  where
  len = Array.length arr
  isGotoLabel expr = case mbLabel, expr of
    Just lbl, GoRaw { text } -> text == ("goto " <> lbl)
    _, _ -> false
  isOnlyClosingBracesAfter i =
    let
      check j
        | j >= len = true
        | otherwise = case Array.index arr j of
            Just (GoRaw { text }) | isClosingBraceOnly text -> check (j + 1)
            _ -> false
    in
      check (i + 1)
  isClosingBraceOnly t =
    t == "}" || t == "} }"
  go i acc
    | i >= len = Just acc
    | otherwise = case Array.index arr i of
        Nothing -> Just acc
        Just stmt -> case stmt of
          GoMutate target rhs | target == tmp ->
            if i + 1 < len && maybeFalse isGotoLabel (Array.index arr (i + 1)) then
              go (i + 2) (Array.snoc acc (GoReturn rhs))
            else if isTailPos && isOnlyClosingBracesAfter i then
              go (i + 1) (Array.snoc acc (GoReturn rhs))
            else
              Nothing
          GoIfElse cond yes no -> do
            let armTail = isTailPos && isOnlyClosingBracesAfter i
            yes' <- rewriteTailSeq armTail tmp mbLabel (flattenBlocks yes)
            no' <- rewriteTailSeq armTail tmp mbLabel (flattenBlocks no)
            go (i + 1) (Array.snoc acc (GoIfElse cond yes' no'))
          GoFor lbl body -> do
            -- Inside a loop, only `tmp = rhs; goto doneLabel` exits to the return!
            body' <- rewriteTailSeq false tmp mbLabel (flattenBlocks body)
            go (i + 1) (Array.snoc acc (GoFor lbl body'))
          GoForRange hdr body -> do
            body' <- rewriteTailSeq false tmp mbLabel (flattenBlocks body)
            go (i + 1) (Array.snoc acc (GoForRange hdr body'))
          GoBlock sub -> do
            sub' <- rewriteTailSeq (isTailPos && isOnlyClosingBracesAfter i) tmp mbLabel (flattenBlocks sub)
            go (i + 1) (acc <> sub')
          other ->
            go (i + 1) (Array.snoc acc other)
  maybeFalse f = case _ of
    Just x -> f x
    Nothing -> false

mentionsGoto :: String -> GoExpr -> Boolean
mentionsGoto lbl = go
  where
  target = "goto " <> lbl
  go = case _ of
    GoRaw { text } -> String.contains (Pattern target) text
    GoBlock stmts -> any go stmts
    GoIfElse _ y n -> any go y || any go n
    GoFor _ body -> any go body
    GoForRange _ body -> any go body
    _ -> false

-- Conservative check matching Go's terminating-statement rules (required when
-- replacing a function's final `return __tN`).
isGoTerminating :: Array GoExpr -> Boolean
isGoTerminating stmts = checkLast (stripTrailingBareBlocks (flattenBlocks stmts))
  where
  checkLast arr = case Array.last arr of
    Nothing -> false
    Just stmt -> case stmt of
      GoReturn _ -> true
      GoBlock sub -> isGoTerminating sub
      GoIfElse _ yes no -> not (Array.null no) && isGoTerminating yes && isGoTerminating no
      GoFor _ body -> not (hasBreakInLoop body)
      GoRaw { text } -> String.indexOf (Pattern "panic(") text == Just 0
      _ -> false

-- Conservative check for non-function-end positions (e.g. inside a loop body
-- or nested branch): every control path exits via return/continue/panic/loop
-- so execution never falls through past the eliminated `return __tN`.
everyPathExits :: Array GoExpr -> Boolean
everyPathExits stmts = checkLast (stripTrailingBareBlocks (flattenBlocks stmts))
  where
  checkLast arr = case Array.last arr of
    Nothing -> false
    Just stmt -> case stmt of
      GoReturn _ -> true
      GoContinue _ -> true
      GoBlock sub -> everyPathExits sub
      GoIfElse _ yes no -> not (Array.null no) && everyPathExits yes && everyPathExits no
      GoFor _ body -> not (hasBreakInLoop body)
      GoRaw { text } ->
        String.indexOf (Pattern "panic(") text == Just 0
          || String.indexOf (Pattern "goto ") text == Just 0
      _ -> false

-- Strip a trailing `}` only when its matching opener in `arr` is a bare `{`
-- block (never an `if ... {`, `switch ... {`, or `for ... {`).
stripTrailingBareBlocks :: Array GoExpr -> Array GoExpr
stripTrailingBareBlocks arr = case Array.unsnoc arr of
  Just { init, last: GoRaw { text: "}" } } | matchingOpenIsBareBrace init ->
    stripTrailingBareBlocks init
  _ -> arr
  where
  matchingOpenIsBareBrace stmts = scan (Array.length stmts - 1) 1
    where
    scan idx depth
      | idx < 0 = false
      | otherwise = case Array.index stmts idx of
          Just (GoRaw { text }) ->
            let
              delta = rawBraceDelta text
              nextDepth = depth - delta
            in
              if nextDepth == 0 then text == "{"
              else if nextDepth < 0 then false
              else scan (idx - 1) nextDepth
          _ -> scan (idx - 1) depth

hasBreakInLoop :: Array GoExpr -> Boolean
hasBreakInLoop = any go
  where
  go = case _ of
    GoRaw { text } -> containsIdent "break" text
    GoBlock sub -> any go sub
    GoIfElse _ y n -> any go y || any go n
    GoFor _ sub -> any go sub
    GoForRange _ sub -> any go sub
    _ -> false

-- ============================================================================
-- Safe top-level loop/closure IIFE flattening
-- ============================================================================

flattenLoopIIFEsLoop :: Int -> Set String -> Array GoExpr -> Array GoExpr
flattenLoopIIFEsLoop fuel paramNames stmts
  | fuel <= 0 = stmts
  | otherwise = case flattenOneLoopIIFE paramNames (flattenBlocks stmts) of
      Just nextStmts -> flattenLoopIIFEsLoop (fuel - 1) paramNames (flattenBlocks nextStmts)
      Nothing -> stmts

flattenOneLoopIIFE :: Set String -> Array GoExpr -> Maybe (Array GoExpr)
flattenOneLoopIIFE paramNames stmts = scan 0
  where
  len = Array.length stmts
  scan idx
    | idx >= len = Nothing
    | otherwise = case Array.index stmts idx of
        Nothing -> Nothing
        Just stmt ->
          case tryFlattenStmt paramNames stmts idx stmt of
            Just replacement ->
              Just (Array.slice 0 idx stmts <> replacement <> Array.slice (idx + 1) len stmts)
            Nothing ->
              scan (idx + 1)

tryFlattenStmt :: Set String -> Array GoExpr -> Int -> GoExpr -> Maybe (Array GoExpr)
tryFlattenStmt paramNames stmts idx = case _ of
  -- Pattern 1: direct `return func() T { ... }()`
  GoReturn (GoCall fn []) -> do
    { iStmts, mbRet } <- extractZeroArgIIFE fn
    let flatStmts = flattenBlocks iStmts
    if containsLoopOrClosure flatStmts && canFlattenInto paramNames stmts idx Set.empty flatStmts then
      Just (flatStmts <> case mbRet of
        Just r -> [ GoReturn r ]
        Nothing -> [])
    else
      Nothing

  -- Pattern 2: `return pureFn(pureArgs..., func() T { ...; return r }(), pureArgs...)`
  GoReturn (GoCall outerFn args) | isPureCallee outerFn ->
    flattenSingleReturnIIFEArg paramNames stmts idx Set.empty outerFn args (\newCall -> GoReturn newCall)

  -- Pattern 3: `lhs := func() T { ...; return r }()`
  GoAssign lhs (GoCall fn []) | lhs /= "_" -> do
    { iStmts, ret } <- extractSingleReturnIIFE fn
    let flatStmts = flattenBlocks iStmts
    if (containsLoopOrClosure flatStmts || isSimpleStraightLine flatStmts)
      && not (any (exprMentionsIdent lhs) flatStmts)
      && canFlattenInto paramNames stmts idx (Set.singleton lhs) flatStmts then
      Just (flatStmts <> [ GoAssign lhs ret ])
    else
      Nothing

  -- Pattern 4: `lhs = func() T { ...; return r }()` (straight-line pure IIFE)
  GoMutate lhs (GoCall fn []) | lhs /= "_" -> do
    { iStmts, ret } <- extractSingleReturnIIFE fn
    let flatStmts = flattenBlocks iStmts
    let lhsIdents = extractIdentsFromText lhs
    if isSimpleStraightLine flatStmts
      && not (any (\s -> any (\id -> exprMentionsIdent id s) (Array.fromFoldable lhsIdents)) flatStmts)
      && canFlattenInto paramNames stmts idx lhsIdents flatStmts then
      Just (flatStmts <> [ GoMutate lhs ret ])
    else
      Nothing

  -- Pattern 5: `lhs = pureFn(pureArgs..., func() T { ...; return r }(), pureArgs...)`
  GoMutate lhs (GoCall outerFn args) | lhs /= "_" && isPureCallee outerFn ->
    let lhsIdents = extractIdentsFromText lhs
    in flattenSingleReturnIIFEArg paramNames stmts idx lhsIdents outerFn args (\newCall -> GoMutate lhs newCall)

  -- Pattern 6: `lhs := pureFn(pureArgs..., func() T { ...; return r }(), pureArgs...)`
  GoAssign lhs (GoCall outerFn args) | lhs /= "_" && isPureCallee outerFn ->
    flattenSingleReturnIIFEArg paramNames stmts idx (Set.singleton lhs) outerFn args (\newCall -> GoAssign lhs newCall)

  _ -> Nothing

flattenSingleReturnIIFEArg
  :: Set String -> Array GoExpr -> Int -> Set String -> GoExpr -> Array GoExpr -> (GoExpr -> GoExpr) -> Maybe (Array GoExpr)
flattenSingleReturnIIFEArg paramNames stmts idx extraLhs outerFn args mkStmt = findArg 0
  where
  argLen = Array.length args
  findArg k
    | k >= argLen = Nothing
    | otherwise = case Array.index args k of
        Just (GoCall fn [])
          | Just { iStmts, ret } <- extractSingleReturnIIFE fn
          , otherArgs <- Array.slice 0 k args <> Array.slice (k + 1) argLen args
          , all isPureSimpleArg otherArgs ->
              let
                flatStmts = flattenBlocks iStmts
                extraOuter = Set.union extraLhs (Set.union (collectAllIdents outerFn) (collectAllIdentsStmts otherArgs))
              in
                if (containsLoopOrClosure flatStmts || isSimpleStraightLine flatStmts)
                  && canFlattenInto paramNames stmts idx extraOuter flatStmts then
                  let
                    newArgs = fromMaybe args (Array.updateAt k ret args)
                  in
                    Just (flatStmts <> [ mkStmt (GoCall outerFn newArgs) ])
                else
                  findArg (k + 1)
        _ ->
          findArg (k + 1)

isSimpleStraightLine :: Array GoExpr -> Boolean
isSimpleStraightLine ss =
  not (Array.null ss) && Array.length ss <= 12 && all isSafeFlat ss
  where
  isSafeFlat = case _ of
    GoAssign _ _ -> true
    GoMutate "_" _ -> true
    GoRaw { text } -> String.indexOf (Pattern "_ = ") (String.trim text) == Just 0
    _ -> false

extractZeroArgIIFE :: GoExpr -> Maybe { iStmts :: Array GoExpr, mbRet :: Maybe GoExpr }
extractZeroArgIIFE = case _ of
  GoFuncLit [] body ret _ -> Just { iStmts: body, mbRet: Just ret }
  GoFuncBlock [] body _ -> Just { iStmts: body, mbRet: Nothing }
  _ -> Nothing

extractSingleReturnIIFE :: GoExpr -> Maybe { iStmts :: Array GoExpr, ret :: GoExpr }
extractSingleReturnIIFE = case _ of
  GoFuncLit [] body ret _ | not (any containsReturnOutsideClosures body) ->
    Just { iStmts: body, ret }
  GoFuncBlock [] body _ ->
    case Array.unsnoc (flattenBlocks body) of
      Just { init, last: GoReturn ret } | not (any containsReturnOutsideClosures init) ->
        Just { iStmts: init, ret }
      _ -> Nothing
  _ -> Nothing

canFlattenInto :: Set String -> Array GoExpr -> Int -> Set String -> Array GoExpr -> Boolean
canFlattenInto paramNames stmts idx extraOuter iStmts =
  let
    siblings = Array.slice 0 idx stmts <> Array.slice (idx + 1) (Array.length stmts) stmts
    innerDecls = collectDeclaredVarsStmts iStmts
    outerIdents = Set.union paramNames (Set.union extraOuter (collectAllIdentsStmts siblings))
    innerLabels = collectLabelsStmts iStmts
    outerLabels = collectLabelsStmts siblings
  in
    balancedBraces iStmts
      && not (any hasDefer iStmts)
      && not (any hasAnyGoto siblings)
      && Set.isEmpty (Set.intersection innerDecls outerIdents)
      && Set.isEmpty (Set.intersection innerLabels outerLabels)

isPureCallee :: GoExpr -> Boolean
isPureCallee = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoSelector (GoVar _) _ -> true
  _ -> false

isPureSimpleArg :: GoExpr -> Boolean
isPureSimpleArg = case _ of
  GoInt _ -> true
  GoString _ -> true
  GoVar _ -> true
  GoRef _ -> true
  GoSelector base _ -> isPureSimpleArg base
  GoCall (GoVar fn) [ inner ]
    | fn == "int64" || fn == "int32" || fn == "uint64" || fn == "uint32" || fn == "float64" || fn == "bool" || fn == "string" ->
        isPureSimpleArg inner
  _ -> false

containsLoopOrClosure :: Array GoExpr -> Boolean
containsLoopOrClosure = any go
  where
  go = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoFuncBlock _ _ _ -> true
    GoRaw { text } -> containsIdent "for" text || containsIdent "func" text
    other -> anyGoExprChild go other

containsReturnOutsideClosures :: GoExpr -> Boolean
containsReturnOutsideClosures = go
  where
  go = case _ of
    GoReturn _ -> true
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoRaw { text } -> containsIdent "return" text
    other -> anyGoExprChild go other

hasDefer :: GoExpr -> Boolean
hasDefer = go
  where
  go = case _ of
    GoRaw { text } -> containsIdent "defer" text
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoBlock s -> any go s
    GoIfElse c y n -> go c || any go y || any go n
    GoFor _ s -> any go s
    GoForRange _ s -> any go s
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall f args -> go f || any go args
    _ -> false

hasAnyGoto :: GoExpr -> Boolean
hasAnyGoto = go
  where
  go = case _ of
    GoRaw { text } -> containsIdent "goto" text
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoBlock s -> any go s
    GoIfElse c y n -> go c || any go y || any go n
    GoFor _ s -> any go s
    GoForRange _ s -> any go s
    _ -> false

balancedBraces :: Array GoExpr -> Boolean
balancedBraces stmts =
  let
    step acc stmt =
      if acc < 0 then acc
      else case stmt of
        GoRaw { text } -> acc + rawBraceDelta text
        _ -> acc
  in
    foldl step 0 stmts == 0

collectDeclaredVarsStmts :: Array GoExpr -> Set String
collectDeclaredVarsStmts = foldl (\s e -> Set.union s (collectDeclaredVars e)) Set.empty

collectDeclaredVars :: GoExpr -> Set String
collectDeclaredVars = go
  where
  addIdent n s = if n == "_" || String.null n then s else Set.insert n s
  go = case _ of
    GoAssign n e -> addIdent n (go e)
    GoForRange hdr body ->
      Set.union (extractHeaderDecls hdr) (collectDeclaredVarsStmts body)
    GoFor _ body -> collectDeclaredVarsStmts body
    GoBlock s -> collectDeclaredVarsStmts s
    GoIfElse _ y n -> Set.union (collectDeclaredVarsStmts y) (collectDeclaredVarsStmts n)
    GoRaw { text } -> extractRawDecls text
    GoFuncLit _ _ _ _ -> Set.empty
    GoFuncBlock _ _ _ -> Set.empty
    _ -> Set.empty

extractHeaderDecls :: String -> Set String
extractHeaderDecls hdr = case String.indexOf (Pattern ":=") hdr of
  Nothing -> Set.empty
  Just idx -> extractIdentsFromText (SCU.take idx hdr)

extractRawDecls :: String -> Set String
extractRawDecls text =
  foldl
    (\acc rawLine ->
      let
        line = String.trim rawLine
        fromVar = case String.stripPrefix (Pattern "var ") line of
          Just rest -> case Array.head (Array.fromFoldable (extractIdentsFromText (SCU.takeWhile (\c -> c /= ' ' && c /= '\t') rest))) of
            Just ident -> Set.singleton ident
            Nothing -> Set.empty
          Nothing -> Set.empty
        fromShort = case String.indexOf (Pattern ":=") line of
          Just idx -> extractIdentsFromText (SCU.take idx line)
          Nothing -> Set.empty
      in
        Set.union acc (Set.union fromVar fromShort)
    )
    Set.empty
    (String.split (Pattern "\n") text)

collectAllIdentsStmts :: Array GoExpr -> Set String
collectAllIdentsStmts = foldl (\s e -> Set.union s (collectAllIdents e)) Set.empty

collectAllIdents :: GoExpr -> Set String
collectAllIdents = go
  where
  addIdent n s = if n == "_" || String.null n then s else Set.insert n s
  unions = foldl (\s e -> Set.union s (go e)) Set.empty
  go = case _ of
    GoVar v -> addIdent v Set.empty
    GoRef (LocalReference v) -> addIdent v Set.empty
    GoRaw { text } -> extractIdentsFromText text
    GoAssign n e -> addIdent n (go e)
    GoMutate n e -> Set.union (extractIdentsFromText n) (go e)
    GoIIFE n a b -> addIdent n (Set.union (go a) (go b))
    GoLetRec bs b -> Set.union (foldl (\s (Tuple n e) -> addIdent n (Set.union s (go e))) Set.empty bs) (go b)
    GoForRange hdr s -> Set.union (extractIdentsFromText hdr) (unions s)
    GoFuncBlock params s _ ->
      Set.union (Set.fromFoldable (map (\(Tuple n _) -> n) params)) (unions s)
    GoFuncLit params s ret _ ->
      Set.union (Set.fromFoldable (map (\(Tuple n _) -> n) params)) (Set.union (unions s) (go ret))
    other -> foldGoExprChildren (\s e -> Set.union s (go e)) Set.empty other

collectLabelsStmts :: Array GoExpr -> Set String
collectLabelsStmts = foldl (\s e -> Set.union s (collectLabels e)) Set.empty

collectLabels :: GoExpr -> Set String
collectLabels = go
  where
  go = case _ of
    GoFor lbl s ->
      let rest = collectLabelsStmts s
      in if String.null lbl then rest else Set.insert lbl rest
    GoForRange _ s -> collectLabelsStmts s
    GoBlock s -> collectLabelsStmts s
    GoIfElse _ y n -> Set.union (collectLabelsStmts y) (collectLabelsStmts n)
    GoRaw { text } -> extractRawLabels text
    GoFuncLit _ _ _ _ -> Set.empty
    GoFuncBlock _ _ _ -> Set.empty
    _ -> Set.empty

extractRawLabels :: String -> Set String
extractRawLabels text =
  foldl
    (\acc rawLine ->
      let
        line = String.trim rawLine
        stripped = case String.stripSuffix (Pattern ": ;") line of
          Just p -> Just p
          Nothing -> String.stripSuffix (Pattern ":") line
      in
        case stripped of
          Just lbl | isSingleIdent lbl && lbl /= "default" -> Set.insert lbl acc
          _ -> acc
    )
    Set.empty
    (String.split (Pattern "\n") text)

isSingleIdent :: String -> Boolean
isSingleIdent s =
  not (String.null s)
    && all isIdentChar (SCU.toCharArray s)
  where
  isIdentChar c =
    (c >= 'a' && c <= 'z')
      || (c >= 'A' && c <= 'Z')
      || (c >= '0' && c <= '9')
      || c == '_'

extractIdentsFromText :: String -> Set String
extractIdentsFromText text = go 0 (-1) Set.empty
  where
  len = SCU.length text
  isIdentStart c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
  isIdentCont c = isIdentStart c || (c >= '0' && c <= '9')
  flush start end acc
    | start < 0 || end <= start = acc
    | otherwise =
        let tok = SCU.slice start end text
        in if tok == "_" then acc else Set.insert tok acc
  go i start acc
    | i >= len = flush start len acc
    | otherwise = case SCU.charAt i text of
        Just c
          | start < 0 && isIdentStart c -> go (i + 1) i acc
          | start >= 0 && isIdentCont c -> go (i + 1) start acc
          | start >= 0 -> go (i + 1) (-1) (flush start i acc)
          | otherwise -> go (i + 1) (-1) acc
        Nothing -> flush start i acc

-- ============================================================================
-- Self-Tail-Call -> Labeled GoFor Loop Lowering
-- ============================================================================

-- | Flatten straight-line and loop IIFEs inside loop bodies before downstream
-- | loop passes (`STArrayLoops`, `SliceBce`, `Int32Loops`) so bounds-check
-- | elimination and int32 narrowing see direct indexing and arithmetic.
flattenLoopIIFEsDecls :: Array GoDecl -> Array GoDecl
flattenLoopIIFEsDecls = map case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (Array.mapMaybe (\(Tuple p _) -> if p == "_" then Nothing else Just p) fn.params)
      go = case _ of
        GoFor lbl ss -> GoFor lbl (flattenLoopIIFEsLoop 4 paramNames (map go ss))
        GoForRange hdr ss -> GoForRange hdr (flattenLoopIIFEsLoop 4 paramNames (map go ss))
        GoFuncLit ps ss ret ty -> GoFuncLit ps ss ret ty
        GoFuncBlock ps ss ty -> GoFuncBlock ps ss ty
        other -> mapGoExprChildren go other
    in
      GoFunctionDecl (fn { body = go fn.body })
  other -> other

-- | Lower direct self-tail calls (`return Fn(args...)`) in any module function
-- | into a labeled `for` loop with fresh `_loop` parameter carriers and
-- | per-iteration local bindings (`p := p_loop`). Preserves closure-capture
-- | isolation, mixed tail/non-tail self-recursion, and unlocks downstream loop
-- | passes (`LinearLoopRecordState`, `OwnedListLoops`, `SliceBce`, etc.).
optimizeSelfTailDecls :: Array GoDecl -> Array GoDecl
optimizeSelfTailDecls = map optimizeSelfTailDecl

optimizeSelfTailDecl :: GoDecl -> GoDecl
optimizeSelfTailDecl = case _ of
  GoFunctionDecl fn
    | not (Array.null fn.params)
    , mentionsSelfCall fn.name fn.body ->
        let
          paramNames = Set.fromFoldable (Array.mapMaybe (\(Tuple p _) -> if p == "_" then Nothing else Just p) fn.params)
          optBody = optimizeWithParams paramNames fn.body
          arity = Array.length fn.params
        in
          if hasDefer optBody || not (hasDirectTailSelfCall fn.name arity optBody) then
            GoFunctionDecl fn
          else
            let
              usedLabels = collectLabels optBody
              loopLbl = pickFreshName usedLabels "__self_tco_" 0
              usedIdents = Set.union paramNames (collectAllIdents optBody)
              loopParamRes = foldl
                (\acc (Tuple pName pTy) ->
                  if pName == "_" || String.null pName then
                    { used: acc.used
                    , newParams: Array.snoc acc.newParams (Tuple "_" pTy)
                    , loopNames: Array.snoc acc.loopNames "_"
                    , iterBinds: acc.iterBinds
                    }
                  else
                    let
                      cand = pName <> "_loop"
                      pLoop = if Set.member cand acc.used then pickFreshName acc.used (pName <> "_tco_") 0 else cand
                    in
                      { used: Set.insert pLoop acc.used
                      , newParams: Array.snoc acc.newParams (Tuple pLoop pTy)
                      , loopNames: Array.snoc acc.loopNames pLoop
                      , iterBinds: acc.iterBinds <> [ GoAssign pName (GoVar pLoop), GoMutate "_" (GoVar pName) ]
                      }
                )
                { used: usedIdents, newParams: [], loopNames: [], iterBinds: [] }
                fn.params
              rewrittenBody = rewriteTailSelfCalls fn.name arity loopLbl loopParamRes.loopNames optBody
              bodyStmts = case rewrittenBody of
                GoBlock ss -> ss
                other -> [ other ]
              loopBody =
                loopParamRes.iterBinds
                  <> bodyStmts
            in
              GoFunctionDecl (fn { params = loopParamRes.newParams, body = GoFor loopLbl loopBody })
  other -> other

pickFreshName :: Set String -> String -> Int -> String
pickFreshName used prefix idx =
  let cand = prefix <> show idx
  in if Set.member cand used then pickFreshName used prefix (idx + 1) else cand

mentionsSelfCall :: GoSymbol -> GoExpr -> Boolean
mentionsSelfCall selfSym = go
  where
  go = case _ of
    GoCall (GoRef (SymbolReference sym)) _ | sym == selfSym -> true
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    other -> anyGoExprChild go other

hasDirectTailSelfCall :: GoSymbol -> Int -> GoExpr -> Boolean
hasDirectTailSelfCall selfSym arity = go
  where
  go = case _ of
    GoReturn (GoCall (GoRef (SymbolReference sym)) args)
      | sym == selfSym && Array.length args == arity -> true
    GoBlock ss -> any go ss
    GoIfElse _ y n -> any go y || any go n
    GoFor _ ss -> any go ss
    GoForRange _ ss -> any go ss
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    _ -> false

rewriteTailSelfCalls :: GoSymbol -> Int -> String -> Array String -> GoExpr -> GoExpr
rewriteTailSelfCalls selfSym arity loopLbl loopNames = go
  where
  go = case _ of
    GoReturn (GoCall (GoRef (SymbolReference sym)) args)
      | sym == selfSym && Array.length args == arity ->
          GoBlock (Array.zipWith (\pLoop arg -> GoMutate pLoop arg) loopNames args <> [ GoContinue loopLbl ])
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    other -> other

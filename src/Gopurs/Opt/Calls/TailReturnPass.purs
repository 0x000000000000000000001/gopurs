module Gopurs.Opt.Calls.TailReturnPass
  ( optimize
  , optimizeWithParams
  , optimizeExpr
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
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..))
import Gopurs.Ast.GoSymbol (GoReference(..))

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
  GoCall fn args -> GoCall (optimizeExpr fn) (map optimizeExpr args)
  GoTypeApply fn tys -> GoTypeApply (optimizeExpr fn) tys
  GoSelector e f -> GoSelector (optimizeExpr e) f
  GoBlock stmts -> GoBlock (map optimizeExpr stmts)
  GoReturn e -> GoReturn (optimizeExpr e)
  GoAssign n e -> GoAssign n (optimizeExpr e)
  GoMutate n e -> GoMutate n (optimizeExpr e)
  GoRecordDict ty fields -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (optimizeExpr v)) fields)
  GoRecordUpdateDict e fields -> GoRecordUpdateDict (optimizeExpr e) (map (\(Tuple k v) -> Tuple k (optimizeExpr v)) fields)
  GoRecordUpdateStatic e n u f ->
    GoRecordUpdateStatic (optimizeExpr e) n
      (map (\(Tuple i v) -> Tuple i (optimizeExpr v)) u)
      (map (\(Tuple k v) -> Tuple k (optimizeExpr v)) f)
  GoRecordUpdateNative ty e fields -> GoRecordUpdateNative ty (optimizeExpr e) (map (\(Tuple k v) -> Tuple k (optimizeExpr v)) fields)
  GoIIFE n a b -> GoIIFE n (optimizeExpr a) (optimizeExpr b)
  GoLetRec binds b -> GoLetRec (map (\(Tuple k v) -> Tuple k (optimizeExpr v)) binds) (optimizeExpr b)
  GoRecordAccess e f -> GoRecordAccess (optimizeExpr e) f
  GoStructAccess e f -> GoStructAccess (optimizeExpr e) f
  GoRecordFieldAccess e f -> GoRecordFieldAccess (optimizeExpr e) f
  GoRecordAccessStatic e i j -> GoRecordAccessStatic (optimizeExpr e) i j
  GoConstructor s sym tys args -> GoConstructor s sym tys (map optimizeExpr args)
  GoConstructorDict s args -> GoConstructorDict s (map optimizeExpr args)
  GoConstructorAccess e sym tys i b -> GoConstructorAccess (optimizeExpr e) sym tys i b
  GoBranch arms def -> GoBranch (map (\(Tuple c b) -> Tuple (optimizeExpr c) (optimizeExpr b)) arms) (optimizeExpr def)
  GoBinOp op a b -> GoBinOp op (optimizeExpr a) (optimizeExpr b)
  GoPrefixOp op a -> GoPrefixOp op (optimizeExpr a)
  GoTypeAssertion e ty -> GoTypeAssertion (optimizeExpr e) ty
  GoIndex a b -> GoIndex (optimizeExpr a) (optimizeExpr b)
  GoBoxStructPointer s e -> GoBoxStructPointer s (optimizeExpr e)
  GoBoxIntArray e -> GoBoxIntArray (optimizeExpr e)
  GoUnboxIntArray e -> GoUnboxIntArray (optimizeExpr e)
  GoFreshFilterArray e -> GoFreshFilterArray (optimizeExpr e)
  GoFor lbl stmts -> GoFor lbl (optimizeStmts false stmts)
  GoForRange hdr stmts -> GoForRange hdr (optimizeStmts false stmts)
  GoIfElse c y n -> GoIfElse (optimizeExpr c) (optimizeStmts false y) (optimizeStmts false n)
  GoStructValue s tys args -> GoStructValue s tys (map optimizeExpr args)
  other -> other

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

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
              GoFor lbl (optimizeStmts false body)
            GoForRange hdr body ->
              GoForRange hdr (optimizeStmts false body)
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
    not (mentionsIdentInExpr tmp rhs) && (target == tmp || not (containsIdent tmp target))
  GoBlock stmts -> notReadOrCapturedInStmts tmp stmts
  GoIfElse cond yes no ->
    not (mentionsIdentInExpr tmp cond)
      && notReadOrCapturedInStmts tmp yes
      && notReadOrCapturedInStmts tmp no
  GoFor _ body -> notReadOrCapturedInStmts tmp body
  GoForRange hdr body -> not (containsIdent tmp hdr) && notReadOrCapturedInStmts tmp body
  other -> not (mentionsIdentInExpr tmp other)

mentionsIdentInExpr :: String -> GoExpr -> Boolean
mentionsIdentInExpr tmp = go
  where
  go = case _ of
    GoVar v -> v == tmp
    GoRef (LocalReference v) -> v == tmp
    GoRef _ -> false
    GoString _ -> false
    GoInt _ -> false
    GoRaw { text } -> containsIdent tmp text
    GoContinue _ -> false
    GoCall fn args -> go fn || any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoBlock stmts -> any go stmts
    GoReturn e -> go e
    GoAssign n e -> n == tmp || go e
    GoMutate n e -> n == tmp || containsIdent tmp n || go e
    GoRecordDict _ fields -> any (go <<< snd) fields
    GoRecordUpdateDict e fields -> go e || any (go <<< snd) fields
    GoRecordUpdateStatic e _ u f -> go e || any (go <<< snd) u || any (go <<< snd) f
    GoRecordUpdateNative _ e fields -> go e || any (go <<< snd) fields
    GoIIFE n a b -> n == tmp || go a || go b
    GoLetRec binds b -> any (\(Tuple n e) -> n == tmp || go e) binds || go b
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoConstructor _ _ _ args -> any go args
    GoConstructorDict _ args -> any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBranch arms def -> any (\(Tuple c b) -> go c || go b) arms || go def
    GoBinOp _ a b -> go a || go b
    GoPrefixOp _ a -> go a
    GoTypeAssertion e _ -> go e
    GoIndex a b -> go a || go b
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoFor _ stmts -> any go stmts
    GoForRange hdr stmts -> containsIdent tmp hdr || any go stmts
    GoIfElse c y n -> go c || any go y || any go n
    GoFuncBlock _ stmts _ -> any go stmts
    GoFuncLit _ stmts ret _ -> any go stmts || go ret
    GoStructValue _ _ args -> any go args

containsIdent :: String -> String -> Boolean
containsIdent ident text = search 0
  where
  idLen = SCU.length ident
  txtLen = SCU.length text
  isIdentChar c =
    (c >= 'a' && c <= 'z')
      || (c >= 'A' && c <= 'Z')
      || (c >= '0' && c <= '9')
      || c == '_'
  search pos
    | pos + idLen > txtLen = false
    | otherwise = case SCU.indexOf' (Pattern ident) pos text of
        Nothing -> false
        Just idx ->
          let
            prevOk = idx == 0 || case SCU.charAt (idx - 1) text of
              Just c -> not (isIdentChar c)
              Nothing -> true
            nextPos = idx + idLen
            nextOk = nextPos >= txtLen || case SCU.charAt nextPos text of
              Just c -> not (isIdentChar c)
              Nothing -> true
          in
            if prevOk && nextOk then true
            else search (idx + 1)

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
flattenOneLoopIIFE paramNames stmts = scan 0 0
  where
  len = Array.length stmts
  scan idx braceDepth
    | idx >= len = Nothing
    | otherwise = case Array.index stmts idx of
        Nothing -> Nothing
        Just stmt ->
          let
            nextDepth = case stmt of
              GoRaw { text } -> braceDepth + rawBraceDelta text
              _ -> braceDepth
          in
            if braceDepth == 0 then
              case tryFlattenStmt paramNames stmts idx stmt of
                Just replacement ->
                  Just (Array.slice 0 idx stmts <> replacement <> Array.slice (idx + 1) len stmts)
                Nothing ->
                  scan (idx + 1) nextDepth
            else
              scan (idx + 1) nextDepth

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
    findSingleReturnIIFEArg 0 args
    where
    argLen = Array.length args
    findSingleReturnIIFEArg k arr
      | k >= argLen = Nothing
      | otherwise = case Array.index arr k of
          Just (GoCall fn [])
            | Just { iStmts, ret } <- extractSingleReturnIIFE fn
            , otherArgs <- Array.slice 0 k arr <> Array.slice (k + 1) argLen arr
            , all isPureSimpleArg otherArgs ->
                let
                  flatStmts = flattenBlocks iStmts
                  extraOuter = Set.union (collectAllIdents outerFn) (collectAllIdentsStmts otherArgs)
                in
                  if containsLoopOrClosure flatStmts && canFlattenInto paramNames stmts idx extraOuter flatStmts then
                    let
                      newArgs = fromMaybe arr (Array.updateAt k ret arr)
                    in
                      Just (flatStmts <> [ GoReturn (GoCall outerFn newArgs) ])
                  else
                    findSingleReturnIIFEArg (k + 1) arr
          _ ->
            findSingleReturnIIFEArg (k + 1) arr

  -- Pattern 3: `lhs := func() T { ...; return r }()`
  GoAssign lhs (GoCall fn []) | lhs /= "_" -> do
    { iStmts, ret } <- extractSingleReturnIIFE fn
    let flatStmts = flattenBlocks iStmts
    if containsLoopOrClosure flatStmts
      && not (any (mentionsIdentInExpr lhs) flatStmts)
      && canFlattenInto paramNames stmts idx (Set.singleton lhs) flatStmts then
      Just (flatStmts <> [ GoAssign lhs ret ])
    else
      Nothing

  _ -> Nothing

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
    GoBlock s -> any go s
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall f args -> go f || any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoIfElse c y n -> go c || any go y || any go n
    GoBinOp _ a b -> go a || go b
    GoPrefixOp _ a -> go a
    GoIndex a b -> go a || go b
    GoTypeAssertion e _ -> go e
    GoIIFE _ a b -> go a || go b
    GoLetRec bs b -> any (go <<< snd) bs || go b
    GoBranch bs d -> any (\(Tuple c v) -> go c || go v) bs || go d
    GoRecordDict _ fs -> any (go <<< snd) fs
    GoRecordUpdateDict e fs -> go e || any (go <<< snd) fs
    GoRecordUpdateNative _ e fs -> go e || any (go <<< snd) fs
    GoRecordUpdateStatic e _ u f -> go e || any (go <<< snd) u || any (go <<< snd) f
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoConstructor _ _ _ args -> any go args
    GoConstructorDict _ args -> any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> any go args
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoRaw { text } -> containsIdent "for" text || containsIdent "func" text
    _ -> false

containsReturnOutsideClosures :: GoExpr -> Boolean
containsReturnOutsideClosures = go
  where
  go = case _ of
    GoReturn _ -> true
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    GoRaw { text } -> containsIdent "return" text
    GoBlock s -> any go s
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall f args -> go f || any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoIfElse c y n -> go c || any go y || any go n
    GoFor _ s -> any go s
    GoForRange _ s -> any go s
    GoBinOp _ a b -> go a || go b
    GoPrefixOp _ a -> go a
    GoIndex a b -> go a || go b
    GoTypeAssertion e _ -> go e
    GoIIFE _ a b -> go a || go b
    GoLetRec bs b -> any (go <<< snd) bs || go b
    GoBranch bs d -> any (\(Tuple c v) -> go c || go v) bs || go d
    GoRecordDict _ fs -> any (go <<< snd) fs
    GoRecordUpdateDict e fs -> go e || any (go <<< snd) fs
    GoRecordUpdateNative _ e fs -> go e || any (go <<< snd) fs
    GoRecordUpdateStatic e _ u f -> go e || any (go <<< snd) u || any (go <<< snd) f
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoConstructor _ _ _ args -> any go args
    GoConstructorDict _ args -> any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> any go args
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    _ -> false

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
    GoCall f args -> Set.union (go f) (unions args)
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoBlock s -> unions s
    GoReturn e -> go e
    GoAssign n e -> addIdent n (go e)
    GoMutate n e -> Set.union (extractIdentsFromText n) (go e)
    GoRecordDict _ fs -> unions (map snd fs)
    GoRecordUpdateDict e fs -> Set.union (go e) (unions (map snd fs))
    GoRecordUpdateStatic e _ u f -> Set.union (go e) (Set.union (unions (map snd u)) (unions (map snd f)))
    GoRecordUpdateNative _ e fs -> Set.union (go e) (unions (map snd fs))
    GoIIFE n a b -> addIdent n (Set.union (go a) (go b))
    GoLetRec bs b -> Set.union (foldl (\s (Tuple n e) -> addIdent n (Set.union s (go e))) Set.empty bs) (go b)
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoConstructor _ _ _ args -> unions args
    GoConstructorDict _ args -> unions args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBranch bs d -> Set.union (foldl (\s (Tuple c v) -> Set.union s (Set.union (go c) (go v))) Set.empty bs) (go d)
    GoBinOp _ a b -> Set.union (go a) (go b)
    GoPrefixOp _ a -> go a
    GoTypeAssertion e _ -> go e
    GoIndex a b -> Set.union (go a) (go b)
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoFor _ s -> unions s
    GoForRange hdr s -> Set.union (extractIdentsFromText hdr) (unions s)
    GoIfElse c y n -> Set.union (go c) (Set.union (unions y) (unions n))
    GoFuncBlock params s _ ->
      Set.union (Set.fromFoldable (map (\(Tuple n _) -> n) params)) (unions s)
    GoFuncLit params s ret _ ->
      Set.union (Set.fromFoldable (map (\(Tuple n _) -> n) params)) (Set.union (unions s) (go ret))
    GoStructValue _ _ args -> unions args
    _ -> Set.empty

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

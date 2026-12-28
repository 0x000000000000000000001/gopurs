module Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion.DominatedChars
  ( SimpleStringPred
  , collectSimpleStringPredicates
  , simplifyAsciiTrue
  , versionAsciiExpr
  ) where

import Prelude
import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.OwnedListLoops.Common (exprMentions, suffixAllLocalLabels)

type SimpleStringPred = { param :: String, expr :: GoExpr }

type PureAsciiAssign =
  { iVar :: String
  , sVar :: String
  , cVar :: String
  , okVar :: String
  }

type AsciiInitLoc =
  { assignIdx :: Int
  , declIdx :: Int
  , info :: PureAsciiAssign
  }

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
        let cleaned = foldl
              (\acc v ->
                String.replaceAll (Pattern ("&& " <> v <> " && ")) (Replacement "&& ")
                  (String.replaceAll (Pattern ("&& " <> v <> " {")) (Replacement "{") acc))
              text
              orderedVars
        in String.replaceAll (Pattern "&& true && ") (Replacement "&& ") cleaned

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
    -- Collapse `StringTakeCU` / `StringDropCU` / `StringSliceCU` ASCII IIFEs into inlineable runtime helpers.
    GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ nExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceTakeASCII") [ goExpr nExpr, goExpr sExpr ]
    GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ nExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceDropASCII") [ goExpr nExpr, goExpr sExpr ]
    GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ]) ] TypeString) [ aExpr, bExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceRangeASCII") [ goExpr aExpr, goExpr bExpr, goExpr sExpr ]
    GoIfElse (GoVar v) yes _ | Set.member v asciiVars -> GoBlock (goStmts yes)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoBlock inner -> GoBlock (goStmts inner)
    GoFor lbl inner -> GoFor lbl (goStmts inner)
    GoForRange hdr inner -> GoForRange hdr (goStmts inner)
    GoFuncBlock ps inner rt -> GoFuncBlock ps (goStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (goStmts inner) (goExpr ret) rt
    GoRaw rec -> GoRaw (rec { text = simplifyGuardedCharAt rec.text })
    other -> mapGoExprChildren goExpr other

-- | Inside proven-ASCII blocks where `v := struct{V0 string; V1 bool}{c, ok}`
-- | comes from a 1-byte ASCII slice (`if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`),
-- | any use of `v.V0` dominated by `v.V1 == true` is guaranteed to have `len(v.V0) == 1`
-- | and `v.V0[0] < 0x80`. Lower `CharCode(v.V0)` -> `int64(v.V0[0])` and 6-branch
-- | string-ordered range checks (`c >= 'a' && c <= 'z'`) -> `(v.V0[0] >= byte(a)) && (v.V0[0] <= byte(z))`.
optimizeDominatedAsciiChars :: Map String SimpleStringPred -> GoExpr -> GoExpr
optimizeDominatedAsciiChars predMap =
  simplifyAsciiByteBounds <<< rewriteDominatedExpr predMap Set.empty Set.empty

parseUnboxedAsciiByteVar :: String -> Maybe String
parseUnboxedAsciiByteVar text = do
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
  r5 <- String.stripPrefix (Pattern (sVar <> "[" <> iVar <> "]; ")) r4
  _ <- String.stripSuffix (Pattern " = true }") r5
  if isSimpleIdent cVar then Just cVar else Nothing

parseByteDeclVar :: String -> Maybe String
parseByteDeclVar text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  v <- String.stripSuffix (Pattern " byte") rest
  if isSimpleIdent v then Just v else Nothing

intLitVal :: GoExpr -> Maybe Int
intLitVal = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  _ -> Nothing

isRawBool :: Boolean -> GoExpr -> Boolean
isRawBool b = case _ of
  GoRaw { text, imports } | Array.null imports ->
    String.trim text == (if b then "true" else "false")
  _ -> false

mutatesVarInStmts :: String -> Array GoExpr -> Boolean
mutatesVarInStmts target = Array.any check
  where
  check = case _ of
    GoMutate k e -> k == target || check e
    GoAssign k e -> k == target || check e
    GoPrefixOp "&" (GoVar v) -> v == target
    GoRaw { text } ->
      String.contains (Pattern target) text
        && (String.contains (Pattern " = ") text || String.contains (Pattern ":=") text || String.contains (Pattern "&") text)
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any check ss
    other -> anyGoExprChild check other

isTerminatingStmt :: GoExpr -> Boolean
isTerminatingStmt = case _ of
  GoReturn _ -> true
  GoContinue _ -> true
  GoBlock ss -> endsWithTerminator ss
  GoIfElse _ yes no -> endsWithTerminator yes && endsWithTerminator no
  _ -> false

endsWithTerminator :: Array GoExpr -> Boolean
endsWithTerminator ss = case Array.last ss of
  Just lastStmt -> isTerminatingStmt lastStmt
  Nothing -> false

parseLocalFuncDeclName :: GoExpr -> Maybe String
parseLocalFuncDeclName = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    idx <- String.indexOf (Pattern " func(") rest
    let name = String.take idx rest
    if isSimpleIdent name then Just name else Nothing
  _ -> Nothing

isDiscardOf :: String -> GoExpr -> Boolean
isDiscardOf name = case _ of
  GoMutate "_" (GoVar v) -> v == name
  GoRaw { text, imports } | Array.null imports ->
    String.trim text == ("_ = " <> name)
  _ -> false

isLocalFuncDefOf :: String -> GoExpr -> Boolean
isLocalFuncDefOf name = case _ of
  GoMutate k (GoFuncBlock _ _ _) -> k == name
  GoAssign k (GoFuncBlock _ _ _) -> k == name
  _ -> false

parseLocalVarDeclName :: GoExpr -> Maybe String
parseLocalVarDeclName = case _ of
  GoRaw { text, imports } | Array.null imports ->
    let t = String.trim text
    in case String.stripPrefix (Pattern "var ") t of
      Just rest | not (String.contains (Pattern "=") rest) ->
        case String.indexOf (Pattern " ") rest of
          Just idx ->
            let name = String.take idx rest
            in if isSimpleIdent name then Just name else Nothing
          Nothing -> Nothing
      _ -> Nothing
  _ -> Nothing

deadStripUnusedLocalClosures :: Array GoExpr -> Array GoExpr
deadStripUnusedLocalClosures stmts =
  let
    funcCandidates = Array.mapMaybe parseLocalFuncDeclName stmts
    unusedFuncs = Set.fromFoldable $ Array.filter (\f ->
      let otherStmts = Array.filter
            (\s -> parseLocalFuncDeclName s /= Just f && not (isDiscardOf f s) && not (isLocalFuncDefOf f s))
            stmts
      in not (Array.any (exprMentions f) otherStmts)) funcCandidates
    plainVarCandidates = Array.mapMaybe (\s ->
      if parseLocalFuncDeclName s /= Nothing then Nothing
      else parseLocalVarDeclName s) stmts
    unusedVars = Set.fromFoldable $ Array.filter (\v ->
      let otherStmts = Array.filter
            (\s -> parseLocalVarDeclName s /= Just v && not (isDiscardOf v s))
            stmts
      in not (Array.any (exprMentions v) otherStmts)) plainVarCandidates
  in
    if Set.isEmpty unusedFuncs && Set.isEmpty unusedVars then stmts
    else
      let
        filtered = Array.filter
          (\s ->
            case parseLocalFuncDeclName s of
              Just f | Set.member f unusedFuncs -> false
              _ -> case parseLocalVarDeclName s of
                Just v | Set.member v unusedVars -> false
                _ ->
                  not (Array.any (\f -> isDiscardOf f s || isLocalFuncDefOf f s) (Array.fromFoldable unusedFuncs))
                  && not (Array.any (\v -> isDiscardOf v s) (Array.fromFoldable unusedVars)))
          stmts
      in deadStripUnusedLocalClosures filtered

parseStandaloneRawLabel :: GoExpr -> Maybe String
parseStandaloneRawLabel = case _ of
  GoRaw { text, imports } | Array.null imports ->
    let t = String.trim text
        mbLbl = case String.stripSuffix (Pattern ": ;") t of
          Just l -> Just (String.trim l)
          Nothing -> case String.stripSuffix (Pattern ":") t of
            Just l -> Just (String.trim l)
            Nothing -> Nothing
    in case mbLbl of
      Just l | isSimpleIdent l && l /= "default" -> Just l
      _ -> Nothing
  _ -> Nothing

collectReferencedJumpLabels :: GoExpr -> Set String
collectReferencedJumpLabels = go Set.empty
  where
  addRawText acc text =
    let
      parts = String.split (Pattern "\n") text
      step a line =
        let t = String.trim line
        in foldl (\s kw -> case String.indexOf (Pattern kw) t of
              Just idx ->
                let rest = String.trim (String.drop (idx + String.length kw) t)
                    tok = takeIdent rest
                in if tok == "" then s else Set.insert tok s
              Nothing -> s) a [ "goto ", "continue ", "break " ]
    in foldl step acc parts

  takeIdent s = goId 0 ""
    where
    chars = SCU.toCharArray s
    n = Array.length chars
    isId c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    goId i cur
      | i >= n = cur
      | otherwise = case Array.index chars i of
          Just c | isId c -> goId (i + 1) (cur <> SCU.singleton c)
          _ -> cur

  go acc = case _ of
    GoContinue lbl -> if lbl == "" then acc else Set.insert lbl acc
    GoRaw { text } -> addRawText acc text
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
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec bs body -> go (foldl (\a (Tuple _ e) -> go a e) acc bs) body
    _ -> acc

countDirectCallsAndOtherUses :: String -> Array GoExpr -> { calls :: Int, nonCalls :: Int }
countDirectCallsAndOtherUses target = foldl (go false) { calls: 0, nonCalls: 0 }
  where
  isTarget = case _ of
    GoVar v -> v == target
    GoRef (LocalReference v) -> v == target
    _ -> false

  go inLoop acc = case _ of
    GoCall fn args | isTarget fn ->
      let acc1 = if inLoop then acc { nonCalls = acc.nonCalls + 1 } else acc { calls = acc.calls + 1 }
      in foldl (go inLoop) acc1 args
    e | isTarget e -> acc { nonCalls = acc.nonCalls + 1 }
    GoRaw { text } | String.contains (Pattern target) text -> acc { nonCalls = acc.nonCalls + 1 }
    GoFor _ ss -> foldl (go true) acc ss
    GoForRange hdr ss ->
      let acc1 = if String.contains (Pattern target) hdr then acc { nonCalls = acc.nonCalls + 1 } else acc
      in foldl (go true) acc1 ss
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then acc
      else foldl (go true) acc ss
    GoFuncLit ps ss ret _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then acc
      else go true (foldl (go true) acc ss) ret
    GoAssign k e ->
      let acc1 = if k == target then acc { nonCalls = acc.nonCalls + 1 } else acc
      in go inLoop acc1 e
    GoMutate k e ->
      let acc1 = if k == target then acc { nonCalls = acc.nonCalls + 1 } else acc
      in go inLoop acc1 e
    GoBlock ss -> foldl (go inLoop) acc ss
    GoIfElse c y n -> foldl (go inLoop) (foldl (go inLoop) (go inLoop acc c) y) n
    GoReturn e -> go inLoop acc e
    GoCall fn args -> foldl (go inLoop) (go inLoop acc fn) args
    GoTypeApply fn _ -> go inLoop acc fn
    GoSelector e _ -> go inLoop acc e
    GoBinOp _ l r -> go inLoop (go inLoop acc l) r
    GoPrefixOp _ e -> go inLoop acc e
    GoIndex e i -> go inLoop (go inLoop acc e) i
    GoStructValue _ _ args -> foldl (go inLoop) acc args
    GoConstructor _ _ _ args -> foldl (go inLoop) acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go inLoop a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go inLoop a e) (go inLoop acc o) ps
    GoIIFE k b bd ->
      let a1 = go inLoop acc b
      in if k == target then a1 else go inLoop a1 bd
    _ -> acc

replaceDirectCall :: String -> GoExpr -> GoExpr -> GoExpr
replaceDirectCall target fnExpr = rw
  where
  rw = case _ of
    GoCall (GoVar v) args | v == target -> GoCall fnExpr (map rw args)
    GoCall (GoRef (LocalReference v)) args | v == target -> GoCall fnExpr (map rw args)
    other -> mapGoExprChildren rw other

inlineSingleCallLocalClosures :: Array GoExpr -> Array GoExpr
inlineSingleCallLocalClosures stmts =
  let
    tryOne f = do
      defIdx <- Array.findIndex (isLocalFuncDefOf f) stmts
      fnExpr <- case Array.index stmts defIdx of
        Just (GoMutate _ fn@(GoFuncBlock _ _ _)) -> Just fn
        Just (GoAssign _ fn@(GoFuncBlock _ _ _)) -> Just fn
        _ -> Nothing
      if exprMentions f fnExpr then Nothing else pure unit
      let beforeDef = Array.slice 0 defIdx stmts
          afterDef = Array.slice (defIdx + 1) (Array.length stmts) stmts
          nonDeclBefore = Array.filter (\s -> parseLocalFuncDeclName s /= Just f && not (isDiscardOf f s)) beforeDef
      if Array.any (exprMentions f) nonDeclBefore then Nothing else pure unit
      let counts = countDirectCallsAndOtherUses f afterDef
      if counts.calls == 1 && counts.nonCalls == 0 then
        let
          keptBefore = Array.filter (\s -> parseLocalFuncDeclName s /= Just f && not (isDiscardOf f s)) beforeDef
          rewrittenAfter = map (replaceDirectCall f fnExpr) afterDef
        in Just (keptBefore <> rewrittenAfter)
      else Nothing
    candidates = Array.mapMaybe parseLocalFuncDeclName stmts
  in case Array.findMap tryOne candidates of
    Just stmts' -> inlineSingleCallLocalClosures stmts'
    Nothing -> stmts

stripUnusedRawLabels :: GoExpr -> GoExpr
stripUnusedRawLabels root =
  let
    used = collectReferencedJumpLabels root
    rwStmts = Array.mapMaybe (\s -> case parseStandaloneRawLabel s of
      Just lbl | not (Set.member lbl used) -> Nothing
      _ -> Just (rw s))
    rw = case _ of
      GoBlock ss -> GoBlock (rwStmts ss)
      GoFor lbl ss -> GoFor lbl (rwStmts ss)
      GoForRange hdr ss -> GoForRange hdr (rwStmts ss)
      GoIfElse c y n -> GoIfElse (rw c) (rwStmts y) (rwStmts n)
      GoFuncBlock ps ss rt -> GoFuncBlock ps (rwStmts ss) rt
      GoFuncLit ps ss ret rt -> GoFuncLit ps (rwStmts ss) (rw ret) rt
      other -> mapGoExprChildren rw other
  in rw root

rawBraceDelta :: String -> Int
rawBraceDelta text = go 0 false false 0
  where
  chars = SCU.toCharArray text
  len = Array.length chars
  go i inStr esc delta
    | i >= len = delta
    | otherwise = case Array.index chars i of
        Nothing -> delta
        Just ch ->
          if inStr then
            if esc then go (i + 1) true false delta
            else if ch == '\\' then go (i + 1) true true delta
            else if ch == '"' then go (i + 1) false false delta
            else go (i + 1) true false delta
          else if ch == '"' then go (i + 1) true false delta
          else if ch == '{' then go (i + 1) false false (delta + 1)
          else if ch == '}' then go (i + 1) false false (delta - 1)
          else go (i + 1) false false delta

rawHasControlTarget :: String -> Boolean
rawHasControlTarget text =
  let t = String.trim text
  in String.indexOf (Pattern "case ") t == Just 0
    || String.indexOf (Pattern "default:") t == Just 0
    || String.stripSuffix (Pattern ":") t /= Nothing

canTruncateRemainder :: Array GoExpr -> Boolean
canTruncateRemainder rest = go 0 0
  where
  n = Array.length rest
  go i depth
    | i >= n = depth == 0
    | otherwise = case Array.index rest i of
        Nothing -> depth == 0
        Just (GoRaw { text }) ->
          if depth == 0 && rawHasControlTarget text then false
          else
            let d' = depth + rawBraceDelta text
            in if d' < 0 then false else go (i + 1) d'
        Just _ -> go (i + 1) depth

findMatchingRawClose :: Array GoExpr -> Int -> Maybe Int
findMatchingRawClose stmts openIdx = go (openIdx + 1) 1
  where
  n = Array.length stmts
  go i depth
    | i >= n = Nothing
    | otherwise = case Array.index stmts i of
        Nothing -> Nothing
        Just (GoRaw { text }) ->
          let d' = depth + rawBraceDelta text
          in if d' == 0 && String.trim text == "}" then Just i
             else if d' <= 0 then Nothing
             else go (i + 1) d'
        Just _ -> go (i + 1) depth

-- | Inside proven-ASCII blocks, a byte variable loaded from a proven-ASCII
-- | `s[i]` (`0 <= b <= 127`) has `int64(b) < 128` always true, which folds
-- | unreachable multi-byte UTF-8 branches and dead-strips closures that were
-- | only reachable from those branches.
simplifyAsciiByteBounds :: GoExpr -> GoExpr
simplifyAsciiByteBounds root =
  let simplified = goExpr Set.empty Set.empty root
  in if simplified == root then root else stripUnusedRawLabels simplified
  where
  goStmts :: Set String -> Set String -> Array GoExpr -> Array GoExpr
  goStmts bytes0 codes0 stmts = inlineSingleCallLocalClosures (deadStripUnusedLocalClosures (walk 0 bytes0 codes0 Set.empty []))
    where
    n = Array.length stmts
    walk idx bytes codes byteDecls acc
      | idx >= n = acc
      | otherwise = case Array.index stmts idx of
          Nothing -> acc
          Just stmt ->
            let
              rest = Array.slice (idx + 1) n stmts
            in case stmt of
              GoRaw { text, imports }
                | Array.null imports && String.trim text == "{"
                , Just closeIdx <- findMatchingRawClose stmts idx ->
                    let
                      inner = Array.slice (idx + 1) closeIdx stmts
                      after = Array.slice (closeIdx + 1) n stmts
                      inner' = goStmts bytes codes inner
                      acc' = acc <> [ stmt ] <> inner' <> [ rawGo "}" ]
                    in if endsWithTerminator inner' && canTruncateRemainder after then acc'
                       else walk (closeIdx + 1) bytes codes byteDecls acc'
              GoRaw { text } ->
                case parseByteDeclVar text of
                  Just b ->
                    walk (idx + 1) bytes codes (Set.insert b byteDecls) (Array.snoc acc stmt)
                  Nothing ->
                    case parseUnboxedAsciiByteVar text of
                      Just b | Set.member b byteDecls && not (mutatesVarInStmts b rest) ->
                        walk (idx + 1) (Set.insert b bytes) codes byteDecls (Array.snoc acc stmt)
                      _ ->
                        walk (idx + 1) bytes codes byteDecls (Array.snoc acc stmt)
              GoAssign c rhs@(GoCall (GoVar "int64") [ GoVar b ])
                | Set.member b bytes && not (mutatesVarInStmts c rest) ->
                    walk (idx + 1) bytes (Set.insert c codes) byteDecls (Array.snoc acc (GoAssign c (goExpr bytes codes rhs)))
              GoIfElse cond yes no ->
                let
                  cond' = goExpr bytes codes cond
                in
                  if isRawBool true cond' then
                    let yes' = goStmts bytes codes yes
                        acc' = acc <> yes'
                    in if endsWithTerminator yes' && canTruncateRemainder rest then acc'
                       else walk (idx + 1) bytes codes byteDecls acc'
                  else if isRawBool false cond' then
                    let no' = goStmts bytes codes no
                        acc' = acc <> no'
                    in if endsWithTerminator no' && canTruncateRemainder rest then acc'
                       else walk (idx + 1) bytes codes byteDecls acc'
                  else
                    let
                      yes' = goStmts bytes codes yes
                      no' = goStmts bytes codes no
                      s' = GoIfElse cond' yes' no'
                      acc' = Array.snoc acc s'
                    in if endsWithTerminator yes' && endsWithTerminator no' && canTruncateRemainder rest then acc'
                       else walk (idx + 1) bytes codes byteDecls acc'
              GoBlock inner ->
                let
                  inner' = goStmts bytes codes inner
                  s' = GoBlock inner'
                  acc' = Array.snoc acc s'
                in if endsWithTerminator inner' && canTruncateRemainder rest then acc'
                   else walk (idx + 1) bytes codes byteDecls acc'
              other ->
                let
                  s' = goExpr bytes codes other
                  acc' = Array.snoc acc s'
                in if isTerminatingStmt s' && canTruncateRemainder rest then acc'
                   else walk (idx + 1) bytes codes byteDecls acc'

  goExpr :: Set String -> Set String -> GoExpr -> GoExpr
  goExpr bytes codes expr = case expr of
    GoBinOp op l r ->
      let
        l' = goExpr bytes codes l
        r' = goExpr bytes codes r
      in case op of
        "&&" ->
          if isRawBool false l' then rawGo "false"
          else if isRawBool true l' then r'
          else GoBinOp op l' r'
        "||" ->
          if isRawBool true l' then rawGo "true"
          else if isRawBool false l' then r'
          else GoBinOp op l' r'
        "<" -> case l', intLitVal r' of
          GoVar c, Just k | Set.member c codes && k >= 128 -> rawGo "true"
          GoVar c, Just k | Set.member c codes && k <= 0 -> rawGo "false"
          _, _ -> case intLitVal l', r' of
            Just k, GoVar c | Set.member c codes && k >= 127 -> rawGo "false"
            Just k, GoVar c | Set.member c codes && k < 0 -> rawGo "true"
            _, _ -> GoBinOp op l' r'
        "<=" -> case l', intLitVal r' of
          GoVar c, Just k | Set.member c codes && k >= 127 -> rawGo "true"
          GoVar c, Just k | Set.member c codes && k < 0 -> rawGo "false"
          _, _ -> case intLitVal l', r' of
            Just k, GoVar c | Set.member c codes && k >= 128 -> rawGo "false"
            Just k, GoVar c | Set.member c codes && k <= 0 -> rawGo "true"
            _, _ -> GoBinOp op l' r'
        ">=" -> case l', intLitVal r' of
          GoVar c, Just k | Set.member c codes && k >= 128 -> rawGo "false"
          GoVar c, Just k | Set.member c codes && k <= 0 -> rawGo "true"
          _, _ -> case intLitVal l', r' of
            Just k, GoVar c | Set.member c codes && k >= 127 -> rawGo "true"
            Just k, GoVar c | Set.member c codes && k < 0 -> rawGo "false"
            _, _ -> GoBinOp op l' r'
        ">" -> case l', intLitVal r' of
          GoVar c, Just k | Set.member c codes && k >= 127 -> rawGo "false"
          GoVar c, Just k | Set.member c codes && k < 0 -> rawGo "true"
          _, _ -> case intLitVal l', r' of
            Just k, GoVar c | Set.member c codes && k >= 128 -> rawGo "true"
            Just k, GoVar c | Set.member c codes && k <= 0 -> rawGo "false"
            _, _ -> GoBinOp op l' r'
        _ -> GoBinOp op l' r'
    GoPrefixOp "!" inner ->
      let inner' = goExpr bytes codes inner
      in if isRawBool true inner' then rawGo "false"
         else if isRawBool false inner' then rawGo "true"
         else GoPrefixOp "!" inner'
    GoBlock ss -> GoBlock (goStmts bytes codes ss)
    GoFor lbl ss -> GoFor lbl (goStmts bytes codes ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts bytes codes ss)
    GoIfElse c y n ->
      let c' = goExpr bytes codes c
      in if isRawBool true c' then GoBlock (goStmts bytes codes y)
         else if isRawBool false c' then GoBlock (goStmts bytes codes n)
         else GoIfElse c' (goStmts bytes codes y) (goStmts bytes codes n)
    GoFuncBlock ps ss rt ->
      let
        shadow = Set.fromFoldable (map fst ps)
        b' = Set.difference bytes shadow
        c' = Set.difference codes shadow
      in GoFuncBlock ps (goStmts b' c' ss) rt
    GoFuncLit ps ss ret rt ->
      let
        shadow = Set.fromFoldable (map fst ps)
        b' = Set.difference bytes shadow
        c' = Set.difference codes shadow
      in GoFuncLit ps (goStmts b' c' ss) (goExpr b' c' ret) rt
    GoIIFE k b body ->
      GoIIFE k (goExpr bytes codes b) (goExpr (Set.delete k bytes) (Set.delete k codes) body)
    other -> mapGoExprChildren (goExpr bytes codes) other

-- | Track `cVar -> okVar` pairs set by pure-ASCII `if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`.
parsePureAsciiAssignFull :: String -> Maybe PureAsciiAssign
parsePureAsciiAssignFull text = do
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
  Just { iVar, sVar, cVar, okVar }

parsePureAsciiAssign :: String -> Maybe (Tuple String String)
parsePureAsciiAssign text =
  map (\r -> Tuple r.cVar r.okVar) (parsePureAsciiAssignFull text)

asciiByteOfLit :: String -> Maybe Int
asciiByteOfLit s = case SCU.toCharArray s of
  [ ch ] ->
    let code = Char.toCharCode ch
    in if code >= 0 && code < 128 then Just code else Nothing
  _ -> Nothing

stripOuterParens :: String -> String
stripOuterParens s =
  let t = String.trim s
  in case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
    Just inner -> stripOuterParens inner
    Nothing -> t

-- | Extract `(varName, field)` from `GoSelector`, `GoStructAccess`, or `GoRaw` (`v.V0` / `v.V1`).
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

matchNegatedV1 :: GoExpr -> Maybe String
matchNegatedV1 = case _ of
  GoRaw { text } -> do
    inner <- String.stripPrefix (Pattern "!") (stripOuterParens text)
    case matchFieldOfVar (rawGo inner) of
      Just (Tuple v "V1") -> Just v
      _ -> Nothing
  _ -> Nothing

-- | Collect all `v` guaranteed `v.V1 == true` when `cond` evaluates to true.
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

-- | Match `(len(x) == 0 || x[0] < byte(lo)) != true` -> `x[0] >= byte(lo)` when `x = v.V0` and `v` is confirmed.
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

-- | Match `(len(x) > 0 && (x[0] > byte(hi) || (x[0] == byte(hi) && len(x) > 1))) != true` -> `x[0] <= byte(hi)`.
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

rewriteDominatedStmts :: Map String SimpleStringPred -> Set String -> Set String -> Array GoExpr -> Array GoExpr
rewriteDominatedStmts predMap asciiMaybes confirmed rawStmts =
  let
    stmts = Array.concatMap (\s -> case s of
      GoBlock inner -> inner
      other -> [ other ]) rawStmts
    rewritten = (foldl step { pairs: Map.empty, maybes: asciiMaybes, out: [] } stmts).out
  in unboxByteMaybes rewritten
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
      st { out = Array.snoc st.out (rewriteDominatedExpr predMap st.maybes confirmed stmt) }

-- | If an ASCII charAt `v := struct{V0 string; V1 bool}{cVar, okVar}` is only
-- | ever accessed via `v.V1` and `v.V0[0]` in the remainder of this block,
-- | unbox it to `var cVar byte` + `var okVar bool` with direct `s[i]` load.
unboxByteMaybes :: Array GoExpr -> Array GoExpr
unboxByteMaybes = go []
  where
  go prefix remaining = case Array.uncons remaining of
    Nothing -> prefix
    Just { head: stmt, tail: rest } -> case stmt of
      GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cVar, GoVar okVar ])
        | Just { assignIdx, declIdx, info } <- findAsciiInit prefix cVar okVar
        , canUnboxByteMaybe v rest
        , not (mentionsVar cVar rest)
        , not (mentionsVar okVar rest) ->
            let
              newDecl = rawGo ("var " <> cVar <> " byte")
              newAssign = rawGo ("if uint64(" <> info.iVar <> ") < uint64(len(" <> info.sVar <> ")) { " <> cVar <> " = " <> info.sVar <> "[" <> info.iVar <> "]; " <> okVar <> " = true }")
              prefix1 = fromMaybe prefix (Array.updateAt declIdx newDecl prefix)
              prefix2 = fromMaybe prefix1 (Array.updateAt assignIdx newAssign prefix1)
              prefix3 = prefix2 <> [ GoMutate "_" (GoVar cVar), GoMutate "_" (GoVar okVar) ]
              rest' = map (substByteMaybe v cVar okVar) rest
            in go prefix3 rest'
      _ -> go (Array.snoc prefix stmt) rest

findAsciiInit :: Array GoExpr -> String -> String -> Maybe AsciiInitLoc
findAsciiInit prefix cVar okVar = do
  assignIdx <- Array.findLastIndex
    (\s -> case s of
      GoRaw { text } -> case parsePureAsciiAssignFull text of
        Just info -> info.cVar == cVar && info.okVar == okVar
        Nothing -> false
      _ -> false)
    prefix
  info <- case Array.index prefix assignIdx of
    Just (GoRaw { text }) -> parsePureAsciiAssignFull text
    _ -> Nothing
  let beforeAssign = Array.slice 0 assignIdx prefix
  declIdx <- Array.findLastIndex
    (\s -> case s of
      GoRaw { text } -> String.trim text == ("var " <> cVar <> " string")
      _ -> false)
    beforeAssign
  let between = Array.slice (declIdx + 1) assignIdx prefix
  if mentionsVar cVar between then Nothing
  else Just { assignIdx, declIdx, info }

canUnboxByteMaybe :: String -> Array GoExpr -> Boolean
canUnboxByteMaybe v = Array.all check
  where
  check = case _ of
    GoMutate "_" (GoVar x) | x == v -> true
    GoIndex x (GoInt 0) | matchFieldOfVar x == Just (Tuple v "V0") -> true
    e | matchFieldOfVar e == Just (Tuple v "V1") -> true
    e | matchNegatedV1 e == Just v -> true
    GoVar x -> x /= v
    GoRaw { text } -> not (String.contains (Pattern v) text)
    GoAssign k e -> k /= v && check e
    GoMutate k e -> k /= v && check e
    GoForRange hdr ss -> not (String.contains (Pattern v) hdr) && Array.all check ss
    GoFuncBlock ps ss _ -> Array.all (\(Tuple p _) -> p /= v) ps && Array.all check ss
    GoFuncLit ps ss ret _ -> Array.all (\(Tuple p _) -> p /= v) ps && Array.all check ss && check ret
    GoIIFE k b body -> k /= v && check b && check body
    GoLetRec binds body -> Array.all (\(Tuple k e) -> k /= v && check e) binds && check body
    other -> allGoExprChildren check other

mentionsVar :: String -> Array GoExpr -> Boolean
mentionsVar target = Array.any has
  where
  has = case _ of
    GoVar x -> x == target
    GoRaw { text } -> String.contains (Pattern target) text
    GoAssign k e -> k == target || has e
    GoMutate k e -> k == target || has e
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any has ss
    GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss
    GoFuncLit ps ss ret _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss || has ret
    GoIIFE k b body -> k == target || has b || has body
    GoLetRec binds body -> Array.any (\(Tuple k e) -> k == target || has e) binds || has body
    other -> anyGoExprChild has other

substByteMaybe :: String -> String -> String -> GoExpr -> GoExpr
substByteMaybe v cVar okVar = rw
  where
  rw = case _ of
    GoMutate "_" (GoVar x) | x == v -> GoMutate "_" (GoVar okVar)
    GoIndex x (GoInt 0) | matchFieldOfVar x == Just (Tuple v "V0") -> GoVar cVar
    e | matchFieldOfVar e == Just (Tuple v "V1") -> GoVar okVar
    e | matchNegatedV1 e == Just v -> GoPrefixOp "!" (GoVar okVar)
    other -> mapGoExprChildren rw other

lookupSimplePred :: Map String SimpleStringPred -> GoExpr -> Maybe SimpleStringPred
lookupSimplePred predMap = case _ of
  GoRef (SymbolReference sym) -> Map.lookup sym.name predMap
  GoRef (LocalReference name) -> Map.lookup name predMap
  GoVar name -> Map.lookup name predMap
  _ -> Nothing

rewriteDominatedExpr :: Map String SimpleStringPred -> Set String -> Set String -> GoExpr -> GoExpr
rewriteDominatedExpr predMap asciiMaybes confirmed expr =
  case matchGeByte confirmed expr of
    Just r -> r
    Nothing -> case matchLeByte confirmed expr of
      Just r -> r
      Nothing -> case expr of
        GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ x ]
          | Just (Tuple v "V0") <- matchFieldOfVar x
          , Set.member v confirmed ->
              GoCall (GoVar "int64") [ GoIndex x (GoInt 0) ]
        GoCall (GoSelector sb "WriteString") [ x ]
          | Just (Tuple v "V0") <- matchFieldOfVar x
          , Set.member v confirmed ->
              GoCall (GoSelector (rewriteDominatedExpr predMap asciiMaybes confirmed sb) "WriteByte") [ GoIndex x (GoInt 0) ]
        GoCall (GoSelector sb "WriteString") [ GoString lit ]
          | Just code <- asciiByteOfLit lit ->
              GoCall (GoSelector (rewriteDominatedExpr predMap asciiMaybes confirmed sb) "WriteByte") [ GoCall (GoVar "byte") [ GoInt code ] ]
        GoCall (GoSelector (GoVar "gopurs_runtime") "AppendStr") [ buf, x ]
          | Just (Tuple v "V0") <- matchFieldOfVar x
          , Set.member v confirmed ->
              GoCall (GoVar "append") [ rewriteDominatedExpr predMap asciiMaybes confirmed buf, GoIndex x (GoInt 0) ]
        GoCall (GoSelector (GoVar "gopurs_runtime") "AppendStr") [ buf, GoString lit ]
          | Just code <- asciiByteOfLit lit ->
              GoCall (GoVar "append") [ rewriteDominatedExpr predMap asciiMaybes confirmed buf, GoCall (GoVar "byte") [ GoInt code ] ]
        GoBinOp op l (GoString lit)
          | (op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=")
          , Just (Tuple v "V0") <- matchFieldOfVar l
          , Set.member v confirmed
          , Just code <- asciiByteOfLit lit ->
              GoBinOp op (GoIndex l (GoInt 0)) (GoCall (GoVar "byte") [ GoInt code ])
        GoBinOp op (GoString lit) r
          | (op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=")
          , Just (Tuple v "V0") <- matchFieldOfVar r
          , Set.member v confirmed
          , Just code <- asciiByteOfLit lit ->
              GoBinOp op (GoCall (GoVar "byte") [ GoInt code ]) (GoIndex r (GoInt 0))
        GoBinOp op l (GoVar other)
          | (op == "==" || op == "!=")
          , Just (Tuple v "V0") <- matchFieldOfVar l
          , Set.member v confirmed
          , other /= v ->
              if op == "==" then
                GoBinOp "&&"
                  (GoBinOp "==" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                  (GoBinOp "==" (GoIndex (GoVar other) (GoInt 0)) (GoIndex l (GoInt 0)))
              else
                GoBinOp "||"
                  (GoBinOp "!=" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                  (GoBinOp "!=" (GoIndex (GoVar other) (GoInt 0)) (GoIndex l (GoInt 0)))
        GoBinOp op (GoVar other) r
          | (op == "==" || op == "!=")
          , Just (Tuple v "V0") <- matchFieldOfVar r
          , Set.member v confirmed
          , other /= v ->
              if op == "==" then
                GoBinOp "&&"
                  (GoBinOp "==" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                  (GoBinOp "==" (GoIndex (GoVar other) (GoInt 0)) (GoIndex r (GoInt 0)))
              else
                GoBinOp "||"
                  (GoBinOp "!=" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                  (GoBinOp "!=" (GoIndex (GoVar other) (GoInt 0)) (GoIndex r (GoInt 0)))
        GoCall callee [ x ]
          | Just (Tuple v "V0") <- matchFieldOfVar x
          , Set.member v confirmed
          , Just pred <- lookupSimplePred predMap callee ->
              rewriteDominatedExpr predMap asciiMaybes confirmed (substVarExpr pred.param x pred.expr)
        GoBinOp "&&" l r ->
          let
            l' = rewriteDominatedExpr predMap asciiMaybes confirmed l
            confirmedR = Set.union confirmed (extractTrueConfirmed asciiMaybes l)
          in GoBinOp "&&" l' (rewriteDominatedExpr predMap asciiMaybes confirmedR r)
        GoIfElse c y n ->
          let
            c' = rewriteDominatedExpr predMap asciiMaybes confirmed c
            confirmedYes = Set.union confirmed (extractTrueConfirmed asciiMaybes c)
            confirmedNo = case c of
              GoPrefixOp "!" inner -> Set.union confirmed (extractTrueConfirmed asciiMaybes inner)
              _ -> confirmed
          in GoIfElse c' (rewriteDominatedStmts predMap asciiMaybes confirmedYes y) (rewriteDominatedStmts predMap asciiMaybes confirmedNo n)
        GoBlock inner -> GoBlock (rewriteDominatedStmts predMap asciiMaybes confirmed inner)
        GoFor lbl inner -> GoFor lbl (rewriteDominatedStmts predMap asciiMaybes confirmed inner)
        GoForRange hdr inner -> GoForRange hdr (rewriteDominatedStmts predMap asciiMaybes confirmed inner)
        GoFuncBlock ps inner rt ->
          let
            shadow = Set.fromFoldable (map fst ps)
            m' = Set.difference asciiMaybes shadow
            c' = Set.difference confirmed shadow
          in GoFuncBlock ps (rewriteDominatedStmts predMap m' c' inner) rt
        GoFuncLit ps inner ret rt ->
          let
            shadow = Set.fromFoldable (map fst ps)
            m' = Set.difference asciiMaybes shadow
            c' = Set.difference confirmed shadow
          in GoFuncLit ps (rewriteDominatedStmts predMap m' c' inner) (rewriteDominatedExpr predMap m' c' ret) rt
        GoIIFE k b body ->
          GoIIFE k
            (rewriteDominatedExpr predMap asciiMaybes confirmed b)
            (rewriteDominatedExpr predMap (Set.delete k asciiMaybes) (Set.delete k confirmed) body)
        other -> mapGoExprChildren (rewriteDominatedExpr predMap asciiMaybes confirmed) other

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

versionAsciiExpr :: Map String SimpleStringPred -> Set String -> GoExpr -> GoExpr
versionAsciiExpr predMap = go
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

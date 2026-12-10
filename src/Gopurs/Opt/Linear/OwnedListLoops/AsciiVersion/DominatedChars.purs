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
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, mapGoExprChildren)
import Gopurs.Opt.Linear.OwnedListLoops.Common (suffixAllLocalLabels)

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
optimizeDominatedAsciiChars predMap = rewriteDominatedExpr predMap Set.empty Set.empty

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

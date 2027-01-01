module Gopurs.Opt.Loops.CharCodeLoops
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, foldGoExprChildren, mapGoExprChildren, rawBraceBalance)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.OwnedListLoops.Common (suffixAllLocalLabels)

-- | Unbox UTF-16 code-unit `Char` decoding and `Char -> Char` enum roundtrips
-- | (`fromEnum`/`toEnum`) into direct `int64` arithmetic without per-character
-- | string slices, `CharCode` calls, or `CharToEnumValue` boxing.
-- |
-- | 1. Recognizes module-local `func Call_M_f(c string) string` workers whose
-- |    sole read of `c` is `code := gopurs_runtime.CharCode(c)` and whose
-- |    returns are `c`, 1-code-unit string literals, or `CharToEnumValue(n)`
-- |    with a code-unit fallback. Synthesizes `Call_M_f___gopurs_charcode(code int64) int64`.
-- | 2. Rewrites UTF-16 code-unit decode loops (`for _i := 0; _i < len(s);`) whose
-- |    body only consumes the decoded `Char` via `CharCode(c)` or
-- |    `CharCode(Call_M_f(c))` to decode directly as `int64` via `int64(s[_i])`
-- |    and `gopurs_runtime.DecodeCodeUnitInt(s[_i:])`.

-- | 3. Recognizes module-local `asciiCharPredWorker` predicates using a 256-byte
-- |    `.rodata` string LUT and:
-- |    (a) lowers `countPrefix` / `cpDrop` loops over those predicates to
-- |        `for _i < len(_str) && lut[_str[_i]] != 0 { _i++ }` with zero per-byte
-- |        string slicing or redundant ASCII checks;
-- |    (b) peels `Data.String.CodeUnits.uncons` blocks into a zero-struct ASCII
-- |        fast path (`len(_us) == 0` / `_us[0] < 0x80` / `StringUnconsCU`),
-- |        lowering `CharCode(head)` -> `int64(_ub)` and `pred(head)` -> `lut[_ub] != 0`.

type CharCodeCompanion =
  { origName :: String
  , compSym :: GoSymbol
  , codeParam :: String
  , body :: GoExpr
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    companions = Map.fromFoldable $ Array.mapMaybe (analyzeCharTransform modNameStr ownerTag) decls
    asciiPreds = Map.fromFoldable $ Array.mapMaybe (analyzeAsciiPred ownerTag) decls
    rewritten = foldl
      (\acc decl ->
        let r = rewriteDecl ownerTag companions asciiPreds decl
        in { decls: Array.snoc acc.decls r.decl
           , used: Set.union acc.used r.used
           })
      { decls: [], used: Set.empty }
      decls
    emittedCompanions = Array.mapMaybe
      (\name -> do
        comp <- Map.lookup name companions
        pure $ GoFunctionDecl
          { name: comp.compSym
          , params: [ Tuple comp.codeParam TypeInt64 ]
          , result: TypeInt64
          , body: comp.body
          })
      (Array.fromFoldable rewritten.used)
  in
    if Array.null emittedCompanions then rewritten.decls
    else rewritten.decls <> emittedCompanions

-- ============================================================================
-- 1. Analyze `func Call_M_f(c string) string` -> `___gopurs_charcode(int64) int64`
-- ============================================================================

analyzeCharTransform :: String -> String -> GoDecl -> Maybe (Tuple String CharCodeCompanion)
analyzeCharTransform modNameStr ownerTag = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag
    , not (String.contains (Pattern "___gopurs_charcode") fn.name.name)
    , [ Tuple cParam TypeString ] <- fn.params
    , fn.result == TypeString -> do
        let optBody = TailReturnPass.optimize fn.body
        stmts <- case optBody of
          GoBlock xs -> Just xs
          _ -> Nothing
        -- Statement 0 must be `codeVar := gopurs_runtime.CharCode(cParam)`
        { codeVar, rest } <- case Array.uncons stmts of
          Just { head: GoAssign codeVar (GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar v ]), tail }
            | v == cParam && codeVar /= cParam ->
                let
                  rest' = case Array.uncons tail of
                    Just { head: GoMutate "_" (GoVar u), tail: t2 } | u == codeVar -> t2
                    Just { head: GoRaw c, tail: t2 } | String.trim c.text == ("_ = " <> codeVar) -> t2
                    _ -> tail
                in Just { codeVar, rest: rest' }
          _ -> Nothing
        body1 <- rewriteTransformStmts cParam codeVar rest
        let body' = foldGotoChains body1
        let compName = fn.name.name <> "___gopurs_charcode"
        pure $ Tuple fn.name.name
          { origName: fn.name.name
          , compSym: generated modNameStr compName
          , codeParam: codeVar
          , body: GoBlock body'
          }
  _ -> Nothing

rewriteTransformStmts :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteTransformStmts cParam codeVar stmts = go 0 []
  where
  n = Array.length stmts
  go idx acc
    | idx >= n = Just acc
    | otherwise = case Array.index stmts idx of
        Nothing -> Just acc
        Just stmt ->
          case matchCharToEnumAssign stmt of
            Just { resVar, nextCodeExpr } ->
              if exprMentionsVar cParam nextCodeExpr then Nothing
              else
                let
                  afterAssignIdx = case Array.index stmts (idx + 1) of
                    Just (GoMutate "_" (GoVar u)) | u == resVar -> idx + 2
                    Just (GoRaw c) | String.trim c.text == ("_ = " <> resVar) -> idx + 2
                    _ -> idx + 1
                in case matchCharToEnumBranch cParam codeVar resVar afterAssignIdx stmts of
                  Just { fallbackCode, consumedTo } ->
                    -- Ensure resVar is never referenced in any remaining statements.
                    if exprsMentionVar resVar (Array.drop consumedTo stmts) then Nothing
                    else
                      let
                        replacement = case nextCodeExpr of
                          GoVar v ->
                            [ GoIfElse (rawGo ("uint64(" <> v <> ") <= 65535"))
                                [ GoReturn (GoVar v) ]
                                [ GoReturn fallbackCode ]
                            ]
                          _ ->
                            let tmpVar = "__cc_next_" <> show idx
                            in
                              [ GoAssign tmpVar nextCodeExpr
                              , GoIfElse (rawGo ("uint64(" <> tmpVar <> ") <= 65535"))
                                  [ GoReturn (GoVar tmpVar) ]
                                  [ GoReturn fallbackCode ]
                              ]
                      in go consumedTo (acc <> replacement)
                  Nothing -> Nothing
            Nothing -> do
              stmt' <- rewriteTransformStmt cParam codeVar stmt
              go (idx + 1) (Array.snoc acc stmt')

matchCharToEnumAssign :: GoExpr -> Maybe { resVar :: String, nextCodeExpr :: GoExpr }
matchCharToEnumAssign = case _ of
  GoAssign resVar
    (GoCall
      (GoFuncBlock [ Tuple nParam TypeInt64 ]
        [ GoRaw callCode
        , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ]
        (TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]))
      [ nextCodeExpr ])
    | String.trim callCode.text == ("_v, _ok := gopurs_runtime.CharToEnumValue(" <> nParam <> ")") ->
        Just { resVar, nextCodeExpr }
  _ -> Nothing

matchCharToEnumBranch :: String -> String -> String -> Int -> Array GoExpr -> Maybe { fallbackCode :: GoExpr, consumedTo :: Int }
matchCharToEnumBranch cParam codeVar resVar idx stmts =
  case Array.index stmts idx of
    Just (GoIfElse cond yes no) ->
      if isNotOkCond resVar cond then
        case yes, no of
          [ GoReturn fb ], [ GoReturn okRet ] | isResStrVal resVar okRet -> do
            fallbackCode <- rewriteCharReturnExpr cParam codeVar fb
            pure { fallbackCode, consumedTo: idx + 1 }
          [ GoReturn fb ], [] ->
            case Array.index stmts (idx + 1) of
              Just (GoReturn okRet) | isResStrVal resVar okRet -> do
                fallbackCode <- rewriteCharReturnExpr cParam codeVar fb
                pure { fallbackCode, consumedTo: idx + 2 }
              _ -> Nothing
          _, _ -> Nothing
      else if isOkCond resVar cond then
        case yes, no of
          [ GoReturn okRet ], [ GoReturn fb ] | isResStrVal resVar okRet -> do
            fallbackCode <- rewriteCharReturnExpr cParam codeVar fb
            pure { fallbackCode, consumedTo: idx + 1 }
          [ GoReturn okRet ], [] | isResStrVal resVar okRet ->
            case Array.index stmts (idx + 1) of
              Just (GoReturn fb) -> do
                fallbackCode <- rewriteCharReturnExpr cParam codeVar fb
                pure { fallbackCode, consumedTo: idx + 2 }
              _ -> Nothing
          _, _ -> Nothing
      else Nothing
    _ -> Nothing

isNotOkCond :: String -> GoExpr -> Boolean
isNotOkCond resVar = case _ of
  GoPrefixOp "!" (GoSelector (GoVar v) "V1") -> v == resVar
  GoBinOp "==" (GoSelector (GoVar v) "V1") (GoRaw r) -> v == resVar && String.trim r.text == "false"
  GoRaw r ->
    let t = String.trim r.text
    in t == ("(!" <> resVar <> ".V1)") || t == ("!" <> resVar <> ".V1")
  _ -> false

isOkCond :: String -> GoExpr -> Boolean
isOkCond resVar = case _ of
  GoSelector (GoVar v) "V1" -> v == resVar
  GoBinOp "==" (GoSelector (GoVar v) "V1") (GoRaw r) -> v == resVar && String.trim r.text == "true"
  GoRaw r ->
    let t = String.trim r.text
    in t == (resVar <> ".V1") || t == ("(" <> resVar <> ".V1)")
  _ -> false

isResStrVal :: String -> GoExpr -> Boolean
isResStrVal resVar = case _ of
  GoCall (GoSelector (GoSelector (GoVar v) "V0") "StrVal") [] -> v == resVar
  _ -> false

rewriteCharReturnExpr :: String -> String -> GoExpr -> Maybe GoExpr
rewriteCharReturnExpr cParam codeVar = case _ of
  GoVar v | v == cParam -> Just (GoVar codeVar)
  GoString s | SCU.length s == 1 -> do
    ch <- SCU.charAt 0 s
    pure (GoCall (GoVar "int64") [ GoInt (Char.toCharCode ch) ])
  _ -> Nothing

rewriteTransformStmt :: String -> String -> GoExpr -> Maybe GoExpr
rewriteTransformStmt cParam codeVar = case _ of
  GoReturn e -> map GoReturn (rewriteCharReturnExpr cParam codeVar e)
  GoIfElse cond yes no ->
    if exprMentionsVar cParam cond then Nothing
    else do
      yes' <- rewriteTransformStmts cParam codeVar yes
      no' <- rewriteTransformStmts cParam codeVar no
      pure (GoIfElse cond yes' no')
  GoBlock xs -> map GoBlock (rewriteTransformStmts cParam codeVar xs)
  other ->
    if exprMentionsVar cParam other then Nothing
    else Just other

-- Convert `{ if c1 { s1...; goto L } } { if c2 { s2...; goto L } } ... { def... } L:`
-- into structured nested `if ... else { ... }` with zero `goto`/labels, cutting Go
-- inline cost by ~25 points so small charcode helpers inline into hot loops.
foldGotoChains :: Array GoExpr -> Array GoExpr
foldGotoChains stmts = go 0 []
  where
  n = Array.length stmts
  go idx acc
    | idx >= n = acc
    | otherwise = case tryFoldChainAt idx stmts of
        Just { folded, nextIdx } -> go nextIdx (Array.snoc acc folded)
        Nothing -> case Array.index stmts idx of
          Just s -> go (idx + 1) (Array.snoc acc s)
          Nothing -> acc

tryFoldChainAt :: Int -> Array GoExpr -> Maybe { folded :: GoExpr, nextIdx :: Int }
tryFoldChainAt startIdx stmts = do
  { cond: c0, yes: y0, label, nextIdx: i1 } <- matchBracedGotoIf startIdx stmts
  { arms, defStmts, afterLabelIdx } <- collectMoreArms label [ Tuple c0 y0 ] i1 stmts
  let
    nested = Array.foldr
      (\(Tuple c y) elseArm -> [ GoIfElse c y elseArm ])
      defStmts
      arms
  case nested of
    [ single ] -> Just { folded: single, nextIdx: afterLabelIdx }
    _ -> Nothing

matchBracedGotoIf :: Int -> Array GoExpr -> Maybe { cond :: GoExpr, yes :: Array GoExpr, label :: String, nextIdx :: Int }
matchBracedGotoIf idx stmts =
  case Array.index stmts idx, Array.index stmts (idx + 1), Array.index stmts (idx + 2) of
    Just (GoRaw o), Just (GoIfElse cond yes []), Just (GoRaw cl)
      | String.trim o.text == "{" && String.trim cl.text == "}" -> do
          { init, last } <- Array.unsnoc yes
          label <- case last of
            GoRaw g -> String.stripPrefix (Pattern "goto ") (String.trim g.text)
            _ -> Nothing
          pure { cond, yes: init, label, nextIdx: idx + 3 }
    _, _, _ -> Nothing

collectMoreArms
  :: String
  -> Array (Tuple GoExpr (Array GoExpr))
  -> Int
  -> Array GoExpr
  -> Maybe { arms :: Array (Tuple GoExpr (Array GoExpr)), defStmts :: Array GoExpr, afterLabelIdx :: Int }
collectMoreArms label arms idx stmts =
  case matchBracedGotoIf idx stmts of
    Just next | next.label == label ->
      collectMoreArms label (Array.snoc arms (Tuple next.cond next.yes)) next.nextIdx stmts
    _ -> do
      -- Expect `{ defStmts... }` followed by `label:`
      case Array.index stmts idx of
        Just (GoRaw o) | String.trim o.text == "{" -> do
          { defStmts, closeIdx } <- takeBracedBlock (idx + 1) [] stmts
          case Array.index stmts (closeIdx + 1) of
            Just (GoRaw lbl) | String.trim lbl.text == (label <> ":") ->
              Just { arms, defStmts, afterLabelIdx: closeIdx + 2 }
            _ -> Nothing
        _ -> Nothing

takeBracedBlock :: Int -> Array GoExpr -> Array GoExpr -> Maybe { defStmts :: Array GoExpr, closeIdx :: Int }
takeBracedBlock idx acc stmts = case Array.index stmts idx of
  Just (GoRaw r) | String.trim r.text == "}" -> Just { defStmts: acc, closeIdx: idx }
  Just (GoRaw r) | let bal = rawBraceBalance r.text in bal.minDelta < 0 || bal.endDelta /= 0 -> Nothing
  Just s -> takeBracedBlock (idx + 1) (Array.snoc acc s) stmts
  Nothing -> Nothing

-- ============================================================================
-- 1b. Analyze `asciiCharPredWorker` 256-byte string LUTs
-- ============================================================================

analyzeAsciiPred :: String -> GoDecl -> Maybe (Tuple String String)
analyzeAsciiPred ownerTag = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag
    , [ Tuple cParam TypeString ] <- fn.params
    , fn.result == TypeBool ->
        case TailReturnPass.optimize fn.body of
          GoBlock stmts -> case Array.head stmts of
            Just (GoIfElse (GoRaw cond) [ GoReturn (GoRaw ret) ] [])
              | String.trim cond.text == ("len(" <> cParam <> ") == 1 && " <> cParam <> "[0] < 0x80") ->
                  let suffix = "[" <> cParam <> "[0]] != 0"
                  in do
                    lutExpr <- String.stripSuffix (Pattern suffix) (String.trim ret.text)
                    -- Sanity check: 256-byte \x00/\x01 literal has length 2 + 256*4 = 1026.
                    if String.length lutExpr == 1026
                      && String.take 1 lutExpr == "\""
                      && String.drop 1025 lutExpr == "\"" then
                      Just (Tuple fn.name.name lutExpr)
                    else Nothing
            _ -> Nothing
          _ -> Nothing
  _ -> Nothing

-- ============================================================================
-- 2. Rewrite UTF-16 code-unit decode loops, countPrefix/cpDrop, and uncons
-- ============================================================================

rewriteDecl :: String -> Map String CharCodeCompanion -> Map String String -> GoDecl -> { decl :: GoDecl, used :: Set String }
rewriteDecl ownerTag companions asciiPreds = case _ of
  GoFunctionDecl fn ->
    let
      knownAsciiParam =
        if String.contains (Pattern "___gopurs_ascii") fn.name.name then
          case Array.filter (\(Tuple _ ty) -> ty == TypeString) fn.params of
            [ Tuple p _ ] -> Just p
            _ -> Nothing
        else Nothing
      body0 = scalarizeToCharArrayExpr knownAsciiParam fn.body
      body' = rewriteExpr ownerTag companions asciiPreds body0
    in { decl: GoFunctionDecl (fn { body = body' }), used: collectUsedCompanions ownerTag companions body' }
  GoCachedValue b ->
    let expr' = rewriteExpr ownerTag companions asciiPreds b.expression
    in { decl: GoCachedValue (b { expression = expr' }), used: collectUsedCompanions ownerTag companions expr' }
  GoInitDecl sym e ->
    let e' = rewriteExpr ownerTag companions asciiPreds e
    in { decl: GoInitDecl sym e', used: collectUsedCompanions ownerTag companions e' }
  other -> { decl: other, used: Set.empty }

collectUsedCompanions :: String -> Map String CharCodeCompanion -> GoExpr -> Set String
collectUsedCompanions ownerTag companions = go Set.empty
  where
  go acc = case _ of
    GoRef (SymbolReference sym)
      | sym.owner == ownerTag
      , Just orig <- String.stripSuffix (Pattern "___gopurs_charcode") sym.name
      , Map.member orig companions ->
          Set.insert orig acc
    other -> foldGoExprChildren go acc other

rewriteExpr :: String -> Map String CharCodeCompanion -> Map String String -> GoExpr -> GoExpr
rewriteExpr ownerTag companions asciiPreds = go
  where
  goStmts xs = map go (peelUnconsAsciiStmts ownerTag asciiPreds xs)

  go = case _ of
    -- Direct peephole: `gopurs_runtime.CharCode(Call_M_f(arg))` -> `Call_M_f___gopurs_charcode(gopurs_runtime.CharCode(arg))`
    GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode")
      [ GoCall (GoRef (SymbolReference sym)) [ arg ] ]
      | sym.owner == ownerTag ->
          case Map.lookup sym.name companions of
            Just comp ->
              GoCall (GoRef (SymbolReference comp.compSym))
                [ GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ go arg ] ]
            Nothing ->
              GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode")
                [ GoCall (GoRef (SymbolReference sym)) [ go arg ] ]

    GoForRange header stmts ->
      case tryRewriteCodeUnitLoop ownerTag companions header stmts of
        Just (GoForRange h' xs') -> GoForRange h' (goStmts xs')
        Just other -> other
        Nothing -> GoForRange header (goStmts stmts)

    GoFuncBlock ps xs ret ->
      case tryRewriteCountPrefixBlock ownerTag asciiPreds ps xs ret of
        Just rewrittenBlock -> rewrittenBlock
        Nothing -> GoFuncBlock ps (goStmts xs) ret

    GoBlock xs -> GoBlock (goStmts xs)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFor l xs -> GoFor l (goStmts xs)
    GoFuncLit ps xs ret ty -> GoFuncLit ps (goStmts xs) (go ret) ty
    other -> mapGoExprChildren go other

-- Match standard UTF-16 code-unit decode loop emitted by ArrayIntrinsics (`str_fl_`)
-- and StringOps (`cuMapFold_`), and lower to `int64` decoding via `DecodeCodeUnitInt`
-- when every consumer only needs `CharCode(c)` or `CharCode(f(c))`.
tryRewriteCodeUnitLoop
  :: String
  -> Map String CharCodeCompanion
  -> String
  -> Array GoExpr
  -> Maybe GoExpr
tryRewriteCodeUnitLoop ownerTag companions header stmts = do
  sVar <- parseCuLoopHeader header
  case stmts of
    [ GoRaw declC
    , GoRaw declC2
    , GoRaw declHas2
    , GoIfElse (GoRaw asciiCond)
        [ GoMutate cMut1 (GoRaw asciiSlice)
        , GoRaw incI
        ]
        [ GoRaw declSz
        , GoRaw decodeCall
        , GoRaw addSz
        ]
    , GoForRange "" innerStmts
    ] -> do
        cVar <- parseStringVarDecl declC.text
        c2Var <- parseStringVarDecl declC2.text
        has2Var <- parseBoolVarDecl declHas2.text
        szVar <- parseIntVarDecl declSz.text
        if String.trim asciiCond.text /= (sVar <> "[_i] < 0x80") then Nothing else pure unit
        if cMut1 /= cVar || String.trim asciiSlice.text /= (sVar <> "[_i : _i+1]") then Nothing else pure unit
        if String.trim incI.text /= "_i++" then Nothing else pure unit
        if String.trim decodeCall.text /= (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])") then Nothing else pure unit
        if String.trim addSz.text /= ("_i += " <> szVar) then Nothing else pure unit
        -- Split innerStmts into core + trailing 3-stmt surrogate-advance footer.
        { coreStmts, footerStmts } <- splitSurrogateFooter cVar c2Var has2Var innerStmts
        let
          rebuildLoop newCore =
            GoForRange header
              [ rawGo ("var " <> cVar <> " int64")
              , rawGo ("var " <> c2Var <> " int64")
              , rawGo ("var " <> has2Var <> " bool")
              , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
                  [ GoMutate cVar (rawGo ("int64(" <> sVar <> "[_i])"))
                  , rawGo "_i++"
                  ]
                  [ GoIfElse (rawGo ("_i+1 < len(" <> sVar <> ") && " <> sVar <> "[_i]-0xc2 <= 0x1d && " <> sVar <> "[_i+1]&0xc0 == 0x80"))
                      [ GoMutate cVar (rawGo ("int64(" <> sVar <> "[_i]&0x1f)<<6 | int64(" <> sVar <> "[_i+1]&0x3f)"))
                      , rawGo "_i += 2"
                      ]
                      [ rawGo ("var " <> szVar <> " int")
                      , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnitInt(" <> sVar <> "[_i:])")
                      , rawGo ("_i += " <> szVar)
                      ]
                  ]
              , GoForRange "" (newCore <> footerStmts)
              ]
        -- Case 1: coreStmts uses cVar ONLY via `gopurs_runtime.CharCode(cVar)` (and `_ = cVar`).
        if onlyUsedViaCharCode cVar coreStmts then
          Just (rebuildLoop (replaceCharCodeVar cVar coreStmts))
        else
          -- Case 2: coreStmts starts with `mcVar := Call_M_f(cVar)` where `f` has a
          -- charcode companion, `cVar` is unused after, and `mcVar` is only used via `CharCode(mcVar)`.
          case Array.uncons coreStmts of
            Just { head: GoAssign mcVar (GoCall (GoRef (SymbolReference sym)) [ GoVar v ]), tail: restCore }
              | v == cVar && sym.owner == ownerTag -> do
                  comp <- Map.lookup sym.name companions
                  if not (exprsMentionVar cVar restCore) && onlyUsedViaCharCode mcVar restCore then
                    let
                      newCall = GoAssign mcVar (GoCall (GoRef (SymbolReference comp.compSym)) [ GoVar cVar ])
                      newRest = replaceCharCodeVar mcVar restCore
                    in Just (rebuildLoop (Array.cons newCall newRest))
                  else Nothing
            _ -> Nothing
    _ -> Nothing

parseCuLoopHeader :: String -> Maybe String
parseCuLoopHeader header =
  let t = String.trim header
  in do
    afterPrefix <- String.stripPrefix (Pattern "_i := 0; _i < len(") t
    String.stripSuffix (Pattern ");") afterPrefix

parseStringVarDecl :: String -> Maybe String
parseStringVarDecl txt =
  String.stripPrefix (Pattern "var ") (String.trim txt) >>= String.stripSuffix (Pattern " string")

parseBoolVarDecl :: String -> Maybe String
parseBoolVarDecl txt =
  String.stripPrefix (Pattern "var ") (String.trim txt) >>= String.stripSuffix (Pattern " bool")

parseIntVarDecl :: String -> Maybe String
parseIntVarDecl txt =
  String.stripPrefix (Pattern "var ") (String.trim txt) >>= String.stripSuffix (Pattern " int")

splitSurrogateFooter
  :: String
  -> String
  -> String
  -> Array GoExpr
  -> Maybe { coreStmts :: Array GoExpr, footerStmts :: Array GoExpr }
splitSurrogateFooter cVar c2Var has2Var innerStmts =
  let n = Array.length innerStmts
  in if n < 4 then Nothing
  else
    let
      coreStmts = Array.take (n - 3) innerStmts
      footerStmts = Array.drop (n - 3) innerStmts
    in case footerStmts of
      [ GoIfElse (GoRaw breakCond) [ GoRaw breakStmt ] []
      , GoMutate cMut (GoVar c2Ref)
      , GoMutate hMut (GoRaw falseRaw)
      ]
        | String.trim breakCond.text == ("!" <> has2Var)
        , String.trim breakStmt.text == "break"
        , cMut == cVar
        , c2Ref == c2Var
        , hMut == has2Var
        , String.trim falseRaw.text == "false" ->
            Just { coreStmts, footerStmts }
      _ -> Nothing

-- True iff `targetVar` ONLY appears as `gopurs_runtime.CharCode(targetVar)` or `_ = targetVar`.
onlyUsedViaCharCode :: String -> Array GoExpr -> Boolean
onlyUsedViaCharCode targetVar stmts =
  let
    res = foldl go { ok: true, sawCharCode: false } stmts
  in res.ok && res.sawCharCode
  where
  bad = { ok: false, sawCharCode: false }

  go acc expr
    | not acc.ok = bad
    | otherwise = case expr of
        GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar v ]
          | v == targetVar -> acc { sawCharCode = true }
        GoMutate "_" (GoVar v) | v == targetVar -> acc
        GoRaw c ->
          if String.trim c.text == ("_ = " <> targetVar) then acc
          else if containsIdent targetVar c.text then bad
          else acc
        GoVar v -> if v == targetVar then bad else acc
        GoAssign v e -> if v == targetVar then bad else go acc e
        GoMutate v e -> if v == targetVar then bad else go acc e
        GoIIFE v rhs body -> if v == targetVar then bad else go (go acc rhs) body
        GoLetRec bs body ->
          if Array.any (\(Tuple k _) -> k == targetVar) bs then bad
          else go (foldl (\a (Tuple _ e) -> go a e) acc bs) body
        GoForRange h xs -> if containsIdent targetVar h then bad else foldl go acc xs
        GoFuncBlock ps xs _ -> if Array.any (\(Tuple p _) -> p == targetVar) ps then acc else foldl go acc xs
        GoFuncLit ps xs ret _ -> if Array.any (\(Tuple p _) -> p == targetVar) ps then acc else go (foldl go acc xs) ret
        other -> foldGoExprChildren go acc other

replaceCharCodeVar :: String -> Array GoExpr -> Array GoExpr
replaceCharCodeVar targetVar = map go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar v ]
      | v == targetVar -> GoVar targetVar
    other -> mapGoExprChildren go other

-- ============================================================================
-- 3. Variable reference helpers
-- ============================================================================

exprsMentionVar :: String -> Array GoExpr -> Boolean
exprsMentionVar target = Array.any (exprMentionsVar target)

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw c -> containsIdent target c.text
    GoAssign v e -> v == target || go e
    GoMutate v e -> v == target || go e
    GoIIFE v rhs body -> v == target || go rhs || go body
    GoLetRec bs body -> Array.any (\(Tuple k v) -> k == target || go v) bs || go body
    GoForRange h xs -> containsIdent target h || Array.any go xs
    GoFuncBlock ps xs _ -> not (Array.any (\(Tuple p _) -> p == target) ps) && Array.any go xs
    GoFuncLit ps xs ret _ -> not (Array.any (\(Tuple p _) -> p == target) ps) && (Array.any go xs || go ret)
    other -> anyGoExprChild go other

-- ============================================================================
-- 4. LUT-accelerated countPrefix / cpDrop loops & ASCII uncons peeling
-- ============================================================================

-- Rewrite `StringOps.emitCountPrefix` and `StringOps.fuseCountPrefixLet` blocks
-- when `predRef` is a verified module-local 256-byte LUT `asciiCharPredWorker`.
tryRewriteCountPrefixBlock
  :: String
  -> Map String String
  -> Array (Tuple String GoType)
  -> Array GoExpr
  -> GoType
  -> Maybe GoExpr
tryRewriteCountPrefixBlock ownerTag asciiPreds params stmts retTy = case params, stmts of
  [ Tuple "_str" TypeString ],
    [ GoForRange "_i := 0; _i < len(_str); _i++"
        [ GoIfElse (GoRaw nonAsciiCond) [ GoReturn nonAsciiRet ] []
        , GoIfElse (GoPrefixOp "!" (GoCall predRef@(GoRef (SymbolReference sym)) [ GoRaw sliceArg ]))
            [ GoReturn mismatchRet ] []
        ]
    , GoReturn _endRet
    ]
    | sym.owner == ownerTag
    , String.trim nonAsciiCond.text == "_str[_i] >= 0x80"
    , String.trim sliceArg.text == "_str[_i : _i+1]" -> do
        lutExpr <- Map.lookup sym.name asciiPreds
        let _ = predRef
        -- Works identically for both countPrefix (retTy == TypeInt64, mismatchRet == int64(_i))
        -- and cpDrop (retTy == Tuple(int64, string), mismatchRet == {int64(_i), _str[_i:]}),
        -- because when _i == len(_str), _str[_i:] == "" and int64(_i) == int64(len(_str))!
        pure $ GoFuncBlock params
          [ GoAssign "_i" (GoInt 0)
          , GoForRange ("_i < len(_str) && " <> lutExpr <> "[_str[_i]] != 0")
              [ rawGo "_i++" ]
          , GoIfElse (rawGo "_i < len(_str) && _str[_i] >= 0x80")
              [ GoReturn nonAsciiRet ] []
          , GoReturn mismatchRet
          ]
          retTy
  _, _ -> Nothing

-- Peel `u := emitUncons(s); [var __t...]; if !u.V1 { empty } else { nonEmpty }`
-- into a zero-struct ASCII fast path (`len(_us) == 0` / `_us[0] < 0x80` / `StringUnconsCU`).
peelUnconsAsciiStmts :: String -> Map String String -> Array GoExpr -> Array GoExpr
peelUnconsAsciiStmts ownerTag asciiPreds stmts = go 0 []
  where
  n = Array.length stmts
  go idx acc
    | idx >= n = acc
    | otherwise = case tryPeelUnconsAt ownerTag asciiPreds idx stmts of
        Just { replacement, nextIdx } -> go nextIdx (acc <> replacement)
        Nothing -> case Array.index stmts idx of
          Just s -> go (idx + 1) (Array.snoc acc s)
          Nothing -> acc

tryPeelUnconsAt
  :: String
  -> Map String String
  -> Int
  -> Array GoExpr
  -> Maybe { replacement :: Array GoExpr, nextIdx :: Int }
tryPeelUnconsAt ownerTag asciiPreds idx stmts = do
  -- Statement `idx`: `uVar := <emitUncons(sExpr)>`
  { uVar, sExpr } <- case Array.index stmts idx of
    Just (GoAssign uVar callExpr) -> do
      sExpr <- matchUnconsCall callExpr
      pure { uVar, sExpr }
    _ -> Nothing
  -- Skip optional `_ = uVar` and 0..2 temp declarations (`var __t...` / `_ = __t...`) that don't mention uVar.
  let
    collectBridge i acc =
      if i - idx > 4 then Nothing
      else case Array.index stmts i of
        Just (GoMutate "_" (GoVar v)) | v == uVar -> collectBridge (i + 1) acc
        Just (GoRaw c) | String.trim c.text == ("_ = " <> uVar) -> collectBridge (i + 1) acc
        Just s@(GoRaw c)
          | (String.indexOf (Pattern "var __t") (String.trim c.text) == Just 0
              || String.indexOf (Pattern "_ = __t") (String.trim c.text) == Just 0)
            && not (containsIdent uVar c.text) ->
              collectBridge (i + 1) (Array.snoc acc s)
        Just (GoIfElse cond yes no) ->
          Just { bridge: acc, ifIdx: i, cond, yes, no }
        _ -> Nothing
  { bridge, ifIdx, cond, yes, no } <- collectBridge (idx + 1) []
  -- Recognize `if !uVar.V1 { empty } else { nonEmpty }` or flipped `if uVar.V1 { nonEmpty } else { empty }`.
  { emptyStmts, nonEmptyStmts } <-
    if isNotOkCond uVar cond && not (Array.null no) then
      Just { emptyStmts: yes, nonEmptyStmts: no }
    else if isOkCond uVar cond && not (Array.null no) then
      Just { emptyStmts: no, nonEmptyStmts: yes }
    else Nothing
  -- Fail closed if uVar is referenced in emptyStmts or after the GoIfElse.
  let restAfter = Array.drop (ifIdx + 1) stmts
  if exprsMentionVar uVar emptyStmts || exprsMentionVar uVar restAfter then Nothing else pure unit
  -- Fail closed if duplicating emptyStmts/nonEmptyStmts would duplicate Go labels/gotos.
  if stmtsContainGotoOrLabel emptyStmts || stmtsContainGotoOrLabel nonEmptyStmts then Nothing else pure unit
  -- Fail closed if uVar is used anywhere in nonEmptyStmts outside `uVar.V0.head` and `uVar.V0.tail`.
  if not (onlyUsesHeadTail uVar nonEmptyStmts) then Nothing else pure unit
  let
    usVar = "__uc_s_" <> uVar
    ubVar = "__uc_b_" <> uVar
    uheadVar = "__uc_h_" <> uVar
    utailVar = "__uc_t_" <> uVar
    uhSlow = "__uc_sh_" <> uVar
    utSlow = "__uc_st_" <> uVar
    uokSlow = "__uc_sok_" <> uVar
    asciiBody0 = rewriteUnconsAscii ownerTag asciiPreds uVar ubVar utailVar nonEmptyStmts
    needsHeadStr = exprsMentionVar uVar asciiBody0
    asciiBody =
      if needsHeadStr then
        [ GoAssign uheadVar (rawGo (usVar <> "[:1]")) ]
          <> replaceHeadTail uVar uheadVar utailVar asciiBody0
      else asciiBody0
    slowBody = replaceHeadTail uVar uhSlow utSlow nonEmptyStmts
    peeled =
      bridge
        <> [ GoAssign usVar sExpr
           , GoIfElse (rawGo ("len(" <> usVar <> ") == 0"))
               emptyStmts
               [ GoIfElse (rawGo (usVar <> "[0] < 0x80"))
                   ([ GoAssign ubVar (rawGo (usVar <> "[0]"))
                    , GoMutate "_" (GoVar ubVar)
                    , GoAssign utailVar (rawGo (usVar <> "[1:]"))
                    , GoMutate "_" (GoVar utailVar)
                    ] <> asciiBody)
                   [ rawGo (uhSlow <> ", " <> utSlow <> ", " <> uokSlow <> " := gopurs_runtime.StringUnconsCU(" <> usVar <> ")")
                   , GoIfElse (rawGo ("!" <> uokSlow))
                       emptyStmts
                       ([ GoMutate "_" (GoVar uhSlow)
                        , GoMutate "_" (GoVar utSlow)
                        ] <> slowBody)
                   ]
               ]
           ]
  pure { replacement: peeled, nextIdx: ifIdx + 1 }

matchUnconsCall :: GoExpr -> Maybe GoExpr
matchUnconsCall = case _ of
  GoCall
    (GoFuncBlock [ Tuple "_s" TypeString ]
      [ GoIfElse (GoRaw c0) [ GoReturn (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw f0 ]) ] []
      , GoIfElse (GoRaw c1) [ GoReturn (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw t1 ]) ] []
      , GoRaw unconsCall
      , GoReturn (GoStructValue "Data.Maybe.Maybe" _ [ _, GoVar "_ok" ])
      ]
      (TypeStructValue "Data.Maybe.Maybe" [ TypeRecord [ Tuple "head" TypeString, Tuple "tail" TypeString ], TypeBool ]))
    [ sExpr ]
    | String.trim c0.text == "len(_s) == 0"
    , String.trim f0.text == "false"
    , String.trim c1.text == "_s[0] < 0x80"
    , String.trim t1.text == "true"
    , String.trim unconsCall.text == "_h, _t, _ok := gopurs_runtime.StringUnconsCU(_s)" ->
        Just sExpr
  _ -> Nothing

stmtsContainGotoOrLabel :: Array GoExpr -> Boolean
stmtsContainGotoOrLabel = Array.any go
  where
  go = case _ of
    GoRaw c ->
      let t = String.trim c.text
      in String.contains (Pattern "goto ") t
        || (String.length t > 1 && String.drop (String.length t - 1) t == ":" && not (String.contains (Pattern " ") t))
    GoFor _ _ -> true
    GoFuncBlock _ _ _ -> false -- nested IIFEs have their own label scope
    GoFuncLit _ _ _ _ -> false
    other -> anyGoExprChild go other

isHeadField :: String -> GoExpr -> Boolean
isHeadField uVar = case _ of
  GoRecordFieldAccess (GoSelector (GoVar v) "V0") "head" -> v == uVar
  _ -> false

isTailField :: String -> GoExpr -> Boolean
isTailField uVar = case _ of
  GoRecordFieldAccess (GoSelector (GoVar v) "V0") "tail" -> v == uVar
  _ -> false

onlyUsesHeadTail :: String -> Array GoExpr -> Boolean
onlyUsesHeadTail uVar = Array.all go
  where
  go e
    | isHeadField uVar e || isTailField uVar e = true
    | otherwise = case e of
        GoMutate "_" (GoVar v) | v == uVar -> true
        GoRaw c ->
          if String.trim c.text == ("_ = " <> uVar) then true
          else not (containsIdent uVar c.text)
        GoVar v -> v /= uVar
        GoAssign v rhs -> v /= uVar && go rhs
        GoMutate v rhs -> v /= uVar && go rhs
        GoIIFE v rhs body -> v /= uVar && go rhs && go body
        GoLetRec bs body -> Array.all (\(Tuple k v) -> k /= uVar && go v) bs && go body
        GoForRange h xs -> not (containsIdent uVar h) && Array.all go xs
        GoFuncBlock ps xs _ -> Array.any (\(Tuple p _) -> p == uVar) ps || Array.all go xs
        GoFuncLit ps xs ret _ -> Array.any (\(Tuple p _) -> p == uVar) ps || (Array.all go xs && go ret)
        other -> allGoExprChildren go other

rewriteUnconsAscii :: String -> Map String String -> String -> String -> String -> Array GoExpr -> Array GoExpr
rewriteUnconsAscii ownerTag asciiPreds uVar ubVar utailVar = map go
  where
  go e
    | isTailField uVar e = GoVar utailVar
    | otherwise = case e of
        GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ arg ]
          | isHeadField uVar arg -> rawGo ("int64(" <> ubVar <> ")")
        GoCall (GoRef (SymbolReference sym)) [ arg ]
          | sym.owner == ownerTag && isHeadField uVar arg ->
              case Map.lookup sym.name asciiPreds of
                Just lutExpr -> rawGo (lutExpr <> "[" <> ubVar <> "] != 0")
                Nothing -> GoCall (GoRef (SymbolReference sym)) [ go arg ]
        GoBinOp op l r
          | (op == "==" || op == "!=") && isHeadField uVar l ->
              case r of
                GoString s | SCU.length s == 1 ->
                  case SCU.charAt 0 s of
                    Just ch | Char.toCharCode ch < 128 ->
                      rawGo (ubVar <> " " <> op <> " " <> show (Char.toCharCode ch))
                    _ -> GoBinOp op (go l) (go r)
                _ -> GoBinOp op (go l) (go r)
        GoBinOp op l r
          | (op == "==" || op == "!=") && isHeadField uVar r ->
              case l of
                GoString s | SCU.length s == 1 ->
                  case SCU.charAt 0 s of
                    Just ch | Char.toCharCode ch < 128 ->
                      rawGo (ubVar <> " " <> op <> " " <> show (Char.toCharCode ch))
                    _ -> GoBinOp op (go l) (go r)
                _ -> GoBinOp op (go l) (go r)
        other -> mapGoExprChildren go other

replaceHeadTail :: String -> String -> String -> Array GoExpr -> Array GoExpr
replaceHeadTail uVar headVar tailVar = map go
  where
  go e
    | isHeadField uVar e = GoVar headVar
    | isTailField uVar e = GoVar tailVar
    | otherwise = mapGoExprChildren go e

-- ============================================================================
-- 3. Non-Escaping `Data_String_CodeUnits_ToCharArray` ASCII Scalarization
-- ============================================================================
--
-- When `cs := Data_String_CodeUnits_ToCharArray(s)` only flows to local alias
-- copies (including loop-invariant `var cs_loop []string = cs`), `len(cs)`,
-- `cs[i]` indexing, and `for _, c := range cs` loops, emit an ASCII fast path
-- reading `len(s)` and `s[i:i+1]` directly with zero `[]string` allocation.

scalarizeToCharArrayExpr :: Maybe String -> GoExpr -> GoExpr
scalarizeToCharArrayExpr knownAsciiParam = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (scalarizeStmts knownAsciiParam ss)
    GoIfElse c y n -> GoIfElse (go c) (scalarizeStmts knownAsciiParam y) (scalarizeStmts knownAsciiParam n)
    GoFor lbl ss -> GoFor lbl (scalarizeStmts knownAsciiParam ss)
    GoForRange hdr ss -> GoForRange hdr (scalarizeStmts knownAsciiParam ss)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (scalarizeStmts Nothing ss) rt
    GoFuncLit ps ss ret rt ->
      let
        combined = ss <> [ GoReturn ret ]
        scalarized = scalarizeStmts Nothing combined
      in
        if scalarized /= combined then
          GoFuncBlock ps scalarized rt
        else
          GoFuncLit ps (map go ss) (go ret) rt
    other -> mapGoExprChildren go other

scalarizeStmts :: Maybe String -> Array GoExpr -> Array GoExpr
scalarizeStmts knownAsciiParam stmts = scan 0 0 []
  where
  n = Array.length stmts
  scan idx braceDepth acc
    | idx >= n = acc
    | otherwise = case Array.index stmts idx of
        Nothing -> acc
        Just stmt ->
          let
            nextDepth = case stmt of
              GoRaw { text } -> braceDepth + countRawBraceDelta text
              _ -> braceDepth
          in
            if braceDepth == 0 then
              case tryScalarizeAt knownAsciiParam idx acc stmt (Array.drop (idx + 1) stmts) of
                Just replacement -> acc <> replacement
                Nothing -> scan (idx + 1) nextDepth (Array.snoc acc (scalarizeToCharArrayExpr knownAsciiParam stmt))
            else
              scan (idx + 1) nextDepth (Array.snoc acc (scalarizeToCharArrayExpr knownAsciiParam stmt))

tryScalarizeAt :: Maybe String -> Int -> Array GoExpr -> GoExpr -> Array GoExpr -> Maybe (Array GoExpr)
tryScalarizeAt knownAsciiParam idx before stmt rest = do
  { csVar, sExpr } <- matchToCharArrayAssign stmt
  if Array.null rest || not (isBalancedStmts rest) then Nothing else pure unit
  let
    restLabels = collectLabelsInStmts rest
  if hasGotoToAny restLabels before then Nothing else pure unit
  let aliases = collectToCharArrayAliases csVar rest
  if not (allSafeToCharArrayStmts aliases rest) then Nothing else pure unit
  let
    sVar = "__tca_s_" <> show idx
    asciiRest = rewriteToCharArrayAsciiStmts aliases sVar rest
    alreadyAscii = case knownAsciiParam, sExpr of
      Just p, GoVar v -> p == v
      _, _ -> false
  if alreadyAscii then
    Just ([ GoAssign sVar sExpr, GoMutate "_" (GoVar sVar) ] <> scalarizeStmts knownAsciiParam asciiRest)
  else
    let
      suffixedAscii = case suffixAllLocalLabels ("__tca" <> show idx) (GoBlock asciiRest) of
        GoBlock ss -> ss
        other -> [ other ]
      slowBranch = Array.cons (GoAssign csVar (GoCall (toCharArrayCallee stmt) [ GoVar sVar ])) rest
    in
      Just
        [ GoAssign sVar sExpr
        , GoMutate "_" (GoVar sVar)
        , GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") "StringIsASCIIFast") [ GoVar sVar ])
            (scalarizeStmts knownAsciiParam suffixedAscii)
            slowBranch
        ]

matchToCharArrayAssign :: GoExpr -> Maybe { csVar :: String, sExpr :: GoExpr }
matchToCharArrayAssign = case _ of
  GoAssign csVar (GoCall fn [ sExpr ]) | csVar /= "_" && isToCharArrayFn fn ->
    Just { csVar, sExpr }
  _ -> Nothing

isToCharArrayFn :: GoExpr -> Boolean
isToCharArrayFn = case _ of
  GoRef (SymbolReference sym) -> sym.name == "Data_String_CodeUnits_ToCharArray"
  GoVar "Data_String_CodeUnits_ToCharArray" -> true
  _ -> false

toCharArrayCallee :: GoExpr -> GoExpr
toCharArrayCallee = case _ of
  GoAssign _ (GoCall fn _) -> fn
  _ -> GoVar "Data_String_CodeUnits_ToCharArray"

parseSliceAliasRaw :: String -> Maybe { lhs :: String, rhs :: String }
parseSliceAliasRaw text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  case String.split (Pattern " []string = ") rest of
    [ lhs, rhs ] ->
      let l = String.trim lhs
          r = String.trim rhs
      in if isIdentTok l && isIdentTok r then Just { lhs: l, rhs: r } else Nothing
    _ -> Nothing

isIdentTok :: String -> Boolean
isIdentTok s =
  not (String.null s)
    && s /= "_"
    && Array.all (\c -> (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') (SCU.toCharArray s)

parseSliceVarLhs :: String -> Maybe String
parseSliceVarLhs text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  lhs <- String.stripSuffix (Pattern " []string") rest
  let l = String.trim lhs
  if isIdentTok l then Just l else Nothing

extractIndexAliasTarget :: Set String -> GoExpr -> Maybe String
extractIndexAliasTarget als = case _ of
  GoVar a | Set.member a als -> Just a
  GoRaw { text } ->
    let t = String.trim text
    in case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
      Just inner | Set.member (String.trim inner) als -> Just (String.trim inner)
      _ -> if Set.member t als then Just t else Nothing
  _ -> Nothing

collectToCharArrayAliases :: String -> Array GoExpr -> Set String
collectToCharArrayAliases root rest = pruneInvalid 8 (growCandidates 8 (Set.singleton root))
  where
  -- Step 1: least fixed point of all variables bound from an alias.
  growCandidates fuel aliases
    | fuel <= 0 = aliases
    | otherwise =
        let next = Set.union aliases (collectAliasCandidates aliases rest)
        in if Set.size next == Set.size aliases then aliases
           else growCandidates (fuel - 1) next

  -- Step 2: greatest fixed point pruning any variable with a non-alias mutation.
  pruneInvalid fuel aliases
    | fuel <= 0 = aliases
    | otherwise =
        let next = Set.filter (\v -> v == root || validAliasMutations aliases v rest) aliases
        in if Set.size next == Set.size aliases then aliases
           else pruneInvalid (fuel - 1) next

  collectAliasCandidates aliases = foldl (visit aliases) Set.empty
  visit aliases acc = case _ of
    GoAssign v (GoVar a) | Set.member a aliases && isIdentTok v -> Set.insert v acc
    GoMutate lhs (GoVar a)
      | Set.member a aliases
      , Just v <- parseSliceVarLhs lhs -> Set.insert v acc
    GoRaw { text } | Just { lhs, rhs } <- parseSliceAliasRaw text, Set.member rhs aliases -> Set.insert lhs acc
    GoBlock ss -> foldl (visit aliases) acc ss
    GoIfElse _ y n -> foldl (visit aliases) (foldl (visit aliases) acc y) n
    GoFor _ ss -> foldl (visit aliases) acc ss
    GoForRange _ ss -> foldl (visit aliases) acc ss
    GoFuncBlock _ ss _ -> foldl (visit aliases) acc ss
    GoFuncLit _ ss _ _ -> foldl (visit aliases) acc ss
    _ -> acc

  -- Every mutation to an alias variable must assign another alias variable.
  validAliasMutations allAliases v = Array.all chk
    where
    chk = case _ of
      GoMutate lhs rhs | lhs == v -> case rhs of
        GoVar a -> Set.member a allAliases
        _ -> false
      GoMutate lhs (GoVar a) | parseSliceVarLhs lhs == Just v -> Set.member a allAliases
      GoMutate lhs _ | containsIdent v lhs -> false
      GoAssign lhs _ | lhs == v -> true -- initial alias binding checked above
      GoBlock ss -> Array.all chk ss
      GoIfElse _ y n -> Array.all chk y && Array.all chk n
      GoFor _ ss -> Array.all chk ss
      GoForRange _ ss -> Array.all chk ss
      GoFuncBlock _ ss _ -> Array.all chk ss
      GoFuncLit _ ss _ _ -> Array.all chk ss
      _ -> true

parseRangeOverAlias :: Set String -> String -> Maybe { idxVar :: String, valVar :: String, aliasVar :: String }
parseRangeOverAlias aliases hdr =
  case String.split (Pattern " := range ") (String.trim hdr) of
    [ lhs, rhs ] ->
      let a = String.trim rhs
      in if Set.member a aliases then
           case String.split (Pattern ",") lhs of
             [ iv, vv ] ->
               let iTrim = String.trim iv
                   vTrim = String.trim vv
               in if (iTrim == "_" || isIdentTok iTrim) && isIdentTok vTrim then
                    Just { idxVar: iTrim, valVar: vTrim, aliasVar: a }
                  else Nothing
             _ -> Nothing
         else Nothing
    _ -> Nothing

isRawSafeForAliases :: Set String -> String -> Boolean
isRawSafeForAliases aliases text =
  let
    t = String.trim text
    mentioned = Array.filter (\a -> containsIdent a t) (Array.fromFoldable aliases)
  in
    if Array.null mentioned then true
    else case parseSliceAliasRaw t of
      Just { lhs, rhs } -> Set.member lhs aliases && Set.member rhs aliases
      Nothing ->
        if Array.any (\a -> t == ("_ = " <> a)) mentioned then true
        else
          -- Safe if replacing every `len(<a>)` removes all mentions of all aliases.
          let
            stripped = foldl (\s a -> String.replaceAll (Pattern ("len(" <> a <> ")")) (Replacement "len(__ok)") s) t mentioned
          in
            Array.all (\a -> not (containsIdent a stripped)) mentioned

allSafeToCharArrayStmts :: Set String -> Array GoExpr -> Boolean
allSafeToCharArrayStmts aliases = Array.all (chkStmt aliases)
  where
  chkStmt als = case _ of
    GoAssign v (GoVar a) | Set.member v als && Set.member a als -> true
    GoMutate v (GoVar a) | Set.member v als && Set.member a als -> true
    GoMutate lhs (GoVar a) | Set.member a als, Just v <- parseSliceVarLhs lhs, Set.member v als -> true
    GoMutate "_" (GoVar a) | Set.member a als -> true
    GoMutate lhs rhs ->
      not (Array.any (\a -> containsIdent a lhs) (Array.fromFoldable als))
        && chkExpr als rhs
    GoAssign v rhs ->
      not (Set.member v als) && chkExpr als rhs
    GoRaw { text } -> isRawSafeForAliases als text
    GoBlock ss -> Array.all (chkStmt als) ss
    GoIfElse c y n -> chkExpr als c && Array.all (chkStmt als) y && Array.all (chkStmt als) n
    GoFor _ ss -> Array.all (chkStmt als) ss
    GoForRange hdr ss ->
      case parseRangeOverAlias als hdr of
        Just _ -> Array.all (chkStmt als) ss
        Nothing ->
          not (Array.any (\a -> containsIdent a hdr) (Array.fromFoldable als))
            && Array.all (chkStmt als) ss
    GoReturn e -> chkExpr als e
    other -> chkExpr als other

  chkExpr als = case _ of
    GoCall (GoVar "len") [ GoVar a ] | Set.member a als -> true
    GoIndex target idxExpr | extractIndexAliasTarget als target /= Nothing -> chkExpr als idxExpr
    GoVar v -> not (Set.member v als)
    GoRef (LocalReference v) -> not (Set.member v als)
    GoRaw { text } -> isRawSafeForAliases als text
    GoFuncBlock ps ss _ ->
      let als' = foldl (\s (Tuple p _) -> Set.delete p s) als ps
      in Array.all (chkStmt als') ss
    GoFuncLit ps ss ret _ ->
      let als' = foldl (\s (Tuple p _) -> Set.delete p s) als ps
      in Array.all (chkStmt als') ss && chkExpr als' ret
    other -> allGoExprChildren (chkExpr als) other

rewriteToCharArrayAsciiStmts :: Set String -> String -> Array GoExpr -> Array GoExpr
rewriteToCharArrayAsciiStmts aliases sVar = Array.concatMap (rwStmt aliases)
  where
  rwStmt als = case _ of
    GoAssign v (GoVar a) | Set.member v als && Set.member a als -> []
    GoMutate v (GoVar a) | Set.member v als && Set.member a als -> []
    GoMutate lhs (GoVar a) | Set.member a als, Just v <- parseSliceVarLhs lhs, Set.member v als -> []
    GoMutate "_" (GoVar a) | Set.member a als -> []
    GoRaw { text } ->
      let t = String.trim text
      in case parseSliceAliasRaw t of
        Just { lhs, rhs } | Set.member lhs als && Set.member rhs als -> []
        _ ->
          if Array.any (\a -> t == ("_ = " <> a)) (Array.fromFoldable als) then []
          else [ rawGo (rewriteRawLen als sVar text) ]
    GoBlock ss -> [ GoBlock (Array.concatMap (rwStmt als) ss) ]
    GoIfElse c y n -> [ GoIfElse (rwExpr als c) (Array.concatMap (rwStmt als) y) (Array.concatMap (rwStmt als) n) ]
    GoFor lbl ss -> [ GoFor lbl (Array.concatMap (rwStmt als) ss) ]
    GoForRange hdr ss ->
      case parseRangeOverAlias als hdr of
        Just { idxVar, valVar } ->
          let
            iv = if idxVar == "_" then "__tca_i" else idxVar
            newHdr = iv <> " := 0; " <> iv <> " < len(" <> sVar <> "); " <> iv <> "++"
            bindVal = [ GoAssign valVar (rawGo (sVar <> "[" <> iv <> ":" <> iv <> "+1]")), GoMutate "_" (GoVar valVar) ]
          in [ GoForRange newHdr (bindVal <> Array.concatMap (rwStmt als) ss) ]
        Nothing -> [ GoForRange hdr (Array.concatMap (rwStmt als) ss) ]
    GoAssign v e -> [ GoAssign v (rwExpr als e) ]
    GoMutate lhs e -> [ GoMutate lhs (rwExpr als e) ]
    GoReturn e -> [ GoReturn (rwExpr als e) ]
    other -> [ rwExpr als other ]

  rwExpr als = case _ of
    GoCall (GoVar "len") [ GoVar a ] | Set.member a als ->
      GoCall (GoVar "len") [ GoVar sVar ]
    GoIndex target idxExpr | extractIndexAliasTarget als target /= Nothing ->
      case rwExpr als idxExpr of
        GoVar iv -> rawGo (sVar <> "[" <> iv <> ":" <> iv <> "+1]")
        GoInt k -> rawGo (sVar <> "[" <> show k <> ":" <> show (k + 1) <> "]")
        idx' -> GoCall (GoSelector (GoVar "gopurs_runtime") "ASCIIAt") [ GoVar sVar, idx' ]
    GoRaw { text } -> rawGo (rewriteRawLen als sVar text)
    GoFuncBlock ps ss rt ->
      let als' = foldl (\s (Tuple p _) -> Set.delete p s) als ps
      in GoFuncBlock ps (Array.concatMap (rwStmt als') ss) rt
    GoFuncLit ps ss ret rt ->
      let als' = foldl (\s (Tuple p _) -> Set.delete p s) als ps
      in GoFuncLit ps (Array.concatMap (rwStmt als') ss) (rwExpr als' ret) rt
    other -> mapGoExprChildren (rwExpr als) other

  rewriteRawLen als targetS text =
    foldl (\s a -> String.replaceAll (Pattern ("len(" <> a <> ")")) (Replacement ("len(" <> targetS <> ")")) s) text (Array.fromFoldable als)

countRawBraceDelta :: String -> Int
countRawBraceDelta text = go 0 0
  where
  len = SCU.length text
  go i acc
    | i >= len = acc
    | otherwise = case SCU.charAt i text of
        Just '{' -> go (i + 1) (acc + 1)
        Just '}' -> go (i + 1) (acc - 1)
        _ -> go (i + 1) acc

isBalancedStmts :: Array GoExpr -> Boolean
isBalancedStmts stmts =
  let
    step acc stmt =
      if acc < 0 then acc
      else case stmt of
        GoRaw { text } -> acc + countRawBraceDelta text
        _ -> acc
  in foldl step 0 stmts == 0

collectLabelsInStmts :: Array GoExpr -> Set String
collectLabelsInStmts = foldl go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss -> foldl go (if String.null lbl then acc else Set.insert lbl acc) ss
    GoForRange _ ss -> foldl go acc ss
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoRaw { text } ->
      let t = String.trim text
          mbLbl = case String.stripSuffix (Pattern ": ;") t of
            Just p -> Just p
            Nothing -> String.stripSuffix (Pattern ":") t
      in case mbLbl of
        Just lbl | isIdentTok lbl && lbl /= "default" -> Set.insert lbl acc
        _ -> acc
    _ -> acc

hasGotoToAny :: Set String -> Array GoExpr -> Boolean
hasGotoToAny lbls
  | Set.isEmpty lbls = const false
  | otherwise = Array.any go
  where
  go = case _ of
    GoRaw { text } ->
      Array.any (\lbl -> String.contains (Pattern ("goto " <> lbl)) text) (Array.fromFoldable lbls)
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    _ -> false

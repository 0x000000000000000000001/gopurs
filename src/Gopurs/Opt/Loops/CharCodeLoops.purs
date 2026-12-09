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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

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
  Nothing -> Nothing
  Just (GoRaw cl) | String.trim cl.text == "}" -> Just { defStmts: acc, closeIdx: idx }
  Just (GoRaw o) | String.trim o.text == "{" -> Nothing
  Just s -> takeBracedBlock (idx + 1) (Array.snoc acc s) stmts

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

type RewriteRes a = { value :: a, used :: Set String }

rewriteDecl :: String -> Map String CharCodeCompanion -> Map String String -> GoDecl -> { decl :: GoDecl, used :: Set String }
rewriteDecl ownerTag companions asciiPreds = case _ of
  GoFunctionDecl fn ->
    let r = rewriteExpr ownerTag companions asciiPreds fn.body
    in { decl: GoFunctionDecl (fn { body = r.value }), used: r.used }
  GoCachedValue b ->
    let r = rewriteExpr ownerTag companions asciiPreds b.expression
    in { decl: GoCachedValue (b { expression = r.value }), used: r.used }
  GoInitDecl sym e ->
    let r = rewriteExpr ownerTag companions asciiPreds e
    in { decl: GoInitDecl sym r.value, used: r.used }
  other -> { decl: other, used: Set.empty }

rewriteExpr :: String -> Map String CharCodeCompanion -> Map String String -> GoExpr -> RewriteRes GoExpr
rewriteExpr ownerTag companions asciiPreds = go
  where
  goArr xs = foldl
    (\acc x ->
      let r = go x
      in { value: Array.snoc acc.value r.value, used: Set.union acc.used r.used })
    { value: [], used: Set.empty }
    xs

  goStmts xs = goArr (peelUnconsAsciiStmts ownerTag asciiPreds xs)

  goPairs :: forall k. Array (Tuple k GoExpr) -> RewriteRes (Array (Tuple k GoExpr))
  goPairs xs = foldl
    (\acc (Tuple k v) ->
      let r = go v
      in { value: Array.snoc acc.value (Tuple k r.value), used: Set.union acc.used r.used })
    { value: [], used: Set.empty }
    xs

  go = case _ of
    -- Direct peephole: `gopurs_runtime.CharCode(Call_M_f(arg))` -> `Call_M_f___gopurs_charcode(gopurs_runtime.CharCode(arg))`
    GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode")
      [ GoCall (GoRef (SymbolReference sym)) [ arg ] ]
      | sym.owner == ownerTag ->
          case Map.lookup sym.name companions of
            Just comp ->
              let rArg = go arg
              in
                { value: GoCall (GoRef (SymbolReference comp.compSym))
                    [ GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ rArg.value ] ]
                , used: Set.insert sym.name rArg.used
                }
            Nothing ->
              let rArg = go arg
              in
                { value: GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode")
                    [ GoCall (GoRef (SymbolReference sym)) [ rArg.value ] ]
                , used: rArg.used
                }

    GoForRange header stmts ->
      case tryRewriteCodeUnitLoop ownerTag companions header stmts of
        Just r ->
          let rRecur = case r.value of
                GoForRange h' xs' ->
                  let rr = goStmts xs'
                  in { value: GoForRange h' rr.value, used: Set.union r.used rr.used }
                other -> { value: other, used: r.used }
          in rRecur
        Nothing ->
          let r = goStmts stmts
          in { value: GoForRange header r.value, used: r.used }

    GoFuncBlock ps xs ret ->
      case tryRewriteCountPrefixBlock ownerTag asciiPreds ps xs ret of
        Just rewrittenBlock -> { value: rewrittenBlock, used: Set.empty }
        Nothing ->
          let r = goStmts xs
          in { value: GoFuncBlock ps r.value ret, used: r.used }

    GoBlock xs -> let r = goStmts xs in { value: GoBlock r.value, used: r.used }
    GoReturn e -> let r = go e in { value: GoReturn r.value, used: r.used }
    GoAssign v e -> let r = go e in { value: GoAssign v r.value, used: r.used }
    GoMutate v e -> let r = go e in { value: GoMutate v r.value, used: r.used }
    GoCall f args ->
      let rf = go f
          ra = goArr args
      in { value: GoCall rf.value ra.value, used: Set.union rf.used ra.used }
    GoBinOp op l r ->
      let rl = go l
          rr = go r
      in { value: GoBinOp op rl.value rr.value, used: Set.union rl.used rr.used }
    GoPrefixOp op e -> let r = go e in { value: GoPrefixOp op r.value, used: r.used }
    GoSelector e f -> let r = go e in { value: GoSelector r.value f, used: r.used }
    GoIndex e i ->
      let re = go e
          ri = go i
      in { value: GoIndex re.value ri.value, used: Set.union re.used ri.used }
    GoTypeAssertion e ty -> let r = go e in { value: GoTypeAssertion r.value ty, used: r.used }
    GoBoxStructPointer t e -> let r = go e in { value: GoBoxStructPointer t r.value, used: r.used }
    GoBoxIntArray e -> let r = go e in { value: GoBoxIntArray r.value, used: r.used }
    GoUnboxIntArray e -> let r = go e in { value: GoUnboxIntArray r.value, used: r.used }
    GoFreshFilterArray e -> let r = go e in { value: GoFreshFilterArray r.value, used: r.used }
    GoConstructor t s ts args -> let r = goArr args in { value: GoConstructor t s ts r.value, used: r.used }
    GoConstructorDict t args -> let r = goArr args in { value: GoConstructorDict t r.value, used: r.used }
    GoConstructorAccess e s ts i b -> let r = go e in { value: GoConstructorAccess r.value s ts i b, used: r.used }
    GoStructValue n ts args -> let r = goArr args in { value: GoStructValue n ts r.value, used: r.used }
    GoRecordDict ty ps -> let r = goPairs ps in { value: GoRecordDict ty r.value, used: r.used }
    GoRecordUpdateDict e ps ->
      let re = go e
          rp = goPairs ps
      in { value: GoRecordUpdateDict re.value rp.value, used: Set.union re.used rp.used }
    GoRecordUpdateStatic e n i1 i2 ->
      let re = go e
          r1 = goPairs i1
          r2 = goPairs i2
      in { value: GoRecordUpdateStatic re.value n r1.value r2.value, used: Set.union re.used (Set.union r1.used r2.used) }
    GoRecordUpdateNative ty e ps ->
      let re = go e
          rp = goPairs ps
      in { value: GoRecordUpdateNative ty re.value rp.value, used: Set.union re.used rp.used }
    GoRecordAccess e f -> let r = go e in { value: GoRecordAccess r.value f, used: r.used }
    GoStructAccess e f -> let r = go e in { value: GoStructAccess r.value f, used: r.used }
    GoRecordFieldAccess e f -> let r = go e in { value: GoRecordFieldAccess r.value f, used: r.used }
    GoRecordAccessStatic e i n -> let r = go e in { value: GoRecordAccessStatic r.value i n, used: r.used }
    GoIIFE v rhs body ->
      let rr = go rhs
          rb = go body
      in { value: GoIIFE v rr.value rb.value, used: Set.union rr.used rb.used }
    GoLetRec bs body ->
      let rb = goPairs bs
          rbody = go body
      in { value: GoLetRec rb.value rbody.value, used: Set.union rb.used rbody.used }
    GoBranch bs def ->
      let
        rb = foldl
          (\acc (Tuple c t) ->
            let rc = go c
                rt = go t
            in { value: Array.snoc acc.value (Tuple rc.value rt.value), used: Set.union acc.used (Set.union rc.used rt.used) })
          { value: [], used: Set.empty }
          bs
        rd = go def
      in { value: GoBranch rb.value rd.value, used: Set.union rb.used rd.used }
    GoIfElse c y n ->
      let rc = go c
          ry = goStmts y
          rn = goStmts n
      in { value: GoIfElse rc.value ry.value rn.value, used: Set.union rc.used (Set.union ry.used rn.used) }
    GoFor l xs -> let r = goStmts xs in { value: GoFor l r.value, used: r.used }
    GoFuncLit ps xs ret ty ->
      let rx = goStmts xs
          rr = go ret
      in { value: GoFuncLit ps rx.value rr.value ty, used: Set.union rx.used rr.used }
    other -> { value: other, used: Set.empty }

-- Match standard UTF-16 code-unit decode loop emitted by ArrayIntrinsics (`str_fl_`)
-- and StringOps (`cuMapFold_`), and lower to `int64` decoding via `DecodeCodeUnitInt`
-- when every consumer only needs `CharCode(c)` or `CharCode(f(c))`.
tryRewriteCodeUnitLoop
  :: String
  -> Map String CharCodeCompanion
  -> String
  -> Array GoExpr
  -> Maybe (RewriteRes GoExpr)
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
          rebuildLoop newCore usedSet =
            { value: GoForRange header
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
            , used: usedSet
            }
        -- Case 1: coreStmts uses cVar ONLY via `gopurs_runtime.CharCode(cVar)` (and `_ = cVar`).
        if onlyUsedViaCharCode cVar coreStmts then
          Just (rebuildLoop (replaceCharCodeVar cVar coreStmts) Set.empty)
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
                    in Just (rebuildLoop (Array.cons newCall newRest) (Set.singleton sym.name))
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
    res = checkStmts stmts
  in res.ok && res.sawCharCode
  where
  okEmpty = { ok: true, sawCharCode: false }
  bad = { ok: false, sawCharCode: false }
  combine a b = { ok: a.ok && b.ok, sawCharCode: a.sawCharCode || b.sawCharCode }

  checkStmts xs = foldl (\acc x -> if acc.ok then combine acc (go x) else bad) okEmpty xs

  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar v ]
      | v == targetVar -> { ok: true, sawCharCode: true }
    GoMutate "_" (GoVar v) | v == targetVar -> okEmpty
    GoRaw c ->
      if String.trim c.text == ("_ = " <> targetVar) then okEmpty
      else if mentionsIdent targetVar c.text then bad
      else okEmpty
    GoVar v -> if v == targetVar then bad else okEmpty
    GoAssign v e -> if v == targetVar then bad else go e
    GoMutate v e -> if v == targetVar then bad else go e
    GoBlock xs -> checkStmts xs
    GoReturn e -> go e
    GoCall f args -> combine (go f) (checkStmts args)
    GoBinOp _ l r -> combine (go l) (go r)
    GoPrefixOp _ e -> go e
    GoSelector e _ -> go e
    GoIndex e i -> combine (go e) (go i)
    GoTypeAssertion e _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoConstructor _ _ _ args -> checkStmts args
    GoConstructorDict _ args -> checkStmts args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> checkStmts args
    GoRecordDict _ ps -> checkStmts (map snd ps)
    GoRecordUpdateDict e ps -> combine (go e) (checkStmts (map snd ps))
    GoRecordUpdateStatic e _ i1 i2 -> combine (go e) (combine (checkStmts (map snd i1)) (checkStmts (map snd i2)))
    GoRecordUpdateNative _ e ps -> combine (go e) (checkStmts (map snd ps))
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoIIFE v rhs body -> if v == targetVar then bad else combine (go rhs) (go body)
    GoLetRec bs body ->
      if Array.any (\(Tuple k _) -> k == targetVar) bs then bad
      else combine (checkStmts (map snd bs)) (go body)
    GoBranch bs def ->
      combine (foldl (\acc (Tuple c t) -> combine acc (combine (go c) (go t))) okEmpty bs) (go def)
    GoIfElse c y n -> combine (go c) (combine (checkStmts y) (checkStmts n))
    GoFor _ xs -> checkStmts xs
    GoForRange h xs -> if mentionsIdent targetVar h then bad else checkStmts xs
    GoFuncBlock ps xs _ -> if Array.any (\(Tuple p _) -> p == targetVar) ps then okEmpty else checkStmts xs
    GoFuncLit ps xs ret _ -> if Array.any (\(Tuple p _) -> p == targetVar) ps then okEmpty else combine (checkStmts xs) (go ret)
    _ -> okEmpty

replaceCharCodeVar :: String -> Array GoExpr -> Array GoExpr
replaceCharCodeVar targetVar = goStmts
  where
  goStmts xs = map go xs
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar v ]
      | v == targetVar -> GoVar targetVar
    GoBlock xs -> GoBlock (goStmts xs)
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate v e -> GoMutate v (go e)
    GoCall f args -> GoCall (go f) (goStmts args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoSelector e f -> GoSelector (go e) f
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoBoxStructPointer t e -> GoBoxStructPointer t (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoConstructor t s ts args -> GoConstructor t s ts (goStmts args)
    GoConstructorDict t args -> GoConstructorDict t (goStmts args)
    GoConstructorAccess e s ts i b -> GoConstructorAccess (go e) s ts i b
    GoStructValue n ts args -> GoStructValue n ts (goStmts args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateDict e ps -> GoRecordUpdateDict (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateStatic e n i1 i2 -> GoRecordUpdateStatic (go e) n (map (\(Tuple i v) -> Tuple i (go v)) i1) (map (\(Tuple k v) -> Tuple k (go v)) i2)
    GoRecordUpdateNative ty e ps -> GoRecordUpdateNative ty (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e i n -> GoRecordAccessStatic (go e) i n
    GoIIFE v rhs body -> GoIIFE v (go rhs) (go body)
    GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go body)
    GoBranch bs def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) bs) (go def)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFor l xs -> GoFor l (goStmts xs)
    GoForRange h xs -> GoForRange h (goStmts xs)
    GoFuncBlock ps xs ret -> GoFuncBlock ps (goStmts xs) ret
    GoFuncLit ps xs ret ty -> GoFuncLit ps (goStmts xs) (go ret) ty
    other -> other

-- ============================================================================
-- 3. Variable reference helpers
-- ============================================================================

exprsMentionVar :: String -> Array GoExpr -> Boolean
exprsMentionVar target = Array.any (exprMentionsVar target)

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar target = go
  where
  goArr xs = Array.any go xs
  go = case _ of
    GoVar v -> v == target
    GoRaw c -> mentionsIdent target c.text
    GoBlock xs -> goArr xs
    GoReturn e -> go e
    GoAssign v e -> v == target || go e
    GoMutate v e -> v == target || go e
    GoCall f args -> go f || goArr args
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoSelector e _ -> go e
    GoIndex e i -> go e || go i
    GoTypeAssertion e _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoConstructor _ _ _ args -> goArr args
    GoConstructorDict _ args -> goArr args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> goArr args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateDict e ps -> go e || Array.any (go <<< snd) ps
    GoRecordUpdateStatic e _ i1 i2 -> go e || Array.any (go <<< snd) i1 || Array.any (go <<< snd) i2
    GoRecordUpdateNative _ e ps -> go e || Array.any (go <<< snd) ps
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoIIFE v rhs body -> v == target || go rhs || go body
    GoLetRec bs body -> Array.any (\(Tuple k v) -> k == target || go v) bs || go body
    GoBranch bs def -> Array.any (\(Tuple c t) -> go c || go t) bs || go def
    GoIfElse c y n -> go c || goArr y || goArr n
    GoFor _ xs -> goArr xs
    GoForRange h xs -> mentionsIdent target h || goArr xs
    GoFuncBlock ps xs _ -> not (Array.any (\(Tuple p _) -> p == target) ps) && goArr xs
    GoFuncLit ps xs ret _ -> not (Array.any (\(Tuple p _) -> p == target) ps) && (goArr xs || go ret)
    _ -> false

mentionsIdent :: String -> String -> Boolean
mentionsIdent ident text =
  let
    n = String.length ident
    total = String.length text
    checkAt pos =
      case String.indexOf' (Pattern ident) pos text of
        Nothing -> false
        Just i ->
          let
            leftOk = i == 0 || not (isIdentByte (String.take 1 (String.drop (i - 1) text)))
            rightOk = i + n >= total || not (isIdentByte (String.take 1 (String.drop (i + n) text)))
          in
            if leftOk && rightOk then true
            else checkAt (i + 1)
  in
    if n == 0 then false else checkAt 0

isIdentByte :: String -> Boolean
isIdentByte ch =
  (ch >= "a" && ch <= "z")
    || (ch >= "A" && ch <= "Z")
    || (ch >= "0" && ch <= "9")
    || ch == "_"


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
            && not (mentionsIdent uVar c.text) ->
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
    GoBlock xs -> stmtsContainGotoOrLabel xs
    GoIfElse c y n -> go c || stmtsContainGotoOrLabel y || stmtsContainGotoOrLabel n
    GoFor _ _ -> true
    GoForRange _ xs -> stmtsContainGotoOrLabel xs
    GoCall f args -> go f || Array.any go args
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoFuncBlock _ _ _ -> false -- nested IIFEs have their own label scope
    GoFuncLit _ _ _ _ -> false
    _ -> false

isHeadField :: String -> GoExpr -> Boolean
isHeadField uVar = case _ of
  GoRecordFieldAccess (GoSelector (GoVar v) "V0") "head" -> v == uVar
  _ -> false

isTailField :: String -> GoExpr -> Boolean
isTailField uVar = case _ of
  GoRecordFieldAccess (GoSelector (GoVar v) "V0") "tail" -> v == uVar
  _ -> false

onlyUsesHeadTail :: String -> Array GoExpr -> Boolean
onlyUsesHeadTail uVar = goStmts
  where
  goStmts xs = Array.all go xs
  go e
    | isHeadField uVar e || isTailField uVar e = true
    | otherwise = case e of
        GoMutate "_" (GoVar v) | v == uVar -> true
        GoRaw c ->
          if String.trim c.text == ("_ = " <> uVar) then true
          else not (mentionsIdent uVar c.text)
        GoVar v -> v /= uVar
        GoAssign v rhs -> v /= uVar && go rhs
        GoMutate v rhs -> v /= uVar && go rhs
        GoBlock xs -> goStmts xs
        GoReturn x -> go x
        GoCall f args -> go f && goStmts args
        GoBinOp _ l r -> go l && go r
        GoPrefixOp _ x -> go x
        GoSelector x _ -> go x
        GoIndex x i -> go x && go i
        GoTypeAssertion x _ -> go x
        GoBoxStructPointer _ x -> go x
        GoBoxIntArray x -> go x
        GoUnboxIntArray x -> go x
        GoFreshFilterArray x -> go x
        GoConstructor _ _ _ args -> goStmts args
        GoConstructorDict _ args -> goStmts args
        GoConstructorAccess x _ _ _ _ -> go x
        GoStructValue _ _ args -> goStmts args
        GoRecordDict _ ps -> Array.all (go <<< snd) ps
        GoRecordUpdateDict x ps -> go x && Array.all (go <<< snd) ps
        GoRecordUpdateStatic x _ i1 i2 -> go x && Array.all (go <<< snd) i1 && Array.all (go <<< snd) i2
        GoRecordUpdateNative _ x ps -> go x && Array.all (go <<< snd) ps
        GoRecordAccess x _ -> go x
        GoStructAccess x _ -> go x
        GoRecordFieldAccess x _ -> go x
        GoRecordAccessStatic x _ _ -> go x
        GoIIFE v rhs body -> v /= uVar && go rhs && go body
        GoLetRec bs body -> Array.all (\(Tuple k v) -> k /= uVar && go v) bs && go body
        GoBranch bs def -> Array.all (\(Tuple c t) -> go c && go t) bs && go def
        GoIfElse c y n -> go c && goStmts y && goStmts n
        GoFor _ xs -> goStmts xs
        GoForRange h xs -> not (mentionsIdent uVar h) && goStmts xs
        GoFuncBlock ps xs _ -> Array.any (\(Tuple p _) -> p == uVar) ps || goStmts xs
        GoFuncLit ps xs ret _ -> Array.any (\(Tuple p _) -> p == uVar) ps || (goStmts xs && go ret)
        _ -> true

rewriteUnconsAscii :: String -> Map String String -> String -> String -> String -> Array GoExpr -> Array GoExpr
rewriteUnconsAscii ownerTag asciiPreds uVar ubVar utailVar = goStmts
  where
  goStmts xs = map go xs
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
        GoBlock xs -> GoBlock (goStmts xs)
        GoReturn x -> GoReturn (go x)
        GoAssign v x -> GoAssign v (go x)
        GoMutate v x -> GoMutate v (go x)
        GoCall f args -> GoCall (go f) (goStmts args)
        GoBinOp op l r -> GoBinOp op (go l) (go r)
        GoPrefixOp op x -> GoPrefixOp op (go x)
        GoSelector x f -> GoSelector (go x) f
        GoIndex x i -> GoIndex (go x) (go i)
        GoTypeAssertion x ty -> GoTypeAssertion (go x) ty
        GoBoxStructPointer t x -> GoBoxStructPointer t (go x)
        GoBoxIntArray x -> GoBoxIntArray (go x)
        GoUnboxIntArray x -> GoUnboxIntArray (go x)
        GoFreshFilterArray x -> GoFreshFilterArray (go x)
        GoConstructor t s ts args -> GoConstructor t s ts (goStmts args)
        GoConstructorDict t args -> GoConstructorDict t (goStmts args)
        GoConstructorAccess x s ts i b -> GoConstructorAccess (go x) s ts i b
        GoStructValue n ts args -> GoStructValue n ts (goStmts args)
        GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordUpdateDict x ps -> GoRecordUpdateDict (go x) (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordUpdateStatic x n i1 i2 -> GoRecordUpdateStatic (go x) n (map (\(Tuple i v) -> Tuple i (go v)) i1) (map (\(Tuple k v) -> Tuple k (go v)) i2)
        GoRecordUpdateNative ty x ps -> GoRecordUpdateNative ty (go x) (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordAccess x f -> GoRecordAccess (go x) f
        GoStructAccess x f -> GoStructAccess (go x) f
        GoRecordFieldAccess x f -> GoRecordFieldAccess (go x) f
        GoRecordAccessStatic x i n -> GoRecordAccessStatic (go x) i n
        GoIIFE v rhs body -> GoIIFE v (go rhs) (go body)
        GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go body)
        GoBranch bs def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) bs) (go def)
        GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
        GoFor l xs -> GoFor l (goStmts xs)
        GoForRange h xs -> GoForRange h (goStmts xs)
        GoFuncBlock ps xs ret -> GoFuncBlock ps (goStmts xs) ret
        GoFuncLit ps xs ret ty -> GoFuncLit ps (goStmts xs) (go ret) ty
        other -> other

replaceHeadTail :: String -> String -> String -> Array GoExpr -> Array GoExpr
replaceHeadTail uVar headVar tailVar = goStmts
  where
  goStmts xs = map go xs
  go e
    | isHeadField uVar e = GoVar headVar
    | isTailField uVar e = GoVar tailVar
    | otherwise = case e of
        GoBlock xs -> GoBlock (goStmts xs)
        GoReturn x -> GoReturn (go x)
        GoAssign v x -> GoAssign v (go x)
        GoMutate v x -> GoMutate v (go x)
        GoCall f args -> GoCall (go f) (goStmts args)
        GoBinOp op l r -> GoBinOp op (go l) (go r)
        GoPrefixOp op x -> GoPrefixOp op (go x)
        GoSelector x f -> GoSelector (go x) f
        GoIndex x i -> GoIndex (go x) (go i)
        GoTypeAssertion x ty -> GoTypeAssertion (go x) ty
        GoBoxStructPointer t x -> GoBoxStructPointer t (go x)
        GoBoxIntArray x -> GoBoxIntArray (go x)
        GoUnboxIntArray x -> GoUnboxIntArray (go x)
        GoFreshFilterArray x -> GoFreshFilterArray (go x)
        GoConstructor t s ts args -> GoConstructor t s ts (goStmts args)
        GoConstructorDict t args -> GoConstructorDict t (goStmts args)
        GoConstructorAccess x s ts i b -> GoConstructorAccess (go x) s ts i b
        GoStructValue n ts args -> GoStructValue n ts (goStmts args)
        GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordUpdateDict x ps -> GoRecordUpdateDict (go x) (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordUpdateStatic x n i1 i2 -> GoRecordUpdateStatic (go x) n (map (\(Tuple i v) -> Tuple i (go v)) i1) (map (\(Tuple k v) -> Tuple k (go v)) i2)
        GoRecordUpdateNative ty x ps -> GoRecordUpdateNative ty (go x) (map (\(Tuple k v) -> Tuple k (go v)) ps)
        GoRecordAccess x f -> GoRecordAccess (go x) f
        GoStructAccess x f -> GoStructAccess (go x) f
        GoRecordFieldAccess x f -> GoRecordFieldAccess (go x) f
        GoRecordAccessStatic x i n -> GoRecordAccessStatic (go x) i n
        GoIIFE v rhs body -> GoIIFE v (go rhs) (go body)
        GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go body)
        GoBranch bs def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) bs) (go def)
        GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
        GoFor l xs -> GoFor l (goStmts xs)
        GoForRange h xs -> GoForRange h (goStmts xs)
        GoFuncBlock ps xs ret -> GoFuncBlock ps (goStmts xs) ret
        GoFuncLit ps xs ret ty -> GoFuncLit ps (goStmts xs) (go ret) ty
        other -> other

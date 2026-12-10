module Gopurs.Opt.Linear.OwnedListLoops.AsciiHoist.CallerSplit
  ( CallerAsciiTarget
  , collectAllMutateRhs
  , isAsciiSlicePreservingBody
  , rewriteCallerAsciiSplit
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
import Data.String.CodeUnits as CodeUnits
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)

type CallerAsciiTarget =
  { asciiSym :: GoSymbol
  , arity :: Int
  , hoistParamIndices :: Array Int
  , hoistParams :: Array String
  }

type CallerAsciiState =
  { knownStrs :: Set String
  , knownSlices :: Set String
  , knownMaybes :: Set String
  , used :: Set String
  }

type CallerRewriteCtx =
  { targets :: Map String CallerAsciiTarget
  , asciiSliceTargets :: Set String
  , allMutates :: Map String (Array GoExpr)
  }

type CallerExprResult =
  { st :: CallerAsciiState
  , expr :: GoExpr
  }

type CallerStmtsResult =
  { st :: CallerAsciiState
  , stmts :: Array GoExpr
  }

type CallerExprsResult =
  { st :: CallerAsciiState
  , exprs :: Array GoExpr
  }

collectAllMutateRhs :: GoExpr -> Map String (Array GoExpr)
collectAllMutateRhs = go Map.empty
  where
  goMany :: Map String (Array GoExpr) -> Array GoExpr -> Map String (Array GoExpr)
  goMany acc xs = foldl go acc xs

  go :: Map String (Array GoExpr) -> GoExpr -> Map String (Array GoExpr)
  go acc = case _ of
    GoMutate dst rhs ->
      let
        acc1 =
          if dst /= "_" && String.indexOf (Pattern "var ") dst /= Just 0 then
            Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) dst acc
          else acc
      in go acc1 rhs
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc

isAsciiStringLit :: String -> Boolean
isAsciiStringLit s = Array.all (\ch -> Char.toCharCode ch < 128) (CodeUnits.toCharArray s)

-- | Conservatively prove that a `[]string`-returning ASCII companion can only
-- | produce ASCII strings whenever its hoisted string parameters are ASCII
-- | (and any `[]string` scratch buffer parameter starts empty).
isAsciiSlicePreservingBody
  :: Array (Tuple String GoType)
  -> Array String
  -> GoType
  -> GoExpr
  -> Boolean
isAsciiSlicePreservingBody params hoistParams result body
  | result /= TypeNativeArray TypeString = false
  | otherwise =
      let
        hoistSet = Set.fromFoldable hoistParams
        sliceParams = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple p ty) -> if ty == TypeNativeArray TypeString then Just p else Nothing)
          params
        paramsOk = Array.all
          (\(Tuple p ty) -> case ty of
            TypeString -> Set.member p hoistSet
            TypeNativeArray TypeString -> true
            TypeInt64 -> true
            TypeBool -> true
            TypeFloat64 -> true
            _ -> false)
          params
      in paramsOk && checkExpr sliceParams body
  where
  allowedRtFn = case _ of
    "AppendGrow" -> true
    "ArraySnoc" -> true
    "ArraySnocString" -> true
    "ArraySnocTyped" -> true
    "ConcatString" -> true
    "SpanOrBytesToString" -> true
    "AppendStr" -> true
    "SliceTakeASCII" -> true
    "SliceDropASCII" -> true
    "SliceRangeASCII" -> true
    "StringTakeCU" -> true
    "StringDropCU" -> true
    "StringSliceCU" -> true
    "StringLengthCU" -> true
    "IntAdd" -> true
    "IntSub" -> true
    "IntMul" -> true
    "IntDiv" -> true
    "IntMod" -> true
    "IntModPos64" -> true
    "IntNegate" -> true
    _ -> false

  allowedBuiltin = case _ of
    "append" -> true
    "len" -> true
    "byte" -> true
    "int" -> true
    "int64" -> true
    "int32" -> true
    "uint64" -> true
    _ -> false

  rawSafe text =
    isAsciiStringLit text
      && not (String.contains (Pattern "StringCharAtCU") text)
      && not (String.contains (Pattern "StringFromCharCode") text)
      && not (String.contains (Pattern "BytesToString") text)

  checkExpr sliceParams = go
    where
    go = case _ of
      GoString lit -> isAsciiStringLit lit
      GoRaw { text } -> rawSafe text
      GoIndex (GoVar arr) _ | Set.member arr sliceParams -> false
      GoIndex e i -> go e && go i
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
        allowedRtFn fn && Array.all go args
      GoCall (GoRef (SymbolReference sym)) args
        | sym.name == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") sym.name == Just 0 ->
            Array.all go args
      GoCall (GoVar fn) args ->
        allowedBuiltin fn && Array.all go args
      GoCall _ _ -> false
      GoBlock ss -> Array.all go ss
      GoFor _ ss -> Array.all go ss
      GoForRange h ss -> rawSafe h && Array.all go ss
      GoIfElse c y n -> go c && Array.all go y && Array.all go n
      GoAssign _ e -> go e
      GoMutate _ e -> go e
      GoReturn e -> go e
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoSelector e _ -> go e
      GoStructAccess e _ -> go e
      GoStructValue _ _ args -> Array.all go args
      GoTypeAssertion e _ -> go e
      GoFuncBlock _ ss _ -> Array.all go ss
      GoFuncLit _ ss r _ -> Array.all go ss && go r
      GoIIFE _ b e -> go b && go e
      GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
      _ -> true

-- | For a function with an immutable `string` parameter that splits/iterates
-- | it and passes derived substrings (or elements of ASCII-slice-preserving
-- | helpers) into `asciiTargets`, rewrite those calls to `___gopurs_ascii`
-- | companions under a single entry `StringIsASCIIFast(param)` check.
rewriteCallerAsciiSplit
  :: Map String CallerAsciiTarget
  -> Set String
  -> Array (Tuple String GoType)
  -> GoExpr
  -> Maybe { param :: String, fastBody :: GoExpr, used :: Set String }
rewriteCallerAsciiSplit targets asciiSliceTargets params body =
  let
    allMutates = collectAllMutateRhs body
    mutated = Map.keys allMutates
    immStrParams = Array.mapMaybe
      (\(Tuple p ty) -> case ty of
        TypeString | p /= "_" && not (Set.member p mutated) -> Just p
        _ -> Nothing)
      params
    ctx :: CallerRewriteCtx
    ctx = { targets, asciiSliceTargets, allMutates }
  in
    Array.findMap (tryCallerAsciiParam ctx body) immStrParams

tryCallerAsciiParam
  :: CallerRewriteCtx
  -> GoExpr
  -> String
  -> Maybe { param :: String, fastBody :: GoExpr, used :: Set String }
tryCallerAsciiParam ctx body param =
  let
    initSt :: CallerAsciiState
    initSt =
      { knownStrs: Set.singleton param
      , knownSlices: Set.empty
      , knownMaybes: Set.empty
      , used: Set.empty
      }
    res = rewriteCallerAsciiExpr ctx initSt body
  in
    if Set.isEmpty res.st.used then Nothing
    else Just { param, fastBody: res.expr, used: res.st.used }

isFreshEmptySliceArg :: GoExpr -> Boolean
isFreshEmptySliceArg = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in String.stripSuffix (Pattern "[:0]") t /= Nothing || t == "[]string{}"
  _ -> false

isSplitRemStep :: String -> GoExpr -> Boolean
isSplitRemStep remVar = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in String.indexOf (Pattern (remVar <> "[")) t == Just 0
      && String.stripSuffix (Pattern ":]") t /= Nothing
  _ -> false

isSplitElemAssign :: String -> GoExpr -> Boolean
isSplitElemAssign remVar = case _ of
  GoVar v -> v == remVar
  GoRaw { text } ->
    let t = String.trim text
    in String.indexOf (Pattern (remVar <> "[:")) t == Just 0
      && String.stripSuffix (Pattern "]") t /= Nothing
  _ -> false

isAsciiZeroExpr :: GoExpr -> Boolean
isAsciiZeroExpr = case _ of
  GoString lit -> isAsciiStringLit lit
  GoRaw { text } -> String.trim text == "\"\""
  _ -> false

isAsciiValueExpr :: CallerAsciiState -> GoExpr -> Boolean
isAsciiValueExpr st = case _ of
  GoString lit -> isAsciiStringLit lit
  GoRaw { text } | String.trim text == "\"\"" -> true
  GoVar v -> Set.member v st.knownStrs
  GoIndex (GoVar arr) _ -> Set.member arr st.knownSlices
  GoSelector (GoVar m) "V0" -> Set.member m st.knownMaybes
  GoStructAccess (GoVar m) "V0" -> Set.member m st.knownMaybes
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, sExpr ]
    | fn == "SliceTakeASCII" || fn == "SliceDropASCII" || fn == "StringTakeCU" || fn == "StringDropCU" ->
        isAsciiValueExpr st sExpr
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, _, sExpr ]
    | fn == "SliceRangeASCII" || fn == "StringSliceCU" ->
        isAsciiValueExpr st sExpr
  _ -> false

allWritesAscii :: Map String (Array GoExpr) -> CallerAsciiState -> String -> Boolean
allWritesAscii allMutates st v =
  case Map.lookup v allMutates of
    Just ws | not (Array.null ws) -> Array.all (isAsciiValueExpr st) ws
    _ -> false

allWritesSplitRem :: Map String (Array GoExpr) -> String -> Boolean
allWritesSplitRem allMutates remVar =
  case Map.lookup remVar allMutates of
    Just ws -> Array.all (isSplitRemStep remVar) ws
    Nothing -> true

matchWarmup :: Set String -> GoExpr -> Boolean
matchWarmup remSet = case _ of
  GoIfElse (GoRaw { text: condTxt }) [ GoMutate "_" (GoCall (GoSelector (GoVar "gopurs_runtime") "StringIsASCII") [ GoVar rVar ]) ] []
    | Set.member rVar remSet && String.trim condTxt == ("len(" <> rVar <> ") >= 256") -> true
  _ -> false

matchSplitHeader :: CallerAsciiState -> Array GoExpr -> Maybe { elemVar :: String, remVar :: String }
matchSplitHeader st stmts = case Array.index stmts 0, Array.index stmts 1 of
  Just (GoRaw { text: declTxt }),
  Just (GoIfElse (GoRaw { text: condTxt })
    [ GoMutate e1 rhs1, GoMutate r1 rhsRem ]
    [ GoMutate e2 rhs2, GoMutate _ (GoRaw { text: "false" }) ])
    | Just elemVar <- String.stripPrefix (Pattern "var ") (String.trim declTxt) >>= String.stripSuffix (Pattern " string")
    , e1 == elemVar && e2 == elemVar
    , Set.member r1 st.knownStrs
    , String.contains (Pattern ("StringIndex(" <> r1 <> ", ")) condTxt
    , isSplitElemAssign r1 rhs1
    , isSplitElemAssign r1 rhs2
    , isSplitRemStep r1 rhsRem ->
        Just { elemVar, remVar: r1 }
  _, _ -> Nothing

-- | Ensure a split loop's elemVar/remVar are only mutated in the recognized split header.
splitVarsClean :: Map String (Array GoExpr) -> String -> String -> Boolean
splitVarsClean allMutates elemVar remVar =
  let
    elemOk = case Map.lookup elemVar allMutates of
      Just ws -> Array.all (isSplitElemAssign remVar) ws
      Nothing -> false
    remOk = case Map.lookup remVar allMutates of
      Just ws -> Array.all (isSplitRemStep remVar) ws
      Nothing -> false
  in elemOk && remOk

advanceCallerAsciiStmt :: CallerRewriteCtx -> CallerAsciiState -> GoExpr -> CallerAsciiState
advanceCallerAsciiStmt ctx st stmt = case stmt of
  GoAssign k (GoVar src) ->
    let
      ks = if Set.member src st.knownStrs && not (Map.member k ctx.allMutates && not (allWritesSplitRem ctx.allMutates k)) then Set.insert k st.knownStrs else Set.delete k st.knownStrs
      ksl = if Set.member src st.knownSlices && not (Map.member k ctx.allMutates) then Set.insert k st.knownSlices else Set.delete k st.knownSlices
      km = if Set.member src st.knownMaybes && not (Map.member k ctx.allMutates) then Set.insert k st.knownMaybes else Set.delete k st.knownMaybes
    in st { knownStrs = ks, knownSlices = ksl, knownMaybes = km }
  GoAssign k (GoCall (GoRef (SymbolReference sym)) args) ->
    let
      isAsciiSplit =
        sym.name == "Data_String_Common_Split"
          && not (Map.member k ctx.allMutates)
          && case args of
            [ _, srcExpr ] -> isAsciiValueExpr st srcExpr
            _ -> false
      origName = fromMaybe sym.name (String.stripSuffix (Pattern "___gopurs_ascii") sym.name)
      isAsciiSliceCall =
        String.stripSuffix (Pattern "___gopurs_ascii") sym.name /= Nothing
          && Set.member origName ctx.asciiSliceTargets
          && not (Map.member k ctx.allMutates)
          && Array.all (\a -> case a of
              GoRaw { text } | String.contains (Pattern "[:") text -> isFreshEmptySliceArg a
              _ -> true) args
    in
      if isAsciiSplit || isAsciiSliceCall then
        st { knownSlices = Set.insert k st.knownSlices, knownStrs = Set.delete k st.knownStrs, knownMaybes = Set.delete k st.knownMaybes }
      else
        st { knownStrs = Set.delete k st.knownStrs, knownSlices = Set.delete k st.knownSlices, knownMaybes = Set.delete k st.knownMaybes }
  GoAssign k (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoVar src ])
    | Set.member src st.knownSlices && not (Map.member k ctx.allMutates) ->
        st { knownSlices = Set.insert k st.knownSlices }
  GoAssign res (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ zeroExpr, GoRaw { text: "false" } ])
    | isAsciiZeroExpr zeroExpr ->
        let
          maybesOk = case Map.lookup res ctx.allMutates of
            Nothing -> true
            Just ws -> Array.all (\w -> case w of
              GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoIndex (GoVar arr) _, GoRaw { text: "true" } ] ->
                Set.member arr st.knownSlices
              _ -> false) ws
        in if maybesOk then st { knownMaybes = Set.insert res st.knownMaybes } else st
  GoAssign k _ ->
    st { knownStrs = Set.delete k st.knownStrs, knownSlices = Set.delete k st.knownSlices, knownMaybes = Set.delete k st.knownMaybes }
  GoRaw { text } ->
    case String.stripPrefix (Pattern "var ") (String.trim text) >>= String.stripSuffix (Pattern " string") of
      Just v | not (String.contains (Pattern " ") v) && allWritesAscii ctx.allMutates st v ->
        st { knownStrs = Set.insert v st.knownStrs }
      _ -> st
  _ -> st

dropShadowedCallerParams :: Array (Tuple String GoType) -> CallerAsciiState -> CallerAsciiState
dropShadowedCallerParams ps st =
  foldl
    (\s (Tuple p _) ->
      s
        { knownStrs = Set.delete p s.knownStrs
        , knownSlices = Set.delete p s.knownSlices
        , knownMaybes = Set.delete p s.knownMaybes
        })
    st
    ps

rewriteCallerAsciiStmts :: CallerRewriteCtx -> CallerAsciiState -> Array GoExpr -> CallerStmtsResult
rewriteCallerAsciiStmts ctx st0 ss =
  foldl
    (\acc stmt ->
      if matchWarmup acc.st.knownStrs stmt then acc
      else
        let
          r = rewriteCallerAsciiExpr ctx acc.st stmt
          st1 = advanceCallerAsciiStmt ctx r.st r.expr
        in { st: st1, stmts: Array.snoc acc.stmts r.expr })
    { st: st0, stmts: [] }
    ss

rewriteCallerAsciiExprs :: CallerRewriteCtx -> CallerAsciiState -> Array GoExpr -> CallerExprsResult
rewriteCallerAsciiExprs ctx st0 exprs =
  foldl
    (\acc e ->
      let r = rewriteCallerAsciiExpr ctx acc.st e
      in { st: r.st, exprs: Array.snoc acc.exprs r.expr })
    { st: st0, exprs: [] }
    exprs

rewriteCallerAsciiProps
  :: CallerRewriteCtx
  -> CallerAsciiState
  -> Array (Tuple String GoExpr)
  -> { st :: CallerAsciiState, ps :: Array (Tuple String GoExpr) }
rewriteCallerAsciiProps ctx st0 ps =
  foldl
    (\acc (Tuple k v) ->
      let rv = rewriteCallerAsciiExpr ctx acc.st v
      in { st: rv.st, ps: Array.snoc acc.ps (Tuple k rv.expr) })
    { st: st0, ps: [] }
    ps

rewriteCallerAsciiExpr :: CallerRewriteCtx -> CallerAsciiState -> GoExpr -> CallerExprResult
rewriteCallerAsciiExpr ctx st expr = case expr of
  GoCall (GoRef (SymbolReference sym)) args ->
    let ra = rewriteCallerAsciiExprs ctx st args
    in case Map.lookup sym.name ctx.targets of
      Just tgt | Array.length ra.exprs == tgt.arity ->
        let
          allOk = Array.all
            (\idx -> case Array.index ra.exprs idx of
              Just arg -> isAsciiValueExpr ra.st arg
              Nothing -> false)
            tgt.hoistParamIndices
        in if allOk then
            { st: ra.st { used = Set.insert sym.name ra.st.used }
            , expr: GoCall (GoRef (SymbolReference tgt.asciiSym)) ra.exprs
            }
          else
            { st: ra.st, expr: GoCall (GoRef (SymbolReference sym)) ra.exprs }
      _ -> { st: ra.st, expr: GoCall (GoRef (SymbolReference sym)) ra.exprs }
  GoForRange hdr ss ->
    let
      rangeElem = case String.split (Pattern " := range ") (String.trim hdr) of
        [ lhsPart, arrPart ] | Set.member (String.trim arrPart) st.knownSlices ->
          case String.split (Pattern ",") lhsPart of
            [ _, elemPart ] ->
              let ev = String.trim elemPart
              in if ev /= "" && ev /= "_" && not (Map.member ev ctx.allMutates) then Just ev else Nothing
            _ -> Nothing
        _ -> Nothing
      stIn0 = case rangeElem of
        Just ev -> st { knownStrs = Set.insert ev st.knownStrs }
        Nothing -> st
      stIn = case matchSplitHeader stIn0 ss of
        Just { elemVar, remVar } | splitVarsClean ctx.allMutates elemVar remVar ->
          stIn0 { knownStrs = Set.insert elemVar stIn0.knownStrs }
        _ -> stIn0
      r = rewriteCallerAsciiStmts ctx stIn ss
    in { st: st { used = Set.union st.used r.st.used }, expr: GoForRange hdr r.stmts }
  GoFor lbl ss ->
    let r = rewriteCallerAsciiStmts ctx st ss
    in { st: st { used = Set.union st.used r.st.used }, expr: GoFor lbl r.stmts }
  GoBlock ss ->
    let r = rewriteCallerAsciiStmts ctx st ss
    in { st: r.st, expr: GoBlock r.stmts }
  GoIfElse c y n ->
    let
      rc = rewriteCallerAsciiExpr ctx st c
      ry = rewriteCallerAsciiStmts ctx rc.st y
      rn = rewriteCallerAsciiStmts ctx rc.st n
    in { st: rc.st { used = Set.union ry.st.used rn.st.used }, expr: GoIfElse rc.expr ry.stmts rn.stmts }
  GoAssign k e -> wrap1 (GoAssign k) e
  GoMutate k e -> wrap1 (GoMutate k) e
  GoReturn e -> wrap1 GoReturn e
  GoCall fn args ->
    let
      rf = rewriteCallerAsciiExpr ctx st fn
      ra = rewriteCallerAsciiExprs ctx rf.st args
    in { st: ra.st, expr: GoCall rf.expr ra.exprs }
  GoTypeApply fn tys -> wrap1 (\f -> GoTypeApply f tys) fn
  GoSelector e f -> wrap1 (\x -> GoSelector x f) e
  GoFuncBlock ps ss rt ->
    let
      st' = dropShadowedCallerParams ps st
      r = rewriteCallerAsciiStmts ctx st' ss
    in { st: st { used = Set.union st.used r.st.used }, expr: GoFuncBlock ps r.stmts rt }
  GoFuncLit ps ss ret rt ->
    let
      st' = dropShadowedCallerParams ps st
      rb = rewriteCallerAsciiStmts ctx st' ss
      rr = rewriteCallerAsciiExpr ctx rb.st ret
    in { st: st { used = Set.union st.used rr.st.used }, expr: GoFuncLit ps rb.stmts rr.expr rt }
  GoBinOp op l r ->
    let
      rl = rewriteCallerAsciiExpr ctx st l
      rr = rewriteCallerAsciiExpr ctx rl.st r
    in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e -> wrap1 (GoPrefixOp op) e
  GoStructValue n tys args ->
    let res = rewriteCallerAsciiExprs ctx st args
    in { st: res.st, expr: GoStructValue n tys res.exprs }
  GoConstructor t s tys args ->
    let res = rewriteCallerAsciiExprs ctx st args
    in { st: res.st, expr: GoConstructor t s tys res.exprs }
  GoBoxStructPointer h e -> wrap1 (GoBoxStructPointer h) e
  GoRecordDict ty ps ->
    let res = rewriteCallerAsciiProps ctx st ps
    in { st: res.st, expr: GoRecordDict ty res.ps }
  GoRecordUpdateNative ty o ps ->
    let
      ro = rewriteCallerAsciiExpr ctx st o
      rp = rewriteCallerAsciiProps ctx ro.st ps
    in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
  GoIndex e i ->
    let
      re = rewriteCallerAsciiExpr ctx st e
      ri = rewriteCallerAsciiExpr ctx re.st i
    in { st: ri.st, expr: GoIndex re.expr ri.expr }
  other -> { st, expr: other }
  where
  wrap1 :: (GoExpr -> GoExpr) -> GoExpr -> CallerExprResult
  wrap1 mk e =
    let res = rewriteCallerAsciiExpr ctx st e
    in { st: res.st, expr: mk res.expr }

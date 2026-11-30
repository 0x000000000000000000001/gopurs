module Gopurs.StringOps
  ( emit
  , asciiCharPredWorker
  , fuseCountPrefixLet
  , emitSplitLength
  , emitConcatChain
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Int.Bits as Bits
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.CallAnalysis (collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.CodegenState (FunctionInfo)
import Gopurs.ExprAnalysis (unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitToCharCode translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitDrop translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitTakeCU translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitTakeCP translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitCharAt translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitUncons translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitCountPrefix translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitRegexMatchWhole translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitRegexReplace translate context nextId fn args of
                    Just r -> Just r
                    Nothing -> case emitRegexTest translate context nextId fn args of
                      Just r -> Just r
                      Nothing -> emitLength translate context nextId fn args

emitSplitLength :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitSplitLength translate context@{ codegenStateRef, modNameStr } nextId expr = do
  let Tuple fn spine = collectGoSpine expr
  guard (named "Data.String.Common" "split" fn)
  Tuple sepArg sArg <- case getGoSpineArgs spine of
    [ sep, s ] -> Just (Tuple sep s)
    _ -> Nothing
  let
    rSep = translate (childContext context (Just String)) nextId sepArg
    rS = translate (childContext context (Just String)) rSep.nextId sArg
    sepStr = coerceGoExpr codegenStateRef modNameStr rSep.expr rSep.exprType TypeString
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
  pure
    { stmts: rSep.stmts <> rS.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringSplitLength") [ sepStr, sStr ]
    , exprType: TypeInt64
    , nextId: rS.nextId
    }

emitConcatChain :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitConcatChain translate context@{ codegenStateRef, modNameStr } nextId e1 e2 =
  let
    parts = collectParts e1 <> collectParts e2
  in
    if Array.length parts < 3 then Nothing
    else
      let
        translated = foldl
          (\acc p ->
            let r = translate (childContext context (Just String)) acc.nextId p
                s = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeString
            in { stmts: acc.stmts <> r.stmts, exprs: Array.snoc acc.exprs s, nextId: r.nextId }
          )
          { stmts: StmtEmpty, exprs: [], nextId }
          parts
        combine xs = case xs of
          [ a ] -> a
          [ a, b ] -> GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString") [ a, b ]
          [ a, b, c ] -> GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString3") [ a, b, c ]
          [ a, b, c, d ] -> GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString4") [ a, b, c, d ]
          _ ->
            let
              chunk = Array.take 4 xs
              rest = Array.drop 4 xs
              headExpr = combine chunk
            in
              combine (Array.cons headExpr rest)
      in
        Just
          { stmts: translated.stmts
          , expr: combine translated.exprs
          , exprType: TypeString
          , nextId: translated.nextId
          }
  where
  collectParts expr = case unwrapTcoExpr expr of
    PrimOp (Op2 OpStringAppend l r) -> collectParts l <> collectParts r
    _ -> [ expr ]

emitTakeCP :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitTakeCP translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodePoints" "take" fn)
  Tuple nArg sArg <- case args of
    [ n, s ] -> Just (Tuple n s)
    _ -> Nothing
  let
    rn = translate (childContext context (Just Int)) nextId nArg
    rs = translate (childContext context (Just String)) rn.nextId sArg
    rFn = translate (childContext context Nothing) rs.nextId fn
    nInt = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    fnBox = coerceGoExpr codegenStateRef modNameStr rFn.expr rFn.exprType TypeValue
    call = GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ]
      [ rawGo "_res, _ok := gopurs_runtime.StringTakeCPFast(_n, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoVar "_res") ]
          [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ fnBox, GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_n" ], GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
      ] TypeString) [ nInt, sStr ]
  pure
    { stmts: rn.stmts <> rs.stmts <> rFn.stmts
    , expr: call
    , exprType: TypeString
    , nextId: rFn.nextId
    }

emitRegexReplace :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRegexReplace translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.Regex" "replace" fn)
  { reArg, replArg, sArg } <- case args of
    [ re, repl, s ] -> Just { reArg: re, replArg: repl, sArg: s }
    _ -> Nothing
  let
    rRe = translate (childContext context Nothing) nextId reArg
    rRepl = translate (childContext context (Just String)) rRe.nextId replArg
    rS = translate (childContext context (Just String)) rRepl.nextId sArg
    rFn = translate (childContext context Nothing) rS.nextId fn
    reBox = coerceGoExpr codegenStateRef modNameStr rRe.expr rRe.exprType TypeValue
    replStr = coerceGoExpr codegenStateRef modNameStr rRepl.expr rRepl.exprType TypeString
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
    fnBox = coerceGoExpr codegenStateRef modNameStr rFn.expr rFn.exprType TypeValue
    call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_repl" TypeString, Tuple "_s" TypeString ]
      [ rawGo "_res, _ok := gopurs_runtime.RegexReplace(_re, _repl, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoVar "_res") ]
          [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
              [ fnBox, GoVar "_re", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_repl" ], GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
      ] TypeString) [ reBox, replStr, sStr ]
  pure
    { stmts: rRe.stmts <> rRepl.stmts <> rS.stmts <> rFn.stmts
    , expr: call
    , exprType: TypeString
    , nextId: rFn.nextId
    }

emitRegexTest :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRegexTest translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.Regex" "test" fn)
  Tuple reArg sArg <- case args of
    [ re, s ] -> Just (Tuple re s)
    _ -> Nothing
  let
    rRe = translate (childContext context Nothing) nextId reArg
    rS = translate (childContext context (Just String)) rRe.nextId sArg
    rFn = translate (childContext context Nothing) rS.nextId fn
    reBox = coerceGoExpr codegenStateRef modNameStr rRe.expr rRe.exprType TypeValue
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
    fnBox = coerceGoExpr codegenStateRef modNameStr rFn.expr rFn.exprType TypeValue
    call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_s" TypeString ]
      [ rawGo "_res, _ok := gopurs_runtime.RegexTest(_re, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoVar "_res") ]
          [ GoReturn (GoBinOp "!=" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ fnBox, GoVar "_re", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "IntVal") (GoInt 0)) ]
      ] TypeBool) [ reBox, sStr ]
  pure
    { stmts: rRe.stmts <> rS.stmts <> rFn.stmts
    , expr: call
    , exprType: TypeBool
    , nextId: rFn.nextId
    }

emitRegexMatchWhole :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRegexMatchWhole translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.Regex" "matchWholeImpl" fn)
  Tuple reArg sArg <- case args of
    [ r, s ] -> Just (Tuple r s)
    _ -> Nothing
  let
    rRe = translate (childContext context Nothing) nextId reArg
    rS = translate (childContext context (Just String)) rRe.nextId sArg
    rFn = translate (childContext context Nothing) rS.nextId fn
    reBox = coerceGoExpr codegenStateRef modNameStr rRe.expr rRe.exprType TypeValue
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
    fnBox = coerceGoExpr codegenStateRef modNameStr rFn.expr rFn.exprType TypeValue
    recTy = TypeRecord [ Tuple "matched" TypeBool, Tuple "text" TypeString ]
    call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_s" TypeString ]
      [ rawGo "_t, _m, _ok := gopurs_runtime.RegexMatchWhole(_re, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoRecordDict recTy [ Tuple "matched" (GoVar "_m"), Tuple "text" (GoVar "_t") ]) ]
          [ GoAssign "_fallback" (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ fnBox, GoVar "_re", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ])
          , GoReturn (GoRecordDict recTy
              [ Tuple "matched" (rawGo "gopurs_runtime.RecordGet(_fallback, \"matched\").IntVal != 0")
              , Tuple "text" (rawGo "gopurs_runtime.RecordGet(_fallback, \"text\").StrVal()")
              ])
          ]
      ] recTy) [ reBox, sStr ]
  pure
    { stmts: rRe.stmts <> rS.stmts <> rFn.stmts
    , expr: call
    , exprType: recTy
    , nextId: rFn.nextId
    }

emitLength :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLength translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  let isCU = named "Data.String.CodeUnits" "length" fn
  let isCP = named "Data.String.CodePoints" "length" fn
  guard (isCU || isCP)
  strArg <- case args of
    [ s ] -> Just s
    _ -> Nothing
  -- Pure ASCII lengths for `length (showNumberImpl x)` and `length (showIntImpl x)`:
  -- compute length directly without allocating an intermediate Go string.
  case matchShowNumberArg strArg of
    Just numArg ->
      let
        rn = translate (childContext context (Just Number)) nextId numArg
        nFloat = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeFloat64
      in
        Just
          { stmts: rn.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ShowNumberLength") [ nFloat ]
          , exprType: TypeInt64
          , nextId: rn.nextId
          }
    Nothing -> case matchShowIntArg strArg of
      Just intArg ->
        let
          ri = translate (childContext context (Just Int)) nextId intArg
          nInt = coerceGoExpr codegenStateRef modNameStr ri.expr ri.exprType TypeInt64
        in
          Just
            { stmts: ri.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ShowIntLength") [ nInt ]
            , exprType: TypeInt64
            , nextId: ri.nextId
            }
      Nothing -> do
        guard isCU
        -- Preserve boxed TypeValue locals (which may carry cached StrWithCodeUnits
        -- metadata for O(1) UTF-16 length queries via Data.String.CodeUnits.length).
        guard (case unwrapTcoExpr strArg of
          Local ident lvl -> case Map.lookup (localId ident lvl) context.bound of
            Just { goType: TypeValue } -> false
            _ -> true
          _ -> true)
        let rs = translate (childContext context Nothing) nextId strArg
        guard (rs.exprType == TypeString)
        pure
          { stmts: rs.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ rs.expr ]
          , exprType: TypeInt64
          , nextId: rs.nextId
          }
  where
  matchShowNumberArg expr =
    let Tuple h spine = collectGoSpine expr
        as = getGoSpineArgs spine
    in case as of
      [ x ] | named "Data.Show" "showNumberImpl" h -> Just x
      [ dict, x ] | namedPrefix "Data.Show" "show" h && named "Data.Show" "showNumber" dict -> Just x
      _ -> Nothing
  matchShowIntArg expr =
    let Tuple h spine = collectGoSpine expr
        as = getGoSpineArgs spine
    in case as of
      [ x ] | named "Data.Show" "showIntImpl" h -> Just x
      [ dict, x ] | namedPrefix "Data.Show" "show" h && named "Data.Show" "showInt" dict -> Just x
      _ -> Nothing

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

-- ---- 1. Data.Enum.toCharCode ----

emitToCharCode :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitToCharCode translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Enum" "toCharCode" fn)
  cArg <- case args of
    [ c ] -> Just c
    _ -> Nothing
  let
    rc = translate (childContext context (Just Char)) nextId cArg
    cStr = coerceGoExpr codegenStateRef modNameStr rc.expr rc.exprType TypeString
  pure
    { stmts: rc.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ cStr ]
    , exprType: TypeInt64
    , nextId: rc.nextId
    }

-- ---- 2. Data.String.CodeUnits.drop ----

emitDrop :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDrop translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "drop" fn)
  Tuple nArg sArg <- case args of
    [ n, s ] -> Just (Tuple n s)
    _ -> Nothing
  let
    rn = translate (childContext context (Just Int)) nextId nArg
    rs = translate (childContext context (Just String)) rn.nextId sArg
    nInt = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    call = GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ]
      [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoVar "_s") ] []
      , GoIfElse (rawGo "_n <= int64(len(_s))")
          [ GoAssign "_k" (rawGo "int(_n)")
          , GoForRange "_i := 0; _i < _k; _i++"
              [ GoIfElse (rawGo "_s[_i] >= 0x80")
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ]) ] []
              ]
          , GoReturn (rawGo "_s[_k:]")
          ] []
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ])
      ] TypeString) [ nInt, sStr ]
  pure
    { stmts: rn.stmts <> rs.stmts
    , expr: call
    , exprType: TypeString
    , nextId: rs.nextId
    }

emitTakeCU :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitTakeCU translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "take" fn)
  Tuple nArg sArg <- case args of
    [ n, s ] -> Just (Tuple n s)
    _ -> Nothing
  let
    rn = translate (childContext context (Just Int)) nextId nArg
    rs = translate (childContext context (Just String)) rn.nextId sArg
    nInt = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    call = GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ]
      [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoString "") ] []
      , GoIfElse (rawGo "_n <= int64(len(_s))")
          [ GoAssign "_k" (rawGo "int(_n)")
          , GoForRange "_i := 0; _i < _k; _i++"
              [ GoIfElse (rawGo "_s[_i] >= 0x80")
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ]) ] []
              ]
          , GoReturn (rawGo "_s[:_k]")
          ] []
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ])
      ] TypeString) [ nInt, sStr ]
  pure
    { stmts: rn.stmts <> rs.stmts
    , expr: call
    , exprType: TypeString
    , nextId: rs.nextId
    }

-- ---- 3. Data.String.CodeUnits.charAt / _charAt ----

emitCharAt :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitCharAt translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple iArg sArg <- case args of
    [ i, s ] | namedPrefix "Data.String.CodeUnits" "charAt" fn -> Just (Tuple i s)
    [ justFn, nothingVal, i, s ]
      | named "Data.String.CodeUnits" "_charAt" fn && isCanonicalJust justFn && isCanonicalNothing nothingVal ->
        Just (Tuple i s)
    _ -> Nothing
  let
    ri = translate (childContext context (Just Int)) nextId iArg
    rs = translate (childContext context (Just String)) ri.nextId sArg
    iInt = coerceGoExpr codegenStateRef modNameStr ri.expr ri.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_i" TypeInt64, Tuple "_s" TypeString ]
      [ rawGo "_c, _ok := gopurs_runtime.StringCharAtCU(_i, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_c" ], rawGo "true" ])
          ] []
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ])
      ] maybeStructTy) [ iInt, sStr ]
  pure
    { stmts: ri.stmts <> rs.stmts
    , expr: call
    , exprType: maybeStructTy
    , nextId: rs.nextId
    }

-- ---- 4. Data.String.CodeUnits.uncons ----

emitUncons :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUncons translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "uncons" fn)
  sArg <- case args of
    [ s ] -> Just s
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    recTy = TypeRecord [ Tuple "head" TypeString, Tuple "tail" TypeString ]
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ GoIfElse (rawGo "len(_s) == 0")
          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ]
              [ GoRecordDict recTy [ Tuple "head" (GoString ""), Tuple "tail" (GoString "") ], rawGo "false" ])
          ] []
      , GoIfElse (rawGo "_s[0] < 0x80")
          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ]
              [ GoRecordDict recTy [ Tuple "head" (rawGo "_s[:1]"), Tuple "tail" (rawGo "_s[1:]") ], rawGo "true" ])
          ] []
      , rawGo "_h, _t, _ok := gopurs_runtime.StringUnconsCU(_s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ]
          [ GoRecordDict recTy [ Tuple "head" (GoVar "_h"), Tuple "tail" (GoVar "_t") ], GoVar "_ok" ])
      ] maybeStructTy) [ sStr ]
  pure
    { stmts: rs.stmts
    , expr: call
    , exprType: maybeStructTy
    , nextId: rs.nextId
    }

-- ---- 5. Data.String.CodeUnits.countPrefix with native func(string) bool ----

directStringPred :: ExprContext -> TcoExpr -> Maybe FunctionInfo
directStringPred context predExpr = do
  target <- curriedTarget context.bound predExpr
  let
    isLocal = map (\(ModuleName mn) -> String.replaceAll (Pattern ".") (Replacement "_") mn) target.mbMod == Just context.modNameStr
      || target.mbMod == Nothing
  info <- if isLocal then Map.lookup target.name context.moduleFunctions
    else do
      ModuleName mn <- target.mbMod
      Map.lookup (mn <> "." <> target.name) context.metadata.globalFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeBool)
  pure info

emitCountPrefix :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitCountPrefix translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "countPrefix" fn)
  Tuple predArg sArg <- case args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    -- Inline the ASCII fast-path loop at the call site so Go can inline the
    -- direct predicate and CharCode, eliminating indirect calls and slice allocs.
    inlineAsciiLoop extraDecls predExpr strExpr =
      GoCall (GoFuncBlock [ Tuple "_str" TypeString ]
        (extraDecls <>
        [ GoForRange "_i := 0; _i < len(_str); _i++"
            [ GoIfElse (rawGo "_str[_i] >= 0x80")
                [ GoReturn (GoBinOp "+" (rawGo "int64(_i)") (GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixCU") [ predExpr, rawGo "_str[_i:]" ])) ] []
            , GoIfElse (GoPrefixOp "!" (GoCall predExpr [ rawGo "_str[_i : _i+1]" ]))
                [ GoReturn (rawGo "int64(_i)") ] []
            ]
        , GoReturn (rawGo "int64(len(_str))")
        ]) TypeInt64) [ strExpr ]
  case directStringPred context predArg of
    Just info ->
      pure
        { stmts: rs.stmts
        , expr: inlineAsciiLoop [] (GoRef info.reference) sStr
        , exprType: TypeInt64
        , nextId: rs.nextId
        }
    Nothing -> case unwrapTcoExpr predArg of
      Abs params body | NEA.length params == 1 ->
        let
          Tuple ident lvl = NEA.head params
          cVar = "cprefix_c_" <> show rs.nextId
          pVar = "cprefix_p_" <> show rs.nextId
          bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
          resBody = translate (childContext (context { bound = bound' }) (Just Boolean)) (rs.nextId + 1) body
          predFn = GoFuncLit [ Tuple cVar TypeString ] (flattenStmts resBody.stmts)
            (coerceGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType TypeBool) TypeBool
        in Just
          { stmts: rs.stmts
          , expr: inlineAsciiLoop [ GoAssign pVar predFn ] (GoVar pVar) sStr
          , exprType: TypeInt64
          , nextId: resBody.nextId
          }
      _ -> Nothing

-- ---- 5b. Fuse `let n = Data.String.CodeUnits.countPrefix p s in ... drop n s ...` ----

samePureTarget :: TcoExpr -> TcoExpr -> Boolean
samePureTarget a b = case unwrapTcoExpr a, unwrapTcoExpr b of
  Local _ l1, Local _ l2 -> l1 == l2
  Accessor e1 acc1, Accessor e2 acc2 -> acc1 == acc2 && samePureTarget e1 e2
  _, _ -> false

isDropOf :: Level -> TcoExpr -> TcoExpr -> Boolean
isDropOf nLvl sExpr expr =
  let Tuple h spine = collectGoSpine expr
      as = getGoSpineArgs spine
  in case as of
    [ nArg, sArg ] | named "Data.String.CodeUnits" "drop" h ->
      case unwrapTcoExpr nArg of
        Local _ l -> l == nLvl && samePureTarget sExpr sArg
        _ -> false
    _ -> false

hasDropOf :: Level -> TcoExpr -> TcoExpr -> Boolean
hasDropOf nLvl sExpr expr =
  if isDropOf nLvl sExpr expr then true
  else case expr of
    TcoExpr _ syntax -> foldl (\acc child -> acc || hasDropOf nLvl sExpr child) false syntax

replaceDropOf :: Level -> TcoExpr -> Level -> TcoExpr -> TcoExpr
replaceDropOf nLvl sExpr restLvl expr@(TcoExpr ann syntax) =
  if isDropOf nLvl sExpr expr then
    TcoExpr ann (Typed String (TcoExpr ann (Local Nothing restLvl)))
  else
    TcoExpr ann (map (replaceDropOf nLvl sExpr restLvl) syntax)

fuseCountPrefixLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseCountPrefixLet translate context@{ codegenStateRef, modNameStr } nextId mbIdent nLvl binding body = do
  let Tuple fn spine = collectGoSpine binding
      args = getGoSpineArgs spine
  guard (named "Data.String.CodeUnits" "countPrefix" fn)
  Tuple predArg sArg <- case args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  guard (samePureTarget sArg sArg)
  guard (hasDropOf nLvl sArg body)
  info <- directStringPred context predArg
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    suffix = show rs.nextId
    nVar = "cpDrop_n_" <> suffix
    restVar = "cpDrop_rest_" <> suffix
    restLvl = Level (negate (rs.nextId + 100000))
    predRef = GoRef info.reference
    pairTy = TypeStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ]
    scanCall = GoCall (GoFuncBlock [ Tuple "_str" TypeString ]
      [ GoForRange "_i := 0; _i < len(_str); _i++"
          [ GoIfElse (rawGo "_str[_i] >= 0x80")
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixAndDropCU") [ predRef, rawGo "_str[_i:]", rawGo "int64(_i)" ])
              ] []
          , GoIfElse (GoPrefixOp "!" (GoCall predRef [ rawGo "_str[_i : _i+1]" ]))
              [ GoReturn (GoStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ] [ rawGo "int64(_i)", rawGo "_str[_i:]" ]) ] []
          ]
      , GoReturn (GoStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ] [ rawGo "int64(len(_str))", GoString "" ])
      ] pairTy) [ sStr ]
    pairVar = "cpDrop_pair_" <> suffix
    body' = replaceDropOf nLvl sArg restLvl body
    newBound =
      Map.insert (localId mbIdent nLvl) { name: nVar, goType: TypeInt64 }
        (Map.insert (localId Nothing restLvl) { name: restVar, goType: TypeString } context.bound)
    rBody = translate (context { depth = context.depth + 1, bound = newBound }) (rs.nextId + 1) body'
    prelude =
      rs.stmts
      <> StmtLeaf (GoAssign pairVar scanCall)
      <> StmtLeaf (GoAssign nVar (GoSelector (GoVar pairVar) "V0"))
      <> StmtLeaf (GoMutate "_" (GoVar nVar))
      <> StmtLeaf (GoAssign restVar (GoSelector (GoVar pairVar) "V1"))
      <> StmtLeaf (GoMutate "_" (GoVar restVar))
  pure (rBody { stmts = prelude <> rBody.stmts })

-- ---- 6. Compile-time 128-bit ASCII bitmask worker for total Char -> Boolean ----

asciiCharPredWorker :: Array (Tuple String GoType) -> GoType -> TcoExpr -> Maybe ExprResult
asciiCharPredWorker params resultType val = do
  paramName <- case params of
    [ Tuple name TypeString ] | resultType == TypeBool -> Just name
    _ -> Nothing
  Tuple paramLvl body <- case unwrapTcoExpr val of
    Abs absParams b | NEA.length absParams == 1 ->
      let Tuple _ lvl = NEA.head absParams
      in Just (Tuple lvl b)
    _ -> Nothing
  bits <- traverse (\code -> evalBool paramLvl code Map.empty body) (Array.range 0 128)
  bit0 <- Array.index bits 0
  nonAscii <- Array.index bits 128
  let
    hexDigits = [ "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "a", "b", "c", "d", "e", "f" ]
    hexOf startBit =
      "0x" <> foldl (\acc nib ->
        let base = startBit + nib * 4
            val4 = foldl (\v b ->
              if Array.index bits (base + b) == Just true then Bits.or v (Bits.shl 1 b) else v) 0 [ 0, 1, 2, 3 ]
            digit = case Array.index hexDigits val4 of
              Just d -> d
              Nothing -> "0"
        in acc <> digit) "" (Array.reverse (Array.range 0 15))
    loHex = hexOf 0
    hiHex = hexOf 64
    stmts =
      StmtLeaf (GoIfElse (rawGo ("len(" <> paramName <> ") == 1 && " <> paramName <> "[0] < 0x80"))
        [ GoAssign "_b" (rawGo (paramName <> "[0]"))
        , GoAssign "_m" (rawGo ("uint64(" <> loHex <> ")"))
        , GoIfElse (rawGo "_b >= 64") [ GoMutate "_m" (rawGo ("uint64(" <> hiHex <> ")")) ] []
        , GoReturn (rawGo ("(_m & (uint64(1) << (_b & 63))) != 0"))
        ] [])
      <> StmtLeaf (GoIfElse (rawGo ("len(" <> paramName <> ") == 0"))
        [ GoReturn (rawGo (if bit0 then "true" else "false")) ] [])
  pure
    { stmts
    , expr: rawGo (if nonAscii then "true" else "false")
    , exprType: TypeBool
    , nextId: 0
    }
  where
  isParam paramLvl expr = case unwrapTcoExpr expr of
    Local _ lvl -> lvl == paramLvl
    _ -> false
  evalInt paramLvl curCode env expr = case unwrapTcoExpr expr of
    Lit (LitInt n) | n >= 0 && n <= 127 -> Just n
    Local _ lvl -> Map.lookup lvl env
    _ ->
      let Tuple fn spine = collectGoSpine expr
          args = getGoSpineArgs spine
      in case args of
        [ arg ]
          | isParam paramLvl arg
          && (named "Data.Enum" "toCharCode" fn || named "Data.Char" "toCharCode" fn) ->
            Just curCode
        [ dict, arg ]
          | isParam paramLvl arg
          && namedPrefix "Data.Enum" "fromEnum" fn
          && named "Data.Enum" "enumChar" dict ->
            Just curCode
        _ -> Nothing
  evalCharCode paramLvl curCode expr = case unwrapTcoExpr expr of
    Lit (LitChar ch) ->
      let code = Char.toCharCode ch
      in if code >= 0 && code <= 127 then Just code else Nothing
    Lit (LitString s) | SCU.length s == 1 -> do
      ch <- SCU.charAt 0 s
      let code = Char.toCharCode ch
      guard (code >= 0 && code <= 127)
      pure code
    Local _ lvl | lvl == paramLvl -> Just curCode
    _ -> Nothing
  applyOrd op a b = case op of
    OpEq -> a == b
    OpNotEq -> a /= b
    OpLt -> a < b
    OpLte -> a <= b
    OpGt -> a > b
    OpGte -> a >= b
  evalBool paramLvl curCode env expr = case unwrapTcoExpr expr of
    Lit (LitBoolean b) -> Just b
    PrimOp (Op1 OpBooleanNot a) -> not <$> evalBool paramLvl curCode env a
    PrimOp (Op2 OpBooleanAnd a b) -> (&&) <$> evalBool paramLvl curCode env a <*> evalBool paramLvl curCode env b
    PrimOp (Op2 OpBooleanOr a b) -> (||) <$> evalBool paramLvl curCode env a <*> evalBool paramLvl curCode env b
    PrimOp (Op2 (OpIntOrd op) a b) -> applyOrd op <$> evalInt paramLvl curCode env a <*> evalInt paramLvl curCode env b
    PrimOp (Op2 (OpCharOrd op) a b) -> applyOrd op <$> evalCharCode paramLvl curCode a <*> evalCharCode paramLvl curCode b
    PrimOp (Op2 (OpStringOrd op) a b) -> applyOrd op <$> evalCharCode paramLvl curCode a <*> evalCharCode paramLvl curCode b
    Let _ lvl rhs body -> do
      v <- evalInt paramLvl curCode env rhs
      evalBool paramLvl curCode (Map.insert lvl v env) body
    Branch branches def ->
      evalBranches paramLvl curCode env (NEA.toArray branches) def
    _ -> Nothing
  evalBranches paramLvl curCode env branches def = case Array.uncons branches of
    Nothing -> evalBool paramLvl curCode env def
    Just { head: Pair cond res, tail } -> do
      c <- evalBool paramLvl curCode env cond
      if c then evalBool paramLvl curCode env res
      else evalBranches paramLvl curCode env tail def

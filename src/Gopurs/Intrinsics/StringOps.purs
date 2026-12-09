module Gopurs.Intrinsics.StringOps
  ( emit
  , asciiCharPredWorker
  , fuseCountPrefixLet
  , fuseFromCharArrayMapLet
  , emitSplitLength
  , emitConcatChain
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitToCharCode translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitCharToEnum translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitFromCharArrayMap translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitDrop translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitTakeCU translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitSliceCU translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitSingletonCU translate context nextId fn args of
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
                            Nothing -> case emitRegexReplaceBy translate context nextId fn args of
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

emitRegexReplaceBy :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRegexReplaceBy translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { isRaw, reArg, cbArg, sArg } <-
    if named "Data.String.Regex" "replace'" fn then
      case args of
        [ re, cb, s ] -> Just { isRaw: false, reArg: re, cbArg: cb, sArg: s }
        _ -> Nothing
    else if named "Data.String.Regex" "_replaceBy" fn then
      case args of
        [ justArg, nothingArg, re, cb, s ] | isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          Just { isRaw: true, reArg: re, cbArg: cb, sArg: s }
        _ -> Nothing
    else
      Nothing
  let
    rRe = translate (childContext context Nothing) nextId reArg
    rS = translate (childContext context (Just String)) rRe.nextId sArg
    rOrigFn = translate (childContext context Nothing) rS.nextId fn
    reBox = coerceGoExpr codegenStateRef modNameStr rRe.expr rRe.exprType TypeValue
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
    origFnBox = coerceGoExpr codegenStateRef modNameStr rOrigFn.expr rOrigFn.exprType TypeValue
    justNames = constructorNames "Data_Maybe" "Just"
    justTag = hashString justNames.baseStructName
    mkGroupJust = GoBoxStructPointer justTag
      (GoConstructor "Just" justNames.symbol [ TypeValue ]
        [ GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits")
            [ rawGo "_src[_lo:_hi]", rawGo "(_hi - _lo)" ]
        ])
    mkGroupNothing = GoBoxStructPointer justTag (rawGo "nil")
    buildGroupsStmts =
      [ rawGo "_n := len(_spans)/2 - 1"
      , rawGo "_groups := make([]gopurs_runtime.Value, _n)"
      , GoForRange "_g := 0; _g < _n; _g++"
          [ rawGo "_lo := _spans[2*_g+2]"
          , rawGo "_hi := _spans[2*_g+3]"
          , GoIfElse (rawGo "_lo < 0")
              [ GoMutate "_groups[_g]" mkGroupNothing ]
              [ GoMutate "_groups[_g]" mkGroupJust ]
          ]
      ]
    inlineLambda = case unwrapTcoExpr cbArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ mParam, gsParam ] -> Just { mParam, gsParam, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
  case inlineLambda of
    Just { mParam: Tuple mIdent mLvl, gsParam: Tuple gsIdent gsLvl, body } ->
      let
        suffix = show rOrigFn.nextId
        mVar = "reRepl_m_" <> suffix
        gsVar = "reRepl_gs_" <> suffix
        cbBound =
          Map.insert (localId mIdent mLvl) { name: mVar, goType: TypeString }
            (Map.insert (localId gsIdent gsLvl) { name: gsVar, goType: TypeNativeArray TypeValue } context.bound)
        rBody = translate (childContext (context { bound = cbBound }) (Just String)) (rOrigFn.nextId + 1) body
        bodyStr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeString
        cbFunc = GoFuncBlock [ Tuple "_src" TypeString, Tuple "_spans" (TypeNativeArray (TypeInterface "int")) ]
          ( buildGroupsStmts
            <> [ GoAssign mVar (rawGo "_src[_spans[0]:_spans[1]]")
               , GoMutate "_" (GoVar mVar)
               , GoAssign gsVar (GoVar "_groups")
               , GoMutate "_" (GoVar gsVar)
               ]
            <> flattenStmts rBody.stmts
            <> [ GoReturn bodyStr ]
          )
          TypeString
        -- Only translate boxed fallback closure inside the slow branch so the
        -- fast ASCII path allocates zero closure for cb.
        rCbFallback = translate (childContext context Nothing) rBody.nextId cbArg
        cbFallbackBox = boxGoExpr codegenStateRef modNameStr rCbFallback.expr rCbFallback.exprType
        fallbackStmts =
          if isRaw then
            case args of
              [ jA, nA, _, _, _ ] ->
                let
                  rJ = translate (childContext context Nothing) rCbFallback.nextId jA
                  rN = translate (childContext context Nothing) rJ.nextId nA
                  jBox = boxGoExpr codegenStateRef modNameStr rJ.expr rJ.exprType
                  nBox = boxGoExpr codegenStateRef modNameStr rN.expr rN.exprType
                in
                  { stmts: flattenStmts (rCbFallback.stmts <> rJ.stmts <> rN.stmts) <>
                      [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply5")
                          [ origFnBox, jBox, nBox, GoVar "_re", cbFallbackBox, GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
                  , nextId: rN.nextId
                  }
              _ ->
                { stmts: [], nextId: rCbFallback.nextId }
          else
            { stmts: flattenStmts rCbFallback.stmts <>
                [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
                    [ origFnBox, GoVar "_re", cbFallbackBox, GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
            , nextId: rCbFallback.nextId
            }
        call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_s" TypeString ]
          [ GoAssign "_cbFn" cbFunc
          , rawGo "_res, _ok := gopurs_runtime.RegexReplaceBySpan(_re, _cbFn, _s)"
          , GoIfElse (GoVar "_ok")
              [ GoReturn (GoVar "_res") ]
              fallbackStmts.stmts
          ] TypeString) [ reBox, sStr ]
      in
        Just
          { stmts: rRe.stmts <> rS.stmts <> rOrigFn.stmts
          , expr: call
          , exprType: TypeString
          , nextId: fallbackStmts.nextId
          }
    Nothing ->
      let
        rCb = translate (childContext context Nothing) rOrigFn.nextId cbArg
        cbBox = boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType
        cbFunc = GoFuncBlock [ Tuple "_src" TypeString, Tuple "_spans" (TypeNativeArray (TypeInterface "int")) ]
          ( buildGroupsStmts
            <> [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
                  [ GoVar "_cb"
                  , GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits")
                      [ rawGo "_src[_spans[0]:_spans[1]]", rawGo "(_spans[1] - _spans[0])" ]
                  , GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoVar "_groups" ]
                  ]) "StrVal") [])
               ]
          )
          TypeString
        fallbackInfo =
          if isRaw then
            case args of
              [ jA, nA, _, _, _ ] ->
                let
                  rJ = translate (childContext context Nothing) rCb.nextId jA
                  rN = translate (childContext context Nothing) rJ.nextId nA
                  jBox = boxGoExpr codegenStateRef modNameStr rJ.expr rJ.exprType
                  nBox = boxGoExpr codegenStateRef modNameStr rN.expr rN.exprType
                in
                  { stmts: flattenStmts (rJ.stmts <> rN.stmts) <>
                      [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply5")
                          [ origFnBox, jBox, nBox, GoVar "_re", GoVar "_cb", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
                  , nextId: rN.nextId
                  }
              _ -> { stmts: [], nextId: rCb.nextId }
          else
            { stmts:
                [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
                    [ origFnBox, GoVar "_re", GoVar "_cb", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
            , nextId: rCb.nextId
            }
        call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_cb" TypeValue, Tuple "_s" TypeString ]
          [ GoAssign "_cbFn" cbFunc
          , rawGo "_res, _ok := gopurs_runtime.RegexReplaceBySpan(_re, _cbFn, _s)"
          , GoIfElse (GoVar "_ok")
              [ GoReturn (GoVar "_res") ]
              fallbackInfo.stmts
          ] TypeString) [ reBox, cbBox, sStr ]
      in
        Just
          { stmts: rRe.stmts <> rS.stmts <> rOrigFn.stmts <> rCb.stmts
          , expr: call
          , exprType: TypeString
          , nextId: fallbackInfo.nextId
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

-- ---- 1b. Data.Enum.charToEnum ----

emitCharToEnum :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitCharToEnum translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Enum" "charToEnum" fn)
  nArg <- case args of
    [ n ] -> Just n
    _ -> Nothing
  let
    rn = translate (childContext context (Just Int)) nextId nArg
    nInt = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_n" TypeInt64 ]
      [ rawGo "_v, _ok := gopurs_runtime.CharToEnumValue(_n)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
      ] maybeStructTy) [ nInt ]
  pure
    { stmts: rn.stmts
    , expr: call
    , exprType: maybeStructTy
    , nextId: rn.nextId
    }

-- ---- 1c. Fuse Data.String.CodeUnits.fromCharArray (map f (toCharArray s)) ----

directStringToString :: ExprContext -> TcoExpr -> Maybe FunctionInfo
directStringToString context fnExpr = do
  target <- curriedTarget context.bound fnExpr
  let
    isLocal = map (\(ModuleName mn) -> String.replaceAll (Pattern ".") (Replacement "_") mn) target.mbMod == Just context.modNameStr
      || target.mbMod == Nothing
  info <- if isLocal then Map.lookup target.name context.moduleFunctions
    else do
      ModuleName mn <- target.mbMod
      Map.lookup (mn <> "." <> target.name) context.metadata.globalFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeString)
  pure info

extractFromCharArrayMap :: TcoExpr -> Maybe { fArg :: TcoExpr, sArg :: TcoExpr }
extractFromCharArrayMap expr = do
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  guard (named "Data.String.CodeUnits" "fromCharArray" fn)
  mappedArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    Tuple mapHead mapSpine = collectGoSpine mappedArg
    mapArgs = getGoSpineArgs mapSpine
  Tuple fArg charsArg <- case mapArgs of
    [ f, xs ] | named "Data.Functor" "arrayMap" mapHead || named "Data.Array" "mapImpl" mapHead ->
      Just (Tuple f xs)
    [ dict, f, xs ] | namedPrefix "Data.Functor" "map" mapHead && named "Data.Functor" "functorArray" dict ->
      Just (Tuple f xs)
    _ -> Nothing
  let
    Tuple toCharHead toCharSpine = collectGoSpine charsArg
  sArg <- case getGoSpineArgs toCharSpine of
    [ s ] | named "Data.String.CodeUnits" "toCharArray" toCharHead -> Just s
    _ -> Nothing
  pure { fArg, sArg }

emitFromCharArrayMap :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromCharArrayMap translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "fromCharArray" fn)
  mappedArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    Tuple mapHead mapSpine = collectGoSpine mappedArg
    mapArgs = getGoSpineArgs mapSpine
  Tuple fArg charsArg <- case mapArgs of
    [ f, xs ] | named "Data.Functor" "arrayMap" mapHead || named "Data.Array" "mapImpl" mapHead ->
      Just (Tuple f xs)
    [ dict, f, xs ] | namedPrefix "Data.Functor" "map" mapHead && named "Data.Functor" "functorArray" dict ->
      Just (Tuple f xs)
    _ -> Nothing
  let
    Tuple toCharHead toCharSpine = collectGoSpine charsArg
  sArg <- case getGoSpineArgs toCharSpine of
    [ s ] | named "Data.String.CodeUnits" "toCharArray" toCharHead -> Just s
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    suffix = show rs.nextId
    cVar = "cuMap_c_" <> suffix
    c2Var = "cuMap_c2_" <> suffix
    has2Var = "cuMap_has2_" <> suffix
    szVar = "cuMap_sz_" <> suffix
    outVar = "cuMap_out_" <> suffix
    sbVar = "cuMap_sb_" <> suffix
    surrVar = "cuMap_surr_" <> suffix
    fVar = "cuMap_f_" <> suffix
    { preStmts, stepStmts, outExpr, finalNextId } = case directStringToString context fArg of
      Just info ->
        { preStmts: StmtEmpty
        , stepStmts: []
        , outExpr: GoCall (GoRef info.reference) [ GoVar cVar ]
        , finalNextId: rs.nextId + 1
        }
      Nothing -> case unwrapTcoExpr fArg of
        Abs params body | NEA.length params == 1 ->
          let
            Tuple ident lvl = NEA.head params
            bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
            rBody = translate (childContext (context { bound = bound' }) (Just String)) (rs.nextId + 1) body
          in
            { preStmts: StmtEmpty
            , stepStmts: flattenStmts rBody.stmts
            , outExpr: coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeString
            , finalNextId: rBody.nextId
            }
        _ ->
          let
            rF = translate (childContext context Nothing) (rs.nextId + 1) fArg
            fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          in
            { preStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox)
            , stepStmts: []
            , outExpr: GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                [ GoVar fVar, GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ GoVar cVar, GoInt 1 ] ]) "StrVal") []
            , finalNextId: rF.nextId
            }
    loopCall = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ GoRaw { text: "var " <> sbVar <> " strings.Builder", imports: [ "strings" ] }
      , GoCall (GoSelector (GoVar sbVar) "Grow") [ GoCall (GoVar "len") [ GoVar "_s" ] ]
      , GoAssign surrVar (rawGo "false")
      , GoForRange "_i := 0; _i < len(_s);"
          [ rawGo ("var " <> cVar <> " string")
          , rawGo ("var " <> c2Var <> " string")
          , rawGo ("var " <> has2Var <> " bool")
          , GoIfElse (rawGo "_s[_i] < 0x80")
              [ GoMutate cVar (rawGo "_s[_i : _i+1]")
              , rawGo "_i++"
              ]
              [ rawGo ("var " <> szVar <> " int")
              , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(_s[_i:])")
              , rawGo ("_i += " <> szVar)
              ]
          , GoForRange ""
              ( stepStmts
                <> [ GoAssign outVar outExpr
                   , GoIfElse (rawGo ("len(" <> outVar <> ") == 1"))
                       [ GoCall (GoSelector (GoVar sbVar) "WriteByte") [ rawGo (outVar <> "[0]") ] ]
                       [ GoIfElse (rawGo ("len(" <> outVar <> ") >= 3 && !" <> surrVar <> " && gopurs_runtime.HasIsolatedSurrogateWTF8(" <> outVar <> ")"))
                           [ GoMutate surrVar (rawGo "true") ] []
                       , GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoVar outVar ]
                       ]
                   , GoIfElse (rawGo ("!" <> has2Var)) [ rawGo "break" ] []
                   , GoMutate cVar (GoVar c2Var)
                   , GoMutate has2Var (rawGo "false")
                   ]
              )
          ]
      , GoIfElse (GoVar surrVar)
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "JoinCodeUnitSurrogates") [ GoCall (GoSelector (GoVar sbVar) "String") [] ]) ] []
      , GoReturn (GoCall (GoSelector (GoVar sbVar) "String") [])
      ] TypeString) [ sStr ]
  pure
    { stmts: rs.stmts <> preStmts
    , expr: loopCall
    , exprType: TypeString
    , nextId: finalNextId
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

emitSliceCU :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSliceCU translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "slice" fn)
  { startArg, endArg, sArg } <- case args of
    [ a, b, s ] -> Just { startArg: a, endArg: b, sArg: s }
    _ -> Nothing
  let
    ra = translate (childContext context (Just Int)) nextId startArg
    rb = translate (childContext context (Just Int)) ra.nextId endArg
    rs = translate (childContext context (Just String)) rb.nextId sArg
    aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
    bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
  pure
    { stmts: ra.stmts <> rb.stmts <> rs.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ aInt, bInt, sStr ]
    , exprType: TypeString
    , nextId: rs.nextId
    }

emitSingletonCU :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSingletonCU translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "singleton" fn)
  cArg <- case args of
    [ c ] -> Just c
    _ -> Nothing
  let
    rc = translate (childContext context (Just String)) nextId cArg
    cStr = coerceGoExpr codegenStateRef modNameStr rc.expr rc.exprType TypeString
  pure
    { stmts: rc.stmts
    , expr: cStr
    , exprType: TypeString
    , nextId: rc.nextId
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
    cuId = show rs.nextId
    iVar = "__cu_i_" <> cuId
    sVar = "__cu_s_" <> cuId
    cVar = "__cu_c_" <> cuId
    okVar = "__cu_ok_" <> cuId
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ]
    cuStmts =
      StmtLeaf (GoAssign iVar iInt)
        <> StmtLeaf (GoAssign sVar sStr)
        <> StmtLeaf (rawGo ("var " <> cVar <> " string"))
        <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
        <> StmtLeaf (rawGo ("if uint64(" <> iVar <> ") < uint64(len(" <> sVar <> ")) && gopurs_runtime.StringIsCachedASCII(" <> sVar <> ") { " <> cVar <> " = " <> sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; " <> okVar <> " = true } else { " <> cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ") }"))
  pure
    { stmts: ri.stmts <> rs.stmts <> cuStmts
    , expr: GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cVar, GoVar okVar ]
    , exprType: maybeStructTy
    , nextId: rs.nextId + 1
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

-- ---- 5c. Deforest `let r = fromCharArray (map f (toCharArray s))` consumed by `foldl ... (toCharArray r)` and/or `length r` ----

type CharFoldCall =
  { accParam :: Tuple (Maybe Ident) Level
  , elemParam :: Tuple (Maybe Ident) Level
  , stepBody :: TcoExpr
  , initArg :: TcoExpr
  }

matchFoldlToCharArrayOf :: Level -> TcoExpr -> Maybe CharFoldCall
matchFoldlToCharArrayOf targetLvl expr = do
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  { cbArg, initArg, arrArg } <- case unwrapTcoExpr fn, args of
    _, [ cb, seed, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { cbArg: cb, initArg: seed, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ cb, seed, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { cbArg: cb, initArg: seed, arrArg: arr }
    _, [ dict, cb, seed, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { cbArg: cb, initArg: seed, arrArg: arr }
    _, _ -> Nothing
  let
    Tuple tcHead tcSpine = collectGoSpine arrArg
  case getGoSpineArgs tcSpine of
    [ rArg ] | named "Data.String.CodeUnits" "toCharArray" tcHead ->
      case unwrapTcoExpr rArg of
        Local _ l | l == targetLvl -> pure unit
        _ -> Nothing
    _ -> Nothing
  { accParam, elemParam, stepBody } <- case unwrapTcoExpr cbArg of
    Abs params b ->
      let grouped = collectCurriedAbs params b
      in case NEA.toArray grouped.args of
        [ a, e ] -> Just { accParam: a, elemParam: e, stepBody: grouped.body }
        _ -> Nothing
    UncurriedAbs [ a, e ] b -> Just { accParam: a, elemParam: e, stepBody: b }
    _ -> Nothing
  pure { accParam, elemParam, stepBody, initArg }

isCuLengthOf :: Level -> TcoExpr -> Boolean
isCuLengthOf targetLvl expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in
    case args of
      [ arg ] | named "Data.String.CodeUnits" "length" fn ->
        case unwrapTcoExpr arg of
          Local _ l -> l == targetLvl
          _ -> false
      _ -> false

tcoUsesAnyLevel :: Set Level -> TcoExpr -> Boolean
tcoUsesAnyLevel lvls (TcoExpr _ syn) = case syn of
  Local _ l -> Set.member l lvls
  _ -> foldl (\acc child -> acc || tcoUsesAnyLevel lvls child) false syn

type CharMapFoldScan =
  { fold :: Maybe CharFoldCall
  , usesLength :: Boolean
  }

scanCharMapConsumers :: Level -> TcoExpr -> Maybe CharMapFoldScan
scanCharMapConsumers rLvl root = go true Set.empty { fold: Nothing, usesLength: false } root
  where
  go strict innerBound st expr@(TcoExpr _ syn) =
    case matchFoldlToCharArrayOf rLvl expr of
      Just fc ->
        if not strict || isJust st.fold then Nothing
        else
          let
            forbidden = Set.insert rLvl innerBound
            Tuple _ accLvl = fc.accParam
            Tuple _ elemLvl = fc.elemParam
            stepForbidden = Set.delete accLvl (Set.delete elemLvl forbidden)
          in
            if tcoUsesAnyLevel forbidden fc.initArg || tcoUsesAnyLevel stepForbidden fc.stepBody then Nothing
            else Just (st { fold = Just fc })
      Nothing ->
        if isCuLengthOf rLvl expr then
          Just (st { usesLength = true })
        else case syn of
          Local _ l | l == rLvl -> Nothing
          Typed _ inner -> go strict innerBound st inner
          EffectPure inner -> go strict innerBound st inner
          Let _ lvl rhs body -> do
            st1 <- go strict innerBound st rhs
            go strict (Set.insert lvl innerBound) st1 body
          LetRec lvl bindings body ->
            let
              inner' = Set.insert lvl innerBound
            in do
              st1 <- foldl (\m (Tuple _ rhs) -> m >>= \s -> go false inner' s rhs) (Just st) (NEA.toArray bindings)
              go strict inner' st1 body
          Abs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound (NEA.toArray params)
            in go false inner' st body
          UncurriedAbs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound params
            in go false inner' st body
          UncurriedEffectAbs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound params
            in go false inner' st body
          EffectBind _ lvl rhs body -> do
            st1 <- go strict innerBound st rhs
            go false (Set.insert lvl innerBound) st1 body
          EffectDefer inner -> go false innerBound st inner
          Branch branches def -> do
            st1 <- foldl (\m (Pair c b) -> m >>= \s -> go false innerBound s c >>= \s2 -> go false innerBound s2 b) (Just st) (NEA.toArray branches)
            go false innerBound st1 def
          PrimOp (Op2 OpBooleanAnd l r) -> do
            st1 <- go strict innerBound st l
            go false innerBound st1 r
          PrimOp (Op2 OpBooleanOr l r) -> do
            st1 <- go strict innerBound st l
            go false innerBound st1 r
          _ -> foldl (\m child -> m >>= \s -> go strict innerBound s child) (Just st) syn

replaceCharMapConsumers :: Level -> Level -> Maybe ExprType -> Level -> TcoExpr -> TcoExpr
replaceCharMapConsumers rLvl foldResLvl mbFoldExprTy cuLenLvl = go
  where
  go expr@(TcoExpr ann syn) =
    case matchFoldlToCharArrayOf rLvl expr of
      Just _ ->
        let base = TcoExpr ann (Local Nothing foldResLvl)
        in case mbFoldExprTy of
          Just ty -> TcoExpr ann (Typed ty base)
          Nothing -> base
      Nothing ->
        if isCuLengthOf rLvl expr then
          TcoExpr ann (Typed Int (TcoExpr ann (Local Nothing cuLenLvl)))
        else
          TcoExpr ann (map go syn)

fuseFromCharArrayMapLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseFromCharArrayMapLet translate context@{ codegenStateRef, modNameStr } nextId _mbIdent rLvl binding body = do
  -- Never eagerly execute a loop outside an effect block if `body` is an Effect node.
  let
    bodyIsEffect = case unwrapTcoExpr body of
      EffectPure _ -> true
      EffectBind _ _ _ _ -> true
      EffectDefer _ -> true
      _ -> false
  guard (not bodyIsEffect || context.options.inEffectBlock)
  { fArg, sArg } <- extractFromCharArrayMap binding
  scan <- scanCharMapConsumers rLvl body
  fc <- scan.fold
  -- Translate source string and fold seed.
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    initHint = case unwrapTcoExpr fc.initArg of
      Lit (LitInt _) -> Just TypeInt64
      Lit (LitNumber _) -> Just TypeFloat64
      Lit (LitBoolean _) -> Just TypeBool
      Lit (LitString _) -> Just TypeString
      _ -> Nothing
    seedExprTy = case initHint of
      Just TypeInt64 -> Just Int
      Just TypeFloat64 -> Just Number
      Just TypeBool -> Just Boolean
      Just TypeString -> Just String
      _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = initHint }) rs.nextId fc.initArg
    accTy = case rInit.exprType of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeBool -> TypeBool
      TypeString -> TypeString
      _ -> TypeValue
    initExpr = if accTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    accExprTy = case accTy of
      TypeInt64 -> Just Int
      TypeFloat64 -> Just Number
      TypeBool -> Just Boolean
      TypeString -> Just String
      _ -> Nothing
    suffix = show rInit.nextId
    sVar = "cuMapFold_s_" <> suffix
    cVar = "cuMapFold_c_" <> suffix
    c2Var = "cuMapFold_c2_" <> suffix
    has2Var = "cuMapFold_has2_" <> suffix
    szVar = "cuMapFold_sz_" <> suffix
    mcVar = "cuMapFold_mc_" <> suffix
    accVar = "cuMapFold_acc_" <> suffix
    snapVar = "cuMapFold_snap_" <> suffix
    lenVar = "cuMapFold_len_" <> suffix
    fVar = "cuMapFold_f_" <> suffix
    { fPreStmts, fStepStmts, mcExpr, nid1 } = case directStringToString context fArg of
      Just info ->
        { fPreStmts: StmtEmpty
        , fStepStmts: []
        , mcExpr: GoCall (GoRef info.reference) [ GoVar cVar ]
        , nid1: rInit.nextId + 1
        }
      Nothing -> case unwrapTcoExpr fArg of
        Abs params fBody | NEA.length params == 1 ->
          let
            Tuple ident lvl = NEA.head params
            bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
            rFBody = translate (childContext (context { bound = bound' }) (Just String)) (rInit.nextId + 1) fBody
          in
            { fPreStmts: StmtEmpty
            , fStepStmts: flattenStmts rFBody.stmts
            , mcExpr: coerceGoExpr codegenStateRef modNameStr rFBody.expr rFBody.exprType TypeString
            , nid1: rFBody.nextId
            }
        _ ->
          let
            rF = translate (childContext context Nothing) (rInit.nextId + 1) fArg
            fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          in
            { fPreStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox)
            , fStepStmts: []
            , mcExpr: GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                [ GoVar fVar, GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ GoVar cVar, GoInt 1 ] ]) "StrVal") []
            , nid1: rF.nextId
            }
    Tuple accIdent accLvl = fc.accParam
    Tuple elemIdent elemLvl = fc.elemParam
    stepBound =
      Map.insert (localId accIdent accLvl) { name: snapVar, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: mcVar, goType: TypeString } context.bound)
    stepCtx = (childContext (context { bound = stepBound }) accExprTy)
      { mbExpectedGoType = if accTy == TypeValue then Nothing else Just accTy }
    rStep = translate stepCtx nid1 fc.stepBody
    nextAccExpr = if accTy == TypeValue then
      boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType
    else
      coerceGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType accTy
    innerBody =
      fStepStmts
        <> [ GoAssign mcVar mcExpr
           , GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoMutate "_" (GoVar mcVar)
           ]
        <> flattenStmts rStep.stmts
        <> [ GoMutate accVar nextAccExpr ]
        <> (if scan.usesLength then [ rawGo (lenVar <> "++") ] else [])
        <> [ GoIfElse (rawGo ("!" <> has2Var)) [ rawGo "break" ] []
           , GoMutate cVar (GoVar c2Var)
           , GoMutate has2Var (rawGo "false")
           ]
    loopStmt = GoForRange ("_i := 0; _i < len(" <> sVar <> ");")
      [ rawGo ("var " <> cVar <> " string")
      , rawGo ("var " <> c2Var <> " string")
      , rawGo ("var " <> has2Var <> " bool")
      , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
          [ GoMutate cVar (rawGo (sVar <> "[_i : _i+1]"))
          , rawGo "_i++"
          ]
          [ rawGo ("var " <> szVar <> " int")
          , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])")
          , rawGo ("_i += " <> szVar)
          ]
      , GoForRange "" innerBody
      ]
    foldResLvl = Level (negate (rStep.nextId + 200000))
    cuLenLvl = Level (negate (rStep.nextId + 300000))
    body' = replaceCharMapConsumers rLvl foldResLvl accExprTy cuLenLvl body
    newBound =
      Map.insert (localId Nothing foldResLvl) { name: accVar, goType: accTy }
        (if scan.usesLength then Map.insert (localId Nothing cuLenLvl) { name: lenVar, goType: TypeInt64 } context.bound else context.bound)
    rBody = translate (context { depth = context.depth + 1, bound = newBound }) (rStep.nextId + 1) body'
    prelude =
      rs.stmts
        <> rInit.stmts
        <> fPreStmts
        <> StmtLeaf (GoAssign sVar sStr)
        <> StmtLeaf (GoAssign accVar initExpr)
        <> (if scan.usesLength then StmtLeaf (GoAssign lenVar (GoCall (GoVar "int64") [ GoInt 0 ])) else StmtEmpty)
        <> StmtLeaf loopStmt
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
    lutBytes =
      foldl (\acc idx ->
        let
          isTrue = idx < 128 && Array.index bits idx == Just true
        in acc <> if isTrue then "\\x01" else "\\x00")
        ""
        (Array.range 0 255)
    lutExpr = "\"" <> lutBytes <> "\""
    stmts =
      StmtLeaf (GoIfElse (rawGo ("len(" <> paramName <> ") == 1 && " <> paramName <> "[0] < 0x80"))
        [ GoReturn (rawGo (lutExpr <> "[" <> paramName <> "[0]] != 0"))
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

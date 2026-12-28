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
import Data.Int as Int
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.StringOps.Fusion as Fusion
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Level)

type RegexReplacePrepared =
  { isRaw :: Boolean
  , args :: Array TcoExpr
  , cbArg :: TcoExpr
  , rRe :: ExprResult
  , rS :: ExprResult
  , rOrigFn :: ExprResult
  , reBox :: GoExpr
  , sStr :: GoExpr
  , origFnBox :: GoExpr
  , buildGroupsStmts :: Array GoExpr
  }

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitToCharCode translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitCharToEnum translate context nextId fn args of
      Just r -> Just r
      Nothing -> case Fusion.emitFromCharArrayMap translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitFromCharArray translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitToCodePointArray translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitFromCodePointArray translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitContainsCU translate context nextId fn args of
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
                              Nothing -> case Fusion.emitCountPrefix translate context nextId fn args of
                                Just r -> Just r
                                Nothing -> case emitRegexMatchWhole translate context nextId fn args of
                                  Just r -> Just r
                                  Nothing -> case emitRegexReplace translate context nextId fn args of
                                    Just r -> Just r
                                    Nothing -> case emitRegexReplaceBy translate context nextId fn args of
                                      Just r -> Just r
                                      Nothing -> case emitRegexTest translate context nextId fn args of
                                        Just r -> Just r
                                        Nothing -> case emitLength translate context nextId fn args of
                                          Just r -> Just r
                                          Nothing -> emitToCharArrayLit nextId fn args

asciiCharPredWorker :: Array (Tuple String GoType) -> GoType -> TcoExpr -> Maybe ExprResult
asciiCharPredWorker = Fusion.asciiCharPredWorker

fuseCountPrefixLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseCountPrefixLet = Fusion.fuseCountPrefixLet

fuseFromCharArrayMapLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseFromCharArrayMapLet = Fusion.fuseFromCharArrayMapLet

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

emitToCharArrayLit :: Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitToCharArrayLit nextId fn args = do
  guard (named "Data.String.CodeUnits" "toCharArray" fn)
  sArg <- case args of
    [ s ] -> Just s
    _ -> Nothing
  str <- case unwrapTcoExpr sArg of
    Lit (LitString s) -> Just s
    _ -> Nothing
  let chars = SCU.toCharArray str
  guard (Array.length chars <= 256)
  guard (Array.all (\ch -> let c = Char.toCharCode ch in c >= 0 && c < 128) chars)
  let
    quoteAscii ch =
      let c = Char.toCharCode ch
      in if c == 92 then "\"\\\\\""
         else if c == 34 then "\"\\\"\""
         else if c == 10 then "\"\\n\""
         else if c == 13 then "\"\\r\""
         else if c == 9 then "\"\\t\""
         else if c >= 32 && c <= 126 then "\"" <> SCU.singleton ch <> "\""
         else
           let h = Int.toStringAs Int.hexadecimal c
           in "\"\\x" <> (if String.length h == 1 then "0" <> h else h) <> "\""
    litExpr = rawGo ("[]string{" <> String.joinWith ", " (map quoteAscii chars) <> "}")
  pure
    { stmts: StmtEmpty
    , expr: litExpr
    , exprType: TypeNativeArray TypeString
    , nextId
    }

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
    prepared = { isRaw, args, cbArg, rRe, rS, rOrigFn, reBox, sStr, origFnBox, buildGroupsStmts }
    inlineLambda = case unwrapTcoExpr cbArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ mParam, gsParam ] -> Just { mParam, gsParam, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
  case inlineLambda of
    Just { mParam, gsParam, body } ->
      Just (emitRegexReplaceByInline translate context prepared mParam gsParam body)
    Nothing ->
      Just (emitRegexReplaceByBoxed translate context prepared)

emitRegexReplaceByInline
  :: TranslateExpr -> ExprContext -> RegexReplacePrepared
  -> Tuple (Maybe Ident) Level -> Tuple (Maybe Ident) Level -> TcoExpr -> ExprResult
emitRegexReplaceByInline translate context@{ codegenStateRef, modNameStr } p (Tuple mIdent mLvl) (Tuple gsIdent gsLvl) body =
  let
    suffix = show p.rOrigFn.nextId
    mVar = "reRepl_m_" <> suffix
    gsVar = "reRepl_gs_" <> suffix
    cbBound =
      Map.insert (localId mIdent mLvl) { name: mVar, goType: TypeString }
        (Map.insert (localId gsIdent gsLvl) { name: gsVar, goType: TypeNativeArray TypeValue } context.bound)
    rBody = translate (childContext (context { bound = cbBound }) (Just String)) (p.rOrigFn.nextId + 1) body
    bodyStr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeString
    cbFunc = GoFuncBlock [ Tuple "_src" TypeString, Tuple "_spans" (TypeNativeArray (TypeInterface "int")) ]
      ( p.buildGroupsStmts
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
    rCbFallback = translate (childContext context Nothing) rBody.nextId p.cbArg
    cbFallbackBox = boxGoExpr codegenStateRef modNameStr rCbFallback.expr rCbFallback.exprType
    fallbackStmts =
      if p.isRaw then
        case p.args of
          [ jA, nA, _, _, _ ] ->
            let
              rJ = translate (childContext context Nothing) rCbFallback.nextId jA
              rN = translate (childContext context Nothing) rJ.nextId nA
              jBox = boxGoExpr codegenStateRef modNameStr rJ.expr rJ.exprType
              nBox = boxGoExpr codegenStateRef modNameStr rN.expr rN.exprType
            in
              { stmts: flattenStmts (rCbFallback.stmts <> rJ.stmts <> rN.stmts) <>
                  [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply5")
                      [ p.origFnBox, jBox, nBox, GoVar "_re", cbFallbackBox, GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
              , nextId: rN.nextId
              }
          _ ->
            { stmts: [], nextId: rCbFallback.nextId }
      else
        { stmts: flattenStmts rCbFallback.stmts <>
            [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
                [ p.origFnBox, GoVar "_re", cbFallbackBox, GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
        , nextId: rCbFallback.nextId
        }
    call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_s" TypeString ]
      [ GoAssign "_cbFn" cbFunc
      , rawGo "_res, _ok := gopurs_runtime.RegexReplaceBySpan(_re, _cbFn, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoVar "_res") ]
          fallbackStmts.stmts
      ] TypeString) [ p.reBox, p.sStr ]
  in
    { stmts: p.rRe.stmts <> p.rS.stmts <> p.rOrigFn.stmts
    , expr: call
    , exprType: TypeString
    , nextId: fallbackStmts.nextId
    }

emitRegexReplaceByBoxed :: TranslateExpr -> ExprContext -> RegexReplacePrepared -> ExprResult
emitRegexReplaceByBoxed translate context@{ codegenStateRef, modNameStr } p =
  let
    rCb = translate (childContext context Nothing) p.rOrigFn.nextId p.cbArg
    cbBox = boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType
    cbFunc = GoFuncBlock [ Tuple "_src" TypeString, Tuple "_spans" (TypeNativeArray (TypeInterface "int")) ]
      ( p.buildGroupsStmts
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
      if p.isRaw then
        case p.args of
          [ jA, nA, _, _, _ ] ->
            let
              rJ = translate (childContext context Nothing) rCb.nextId jA
              rN = translate (childContext context Nothing) rJ.nextId nA
              jBox = boxGoExpr codegenStateRef modNameStr rJ.expr rJ.exprType
              nBox = boxGoExpr codegenStateRef modNameStr rN.expr rN.exprType
            in
              { stmts: flattenStmts (rJ.stmts <> rN.stmts) <>
                  [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply5")
                      [ p.origFnBox, jBox, nBox, GoVar "_re", GoVar "_cb", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
              , nextId: rN.nextId
              }
          _ -> { stmts: [], nextId: rCb.nextId }
      else
        { stmts:
            [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
                [ p.origFnBox, GoVar "_re", GoVar "_cb", GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar "_s" ] ]) "StrVal") []) ]
        , nextId: rCb.nextId
        }
    call = GoCall (GoFuncBlock [ Tuple "_re" TypeValue, Tuple "_cb" TypeValue, Tuple "_s" TypeString ]
      [ GoAssign "_cbFn" cbFunc
      , rawGo "_res, _ok := gopurs_runtime.RegexReplaceBySpan(_re, _cbFn, _s)"
      , GoIfElse (GoVar "_ok")
          [ GoReturn (GoVar "_res") ]
          fallbackInfo.stmts
      ] TypeString) [ p.reBox, cbBox, p.sStr ]
  in
    { stmts: p.rRe.stmts <> p.rS.stmts <> p.rOrigFn.stmts <> rCb.stmts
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

-- ---- Data.Enum.toCharCode / charToEnum ----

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

-- ---- Data.String.CodeUnits fromCharArray / contains, CodePoints toCodePointArray ----

emitFromCharArray :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromCharArray translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "fromCharArray" fn)
  arrArg <- case args of
    [ a ] -> Just a
    _ -> Nothing
  case unwrapTcoExpr arrArg of
    Lit (LitArray elems)
      | Array.null elems ->
          pure { stmts: StmtEmpty, expr: GoString "", exprType: TypeString, nextId }
      | Array.length elems <= 32 ->
          let
            n = Array.length elems
            sfx = show nextId
            faVar = "_fca_s_" <> sfx
            fbVar = "_fca_b_" <> sfx
            fiVar = "_fca_i_" <> sfx
            fcVar = "_fca_c_" <> sfx
            okVar = "_fca_ok_" <> sfx
            resVar = "_fca_res_" <> sfx
            translated = foldl
              (\acc elem ->
                let
                  r = translate (childContext context (Just String)) acc.nextId elem
                  s = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeString
                in
                  { stmts: acc.stmts <> r.stmts <> StmtLeaf (GoMutate (faVar <> "[" <> show acc.idx <> "]") s)
                  , idx: acc.idx + 1
                  , nextId: r.nextId
                  })
              { stmts: StmtLeaf (rawGo ("var " <> faVar <> " [" <> show n <> "]string"))
              , idx: 0
              , nextId: nextId + 1
              }
              elems
            buildStmts =
              translated.stmts
              <> StmtLeaf (rawGo ("var " <> fbVar <> " [" <> show n <> "]byte"))
              <> StmtLeaf (rawGo (okVar <> " := true"))
              <> StmtLeaf (GoForRange (fiVar <> " := 0; " <> fiVar <> " < " <> show n <> "; " <> fiVar <> "++")
                  [ GoAssign fcVar (rawGo (faVar <> "[" <> fiVar <> "]"))
                  , GoIfElse (rawGo ("len(" <> fcVar <> ") == 1 && " <> fcVar <> "[0] < 0x80"))
                      [ rawGo (fbVar <> "[" <> fiVar <> "] = " <> fcVar <> "[0]") ]
                      [ rawGo (okVar <> " = false"), rawGo "break" ]
                  ])
              <> StmtLeaf (rawGo ("var " <> resVar <> " string"))
              <> StmtLeaf (GoIfElse (GoVar okVar)
                  [ rawGo (resVar <> " = string(" <> fbVar <> "[:])") ]
                  [ GoMutate resVar (GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCharArray") [ rawGo (faVar <> "[:]") ]) ])
          in
            pure
              { stmts: buildStmts
              , expr: GoVar resVar
              , exprType: TypeString
              , nextId: translated.nextId
              }
    _ ->
      let
        ra = translate (childContext context Nothing) nextId arrArg
        callExpr = case ra.exprType of
          TypeNativeArray TypeString ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCharArray") [ ra.expr ]
          _ ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCharArrayValue") [ boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType ]
      in
        pure
          { stmts: ra.stmts
          , expr: callExpr
          , exprType: TypeString
          , nextId: ra.nextId
          }

emitToCodePointArray :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitToCodePointArray translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodePoints" "toCodePointArray" fn)
  sArg <- case args of
    [ s ] -> Just s
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
  pure
    { stmts: rs.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringToCodePointArray") [ sStr ]
    , exprType: TypeNativeArray TypeInt64
    , nextId: rs.nextId
    }

matchArraySliceArg :: TcoExpr -> Maybe { sArg :: TcoExpr, eArg :: TcoExpr, xsArg :: TcoExpr }
matchArraySliceArg expr = case unwrapTcoExpr expr of
  UncurriedApp fn [ sArg, eArg, xsArg ]
    | named "Data.Array" "sliceImpl" fn || named "Data.Array" "slice" fn ->
        Just { sArg, eArg, xsArg }
  _ ->
    let Tuple fn spine = collectGoSpine expr
    in case getGoSpineArgs spine of
      [ sArg, eArg, xsArg ]
        | named "Data.Array" "slice" fn || named "Data.Array" "sliceImpl" fn ->
            Just { sArg, eArg, xsArg }
      _ -> Nothing

emitFromCodePointArray :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromCodePointArray translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodePoints" "fromCodePointArray" fn)
  arrArg <- case args of
    [ a ] -> Just a
    _ -> Nothing
  case matchArraySliceArg arrArg of
    Just { sArg, eArg, xsArg } ->
      let
        rS = translate (childContext context (Just Int)) nextId sArg
        rE = translate (childContext context (Just Int)) rS.nextId eArg
        rXs = translate (childContext context Nothing) rE.nextId xsArg
        sInt = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeInt64
        eInt = coerceGoExpr codegenStateRef modNameStr rE.expr rE.exprType TypeInt64
        callExpr = case rXs.exprType of
          TypeNativeArray TypeInt64 ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArraySliceInt64") [ rXs.expr, sInt, eInt ]
          _ ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArraySliceValue")
              [ boxGoExpr codegenStateRef modNameStr rXs.expr rXs.exprType, sInt, eInt ]
      in
        pure
          { stmts: rS.stmts <> rE.stmts <> rXs.stmts
          , expr: callExpr
          , exprType: TypeString
          , nextId: rXs.nextId
          }
    Nothing ->
      let
        ra = translate (childContext context Nothing) nextId arrArg
        callExpr = case ra.exprType of
          TypeNativeArray TypeInt64 ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArray") [ ra.expr ]
          _ ->
            GoCall (GoSelector (GoVar "gopurs_runtime") "StringFromCodePointArrayValue") [ boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType ]
      in
        pure
          { stmts: ra.stmts
          , expr: callExpr
          , exprType: TypeString
          , nextId: ra.nextId
          }

emitContainsCU :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitContainsCU translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "contains" fn)
  Tuple patArg sArg <- case args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  let
    rp = translate (childContext context (Just String)) nextId patArg
    rs = translate (childContext context (Just String)) rp.nextId sArg
    patStr = coerceGoExpr codegenStateRef modNameStr rp.expr rp.exprType TypeString
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
  pure
    { stmts: rp.stmts <> rs.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringContainsCU") [ patStr, sStr ]
    , exprType: TypeBool
    , nextId: rs.nextId
    }

-- ---- Data.String.CodeUnits drop / take / slice / singleton / charAt / uncons ----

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
          [ GoIfElse (rawGo "gopurs_runtime.StringIsCachedASCII(_s)")
              [ GoReturn (rawGo "_s[int(_n):]") ] []
          , GoIfElse (rawGo "_n <= 64")
              [ GoAssign "_k" (rawGo "int(_n)")
              , GoForRange "_i := 0; _i < _k; _i++"
                  [ GoIfElse (rawGo "_s[_i] >= 0x80")
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ]) ] []
                  ]
              , GoReturn (rawGo "_s[_k:]")
              ] []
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
          [ GoIfElse (rawGo "gopurs_runtime.StringIsCachedASCII(_s)")
              [ GoReturn (rawGo "_s[:int(_n)]") ] []
          , GoIfElse (rawGo "_n <= 64")
              [ GoAssign "_k" (rawGo "int(_n)")
              , GoForRange "_i := 0; _i < _k; _i++"
                  [ GoIfElse (rawGo "_s[_i] >= 0x80")
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ]) ] []
                  ]
              , GoReturn (rawGo "_s[:_k]")
              ] []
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

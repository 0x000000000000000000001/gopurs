module Gopurs.StringOps
  ( emit
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.CallAnalysis (curriedTarget, qualifiedTarget)
import Gopurs.CodegenState (FunctionInfo)
import Gopurs.ExprAnalysis (unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitToCharCode translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitDrop translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitCharAt translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitUncons translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitCountPrefix translate context nextId fn args of
            Just r -> Just r
            Nothing -> emitLength translate context nextId fn args

emitLength :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLength translate context nextId fn args = do
  guard (named "Data.String.CodeUnits" "length" fn)
  strArg <- case args of
    [ s ] -> Just s
    _ -> Nothing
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
  pure
    { stmts: rn.stmts <> rs.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ nInt, sStr ]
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
      [ rawGo "_h, _t, _ok := gopurs_runtime.StringUnconsCU(_s)"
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
  case directStringPred context predArg of
    Just info ->
      pure
        { stmts: rs.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixCU")
            [ GoRef info.reference, sStr ]
        , exprType: TypeInt64
        , nextId: rs.nextId
        }
    Nothing -> case unwrapTcoExpr predArg of
      Abs params body | NEA.length params == 1 ->
        let
          Tuple ident lvl = NEA.head params
          cVar = "cprefix_c_" <> show rs.nextId
          bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
          resBody = translate (childContext (context { bound = bound' }) (Just Boolean)) (rs.nextId + 1) body
          predFn = GoFuncLit [ Tuple cVar TypeString ] (flattenStmts resBody.stmts)
            (coerceGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType TypeBool) TypeBool
        in Just
          { stmts: rs.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixCU") [ predFn, sStr ]
          , exprType: TypeInt64
          , nextId: resBody.nextId
          }
      _ -> Nothing

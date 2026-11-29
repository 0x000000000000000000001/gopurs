module Gopurs.NumericOps
  ( emit
  ) where

import Prelude

import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.CallAnalysis (qualifiedTarget)
import Gopurs.ExprAnalysis (unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(CtorSaturated, Lit))
import PureScript.Backend.Optimizer.Syntax as Syn

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitIntOps translate context nextId fn args of
    Just r -> Just r
    Nothing -> emitNumberOps translate context nextId fn args

unwrapFn :: TcoExpr -> TcoExpr
unwrapFn expr = case unwrapTcoExpr expr of
  Syn.TypeApp inner _ -> unwrapFn inner
  _ -> expr

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget (unwrapFn expr) of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

-- ---- 1. Data.Int intrinsics & fast parser ----

emitIntOps :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIntOps translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ x ] | named "Data.Int" "toNumber" fn ->
      let
        rx = translate (childContext context (Just Int)) nextId x
        xi = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeInt64
      in
        Just
          { stmts: rx.stmts
          , expr: GoCall (GoVar "float64") [ xi ]
          , exprType: TypeFloat64
          , nextId: rx.nextId
          }
    [ x ] | named "Data.Int" "floor" fn -> emitIntClamp translate context nextId "IntFloor" x
    [ x ] | named "Data.Int" "ceil" fn -> emitIntClamp translate context nextId "IntCeil" x
    [ x ] | named "Data.Int" "round" fn -> emitIntClamp translate context nextId "IntRound" x
    [ s ] | named "Data.Int" "fromString" fn ->
      emitParseInt10 translate context nextId s
    [ rArg, s ] | named "Data.Int" "fromStringAs" fn ->
      case unwrapTcoExpr rArg of
        Lit (LitInt 10) -> emitParseInt10 translate context nextId s
        _ -> emitParseIntRadix translate context nextId rArg s
    [ justArg, nothingArg, rArg, s ]
      | named "Data.Int" "fromStringAsImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
        case unwrapTcoExpr rArg of
          Lit (LitInt 10) -> emitParseInt10 translate context nextId s
          _ -> emitParseIntRadix translate context nextId rArg s
    _ -> Nothing

emitIntClamp :: TranslateExpr -> ExprContext -> Int -> String -> TcoExpr -> Maybe ExprResult
emitIntClamp translate context@{ codegenStateRef, modNameStr } nextId helper x =
  let
    rx = translate (childContext context (Just Number)) nextId x
    xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
  in
    Just
      { stmts: rx.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ xf ]
      , exprType: TypeInt64
      , nextId: rx.nextId
      }

emitParseInt10 :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitParseInt10 translate context@{ codegenStateRef, modNameStr } nextId sArg =
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseInt32(_s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ sStr ]
  in
    Just { stmts: rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

emitParseIntRadix :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitParseIntRadix translate context@{ codegenStateRef, modNameStr } nextId rArg sArg =
  let
    rr = translate (childContext context (Just Int)) nextId rArg
    rs = translate (childContext context (Just String)) rr.nextId sArg
    rInt = coerceGoExpr codegenStateRef modNameStr rr.expr rr.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_r" TypeInt64, Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseInt32Radix(_r, _s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ rInt, sStr ]
  in
    Just { stmts: rr.stmts <> rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

-- ---- 2. Data.Number math intrinsics & fast parser ----

mathUnaryName :: String -> Maybe String
mathUnaryName = case _ of
  "abs" -> Just "Abs"
  "acos" -> Just "Acos"
  "asin" -> Just "Asin"
  "atan" -> Just "Atan"
  "ceil" -> Just "Ceil"
  "cos" -> Just "Cos"
  "exp" -> Just "Exp"
  "floor" -> Just "Floor"
  "log" -> Just "Log"
  "round" -> Just "Round"
  "sin" -> Just "Sin"
  "sqrt" -> Just "Sqrt"
  "tan" -> Just "Tan"
  "trunc" -> Just "Trunc"
  _ -> Nothing

mathBinaryName :: String -> Maybe String
mathBinaryName = case _ of
  "atan2" -> Just "Atan2"
  "max" -> Just "Max"
  "min" -> Just "Min"
  "pow" -> Just "Pow"
  "remainder" -> Just "Mod"
  _ -> Nothing

emitNumberOps :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitNumberOps translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget (unwrapFn fn)
  if target.mbMod /= Just (ModuleName "Data.Number") then Nothing
  else case target.name, args of
    "fromString", [ s ] ->
      emitParseNumber translate context nextId s
    "fromStringImpl", [ s, isFin, justArg, nothingArg ]
      | named "Data.Number" "isFinite" isFin && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
        emitParseNumber translate context nextId s
    "isNaN", [ x ] ->
      let
        rx = translate (childContext context (Just Number)) nextId x
        xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
      in
        Just { stmts: rx.stmts, expr: GoCall (GoSelector (GoVar "math") "IsNaN") [ xf ], exprType: TypeBool, nextId: rx.nextId }
    name, [ x ] | Just goFn <- mathUnaryName name ->
      let
        rx = translate (childContext context (Just Number)) nextId x
        xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
      in
        Just { stmts: rx.stmts, expr: GoCall (GoSelector (GoVar "math") goFn) [ xf ], exprType: TypeFloat64, nextId: rx.nextId }
    name, [ a, b ] | Just goFn <- mathBinaryName name ->
      let
        ra = translate (childContext context (Just Number)) nextId a
        rb = translate (childContext context (Just Number)) ra.nextId b
        af = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeFloat64
        bf = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeFloat64
      in
        Just { stmts: ra.stmts <> rb.stmts, expr: GoCall (GoSelector (GoVar "math") goFn) [ af, bf ], exprType: TypeFloat64, nextId: rb.nextId }
    _, _ -> Nothing

emitParseNumber :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitParseNumber translate context@{ codegenStateRef, modNameStr } nextId sArg =
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseNumber(_s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ sStr ]
  in
    Just { stmts: rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

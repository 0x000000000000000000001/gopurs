module Gopurs.Codegen.BoxedHelpers
  ( isBoxedValueComposite
  , hasDirectCall
  , emitBoxedOnly
  ) where

import Prelude

import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, curriedFunction)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, flattenStmts)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Literal(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- When a consumer immediately boxes an argument into `gopurs_runtime.Value`
-- (e.g. `UncurriedApp*`, `Apply`, or a `TypeValue` parameter), propagate
-- `Just TypeValue` into composite-typed `Branch` / `Update` / `Let` nodes as
-- well. Otherwise `TypedExprs` forces an unboxed `TypeRecord` join variable,
-- calling `UnboxRec` in every branch arm followed immediately by `BoxRec`.
isBoxedValueComposite :: TcoExpr -> Boolean
isBoxedValueComposite arg = case unwrapTcoExpr arg of
  CtorSaturated _ _ _ _ _ -> true
  Lit (LitRecord _) -> true
  Update _ _ -> true
  Branch _ _ -> isCompositeBranchType (getExprType arg)
  Let _ _ _ body -> isBoxedValueComposite body
  LetRec _ _ body -> isBoxedValueComposite body
  _ -> false
  where
  isCompositeBranchType = case _ of
    Record _ -> true
    ADT _ _ _ -> true
    Array _ -> true
    Any -> true
    CoreFn.TypeApp _ _ -> true
    ForAll _ inner -> isCompositeBranchType inner
    ConstrainedType _ inner -> isCompositeBranchType inner
    _ -> false

-- True iff `expression` contains at least one saturated direct call to `target`
-- that can call `Call_local_*`. When false and `needsWrapper` is true, the
-- local lambda is only ever used as a boxed `gopurs_runtime.Value`, so emitting
-- a single boxed closure avoids allocating both `Call_local_*` and its wrapper.
hasDirectCall :: String -> Int -> TcoExpr -> Boolean
hasDirectCall target arity expression =
  let
    visit = hasDirectCall target arity
    syntax = unwrapTcoExpr expression
  in case syntax of
    App _ _ ->
      let
        Tuple fn spine = collectGoSpine expression
        args = getGoSpineArgs spine
      in case unwrapTcoExpr fn of
        Local ident level
          | localId ident level == target && arity > 0 && Array.length args >= arity && onlyCurriedApplications expression -> true
        _ -> Syn.anySyntaxChild visit syntax
    UncurriedApp fn args ->
      case unwrapTcoExpr fn of
        Local ident level
          | localId ident level == target && arity > 0 && Array.length args == arity -> true
        _ -> Syn.anySyntaxChild visit syntax
    _ -> Syn.anySyntaxChild visit syntax

onlyCurriedApplications :: TcoExpr -> Boolean
onlyCurriedApplications expression = case unwrapTcoExpr expression of
  App fn _ -> onlyCurriedApplications fn
  Local _ _ -> true
  _ -> false

-- Emit a single boxed `gopurs_runtime.Func*` closure for a non-recursive local
-- lambda that has zero direct saturated calls in its scope (only boxed Value
-- uses). Eliminates the redundant `Call_local_*` inner closure allocation.
emitBoxedOnly :: ExprContext -> String -> Parameters -> ExprResult -> Maybe { declarations :: Array GoExpr, assignments :: Array GoExpr }
emitBoxedOnly { codegenStateRef, modNameStr } name params result =
  let
    rawStmts = flattenStmts result.stmts
    canInlineBody = (result.exprType == TypeValue || not (anyHasOuterReturn rawStmts)) && not (anyHasContinue rawStmts)
  in
    if not canInlineBody then Nothing
    else
      let
        wrapperParams =
          if Array.null params then [ Tuple "_" TypeValue ]
          else map (\(Tuple param ty) -> Tuple (if ty == TypeValue then param else param <> "_loop_val") TypeValue) params
        paramUnboxStmts = Array.concatMap
          (\(Tuple param ty) ->
            if ty == TypeValue then [ rawGo ("_ = " <> param) ]
            else
              [ GoAssign param (coerceGoExpr codegenStateRef modNameStr (GoVar (param <> "_loop_val")) TypeValue ty)
              , rawGo ("_ = " <> param)
              ])
          params
        retExpr =
          if result.exprType == TypeValue then result.expr
          else boxGoExpr codegenStateRef modNameStr result.expr result.exprType
        bodyBlock = GoBlock (paramUnboxStmts <> rawStmts <> [ GoReturn retExpr ])
        wrapper = curriedFunction wrapperParams TypeValue bodyBlock
      in
        Just
          { declarations: [ GoAssign name wrapper, rawGo ("_ = " <> name) ]
          , assignments: []
          }
  where
  anyHasOuterReturn ss = Array.any hasOuterReturn ss
  hasOuterReturn = case _ of
    GoReturn _ -> true
    GoBlock ss -> anyHasOuterReturn ss
    GoIfElse _ t f -> anyHasOuterReturn t || anyHasOuterReturn f
    GoFor _ ss -> anyHasOuterReturn ss
    GoForRange _ ss -> anyHasOuterReturn ss
    GoBranch cases def -> Array.any (hasOuterReturn <<< snd) cases || hasOuterReturn def
    GoRaw code -> String.contains (Pattern "return") code.text
    _ -> false

  anyHasContinue ss = Array.any hasContinue ss
  hasContinue = case _ of
    GoContinue _ -> true
    GoBlock ss -> anyHasContinue ss
    GoIfElse _ t f -> anyHasContinue t || anyHasContinue f
    GoFor _ ss -> anyHasContinue ss
    GoForRange _ ss -> anyHasContinue ss
    GoBranch cases def -> Array.any (hasContinue <<< snd) cases || hasContinue def
    _ -> false

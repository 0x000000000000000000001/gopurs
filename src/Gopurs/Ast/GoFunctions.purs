module Gopurs.Ast.GoFunctions
  ( Parameters
  , namedParameters
  , loopParameters
  , iterationBindings
  , curriedFunction
  , hasNativeRecordArgument
  , nativeCallbackCall
  , nativeCallbackCallTyped
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (any)
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)

type Parameters = Array (Tuple String GoType)

-- Syntax determines arity; missing type slots are boxed, surplus slots ignored.
namedParameters :: Array String -> Array GoType -> Parameters
namedParameters names types =
  Array.zipWith Tuple names (types <> Array.replicate (Array.length names - Array.length types) TypeValue)

loopParameters :: Parameters -> Parameters
loopParameters = map (\(Tuple name ty) -> Tuple (name <> "_loop") ty)

-- The mutable slots are separate from the source parameters. Rebind inside each
-- iteration so argument permutations and escaping closures see that iteration's
-- values, even after a tail jump writes the next set of slots.
iterationBindings :: Parameters -> Array GoExpr
iterationBindings = Array.concatMap (\(Tuple name ty) ->
  [ rawGo ("var " <> name <> " " <> goTypeToStr ty <> " = " <> name <> "_loop")
  , rawGo ("_ = " <> name)
  ])

-- Preserve the former GoFunc grouping: with more than ten parameters, emit
-- one unary layer at a time until the remaining group fits a runtime FuncN.
curriedFunction :: Array (Tuple String GoType) -> GoType -> GoExpr -> GoExpr
curriedFunction params result body = case Array.uncons params of
  Nothing -> curriedFunction [ Tuple "_" TypeValue ] result body
  Just { head, tail } | Array.length params > 10 ->
    wrap [ head ] (curriedFunction tail result body)
  _ -> wrap params body
  where
  wrap args inner =
    let
      name = if Array.length args == 1 then "Func" else "Func" <> show (Array.length args)
      stmts = case inner of
        GoBlock statements -> statements
        _ -> [ GoReturn inner ]
    in
      GoCall (GoSelector (GoVar "gopurs_runtime") name) [ GoFuncBlock args stmts result ]

-- Non-empty record arguments are the allocating boundary this entry point
-- avoids. Empty records (`{}` / `struct{}`) box via a zero-alloc runtime tag,
-- and scalar-only callbacks stay on their existing representation.
hasNativeRecordArgument :: Array GoType -> Boolean
hasNativeRecordArgument = any case _ of
  TypeRecord fields -> not (Array.null fields)
  _ -> false

-- The metadata describes one complete call. A different instantiation, arity,
-- or a partially applied callback uses the ordinary runtime entry point.
-- Function and arguments have already been captured by the caller; boxing is
-- confined to the fallback branch and neither branch repeats their evaluation.
nativeCallbackCall :: GoExpr -> Array GoType -> Array GoExpr -> GoExpr -> GoExpr
nativeCallbackCall fn types args fallback =
  nativeCallbackCallTyped fn types TypeValue args fallback

nativeCallbackCallTyped :: GoExpr -> Array GoType -> GoType -> Array GoExpr -> GoExpr -> GoExpr
nativeCallbackCallTyped fn types retType args fallback =
  GoCall (GoFuncLit
    [ Tuple "__native_callback" (TypeFunc types retType)
    , Tuple "__native_callback_ok" TypeBool
    ]
    [ GoIfElse (GoVar "__native_callback_ok")
        [ GoReturn (GoCall (GoVar "__native_callback") args) ] []
    ] fallback retType)
    [ GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "FunctionData")
        [ TypeFunc types retType ]) [ fn ] ]

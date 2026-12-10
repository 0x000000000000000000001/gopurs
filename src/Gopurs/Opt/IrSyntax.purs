-- | Shared PBO IR (`NeutralExpr` / `BackendSyntax` / `ExprType`) unwrapping
-- | and matching helpers used across optimization passes.
module Gopurs.Opt.IrSyntax
  ( annotation
  , arrow
  , curriedApplication
  , fullApplication
  , integer
  , isLeafSyntax
  , strip
  , typed
  ) where

import Prelude
import Data.Array.NonEmpty as NEA
import Data.Maybe (Maybe(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Literal(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- | Unwrap outer `Typed` and `TypeApp` nodes to reach the underlying syntax.
strip :: NeutralExpr -> BackendSyntax NeutralExpr
strip (NeutralExpr syn) = case syn of
  Typed _ inner -> strip inner
  Syn.TypeApp inner _ -> strip inner
  _ -> syn

-- | Extract the outermost `Typed` annotation, looking through `TypeApp`.
annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing

-- | Flatten nested `Func` arrows into an argument list and final return type.
arrow :: ExprType -> { args :: Array ExprType, result :: ExprType }
arrow (Func args result) =
  let
    rest = arrow result
  in
    { args: args <> rest.args, result: rest.result }
arrow result = { args: [], result }

-- | Wrap a `NeutralExpr` with an explicit `Typed` annotation.
typed :: ExprType -> NeutralExpr -> NeutralExpr
typed ty = NeutralExpr <<< Typed ty

-- | Construct a typed `Int` literal in PBO IR.
integer :: Int -> NeutralExpr
integer value = typed Int (NeutralExpr (Lit (LitInt value)))

-- | True for syntax leaves that have no sub-expressions and carry no effects.
isLeafSyntax :: forall a. BackendSyntax a -> Boolean
isLeafSyntax = case _ of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  Fail _ -> true
  CtorDef _ _ _ _ -> true
  _ -> false

-- | Unwind a curried `App` chain (ignoring `UncurriedApp`).
curriedApplication :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
curriedApplication value = case strip value of
  App fn args ->
    let
      prior = curriedApplication fn
    in
      { head: prior.head, args: prior.args <> NEA.toArray args }
  _ -> { head: value, args: [] }

-- | Unwind both curried `App` and `UncurriedApp` chains.
fullApplication :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
fullApplication value = case strip value of
  App fn args ->
    let
      prior = fullApplication fn
    in
      { head: prior.head, args: prior.args <> NEA.toArray args }
  UncurriedApp fn args ->
    let
      prior = fullApplication fn
    in
      { head: prior.head, args: prior.args <> args }
  _ -> { head: value, args: [] }

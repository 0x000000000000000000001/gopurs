-- | Phase 8.3 `--explain-routing` diagnostics for gopurs Data.Array auto-parallelism.
-- | Zero compile-time or runtime overhead when disabled.
module Gopurs.Intrinsics.ArrayIntrinsics.ExplainRouting
  ( setExplainRouting
  , isExplainRoutingEnabled
  , reportArrayOp
  , reportFoldOp
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Console as Console
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Ast.GoAst (GoType(..), sanitizeName)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprContext (ExprContext)
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar (AssocFoldPlan, ParPlan)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

explainRef :: Ref.Ref Boolean
explainRef = unsafePerformEffect (Ref.new false)

setExplainRouting :: Boolean -> Effect Unit
setExplainRouting enabled = Ref.write enabled explainRef

isExplainRoutingEnabled :: Unit -> Boolean
isExplainRoutingEnabled _ = unsafePerformEffect (Ref.read explainRef)

modLabel :: String -> String
modLabel = String.replaceAll (Pattern "_") (Replacement ".")

isForbiddenMod :: String -> Boolean
isForbiddenMod m =
  String.indexOf (Pattern "Effect") m == Just 0
    || String.indexOf (Pattern "Control.Monad.ST") m == Just 0
    || String.indexOf (Pattern "Data.Array.ST") m == Just 0
    || String.indexOf (Pattern "Data.Array.Partial") m == Just 0
    || String.indexOf (Pattern "Partial") m == Just 0
    || String.indexOf (Pattern "Unsafe") m == Just 0
    || String.indexOf (Pattern "Debug") m == Just 0
    || String.indexOf (Pattern "Foreign") m == Just 0

strip :: TcoExpr -> TcoExpr
strip expr@(TcoExpr _ syn) = case syn of
  Typed _ inner -> strip inner
  Syn.TypeApp inner _ -> strip inner
  _ -> expr

findRejectReason :: ExprContext -> TcoExpr -> String
findRejectReason ctx root = case go root of
  Just r -> r
  Nothing -> "BelowCostThreshold"
  where
  go e = case strip e of
    TcoExpr _ (EffectBind _ _ _ _) -> Just "ImpureEffect"
    TcoExpr _ (EffectPure _) -> Just "ImpureEffect"
    TcoExpr _ (EffectDefer _) -> Just "ImpureEffect"
    TcoExpr _ (PrimEffect _) -> Just "ImpureEffect"
    TcoExpr _ (UncurriedEffectApp _ _) -> Just "ImpureEffect"
    TcoExpr _ (UncurriedEffectAbs _ _) -> Just "ImpureEffect"
    TcoExpr _ (Fail _) -> Just "PartialFailBranch"
    TcoExpr _ PrimUndefined -> Just "PrimUndefined"
    TcoExpr _ (PrimOp (Op2 OpArrayIndex _ _)) -> Just "UnsafeArrayIndex"
    TcoExpr _ (PrimOp (Op1 _ a)) -> go a
    TcoExpr _ (PrimOp (Op2 _ a b)) -> case go a of
      Just r -> Just r
      Nothing -> go b
    TcoExpr _ (Var (Qualified mbMod (Ident nm))) ->
      case mbMod of
        Nothing ->
          if Map.member (sanitizeName nm) ctx.localPureWorkers then Nothing
          else Just ("UnknownLocalCall(" <> nm <> ")")
        Just (ModuleName m) ->
          let isLocal = String.replaceAll (Pattern ".") (Replacement "_") m == ctx.modNameStr
          in if isLocal then
               if Map.member (sanitizeName nm) ctx.localPureWorkers then Nothing
               else Just ("UnknownLocalCall(" <> nm <> ")")
             else if isForbiddenMod m then Just ("ImpureEffect(" <> m <> "." <> nm <> ")")
             else if isJust (Map.lookup (m <> "." <> nm) ctx.metadata.globalFunctions >>= _.pureWorker) then Nothing
             else if isKnownStd m then Nothing
             else Just ("UnknownExternalCall(" <> m <> "." <> nm <> ")")
    TcoExpr _ (Abs ps b) -> go (collectCurriedAbs ps b).body
    TcoExpr _ (UncurriedAbs _ b) -> go b
    TcoExpr _ (App f as) -> case go f of
      Just r -> Just r
      Nothing -> Array.findMap go (NEA.toArray as)
    TcoExpr _ (UncurriedApp f as) -> case go f of
      Just r -> Just r
      Nothing -> Array.findMap go as
    TcoExpr _ (Let _ _ v b) -> case go v of
      Just r -> Just r
      Nothing -> go b
    TcoExpr _ (LetRec _ bs b) -> case Array.findMap (\(Tuple _ rhs) -> go rhs) (NEA.toArray bs) of
      Just r -> Just r
      Nothing -> go b
    TcoExpr _ (Branch bs def) ->
      case Array.findMap (\(Pair c a) -> case go c of
        Just r -> Just r
        Nothing -> go a) (NEA.toArray bs) of
        Just r -> Just r
        Nothing -> case strip def of
          TcoExpr _ (Fail _) -> Nothing
          _ -> go def
    TcoExpr _ (Lit (LitArray es)) -> Array.findMap go es
    TcoExpr _ (Lit (LitRecord ps)) -> Array.findMap (\(Prop _ v) -> go v) ps
    TcoExpr _ (Accessor t _) -> go t
    TcoExpr _ (Update t ps) -> case go t of
      Just r -> Just r
      Nothing -> Array.findMap (\(Prop _ v) -> go v) ps
    TcoExpr _ (CtorSaturated _ _ _ _ fs) -> Array.findMap (\(Tuple _ v) -> go v) fs
    _ -> Nothing

  isKnownStd m =
    m == "Control.Category" || m == "Control.Semigroupoid" || m == "Data.Boolean" || m == "Data.Function"
      || m == "Data.Int" || m == "Data.Int.Bits" || m == "Data.Number" || m == "Data.Number.Format"
      || m == "Data.EuclideanRing" || m == "Data.Semiring" || m == "Data.Ring"
      || m == "Data.CommutativeRing" || m == "Data.DivisionRing" || m == "Data.Eq"
      || m == "Data.Ord" || m == "Data.Ordering" || m == "Data.HeytingAlgebra"
      || m == "Data.BooleanAlgebra" || m == "Data.Semigroup" || m == "Data.Monoid"
      || m == "Data.Tuple" || m == "Data.Maybe" || m == "Data.Either"
      || m == "Data.Show" || m == "Data.Bounded" || m == "Data.Enum"
      || m == "Data.Newtype" || m == "Data.Char" || m == "Data.Array"
      || m == "Data.String.CodeUnits" || m == "Data.String.CodePoints"
      || m == "Data.String.Common" || m == "Record"

reportArrayOp :: ExprContext -> String -> Maybe TcoExpr -> Maybe ParPlan -> Maybe ParPlan
reportArrayOp ctx opName mbCb plan =
  if not (isExplainRoutingEnabled unit) then plan
  else
    let
      msg = case plan of
        Just p ->
          "[gopurs-routing] " <> modLabel ctx.modNameStr <> " " <> opName
            <> ": tier=Nc_CPU cost=" <> show p.ops <> (if p.hasLoop then "+loop" else "")
            <> " minLen=" <> show p.minLen
        Nothing ->
          let reason = case mbCb of
                Just cb -> findRejectReason ctx cb
                Nothing -> "MissingCallback"
          in "[gopurs-routing] " <> modLabel ctx.modNameStr <> " " <> opName
               <> ": tier=1c reason=" <> reason
      _ = unsafePerformEffect (Console.error msg)
    in plan

reportFoldOp :: ExprContext -> GoType -> TcoExpr -> Maybe AssocFoldPlan -> Maybe AssocFoldPlan
reportFoldOp ctx accTy body plan =
  if not (isExplainRoutingEnabled unit) then plan
  else
    let
      msg = case plan of
        Just a ->
          "[gopurs-routing] " <> modLabel ctx.modNameStr <> " Data.Array.foldl(" <> a.op.opName
            <> "): tier=Nc_CPU cost=" <> show a.par.ops <> (if a.par.hasLoop then "+loop" else "")
            <> " minLen=" <> show a.par.minLen
        Nothing ->
          let reason = case accTy of
                TypeFloat64 -> "NonAssocFloatFold"
                TypeInt64 ->
                  let r = findRejectReason ctx body
                  in if r == "BelowCostThreshold" then "NonAssocOrBelowCostThreshold" else r
                _ -> "NonAssocFold"
          in "[gopurs-routing] " <> modLabel ctx.modNameStr <> " Data.Array.foldl"
               <> ": tier=1c reason=" <> reason
      _ = unsafePerformEffect (Console.error msg)
    in plan

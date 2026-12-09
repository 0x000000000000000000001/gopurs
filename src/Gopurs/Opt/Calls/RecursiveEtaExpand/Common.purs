module Gopurs.Opt.Calls.RecursiveEtaExpand.Common
  ( PromotedWorker
  , annotation
  , collectApp
  , collectLocalStateIdentityDicts
  , exprSizeCapped
  , exprSizeExceeds
  , freshLevel
  , isPureHoistable
  , isPureRhs
  , isPureTrivial
  , mapBindings
  , mentionsAnyLevel
  , peelOuterAbs
  , rebuildApp
  , rewrapTyped
  , strip
  ) where

import Prelude
import Control.Monad.State (State, get, put)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.Tuple (Tuple(..), snd)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType, Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Ref = Tuple (Maybe Ident) Level
type PromotedWorker =
  { origName :: Ident
  , workerName :: Ident
  , origArity :: Int
  , extraArity :: Int
  , totalArity :: Int
  , workerType :: ExprType
  }
collectLocalStateIdentityDicts :: BackendModule -> Set.Set String
collectLocalStateIdentityDicts mod =
  let
    allBinds = Array.concatMap _.bindings mod.bindings
    isQual m n e = case strip e of
      Var (Qualified (Just (ModuleName m')) (Ident n')) -> m' == m && n' == n
      _ -> false
    isLocalRef e = case strip e of
      Var (Qualified mbMod (Ident n)) ->
        if mbMod == Nothing || mbMod == Just mod.name then Just n else Nothing
      _ -> Nothing
    isApplyStateT e = case collectApp e of
      Just { head, args: [ inner ] } ->
        isQual "Control.Monad.State.Trans" "applyStateT" head && isQual "Data.Identity" "monadIdentity" inner
      _ -> false
    isApplicativeStateT e = case collectApp e of
      Just { head, args: [ inner ] } ->
        isQual "Control.Monad.State.Trans" "applicativeStateT" head && isQual "Data.Identity" "monadIdentity" inner
      _ -> false
    applyDicts = foldl
      (\acc (Tuple (Ident name) val) -> if isApplyStateT val then Set.insert name acc else acc)
      Set.empty
      allBinds
    isApply0Thunk e = case strip e of
      Abs params body ->
        let grouped = peelOuterAbs (NeutralExpr (Abs params body))
        in Array.length grouped.params == 1
          && (isApplyStateT grouped.body || case isLocalRef grouped.body of
                Just n -> Set.member n applyDicts
                Nothing -> false)
      _ -> false
    isStatePureFn e = case strip e of
      Abs params body ->
        let grouped = peelOuterAbs (NeutralExpr (Abs params body))
        in case grouped.params of
          [ Tuple _ aLvl, Tuple _ sLvl ] -> case strip grouped.body of
            CtorSaturated _ _ _ (Ident "Tuple") [ Tuple _ e0, Tuple _ e1 ] ->
              isLvl aLvl e0 && isLvl sLvl e1
            _ -> false
          _ -> false
      _ -> false
    isLvl l e = case strip e of
      Local _ l' -> l' == l
      _ -> false
    isInlinedStateApp val = case strip val of
      Lit (LitRecord props) ->
        let findProp k = Array.findMap (\(Prop p v) -> if p == k then Just v else Nothing) props
        in case findProp "Apply0", findProp "pure" of
          Just a0, Just p -> isApply0Thunk a0 && isStatePureFn p
          _, _ -> false
      CtorSaturated _ _ _ (Ident "Applicative") fields ->
        case map snd fields of
          [ a0, p ] -> isApply0Thunk a0 && isStatePureFn p
          _ -> false
      _ -> false
  in
    foldl
      (\acc (Tuple (Ident name) val) ->
        if isApplicativeStateT val || isInlinedStateApp val then Set.insert name acc else acc)
      Set.empty
      allBinds
mapBindings :: (NeutralExpr -> NeutralExpr) -> BackendModule -> BackendModule
mapBindings f mod = mod
  { bindings = map (\group -> group
      { bindings = map (\(Tuple name expr) -> Tuple name (f expr)) group.bindings }) mod.bindings
  }
strip :: NeutralExpr -> BackendSyntax NeutralExpr
strip (NeutralExpr syn) = case syn of
  Typed _ inner -> strip inner
  Syn.TypeApp inner _ -> strip inner
  _ -> syn
annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing
rewrapTyped :: NeutralExpr -> NeutralExpr -> NeutralExpr
rewrapTyped (NeutralExpr (Typed ty _)) inner = NeutralExpr (Typed ty inner)
rewrapTyped _ inner = inner
freshLevel :: State Int Level
freshLevel = do
  n <- get
  put (n + 1)
  pure (Level n)
peelOuterAbs :: NeutralExpr -> { params :: Array Ref, body :: NeutralExpr }
peelOuterAbs expr = case strip expr of
  Abs refs body ->
    let rest = peelOuterAbs body
    in { params: NEA.toArray refs <> rest.params, body: rest.body }
  _ -> { params: [], body: expr }
collectApp :: NeutralExpr -> Maybe { head :: NeutralExpr, args :: Array NeutralExpr }
collectApp expr = case strip expr of
  App fn args -> case collectApp fn of
    Just prior -> Just { head: prior.head, args: prior.args <> NEA.toArray args }
    Nothing -> Just { head: fn, args: NEA.toArray args }
  _ -> Nothing
rebuildApp :: NeutralExpr -> Array NeutralExpr -> NeutralExpr
rebuildApp head args = case NEA.fromArray args of
  Just nonEmpty -> NeutralExpr (App head nonEmpty)
  Nothing -> head
isPureTrivial :: NeutralExpr -> Boolean
isPureTrivial expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  PrimUndefined -> true
  _ -> false
isPureRhs :: NeutralExpr -> Boolean
isPureRhs expr = case strip expr of
  EffectBind _ _ _ _ -> false
  EffectPure _ -> false
  EffectDefer _ -> false
  PrimEffect _ -> false
  UncurriedEffectApp _ _ -> false
  _ -> true
isPureHoistable :: NeutralExpr -> Boolean
isPureHoistable expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  Abs _ _ -> true
  Accessor base _ -> isPureHoistable base
  App fn args -> isPureHoistable fn && all isPureHoistable args
  CtorSaturated _ _ _ _ fields -> all (isPureHoistable <<< snd) fields
  _ -> false
exprSizeCapped :: Int -> NeutralExpr -> Int
exprSizeCapped limit = go 0
  where
  go acc _ | acc > limit = acc
  go acc (NeutralExpr syn) = case syn of
    Typed _ inner -> go acc inner
    Syn.TypeApp inner _ -> go acc inner
    _ -> foldl go (acc + 1) syn
exprSizeExceeds :: Int -> NeutralExpr -> Boolean
exprSizeExceeds limit expr = exprSizeCapped limit expr > limit
mentionsAnyLevel :: Set.Set Level -> NeutralExpr -> Boolean
mentionsAnyLevel targets (NeutralExpr syn) = case syn of
  Local _ lvl -> Set.member lvl targets
  Abs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  UncurriedAbs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  UncurriedEffectAbs refs body ->
    let next = foldl (\s (Tuple _ l) -> Set.delete l s) targets refs
    in not (Set.isEmpty next) && mentionsAnyLevel next body
  Let _ lvl val body ->
    mentionsAnyLevel targets val || (let next = Set.delete lvl targets in not (Set.isEmpty next) && mentionsAnyLevel next body)
  EffectBind _ lvl val body ->
    mentionsAnyLevel targets val || (let next = Set.delete lvl targets in not (Set.isEmpty next) && mentionsAnyLevel next body)
  LetRec lvl bindings body ->
    let next = Set.delete lvl targets
    in not (Set.isEmpty next) && (any (mentionsAnyLevel next <<< snd) bindings || mentionsAnyLevel next body)
  _ -> any (mentionsAnyLevel targets) syn

module Gopurs.Opt.Calls.TailRecPure (emit) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level, Pair(..))

data PureRecMode
  = ModeTailRec
  | ModeIdentity
  | ModeMaybe
  | ModeEither

data PureStepPlan
  = PureLoop TcoExpr
  | PureDone TcoExpr
  | PureShortCircuit (Maybe TcoExpr) -- Nothing for Maybe.Nothing, Just e for Either.Left e
  | PureLet (Maybe Ident) Level TcoExpr PureStepPlan
  | PureBranch (Array (Tuple TcoExpr PureStepPlan)) PureStepPlan
  | PureFail String

type PurePlan =
  { mode :: PureRecMode
  , parameter :: String
  , stateType :: GoType
  , body :: PureStepPlan
  }

-- Lower saturated `tailRec` and `tailRecM` for pure standard MonadRec instances
-- (Either, Maybe, Identity) into a stack-allocated Go `for` loop with unboxed
-- state (including native Go record structs) and direct unboxed return values.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  { mode, callback, seed } <- recognizeCall fn args
  plan <- recognizePlan context mode callback seed
  pure (emitLoop translate context nextId seed plan)

recognizeCall :: TcoExpr -> Array TcoExpr -> Maybe { mode :: PureRecMode, callback :: TcoExpr, seed :: TcoExpr }
recognizeCall fn args = case unwrapTcoExpr fn of
  Accessor dict (GetProp "tailRecM") -> do
    mode <- pureMonadRecInstance dict
    case args of
      [ callback, seed ] -> Just { mode, callback, seed }
      _ -> Nothing
  _ -> case args of
    [ callback, seed ] | named "Control.Monad.Rec.Class" "tailRec" fn ->
      Just { mode: ModeTailRec, callback, seed }
    [ dict, callback, seed ] | named "Control.Monad.Rec.Class" "tailRecM" fn -> do
      mode <- pureMonadRecInstance dict
      Just { mode, callback, seed }
    _ -> Nothing

pureMonadRecInstance :: TcoExpr -> Maybe PureRecMode
pureMonadRecInstance expr
  | named "Control.Monad.Rec.Class" "monadRecEither" expr = Just ModeEither
  | named "Control.Monad.Rec.Class" "monadRecMaybe" expr = Just ModeMaybe
  | named "Control.Monad.Rec.Class" "monadRecIdentity" expr = Just ModeIdentity
  | otherwise = Nothing

recognizePlan :: ExprContext -> PureRecMode -> TcoExpr -> TcoExpr -> Maybe PurePlan
recognizePlan { metadata, modNameStr } mode callback seed = case unwrapTcoExpr callback of
  Abs args body -> do
    Tuple ident level <- case NEA.toArray args of
      [ param ] -> Just param
      _ -> Nothing
    plan <- analyze mode body
    let
      stateExprType = fromMaybe (getExprType seed) (extractFuncType callback >>= (\fnType -> Array.head fnType.fArgs))
      stateType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr stateExprType
    pure { mode, parameter: localId ident level, stateType, body: plan }
  _ -> Nothing

analyze :: PureRecMode -> TcoExpr -> Maybe PureStepPlan
analyze mode expression = case unwrapTcoExpr expression of
  Branch branches fallback -> PureBranch
    <$> traverse (\(Pair cond body) -> Tuple cond <$> analyze mode body) (NEA.toArray branches)
    <*> analyze mode fallback
  Let ident level binding body -> PureLet ident level binding <$> analyze mode body
  Fail msg -> Just (PureFail msg)
  CtorSaturated (Qualified owner _) _ _ (Ident name) fields -> case mode of
    ModeEither | owner == Just (ModuleName "Data.Either") -> case name, fields of
      "Left", [ Tuple _ errVal ] -> Just (PureShortCircuit (Just errVal))
      "Right", [ Tuple _ stepVal ] -> analyzeStep stepVal
      _, _ -> Nothing
    ModeMaybe | owner == Just (ModuleName "Data.Maybe") -> case name, fields of
      "Nothing", [] -> Just (PureShortCircuit Nothing)
      "Just", [ Tuple _ stepVal ] -> analyzeStep stepVal
      _, _ -> Nothing
    ModeIdentity | owner == Just (ModuleName "Data.Identity") && name == "Identity" -> case fields of
      [ Tuple _ stepVal ] -> analyzeStep stepVal
      _ -> Nothing
    ModeTailRec -> analyzeStep expression
    ModeIdentity -> analyzeStep expression
    _ -> Nothing
  _ -> case mode of
    ModeTailRec -> analyzeStep expression
    ModeIdentity -> analyzeStep expression
    _ -> Nothing

analyzeStep :: TcoExpr -> Maybe PureStepPlan
analyzeStep expression = case unwrapTcoExpr expression of
  Branch branches fallback -> PureBranch
    <$> traverse (\(Pair cond body) -> Tuple cond <$> analyzeStep body) (NEA.toArray branches)
    <*> analyzeStep fallback
  Let ident level binding body -> PureLet ident level binding <$> analyzeStep body
  CtorSaturated (Qualified owner _) _ _ (Ident name) fields
    | owner == Just (ModuleName "Control.Monad.Rec.Class") -> case name, fields of
        "Loop", [ Tuple _ val ] -> Just (PureLoop val)
        "Done", [ Tuple _ val ] -> Just (PureDone val)
        _, _ -> Nothing
  Fail msg -> Just (PureFail msg)
  _ -> Nothing

emitLoop :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> PurePlan -> ExprResult
emitLoop translate context@{ codegenStateRef, modNameStr } nextId seed plan =
  let
    seedRes = translate ((childContext context Nothing) { mbExpectedGoType = Just plan.stateType }) nextId seed
    seedCoerced = coerceGoExpr codegenStateRef modNameStr seedRes.expr seedRes.exprType plan.stateType
    suffix = show seedRes.nextId
    stateName = "tailRecPure_state_" <> suffix
    paramName = "tailRecPure_param_" <> suffix
    loopName = "tailRecPure_loop_" <> suffix
    retType = case plan.mode of
      ModeEither -> TypeStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ]
      ModeMaybe -> TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
      ModeTailRec -> TypeValue
      ModeIdentity -> TypeValue
    loopBound = Map.insert plan.parameter { name: paramName, goType: plan.stateType } context.bound
    bodyRes = emitPlan translate (context { bound = loopBound }) (seedRes.nextId + 1) stateName loopName plan.stateType plan.mode plan.body
    loopStmts =
      [ GoAssign stateName seedCoerced
      , GoFor loopName (Array.cons (GoAssign paramName (GoVar stateName)) bodyRes.statements)
      ]
  in
    { stmts: seedRes.stmts
    , expr: GoCall (GoFuncBlock [] loopStmts retType) []
    , exprType: retType
    , nextId: bodyRes.nextId
    }

emitPlan :: TranslateExpr -> ExprContext -> Int -> String -> String -> GoType -> PureRecMode -> PureStepPlan -> { statements :: Array GoExpr, nextId :: Int }
emitPlan translate context@{ codegenStateRef, modNameStr } nextId stateName loopName stateType mode = case _ of
  PureLoop value ->
    let res = translate ((childContext context Nothing) { mbExpectedGoType = Just stateType }) nextId value
    in
      { statements: flattenStmts res.stmts <>
          [ GoMutate stateName (coerceGoExpr codegenStateRef modNameStr res.expr res.exprType stateType)
          , GoContinue loopName
          ]
      , nextId: res.nextId
      }
  PureDone value ->
    let
      res = translate (childContext context Nothing) nextId value
      boxed = boxGoExpr codegenStateRef modNameStr res.expr res.exprType
      retExpr = case mode of
        ModeEither -> GoStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", boxed, rawGo "true" ]
        ModeMaybe -> GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ boxed, rawGo "true" ]
        ModeTailRec -> boxed
        ModeIdentity -> boxed
    in { statements: flattenStmts res.stmts <> [ GoReturn retExpr ], nextId: res.nextId }
  PureShortCircuit mbErr -> case mode, mbErr of
    ModeEither, Just errExpr ->
      let
        res = translate (childContext context Nothing) nextId errExpr
        boxed = boxGoExpr codegenStateRef modNameStr res.expr res.exprType
        retExpr = GoStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ] [ boxed, rawGo "gopurs_runtime.Value{}", rawGo "false" ]
      in { statements: flattenStmts res.stmts <> [ GoReturn retExpr ], nextId: res.nextId }
    ModeMaybe, Nothing ->
      let retExpr = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]
      in { statements: [ GoReturn retExpr ], nextId }
    _, _ -> { statements: [ GoCall (GoVar "panic") [ GoString "Invalid TailRecPure short-circuit" ] ], nextId }
  PureFail msg -> { statements: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId }
  PureLet ident level value body ->
    let
      res = translate (childContext context Nothing) (nextId + 1) value
      name = localId ident level <> "_trp_" <> show nextId
      bound' = Map.insert (localId ident level) { name, goType: res.exprType } context.bound
      rest = emitPlan translate (context { bound = bound' }) res.nextId stateName loopName stateType mode body
    in { statements: flattenStmts res.stmts <> [ GoAssign name res.expr ] <> rest.statements, nextId: rest.nextId }
  PureBranch branches fallback ->
    let
      parts = foldl
        (\acc (Tuple condition body) ->
          let
            test = translate (childContext context Nothing) acc.nextId condition
            branch = emitPlan translate context test.nextId stateName loopName stateType mode body
          in
            { statements: acc.statements <> [ GoBlock (flattenStmts test.stmts <>
                [ GoIfElse (coerceGoExpr codegenStateRef modNameStr test.expr test.exprType TypeBool) branch.statements [] ]) ]
            , nextId: branch.nextId
            })
        { statements: [], nextId }
        branches
      final = emitPlan translate context parts.nextId stateName loopName stateType mode fallback
    in { statements: parts.statements <> [ GoBlock final.statements ], nextId: final.nextId }

named :: String -> String -> TcoExpr -> Boolean
named moduleName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName moduleName) && target.name == name
  Nothing -> false

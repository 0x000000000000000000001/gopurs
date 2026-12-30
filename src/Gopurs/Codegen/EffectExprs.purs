module Gopurs.Codegen.EffectExprs
  ( bindEffect
  , pureValue
  , defer
  , primitive
  , wrap
  , wrapCachedInt
  , isCachedIntEffect
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import Gopurs.Ast.GoTypes (isBytesExprType)
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Opt.Effects.ImmediateFfiEffects as ImmediateFfiEffects
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Intrinsics.FoldableOps as FoldableOps
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, Literal(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendEffect(..), BackendSyntax(Abs, EffectDefer, Let, LetRec, Lit, Local, UncurriedEffectApp), Level)

bindEffect :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
bindEffect translate context nextId mbIdent lvl binding body =
  case ArrayOps.emitBindST translate context nextId mbIdent lvl binding body of
    Just result -> result
    Nothing -> case FoldableOps.emitScalarRefTraverseFold translate context nextId mbIdent lvl binding body of
      Just result -> result
      Nothing -> case FoldableOps.emitImmediateEffect translate context nextId mbIdent lvl binding body of
        Just result -> result
        Nothing -> case ImmediateFfiEffects.direct translate context nextId mbIdent lvl binding body of
          Just result -> result
          Nothing -> case ImmediateFfiEffects.invokeBoundThunk translate context nextId mbIdent lvl binding body of
            Just result -> result
            Nothing -> ordinaryBind translate context nextId mbIdent lvl binding body

ordinaryBind :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
ordinaryBind translate context@{ codegenStateRef, depth, modNameStr, bound, options: { isTail } } nextId mbIdent lvl binding body =
  let
    stripEffectDefer (TcoExpr a syn) = case unwrapTcoExpr (TcoExpr a syn) of
      EffectDefer inner -> let Tuple _ i = stripEffectDefer inner in Tuple true i
      Abs _ inner -> let Tuple _ i = stripEffectDefer inner in Tuple true i
      Let ident lvl_ val body_ -> let Tuple stripped i = stripEffectDefer body_ in Tuple stripped (TcoExpr a (Let ident lvl_ val i))
      LetRec lvl_ bindings_ body_ -> let Tuple stripped i = stripEffectDefer body_ in Tuple stripped (TcoExpr a (LetRec lvl_ bindings_ i))
      _ -> Tuple false (TcoExpr a syn)
    Tuple wasStripped realBinding = stripEffectDefer binding
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    bindingContext = context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
    executedBinding = if wasStripped then Nothing else ImmediateEffectBranches.emit translate bindingContext (nextId + 1) realBinding
    isDirectBinding = isJust executedBinding || isEffectNode realBinding || wasStripped
    resBinding = case executedBinding of
      Just result -> result
      Nothing ->
        let effBindCtx = if isDirectBinding then bindingContext else bindingContext { options = { isTail: false, inEffectBlock: false } }
        in translate effBindCtx (nextId + 1) realBinding
    bindingGoType = if isDirectBinding then resBinding.exprType else TypeValue
    typedBindingExpr = case bindingGoType, resBinding.expr of
      TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resBinding.expr ]
      _, _ -> resBinding.expr
    newBound = Map.insert originalName { name, goType: bindingGoType } bound
    newLocalExprTypes = case DirectEffects.resolveEffectResultType context realBinding of
      Just innerTy -> Map.insert originalName innerTy context.localExprTypes
      Nothing -> case inferSTArrayExprType context realBinding resBinding.expr of
        Just innerTy -> Map.insert originalName innerTy context.localExprTypes
        Nothing -> context.localExprTypes
    bodyContext = context { depth = (depth + 1), bound = newBound, localExprTypes = newLocalExprTypes, tcoIdent = Nothing, options = { isTail, inEffectBlock: true } }
    executedBody = ImmediateEffectBranches.emit translate bodyContext resBinding.nextId body
    opaqueBody = case executedBody of
      Just _ -> false
      Nothing -> not (isEffectNode body)
    resBody = case executedBody of
      Just result -> result
      Nothing ->
        let effectiveBodyCtx = if opaqueBody then bodyContext { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyContext
        in translate effectiveBodyCtx resBinding.nextId body
    bindingExpr =
      if isDirectBinding then typedBindingExpr
      else executeIfOpaque realBinding (boxGoExpr codegenStateRef modNameStr resBinding.expr resBinding.exprType)
    bodyExpr = case executedBody of
      Just _ -> resBody.expr
      Nothing -> if opaqueBody then executeIfOpaque body (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) else resBody.expr
    bodyType = if opaqueBody then TypeValue else resBody.exprType
  in
    { stmts: resBinding.stmts <> StmtLeaf (GoAssign name bindingExpr) <> resBody.stmts, expr: bodyExpr, exprType: bodyType, nextId: resBody.nextId }

pureValue :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
pureValue translate context@{ depth, mbExpectedExprType } nextId binding =
  let
    expectedInnerInt = case mbExpectedExprType >>= effectInnerType >>= effectInnerType of
      Just Int -> true
      _ -> false
    expectedScalar = case mbExpectedExprType >>= effectInnerType of
      Just Int -> Just (Tuple Int TypeInt64)
      Just Number -> Just (Tuple Number TypeFloat64)
      Just Boolean -> Just (Tuple Boolean TypeBool)
      Just String -> Just (Tuple String TypeString)
      Just ty | isBytesExprType ty -> Just (Tuple ty TypeBytes)
      _ -> Nothing
    innerContext = context
      { depth = (depth + 1), tcoIdent = Nothing, loopCtx = []
      , options = { isTail: false, inEffectBlock: false }
      , mbExpectedExprType = map (\(Tuple et _) -> et) expectedScalar
      , mbExpectedGoType = case expectedScalar of
          Just (Tuple _ gt) -> Just gt
          Nothing -> context.mbExpectedGoType
      }
    wrapped = if expectedInnerInt && isEffectNode binding then
      Just (wrapIntAction translate (innerContext { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId binding)
      else wrapCachedInt translate (innerContext { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId binding
  in
    case wrapped of
      Just result -> result
      Nothing -> translate innerContext nextId binding

defer :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
defer translate context@{ codegenStateRef, depth, modNameStr } nextId binding =
  let
    bindingContext = context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
    executed = ImmediateEffectBranches.emit translate bindingContext nextId binding
    resBinding = case executed of
      Just result -> result
      Nothing ->
        let effCtx = if isEffectNode binding then bindingContext else bindingContext { options = { isTail: false, inEffectBlock: false } }
        in translate effCtx nextId binding
    boxed = boxGoExpr codegenStateRef modNameStr resBinding.expr resBinding.exprType
    bodyExpr = case executed of
      Just _ -> boxed
      Nothing -> executeIfOpaque binding boxed
    funcExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
      [ GoFuncBlock [ Tuple "_" TypeValue ]
          (flattenStmts resBinding.stmts <> [ GoReturn bodyExpr ])
          TypeValue
      ]
  in
    { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBinding.nextId }

primitive :: TranslateExpr -> ExprContext -> Int -> BackendEffect TcoExpr -> ExprResult
primitive translate context@{ codegenStateRef, depth, modNameStr } nextId eff =
  case eff of
  EffectRefNew a ->
    let
      resA = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId a
    in
      { stmts: resA.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "NewSTRef")
          [ boxGoExpr codegenStateRef modNameStr resA.expr resA.exprType ]
      , exprType: TypeValue
      , nextId: resA.nextId + 1
      }
  EffectRefRead a ->
    let
      resA = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId a
    in
      { stmts: resA.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ReadSTRef")
          [ boxGoExpr codegenStateRef modNameStr resA.expr resA.exprType ]
      , exprType: TypeValue
      , nextId: resA.nextId
      }
  EffectRefWrite ref val ->
    let
      resRef = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId ref
      resVal = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) resRef.nextId val
    in
      { stmts: resRef.stmts <> resVal.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "WriteSTRef")
          [ boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType
          , boxGoExpr codegenStateRef modNameStr resVal.expr resVal.exprType
          ]
      , exprType: TypeValue
      , nextId: resVal.nextId
      }

wrap :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
wrap translate context nextId tcoExpr =
  let
    expectedEffect = case context.mbExpectedExprType of
      Just ty | (effectInnerType ty >>= effectInnerType) == Just Int -> Just ty
      _ -> Nothing
    res = translate (context { options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = expectedEffect, mbExpectedGoType = Nothing }) nextId tcoExpr
  in
    { stmts: StmtEmpty, expr: boxedAction context res, exprType: TypeValue, nextId: res.nextId }

-- ModuleBindings calls this only for values initialized by a cached getter.
-- Match exactly the effect syntax wrap already defers: aliases, factories and
-- EffectDefer retain their existing construction/evaluation boundaries.
wrapCachedInt :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
wrapCachedInt translate context nextId expression = do
  guard (isCachedIntEffect expression)
  pure (wrapIntAction translate context nextId expression)

isCachedIntEffect :: TcoExpr -> Boolean
isCachedIntEffect expression =
  effectInnerType (getExprType expression) == Just Int && isEffectNode expression

effectInnerType :: ExprType -> Maybe ExprType
effectInnerType = case _ of
  ADT "Effect.Effect" _ [ inner ] -> Just inner
  TypeApp (ADT "Effect.Effect" _ []) [ inner ] -> Just inner
  ADT "Control.Monad.ST.Internal.ST" _ [ _, inner ] -> Just inner
  TypeApp (ADT "Control.Monad.ST.Internal.ST" _ [ _ ]) [ inner ] -> Just inner
  TypeApp (ADT "Control.Monad.ST.Internal.ST" _ []) [ _, inner ] -> Just inner
  _ -> Nothing

inferSTArrayExprType :: ExprContext -> TcoExpr -> GoExpr -> Maybe ExprType
inferSTArrayExprType context realBinding goExpr = case goExpr of
  GoCall (GoSelector (GoVar "gopurs_runtime") fnName) _ -> case fnName of
    "STArrayThawInts" -> Just (stArrayOf Int)
    "STArrayUnsafeThawInts" -> Just (stArrayOf Int)
    "STArrayReplicateInt" -> Just (stArrayOf Int)
    "STArrayRangeInt" -> Just (stArrayOf Int)
    "STArrayThawFloats" -> Just (stArrayOf Number)
    "STArrayUnsafeThawFloats" -> Just (stArrayOf Number)
    "STArrayReplicateFloat" -> Just (stArrayOf Number)
    "STArrayThawBools" -> Just (stArrayOf Boolean)
    "STArrayUnsafeThawBools" -> Just (stArrayOf Boolean)
    "STArrayReplicateBool" -> Just (stArrayOf Boolean)
    "STArrayThawStrings" -> Just (stArrayOf String)
    "STArrayUnsafeThawStrings" -> Just (stArrayOf String)
    "STArrayReplicateString" -> Just (stArrayOf String)
    "STArrayClone" -> case unwrapTcoExpr realBinding of
      UncurriedEffectApp _ [ arrArg ] -> case unwrapTcoExpr arrArg of
        Local ident lvl -> Map.lookup (localId ident lvl) context.localExprTypes
        _ -> Nothing
      _ -> Nothing
    "STArrayUnsafeThaw" -> inferFromThawArg realBinding
    "STArrayThaw" -> inferFromThawArg realBinding
    _ -> Nothing
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") fnName) _) _
    | fnName == "STArrayThawTyped" || fnName == "STArrayUnsafeThawTyped" || fnName == "STArrayReplicateTyped" ->
        inferFromThawArg realBinding
  _ -> Nothing
  where
  stArrayOf elem = ADT "Data.Array.ST.STArray" [] [ Any, elem ]
  fromArrayTy = case _ of
    Array elem -> Just elem
    TypeApp (Array _) [ elem ] -> Just elem
    _ -> Nothing
  inferFromThawArg e = case unwrapTcoExpr e of
    UncurriedEffectApp _ [ xs ] ->
      let
        fromXsTy = fromArrayTy (getExprType xs)
        fromLocal = case unwrapTcoExpr xs of
          Local ident lvl -> Map.lookup (localId ident lvl) context.localExprTypes >>= fromArrayTy
          _ -> Nothing
        fromLit = case unwrapTcoExpr xs of
          Lit (LitArray elems) -> case Array.head elems of
            Just firstElem -> case getExprType firstElem of
              Any -> Nothing
              et -> Just et
            Nothing -> Nothing
          _ -> Nothing
      in map stArrayOf (case fromXsTy of
           Just t -> Just t
           Nothing -> case fromLocal of
             Just t -> Just t
             Nothing -> fromLit)
    _ -> Nothing

wrapIntAction :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
wrapIntAction translate context nextId expression =
  let
    effectIntType = ADT "Effect.Effect" [ "Effect", "Effect" ] [ Int ]
    result = translate (context { options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Just effectIntType, mbExpectedGoType = Nothing }) nextId expression
    -- Translate once, retaining the original boxed body as an independent
    -- entry point. Each invocation executes exactly one of these bodies.
    nativeResult = case result.exprType, result.expr of
      TypeInt64, value -> Just value
      TypeValue, GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ value ] -> Just value
      _, _ -> Nothing
    flatStmts = flattenStmts result.stmts
    canInlineDual = Array.length flatStmts <= 4 && not (Array.any stmtHasNestedClosure flatStmts)
  in
    case nativeResult of
      Just value
        | canInlineDual ->
            let
              native = GoFuncBlock [] (flatStmts <> [ GoReturn value ]) TypeInt64
              action = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedAction context result, native ]
            in
              { stmts: StmtEmpty, expr: action, exprType: TypeValue, nextId: result.nextId }
        | otherwise ->
            let
              nativeVar = "__native_act_" <> show result.nextId
              native = GoFuncBlock [] (flatStmts <> [ GoReturn value ]) TypeInt64
              boxed = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                [ GoFuncBlock [ Tuple "_" TypeValue ]
                    [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoCall (GoVar nativeVar) [] ]) ]
                    TypeValue
                ]
              action = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxed, GoVar nativeVar ]
            in
              { stmts: StmtLeaf (GoAssign nativeVar native), expr: action, exprType: TypeValue, nextId: result.nextId + 1 }
      -- Boxed dynamic results retain the FFI's complete Unbox semantics.
      -- Reuse this translation even when it cannot provide a native entry.
      Nothing -> { stmts: StmtEmpty, expr: boxedAction context result, exprType: TypeValue, nextId: result.nextId }
  where
  stmtHasNestedClosure = case _ of
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoAssign _ rhs -> stmtHasNestedClosure rhs
    GoMutate _ rhs -> stmtHasNestedClosure rhs
    GoReturn rhs -> stmtHasNestedClosure rhs
    GoCall fn args -> stmtHasNestedClosure fn || Array.any stmtHasNestedClosure args
    GoBlock inner -> Array.any stmtHasNestedClosure inner
    GoIfElse cond y n -> stmtHasNestedClosure cond || Array.any stmtHasNestedClosure y || Array.any stmtHasNestedClosure n
    GoFor _ inner -> Array.any stmtHasNestedClosure inner
    GoForRange _ inner -> Array.any stmtHasNestedClosure inner
    _ -> false

boxedAction :: ExprContext -> ExprResult -> GoExpr
boxedAction { codegenStateRef, modNameStr } result =
  GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
    [ GoFuncBlock [ Tuple "_" TypeValue ]
        (flattenStmts result.stmts <> [ GoReturn (boxGoExpr codegenStateRef modNameStr result.expr result.exprType) ])
        TypeValue
    ]

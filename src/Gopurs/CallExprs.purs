module Gopurs.CallExprs
  ( application
  , uncurriedApplication
  , effectApplication
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldMap)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.ArrayProducerFold as ArrayProducerFold
import Gopurs.ArrayIntrinsics as ArrayIntrinsics
import Gopurs.ArrayConcat as ArrayConcat
import Gopurs.ArrayIntrinsics.Callback as Callback
import Gopurs.ArrayTraverse as ArrayTraverse
import Gopurs.ArrayIndexedFold as ArrayIndexedFold
import Gopurs.ArrayEquality as ArrayEquality
import Gopurs.ScalarArrayFold as ScalarArrayFold
import Gopurs.ArrayRangeFold as ArrayRangeFold
import Gopurs.CodePointFold as CodePointFold
import Gopurs.CodePointTakeFold as CodePointTakeFold
import Gopurs.StringConcatFold as StringConcatFold
import Gopurs.ArraySort as ArraySort
import Gopurs.ArrayOps as ArrayOps
import Gopurs.FoldableOps as FoldableOps
import Gopurs.ObjectOps as ObjectOps
import Gopurs.StringOps as StringOps
import Gopurs.MapOps as MapOps
import Gopurs.ListOps as ListOps
import Gopurs.LazyOps as LazyOps
import Gopurs.RecordOps as RecordOps
import Gopurs.NumericOps as NumericOps
import Gopurs.ObjectTraverse as ObjectTraverse
import Gopurs.TailRecEffect as TailRecEffect
import Gopurs.TailRecPure as TailRecPure
import Gopurs.PrivateSTRegions as PrivateSTRegions
import Gopurs.CallAnalysis (CallTarget, collectGoSpine, getGoSpineArgs, curriedTarget, qualifiedTarget)
import Gopurs.CallArguments (Arguments, applyBoxed, applyBoxedIter)
import Gopurs.CallArguments as CallArguments
import Gopurs.FunctionFusion as FunctionFusion
import Gopurs.CodegenState (FunctionInfo)
import Gopurs.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, LiftedLocal, LoopTarget, TranslateExpr, StmtTree(..), childContext)
import Gopurs.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr, sanitizeName)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.GoFunctions (hasNativeRecordArgument, nativeCallbackCall)
import Gopurs.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..))

application :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
application translate context nextId expression =
  let
    Tuple fn spine = collectGoSpine expression
    args = getGoSpineArgs spine
  in
    -- Curried calls give a tail jump priority over intrinsic recognition.
    case tailTarget context fn of
      Just target -> tailCall translate context nextId expression args target
      Nothing -> case ObjectTraverse.emit translate context nextId (qualifiedTarget fn) args of
        Just result -> result
        Nothing -> case TailRecEffect.emit translate context nextId fn args of
          Just result -> result
          Nothing -> case TailRecPure.emit translate context nextId fn args of
            Just result -> result
            Nothing -> case PrivateSTRegions.emit translate context nextId fn args of
              Just result -> result
              Nothing -> regularApplication fn args
  where
  regularApplication fn args = case producerFold fn args of
    Just result -> result
    Nothing -> sortedApplication fn args

  producerFold fn args = if not (ArrayProducerFold.onlyCurried expression) then Nothing else case args of
    [ producer ] | ArrayProducerFold.compatibleIntArray producer -> do
      info <- directFunction context (curriedTarget context.bound fn) 1
      descriptor <- info.arrayFold
      case ArrayProducerFold.emit translate context nextId descriptor producer of
        Just r -> Just r
        Nothing -> ArrayProducerFold.emitValueFold translate context nextId descriptor (GoRef info.reference) producer
    [ producer ] | getExprType producer == String -> do
      info <- directFunction context (curriedTarget context.bound fn) 1
      if info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeInt64 && CodePointFold.compatibleT (Func [ String ] Int) fn then do
        descriptor <- info.codePointFold
        case CodePointTakeFold.emit translate context nextId descriptor producer of
          Just result -> Just result
          Nothing -> StringConcatFold.emit translate context nextId descriptor producer
        else Nothing
    _ -> case CodePointFold.extractInlineDescriptor expression of
      Just { descriptor, input } ->
        case CodePointTakeFold.emit translate context nextId descriptor input of
          Just result -> Just result
          Nothing -> StringConcatFold.emit translate context nextId descriptor input
      Nothing -> Nothing

  sortedApplication fn args = case ArraySort.emit translate context nextId fn args of
    Just result -> result
    Nothing -> case ArrayOps.emit translate context nextId expression fn args of
      Just result -> result
      Nothing -> case FoldableOps.emit translate context nextId expression fn args of
        Just result -> result
        Nothing -> case ObjectOps.emit translate context nextId expression fn args of
          Just result -> result
          Nothing -> case StringOps.emit translate context nextId expression fn args of
            Just result -> result
            Nothing -> case MapOps.emit translate context nextId expression fn args of
              Just result -> result
              Nothing -> case ListOps.emit translate context nextId expression fn args of
                Just result -> result
                Nothing -> case LazyOps.emit translate context nextId expression fn args of
                  Just result -> result
                  Nothing -> case RecordOps.emit translate context nextId expression fn args of
                    Just result -> result
                    Nothing -> case NumericOps.emit translate context nextId expression fn args of
                      Just result -> result
                      Nothing -> case emitSemigroupoidFn translate context nextId fn args of
                        Just result -> result
                        Nothing -> scalarApplication fn args

  scalarApplication fn args = case scalarFold translate context nextId fn args of
    Just result -> result
    Nothing -> arrayApplication fn args

  arrayApplication fn args = case ArrayEquality.emit translate context nextId fn args of
    Just result -> result
    Nothing -> case ArrayTraverse.emit translate context nextId fn args of
        Just result -> result
        Nothing ->
          let target = curriedTarget context.bound fn
          in case ArrayIntrinsics.recognize ArrayIntrinsics.Curried context.modNameStr target (Array.length args) of
            Just intrinsic ->
              ArrayIntrinsics.emitCurried translate context nextId fn args intrinsic
            Nothing -> case liftedFunction context target (Array.length args) of
              Just lifted ->
                let translated = directArguments translate context nextId lifted.fArgs args
                    remFnTy = case extractExprFuncType (getExprType fn) of
                      Just sig | lifted.arity <= Array.length sig.fArgs -> functionResultAfter lifted.arity sig
                      _ -> Any
                    remArgTys = map getExprType (Array.drop lifted.arity args)
                in nativeCallWithPrefix context (GoRef lifted.ref) lifted.captures lifted.fArgs lifted.fRet lifted.arity remFnTy remArgTys translated
              Nothing -> case directFunction context target (Array.length args) of
                Just info ->
                  let translated = directArguments translate context nextId info.fArgs args
                      remFnTy = case extractExprFuncType (getExprType fn) of
                        Just sig | info.arity <= Array.length sig.fArgs -> functionResultAfter info.arity sig
                        _ -> Any
                      remArgTys = map getExprType (Array.drop info.arity args)
                  in nativeCall context (GoRef info.reference) info.fArgs info.fRet info.arity remFnTy remArgTys translated
                Nothing -> curriedCall translate context nextId fn args

emitSemigroupoidFn :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSemigroupoidFn translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { outer, inner, xArg, rest } <- matchSemigroupoidCompose fn args
  case xArg of
    Just xExpr ->
      let
        TcoExpr ann _ = fn
        applyOrBeta fnExpr argExpr = case unwrapTcoExpr fnExpr of
          Abs params body -> case NEA.toArray params of
            [ Tuple pId pLvl ] -> TcoExpr ann (Let pId pLvl argExpr body)
            _ -> TcoExpr ann (App fnExpr (NEA.singleton argExpr))
          _ -> TcoExpr ann (App fnExpr (NEA.singleton argExpr))
        composed = applyOrBeta outer (applyOrBeta inner xExpr)
        finalExpr = case NEA.fromArray rest of
          Just restNea -> TcoExpr ann (App composed restNea)
          Nothing -> composed
      in Just (translate context nextId finalExpr)
    Nothing ->
      let
        isIntFn e = case extractExprFuncType (getExprType e) of
          Just { fArgs: [ Int ], fRet: Int } -> true
          _ -> false
        ro = translate (childContext context Nothing) nextId outer
        ri = translate (childContext context Nothing) ro.nextId inner
        oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
        iBox = boxGoExpr codegenStateRef modNameStr ri.expr ri.exprType
        suffix = show ri.nextId
        oVar = "compose_outer_" <> suffix
        iVar = "compose_inner_" <> suffix
        xVar = "compose_x_" <> suffix
      in
        if isIntFn outer && isIntFn inner then
          Just
            { stmts: ro.stmts <> ri.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ComposeIntFn") [ oBox, iBox ]
            , exprType: TypeValue
            , nextId: ri.nextId + 1
            }
        else
          Just
            { stmts: ro.stmts <> ri.stmts <> StmtLeaf (GoAssign oVar oBox) <> StmtLeaf (GoAssign iVar iBox)
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                [ GoFuncLit [ Tuple xVar TypeValue ] []
                    (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                      [ GoVar oVar
                      , GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar iVar, GoVar xVar ]
                      ])
                    TypeValue
                ]
            , exprType: TypeValue
            , nextId: ri.nextId + 1
            }
  where
  matchSemigroupoidCompose fnExpr callArgs = case unwrapTcoExpr fnExpr of
    Accessor base (GetProp "compose") -> do
      baseTarget <- qualifiedTarget base
      if baseTarget.mbMod == Just (ModuleName "Control.Semigroupoid") && baseTarget.name == "semigroupoidFn" then pure unit else Nothing
      outer <- Array.index callArgs 0
      inner <- Array.index callArgs 1
      pure { outer, inner, xArg: Array.index callArgs 2, rest: Array.drop 3 callArgs }
    _ -> do
      target <- qualifiedTarget fnExpr
      isFlipped <-
        if target.mbMod == Just (ModuleName "Control.Semigroupoid") then
          if target.name == "compose" || String.indexOf (Pattern "compose__") target.name == Just 0 then Just false
          else if target.name == "composeFlipped" || String.indexOf (Pattern "composeFlipped__") target.name == Just 0 then Just true
          else Nothing
        else Nothing
      dict <- Array.index callArgs 0
      dictTarget <- qualifiedTarget dict
      if dictTarget.mbMod == Just (ModuleName "Control.Semigroupoid") && dictTarget.name == "semigroupoidFn" then pure unit else Nothing
      fArg <- Array.index callArgs 1
      gArg <- Array.index callArgs 2
      let Tuple outer inner = if isFlipped then Tuple gArg fArg else Tuple fArg gArg
      pure { outer, inner, xArg: Array.index callArgs 3, rest: Array.drop 4 callArgs }

scalarFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
scalarFold translate context nextId fn args = case CodePointFold.emit translate context nextId fn args of
  Just fused -> Just fused
  Nothing -> case ArrayRangeFold.emit translate context nextId fn args of
    Just fused -> Just fused
    Nothing -> case ScalarArrayFold.emit translate context nextId fn args of
      Just folded -> Just folded
      Nothing -> case ArrayProducerFold.emitIndexedFoldLanes translate context nextId fn args of
        Just folded -> Just folded
        Nothing -> ArrayIndexedFold.emit translate context nextId fn args

-- Only a published native predicate slot enables lambda lowering here. Other
-- calls retain their current translation. Capture every argument in source
-- order before entering the worker, including boxed callback factories.
directArguments :: TranslateExpr -> ExprContext -> Int -> Array GoType -> Array TcoExpr -> Arguments
directArguments translate context@{ codegenStateRef, modNameStr } nextId expected args =
  let predicateType = TypeFunc [ TypeInt64 ] TypeBool
  in if Array.elem predicateType expected then
    CallArguments.capture { prefix: "nativePredicate_arg_", markUsed: false }
      (\index argumentId arg ->
        let
          native = if Array.index expected index == Just predicateType && getExprType arg == Func [ Int ] Boolean then
            Callback.nativeLambda translate context argumentId 1 arg
            else Nothing
          result = case native of
            Just callback@{ expr: GoFuncLit params statements returned resultType } ->
              callback
                { expr = GoFuncLit params statements (coerceGoExpr codegenStateRef modNameStr returned resultType TypeBool) TypeBool
                , exprType = predicateType }
            _ -> translate (childContext context Nothing) argumentId arg
        in if Array.index expected index == Just predicateType then
          result { expr = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType predicateType, exprType = predicateType }
          else result)
      nextId args
    -- A unary native consumer has no later argument evaluation across which
    -- array materialization could move. In particular concat's empty-side
    -- alias must not be copied early relative to another argument factory.
    else if expected == [ TypeNativeArray TypeInt64 ] && Array.length args == 1 then CallArguments.capture { prefix: "nativeArray_arg_", markUsed: false }
      (\index argumentId arg ->
        let native = if Array.index expected index == Just (TypeNativeArray TypeInt64) then
              ArrayConcat.nativeArgument translate context argumentId arg
              else Nothing
        in case native of
          Just result -> result
          Nothing -> translate ((childContext context Nothing)
            { mbExpectedGoType = Just (TypeNativeArray TypeInt64) }) argumentId arg)
      nextId args
    else Array.foldl
      (\acc (Tuple index arg) ->
        let
          preserveBoxedString = case Array.index expected index, unwrapTcoExpr arg of
            Just TypeValue, Local ident level | getExprType arg == String ->
              case Map.lookup (localId ident level) context.bound of
                Just binding -> binding.goType == TypeValue
                Nothing -> false
            _, _ -> false
          argExpectedGo = case Array.index expected index of
            Just t@(TypeFunc _ _) -> Just t
            Just TypeValue | isConstructedComposite arg -> Just TypeValue
            Just t@(TypeStructPointer _) | isConstructedComposite arg -> Just t
            _ -> if preserveBoxedString then Just TypeValue else Nothing
          argCtx = (childContext context Nothing)
            { mbExpectedGoType = argExpectedGo }
          result = translate argCtx acc.nextId arg
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      (Array.mapWithIndex Tuple args)

liftedFunction :: ExprContext -> Maybe CallTarget -> Int -> Maybe LiftedLocal
liftedFunction { liftedLocals } target count = do
  { mbMod, name } <- target
  if mbMod /= Nothing then Nothing
  else do
    lifted <- Map.lookup name liftedLocals
    if count >= lifted.arity && lifted.arity >= 1 then Just lifted else Nothing

-- A direct worker must be saturated; partial calls retain the boxed path.
directFunction :: ExprContext -> Maybe CallTarget -> Int -> Maybe FunctionInfo
directFunction { metadata, modNameStr, moduleFunctions } target count = do
  { mbMod, name } <- target
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  info <- if isLocal then Map.lookup name moduleFunctions
    else do
      mn <- mbMod
      Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
  if count >= info.arity && info.arity >= 1 then Just info else Nothing

curriedCall :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
curriedCall translate context@{ codegenStateRef, metadata, modNameStr } nextId fn args =
  let
    resFn = translate (childContext context Nothing) nextId fn
    argumentTypes = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr <<< getExprType) args
  in
    case resFn.exprType of
      TypeFunc fArgs fRet | Array.length args >= Array.length fArgs ->
        let translated = CallArguments.translate translate context Nothing { stmts: resFn.stmts, nextId: resFn.nextId } args
            arity = Array.length fArgs
            remFnTy = case extractExprFuncType (getExprType fn) of
              Just sig | arity <= Array.length sig.fArgs -> functionResultAfter arity sig
              _ -> Any
            remArgTys = map getExprType (Array.drop arity args)
        in nativeCall context resFn.expr fArgs fRet arity remFnTy remArgTys translated
      _ | Array.length args <= 5 && hasNativeRecordArgument argumentTypes ->
        recordCallbackCall translate context resFn args
      _ ->
        let
          translated = translateBoxedComposites translate context (Just Any) { stmts: resFn.stmts, nextId: resFn.nextId } args
          boxedArgs = CallArguments.boxRemaining context 0 translated
          applyFn = if FunctionFusion.isIntEndoIteratorCall (getExprType fn) (map getExprType args)
            then applyBoxedIter
            else applyBoxed
          expr = applyFn (boxGoExpr codegenStateRef modNameStr resFn.expr resFn.exprType) boxedArgs
        in
          { stmts: translated.stmts, expr, exprType: TypeValue, nextId: translated.nextId }

recordCallbackCall :: TranslateExpr -> ExprContext -> ExprResult -> Array TcoExpr -> ExprResult
recordCallbackCall translate context@{ codegenStateRef, modNameStr } fn args =
  let
    fnName = "__callback_fn_" <> show fn.nextId
    captured = CallArguments.capture { prefix: "__callback_arg_", markUsed: false }
      (\_ nextId arg ->
        let result = translate (childContext context Nothing) nextId arg
        -- A Go short declaration would default an untyped numeric literal to
        -- int/float64. Preserve its declared native ABI before capturing it.
        in result { expr = case result.exprType of
          TypeInt64 -> GoCall (GoVar "int64") [ result.expr ]
          TypeFloat64 -> GoCall (GoVar "float64") [ result.expr ]
          TypeUint32 -> GoCall (GoVar "uint32") [ result.expr ]
          _ -> result.expr
        })
      (fn.nextId + 1) args
    fnExpr = GoVar fnName
    fallback = applyBoxed fnExpr (CallArguments.boxRemaining context 0 captured)
    expr = if hasNativeRecordArgument captured.exprTypes then
      nativeCallbackCall fnExpr captured.exprTypes captured.exprs fallback
      else fallback
  in
    { stmts: fn.stmts
        <> StmtLeaf (GoAssign fnName (boxGoExpr codegenStateRef modNameStr fn.expr fn.exprType))
        <> captured.stmts
    , expr
    , exprType: TypeValue
    , nextId: captured.nextId
    }

-- Coerce the native prefix and apply any surplus arguments to its boxed
-- result. Boxing surplus arguments stays before prefix coercion, as before.
nativeCall :: ExprContext -> GoExpr -> Array GoType -> GoType -> Int -> ExprType -> Array ExprType -> Arguments -> ExprResult
nativeCall context fn = nativeCallWithPrefix context fn []

nativeCallWithPrefix :: ExprContext -> GoExpr -> Array GoExpr -> Array GoType -> GoType -> Int -> ExprType -> Array ExprType -> Arguments -> ExprResult
nativeCallWithPrefix context@{ codegenStateRef, modNameStr } fn prefix expected ret arity remFnTy remArgTys args =
  let
    remaining = CallArguments.boxRemaining context arity args
    callArgs = prefix <> CallArguments.coercePrefixBorrow context arity expected args
    call = GoCall fn callArgs
    applyFn = if FunctionFusion.isIntEndoIteratorCall remFnTy remArgTys then applyBoxedIter else applyBoxed
    expr = if Array.null remaining then call else applyFn (boxGoExpr codegenStateRef modNameStr call ret) remaining
    exprType = if Array.null remaining then ret else TypeValue
  in
    { stmts: args.stmts, expr, exprType, nextId: args.nextId }

uncurriedApplication :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> ExprResult
uncurriedApplication translate context nextId expression fn args =
  -- Uncurried calls recognize intrinsics before considering a tail jump.
  case ArraySort.emit translate context nextId fn args of
    Just result -> result
    Nothing -> case ArrayOps.emit translate context nextId expression fn args of
      Just result -> result
      Nothing -> case ObjectOps.emit translate context nextId expression fn args of
        Just result -> result
        Nothing -> case StringOps.emit translate context nextId expression fn args of
          Just result -> result
          Nothing -> case RecordOps.emit translate context nextId expression fn args of
            Just result -> result
            Nothing -> case NumericOps.emit translate context nextId expression fn args of
              Just result -> result
              Nothing -> uncurriedScalarApplication translate context nextId expression fn args

uncurriedScalarApplication :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> ExprResult
uncurriedScalarApplication translate context nextId expression fn args =
  case scalarFold translate context nextId fn args of
    Just result -> result
    Nothing -> uncurriedArrayApplication translate context nextId expression fn args

uncurriedArrayApplication :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> ExprResult
uncurriedArrayApplication translate context nextId expression fn args =
  case ArrayEquality.emit translate context nextId fn args of
    Just result -> result
    Nothing -> case ArrayIntrinsics.safeIndex translate context nextId (qualifiedTarget fn) args of
      Just result -> result
      Nothing -> case ArrayIntrinsics.recognize ArrayIntrinsics.Uncurried context.modNameStr (qualifiedTarget fn) (Array.length args) of
        Just intrinsic ->
          ArrayIntrinsics.emitUncurried translate context nextId args intrinsic
        Nothing ->
          let
            Tuple flatFn spine = collectGoSpine expression
            flatArgs = getGoSpineArgs spine
          in
            case tailTarget context flatFn of
              Just target -> tailCall translate context nextId expression flatArgs target
              Nothing -> uncurriedCall translate context 10 nextId fn args

effectApplication :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
effectApplication translate context nextId fn args =
  case ArrayOps.emitEffectST translate context nextId fn args of
    Just result -> result
    Nothing -> uncurriedCall translate context 5 nextId fn args

-- Effect applications and ordinary uncurried applications differ only in
-- the largest runtime wrapper they select. Both box their final result.
uncurriedCall :: TranslateExpr -> ExprContext -> Int -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
uncurriedCall translate context@{ codegenStateRef, modNameStr } maxArity nextId fn args =
  let
    resFn = translate (childContext context Nothing) nextId fn
    len = Array.length args
    translated = case resFn.exprType of
      TypeFunc fArgs _ | Array.length fArgs == len ->
        CallArguments.translate translate context Nothing { stmts: resFn.stmts, nextId: resFn.nextId } args
      _ ->
        translateBoxedComposites translate context Nothing { stmts: resFn.stmts, nextId: resFn.nextId } args
    goFuncName = if len >= 2 && len <= maxArity then "UncurriedApp" <> show len else "UncurriedApp"
    expr = case resFn.exprType of
      TypeFunc fArgs fRet | Array.length fArgs == len ->
        let callArgs = CallArguments.coercePrefix context len fArgs translated
        in boxGoExpr codegenStateRef modNameStr (GoCall resFn.expr callArgs) fRet
      _ ->
        let boxedArgs = CallArguments.boxRemaining context 0 translated
        in GoCall (GoSelector (GoVar "gopurs_runtime") goFuncName)
          (Array.cons (boxGoExpr codegenStateRef modNameStr resFn.expr resFn.exprType) boxedArgs)
  in
    { stmts: translated.stmts, expr, exprType: TypeValue, nextId: translated.nextId }

tailTarget :: ExprContext -> TcoExpr -> Maybe LoopTarget
tailTarget { bound, loopCtx, options: { isTail } } fn =
  if isTail then case unwrapTcoExpr fn of
    Local mbIdent lvl ->
      let binding = fromMaybe { name: localId mbIdent lvl, goType: TypeValue } (Map.lookup (localId mbIdent lvl) bound)
      in Array.find (\target -> target.ident == binding.name) loopCtx
    Var (Qualified _ (Ident name)) -> Array.find (\target -> target.ident == sanitizeName name) loopCtx
    _ -> Nothing
  else Nothing

tailCall :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> LoopTarget -> ExprResult
tailCall translate context@{ metadata, codegenStateRef, modNameStr, mbExpectedExprType } nextId expression args target =
  let
    -- Translate all operands outside tail position before updating the loop
    -- slots. Pass native TypeFunc expectations directly so CPS continuations
    -- avoid boxed Func/WithFunctionData wrappers.
    translated = Array.foldl
      (\acc (Tuple index arg) ->
        let
          argExpectedGo = case Array.index target.goTypes index of
            Just t@(TypeFunc _ _) -> Just t
            Just TypeValue | isConstructedComposite arg -> Just TypeValue
            Just t@(TypeStructPointer _) | isConstructedComposite arg -> Just t
            _ -> Nothing
          result = translate ((childContext context Nothing) { mbExpectedGoType = argExpectedGo }) acc.nextId arg
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      (Array.mapWithIndex Tuple args)
    assigns = Array.mapWithIndex
      (\index param -> GoMutate param (coerceGoExpr codegenStateRef modNameStr
        (fromMaybe (rawGo "nil") (Array.index translated.exprs index))
        (fromMaybe TypeValue (Array.index translated.exprTypes index))
        (fromMaybe TypeValue (Array.index target.goTypes index))))
      target.loopParams
    extraAssigns = map (\(Tuple name val) -> GoMutate name val) target.extraMutates
    expectedGoType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr
      (case getExprType expression of
        Any -> fromMaybe Any mbExpectedExprType
        ty -> ty)
  in
    { stmts: translated.stmts <> foldMap StmtLeaf extraAssigns <> foldMap StmtLeaf assigns <> StmtLeaf (GoContinue target.loopLabel)
    , expr: rawGo ("func() " <> goTypeToStr expectedGoType <> " { panic(\"unreachable\") }()")
    , exprType: expectedGoType
    , nextId: translated.nextId
    }

isConstructedComposite :: TcoExpr -> Boolean
isConstructedComposite arg = case unwrapTcoExpr arg of
  CtorSaturated _ _ _ _ _ -> true
  Lit (LitRecord _) -> true
  _ -> false

translateBoxedComposites :: TranslateExpr -> ExprContext -> Maybe ExprType -> { stmts :: StmtTree, nextId :: Int } -> Array TcoExpr -> Arguments
translateBoxedComposites translate context expected initial args =
  Array.foldl
    (\acc arg ->
      let
        argCtx = (childContext context expected)
          { mbExpectedGoType = if isConstructedComposite arg then Just TypeValue else Nothing }
        result = translate argCtx acc.nextId arg
      in
        { stmts: acc.stmts <> result.stmts
        , exprs: Array.snoc acc.exprs result.expr
        , exprTypes: Array.snoc acc.exprTypes result.exprType
        , nextId: result.nextId
        })
    { stmts: initial.stmts, exprs: [], exprTypes: [], nextId: initial.nextId }
    args

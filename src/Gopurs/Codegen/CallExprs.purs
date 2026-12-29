module Gopurs.Codegen.CallExprs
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
import Gopurs.Opt.Fusion.ArrayProducerFold as ArrayProducerFold
import Gopurs.Intrinsics.ArrayIntrinsics as ArrayIntrinsics
import Gopurs.Intrinsics.ArrayConcat as ArrayConcat
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Intrinsics.ArrayTraverse as ArrayTraverse
import Gopurs.Opt.Fusion.ArrayIndexedFold as ArrayIndexedFold
import Gopurs.Intrinsics.ArrayEquality as ArrayEquality
import Gopurs.Intrinsics.ParParallel as ParParallel
import Gopurs.Opt.Fusion.ScalarArrayFold as ScalarArrayFold
import Gopurs.Opt.Fusion.ArrayRangeFold as ArrayRangeFold
import Gopurs.Opt.Fusion.CodePointFold as CodePointFold
import Gopurs.Opt.Fusion.CodePointTakeFold as CodePointTakeFold
import Gopurs.Opt.Fusion.StringConcatFold as StringConcatFold
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Intrinsics.FoldableOps as FoldableOps
import Gopurs.Intrinsics.ObjectOps as ObjectOps
import Gopurs.Intrinsics.StringOps as StringOps
import Gopurs.Intrinsics.MapOps as MapOps
import Gopurs.Intrinsics.ListOps as ListOps
import Gopurs.Intrinsics.LazyOps as LazyOps
import Gopurs.Intrinsics.RecordOps as RecordOps
import Gopurs.Intrinsics.NumericOps as NumericOps
import Gopurs.Intrinsics.StateIdentityOps as StateIdentityOps
import Gopurs.Intrinsics.ObjectTraverse as ObjectTraverse
import Gopurs.Opt.Effects.TailRecEffect as TailRecEffect
import Gopurs.Opt.Calls.TailRecPure as TailRecPure
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Linear.PrivateSTRegions as PrivateSTRegions
import Gopurs.Codegen.CallAnalysis (CallTarget, collectGoSpine, getGoSpineArgs, curriedTarget, qualifiedTarget)
import Gopurs.Codegen.ChurchSumExprs as ChurchSumExprs
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed, applyBoxedIter)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Opt.Fusion.FunctionFusion as FunctionFusion
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractExprFuncType, functionResultAfter, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, InlineLoop, LiftedLocal, LocalEqTarget(..), LoopTarget, TranslateExpr, StmtTree(..), childContext)
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr, sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoConversions.NativeAdts (zeroGoExpr)
import Gopurs.Ast.GoFunctions (hasNativeRecordArgument, nativeCallbackCall, nativeCallbackCallTyped)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.BoxedHelpers (isBoxedValueComposite)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn

application :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
application translate context nextId expression =
  let
    Tuple fn spine = collectGoSpine expression
    args = getGoSpineArgs spine
  in
    if Array.null args then
      translate context nextId fn
    else
      -- Curried calls give a tail jump priority over intrinsic recognition.
      case tailTarget context fn (Array.length args) of
        Just target -> tailCall translate context nextId expression args target
        Nothing -> case eraseCoerce fn args of
          Just result -> result
          Nothing -> case ObjectTraverse.emit translate context nextId (qualifiedTarget fn) args of
            Just result -> result
            Nothing -> case TailRecEffect.emit translate context nextId fn args of
              Just result -> result
              Nothing -> case TailRecPure.emit translate context nextId fn args of
                Just result -> result
                Nothing -> case PrivateSTRegions.emit translate context nextId fn args of
                  Just result -> result
                  Nothing -> case emitDirectSTRun fn args of
                    Just result -> result
                    Nothing -> regularApplication fn args
  where
  emitDirectSTRun fn args = case qualifiedTarget fn, args of
    Just { mbMod: Just modName, name: "run" }, [ action ] | unwrap modName == "Control.Monad.ST.Internal" ->
      let
        stripOneDefer expr@(TcoExpr a syn) = case syn of
          Typed ty inner ->
            let Tuple stripped inner' = stripOneDefer inner
            in Tuple stripped (TcoExpr a (Typed ty inner'))
          Syn.TypeApp inner ty ->
            let Tuple stripped inner' = stripOneDefer inner
            in Tuple stripped (TcoExpr a (Syn.TypeApp inner' ty))
          EffectDefer inner -> Tuple true inner
          Let ident lvl val body ->
            let Tuple stripped body' = stripOneDefer body
            in Tuple stripped (TcoExpr a (Let ident lvl val body'))
          LetRec lvl bindings body ->
            let Tuple stripped body' = stripOneDefer body
            in Tuple stripped (TcoExpr a (LetRec lvl bindings body'))
          _ -> Tuple false expr
        Tuple stripped realAction = stripOneDefer action
        runCtx = (childContext context Nothing)
          { options = { isTail: false, inEffectBlock: true }
          , mbExpectedGoType = context.mbExpectedGoType
          }
      in
        if stripped then
          case ImmediateEffectBranches.emit translate runCtx nextId realAction of
            Just result -> Just result
            Nothing ->
              let
                known = isEffectNode realAction
                effCtx = if known then runCtx else runCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
                result = translate effCtx nextId realAction
              in Just
                ( if known then result
                  else result { expr = executeIfOpaque realAction (boxGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType), exprType = TypeValue }
                )
        else if isEffectNode action then
          Just (translate runCtx nextId action)
        else
          case ImmediateEffectBranches.emit translate runCtx nextId action of
            Just result -> Just result
            Nothing -> Nothing
    _, _ -> Nothing
  eraseCoerce fn args = case qualifiedTarget fn of
    Just { mbMod: Just modName, name: "coerce" } | unwrap modName == "Safe.Coerce" ->
      case Array.uncons args of
        Just { tail } -> case Array.uncons tail of
          Just { head: value, tail: rest } ->
            Just (case NEA.fromArray rest of
              Nothing -> translate context nextId value
              Just extra ->
                let TcoExpr exprAnalysis _ = expression
                in application translate context nextId (TcoExpr exprAnalysis (App value extra)))
          Nothing -> Nothing
        Nothing -> Nothing
    Just { mbMod: Just modName, name: "unsafeCoerce" } | unwrap modName == "Unsafe.Coerce" ->
      case Array.uncons args of
        Just { head: value, tail: rest } ->
          Just (case NEA.fromArray rest of
            Nothing -> translate context nextId value
            Just extra ->
              let TcoExpr exprAnalysis _ = expression
              in application translate context nextId (TcoExpr exprAnalysis (App value extra)))
        Nothing -> Nothing
    _ -> Nothing

  regularApplication fn args = case emitTupleProjection fn args of
    Just result -> result
    Nothing -> case emitPartialConstructor fn args of
      Just result -> result
      Nothing -> case producerFold fn args of
        Just result -> result
        Nothing -> sortedApplication fn args

  -- Project `Data.Tuple.fst` / `Data.Tuple.snd` directly off a value-typed Tuple
  -- without boxing into a heap pointer and calling the runtime helper.
  emitTupleProjection fn args = case qualifiedTarget fn, Array.uncons args of
    Just { mbMod: Just modName, name }, Just { head: tupleArg, tail: rest }
      | unwrap modName == "Data.Tuple" && (name == "fst" || name == "snd") ->
          let resArg = translate (childContext context Nothing) nextId tupleArg
          in case resArg.exprType of
            TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ] ->
              let
                field = if name == "fst" then "V0" else "V1"
                fieldTy = if name == "fst" then t0 else t1
                projected = { stmts: resArg.stmts, expr: GoSelector resArg.expr field, exprType: fieldTy, nextId: resArg.nextId }
              in Just case rest of
                [] -> projected
                _ -> case fieldTy of
                  TypeFunc fArgs fRet | Array.length rest >= Array.length fArgs ->
                    let
                      arity = Array.length fArgs
                      translated = directArguments translate context projected.nextId fArgs rest
                      remFnTy = case extractExprFuncType (getExprType fn) of
                        Just sig | (1 + arity) <= Array.length sig.fArgs -> functionResultAfter (1 + arity) sig
                        _ -> Any
                      remArgTys = map getExprType (Array.drop arity rest)
                      called = nativeCall context projected.expr fArgs fRet arity remFnTy remArgTys translated
                    in called { stmts = projected.stmts <> called.stmts }
                  _ ->
                    let
                      translated = translateBoxedComposites translate context (Just Any) { stmts: projected.stmts, nextId: projected.nextId } rest
                      boxedArgs = CallArguments.boxRemaining context 0 translated
                      expr = applyBoxed (boxGoExpr context.codegenStateRef context.modNameStr projected.expr projected.exprType) boxedArgs
                    in { stmts: translated.stmts, expr, exprType: TypeValue, nextId: translated.nextId }
            _ -> Nothing
    _, _ -> Nothing

  -- Specialize a 1-missing-argument partial constructor application (e.g. `Cons v`)
  -- into a direct closure building the saturated constructor, preserving strict
  -- eager evaluation of supplied arguments and honoring native TypeFunc expectations.
  emitPartialConstructor fn args = case unwrapTcoExpr fn of
    Var qual@(Qualified mbMod (Ident ctorName)) | not (Array.null args) ->
      let
        modKey = case mbMod of
          Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
          Nothing -> context.modNameStr
      in case Map.lookup (modKey <> "." <> ctorName) context.metadata.ctorTypes of
        Just ctorInfo | Array.length args == Array.length ctorInfo.fields ->
          let
            TcoExpr exprAn _ = expression
            namedFields = Array.mapWithIndex (\i e -> Tuple ("value" <> show i) e) args
            ctorExpr = TcoExpr exprAn (CtorSaturated qual SumType (ProperName ctorName) (Ident ctorName) namedFields)
          in
            Just (translate context nextId ctorExpr)
        Just ctorInfo | Array.length args + 1 == Array.length ctorInfo.fields ->
          let
            TcoExpr exprAn _ = expression
            evalArgs = Array.foldl
              (\acc (Tuple idx argExpr) ->
                let
                  rArg = translate (childContext context Nothing) acc.nextId argExpr
                  varName = "__pctor_app_" <> show nextId <> "_" <> show idx
                  synKey = localId (Just (Ident varName)) (Level (-1))
                  TcoExpr argAn _ = argExpr
                  synExpr = TcoExpr argAn (Local (Just (Ident varName)) (Level (-1)))
                in
                  { stmts: acc.stmts <> rArg.stmts <> StmtLeaf (GoAssign varName rArg.expr)
                  , bound: Map.insert synKey { name: varName, goType: rArg.exprType } acc.bound
                  , synArgs: Array.snoc acc.synArgs synExpr
                  , nextId: rArg.nextId
                  })
              { stmts: StmtEmpty, bound: context.bound, synArgs: [], nextId: nextId + 1 }
              (Array.mapWithIndex Tuple args)
            paIdent = Just (Ident ("__pa_" <> show nextId))
            paLvl = Level (900000 + nextId)
            paExpr = TcoExpr exprAn (Local paIdent paLvl)
            allArgs = Array.snoc evalArgs.synArgs paExpr
            namedFields = Array.mapWithIndex (\i e -> Tuple ("value" <> show i) e) allArgs
            ctorBody = TcoExpr exprAn (CtorSaturated qual SumType (ProperName ctorName) (Ident ctorName) namedFields)
            absExpr = TcoExpr exprAn (Abs (NEA.singleton (Tuple paIdent paLvl)) ctorBody)
            rAbs = translate (context { bound = evalArgs.bound }) evalArgs.nextId absExpr
          in
            Just (rAbs { stmts = evalArgs.stmts <> rAbs.stmts })
        _ -> Nothing
    _ -> Nothing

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
                      Nothing -> case StateIdentityOps.emit context nextId fn args of
                        Just result -> result
                        Nothing -> case emitSemigroupoidFn translate context nextId fn args of
                          Just result -> result
                          Nothing -> case emitLocalEqDictCall translate context nextId fn args of
                            Just result -> result
                            Nothing -> scalarApplication fn args

  scalarApplication fn args = case scalarFold translate context nextId fn args of
    Just result -> result
    Nothing -> arrayApplication fn args

  arrayApplication fn args = case ParParallel.emit translate context nextId fn args of
    Just result -> result
    Nothing -> case ArrayEquality.emit translate context nextId fn args of
      Just result -> result
      Nothing -> case ArrayConcat.emit translate context nextId fn args of
        Just result -> result
        Nothing -> arrayApplicationRest fn args

  arrayApplicationRest fn args = case ArrayTraverse.emit translate context nextId fn args of
        Just result -> result
        Nothing ->
          let target = curriedTarget context.bound fn
          in case ArrayIntrinsics.safeIndexCurried translate context nextId target args of
            Just result -> result
            Nothing -> case ArrayIntrinsics.unsafeIndexCurried translate context nextId target args of
              Just result -> result
              Nothing -> arrayApplicationRecognized fn args target

  arrayApplicationRecognized fn args target = case ArrayIntrinsics.recognize ArrayIntrinsics.Curried context.modNameStr target (Array.length args) of
            Just intrinsic ->
              ArrayIntrinsics.emitCurried translate context nextId fn args intrinsic
            Nothing -> case inlineLoopFunction context target (Array.length args) of
              Just il ->
                let
                  translated = directArguments translate context nextId il.fArgs args
                  coercedArgs = Array.zipWith
                    (\(Tuple expr actualTy) expectedTy -> coerceGoExpr context.codegenStateRef context.modNameStr expr actualTy expectedTy)
                    (Array.zip translated.exprs translated.exprTypes)
                    il.fArgs
                  paramInitStmts = Array.concatMap
                    (\(Tuple (Tuple lpName lpTy) argExpr) ->
                      [ GoMutate ("var " <> lpName <> " " <> goTypeToStr lpTy) argExpr
                      , rawGo ("_ = " <> lpName)
                      ])
                    (Array.zip il.loopParams coercedArgs)
                  doneStmt = if il.hasGoto then StmtLeaf (rawGo (il.doneLabel <> ": ;")) else StmtEmpty
                  loopBlockStmts =
                    translated.stmts
                      <> StmtLeaf (rawGo ("var " <> il.resVar <> " " <> goTypeToStr il.fRet))
                      <> StmtLeaf (rawGo "{")
                      <> foldMap StmtLeaf (paramInitStmts <> il.loopStmts)
                      <> StmtLeaf (rawGo "}")
                      <> doneStmt
                in
                  { stmts: loopBlockStmts
                  , expr: GoVar il.resVar
                  , exprType: il.fRet
                  , nextId: translated.nextId
                  }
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
                    let unusedFlags = fromMaybe [] (directUnusedFlags context target)
                        translated = directArgumentsWithUnused translate context nextId unusedFlags info.fArgs args
                        remFnTy = case extractExprFuncType (getExprType fn) of
                          Just sig | info.arity <= Array.length sig.fArgs -> functionResultAfter info.arity sig
                          _ -> Any
                        remArgTys = map getExprType (Array.drop info.arity args)
                    in nativeCall context (GoRef info.reference) info.fArgs info.fRet info.arity remFnTy remArgTys translated
                  Nothing -> curriedCall translate context nextId fn args

emitLocalEqDictCall :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLocalEqDictCall translate context@{ codegenStateRef, modNameStr, localEqDicts } nextId fn args =
  if Map.isEmpty localEqDicts then Nothing
  else do
    { eqTarget, negate, argA, argB } <- matchEqCall
    let
      ra = translate (childContext context Nothing) nextId argA
      rb = translate (childContext context Nothing) ra.nextId argB
      call = case eqTarget of
        DirectEq workerSym ->
          let
            boxA = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
            boxB = boxGoExpr codegenStateRef modNameStr rb.expr rb.exprType
          in GoCall (GoRef (SymbolReference workerSym)) [ boxA, boxB ]
        ArrayEq workerSym ->
          let
            toValSlice r = case r.exprType of
              TypeNativeArray TypeValue -> r.expr
              _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ boxGoExpr codegenStateRef modNameStr r.expr r.exprType ]
            sliceTy = TypeNativeArray TypeValue
            bodyStmts =
              [ GoIfElse (GoBinOp "!=" (GoCall (GoVar "len") [ GoVar "_eqa" ]) (GoCall (GoVar "len") [ GoVar "_eqb" ]))
                  [ GoReturn (rawGo "false") ]
                  []
              , GoForRange "_eqi := range _eqa"
                  [ GoIfElse (GoPrefixOp "!" (GoCall (GoRef (SymbolReference workerSym)) [ GoIndex (GoVar "_eqa") (GoVar "_eqi"), GoIndex (GoVar "_eqb") (GoVar "_eqi") ]))
                      [ GoReturn (rawGo "false") ]
                      []
                  ]
              , GoReturn (rawGo "true")
              ]
          in GoCall (GoFuncBlock [ Tuple "_eqa" sliceTy, Tuple "_eqb" sliceTy ] bodyStmts TypeBool) [ toValSlice ra, toValSlice rb ]
      expr = if negate then GoPrefixOp "!" call else call
    pure { stmts: ra.stmts <> rb.stmts, expr, exprType: TypeBool, nextId: rb.nextId }
  where
  lookupLocalDict dictExpr = case qualifiedTarget dictExpr of
    Just { mbMod, name } ->
      let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
      in if isLocal then Map.lookup name localEqDicts else Nothing
    Nothing -> case unwrapTcoExpr dictExpr of
      App eqArrFn eqArrArgs -> case qualifiedTarget eqArrFn, NEA.toArray eqArrArgs of
        Just { mbMod: Just (ModuleName "Data.Eq"), name: "eqArray" }, [ innerDict ] ->
          case lookupLocalDict innerDict of
            Just (DirectEq workerSym) -> Just (ArrayEq workerSym)
            _ -> Nothing
        _, _ -> Nothing
      UncurriedApp eqArrFn [ innerDict ] -> case qualifiedTarget eqArrFn of
        Just { mbMod: Just (ModuleName "Data.Eq"), name: "eqArray" } ->
          case lookupLocalDict innerDict of
            Just (DirectEq workerSym) -> Just (ArrayEq workerSym)
            _ -> Nothing
        _ -> Nothing
      _ -> Nothing

  matchEqCall = case unwrapTcoExpr fn, args of
    Accessor dictExpr (GetCtorField (Qualified (Just (ModuleName "Data.Eq")) _) _ _ (Ident "Eq") _ 0), [ a, b ] -> do
      eqTarget <- lookupLocalDict dictExpr
      pure { eqTarget, negate: false, argA: a, argB: b }
    Accessor dictExpr (GetProp "eq"), [ a, b ] -> do
      eqTarget <- lookupLocalDict dictExpr
      pure { eqTarget, negate: false, argA: a, argB: b }
    _, [ dictExpr, a, b ] -> do
      target <- qualifiedTarget fn
      if target.mbMod == Just (ModuleName "Data.Eq") && target.name == "eq" then do
        eqTarget <- lookupLocalDict dictExpr
        pure { eqTarget, negate: false, argA: a, argB: b }
      else if target.mbMod == Just (ModuleName "Data.Eq") && target.name == "notEq" then do
        eqTarget <- lookupLocalDict dictExpr
        pure { eqTarget, negate: true, argA: a, argB: b }
      else Nothing
    _, _ -> Nothing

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
directArguments translate context nextId expected args =
  directArgumentsWithUnused translate context nextId [] expected args

directUnusedFlags :: ExprContext -> Maybe CallTarget -> Maybe (Array Boolean)
directUnusedFlags { modNameStr, unusedModuleArgs } target = do
  { mbMod, name } <- target
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  if isLocal then Map.lookup name unusedModuleArgs else Nothing

lookupDirectArity :: ExprContext -> Maybe CallTarget -> Maybe Int
lookupDirectArity { metadata, modNameStr, moduleFunctions } target = do
  { mbMod, name } <- target
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  info <- if isLocal then Map.lookup name moduleFunctions
    else do
      mn <- mbMod
      Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
  if info.arity >= 1 then Just info.arity else Nothing

isGuaranteedPureTotal :: ExprContext -> TcoExpr -> Boolean
isGuaranteedPureTotal context expr = case unwrapTcoExpr expr of
  Var _ -> true
  Local _ _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  Abs _ _ -> true
  UncurriedAbs _ _ -> true
  UncurriedEffectAbs _ _ -> true
  App fn callArgs ->
    case lookupDirectArity context (curriedTarget context.bound fn) of
      Just arity ->
        NEA.length callArgs < arity
          && Array.all (isGuaranteedPureTotal context) (NEA.toArray callArgs)
      Nothing -> false
  _ -> false

directArgumentsWithUnused :: TranslateExpr -> ExprContext -> Int -> Array Boolean -> Array GoType -> Array TcoExpr -> Arguments
directArgumentsWithUnused translate context@{ codegenStateRef, modNameStr } nextId unusedFlags expected args =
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
        if Array.index unusedFlags index == Just true && isGuaranteedPureTotal context arg then
          let expTy = fromMaybe TypeValue (Array.index expected index)
          in
            { stmts: acc.stmts
            , exprs: Array.snoc acc.exprs (zeroGoExpr expTy)
            , exprTypes: Array.snoc acc.exprTypes expTy
            , nextId: acc.nextId
            }
        else
          let
            preserveBoxedString = case Array.index expected index, unwrapTcoExpr arg of
              Just TypeValue, Local ident level | getExprType arg == String ->
                case Map.lookup (localId ident level) context.bound of
                  Just binding -> binding.goType == TypeValue
                  Nothing -> false
              _, _ -> false
            argExpectedGo = case Array.index expected index of
              Just t@(TypeFunc _ _) -> Just t
              Just t@(TypeChurchSum _ _) -> Just t
              Just TypeValue | isBoxedValueComposite arg -> Just TypeValue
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

inlineLoopFunction :: ExprContext -> Maybe CallTarget -> Int -> Maybe InlineLoop
inlineLoopFunction { inlineLoops } target count = do
  { mbMod, name } <- target
  if mbMod /= Nothing then Nothing
  else do
    il <- Map.lookup name inlineLoops
    if count == il.arity && il.arity >= 1 then Just il else Nothing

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
    argumentTypes = map (goTypeOf metadata modNameStr <<< getExprType) args
  in
    case resFn.exprType of
      TypeChurchSum variants slots ->
        ChurchSumExprs.eliminate translate context resFn variants slots args
      TypeFunc fArgs fRet | Array.length args >= Array.length fArgs ->
        let translated = directArguments translate context resFn.nextId fArgs args
            arity = Array.length fArgs
            remFnTy = case extractExprFuncType (getExprType fn) of
              Just sig | arity <= Array.length sig.fArgs -> functionResultAfter arity sig
              _ -> Any
            remArgTys = map getExprType (Array.drop arity args)
            called = nativeCall context resFn.expr fArgs fRet arity remFnTy remArgTys translated
        in called { stmts = resFn.stmts <> called.stmts }
      _ | Array.length args <= 5 && (hasNativeRecordArgument argumentTypes || expectedReturnRecord context /= Nothing) ->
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
          TypeFloat32 -> GoCall (GoVar "float32") [ result.expr ]
          TypeUint32 -> GoCall (GoVar "uint32") [ result.expr ]
          _ -> result.expr
        })
      (fn.nextId + 1) args
    fnExpr = GoVar fnName
    fallback = applyBoxed fnExpr (CallArguments.boxRemaining context 0 captured)
    mbRetRec = expectedReturnRecord context
    canUseTypedNative = Array.all isConcreteCallbackType captured.exprTypes
    Tuple expr exprType = case mbRetRec of
      Just retRec | canUseTypedNative ->
        let
          unboxedFallback = coerceGoExpr codegenStateRef modNameStr fallback TypeValue retRec
        in
          Tuple (nativeCallbackCallTyped fnExpr captured.exprTypes retRec captured.exprs unboxedFallback) retRec
      _ ->
        if hasNativeRecordArgument captured.exprTypes && canUseTypedNative then
          Tuple (nativeCallbackCall fnExpr captured.exprTypes captured.exprs fallback) TypeValue
        else
          Tuple fallback TypeValue
  in
    { stmts: fn.stmts
        <> StmtLeaf (GoAssign fnName (boxGoExpr codegenStateRef modNameStr fn.expr fn.exprType))
        <> captured.stmts
    , expr
    , exprType
    , nextId: captured.nextId
    }

expectedReturnRecord :: ExprContext -> Maybe GoType
expectedReturnRecord { metadata, modNameStr, mbExpectedGoType, mbExpectedExprType } =
  case mbExpectedGoType of
    Just rt@(TypeRecord fs) | not (Array.null fs) && isConcreteCallbackType rt -> Just rt
    Nothing -> case mbExpectedExprType of
      Just et -> case goTypeOf metadata modNameStr et of
        rt@(TypeRecord fs) | not (Array.null fs) && isConcreteCallbackType rt -> Just rt
        _ -> Nothing
      Nothing -> Nothing
    _ -> Nothing

isConcreteCallbackType :: GoType -> Boolean
isConcreteCallbackType = case _ of
  TypeGenericParam _ -> false
  TypeResults _ -> false
  TypeInterface _ -> false
  TypeStructPointer { typeArgs } -> Array.all isConcreteCallbackType typeArgs
  TypeStructValue _ fs -> Array.all isConcreteCallbackType fs
  TypeChurchSum variants slots -> Array.all (\(Tuple _ ft) -> isConcreteCallbackType ft) variants && Array.all isConcreteCallbackType slots
  TypeRecord fs -> Array.all (\(Tuple _ ft) -> isConcreteCallbackType ft) fs
  TypeNativeArray inner -> isConcreteCallbackType inner
  TypeFunc as r -> Array.all isConcreteCallbackType as && isConcreteCallbackType r
  _ -> true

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
    Nothing -> case MapOps.emitUncurried translate context nextId fn args of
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
    Nothing -> case ArrayConcat.emit translate context nextId fn args of
      Just result -> result
      Nothing -> uncurriedArrayApplicationRest translate context nextId expression fn args

uncurriedArrayApplicationRest :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> ExprResult
uncurriedArrayApplicationRest translate context nextId expression fn args =
  let target = qualifiedTarget fn
  in case ArrayIntrinsics.safeIndex translate context nextId target args of
      Just result -> result
      Nothing -> case ArrayIntrinsics.unsafeIndexUncurried translate context nextId target args of
        Just result -> result
        Nothing -> uncurriedArrayApplicationRecognized translate context nextId expression fn args target

uncurriedArrayApplicationRecognized :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe CallTarget -> ExprResult
uncurriedArrayApplicationRecognized translate context nextId expression fn args callTarget =
  case ArrayIntrinsics.recognize ArrayIntrinsics.Uncurried context.modNameStr callTarget (Array.length args) of
        Just intrinsic ->
          ArrayIntrinsics.emitUncurried translate context nextId args intrinsic
        Nothing ->
          let
            Tuple flatFn spine = collectGoSpine expression
            flatArgs = getGoSpineArgs spine
            localTarget = case unwrapTcoExpr fn of
              Local _ _ -> curriedTarget context.bound fn
              _ -> Nothing
          in
            case tailTarget context flatFn (Array.length flatArgs) of
              Just target -> tailCall translate context nextId expression flatArgs target
              Nothing -> case inlineLoopFunction context localTarget (Array.length args) of
                Just il ->
                  let
                    translated = directArguments translate context nextId il.fArgs args
                    coercedArgs = Array.zipWith
                      (\(Tuple expr actualTy) expectedTy -> coerceGoExpr context.codegenStateRef context.modNameStr expr actualTy expectedTy)
                      (Array.zip translated.exprs translated.exprTypes)
                      il.fArgs
                    paramInitStmts = Array.concatMap
                      (\(Tuple (Tuple lpName lpTy) argExpr) ->
                        [ GoMutate ("var " <> lpName <> " " <> goTypeToStr lpTy) argExpr
                        , rawGo ("_ = " <> lpName)
                        ])
                      (Array.zip il.loopParams coercedArgs)
                    doneStmt = if il.hasGoto then StmtLeaf (rawGo (il.doneLabel <> ": ;")) else StmtEmpty
                    loopBlockStmts =
                      translated.stmts
                        <> StmtLeaf (rawGo ("var " <> il.resVar <> " " <> goTypeToStr il.fRet))
                        <> StmtLeaf (rawGo "{")
                        <> foldMap StmtLeaf (paramInitStmts <> il.loopStmts)
                        <> StmtLeaf (rawGo "}")
                        <> doneStmt
                  in
                    { stmts: loopBlockStmts
                    , expr: GoVar il.resVar
                    , exprType: il.fRet
                    , nextId: translated.nextId
                    }
                Nothing -> case liftedFunction context localTarget (Array.length args) of
                  Just lifted | Array.length args == lifted.arity ->
                    let translated = directArguments translate context nextId lifted.fArgs args
                    in nativeCallWithPrefix context (GoRef lifted.ref) lifted.captures lifted.fArgs lifted.fRet lifted.arity Any [] translated
                  _ -> case directFunction context localTarget (Array.length args) of
                    Just info | Array.length args == info.arity ->
                      let translated = directArguments translate context nextId info.fArgs args
                      in nativeCall context (GoRef info.reference) info.fArgs info.fRet info.arity Any [] translated
                    _ -> uncurriedCall translate context 10 nextId fn args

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

tailTarget :: ExprContext -> TcoExpr -> Int -> Maybe LoopTarget
tailTarget { bound, loopCtx, modNameStr, options: { isTail } } fn argCount =
  if isTail then case unwrapTcoExpr fn of
    Local mbIdent lvl ->
      let binding = fromMaybe { name: localId mbIdent lvl, goType: TypeValue } (Map.lookup (localId mbIdent lvl) bound)
      in Array.find (\target -> target.ident == binding.name && Array.length target.loopParams == argCount) loopCtx
    Var (Qualified mbMod (Ident name))
      | sameModule mbMod ->
        Array.find (\target -> target.ident == sanitizeName name && Array.length target.loopParams == argCount) loopCtx
    _ -> Nothing
  else Nothing
  where
  sameModule = case _ of
    Nothing -> true
    Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == modNameStr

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
            Just TypeValue | isBoxedValueComposite arg -> Just TypeValue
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
    expectedGoType =
      if context.options.inEffectBlock then
        fromMaybe TypeValue context.mbExpectedGoType
      else
        goTypeOf metadata modNameStr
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
          { mbExpectedGoType = if isBoxedValueComposite arg then Just TypeValue else Nothing }
        result = translate argCtx acc.nextId arg
      in
        { stmts: acc.stmts <> result.stmts
        , exprs: Array.snoc acc.exprs result.expr
        , exprTypes: Array.snoc acc.exprTypes result.exprType
        , nextId: result.nextId
        })
    { stmts: initial.stmts, exprs: [], exprTypes: [], nextId: initial.nextId }
    args

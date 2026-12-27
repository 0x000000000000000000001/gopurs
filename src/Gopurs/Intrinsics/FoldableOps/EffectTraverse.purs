module Gopurs.Intrinsics.FoldableOps.EffectTraverse
  ( emitForE
  , emitForeachE
  , emitRefPrimitiveImmediate
  , emitScalarRefTraverseFold
  , emitTraverseEffect
  , emitTryPure
  ) where

import Prelude
import Control.Alternative (guard)
import Control.Monad.State (evalState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, curriedTarget, getGoSpineArgs)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CodegenState (ArrayFoldDescriptor)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Intrinsics.FoldableOps.Common (emitHoistedRefUpdateLoop, emitRefModifyBody, extractHoistedRefModify, isPureTotalValue, named, namedPrefix, neutralExpr, unwrapLets, unwrapPureEffect, usesLevel)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, maximumLevel)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Fusion.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.Opt.Fusion.ClosedIndexedFolds (validDescriptor)
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco as Tco
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendSyntax(..), Level)

type TraverseLoopVars =
  { indexed :: Boolean
  , suffix :: String
  , srcName :: String
  , outName :: String
  , idxName :: String
  , valName :: String
  , srcElemGo :: GoType
  , outIsInt :: Boolean
  , outElemTarget :: GoType
  }

type ScalarRefTraversePlan =
  { initExpr :: TcoExpr
  , indexed :: Boolean
  , xsArg :: TcoExpr
  , paramArr :: Array (Tuple (Maybe Ident) Level)
  , paramLvls :: Array Level
  , curKey :: String
  , curLvl :: Level
  , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  , stateExpr :: TcoExpr
  , valueExpr :: TcoExpr
  , descriptor :: ArrayFoldDescriptor
  }

type ScalarRefFoldCallback =
  { inlineContrib32 :: Maybe (GoExpr -> GoExpr -> GoExpr)
  , foldFallback :: { expr :: GoExpr, nextId :: Int, isContrib :: Boolean }
  }

isTraverseField :: BackendAccessor -> Boolean
isTraverseField = case _ of
  GetProp "traverse" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverse" || ((c == "Traversable" || c == "Traversable$Dict") && idx == 3)
  _ -> false

isTraverseWithIndexField :: BackendAccessor -> Boolean
isTraverseWithIndexField = case _ of
  GetProp "traverseWithIndex" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverseWithIndex" || ((c == "TraversableWithIndex" || c == "TraversableWithIndex$Dict") && idx == 3)
  _ -> false

emitTraverseEffect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitTraverseEffect translate context@{ metadata, codegenStateRef, modNameStr } nextId expression fn args = do
  { indexed, cbArg, xsArg } <- case unwrapTcoExpr fn, args of
    Accessor dict acc, [ appDict, cb, xs ]
      | isTraverseField acc && named "Data.Traversable" "traversableArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    Accessor dict acc, [ appDict, cb, xs ]
      | isTraverseWithIndexField acc && named "Data.TraversableWithIndex" "traversableWithIndexArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: true, cbArg: cb, xsArg: xs }
    _, [ dict, appDict, cb, xs ]
      | namedPrefix "Data.Traversable" "traverse" fn
      && named "Data.Traversable" "traversableArray" dict
      && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    _, [ dict, appDict, cb, xs ]
      | (namedPrefix "Data.TraversableWithIndex" "traverseWithIndex" fn || namedPrefix "Data.TraversableWithIndex" "traverseWithIndexDefault" fn)
      && named "Data.TraversableWithIndex" "traversableWithIndexArray" dict
      && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: true, cbArg: cb, xsArg: xs }
    _, _ -> Nothing
  let
    resXs = translate (childContext context Nothing) nextId xsArg
    suffix = show resXs.nextId
    srcName = "traverseEff_src_" <> suffix
    outName = "traverseEff_out_" <> suffix
    idxName = "traverseEff_i_" <> suffix
    valName = "traverseEff_v_" <> suffix
    cbSig = extractFuncType cbArg
    inElemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case cbSig of
        Just sig -> fromMaybe Any (Array.index sig.fArgs (if indexed then 1 else 0))
        Nothing -> Any
    inElemGoTy = goTypeOf metadata modNameStr inElemExprTy
    outElemExprTy = case getExprType expression of
      ADT _ [ "Effect", "Effect" ] [ Array t ] -> t
      _ -> case cbSig of
        Just sig -> case sig.fRet of
          ADT _ [ "Effect", "Effect" ] [ t ] -> t
          _ -> Any
        Nothing -> Any
    outElemGoTy = goTypeOf metadata modNameStr outElemExprTy
    outIsInt = outElemGoTy == TypeInt64
    srcSetup = case resXs.exprType, inElemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcName resXs.expr, elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ resXs.expr ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resXs.expr ]), elemGo: TypeString }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ resXs.expr ]), elemGo: TypeFloat64 }
      _, _ ->
        let s = arraySource ("traverseEff_in_" <> suffix) srcName resXs.exprType
        in { assign: GoBlock [ GoAssign ("traverseEff_in_" <> suffix) resXs.expr, s.assignment ], elemGo: s.elementType }
    outSliceGoTy = if outIsInt then TypeNativeArray TypeInt64 else TypeNativeArray TypeValue
    outElemTarget = if outIsInt then TypeInt64 else TypeValue
    tv = { indexed, suffix, srcName, outName, idxName, valName, srcElemGo: srcSetup.elemGo, outIsInt, outElemTarget }
    hoistedRefLoop = tryHoistedRefTraverseLoop translate context tv (resXs.nextId + 1) cbArg
    inlineBody = tryInlineTraverseBody translate context tv (resXs.nextId + 1) cbArg
    loopResult = case hoistedRefLoop of
      Just h -> { preStmts: h.preStmts, loopStmts: h.bodyStmts, nextId: h.nextId }
      Nothing ->
        let stepPlan = case inlineBody of
              Just plan -> plan
              Nothing ->
                let rCb = translate (childContext context Nothing) (resXs.nextId + 1) cbArg
                    cbVar = "traverseEff_cb_" <> suffix
                    boxedCb = boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType
                    boxedVal = boxGoExpr codegenStateRef modNameStr (GoVar valName) srcSetup.elemGo
                    callArgs = if indexed
                      then [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoCall (GoVar "int64") [ GoVar idxName ] ], boxedVal, rawGo "gopurs_runtime.Value{}" ]
                      else [ boxedVal, rawGo "gopurs_runtime.Value{}" ]
                    called = applyBoxed (GoVar cbVar) callArgs
                    stored = coerceGoExpr codegenStateRef modNameStr called TypeValue outElemTarget
                in { preStmts: rCb.stmts <> StmtLeaf (GoAssign cbVar boxedCb)
                   , stepStmts: [ GoMutate (outName <> "[" <> idxName <> "]") stored ]
                   , nextId: rCb.nextId
                   }
        in { preStmts: stepPlan.preStmts
           , loopStmts: [ GoForRange (idxName <> ", " <> valName <> " := range " <> srcName)
                            ([ GoMutate "_" (GoVar idxName) ] <> stepPlan.stepStmts) ]
           , nextId: stepPlan.nextId
           }
    retVal = if outIsInt
      then GoCall (GoSelector (GoVar "gopurs_runtime") "IntArrayRaw") [ GoVar outName ]
      else GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoVar outName ]
    thunkBody =
      [ srcSetup.assign
      , GoAssign outName (GoCall (GoVar "make") [ rawGo (goTypeToStr outSliceGoTy), GoCall (GoVar "len") [ GoVar srcName ] ])
      ] <> loopResult.loopStmts <>
      [ GoReturn retVal
      ]
    thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
      [ GoFuncBlock [ Tuple "_" TypeValue ] thunkBody TypeValue ]
  pure
    { stmts: resXs.stmts <> loopResult.preStmts
    , expr: thunk
    , exprType: TypeValue
    , nextId: loopResult.nextId
    }

-- If callback is a pure loop-invariant Effect.Ref.modify, hoist AsEffectRef + Mu.Lock/Unlock outside the loop.
tryHoistedRefTraverseLoop
  :: TranslateExpr -> ExprContext -> TraverseLoopVars -> Int -> TcoExpr
  -> Maybe { preStmts :: StmtTree, bodyStmts :: Array GoExpr, nextId :: Int }
tryHoistedRefTraverseLoop translate context@{ codegenStateRef, modNameStr } tv startId cbArg =
  case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
          paramArr = NEA.toArray grouped.args
          expectedCount = if tv.indexed then 2 else 1
      in if Array.length paramArr == expectedCount then
        let
          paramLvls = map (\(Tuple _ l) -> l) paramArr
          unwrappedBody = case unwrapTcoExpr grouped.body of
            EffectDefer inner -> inner
            _ -> grouped.body
          Tuple modFn modSpine = collectGoSpine unwrappedBody
          modArgs = getGoSpineArgs modSpine
        in case modArgs of
          [ cbMod, refArg ] | named "Effect.Ref" "modifyImpl" modFn -> do
            guard (case unwrapTcoExpr refArg of
              Local _ rLvl -> not (Array.elem rLvl paramLvls)
              _ -> false)
            { curKey, curLvl, innerModBody } <- case unwrapTcoExpr cbMod of
              Abs curParams mb | NEA.length curParams == 1 ->
                let Tuple cid clvl = NEA.head curParams
                in Just { curKey: localId cid clvl, curLvl: clvl, innerModBody: mb }
              _ -> Nothing
            let unwrappedMod = unwrapLets innerModBody
            Tuple stateExpr valueExpr <- case unwrapTcoExpr unwrappedMod.body of
              Lit (LitRecord props) | Array.length props == 2 -> do
                sProp <- Array.find (\(Prop k _) -> k == "state") props
                vProp <- Array.find (\(Prop k _) -> k == "value") props
                case sProp, vProp of
                  Prop _ se, Prop _ ve -> Just (Tuple se ve)
              _ -> Nothing
            let
              bound1 = if tv.indexed then
                let Tuple iId iLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 0)
                    Tuple vId vLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 1)
                in Map.insert (localId iId iLvl) { name: "int64(" <> tv.idxName <> ")", goType: TypeInt64 }
                     (Map.insert (localId vId vLvl) { name: tv.valName, goType: tv.srcElemGo } context.bound)
                else
                let Tuple vId vLvl = NEA.head grouped.args
                in Map.insert (localId vId vLvl) { name: tv.valName, goType: tv.srcElemGo } context.bound
              checkAcc = foldl (\acc item ->
                { ok: acc.ok && isPureTotalValue bound1 acc.levels item.val
                , levels: Array.snoc acc.levels item.lvl
                }) { ok: true, levels: Array.snoc paramLvls curLvl } unwrappedMod.lets
            guard (checkAcc.ok
              && isPureTotalValue bound1 checkAcc.levels stateExpr
              && isPureTotalValue bound1 checkAcc.levels valueExpr)
            let
              resRef = translate (childContext context Nothing) startId refArg
              refStVar = "traverseEff_refSt_" <> tv.suffix
              stateIsInt = getExprType stateExpr == Int || ArrayTraverseTotal.totalInt checkAcc.levels stateExpr
              buildLoop curGoTy curVarName nextVarName nid =
                let
                  initB = Map.insert curKey { name: curVarName, goType: curGoTy } bound1
                  letAcc = foldl
                    (\acc item ->
                      let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
                          origKey = localId item.ident item.lvl
                          vName = origKey <> "_hrm_" <> show r.nextId
                      in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
                         , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
                         , nextId: r.nextId + 1
                         })
                    { stmts: [], bound: initB, nextId: nid }
                    unwrappedMod.lets
                  rState = translate (childContext (context { bound = letAcc.bound }) (if curGoTy == TypeInt64 then Just Int else Nothing)) letAcc.nextId stateExpr
                  rVal = translate (childContext (context { bound = letAcc.bound }) (if tv.outIsInt then Just Int else Nothing)) rState.nextId valueExpr
                  nextStateVal = if curGoTy == TypeInt64
                    then coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
                    else boxGoExpr codegenStateRef modNameStr rState.expr rState.exprType
                  storedVal = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType tv.outElemTarget
                  loopStmt = GoForRange (tv.idxName <> ", " <> tv.valName <> " := range " <> tv.srcName)
                    ([ GoMutate "_" (GoVar tv.idxName) ]
                      <> letAcc.stmts
                      <> flattenStmts rState.stmts
                      <> [ GoAssign nextVarName nextStateVal ]
                      <> flattenStmts rVal.stmts
                      <> [ GoMutate (tv.outName <> "[" <> tv.idxName <> "]") storedVal
                         , GoMutate curVarName (GoVar nextVarName)
                         ])
                in { loopStmt, nextId: rVal.nextId }
              valLoop = buildLoop TypeValue ("traverseEff_curV_" <> tv.suffix) ("traverseEff_nxtV_" <> tv.suffix) resRef.nextId
              valBranchStmts =
                [ GoAssign ("traverseEff_curV_" <> tv.suffix) (GoSelector (GoVar refStVar) "Val")
                , valLoop.loopStmt
                , GoMutate (refStVar <> ".Val") (GoVar ("traverseEff_curV_" <> tv.suffix))
                ]
              Tuple innerLockedStmts finalNid = if stateIsInt then
                let intLoop = buildLoop TypeInt64 ("traverseEff_curI_" <> tv.suffix) ("traverseEff_nxtI_" <> tv.suffix) valLoop.nextId
                in Tuple
                  [ GoIfElse (rawGo (refStVar <> ".Val.Type == gopurs_runtime.TypeInt"))
                      [ GoAssign ("traverseEff_curI_" <> tv.suffix) (rawGo (refStVar <> ".Val.IntVal"))
                      , intLoop.loopStmt
                      , GoMutate (refStVar <> ".Val") (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar ("traverseEff_curI_" <> tv.suffix) ])
                      ]
                      valBranchStmts
                  ] intLoop.nextId
                else Tuple valBranchStmts valLoop.nextId
              lockedBlock = GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ GoVar tv.srcName ]) (GoInt 0))
                ([ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType ])
                 , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
                 ] <> innerLockedStmts <>
                 [ GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") [] ])
                []
            pure { preStmts: resRef.stmts, bodyStmts: [ lockedBlock ], nextId: finalNid }
          _ -> Nothing
      else Nothing
    _ -> Nothing

tryInlineTraverseBody
  :: TranslateExpr -> ExprContext -> TraverseLoopVars -> Int -> TcoExpr
  -> Maybe { preStmts :: StmtTree, stepStmts :: Array GoExpr, nextId :: Int }
tryInlineTraverseBody translate context@{ codegenStateRef, modNameStr } tv startId cbArg =
  case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
          paramArr = NEA.toArray grouped.args
          expectedCount = if tv.indexed then 2 else 1
      in if Array.length paramArr == expectedCount then
        let
          bound1 = if tv.indexed then
            let Tuple iId iLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 0)
                Tuple vId vLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 1)
            in Map.insert (localId iId iLvl) { name: "int64(" <> tv.idxName <> ")", goType: TypeInt64 }
                 (Map.insert (localId vId vLvl) { name: tv.valName, goType: tv.srcElemGo } context.bound)
            else
            let Tuple vId vLvl = NEA.head grouped.args
            in Map.insert (localId vId vLvl) { name: tv.valName, goType: tv.srcElemGo } context.bound
          loopCtx = (childContext context (if tv.outIsInt then Just Int else Nothing))
            { bound = bound1
            , options = { isTail: false, inEffectBlock: true }
            , mbExpectedGoType = if tv.outIsInt then Just TypeInt64 else Nothing
            }
          opaqueCtx = (childContext context Nothing)
            { bound = bound1
            , options = { isTail: false, inEffectBlock: false }
            }
          runBody expr = case emitRefModifyBody translate loopCtx startId expr of
            Just imm -> imm
            Nothing -> case unwrapTcoExpr expr of
              EffectDefer inner -> runBody inner
              _ ->
                if isEffectNode expr then translate loopCtx startId expr
                else
                  let r = translate opaqueCtx startId expr
                  in r { expr = executeIfOpaque expr (boxGoExpr codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue }
          bodyRes = runBody grouped.body
          stored = coerceGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType tv.outElemTarget
        in Just { preStmts: StmtEmpty, stepStmts: flattenStmts bodyRes.stmts <> [ GoMutate (tv.outName <> "[" <> tv.idxName <> "]") stored ], nextId: bodyRes.nextId }
      else Nothing
    _ -> Nothing

emitTryPure :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitTryPure translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Effect.Exception" "try" fn && Array.length args == 1)
  actionArg <- Array.index args 0
  valExpr <- unwrapPureEffect context.bound [] actionArg
  let unwrapped = unwrapLets valExpr
  let checkAcc = foldl (\acc item ->
        { ok: acc.ok && isPureTotalValue context.bound acc.levels item.val
        , levels: Array.snoc acc.levels item.lvl
        }) { ok: true, levels: [] } unwrapped.lets
  guard (checkAcc.ok && isPureTotalValue context.bound checkAcc.levels unwrapped.body)
  let
    letAcc = foldl
      (\acc item ->
        let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
            origKey = localId item.ident item.lvl
            vName = origKey <> "_tp_" <> show r.nextId
        in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
           , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
           , nextId: r.nextId + 1
           })
      { stmts: [], bound: context.bound, nextId }
      unwrapped.lets
    resVal = translate (childContext (context { bound = letAcc.bound }) Nothing) letAcc.nextId unwrapped.body
    eitherTy = ADT "Data.Either.Either" [ "Data", "Either", "Either" ] [ Any, Any ]
    prepared = AdtExprs.prepareSaturated metadata modNameStr (Just (ModuleName "Data.Either")) "Right" eitherTy
    f0Ty = (AdtExprs.saturatedFieldType prepared 0).goType
    rightRes = AdtExprs.saturated codegenStateRef prepared
      { exprs: [ coerceGoExpr codegenStateRef modNameStr resVal.expr resVal.exprType f0Ty ], exprTypes: [ f0Ty ] }
    boxedRight = boxGoExpr codegenStateRef modNameStr rightRes.expr rightRes.exprType
    bodyStmts = letAcc.stmts <> flattenStmts resVal.stmts <> [ GoReturn boxedRight ]
  pure
    { stmts: StmtEmpty
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncBlock [ Tuple "_" TypeValue ] bodyStmts TypeValue ]
    , exprType: TypeValue
    , nextId: resVal.nextId
    }

stripDeferExpr :: TcoExpr -> TcoExpr
stripDeferExpr expr = case unwrapTcoExpr expr of
  EffectDefer inner -> stripDeferExpr inner
  _ -> expr

matchScalarRefTraversePlan :: ExprContext -> Int -> Level -> TcoExpr -> TcoExpr -> Maybe ScalarRefTraversePlan
matchScalarRefTraversePlan context@{ metadata, modNameStr, moduleFunctions } nextId refLvl refBinding refBody = do
  guard (Array.null context.recVars)
  -- 1. Recognize `ref <- Effect.Ref.new initExpr` (or `_new`)
  initExpr <- case unwrapTcoExpr (stripDeferExpr refBinding) of
    UncurriedApp fn [ initArg ] | named "Effect.Ref" "_new" fn || namedPrefix "Effect.Ref" "new" fn -> Just initArg
    _ ->
      let Tuple fn spine = collectGoSpine (stripDeferExpr refBinding)
      in case getGoSpineArgs spine of
        [ initArg ] | named "Effect.Ref" "_new" fn || namedPrefix "Effect.Ref" "new" fn -> Just initArg
        _ -> Nothing
  guard (getExprType initExpr == Int || ArrayTraverseTotal.totalInt [] initExpr)
  -- 2. Recognize `res <- traverse (\x -> Ref.modify ... ref) xs; pure (fold res)`
  Tuple resLvl { travBinding, travBody } <- case unwrapTcoExpr (stripDeferExpr refBody) of
    EffectBind _ rLvl tb tbody -> Just (Tuple rLvl { travBinding: tb, travBody: tbody })
    _ -> Nothing
  let
    Tuple travFn travSpine = collectGoSpine (stripDeferExpr travBinding)
    travArgs = getGoSpineArgs travSpine
  { indexed, cbArg, xsArg } <- case unwrapTcoExpr travFn, travArgs of
    Accessor dict acc, [ appDict, cb, xs ]
      | isTraverseField acc && named "Data.Traversable" "traversableArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    Accessor dict acc, [ appDict, cb, xs ]
      | isTraverseWithIndexField acc && named "Data.TraversableWithIndex" "traversableWithIndexArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: true, cbArg: cb, xsArg: xs }
    _, [ dict, appDict, cb, xs ]
      | namedPrefix "Data.Traversable" "traverse" travFn
      && named "Data.Traversable" "traversableArray" dict
      && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    _, [ dict, appDict, cb, xs ]
      | (namedPrefix "Data.TraversableWithIndex" "traverseWithIndex" travFn || namedPrefix "Data.TraversableWithIndex" "traverseWithIndexDefault" travFn)
      && named "Data.TraversableWithIndex" "traversableWithIndexArray" dict
      && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: true, cbArg: cb, xsArg: xs }
    _, _ -> Nothing
  -- Ref must never escape into xsArg or after traverse!
  guard (not (usesLevel refLvl xsArg) && not (usesLevel refLvl travBody))
  -- 3. Recognize pure Ref.modify on `refLvl` inside `cbArg`
  { paramArr, paramLvls, curKey, curLvl, lets, stateExpr, valueExpr } <- case unwrapTcoExpr cbArg of
    Abs params body -> do
      let grouped = collectCurriedAbs params body
          pArr = NEA.toArray grouped.args
          expectedCount = if indexed then 2 else 1
      guard (Array.length pArr == expectedCount)
      let pLvls = map snd pArr
          unwrappedBody = stripDeferExpr grouped.body
          Tuple modFn modSpine = collectGoSpine unwrappedBody
      case getGoSpineArgs modSpine of
        [ cbMod, refArg ] | named "Effect.Ref" "modifyImpl" modFn -> do
          guard (case unwrapTcoExpr refArg of
            Local _ l -> l == refLvl
            _ -> false)
          { ck, cl, mb } <- case unwrapTcoExpr cbMod of
            Abs curParams b | NEA.length curParams == 1 ->
              let Tuple cid clvl = NEA.head curParams
              in Just { ck: localId cid clvl, cl: clvl, mb: b }
            _ -> Nothing
          let uMod = unwrapLets mb
          Tuple se ve <- case unwrapTcoExpr uMod.body of
            Lit (LitRecord props) | Array.length props == 2 -> do
              sProp <- Array.find (\(Prop k _) -> k == "state") props
              vProp <- Array.find (\(Prop k _) -> k == "value") props
              case sProp, vProp of
                Prop _ sE, Prop _ vE -> Just (Tuple sE vE)
            _ -> Nothing
          guard (not (usesLevel refLvl se) && not (usesLevel refLvl ve)
            && not (any (\it -> usesLevel refLvl it.val) uMod.lets))
          pure { paramArr: pArr, paramLvls: pLvls, curKey: ck, curLvl: cl, lets: uMod.lets, stateExpr: se, valueExpr: ve }
        _ -> Nothing
    _ -> Nothing
  -- 4. Recognize `pure (fold res)` where `fold` has a valid ArrayFoldDescriptor
  foldCall <- case unwrapTcoExpr (stripDeferExpr travBody) of
    EffectPure e -> Just e
    _ -> Nothing
  let
    Tuple foldFn foldSpine = collectGoSpine foldCall
    foldArgs = getGoSpineArgs foldSpine
  guard (case foldArgs of
    [ arg0 ] -> case unwrapTcoExpr arg0 of
      Local _ l -> l == resLvl
      _ -> false
    _ -> false)
  target <- curriedTarget context.bound foldFn
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) target.mbMod == Just modNameStr || target.mbMod == Nothing
  info <- if isLocal then Map.lookup target.name moduleFunctions
    else do
      mn <- target.mbMod
      Map.lookup (unwrap mn <> "." <> target.name) metadata.globalFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeNativeArray TypeInt64 ] && info.fRet == TypeInt64)
  descriptor <- info.arrayFold
  guard (validDescriptor descriptor)
  -- 5. Verify total integer state & value expressions
  let
    idxName = "refTrav_i_" <> show nextId
    valName = "refTrav_v_" <> show nextId
    bound1 = if indexed then
      let Tuple iId iLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 0)
          Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 1)
      in Map.insert (localId iId iLvl) { name: "int64(" <> idxName <> ")", goType: TypeInt64 }
           (Map.insert (localId vId vLvl) { name: valName, goType: TypeInt64 } context.bound)
      else
      let Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 0)
      in Map.insert (localId vId vLvl) { name: valName, goType: TypeInt64 } context.bound
    checkAcc = foldl (\acc item ->
      { ok: acc.ok && isPureTotalValue bound1 acc.levels item.val
      , levels: Array.snoc acc.levels item.lvl
      }) { ok: true, levels: Array.snoc paramLvls curLvl } lets
  guard (checkAcc.ok
    && isPureTotalValue bound1 checkAcc.levels stateExpr
    && isPureTotalValue bound1 checkAcc.levels valueExpr)
  guard (ArrayTraverseTotal.totalInt checkAcc.levels stateExpr && ArrayTraverseTotal.totalInt checkAcc.levels valueExpr)
  pure { initExpr, indexed, xsArg, paramArr, paramLvls, curKey, curLvl, lets, stateExpr, valueExpr, descriptor }

buildScalarRefFoldCallback :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ScalarRefFoldCallback
buildScalarRefFoldCallback translate context@{ codegenStateRef, modNameStr } startId foldedCallback =
  let
    contribInfo = IndexedAddLanes.extractContribution foldedCallback
    inlineContrib32 = do
      cInfo <- contribInfo
      _ <- IndexedAddLanes.inlineInt32Expr (Map.singleton (snd cInfo.value) 31)
        (Map.fromFoldable [ Tuple (snd cInfo.index) (GoVar "__i"), Tuple (snd cInfo.value) (GoVar "__v") ])
        cInfo.body
      pure \idx32 val32 ->
        fromMaybe (rawGo "int32(0)")
          (IndexedAddLanes.inlineInt32Expr (Map.singleton (snd cInfo.value) 31)
            (Map.fromFoldable [ Tuple (snd cInfo.index) idx32, Tuple (snd cInfo.value) val32 ])
            cInfo.body)
    foldFallback = case contribInfo of
      Just cInfo ->
        let
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) [ cInfo.index, cInfo.value ]
          cbCtx = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just Int, mbExpectedGoType = Just TypeInt64 }
          r = translate cbCtx startId cInfo.body
        in { expr: GoFuncLit params (flattenStmts r.stmts) (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64) TypeInt64
           , nextId: r.nextId, isContrib: true }
      Nothing -> case unwrapTcoExpr foldedCallback of
        Abs parameters callbackBody ->
          let
            grouped = collectCurriedAbs parameters callbackBody
            params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) (NEA.toArray grouped.args)
            cbCtx = context
              { depth = context.depth + 1, bound = bindParameters params context.bound
              , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
              , mbExpectedExprType = Just Int, mbExpectedGoType = Just TypeInt64 }
            r = translate cbCtx startId grouped.body
          in { expr: GoFuncLit params (flattenStmts r.stmts) (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64) TypeInt64
             , nextId: r.nextId, isContrib: false }
        _ -> { expr: rawGo "nil", nextId: startId, isContrib: false }
  in
    { inlineContrib32, foldFallback }

tryPureInt32RefStep
  :: ScalarRefTraversePlan -> Level -> String -> String -> String
  -> Maybe (GoExpr -> GoExpr -> GoExpr) -> Maybe (String -> Array GoExpr)
tryPureInt32RefStep plan refLvl suffix curName resName inlineContrib32 = do
  step32 <- inlineContrib32
  let
    valLvl = if plan.indexed then fromMaybe refLvl (map snd (Array.index plan.paramArr 1)) else fromMaybe refLvl (map snd (Array.index plan.paramArr 0))
    baseMags = Map.fromFoldable ([ Tuple plan.curLvl 31, Tuple valLvl 31 ] <>
      if plan.indexed then [ Tuple (fromMaybe refLvl (map snd (Array.index plan.paramArr 0))) 31 ] else [])
    baseEnv i32 v32 c32 = Map.fromFoldable ([ Tuple plan.curLvl c32, Tuple valLvl v32 ] <>
      if plan.indexed then [ Tuple (fromMaybe refLvl (map snd (Array.index plan.paramArr 0))) i32 ] else [])
    evalLets mags env idx_ = case Array.index plan.lets idx_ of
      Nothing -> do
        s32 <- IndexedAddLanes.inlineInt32Expr mags env plan.stateExpr
        v32 <- IndexedAddLanes.inlineInt32Expr mags env plan.valueExpr
        pure { s32, v32 }
      Just item -> do
        _ <- IndexedAddLanes.inlineInt32Expr mags env item.val
        let letVar = "refTrav_l_" <> show idx_ <> "_" <> suffix
        evalLets (Map.insert item.lvl 31 mags) (Map.insert item.lvl (GoVar letVar) env) (idx_ + 1)
  _ <- evalLets baseMags (baseEnv (GoVar "__i") (GoVar "__v") (GoVar "__c")) 0
  pure \sliceTarget ->
    let
      cur32 = "refTrav_cur32_" <> suffix
      res32 = "refTrav_res32_" <> suffix
      i32Var = "refTrav_i32_" <> suffix
      v32Var = "refTrav_v32_" <> suffix
      buildLetStmts mags env idx_ = case Array.index plan.lets idx_ of
        Nothing ->
          let s32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags env plan.stateExpr)
              v32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags env plan.valueExpr)
          in [ GoMutate cur32 s32
             , GoMutate res32 (GoBinOp "+" (GoVar res32) (step32 (GoCall (GoVar "int32") [ GoVar i32Var ]) v32))
             ]
        Just item ->
          let val32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags env item.val)
              letVar = "refTrav_l_" <> show idx_ <> "_" <> suffix
          in [ GoAssign letVar val32 ]
            <> buildLetStmts (Map.insert item.lvl 31 mags) (Map.insert item.lvl (GoVar letVar) env) (idx_ + 1)
      loopStmts = buildLetStmts baseMags (baseEnv (GoCall (GoVar "int32") [ GoVar i32Var ]) (GoVar v32Var) (GoVar cur32)) 0
    in
      [ GoAssign cur32 (GoCall (GoVar "int32") [ GoVar curName ])
      , GoAssign res32 (GoCall (GoVar "int32") [ GoVar resName ])
      , GoForRange (i32Var <> ", " <> v32Var <> " := range " <> sliceTarget) loopStmts
      , GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ rawGo sliceTarget ]) (GoInt 0))
          [ GoMutate resName (GoCall (GoVar "int64") [ GoVar res32 ]) ] []
      ]

buildScalarRefInt64Loop
  :: TranslateExpr -> ExprContext -> ScalarRefTraversePlan -> Level -> ScalarRefFoldCallback
  -> { suffix :: String, idxName :: String, valName :: String, curName :: String, resName :: String, foldName :: String }
  -> String -> GoExpr -> Int -> { stmts :: Array GoExpr, nextId :: Int }
buildScalarRefInt64Loop translate context@{ codegenStateRef, modNameStr } plan refLvl foldCb names sliceTarget readElem nid =
  let
    elemVar = "refTrav_e_" <> names.suffix
    initB = Map.insert plan.curKey { name: names.curName, goType: TypeInt64 }
      (if plan.indexed then
        let Tuple iId iLvl = fromMaybe (Tuple Nothing refLvl) (Array.index plan.paramArr 0)
            Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index plan.paramArr 1)
        in Map.insert (localId iId iLvl) { name: "int64(" <> names.idxName <> ")", goType: TypeInt64 }
             (Map.insert (localId vId vLvl) { name: elemVar, goType: TypeInt64 } context.bound)
        else
        let Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index plan.paramArr 0)
        in Map.insert (localId vId vLvl) { name: elemVar, goType: TypeInt64 } context.bound)
    letAcc = foldl
      (\acc item ->
        let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
            origKey = localId item.ident item.lvl
            vName = origKey <> "_rt_" <> show r.nextId
        in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
           , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
           , nextId: r.nextId + 1
           })
      { stmts: [], bound: initB, nextId: nid }
      plan.lets
    rState = translate (childContext (context { bound = letAcc.bound }) (Just Int)) letAcc.nextId plan.stateExpr
    rVal = translate (childContext (context { bound = letAcc.bound }) (Just Int)) rState.nextId plan.valueExpr
    nxtVal = coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
    outVal = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType TypeInt64
    accUpdate = case foldCb.inlineContrib32 of
      Just step32 ->
        GoMutate names.resName (GoBinOp "+" (GoVar names.resName)
          (GoCall (GoVar "int64") [ step32 (GoCall (GoVar "int32") [ GoVar names.idxName ]) (GoCall (GoVar "int32") [ outVal ]) ]))
      Nothing ->
        if foldCb.foldFallback.isContrib then
          GoMutate names.resName (GoBinOp "+" (GoVar names.resName) (GoCall (GoVar names.foldName) [ GoCall (GoVar "int64") [ GoVar names.idxName ], outVal ]))
        else
          GoMutate names.resName (GoCall (GoVar names.foldName) [ GoCall (GoVar "int64") [ GoVar names.idxName ], GoVar names.resName, outVal ])
    normStmt = if foldCb.foldFallback.isContrib then
      [ GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ rawGo sliceTarget ]) (GoInt 0))
          [ GoMutate names.resName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar names.resName ] ]) ] [] ]
      else []
  in
    { stmts:
        [ GoForRange (names.idxName <> ", " <> names.valName <> " := range " <> sliceTarget)
            ([ GoMutate "_" (GoVar names.idxName)
             , GoAssign elemVar readElem
             ] <> letAcc.stmts
               <> flattenStmts rState.stmts
               <> [ GoAssign ("refTrav_nxt_" <> names.suffix) nxtVal ]
               <> flattenStmts rVal.stmts
               <> [ accUpdate
                  , GoMutate names.curName (GoVar ("refTrav_nxt_" <> names.suffix))
                  ])
        ] <> normStmt
    , nextId: rVal.nextId
    }

emitScalarRefTraverseFold :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitScalarRefTraverseFold translate context@{ codegenStateRef, modNameStr } nextId _refIdent refLvl refBinding refBody = do
  plan <- matchScalarRefTraversePlan context nextId refLvl refBinding refBody
  -- Build the fused scalarized loop (ZERO EffectRef alloc, ZERO Mutex, ZERO output array alloc).
  let
    idxName = "refTrav_i_" <> show nextId
    valName = "refTrav_v_" <> show nextId
    resInit = translate (childContext context (Just Int)) (nextId + 1) plan.initExpr
    resXs = translate (childContext context Nothing) resInit.nextId plan.xsArg
    start = max (maximumLevel (neutralExpr refBody)) (maximumLevel plan.descriptor.callback) + resXs.nextId + 1
    foldedCallback = Tco.analyze [] (evalState (freshen plan.descriptor.callback) start)
    foldCb = buildScalarRefFoldCallback translate context (resXs.nextId + 1) foldedCallback
    suffix = show foldCb.foldFallback.nextId
    xsName = "refTrav_xs_" <> suffix
    curName = "refTrav_cur_" <> suffix
    resName = "refTrav_res_" <> suffix
    foldName = "refTrav_fold_" <> suffix
    pureInt32Step = tryPureInt32RefStep plan refLvl suffix curName resName foldCb.inlineContrib32
    names = { suffix, idxName, valName, curName, resName, foldName }
    buildInt64Loop = buildScalarRefInt64Loop translate context plan refLvl foldCb names
    foldDecl = case foldCb.inlineContrib32 of
      Just _ -> []
      Nothing -> [ GoAssign foldName foldCb.foldFallback.expr ]
    initInt = coerceGoExpr codegenStateRef modNameStr resInit.expr resInit.exprType TypeInt64
    retInt = case context.mbExpectedGoType, context.mbExpectedExprType of
      Just TypeInt64, _ -> true
      _, Just (ADT "Effect.Effect" _ [ Int ]) -> true
      _, Just Int -> true
      _, _ -> false
    finish sourceStmts finalNid =
      let
        body = foldDecl <>
          [ GoAssign curName initInt
          , GoAssign xsName resXs.expr
          , GoAssign resName (GoCall (GoVar "int64") [ GoInt plan.descriptor.seed ])
          ] <> sourceStmts
        outExpr = GoCall (GoFuncLit [] body (GoVar resName) TypeInt64) []
      in pure
        { stmts: resInit.stmts <> resXs.stmts
        , expr: if retInt then outExpr else boxGoExpr codegenStateRef modNameStr outExpr TypeInt64
        , exprType: if retInt then TypeInt64 else TypeValue
        , nextId: finalNid + 1
        }
  case resXs.exprType of
    TypeNativeArray TypeInt64 ->
      let l = buildInt64Loop xsName (GoVar valName) (foldCb.foldFallback.nextId + 1)
      in finish l.stmts l.nextId
    TypeNativeArray _ ->
      let l = buildInt64Loop xsName (GoSelector (GoVar valName) "IntVal") (foldCb.foldFallback.nextId + 1)
      in finish l.stmts l.nextId
    _ ->
      let
        s8 = "refTrav_s8_" <> suffix
        s32 = "refTrav_s32_" <> suffix
        s64 = "refTrav_s64_" <> suffix
        sVal = "refTrav_sVal_" <> suffix
        l8 = buildInt64Loop s8 (GoCall (GoVar "int64") [ GoVar valName ]) (foldCb.foldFallback.nextId + 1)
        l32Fallback = buildInt64Loop s32 (GoCall (GoVar "int64") [ GoVar valName ]) l8.nextId
        l64 = buildInt64Loop s64 (GoVar valName) l32Fallback.nextId
        lVal = buildInt64Loop sVal (GoSelector (GoVar valName) "IntVal") l64.nextId
        stmts32 = case pureInt32Step of
          Just emit32 -> emit32 s32
          Nothing -> l32Fallback.stmts
      in finish
        [ GoIfElse (rawGo (xsName <> ".Type == gopurs_runtime.TypeByteArray"))
            ([ GoAssign s8 (rawGo ("gopurs_runtime.ByteSlice(" <> xsName <> ")")) ] <> l8.stmts)
            [ GoIfElse (rawGo (xsName <> ".Type == gopurs_runtime.TypeInt32Array"))
                ([ GoAssign s32 (rawGo ("gopurs_runtime.Int32Slice(" <> xsName <> ")")) ] <> stmts32)
                [ GoIfElse (rawGo (xsName <> ".Type == gopurs_runtime.TypeIntArray"))
                    ([ GoAssign s64 (rawGo ("gopurs_runtime.Int64Slice(" <> xsName <> ")")) ] <> l64.stmts)
                    ([ GoAssign sVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar xsName ]) ] <> lVal.stmts)
                ]
            ]
        ] lVal.nextId

emitRefPrimitiveImmediate :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefPrimitiveImmediate translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ initArg ] | named "Effect.Ref" "_new" fn || namedPrefix "Effect.Ref" "new" fn ->
      let
        rInit = translate (childContext context Nothing) nextId initArg
        initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
      in Just
        { stmts: rInit.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "NewEffectRef") [ initBox ]
        , exprType: TypeValue
        , nextId: rInit.nextId
        }
    [ refArg ] | named "Effect.Ref" "read" fn ->
      let
        rRef = translate (childContext context Nothing) nextId refArg
        refBox = boxGoExpr codegenStateRef modNameStr rRef.expr rRef.exprType
        suffix = show rRef.nextId
        stVar = "refRd_st_" <> suffix
        valVar = "refRd_val_" <> suffix
      in Just
        { stmts: rRef.stmts
            <> StmtLeaf (GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ refBox ]))
            <> StmtLeaf (GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Lock") [])
            <> StmtLeaf (GoAssign valVar (GoSelector (GoVar stVar) "Val"))
            <> StmtLeaf (GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Unlock") [])
        , expr: GoVar valVar
        , exprType: TypeValue
        , nextId: rRef.nextId + 1
        }
    [ valArg, refArg ] | named "Effect.Ref" "write" fn ->
      let
        rVal = translate (childContext context Nothing) nextId valArg
        rRef = translate (childContext context Nothing) rVal.nextId refArg
        valBox = boxGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType
        refBox = boxGoExpr codegenStateRef modNameStr rRef.expr rRef.exprType
        suffix = show rRef.nextId
        stVar = "refWr_st_" <> suffix
      in Just
        { stmts: rVal.stmts <> rRef.stmts
            <> StmtLeaf (GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ refBox ]))
            <> StmtLeaf (GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Lock") [])
            <> StmtLeaf (GoMutate (stVar <> ".Val") valBox)
            <> StmtLeaf (GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Unlock") [])
        , expr: rawGo "gopurs_runtime.Value{}"
        , exprType: TypeValue
        , nextId: rRef.nextId + 1
        }
    _ -> Nothing

emitForE :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitForE immediate translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Effect" "forE" fn)
  { loArg, hiArg, cbArg } <- case args of
    [ lo, hi, cb ] -> Just { loArg: lo, hiArg: hi, cbArg: cb }
    _ -> Nothing
  Tuple (Tuple iIdent iLvl) effBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 -> Just (Tuple (NEA.head params) body)
    _ -> Nothing
  let
    rLo = translate (childContext context (Just Int)) nextId loArg
    rHi = translate (childContext context (Just Int)) rLo.nextId hiArg
    suffix = show rHi.nextId
    loVar = "forE_lo_" <> suffix
    hiVar = "forE_hi_" <> suffix
    iVar = "forE_i_" <> suffix
    loExpr = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
    hiExpr = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
    bound1 = Map.insert (localId iIdent iLvl) { name: iVar, goType: TypeInt64 } context.bound
    makeFor bodyStmts =
      GoForRange (iVar <> " := " <> loVar <> "; " <> iVar <> " < " <> hiVar <> "; " <> iVar <> "++")
        (Array.cons (GoMutate "_" (GoVar iVar)) bodyStmts)
    setupStmts = [ GoAssign loVar loExpr, GoAssign hiVar hiExpr ]
    finish extraPre runStmts finalNid =
      if immediate then
        pure
          { stmts: rLo.stmts <> rHi.stmts <> extraPre <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
          , expr: rawGo "gopurs_runtime.Value{}"
          , exprType: TypeValue
          , nextId: finalNid
          }
      else
        pure
          { stmts: rLo.stmts <> rHi.stmts <> extraPre
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
              [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn (rawGo "gopurs_runtime.Value{}") ]) TypeValue ]
          , exprType: TypeValue
          , nextId: finalNid
          }
  case extractHoistedRefModify bound1 iLvl effBody of
    Just hoisted ->
      let h = emitHoistedRefUpdateLoop translate context (rHi.nextId + 1) suffix makeFor (GoBinOp "<" (GoVar loVar) (GoVar hiVar)) bound1 hoisted
      in finish h.preStmts (setupStmts <> [ h.loopBlock ]) h.nextId
    Nothing ->
      let
        loopCtx = (childContext context Nothing) { bound = bound1, options = { isTail: false, inEffectBlock: true } }
        rBody = case emitRefModifyBody translate loopCtx (rHi.nextId + 1) effBody of
          Just r -> r
          Nothing -> case ImmediateEffectBranches.emit translate loopCtx (rHi.nextId + 1) effBody of
            Just r -> r
            Nothing ->
              let opaque = not (isEffectNode effBody)
                  effCtx = if opaque then loopCtx { options = { isTail: false, inEffectBlock: false } } else loopCtx
                  r = translate effCtx (rHi.nextId + 1) effBody
              in if opaque then r { expr = executeIfOpaque effBody (boxGoExpr context.codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue } else r
        iterStmts = flattenStmts rBody.stmts <> [ GoMutate "_" rBody.expr ]
      in finish StmtEmpty (setupStmts <> [ makeFor iterStmts ]) rBody.nextId

emitForeachE :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitForeachE immediate translate context@{ metadata, modNameStr } nextId fn args = do
  guard (named "Effect" "foreachE" fn)
  { xsArg, cbArg } <- case args of
    [ xs, cb ] -> Just { xsArg: xs, cbArg: cb }
    _ -> Nothing
  Tuple (Tuple vIdent vLvl) effBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 -> Just (Tuple (NEA.head params) body)
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    srcVar = "foreachE_src_" <> suffix
    valVar = "foreachE_v_" <> suffix
    inElemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType cbArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 0)
        Nothing -> Any
    inElemGoTy = goTypeOf metadata modNameStr inElemExprTy
    srcSetup = case rXs.exprType, inElemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcVar rXs.expr, elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ rXs.expr ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ rXs.expr ]), elemGo: TypeString }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ rXs.expr ]), elemGo: TypeFloat64 }
      _, _ ->
        let s = arraySource ("foreachE_in_" <> suffix) srcVar rXs.exprType
        in { assign: GoBlock [ GoAssign ("foreachE_in_" <> suffix) rXs.expr, s.assignment ], elemGo: s.elementType }
    bound1 = Map.insert (localId vIdent vLvl) { name: valVar, goType: srcSetup.elemGo } context.bound
    makeFor bodyStmts =
      GoForRange ("_, " <> valVar <> " := range " <> srcVar)
        (Array.cons (GoMutate "_" (GoVar valVar)) bodyStmts)
    finish extraPre runStmts finalNid =
      if immediate then
        pure
          { stmts: rXs.stmts <> extraPre <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
          , expr: rawGo "gopurs_runtime.Value{}"
          , exprType: TypeValue
          , nextId: finalNid
          }
      else
        pure
          { stmts: rXs.stmts <> extraPre
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
              [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn (rawGo "gopurs_runtime.Value{}") ]) TypeValue ]
          , exprType: TypeValue
          , nextId: finalNid
          }
  case extractHoistedRefModify bound1 vLvl effBody of
    Just hoisted ->
      let h = emitHoistedRefUpdateLoop translate context (rXs.nextId + 1) suffix makeFor (GoBinOp ">" (GoCall (GoVar "len") [ GoVar srcVar ]) (GoInt 0)) bound1 hoisted
      in finish h.preStmts [ srcSetup.assign, h.loopBlock ] h.nextId
    Nothing ->
      let
        loopCtx = (childContext context Nothing) { bound = bound1, options = { isTail: false, inEffectBlock: true } }
        rBody = case emitRefModifyBody translate loopCtx (rXs.nextId + 1) effBody of
          Just r -> r
          Nothing -> case ImmediateEffectBranches.emit translate loopCtx (rXs.nextId + 1) effBody of
            Just r -> r
            Nothing ->
              let opaque = not (isEffectNode effBody)
                  effCtx = if opaque then loopCtx { options = { isTail: false, inEffectBlock: false } } else loopCtx
                  r = translate effCtx (rXs.nextId + 1) effBody
              in if opaque then r { expr = executeIfOpaque effBody (boxGoExpr context.codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue } else r
        iterStmts = flattenStmts rBody.stmts <> [ GoMutate "_" rBody.expr ]
      in finish StmtEmpty [ srcSetup.assign, makeFor iterStmts ] rBody.nextId

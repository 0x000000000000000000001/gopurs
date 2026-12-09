module Gopurs.Intrinsics.FoldableOps
  ( emit
  , emitScalarRefTraverseFold
  , emitRefModifyImmediate
  , emitImmediateEffect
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
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Opt.Fusion.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Opt.Fusion.ClosedIndexedFolds (validDescriptor)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractExprFuncType, extractFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, maximumLevel)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.Codegen.Tco as Tco
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Level, Pair(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args =
  case emitTraverseEffect translate context nextId expression fn args of
    Just r -> Just r
    Nothing -> case emitFoldM false translate context nextId expression fn args of
      Just r -> Just r
      Nothing -> case emitForE false translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitForeachE false translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitFoldableFind translate context nextId expression fn args of
            Just r -> Just r
            Nothing -> case emitFoldMapString translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitRefModify translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitTryPure translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitDirectFoldlWithIndex translate context nextId fn args of
                    Just r -> Just r
                    Nothing -> case emitIntFnChainFold translate context nextId fn args of
                      Just r -> Just r
                      Nothing -> emitInlineFoldlWithIndex translate context nextId expression fn args

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

-- ---- 1. Data.Traversable.traverse on Array + Effect.applicativeEffect ----

emitTraverseEffect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitTraverseEffect translate context@{ metadata, codegenStateRef, modNameStr } nextId expression fn args = do
  { indexed, cbArg, xsArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "traverse"), [ appDict, cb, xs ]
      | named "Data.Traversable" "traversableArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    Accessor dict (GetProp "traverseWithIndex"), [ appDict, cb, xs ]
      | named "Data.TraversableWithIndex" "traversableWithIndexArray" dict && named "Effect" "applicativeEffect" appDict ->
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
    -- Determine input & output element types from callback signature or TAST
    cbSig = extractFuncType cbArg
    inElemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case cbSig of
        Just sig -> fromMaybe Any (Array.index sig.fArgs (if indexed then 1 else 0))
        Nothing -> Any
    inElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr inElemExprTy
    outElemExprTy = case getExprType expression of
      ADT _ [ "Effect", "Effect" ] [ Array t ] -> t
      _ -> case cbSig of
        Just sig -> case sig.fRet of
          ADT _ [ "Effect", "Effect" ] [ t ] -> t
          _ -> Any
        Nothing -> Any
    outElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr outElemExprTy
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
    -- If callback is a pure loop-invariant Effect.Ref.modify, hoist AsEffectRef + Mu.Lock/Unlock outside the loop!
    hoistedRefLoop = case unwrapTcoExpr cbArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
            paramArr = NEA.toArray grouped.args
            expectedCount = if indexed then 2 else 1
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
                bound1 = if indexed then
                  let Tuple iId iLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 0)
                      Tuple vId vLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 1)
                  in Map.insert (localId iId iLvl) { name: "int64(" <> idxName <> ")", goType: TypeInt64 }
                       (Map.insert (localId vId vLvl) { name: valName, goType: srcSetup.elemGo } context.bound)
                  else
                  let Tuple vId vLvl = NEA.head grouped.args
                  in Map.insert (localId vId vLvl) { name: valName, goType: srcSetup.elemGo } context.bound
                checkAcc = foldl (\acc item ->
                  { ok: acc.ok && isPureTotalValue bound1 acc.levels item.val
                  , levels: Array.snoc acc.levels item.lvl
                  }) { ok: true, levels: Array.snoc paramLvls curLvl } unwrappedMod.lets
              guard (checkAcc.ok
                && isPureTotalValue bound1 checkAcc.levels stateExpr
                && isPureTotalValue bound1 checkAcc.levels valueExpr)
              let
                resRef = translate (childContext context Nothing) (resXs.nextId + 1) refArg
                refStVar = "traverseEff_refSt_" <> suffix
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
                    rVal = translate (childContext (context { bound = letAcc.bound }) (if outIsInt then Just Int else Nothing)) rState.nextId valueExpr
                    nextStateVal = if curGoTy == TypeInt64
                      then coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
                      else boxGoExpr codegenStateRef modNameStr rState.expr rState.exprType
                    storedVal = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType outElemTarget
                    loopStmt = GoForRange (idxName <> ", " <> valName <> " := range " <> srcName)
                      ([ GoMutate "_" (GoVar idxName) ]
                        <> letAcc.stmts
                        <> flattenStmts rState.stmts
                        <> [ GoAssign nextVarName nextStateVal ]
                        <> flattenStmts rVal.stmts
                        <> [ GoMutate (outName <> "[" <> idxName <> "]") storedVal
                           , GoMutate curVarName (GoVar nextVarName)
                           ])
                  in { loopStmt, nextId: rVal.nextId }
                valLoop = buildLoop TypeValue ("traverseEff_curV_" <> suffix) ("traverseEff_nxtV_" <> suffix) resRef.nextId
                valBranchStmts =
                  [ GoAssign ("traverseEff_curV_" <> suffix) (GoSelector (GoVar refStVar) "Val")
                  , valLoop.loopStmt
                  , GoMutate (refStVar <> ".Val") (GoVar ("traverseEff_curV_" <> suffix))
                  ]
                Tuple innerLockedStmts finalNid = if stateIsInt then
                  let intLoop = buildLoop TypeInt64 ("traverseEff_curI_" <> suffix) ("traverseEff_nxtI_" <> suffix) valLoop.nextId
                  in Tuple
                    [ GoIfElse (rawGo (refStVar <> ".Val.Type == gopurs_runtime.TypeInt"))
                        [ GoAssign ("traverseEff_curI_" <> suffix) (rawGo (refStVar <> ".Val.IntVal"))
                        , intLoop.loopStmt
                        , GoMutate (refStVar <> ".Val") (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar ("traverseEff_curI_" <> suffix) ])
                        ]
                        valBranchStmts
                    ] intLoop.nextId
                  else Tuple valBranchStmts valLoop.nextId
                lockedBlock = GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ GoVar srcName ]) (GoInt 0))
                  ([ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType ])
                   , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
                   ] <> innerLockedStmts <>
                   [ GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") [] ])
                  []
              pure { preStmts: resRef.stmts, bodyStmts: [ lockedBlock ], nextId: finalNid }
            _ -> Nothing
        else Nothing
      _ -> Nothing
    -- If callback is an adjacent lambda, inline its Effect body directly into the loop!
    inlineBody = case unwrapTcoExpr cbArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
            paramArr = NEA.toArray grouped.args
            expectedCount = if indexed then 2 else 1
        in if Array.length paramArr == expectedCount then
          let
            bound1 = if indexed then
              let Tuple iId iLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 0)
                  Tuple vId vLvl = fromMaybe (Tuple Nothing (NEA.head grouped.args # \(Tuple _ l) -> l)) (Array.index paramArr 1)
              in Map.insert (localId iId iLvl) { name: "int64(" <> idxName <> ")", goType: TypeInt64 }
                   (Map.insert (localId vId vLvl) { name: valName, goType: srcSetup.elemGo } context.bound)
              else
              let Tuple vId vLvl = NEA.head grouped.args
              in Map.insert (localId vId vLvl) { name: valName, goType: srcSetup.elemGo } context.bound
            loopCtx = (childContext context (if outIsInt then Just Int else Nothing))
              { bound = bound1
              , options = { isTail: false, inEffectBlock: true }
              , mbExpectedGoType = if outIsInt then Just TypeInt64 else Nothing
              }
            opaqueCtx = (childContext context Nothing)
              { bound = bound1
              , options = { isTail: false, inEffectBlock: false }
              }
            -- Execute the effect body inside the loop!
            runBody expr = case emitRefModifyBody translate loopCtx (resXs.nextId + 1) expr of
              Just imm -> imm
              Nothing -> case unwrapTcoExpr expr of
                EffectDefer inner -> runBody inner
                _ ->
                  if isEffectNode expr then translate loopCtx (resXs.nextId + 1) expr
                  else
                    let r = translate opaqueCtx (resXs.nextId + 1) expr
                    in r { expr = executeIfOpaque expr (boxGoExpr codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue }
            bodyRes = runBody grouped.body
            stored = coerceGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType outElemTarget
          in Just { preStmts: StmtEmpty, stepStmts: flattenStmts bodyRes.stmts <> [ GoMutate (outName <> "[" <> idxName <> "]") stored ], nextId: bodyRes.nextId }
        else Nothing
      _ -> Nothing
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

-- ---- 2. Data.Foldable.find / Data.Array.find on Array with lambda predicate ----

emitFoldableFind :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldableFind translate context@{ metadata, codegenStateRef, modNameStr } nextId expression fn args = do
  Tuple predArg xsArg <- case args of
    [ dict, p, xs ]
      | namedPrefix "Data.Foldable" "find" fn && named "Data.Foldable" "foldableArray" dict ->
        Just (Tuple p xs)
    [ p, xs ]
      | namedPrefix "Data.Array" "find" fn -> Just (Tuple p xs)
    [ p, xs ]
      | namedPrefix "Data.Foldable" "find" fn && isArrayType (getExprType xs) ->
        Just (Tuple p xs)
    _ -> Nothing
  Tuple paramKey predBody <- case unwrapTcoExpr predArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let
    elemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case getExprType expression of
        ADT _ [ "Data", "Maybe", "Maybe" ] [ t ] -> t
        _ -> Any
    elemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr elemExprTy
    resXs = translate (childContext context Nothing) nextId xsArg
    suffix = show resXs.nextId
    inName = "findArr_in_" <> suffix
    valName = "findArr_v_" <> suffix
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    makeLoopBody sliceExpr iterElemGoTy nextNid =
      let
        varName = if iterElemGoTy == elemGoTy then valName else "findArr_elem_" <> suffix
        convertStmt = if iterElemGoTy == elemGoTy then []
          else [ GoAssign varName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) iterElemGoTy elemGoTy) ]
        bound' = Map.insert paramKey { name: varName, goType: elemGoTy } context.bound
        condRes = translate (childContext (context { bound = bound' }) (Just Boolean)) nextNid predBody
        condBool = coerceGoExpr codegenStateRef modNameStr condRes.expr condRes.exprType TypeBool
        foundVal = boxGoExpr codegenStateRef modNameStr (GoVar varName) elemGoTy
      in
        { stmt: GoForRange ("_, " <> valName <> " := range " <> sliceExpr)
            (convertStmt <> flattenStmts condRes.stmts <>
              [ GoIfElse condBool
                  [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ foundVal, rawGo "true" ]) ] []
              ])
        , nextId: condRes.nextId
        }
    nothingExpr = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]
    mkResult bodyStmts finalNextId =
      { stmts: resXs.stmts
      , expr: GoCall (GoFuncBlock [] bodyStmts maybeStructTy) []
      , exprType: maybeStructTy
      , nextId: finalNextId
      }
  pure case resXs.exprType, elemGoTy of
    TypeNativeArray inner, _ ->
      case makeLoopBody inName inner (resXs.nextId + 1) of
        { stmt, nextId: finalNextId } ->
          mkResult [ GoAssign inName resXs.expr, stmt, GoReturn nothingExpr ] finalNextId
    TypeValue, TypeInt64 ->
      -- Fast path for BOTH TypeInt32Array (zero copy, zero alloc!) and TypeIntArray!
      let
        s32 = "findArr_s32_" <> suffix
        s64 = "findArr_s64_" <> suffix
        sVal = "findArr_sv_" <> suffix
      in
        case makeLoopBody s64 TypeInt64 (resXs.nextId + 1) of
          { stmt: stmt64, nextId: nid64 } ->
            case makeLoopBody sVal TypeValue nid64 of
              { stmt: stmtVal, nextId: nidVal } ->
                let
                  -- For TypeInt32Array, cast int32 -> int64 in register without allocating a slice!
                  varName = "findArr_e32_" <> suffix
                  bound32 = Map.insert paramKey { name: varName, goType: TypeInt64 } context.bound
                  cond32 = translate (childContext (context { bound = bound32 }) (Just Boolean)) nidVal predBody
                  cond32Bool = coerceGoExpr codegenStateRef modNameStr cond32.expr cond32.exprType TypeBool
                  stmt32 = GoForRange ("_, " <> valName <> " := range " <> s32)
                    ([ GoAssign varName (GoCall (GoVar "int64") [ GoVar valName ]) ] <> flattenStmts cond32.stmts <>
                      [ GoIfElse cond32Bool
                          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar varName ], rawGo "true" ]) ] []
                      ])
                in
                  mkResult
                    [ GoAssign inName resXs.expr
                    , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeInt32Array"))
                        [ GoAssign s32 (rawGo ("gopurs_runtime.Int32Slice(" <> inName <> ")"))
                        , stmt32
                        , GoReturn nothingExpr
                        ] []
                    , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeIntArray"))
                        [ GoAssign s64 (rawGo ("gopurs_runtime.Int64Slice(" <> inName <> ")"))
                        , stmt64
                        , GoReturn nothingExpr
                        ] []
                    , GoAssign sVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar inName ])
                    , stmtVal
                    , GoReturn nothingExpr
                    ]
                    cond32.nextId
    _, _ ->
      let s = arraySource inName ("findArr_src_" <> suffix) resXs.exprType
      in
        case makeLoopBody s.target s.elementType (resXs.nextId + 1) of
          { stmt, nextId: finalNextId } ->
            mkResult [ GoAssign inName resXs.expr, s.assignment, stmt, GoReturn nothingExpr ] finalNextId
  where
  isArrayType (Array _) = true
  isArrayType _ = false

-- ---- 3. Data.Foldable.foldMap / foldMapDefaultR / foldMapDefaultL to String ----

emitFoldMapString :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldMapString translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  let
    isFoldMapName = namedPrefix "Data.Foldable" "foldMap" fn
      || namedPrefix "Data.Foldable" "foldMapDefaultR" fn
      || namedPrefix "Data.Foldable" "foldMapDefaultL" fn
  guard isFoldMapName
  Tuple cbArg xsArg <- case args of
    [ foldDict, monDict, cb, xs ]
      | named "Data.Foldable" "foldableArray" foldDict && named "Data.Monoid" "monoidString" monDict ->
        Just (Tuple cb xs)
    [ monDict, cb, xs ]
      | named "Data.Monoid" "monoidString" monDict ->
        Just (Tuple cb xs)
    _ -> Nothing
  Tuple paramKey cbBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let
    elemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType cbArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 0)
        Nothing -> Any
    elemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr elemExprTy
    resXs = translate (childContext context Nothing) nextId xsArg
    suffix = show resXs.nextId
    srcName = "foldMapStr_src_" <> suffix
    valName = "foldMapStr_v_" <> suffix
    sbName = "foldMapStr_sb_" <> suffix
    bufName = "foldMapStr_buf_" <> suffix
    src = case resXs.exprType, elemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcName resXs.expr, elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ resXs.expr ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resXs.expr ]), elemGo: TypeString }
      _, _ ->
        let s = arraySource ("foldMapStr_in_" <> suffix) srcName resXs.exprType
        in { assign: GoBlock [ GoAssign ("foldMapStr_in_" <> suffix) resXs.expr, s.assignment ], elemGo: s.elementType }
    bodyBound = Map.insert paramKey { name: valName, goType: src.elemGo } context.bound
    bodyCtx = childContext (context { bound = bodyBound }) (Just String)
    emitAppendPieces expr nid = case unwrapTcoExpr expr of
      PrimOp (Op2 OpStringAppend l r) ->
        let a = emitAppendPieces l nid
            b = emitAppendPieces r a.nextId
        in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
      App _ _ ->
        let Tuple f sp = collectGoSpine expr
            as = getGoSpineArgs sp
        in case as of
          [ l, r ] | named "Data.Semigroup" "concatString" f ->
            let a = emitAppendPieces l nid
                b = emitAppendPieces r a.nextId
            in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
          [ nArg ] | named "Data.Show" "showIntImpl" f ->
            let rn = translate (childContext bodyCtx (Just Int)) nid nArg
                nv = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
                writeCall = GoCall (GoSelector (GoVar sbName) "Write")
                  [ GoCall (GoRaw { text: "strconv.AppendInt", imports: [ "strconv" ] })
                      [ rawGo (bufName <> "[:0]"), nv, GoInt 10 ]
                  ]
            in { stmts: flattenStmts rn.stmts <> [ writeCall ], usesBuf: true, nextId: rn.nextId }
          _ -> fallbackPiece expr nid
      _ -> fallbackPiece expr nid
    fallbackPiece expr nid =
      let re = translate bodyCtx nid expr
          sv = coerceGoExpr codegenStateRef modNameStr re.expr re.exprType TypeString
      in { stmts: flattenStmts re.stmts <> [ GoCall (GoSelector (GoVar sbName) "WriteString") [ sv ] ]
         , usesBuf: false
         , nextId: re.nextId
         }
    pieces = emitAppendPieces cbBody (resXs.nextId + 1)
    bufDecl = if pieces.usesBuf then [ rawGo ("var " <> bufName <> " [24]byte") ] else []
    body =
      [ src.assign
      , GoRaw { text: "var " <> sbName <> " strings.Builder", imports: [ "strings" ] }
      , GoCall (GoSelector (GoVar sbName) "Grow") [ GoBinOp "*" (GoCall (GoVar "len") [ GoVar srcName ]) (GoInt 4) ]
      ] <> bufDecl <>
      [ GoForRange ("_, " <> valName <> " := range " <> srcName) pieces.stmts
      ]
  pure
    { stmts: resXs.stmts
    , expr: GoCall (GoFuncLit [] body (GoCall (GoSelector (GoVar sbName) "String") []) TypeString) []
    , exprType: TypeString
    , nextId: pieces.nextId
    }

-- ---- 4. Direct Effect.Ref.modifyImpl with literal { state, value } lambda ----

unwrapLets :: TcoExpr -> { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }, body :: TcoExpr }
unwrapLets expr = case unwrapTcoExpr expr of
  Let ident lvl val inner ->
    let rest = unwrapLets inner
    in { lets: Array.cons { ident, lvl, val } rest.lets, body: rest.body }
  _ -> { lets: [], body: expr }

emitRefModifyBody :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitRefModifyBody translate context nextId expr =
  let Tuple fn spine = collectGoSpine expr
  in emitRefModifyImpl true translate context nextId fn (getGoSpineArgs spine)

emitRefModifyImmediate :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitRefModifyImmediate = emitRefModifyBody

emitRefModify :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModify = emitRefModifyImpl false

emitRefModifyImpl :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModifyImpl immediate translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  kind <-
    if named "Effect.Ref" "modifyImpl" fn && Array.length args == 2 then Just "modifyImpl"
    else if (namedPrefix "Effect.Ref" "modify_" fn || namedPrefix "Effect.Ref" "modify" fn) && Array.length args == 2 then
      Just (if namedPrefix "Effect.Ref" "modify_" fn then "modify_" else "modify")
    else Nothing
  cbArg <- Array.index args 0
  refArg <- Array.index args 1
  Tuple paramKey innerBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let unwrapped = unwrapLets innerBody
  Tuple stateExpr mbValueExpr <- case kind of
    "modifyImpl" -> case unwrapTcoExpr unwrapped.body of
      Lit (LitRecord props) | Array.length props == 2 -> do
        sProp <- Array.find (\(Prop k _) -> k == "state") props
        vProp <- Array.find (\(Prop k _) -> k == "value") props
        case sProp, vProp of
          Prop _ se, Prop _ ve -> Just (Tuple se (Just ve))
      _ -> Nothing
    "modify" -> Just (Tuple unwrapped.body (Just unwrapped.body))
    _ -> Just (Tuple unwrapped.body Nothing)
  let
    resRef = translate (childContext context Nothing) nextId refArg
    refBox = boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType
    suffix = show resRef.nextId
    refVar = "refMod_ref_" <> suffix
    curVar = "refMod_cur_" <> suffix
    initBound = Map.insert paramKey { name: curVar, goType: TypeValue } context.bound
    letAcc = foldl
      (\acc item ->
        let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
            origKey = localId item.ident item.lvl
            vName = origKey <> "_rm_" <> show r.nextId
        in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
           , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
           , nextId: r.nextId + 1
           })
      { stmts: [], bound: initBound, nextId: resRef.nextId + 1 }
      unwrapped.lets
    resState = translate (childContext (context { bound = letAcc.bound }) Nothing) letAcc.nextId stateExpr
    stateBox = boxGoExpr codegenStateRef modNameStr resState.expr resState.exprType
    stVar = "refMod_st_" <> suffix
    valVar = "refMod_val_" <> suffix
    { extraStmts, valExpr, valType, finalNextId } = case kind, mbValueExpr of
      "modifyImpl", Just valueExpr ->
        let resVal = translate (childContext (context { bound = letAcc.bound }) Nothing) resState.nextId valueExpr
        in { extraStmts: flattenStmts resVal.stmts, valExpr: resVal.expr, valType: resVal.exprType, finalNextId: resVal.nextId }
      "modify", _ ->
        let newStateVar = "refMod_next_" <> suffix
        in { extraStmts: [ GoAssign newStateVar resState.expr ], valExpr: GoVar newStateVar, valType: resState.exprType, finalNextId: resState.nextId }
      _, _ ->
        { extraStmts: [], valExpr: rawGo "gopurs_runtime.Value{}", valType: TypeValue, finalNextId: resState.nextId }
    storeExpr = case kind of
      "modify" -> boxGoExpr codegenStateRef modNameStr valExpr valType
      _ -> stateBox
    runStmts =
      [ GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ GoVar refVar ])
      , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Lock") []
      , GoAssign curVar (GoSelector (GoVar stVar) "Val")
      ]
      <> letAcc.stmts
      <> flattenStmts resState.stmts
      <> extraStmts
      <> [ GoMutate (stVar <> ".Val") storeExpr
         , GoAssign valVar valExpr
         , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Unlock") []
         ]
  if immediate then
    pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox) <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
      , expr: GoVar valVar
      , exprType: valType
      , nextId: finalNextId
      }
  else
    let valBox = boxGoExpr codegenStateRef modNameStr (GoVar valVar) valType
    in pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox)
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
          [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn valBox ]) TypeValue ]
      , exprType: TypeValue
      , nextId: finalNextId
      }

-- ---- 5. Pure-body elision for Effect.Exception.try (pure totalExpr) ----

isPureTotalValue :: Map.Map String { name :: String, goType :: GoType } -> Array Level -> TcoExpr -> Boolean
isPureTotalValue bound localLevels expr =
  ArrayTraverseTotal.totalInt localLevels expr || case unwrapTcoExpr expr of
    Lit (LitNumber _) -> true
    Lit (LitString _) -> true
    Lit (LitChar _) -> true
    Lit (LitBoolean _) -> true
    Local ident lvl ->
      Array.elem lvl localLevels || case Map.lookup (localId ident lvl) bound of
        Just { goType } -> goType == TypeInt64 || goType == TypeFloat64 || goType == TypeString || goType == TypeBool
        Nothing -> false
    Accessor base (GetProp _) -> isPureNativeRecordAccess bound base
    PrimOp (Op2 _ l r) -> isPureTotalValue bound localLevels l && isPureTotalValue bound localLevels r
    PrimOp (Op1 _ v) -> isPureTotalValue bound localLevels v
    _ -> false

isPureNativeRecordAccess :: Map.Map String { name :: String, goType :: GoType } -> TcoExpr -> Boolean
isPureNativeRecordAccess bound expr = case unwrapTcoExpr expr of
  Local ident lvl -> case Map.lookup (localId ident lvl) bound of
    Just { goType: TypeRecord _ } -> true
    _ -> false
  _ -> false

unwrapPureEffect :: Map.Map String { name :: String, goType :: GoType } -> Array Level -> TcoExpr -> Maybe TcoExpr
unwrapPureEffect bound levels expr = case unwrapTcoExpr expr of
  EffectPure val -> Just val
  EffectDefer inner -> unwrapPureEffect bound levels inner
  Let ident lvl val body -> do
    guard (isPureTotalValue bound levels val)
    inner <- unwrapPureEffect bound (Array.snoc levels lvl) body
    pure (TcoExpr (case expr of TcoExpr a _ -> a) (Let ident lvl val inner))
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

-- ---- 6. Direct native foldlWithIndexImpl over pure scalar direct functions ----

isPureScalarGoType :: GoType -> Boolean
isPureScalarGoType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  _ -> false

emitDirectFoldlWithIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDirectFoldlWithIndex translate context@{ metadata, modNameStr, moduleFunctions, codegenStateRef } nextId fn args = do
  guard (named "Data.FoldableWithIndex" "foldlWithIndexImpl" fn && Array.length args == 3 && Array.null context.recVars)
  cbArg <- Array.index args 0
  seedArg <- Array.index args 1
  arrArg <- Array.index args 2
  { mbMod, name } <- curriedTarget context.bound cbArg
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  info <- if isLocal then Map.lookup name moduleFunctions
    else do
      mn <- mbMod
      Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
  guard (info.arity == 3)
  Tuple accTy elemTy <- case info.fArgs of
    [ TypeInt64, a, e ] | info.fRet == a && isPureScalarGoType a && isPureScalarGoType e -> Just (Tuple a e)
    _ -> Nothing
  let
    resSeed = translate (childContext context Nothing) nextId seedArg
    resArr = translate ((childContext context Nothing) { mbExpectedGoType = Just (TypeNativeArray elemTy) }) resSeed.nextId arrArg
    suffix = show resArr.nextId
    accName = "directFoldI_acc_" <> suffix
    srcName = "directFoldI_src_" <> suffix
    idxName = "directFoldI_i_" <> suffix
    valName = "directFoldI_v_" <> suffix
    seedExpr = coerceGoExpr codegenStateRef modNameStr resSeed.expr resSeed.exprType accTy
    callCb elemExpr =
      GoMutate accName (GoCall (GoRef info.reference) [ GoCall (GoVar "int64") [ GoVar idxName ], GoVar accName, elemExpr ])
    loopFor target elemExpr =
      GoForRange (idxName <> ", " <> valName <> " := range " <> target) [ callCb elemExpr ]
    loopStmts = case resArr.exprType of
      TypeNativeArray inner ->
        [ GoAssign srcName resArr.expr
        , loopFor srcName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) inner elemTy)
        ]
      _ -> case elemTy of
        TypeString ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resArr.expr ])
          , loopFor srcName (GoVar valName)
          ]
        TypeFloat64 ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ resArr.expr ])
          , loopFor srcName (GoVar valName)
          ]
        TypeInt64 ->
          let inName = "directFoldI_in_" <> suffix
          in
            [ GoAssign inName resArr.expr
            , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeInt32Array"))
                [ GoAssign (srcName <> "_i32") (rawGo ("gopurs_runtime.Int32Slice(" <> inName <> ")"))
                , loopFor (srcName <> "_i32") (GoCall (GoVar "int64") [ GoVar valName ])
                ]
                [ GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeIntArray"))
                    [ GoAssign (srcName <> "_i64") (rawGo ("gopurs_runtime.Int64Slice(" <> inName <> ")"))
                    , loopFor (srcName <> "_i64") (GoVar valName)
                    ]
                    [ GoAssign (srcName <> "_v") (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar inName ])
                    , loopFor (srcName <> "_v") (GoSelector (GoVar valName) "IntVal")
                    ]
                ]
            ]
        _ ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ resArr.expr ])
          , loopFor srcName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) TypeValue elemTy)
          ]
    body = [ GoAssign accName seedExpr ] <> loopStmts
  pure
    { stmts: resSeed.stmts <> resArr.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar accName) accTy) []
    , exprType: accTy
    , nextId: resArr.nextId + 1
    }

emitInlineFoldlWithIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldlWithIndex translate context@{ metadata, modNameStr, codegenStateRef } nextId expression fn args = do
  guard (named "Data.FoldableWithIndex" "foldlWithIndexImpl" fn && Array.length args == 3 && Array.null context.recVars)
  cbArg <- Array.index args 0
  seedArg <- Array.index args 1
  arrArg <- Array.index args 2
  { args: params, body: cbBody } <- case unwrapTcoExpr cbArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  Tuple iParam (Tuple accParam elemParam) <- case NEA.toArray params of
    [ p0, p1, p2 ] -> Just (Tuple p0 (Tuple p1 p2))
    _ -> Nothing
  let
    resSeed = translate (childContext context Nothing) nextId seedArg
    resArr = translate (childContext context Nothing) resSeed.nextId arrArg
    -- Only specialize when we have a native typed array or a scalar accumulator
    -- where avoiding Apply3/boxing pays off cleanly.
    accExprTy = getExprType expression
    accGoFromExpr = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr accExprTy
    accGoTy = case accGoFromExpr of
      TypeValue -> resSeed.exprType
      t -> t
    isInteresting = case resArr.exprType of
      TypeNativeArray _ -> true
      _ -> accGoTy == TypeInt64 || accGoTy == TypeFloat64 || accGoTy == TypeString || accGoTy == TypeBool
  guard isInteresting
  let
    suffix = show resArr.nextId
    accName = "inlineFoldI_acc_" <> suffix
    snapName = "inlineFoldI_cur_" <> suffix
    srcName = "inlineFoldI_src_" <> suffix
    idxRawName = "inlineFoldI_iraw_" <> suffix
    idxName = "inlineFoldI_i_" <> suffix
    valName = "inlineFoldI_v_" <> suffix
    Tuple mbI iLvl = iParam
    Tuple mbAcc accLvl = accParam
    Tuple mbElem elemLvl = elemParam
    seedExpr = coerceGoExpr codegenStateRef modNameStr resSeed.expr resSeed.exprType accGoTy
    Tuple srcAssign elemGoTy = case resArr.exprType of
      TypeNativeArray inner -> Tuple (GoAssign srcName resArr.expr) inner
      _ -> case getExprType arrArg of
        Array Int -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeInt64
        Array String -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeString
        Array Number -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeFloat64
        _ -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeValue
    bodyBound = Map.insert (localId mbElem elemLvl) { name: valName, goType: elemGoTy }
      (Map.insert (localId mbAcc accLvl) { name: snapName, goType: accGoTy }
        (Map.insert (localId mbI iLvl) { name: idxName, goType: TypeInt64 } context.bound))
    bodyCtx = (childContext context (if accExprTy == Any then Nothing else Just accExprTy))
      { bound = bodyBound
      , mbExpectedGoType = Just accGoTy
      }
    rBody = translate bodyCtx (resArr.nextId + 1) cbBody
    nextAccExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopBody =
      [ GoAssign idxName (GoCall (GoVar "int64") [ GoVar idxRawName ])
      , GoMutate "_" (GoVar idxName)
      , GoAssign snapName (GoVar accName)
      , GoMutate "_" (GoVar snapName)
      , GoMutate "_" (GoVar valName)
      ]
      <> flattenStmts rBody.stmts
      <> [ GoMutate accName nextAccExpr ]
    blockBody =
      [ GoAssign accName seedExpr
      , srcAssign
      , GoForRange (idxRawName <> ", " <> valName <> " := range " <> srcName) loopBody
      ]
  pure
    { stmts: resSeed.stmts <> resArr.stmts
    , expr: GoCall (GoFuncLit [] blockBody (GoVar accName) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

-- ---- 7. Scalarized non-escaping Effect.Ref + traverse + ArrayFoldDescriptor fusion ----

usesLevel :: Level -> TcoExpr -> Boolean
usesLevel target (TcoExpr _ syntax) = case syntax of
  Local _ lvl -> lvl == target
  _ -> any (usesLevel target) syntax

neutralExpr :: TcoExpr -> NeutralExpr
neutralExpr (TcoExpr _ syntax) = NeutralExpr (map neutralExpr syntax)

emitScalarRefTraverseFold
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitScalarRefTraverseFold translate context@{ metadata, modNameStr, moduleFunctions, codegenStateRef } nextId _refIdent refLvl refBinding refBody = do
  guard (Array.null context.recVars)
  -- 1. Recognize `ref <- Effect.Ref.new initExpr` (or `_new`)
  let
    stripDefer expr = case unwrapTcoExpr expr of
      EffectDefer inner -> stripDefer inner
      _ -> expr
  initExpr <- case unwrapTcoExpr (stripDefer refBinding) of
    UncurriedApp fn [ initArg ] | named "Effect.Ref" "_new" fn || namedPrefix "Effect.Ref" "new" fn -> Just initArg
    _ ->
      let Tuple fn spine = collectGoSpine (stripDefer refBinding)
      in case getGoSpineArgs spine of
        [ initArg ] | named "Effect.Ref" "_new" fn || namedPrefix "Effect.Ref" "new" fn -> Just initArg
        _ -> Nothing
  guard (getExprType initExpr == Int || ArrayTraverseTotal.totalInt [] initExpr)
  -- 2. Recognize `res <- traverse (\x -> Ref.modify ... ref) xs; pure (fold res)`
  Tuple resLvl { travBinding, travBody } <- case unwrapTcoExpr (stripDefer refBody) of
    EffectBind _ rLvl tb tbody -> Just (Tuple rLvl { travBinding: tb, travBody: tbody })
    _ -> Nothing
  let
    Tuple travFn travSpine = collectGoSpine (stripDefer travBinding)
    travArgs = getGoSpineArgs travSpine
  { indexed, cbArg, xsArg } <- case unwrapTcoExpr travFn, travArgs of
    Accessor dict (GetProp "traverse"), [ appDict, cb, xs ]
      | named "Data.Traversable" "traversableArray" dict && named "Effect" "applicativeEffect" appDict ->
        Just { indexed: false, cbArg: cb, xsArg: xs }
    Accessor dict (GetProp "traverseWithIndex"), [ appDict, cb, xs ]
      | named "Data.TraversableWithIndex" "traversableWithIndexArray" dict && named "Effect" "applicativeEffect" appDict ->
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
          unwrappedBody = stripDefer grouped.body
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
  foldCall <- case unwrapTcoExpr (stripDefer travBody) of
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
  -- 6. Build the fused scalarized loop (ZERO EffectRef alloc, ZERO Mutex, ZERO output array alloc!)
  let
    resInit = translate (childContext context (Just Int)) (nextId + 1) initExpr
    resXs = translate (childContext context Nothing) resInit.nextId xsArg
    start = max (maximumLevel (neutralExpr refBody)) (maximumLevel descriptor.callback) + resXs.nextId + 1
    foldedCallback = Tco.analyze [] (evalState (freshen descriptor.callback) start)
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
          r = translate cbCtx (resXs.nextId + 1) cInfo.body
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
            r = translate cbCtx (resXs.nextId + 1) grouped.body
          in { expr: GoFuncLit params (flattenStmts r.stmts) (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64) TypeInt64
             , nextId: r.nextId, isContrib: false }
        _ -> { expr: rawGo "nil", nextId: resXs.nextId + 1, isContrib: false }
    suffix = show foldFallback.nextId
    xsName = "refTrav_xs_" <> suffix
    curName = "refTrav_cur_" <> suffix
    resName = "refTrav_res_" <> suffix
    foldName = "refTrav_fold_" <> suffix
    -- Try pure int32 body for state & value (eliminates IntAdd narrowing per element on []int32!)
    pureInt32Step = do
      step32 <- inlineContrib32
      let
        valLvl = if indexed then fromMaybe refLvl (map snd (Array.index paramArr 1)) else fromMaybe refLvl (map snd (Array.index paramArr 0))
        baseMags = Map.fromFoldable ([ Tuple curLvl 31, Tuple valLvl 31 ] <>
          if indexed then [ Tuple (fromMaybe refLvl (map snd (Array.index paramArr 0))) 31 ] else [])
        baseEnv i32 v32 c32 = Map.fromFoldable ([ Tuple curLvl c32, Tuple valLvl v32 ] <>
          if indexed then [ Tuple (fromMaybe refLvl (map snd (Array.index paramArr 0))) i32 ] else [])
        -- Substitute lets sequentially in int32
        evalLets mags env idx_ = case Array.index lets idx_ of
          Nothing -> do
            s32 <- IndexedAddLanes.inlineInt32Expr mags env stateExpr
            v32 <- IndexedAddLanes.inlineInt32Expr mags env valueExpr
            pure { s32, v32 }
          Just item -> do
            _ <- IndexedAddLanes.inlineInt32Expr mags env item.val
            let letVar = "refTrav_l_" <> show idx_ <> "_" <> suffix
            rest <- evalLets (Map.insert item.lvl 31 mags) (Map.insert item.lvl (GoVar letVar) env) (idx_ + 1)
            pure rest
      _ <- evalLets baseMags (baseEnv (GoVar "__i") (GoVar "__v") (GoVar "__c")) 0
      pure \sliceTarget ->
        let
          cur32 = "refTrav_cur32_" <> suffix
          res32 = "refTrav_res32_" <> suffix
          i32Var = "refTrav_i32_" <> suffix
          v32Var = "refTrav_v32_" <> suffix
          buildLetStmts mags env idx_ = case Array.index lets idx_ of
            Nothing ->
              let s32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags env stateExpr)
                  v32 = fromMaybe (rawGo "int32(0)") (IndexedAddLanes.inlineInt32Expr mags env valueExpr)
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
    -- General int64 loop for []int64 / []Value / general Int bodies
    buildInt64Loop sliceTarget readElem nid =
      let
        elemVar = "refTrav_e_" <> suffix
        initB = Map.insert curKey { name: curName, goType: TypeInt64 }
          (if indexed then
            let Tuple iId iLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 0)
                Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 1)
            in Map.insert (localId iId iLvl) { name: "int64(" <> idxName <> ")", goType: TypeInt64 }
                 (Map.insert (localId vId vLvl) { name: elemVar, goType: TypeInt64 } context.bound)
            else
            let Tuple vId vLvl = fromMaybe (Tuple Nothing refLvl) (Array.index paramArr 0)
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
          lets
        rState = translate (childContext (context { bound = letAcc.bound }) (Just Int)) letAcc.nextId stateExpr
        rVal = translate (childContext (context { bound = letAcc.bound }) (Just Int)) rState.nextId valueExpr
        nxtVal = coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
        outVal = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType TypeInt64
        accUpdate = case inlineContrib32 of
          Just step32 ->
            GoMutate resName (GoBinOp "+" (GoVar resName)
              (GoCall (GoVar "int64") [ step32 (GoCall (GoVar "int32") [ GoVar idxName ]) (GoCall (GoVar "int32") [ outVal ]) ]))
          Nothing ->
            if foldFallback.isContrib then
              GoMutate resName (GoBinOp "+" (GoVar resName) (GoCall (GoVar foldName) [ GoCall (GoVar "int64") [ GoVar idxName ], outVal ]))
            else
              GoMutate resName (GoCall (GoVar foldName) [ GoCall (GoVar "int64") [ GoVar idxName ], GoVar resName, outVal ])
        normStmt = if foldFallback.isContrib then
          [ GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ rawGo sliceTarget ]) (GoInt 0))
              [ GoMutate resName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar resName ] ]) ] [] ]
          else []
      in
        { stmts:
            [ GoForRange (idxName <> ", " <> valName <> " := range " <> sliceTarget)
                ([ GoMutate "_" (GoVar idxName)
                 , GoAssign elemVar readElem
                 ] <> letAcc.stmts
                   <> flattenStmts rState.stmts
                   <> [ GoAssign ("refTrav_nxt_" <> suffix) nxtVal ]
                   <> flattenStmts rVal.stmts
                   <> [ accUpdate
                      , GoMutate curName (GoVar ("refTrav_nxt_" <> suffix))
                      ])
            ] <> normStmt
        , nextId: rVal.nextId
        }
    foldDecl = case inlineContrib32 of
      Just _ -> []
      Nothing -> [ GoAssign foldName foldFallback.expr ]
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
          , GoAssign resName (GoCall (GoVar "int64") [ GoInt descriptor.seed ])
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
      let l = buildInt64Loop xsName (GoVar valName) (foldFallback.nextId + 1)
      in finish l.stmts l.nextId
    TypeNativeArray _ ->
      let l = buildInt64Loop xsName (GoSelector (GoVar valName) "IntVal") (foldFallback.nextId + 1)
      in finish l.stmts l.nextId
    _ ->
      let
        s32 = "refTrav_s32_" <> suffix
        s64 = "refTrav_s64_" <> suffix
        sVal = "refTrav_sVal_" <> suffix
        l32Fallback = buildInt64Loop s32 (GoCall (GoVar "int64") [ GoVar valName ]) (foldFallback.nextId + 1)
        l64 = buildInt64Loop s64 (GoVar valName) l32Fallback.nextId
        lVal = buildInt64Loop sVal (GoSelector (GoVar valName) "IntVal") l64.nextId
        stmts32 = case pureInt32Step of
          Just emit32 -> emit32 s32
          Nothing -> l32Fallback.stmts
      in finish
        [ GoIfElse (rawGo (xsName <> ".Type == gopurs_runtime.TypeInt32Array"))
            ([ GoAssign s32 (rawGo ("gopurs_runtime.Int32Slice(" <> xsName <> ")")) ] <> stmts32)
            [ GoIfElse (rawGo (xsName <> ".Type == gopurs_runtime.TypeIntArray"))
                ([ GoAssign s64 (rawGo ("gopurs_runtime.Int64Slice(" <> xsName <> ")")) ] <> l64.stmts)
                ([ GoAssign sVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar xsName ]) ] <> lVal.stmts)
            ]
        ] lVal.nextId

-- ---- 8. Native Effect.forE, Effect.foreachE, Effect.Ref.{_new,read,write}, and Data.Foldable.foldM ----

emitImmediateEffect
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitImmediateEffect translate context@{ depth } nextId mbIdent lvl binding body = do
  guard context.options.inEffectBlock
  let
    stripDefer e = case unwrapTcoExpr e of
      EffectDefer inner -> stripDefer inner
      _ -> e
    action = stripDefer binding
    Tuple fn spine = collectGoSpine action
    args = getGoSpineArgs spine
  resAction <- case emitForE true translate context (nextId + 1) fn args of
    Just r -> Just r
    Nothing -> case emitForeachE true translate context (nextId + 1) fn args of
      Just r -> Just r
      Nothing -> case emitFoldM true translate context (nextId + 1) action fn args of
        Just r -> Just r
        Nothing -> case emitRefPrimitiveImmediate translate context (nextId + 1) fn args of
          Just r -> Just r
          Nothing -> emitRefModifyImpl true translate context (nextId + 1) fn args
  let
    used = usesLevel lvl body
    originalName = localId mbIdent lvl
    resultName = originalName <> "_" <> show nextId
    bindStmts =
      if used then StmtLeaf (GoAssign resultName resAction.expr)
      else case resAction.expr of
        GoRaw { text: "gopurs_runtime.Value{}" } -> StmtEmpty
        GoVar _ -> StmtEmpty
        _ -> StmtLeaf (GoMutate "_" resAction.expr)
    newBound =
      if used then Map.insert originalName { name: resultName, goType: resAction.exprType } context.bound
      else context.bound
    bodyCtx = context { depth = depth + 1, bound = newBound, tcoIdent = Nothing, options = { isTail: context.options.isTail, inEffectBlock: true } }
    cont = case ImmediateEffectBranches.emit translate bodyCtx resAction.nextId body of
      Just br -> br
      Nothing ->
        let opaque = not (isEffectNode body)
            effCtx = if opaque then bodyCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyCtx
            r = translate effCtx resAction.nextId body
        in if opaque then r { expr = executeIfOpaque body (boxGoExpr context.codegenStateRef context.modNameStr r.expr r.exprType), exprType = TypeValue } else r
  pure
    { stmts: resAction.stmts <> bindStmts <> cont.stmts
    , expr: cont.expr
    , exprType: cont.exprType
    , nextId: cont.nextId
    }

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

-- Shared pure loop-invariant Effect.Ref.modify_/modify/modifyImpl extractor
-- for Effect.forE and Effect.foreachE so the lock is acquired once outside the loop.
extractHoistedRefModify
  :: Map.Map String { name :: String, goType :: GoType }
  -> Level
  -> TcoExpr
  -> Maybe
       { refArg :: TcoExpr
       , curKey :: String
       , curLvl :: Level
       , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
       , stateExpr :: TcoExpr
       , stateIsInt :: Boolean
       }
extractHoistedRefModify bound elemLvl effBody = do
  let
    unwrappedBody = case unwrapTcoExpr effBody of
      EffectDefer inner -> inner
      _ -> effBody
    Tuple modFn modSpine = collectGoSpine unwrappedBody
    modArgs = getGoSpineArgs modSpine
  Tuple kind (Tuple cbMod refArg) <- case modArgs of
    [ cb, ref ] | named "Effect.Ref" "modifyImpl" modFn -> Just (Tuple "modifyImpl" (Tuple cb ref))
    [ cb, ref ] | namedPrefix "Effect.Ref" "modify_" modFn || namedPrefix "Effect.Ref" "modify" modFn ->
      Just (Tuple "modify_" (Tuple cb ref))
    _ -> Nothing
  guard (case unwrapTcoExpr refArg of
    Local _ rLvl -> rLvl /= elemLvl
    _ -> false)
  Tuple curKey curLvl <- case unwrapTcoExpr cbMod of
    Abs curParams _ | NEA.length curParams == 1 ->
      let Tuple cid clvl = NEA.head curParams
      in Just (Tuple (localId cid clvl) clvl)
    _ -> Nothing
  innerModBody <- case unwrapTcoExpr cbMod of
    Abs _ mb -> Just mb
    _ -> Nothing
  let uMod = unwrapLets innerModBody
  stateExpr <- case kind of
    "modifyImpl" -> case unwrapTcoExpr uMod.body of
      Lit (LitRecord props) | Array.length props == 2 -> do
        Prop _ se <- Array.find (\(Prop k _) -> k == "state") props
        pure se
      _ -> Nothing
    _ -> Just uMod.body
  let
    checkAcc = foldl (\acc item ->
      { ok: acc.ok && isPureTotalValue bound acc.levels item.val
      , levels: Array.snoc acc.levels item.lvl
      }) { ok: true, levels: [ elemLvl, curLvl ] } uMod.lets
  guard (checkAcc.ok && isPureTotalValue bound checkAcc.levels stateExpr)
  let stateIsInt = getExprType stateExpr == Int || ArrayTraverseTotal.totalInt checkAcc.levels stateExpr
  pure { refArg, curKey, curLvl, lets: uMod.lets, stateExpr, stateIsInt }

emitHoistedRefUpdateLoop
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> (Array GoExpr -> GoExpr)
  -> GoExpr
  -> Map.Map String { name :: String, goType :: GoType }
  -> { refArg :: TcoExpr
     , curKey :: String
     , curLvl :: Level
     , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
     , stateExpr :: TcoExpr
     , stateIsInt :: Boolean
     }
  -> { preStmts :: StmtTree, loopBlock :: GoExpr, nextId :: Int }
emitHoistedRefUpdateLoop translate context@{ codegenStateRef, modNameStr } nextId suffix makeFor nonEmptyCond bound1 info =
  let
    resRef = translate (childContext context Nothing) nextId info.refArg
    refStVar = "effLoop_refSt_" <> suffix
    buildLoop curGoTy curVarName nid =
      let
        initB = Map.insert info.curKey { name: curVarName, goType: curGoTy } bound1
        letAcc = foldl
          (\acc item ->
            let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
                origKey = localId item.ident item.lvl
                vName = origKey <> "_el_" <> show r.nextId
            in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
               , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
               , nextId: r.nextId + 1
               })
          { stmts: [], bound: initB, nextId: nid }
          info.lets
        rState = translate (childContext (context { bound = letAcc.bound }) (if curGoTy == TypeInt64 then Just Int else Nothing)) letAcc.nextId info.stateExpr
        nextStateVal = if curGoTy == TypeInt64
          then coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
          else boxGoExpr codegenStateRef modNameStr rState.expr rState.exprType
        loopStmt = makeFor (letAcc.stmts <> flattenStmts rState.stmts <> [ GoMutate curVarName nextStateVal ])
      in { loopStmt, nextId: rState.nextId }
    valLoop = buildLoop TypeValue ("effLoop_curV_" <> suffix) (resRef.nextId + 1)
    valBranch =
      [ GoAssign ("effLoop_curV_" <> suffix) (GoSelector (GoVar refStVar) "Val")
      , valLoop.loopStmt
      , GoMutate (refStVar <> ".Val") (GoVar ("effLoop_curV_" <> suffix))
      ]
    Tuple innerLocked finalNid = if info.stateIsInt then
      let intLoop = buildLoop TypeInt64 ("effLoop_curI_" <> suffix) valLoop.nextId
      in Tuple
        [ GoIfElse (rawGo (refStVar <> ".Val.Type == gopurs_runtime.TypeInt"))
            [ GoAssign ("effLoop_curI_" <> suffix) (rawGo (refStVar <> ".Val.IntVal"))
            , intLoop.loopStmt
            , GoMutate (refStVar <> ".Val") (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar ("effLoop_curI_" <> suffix) ])
            ]
            valBranch
        ] intLoop.nextId
      else Tuple valBranch valLoop.nextId
    loopBlock = GoIfElse nonEmptyCond
      ([ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType ])
       , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
       ] <> innerLocked <>
       [ GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") [] ])
      []
  in { preStmts: resRef.stmts, loopBlock, nextId: finalNid }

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
    inElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr inElemExprTy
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

-- ---- Data.Foldable.foldM on foldableArray for Either, Maybe, and Effect ----

extractPureReadEffect
  :: Map.Map String { name :: String, goType :: GoType }
  -> Array Level
  -> TcoExpr
  -> Maybe { refArg :: TcoExpr, readKey :: String, readLvl :: Level, pureExpr :: TcoExpr }
extractPureReadEffect bound paramLvls expr = case unwrapTcoExpr expr of
  EffectDefer inner -> extractPureReadEffect bound paramLvls inner
  Let _ tmpLvl tmpVal body -> do
    refArg <- matchRefRead tmpVal
    guard (case unwrapTcoExpr refArg of
      Local _ rLvl -> not (Array.elem rLvl paramLvls)
      _ -> false)
    case unwrapTcoExpr body of
      EffectBind rIdent rLvl action cont -> do
        guard (case unwrapTcoExpr action of
          Local _ l -> l == tmpLvl
          _ -> false)
        pureExpr <- case unwrapTcoExpr cont of
          EffectPure e -> Just e
          _ -> Nothing
        guard (not (usesLevel tmpLvl pureExpr))
        guard (isPureTotalValue bound (Array.snoc paramLvls rLvl) pureExpr)
        pure { refArg, readKey: localId rIdent rLvl, readLvl: rLvl, pureExpr }
      _ -> Nothing
  EffectBind rIdent rLvl action cont -> do
    refArg <- matchRefRead action
    guard (case unwrapTcoExpr refArg of
      Local _ rLvl' -> not (Array.elem rLvl' paramLvls)
      _ -> false)
    pureExpr <- case unwrapTcoExpr cont of
      EffectPure e -> Just e
      _ -> Nothing
    guard (isPureTotalValue bound (Array.snoc paramLvls rLvl) pureExpr)
    pure { refArg, readKey: localId rIdent rLvl, readLvl: rLvl, pureExpr }
  _ -> Nothing
  where
  matchRefRead e =
    let Tuple f sp = collectGoSpine e
    in case getGoSpineArgs sp of
      [ ref ] | named "Effect.Ref" "read" f -> Just ref
      _ -> Nothing

-- Emit zero-alloc Either/Maybe fold step statements when every terminal leaf
-- of `cbBody` is a direct Left/Right (or Nothing/Just) constructor.
emitZeroAllocEitherStep
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> String
  -> String
  -> GoType
  -> TcoExpr
  -> Maybe { stmts :: Array GoExpr, nextId :: Int }
emitZeroAllocEitherStep translate context@{ codegenStateRef, modNameStr } nextId accVar leftVar isRightVar accGoTy expr =
  go context nextId expr
  where
  go ctx nid e = case unwrapTcoExpr e of
    CtorSaturated (Qualified (Just (ModuleName "Data.Either")) _) _ _ (Ident "Left") [ Tuple _ errExpr ] ->
      let
        rErr = translate (childContext ctx Nothing) nid errExpr
        errBox = boxGoExpr codegenStateRef modNameStr rErr.expr rErr.exprType
      in Just
        { stmts: flattenStmts rErr.stmts <> [ GoMutate leftVar errBox, GoMutate isRightVar (rawGo "false"), rawGo "break" ]
        , nextId: rErr.nextId
        }
    CtorSaturated (Qualified (Just (ModuleName "Data.Either")) _) _ _ (Ident "Right") [ Tuple _ nxtExpr ] ->
      let
        rNxt = translate (childContext ctx (if accGoTy == TypeInt64 then Just Int else Nothing)) nid nxtExpr
        nxtVal = coerceGoExpr codegenStateRef modNameStr rNxt.expr rNxt.exprType accGoTy
      in Just
        { stmts: flattenStmts rNxt.stmts <> [ GoMutate accVar nxtVal ]
        , nextId: rNxt.nextId
        }
    Let ident lvl val body ->
      let
        rVal = translate (childContext ctx Nothing) nid val
        vName = localId ident lvl <> "_fme_" <> show rVal.nextId
        ctx2 = ctx { bound = Map.insert (localId ident lvl) { name: vName, goType: rVal.exprType } ctx.bound }
      in do
        rBody <- go ctx2 (rVal.nextId + 1) body
        pure { stmts: flattenStmts rVal.stmts <> [ GoAssign vName rVal.expr, GoMutate "_" (GoVar vName) ] <> rBody.stmts, nextId: rBody.nextId }
    Branch branches fallback -> do
      let brArr = NEA.toArray branches
      rFb <- go ctx nid fallback
      res <- foldl
        (\mbAcc (Pair cond brExpr) -> do
          acc <- mbAcc
          let rCond = translate (childContext ctx (Just Boolean)) acc.nid cond
              cBool = coerceGoExpr codegenStateRef modNameStr rCond.expr rCond.exprType TypeBool
          rBr <- go ctx rCond.nextId brExpr
          pure { stmts: flattenStmts rCond.stmts <> [ GoIfElse cBool rBr.stmts acc.stmts ], nid: rBr.nextId })
        (Just { stmts: rFb.stmts, nid: rFb.nextId })
        (Array.reverse brArr)
      pure { stmts: res.stmts, nextId: res.nid }
    _ -> Nothing

emitZeroAllocMaybeStep
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> String
  -> GoType
  -> TcoExpr
  -> Maybe { stmts :: Array GoExpr, nextId :: Int }
emitZeroAllocMaybeStep translate context@{ codegenStateRef, modNameStr } nextId accVar isJustVar accGoTy expr =
  go context nextId expr
  where
  go ctx nid e = case unwrapTcoExpr e of
    CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] ->
      Just { stmts: [ GoMutate isJustVar (rawGo "false"), rawGo "break" ], nextId: nid }
    Var (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")) ->
      Just { stmts: [ GoMutate isJustVar (rawGo "false"), rawGo "break" ], nextId: nid }
    CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Just") [ Tuple _ nxtExpr ] ->
      let
        rNxt = translate (childContext ctx (if accGoTy == TypeInt64 then Just Int else Nothing)) nid nxtExpr
        nxtVal = coerceGoExpr codegenStateRef modNameStr rNxt.expr rNxt.exprType accGoTy
      in Just
        { stmts: flattenStmts rNxt.stmts <> [ GoMutate accVar nxtVal ]
        , nextId: rNxt.nextId
        }
    Let ident lvl val body ->
      let
        rVal = translate (childContext ctx Nothing) nid val
        vName = localId ident lvl <> "_fmm_" <> show rVal.nextId
        ctx2 = ctx { bound = Map.insert (localId ident lvl) { name: vName, goType: rVal.exprType } ctx.bound }
      in do
        rBody <- go ctx2 (rVal.nextId + 1) body
        pure { stmts: flattenStmts rVal.stmts <> [ GoAssign vName rVal.expr, GoMutate "_" (GoVar vName) ] <> rBody.stmts, nextId: rBody.nextId }
    Branch branches fallback -> do
      let brArr = NEA.toArray branches
      rFb <- go ctx nid fallback
      res <- foldl
        (\mbAcc (Pair cond brExpr) -> do
          acc <- mbAcc
          let rCond = translate (childContext ctx (Just Boolean)) acc.nid cond
              cBool = coerceGoExpr codegenStateRef modNameStr rCond.expr rCond.exprType TypeBool
          rBr <- go ctx rCond.nextId brExpr
          pure { stmts: flattenStmts rCond.stmts <> [ GoIfElse cBool rBr.stmts acc.stmts ], nid: rBr.nextId })
        (Just { stmts: rFb.stmts, nid: rFb.nextId })
        (Array.reverse brArr)
      pure { stmts: res.stmts, nextId: res.nid }
    _ -> Nothing

emitFoldM :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldM immediate translate context@{ metadata, codegenStateRef, modNameStr } nextId _expression fn args = do
  guard (namedPrefix "Data.Foldable" "foldM" fn)
  { monadDict, cbArg, initArg, xsArg } <- case args of
    [ foldDict, mDict, cb, init, xs ] | named "Data.Foldable" "foldableArray" foldDict ->
      Just { monadDict: mDict, cbArg: cb, initArg: init, xsArg: xs }
    _ -> Nothing
  monadKind <-
    if named "Data.Either" "monadEither" monadDict then Just "Either"
    else if named "Data.Maybe" "monadMaybe" monadDict then Just "Maybe"
    else if named "Effect" "monadEffect" monadDict then Just "Effect"
    else Nothing
  -- Only emit immediate Effect when requested; pure Either/Maybe only in non-immediate context.
  guard (if immediate then monadKind == "Effect" else true)
  let
    rInit = translate (childContext context Nothing) nextId initArg
    rXs = translate (childContext context Nothing) rInit.nextId xsArg
    suffix = show rXs.nextId
    srcVar = "foldM_src_" <> suffix
    valVar = "foldM_x_" <> suffix
    accVar = "foldM_acc_" <> suffix
    snapVar = "foldM_cur_" <> suffix
    accGoTy = case rInit.exprType of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeString -> TypeString
      TypeBool -> TypeBool
      _ -> TypeValue
    initExpr = if accGoTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    inElemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType cbArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 1)
        Nothing -> Any
    inElemGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr inElemExprTy
    srcSetup = case rXs.exprType, inElemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcVar rXs.expr, elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ rXs.expr ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ rXs.expr ]), elemGo: TypeString }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ rXs.expr ]), elemGo: TypeFloat64 }
      _, _ ->
        let s = arraySource ("foldM_in_" <> suffix) srcVar rXs.exprType
        in { assign: GoBlock [ GoAssign ("foldM_in_" <> suffix) rXs.expr, s.assignment ], elemGo: s.elementType }
    mbLambda2 = case unwrapTcoExpr cbArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ accP, elemP ] -> Just { accP, elemP, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
  case monadKind of
    "Either" ->
      let
        eitherStructTy = TypeStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ]
        leftVar = "foldM_left_" <> suffix
        isRightVar = "foldM_ok_" <> suffix
        retVal = GoStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ]
          [ GoVar leftVar
          , boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
          , GoVar isRightVar
          ]
        finish preCb stepStmts finalNid =
          let
            bodyStmts =
              [ srcSetup.assign
              , GoAssign accVar initExpr
              , rawGo ("var " <> leftVar <> " gopurs_runtime.Value")
              , GoAssign isRightVar (rawGo "true")
              , GoForRange ("_, " <> valVar <> " := range " <> srcVar) stepStmts
              ]
          in pure
            { stmts: rInit.stmts <> rXs.stmts <> preCb
            , expr: GoCall (GoFuncLit [] bodyStmts retVal eitherStructTy) []
            , exprType: eitherStructTy
            , nextId: finalNid
            }
      in case mbLambda2 of
        Just lam ->
          let
            Tuple aId aLvl = lam.accP
            Tuple xId xLvl = lam.elemP
            stepBound = Map.insert (localId xId xLvl) { name: valVar, goType: srcSetup.elemGo }
              (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
            stepCtx = (childContext context Nothing) { bound = stepBound }
          in case emitZeroAllocEitherStep translate stepCtx (rXs.nextId + 1) accVar leftVar isRightVar accGoTy lam.body of
            Just fast ->
              finish StmtEmpty ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ] <> fast.stmts) fast.nextId
            Nothing ->
              let
                rStep = translate stepCtx (rXs.nextId + 1) lam.body
                stepResVar = "foldM_step_" <> suffix
                updateStmts = case rStep.exprType of
                  TypeStructValue "Data.Either.Either" [ lTy, rTy, _ ] ->
                    [ GoAssign stepResVar rStep.expr
                    , GoIfElse (GoSelector (GoVar stepResVar) "V2")
                        [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepResVar) "V1") rTy accGoTy) ]
                        [ GoMutate leftVar (boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepResVar) "V0") lTy), GoMutate isRightVar (rawGo "false"), rawGo "break" ]
                    ]
                  _ ->
                    let
                      stepBox = boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType
                      rightHash = hashString "Data_Data_Either_Right"
                      rightSym = generated "Data_Either" "Constructor_Data_Either_Right"
                      leftSym = generated "Data_Either" "Constructor_Data_Either_Left"
                      rVal = GoConstructorAccess (GoVar stepResVar) rightSym [ TypeValue, TypeValue ] 0 false
                      lVal = GoConstructorAccess (GoVar stepResVar) leftSym [ TypeValue, TypeValue ] 0 false
                    in
                      [ GoAssign stepResVar stepBox
                      , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> rightHash))
                          [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr rVal TypeValue accGoTy) ]
                          [ GoMutate leftVar lVal, GoMutate isRightVar (rawGo "false"), rawGo "break" ]
                      ]
              in finish StmtEmpty
                ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ] <> flattenStmts rStep.stmts <> updateStmts) rStep.nextId
        Nothing ->
          let
            rCb = translate (childContext context Nothing) (rXs.nextId + 1) cbArg
            cbVar = "foldM_cb_" <> suffix
            stepResVar = "foldM_step_" <> suffix
            rightHash = hashString "Data_Data_Either_Right"
            rightSym = generated "Data_Either" "Constructor_Data_Either_Right"
            leftSym = generated "Data_Either" "Constructor_Data_Either_Left"
            rVal = GoConstructorAccess (GoVar stepResVar) rightSym [ TypeValue, TypeValue ] 0 false
            lVal = GoConstructorAccess (GoVar stepResVar) leftSym [ TypeValue, TypeValue ] 0 false
            callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ GoVar cbVar
              , boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
              , boxGoExpr codegenStateRef modNameStr (GoVar valVar) srcSetup.elemGo
              ]
          in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
            [ GoAssign stepResVar callExpr
            , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> rightHash))
                [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr rVal TypeValue accGoTy) ]
                [ GoMutate leftVar lVal, GoMutate isRightVar (rawGo "false"), rawGo "break" ]
            ] (rCb.nextId + 1)

    "Maybe" ->
      let
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
        isJustVar = "foldM_ok_" <> suffix
        retVal = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
          , GoVar isJustVar
          ]
        finish preCb stepStmts finalNid =
          let
            bodyStmts =
              [ srcSetup.assign
              , GoAssign accVar initExpr
              , GoAssign isJustVar (rawGo "true")
              , GoForRange ("_, " <> valVar <> " := range " <> srcVar) stepStmts
              ]
          in pure
            { stmts: rInit.stmts <> rXs.stmts <> preCb
            , expr: GoCall (GoFuncLit [] bodyStmts retVal maybeStructTy) []
            , exprType: maybeStructTy
            , nextId: finalNid
            }
      in case mbLambda2 of
        Just lam ->
          let
            Tuple aId aLvl = lam.accP
            Tuple xId xLvl = lam.elemP
            stepBound = Map.insert (localId xId xLvl) { name: valVar, goType: srcSetup.elemGo }
              (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
            stepCtx = (childContext context Nothing) { bound = stepBound }
          in case emitZeroAllocMaybeStep translate stepCtx (rXs.nextId + 1) accVar isJustVar accGoTy lam.body of
            Just fast ->
              finish StmtEmpty ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ] <> fast.stmts) fast.nextId
            Nothing ->
              let
                rStep = translate stepCtx (rXs.nextId + 1) lam.body
                stepResVar = "foldM_step_" <> suffix
                updateStmts = case rStep.exprType of
                  TypeStructValue "Data.Maybe.Maybe" [ jTy, _ ] ->
                    [ GoAssign stepResVar rStep.expr
                    , GoIfElse (GoSelector (GoVar stepResVar) "V1")
                        [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepResVar) "V0") jTy accGoTy) ]
                        [ GoMutate isJustVar (rawGo "false"), rawGo "break" ]
                    ]
                  _ ->
                    let
                      stepBox = boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType
                      justHash = hashString "Data_Data_Maybe_Just"
                      justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
                      jVal = GoConstructorAccess (GoVar stepResVar) justSym [ TypeValue ] 0 false
                    in
                      [ GoAssign stepResVar stepBox
                      , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> justHash <> " && " <> stepResVar <> ".UnsafePtr != nil"))
                          [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr jVal TypeValue accGoTy) ]
                          [ GoMutate isJustVar (rawGo "false"), rawGo "break" ]
                      ]
              in finish StmtEmpty
                ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ] <> flattenStmts rStep.stmts <> updateStmts) rStep.nextId
        Nothing ->
          let
            rCb = translate (childContext context Nothing) (rXs.nextId + 1) cbArg
            cbVar = "foldM_cb_" <> suffix
            stepResVar = "foldM_step_" <> suffix
            justHash = hashString "Data_Data_Maybe_Just"
            justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
            jVal = GoConstructorAccess (GoVar stepResVar) justSym [ TypeValue ] 0 false
            callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ GoVar cbVar
              , boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
              , boxGoExpr codegenStateRef modNameStr (GoVar valVar) srcSetup.elemGo
              ]
          in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
            [ GoAssign stepResVar callExpr
            , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> justHash <> " && " <> stepResVar <> ".UnsafePtr != nil"))
                [ GoMutate accVar (coerceGoExpr codegenStateRef modNameStr jVal TypeValue accGoTy) ]
                [ GoMutate isJustVar (rawGo "false"), rawGo "break" ]
            ] (rCb.nextId + 1)

    _ -> -- Effect.monadEffect
      let
        finish extraPre runStmts finalNid =
          if immediate then
            pure
              { stmts: rInit.stmts <> rXs.stmts <> extraPre <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
              , expr: GoVar accVar
              , exprType: accGoTy
              , nextId: finalNid
              }
          else
            let retBox = boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
            in pure
              { stmts: rInit.stmts <> rXs.stmts <> extraPre
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                  [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn retBox ]) TypeValue ]
              , exprType: TypeValue
              , nextId: finalNid
              }
      in case mbLambda2 of
        Just lam ->
          let
            Tuple aId aLvl = lam.accP
            Tuple xId xLvl = lam.elemP
            baseBound = Map.insert (localId xId xLvl) { name: valVar, goType: srcSetup.elemGo }
              (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
          in case extractPureReadEffect baseBound [ aLvl, xLvl ] lam.body of
            Just pr ->
              let
                rRef = translate (childContext context Nothing) (rXs.nextId + 1) pr.refArg
                refStVar = "foldM_refSt_" <> suffix
                refValVar = "foldM_refV_" <> suffix
                pureBound = Map.insert pr.readKey { name: refValVar, goType: TypeValue } baseBound
                pureCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing)) { bound = pureBound }
                rPure = translate pureCtx (rRef.nextId + 1) pr.pureExpr
                nxtExpr = coerceGoExpr codegenStateRef modNameStr rPure.expr rPure.exprType accGoTy
                loopStmt = GoForRange ("_, " <> valVar <> " := range " <> srcVar)
                  ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ]
                    <> flattenStmts rPure.stmts <> [ GoMutate accVar nxtExpr ])
                lockedLoop = GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ GoVar srcVar ]) (GoInt 0))
                  [ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr rRef.expr rRef.exprType ])
                  , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
                  , GoAssign refValVar (GoSelector (GoVar refStVar) "Val")
                  , GoMutate "_" (GoVar refValVar)
                  , loopStmt
                  , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") []
                  ] []
              in finish rRef.stmts [ srcSetup.assign, GoAssign accVar initExpr, lockedLoop ] rPure.nextId
            Nothing ->
              let
                stepCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
                  { bound = baseBound
                  , options = { isTail: false, inEffectBlock: true }
                  }
                rStep = case ImmediateEffectBranches.emit translate stepCtx (rXs.nextId + 1) lam.body of
                  Just r -> r
                  Nothing ->
                    let opaque = not (isEffectNode lam.body)
                        effCtx = if opaque then stepCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else stepCtx
                        r = translate effCtx (rXs.nextId + 1) lam.body
                    in if opaque then r { expr = executeIfOpaque lam.body (boxGoExpr codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue } else r
                stepExec = rStep.expr
                nxtExpr = coerceGoExpr codegenStateRef modNameStr stepExec rStep.exprType accGoTy
                loopStmt = GoForRange ("_, " <> valVar <> " := range " <> srcVar)
                  ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar), GoMutate "_" (GoVar valVar) ]
                    <> flattenStmts rStep.stmts <> [ GoMutate accVar nxtExpr ])
              in finish StmtEmpty [ srcSetup.assign, GoAssign accVar initExpr, loopStmt ] rStep.nextId
        Nothing ->
          let
            rCb = translate (childContext context Nothing) (rXs.nextId + 1) cbArg
            cbVar = "foldM_cb_" <> suffix
            callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
                  [ GoVar cbVar
                  , boxGoExpr codegenStateRef modNameStr (GoVar accVar) accGoTy
                  , boxGoExpr codegenStateRef modNameStr (GoVar valVar) srcSetup.elemGo
                  ]
              , rawGo "gopurs_runtime.Value{}"
              ]
            nxtExpr = coerceGoExpr codegenStateRef modNameStr callExpr TypeValue accGoTy
            loopStmt = GoForRange ("_, " <> valVar <> " := range " <> srcVar) [ GoMutate accVar nxtExpr ]
          in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
            [ srcSetup.assign, GoAssign accVar initExpr, loopStmt ] (rCb.nextId + 1)

-- Direct lowering for `foldlArray (\acc el x -> body[acc x]) seed arr` where
-- `acc :: Int -> Int` only appears in a single non-closure `acc x` application
-- and `x :: Int` appears nowhere else. Captures the immutable array slice once
-- and returns a single data-driven loop closure (1 closure allocation instead
-- of N closures + []func(int64)int64 + N indirect calls per invocation), with
-- hoisted zero-copy fast paths for scalar records and native int arrays.
emitIntFnChainFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIntFnChainFold translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Foldable" "foldlArray" fn)
  case args of
    [ cbArg, seedArg, arrArg ] -> do
      { args: lamParams, body } <- case unwrapTcoExpr cbArg of
        Abs ps b -> Just (collectCurriedAbs ps b)
        _ -> Nothing
      case NEA.toArray lamParams of
        [ Tuple _ accLvl, Tuple elId elLvl, Tuple xId xLvl ] -> do
          sig <- deepExtractFuncType cbArg
          case sig.fArgs, sig.fRet of
            [ Func [ Int ] Int, elExprTy, Int ], Int -> do
              let stats = analyzeAccXUse accLvl xLvl false body
              guard (stats.accAppX == 1 && stats.otherAcc == 0 && stats.otherX == 0)
              let
                rewrittenBody = replaceAccX accLvl xLvl xId body
                isIdSeed = case unwrapTcoExpr seedArg of
                  Abs seedParams seedBody -> case NEA.toArray seedParams, unwrapTcoExpr seedBody of
                    [ Tuple _ l1 ], Local _ l2 -> l1 == l2
                    _, _ -> false
                  _ -> false
                rArr = translate (childContext context Nothing) nextId arrArg
                arrValVar = "intFnChain_arrVal_" <> show rArr.nextId
                arrSrc = arraySource arrValVar ("intFnChain_arrGo_" <> show rArr.nextId) rArr.exprType
                elGoTy = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr elExprTy
                suffix = show rArr.nextId
                rawElVar = "intFnChain_v_" <> suffix
                elVar = "intFnChain_el_" <> suffix
                xVar = "intFnChain_x_" <> suffix
                argVar = "intFnChain_arg_" <> suffix
                seedFnVar = "intFnChain_seedFn_" <> suffix
                stepBound = Map.insert (localId elId elLvl) { name: elVar, goType: elGoTy }
                  (Map.insert (localId xId xLvl) { name: xVar, goType: TypeInt64 } context.bound)
                rSeed = if isIdSeed then { stmts: StmtEmpty, expr: rawGo "nil", exprType: TypeValue, nextId: rArr.nextId + 1 }
                  else translate (childContext context Nothing) (rArr.nextId + 1) seedArg
                rStep = translate ((childContext context (Just Int)) { bound = stepBound, mbExpectedGoType = Just TypeInt64 }) rSeed.nextId rewrittenBody
                elExpr = coerceGoExpr codegenStateRef modNameStr (GoVar rawElVar) arrSrc.elementType elGoTy
                stepRet = coerceGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType TypeInt64
                stepBodyStmts = flattenStmts rStep.stmts <> [ GoMutate xVar stepRet ]
                fallbackLoop = GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                  ([ GoAssign elVar elExpr, GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                isScalarRecField = case _ of
                  TypeInt64 -> true
                  TypeFloat64 -> true
                  TypeBool -> true
                  TypeString -> true
                  _ -> false
                scalarFieldExtract dVar idx = case _ of
                  TypeInt64 -> dVar <> ".V" <> show idx <> ".IntVal"
                  TypeFloat64 -> "math.Float64frombits(uint64(" <> dVar <> ".V" <> show idx <> ".IntVal))"
                  TypeBool -> "(" <> dVar <> ".V" <> show idx <> ".IntVal != 0)"
                  TypeString -> dVar <> ".V" <> show idx <> ".StrVal()"
                  _ -> dVar <> ".V" <> show idx
                needsMathImport fields = Array.any (\(Tuple _ ft) -> ft == TypeFloat64) fields
                typedSliceRec = case elGoTy of
                  TypeRecord fields
                    | rArr.exprType == TypeValue && Array.length fields >= 2 && Array.all (\(Tuple _ ft) -> isScalarRecField ft) fields && not (needsMathImport fields) ->
                        Just (goTypeToStr elGoTy)
                  _ -> Nothing
                typedSliceVar = "intFnChain_typed_" <> suffix
                typedOkVar = "intFnChain_typedOk_" <> suffix
                typedFastPath = case typedSliceRec of
                  Just _ ->
                    [ GoIfElse (GoVar typedOkVar)
                        [ GoForRange ("_, " <> elVar <> " := range " <> typedSliceVar)
                            ([ GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                        ] []
                    ]
                  Nothing -> []
                fastPathStmts =
                  typedFastPath <>
                  if arrSrc.elementType == TypeValue then
                    case elGoTy of
                      TypeInt64 | rArr.exprType == TypeValue ->
                        [ GoIfElse (rawGo (arrValVar <> ".Type == gopurs_runtime.TypeInt32Array && " <> arrValVar <> ".UnsafePtr != nil"))
                            [ GoForRange ("_, _ic_i32 := range *(*[]int32)(" <> arrValVar <> ".UnsafePtr)")
                                ([ GoAssign elVar (rawGo "int64(_ic_i32)"), GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                            ] []
                        , GoIfElse (rawGo (arrValVar <> ".Type == gopurs_runtime.TypeIntArray && " <> arrValVar <> ".UnsafePtr != nil"))
                            [ GoForRange ("_, " <> elVar <> " := range *(*[]int64)(" <> arrValVar <> ".UnsafePtr)")
                                ([ GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                            ] []
                        ]
                      TypeRecord fields | Array.length fields >= 1 && Array.length fields <= 5 ->
                        let
                          keys = map (\(Tuple k _) -> k) fields
                          size = Array.length fields
                          count = show size
                          uniqueKeys = Array.length (Array.nub keys) == size
                        in
                          if uniqueKeys && Array.all (\(Tuple _ ft) -> isScalarRecField ft) fields && not (needsMathImport fields) then
                            let
                              recTypeStr = goTypeToStr elGoTy
                              keyChecks = String.joinWith " && " (Array.mapWithIndex
                                (\idx key -> "_ic_keys0.K" <> show idx <> " == " <> show key) keys)
                              fieldInits = String.joinWith ", " (Array.mapWithIndex
                                (\idx (Tuple _ ft) -> scalarFieldExtract "_ic_d" idx ft) fields)
                              pairFastPath = case fields of
                                [ Tuple _ TypeInt64, Tuple _ TypeInt64 ] ->
                                  [ GoIfElse (rawGo ("len(" <> arrSrc.target <> ") > 0 && " <> arrSrc.target <> "[0].Type == gopurs_runtime.TypeRecord2Int32 && " <> arrSrc.target <> "[0].UnsafePtr != nil"))
                                      [ GoAssign "_ic_keys0" (rawGo ("(*gopurs_runtime.RecordKeys2)(" <> arrSrc.target <> "[0].UnsafePtr)"))
                                      , GoIfElse (rawGo ("_ic_keys0 != nil && " <> keyChecks))
                                          [ GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                                              ([ GoIfElse (rawGo (rawElVar <> ".Type == gopurs_runtime.TypeRecord2Int32 && (*gopurs_runtime.RecordKeys2)(" <> rawElVar <> ".UnsafePtr) == _ic_keys0"))
                                                   ([ GoAssign "_ic_u" (rawGo ("uint64(" <> rawElVar <> ".IntVal)"))
                                                    , GoAssign elVar (rawGo (recTypeStr <> "{int64(int32(_ic_u)), int64(int32(_ic_u >> 32))}"))
                                                    , GoMutate "_" (GoVar elVar)
                                                    ] <> stepBodyStmts <> [ rawGo "continue" ])
                                                   []
                                               , GoAssign elVar elExpr
                                               , GoMutate "_" (GoVar elVar)
                                               ] <> stepBodyStmts)
                                          , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                                          ] []
                                      ] []
                                  ]
                                _ -> []
                              rec2LayoutGuard varName = if size == 2 then " && " <> varName <> ".IntVal == 0" else ""
                              recFastPath =
                                [ GoIfElse (rawGo ("len(" <> arrSrc.target <> ") > 0 && " <> arrSrc.target <> "[0].Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard (arrSrc.target <> "[0]") <> " && " <> arrSrc.target <> "[0].UnsafePtr != nil"))
                                    [ GoAssign "_ic_keys0" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(" <> arrSrc.target <> "[0].UnsafePtr).RecordKeys" <> count))
                                    , GoIfElse (rawGo ("_ic_keys0 != nil && " <> keyChecks))
                                        [ GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                                            ([ GoIfElse (rawGo (rawElVar <> ".Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard rawElVar <> " && " <> rawElVar <> ".UnsafePtr != nil"))
                                                 [ GoAssign "_ic_d" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(" <> rawElVar <> ".UnsafePtr)"))
                                                 , GoIfElse (rawGo ("_ic_d.RecordKeys" <> count <> " == _ic_keys0"))
                                                     ([ GoAssign elVar (rawGo (recTypeStr <> "{" <> fieldInits <> "}"))
                                                      , GoMutate "_" (GoVar elVar)
                                                      ] <> stepBodyStmts <> [ rawGo "continue" ])
                                                     []
                                                 ] []
                                             , GoAssign elVar elExpr
                                             , GoMutate "_" (GoVar elVar)
                                             ] <> stepBodyStmts)
                                        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                                        ] []
                                    ] []
                                ]
                            in pairFastPath <> recFastPath
                          else []
                      _ -> []
                  else []
                initXStmt =
                  if isIdSeed then
                    GoAssign xVar (GoSelector (GoVar argVar) "IntVal")
                  else
                    GoAssign xVar (GoCall (GoVar seedFnVar) [ GoSelector (GoVar argVar) "IntVal" ])
                closureBody =
                  [ initXStmt ]
                    <> fastPathStmts
                    <> [ fallbackLoop
                       , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                       ]
                seedStmts =
                  if isIdSeed then StmtEmpty
                  else StmtLeaf (GoAssign seedFnVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ExtractIntFn") [ boxGoExpr codegenStateRef modNameStr rSeed.expr rSeed.exprType ]))
                arrInitStmts = case typedSliceRec of
                  Just recTypeStr ->
                    StmtLeaf (rawGo (typedSliceVar <> ", " <> typedOkVar <> " := gopurs_runtime.TryUnboxTypedSlice[" <> recTypeStr <> "](" <> arrValVar <> ")"))
                      <> StmtLeaf (rawGo ("var " <> arrSrc.target <> " []gopurs_runtime.Value"))
                      <> StmtLeaf (GoIfElse (GoPrefixOp "!" (GoVar typedOkVar)) [ GoMutate arrSrc.target (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValVar ]) ] [])
                      <> StmtLeaf (GoMutate "_" (GoVar arrSrc.target))
                  Nothing -> StmtLeaf arrSrc.assignment
                setupStmts =
                  rArr.stmts
                    <> rSeed.stmts
                    <> StmtLeaf (GoAssign arrValVar rArr.expr)
                    <> arrInitStmts
                    <> seedStmts
              pure
                { stmts: setupStmts
                , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                    [ GoFuncBlock [ Tuple argVar TypeValue ] closureBody TypeValue ]
                , exprType: TypeValue
                , nextId: rStep.nextId
                }
            _, _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  where
  deepExtractFuncType (TcoExpr _ (Typed ty inner)) =
    case extractExprFuncType ty of
      Just sig -> Just sig
      Nothing -> deepExtractFuncType inner
  deepExtractFuncType _ = Nothing

  analyzeAccXUse accLvl xLvl inClos expr@(TcoExpr _ syn) =
    let
      z = { accAppX: 0, otherAcc: 0, otherX: 0 }
      m a b = { accAppX: a.accAppX + b.accAppX, otherAcc: a.otherAcc + b.otherAcc, otherX: a.otherX + b.otherX }
    in case unwrapTcoExpr expr of
      App fnE argEs ->
        let
          isDirectAccX = case unwrapTcoExpr fnE, NEA.toArray argEs of
            Local _ l1, [ a1 ] | l1 == accLvl -> case unwrapTcoExpr a1 of
              Local _ l2 -> l2 == xLvl
              _ -> false
            _, _ -> false
        in if isDirectAccX && not inClos then
          { accAppX: 1, otherAcc: 0, otherX: 0 }
        else
          foldl (\acc c -> m acc (analyzeAccXUse accLvl xLvl inClos c)) (analyzeAccXUse accLvl xLvl inClos fnE) argEs
      Local _ l | l == accLvl -> { accAppX: 0, otherAcc: 1, otherX: 0 }
      Local _ l | l == xLvl -> { accAppX: 0, otherAcc: 0, otherX: 1 }
      Abs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      UncurriedAbs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      UncurriedEffectAbs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      LetRec l _ _ | l == accLvl || l == xLvl -> z
      LetRec _ bs inner ->
        foldl (\acc (Tuple _ v) -> m acc (analyzeAccXUse accLvl xLvl true v)) (analyzeAccXUse accLvl xLvl inClos inner) bs
      _ -> foldl (\acc c -> m acc (analyzeAccXUse accLvl xLvl inClos c)) z syn

  replaceAccX accLvl xLvl xId = go
    where
    go expr@(TcoExpr ann syn) = case unwrapTcoExpr expr of
      App fnE argEs ->
        let
          isDirectAccX = case unwrapTcoExpr fnE, NEA.toArray argEs of
            Local _ l1, [ a1 ] | l1 == accLvl -> case unwrapTcoExpr a1 of
              Local _ l2 -> l2 == xLvl
              _ -> false
            _, _ -> false
        in if isDirectAccX then TcoExpr ann (Typed Int (TcoExpr ann (Local xId xLvl)))
        else TcoExpr ann (map go syn)
      _ -> TcoExpr ann (map go syn)

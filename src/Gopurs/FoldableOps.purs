module Gopurs.FoldableOps
  ( emit
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.AdtExprs as AdtExprs
import Gopurs.ArrayIntrinsics.Source (arraySource)
import Gopurs.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.CallArguments (applyBoxed)
import Gopurs.ExprAnalysis (executeIfOpaque, extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, Literal(..), ModuleName(..), Prop(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Level)

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args =
  case emitTraverseEffect translate context nextId expression fn args of
    Just r -> Just r
    Nothing -> case emitFoldableFind translate context nextId expression fn args of
      Just r -> Just r
      Nothing -> case emitFoldMapString translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitRefModify translate context nextId fn args of
          Just r -> Just r
          Nothing -> emitTryPure translate context nextId fn args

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
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxStringArray") [ resXs.expr ]), elemGo: TypeString }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxFloatArray") [ resXs.expr ]), elemGo: TypeFloat64 }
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
            -- Execute the effect body inside the loop!
            bodyRes = case emitRefModifyBody translate loopCtx (resXs.nextId + 1) grouped.body of
              Just imm -> imm
              Nothing -> case unwrapTcoExpr grouped.body of
                EffectDefer inner -> translate loopCtx (resXs.nextId + 1) inner
                _ ->
                  let r = translate loopCtx (resXs.nextId + 1) grouped.body
                  in case r.exprType of
                    TypeValue -> r { expr = executeIfOpaque grouped.body r.expr }
                    _ -> r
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
    makeLoop sliceExpr iterElemGoTy nextNid =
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
    Tuple bodyStmts finalNextId = case resXs.exprType, elemGoTy of
      TypeNativeArray inner, _ ->
        let loop = makeLoop inName inner (resXs.nextId + 1)
        in Tuple [ GoAssign inName resXs.expr, loop.stmt, GoReturn nothingExpr ] loop.nextId
      TypeValue, TypeInt64 ->
        -- Fast path for BOTH TypeInt32Array (zero copy, zero alloc!) and TypeIntArray!
        let
          s32 = "findArr_s32_" <> suffix
          s64 = "findArr_s64_" <> suffix
          sVal = "findArr_sv_" <> suffix
          loop32 = makeLoop s32 TypeInt64 (resXs.nextId + 1)
          loop64 = makeLoop s64 TypeInt64 loop32.nextId
          loopVal = makeLoop sVal TypeValue loop64.nextId
          -- For TypeInt32Array, cast int32 -> int64 in register without allocating a slice!
          varName = "findArr_e32_" <> suffix
          bound32 = Map.insert paramKey { name: varName, goType: TypeInt64 } context.bound
          cond32 = translate (childContext (context { bound = bound32 }) (Just Boolean)) loopVal.nextId predBody
          cond32Bool = coerceGoExpr codegenStateRef modNameStr cond32.expr cond32.exprType TypeBool
          stmt32 = GoForRange ("_, " <> valName <> " := range " <> s32)
            ([ GoAssign varName (GoCall (GoVar "int64") [ GoVar valName ]) ] <> flattenStmts cond32.stmts <>
              [ GoIfElse cond32Bool
                  [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar varName ], rawGo "true" ]) ] []
              ])
        in Tuple
          [ GoAssign inName resXs.expr
          , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeInt32Array"))
              [ GoAssign s32 (rawGo ("*(*[]int32)(" <> inName <> ".UnsafePtr)"))
              , stmt32
              , GoReturn nothingExpr
              ] []
          , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeIntArray"))
              [ GoAssign s64 (rawGo ("*(*[]int64)(" <> inName <> ".UnsafePtr)"))
              , loop64.stmt
              , GoReturn nothingExpr
              ] []
          , GoAssign sVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar inName ])
          , loopVal.stmt
          , GoReturn nothingExpr
          ] cond32.nextId
      _, _ ->
        let s = arraySource inName ("findArr_src_" <> suffix) resXs.exprType
            loop = makeLoop s.target s.elementType (resXs.nextId + 1)
        in Tuple [ GoAssign inName resXs.expr, s.assignment, loop.stmt, GoReturn nothingExpr ] loop.nextId
  pure
    { stmts: resXs.stmts
    , expr: GoCall (GoFuncBlock [] bodyStmts maybeStructTy) []
    , exprType: maybeStructTy
    , nextId: finalNextId
    }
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
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "UnboxStringArray") [ resXs.expr ]), elemGo: TypeString }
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

emitRefModify :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModify = emitRefModifyImpl false

emitRefModifyImpl :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModifyImpl immediate translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Effect.Ref" "modifyImpl" fn && Array.length args == 2)
  cbArg <- Array.index args 0
  refArg <- Array.index args 1
  Tuple paramKey innerBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let unwrapped = unwrapLets innerBody
  Tuple stateExpr valueExpr <- case unwrapTcoExpr unwrapped.body of
    Lit (LitRecord props) | Array.length props == 2 -> do
      sProp <- Array.find (\(Prop k _) -> k == "state") props
      vProp <- Array.find (\(Prop k _) -> k == "value") props
      case sProp, vProp of
        Prop _ se, Prop _ ve -> Just (Tuple se ve)
    _ -> Nothing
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
    resVal = translate (childContext (context { bound = letAcc.bound }) Nothing) resState.nextId valueExpr
    stateBox = boxGoExpr codegenStateRef modNameStr resState.expr resState.exprType
    stVar = "refMod_st_" <> suffix
    valVar = "refMod_val_" <> suffix
    runStmts =
      [ GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ GoVar refVar ])
      , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Lock") []
      , GoAssign curVar (GoSelector (GoVar stVar) "Val")
      ]
      <> letAcc.stmts
      <> flattenStmts resState.stmts
      <> flattenStmts resVal.stmts
      <> [ GoMutate (stVar <> ".Val") stateBox
         , GoAssign valVar resVal.expr
         , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Unlock") []
         ]
  if immediate then
    pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox) <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
      , expr: GoVar valVar
      , exprType: resVal.exprType
      , nextId: resVal.nextId
      }
  else
    let valBox = boxGoExpr codegenStateRef modNameStr (GoVar valVar) resVal.exprType
    in pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox)
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
          [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn valBox ]) TypeValue ]
      , exprType: TypeValue
      , nextId: resVal.nextId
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
    PrimOp (Op2 _ l r) -> isPureTotalValue bound localLevels l && isPureTotalValue bound localLevels r
    PrimOp (Op1 _ v) -> isPureTotalValue bound localLevels v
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

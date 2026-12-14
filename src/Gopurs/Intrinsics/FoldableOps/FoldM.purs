module Gopurs.Intrinsics.FoldableOps.FoldM
  ( emitFoldM
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, extractFuncType, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Intrinsics.FoldableOps.Common (extractPureReadEffect, named, namedPrefix)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level, Pair(..))

type FoldMSetup =
  { cbArg :: TcoExpr
  , rInit :: ExprResult
  , rXs :: ExprResult
  , suffix :: String
  , srcVar :: String
  , valVar :: String
  , accVar :: String
  , snapVar :: String
  , accGoTy :: GoType
  , initExpr :: GoExpr
  , srcSetup :: { assign :: GoExpr, elemGo :: GoType }
  , mbLambda2 :: Maybe { accP :: Tuple (Maybe Ident) Level, elemP :: Tuple (Maybe Ident) Level, body :: TcoExpr }
  }

-- Emit zero-alloc Either/Maybe fold step statements when every terminal leaf
-- of `cbBody` is a direct Left/Right (or Nothing/Just) constructor.
emitZeroAllocEitherStep
  :: TranslateExpr -> ExprContext -> Int -> String -> String -> String -> GoType -> TcoExpr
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
  :: TranslateExpr -> ExprContext -> Int -> String -> String -> GoType -> TcoExpr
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
      TypeUint32 -> TypeUint32
      t@(TypeStructPointer _) -> t
      t@(TypeRecord _) -> t
      t@(TypeNamed _) -> t
      t@(TypeNativeArray _) -> t
      t@(TypeStructValue _ _) -> t
      _ -> TypeValue
    initExpr = if accGoTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    inElemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType cbArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 1)
        Nothing -> Any
    inElemGoTy = goTypeOf metadata modNameStr inElemExprTy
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
    setup = { cbArg, rInit, rXs, suffix, srcVar, valVar, accVar, snapVar, accGoTy, initExpr, srcSetup, mbLambda2 }
  case monadKind of
    "Either" -> Just (emitFoldMEither translate context setup)
    "Maybe" -> Just (emitFoldMMaybe translate context setup)
    _ -> Just (emitFoldMEffect immediate translate context setup)

emitFoldMEither :: TranslateExpr -> ExprContext -> FoldMSetup -> ExprResult
emitFoldMEither translate context@{ codegenStateRef, modNameStr } s =
  let
    eitherStructTy = TypeStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ]
    leftVar = "foldM_left_" <> s.suffix
    isRightVar = "foldM_ok_" <> s.suffix
    retVal = GoStructValue "Data.Either.Either" [ TypeValue, TypeValue, TypeBool ]
      [ GoVar leftVar
      , boxGoExpr codegenStateRef modNameStr (GoVar s.accVar) s.accGoTy
      , GoVar isRightVar
      ]
    finish preCb stepStmts finalNid =
      let
        bodyStmts =
          [ s.srcSetup.assign
          , GoAssign s.accVar s.initExpr
          , rawGo ("var " <> leftVar <> " gopurs_runtime.Value")
          , GoAssign isRightVar (rawGo "true")
          , GoForRange ("_, " <> s.valVar <> " := range " <> s.srcVar) stepStmts
          ]
      in
        { stmts: s.rInit.stmts <> s.rXs.stmts <> preCb
        , expr: GoCall (GoFuncLit [] bodyStmts retVal eitherStructTy) []
        , exprType: eitherStructTy
        , nextId: finalNid
        }
  in case s.mbLambda2 of
    Just lam ->
      let
        Tuple aId aLvl = lam.accP
        Tuple xId xLvl = lam.elemP
        stepBound = Map.insert (localId xId xLvl) { name: s.valVar, goType: s.srcSetup.elemGo }
          (Map.insert (localId aId aLvl) { name: s.snapVar, goType: s.accGoTy } context.bound)
        stepCtx = (childContext context Nothing) { bound = stepBound }
      in case emitZeroAllocEitherStep translate stepCtx (s.rXs.nextId + 1) s.accVar leftVar isRightVar s.accGoTy lam.body of
        Just fast ->
          finish StmtEmpty ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ] <> fast.stmts) fast.nextId
        Nothing ->
          let
            rStep = translate stepCtx (s.rXs.nextId + 1) lam.body
            stepResVar = "foldM_step_" <> s.suffix
            updateStmts = case rStep.exprType of
              TypeStructValue "Data.Either.Either" [ lTy, rTy, _ ] ->
                [ GoAssign stepResVar rStep.expr
                , GoIfElse (GoSelector (GoVar stepResVar) "V2")
                    [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepResVar) "V1") rTy s.accGoTy) ]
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
                      [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr rVal TypeValue s.accGoTy) ]
                      [ GoMutate leftVar lVal, GoMutate isRightVar (rawGo "false"), rawGo "break" ]
                  ]
          in finish StmtEmpty
            ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ] <> flattenStmts rStep.stmts <> updateStmts) rStep.nextId
    Nothing ->
      let
        rCb = translate (childContext context Nothing) (s.rXs.nextId + 1) s.cbArg
        cbVar = "foldM_cb_" <> s.suffix
        stepResVar = "foldM_step_" <> s.suffix
        rightHash = hashString "Data_Data_Either_Right"
        rightSym = generated "Data_Either" "Constructor_Data_Either_Right"
        leftSym = generated "Data_Either" "Constructor_Data_Either_Left"
        rVal = GoConstructorAccess (GoVar stepResVar) rightSym [ TypeValue, TypeValue ] 0 false
        lVal = GoConstructorAccess (GoVar stepResVar) leftSym [ TypeValue, TypeValue ] 0 false
        callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
          [ GoVar cbVar
          , boxGoExpr codegenStateRef modNameStr (GoVar s.accVar) s.accGoTy
          , boxGoExpr codegenStateRef modNameStr (GoVar s.valVar) s.srcSetup.elemGo
          ]
      in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
        [ GoAssign stepResVar callExpr
        , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> rightHash))
            [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr rVal TypeValue s.accGoTy) ]
            [ GoMutate leftVar lVal, GoMutate isRightVar (rawGo "false"), rawGo "break" ]
        ] (rCb.nextId + 1)

emitFoldMMaybe :: TranslateExpr -> ExprContext -> FoldMSetup -> ExprResult
emitFoldMMaybe translate context@{ codegenStateRef, modNameStr } s =
  let
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ s.accGoTy, TypeBool ]
    isJustVar = "foldM_ok_" <> s.suffix
    retVal = GoStructValue "Data.Maybe.Maybe" [ s.accGoTy, TypeBool ]
      [ GoVar s.accVar
      , GoVar isJustVar
      ]
    finish preCb stepStmts finalNid =
      let
        bodyStmts =
          [ s.srcSetup.assign
          , GoAssign s.accVar s.initExpr
          , GoAssign isJustVar (rawGo "true")
          , GoForRange ("_, " <> s.valVar <> " := range " <> s.srcVar) stepStmts
          ]
      in
        { stmts: s.rInit.stmts <> s.rXs.stmts <> preCb
        , expr: GoCall (GoFuncLit [] bodyStmts retVal maybeStructTy) []
        , exprType: maybeStructTy
        , nextId: finalNid
        }
  in case s.mbLambda2 of
    Just lam ->
      let
        Tuple aId aLvl = lam.accP
        Tuple xId xLvl = lam.elemP
        stepBound = Map.insert (localId xId xLvl) { name: s.valVar, goType: s.srcSetup.elemGo }
          (Map.insert (localId aId aLvl) { name: s.snapVar, goType: s.accGoTy } context.bound)
        stepCtx = (childContext context Nothing) { bound = stepBound }
      in case emitZeroAllocMaybeStep translate stepCtx (s.rXs.nextId + 1) s.accVar isJustVar s.accGoTy lam.body of
        Just fast ->
          finish StmtEmpty ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ] <> fast.stmts) fast.nextId
        Nothing ->
          let
            rStep = translate stepCtx (s.rXs.nextId + 1) lam.body
            stepResVar = "foldM_step_" <> s.suffix
            updateStmts = case rStep.exprType of
              TypeStructValue "Data.Maybe.Maybe" [ jTy, _ ] ->
                [ GoAssign stepResVar rStep.expr
                , GoIfElse (GoSelector (GoVar stepResVar) "V1")
                    [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepResVar) "V0") jTy s.accGoTy) ]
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
                      [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr jVal TypeValue s.accGoTy) ]
                      [ GoMutate isJustVar (rawGo "false"), rawGo "break" ]
                  ]
          in finish StmtEmpty
            ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ] <> flattenStmts rStep.stmts <> updateStmts) rStep.nextId
    Nothing ->
      let
        rCb = translate (childContext context Nothing) (s.rXs.nextId + 1) s.cbArg
        cbVar = "foldM_cb_" <> s.suffix
        stepResVar = "foldM_step_" <> s.suffix
        justHash = hashString "Data_Data_Maybe_Just"
        justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
        jVal = GoConstructorAccess (GoVar stepResVar) justSym [ TypeValue ] 0 false
        callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
          [ GoVar cbVar
          , boxGoExpr codegenStateRef modNameStr (GoVar s.accVar) s.accGoTy
          , boxGoExpr codegenStateRef modNameStr (GoVar s.valVar) s.srcSetup.elemGo
          ]
      in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
        [ GoAssign stepResVar callExpr
        , GoIfElse (rawGo (stepResVar <> ".Type == 9 && " <> stepResVar <> ".IntVal == " <> justHash <> " && " <> stepResVar <> ".UnsafePtr != nil"))
            [ GoMutate s.accVar (coerceGoExpr codegenStateRef modNameStr jVal TypeValue s.accGoTy) ]
            [ GoMutate isJustVar (rawGo "false"), rawGo "break" ]
        ] (rCb.nextId + 1)

emitFoldMEffect :: Boolean -> TranslateExpr -> ExprContext -> FoldMSetup -> ExprResult
emitFoldMEffect immediate translate context@{ codegenStateRef, modNameStr } s =
  let
    finish extraPre runStmts finalNid =
      if immediate then
        { stmts: s.rInit.stmts <> s.rXs.stmts <> extraPre <> foldl (\a stmt -> a <> StmtLeaf stmt) StmtEmpty runStmts
        , expr: GoVar s.accVar
        , exprType: s.accGoTy
        , nextId: finalNid
        }
      else
        let retBox = boxGoExpr codegenStateRef modNameStr (GoVar s.accVar) s.accGoTy
        in
          { stmts: s.rInit.stmts <> s.rXs.stmts <> extraPre
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
              [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn retBox ]) TypeValue ]
          , exprType: TypeValue
          , nextId: finalNid
          }
  in case s.mbLambda2 of
    Just lam ->
      let
        Tuple aId aLvl = lam.accP
        Tuple xId xLvl = lam.elemP
        baseBound = Map.insert (localId xId xLvl) { name: s.valVar, goType: s.srcSetup.elemGo }
          (Map.insert (localId aId aLvl) { name: s.snapVar, goType: s.accGoTy } context.bound)
      in case extractPureReadEffect baseBound [ aLvl, xLvl ] lam.body of
        Just pr ->
          let
            rRef = translate (childContext context Nothing) (s.rXs.nextId + 1) pr.refArg
            refStVar = "foldM_refSt_" <> s.suffix
            refValVar = "foldM_refV_" <> s.suffix
            pureBound = Map.insert pr.readKey { name: refValVar, goType: TypeValue } baseBound
            pureCtx = (childContext context (if s.accGoTy == TypeInt64 then Just Int else Nothing)) { bound = pureBound }
            rPure = translate pureCtx (rRef.nextId + 1) pr.pureExpr
            nxtExpr = coerceGoExpr codegenStateRef modNameStr rPure.expr rPure.exprType s.accGoTy
            loopStmt = GoForRange ("_, " <> s.valVar <> " := range " <> s.srcVar)
              ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ]
                <> flattenStmts rPure.stmts <> [ GoMutate s.accVar nxtExpr ])
            lockedLoop = GoIfElse (GoBinOp ">" (GoCall (GoVar "len") [ GoVar s.srcVar ]) (GoInt 0))
              [ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr rRef.expr rRef.exprType ])
              , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
              , GoAssign refValVar (GoSelector (GoVar refStVar) "Val")
              , GoMutate "_" (GoVar refValVar)
              , loopStmt
              , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") []
              ] []
          in finish rRef.stmts [ s.srcSetup.assign, GoAssign s.accVar s.initExpr, lockedLoop ] rPure.nextId
        Nothing ->
          let
            stepCtx = (childContext context (if s.accGoTy == TypeInt64 then Just Int else Nothing))
              { bound = baseBound
              , options = { isTail: false, inEffectBlock: true }
              }
            rStep = case ImmediateEffectBranches.emit translate stepCtx (s.rXs.nextId + 1) lam.body of
              Just r -> r
              Nothing ->
                let opaque = not (isEffectNode lam.body)
                    effCtx = if opaque then stepCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else stepCtx
                    r = translate effCtx (s.rXs.nextId + 1) lam.body
                in if opaque then r { expr = executeIfOpaque lam.body (boxGoExpr codegenStateRef modNameStr r.expr r.exprType), exprType = TypeValue } else r
            stepExec = rStep.expr
            nxtExpr = coerceGoExpr codegenStateRef modNameStr stepExec rStep.exprType s.accGoTy
            loopStmt = GoForRange ("_, " <> s.valVar <> " := range " <> s.srcVar)
              ([ GoAssign s.snapVar (GoVar s.accVar), GoMutate "_" (GoVar s.snapVar), GoMutate "_" (GoVar s.valVar) ]
                <> flattenStmts rStep.stmts <> [ GoMutate s.accVar nxtExpr ])
          in finish StmtEmpty [ s.srcSetup.assign, GoAssign s.accVar s.initExpr, loopStmt ] rStep.nextId
    Nothing ->
      let
        rCb = translate (childContext context Nothing) (s.rXs.nextId + 1) s.cbArg
        cbVar = "foldM_cb_" <> s.suffix
        callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
              [ GoVar cbVar
              , boxGoExpr codegenStateRef modNameStr (GoVar s.accVar) s.accGoTy
              , boxGoExpr codegenStateRef modNameStr (GoVar s.valVar) s.srcSetup.elemGo
              ]
          , rawGo "gopurs_runtime.Value{}"
          ]
        nxtExpr = coerceGoExpr codegenStateRef modNameStr callExpr TypeValue s.accGoTy
        loopStmt = GoForRange ("_, " <> s.valVar <> " := range " <> s.srcVar) [ GoMutate s.accVar nxtExpr ]
      in finish (rCb.stmts <> StmtLeaf (GoAssign cbVar (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType)))
        [ s.srcSetup.assign, GoAssign s.accVar s.initExpr, loopStmt ] (rCb.nextId + 1)

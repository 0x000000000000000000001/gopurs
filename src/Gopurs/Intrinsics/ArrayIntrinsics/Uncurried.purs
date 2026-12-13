module Gopurs.Intrinsics.ArrayIntrinsics.Uncurried
  ( emitBindDefault
  , emitCurriedFoldr
  , emitInlineBindLambda
  , emitInlineFoldrLambda
  , emitUncurriedDefault
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (borrowedArraySource, borrowedArraySourceWith)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Level(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Common (ArrayIntrinsic(..), isNullaryPointerAdtSeed, isWholePointerAdt, loopNames, recordUnboxerFor, scalarArrayElement, scalarGoTypeOf, typedRecordArrayElement, typedRecordGoTypeOf, unwrapTcoExprExpr)

type LoopVarNames =
  { arrValName :: String
  , arrGoName :: String
  , resGoName :: String
  , iName :: String
  , vName :: String
  }

type UncurriedSetup =
  { names :: LoopVarNames
  , callbackArity :: Int
  , mbFnArityInfo :: Maybe FunctionInfo
  , requestedElement :: Maybe GoType
  , workerAccHint :: Maybe GoType
  , accArgs :: Arguments
  , capturedType :: GoType
  , capturedCallback :: Array GoExpr
  , callCallback :: Array GoExpr -> Array GoType -> { expr :: GoExpr, exprType :: GoType }
  }

-- Inline `Control.Bind.arrayBind arr (\x -> body)` natively without boxing
-- the input array, allocating a closure, or boxing intermediate inner arrays.
emitInlineBindLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineBindLambda translate context@{ codegenStateRef, modNameStr } nextId args = do
  { arrArg, cbArg } <- case args of
    [ arr, cb ] -> Just { arrArg: arr, cbArg: cb }
    _ -> Nothing
  { elemParam, cbBody } <- case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ e ] -> Just { elemParam: e, cbBody: grouped.body }
        _ -> Nothing
    UncurriedAbs [ e ] body -> Just { elemParam: e, cbBody: body }
    _ -> Nothing
  let
    cbSig = extractFuncType cbArg
    elemExprTy = cbSig >>= \s -> Array.index s.fArgs 0
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing -> elemExprTy >>= scalarGoTypeOf context
    rArrRaw = translate (childContext context Nothing) nextId arrArg
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    effectiveRequestedElement = case requestedElement of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue -> case typedRecordArrayElement context arrArg of
        Just t -> Just t
        Nothing -> elemExprTy >>= typedRecordGoTypeOf context
      Nothing -> Nothing
    suffix = show rArr.nextId
    arrValName = "arr_val_ab_" <> suffix
    arrGoName = "arr_go_ab_" <> suffix
    resGoName = "res_go_ab_" <> suffix
    vName = "v_ab_" <> suffix
    elemVar = "elem_ab_" <> suffix
    innerValName = "inner_val_ab_" <> suffix
    innerGoName = "inner_go_ab_" <> suffix
    source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType effectiveRequestedElement
    needsElemCoerce = elemType /= inputType
    elemBindName = if needsElemCoerce then elemVar else vName
    Tuple elemIdent elemLvl = elemParam
    bodyBound = Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound
    retExprTy = map _.fRet cbSig
    rBody = translate (childContext (context { bound = bodyBound }) retExprTy) (rArr.nextId + 1) cbBody
    requestedOutElem = retExprTy >>= case _ of
      Array el -> scalarGoTypeOf context el
      _ -> Nothing
    innerSource = borrowedArraySource requestedOutElem innerValName innerGoName rBody.exprType
    outElemTy = innerSource.elementType
    outType = TypeNativeArray outElemTy
    elemBindStmts = if needsElemCoerce then
      [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
      , GoMutate "_" (GoVar elemVar)
      ]
    else
      [ GoMutate "_" (GoVar vName) ]
    innerAppendStmts = case rBody.exprType of
      TypeNativeArray innerElemTy ->
        case fuseAppendOnlyIIFE resGoName innerElemTy rBody.expr of
          Just fusedStmts -> fusedStmts
          Nothing ->
            [ GoAssign innerValName rBody.expr
            , GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, rawGo (innerValName <> "...") ])
            ]
      _ ->
        [ GoAssign innerValName rBody.expr
        , GoMutate "_" (GoVar innerValName)
        , innerSource.assignment
        , GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, rawGo (innerSource.target <> "...") ])
        ]
    loopStmts = elemBindStmts <> flattenStmts rBody.stmts <> innerAppendStmts
    iifeBodyStmts =
      [ GoAssign arrValName rArr.expr
      , GoMutate "_" (GoVar arrValName)
      , source.assignment
      , GoAssign resGoName (rawGo ("[]" <> goTypeToStr outElemTy <> "{}"))
      , GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
      ]
    bindExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) outType) []
  pure
    { stmts: rArr.stmts
    , expr: bindExpr
    , exprType: outType
    , nextId: rBody.nextId
    }

-- Fuse `res = append(res, func() []T { in := ...; src := ...; out := make([]T, 0, len); for ... { out = append(out, e) }; return out }()...)`
-- directly into `in := ...; src := ...; for ... { res = append(res, e) }` with zero intermediate slice allocations.
-- Fails closed if `out` is referenced anywhere other than direct `out = append(out, elem)` statements.
fuseAppendOnlyIIFE :: String -> GoType -> GoExpr -> Maybe (Array GoExpr)
fuseAppendOnlyIIFE resVar elemTy = case _ of
  GoCall (GoFuncLit [] [ initIn@(GoAssign inVar _), initSrc@(GoAssign srcVar _), GoAssign outVar (GoCall (GoVar "make") [ _, GoInt 0, _ ]), GoForRange hdr loopBody ] (GoVar retVar) (TypeNativeArray ty)) []
    | outVar == retVar
    , ty == elemTy
    , outVar /= resVar
    , outVar /= inVar
    , outVar /= srcVar
    , not (mentionsVar outVar initIn)
    , not (mentionsVar outVar initSrc)
    , not (String.contains (Pattern outVar) hdr) -> do
        rewritten <- rewriteStmts outVar resVar loopBody
        Just [ initIn, initSrc, GoForRange hdr rewritten ]
  _ -> Nothing
  where
  mentionsVar :: String -> GoExpr -> Boolean
  mentionsVar target = go
    where
    many xs = Array.any go xs
    go = case _ of
      GoVar v -> v == target
      GoRaw r -> String.contains (Pattern target) r.text
      GoCall fn args -> go fn || many args
      GoTypeApply fn _ -> go fn
      GoSelector o _ -> go o
      GoBlock ss -> many ss
      GoReturn e -> go e
      GoAssign v e -> v == target || go e
      GoMutate l r -> String.contains (Pattern target) l || go r
      GoIfElse c y n -> go c || many y || many n
      GoFor _ ss -> many ss
      GoForRange h ss -> String.contains (Pattern target) h || many ss
      GoFuncBlock _ ss _ -> many ss
      GoFuncLit _ ss e _ -> many ss || go e
      GoRecordDict _ ps -> Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateDict o ps -> go o || Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateNative _ o ps -> go o || Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateStatic o _ us fb -> go o || Array.any (\(Tuple _ e) -> go e) us || Array.any (\(Tuple _ e) -> go e) fb
      GoRecordAccess o _ -> go o
      GoStructAccess o _ -> go o
      GoRecordFieldAccess o _ -> go o
      GoRecordAccessStatic o _ _ -> go o
      GoConstructor _ _ _ args -> many args
      GoConstructorDict _ args -> many args
      GoConstructorAccess o _ _ _ _ -> go o
      GoBranch arms def -> Array.any (\(Tuple c t) -> go c || go t) arms || go def
      GoBinOp _ l r -> go l || go r
      GoPrefixOp _ e -> go e
      GoTypeAssertion e _ -> go e
      GoIndex e i -> go e || go i
      GoBoxStructPointer _ e -> go e
      GoBoxIntArray e -> go e
      GoUnboxIntArray e -> go e
      GoFreshFilterArray e -> go e
      GoStructValue _ _ args -> many args
      GoIIFE v e b -> v == target || go e || go b
      GoLetRec bs b -> Array.any (\(Tuple _ e) -> go e) bs || go b
      _ -> false

  rewriteStmts :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
  rewriteStmts fromVar toVar = Array.foldM (\acc s -> map (Array.snoc acc) (rewriteStmt fromVar toVar s)) []

  rewriteStmt :: String -> String -> GoExpr -> Maybe GoExpr
  rewriteStmt fromVar toVar = case _ of
    GoMutate lhs (GoCall (GoVar "append") [ GoVar v, elem ])
      | lhs == fromVar && v == fromVar && not (mentionsVar fromVar elem) ->
          Just (GoMutate toVar (GoCall (GoVar "append") [ GoVar toVar, elem ]))
    GoBlock ss -> map GoBlock (rewriteStmts fromVar toVar ss)
    GoIfElse cond yes no
      | not (mentionsVar fromVar cond) -> do
          yes' <- rewriteStmts fromVar toVar yes
          no' <- rewriteStmts fromVar toVar no
          Just (GoIfElse cond yes' no')
    GoFor lbl ss -> map (GoFor lbl) (rewriteStmts fromVar toVar ss)
    GoForRange h ss
      | not (String.contains (Pattern fromVar) h) ->
          map (GoForRange h) (rewriteStmts fromVar toVar ss)
    stmt
      | not (mentionsVar fromVar stmt) -> Just stmt
      | otherwise -> Nothing

emitBindDefault :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ExprResult
emitBindDefault translate context@{ codegenStateRef, modNameStr } nextId args = case args of
  [ arrArg, cbArg ] ->
    let
      requestedElement = scalarArrayElement context arrArg
      rArrRaw = translate (childContext context Nothing) nextId arrArg
      rArr = case requestedElement, rArrRaw.expr of
        Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
        _, _ -> rArrRaw
      mbWorker = Callback.worker context 1 cbArg
      rCb = translate (childContext context Nothing) rArr.nextId cbArg
      suffix = show rCb.nextId
      arrValName = "arr_val_ab_" <> suffix
      arrGoName = "arr_go_ab_" <> suffix
      cbValName = "cb_ab_" <> suffix
      resGoName = "res_go_ab_" <> suffix
      vName = "v_ab_" <> suffix
      innerValName = "inner_val_ab_" <> suffix
      innerGoName = "inner_go_ab_" <> suffix
      source = borrowedArraySource requestedElement arrValName arrGoName rArr.exprType
      elemType = source.elementType
      inputType = fromMaybe elemType requestedElement
      inputExpr = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
      Tuple callExpr callType = case mbWorker of
        Just info ->
          let argTy = fromMaybe TypeValue (Array.head info.fArgs)
          in Tuple (GoCall (GoRef info.reference) [ coerceGoExpr codegenStateRef modNameStr inputExpr inputType argTy ]) info.fRet
        Nothing ->
          Tuple (applyBoxed (GoVar cbValName) [ boxGoExpr codegenStateRef modNameStr inputExpr inputType ]) TypeValue
      cbCaptureStmts = case mbWorker of
        Just _ -> [ GoAssign cbValName rCb.expr, GoMutate "_" (GoVar cbValName) ]
        Nothing -> [ GoAssign cbValName (boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType), GoMutate "_" (GoVar cbValName) ]
      innerSource = borrowedArraySource Nothing innerValName innerGoName callType
      outElemTy = innerSource.elementType
      outType = TypeNativeArray outElemTy
      innerAppendStmts = case callType of
        TypeNativeArray _ ->
          [ GoAssign innerValName callExpr
          , GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, rawGo (innerValName <> "...") ])
          ]
        _ ->
          [ GoAssign innerValName callExpr
          , GoMutate "_" (GoVar innerValName)
          , innerSource.assignment
          , GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, rawGo (innerSource.target <> "...") ])
          ]
      iifeBodyStmts =
        [ GoAssign arrValName rArr.expr
        , GoMutate "_" (GoVar arrValName)
        ]
        <> cbCaptureStmts
        <>
        [ source.assignment
        , GoAssign resGoName (rawGo ("[]" <> goTypeToStr outElemTy <> "{}"))
        , GoForRange ("_, " <> vName <> " := range " <> source.target) innerAppendStmts
        ]
      bindExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) outType) []
    in
      { stmts: rArr.stmts <> rCb.stmts
      , expr: bindExpr
      , exprType: outType
      , nextId: rCb.nextId + 1
      }
  _ -> { stmts: StmtEmpty, expr: rawGo "nil", exprType: TypeValue, nextId }

emitCurriedFoldr :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ExprResult
emitCurriedFoldr translate context@{ codegenStateRef, modNameStr, depth } nextId args =
  let
    translateArgument _ argumentId arg =
      let result = translate (childContext context Nothing) argumentId arg
      in result { expr = boxGoExpr codegenStateRef modNameStr result.expr result.exprType, exprType = TypeValue }
    captured = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: false }
      translateArgument nextId (Array.take 3 args)
    { arrValName, arrGoName, resGoName, iName } = loopNames FoldrArray depth
    fExpr = fromMaybe (rawGo "nil") (Array.index captured.exprs 0)
    initExpr = fromMaybe (rawGo "nil") (Array.index captured.exprs 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index captured.exprs 2)
    loopBody = GoMutate resGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ fExpr, rawGo (arrGoName <> "[" <> iName <> "]"), GoVar resGoName ])
    loop = GoIIFE arrValName arrExpr $ GoBlock
      [ GoAssign resGoName initExpr
      , GoAssign arrGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ])
      , GoForRange (iName <> " := len(" <> arrGoName <> ") - 1; " <> iName <> " >= 0; " <> iName <> "--") [ loopBody ]
      , GoReturn (GoVar resGoName)
      ]
    remaining = Array.drop 3 args
  in
    if Array.null remaining then
      { stmts: captured.stmts, expr: loop, exprType: TypeValue, nextId: captured.nextId }
    else
      let
        resultName = "arrayIntrinsic_result_" <> show captured.nextId
        capturedRemaining = CallArguments.capture { prefix: "arrayIntrinsic_extra_", markUsed: false }
          (\_ argumentId arg ->
            let result = translate (childContext context Nothing) argumentId arg
            in result { expr = boxGoExpr codegenStateRef modNameStr result.expr result.exprType, exprType = TypeValue })
          (captured.nextId + 1) remaining
      in
        { stmts: captured.stmts <> StmtLeaf (GoAssign resultName loop) <> capturedRemaining.stmts
        , expr: applyBoxed (GoVar resultName) capturedRemaining.exprs
        , exprType: TypeValue
        , nextId: capturedRemaining.nextId
        }

matchFoldrCallback
  :: ExprContext -> Int -> TcoExpr
  -> Maybe { elemParam :: Tuple (Maybe Ident) Level, accParam :: Tuple (Maybe Ident) Level, cbBody :: TcoExpr }
matchFoldrCallback context nextId cb = case unwrapTcoExpr cb of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ e, a ] -> Just { elemParam: e, accParam: a, cbBody: grouped.body }
      [ e ] -> matchPartialCtorBody context nextId e grouped.body
      _ -> Nothing
  UncurriedAbs [ e, a ] body -> Just { elemParam: e, accParam: a, cbBody: body }
  _ -> Nothing

matchPartialCtorBody
  :: ExprContext -> Int -> Tuple (Maybe Ident) Level -> TcoExpr
  -> Maybe { elemParam :: Tuple (Maybe Ident) Level, accParam :: Tuple (Maybe Ident) Level, cbBody :: TcoExpr }
matchPartialCtorBody { metadata, modNameStr } nextId elemParam body@(TcoExpr bodyAn _) =
  let
    Tuple fn spine = collectGoSpine body
    partialArgs = getGoSpineArgs spine
  in
    case unwrapTcoExpr fn of
      Var qual@(Qualified mbMod (Ident ctorName)) | not (Array.null partialArgs) ->
        let
          modKey = case mbMod of
            Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
            Nothing -> modNameStr
        in case Map.lookup (modKey <> "." <> ctorName) metadata.ctorTypes of
          Just ctorInfo | Array.length partialArgs + 1 == Array.length ctorInfo.fields ->
            let
              accId = Just (Ident ("__fr_acc_" <> show nextId))
              accLvl = Level (950000 + nextId)
              accLocal = TcoExpr bodyAn (Local accId accLvl)
              allArgs = Array.snoc partialArgs accLocal
              namedFields = Array.mapWithIndex (\i e -> Tuple ("value" <> show i) e) allArgs
              sat = TcoExpr bodyAn (CtorSaturated qual SumType (ProperName ctorName) (Ident ctorName) namedFields)
            in Just { elemParam, accParam: Tuple accId accLvl, cbBody: sat }
          _ -> Nothing
      _ -> Nothing

-- Inline `Data.Foldable.foldrArray` with either a 2-arg lambda `\elem acc -> body`
-- or a 1-arg lambda returning a 1-missing-arg partial constructor (e.g. `Cons <<< Right`),
-- keeping both the element array and the accumulator unboxed in a reverse Go `for` loop.
emitInlineFoldrLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldrLambda translate context@{ metadata, codegenStateRef, modNameStr } nextId args = do
  { cbArg, seedArg, arrArg } <- case args of
    [ cb, seed, arr ] -> Just { cbArg: cb, seedArg: seed, arrArg: arr }
    _ -> Nothing
  { elemParam, accParam, cbBody } <- matchFoldrCallback context nextId cbArg
  let
    cbSig = extractFuncType cbArg
    elemExprTy = cbSig >>= \s -> Array.index s.fArgs 0
    accExprTy = cbSig >>= \s -> Array.index s.fArgs 1
    foldInitHint = case unwrapTcoExpr seedArg of
      Lit (LitInt _) -> Just TypeInt64
      Lit (LitNumber _) -> Just TypeFloat64
      Lit (LitBoolean _) -> Just TypeBool
      Lit (LitString _) -> Just TypeString
      _ -> Nothing
    effectiveSeed = if foldInitHint /= Nothing then unwrapTcoExprExpr seedArg else seedArg
    seedExprTy = case accExprTy of
      Just _ -> accExprTy
      Nothing -> case getExprType seedArg of
        Any -> Nothing
        ty -> Just ty
    expectedAccGoType = map (goTypeOf metadata modNameStr) seedExprTy
    isSafePointerAdt ty = case ty of
      TypeStructPointer ptr ->
        isWholePointerAdt metadata.pointerAdtPaths ptr
          && (expectedAccGoType == Nothing || expectedAccGoType == Just ty)
      _ -> false
    seedGoHint = case foldInitHint of
      Just _ -> foldInitHint
      Nothing -> case expectedAccGoType of
        Just ty | isSafePointerAdt ty -> Just ty
        Just _ -> Nothing
        Nothing -> case context.mbExpectedGoType of
          Just ty | isSafePointerAdt ty -> Just ty
          _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = seedGoHint }) nextId effectiveSeed
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing -> elemExprTy >>= scalarGoTypeOf context
    rArrRaw = translate (childContext context Nothing) rInit.nextId arrArg
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    effectiveRequestedElement = case requestedElement of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue -> case typedRecordArrayElement context arrArg of
        Just t -> Just t
        Nothing -> elemExprTy >>= typedRecordGoTypeOf context
      Nothing -> Nothing
    suffix = show rArr.nextId
    arrValName = "arr_val_fr_" <> suffix
    arrGoName = "arr_go_fr_" <> suffix
    resGoName = "res_go_fr_" <> suffix
    accSnapName = "acc_fr_" <> suffix
    iName = "i_fr_" <> suffix
    vName = "v_fr_" <> suffix
    elemVar = "elem_fr_" <> suffix
    source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType effectiveRequestedElement
    needsElemCoerce = elemType /= inputType
    elemBindName = if needsElemCoerce then elemVar else vName
    Tuple accIdent accLvl = accParam
    Tuple elemIdent elemLvl = elemParam
    isUnboxedAcc = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      TypeString -> true
      TypeRecord _ -> true
      TypeNativeArray _ -> true
      ty@(TypeStructPointer ptr) -> isSafePointerAdt ty && Array.all (_ == TypeValue) ptr.typeArgs
      TypeStructValue _ _ -> true
      _ -> false
    tryAccType accTy initExpr =
      let
        isNativeArr = case accTy of
          TypeNativeArray _ -> true
          _ -> false
        bodyBound =
          Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
            (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
        bodyCtx = (childContext (context { bound = bodyBound }) seedExprTy)
          { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArr then Just accTy else Nothing
          }
        rBody = translate bodyCtx (rArr.nextId + 1) cbBody
        compatible =
          accTy == rBody.exprType
          || accTy == TypeValue
          || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
      in
        if not compatible then Nothing
        else
          let
            accSnapStmts =
              [ GoAssign accSnapName (GoVar resGoName)
              , GoMutate "_" (GoVar accSnapName)
              ]
            mkLoop bodyRes target elemRead =
              let
                nextAcc = if accTy == TypeValue then
                  boxGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType
                else
                  coerceGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType accTy
                elemBindStmts =
                  [ GoAssign vName (rawGo elemRead) ]
                  <> if needsElemCoerce then
                    [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
                    , GoMutate "_" (GoVar elemVar)
                    ]
                  else
                    [ GoMutate "_" (GoVar vName) ]
                loopStmts = accSnapStmts <> elemBindStmts <> flattenStmts bodyRes.stmts <> [ GoMutate resGoName nextAcc ]
              in
                GoForRange (iName <> " := len(" <> target <> ") - 1; " <> iName <> " >= 0; " <> iName <> "--") loopStmts
            Tuple iifeBodyStmts finalNextId =
              if requestedElement == Just TypeInt64 && rArr.exprType == TypeValue then
                let
                  arr32Name = arrGoName <> "_32"
                  -- Translate the fallback arm with a fresh nextId so branch labels
                  -- (`end_branch_N`) stay unique within the enclosing Go function.
                  rBodyFallback = translate bodyCtx rBody.nextId cbBody
                in
                  Tuple
                    [ GoAssign arrValName rArr.expr
                    , GoMutate "_" (GoVar arrValName)
                    , GoAssign resGoName initExpr
                    , GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeInt32Array"))
                        [ GoAssign arr32Name (GoCall (GoSelector (GoVar "gopurs_runtime") "Int32Slice") [ GoVar arrValName ])
                        , GoMutate "_" (GoVar arr32Name)
                        , mkLoop rBody arr32Name ("int64(" <> arr32Name <> "[" <> iName <> "])")
                        ]
                        [ source.assignment
                        , mkLoop rBodyFallback source.target (source.target <> "[" <> iName <> "]")
                        ]
                    ]
                    rBodyFallback.nextId
              else
                Tuple
                  [ GoAssign arrValName rArr.expr
                  , GoMutate "_" (GoVar arrValName)
                  , GoAssign resGoName initExpr
                  , source.assignment
                  , mkLoop rBody source.target (source.target <> "[" <> iName <> "]")
                  ]
                  rBody.nextId
            foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
          in
            Just
              { stmts: rInit.stmts <> rArr.stmts
              , expr: foldExpr
              , exprType: accTy
              , nextId: finalNextId
              }
  let
    Tuple initTy initExpr = case rInit.exprType of
      TypeStructPointer _ | not (isSafePointerAdt rInit.exprType) ->
        Tuple TypeValue (boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType)
      TypeValue -> case seedGoHint of
        Just ptrTy@(TypeStructPointer ptr)
          | isSafePointerAdt ptrTy
            && (Array.all (_ == TypeValue) ptr.typeArgs
                || isNullaryPointerAdtSeed metadata.pointerAdtPaths metadata.ctorTypes modNameStr ptr seedArg) ->
            Tuple ptrTy (coerceGoExpr codegenStateRef modNameStr rInit.expr TypeValue ptrTy)
        _ -> Tuple rInit.exprType rInit.expr
      _ -> Tuple rInit.exprType rInit.expr
  -- When a right fold concatenates per-element strings onto the right-hand
  -- accumulator (`foldr (\x acc -> p1 <> p2 <> acc) init xs`, including inlined
  -- `foldMap` for `Monoid String`), string-append associativity lets us stream
  -- forward into a single `strings.Builder` in O(N) instead of O(N^2) copies.
  let
    tryStringBuilderFold =
      if initTy /= TypeString then Nothing
      else do
        prefixPieces <- extractRightStringAppendPieces accParam cbBody
        let
          sbName = "foldrStr_sb_" <> suffix
          bufName = "foldrStr_buf_" <> suffix
          bodyBound = Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound
          bodyCtx = childContext (context { bound = bodyBound }) (Just String)
          isNamedQual modN fnN e = case unwrapTcoExpr e of
            Var (Qualified (Just (ModuleName m)) (Ident n)) -> m == modN && n == fnN
            _ -> false
          emitPiece expr nid = case unwrapTcoExpr expr of
            PrimOp (Op2 OpStringAppend l r) ->
              let
                a = emitPiece l nid
                b = emitPiece r a.nextId
              in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
            App _ _ ->
              let Tuple f sp = collectGoSpine expr
              in case getGoSpineArgs sp of
                [ l, r ] | isNamedQual "Data.Semigroup" "concatString" f ->
                  let
                    a = emitPiece l nid
                    b = emitPiece r a.nextId
                  in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
                [ nArg ] | isNamedQual "Data.Show" "showIntImpl" f ->
                  let
                    rn = translate (childContext bodyCtx (Just Int)) nid nArg
                    nv = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
                    writeCall = GoCall (GoSelector (GoVar sbName) "Write")
                      [ GoCall (GoRaw { text: "strconv.AppendInt", imports: [ "strconv" ] })
                          [ rawGo (bufName <> "[:0]"), nv, GoInt 10 ]
                      ]
                  in { stmts: flattenStmts rn.stmts <> [ writeCall ], usesBuf: true, nextId: rn.nextId }
                _ -> fallbackPiece expr nid
            _ -> fallbackPiece expr nid
          fallbackPiece expr nid =
            let
              re = translate bodyCtx nid expr
              sv = coerceGoExpr codegenStateRef modNameStr re.expr re.exprType TypeString
            in
              { stmts: flattenStmts re.stmts <> [ GoCall (GoSelector (GoVar sbName) "WriteString") [ sv ] ]
              , usesBuf: false
              , nextId: re.nextId
              }
          emitPieces startId = Foldable.foldl
            (\acc p ->
              let r = emitPiece p acc.nextId
              in { stmts: acc.stmts <> r.stmts, usesBuf: acc.usesBuf || r.usesBuf, nextId: r.nextId })
            { stmts: [], usesBuf: false, nextId: startId }
            prefixPieces
          emitted = emitPieces (rArr.nextId + 1)
          seedVarName = "foldrStr_seed_" <> suffix
          Tuple seedDecl tailSeedStmt = case initExpr of
            GoString "" -> Tuple [] []
            _ -> Tuple [ GoAssign seedVarName initExpr ] [ GoCall (GoSelector (GoVar sbName) "WriteString") [ GoVar seedVarName ] ]
          mkFwdLoop bodyStmts target elemRead =
            let
              elemBindStmts =
                [ GoAssign vName (rawGo elemRead) ]
                <> if needsElemCoerce then
                  [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
                  , GoMutate "_" (GoVar elemVar)
                  ]
                else
                  [ GoMutate "_" (GoVar vName) ]
            in
              [ GoCall (GoSelector (GoVar sbName) "Grow") [ GoBinOp "*" (GoCall (GoVar "len") [ GoVar target ]) (GoInt 4) ]
              , GoForRange (iName <> " := 0; " <> iName <> " < len(" <> target <> "); " <> iName <> "++") (elemBindStmts <> bodyStmts)
              ]
          Tuple iifeBodyStmts finalNextId =
            if requestedElement == Just TypeInt64 && rArr.exprType == TypeValue then
              let
                arr32Name = arrGoName <> "_32"
                emittedFallback = emitPieces emitted.nextId
                bufDecl = if emitted.usesBuf || emittedFallback.usesBuf then [ rawGo ("var " <> bufName <> " [24]byte") ] else []
              in
                Tuple
                  (seedDecl <>
                    [ GoAssign arrValName rArr.expr
                    , GoMutate "_" (GoVar arrValName)
                    , GoRaw { text: "var " <> sbName <> " strings.Builder", imports: [ "strings" ] }
                    ] <> bufDecl <>
                    [ GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeInt32Array"))
                        ([ GoAssign arr32Name (GoCall (GoSelector (GoVar "gopurs_runtime") "Int32Slice") [ GoVar arrValName ])
                         , GoMutate "_" (GoVar arr32Name)
                         ] <> mkFwdLoop emitted.stmts arr32Name ("int64(" <> arr32Name <> "[" <> iName <> "])"))
                        ([ source.assignment ] <> mkFwdLoop emittedFallback.stmts source.target (source.target <> "[" <> iName <> "]"))
                    ] <> tailSeedStmt)
                  emittedFallback.nextId
            else
              let bufDecl = if emitted.usesBuf then [ rawGo ("var " <> bufName <> " [24]byte") ] else []
              in
                Tuple
                  (seedDecl <>
                    [ GoAssign arrValName rArr.expr
                    , GoMutate "_" (GoVar arrValName)
                    , GoRaw { text: "var " <> sbName <> " strings.Builder", imports: [ "strings" ] }
                    ] <> bufDecl <>
                    [ source.assignment ] <> mkFwdLoop emitted.stmts source.target (source.target <> "[" <> iName <> "]") <> tailSeedStmt)
                  emitted.nextId
        pure
          { stmts: rInit.stmts <> rArr.stmts
          , expr: GoCall (GoFuncLit [] iifeBodyStmts (GoCall (GoSelector (GoVar sbName) "String") []) TypeString) []
          , exprType: TypeString
          , nextId: finalNextId
          }
  case tryStringBuilderFold of
    Just sbRes -> Just sbRes
    Nothing -> case tryAccType initTy initExpr of
      Just r -> Just r
      Nothing -> tryAccType TypeValue (boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType)

extractRightStringAppendPieces :: Tuple (Maybe Ident) Level -> TcoExpr -> Maybe (Array TcoExpr)
extractRightStringAppendPieces (Tuple _ accLvl) = go
  where
  mentionsAcc (TcoExpr _ syn) = case syn of
    Local _ l -> l == accLvl
    other -> Foldable.any mentionsAcc other

  isAccLocal e = case unwrapTcoExpr e of
    Local _ l -> l == accLvl
    _ -> false

  isConcatString f = case unwrapTcoExpr f of
    Var (Qualified (Just (ModuleName "Data.Semigroup")) (Ident "concatString")) -> true
    _ -> false

  splitPair l r
    | mentionsAcc l = Nothing
    | isAccLocal r = Just [ l ]
    | otherwise = map (\rest -> Array.cons l rest) (go r)

  go expr = case unwrapTcoExpr expr of
    PrimOp (Op2 OpStringAppend l r) -> splitPair l r
    App _ _ ->
      let Tuple f sp = collectGoSpine expr
      in case getGoSpineArgs sp of
        [ l, r ] | isConcatString f -> splitPair l r
        _ -> Nothing
    _ -> Nothing

emitUncurriedDefault :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitUncurriedDefault translate context nextId args intrinsic =
  let setup = prepareUncurriedSetup translate context nextId args intrinsic
  in case intrinsic of
    MapArray -> emitUncurriedMap context setup
    MapWithIndexArray -> emitUncurriedMapWithIndex context setup
    FoldlArray -> emitUncurriedFoldl context setup
    FoldrArray -> emitUncurriedFoldr context setup
    FilterArray -> emitUncurriedFilter context (Array.length args) setup
    BindArray -> emitBindDefault translate context nextId args

prepareUncurriedSetup :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> UncurriedSetup
prepareUncurriedSetup translate context@{ codegenStateRef, modNameStr, depth } nextId args intrinsic =
  let
    names = loopNames intrinsic depth
    callbackArity = case intrinsic of
      MapWithIndexArray -> 2
      FoldlArray -> 2
      FoldrArray -> 2
      _ -> 1
    mbFnArityInfo = Array.head args >>= Callback.worker context callbackArity
    sourceIndex = case intrinsic of
      FoldlArray -> 2
      FoldrArray -> 2
      _ -> 1
    elemParamIdx = case intrinsic of
      FoldlArray -> 1
      MapWithIndexArray -> 1
      _ -> 0
    workerRecordElement = case mbFnArityInfo >>= \info -> Array.index info.fArgs elemParamIdx of
      Just ty@(TypeRecord fields) | canBoxTypedRecord fields -> Just ty
      _ -> Nothing
    requestedElement = case Array.index args sourceIndex >>= scalarArrayElement context of
      Just t -> Just t
      Nothing -> workerRecordElement
    foldInitHint = case intrinsic, Array.index args 1 of
      FoldlArray, Just seedExpr -> case unwrapTcoExpr seedExpr of
        Lit (LitInt _) -> Just TypeInt64
        Lit (LitNumber _) -> Just TypeFloat64
        Lit (LitBoolean _) -> Just TypeBool
        Lit (LitString _) -> Just TypeString
        _ -> Nothing
      _, _ -> Nothing
    callbackHints = case intrinsic of
      FoldlArray -> [ foldInitHint, requestedElement ]
      MapWithIndexArray -> [ Just TypeInt64, requestedElement ]
      _ -> []
    workerAccHint = case intrinsic, mbFnArityInfo of
      FoldlArray, Just info -> case info.fArgs of
        [ accParamTy, _ ] | accParamTy == info.fRet && accParamTy /= TypeValue -> Just accParamTy
        _ -> Nothing
      FoldrArray, Just info -> case info.fArgs of
        [ _, accParamTy ] | accParamTy == info.fRet && accParamTy /= TypeValue -> Just accParamTy
        _ -> Nothing
      _, _ -> Nothing
    worker = case mbFnArityInfo of
      Just info -> GoRef info.reference
      Nothing -> rawGo "nil"
    -- Known native workers still evaluate their source callback argument once.
    -- Keep every captured native type, including the callback's result type.
    accArgs = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: true }
      (\index argumentId arg -> case if index == 0 then Callback.nativeLambdaWithHints translate context argumentId callbackArity callbackHints foldInitHint arg else Nothing of
        Just native -> native
        Nothing ->
          let
            effectiveArg = if intrinsic == FoldlArray && index == 1 && foldInitHint /= Nothing then unwrapTcoExprExpr arg else arg
            argCtx = if index == 1 && (intrinsic == FoldlArray || intrinsic == FoldrArray) && workerAccHint /= Nothing
              then (childContext context Nothing) { mbExpectedGoType = workerAccHint }
              else childContext context Nothing
            result = translate argCtx argumentId effectiveArg
          in case index == sourceIndex, requestedElement, result.expr of
            true, Just TypeInt64, GoUnboxIntArray source -> result { expr = source, exprType = TypeValue }
            _, _, _ -> result)
      nextId args
    capturedType = fromMaybe TypeValue (Array.index accArgs.exprTypes 0)
    nativeFunction = case capturedType of
      TypeFunc parameters _ -> Array.length parameters == callbackArity
      _ -> false
    directCallback = nativeFunction || case mbFnArityInfo of
      Just _ -> true
      _ -> false
    callbackName = "arrayIntrinsic_callback_" <> show accArgs.nextId
    capturedCallback = if directCallback then [] else
      [ GoAssign callbackName (boxGoExpr codegenStateRef modNameStr
          (fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0))
          (fromMaybe TypeValue (Array.index accArgs.exprTypes 0)))
      ]
    callCallback inputs inputTypes = case mbFnArityInfo of
      Just info ->
        { expr: GoCall worker (Array.zipWith (\value (Tuple actual target) -> coerceGoExpr codegenStateRef modNameStr value actual target) inputs (Array.zip inputTypes info.fArgs))
        , exprType: info.fRet }
      Nothing -> case capturedType of
        TypeFunc expected resultType | Array.length expected == callbackArity ->
          { expr: GoCall (fromMaybe (rawGo "nil") (Array.head accArgs.exprs))
              (Array.zipWith (\value (Tuple actual target) -> coerceGoExpr codegenStateRef modNameStr value actual target) inputs (Array.zip inputTypes expected))
          , exprType: resultType }
        _ ->
          { expr: applyBoxed (GoVar callbackName) (Array.zipWith (boxGoExpr codegenStateRef modNameStr) inputs inputTypes)
          , exprType: TypeValue }
  in
    { names, callbackArity, mbFnArityInfo, requestedElement, workerAccHint, accArgs, capturedType, capturedCallback, callCallback }

emitUncurriedMap :: ExprContext -> UncurriedSetup -> ExprResult
emitUncurriedMap context@{ codegenStateRef, modNameStr } setup =
  let
    { arrValName, arrGoName, resGoName, iName, vName } = setup.names
    fExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 0)
    arrExprRaw = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    retType = case fExprType of
      TypeFunc _ ret -> ret
      _ -> case setup.mbFnArityInfo of
        Just info -> info.fRet
        _ -> TypeValue
    finalRetType = TypeNativeArray retType
    inputType = fromMaybe elemType setup.requestedElement
    input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
    call = setup.callCallback [ input ] [ inputType ]
    loopBody = GoMutate (resGoName <> "[" <> iName <> "]")
      (coerceGoExpr codegenStateRef modNameStr call.expr call.exprType retType)
    iifeBodyStmts = setup.capturedCallback <>
      if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
        , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
            , GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
            ]
        ]
      else
        [ source.assignment
        , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
        , GoForRange (iName <> ", " <> vName <> " := range " <> source.target) [ loopBody ]
        ]
  in
    { stmts: setup.accArgs.stmts
    , expr: GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) finalRetType) []
    , exprType: finalRetType
    , nextId: setup.accArgs.nextId
    }

emitUncurriedMapWithIndex :: ExprContext -> UncurriedSetup -> ExprResult
emitUncurriedMapWithIndex context@{ codegenStateRef, modNameStr } setup =
  let
    { arrValName, arrGoName, resGoName, iName, vName } = setup.names
    fExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 0)
    arrExprRaw = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    retType = case fExprType of
      TypeFunc _ ret -> ret
      _ -> case setup.mbFnArityInfo of
        Just info -> info.fRet
        _ -> TypeValue
    finalRetType = TypeNativeArray retType
    inputType = fromMaybe elemType setup.requestedElement
    input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
    call = setup.callCallback [ GoCall (GoVar "int64") [ GoVar iName ], input ] [ TypeInt64, inputType ]
    loopBody = GoMutate (resGoName <> "[" <> iName <> "]")
      (coerceGoExpr codegenStateRef modNameStr call.expr call.exprType retType)
    iifeBodyStmts = setup.capturedCallback <>
      if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
        , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
            , GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
            ]
        ]
      else
        [ source.assignment
        , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
        , GoForRange (iName <> ", " <> vName <> " := range " <> source.target) [ loopBody ]
        ]
  in
    { stmts: setup.accArgs.stmts
    , expr: GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) finalRetType) []
    , exprType: finalRetType
    , nextId: setup.accArgs.nextId
    }

selectFoldAccType :: UncurriedSetup -> GoType -> GoType
selectFoldAccType setup initExprType =
  let
    callbackRetType = case setup.mbFnArityInfo of
      Just info -> info.fRet
      Nothing -> case setup.capturedType of
        TypeFunc expected ret | Array.length expected == setup.callbackArity -> ret
        _ -> TypeValue
    isScalarAcc = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      TypeString -> true
      _ -> false
    isCoercibleAcc = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      TypeString -> true
      TypeRecord _ -> true
      _ -> false
  in
    -- A seed literal of one constructor of a sum type (e.g. `GoVar root` for `GoExpr`)
    -- must widen to `TypeValue` when the callback returns a different constructor or `TypeValue`.
    if initExprType == callbackRetType then initExprType
    else if setup.workerAccHint == Just callbackRetType && isCoercibleAcc callbackRetType then callbackRetType
    else if isScalarAcc initExprType && callbackRetType == TypeValue then initExprType
    else TypeValue

emitUncurriedFoldl :: ExprContext -> UncurriedSetup -> ExprResult
emitUncurriedFoldl context@{ codegenStateRef, modNameStr } setup =
  let
    { arrValName, arrGoName, resGoName, vName } = setup.names
    initExpr = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    initExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 2)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 2)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    inputType = fromMaybe elemType setup.requestedElement
    input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
    accType = selectFoldAccType setup initExprType
    initAccExpr =
      if accType == TypeValue then boxGoExpr codegenStateRef modNameStr initExpr initExprType
      else coerceGoExpr codegenStateRef modNameStr initExpr initExprType accType
    call = setup.callCallback [ GoVar resGoName, input ] [ accType, inputType ]
    nextAccExpr =
      if accType == TypeValue then boxGoExpr codegenStateRef modNameStr call.expr call.exprType
      else coerceGoExpr codegenStateRef modNameStr call.expr call.exprType accType
    loopBody = GoMutate resGoName nextAccExpr
    iifeBodyStmts = setup.capturedCallback <>
      [ GoAssign resGoName initAccExpr
      , source.assignment
      , GoForRange ("_, " <> vName <> " := range " <> source.target) [ loopBody ]
      ]
    foldExpr = GoCall (GoFuncLit []
      (Array.cons (GoAssign arrValName arrExpr) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts))
      (GoVar resGoName) accType) []
  in
    { stmts: setup.accArgs.stmts, expr: foldExpr, exprType: accType, nextId: setup.accArgs.nextId }

emitUncurriedFoldr :: ExprContext -> UncurriedSetup -> ExprResult
emitUncurriedFoldr context@{ codegenStateRef, modNameStr } setup =
  let
    { arrValName, arrGoName, resGoName, iName } = setup.names
    initExpr = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    initExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 2)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 2)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    inputType = fromMaybe elemType setup.requestedElement
    input = coerceGoExpr codegenStateRef modNameStr (rawGo (source.target <> "[" <> iName <> "]")) elemType inputType
    accType = selectFoldAccType setup initExprType
    initAccExpr =
      if accType == TypeValue then boxGoExpr codegenStateRef modNameStr initExpr initExprType
      else coerceGoExpr codegenStateRef modNameStr initExpr initExprType accType
    call = setup.callCallback [ input, GoVar resGoName ] [ inputType, accType ]
    nextAccExpr =
      if accType == TypeValue then boxGoExpr codegenStateRef modNameStr call.expr call.exprType
      else coerceGoExpr codegenStateRef modNameStr call.expr call.exprType accType
    loopBody = GoMutate resGoName nextAccExpr
    iifeBodyStmts = setup.capturedCallback <>
      [ GoAssign resGoName initAccExpr
      , source.assignment
      , GoForRange (iName <> " := len(" <> source.target <> ") - 1; " <> iName <> " >= 0; " <> iName <> "--") [ loopBody ]
      ]
    foldExpr = GoCall (GoFuncLit []
      (Array.cons (GoAssign arrValName arrExpr) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts))
      (GoVar resGoName) accType) []
  in
    { stmts: setup.accArgs.stmts, expr: foldExpr, exprType: accType, nextId: setup.accArgs.nextId }

emitUncurriedFilter :: ExprContext -> Int -> UncurriedSetup -> ExprResult
emitUncurriedFilter context@{ codegenStateRef, modNameStr } argCount setup =
  let
    { arrValName, arrGoName, resGoName, vName } = setup.names
    arrExprRaw = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    resultElement = fromMaybe elemType setup.requestedElement
    value = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType resultElement
    call = setup.callCallback [ value ] [ resultElement ]
    isTrueExpr = coerceGoExpr codegenStateRef modNameStr call.expr call.exprType TypeBool
    -- Reserve a bounded buffer only on the first match. Reserving the
    -- entire input regresses sparse/all-false filters in time and memory.
    mkFilterBody srcName = GoIfElse isTrueExpr
      [ GoIfElse (GoBinOp "==" (GoCall (GoVar "len") [ GoVar resGoName ]) (GoInt 0))
          [ GoMutate resGoName (GoCall (GoVar "make")
              [ rawGo ("[]" <> goTypeToStr resultElement), GoInt 0
              , GoCall (GoVar "min") [ GoInt 256, GoCall (GoVar "len") [ rawGo srcName ] ] ]) ] []
      , GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, value ])
      ] []
    iifeBodyStmts = setup.capturedCallback <>
      if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr resultElement), rawGo "0" ])
        , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoForRange ("_, " <> elemVar <> " := range " <> srcName) (bindStmts <> [ mkFilterBody srcName ]) ]
        ]
      else
        [ source.assignment
        , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr resultElement), rawGo "0" ])
        , GoForRange ("_, " <> vName <> " := range " <> source.target) [ mkFilterBody source.target ]
        ]
    filterExpr = GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) (TypeNativeArray resultElement)) []
    freshFilterExpr = if resultElement == TypeValue && argCount == 2 then GoFreshFilterArray filterExpr else filterExpr
  in
    { stmts: setup.accArgs.stmts, expr: freshFilterExpr, exprType: TypeNativeArray resultElement, nextId: setup.accArgs.nextId }

-- | Zero-copy 3-way dispatch for boxed Int arrays (Int32 slice -> Int64 slice -> boxed Value slice).
dispatchIntArrayLoop
  :: { arrValName :: String, arrGoName :: String, vName :: String }
  -> (String -> String -> Array GoExpr -> Array GoExpr)
  -> GoExpr
dispatchIntArrayLoop { arrValName, arrGoName, vName } mkBranch =
  let
    arr32 = arrGoName <> "_i32"
    ok32 = arrGoName <> "_ok32"
    v32 = vName <> "_i32"
    arr64 = arrGoName <> "_i64"
    ok64 = arrGoName <> "_ok64"
    arrBox = arrGoName <> "_box"
    vBox = vName <> "_box"
  in
    GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
      (mkBranch arr32 v32 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ]) ])
      [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
          (mkBranch arr64 vName [])
          ([ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ]) ]
            <> mkBranch arrBox vBox [ GoAssign vName (GoSelector (GoVar vBox) "IntVal") ])
      ]

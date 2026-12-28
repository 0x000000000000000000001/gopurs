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
import Gopurs.Intrinsics.ArrayIntrinsics.AutoGpu as AutoGpu
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Intrinsics.ArrayIntrinsics.ExplainRouting as ExplainRouting
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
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
  , parPlan :: Maybe AutoPar.ParPlan
  , fnArg :: Maybe TcoExpr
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
    retExprTy = map _.fRet cbSig
    retElemExprTy = retExprTy >>= case _ of
      Array el -> Just el
      _ -> Nothing
    requestedOutElem = retElemExprTy >>= scalarGoTypeOf context
    Tuple elemIdent elemLvl = elemParam
    mbSingletonElem = unwrapSingletonBind retElemExprTy cbBody
    emitBodyFor :: String -> GoType -> Int -> { bodyStmts :: Array GoExpr, outElemTy :: GoType, nextId :: Int }
    emitBodyFor elemBindName inputType bodyNextId =
      let
        bodyBound = Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound
        resGoName = "res_go_ab_" <> show bodyNextId
        innerValName = "inner_val_ab_" <> show bodyNextId
        innerGoName = "inner_go_ab_" <> show bodyNextId
      in case mbSingletonElem of
        Just singleExpr ->
          let
            rSingle = translate (childContext (context { bound = bodyBound }) retElemExprTy) (bodyNextId + 1) singleExpr
            outElemTy = fromMaybe rSingle.exprType requestedOutElem
            coerced = coerceGoExpr codegenStateRef modNameStr rSingle.expr rSingle.exprType outElemTy
          in
            { bodyStmts: flattenStmts rSingle.stmts <> [ GoMutate resGoName (GoCall (GoVar "append") [ GoVar resGoName, coerced ]) ]
            , outElemTy
            , nextId: rSingle.nextId
            }
        Nothing ->
          let
            rBody = translate (childContext (context { bound = bodyBound }) retExprTy) (bodyNextId + 1) cbBody
            innerSource = borrowedArraySource requestedOutElem innerValName innerGoName rBody.exprType
            outElemTy = innerSource.elementType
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
          in
            { bodyStmts: flattenStmts rBody.stmts <> innerAppendStmts
            , outElemTy
            , nextId: rBody.nextId
            }
  case matchRangeArg arrArg of
    Just { lo, hi } ->
      let
        rLo = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) nextId lo
        rHi = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) rLo.nextId hi
        bodyNextId = rHi.nextId
        suffix = show bodyNextId
        loName = "ab_lo_" <> suffix
        hiName = "ab_hi_" <> suffix
        stepName = "ab_step_" <> suffix
        lenName = "ab_len_" <> suffix
        iName = "ab_i_" <> suffix
        vName = "v_ab_" <> suffix
        resGoName = "res_go_ab_" <> suffix
        loExpr = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
        hiExpr = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
        built = emitBodyFor vName TypeInt64 bodyNextId
        outType = TypeNativeArray built.outElemTy
        innerMult = estimateBindBodyConstLen cbBody
        capExpr =
          if innerMult > 1 then
            GoBinOp "*" (GoCall (GoVar "int") [ GoVar lenName ]) (GoInt innerMult)
          else
            GoCall (GoVar "int") [ GoVar lenName ]
        loopStmts =
          [ GoAssign vName (GoBinOp "+" (GoVar loName) (GoBinOp "*" (GoVar iName) (GoVar stepName)))
          , GoMutate "_" (GoVar vName)
          ] <> built.bodyStmts
        iifeBodyStmts =
          [ GoAssign loName loExpr
          , GoAssign hiName hiExpr
          , GoAssign stepName (rawGo "int64(1)")
          , GoAssign lenName (GoBinOp "+" (GoBinOp "-" (GoVar hiName) (GoVar loName)) (rawGo "int64(1)"))
          , GoIfElse (GoBinOp ">" (GoVar loName) (GoVar hiName))
              [ GoMutate stepName (rawGo "int64(-1)")
              , GoMutate lenName (GoBinOp "+" (GoBinOp "-" (GoVar loName) (GoVar hiName)) (rawGo "int64(1)"))
              ]
              []
          , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr built.outElemTy), GoInt 0, capExpr ])
          , GoForRange (iName <> " := int64(0); " <> iName <> " < " <> lenName <> "; " <> iName <> "++") loopStmts
          ]
        bindExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) outType) []
      in
        pure
          { stmts: rLo.stmts <> rHi.stmts
          , expr: bindExpr
          , exprType: outType
          , nextId: built.nextId
          }
    Nothing ->
      let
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
        bodyNextId = rArr.nextId
        suffix = show bodyNextId
        arrValName = "arr_val_ab_" <> suffix
        arrGoName = "arr_go_ab_" <> suffix
        resGoName = "res_go_ab_" <> suffix
        vName = "v_ab_" <> suffix
        elemVar = "elem_ab_" <> suffix
        source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
        elemType = source.elementType
        inputType = fromMaybe elemType effectiveRequestedElement
        needsElemCoerce = elemType /= inputType
        elemBindName = if needsElemCoerce then elemVar else vName
        built = emitBodyFor elemBindName inputType bodyNextId
        outType = TypeNativeArray built.outElemTy
        elemBindStmts = if needsElemCoerce then
          [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
          , GoMutate "_" (GoVar elemVar)
          ]
        else
          [ GoMutate "_" (GoVar vName) ]
        loopStmts = elemBindStmts <> built.bodyStmts
        iifeBodyStmts =
          [ GoAssign arrValName rArr.expr
          , GoMutate "_" (GoVar arrValName)
          , source.assignment
          , GoAssign resGoName (rawGo ("[]" <> goTypeToStr built.outElemTy <> "{}"))
          , GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
          ]
        bindExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) outType) []
      in
        pure
          { stmts: rArr.stmts
          , expr: bindExpr
          , exprType: outType
          , nextId: built.nextId
          }

-- Peel `Typed` and `Let` bindings wrapping a singleton array literal `[ single ]`
-- so `arrayBind` appends `single` directly without allocating a 1-element slice.
unwrapSingletonBind :: Maybe ExprType -> TcoExpr -> Maybe TcoExpr
unwrapSingletonBind mbElemTy (TcoExpr an syn) = case syn of
  Typed (Array el) inner -> unwrapSingletonBind (Just el) inner
  Typed _ inner -> unwrapSingletonBind mbElemTy inner
  Lit (LitArray [ single ]) ->
    case mbElemTy, single of
      Just el, TcoExpr san sSyn ->
        case sSyn of
          Typed _ _ -> Just single
          _ -> Just (TcoExpr san (Typed el single))
      Nothing, _ -> Just single
  Let mbIdent lvl binding body ->
    map (\inner -> TcoExpr an (Let mbIdent lvl binding inner)) (unwrapSingletonBind mbElemTy body)
  _ -> Nothing

-- Estimate a conservative constant per-iteration output length for nested
-- `Control.Bind.arrayBind (Data.Array.range lo hi) (\_ -> ...)` so the outer
-- `make([]T, 0, cap)` avoids intermediate `growslice` reallocations.
estimateBindBodyConstLen :: TcoExpr -> Int
estimateBindBodyConstLen expr = case unwrapTcoExpr expr of
  Lit (LitArray xs) -> Array.length xs
  Let _ _ _ body -> estimateBindBodyConstLen body
  UncurriedApp fn [ arr, cb ] | isArrayBindVar fn ->
    case matchConstRangeLen arr of
      Just n -> min 65536 (n * max 1 (cbConstLen cb))
      Nothing -> 1
  App _ _ ->
    let Tuple sFn sArgs = collectGoSpine expr
    in case getGoSpineArgs sArgs of
      [ arr, cb ] | isArrayBindVar sFn ->
        case matchConstRangeLen arr of
          Just n -> min 65536 (n * max 1 (cbConstLen cb))
          Nothing -> 1
      _ -> 1
  _ -> 1
  where
  isArrayBindVar fn = case unwrapTcoExpr fn of
    Var (Qualified (Just (ModuleName "Control.Bind")) (Ident "arrayBind")) -> true
    _ -> false
  matchConstRangeLen arr = do
    { lo, hi } <- matchRangeArg arr
    case unwrapTcoExpr lo, unwrapTcoExpr hi of
      Lit (LitInt a), Lit (LitInt b) ->
        let d = if a <= b then b - a + 1 else a - b + 1
        in if d > 0 && d <= 4096 then Just d else Nothing
      _, _ -> Nothing
  cbConstLen cb = case unwrapTcoExpr cb of
    Abs params body -> estimateBindBodyConstLen (collectCurriedAbs params body).body
    UncurriedAbs _ body -> estimateBindBodyConstLen body
    _ -> 1

-- Fuse `res = append(res, func() []T { ...; out := make([]T, 0, ...) / []T{}; for ... { out = append(out, e) }; return out }()...)`
-- directly into `...; for ... { res = append(res, e) }` with zero intermediate slice allocations.
-- Fails closed if `out` is referenced anywhere other than direct `out = append(out, elem)` statements.
fuseAppendOnlyIIFE :: String -> GoType -> GoExpr -> Maybe (Array GoExpr)
fuseAppendOnlyIIFE resVar elemTy = case _ of
  GoCall (GoFuncLit [] stmts (GoVar retVar) (TypeNativeArray ty)) []
    | ty == elemTy
    , retVar /= resVar ->
        splitAtInit retVar stmts >>= \{ before, after } ->
          if Array.any (mentionsVar retVar) before then Nothing
          else map (\rewritten -> before <> rewritten) (rewriteStmts retVar resVar after)
  _ -> Nothing
  where
  isEmptySliceInit :: GoExpr -> Boolean
  isEmptySliceInit = case _ of
    GoCall (GoVar "make") [ _, GoInt 0, _ ] -> true
    GoCall (GoVar "make") [ _, GoInt 0 ] -> true
    GoRaw r -> String.contains (Pattern "{}") r.text
    _ -> false

  splitAtInit :: String -> Array GoExpr -> Maybe { before :: Array GoExpr, after :: Array GoExpr }
  splitAtInit target ss = go 0
    where
    go i = case Array.index ss i of
      Nothing -> Nothing
      Just (GoAssign v rhs) | v == target && isEmptySliceInit rhs ->
        Just { before: Array.take i ss, after: Array.drop (i + 1) ss }
      Just _ -> go (i + 1)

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
    isSafeRecordAcc = case _ of
      TypeRecord fields -> not (Array.null fields) && canBoxTypedRecord fields
      _ -> false
    seedGoHint = case foldInitHint of
      Just _ -> foldInitHint
      Nothing -> case expectedAccGoType of
        Just ty | isSafePointerAdt ty || isSafeRecordAcc ty -> Just ty
        Just TypeValue -> case context.mbExpectedGoType of
          Just ty | isSafePointerAdt ty || isSafeRecordAcc ty -> Just ty
          _ -> Nothing
        Just _ -> Nothing
        Nothing -> case context.mbExpectedGoType of
          Just ty | isSafePointerAdt ty || isSafeRecordAcc ty -> Just ty
          _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = seedGoHint }) nextId effectiveSeed
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing -> elemExprTy >>= scalarGoTypeOf context
    arrArgForTranslate = case requestedElement of
      Just _ -> arrArg
      Nothing -> withoutArrayAnnotation arrArg
    rArrRaw = translate (childContext context Nothing) rInit.nextId arrArgForTranslate
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    effectiveRequestedElement = case requestedElement of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue || rArr.exprType == TypeNativeArray TypeValue -> case typedRecordArrayElement context arrArg of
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
          { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArr || isSafeRecordAcc accTy then Just accTy else Nothing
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
                  arr8Name = arrGoName <> "_8"
                  arr32Name = arrGoName <> "_32"
                  -- Translate each arm with a fresh nextId so branch labels
                  -- (`end_branch_N`) stay unique within the enclosing Go function.
                  rBody32 = translate bodyCtx rBody.nextId cbBody
                  rBodyFallback = translate bodyCtx rBody32.nextId cbBody
                in
                  Tuple
                    [ GoAssign arrValName rArr.expr
                    , GoMutate "_" (GoVar arrValName)
                    , GoAssign resGoName initExpr
                    , GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeByteArray"))
                        [ GoAssign arr8Name (GoCall (GoSelector (GoVar "gopurs_runtime") "ByteSlice") [ GoVar arrValName ])
                        , GoMutate "_" (GoVar arr8Name)
                        , mkLoop rBody arr8Name ("int64(" <> arr8Name <> "[" <> iName <> "])")
                        ]
                        [ GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeInt32Array"))
                            [ GoAssign arr32Name (GoCall (GoSelector (GoVar "gopurs_runtime") "Int32Slice") [ GoVar arrValName ])
                            , GoMutate "_" (GoVar arr32Name)
                            , mkLoop rBody32 arr32Name ("int64(" <> arr32Name <> "[" <> iName <> "])")
                            ]
                            [ source.assignment
                            , mkLoop rBodyFallback source.target (source.target <> "[" <> iName <> "]")
                            ]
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
        Just recTy | isSafeRecordAcc recTy ->
            Tuple recTy (coerceGoExpr codegenStateRef modNameStr rInit.expr TypeValue recTy)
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
                arr8Name = arrGoName <> "_8"
                arr32Name = arrGoName <> "_32"
                emitted32 = emitPieces emitted.nextId
                emittedFallback = emitPieces emitted32.nextId
                bufDecl = if emitted.usesBuf || emitted32.usesBuf || emittedFallback.usesBuf then [ rawGo ("var " <> bufName <> " [24]byte") ] else []
              in
                Tuple
                  (seedDecl <>
                    [ GoAssign arrValName rArr.expr
                    , GoMutate "_" (GoVar arrValName)
                    , GoRaw { text: "var " <> sbName <> " strings.Builder", imports: [ "strings" ] }
                    ] <> bufDecl <>
                    [ GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeByteArray"))
                        ([ GoAssign arr8Name (GoCall (GoSelector (GoVar "gopurs_runtime") "ByteSlice") [ GoVar arrValName ])
                         , GoMutate "_" (GoVar arr8Name)
                         ] <> mkFwdLoop emitted.stmts arr8Name ("int64(" <> arr8Name <> "[" <> iName <> "])"))
                        [ GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeInt32Array"))
                            ([ GoAssign arr32Name (GoCall (GoSelector (GoVar "gopurs_runtime") "Int32Slice") [ GoVar arrValName ])
                             , GoMutate "_" (GoVar arr32Name)
                             ] <> mkFwdLoop emitted32.stmts arr32Name ("int64(" <> arr32Name <> "[" <> iName <> "])"))
                            ([ source.assignment ] <> mkFwdLoop emittedFallback.stmts source.target (source.target <> "[" <> iName <> "]"))
                        ]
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

matchRangeArg :: TcoExpr -> Maybe { lo :: TcoExpr, hi :: TcoExpr }
matchRangeArg expr =
  let
    isRangeVar fn = case unwrapTcoExpr fn of
      Var (Qualified (Just (ModuleName "Data.Array")) (Ident n)) -> n == "range" || n == "rangeImpl"
      _ -> false
  in case unwrapTcoExpr expr of
    UncurriedApp fn [ lo, hi ] | isRangeVar fn -> Just { lo, hi }
    App _ _ ->
      let Tuple sFn sArgs = collectGoSpine expr
      in case getGoSpineArgs sArgs of
        [ lo, hi ] | isRangeVar sFn -> Just { lo, hi }
        _ -> Nothing
    _ -> Nothing

emitUncurriedDefault :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitUncurriedDefault translate context nextId args intrinsic =
  case intrinsic, args of
    MapArray, [ fnArg, arrArg ] | Just rg <- matchRangeArg arrArg ->
      emitRangeMap translate context nextId false fnArg rg.lo rg.hi
    MapWithIndexArray, [ fnArg, arrArg ] | Just rg <- matchRangeArg arrArg ->
      emitRangeMap translate context nextId true fnArg rg.lo rg.hi
    MapArray, [ fnArg, arrArg ]
      | Just inlined <- tryEmitInlineMap translate context nextId false fnArg arrArg ->
          inlined
    MapWithIndexArray, [ fnArg, arrArg ]
      | Just inlined <- tryEmitInlineMap translate context nextId true fnArg arrArg ->
          inlined
    ZipWithArray, [ fnArg, arrA, arrB ] ->
      emitUncurriedZipWith translate context nextId fnArg arrA arrB
    AnyArray, [ fnArg, arrArg ] | Just sArg <- matchToCharArrayArg arrArg ->
      emitToCharArrayPred translate context nextId false fnArg sArg
    AllArray, [ fnArg, arrArg ] | Just sArg <- matchToCharArrayArg arrArg ->
      emitToCharArrayPred translate context nextId true fnArg sArg
    AnyArray, [ fnArg, arrArg ]
      | Just inlined <- tryEmitInlineAnyAll translate context nextId false fnArg arrArg ->
          inlined
    AllArray, [ fnArg, arrArg ]
      | Just inlined <- tryEmitInlineAnyAll translate context nextId true fnArg arrArg ->
          inlined
    _, _ ->
      let setup = prepareUncurriedSetup translate context nextId args intrinsic
      in case intrinsic of
        MapArray -> emitUncurriedMap context setup
        MapWithIndexArray -> emitUncurriedMapWithIndex context setup
        FoldlArray -> emitUncurriedFoldl context setup
        FoldrArray -> emitUncurriedFoldr context setup
        FilterArray -> emitUncurriedFilter context (Array.length args) setup
        BindArray -> emitBindDefault translate context nextId args
        ZipWithArray -> emitUncurriedMap context setup
        AnyArray -> emitUncurriedAnyAll false context setup
        AllArray -> emitUncurriedAnyAll true context setup

extractDirectCallback :: Int -> TcoExpr -> Maybe { params :: Array (Tuple (Maybe Ident) Level), body :: TcoExpr }
extractDirectCallback arity expr = case unwrapTcoExpr expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in if NEA.length grouped.args == arity then
      Just { params: NEA.toArray grouped.args, body: grouped.body }
    else Nothing
  UncurriedAbs params body | Array.length params == arity ->
    Just { params, body }
  _ -> Nothing

stmtContainsTopReturn :: GoExpr -> Boolean
stmtContainsTopReturn = go
  where
  go = case _ of
    GoReturn _ -> true
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoBranch arms def -> Array.any (\(Tuple _ t) -> go t) arms || go def
    GoIIFE _ _ b -> go b
    GoLetRec _ b -> go b
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    _ -> false

tryInlineCallback
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Array (Tuple (Maybe Ident) Level)
  -> Array (Tuple String GoType)
  -> Maybe ExprType
  -> TcoExpr
  -> Maybe { stmts :: Array GoExpr, expr :: GoExpr, exprType :: GoType, nextId :: Int }
tryInlineCallback translate context startId params bindings expectedRetExpr body =
  let
    bound' = Array.foldl
      (\b (Tuple (Tuple mbIdent lvl) (Tuple goName goTy)) ->
        Map.insert (localId mbIdent lvl) { name: goName, goType: goTy } b)
      context.bound
      (Array.zip params bindings)
    res = translate
      (context
        { depth = context.depth + 1
        , bound = bound'
        , tcoIdent = Nothing
        , loopCtx = []
        , options = { isTail: false, inEffectBlock: false }
        , mbExpectedExprType = expectedRetExpr
        , mbExpectedGoType = Nothing
        })
      startId
      body
    stmts = flattenStmts res.stmts
  in
    if Array.any stmtContainsTopReturn stmts then Nothing
    else Just { stmts, expr: res.expr, exprType: res.exprType, nextId: res.nextId }

constRangeLen :: TcoExpr -> TcoExpr -> Maybe Int
constRangeLen loArg hiArg = case unwrapTcoExpr loArg, unwrapTcoExpr hiArg of
  Lit (LitInt a), Lit (LitInt b) ->
    let d = if a <= b then b - a + 1 else a - b + 1
    in if d > 0 then Just d else Nothing
  _, _ -> Nothing

-- Inline direct `Abs` / `UncurriedAbs` callbacks directly into `map` and
-- `mapWithIndex` loop bodies (sequential and parallel arms with unique IDs),
-- eliminating closure allocation and indirect call overhead while preserving
-- AutoPar / AutoGpu routing and exact evaluation order.
tryEmitInlineMap :: TranslateExpr -> ExprContext -> Int -> Boolean -> TcoExpr -> TcoExpr -> Maybe ExprResult
tryEmitInlineMap translate context@{ metadata, codegenStateRef, modNameStr, depth } nextId withIndex fnArg arrArg = do
  let arity = if withIndex then 2 else 1
  cb <- extractDirectCallback arity fnArg
  let
    cbSig = extractFuncType fnArg
    expectedRetExpr = map _.fRet cbSig
    elemParamIdx = if withIndex then 1 else 0
    cbElemExprTy = cbSig >>= \s -> Array.index s.fArgs elemParamIdx
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing -> cbElemExprTy >>= scalarGoTypeOf context
    rArrRaw = translate (childContext context Nothing) nextId (withoutArrayAnnotation arrArg)
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    effectiveRequestedElement = case requestedElement of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue || rArr.exprType == TypeNativeArray TypeValue -> case typedRecordArrayElement context arrArg of
        Just t -> Just t
        Nothing -> cbElemExprTy >>= typedRecordGoTypeOf context
      Nothing -> Nothing
    names = loopNames (if withIndex then MapWithIndexArray else MapArray) depth
    { arrValName, arrGoName, resGoName, iName, vName } = names
    source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    cbParamGoTy = fromMaybe TypeValue (map (goTypeOf metadata modNameStr) cbElemExprTy)
    baseInputType = fromMaybe elemType effectiveRequestedElement
    inputType =
      if baseInputType == TypeValue && cbParamGoTy /= TypeValue then cbParamGoTy
      else baseInputType
    needsElemCoerce = elemType /= inputType
    sfx = show rArr.nextId
    idxVar = "idx_mwi_" <> sfx
    elemVar = "elem_map_" <> sfx
    elemBindName = if needsElemCoerce then elemVar else vName
    paramBindings =
      if withIndex then [ Tuple idxVar TypeInt64, Tuple elemBindName inputType ]
      else [ Tuple elemBindName inputType ]
  -- Probe once before reporting routing so a fail-closed fallback never logs twice.
  probe <- tryInlineCallback translate context (rArr.nextId + 1) cb.params paramBindings expectedRetExpr cb.body
  let
    retType = probe.exprType
    finalRetType = TypeNativeArray retType
    opLabel = if withIndex then "Data.Array.mapWithIndex" else "Data.Array.map"
    traceLabel = if withIndex then "mapWithIndex" else "map"
    parPlan = ExplainRouting.reportArrayOp context opLabel (Just fnArg) (AutoPar.analyzeCallback context fnArg)
    gpuPlan = do
      plan <- parPlan
      AutoGpu.tryPlanMap context plan withIndex fnArg inputType retType
    mkInlineStmts res =
      let
        idxBind =
          if withIndex then
            [ GoAssign idxVar (GoCall (GoVar "int64") [ GoVar iName ])
            , GoMutate "_" (GoVar idxVar)
            ]
          else []
        elemBind =
          if needsElemCoerce then
            [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
            , GoMutate "_" (GoVar elemVar)
            ]
          else
            [ GoMutate "_" (GoVar vName) ]
        assignOut = GoMutate (resGoName <> "[" <> iName <> "]")
          (coerceGoExpr codegenStateRef modNameStr res.expr res.exprType retType)
      in
        idxBind <> elemBind <> res.stmts <> [ assignOut ]
    buildLoop armId mbPreRes srcName elemVarName bindStmts =
      let
        seqRes = case mbPreRes of
          Just r -> r
          Nothing -> fromMaybe probe (tryInlineCallback translate context armId cb.params paramBindings expectedRetExpr cb.body)
        seqStmts = bindStmts <> mkInlineStmts seqRes
        seqLoop = GoForRange (iName <> ", " <> elemVarName <> " := range " <> srcName) seqStmts
      in case parPlan of
        Nothing ->
          { loopStmt: seqLoop, nextId: seqRes.nextId }
        Just plan ->
          let
            parRes = fromMaybe seqRes (tryInlineCallback translate context seqRes.nextId cb.params paramBindings expectedRetExpr cb.body)
            loName = "__par_lo_" <> sfx
            hiName = "__par_hi_" <> sfx
            extraUse = if elemVarName == vName then [] else [ GoMutate "_" (GoVar vName) ]
            parInner =
              [ GoAssign elemVarName (GoIndex (GoVar srcName) (GoVar iName))
              , GoMutate "_" (GoVar elemVarName)
              ] <> bindStmts <> extraUse <> mkInlineStmts parRes
            parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
              [ GoCall (GoVar "len") [ rawGo srcName ]
              , GoInt plan.minLen
              , GoString traceLabel
              , GoFuncLit [ Tuple loName TypeInt64, Tuple hiName TypeInt64 ]
                  [ GoForRange (iName <> " := " <> loName <> "; " <> iName <> " < " <> hiName <> "; " <> iName <> "++") parInner ]
                  (GoInt 0)
                  TypeInt64
              ]
          in
            { loopStmt: GoIfElse (GoBinOp ">=" (GoCall (GoVar "len") [ rawGo srcName ]) (GoInt plan.minLen)) [ parCall ] [ seqLoop ]
            , nextId: parRes.nextId
            }
    wrapGpu tag srcName isI64 cpuLoop = case gpuPlan of
      Just gp | isI64 ->
        wrapGpuMapLoop (tag <> "_" <> sfx) srcName resGoName gp cpuLoop
      _ -> [ cpuLoop ]
    gpuTag = if withIndex then "mi" else "m"
    Tuple iifeBodyStmts finalNextId =
      if rArr.exprType == TypeValue && effectiveRequestedElement == Just TypeInt64 then
        let
          arr8 = arrGoName <> "_u8"
          ok8 = arrGoName <> "_ok8"
          v8 = vName <> "_u8"
          arr32 = arrGoName <> "_i32"
          ok32 = arrGoName <> "_ok32"
          v32 = vName <> "_i32"
          arr64 = arrGoName <> "_i64"
          ok64 = arrGoName <> "_ok64"
          arrBox = arrGoName <> "_box"
          vBox = vName <> "_box"
          b8 = buildLoop probe.nextId (Just probe) arr8 v8 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v8 ]) ]
          b32 = buildLoop b8.nextId Nothing arr32 v32 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ]) ]
          b64 = buildLoop b32.nextId Nothing arr64 vName []
          bBox = buildLoop b64.nextId Nothing arrBox vBox [ GoAssign vName (GoSelector (GoVar vBox) "IntVal") ]
          mkBranch srcName b isI64 =
            [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
            ] <> wrapGpu gpuTag srcName isI64 b.loopStmt
          dispatchStmt =
            GoIfElse (rawGo (arr8 <> ", " <> ok8 <> " := gopurs_runtime.BorrowByteSlice(" <> arrValName <> "); " <> ok8))
              (mkBranch arr8 b8 false)
              [ GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
                  (mkBranch arr32 b32 false)
                  [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
                      (mkBranch arr64 b64 true)
                      ([ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ]) ]
                        <> mkBranch arrBox bBox false)
                  ]
              ]
        in
          Tuple
            [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
            , dispatchStmt
            ]
            bBox.nextId
      else
        let
          built = buildLoop probe.nextId (Just probe) source.target vName []
        in
          Tuple
            ([ source.assignment
             , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
             ] <> wrapGpu gpuTag source.target (elemType == TypeInt64) built.loopStmt)
            built.nextId
  pure
    { stmts: rArr.stmts
    , expr: GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName rArr.expr) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) finalRetType) []
    , exprType: finalRetType
    , nextId: finalNextId
    }

-- | Zero-allocation `map[WithIndex] f (Array.range lo hi)` with adaptive 2-tier Go goroutines.
emitRangeMap :: TranslateExpr -> ExprContext -> Int -> Boolean -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitRangeMap translate context@{ codegenStateRef, modNameStr, depth } nextId withIndex fnArg loArg hiArg =
  case tryEmitInlineRangeMap of
    Just inlined -> inlined
    Nothing -> emitRangeMapFallback
  where
  callbackArity = if withIndex then 2 else 1
  mbConstLen = constRangeLen loArg hiArg
  filterConstParPlan raw = case raw, mbConstLen of
    Just plan, Just n | n < plan.minLen -> Nothing
    _, _ -> raw
  filterConstGpuPlan raw = case raw, mbConstLen of
    Just gp, Just n | n < gp.minLen -> Nothing
    _, _ -> raw

  tryEmitInlineRangeMap :: Maybe ExprResult
  tryEmitInlineRangeMap = do
    cb <- extractDirectCallback callbackArity fnArg
    let
      rLo = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) nextId loArg
      rHi = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) rLo.nextId hiArg
      loExpr = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
      hiExpr = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
      sfx = show depth <> "_" <> show rHi.nextId
      loName = "rangeMap_lo_" <> sfx
      hiName = "rangeMap_hi_" <> sfx
      lenName = "rangeMap_len_" <> sfx
      stepName = "rangeMap_step_" <> sfx
      resName = "rangeMap_res_" <> sfx
      iName = "rangeMap_i_" <> sfx
      vName = "rangeMap_v_" <> sfx
      paramBindings =
        if withIndex then [ Tuple iName TypeInt64, Tuple vName TypeInt64 ]
        else [ Tuple vName TypeInt64 ]
      expectedRetExpr = map _.fRet (extractFuncType fnArg)
    seqRes <- tryInlineCallback translate context (rHi.nextId + 1) cb.params paramBindings expectedRetExpr cb.body
    let
      retType = seqRes.exprType
      finalRetType = TypeNativeArray retType
      opLabel = if withIndex then "Data.Array.mapWithIndex(range)" else "Data.Array.map(range)"
      traceLabel = if withIndex then "mapWithIndex-range" else "map-range"
      parPlan = ExplainRouting.reportArrayOp context opLabel (Just fnArg) (filterConstParPlan (AutoPar.analyzeCallback context fnArg))
      mkBodyStmts res =
        [ GoAssign vName (rawGo (loName <> " + " <> iName <> "*" <> stepName))
        , GoMutate "_" (GoVar vName)
        ] <> res.stmts <>
        [ GoMutate (resName <> "[" <> iName <> "]") (coerceGoExpr codegenStateRef modNameStr res.expr res.exprType retType) ]
      seqLoop = GoForRange (iName <> " := int64(0); " <> iName <> " < " <> lenName <> "; " <> iName <> "++") (mkBodyStmts seqRes)
      Tuple loopStmt finalNextId = case parPlan of
        Nothing -> Tuple seqLoop seqRes.nextId
        Just plan ->
          let
            parRes = fromMaybe seqRes (tryInlineCallback translate context seqRes.nextId cb.params paramBindings expectedRetExpr cb.body)
            pLo = "__par_lo_" <> sfx
            pHi = "__par_hi_" <> sfx
            parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
              [ GoCall (GoVar "int") [ GoVar lenName ]
              , GoInt plan.minLen
              , GoString traceLabel
              , GoFuncLit [ Tuple pLo TypeInt64, Tuple pHi TypeInt64 ]
                  [ GoForRange (iName <> " := " <> pLo <> "; " <> iName <> " < " <> pHi <> "; " <> iName <> "++") (mkBodyStmts parRes) ]
                  (GoInt 0)
                  TypeInt64
              ]
          in
            Tuple (GoIfElse (GoBinOp ">=" (GoVar lenName) (rawGo ("int64(" <> show plan.minLen <> ")"))) [ parCall ] [ seqLoop ]) parRes.nextId
      gpuPlan = filterConstGpuPlan (parPlan >>= \p -> AutoGpu.tryPlanRangeMap context p withIndex fnArg retType)
      execStmts = case gpuPlan of
        Nothing -> [ loopStmt ]
        Just gp ->
          let
            caps = AutoGpu.emitGpuCapsSlice ("rm_" <> sfx) gp.arrayCaps
            paramsExpr = AutoGpu.emitGpuParamsBytes gp.scalars
            wVar = "__gpu_w_" <> sfx
            giVar = "__gpu_i_" <> sfx
            condExpr = GoBinOp "&&" (GoBinOp ">=" (GoCall (GoVar "int") [ GoVar lenName ]) (GoInt gp.minLen)) caps.okExpr
          in case gp.outRec of
            Nothing ->
              caps.stmts <>
              [ GoIfElse
                  (GoBinOp "&&" condExpr
                    (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapRangeI64")
                      [ GoString gp.kernelId
                      , GoString gp.wgsl
                      , rawGo ("uint32(" <> show gp.wgSize <> ")")
                      , GoVar loName
                      , GoVar stepName
                      , GoCall (GoVar "int") [ GoVar lenName ]
                      , paramsExpr
                      , caps.capsExpr
                      , GoVar resName
                      ]))
                  []
                  [ loopStmt ]
              ]
            Just recLayout ->
              caps.stmts <>
              [ rawGo ("var " <> wVar <> " []int32")
              , GoIfElse condExpr
                  [ GoMutate wVar
                      (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapRangeWords")
                        [ GoString gp.kernelId
                        , GoString gp.wgsl
                        , rawGo ("uint32(" <> show gp.wgSize <> ")")
                        , rawGo ("uint32(" <> show recLayout.outWords <> ")")
                        , GoVar loName
                        , GoVar stepName
                        , GoCall (GoVar "int") [ GoVar lenName ]
                        , paramsExpr
                        , caps.capsExpr
                        ])
                  ] []
              , GoIfElse (rawGo (wVar <> " != nil"))
                  [ GoForRange (giVar <> " := int64(0); " <> giVar <> " < " <> lenName <> "; " <> giVar <> "++")
                      [ GoMutate (resName <> "[" <> giVar <> "]") (AutoGpu.emitUnpackWordsToRecord recLayout wVar giVar) ]
                  ]
                  [ loopStmt ]
              ]
      iifeBody =
        [ GoAssign loName loExpr
        , GoAssign hiName hiExpr
        , GoAssign stepName (rawGo "int64(1)")
        , GoAssign lenName (rawGo (hiName <> " - " <> loName <> " + 1"))
        , GoIfElse (rawGo (loName <> " > " <> hiName))
            [ GoMutate stepName (rawGo "int64(-1)")
            , GoMutate lenName (rawGo (loName <> " - " <> hiName <> " + 1"))
            ] []
        , GoAssign resName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "int") [ GoVar lenName ] ])
        ] <> execStmts
    pure
      { stmts: rLo.stmts <> rHi.stmts
      , expr: GoCall (GoFuncLit [] iifeBody (GoVar resName) finalRetType) []
      , exprType: finalRetType
      , nextId: finalNextId
      }

  emitRangeMapFallback :: ExprResult
  emitRangeMapFallback =
    let
      mbFnArityInfo = Callback.worker context callbackArity fnArg
      cbHints = if withIndex then [ Just TypeInt64, Just TypeInt64 ] else [ Just TypeInt64 ]
      accArgs = CallArguments.capture { prefix: "rangeMap_arg_", markUsed: true }
        (\index argId arg ->
          if index == 0 then
            case Callback.nativeLambdaWithHints translate context argId callbackArity cbHints Nothing arg of
              Just native -> native
              Nothing -> translate (childContext context Nothing) argId arg
          else
            translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) argId arg
        )
        nextId [ fnArg, loArg, hiArg ]
      fExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0)
      fExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 0)
      loExprRaw = fromMaybe (GoInt 0) (Array.index accArgs.exprs 1)
      loExprTy = fromMaybe TypeInt64 (Array.index accArgs.exprTypes 1)
      hiExprRaw = fromMaybe (GoInt 0) (Array.index accArgs.exprs 2)
      hiExprTy = fromMaybe TypeInt64 (Array.index accArgs.exprTypes 2)
      loExpr = coerceGoExpr codegenStateRef modNameStr loExprRaw loExprTy TypeInt64
      hiExpr = coerceGoExpr codegenStateRef modNameStr hiExprRaw hiExprTy TypeInt64
      nativeFn = case fExprType of
        TypeFunc ps _ -> Array.length ps == callbackArity
        _ -> false
      directCb = nativeFn || case mbFnArityInfo of
        Just _ -> true
        Nothing -> false
      sfx = show depth <> "_" <> show accArgs.nextId
      cbName = "rangeMap_cb_" <> sfx
      loName = "rangeMap_lo_" <> sfx
      hiName = "rangeMap_hi_" <> sfx
      lenName = "rangeMap_len_" <> sfx
      stepName = "rangeMap_step_" <> sfx
      resName = "rangeMap_res_" <> sfx
      iName = "rangeMap_i_" <> sfx
      vName = "rangeMap_v_" <> sfx
      capturedCb = if directCb then [] else [ GoAssign cbName (boxGoExpr codegenStateRef modNameStr fExprRaw fExprType) ]
      callCb inputs inputTys = case mbFnArityInfo of
        Just info ->
          { expr: GoCall (GoRef info.reference) (Array.zipWith (\v (Tuple a t) -> coerceGoExpr codegenStateRef modNameStr v a t) inputs (Array.zip inputTys info.fArgs))
          , exprType: info.fRet }
        Nothing -> case fExprType of
          TypeFunc expected ret | Array.length expected == callbackArity ->
            { expr: GoCall fExprRaw (Array.zipWith (\v (Tuple a t) -> coerceGoExpr codegenStateRef modNameStr v a t) inputs (Array.zip inputTys expected))
            , exprType: ret }
          _ ->
            { expr: applyBoxed (GoVar cbName) (Array.zipWith (boxGoExpr codegenStateRef modNameStr) inputs inputTys)
            , exprType: TypeValue }
      retType = case fExprType of
        TypeFunc _ ret -> ret
        _ -> case mbFnArityInfo of
          Just info -> info.fRet
          Nothing -> TypeValue
      finalRetType = TypeNativeArray retType
      opLabel = if withIndex then "Data.Array.mapWithIndex(range)" else "Data.Array.map(range)"
      traceLabel = if withIndex then "mapWithIndex-range" else "map-range"
      parPlan = ExplainRouting.reportArrayOp context opLabel (Just fnArg) (filterConstParPlan (AutoPar.analyzeCallback context fnArg))
      callRes =
        if withIndex then callCb [ GoVar iName, GoVar vName ] [ TypeInt64, TypeInt64 ]
        else callCb [ GoVar vName ] [ TypeInt64 ]
      bodyStmts =
        [ GoAssign vName (rawGo (loName <> " + " <> iName <> "*" <> stepName))
        , GoMutate (resName <> "[" <> iName <> "]") (coerceGoExpr codegenStateRef modNameStr callRes.expr callRes.exprType retType)
        ]
      loopStmt = case parPlan of
        Nothing ->
          GoForRange (iName <> " := int64(0); " <> iName <> " < " <> lenName <> "; " <> iName <> "++") bodyStmts
        Just plan ->
          let
            pLo = "__par_lo_" <> sfx
            pHi = "__par_hi_" <> sfx
            seqLoop = GoForRange (iName <> " := int64(0); " <> iName <> " < " <> lenName <> "; " <> iName <> "++") bodyStmts
            parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
              [ GoCall (GoVar "int") [ GoVar lenName ]
              , GoInt plan.minLen
              , GoString traceLabel
              , GoFuncLit [ Tuple pLo TypeInt64, Tuple pHi TypeInt64 ]
                  [ GoForRange (iName <> " := " <> pLo <> "; " <> iName <> " < " <> pHi <> "; " <> iName <> "++") bodyStmts ]
                  (GoInt 0)
                  TypeInt64
              ]
          in
            GoIfElse (GoBinOp ">=" (GoVar lenName) (rawGo ("int64(" <> show plan.minLen <> ")"))) [ parCall ] [ seqLoop ]
      gpuPlan = filterConstGpuPlan (parPlan >>= \p -> AutoGpu.tryPlanRangeMap context p withIndex fnArg retType)
      execStmts = case gpuPlan of
        Nothing -> [ loopStmt ]
        Just gp ->
          let
            caps = AutoGpu.emitGpuCapsSlice ("rm_" <> sfx) gp.arrayCaps
            paramsExpr = AutoGpu.emitGpuParamsBytes gp.scalars
            wVar = "__gpu_w_" <> sfx
            giVar = "__gpu_i_" <> sfx
            condExpr = GoBinOp "&&" (GoBinOp ">=" (GoCall (GoVar "int") [ GoVar lenName ]) (GoInt gp.minLen)) caps.okExpr
          in case gp.outRec of
            Nothing ->
              caps.stmts <>
              [ GoIfElse
                  (GoBinOp "&&" condExpr
                    (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapRangeI64")
                      [ GoString gp.kernelId
                      , GoString gp.wgsl
                      , rawGo ("uint32(" <> show gp.wgSize <> ")")
                      , GoVar loName
                      , GoVar stepName
                      , GoCall (GoVar "int") [ GoVar lenName ]
                      , paramsExpr
                      , caps.capsExpr
                      , GoVar resName
                      ]))
                  []
                  [ loopStmt ]
              ]
            Just recLayout ->
              caps.stmts <>
              [ rawGo ("var " <> wVar <> " []int32")
              , GoIfElse condExpr
                  [ GoMutate wVar
                      (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapRangeWords")
                        [ GoString gp.kernelId
                        , GoString gp.wgsl
                        , rawGo ("uint32(" <> show gp.wgSize <> ")")
                        , rawGo ("uint32(" <> show recLayout.outWords <> ")")
                        , GoVar loName
                        , GoVar stepName
                        , GoCall (GoVar "int") [ GoVar lenName ]
                        , paramsExpr
                        , caps.capsExpr
                        ])
                  ] []
              , GoIfElse (rawGo (wVar <> " != nil"))
                  [ GoForRange (giVar <> " := int64(0); " <> giVar <> " < " <> lenName <> "; " <> giVar <> "++")
                      [ GoMutate (resName <> "[" <> giVar <> "]") (AutoGpu.emitUnpackWordsToRecord recLayout wVar giVar) ]
                  ]
                  [ loopStmt ]
              ]
      iifeBody = capturedCb <>
        [ GoAssign loName loExpr
        , GoAssign hiName hiExpr
        , GoAssign stepName (rawGo "int64(1)")
        , GoAssign lenName (rawGo (hiName <> " - " <> loName <> " + 1"))
        , GoIfElse (rawGo (loName <> " > " <> hiName))
            [ GoMutate stepName (rawGo "int64(-1)")
            , GoMutate lenName (rawGo (loName <> " - " <> hiName <> " + 1"))
            ] []
        , GoAssign resName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "int") [ GoVar lenName ] ])
        ] <> execStmts
    in
      { stmts: accArgs.stmts
      , expr: GoCall (GoFuncLit [] iifeBody (GoVar resName) finalRetType) []
      , exprType: finalRetType
      , nextId: accArgs.nextId + 1
      }

-- | Native `Data.Array.zipWith` / `zipWithImpl` with adaptive 2-tier Go goroutines.
emitUncurriedZipWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> ExprResult
emitUncurriedZipWith translate context@{ codegenStateRef, modNameStr, depth } nextId fnArg arrAArg arrBArg =
  let
    mbFnArityInfo = Callback.worker context 2 fnArg
    reqA = scalarArrayElement context arrAArg
    reqB = scalarArrayElement context arrBArg
    accArgs = CallArguments.capture { prefix: "zipWith_arg_", markUsed: true }
      (\index argId arg ->
        if index == 0 then
          case Callback.nativeLambdaWithHints translate context argId 2 [ reqA, reqB ] Nothing arg of
            Just native -> native
            Nothing -> translate (childContext context Nothing) argId arg
        else
          translate (childContext context Nothing) argId arg
      )
      nextId [ fnArg, arrAArg, arrBArg ]
    fExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0)
    fExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 0)
    aExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
    aExprTy = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)
    bExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
    bExprTy = fromMaybe TypeValue (Array.index accArgs.exprTypes 2)
    sfx = show depth <> "_" <> show accArgs.nextId
    aValName = "zw_aval_" <> sfx
    aGoName = "zw_ago_" <> sfx
    bValName = "zw_bval_" <> sfx
    bGoName = "zw_bgo_" <> sfx
    nName = "zw_n_" <> sfx
    resName = "zw_res_" <> sfx
    iName = "zw_i_" <> sfx
    cbName = "zw_cb_" <> sfx
    srcA = borrowedArraySourceWith (recordUnboxerFor context) reqA aValName aGoName aExprTy
    srcB = borrowedArraySourceWith (recordUnboxerFor context) reqB bValName bGoName bExprTy
    inTyA = fromMaybe srcA.elementType reqA
    inTyB = fromMaybe srcB.elementType reqB
    nativeFn = case fExprType of
      TypeFunc ps _ -> Array.length ps == 2
      _ -> false
    directCb = nativeFn || case mbFnArityInfo of
      Just _ -> true
      Nothing -> false
    capturedCb = if directCb then [] else [ GoAssign cbName (boxGoExpr codegenStateRef modNameStr fExprRaw fExprType) ]
    callCb inputs inputTys = case mbFnArityInfo of
      Just info ->
        { expr: GoCall (GoRef info.reference) (Array.zipWith (\v (Tuple a t) -> coerceGoExpr codegenStateRef modNameStr v a t) inputs (Array.zip inputTys info.fArgs))
        , exprType: info.fRet }
      Nothing -> case fExprType of
        TypeFunc expected ret | Array.length expected == 2 ->
          { expr: GoCall fExprRaw (Array.zipWith (\v (Tuple a t) -> coerceGoExpr codegenStateRef modNameStr v a t) inputs (Array.zip inputTys expected))
          , exprType: ret }
        _ ->
          { expr: applyBoxed (GoVar cbName) (Array.zipWith (boxGoExpr codegenStateRef modNameStr) inputs inputTys)
          , exprType: TypeValue }
    retType = case fExprType of
      TypeFunc _ ret -> ret
      _ -> case mbFnArityInfo of
        Just info -> info.fRet
        Nothing -> TypeValue
    finalRetType = TypeNativeArray retType
    parPlan = ExplainRouting.reportArrayOp context "Data.Array.zipWith" (Just fnArg) (AutoPar.analyzeCallback context fnArg)
    elA = coerceGoExpr codegenStateRef modNameStr (GoIndex (GoVar srcA.target) (GoVar iName)) srcA.elementType inTyA
    elB = coerceGoExpr codegenStateRef modNameStr (GoIndex (GoVar srcB.target) (GoVar iName)) srcB.elementType inTyB
    callRes = callCb [ elA, elB ] [ inTyA, inTyB ]
    loopBody = [ GoMutate (resName <> "[" <> iName <> "]") (coerceGoExpr codegenStateRef modNameStr callRes.expr callRes.exprType retType) ]
    loopStmt = case parPlan of
      Nothing ->
        GoForRange (iName <> " := int64(0); " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopBody
      Just plan ->
        let
          pLo = "__par_lo_" <> sfx
          pHi = "__par_hi_" <> sfx
          seqLoop = GoForRange (iName <> " := int64(0); " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopBody
          parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
            [ GoCall (GoVar "int") [ GoVar nName ]
            , GoInt plan.minLen
            , GoString "zipWith"
            , GoFuncLit [ Tuple pLo TypeInt64, Tuple pHi TypeInt64 ]
                [ GoForRange (iName <> " := " <> pLo <> "; " <> iName <> " < " <> pHi <> "; " <> iName <> "++") loopBody ]
                (GoInt 0)
                TypeInt64
            ]
        in
          GoIfElse (GoBinOp ">=" (GoVar nName) (rawGo ("int64(" <> show plan.minLen <> ")"))) [ parCall ] [ seqLoop ]
    iifeBody =
      [ GoAssign aValName aExprRaw
      , GoMutate "_" (GoVar aValName)
      , GoAssign bValName bExprRaw
      , GoMutate "_" (GoVar bValName)
      ] <> capturedCb <>
      [ srcA.assignment
      , srcB.assignment
      , GoAssign nName (rawGo ("int64(len(" <> srcA.target <> "))"))
      , GoIfElse (rawGo ("int64(len(" <> srcB.target <> ")) < " <> nName))
          [ GoMutate nName (rawGo ("int64(len(" <> srcB.target <> "))")) ] []
      , GoAssign resName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "int") [ GoVar nName ] ])
      , loopStmt
      ]
  in
    { stmts: accArgs.stmts
    , expr: GoCall (GoFuncLit [] iifeBody (GoVar resName) finalRetType) []
    , exprType: finalRetType
    , nextId: accArgs.nextId + 1
    }

prepareUncurriedSetup :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> UncurriedSetup
prepareUncurriedSetup translate context@{ codegenStateRef, modNameStr, depth } nextId args intrinsic =
  let
    names = loopNames intrinsic depth
    callbackArity = case intrinsic of
      MapWithIndexArray -> 2
      FoldlArray -> 2
      FoldrArray -> 2
      _ -> 1
    mbDirectWorker = Array.head args >>= Callback.worker context callbackArity
    mbPartialWorker = case mbDirectWorker of
      Just _ -> Nothing
      Nothing -> Array.head args >>= Callback.partialWorker context callbackArity
    mbFnArityInfo = case mbDirectWorker of
      Just info -> Just info
      Nothing -> map (\pw -> pw.info { fArgs = Array.drop (Array.length pw.prefixArgs) pw.info.fArgs }) mbPartialWorker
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
    translateTailArg index argumentId arg =
      let
        effectiveArg = if intrinsic == FoldlArray && index == 1 && foldInitHint /= Nothing then unwrapTcoExprExpr arg else arg
        argCtx = if index == 1 && (intrinsic == FoldlArray || intrinsic == FoldrArray) && workerAccHint /= Nothing
          then (childContext context Nothing) { mbExpectedGoType = workerAccHint }
          else childContext context Nothing
        result = translate argCtx argumentId effectiveArg
      in case index == sourceIndex, requestedElement, result.expr of
        true, Just TypeInt64, GoUnboxIntArray source -> result { expr = source, exprType = TypeValue }
        _, _, _ -> result
    -- Known native workers still evaluate their source callback argument once.
    -- Partial applications of known direct workers evaluate their supplied
    -- prefix arguments once before the loop and invoke the worker natively.
    Tuple capturedPrefixExprs accArgs = case mbPartialWorker of
      Just pw ->
        let
          capP = CallArguments.capture { prefix: "arrayIntrinsic_parg_", markUsed: true }
            (\pIdx argId pArg ->
              let expectedTy = fromMaybe TypeValue (Array.index pw.info.fArgs pIdx)
                  pCtx = (childContext context Nothing) { mbExpectedGoType = if expectedTy == TypeValue then Nothing else Just expectedTy }
                  r = translate pCtx argId pArg
              in r { expr = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType expectedTy, exprType = expectedTy })
            nextId pw.prefixArgs
          capRest = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: true }
            (\rIdx argId rArg -> translateTailArg (rIdx + 1) argId rArg)
            capP.nextId (Array.drop 1 args)
        in
          Tuple capP.exprs
            { stmts: capP.stmts <> capRest.stmts
            , exprs: Array.cons (rawGo "nil") capRest.exprs
            , exprTypes: Array.cons TypeValue capRest.exprTypes
            , nextId: capRest.nextId
            }
      Nothing ->
        let
          capAll = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: true }
            (\index argumentId arg -> case if index == 0 then Callback.nativeLambdaWithHints translate context argumentId callbackArity callbackHints foldInitHint arg else Nothing of
              Just native -> native
              Nothing -> translateTailArg index argumentId arg)
            nextId args
        in
          Tuple [] capAll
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
        { expr: GoCall worker (capturedPrefixExprs <> Array.zipWith (\value (Tuple actual target) -> coerceGoExpr codegenStateRef modNameStr value actual target) inputs (Array.zip inputTypes info.fArgs))
        , exprType: info.fRet }
      Nothing -> case capturedType of
        TypeFunc expected resultType | Array.length expected == callbackArity ->
          { expr: GoCall (fromMaybe (rawGo "nil") (Array.head accArgs.exprs))
              (Array.zipWith (\value (Tuple actual target) -> coerceGoExpr codegenStateRef modNameStr value actual target) inputs (Array.zip inputTypes expected))
          , exprType: resultType }
        _ ->
          { expr: applyBoxed (GoVar callbackName) (Array.zipWith (boxGoExpr codegenStateRef modNameStr) inputs inputTypes)
          , exprType: TypeValue }
    parPlan = case intrinsic of
      MapArray -> ExplainRouting.reportArrayOp context "Data.Array.map" (Array.head args) (Array.head args >>= AutoPar.analyzeCallback context)
      MapWithIndexArray -> ExplainRouting.reportArrayOp context "Data.Array.mapWithIndex" (Array.head args) (Array.head args >>= AutoPar.analyzeCallback context)
      FilterArray -> ExplainRouting.reportArrayOp context "Data.Array.filter" (Array.head args) (Array.head args >>= AutoPar.analyzeCallback context)
      _ -> Nothing
  in
    { names, callbackArity, mbFnArityInfo, requestedElement, workerAccHint, accArgs, capturedType, capturedCallback, callCallback, parPlan, fnArg: Array.head args }

wrapGpuMapLoop :: String -> String -> String -> AutoGpu.GpuMapPlan -> GoExpr -> Array GoExpr
wrapGpuMapLoop sfx srcName resGoName gp cpuLoop =
  let
    caps = AutoGpu.emitGpuCapsSlice sfx gp.arrayCaps
    paramsExpr = AutoGpu.emitGpuParamsBytes gp.scalars
    wVar = "__gpu_w_" <> sfx
    giVar = "__gpu_i_" <> sfx
    condExpr = GoBinOp "&&" (GoBinOp ">=" (GoCall (GoVar "len") [ rawGo srcName ]) (GoInt gp.minLen)) caps.okExpr
  in case gp.outRec of
    Nothing ->
      caps.stmts <>
      [ GoIfElse
          (GoBinOp "&&" condExpr
            (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapI64")
              [ GoString gp.kernelId
              , GoString gp.wgsl
              , rawGo ("uint32(" <> show gp.wgSize <> ")")
              , rawGo srcName
              , paramsExpr
              , caps.capsExpr
              , GoVar resGoName
              ]))
          []
          [ cpuLoop ]
      ]
    Just recLayout ->
      caps.stmts <>
      [ rawGo ("var " <> wVar <> " []int32")
      , GoIfElse condExpr
          [ GoMutate wVar
              (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryMapWords")
                [ GoString gp.kernelId
                , GoString gp.wgsl
                , rawGo ("uint32(" <> show gp.wgSize <> ")")
                , rawGo ("uint32(" <> show recLayout.outWords <> ")")
                , rawGo srcName
                , paramsExpr
                , caps.capsExpr
                ])
          ] []
      , GoIfElse (rawGo (wVar <> " != nil"))
          [ GoForRange (giVar <> " := 0; " <> giVar <> " < len(" <> srcName <> "); " <> giVar <> "++")
              [ GoMutate (resGoName <> "[" <> giVar <> "]") (AutoGpu.emitUnpackWordsToRecord recLayout wVar giVar) ]
          ]
          [ cpuLoop ]
      ]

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
    parSuffix = show setup.accArgs.nextId
    mkMapLoop srcName elemVar bindStmts = case setup.parPlan of
      Nothing ->
        GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
      Just plan ->
        let
          loName = "__par_lo_" <> parSuffix
          hiName = "__par_hi_" <> parSuffix
          extraUse = if elemVar == vName then [] else [ GoMutate "_" (GoVar vName) ]
          parInner =
            [ GoAssign elemVar (GoIndex (GoVar srcName) (GoVar iName))
            , GoMutate "_" (GoVar elemVar)
            ] <> bindStmts <> extraUse <> [ loopBody ]
          seqLoop = GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
          parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
            [ GoCall (GoVar "len") [ rawGo srcName ]
            , GoInt plan.minLen
            , GoString "map"
            , GoFuncLit [ Tuple loName TypeInt64, Tuple hiName TypeInt64 ]
                [ GoForRange (iName <> " := " <> loName <> "; " <> iName <> " < " <> hiName <> "; " <> iName <> "++") parInner ]
                (GoInt 0)
                TypeInt64
            ]
        in
          GoIfElse (GoBinOp ">=" (GoCall (GoVar "len") [ rawGo srcName ]) (GoInt plan.minLen)) [ parCall ] [ seqLoop ]
    gpuPlan = do
      plan <- setup.parPlan
      fn <- setup.fnArg
      AutoGpu.tryPlanMap context plan false fn inputType retType
    wrapGpu srcName isI64 cpuLoop = case gpuPlan of
      Just gp | isI64 ->
        wrapGpuMapLoop ("m_" <> parSuffix) srcName resGoName gp cpuLoop
      _ -> [ cpuLoop ]
    iifeBodyStmts = setup.capturedCallback <>
      if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
        , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
            ] <> wrapGpu srcName (String.contains (Pattern "_i64") srcName) (mkMapLoop srcName elemVar bindStmts)
        ]
      else
        [ source.assignment
        , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
        ] <> wrapGpu source.target (elemType == TypeInt64) (mkMapLoop source.target vName [])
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
    parSuffix = show setup.accArgs.nextId
    mkMapWithIndexLoop srcName elemVar bindStmts = case setup.parPlan of
      Nothing ->
        GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
      Just plan ->
        let
          loName = "__par_lo_" <> parSuffix
          hiName = "__par_hi_" <> parSuffix
          extraUse = if elemVar == vName then [] else [ GoMutate "_" (GoVar vName) ]
          parInner =
            [ GoAssign elemVar (GoIndex (GoVar srcName) (GoVar iName))
            , GoMutate "_" (GoVar elemVar)
            ] <> bindStmts <> extraUse <> [ loopBody ]
          seqLoop = GoForRange (iName <> ", " <> elemVar <> " := range " <> srcName) (bindStmts <> [ loopBody ])
          parCall = GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges")
            [ GoCall (GoVar "len") [ rawGo srcName ]
            , GoInt plan.minLen
            , GoString "mapWithIndex"
            , GoFuncLit [ Tuple loName TypeInt64, Tuple hiName TypeInt64 ]
                [ GoForRange (iName <> " := " <> loName <> "; " <> iName <> " < " <> hiName <> "; " <> iName <> "++") parInner ]
                (GoInt 0)
                TypeInt64
            ]
        in
          GoIfElse (GoBinOp ">=" (GoCall (GoVar "len") [ rawGo srcName ]) (GoInt plan.minLen)) [ parCall ] [ seqLoop ]
    gpuPlan = do
      plan <- setup.parPlan
      fn <- setup.fnArg
      AutoGpu.tryPlanMap context plan true fn inputType retType
    wrapGpu srcName isI64 cpuLoop = case gpuPlan of
      Just gp | isI64 ->
        wrapGpuMapLoop ("mi_" <> parSuffix) srcName resGoName gp cpuLoop
      _ -> [ cpuLoop ]
    iifeBodyStmts = setup.capturedCallback <>
      if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
        , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
            ] <> wrapGpu srcName (String.contains (Pattern "_i64") srcName) (mkMapWithIndexLoop srcName elemVar bindStmts)
        ]
      else
        [ source.assignment
        , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
        ] <> wrapGpu source.target (elemType == TypeInt64) (mkMapWithIndexLoop source.target vName [])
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
    parSuffix = show setup.accArgs.nextId
    mkParFilterCall plan srcName elemVar bindStmts =
      let
        loName = "__par_lo_" <> parSuffix
        hiName = "__par_hi_" <> parSuffix
        idxName = "__par_i_" <> parSuffix
        outName = "__par_out_" <> parSuffix
        extraUse = if elemVar == vName then [] else [ GoMutate "_" (GoVar vName) ]
        chunkKeep = GoIfElse isTrueExpr
          [ GoIfElse (GoBinOp "==" (GoCall (GoVar "len") [ GoVar outName ]) (GoInt 0))
              [ GoMutate outName (GoCall (GoVar "make")
                  [ rawGo ("[]" <> goTypeToStr resultElement), GoInt 0
                  , GoCall (GoVar "min") [ GoInt 256, GoBinOp "-" (GoVar hiName) (GoVar loName) ] ]) ] []
          , GoMutate outName (GoCall (GoVar "append") [ GoVar outName, value ])
          ] []
        parInner =
          [ GoAssign elemVar (GoIndex (GoVar srcName) (GoVar idxName))
          , GoMutate "_" (GoVar elemVar)
          ] <> bindStmts <> extraUse <> [ chunkKeep ]
      in
        GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "ParFilterChunks") [ resultElement ])
          [ GoCall (GoVar "len") [ rawGo srcName ]
          , GoInt plan.minLen
          , GoString "filter"
          , GoFuncLit [ Tuple loName TypeInt64, Tuple hiName TypeInt64 ]
              [ rawGo ("var " <> outName <> " []" <> goTypeToStr resultElement)
              , GoForRange (idxName <> " := " <> loName <> "; " <> idxName <> " < " <> hiName <> "; " <> idxName <> "++") parInner
              ]
              (GoVar outName)
              (TypeNativeArray resultElement)
          ]
    iifeBodyStmts = setup.capturedCallback <> case setup.parPlan of
      Nothing ->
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
      Just plan ->
        if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
          [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr resultElement)
          , dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
              [ GoMutate resGoName (mkParFilterCall plan srcName elemVar bindStmts) ]
          ]
        else
          [ source.assignment
          , GoAssign resGoName (mkParFilterCall plan source.target vName [])
          ]
    filterExpr = GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) (TypeNativeArray resultElement)) []
    freshFilterExpr = if resultElement == TypeValue && argCount == 2 then GoFreshFilterArray filterExpr else filterExpr
  in
    { stmts: setup.accArgs.stmts, expr: freshFilterExpr, exprType: TypeNativeArray resultElement, nextId: setup.accArgs.nextId }

-- | Zero-copy 4-way dispatch for boxed Int arrays (Byte slice -> Int32 slice -> Int64 slice -> boxed Value slice).
dispatchIntArrayLoop
  :: { arrValName :: String, arrGoName :: String, vName :: String }
  -> (String -> String -> Array GoExpr -> Array GoExpr)
  -> GoExpr
dispatchIntArrayLoop { arrValName, arrGoName, vName } mkBranch =
  let
    arr8 = arrGoName <> "_u8"
    ok8 = arrGoName <> "_ok8"
    v8 = vName <> "_u8"
    arr32 = arrGoName <> "_i32"
    ok32 = arrGoName <> "_ok32"
    v32 = vName <> "_i32"
    arr64 = arrGoName <> "_i64"
    ok64 = arrGoName <> "_ok64"
    arrBox = arrGoName <> "_box"
    vBox = vName <> "_box"
  in
    GoIfElse (rawGo (arr8 <> ", " <> ok8 <> " := gopurs_runtime.BorrowByteSlice(" <> arrValName <> "); " <> ok8))
      (mkBranch arr8 v8 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v8 ]) ])
      [ GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
          (mkBranch arr32 v32 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ]) ])
          [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
              (mkBranch arr64 vName [])
              ([ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ]) ]
                <> mkBranch arrBox vBox [ GoAssign vName (GoSelector (GoVar vBox) "IntVal") ])
          ]
      ]

matchToCharArrayArg :: TcoExpr -> Maybe TcoExpr
matchToCharArrayArg expr =
  let Tuple h spine = collectGoSpine expr
  in case getGoSpineArgs spine of
    [ sArg ] -> case qualifiedTarget h of
      Just { mbMod: Just (ModuleName "Data.String.CodeUnits"), name: "toCharArray" } -> Just sArg
      _ -> Nothing
    _ -> Nothing

-- | Fuse `Data.Array.any` / `Data.Array.all` over `Data.String.CodeUnits.toCharArray s`
-- | into a zero-allocation UTF-16 code-unit loop (matching `CharCodeLoops`'s
-- | `DecodeCodeUnit` shape so `CharCode(c)` scalarizes automatically too).
emitToCharArrayPred :: TranslateExpr -> ExprContext -> Int -> Boolean -> TcoExpr -> TcoExpr -> ExprResult
emitToCharArrayPred translate context@{ codegenStateRef, modNameStr } nextId isAll fnArg sArg =
  let
    suffix = show nextId
    sVar = "str_pred_s_" <> suffix
    cVar = "str_pred_c_" <> suffix
    c2Var = "str_pred_c2_" <> suffix
    has2Var = "str_pred_has2_" <> suffix
    szVar = "str_pred_sz_" <> suffix
    shortRet = if isAll then rawGo "false" else rawGo "true"
    defaultRet = if isAll then rawGo "true" else rawGo "false"
    mkStepCheck predExpr =
      GoIfElse (if isAll then GoPrefixOp "!" predExpr else predExpr)
        [ GoReturn shortRet ]
        []
    mkCuLoop preStmts innerStmts =
      preStmts <>
      [ GoForRange ("_i := 0; _i < len(" <> sVar <> ");")
          [ rawGo ("var " <> cVar <> " string")
          , rawGo ("var " <> c2Var <> " string")
          , rawGo ("var " <> has2Var <> " bool")
          , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
              [ GoMutate cVar (rawGo (sVar <> "[_i : _i+1]"))
              , rawGo "_i++"
              ]
              [ rawGo ("var " <> szVar <> " int")
              , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])")
              , rawGo ("_i += " <> szVar)
              ]
          , GoForRange ""
              ( innerStmts <>
                [ GoIfElse (rawGo ("!" <> has2Var)) [ rawGo "break" ] []
                , GoMutate cVar (GoVar c2Var)
                , GoMutate has2Var (rawGo "false")
                ]
              )
          ]
      , GoReturn defaultRet
      ]
  in case extractDirectCallback 1 fnArg of
    Just { params: [ Tuple cIdent cLvl ], body } ->
      let
        rS = translate (childContext context (Just String)) (nextId + 1) sArg
        sExpr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
        bound' = Map.insert (localId cIdent cLvl) { name: cVar, goType: TypeString } context.bound
        localTypes' = Map.insert (localId cIdent cLvl) Char context.localExprTypes
        rBody = translate (childContext (context { bound = bound', localExprTypes = localTypes' }) (Just Boolean)) rS.nextId body
        condExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
        innerStmts = [ GoMutate "_" (GoVar cVar) ] <> flattenStmts rBody.stmts <> [ mkStepCheck condExpr ]
        bodyStmts = mkCuLoop [ GoAssign sVar sExpr, GoMutate "_" (GoVar sVar) ] innerStmts
      in
        { stmts: rS.stmts
        , expr: GoCall (GoFuncBlock [] bodyStmts TypeBool) []
        , exprType: TypeBool
        , nextId: rBody.nextId
        }
    _ ->
      let
        mbDirectWorker = Callback.worker context 1 fnArg
        mbPartialWorker = case mbDirectWorker of
          Just _ -> Nothing
          Nothing -> Callback.partialWorker context 1 fnArg
        mbFnInfo = case mbDirectWorker of
          Just info -> Just info
          Nothing -> map (\pw -> pw.info { fArgs = Array.drop (Array.length pw.prefixArgs) pw.info.fArgs }) mbPartialWorker
        Tuple prefixStmts (Tuple prefixExprs (Tuple cbStmts (Tuple cbExpr (Tuple cbType nextId1)))) =
          case mbPartialWorker of
            Just pw ->
              let
                capP = CallArguments.capture { prefix: "str_pred_parg_", markUsed: true }
                  (\pIdx argId pArg ->
                    let expectedTy = fromMaybe TypeValue (Array.index pw.info.fArgs pIdx)
                        pCtx = (childContext context Nothing) { mbExpectedGoType = if expectedTy == TypeValue then Nothing else Just expectedTy }
                        r = translate pCtx argId pArg
                    in r { expr = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType expectedTy, exprType = expectedTy })
                  (nextId + 1) pw.prefixArgs
              in Tuple capP.stmts (Tuple capP.exprs (Tuple StmtEmpty (Tuple (rawGo "nil") (Tuple TypeValue capP.nextId))))
            Nothing ->
              case mbDirectWorker of
                Just _ ->
                  Tuple StmtEmpty (Tuple [] (Tuple StmtEmpty (Tuple (rawGo "nil") (Tuple TypeValue (nextId + 1)))))
                Nothing ->
                  let rFn = translate (childContext context Nothing) (nextId + 1) fnArg
                  in Tuple StmtEmpty (Tuple [] (Tuple rFn.stmts (Tuple rFn.expr (Tuple rFn.exprType rFn.nextId))))
        rS = translate (childContext context (Just String)) nextId1 sArg
        sExpr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
        cbName = "str_pred_cb_" <> suffix
        Tuple cbInit callExpr = case mbFnInfo of
          Just info ->
            let
              inTy = fromMaybe TypeString (Array.index info.fArgs 0)
              argGo = coerceGoExpr codegenStateRef modNameStr (GoVar cVar) TypeString inTy
              rawCall = GoCall (GoRef info.reference) (Array.snoc prefixExprs argGo)
            in Tuple [] (coerceGoExpr codegenStateRef modNameStr rawCall info.fRet TypeBool)
          Nothing -> case cbType of
            TypeFunc [ inTy ] retTy ->
              let
                argGo = coerceGoExpr codegenStateRef modNameStr (GoVar cVar) TypeString inTy
                rawCall = GoCall (GoVar cbName) [ argGo ]
              in Tuple [ GoAssign cbName cbExpr, GoMutate "_" (GoVar cbName) ] (coerceGoExpr codegenStateRef modNameStr rawCall retTy TypeBool)
            _ ->
              let
                boxedFn = boxGoExpr codegenStateRef modNameStr cbExpr cbType
                rawCall = applyBoxed (GoVar cbName) [ GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoVar cVar ] ]
              in Tuple [ GoAssign cbName boxedFn, GoMutate "_" (GoVar cbName) ] (coerceGoExpr codegenStateRef modNameStr rawCall TypeValue TypeBool)
        bodyStmts = mkCuLoop (cbInit <> [ GoAssign sVar sExpr, GoMutate "_" (GoVar sVar) ]) [ mkStepCheck callExpr ]
      in
        { stmts: prefixStmts <> cbStmts <> rS.stmts
        , expr: GoCall (GoFuncBlock [] bodyStmts TypeBool) []
        , exprType: TypeBool
        , nextId: rS.nextId
        }

-- | Inline `Data.Array.any (\v -> body) xs` / `Data.Array.all (\v -> body) xs`
-- | directly into a short-circuiting native slice loop without closure allocation.
tryEmitInlineAnyAll :: TranslateExpr -> ExprContext -> Int -> Boolean -> TcoExpr -> TcoExpr -> Maybe ExprResult
tryEmitInlineAnyAll translate context@{ codegenStateRef, modNameStr, depth } nextId isAll fnArg arrArg = do
  cb <- extractDirectCallback 1 fnArg
  Tuple vIdent vLvl <- case cb.params of
    [ p ] -> Just p
    _ -> Nothing
  let
    body = cb.body
    names = loopNames (if isAll then AllArray else AnyArray) depth
    rArr = translate (childContext context Nothing) nextId (withoutArrayAnnotation arrArg)
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue || rArr.exprType == TypeNativeArray TypeValue -> case typedRecordArrayElement context arrArg of
        Just rt -> Just rt
        Nothing -> case extractFuncType fnArg >>= \s -> Array.index s.fArgs 0 of
          Just et -> case scalarGoTypeOf context et of
            Just st -> Just st
            Nothing -> typedRecordGoTypeOf context et
          Nothing -> Nothing
      Nothing -> Nothing
    source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement names.arrValName names.arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType requestedElement
    vVar = "arrayPred_v_" <> show rArr.nextId
    bound' = Map.insert (localId vIdent vLvl) { name: vVar, goType: inputType } context.bound
    localTypes' = case extractFuncType fnArg >>= \s -> Array.index s.fArgs 0 of
      Just et -> Map.insert (localId vIdent vLvl) et context.localExprTypes
      Nothing -> context.localExprTypes
    rBody = translate (childContext (context { bound = bound', localExprTypes = localTypes' }) (Just Boolean)) (rArr.nextId + 1) body
    condExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
    shortRet = if isAll then rawGo "false" else rawGo "true"
    defaultRet = if isAll then rawGo "true" else rawGo "false"
    checkStmt = GoIfElse (if isAll then GoPrefixOp "!" condExpr else condExpr) [ GoReturn shortRet ] []
    mkLoopBody bindStmts =
      bindStmts
        <> [ GoAssign vVar (coerceGoExpr codegenStateRef modNameStr (GoVar names.vName) elemType inputType)
           , GoMutate "_" (GoVar vVar)
           ]
        <> flattenStmts rBody.stmts
        <> [ checkStmt ]
    bodyStmts =
      [ GoAssign names.arrValName rArr.expr
      , GoMutate "_" (GoVar names.arrValName)
      ] <>
      (if rArr.exprType == TypeValue && requestedElement == Just TypeInt64 then
        [ dispatchIntArrayLoop { arrValName: names.arrValName, arrGoName: names.arrGoName, vName: names.vName } \srcName elemVar bindStmts ->
            [ GoForRange ("_, " <> elemVar <> " := range " <> srcName) (mkLoopBody bindStmts) ]
        ]
      else
        [ source.assignment
        , GoForRange ("_, " <> names.vName <> " := range " <> source.target) (mkLoopBody [])
        ]) <>
      [ GoReturn defaultRet ]
  pure
    { stmts: rArr.stmts
    , expr: GoCall (GoFuncBlock [] bodyStmts TypeBool) []
    , exprType: TypeBool
    , nextId: rBody.nextId
    }

-- Strip outer `Typed (Array _)` wrappers so element-wise loops can borrow an
-- underlying `[]Value` or typed slice without eagerly copying/unboxing the
-- entire array before iterating.
withoutArrayAnnotation :: TcoExpr -> TcoExpr
withoutArrayAnnotation (TcoExpr _ (Typed (Array _) inner)) = withoutArrayAnnotation inner
withoutArrayAnnotation arg = arg

-- | Emit `Data.Array.any` / `Data.Array.all` over native or boxed arrays using a
-- | direct worker, partial worker, native `func(T) bool`, or boxed callback.
emitUncurriedAnyAll :: Boolean -> ExprContext -> UncurriedSetup -> ExprResult
emitUncurriedAnyAll isAll context@{ codegenStateRef, modNameStr } setup =
  let
    { arrValName, arrGoName, vName } = setup.names
    arrExprRaw = fromMaybe (rawGo "nil") (Array.index setup.accArgs.exprs 1)
    arrExprType = fromMaybe TypeValue (Array.index setup.accArgs.exprTypes 1)
    source = borrowedArraySourceWith (recordUnboxerFor context) setup.requestedElement arrValName arrGoName arrExprType
    elemType = source.elementType
    inputType = fromMaybe elemType setup.requestedElement
    value = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
    call = setup.callCallback [ value ] [ inputType ]
    condExpr = coerceGoExpr codegenStateRef modNameStr call.expr call.exprType TypeBool
    shortRet = if isAll then rawGo "false" else rawGo "true"
    defaultRet = if isAll then rawGo "true" else rawGo "false"
    checkStmt = GoIfElse (if isAll then GoPrefixOp "!" condExpr else condExpr) [ GoReturn shortRet ] []
    iifeBodyStmts = setup.capturedCallback <>
      (if arrExprType == TypeValue && setup.requestedElement == Just TypeInt64 then
        [ dispatchIntArrayLoop { arrValName, arrGoName, vName } \srcName elemVar bindStmts ->
            [ GoForRange ("_, " <> elemVar <> " := range " <> srcName) (bindStmts <> [ checkStmt ]) ]
        ]
      else
        [ source.assignment
        , GoForRange ("_, " <> vName <> " := range " <> source.target) [ checkStmt ]
        ]) <>
      [ GoReturn defaultRet ]
  in
    { stmts: setup.accArgs.stmts
    , expr: GoCall (GoFuncBlock [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) TypeBool) []
    , exprType: TypeBool
    , nextId: setup.accArgs.nextId
    }

module Gopurs.Intrinsics.ArrayIntrinsics
  ( ArrayIntrinsic
  , Convention(..)
  , recognize
  , emitCurried
  , emitUncurried
  , module Index
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Intrinsics.ArrayIntrinsics.Index (safeIndex, unsafeIndex) as Index
import Gopurs.Intrinsics.ArrayIntrinsics.Source (borrowedArraySource, borrowedArraySourceWith)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (CallTarget, collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), childContext, flattenStmts)
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), StructPointer, constructorNames, goTypeToStr, structPointer, structTypeName)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, coerceGoExpr, registerRecordUnboxer)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data ArrayIntrinsic = MapArray | MapWithIndexArray | FoldlArray | FoldrArray | FilterArray | BindArray

derive instance Eq ArrayIntrinsic

data Convention = Curried | Uncurried

-- Preserve each calling convention's name and qualification guards.
recognize :: Convention -> String -> Maybe CallTarget -> Int -> Maybe ArrayIntrinsic
recognize convention modNameStr target count = case target of
  Just { name: "arrayMap" } | count >= 2 -> Just MapArray
  Just { mbMod, name: "mapWithIndexArray" } | count >= 2 && (mbMod == Just (ModuleName "Data.FunctorWithIndex") || (mbMod == Nothing && modNameStr == "Data.FunctorWithIndex")) ->
    Just MapWithIndexArray
  Just { name: "foldlArray" } | count >= 3 -> Just FoldlArray
  Just { name: "foldrArray" } | count >= 3 -> Just FoldrArray
  Just { mbMod, name: "arrayBind" } | count >= 2 && (mbMod == Just (ModuleName "Control.Bind") || (mbMod == Nothing && modNameStr == "Control.Bind")) ->
    Just BindArray
  Just { mbMod, name } | count >= 2 && (mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && modNameStr == "Data.Array")) ->
    case convention, name of
      Curried, "filter" -> Just FilterArray
      Uncurried, "filterImpl" -> Just FilterArray
      _, _ -> Nothing
  _ -> Nothing

loopNames :: ArrayIntrinsic -> Int -> { arrValName :: String, arrGoName :: String, resGoName :: String, iName :: String, vName :: String }
loopNames intrinsic depth =
  let
    name = case intrinsic of
      MapArray -> "arrayMap"
      MapWithIndexArray -> "mapWithIndex"
      FoldlArray -> "foldlArray"
      FoldrArray -> "foldrArray"
      FilterArray -> "filterImpl"
      BindArray -> "arrayBind"
    iifeName = name <> show depth
  in
    { arrValName: "arr_val_" <> iifeName, arrGoName: "arr_go_" <> iifeName
    , resGoName: "res_go_" <> iifeName, iName: "i_" <> iifeName, vName: "v_" <> iifeName
    }

-- Capture the intrinsic's strict prefix in source order. The callback must
-- be constructed once, including when the input array is empty. Surplus
-- curried arguments belong to the application of the intrinsic's result.
emitCurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitCurried translate context@{ codegenStateRef, modNameStr } nextId fn args intrinsic = case intrinsic of
  FoldlArray ->
    if Array.length args == 3 && not (isIntArrayFold fn args) && canUnboxCurriedFold context args then
      emitUncurried translate context nextId args FoldlArray
    else
      emitCurriedFold translate context nextId fn args
  FoldrArray ->
    if Array.length args == 3 then
      case emitInlineFoldrLambda translate context nextId args of
        Just r -> r
        Nothing -> emitCurriedFoldr translate context nextId args
    else
      emitCurriedFoldr translate context nextId args
  _ ->
    let
      result = emitUncurried translate context nextId (Array.take 2 args) intrinsic
      remaining = Array.drop 2 args
    in
      if Array.null remaining then result
      else
        let
          name = "arrayIntrinsic_result_" <> show result.nextId
          extras = CallArguments.capture { prefix: "arrayIntrinsic_extra_", markUsed: false }
            (\_ currentId arg ->
              let value = translate (childContext context Nothing) currentId arg
              in value { expr = boxGoExpr codegenStateRef modNameStr value.expr value.exprType, exprType = TypeValue })
            (result.nextId + 1) remaining
        in
          { stmts: result.stmts <> StmtLeaf (GoAssign name (boxGoExpr codegenStateRef modNameStr result.expr result.exprType)) <> extras.stmts
          , expr: applyBoxed (GoVar name) extras.exprs, exprType: TypeValue, nextId: extras.nextId }

emitCurriedFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
emitCurriedFold translate context@{ codegenStateRef, modNameStr } nextId fn args =
  let
    translateArgument index argumentId arg =
      let
        result = translate (childContext context Nothing) argumentId arg
        boxed = boxGoExpr codegenStateRef modNameStr result.expr result.exprType
        -- Inspect the fresh-array marker before capture hides it behind a
        -- variable. Its existing ownership proof and normalization stay intact.
        expr = if index == 2 && isIntArrayFold fn args then
          normalizeFreshIntArrayRoundtrip (show result.nextId) boxed
        else boxed
      in result { expr = expr, exprType = TypeValue }
    captured = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: false }
      translateArgument nextId (Array.take 3 args)
    loop = curriedFold context captured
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

-- The general curried fold keeps its boxed accumulator and its existing
-- fresh-filter normalization. Map/filter use the shared native emitter above.
curriedFold :: ExprContext -> Arguments -> GoExpr
curriedFold { depth } accArgs =
  let
    { arrValName, arrGoName, resGoName, vName } = loopNames FoldlArray depth
    fExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0)
    initExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
    loopBody = GoMutate resGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ fExpr, GoVar resGoName, GoVar vName ])
    iifeBody = GoBlock
      [ GoAssign resGoName initExpr
      , GoAssign arrGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ])
      , GoForRange ("_, " <> vName <> " := range " <> arrGoName) [ loopBody ]
      , GoReturn (GoVar resGoName)
      ]
  in GoIIFE arrValName arrExpr iifeBody

-- Native arrays and callback signatures are preserved on this path.
emitUncurried :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitUncurried translate context nextId args intrinsic =
  case intrinsic of
    FoldlArray -> case emitInlineFoldLambda translate context nextId args of
      Just r -> r
      Nothing -> emitUncurriedDefault translate context nextId args intrinsic
    FoldrArray -> case emitInlineFoldrLambda translate context nextId args of
      Just r -> r
      Nothing -> emitUncurriedDefault translate context nextId args intrinsic
    BindArray -> case emitInlineBindLambda translate context nextId args of
      Just r -> r
      Nothing -> emitBindDefault translate context nextId args
    _ -> emitUncurriedDefault translate context nextId args intrinsic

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

-- Inline `Data.Foldable.foldrArray` with either a 2-arg lambda `\elem acc -> body`
-- or a 1-arg lambda returning a 1-missing-arg partial constructor (e.g. `Cons <<< Right`),
-- keeping both the element array and the accumulator unboxed in a reverse Go `for` loop.
emitInlineFoldrLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldrLambda translate context@{ metadata, codegenStateRef, modNameStr } nextId args = do
  { cbArg, seedArg, arrArg } <- case args of
    [ cb, seed, arr ] -> Just { cbArg: cb, seedArg: seed, arrArg: arr }
    _ -> Nothing
  { elemParam, accParam, cbBody } <- matchFoldrCallback cbArg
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
    expectedAccGoType = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) seedExprTy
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
            nextAccExpr = if accTy == TypeValue then
              boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
            else
              coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
            accSnapStmts =
              [ GoAssign accSnapName (GoVar resGoName)
              , GoMutate "_" (GoVar accSnapName)
              ]
            mkLoop target elemRead =
              let
                elemBindStmts =
                  [ GoAssign vName (rawGo elemRead) ]
                  <> if needsElemCoerce then
                    [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
                    , GoMutate "_" (GoVar elemVar)
                    ]
                  else
                    [ GoMutate "_" (GoVar vName) ]
                loopStmts = accSnapStmts <> elemBindStmts <> flattenStmts rBody.stmts <> [ GoMutate resGoName nextAccExpr ]
              in
                GoForRange (iName <> " := len(" <> target <> ") - 1; " <> iName <> " >= 0; " <> iName <> "--") loopStmts
            iifeBodyStmts =
              if requestedElement == Just TypeInt64 && rArr.exprType == TypeValue then
                let arr32Name = arrGoName <> "_32"
                in
                  [ GoAssign arrValName rArr.expr
                  , GoMutate "_" (GoVar arrValName)
                  , GoAssign resGoName initExpr
                  , GoIfElse (rawGo (arrValName <> ".Type == gopurs_runtime.TypeInt32Array"))
                      [ GoAssign arr32Name (GoCall (GoSelector (GoVar "gopurs_runtime") "Int32Slice") [ GoVar arrValName ])
                      , GoMutate "_" (GoVar arr32Name)
                      , mkLoop arr32Name ("int64(" <> arr32Name <> "[" <> iName <> "])")
                      ]
                      [ source.assignment
                      , mkLoop source.target (source.target <> "[" <> iName <> "]")
                      ]
                  ]
              else
                [ GoAssign arrValName rArr.expr
                , GoMutate "_" (GoVar arrValName)
                , GoAssign resGoName initExpr
                , source.assignment
                , mkLoop source.target (source.target <> "[" <> iName <> "]")
                ]
            foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
          in
            Just
              { stmts: rInit.stmts <> rArr.stmts
              , expr: foldExpr
              , exprType: accTy
              , nextId: rBody.nextId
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
  case tryAccType initTy initExpr of
    Just r -> Just r
    Nothing -> tryAccType TypeValue (boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType)
  where
  matchFoldrCallback cb = case unwrapTcoExpr cb of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ e, a ] -> Just { elemParam: e, accParam: a, cbBody: grouped.body }
        [ e ] -> matchPartialCtorBody e grouped.body
        _ -> Nothing
    UncurriedAbs [ e, a ] body -> Just { elemParam: e, accParam: a, cbBody: body }
    _ -> Nothing
  matchPartialCtorBody elemParam body@(TcoExpr bodyAn _) =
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

emitInlineFoldLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldLambda translate context@{ metadata, codegenStateRef, modNameStr } nextId args = do
  { cbArg, seedArg, arrArg } <- case args of
    [ cb, seed, arr ] -> Just { cbArg: cb, seedArg: seed, arrArg: arr }
    _ -> Nothing
  { accParam, elemParam, cbBody } <- case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ a, e ] -> Just { accParam: a, elemParam: e, cbBody: grouped.body }
        _ -> Nothing
    UncurriedAbs params body -> case params of
      [ a, e ] -> Just { accParam: a, elemParam: e, cbBody: body }
      _ -> Nothing
    _ -> Nothing
  let
    matchToCharArray expr =
      let Tuple h spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ sArg ] -> case qualifiedTarget h of
          Just { mbMod: Just (ModuleName "Data.String.CodeUnits"), name: "toCharArray" } -> Just sArg
          _ -> Nothing
        _ -> Nothing
    matchArrayReverse expr =
      let Tuple h spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ xs ] -> case qualifiedTarget h of
          Just { mbMod: Just (ModuleName "Data.Array"), name: "reverse" } -> Just xs
          _ -> Nothing
        _ -> Nothing
    matchMapWithIndex expr =
      let Tuple h spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ fArg, xs ] -> case qualifiedTarget h of
          Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: "mapWithIndexArray" } ->
            extractTwoArgLambda fArg <#> \lam -> { idxP: lam.a, valP: lam.b, mBody: lam.body, innerXs: xs }
          _ -> Nothing
        [ dict, fArg, xs ] -> case qualifiedTarget h, qualifiedTarget dict of
          Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: n }, Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: "functorWithIndexArray" }
            | n == "mapWithIndex" ->
                extractTwoArgLambda fArg <#> \lam -> { idxP: lam.a, valP: lam.b, mBody: lam.body, innerXs: xs }
          _, _ -> Nothing
        _ -> Nothing
    matchMapToUnfoldable expr =
      if Map.member "Data_Map_Internal.Node" metadata.ctorTypes
        || Map.member "Data_Map_Internal.Leaf" metadata.ctorTypes
      then Nothing
      else
        let
          Tuple h spine = collectGoSpine expr
          mbElemGoTy = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) elemExprTy
        in case getGoSpineArgs spine of
          [ mArg ] -> case qualifiedTarget h of
            Just { mbMod, name }
              | (mbMod == Just (ModuleName "Data.Map.Internal") || (mbMod == Nothing && modNameStr == "Data_Map_Internal"))
              , String.indexOf (Pattern "toUnfoldable__") name == Just 0 ->
                  let
                    workerElemTy = case Callback.worker context 1 h of
                      Just info -> case info.fRet of
                        TypeNativeArray et -> Just et
                        _ -> Nothing
                      Nothing -> Nothing
                    resolvedTy = case workerElemTy of
                      Just et -> Just et
                      Nothing -> mbElemGoTy
                  in resolvedTy <#> \elemGoTy -> { mArg, elemGoTy }
            _ -> Nothing
          [ dict, mArg ] -> case qualifiedTarget h, qualifiedTarget dict of
            Just { mbMod: Just (ModuleName "Data.Map.Internal"), name: "toUnfoldable" },
            Just { mbMod: Just (ModuleName "Data.Unfoldable"), name: "unfoldableArray" } ->
              mbElemGoTy <#> \elemGoTy -> { mArg, elemGoTy }
            _, _ -> Nothing
          _ -> Nothing
    matchArrayZip expr =
      let
        Tuple h spine = collectGoSpine expr
        isZipMod mbMod = mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && modNameStr == "Data_Array")
        isTupleCtor fArg = case qualifiedTarget fArg of
          Just { mbMod: Just (ModuleName "Data.Tuple"), name: "Tuple" } -> true
          _ -> false
      in case getGoSpineArgs spine of
        [ xs, ys ] -> case qualifiedTarget h of
          Just { mbMod, name: "zip" } | isZipMod mbMod -> Just { xs, ys, mbLam: Nothing }
          _ -> Nothing
        [ fArg, xs, ys ] -> case qualifiedTarget h of
          Just { mbMod, name } | isZipMod mbMod && (name == "zipWith" || name == "zipWithImpl") ->
            if isTupleCtor fArg then Just { xs, ys, mbLam: Nothing }
            else extractTwoArgLambda fArg <#> \lam -> { xs, ys, mbLam: Just lam }
          _ -> Nothing
        _ -> Nothing
    extractTwoArgLambda fArg = case unwrapTcoExpr fArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ a, b ] -> Just { a, b, body: grouped.body }
          _ -> Nothing
      UncurriedAbs [ a, b ] body -> Just { a, b, body }
      _ -> Nothing
    cbSig = extractFuncType cbArg
    accExprTy = cbSig >>= \s -> Array.index s.fArgs 0
    elemExprTy = cbSig >>= \s -> Array.index s.fArgs 1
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
    expectedAccGoType = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) seedExprTy
    isSafePointerAdt ty = case ty of
      TypeStructPointer ptr ->
        isWholePointerAdt metadata.pointerAdtPaths ptr
          && (expectedAccGoType == Nothing || expectedAccGoType == Just ty)
      _ -> false
    isArrayLitSeed = case unwrapTcoExpr seedArg of
      Lit (LitArray _) -> true
      _ -> false
    seedGoHint = case foldInitHint of
      Just _ -> foldInitHint
      Nothing -> case expectedAccGoType of
        Just ty | isSafePointerAdt ty -> Just ty
        Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
        Just _ -> Nothing
        Nothing -> case context.mbExpectedGoType of
          Just ty | isSafePointerAdt ty -> Just ty
          Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
          _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = seedGoHint }) nextId effectiveSeed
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
    isNativeArrayTy = case _ of
      TypeNativeArray _ -> true
      _ -> false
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
  case matchToCharArray arrArg of
    Just sArg ->
      let
        rS = translate (childContext context (Just String)) rInit.nextId sArg
        sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
        suffix = show rS.nextId
        sVar = "str_fl_" <> suffix
        resGoName = "res_go_fl_" <> suffix
        accSnapName = "acc_fl_" <> suffix
        vName = "v_fl_" <> suffix
        c2Name = "c2_fl_" <> suffix
        has2Name = "has2_fl_" <> suffix
        szName = "sz_fl_" <> suffix
        accTy = initTy
        Tuple accIdent accLvl = accParam
        Tuple elemIdent elemLvl = elemParam
        bodyBound =
          Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
            (Map.insert (localId elemIdent elemLvl) { name: vName, goType: TypeString } context.bound)
        bodyCtx = (childContext (context { bound = bodyBound }) seedExprTy)
          { mbExpectedGoType = if isSafePointerAdt accTy then Just accTy else Nothing
          }
        rBody = translate bodyCtx (rS.nextId + 1) cbBody
        compatibleAcc =
          accTy == rBody.exprType
          || accTy == TypeValue
          || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
      in if not compatibleAcc then Nothing
      else
        let
          nextAccExpr = if accTy == TypeValue then
            boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
          else
            coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
          stepStmts =
            [ GoAssign accSnapName (GoVar resGoName)
            , GoMutate "_" (GoVar accSnapName)
            , GoMutate "_" (GoVar vName)
            ]
            <> flattenStmts rBody.stmts
            <> [ GoMutate resGoName nextAccExpr ]
          iifeBodyStmts =
            [ GoAssign sVar sStr
            , GoAssign resGoName initExpr
            , GoForRange ("_i := 0; _i < len(" <> sVar <> ");")
                [ rawGo ("var " <> vName <> " string")
                , rawGo ("var " <> c2Name <> " string")
                , rawGo ("var " <> has2Name <> " bool")
                , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
                    [ GoMutate vName (rawGo (sVar <> "[_i : _i+1]"))
                    , rawGo "_i++"
                    ]
                    [ rawGo ("var " <> szName <> " int")
                    , rawGo (vName <> ", " <> c2Name <> ", " <> szName <> ", " <> has2Name <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])")
                    , rawGo ("_i += " <> szName)
                    ]
                , GoForRange ""
                    ( stepStmts
                      <> [ GoIfElse (rawGo ("!" <> has2Name)) [ rawGo "break" ] []
                         , GoMutate vName (GoVar c2Name)
                         , GoMutate has2Name (rawGo "false")
                         ]
                    )
                ]
            ]
          foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
        in
          Just
            { stmts: rInit.stmts <> rS.stmts
            , expr: foldExpr
            , exprType: accTy
            , nextId: rBody.nextId
            }
    Nothing -> case matchArrayReverse arrArg of
      Just innerXs ->
        let
          requestedElement = scalarArrayElement context innerXs
          rArrRaw = translate (childContext context Nothing) rInit.nextId innerXs
          rArr = case requestedElement, rArrRaw.expr of
            Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
            _, _ -> rArrRaw
          suffix = show rArr.nextId
          arrValName = "arr_val_flr_" <> suffix
          arrGoName = "arr_go_flr_" <> suffix
          resGoName = "res_go_flr_" <> suffix
          accSnapName = "acc_flr_" <> suffix
          idxName = "i_flr_" <> suffix
          vName = "v_flr_" <> suffix
          elemVar = "elem_flr_" <> suffix
          source = borrowedArraySource requestedElement arrValName arrGoName rArr.exprType
          elemType = source.elementType
          inputType = fromMaybe elemType requestedElement
          accTy = initTy
          needsElemCoerce = elemType /= inputType
          elemBindName = if needsElemCoerce then elemVar else vName
          Tuple accIdent accLvl = accParam
          Tuple elemIdent elemLvl = elemParam
          bodyBound =
            Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
              (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
          bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
            { mbExpectedGoType = if isSafePointerAdt accTy then Just accTy else Nothing
            }
          rBody = translate bodyCtx (rArr.nextId + 1) cbBody
          compatibleAcc =
            accTy == rBody.exprType
            || accTy == TypeValue
            || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
        in
          if not compatibleAcc then Nothing
          else
            let
              nextAccExpr = if accTy == TypeValue then
                boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
              else
                coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
              elemBindStmts = if needsElemCoerce then
                [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
                , GoMutate "_" (GoVar elemVar)
                ]
              else
                [ GoMutate "_" (GoVar vName) ]
              loopStmts =
                [ GoAssign accSnapName (GoVar resGoName)
                , GoMutate "_" (GoVar accSnapName)
                , GoAssign vName (rawGo (source.target <> "[" <> idxName <> "]"))
                ]
                <> elemBindStmts
                <> flattenStmts rBody.stmts
                <> [ GoMutate resGoName nextAccExpr ]
              iifeBodyStmts =
                [ GoAssign arrValName rArr.expr
                , GoMutate "_" (GoVar arrValName)
                , GoAssign resGoName initExpr
                , source.assignment
                , GoForRange (idxName <> " := len(" <> source.target <> ") - 1; " <> idxName <> " >= 0; " <> idxName <> "--") loopStmts
                ]
              foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
            in
              Just
                { stmts: rInit.stmts <> rArr.stmts
                , expr: foldExpr
                , exprType: accTy
                , nextId: rBody.nextId
                }
      Nothing -> case matchMapWithIndex arrArg of
        Just mwi ->
          let
            requestedElement = scalarArrayElement context mwi.innerXs
            rArrRaw = translate (childContext context Nothing) rInit.nextId mwi.innerXs
            rArr = case requestedElement, rArrRaw.expr of
              Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
              _, _ -> rArrRaw
            suffix = show rArr.nextId
            arrValName = "arr_val_flmi_" <> suffix
            arrGoName = "arr_go_flmi_" <> suffix
            resGoName = "res_go_flmi_" <> suffix
            accSnapName = "acc_flmi_" <> suffix
            irawName = "iraw_flmi_" <> suffix
            idxName = "i_flmi_" <> suffix
            rawVName = "rawv_flmi_" <> suffix
            inVar = "in_flmi_" <> suffix
            mappedVar = "mv_flmi_" <> suffix
            source = borrowedArraySource requestedElement arrValName arrGoName rArr.exprType
            elemType = source.elementType
            inputType = fromMaybe elemType requestedElement
            needsInCoerce = elemType /= inputType
            inBindName = if needsInCoerce then inVar else rawVName
            Tuple idxIdent idxLvl = mwi.idxP
            Tuple valIdent valLvl = mwi.valP
            mapBound =
              Map.insert (localId idxIdent idxLvl) { name: idxName, goType: TypeInt64 }
                (Map.insert (localId valIdent valLvl) { name: inBindName, goType: inputType } context.bound)
            rMap = translate (childContext (context { bound = mapBound }) Nothing) (rArr.nextId + 1) mwi.mBody
            accTy = initTy
            Tuple accIdent accLvl = accParam
            Tuple elemIdent elemLvl = elemParam
            bodyBound =
              Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                (Map.insert (localId elemIdent elemLvl) { name: mappedVar, goType: rMap.exprType } context.bound)
            bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
              { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
              }
            rBody = translate bodyCtx rMap.nextId cbBody
            compatibleAcc =
              accTy == rBody.exprType
              || accTy == TypeValue
              || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
          in
            if not compatibleAcc then Nothing
            else
              let
                nextAccExpr = if accTy == TypeValue then
                  boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                else
                  coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                inBindStmts = if needsInCoerce then
                  [ GoAssign inVar (coerceGoExpr codegenStateRef modNameStr (GoVar rawVName) elemType inputType)
                  , GoMutate "_" (GoVar inVar)
                  ]
                else
                  [ GoMutate "_" (GoVar rawVName) ]
                loopStmts =
                  [ GoAssign accSnapName (GoVar resGoName)
                  , GoMutate "_" (GoVar accSnapName)
                  , GoAssign idxName (rawGo ("int64(" <> irawName <> ")"))
                  , GoMutate "_" (GoVar idxName)
                  ]
                  <> inBindStmts
                  <> flattenStmts rMap.stmts
                  <> [ GoAssign mappedVar rMap.expr
                     , GoMutate "_" (GoVar mappedVar)
                     ]
                  <> flattenStmts rBody.stmts
                  <> [ GoMutate resGoName nextAccExpr ]
                iifeBodyStmts =
                  [ GoAssign arrValName rArr.expr
                  , GoMutate "_" (GoVar arrValName)
                  , GoAssign resGoName initExpr
                  , source.assignment
                  , GoForRange (irawName <> ", " <> rawVName <> " := range " <> source.target) loopStmts
                  ]
                foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
              in
                Just
                  { stmts: rInit.stmts <> rArr.stmts
                  , expr: foldExpr
                  , exprType: accTy
                  , nextId: rBody.nextId
                  }
        Nothing -> case matchMapToUnfoldable arrArg of
          Just { mArg, elemGoTy }
            | Just tupleInfo <-
                ( case elemGoTy of
                    TypeStructPointer ptr
                      | ptr.structName == "Constructor_Data_Tuple_Tuple"
                      , [ kTy, vTy ] <- ptr.typeArgs -> Just { kTy, vTy, isValue: false, goTy: elemGoTy }
                    TypeStructValue "Data.Tuple.Tuple" [ kTy, vTy ] ->
                      Just { kTy, vTy, isValue: true, goTy: elemGoTy }
                    _ -> Nothing
                ) ->
              let
                rMap = translate (childContext context Nothing) rInit.nextId mArg
                mapBoxExpr = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
                suffix = show rMap.nextId
                mValName = "map_val_flm_" <> suffix
                bufName = "__ombuf_flm_" <> suffix
                arrGoName = "arr_go_flm_" <> suffix
                resGoName = "res_go_flm_" <> suffix
                accSnapName = "acc_flm_" <> suffix
                itName = "_it_flm_" <> suffix
                tupName = "_tup_flm_" <> suffix
                unboxName = "_unbox_flm_" <> suffix
                vName = "v_flm_" <> suffix
                kTy = tupleInfo.kTy
                vTy = tupleInfo.vTy
                isTypedVal = case vTy of
                  TypeRecord _ -> true
                  TypeStructValue _ _ -> true
                  TypeNativeArray _ -> true
                  TypeStructPointer _ -> true
                  _ -> false
                unboxFn = GoFuncBlock [ Tuple "_v" TypeValue ] [ GoReturn (coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy) ] vTy
                vTyStr = goTypeToStr vTy
                lenName = "__omlen_flm_" <> suffix
                itemsSetup = case kTy of
                  TypeInt64 | isTypedVal ->
                    [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedIntItem[" <> vTyStr <> "]")
                    , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedIntItem[" <> vTyStr <> "]")
                    , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsIntTypedFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
                        [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
                        [ GoAssign unboxName unboxFn
                        , GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsIntTyped(" <> mValName <> ", " <> unboxName <> ")"))
                        ]
                    ]
                  TypeString | isTypedVal ->
                    [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedStrItem[" <> vTyStr <> "]")
                    , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedStrItem[" <> vTyStr <> "]")
                    , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsStrTypedFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
                        [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
                        [ GoAssign unboxName unboxFn
                        , GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsStrTyped(" <> mValName <> ", " <> unboxName <> ")"))
                        ]
                    ]
                  TypeString ->
                    [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedStrItem[gopurs_runtime.Value]")
                    , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedStrItem[gopurs_runtime.Value]")
                    , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsStrValFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
                        [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
                        [ GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsStrVal(" <> mValName <> ")")) ]
                    ]
                  _ ->
                    [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapItem")
                    , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapItem")
                    , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
                        [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
                        [ GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItems(" <> mValName <> ")")) ]
                    ]
                kExpr = case kTy of
                  TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Key"
                  TypeString -> GoSelector (GoVar itName) "Key"
                  _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Key") TypeValue kTy
                vExpr = case kTy of
                  TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Val"
                  TypeString | isTypedVal -> GoSelector (GoVar itName) "Val"
                  _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Val") TypeValue vTy
                accTy = initTy
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                bodyBound =
                  Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                    (Map.insert (localId elemIdent elemLvl) { name: vName, goType: tupleInfo.goTy } context.bound)
                bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                  { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                  }
                rBody = translate bodyCtx (rMap.nextId + 1) cbBody
                compatibleAcc =
                  accTy == rBody.exprType
                  || accTy == TypeValue
                  || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
              in
                if not compatibleAcc then Nothing
                else
                  let
                    nextAccExpr = if accTy == TypeValue then
                      boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                    else
                      coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                    elemBindStmts =
                      if tupleInfo.isValue then
                        [ GoAssign vName (GoStructValue "Data.Tuple.Tuple" [ kTy, vTy ] [ kExpr, vExpr ])
                        , GoMutate "_" (GoVar vName)
                        ]
                      else
                        let tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ kTy, vTy ]
                        in
                          [ rawGo ("var " <> tupName <> " " <> tupleStructStr)
                          , rawGo (tupName <> ".Rc = 1")
                          , GoMutate (tupName <> ".V0") kExpr
                          , GoMutate (tupName <> ".V1") vExpr
                          , GoAssign vName (rawGo ("&" <> tupName))
                          , GoMutate "_" (GoVar vName)
                          ]
                    loopStmts =
                      [ GoAssign accSnapName (GoVar resGoName)
                      , GoMutate "_" (GoVar accSnapName)
                      ]
                      <> elemBindStmts
                      <> flattenStmts rBody.stmts
                      <> [ GoMutate resGoName nextAccExpr ]
                    iifeBodyStmts =
                      [ GoAssign mValName mapBoxExpr
                      , GoMutate "_" (GoVar mValName)
                      , GoAssign resGoName initExpr
                      ]
                      <> itemsSetup
                      <> [ GoForRange ("_, " <> itName <> " := range " <> arrGoName) loopStmts ]
                    foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                  in
                    Just
                      { stmts: rInit.stmts <> rMap.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
          _ -> case matchArrayZip arrArg of
            Just zipInfo ->
              let
                reqA0 = scalarArrayElement context zipInfo.xs
                reqB0 = scalarArrayElement context zipInfo.ys
                rARaw = translate (childContext context Nothing) rInit.nextId zipInfo.xs
                rA = case reqA0, rARaw.expr of
                  Just TypeInt64, GoUnboxIntArray src -> rARaw { expr = src, exprType = TypeValue }
                  _, _ -> rARaw
                rBRaw = translate (childContext context Nothing) rA.nextId zipInfo.ys
                rB = case reqB0, rBRaw.expr of
                  Just TypeInt64, GoUnboxIntArray src -> rBRaw { expr = src, exprType = TypeValue }
                  _, _ -> rBRaw
                reqA = case reqA0 of
                  Just t -> Just t
                  Nothing | rA.exprType == TypeValue -> typedRecordArrayElement context zipInfo.xs
                  Nothing -> Nothing
                reqB = case reqB0 of
                  Just t -> Just t
                  Nothing | rB.exprType == TypeValue -> typedRecordArrayElement context zipInfo.ys
                  Nothing -> Nothing
                suffix = show rB.nextId
                arrValA = "arr_val_flza_" <> suffix
                arrGoA = "arr_go_flza_" <> suffix
                arrValB = "arr_val_flzb_" <> suffix
                arrGoB = "arr_go_flzb_" <> suffix
                nName = "n_flz_" <> suffix
                iName = "i_flz_" <> suffix
                resGoName = "res_go_flz_" <> suffix
                accSnapName = "acc_flz_" <> suffix
                aVar = "a_flz_" <> suffix
                bVar = "b_flz_" <> suffix
                tupName = "_tup_flz_" <> suffix
                vName = "v_flz_" <> suffix
                sourceA = borrowedArraySourceWith (recordUnboxerFor context) reqA arrValA arrGoA rA.exprType
                sourceB = borrowedArraySourceWith (recordUnboxerFor context) reqB arrValB arrGoB rB.exprType
                elemTyA = sourceA.elementType
                elemTyB = sourceB.elementType
                inTyA = fromMaybe elemTyA reqA
                inTyB = fromMaybe elemTyB reqB
                accTy = initTy
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                aExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceA.target <> "[" <> iName <> "]")) elemTyA inTyA
                bExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceB.target <> "[" <> iName <> "]")) elemTyB inTyB
              in case zipInfo.mbLam of
                Just lam ->
                  let
                    Tuple aIdent aLvl = lam.a
                    Tuple bIdent bLvl = lam.b
                    lamBound =
                      Map.insert (localId aIdent aLvl) { name: aVar, goType: inTyA }
                        (Map.insert (localId bIdent bLvl) { name: bVar, goType: inTyB } context.bound)
                    rZip = translate (childContext (context { bound = lamBound }) Nothing) (rB.nextId + 1) lam.body
                    bodyBound =
                      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: rZip.exprType } context.bound)
                    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                      { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                      }
                    rBody = translate bodyCtx rZip.nextId cbBody
                    compatibleAcc =
                      accTy == rBody.exprType
                      || accTy == TypeValue
                      || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
                  in if not compatibleAcc then Nothing
                  else
                    let
                      nextAccExpr = if accTy == TypeValue then
                        boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                      else
                        coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                      loopStmts =
                        [ GoAssign accSnapName (GoVar resGoName)
                        , GoMutate "_" (GoVar accSnapName)
                        , GoAssign aVar aExpr
                        , GoMutate "_" (GoVar aVar)
                        , GoAssign bVar bExpr
                        , GoMutate "_" (GoVar bVar)
                        ]
                        <> flattenStmts rZip.stmts
                        <> [ GoAssign vName rZip.expr
                           , GoMutate "_" (GoVar vName)
                           ]
                        <> flattenStmts rBody.stmts
                        <> [ GoMutate resGoName nextAccExpr ]
                      iifeBodyStmts =
                        [ GoAssign arrValA rA.expr
                        , GoMutate "_" (GoVar arrValA)
                        , GoAssign arrValB rB.expr
                        , GoMutate "_" (GoVar arrValB)
                        , GoAssign resGoName initExpr
                        , sourceA.assignment
                        , sourceB.assignment
                        , GoAssign nName (rawGo ("len(" <> sourceA.target <> ")"))
                        , GoIfElse (rawGo ("len(" <> sourceB.target <> ") < " <> nName))
                            [ GoMutate nName (rawGo ("len(" <> sourceB.target <> ")")) ] []
                        , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopStmts
                        ]
                      foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                    in Just
                      { stmts: rInit.stmts <> rA.stmts <> rB.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
                Nothing ->
                  let
                    mbElemGo = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) elemExprTy
                    mkTuplePtr t0 t1 =
                      let cn = constructorNames "Data_Tuple" "Tuple"
                      in structPointer { baseStructName: cn.baseStructName, fullName: "Data.Tuple.Tuple", structName: cn.structName, symbol: cn.symbol } [ t0, t1 ]
                    tupleSpec = case mbElemGo of
                      Just (TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ]) ->
                        { t0, t1, isValue: true, goTy: TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ] }
                      Just ptrTy@(TypeStructPointer ptr)
                        | ptr.structName == "Constructor_Data_Tuple_Tuple"
                        , [ t0, t1 ] <- ptr.typeArgs ->
                            { t0, t1, isValue: false, goTy: ptrTy }
                      _ ->
                        { t0: inTyA, t1: inTyB, isValue: false, goTy: mkTuplePtr inTyA inTyB }
                    kVal = coerceGoExpr codegenStateRef modNameStr aExpr inTyA tupleSpec.t0
                    vVal = coerceGoExpr codegenStateRef modNameStr bExpr inTyB tupleSpec.t1
                    bodyBound =
                      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: tupleSpec.goTy } context.bound)
                    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                      { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                      }
                    rBody = translate bodyCtx (rB.nextId + 1) cbBody
                    compatibleAcc =
                      accTy == rBody.exprType
                      || accTy == TypeValue
                      || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
                  in if not compatibleAcc then Nothing
                  else
                    let
                      nextAccExpr = if accTy == TypeValue then
                        boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                      else
                        coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                      elemBindStmts =
                        if tupleSpec.isValue then
                          [ GoAssign vName (GoStructValue "Data.Tuple.Tuple" [ tupleSpec.t0, tupleSpec.t1 ] [ kVal, vVal ])
                          , GoMutate "_" (GoVar vName)
                          ]
                        else
                          let tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ tupleSpec.t0, tupleSpec.t1 ]
                          in
                            [ rawGo ("var " <> tupName <> " " <> tupleStructStr)
                            , rawGo (tupName <> ".Rc = 1")
                            , GoMutate (tupName <> ".V0") kVal
                            , GoMutate (tupName <> ".V1") vVal
                            , GoAssign vName (rawGo ("&" <> tupName))
                            , GoMutate "_" (GoVar vName)
                            ]
                      loopStmts =
                        [ GoAssign accSnapName (GoVar resGoName)
                        , GoMutate "_" (GoVar accSnapName)
                        ]
                        <> elemBindStmts
                        <> flattenStmts rBody.stmts
                        <> [ GoMutate resGoName nextAccExpr ]
                      iifeBodyStmts =
                        [ GoAssign arrValA rA.expr
                        , GoMutate "_" (GoVar arrValA)
                        , GoAssign arrValB rB.expr
                        , GoMutate "_" (GoVar arrValB)
                        , GoAssign resGoName initExpr
                        , sourceA.assignment
                        , sourceB.assignment
                        , GoAssign nName (rawGo ("len(" <> sourceA.target <> ")"))
                        , GoIfElse (rawGo ("len(" <> sourceB.target <> ") < " <> nName))
                            [ GoMutate nName (rawGo ("len(" <> sourceB.target <> ")")) ] []
                        , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopStmts
                        ]
                      foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                    in Just
                      { stmts: rInit.stmts <> rA.stmts <> rB.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
            Nothing ->
              let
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
                arrValName = "arr_val_fl_" <> suffix
                arrGoName = "arr_go_fl_" <> suffix
                resGoName = "res_go_fl_" <> suffix
                accSnapName = "acc_fl_" <> suffix
                vName = "v_fl_" <> suffix
                elemVar = "elem_fl_" <> suffix
                source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
                elemType = source.elementType
                inputType = fromMaybe elemType effectiveRequestedElement
                accTy = initTy
                needsElemCoerce = elemType /= inputType
                elemBindName = if needsElemCoerce then elemVar else vName
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                -- Escaping closures must capture this iteration's immutable accumulator snapshot,
                -- never the outer mutable loop variable overwritten on the next iteration.
                bodyBound =
                  Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                    (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
                bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                  { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                  }
                rBody = translate bodyCtx (rArr.nextId + 1) cbBody
                compatibleAcc =
                  accTy == rBody.exprType
                  || accTy == TypeValue
                  || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
              in
                if not compatibleAcc then Nothing
                else
                  let
                    nextAccExpr = if accTy == TypeValue then
                      boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                    else
                      coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                    accSnapStmts =
                      [ GoAssign accSnapName (GoVar resGoName)
                      , GoMutate "_" (GoVar accSnapName)
                      ]
                    elemBindStmts = if needsElemCoerce then
                      [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
                      , GoMutate "_" (GoVar elemVar)
                      ]
                    else
                      [ GoMutate "_" (GoVar vName) ]
                    loopStmts = accSnapStmts <> elemBindStmts <> flattenStmts rBody.stmts <> [ GoMutate resGoName nextAccExpr ]
                    iifeBodyStmts =
                      [ GoAssign arrValName rArr.expr
                      , GoMutate "_" (GoVar arrValName)
                      , GoAssign resGoName initExpr
                      , source.assignment
                      , GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
                      ]
                    foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                  in
                    Just
                      { stmts: rInit.stmts <> rArr.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }

emitUncurriedDefault :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitUncurriedDefault translate context@{ codegenStateRef, modNameStr, depth } nextId args intrinsic =
  let
    { arrValName, arrGoName, resGoName, iName, vName } = loopNames intrinsic depth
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
    callbackName = "arrayIntrinsic_callback_" <> show accArgs.nextId
    capturedCallback = if directCallback then [] else
      [ GoAssign callbackName (boxGoExpr codegenStateRef modNameStr
          (fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0))
          (fromMaybe TypeValue (Array.index accArgs.exprTypes 0)))
      ]
  in
    case intrinsic of
      MapArray ->
        let
          fExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 0)
          arrExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
          arrExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)

          source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement arrValName arrGoName arrExprType
          elemType = source.elementType

          retType = case fExprType of
            TypeFunc _ ret -> ret
            _ -> case mbFnArityInfo of
              Just info -> info.fRet
              _ -> TypeValue

          finalRetType = TypeNativeArray retType

          inputType = fromMaybe elemType requestedElement
          input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
          call = callCallback [ input ] [ inputType ]
          loopBody = GoMutate (resGoName <> "[" <> iName <> "]")
            (coerceGoExpr codegenStateRef modNameStr call.expr call.exprType retType)

          iifeBodyStmts = capturedCallback <>
            if arrExprType == TypeValue && requestedElement == Just TypeInt64 then
              let
                arr32 = arrGoName <> "_i32"
                ok32 = arrGoName <> "_ok32"
                v32 = vName <> "_i32"
                arr64 = arrGoName <> "_i64"
                ok64 = arrGoName <> "_ok64"
                arrBox = arrGoName <> "_box"
                vBox = vName <> "_box"
                mkMapLoop srcName bindStmts =
                  [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
                  , GoForRange (iName <> ", " <> (if Array.null bindStmts then vName else if srcName == arr32 then v32 else vBox) <> " := range " <> srcName)
                      (bindStmts <> [ loopBody ])
                  ]
              in
                [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
                , GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
                    (mkMapLoop arr32 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ]) ])
                    [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
                        (mkMapLoop arr64 [])
                        ([ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ]) ]
                          <> mkMapLoop arrBox [ GoAssign vName (GoSelector (GoVar vBox) "IntVal") ])
                    ]
                ]
            else
              [ source.assignment
              , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
              , GoForRange (iName <> ", " <> vName <> " := range " <> source.target) [ loopBody ]
              ]
        in
          { stmts: accArgs.stmts, expr: GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) finalRetType) [], exprType: finalRetType, nextId: accArgs.nextId }

      MapWithIndexArray ->
        let
          fExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 0)
          arrExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
          arrExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)

          source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement arrValName arrGoName arrExprType
          elemType = source.elementType

          retType = case fExprType of
            TypeFunc _ ret -> ret
            _ -> case mbFnArityInfo of
              Just info -> info.fRet
              _ -> TypeValue

          finalRetType = TypeNativeArray retType

          inputType = fromMaybe elemType requestedElement
          input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
          call = callCallback [ GoCall (GoVar "int64") [ GoVar iName ], input ] [ TypeInt64, inputType ]
          loopBody = GoMutate (resGoName <> "[" <> iName <> "]")
            (coerceGoExpr codegenStateRef modNameStr call.expr call.exprType retType)

          iifeBodyStmts = capturedCallback <>
            if arrExprType == TypeValue && requestedElement == Just TypeInt64 then
              let
                arr32 = arrGoName <> "_i32"
                ok32 = arrGoName <> "_ok32"
                v32 = vName <> "_i32"
                arr64 = arrGoName <> "_i64"
                ok64 = arrGoName <> "_ok64"
                arrBox = arrGoName <> "_box"
                vBox = vName <> "_box"
                mkMapLoop srcName bindStmts =
                  [ GoMutate resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo srcName ] ])
                  , GoForRange (iName <> ", " <> (if Array.null bindStmts then vName else if srcName == arr32 then v32 else vBox) <> " := range " <> srcName)
                      (bindStmts <> [ loopBody ])
                  ]
              in
                [ rawGo ("var " <> resGoName <> " []" <> goTypeToStr retType)
                , GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
                    (mkMapLoop arr32 [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ]) ])
                    [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
                        (mkMapLoop arr64 [])
                        ([ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ]) ]
                          <> mkMapLoop arrBox [ GoAssign vName (GoSelector (GoVar vBox) "IntVal") ])
                    ]
                ]
            else
              [ source.assignment
              , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr retType), GoCall (GoVar "len") [ rawGo source.target ] ])
              , GoForRange (iName <> ", " <> vName <> " := range " <> source.target) [ loopBody ]
              ]
        in
          { stmts: accArgs.stmts, expr: GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) finalRetType) [], exprType: finalRetType, nextId: accArgs.nextId }

      FoldlArray ->
        let
          initExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
          initExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)
          arrExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
          arrExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 2)

          source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement arrValName arrGoName arrExprType
          elemType = source.elementType

          inputType = fromMaybe elemType requestedElement
          input = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType
          callbackRetType = case mbFnArityInfo of
            Just info -> info.fRet
            Nothing -> case capturedType of
              TypeFunc expected ret | Array.length expected == callbackArity -> ret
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
          -- A seed literal of one constructor of a sum type (e.g. `GoVar root` for `GoExpr`)
          -- must widen to `TypeValue` when the callback returns a different constructor or `TypeValue`.
          accType =
            if initExprType == callbackRetType then initExprType
            else if workerAccHint == Just callbackRetType && isCoercibleAcc callbackRetType then callbackRetType
            else if isScalarAcc initExprType && callbackRetType == TypeValue then initExprType
            else TypeValue
          initAccExpr =
            if accType == TypeValue then boxGoExpr codegenStateRef modNameStr initExpr initExprType
            else coerceGoExpr codegenStateRef modNameStr initExpr initExprType accType
          call = callCallback [ GoVar resGoName, input ] [ accType, inputType ]
          nextAccExpr =
            if accType == TypeValue then boxGoExpr codegenStateRef modNameStr call.expr call.exprType
            else coerceGoExpr codegenStateRef modNameStr call.expr call.exprType accType
          loopBody = GoMutate resGoName nextAccExpr

          iifeBodyStmts = capturedCallback <>
            [ GoAssign resGoName initAccExpr
            , source.assignment
            , GoForRange ("_, " <> vName <> " := range " <> source.target) [ loopBody ]
            ]
          foldExpr = GoCall (GoFuncLit []
            (Array.cons (GoAssign arrValName arrExpr) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts))
            (GoVar resGoName) accType) []
        in
          { stmts: accArgs.stmts, expr: foldExpr, exprType: accType, nextId: accArgs.nextId }

      FoldrArray ->
        let
          initExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
          initExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)
          arrExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
          arrExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 2)

          source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement arrValName arrGoName arrExprType
          elemType = source.elementType
          inputType = fromMaybe elemType requestedElement
          input = coerceGoExpr codegenStateRef modNameStr (rawGo (source.target <> "[" <> iName <> "]")) elemType inputType
          callbackRetType = case mbFnArityInfo of
            Just info -> info.fRet
            Nothing -> case capturedType of
              TypeFunc expected ret | Array.length expected == callbackArity -> ret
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
          accType =
            if initExprType == callbackRetType then initExprType
            else if workerAccHint == Just callbackRetType && isCoercibleAcc callbackRetType then callbackRetType
            else if isScalarAcc initExprType && callbackRetType == TypeValue then initExprType
            else TypeValue
          initAccExpr =
            if accType == TypeValue then boxGoExpr codegenStateRef modNameStr initExpr initExprType
            else coerceGoExpr codegenStateRef modNameStr initExpr initExprType accType
          call = callCallback [ input, GoVar resGoName ] [ inputType, accType ]
          nextAccExpr =
            if accType == TypeValue then boxGoExpr codegenStateRef modNameStr call.expr call.exprType
            else coerceGoExpr codegenStateRef modNameStr call.expr call.exprType accType
          loopBody = GoMutate resGoName nextAccExpr

          iifeBodyStmts = capturedCallback <>
            [ GoAssign resGoName initAccExpr
            , source.assignment
            , GoForRange (iName <> " := len(" <> source.target <> ") - 1; " <> iName <> " >= 0; " <> iName <> "--") [ loopBody ]
            ]
          foldExpr = GoCall (GoFuncLit []
            (Array.cons (GoAssign arrValName arrExpr) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts))
            (GoVar resGoName) accType) []
        in
          { stmts: accArgs.stmts, expr: foldExpr, exprType: accType, nextId: accArgs.nextId }

      FilterArray ->
        let
          arrExprRaw = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
          arrExprType = fromMaybe TypeValue (Array.index accArgs.exprTypes 1)

          source = borrowedArraySourceWith (recordUnboxerFor context) requestedElement arrValName arrGoName arrExprType
          elemType = source.elementType

          resultElement = fromMaybe elemType requestedElement
          value = coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType resultElement
          call = callCallback [ value ] [ resultElement ]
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

          iifeBodyStmts = capturedCallback <>
            if arrExprType == TypeValue && requestedElement == Just TypeInt64 then
              let
                arr32 = arrGoName <> "_i32"
                ok32 = arrGoName <> "_ok32"
                v32 = vName <> "_i32"
                arr64 = arrGoName <> "_i64"
                ok64 = arrGoName <> "_ok64"
                arrBox = arrGoName <> "_box"
                vBox = vName <> "_box"
              in
                [ GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr resultElement), rawGo "0" ])
                , GoIfElse (rawGo (arr32 <> ", " <> ok32 <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> ok32))
                    [ GoForRange ("_, " <> v32 <> " := range " <> arr32)
                        [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32 ])
                        , mkFilterBody arr32
                        ]
                    ]
                    [ GoIfElse (rawGo (arr64 <> ", " <> ok64 <> " := gopurs_runtime.BorrowInt64Slice(" <> arrValName <> "); " <> ok64))
                        [ GoForRange ("_, " <> vName <> " := range " <> arr64)
                            [ mkFilterBody arr64 ]
                        ]
                        [ GoAssign arrBox (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ])
                        , GoForRange ("_, " <> vBox <> " := range " <> arrBox)
                            [ GoAssign vName (GoSelector (GoVar vBox) "IntVal")
                            , mkFilterBody arrBox
                            ]
                        ]
                    ]
                ]
            else
              [ source.assignment
              , GoAssign resGoName (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr resultElement), rawGo "0" ])
              , GoForRange ("_, " <> vName <> " := range " <> source.target) [ mkFilterBody source.target ]
              ]
          filterExpr = GoCall (GoFuncLit [] (Array.cons (GoAssign arrValName arrExprRaw) (Array.cons (GoMutate "_" (GoVar arrValName)) iifeBodyStmts)) (GoVar resGoName) (TypeNativeArray resultElement)) []
          freshFilterExpr = if resultElement == TypeValue && Array.length args == 2 then GoFreshFilterArray filterExpr else filterExpr
        in
          { stmts: accArgs.stmts, expr: freshFilterExpr, exprType: TypeNativeArray resultElement, nextId: accArgs.nextId }

      BindArray ->
        emitBindDefault translate context nextId args

canUnboxCurriedFold :: ExprContext -> Array TcoExpr -> Boolean
canUnboxCurriedFold context args = case args of
  [ cb, seed, arr ] ->
    let
      isLambda = case unwrapTcoExpr cb of
        Abs _ _ -> true
        _ -> false
      hasDirectWorker = case Callback.worker context 2 cb of
        Just info -> case info.fArgs of
          [ accTy, _ ] -> accTy == info.fRet && accTy /= TypeValue
          _ -> false
        Nothing -> false
      scalarSeed = (case unwrapTcoExpr seed of
        Lit (LitInt _) -> true
        Lit (LitNumber _) -> true
        Lit (LitBoolean _) -> true
        Lit (LitString _) -> true
        Lit (LitRecord _) -> true
        Lit (LitArray _) -> true
        _ -> false) || scalarGoTypeOf context (getExprType seed) /= Nothing || case getExprType seed of
          Array _ -> true
          _ -> false
      scalarArr = scalarArrayElement context arr /= Nothing
      nativeRecordArr = case getExprType arr of
        Array element -> case exprTypeToGoType context.metadata.sharedRecords context.metadata.pointerAdtPaths context.metadata.enumAdts context.metadata.elidedCtors context.modNameStr element of
          TypeRecord _ -> true
          TypeStructPointer _ -> true
          _ -> false
        _ -> false
    in hasDirectWorker || (isLambda && (scalarSeed || scalarArr || nativeRecordArr))
  _ -> false

unwrapTcoExprExpr :: TcoExpr -> TcoExpr
unwrapTcoExprExpr expr@(TcoExpr _ syntax) = case syntax of
  Typed _ inner -> unwrapTcoExprExpr inner
  _ -> expr

scalarGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
scalarGoTypeOf { metadata, modNameStr } element =
  let scalar = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr element
  in case scalar of
    TypeInt64 -> Just scalar
    TypeFloat64 -> Just scalar
    TypeString -> Just scalar
    TypeBool -> Just scalar
    _ -> Nothing

-- Scalar views are read-only: remove only an explicit Int-array copy and
-- normalize each selected element when producing the fresh result buffer.
scalarArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
scalarArrayElement context expression = case getExprType expression of
  Array element -> scalarGoTypeOf context element
  _ -> Nothing

recordUnboxerFor :: ExprContext -> Array (Tuple String GoType) -> Maybe GoExpr
recordUnboxerFor { codegenStateRef, modNameStr } fields =
  if canBoxTypedRecord fields then Just (registerRecordUnboxer codegenStateRef modNameStr fields)
  else Nothing

typedRecordGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
typedRecordGoTypeOf { metadata, modNameStr } element =
  case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr element of
    ty@(TypeRecord fields) | canBoxTypedRecord fields -> Just ty
    _ -> Nothing

typedRecordArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
typedRecordArrayElement context expression = case getExprType expression of
  Array element -> typedRecordGoTypeOf context element
  _ -> Nothing

-- Require the resolved intrinsic, concrete scalar callback, and a fresh
-- filter array source that actually needs normalizeFreshIntArrayRoundtrip.
-- Other Array Int folds safely use the unboxed emitInlineFoldLambda path.
isIntArrayFold :: TcoExpr -> Array TcoExpr -> Boolean
isIntArrayFold fn args = case unwrapTcoExpr fn, args of
  Var (Qualified (Just (ModuleName "Data.Foldable")) (Ident "foldlArray")), [ callback, seed, arr ] ->
    case extractFuncType callback, unwrapTcoExpr seed of
      Just { fArgs: [ Int, Int ], fRet: Int }, Lit (LitInt _) -> isFilterSource arr
      _, _ -> false
  _, _ -> false
  where
  isFilterSource e = case unwrapTcoExpr e of
    App f _ -> isFilterTarget f
    UncurriedApp f _ -> isFilterTarget f
    _ -> false
  isFilterTarget f = case unwrapTcoExpr f of
    Var (Qualified (Just (ModuleName "Data.Array")) (Ident n)) -> n == "filter" || n == "filterImpl"
    Syn.TypeApp inner _ -> isFilterTarget inner
    _ -> false

normalizeFreshIntArrayRoundtrip :: String -> GoExpr -> GoExpr
normalizeFreshIntArrayRoundtrip suffix expr = case expr of
  GoBoxIntArray (GoUnboxIntArray (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoFreshFilterArray filtered ])) ->
    let
      sourceName = "source_int_array_" <> suffix
      itemsName = "items_int_array_" <> suffix
      indexName = "i_int_array_" <> suffix
      valueName = "v_int_array_" <> suffix
      source = GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ filtered ]
      -- The source runs once, before these IIFE-local names enter scope. The
      -- filter's make/append owns this buffer; do not search through variables,
      -- calls or storage for a marker. Normalize every Value before the fold
      -- to preserve IntVal/tag/pointer semantics of the two original copies.
      body = GoBlock
        [ GoAssign itemsName (GoCall (rawGo "(*[]gopurs_runtime.Value)") [ GoSelector (GoVar sourceName) "UnsafePtr" ])
        , GoForRange (indexName <> ", " <> valueName <> " := range *" <> itemsName)
            [ GoMutate ("(*" <> itemsName <> ")[" <> indexName <> "]")
                (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector (GoVar valueName) "IntVal" ])
            ]
        , GoReturn (GoVar sourceName)
        ]
    in
      GoIIFE sourceName source body
  _ -> expr

lookupPointerAdtInfo :: PointerAdtPaths -> String -> Maybe { ctorName :: String, arity :: Int, sharedPairs :: Array (Array ExprType) }
lookupPointerAdtInfo ptrPaths fullName = case Map.lookup fullName ptrPaths of
  Just info -> Just info
  Nothing -> Map.lookup (fullName <> "$Dict") ptrPaths

isWholePointerAdt :: PointerAdtPaths -> StructPointer -> Boolean
isWholePointerAdt ptrPaths ptr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info ->
    String.stripSuffix (Pattern ("_" <> info.ctorName)) ptr.structName /= Nothing
      || ptr.structName == ("Constructor_" <> info.ctorName)
  Nothing -> false

isNullaryPointerAdtSeed
  :: PointerAdtPaths
  -> Map.Map String { vars :: Array String, fields :: Array ExprType }
  -> String
  -> StructPointer
  -> TcoExpr
  -> Boolean
isNullaryPointerAdtSeed ptrPaths ctorTypes modNameStr ptr seedExpr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info -> case unwrapTcoExpr seedExpr of
    CtorSaturated _ _ _ (Ident ctorName) [] -> ctorName /= info.ctorName
    Var (Qualified mbMod (Ident ctorName)) | ctorName /= info.ctorName ->
      let
        modKey = case mbMod of
          Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
          Nothing -> modNameStr
      in case Map.lookup (modKey <> "." <> ctorName) ctorTypes of
        Just ctorInfo -> Array.null ctorInfo.fields
        Nothing -> false
    _ -> false
  Nothing -> false

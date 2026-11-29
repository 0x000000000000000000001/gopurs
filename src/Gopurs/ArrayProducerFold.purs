module Gopurs.ArrayProducerFold (emit, onlyCurried) where

import Prelude

import Control.Alternative (guard)
import Control.Monad.State (evalState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.ArrayIndexedFold (readOnlyScalar, scalarType)
import Gopurs.ArrayOps as ArrayOps
import Gopurs.ArraySort as ArraySort
import Gopurs.IndexedAddLanes as IndexedAddLanes
import Gopurs.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.CallArguments as CallArguments
import Gopurs.ClosedIndexedFolds (closedPrimitiveCallback, validDescriptor)
import Gopurs.CodegenState (ArrayFoldDescriptor)
import Gopurs.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (coerceGoExpr)
import Gopurs.ImmediateApplications.Scope (freshen, maximumLevel)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.Codegen.Tco as Tco
import PureScript.Backend.Optimizer.CoreFn (ExprType(Array, Boolean, Int), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..))

data ProducerPlan
  = ConcatPlan (Array TcoExpr)
  | MapPlan (Array TcoExpr)
  | FilterPlan (Array TcoExpr)
  | SortPlan (Array TcoExpr)
  | EnumFromToPlan TcoExpr TcoExpr
  | UnfoldrPlan String ArrayOps.UnfoldStepPlan TcoExpr
  | MapMaybePlan String ArrayOps.MapMaybePlan TcoExpr
  | ConcatManyPlan TcoExpr

data SourceKind
  = SrcInt32
  | SrcInt64
  | SrcValue

-- Only an immediate producer is removed. Callbacks are primitive scalar
-- lambdas; unknown calls and shared produced arrays keep their original path.
-- Input buffers are read without mutation or ownership claims.
emit :: TranslateExpr -> ExprContext -> Int -> ArrayFoldDescriptor -> TcoExpr -> Maybe ExprResult
emit translate context nextId descriptor producer = do
  guard (Array.null context.recVars && validDescriptor descriptor)
  guard (getExprType producer == Array Int)
  plan <- recognizeProducer producer
  let
    planArgs = case plan of
      ConcatPlan args -> args
      MapPlan args -> args
      FilterPlan args -> args
      SortPlan args -> args
      EnumFromToPlan fromArg toArg -> [ fromArg, toArg ]
      UnfoldrPlan _ _ initArg -> [ initArg ]
      MapMaybePlan _ _ arrArg -> [ arrArg ]
      ConcatManyPlan xssArg -> [ xssArg ]
    -- Imported levels are alpha-renamed independently for every insertion.
    -- The closed callback has no free references to reinterpret in this module.
    start = max (maximumLevel (neutral producer)) (maximumLevel descriptor.callback) + nextId + 1
    foldedCallback = Tco.analyze [] (evalState (freshen descriptor.callback) start)
    nativeLambda expectedExpr expectedGo currentId callback = case unwrapTcoExpr callback of
      Abs parameters callbackBody ->
        let
          grouped = collectCurriedAbs parameters callbackBody
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) (NEA.toArray grouped.args)
          callbackContext = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just expectedExpr, mbExpectedGoType = Just expectedGo }
          result = translate callbackContext currentId grouped.body
        in { stmts: StmtEmpty, expr: GoFuncLit params (flattenStmts result.stmts) (coerceGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType expectedGo) expectedGo
           , exprType: TypeFunc (map (const TypeInt64) params) expectedGo, nextId: result.nextId }
      _ -> { stmts: StmtEmpty, expr: rawGo "nil", exprType: TypeValue, nextId: currentId }
    -- An adjacent callback is captured before its input. Concat captures
    -- both input expressions before either source buffer is inspected.
    captured = CallArguments.capture { prefix: "arrayProducer_arg_", markUsed: false }
      (\index currentId argument -> case plan, index of
        MapPlan _, 0 -> nativeLambda Int TypeInt64 currentId argument
        FilterPlan _, 0 -> nativeLambda Boolean TypeBool currentId argument
        _, _ -> translate (childContext context Nothing) currentId argument) nextId planArgs
    folding = nativeLambda Int TypeInt64 captured.nextId foldedCallback
    contributionInfo = IndexedAddLanes.extractContribution foldedCallback
    contribLambda = case contributionInfo of
      Just info ->
        let
          params = map (\(Tuple name level) -> Tuple (localId name level) TypeInt64) [ info.index, info.value ]
          cbCtx = context
            { depth = context.depth + 1, bound = bindParameters params context.bound
            , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
            , mbExpectedExprType = Just Int, mbExpectedGoType = Just TypeInt64 }
          res = translate cbCtx folding.nextId info.body
        in Just { expr: GoFuncLit params (flattenStmts res.stmts) (integer res.expr res.exprType) TypeInt64, nextId: res.nextId }
      Nothing -> Nothing
    nextAfterContrib = case contribLambda of
      Just c -> c.nextId
      Nothing -> folding.nextId
    suffix = show nextAfterContrib
    variable label = "arrayProducer_" <> label <> "_" <> suffix
    callbackName = variable "fold"
    contribName = variable "contrib"
    resultName = variable "result"
    indexName = variable "index"
    outIndexName = variable "outIndex"
    itemName = variable "item"
    valueName = variable "value"
    offsetName = variable "offset"
    arg index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    argName index = case arg index of
      GoVar name -> name
      _ -> ""
    elemInt64 expr = case _ of
      SrcInt32 -> GoCall (GoVar "int64") [ expr ]
      SrcInt64 -> expr
      SrcValue -> integer expr TypeValue
    elemInt32 expr = case _ of
      SrcInt32 -> expr
      SrcInt64 -> GoCall (GoVar "int32") [ expr ]
      SrcValue -> GoCall (GoVar "int32") [ integer expr TypeValue ]
    inlineContrib32 kind = do
      info <- contributionInfo
      let valMags = case kind of
            SrcInt32 -> Map.singleton (snd info.value) 31
            _ -> Map.empty
      -- Probe once to check static int32 safety before returning the lane builder.
      _ <- IndexedAddLanes.inlineInt32Expr valMags
        (Map.fromFoldable [ Tuple (snd info.index) (GoVar "__i"), Tuple (snd info.value) (GoVar "__v") ])
        info.body
      pure \i value ->
        let idx32 = GoCall (GoVar "int32") [ i ]
            val32 = elemInt32 value kind
        in fromMaybe (rawGo "int32(0)")
          (IndexedAddLanes.inlineInt32Expr valMags
            (Map.fromFoldable [ Tuple (snd info.index) idx32, Tuple (snd info.value) val32 ])
            info.body)
    inlineMappedContrib32 mapper kind = do
      info <- contributionInfo
      guard (IndexedAddLanes.countLocalUses (snd info.value) info.body <= 1)
      mapArgLevel <- case unwrapTcoExpr mapper of
        Abs mapArgs mapBody ->
          let grouped = collectCurriedAbs mapArgs mapBody
          in case NEA.toArray grouped.args of
            [ Tuple _ lvl ] | IndexedAddLanes.countLocalUses lvl grouped.body <= 1 ->
              Just { lvl, body: grouped.body }
            _ -> Nothing
        _ -> Nothing
      let inputMags = case kind of
            SrcInt32 -> Map.singleton mapArgLevel.lvl 31
            _ -> Map.empty
      -- IndexedAddLanes.eligible proves mapper normalizes its result into signed int32.
      mappedProbe <- IndexedAddLanes.inlineInt32Expr inputMags
        (Map.singleton mapArgLevel.lvl (GoVar "__v"))
        mapArgLevel.body
      _ <- IndexedAddLanes.inlineInt32Expr (Map.singleton (snd info.value) 31)
        (Map.fromFoldable [ Tuple (snd info.index) (GoVar "__i"), Tuple (snd info.value) mappedProbe ])
        info.body
      pure \i value ->
        let idx32 = GoCall (GoVar "int32") [ i ]
            val32 = elemInt32 value kind
            mapped32 = fromMaybe (rawGo "int32(0)")
              (IndexedAddLanes.inlineInt32Expr inputMags (Map.singleton mapArgLevel.lvl val32) mapArgLevel.body)
        in fromMaybe (rawGo "int32(0)")
          (IndexedAddLanes.inlineInt32Expr (Map.singleton (snd info.value) 31)
            (Map.fromFoldable [ Tuple (snd info.index) idx32, Tuple (snd info.value) mapped32 ])
            info.body)
    withIntSource index render =
      let
        inputName = argName index
        baseName = variable ("source" <> show index)
      in case argType index of
        TypeNativeArray TypeInt64 ->
          [ GoAssign baseName (GoVar inputName) ] <> render { target: baseName, kind: SrcInt64 }
        TypeNativeArray _ ->
          [ GoAssign baseName (GoVar inputName) ] <> render { target: baseName, kind: SrcValue }
        _ ->
          [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeInt32Array"))
              ([ GoAssign (baseName <> "_i32") (rawGo ("*(*[]int32)(" <> inputName <> ".UnsafePtr)")) ]
                <> render { target: baseName <> "_i32", kind: SrcInt32 })
              [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeIntArray"))
                  ([ GoAssign (baseName <> "_i") (rawGo ("*(*[]int64)(" <> inputName <> ".UnsafePtr)")) ]
                    <> render { target: baseName <> "_i", kind: SrcInt64 })
                  ([ GoAssign (baseName <> "_v") (rawGo ("*(*[]gopurs_runtime.Value)(" <> inputName <> ".UnsafePtr)")) ]
                    <> render { target: baseName <> "_v", kind: SrcValue })
              ]
          ]
    isMapped = case plan of
      MapPlan _ -> true
      _ -> false
    loop sourceInfo offset = GoForRange (indexName <> ", " <> valueName <> " := range " <> sourceInfo.target)
      [ GoMutate resultName (GoCall (GoVar callbackName)
          [ GoCall (GoVar "int64") [ GoBinOp "+" offset (GoVar indexName) ]
          , GoVar resultName
          , if isMapped then GoCall (arg 0) [ elemInt64 (GoVar valueName) sourceInfo.kind ]
            else elemInt64 (GoVar valueName) sourceInfo.kind
          ]) ]
    mappedLoop sourceInfo = case plan, Array.head planArgs, contribLambda of
      MapPlan _, Just mapper, Just _ | IndexedAddLanes.eligible mapper foldedCallback ->
        case inlineMappedContrib32 mapper sourceInfo.kind of
          Just step32 ->
            [ IndexedAddLanes.emitContribution32 { source: sourceInfo.target, prefix: variable "lane", result: resultName, offset: Nothing }
                step32 (loop sourceInfo (GoInt 0)) ]
          Nothing ->
            [ IndexedAddLanes.emitContribution { source: sourceInfo.target, prefix: variable "lane", result: resultName, offset: Nothing }
                (\i value -> GoCall (GoVar contribName)
                  [ GoCall (GoVar "int64") [ i ], GoCall (arg 0) [ elemInt64 value sourceInfo.kind ] ])
                (loop sourceInfo (GoInt 0)) ]
      _, _, _ -> [ loop sourceInfo (GoInt 0) ]
    concatLoop sourceInfo label offsetOpt fallbackOffset = case contribLambda of
      Just _ -> case inlineContrib32 sourceInfo.kind of
        Just step32 ->
          [ IndexedAddLanes.emitContribution32 { source: sourceInfo.target, prefix: variable label, result: resultName, offset: offsetOpt }
              step32 (loop sourceInfo fallbackOffset) ]
        Nothing ->
          [ IndexedAddLanes.emitContribution { source: sourceInfo.target, prefix: variable label, result: resultName, offset: offsetOpt }
              (\i value -> GoCall (GoVar contribName)
                [ GoCall (GoVar "int64") [ i ], elemInt64 value sourceInfo.kind ])
              (loop sourceInfo fallbackOffset) ]
      Nothing -> [ loop sourceInfo fallbackOffset ]
    filterBody sourceInfo = case contribLambda of
      Just _ ->
        [ GoAssign outIndexName (rawGo "int64(0)")
        , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
            [ GoAssign itemName (elemInt64 (GoVar valueName) sourceInfo.kind)
            , GoIfElse (GoCall (arg 0) [ GoVar itemName ])
                [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar contribName) [ GoVar outIndexName, GoVar itemName ]))
                , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
                ] []
            ]
        , GoIfElse (GoBinOp ">" (GoVar outIndexName) (rawGo "int64(0)"))
            [ GoMutate resultName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar resultName ] ]) ] []
        ]
      Nothing ->
        [ GoAssign outIndexName (rawGo "int64(0)")
        , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
            [ GoAssign itemName (elemInt64 (GoVar valueName) sourceInfo.kind)
            , GoIfElse (GoCall (arg 0) [ GoVar itemName ])
                [ GoMutate resultName (GoCall (GoVar callbackName) [ GoVar outIndexName, GoVar resultName, GoVar itemName ])
                , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
                ] []
            ]
        ]
    slicesSort = GoRaw { text: "slices.Sort", imports: [ "slices" ] }
    foldSortedSlice target kind = case contribLambda of
      Just _ -> case inlineContrib32 kind of
        Just step32 ->
          [ IndexedAddLanes.emitContribution32 { source: target, prefix: variable "sortLane", result: resultName, offset: Nothing }
              step32 (loop { target, kind } (GoInt 0)) ]
        Nothing ->
          [ IndexedAddLanes.emitContribution { source: target, prefix: variable "sortLane", result: resultName, offset: Nothing }
              (\i value -> GoCall (GoVar contribName)
                [ GoCall (GoVar "int64") [ i ], elemInt64 value kind ])
              (loop { target, kind } (GoInt 0)) ]
      Nothing -> [ loop { target, kind } (GoInt 0) ]
    sortLoop sourceInfo =
      let
        nName = variable "sortN"
        prevName = variable "sortPrev"
        curName = variable "sortCur"
        monoName = variable "sortMono"
        outName = variable "sortOut"
        iName = variable "sortI"
        vName = variable "sortV"
        lastName = variable "sortLast"
        elemGoType = case sourceInfo.kind of
          SrcInt32 -> "[]int32"
          _ -> "[]int64"
        outKind = case sourceInfo.kind of
          SrcInt32 -> SrcInt32
          _ -> SrcInt64
        copyToOut = case sourceInfo.kind of
          SrcValue ->
            [ GoForRange (iName <> ", " <> vName <> " := range " <> sourceInfo.target)
                [ GoMutate (outName <> "[" <> iName <> "]") (elemInt64 (GoVar vName) SrcValue) ]
            ]
          _ -> [ GoCall (GoVar "copy") [ GoVar outName, rawGo sourceInfo.target ] ]
        allocSortAndFold =
          [ GoAssign outName (GoCall (GoVar "make") [ rawGo elemGoType, GoVar nName ]) ]
            <> copyToOut
            <> [ GoCall slicesSort [ GoVar outName ] ]
            <> foldSortedSlice outName outKind
        foldReversedScalar =
          GoBlock
            [ GoAssign lastName (GoBinOp "-" (GoVar nName) (GoInt 1))
            , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++")
                [ GoMutate resultName (GoCall (GoVar callbackName)
                    [ GoCall (GoVar "int64") [ GoVar iName ]
                    , GoVar resultName
                    , elemInt64 (GoIndex (rawGo sourceInfo.target) (GoBinOp "-" (GoVar lastName) (GoVar iName))) sourceInfo.kind
                    ]) ]
            ]
        foldReversedSlice = case contribLambda of
          Just _ -> case inlineContrib32 sourceInfo.kind of
            Just step32 ->
              [ IndexedAddLanes.emitContributionReverse32 { source: sourceInfo.target, prefix: variable "sortRevLane", result: resultName }
                  step32 foldReversedScalar ]
            Nothing ->
              [ IndexedAddLanes.emitContributionReverse { source: sourceInfo.target, prefix: variable "sortRevLane", result: resultName }
                  (\i value -> GoCall (GoVar contribName)
                    [ GoCall (GoVar "int64") [ i ], elemInt64 value sourceInfo.kind ])
                  foldReversedScalar ]
          Nothing -> [ foldReversedScalar ]
        readAt idx = case sourceInfo.kind of
          SrcValue -> GoSelector (GoIndex (rawGo sourceInfo.target) idx) "IntVal"
          _ -> GoIndex (rawGo sourceInfo.target) idx
        curExpr = case sourceInfo.kind of
          SrcValue -> GoSelector (GoVar curName) "IntVal"
          _ -> GoVar curName
        descBranch = case sourceInfo.kind of
          SrcInt32 ->
            [ GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") "IsNonIncreasingInt32") [ rawGo sourceInfo.target ])
                foldReversedSlice
                allocSortAndFold
            ]
          _ ->
            [ GoAssign monoName (rawGo "true")
            , GoForRange ("_, " <> curName <> " := range " <> sourceInfo.target <> "[2:]")
                [ GoIfElse (GoBinOp ">" curExpr (GoVar prevName))
                    [ GoMutate monoName (rawGo "false"), rawGo "break" ] []
                , GoMutate prevName curExpr
                ]
            , GoIfElse (GoVar monoName)
                foldReversedSlice
                allocSortAndFold
            ]
        ascBranch = case sourceInfo.kind of
          SrcInt32 ->
            [ GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") "IsNonDecreasingInt32") [ rawGo sourceInfo.target ])
                (foldSortedSlice sourceInfo.target sourceInfo.kind)
                allocSortAndFold
            ]
          _ ->
            [ GoAssign monoName (rawGo "true")
            , GoForRange ("_, " <> curName <> " := range " <> sourceInfo.target <> "[2:]")
                [ GoIfElse (GoBinOp "<" curExpr (GoVar prevName))
                    [ GoMutate monoName (rawGo "false"), rawGo "break" ] []
                , GoMutate prevName curExpr
                ]
            , GoIfElse (GoVar monoName)
                (foldSortedSlice sourceInfo.target sourceInfo.kind)
                allocSortAndFold
            ]
      in
        [ GoAssign nName (GoCall (GoVar "len") [ rawGo sourceInfo.target ])
        , GoIfElse (GoBinOp "<" (GoVar nName) (GoInt 2))
            (foldSortedSlice sourceInfo.target sourceInfo.kind)
            [ GoAssign prevName (readAt (GoInt 1))
            , GoIfElse (GoBinOp "<" (GoVar prevName) (readAt (GoInt 0)))
                descBranch
                ascBranch
            ]
        ]
    usesContrib = case contribLambda, plan of
      Just _, ConcatPlan _ -> true
      Just _, FilterPlan _ -> true
      Just _, SortPlan _ -> true
      Just _, EnumFromToPlan _ _ -> true
      Just _, UnfoldrPlan _ _ _ -> true
      Just _, MapMaybePlan _ _ _ -> true
      Just _, ConcatManyPlan _ -> true
      Just _, MapPlan args -> case Array.head args of
        Just mapper -> IndexedAddLanes.eligible mapper foldedCallback
        Nothing -> false
      Nothing, _ -> false
    contribDecl = case contribLambda of
      Just c | usesContrib -> case plan, inlineContrib32 SrcInt64 of
        EnumFromToPlan _ _, Just _ -> []
        UnfoldrPlan _ _ _, Just _ -> []
        MapMaybePlan _ _ _, Just _ -> []
        _, _ -> [ GoAssign contribName c.expr ]
      _ -> []
    foldDecl = case plan, contribLambda of
      FilterPlan _, Just _ -> []
      EnumFromToPlan _ _, Just _ -> []
      UnfoldrPlan _ _ _, Just _ -> []
      MapMaybePlan _ _ _, Just _ -> []
      _, _ -> [ GoAssign callbackName folding.expr ]
    leftLengthExpr = case argType 0 of
      TypeNativeArray _ -> GoCall (GoVar "len") [ GoVar (argName 0) ]
      _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar (argName 0) ]
    yieldStep elemExpr = case inlineContrib32 SrcInt64 of
      Just step32 ->
        [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar "int64") [ step32 (GoVar outIndexName) elemExpr ]))
        , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
        ]
      Nothing -> case contribLambda of
        Just _ ->
          [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar contribName) [ GoVar outIndexName, elemExpr ]))
          , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
          ]
        Nothing ->
          [ GoMutate resultName (GoCall (GoVar callbackName) [ GoVar outIndexName, GoVar resultName, elemExpr ])
          , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
          ]
    wrapContrib = case contribLambda of
      Just _ ->
        [ GoIfElse (GoBinOp ">" (GoVar outIndexName) (rawGo "int64(0)"))
            [ GoMutate resultName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar resultName ] ]) ] []
        ]
      Nothing -> []
    enumFromToStmts =
      let
        fromName = variable "from"
        toName = variable "to"
        curName = variable "cur"
      in
        [ GoAssign fromName (integer (arg 0) (argType 0))
        , GoAssign toName (integer (arg 1) (argType 1))
        , GoAssign outIndexName (rawGo "int64(0)")
        , GoIfElse (GoBinOp "<=" (GoVar fromName) (GoVar toName))
            [ GoForRange (curName <> " := " <> fromName <> "; " <> curName <> " <= " <> toName <> "; " <> curName <> "++")
                (yieldStep (GoVar curName))
            ]
            [ GoForRange (curName <> " := " <> fromName <> "; " <> curName <> " >= " <> toName <> "; " <> curName <> "--")
                (yieldStep (GoVar curName))
            ]
        ] <> wrapContrib
    emitUnfoldFold ctx nid stateName stateGoTy = case _ of
      ArrayOps.USStop -> { stmts: [ rawGo "break" ], nextId: nid }
      ArrayOps.USYield elemExpr nextExpr ->
        let rE = translate (childContext ctx Nothing) nid elemExpr
            rN = translate (childContext ctx Nothing) rE.nextId nextExpr
            eVal = integer rE.expr rE.exprType
            nVal = coerceGoExpr context.codegenStateRef context.modNameStr rN.expr rN.exprType stateGoTy
        in { stmts: flattenStmts rE.stmts <> flattenStmts rN.stmts <> yieldStep eVal <> [ GoMutate stateName nVal ]
           , nextId: rN.nextId
           }
      ArrayOps.USYieldLast elemExpr ->
        let rE = translate (childContext ctx Nothing) nid elemExpr
            eVal = integer rE.expr rE.exprType
        in { stmts: flattenStmts rE.stmts <> yieldStep eVal <> [ rawGo "break" ]
           , nextId: rE.nextId
           }
      ArrayOps.USFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId: nid }
      ArrayOps.USLet ident lvl val bodyExpr ->
        let r = translate (childContext ctx Nothing) nid val
            origKey = localId ident lvl
            vName = origKey <> "_apuf_" <> show r.nextId
            bound' = Map.insert origKey { name: vName, goType: r.exprType } ctx.bound
            rest = emitUnfoldFold (ctx { bound = bound' }) (r.nextId + 1) stateName stateGoTy bodyExpr
        in { stmts: flattenStmts r.stmts <> [ GoAssign vName r.expr ] <> rest.stmts, nextId: rest.nextId }
      ArrayOps.USBranch branches def ->
        let
          buildChain idx curNid = case Array.index branches idx of
            Nothing -> emitUnfoldFold ctx curNid stateName stateGoTy def
            Just (Tuple cond bodyExpr) ->
              let tc = translate (childContext ctx Nothing) curNid cond
                  tb = emitUnfoldFold ctx tc.nextId stateName stateGoTy bodyExpr
                  elseRes = buildChain (idx + 1) tb.nextId
              in { stmts: flattenStmts tc.stmts <>
                    [ GoIfElse (coerceGoExpr context.codegenStateRef context.modNameStr tc.expr tc.exprType TypeBool) tb.stmts elseRes.stmts ]
                 , nextId: elseRes.nextId
                 }
        in buildChain 0 nid
    emitMapMaybeFold ctx nid tag = case _ of
      ArrayOps.MMNothing -> { stmts: [], nextId: nid }
      ArrayOps.MMJust val ->
        let r = translate (childContext ctx Nothing) nid val
            eVal = integer r.expr r.exprType
        in { stmts: flattenStmts r.stmts <> yieldStep eVal, nextId: r.nextId }
      ArrayOps.MMFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId: nid }
      ArrayOps.MMLet ident lvl val bodyExpr ->
        let r = translate (childContext ctx Nothing) nid val
            origKey = localId ident lvl
            vName = origKey <> "_apmm_" <> tag <> "_" <> show r.nextId
            bound' = Map.insert origKey { name: vName, goType: r.exprType } ctx.bound
            rest = emitMapMaybeFold (ctx { bound = bound' }) (r.nextId + 1) tag bodyExpr
        in { stmts: flattenStmts r.stmts <> [ GoAssign vName r.expr ] <> rest.stmts, nextId: rest.nextId }
      ArrayOps.MMBranch branches def ->
        let
          buildChain idx curNid = case Array.index branches idx of
            Nothing -> emitMapMaybeFold ctx curNid tag def
            Just (Tuple cond bodyExpr) ->
              let tc = translate (childContext ctx Nothing) curNid cond
                  tb = emitMapMaybeFold ctx tc.nextId tag bodyExpr
                  elseRes = buildChain (idx + 1) tb.nextId
              in { stmts: flattenStmts tc.stmts <>
                    [ GoIfElse (coerceGoExpr context.codegenStateRef context.modNameStr tc.expr tc.exprType TypeBool) tb.stmts elseRes.stmts ]
                 , nextId: elseRes.nextId
                 }
        in buildChain 0 nid
    concatManyStmts =
      let
        outerName = variable "outer"
        subName = variable "sub"
        sub32 = variable "sub32"
        sub64 = variable "sub64"
        subVal = variable "subVal"
        outerExpr = case argType 0 of
          TypeNativeArray TypeValue -> arg 0
          _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ arg 0 ]
      in
        [ GoAssign offsetName (GoInt 0)
        , GoAssign outerName outerExpr
        , GoForRange ("_, " <> subName <> " := range " <> outerName)
            [ GoIfElse (rawGo (subName <> ".UnsafePtr == nil")) [ rawGo "continue" ] []
            , GoIfElse (rawGo (subName <> ".Type == gopurs_runtime.TypeInt32Array"))
                ([ GoAssign sub32 (rawGo ("*(*[]int32)(" <> subName <> ".UnsafePtr)")) ]
                  <> concatLoop { target: sub32, kind: SrcInt32 } "laneM32" (Just (GoVar offsetName)) (GoVar offsetName)
                  <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar sub32 ])) ])
                [ GoIfElse (rawGo (subName <> ".Type == gopurs_runtime.TypeIntArray"))
                    ([ GoAssign sub64 (rawGo ("*(*[]int64)(" <> subName <> ".UnsafePtr)")) ]
                      <> concatLoop { target: sub64, kind: SrcInt64 } "laneM64" (Just (GoVar offsetName)) (GoVar offsetName)
                      <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar sub64 ])) ])
                    ([ GoAssign subVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar subName ]) ]
                      <> concatLoop { target: subVal, kind: SrcValue } "laneMV" (Just (GoVar offsetName)) (GoVar offsetName)
                      <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar subVal ])) ])
                ]
            ]
        ]
    Tuple loopStmts finalNextId = case plan of
      MapPlan _ -> Tuple (withIntSource 1 mappedLoop) (nextAfterContrib + 1)
      FilterPlan _ -> Tuple (withIntSource 1 filterBody) (nextAfterContrib + 1)
      SortPlan _ -> Tuple (withIntSource 0 sortLoop) (nextAfterContrib + 1)
      ConcatPlan _ -> Tuple
        ([ GoAssign offsetName leftLengthExpr ]
          <> withIntSource 0 (\src -> concatLoop src "laneL" Nothing (GoInt 0))
          <> withIntSource 1 (\src -> concatLoop src "laneR" (Just (GoVar offsetName)) (GoVar offsetName)))
        (nextAfterContrib + 1)
      EnumFromToPlan _ _ -> Tuple enumFromToStmts (nextAfterContrib + 1)
      UnfoldrPlan paramKey stepPlan _ ->
        let
          stateName = variable "ufState"
          stateGoTy = argType 0
          bodyBound = Map.insert paramKey { name: stateName, goType: stateGoTy } context.bound
          emitted = emitUnfoldFold (context { bound = bodyBound }) (nextAfterContrib + 1) stateName stateGoTy stepPlan
        in Tuple
          ([ GoAssign stateName (arg 0)
           , GoAssign outIndexName (rawGo "int64(0)")
           , GoFor (variable "ufLoop") emitted.stmts
           ] <> wrapContrib)
          emitted.nextId
      MapMaybePlan paramKey mmPlan _ ->
        let
          renderMM sourceInfo =
            let
              tag = case sourceInfo.kind of
                SrcInt32 -> "i32"
                SrcInt64 -> "i64"
                SrcValue -> "val"
              bodyBound = Map.insert paramKey { name: itemName, goType: TypeInt64 } context.bound
              emitted = emitMapMaybeFold (context { bound = bodyBound }) (nextAfterContrib + 1) tag mmPlan
            in
              [ GoAssign outIndexName (rawGo "int64(0)")
              , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
                  ([ GoAssign itemName (elemInt64 (GoVar valueName) sourceInfo.kind) ] <> emitted.stmts)
              ] <> wrapContrib
        in Tuple (withIntSource 0 renderMM) (nextAfterContrib + 64)
      ConcatManyPlan _ -> Tuple concatManyStmts (nextAfterContrib + 1)
    body = foldDecl <> contribDecl <> [ GoAssign resultName (GoCall (GoVar "int64") [ GoInt descriptor.seed ]) ] <> loopStmts
  pure { stmts: captured.stmts, expr: GoCall (GoFuncLit [] body (GoVar resultName) TypeInt64) []
       , exprType: TypeInt64, nextId: finalNextId }
  where
  integer expression from = coerceGoExpr context.codegenStateRef context.modNameStr expression from TypeInt64

recognizeProducer :: TcoExpr -> Maybe ProducerPlan
recognizeProducer producer = case unwrapTcoExpr producer of
  UncurriedApp fn args@[ predicate, _ ] -> do
    target <- qualifiedTarget fn
    guard (target.mbMod == Just (ModuleName "Data.Array") && target.name == "filterImpl")
    guard (scalarPredicate predicate)
    pure (FilterPlan args)
  UncurriedApp fn [ comparator, conversion, input ] -> do
    target <- qualifiedTarget fn
    guard (target.mbMod == Just (ModuleName "Data.Array") && target.name == "sortByImpl")
    guard (ArraySort.intComparator comparator)
    { lt, eq, gt } <- ArraySort.staticOrderingConversion conversion
    guard (lt < 0 && eq == 0 && gt > 0)
    pure (SortPlan [ input ])
  UncurriedApp fn [ _, _, _, _, stepArg, initArg ] -> do
    target <- qualifiedTarget fn
    isUnfold1 <-
      if target.mbMod == Just (ModuleName "Data.Unfoldable") && target.name == "unfoldrArrayImpl" then Just false
      else if target.mbMod == Just (ModuleName "Data.Unfoldable1") && target.name == "unfoldr1ArrayImpl" then Just true
      else Nothing
    recognizeUnfoldStep isUnfold1 stepArg initArg
  _ -> do
    guard (onlyCurried producer)
    let Tuple function spine = collectGoSpine producer
    let arguments = getGoSpineArgs spine
    case unwrapTcoExpr function, arguments of
      Accessor dict (GetProp "unfoldr"), [ stepArg, initArg ] | isNamed "Data.Unfoldable" "unfoldableArray" dict ->
        recognizeUnfoldStep false stepArg initArg
      Accessor dict (GetProp "unfoldr1"), [ stepArg, initArg ] | isNamed "Data.Unfoldable1" "unfoldable1Array" dict ->
        recognizeUnfoldStep true stepArg initArg
      _, _ -> do
        target <- qualifiedTarget function
        if target.mbMod == Just (ModuleName "Data.Semigroup") && target.name == "concatArray" then do
          guard (Array.length arguments == 2)
          pure (ConcatPlan arguments)
        else if target.mbMod == Just (ModuleName "Data.Array") && hasPrefix "concat" target.name then do
          guard (Array.length arguments == 1)
          xssArg <- Array.head arguments
          pure (ConcatManyPlan xssArg)
        else if target.mbMod == Just (ModuleName "Data.Enum") && hasPrefix "enumFromTo" target.name then
          case arguments of
            [ a, b ] -> pure (EnumFromToPlan a b)
            [ enumDict, unfoldDict, a, b ]
              | isNamed "Data.Enum" "enumInt" enumDict
              && (isNamed "Data.Unfoldable1" "unfoldable1Array" unfoldDict || isNamed "Data.Unfoldable" "unfoldableArray" unfoldDict) ->
                pure (EnumFromToPlan a b)
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Unfoldable") && hasPrefix "unfoldr" target.name then
          case arguments of
            [ dict, stepArg, initArg ] | isNamed "Data.Unfoldable" "unfoldableArray" dict ->
              recognizeUnfoldStep false stepArg initArg
            [ _, _, _, _, stepArg, initArg ] | target.name == "unfoldrArrayImpl" ->
              recognizeUnfoldStep false stepArg initArg
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Unfoldable1") && hasPrefix "unfoldr1" target.name then
          case arguments of
            [ dict, stepArg, initArg ] | isNamed "Data.Unfoldable1" "unfoldable1Array" dict ->
              recognizeUnfoldStep true stepArg initArg
            [ _, _, _, _, stepArg, initArg ] | target.name == "unfoldr1ArrayImpl" ->
              recognizeUnfoldStep true stepArg initArg
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Array") && hasPrefix "mapMaybe" target.name then
          case arguments of
            [ cbArg, arrArg ] -> case unwrapTcoExpr cbArg of
              Abs params body | NEA.length params == 1 -> do
                let Tuple ident lvl = NEA.head params
                plan <- ArrayOps.analyzeMapMaybe body
                pure (MapMaybePlan (localId ident lvl) plan arrArg)
              _ -> Nothing
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Functor") && target.name == "arrayMap" then do
          guard (Array.length arguments == 2)
          callback <- Array.head arguments
          signature <- extractFuncType callback
          guard (signature.fArgs == [ Int ] && signature.fRet == Int && closedPrimitiveCallback 1 (neutral callback))
          case unwrapTcoExpr callback of
            Abs parameters body -> do
              let grouped = collectCurriedAbs parameters body
              guard (NEA.length grouped.args == 1 && readOnlyScalar (map (\(Tuple _ level) -> level) (NEA.toArray grouped.args)) grouped.body)
              pure (MapPlan arguments)
            _ -> Nothing
        else if target.mbMod == Just (ModuleName "Data.Array") && target.name == "filter" then do
          guard (Array.length arguments == 2)
          predicate <- Array.head arguments
          guard (scalarPredicate predicate)
          pure (FilterPlan arguments)
        else if target.mbMod == Just (ModuleName "Data.Array") && (target.name == "sortBy" || String.indexOf (Pattern "sortBy__") target.name == Just 0) then do
          guard (Array.length arguments == 2)
          comparator <- Array.head arguments
          guard (ArraySort.intComparator comparator)
          input <- Array.index arguments 1
          pure (SortPlan [ input ])
        else if target.mbMod == Just (ModuleName "Data.Array") && target.name == "sort" then do
          guard (Array.length arguments == 2)
          dictionary <- Array.head arguments
          guard (isNamed "Data.Ord" "ordInt" dictionary)
          input <- Array.index arguments 1
          pure (SortPlan [ input ])
        else Nothing
  where
  hasPrefix base name = name == base || String.indexOf (Pattern (base <> "__")) name == Just 0
  isNamed modName name expr = case qualifiedTarget expr of
    Just d -> d.mbMod == Just (ModuleName modName) && d.name == name
    Nothing -> false
  recognizeUnfoldStep isUnfold1 stepArg initArg = case unwrapTcoExpr stepArg of
    Abs params body | NEA.length params == 1 -> do
      let Tuple ident lvl = NEA.head params
      stepPlan <- if isUnfold1 then ArrayOps.analyzeUnfoldr1 body else ArrayOps.analyzeUnfoldr body
      pure (UnfoldrPlan (localId ident lvl) stepPlan initArg)
    _ -> Nothing

scalarPredicate :: TcoExpr -> Boolean
scalarPredicate predicate = case extractFuncType predicate of
  Just signature | signature.fArgs == [ Int ] && signature.fRet == Boolean -> case unwrapTcoExpr predicate of
    Abs parameters body ->
      let grouped = collectCurriedAbs parameters body
      in NEA.length grouped.args == 1 && case NEA.head grouped.args of
        Tuple _ level -> scalarType (Map.singleton level Int) grouped.body == Just Boolean
    _ -> false
  _ -> false

neutral :: TcoExpr -> NeutralExpr
neutral (TcoExpr _ syntax) = NeutralExpr (map neutral syntax)

-- An uncurried/staged invocation is a separate observable boundary. The broad
-- spine collector must not erase it when recognizing a saturated producer.
onlyCurried :: TcoExpr -> Boolean
onlyCurried (TcoExpr _ syntax) = case syntax of
  App function _ -> onlyCurried function
  Typed _ value -> onlyCurried value
  TypeApp value _ -> onlyCurried value
  UncurriedApp _ _ -> false
  UncurriedEffectApp _ _ -> false
  _ -> true

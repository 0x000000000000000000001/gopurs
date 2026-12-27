module Gopurs.Opt.Fusion.ArrayProducerFold.Emit
  ( EmitEnv
  , ProducerPlan(..)
  , emitPlan
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprResult)
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Opt.Fusion.ArrayProducerFold.EmitGenerators
  ( EmitCore
  , LinearUnfold
  , SourceInfo
  , SourceKind(..)
  , elemInt32
  , elemInt64
  , emitMapMaybe
  , emitUnfoldr
  , enumFromToStmts
  , envArg
  , envArgName
  , envArgType
  , envVar
  , inlineContrib32
  , withIntSource
  )
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs))

data ProducerPlan
  = ConcatPlan (Array TcoExpr)
  | MapPlan (Array TcoExpr)
  | FilterPlan (Array TcoExpr)
  | SortPlan (Array TcoExpr)
  | NubPlan TcoExpr
  | EnumFromToPlan TcoExpr TcoExpr
  | UnfoldrPlan String (Maybe LinearUnfold) ArrayOps.UnfoldStepPlan TcoExpr
  | MapMaybePlan String ArrayOps.MapMaybePlan TcoExpr
  | ConcatManyPlan TcoExpr

type EmitEnv =
  { core :: EmitCore
  , plan :: ProducerPlan
  , planArgs :: Array TcoExpr
  , foldedCallback :: TcoExpr
  , foldingExpr :: GoExpr
  }

emitPlan :: EmitEnv -> Int -> ExprResult
emitPlan env seed =
  let
    core = env.core
    resultName = envVar core "result"
    offsetName = envVar core "offset"
    leftLengthExpr = case envArgType core 0 of
      TypeNativeArray _ -> GoCall (GoVar "len") [ GoVar (envArgName core 0) ]
      _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar (envArgName core 0) ]
    Tuple loopStmts finalNextId = case env.plan of
      MapPlan _ -> Tuple (withIntSource core 1 (mappedLoop env)) (core.nextAfterContrib + 1)
      FilterPlan _ -> Tuple (withIntSource core 1 (filterBody env)) (core.nextAfterContrib + 1)
      SortPlan _ -> Tuple (withIntSource core 0 (sortLoop env)) (core.nextAfterContrib + 1)
      NubPlan _ -> Tuple (withIntSource core 0 (nubLoop env)) (core.nextAfterContrib + 1)
      ConcatPlan _ -> Tuple
        ([ GoAssign offsetName leftLengthExpr ]
          <> withIntSource core 0 (\src -> concatLoop env src "laneL" Nothing (GoInt 0))
          <> withIntSource core 1 (\src -> concatLoop env src "laneR" (Just (GoVar offsetName)) (GoVar offsetName)))
        (core.nextAfterContrib + 1)
      EnumFromToPlan _ _ -> Tuple (enumFromToStmts core) (core.nextAfterContrib + 1)
      UnfoldrPlan paramKey mbLin stepPlan _ -> emitUnfoldr core paramKey mbLin stepPlan
      MapMaybePlan paramKey mmPlan _ -> emitMapMaybe core paramKey mmPlan
      ConcatManyPlan _ -> Tuple (concatManyStmts env) (core.nextAfterContrib + 1)
    body = foldDecl env <> contribDecl env <> [ GoAssign resultName (GoCall (GoVar "int64") [ GoInt seed ]) ] <> loopStmts
  in
    { stmts: core.captured.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar resultName) TypeInt64) []
    , exprType: TypeInt64
    , nextId: finalNextId
    }

usesContrib :: EmitEnv -> Boolean
usesContrib env = case env.core.contribExpr, env.plan of
  Just _, ConcatPlan _ -> true
  Just _, FilterPlan _ -> true
  Just _, SortPlan _ -> true
  Just _, NubPlan _ -> true
  Just _, EnumFromToPlan _ _ -> true
  Just _, UnfoldrPlan _ _ _ _ -> true
  Just _, MapMaybePlan _ _ _ -> true
  Just _, ConcatManyPlan _ -> true
  Just _, MapPlan args -> case Array.head args of
    Just mapper -> IndexedAddLanes.eligible mapper env.foldedCallback
    Nothing -> false
  Nothing, _ -> false

contribDecl :: EmitEnv -> Array GoExpr
contribDecl env = case env.core.contribExpr of
  Just c | usesContrib env -> case env.plan, inlineContrib32 env.core SrcInt64 of
    EnumFromToPlan _ _, Just _ -> []
    UnfoldrPlan _ _ _ _, Just _ -> []
    MapMaybePlan _ _ _, Just _ -> []
    _, _ -> [ GoAssign (envVar env.core "contrib") c ]
  _ -> []

foldDecl :: EmitEnv -> Array GoExpr
foldDecl env = case env.plan, env.core.contribExpr of
  FilterPlan _, Just _ -> []
  EnumFromToPlan _ _, Just _ -> []
  UnfoldrPlan _ _ _ _, Just _ -> []
  MapMaybePlan _ _ _, Just _ -> []
  _, _ -> [ GoAssign (envVar env.core "fold") env.foldingExpr ]

inlineMappedContrib32 :: EmitCore -> TcoExpr -> SourceKind -> Maybe (GoExpr -> GoExpr -> GoExpr)
inlineMappedContrib32 core mapper kind = do
  info <- core.contributionInfo
  guard (IndexedAddLanes.countLocalUses (snd info.value) info.body <= 1)
  mapArgLevel <- case unwrapTcoExpr mapper of
    Abs mapArgs mapBody ->
      let grouped = collectCurriedAbs mapArgs mapBody
      in case NEA.toArray grouped.args of
        [ Tuple _ lvl ] | IndexedAddLanes.countLocalUses lvl grouped.body <= 1 ->
          Just { lvl, body: grouped.body }
        _ -> Nothing
    _ -> Nothing
  let
    inputMags = case kind of
      SrcByte -> Map.singleton mapArgLevel.lvl 31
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
    let
      idx32 = GoCall (GoVar "int32") [ i ]
      val32 = elemInt32 core value kind
      mapped32 = fromMaybe (rawGo "int32(0)")
        (IndexedAddLanes.inlineInt32Expr inputMags (Map.singleton mapArgLevel.lvl val32) mapArgLevel.body)
    in
      fromMaybe (rawGo "int32(0)")
        (IndexedAddLanes.inlineInt32Expr (Map.singleton (snd info.value) 31)
          (Map.fromFoldable [ Tuple (snd info.index) idx32, Tuple (snd info.value) mapped32 ])
          info.body)

scalarFoldLoop :: EmitEnv -> SourceInfo -> GoExpr -> GoExpr
scalarFoldLoop env sourceInfo offset =
  let
    core = env.core
    isMapped = case env.plan of
      MapPlan _ -> true
      _ -> false
    indexName = envVar core "index"
    valueName = envVar core "value"
    resultName = envVar core "result"
    callbackName = envVar core "fold"
  in
    GoForRange (indexName <> ", " <> valueName <> " := range " <> sourceInfo.target)
      [ GoMutate resultName (GoCall (GoVar callbackName)
          [ GoCall (GoVar "int64") [ GoBinOp "+" offset (GoVar indexName) ]
          , GoVar resultName
          , if isMapped then GoCall (envArg core 0) [ elemInt64 core (GoVar valueName) sourceInfo.kind ]
            else elemInt64 core (GoVar valueName) sourceInfo.kind
          ])
      ]

mappedLoop :: EmitEnv -> SourceInfo -> Array GoExpr
mappedLoop env sourceInfo =
  let core = env.core
  in case env.plan, Array.head env.planArgs, core.contribExpr of
    MapPlan _, Just mapper, Just _ | IndexedAddLanes.eligible mapper env.foldedCallback ->
      case inlineMappedContrib32 core mapper sourceInfo.kind of
        Just step32 ->
          [ IndexedAddLanes.emitContribution32 { source: sourceInfo.target, prefix: envVar core "lane", result: envVar core "result", offset: Nothing }
              step32 (scalarFoldLoop env sourceInfo (GoInt 0)) ]
        Nothing ->
          [ IndexedAddLanes.emitContribution { source: sourceInfo.target, prefix: envVar core "lane", result: envVar core "result", offset: Nothing }
              (\i value -> GoCall (GoVar (envVar core "contrib"))
                [ GoCall (GoVar "int64") [ i ], GoCall (envArg core 0) [ elemInt64 core value sourceInfo.kind ] ])
              (scalarFoldLoop env sourceInfo (GoInt 0)) ]
    _, _, _ -> [ scalarFoldLoop env sourceInfo (GoInt 0) ]

concatLoop :: EmitEnv -> SourceInfo -> String -> Maybe GoExpr -> GoExpr -> Array GoExpr
concatLoop env sourceInfo label offsetOpt fallbackOffset =
  let core = env.core
  in case core.contribExpr of
    Just _ -> case inlineContrib32 core sourceInfo.kind of
      Just step32 ->
        [ IndexedAddLanes.emitContribution32 { source: sourceInfo.target, prefix: envVar core label, result: envVar core "result", offset: offsetOpt }
            step32 (scalarFoldLoop env sourceInfo fallbackOffset) ]
      Nothing ->
        [ IndexedAddLanes.emitContribution { source: sourceInfo.target, prefix: envVar core label, result: envVar core "result", offset: offsetOpt }
            (\i value -> GoCall (GoVar (envVar core "contrib"))
              [ GoCall (GoVar "int64") [ i ], elemInt64 core value sourceInfo.kind ])
            (scalarFoldLoop env sourceInfo fallbackOffset) ]
    Nothing -> [ scalarFoldLoop env sourceInfo fallbackOffset ]

filterBody :: EmitEnv -> SourceInfo -> Array GoExpr
filterBody env sourceInfo =
  let
    core = env.core
    outIndexName = envVar core "outIndex"
    valueName = envVar core "value"
    itemName = envVar core "item"
    resultName = envVar core "result"
  in case core.contribExpr of
    Just _ ->
      [ GoAssign outIndexName (rawGo "int64(0)")
      , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
          [ GoAssign itemName (elemInt64 core (GoVar valueName) sourceInfo.kind)
          , GoIfElse (GoCall (envArg core 0) [ GoVar itemName ])
              [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar (envVar core "contrib")) [ GoVar outIndexName, GoVar itemName ]))
              , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
              ] []
          ]
      , GoIfElse (GoBinOp ">" (GoVar outIndexName) (rawGo "int64(0)"))
          [ GoMutate resultName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar resultName ] ]) ] []
      ]
    Nothing ->
      [ GoAssign outIndexName (rawGo "int64(0)")
      , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
          [ GoAssign itemName (elemInt64 core (GoVar valueName) sourceInfo.kind)
          , GoIfElse (GoCall (envArg core 0) [ GoVar itemName ])
              [ GoMutate resultName (GoCall (GoVar (envVar core "fold")) [ GoVar outIndexName, GoVar resultName, GoVar itemName ])
              , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
              ] []
          ]
      ]

foldSortedSlice :: EmitEnv -> String -> SourceKind -> Array GoExpr
foldSortedSlice env target kind =
  let core = env.core
  in case core.contribExpr of
    Just _ -> case inlineContrib32 core kind of
      Just step32 ->
        [ IndexedAddLanes.emitContribution32 { source: target, prefix: envVar core "sortLane", result: envVar core "result", offset: Nothing }
            step32 (scalarFoldLoop env { target, kind } (GoInt 0)) ]
      Nothing ->
        [ IndexedAddLanes.emitContribution { source: target, prefix: envVar core "sortLane", result: envVar core "result", offset: Nothing }
            (\i value -> GoCall (GoVar (envVar core "contrib"))
              [ GoCall (GoVar "int64") [ i ], elemInt64 core value kind ])
            (scalarFoldLoop env { target, kind } (GoInt 0)) ]
    Nothing -> [ scalarFoldLoop env { target, kind } (GoInt 0) ]

sortLoop :: EmitEnv -> SourceInfo -> Array GoExpr
sortLoop env sourceInfo =
  let
    core = env.core
    resultName = envVar core "result"
    callbackName = envVar core "fold"
    contribName = envVar core "contrib"
    nName = envVar core "sortN"
    prevName = envVar core "sortPrev"
    curName = envVar core "sortCur"
    monoName = envVar core "sortMono"
    outName = envVar core "sortOut"
    iName = envVar core "sortI"
    vName = envVar core "sortV"
    lastName = envVar core "sortLast"
    slicesSort = GoRaw { text: "slices.Sort", imports: [ "slices" ] }
    elemGoType = case sourceInfo.kind of
      SrcByte -> "[]byte"
      SrcInt32 -> "[]int32"
      _ -> "[]int64"
    outKind = case sourceInfo.kind of
      SrcByte -> SrcByte
      SrcInt32 -> SrcInt32
      _ -> SrcInt64
    copyToOut = case sourceInfo.kind of
      SrcValue ->
        [ GoForRange (iName <> ", " <> vName <> " := range " <> sourceInfo.target)
            [ GoMutate (outName <> "[" <> iName <> "]") (elemInt64 core (GoVar vName) SrcValue) ]
        ]
      _ -> [ GoCall (GoVar "copy") [ GoVar outName, rawGo sourceInfo.target ] ]
    allocSortAndFold =
      [ GoAssign outName (GoCall (GoVar "make") [ rawGo elemGoType, GoVar nName ]) ]
        <> copyToOut
        <> [ GoCall slicesSort [ GoVar outName ] ]
        <> foldSortedSlice env outName outKind
    foldReversedScalar =
      GoBlock
        [ GoAssign lastName (GoBinOp "-" (GoVar nName) (GoInt 1))
        , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++")
            [ GoMutate resultName (GoCall (GoVar callbackName)
                [ GoCall (GoVar "int64") [ GoVar iName ]
                , GoVar resultName
                , elemInt64 core (GoIndex (rawGo sourceInfo.target) (GoBinOp "-" (GoVar lastName) (GoVar iName))) sourceInfo.kind
                ]) ]
        ]
    foldReversedSlice = case core.contribExpr of
      Just _ -> case inlineContrib32 core sourceInfo.kind of
        Just step32 ->
          [ IndexedAddLanes.emitContributionReverse32 { source: sourceInfo.target, prefix: envVar core "sortRevLane", result: resultName }
              step32 foldReversedScalar ]
        Nothing ->
          [ IndexedAddLanes.emitContributionReverse { source: sourceInfo.target, prefix: envVar core "sortRevLane", result: resultName }
              (\i value -> GoCall (GoVar contribName)
                [ GoCall (GoVar "int64") [ i ], elemInt64 core value sourceInfo.kind ])
              foldReversedScalar ]
      Nothing -> [ foldReversedScalar ]
    readAt idx = case sourceInfo.kind of
      SrcValue -> GoSelector (GoIndex (rawGo sourceInfo.target) idx) "IntVal"
      _ -> GoIndex (rawGo sourceInfo.target) idx
    curExpr = case sourceInfo.kind of
      SrcValue -> GoSelector (GoVar curName) "IntVal"
      _ -> GoVar curName
    monoBranch checkFn cmpOp fastBody = case sourceInfo.kind of
      SrcInt32 ->
        [ GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") checkFn) [ rawGo sourceInfo.target ])
            fastBody
            allocSortAndFold
        ]
      _ ->
        [ GoAssign monoName (rawGo "true")
        , GoForRange ("_, " <> curName <> " := range " <> sourceInfo.target <> "[2:]")
            [ GoIfElse (GoBinOp cmpOp curExpr (GoVar prevName))
                [ GoMutate monoName (rawGo "false"), rawGo "break" ] []
            , GoMutate prevName curExpr
            ]
        , GoIfElse (GoVar monoName)
            fastBody
            allocSortAndFold
        ]
  in
    [ GoAssign nName (GoCall (GoVar "len") [ rawGo sourceInfo.target ])
    , GoIfElse (GoBinOp "<" (GoVar nName) (GoInt 2))
        (foldSortedSlice env sourceInfo.target sourceInfo.kind)
        [ GoAssign prevName (readAt (GoInt 1))
        , GoIfElse (GoBinOp "<" (GoVar prevName) (readAt (GoInt 0)))
            (monoBranch "IsNonIncreasingInt32" ">" foldReversedSlice)
            (monoBranch "IsNonDecreasingInt32" "<" (foldSortedSlice env sourceInfo.target sourceInfo.kind))
        ]
    ]

nubLoop :: EmitEnv -> SourceInfo -> Array GoExpr
nubLoop env sourceInfo =
  let
    core = env.core
    stackName = envVar core "nubStack"
    heapName = envVar core "nubHeap"
    dedupName = envVar core "nubDedup"
    countName = envVar core "nubLen"
    nName = envVar core "nubN"
    iName = envVar core "nubI"
    vName = envVar core "nubV"
    convName = envVar core "nubConv"
    nubNative elemTy helperFn kind =
      [ GoAssign nName (GoCall (GoVar "len") [ rawGo sourceInfo.target ])
      , rawGo ("var " <> stackName <> " [1024]" <> elemTy)
      , rawGo ("var " <> dedupName <> " []" <> elemTy)
      , GoIfElse (GoBinOp "<=" (GoVar nName) (GoInt 1024))
          [ GoAssign countName (GoCall (GoSelector (GoVar "gopurs_runtime") helperFn)
              [ rawGo sourceInfo.target, rawGo (stackName <> "[:" <> nName <> "]") ])
          , GoMutate dedupName (rawGo (stackName <> "[:" <> countName <> "]"))
          ]
          [ GoAssign heapName (GoCall (GoVar "make") [ rawGo ("[]" <> elemTy), GoVar nName ])
          , GoAssign countName (GoCall (GoSelector (GoVar "gopurs_runtime") helperFn)
              [ rawGo sourceInfo.target, GoVar heapName ])
          , GoMutate dedupName (rawGo (heapName <> "[:" <> countName <> "]"))
          ]
      ] <> foldSortedSlice env dedupName kind
  in case sourceInfo.kind of
    SrcByte ->
      [ GoAssign nName (GoCall (GoVar "len") [ rawGo sourceInfo.target ])
      , GoAssign convName (GoCall (GoVar "make") [ rawGo "[]int32", GoVar nName ])
      , GoForRange (iName <> ", " <> vName <> " := range " <> sourceInfo.target)
          [ GoMutate (convName <> "[" <> iName <> "]") (GoCall (GoVar "int32") [ GoVar vName ]) ]
      , GoAssign heapName (GoCall (GoVar "make") [ rawGo "[]int32", GoVar nName ])
      , GoAssign countName (GoCall (GoSelector (GoVar "gopurs_runtime") "NubInt32DedupInto")
          [ GoVar convName, GoVar heapName ])
      , GoAssign dedupName (rawGo (heapName <> "[:" <> countName <> "]"))
      ] <> foldSortedSlice env dedupName SrcInt32
    SrcInt32 -> nubNative "int32" "NubInt32DedupInto" SrcInt32
    SrcInt64 -> nubNative "int64" "NubInt64DedupInto" SrcInt64
    SrcValue ->
      [ GoAssign nName (GoCall (GoVar "len") [ rawGo sourceInfo.target ])
      , GoAssign convName (GoCall (GoVar "make") [ rawGo "[]int64", GoVar nName ])
      , GoForRange (iName <> ", " <> vName <> " := range " <> sourceInfo.target)
          [ GoMutate (convName <> "[" <> iName <> "]") (elemInt64 core (GoVar vName) SrcValue) ]
      , GoAssign heapName (GoCall (GoVar "make") [ rawGo "[]int64", GoVar nName ])
      , GoAssign countName (GoCall (GoSelector (GoVar "gopurs_runtime") "NubInt64DedupInto")
          [ GoVar convName, GoVar heapName ])
      , GoAssign dedupName (rawGo (heapName <> "[:" <> countName <> "]"))
      ] <> foldSortedSlice env dedupName SrcInt64

concatManyStmts :: EmitEnv -> Array GoExpr
concatManyStmts env =
  let
    core = env.core
    offsetName = envVar core "offset"
    outerName = envVar core "outer"
    subName = envVar core "sub"
    sub8 = envVar core "sub8"
    sub32 = envVar core "sub32"
    sub64 = envVar core "sub64"
    subVal = envVar core "subVal"
    outerExpr = case envArgType core 0 of
      TypeNativeArray TypeValue -> envArg core 0
      _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ envArg core 0 ]
  in
    [ GoAssign offsetName (GoInt 0)
    , GoAssign outerName outerExpr
    , GoForRange ("_, " <> subName <> " := range " <> outerName)
        [ GoIfElse (rawGo (subName <> ".UnsafePtr == nil")) [ rawGo "continue" ] []
        , GoIfElse (rawGo (subName <> ".Type == gopurs_runtime.TypeByteArray"))
            ([ GoAssign sub8 (rawGo ("gopurs_runtime.ByteSlice(" <> subName <> ")")) ]
              <> concatLoop env { target: sub8, kind: SrcByte } "laneM8" (Just (GoVar offsetName)) (GoVar offsetName)
              <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar sub8 ])) ])
            [ GoIfElse (rawGo (subName <> ".Type == gopurs_runtime.TypeInt32Array"))
                ([ GoAssign sub32 (rawGo ("gopurs_runtime.Int32Slice(" <> subName <> ")")) ]
                  <> concatLoop env { target: sub32, kind: SrcInt32 } "laneM32" (Just (GoVar offsetName)) (GoVar offsetName)
                  <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar sub32 ])) ])
                [ GoIfElse (rawGo (subName <> ".Type == gopurs_runtime.TypeIntArray"))
                    ([ GoAssign sub64 (rawGo ("gopurs_runtime.Int64Slice(" <> subName <> ")")) ]
                      <> concatLoop env { target: sub64, kind: SrcInt64 } "laneM64" (Just (GoVar offsetName)) (GoVar offsetName)
                      <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar sub64 ])) ])
                    ([ GoAssign subVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar subName ]) ]
                      <> concatLoop env { target: subVal, kind: SrcValue } "laneMV" (Just (GoVar offsetName)) (GoVar offsetName)
                      <> [ GoMutate offsetName (GoBinOp "+" (GoVar offsetName) (GoCall (GoVar "len") [ GoVar subVal ])) ])
                ]
            ]
        ]
    ]

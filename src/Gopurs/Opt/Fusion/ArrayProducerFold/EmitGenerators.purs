module Gopurs.Opt.Fusion.ArrayProducerFold.EmitGenerators
  ( ContributionInfo
  , EmitCore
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
  , envInt
  , envVar
  , inlineContrib32
  , withIntSource
  ) where

import Prelude

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprContext (ExprContext, TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Opt.Loops.IndexedAddLanes as IndexedAddLanes
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (Ident)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (Level)

type ContributionInfo =
  { index :: Tuple (Maybe Ident) Level
  , value :: Tuple (Maybe Ident) Level
  , body :: TcoExpr
  }

type LinearUnfold =
  { ascending :: Boolean
  , limitExpr :: TcoExpr
  , inclusive :: Boolean
  }

data SourceKind
  = SrcByte
  | SrcInt32
  | SrcInt64
  | SrcValue

type SourceInfo =
  { target :: String
  , kind :: SourceKind
  }

type EmitCore =
  { translate :: TranslateExpr
  , context :: ExprContext
  , captured :: CallArguments.Arguments
  , contributionInfo :: Maybe ContributionInfo
  , contribExpr :: Maybe GoExpr
  , nextAfterContrib :: Int
  , suffix :: String
  }

envVar :: EmitCore -> String -> String
envVar core label = "arrayProducer_" <> label <> "_" <> core.suffix

envArg :: EmitCore -> Int -> GoExpr
envArg core index = fromMaybe (rawGo "nil") (Array.index core.captured.exprs index)

envArgType :: EmitCore -> Int -> GoType
envArgType core index = fromMaybe TypeValue (Array.index core.captured.exprTypes index)

envArgName :: EmitCore -> Int -> String
envArgName core index = case envArg core index of
  GoVar name -> name
  _ -> ""

envInt :: EmitCore -> GoExpr -> GoType -> GoExpr
envInt core expression from =
  coerceGoExpr core.context.codegenStateRef core.context.modNameStr expression from TypeInt64

elemInt64 :: EmitCore -> GoExpr -> SourceKind -> GoExpr
elemInt64 core expr = case _ of
  SrcByte -> GoCall (GoVar "int64") [ expr ]
  SrcInt32 -> GoCall (GoVar "int64") [ expr ]
  SrcInt64 -> expr
  SrcValue -> envInt core expr TypeValue

elemInt32 :: EmitCore -> GoExpr -> SourceKind -> GoExpr
elemInt32 core expr = case _ of
  SrcByte -> GoCall (GoVar "int32") [ expr ]
  SrcInt32 -> expr
  SrcInt64 -> GoCall (GoVar "int32") [ expr ]
  SrcValue -> GoCall (GoVar "int32") [ envInt core expr TypeValue ]

inlineContrib32 :: EmitCore -> SourceKind -> Maybe (GoExpr -> GoExpr -> GoExpr)
inlineContrib32 core kind = do
  info <- core.contributionInfo
  let
    valMags = case kind of
      SrcByte -> Map.singleton (snd info.value) 31
      SrcInt32 -> Map.singleton (snd info.value) 31
      _ -> Map.empty
  -- Probe once to check static int32 safety before returning the lane builder.
  _ <- IndexedAddLanes.inlineInt32Expr valMags
    (Map.fromFoldable [ Tuple (snd info.index) (GoVar "__i"), Tuple (snd info.value) (GoVar "__v") ])
    info.body
  pure \i value ->
    let
      idx32 = GoCall (GoVar "int32") [ i ]
      val32 = elemInt32 core value kind
    in
      fromMaybe (rawGo "int32(0)")
        (IndexedAddLanes.inlineInt32Expr valMags
          (Map.fromFoldable [ Tuple (snd info.index) idx32, Tuple (snd info.value) val32 ])
          info.body)

withIntSource :: EmitCore -> Int -> (SourceInfo -> Array GoExpr) -> Array GoExpr
withIntSource core index render =
  let
    inputName = envArgName core index
    baseName = envVar core ("source" <> show index)
  in case envArgType core index of
    TypeNativeArray TypeInt64 ->
      [ GoAssign baseName (GoVar inputName) ] <> render { target: baseName, kind: SrcInt64 }
    TypeNativeArray _ ->
      [ GoAssign baseName (GoVar inputName) ] <> render { target: baseName, kind: SrcValue }
    _ ->
      [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeByteArray"))
          ([ GoAssign (baseName <> "_u8") (rawGo ("gopurs_runtime.ByteSlice(" <> inputName <> ")")) ]
            <> render { target: baseName <> "_u8", kind: SrcByte })
          [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeInt32Array"))
              ([ GoAssign (baseName <> "_i32") (rawGo ("gopurs_runtime.Int32Slice(" <> inputName <> ")")) ]
                <> render { target: baseName <> "_i32", kind: SrcInt32 })
              [ GoIfElse (rawGo (inputName <> ".Type == gopurs_runtime.TypeIntArray"))
                  ([ GoAssign (baseName <> "_i") (rawGo ("gopurs_runtime.Int64Slice(" <> inputName <> ")")) ]
                    <> render { target: baseName <> "_i", kind: SrcInt64 })
                  ([ GoAssign (baseName <> "_v") (rawGo ("gopurs_runtime.ValueSlice(" <> inputName <> ")")) ]
                    <> render { target: baseName <> "_v", kind: SrcValue })
              ]
          ]
      ]

yieldStep :: EmitCore -> GoExpr -> Array GoExpr
yieldStep core elemExpr =
  let
    resultName = envVar core "result"
    outIndexName = envVar core "outIndex"
  in case inlineContrib32 core SrcInt64 of
    Just step32 ->
      [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar "int64") [ step32 (GoVar outIndexName) elemExpr ]))
      , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
      ]
    Nothing -> case core.contribExpr of
      Just _ ->
        [ GoMutate resultName (GoBinOp "+" (GoVar resultName) (GoCall (GoVar (envVar core "contrib")) [ GoVar outIndexName, elemExpr ]))
        , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
        ]
      Nothing ->
        [ GoMutate resultName (GoCall (GoVar (envVar core "fold")) [ GoVar outIndexName, GoVar resultName, elemExpr ])
        , GoMutate outIndexName (GoBinOp "+" (GoVar outIndexName) (rawGo "int64(1)"))
        ]

wrapContrib :: EmitCore -> Array GoExpr
wrapContrib core = case core.contribExpr of
  Just _ ->
    let
      resultName = envVar core "result"
      outIndexName = envVar core "outIndex"
    in
      [ GoIfElse (GoBinOp ">" (GoVar outIndexName) (rawGo "int64(0)"))
          [ GoMutate resultName (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar resultName ] ]) ] []
      ]
  Nothing -> []

inInt32Bounds :: String -> GoExpr
inInt32Bounds name =
  GoBinOp "&&" (GoBinOp ">=" (GoVar name) (rawGo "int64(-2147483648)")) (GoBinOp "<=" (GoVar name) (rawGo "int64(2147483647)"))

emitRangeLanes32 :: EmitCore -> String -> String -> String -> Boolean -> (GoExpr -> GoExpr -> GoExpr) -> Array GoExpr
emitRangeLanes32 core label fromName toName ascending step32 =
  let
    resultName = envVar core "result"
    cntName = envVar core (label <> "Cnt")
    iName = envVar core (label <> "I")
    curName = envVar core (label <> "Cur")
    baseName = envVar core (label <> "Base")
    lane n = envVar core (label <> "L" <> show n)
    curAt k = if k == 0 then GoVar curName
      else GoBinOp (if ascending then "+" else "-") (GoVar curName) (GoCall (GoVar "int32") [ GoInt k ])
    laneStep k =
      GoMutate (lane k) (GoBinOp "+" (GoVar (lane k))
        (step32 (GoBinOp "|" (GoVar baseName) (GoInt k)) (curAt k)))
    sumPair a b = GoBinOp "+" a b
    combined = sumPair
      (sumPair (sumPair (GoVar (lane 0)) (GoVar (lane 1))) (sumPair (GoVar (lane 2)) (GoVar (lane 3))))
      (sumPair (sumPair (GoVar (lane 4)) (GoVar (lane 5))) (sumPair (GoVar (lane 6)) (GoVar (lane 7))))
    countExpr = if ascending
      then GoBinOp "+" (GoBinOp "-" (GoVar toName) (GoVar fromName)) (rawGo "int64(1)")
      else GoBinOp "+" (GoBinOp "-" (GoVar fromName) (GoVar toName)) (rawGo "int64(1)")
    curAdvance8 = if ascending
      then GoMutate curName (GoBinOp "+" (GoVar curName) (rawGo "int32(8)"))
      else GoMutate curName (GoBinOp "-" (GoVar curName) (rawGo "int32(8)"))
    curAdvance1 = if ascending
      then GoMutate curName (GoBinOp "+" (GoVar curName) (rawGo "int32(1)"))
      else GoMutate curName (GoBinOp "-" (GoVar curName) (rawGo "int32(1)"))
  in
    [ GoAssign cntName countExpr
    , GoAssign (lane 0) (GoCall (GoVar "int32") [ GoVar resultName ])
    ] <> map (\n -> GoAssign (lane n) (rawGo "int32(0)")) (Array.range 1 7) <>
    [ GoAssign iName (rawGo "int64(0)")
    , GoAssign curName (GoCall (GoVar "int32") [ GoVar fromName ])
    , GoForRange ("; " <> iName <> " <= " <> cntName <> "-8; " <> iName <> " += 8")
        ([ GoAssign baseName (rawGo (iName <> " &^ 7")) ]
          <> map laneStep (Array.range 0 7)
          <> [ curAdvance8 ])
    , GoMutate (lane 0) combined
    , GoForRange ("; " <> iName <> " < " <> cntName <> "; " <> iName <> "++")
        [ GoMutate (lane 0) (GoBinOp "+" (GoVar (lane 0)) (step32 (GoVar iName) (GoVar curName)))
        , curAdvance1
        ]
    , GoMutate resultName (GoCall (GoVar "int64") [ GoVar (lane 0) ])
    ]

enumFromToStmts :: EmitCore -> Array GoExpr
enumFromToStmts core =
  let
    outIndexName = envVar core "outIndex"
    fromName = envVar core "from"
    toName = envVar core "to"
    curName = envVar core "cur"
    scalarFallback =
      [ GoAssign outIndexName (rawGo "int64(0)")
      , GoIfElse (GoBinOp "<=" (GoVar fromName) (GoVar toName))
          [ GoForRange (curName <> " := " <> fromName <> "; " <> curName <> " <= " <> toName <> "; " <> curName <> "++")
              (yieldStep core (GoVar curName))
          ]
          [ GoForRange (curName <> " := " <> fromName <> "; " <> curName <> " >= " <> toName <> "; " <> curName <> "--")
              (yieldStep core (GoVar curName))
          ]
      ] <> wrapContrib core
  in
    [ GoAssign fromName (envInt core (envArg core 0) (envArgType core 0))
    , GoAssign toName (envInt core (envArg core 1) (envArgType core 1))
    ] <> case inlineContrib32 core SrcInt32 of
      Just step32 ->
        [ GoIfElse (GoBinOp "&&" (inInt32Bounds fromName) (inInt32Bounds toName))
            [ GoIfElse (GoBinOp "<=" (GoVar fromName) (GoVar toName))
                (emitRangeLanes32 core "eftAsc" fromName toName true step32)
                (emitRangeLanes32 core "eftDesc" fromName toName false step32)
            ]
            scalarFallback
        ]
      Nothing -> scalarFallback

emitUnfoldr :: EmitCore -> String -> Maybe LinearUnfold -> ArrayOps.UnfoldStepPlan -> Tuple (Array GoExpr) Int
emitUnfoldr core paramKey mbLin stepPlan =
  let
    stateName = envVar core "ufState"
    outIndexName = envVar core "outIndex"
    stateGoTy = envArgType core 0
    bodyBound = Map.insert paramKey { name: stateName, goType: stateGoTy } core.context.bound
    emitted = emitUnfoldFold core (core.context { bound = bodyBound }) (core.nextAfterContrib + 1) stateName stateGoTy stepPlan
    scalarUnfold =
      [ GoAssign stateName (envArg core 0)
      , GoAssign outIndexName (rawGo "int64(0)")
      , GoFor (envVar core "ufLoop") emitted.stmts
      ] <> wrapContrib core
  in case mbLin, inlineContrib32 core SrcInt32 of
    Just lin, Just step32 | stateGoTy == TypeInt64 ->
      let
        limRes = core.translate (childContext core.context Nothing) emitted.nextId lin.limitExpr
        fromName = envVar core "ufFrom"
        toName = envVar core "ufTo"
        limVal = envInt core limRes.expr limRes.exprType
        toInit =
          if lin.ascending then
            if lin.inclusive then limVal else GoBinOp "-" limVal (rawGo "int64(1)")
          else
            if lin.inclusive then limVal else GoBinOp "+" limVal (rawGo "int64(1)")
        -- Strict bound (< 2147483647 for ascending, > -2147483648 for descending)
        -- ensures the final state+1 / state-1 step never wraps 32-bit PureScript Int.
        safeBounds = if lin.ascending then
          GoBinOp "&&" (inInt32Bounds fromName)
            (GoBinOp "&&" (GoBinOp ">=" (GoVar toName) (rawGo "int64(-2147483648)"))
              (GoBinOp "<" (GoVar toName) (rawGo "int64(2147483647)")))
          else
          GoBinOp "&&" (inInt32Bounds fromName)
            (GoBinOp "&&" (GoBinOp ">" (GoVar toName) (rawGo "int64(-2147483648)"))
              (GoBinOp "<=" (GoVar toName) (rawGo "int64(2147483647)")))
        nonEmptyCond = if lin.ascending
          then GoBinOp "<=" (GoVar fromName) (GoVar toName)
          else GoBinOp ">=" (GoVar fromName) (GoVar toName)
      in Tuple
        (flattenStmts limRes.stmts <>
          [ GoAssign fromName (envArg core 0)
          , GoAssign toName toInit
          , GoIfElse safeBounds
              [ GoIfElse nonEmptyCond
                  (emitRangeLanes32 core "ufLin" fromName toName lin.ascending step32)
                  []
              ]
              scalarUnfold
          ])
        limRes.nextId
    _, _ -> Tuple scalarUnfold emitted.nextId

emitUnfoldFold
  :: EmitCore
  -> ExprContext
  -> Int
  -> String
  -> GoType
  -> ArrayOps.UnfoldStepPlan
  -> { stmts :: Array GoExpr, nextId :: Int }
emitUnfoldFold core ctx nid stateName stateGoTy = case _ of
  ArrayOps.USStop -> { stmts: [ rawGo "break" ], nextId: nid }
  ArrayOps.USYield elemExpr nextExpr ->
    let
      rE = core.translate (childContext ctx Nothing) nid elemExpr
      rN = core.translate (childContext ctx Nothing) rE.nextId nextExpr
      eVal = envInt core rE.expr rE.exprType
      nVal = coerceGoExpr core.context.codegenStateRef core.context.modNameStr rN.expr rN.exprType stateGoTy
    in { stmts: flattenStmts rE.stmts <> flattenStmts rN.stmts <> yieldStep core eVal <> [ GoMutate stateName nVal ]
       , nextId: rN.nextId
       }
  ArrayOps.USYieldLast elemExpr ->
    let
      rE = core.translate (childContext ctx Nothing) nid elemExpr
      eVal = envInt core rE.expr rE.exprType
    in { stmts: flattenStmts rE.stmts <> yieldStep core eVal <> [ rawGo "break" ]
       , nextId: rE.nextId
       }
  ArrayOps.USFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId: nid }
  ArrayOps.USLet ident lvl val bodyExpr ->
    let
      r = core.translate (childContext ctx Nothing) nid val
      origKey = localId ident lvl
      vName = origKey <> "_apuf_" <> show r.nextId
      bound' = Map.insert origKey { name: vName, goType: r.exprType } ctx.bound
      rest = emitUnfoldFold core (ctx { bound = bound' }) (r.nextId + 1) stateName stateGoTy bodyExpr
    in { stmts: flattenStmts r.stmts <> [ GoAssign vName r.expr ] <> rest.stmts, nextId: rest.nextId }
  ArrayOps.USBranch branches def ->
    let
      buildChain idx curNid = case Array.index branches idx of
        Nothing -> emitUnfoldFold core ctx curNid stateName stateGoTy def
        Just (Tuple cond bodyExpr) ->
          let
            tc = core.translate (childContext ctx Nothing) curNid cond
            tb = emitUnfoldFold core ctx tc.nextId stateName stateGoTy bodyExpr
            elseRes = buildChain (idx + 1) tb.nextId
          in { stmts: flattenStmts tc.stmts <>
                [ GoIfElse (coerceGoExpr core.context.codegenStateRef core.context.modNameStr tc.expr tc.exprType TypeBool) tb.stmts elseRes.stmts ]
             , nextId: elseRes.nextId
             }
    in buildChain 0 nid

emitMapMaybe :: EmitCore -> String -> ArrayOps.MapMaybePlan -> Tuple (Array GoExpr) Int
emitMapMaybe core paramKey mmPlan =
  let
    outIndexName = envVar core "outIndex"
    valueName = envVar core "value"
    itemName = envVar core "item"
    renderMM sourceInfo =
      let
        tag = case sourceInfo.kind of
          SrcByte -> "u8"
          SrcInt32 -> "i32"
          SrcInt64 -> "i64"
          SrcValue -> "val"
        bodyBound = Map.insert paramKey { name: itemName, goType: TypeInt64 } core.context.bound
        emitted = emitMapMaybeFold core (core.context { bound = bodyBound }) (core.nextAfterContrib + 1) tag mmPlan
      in
        [ GoAssign outIndexName (rawGo "int64(0)")
        , GoForRange ("_, " <> valueName <> " := range " <> sourceInfo.target)
            ([ GoAssign itemName (elemInt64 core (GoVar valueName) sourceInfo.kind) ] <> emitted.stmts)
        ] <> wrapContrib core
  in Tuple (withIntSource core 0 renderMM) (core.nextAfterContrib + 64)

emitMapMaybeFold
  :: EmitCore
  -> ExprContext
  -> Int
  -> String
  -> ArrayOps.MapMaybePlan
  -> { stmts :: Array GoExpr, nextId :: Int }
emitMapMaybeFold core ctx nid tag = case _ of
  ArrayOps.MMNothing -> { stmts: [], nextId: nid }
  ArrayOps.MMJust val ->
    let
      r = core.translate (childContext ctx Nothing) nid val
      eVal = envInt core r.expr r.exprType
    in { stmts: flattenStmts r.stmts <> yieldStep core eVal, nextId: r.nextId }
  ArrayOps.MMFail msg -> { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId: nid }
  ArrayOps.MMLet ident lvl val bodyExpr ->
    let
      r = core.translate (childContext ctx Nothing) nid val
      origKey = localId ident lvl
      vName = origKey <> "_apmm_" <> tag <> "_" <> show r.nextId
      bound' = Map.insert origKey { name: vName, goType: r.exprType } ctx.bound
      rest = emitMapMaybeFold core (ctx { bound = bound' }) (r.nextId + 1) tag bodyExpr
    in { stmts: flattenStmts r.stmts <> [ GoAssign vName r.expr ] <> rest.stmts, nextId: rest.nextId }
  ArrayOps.MMBranch branches def ->
    let
      buildChain idx curNid = case Array.index branches idx of
        Nothing -> emitMapMaybeFold core ctx curNid tag def
        Just (Tuple cond bodyExpr) ->
          let
            tc = core.translate (childContext ctx Nothing) curNid cond
            tb = emitMapMaybeFold core ctx tc.nextId tag bodyExpr
            elseRes = buildChain (idx + 1) tb.nextId
          in { stmts: flattenStmts tc.stmts <>
                [ GoIfElse (coerceGoExpr core.context.codegenStateRef core.context.modNameStr tc.expr tc.exprType TypeBool) tb.stmts elseRes.stmts ]
             , nextId: elseRes.nextId
             }
    in buildChain 0 nid

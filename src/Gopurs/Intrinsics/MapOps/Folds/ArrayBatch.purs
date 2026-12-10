module Gopurs.Intrinsics.MapOps.Folds.ArrayBatch
  ( emitArrayFoldBatch
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.MapOps.BulkOps (emitArrayToSet, extractArrayFoldl, isEmptyMapOrSet, isSpecializedFilterWithKey)
import Gopurs.Intrinsics.MapOps.ModifyOps (emitAlterCallback)
import Gopurs.Intrinsics.MapOps.OrdHelpers (emitOrdCmpFunc, emitTupleIIExtractFunc, emitTupleISExtractFunc, extractCompareIntDict, extractInlineOrdCompare, extractOrdKindWith, isCanonicalJust, isCanonicalNothing, isLocalLevel, named, namedIn, namedPrefix, namedPrefixIn, typedMapValSpecForExprType, typedMapValSpecForGoType, unpackTupleIIKey, unpackTupleISKey, usesLevel)
import Gopurs.Intrinsics.MapOps.PointOps (emitCombineCallback)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level, Pair(..))

data BatchOrd
  = BatchInt
  | BatchStr
  | BatchTupleIntStr
  | BatchTupleIntInt
  | BatchCmp (Maybe TcoExpr) TcoExpr

data BatchLeafOp
  = BatchNoOp
  | BatchInsert BatchOrd TcoExpr TcoExpr
  | BatchSetInsert BatchOrd TcoExpr
  | BatchDelete BatchOrd TcoExpr
  | BatchAlter BatchOrd TcoExpr TcoExpr
  | BatchUnion BatchOrd TcoExpr
  | BatchUnionWith BatchOrd TcoExpr TcoExpr

type CondLookupRec =
  { ord :: BatchOrd
  , condLets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  , lookupIdent :: Maybe Ident
  , lookupLvl :: Level
  , lookupKey :: TcoExpr
  , condBody :: TcoExpr
  , thenOp :: BatchLeafOp
  , elseOp :: BatchLeafOp
  }

data BatchMapBody
  = BatchSingle BatchLeafOp
  | BatchCondLookup CondLookupRec

type BatchTypedValSpec =
  { goType :: GoType
  , boxFn :: GoExpr
  , unboxFn :: GoExpr
  }

type BatchTxEnv =
  { batchOrd :: BatchOrd
  , txVar :: String
  , keyExpected :: Maybe ExprType
  , keyGoTy :: GoType
  , mbTypedBatchSpec :: Maybe BatchTypedValSpec
  }

extractBatchOrd :: String -> Map.Map String KeyOrd -> Boolean -> TcoExpr -> Maybe BatchOrd
extractBatchOrd modNameStr localOrdKinds isCompareInt expr = case extractOrdKindWith modNameStr localOrdKinds expr of
  Just OrdInt -> Just BatchInt
  Just OrdString -> Just BatchStr
  Just OrdTupleIntStr -> Just BatchTupleIntStr
  Just OrdTupleIntInt -> Just BatchTupleIntInt
  Just OrdNumber -> Nothing
  Nothing ->
    if isCompareInt then Just (BatchCmp (extractCompareIntDict modNameStr expr) expr)
    else Just (BatchCmp (Just expr) expr)

batchOrdOfLeaf :: BatchLeafOp -> Maybe BatchOrd
batchOrdOfLeaf = case _ of
  BatchNoOp -> Nothing
  BatchInsert o _ _ -> Just o
  BatchSetInsert o _ -> Just o
  BatchDelete o _ -> Just o
  BatchAlter o _ _ -> Just o
  BatchUnion o _ -> Just o
  BatchUnionWith o _ _ -> Just o

sameBatchOrdKind :: BatchOrd -> BatchOrd -> Boolean
sameBatchOrdKind BatchInt BatchInt = true
sameBatchOrdKind BatchStr BatchStr = true
sameBatchOrdKind BatchTupleIntStr BatchTupleIntStr = true
sameBatchOrdKind BatchTupleIntInt BatchTupleIntInt = true
sameBatchOrdKind (BatchCmp _ _) (BatchCmp _ _) = true
sameBatchOrdKind _ _ = false

matchBatchLeaf :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe BatchLeafOp
matchBatchLeaf modNameStr localOrdKinds mapLvl rawBody =
  let body = peelLets rawBody
  in if isLocalLevel mapLvl body then Just BatchNoOp
  else case collectGoSpine body of
    Tuple fn spine ->
      let args = getGoSpineArgs spine
      in case args of
        [ cmpArg, k, v, m ] | namedIn modNameStr "Data.Map.Internal" "insertImpl" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v) && not (usesLevel mapLvl cmpArg))
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just (BatchInsert ord k v)
        [ ordArg, k, v, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "insert" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchInsert ord k v)
        [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Set" "insert" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchSetInsert ord k)
        [ cmpArg, k, m ] | namedIn modNameStr "Data.Map.Internal" "deleteImpl" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl cmpArg))
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just (BatchDelete ord k)
        [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "delete" fn || namedPrefixIn modNameStr "Data.Set" "delete" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchDelete ord k)
        [ ordArg, f, k, m ] | namedPrefix "Data.Map.Internal" "alter" fn -> do
          guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl f) && not (usesLevel mapLvl ordArg))
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just (BatchAlter ord f k)
        [ ordArg, m, other ]
          | namedPrefixIn modNameStr "Data.Map.Internal" "union" fn || namedPrefixIn modNameStr "Data.Set" "union" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl ordArg))
              ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnion ord other)
        [ ordArg, comb, m, other ]
          | namedPrefixIn modNameStr "Data.Map.Internal" "unionWith" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl comb) && not (usesLevel mapLvl ordArg))
              ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnionWith ord comb other)
        [ cmpArg, comb, m, other ]
          | namedIn modNameStr "Data.Map.Internal" "unionWithImpl" fn -> do
              guard (isLocalLevel mapLvl m && not (usesLevel mapLvl other) && not (usesLevel mapLvl comb) && not (usesLevel mapLvl cmpArg))
              ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
              guard (case ord of
                BatchStr -> true
                _ -> false)
              Just (BatchUnionWith ord comb other)
        _ -> Nothing
  where
  peelLets e = case unwrapTcoExpr e of
    Let _ lvl val rest | not (usesLevel mapLvl val) && (not (usesLevel lvl rest) || isUnusedEqLet lvl rest) -> peelLets rest
    _ -> e
  isUnusedEqLet lvl rest = case collectGoSpine rest of
    Tuple _ sp ->
      let as = getGoSpineArgs sp
      in case Array.head as of
        Just firstArg -> case extractInlineOrdCompare firstArg of
          Just info -> not (Foldable.any (usesLevel lvl) (Array.cons info.body (map _.val info.lets)))
            && not (Foldable.any (usesLevel lvl) (Array.drop 1 as))
          Nothing -> false
        Nothing -> false

extractLookupCall :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe { ord :: BatchOrd, key :: TcoExpr }
extractLookupCall modNameStr localOrdKinds mapLvl expr = case collectGoSpine expr of
  Tuple fn spine -> case getGoSpineArgs spine of
    [ justArg, nothingArg, cmpArg, k, m ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg
      && isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl cmpArg) -> do
          ord <- extractBatchOrd modNameStr localOrdKinds true cmpArg
          Just { ord, key: k }
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "lookup" fn
      && isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl ordArg) -> do
          ord <- extractBatchOrd modNameStr localOrdKinds false ordArg
          Just { ord, key: k }
    _ -> Nothing

extractCondLookup
  :: String -> Map.Map String KeyOrd -> Level
  -> Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr } -> TcoExpr
  -> Maybe
       { ord :: BatchOrd
       , condLets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
       , lookupIdent :: Maybe Ident
       , lookupLvl :: Level
       , lookupKey :: TcoExpr
       , condBody :: TcoExpr
       }
extractCondLookup modNameStr localOrdKinds mapLvl acc expr = case unwrapTcoExpr expr of
  Let ident lvl val rest ->
    case extractLookupCall modNameStr localOrdKinds mapLvl val of
      Just lk | not (usesLevel mapLvl rest) ->
        let
          -- Drop lets that are not referenced by lookupKey or rest (e.g. Eq superclass dicts).
          usedLets = Array.foldr
            (\item st ->
              if Foldable.any (usesLevel item.lvl) st.roots then
                { kept: Array.cons item st.kept, roots: Array.cons item.val st.roots }
              else st)
            { kept: [], roots: [ lk.key, rest ] }
            acc
        in Just
          { ord: lk.ord
          , condLets: usedLets.kept
          , lookupIdent: ident
          , lookupLvl: lvl
          , lookupKey: lk.key
          , condBody: rest
          }
      _ | not (usesLevel mapLvl val) ->
        extractCondLookup modNameStr localOrdKinds mapLvl (Array.snoc acc { ident, lvl, val }) rest
      _ -> Nothing
  _ -> Nothing

matchBatchBody :: String -> Map.Map String KeyOrd -> Level -> TcoExpr -> Maybe BatchMapBody
matchBatchBody modNameStr localOrdKinds mapLvl body =
  case matchBatchLeaf modNameStr localOrdKinds mapLvl body of
    Just BatchNoOp -> Nothing
    Just op -> Just (BatchSingle op)
    Nothing -> case unwrapTcoExpr body of
      Branch branches fallback -> case NEA.toArray branches of
        [ Pair cond thenExpr ] -> do
          lk <- extractCondLookup modNameStr localOrdKinds mapLvl [] cond
          thenOp <- matchBatchLeaf modNameStr localOrdKinds mapLvl thenExpr
          elseOp <- matchBatchLeaf modNameStr localOrdKinds mapLvl fallback
          let
            checkOrd op = case batchOrdOfLeaf op of
              Nothing -> true
              Just o -> sameBatchOrdKind lk.ord o
          guard (checkOrd thenOp && checkOrd elseOp)
          guard (case thenOp, elseOp of
            BatchNoOp, BatchNoOp -> false
            _, _ -> true)
          Just (BatchCondLookup
            { ord: lk.ord
            , condLets: lk.condLets
            , lookupIdent: lk.lookupIdent
            , lookupLvl: lk.lookupLvl
            , lookupKey: lk.lookupKey
            , condBody: lk.condBody
            , thenOp
            , elseOp
            })
        _ -> Nothing
      _ -> Nothing

isFreshOwnedMap :: String -> Map.Map String KeyOrd -> TcoExpr -> Boolean
isFreshOwnedMap modNameStr localOrdKinds expr =
  isEmptyMapOrSet modNameStr expr
    || case extractArrayFoldl expr of
      Just { stepArg } -> case unwrapTcoExpr stepArg of
        Abs p b ->
          let grouped = collectCurriedAbs p b
          in case NEA.toArray grouped.args of
            [ Tuple _ mapLvl, Tuple _ _ ] -> case matchBatchBody modNameStr localOrdKinds mapLvl grouped.body of
              Just _ -> true
              Nothing -> false
            _ -> false
        _ -> false
      Nothing -> case collectGoSpine expr of
        Tuple fn spine ->
          let nArgs = Array.length (getGoSpineArgs spine)
          in (namedPrefixIn modNameStr "Data.Map.Internal" "fromFoldableWith" fn && nArgs == 4)
            || (namedIn modNameStr "Data.Map.Internal" "filterWithKey" fn && nArgs == 3)
            || (isSpecializedFilterWithKey modNameStr fn && nArgs == 2)

emitArrayFoldBatch :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitArrayFoldBatch translate context@{ modNameStr, localOrdKinds } nextId fn args = do
  { stepArg, initArg, arrArg } <- case unwrapTcoExpr fn, args of
    _, [ step, init, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { stepArg: step, initArg: init, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ step, init, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, [ dict, step, init, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, _ -> Nothing
  { args: params, body } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray params of
    [ Tuple _ mapLvl, Tuple mbElemIdent elemLvl ] -> do
      batchBody <- matchBatchBody modNameStr localOrdKinds mapLvl body
      let
        directSetOrd =
          if isEmptyMapOrSet modNameStr initArg then
            case batchBody of
              BatchSingle (BatchSetInsert BatchInt kExpr) | isLocalLevel elemLvl kExpr -> Just OrdInt
              BatchSingle (BatchSetInsert BatchStr kExpr) | isLocalLevel elemLvl kExpr -> Just OrdString
              BatchSingle (BatchInsert BatchInt kExpr vExpr)
                | isLocalLevel elemLvl kExpr && namedIn modNameStr "Data.Unit" "unit" vExpr -> Just OrdInt
              BatchSingle (BatchInsert BatchStr kExpr vExpr)
                | isLocalLevel elemLvl kExpr && namedIn modNameStr "Data.Unit" "unit" vExpr -> Just OrdString
              _ -> Nothing
          else Nothing
      case directSetOrd of
        Just kind -> Just (emitArrayToSet translate context nextId kind arrArg)
        Nothing -> emitBatchTx translate context nextId initArg arrArg elemLvl mbElemIdent batchBody
    _ -> Nothing

unpackTupleKey :: ExprContext -> BatchOrd -> GoExpr -> GoType -> Maybe { k0 :: GoExpr, k1 :: GoExpr, kBox :: GoExpr }
unpackTupleKey context batchOrd kExpr kTy = case batchOrd of
  BatchTupleIntStr -> Just (unpackTupleISKey context kExpr kTy)
  BatchTupleIntInt -> Just (unpackTupleIIKey context kExpr kTy)
  _ -> Nothing

translateBatchKey :: TranslateExpr -> ExprContext -> BatchTxEnv -> ExprContext -> Int -> TcoExpr -> ExprResult
translateBatchKey translate { codegenStateRef, modNameStr } env ctx nid kExpr = case env.batchOrd of
  BatchCmp _ _ ->
    let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid kExpr
    in { stmts: rk.stmts, expr: boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType, exprType: TypeValue, nextId: rk.nextId }
  BatchTupleIntStr ->
    let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid kExpr
    in { stmts: rk.stmts, expr: rk.expr, exprType: rk.exprType, nextId: rk.nextId }
  BatchTupleIntInt ->
    let rk = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid kExpr
    in { stmts: rk.stmts, expr: rk.expr, exprType: rk.exprType, nextId: rk.nextId }
  _ ->
    let rk = translate (ctx { mbExpectedExprType = env.keyExpected, mbExpectedGoType = Nothing }) nid kExpr
    in { stmts: rk.stmts, expr: coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType env.keyGoTy, exprType: env.keyGoTy, nextId: rk.nextId }

emitBatchLeaf :: TranslateExpr -> ExprContext -> BatchTxEnv -> ExprContext -> Int -> BatchLeafOp -> { stmts :: Array GoExpr, nextId :: Int }
emitBatchLeaf translate context@{ codegenStateRef, modNameStr } env ctx nid = case _ of
  BatchNoOp -> { stmts: [], nextId: nid }
  BatchDelete _ kExpr ->
    let rk = translateBatchKey translate context env ctx nid kExpr
    in case unpackTupleKey context env.batchOrd (GoVar ("mapBatch_dk_" <> show rk.nextId)) rk.exprType of
      Just u ->
        let kVar = "mapBatch_dk_" <> show rk.nextId
        in
          { stmts: flattenStmts rk.stmts <> [ GoAssign kVar rk.expr, GoCall (GoSelector (GoVar env.txVar) "Delete") [ u.k0, u.k1 ] ]
          , nextId: rk.nextId + 1
          }
      Nothing ->
        { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar env.txVar) "Delete") [ rk.expr ] ]
        , nextId: rk.nextId
        }
  BatchInsert _ kExpr vExpr ->
    let
      rk = translateBatchKey translate context env ctx nid kExpr
      valCtx = case env.mbTypedBatchSpec of
        Just spec -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just spec.goType }
        Nothing -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
      rv = translate valCtx rk.nextId vExpr
    in case env.mbTypedBatchSpec of
      Just spec ->
        let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
        in
          { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar env.txVar) "Insert") [ rk.expr, vTyped ] ]
          , nextId: rv.nextId
          }
      Nothing ->
        let
          vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
          kVar = "mapBatch_ik_" <> show rv.nextId
        in case unpackTupleKey context env.batchOrd (GoVar kVar) rk.exprType of
          Just u ->
            { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoAssign kVar rk.expr, GoCall (GoSelector (GoVar env.txVar) "Insert") [ u.k0, u.k1, u.kBox, vBox ] ]
            , nextId: rv.nextId + 1
            }
          Nothing ->
            { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar env.txVar) "Insert") [ rk.expr, vBox ] ]
            , nextId: rv.nextId
            }
  BatchSetInsert _ kExpr ->
    let
      rk = translateBatchKey translate context env ctx nid kExpr
      unitVal = rawGo "gopurs_runtime.Value{}"
      kVar = "mapBatch_sk_" <> show rk.nextId
    in case unpackTupleKey context env.batchOrd (GoVar kVar) rk.exprType of
      Just u ->
        { stmts: flattenStmts rk.stmts <> [ GoAssign kVar rk.expr, GoCall (GoSelector (GoVar env.txVar) "Insert") [ u.k0, u.k1, u.kBox, unitVal ] ]
        , nextId: rk.nextId + 1
        }
      Nothing ->
        { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar env.txVar) "Insert") [ rk.expr, unitVal ] ]
        , nextId: rk.nextId
        }
  BatchAlter _ fExpr kExpr ->
    let
      rf = emitAlterCallback translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid fExpr
      rk = translateBatchKey translate context env ctx rf.nextId kExpr
      kVar = "mapBatch_ak_" <> show rk.nextId
    in case unpackTupleKey context env.batchOrd (GoVar kVar) rk.exprType of
      Just u ->
        { stmts: flattenStmts (rf.stmts <> rk.stmts) <> [ GoAssign kVar rk.expr, GoCall (GoSelector (GoVar env.txVar) "Alter") [ u.k0, u.k1, u.kBox, rf.expr ] ]
        , nextId: rk.nextId + 1
        }
      Nothing ->
        { stmts: flattenStmts (rf.stmts <> rk.stmts) <> [ GoCall (GoSelector (GoVar env.txVar) "Alter") [ rk.expr, rf.expr ] ]
        , nextId: rk.nextId
        }
  BatchUnion _ otherExpr ->
    let
      ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
      oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
    in
      { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar env.txVar) "UnionStr") [ oBox ] ]
      , nextId: ro.nextId
      }
  BatchUnionWith _ combExpr otherExpr ->
    let
      ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
      oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
    in
      if named "Data.Semiring" "intAdd" combExpr then
        { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar env.txVar) "UnionWithStrIntAdd") [ oBox ] ]
        , nextId: ro.nextId
        }
      else
        let rc = emitCombineCallback translate ctx ro.nextId combExpr
        in
          { stmts: flattenStmts (ro.stmts <> rc.stmts) <> [ GoCall (GoSelector (GoVar env.txVar) "UnionWithStr") [ oBox, rc.expr ] ]
          , nextId: rc.nextId
          }

buildBatchCmpSetup
  :: TranslateExpr -> ExprContext -> BatchTxEnv -> String -> String -> String -> Int
  -> { preStmts :: StmtTree, txInit :: Array GoExpr, nextId :: Int }
buildBatchCmpSetup translate context env suffix elemsVar takeStr startId = case env.batchOrd of
  BatchInt ->
    case env.mbTypedBatchSpec of
      Just spec ->
        let boxVar = "mapBatch_box_" <> suffix
        in
          { preStmts: StmtEmpty
          , txInit:
              [ GoAssign boxVar spec.boxFn
              , rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginIntTyped(_init, len(" <> elemsVar <> "), " <> boxVar <> ")")
              ]
          , nextId: startId
          }
      Nothing ->
        { preStmts: StmtEmpty
        , txInit: [ rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginInt(_init)") ]
        , nextId: startId
        }
  BatchStr ->
    case env.mbTypedBatchSpec of
      Just spec ->
        let boxVar = "mapBatch_box_" <> suffix
        in
          { preStmts: StmtEmpty
          , txInit:
              [ GoAssign boxVar spec.boxFn
              , rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginStrTyped(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> boxVar <> ")")
              ]
          , nextId: startId
          }
      Nothing ->
        { preStmts: StmtEmpty
        , txInit: [ rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ")") ]
        , nextId: startId
        }
  BatchTupleIntStr ->
    let extVar = "mapBatch_ext_" <> suffix
    in
      { preStmts: StmtEmpty
      , txInit:
          [ GoAssign extVar emitTupleISExtractFunc
          , rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginTupleIntStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> extVar <> ")")
          ]
      , nextId: startId
      }
  BatchTupleIntInt ->
    let extVar = "mapBatch_ext_" <> suffix
    in
      { preStmts: StmtEmpty
      , txInit:
          [ GoAssign extVar emitTupleIIExtractFunc
          , rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginTupleIntInt(_init, " <> extVar <> ")")
          ]
      , nextId: startId
      }
  BatchCmp mbD cArg ->
    let
      cmp = emitOrdCmpFunc translate context startId mbD cArg
      cmpVar = "mapBatch_cmp_" <> suffix
    in
      { preStmts: cmp.stmts <> StmtLeaf (GoAssign cmpVar cmp.cmpExpr) <> StmtLeaf (GoMutate "_" (GoVar cmpVar))
      , txInit: [ rawGo (env.txVar <> " := gopurs_runtime.OrdMapBeginCmp(_init, " <> cmpVar <> ")") ]
      , nextId: cmp.nextId
      }

emitBatchCondLookup
  :: TranslateExpr -> ExprContext -> BatchTxEnv -> ExprContext -> ExprContext -> Int -> CondLookupRec
  -> { stmts :: Array GoExpr, nextId :: Int }
emitBatchCondLookup translate context@{ codegenStateRef, modNameStr } env elemCtx boxedElemCtx startId rec =
  let
    letAcc = Foldable.foldl
      (\st item ->
        let
          rl = translate (childContext st.ctx Nothing) st.nid item.val
          vName = localId item.ident item.lvl <> "_mbc_" <> show rl.nextId
          b2 = Map.insert (localId item.ident item.lvl) { name: vName, goType: rl.exprType } st.ctx.bound
        in
          { ctx: st.ctx { bound = b2 }
          , stmts: st.stmts <> flattenStmts rl.stmts <> [ GoAssign vName rl.expr, GoMutate "_" (GoVar vName) ]
          , nid: rl.nextId + 1
          })
      { ctx: elemCtx, stmts: [], nid: startId }
      rec.condLets
    rk = translateBatchKey translate context env letAcc.ctx letAcc.nid rec.lookupKey
    lkSuffix = show rk.nextId
    lkValVar = "mapBatch_lv_" <> lkSuffix
    lkOkVar = "mapBatch_ok_" <> lkSuffix
    lkStructVar = "mapBatch_lk_" <> lkSuffix
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    condBound = Map.insert (localId rec.lookupIdent rec.lookupLvl) { name: lkStructVar, goType: maybeStructTy } letAcc.ctx.bound
    rCond = translate (childContext (letAcc.ctx { bound = condBound }) (Just Boolean)) (rk.nextId + 1) rec.condBody
    condBool = coerceGoExpr codegenStateRef modNameStr rCond.expr rCond.exprType TypeBool
    rThen = emitBatchLeaf translate context env boxedElemCtx rCond.nextId rec.thenOp
    rElse = emitBatchLeaf translate context env boxedElemCtx rThen.nextId rec.elseOp
    kVar = "mapBatch_k_" <> lkSuffix
    lkStmts = case unpackTupleKey context env.batchOrd (GoVar kVar) rk.exprType of
      Just u ->
        flattenStmts rk.stmts
          <> [ GoAssign kVar rk.expr
             , GoAssign ("mapBatch_k0_" <> lkSuffix) u.k0
             , GoAssign ("mapBatch_k1_" <> lkSuffix) u.k1
             , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> env.txVar <> ".Lookup(mapBatch_k0_" <> lkSuffix <> ", mapBatch_k1_" <> lkSuffix <> ")")
             , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
             , GoMutate "_" (GoVar lkStructVar)
             ]
      Nothing ->
        flattenStmts rk.stmts
          <> [ GoAssign kVar rk.expr
             , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> env.txVar <> ".Lookup(" <> kVar <> ")")
             , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
             , GoMutate "_" (GoVar lkStructVar)
             ]
  in
    { stmts: letAcc.stmts <> lkStmts <> flattenStmts rCond.stmts <> [ GoIfElse condBool rThen.stmts rElse.stmts ]
    , nextId: rElse.nextId
    }

emitBatchTx :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Level -> Maybe Ident -> BatchMapBody -> Maybe ExprResult
emitBatchTx translate context@{ codegenStateRef, modNameStr, localOrdKinds } nextId initArg arrArg elemLvl mbElemIdent batchBody = do
  let
    batchOrd = case batchBody of
      BatchSingle op -> case batchOrdOfLeaf op of
        Just o -> o
        Nothing -> BatchInt
      BatchCondLookup rec -> rec.ord
    -- Ensure comparator does not depend on loop element variable so we hoist it once.
    cmpDependsOnElem = case batchOrd of
      BatchCmp mbD cArg -> usesLevel elemLvl cArg || Foldable.any (usesLevel elemLvl) mbD
      _ -> false
  guard (not cmpDependsOnElem)
  let
    rInit = translate (childContext context Nothing) nextId initArg
    rArr = translate (childContext context Nothing) rInit.nextId arrArg
    initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
    suffix = show rArr.nextId
    elemId = localId mbElemIdent elemLvl
    elemVar = "mapBatch_el_" <> suffix
    elemsVar = "mapBatch_elems_" <> suffix
    txVar = "mapBatch_tx_" <> suffix
    takeStr = if isFreshOwnedMap modNameStr localOrdKinds initArg then "true" else "false"
    arrSpec = case rArr.exprType of
      TypeNativeArray elemGoTy ->
        { arrParamTy: TypeNativeArray elemGoTy, arrArgExpr: rArr.expr, elemGoTy, rangeExpr: "_arr" }
      _ ->
        let arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
        in if getExprType arrArg == Array Int then
          { arrParamTy: TypeValue, arrArgExpr: arrBox, elemGoTy: TypeInt64, rangeExpr: "gopurs_runtime.BorrowIntArray(_arr)" }
        else if getExprType arrArg == Array String then
          { arrParamTy: TypeValue, arrArgExpr: arrBox, elemGoTy: TypeString, rangeExpr: "gopurs_runtime.BorrowStringArray(_arr)" }
        else
          { arrParamTy: TypeValue, arrArgExpr: arrBox, elemGoTy: TypeValue, rangeExpr: "gopurs_runtime.ArrayValues(_arr)" }
    Tuple keyExpected keyGoTy = case batchOrd of
      BatchInt -> Tuple (Just Int) TypeInt64
      BatchStr -> Tuple (Just String) TypeString
      BatchTupleIntStr -> Tuple Nothing TypeValue
      BatchTupleIntInt -> Tuple Nothing TypeValue
      BatchCmp _ _ -> Tuple Nothing TypeValue
    elemCtx = (childContext context keyExpected)
      { bound = Map.insert elemId { name: elemVar, goType: arrSpec.elemGoTy } context.bound }
    boxedElemCtx = (childContext (context { bound = elemCtx.bound }) Nothing) { mbExpectedGoType = Just TypeValue }
    mbTypedBatchSpec = case batchOrd, batchBody of
      ord, BatchSingle (BatchInsert _ _ vExpr)
        | (case ord of
            BatchInt -> true
            BatchStr -> true
            _ -> false) ->
          case typedMapValSpecForExprType context (getExprType vExpr) of
            Just spec -> Just spec
            Nothing -> case unwrapTcoExpr vExpr of
              Local mbV vLvl | localId mbV vLvl == elemId -> typedMapValSpecForGoType context arrSpec.elemGoTy
              _ -> Nothing
      _, _ -> Nothing
    env = { batchOrd, txVar, keyExpected, keyGoTy, mbTypedBatchSpec }
    cmpSetup = buildBatchCmpSetup translate context env suffix elemsVar takeStr (rArr.nextId + 1)
    loopRes = case batchBody of
      BatchSingle op -> emitBatchLeaf translate context env boxedElemCtx cmpSetup.nextId op
      BatchCondLookup rec -> emitBatchCondLookup translate context env elemCtx boxedElemCtx cmpSetup.nextId rec
    blockStmts =
      [ rawGo (elemsVar <> " := " <> arrSpec.rangeExpr) ]
      <> cmpSetup.txInit
      <> [ GoForRange ("_, " <> elemVar <> " := range " <> elemsVar)
            (Array.cons (GoMutate "_" (GoVar elemVar)) loopRes.stmts)
         , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
         ]
  pure
    { stmts: rInit.stmts <> rArr.stmts <> cmpSetup.preStmts
    , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" arrSpec.arrParamTy ] blockStmts TypeValue) [ initBox, arrSpec.arrArgExpr ]
    , exprType: TypeValue
    , nextId: loopRes.nextId
    }

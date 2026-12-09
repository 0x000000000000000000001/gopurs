module Gopurs.Intrinsics.MapOps.Folds
  ( emitArrayFoldBatch
  , emitFilterWithKey
  , emitFoldl
  , emitIsEmpty
  , emitSize
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level, Pair(..))
import Gopurs.Intrinsics.MapOps.BulkOps (emitArrayToSet, extractArrayFoldl, isEmptyMapOrSet, isSpecializedFilterWithKey)
import Gopurs.Intrinsics.MapOps.ModifyOps (emitAlterCallback)
import Gopurs.Intrinsics.MapOps.OrdHelpers (emitOrdCmpFunc, emitTupleIIExtractFunc, emitTupleISExtractFunc, extractCompareIntDict, extractInlineOrdCompare, extractOrdKindWith, isCanonicalJust, isCanonicalNothing, isLocalLevel, named, namedIn, namedPrefix, namedPrefixIn, typedMapValSpecForExprType, typedMapValSpecForGoType, unpackTupleIIKey, unpackTupleISKey, usesLevel)
import Gopurs.Intrinsics.MapOps.PointOps (emitCombineCallback)

emitFilterWithKey :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFilterWithKey translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "filterWithKey" fn)
  Tuple predArg mapArg <- case args of
    [ _, pred, mp ] -> Just (Tuple pred mp)
    [ pred, mp ] | isSpecializedFilterWithKey modNameStr fn -> Just (Tuple pred mp)
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    suffix = show rm.nextId
    isStrKey = case getExprType mapArg of
      ADT _ _ [ String, _ ] -> true
      _ -> false
    kParamTy = if isStrKey then TypeString else TypeValue
    filterHelper = if isStrKey then "OrdMapFilterWithKeyStr" else "OrdMapFilterWithKey"
    inlinePred = case unwrapTcoExpr predArg of
      Abs p b ->
        let grouped = collectCurriedAbs p b
        in case NEA.toArray grouped.args of
          [ Tuple mbK kLvl, Tuple mbV vLvl ] ->
            let
              kVar = "mapFilt_k_" <> suffix
              vVar = "mapFilt_v_" <> suffix
              bodyCtx = (childContext context (Just Boolean))
                { bound = Map.insert (localId mbV vLvl) { name: vVar, goType: TypeValue }
                    (Map.insert (localId mbK kLvl) { name: kVar, goType: kParamTy } context.bound)
                }
              rBody = translate bodyCtx (rm.nextId + 1) grouped.body
              bExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
              cb = GoFuncBlock [ Tuple kVar kParamTy, Tuple vVar TypeValue ]
                (flattenStmts rBody.stmts <> [ GoReturn bExpr ]) TypeBool
            in Just { stmts: StmtEmpty, cb, nextId: rBody.nextId }
          _ -> Nothing
      _ -> Nothing
  case inlinePred of
    Just p ->
      pure
        { stmts: rm.stmts <> p.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") filterHelper) [ mBox, p.cb ]
        , exprType: TypeValue
        , nextId: p.nextId
        }
    Nothing ->
      let
        rp = translate (childContext context Nothing) rm.nextId predArg
        pVar = "mapFilt_fn_" <> show rp.nextId
        pBox = boxGoExpr codegenStateRef modNameStr rp.expr rp.exprType
        cb = GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_v" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar pVar, GoVar "_k", GoVar "_v" ]) "BoolVal") []) ] TypeBool
      in
        pure
          { stmts: rm.stmts <> rp.stmts <> StmtLeaf (GoAssign pVar pBox) <> StmtLeaf (GoMutate "_" (GoVar pVar))
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFilterWithKey") [ mBox, cb ]
          , exprType: TypeValue
          , nextId: rp.nextId + 1
          }
emitSize :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSize translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Map.Internal" "sizeImpl" fn || namedPrefix "Data.Map.Internal" "size" fn)
  mapArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  pure
    { stmts: rm.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapSize") [ mBox ]
    , exprType: TypeInt64
    , nextId: rm.nextId
    }
emitIsEmpty :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIsEmpty translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Map.Internal" "isEmpty" fn)
  mapArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  pure
    { stmts: rm.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapIsEmpty") [ mBox ]
    , exprType: TypeBool
    , nextId: rm.nextId
    }
data MapFoldKind = FoldMapValues | FoldSetKeys | FoldMapWithKey | FoldMapImpl
extractSetToList :: TcoExpr -> Maybe TcoExpr
extractSetToList expr =
  let Tuple fn spine = collectGoSpine expr
  in case unwrapTcoExpr fn, getGoSpineArgs spine of
    _, [ s ] | namedPrefix "Data.Set" "toList" fn -> Just s
    _, [ consArg, nilArg, arrArg ]
      | named "Data.Foldable" "foldrArray" fn && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    Accessor dict (GetProp "foldr"), [ consArg, nilArg, arrArg ]
      | named "Data.Foldable" "foldableArray" dict && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    _, [ dict, consArg, nilArg, arrArg ]
      | namedPrefix "Data.Foldable" "foldr" fn && named "Data.Foldable" "foldableArray" dict
          && isCanonicalListCons consArg && isCanonicalListNil nilArg ->
          extractKeysImpl arrArg
    _, _ -> Nothing
  where
  isCanonicalListCons e = case unwrapTcoExpr e of
    Var (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Cons")) -> true
    CtorDef _ (ProperName "List") (Ident "Cons") _ -> true
    _ -> false
  isCanonicalListNil e = case unwrapTcoExpr e of
    Var (Qualified (Just (ModuleName "Data.List.Types")) (Ident "Nil")) -> true
    CtorSaturated (Qualified (Just (ModuleName "Data.List.Types")) _) _ _ (Ident "Nil") [] -> true
    _ -> false
  extractKeysImpl arrExpr =
    let Tuple kFn kSpine = collectGoSpine arrExpr
    in case getGoSpineArgs kSpine of
      [ s ] | named "Data.Map.Internal" "keysImpl" kFn -> Just s
      _ -> Nothing
emitFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldl translate context nextId fn args = do
  { foldKind, stepArg, initArg, mapArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
      | named "Data.List.Types" "foldableList" dict
      , Just s <- extractSetToList m ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: s }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict
      , Just s <- extractSetToList m ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: s }
    Accessor dict (GetProp "foldlWithIndex"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.FoldableWithIndex" "foldlWithIndex" fn && named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, [ step, init, m ]
      | named "Data.Map.Internal" "foldlImpl" fn ->
        Just { foldKind: FoldMapImpl, stepArg: step, initArg: init, mapArg: m }
    _, _ -> Nothing
  case foldKind of
    FoldMapWithKey -> emitFoldlWithKey translate context nextId stepArg initArg mapArg
    FoldMapImpl -> do
      { args: params, body } <- case unwrapTcoExpr stepArg of
        Abs p b -> Just (collectCurriedAbs p b)
        _ -> Nothing
      case NEA.toArray params of
        [ accP, kP@(Tuple _ kLvl), vP ] ->
          if tcoMentionsLevel kLvl body then
            emitFoldlWithKeyParts translate context nextId { kParam: kP, lets: [], accParam: accP, vParam: vP, body } initArg mapArg
          else
            emitFoldl2 translate context nextId FoldMapValues accP vP body stepArg initArg mapArg
        _ -> Nothing
    _ -> do
      { args: params, body } <- case unwrapTcoExpr stepArg of
        Abs p b -> Just (collectCurriedAbs p b)
        _ -> Nothing
      case NEA.toArray params of
        [ accP, valP ] -> emitFoldl2 translate context nextId foldKind accP valP body stepArg initArg mapArg
        _ -> Nothing
tcoMentionsLevel :: Level -> TcoExpr -> Boolean
tcoMentionsLevel target (TcoExpr _ syn) = case syn of
  Local _ lvl -> lvl == target
  Abs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  UncurriedAbs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  UncurriedEffectAbs refs body -> not (Foldable.any (\(Tuple _ l) -> l == target) refs) && tcoMentionsLevel target body
  Let _ lvl val body -> tcoMentionsLevel target val || (lvl /= target && tcoMentionsLevel target body)
  EffectBind _ lvl val body -> tcoMentionsLevel target val || (lvl /= target && tcoMentionsLevel target body)
  LetRec lvl binds body -> lvl /= target && (Foldable.any (\(Tuple _ v) -> tcoMentionsLevel target v) binds || tcoMentionsLevel target body)
  _ -> Foldable.any (tcoMentionsLevel target) syn
emitFoldl2
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> MapFoldKind
  -> Tuple (Maybe Ident) Level
  -> Tuple (Maybe Ident) Level
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitFoldl2 translate context@{ codegenStateRef, modNameStr } nextId foldKind (Tuple mbAccIdent accLvl) (Tuple mbValIdent valLvl) body stepArg initArg mapArg = do
  let
    Tuple intHelper valHelper = case foldKind of
      FoldSetKeys -> Tuple "OrdMapFoldlKeysInt" "OrdMapFoldlKeysVal"
      _ -> Tuple "OrdMapFoldlInt" "OrdMapFoldlVal"
    rInit = translate (childContext context Nothing) nextId initArg
    rMap = translate (childContext context Nothing) rInit.nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
    suffix = show rMap.nextId
    accId = localId mbAccIdent accLvl
    valId = localId mbValIdent valLvl
    accVar = "mapFold_acc_" <> suffix
    valVar = "mapFold_val_" <> suffix
  if rInit.exprType == TypeInt64 then do
    let
      isIntSet = case foldKind of
        FoldSetKeys -> case getExprType mapArg of
          ADT _ _ [ Int, _ ] -> true
          ADT _ _ [ Int ] -> true
          _ -> case extractFuncType stepArg of
            Just { fArgs: [ _, Int ] } -> true
            _ -> false
        _ -> false
      Tuple helperFn valGoTy = if isIntSet
        then Tuple "OrdMapFoldlIntKeys" TypeInt64
        else Tuple intHelper TypeValue
      bodyCtx = (childContext context (Just Int))
        { bound = Map.insert valId { name: valVar, goType: valGoTy }
            (Map.insert accId { name: accVar, goType: TypeInt64 } context.bound)
        }
      rBody = translate bodyCtx (rMap.nextId + 1) body
      bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
      cb = GoFuncBlock [ Tuple accVar TypeInt64, Tuple valVar valGoTy ]
        (flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperFn) [ mBox, rInit.expr, cb ]
      , exprType: TypeInt64
      , nextId: rBody.nextId
      }
  else do
    let
      initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
      bodyCtx = (childContext context Nothing)
        { bound = Map.insert valId { name: valVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeValue } context.bound)
        }
      rBody = translate bodyCtx (rMap.nextId + 1) body
      bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
      cb = GoFuncBlock [ Tuple accVar TypeValue, Tuple valVar TypeValue ]
        (flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") valHelper) [ mBox, initBox, cb ]
      , exprType: TypeValue
      , nextId: rBody.nextId
      }
type FoldWithKeyParts =
  { kParam :: Tuple (Maybe Ident) Level
  , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  , accParam :: Tuple (Maybe Ident) Level
  , vParam :: Tuple (Maybe Ident) Level
  , body :: TcoExpr
  }
peelLetsToAbs2 :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr } -> TcoExpr -> Maybe { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }, accParam :: Tuple (Maybe Ident) Level, vParam :: Tuple (Maybe Ident) Level, body :: TcoExpr }
peelLetsToAbs2 acc expr = case unwrapTcoExpr expr of
  Let ident lvl val rest -> peelLetsToAbs2 (Array.snoc acc { ident, lvl, val }) rest
  Abs p b ->
    let grouped = collectCurriedAbs p b
    in case NEA.toArray grouped.args of
      [ accP, vP ] -> Just { lets: acc, accParam: accP, vParam: vP, body: grouped.body }
      _ -> Nothing
  _ -> Nothing
extractFoldlWithIndexStep :: TcoExpr -> Maybe FoldWithKeyParts
extractFoldlWithIndexStep stepArg = case unwrapTcoExpr stepArg of
  Abs p b ->
    let grouped = collectCurriedAbs p b
    in case NEA.toArray grouped.args of
      [ kP, accP, vP ] -> Just { kParam: kP, lets: [], accParam: accP, vParam: vP, body: grouped.body }
      [ kP ] -> do
        rest <- peelLetsToAbs2 [] grouped.body
        pure { kParam: kP, lets: rest.lets, accParam: rest.accParam, vParam: rest.vParam, body: rest.body }
      _ -> Nothing
  _ -> Nothing
emitFoldlWithKey :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitFoldlWithKey translate context nextId stepArg initArg mapArg = do
  parts <- extractFoldlWithIndexStep stepArg
  emitFoldlWithKeyParts translate context nextId parts initArg mapArg
emitFoldlWithKeyParts :: TranslateExpr -> ExprContext -> Int -> FoldWithKeyParts -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitFoldlWithKeyParts translate context@{ codegenStateRef, modNameStr } nextId parts initArg mapArg = do
  let
    rInit = translate (childContext context Nothing) nextId initArg
    rMap = translate (childContext context Nothing) rInit.nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
    suffix = show rMap.nextId
    Tuple mbK kLvl = parts.kParam
    Tuple mbAcc accLvl = parts.accParam
    Tuple mbV vLvl = parts.vParam
    kId = localId mbK kLvl
    accId = localId mbAcc accLvl
    vId = localId mbV vLvl
    kVar = "mapFoldI_k_" <> suffix
    accVar = "mapFoldI_acc_" <> suffix
    vVar = "mapFoldI_v_" <> suffix
    translateLets initCtx startId = Foldable.foldl
      (\st l ->
        let
          rl = translate st.ctx st.nid l.val
          lName = localId l.ident l.lvl <> "_mfi_" <> show rl.nextId
          lBound = Map.insert (localId l.ident l.lvl) { name: lName, goType: rl.exprType } st.ctx.bound
        in
          { ctx: st.ctx { bound = lBound }
          , stmts: st.stmts <> flattenStmts rl.stmts <> [ GoAssign lName rl.expr, GoMutate "_" (GoVar lName) ]
          , nid: rl.nextId + 1
          })
      { ctx: initCtx, stmts: [], nid: startId }
      parts.lets
  if rInit.exprType == TypeInt64 then do
    let
      isStrKey = case getExprType mapArg of
        ADT _ _ [ String, _ ] -> true
        _ -> false
      kParamTy = if isStrKey then TypeString else TypeValue
      foldHelper = if isStrKey then "OrdMapFoldlWithKeyStrInt" else "OrdMapFoldlWithKeyInt"
      kCtx = (childContext context Nothing) { bound = Map.insert kId { name: kVar, goType: kParamTy } context.bound }
      letRes = translateLets kCtx (rMap.nextId + 1)
      bodyCtx = (letRes.ctx { mbExpectedExprType = Just Int })
        { bound = Map.insert vId { name: vVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeInt64 } letRes.ctx.bound)
        }
      rBody = translate bodyCtx letRes.nid parts.body
      bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
      cb = GoFuncBlock [ Tuple kVar kParamTy, Tuple accVar TypeInt64, Tuple vVar TypeValue ]
        (letRes.stmts <> flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") foldHelper) [ mBox, rInit.expr, cb ]
      , exprType: TypeInt64
      , nextId: rBody.nextId
      }
  else do
    let
      initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
      kCtx = (childContext context Nothing) { bound = Map.insert kId { name: kVar, goType: TypeValue } context.bound }
      letRes = translateLets kCtx (rMap.nextId + 1)
      bodyCtx = letRes.ctx
        { bound = Map.insert vId { name: vVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeValue } letRes.ctx.bound)
        }
      rBody = translate bodyCtx letRes.nid parts.body
      bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
      -- Note: OrdMapFoldlWithKeyVal callback signature is (acc, k, v) -> acc.
      cb = GoFuncBlock [ Tuple accVar TypeValue, Tuple kVar TypeValue, Tuple vVar TypeValue ]
        (letRes.stmts <> flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFoldlWithKeyVal") [ mBox, initBox, cb ]
      , exprType: TypeValue
      , nextId: rBody.nextId
      }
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
data BatchMapBody
  = BatchSingle BatchLeafOp
  | BatchCondLookup
      { ord :: BatchOrd
      , condLets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
      , lookupIdent :: Maybe Ident
      , lookupLvl :: Level
      , lookupKey :: TcoExpr
      , condBody :: TcoExpr
      , thenOp :: BatchLeafOp
      , elseOp :: BatchLeafOp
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
  :: String
  -> Map.Map String KeyOrd
  -> Level
  -> Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  -> TcoExpr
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
emitArrayFoldBatch translate context@{ codegenStateRef, modNameStr, localOrdKinds } nextId fn args = do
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
  where
  emitBatchTx :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Level -> Maybe Ident -> BatchMapBody -> Maybe ExprResult
  emitBatchTx _ _ _ initArg arrArg elemLvl mbElemIdent batchBody = do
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
            { arrParamTy: TypeNativeArray elemGoTy
            , arrArgExpr: rArr.expr
            , elemGoTy
            , rangeExpr: "_arr"
            }
          _ ->
            let arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
            in if getExprType arrArg == Array Int then
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeInt64
              , rangeExpr: "gopurs_runtime.BorrowIntArray(_arr)"
              }
            else if getExprType arrArg == Array String then
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeString
              , rangeExpr: "gopurs_runtime.BorrowStringArray(_arr)"
              }
            else
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeValue
              , rangeExpr: "gopurs_runtime.ArrayValues(_arr)"
              }
        Tuple keyExpected keyGoTy = case batchOrd of
          BatchInt -> Tuple (Just Int) TypeInt64
          BatchStr -> Tuple (Just String) TypeString
          BatchTupleIntStr -> Tuple Nothing TypeValue
          BatchTupleIntInt -> Tuple Nothing TypeValue
          BatchCmp _ _ -> Tuple Nothing TypeValue
        elemCtx = (childContext context keyExpected)
          { bound = Map.insert elemId { name: elemVar, goType: arrSpec.elemGoTy } context.bound }
        boxedElemCtx = (childContext (context { bound = elemCtx.bound }) Nothing) { mbExpectedGoType = Just TypeValue }
        translateKey ctx nid kExpr = case batchOrd of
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
            let rk = translate (ctx { mbExpectedExprType = keyExpected, mbExpectedGoType = Nothing }) nid kExpr
            in { stmts: rk.stmts, expr: coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy, exprType: keyGoTy, nextId: rk.nextId }
        mbTypedBatchSpec = case batchOrd, batchBody of
          BatchInt, BatchSingle (BatchInsert _ _ vExpr) ->
            case typedMapValSpecForExprType context (getExprType vExpr) of
              Just spec -> Just spec
              Nothing -> case unwrapTcoExpr vExpr of
                Local mbV vLvl | localId mbV vLvl == elemId -> typedMapValSpecForGoType context arrSpec.elemGoTy
                _ -> Nothing
          BatchStr, BatchSingle (BatchInsert _ _ vExpr) ->
            case typedMapValSpecForExprType context (getExprType vExpr) of
              Just spec -> Just spec
              Nothing -> case unwrapTcoExpr vExpr of
                Local mbV vLvl | localId mbV vLvl == elemId -> typedMapValSpecForGoType context arrSpec.elemGoTy
                _ -> Nothing
          _, _ -> Nothing
        emitLeaf ctx nid = case _ of
          BatchNoOp -> { stmts: [], nextId: nid }
          BatchDelete _ kExpr ->
            let rk = translateKey ctx nid kExpr
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_dk_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Delete") [ u.k0, u.k1 ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_dk_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Delete") [ u.k0, u.k1 ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Delete") [ rk.expr ] ]
                , nextId: rk.nextId
                }
          BatchInsert _ kExpr vExpr ->
            let
              rk = translateKey ctx nid kExpr
              valCtx = case mbTypedBatchSpec of
                Just spec -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just spec.goType }
                Nothing -> ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
              rv = translate valCtx rk.nextId vExpr
            in case mbTypedBatchSpec of
              Just spec ->
                let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
                in
                  { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, vTyped ] ]
                  , nextId: rv.nextId
                  }
              Nothing ->
                let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
                in case batchOrd of
                  BatchTupleIntStr ->
                    let
                      kVar = "mapBatch_ik_" <> show rv.nextId
                      u = unpackTupleISKey context (GoVar kVar) rk.exprType
                    in
                      { stmts: flattenStmts (rk.stmts <> rv.stmts)
                          <> [ GoAssign kVar rk.expr
                             , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, vBox ]
                             ]
                      , nextId: rv.nextId + 1
                      }
                  BatchTupleIntInt ->
                    let
                      kVar = "mapBatch_ik_" <> show rv.nextId
                      u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                    in
                      { stmts: flattenStmts (rk.stmts <> rv.stmts)
                          <> [ GoAssign kVar rk.expr
                             , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, vBox ]
                             ]
                      , nextId: rv.nextId + 1
                      }
                  _ ->
                    { stmts: flattenStmts (rk.stmts <> rv.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, vBox ] ]
                    , nextId: rv.nextId
                    }
          BatchSetInsert _ kExpr ->
            let
              rk = translateKey ctx nid kExpr
              unitVal = rawGo "gopurs_runtime.Value{}"
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_sk_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, unitVal ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_sk_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts rk.stmts
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Insert") [ u.k0, u.k1, u.kBox, unitVal ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ rk.expr, unitVal ] ]
                , nextId: rk.nextId
                }
          BatchAlter _ fExpr kExpr ->
            let
              rf = emitAlterCallback translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nid fExpr
              rk = translateKey ctx rf.nextId kExpr
            in case batchOrd of
              BatchTupleIntStr ->
                let
                  kVar = "mapBatch_ak_" <> show rk.nextId
                  u = unpackTupleISKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts (rf.stmts <> rk.stmts)
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Alter") [ u.k0, u.k1, u.kBox, rf.expr ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              BatchTupleIntInt ->
                let
                  kVar = "mapBatch_ak_" <> show rk.nextId
                  u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                in
                  { stmts: flattenStmts (rf.stmts <> rk.stmts)
                      <> [ GoAssign kVar rk.expr
                         , GoCall (GoSelector (GoVar txVar) "Alter") [ u.k0, u.k1, u.kBox, rf.expr ]
                         ]
                  , nextId: rk.nextId + 1
                  }
              _ ->
                { stmts: flattenStmts (rf.stmts <> rk.stmts) <> [ GoCall (GoSelector (GoVar txVar) "Alter") [ rk.expr, rf.expr ] ]
                , nextId: rk.nextId
                }
          BatchUnion _ otherExpr ->
            let
              ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
              oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
            in
              { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar txVar) "UnionStr") [ oBox ] ]
              , nextId: ro.nextId
              }
          BatchUnionWith _ combExpr otherExpr ->
            let
              ro = translate (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue }) nid otherExpr
              oBox = boxGoExpr codegenStateRef modNameStr ro.expr ro.exprType
            in
              if named "Data.Semiring" "intAdd" combExpr then
                { stmts: flattenStmts ro.stmts <> [ GoCall (GoSelector (GoVar txVar) "UnionWithStrIntAdd") [ oBox ] ]
                , nextId: ro.nextId
                }
              else
                let rc = emitCombineCallback translate ctx ro.nextId combExpr
                in
                  { stmts: flattenStmts (ro.stmts <> rc.stmts) <> [ GoCall (GoSelector (GoVar txVar) "UnionWithStr") [ oBox, rc.expr ] ]
                  , nextId: rc.nextId
                  }
        cmpSetup = case batchOrd of
          BatchInt ->
            case mbTypedBatchSpec of
              Just spec ->
                let boxVar = "mapBatch_box_" <> suffix
                in
                  { preStmts: StmtEmpty
                  , txInit:
                      [ GoAssign boxVar spec.boxFn
                      , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginIntTyped(_init, len(" <> elemsVar <> "), " <> boxVar <> ")")
                      ]
                  , nextId: rArr.nextId + 1
                  }
              Nothing ->
                { preStmts: StmtEmpty
                , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginInt(_init)") ]
                , nextId: rArr.nextId + 1
                }
          BatchStr ->
            case mbTypedBatchSpec of
              Just spec ->
                let boxVar = "mapBatch_box_" <> suffix
                in
                  { preStmts: StmtEmpty
                  , txInit:
                      [ GoAssign boxVar spec.boxFn
                      , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginStrTyped(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> boxVar <> ")")
                      ]
                  , nextId: rArr.nextId + 1
                  }
              Nothing ->
                { preStmts: StmtEmpty
                , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ")") ]
                , nextId: rArr.nextId + 1
                }
          BatchTupleIntStr ->
            let extVar = "mapBatch_ext_" <> suffix
            in
              { preStmts: StmtEmpty
              , txInit:
                  [ GoAssign extVar emitTupleISExtractFunc
                  , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginTupleIntStrCap(_init, len(" <> elemsVar <> "), " <> takeStr <> ", " <> extVar <> ")")
                  ]
              , nextId: rArr.nextId + 1
              }
          BatchTupleIntInt ->
            let extVar = "mapBatch_ext_" <> suffix
            in
              { preStmts: StmtEmpty
              , txInit:
                  [ GoAssign extVar emitTupleIIExtractFunc
                  , rawGo (txVar <> " := gopurs_runtime.OrdMapBeginTupleIntInt(_init, " <> extVar <> ")")
                  ]
              , nextId: rArr.nextId + 1
              }
          BatchCmp mbD cArg ->
            let
              cmp = emitOrdCmpFunc translate context (rArr.nextId + 1) mbD cArg
              cmpVar = "mapBatch_cmp_" <> suffix
            in
              { preStmts: cmp.stmts <> StmtLeaf (GoAssign cmpVar cmp.cmpExpr) <> StmtLeaf (GoMutate "_" (GoVar cmpVar))
              , txInit: [ rawGo (txVar <> " := gopurs_runtime.OrdMapBeginCmp(_init, " <> cmpVar <> ")") ]
              , nextId: cmp.nextId
              }
        loopRes = case batchBody of
          BatchSingle op -> emitLeaf boxedElemCtx cmpSetup.nextId op
          BatchCondLookup rec ->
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
                { ctx: elemCtx, stmts: [], nid: cmpSetup.nextId }
                rec.condLets
              rk = translateKey letAcc.ctx letAcc.nid rec.lookupKey
              lkSuffix = show rk.nextId
              lkValVar = "mapBatch_lv_" <> lkSuffix
              lkOkVar = "mapBatch_ok_" <> lkSuffix
              lkStructVar = "mapBatch_lk_" <> lkSuffix
              maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
              condBound = Map.insert (localId rec.lookupIdent rec.lookupLvl) { name: lkStructVar, goType: maybeStructTy } letAcc.ctx.bound
              rCond = translate (childContext (letAcc.ctx { bound = condBound }) (Just Boolean)) (rk.nextId + 1) rec.condBody
              condBool = coerceGoExpr codegenStateRef modNameStr rCond.expr rCond.exprType TypeBool
              rThen = emitLeaf boxedElemCtx rCond.nextId rec.thenOp
              rElse = emitLeaf boxedElemCtx rThen.nextId rec.elseOp
              lkStmts = case batchOrd of
                BatchTupleIntStr ->
                  let
                    kVar = "mapBatch_k_" <> lkSuffix
                    u = unpackTupleISKey context (GoVar kVar) rk.exprType
                  in flattenStmts rk.stmts
                    <> [ GoAssign kVar rk.expr
                       , GoAssign ("mapBatch_k0_" <> lkSuffix) u.k0
                       , GoAssign ("mapBatch_k1_" <> lkSuffix) u.k1
                       , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k0_" <> lkSuffix <> ", mapBatch_k1_" <> lkSuffix <> ")")
                       , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                       , GoMutate "_" (GoVar lkStructVar)
                       ]
                BatchTupleIntInt ->
                  let
                    kVar = "mapBatch_k_" <> lkSuffix
                    u = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in flattenStmts rk.stmts
                    <> [ GoAssign kVar rk.expr
                       , GoAssign ("mapBatch_k0_" <> lkSuffix) u.k0
                       , GoAssign ("mapBatch_k1_" <> lkSuffix) u.k1
                       , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k0_" <> lkSuffix <> ", mapBatch_k1_" <> lkSuffix <> ")")
                       , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                       , GoMutate "_" (GoVar lkStructVar)
                       ]
                _ -> flattenStmts rk.stmts
                  <> [ GoAssign ("mapBatch_k_" <> lkSuffix) rk.expr
                     , rawGo (lkValVar <> ", " <> lkOkVar <> " := " <> txVar <> ".Lookup(mapBatch_k_" <> lkSuffix <> ")")
                     , GoAssign lkStructVar (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar lkValVar, GoVar lkOkVar ])
                     , GoMutate "_" (GoVar lkStructVar)
                     ]
            in
              { stmts: letAcc.stmts <> lkStmts <> flattenStmts rCond.stmts <> [ GoIfElse condBool rThen.stmts rElse.stmts ]
              , nextId: rElse.nextId
              }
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

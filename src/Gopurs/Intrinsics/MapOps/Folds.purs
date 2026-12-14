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
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.MapOps.BulkOps (isSpecializedFilterWithKey)
import Gopurs.Intrinsics.MapOps.Folds.ArrayBatch as ArrayBatch
import Gopurs.Intrinsics.MapOps.OrdHelpers (named, namedPrefix, namedPrefixIn)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

emitArrayFoldBatch :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitArrayFoldBatch = ArrayBatch.emitArrayFoldBatch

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
  _ -> Syn.anySyntaxChild (tcoMentionsLevel target) syn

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

peelLetsToAbs2
  :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  -> TcoExpr
  -> Maybe { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }, accParam :: Tuple (Maybe Ident) Level, vParam :: Tuple (Maybe Ident) Level, body :: TcoExpr }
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

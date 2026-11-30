module Gopurs.MapOps
  ( emit
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level)

data KeyOrd = OrdInt | OrdString | OrdNumber

isPureAdtMap :: ExprContext -> Boolean
isPureAdtMap context =
  Map.member "Data_Map_Internal.Node" context.metadata.ctorTypes
    || Map.member "Data_Map_Internal.Leaf" context.metadata.ctorTypes

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args
  | isPureAdtMap context = Nothing
  | otherwise =
      case emitLookup translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitInsert translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitDelete translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitSize translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitIsEmpty translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitFoldl translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> emitArrayFoldBatch translate context nextId fn args

namedIn :: String -> String -> String -> TcoExpr -> Boolean
namedIn currentMod modName name expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName modName) || (target.mbMod == Nothing && currentMod == String.replaceAll (Pattern ".") (Replacement "_") modName))
      && target.name == name
  Nothing -> false

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefixIn :: String -> String -> String -> TcoExpr -> Boolean
namedPrefixIn currentMod modName base expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName modName) || (target.mbMod == Nothing && currentMod == String.replaceAll (Pattern ".") (Replacement "_") modName))
      && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

extractOrdKind :: TcoExpr -> Maybe KeyOrd
extractOrdKind expr
  | named "Data.Ord" "ordInt" expr = Just OrdInt
  | named "Data.Ord" "ordString" expr = Just OrdString
  | named "Data.Ord" "ordNumber" expr = Just OrdNumber
  | otherwise = case collectGoSpine expr of
      Tuple fn spine ->
        let args = getGoSpineArgs spine
        in case args of
          [ ordDict ] | namedPrefix "Data.Map.Internal" "compareInt" fn -> extractOrdKind ordDict
          _ -> Nothing

extractCompareIntDict :: String -> TcoExpr -> Maybe TcoExpr
extractCompareIntDict currentMod expr = case collectGoSpine expr of
  Tuple fn spine -> case getGoSpineArgs spine of
    [ ordDict ] | namedPrefixIn currentMod "Data.Map.Internal" "compareInt" fn -> Just ordDict
    _ -> Nothing

orderingLtHash :: String
orderingLtHash = hashString "Data_Data_Ordering_LT"

orderingEqHash :: String
orderingEqHash = hashString "Data_Data_Ordering_EQ"

ordCmpClosure :: String
ordCmpClosure =
  "func(_a, _b gopurs_runtime.Value) int { switch uint32(gopurs_runtime.Apply2(_cmpFn, _a, _b).IntVal) { case "
    <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 } }"

usesLevel :: Level -> TcoExpr -> Boolean
usesLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  syntax -> Foldable.any (usesLevel target) syntax

-- ---- 1. Data.Map.Internal.lookupImpl / lookup ----

emitLookup :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLookup translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ justArg, nothingArg, cmpArg, k, m ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          case extractOrdKind cmpArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ justArg, nothingArg, cmpArg ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          Just (emitPartialLookup (extractOrdKind cmpArg) (extractCompareIntDict modNameStr cmpArg) cmpArg)
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "lookup" fn ->
          case extractOrdKind ordArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
  emitPartialLookup mbKind mbDict cmpArg = case mbKind of
    Just kind ->
      let
        helperName = case kind of
          OrdInt -> "OrdMapLookupInt"
          OrdString -> "OrdMapLookupStr"
          OrdNumber -> "OrdMapLookupNum"
        keyRead = case kind of
          OrdInt -> "_k.IntVal"
          OrdString -> "_k.StrVal()"
          OrdNumber -> "_k.FloatVal()"
        bodyStmts =
          [ rawGo ("_v, _ok := gopurs_runtime." <> helperName <> "(" <> keyRead <> ", _m)")
          , GoIfElse (GoVar "_ok")
              [ GoReturn (rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v})}")) ]
              [ GoReturn (rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> "}")) ]
          ]
      in
        { stmts: StmtEmpty
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
            [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ] bodyStmts TypeValue ]
        , exprType: TypeValue
        , nextId
        }
    Nothing ->
      let
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        rc = case mbDict of
          Just dictArg -> translate boxedCtx nextId dictArg
          Nothing -> translate (childContext context Nothing) nextId cmpArg
        cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
        justRet = rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> ", UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v})}")
        nothingRet = rawGo ("gopurs_runtime.Value{Type: 9, IntVal: " <> hashString "Data_Data_Maybe_Just" <> "}")
        closureExpr = case mbDict of
          Just _ ->
            GoCall (GoFuncBlock [ Tuple "_dict" TypeValue ]
              [ rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
              , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
                  [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
                      [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
                      , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn nothingRet ] []
                      , rawGo ("_v, _ok := _om.LookupCmp(_k, " <> ordCmpClosure <> ")")
                      , GoIfElse (GoVar "_ok") [ GoReturn justRet ] [ GoReturn nothingRet ]
                      ] TypeValue ])
              ] TypeValue) [ cBox ]
          Nothing ->
            GoCall (GoFuncBlock [ Tuple "_cmp" TypeValue ]
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
                  [ GoFuncBlock [ Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
                      [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
                      , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn nothingRet ] []
                      , rawGo "_v, _ok := _om.LookupCmp(_k, func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_cmp, _a, _b).IntVal) })"
                      , GoIfElse (GoVar "_ok") [ GoReturn justRet ] [ GoReturn nothingRet ]
                      ] TypeValue ])
              ] TypeValue) [ cBox ]
      in
        { stmts: rc.stmts
        , expr: closureExpr
        , exprType: TypeValue
        , nextId: rc.nextId
        }
  emitTypedLookup kind keyArg mapArg =
    let
      keyExpected = case kind of
        OrdInt -> Int
        OrdString -> String
        OrdNumber -> Number
      keyGoTy = case kind of
        OrdInt -> TypeInt64
        OrdString -> TypeString
        OrdNumber -> TypeFloat64
      helperName = case kind of
        OrdInt -> "OrdMapLookupInt"
        OrdString -> "OrdMapLookupStr"
        OrdNumber -> "OrdMapLookupNum"
      rk = translate (childContext context (Just keyExpected)) nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      lookupCall = GoCall (GoFuncBlock [ Tuple "_k" keyGoTy, Tuple "_m" TypeValue ]
        [ rawGo ("_v, _ok := gopurs_runtime." <> helperName <> "(_k, _m)")
        , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ] maybeStructTy) [ kCoerced, mBox ]
    in
      { stmts: rk.stmts <> rm.stmts
      , expr: lookupCall
      , exprType: maybeStructTy
      , nextId: rm.nextId
      }
  emitCustomCmpLookup mbDict cmpArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      rk = translate boxedCtx rc.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      rc = case mbDict of
        Just dictArg -> translate boxedCtx nextId dictArg
        Nothing -> translate (childContext context Nothing) nextId cmpArg
      cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
      lookupCall = case mbDict of
        Just _ ->
          GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
            [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
            , GoIfElse (rawGo "_om.Size() == 0")
                [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]) ] []
            , rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
            , rawGo ("_v, _ok := _om.LookupCmp(_k, " <> ordCmpClosure <> ")")
            , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
            ] maybeStructTy) [ cBox, kBox, mBox ]
        Nothing ->
          GoCall (GoFuncBlock [ Tuple "_cmp" TypeValue, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
            [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
            , GoIfElse (rawGo "_om.Size() == 0")
                [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]) ] []
            , rawGo "_v, _ok := _om.LookupCmp(_k, func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_cmp, _a, _b).IntVal) })"
            , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
            ] maybeStructTy) [ cBox, kBox, mBox ]
    in
      { stmts: rc.stmts <> rk.stmts <> rm.stmts
      , expr: lookupCall
      , exprType: maybeStructTy
      , nextId: rm.nextId
      }

-- ---- 2. Data.Map.Internal.insertImpl / insert ----

emitInsert :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInsert translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, v, m ] | namedIn modNameStr "Data.Map.Internal" "insertImpl" fn ->
      case extractOrdKind cmpArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (extractCompareIntDict modNameStr cmpArg) cmpArg k v m)
    [ ordArg, k, v, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "insert" fn ->
      case extractOrdKind ordArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (Just ordArg) ordArg k v m)
    _ -> Nothing
  where
  emitTypedInsert kind keyArg valArg mapArg =
    let
      keyExpected = case kind of
        OrdInt -> Int
        OrdString -> String
        OrdNumber -> Number
      keyGoTy = case kind of
        OrdInt -> TypeInt64
        OrdString -> TypeString
        OrdNumber -> TypeFloat64
      helperName = case kind of
        OrdInt -> "OrdMapInsertInt"
        OrdString -> "OrdMapInsertStr"
        OrdNumber -> "OrdMapInsertNum"
      rk = translate (childContext context (Just keyExpected)) nextId keyArg
      rv = translate (childContext context Nothing) rk.nextId valArg
      rm = translate (childContext context Nothing) rv.nextId mapArg
      kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
      vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    in
      { stmts: rk.stmts <> rv.stmts <> rm.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, vBox, mBox ]
      , exprType: TypeValue
      , nextId: rm.nextId
      }
  emitCustomCmpInsert mbDict cmpArg keyArg valArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      rc = case mbDict of
        Just dictArg -> translate boxedCtx nextId dictArg
        Nothing -> translate (childContext context Nothing) nextId cmpArg
      rk = translate boxedCtx rc.nextId keyArg
      rv = translate boxedCtx rk.nextId valArg
      rm = translate (childContext context Nothing) rv.nextId mapArg
      cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      insertCall = case mbDict of
        Just _ ->
          GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_k" TypeValue, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
            [ rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
            , GoReturn (rawGo ("gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).InsertCmp(_k, _v, " <> ordCmpClosure <> "))"))
            ] TypeValue) [ cBox, kBox, vBox, mBox ]
        Nothing ->
          GoCall (GoFuncBlock [ Tuple "_cmp" TypeValue, Tuple "_k" TypeValue, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
            [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).InsertCmp(_k, _v, func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_cmp, _a, _b).IntVal) }))")
            ] TypeValue) [ cBox, kBox, vBox, mBox ]
    in
      { stmts: rc.stmts <> rk.stmts <> rv.stmts <> rm.stmts
      , expr: insertCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }

-- ---- 3. Data.Map.Internal.deleteImpl / delete ----

emitDelete :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDelete translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, m ] | namedIn modNameStr "Data.Map.Internal" "deleteImpl" fn ->
      case extractOrdKind cmpArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "delete" fn ->
      case extractOrdKind ordArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  emitTypedDelete kind keyArg mapArg =
    let
      keyExpected = case kind of
        OrdInt -> Int
        OrdString -> String
        OrdNumber -> Number
      keyGoTy = case kind of
        OrdInt -> TypeInt64
        OrdString -> TypeString
        OrdNumber -> TypeFloat64
      helperName = case kind of
        OrdInt -> "OrdMapDeleteInt"
        OrdString -> "OrdMapDeleteStr"
        OrdNumber -> "OrdMapDeleteNum"
      rk = translate (childContext context (Just keyExpected)) nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    in
      { stmts: rk.stmts <> rm.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, mBox ]
      , exprType: TypeValue
      , nextId: rm.nextId
      }
  emitCustomCmpDelete mbDict cmpArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      rc = case mbDict of
        Just dictArg -> translate boxedCtx nextId dictArg
        Nothing -> translate (childContext context Nothing) nextId cmpArg
      rk = translate boxedCtx rc.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      deleteCall = case mbDict of
        Just _ ->
          GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
            [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
            , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om)") ] []
            , rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
            , GoReturn (rawGo ("gopurs_runtime.OrdMapVal(_om.DeleteCmp(_k, " <> ordCmpClosure <> "))"))
            ] TypeValue) [ cBox, kBox, mBox ]
        Nothing ->
          GoCall (GoFuncBlock [ Tuple "_cmp" TypeValue, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
            [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
            , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om)") ] []
            , GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om.DeleteCmp(_k, func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_cmp, _a, _b).IntVal) }))")
            ] TypeValue) [ cBox, kBox, mBox ]
    in
      { stmts: rc.stmts <> rk.stmts <> rm.stmts
      , expr: deleteCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }

-- ---- 4. Data.Map.Internal.sizeImpl / size & isEmpty ----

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

-- ---- 5. Data.Map.Internal.foldableMap.foldl ----

emitFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldl translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { stepArg, initArg, mapArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableMap" dict ->
        Just { stepArg: step, initArg: init, mapArg: m }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Map.Internal" "foldableMap" dict ->
        Just { stepArg: step, initArg: init, mapArg: m }
    _, _ -> Nothing
  { args: params, body } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray params of
    [ Tuple mbAccIdent accLvl, Tuple mbValIdent valLvl ] -> do
      let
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
          bodyCtx = (childContext context (Just Int))
            { bound = Map.insert valId { name: valVar, goType: TypeValue }
                (Map.insert accId { name: accVar, goType: TypeInt64 } context.bound)
            }
          rBody = translate bodyCtx (rMap.nextId + 1) body
          bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
          cb = GoFuncBlock [ Tuple accVar TypeInt64, Tuple valVar TypeValue ]
            (flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
        pure
          { stmts: rInit.stmts <> rMap.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFoldlInt") [ mBox, rInit.expr, cb ]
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
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFoldlVal") [ mBox, initBox, cb ]
          , exprType: TypeValue
          , nextId: rBody.nextId
          }
    _ -> Nothing

-- ---- 6. General Linear-Accumulator Transient COW Batch Loops ----
-- Recognizes Array.foldl (\m x -> Map.insert/delete ... m) initMap arr
-- when intermediate maps are linearly owned (m only passed to insert/delete).

data BatchMapOp
  = BatchInsert KeyOrd TcoExpr TcoExpr
  | BatchDelete KeyOrd TcoExpr

matchBatchBody :: Level -> TcoExpr -> Maybe BatchMapOp
matchBatchBody mapLvl body = case collectGoSpine body of
  Tuple fn spine ->
    let args = getGoSpineArgs spine
    in case args of
      [ cmpArg, k, v, m ] | named "Data.Map.Internal" "insertImpl" fn -> do
        guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v))
        kind <- extractOrdKind cmpArg
        guard (kind == OrdInt || kind == OrdString)
        Just (BatchInsert kind k v)
      [ ordArg, k, v, m ] | namedPrefix "Data.Map.Internal" "insert" fn -> do
        guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k) && not (usesLevel mapLvl v))
        kind <- extractOrdKind ordArg
        guard (kind == OrdInt || kind == OrdString)
        Just (BatchInsert kind k v)
      [ cmpArg, k, m ] | named "Data.Map.Internal" "deleteImpl" fn -> do
        guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k))
        kind <- extractOrdKind cmpArg
        guard (kind == OrdInt || kind == OrdString)
        Just (BatchDelete kind k)
      [ ordArg, k, m ] | namedPrefix "Data.Map.Internal" "delete" fn -> do
        guard (isLocalLevel mapLvl m && not (usesLevel mapLvl k))
        kind <- extractOrdKind ordArg
        guard (kind == OrdInt || kind == OrdString)
        Just (BatchDelete kind k)
      _ -> Nothing

isLocalLevel :: Level -> TcoExpr -> Boolean
isLocalLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  _ -> false

derive instance Eq KeyOrd

emitArrayFoldBatch :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitArrayFoldBatch translate context@{ codegenStateRef, modNameStr } nextId fn args = do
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
      op <- matchBatchBody mapLvl body
      let
        kind = case op of
          BatchInsert k _ _ -> k
          BatchDelete k _ -> k
        rInit = translate (childContext context Nothing) nextId initArg
        rArr = translate (childContext context Nothing) rInit.nextId arrArg
        initBox = boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType
        arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
        suffix = show rArr.nextId
        elemId = localId mbElemIdent elemLvl
        elemVar = "mapBatch_el_" <> suffix
        txVar = "mapBatch_tx_" <> suffix
        beginFn = case kind of
          OrdInt -> "OrdMapBeginInt"
          _ -> "OrdMapBeginStr"
        keyExpected = case kind of
          OrdInt -> Int
          _ -> String
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          _ -> TypeString
        -- Fast borrowed int64 iteration when array holds Int and element is unboxed Int!
        arrIsInt = getExprType arrArg == Array Int
      if arrIsInt then do
        let
          elemCtx = (childContext context (Just keyExpected))
            { bound = Map.insert elemId { name: elemVar, goType: TypeInt64 } context.bound }
        case op of
          BatchDelete _ kExpr -> do
            let
              rk = translate elemCtx (rArr.nextId + 1) kExpr
              kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
              loopStmts = flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Delete") [ kCoerced ] ]
              blockStmts =
                [ rawGo (txVar <> " := gopurs_runtime." <> beginFn <> "(_init)")
                , GoForRange ("_, " <> elemVar <> " := range gopurs_runtime.BorrowIntArray(_arr)") loopStmts
                , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
                ]
            pure
              { stmts: rInit.stmts <> rArr.stmts
              , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" TypeValue ] blockStmts TypeValue) [ initBox, arrBox ]
              , exprType: TypeValue
              , nextId: rk.nextId
              }
          BatchInsert _ kExpr vExpr -> do
            let
              rk = translate elemCtx (rArr.nextId + 1) kExpr
              rv = translate (elemCtx { mbExpectedExprType = Nothing }) rk.nextId vExpr
              kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
              vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
              loopStmts = flattenStmts (rk.stmts <> rv.stmts)
                <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ kCoerced, vBox ] ]
              blockStmts =
                [ rawGo (txVar <> " := gopurs_runtime." <> beginFn <> "(_init)")
                , GoForRange ("_, " <> elemVar <> " := range gopurs_runtime.BorrowIntArray(_arr)") loopStmts
                , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
                ]
            pure
              { stmts: rInit.stmts <> rArr.stmts
              , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" TypeValue ] blockStmts TypeValue) [ initBox, arrBox ]
              , exprType: TypeValue
              , nextId: rv.nextId
              }
      else do
        let
          elemCtx = (childContext context (Just keyExpected))
            { bound = Map.insert elemId { name: elemVar, goType: TypeValue } context.bound }
        case op of
          BatchDelete _ kExpr -> do
            let
              rk = translate elemCtx (rArr.nextId + 1) kExpr
              kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
              loopStmts = flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Delete") [ kCoerced ] ]
              blockStmts =
                [ rawGo (txVar <> " := gopurs_runtime." <> beginFn <> "(_init)")
                , GoForRange ("_, " <> elemVar <> " := range gopurs_runtime.ArrayValues(_arr)") loopStmts
                , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
                ]
            pure
              { stmts: rInit.stmts <> rArr.stmts
              , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" TypeValue ] blockStmts TypeValue) [ initBox, arrBox ]
              , exprType: TypeValue
              , nextId: rk.nextId
              }
          BatchInsert _ kExpr vExpr -> do
            let
              rk = translate elemCtx (rArr.nextId + 1) kExpr
              rv = translate (elemCtx { mbExpectedExprType = Nothing }) rk.nextId vExpr
              kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
              vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
              loopStmts = flattenStmts (rk.stmts <> rv.stmts)
                <> [ GoCall (GoSelector (GoVar txVar) "Insert") [ kCoerced, vBox ] ]
              blockStmts =
                [ rawGo (txVar <> " := gopurs_runtime." <> beginFn <> "(_init)")
                , GoForRange ("_, " <> elemVar <> " := range gopurs_runtime.ArrayValues(_arr)") loopStmts
                , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
                ]
            pure
              { stmts: rInit.stmts <> rArr.stmts
              , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" TypeValue ] blockStmts TypeValue) [ initBox, arrBox ]
              , exprType: TypeValue
              , nextId: rv.nextId
              }
    _ -> Nothing

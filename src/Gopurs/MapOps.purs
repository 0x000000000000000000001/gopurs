module Gopurs.MapOps
  ( KeyOrd(..)
  , emit
  , emitLetSetFromFoldable
  , analyzeLocalInsertWithOrd
  , fromFoldableWithWorker
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.CallAnalysis (collectCurriedAbs, collectGoSpine, extractUncurriedAbs, getGoSpineArgs, qualifiedTarget)
import Gopurs.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo, sanitizeName)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendSyntax(..), Level)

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
        Nothing -> case emitMember translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitInsert translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitInsertWith translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitDelete translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitSetOp translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitFilterWithKey translate context nextId fn args of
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
          [ ordDict ] | namedPrefixIn "Data_Map_Internal" "Data.Map.Internal" "compareInt" fn -> extractOrdKind ordDict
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

-- ---- 1b. Data.Map.Internal.member / Data.Set.member ----

emitMember :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMember translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "member" fn || namedPrefixIn modNameStr "Data.Set" "member" fn ->
          case extractOrdKind ordArg of
            Just kind -> Just (emitTypedMember kind k m)
            Nothing -> Just (emitCustomCmpMember ordArg k m)
    _ -> Nothing
  where
  emitTypedMember kind keyArg mapArg =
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
        OrdInt -> "OrdMapMemberInt"
        OrdString -> "OrdMapMemberStr"
        OrdNumber -> "OrdMapMemberNum"
      rk = translate (childContext context (Just keyExpected)) nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    in
      { stmts: rk.stmts <> rm.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, mBox ]
      , exprType: TypeBool
      , nextId: rm.nextId
      }
  emitCustomCmpMember ordArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      rc = translate boxedCtx nextId ordArg
      rk = translate boxedCtx rc.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      memberCall = GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "false") ] []
        , rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
        , rawGo ("_, _ok := _om.LookupCmp(_k, " <> ordCmpClosure <> ")")
        , GoReturn (GoVar "_ok")
        ] TypeBool) [ cBox, kBox, mBox ]
    in
      { stmts: rc.stmts <> rk.stmts <> rm.stmts
      , expr: memberCall
      , exprType: TypeBool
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

-- ---- 2b. Data.Map.Internal.insertWithImpl / insertWith ----

emitCombineCallback :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> { stmts :: StmtTree, expr :: GoExpr, nextId :: Int }
emitCombineCallback translate context@{ codegenStateRef, modNameStr } nextId combArg
  | named "Data.Semiring" "intAdd" combArg =
      { stmts: StmtEmpty
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int")
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd")
                  [ GoSelector (GoVar "_a") "IntVal", GoSelector (GoVar "_b") "IntVal" ] ]) ] TypeValue
      , nextId
      }
  | named "Data.Function" "const" combArg =
      { stmts: StmtEmpty
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_" TypeValue ] [ GoReturn (GoVar "_a") ] TypeValue
      , nextId
      }
  | otherwise = case unwrapTcoExpr combArg of
      Abs p b ->
        let grouped = collectCurriedAbs p b
        in case NEA.toArray grouped.args of
          [ Tuple mbA aLvl, Tuple mbB bLvl ] ->
            let
              suffix = show nextId
              aVar = "mapComb_a_" <> suffix
              bVar = "mapComb_b_" <> suffix
              bodyCtx = (childContext context Nothing)
                { bound = Map.insert (localId mbB bLvl) { name: bVar, goType: TypeValue }
                    (Map.insert (localId mbA aLvl) { name: aVar, goType: TypeValue } context.bound)
                }
              rBody = translate bodyCtx (nextId + 1) grouped.body
              bodyBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
            in
              { stmts: StmtEmpty
              , expr: GoFuncBlock [ Tuple aVar TypeValue, Tuple bVar TypeValue ]
                  (flattenStmts rBody.stmts <> [ GoReturn bodyBox ]) TypeValue
              , nextId: rBody.nextId
              }
          _ -> fallback
      _ -> fallback
  where
  fallback =
    let
      rComb = translate (childContext context Nothing) nextId combArg
      cVar = "mapComb_fn_" <> show rComb.nextId
      cBox = boxGoExpr codegenStateRef modNameStr rComb.expr rComb.exprType
    in
      { stmts: rComb.stmts <> StmtLeaf (GoAssign cVar cBox) <> StmtLeaf (GoMutate "_" (GoVar cVar))
      , expr: GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar cVar, GoVar "_a", GoVar "_b" ]) ] TypeValue
      , nextId: rComb.nextId + 1
      }

emitInsertWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInsertWith translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { kind, combArg, k, v, m } <- case args of
    [ cmpArg, comb, key, val, mp ] | namedIn modNameStr "Data.Map.Internal" "insertWithImpl" fn -> do
      kind <- extractOrdKind cmpArg
      guard (kind == OrdInt || kind == OrdString)
      pure { kind, combArg: comb, k: key, v: val, m: mp }
    [ ordArg, comb, key, val, mp ] | namedPrefixIn modNameStr "Data.Map.Internal" "insertWith" fn -> do
      kind <- extractOrdKind ordArg
      guard (kind == OrdInt || kind == OrdString)
      pure { kind, combArg: comb, k: key, v: val, m: mp }
    _ -> Nothing
  let
    Tuple keyExpected keyGoTy = case kind of
      OrdInt -> Tuple Int TypeInt64
      _ -> Tuple String TypeString
    Tuple lookupFn insertFn = case kind of
      OrdInt -> Tuple "OrdMapLookupInt" "OrdMapInsertInt"
      _ -> Tuple "OrdMapLookupStr" "OrdMapInsertStr"
    rComb = emitCombineCallback translate context nextId combArg
    rk = translate (childContext context (Just keyExpected)) rComb.nextId k
    rv = translate (childContext context Nothing) rk.nextId v
    rm = translate (childContext context Nothing) rv.nextId m
    kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
    vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    block = GoCall (GoFuncBlock [ Tuple "_k" keyGoTy, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
      [ rawGo ("if _old, _ok := gopurs_runtime." <> lookupFn <> "(_k, _m); _ok { return gopurs_runtime." <> insertFn <> "(_k, _comb(_old, _v), _m) }")
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") insertFn) [ GoVar "_k", GoVar "_v", GoVar "_m" ])
      ] TypeValue) [ kCoerced, vBox, mBox ]
    wrapped = GoCall (GoFuncBlock [ Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ] [ GoReturn block ] TypeValue) [ rComb.expr ]
  pure
    { stmts: rComb.stmts <> rk.stmts <> rv.stmts <> rm.stmts
    , expr: wrapped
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

-- ---- 3b. Data.Map.Internal / Data.Set linear merge operations (union / intersection / difference) ----

data SetMergeOp
  = MergeUnion
  | MergeUnionWith TcoExpr
  | MergeIntersection
  | MergeIntersectionWith TcoExpr
  | MergeDifference

emitSetOp :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSetOp translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { op, ordArg, isCompareInt, m1, m2 } <- case args of
    [ ordA, a, b ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "union" fn || namedPrefixIn modNameStr "Data.Set" "union" fn ->
          Just { op: MergeUnion, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "intersection" fn || namedPrefixIn modNameStr "Data.Set" "intersection" fn ->
          Just { op: MergeIntersection, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "difference" fn || namedPrefixIn modNameStr "Data.Set" "difference" fn ->
          Just { op: MergeDifference, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "differenceImpl" fn ->
          Just { op: MergeDifference, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
    [ ordA, comb, a, b ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "unionWith" fn ->
          Just { op: MergeUnionWith comb, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "unionWithImpl" fn ->
          Just { op: MergeUnionWith comb, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
      | namedPrefixIn modNameStr "Data.Map.Internal" "intersectionWith" fn ->
          Just { op: MergeIntersectionWith comb, ordArg: ordA, isCompareInt: false, m1: a, m2: b }
      | namedIn modNameStr "Data.Map.Internal" "intersectionWithImpl" fn ->
          Just { op: MergeIntersectionWith comb, ordArg: ordA, isCompareInt: true, m1: a, m2: b }
    _ -> Nothing
  case extractOrdKind ordArg of
    Just kind | kind == OrdInt || kind == OrdString -> do
      let
        rt name = GoSelector (GoVar "gopurs_runtime") name
        rm1 = translate (childContext context Nothing) nextId m1
        rm2 = translate (childContext context Nothing) rm1.nextId m2
        aBox = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
        bBox = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
      case op of
        MergeUnion ->
          let fnName = if kind == OrdInt then "OrdMapUnionInt" else "OrdMapUnionStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeIntersection ->
          let fnName = if kind == OrdInt then "OrdMapIntersectionInt" else "OrdMapIntersectionStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeDifference ->
          let fnName = if kind == OrdInt then "OrdMapDifferenceInt" else "OrdMapDifferenceStr"
          in Just { stmts: rm1.stmts <> rm2.stmts, expr: GoCall (rt fnName) [ aBox, bBox ], exprType: TypeValue, nextId: rm2.nextId }
        MergeUnionWith comb ->
          let
            rComb = emitCombineCallback translate context rm2.nextId comb
            fnName = if kind == OrdInt then "OrdMapUnionWithInt" else "OrdMapUnionWithStr"
          in Just { stmts: rm1.stmts <> rm2.stmts <> rComb.stmts, expr: GoCall (rt fnName) [ aBox, bBox, rComb.expr ], exprType: TypeValue, nextId: rComb.nextId }
        MergeIntersectionWith comb ->
          let
            rComb = emitCombineCallback translate context rm2.nextId comb
            fnName = if kind == OrdInt then "OrdMapIntersectionWithInt" else "OrdMapIntersectionWithStr"
          in Just { stmts: rm1.stmts <> rm2.stmts <> rComb.stmts, expr: GoCall (rt fnName) [ aBox, bBox, rComb.expr ], exprType: TypeValue, nextId: rComb.nextId }
    _ -> do
      -- Custom Ord comparator: still uses O(N + M) linear 2-pointer merge + bulk load!
      let
        mbDict = if isCompareInt then extractCompareIntDict modNameStr ordArg else Just ordArg
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        rc = case mbDict of
          Just dictArg -> translate boxedCtx nextId dictArg
          Nothing -> translate (childContext context Nothing) nextId ordArg
        rm1 = translate (childContext context Nothing) rc.nextId m1
        rm2 = translate (childContext context Nothing) rm1.nextId m2
        cBox = boxGoExpr codegenStateRef modNameStr rc.expr rc.exprType
        aBox = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
        bBox = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
        cmpSetup = case mbDict of
          Just _ ->
            [ rawGo "_cmpFn := gopurs_runtime.RecordGet(_dict, \"compare\")"
            , rawGo ("_cmp := " <> ordCmpClosure)
            ]
          Nothing ->
            [ rawGo "_cmp := func(_a, _b gopurs_runtime.Value) int { return int(gopurs_runtime.Apply2(_dict, _a, _b).IntVal) }" ]
      case op of
        MergeUnion ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).UnionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, func(_x, _ gopurs_runtime.Value) gopurs_runtime.Value { return _x }, true))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeIntersection ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).IntersectionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, func(_x, _ gopurs_runtime.Value) gopurs_runtime.Value { return _x }))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeDifference ->
          Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).DifferenceCmp(gopurs_runtime.AsOrdMap(_b), _cmp))") ]) TypeValue)
                [ cBox, aBox, bBox ]
            , exprType: TypeValue
            , nextId: rm2.nextId
            }
        MergeUnionWith comb ->
          let rComb = emitCombineCallback translate context rm2.nextId comb
          in Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts <> rComb.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue, Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).UnionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, _comb, true))") ]) TypeValue)
                [ cBox, aBox, bBox, rComb.expr ]
            , exprType: TypeValue
            , nextId: rComb.nextId
            }
        MergeIntersectionWith comb ->
          let rComb = emitCombineCallback translate context rm2.nextId comb
          in Just
            { stmts: rc.stmts <> rm1.stmts <> rm2.stmts <> rComb.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_dict" TypeValue, Tuple "_a" TypeValue, Tuple "_b" TypeValue, Tuple "_comb" (TypeFunc [ TypeValue, TypeValue ] TypeValue) ]
                (cmpSetup <> [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_a).IntersectionWithCmp(gopurs_runtime.AsOrdMap(_b), _cmp, _comb))") ]) TypeValue)
                [ cBox, aBox, bBox, rComb.expr ]
            , exprType: TypeValue
            , nextId: rComb.nextId
            }

-- ---- 3c. Data.Map.Internal.filterWithKey (linear O(N) collect + bulk load, Ord-independent!) ----

emitFilterWithKey :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFilterWithKey translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "filterWithKey" fn)
  Tuple predArg mapArg <- case args of
    [ _, pred, mp ] -> Just (Tuple pred mp)
    [ pred, mp ] -> Just (Tuple pred mp)
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    suffix = show rm.nextId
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
                    (Map.insert (localId mbK kLvl) { name: kVar, goType: TypeValue } context.bound)
                }
              rBody = translate bodyCtx (rm.nextId + 1) grouped.body
              bExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
              cb = GoFuncBlock [ Tuple kVar TypeValue, Tuple vVar TypeValue ]
                (flattenStmts rBody.stmts <> [ GoReturn bExpr ]) TypeBool
            in Just { stmts: StmtEmpty, cb, nextId: rBody.nextId }
          _ -> Nothing
      _ -> Nothing
  case inlinePred of
    Just p ->
      pure
        { stmts: rm.stmts <> p.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFilterWithKey") [ mBox, p.cb ]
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

-- ---- 5. Data.Map.Internal.foldableMap.foldl / Data.Set.foldableSet.foldl / Data.Map.Internal.foldableWithIndexMap.foldlWithIndex ----

data MapFoldKind = FoldMapValues | FoldSetKeys | FoldMapWithKey

emitFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldl translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { foldKind, stepArg, initArg, mapArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Map.Internal" "foldableMap" dict ->
        Just { foldKind: FoldMapValues, stepArg: step, initArg: init, mapArg: m }
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Set" "foldableSet" dict ->
        Just { foldKind: FoldSetKeys, stepArg: step, initArg: init, mapArg: m }
    Accessor dict (GetProp "foldlWithIndex"), [ step, init, m ]
      | named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, [ dict, step, init, m ]
      | namedPrefix "Data.FoldableWithIndex" "foldlWithIndex" fn && named "Data.Map.Internal" "foldableWithIndexMap" dict ->
        Just { foldKind: FoldMapWithKey, stepArg: step, initArg: init, mapArg: m }
    _, _ -> Nothing
  case foldKind of
    FoldMapWithKey -> emitFoldlWithKey translate context nextId stepArg initArg mapArg
    _ -> do
      { args: params, body } <- case unwrapTcoExpr stepArg of
        Abs p b -> Just (collectCurriedAbs p b)
        _ -> Nothing
      let
        Tuple intHelper valHelper = case foldKind of
          FoldSetKeys -> Tuple "OrdMapFoldlKeysInt" "OrdMapFoldlKeysVal"
          _ -> Tuple "OrdMapFoldlInt" "OrdMapFoldlVal"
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
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") intHelper) [ mBox, rInit.expr, cb ]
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
        _ -> Nothing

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
emitFoldlWithKey translate context@{ codegenStateRef, modNameStr } nextId stepArg initArg mapArg = do
  parts <- extractFoldlWithIndexStep stepArg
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
      kCtx = (childContext context Nothing) { bound = Map.insert kId { name: kVar, goType: TypeValue } context.bound }
      letRes = translateLets kCtx (rMap.nextId + 1)
      bodyCtx = (letRes.ctx { mbExpectedExprType = Just Int })
        { bound = Map.insert vId { name: vVar, goType: TypeValue }
            (Map.insert accId { name: accVar, goType: TypeInt64 } letRes.ctx.bound)
        }
      rBody = translate bodyCtx letRes.nid parts.body
      bodyInt = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeInt64
      cb = GoFuncBlock [ Tuple kVar TypeValue, Tuple accVar TypeInt64, Tuple vVar TypeValue ]
        (letRes.stmts <> flattenStmts rBody.stmts <> [ GoReturn bodyInt ]) TypeInt64
    pure
      { stmts: rInit.stmts <> rMap.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFoldlWithKeyInt") [ mBox, rInit.expr, cb ]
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
        -- Avoid boxing native Go slices (`[]T`) back into `[]r_.Value`: iterate
        -- directly over the native slice with its unboxed element Go type.
        -- Otherwise, borrow `[]int64` directly when the array holds `Int`.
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
            else
              { arrParamTy: TypeValue
              , arrArgExpr: arrBox
              , elemGoTy: TypeValue
              , rangeExpr: "gopurs_runtime.ArrayValues(_arr)"
              }
        elemCtx = (childContext context (Just keyExpected))
          { bound = Map.insert elemId { name: elemVar, goType: arrSpec.elemGoTy } context.bound }
      case op of
        BatchDelete _ kExpr -> do
          let
            rk = translate elemCtx (rArr.nextId + 1) kExpr
            kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
            loopStmts = flattenStmts rk.stmts <> [ GoCall (GoSelector (GoVar txVar) "Delete") [ kCoerced ] ]
            blockStmts =
              [ rawGo (txVar <> " := gopurs_runtime." <> beginFn <> "(_init)")
              , GoForRange ("_, " <> elemVar <> " := range " <> arrSpec.rangeExpr) loopStmts
              , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
              ]
          pure
            { stmts: rInit.stmts <> rArr.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" arrSpec.arrParamTy ] blockStmts TypeValue) [ initBox, arrSpec.arrArgExpr ]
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
              , GoForRange ("_, " <> elemVar <> " := range " <> arrSpec.rangeExpr) loopStmts
              , GoReturn (GoCall (GoSelector (GoVar txVar) "Finish") [])
              ]
          pure
            { stmts: rInit.stmts <> rArr.stmts
            , expr: GoCall (GoFuncBlock [ Tuple "_init" TypeValue, Tuple "_arr" arrSpec.arrParamTy ] blockStmts TypeValue) [ initBox, arrSpec.arrArgExpr ]
            , exprType: TypeValue
            , nextId: rv.nextId
            }
    _ -> Nothing

-- ---- 7. Let-bound Set.fromFoldable bulk construction & Data.Map.Internal.fromFoldableWith worker ----

extractArrayFoldl :: TcoExpr -> Maybe { stepArg :: TcoExpr, initArg :: TcoExpr, arrArg :: TcoExpr }
extractArrayFoldl expr = case collectGoSpine expr of
  Tuple fn spine -> case unwrapTcoExpr fn, getGoSpineArgs spine of
    _, [ step, init, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { stepArg: step, initArg: init, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ step, init, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, [ dict, step, init, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { stepArg: step, initArg: init, arrArg: arr }
    _, _ -> Nothing

isEmptyMapOrSet :: String -> TcoExpr -> Boolean
isEmptyMapOrSet modNameStr expr =
  namedIn modNameStr "Data.Set" "empty" expr || namedIn modNameStr "Data.Map.Internal" "empty" expr

emitLetSetFromFoldable :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetSetFromFoldable translate context@{ codegenStateRef, modNameStr } nextId _mbIdent insertLvl binding body = do
  guard (not (isPureAdtMap context))
  kind <- case collectGoSpine binding of
    Tuple fn spine -> case getGoSpineArgs spine of
      [ ordArg ] | namedPrefixIn modNameStr "Data.Set" "insert" fn -> do
        k <- extractOrdKind ordArg
        guard (k == OrdInt || k == OrdString)
        pure k
      _ -> Nothing
  { stepArg, initArg, arrArg } <- extractArrayFoldl body
  guard (isEmptyMapOrSet modNameStr initArg)
  { args: params, body: stepBody } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray params of
    [ Tuple _ mapLvl, Tuple _ elemLvl ] -> do
      let Tuple sFn sSpine = collectGoSpine stepBody
      guard (isLocalLevel insertLvl sFn)
      case getGoSpineArgs sSpine of
        [ aArg, mArg ] | isLocalLevel elemLvl aArg && isLocalLevel mapLvl mArg -> do
          let
            rArr = translate (childContext context Nothing) nextId arrArg
            Tuple runtimeFn nativeArg = case kind of
              OrdInt ->
                let argExpr = case rArr.exprType of
                      TypeNativeArray TypeInt64 -> rArr.expr
                      _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray")
                        [ boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType ]
                in Tuple "OrdMapFromIntArraySet" argExpr
              _ ->
                let argExpr = case rArr.exprType of
                      TypeNativeArray TypeString -> rArr.expr
                      _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray")
                        [ boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType ]
                in Tuple "OrdMapFromStrArraySet" argExpr
          pure
            { stmts: rArr.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") runtimeFn) [ nativeArg ]
            , exprType: TypeValue
            , nextId: rArr.nextId
            }
        _ -> Nothing
    _ -> Nothing

analyzeLocalInsertWithOrd :: String -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) } -> Map.Map String KeyOrd
analyzeLocalInsertWithOrd modNameStr groups
  | modNameStr /= "Data_Map_Internal" = Map.empty
  | otherwise = Map.fromFoldable (Array.concatMap (Array.mapMaybe inspect <<< _.bindings) groups)
  where
  inspect (Tuple (Ident rawName) expr) = do
    guard (String.indexOf (Pattern "insertWith__") rawName == Just 0)
    abs <- extractUncurriedAbs expr
    let Tuple fn spine = collectGoSpine abs.body
    guard (namedIn modNameStr "Data.Map.Internal" "insertWithImpl" fn)
    cmpArg <- Array.index (getGoSpineArgs spine) 0
    kind <- extractOrdKind cmpArg
    guard (kind == OrdInt || kind == OrdString)
    pure (Tuple (sanitizeName rawName) kind)

fromFoldableWithWorker
  :: ExprContext
  -> Map.Map String KeyOrd
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> TcoExpr
  -> Maybe ExprResult
fromFoldableWithWorker context@{ codegenStateRef, modNameStr } localInsertWithOrd ident params resultType body = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  guard (String.indexOf (Pattern "fromFoldableWith__") ident == Just 0 && resultType == TypeValue)
  Tuple combName arrParam <- case params of
    [ Tuple c TypeValue, a ] -> Just (Tuple c a)
    _ -> Nothing
  let Tuple arrName arrTy = arrParam
  { fLvl, insertWithTarget, foldBody } <- case unwrapTcoExpr body of
    Let _ fLvl fBind fRest -> do
      let Tuple iFn iSpine = collectGoSpine fBind
      iTarget <- qualifiedTarget iFn
      -- Verify flip combArg
      case getGoSpineArgs iSpine of
        [ flipFn ] -> case unwrapTcoExpr flipFn of
          Abs fp fb ->
            let g = collectCurriedAbs fp fb
            in case NEA.toArray g.args of
              [ Tuple _ bLvl, Tuple _ aLvl ] ->
                let Tuple cFn cSpine = collectGoSpine g.body
                in case unwrapTcoExpr cFn, getGoSpineArgs cSpine of
                  Local cIdent cLvl, [ aArg, bArg ]
                    | localId cIdent cLvl == combName && isLocalLevel aLvl aArg && isLocalLevel bLvl bArg ->
                        Just { fLvl, insertWithTarget: iTarget, foldBody: fRest }
                  _, _ -> Nothing
              _ -> Nothing
          _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  kind <- Map.lookup (sanitizeName insertWithTarget.name) localInsertWithOrd
  { stepArg, initArg, arrArg } <- extractArrayFoldl foldBody
  guard (isEmptyMapOrSet modNameStr initArg)
  case unwrapTcoExpr arrArg of
    Local aIdent aLvl | localId aIdent aLvl == arrName -> pure unit
    _ -> Nothing
  { args: sParams, body: sBody } <- case unwrapTcoExpr stepArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  case NEA.toArray sParams of
    [ Tuple _ mLvl, Tuple _ pairLvl ] -> do
      let Tuple callFn callSpine = collectGoSpine sBody
      guard (isLocalLevel fLvl callFn)
      case getGoSpineArgs callSpine of
        [ kAcc, vAcc, mArg ]
          | isLocalLevel mLvl mArg && isTupleField pairLvl 0 kAcc && isTupleField pairLvl 1 vAcc -> do
              let
                combClosure = GoFuncBlock [ Tuple "_newV" TypeValue, Tuple "_oldV" TypeValue ]
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar combName, GoVar "_newV", GoVar "_oldV" ]) ]
                  TypeValue
              case kind, arrTy of
                OrdString, TypeNativeArray (TypeStructPointer ptr)
                  | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
                      [ TypeString, vGoTy ] ->
                        let
                          vExpr = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V1") vGoTy
                          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                            [ rawGo ("_p := " <> arrName <> "[_i]")
                            , GoAssign "_v" vExpr
                            , GoReturn (rawGo "_p.V0, _v")
                            ] (TypeInterface "(string, gopurs_runtime.Value)")
                        in Just
                          { stmts: StmtEmpty
                          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFromPairsStrWith")
                              [ GoCall (GoVar "len") [ GoVar arrName ], getFn, combClosure ]
                          , exprType: TypeValue
                          , nextId: 0
                          }
                      _ -> Nothing
                OrdInt, TypeNativeArray (TypeStructPointer ptr)
                  | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
                      [ TypeInt64, vGoTy ] ->
                        let
                          vExpr = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_p") "V1") vGoTy
                          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                            [ rawGo ("_p := " <> arrName <> "[_i]")
                            , GoAssign "_v" vExpr
                            , GoReturn (rawGo "_p.V0, _v")
                            ] (TypeInterface "(int64, gopurs_runtime.Value)")
                        in Just
                          { stmts: StmtEmpty
                          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapFromPairsIntWith")
                              [ GoCall (GoVar "len") [ GoVar arrName ], getFn, combClosure ]
                          , exprType: TypeValue
                          , nextId: 0
                          }
                      _ -> Nothing
                _, TypeValue ->
                  let
                    Tuple helperName kRet = case kind of
                      OrdInt -> Tuple "OrdMapFromPairsIntWith" (Tuple "int64" "_p.V0.IntVal")
                      _ -> Tuple "OrdMapFromPairsStrWith" (Tuple "string" "_p.V0.StrVal()")
                    Tuple kTyStr kRead = kRet
                    block = GoCall (GoFuncBlock []
                      [ rawGo ("_vals := gopurs_runtime.ArrayValues(" <> arrName <> ")")
                      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                          [ GoCall (GoVar "len") [ GoVar "_vals" ]
                          , GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                              [ rawGo "_p := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_vals[_i].UnsafePtr)"
                              , GoReturn (rawGo (kRead <> ", _p.V1"))
                              ] (TypeInterface ("(" <> kTyStr <> ", gopurs_runtime.Value)"))
                          , combClosure
                          ])
                      ] TypeValue) []
                  in Just { stmts: StmtEmpty, expr: block, exprType: TypeValue, nextId: 0 }
                _, _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  where
  isTupleField pairLvl idx expr = case unwrapTcoExpr expr of
    Accessor base (GetCtorField _ _ _ (Ident "Tuple") _ fIdx) -> fIdx == idx && isLocalLevel pairLvl base
    _ -> false

module Gopurs.Intrinsics.MapOps.PointOps
  ( emitCombineCallback
  , emitInsert
  , emitInsertWith
  , emitLookup
  , emitMember
  , emitSingleton
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (appliedAdt)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import Gopurs.Intrinsics.MapOps.OrdHelpers (emitOrdCmpFunc, emitTupleIIBoxFunc, emitTupleIIExtractFunc, emitTupleISExtractFunc, extractCompareIntDict, extractInlineTupleII, extractOrdKindIn, isCanonicalJust, isCanonicalNothing, named, namedIn, namedPrefixIn, ordCmpClosure, typedMapValSpec, typedMapValSpecForExprType, unpackTupleIIKey, unpackTupleISKey)

emitLookup :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLookup translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ justArg, nothingArg, cmpArg, k, m ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          case extractOrdKindIn context cmpArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ justArg, nothingArg, cmpArg ]
      | namedIn modNameStr "Data.Map.Internal" "lookupImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
          Just (emitPartialLookup (extractOrdKindIn context cmpArg) (extractCompareIntDict modNameStr cmpArg) cmpArg)
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "lookup" fn ->
          case extractOrdKindIn context ordArg of
            Just kind -> Just (emitTypedLookup kind k m)
            Nothing -> Just (emitCustomCmpLookup (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
  emitPartialLookup mbKind mbDict cmpArg = case mbKind of
    Just kind | kind /= OrdTupleIntStr && kind /= OrdTupleIntInt ->
      let
        helperName = case kind of
          OrdInt -> "OrdMapLookupInt"
          OrdString -> "OrdMapLookupStr"
          _ -> "OrdMapLookupNum"
        keyRead = case kind of
          OrdInt -> "_k.IntVal"
          OrdString -> "_k.StrVal()"
          _ -> "_k.FloatVal()"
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
    _ ->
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
      mbValSpec = typedMapValSpec context mapArg
    in case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rm = translate (childContext context Nothing) rb.nextId mapArg
          aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let
              typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
              lookupCall = GoCall (GoFuncBlock [ Tuple "_k0" TypeInt64, Tuple "_k1" TypeInt64, Tuple "_m" TypeValue ]
                [ GoAssign "_ext" emitTupleIIExtractFunc
                , GoAssign "_unbox" spec.unboxFn
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] typedMaybeTy) [ aInt, bInt, mBox ]
            in
              { stmts: ra.stmts <> rb.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: typedMaybeTy
              , nextId: rm.nextId
              }
          Nothing ->
            let
              lookupCall = GoCall (GoFuncBlock [ Tuple "_k0" TypeInt64, Tuple "_k1" TypeInt64, Tuple "_m" TypeValue ]
                [ GoAssign "_ext" emitTupleIIExtractFunc
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] maybeStructTy) [ aInt, bInt, mBox ]
            in
              { stmts: ra.stmts <> rb.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: maybeStructTy
              , nextId: rm.nextId
              }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapLkTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let
              typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
              lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
                [ GoAssign "_k0" unpacked.k0
                , GoAssign "_k1" unpacked.k1
                , GoAssign "_ext" emitTupleIIExtractFunc
                , GoAssign "_unbox" spec.unboxFn
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] typedMaybeTy) [ rk.expr, mBox ]
            in
              { stmts: rk.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: typedMaybeTy
              , nextId: rm.nextId + 1
              }
          Nothing ->
            let
              lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
                [ GoAssign "_k0" unpacked.k0
                , GoAssign "_k1" unpacked.k1
                , GoAssign "_ext" emitTupleIIExtractFunc
                , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext)"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ] maybeStructTy) [ rk.expr, mBox ]
            in
              { stmts: rk.stmts <> rm.stmts
              , expr: lookupCall
              , exprType: maybeStructTy
              , nextId: rm.nextId + 1
              }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapLkT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        lookupCall = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoAssign "_k0" unpacked.k0
          , GoAssign "_k1" unpacked.k1
          , GoAssign "_ext" emitTupleISExtractFunc
          , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntStr(_k0, _k1, _m, _ext)"
          , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ] maybeStructTy) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: lookupCall
        , exprType: maybeStructTy
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapLookupInt"
          OrdString -> "OrdMapLookupStr"
          _ -> "OrdMapLookupNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in case kind, mbValSpec of
        OrdInt, Just spec ->
          let
            typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" TypeInt64, Tuple "_m" TypeValue ]
              [ GoAssign "_unbox" spec.unboxFn
              , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)"
              , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
              ] typedMaybeTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: typedMaybeTy
            , nextId: rm.nextId
            }
        OrdString, Just spec ->
          let
            typedMaybeTy = TypeStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" TypeString, Tuple "_m" TypeValue ]
              [ GoAssign "_unbox" spec.unboxFn
              , rawGo "_v, _ok := gopurs_runtime.OrdMapLookupStrTyped(_k, _m, _unbox)"
              , GoReturn (GoStructValue "Data.Maybe.Maybe" [ spec.goType, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
              ] typedMaybeTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: typedMaybeTy
            , nextId: rm.nextId
            }
        _, _ ->
          let
            lookupStmts = case kind of
              OrdInt ->
                [ rawGo "_v, _ok, _done := gopurs_runtime.OrdMapLookupIntFast(_k, _m)"
                , rawGo "if !_done { _v, _ok = gopurs_runtime.OrdMapLookupInt(_k, _m) }"
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ]
              _ ->
                [ rawGo ("_v, _ok := gopurs_runtime." <> helperName <> "(_k, _m)")
                , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
                ]
            lookupCall = GoCall (GoFuncBlock [ Tuple "_k" keyGoTy, Tuple "_m" TypeValue ] lookupStmts maybeStructTy) [ kCoerced, mBox ]
          in
            { stmts: rk.stmts <> rm.stmts
            , expr: lookupCall
            , exprType: maybeStructTy
            , nextId: rm.nextId
            }
  emitCustomCmpLookup mbDict cmpArg keyArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      lookupCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0")
            [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]) ] []
        , rawGo "_v, _ok := _om.LookupCmp(_k, _cmp)"
        , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ] maybeStructTy) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: lookupCall
      , exprType: maybeStructTy
      , nextId: rm.nextId
      }
emitMember :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMember translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ ordArg, k, m ]
      | namedPrefixIn modNameStr "Data.Map.Internal" "member" fn || namedPrefixIn modNameStr "Data.Set" "member" fn ->
          case extractOrdKindIn context ordArg of
            Just kind -> Just (emitTypedMember kind k m)
            Nothing -> Just (emitCustomCmpMember ordArg k m)
    _ -> Nothing
  where
  emitTypedMember kind keyArg mapArg = case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rm = translate (childContext context Nothing) rb.nextId mapArg
          aInt = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bInt = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in
          { stmts: ra.stmts <> rb.stmts <> rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntInt") [ aInt, bInt, mBox, emitTupleIIExtractFunc ]
          , exprType: TypeBool
          , nextId: rm.nextId
          }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapMemTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
            [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntInt") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleIIExtractFunc ])
            ] TypeBool) [ rk.expr, mBox ]
        in
          { stmts: rk.stmts <> rm.stmts
          , expr: call
          , exprType: TypeBool
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapMemT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberTupleIntStr") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleISExtractFunc ])
          ] TypeBool) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeBool
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapMemberInt"
          OrdString -> "OrdMapMemberStr"
          _ -> "OrdMapMemberNum"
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
      cmp = emitOrdCmpFunc translate context nextId (Just ordArg) ordArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      memberCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "false") ] []
        , rawGo "_, _ok := _om.LookupCmp(_k, _cmp)"
        , GoReturn (GoVar "_ok")
        ] TypeBool) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: memberCall
      , exprType: TypeBool
      , nextId: rm.nextId
      }
emitInsert :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInsert translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, v, m ] | namedIn modNameStr "Data.Map.Internal" "insertImpl" fn ->
      case extractOrdKindIn context cmpArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (extractCompareIntDict modNameStr cmpArg) cmpArg k v m)
    [ ordArg, k, v, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "insert" fn ->
      case extractOrdKindIn context ordArg of
        Just kind -> Just (emitTypedInsert kind k v m)
        Nothing -> Just (emitCustomCmpInsert (Just ordArg) ordArg k v m)
    _ -> Nothing
  where
  emitTypedInsert kind keyArg valArg mapArg =
    let
      mbValSpec = case typedMapValSpec context mapArg of
        Just spec -> Just spec
        Nothing -> case appliedAdt (getExprType mapArg) of
          Just { fullName: "Data.Map.Internal.Map", args: [ _, Any ] } ->
            typedMapValSpecForExprType context (getExprType valArg)
          _ -> Nothing
      valCtx = case mbValSpec of
        Just spec -> (childContext context Nothing) { mbExpectedGoType = Just spec.goType }
        Nothing -> childContext context Nothing
    in case kind of
    OrdTupleIntInt -> case extractInlineTupleII keyArg of
      Just (Tuple aExpr bExpr) ->
        let
          ra = translate (childContext context (Just Int)) nextId aExpr
          rb = translate (childContext context (Just Int)) ra.nextId bExpr
          rv = translate valCtx rb.nextId valArg
          rm = translate (childContext context Nothing) rv.nextId mapArg
          aCoerced = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeInt64
          bCoerced = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeInt64
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in case mbValSpec of
          Just spec ->
            let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
            in
              { stmts: ra.stmts <> rb.stmts <> rv.stmts <> rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                  [ aCoerced, bCoerced, vTyped, mBox, emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ]
              , exprType: TypeValue
              , nextId: rm.nextId
              }
          Nothing ->
            let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
            in
              { stmts: ra.stmts <> rb.stmts <> rv.stmts <> rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntLazy")
                  [ aCoerced, bCoerced, vBox, mBox, emitTupleIIBoxFunc, emitTupleIIExtractFunc ]
              , exprType: TypeValue
              , nextId: rm.nextId
              }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rv = translate valCtx rk.nextId valArg
          rm = translate (childContext context Nothing) rv.nextId mapArg
          kVar = "mapInsTII_k_" <> show rm.nextId
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = case mbValSpec of
            Just spec ->
              let
                vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
              in case rk.exprType of
                TypeStructPointer ptr
                  | ptr.structName == "Constructor_Data_Tuple_Tuple"
                  , [ TypeInt64, TypeInt64 ] <- ptr.typeArgs ->
                      GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" spec.goType, Tuple "_m" TypeValue ]
                        [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                            [ GoSelector (GoVar kVar) "V0", GoSelector (GoVar kVar) "V1", GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ])
                        ] TypeValue) [ rk.expr, vTyped, mBox ]
                _ ->
                  let unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" spec.goType, Tuple "_m" TypeValue ]
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped")
                          [ unpacked.k0, unpacked.k1, GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc, spec.boxFn ])
                      ] TypeValue) [ rk.expr, vTyped, mBox ]
            Nothing ->
              let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
              in case rk.exprType of
                TypeStructPointer ptr
                  | ptr.structName == "Constructor_Data_Tuple_Tuple"
                  , [ TypeInt64, TypeInt64 ] <- ptr.typeArgs ->
                      GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
                        [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntLazy")
                            [ GoSelector (GoVar kVar) "V0", GoSelector (GoVar kVar) "V1", GoVar "_v", GoVar "_m", emitTupleIIBoxFunc, emitTupleIIExtractFunc ])
                        ] TypeValue) [ rk.expr, vBox, mBox ]
                _ ->
                  let unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
                  in GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntInt")
                          [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_v", GoVar "_m", emitTupleIIExtractFunc ])
                      ] TypeValue) [ rk.expr, vBox, mBox ]
        in
          { stmts: rk.stmts <> rv.stmts <> rm.stmts
          , expr: call
          , exprType: TypeValue
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rv = translate (childContext context Nothing) rk.nextId valArg
        rm = translate (childContext context Nothing) rv.nextId mapArg
        kVar = "mapInsT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_v", GoVar "_m", emitTupleISExtractFunc ])
          ] TypeValue) [ rk.expr, vBox, mBox ]
      in
        { stmts: rk.stmts <> rv.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    _ ->
      let
        keyExpected = case kind of
          OrdInt -> Int
          OrdString -> String
          _ -> Number
        keyGoTy = case kind of
          OrdInt -> TypeInt64
          OrdString -> TypeString
          _ -> TypeFloat64
        helperName = case kind of
          OrdInt -> "OrdMapInsertInt"
          OrdString -> "OrdMapInsertStr"
          _ -> "OrdMapInsertNum"
        rk = translate (childContext context (Just keyExpected)) nextId keyArg
        rv = translate valCtx rk.nextId valArg
        rm = translate (childContext context Nothing) rv.nextId mapArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in case kind, mbValSpec of
        OrdInt, Just spec ->
          let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertIntTyped") [ kCoerced, vTyped, mBox, spec.boxFn ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
        OrdString, Just spec ->
          let vTyped = coerceGoExpr codegenStateRef modNameStr rv.expr rv.exprType spec.goType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStrTyped") [ kCoerced, vTyped, mBox, spec.boxFn ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
        _, _ ->
          let vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
          in
            { stmts: rk.stmts <> rv.stmts <> rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ kCoerced, vBox, mBox ]
            , exprType: TypeValue
            , nextId: rm.nextId
            }
  emitCustomCmpInsert mbDict cmpArg keyArg valArg mapArg =
    let
      boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rv = translate boxedCtx rk.nextId valArg
      rm = translate (childContext context Nothing) rv.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      insertCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_v" TypeValue, Tuple "_m" TypeValue ]
        [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).InsertCmp(_k, _v, _cmp))")
        ] TypeValue) [ cmp.cmpExpr, kBox, vBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rv.stmts <> rm.stmts
      , expr: insertCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }
emitSingleton :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSingleton translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ kArg, vArg ] | namedIn modNameStr "Data.Map.Internal" "singleton" fn ->
      let
        rk = translate (childContext context Nothing) nextId kArg
        rv = translate (childContext context Nothing) rk.nextId vArg
        vBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
        emptyMap = GoSelector (GoVar "gopurs_runtime") "OrdMapEmptyVal"
      in case rk.exprType of
        TypeString -> Just
          { stmts: rk.stmts <> rv.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStr") [ rk.expr, vBox, emptyMap ]
          , exprType: TypeValue
          , nextId: rv.nextId
          }
        TypeInt64 -> Just
          { stmts: rk.stmts <> rv.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertInt") [ rk.expr, vBox, emptyMap ]
          , exprType: TypeValue
          , nextId: rv.nextId
          }
        _ -> Nothing
    _ -> Nothing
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
      kind <- extractOrdKindIn context cmpArg
      guard (kind == OrdInt || kind == OrdString)
      pure { kind, combArg: comb, k: key, v: val, m: mp }
    [ ordArg, comb, key, val, mp ] | namedPrefixIn modNameStr "Data.Map.Internal" "insertWith" fn -> do
      kind <- extractOrdKindIn context ordArg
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

module Gopurs.Intrinsics.MapOps.ModifyOps
  ( emitAlter
  , emitAlterCallback
  , emitDelete
  , emitEq
  , emitMapValues
  , findMinMaxWorker
  , suffixStmtLabels
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (appliedAdt)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(Op2), BackendOperator2(OpIntOrd, OpStringOrd), BackendOperatorOrd(OpEq), BackendSyntax(..))
import Gopurs.Intrinsics.MapOps.OrdHelpers (emitOrdCmpFunc, emitTupleIIExtractFunc, emitTupleISExtractFunc, extractCompareIntDict, extractInlineTupleII, extractOrdKindIn, isLocalLevel, isPureAdtMap, named, namedIn, namedPrefixIn, typedMapValSpec, typedMapValSpecForExprType, typedMapValSpecForGoType, unpackTupleIIKey, unpackTupleISKey)

emitMapValues :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMapValues translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ fArg, mArg ] | namedIn modNameStr "Data.Map.Internal" "mapImpl" fn ->
      Just (emitMap fArg mArg)
    [ dictArg, fArg, mArg ] | named "Data.Functor" "map" fn && named "Data.Map.Internal" "functorMap" dictArg ->
      Just (emitMap fArg mArg)
    [ fArg, mArg ] | isFunctorMapGetProp fn ->
      Just (emitMap fArg mArg)
    _ -> Nothing
  where
  isFunctorMapGetProp e = case unwrapTcoExpr e of
    Accessor dict (GetProp "map") -> named "Data.Map.Internal" "functorMap" dict
    _ -> false
  emitMap fArg mArg =
    let
      mbSameTyped = do
        spec <- typedMapValSpec context mArg
        Tuple mbV (Tuple vLvl body) <- case unwrapTcoExpr fArg of
          Abs p b ->
            let grouped = collectCurriedAbs p b
            in case NEA.toArray grouped.args of
              [ Tuple mv lv ] -> Just (Tuple mv (Tuple lv grouped.body))
              _ -> Nothing
          UncurriedAbs [ Tuple mv lv ] body -> Just (Tuple mv (Tuple lv body))
          _ -> Nothing
        let
          retMatches = case extractFuncType fArg of
            Just { fRet } ->
              fRet == Any || case typedMapValSpecForExprType context fRet of
                Just outSpec -> outSpec.goType == spec.goType
                Nothing -> false
            Nothing -> true
        guard retMatches
        let
          vVar = localId mbV vLvl <> "_mv_" <> show nextId
          bodyBound = Map.insert (localId mbV vLvl) { name: vVar, goType: spec.goType } context.bound
          bodyCtx = (childContext (context { bound = bodyBound }) Nothing) { mbExpectedGoType = Just spec.goType }
          rb = translate bodyCtx (nextId + 1) body
        guard (rb.exprType == spec.goType)
        let
          fnExpr = GoFuncBlock [ Tuple vVar spec.goType ] (flattenStmts rb.stmts <> [ GoReturn rb.expr ]) spec.goType
          rm = translate (childContext context Nothing) rb.nextId mArg
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          mbKeyKind = do
            adt <- appliedAdt (getExprType mArg)
            guard (adt.fullName == "Data.Map.Internal.Map")
            keyTy <- Array.index adt.args 0
            case keyTy of
              Int -> Just OrdInt
              String -> Just OrdString
              _ -> Nothing
          optBody = TailReturnPass.optimizeWithParams (Set.singleton vVar) (GoBlock (flattenStmts rb.stmts <> [ GoReturn rb.expr ]))
          optStmts = case optBody of
            GoBlock ss -> ss
            other -> [ other ]
          usePtrSlot = case spec.goType of
            TypeRecord _ -> onlyPtrSafeSlotUses vVar optStmts
            _ -> false
          slotBind slotVal =
            if usePtrSlot then [ GoAssign vVar (rawGo ("&" <> slotVal)), rawGo ("_ = " <> vVar) ]
            else [ GoAssign vVar (rawGo slotVal), rawGo ("_ = " <> vVar) ]
          fallbackCall = GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") [ fnExpr, GoVar "_m", spec.boxFn, spec.unboxFn ]
          mapExpr = case mbKeyKind, rewriteSlotReturns usePtrSlot vVar "_slots[_i].Val" optStmts of
            Just OrdInt, Just fastStmts ->
              let
                slotsCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedIntTypedSlots") [ spec.goType ]) [ GoVar "_m" ]
                bitDenseCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedIntBitDense") [ spec.goType ]) [ GoVar "_m" ]
                bitDenseIf = case rewriteSlotReturns usePtrSlot vVar "_vals[_i]" optStmts of
                  Just denseStmts ->
                    let denseStmts' = suffixStmtLabels "_dense" denseStmts
                    in
                    [ GoIfElse (rawGo ("_bits, _vals, _ok := " <> printGoExpr bitDenseCall <> "; _ok"))
                        [ GoForRange "_wi, _w := range _bits"
                            [ GoForRange "_w != 0"
                                ([ rawGo "_i := (_wi << 6) + gopurs_runtime.TrailingZeros64(_w)"
                                 , rawGo "_w &= _w - 1"
                                 ] <> slotBind "_vals[_i]" <> denseStmts')
                            ]
                        , GoReturn (GoVar "_m")
                        ]
                        []
                    ]
                  Nothing -> []
              in
                GoCall (GoFuncBlock [ Tuple "_m" TypeValue ]
                  (bitDenseIf <>
                    [ GoIfElse (rawGo ("_slots, _ok := " <> printGoExpr slotsCall <> "; _ok"))
                        [ GoForRange "_i := range _slots"
                            [ GoIfElse (rawGo "_slots[_i].Used == 1")
                                (slotBind "_slots[_i].Val" <> fastStmts)
                                []
                            ]
                        , GoReturn (GoVar "_m")
                        ]
                        []
                    , GoReturn fallbackCall
                    ]) TypeValue) [ mBox ]
            Just OrdString, Just fastStmts ->
              let
                shortCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedStrShortTyped") [ spec.goType ]) [ GoVar "_m" ]
                slotsCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapOwnedStrTypedSlots") [ spec.goType ]) [ GoVar "_m" ]
                shortIf = case rewriteSlotReturns usePtrSlot vVar "_vals[_i]" optStmts of
                  Just shortStmts ->
                    let shortStmts' = suffixStmtLabels "_short" shortStmts
                    in
                    [ GoIfElse (rawGo ("_pks, _vals, _ok := " <> printGoExpr shortCall <> "; _ok"))
                        [ GoForRange "_i, _pk := range _pks"
                            [ GoIfElse (rawGo "_pk != 0")
                                (slotBind "_vals[_i]" <> shortStmts')
                                []
                            ]
                        , GoReturn (GoVar "_m")
                        ]
                        []
                    ]
                  Nothing -> []
              in
                GoCall (GoFuncBlock [ Tuple "_m" TypeValue ]
                  (shortIf <>
                    [ GoIfElse (rawGo ("_slots, _ok := " <> printGoExpr slotsCall <> "; _ok"))
                        [ GoForRange "_i := range _slots"
                            [ GoIfElse (rawGo "_slots[_i].Hash != 0")
                                (slotBind "_slots[_i].Val" <> fastStmts)
                                []
                            ]
                        , GoReturn (GoVar "_m")
                        ]
                        []
                    , GoReturn fallbackCall
                    ]) TypeValue) [ mBox ]
            _, _ ->
              GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValuesTyped") [ fnExpr, mBox, spec.boxFn, spec.unboxFn ]
        pure
          { stmts: rm.stmts
          , expr: mapExpr
          , exprType: TypeValue
          , nextId: rm.nextId
          }
    in case mbSameTyped of
      Just res -> res
      Nothing ->
        let
          mapFn = case unwrapTcoExpr fArg of
            Abs p b ->
              let grouped = collectCurriedAbs p b
              in case NEA.toArray grouped.args of
                [ Tuple mbV vLvl ] -> translateMapBody mbV vLvl grouped.body
                _ -> fallbackFn fArg
            UncurriedAbs [ Tuple mbV vLvl ] body -> translateMapBody mbV vLvl body
            _ -> fallbackFn fArg
          rm = translate (childContext context Nothing) mapFn.nextId mArg
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        in
          { stmts: mapFn.stmts <> rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMapValues") [ mapFn.fnExpr, mBox ]
          , exprType: TypeValue
          , nextId: rm.nextId
          }
  translateMapBody mbV vLvl body =
    let
      vVar = localId mbV vLvl <> "_mv_" <> show nextId
      bodyBound = Map.insert (localId mbV vLvl) { name: vVar, goType: TypeValue } context.bound
      bodyCtx = (childContext (context { bound = bodyBound }) Nothing) { mbExpectedGoType = Just TypeValue }
      rb = translate bodyCtx (nextId + 1) body
      resBox = boxGoExpr codegenStateRef modNameStr rb.expr rb.exprType
    in
      { stmts: StmtEmpty
      , fnExpr: GoFuncBlock [ Tuple vVar TypeValue ] (flattenStmts rb.stmts <> [ GoReturn resBox ]) TypeValue
      , nextId: rb.nextId
      }
  fallbackFn fArg =
    let
      rf = translate (childContext context Nothing) nextId fArg
      fBox = boxGoExpr codegenStateRef modNameStr rf.expr rf.exprType
      fVar = "mapVal_fn_" <> show rf.nextId
    in
      { stmts: rf.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
      , fnExpr: GoFuncBlock [ Tuple "_v" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, GoVar "_v" ]) ]
          TypeValue
      , nextId: rf.nextId + 1
      }
emitDelete :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDelete translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ cmpArg, k, m ] | namedIn modNameStr "Data.Map.Internal" "deleteImpl" fn ->
      case extractOrdKindIn context cmpArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (extractCompareIntDict modNameStr cmpArg) cmpArg k m)
    [ ordArg, k, m ] | namedPrefixIn modNameStr "Data.Map.Internal" "delete" fn ->
      case extractOrdKindIn context ordArg of
        Just kind -> Just (emitTypedDelete kind k m)
        Nothing -> Just (emitCustomCmpDelete (Just ordArg) ordArg k m)
    _ -> Nothing
  where
  emitTypedDelete kind keyArg mapArg = case kind of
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
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntInt") [ aInt, bInt, mBox, emitTupleIIExtractFunc ]
          , exprType: TypeValue
          , nextId: rm.nextId
          }
      Nothing ->
        let
          rk = translate (childContext context Nothing) nextId keyArg
          rm = translate (childContext context Nothing) rk.nextId mapArg
          kVar = "mapDelTII_k_" <> show rm.nextId
          unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
          mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
          call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
            [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntInt") [ unpacked.k0, unpacked.k1, GoVar "_m", emitTupleIIExtractFunc ])
            ] TypeValue) [ rk.expr, mBox ]
        in
          { stmts: rk.stmts <> rm.stmts
          , expr: call
          , exprType: TypeValue
          , nextId: rm.nextId + 1
          }
    OrdTupleIntStr ->
      let
        rk = translate (childContext context Nothing) nextId keyArg
        rm = translate (childContext context Nothing) rk.nextId mapArg
        kVar = "mapDelT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapDeleteTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleISExtractFunc ])
          ] TypeValue) [ rk.expr, mBox ]
      in
        { stmts: rk.stmts <> rm.stmts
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
          OrdInt -> "OrdMapDeleteInt"
          OrdString -> "OrdMapDeleteStr"
          _ -> "OrdMapDeleteNum"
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
      cmp = emitOrdCmpFunc translate context nextId mbDict cmpArg
      rk = translate boxedCtx cmp.nextId keyArg
      rm = translate (childContext context Nothing) rk.nextId mapArg
      kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
      deleteCall = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue ]
        [ rawGo "_om := gopurs_runtime.AsOrdMap(_m)"
        , GoIfElse (rawGo "_om.Size() == 0") [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om)") ] []
        , GoReturn (rawGo "gopurs_runtime.OrdMapVal(_om.DeleteCmp(_k, _cmp))")
        ] TypeValue) [ cmp.cmpExpr, kBox, mBox ]
    in
      { stmts: cmp.stmts <> rk.stmts <> rm.stmts
      , expr: deleteCall
      , exprType: TypeValue
      , nextId: rm.nextId
      }
emitAlterCallback
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> { stmts :: StmtTree, expr :: GoExpr, nextId :: Int }
emitAlterCallback translate context@{ codegenStateRef, modNameStr } nextId fnArg =
  let
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    maybeExprTy = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ Any ]
    retTy = TypeResults [ TypeValue, TypeBool ]
  in case unwrapTcoExpr fnArg of
    Abs p b | NEA.length p == 1 ->
      let
        Tuple mbCur curLvl = NEA.head p
        suffix = show nextId
        curVar = "mapAlt_cur_" <> suffix
        resVar = "mapAlt_res_" <> suffix
        curBind = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_oldV", GoVar "_ok" ]
        bodyCtx = (childContext context (Just maybeExprTy))
          { bound = Map.insert (localId mbCur curLvl) { name: curVar, goType: maybeStructTy } context.bound
          , mbExpectedGoType = Just maybeStructTy
          }
        rBody = translate bodyCtx (nextId + 1) b
        bodyStmts = case rBody.exprType of
          TypeStructValue "Data.Maybe.Maybe" [ jTy, _ ] ->
            [ GoAssign curVar curBind
            , GoMutate "_" (GoVar curVar)
            ] <> flattenStmts rBody.stmts
              <> [ GoAssign resVar rBody.expr
                 , GoReturn (rawGo (printGoExpr (boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar resVar) "V0") jTy) <> ", " <> resVar <> ".V1"))
                 ]
          _ ->
            let
              vBox = boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
              justHash = hashString "Data_Data_Maybe_Just"
              justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
              v0 = GoConstructorAccess (GoVar resVar) justSym [ TypeValue ] 0 false
              unboxedVar = "mapAlt_v0_" <> suffix
            in
              [ GoAssign curVar curBind
              , GoMutate "_" (GoVar curVar)
              ] <> flattenStmts rBody.stmts
                <> [ GoAssign resVar vBox
                   , GoIfElse (rawGo (resVar <> ".Type == 9 && " <> resVar <> ".IntVal == " <> justHash <> " && " <> resVar <> ".UnsafePtr != nil"))
                       [ GoAssign unboxedVar v0
                       , GoReturn (rawGo (unboxedVar <> ", true"))
                       ]
                       [ GoReturn (rawGo "gopurs_runtime.Value{}, false") ]
                   ]
      in
        { stmts: StmtEmpty
        , expr: GoFuncBlock [ Tuple "_oldV" TypeValue, Tuple "_ok" TypeBool ] bodyStmts retTy
        , nextId: rBody.nextId
        }
    _ ->
      let
        rf = translate (childContext context Nothing) nextId fnArg
        fVar = "mapAlt_fn_" <> show rf.nextId
        fBox = boxGoExpr codegenStateRef modNameStr rf.expr rf.exprType
        resVar = "mapAlt_res_" <> show rf.nextId
        unboxedVar = "mapAlt_v0_" <> show rf.nextId
        justHash = hashString "Data_Data_Maybe_Just"
        justSym = generated "Data_Maybe" "Constructor_Data_Maybe_Just"
        inBox = boxGoExpr codegenStateRef modNameStr
          (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_oldV", GoVar "_ok" ])
          maybeStructTy
        v0 = GoConstructorAccess (GoVar resVar) justSym [ TypeValue ] 0 false
        cb = GoFuncBlock [ Tuple "_oldV" TypeValue, Tuple "_ok" TypeBool ]
          [ GoAssign resVar (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, inBox ])
          , GoIfElse (rawGo (resVar <> ".Type == 9 && " <> resVar <> ".IntVal == " <> justHash <> " && " <> resVar <> ".UnsafePtr != nil"))
              [ GoAssign unboxedVar v0
              , GoReturn (rawGo (unboxedVar <> ", true"))
              ]
              [ GoReturn (rawGo "gopurs_runtime.Value{}, false") ]
          ] retTy
      in
        { stmts: rf.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
        , expr: cb
        , nextId: rf.nextId + 1
        }
emitAlter :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitAlter translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "alter" fn)
  { ordArg, fnArg, kArg, mArg } <- case args of
    [ o, f, k, m ] -> Just { ordArg: o, fnArg: f, kArg: k, mArg: m }
    _ -> Nothing
  case extractOrdKindIn context ordArg of
    Just OrdTupleIntInt ->
      let
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context Nothing) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kVar = "mapAltTII_k_" <> show rm.nextId
        unpacked = unpackTupleIIKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapAlterTupleIntInt") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleIIExtractFunc, GoVar "_f" ]) ] TypeValue)
          [ rk.expr, mBox, rFn.expr ]
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    Just OrdTupleIntStr ->
      let
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context Nothing) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kVar = "mapAltT_k_" <> show rm.nextId
        unpacked = unpackTupleISKey context (GoVar kVar) rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple kVar rk.exprType, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapAlterTupleIntStr") [ unpacked.k0, unpacked.k1, unpacked.kBox, GoVar "_m", emitTupleISExtractFunc, GoVar "_f" ]) ] TypeValue)
          [ rk.expr, mBox, rFn.expr ]
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId + 1
        }
    Just kind | kind == OrdInt || kind == OrdString ->
      let
        Tuple keyExpected keyGoTy = case kind of
          OrdInt -> Tuple Int TypeInt64
          _ -> Tuple String TypeString
        helper = case kind of
          OrdInt -> "OrdMapAlterInt"
          _ -> "OrdMapAlterStr"
        rFn = emitAlterCallback translate context nextId fnArg
        rk = translate (childContext context (Just keyExpected)) rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kCoerced = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType keyGoTy
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      in Just
        { stmts: rFn.stmts <> rk.stmts <> rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ kCoerced, mBox, rFn.expr ]
        , exprType: TypeValue
        , nextId: rm.nextId
        }
    _ ->
      let
        boxedCtx = (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
        cmp = emitOrdCmpFunc translate context nextId (Just ordArg) ordArg
        rFn = emitAlterCallback translate context cmp.nextId fnArg
        rk = translate boxedCtx rFn.nextId kArg
        rm = translate (childContext context Nothing) rk.nextId mArg
        kBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
        cmpTy = TypeFunc [ TypeValue, TypeValue ] (TypeInterface "int")
        alterTy = TypeFunc [ TypeValue, TypeBool ] (TypeResults [ TypeValue, TypeBool ])
        call = GoCall (GoFuncBlock [ Tuple "_cmp" cmpTy, Tuple "_k" TypeValue, Tuple "_m" TypeValue, Tuple "_f" alterTy ]
          [ GoReturn (rawGo "gopurs_runtime.OrdMapVal(gopurs_runtime.AsOrdMap(_m).AlterCmp(_k, _cmp, _f))") ] TypeValue)
          [ cmp.cmpExpr, kBox, mBox, rFn.expr ]
      in Just
        { stmts: cmp.stmts <> rFn.stmts <> rk.stmts <> rm.stmts
        , expr: call
        , exprType: TypeValue
        , nextId: rm.nextId
        }
findMinMaxWorker
  :: ExprContext
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> Maybe ExprResult
findMinMaxWorker context@{ codegenStateRef, modNameStr } ident params resultType = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  isMin <-
    if ident == "findMin" || String.indexOf (Pattern "findMin__") ident == Just 0 then Just true
    else if ident == "findMax" || String.indexOf (Pattern "findMax__") ident == Just 0 then Just false
    else Nothing
  mParam <- case params of
    [ Tuple p TypeValue ] -> Just p
    _ -> Nothing
  case resultType of
    TypeStructValue "Data.Maybe.Maybe" [ recTy@(TypeRecord fields), TypeBool ] -> do
      Tuple _ kTy <- Array.find (\(Tuple k _) -> k == "key") fields
      Tuple _ vTy <- Array.find (\(Tuple k _) -> k == "value") fields
      let
        mbTypedSpec = case kTy of
          TypeInt64 -> typedMapValSpecForGoType context vTy
          _ -> Nothing
        block = case mbTypedSpec of
          Just spec ->
            let
              helperName = if isMin then "OrdMapFindMinIntTyped" else "OrdMapFindMaxIntTyped"
              orderedProps = map (\(Tuple fieldName _) ->
                if fieldName == "key" then Tuple fieldName (GoVar "_k") else Tuple fieldName (GoVar "_v")) fields
              recExpr = GoRecordDict recTy orderedProps
              resVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] [ recExpr, GoVar "_ok" ]
            in
              GoCall (GoFuncBlock []
                [ GoAssign "_unbox" spec.unboxFn
                , rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ", _unbox)")
                , GoReturn resVal
                ] resultType) []
          Nothing ->
            let
              Tuple helperName kSourceTy = case kTy of
                TypeInt64 -> Tuple (if isMin then "OrdMapFindMinInt" else "OrdMapFindMaxInt") TypeInt64
                _ -> Tuple (if isMin then "OrdMapFindMin" else "OrdMapFindMax") TypeValue
              kCoerced = coerceGoExpr codegenStateRef modNameStr (GoVar "_k") kSourceTy kTy
              vCoerced = coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy
              orderedProps = map (\(Tuple fieldName _) ->
                if fieldName == "key" then Tuple fieldName kCoerced else Tuple fieldName vCoerced) fields
              recExpr = GoRecordDict recTy orderedProps
              justVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] [ recExpr, rawGo "true" ]
              nothingVal = GoStructValue "Data.Maybe.Maybe" [ recTy, TypeBool ] []
            in
              GoCall (GoFuncBlock []
                [ rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ")")
                , GoIfElse (rawGo "!_ok") [ GoReturn nothingVal ] []
                , GoReturn justVal
                ] resultType) []
      pure { stmts: StmtEmpty, expr: block, exprType: resultType, nextId: 0 }
    TypeValue ->
      let
        helperName = if isMin then "OrdMapFindMin" else "OrdMapFindMax"
        recTy = TypeRecord [ Tuple "key" TypeValue, Tuple "value" TypeValue ]
        recBox = boxGoExpr codegenStateRef modNameStr
          (GoRecordDict recTy [ Tuple "key" (GoVar "_k"), Tuple "value" (GoVar "_v") ]) recTy
        maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
        justVal = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ recBox, rawGo "true" ]
        nothingVal = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] []
        block = GoCall (GoFuncBlock []
          [ rawGo ("_k, _v, _ok := gopurs_runtime." <> helperName <> "(" <> mParam <> ")")
          , GoIfElse (rawGo "!_ok") [ GoReturn nothingVal ] []
          , GoReturn justVal
          ] maybeStructTy) []
      in Just { stmts: StmtEmpty, expr: block, exprType: maybeStructTy, nextId: 0 }
    _ -> Nothing
emitEq :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitEq translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedIn modNameStr "Data.Map.Internal" "eqImpl" fn)
  { eqKArg, eqVArg, m1Arg, m2Arg } <- case args of
    [ eqK, eqV, m1, m2 ] -> Just { eqKArg: eqK, eqVArg: eqV, m1Arg: m1, m2Arg: m2 }
    _ -> Nothing
  let
    isStrEq e =
      named "Data.Eq" "eqStringImpl" e
        || case unwrapTcoExpr e of
            Accessor d (GetProp "eq") -> named "Data.Eq" "eqString" d
            Abs ps body -> case NEA.toArray (collectCurriedAbs ps body).args of
              [ Tuple _ l1, Tuple _ l2 ] -> case unwrapTcoExpr (collectCurriedAbs ps body).body of
                PrimOp (Op2 (OpStringOrd OpEq) a b) ->
                  (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
                _ -> false
              _ -> false
            UncurriedAbs [ Tuple _ l1, Tuple _ l2 ] body -> case unwrapTcoExpr body of
              PrimOp (Op2 (OpStringOrd OpEq) a b) ->
                (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
              _ -> false
            _ -> false
    isIntEq e =
      named "Data.Eq" "eqIntImpl" e
        || case unwrapTcoExpr e of
            Accessor d (GetProp "eq") -> named "Data.Eq" "eqInt" d
            Abs ps body -> case NEA.toArray (collectCurriedAbs ps body).args of
              [ Tuple _ l1, Tuple _ l2 ] -> case unwrapTcoExpr (collectCurriedAbs ps body).body of
                PrimOp (Op2 (OpIntOrd OpEq) a b) ->
                  (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
                _ -> false
              _ -> false
            UncurriedAbs [ Tuple _ l1, Tuple _ l2 ] body -> case unwrapTcoExpr body of
              PrimOp (Op2 (OpIntOrd OpEq) a b) ->
                (isLocalLevel l1 a && isLocalLevel l2 b) || (isLocalLevel l2 a && isLocalLevel l1 b)
              _ -> false
            _ -> false
  if isStrEq eqKArg then
    let
      rv = translate (childContext context Nothing) nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEqStr") [ eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }
  else if isIntEq eqKArg then
    let
      rv = translate (childContext context Nothing) nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEqInt") [ eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }
  else
    let
      rk = translate (childContext context Nothing) nextId eqKArg
      rv = translate (childContext context Nothing) rk.nextId eqVArg
      rm1 = translate (childContext context Nothing) rv.nextId m1Arg
      rm2 = translate (childContext context Nothing) rm1.nextId m2Arg
      eqKBox = boxGoExpr codegenStateRef modNameStr rk.expr rk.exprType
      eqVBox = boxGoExpr codegenStateRef modNameStr rv.expr rv.exprType
      m1Box = boxGoExpr codegenStateRef modNameStr rm1.expr rm1.exprType
      m2Box = boxGoExpr codegenStateRef modNameStr rm2.expr rm2.exprType
    in Just
      { stmts: rk.stmts <> rv.stmts <> rm1.stmts <> rm2.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapEq") [ eqKBox, eqVBox, m1Box, m2Box ]
      , exprType: TypeBool
      , nextId: rm2.nextId
      }
-- | Check that `vVar` is only ever read through struct field selectors
-- | (safe on `*Rec` in Go via auto-deref), returned directly (`GoReturn (GoVar vVar)`),
-- | or used as the base of `GoRecordUpdateNative` in a `GoReturn`.
-- | Fails closed on any bare `GoVar vVar`, raw Go text mentioning `vVar`, or nested loop.
onlyPtrSafeSlotUses :: String -> Array GoExpr -> Boolean
onlyPtrSafeSlotUses vVar = Array.all checkStmt
  where
  checkStmt = case _ of
    GoReturn (GoVar v) | v == vVar -> true
    GoReturn (GoRecordUpdateNative _ (GoVar v) updates) | v == vVar ->
      Array.all (\(Tuple _ e) -> checkExpr e) updates
    GoReturn e -> checkExpr e
    GoBlock ss -> Array.all checkStmt ss
    GoIfElse c y n -> checkExpr c && Array.all checkStmt y && Array.all checkStmt n
    GoAssign lhs e -> lhs /= vVar && checkExpr e
    GoMutate lhs e -> not (String.contains (Pattern vVar) lhs) && checkExpr e
    GoRaw r -> not (String.contains (Pattern vVar) r.text)
    _ -> false
  checkExpr = case _ of
    GoVar v -> v /= vVar
    GoRecordFieldAccess (GoVar v) _ | v == vVar -> true
    GoRecordAccess (GoVar v) _ | v == vVar -> true
    GoStructAccess (GoVar v) _ | v == vVar -> true
    GoSelector (GoVar v) _ | v == vVar -> true
    GoRecordFieldAccess o _ -> checkExpr o
    GoRecordAccess o _ -> checkExpr o
    GoStructAccess o _ -> checkExpr o
    GoSelector o _ -> checkExpr o
    GoCall fn args -> checkExpr fn && Array.all checkExpr args
    GoBinOp _ l r -> checkExpr l && checkExpr r
    GoPrefixOp _ e -> checkExpr e
    GoTypeAssertion e _ -> checkExpr e
    GoIndex e i -> checkExpr e && checkExpr i
    GoRecordDict _ ps -> Array.all (\(Tuple _ e) -> checkExpr e) ps
    GoRecordUpdateNative _ o ps -> checkExpr o && Array.all (\(Tuple _ e) -> checkExpr e) ps
    GoStructValue _ _ args -> Array.all checkExpr args
    GoConstructor _ _ _ args -> Array.all checkExpr args
    GoConstructorAccess o _ _ _ _ -> checkExpr o
    GoInt _ -> true
    GoString _ -> true
    GoRef _ -> true
    GoRaw r -> not (String.contains (Pattern vVar) r.text)
    _ -> false

-- | Rewrite top-level `GoReturn` statements of an inline map-values callback
-- | into in-place slot updates (`_slots[_i].Val = e; continue`), eliding both
-- | copy and GC write barrier when the branch returns the input parameter
-- | unchanged (`return vVar` -> `continue`). When `usePtrSlot` is true, record
-- | updates on `vVar` mutate only the updated fields in place without copying
-- | the entire record. Fails closed on inner loops or raw `return` statements.
rewriteSlotReturns :: Boolean -> String -> String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteSlotReturns usePtrSlot vVar slotVal = goArr
  where
  normRecField f =
    if String.indexOf (Pattern "P_") f == Just 0 then f
    else recordFieldName f
  goArr ss = Foldable.foldl
    (\mbAcc s -> do
      acc <- mbAcc
      s' <- goStmt s
      pure (acc <> s'))
    (Just [])
    ss
  goStmt = case _ of
    GoReturn (GoVar v) | v == vVar -> Just [ rawGo "continue" ]
    GoReturn (GoRecordUpdateNative _ (GoVar v) updates) | usePtrSlot && v == vVar && not (Array.null updates) ->
      if Array.length updates == 1 then
        case Array.head updates of
          Just (Tuple f e) -> Just [ GoMutate (vVar <> "." <> normRecField f) e, rawGo "continue" ]
          Nothing -> Just [ rawGo "continue" ]
      else
        let
          indexed = Array.mapWithIndex Tuple updates
          assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__omf_" <> show i) e) indexed
          muts = map (\(Tuple i (Tuple f _)) -> GoMutate (vVar <> "." <> normRecField f) (GoVar ("__omf_" <> show i))) indexed
        in Just (assigns <> muts <> [ rawGo "continue" ])
    GoReturn e -> Just [ GoMutate slotVal e, rawGo "continue" ]
    GoBlock inner -> map (\ss -> [ GoBlock ss ]) (goArr inner)
    GoIfElse c y n -> do
      y' <- goArr y
      n' <- goArr n
      Just [ GoIfElse c y' n' ]
    GoFor _ _ -> Nothing
    GoForRange _ _ -> Nothing
    GoRaw code ->
      let t = String.trim code.text
      in if t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing then Nothing
         else Just [ GoRaw code ]
    other -> Just [ other ]

-- | Rename Go labels defined within a duplicated fast-path statement block
-- | (and matching `goto` targets) so emitting two in-place fast paths in the
-- | same Go function never defines duplicate labels.
suffixStmtLabels :: String -> Array GoExpr -> Array GoExpr
suffixStmtLabels suffix stmts =
  let
    defined = collectLabels stmts
  in
    if Set.isEmpty defined then stmts
    else map (renameStmt defined) stmts
  where
  labelDefOf text = do
    lbl <- String.stripSuffix (Pattern ":") (String.trim text)
    guard (lbl /= "" && not (String.contains (Pattern " ") lbl) && not (String.contains (Pattern "\t") lbl) && not (String.contains (Pattern "\n") lbl) && not (String.contains (Pattern ":") lbl))
    pure lbl
  collectLabels = Foldable.foldl (\acc s -> Set.union acc (collectStmt s)) Set.empty
  collectStmt = case _ of
    GoRaw { text } -> case labelDefOf text of
      Just lbl -> Set.singleton lbl
      Nothing -> Set.empty
    GoBlock inner -> collectLabels inner
    GoIfElse _ y n -> Set.union (collectLabels y) (collectLabels n)
    _ -> Set.empty
  renameStmt defined = case _ of
    GoRaw code ->
      let trimmed = String.trim code.text
      in case labelDefOf trimmed of
        Just lbl | Set.member lbl defined -> GoRaw (code { text = lbl <> suffix <> ":" })
        _ -> case String.stripPrefix (Pattern "goto ") trimmed of
          Just lbl | Set.member lbl defined -> GoRaw (code { text = "goto " <> lbl <> suffix })
          _ -> GoRaw code
    GoBlock inner -> GoBlock (map (renameStmt defined) inner)
    GoIfElse c y n -> GoIfElse c (map (renameStmt defined) y) (map (renameStmt defined) n)
    other -> other

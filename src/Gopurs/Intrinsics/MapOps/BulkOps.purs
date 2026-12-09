module Gopurs.Intrinsics.MapOps.BulkOps
  ( analyzeLocalInsertWithOrd
  , emitArrayToSet
  , emitFromFoldableCurried
  , emitFromFoldableWith
  , emitLetSetFromFoldable
  , emitSetOp
  , extractArrayFoldl
  , fromFoldableWithWorker
  , isEmptyMapOrSet
  , isSpecializedFilterWithKey
  , toUnfoldableWorker
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, extractUncurriedAbs, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, KeyOrd(..), StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo, sanitizeName, structTypeName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoSymbol (generated)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendSyntax(..), Level)
import Gopurs.Intrinsics.MapOps.OrdHelpers (extractCompareIntDict, extractOrdKind, extractOrdKindIn, isLocalLevel, isPureAdtMap, named, namedIn, namedPrefix, namedPrefixIn, ordCmpClosure, typedMapValSpec)
import Gopurs.Intrinsics.MapOps.PointOps (emitCombineCallback)

emitFromFoldableWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromFoldableWith translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefixIn modNameStr "Data.Map.Internal" "fromFoldableWith" fn)
  { ordArg, combArg, arrArg } <- case args of
    [ o, foldDict, c, a ] | named "Data.Foldable" "foldableArray" foldDict ->
      Just { ordArg: o, combArg: c, arrArg: a }
    _ -> Nothing
  kind <- extractOrdKindIn context ordArg
  guard (kind == OrdInt || kind == OrdString)
  let
    rComb = emitCombineCallback translate context nextId combArg
    rArr = translate (childContext context Nothing) rComb.nextId arrArg
    suffix = show rArr.nextId
    valsVar = "mapFFW_vals_" <> suffix
    helperName = case kind of
      OrdInt -> "OrdMapFromPairsIntWith"
      _ -> "OrdMapFromPairsStrWith"
    kRetTy = case kind of
      OrdInt -> TypeResults [ TypeInt64, TypeValue ]
      _ -> TypeResults [ TypeString, TypeValue ]
    tupleSym = generated "Data_Tuple" "Constructor_Data_Tuple_Tuple"
    resultExpr = case kind, rArr.exprType of
      OrdString, TypeNativeArray (TypeStructPointer ptr)
        | ptr.structName == "Constructor_Data_Tuple_Tuple", [ TypeString, vGoTy ] <- ptr.typeArgs ->
            let
              pVar = "mapFFW_p_" <> suffix
              vBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar pVar) "V1") vGoTy
              getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                [ GoAssign pVar (GoIndex (GoVar valsVar) (GoVar "_i"))
                , GoAssign "_v" vBox
                , GoReturn (rawGo (pVar <> ".V0, _v"))
                ] kRetTy
            in GoCall (GoFuncBlock [ Tuple valsVar rArr.exprType ]
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                    [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ]) ] TypeValue)
                [ rArr.expr ]
      OrdInt, TypeNativeArray (TypeStructPointer ptr)
        | ptr.structName == "Constructor_Data_Tuple_Tuple", [ TypeInt64, vGoTy ] <- ptr.typeArgs ->
            let
              pVar = "mapFFW_p_" <> suffix
              vBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar pVar) "V1") vGoTy
              getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
                [ GoAssign pVar (GoIndex (GoVar valsVar) (GoVar "_i"))
                , GoAssign "_v" vBox
                , GoReturn (rawGo (pVar <> ".V0, _v"))
                ] kRetTy
            in GoCall (GoFuncBlock [ Tuple valsVar rArr.exprType ]
                [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                    [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ]) ] TypeValue)
                [ rArr.expr ]
      _, _ ->
        let
          arrBox = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
          kAccess = GoConstructorAccess (GoIndex (GoVar valsVar) (GoVar "_i")) tupleSym [ TypeValue, TypeValue ] 0 false
          vAccess = GoConstructorAccess (GoIndex (GoVar valsVar) (GoVar "_i")) tupleSym [ TypeValue, TypeValue ] 1 false
          kRead = case kind of
            OrdInt -> GoSelector kAccess "IntVal"
            _ -> GoCall (GoSelector kAccess "StrVal") []
          getFn = GoFuncBlock [ Tuple "_i" (TypeInterface "int") ]
            [ GoAssign "_k" kRead
            , GoAssign "_v" vAccess
            , GoReturn (rawGo "_k, _v")
            ] kRetTy
        in GoCall (GoFuncBlock [ Tuple "_arr" TypeValue ]
            [ GoAssign valsVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_arr" ])
            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") helperName)
                [ GoCall (GoVar "len") [ GoVar valsVar ], getFn, rComb.expr ])
            ] TypeValue) [ arrBox ]
  pure
    { stmts: rComb.stmts <> rArr.stmts
    , expr: resultExpr
    , exprType: TypeValue
    , nextId: rArr.nextId + 1
    }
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
  case extractOrdKindIn context ordArg of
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
isSpecializedFilterWithKey :: String -> TcoExpr -> Boolean
isSpecializedFilterWithKey currentMod expr = case qualifiedTarget expr of
  Just target ->
    (target.mbMod == Just (ModuleName "Data.Map.Internal") || (target.mbMod == Nothing && currentMod == "Data_Map_Internal"))
      && String.indexOf (Pattern "filterWithKey__") target.name == Just 0
  Nothing -> false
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
emitArrayToSet :: TranslateExpr -> ExprContext -> Int -> KeyOrd -> TcoExpr -> ExprResult
emitArrayToSet translate context@{ codegenStateRef, modNameStr } nextId kind arrArg =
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
  in
    { stmts: rArr.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") runtimeFn) [ nativeArg ]
    , exprType: TypeValue
    , nextId: rArr.nextId
    }
emitLetSetFromFoldable :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetSetFromFoldable translate context@{ modNameStr } nextId _mbIdent insertLvl binding body = do
  guard (not (isPureAdtMap context))
  kind <- case collectGoSpine binding of
    Tuple fn spine -> case getGoSpineArgs spine of
      [ ordArg ] | namedPrefixIn modNameStr "Data.Set" "insert" fn -> do
        k <- extractOrdKindIn context ordArg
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
        [ aArg, mArg ] | isLocalLevel elemLvl aArg && isLocalLevel mapLvl mArg ->
          Just (emitArrayToSet translate context nextId kind arrArg)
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
emitFromFoldableCurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromFoldableCurried translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Data.Array" "fromFoldable" fn)
  Tuple helperName mapArg <- case args of
    [ dict, m ]
      | named "Data.Map.Internal" "foldableMap" dict -> Just (Tuple "OrdMapValues" m)
      | named "Data.Set" "foldableSet" dict -> Just (Tuple "OrdMapKeys" m)
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId mapArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  case helperName of
    "OrdMapValues" -> case typedMapValSpec context mapArg of
      Just spec ->
        pure
          { stmts: rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapValuesTyped") [ mBox, spec.unboxFn ]
          , exprType: TypeNativeArray spec.goType
          , nextId: rm.nextId
          }
      Nothing ->
        pure
          { stmts: rm.stmts
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
          , exprType: TypeNativeArray TypeValue
          , nextId: rm.nextId
          }
    _ ->
      pure
        { stmts: rm.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
        , exprType: TypeNativeArray TypeValue
        , nextId: rm.nextId
        }
toUnfoldableWorker
  :: ExprContext
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> Maybe ExprResult
toUnfoldableWorker context@{ codegenStateRef, modNameStr } ident params resultType = do
  guard (modNameStr == "Data_Map_Internal" && not (isPureAdtMap context))
  guard (String.indexOf (Pattern "toUnfoldable__") ident == Just 0)
  mParam <- case params of
    [ Tuple p TypeValue ] -> Just p
    _ -> Nothing
  Tuple kTy vTy <- case resultType of
    TypeNativeArray (TypeStructPointer ptr)
      | ptr.structName == "Constructor_Data_Tuple_Tuple" -> case ptr.typeArgs of
          [ k, v ] -> Just (Tuple k v)
          _ -> Nothing
    _ -> Nothing
  let
    tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ kTy, vTy ]
    isTypedVal = case vTy of
      TypeRecord _ -> true
      TypeStructValue _ _ -> true
      TypeNativeArray _ -> true
      TypeStructPointer _ -> true
      _ -> false
    unboxFn = GoFuncBlock [ Tuple "_v" TypeValue ] [ GoReturn (coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy) ] vTy
    itemsStmts = case kTy of
      TypeInt64 | isTypedVal ->
        [ GoAssign "_unbox" unboxFn
        , rawGo ("_items := gopurs_runtime.OrdMapItemsIntTyped(" <> mParam <> ", _unbox)")
        ]
      TypeString | isTypedVal ->
        [ GoAssign "_unbox" unboxFn
        , rawGo ("_items := gopurs_runtime.OrdMapItemsStrTyped(" <> mParam <> ", _unbox)")
        ]
      _ ->
        [ rawGo ("_items := gopurs_runtime.OrdMapItems(" <> mParam <> ")") ]
    kExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar "_it") "Key"
      TypeString | isTypedVal -> GoSelector (GoVar "_it") "Key"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_it") "Key") TypeValue kTy
    vExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar "_it") "Val"
      TypeString | isTypedVal -> GoSelector (GoVar "_it") "Val"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar "_it") "Val") TypeValue vTy
    block = GoCall (GoFuncBlock []
      (itemsStmts <>
        [ GoAssign "_nodes" (GoCall (GoVar "make") [ rawGo ("[]" <> tupleStructStr), GoCall (GoVar "len") [ GoVar "_items" ] ])
        , GoAssign "_out" (GoCall (GoVar "make") [ rawGo (goTypeToStr resultType), GoCall (GoVar "len") [ GoVar "_items" ] ])
        , GoForRange "_i, _it := range _items"
            [ rawGo "_nodes[_i].Rc = 1"
            , GoMutate "_nodes[_i].V0" kExpr
            , GoMutate "_nodes[_i].V1" vExpr
            , rawGo "_out[_i] = &_nodes[_i]"
            ]
        , GoReturn (GoVar "_out")
        ]) resultType) []
  pure { stmts: StmtEmpty, expr: block, exprType: resultType, nextId: 0 }

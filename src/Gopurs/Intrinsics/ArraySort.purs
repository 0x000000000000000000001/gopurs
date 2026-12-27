module Gopurs.Intrinsics.ArraySort (emit, intComparator, isCanonicalOrdImpl, staticOrderingConversion) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldM)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Intrinsics.NumericOps (extractScalarOrdArgs)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Pair(..))

-- The standard Int comparator is pure and fully known. Preserve any dynamic
-- Ordering conversion, including all of its calls; closed pure Ordering -> Int
-- literal lambdas (such as Data.Array.sortBy's) specialize directly to native
-- comparisons without per-element closures. Other comparators with static
-- Ordering -> Int conversions stay on their native Go slice type, run an O(N)
-- Schwarzian sort when tagged with ComparingKeyInt/String/Float, use attached
-- native FunctionData[func(T, T) Value] comparators without per-element boxing,
-- and fall back to direct slices.SortStableFunc without FFI boxing.
-- Saturated Data.Array.sortBy / sortBy__* calls with inline 2-arg lambdas lower
-- directly to slices.SortStableFunc so Go inlines the comparator body.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args
  | named "Data.Array" "sortByImpl" fn && Array.length args == 3 = do
      comparator <- Array.head args
      if intComparator comparator then
        emitIntSortByImpl translate context nextId args
      else
        emitGeneralSortByImpl translate context nextId args
  | namedSortBy fn && Array.length args == 2 =
      emitInlineSortBy translate context nextId args
  | otherwise = Nothing

namedSortBy :: TcoExpr -> Boolean
namedSortBy expression = case qualifiedTarget expression of
  Just target ->
    target.mbMod == Just (ModuleName "Data.Array")
      && (target.name == "sortBy" || String.indexOf (Pattern "sortBy__") target.name == Just 0)
  Nothing -> false

emitInlineSortBy :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineSortBy translate context@{ codegenStateRef, modNameStr } nextId args = do
  compArg <- Array.index args 0
  arrArg <- Array.index args 1
  Tuple (Tuple aParam bParam) compBody <- case unwrapTcoExpr compArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ aP, bP ] -> Just (Tuple (Tuple aP bP) grouped.body)
        _ -> Nothing
    _ -> Nothing
  let
    rArr = translate (childContext context Nothing) nextId arrArg
    Tuple isNative elemGoTy = case rArr.exprType of
      TypeNativeArray inner -> Tuple true inner
      _ -> Tuple false TypeValue
    retGoTy = if isNative then TypeNativeArray elemGoTy else TypeValue
    elemTyStr = goTypeToStr elemGoTy
    sliceTyStr = "[]" <> elemTyStr
    gtHash = hashString "Data_Data_Ordering_GT"
    orderingType = ADT "Data.Ordering.Ordering" [ "Data", "Ordering", "Ordering" ] []
    suffix = show rArr.nextId
    aVar = "sortBy_a_" <> suffix
    bVar = "sortBy_b_" <> suffix
    Tuple mbA aLvl = aParam
    Tuple mbB bLvl = bParam
    bodyBound = Map.insert (localId mbB bLvl) { name: bVar, goType: elemGoTy }
      (Map.insert (localId mbA aLvl) { name: aVar, goType: elemGoTy } context.bound)
    leCompiled = case extractScalarOrdArgs compBody of
      Just { kind, aArg, bArg } ->
        let
          kCtx = (childContext (context { bound = bodyBound }) Nothing) { mbExpectedGoType = Just kind }
          rKA = translate kCtx (rArr.nextId + 1) aArg
          rKB = translate kCtx rKA.nextId bArg
          kA = coerceGoExpr codegenStateRef modNameStr rKA.expr rKA.exprType kind
          kB = coerceGoExpr codegenStateRef modNameStr rKB.expr rKB.exprType kind
          leExpr = case kind of
            TypeBool -> GoBinOp "||" (GoPrefixOp "!" kA) kB
            _ -> GoBinOp "<=" kA kB
        in
          { stmts: [ GoMutate "_" (GoVar aVar), GoMutate "_" (GoVar bVar) ]
              <> flattenStmts rKA.stmts
              <> flattenStmts rKB.stmts
              <> [ GoReturn leExpr ]
          , nextId: rKB.nextId
          }
      Nothing ->
        let
          bodyCtx = (childContext (context { bound = bodyBound }) (Just orderingType))
            { mbExpectedGoType = Just TypeUint32 }
          rBody = translate bodyCtx (rArr.nextId + 1) compBody
          tagExpr = case rBody.exprType of
            TypeUint32 -> rBody.expr
            _ -> GoCall (GoVar "uint32") [ GoSelector (boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType) "IntVal" ]
        in
          { stmts: [ GoMutate "_" (GoVar aVar), GoMutate "_" (GoVar bVar) ]
              <> flattenStmts rBody.stmts
              <> [ GoReturn (GoBinOp "!=" tagExpr (rawGo ("uint32(" <> gtHash <> ")"))) ]
          , nextId: rBody.nextId
          }
    leFn = GoFuncBlock [ Tuple aVar elemGoTy, Tuple bVar elemGoTy ] leCompiled.stmts TypeBool
    returnOut outVar =
      if isNative then GoReturn (GoVar outVar)
      else GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoVar outVar ])
    srcAssign =
      if isNative then GoAssign "_src" (GoVar "_in")
      else GoAssign "_src" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_in" ])
    inParamTy = if isNative then TypeNativeArray elemGoTy else TypeValue
    inArgExpr = if isNative then rArr.expr else boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
    mergeSortStmts =
      [ GoAssign "_ms_le" leFn
      , rawGo "_ms_n := len(_out)"
      , GoIfElse (rawGo "_ms_n <= 24")
          [ rawGo "for _ms_i := 1; _ms_i < _ms_n; _ms_i++ { _ms_v := _out[_ms_i]; _ms_j := _ms_i - 1; for _ms_j >= 0 && !_ms_le(_out[_ms_j], _ms_v) { _out[_ms_j+1] = _out[_ms_j]; _ms_j-- }; _out[_ms_j+1] = _ms_v }" ]
          [ GoAssign "_ms_buf" (GoCall (GoVar "make") [ rawGo sliceTyStr, GoVar "_ms_n" ])
          , rawGo "for _ms_st := 0; _ms_st < _ms_n; _ms_st += 24 { _ms_en := _ms_st + 24; if _ms_en > _ms_n { _ms_en = _ms_n }; for _ms_i := _ms_st + 1; _ms_i < _ms_en; _ms_i++ { _ms_v := _out[_ms_i]; _ms_j := _ms_i - 1; for _ms_j >= _ms_st && !_ms_le(_out[_ms_j], _ms_v) { _out[_ms_j+1] = _out[_ms_j]; _ms_j-- }; _out[_ms_j+1] = _ms_v } }"
          , rawGo "_ms_src, _ms_dst := _out, _ms_buf"
          , rawGo "for _ms_w := 24; _ms_w < _ms_n; _ms_w <<= 1 { for _ms_l := 0; _ms_l < _ms_n; _ms_l += _ms_w << 1 { _ms_m := _ms_l + _ms_w; if _ms_m >= _ms_n { copy(_ms_dst[_ms_l:_ms_n], _ms_src[_ms_l:_ms_n]); break }; _ms_r := _ms_m + _ms_w; if _ms_r > _ms_n { _ms_r = _ms_n }; if _ms_le(_ms_src[_ms_m-1], _ms_src[_ms_m]) { copy(_ms_dst[_ms_l:_ms_r], _ms_src[_ms_l:_ms_r]); continue }; _ms_i, _ms_j, _ms_k := _ms_l, _ms_m, _ms_l; for _ms_i < _ms_m && _ms_j < _ms_r { if _ms_le(_ms_src[_ms_i], _ms_src[_ms_j]) { _ms_dst[_ms_k] = _ms_src[_ms_i]; _ms_i++ } else { _ms_dst[_ms_k] = _ms_src[_ms_j]; _ms_j++ }; _ms_k++ }; if _ms_i < _ms_m { copy(_ms_dst[_ms_k:_ms_r], _ms_src[_ms_i:_ms_m]) } else if _ms_j < _ms_r { copy(_ms_dst[_ms_k:_ms_r], _ms_src[_ms_j:_ms_r]) } }; _ms_src, _ms_dst = _ms_dst, _ms_src }"
          , rawGo "if &_ms_src[0] != &_out[0] { copy(_out, _ms_src) }"
          ]
      ]
    fnBody =
      [ srcAssign
      , GoAssign "_out" (GoCall (GoVar "make") [ rawGo sliceTyStr, GoCall (GoVar "len") [ GoVar "_src" ] ])
      , GoCall (GoVar "copy") [ GoVar "_out", GoVar "_src" ]
      , GoIfElse (rawGo "len(_out) >= 2") mergeSortStmts []
      , returnOut "_out"
      ]
  pure
    { stmts: rArr.stmts
    , expr: GoCall (GoFuncBlock [ Tuple "_in" inParamTy ] fnBody retGoTy) [ inArgExpr ]
    , exprType: retGoTy
    , nextId: leCompiled.nextId
    }

emitGeneralSortByImpl :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitGeneralSortByImpl translate context@{ codegenStateRef, modNameStr } nextId args = do
  compArg <- Array.index args 0
  toIntArg <- Array.index args 1
  arrArg <- Array.index args 2
  conv <- staticOrderingConversion toIntArg
  let
    rComp = translate (childContext context Nothing) nextId compArg
    rArr = translate (childContext context Nothing) rComp.nextId arrArg
    compBox = boxGoExpr codegenStateRef modNameStr rComp.expr rComp.exprType
    Tuple isNative elemGoTy = case rArr.exprType of
      TypeNativeArray inner -> Tuple true inner
      _ -> Tuple false TypeValue
    retGoTy = if isNative then TypeNativeArray elemGoTy else TypeValue
    elemTyStr = goTypeToStr elemGoTy
    sliceTyStr = "[]" <> elemTyStr
    stableSort = GoSelector (GoVar "gopurs_runtime") "StableSortSlice"
    ltHash = hashString "Data_Data_Ordering_LT"
    eqHash = hashString "Data_Data_Ordering_EQ"
    returnOut outVar =
      if isNative then GoReturn (GoVar outVar)
      else GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoVar outVar ])
    schwarzianBranch tagName keyStructName sortFnName keyExtract =
      let
        fillLoop =
          if elemGoTy == TypeValue then
            [ GoForRange "_i, _v := range _src"
                [ rawGo ("_keys[_i] = gopurs_runtime." <> keyStructName <> "{K: gopurs_runtime.Apply(_ck.Project, _v)." <> keyExtract <> ", I: _i}") ]
            ]
          else
            [ GoIfElse (rawGo ("_projFn, _hasNative := gopurs_runtime.FunctionData[func(" <> elemTyStr <> ") gopurs_runtime.Value](_ck.Project); _hasNative"))
                [ GoForRange "_i, _v := range _src"
                    [ rawGo ("_keys[_i] = gopurs_runtime." <> keyStructName <> "{K: _projFn(_v)." <> keyExtract <> ", I: _i}") ]
                ]
                [ GoForRange "_i, _v := range _src"
                    [ GoAssign "_vBox" (boxGoExpr codegenStateRef modNameStr (GoVar "_v") elemGoTy)
                    , rawGo ("_keys[_i] = gopurs_runtime." <> keyStructName <> "{K: gopurs_runtime.Apply(_ck.Project, _vBox)." <> keyExtract <> ", I: _i}")
                    ]
                ]
            ]
      in
        GoIfElse (rawGo ("_ck, _ok := gopurs_runtime.FunctionData[gopurs_runtime." <> tagName <> "](_comp); _ok"))
          ( [ rawGo ("_keys := make([]gopurs_runtime." <> keyStructName <> ", len(_src))")
            ]
            <> fillLoop
            <> [ GoCall (GoSelector (GoVar "gopurs_runtime") sortFnName) [ GoVar "_keys" ]
               , GoForRange "_j, _kv := range _keys" [ rawGo "_out[_j] = _src[_kv.I]" ]
               , returnOut "_out"
               ]
          ) []
    schwarzianChecks =
      if conv.lt < 0 && conv.eq == 0 && conv.gt > 0 then
        [ schwarzianBranch "ComparingKeyInt" "SortKeyInt" "SortStableIntKeys" "IntVal"
        , schwarzianBranch "ComparingKeyString" "SortKeyString" "SortStableStringKeys" "StrVal()"
        , schwarzianBranch "ComparingKeyFloat" "SortKeyFloat" "SortStableFloatKeys" "FloatVal()"
        ]
      else []
    generalCmp =
      let
        bodyStmts =
          if elemGoTy == TypeValue then
            [ rawGo ("switch uint32(gopurs_runtime.Apply2(_comp, _a, _b).IntVal) { case " <> ltHash <> ": return " <> show conv.lt <> "; case " <> eqHash <> ": return " <> show conv.eq <> "; default: return " <> show conv.gt <> " }") ]
          else
            [ GoAssign "_aBox" (boxGoExpr codegenStateRef modNameStr (GoVar "_a") elemGoTy)
            , GoAssign "_bBox" (boxGoExpr codegenStateRef modNameStr (GoVar "_b") elemGoTy)
            , rawGo ("switch uint32(gopurs_runtime.Apply2(_comp, _aBox, _bBox).IntVal) { case " <> ltHash <> ": return " <> show conv.lt <> "; case " <> eqHash <> ": return " <> show conv.eq <> "; default: return " <> show conv.gt <> " }")
            ]
      in GoFuncBlock [ Tuple "_a" elemGoTy, Tuple "_b" elemGoTy ] bodyStmts (TypeInterface "int")
    srcAssign =
      if isNative then GoAssign "_src" (GoVar "_in")
      else GoAssign "_src" (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar "_in" ])
    inParamTy = if isNative then TypeNativeArray elemGoTy else TypeValue
    inArgExpr = if isNative then rArr.expr else boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
    nativeCmpCheck =
      if elemGoTy == TypeValue then []
      else
        [ GoIfElse (rawGo ("_nativeCmp, _hasNative := gopurs_runtime.FunctionData[func(" <> elemTyStr <> ", " <> elemTyStr <> ") gopurs_runtime.Value](_comp); _hasNative"))
            [ GoCall (GoVar "copy") [ GoVar "_out", GoVar "_src" ]
            , GoCall stableSort
                [ GoVar "_out"
                , GoFuncBlock [ Tuple "_a" elemGoTy, Tuple "_b" elemGoTy ]
                    [ rawGo ("switch uint32(_nativeCmp(_a, _b).IntVal) { case " <> ltHash <> ": return " <> show conv.lt <> "; case " <> eqHash <> ": return " <> show conv.eq <> "; default: return " <> show conv.gt <> " }") ]
                    (TypeInterface "int")
                ]
            , returnOut "_out"
            ] []
        ]
    fnBody =
      [ srcAssign
      , GoAssign "_out" (GoCall (GoVar "make") [ rawGo sliceTyStr, GoCall (GoVar "len") [ GoVar "_src" ] ])
      , GoIfElse (rawGo "len(_src) < 2")
          [ GoCall (GoVar "copy") [ GoVar "_out", GoVar "_src" ]
          , returnOut "_out"
          ] []
      ]
      <> schwarzianChecks
      <> nativeCmpCheck
      <> [ GoCall (GoVar "copy") [ GoVar "_out", GoVar "_src" ]
         , GoCall stableSort [ GoVar "_out", generalCmp ]
         , returnOut "_out"
         ]
  pure
    { stmts: rComp.stmts <> rArr.stmts
    , expr: GoCall (GoFuncBlock [ Tuple "_comp" TypeValue, Tuple "_in" inParamTy ] fnBody retGoTy) [ compBox, inArgExpr ]
    , exprType: retGoTy
    , nextId: rArr.nextId
    }

emitIntSortByImpl :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitIntSortByImpl translate context@{ metadata, codegenStateRef, modNameStr } nextId args = do
  let
    staticConversion = Array.index args 1 >>= staticOrderingConversion
    captured = CallArguments.capture { prefix: "arraySort_arg_", markUsed: true }
      (\index currentId expression -> case index of
        1 | isJust staticConversion -> { stmts: StmtEmpty, expr: rawGo "true", exprType: TypeBool, nextId: currentId }
        1 -> case Callback.nativeLambda translate context currentId 1 expression of
          Just native -> native
          Nothing -> translate (childContext context Nothing) currentId expression
        2 ->
          let result = translate (childContext context Nothing) currentId expression
          in case result.expr of
            GoUnboxIntArray boxedSource -> result { expr = boxedSource, exprType = TypeValue }
            _ -> result
        _ -> translate (childContext context Nothing) currentId expression)
      nextId args
    argument index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argumentType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    source = arraySource "arraySort_input" "arraySort_values" (argumentType 2)
    orderingType = ADT "Data.Ordering.Ordering" [ "Data", "Ordering", "Ordering" ] []
    converted name =
      let
        prepared = AdtExprs.prepareSaturated metadata modNameStr (Just (ModuleName "Data.Ordering")) name orderingType
        ordering = AdtExprs.saturated codegenStateRef prepared { exprs: [], exprTypes: [] }
      in case argumentType 1 of
        TypeFunc [ expected ] resultType -> coerceGoExpr codegenStateRef modNameStr
          (GoCall (argument 1) [ coerceGoExpr codegenStateRef modNameStr ordering.expr ordering.exprType expected ]) resultType TypeInt64
        _ -> coerceGoExpr codegenStateRef modNameStr
          (applyBoxed (boxGoExpr codegenStateRef modNameStr (argument 1) (argumentType 1))
            [ boxGoExpr codegenStateRef modNameStr ordering.expr ordering.exprType ]) TypeValue TypeInt64
    copyOutput = case source.elementType of
      TypeInt64 -> GoCall (GoVar "copy") [ GoVar "arraySort_output", rawGo source.target ]
      _ -> GoForRange ("index, value := range " <> source.target)
        [ GoMutate "arraySort_output[index]" (coerceGoExpr codegenStateRef modNameStr (GoVar "value") source.elementType TypeInt64) ]
    length = GoCall (GoVar "len") [ GoVar "arraySort_output" ]
    at index = GoIndex (GoVar "arraySort_output") index
    comparison a b = GoCall (GoVar "arraySort_compare") [ a, b ]
    dynamicSortBody ltExpr eqExpr gtExpr =
      let
        compare = GoFuncBlock [ Tuple "a" TypeInt64, Tuple "b" TypeInt64 ]
          [ GoIfElse (GoBinOp "<" (GoVar "a") (GoVar "b")) [ GoReturn ltExpr ] []
          , GoIfElse (GoBinOp "==" (GoVar "a") (GoVar "b")) [ GoReturn eqExpr ] []
          , GoReturn gtExpr
          ] TypeInt64
      in
        [ GoAssign "arraySort_compare" compare
        , GoAssign "arraySort_descending" (GoBinOp "<" (comparison (at (GoInt 1)) (at (GoInt 0))) (GoInt 0))
        , GoAssign "arraySort_monotone" (rawGo "true")
        , GoForRange "index := 2; index < len(arraySort_output); index++"
            [ GoAssign "order" (comparison (at (GoVar "index")) (at (GoBinOp "-" (GoVar "index") (GoInt 1))))
            , GoIfElse (GoBinOp "||"
                (GoBinOp "&&" (GoVar "arraySort_descending") (GoBinOp ">=" (GoVar "order") (GoInt 0)))
                (GoBinOp "&&" (GoPrefixOp "!" (GoVar "arraySort_descending")) (GoBinOp "<" (GoVar "order") (GoInt 0))))
                [ GoMutate "arraySort_monotone" (rawGo "false"), rawGo "break" ] []
            ]
        , GoIfElse (GoVar "arraySort_monotone")
            [ GoIfElse (GoVar "arraySort_descending") [ GoCall (slices "Reverse") [ GoVar "arraySort_output" ] ] []
            , GoReturn (GoVar "arraySort_output") ] []
        , GoCall (slices "SortStableFunc")
            [ GoVar "arraySort_output"
            , GoFuncLit [ Tuple "a" TypeInt64, Tuple "b" TypeInt64 ] []
                (GoCall (GoVar "int") [ comparison (GoVar "a") (GoVar "b") ]) (TypeInterface "int")
            ]
        ]
    directSortFrom srcName ascending =
      let
        descInitOp = if ascending then "<" else ">"
        descBreakOp = if ascending then ">=" else "<="
        ascBreakOp = if ascending then "<" else ">"
        sortCall = if ascending then
          GoCall (slices "Sort") [ GoVar "arraySort_output" ]
          else GoCall (slices "SortFunc")
            [ GoVar "arraySort_output"
            , GoFuncBlock [ Tuple "a" TypeInt64, Tuple "b" TypeInt64 ]
                [ GoIfElse (GoBinOp ">" (GoVar "a") (GoVar "b")) [ GoReturn (GoInt (-1)) ] []
                , GoIfElse (GoBinOp "<" (GoVar "a") (GoVar "b")) [ GoReturn (GoInt 1) ] []
                , GoReturn (GoInt 0)
                ] (TypeInterface "int")
            ]
      in
        [ GoAssign "arraySort_n" (GoCall (GoVar "len") [ rawGo srcName ])
        , GoAssign "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoVar "arraySort_n" ])
        , GoIfElse (GoBinOp "<" (GoVar "arraySort_n") (GoInt 2))
            [ GoCall (GoVar "copy") [ GoVar "arraySort_output", rawGo srcName ]
            , GoReturn (GoVar "arraySort_output")
            ] []
        , GoAssign "arraySort_prev" (GoIndex (rawGo srcName) (GoInt 1))
        , GoIfElse (GoBinOp descInitOp (GoVar "arraySort_prev") (GoIndex (rawGo srcName) (GoInt 0)))
            [ GoAssign "arraySort_monotone" (rawGo "true")
            , GoForRange ("_, arraySort_cur := range " <> srcName <> "[2:]")
                [ GoIfElse (GoBinOp descBreakOp (GoVar "arraySort_cur") (GoVar "arraySort_prev"))
                    [ GoMutate "arraySort_monotone" (rawGo "false"), rawGo "break" ] []
                , GoMutate "arraySort_prev" (GoVar "arraySort_cur")
                ]
            , GoIfElse (GoVar "arraySort_monotone")
                [ GoAssign "arraySort_last" (rawGo "arraySort_n - 1")
                , GoForRange ("arraySort_i, arraySort_v := range " <> srcName)
                    [ GoMutate "arraySort_output[arraySort_last-arraySort_i]" (GoVar "arraySort_v") ]
                , GoReturn (GoVar "arraySort_output")
                ] []
            ]
            [ GoAssign "arraySort_monotone" (rawGo "true")
            , GoForRange ("_, arraySort_cur := range " <> srcName <> "[2:]")
                [ GoIfElse (GoBinOp ascBreakOp (GoVar "arraySort_cur") (GoVar "arraySort_prev"))
                    [ GoMutate "arraySort_monotone" (rawGo "false"), rawGo "break" ] []
                , GoMutate "arraySort_prev" (GoVar "arraySort_cur")
                ]
            , GoIfElse (GoVar "arraySort_monotone")
                [ GoCall (GoVar "copy") [ GoVar "arraySort_output", rawGo srcName ]
                , GoReturn (GoVar "arraySort_output")
                ] []
            ]
        , GoCall (GoVar "copy") [ GoVar "arraySort_output", rawGo srcName ]
        , sortCall
        ]
    directSortBody ascending =
      let
        descInitOp = if ascending then "<" else ">"
        descBreakOp = if ascending then ">=" else "<="
        ascBreakOp = if ascending then "<" else ">"
        sortCall = if ascending then
          GoCall (slices "Sort") [ GoVar "arraySort_output" ]
          else GoCall (slices "SortFunc")
            [ GoVar "arraySort_output"
            , GoFuncBlock [ Tuple "a" TypeInt64, Tuple "b" TypeInt64 ]
                [ GoIfElse (GoBinOp ">" (GoVar "a") (GoVar "b")) [ GoReturn (GoInt (-1)) ] []
                , GoIfElse (GoBinOp "<" (GoVar "a") (GoVar "b")) [ GoReturn (GoInt 1) ] []
                , GoReturn (GoInt 0)
                ] (TypeInterface "int")
            ]
      in
        [ GoAssign "arraySort_prev" (at (GoInt 1))
        , GoIfElse (GoBinOp descInitOp (GoVar "arraySort_prev") (at (GoInt 0)))
            [ GoAssign "arraySort_monotone" (rawGo "true")
            , GoForRange "_, arraySort_cur := range arraySort_output[2:]"
                [ GoIfElse (GoBinOp descBreakOp (GoVar "arraySort_cur") (GoVar "arraySort_prev"))
                    [ GoMutate "arraySort_monotone" (rawGo "false"), rawGo "break" ] []
                , GoMutate "arraySort_prev" (GoVar "arraySort_cur")
                ]
            , GoIfElse (GoVar "arraySort_monotone")
                [ GoCall (slices "Reverse") [ GoVar "arraySort_output" ]
                , GoReturn (GoVar "arraySort_output")
                ] []
            ]
            [ GoAssign "arraySort_monotone" (rawGo "true")
            , GoForRange "_, arraySort_cur := range arraySort_output[2:]"
                [ GoIfElse (GoBinOp ascBreakOp (GoVar "arraySort_cur") (GoVar "arraySort_prev"))
                    [ GoMutate "arraySort_monotone" (rawGo "false"), rawGo "break" ] []
                , GoMutate "arraySort_prev" (GoVar "arraySort_cur")
                ]
            , GoIfElse (GoVar "arraySort_monotone")
                [ GoReturn (GoVar "arraySort_output") ] []
            ]
        , sortCall
        ]
    sortBody = case staticConversion of
      Just { lt, eq, gt }
        | lt < 0 && eq == 0 && gt > 0 -> directSortBody true
        | lt > 0 && eq == 0 && gt < 0 -> directSortBody false
        | otherwise -> dynamicSortBody (GoCall (GoVar "int64") [ GoInt lt ]) (GoCall (GoVar "int64") [ GoInt eq ]) (GoCall (GoVar "int64") [ GoInt gt ])
      Nothing -> dynamicSortBody (converted "LT") (converted "EQ") (converted "GT")
    directOrder = case staticConversion of
      Just { lt, eq, gt }
        | lt < 0 && eq == 0 && gt > 0 -> Just true
        | lt > 0 && eq == 0 && gt < 0 -> Just false
      _ -> Nothing
    body = case argumentType 2, directOrder of
      TypeNativeArray TypeInt64, Just ascending ->
        [ GoAssign "arraySort_input" (argument 2), source.assignment ] <> directSortFrom source.target ascending
      TypeNativeArray _, _ ->
        [ GoAssign "arraySort_input" (argument 2), source.assignment
        , GoAssign "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ rawGo source.target ] ])
        , copyOutput
        , GoIfElse (GoBinOp "<" length (GoInt 2)) [ GoReturn (GoVar "arraySort_output") ] []
        ] <> sortBody
      _, Just ascending ->
        [ GoAssign "arraySort_input" (argument 2)
        , GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeByteArray")
            ([ GoAssign "arraySort_bytes" (rawGo "gopurs_runtime.ByteSlice(arraySort_input)")
             , GoAssign "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_bytes" ] ])
             , GoForRange "index, value := range arraySort_bytes"
                 [ GoMutate "arraySort_output[index]" (GoCall (GoVar "int64") [ GoVar "value" ]) ]
             , GoIfElse (GoBinOp "<" length (GoInt 2)) [ GoReturn (GoVar "arraySort_output") ] []
             ] <> directSortBody ascending <> [ GoReturn (GoVar "arraySort_output") ])
            []
        , GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeInt32Array")
            ([ GoAssign "arraySort_ints32" (rawGo "gopurs_runtime.Int32Slice(arraySort_input)")
             , GoAssign "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_ints32" ] ])
             , GoForRange "index, value := range arraySort_ints32"
                 [ GoMutate "arraySort_output[index]" (GoCall (GoVar "int64") [ GoVar "value" ]) ]
             , GoIfElse (GoBinOp "<" length (GoInt 2)) [ GoReturn (GoVar "arraySort_output") ] []
             ] <> directSortBody ascending <> [ GoReturn (GoVar "arraySort_output") ])
            []
        , GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeIntArray")
            ([ GoAssign "arraySort_ints" (rawGo "gopurs_runtime.Int64Slice(arraySort_input)") ]
              <> directSortFrom "arraySort_ints" ascending
              <> [ GoReturn (GoVar "arraySort_output") ])
            []
        , GoAssign "arraySort_values" (rawGo "gopurs_runtime.ValueSlice(arraySort_input)")
        , GoAssign "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_values" ] ])
        , GoForRange "index, value := range arraySort_values"
            [ GoMutate "arraySort_output[index]" (GoSelector (GoVar "value") "IntVal") ]
        , GoIfElse (GoBinOp "<" length (GoInt 2)) [ GoReturn (GoVar "arraySort_output") ] []
        ] <> directSortBody ascending
      _, Nothing ->
        [ GoAssign "arraySort_input" (argument 2)
        , rawGo "var arraySort_output []int64"
        , GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeByteArray")
            [ GoAssign "arraySort_bytes" (rawGo "gopurs_runtime.ByteSlice(arraySort_input)")
            , GoMutate "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_bytes" ] ])
            , GoForRange "index, value := range arraySort_bytes"
                [ GoMutate "arraySort_output[index]" (GoCall (GoVar "int64") [ GoVar "value" ]) ]
            ]
            [ GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeInt32Array")
                [ GoAssign "arraySort_ints32" (rawGo "gopurs_runtime.Int32Slice(arraySort_input)")
                , GoMutate "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_ints32" ] ])
                , GoForRange "index, value := range arraySort_ints32"
                    [ GoMutate "arraySort_output[index]" (GoCall (GoVar "int64") [ GoVar "value" ]) ]
                ]
                [ GoIfElse (rawGo "arraySort_input.Type == gopurs_runtime.TypeIntArray")
                    [ GoAssign "arraySort_ints" (rawGo "gopurs_runtime.Int64Slice(arraySort_input)")
                    , GoMutate "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_ints" ] ])
                    , GoCall (GoVar "copy") [ GoVar "arraySort_output", GoVar "arraySort_ints" ]
                    ]
                    [ GoAssign "arraySort_values" (rawGo "gopurs_runtime.ValueSlice(arraySort_input)")
                    , GoMutate "arraySort_output" (GoCall (GoVar "make") [ rawGo "[]int64", GoCall (GoVar "len") [ GoVar "arraySort_values" ] ])
                    , GoForRange "index, value := range arraySort_values"
                        [ GoMutate "arraySort_output[index]" (GoSelector (GoVar "value") "IntVal") ]
                    ]
                ]
            ]
        , GoIfElse (GoBinOp "<" length (GoInt 2)) [ GoReturn (GoVar "arraySort_output") ] []
        ] <> sortBody
  pure { stmts: captured.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar "arraySort_output") (TypeNativeArray TypeInt64)) []
    , exprType: TypeNativeArray TypeInt64, nextId: captured.nextId }
  where
  slices name = GoRaw { text: "slices." <> name, imports: [ "slices" ] }

staticOrderingConversion :: TcoExpr -> Maybe { lt :: Int, eq :: Int, gt :: Int }
staticOrderingConversion expression = case unwrapTcoExpr expression of
  Abs params body | NEA.length params == 1 ->
    let Tuple _ paramLevel = NEA.head params
    in case unwrapTcoExpr body of
      Branch pairs otherwise -> do
        collected <- foldM (collectBranch paramLevel) { lt: Nothing, eq: Nothing, gt: Nothing } (NEA.toArray pairs)
        let fallback = case unwrapTcoExpr otherwise of
              Lit (LitInt n) -> Just n
              _ -> Nothing
            lt = case collected.lt of
              Just v -> Just v
              Nothing -> fallback
            eq = case collected.eq of
              Just v -> Just v
              Nothing -> fallback
            gt = case collected.gt of
              Just v -> Just v
              Nothing -> fallback
        { lt: _, eq: _, gt: _ } <$> lt <*> eq <*> gt
      _ -> Nothing
  _ -> Nothing
  where
  collectBranch paramLevel acc (Pair cond result) = do
    tag <- case unwrapTcoExpr cond of
      PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName "Data.Ordering")) (Ident name))) arg) ->
        case unwrapTcoExpr arg of
          Local _ level | level == paramLevel -> Just name
          _ -> Nothing
      _ -> Nothing
    value <- case unwrapTcoExpr result of
      Lit (LitInt n) -> Just n
      _ -> Nothing
    case tag of
      "LT" -> Just (acc { lt = case acc.lt of
        Just _ -> acc.lt
        Nothing -> Just value })
      "EQ" -> Just (acc { eq = case acc.eq of
        Just _ -> acc.eq
        Nothing -> Just value })
      "GT" -> Just (acc { gt = case acc.gt of
        Just _ -> acc.gt
        Nothing -> Just value })
      _ -> Nothing

isOrderingCtor :: String -> TcoExpr -> Boolean
isOrderingCtor name expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Ordering")) (Ident n)) _ _ _ [] -> n == name
  Var (Qualified (Just (ModuleName "Data.Ordering")) (Ident n)) -> n == name
  _ -> false

-- Canonical primitive Ord implementation partially applied to (LT, EQ, GT) in
-- ascending order (e.g. `Data.Ord.ordIntImpl LT EQ GT` after inlining `ordInt.compare`).
isCanonicalOrdImpl :: String -> TcoExpr -> Boolean
isCanonicalOrdImpl implName expression =
  let Tuple fn spine = collectGoSpine expression
  in named "Data.Ord" implName fn && case getGoSpineArgs spine of
    [ lt, eq, gt ] -> isOrderingCtor "LT" lt && isOrderingCtor "EQ" eq && isOrderingCtor "GT" gt
    _ -> false

intComparator :: TcoExpr -> Boolean
intComparator expression = case unwrapTcoExpr expression of
  Accessor dictionary (GetProp "compare") -> named "Data.Ord" "ordInt" dictionary
  _ ->
    let Tuple fn spine = collectGoSpine expression
    in (named "Data.Ord" "compare" fn && case getGoSpineArgs spine of
          [ dictionary ] -> named "Data.Ord" "ordInt" dictionary
          _ -> false)
      || isCanonicalOrdImpl "ordIntImpl" expression

named :: String -> String -> TcoExpr -> Boolean
named moduleName name expression = case qualifiedTarget expression of
  Just target -> target.mbMod == Just (ModuleName moduleName) && target.name == name
  Nothing -> false

module Gopurs.Intrinsics.FoldableOps.BasicFolds
  ( emitAlaFBoolFold
  , emitDirectFoldlWithIndex
  , emitFoldMapString
  , emitFoldableFind
  , emitInlineFoldlWithIndex
  , emitIntFnChainFold
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Literal(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Pair(..))
import Gopurs.Intrinsics.FoldableOps.Common (isPureScalarGoType, named, namedPrefix)

-- | Lower `Data.Newtype.alaF` (and PBO monomorphized `alaF__*`) applied to a
-- | newtype identity constructor and a Boolean Disj/Conj `foldrArray`/`foldlArray`
-- | fold (`\f -> foldrArray (\x acc -> f x || acc) false` or `&&`/`true`),
-- | directly into a zero-allocation short-circuiting native loop.
-- | Optimizes `Data.Foldable.elem`, `notElem`, `any`, `all` across all element
-- | types (including custom `newtype` `Eq` instances, since it runs the exact
-- | predicate `predArg`).
emitAlaFBoolFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitAlaFBoolFold translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Data.Newtype" "alaF" fn)
  { idFn, foldFn, predArg, xsArg } <- case args of
    [ idFn, foldFn, predArg, xsArg ] -> Just { idFn, foldFn, predArg, xsArg }
    [ _, _, _, _, idFn, foldFn, predArg, xsArg ] -> Just { idFn, foldFn, predArg, xsArg }
    _ -> Nothing
  guard (isIdentityAbs idFn)
  isAll <- matchBoolArrayFoldFn foldFn
  let
    resXs = translate (childContext context Nothing) nextId xsArg
    elemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType predArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 0)
        Nothing -> Any
    elemGoTy = goTypeOf metadata modNameStr elemExprTy
    suffix = show resXs.nextId
    inName = "alaFBool_in_" <> suffix
    srcName = "alaFBool_src_" <> suffix
    vName = "alaFBool_v_" <> suffix
    src = case resXs.exprType, elemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcName (GoVar inName), elemGo: inner }
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoVar inName ]), elemGo: TypeString }
      TypeValue, TypeInt64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ GoVar inName ]), elemGo: TypeInt64 }
      TypeValue, TypeFloat64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ GoVar inName ]), elemGo: TypeFloat64 }
      _, _ ->
        let s = arraySource inName srcName resXs.exprType
        in { assign: s.assignment, elemGo: s.elementType }
    shortRet = if isAll then rawGo "false" else rawGo "true"
    defaultRet = if isAll then rawGo "true" else rawGo "false"
    mkCheck condExpr =
      GoIfElse (if isAll then GoPrefixOp "!" condExpr else condExpr) [ GoReturn shortRet ] []
  case unwrapTcoExpr predArg of
    Abs params body | NEA.length params == 1 ->
      let
        Tuple pIdent pLvl = NEA.head params
        elemVar = "alaFBool_e_" <> suffix
        targetTy = if elemGoTy == TypeValue then src.elemGo else elemGoTy
        bindElem =
          if src.elemGo == targetTy then
            [ GoAssign elemVar (GoVar vName), GoMutate "_" (GoVar elemVar) ]
          else
            [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) src.elemGo targetTy), GoMutate "_" (GoVar elemVar) ]
        bound' = Map.insert (localId pIdent pLvl) { name: elemVar, goType: targetTy } context.bound
        rBody = translate (childContext (context { bound = bound' }) (Just Boolean)) (resXs.nextId + 1) body
        condBool = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
        loopStmts =
          [ GoAssign inName resXs.expr
          , src.assign
          , GoForRange ("_, " <> vName <> " := range " <> srcName) (bindElem <> flattenStmts rBody.stmts <> [ mkCheck condBool ])
          , GoReturn defaultRet
          ]
      in
        pure
          { stmts: resXs.stmts
          , expr: GoCall (GoFuncBlock [] loopStmts TypeBool) []
          , exprType: TypeBool
          , nextId: rBody.nextId
          }
    _ ->
      let
        rPred = translate (childContext context Nothing) (resXs.nextId + 1) predArg
        predName = "alaFBool_p_" <> suffix
        Tuple predInit condExpr = case rPred.exprType of
          TypeFunc [ inTy ] retTy ->
            let
              argGo = coerceGoExpr codegenStateRef modNameStr (GoVar vName) src.elemGo inTy
              callE = GoCall (GoVar predName) [ argGo ]
            in Tuple [ GoAssign predName rPred.expr, GoMutate "_" (GoVar predName) ] (coerceGoExpr codegenStateRef modNameStr callE retTy TypeBool)
          _ ->
            let
              boxedFn = boxGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType
              argBox = boxGoExpr codegenStateRef modNameStr (GoVar vName) src.elemGo
              callE = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar predName, argBox ]
            in Tuple [ GoAssign predName boxedFn, GoMutate "_" (GoVar predName) ] (GoBinOp "!=" (GoSelector callE "IntVal") (GoInt 0))
        loopStmts =
          predInit <>
          [ GoAssign inName resXs.expr
          , src.assign
          , GoForRange ("_, " <> vName <> " := range " <> srcName) [ mkCheck condExpr ]
          , GoReturn defaultRet
          ]
      in
        pure
          { stmts: rPred.stmts <> resXs.stmts
          , expr: GoCall (GoFuncBlock [] loopStmts TypeBool) []
          , exprType: TypeBool
          , nextId: rPred.nextId
          }
  where
  isIdentityAbs expr = case unwrapTcoExpr expr of
    Abs params body | NEA.length params == 1 ->
      let Tuple _ lvl = NEA.head params
      in case unwrapTcoExpr body of
        Local _ lvl2 -> lvl == lvl2
        _ -> false
    _ -> false

  isFoldArrayFn name expr = case qualifiedTarget expr of
    Just target -> target.name == name && (target.mbMod == Just (ModuleName "Data.Foldable") || (target.mbMod == Nothing && modNameStr == "Data_Foldable"))
    Nothing -> false

  matchBoolArrayFoldFn expr = case unwrapTcoExpr expr of
    Abs params body | NEA.length params == 1 ->
      let
        Tuple _ fLvl = NEA.head params
        Tuple headFn spine = collectGoSpine body
        fArgs = getGoSpineArgs spine
      in case fArgs of
        [ stepFn, seedExpr ]
          | isFoldArrayFn "foldrArray" headFn ->
              matchStepFn true fLvl stepFn seedExpr
          | isFoldArrayFn "foldlArray" headFn ->
              matchStepFn false fLvl stepFn seedExpr
        _ -> Nothing
    _ -> Nothing

  matchStepFn isRight fLvl stepFn seedExpr = do
    seedBool <- case unwrapTcoExpr seedExpr of
      Lit (LitBoolean b) -> Just b
      _ -> Nothing
    { args: stepParams, body: stepBody } <- case unwrapTcoExpr stepFn of
      Abs ps b -> Just (collectCurriedAbs ps b)
      _ -> Nothing
    Tuple xLvl accLvl <- case NEA.toArray stepParams of
      [ Tuple _ l0, Tuple _ l1 ] -> Just (if isRight then Tuple l0 l1 else Tuple l1 l0)
      _ -> Nothing
    let
      isCallFX e =
        let Tuple h sp = collectGoSpine e
        in case unwrapTcoExpr h, getGoSpineArgs sp of
          Local _ fl, [ a ] | fl == fLvl -> case unwrapTcoExpr a of
            Local _ xl -> xl == xLvl
            _ -> false
          _, _ -> false
      isAcc e = case unwrapTcoExpr e of
        Local _ al -> al == accLvl
        _ -> false
      isBoolLit b e = case unwrapTcoExpr e of
        Lit (LitBoolean v) -> v == b
        _ -> false
    case unwrapTcoExpr stepBody of
      PrimOp (Op2 OpBooleanOr l r) | not seedBool && ((isCallFX l && isAcc r) || (isAcc l && isCallFX r)) -> Just false
      PrimOp (Op2 OpBooleanAnd l r) | seedBool && ((isCallFX l && isAcc r) || (isAcc l && isCallFX r)) -> Just true
      Branch brs def -> case NEA.toArray brs of
        [ Pair c t ]
          | not seedBool && isCallFX c && isBoolLit true t && isAcc def -> Just false
          | not seedBool && isAcc c && isBoolLit true t && isCallFX def -> Just false
          | seedBool && isCallFX c && isAcc t && isBoolLit false def -> Just true
          | seedBool && isAcc c && isCallFX t && isBoolLit false def -> Just true
        _ -> Nothing
      _ -> Nothing

emitFoldableFind :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldableFind translate context@{ metadata, codegenStateRef, modNameStr } nextId expression fn args = do
  Tuple predArg xsArg <- case args of
    [ dict, p, xs ]
      | namedPrefix "Data.Foldable" "find" fn && named "Data.Foldable" "foldableArray" dict ->
        Just (Tuple p xs)
    [ p, xs ]
      | namedPrefix "Data.Array" "find" fn -> Just (Tuple p xs)
    [ p, xs ]
      | namedPrefix "Data.Foldable" "find" fn && isArrayType (getExprType xs) ->
        Just (Tuple p xs)
    _ -> Nothing
  Tuple paramKey predBody <- case unwrapTcoExpr predArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let
    elemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case getExprType expression of
        ADT _ [ "Data", "Maybe", "Maybe" ] [ t ] -> t
        _ -> Any
    elemGoTy = goTypeOf metadata modNameStr elemExprTy
    resXs = translate (childContext context Nothing) nextId xsArg
    suffix = show resXs.nextId
    inName = "findArr_in_" <> suffix
    valName = "findArr_v_" <> suffix
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    makeLoopBody sliceExpr iterElemGoTy nextNid =
      let
        varName = if iterElemGoTy == elemGoTy then valName else "findArr_elem_" <> suffix
        convertStmt = if iterElemGoTy == elemGoTy then []
          else [ GoAssign varName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) iterElemGoTy elemGoTy) ]
        bound' = Map.insert paramKey { name: varName, goType: elemGoTy } context.bound
        condRes = translate (childContext (context { bound = bound' }) (Just Boolean)) nextNid predBody
        condBool = coerceGoExpr codegenStateRef modNameStr condRes.expr condRes.exprType TypeBool
        foundVal = boxGoExpr codegenStateRef modNameStr (GoVar varName) elemGoTy
      in
        { stmt: GoForRange ("_, " <> valName <> " := range " <> sliceExpr)
            (convertStmt <> flattenStmts condRes.stmts <>
              [ GoIfElse condBool
                  [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ foundVal, rawGo "true" ]) ] []
              ])
        , nextId: condRes.nextId
        }
    nothingExpr = GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ rawGo "gopurs_runtime.Value{}", rawGo "false" ]
    mkResult bodyStmts finalNextId =
      { stmts: resXs.stmts
      , expr: GoCall (GoFuncBlock [] bodyStmts maybeStructTy) []
      , exprType: maybeStructTy
      , nextId: finalNextId
      }
  pure case resXs.exprType, elemGoTy of
    TypeNativeArray inner, _ ->
      case makeLoopBody inName inner (resXs.nextId + 1) of
        { stmt, nextId: finalNextId } ->
          mkResult [ GoAssign inName resXs.expr, stmt, GoReturn nothingExpr ] finalNextId
    TypeValue, TypeInt64 ->
      -- Fast path for TypeByteArray, TypeInt32Array, and TypeIntArray (zero copy, zero alloc).
      let
        s8 = "findArr_s8_" <> suffix
        s32 = "findArr_s32_" <> suffix
        s64 = "findArr_s64_" <> suffix
        sVal = "findArr_sv_" <> suffix
      in
        case makeLoopBody s64 TypeInt64 (resXs.nextId + 1) of
          { stmt: stmt64, nextId: nid64 } ->
            case makeLoopBody sVal TypeValue nid64 of
              { stmt: stmtVal, nextId: nidVal } ->
                let
                  varName = "findArr_e32_" <> suffix
                  bound32 = Map.insert paramKey { name: varName, goType: TypeInt64 } context.bound
                  cond32 = translate (childContext (context { bound = bound32 }) (Just Boolean)) nidVal predBody
                  cond32Bool = coerceGoExpr codegenStateRef modNameStr cond32.expr cond32.exprType TypeBool
                  cond8 = translate (childContext (context { bound = bound32 }) (Just Boolean)) cond32.nextId predBody
                  cond8Bool = coerceGoExpr codegenStateRef modNameStr cond8.expr cond8.exprType TypeBool
                  stmt8 = GoForRange ("_, " <> valName <> " := range " <> s8)
                    ([ GoAssign varName (GoCall (GoVar "int64") [ GoVar valName ]) ] <> flattenStmts cond8.stmts <>
                      [ GoIfElse cond8Bool
                          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar varName ], rawGo "true" ]) ] []
                      ])
                  stmt32 = GoForRange ("_, " <> valName <> " := range " <> s32)
                    ([ GoAssign varName (GoCall (GoVar "int64") [ GoVar valName ]) ] <> flattenStmts cond32.stmts <>
                      [ GoIfElse cond32Bool
                          [ GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar varName ], rawGo "true" ]) ] []
                      ])
                in
                  mkResult
                    [ GoAssign inName resXs.expr
                    , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeByteArray"))
                        [ GoAssign s8 (rawGo ("gopurs_runtime.ByteSlice(" <> inName <> ")"))
                        , stmt8
                        , GoReturn nothingExpr
                        ] []
                    , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeInt32Array"))
                        [ GoAssign s32 (rawGo ("gopurs_runtime.Int32Slice(" <> inName <> ")"))
                        , stmt32
                        , GoReturn nothingExpr
                        ] []
                    , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeIntArray"))
                        [ GoAssign s64 (rawGo ("gopurs_runtime.Int64Slice(" <> inName <> ")"))
                        , stmt64
                        , GoReturn nothingExpr
                        ] []
                    , GoAssign sVal (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar inName ])
                    , stmtVal
                    , GoReturn nothingExpr
                    ]
                    cond8.nextId
    _, _ ->
      let s = arraySource inName ("findArr_src_" <> suffix) resXs.exprType
      in
        case makeLoopBody s.target s.elementType (resXs.nextId + 1) of
          { stmt, nextId: finalNextId } ->
            mkResult [ GoAssign inName resXs.expr, s.assignment, stmt, GoReturn nothingExpr ] finalNextId
  where
  isArrayType (Array _) = true
  isArrayType _ = false
emitFoldMapString :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFoldMapString translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  let
    isFoldMapName = namedPrefix "Data.Foldable" "foldMap" fn
      || namedPrefix "Data.Foldable" "foldMapDefaultR" fn
      || namedPrefix "Data.Foldable" "foldMapDefaultL" fn
  guard isFoldMapName
  Tuple cbArg xsArg <- case args of
    [ foldDict, monDict, cb, xs ]
      | named "Data.Foldable" "foldableArray" foldDict && named "Data.Monoid" "monoidString" monDict ->
        Just (Tuple cb xs)
    [ monDict, cb, xs ]
      | named "Data.Monoid" "monoidString" monDict ->
        Just (Tuple cb xs)
    _ -> Nothing
  Tuple paramKey cbBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let
    elemExprTy = case getExprType xsArg of
      Array t -> t
      _ -> case extractFuncType cbArg of
        Just sig -> fromMaybe Any (Array.index sig.fArgs 0)
        Nothing -> Any
    elemGoTy = goTypeOf metadata modNameStr elemExprTy
    resXs = translate (childContext context Nothing) nextId xsArg
    suffix = show resXs.nextId
    srcName = "foldMapStr_src_" <> suffix
    valName = "foldMapStr_v_" <> suffix
    sbName = "foldMapStr_sb_" <> suffix
    bufName = "foldMapStr_buf_" <> suffix
    src = case resXs.exprType, elemGoTy of
      TypeNativeArray inner, _ -> { assign: GoAssign srcName resXs.expr, elemGo: inner }
      TypeValue, TypeInt64 -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ resXs.expr ]), elemGo: TypeInt64 }
      TypeValue, TypeString -> { assign: GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resXs.expr ]), elemGo: TypeString }
      _, _ ->
        let s = arraySource ("foldMapStr_in_" <> suffix) srcName resXs.exprType
        in { assign: GoBlock [ GoAssign ("foldMapStr_in_" <> suffix) resXs.expr, s.assignment ], elemGo: s.elementType }
    bodyBound = Map.insert paramKey { name: valName, goType: src.elemGo } context.bound
    bodyCtx = childContext (context { bound = bodyBound }) (Just String)
    emitAppendPieces expr nid = case unwrapTcoExpr expr of
      PrimOp (Op2 OpStringAppend l r) ->
        let a = emitAppendPieces l nid
            b = emitAppendPieces r a.nextId
        in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
      App _ _ ->
        let Tuple f sp = collectGoSpine expr
            as = getGoSpineArgs sp
        in case as of
          [ l, r ] | named "Data.Semigroup" "concatString" f ->
            let a = emitAppendPieces l nid
                b = emitAppendPieces r a.nextId
            in { stmts: a.stmts <> b.stmts, usesBuf: a.usesBuf || b.usesBuf, nextId: b.nextId }
          [ nArg ] | named "Data.Show" "showIntImpl" f ->
            let rn = translate (childContext bodyCtx (Just Int)) nid nArg
                nv = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
                writeCall = GoCall (GoSelector (GoVar sbName) "Write")
                  [ GoCall (GoRaw { text: "strconv.AppendInt", imports: [ "strconv" ] })
                      [ rawGo (bufName <> "[:0]"), nv, GoInt 10 ]
                  ]
            in { stmts: flattenStmts rn.stmts <> [ writeCall ], usesBuf: true, nextId: rn.nextId }
          _ -> fallbackPiece expr nid
      _ -> fallbackPiece expr nid
    fallbackPiece expr nid =
      let re = translate bodyCtx nid expr
          sv = coerceGoExpr codegenStateRef modNameStr re.expr re.exprType TypeString
      in { stmts: flattenStmts re.stmts <> [ GoCall (GoSelector (GoVar sbName) "WriteString") [ sv ] ]
         , usesBuf: false
         , nextId: re.nextId
         }
    pieces = emitAppendPieces cbBody (resXs.nextId + 1)
    bufDecl = if pieces.usesBuf then [ rawGo ("var " <> bufName <> " [24]byte") ] else []
    body =
      [ src.assign
      , GoRaw { text: "var " <> sbName <> " strings.Builder", imports: [ "strings" ] }
      , GoCall (GoSelector (GoVar sbName) "Grow") [ GoBinOp "*" (GoCall (GoVar "len") [ GoVar srcName ]) (GoInt 4) ]
      ] <> bufDecl <>
      [ GoForRange ("_, " <> valName <> " := range " <> srcName) pieces.stmts
      ]
  pure
    { stmts: resXs.stmts
    , expr: GoCall (GoFuncLit [] body (GoCall (GoSelector (GoVar sbName) "String") []) TypeString) []
    , exprType: TypeString
    , nextId: pieces.nextId
    }
emitDirectFoldlWithIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDirectFoldlWithIndex translate context@{ metadata, modNameStr, moduleFunctions, codegenStateRef } nextId fn args = do
  guard (named "Data.FoldableWithIndex" "foldlWithIndexImpl" fn && Array.length args == 3 && Array.null context.recVars)
  cbArg <- Array.index args 0
  seedArg <- Array.index args 1
  arrArg <- Array.index args 2
  { mbMod, name } <- curriedTarget context.bound cbArg
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  info <- if isLocal then Map.lookup name moduleFunctions
    else do
      mn <- mbMod
      Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
  guard (info.arity == 3)
  Tuple accTy elemTy <- case info.fArgs of
    [ TypeInt64, a, e ] | info.fRet == a && isPureScalarGoType a && isPureScalarGoType e -> Just (Tuple a e)
    _ -> Nothing
  let
    resSeed = translate (childContext context Nothing) nextId seedArg
    resArr = translate ((childContext context Nothing) { mbExpectedGoType = Just (TypeNativeArray elemTy) }) resSeed.nextId arrArg
    suffix = show resArr.nextId
    accName = "directFoldI_acc_" <> suffix
    srcName = "directFoldI_src_" <> suffix
    idxName = "directFoldI_i_" <> suffix
    valName = "directFoldI_v_" <> suffix
    seedExpr = coerceGoExpr codegenStateRef modNameStr resSeed.expr resSeed.exprType accTy
    callCb elemExpr =
      GoMutate accName (GoCall (GoRef info.reference) [ GoCall (GoVar "int64") [ GoVar idxName ], GoVar accName, elemExpr ])
    loopFor target elemExpr =
      GoForRange (idxName <> ", " <> valName <> " := range " <> target) [ callCb elemExpr ]
    loopStmts = case resArr.exprType of
      TypeNativeArray inner ->
        [ GoAssign srcName resArr.expr
        , loopFor srcName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) inner elemTy)
        ]
      _ -> case elemTy of
        TypeString ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ resArr.expr ])
          , loopFor srcName (GoVar valName)
          ]
        TypeFloat64 ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ resArr.expr ])
          , loopFor srcName (GoVar valName)
          ]
        TypeInt64 ->
          let inName = "directFoldI_in_" <> suffix
          in
            [ GoAssign inName resArr.expr
            , GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeByteArray"))
                [ GoAssign (srcName <> "_u8") (rawGo ("gopurs_runtime.ByteSlice(" <> inName <> ")"))
                , loopFor (srcName <> "_u8") (GoCall (GoVar "int64") [ GoVar valName ])
                ]
                [ GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeInt32Array"))
                    [ GoAssign (srcName <> "_i32") (rawGo ("gopurs_runtime.Int32Slice(" <> inName <> ")"))
                    , loopFor (srcName <> "_i32") (GoCall (GoVar "int64") [ GoVar valName ])
                    ]
                    [ GoIfElse (rawGo (inName <> ".Type == gopurs_runtime.TypeIntArray"))
                        [ GoAssign (srcName <> "_i64") (rawGo ("gopurs_runtime.Int64Slice(" <> inName <> ")"))
                        , loopFor (srcName <> "_i64") (GoVar valName)
                        ]
                        [ GoAssign (srcName <> "_v") (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar inName ])
                        , loopFor (srcName <> "_v") (GoSelector (GoVar valName) "IntVal")
                        ]
                    ]
                ]
            ]
        _ ->
          [ GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ resArr.expr ])
          , loopFor srcName (coerceGoExpr codegenStateRef modNameStr (GoVar valName) TypeValue elemTy)
          ]
    body = [ GoAssign accName seedExpr ] <> loopStmts
  pure
    { stmts: resSeed.stmts <> resArr.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar accName) accTy) []
    , exprType: accTy
    , nextId: resArr.nextId + 1
    }
emitInlineFoldlWithIndex :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldlWithIndex translate context@{ metadata, modNameStr, codegenStateRef } nextId expression fn args = do
  guard (named "Data.FoldableWithIndex" "foldlWithIndexImpl" fn && Array.length args == 3 && Array.null context.recVars)
  cbArg <- Array.index args 0
  seedArg <- Array.index args 1
  arrArg <- Array.index args 2
  { args: params, body: cbBody } <- case unwrapTcoExpr cbArg of
    Abs p b -> Just (collectCurriedAbs p b)
    _ -> Nothing
  Tuple iParam (Tuple accParam elemParam) <- case NEA.toArray params of
    [ p0, p1, p2 ] -> Just (Tuple p0 (Tuple p1 p2))
    _ -> Nothing
  let
    resSeed = translate (childContext context Nothing) nextId seedArg
    resArr = translate (childContext context Nothing) resSeed.nextId arrArg
    -- Only specialize when we have a native typed array or a scalar accumulator
    -- where avoiding Apply3/boxing pays off cleanly.
    accExprTy = getExprType expression
    accGoFromExpr = goTypeOf metadata modNameStr accExprTy
    accGoTy = case accGoFromExpr of
      TypeValue -> resSeed.exprType
      t -> t
    isInteresting = case resArr.exprType of
      TypeNativeArray _ -> true
      _ -> accGoTy == TypeInt64 || accGoTy == TypeFloat64 || accGoTy == TypeString || accGoTy == TypeBool
  guard isInteresting
  let
    suffix = show resArr.nextId
    accName = "inlineFoldI_acc_" <> suffix
    snapName = "inlineFoldI_cur_" <> suffix
    srcName = "inlineFoldI_src_" <> suffix
    idxRawName = "inlineFoldI_iraw_" <> suffix
    idxName = "inlineFoldI_i_" <> suffix
    valName = "inlineFoldI_v_" <> suffix
    Tuple mbI iLvl = iParam
    Tuple mbAcc accLvl = accParam
    Tuple mbElem elemLvl = elemParam
    seedExpr = coerceGoExpr codegenStateRef modNameStr resSeed.expr resSeed.exprType accGoTy
    Tuple srcAssign elemGoTy = case resArr.exprType of
      TypeNativeArray inner -> Tuple (GoAssign srcName resArr.expr) inner
      _ -> case getExprType arrArg of
        Array Int -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeInt64
        Array String -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeString
        Array Number -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeFloat64
        _ -> Tuple (GoAssign srcName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ boxGoExpr codegenStateRef modNameStr resArr.expr resArr.exprType ])) TypeValue
    bodyBound = Map.insert (localId mbElem elemLvl) { name: valName, goType: elemGoTy }
      (Map.insert (localId mbAcc accLvl) { name: snapName, goType: accGoTy }
        (Map.insert (localId mbI iLvl) { name: idxName, goType: TypeInt64 } context.bound))
    bodyCtx = (childContext context (if accExprTy == Any then Nothing else Just accExprTy))
      { bound = bodyBound
      , mbExpectedGoType = Just accGoTy
      }
    rBody = translate bodyCtx (resArr.nextId + 1) cbBody
    nextAccExpr = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopBody =
      [ GoAssign idxName (GoCall (GoVar "int64") [ GoVar idxRawName ])
      , GoMutate "_" (GoVar idxName)
      , GoAssign snapName (GoVar accName)
      , GoMutate "_" (GoVar snapName)
      , GoMutate "_" (GoVar valName)
      ]
      <> flattenStmts rBody.stmts
      <> [ GoMutate accName nextAccExpr ]
    blockBody =
      [ GoAssign accName seedExpr
      , srcAssign
      , GoForRange (idxRawName <> ", " <> valName <> " := range " <> srcName) loopBody
      ]
  pure
    { stmts: resSeed.stmts <> resArr.stmts
    , expr: GoCall (GoFuncLit [] blockBody (GoVar accName) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }
-- Direct lowering for `foldlArray (\acc el x -> body[acc x]) seed arr` where
-- `acc :: Int -> Int` only appears in a single non-closure `acc x` application
-- and `x :: Int` appears nowhere else. Captures the immutable array slice once
-- and returns a single data-driven loop closure (1 closure allocation instead
-- of N closures + []func(int64)int64 + N indirect calls per invocation), with
-- hoisted zero-copy fast paths for scalar records and native int arrays.
emitIntFnChainFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIntFnChainFold translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.Foldable" "foldlArray" fn)
  case args of
    [ cbArg, seedArg, arrArg ] -> do
      { args: lamParams, body } <- case unwrapTcoExpr cbArg of
        Abs ps b -> Just (collectCurriedAbs ps b)
        _ -> Nothing
      case NEA.toArray lamParams of
        [ Tuple _ accLvl, Tuple elId elLvl, Tuple xId xLvl ] -> do
          sig <- deepExtractFuncType cbArg
          case sig.fArgs, sig.fRet of
            [ Func [ Int ] Int, elExprTy, Int ], Int -> do
              let stats = analyzeAccXUse accLvl xLvl false body
              guard (stats.accAppX == 1 && stats.otherAcc == 0 && stats.otherX == 0)
              let
                rewrittenBody = replaceAccX accLvl xLvl xId body
                isIdSeed = case unwrapTcoExpr seedArg of
                  Abs seedParams seedBody -> case NEA.toArray seedParams, unwrapTcoExpr seedBody of
                    [ Tuple _ l1 ], Local _ l2 -> l1 == l2
                    _, _ -> false
                  _ -> false
                rArr = translate (childContext context Nothing) nextId arrArg
                arrValVar = "intFnChain_arrVal_" <> show rArr.nextId
                arrSrc = arraySource arrValVar ("intFnChain_arrGo_" <> show rArr.nextId) rArr.exprType
                elGoTy = goTypeOf metadata modNameStr elExprTy
                suffix = show rArr.nextId
                rawElVar = "intFnChain_v_" <> suffix
                elVar = "intFnChain_el_" <> suffix
                xVar = "intFnChain_x_" <> suffix
                argVar = "intFnChain_arg_" <> suffix
                seedFnVar = "intFnChain_seedFn_" <> suffix
                stepBound = Map.insert (localId elId elLvl) { name: elVar, goType: elGoTy }
                  (Map.insert (localId xId xLvl) { name: xVar, goType: TypeInt64 } context.bound)
                rSeed = if isIdSeed then { stmts: StmtEmpty, expr: rawGo "nil", exprType: TypeValue, nextId: rArr.nextId + 1 }
                  else translate (childContext context Nothing) (rArr.nextId + 1) seedArg
                rStep = translate ((childContext context (Just Int)) { bound = stepBound, mbExpectedGoType = Just TypeInt64 }) rSeed.nextId rewrittenBody
                elExpr = coerceGoExpr codegenStateRef modNameStr (GoVar rawElVar) arrSrc.elementType elGoTy
                stepRet = coerceGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType TypeInt64
                stepBodyStmts = flattenStmts rStep.stmts <> [ GoMutate xVar stepRet ]
                fallbackLoop = GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                  ([ GoAssign elVar elExpr, GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                isScalarRecField = case _ of
                  TypeInt64 -> true
                  TypeFloat64 -> true
                  TypeBool -> true
                  TypeString -> true
                  _ -> false
                scalarFieldExtract dVar idx = case _ of
                  TypeInt64 -> dVar <> ".V" <> show idx <> ".IntVal"
                  TypeFloat64 -> "math.Float64frombits(uint64(" <> dVar <> ".V" <> show idx <> ".IntVal))"
                  TypeBool -> "(" <> dVar <> ".V" <> show idx <> ".IntVal != 0)"
                  TypeString -> dVar <> ".V" <> show idx <> ".StrVal()"
                  _ -> dVar <> ".V" <> show idx
                needsMathImport fields = Array.any (\(Tuple _ ft) -> ft == TypeFloat64) fields
                typedSliceRec = case elGoTy of
                  TypeRecord fields
                    | rArr.exprType == TypeValue && Array.length fields >= 2 && Array.all (\(Tuple _ ft) -> isScalarRecField ft) fields && not (needsMathImport fields) ->
                        Just (goTypeToStr elGoTy)
                  _ -> Nothing
                typedSliceVar = "intFnChain_typed_" <> suffix
                typedOkVar = "intFnChain_typedOk_" <> suffix
                typedFastPath = case typedSliceRec of
                  Just _ ->
                    [ GoIfElse (GoVar typedOkVar)
                        [ GoForRange ("_, " <> elVar <> " := range " <> typedSliceVar)
                            ([ GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                        ] []
                    ]
                  Nothing -> []
                fastPathStmts =
                  typedFastPath <>
                  if arrSrc.elementType == TypeValue then
                    case elGoTy of
                      TypeInt64 | rArr.exprType == TypeValue ->
                        [ GoIfElse (rawGo (arrValVar <> ".Type == gopurs_runtime.TypeByteArray"))
                            [ GoForRange ("_, _ic_u8 := range gopurs_runtime.ByteSlice(" <> arrValVar <> ")")
                                ([ GoAssign elVar (rawGo "int64(_ic_u8)"), GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                            ] []
                        , GoIfElse (rawGo (arrValVar <> ".Type == gopurs_runtime.TypeInt32Array && " <> arrValVar <> ".UnsafePtr != nil"))
                            [ GoForRange ("_, _ic_i32 := range *(*[]int32)(" <> arrValVar <> ".UnsafePtr)")
                                ([ GoAssign elVar (rawGo "int64(_ic_i32)"), GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                            ] []
                        , GoIfElse (rawGo (arrValVar <> ".Type == gopurs_runtime.TypeIntArray && " <> arrValVar <> ".UnsafePtr != nil"))
                            [ GoForRange ("_, " <> elVar <> " := range *(*[]int64)(" <> arrValVar <> ".UnsafePtr)")
                                ([ GoMutate "_" (GoVar elVar) ] <> stepBodyStmts)
                            , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                            ] []
                        ]
                      TypeRecord fields | Array.length fields >= 1 && Array.length fields <= 5 ->
                        let
                          keys = map (\(Tuple k _) -> k) fields
                          size = Array.length fields
                          count = show size
                          uniqueKeys = Array.length (Array.nub keys) == size
                        in
                          if uniqueKeys && Array.all (\(Tuple _ ft) -> isScalarRecField ft) fields && not (needsMathImport fields) then
                            let
                              recTypeStr = goTypeToStr elGoTy
                              keyChecks = String.joinWith " && " (Array.mapWithIndex
                                (\idx key -> "_ic_keys0.K" <> show idx <> " == " <> show key) keys)
                              fieldInits = String.joinWith ", " (Array.mapWithIndex
                                (\idx (Tuple _ ft) -> scalarFieldExtract "_ic_d" idx ft) fields)
                              pairFastPath = case fields of
                                [ Tuple _ TypeInt64, Tuple _ TypeInt64 ] ->
                                  [ GoIfElse (rawGo ("len(" <> arrSrc.target <> ") > 0 && " <> arrSrc.target <> "[0].Type == gopurs_runtime.TypeRecord2Int32 && " <> arrSrc.target <> "[0].UnsafePtr != nil"))
                                      [ GoAssign "_ic_keys0" (rawGo ("(*gopurs_runtime.RecordKeys2)(" <> arrSrc.target <> "[0].UnsafePtr)"))
                                      , GoIfElse (rawGo ("_ic_keys0 != nil && " <> keyChecks))
                                          [ GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                                              ([ GoIfElse (rawGo (rawElVar <> ".Type == gopurs_runtime.TypeRecord2Int32 && (*gopurs_runtime.RecordKeys2)(" <> rawElVar <> ".UnsafePtr) == _ic_keys0"))
                                                   ([ GoAssign "_ic_u" (rawGo ("uint64(" <> rawElVar <> ".IntVal)"))
                                                    , GoAssign elVar (rawGo (recTypeStr <> "{int64(int32(_ic_u)), int64(int32(_ic_u >> 32))}"))
                                                    , GoMutate "_" (GoVar elVar)
                                                    ] <> stepBodyStmts <> [ rawGo "continue" ])
                                                   []
                                               , GoAssign elVar elExpr
                                               , GoMutate "_" (GoVar elVar)
                                               ] <> stepBodyStmts)
                                          , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                                          ] []
                                      ] []
                                  ]
                                _ -> []
                              rec2LayoutGuard varName = if size == 2 then " && " <> varName <> ".IntVal == 0" else ""
                              recFastPath =
                                [ GoIfElse (rawGo ("len(" <> arrSrc.target <> ") > 0 && " <> arrSrc.target <> "[0].Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard (arrSrc.target <> "[0]") <> " && " <> arrSrc.target <> "[0].UnsafePtr != nil"))
                                    [ GoAssign "_ic_keys0" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(" <> arrSrc.target <> "[0].UnsafePtr).RecordKeys" <> count))
                                    , GoIfElse (rawGo ("_ic_keys0 != nil && " <> keyChecks))
                                        [ GoForRange ("_, " <> rawElVar <> " := range " <> arrSrc.target)
                                            ([ GoIfElse (rawGo (rawElVar <> ".Type == gopurs_runtime.TypeRecord" <> count <> rec2LayoutGuard rawElVar <> " && " <> rawElVar <> ".UnsafePtr != nil"))
                                                 [ GoAssign "_ic_d" (rawGo ("(*gopurs_runtime.RecordData" <> count <> ")(" <> rawElVar <> ".UnsafePtr)"))
                                                 , GoIfElse (rawGo ("_ic_d.RecordKeys" <> count <> " == _ic_keys0"))
                                                     ([ GoAssign elVar (rawGo (recTypeStr <> "{" <> fieldInits <> "}"))
                                                      , GoMutate "_" (GoVar elVar)
                                                      ] <> stepBodyStmts <> [ rawGo "continue" ])
                                                     []
                                                 ] []
                                             , GoAssign elVar elExpr
                                             , GoMutate "_" (GoVar elVar)
                                             ] <> stepBodyStmts)
                                        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                                        ] []
                                    ] []
                                ]
                            in pairFastPath <> recFastPath
                          else []
                      _ -> []
                  else []
                initXStmt =
                  if isIdSeed then
                    GoAssign xVar (GoSelector (GoVar argVar) "IntVal")
                  else
                    GoAssign xVar (GoCall (GoVar seedFnVar) [ GoSelector (GoVar argVar) "IntVal" ])
                closureBody =
                  [ initXStmt ]
                    <> fastPathStmts
                    <> [ fallbackLoop
                       , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar xVar ])
                       ]
                seedStmts =
                  if isIdSeed then StmtEmpty
                  else StmtLeaf (GoAssign seedFnVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ExtractIntFn") [ boxGoExpr codegenStateRef modNameStr rSeed.expr rSeed.exprType ]))
                arrInitStmts = case typedSliceRec of
                  Just recTypeStr ->
                    StmtLeaf (rawGo (typedSliceVar <> ", " <> typedOkVar <> " := gopurs_runtime.TryUnboxTypedSlice[" <> recTypeStr <> "](" <> arrValVar <> ")"))
                      <> StmtLeaf (rawGo ("var " <> arrSrc.target <> " []gopurs_runtime.Value"))
                      <> StmtLeaf (GoIfElse (GoPrefixOp "!" (GoVar typedOkVar)) [ GoMutate arrSrc.target (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValVar ]) ] [])
                      <> StmtLeaf (GoMutate "_" (GoVar arrSrc.target))
                  Nothing -> StmtLeaf arrSrc.assignment
                setupStmts =
                  rArr.stmts
                    <> rSeed.stmts
                    <> StmtLeaf (GoAssign arrValVar rArr.expr)
                    <> arrInitStmts
                    <> seedStmts
              pure
                { stmts: setupStmts
                , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                    [ GoFuncBlock [ Tuple argVar TypeValue ] closureBody TypeValue ]
                , exprType: TypeValue
                , nextId: rStep.nextId
                }
            _, _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  where
  deepExtractFuncType (TcoExpr _ (Typed ty inner)) =
    case extractExprFuncType ty of
      Just sig -> Just sig
      Nothing -> deepExtractFuncType inner
  deepExtractFuncType _ = Nothing

  analyzeAccXUse accLvl xLvl inClos expr@(TcoExpr _ syn) =
    let
      z = { accAppX: 0, otherAcc: 0, otherX: 0 }
      m a b = { accAppX: a.accAppX + b.accAppX, otherAcc: a.otherAcc + b.otherAcc, otherX: a.otherX + b.otherX }
    in case unwrapTcoExpr expr of
      App fnE argEs ->
        let
          isDirectAccX = case unwrapTcoExpr fnE, NEA.toArray argEs of
            Local _ l1, [ a1 ] | l1 == accLvl -> case unwrapTcoExpr a1 of
              Local _ l2 -> l2 == xLvl
              _ -> false
            _, _ -> false
        in if isDirectAccX && not inClos then
          { accAppX: 1, otherAcc: 0, otherX: 0 }
        else
          foldl (\acc c -> m acc (analyzeAccXUse accLvl xLvl inClos c)) (analyzeAccXUse accLvl xLvl inClos fnE) argEs
      Local _ l | l == accLvl -> { accAppX: 0, otherAcc: 1, otherX: 0 }
      Local _ l | l == xLvl -> { accAppX: 0, otherAcc: 0, otherX: 1 }
      Abs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      UncurriedAbs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      UncurriedEffectAbs refs inner ->
        if any (\r -> snd r == accLvl || snd r == xLvl) refs then z
        else analyzeAccXUse accLvl xLvl true inner
      LetRec l _ _ | l == accLvl || l == xLvl -> z
      LetRec _ bs inner ->
        foldl (\acc (Tuple _ v) -> m acc (analyzeAccXUse accLvl xLvl true v)) (analyzeAccXUse accLvl xLvl inClos inner) bs
      _ -> foldl (\acc c -> m acc (analyzeAccXUse accLvl xLvl inClos c)) z syn

  replaceAccX accLvl xLvl xId = go
    where
    go expr@(TcoExpr ann syn) = case unwrapTcoExpr expr of
      App fnE argEs ->
        let
          isDirectAccX = case unwrapTcoExpr fnE, NEA.toArray argEs of
            Local _ l1, [ a1 ] | l1 == accLvl -> case unwrapTcoExpr a1 of
              Local _ l2 -> l2 == xLvl
              _ -> false
            _, _ -> false
        in if isDirectAccX then TcoExpr ann (Typed Int (TcoExpr ann (Local xId xLvl)))
        else TcoExpr ann (map go syn)
      _ -> TcoExpr ann (map go syn)

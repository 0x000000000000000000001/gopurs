module Gopurs.Intrinsics.ArrayIntrinsics.InlineFold
  ( emitInlineFoldLambda
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (borrowedArraySource, borrowedArraySourceWith)
import Gopurs.Intrinsics.ArrayIntrinsics.AutoGpu as AutoGpu
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Intrinsics.ArrayIntrinsics.ExplainRouting as ExplainRouting
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, structPointer, structTypeName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level)
import Gopurs.Intrinsics.ArrayIntrinsics.Common (isNullaryPointerAdtSeed, isWholePointerAdt, recordUnboxerFor, scalarArrayElement, scalarGoTypeOf, typedRecordArrayElement, typedRecordGoTypeOf, unwrapTcoExprExpr)

type ParamBinder = Tuple (Maybe Ident) Level

type TwoArgLambda =
  { a :: ParamBinder
  , b :: ParamBinder
  , body :: TcoExpr
  }

type MapWithIndexMatch =
  { idxP :: ParamBinder
  , valP :: ParamBinder
  , mBody :: TcoExpr
  , innerXs :: TcoExpr
  }

type ArrayZipMatch =
  { xs :: TcoExpr
  , ys :: TcoExpr
  , mbLam :: Maybe TwoArgLambda
  }

type TupleSpec =
  { kTy :: GoType
  , vTy :: GoType
  , isValue :: Boolean
  , goTy :: GoType
  }

type FoldSetup =
  { accParam :: ParamBinder
  , elemParam :: ParamBinder
  , cbBody :: TcoExpr
  , seedExprTy :: Maybe ExprType
  , elemExprTy :: Maybe ExprType
  , expectedAccGoType :: Maybe GoType
  , rInit :: ExprResult
  , initTy :: GoType
  , initExpr :: GoExpr
  }

type ZipPrepared =
  { rA :: ExprResult
  , rB :: ExprResult
  , suffix :: String
  , arrValA :: String
  , arrValB :: String
  , nName :: String
  , iName :: String
  , resGoName :: String
  , accSnapName :: String
  , aVar :: String
  , bVar :: String
  , tupName :: String
  , vName :: String
  , sourceA :: { assignment :: GoExpr, target :: String, elementType :: GoType }
  , sourceB :: { assignment :: GoExpr, target :: String, elementType :: GoType }
  , inTyA :: GoType
  , inTyB :: GoType
  , aExpr :: GoExpr
  , bExpr :: GoExpr
  }

emitInlineFoldLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldLambda translate context nextId args = do
  { cbArg, seedArg, arrArg } <- case args of
    [ cb, seed, arr ] -> Just { cbArg: cb, seedArg: seed, arrArg: arr }
    _ -> Nothing
  { accParam, elemParam, cbBody } <- case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ a, e ] -> Just { accParam: a, elemParam: e, cbBody: grouped.body }
        _ -> Nothing
    UncurriedAbs params body -> case params of
      [ a, e ] -> Just { accParam: a, elemParam: e, cbBody: body }
      _ -> Nothing
    _ -> Nothing
  let setup = prepareFoldSetup translate context nextId cbArg seedArg accParam elemParam cbBody
  case matchToCharArray arrArg of
    Just sArg -> emitFoldToCharArray translate context setup sArg
    Nothing -> case matchArrayReverse arrArg of
      Just innerXs -> emitFoldArrayReverse translate context setup innerXs
      Nothing -> case matchMapWithIndex arrArg of
        Just mwi -> emitFoldMapWithIndex translate context setup mwi
        Nothing -> case matchMapToUnfoldable context setup.elemExprTy arrArg of
          Just { mArg, elemGoTy }
            | Just tupleInfo <- matchTupleSpec elemGoTy ->
                emitFoldMapToUnfoldable translate context setup mArg tupleInfo
          _ -> case matchArrayZip context.modNameStr arrArg of
            Just zipInfo -> emitFoldArrayZip translate context setup zipInfo
            Nothing -> case matchArrayRange arrArg of
              Just rg -> emitFoldArrayRange translate context setup rg
              Nothing -> emitFoldGenericArray translate context setup arrArg

prepareFoldSetup
  :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr
  -> ParamBinder -> ParamBinder -> TcoExpr -> FoldSetup
prepareFoldSetup translate context@{ metadata, codegenStateRef, modNameStr } nextId cbArg seedArg accParam elemParam cbBody =
  let
    cbSig = extractFuncType cbArg
    accExprTy = cbSig >>= \s -> Array.index s.fArgs 0
    elemExprTy = cbSig >>= \s -> Array.index s.fArgs 1
    foldInitHint = case unwrapTcoExpr seedArg of
      Lit (LitInt _) -> Just TypeInt64
      Lit (LitNumber _) -> Just TypeFloat64
      Lit (LitBoolean _) -> Just TypeBool
      Lit (LitString _) -> Just TypeString
      _ -> Nothing
    effectiveSeed = if foldInitHint /= Nothing then unwrapTcoExprExpr seedArg else seedArg
    seedExprTy = case accExprTy of
      Just _ -> accExprTy
      Nothing -> case getExprType seedArg of
        Any -> Nothing
        ty -> Just ty
    expectedAccGoType = map (goTypeOf metadata modNameStr) seedExprTy
    safePtr = isSafePointerAdt context expectedAccGoType
    isArrayLitSeed = case unwrapTcoExpr seedArg of
      Lit (LitArray _) -> true
      _ -> false
    seedGoHint = case foldInitHint of
      Just _ -> foldInitHint
      Nothing -> case expectedAccGoType of
        Just ty | safePtr ty -> Just ty
        Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
        Just _ -> Nothing
        Nothing -> case context.mbExpectedGoType of
          Just ty | safePtr ty -> Just ty
          Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
          _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = seedGoHint }) nextId effectiveSeed
    Tuple initTy initExpr = case rInit.exprType of
      TypeStructPointer _ | not (safePtr rInit.exprType) ->
        Tuple TypeValue (boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType)
      TypeValue -> case seedGoHint of
        Just ptrTy@(TypeStructPointer ptr)
          | safePtr ptrTy
            && (Array.all (_ == TypeValue) ptr.typeArgs
                || isNullaryPointerAdtSeed metadata.pointerAdtPaths metadata.ctorTypes modNameStr ptr seedArg) ->
            Tuple ptrTy (coerceGoExpr codegenStateRef modNameStr rInit.expr TypeValue ptrTy)
        _ -> Tuple rInit.exprType rInit.expr
      _ -> Tuple rInit.exprType rInit.expr
  in
    { accParam, elemParam, cbBody, seedExprTy, elemExprTy, expectedAccGoType, rInit, initTy, initExpr }

extractTwoArgLambda :: TcoExpr -> Maybe TwoArgLambda
extractTwoArgLambda fArg = case unwrapTcoExpr fArg of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ a, b ] -> Just { a, b, body: grouped.body }
      _ -> Nothing
  UncurriedAbs [ a, b ] body -> Just { a, b, body }
  _ -> Nothing

matchToCharArray :: TcoExpr -> Maybe TcoExpr
matchToCharArray expr =
  let Tuple h spine = collectGoSpine expr
  in case getGoSpineArgs spine of
    [ sArg ] -> case qualifiedTarget h of
      Just { mbMod: Just (ModuleName "Data.String.CodeUnits"), name: "toCharArray" } -> Just sArg
      _ -> Nothing
    _ -> Nothing

matchArrayReverse :: TcoExpr -> Maybe TcoExpr
matchArrayReverse expr =
  let Tuple h spine = collectGoSpine expr
  in case getGoSpineArgs spine of
    [ xs ] -> case qualifiedTarget h of
      Just { mbMod: Just (ModuleName "Data.Array"), name: "reverse" } -> Just xs
      _ -> Nothing
    _ -> Nothing

matchMapWithIndex :: TcoExpr -> Maybe MapWithIndexMatch
matchMapWithIndex expr =
  let Tuple h spine = collectGoSpine expr
  in case getGoSpineArgs spine of
    [ fArg, xs ] -> case qualifiedTarget h of
      Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: "mapWithIndexArray" } ->
        extractTwoArgLambda fArg <#> \lam -> { idxP: lam.a, valP: lam.b, mBody: lam.body, innerXs: xs }
      _ -> Nothing
    [ dict, fArg, xs ] -> case qualifiedTarget h, qualifiedTarget dict of
      Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: n }, Just { mbMod: Just (ModuleName "Data.FunctorWithIndex"), name: "functorWithIndexArray" }
        | n == "mapWithIndex" ->
            extractTwoArgLambda fArg <#> \lam -> { idxP: lam.a, valP: lam.b, mBody: lam.body, innerXs: xs }
      _, _ -> Nothing
    _ -> Nothing

matchMapToUnfoldable :: ExprContext -> Maybe ExprType -> TcoExpr -> Maybe { mArg :: TcoExpr, elemGoTy :: GoType }
matchMapToUnfoldable context@{ metadata, modNameStr } elemExprTy expr =
  if Map.member "Data_Map_Internal.Node" metadata.ctorTypes
    || Map.member "Data_Map_Internal.Leaf" metadata.ctorTypes
  then Nothing
  else
    let
      Tuple h spine = collectGoSpine expr
      mbElemGoTy = map (goTypeOf metadata modNameStr) elemExprTy
    in case getGoSpineArgs spine of
      [ mArg ] -> case qualifiedTarget h of
        Just { mbMod, name }
          | (mbMod == Just (ModuleName "Data.Map.Internal") || (mbMod == Nothing && modNameStr == "Data_Map_Internal"))
          , String.indexOf (Pattern "toUnfoldable__") name == Just 0 ->
              let
                workerElemTy = case Callback.worker context 1 h of
                  Just info -> case info.fRet of
                    TypeNativeArray et -> Just et
                    _ -> Nothing
                  Nothing -> Nothing
                resolvedTy = case workerElemTy of
                  Just et -> Just et
                  Nothing -> mbElemGoTy
              in resolvedTy <#> \elemGoTy -> { mArg, elemGoTy }
        _ -> Nothing
      [ dict, mArg ] -> case qualifiedTarget h, qualifiedTarget dict of
        Just { mbMod: Just (ModuleName "Data.Map.Internal"), name: "toUnfoldable" },
        Just { mbMod: Just (ModuleName "Data.Unfoldable"), name: "unfoldableArray" } ->
          mbElemGoTy <#> \elemGoTy -> { mArg, elemGoTy }
        _, _ -> Nothing
      _ -> Nothing

matchTupleSpec :: GoType -> Maybe TupleSpec
matchTupleSpec elemGoTy = case elemGoTy of
  TypeStructPointer ptr
    | ptr.structName == "Constructor_Data_Tuple_Tuple"
    , [ kTy, vTy ] <- ptr.typeArgs -> Just { kTy, vTy, isValue: false, goTy: elemGoTy }
  TypeStructValue "Data.Tuple.Tuple" [ kTy, vTy ] ->
    Just { kTy, vTy, isValue: true, goTy: elemGoTy }
  _ -> Nothing

matchArrayZip :: String -> TcoExpr -> Maybe ArrayZipMatch
matchArrayZip modNameStr expr =
  let
    Tuple h spine = collectGoSpine expr
    isZipMod mbMod = mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && modNameStr == "Data_Array")
    isTupleCtor fArg = case qualifiedTarget fArg of
      Just { mbMod: Just (ModuleName "Data.Tuple"), name: "Tuple" } -> true
      _ -> false
  in case getGoSpineArgs spine of
    [ xs, ys ] -> case qualifiedTarget h of
      Just { mbMod, name: "zip" } | isZipMod mbMod -> Just { xs, ys, mbLam: Nothing }
      _ -> Nothing
    [ fArg, xs, ys ] -> case qualifiedTarget h of
      Just { mbMod, name } | isZipMod mbMod && (name == "zipWith" || name == "zipWithImpl") ->
        if isTupleCtor fArg then Just { xs, ys, mbLam: Nothing }
        else extractTwoArgLambda fArg <#> \lam -> { xs, ys, mbLam: Just lam }
      _ -> Nothing
    _ -> Nothing

isSafePointerAdt :: ExprContext -> Maybe GoType -> GoType -> Boolean
isSafePointerAdt { metadata } expectedAccGoType = case _ of
  ty@(TypeStructPointer ptr) ->
    isWholePointerAdt metadata.pointerAdtPaths ptr
      && (expectedAccGoType == Nothing || expectedAccGoType == Just ty)
  _ -> false

isNativeArrayTy :: GoType -> Boolean
isNativeArrayTy = case _ of
  TypeNativeArray _ -> true
  _ -> false

isUnboxedAcc :: ExprContext -> Maybe GoType -> GoType -> Boolean
isUnboxedAcc context expectedAccGoType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  TypeString -> true
  TypeRecord _ -> true
  TypeNativeArray _ -> true
  ty@(TypeStructPointer ptr) -> isSafePointerAdt context expectedAccGoType ty && Array.all (_ == TypeValue) ptr.typeArgs
  TypeStructValue _ _ -> true
  _ -> false

isCompatibleAcc :: ExprContext -> Maybe GoType -> GoType -> GoType -> Boolean
isCompatibleAcc context expectedAccGoType accTy bodyExprTy =
  accTy == bodyExprTy
    || accTy == TypeValue
    || (isUnboxedAcc context expectedAccGoType accTy && bodyExprTy == TypeValue)

coerceNextAcc :: ExprContext -> GoType -> GoExpr -> GoType -> GoExpr
coerceNextAcc { codegenStateRef, modNameStr } accTy bodyExpr bodyExprTy =
  if accTy == TypeValue then
    boxGoExpr codegenStateRef modNameStr bodyExpr bodyExprTy
  else
    coerceGoExpr codegenStateRef modNameStr bodyExpr bodyExprTy accTy

emitFoldToCharArray :: TranslateExpr -> ExprContext -> FoldSetup -> TcoExpr -> Maybe ExprResult
emitFoldToCharArray translate context@{ codegenStateRef, modNameStr } setup sArg =
  let
    rS = translate (childContext context (Just String)) setup.rInit.nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
    suffix = show rS.nextId
    sVar = "str_fl_" <> suffix
    resGoName = "res_go_fl_" <> suffix
    accSnapName = "acc_fl_" <> suffix
    vName = "v_fl_" <> suffix
    c2Name = "c2_fl_" <> suffix
    has2Name = "has2_fl_" <> suffix
    szName = "sz_fl_" <> suffix
    accTy = setup.initTy
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: TypeString } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) setup.seedExprTy)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx (rS.nextId + 1) setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        stepStmts =
          [ GoAssign accSnapName (GoVar resGoName)
          , GoMutate "_" (GoVar accSnapName)
          , GoMutate "_" (GoVar vName)
          ]
          <> flattenStmts rBody.stmts
          <> [ GoMutate resGoName nextAccExpr ]
        iifeBodyStmts =
          [ GoAssign sVar sStr
          , GoAssign resGoName setup.initExpr
          , GoForRange ("_i := 0; _i < len(" <> sVar <> ");")
              [ rawGo ("var " <> vName <> " string")
              , rawGo ("var " <> c2Name <> " string")
              , rawGo ("var " <> has2Name <> " bool")
              , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
                  [ GoMutate vName (rawGo (sVar <> "[_i : _i+1]"))
                  , rawGo "_i++"
                  ]
                  [ rawGo ("var " <> szName <> " int")
                  , rawGo (vName <> ", " <> c2Name <> ", " <> szName <> ", " <> has2Name <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])")
                  , rawGo ("_i += " <> szName)
                  ]
              , GoForRange ""
                  ( stepStmts
                    <> [ GoIfElse (rawGo ("!" <> has2Name)) [ rawGo "break" ] []
                       , GoMutate vName (GoVar c2Name)
                       , GoMutate has2Name (rawGo "false")
                       ]
                  )
              ]
          ]
        foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
      in
        Just
          { stmts: setup.rInit.stmts <> rS.stmts
          , expr: foldExpr
          , exprType: accTy
          , nextId: rBody.nextId
          }

emitFoldArrayReverse :: TranslateExpr -> ExprContext -> FoldSetup -> TcoExpr -> Maybe ExprResult
emitFoldArrayReverse translate context@{ codegenStateRef, modNameStr } setup innerXs =
  let
    requestedElement = scalarArrayElement context innerXs
    rArrRaw = translate (childContext context Nothing) setup.rInit.nextId innerXs
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    suffix = show rArr.nextId
    arrValName = "arr_val_flr_" <> suffix
    arrGoName = "arr_go_flr_" <> suffix
    resGoName = "res_go_flr_" <> suffix
    accSnapName = "acc_flr_" <> suffix
    idxName = "i_flr_" <> suffix
    vName = "v_flr_" <> suffix
    elemVar = "elem_flr_" <> suffix
    source = borrowedArraySource requestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType requestedElement
    accTy = setup.initTy
    needsElemCoerce = elemType /= inputType
    elemBindName = if needsElemCoerce then elemVar else vName
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx (rArr.nextId + 1) setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        elemBindStmts = if needsElemCoerce then
          [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
          , GoMutate "_" (GoVar elemVar)
          ]
        else
          [ GoMutate "_" (GoVar vName) ]
        loopStmts =
          [ GoAssign accSnapName (GoVar resGoName)
          , GoMutate "_" (GoVar accSnapName)
          , GoAssign vName (rawGo (source.target <> "[" <> idxName <> "]"))
          ]
          <> elemBindStmts
          <> flattenStmts rBody.stmts
          <> [ GoMutate resGoName nextAccExpr ]
        iifeBodyStmts =
          [ GoAssign arrValName rArr.expr
          , GoMutate "_" (GoVar arrValName)
          , GoAssign resGoName setup.initExpr
          , source.assignment
          , GoForRange (idxName <> " := len(" <> source.target <> ") - 1; " <> idxName <> " >= 0; " <> idxName <> "--") loopStmts
          ]
        foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
      in
        Just
          { stmts: setup.rInit.stmts <> rArr.stmts
          , expr: foldExpr
          , exprType: accTy
          , nextId: rBody.nextId
          }

emitFoldMapWithIndex :: TranslateExpr -> ExprContext -> FoldSetup -> MapWithIndexMatch -> Maybe ExprResult
emitFoldMapWithIndex translate context@{ codegenStateRef, modNameStr } setup mwi =
  let
    requestedElement = scalarArrayElement context mwi.innerXs
    rArrRaw = translate (childContext context Nothing) setup.rInit.nextId mwi.innerXs
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    suffix = show rArr.nextId
    arrValName = "arr_val_flmi_" <> suffix
    arrGoName = "arr_go_flmi_" <> suffix
    resGoName = "res_go_flmi_" <> suffix
    accSnapName = "acc_flmi_" <> suffix
    irawName = "iraw_flmi_" <> suffix
    idxName = "i_flmi_" <> suffix
    rawVName = "rawv_flmi_" <> suffix
    inVar = "in_flmi_" <> suffix
    mappedVar = "mv_flmi_" <> suffix
    source = borrowedArraySource requestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType requestedElement
    needsInCoerce = elemType /= inputType
    inBindName = if needsInCoerce then inVar else rawVName
    Tuple idxIdent idxLvl = mwi.idxP
    Tuple valIdent valLvl = mwi.valP
    mapBound =
      Map.insert (localId idxIdent idxLvl) { name: idxName, goType: TypeInt64 }
        (Map.insert (localId valIdent valLvl) { name: inBindName, goType: inputType } context.bound)
    rMap = translate (childContext (context { bound = mapBound }) Nothing) (rArr.nextId + 1) mwi.mBody
    accTy = setup.initTy
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: mappedVar, goType: rMap.exprType } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy || isNativeArrayTy accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx rMap.nextId setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        inBindStmts = if needsInCoerce then
          [ GoAssign inVar (coerceGoExpr codegenStateRef modNameStr (GoVar rawVName) elemType inputType)
          , GoMutate "_" (GoVar inVar)
          ]
        else
          [ GoMutate "_" (GoVar rawVName) ]
        loopStmts =
          [ GoAssign accSnapName (GoVar resGoName)
          , GoMutate "_" (GoVar accSnapName)
          , GoAssign idxName (rawGo ("int64(" <> irawName <> ")"))
          , GoMutate "_" (GoVar idxName)
          ]
          <> inBindStmts
          <> flattenStmts rMap.stmts
          <> [ GoAssign mappedVar rMap.expr
             , GoMutate "_" (GoVar mappedVar)
             ]
          <> flattenStmts rBody.stmts
          <> [ GoMutate resGoName nextAccExpr ]
        iifeBodyStmts =
          [ GoAssign arrValName rArr.expr
          , GoMutate "_" (GoVar arrValName)
          , GoAssign resGoName setup.initExpr
          , source.assignment
          , GoForRange (irawName <> ", " <> rawVName <> " := range " <> source.target) loopStmts
          ]
        foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
      in
        Just
          { stmts: setup.rInit.stmts <> rArr.stmts
          , expr: foldExpr
          , exprType: accTy
          , nextId: rBody.nextId
          }

ordMapItemsSetup
  :: String -> String -> String -> String -> String -> GoType -> String -> Boolean -> GoExpr -> Array GoExpr
ordMapItemsSetup mValName bufName arrGoName lenName unboxName kTy vTyStr isTypedVal unboxFn =
  case kTy of
    TypeInt64 | isTypedVal ->
      [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedIntItem[" <> vTyStr <> "]")
      , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedIntItem[" <> vTyStr <> "]")
      , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsIntTypedFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
          [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
          [ GoAssign unboxName unboxFn
          , GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsIntTyped(" <> mValName <> ", " <> unboxName <> ")"))
          ]
      ]
    TypeString | isTypedVal ->
      [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedStrItem[" <> vTyStr <> "]")
      , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedStrItem[" <> vTyStr <> "]")
      , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsStrTypedFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
          [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
          [ GoAssign unboxName unboxFn
          , GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsStrTyped(" <> mValName <> ", " <> unboxName <> ")"))
          ]
      ]
    TypeString ->
      [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapTypedStrItem[gopurs_runtime.Value]")
      , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapTypedStrItem[gopurs_runtime.Value]")
      , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsStrValFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
          [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
          [ GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItemsStrVal(" <> mValName <> ")")) ]
      ]
    _ ->
      [ rawGo ("var " <> bufName <> " [16]gopurs_runtime.OrdMapItem")
      , rawGo ("var " <> arrGoName <> " []gopurs_runtime.OrdMapItem")
      , GoIfElse (rawGo (lenName <> " := gopurs_runtime.OrdMapItemsFill(" <> mValName <> ", " <> bufName <> "[:]); " <> lenName <> " >= 0"))
          [ GoMutate arrGoName (rawGo (bufName <> "[:" <> lenName <> "]")) ]
          [ GoMutate arrGoName (rawGo ("gopurs_runtime.OrdMapItems(" <> mValName <> ")")) ]
      ]

emitFoldMapToUnfoldable :: TranslateExpr -> ExprContext -> FoldSetup -> TcoExpr -> TupleSpec -> Maybe ExprResult
emitFoldMapToUnfoldable translate context@{ codegenStateRef, modNameStr } setup mArg tupleInfo =
  let
    rMap = translate (childContext context Nothing) setup.rInit.nextId mArg
    mapBoxExpr = boxGoExpr codegenStateRef modNameStr rMap.expr rMap.exprType
    suffix = show rMap.nextId
    mValName = "map_val_flm_" <> suffix
    bufName = "__ombuf_flm_" <> suffix
    arrGoName = "arr_go_flm_" <> suffix
    resGoName = "res_go_flm_" <> suffix
    accSnapName = "acc_flm_" <> suffix
    itName = "_it_flm_" <> suffix
    tupName = "_tup_flm_" <> suffix
    unboxName = "_unbox_flm_" <> suffix
    vName = "v_flm_" <> suffix
    kTy = tupleInfo.kTy
    vTy = tupleInfo.vTy
    isTypedVal = case vTy of
      TypeRecord _ -> true
      TypeStructValue _ _ -> true
      TypeNativeArray _ -> true
      TypeStructPointer _ -> true
      _ -> false
    unboxFn = GoFuncBlock [ Tuple "_v" TypeValue ] [ GoReturn (coerceGoExpr codegenStateRef modNameStr (GoVar "_v") TypeValue vTy) ] vTy
    vTyStr = goTypeToStr vTy
    lenName = "__omlen_flm_" <> suffix
    itemsSetup = ordMapItemsSetup mValName bufName arrGoName lenName unboxName kTy vTyStr isTypedVal unboxFn
    kExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Key"
      TypeString -> GoSelector (GoVar itName) "Key"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Key") TypeValue kTy
    vExpr = case kTy of
      TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Val"
      TypeString | isTypedVal -> GoSelector (GoVar itName) "Val"
      _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Val") TypeValue vTy
    accTy = setup.initTy
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: tupleInfo.goTy } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy || isNativeArrayTy accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx (rMap.nextId + 1) setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        mkElemBindStmts kE vE =
          if tupleInfo.isValue then
            [ GoAssign vName (GoStructValue "Data.Tuple.Tuple" [ kTy, vTy ] [ kE, vE ])
            , GoMutate "_" (GoVar vName)
            ]
          else
            let tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ kTy, vTy ]
            in
              [ rawGo ("var " <> tupName <> " " <> tupleStructStr)
              , rawGo (tupName <> ".Rc = 1")
              , GoMutate (tupName <> ".V0") kE
              , GoMutate (tupName <> ".V1") vE
              , GoAssign vName (rawGo ("&" <> tupName))
              , GoMutate "_" (GoVar vName)
              ]
        mkLoopStmts kE vE =
          [ GoAssign accSnapName (GoVar resGoName)
          , GoMutate "_" (GoVar accSnapName)
          ]
          <> mkElemBindStmts kE vE
          <> flattenStmts rBody.stmts
          <> [ GoMutate resGoName nextAccExpr ]
        fallbackLoop = itemsSetup <> [ GoForRange ("_, " <> itName <> " := range " <> arrGoName) (mkLoopStmts kExpr vExpr) ]
        mainBodyStmts = case kTy of
          TypeInt64 | isTypedVal ->
            let
              bdBase = "__bd_base_" <> suffix
              bdBits = "__bd_bits_" <> suffix
              bdVals = "__bd_vals_" <> suffix
              bdOk = "__bd_ok_" <> suffix
              bdWi = "__bd_wi_" <> suffix
              bdW = "__bd_w_" <> suffix
              bdI = "__bd_i_" <> suffix
              bdLoop =
                [ GoForRange (bdWi <> ", " <> bdW <> " := range " <> bdBits)
                    [ GoForRange (bdW <> " != 0")
                        ([ rawGo (bdI <> " := (" <> bdWi <> " << 6) + gopurs_runtime.TrailingZeros64(" <> bdW <> ")")
                         , rawGo (bdW <> " &= " <> bdW <> " - 1")
                         ] <> mkLoopStmts (rawGo (bdBase <> " + int64(" <> bdI <> ")")) (rawGo (bdVals <> "[" <> bdI <> "]")))
                    ]
                ]
            in
              [ GoIfElse
                  (rawGo (bdBase <> ", " <> bdBits <> ", " <> bdVals <> ", " <> bdOk <> " := gopurs_runtime.OrdMapBorrowIntBitDense[" <> vTyStr <> "](" <> mValName <> "); " <> bdOk))
                  bdLoop
                  fallbackLoop
              ]
          _ -> fallbackLoop
        iifeBodyStmts =
          [ GoAssign mValName mapBoxExpr
          , GoMutate "_" (GoVar mValName)
          , GoAssign resGoName setup.initExpr
          ]
          <> mainBodyStmts
        foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
      in
        Just
          { stmts: setup.rInit.stmts <> rMap.stmts
          , expr: foldExpr
          , exprType: accTy
          , nextId: rBody.nextId
          }

emitFoldArrayZip :: TranslateExpr -> ExprContext -> FoldSetup -> ArrayZipMatch -> Maybe ExprResult
emitFoldArrayZip translate context@{ codegenStateRef, modNameStr } setup zipInfo =
  let
    reqA0 = scalarArrayElement context zipInfo.xs
    reqB0 = scalarArrayElement context zipInfo.ys
    rARaw = translate (childContext context Nothing) setup.rInit.nextId zipInfo.xs
    rA = case reqA0, rARaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rARaw { expr = src, exprType = TypeValue }
      _, _ -> rARaw
    rBRaw = translate (childContext context Nothing) rA.nextId zipInfo.ys
    rB = case reqB0, rBRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rBRaw { expr = src, exprType = TypeValue }
      _, _ -> rBRaw
    reqA = case reqA0 of
      Just t -> Just t
      Nothing | rA.exprType == TypeValue -> typedRecordArrayElement context zipInfo.xs
      Nothing -> Nothing
    reqB = case reqB0 of
      Just t -> Just t
      Nothing | rB.exprType == TypeValue -> typedRecordArrayElement context zipInfo.ys
      Nothing -> Nothing
    suffix = show rB.nextId
    arrValA = "arr_val_flza_" <> suffix
    arrGoA = "arr_go_flza_" <> suffix
    arrValB = "arr_val_flzb_" <> suffix
    arrGoB = "arr_go_flzb_" <> suffix
    nName = "n_flz_" <> suffix
    iName = "i_flz_" <> suffix
    resGoName = "res_go_flz_" <> suffix
    accSnapName = "acc_flz_" <> suffix
    aVar = "a_flz_" <> suffix
    bVar = "b_flz_" <> suffix
    tupName = "_tup_flz_" <> suffix
    vName = "v_flz_" <> suffix
    sourceA = borrowedArraySourceWith (recordUnboxerFor context) reqA arrValA arrGoA rA.exprType
    sourceB = borrowedArraySourceWith (recordUnboxerFor context) reqB arrValB arrGoB rB.exprType
    inTyA = fromMaybe sourceA.elementType reqA
    inTyB = fromMaybe sourceB.elementType reqB
    aExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceA.target <> "[" <> iName <> "]")) sourceA.elementType inTyA
    bExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceB.target <> "[" <> iName <> "]")) sourceB.elementType inTyB
    zp = { rA, rB, suffix, arrValA, arrValB, nName, iName, resGoName, accSnapName, aVar, bVar, tupName, vName, sourceA, sourceB, inTyA, inTyB, aExpr, bExpr }
  in
    case zipInfo.mbLam of
      Just lam -> emitFoldArrayZipWith translate context setup zp lam
      Nothing -> emitFoldArrayZipTuple translate context setup zp

emitFoldArrayZipWith :: TranslateExpr -> ExprContext -> FoldSetup -> ZipPrepared -> TwoArgLambda -> Maybe ExprResult
emitFoldArrayZipWith translate context setup zp lam =
  let
    accTy = setup.initTy
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    Tuple aIdent aLvl = lam.a
    Tuple bIdent bLvl = lam.b
    lamBound =
      Map.insert (localId aIdent aLvl) { name: zp.aVar, goType: zp.inTyA }
        (Map.insert (localId bIdent bLvl) { name: zp.bVar, goType: zp.inTyB } context.bound)
    rZip = translate (childContext (context { bound = lamBound }) Nothing) (zp.rB.nextId + 1) lam.body
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: zp.accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: zp.vName, goType: rZip.exprType } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy || isNativeArrayTy accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx rZip.nextId setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        loopStmts =
          [ GoAssign zp.accSnapName (GoVar zp.resGoName)
          , GoMutate "_" (GoVar zp.accSnapName)
          , GoAssign zp.aVar zp.aExpr
          , GoMutate "_" (GoVar zp.aVar)
          , GoAssign zp.bVar zp.bExpr
          , GoMutate "_" (GoVar zp.bVar)
          ]
          <> flattenStmts rZip.stmts
          <> [ GoAssign zp.vName rZip.expr
             , GoMutate "_" (GoVar zp.vName)
             ]
          <> flattenStmts rBody.stmts
          <> [ GoMutate zp.resGoName nextAccExpr ]
      in
        Just (finishZipFold setup zp accTy loopStmts rBody.nextId)

emitFoldArrayZipTuple :: TranslateExpr -> ExprContext -> FoldSetup -> ZipPrepared -> Maybe ExprResult
emitFoldArrayZipTuple translate context@{ metadata, codegenStateRef, modNameStr } setup zp =
  let
    accTy = setup.initTy
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    mbElemGo = map (goTypeOf metadata modNameStr) setup.elemExprTy
    mkTuplePtr t0 t1 =
      let cn = constructorNames "Data_Tuple" "Tuple"
      in structPointer { baseStructName: cn.baseStructName, fullName: "Data.Tuple.Tuple", structName: cn.structName, symbol: cn.symbol } [ t0, t1 ]
    tupleSpec = case mbElemGo of
      Just (TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ]) ->
        { t0, t1, isValue: true, goTy: TypeStructValue "Data.Tuple.Tuple" [ t0, t1 ] }
      Just ptrTy@(TypeStructPointer ptr)
        | ptr.structName == "Constructor_Data_Tuple_Tuple"
        , [ t0, t1 ] <- ptr.typeArgs ->
            { t0, t1, isValue: false, goTy: ptrTy }
      _ ->
        { t0: zp.inTyA, t1: zp.inTyB, isValue: false, goTy: mkTuplePtr zp.inTyA zp.inTyB }
    kVal = coerceGoExpr codegenStateRef modNameStr zp.aExpr zp.inTyA tupleSpec.t0
    vVal = coerceGoExpr codegenStateRef modNameStr zp.bExpr zp.inTyB tupleSpec.t1
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: zp.accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: zp.vName, goType: tupleSpec.goTy } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy || isNativeArrayTy accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx (zp.rB.nextId + 1) setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        elemBindStmts =
          if tupleSpec.isValue then
            [ GoAssign zp.vName (GoStructValue "Data.Tuple.Tuple" [ tupleSpec.t0, tupleSpec.t1 ] [ kVal, vVal ])
            , GoMutate "_" (GoVar zp.vName)
            ]
          else
            let tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ tupleSpec.t0, tupleSpec.t1 ]
            in
              [ rawGo ("var " <> zp.tupName <> " " <> tupleStructStr)
              , rawGo (zp.tupName <> ".Rc = 1")
              , GoMutate (zp.tupName <> ".V0") kVal
              , GoMutate (zp.tupName <> ".V1") vVal
              , GoAssign zp.vName (rawGo ("&" <> zp.tupName))
              , GoMutate "_" (GoVar zp.vName)
              ]
        loopStmts =
          [ GoAssign zp.accSnapName (GoVar zp.resGoName)
          , GoMutate "_" (GoVar zp.accSnapName)
          ]
          <> elemBindStmts
          <> flattenStmts rBody.stmts
          <> [ GoMutate zp.resGoName nextAccExpr ]
      in
        Just (finishZipFold setup zp accTy loopStmts rBody.nextId)

finishZipFold :: FoldSetup -> ZipPrepared -> GoType -> Array GoExpr -> Int -> ExprResult
finishZipFold setup zp accTy loopStmts nextId =
  let
    iifeBodyStmts =
      [ GoAssign zp.arrValA zp.rA.expr
      , GoMutate "_" (GoVar zp.arrValA)
      , GoAssign zp.arrValB zp.rB.expr
      , GoMutate "_" (GoVar zp.arrValB)
      , GoAssign zp.resGoName setup.initExpr
      , zp.sourceA.assignment
      , zp.sourceB.assignment
      , GoAssign zp.nName (rawGo ("len(" <> zp.sourceA.target <> ")"))
      , GoIfElse (rawGo ("len(" <> zp.sourceB.target <> ") < " <> zp.nName))
          [ GoMutate zp.nName (rawGo ("len(" <> zp.sourceB.target <> ")")) ] []
      , GoForRange (zp.iName <> " := 0; " <> zp.iName <> " < " <> zp.nName <> "; " <> zp.iName <> "++") loopStmts
      ]
    foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar zp.resGoName) accTy) []
  in
    { stmts: setup.rInit.stmts <> zp.rA.stmts <> zp.rB.stmts
    , expr: foldExpr
    , exprType: accTy
    , nextId
    }

emitFoldGenericArray :: TranslateExpr -> ExprContext -> FoldSetup -> TcoExpr -> Maybe ExprResult
emitFoldGenericArray translate context@{ codegenStateRef, modNameStr } setup arrArg =
  let
    requestedElement = case scalarArrayElement context arrArg of
      Just t -> Just t
      Nothing -> setup.elemExprTy >>= scalarGoTypeOf context
    rArrRaw = translate (childContext context Nothing) setup.rInit.nextId arrArg
    rArr = case requestedElement, rArrRaw.expr of
      Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
      _, _ -> rArrRaw
    effectiveRequestedElement = case requestedElement of
      Just t -> Just t
      Nothing | rArr.exprType == TypeValue -> case typedRecordArrayElement context arrArg of
        Just t -> Just t
        Nothing -> setup.elemExprTy >>= typedRecordGoTypeOf context
      Nothing -> Nothing
    suffix = show rArr.nextId
    arrValName = "arr_val_fl_" <> suffix
    arrGoName = "arr_go_fl_" <> suffix
    resGoName = "res_go_fl_" <> suffix
    accSnapName = "acc_fl_" <> suffix
    vName = "v_fl_" <> suffix
    elemVar = "elem_fl_" <> suffix
    source = borrowedArraySourceWith (recordUnboxerFor context) effectiveRequestedElement arrValName arrGoName rArr.exprType
    elemType = source.elementType
    inputType = fromMaybe elemType effectiveRequestedElement
    accTy = setup.initTy
    needsElemCoerce = elemType /= inputType
    elemBindName = if needsElemCoerce then elemVar else vName
    Tuple accIdent accLvl = setup.accParam
    Tuple elemIdent elemLvl = setup.elemParam
    -- Escaping closures must capture this iteration's immutable accumulator snapshot,
    -- never the outer mutable loop variable overwritten on the next iteration.
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
      { mbExpectedGoType = if isSafePointerAdt context setup.expectedAccGoType accTy || isNativeArrayTy accTy then Just accTy else Nothing
      }
    rBody = translate bodyCtx (rArr.nextId + 1) setup.cbBody
  in
    if not (isCompatibleAcc context setup.expectedAccGoType accTy rBody.exprType) then Nothing
    else
      let
        nextAccExpr = coerceNextAcc context accTy rBody.expr rBody.exprType
        accSnapStmts =
          [ GoAssign accSnapName (GoVar resGoName)
          , GoMutate "_" (GoVar accSnapName)
          ]
        elemBindStmts = if needsElemCoerce then
          [ GoAssign elemVar (coerceGoExpr codegenStateRef modNameStr (GoVar vName) elemType inputType)
          , GoMutate "_" (GoVar elemVar)
          ]
        else
          [ GoMutate "_" (GoVar vName) ]
        loopStmts = accSnapStmts <> elemBindStmts <> flattenStmts rBody.stmts <> [ GoMutate resGoName nextAccExpr ]
        isScalarAcc = case accTy of
          TypeInt64 -> true
          TypeFloat64 -> true
          TypeBool -> true
          TypeString -> true
          TypeUint32 -> true
          _ -> false
        mbAssocPar =
          ExplainRouting.reportFoldOp context accTy setup.cbBody $
            if accTy == TypeInt64 then AutoPar.analyzeAssocIntFold context setup.accParam setup.cbBody
            else Nothing
        mkParFoldStmt assoc target elemReadStmts bodyStmts nextAcc =
          let
            loName = "__par_lo_" <> suffix
            hiName = "__par_hi_" <> suffix
            seedName = "__par_seed_" <> suffix
            accLocal = "__par_acc_" <> suffix
            idxName = "__par_i_" <> suffix
            parInner =
              [ GoAssign accSnapName (GoVar accLocal)
              , GoMutate "_" (GoVar accSnapName)
              ]
              <> elemReadStmts idxName
              <> bodyStmts
              <> [ GoMutate accLocal nextAcc ]
          in
            GoMutate resGoName $ GoCall (GoSelector (GoVar "gopurs_runtime") "ParFoldInt64")
              [ GoCall (GoVar "len") [ rawGo target ]
              , GoInt assoc.par.minLen
              , GoString assoc.op.opName
              , GoVar resGoName
              , GoCall (GoVar "int64") [ GoInt assoc.op.identity ]
              , rawGo assoc.op.combineFn
              , GoFuncLit
                  [ Tuple loName TypeInt64, Tuple hiName TypeInt64, Tuple seedName TypeInt64 ]
                  [ GoAssign accLocal (GoVar seedName)
                  , GoForRange (idxName <> " := " <> loName <> "; " <> idxName <> " < " <> hiName <> "; " <> idxName <> "++") parInner
                  ]
                  (GoVar accLocal)
                  TypeInt64
              ]
        iifeBodyStmts =
          if rArr.exprType == TypeValue && effectiveRequestedElement == Just TypeInt64 && not needsElemCoerce && isScalarAcc then
            let
              rBody8 = translate bodyCtx rBody.nextId setup.cbBody
              nextAcc8 = coerceNextAcc context accTy rBody8.expr rBody8.exprType
              u8SliceName = arrGoName <> "_u8"
              u8OkName = arrGoName <> "_ok8"
              v8Name = vName <> "_u8"
              loopStmts8 = accSnapStmts
                <> [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v8Name ]), GoMutate "_" (GoVar vName) ]
                <> flattenStmts rBody8.stmts
                <> [ GoMutate resGoName nextAcc8 ]
              arm8 = case mbAssocPar of
                Nothing ->
                  [ GoForRange ("_, " <> v8Name <> " := range " <> u8SliceName) loopStmts8 ]
                Just assoc ->
                  [ mkParFoldStmt assoc u8SliceName
                      (\idx -> [ GoAssign vName (GoCall (GoVar "int64") [ GoIndex (GoVar u8SliceName) (GoVar idx) ]), GoMutate "_" (GoVar vName) ])
                      (flattenStmts rBody8.stmts)
                      nextAcc8
                  ]
              rBody32 = translate bodyCtx rBody8.nextId setup.cbBody
              nextAcc32 = coerceNextAcc context accTy rBody32.expr rBody32.exprType
              i32SliceName = arrGoName <> "_i32"
              i32OkName = arrGoName <> "_ok32"
              v32Name = vName <> "_i32"
              loopStmts32 = accSnapStmts
                <> [ GoAssign vName (GoCall (GoVar "int64") [ GoVar v32Name ]), GoMutate "_" (GoVar vName) ]
                <> flattenStmts rBody32.stmts
                <> [ GoMutate resGoName nextAcc32 ]
              arm32 = case mbAssocPar of
                Nothing ->
                  [ GoForRange ("_, " <> v32Name <> " := range " <> i32SliceName) loopStmts32 ]
                Just assoc ->
                  [ mkParFoldStmt assoc i32SliceName
                      (\idx -> [ GoAssign vName (GoCall (GoVar "int64") [ GoIndex (GoVar i32SliceName) (GoVar idx) ]), GoMutate "_" (GoVar vName) ])
                      (flattenStmts rBody32.stmts)
                      nextAcc32
                  ]
              armFallback = case mbAssocPar of
                Nothing ->
                  [ source.assignment
                  , GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
                  ]
                Just assoc ->
                  [ source.assignment
                  , mkParFoldStmt assoc source.target
                      (\idx -> [ GoAssign vName (GoIndex (GoVar source.target) (GoVar idx)) ] <> elemBindStmts)
                      (flattenStmts rBody.stmts)
                      nextAccExpr
                  ]
            in
              { stmts:
                  [ GoAssign arrValName rArr.expr
                  , GoMutate "_" (GoVar arrValName)
                  , GoAssign resGoName setup.initExpr
                  , GoIfElse (rawGo (u8SliceName <> ", " <> u8OkName <> " := gopurs_runtime.BorrowByteSlice(" <> arrValName <> "); " <> u8OkName))
                      arm8
                      [ GoIfElse (rawGo (i32SliceName <> ", " <> i32OkName <> " := gopurs_runtime.BorrowInt32Slice(" <> arrValName <> "); " <> i32OkName))
                          arm32
                          armFallback
                      ]
                  ]
              , nextId: rBody32.nextId
              }
          else
            let
              foldLoopStmt = case mbAssocPar of
                Nothing ->
                  GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
                Just assoc ->
                  mkParFoldStmt assoc source.target
                    (\idx -> [ GoAssign vName (GoIndex (GoVar source.target) (GoVar idx)) ] <> elemBindStmts)
                    (flattenStmts rBody.stmts)
                    nextAccExpr
            in
              { stmts:
                  [ GoAssign arrValName rArr.expr
                  , GoMutate "_" (GoVar arrValName)
                  , GoAssign resGoName setup.initExpr
                  , source.assignment
                  , foldLoopStmt
                  ]
              , nextId: rBody.nextId
              }
        foldExpr = GoCall (GoFuncLit [] iifeBodyStmts.stmts (GoVar resGoName) accTy) []
      in
        Just
          { stmts: setup.rInit.stmts <> rArr.stmts
          , expr: foldExpr
          , exprType: accTy
          , nextId: iifeBodyStmts.nextId
          }

matchArrayRange :: TcoExpr -> Maybe { lo :: TcoExpr, hi :: TcoExpr }
matchArrayRange expr =
  let
    isRangeVar fn = case unwrapTcoExpr fn of
      Var (Qualified (Just (ModuleName "Data.Array")) (Ident n)) -> n == "range" || n == "rangeImpl"
      _ -> false
  in case unwrapTcoExpr expr of
    UncurriedApp fn [ lo, hi ] | isRangeVar fn -> Just { lo, hi }
    App _ _ ->
      let Tuple sFn sArgs = collectGoSpine expr
      in case getGoSpineArgs sArgs of
        [ lo, hi ] | isRangeVar sFn -> Just { lo, hi }
        _ -> Nothing
    _ -> Nothing

emitFoldArrayRange :: TranslateExpr -> ExprContext -> FoldSetup -> { lo :: TcoExpr, hi :: TcoExpr } -> Maybe ExprResult
emitFoldArrayRange translate context@{ codegenStateRef, modNameStr } setup { lo, hi } =
  let
    rLo = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) setup.rInit.nextId lo
    rHi = translate ((childContext context Nothing) { mbExpectedGoType = Just TypeInt64 }) rLo.nextId hi
    loExpr = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
    hiExpr = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
    sfx = show rHi.nextId
    loName = "rf_lo_" <> sfx
    hiName = "rf_hi_" <> sfx
    stepName = "rf_step_" <> sfx
    lenName = "rf_len_" <> sfx
    resName = "rf_res_" <> sfx
    accSnap = "rf_acc_" <> sfx
    iName = "rf_i_" <> sfx
    vName = "rf_v_" <> sfx
    Tuple accId accLvl = setup.accParam
    Tuple elemId elemLvl = setup.elemParam
    accTy = setup.initTy
    bodyBound =
      Map.insert (localId elemId elemLvl) { name: vName, goType: TypeInt64 }
        (Map.insert (localId accId accLvl) { name: accSnap, goType: accTy } context.bound)
    bodyCtx = (childContext (context { bound = bodyBound }) setup.seedExprTy)
      { mbExpectedGoType = if accTy == TypeValue then Nothing else Just accTy }
    rBody = translate bodyCtx (rHi.nextId + 1) setup.cbBody
    compatible = case accTy of
      TypeValue -> true
      TypeInt64 -> rBody.exprType == TypeInt64 || rBody.exprType == TypeValue
      TypeFloat64 -> rBody.exprType == TypeFloat64 || rBody.exprType == TypeValue
      TypeBool -> rBody.exprType == TypeBool || rBody.exprType == TypeValue
      TypeString -> rBody.exprType == TypeString || rBody.exprType == TypeValue
      TypeRecord _ -> rBody.exprType == accTy || rBody.exprType == TypeValue
      _ -> rBody.exprType == accTy
  in if not compatible then Nothing
     else
       let
         nextAccExpr =
           if accTy == TypeValue then boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
           else coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
         seqLoopStmts =
           [ GoAssign accSnap (GoVar resName)
           , GoMutate "_" (GoVar accSnap)
           , GoAssign vName (rawGo (loName <> " + " <> iName <> "*" <> stepName))
           , GoMutate "_" (GoVar vName)
           ] <> flattenStmts rBody.stmts <> [ GoMutate resName nextAccExpr ]
         seqLoop = GoForRange (iName <> " := int64(0); " <> iName <> " < " <> lenName <> "; " <> iName <> "++") seqLoopStmts

         mbScalarPar =
           if accTy == TypeInt64 then
             ExplainRouting.reportFoldOp context accTy setup.cbBody (AutoPar.analyzeAssocIntFold context setup.accParam setup.cbBody)
           else Nothing

         mbRecPar = case mbScalarPar of
           Just _ -> Nothing
           Nothing -> AutoGpu.matchRecordAssocInfo context setup.accParam setup.cbBody accTy

         -- Tier-2 CPU execution (ParFoldInt64 / ParFilterChunks for flat records / 1c seq)
         cpuExecStmts = case mbScalarPar of
           Just assoc ->
             let
               pLo = "__par_lo_" <> sfx
               pHi = "__par_hi_" <> sfx
               pSeed = "__par_seed_" <> sfx
               pInner =
                 [ GoAssign accSnap (GoVar resName)
                 , GoMutate "_" (GoVar accSnap)
                 , GoAssign vName (rawGo (loName <> " + " <> iName <> "*" <> stepName))
                 , GoMutate "_" (GoVar vName)
                 ] <> flattenStmts rBody.stmts <> [ GoMutate resName nextAccExpr ]
             in
               [ GoMutate resName
                   (GoCall (GoSelector (GoVar "gopurs_runtime") "ParFoldInt64")
                     [ GoCall (GoVar "int") [ GoVar lenName ]
                     , GoInt assoc.par.minLen
                     , GoString (assoc.op.opName <> "-range")
                     , GoVar resName
                     , GoInt assoc.op.identity
                     , rawGo assoc.op.combineFn
                     , GoFuncLit [ Tuple pLo TypeInt64, Tuple pHi TypeInt64, Tuple pSeed TypeInt64 ]
                         [ GoAssign resName (GoVar pSeed)
                         , GoForRange (iName <> " := " <> pLo <> "; " <> iName <> " < " <> pHi <> "; " <> iName <> "++") pInner
                         ]
                         (GoVar resName)
                         TypeInt64
                     ])
               ]
           Nothing -> case mbRecPar of
             Just recPar ->
               let
                 pLo = "__par_lo_" <> sfx
                 pHi = "__par_hi_" <> sfx
                 pPartials = "__par_recs_" <> sfx
                 pChunk = "__par_rec_" <> sfx
                 idRec = GoRecordDict accTy (map (\f -> Tuple f.fieldName (rawGo ("int64(" <> show (AutoGpu.foldOpIdentity f.assocOp) <> ")"))) recPar.fieldOps)
                 pInner =
                   [ GoAssign accSnap (GoVar resName)
                   , GoMutate "_" (GoVar accSnap)
                   , GoAssign vName (rawGo (loName <> " + " <> iName <> "*" <> stepName))
                   , GoMutate "_" (GoVar vName)
                   ] <> flattenStmts rBody.stmts <> [ GoMutate resName nextAccExpr ]
                 combProps = map (\f ->
                   Tuple f.fieldName
                     (GoCall (rawGo (AutoGpu.foldOpGoCombine f.assocOp))
                       [ GoRecordFieldAccess (GoVar resName) f.fieldName
                       , GoRecordFieldAccess (GoVar pChunk) f.fieldName
                       ])) recPar.fieldOps
               in
                 [ GoAssign pPartials
                     (GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "ParFilterChunks") [ accTy ])
                       [ GoCall (GoVar "int") [ GoVar lenName ]
                       , GoInt recPar.par.minLen
                       , GoString "foldl-rec-range"
                       , GoFuncLit [ Tuple pLo TypeInt64, Tuple pHi TypeInt64 ]
                           [ GoAssign resName idRec
                           , GoForRange (iName <> " := " <> pLo <> "; " <> iName <> " < " <> pHi <> "; " <> iName <> "++") pInner
                           ]
                           (rawGo ("[]" <> goTypeToStr accTy <> "{" <> resName <> "}"))
                           (TypeNativeArray accTy)
                       ])
                 , GoForRange ("_, " <> pChunk <> " := range " <> pPartials)
                     [ GoMutate resName (GoRecordDict accTy combProps) ]
                 ]
             Nothing -> [ seqLoop ]

         -- Tier-3 Metal GPU wrapper (falls back cleanly to cpuExecStmts)
         gpuPlan = AutoGpu.tryPlanRangeFold context setup.accParam setup.elemParam setup.cbBody accTy
         execStmts = case gpuPlan of
           Nothing -> cpuExecStmts
           Just gp ->
             let
               outVar = "__gpu_fr_" <> sfx
               paramsExpr = AutoGpu.emitGpuParamsBytes gp.scalars
               Tuple initSliceExpr (Tuple opsSliceExpr unpackStmt) = case gp.foldKind, gp.outRec of
                 AutoGpu.ScalarFold op, _ ->
                   Tuple (rawGo ("[]int64{" <> resName <> "}"))
                     (Tuple (rawGo ("[]byte{" <> show (AutoGpu.foldOpTagByte op) <> "}"))
                       (GoMutate resName (GoIndex (GoVar outVar) (GoInt 0))))
                 AutoGpu.RecordFieldsFold fOps, Just { recType } ->
                   let
                     inits = map (\f -> GoRecordFieldAccess (GoVar resName) f.fieldName) fOps
                     tags = String.joinWith ", " (map (\f -> show (AutoGpu.foldOpTagByte f.assocOp)) fOps)
                     props = Array.mapWithIndex (\idx f -> Tuple f.fieldName (GoIndex (GoVar outVar) (GoInt idx))) fOps
                     initSlice = GoCall (rawGo "func(vs ...int64) []int64 { return vs }") inits
                   in
                     Tuple initSlice
                       (Tuple (rawGo ("[]byte{" <> tags <> "}"))
                         (GoMutate resName (GoRecordDict recType props)))
                 _, _ ->
                   Tuple (rawGo "nil") (Tuple (rawGo "nil") (rawGo ""))
             in
               [ rawGo ("var " <> outVar <> " []int64")
               , GoIfElse (GoBinOp ">=" (GoCall (GoVar "int") [ GoVar lenName ]) (GoInt gp.minLen))
                   [ GoMutate outVar
                       (GoCall (GoSelector (GoVar "gopurs_runtime") "GpuTryFoldRange")
                         [ GoString gp.kernelId
                         , GoString gp.wgsl
                         , rawGo ("uint32(" <> show gp.wgSize <> ")")
                         , GoVar loName
                         , GoVar stepName
                         , GoCall (GoVar "int") [ GoVar lenName ]
                         , paramsExpr
                         , rawGo "nil"
                         , initSliceExpr
                         , opsSliceExpr
                         ])
                   ] []
               , GoIfElse (rawGo (outVar <> " != nil"))
                   [ unpackStmt ]
                   cpuExecStmts
               ]

         iifeBody =
           [ GoAssign loName loExpr
           , GoAssign hiName hiExpr
           , GoAssign stepName (rawGo "int64(1)")
           , GoAssign lenName (rawGo (hiName <> " - " <> loName <> " + 1"))
           , GoIfElse (rawGo (loName <> " > " <> hiName))
               [ GoMutate stepName (rawGo "int64(-1)")
               , GoMutate lenName (rawGo (loName <> " - " <> hiName <> " + 1"))
               ] []
           , GoAssign resName setup.initExpr
           ] <> execStmts
         foldExpr = GoCall (GoFuncLit [] iifeBody (GoVar resName) accTy) []
       in
         Just
           { stmts: setup.rInit.stmts <> rLo.stmts <> rHi.stmts
           , expr: foldExpr
           , exprType: accTy
           , nextId: rBody.nextId + 1
           }

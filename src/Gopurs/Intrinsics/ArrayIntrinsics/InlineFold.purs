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
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, structPointer, structTypeName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Literal(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Common (isNullaryPointerAdtSeed, isWholePointerAdt, recordUnboxerFor, scalarArrayElement, scalarGoTypeOf, typedRecordArrayElement, typedRecordGoTypeOf, unwrapTcoExprExpr)

emitInlineFoldLambda :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> Maybe ExprResult
emitInlineFoldLambda translate context@{ metadata, codegenStateRef, modNameStr } nextId args = do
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
  let
    matchToCharArray expr =
      let Tuple h spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ sArg ] -> case qualifiedTarget h of
          Just { mbMod: Just (ModuleName "Data.String.CodeUnits"), name: "toCharArray" } -> Just sArg
          _ -> Nothing
        _ -> Nothing
    matchArrayReverse expr =
      let Tuple h spine = collectGoSpine expr
      in case getGoSpineArgs spine of
        [ xs ] -> case qualifiedTarget h of
          Just { mbMod: Just (ModuleName "Data.Array"), name: "reverse" } -> Just xs
          _ -> Nothing
        _ -> Nothing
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
    matchMapToUnfoldable expr =
      if Map.member "Data_Map_Internal.Node" metadata.ctorTypes
        || Map.member "Data_Map_Internal.Leaf" metadata.ctorTypes
      then Nothing
      else
        let
          Tuple h spine = collectGoSpine expr
          mbElemGoTy = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) elemExprTy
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
    matchArrayZip expr =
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
    extractTwoArgLambda fArg = case unwrapTcoExpr fArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ a, b ] -> Just { a, b, body: grouped.body }
          _ -> Nothing
      UncurriedAbs [ a, b ] body -> Just { a, b, body }
      _ -> Nothing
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
    expectedAccGoType = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) seedExprTy
    isSafePointerAdt ty = case ty of
      TypeStructPointer ptr ->
        isWholePointerAdt metadata.pointerAdtPaths ptr
          && (expectedAccGoType == Nothing || expectedAccGoType == Just ty)
      _ -> false
    isArrayLitSeed = case unwrapTcoExpr seedArg of
      Lit (LitArray _) -> true
      _ -> false
    seedGoHint = case foldInitHint of
      Just _ -> foldInitHint
      Nothing -> case expectedAccGoType of
        Just ty | isSafePointerAdt ty -> Just ty
        Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
        Just _ -> Nothing
        Nothing -> case context.mbExpectedGoType of
          Just ty | isSafePointerAdt ty -> Just ty
          Just ty@(TypeNativeArray _) | isArrayLitSeed -> Just ty
          _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = seedGoHint }) nextId effectiveSeed
    Tuple initTy initExpr = case rInit.exprType of
      TypeStructPointer _ | not (isSafePointerAdt rInit.exprType) ->
        Tuple TypeValue (boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType)
      TypeValue -> case seedGoHint of
        Just ptrTy@(TypeStructPointer ptr)
          | isSafePointerAdt ptrTy
            && (Array.all (_ == TypeValue) ptr.typeArgs
                || isNullaryPointerAdtSeed metadata.pointerAdtPaths metadata.ctorTypes modNameStr ptr seedArg) ->
            Tuple ptrTy (coerceGoExpr codegenStateRef modNameStr rInit.expr TypeValue ptrTy)
        _ -> Tuple rInit.exprType rInit.expr
      _ -> Tuple rInit.exprType rInit.expr
    isNativeArrayTy = case _ of
      TypeNativeArray _ -> true
      _ -> false
    isUnboxedAcc = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      TypeString -> true
      TypeRecord _ -> true
      TypeNativeArray _ -> true
      ty@(TypeStructPointer ptr) -> isSafePointerAdt ty && Array.all (_ == TypeValue) ptr.typeArgs
      TypeStructValue _ _ -> true
      _ -> false
  case matchToCharArray arrArg of
    Just sArg ->
      let
        rS = translate (childContext context (Just String)) rInit.nextId sArg
        sStr = coerceGoExpr codegenStateRef modNameStr rS.expr rS.exprType TypeString
        suffix = show rS.nextId
        sVar = "str_fl_" <> suffix
        resGoName = "res_go_fl_" <> suffix
        accSnapName = "acc_fl_" <> suffix
        vName = "v_fl_" <> suffix
        c2Name = "c2_fl_" <> suffix
        has2Name = "has2_fl_" <> suffix
        szName = "sz_fl_" <> suffix
        accTy = initTy
        Tuple accIdent accLvl = accParam
        Tuple elemIdent elemLvl = elemParam
        bodyBound =
          Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
            (Map.insert (localId elemIdent elemLvl) { name: vName, goType: TypeString } context.bound)
        bodyCtx = (childContext (context { bound = bodyBound }) seedExprTy)
          { mbExpectedGoType = if isSafePointerAdt accTy then Just accTy else Nothing
          }
        rBody = translate bodyCtx (rS.nextId + 1) cbBody
        compatibleAcc =
          accTy == rBody.exprType
          || accTy == TypeValue
          || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
      in if not compatibleAcc then Nothing
      else
        let
          nextAccExpr = if accTy == TypeValue then
            boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
          else
            coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
          stepStmts =
            [ GoAssign accSnapName (GoVar resGoName)
            , GoMutate "_" (GoVar accSnapName)
            , GoMutate "_" (GoVar vName)
            ]
            <> flattenStmts rBody.stmts
            <> [ GoMutate resGoName nextAccExpr ]
          iifeBodyStmts =
            [ GoAssign sVar sStr
            , GoAssign resGoName initExpr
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
            { stmts: rInit.stmts <> rS.stmts
            , expr: foldExpr
            , exprType: accTy
            , nextId: rBody.nextId
            }
    Nothing -> case matchArrayReverse arrArg of
      Just innerXs ->
        let
          requestedElement = scalarArrayElement context innerXs
          rArrRaw = translate (childContext context Nothing) rInit.nextId innerXs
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
          accTy = initTy
          needsElemCoerce = elemType /= inputType
          elemBindName = if needsElemCoerce then elemVar else vName
          Tuple accIdent accLvl = accParam
          Tuple elemIdent elemLvl = elemParam
          bodyBound =
            Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
              (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
          bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
            { mbExpectedGoType = if isSafePointerAdt accTy then Just accTy else Nothing
            }
          rBody = translate bodyCtx (rArr.nextId + 1) cbBody
          compatibleAcc =
            accTy == rBody.exprType
            || accTy == TypeValue
            || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
        in
          if not compatibleAcc then Nothing
          else
            let
              nextAccExpr = if accTy == TypeValue then
                boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
              else
                coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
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
                , GoAssign resGoName initExpr
                , source.assignment
                , GoForRange (idxName <> " := len(" <> source.target <> ") - 1; " <> idxName <> " >= 0; " <> idxName <> "--") loopStmts
                ]
              foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
            in
              Just
                { stmts: rInit.stmts <> rArr.stmts
                , expr: foldExpr
                , exprType: accTy
                , nextId: rBody.nextId
                }
      Nothing -> case matchMapWithIndex arrArg of
        Just mwi ->
          let
            requestedElement = scalarArrayElement context mwi.innerXs
            rArrRaw = translate (childContext context Nothing) rInit.nextId mwi.innerXs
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
            accTy = initTy
            Tuple accIdent accLvl = accParam
            Tuple elemIdent elemLvl = elemParam
            bodyBound =
              Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                (Map.insert (localId elemIdent elemLvl) { name: mappedVar, goType: rMap.exprType } context.bound)
            bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
              { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
              }
            rBody = translate bodyCtx rMap.nextId cbBody
            compatibleAcc =
              accTy == rBody.exprType
              || accTy == TypeValue
              || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
          in
            if not compatibleAcc then Nothing
            else
              let
                nextAccExpr = if accTy == TypeValue then
                  boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                else
                  coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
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
                  , GoAssign resGoName initExpr
                  , source.assignment
                  , GoForRange (irawName <> ", " <> rawVName <> " := range " <> source.target) loopStmts
                  ]
                foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
              in
                Just
                  { stmts: rInit.stmts <> rArr.stmts
                  , expr: foldExpr
                  , exprType: accTy
                  , nextId: rBody.nextId
                  }
        Nothing -> case matchMapToUnfoldable arrArg of
          Just { mArg, elemGoTy }
            | Just tupleInfo <-
                ( case elemGoTy of
                    TypeStructPointer ptr
                      | ptr.structName == "Constructor_Data_Tuple_Tuple"
                      , [ kTy, vTy ] <- ptr.typeArgs -> Just { kTy, vTy, isValue: false, goTy: elemGoTy }
                    TypeStructValue "Data.Tuple.Tuple" [ kTy, vTy ] ->
                      Just { kTy, vTy, isValue: true, goTy: elemGoTy }
                    _ -> Nothing
                ) ->
              let
                rMap = translate (childContext context Nothing) rInit.nextId mArg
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
                itemsSetup = case kTy of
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
                kExpr = case kTy of
                  TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Key"
                  TypeString -> GoSelector (GoVar itName) "Key"
                  _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Key") TypeValue kTy
                vExpr = case kTy of
                  TypeInt64 | isTypedVal -> GoSelector (GoVar itName) "Val"
                  TypeString | isTypedVal -> GoSelector (GoVar itName) "Val"
                  _ -> coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar itName) "Val") TypeValue vTy
                accTy = initTy
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                bodyBound =
                  Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                    (Map.insert (localId elemIdent elemLvl) { name: vName, goType: tupleInfo.goTy } context.bound)
                bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                  { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                  }
                rBody = translate bodyCtx (rMap.nextId + 1) cbBody
                compatibleAcc =
                  accTy == rBody.exprType
                  || accTy == TypeValue
                  || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
              in
                if not compatibleAcc then Nothing
                else
                  let
                    nextAccExpr = if accTy == TypeValue then
                      boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                    else
                      coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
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
                      , GoAssign resGoName initExpr
                      ]
                      <> mainBodyStmts
                    foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                  in
                    Just
                      { stmts: rInit.stmts <> rMap.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
          _ -> case matchArrayZip arrArg of
            Just zipInfo ->
              let
                reqA0 = scalarArrayElement context zipInfo.xs
                reqB0 = scalarArrayElement context zipInfo.ys
                rARaw = translate (childContext context Nothing) rInit.nextId zipInfo.xs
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
                elemTyA = sourceA.elementType
                elemTyB = sourceB.elementType
                inTyA = fromMaybe elemTyA reqA
                inTyB = fromMaybe elemTyB reqB
                accTy = initTy
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                aExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceA.target <> "[" <> iName <> "]")) elemTyA inTyA
                bExpr = coerceGoExpr codegenStateRef modNameStr (rawGo (sourceB.target <> "[" <> iName <> "]")) elemTyB inTyB
              in case zipInfo.mbLam of
                Just lam ->
                  let
                    Tuple aIdent aLvl = lam.a
                    Tuple bIdent bLvl = lam.b
                    lamBound =
                      Map.insert (localId aIdent aLvl) { name: aVar, goType: inTyA }
                        (Map.insert (localId bIdent bLvl) { name: bVar, goType: inTyB } context.bound)
                    rZip = translate (childContext (context { bound = lamBound }) Nothing) (rB.nextId + 1) lam.body
                    bodyBound =
                      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: rZip.exprType } context.bound)
                    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                      { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                      }
                    rBody = translate bodyCtx rZip.nextId cbBody
                    compatibleAcc =
                      accTy == rBody.exprType
                      || accTy == TypeValue
                      || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
                  in if not compatibleAcc then Nothing
                  else
                    let
                      nextAccExpr = if accTy == TypeValue then
                        boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                      else
                        coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                      loopStmts =
                        [ GoAssign accSnapName (GoVar resGoName)
                        , GoMutate "_" (GoVar accSnapName)
                        , GoAssign aVar aExpr
                        , GoMutate "_" (GoVar aVar)
                        , GoAssign bVar bExpr
                        , GoMutate "_" (GoVar bVar)
                        ]
                        <> flattenStmts rZip.stmts
                        <> [ GoAssign vName rZip.expr
                           , GoMutate "_" (GoVar vName)
                           ]
                        <> flattenStmts rBody.stmts
                        <> [ GoMutate resGoName nextAccExpr ]
                      iifeBodyStmts =
                        [ GoAssign arrValA rA.expr
                        , GoMutate "_" (GoVar arrValA)
                        , GoAssign arrValB rB.expr
                        , GoMutate "_" (GoVar arrValB)
                        , GoAssign resGoName initExpr
                        , sourceA.assignment
                        , sourceB.assignment
                        , GoAssign nName (rawGo ("len(" <> sourceA.target <> ")"))
                        , GoIfElse (rawGo ("len(" <> sourceB.target <> ") < " <> nName))
                            [ GoMutate nName (rawGo ("len(" <> sourceB.target <> ")")) ] []
                        , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopStmts
                        ]
                      foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                    in Just
                      { stmts: rInit.stmts <> rA.stmts <> rB.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
                Nothing ->
                  let
                    mbElemGo = map (exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr) elemExprTy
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
                        { t0: inTyA, t1: inTyB, isValue: false, goTy: mkTuplePtr inTyA inTyB }
                    kVal = coerceGoExpr codegenStateRef modNameStr aExpr inTyA tupleSpec.t0
                    vVal = coerceGoExpr codegenStateRef modNameStr bExpr inTyB tupleSpec.t1
                    bodyBound =
                      Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                        (Map.insert (localId elemIdent elemLvl) { name: vName, goType: tupleSpec.goTy } context.bound)
                    bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                      { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                      }
                    rBody = translate bodyCtx (rB.nextId + 1) cbBody
                    compatibleAcc =
                      accTy == rBody.exprType
                      || accTy == TypeValue
                      || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
                  in if not compatibleAcc then Nothing
                  else
                    let
                      nextAccExpr = if accTy == TypeValue then
                        boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                      else
                        coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
                      elemBindStmts =
                        if tupleSpec.isValue then
                          [ GoAssign vName (GoStructValue "Data.Tuple.Tuple" [ tupleSpec.t0, tupleSpec.t1 ] [ kVal, vVal ])
                          , GoMutate "_" (GoVar vName)
                          ]
                        else
                          let tupleStructStr = structTypeName "Constructor_Data_Tuple_Tuple" [ tupleSpec.t0, tupleSpec.t1 ]
                          in
                            [ rawGo ("var " <> tupName <> " " <> tupleStructStr)
                            , rawGo (tupName <> ".Rc = 1")
                            , GoMutate (tupName <> ".V0") kVal
                            , GoMutate (tupName <> ".V1") vVal
                            , GoAssign vName (rawGo ("&" <> tupName))
                            , GoMutate "_" (GoVar vName)
                            ]
                      loopStmts =
                        [ GoAssign accSnapName (GoVar resGoName)
                        , GoMutate "_" (GoVar accSnapName)
                        ]
                        <> elemBindStmts
                        <> flattenStmts rBody.stmts
                        <> [ GoMutate resGoName nextAccExpr ]
                      iifeBodyStmts =
                        [ GoAssign arrValA rA.expr
                        , GoMutate "_" (GoVar arrValA)
                        , GoAssign arrValB rB.expr
                        , GoMutate "_" (GoVar arrValB)
                        , GoAssign resGoName initExpr
                        , sourceA.assignment
                        , sourceB.assignment
                        , GoAssign nName (rawGo ("len(" <> sourceA.target <> ")"))
                        , GoIfElse (rawGo ("len(" <> sourceB.target <> ") < " <> nName))
                            [ GoMutate nName (rawGo ("len(" <> sourceB.target <> ")")) ] []
                        , GoForRange (iName <> " := 0; " <> iName <> " < " <> nName <> "; " <> iName <> "++") loopStmts
                        ]
                      foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                    in Just
                      { stmts: rInit.stmts <> rA.stmts <> rB.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }
            Nothing ->
              let
                requestedElement = case scalarArrayElement context arrArg of
                  Just t -> Just t
                  Nothing -> elemExprTy >>= scalarGoTypeOf context
                rArrRaw = translate (childContext context Nothing) rInit.nextId arrArg
                rArr = case requestedElement, rArrRaw.expr of
                  Just TypeInt64, GoUnboxIntArray src -> rArrRaw { expr = src, exprType = TypeValue }
                  _, _ -> rArrRaw
                effectiveRequestedElement = case requestedElement of
                  Just t -> Just t
                  Nothing | rArr.exprType == TypeValue -> case typedRecordArrayElement context arrArg of
                    Just t -> Just t
                    Nothing -> elemExprTy >>= typedRecordGoTypeOf context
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
                accTy = initTy
                needsElemCoerce = elemType /= inputType
                elemBindName = if needsElemCoerce then elemVar else vName
                Tuple accIdent accLvl = accParam
                Tuple elemIdent elemLvl = elemParam
                -- Escaping closures must capture this iteration's immutable accumulator snapshot,
                -- never the outer mutable loop variable overwritten on the next iteration.
                bodyBound =
                  Map.insert (localId accIdent accLvl) { name: accSnapName, goType: accTy }
                    (Map.insert (localId elemIdent elemLvl) { name: elemBindName, goType: inputType } context.bound)
                bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
                  { mbExpectedGoType = if isSafePointerAdt accTy || isNativeArrayTy accTy then Just accTy else Nothing
                  }
                rBody = translate bodyCtx (rArr.nextId + 1) cbBody
                compatibleAcc =
                  accTy == rBody.exprType
                  || accTy == TypeValue
                  || (isUnboxedAcc accTy && rBody.exprType == TypeValue)
              in
                if not compatibleAcc then Nothing
                else
                  let
                    nextAccExpr = if accTy == TypeValue then
                      boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType
                    else
                      coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accTy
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
                    iifeBodyStmts =
                      [ GoAssign arrValName rArr.expr
                      , GoMutate "_" (GoVar arrValName)
                      , GoAssign resGoName initExpr
                      , source.assignment
                      , GoForRange ("_, " <> vName <> " := range " <> source.target) loopStmts
                      ]
                    foldExpr = GoCall (GoFuncLit [] iifeBodyStmts (GoVar resGoName) accTy) []
                  in
                    Just
                      { stmts: rInit.stmts <> rArr.stmts
                      , expr: foldExpr
                      , exprType: accTy
                      , nextId: rBody.nextId
                      }

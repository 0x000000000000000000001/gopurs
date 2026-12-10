module Gopurs.Intrinsics.ObjectOps
  ( emit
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
import Gopurs.Opt.Fusion.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level)

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitLookup translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitSize translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitUnion translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitFromFoldable translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitMapFilter translate context nextId fn args of
            Just r -> Just r
            Nothing -> emitFold translate context nextId fn args

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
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

-- ---- 1. Foreign.Object._lookup / lookup ----

emitLookup :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitLookup translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple keyArg objArg <- case args of
    [ nothingArg, justArg, k, m ]
      | named "Foreign.Object" "_lookup" fn && isCanonicalNothing nothingArg && isCanonicalJust justArg ->
        Just (Tuple k m)
    [ k, m ] | namedPrefix "Foreign.Object" "lookup" fn ->
      Just (Tuple k m)
    _ -> Nothing
  let
    rk = translate (childContext context (Just String)) nextId keyArg
    rm = translate (childContext context Nothing) rk.nextId objArg
    kStr = coerceGoExpr codegenStateRef modNameStr rk.expr rk.exprType TypeString
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
    maybeStructTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    lookupCall = GoCall (GoFuncBlock [ Tuple "_m" TypeValue, Tuple "_k" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ObjectLookup(_m, _k)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
      ] maybeStructTy) [ mBox, kStr ]
  pure
    { stmts: rk.stmts <> rm.stmts
    , expr: lookupCall
    , exprType: maybeStructTy
    , nextId: rm.nextId
    }

-- ---- 2. Foreign.Object.size ----

emitSize :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitSize translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Foreign.Object" "size" fn)
  objArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    rm = translate (childContext context Nothing) nextId objArg
    mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
  pure
    { stmts: rm.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectSize") [ mBox ]
    , exprType: TypeInt64
    , nextId: rm.nextId
    }

-- ---- 3. Foreign.Object.union ----

emitUnion :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUnion translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Foreign.Object" "union" fn)
  Tuple m1Arg m2Arg <- case args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
  let
    r1 = translate (childContext context Nothing) nextId m1Arg
    r2 = translate (childContext context Nothing) r1.nextId m2Arg
    b1 = boxGoExpr codegenStateRef modNameStr r1.expr r1.exprType
    b2 = boxGoExpr codegenStateRef modNameStr r2.expr r2.exprType
  pure
    { stmts: r1.stmts <> r2.stmts
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectUnion") [ b1, b2 ]
    , exprType: TypeValue
    , nextId: r2.nextId
    }

-- ---- 4. Foreign.Object.fromFoldable on Array (Tuple String a) ----

isArrayOfTuple :: ExprType -> Boolean
isArrayOfTuple = case _ of
  Array (ADT _ [ "Data", "Tuple", "Tuple" ] [ String, _ ]) -> true
  Array (ADT _ [ "Data", "Tuple", "Tuple" ] _) -> true
  _ -> false

emitFromFoldable :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromFoldable translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (namedPrefix "Foreign.Object" "fromFoldable" fn)
  arrArg <- case args of
    [ dict, xs ] | named "Data.Foldable" "foldableArray" dict -> Just xs
    [ xs ] | isArrayOfTuple (getExprType xs) -> Just xs
    _ -> Nothing
  let
    rArr = translate (childContext context Nothing) nextId arrArg
    suffix = show rArr.nextId
    srcVar = "objFromArr_src_" <> suffix
    dstVar = "objFromArr_dst_" <> suffix
    itemVar = "objFromArr_item_" <> suffix
    tupVar = "objFromArr_tup_" <> suffix
    body = case rArr.exprType of
      TypeNativeArray (TypeStructPointer { fullPath, typeArgs }) ->
        let
          kExpr = case Array.index typeArgs 0 of
            Just TypeString -> GoSelector (GoVar itemVar) "V0"
            _ -> GoCall (GoSelector (GoSelector (GoVar itemVar) "V0") "StrVal") []
          _ = fullPath
        in
          case Array.index typeArgs 1 of
            Just TypeInt64 ->
              [ GoAssign srcVar rArr.expr
              , GoAssign dstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoCall (GoVar "len") [ GoVar srcVar ], rawGo "true" ])
              , GoForRange ("_, " <> itemVar <> " := range " <> srcVar)
                  [ GoCall (GoSelector (GoVar dstVar) "SetInt") [ kExpr, GoSelector (GoVar itemVar) "V1" ] ]
              ]
            mbValTy ->
              let
                vExpr = case mbValTy of
                  Just t -> boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar itemVar) "V1") t
                  Nothing -> GoSelector (GoVar itemVar) "V1"
                int32Hint = case mbValTy of
                  Just TypeValue -> "true"
                  Nothing -> "true"
                  _ -> "false"
              in
                [ GoAssign srcVar rArr.expr
                , GoAssign dstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoCall (GoVar "len") [ GoVar srcVar ], rawGo int32Hint ])
                , GoForRange ("_, " <> itemVar <> " := range " <> srcVar)
                    [ GoCall (GoSelector (GoVar dstVar) "Set") [ kExpr, vExpr ] ]
                ]
      _ ->
        let boxedArr = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
        in
          [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ boxedArr ])
          , GoAssign dstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoCall (GoVar "len") [ GoVar srcVar ], rawGo "true" ])
          , GoForRange ("_, " <> itemVar <> " := range " <> srcVar)
              [ GoAssign tupVar (rawGo ("(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(" <> itemVar <> ".UnsafePtr)"))
              , rawGo (dstVar <> ".Set(" <> tupVar <> ".V0.StrVal(), " <> tupVar <> ".V1)")
              ]
          ]
    ret = GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectTableVal") [ GoVar dstVar ]
  pure
    { stmts: rArr.stmts
    , expr: GoCall (GoFuncLit [] body ret TypeValue) []
    , exprType: TypeValue
    , nextId: rArr.nextId + 1
    }

-- ---- 5. Foreign.Object.{_fmapObject, _mapWithKey, mapWithKey, filterWithKey, filter} ----

data MapFilterKind = KindMapVal | KindMapKV | KindFilterKV | KindFilterVal

-- Check if an expression is a map over an Object: `_fmapObject inner f`, `_mapWithKey inner f`, or `mapWithKey f inner`.
extractObjectMap :: TcoExpr -> Maybe { needsKey :: Boolean, mapCb :: TcoExpr, innerObj :: TcoExpr }
extractObjectMap expr = case unwrapTcoExpr expr of
  UncurriedApp fn args -> matchMap fn args
  _ ->
    let Tuple fn spine = collectGoSpine expr
    in matchMap fn (getGoSpineArgs spine)
  where
  matchMap fn args = case args of
    [ m, f ] | named "Foreign.Object" "_fmapObject" fn -> Just { needsKey: false, mapCb: f, innerObj: m }
    [ m, f ] | named "Foreign.Object" "_mapWithKey" fn -> Just { needsKey: true, mapCb: f, innerObj: m }
    [ f, m ] | namedPrefix "Foreign.Object" "mapWithKey" fn -> Just { needsKey: true, mapCb: f, innerObj: m }
    _ -> Nothing

type FusedObjectMapSpec =
  { mapNeedsKey :: Boolean
  , innerObj :: TcoExpr
  , mapParamKeys :: Array String
  , mapBody :: TcoExpr
  }

type ObjectTableVars =
  { objVar :: String
  , tblVar :: String
  , keysVar :: String
  , hashesVar :: String
  , nVar :: String
  , ivVar :: String
  , vsVar :: String
  , iVar :: String
  , jVar :: String
  , mvVar :: String
  , outIntVar :: String
  , outValVar :: String
  , tdstVar :: String
  , kVar :: String
  , vVar :: String
  }

emitMapFilter :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMapFilter translate context nextId fn args = do
  { kind, cbArg, objArg } <- case args of
    [ m, f ] | named "Foreign.Object" "_fmapObject" fn -> Just { kind: KindMapVal, cbArg: f, objArg: m }
    [ m, f ] | named "Foreign.Object" "_mapWithKey" fn -> Just { kind: KindMapKV, cbArg: f, objArg: m }
    [ f, m ] | namedPrefix "Foreign.Object" "mapWithKey" fn -> Just { kind: KindMapKV, cbArg: f, objArg: m }
    [ f, m ] | namedPrefix "Foreign.Object" "filterWithKey" fn -> Just { kind: KindFilterKV, cbArg: f, objArg: m }
    [ f, m ] | namedPrefix "Foreign.Object" "filter" fn -> Just { kind: KindFilterVal, cbArg: f, objArg: m }
    _ -> Nothing
  let
    needsKey = case kind of
      KindMapKV -> true
      KindFilterKV -> true
      _ -> false
    isFilter = case kind of
      KindFilterKV -> true
      KindFilterVal -> true
      _ -> false
    expectedArity = if needsKey then 2 else 1
  { paramKeys, cbBody } <- case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
          pArr = NEA.toArray grouped.args
      in if Array.length pArr == expectedArity then
        Just { paramKeys: map (\(Tuple i l) -> localId i l) pArr, cbBody: grouped.body }
      else Nothing
    _ -> Nothing
  -- Fuse `filter[WithKey] pred (map[WithKey] f innerObj)` into a single map pass!
  let
    mbFusedMap = do
      guard isFilter
      inner <- extractObjectMap objArg
      { paramKeys: mapParamKeys, cbBody: mapBody } <- case unwrapTcoExpr inner.mapCb of
        Abs mp mb ->
          let mg = collectCurriedAbs mp mb
              mpArr = NEA.toArray mg.args
              mArity = if inner.needsKey then 2 else 1
          in if Array.length mpArr == mArity then
            Just { paramKeys: map (\(Tuple i l) -> localId i l) mpArr, cbBody: mg.body }
          else Nothing
        _ -> Nothing
      pure { mapNeedsKey: inner.needsKey, innerObj: inner.innerObj, mapParamKeys, mapBody }
  case mbFusedMap of
    Just fused -> Just (emitFusedMapFilter translate context nextId needsKey paramKeys cbBody fused)
    Nothing -> Just (emitSingleMapFilter translate context nextId kind needsKey paramKeys cbBody objArg)

emitFusedMapFilter
  :: TranslateExpr -> ExprContext -> Int -> Boolean -> Array String -> TcoExpr -> FusedObjectMapSpec -> ExprResult
emitFusedMapFilter translate context@{ codegenStateRef, modNameStr } nextId needsKey paramKeys cbBody { mapNeedsKey, innerObj, mapParamKeys, mapBody } =
  let
    rObj = translate (childContext context Nothing) nextId innerObj
    objBox = boxGoExpr codegenStateRef modNameStr rObj.expr rObj.exprType
    suffix = show rObj.nextId
    objVar = "objMF_obj_" <> suffix
    tblVar = "objMF_tbl_" <> suffix
    keysVar = "objMF_keys_" <> suffix
    hashesVar = "objMF_hashes_" <> suffix
    nVar = "objMF_n_" <> suffix
    ivVar = "objMF_iv_" <> suffix
    vsVar = "objMF_vs_" <> suffix
    iVar = "objMF_i_" <> suffix
    tdstVar = "objMF_tdst_" <> suffix
    srcVar = "objMF_src_" <> suffix
    dstVar = "objMF_dst_" <> suffix
    kVar = "objMF_k_" <> suffix
    vVar = "objMF_v_" <> suffix
    mvVar = "objMF_mv_" <> suffix
    mapBound = case mapNeedsKey, mapParamKeys of
      true, [ mk, mv ] ->
        Map.insert mk { name: kVar, goType: TypeString }
          (Map.insert mv { name: vVar, goType: TypeValue } context.bound)
      false, [ mv ] ->
        Map.insert mv { name: vVar, goType: TypeValue } context.bound
      _, _ -> context.bound
    resMap = translate (childContext (context { bound = mapBound }) Nothing) (rObj.nextId + 1) mapBody
    filterBound = case needsKey, paramKeys of
      true, [ fk, fv ] ->
        Map.insert fk { name: kVar, goType: TypeString }
          (Map.insert fv { name: mvVar, goType: resMap.exprType } context.bound)
      false, [ fv ] ->
        Map.insert fv { name: mvVar, goType: resMap.exprType } context.bound
      _, _ -> context.bound
    resPred = translate (childContext (context { bound = filterBound }) Nothing) resMap.nextId cbBody
    predBool = coerceGoExpr codegenStateRef modNameStr resPred.expr resPred.exprType TypeBool
    mapHasStmts = not (Array.null (flattenStmts resMap.stmts))
    predHasStmts = not (Array.null (flattenStmts resPred.stmts))
    mapStepVar = "objOp_mstep_" <> suffix
    predStepVar = "objOp_pstep_" <> suffix
    fusedStepDecls =
      (if mapHasStmts then
        [ GoAssign mapStepVar
            (GoFuncBlock [ Tuple kVar TypeString, Tuple vVar TypeValue ]
              ([ GoMutate "_" (GoVar kVar), GoMutate "_" (GoVar vVar) ] <> flattenStmts resMap.stmts <> [ GoReturn resMap.expr ])
              resMap.exprType)
        ]
      else [])
      <>
      (if predHasStmts then
        [ GoAssign predStepVar
            (GoFuncBlock [ Tuple kVar TypeString, Tuple mvVar resMap.exprType ]
              ([ GoMutate "_" (GoVar kVar), GoMutate "_" (GoVar mvVar) ] <> flattenStmts resPred.stmts <> [ GoReturn predBool ])
              TypeBool)
        ]
      else [])
    effMapStmts = if mapHasStmts then [] else flattenStmts resMap.stmts
    effMapExpr = if mapHasStmts then GoCall (GoVar mapStepVar) [ GoVar kVar, GoVar vVar ] else resMap.expr
    effPredStmts = if predHasStmts then [] else flattenStmts resPred.stmts
    effPredExpr = if predHasStmts then GoCall (GoVar predStepVar) [ GoVar kVar, GoVar mvVar ] else predBool
    outIsInt = resMap.exprType == TypeInt64
    outIntHint = if outIsInt || resMap.exprType == TypeValue then "true" else "false"
    addUniqueStmt = if outIsInt then
      GoCall (GoSelector (GoVar tdstVar) "AddUniqueInt")
        [ GoVar kVar, rawGo (hashesVar <> "[" <> iVar <> "]"), GoVar mvVar ]
    else
      GoCall (GoSelector (GoVar tdstVar) "AddUniqueVal")
        [ GoVar kVar, rawGo (hashesVar <> "[" <> iVar <> "]"), boxGoExpr codegenStateRef modNameStr (GoVar mvVar) resMap.exprType ]
    tblLoopCore =
      [ GoMutate "_" (GoVar kVar)
      , GoMutate "_" (GoVar vVar)
      ]
      <> effMapStmts
      <> [ GoAssign mvVar effMapExpr ]
      <> effPredStmts
      <> [ GoIfElse effPredExpr [ addUniqueStmt ] [] ]
    tblBranch =
      [ GoAssign tblVar (rawGo ("(*gopurs_runtime.ObjectTable)(" <> objVar <> ".UnsafePtr)"))
      , GoAssign keysVar (rawGo (tblVar <> ".Keys"))
      , GoAssign hashesVar (rawGo (tblVar <> ".Hashes"))
      , GoAssign nVar (rawGo ("len(" <> keysVar <> ")"))
      , GoAssign tdstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoVar nVar, rawGo outIntHint ])
      , GoIfElse (rawGo (tblVar <> ".IsInt32"))
          [ GoAssign ivVar (rawGo (tblVar <> ".IntVals"))
          , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
              ([ GoAssign kVar (rawGo (keysVar <> "[" <> iVar <> "]"))
               , GoAssign vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> ivVar <> "[" <> iVar <> "])}"))
               ] <> tblLoopCore)
          ]
          [ GoAssign vsVar (rawGo (tblVar <> ".Vals"))
          , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
              ([ GoAssign kVar (rawGo (keysVar <> "[" <> iVar <> "]"))
               , GoAssign vVar (rawGo (vsVar <> "[" <> iVar <> "]"))
               ] <> tblLoopCore)
          ]
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectTableVal") [ GoVar tdstVar ])
      ]
    loopStep =
      [ GoMutate "_" (GoVar kVar)
      , GoMutate "_" (GoVar vVar)
      ]
      <> effMapStmts
      <> [ GoAssign mvVar effMapExpr ]
      <> effPredStmts
      <> [ GoIfElse effPredExpr
             [ GoMutate (dstVar <> "[" <> kVar <> "]") (boxGoExpr codegenStateRef modNameStr (GoVar mvVar) resMap.exprType) ]
             []
         ]
    body =
      fusedStepDecls
      <>
      [ GoAssign objVar objBox
      , GoIfElse (rawGo (objVar <> ".Type == gopurs_runtime.TypeObjectTable && " <> objVar <> ".UnsafePtr != nil")) tblBranch []
      , GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ GoVar objVar ])
      , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
      , GoForRange (kVar <> ", " <> vVar <> " := range " <> srcVar) loopStep
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectMap") [ GoVar dstVar ])
      ]
  in
    { stmts: rObj.stmts
    , expr: GoCall (GoFuncBlock [] body TypeValue) []
    , exprType: TypeValue
    , nextId: resPred.nextId
    }

emitSingleMapFilter
  :: TranslateExpr -> ExprContext -> Int -> MapFilterKind -> Boolean -> Array String -> TcoExpr -> TcoExpr -> ExprResult
emitSingleMapFilter translate context@{ codegenStateRef, modNameStr } nextId kind needsKey paramKeys cbBody objArg =
  let
    rObj = translate (childContext context Nothing) nextId objArg
    objBox = boxGoExpr codegenStateRef modNameStr rObj.expr rObj.exprType
    suffix = show rObj.nextId
    srcVar = "objOp_src_" <> suffix
    dstVar = "objOp_dst_" <> suffix
    tv =
      { objVar: "objOp_obj_" <> suffix
      , tblVar: "objOp_tbl_" <> suffix
      , keysVar: "objOp_keys_" <> suffix
      , hashesVar: "objOp_hashes_" <> suffix
      , nVar: "objOp_n_" <> suffix
      , ivVar: "objOp_iv_" <> suffix
      , vsVar: "objOp_vs_" <> suffix
      , iVar: "objOp_i_" <> suffix
      , jVar: "objOp_j_" <> suffix
      , mvVar: "objOp_mv_" <> suffix
      , outIntVar: "objOp_oi_" <> suffix
      , outValVar: "objOp_ov_" <> suffix
      , tdstVar: "objOp_tdst_" <> suffix
      , kVar: "objOp_k_" <> suffix
      , vVar: "objOp_v_" <> suffix
      }
    bodyBound = case needsKey, paramKeys of
      true, [ kKey, vKey ] ->
        Map.insert kKey { name: tv.kVar, goType: TypeString }
          (Map.insert vKey { name: tv.vVar, goType: TypeValue } context.bound)
      false, [ vKey ] ->
        Map.insert vKey { name: tv.vVar, goType: TypeValue } context.bound
      _, _ -> context.bound
    bodyCtx = childContext (context { bound = bodyBound }) Nothing
    resBody = translate bodyCtx (rObj.nextId + 1) cbBody
    bodyHasStmts = not (Array.null (flattenStmts resBody.stmts))
    stepVar = "objOp_step_" <> suffix
    bodyStepDecls =
      if bodyHasStmts then
        [ GoAssign stepVar
            (GoFuncBlock [ Tuple tv.kVar TypeString, Tuple tv.vVar TypeValue ]
              ([ GoMutate "_" (GoVar tv.kVar), GoMutate "_" (GoVar tv.vVar) ] <> flattenStmts resBody.stmts <> [ GoReturn resBody.expr ])
              resBody.exprType)
        ]
      else []
    effBodyStmts = if bodyHasStmts then [] else flattenStmts resBody.stmts
    effBodyExpr = if bodyHasStmts then GoCall (GoVar stepVar) [ GoVar tv.kVar, GoVar tv.vVar ] else resBody.expr
    tblBranch = case kind of
      KindMapVal -> emitObjectTableMap context tv effBodyStmts effBodyExpr resBody.exprType
      KindMapKV -> emitObjectTableMap context tv effBodyStmts effBodyExpr resBody.exprType
      KindFilterKV -> emitObjectTableFilter context tv effBodyStmts effBodyExpr resBody.exprType
      KindFilterVal -> emitObjectTableFilter context tv effBodyStmts effBodyExpr resBody.exprType
    loopStep =
      [ GoMutate "_" (GoVar tv.kVar)
      , GoMutate "_" (GoVar tv.vVar)
      ] <> case kind of
      KindMapVal ->
        effBodyStmts <> [ GoMutate (dstVar <> "[" <> tv.kVar <> "]") (boxGoExpr codegenStateRef modNameStr effBodyExpr resBody.exprType) ]
      KindMapKV ->
        effBodyStmts <> [ GoMutate (dstVar <> "[" <> tv.kVar <> "]") (boxGoExpr codegenStateRef modNameStr effBodyExpr resBody.exprType) ]
      KindFilterKV ->
        effBodyStmts <>
          [ GoIfElse (coerceGoExpr codegenStateRef modNameStr effBodyExpr resBody.exprType TypeBool)
              [ GoMutate (dstVar <> "[" <> tv.kVar <> "]") (GoVar tv.vVar) ] []
          ]
      KindFilterVal ->
        effBodyStmts <>
          [ GoIfElse (coerceGoExpr codegenStateRef modNameStr effBodyExpr resBody.exprType TypeBool)
              [ GoMutate (dstVar <> "[" <> tv.kVar <> "]") (GoVar tv.vVar) ] []
          ]
    body =
      bodyStepDecls
      <>
      [ GoAssign tv.objVar objBox
      , GoIfElse (rawGo (tv.objVar <> ".Type == gopurs_runtime.TypeObjectTable && " <> tv.objVar <> ".UnsafePtr != nil")) tblBranch []
      , GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ GoVar tv.objVar ])
      , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
      , GoForRange (tv.kVar <> ", " <> tv.vVar <> " := range " <> srcVar) loopStep
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectMap") [ GoVar dstVar ])
      ]
  in
    { stmts: rObj.stmts
    , expr: GoCall (GoFuncBlock [] body TypeValue) []
    , exprType: TypeValue
    , nextId: resBody.nextId
    }

emitObjectTableMap :: ExprContext -> ObjectTableVars -> Array GoExpr -> GoExpr -> GoType -> Array GoExpr
emitObjectTableMap { codegenStateRef, modNameStr } tv effBodyStmts effBodyExpr bodyExprType =
  if bodyExprType == TypeInt64 then
    let
      storeStep =
        [ GoMutate "_" (GoVar tv.kVar)
        , GoMutate "_" (GoVar tv.vVar)
        ]
        <> effBodyStmts
        <> [ GoAssign tv.mvVar effBodyExpr
           , GoIfElse (rawGo (tv.outValVar <> " != nil"))
               [ rawGo (tv.outValVar <> "[" <> tv.iVar <> "] = gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: " <> tv.mvVar <> "}") ]
               [ GoIfElse (rawGo ("int64(int32(" <> tv.mvVar <> ")) == " <> tv.mvVar))
                   [ rawGo (tv.outIntVar <> "[" <> tv.iVar <> "] = int32(" <> tv.mvVar <> ")") ]
                   [ rawGo (tv.outValVar <> " = make([]gopurs_runtime.Value, " <> tv.nVar <> ")")
                   , GoForRange (tv.jVar <> " := 0; " <> tv.jVar <> " < " <> tv.iVar <> "; " <> tv.jVar <> "++")
                       [ rawGo (tv.outValVar <> "[" <> tv.jVar <> "] = gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> tv.outIntVar <> "[" <> tv.jVar <> "])}") ]
                   , rawGo (tv.outValVar <> "[" <> tv.iVar <> "] = gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: " <> tv.mvVar <> "}")
                   , rawGo (tv.outIntVar <> " = nil")
                   ]
               ]
           ]
    in
      [ GoAssign tv.tblVar (rawGo ("(*gopurs_runtime.ObjectTable)(" <> tv.objVar <> ".UnsafePtr)"))
      , GoAssign tv.keysVar (rawGo (tv.tblVar <> ".Keys"))
      , GoAssign tv.nVar (rawGo ("len(" <> tv.keysVar <> ")"))
      , GoAssign tv.outIntVar (rawGo ("make([]int32, " <> tv.nVar <> ")"))
      , rawGo ("var " <> tv.outValVar <> " []gopurs_runtime.Value")
      , GoIfElse (rawGo (tv.tblVar <> ".IsInt32"))
          [ GoAssign tv.ivVar (rawGo (tv.tblVar <> ".IntVals"))
          , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
              ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
               , GoAssign tv.vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> tv.ivVar <> "[" <> tv.iVar <> "])}"))
               ] <> storeStep)
          ]
          [ GoAssign tv.vsVar (rawGo (tv.tblVar <> ".Vals"))
          , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
              ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
               , GoAssign tv.vVar (rawGo (tv.vsVar <> "[" <> tv.iVar <> "]"))
               ] <> storeStep)
          ]
      , GoReturn (rawGo ("gopurs_runtime.ObjectTableVal(&gopurs_runtime.ObjectTable{Keys: " <> tv.tblVar <> ".Keys, Hashes: " <> tv.tblVar <> ".Hashes, Index: " <> tv.tblVar <> ".Index, Mask: " <> tv.tblVar <> ".Mask, IntVals: " <> tv.outIntVar <> ", Vals: " <> tv.outValVar <> ", IsInt32: " <> tv.outValVar <> " == nil})"))
      ]
  else
    let
      boxedRes = boxGoExpr codegenStateRef modNameStr effBodyExpr bodyExprType
      storeStep =
        [ GoMutate "_" (GoVar tv.kVar)
        , GoMutate "_" (GoVar tv.vVar)
        ]
        <> effBodyStmts
        <> [ GoMutate (tv.outValVar <> "[" <> tv.iVar <> "]") boxedRes ]
    in
      [ GoAssign tv.tblVar (rawGo ("(*gopurs_runtime.ObjectTable)(" <> tv.objVar <> ".UnsafePtr)"))
      , GoAssign tv.keysVar (rawGo (tv.tblVar <> ".Keys"))
      , GoAssign tv.nVar (rawGo ("len(" <> tv.keysVar <> ")"))
      , GoAssign tv.outValVar (rawGo ("make([]gopurs_runtime.Value, " <> tv.nVar <> ")"))
      , GoIfElse (rawGo (tv.tblVar <> ".IsInt32"))
          [ GoAssign tv.ivVar (rawGo (tv.tblVar <> ".IntVals"))
          , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
              ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
               , GoAssign tv.vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> tv.ivVar <> "[" <> tv.iVar <> "])}"))
               ] <> storeStep)
          ]
          [ GoAssign tv.vsVar (rawGo (tv.tblVar <> ".Vals"))
          , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
              ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
               , GoAssign tv.vVar (rawGo (tv.vsVar <> "[" <> tv.iVar <> "]"))
               ] <> storeStep)
          ]
      , GoReturn (rawGo ("gopurs_runtime.ObjectTableVal(&gopurs_runtime.ObjectTable{Keys: " <> tv.tblVar <> ".Keys, Hashes: " <> tv.tblVar <> ".Hashes, Index: " <> tv.tblVar <> ".Index, Mask: " <> tv.tblVar <> ".Mask, Vals: " <> tv.outValVar <> ", IsInt32: false})"))
      ]

emitObjectTableFilter :: ExprContext -> ObjectTableVars -> Array GoExpr -> GoExpr -> GoType -> Array GoExpr
emitObjectTableFilter { codegenStateRef, modNameStr } tv effBodyStmts effBodyExpr bodyExprType =
  let
    predExpr = coerceGoExpr codegenStateRef modNameStr effBodyExpr bodyExprType TypeBool
  in
    [ GoAssign tv.tblVar (rawGo ("(*gopurs_runtime.ObjectTable)(" <> tv.objVar <> ".UnsafePtr)"))
    , GoAssign tv.keysVar (rawGo (tv.tblVar <> ".Keys"))
    , GoAssign tv.hashesVar (rawGo (tv.tblVar <> ".Hashes"))
    , GoAssign tv.nVar (rawGo ("len(" <> tv.keysVar <> ")"))
    , GoIfElse (rawGo (tv.tblVar <> ".IsInt32"))
        [ GoAssign tv.tdstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoVar tv.nVar, rawGo "true" ])
        , GoAssign tv.ivVar (rawGo (tv.tblVar <> ".IntVals"))
        , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
            ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
             , GoMutate "_" (GoVar tv.kVar)
             , GoAssign tv.vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> tv.ivVar <> "[" <> tv.iVar <> "])}"))
             , GoMutate "_" (GoVar tv.vVar)
             ]
             <> effBodyStmts
             <> [ GoIfElse predExpr
                    [ rawGo (tv.tdstVar <> ".AddUniqueInt32(" <> tv.kVar <> ", " <> tv.hashesVar <> "[" <> tv.iVar <> "], " <> tv.ivVar <> "[" <> tv.iVar <> "])") ]
                    []
                ])
        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectTableVal") [ GoVar tv.tdstVar ])
        ]
        [ GoAssign tv.tdstVar (GoCall (GoSelector (GoVar "gopurs_runtime") "NewObjectTable") [ GoVar tv.nVar, rawGo "false" ])
        , GoAssign tv.vsVar (rawGo (tv.tblVar <> ".Vals"))
        , GoForRange (tv.iVar <> " := 0; " <> tv.iVar <> " < " <> tv.nVar <> "; " <> tv.iVar <> "++")
            ([ GoAssign tv.kVar (rawGo (tv.keysVar <> "[" <> tv.iVar <> "]"))
             , GoMutate "_" (GoVar tv.kVar)
             , GoAssign tv.vVar (rawGo (tv.vsVar <> "[" <> tv.iVar <> "]"))
             , GoMutate "_" (GoVar tv.vVar)
             ]
             <> effBodyStmts
             <> [ GoIfElse predExpr
                    [ rawGo (tv.tdstVar <> ".AddUniqueVal(" <> tv.kVar <> ", " <> tv.hashesVar <> "[" <> tv.iVar <> "], " <> tv.vVar <> ")") ]
                    []
                ])
        , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectTableVal") [ GoVar tv.tdstVar ])
        ]
    ]

-- ---- 6. Foreign.Object._foldM (#) / Foreign.Object.fold ----

mentionsLevel :: Level -> TcoExpr -> Boolean
mentionsLevel target expr = case unwrapTcoExpr expr of
  Local _ lvl -> lvl == target
  PrimOp (Op1 _ a) -> mentionsLevel target a
  PrimOp (Op2 _ a b) -> mentionsLevel target a || mentionsLevel target b
  App fn args -> mentionsLevel target fn || Array.any (mentionsLevel target) (NEA.toArray args)
  UncurriedApp fn args -> mentionsLevel target fn || Array.any (mentionsLevel target) args
  Let _ _ v b -> mentionsLevel target v || mentionsLevel target b
  _ -> true -- conservative for complex nodes

isCommutativeIntUpdate :: Level -> Level -> Level -> TcoExpr -> Boolean
isCommutativeIntUpdate accLvl kLvl vLvl expr = case unwrapTcoExpr expr of
  PrimOp (Op2 op l r) | isCommOp op ->
    (isAcc l && not (mentionsLevel accLvl r) && isPureScalar [ kLvl, vLvl ] r)
    || (isAcc r && not (mentionsLevel accLvl l) && isPureScalar [ kLvl, vLvl ] l)
  _ -> false
  where
  isAcc e = case unwrapTcoExpr e of
    Local _ l -> l == accLvl
    _ -> false
  isCommOp = case _ of
    OpIntNum OpAdd -> true
    OpIntNum OpMultiply -> true
    OpIntBitAnd -> true
    OpIntBitOr -> true
    OpIntBitXor -> true
    _ -> false
  isPureScalar params e = ArrayTraverseTotal.totalInt params e

emitFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFold translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  { cbArg, initArg, objArg } <- case args of
    [ bindFn, cb, z, m ] | named "Foreign.Object" "_foldM" fn && named "Data.Function" "applyFlipped" bindFn ->
      Just { cbArg: cb, initArg: z, objArg: m }
    [ cb, z, m ] | namedPrefix "Foreign.Object" "fold" fn ->
      Just { cbArg: cb, initArg: z, objArg: m }
    _ -> Nothing
  { accTuple, kTuple, vTuple, cbBody } <- case unwrapTcoExpr cbArg of
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ a, k, v ] -> Just { accTuple: a, kTuple: k, vTuple: v, cbBody: grouped.body }
        _ -> Nothing
    _ -> Nothing
  let
    Tuple accIdent accLvl = accTuple
    Tuple kIdent kLvl = kTuple
    Tuple vIdent vLvl = vTuple
    resInit = translate (childContext context Nothing) nextId initArg
    resObj = translate (childContext context Nothing) resInit.nextId objArg
    accGoTy = resInit.exprType
    orderIndependent = accGoTy == TypeInt64 && isCommutativeIntUpdate accLvl kLvl vLvl cbBody
    keyUsed = mentionsLevel kLvl cbBody
    suffix = show resObj.nextId
    objVar = "objFold_obj_" <> suffix
    tblVar = "objFold_tbl_" <> suffix
    iVar = "objFold_i_" <> suffix
    v32Var = "objFold_v32_" <> suffix
    srcVar = "objFold_src_" <> suffix
    accVar = "objFold_acc_" <> suffix
    accSnapVar = "objFold_cur_" <> suffix
    kVar = "objFold_k_" <> suffix
    vVar = "objFold_v_" <> suffix
    keysVar = "objFold_keys_" <> suffix
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accSnapVar, goType: accGoTy }
        (Map.insert (localId kIdent kLvl) { name: kVar, goType: TypeString }
          (Map.insert (localId vIdent vLvl) { name: vVar, goType: TypeValue } context.bound))
    bodyCtx = childContext (context { bound = bodyBound }) Nothing
    resStep = translate bodyCtx (resObj.nextId + 1) cbBody
    isScalarAcc = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      TypeString -> true
      _ -> false
    compatibleAcc =
      accGoTy == resStep.exprType
      || accGoTy == TypeValue
      || (isScalarAcc accGoTy && resStep.exprType == TypeValue)
  guard compatibleAcc
  let
    nextAcc =
      if accGoTy == TypeValue then boxGoExpr codegenStateRef modNameStr resStep.expr resStep.exprType
      else coerceGoExpr codegenStateRef modNameStr resStep.expr resStep.exprType accGoTy
    stepHasStmts = not (Array.null (flattenStmts resStep.stmts))
    stepFnVar = "objFold_step_" <> suffix
    stepDecls =
      if stepHasStmts then
        [ GoAssign stepFnVar
            (GoFuncBlock [ Tuple accSnapVar accGoTy, Tuple kVar TypeString, Tuple vVar TypeValue ]
              ([ GoMutate "_" (GoVar accSnapVar), GoMutate "_" (GoVar kVar), GoMutate "_" (GoVar vVar) ] <> flattenStmts resStep.stmts <> [ GoReturn nextAcc ])
              accGoTy)
        ]
      else []
    effStepStmts =
      if stepHasStmts then []
      else [ GoAssign accSnapVar (GoVar accVar), GoMutate "_" (GoVar accSnapVar) ] <> flattenStmts resStep.stmts
    effNextAcc kArg = if stepHasStmts then GoCall (GoVar stepFnVar) [ GoVar accVar, kArg, GoVar vVar ] else nextAcc
    objBox = boxGoExpr codegenStateRef modNameStr resObj.expr resObj.exprType
    tblLoopStmt = if orderIndependent then
      GoIfElse (rawGo (tblVar <> ".IsInt32"))
        [ if keyUsed then
            GoForRange (iVar <> ", " <> v32Var <> " := range " <> tblVar <> ".IntVals")
              ([ GoAssign kVar (rawGo (tblVar <> ".Keys[" <> iVar <> "]"))
               , GoMutate "_" (GoVar kVar)
               , GoAssign vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> v32Var <> ")}"))
               , GoMutate "_" (GoVar vVar)
               ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoVar kVar)) ])
          else
            GoForRange ("_, " <> v32Var <> " := range " <> tblVar <> ".IntVals")
              ([ GoAssign vVar (rawGo ("gopurs_runtime.Value{Type: gopurs_runtime.TypeInt, IntVal: int64(" <> v32Var <> ")}"))
               , GoMutate "_" (GoVar vVar)
               ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoString "")) ])
        ]
        [ if keyUsed then
            GoForRange (iVar <> ", " <> vVar <> " := range " <> tblVar <> ".Vals")
              ([ GoAssign kVar (rawGo (tblVar <> ".Keys[" <> iVar <> "]"))
               , GoMutate "_" (GoVar kVar)
               , GoMutate "_" (GoVar vVar)
               ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoVar kVar)) ])
          else
            GoForRange ("_, " <> vVar <> " := range " <> tblVar <> ".Vals")
              ([ GoMutate "_" (GoVar vVar)
               ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoString "")) ])
        ]
      else
      GoBlock
        [ GoAssign keysVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectTableSortedKeys") [ GoVar tblVar ])
        , GoForRange ("_, " <> kVar <> " := range " <> keysVar)
            ([ GoMutate "_" (GoVar kVar)
             , rawGo (vVar <> ", _ := " <> tblVar <> ".Lookup(" <> kVar <> ")")
             , GoMutate "_" (GoVar vVar)
             ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoVar kVar)) ])
        ]
    mapLoopStmt = if orderIndependent then
      GoForRange (kVar <> ", " <> vVar <> " := range " <> srcVar)
        ([ GoMutate "_" (GoVar kVar), GoMutate "_" (GoVar vVar) ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoVar kVar)) ])
      else
      GoBlock
        [ GoAssign keysVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectSortedKeys") [ GoVar srcVar ])
        , GoForRange ("_, " <> kVar <> " := range " <> keysVar)
            ([ GoAssign vVar (rawGo (srcVar <> "[" <> kVar <> "]"))
             , GoMutate "_" (GoVar vVar)
             ] <> effStepStmts <> [ GoMutate accVar (effNextAcc (GoVar kVar)) ])
        ]
    body =
      stepDecls
      <>
      [ GoAssign objVar objBox
      , GoAssign accVar resInit.expr
      , GoIfElse (rawGo (objVar <> ".Type == gopurs_runtime.TypeObjectTable && " <> objVar <> ".UnsafePtr != nil"))
          [ GoAssign tblVar (rawGo ("(*gopurs_runtime.ObjectTable)(" <> objVar <> ".UnsafePtr)"))
          , tblLoopStmt
          ]
          [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ GoVar objVar ])
          , mapLoopStmt
          ]
      ]
  pure
    { stmts: resInit.stmts <> resObj.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: resStep.nextId
    }

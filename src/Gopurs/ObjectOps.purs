module Gopurs.ObjectOps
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
import Gopurs.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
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
          vExpr = case Array.index typeArgs 1 of
            Just t -> boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar itemVar) "V1") t
            Nothing -> GoSelector (GoVar itemVar) "V1"
          _ = fullPath
        in
          [ GoAssign srcVar rArr.expr
          , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
          , GoForRange ("_, " <> itemVar <> " := range " <> srcVar)
              [ GoMutate (dstVar <> "[" <> renderSimple kExpr <> "]") vExpr ]
          ]
      _ ->
        let boxedArr = boxGoExpr codegenStateRef modNameStr rArr.expr rArr.exprType
        in
          [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ boxedArr ])
          , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
          , GoForRange ("_, " <> itemVar <> " := range " <> srcVar)
              [ GoAssign tupVar (GoRaw { text: "(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(" <> itemVar <> ".UnsafePtr)", imports: [ "unsafe" ] })
              , rawGo (dstVar <> "[" <> tupVar <> ".V0.StrVal()] = " <> tupVar <> ".V1")
              ]
          ]
    ret = GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectMap") [ GoVar dstVar ]
  pure
    { stmts: rArr.stmts
    , expr: GoCall (GoFuncLit [] body ret TypeValue) []
    , exprType: TypeValue
    , nextId: rArr.nextId + 1
    }
  where
  renderSimple = case _ of
    GoSelector (GoVar v) f -> v <> "." <> f
    GoCall (GoSelector (GoSelector (GoVar v) f) m) [] -> v <> "." <> f <> "." <> m <> "()"
    _ -> ""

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

emitMapFilter :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMapFilter translate context@{ codegenStateRef, modNameStr } nextId fn args = do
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
    Just { mapNeedsKey, innerObj, mapParamKeys, mapBody } ->
        let
          rObj = translate (childContext context Nothing) nextId innerObj
          objBox = boxGoExpr codegenStateRef modNameStr rObj.expr rObj.exprType
          suffix = show rObj.nextId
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
          loopStep =
            flattenStmts resMap.stmts
            <> [ GoAssign mvVar resMap.expr ]
            <> flattenStmts resPred.stmts
            <> [ GoIfElse predBool
                   [ GoMutate (dstVar <> "[" <> kVar <> "]") (boxGoExpr codegenStateRef modNameStr (GoVar mvVar) resMap.exprType) ]
                   []
               ]
          body =
            [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ objBox ])
            , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
            , GoForRange (kVar <> ", " <> vVar <> " := range " <> srcVar) loopStep
            ]
          ret = GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectMap") [ GoVar dstVar ]
        in
          Just
            { stmts: rObj.stmts
            , expr: GoCall (GoFuncLit [] body ret TypeValue) []
            , exprType: TypeValue
            , nextId: resPred.nextId
            }
    _ ->
      let
        rObj = translate (childContext context Nothing) nextId objArg
        objBox = boxGoExpr codegenStateRef modNameStr rObj.expr rObj.exprType
        suffix = show rObj.nextId
        srcVar = "objOp_src_" <> suffix
        dstVar = "objOp_dst_" <> suffix
        kVar = "objOp_k_" <> suffix
        vVar = "objOp_v_" <> suffix
        bodyBound = case needsKey, paramKeys of
          true, [ kKey, vKey ] ->
            Map.insert kKey { name: kVar, goType: TypeString }
              (Map.insert vKey { name: vVar, goType: TypeValue } context.bound)
          false, [ vKey ] ->
            Map.insert vKey { name: vVar, goType: TypeValue } context.bound
          _, _ -> context.bound
        bodyCtx = childContext (context { bound = bodyBound }) Nothing
        resBody = translate bodyCtx (rObj.nextId + 1) cbBody
        loopStep = case kind of
          KindMapVal ->
            flattenStmts resBody.stmts <> [ GoMutate (dstVar <> "[" <> kVar <> "]") (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) ]
          KindMapKV ->
            flattenStmts resBody.stmts <> [ GoMutate (dstVar <> "[" <> kVar <> "]") (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) ]
          KindFilterKV ->
            flattenStmts resBody.stmts <>
              [ GoIfElse (coerceGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType TypeBool)
                  [ GoMutate (dstVar <> "[" <> kVar <> "]") (GoVar vVar) ] []
              ]
          KindFilterVal ->
            flattenStmts resBody.stmts <>
              [ GoIfElse (coerceGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType TypeBool)
                  [ GoMutate (dstVar <> "[" <> kVar <> "]") (GoVar vVar) ] []
              ]
        body =
          [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ objBox ])
          , GoAssign dstVar (GoCall (GoVar "make") [ rawGo "map[string]gopurs_runtime.Value", GoCall (GoVar "len") [ GoVar srcVar ] ])
          , GoForRange (kVar <> ", " <> vVar <> " := range " <> srcVar) loopStep
          ]
        ret = GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectMap") [ GoVar dstVar ]
      in
        Just
          { stmts: rObj.stmts
          , expr: GoCall (GoFuncLit [] body ret TypeValue) []
          , exprType: TypeValue
          , nextId: resBody.nextId
          }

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
    suffix = show resObj.nextId
    srcVar = "objFold_src_" <> suffix
    accVar = "objFold_acc_" <> suffix
    kVar = "objFold_k_" <> suffix
    vVar = "objFold_v_" <> suffix
    keysVar = "objFold_keys_" <> suffix
    bodyBound =
      Map.insert (localId accIdent accLvl) { name: accVar, goType: accGoTy }
        (Map.insert (localId kIdent kLvl) { name: kVar, goType: TypeString }
          (Map.insert (localId vIdent vLvl) { name: vVar, goType: TypeValue } context.bound))
    bodyCtx = childContext (context { bound = bodyBound }) Nothing
    resStep = translate bodyCtx (resObj.nextId + 1) cbBody
    nextAcc = coerceGoExpr codegenStateRef modNameStr resStep.expr resStep.exprType accGoTy
    objBox = boxGoExpr codegenStateRef modNameStr resObj.expr resObj.exprType
    loopStmt = if orderIndependent then
      GoForRange (kVar <> ", " <> vVar <> " := range " <> srcVar)
        ([ GoMutate "_" (GoVar kVar), GoMutate "_" (GoVar vVar) ] <> flattenStmts resStep.stmts <> [ GoMutate accVar nextAcc ])
      else
      GoBlock
        [ GoAssign keysVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ObjectSortedKeys") [ GoVar srcVar ])
        , GoForRange ("_, " <> kVar <> " := range " <> keysVar)
            ([ GoAssign vVar (rawGo (srcVar <> "[" <> kVar <> "]"))
             , GoMutate "_" (GoVar vVar)
             ] <> flattenStmts resStep.stmts <> [ GoMutate accVar nextAcc ])
        ]
    body =
      [ GoAssign srcVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsObjectMap") [ objBox ])
      , GoAssign accVar resInit.expr
      , loopStmt
      ]
  pure
    { stmts: resInit.stmts <> resObj.stmts
    , expr: GoCall (GoFuncLit [] body (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: resStep.nextId
    }

module Gopurs.Intrinsics.ListOps
  ( emit
  , fuseLetZipReverse
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, sanitizeName, structPointer)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Intrinsics.ListOps.Foldl (consPtrType, emitListFoldl, extractListFilter, listInputSpec, named, namedPrefix)
import Gopurs.Intrinsics.ListOps.Foldl as Foldl
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident)
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level)

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args
  | Set.member "*" context.metadata.sharedRecords = Nothing
  | otherwise =
  case emitListMap translate context nextId expression fn args of
    Just r -> Just r
    Nothing -> case emitListFilter translate context nextId expression fn args of
      Just r -> Just r
      Nothing -> case emitListMapMaybe translate context nextId expression fn args of
        Just r -> Just r
        Nothing -> case emitListNub translate context nextId expression fn args of
          Just r -> Just r
          Nothing -> case emitListReverse translate context nextId expression fn args of
            Just r -> Just r
            Nothing -> case emitListZipWith translate context nextId expression fn args of
              Just r -> Just r
              Nothing -> case emitListSort translate context nextId expression fn args of
                Just r -> Just r
                Nothing -> case emitListGroup translate context nextId expression fn args of
                  Just r -> Just r
                  Nothing -> emitListFoldl translate context nextId expression fn args

fuseLetZipReverse :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseLetZipReverse = Foldl.fuseLetZipReverse

nonEmptyListPtrType :: GoType -> GoType
nonEmptyListPtrType elemTy =
  let c = constructorNames "Data_NonEmpty" "NonEmpty"
  in structPointer { baseStructName: c.baseStructName, fullName: "Data.NonEmpty.NonEmpty", structName: c.structName, symbol: c.symbol } [ consPtrType TypeValue, elemTy ]

consFullPath :: GoType -> String
consFullPath elemTy = case consPtrType elemTy of
  TypeStructPointer ptr -> ptr.fullPath
  _ -> "Constructor_Data_List_Types_Cons[" <> goTypeToStr elemTy <> "]"

nonEmptyFullPath :: GoType -> String
nonEmptyFullPath elemTy = case nonEmptyListPtrType elemTy of
  TypeStructPointer ptr -> ptr.fullPath
  _ -> "Constructor_Data_NonEmpty_NonEmpty[*" <> consFullPath TypeValue <> ", " <> goTypeToStr elemTy <> "]"

consHash :: String
consHash = hashString "Data_Data_List_Types_Cons"

orderingLtHash :: String
orderingLtHash = hashString "Data_Data_Ordering_LT"

orderingEqHash :: String
orderingEqHash = hashString "Data_Data_Ordering_EQ"

listElemExprType :: TcoExpr -> Maybe ExprType
listElemExprType expr = case getExprType expr of
  ADT _ [ "Data", "List", "Types", "List" ] [ a ] -> Just a
  _ -> Nothing

elemExprTypeFromListType :: ExprType -> Maybe ExprType
elemExprTypeFromListType = case _ of
  ADT _ [ "Data", "List", "Types", "List" ] [ a ] -> Just a
  _ -> Nothing

desiredElemGoType :: ExprContext -> TcoExpr -> GoType
desiredElemGoType { metadata, modNameStr, mbExpectedExprType, mbExpectedGoType } expr
  | Set.member "*" metadata.sharedRecords = TypeValue
  | otherwise =
  case mbExpectedGoType of
    Just (TypeStructPointer sp) | sp.structName == "Constructor_Data_List_Types_Cons", [ elemTy ] <- sp.typeArgs ->
      elemTy
    _ -> case listElemExprType expr of
      Just et | isConcreteElem et ->
        goTypeOf metadata modNameStr et
      _ -> case mbExpectedExprType >>= elemExprTypeFromListType of
        Just et | isConcreteElem et ->
          goTypeOf metadata modNameStr et
        _ -> TypeValue
  where
  isConcreteElem = case _ of
    Any -> false
    TypeVar _ -> false
    _ -> true

emitSlabAlloc :: String -> String -> String -> String -> String -> Array GoExpr
emitSlabAlloc nodeVar nodeTypeStr slabVar idxVar capVar =
  [ rawGo ("var " <> nodeVar <> " *" <> nodeTypeStr)
  , GoIfElse (GoBinOp "<" (GoVar idxVar) (GoCall (GoVar "len") [ GoVar slabVar ]))
      [ rawGo (nodeVar <> " = &" <> slabVar <> "[" <> idxVar <> "]")
      , rawGo (idxVar <> "++")
      ]
      [ rawGo (slabVar <> " = make([]" <> nodeTypeStr <> ", " <> capVar <> ")")
      , rawGo (nodeVar <> " = &" <> slabVar <> "[0]")
      , rawGo (idxVar <> " = 1")
      , rawGo ("if " <> capVar <> " < 4096 { " <> capVar <> " <<= 1 }")
      ]
  , rawGo (nodeVar <> ".Rc = 1")
  ]

-- Emit a growing geometric slab allocator statements block appending `valExpr`
-- onto a singly-linked forward-tail `*Cons[outElemTy]` list.
emitForwardSlabAppend :: String -> GoType -> GoExpr -> Array GoExpr
emitForwardSlabAppend prefix outElemTy valExpr =
  let
    nodeTypeStr = consFullPath outElemTy
    nodeVar = prefix <> "_node"
    headVar = prefix <> "_head"
    tailVar = prefix <> "_tail"
  in
    emitSlabAlloc nodeVar nodeTypeStr (prefix <> "_slab") (prefix <> "_sidx") (prefix <> "_scap")
    <> [ GoMutate (nodeVar <> ".V0") valExpr
       , GoIfElse (rawGo (tailVar <> " == nil"))
           [ GoMutate headVar (GoVar nodeVar), GoMutate tailVar (GoVar nodeVar) ]
           [ GoMutate (tailVar <> ".V1") (GoVar nodeVar), GoMutate tailVar (GoVar nodeVar) ]
       ]

emitForwardSlabDecls :: String -> GoType -> Array GoExpr
emitForwardSlabDecls = emitForwardSlabDeclsCap 64

emitForwardSlabDeclsCap :: Int -> String -> GoType -> Array GoExpr
emitForwardSlabDeclsCap initCap prefix outElemTy =
  let nodeTypeStr = consFullPath outElemTy
  in
    [ rawGo ("var " <> prefix <> "_head *" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_tail *" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_slab []" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_sidx int")
    , rawGo (prefix <> "_scap := " <> show initCap)
    ]

-- ---- 1. Data.List.Types.listMap / functorList.map (including fused map-over-filter) ----

emitListMap :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListMap translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  { fArg, xsArg } <- case unwrapTcoExpr fn, args of
    _, [ f, xs ] | namedPrefix "Data.List.Types" "listMap" fn -> Just { fArg: f, xsArg: xs }
    Accessor dict (GetProp "map"), [ f, xs ] | named "Data.List.Types" "functorList" dict -> Just { fArg: f, xsArg: xs }
    _, [ dict, f, xs ] | namedPrefix "Data.Functor" "map" fn && named "Data.List.Types" "functorList" dict -> Just { fArg: f, xsArg: xs }
    _, _ -> Nothing
  let
    mbFusedFilter = case unwrapTcoExpr fArg of
      Abs params body | NEA.length params == 1 -> map (\flt -> { flt, mapP: NEA.head params, mapBody: body }) (extractListFilter xsArg)
      _ -> Nothing
  case mbFusedFilter of
    Just { flt, mapP, mapBody } ->
      let
        rXs = translate (childContext context Nothing) nextId flt.innerXs
        suffix = show rXs.nextId
        prefix = "listFiltMap_" <> suffix
        curVar = prefix <> "_cur"
        xVar = prefix <> "_x"
        inSpec = listInputSpec context curVar rXs
        hintElemGoTy = desiredElemGoType context expression
        outElemExprTy = case listElemExprType expression of
          Just t -> t
          Nothing -> case extractFuncType fArg of
            Just sig -> sig.fRet
            Nothing -> Any
        Tuple pId pLvl = flt.predP
        predCtx = (childContext context (Just Boolean))
          { bound = Map.insert (localId pId pLvl) { name: xVar, goType: inSpec.elemGoTy } context.bound
          , mbExpectedGoType = Just TypeBool
          }
        rPred = translate predCtx (rXs.nextId + 1) flt.predBody
        condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
        Tuple mId mLvl = mapP
        bodyCtx = (childContext context (if outElemExprTy == Any then Nothing else Just outElemExprTy))
          { bound = Map.insert (localId mId mLvl) { name: xVar, goType: inSpec.elemGoTy } context.bound
          , mbExpectedGoType = if hintElemGoTy == TypeValue then Nothing else Just hintElemGoTy
          }
        rBody = translate bodyCtx rPred.nextId mapBody
        outElemGoTy = if hintElemGoTy /= TypeValue then hintElemGoTy else rBody.exprType
        outPtrTy = consPtrType outElemGoTy
        outVal = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType outElemGoTy
        iterStmts =
          [ GoAssign xVar (GoSelector (GoVar curVar) "V0"), GoMutate "_" (GoVar xVar) ]
          <> flattenStmts rPred.stmts
          <> [ GoIfElse condExpr (flattenStmts rBody.stmts <> emitForwardSlabAppend prefix outElemGoTy outVal) [] ]
        loopStmts =
          [ inSpec.initStmt ]
          <> emitForwardSlabDecls prefix outElemGoTy
          <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") iterStmts ]
      in
        pure
          { stmts: rXs.stmts
          , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
          , exprType: outPtrTy
          , nextId: rBody.nextId
          }
    Nothing ->
      let
        rXs = translate (childContext context Nothing) nextId xsArg
        suffix = show rXs.nextId
        prefix = "listMap_" <> suffix
        curVar = prefix <> "_cur"
        inSpec = listInputSpec context curVar rXs
        outElemExprTy = case listElemExprType expression of
          Just t -> t
          Nothing -> case extractFuncType fArg of
            Just sig -> sig.fRet
            Nothing -> Any
        hintElemGoTy = desiredElemGoType context expression
        { preStmts, iterStmts, outElemGoTy, finalNid } = case unwrapTcoExpr fArg of
          Abs params body | NEA.length params == 1 ->
            let
              Tuple xId xLvl = NEA.head params
              xVar = prefix <> "_x"
              bodyCtx = (childContext context (if outElemExprTy == Any then Nothing else Just outElemExprTy))
                { bound = Map.insert (localId xId xLvl) { name: xVar, goType: inSpec.elemGoTy } context.bound
                , mbExpectedGoType = if hintElemGoTy == TypeValue then Nothing else Just hintElemGoTy
                }
              rBody = translate bodyCtx (rXs.nextId + 1) body
              actualOut = if hintElemGoTy /= TypeValue then hintElemGoTy else rBody.exprType
              outVal = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType actualOut
            in
              { preStmts: StmtEmpty
              , iterStmts:
                  [ GoAssign xVar (GoSelector (GoVar curVar) "V0"), GoMutate "_" (GoVar xVar) ]
                  <> flattenStmts rBody.stmts
                  <> emitForwardSlabAppend prefix actualOut outVal
              , outElemGoTy: actualOut
              , finalNid: rBody.nextId
              }
          _ ->
            let
              rF = translate (childContext context Nothing) (rXs.nextId + 1) fArg
              fVar = prefix <> "_fn"
              fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
              elemBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar curVar) "V0") inSpec.elemGoTy
              callRes = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, elemBox ]
              outVal = coerceGoExpr codegenStateRef modNameStr callRes TypeValue hintElemGoTy
            in
              { preStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
              , iterStmts: emitForwardSlabAppend prefix hintElemGoTy outVal
              , outElemGoTy: hintElemGoTy
              , finalNid: rF.nextId + 1
              }
        outPtrTy = consPtrType outElemGoTy
        loopStmts =
          [ inSpec.initStmt ]
          <> emitForwardSlabDecls prefix outElemGoTy
          <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") iterStmts ]
      in
        pure
          { stmts: rXs.stmts <> preStmts
          , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
          , exprType: outPtrTy
          , nextId: finalNid
          }

-- ---- 2. Data.List.filter ----

emitListFilter :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListFilter translate context@{ codegenStateRef, modNameStr } nextId _expression fn args = do
  guard (namedPrefix "Data.List" "filter" fn)
  { predArg, xsArg } <- case args of
    [ p, xs ] -> Just { predArg: p, xsArg: xs }
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    prefix = "listFilt_" <> suffix
    curVar = prefix <> "_cur"
    inSpec = listInputSpec context curVar rXs
    elemTy = inSpec.elemGoTy
    outPtrTy = consPtrType elemTy
    Tuple preStmts (Tuple iterStmts finalNid) = case unwrapTcoExpr predArg of
      Abs params body | NEA.length params == 1 ->
        let
          Tuple xId xLvl = NEA.head params
          xVar = prefix <> "_x"
          bodyCtx = (childContext context (Just Boolean))
            { bound = Map.insert (localId xId xLvl) { name: xVar, goType: elemTy } context.bound
            , mbExpectedGoType = Just TypeBool
            }
          rBody = translate bodyCtx (rXs.nextId + 1) body
          condBool = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
        in Tuple StmtEmpty
          (Tuple
            ([ GoAssign xVar (GoSelector (GoVar curVar) "V0"), GoMutate "_" (GoVar xVar) ]
              <> flattenStmts rBody.stmts
              <> [ GoIfElse condBool (emitForwardSlabAppend prefix elemTy (GoVar xVar)) [] ])
            rBody.nextId)
      _ ->
        let
          rP = translate (childContext context Nothing) (rXs.nextId + 1) predArg
          pVar = prefix <> "_fn"
          pBox = boxGoExpr codegenStateRef modNameStr rP.expr rP.exprType
          xVar = prefix <> "_x"
          elemBox = boxGoExpr codegenStateRef modNameStr (GoVar xVar) elemTy
          condBool = GoBinOp "!=" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar pVar, elemBox ]) "IntVal") (GoInt 0)
        in Tuple (rP.stmts <> StmtLeaf (GoAssign pVar pBox) <> StmtLeaf (GoMutate "_" (GoVar pVar)))
          (Tuple
            [ GoAssign xVar (GoSelector (GoVar curVar) "V0")
            , GoIfElse condBool (emitForwardSlabAppend prefix elemTy (GoVar xVar)) []
            ] (rP.nextId + 1))
    loopStmts =
      [ inSpec.initStmt ]
      <> emitForwardSlabDecls prefix elemTy
      <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") iterStmts ]
  pure
    { stmts: rXs.stmts <> preStmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
    , exprType: outPtrTy
    , nextId: finalNid
    }

-- ---- 3. Data.List.reverse ----

emitListReverse :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListReverse translate context@{ codegenStateRef, modNameStr } nextId _expression fn args = do
  guard (namedPrefix "Data.List" "reverse" fn)
  xsArg <- case args of
    [ xs ] -> Just xs
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    Tuple elemTy argExpr = case rXs.exprType of
      TypeStructPointer ptr | ptr.structName == "Constructor_Data_List_Types_Cons", [ et ] <- ptr.typeArgs ->
        Tuple et rXs.expr
      _ ->
        let valConsPtr = consPtrType TypeValue
        in Tuple TypeValue (coerceGoExpr codegenStateRef modNameStr rXs.expr rXs.exprType valConsPtr)
    outPtrTy = consPtrType elemTy
    nodeTypeStr = consFullPath elemTy
    helperRef = unsafePerformEffect do
      state <- Ref.read codegenStateRef
      let
        helperName = "Call_" <> modNameStr <> "___gopurs_list_reverse_" <> show state.globalId
        sym = generated modNameStr helperName
        body = GoBlock
          [ GoIfElse (GoBinOp "||" (GoBinOp "==" (GoVar "cur") (rawGo "nil")) (GoBinOp "==" (GoSelector (GoVar "cur") "V1") (rawGo "nil")))
              [ GoReturn (GoVar "cur") ]
              []
          , rawGo "n := 0"
          , GoForRange "p := cur; p != nil; p = p.V1"
              [ rawGo "n++" ]
          , rawGo ("slab := make([]" <> nodeTypeStr <> ", n)")
          , rawGo ("var acc *" <> nodeTypeStr)
          , GoForRange "i := 0; cur != nil; i++"
              [ rawGo "node := &slab[i]"
              , rawGo "node.Rc = 1"
              , rawGo "node.V0 = cur.V0"
              , rawGo "node.V1 = acc"
              , rawGo "acc = node"
              , rawGo "cur = cur.V1"
              ]
          , GoReturn (GoVar "acc")
          ]
        decl = GoFunctionDecl
          { name: sym
          , params: [ Tuple "cur" outPtrTy ]
          , result: outPtrTy
          , body
          }
      Ref.modify_ (\s -> s { globalId = s.globalId + 1, declarations = s.declarations <> [ decl ] }) codegenStateRef
      pure (SymbolReference sym)
  pure
    { stmts: rXs.stmts
    , expr: GoCall (GoRef helperRef) [ argExpr ]
    , exprType: outPtrTy
    , nextId: rXs.nextId
    }

-- ---- 4. Data.List.zipWith ----

emitListZipWith :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListZipWith translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  guard (namedPrefix "Data.List" "zipWith" fn)
  { fArg, xsArg, ysArg } <- case args of
    [ f, xs, ys ] -> Just { fArg: f, xsArg: xs, ysArg: ys }
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    rYs = translate (childContext context Nothing) rXs.nextId ysArg
    suffix = show rYs.nextId
    prefix = "listZip_" <> suffix
    curA = prefix <> "_a"
    curB = prefix <> "_b"
    specA = listInputSpec context curA rXs
    specB = listInputSpec context curB rYs
    outElemExprTy = case listElemExprType expression of
      Just t -> t
      Nothing -> case extractFuncType fArg of
        Just sig -> sig.fRet
        Nothing -> Any
    outElemGoTy = desiredElemGoType context expression
    outPtrTy = consPtrType outElemGoTy
    mbLam2 = case unwrapTcoExpr fArg of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ aP, bP ] -> Just { aP, bP, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
    Tuple preStmts (Tuple iterStmts finalNid) = case mbLam2 of
      Just lam ->
        let
          Tuple aId aLvl = lam.aP
          Tuple bId bLvl = lam.bP
          va = prefix <> "_va"
          vb = prefix <> "_vb"
          bodyCtx = (childContext context (if outElemExprTy == Any then Nothing else Just outElemExprTy))
            { bound = Map.insert (localId bId bLvl) { name: vb, goType: specB.elemGoTy }
                (Map.insert (localId aId aLvl) { name: va, goType: specA.elemGoTy } context.bound)
            , mbExpectedGoType = if outElemGoTy == TypeValue then Nothing else Just outElemGoTy
            }
          rBody = translate bodyCtx (rYs.nextId + 1) lam.body
          outVal = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType outElemGoTy
        in Tuple StmtEmpty
          (Tuple
            ([ GoAssign va (GoSelector (GoVar curA) "V0")
             , GoAssign vb (GoSelector (GoVar curB) "V0")
             , GoMutate "_" (GoVar va)
             , GoMutate "_" (GoVar vb)
             ] <> flattenStmts rBody.stmts
               <> emitForwardSlabAppend prefix outElemGoTy outVal)
            rBody.nextId)
      Nothing ->
        let
          rF = translate (childContext context Nothing) (rYs.nextId + 1) fArg
          fVar = prefix <> "_fn"
          fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          aBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar curA) "V0") specA.elemGoTy
          bBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar curB) "V0") specB.elemGoTy
          callRes = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar fVar, aBox, bBox ]
          outVal = coerceGoExpr codegenStateRef modNameStr callRes TypeValue outElemGoTy
        in Tuple (rF.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar)))
          (Tuple (emitForwardSlabAppend prefix outElemGoTy outVal) (rF.nextId + 1))
    loopStmts =
      [ specA.initStmt, specB.initStmt ]
      <> emitForwardSlabDecls prefix outElemGoTy
      <> [ GoForRange ("; " <> curA <> " != nil && " <> curB <> " != nil; " <> curA <> ", " <> curB <> " = " <> curA <> ".V1, " <> curB <> ".V1") iterStmts ]
  pure
    { stmts: rXs.stmts <> rYs.stmts <> preStmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
    , exprType: outPtrTy
    , nextId: finalNid
    }

-- ---- 5. Data.List.sort & Data.List.sortBy (collect -> slices.Sort / SortStableFunc -> 1-slab rebuild) ----

data ScalarOrd = SortInt | SortString | SortFloat

detectScalarOrd :: TcoExpr -> Maybe ScalarOrd
detectScalarOrd expr
  | named "Data.Ord" "ordInt" expr = Just SortInt
  | named "Data.Ord" "ordString" expr = Just SortString
  | named "Data.Ord" "ordNumber" expr = Just SortFloat
  | ArraySort.isCanonicalOrdImpl "ordIntImpl" expr = Just SortInt
  | ArraySort.isCanonicalOrdImpl "ordStringImpl" expr = Just SortString
  | ArraySort.isCanonicalOrdImpl "ordNumberImpl" expr = Just SortFloat
  | otherwise = case unwrapTcoExpr expr of
      Accessor dict (GetProp "compare") -> detectScalarOrd dict
      _ ->
        let Tuple fn sp = collectGoSpine expr
        in case getGoSpineArgs sp of
          [ dict ] | namedPrefix "Data.Ord" "compare" fn -> detectScalarOrd dict
          _ -> Nothing

emitListSort :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListSort translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  { ordKind, mbCmpArg, xsArg } <- case args of
    [ ordDict, xs ] | namedPrefix "Data.List" "sort" fn ->
      Just { ordKind: detectScalarOrd ordDict, mbCmpArg: Just ordDict, xsArg: xs }
    [ cmpFn, xs ] | namedPrefix "Data.List" "sortBy" fn ->
      Just { ordKind: detectScalarOrd cmpFn, mbCmpArg: Just cmpFn, xsArg: xs }
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    prefix = "listSort_" <> suffix
    curVar = prefix <> "_cur"
    bufVar = prefix <> "_buf"
    slabVar = prefix <> "_slab"
    resVar = prefix <> "_res"
    inSpec = listInputSpec context curVar rXs
    -- Choose unboxed scalar slice element type when we know it's Int/String/Number!
    outElemGoTy = case ordKind, inSpec.elemGoTy of
      Just SortInt, _ -> TypeInt64
      Just SortString, _ -> TypeString
      Just SortFloat, _ -> TypeFloat64
      Nothing, TypeValue -> desiredElemGoType context expression
      Nothing, t -> t
    outPtrTy = consPtrType outElemGoTy
    elemTypeStr = goTypeToStr outElemGoTy
    nodeTypeStr = consFullPath outElemGoTy
    elemRead = coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar curVar) "V0") inSpec.elemGoTy outElemGoTy
    fallbackCmp cmpArg =
      let
        isOrdDict = namedPrefix "Data.List" "sort" fn
        rC = translate (childContext context Nothing) (rXs.nextId + 1) cmpArg
        cVar = prefix <> "_cmp"
        cBox = boxGoExpr codegenStateRef modNameStr rC.expr rC.exprType
        cmpVal = if isOrdDict
          then GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ cBox, GoString "compare" ]
          else cBox
        aBox = boxGoExpr codegenStateRef modNameStr (GoVar "_a") outElemGoTy
        bBox = boxGoExpr codegenStateRef modNameStr (GoVar "_b") outElemGoTy
        cmpClosure = GoFuncBlock [ Tuple "_a" outElemGoTy, Tuple "_b" outElemGoTy ]
          [ GoAssign "_o" (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar cVar, aBox, bBox ])
          , rawGo ("switch uint32(_o.IntVal) { case " <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 }")
          ] (TypeInterface "int")
      in Tuple (rC.stmts <> StmtLeaf (GoAssign cVar cmpVal) <> StmtLeaf (GoMutate "_" (GoVar cVar)))
        (Tuple (GoCall (GoSelector (GoVar "gopurs_runtime") "StableSortSlice") [ GoVar bufVar, cmpClosure ]) (rC.nextId + 1))
    Tuple preCmp (Tuple sortStmt finalNid) = case ordKind of
      Just SortInt ->
        Tuple StmtEmpty (Tuple (GoRaw { text: "slices.Sort(" <> bufVar <> ")", imports: [ "slices" ] }) (rXs.nextId + 1))
      Just SortString ->
        Tuple StmtEmpty (Tuple (GoRaw { text: "slices.Sort(" <> bufVar <> ")", imports: [ "slices" ] }) (rXs.nextId + 1))
      Just SortFloat ->
        -- Use StableSortSlice with NaN-safe ordering matching Data.Ord.ordNumber
        Tuple StmtEmpty
          (Tuple
            (GoCall (GoSelector (GoVar "gopurs_runtime") "StableSortSlice")
              [ GoVar bufVar
              , GoFuncBlock [ Tuple "_a" TypeFloat64, Tuple "_b" TypeFloat64 ]
                  [ rawGo "if _a < _b { return -1 }; if _a > _b { return 1 }; if _a == _b { return 0 }; if _a != _a && _b != _b { return 0 }; if _a != _a { return -1 }; return 1" ]
                  (TypeInterface "int")
              ])
            (rXs.nextId + 1))
      Nothing -> case mbCmpArg of
        Just cmpArg -> case unwrapTcoExpr cmpArg of
          Abs params body ->
            let grouped = collectCurriedAbs params body
            in case NEA.toArray grouped.args of
              [ Tuple aId aLvl, Tuple bId bLvl ] ->
                let
                  aVar = prefix <> "_ca"
                  bVar = prefix <> "_cb"
                  tagVar = prefix <> "_ct"
                  bodyCtx = (childContext context Nothing)
                    { bound = Map.insert (localId bId bLvl) { name: bVar, goType: outElemGoTy }
                        (Map.insert (localId aId aLvl) { name: aVar, goType: outElemGoTy } context.bound)
                    , mbExpectedGoType = Just TypeUint32
                    }
                  rBody = translate bodyCtx (rXs.nextId + 1) grouped.body
                  tagExpr = case rBody.exprType of
                    TypeUint32 -> rBody.expr
                    _ -> GoCall (GoVar "uint32") [ GoSelector (boxGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType) "IntVal" ]
                  cmpClosure = GoFuncBlock [ Tuple aVar outElemGoTy, Tuple bVar outElemGoTy ]
                    (flattenStmts rBody.stmts
                      <> [ GoAssign tagVar tagExpr
                         , rawGo ("switch " <> tagVar <> " { case " <> orderingLtHash <> ": return -1; case " <> orderingEqHash <> ": return 0; default: return 1 }")
                         ])
                    (TypeInterface "int")
                in Tuple StmtEmpty
                  (Tuple (GoCall (GoSelector (GoVar "gopurs_runtime") "StableSortSlice") [ GoVar bufVar, cmpClosure ]) rBody.nextId)
              _ -> fallbackCmp cmpArg
          _ -> fallbackCmp cmpArg
        Nothing -> Tuple StmtEmpty (Tuple (rawGo "") (rXs.nextId + 1))
    bodyStmts =
      [ inSpec.initStmt
      , GoIfElse (rawGo (curVar <> " == nil")) [ GoReturn (rawGo ("(*" <> nodeTypeStr <> ")(nil)")) ] []
      , rawGo ("var " <> prefix <> "_arr [16]" <> elemTypeStr)
      , rawGo (bufVar <> " := " <> prefix <> "_arr[:0]")
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, elemRead ]) ]
      , sortStmt
      , rawGo (slabVar <> " := make([]" <> nodeTypeStr <> ", len(" <> bufVar <> "))")
      , rawGo ("var " <> resVar <> " *" <> nodeTypeStr)
      , GoForRange ("_i := len(" <> bufVar <> ") - 1; _i >= 0; _i--")
          [ rawGo (slabVar <> "[_i].Rc = 1")
          , rawGo (slabVar <> "[_i].V0 = " <> bufVar <> "[_i]")
          , rawGo (slabVar <> "[_i].V1 = " <> resVar)
          , rawGo (resVar <> " = &" <> slabVar <> "[_i]")
          ]
      ]
  pure
    { stmts: rXs.stmts <> preCmp
    , expr: GoCall (GoFuncLit [] bodyStmts (GoVar resVar) outPtrTy) []
    , exprType: outPtrTy
    , nextId: finalNid
    }

-- ---- 6. Data.List.group & Data.List.groupBy (single-pass contiguous slabs) ----

isScalarEq :: TcoExpr -> Boolean
isScalarEq expr
  | named "Data.Eq" "eqInt" expr || named "Data.Eq" "eqIntImpl" expr = true
  | named "Data.Eq" "eqString" expr || named "Data.Eq" "eqStringImpl" expr = true
  | named "Data.Eq" "eqBoolean" expr || named "Data.Eq" "eqBooleanImpl" expr = true
  | named "Data.Eq" "eqChar" expr || named "Data.Eq" "eqCharImpl" expr = true
  | named "Data.Eq" "eqNumber" expr || named "Data.Eq" "eqNumberImpl" expr = true
  | otherwise = case unwrapTcoExpr expr of
      Accessor dict (GetProp "eq") -> isScalarEq dict
      _ ->
        let Tuple fn sp = collectGoSpine expr
        in case getGoSpineArgs sp of
          [ dict ] | namedPrefix "Data.Eq" "eq" fn -> isScalarEq dict
          _ -> false

emitListGroup :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListGroup translate context@{ codegenStateRef, modNameStr } nextId _expression fn args = do
  { eqArg, isEqDict, xsArg } <- case args of
    [ eqD, xs ] | namedPrefix "Data.List" "group" fn -> Just { eqArg: eqD, isEqDict: true, xsArg: xs }
    [ eqF, xs ] | namedPrefix "Data.List" "groupBy" fn -> Just { eqArg: eqF, isEqDict: false, xsArg: xs }
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    prefix = "listGrp_" <> suffix
    curVar = prefix <> "_cur"
    inSpec = listInputSpec context curVar rXs
    elemTy = inSpec.elemGoTy
    nePtrTy = nonEmptyListPtrType elemTy
    outPtrTy = consPtrType nePtrTy
    outNodeStr = consFullPath nePtrTy
    neNodeStr = nonEmptyFullPath elemTy
    valNodeStr = consFullPath TypeValue
    headValVar = prefix <> "_hv"
    nextValVar = prefix <> "_nv"
    isNativeComparable = elemTy == TypeInt64 || elemTy == TypeString || elemTy == TypeBool || elemTy == TypeFloat64
    fallbackEq =
      let
        rE = translate (childContext context Nothing) (rXs.nextId + 1) eqArg
        eVar = prefix <> "_eq"
        eBox = boxGoExpr codegenStateRef modNameStr rE.expr rE.exprType
        eqFnVal = if isEqDict
          then GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ eBox, GoString "eq" ]
          else eBox
        aBox = boxGoExpr codegenStateRef modNameStr (GoVar headValVar) elemTy
        bBox = boxGoExpr codegenStateRef modNameStr (GoVar nextValVar) elemTy
        cond = GoBinOp "!=" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar eVar, aBox, bBox ]) "IntVal") (GoInt 0)
      in Tuple (rE.stmts <> StmtLeaf (GoAssign eVar eqFnVal) <> StmtLeaf (GoMutate "_" (GoVar eVar)))
        (Tuple [] (Tuple cond (rE.nextId + 1)))
    Tuple preEq (Tuple eqCheckStmts (Tuple eqCondExpr finalNid)) =
      if isScalarEq eqArg && isNativeComparable then
        Tuple StmtEmpty (Tuple [] (Tuple (GoBinOp "==" (GoVar headValVar) (GoVar nextValVar)) (rXs.nextId + 1)))
      else case unwrapTcoExpr eqArg of
        Abs params body ->
          let grouped = collectCurriedAbs params body
          in case NEA.toArray grouped.args of
            [ Tuple aId aLvl, Tuple bId bLvl ] ->
              let
                bodyCtx = (childContext context (Just Boolean))
                  { bound = Map.insert (localId bId bLvl) { name: nextValVar, goType: elemTy }
                      (Map.insert (localId aId aLvl) { name: headValVar, goType: elemTy } context.bound)
                  , mbExpectedGoType = Just TypeBool
                  }
                rBody = translate bodyCtx (rXs.nextId + 1) grouped.body
                cBool = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeBool
              in Tuple StmtEmpty (Tuple (flattenStmts rBody.stmts) (Tuple cBool rBody.nextId))
            _ -> fallbackEq
        _ -> fallbackEq
    boxInnerVal = boxGoExpr codegenStateRef modNameStr (GoVar nextValVar) elemTy
    -- Single forward pass building each NonEmpty group (head + boxed Cons[Value] tail)
    -- with geometric slabs for inner Cons[Value], NonEmpty, and outer Cons[*NonEmpty].
    outHead = prefix <> "_oh"
    outTail = prefix <> "_ot"
    outSlab = prefix <> "_os"
    outIdx = prefix <> "_oi"
    outCap = prefix <> "_oc"
    neSlab = prefix <> "_ns"
    neIdx = prefix <> "_ni"
    neCap = prefix <> "_nc"
    inSlab = prefix <> "_is"
    inIdx = prefix <> "_ii"
    inCap = prefix <> "_ic"
    gHead = prefix <> "_gh"
    gTail = prefix <> "_gt"
    bodyStmts =
      [ inSpec.initStmt
      , rawGo ("var " <> outHead <> " *" <> outNodeStr)
      , rawGo ("var " <> outTail <> " *" <> outNodeStr)
      , rawGo ("var " <> outSlab <> " []" <> outNodeStr)
      , rawGo ("var " <> outIdx <> " int")
      , rawGo (outCap <> " := 64")
      , rawGo ("var " <> neSlab <> " []" <> neNodeStr)
      , rawGo ("var " <> neIdx <> " int")
      , rawGo (neCap <> " := 64")
      , rawGo ("var " <> inSlab <> " []" <> valNodeStr)
      , rawGo ("var " <> inIdx <> " int")
      , rawGo (inCap <> " := 64")
      , GoForRange ("; " <> curVar <> " != nil;")
          ([ GoAssign headValVar (GoSelector (GoVar curVar) "V0")
           , GoMutate curVar (GoSelector (GoVar curVar) "V1")
           , rawGo ("var " <> gHead <> " *" <> valNodeStr)
           , rawGo ("var " <> gTail <> " *" <> valNodeStr)
           , GoForRange ("; " <> curVar <> " != nil;")
               ([ GoAssign nextValVar (GoSelector (GoVar curVar) "V0") ]
                 <> eqCheckStmts
                 <> [ GoIfElse (GoPrefixOp "!" eqCondExpr) [ rawGo "break" ] [] ]
                 <> emitSlabAlloc "_in" valNodeStr inSlab inIdx inCap
                 <> [ GoMutate "_in.V0" boxInnerVal
                    , GoIfElse (rawGo (gTail <> " == nil"))
                        [ rawGo (gHead <> " = _in"), rawGo (gTail <> " = _in") ]
                        [ rawGo (gTail <> ".V1 = _in"), rawGo (gTail <> " = _in") ]
                    , GoMutate curVar (GoSelector (GoVar curVar) "V1")
                    ])
           ]
           <> emitSlabAlloc "_ne" neNodeStr neSlab neIdx neCap
           <> [ GoMutate "_ne.V0" (GoVar headValVar)
              , GoMutate "_ne.V1" (GoBoxStructPointer consHash (GoVar gHead))
              ]
           <> emitSlabAlloc "_on" outNodeStr outSlab outIdx outCap
           <> [ rawGo "_on.V0 = _ne"
              , GoIfElse (rawGo (outTail <> " == nil"))
                  [ rawGo (outHead <> " = _on"), rawGo (outTail <> " = _on") ]
                  [ rawGo (outTail <> ".V1 = _on"), rawGo (outTail <> " = _on") ]
              ])
      ]
  pure
    { stmts: rXs.stmts <> preEq
    , expr: GoCall (GoFuncLit [] bodyStmts (GoVar outHead) outPtrTy) []
    , exprType: outPtrTy
    , nextId: finalNid
    }

-- ---- 7. Data.List.mapMaybe (unboxed flat/direct worker + slabbed forward builder) ----

lookupDirectUnaryFn :: ExprContext -> TcoExpr -> Maybe FunctionInfo
lookupDirectUnaryFn { metadata, modNameStr, moduleFunctions } fnExpr = do
  { mbMod, name } <- qualifiedTarget fnExpr
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  info <-
    if isLocal then Map.lookup (sanitizeName name) moduleFunctions
    else do
      mn <- mbMod
      Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
  if info.arity == 1 && Array.length info.fArgs == 1 then Just info else Nothing

extractListMapMaybe :: TcoExpr -> Maybe { fArg :: TcoExpr, innerXs :: TcoExpr }
extractListMapMaybe expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "mapMaybe" fn
    , [ fArg, innerXs ] <- getGoSpineArgs spine ->
        Just { fArg, innerXs }
  _ -> Nothing

type MapMaybeStep =
  { preStmts :: StmtTree
  , stepStmts :: Array GoExpr
  , valExpr :: GoExpr
  , valGoTy :: GoType
  , okCond :: GoExpr
  , nextId :: Int
  }

-- Compile one `f(cur.V0)` step for `mapMaybe` (either inline 1-arg lambda,
-- direct known 1-arg worker returning flat/ptr/boxed Maybe, or general Apply).
compileMapMaybeStep
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> String
  -> GoType
  -> TcoExpr
  -> MapMaybeStep
compileMapMaybeStep translate context@{ codegenStateRef, modNameStr } nextId prefix curVar inElemGoTy fArg =
  let
    mvVar = prefix <> "_mv"
    extractMaybe :: GoExpr -> GoType -> { bindStmt :: GoExpr, okCond :: GoExpr, valExpr :: GoExpr, valGoTy :: GoType }
    extractMaybe resExpr resTy = case resTy of
      TypeStructValue "Data.Maybe.Maybe" [ innerTy, TypeBool ] ->
        { bindStmt: GoAssign mvVar resExpr
        , okCond: GoSelector (GoVar mvVar) "V1"
        , valExpr: GoSelector (GoVar mvVar) "V0"
        , valGoTy: innerTy
        }
      TypeStructPointer sp | sp.structName == "Constructor_Data_Maybe_Just", [ innerTy ] <- sp.typeArgs ->
        { bindStmt: GoAssign mvVar resExpr
        , okCond: rawGo (mvVar <> " != nil")
        , valExpr: GoSelector (GoVar mvVar) "V0"
        , valGoTy: innerTy
        }
      _ ->
        let boxed = boxGoExpr codegenStateRef modNameStr resExpr resTy
        in
          { bindStmt: GoAssign mvVar boxed
          , okCond: rawGo (mvVar <> ".UnsafePtr != nil")
          , valExpr: rawGo ("(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(" <> mvVar <> ".UnsafePtr).V0")
          , valGoTy: TypeValue
          }
  in case unwrapTcoExpr fArg of
    Abs params body | NEA.length params == 1 ->
      let
        Tuple xId xLvl = NEA.head params
        xVar = prefix <> "_x"
        bodyCtx = (childContext context Nothing)
          { bound = Map.insert (localId xId xLvl) { name: xVar, goType: inElemGoTy } context.bound }
        rBody = translate bodyCtx nextId body
        ex = extractMaybe rBody.expr rBody.exprType
      in
        { preStmts: StmtEmpty
        , stepStmts:
            [ GoAssign xVar (GoSelector (GoVar curVar) "V0")
            , GoMutate "_" (GoVar xVar)
            ] <> flattenStmts rBody.stmts <> [ ex.bindStmt ]
        , valExpr: ex.valExpr
        , valGoTy: ex.valGoTy
        , okCond: ex.okCond
        , nextId: rBody.nextId
        }
    _ -> case lookupDirectUnaryFn context fArg of
      Just info | [ paramTy ] <- info.fArgs ->
        let
          elemCoerced = coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar curVar) "V0") inElemGoTy paramTy
          callExpr = GoCall (GoRef info.reference) [ elemCoerced ]
          ex = extractMaybe callExpr info.fRet
        in
          { preStmts: StmtEmpty
          , stepStmts: [ ex.bindStmt ]
          , valExpr: ex.valExpr
          , valGoTy: ex.valGoTy
          , okCond: ex.okCond
          , nextId
          }
      _ ->
        let
          rF = translate (childContext context Nothing) nextId fArg
          fVar = prefix <> "_fn"
          fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          elemBox = boxGoExpr codegenStateRef modNameStr (GoSelector (GoVar curVar) "V0") inElemGoTy
          callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, elemBox ]
          ex = extractMaybe callExpr TypeValue
        in
          { preStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox) <> StmtLeaf (GoMutate "_" (GoVar fVar))
          , stepStmts: [ ex.bindStmt ]
          , valExpr: ex.valExpr
          , valGoTy: ex.valGoTy
          , okCond: ex.okCond
          , nextId: rF.nextId + 1
          }

emitListMapMaybe :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListMapMaybe translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  guard (namedPrefix "Data.List" "mapMaybe" fn)
  { fArg, xsArg } <- case args of
    [ f, xs ] -> Just { fArg: f, xsArg: xs }
    _ -> Nothing
  let
    rXs = translate (childContext context Nothing) nextId xsArg
    suffix = show rXs.nextId
    prefix = "listMM_" <> suffix
    curVar = prefix <> "_cur"
    inSpec = listInputSpec context curVar rXs
    hintElemGoTy = desiredElemGoType context expression
    step = compileMapMaybeStep translate context (rXs.nextId + 1) prefix curVar inSpec.elemGoTy fArg
    outElemGoTy = if hintElemGoTy /= TypeValue then hintElemGoTy else step.valGoTy
    outPtrTy = consPtrType outElemGoTy
    outVal = coerceGoExpr codegenStateRef modNameStr step.valExpr step.valGoTy outElemGoTy
    iterStmts =
      step.stepStmts
      <> [ GoIfElse step.okCond (emitForwardSlabAppend prefix outElemGoTy outVal) [] ]
    loopStmts =
      [ inSpec.initStmt ]
      <> emitForwardSlabDeclsCap 4 prefix outElemGoTy
      <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") iterStmts ]
  pure
    { stmts: rXs.stmts <> step.preStmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
    , exprType: outPtrTy
    , nextId: step.nextId
    }

-- ---- 8. Data.List.nub / nubBy / nubEq / nubByEq (stack small-set -> hash map, fused over mapMaybe) ----

data NubScalar = NubInt | NubString | NubFloat | NubBool

nubScalarGoType :: NubScalar -> GoType
nubScalarGoType = case _ of
  NubInt -> TypeInt64
  NubString -> TypeString
  NubFloat -> TypeFloat64
  NubBool -> TypeBool

detectNubScalarOrd :: TcoExpr -> Maybe NubScalar
detectNubScalarOrd expr
  | named "Data.Ord" "ordInt" expr || ArraySort.isCanonicalOrdImpl "ordIntImpl" expr = Just NubInt
  | named "Data.Ord" "ordString" expr || ArraySort.isCanonicalOrdImpl "ordStringImpl" expr = Just NubString
  | named "Data.Ord" "ordChar" expr || ArraySort.isCanonicalOrdImpl "ordCharImpl" expr = Just NubString
  | named "Data.Ord" "ordNumber" expr || ArraySort.isCanonicalOrdImpl "ordNumberImpl" expr = Just NubFloat
  | named "Data.Ord" "ordBoolean" expr || ArraySort.isCanonicalOrdImpl "ordBooleanImpl" expr = Just NubBool
  | otherwise = case unwrapTcoExpr expr of
      Accessor dict (GetProp "compare") -> detectNubScalarOrd dict
      _ ->
        let Tuple fn sp = collectGoSpine expr
        in case getGoSpineArgs sp of
          [ dict ] | namedPrefix "Data.Ord" "compare" fn -> detectNubScalarOrd dict
          _ -> Nothing

detectNubScalarEq :: TcoExpr -> Maybe NubScalar
detectNubScalarEq expr
  | named "Data.Eq" "eqInt" expr || named "Data.Eq" "eqIntImpl" expr = Just NubInt
  | named "Data.Eq" "eqString" expr || named "Data.Eq" "eqStringImpl" expr = Just NubString
  | named "Data.Eq" "eqChar" expr || named "Data.Eq" "eqCharImpl" expr = Just NubString
  | named "Data.Eq" "eqNumber" expr || named "Data.Eq" "eqNumberImpl" expr = Just NubFloat
  | named "Data.Eq" "eqBoolean" expr || named "Data.Eq" "eqBooleanImpl" expr = Just NubBool
  | otherwise = case unwrapTcoExpr expr of
      Accessor dict (GetProp "eq") -> detectNubScalarEq dict
      _ ->
        let Tuple fn sp = collectGoSpine expr
        in case getGoSpineArgs sp of
          [ dict ] | namedPrefix "Data.Eq" "eq" fn -> detectNubScalarEq dict
          _ -> Nothing

emitListNub :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListNub translate context@{ codegenStateRef, modNameStr } nextId _expression fn args = do
  { kind, xsArg } <- case args of
    [ ordDict, xs ] | namedPrefix "Data.List" "nub" fn ->
      map (\k -> { kind: k, xsArg: xs }) (detectNubScalarOrd ordDict)
    [ cmpFn, xs ] | namedPrefix "Data.List" "nubBy" fn ->
      map (\k -> { kind: k, xsArg: xs }) (detectNubScalarOrd cmpFn)
    [ eqDict, xs ] | namedPrefix "Data.List" "nubEq" fn ->
      map (\k -> { kind: k, xsArg: xs }) (detectNubScalarEq eqDict)
    [ eqFn, xs ] | namedPrefix "Data.List" "nubByEq" fn ->
      map (\k -> { kind: k, xsArg: xs }) (detectNubScalarEq eqFn)
    _ -> Nothing
  let
    outElemGoTy = nubScalarGoType kind
    outPtrTy = consPtrType outElemGoTy
    elemTypeStr = goTypeToStr outElemGoTy
    emitNubDecls prefix = case kind of
      NubBool ->
        [ rawGo ("var " <> prefix <> "_seenF bool")
        , rawGo ("var " <> prefix <> "_seenT bool")
        ]
      _ ->
        [ rawGo ("var " <> prefix <> "_sarr [8]" <> elemTypeStr)
        , rawGo (prefix <> "_sn := 0")
        , rawGo ("var " <> prefix <> "_smap map[" <> elemTypeStr <> "]struct{}")
        ]
    emitNubAccept prefix vExpr =
      let
        vVar = prefix <> "_v"
        dupVar = prefix <> "_dup"
        sarrVar = prefix <> "_sarr"
        snVar = prefix <> "_sn"
        smapVar = prefix <> "_smap"
        appendStmts = emitForwardSlabAppend prefix outElemGoTy (GoVar vVar)
      in case kind of
        NubBool ->
          [ GoAssign vVar vExpr
          , rawGo ("var " <> dupVar <> " bool")
          , GoIfElse (GoVar vVar)
              [ rawGo (dupVar <> " = " <> prefix <> "_seenT"), rawGo (prefix <> "_seenT = true") ]
              [ rawGo (dupVar <> " = " <> prefix <> "_seenF"), rawGo (prefix <> "_seenF = true") ]
          , GoIfElse (GoPrefixOp "!" (GoVar dupVar)) appendStmts []
          ]
        _ ->
          let
            dedupBody =
              [ GoIfElse (rawGo (smapVar <> " != nil"))
                  [ rawGo ("if _, _ok := " <> smapVar <> "[" <> vVar <> "]; _ok { " <> dupVar <> " = true } else { " <> smapVar <> "[" <> vVar <> "] = struct{}{} }") ]
                  [ GoForRange ("_si := 0; _si < " <> snVar <> "; _si++")
                      [ GoIfElse (rawGo (sarrVar <> "[_si] == " <> vVar))
                          [ rawGo (dupVar <> " = true"), rawGo "break" ]
                          []
                      ]
                  , GoIfElse (GoPrefixOp "!" (GoVar dupVar))
                      [ GoIfElse (rawGo (snVar <> " < 8"))
                          [ rawGo (sarrVar <> "[" <> snVar <> "] = " <> vVar), rawGo (snVar <> "++") ]
                          [ rawGo (smapVar <> " = make(map[" <> elemTypeStr <> "]struct{}, 16)")
                          , GoForRange "_si := 0; _si < 8; _si++"
                              [ rawGo (smapVar <> "[" <> sarrVar <> "[_si]] = struct{}{}") ]
                          , rawGo (smapVar <> "[" <> vVar <> "] = struct{}{}")
                          ]
                      ]
                      []
                  ]
              ]
            checkStmts = case kind of
              NubFloat ->
                -- IEEE-754: NaN != NaN under both ordNumber and eqNumber, so NaN
                -- is never equal to any prior element; -0.0 == +0.0 preserves
                -- first-occurrence sign via Go `==` and map[float64]struct{}.
                [ GoIfElse (rawGo (vVar <> " == " <> vVar)) dedupBody [] ]
              _ -> dedupBody
          in
            [ GoAssign vVar vExpr
            , rawGo (dupVar <> " := false")
            ] <> checkStmts <> [ GoIfElse (GoPrefixOp "!" (GoVar dupVar)) appendStmts [] ]
  case extractListMapMaybe xsArg of
    Just mm ->
      let
        rXs = translate (childContext context Nothing) nextId mm.innerXs
        suffix = show rXs.nextId
        prefix = "listNubMM_" <> suffix
        curVar = prefix <> "_cur"
        inSpec = listInputSpec context curVar rXs
        step = compileMapMaybeStep translate context (rXs.nextId + 1) prefix curVar inSpec.elemGoTy mm.fArg
        valCoerced = coerceGoExpr codegenStateRef modNameStr step.valExpr step.valGoTy outElemGoTy
        iterStmts =
          step.stepStmts
          <> [ GoIfElse step.okCond (emitNubAccept prefix valCoerced) [] ]
        loopStmts =
          [ inSpec.initStmt ]
          <> emitForwardSlabDeclsCap 4 prefix outElemGoTy
          <> emitNubDecls prefix
          <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") iterStmts ]
      in
        pure
          { stmts: rXs.stmts <> step.preStmts
          , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
          , exprType: outPtrTy
          , nextId: step.nextId
          }
    Nothing ->
      let
        rXs = translate (childContext context Nothing) nextId xsArg
        suffix = show rXs.nextId
        prefix = "listNub_" <> suffix
        curVar = prefix <> "_cur"
        inSpec = listInputSpec context curVar rXs
        valCoerced = coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar curVar) "V0") inSpec.elemGoTy outElemGoTy
        shortCircuit =
          if inSpec.elemGoTy == outElemGoTy then
            [ GoIfElse (rawGo (curVar <> " == nil || " <> curVar <> ".V1 == nil")) [ GoReturn (GoVar curVar) ] [] ]
          else
            [ GoIfElse (rawGo (curVar <> " == nil")) [ GoReturn (rawGo ("(*" <> consFullPath outElemGoTy <> ")(nil)")) ] [] ]
        loopStmts =
          [ inSpec.initStmt ]
          <> shortCircuit
          <> emitForwardSlabDeclsCap 4 prefix outElemGoTy
          <> emitNubDecls prefix
          <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") (emitNubAccept prefix valCoerced) ]
      in
        pure
          { stmts: rXs.stmts
          , expr: GoCall (GoFuncLit [] loopStmts (GoVar (prefix <> "_head")) outPtrTy) []
          , exprType: outPtrTy
          , nextId: rXs.nextId + 1
          }

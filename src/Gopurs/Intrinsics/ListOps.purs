module Gopurs.Intrinsics.ListOps
  ( emit
  , fuseLetZipReverse
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Foldable (any)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Intrinsics.ArraySort as ArraySort
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, structPointer)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, ModuleName(..))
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
      Nothing -> case emitListReverse translate context nextId expression fn args of
        Just r -> Just r
        Nothing -> case emitListZipWith translate context nextId expression fn args of
          Just r -> Just r
          Nothing -> case emitListSort translate context nextId expression fn args of
            Just r -> Just r
            Nothing -> case emitListGroup translate context nextId expression fn args of
              Just r -> Just r
              Nothing -> emitListFoldl translate context nextId expression fn args

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

consPtrType :: GoType -> GoType
consPtrType elemTy =
  let c = constructorNames "Data_List_Types" "Cons"
  in structPointer { baseStructName: c.baseStructName, fullName: "Data.List.Types.List", structName: c.structName, symbol: c.symbol } [ elemTy ]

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

-- Extract element GoType of a List expression from its GoType (preferring native
-- `*Cons[T]` to avoid any Rebox!) or its TAST type.
listInputSpec
  :: ExprContext
  -> String
  -> ExprResult
  -> { initStmt :: GoExpr, headVar :: String, elemGoTy :: GoType }
listInputSpec { codegenStateRef, modNameStr } varName res = case res.exprType of
  TypeStructPointer ptr | ptr.structName == "Constructor_Data_List_Types_Cons", [ elemTy ] <- ptr.typeArgs ->
    { initStmt: GoAssign varName res.expr, headVar: varName, elemGoTy: elemTy }
  _ ->
    let
      valConsPtr = consPtrType TypeValue
      coerced = coerceGoExpr codegenStateRef modNameStr res.expr res.exprType valConsPtr
    in
      { initStmt: GoAssign varName coerced, headVar: varName, elemGoTy: TypeValue }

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
        exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr et
      _ -> case mbExpectedExprType >>= elemExprTypeFromListType of
        Just et | isConcreteElem et ->
          exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr et
        _ -> TypeValue
  where
  isConcreteElem = case _ of
    Any -> false
    TypeVar _ -> false
    _ -> true

-- Emit a growing geometric slab allocator statements block appending `valExpr`
-- onto a singly-linked forward-tail `*Cons[outElemTy]` list.
emitForwardSlabAppend :: String -> GoType -> GoExpr -> Array GoExpr
emitForwardSlabAppend prefix outElemTy valExpr =
  let
    nodeTypeStr = consFullPath outElemTy
    slabVar = prefix <> "_slab"
    idxVar = prefix <> "_sidx"
    capVar = prefix <> "_scap"
    nodeVar = prefix <> "_node"
    headVar = prefix <> "_head"
    tailVar = prefix <> "_tail"
    allocNode = GoIfElse (GoBinOp "<" (GoVar idxVar) (GoCall (GoVar "len") [ GoVar slabVar ]))
      [ rawGo (nodeVar <> " = &" <> slabVar <> "[" <> idxVar <> "]")
      , rawGo (idxVar <> "++")
      ]
      [ rawGo (slabVar <> " = make([]" <> nodeTypeStr <> ", " <> capVar <> ")")
      , rawGo (nodeVar <> " = &" <> slabVar <> "[0]")
      , rawGo (idxVar <> " = 1")
      , rawGo ("if " <> capVar <> " < 4096 { " <> capVar <> " <<= 1 }")
      ]
  in
    [ rawGo ("var " <> nodeVar <> " *" <> nodeTypeStr)
    , allocNode
    , rawGo (nodeVar <> ".Rc = 1")
    , GoMutate (nodeVar <> ".V0") valExpr
    , GoIfElse (rawGo (tailVar <> " == nil"))
        [ GoMutate headVar (GoVar nodeVar), GoMutate tailVar (GoVar nodeVar) ]
        [ GoMutate (tailVar <> ".V1") (GoVar nodeVar), GoMutate tailVar (GoVar nodeVar) ]
    ]

emitForwardSlabDecls :: String -> GoType -> Array GoExpr
emitForwardSlabDecls prefix outElemTy =
  let nodeTypeStr = consFullPath outElemTy
  in
    [ rawGo ("var " <> prefix <> "_head *" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_tail *" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_slab []" <> nodeTypeStr)
    , rawGo ("var " <> prefix <> "_sidx int")
    , rawGo (prefix <> "_scap := 64")
    ]

-- ---- 1. Data.List.Types.listMap / functorList.map (including fused map-over-filter) ----

extractListFilter :: TcoExpr -> Maybe { predP :: Tuple (Maybe Ident) Level, predBody :: TcoExpr, innerXs :: TcoExpr }
extractListFilter expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "filter" fn
    , [ predArg, innerXs ] <- getGoSpineArgs spine
    , Abs params body <- unwrapTcoExpr predArg
    , NEA.length params == 1 ->
        Just { predP: NEA.head params, predBody: body, innerXs }
  _ -> Nothing

extractListMap :: TcoExpr -> Maybe { mapP :: Tuple (Maybe Ident) Level, mapBody :: TcoExpr, innerXs :: TcoExpr }
extractListMap expr = case collectGoSpine expr of
  Tuple fn spine ->
    let args = getGoSpineArgs spine
    in case unwrapTcoExpr fn, args of
      _, [ f, innerXs ]
        | namedPrefix "Data.List.Types" "listMap" fn
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      Accessor dict (GetProp "map"), [ f, innerXs ]
        | named "Data.List.Types" "functorList" dict
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      _, [ dict, f, innerXs ]
        | namedPrefix "Data.Functor" "map" fn && named "Data.List.Types" "functorList" dict
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      _, _ -> Nothing

extractListZipWith :: TcoExpr -> Maybe { aP :: Tuple (Maybe Ident) Level, bP :: Tuple (Maybe Ident) Level, zipBody :: TcoExpr, xsA :: TcoExpr, xsB :: TcoExpr }
extractListZipWith expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "zipWith" fn
    , [ f, xsA, xsB ] <- getGoSpineArgs spine
    , Abs params body <- unwrapTcoExpr f ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ aP, bP ] -> Just { aP, bP, zipBody: grouped.body, xsA, xsB }
          _ -> Nothing
  _ -> Nothing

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

-- ---- 5. Data.List.sort & Data.List.sortBy (collect -> slices.Sort / SortStableFunc -> 1-slab rebuild!) ----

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
      , rawGo (bufVar <> " := make([]" <> elemTypeStr <> ", 0, 64)")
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

-- ---- 6. Data.List.group & Data.List.groupBy (single-pass contiguous slabs!) ----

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
          [ GoAssign headValVar (GoSelector (GoVar curVar) "V0")
          , GoMutate curVar (GoSelector (GoVar curVar) "V1")
          , rawGo ("var " <> gHead <> " *" <> valNodeStr)
          , rawGo ("var " <> gTail <> " *" <> valNodeStr)
          , GoForRange ("; " <> curVar <> " != nil;")
              ([ GoAssign nextValVar (GoSelector (GoVar curVar) "V0") ]
                <> eqCheckStmts
                <> [ GoIfElse (GoPrefixOp "!" eqCondExpr) [ rawGo "break" ] []
                   , rawGo ("var _in *" <> valNodeStr)
                   , GoIfElse (GoBinOp "<" (GoVar inIdx) (GoCall (GoVar "len") [ GoVar inSlab ]))
                       [ rawGo ("_in = &" <> inSlab <> "[" <> inIdx <> "]"), rawGo (inIdx <> "++") ]
                       [ rawGo (inSlab <> " = make([]" <> valNodeStr <> ", " <> inCap <> ")")
                       , rawGo ("_in = &" <> inSlab <> "[0]")
                       , rawGo (inIdx <> " = 1")
                       , rawGo ("if " <> inCap <> " < 4096 { " <> inCap <> " <<= 1 }")
                       ]
                   , rawGo "_in.Rc = 1"
                   , GoMutate "_in.V0" boxInnerVal
                   , GoIfElse (rawGo (gTail <> " == nil"))
                       [ rawGo (gHead <> " = _in"), rawGo (gTail <> " = _in") ]
                       [ rawGo (gTail <> ".V1 = _in"), rawGo (gTail <> " = _in") ]
                   , GoMutate curVar (GoSelector (GoVar curVar) "V1")
                   ])
          , rawGo ("var _ne *" <> neNodeStr)
          , GoIfElse (GoBinOp "<" (GoVar neIdx) (GoCall (GoVar "len") [ GoVar neSlab ]))
              [ rawGo ("_ne = &" <> neSlab <> "[" <> neIdx <> "]"), rawGo (neIdx <> "++") ]
              [ rawGo (neSlab <> " = make([]" <> neNodeStr <> ", " <> neCap <> ")")
              , rawGo ("_ne = &" <> neSlab <> "[0]")
              , rawGo (neIdx <> " = 1")
              , rawGo ("if " <> neCap <> " < 4096 { " <> neCap <> " <<= 1 }")
              ]
          , rawGo "_ne.Rc = 1"
          , GoMutate "_ne.V0" (GoVar headValVar)
          , GoMutate "_ne.V1" (GoBoxStructPointer consHash (GoVar gHead))
          , rawGo ("var _on *" <> outNodeStr)
          , GoIfElse (GoBinOp "<" (GoVar outIdx) (GoCall (GoVar "len") [ GoVar outSlab ]))
              [ rawGo ("_on = &" <> outSlab <> "[" <> outIdx <> "]"), rawGo (outIdx <> "++") ]
              [ rawGo (outSlab <> " = make([]" <> outNodeStr <> ", " <> outCap <> ")")
              , rawGo ("_on = &" <> outSlab <> "[0]")
              , rawGo (outIdx <> " = 1")
              , rawGo ("if " <> outCap <> " < 4096 { " <> outCap <> " <<= 1 }")
              ]
          , rawGo "_on.Rc = 1"
          , rawGo "_on.V0 = _ne"
          , GoIfElse (rawGo (outTail <> " == nil"))
              [ rawGo (outHead <> " = _on"), rawGo (outTail <> " = _on") ]
              [ rawGo (outTail <> ".V1 = _on"), rawGo (outTail <> " = _on") ]
          ]
      ]
  pure
    { stmts: rXs.stmts <> preEq
    , expr: GoCall (GoFuncLit [] bodyStmts (GoVar outHead) outPtrTy) []
    , exprType: outPtrTy
    , nextId: finalNid
    }

-- ---- 7. Data.Foldable.foldl foldableList (unboxed + fused over zipWith/map/filter/reverse!) ----

extractListReverse :: TcoExpr -> Maybe TcoExpr
extractListReverse expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "reverse" fn
    , [ inner ] <- getGoSpineArgs spine -> Just inner
  _ -> Nothing

sameLocalExpr :: TcoExpr -> TcoExpr -> Boolean
sameLocalExpr a b = case unwrapTcoExpr a, unwrapTcoExpr b of
  Local _ l1, Local _ l2 -> l1 == l2
  _, _ -> false

extractListFoldlCall
  :: TcoExpr
  -> Maybe
      { accP :: Tuple (Maybe Ident) Level
      , elemP :: Tuple (Maybe Ident) Level
      , body :: TcoExpr
      , initArg :: TcoExpr
      , xsArg :: TcoExpr
      }
extractListFoldlCall expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in do
    { stepArg, initArg, xsArg } <- case unwrapTcoExpr fn, args of
      Accessor dict (GetProp "foldl"), [ step, init, xs ]
        | named "Data.List.Types" "foldableList" dict -> Just { stepArg: step, initArg: init, xsArg: xs }
      _, [ dict, step, init, xs ]
        | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict ->
          Just { stepArg: step, initArg: init, xsArg: xs }
      _, _ -> Nothing
    { accP, elemP, body } <- case unwrapTcoExpr stepArg of
      Abs params b ->
        let grouped = collectCurriedAbs params b
        in case NEA.toArray grouped.args of
          [ a, e ] -> Just { accP: a, elemP: e, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
    pure { accP, elemP, body, initArg, xsArg }

-- Fuse `let mapped = map g (filter p xs) [or map/filter] in foldl f z (zipWith h mapped (reverse mapped))`
-- into a single flat Go slice pass with ZERO intermediate Cons allocations for
-- either `mapped` or `reverse mapped`.
fuseLetZipReverse :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseLetZipReverse translate context@{ codegenStateRef, modNameStr } nextId _mbIdent lvl binding body = do
  guard (not (Set.member "*" context.metadata.sharedRecords))
  let
    Tuple isEffectPure targetBody = case unwrapTcoExpr body of
      EffectPure inner -> Tuple true inner
      _ -> Tuple false body
  foldCall <- extractListFoldlCall targetBody
  zw <- extractListZipWith foldCall.xsArg
  innerRev <- extractListReverse zw.xsB
  guard (isTargetLocal zw.xsA && isTargetLocal innerRev)
  guard (not (usesLevel lvl foldCall.initArg || usesLevel lvl zw.zipBody || usesLevel lvl foldCall.body))
  -- Recognize producer: map g (filter p xs), map g xs, or filter p xs.
  producer <- case extractListMap binding of
    Just mp -> case extractListFilter mp.innerXs of
      Just flt -> Just { mbPred: Just { p: flt.predP, body: flt.predBody }, mbMap: Just { p: mp.mapP, body: mp.mapBody }, srcXs: flt.innerXs }
      Nothing -> Just { mbPred: Nothing, mbMap: Just { p: mp.mapP, body: mp.mapBody }, srcXs: mp.innerXs }
    Nothing -> case extractListFilter binding of
      Just flt -> Just { mbPred: Just { p: flt.predP, body: flt.predBody }, mbMap: Nothing, srcXs: flt.innerXs }
      Nothing -> Nothing
  let
    rSrc = translate (childContext context Nothing) nextId producer.srcXs
    rInit = translate (childContext context Nothing) rSrc.nextId foldCall.initArg
    accGoTy = case rInit.exprType of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeString -> TypeString
      TypeBool -> TypeBool
      _ -> TypeValue
    initExpr = if accGoTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    suffix = show rInit.nextId
    prefix = "listFuseZipRev_" <> suffix
    curVar = prefix <> "_cur"
    inVar = prefix <> "_x"
    bufVar = prefix <> "_buf"
    vaVar = prefix <> "_va"
    vbVar = prefix <> "_vb"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    srcSpec = listInputSpec context curVar rSrc
    -- Translate optional filter predicate and optional map body over srcSpec.elemGoTy.
    Tuple predInfo nid1 = case producer.mbPred of
      Just { p: Tuple pId pLvl, body: pBody } ->
        let
          pCtx = (childContext context (Just Boolean))
            { bound = Map.insert (localId pId pLvl) { name: inVar, goType: srcSpec.elemGoTy } context.bound
            , mbExpectedGoType = Just TypeBool
            }
          rP = translate pCtx (rInit.nextId + 1) pBody
          cond = coerceGoExpr codegenStateRef modNameStr rP.expr rP.exprType TypeBool
        in Tuple (Just { stmts: flattenStmts rP.stmts, cond }) rP.nextId
      Nothing -> Tuple Nothing (rInit.nextId + 1)
    Tuple mapInfo nid2 = case producer.mbMap of
      Just { p: Tuple mId mLvl, body: mBody } ->
        let
          mCtx = (childContext context Nothing)
            { bound = Map.insert (localId mId mLvl) { name: inVar, goType: srcSpec.elemGoTy } context.bound }
          rM = translate mCtx nid1 mBody
        in Tuple { stmts: flattenStmts rM.stmts, expr: rM.expr, elemTy: rM.exprType } rM.nextId
      Nothing -> Tuple { stmts: [], expr: GoVar inVar, elemTy: srcSpec.elemGoTy } nid1
    bufElemTy = mapInfo.elemTy
    appendItemStmts = mapInfo.stmts <> [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, mapInfo.expr ]) ]
    collectBody = case predInfo of
      Just pi ->
        [ GoAssign inVar (GoSelector (GoVar curVar) "V0")
        , GoMutate "_" (GoVar inVar)
        ] <> pi.stmts <> [ GoIfElse pi.cond appendItemStmts [] ]
      Nothing ->
        [ GoAssign inVar (GoSelector (GoVar curVar) "V0")
        , GoMutate "_" (GoVar inVar)
        ] <> appendItemStmts
    Tuple zaId zaLvl = zw.aP
    Tuple zbId zbLvl = zw.bP
    zipCtx = (childContext context Nothing)
      { bound = Map.insert (localId zbId zbLvl) { name: vbVar, goType: bufElemTy }
          (Map.insert (localId zaId zaLvl) { name: vaVar, goType: bufElemTy } context.bound)
      }
    rZip = translate zipCtx nid2 zw.zipBody
    Tuple aId aLvl = foldCall.accP
    Tuple eId eLvl = foldCall.elemP
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rZip.nextId foldCall.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    iVar = prefix <> "_i"
    nVar = prefix <> "_n"
    loopStmts =
      [ srcSpec.initStmt
      , GoAssign bufVar (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr bufElemTy), GoInt 0, GoInt 256 ])
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") collectBody
      , GoAssign nVar (GoCall (GoVar "len") [ GoVar bufVar ])
      , GoAssign accVar initExpr
      , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign vaVar (rawGo (bufVar <> "[" <> iVar <> "]"))
           , GoAssign vbVar (rawGo (bufVar <> "[" <> nVar <> "-1-" <> iVar <> "]"))
           , GoMutate "_" (GoVar vaVar)
           , GoMutate "_" (GoVar vbVar)
           ] <> flattenStmts rZip.stmts
             <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
             <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
    foldExpr = GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
  if isEffectPure && not context.options.inEffectBlock then
    let
      boxedRes = boxGoExpr codegenStateRef modNameStr foldExpr accGoTy
      thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncBlock [ Tuple "_" TypeValue ] [ GoReturn boxedRes ] TypeValue ]
    in
      pure { stmts: rSrc.stmts <> rInit.stmts, expr: thunk, exprType: TypeValue, nextId: rBody.nextId }
  else
    pure { stmts: rSrc.stmts <> rInit.stmts, expr: foldExpr, exprType: accGoTy, nextId: rBody.nextId }
  where
  isTargetLocal e = case unwrapTcoExpr e of
    Local _ l -> l == lvl
    _ -> false

  usesLevel targetLvl (TcoExpr _ syn) = case syn of
    Local _ l -> l == targetLvl
    _ -> any (usesLevel targetLvl) syn

emitListFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListFoldl translate context@{ codegenStateRef, modNameStr } nextId _expression fn args = do
  { stepArg, initArg, xsArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, xs ]
      | named "Data.List.Types" "foldableList" dict -> Just { stepArg: step, initArg: init, xsArg: xs }
    _, [ dict, step, init, xs ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict ->
        Just { stepArg: step, initArg: init, xsArg: xs }
    _, _ -> Nothing
  { accP, elemP, body } <- case unwrapTcoExpr stepArg of
    Abs params b ->
      let grouped = collectCurriedAbs params b
      in case NEA.toArray grouped.args of
        [ a, e ] -> Just { accP: a, elemP: e, body: grouped.body }
        _ -> Nothing
    _ -> Nothing
  let
    rInit = translate (childContext context Nothing) nextId initArg
    accGoTy = case rInit.exprType of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeString -> TypeString
      TypeBool -> TypeBool
      _ -> TypeValue
    initExpr = if accGoTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    Tuple aId aLvl = accP
    Tuple eId eLvl = elemP
  case extractListZipWith xsArg of
    Just zw -> case extractListReverse zw.xsB of
      Just innerB | sameLocalExpr zw.xsA innerB ->
        let
          rA = translate (childContext context Nothing) rInit.nextId zw.xsA
          suffix = show rA.nextId
          prefix = "listFoldZipRev_" <> suffix
          curA = prefix <> "_cur"
          bufVar = prefix <> "_buf"
          iVar = prefix <> "_i"
          nVar = prefix <> "_n"
          va = prefix <> "_va"
          vb = prefix <> "_vb"
          accVar = prefix <> "_acc"
          snapVar = prefix <> "_snap"
          elemVar = prefix <> "_v"
          specA = listInputSpec context curA rA
          Tuple zaId zaLvl = zw.aP
          Tuple zbId zbLvl = zw.bP
          zipCtx = (childContext context Nothing)
            { bound = Map.insert (localId zbId zbLvl) { name: vb, goType: specA.elemGoTy }
                (Map.insert (localId zaId zaLvl) { name: va, goType: specA.elemGoTy } context.bound)
            }
          rZip = translate zipCtx (rA.nextId + 1) zw.zipBody
          bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
            { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
                (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
            , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
            }
          rBody = translate bodyCtx rZip.nextId body
          nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
          loopStmts =
            [ specA.initStmt
            , GoAssign bufVar (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr specA.elemGoTy), GoInt 0, GoInt 256 ])
            , GoForRange ("; " <> curA <> " != nil; " <> curA <> " = " <> curA <> ".V1")
                [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, GoSelector (GoVar curA) "V0" ]) ]
            , GoAssign nVar (GoCall (GoVar "len") [ GoVar bufVar ])
            , GoAssign accVar initExpr
            , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
                ([ GoAssign snapVar (GoVar accVar)
                 , GoMutate "_" (GoVar snapVar)
                 , GoAssign va (rawGo (bufVar <> "[" <> iVar <> "]"))
                 , GoAssign vb (rawGo (bufVar <> "[" <> nVar <> "-1-" <> iVar <> "]"))
                 , GoMutate "_" (GoVar va)
                 , GoMutate "_" (GoVar vb)
                 ] <> flattenStmts rZip.stmts
                   <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
                   <> flattenStmts rBody.stmts
                   <> [ GoMutate accVar nxtAcc ])
            ]
        in
          pure
            { stmts: rInit.stmts <> rA.stmts
            , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
            , exprType: accGoTy
            , nextId: rBody.nextId
            }
      _ ->
        let
          rA = translate (childContext context Nothing) rInit.nextId zw.xsA
          rB = translate (childContext context Nothing) rA.nextId zw.xsB
          suffix = show rB.nextId
          prefix = "listFoldZip_" <> suffix
          curA = prefix <> "_a"
          curB = prefix <> "_b"
          va = prefix <> "_va"
          vb = prefix <> "_vb"
          accVar = prefix <> "_acc"
          snapVar = prefix <> "_snap"
          elemVar = prefix <> "_v"
          specA = listInputSpec context curA rA
          specB = listInputSpec context curB rB
          Tuple zaId zaLvl = zw.aP
          Tuple zbId zbLvl = zw.bP
          zipCtx = (childContext context Nothing)
            { bound = Map.insert (localId zbId zbLvl) { name: vb, goType: specB.elemGoTy }
                (Map.insert (localId zaId zaLvl) { name: va, goType: specA.elemGoTy } context.bound)
            }
          rZip = translate zipCtx (rB.nextId + 1) zw.zipBody
          bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
            { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
                (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
            , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
            }
          rBody = translate bodyCtx rZip.nextId body
          nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
          loopStmts =
            [ specA.initStmt
            , specB.initStmt
            , GoAssign accVar initExpr
            , GoForRange ("; " <> curA <> " != nil && " <> curB <> " != nil; " <> curA <> ", " <> curB <> " = " <> curA <> ".V1, " <> curB <> ".V1")
                ([ GoAssign snapVar (GoVar accVar)
                 , GoMutate "_" (GoVar snapVar)
                 , GoAssign va (GoSelector (GoVar curA) "V0")
                 , GoAssign vb (GoSelector (GoVar curB) "V0")
                 , GoMutate "_" (GoVar va)
                 , GoMutate "_" (GoVar vb)
                 ] <> flattenStmts rZip.stmts
                   <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
                   <> flattenStmts rBody.stmts
                   <> [ GoMutate accVar nxtAcc ])
            ]
        in
          pure
            { stmts: rInit.stmts <> rA.stmts <> rB.stmts
            , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
            , exprType: accGoTy
            , nextId: rBody.nextId
            }
    Nothing -> case extractListReverse xsArg of
      Just innerXs ->
        let
          rXs = translate (childContext context Nothing) rInit.nextId innerXs
          suffix = show rXs.nextId
          prefix = "listFoldRev_" <> suffix
          curVar = prefix <> "_cur"
          bufVar = prefix <> "_buf"
          iVar = prefix <> "_i"
          accVar = prefix <> "_acc"
          snapVar = prefix <> "_snap"
          elemVar = prefix <> "_v"
          inSpec = listInputSpec context curVar rXs
          bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
            { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
                (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
            , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
            }
          rBody = translate bodyCtx (rXs.nextId + 1) body
          nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
          loopStmts =
            [ inSpec.initStmt
            , GoAssign bufVar (GoCall (GoVar "make") [ rawGo ("[]" <> goTypeToStr inSpec.elemGoTy), GoInt 0, GoInt 256 ])
            , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
                [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, GoSelector (GoVar curVar) "V0" ]) ]
            , GoAssign accVar initExpr
            , GoForRange (iVar <> " := len(" <> bufVar <> ") - 1; " <> iVar <> " >= 0; " <> iVar <> "--")
                ([ GoAssign snapVar (GoVar accVar)
                 , GoMutate "_" (GoVar snapVar)
                 , GoAssign elemVar (rawGo (bufVar <> "[" <> iVar <> "]"))
                 , GoMutate "_" (GoVar elemVar)
                 ] <> flattenStmts rBody.stmts
                   <> [ GoMutate accVar nxtAcc ])
            ]
        in
          pure
            { stmts: rInit.stmts <> rXs.stmts
            , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
            , exprType: accGoTy
            , nextId: rBody.nextId
            }
      Nothing -> case extractListMap xsArg of
        Just mp -> case extractListFilter mp.innerXs of
          Just flt ->
            let
              rXs = translate (childContext context Nothing) rInit.nextId flt.innerXs
              suffix = show rXs.nextId
              prefix = "listFoldFiltMap_" <> suffix
              curVar = prefix <> "_cur"
              inVar = prefix <> "_x"
              accVar = prefix <> "_acc"
              snapVar = prefix <> "_snap"
              elemVar = prefix <> "_v"
              inSpec = listInputSpec context curVar rXs
              Tuple pId pLvl = flt.predP
              predCtx = (childContext context (Just Boolean))
                { bound = Map.insert (localId pId pLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound
                , mbExpectedGoType = Just TypeBool
                }
              rPred = translate predCtx (rXs.nextId + 1) flt.predBody
              condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
              Tuple mId mLvl = mp.mapP
              mapCtx = (childContext context Nothing)
                { bound = Map.insert (localId mId mLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound }
              rMap = translate mapCtx rPred.nextId mp.mapBody
              bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
                { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rMap.exprType }
                    (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
                , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
                }
              rBody = translate bodyCtx rMap.nextId body
              nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
              loopStmts =
                [ inSpec.initStmt
                , GoAssign accVar initExpr
                , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
                    ([ GoAssign inVar (GoSelector (GoVar curVar) "V0")
                     , GoMutate "_" (GoVar inVar)
                     ] <> flattenStmts rPred.stmts
                       <> [ GoIfElse condExpr
                              (flattenStmts rMap.stmts
                                <> [ GoAssign elemVar rMap.expr
                                   , GoMutate "_" (GoVar elemVar)
                                   , GoAssign snapVar (GoVar accVar)
                                   , GoMutate "_" (GoVar snapVar)
                                   ]
                                <> flattenStmts rBody.stmts
                                <> [ GoMutate accVar nxtAcc ])
                              []
                          ])
                ]
            in
              pure
                { stmts: rInit.stmts <> rXs.stmts
                , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
                , exprType: accGoTy
                , nextId: rBody.nextId
                }
          Nothing ->
            let
              rXs = translate (childContext context Nothing) rInit.nextId mp.innerXs
              suffix = show rXs.nextId
              prefix = "listFoldMap_" <> suffix
              curVar = prefix <> "_cur"
              inVar = prefix <> "_x"
              accVar = prefix <> "_acc"
              snapVar = prefix <> "_snap"
              elemVar = prefix <> "_v"
              inSpec = listInputSpec context curVar rXs
              Tuple mId mLvl = mp.mapP
              mapCtx = (childContext context Nothing)
                { bound = Map.insert (localId mId mLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound }
              rMap = translate mapCtx (rXs.nextId + 1) mp.mapBody
              bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
                { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rMap.exprType }
                    (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
                , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
                }
              rBody = translate bodyCtx rMap.nextId body
              nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
              loopStmts =
                [ inSpec.initStmt
                , GoAssign accVar initExpr
                , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
                    ([ GoAssign snapVar (GoVar accVar)
                     , GoMutate "_" (GoVar snapVar)
                     , GoAssign inVar (GoSelector (GoVar curVar) "V0")
                     , GoMutate "_" (GoVar inVar)
                     ] <> flattenStmts rMap.stmts
                       <> [ GoAssign elemVar rMap.expr, GoMutate "_" (GoVar elemVar) ]
                       <> flattenStmts rBody.stmts
                       <> [ GoMutate accVar nxtAcc ])
                ]
            in
              pure
                { stmts: rInit.stmts <> rXs.stmts
                , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
                , exprType: accGoTy
                , nextId: rBody.nextId
                }
        Nothing -> case extractListFilter xsArg of
          Just flt ->
            let
              rXs = translate (childContext context Nothing) rInit.nextId flt.innerXs
              suffix = show rXs.nextId
              prefix = "listFoldFilt_" <> suffix
              curVar = prefix <> "_cur"
              accVar = prefix <> "_acc"
              snapVar = prefix <> "_snap"
              elemVar = prefix <> "_v"
              inSpec = listInputSpec context curVar rXs
              Tuple pId pLvl = flt.predP
              predCtx = (childContext context (Just Boolean))
                { bound = Map.insert (localId pId pLvl) { name: elemVar, goType: inSpec.elemGoTy } context.bound
                , mbExpectedGoType = Just TypeBool
                }
              rPred = translate predCtx (rXs.nextId + 1) flt.predBody
              condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
              bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
                { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
                    (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
                , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
                }
              rBody = translate bodyCtx rPred.nextId body
              nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
              loopStmts =
                [ inSpec.initStmt
                , GoAssign accVar initExpr
                , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
                    ([ GoAssign elemVar (GoSelector (GoVar curVar) "V0")
                     , GoMutate "_" (GoVar elemVar)
                     ] <> flattenStmts rPred.stmts
                       <> [ GoIfElse condExpr
                              ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar) ]
                                <> flattenStmts rBody.stmts
                                <> [ GoMutate accVar nxtAcc ])
                              []
                          ])
                ]
            in
              pure
                { stmts: rInit.stmts <> rXs.stmts
                , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
                , exprType: accGoTy
                , nextId: rBody.nextId
                }
          Nothing ->
            let
              rXs = translate (childContext context Nothing) rInit.nextId xsArg
              suffix = show rXs.nextId
              prefix = "listFold_" <> suffix
              curVar = prefix <> "_cur"
              accVar = prefix <> "_acc"
              snapVar = prefix <> "_snap"
              elemVar = prefix <> "_v"
              inSpec = listInputSpec context curVar rXs
              bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
                { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
                    (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
                , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
                }
              rBody = translate bodyCtx (rXs.nextId + 1) body
              nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
              loopStmts =
                [ inSpec.initStmt
                , GoAssign accVar initExpr
                , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
                    ([ GoAssign snapVar (GoVar accVar)
                     , GoMutate "_" (GoVar snapVar)
                     , GoAssign elemVar (GoSelector (GoVar curVar) "V0")
                     , GoMutate "_" (GoVar elemVar)
                     ] <> flattenStmts rBody.stmts
                       <> [ GoMutate accVar nxtAcc ])
                ]
            in
              pure
                { stmts: rInit.stmts <> rXs.stmts
                , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
                , exprType: accGoTy
                , nextId: rBody.nextId
                }

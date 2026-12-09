module Gopurs.Intrinsics.RecordOps
  ( emit
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Literal(..), ModuleName(..), Prop(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..))

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitMerge translate context nextId fn args of
    Just r -> Just r
    Nothing -> emitShowRecord translate context nextId fn args

unwrapFn :: TcoExpr -> TcoExpr
unwrapFn expr = case unwrapTcoExpr expr of
  TypeApp inner _ -> unwrapFn inner
  _ -> expr

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget (unwrapFn expr) of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget (unwrapFn expr) of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

unwrapOpaqueTyped :: CodegenMetadata -> String -> TcoExpr -> TcoExpr
unwrapOpaqueTyped metadata modNameStr expr@(TcoExpr _ syntax) = case syntax of
  Typed ty inner
    | exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr ty == TypeValue ->
        unwrapOpaqueTyped metadata modNameStr inner
  _ -> expr

-- ---- 1. Closed-Record Record.merge / Record.Unsafe.Union.unsafeUnionFn ----

emitMerge :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMerge translate context@{ metadata, modNameStr } nextId fn args = do
  Tuple leftArg rightArg <- case args of
    [ l, r ] | named "Record.Unsafe.Union" "unsafeUnionFn" fn || named "Record.Unsafe.Union" "_unsafeUnionFn" fn -> Just (Tuple l r)
    [ _, _, l, r ] | namedPrefix "Record" "merge" fn -> Just (Tuple l r)
    _ -> Nothing
  let
    rL = translate (childContext context Nothing) nextId (unwrapOpaqueTyped metadata modNameStr leftArg)
    rR = translate (childContext context Nothing) rL.nextId (unwrapOpaqueTyped metadata modNameStr rightArg)
  case rL.exprType, rR.exprType of
    TypeRecord lFields, TypeRecord rFields ->
      let
        lMap = Map.fromFoldable lFields
        rOnly = Array.filter (\(Tuple k _) -> not (Map.member k lMap)) rFields
        mergedFields = Array.sortBy (comparing fst) (lFields <> rOnly)
        mergedType = TypeRecord mergedFields
        suffix = show rR.nextId
        lVar = "recMerge_l_" <> suffix
        rVar = "recMerge_r_" <> suffix
        fieldExprs = map (\(Tuple k _) ->
          if Map.member k lMap then
            Tuple k (GoRecordFieldAccess (GoVar lVar) k)
          else
            Tuple k (GoRecordFieldAccess (GoVar rVar) k)
        ) mergedFields
        mergeCall = GoCall
          (GoFuncBlock [ Tuple lVar rL.exprType, Tuple rVar rR.exprType ]
            [ GoReturn (GoRecordDict mergedType fieldExprs) ]
            mergedType)
          [ rL.expr, rR.expr ]
      in
        Just
          { stmts: rL.stmts <> rR.stmts
          , expr: mergeCall
          , exprType: mergedType
          , nextId: rR.nextId + 1
          }
    _, _ -> Nothing

-- ---- 2. Closed-Record Data.Show.showRecord ----

type ShowField =
  { label :: String
  , showDict :: TcoExpr
  }

extractSymbolLabel :: TcoExpr -> Maybe String
extractSymbolLabel expr = case unwrapTcoExpr expr of
  Lit (LitRecord props) ->
    case Array.find (\(Prop k _) -> k == "reflectSymbol") props of
      Just (Prop _ fnExpr) -> case unwrapTcoExpr fnExpr of
        Abs params body | NEA.length params == 1 -> case unwrapTcoExpr body of
          Lit (LitString s) -> Just s
          _ -> Nothing
        _ -> Nothing
      Nothing -> Nothing
  _ -> Nothing

extractShowRecordFields :: TcoExpr -> Maybe (Array ShowField)
extractShowRecordFields expr
  | named "Data.Show" "showRecordFieldsNil" expr = Just []
  | otherwise = case collectGoSpine expr of
      Tuple fn spine ->
        let args = getGoSpineArgs spine
        in case args of
          [ isSym, showDict ] | namedPrefix "Data.Show" "showRecordFieldsConsNil" fn -> do
            label <- extractSymbolLabel isSym
            Just [ { label, showDict } ]
          [ isSym, tailChain, showDict ] | namedPrefix "Data.Show" "showRecordFieldsCons" fn -> do
            label <- extractSymbolLabel isSym
            rest <- extractShowRecordFields tailChain
            Just (Array.cons { label, showDict } rest)
          _ -> Nothing

extractShowRecordDict :: TcoExpr -> Maybe (Array ShowField)
extractShowRecordDict expr = case collectGoSpine expr of
  Tuple fn spine ->
    case getGoSpineArgs spine of
      [ _, _, fieldsChain ] | namedPrefix "Data.Show" "showRecord" fn ->
        extractShowRecordFields fieldsChain
      _ -> Nothing

emitShowRecord :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitShowRecord translate context@{ metadata, modNameStr } nextId fn args = do
  Tuple fields recArg <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "show"), [ rec ] -> do
      fs <- extractShowRecordDict dict
      Just (Tuple fs rec)
    _, [ dict, rec ] | namedPrefix "Data.Show" "show" fn -> do
      fs <- extractShowRecordDict dict
      Just (Tuple fs rec)
    _, _ -> Nothing
  let
    rRec = translate (childContext context Nothing) nextId (unwrapOpaqueTyped metadata modNameStr recArg)
  if Array.null fields then
    Just
      { stmts: rRec.stmts
      , expr: GoString "{}"
      , exprType: TypeString
      , nextId: rRec.nextId
      }
  else
    let
      suffix = show rRec.nextId
      recVar = "showRec_r_" <> suffix
      sbVar = "showRec_sb_" <> suffix
      recParamTy = case rRec.exprType of
        TypeRecord _ -> rRec.exprType
        _ -> TypeValue
      recArgExpr = case rRec.exprType of
        TypeRecord _ -> rRec.expr
        _ -> boxGoExpr context.codegenStateRef context.modNameStr rRec.expr rRec.exprType
      emitted = emitRecordBody translate context sbVar recVar recParamTy fields (rRec.nextId + 1)
      growBytes = 16 + Array.length fields * 16
      blockStmts =
        [ rawGo ("var " <> sbVar <> " strings.Builder")
        , rawGo (sbVar <> ".Grow(" <> show growBytes <> ")")
        ]
        <> emitted.stmts
        <> [ GoReturn (GoCall (GoSelector (GoVar sbVar) "String") []) ]
      showCall = GoCall (GoFuncBlock [ Tuple recVar recParamTy ] blockStmts TypeString) [ recArgExpr ]
    in
      Just
        { stmts: rRec.stmts <> emitted.outerStmts
        , expr: showCall
        , exprType: TypeString
        , nextId: emitted.nextId
        }

emitRecordBody
  :: TranslateExpr
  -> ExprContext
  -> String
  -> String
  -> GoType
  -> Array ShowField
  -> Int
  -> { outerStmts :: StmtTree, stmts :: Array GoExpr, nextId :: Int }
emitRecordBody translate context@{ codegenStateRef, modNameStr } sbVar recVar recGoTy fields startId =
  let
    recFieldsMap = case recGoTy of
      TypeRecord fs -> Just (Map.fromFoldable fs)
      _ -> Nothing
    step acc (Tuple idx { label, showDict }) =
      let
        prefix = if idx == 0 then "{ " <> label <> ": " else ", " <> label <> ": "
        writePrefix = GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoString prefix ]
        Tuple fieldExpr fieldGoTy = case recFieldsMap of
          Just fm -> case Map.lookup label fm of
            Just ty -> Tuple (GoRecordFieldAccess (GoVar recVar) label) ty
            Nothing -> Tuple (GoRecordAccess (boxGoExpr codegenStateRef modNameStr (GoVar recVar) recGoTy) label) TypeValue
          Nothing -> Tuple (GoRecordAccess (GoVar recVar) label) TypeValue
        formatted = emitShowField translate context sbVar fieldExpr fieldGoTy showDict acc.nextId
      in
        { outerStmts: acc.outerStmts <> formatted.outerStmts
        , stmts: acc.stmts <> [ writePrefix ] <> formatted.stmts
        , nextId: formatted.nextId
        }
    done = foldl step { outerStmts: StmtEmpty, stmts: [], nextId: startId } (Array.mapWithIndex Tuple fields)
    writeSuffix = GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoString " }" ]
  in
    done { stmts = done.stmts <> [ writeSuffix ] }

emitShowField
  :: TranslateExpr
  -> ExprContext
  -> String
  -> GoExpr
  -> GoType
  -> TcoExpr
  -> Int
  -> { outerStmts :: StmtTree, stmts :: Array GoExpr, nextId :: Int }
emitShowField translate context@{ codegenStateRef, modNameStr } sbVar fieldExpr fieldGoTy showDict nextId
  | named "Data.Show" "showInt" showDict =
      let v = coerceGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy TypeInt64
      in { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar "gopurs_runtime") "AppendShowInt") [ GoPrefixOp "&" (GoVar sbVar), v ] ], nextId }
  | named "Data.Show" "showBoolean" showDict =
      let v = coerceGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy TypeBool
      in { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar "gopurs_runtime") "AppendShowBool") [ GoPrefixOp "&" (GoVar sbVar), v ] ], nextId }
  | named "Data.Show" "showString" showDict =
      let v = coerceGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy TypeString
      in { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar "gopurs_runtime") "AppendShowString") [ GoPrefixOp "&" (GoVar sbVar), v ] ], nextId }
  | named "Data.Show" "showNumber" showDict =
      let v = coerceGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy TypeFloat64
      in { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar "gopurs_runtime") "AppendShowNumber") [ GoPrefixOp "&" (GoVar sbVar), v ] ], nextId }
  | named "Data.Show" "showChar" showDict =
      let v = coerceGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy TypeString
      in { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar "gopurs_runtime") "AppendShowChar") [ GoPrefixOp "&" (GoVar sbVar), v ] ], nextId }
  | Just nestedFields <- extractShowRecordDict showDict =
      if Array.null nestedFields then
        { outerStmts: StmtEmpty, stmts: [ GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoString "{}" ] ], nextId }
      else
        let
          subVar = "showRec_sub_" <> show nextId
          subTy = case fieldGoTy of
            TypeRecord _ -> fieldGoTy
            _ -> TypeValue
          subVal = case fieldGoTy of
            TypeRecord _ -> fieldExpr
            _ -> boxGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy
          sub = emitRecordBody translate context sbVar subVar subTy nestedFields (nextId + 1)
        in
          { outerStmts: sub.outerStmts
          , stmts: [ GoAssign subVar subVal ] <> sub.stmts
          , nextId: sub.nextId
          }
  | otherwise =
      let
        rDict = translate (childContext context Nothing) nextId showDict
        dictBox = boxGoExpr codegenStateRef modNameStr rDict.expr rDict.exprType
        fieldBox = boxGoExpr codegenStateRef modNameStr fieldExpr fieldGoTy
        showFn = GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet") [ dictBox, GoString "show" ]
        strVal = GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ showFn, fieldBox ]) "StrVal"
        writeStmt = GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoCall strVal [] ]
      in
        { outerStmts: StmtEmpty
        , stmts: flattenStmts rDict.stmts <> [ writeStmt ]
        , nextId: rDict.nextId
        }

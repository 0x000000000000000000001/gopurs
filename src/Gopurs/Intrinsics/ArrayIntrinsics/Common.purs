module Gopurs.Intrinsics.ArrayIntrinsics.Common
  ( ArrayIntrinsic(..)
  , canUnboxCurriedFold
  , emitCurriedFold
  , isIntArrayFold
  , isNullaryPointerAdtSeed
  , isWholePointerAdt
  , loopNames
  , recordUnboxerFor
  , scalarArrayElement
  , scalarGoTypeOf
  , typedRecordArrayElement
  , typedRecordGoTypeOf
  , unwrapTcoExprExpr
  ) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple)
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), StructPointer, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, registerRecordUnboxer)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data ArrayIntrinsic = MapArray | MapWithIndexArray | FoldlArray | FoldrArray | FilterArray | BindArray
derive instance Eq ArrayIntrinsic
loopNames :: ArrayIntrinsic -> Int -> { arrValName :: String, arrGoName :: String, resGoName :: String, iName :: String, vName :: String }
loopNames intrinsic depth =
  let
    name = case intrinsic of
      MapArray -> "arrayMap"
      MapWithIndexArray -> "mapWithIndex"
      FoldlArray -> "foldlArray"
      FoldrArray -> "foldrArray"
      FilterArray -> "filterImpl"
      BindArray -> "arrayBind"
    iifeName = name <> show depth
  in
    { arrValName: "arr_val_" <> iifeName, arrGoName: "arr_go_" <> iifeName
    , resGoName: "res_go_" <> iifeName, iName: "i_" <> iifeName, vName: "v_" <> iifeName
    }
emitCurriedFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
emitCurriedFold translate context@{ codegenStateRef, modNameStr } nextId fn args =
  let
    translateArgument index argumentId arg =
      let
        result = translate (childContext context Nothing) argumentId arg
        boxed = boxGoExpr codegenStateRef modNameStr result.expr result.exprType
        -- Inspect the fresh-array marker before capture hides it behind a
        -- variable. Its existing ownership proof and normalization stay intact.
        expr = if index == 2 && isIntArrayFold fn args then
          normalizeFreshIntArrayRoundtrip (show result.nextId) boxed
        else boxed
      in result { expr = expr, exprType = TypeValue }
    captured = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: false }
      translateArgument nextId (Array.take 3 args)
    loop = curriedFold context captured
    remaining = Array.drop 3 args
  in
    if Array.null remaining then
      { stmts: captured.stmts, expr: loop, exprType: TypeValue, nextId: captured.nextId }
    else
      let
        resultName = "arrayIntrinsic_result_" <> show captured.nextId
        capturedRemaining = CallArguments.capture { prefix: "arrayIntrinsic_extra_", markUsed: false }
          (\_ argumentId arg ->
            let result = translate (childContext context Nothing) argumentId arg
            in result { expr = boxGoExpr codegenStateRef modNameStr result.expr result.exprType, exprType = TypeValue })
          (captured.nextId + 1) remaining
      in
        { stmts: captured.stmts <> StmtLeaf (GoAssign resultName loop) <> capturedRemaining.stmts
        , expr: applyBoxed (GoVar resultName) capturedRemaining.exprs
        , exprType: TypeValue
        , nextId: capturedRemaining.nextId
        }
-- The general curried fold keeps its boxed accumulator and its existing
-- fresh-filter normalization. Map/filter use the shared native emitter above.
curriedFold :: ExprContext -> Arguments -> GoExpr
curriedFold { depth } accArgs =
  let
    { arrValName, arrGoName, resGoName, vName } = loopNames FoldlArray depth
    fExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0)
    initExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
    loopBody = GoMutate resGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ fExpr, GoVar resGoName, GoVar vName ])
    iifeBody = GoBlock
      [ GoAssign resGoName initExpr
      , GoAssign arrGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ])
      , GoForRange ("_, " <> vName <> " := range " <> arrGoName) [ loopBody ]
      , GoReturn (GoVar resGoName)
      ]
  in GoIIFE arrValName arrExpr iifeBody
canUnboxCurriedFold :: ExprContext -> Array TcoExpr -> Boolean
canUnboxCurriedFold context args = case args of
  [ cb, seed, arr ] ->
    let
      isLambda = case unwrapTcoExpr cb of
        Abs _ _ -> true
        _ -> false
      hasDirectWorker = case Callback.worker context 2 cb of
        Just info -> case info.fArgs of
          [ accTy, _ ] -> accTy == info.fRet && accTy /= TypeValue
          _ -> false
        Nothing -> false
      scalarSeed = (case unwrapTcoExpr seed of
        Lit (LitInt _) -> true
        Lit (LitNumber _) -> true
        Lit (LitBoolean _) -> true
        Lit (LitString _) -> true
        Lit (LitRecord _) -> true
        Lit (LitArray _) -> true
        _ -> false) || scalarGoTypeOf context (getExprType seed) /= Nothing || case getExprType seed of
          Array _ -> true
          _ -> false
      scalarArr = scalarArrayElement context arr /= Nothing
      nativeRecordArr = case getExprType arr of
        Array element -> case exprTypeToGoType context.metadata.sharedRecords context.metadata.pointerAdtPaths context.metadata.enumAdts context.metadata.elidedCtors context.modNameStr element of
          TypeRecord _ -> true
          TypeStructPointer _ -> true
          _ -> false
        _ -> false
    in hasDirectWorker || (isLambda && (scalarSeed || scalarArr || nativeRecordArr))
  _ -> false
unwrapTcoExprExpr :: TcoExpr -> TcoExpr
unwrapTcoExprExpr expr@(TcoExpr _ syntax) = case syntax of
  Typed _ inner -> unwrapTcoExprExpr inner
  _ -> expr
scalarGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
scalarGoTypeOf { metadata, modNameStr } element =
  let scalar = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr element
  in case scalar of
    TypeInt64 -> Just scalar
    TypeFloat64 -> Just scalar
    TypeString -> Just scalar
    TypeBool -> Just scalar
    _ -> Nothing
-- Scalar views are read-only: remove only an explicit Int-array copy and
-- normalize each selected element when producing the fresh result buffer.
scalarArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
scalarArrayElement context expression = case getExprType expression of
  Array element -> scalarGoTypeOf context element
  _ -> Nothing
recordUnboxerFor :: ExprContext -> Array (Tuple String GoType) -> Maybe GoExpr
recordUnboxerFor { codegenStateRef, modNameStr } fields =
  if canBoxTypedRecord fields then Just (registerRecordUnboxer codegenStateRef modNameStr fields)
  else Nothing
typedRecordGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
typedRecordGoTypeOf { metadata, modNameStr } element =
  case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr element of
    ty@(TypeRecord fields) | canBoxTypedRecord fields -> Just ty
    _ -> Nothing
typedRecordArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
typedRecordArrayElement context expression = case getExprType expression of
  Array element -> typedRecordGoTypeOf context element
  _ -> Nothing
-- Require the resolved intrinsic, concrete scalar callback, and a fresh
-- filter array source that actually needs normalizeFreshIntArrayRoundtrip.
-- Other Array Int folds safely use the unboxed emitInlineFoldLambda path.
isIntArrayFold :: TcoExpr -> Array TcoExpr -> Boolean
isIntArrayFold fn args = case unwrapTcoExpr fn, args of
  Var (Qualified (Just (ModuleName "Data.Foldable")) (Ident "foldlArray")), [ callback, seed, arr ] ->
    case extractFuncType callback, unwrapTcoExpr seed of
      Just { fArgs: [ Int, Int ], fRet: Int }, Lit (LitInt _) -> isFilterSource arr
      _, _ -> false
  _, _ -> false
  where
  isFilterSource e = case unwrapTcoExpr e of
    App f _ -> isFilterTarget f
    UncurriedApp f _ -> isFilterTarget f
    _ -> false
  isFilterTarget f = case unwrapTcoExpr f of
    Var (Qualified (Just (ModuleName "Data.Array")) (Ident n)) -> n == "filter" || n == "filterImpl"
    Syn.TypeApp inner _ -> isFilterTarget inner
    _ -> false
normalizeFreshIntArrayRoundtrip :: String -> GoExpr -> GoExpr
normalizeFreshIntArrayRoundtrip suffix expr = case expr of
  GoBoxIntArray (GoUnboxIntArray (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoFreshFilterArray filtered ])) ->
    let
      sourceName = "source_int_array_" <> suffix
      itemsName = "items_int_array_" <> suffix
      indexName = "i_int_array_" <> suffix
      valueName = "v_int_array_" <> suffix
      source = GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ filtered ]
      -- The source runs once, before these IIFE-local names enter scope. The
      -- filter's make/append owns this buffer; do not search through variables,
      -- calls or storage for a marker. Normalize every Value before the fold
      -- to preserve IntVal/tag/pointer semantics of the two original copies.
      body = GoBlock
        [ GoAssign itemsName (GoCall (rawGo "(*[]gopurs_runtime.Value)") [ GoSelector (GoVar sourceName) "UnsafePtr" ])
        , GoForRange (indexName <> ", " <> valueName <> " := range *" <> itemsName)
            [ GoMutate ("(*" <> itemsName <> ")[" <> indexName <> "]")
                (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector (GoVar valueName) "IntVal" ])
            ]
        , GoReturn (GoVar sourceName)
        ]
    in
      GoIIFE sourceName source body
  _ -> expr
lookupPointerAdtInfo :: PointerAdtPaths -> String -> Maybe { ctorName :: String, arity :: Int, sharedPairs :: Array (Array ExprType) }
lookupPointerAdtInfo ptrPaths fullName = case Map.lookup fullName ptrPaths of
  Just info -> Just info
  Nothing -> Map.lookup (fullName <> "$Dict") ptrPaths
isWholePointerAdt :: PointerAdtPaths -> StructPointer -> Boolean
isWholePointerAdt ptrPaths ptr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info ->
    String.stripSuffix (Pattern ("_" <> info.ctorName)) ptr.structName /= Nothing
      || ptr.structName == ("Constructor_" <> info.ctorName)
  Nothing -> false
isNullaryPointerAdtSeed
  :: PointerAdtPaths
  -> Map.Map String { vars :: Array String, fields :: Array ExprType }
  -> String
  -> StructPointer
  -> TcoExpr
  -> Boolean
isNullaryPointerAdtSeed ptrPaths ctorTypes modNameStr ptr seedExpr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info -> case unwrapTcoExpr seedExpr of
    CtorSaturated _ _ _ (Ident ctorName) [] -> ctorName /= info.ctorName
    Var (Qualified mbMod (Ident ctorName)) | ctorName /= info.ctorName ->
      let
        modKey = case mbMod of
          Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
          Nothing -> modNameStr
      in case Map.lookup (modKey <> "." <> ctorName) ctorTypes of
        Just ctorInfo -> Array.null ctorInfo.fields
        Nothing -> false
    _ -> false
  Nothing -> false

module Gopurs.Opt.Fusion.ArrayTraverseTotal (emit, totalIntegerMaybe, totalInt) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, foldr)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level, Pair(..))

-- A pure function type alone does not permit short circuiting strict traverse:
-- callbacks can still throw, diverge or call foreign code. This deliberately
-- small proof accepts only total integer/boolean expressions and Maybe leaves.
-- Captured locals are already evaluated immutable values, never calls/getters.
totalIntegerMaybe :: Array Level -> TcoExpr -> Boolean
totalIntegerMaybe parameters expression = case unwrapTcoExpr expression of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Just") [ Tuple _ value ] -> totalInt parameters value
  Branch branches otherwise -> all (\(Pair condition result) -> totalBoolean parameters condition && totalIntegerMaybe parameters result) branches
    && totalIntegerMaybe parameters otherwise
  _ -> false

totalInt :: Array Level -> TcoExpr -> Boolean
totalInt parameters expression = case unwrapTcoExpr expression of
  Local _ level -> Array.elem level parameters || getExprType expression == Int
  Lit (LitInt _) -> true
  PrimOp (Op1 OpIntNegate value) -> totalInt parameters value
  PrimOp (Op1 OpIntBitNot value) -> totalInt parameters value
  PrimOp (Op2 (OpIntNum operator) left right)
    | operator == OpAdd || operator == OpSubtract || operator == OpMultiply || operator == OpMod || operator == OpDivide -> totalInt parameters left && totalInt parameters right
  PrimOp (Op2 operator left right)
    | operator == OpIntBitAnd || operator == OpIntBitOr || operator == OpIntBitXor
    || operator == OpIntBitShiftLeft || operator == OpIntBitShiftRight || operator == OpIntBitZeroFillShiftRight ->
      totalInt parameters left && totalInt parameters right
  UncurriedApp fn args | isTotalIntFn fn -> all (totalInt parameters) args
  App _ _ ->
    let Tuple fn spine = collectGoSpine expression
        args = getGoSpineArgs spine
    in (isTotalIntFn fn && all (totalInt parameters) args)
      || (isEuclideanRingIntFn fn && case args of
            [ dict, a, b ] -> isNamed "Data.EuclideanRing" "euclideanRingInt" dict && totalInt parameters a && totalInt parameters b
            [ a, b ] -> totalInt parameters a && totalInt parameters b
            _ -> false)
  _ -> false
  where
  isNamed m n e = case qualifiedTarget e of
    Just target -> target.mbMod == Just (ModuleName m) && target.name == n
    Nothing -> false
  isTotalIntFn fn = case qualifiedTarget fn of
    Just target -> target.mbMod == Just (ModuleName "Data.EuclideanRing")
      && (target.name == "intMod" || target.name == "intDiv")
    Nothing -> false
  isEuclideanRingIntFn fn = case qualifiedTarget fn of
    Just target -> target.mbMod == Just (ModuleName "Data.EuclideanRing")
      && (target.name == "mod" || target.name == "div")
    Nothing -> false

totalBoolean :: Array Level -> TcoExpr -> Boolean
totalBoolean parameters expression = case unwrapTcoExpr expression of
  Local _ _ -> getExprType expression == Boolean
  Lit (LitBoolean _) -> true
  PrimOp (Op1 OpBooleanNot value) -> totalBoolean parameters value
  PrimOp (Op2 (OpIntOrd _) left right) -> totalInt parameters left && totalInt parameters right
  PrimOp (Op2 (OpBooleanOrd _) left right) -> totalBoolean parameters left && totalBoolean parameters right
  PrimOp (Op2 OpBooleanAnd left right) -> totalBoolean parameters left && totalBoolean parameters right
  PrimOp (Op2 OpBooleanOr left right) -> totalBoolean parameters left && totalBoolean parameters right
  _ -> false

emit :: TranslateExpr -> ExprContext -> Int -> Boolean -> Int -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId indexed callbackOffset args = do
  guard (Array.length args == callbackOffset + 2)
  -- A recursive value can be represented by a delayed cell. Its local read is
  -- not the already evaluated scalar assumed by the totality proof.
  guard (Array.null context.recVars)
  callback <- Array.index args callbackOffset
  inputExpr <- Array.index args (callbackOffset + 1)
  signature <- extractFuncType callback
  let
    inputIsIntArray = getExprType inputExpr == Array Int
    argsMatch = if indexed then
      case signature.fArgs of
        [ Int, Int ] -> true
        [ Int, _ ] -> inputIsIntArray
        _ -> false
      else case signature.fArgs of
        [ Int ] -> true
        [ _ ] -> inputIsIntArray
        _ -> false
  guard argsMatch
  guard (case signature.fRet of
    ADT _ [ "Data", "Maybe", "Maybe" ] [ Int ] -> true
    _ -> false)
  case unwrapTcoExpr callback of
    Abs parameters result -> do
      let grouped = collectCurriedAbs parameters result
      let parametersArray = NEA.toArray grouped.args
      guard (Array.length parametersArray == Array.length signature.fArgs)
      guard (totalIntegerMaybe (map (\(Tuple _ level) -> level) parametersArray) grouped.body)
      pure (emitTotal translate context nextId callbackOffset args parametersArray grouped.body)
    _ -> Nothing

emitTotal :: TranslateExpr -> ExprContext -> Int -> Int -> Array TcoExpr -> Array (Tuple (Maybe Ident) Level) -> TcoExpr -> ExprResult
emitTotal translate context nextId callbackOffset args parameters result =
  let
    -- The admitted dictionaries are pure canonical stdlib instances and the
    -- callback is an adjacent lambda; neither has observable evaluation.
    -- Capture only the array operand.
    inputArg = Array.slice (callbackOffset + 1) (callbackOffset + 2) args
    captured = CallArguments.capture { prefix: "traverseTotal_arg_", markUsed: true }
      (\_ currentId arg -> translate (childContext context Nothing) currentId arg) nextId inputArg
    suffix = show captured.nextId
    valuesName = "traverseTotal_values_" <> suffix
    outputName = "traverseTotal_output_" <> suffix
    indexName = "traverseTotal_index_" <> suffix
    valueName = "traverseTotal_value_" <> suffix
    input = fromMaybe (rawGo "nil") (Array.index captured.exprs 0)
    inputType = fromMaybe TypeValue (Array.index captured.exprTypes 0)
    source = case inputType of
      TypeNativeArray inputElementType -> { expr: input, elementType: inputElementType }
      _ -> { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ input ], elementType: TypeInt64 }
    parameterNames = map (\(Tuple name level) -> localId name level) parameters
    parameterTypes = map (const TypeInt64) parameters
    parameterValues = if Array.length parameters == 2 then
      [ GoCall (GoVar "int64") [ GoVar indexName ], integer (GoVar valueName) source.elementType ]
      else [ integer (GoVar valueName) source.elementType ]
    bindings = Array.zipWith GoAssign parameterNames parameterValues
    boundContext = (childContext context (Just Int))
      { bound = bindParameters (Array.zip parameterNames parameterTypes) context.bound }
    -- The canonical Array/Maybe instance and exact Int callback prove this
    -- result even when the surrounding polymorphic annotation is residual.
    maybeType = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ Array Int ]
    nativeType = exprTypeToGoType context.metadata.sharedRecords context.metadata.pointerAdtPaths
      context.metadata.enumAdts context.metadata.elidedCtors context.modNameStr maybeType
    requested = case context.mbExpectedGoType of
      Nothing -> Just nativeType
      Just expected | expected == nativeType -> Just nativeType
      _ -> Nothing
    prepared name = AdtExprs.prepareSaturatedAs context.metadata context.modNameStr
      (Just (ModuleName "Data.Maybe")) name maybeType requested
    nativeOutput = (AdtExprs.saturatedFieldType (prepared "Just") 0).goType == TypeNativeArray TypeInt64
    elementType = if nativeOutput then TypeInt64 else TypeValue
    outputType = TypeNativeArray elementType
    constructor name fields =
      let
        built = AdtExprs.saturated context.codegenStateRef (prepared name)
          { exprs: fields, exprTypes: map (const (if nativeOutput then outputType else TypeValue)) fields }
      in if nativeOutput then built
        else { expr: boxGoExpr context.codegenStateRef context.modNameStr built.expr built.exprType, exprType: TypeValue }
    failure = constructor "Nothing" []
    success = constructor "Just" [ if nativeOutput then GoVar outputName
        else boxGoExpr context.codegenStateRef context.modNameStr (GoVar outputName) outputType ]
    loop = emitResult translate boundContext captured.nextId failure.expr elementType outputName indexName valuesName result
    body =
      [ GoAssign valuesName source.expr
      , GoAssign outputName (rawGo (goTypeToStr outputType <> "{}"))
      , GoForRange (indexName <> ", " <> valueName <> " := range " <> valuesName)
          ([ GoMutate "_" (GoVar indexName) ] <> bindings <> loop.stmts)
      ]
  in
    { stmts: captured.stmts
    , expr: GoCall (GoFuncLit [] body success.expr success.exprType) []
    , exprType: success.exprType
    , nextId: loop.nextId + 1
    }
  where
  integer expr from = coerceGoExpr context.codegenStateRef context.modNameStr expr from TypeInt64

-- Emit the callback's primitive branches directly into the loop. No per-element
-- closure/Maybe object is needed. On failure we may omit later callbacks only
-- because the complete callback body passed the totality proof above.
emitResult :: TranslateExpr -> ExprContext -> Int -> GoExpr -> GoType -> String -> String -> String -> TcoExpr -> { stmts :: Array GoExpr, nextId :: Int }
emitResult translate context nextId failure elementType outputName indexName valuesName expression = case unwrapTcoExpr expression of
  CtorSaturated _ _ _ (Ident "Nothing") [] -> { stmts: [ GoReturn failure ], nextId }
  CtorSaturated _ _ _ (Ident "Just") [ Tuple _ value ] ->
    let
      translated = translate context nextId value
      outputValue = coerceGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType elementType
    in
      { stmts: flattenStmts translated.stmts <>
          [ GoIfElse (GoBinOp "==" (GoVar indexName) (GoInt 0))
              [ GoMutate outputName (GoCall (GoVar "make") [ rawGo (goTypeToStr (TypeNativeArray elementType)), GoCall (GoVar "len") [ GoVar valuesName ] ]) ] []
          , GoMutate (outputName <> "[" <> indexName <> "]") outputValue
          ]
      , nextId: translated.nextId
      }
  Branch branches otherwise ->
    foldr (\(Pair condition result) remaining ->
      let
        test = translate (childContext context (Just Boolean)) remaining.nextId condition
        yes = emitResult translate context test.nextId failure elementType outputName indexName valuesName result
      in
        { stmts: flattenStmts test.stmts <> [ GoIfElse test.expr yes.stmts remaining.stmts ], nextId: yes.nextId })
      (emitResult translate context nextId failure elementType outputName indexName valuesName otherwise) branches
  -- Unreachable: the complete tree is admitted before any code is emitted.
  _ -> { stmts: [], nextId }

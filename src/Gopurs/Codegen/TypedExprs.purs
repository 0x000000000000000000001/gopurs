module Gopurs.Codegen.TypedExprs (annotated) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set as Set
import Data.String.CodeUnits as CodeUnits
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (isClosureNode)
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (bindFieldFunctionParameters, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.ChurchSum as ChurchSum
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), StructPointer)
import Gopurs.Ast.GoConversions (coerceGoExpr, getUnboxedADTWith)
import Gopurs.Ast.GoTypes (closedRowFields, goTypeOf, instantiateGenericGoType, isCompositeGoType, structFieldGoTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoAnalysis(..), TcoExpr(..), TcoRef(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), Prop(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs, Accessor, App, Branch, CtorSaturated, Let, LetRec, Lit, Local, PrimEffect, Typed, UncurriedApp, UncurriedEffectApp))

annotated :: TranslateExpr -> ExprContext -> Int -> ExprType -> TcoExpr -> ExprResult
annotated translate context@{ metadata, modNameStr, mbExpectedExprType, mbExpectedGoType } nextId rawType expression =
  let
    annotatedGoType = goTypeOf metadata modNameStr type_
    expectedGoType = fromMaybe annotatedGoType mbExpectedGoType
  in
    case unwrapTcoExpr expression, annotatedGoType of
      Lit (LitRecord props), TypeStructPointer pointer ->
        case classDictionary translate context nextId type_ pointer props of
          Just result -> coerceResult context expression expectedGoType result
          Nothing -> coerceResult context expression expectedGoType (translateValue expectedGoType expression)
      Let ident level value body, _ ->
        translateBinding (Let ident level value (annotate effectiveType body))
      LetRec level bindings body, _ ->
        translateBinding (LetRec level bindings (annotate effectiveType body))
      _, _ ->
        let
          result = translateValue expectedGoType expression
          preserveBoxedRecord = case expectedGoType of
            TypeRecord _ -> result.exprType == TypeValue && (mbExpectedGoType == Nothing || mbExpectedExprType == Just Any)
            _ -> false
          -- Open-row workers prove that every use is a known-field read.
          -- Keep their projected native parameter until that read occurs.
          preserveNativeRecord = case type_, unwrapTcoExpr expression, result.exprType of
            Record (Row _ (Just _)), Local _ _, TypeRecord _ -> true
            _, _, _ -> false
          -- An annotation describes the value, not its allocation. A native
          -- sum stays native unless a more precise pointer layout is required.
          preserveNativeSum = expectedGoType == TypeValue && case result.exprType, getUnboxedADTWith metadata.flatSumAdts type_ of
            TypeStructValue actual _, Just (Tuple expected _) -> actual == expected
            _, _ -> false
          -- An erased/uninstantiated TAST annotation (`TypeVar`, `Any`, `TypeApp`)
          -- carries no concrete layout requirement when the consumer did not ask
          -- for `TypeValue`; avoid spuriously boxing native records/sums/scalars
          -- only to unbox them again at the next consumer.
          preserveErasedNative = mbExpectedGoType == Nothing && expectedGoType == TypeValue && isErasedType type_ && case result.exprType of
            TypeRecord _ -> true
            TypeStructValue _ _ -> true
            TypeChurchSum _ _ -> true
            TypeInt64 -> true
            TypeFloat64 -> true
            TypeFloat32 -> true
            TypeBool -> true
            TypeString -> true
            TypeBytes -> true
            TypeNativeArray _ -> true
            _ -> false
          preserveErasedNativeArray = mbExpectedGoType == Nothing && expectedGoType == TypeNativeArray TypeValue && case type_, result.exprType of
            Array innerTy, TypeNativeArray innerGo | isErasedType innerTy && innerGo /= TypeValue -> true
            _, _ -> false
        in
          if preserveBoxedRecord || preserveNativeRecord || preserveNativeSum || preserveErasedNative || preserveErasedNativeArray then result
          else coerceResult context expression expectedGoType result
  where
  -- Inside an immediate effect block, an effect annotation `Effect a` / `ST r a`
  -- on an atomic primitive effect (`UncurriedEffectApp`/`PrimEffect`, e.g. STArray.peek)
  -- describes the executed inner value `a`, not a boxed action thunk.
  isAtomicEffect = case unwrapTcoExpr expression of
    UncurriedEffectApp _ _ -> true
    PrimEffect _ -> true
    _ -> false

  type_ =
    if context.options.inEffectBlock && isAtomicEffect then
      fromMaybe rawType (DirectEffects.effectInnerType rawType)
    else rawType

  effectiveType = case mbExpectedExprType of
    Just existing | containsImpreciseType type_ && not (containsImpreciseType existing) -> existing
    _ -> type_

  -- Translate only the selected branch: translation can register helpers in
  -- codegenStateRef even though the callback has a pure interface.
  translateValue expectedGoType value =
    let
      -- A freshly constructed Tuple or unboxable sum can allocate its final
      -- annotated layout directly. Existing producers keep their representation.
      constructorExpected = case unwrapTcoExpr value, expectedGoType of
        CtorSaturated _ _ _ (Ident "Tuple") _, TypeStructPointer pointer
          | pointer.fullName == "Data.Tuple.Tuple" -> Just expectedGoType
        CtorSaturated _ _ _ _ _, TypeStructValue _ _ -> Just expectedGoType
        Branch _ _, TypeInt64 -> Just TypeInt64
        Branch _ _, TypeRecord fs | not (Array.null fs) -> mbExpectedGoType
        _, TypeChurchSum _ _ -> Just expectedGoType
        _, TypeNativeArray (TypeChurchSum _ _) -> Just expectedGoType
        _, _ -> mbExpectedGoType
      nextExpectedExprType = Just effectiveType
    in
      translate (context { mbExpectedExprType = nextExpectedExprType, mbExpectedGoType = constructorExpected }) nextId value

  -- Move the annotation onto a binding's result while preserving its TCO
  -- annotation, tail position and effect context.
  translateBinding shape = case expression of
    TcoExpr annotation _ ->
      translate (context { mbExpectedExprType = Nothing }) nextId (TcoExpr annotation shape)

annotate :: ExprType -> TcoExpr -> TcoExpr
annotate type_ expression@(TcoExpr annotation _) = TcoExpr annotation (Typed type_ expression)

isErasedType :: ExprType -> Boolean
isErasedType ty = case ty of
  Any -> true
  TypeVar _ -> true
  TypeApp _ _ -> true
  Record row -> case closedRowFields row of
    Nothing -> true
    Just _ -> false
  ForAll _ _ -> not (ChurchSum.isConcreteChurchSumExprType ty)
  ConstrainedType _ _ -> true
  _ -> false

-- Detect polymorphic/erased/unnormalized inner type annotations (such as
-- `Effect b` left behind after inlining `bind`/`pure`) so an inner uninstantiated
-- annotation never overwrites an already-concrete outer `mbExpectedExprType`.
containsImpreciseType :: ExprType -> Boolean
containsImpreciseType ty = case ty of
  Any -> true
  TypeVar _ -> true
  TypeApp _ _ -> true
  ForAll _ _ -> not (ChurchSum.isConcreteChurchSumExprType ty)
  ConstrainedType _ _ -> true
  ADT _ _ args -> anyImpreciseExprType args
  Array inner -> containsImpreciseType inner
  Func args ret -> anyImpreciseExprType args || containsImpreciseType ret
  Record row -> containsImpreciseType row
  Row fields tail -> isJust tail || anyImpreciseField fields
  _ -> false
  where
  anyImpreciseExprType xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just x -> if containsImpreciseType x then true else loop (i + 1)

  anyImpreciseField xs = loop 0
    where
    n = Array.length xs
    loop i
      | i >= n = false
      | otherwise = case Array.index xs i of
          Nothing -> false
          Just (Tuple _ fieldTy) -> if containsImpreciseType fieldTy then true else loop (i + 1)

coerceResult :: ExprContext -> TcoExpr -> GoType -> ExprResult -> ExprResult
coerceResult { metadata, codegenStateRef, modNameStr, mbExpectedGoType } expression expected result =
  case mbExpectedGoType of
    -- Pure workers accepting []int64 / []string / []float64 borrow boxed arrays via
    -- CallArguments.coercePrefixBorrow rather than defensively cloning them.
    Just (TypeNativeArray TypeInt64) | result.exprType == TypeValue -> result
    Just (TypeNativeArray TypeString) | result.exprType == TypeValue -> result
    Just (TypeNativeArray TypeFloat64) | result.exprType == TypeValue -> result
    Just target -> result
      { expr = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType target
      , exprType = target
      }
    Nothing -> inferredResult
  where
  inferredResult = case result.exprType, expected of
    TypeStructPointer _, _ -> result
    TypeStructValue actual _, TypeStructPointer { fullName } | actual == fullName -> result
    TypeFunc _ _, TypeValue -> result
    _, _ ->
      -- A typed callback/application may already produce the canonical boxed
      -- composite. Preserve it here instead of rebuilding records, arrays and
      -- ADTs solely to satisfy an annotation and boxing them at the next use.
      -- Explicit consumer representations still take the branch above.
      if expected == result.exprType || isClosureNode metadata expression
        || (result.exprType == TypeValue && isCompositeGoType expected) then result
      else result
        { expr = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType expected
        , exprType = expected
        }

classDictionary :: TranslateExpr -> ExprContext -> Int -> ExprType -> StructPointer -> Array (Prop TcoExpr) -> Maybe ExprResult
classDictionary translate context@{ metadata, codegenStateRef, modNameStr, bound } nextId type_ pointer props = do
  classInfo <- Map.lookup pointer.fullName metadata.classDeclsFields
  let
    toGoType = goTypeOf metadata modNameStr
    typeArgs =
      if Set.member "*" metadata.sharedRecords then pointer.typeArgs
      else case type_ of
        ADT className _ args ->
          let
            arity = case Map.lookup className metadata.pointerAdtPaths of
              Just info -> info.arity
              Nothing -> Array.length classInfo.vars
          in
            Array.take arity (map toGoType args)
        _ -> map (const TypeValue) classInfo.vars
    instantiations = Map.fromFoldable (Array.zip classInfo.vars typeArgs)
    properties = Map.fromFoldable (map (\(Prop key value) -> Tuple key value) props)
    -- Dictionary layout follows the class declaration, not record source order.
    fields = Array.mapMaybe (\field -> map (\value -> { field, value }) (Map.lookup field.name properties)) classInfo.fields
    translateField acc { field, value } =
      let
        genericType = structFieldGoTypeOf metadata classInfo.vars modNameStr field."type"
        expectedType = instantiateGenericGoType instantiations genericType
        memoThunk = expectedType == TypeValue && isNonTrivialSuperclassThunk field.name value
        fieldContext = (childContext context Nothing)
          { bound = if memoThunk then bound else bindFieldFunctionParameters toGoType bound field."type" value
          , mbExpectedGoType = if memoThunk then Just TypeValue else Nothing
          }
        result = translate fieldContext acc.nextId value
        -- Adapt each field before translating the next one: coercion can
        -- register reboxing helpers in the module's mutable codegen state.
        coerced = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType expectedType
        finalExpr =
          if memoThunk then GoCall (GoSelector (GoVar "gopurs_runtime") "MemoSuperclassThunk") [ coerced ]
          else coerced
      in
        { stmts: acc.stmts <> result.stmts
        , exprs: Array.snoc acc.exprs finalExpr
        , nextId: result.nextId
        }
    translatedFields = foldl translateField { stmts: StmtEmpty, exprs: [], nextId } fields
  pure
    { stmts: translatedFields.stmts
    , expr: GoConstructor (hashString pointer.baseStructName) pointer.symbol pointer.typeArgs translatedFields.exprs
    , exprType: TypeStructPointer pointer
    , nextId: translatedFields.nextId
    }

isNonTrivialSuperclassThunk :: String -> TcoExpr -> Boolean
isNonTrivialSuperclassThunk key value =
  endsWithDigit key && case unwrapTcoExpr value of
    Abs params body@(TcoExpr (TcoAnalysis { usages }) _) ->
      case NEA.toArray params of
        [ Tuple pId pLvl ] ->
          not (Map.member (TcoLocal pId pLvl) usages) && isNonTrivialThunkBody body
        _ -> false
    _ -> false
  where
  endsWithDigit s = case CodeUnits.charAt (CodeUnits.length s - 1) s of
    Just c -> c >= '0' && c <= '9'
    Nothing -> false
  isNonTrivialThunkBody body = case unwrapTcoExpr body of
    App _ _ -> true
    UncurriedApp _ _ -> true
    Lit (LitRecord _) -> true
    CtorSaturated _ _ _ _ _ -> true
    Let _ _ _ _ -> true
    Branch _ _ -> true
    Accessor _ _ -> true
    _ -> false

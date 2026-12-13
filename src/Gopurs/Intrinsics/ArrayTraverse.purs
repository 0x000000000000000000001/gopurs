module Gopurs.Intrinsics.ArrayTraverse
  ( emit
  , recognizeMaybe
  ) where

import Prelude

import Control.Alt ((<|>))
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NonEmptyArray
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Opt.Fusion.ArrayTraverseConst as ArrayTraverseConst
import Gopurs.Opt.Fusion.ArrayTraverseState as ArrayTraverseState
import Gopurs.Opt.Fusion.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoType(..), goTypeToStr, recordFieldName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr, unboxGoExpr, workerResultType)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendOperator(Op1), BackendOperator1(OpIsTag), BackendSyntax(Abs, Accessor, App, Branch, CtorDef, CtorSaturated, Fail, Local, PrimOp, UncurriedAbs, Var), Level, Pair(..))

isTraverseField :: BackendAccessor -> Boolean
isTraverseField = case _ of
  GetProp "traverse" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverse" || ((c == "Traversable" || c == "Traversable$Dict") && idx == 3)
  _ -> false

isTraverseWithIndexField :: BackendAccessor -> Boolean
isTraverseWithIndexField = case _ of
  GetProp "traverseWithIndex" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverseWithIndex" || ((c == "TraversableWithIndex" || c == "TraversableWithIndex$Dict") && idx == 3)
  _ -> false

-- The known Array/Either, Array/Maybe, Array/Identity, Array/State, and constant-functor
-- instances permit a strict loop instead of building intermediate arrays through generic
-- applicative composition. PBO may expose the class method, its static dictionary
-- accessor, or the FFI worker (with either named or inlined canonical methods).
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args =
  case ArrayTraverseState.emit translate context nextId fn args of
    Just result -> Just result
    Nothing -> case ArrayTraverseConst.emit translate context nextId fn args of
      Just result -> Just result
      Nothing -> case emitIdentity translate context nextId fn args of
        Just result -> Just result
        Nothing -> do
          traversal <- recognize fn args
          pure case if traversal.plan.moduleName == "Data.Maybe" then
            ArrayTraverseTotal.emit translate context nextId traversal.indexed traversal.callbackOffset traversal.args
            else Nothing of
              Just result -> result
              Nothing -> case emitInlineMaybeLoop translate context nextId traversal of
                Just result -> result
                Nothing -> emitLoop context traversal (captureArguments translate context nextId traversal)

type ApplicativePlan =
  { moduleName :: String
  , sourceType :: ExprType
  , success :: String
  , failure :: String
  , prefix :: String
  }

type Traversal = { indexed :: Boolean, callbackOffset :: Int, args :: Array TcoExpr, plan :: ApplicativePlan }

type IdentityTraversal = { indexed :: Boolean, callback :: TcoExpr, input :: TcoExpr }

-- Consumers reuse the exact canonical dictionary proof, not the spelling of a
-- traversal method alone. They impose their own saturation/phase restrictions.
recognizeMaybe :: TcoExpr -> Array TcoExpr -> Maybe { indexed :: Boolean, callbackOffset :: Int, args :: Array TcoExpr }
recognizeMaybe fn args = do
  traversal <- recognize fn args
  guard (traversal.plan.moduleName == "Data.Maybe")
  pure { indexed: traversal.indexed, callbackOffset: traversal.callbackOffset, args: traversal.args }

-- These are the canonical library constructors, never inferred from a custom
-- dictionary's shape. The regular ADT emitter handles nullable Maybe layouts.
applicativePlan :: TcoExpr -> Maybe ApplicativePlan
applicativePlan dictionary
  | isNamed "Data.Either" "applicativeEither" dictionary = Just eitherPlan
  | isNamed "Data.Maybe" "applicativeMaybe" dictionary = Just maybePlan
  | otherwise = Nothing

eitherPlan :: ApplicativePlan
eitherPlan =
  { moduleName: "Data.Either"
  , sourceType: ADT "Data.Either.Either" [ "Data", "Either", "Either" ] [ Any, Any ]
  , success: "Right", failure: "Left", prefix: "traverseEither"
  }

maybePlan :: ApplicativePlan
maybePlan =
  { moduleName: "Data.Maybe"
  , sourceType: ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ Any ]
  , success: "Just", failure: "Nothing", prefix: "traverseMaybe"
  }

ffiPlan :: TcoExpr -> TcoExpr -> TcoExpr -> Maybe ApplicativePlan
ffiPlan applyFn mapFn pureFn =
  let
    isEither =
      (isMethod "Control.Apply" "apply" "Data.Either" "applyEither" applyFn || isInlinedEitherApply applyFn)
        && (isMethod "Data.Functor" "map" "Data.Either" "functorEither" mapFn || isInlinedEitherMap mapFn)
        && (isMethod "Control.Applicative" "pure" "Data.Either" "applicativeEither" pureFn || isInlinedEitherPure pureFn)
    isMaybe =
      (isMethod "Control.Apply" "apply" "Data.Maybe" "applyMaybe" applyFn || isInlinedMaybeApply applyFn)
        && (isMethod "Data.Functor" "map" "Data.Maybe" "functorMaybe" mapFn || isInlinedMaybeMap mapFn)
        && (isMethod "Control.Applicative" "pure" "Data.Maybe" "applicativeMaybe" pureFn || isInlinedMaybePure pureFn)
  in
    if isEither then Just eitherPlan
    else if isMaybe then Just maybePlan
    else Nothing

isArrayAppend :: TcoExpr -> Boolean
isArrayAppend expr =
  isMethod "Data.Semigroup" "append" "Data.Semigroup" "semigroupArray" expr
    || isNamed "Data.Semigroup" "concatArray" expr

extractOneArg :: TcoExpr -> Maybe { argLvl :: Level, body :: TcoExpr }
extractOneArg expr = case unwrapTcoExpr expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NonEmptyArray.toArray grouped.args of
      [ Tuple _ argLvl ] -> Just { argLvl, body: grouped.body }
      _ -> Nothing
  UncurriedAbs [ Tuple _ argLvl ] body -> Just { argLvl, body }
  _ -> Nothing

extractTwoArgs :: TcoExpr -> Maybe { arg0Lvl :: Level, arg1Lvl :: Level, body :: TcoExpr }
extractTwoArgs expr = case unwrapTcoExpr expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NonEmptyArray.toArray grouped.args of
      [ Tuple _ arg0Lvl, Tuple _ arg1Lvl ] -> Just { arg0Lvl, arg1Lvl, body: grouped.body }
      _ -> Nothing
  UncurriedAbs [ Tuple _ arg0Lvl, Tuple _ arg1Lvl ] body -> Just { arg0Lvl, arg1Lvl, body }
  _ -> Nothing

isLocalLvl :: Level -> TcoExpr -> Boolean
isLocalLvl lvl expr = case unwrapTcoExpr expr of
  Local _ l -> l == lvl
  _ -> false

isCtorTag :: String -> String -> Level -> TcoExpr -> Boolean
isCtorTag modName ctorName lvl expr = case unwrapTcoExpr expr of
  PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName m)) (Ident c))) scrut) ->
    m == modName && c == ctorName && isLocalLvl lvl scrut
  _ -> false

isCtorField0 :: String -> String -> Level -> TcoExpr -> Boolean
isCtorField0 modName ctorName lvl expr = case unwrapTcoExpr expr of
  Accessor scrut (GetCtorField (Qualified (Just (ModuleName m)) (Ident c)) _ _ _ _ 0) ->
    m == modName && c == ctorName && isLocalLvl lvl scrut
  _ -> false

isCtor0 :: String -> String -> TcoExpr -> Boolean
isCtor0 modName ctorName expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName m)) (Ident c)) _ _ _ [] ->
    m == modName && c == ctorName
  Var (Qualified (Just (ModuleName m)) (Ident c)) ->
    m == modName && c == ctorName
  _ -> false

isCtor1 :: String -> String -> (TcoExpr -> Boolean) -> TcoExpr -> Boolean
isCtor1 modName ctorName checkField expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName m)) (Ident c)) _ _ _ [ Tuple _ v ] ->
    m == modName && c == ctorName && checkField v
  _ -> false

isApp1 :: (TcoExpr -> Boolean) -> (TcoExpr -> Boolean) -> TcoExpr -> Boolean
isApp1 checkFn checkArg expr = case unwrapTcoExpr expr of
  App f args -> case NonEmptyArray.toArray args of
    [ a ] -> checkFn f && checkArg a
    _ -> false
  _ -> false

-- Structural proofs for PBO-inlined `Data.Identity` methods.
isIdentityApplyOrMap :: String -> String -> String -> String -> TcoExpr -> Boolean
isIdentityApplyOrMap clsMod clsMethod dictMod dictName expr =
  isMethod clsMod clsMethod dictMod dictName expr
    || case extractTwoArgs expr of
        Just { arg0Lvl, arg1Lvl, body } -> isApp1 (isLocalLvl arg0Lvl) (isLocalLvl arg1Lvl) body
        Nothing -> false

isIdentityPure :: TcoExpr -> Boolean
isIdentityPure expr =
  isMethod "Control.Applicative" "pure" "Data.Identity" "applicativeIdentity" expr
    || case extractOneArg expr of
        Just { argLvl, body } -> isLocalLvl argLvl body
        Nothing -> false

-- Structural proofs for PBO-inlined `Data.Maybe` methods.
isInlinedMaybePure :: TcoExpr -> Boolean
isInlinedMaybePure expr =
  isNamed "Data.Maybe" "Just" expr
    || case unwrapTcoExpr expr of
        CtorDef _ _ (Ident "Just") [ _ ] -> true
        _ -> case extractOneArg expr of
          Just { argLvl, body } -> isCtor1 "Data.Maybe" "Just" (isLocalLvl argLvl) body
          Nothing -> false

isInlinedMaybeMap :: TcoExpr -> Boolean
isInlinedMaybeMap expr = case extractTwoArgs expr of
  Just { arg0Lvl: fLvl, arg1Lvl: mLvl, body } -> case unwrapTcoExpr body of
    Branch branches def ->
      let
        isJustCase (Pair cond res) =
          isCtorTag "Data.Maybe" "Just" mLvl cond
            && isCtor1 "Data.Maybe" "Just" (isApp1 (isLocalLvl fLvl) (isCtorField0 "Data.Maybe" "Just" mLvl)) res
        isNothingCase (Pair cond res) =
          isCtorTag "Data.Maybe" "Nothing" mLvl cond && isCtor0 "Data.Maybe" "Nothing" res
      in
        case NonEmptyArray.toArray branches of
          [ b0 ] -> isJustCase b0 && isCtor0 "Data.Maybe" "Nothing" def
          [ b0, b1 ] -> isJustCase b0 && isNothingCase b1 && isFail def
          _ -> false
    _ -> false
  Nothing -> false

isInlinedMaybeApply :: TcoExpr -> Boolean
isInlinedMaybeApply expr = case extractTwoArgs expr of
  Just { arg0Lvl: mfLvl, arg1Lvl: mxLvl, body } -> case unwrapTcoExpr body of
    Branch branches def ->
      let
        isInnerJust inner = case unwrapTcoExpr inner of
          Branch innerBs innerDef ->
            let
              isJust2 (Pair cond res) =
                isCtorTag "Data.Maybe" "Just" mxLvl cond
                  && isCtor1 "Data.Maybe" "Just" (isApp1 (isCtorField0 "Data.Maybe" "Just" mfLvl) (isCtorField0 "Data.Maybe" "Just" mxLvl)) res
              isNothing2 (Pair cond res) =
                isCtorTag "Data.Maybe" "Nothing" mxLvl cond && isCtor0 "Data.Maybe" "Nothing" res
            in
              case NonEmptyArray.toArray innerBs of
                [ ib0 ] -> isJust2 ib0 && isCtor0 "Data.Maybe" "Nothing" innerDef
                [ ib0, ib1 ] -> isJust2 ib0 && isNothing2 ib1 && isFail innerDef
                _ -> false
          _ -> false
        isOuterJust (Pair cond res) = isCtorTag "Data.Maybe" "Just" mfLvl cond && isInnerJust res
        isOuterNothing (Pair cond res) = isCtorTag "Data.Maybe" "Nothing" mfLvl cond && isCtor0 "Data.Maybe" "Nothing" res
      in
        case NonEmptyArray.toArray branches of
          [ b0 ] -> isOuterJust b0 && isCtor0 "Data.Maybe" "Nothing" def
          [ b0, b1 ] -> isOuterJust b0 && isOuterNothing b1 && isFail def
          _ -> false
    _ -> false
  Nothing -> false

-- Structural proofs for PBO-inlined `Data.Either` methods.
isInlinedEitherPure :: TcoExpr -> Boolean
isInlinedEitherPure expr =
  isNamed "Data.Either" "Right" expr
    || case unwrapTcoExpr expr of
        CtorDef _ _ (Ident "Right") [ _ ] -> true
        _ -> case extractOneArg expr of
          Just { argLvl, body } -> isCtor1 "Data.Either" "Right" (isLocalLvl argLvl) body
          Nothing -> false

isInlinedEitherMap :: TcoExpr -> Boolean
isInlinedEitherMap expr = case extractTwoArgs expr of
  Just { arg0Lvl: fLvl, arg1Lvl: eLvl, body } -> case unwrapTcoExpr body of
    Branch branches def ->
      let
        isRightCase (Pair cond res) =
          isCtorTag "Data.Either" "Right" eLvl cond
            && isCtor1 "Data.Either" "Right" (isApp1 (isLocalLvl fLvl) (isCtorField0 "Data.Either" "Right" eLvl)) res
        isLeftPass res = isLocalLvl eLvl res
          || isCtor1 "Data.Either" "Left" (isCtorField0 "Data.Either" "Left" eLvl) res
        isLeftCase (Pair cond res) =
          isCtorTag "Data.Either" "Left" eLvl cond && isLeftPass res
      in
        case NonEmptyArray.toArray branches of
          [ b0 ] -> (isRightCase b0 && isLeftPass def) || (isLeftCase b0 && isCtor1 "Data.Either" "Right" (isApp1 (isLocalLvl fLvl) (isCtorField0 "Data.Either" "Right" eLvl)) def)
          [ b0, b1 ] -> ((isRightCase b0 && isLeftCase b1) || (isLeftCase b0 && isRightCase b1)) && isFail def
          _ -> false
    _ -> false
  Nothing -> false

isInlinedEitherApply :: TcoExpr -> Boolean
isInlinedEitherApply expr = case extractTwoArgs expr of
  Just { arg0Lvl: efLvl, arg1Lvl: exLvl, body } -> case unwrapTcoExpr body of
    Branch branches def ->
      let
        isLeftPass lvl res = isLocalLvl lvl res
          || isCtor1 "Data.Either" "Left" (isCtorField0 "Data.Either" "Left" lvl) res
        isInnerRight inner = case unwrapTcoExpr inner of
          Branch innerBs innerDef ->
            let
              isRight2 (Pair cond res) =
                isCtorTag "Data.Either" "Right" exLvl cond
                  && isCtor1 "Data.Either" "Right" (isApp1 (isCtorField0 "Data.Either" "Right" efLvl) (isCtorField0 "Data.Either" "Right" exLvl)) res
              isLeft2 (Pair cond res) =
                isCtorTag "Data.Either" "Left" exLvl cond && isLeftPass exLvl res
            in
              case NonEmptyArray.toArray innerBs of
                [ ib0 ] -> isRight2 ib0 && isLeftPass exLvl innerDef
                [ ib0, ib1 ] -> ((isRight2 ib0 && isLeft2 ib1) || (isLeft2 ib0 && isRight2 ib1)) && isFail innerDef
                _ -> false
          _ -> false
        isOuterRight (Pair cond res) = isCtorTag "Data.Either" "Right" efLvl cond && isInnerRight res
        isOuterLeft (Pair cond res) = isCtorTag "Data.Either" "Left" efLvl cond && isLeftPass efLvl res
      in
        case NonEmptyArray.toArray branches of
          [ b0 ] -> isOuterRight b0 && isLeftPass efLvl def
          [ b0, b1 ] -> ((isOuterRight b0 && isOuterLeft b1) || (isOuterLeft b0 && isOuterRight b1)) && isFail def
          _ -> false
    _ -> false
  Nothing -> false

isFail :: TcoExpr -> Boolean
isFail expr = case unwrapTcoExpr expr of
  Fail _ -> true
  _ -> false

recognizeIdentity :: TcoExpr -> Array TcoExpr -> Maybe IdentityTraversal
recognizeIdentity fn args = case unwrapTcoExpr fn of
  Accessor dictionary acc | isTraverseField acc -> do
    guard (isNamed "Data.Traversable" "traversableArray" dictionary)
    guard (Array.length args == 3)
    applicative <- Array.index args 0
    guard (isNamed "Data.Identity" "applicativeIdentity" applicative)
    callback <- Array.index args 1
    input <- Array.index args 2
    pure { indexed: false, callback, input }
  Accessor dictionary acc | isTraverseWithIndexField acc -> do
    guard (isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary)
    guard (Array.length args == 3)
    applicative <- Array.index args 0
    guard (isNamed "Data.Identity" "applicativeIdentity" applicative)
    callback <- Array.index args 1
    input <- Array.index args 2
    pure { indexed: true, callback, input }
  _ -> do
    { mbMod, name } <- qualifiedTarget fn
    if mbMod == Just (ModuleName "Data.Traversable") && name == "traverseArrayImpl" then do
      guard (Array.length args == 6)
      applyFn <- Array.index args 0
      mapFn <- Array.index args 1
      pureFn <- Array.index args 2
      appendFn <- Array.index args 3
      callback <- Array.index args 4
      input <- Array.index args 5
      guard (isIdentityApplyOrMap "Control.Apply" "apply" "Data.Identity" "applyIdentity" applyFn)
      guard (isIdentityApplyOrMap "Data.Functor" "map" "Data.Identity" "functorIdentity" mapFn)
      guard (isIdentityPure pureFn)
      guard (isArrayAppend appendFn)
      pure { indexed: false, callback, input }
    else do
      let indexed = mbMod == Just (ModuleName "Data.TraversableWithIndex")
      guard (if indexed then name == "traverseWithIndexDefault" || name == "traverseWithIndex"
        else mbMod == Just (ModuleName "Data.Traversable") && name == "traverse")
      guard (Array.length args == 4)
      dictionary <- Array.index args 0
      applicative <- Array.index args 1
      callback <- Array.index args 2
      input <- Array.index args 3
      guard (if indexed then isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary
        else isNamed "Data.Traversable" "traversableArray" dictionary)
      guard (isNamed "Data.Identity" "applicativeIdentity" applicative)
      pure { indexed, callback, input }

-- | Lower `Array` traversal under `Data.Identity` to a direct strict left-to-right
-- | typed slice map loop, eliminating `traverseArrayImpl`'s binary-tree closures
-- | and intermediate array concatenations.
emitIdentity :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIdentity translate context@{ metadata, codegenStateRef, modNameStr } nextId fn args = do
  { indexed, callback, input } <- recognizeIdentity fn args
  let
    toGoType = goTypeOf metadata modNameStr
    inputRes = translate (childContext context Nothing) nextId input
    suffix = show inputRes.nextId
    valuesName = "traverseId_values_" <> suffix
    outputName = "traverseId_output_" <> suffix
    indexName = "traverseId_index_" <> suffix
    valueName = "traverseId_value_" <> suffix
    inputIsInt = getExprType input == Array Int
    source = case inputRes.exprType of
      TypeNativeArray elemTy -> { expr: inputRes.expr, elementType: elemTy }
      _ | inputIsInt ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ inputRes.expr ]
        , elementType: TypeInt64
        }
      _ ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ inputRes.expr ]
        , elementType: TypeValue
        }
    expectedElemExprTy = case context.mbExpectedExprType of
      Just (Array b) -> Just b
      _ -> map _.fRet (extractFuncType callback)
    expectedElemGoTy = case context.mbExpectedGoType of
      Just (TypeNativeArray elemGo) -> Just elemGo
      _ -> case expectedElemExprTy of
        Just b ->
          let g = toGoType b
          in if g /= TypeValue then Just g else Nothing
        Nothing -> Nothing
    expectedArity = if indexed then 2 else 1
    inlineAbs = case unwrapTcoExpr callback of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in if NonEmptyArray.length grouped.args == expectedArity then Just (Tuple (NonEmptyArray.toArray grouped.args) grouped.body) else Nothing
      UncurriedAbs params body | Array.length params == expectedArity ->
        Just (Tuple params body)
      _ -> Nothing
    loopData = case inlineAbs of
      Just (Tuple params body) ->
        let
          paramNames = map (\(Tuple mbId lvl) -> localId mbId lvl) params
          paramTypes = if indexed then [ TypeInt64, source.elementType ] else [ source.elementType ]
          paramBindings =
            if indexed then
              [ GoAssign (fromMaybe "_" (Array.index paramNames 0)) (GoCall (GoVar "int64") [ GoVar indexName ])
              , GoAssign (fromMaybe "_" (Array.index paramNames 1)) (GoVar valueName)
              ]
            else
              [ GoAssign (fromMaybe "_" (Array.index paramNames 0)) (GoVar valueName) ]
          loopCtx = (childContext context expectedElemExprTy)
            { bound = bindParameters (Array.zip paramNames paramTypes) context.bound
            , mbExpectedGoType = expectedElemGoTy
            }
          bodyRes = translate loopCtx (inputRes.nextId + 1) body
          outElemGo = fromMaybe bodyRes.exprType expectedElemGoTy
          elemVal = coerceGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType outElemGo
        in
          { preStmts: StmtEmpty
          , outElemGo
          , loopStmts: paramBindings <> flattenStmts bodyRes.stmts <> [ GoMutate (outputName <> "[" <> indexName <> "]") elemVal ]
          , nextId: bodyRes.nextId
          }
      Nothing ->
        let
          cbRes = translate (childContext context Nothing) (inputRes.nextId + 1) callback
          cbName = "traverseId_cb_" <> suffix
          cbParamTy = case cbRes.exprType of
            TypeFunc fArgs _ -> fromMaybe TypeValue (Array.index fArgs (if indexed then 1 else 0))
            _ -> TypeValue
          cbRetTy = case cbRes.exprType of
            TypeFunc _ r -> r
            _ -> TypeValue
          outElemGo = fromMaybe cbRetTy expectedElemGoTy
          argVal = coerceGoExpr codegenStateRef modNameStr (GoVar valueName) source.elementType cbParamTy
          idxExpr = GoCall (GoVar "int64") [ GoVar indexName ]
          callExpr = case cbRes.exprType of
            TypeFunc _ _ -> GoCall (GoVar cbName) (if indexed then [ idxExpr, argVal ] else [ argVal ])
            _ -> applyBoxed (GoVar cbName)
              (if indexed then [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ idxExpr ], argVal ] else [ argVal ])
          elemVal = coerceGoExpr codegenStateRef modNameStr callExpr cbRetTy outElemGo
          pre = cbRes.stmts <> StmtLeaf (GoAssign cbName cbRes.expr) <> StmtLeaf (GoMutate "_" (GoVar cbName))
        in
          { preStmts: pre
          , outElemGo
          , loopStmts: [ GoMutate (outputName <> "[" <> indexName <> "]") elemVal ]
          , nextId: cbRes.nextId
          }
    outSliceGoType = TypeNativeArray loopData.outElemGo
    bodyStmts =
      [ GoAssign valuesName source.expr
      , GoAssign outputName (GoCall (GoVar "make") [ rawGo (goTypeToStr outSliceGoType), GoCall (GoVar "len") [ GoVar valuesName ] ])
      , GoForRange (indexName <> ", " <> valueName <> " := range " <> valuesName) loopData.loopStmts
      ]
  pure
    { stmts: inputRes.stmts <> loopData.preStmts
    , expr: GoCall (GoFuncLit [] bodyStmts (GoVar outputName) outSliceGoType) []
    , exprType: outSliceGoType
    , nextId: loopData.nextId + 1
    }

recognize :: TcoExpr -> Array TcoExpr -> Maybe Traversal
recognize fn args = do
  traversal <- recognizeForm fn args
  guard (Array.length traversal.args >= traversal.callbackOffset)
  guard (Array.length traversal.args <= traversal.callbackOffset + 2)
  pure traversal

recognizeForm :: TcoExpr -> Array TcoExpr -> Maybe Traversal
recognizeForm fn args = case unwrapTcoExpr fn of
  Accessor dictionary acc | isTraverseField acc -> do
    guard (isNamed "Data.Traversable" "traversableArray" dictionary)
    applicative <- Array.index args 0
    plan <- applicativePlan applicative
    -- Retain the dictionary getter before the supplied arguments, just as for
    -- an ordinary method call. Reading this known field has no extra effects.
    pure { indexed: false, callbackOffset: 2, args: Array.cons dictionary args, plan }
  Accessor dictionary acc | isTraverseWithIndexField acc -> do
    guard (isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary)
    applicative <- Array.index args 0
    plan <- applicativePlan applicative
    pure { indexed: true, callbackOffset: 2, args: Array.cons dictionary args, plan }
  _ -> do
    { mbMod, name } <- qualifiedTarget fn
    if mbMod == Just (ModuleName "Data.Traversable") && name == "traverseArrayImpl" then do
      applyFn <- Array.index args 0
      mapFn <- Array.index args 1
      pureFn <- Array.index args 2
      appendFn <- Array.index args 3
      plan <- ffiPlan applyFn mapFn pureFn
      guard (isArrayAppend appendFn)
      pure { indexed: false, callbackOffset: 4, args, plan }
    else do
      let indexed = mbMod == Just (ModuleName "Data.TraversableWithIndex")
      guard (if indexed then name == "traverseWithIndexDefault" || name == "traverseWithIndex"
        else mbMod == Just (ModuleName "Data.Traversable") && name == "traverse")
      dictionary <- Array.index args 0
      applicative <- Array.index args 1
      guard (if indexed then isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary
        else isNamed "Data.Traversable" "traversableArray" dictionary)
      plan <- applicativePlan applicative
      pure { indexed, callbackOffset: 2, args, plan }

isNamed :: String -> String -> TcoExpr -> Boolean
isNamed mod name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName mod) && target.name == name
  Nothing -> false

isMethod :: String -> String -> String -> String -> TcoExpr -> Boolean
isMethod mod name dictMod dictName expression =
  let
    Tuple fn spine = collectGoSpine expression
    args = getGoSpineArgs spine
  in isNamed mod name fn && case args of
    [ dictionary ] -> isNamed dictMod dictName dictionary
    _ -> false

-- Dictionary getters and callback construction run at the current application
-- stage, including when the input is absent and the result is a reusable closure.
-- Only the callback position may bypass the ordinary boxed function ABI.
captureArguments :: TranslateExpr -> ExprContext -> Int -> Traversal -> Arguments
captureArguments translate context@{ metadata, modNameStr } nextId traversal =
  let
    hasInput = Array.length traversal.args > traversal.callbackOffset + 1
    skipPrefix = hasInput && traversal.callbackOffset == 4
    argsToCapture = if skipPrefix then Array.drop traversal.callbackOffset traversal.args else traversal.args
    effectiveOffset = if skipPrefix then 0 else traversal.callbackOffset
    toGoType = goTypeOf metadata modNameStr
    inputElemGoTy = case Array.index traversal.args (traversal.callbackOffset + 1) of
      Just inArg -> case getExprType inArg of
        Array elemExprTy -> toGoType elemExprTy
        _ -> TypeValue
      Nothing -> TypeValue
    expectedCbRet = case context.mbExpectedExprType of
      Just (ADT "Data.Maybe.Maybe" path [ Array elem ]) -> Just (ADT "Data.Maybe.Maybe" path [ elem ])
      Just (ADT "Data.Either.Either" path [ err, Array elem ]) -> Just (ADT "Data.Either.Either" path [ err, elem ])
      _ -> Nothing
    translateArgument index currentId arg =
      case if index == effectiveOffset then nativeCallback translate context currentId traversal.indexed inputElemGoTy expectedCbRet arg else Nothing of
        Just native -> native
        Nothing -> translate (childContext context Nothing) currentId arg
    captured = CallArguments.capture { prefix: traversal.plan.prefix <> "_arg_", markUsed: true }
      translateArgument nextId argsToCapture
  in
    if skipPrefix then
      captured
        { exprs = Array.replicate traversal.callbackOffset (rawGo "nil") <> captured.exprs
        , exprTypes = Array.replicate traversal.callbackOffset TypeValue <> captured.exprTypes
        }
    else captured

emitLoop :: ExprContext -> Traversal -> Arguments -> ExprResult
emitLoop context@{ metadata, codegenStateRef, modNameStr } { indexed, callbackOffset, args, plan } captured =
  let
    toGoType = goTypeOf metadata modNameStr
    argument index = fromMaybe (rawGo "nil") (Array.index captured.exprs index)
    argumentType index = fromMaybe TypeValue (Array.index captured.exprTypes index)
    hasCallback = Array.length args > callbackOffset
    hasInput = Array.length args > callbackOffset + 1
    callbackType = if hasCallback then argumentType callbackOffset else TypeValue
    callback = if hasCallback then argument callbackOffset else GoVar callbackName
    callbackResultType = case callbackType of
      TypeFunc _ resultType -> resultType
      _ -> TypeValue
    inputIsInt = case Array.index args (callbackOffset + 1) of
      Just inArg -> getExprType inArg == Array Int
      Nothing -> false
    outElemExprTy =
      (Array.index args callbackOffset >>= extractFuncType >>= \sig -> case sig.fRet of
        ADT _ [ "Data", "Maybe", "Maybe" ] [ elem ] -> Just elem
        ADT _ [ "Data", "Either", "Either" ] [ _, elem ] -> Just elem
        _ -> Nothing)
      <|> case context.mbExpectedExprType of
        Just (ADT _ [ "Data", "Maybe", "Maybe" ] [ Array elem ]) -> Just elem
        Just (ADT _ [ "Data", "Either", "Either" ] [ _, Array elem ]) -> Just elem
        _ -> Nothing
    outElemGoTy = case outElemExprTy of
      Just elem -> toGoType elem
      Nothing -> case callbackResultType of
        TypeStructValue "Data.Maybe.Maybe" [ elemGo, TypeBool ] -> elemGo
        TypeStructPointer { fullName: "Data.Maybe.Maybe", typeArgs: [ elemGo ] } -> elemGo
        TypeStructValue "Data.Either.Either" [ _, elemGo, TypeBool ] -> elemGo
        _ -> TypeValue
    outputIsInt = outElemGoTy == TypeInt64
    suffix = show captured.nextId
    callbackName = plan.prefix <> "_callback_" <> suffix
    inputName = plan.prefix <> "_input_" <> suffix
    valuesName = plan.prefix <> "_values_" <> suffix
    outputName = plan.prefix <> "_output_" <> suffix
    indexName = plan.prefix <> "_index_" <> suffix
    valueName = plan.prefix <> "_value_" <> suffix
    resultName = plan.prefix <> "_result_" <> suffix
    errorName = plan.prefix <> "_firstError_" <> suffix
    failedName = plan.prefix <> "_failed_" <> suffix
    input = if hasInput then argument (callbackOffset + 1) else GoVar inputName
    inputType = if hasInput then argumentType (callbackOffset + 1) else TypeValue
    source = case inputType of
      TypeNativeArray elementType -> { expr: input, elementType }
      _ | hasInput && inputIsInt ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ input ]
        , elementType: TypeInt64
        }
      _ ->
        { expr: rawArray input
        , elementType: TypeValue
        }
    adtModule = Just (ModuleName plan.moduleName)
    result = { expr: GoVar resultName, exprType: callbackResultType, stmts: StmtEmpty, nextId: captured.nextId }
    tag name = (AdtExprs.isTag metadata codegenStateRef modNameStr adtModule name result).expr
    payload = AdtExprs.getField metadata codegenStateRef modNameStr
      { moduleName: adtModule, ctorName: plan.success, index: 0 }
      { expr: GoVar resultName, exprType: callbackResultType, sourceType: plan.sourceType }
    -- When returning a typed `Maybe (Array T)` to a caller expecting the native
    -- pointer layout (e.g. `*Just[[]Record]`), construct it directly without
    -- boxing elements into `[]Value` and reboxing back.
    maybeNativeOut =
      if hasInput && plan.moduleName == "Data.Maybe" && outElemGoTy /= TypeValue then
        case outElemExprTy of
          Just elemExpr ->
            let
              maybeType = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ Array elemExpr ]
              nativeType = toGoType maybeType
            in case context.mbExpectedGoType of
              Just expected | expected == nativeType -> Just { maybeType, nativeType }
              _ -> Nothing
          Nothing -> Nothing
      else Nothing
    preparedMaybe name maybeType nativeType = AdtExprs.prepareSaturatedAs metadata modNameStr adtModule name maybeType (Just nativeType)
    nativeMaybeMode = case maybeNativeOut of
      Just { maybeType, nativeType } ->
        let prepJust = preparedMaybe "Just" maybeType nativeType
        in if (AdtExprs.saturatedFieldType prepJust 0).goType == TypeNativeArray outElemGoTy then
            Just { prepJust, prepNothing: preparedMaybe "Nothing" maybeType nativeType, nativeType }
          else Nothing
      Nothing -> Nothing
    maybeStructMode =
      hasInput && plan.moduleName == "Data.Maybe" && outElemGoTy /= TypeValue && case context.mbExpectedGoType of
        Nothing -> true
        Just (TypeStructValue "Data.Maybe.Maybe" [ elemSlot, TypeBool ]) -> elemSlot == TypeNativeArray outElemGoTy
        _ -> false
    maybeStructType = TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGoTy, TypeBool ]
    storedGoType = case nativeMaybeMode of
      Just _ -> outElemGoTy
      Nothing -> if maybeStructMode then outElemGoTy else if outputIsInt then TypeInt64 else TypeValue
    prepared = AdtExprs.prepareSaturated metadata modNameStr adtModule plan.success plan.sourceType
    arrayValue =
      if outputIsInt then
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntArrayRaw") [ GoVar outputName ]
      else
        boxGoExpr codegenStateRef modNameStr (GoVar outputName) (TypeNativeArray TypeValue)
    boxedSuccess =
      let success = AdtExprs.saturated codegenStateRef prepared { exprs: [ arrayValue ], exprTypes: [ TypeValue ] }
      in boxGoExpr codegenStateRef modNameStr success.expr success.exprType
    { retExpr, retGoType, failReturn, needsErrorVar } = case nativeMaybeMode of
      Just { prepJust, prepNothing, nativeType } ->
        let
          okAdt = AdtExprs.saturated codegenStateRef prepJust { exprs: [ GoVar outputName ], exprTypes: [ TypeNativeArray outElemGoTy ] }
          failAdt = AdtExprs.saturated codegenStateRef prepNothing { exprs: [], exprTypes: [] }
        in
          { retExpr: okAdt.expr
          , retGoType: nativeType
          , failReturn: failAdt.expr
          , needsErrorVar: false
          }
      Nothing | maybeStructMode ->
        { retExpr: GoStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGoTy, TypeBool ] [ GoVar outputName, rawGo "true" ]
        , retGoType: maybeStructType
        , failReturn: GoStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGoTy, TypeBool ] [ rawGo "nil", rawGo "false" ]
        , needsErrorVar: false
        }
      Nothing ->
        { retExpr: boxedSuccess
        , retGoType: TypeValue
        , failReturn: GoVar errorName
        , needsErrorVar: true
        }
    indexExpr = GoCall (GoVar "int64") [ GoVar indexName ]
    cbElemParamType = case callbackType of
      TypeFunc fArgs _ -> fromMaybe TypeValue (Array.index fArgs (if indexed then 1 else 0))
      _ -> TypeValue
    value = coerceGoExpr codegenStateRef modNameStr (GoVar valueName) source.elementType cbElemParamType
    callbackCall = case callbackType of
      TypeFunc _ _ -> GoCall callback (if indexed then [ indexExpr, value ] else [ value ])
      _ -> applyBoxed callback
        (if indexed then [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ indexExpr ], value ] else [ value ])
    storedValue =
      if storedGoType /= TypeValue then
        coerceGoExpr codegenStateRef modNameStr payload.expr payload.exprType storedGoType
      else
        boxGoExpr codegenStateRef modNameStr payload.expr payload.exprType
    outputSliceTypeStr = goTypeToStr (TypeNativeArray storedGoType)
    failureBranch =
      if needsErrorVar then
        [ GoIfElse (GoPrefixOp "!" (GoVar failedName))
            [ GoMutate errorName (boxGoExpr codegenStateRef modNameStr (GoVar resultName) callbackResultType)
            , GoMutate failedName (rawGo "true")
            ] []
        ]
      else
        [ GoMutate failedName (rawGo "true") ]
    loop =
      [ GoAssign resultName callbackCall
      , GoIfElse (tag plan.success)
          [ GoMutate (outputName <> "[" <> indexName <> "]") storedValue ]
          [ GoIfElse (tag plan.failure)
              failureBranch
              [ GoCall (GoVar "panic") [ GoString "Failed pattern match" ] ]
          ]
      ]
    -- Keep invoking the callback after Left/Nothing. The original strict map evaluates
    -- every element before sequence selects the first error.
    body =
      [ GoAssign valuesName source.expr
      , GoAssign outputName (GoCall (GoVar "make") [ rawGo outputSliceTypeStr, GoCall (GoVar "len") [ GoVar valuesName ] ])
      ]
      <> (if needsErrorVar then [ GoAssign errorName (rawGo "gopurs_runtime.Value{}") ] else [])
      <> [ GoAssign failedName (rawGo "false")
         , GoForRange (indexName <> ", " <> valueName <> " := range " <> valuesName) loop
         , GoIfElse (GoVar failedName) [ GoReturn failReturn ] []
         ]
    expression = if not hasCallback then
      GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
        [ GoFuncLit [ Tuple callbackName TypeValue, Tuple inputName TypeValue ] body retExpr retGoType ]
      else if not hasInput then
      GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncLit [ Tuple inputName TypeValue ] body retExpr retGoType ]
      else GoCall (GoFuncLit [] body retExpr retGoType) []
  in
    { stmts: captured.stmts
    , expr: expression
    , exprType: if hasCallback && hasInput then retGoType else TypeValue
    , nextId: captured.nextId + 1
    }
  where
  rawArray input = GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ input ]

nativeCallback :: TranslateExpr -> ExprContext -> Int -> Boolean -> GoType -> Maybe ExprType -> TcoExpr -> Maybe ExprResult
nativeCallback translate context@{ metadata, modNameStr } nextId indexed elemTy fallbackRet callback = case unwrapTcoExpr callback of
  Abs args body -> do
    let
      grouped = collectCurriedAbs args body
      parameterTypes = if indexed then [ TypeInt64, elemTy ] else [ elemTy ]
    guard (NonEmptyArray.length grouped.args == Array.length parameterTypes)
    let
      toGoType = goTypeOf metadata modNameStr
      names = map (\(Tuple ident level) -> localId ident level) (NonEmptyArray.toArray grouped.args)
      params = Array.zip names parameterTypes
      bound = bindParameters params context.bound
      expectedResult = map _.fRet (extractFuncType callback) <|> fallbackRet
      expectedGoResult = expectedResult >>= \retTy -> case workerResultType toGoType retTy of
        TypeValue -> Nothing
        TypeStructValue _ slots | Array.all (_ == TypeValue) (Array.dropEnd 1 slots) -> Nothing
        g -> Just g
      result = translate
        (context
          { depth = context.depth + 1
          , bound = bound
          , tcoIdent = Nothing
          , loopCtx = []
          , options = { isTail: true, inEffectBlock: false }
          , mbExpectedExprType = expectedResult
          , mbExpectedGoType = expectedGoResult
          }) nextId grouped.body
    pure
      { stmts: StmtEmpty
      , expr: GoFuncLit params (flattenStmts result.stmts) result.expr result.exprType
      , exprType: TypeFunc parameterTypes result.exprType
      , nextId: result.nextId
      }
  _ -> Nothing

-- | Inline a saturated `Maybe` array traversal whose callback is a literal `Abs`
-- | branching directly into `Just expr` / `Nothing` arms. Writes directly into
-- | `output[idx]` / `failed = true` without constructing a closure or per-element
-- | `struct{V0 T; V1 bool}` wrapper, and borrows `&values[idx]` for record elements
-- | when only fields are read or updated.
emitInlineMaybeLoop :: TranslateExpr -> ExprContext -> Int -> Traversal -> Maybe ExprResult
emitInlineMaybeLoop translate context@{ metadata, codegenStateRef, modNameStr } nextId { indexed, callbackOffset, args, plan } = do
  guard (plan.moduleName == "Data.Maybe")
  guard (Array.length args == callbackOffset + 2)
  callback <- Array.index args callbackOffset
  input <- Array.index args (callbackOffset + 1)
  let expectedArity = if indexed then 2 else 1
  Tuple params cbBody <- case unwrapTcoExpr callback of
    Abs ps body ->
      let grouped = collectCurriedAbs ps body
      in if NonEmptyArray.length grouped.args == expectedArity then Just (Tuple (NonEmptyArray.toArray grouped.args) grouped.body) else Nothing
    UncurriedAbs ps body | Array.length ps == expectedArity -> Just (Tuple ps body)
    _ -> Nothing
  Tuple branches defExpr <- case unwrapTcoExpr cbBody of
    Branch bs d -> Just (Tuple (NonEmptyArray.toArray bs) d)
    _ -> Nothing
  let
    classifyArm arm = case unwrapTcoExpr arm of
      CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> Just Nothing
      CtorDef _ _ (Ident "Nothing") [] -> Just Nothing
      CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Just") [ Tuple _ inner ] -> Just (Just inner)
      _ -> Nothing
  classifiedBranches <- traverse (\(Pair cond arm) -> map (\k -> { cond, arm: k }) (classifyArm arm)) branches
  classifiedDef <- classifyArm defExpr
  let
    toGoType = goTypeOf metadata modNameStr
    inputRes = translate (childContext context Nothing) nextId input
    inputIsInt = getExprType input == Array Int
    source = case inputRes.exprType of
      TypeNativeArray elemTy -> { expr: inputRes.expr, elementType: elemTy }
      _ | inputIsInt ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ inputRes.expr ]
        , elementType: TypeInt64
        }
      _ ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ inputRes.expr ]
        , elementType: TypeValue
        }
    paramNames = map (\(Tuple mbId lvl) -> localId mbId lvl) params
    paramTypes = if indexed then [ TypeInt64, source.elementType ] else [ source.elementType ]
    elemParamName = fromMaybe "_" (Array.index paramNames (if indexed then 1 else 0))
    hintElemExprTy =
      (extractFuncType callback >>= \sig -> case sig.fRet of
        ADT _ [ "Data", "Maybe", "Maybe" ] [ elem ] -> Just elem
        _ -> Nothing)
      <|> case context.mbExpectedExprType of
        Just (ADT _ [ "Data", "Maybe", "Maybe" ] [ Array elem ]) -> Just elem
        _ -> Nothing
    hintElemGoTy = case hintElemExprTy of
      Just elem -> let g = toGoType elem in if g /= TypeValue then Just g else Nothing
      Nothing -> Nothing
    loopBound = bindParameters (Array.zip paramNames paramTypes) context.bound
    condCtx = (childContext context Nothing) { bound = loopBound }
    justCtx = (childContext context hintElemExprTy) { bound = loopBound, mbExpectedGoType = hintElemGoTy }
    translatedBranches = foldl
      (\acc b ->
        let
          cRes = translate condCtx acc.nextId b.cond
          Tuple armRes nextId' = case b.arm of
            Nothing -> Tuple Nothing cRes.nextId
            Just inner ->
              let r = translate justCtx cRes.nextId inner
              in Tuple (Just r) r.nextId
        in
          { nextId: nextId', items: Array.snoc acc.items { cond: cRes, arm: armRes } })
      { nextId: inputRes.nextId + 1, items: [] }
      classifiedBranches
    Tuple translatedDef finalNextId = case classifiedDef of
      Nothing -> Tuple Nothing translatedBranches.nextId
      Just inner ->
        let r = translate justCtx translatedBranches.nextId inner
        in Tuple (Just r) r.nextId
    allJustArmTypes =
      Array.mapMaybe (\b -> map _.exprType b.arm) translatedBranches.items
        <> case translatedDef of
            Just r -> [ r.exprType ]
            Nothing -> []
    uniformArmGoTy = case Array.head allJustArmTypes of
      Just firstTy
        | firstTy /= TypeValue
        , Array.all (_ == firstTy) allJustArmTypes ->
            case firstTy of
              TypeStructPointer _ -> Nothing
              _ -> Just firstTy
      _ -> Nothing
    inferredOutElemGo = hintElemGoTy <|> uniformArmGoTy
  outElemGo <- inferredOutElemGo
  guard (outElemGo /= TypeValue)
  let
    maybeStructType = TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGo, TypeBool ]
    allowedByExpected = case context.mbExpectedGoType of
      Nothing -> true
      Just expected -> expected == maybeStructType
  guard allowedByExpected
  let
    suffix = show inputRes.nextId
    valuesName = plan.prefix <> "_values_" <> suffix
    outputName = plan.prefix <> "_output_" <> suffix
    indexName = plan.prefix <> "_index_" <> suffix
    valueName = plan.prefix <> "_value_" <> suffix
    failedName = plan.prefix <> "_failed_" <> suffix
    armUsesElemSafely = case _ of
      Nothing -> true
      Just r ->
        Array.all (onlyFieldReadsOf elemParamName) (flattenStmts r.stmts) && case r.expr of
          GoRecordUpdateNative _ (GoVar v) updates | v == elemParamName ->
            case flattenElemRecordUpdates elemParamName updates of
              Just flat -> Array.all (\u -> onlyFieldReadsOf elemParamName u.rhs) flat
              Nothing -> false
          other -> onlyFieldReadsOf elemParamName other
    condUsesElemSafely c =
      Array.all (onlyFieldReadsOf elemParamName) (flattenStmts c.stmts)
        && onlyFieldReadsOf elemParamName c.expr
    borrowElemPtr = case source.elementType of
      TypeRecord _ ->
        elemParamName /= "_"
          && Array.all (\b -> condUsesElemSafely b.cond && armUsesElemSafely b.arm) translatedBranches.items
          && armUsesElemSafely translatedDef
      _ -> false
    emitArm = case _ of
      Nothing -> [ GoMutate failedName (rawGo "true") ]
      Just r ->
        let
          flatStmts = flattenStmts r.stmts
          directUpdate = case r.expr of
            GoRecordUpdateNative _ (GoVar v) updates
              | v == elemParamName && r.exprType == outElemGo ->
                  flattenElemRecordUpdates elemParamName updates
            _ -> Nothing
        in
          case directUpdate of
            Just flat | not (Array.null flat) ->
              let
                dstPtr = "__mdst_" <> suffix
                bindDst = GoAssign dstPtr (GoPrefixOp "&" (GoIndex (GoVar outputName) (GoVar indexName)))
                copyBase = GoMutate ("*" <> dstPtr) (if borrowElemPtr then GoPrefixOp "*" (GoVar elemParamName) else GoVar elemParamName)
                fieldWrites = case flat of
                  [ single ] ->
                    [ GoMutate (dstPtr <> "." <> single.path) single.rhs ]
                  many ->
                    Array.mapWithIndex (\k u -> GoAssign ("__mu_" <> show k) u.rhs) many
                      <> Array.mapWithIndex (\k u -> GoMutate (dstPtr <> "." <> u.path) (GoVar ("__mu_" <> show k))) many
              in
                flatStmts <> [ bindDst, copyBase ] <> fieldWrites
            _ ->
              flatStmts <> [ GoMutate (outputName <> "[" <> indexName <> "]") (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType outElemGo) ]
    buildIfChain bs defStmts = Array.foldr
      (\b elseStmts ->
        let
          condExpr = unboxGoExpr codegenStateRef modNameStr b.cond.expr b.cond.exprType TypeBool
          condStmts = flattenStmts b.cond.stmts
          ifStmt = GoIfElse condExpr (emitArm b.arm) elseStmts
        in
          if Array.null condStmts then [ ifStmt ] else condStmts <> [ ifStmt ])
      defStmts
      bs
    elemBinding =
      if borrowElemPtr then
        GoAssign elemParamName (GoPrefixOp "&" (GoIndex (GoVar valuesName) (GoVar indexName)))
      else
        GoAssign elemParamName (GoVar valueName)
    paramBindings =
      if indexed then
        [ GoAssign (fromMaybe "_" (Array.index paramNames 0)) (GoCall (GoVar "int64") [ GoVar indexName ])
        , elemBinding
        ]
      else
        [ elemBinding ]
    rangeHeader =
      if borrowElemPtr then indexName <> " := range " <> valuesName
      else indexName <> ", " <> valueName <> " := range " <> valuesName
    loopStmts = paramBindings <> buildIfChain translatedBranches.items (emitArm translatedDef)
    outputSliceTypeStr = goTypeToStr (TypeNativeArray outElemGo)
    retExpr = GoStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGo, TypeBool ] [ GoVar outputName, rawGo "true" ]
    failReturn = GoStructValue "Data.Maybe.Maybe" [ TypeNativeArray outElemGo, TypeBool ] [ rawGo "nil", rawGo "false" ]
    body =
      [ GoAssign valuesName source.expr
      , GoAssign outputName (GoCall (GoVar "make") [ rawGo outputSliceTypeStr, GoCall (GoVar "len") [ GoVar valuesName ] ])
      , GoAssign failedName (rawGo "false")
      , GoForRange rangeHeader loopStmts
      , GoIfElse (GoVar failedName) [ GoReturn failReturn ] []
      ]
  pure
    { stmts: inputRes.stmts
    , expr: GoCall (GoFuncLit [] body retExpr maybeStructType) []
    , exprType: maybeStructType
    , nextId: finalNextId + 1
    }

onlyFieldReadsOf :: String -> GoExpr -> Boolean
onlyFieldReadsOf ident = go
  where
  go = case _ of
    GoVar v -> v /= ident
    GoRecordFieldAccess (GoVar v) _ | v == ident -> true
    GoRaw r -> not (containsIdent ident r.text)
    GoMutate lhs rhs -> not (containsIdent ident lhs) && go rhs
    GoForRange hdr ss -> not (containsIdent ident hdr) && Array.all go ss
    other -> allGoExprChildren go other

flattenElemRecordUpdates :: String -> Array (Tuple String GoExpr) -> Maybe (Array { path :: String, rhs :: GoExpr })
flattenElemRecordUpdates baseVar updates =
  let
    step acc (Tuple prop val) =
      if Set.member prop acc.seen then Nothing
      else do
        expanded <- expand (GoRecordFieldAccess (GoVar baseVar) prop) (recordFieldName prop) val
        Just { seen: Set.insert prop acc.seen, out: acc.out <> expanded }

    expand expectedOrig prefix = case _ of
      GoRecordUpdateNative _ innerOrig innerUpdates | innerOrig == expectedOrig ->
        map _.out $ foldl
          (\mbA (Tuple p v) -> do
            a <- mbA
            if Set.member p a.seen then Nothing
            else do
              ex <- expand (GoRecordFieldAccess expectedOrig p) (prefix <> "." <> recordFieldName p) v
              Just { seen: Set.insert p a.seen, out: a.out <> ex })
          (Just { seen: Set.empty, out: [] })
          innerUpdates
      other -> Just [ { path: prefix, rhs: other } ]
  in
    map _.out (foldl (\mbAcc u -> mbAcc >>= flip step u) (Just { seen: Set.empty, out: [] }) updates)

module Gopurs.Intrinsics.ArrayIntrinsics
  ( Convention(..)
  , recognize
  , emitCurried
  , emitUncurried
  , module Index
  , module CommonExport
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Index (safeIndex, safeIndexCurried, unsafeIndex, unsafeIndexCurried, unsafeIndexUncurried) as Index
import Gopurs.Codegen.CallAnalysis (CallTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ModuleName(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Common (ArrayIntrinsic(..), canUnboxCurriedFold, emitCurriedFold, isIntArrayFold)
import Gopurs.Intrinsics.ArrayIntrinsics.InlineFold (emitInlineFoldLambda)
import Gopurs.Intrinsics.ArrayIntrinsics.Uncurried (emitBindDefault, emitCurriedFoldr, emitInlineBindLambda, emitInlineFoldrLambda, emitUncurriedDefault)
import Gopurs.Intrinsics.ArrayIntrinsics.Common (ArrayIntrinsic(..)) as CommonExport

data Convention = Curried | Uncurried
-- Preserve each calling convention's name and qualification guards.
recognize :: Convention -> String -> Maybe CallTarget -> Int -> Maybe ArrayIntrinsic
recognize convention modNameStr target count = case target of
  Just { name: "arrayMap" } | count >= 2 -> Just MapArray
  Just { mbMod, name: "mapWithIndexArray" } | count >= 2 && (mbMod == Just (ModuleName "Data.FunctorWithIndex") || (mbMod == Nothing && modNameStr == "Data.FunctorWithIndex")) ->
    Just MapWithIndexArray
  Just { name: "foldlArray" } | count >= 3 -> Just FoldlArray
  Just { name: "foldrArray" } | count >= 3 -> Just FoldrArray
  Just { mbMod, name: "arrayBind" } | count >= 2 && (mbMod == Just (ModuleName "Control.Bind") || (mbMod == Nothing && modNameStr == "Control.Bind")) ->
    Just BindArray
  Just { mbMod, name } | count >= 2 && (mbMod == Just (ModuleName "Data.Array") || (mbMod == Nothing && modNameStr == "Data.Array")) ->
    case convention, name of
      Curried, "filter" -> Just FilterArray
      Uncurried, "filterImpl" -> Just FilterArray
      Curried, "zipWith" | count >= 3 -> Just ZipWithArray
      Uncurried, "zipWithImpl" | count >= 3 -> Just ZipWithArray
      Curried, "any" -> Just AnyArray
      Uncurried, "anyImpl" -> Just AnyArray
      Curried, "all" -> Just AllArray
      Uncurried, "allImpl" -> Just AllArray
      _, _ -> Nothing
  Just { mbMod: Nothing, name } | count >= 2 && modNameStr == "Data_Array" ->
    case convention, name of
      Curried, "any" -> Just AnyArray
      Uncurried, "anyImpl" -> Just AnyArray
      Curried, "all" -> Just AllArray
      Uncurried, "allImpl" -> Just AllArray
      _, _ -> Nothing
  _ -> Nothing
-- Capture the intrinsic's strict prefix in source order. The callback must
-- be constructed once, including when the input array is empty. Surplus
-- curried arguments belong to the application of the intrinsic's result.
emitCurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitCurried translate context@{ codegenStateRef, modNameStr } nextId fn args intrinsic = case intrinsic of
  FoldlArray ->
    if Array.length args == 3 && not (isIntArrayFold fn args) && canUnboxCurriedFold context args then
      emitUncurried translate context nextId args FoldlArray
    else
      emitCurriedFold translate context nextId fn args
  FoldrArray ->
    if Array.length args == 3 then
      case emitInlineFoldrLambda translate context nextId args of
        Just r -> r
        Nothing -> emitCurriedFoldr translate context nextId args
    else
      emitCurriedFoldr translate context nextId args
  _ ->
    let
      arity = if intrinsic == ZipWithArray then 3 else 2
      result = emitUncurried translate context nextId (Array.take arity args) intrinsic
      remaining = Array.drop arity args
    in
      if Array.null remaining then result
      else
        let
          name = "arrayIntrinsic_result_" <> show result.nextId
          extras = CallArguments.capture { prefix: "arrayIntrinsic_extra_", markUsed: false }
            (\_ currentId arg ->
              let value = translate (childContext context Nothing) currentId arg
              in value { expr = boxGoExpr codegenStateRef modNameStr value.expr value.exprType, exprType = TypeValue })
            (result.nextId + 1) remaining
        in
          { stmts: result.stmts <> StmtLeaf (GoAssign name (boxGoExpr codegenStateRef modNameStr result.expr result.exprType)) <> extras.stmts
          , expr: applyBoxed (GoVar name) extras.exprs, exprType: TypeValue, nextId: extras.nextId }
-- Native arrays and callback signatures are preserved on this path.
emitUncurried :: TranslateExpr -> ExprContext -> Int -> Array TcoExpr -> ArrayIntrinsic -> ExprResult
emitUncurried translate context nextId args intrinsic =
  case intrinsic of
    FoldlArray -> case emitInlineFoldLambda translate context nextId args of
      Just r -> r
      Nothing -> emitUncurriedDefault translate context nextId args intrinsic
    FoldrArray -> case emitInlineFoldrLambda translate context nextId args of
      Just r -> r
      Nothing -> emitUncurriedDefault translate context nextId args intrinsic
    BindArray -> case emitInlineBindLambda translate context nextId args of
      Just r -> r
      Nothing -> emitBindDefault translate context nextId args
    _ -> emitUncurriedDefault translate context nextId args intrinsic

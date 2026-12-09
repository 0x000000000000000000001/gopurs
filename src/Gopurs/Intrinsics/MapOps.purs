module Gopurs.Intrinsics.MapOps
  ( module KeyOrdExport
  , emit
  , emitUncurried
  , module BulkOpsExport
  , module ModifyOpsExport
  , module OrdHelpersExport
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext)
import Gopurs.Codegen.ExprContext (KeyOrd(..)) as KeyOrdExport
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..))
import Gopurs.Intrinsics.MapOps.BulkOps (emitFromFoldableCurried, emitFromFoldableWith, emitSetOp)
import Gopurs.Intrinsics.MapOps.Folds (emitArrayFoldBatch, emitFilterWithKey, emitFoldl, emitIsEmpty, emitSize)
import Gopurs.Intrinsics.MapOps.ModifyOps (emitAlter, emitDelete, emitEq, emitMapValues)
import Gopurs.Intrinsics.MapOps.OrdHelpers (isLocalLevel, isPureAdtMap, named, typedMapValSpec)
import Gopurs.Intrinsics.MapOps.PointOps (emitInsert, emitInsertWith, emitLookup, emitMember, emitSingleton)
import Gopurs.Intrinsics.MapOps.BulkOps (analyzeLocalInsertWithOrd, emitLetSetFromFoldable, fromFoldableWithWorker, toUnfoldableWorker) as BulkOpsExport
import Gopurs.Intrinsics.MapOps.ModifyOps (findMinMaxWorker) as ModifyOpsExport
import Gopurs.Intrinsics.MapOps.OrdHelpers (analyzeLocalOrdKinds) as OrdHelpersExport

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args
  | isPureAdtMap context = Nothing
  | otherwise =
      case emitLookup translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitMember translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitInsert translate context nextId fn args of
            Just r -> Just r
            Nothing -> case emitInsertWith translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitDelete translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitAlter translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitFromFoldableWith translate context nextId fn args of
                    Just r -> Just r
                    Nothing -> case emitSetOp translate context nextId fn args of
                      Just r -> Just r
                      Nothing -> case emitFilterWithKey translate context nextId fn args of
                        Just r -> Just r
                        Nothing -> case emitMapValues translate context nextId fn args of
                          Just r -> Just r
                          Nothing -> case emitSingleton translate context nextId fn args of
                            Just r -> Just r
                            Nothing -> case emitSize translate context nextId fn args of
                              Just r -> Just r
                              Nothing -> case emitIsEmpty translate context nextId fn args of
                                Just r -> Just r
                                Nothing -> case emitEq translate context nextId fn args of
                                  Just r -> Just r
                                  Nothing -> case emitFoldl translate context nextId fn args of
                                    Just r -> Just r
                                    Nothing -> case emitFromFoldableCurried translate context nextId fn args of
                                      Just r -> Just r
                                      Nothing -> emitArrayFoldBatch translate context nextId fn args
emitUncurried :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitUncurried translate context@{ codegenStateRef, modNameStr } nextId fn args
  | isPureAdtMap context = Nothing
  | otherwise = do
      guard (named "Data.Array" "fromFoldableImpl" fn)
      Tuple foldrArg mapArg <- case args of
        [ f, m ] -> Just (Tuple f m)
        _ -> Nothing
      helperName <- matchMapOrSetFoldr foldrArg
      let
        rm = translate (childContext context Nothing) nextId mapArg
        mBox = boxGoExpr codegenStateRef modNameStr rm.expr rm.exprType
      case helperName of
        "OrdMapValues" -> case typedMapValSpec context mapArg of
          Just spec ->
            pure
              { stmts: rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapValuesTyped") [ mBox, spec.unboxFn ]
              , exprType: TypeNativeArray spec.goType
              , nextId: rm.nextId
              }
          Nothing ->
            pure
              { stmts: rm.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
              , exprType: TypeNativeArray TypeValue
              , nextId: rm.nextId
              }
        _ ->
          pure
            { stmts: rm.stmts
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helperName) [ mBox ]
            , exprType: TypeNativeArray TypeValue
            , nextId: rm.nextId
            }
  where
  matchMapOrSetFoldr expr = case unwrapTcoExpr expr of
    Accessor dict (GetProp "foldr")
      | named "Data.Map.Internal" "foldableMap" dict -> Just "OrdMapValues"
      | named "Data.Set" "foldableSet" dict -> Just "OrdMapKeys"
    Abs params body ->
      let grouped = collectCurriedAbs params body
      in case NEA.toArray grouped.args of
        [ Tuple _ fLvl, Tuple _ zLvl, Tuple _ mLvl ] ->
          let Tuple innerFn innerSpine = collectGoSpine grouped.body
          in case getGoSpineArgs innerSpine of
            [ stepArg, zArg, mArg ]
              | named "Data.Map.Internal" "foldrImpl" innerFn && isLocalLevel zLvl zArg && isLocalLevel mLvl mArg ->
                  case unwrapTcoExpr stepArg of
                    Abs sp sb ->
                      let sg = collectCurriedAbs sp sb
                      in case NEA.toArray sg.args of
                        [ Tuple _ accLvl, Tuple _ kLvl, Tuple _ vLvl ] ->
                          let Tuple appFn appSpine = collectGoSpine sg.body
                          in case getGoSpineArgs appSpine of
                            [ arg0, arg1 ] | isLocalLevel fLvl appFn && isLocalLevel accLvl arg1 ->
                              if isLocalLevel vLvl arg0 then Just "OrdMapValues"
                              else if isLocalLevel kLvl arg0 then Just "OrdMapKeys"
                              else Nothing
                            _ -> Nothing
                        _ -> Nothing
                    _ -> Nothing
            _ -> Nothing
        _ -> Nothing
    _ -> Nothing

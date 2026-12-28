module Gopurs.Intrinsics.FoldableOps
  ( emit
  , emitImmediateEffect
  , module CommonExport
  , module EffectTraverseExport
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (Ident)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level)
import Gopurs.Intrinsics.FoldableOps.BasicFolds (emitAlaFBoolFold, emitDirectFoldlWithIndex, emitFoldMapString, emitFoldableFind, emitInlineFoldlWithIndex, emitIntFnChainFold)
import Gopurs.Intrinsics.FoldableOps.Common (emitRefModify, emitRefModifyImpl, usesLevel)
import Gopurs.Intrinsics.FoldableOps.EffectTraverse (emitForE, emitForeachE, emitRefPrimitiveImmediate, emitTraverseEffect, emitTryPure)
import Gopurs.Intrinsics.FoldableOps.FoldM (emitFoldM)
import Gopurs.Intrinsics.FoldableOps.Common (emitRefModifyImmediate) as CommonExport
import Gopurs.Intrinsics.FoldableOps.EffectTraverse (emitScalarRefTraverseFold) as EffectTraverseExport

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId expression fn args =
  case emitTraverseEffect translate context nextId expression fn args of
    Just r -> Just r
    Nothing -> case emitFoldM false translate context nextId expression fn args of
      Just r -> Just r
      Nothing -> case emitForE false translate context nextId fn args of
        Just r -> Just r
        Nothing -> case emitForeachE false translate context nextId fn args of
          Just r -> Just r
          Nothing -> case emitFoldableFind translate context nextId expression fn args of
            Just r -> Just r
            Nothing -> case emitAlaFBoolFold translate context nextId fn args of
              Just r -> Just r
              Nothing -> case emitFoldMapString translate context nextId fn args of
                Just r -> Just r
                Nothing -> case emitRefModify translate context nextId fn args of
                  Just r -> Just r
                  Nothing -> case emitTryPure translate context nextId fn args of
                    Just r -> Just r
                    Nothing -> case emitDirectFoldlWithIndex translate context nextId fn args of
                      Just r -> Just r
                      Nothing -> case emitIntFnChainFold translate context nextId fn args of
                        Just r -> Just r
                        Nothing -> emitInlineFoldlWithIndex translate context nextId expression fn args
emitImmediateEffect
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitImmediateEffect translate context@{ depth } nextId mbIdent lvl binding body = do
  guard context.options.inEffectBlock
  let
    stripDefer e = case unwrapTcoExpr e of
      EffectDefer inner -> stripDefer inner
      _ -> e
    action = stripDefer binding
    Tuple fn spine = collectGoSpine action
    args = getGoSpineArgs spine
  resAction <- case emitForE true translate context (nextId + 1) fn args of
    Just r -> Just r
    Nothing -> case emitForeachE true translate context (nextId + 1) fn args of
      Just r -> Just r
      Nothing -> case emitFoldM true translate context (nextId + 1) action fn args of
        Just r -> Just r
        Nothing -> case emitRefPrimitiveImmediate translate context (nextId + 1) fn args of
          Just r -> Just r
          Nothing -> emitRefModifyImpl true translate context (nextId + 1) fn args
  let
    used = usesLevel lvl body
    originalName = localId mbIdent lvl
    resultName = originalName <> "_" <> show nextId
    bindStmts =
      if used then StmtLeaf (GoAssign resultName resAction.expr)
      else case resAction.expr of
        GoRaw { text: "gopurs_runtime.Value{}" } -> StmtEmpty
        GoVar _ -> StmtEmpty
        _ -> StmtLeaf (GoMutate "_" resAction.expr)
    newBound =
      if used then Map.insert originalName { name: resultName, goType: resAction.exprType } context.bound
      else context.bound
    bodyCtx = context { depth = depth + 1, bound = newBound, tcoIdent = Nothing, options = { isTail: context.options.isTail, inEffectBlock: true } }
    cont = case ImmediateEffectBranches.emit translate bodyCtx resAction.nextId body of
      Just br -> br
      Nothing ->
        let opaque = not (isEffectNode body)
            effCtx = if opaque then bodyCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyCtx
            r = translate effCtx resAction.nextId body
        in if opaque then r { expr = executeIfOpaque body (boxGoExpr context.codegenStateRef context.modNameStr r.expr r.exprType), exprType = TypeValue } else r
  pure
    { stmts: resAction.stmts <> bindStmts <> cont.stmts
    , expr: cont.expr
    , exprType: cont.exprType
    , nextId: cont.nextId
    }

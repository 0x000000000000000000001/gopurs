module Gopurs.Intrinsics.ArrayIntrinsics.Callback (nativeLambda, nativeLambdaWithHints, partialWorker, worker) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs))

-- Only adjacent lambdas are fused. A let/call producing the next lambda keeps
-- its original application stage through the ordinary boxed callback path.
nativeLambda :: TranslateExpr -> ExprContext -> Int -> Int -> TcoExpr -> Maybe ExprResult
nativeLambda translate context nextId arity expression =
  nativeLambdaWithHints translate context nextId arity [] Nothing expression

nativeLambdaWithHints :: TranslateExpr -> ExprContext -> Int -> Int -> Array (Maybe GoType) -> Maybe GoType -> TcoExpr -> Maybe ExprResult
nativeLambdaWithHints translate context@{ metadata, modNameStr } nextId arity hints retHint expression = case unwrapTcoExpr expression of
  Abs args body -> do
    let grouped = collectCurriedAbs args body
    guard (NEA.length grouped.args == arity)
    let
      mbSig = extractFuncType expression
      rawTypes = case mbSig of
        Just sig | Array.length sig.fArgs == arity ->
          map (goTypeOf metadata modNameStr) sig.fArgs
        _ -> Array.replicate arity TypeValue
      types = Array.mapWithIndex (\i ty -> case ty, Array.index hints i of
        TypeValue, Just (Just hintTy) -> hintTy
        _, _ -> ty
      ) rawTypes
      names = map (\(Tuple ident level) -> localId ident level) (NEA.toArray grouped.args)
      params = Array.zip names types
      expectedRetExpr = map _.fRet mbSig
      result = translate
        (context { depth = context.depth + 1, bound = bindParameters params context.bound
          , tcoIdent = Nothing, loopCtx = [], options = { isTail: true, inEffectBlock: false }
          , mbExpectedExprType = expectedRetExpr, mbExpectedGoType = retHint }) nextId grouped.body
    pure { stmts: StmtEmpty, expr: GoFuncLit params (flattenStmts result.stmts) result.expr result.exprType
      , exprType: TypeFunc types result.exprType, nextId: result.nextId }
  _ -> Nothing

-- Imported workers live in globalFunctions; moduleFunctions contains only
-- the current module. Preserve the worker's symbol reference for package output.
worker :: ExprContext -> Int -> TcoExpr -> Maybe FunctionInfo
worker { metadata, moduleFunctions, modNameStr } arity expression = do
  target <- qualifiedTarget expression
  let local = target.mbMod == Nothing ||
        map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) target.mbMod == Just modNameStr
  info <- if local then Map.lookup target.name moduleFunctions
    else do
      ModuleName owner <- target.mbMod
      Map.lookup (owner <> "." <> target.name) metadata.globalFunctions
  guard (info.arity == arity)
  pure info

-- Recognize a partial application `f a1 ... aK` of a known direct native worker
-- whose remaining arity matches `arity`, so array loops evaluate `a1..aK` once
-- before the loop and call the native worker directly without `r.Apply` boxing.
partialWorker :: ExprContext -> Int -> TcoExpr -> Maybe { info :: FunctionInfo, prefixArgs :: Array TcoExpr }
partialWorker { metadata, moduleFunctions, modNameStr } arity expression = do
  let Tuple fn spine = collectGoSpine expression
  let prefixArgs = getGoSpineArgs spine
  guard (not (Array.null prefixArgs))
  target <- qualifiedTarget fn
  let local = target.mbMod == Nothing ||
        map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) target.mbMod == Just modNameStr
  info <- if local then Map.lookup target.name moduleFunctions
    else do
      ModuleName owner <- target.mbMod
      Map.lookup (owner <> "." <> target.name) metadata.globalFunctions
  guard (info.arity == Array.length prefixArgs + arity)
  pure { info, prefixArgs }

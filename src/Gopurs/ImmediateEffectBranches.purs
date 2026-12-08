module Gopurs.ImmediateEffectBranches (emit, executeInnerEffect) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Literal(..))
import Gopurs.ControlExprs as ControlExprs
import Gopurs.DirectEffects as DirectEffects
import Gopurs.ExprAnalysis (executeIfOpaque, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.ImmediateEffectCombinators as Combinators
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Pair(..))

-- Called only where the enclosing effect block immediately executes the action.
-- It does not rewrite values saved for later execution. Known effect nodes,
-- direct-style `Exec_` calls, tail-recursive effect jumps, and combinators
-- execute without thunk allocation or runtime Apply.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emit translate context nextId expression = case unwrapTcoExpr expression of
  Branch branches otherwise -> do
    guard (benefits context expression)
    let
      targetGoType = resolveTargetGoType context expression
      joined = context { mbExpectedExprType = Nothing, mbExpectedGoType = Just targetGoType }
    pure (ControlExprs.branchWith translate (execute targetGoType translate) joined nextId branches otherwise)
  Let mbIdent lvl rhs body -> case unwrapTcoExpr body of
    EffectBind resIdent resLvl action cont
      | isLocalRef mbIdent lvl action
      , not (DirectEffects.usesLocal mbIdent lvl cont)
      , Just resRhs <- DirectEffects.emitDirectCall translate (executeInnerEffect translate)
          (context { depth = context.depth + 1, tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing })
          (nextId + 1)
          rhs ->
          let
            originalName = localId resIdent resLvl
            name = originalName <> "_" <> show nextId
            typedRhs = case resRhs.exprType, resRhs.expr of
              TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
              _, _ -> resRhs.expr
            newBound = Map.insert originalName { name, goType: resRhs.exprType } context.bound
            newLocalExprTypes = case DirectEffects.effectInnerType (getExprType rhs) of
              Just innerTy -> Map.insert originalName innerTy context.localExprTypes
              Nothing -> context.localExprTypes
            contCtx = context
              { depth = context.depth + 1
              , bound = newBound
              , localExprTypes = newLocalExprTypes
              , tcoIdent = Nothing
              , options = { isTail: context.options.isTail, inEffectBlock: true }
              }
            resCont = executeInnerEffect translate contCtx resRhs.nextId cont
          in
            Just
              { stmts: resRhs.stmts <> StmtLeaf (GoAssign name typedRhs) <> resCont.stmts
              , expr: resCont.expr
              , exprType: resCont.exprType
              , nextId: resCont.nextId
              }
    _ | not (isLambda rhs) && not (isEffectNode body) && benefits context body ->
      let
        originalName = localId mbIdent lvl
        name = originalName <> "_" <> show nextId
        resRhs = translate (childContext context Nothing) (nextId + 1) rhs
        typedRhs = case resRhs.exprType, resRhs.expr of
          TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
          _, _ -> resRhs.expr
        newBound = Map.insert originalName { name, goType: resRhs.exprType } context.bound
        newLocalExprTypes = case getExprType rhs of
          Any -> context.localExprTypes
          ty -> Map.insert originalName ty context.localExprTypes
        bodyCtx = context
          { depth = context.depth + 1
          , bound = newBound
          , localExprTypes = newLocalExprTypes
          , tcoIdent = Nothing
          }
      in
        let resBody = executeInnerEffect translate bodyCtx resRhs.nextId body
        in Just
          { stmts: resRhs.stmts <> StmtLeaf (GoAssign name typedRhs) <> resBody.stmts
          , expr: resBody.expr
          , exprType: resBody.exprType
          , nextId: resBody.nextId
          }
    _ -> Nothing
  _ -> case DirectEffects.emitTailEffectCall translate context nextId expression of
    Just result -> Just result
    Nothing -> case DirectEffects.emitDirectCall translate (executeInnerEffect translate) context nextId expression of
      Just result -> Just result
      Nothing -> Combinators.emitWith (emit translate) translate context nextId expression
  where
  isLocalRef ident lvl e = case unwrapTcoExpr e of
    Local i l -> i == ident && l == lvl
    _ -> false
  isLambda e = case unwrapTcoExpr e of
    Abs _ _ -> true
    UncurriedAbs _ _ -> true
    UncurriedEffectAbs _ _ -> true
    _ -> false

-- Execute an already-unwrapped effect expression inside an immediate effect
-- block (such as the body of an `Exec_` worker or the continuation of an
-- `EffectBind`), honoring `isTail` and `loopCtx`.
executeInnerEffect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
executeInnerEffect translate context nextId expression = case unwrapTcoExpr expression of
  EffectDefer inner -> executeInnerEffect translate context nextId inner
  _ ->
    case emit translate context nextId expression of
      Just result -> result
      Nothing ->
        let
          known = isEffectNode expression
          effCtx =
            if known then context { options = { isTail: context.options.isTail, inEffectBlock: true } }
            else context { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
          translated = translate effCtx nextId expression
        in
          if known then translated
          else
            let boxed = boxGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType
            in translated { expr = executeIfOpaque expression boxed, exprType = TypeValue }

resolveTargetGoType :: ExprContext -> TcoExpr -> GoType
resolveTargetGoType context expression =
  let
    scalarGoOf = case _ of
      Int -> Just TypeInt64
      Number -> Just TypeFloat64
      Boolean -> Just TypeBool
      String -> Just TypeString
      _ -> Nothing
    inferFromLeaf e = case DirectEffects.effectInnerType (getExprType e) >>= scalarGoOf of
      Just gt -> Just gt
      Nothing -> case unwrapTcoExpr e of
        EffectDefer inner -> inferFromLeaf inner
        EffectPure val -> case getExprType val of
          ty | Just gt <- scalarGoOf ty -> Just gt
          _ -> case unwrapTcoExpr val of
            Lit (LitInt _) -> Just TypeInt64
            Lit (LitNumber _) -> Just TypeFloat64
            Lit (LitBoolean _) -> Just TypeBool
            Lit (LitString _) -> Just TypeString
            Local ident lvl -> case Map.lookup (localId ident lvl) context.bound of
              Just { goType } | goType /= TypeValue -> Just goType
              _ -> Nothing
            _ -> Nothing
        EffectBind _ _ _ rest -> inferFromLeaf rest
        Let _ _ _ rest -> inferFromLeaf rest
        Branch bs fb -> inferFromBranch bs fb
        _ -> Nothing
    inferFromBranch bs fb =
      let
        allArms = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray bs)) fb
        armTypes = Array.mapMaybe inferFromLeaf allArms
      in
        if Array.length armTypes == Array.length allArms then
          case Array.head armTypes of
            Just first | Array.all (_ == first) armTypes -> Just first
            _ -> Nothing
        else Nothing
  in
    case DirectEffects.effectInnerType (getExprType expression) >>= scalarGoOf of
      Just gt -> gt
      Nothing -> case context.mbExpectedExprType >>= DirectEffects.effectInnerType >>= scalarGoOf of
        Just gt -> gt
        Nothing -> case context.mbExpectedGoType of
          Just gt | gt /= TypeValue -> gt
          _ -> case unwrapTcoExpr expression of
            Branch bs fb -> case inferFromBranch bs fb of
              Just gt -> gt
              Nothing -> TypeValue
            _ -> TypeValue

benefits :: ExprContext -> TcoExpr -> Boolean
benefits context expression = case unwrapTcoExpr expression of
  Branch branches otherwise -> any (\(Pair _ body) -> benefits context body) branches || benefits context otherwise
  Let _ _ rhs body -> case unwrapTcoExpr body of
    EffectBind _ _ _ _ -> DirectEffects.isDirectCall context rhs || benefits context body
    _ -> case unwrapTcoExpr rhs of
      Abs _ _ -> false
      UncurriedAbs _ _ -> false
      UncurriedEffectAbs _ _ -> false
      _ -> benefits context body
  _ ->
    isEffectNode expression
      || DirectEffects.isDirectCall context expression
      || isTailEffectCall context expression
      || Combinators.isCombinator context.modNameStr expression
  where
  isTailEffectCall ctx expr =
    ctx.options.isTail && ctx.options.inEffectBlock && case unwrapTcoExpr expr of
      App _ _ -> not (null ctx.loopCtx)
      _ -> false
  null xs = case xs of
    [] -> true
    _ -> false

execute :: GoType -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
execute targetGoType translate context nextId expression =
  let
    immCtx = context { options = { isTail: context.options.isTail, inEffectBlock: true } }
  in case emit translate immCtx nextId expression of
  Just result ->
    if targetGoType /= TypeValue && result.exprType /= targetGoType then
      result { expr = coerceGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType targetGoType, exprType = targetGoType }
    else result
  Nothing ->
    let
      known = isEffectNode expression
      -- Preserve tail loop context when already executing inside a hoisted
      -- effect loop; outside such loops context.options.isTail is false.
      translated = translate (context
        { options = { isTail: context.options.isTail, inEffectBlock: known }
        , mbExpectedExprType = Nothing
        , mbExpectedGoType = if known && targetGoType /= TypeValue then Just targetGoType else Nothing
        }) nextId expression
      boxed = boxGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType
      valueResult = if known then boxed else GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
        [ boxed, rawGo "gopurs_runtime.Value{}" ]
    in
      if targetGoType /= TypeValue then
        if known then
          translated { expr = coerceGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType targetGoType, exprType = targetGoType }
        else
          translated { expr = coerceGoExpr context.codegenStateRef context.modNameStr valueResult TypeValue targetGoType, exprType = targetGoType }
      else translated { expr = valueResult, exprType = TypeValue }

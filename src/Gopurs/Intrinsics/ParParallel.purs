-- | Phase 12.1: Pure `Control.Parallel` (`Aff parTraverse` on `Array` and
-- | N-ary `Parallel` `Applicative` fork-join) lowered to Go goroutines via
-- | `gopurs_runtime.ParAffThunk` + `ParForRanges` / `ParJoin2` / `ParJoinN`.
-- | Effectful `Aff` branches stay completely untouched on `Effect.Aff._sequential`.
module Gopurs.Intrinsics.ParParallel
  ( emit
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), isJust)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Intrinsics.ArrayIntrinsics as ArrayIntrinsics
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..))

isQual :: String -> String -> TcoExpr -> Boolean
isQual modNm fnNm expr = case unwrapTcoExpr expr of
  Var (Qualified (Just (ModuleName m)) (Ident n)) -> m == modNm && n == fnNm
  _ -> false

-- | Unwrap `Effect.Aff._parallel (Effect.Aff._pure e)` or PBO-erased `Effect.Aff._pure e`
-- | (including enclosing `Let` / `LetRec` bindings around `_pure e`) into the pure expression `e`.
-- | Returns `Nothing` for any effectful `Aff` (`_liftEffect`, `_bind`, FFI, etc.).
unwrapPureParAff :: TcoExpr -> Maybe TcoExpr
unwrapPureParAff expr@(TcoExpr an _) = case unwrapTcoExpr expr of
  Let mbId lvl bind body ->
    unwrapPureParAff body <#> \inner -> TcoExpr an (Let mbId lvl bind inner)
  LetRec lvl binds body ->
    unwrapPureParAff body <#> \inner -> TcoExpr an (LetRec lvl binds inner)
  _ ->
    let Tuple sFn sArgs = collectGoSpine expr
        args = getGoSpineArgs sArgs
    in case args of
      [ inner ] | isQual "Effect.Aff" "_parallel" sFn || isQual "Control.Parallel.Class" "parallel" sFn ->
        unwrapPureAff inner
      [ _, inner ] | isQual "Effect.Aff" "_parallel" sFn ->
        unwrapPureAff inner
      [ dict, inner ] | isQual "Control.Applicative" "pure" sFn && isQual "Effect.Aff" "applicativeParAff" dict ->
        Just inner
      [ inner ] | isQual "Effect.Aff" "pureParAff" sFn ->
        Just inner
      _ -> unwrapPureAff expr

unwrapPureAff :: TcoExpr -> Maybe TcoExpr
unwrapPureAff expr@(TcoExpr an _) = case unwrapTcoExpr expr of
  Let mbId lvl bind body ->
    unwrapPureAff body <#> \inner -> TcoExpr an (Let mbId lvl bind inner)
  LetRec lvl binds body ->
    unwrapPureAff body <#> \inner -> TcoExpr an (LetRec lvl binds inner)
  _ ->
    let Tuple sFn sArgs = collectGoSpine expr
        args = getGoSpineArgs sArgs
    in case args of
      [ inner ] | isQual "Effect.Aff" "_pure" sFn -> Just inner
      [ dict, inner ] | isQual "Control.Applicative" "pure" sFn && isQual "Effect.Aff" "applicativeAff" dict -> Just inner
      _ -> Nothing

-- | Extract a pure callback `\x -> body` from `\x -> _parallel (_pure body)`.
extractPureParCallback :: TcoExpr -> Maybe TcoExpr
extractPureParCallback cb@(TcoExpr an _) = case unwrapTcoExpr cb of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ p0 ] ->
        unwrapPureParAff grouped.body <#> \inner ->
          TcoExpr an (Abs (NEA.singleton p0) inner)
      _ -> Nothing
  UncurriedAbs [ p0 ] body ->
    unwrapPureParAff body <#> \inner ->
      TcoExpr an (UncurriedAbs [ p0 ] inner)
  _ -> Nothing

isTraversableArrayTraverse :: TcoExpr -> Boolean
isTraversableArrayTraverse expr = case unwrapTcoExpr expr of
  Accessor base acc | isQual "Data.Traversable" "traversableArray" base ->
    case acc of
      GetProp "traverse" -> true
      GetCtorField _ _ _ _ fieldName idx -> fieldName == "traverse" || idx == 2
      _ -> false
  _ -> false

-- | Match `Data.Traversable.traverse traversableArray applicativeParAff f arr`
-- | or PBO's projected `(traversableArray.traverse) applicativeParAff f arr`
-- | or PBO's inlined `Data.Traversable.traverseArrayImpl applyPar mapPar purePar f arr`.
matchPureArrayParTraverse :: TcoExpr -> Maybe { pureFn :: TcoExpr, arr :: TcoExpr }
matchPureArrayParTraverse expr =
  let Tuple sFn sArgs = collectGoSpine expr
      args = getGoSpineArgs sArgs
  in case unwrapTcoExpr expr of
    UncurriedApp fn [ applyFn, mapFn, pureFnDict, fArg, arrArg ]
      | isQual "Data.Traversable" "traverseArrayImpl" fn
      , isParAffApply applyFn && isParAffMap mapFn && isParAffPure pureFnDict ->
          extractPureParCallback fArg <#> \pf -> { pureFn: pf, arr: arrArg }
    _ -> case args of
      [ appDict, fArg, arrArg ]
        | isTraversableArrayTraverse sFn
        , isQual "Effect.Aff" "applicativeParAff" appDict ->
            extractPureParCallback fArg <#> \pf -> { pureFn: pf, arr: arrArg }
      [ travDict, appDict, fArg, arrArg ]
        | isQual "Data.Traversable" "traverse" sFn
        , isQual "Data.Traversable" "traversableArray" travDict
        , isQual "Effect.Aff" "applicativeParAff" appDict ->
            extractPureParCallback fArg <#> \pf -> { pureFn: pf, arr: arrArg }
      [ applyFn, mapFn, pureFnDict, fArg, arrArg ]
        | isQual "Data.Traversable" "traverseArrayImpl" sFn
        , isParAffApply applyFn && isParAffMap mapFn && isParAffPure pureFnDict ->
            extractPureParCallback fArg <#> \pf -> { pureFn: pf, arr: arrArg }
      _ -> Nothing
  where
  isParAffApply e = isQual "Effect.Aff" "_parAffApply" e || isQual "Effect.Aff" "applyParAff" e
    || let Tuple f as = collectGoSpine e
       in case getGoSpineArgs as of
         [ d ] -> isQual "Control.Apply" "apply" f && isQual "Effect.Aff" "applyParAff" d
         _ -> false
  isParAffMap e = isQual "Effect.Aff" "_parAffMap" e || isQual "Effect.Aff" "functorParAff" e
    || let Tuple f as = collectGoSpine e
       in case getGoSpineArgs as of
         [ d ] -> isQual "Data.Functor" "map" f && isQual "Effect.Aff" "functorParAff" d
         _ -> false
  isParAffPure e = isQual "Effect.Aff" "_pure" e || isQual "Effect.Aff" "pureParAff" e
    || let Tuple f as = collectGoSpine e
       in case getGoSpineArgs as of
         [ d ] -> isQual "Control.Applicative" "pure" f && isQual "Effect.Aff" "applicativeParAff" d
         _ -> false

-- | Match N-ary (`2 <= N <= 8`) `Control.Parallel` `Applicative` fork-join:
-- | `apply (apply ... (map f (_parallel (_pure a0))) (_parallel (_pure a1))) ...`
matchPureForkJoin :: TcoExpr -> Maybe { combiner :: TcoExpr, branches :: Array TcoExpr }
matchPureForkJoin = go []
  where
  go acc expr =
    let Tuple sFn sArgs = collectGoSpine expr
        args = getGoSpineArgs sArgs
    in case unwrapTcoExpr expr of
      UncurriedApp fn [ fPart, argPart ]
        | isQual "Effect.Aff" "_parAffApply" fn ->
            unwrapPureParAff argPart >>= \pureArg -> go (Array.cons pureArg acc) fPart
      UncurriedApp fn [ comb, firstArg ]
        | isQual "Effect.Aff" "_parAffMap" fn && not (Array.null acc) ->
            unwrapPureParAff firstArg <#> \a0 -> { combiner: comb, branches: Array.cons a0 acc }
      _ -> case args of
        [ fPart, argPart ] | isQual "Effect.Aff" "_parAffApply" sFn ->
          unwrapPureParAff argPart >>= \pureArg -> go (Array.cons pureArg acc) fPart
        [ dict, fPart, argPart ]
          | isQual "Control.Apply" "apply" sFn && isQual "Effect.Aff" "applyParAff" dict ->
              unwrapPureParAff argPart >>= \pureArg -> go (Array.cons pureArg acc) fPart
        [ comb, firstArg ] | isQual "Effect.Aff" "_parAffMap" sFn && not (Array.null acc) ->
          unwrapPureParAff firstArg <#> \a0 -> { combiner: comb, branches: Array.cons a0 acc }
        [ dict, comb, firstArg ]
          | isQual "Data.Functor" "map" sFn && isQual "Effect.Aff" "functorParAff" dict && not (Array.null acc) ->
              unwrapPureParAff firstArg <#> \a0 -> { combiner: comb, branches: Array.cons a0 acc }
        _ -> Nothing

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ inner ] | isQual "Effect.Aff" "_sequential" fn ->
      case matchPureArrayParTraverse inner of
        Just { pureFn, arr } | isJust (AutoPar.analyzeCallback context pureFn) ->
          let
            mapped = ArrayIntrinsics.emitUncurried translate context nextId [ pureFn, arr ] ArrayIntrinsics.MapArray
            boxed = boxGoExpr codegenStateRef modNameStr mapped.expr mapped.exprType
            thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "ParAffThunk")
              [ GoFuncLit [] (flattenStmts mapped.stmts) boxed TypeValue ]
          in Just { stmts: StmtEmpty, expr: thunk, exprType: TypeValue, nextId: mapped.nextId + 1 }
        _ -> case matchPureForkJoin inner of
          Just { combiner, branches }
            | Array.length branches >= 2 && Array.length branches <= 8
            , Array.all (\b -> isJust (AutoPar.analyzePureExpr context b)) branches ->
                let
                  combRes = translate (childContext context Nothing) nextId combiner
                  combName = "__par_comb_" <> show combRes.nextId
                  combBox = boxGoExpr codegenStateRef modNameStr combRes.expr combRes.exprType
                  branchResults = foldl
                    (\acc b ->
                      let r = translate (childContext context Nothing) acc.nid b
                          bBox = boxGoExpr codegenStateRef modNameStr r.expr r.exprType
                      in { nid: r.nextId + 1, thunks: Array.snoc acc.thunks (GoFuncLit [] (flattenStmts r.stmts) bBox TypeValue) }
                    )
                    { nid: combRes.nextId + 1, thunks: [] }
                    branches
                  sfx = show branchResults.nid
                  parBody = case branchResults.thunks of
                    [ t0, t1 ] ->
                      let pairNm = "__pj_pair_" <> sfx
                          joinStmt = GoAssign pairNm (GoCall (GoSelector (GoVar "gopurs_runtime") "ParJoin2Values") [ t0, t1 ])
                      in GoFuncLit [] [ joinStmt ] (applyBoxed (GoVar combName) [ GoIndex (GoVar pairNm) (GoInt 0), GoIndex (GoVar pairNm) (GoInt 1) ]) TypeValue
                    _ ->
                      let resNm = "__pj_vals_" <> sfx
                          joinStmt = GoAssign resNm (GoCall (GoSelector (GoVar "gopurs_runtime") "ParJoinN") branchResults.thunks)
                          argExprs = Array.mapWithIndex (\i _ -> GoIndex (GoVar resNm) (GoInt i)) branches
                      in GoFuncLit [] [ joinStmt ] (applyBoxed (GoVar combName) argExprs) TypeValue
                  affThunk = GoCall (GoSelector (GoVar "gopurs_runtime") "ParAffThunk") [ parBody ]
                in Just
                  { stmts: combRes.stmts <> StmtLeaf (GoAssign combName combBox)
                  , expr: affThunk
                  , exprType: TypeValue
                  , nextId: branchResults.nid + 1
                  }
          _ -> Nothing
    _ -> Nothing

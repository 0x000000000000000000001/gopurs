module Gopurs.CallArguments
  ( Arguments
  , translate
  , translateBoxed
  , capture
  , coercePrefix
  , coercePrefixBorrow
  , boxRemaining
  , applyBoxed
  , applyBoxedIter
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Gopurs.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), childContext)
import Gopurs.GoAst (rawGo, GoExpr(..), GoType(..))
import Gopurs.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType)

type Arguments =
  { stmts :: StmtTree
  , exprs :: Array GoExpr
  , exprTypes :: Array GoType
  , nextId :: Int
  }

translate :: TranslateExpr -> ExprContext -> Maybe ExprType -> { stmts :: StmtTree, nextId :: Int } -> Array TcoExpr -> Arguments
translate translateExpr context expected = translateWith translateExpr (childContext context expected) _.expr

-- Curried intrinsics box each argument immediately, before translating the
-- next one. Keep its source type for the existing surplus-argument adaptation.
translateBoxed :: TranslateExpr -> ExprContext -> { stmts :: StmtTree, nextId :: Int } -> Array TcoExpr -> Arguments
translateBoxed translateExpr context@{ codegenStateRef, modNameStr } =
  translateWith translateExpr (childContext context Nothing)
    (\result -> boxGoExpr codegenStateRef modNameStr result.expr result.exprType)

translateWith :: TranslateExpr -> ExprContext -> (ExprResult -> GoExpr) -> { stmts :: StmtTree, nextId :: Int } -> Array TcoExpr -> Arguments
translateWith translateExpr context adapt initial =
  foldl
    (\acc arg ->
      let result = translateExpr context acc.nextId arg
      in
        { stmts: acc.stmts <> result.stmts
        , exprs: Array.snoc acc.exprs (adapt result)
        , exprTypes: Array.snoc acc.exprTypes result.exprType
        , nextId: result.nextId
        })
    { stmts: initial.stmts, exprs: [], exprTypes: [], nextId: initial.nextId }

-- Unlike translate, capture binds each expression immediately after its own
-- statements, before translating the next argument. The supplied translator
-- owns adaptation (boxing or a native callback); exprTypes describe the bound
-- values. Traversals mark captures used because known dictionaries/methods are
-- evaluated at this application stage but do not appear in the generated loop.
capture
  :: { prefix :: String, markUsed :: Boolean }
  -> (Int -> Int -> TcoExpr -> ExprResult)
  -> Int
  -> Array TcoExpr
  -> Arguments
capture options translateArgument nextId =
  foldl captureArgument { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
  where
  captureArgument acc arg =
    let
      result = translateArgument (Array.length acc.exprs) acc.nextId arg
      name = options.prefix <> show result.nextId
      used = if options.markUsed then StmtLeaf (GoMutate "_" (GoVar name)) else StmtEmpty
    in
      { stmts: acc.stmts <> result.stmts <> StmtLeaf (GoAssign name result.expr) <> used
      , exprs: Array.snoc acc.exprs (GoVar name)
      , exprTypes: Array.snoc acc.exprTypes result.exprType
      , nextId: result.nextId + 1
      }

coercePrefix :: ExprContext -> Int -> Array GoType -> Arguments -> Array GoExpr
coercePrefix { codegenStateRef, modNameStr } arity expected args =
  Array.mapWithIndex
    (\index expr -> coerceGoExpr codegenStateRef modNameStr expr
      (fromMaybe TypeValue (Array.index args.exprTypes index))
      (fromMaybe TypeValue (Array.index expected index)))
    (Array.take arity args.exprs)

-- Pure PureScript workers never mutate their []int64 parameters, so boxed
-- IntArray arguments can be borrowed read-only instead of defensively cloned.
coercePrefixBorrow :: ExprContext -> Int -> Array GoType -> Arguments -> Array GoExpr
coercePrefixBorrow { codegenStateRef, modNameStr } arity expected args =
  Array.mapWithIndex
    (\index expr ->
      let
        from = fromMaybe TypeValue (Array.index args.exprTypes index)
        to = fromMaybe TypeValue (Array.index expected index)
      in case from, to of
        TypeValue, TypeNativeArray TypeInt64 ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ expr ]
        TypeValue, TypeNativeArray TypeString ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ expr ]
        TypeValue, TypeNativeArray TypeFloat64 ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ expr ]
        _, _ -> coerceGoExpr codegenStateRef modNameStr expr from to)
    (Array.take arity args.exprs)

boxRemaining :: ExprContext -> Int -> Arguments -> Array GoExpr
boxRemaining { codegenStateRef, modNameStr } arity args =
  Array.zipWith (boxGoExpr codegenStateRef modNameStr)
    (Array.drop arity args.exprs) (Array.drop arity args.exprTypes)

applyBoxed :: GoExpr -> Array GoExpr -> GoExpr
applyBoxed fExpr argExprs =
  let len = Array.length argExprs
  in
    if len == 0 then fExpr
    else case unwrapImmediateFunc fExpr len of
      Just fnLit -> GoCall fnLit argExprs
      Nothing ->
        if len == 1 then GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ fExpr, fromMaybe (rawGo "nil") (Array.index argExprs 0) ]
        else if len <= 10 then GoCall (GoSelector (GoVar "gopurs_runtime") ("Apply" <> show len)) (Array.cons fExpr argExprs)
        else applyBoxed (applyBoxed fExpr (Array.take 10 argExprs)) (Array.drop 10 argExprs)

unwrapImmediateFunc :: GoExpr -> Int -> Maybe GoExpr
unwrapImmediateFunc expr arity = case expr of
  GoCall (GoSelector (GoVar "gopurs_runtime") fnTag) [ fnLit@(GoFuncBlock params _ _) ]
    | fnTag == funcTagForArity arity && Array.length params == arity -> Just fnLit
  GoCall (GoSelector (GoVar "gopurs_runtime") fnTag) [ fnLit@(GoFuncLit params _ _ _) ]
    | fnTag == funcTagForArity arity && Array.length params == arity -> Just fnLit
  _ -> Nothing

funcTagForArity :: Int -> String
funcTagForArity 1 = "Func"
funcTagForArity n = "Func" <> show n

-- TAST-gated inline fast path for `(countedIter) (\x -> x + delta) seed`.
-- Callers must prove via FunctionFusion.isIntEndoIteratorCall that the callee
-- and seed types are compatible with `(Int -> Int) -> Int -> Int`.
applyBoxedIter :: GoExpr -> Array GoExpr -> GoExpr
applyBoxedIter fExpr argExprs = case argExprs of
  [ GoCall (GoSelector (GoVar "gopurs_runtime") "IntAddFunc") [ deltaExpr ], seedExpr ] ->
    GoCall (GoFuncBlock []
      [ GoAssign "__fn" fExpr
      , GoAssign "__delta" deltaExpr
      , GoAssign "__seed" seedExpr
      , GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__fn") "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter"))
          [ GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__fn") "IntVal") (GoCall (GoVar "int64") [ GoInt 0 ]))
              [ GoReturn (GoVar "__seed") ]
              []
          , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int")
              [ GoCall (GoVar "int64")
                  [ GoCall (GoVar "int32")
                      [ GoBinOp "+"
                          (GoCall (GoVar "uint32") [ GoStructAccess (GoVar "__seed") "IntVal" ])
                          (GoBinOp "*"
                            (GoCall (GoVar "uint32") [ GoStructAccess (GoVar "__fn") "IntVal" ])
                            (GoCall (GoVar "uint32") [ GoVar "__delta" ]))
                      ]
                  ]
              ])
          ]
          []
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
          [ GoVar "__fn"
          , GoCall (GoSelector (GoVar "gopurs_runtime") "IntAddFunc") [ GoVar "__delta" ]
          , GoVar "__seed"
          ])
      ] TypeValue) []
  _ -> applyBoxed fExpr argExprs

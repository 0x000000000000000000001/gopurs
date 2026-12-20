module Gopurs.Intrinsics.ArrayConcat (emit, nativeArgument) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts, StmtTree(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), ModuleName(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))

isConcatArrayFn :: TcoExpr -> Boolean
isConcatArrayFn fn = case qualifiedTarget fn of
  Just target -> target.mbMod == Just (ModuleName "Data.Semigroup") && target.name == "concatArray"
  Nothing -> false

collectConcatChain :: TcoExpr -> Array TcoExpr
collectConcatChain expr = case unwrapTcoExpr expr of
  UncurriedApp fn [ l, r ] | isConcatArrayFn fn ->
    collectConcatChain l <> collectConcatChain r
  App _ _ ->
    let Tuple fn spine = collectGoSpine expr
    in case getGoSpineArgs spine of
      [ l, r ] | isConcatArrayFn fn -> collectConcatChain l <> collectConcatChain r
      _ -> [ expr ]
  _ -> [ expr ]

-- General saturated `Data.Semigroup.concatArray a b` lowering (including flat
-- n-ary chains `a <> b <> c ...`): stays native when operands resolve to a
-- common concrete slice type (`[]int64`, `[]float64`, `[]string`, `[]bool`,
-- `[]RecordStruct`, etc.), allocating a single output slice for the entire
-- chain while evaluating all operands in exact left-to-right source order.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  guard (isConcatArrayFn fn)
  Tuple leftArg rightArg <- case args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
  let
    leaves = collectConcatChain leftArg <> collectConcatChain rightArg
    captured = CallArguments.capture { prefix: "concatArr_arg_", markUsed: false }
      (\_ currentId argument -> translate (childContext context Nothing) currentId argument) nextId leaves
    pairs = Array.zip captured.exprs captured.exprTypes
    borrowScalar elemTy expr = case elemTy of
      TypeInt64 -> Just (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ expr ])
      TypeFloat64 -> Just (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowFloatArray") [ expr ])
      TypeString -> Just (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ expr ])
      _ -> Nothing
    mbTargetElem = Array.findMap
      (\(Tuple _ ty) -> case ty of
        TypeNativeArray el | el /= TypeValue -> Just el
        _ -> Nothing)
      pairs
    mbNativeExprs = do
      elemTy <- mbTargetElem
      exprs <- traverse
        (\(Tuple e ty) -> case ty of
          TypeNativeArray el | el == elemTy -> Just e
          TypeValue -> borrowScalar elemTy e
          _ -> Nothing)
        pairs
      pure (Tuple elemTy exprs)
    emitTwo elemTy lExpr rExpr =
      let
        suffix = show captured.nextId
        lName = "concatNat_l_" <> suffix
        rName = "concatNat_r_" <> suffix
        outName = "concatNat_out_" <> suffix
        sliceStr = goTypeToStr (TypeNativeArray elemTy)
        body =
          [ GoAssign lName lExpr
          , GoAssign rName rExpr
          , GoIfElse (rawGo ("len(" <> lName <> ") == 0")) [ GoReturn (GoVar rName) ] []
          , GoIfElse (rawGo ("len(" <> rName <> ") == 0")) [ GoReturn (GoVar lName) ] []
          , GoAssign outName (rawGo ("make(" <> sliceStr <> ", len(" <> lName <> ")+len(" <> rName <> "))"))
          , rawGo ("copy(" <> outName <> ", " <> lName <> ")")
          , rawGo ("copy(" <> outName <> "[len(" <> lName <> "):], " <> rName <> ")")
          ]
      in
        { stmts: captured.stmts
        , expr: GoCall (GoFuncLit [] body (GoVar outName) (TypeNativeArray elemTy)) []
        , exprType: TypeNativeArray elemTy
        , nextId: captured.nextId + 1
        }
    emitMany elemTy exprs =
      let
        suffix = show captured.nextId
        partNames = Array.mapWithIndex (\i _ -> "concatNat_p" <> show i <> "_" <> suffix) exprs
        bindStmts = Array.zipWith GoAssign partNames exprs
        nName = "concatNat_n_" <> suffix
        outName = "concatNat_out_" <> suffix
        posName = "concatNat_pos_" <> suffix
        sliceStr = goTypeToStr (TypeNativeArray elemTy)
        lenSum = Array.foldl (\acc p -> GoBinOp "+" acc (GoCall (GoVar "len") [ GoVar p ]))
          (GoCall (GoVar "len") [ GoVar (fromMaybe "" (Array.head partNames)) ])
          (Array.drop 1 partNames)
        copyStmts = map (\p -> rawGo (posName <> " += copy(" <> outName <> "[" <> posName <> ":], " <> p <> ")")) partNames
        body =
          bindStmts
          <> [ GoAssign nName lenSum
             , GoIfElse (rawGo (nName <> " == 0")) [ GoReturn (rawGo (sliceStr <> "{}")) ] []
             , GoAssign outName (rawGo ("make(" <> sliceStr <> ", " <> nName <> ")"))
             , GoAssign posName (GoInt 0)
             ]
          <> copyStmts
          <> [ GoMutate "_" (GoVar posName) ]
      in
        { stmts: captured.stmts
        , expr: GoCall (GoFuncLit [] body (GoVar outName) (TypeNativeArray elemTy)) []
        , exprType: TypeNativeArray elemTy
        , nextId: captured.nextId + 1
        }
    emitBoxedFallback =
      let
        boxed = map (\(Tuple e ty) -> coerceGoExpr context.codegenStateRef context.modNameStr e ty TypeValue) pairs
        combined = case Array.uncons boxed of
          Just { head, tail } ->
            Array.foldl (\acc nxt -> GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatArrayPair") [ acc, nxt ]) head tail
          Nothing -> rawGo "gopurs_runtime.Value{}"
      in
        { stmts: captured.stmts
        , expr: combined
        , exprType: TypeValue
        , nextId: captured.nextId
        }
  pure case mbNativeExprs of
    Just (Tuple elemTy [ e0, e1 ]) -> emitTwo elemTy e0 e1
    Just (Tuple elemTy exprs) | Array.length exprs >= 3 -> emitMany elemTy exprs
    _ -> emitBoxedFallback

-- Only a concrete native consumer asks for this representation. Both array
-- values are evaluated before either buffer is read, exactly as in concat's
-- saturated FFI call. In particular, evaluating the right input may mutate a
-- boxed left input through foreign code; no early unboxing is permitted.
nativeArgument :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
nativeArgument translate context nextId expression = do
  let Tuple function spine = collectGoSpine expression
  target <- qualifiedTarget function
  guard (target.mbMod == Just (ModuleName "Data.Semigroup") && target.name == "concatArray")
  let args = getGoSpineArgs spine
  guard (Array.length args == 2)
  let
    mbNative = case getExprType expression of
      Array Int -> Just { elemTy: TypeInt64, sliceStr: "[]int64", prefix: "concatInt" }
      Array String -> Just { elemTy: TypeString, sliceStr: "[]string", prefix: "concatStr" }
      Array Number -> Just { elemTy: TypeFloat64, sliceStr: "[]float64", prefix: "concatNum" }
      _ -> Nothing
  { elemTy, sliceStr, prefix } <- mbNative
  let
    captured = CallArguments.capture { prefix: prefix <> "_arg_", markUsed: false }
      (\_ currentId argument -> translate (childContext context Nothing) currentId argument) nextId args
    suffix = show captured.nextId
    source argumentIndex =
      let name = prefix <> "_source_" <> show argumentIndex <> "_" <> suffix
          inputName = case Array.index captured.exprs argumentIndex of
            Just (GoVar variable) -> variable
            _ -> ""
      in arraySource inputName name (fromMaybe TypeValue (Array.index captured.exprTypes argumentIndex))
    left = source 0
    right = source 1
    output = prefix <> "_output_" <> suffix
    offset = prefix <> "_offset_" <> suffix
    index = prefix <> "_index_" <> suffix
    value = prefix <> "_value_" <> suffix
    lengthOf targetName = GoCall (GoVar "len") [ rawGo targetName ]
    copy sourceInfo = GoForRange (index <> ", " <> value <> " := range " <> sourceInfo.target)
      [ GoMutate (output <> "[" <> offset <> "+" <> index <> "]")
          (coerceGoExpr context.codegenStateRef context.modNameStr (GoVar value) sourceInfo.elementType elemTy) ]
    body = flattenStmts captured.stmts <>
      [ left.assignment, right.assignment
      , GoAssign output (GoCall (GoVar "make") [ rawGo sliceStr, GoBinOp "+" (lengthOf left.target) (lengthOf right.target) ])
      , GoAssign offset (GoInt 0)
      , copy left
      , GoMutate offset (lengthOf left.target)
      , copy right
      ]
  pure
    { stmts: StmtEmpty
    , expr: GoCall (GoFuncLit [] body (GoVar output) (TypeNativeArray elemTy)) []
    , exprType: TypeNativeArray elemTy
    , nextId: captured.nextId + 1
    }

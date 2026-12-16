module Gopurs.Intrinsics.ArrayConcat (emit, nativeArgument) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Gopurs.Intrinsics.ArrayIntrinsics.Source (arraySource)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (getExprType)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext, flattenStmts, StmtTree(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), ModuleName(..))

-- General saturated `Data.Semigroup.concatArray a b` lowering: stays native
-- when both operands are native homogeneous slices of the same scalar type,
-- and otherwise dispatches to `gopurs_runtime.ConcatArrayPair` (which preserves
-- `TypeStringArray`/`TypeInt32Array`/`TypeIntArray`/`TypeFloatArray` without
-- unboxing into `[]Value`).
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  target <- qualifiedTarget fn
  guard (target.mbMod == Just (ModuleName "Data.Semigroup") && target.name == "concatArray")
  guard (Array.length args == 2)
  let
    captured = CallArguments.capture { prefix: "concatArr_arg_", markUsed: false }
      (\_ currentId argument -> translate (childContext context Nothing) currentId argument) nextId args
    a0 = fromMaybe (rawGo "gopurs_runtime.Value{}") (Array.index captured.exprs 0)
    a1 = fromMaybe (rawGo "gopurs_runtime.Value{}") (Array.index captured.exprs 1)
    t0 = fromMaybe TypeValue (Array.index captured.exprTypes 0)
    t1 = fromMaybe TypeValue (Array.index captured.exprTypes 1)
  pure case t0, t1 of
    TypeNativeArray elemTy, TypeNativeArray elemTy2 | elemTy == elemTy2 && (elemTy == TypeString || elemTy == TypeInt64 || elemTy == TypeFloat64) ->
      let
        suffix = show captured.nextId
        lName = "concatNat_l_" <> suffix
        rName = "concatNat_r_" <> suffix
        outName = "concatNat_out_" <> suffix
        sliceStr = case elemTy of
          TypeString -> "[]string"
          TypeInt64 -> "[]int64"
          _ -> "[]float64"
        body =
          [ GoAssign lName a0
          , GoAssign rName a1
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
    _, _ ->
      let
        b0 = coerceGoExpr context.codegenStateRef context.modNameStr a0 t0 TypeValue
        b1 = coerceGoExpr context.codegenStateRef context.modNameStr a1 t1 TypeValue
      in
        { stmts: captured.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatArrayPair") [ b0, b1 ]
        , exprType: TypeValue
        , nextId: captured.nextId
        }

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

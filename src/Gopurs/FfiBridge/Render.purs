module Gopurs.FfiBridge.Render
  ( wrapper
  , valueWorker
  , missingImplementation
  ) where

import Prelude

import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Gopurs.FfiBridge.Effects as Effects
import Gopurs.FfiBridge.Signatures (NativeCandidate, workerReturnsNative)
import Gopurs.FfiBridge.Structured as Structured
import Gopurs.FfiBridge.TypeSupport (getTastArgType, getTastReturnType, instantiateDeclaration, isPointerNode, printTypeNode, tastForArity)
import Gopurs.FfiBridge.Values as Values
import Gopurs.FfiBridge.FfiTypes (FfiDecl, TypeNode(..))
import Gopurs.Ast.GoTypes (printExprType)
import PureScript.Backend.Optimizer.CoreFn (DataDecl, ExprType)

wrapper :: Array DataDecl -> FfiDecl -> Maybe ExprType -> String
wrapper dataDecls declaration mbTast = case mbTast >>= Effects.wrapper dataDecls (instantiateDeclaration declaration) of
  Just rendered -> rendered
  Nothing -> legacyWrapper dataDecls declaration mbTast

legacyWrapper :: Array DataDecl -> FfiDecl -> Maybe ExprType -> String
legacyWrapper dataDecls declaration mbTast =
  let
    d = instantiateDeclaration declaration
    tastComment = case mbTast of
      Just tast -> "// TAST: " <> printExprType tast <> "\n"
      Nothing -> "// TAST: Unknown\n"
  in
    tastComment <>
      if d.isVar then
        "gopurs_runtime.Box(" <> d.name <> ")"
      else
        let
          arity = Array.length d.args
          -- Zero-argument Go wrappers still consume the runtime's dummy Unit
          -- argument. Preserve that existing boundary, including Fn0 results.
          callTast = if arity == 0 then mbTast
            else map (\tast -> fromMaybe tast (tastForArity arity tast)) mbTast
          funcConstructor = if arity > 1 then "Func" <> show arity else "Func"
          boxedArgs =
            if arity == 0 then "_ gopurs_runtime.Value"
            else String.joinWith ", " (Array.mapWithIndex (\i _ -> "arg" <> show i <> " gopurs_runtime.Value") d.args)
          callFunc =
            if Array.null d.typeParams then d.name
            else d.name <> "[" <> String.joinWith ", " (map (const "gopurs_runtime.Value") d.typeParams) <> "]"
          argsCode = Array.concat (Array.mapWithIndex (Values.boxedArgument dataDecls callTast) d.args)
          call = callFunc <> "(" <> callArguments d <> ")"
          retCode = case d.ret of
            Nothing ->
              [ "\t" <> call
              , "\treturn gopurs_runtime.Value{}"
              ]
            Just r ->
              let
                wrapped = Values.toValue dataDecls r (callTast >>= getTastReturnType) "go_res"
                indented = String.replaceAll (Pattern "\n") (Replacement "\n\t") wrapped
              in
                [ "\tgo_res := " <> call
                ]
                  <> reusePointerResult d callTast
                  <> [ "\treturn " <> indented ]
        in
          "gopurs_runtime." <> funcConstructor <> "(func(" <> boxedArgs <> ") gopurs_runtime.Value {\n"
            <> String.joinWith "\n" argsCode <> "\n"
            <> String.joinWith "\n" retCode <> "\n})"

valueWorker :: Array DataDecl -> NativeCandidate -> String
valueWorker dataDecls { declaration, tast, callName } =
  let
    callTast = fromMaybe tast (tastForArity (Array.length declaration.args) tast)
    params = String.joinWith ", " (Array.mapWithIndex
      (\i t -> "arg" <> show i <> " " <> case t of
        TFunc _ _ -> "gopurs_runtime.Value"
        _ | isPointerNode t -> "gopurs_runtime.Value"
        _ -> printTypeNode t)
      declaration.args)
    args = Array.concat (Array.mapWithIndex (Values.nativeArgument dataDecls callTast) declaration.args)
    call = declaration.name <> "(" <> callArguments declaration <> ")"
    callLine = case declaration.ret of
      Nothing -> "\t" <> call
      Just _ -> "\tgo_res := " <> call
    nativeResult = workerReturnsNative declaration callTast
    resultType = case declaration.ret of
      Just t | nativeResult -> printTypeNode t
      _ -> "gopurs_runtime.Value"
    result = if nativeResult then [ "\treturn go_res" ]
      else reusePointerResult declaration (Just callTast) <> Values.workerReturn dataDecls callTast declaration.ret
  in
    "func " <> callName <> "(" <> params <> ") " <> resultType <> " {\n"
      <> String.joinWith "\n" args
      <> "\n" <> callLine
      <> "\n" <> String.joinWith "\n" result
      <> "\n}\n"

-- Reusing a returned input pointer preserves its existing envelope and GC
-- owner. Compare pointers at runtime; a fresh result must still be boxed.
-- Require the same PureScript type as well as the same Go pointer type.
-- Converted records must be rebuilt to include any native field mutations.
reusePointerResult :: FfiDecl -> Maybe ExprType -> Array String
reusePointerResult declaration mbTast = case declaration.ret, mbTast of
  Just result, Just tast | isPointerNode result ->
    Array.concat $ Array.mapWithIndex
      (\i argument -> case getTastArgType tast i, getTastReturnType tast of
        Just argumentType, Just resultType
          | argument == result && argumentType == resultType && not (Structured.needsConversion result resultType) ->
          [ "\tif go_res == go_arg" <> show i <> " { return arg" <> show i <> " }" ]
        _, _ -> [])
      declaration.args
  _, _ -> []

callArguments :: FfiDecl -> String
callArguments declaration = String.joinWith ", " (Array.mapWithIndex (\i _ -> "go_arg" <> show i) declaration.args)

missingImplementation :: String -> String -> String
missingImplementation exportName pursName =
  "var " <> exportName <> " = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { panic(\"FFI not implemented: " <> pursName <> "\"); return gopurs_runtime.Value{} })"

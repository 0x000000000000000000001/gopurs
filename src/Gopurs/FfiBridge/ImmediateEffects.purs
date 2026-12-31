module Gopurs.FfiBridge.ImmediateEffects
  ( key
  , factoryKey
  , statelessFactoryKey
  , signature
  , factorySignature
  , statelessFactorySignature
  , worker
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.FfiBridge.Effects as Effects
import Gopurs.FfiBridge.TypeSupport (getTastArgType, instantiateDeclaration, isByteSliceNode, tastForArity)
import Gopurs.FfiBridge.Values as Values
import Gopurs.FfiBridge.FfiTypes (FfiDecl, TypeNode(..))
import Gopurs.Ast.GoAst (GoType(..), goTypeToStr)
import Gopurs.Ast.GoSymbol (GoReference(..), foreignSymbol)
import Gopurs.Ast.GoTypes (isBytesExprType)
import PureScript.Backend.Optimizer.CoreFn (DataDecl, ExprType(..))

-- '$' cannot occur in a PureScript value identifier. Keep these signatures in
-- the existing worker table without making them ordinary callable bindings.
key :: String -> String
key name = "$gopursRunEffect$" <> name

factoryKey :: String -> String
factoryKey name = "$gopursEffectFactory$" <> name

statelessFactoryKey :: String -> String
statelessFactoryKey name = "$gopursStatelessEffectFactory$" <> name

type Candidate = { result :: ExprType, nativeResult :: Maybe TypeNode, isFactory :: Boolean }

candidate :: FfiDecl -> ExprType -> Maybe Candidate
candidate declaration tast = do
  contract <- Effects.effectContract tast
  guard (contract.kind == "effect" && not declaration.isVar)
  guard (Array.length declaration.args > 0 && Array.length declaration.args == Array.length contract.args)
  guard (Effects.problem declaration tast == Nothing)
  let inst = instantiateDeclaration declaration
  case inst.ret, inst.results of
    Just (TFunc [] result), [ _ ] -> Just { result: contract.result, nativeResult: result, isFactory: true }
    ret, results | not (Effects.isLegacy declaration) && Array.length results <= 1 ->
      Just { result: contract.result, nativeResult: ret, isFactory: false }
    _, _ -> Nothing

workerName :: FfiDecl -> String
workerName declaration = declaration.name <> "_runEffectWorker"

-- A polymorphic argument already crosses this native interface as Value.
-- Let the caller retain that conversion; Foreign and structured arguments
-- still need their ordinary bridge adaptation inside the worker.
argumentType :: Boolean -> ExprType -> Int -> TypeNode -> GoType
argumentType isFactory tast index native
  | not isFactory = case native, getTastArgType tast index of
      TNamed "gopurs_runtime.Value", _ -> TypeValue
      TNamed "int64", Just Int -> TypeInt64
      TNamed "float64", Just Number -> TypeFloat64
      TNamed "bool", Just Boolean -> TypeBool
      TNamed "string", Just String -> TypeString
      _, Just ty | isByteSliceNode native && isBytesExprType ty -> TypeBytes
      TNamed name, Just (TypeVar _) | name == "any" || name == "interface{}" -> TypeInterface "interface{}"
      _, _ -> TypeValue
  | otherwise = case native, getTastArgType tast index of
      TNamed name, Just (TypeVar _) | name == "any" || name == "interface{}" -> TypeInterface "interface{}"
      _, _ -> TypeValue

workerReturnType :: Candidate -> GoType
workerReturnType c
  | c.isFactory = TypeValue
  | otherwise = case c.nativeResult, c.result of
      Just (TNamed "gopurs_runtime.Value"), _ -> TypeValue
      Just (TNamed "int64"), Int -> TypeInt64
      Just (TNamed "float64"), Number -> TypeFloat64
      Just (TNamed "bool"), Boolean -> TypeBool
      Just (TNamed "string"), String -> TypeString
      Just native, ty | isByteSliceNode native && isBytesExprType ty -> TypeBytes
      _, _ -> TypeValue

directArgumentType :: ExprType -> Int -> TypeNode -> Maybe GoType
directArgumentType tast index native = case native, getTastArgType tast index of
  TNamed name, Just (TypeVar _) | name == "any" || name == "interface{}" -> Just (TypeInterface "interface{}")
  TNamed "gopurs_runtime.Value", _ -> Just TypeValue
  TNamed "int64", Just Int -> Just TypeInt64
  TNamed "float64", Just Number -> Just TypeFloat64
  TNamed "bool", Just Boolean -> Just TypeBool
  TNamed "string", Just String -> Just TypeString
  _, Just ty | isByteSliceNode native && isBytesExprType ty -> Just TypeBytes
  _, _ -> Nothing

-- Direct invocation must preserve Values.toValue without module dataDecls
-- (so never admit ADTs/newtypes/records/functions through an `any` boundary).
directReturnType :: Maybe TypeNode -> ExprType -> Maybe GoType
directReturnType native result = case native, result of
  Just (TNamed "gopurs_runtime.Value"), _ -> Just TypeValue
  Just (TNamed name), _ | (name == "any" || name == "interface{}") && simpleBoxable result -> Just (TypeInterface "interface{}")
  Just (TNamed "int64"), Int -> Just TypeInt64
  Just (TNamed "float64"), Number -> Just TypeFloat64
  Just (TNamed "bool"), Boolean -> Just TypeBool
  Just (TNamed "string"), String -> Just TypeString
  Just node, ty | isByteSliceNode node && isBytesExprType ty -> Just TypeBytes
  _, _ -> Nothing
  where
  simpleBoxable = case _ of
    TypeVar _ -> true
    Int -> true
    Number -> true
    String -> true
    Boolean -> true
    Char -> true
    Unit -> true
    ty | isBytesExprType ty -> true
    _ -> false

signature :: String -> FfiDecl -> ExprType -> Maybe FunctionInfo
signature owner declaration tast = do
  c <- candidate declaration tast
  let
    inst = instantiateDeclaration declaration
    callTast = fromMaybe tast (tastForArity (Array.length inst.args) tast)
  pure
    { arrayFold: Nothing, codePointFold: Nothing, pureWorker: Nothing, reference: SymbolReference (foreignSymbol owner (workerName declaration))
    , fArgs: Array.mapWithIndex (argumentType c.isFactory callTast) inst.args
    , fRet: workerReturnType c
    , arity: Array.length inst.args
    }

factorySignature :: String -> FfiDecl -> ExprType -> Maybe FunctionInfo
factorySignature owner declaration tast = do
  guard (Array.null declaration.typeParams)
  c <- candidate declaration tast
  guard c.isFactory
  let callTast = fromMaybe tast (tastForArity (Array.length declaration.args) tast)
  fArgs <- traverse (\(Tuple index native) -> directArgumentType callTast index native) (Array.mapWithIndex Tuple declaration.args)
  ret <- directReturnType c.nativeResult c.result
  pure
    { arrayFold: Nothing, codePointFold: Nothing, pureWorker: Nothing, reference: SymbolReference (foreignSymbol owner declaration.name)
    , fArgs
    , fRet: TypeFunc [] ret
    , arity: Array.length declaration.args
    }

statelessFactorySignature :: String -> FfiDecl -> ExprType -> Maybe FunctionInfo
statelessFactorySignature owner declaration tast = do
  guard (declaration.statelessEffectFactory == Just true)
  factorySignature owner declaration tast

-- Only an immediately executed action uses this worker. Its original boxed
-- entry remains authoritative for saved actions and first-class functions.
-- The factory is still called before its thunk, and dynamic native results
-- retain Values.toValue's ordinary Box fallback (they need not be Value).
worker :: Array DataDecl -> FfiDecl -> ExprType -> Maybe String
worker dataDecls declaration tast = do
  c <- candidate declaration tast
  let
    inst = instantiateDeclaration declaration
    callTast = fromMaybe tast (tastForArity (Array.length inst.args) tast)
    retGoTy = workerReturnType c
    params = String.joinWith ", " (Array.mapWithIndex (\i native -> "arg" <> show i <> " " <> goTypeToStr (argumentType c.isFactory callTast i native)) inst.args)
    convert i native = case argumentType c.isFactory callTast i native of
      TypeInterface _ -> [ "go_arg" <> show i <> " := arg" <> show i ]
      TypeInt64 -> [ "go_arg" <> show i <> " := arg" <> show i ]
      TypeFloat64 -> [ "go_arg" <> show i <> " := arg" <> show i ]
      TypeBool -> [ "go_arg" <> show i <> " := arg" <> show i ]
      TypeString -> [ "go_arg" <> show i <> " := arg" <> show i ]
      TypeBytes -> [ "go_arg" <> show i <> " := arg" <> show i ]
      _ -> Values.boxedArgument dataDecls (Just callTast) i native
    conversions = String.joinWith "\n" (Array.concat (Array.mapWithIndex convert inst.args))
    args = String.joinWith ", " (Array.mapWithIndex (\i _ -> "go_arg" <> show i) inst.args)
    callName =
      if Array.null declaration.typeParams then declaration.name
      else declaration.name <> "[" <> String.joinWith ", " (map (const "gopurs_runtime.Value") declaration.typeParams) <> "]"
    body =
      if c.isFactory then
        let
          result = case c.nativeResult of
            Nothing -> "go_action()\nreturn gopurs_runtime.Value{}"
            Just native -> "go_result := go_action()\nreturn " <> Values.toValue dataDecls native (Just c.result) "go_result"
        in
          "go_action := " <> callName <> "(" <> args <> ")\n" <> result
      else
        case c.nativeResult, retGoTy of
          Nothing, _ ->
            callName <> "(" <> args <> ")\nreturn gopurs_runtime.Value{}"
          Just _, TypeInt64 ->
            "return " <> callName <> "(" <> args <> ")"
          Just _, TypeFloat64 ->
            "return " <> callName <> "(" <> args <> ")"
          Just _, TypeBool ->
            "return " <> callName <> "(" <> args <> ")"
          Just _, TypeString ->
            "return " <> callName <> "(" <> args <> ")"
          Just _, TypeBytes ->
            "return " <> callName <> "(" <> args <> ")"
          Just (TNamed "gopurs_runtime.Value"), TypeValue ->
            "return " <> callName <> "(" <> args <> ")"
          Just native, _ ->
            "go_result := " <> callName <> "(" <> args <> ")\nreturn " <> Values.toValue dataDecls native (Just c.result) "go_result"
  pure ("func " <> workerName declaration <> "(" <> params <> ") " <> goTypeToStr retGoTy <> " {\n"
    <> conversions <> "\n" <> body <> "\n}\n")

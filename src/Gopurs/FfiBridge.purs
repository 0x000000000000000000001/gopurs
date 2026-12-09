module Gopurs.FfiBridge
  ( generateFfiBridge
  , missingImplementations
  , ffiFunctionInfos
  , ffiProblems
  , ffiProblemsWithTypes
  , ffiAnyWarnings
  , ffiAnyWarningsWithTypes
  , ffiValueWorkers
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.FfiBridge.Effects as Effects
import Gopurs.FfiBridge.ImmediateEffects as ImmediateEffects
import Gopurs.FfiBridge.Render as Render
import Gopurs.FfiBridge.Signatures (NativeCandidate)
import Gopurs.FfiBridge.Signatures as Signatures
import Gopurs.FfiBridge.FfiTypes (FfiDecl, TypeNode(..))
import Gopurs.Ast.GoTypes (printExprType)
import Gopurs.FfiBridge.TypeSupport (getTastArgType, getTastReturnType, instantiateDeclaration, isUncurriedFunction, printTypeNode, resolveNewtype, tastForArity)
import Gopurs.Ast.GoAst (capitalize, sanitizeName)
import PureScript.Backend.Optimizer.CoreFn (DataDecl, ExprType(..), Ident(..))

-- Every foreign binding keeps a boxed entry, including first-class uses and
-- declarations that cannot publish a direct native-call signature.
generateFfiBridge :: String -> Array DataDecl -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> String
generateFfiBridge modNameStr dataDecls decls foreigns = String.joinWith "\n" (map bridge foreigns)
  where
  bridge (Tuple (Ident name) tast) =
    let exportName = foreignExportName modNameStr name
    in
      case Signatures.matchDeclaration modNameStr decls name of
        Nothing | unitConstant modNameStr name tast -> "var " <> exportName <> " = gopurs_runtime.Value{}"
        Nothing -> Render.missingImplementation exportName name
        Just declaration -> "var " <> exportName <> " = " <> Render.wrapper dataDecls declaration (map (resolveNewtype dataDecls) tast)

-- The driver records these alongside the generated stubs. Reachability is
-- checked after translation, when intrinsic calls have already disappeared.
missingImplementations :: String -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array { binding :: String, symbol :: String }
missingImplementations modNameStr decls = Array.mapMaybe \(Tuple (Ident name) tast) ->
  case Signatures.matchDeclaration modNameStr decls name of
    Nothing | unitConstant modNameStr name tast -> Nothing
    Nothing -> Just { binding: foreignExportName modNameStr name, symbol: name }
    Just _ -> Nothing

foreignExportName :: String -> String -> String
foreignExportName modNameStr name = "_Gopurs_" <> modNameStr <> "_" <> capitalize (sanitizeName name)

-- The canonical Unit value has a single representation. Materialize that
-- value when using stock prelude, while keeping explicit Go FFI authoritative.
unitConstant :: String -> String -> Maybe ExprType -> Boolean
unitConstant "Data_Unit" "unit" (Just Unit) = true
unitConstant _ _ _ = false

-- Only publish signatures whose arguments and result can cross a direct call.
ffiFunctionInfos :: String -> Array (Tuple Ident (Maybe ExprType)) -> Array FfiDecl -> Map String FunctionInfo
ffiFunctionInfos modNameStr foreigns decls = Map.fromFoldable
  (Array.mapMaybe signature foreigns
    <> Array.mapMaybe effectSignature foreigns
    <> Array.mapMaybe effectFactorySignature foreigns
    <> Array.mapMaybe statelessEffectFactorySignature foreigns)
  where
  effectSignature (Tuple (Ident name) mbTast) = do
    tast <- mbTast
    declaration <- Signatures.matchDeclaration modNameStr decls name
    info <- ImmediateEffects.signature modNameStr declaration tast
    pure (Tuple (ImmediateEffects.key name) info)

  effectFactorySignature (Tuple (Ident name) mbTast) = do
    tast <- mbTast
    declaration <- Signatures.matchDeclaration modNameStr decls name
    info <- ImmediateEffects.factorySignature modNameStr declaration tast
    pure (Tuple (ImmediateEffects.factoryKey name) info)

  statelessEffectFactorySignature (Tuple (Ident name) mbTast) = do
    tast <- mbTast
    declaration <- Signatures.matchDeclaration modNameStr decls name
    info <- ImmediateEffects.statelessFactorySignature modNameStr declaration tast
    pure (Tuple (ImmediateEffects.statelessFactoryKey name) info)

  signature foreignBinding@(Tuple (Ident name) _) = do
    candidate <- nativeForeign modNameStr decls foreignBinding
    info <- Signatures.functionInfo modNameStr candidate
    pure (Tuple name info)

-- Worker emission uses candidate eligibility, before the stricter signature
-- check above. Some generated workers therefore remain unused by direct calls.
ffiValueWorkers :: String -> Array DataDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array FfiDecl -> String
ffiValueWorkers modNameStr dataDecls foreigns decls = String.joinWith "\n" (Array.mapMaybe worker foreigns <> Array.mapMaybe effectWorker foreigns)
  where
  effectWorker (Tuple (Ident name) mbTast) = do
    tast <- mbTast
    declaration <- Signatures.matchDeclaration modNameStr decls name
    ImmediateEffects.worker dataDecls declaration (resolveNewtype dataDecls tast)

  worker foreignBinding = do
    candidate <- nativeForeign modNameStr decls foreignBinding
    if candidate.requiresWorker then Just (Render.valueWorker dataDecls candidate) else Nothing

nativeForeign :: String -> Array FfiDecl -> Tuple Ident (Maybe ExprType) -> Maybe NativeCandidate
nativeForeign modNameStr decls (Tuple (Ident name) mbTast) = do
  tast <- mbTast
  declaration <- Signatures.matchDeclaration modNameStr decls name
  Signatures.nativeCandidate declaration tast

-- Reject incompatible contracts before publishing any Go output. The driver
-- supplies the original module and handwritten source path around these facts.
ffiProblems :: String -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array String
ffiProblems modName decls = Array.mapMaybe \(Tuple (Ident name) tast) -> do
  d <- Signatures.matchDeclaration modName decls name
  t <- tast
  reason <- Effects.problem d t
  pure (name <> " at " <> show d.line <> ":" <> show d.column
    <> ": Go (" <> String.joinWith ", " (map printTypeNode d.args)
    <> ") -> (" <> String.joinWith ", " (map printTypeNode d.results)
    <> "); PureScript " <> printExprType t <> ". " <> reason)

ffiProblemsWithTypes :: String -> Array DataDecl -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array String
ffiProblemsWithTypes modName dataDecls decls = ffiProblems modName decls <<< map (map (map (resolveNewtype dataDecls)))

-- Opt-in diagnostic (GOPURS_WARN_FFI_ANY=1): warn when a Go FFI function maps
-- a polymorphic TAST type variable (or Array of one) to Go `any`/`interface{}`
-- instead of `gopurs_runtime.Value` or a Go type parameter `[T any]`.
ffiAnyWarnings :: String -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array String
ffiAnyWarnings modName decls = Array.concatMap \(Tuple (Ident name) mbTast) ->
  case Signatures.matchDeclaration modName decls name, mbTast of
    Just rawDecl, Just tast | not rawDecl.isVar ->
      let
        d = instantiateDeclaration rawDecl
        arity = Array.length d.args
        callTast = if arity == 0 then Just tast else tastForArity arity tast
        argIssues = Array.concat $ Array.mapWithIndex
          (\i goArg -> case callTast >>= (\t -> getTastArgType t i) of
            Just tastArg -> findAnyTypeVarIssues ("argument " <> show (i + 1)) goArg tastArg
            Nothing -> [])
          d.args
        retIssues = case d.ret, callTast >>= getTastReturnType of
          Just goRet, Just tastRet -> findAnyTypeVarIssues "result" goRet (unwrapReturnEffect goRet tastRet)
          _, _ -> []
        issues = argIssues <> retIssues
      in
        if Array.null issues then []
        else
          [ name <> " at " <> show d.line <> ":" <> show d.column
              <> " uses Go any/interface{} for polymorphic TAST type variable(s) ("
              <> String.joinWith ", " issues
              <> "); prefer gopurs_runtime.Value or a Go type parameter [T any] to avoid runtime.convT boxing."
          ]
    _, _ -> []

ffiAnyWarningsWithTypes :: String -> Array DataDecl -> Array FfiDecl -> Array (Tuple Ident (Maybe ExprType)) -> Array String
ffiAnyWarningsWithTypes modName dataDecls decls =
  ffiAnyWarnings modName decls <<< map (map (map (resolveNewtype dataDecls)))

isAnyTypeNode :: TypeNode -> Boolean
isAnyTypeNode = case _ of
  TNamed "any" -> true
  TNamed "interface{}" -> true
  TInterface "any" -> true
  TInterface "interface{}" -> true
  _ -> false

stripQuantifiers :: ExprType -> ExprType
stripQuantifiers = case _ of
  ForAll _ body -> stripQuantifiers body
  ConstrainedType _ body -> stripQuantifiers body
  other -> other

unwrapEffectResult :: ExprType -> Maybe ExprType
unwrapEffectResult ty = case stripQuantifiers ty of
  ADT "Effect.Effect" _ [ inner ] -> Just inner
  ADT "Control.Monad.ST.Internal.ST" _ [ _, inner ] -> Just inner
  ADT "Effect.Aff.Aff" _ [ inner ] -> Just inner
  TypeApp (ADT "Effect.Effect" _ []) [ inner ] -> Just inner
  TypeApp (TypeApp (ADT "Control.Monad.ST.Internal.ST" _ []) [ _ ]) [ inner ] -> Just inner
  TypeApp (ADT "Control.Monad.ST.Internal.ST" _ [ _ ]) [ inner ] -> Just inner
  TypeApp (ADT "Effect.Aff.Aff" _ []) [ inner ] -> Just inner
  _ -> Nothing

unwrapReturnEffect :: TypeNode -> ExprType -> ExprType
unwrapReturnEffect goRet tastRet = case goRet of
  TFunc [] (Just _) -> tastRet
  _ -> case unwrapEffectResult tastRet of
    Just inner -> inner
    Nothing -> tastRet

findAnyTypeVarIssues :: String -> TypeNode -> ExprType -> Array String
findAnyTypeVarIssues label goType tastType = case goType, stripQuantifiers tastType of
  goT, TypeVar v | isAnyTypeNode goT ->
    [ label <> " (" <> printTypeNode goT <> " for " <> v <> ")" ]
  TArray elem, Array inner | isAnyTypeNode elem -> case stripQuantifiers inner of
    TypeVar v -> [ label <> " (" <> printTypeNode goType <> " for Array " <> v <> ")" ]
    _ -> []
  TArray elem, TypeApp (ADT "Prim.Array" _ []) [ inner ] | isAnyTypeNode elem -> case stripQuantifiers inner of
    TypeVar v -> [ label <> " (" <> printTypeNode goType <> " for Array " <> v <> ")" ]
    _ -> []
  TFunc [] (Just innerGoRet), t -> case unwrapEffectResult t of
    Just innerTast -> findAnyTypeVarIssues label innerGoRet innerTast
    Nothing -> []
  TFunc cbArgs cbRet, t | isFunctionTast t ->
    let
      cbArity = Array.length cbArgs
      cbTast = if cbArity == 0 then Just t else tastForArity cbArity t
      argIssues = Array.concat $ Array.mapWithIndex
        (\i cbArg -> case cbTast >>= (\ct -> getTastArgType ct i) of
          Just ctArg -> findAnyTypeVarIssues (label <> " callback argument " <> show (i + 1)) cbArg ctArg
          Nothing -> [])
        cbArgs
      retIssues = case cbRet, cbTast >>= getTastReturnType of
        Just r, Just ctRet -> findAnyTypeVarIssues (label <> " callback result") r (unwrapReturnEffect r ctRet)
        _, _ -> []
    in
      argIssues <> retIssues
  _, _ -> []
  where
  isFunctionTast = case _ of
    Func _ _ -> true
    ADT name _ _ -> isUncurriedFunction name
    _ -> false

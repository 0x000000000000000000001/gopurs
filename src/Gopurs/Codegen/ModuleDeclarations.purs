module Gopurs.Codegen.ModuleDeclarations (constructors, initState) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), constructorNames, rawGo, sanitizeName)
import Gopurs.Ast.GoConversions (boxGoExpr)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.GoTypes (instantiateGenericGoType, structFieldGoTypeOf)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.FfiSupport (hashString)

initState :: CodegenMetadata -> String -> BackendModule -> Effect (Ref CodegenState)
initState metadata modNameStr mod = do
  ref <- Ref.new { declarations: [], globalId: 0, reboxPairs: Set.empty, recordUnboxers: Map.empty, recordBoxers: Map.empty, flatSumAdts: metadata.flatSumAdts }
  let ctorDecls = constructors ref metadata modNameStr mod
  Ref.modify_ (\s -> s { declarations = ctorDecls <> s.declarations }) ref
  pure ref

-- Constructor structs and class getter registration share their source order.
constructors :: Ref CodegenState -> CodegenMetadata -> String -> BackendModule -> Array GoDecl
constructors codegenStateRef metadata@{ classDeclsFields } modNameStr mod =
  Array.concatMap
    (\decl -> Array.concatMap
      (\ctor ->
        let
          goFieldTypes = map (structFieldGoTypeOf metadata decl.vars modNameStr) ctor.fields
          structName = (constructorNames modNameStr ctor.name).structName
          structDecl = GoStructDecl
            { name: (constructorNames modNameStr ctor.name).symbol
            , typeParams: map (\v -> Tuple ("T_" <> sanitizeName v) (TypeInterface "any")) decl.vars
            , fields: Array.cons (Tuple "Rc" TypeUint32) (Array.mapWithIndex (\i ty -> Tuple ("V" <> show i) ty) goFieldTypes)
            }
          fullName = unwrap mod.name <> "." <> ctor.name
        in
          case Map.lookup fullName classDeclsFields of
            Nothing -> [ structDecl ]
            Just info ->
              let
                pkgNameStr = String.replaceAll (Pattern ".") (Replacement "_") (unwrap mod.name)
                baseStructName = (constructorNames pkgNameStr ctor.name).baseStructName
                hashStr = hashString baseStructName
                allValueFields = Array.all (\ty -> case ty of
                  TypeValue -> true
                  TypeGenericParam _ -> true
                  _ -> false) goFieldTypes
                body = if allValueFields then
                  let
                    fieldArgs = map (\f -> "\"" <> f.name <> "\"") info.fields
                    argsList = String.joinWith ", " ([ hashStr, "\"" <> structName <> "\"" ] <> fieldArgs)
                  in
                    rawGo ("\tgopurs_runtime.RegisterValueDict(" <> argsList <> ")")
                else
                  let
                    typeParamsGetter = if Array.null decl.vars then "" else "[" <> String.joinWith ", " (map (const "gopurs_runtime.Value") decl.vars) <> "]"
                    -- The erased cast instantiates every generic parameter with
                    -- gopurs_runtime.Value, so box each field using its erased
                    -- GoType via boxGoExpr (preserving ADT tags, records, slices,
                    -- flat sums, and generic pointer reboxing).
                    fieldBranches = Array.mapWithIndex
                      (\i f ->
                        let
                          fieldExpr = GoSelector (GoVar "c") ("V" <> show i)
                          erasedTy = instantiateGenericGoType Map.empty (fromMaybe TypeValue (Array.index goFieldTypes i))
                          boxed = boxGoExpr codegenStateRef modNameStr fieldExpr erasedTy
                        in
                          GoIfElse (GoBinOp "==" (GoVar "key") (GoString f.name)) [ GoReturn boxed ] [])
                      info.fields
                    stmts =
                      [ GoAssign "c" (rawGo ("(*" <> structName <> typeParamsGetter <> ")(ptr)"))
                      , GoMutate "_" (GoVar "c")
                      ]
                      <> fieldBranches
                      <> [ GoCall (GoVar "panic") [ GoBinOp "+" (GoString ("Key not found in dictionary " <> structName <> ": ")) (GoVar "key") ] ]
                  in
                    GoMutate
                      ("gopurs_runtime.StructGetters[" <> hashStr <> "]")
                      (GoFuncBlock
                        [ Tuple "ptr" (TypeInterface "unsafe.Pointer")
                        , Tuple "key" TypeString
                        ]
                        stmts
                        TypeValue)
              in
                [ structDecl, GoInitDecl (generated modNameStr ("register/" <> structName)) body ])
      decl.constructors)
    mod.dataDecls

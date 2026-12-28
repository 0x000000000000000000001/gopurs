module Gopurs.Codegen.ModuleDeclarations (constructors) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Ast.GoAst (GoDecl(..), GoType(..), constructorNames, rawGo, sanitizeName)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Ast.GoTypes (structFieldGoTypeOf)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- Constructor structs and class getter registration share their source order.
constructors :: CodegenMetadata -> String -> BackendModule -> Array GoDecl
constructors metadata@{ classDeclsFields } modNameStr mod =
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
                    cases = Array.mapWithIndex
                      (\i f ->
                        let
                          field = "c.V" <> show i
                          -- Enum fields store constructor tags; Value / generic slots
                          -- are already gopurs_runtime.Value in the erased getter cast.
                          boxed = case Array.index goFieldTypes i of
                            Just TypeValue -> field
                            Just (TypeGenericParam _) -> field
                            Just TypeUint32 -> "gopurs_runtime.Value{Type: 9, IntVal: int64(" <> field <> ")}"
                            Just TypeInt64 -> "gopurs_runtime.Int(" <> field <> ")"
                            Just TypeFloat64 -> "gopurs_runtime.Float(" <> field <> ")"
                            Just TypeString -> "gopurs_runtime.Str(" <> field <> ")"
                            Just TypeBool -> "gopurs_runtime.Bool(" <> field <> ")"
                            Just TypeBytes -> "gopurs_runtime.Bytes(" <> field <> ")"
                            _ -> "gopurs_runtime.Box(" <> field <> ")"
                        in
                          "\t\tcase \"" <> f.name <> "\": return " <> boxed)
                      info.fields
                  in
                    -- The registration body remains an opaque fragment with its
                    -- runtime/unsafe dependencies; its declaration is structured.
                    rawGo ("\tgopurs_runtime.StructGetters[" <> hashStr <> "] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {\n\t\tc := (*" <> structName <> typeParamsGetter <> ")(ptr)\n\t\t_ = c\n\t\tswitch key {\n" <> String.joinWith "\n" cases <> "\n\t\tdefault: panic(\"Key not found in dictionary " <> structName <> ": \" + key)\n\t\t}\n\t}")
              in
                [ structDecl, GoInitDecl (generated modNameStr ("register/" <> structName)) body ])
      decl.constructors)
    mod.dataDecls

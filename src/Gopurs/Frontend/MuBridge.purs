module Gopurs.Frontend.MuBridge
  ( muModuleToCoreFn
  ) where

import Prelude

import Data.Array as Array
import Data.Either (Either(..))
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.Tuple (Tuple(..))
import Gopurs.Frontend.MuHost as Host
import Mu.Api (ptrMemoApply)
import Mu.CoreFn.Types as Mu
import PureScript.Backend.Optimizer.CoreFn as Pbo

-- | Direct 1-to-1 structural bridge from `mu`'s in-memory TAST (`Mu.CoreFn.Types.Module`)
-- | to PBO's `PureScript.Backend.Optimizer.CoreFn.Module Ann`.
-- | Zero JSON serialization or deserialization on the hot path; preserves full
-- | TAST v1/v2/v3 metadata (`dataDecls`, `classDecls`, `TypeApp`, `ConstrainedType`,
-- | ordered `Row`s, `foreign` types, and `SourceUsage` facts).
-- | Uses per-module pointer memoization (`Host.PtrMemo`) so shared `Mu.CoreFnType`
-- | DAGs retain exact structural pointer sharing in `Pbo.ExprType` (matching JSON
-- | `typeTable` interning and avoiding exponential memory/wire expansion).
muModuleToCoreFn :: Mu.Module -> Pbo.Module Pbo.Ann
muModuleToCoreFn mod =
  let
    tyMemo = Host.newPtrMemo 256

    convType :: Mu.CoreFnType -> Pbo.ExprType
    convType t = case t of
      Mu.CFInt -> Pbo.Int
      Mu.CFNumber -> Pbo.Number
      Mu.CFString -> Pbo.String
      Mu.CFBoolean -> Pbo.Boolean
      Mu.CFChar -> Pbo.Char
      Mu.CFUnit -> Pbo.Unit
      Mu.CFAny -> Pbo.Any
      Mu.CFTypeLevelString s -> Pbo.TypeLevelString s
      Mu.CFTypeVar v -> Pbo.TypeVar v
      _ -> ptrMemoApply tyMemo convTypeCompound t

    convTypeCompound :: Mu.CoreFnType -> Pbo.ExprType
    convTypeCompound = case _ of
      Mu.CFArray t -> Pbo.Array (convType t)
      Mu.CFAdt parts args -> Pbo.ADT (String.joinWith "." parts) parts (map convType args)
      Mu.CFTypeApp c args -> Pbo.TypeApp (convType c) (map convType args)
      Mu.CFFunc args ret -> Pbo.Func (map convType args) (convType ret)
      Mu.CFRow fields mbTail ->
        Pbo.Row (map (\(Tuple lbl t) -> Tuple lbl (convType t)) fields) (map convType mbTail)
      Mu.CFRecord inner -> Pbo.Record (convType inner)
      Mu.CFForAll vars body -> Pbo.ForAll vars (convType body)
      Mu.CFTypeLam vars body -> Pbo.TypeLam vars (convType body)
      Mu.CFConstrainedType constraints body ->
        Pbo.ConstrainedType
          (map (\(Tuple cls args) -> Tuple cls (map convType args)) constraints)
          (convType body)
      other -> convType other

    modName = convModName mod.moduleName
    span =
      { path: mod.modulePath
      , start: mod.sourceSpan.start
      , end: mod.sourceSpan.end
      }
    imports =
      map (\(Tuple ann mn) -> Pbo.Import (convAnn convType modName ann) (convModName mn)) mod.imports
    exports = map Pbo.Ident mod.exports
    reExports =
      Array.concatMap
        (\(Tuple mn names) ->
          let pmn = convModName mn
          in map (\n -> Pbo.ReExport pmn (Pbo.Ident n)) names
        )
        mod.reExports
    dataDecls = map (convDataDecl convType) mod.dataDecls
    classDecls = map (convClassDecl convType) mod.classDecls
    decls = map (convBind convType modName) mod.decls
    foreignMap =
      Map.fromFoldable
        (map (\(Tuple ann name) -> Tuple (Pbo.Ident name) (map convType ann.typ)) mod.foreigns)
  in
    Pbo.Module
      { name: modName
      , path: mod.modulePath
      , span
      , imports
      , exports
      , reExports
      , dataDecls
      , classDecls
      , decls
      , foreign: foreignMap
      , comments: map convComment mod.comments
      }

convComment :: Mu.Comment -> Pbo.Comment
convComment = case _ of
  Mu.LineComment s -> Pbo.LineComment s
  Mu.BlockComment s -> Pbo.BlockComment s

convModName :: Mu.ModuleName -> Pbo.ModuleName
convModName parts = Pbo.ModuleName (String.joinWith "." parts)

convQualified :: forall a. (String -> a) -> Mu.Qualified String -> Pbo.Qualified a
convQualified wrap (Mu.Qualified mbMod name) =
  Pbo.Qualified (map convModName mbMod) (wrap name)

convAnn :: (Mu.CoreFnType -> Pbo.ExprType) -> Pbo.ModuleName -> Mu.Ann -> Pbo.Ann
convAnn convType curMod ann =
  Pbo.Ann
    { span: Pbo.emptySpan
    , meta: map convMeta ann.meta
    , type: map convType ann.typ
    , sourceUsage: ann.usage >>= convUsage curMod
    }

convUsage :: Pbo.ModuleName -> Mu.UsageInfo -> Maybe Pbo.SourceUsage
convUsage curMod u =
  let
    bu = map
      (\b ->
        { binding: Pbo.SourceBindingId { moduleName: curMod, bindingId: b.bindingId }
        , maxUses: b.maxUses
        , hasEscapingUseContext: b.hasEscapingUseContext
        }
      )
      u.bindingUsage
    vu = map
      (\v ->
        { binding: Pbo.SourceBindingId { moduleName: curMod, bindingId: v.bindingId }
        , lastLocalUse: if v.lastLocalUse then Just true else Nothing
        }
      )
      u.variableUse
  in
    case bu, vu of
      Nothing, Nothing -> Nothing
      _, _ -> Just { bindingUsage: bu, variableUse: vu }

convMeta :: Mu.Meta -> Pbo.Meta
convMeta = case _ of
  Mu.IsConstructor ct fs ->
    Pbo.IsConstructor (convCtorType ct) (map Pbo.Ident fs)
  Mu.IsNewtype -> Pbo.IsNewtype
  Mu.IsTypeClassConstructor -> Pbo.IsTypeClassConstructor
  Mu.IsForeign -> Pbo.IsForeign
  Mu.IsWhere -> Pbo.IsWhere
  Mu.IsSyntheticApp -> Pbo.IsSyntheticApp

convCtorType :: Mu.ConstructorType -> Pbo.ConstructorType
convCtorType = case _ of
  Mu.ProductType -> Pbo.ProductType
  Mu.SumType -> Pbo.SumType

convDataDecl :: (Mu.CoreFnType -> Pbo.ExprType) -> Mu.DataDecl -> Pbo.DataDecl
convDataDecl convType d =
  { name: d.name
  , vars: d.typeVars
  , constructors:
      map (\c -> { name: c.name, fields: map convType c.fields }) d.constructors
  }

convClassDecl :: (Mu.CoreFnType -> Pbo.ExprType) -> Mu.ClassDecl -> Pbo.ClassDecl
convClassDecl convType c =
  { name: c.name
  , vars: c.typeVars
  , superclasses:
      map (\(Tuple cls args) -> Tuple cls (map convType args)) c.superclasses
  , methods:
      map (\(Tuple m t) -> Tuple m (convType t)) c.methods
  }

convBind :: (Mu.CoreFnType -> Pbo.ExprType) -> Pbo.ModuleName -> Mu.Bind -> Pbo.Bind Pbo.Ann
convBind convType curMod = case _ of
  Mu.NonRec ann ident expr ->
    Pbo.NonRec (Pbo.Binding (convAnn convType curMod ann) (Pbo.Ident ident) (convExpr convType curMod expr))
  Mu.Rec bs ->
    Pbo.Rec
      (map (\b -> Pbo.Binding (convAnn convType curMod b.ann) (Pbo.Ident b.ident) (convExpr convType curMod b.expr)) bs)

convExpr :: (Mu.CoreFnType -> Pbo.ExprType) -> Pbo.ModuleName -> Mu.Expr -> Pbo.Expr Pbo.Ann
convExpr convType curMod = go
  where
  go = case _ of
    Mu.Var ann q ->
      Pbo.ExprVar (convAnn convType curMod ann) (convQualified Pbo.Ident q)
    Mu.Literal ann lit ->
      Pbo.ExprLit (convAnn convType curMod ann) (convLit go lit)
    Mu.Constructor ann typeName ctorName fields ->
      Pbo.ExprConstructor (convAnn convType curMod ann) (Pbo.ProperName typeName) (Pbo.Ident ctorName) fields
    Mu.Accessor ann field expr ->
      Pbo.ExprAccessor (convAnn convType curMod ann) (go expr) field
    Mu.ObjectUpdate ann expr _ upds ->
      Pbo.ExprUpdate (convAnn convType curMod ann) (go expr)
        (map (\(Tuple k v) -> Pbo.Prop k (go v)) upds)
    Mu.Abs ann param body ->
      Pbo.ExprAbs (convAnn convType curMod ann) (Pbo.Ident param) (go body)
    Mu.App ann fn arg ->
      Pbo.ExprApp (convAnn convType curMod ann) (go fn) (go arg)
    Mu.TypeApp ann expr ty ->
      Pbo.ExprTypeApp (convAnn convType curMod ann) (go expr) (convType ty)
    Mu.Case ann scs alts ->
      Pbo.ExprCase (convAnn convType curMod ann) (map go scs) (map (convAlt convType curMod) alts)
    Mu.Let ann binds body ->
      Pbo.ExprLet (convAnn convType curMod ann) (map (convBind convType curMod) binds) (go body)

convAlt :: (Mu.CoreFnType -> Pbo.ExprType) -> Pbo.ModuleName -> Mu.CaseAlternative -> Pbo.CaseAlternative Pbo.Ann
convAlt convType curMod (Mu.CaseAlternative binders res) =
  Pbo.CaseAlternative
    (map (convBinder convType curMod) binders)
    case res of
      Right expr -> Pbo.Unconditional (convExpr convType curMod expr)
      Left guards ->
        Pbo.Guarded
          (map (\(Tuple g e) -> Pbo.Guard (convExpr convType curMod g) (convExpr convType curMod e)) guards)

convBinder :: (Mu.CoreFnType -> Pbo.ExprType) -> Pbo.ModuleName -> Mu.Binder -> Pbo.Binder Pbo.Ann
convBinder convType curMod = go
  where
  go = case _ of
    Mu.NullBinder ann -> Pbo.BinderNull (convAnn convType curMod ann)
    Mu.VarBinder ann ident -> Pbo.BinderVar (convAnn convType curMod ann) (Pbo.Ident ident)
    Mu.NamedBinder ann ident inner ->
      Pbo.BinderNamed (convAnn convType curMod ann) (Pbo.Ident ident) (go inner)
    Mu.LiteralBinder ann lit ->
      Pbo.BinderLit (convAnn convType curMod ann) (convLit go lit)
    Mu.ConstructorBinder ann typeName ctorName args ->
      Pbo.BinderConstructor
        (convAnn convType curMod ann)
        (convQualified Pbo.ProperName typeName)
        (convQualified Pbo.Ident ctorName)
        (map go args)

convLit :: forall a b. (a -> b) -> Mu.Literal a -> Pbo.Literal b
convLit f = case _ of
  Mu.IntLiteral i -> Pbo.LitInt i
  Mu.NumberLiteral n -> Pbo.LitNumber n
  Mu.StringLiteral s -> Pbo.LitString s
  Mu.CharLiteral c -> Pbo.LitChar c
  Mu.BooleanLiteral b -> Pbo.LitBoolean b
  Mu.ArrayLiteral xs -> Pbo.LitArray (map f xs)
  Mu.ObjectLiteral kvs -> Pbo.LitRecord (map (\(Tuple k v) -> Pbo.Prop k (f v)) kvs)

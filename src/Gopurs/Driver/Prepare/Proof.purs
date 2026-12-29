module Gopurs.Driver.Prepare.Proof
  ( NamedHash, ModuleProof, ModuleProofExtra, Payload, IndexEntry, LiveDeclsEntry, State
  , emptyProofExtra, moduleProof, moduleProofWithReads, moduleProofFull, hashModuleBindings
  , permitsLiteralEdit, permitsStructuralEdit, permitsUnimportedStructuralEdit, placeholder, compactHeader
  ) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Gopurs.Cache.Wire as Wire
import Gopurs.Metadata.GlobalTypes (buildExportedGlobalTypes)
import Gopurs.Codegen.Monomorphization (moduleExportedBarriers)
import Gopurs.Metadata.SharedContainerUsage (collectSharedContainerPairs)
import Gopurs.Metadata.SharedRecordLayout (moduleRecordObservations)
import PureScript.Backend.Optimizer.CoreFn (Ann(..), Bind(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), ExprType, Guard(..), Import(..), Literal(..), Module(..), Prop(..), Qualified(..), emptySpan)
import PureScript.Backend.Optimizer.Monomorphize (getExprAnn)

type NamedHash = { name :: String, hash :: String }
type ModuleProofExtra =
  { rawSpecs :: Array String
  , missedSpecs :: Array String
  , liveExternalRefs :: Array String
  , postMonoExternalRefs :: Array String
  , postMonoRootExtRefs :: Array LiveDeclsEntry
  }

emptyProofExtra :: ModuleProofExtra
emptyProofExtra =
  { rawSpecs: []
  , missedSpecs: []
  , liveExternalRefs: []
  , postMonoExternalRefs: []
  , postMonoRootExtRefs: []
  }

type ModuleProof =
  { name :: String
  , shape :: String
  , bindings :: Array NamedHash
  , metaHash :: String
  , localMetaHash :: String
  , barrierHash :: String
  , rawSpecs :: Array String
  , missedSpecs :: Array String
  , liveExternalRefs :: Array String
  , postMonoExternalRefs :: Array String
  , postMonoRootExtRefs :: Array LiveDeclsEntry
  }
type Payload = { name :: String, hash :: String }
type IndexEntry = { name :: String, keys :: Array String }
type LiveDeclsEntry = { name :: String, idents :: Array String }
type State =
  { schema :: Int, context :: String, directives :: String, snapshot :: String
  , sources :: Array NamedHash, modules :: Array ModuleProof
  , index :: Array IndexEntry, payloads :: Array Payload, bodyReads :: Array String
  , projection :: Array String
  , projectionDeltas :: Array NamedHash
  , capsule :: Maybe (Array String)
  , liveDecls :: Maybe (Array LiveDeclsEntry)
  , entryRoots :: Maybe (Array LiveDeclsEntry)
  , postMonoLiveDecls :: Maybe (Array LiveDeclsEntry)
  , postMonoEntryRoots :: Maybe (Array LiveDeclsEntry)
  }

-- Source locations are diagnostic, never specialization inputs. Keep types,
-- metadata, binding structure, field labels, arities and static expressions.
-- Only expression scalar data values are erased: isStatic rejects all of them,
-- and neither collection nor monomorphization branches on their values.
locationless :: Ann -> Ann
locationless (Ann ann) = Ann (ann { span = emptySpan, sourceUsage = Nothing })

shapeExprLocationless :: Expr Ann -> Expr Ann
shapeExprLocationless = case _ of
  ExprLit ann lit -> ExprLit (locationless ann) case lit of
    LitInt _ -> LitInt 0
    LitNumber _ -> LitNumber 0.0
    LitString _ -> LitString ""
    LitChar _ -> LitChar 'x'
    LitBoolean _ -> LitBoolean false
    other -> map shapeExprLocationless other
  ExprApp ann fn arg -> ExprApp (locationless ann) (shapeExprLocationless fn) (shapeExprLocationless arg)
  ExprAbs ann ident body -> ExprAbs (locationless ann) ident (shapeExprLocationless body)
  ExprLet ann binds body -> ExprLet (locationless ann) (map shapeBindLocationless binds) (shapeExprLocationless body)
  ExprTypeApp ann body ty -> ExprTypeApp (locationless ann) (shapeExprLocationless body) ty
  ExprCase ann exprs alts -> ExprCase (locationless ann) (map shapeExprLocationless exprs) (map shapeAltLocationless alts)
  ExprAccessor ann expr prop -> ExprAccessor (locationless ann) (shapeExprLocationless expr) prop
  ExprUpdate ann expr props -> ExprUpdate (locationless ann) (shapeExprLocationless expr) (map (\(Prop p value) -> Prop p (shapeExprLocationless value)) props)
  ExprVar ann q -> ExprVar (locationless ann) q
  ExprConstructor ann t c fs -> ExprConstructor (locationless ann) t c fs
  where
  shapeAltLocationless (CaseAlternative binders guard) = CaseAlternative (map (map locationless) binders) case guard of
    Unconditional expr -> Unconditional (shapeExprLocationless expr)
    Guarded guards -> Guarded (map (\(Guard a b) -> Guard (shapeExprLocationless a) (shapeExprLocationless b)) guards)

shapeBindLocationless :: Bind Ann -> Bind Ann
shapeBindLocationless = case _ of
  NonRec (Binding ann ident expr) -> NonRec (Binding (locationless ann) ident (shapeExprLocationless expr))
  Rec bindings -> Rec (map (\(Binding ann ident expr) -> Binding (locationless ann) ident (shapeExprLocationless expr)) bindings)

moduleProof :: Module Ann -> Effect ModuleProof
moduleProof = moduleProofWith (const true) emptyProofExtra

-- Only bodies actually read during preparation can invalidate another prepared
-- module. The whole-module shape still checks every declaration and type.
moduleProofWithReads :: Set String -> Module Ann -> Effect ModuleProof
moduleProofWithReads reads = moduleProofWith (flip Set.member reads) emptyProofExtra

moduleProofFull :: Set String -> ModuleProofExtra -> Module Ann -> Effect ModuleProof
moduleProofFull watched extra =
  moduleProofWith (flip Set.member watched) extra

hashModuleBindings :: Set String -> Module Ann -> Effect (Array NamedHash)
hashModuleBindings keep (Module mod) =
  let
    modPrefix = unwrap mod.name <> "."
    selected = Array.filter (\(Binding _ ident _) -> Set.member (modPrefix <> unwrap ident) keep) (Array.concatMap flatten mod.decls)
  in traverse (\binding@(Binding _ ident _) -> do
    hash <- Wire.hashV2 (map locationless binding)
    pure { name: modPrefix <> unwrap ident, hash }) selected
  where
  flatten (NonRec binding) = [ binding ]
  flatten (Rec bindings) = bindings

moduleProofWith :: (String -> Boolean) -> ModuleProofExtra -> Module Ann -> Effect ModuleProof
moduleProofWith keep extra origMod@(Module mod) = do
  let modPrefix = unwrap mod.name <> "."
  let rawFlatDecls = Array.concatMap flatten mod.decls
  let canonical = Module (mod { span = emptySpan, imports = map (map locationless) mod.imports, decls = map shapeBindLocationless mod.decls })
  shape <- Wire.hashV2 canonical
  bindings <- traverse (\binding@(Binding _ ident _) -> do
    hash <- Wire.hashV2 (map locationless binding)
    pure { name: modPrefix <> unwrap ident, hash }) (Array.filter (\(Binding _ ident _) -> keep (modPrefix <> unwrap ident)) rawFlatDecls)
  let
    exported = Set.fromFoldable mod.exports
    exportedDeclTypes = Map.fromFoldable $ Array.mapMaybe (\(Binding (Ann ann) ident _) ->
      if Set.member ident exported then Just (Tuple ident ann.type) else Nothing) rawFlatDecls
    localMetaRecord =
      { path: mod.path
      , reExports: mod.reExports
      , dataDecls: mod.dataDecls
      , classDecls: mod.classDecls
      , foreign: mod.foreign
      , sharedPairs: Set.toUnfoldable (collectSharedContainerPairs [ origMod ]) :: Array (Array ExprType)
      , sharedRecords: moduleRecordObservations origMod
      }
  localMetaHash <- Wire.hashV2 localMetaRecord
  let
    metaRecord =
      { localMetaHash
      , imports: Array.filter (_ /= unwrap mod.name) (map (\(Import _ name) -> unwrap name) mod.imports)
      , exports: mod.exports
      , exportedDeclTypes
      , exportedGlobalTypes: buildExportedGlobalTypes [ origMod ]
      }
  metaHash <- Wire.hashV2 metaRecord
  barrierHash <- Wire.hashV2 (moduleExportedBarriers origMod)
  pure
    { name: unwrap mod.name, shape, bindings, metaHash, localMetaHash, barrierHash
    , rawSpecs: extra.rawSpecs
    , missedSpecs: extra.missedSpecs
    , liveExternalRefs: extra.liveExternalRefs
    , postMonoExternalRefs: extra.postMonoExternalRefs
    , postMonoRootExtRefs: extra.postMonoRootExtRefs
    }
  where
  flatten (NonRec binding) = [ binding ]
  flatten (Rec bindings) = bindings

-- The shape proof applies at every fixed-point round, so it cannot retain an
-- unsupported specialization cycle. A changed body unfolded as a dictionary
-- would change another module's emitted expression and must fall back.
permitsLiteralEdit :: Set String -> ModuleProof -> ModuleProof -> Boolean
permitsLiteralEdit bodyReads old current =
  old.name == current.name && old.shape == current.shape
    && Array.length old.bindings == Array.length current.bindings
    && Array.all unchangedOrUnread current.bindings
  where
  previous = Map.fromFoldable (map (\entry -> Tuple entry.name entry.hash) old.bindings)
  unchangedOrUnread entry = case Map.lookup entry.name previous of
    Nothing -> false
    Just oldHash -> oldHash == entry.hash || not (Set.member entry.name bodyReads)

-- Structural edits preserve all cross-module metadata, module ordering,
-- exported specialization barriers, and every watched binding (read during
-- preparation or already specialized in the index, including proved absences).
permitsStructuralEdit :: Set String -> ModuleProof -> ModuleProof -> Boolean
permitsStructuralEdit watched old current =
  old.name == current.name
    && old.metaHash == current.metaHash
    && old.barrierHash == current.barrierHash
    && oldWatched == currentWatched
  where
  watchedMap entries = Map.fromFoldable (Array.mapMaybe (\entry ->
    if Set.member entry.name watched then Just (Tuple entry.name entry.hash) else Nothing) entries)
  oldWatched = watchedMap old.bindings
  currentWatched = watchedMap current.bindings

-- When no other module imports, re-exports, or references this module (and no
-- FFI root outside main points into it), changes to its export list, exported
-- types, or exported specialization barriers cannot affect any other module.
-- All remaining global metadata (dataDecls, classDecls, foreign, imports,
-- reExports, shared containers/records) and watched bindings must still match.
permitsUnimportedStructuralEdit :: Set String -> ModuleProof -> ModuleProof -> Boolean
permitsUnimportedStructuralEdit watched old current =
  old.name == current.name
    && old.localMetaHash == current.localMetaHash
    && oldWatched == currentWatched
  where
  watchedMap entries = Map.fromFoldable (Array.mapMaybe (\entry ->
    if Set.member entry.name watched then Just (Tuple entry.name entry.hash) else Nothing) entries)
  oldWatched = watchedMap old.bindings
  currentWatched = watchedMap current.bindings

-- monomorphize exports all final declarations. Generated clones are exported
-- too, hence no private untyped global is lost when an inert source placeholder
-- carries all its source declarations as exports.
placeholder :: Boolean -> Module Ann -> Module Ann
placeholder specialized (Module mod) =
  if specialized then Module (mod { exports = Array.concatMap names mod.decls })
  else Module mod
  where
  names (NonRec (Binding _ ident _)) = [ ident ]
  names (Rec bindings) = map (\(Binding _ ident _) -> ident) bindings

-- Only cached modules use these headers. Every fresh conversion reloads its
-- exact typed source and monomorphizes it first. Preserve the builder's private
-- untyped-global set exactly; foreign signatures remain needed by cached FFI.
-- Filtering against the original exports first makes every retained binding
-- private. Parallel cached headers need no export list after that filtering.
-- Metadata and source interfaces are stored separately without type erasure.
compactHeader :: Module Ann -> Module Ann
compactHeader (Module mod) = Module (mod
  { span = emptySpan
  , imports = map (map (const blank)) mod.imports
  , exports = []
  , dataDecls = []
  , classDecls = []
  , comments = []
  , decls = Array.mapMaybe keep (Array.concatMap flatten mod.decls)
  })
  where
  blank = Ann { span: emptySpan, meta: Nothing, type: Nothing, sourceUsage: Nothing }
  flatten (NonRec binding) = [ binding ]
  flatten (Rec bindings) = bindings
  keep (Binding (Ann ann) ident expr) = case getExprAnn expr of
    Ann top | ann.type == Nothing && top.type == Nothing && not (Array.elem ident mod.exports) ->
      Just (NonRec (Binding blank ident (ExprVar blank (Qualified Nothing ident))))
    _ -> Nothing

module Gopurs.DecoderSchemas (specializeDecoderSchemas) where

import Prelude
import Gopurs.Cache.LookupTable as LookupTable

import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.DecoderSchemas.Admission (admitSchema)
import Gopurs.DecoderSchemas.Source (DictionaryContext, replace)
import Gopurs.DecoderSchemas.Workers as Workers
import Gopurs.Ast.GoAst (GoDecl)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))

type RewriteState =
  { next :: Int
  , names :: Set.Set String
  , sources :: Array (Tuple Ident NeutralExpr)
  , declarations :: Array GoDecl
  }

-- Admission proves the schema; Workers consumes that proof. This facade owns
-- the ABI gate, traversal, family-name reservation and final source publication.
specializeDecoderSchemas :: CodegenMetadata -> BackendModule -> { module :: BackendModule, declarations :: Array GoDecl }
specializeDecoderSchemas metadata mod
  | not (knownHelper metadata "Data.Argonaut.Decode.Internal.Record.schemaDecoderABI1") = { module: mod, declarations: [] }
  | otherwise =
      let
        context :: DictionaryContext
        context =
          { owner: mod.name
          , definitions: Map.fromFoldable (Array.concatMap (\g -> if g.recursive then [] else g.bindings) mod.bindings)
          }
        names = Set.fromFoldable (map (\(Tuple (Ident name) _) -> name) (Array.concatMap _.bindings mod.bindings))
        initial :: RewriteState
        initial = { next: 0, names, sources: [], declarations: [] }
        Tuple bindings result = unsafePerformEffect do
          stateRef <- Ref.new initial
          groups' <- traverse (rewriteGroup stateRef context) mod.bindings
          finalState <- Ref.read stateRef
          pure (Tuple groups' finalState)
        sources = if Array.null result.sources then [] else [ { recursive: false, bindings: result.sources } ]
      in { module: mod { bindings = bindings <> sources }, declarations: result.declarations }
  where
  prefix = String.replaceAll (Pattern ".") (Replacement "_") (unwrap mod.name)
  textEnabled = knownHelper metadata "Data.Argonaut.Decode.Parser.textDecoderABI1"
  streamEnabled = knownHelper metadata "Data.Argonaut.Decode.Parser.streamDecoderABI1"
  streamV2Enabled = knownHelper metadata "Data.Argonaut.Decode.Parser.streamDecoderABI2"

  rewriteGroup stateRef context group
    | group.recursive = pure group
    | otherwise = do
        bindings' <- traverse (\(Tuple ident expr) -> Tuple ident <$> rewrite stateRef context expr) group.bindings
        pure (group { bindings = bindings' })

  isLeafSyntax = case _ of
    Local _ _ -> true
    Var _ -> true
    Lit (LitInt _) -> true
    Lit (LitNumber _) -> true
    Lit (LitString _) -> true
    Lit (LitChar _) -> true
    Lit (LitBoolean _) -> true
    PrimUndefined -> true
    Fail _ -> true
    CtorDef _ _ _ _ -> true
    _ -> false

  -- Prefer the outermost admitted construction and save it untouched. A rejected
  -- site permits descent, but recursive groups and local LetRec remain barriers.
  rewrite :: Ref.Ref RewriteState -> DictionaryContext -> NeutralExpr -> Effect NeutralExpr
  rewrite stateRef context original@(NeutralExpr syn) = case admitSchema context original of
    Just schema -> goAlloc stateRef schema original
    Nothing -> case syn of
      LetRec _ _ _ -> pure original
      _ | isLeafSyntax syn -> pure original
      _ -> NeutralExpr <$> traverse (rewrite stateRef context) syn

  goAlloc stateRef schema original = do
    state <- Ref.read stateRef
    let
      name = "__json_schema_" <> show state.next
      source = name <> "_source"
      next = state { next = state.next + 1 }
    -- A pre-existing descendant reserves the whole family, including its text
    -- workers and constructor getters. Failed names still advance the counter.
    if Array.any (\existing -> existing == name || isJust (String.stripPrefix (Pattern (name <> "_")) existing)) (Set.toUnfoldable state.names) then do
      Ref.write next stateRef
      goAlloc stateRef schema original
    else do
      let generated = Workers.build { metadata, prefix, name, source, textEnabled, streamEnabled, streamV2Enabled } schema
      Ref.write next
        { names = Set.insert source (Set.insert name state.names)
        , sources = state.sources <> [ Tuple (Ident source) (NeutralExpr (Typed CoreFn.Any original)) ] <> generated.sources
        , declarations = state.declarations <> generated.declarations
        } stateRef
      pure (replace original (NeutralExpr (Var (Qualified (Just mod.name) (Ident name)))))

-- The source-name index also contains declarations without usable types.
-- Those entries preserve the same conservative behavior as an absent helper.
knownHelper :: CodegenMetadata -> String -> Boolean
knownHelper metadata name = case LookupTable.lookup name metadata.globalTypes of
  Nothing -> false
  Just CoreFn.Any -> false
  Just _ -> true

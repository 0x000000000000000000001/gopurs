-- | Sound pre-mono and post-mono declaration-demand preservation checks for
-- | single-module projected structural incremental builds.
module Gopurs.Driver.Prepare.Persistent.DemandCheck
  ( LiveCheckResult
  , PostMonoCheckResult
  , emptyPostMonoCheck
  , toIdentMap
  , encodeIdentMap
  , checkLiveDeclPreservation
  , checkPostMonoPreservation
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Lazy (defer, force)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Driver.Prepare.Projection (Projection)
import Gopurs.Driver.Prepare.Proof as Proof
import Gopurs.Driver.TreeShake as TreeShake
import PureScript.Backend.Optimizer.CoreFn (Ann, Module(..))

type LiveCheckResult =
  { mbLiveMap :: Maybe (Map String (Set String))
  , liveExtRefs :: Array String
  }

type PostMonoCheckResult =
  { mbPostLiveMap :: Maybe (Map String (Set String))
  , mbPostRootMap :: Maybe (Map String (Set String))
  , postExtRefs :: Array String
  , postRootExtRefs :: Array Proof.LiveDeclsEntry
  , filterChanged :: Module Ann -> Module Ann
  , filterReusable :: String -> Module Ann -> Module Ann
  }

emptyPostMonoCheck :: PostMonoCheckResult
emptyPostMonoCheck =
  { mbPostLiveMap: Nothing
  , mbPostRootMap: Nothing
  , postExtRefs: []
  , postRootExtRefs: []
  , filterChanged: identity
  , filterReusable: \_ mod -> mod
  }

toIdentMap :: Array Proof.LiveDeclsEntry -> Map String (Set String)
toIdentMap entries = Map.fromFoldable (map (\e -> Tuple e.name (Set.fromFoldable e.idents)) entries)

encodeIdentMap :: Map String (Set String) -> Array Proof.LiveDeclsEntry
encodeIdentMap entries = map (\(Tuple name idents) -> { name, idents: Set.toUnfoldable idents }) (Map.toUnfoldable entries :: Array _)

ownerOf :: String -> String
ownerOf name = String.joinWith "." (fromMaybe [] (Array.init (String.split (Pattern ".") name)))

identOf :: String -> String
identOf name = fromMaybe "" (Array.last (String.split (Pattern ".") name))

collectProjectionForeigns :: Projection -> Set String
collectProjectionForeigns projection =
  foldl
    (\acc (Module m) ->
      foldl (\a ident -> Set.insert (unwrap m.name <> "." <> unwrap ident) a) acc (Map.keys m.foreign))
    Set.empty
    projection.modules

-- | Verify that editing `changedName` preserves pre-mono reachability and
-- | external export demand for every other module in the program.
checkLiveDeclPreservation
  :: String
  -> Module Ann
  -> Proof.ModuleProof
  -> Proof.State
  -> Maybe (Map String (Set String))
  -> Projection
  -> Maybe LiveCheckResult
checkLiveDeclPreservation changedName source previousProof old mbOldEntryRoots projection =
  case old.liveDecls, mbOldEntryRoots of
    Nothing, _ -> Just { mbLiveMap: Nothing, liveExtRefs: [] }
    Just oldLiveEntries, Just rootMap ->
      let
        oldLiveMap = toIdentMap oldLiveEntries
        rootsM = fromMaybe Set.empty (Map.lookup changedName rootMap)
        entry = PurlogDemand.extractModuleFacts source
        localLiveM = PurlogDemand.solveLocalLiveDeclsFromEntry rootsM entry
        newExtRefsM = PurlogDemand.externalRefsFromEntry localLiveM entry
        oldExtSet = Set.fromFoldable previousProof.liveExternalRefs
        newExtSet = Set.fromFoldable newExtRefsM
        addedExt = Set.difference newExtSet oldExtSet
        removedExt = Set.difference oldExtSet newExtSet
        lazyForeigns = defer \_ -> collectProjectionForeigns projection
        addedValid =
          Set.isEmpty addedExt || Array.all (\ref ->
            let
              dstMod = ownerOf ref
              dstIdent = identOf ref
            in
              Set.member dstIdent (fromMaybe Set.empty (Map.lookup dstMod rootMap))
                || Set.member ref (force lazyForeigns))
            (Set.toUnfoldable addedExt :: Array String)
      in
        if Set.isEmpty removedExt && addedValid then
          Just { mbLiveMap: Just (Map.insert changedName localLiveM oldLiveMap), liveExtRefs: newExtRefsM }
        else Nothing
    _, _ -> Nothing

-- | Verify that a single-module Release structural edit (with no new
-- | specializations) preserves post-mono reachability and export demand for
-- | every other module. When monomorphization created back-edges into
-- | `changedName`, require per-root external-ref preservation so no back-edge
-- | cycle can detach from entry roots.
checkPostMonoPreservation
  :: String
  -> Module Ann
  -> Proof.ModuleProof
  -> Proof.State
  -> Maybe (Map String (Set String))
  -> Projection
  -> Maybe PostMonoCheckResult
checkPostMonoPreservation changedName rewrittenM previousProof old mbOldEntryRoots projection =
  case old.postMonoLiveDecls, old.postMonoEntryRoots of
    Nothing, Nothing -> Just emptyPostMonoCheck
    Just oldPostLiveEntries, Just oldPostRootEntries ->
      let
        oldPostLiveMap = toIdentMap oldPostLiveEntries
        oldPostRootMap = toIdentMap oldPostRootEntries
        postRootsM = fromMaybe Set.empty (Map.lookup changedName oldPostRootMap)
        preRootsM = fromMaybe Set.empty (mbOldEntryRoots >>= Map.lookup changedName)
        backRootsM = Set.difference postRootsM preRootsM
        entry = PurlogDemand.extractModuleFacts rewrittenM
        rootsPresent = Set.subset postRootsM (Set.union entry.declNames entry.reExportNames)
        newPostLiveM = PurlogDemand.solveLocalLiveDeclsFromEntry postRootsM entry
        newPostExtRefsM = PurlogDemand.externalRefsFromEntry newPostLiveM entry
        lazyForeigns = defer \_ -> collectProjectionForeigns projection
        addedValid addedSet =
          Set.isEmpty addedSet || Array.all (\ref ->
            let
              dstMod = ownerOf ref
              dstIdent = identOf ref
            in
              Set.member dstIdent (fromMaybe Set.empty (Map.lookup dstMod oldPostRootMap))
                || Set.member ref (force lazyForeigns))
            (Set.toUnfoldable addedSet :: Array String)
        preserved
          | not rootsPresent = Nothing
          | Set.isEmpty backRootsM =
              let
                oldExtSet = Set.fromFoldable previousProof.postMonoExternalRefs
                newExtSet = Set.fromFoldable newPostExtRefsM
              in
                if Set.isEmpty (Set.difference oldExtSet newExtSet)
                  && addedValid (Set.difference newExtSet oldExtSet)
                then Just []
                else Nothing
          | otherwise =
              let
                oldRootNames = Set.fromFoldable (map _.name previousProof.postMonoRootExtRefs)
                oldRootMap = toIdentMap previousProof.postMonoRootExtRefs
                newRootEntries = PurlogDemand.rootExternalRefsFromEntry postRootsM entry
                rootPreserved { name: r, idents: newRefs } =
                  let
                    oldSet = fromMaybe Set.empty (Map.lookup r oldRootMap)
                    newSet = Set.fromFoldable newRefs
                  in
                    Set.isEmpty (Set.difference oldSet newSet)
                      && addedValid (Set.difference newSet oldSet)
              in
                if oldRootNames == postRootsM && Array.all rootPreserved newRootEntries then
                  Just newRootEntries
                else Nothing
      in
        map (\postRootExtRefs ->
          { mbPostLiveMap: Just (Map.insert changedName newPostLiveM oldPostLiveMap)
          , mbPostRootMap: Just oldPostRootMap
          , postExtRefs: newPostExtRefsM
          , postRootExtRefs
          , filterChanged: TreeShake.filterModuleDeclsWithExports newPostLiveM postRootsM
          , filterReusable: \name mod ->
              let
                live = fromMaybe Set.empty (Map.lookup name oldPostLiveMap)
                ext = fromMaybe Set.empty (Map.lookup name oldPostRootMap)
              in TreeShake.filterModuleDeclsWithExports live ext mod
          }) preserved
    _, _ -> Nothing

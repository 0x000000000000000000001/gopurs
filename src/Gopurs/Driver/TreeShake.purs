-- | Thin driver facade over `Gopurs.Analysis.PurlogDemand` (`Purlog.Demand`).
-- | Performs whole-program declaration tree-shaking and cross-module export
-- | narrowing for explicit `--main` builds while preserving dataDecls,
-- | classDecls, foreign declarations, reserved runtime roots, and FFI roots.
module Gopurs.Driver.TreeShake
  ( TreeShakeResult
  , pruneModules
  , pruneModulesParallel
  , filterModuleDeclsWithExports
  , prunedSourceHashesWithExports
  , localLiveDecls
  , moduleExternalRefs
  ) where

import Prelude

import Data.Array as Array
import Data.FunctorWithIndex (mapWithIndex)
import Data.List (List)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Effect.Aff (Aff)
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Cache.Wire as Wire
import PureScript.Backend.Optimizer.CoreFn (Ann, Module)

type TreeShakeResult =
  { modules :: List (Module Ann)
  , liveByModule :: Map String (Set String)
  , entryRoots :: Map String (Set String)
  , totalDecls :: Int
  , keptDecls :: Int
  , totalExports :: Int
  , keptExports :: Int
  }

toResult :: PurlogDemand.DemandPruneSummary -> TreeShakeResult
toResult res =
  { modules: res.modules
  , liveByModule: res.liveByModule
  , entryRoots: res.entryRoots
  , totalDecls: res.totalDecls
  , keptDecls: res.keptDecls
  , totalExports: res.totalExports
  , keptExports: res.keptExports
  }

pruneModules :: String -> Array String -> List (Module Ann) -> TreeShakeResult
pruneModules mainModule ffiTexts modules =
  let
    modArray = Array.fromFoldable modules
    entries = map PurlogDemand.extractModuleFacts modArray
  in
    toResult (PurlogDemand.solveGopursDemand mainModule ffiTexts modules modArray entries)

-- | Parallel version that extracts per-module declaration facts across the
-- | preparation worker pool before running `Purlog.Demand.solveDemand`.
pruneModulesParallel
  :: (forall a. Array (Unit -> a) -> Aff (Array a))
  -> String
  -> Array String
  -> List (Module Ann)
  -> Aff TreeShakeResult
pruneModulesParallel runJobs mainModule ffiTexts modules = do
  let modArray = Array.fromFoldable modules
  entries <- runJobs (map (\mod _ -> PurlogDemand.extractModuleFacts mod) modArray)
  pure (toResult (PurlogDemand.solveGopursDemand mainModule ffiTexts modules modArray entries))

filterModuleDeclsWithExports :: Set String -> Set String -> Module Ann -> Module Ann
filterModuleDeclsWithExports = PurlogDemand.filterModuleDeclsWithExports

-- | Mix both live declarations and externally demanded exports into each
-- | module's dev sourceHash so ModuleCache stays sound across root edits.
prunedSourceHashesWithExports
  :: Map String (Set String)
  -> Map String (Set String)
  -> Map String String
  -> Map String String
prunedSourceHashesWithExports liveByModule entryRoots rawHashes =
  mapWithIndex
    (\name rawHash ->
      let
        kept = fromMaybe Set.empty (Map.lookup name liveByModule)
        ext = fromMaybe Set.empty (Map.lookup name entryRoots)
        liveNames = Set.toUnfoldable kept :: Array String
        extNames = Set.toUnfoldable ext :: Array String
      in
        Wire.hash (rawHash <> "\x00dce-purlog-v1\x00" <> String.joinWith "," liveNames <> "\x00" <> String.joinWith "," extNames))
    rawHashes

-- | Compute the exact set of locally live declarations inside a single module
-- | given its cross-module entry roots from a prior full pruneModules pass.
localLiveDecls :: Set String -> Module Ann -> Set String
localLiveDecls = PurlogDemand.solveLocalLiveDecls

-- | Collect sorted external "Mod.ident" references reachable from the live
-- | declarations of a single module.
moduleExternalRefs :: Set String -> Module Ann -> Array String
moduleExternalRefs = PurlogDemand.moduleExternalRefs

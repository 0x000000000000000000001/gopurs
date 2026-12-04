module Gopurs.Frontend.MemoryTast
  ( MemoryTast
  ) where

import Data.Map (Map)
import Data.Maybe (Maybe)
import Data.Unit (Unit)
import Effect.Aff (Aff)
import PureScript.Backend.Optimizer.CoreFn (Ann, Module)

-- | Direct in-memory TAST provider produced by the integrated `mu` frontend.
-- | Eliminates `corefn.json` and `tast-ast.pack` I/O on the hot path while keeping
-- | strictly lazy on-demand materialization from `.purs` + `.mu-cache/externs.pack`.
type MemoryTast =
  { modules :: Map String (Module Ann)
  , hashes :: Map String String
  , sourceUsageCleared :: Boolean
  , loadOne :: String -> Aff (Maybe (Module Ann))
  , loadMany :: Array String -> Aff (Map String (Module Ann))
  , loadAll :: Aff (Map String (Module Ann))
  , loadPrevious :: String -> String -> Aff (Maybe (Module Ann))
  , awaitGoDeps :: Aff Unit
  , awaitBackground :: Aff Unit
  , cancelBackground :: Aff Unit
  }

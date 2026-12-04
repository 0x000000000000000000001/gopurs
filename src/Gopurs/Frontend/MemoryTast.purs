module Gopurs.Frontend.MemoryTast
  ( MemoryTast
  ) where

import Prelude

import Data.Map (Map)
import Data.Maybe (Maybe)
import Effect.Aff (Aff)
import PureScript.Backend.Optimizer.CoreFn (Ann, Module)

-- | Direct in-memory TAST provider produced by the integrated `mu` frontend.
-- | Eliminates `corefn.json` serialization/parsing on the hot path while keeping
-- | strictly lazy per-module loading via the binary GW2 AST pack for cached modules.
type MemoryTast =
  { modules :: Map String (Module Ann)
  , hashes :: Map String String
  , loadOne :: String -> Aff (Maybe (Module Ann))
  , loadAll :: Aff (Map String (Module Ann))
  , publishAstPack :: Aff Unit
  }

-- | Versioned storage protocol; see docs/internals/build-cache.md. The driver supplies
-- | complete input recipes and private staging outputs through Driver.Cache.
module Gopurs.Cache.BuildCache
  ( exchange
  , sessionExchange
  , sessionExchangeOnMiss
  , writeStagedFile
  , hasDirectFrozenInputs
  , readFrozenInput
  , hasSharedInput
  , readSharedInput
  , readSnapshotStamp
  , readProofEnvelopeHash
  , pruneReachableModules
  ) where

import Data.Unit (Unit)
import Effect (Effect)

-- | A JSON request always returns a JSON response, including protocol errors.
-- | Host/process I/O failures are Effect exceptions. Domain values cross this
-- | boundary through explicit codecs, never the host's ADT representation.
foreign import exchange :: String -> Effect String

foreign import sessionExchange :: String -> Effect String

-- | Optional native preload notification, scoped to this request. JS and Rust
-- | use the ordinary sequential exchange and do not invoke the callback.
foreign import sessionExchangeOnMiss :: String -> (String -> Effect Unit) -> Effect String

-- | Optional native in-memory staging for private build-stage artifacts.
-- | Returns false on JS/Rust hosts (or when GOPURS_KEEP_STAGE=1) so callers
-- | fall back transparently to disk files.
foreign import writeStagedFile :: String -> String -> String -> Effect Boolean

-- | Optional native direct frozen-input reader avoiding stage/input/ unpacking.
foreign import hasDirectFrozenInputs :: String -> Effect Boolean

foreign import readFrozenInput :: String -> String -> Effect String

-- | Optional content-addressed shared frozen-input lookup for deferred source proofs.
foreign import hasSharedInput :: String -> String -> Effect Boolean

foreign import readSharedInput :: String -> String -> Effect String

-- | Optional fast native extractors for snapshot stamp and proof envelope hash.
-- | Return "" on JS/unsupported hosts or on invalid/missing files so callers fall back.
foreign import readSnapshotStamp :: String -> Effect String

foreign import readProofEnvelopeHash :: String -> Effect String

-- | Compute the reachable module subgraph from `rootModule` (including Go FFI cross-module refs),
-- | returned as a newline-separated string of module names.
foreign import pruneReachableModules :: String -> String -> Array String -> Array String -> Array String -> Effect String

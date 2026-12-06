module Main where

-- @dependencies: assert console effect integers prelude refs

import Prelude

import Data.Int.Bits (zshr)
import Effect (Effect)
import Effect.Console (log)
import Effect.Ref as Ref
import Test.Assert (assertEqual)

main :: Effect Unit
main = do
  -- Upstream PureScript 0.15.17 PR #4597 signed 32-bit zshr assertions.
  assertEqual { actual: zshr (-8) 0, expected: -8 }
  assertEqual { actual: zshr (-8) 32, expected: -8 }
  assertEqual { actual: zshr (-8) (-32), expected: -8 }
  assertEqual { actual: zshr (-1) 1, expected: 2147483647 }
  assertEqual { actual: zshr bottom 1, expected: 1073741824 }
  assertEqual { actual: zshr (-8) 33, expected: 2147483644 }
  assertEqual { actual: zshr (-8) (-1), expected: 1 }
  assertEqual { actual: zshr 8 1, expected: 4 }
  -- Constant folding and runtime evaluation must both agree on signed Int.
  assertEqual { actual: zshr (-8) 0 == -8, expected: true }
  negRef <- Ref.new (-8)
  zeroRef <- Ref.new 0
  thirtyTwoRef <- Ref.new 32
  negThirtyTwoRef <- Ref.new (-32)
  neg <- Ref.read negRef
  zero <- Ref.read zeroRef
  thirtyTwo <- Ref.read thirtyTwoRef
  negThirtyTwo <- Ref.read negThirtyTwoRef
  assertEqual { actual: zshr neg 0 == -8, expected: true }
  assertEqual { actual: zshr neg zero == -8, expected: true }
  assertEqual { actual: zshr neg thirtyTwo == -8, expected: true }
  assertEqual { actual: zshr neg negThirtyTwo == -8, expected: true }
  log "Done"


module Main where

-- @dependencies: assert console effect maybe prelude
-- @snapshot-ffi

import Prelude

import Data.Maybe (Maybe(..))
import Effect (Effect)
import Effect.Console (log)
import Test.Assert (assertEqual)

foreign import resetTrace :: Effect Unit
foreign import readTrace :: Effect String
foreign import identityMono :: String -> Effect String
foreign import identityGeneric :: forall a. a -> Effect a
foreign import identityGenericConcrete :: String -> Effect String
foreign import pickSecondGeneric :: forall a b. a -> b -> Effect b
foreign import manualFactoryGeneric :: forall a. a -> Effect a

runSaved :: forall a. Effect a -> Effect a
runSaved action = do
  _ <- action
  action

main :: Effect Unit
main = do
  resetTrace

  -- Immediate bind: monomorphic and generic return types behave identically.
  sMono <- identityMono "Go"
  sGen <- identityGeneric "Go"
  sConc <- identityGenericConcrete "Conc"
  assertEqual { expected: "Go", actual: sMono }
  assertEqual { expected: "Go", actual: sGen }
  assertEqual { expected: "Conc", actual: sConc }

  -- Polymorphic across Int, Record, Array, and Maybe.
  n <- identityGeneric 42
  r <- identityGeneric { tag: "ok", count: 7 }
  arr <- identityGeneric [ 1, 2, 3 ]
  mb <- identityGeneric (Just "present")
  picked <- pickSecondGeneric 99 true
  assertEqual { expected: 42, actual: n }
  assertEqual { expected: "ok", actual: r.tag }
  assertEqual { expected: 7, actual: r.count }
  assertEqual { expected: [ 1, 2, 3 ], actual: arr }
  assertEqual { expected: Just "present", actual: mb }
  assertEqual { expected: true, actual: picked }
  t1 <- readTrace
  assertEqual { expected: "MGCGGGGP", actual: t1 }

  -- Saved Effect actions must stay lazy until executed and repeat on each run.
  resetTrace
  let savedGen = identityGeneric "lazy"
  let savedFac = manualFactoryGeneric 77
  tBefore <- readTrace
  assertEqual { expected: "F", actual: tBefore }
  vGen <- runSaved savedGen
  vFac <- runSaved savedFac
  assertEqual { expected: "lazy", actual: vGen }
  assertEqual { expected: 77, actual: vFac }
  tAfter <- readTrace
  assertEqual { expected: "FGGEE", actual: tAfter }

  log "Done"

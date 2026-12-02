module Main where

import Prelude

import Effect (Effect)
import Effect.Console (log)

plus :: Int -> Int -> Int
plus a b = a + b

main :: Effect Unit
main = do
  log "Hello from gopurs"
  log ("2 + 2 = " <> show (plus 2 2))

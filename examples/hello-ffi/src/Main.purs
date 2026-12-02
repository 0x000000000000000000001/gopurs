module Main where

import Prelude

import Effect (Effect)

foreign import greet :: String -> String
foreign import addInts :: Int -> Int -> Int
foreign import printLine :: String -> Effect Unit

main :: Effect Unit
main = do
  printLine (greet "gopurs")
  printLine ("2 + 2 = " <> show (addInts 2 2))

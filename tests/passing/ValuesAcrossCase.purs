-- @inline export word never
-- @inline export chooseWithFallback never
-- @inline export expect never
-- @inline export errors never
-- @inline export statusText always
-- @inline export validateJob never
-- @inline export validateJobNamed never
-- @inline export collectJobErrors never
-- @inline export expectNum never
-- @inline export treeLabel always
-- @inline export chooseAcrossBoxedSwitch never
-- @inline export validateNestedAndBraces never
-- @inline export siblingCaseArms never
module Main where

-- @dependencies: assert effect either prelude

import Prelude
import Data.Either (Either(..))
import Effect (Effect)
import Test.Assert (assert)

data Token = A | B | C | Word Int String

word :: String -> Token
word s = Word 0 s

chooseWithFallback :: Token -> String -> Token
chooseWithFallback token s =
  let fallback = word s
  in case token of
    A -> A
    B -> B
    C -> C
    _ -> fallback

-- The checks below model a sequence of assertions: a job should have some
-- expected name and status.
data Status = Queued | Running | Finished | Failed String

-- Three named alternatives provide the switch-shaped control flow.
-- Inlining this helper puts that control flow inside each checking function.
statusText :: Status -> String
statusText = case _ of
  Queued -> "queued"
  Running -> "running"
  Finished -> "finished"
  Failed reason -> reason

-- Keeping these helpers as calls preserves their returned values for
-- optimization to examine across intervening status calculations.
expect :: String -> String -> Either String Unit
expect expected found =
  if expected == found then Right unit
  else Left ("Expected " <> expected <> ", found " <> found)

errors :: String -> String -> Array String
errors expected found =
  if expected == found then []
  else ["Expected " <> expected <> ", found " <> found]

-- Composed checks: the result of the name check remains needed while
-- statusText is evaluated for the status check.
validateJob :: String -> Status -> Either String Unit
validateJob name status =
  expect "report" name
    *> expect "finished" (statusText status)

-- This equivalent version is a regression case for optimizations that inline
-- or move let bindings: the name check's result should remain available to
-- *> after evaluating the case in statusText.
validateJobNamed :: String -> Status -> Either String Unit
validateJobNamed name status =
  let
    nameCheck = expect "report" name
    statusCheck = expect "finished" (statusText status)
  in nameCheck *> statusCheck

-- This version accumulates both errors. Optimizations that fuse the checks
-- with concatenation or eliminate intermediate arrays should still include
-- the name error after evaluating the case in statusText.
collectJobErrors :: String -> Status -> Array String
collectJobErrors name status =
  errors "report" name
    <> errors "finished" (statusText status)

-- Recursive ADT (boxed constructor switch: `if x.Type == 9 { switch x.IntVal { ... } }`)
data Expr
  = Lit Int
  | Str String
  | Neg Expr
  | Add Expr Expr
  | Pair Expr Expr

treeLabel :: Expr -> String
treeLabel = case _ of
  Lit _ -> "lit"
  Str s -> s
  Neg _ -> "neg"
  Add _ _ -> "add"
  Pair _ _ -> "pair"

expectNum :: Number -> String -> Either String Number
expectNum n tag =
  if tag == "ok" then Right n
  else Left ("bad:" <> tag)

-- Multi-return value computed before a boxed switch (`} }`) and consumed both
-- in branches and after the switch.
chooseAcrossBoxedSwitch :: Expr -> String -> Token
chooseAcrossBoxedSwitch expr s =
  let fallback = word s
  in case expr of
    Lit 0 -> A
    Str "b" -> B
    Neg _ -> C
    Add _ _ -> fallback
    _ -> fallback

-- Nested switches, brace-containing string literals (`"{"`, `"}"`, `"} }"`),
-- and a Number-carrying Either across both switches.
validateNestedAndBraces :: String -> Status -> Expr -> Either String Number
validateNestedAndBraces name status expr =
  let
    first = expectNum 12.5 name
    braceTag = case status of
      Queued -> "{"
      Running -> "}"
      Finished -> "} }"
      Failed _ -> treeLabel expr
  in
    case first of
      Left err -> Left (err <> "|" <> braceTag)
      Right n ->
        if braceTag == "} }" then Right (n + 0.5)
        else Left ("tag:" <> braceTag)

-- Multi-return bindings declared inside sibling switch arms with the same name.
siblingCaseArms :: Status -> String -> String -> Token
siblingCaseArms status a b = case status of
  Queued ->
    let picked = word a
    in picked
  Running ->
    let picked = word b
    in picked
  Finished ->
    let picked = word (a <> ":" <> b)
    in picked
  Failed reason ->
    word reason

main :: Effect Unit
main = do
  assert case chooseWithFallback (Word 1 "old") "new" of
    Word 0 "new" -> true
    _ -> false

  assert (validateJob "report" Finished == Right unit)
  assert (validateJob "wrong-name" Finished == Left "Expected report, found wrong-name")
  assert (validateJob "report" Running == Left "Expected finished, found running")

  assert (validateJobNamed "report" Finished == Right unit)
  assert (validateJobNamed "wrong-name" Finished == Left "Expected report, found wrong-name")
  assert (validateJobNamed "report" Running == Left "Expected finished, found running")

  assert (collectJobErrors "report" Finished == [])
  assert (collectJobErrors "wrong-name" Finished == ["Expected report, found wrong-name"])
  assert (collectJobErrors "wrong-name" Running ==
    [ "Expected report, found wrong-name"
    , "Expected finished, found running"
    ])

  assert case chooseAcrossBoxedSwitch (Add (Lit 1) (Lit 2)) "boxed" of
    Word 0 "boxed" -> true
    _ -> false
  assert case chooseAcrossBoxedSwitch (Pair (Lit 1) (Lit 2)) "pair-fallback" of
    Word 0 "pair-fallback" -> true
    _ -> false

  assert (validateNestedAndBraces "ok" Finished (Lit 1) == Right 13.0)
  assert (validateNestedAndBraces "ok" Running (Lit 1) == Left "tag:}")
  assert (validateNestedAndBraces "nope" Queued (Lit 1) == Left "bad:nope|{")
  assert (validateNestedAndBraces "nope" (Failed "f") (Str "}") == Left "bad:nope|}")

  assert case siblingCaseArms Queued "q" "r" of
    Word 0 "q" -> true
    _ -> false
  assert case siblingCaseArms Running "q" "r" of
    Word 0 "r" -> true
    _ -> false
  assert case siblingCaseArms Finished "q" "r" of
    Word 0 "q:r" -> true
    _ -> false
  assert case siblingCaseArms (Failed "boom") "q" "r" of
    Word 0 "boom" -> true
    _ -> false

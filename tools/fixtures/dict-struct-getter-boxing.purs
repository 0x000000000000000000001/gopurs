-- @inline Main.inspectField never
module Main where

-- @dependencies: prelude effect console maybe arrays

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Effect (Effect)
import Effect.Console (log)

data Presence a
  = Required
  | Optional (Unit -> a) String

data Severity
  = Low
  | Medium
  | High

data Shape
  = EmptyShape
  | SingleShape Int
  | PairShape String Number

newtype WrappedText = WrappedText String

type FieldMeta =
  { description :: String
  , multiline :: Boolean
  , choices :: Maybe (Array String)
  }

class FieldSpec :: Type -> Type -> Constraint
class FieldSpec f a | f -> a where
  label :: String
  count :: Int
  scale :: Number
  flag :: Boolean
  presence :: Presence a
  meta :: FieldMeta
  tags :: Array String
  nums :: Array Int
  weights :: Array Number
  severity :: Severity
  shape :: Shape
  wrapped :: WrappedText
  render :: a -> String

data Alpha = Alpha

instance FieldSpec Alpha String where
  label = "alpha"
  count = 7
  scale = 1.5
  flag = true
  presence = Required
  meta = { description: "Alpha field", multiline: false, choices: Nothing }
  tags = [ "a", "b" ]
  nums = [ 1, 2, 3 ]
  weights = [ 0.5, -0.25 ]
  severity = High
  shape = PairShape "ok" 2.5
  wrapped = WrappedText "wrap-alpha"
  render s = "str:" <> s

data Beta = Beta

instance FieldSpec Beta Int where
  label = "beta"
  count = -3
  scale = 0.0
  flag = false
  presence = Optional (\_ -> 42) "default-42"
  meta = { description: "Beta field", multiline: true, choices: Just [ "x", "y", "z" ] }
  tags = []
  nums = [ 10, 20 ]
  weights = [ 3.75 ]
  severity = Low
  shape = SingleShape 99
  wrapped = WrappedText "wrap-beta"
  render n = "int:" <> show n

data Gamma = Gamma

instance FieldSpec Gamma (Maybe String) where
  label = "gamma"
  count = 0
  scale = -0.5
  flag = true
  presence = Optional (\_ -> Just "fallback") "none"
  meta = { description: "Gamma field", multiline: false, choices: Just [] }
  tags = [ "g" ]
  nums = []
  weights = []
  severity = Medium
  shape = EmptyShape
  wrapped = WrappedText "wrap-gamma"
  render = case _ of
    Nothing -> "nothing"
    Just s -> "just:" <> s

inspectField :: forall @f a. FieldSpec f a => String
inspectField =
  let
    presStr = case presence @f of
      Required -> "Required"
      Optional mk desc -> "Optional(" <> render @f (mk unit) <> "," <> desc <> ")"
    m = meta @f
    choicesStr = case m.choices of
      Nothing -> "Nothing"
      Just xs -> "Just[" <> Array.intercalate "," xs <> "]"
    sevStr = case severity @f of
      Low -> "Low"
      Medium -> "Medium"
      High -> "High"
    shapeStr = case shape @f of
      EmptyShape -> "Empty"
      SingleShape n -> "Single(" <> show n <> ")"
      PairShape s x -> "Pair(" <> s <> "," <> show x <> ")"
    WrappedText w = wrapped @f
  in
    label @f
      <> "|count=" <> show (count @f)
      <> "|scale=" <> show (scale @f)
      <> "|flag=" <> show (flag @f)
      <> "|pres=" <> presStr
      <> "|meta=" <> m.description <> "/" <> show m.multiline <> "/" <> choicesStr
      <> "|tags=" <> Array.intercalate "," (tags @f)
      <> "|nums=" <> Array.intercalate "," (map show (nums @f))
      <> "|weights=" <> Array.intercalate "," (map show (weights @f))
      <> "|sev=" <> sevStr
      <> "|shape=" <> shapeStr
      <> "|wrap=" <> w

main :: Effect Unit
main = do
  log (inspectField @Alpha)
  log (inspectField @Beta)
  log (inspectField @Gamma)

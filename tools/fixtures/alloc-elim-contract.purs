-- @inline Main.applyBoxedRec never
-- @inline Main.applyVal never
-- @inline Main.branchRecordToBoxed never
-- @inline Main.exerciseDominatedCse never
-- @inline Main.passToCallback never
-- @inline Main.mkTagMatcher never
-- @inline Main.mkBoolChecker never
-- @inline Main.mkNumScaler never
-- @inline Main.runPairState never
-- @inline Main.parseWordST never
module Main where

-- @dependencies: prelude effect console refs arrays st strings numbers functions maybe either tuples newtype

import Prelude
import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Array.ST as STArray
import Data.Either (Either(..))
import Data.Function.Uncurried (Fn3, mkFn3, runFn3)
import Data.Maybe (Maybe(..))
import Data.Newtype (class Newtype, unwrap)
import Data.Number as Number
import Data.String as String
import Data.String.Regex as Regex
import Data.String.Regex.Flags (noFlags)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Console (log)
import Effect.Ref as Ref

newtype Tag = Tag String

derive instance newtypeTag :: Newtype Tag _
derive newtype instance eqTag :: Eq Tag
derive newtype instance showTag :: Show Tag

data Payload
  = PInt Int
  | PNum Number
  | PStr String
  | PBool Boolean
  | PTag Tag
  | PRec { a :: Int, b :: String, flag :: Boolean }

type StateRec =
  { pos :: Int
  , label :: String
  , consumed :: Boolean
  }

-- 1. Branch/Update composite passed to TypeValue slots (UncurriedApp / polymorphic Value)
applyBoxedRec :: forall a. (a -> String) -> a -> String
applyBoxedRec f x = f x

branchRecordToBoxed :: Boolean -> StateRec -> String
branchRecordToBoxed flipFlag st =
  applyBoxedRec
    (\r -> r.label <> ":" <> show r.pos <> ":" <> show r.consumed)
    (if flipFlag then st { consumed = not st.consumed, pos = st.pos + 1 } else st)

-- 2. Boxed-only local lambda (zero direct saturated calls, only passed as Value)
passToCallback :: forall a b. (a -> b) -> Array a -> Array b
passToCallback f xs = map f xs

boxedOnlyLocalClosures :: Int -> String -> Array String
boxedOnlyLocalClosures offset prefix =
  let
    fmtInt n = prefix <> show (n + offset)
    fmtRec r = r.label <> "#" <> show (r.pos + offset)
  in
    passToCallback fmtInt [ 1, 2, 3 ]
      <> passToCallback fmtRec
          [ { pos: 10, label: "x", consumed: true }
          , { pos: 20, label: "y", consumed: false }
          ]

-- 3. ClosedCallHoist: pure closed closure-building calls with distinct scalars
-- (including Boolean, Int, Number -0.0 / +0.0 / NaN / +/-Inf, String, Tag)
-- plus Effect non-hoisting soundness guard.
mkTagMatcher :: Tag -> String -> Boolean
mkTagMatcher (Tag expected) actual = expected == actual

mkBoolChecker :: Boolean -> Boolean -> Boolean
mkBoolChecker target input = target == input

mkNumScaler :: Number -> Number -> String
mkNumScaler factor x =
  let
    res = factor * x
  in
    if Number.isNaN res then "NaN"
    else if res == 0.0 then
      if (1.0 / res) < 0.0 then "-0.0" else "+0.0"
    else if res == Number.infinity then "+Inf"
    else if res == (-Number.infinity) then "-Inf"
    else show res

applyVal :: forall a b. (a -> b) -> a -> b
applyVal f x = f x

exerciseClosedCalls :: Boolean -> String -> Number -> String
exerciseClosedCalls flag s n =
  let
    mTrue = applyVal (mkBoolChecker true) flag
    mFalse = applyVal (mkBoolChecker false) flag
    tA = applyVal (mkTagMatcher (Tag "alpha")) s
    tB = applyVal (mkTagMatcher (Tag "beta")) s
    sPosZero = applyVal (mkNumScaler 0.0) n
    sNegZero = applyVal (mkNumScaler (-0.0)) n
    sNaN = applyVal (mkNumScaler Number.nan) n
    sPosInf = applyVal (mkNumScaler Number.infinity) n
    sNegInf = applyVal (mkNumScaler (-Number.infinity)) n
    sHalf = applyVal (mkNumScaler 0.5) n
  in
    show mTrue <> "," <> show mFalse <> "," <> show tA <> "," <> show tB <> "|"
      <> sPosZero <> "," <> sNegZero <> "," <> sNaN <> "," <> sPosInf <> "," <> sNegInf <> "," <> sHalf

-- Effect builder that MUST NOT be executed eagerly when hoisted or unreached.
mkEffectCounter :: Ref.Ref Int -> Int -> Effect Int
mkEffectCounter ref delta = do
  Ref.modify (_ + delta) ref

exerciseEffectSoundness :: Boolean -> Ref.Ref Int -> Effect String
exerciseEffectSoundness runBranch ref = do
  -- Partial application returns an Effect Int thunk; MUST run fresh each time
  -- and MUST NEVER run when branch is not taken.
  let
    stepA = mkEffectCounter ref 10
    stepB = mkEffectCounter ref 100
  v1 <- if runBranch then stepA else pure (-1)
  v2 <- if runBranch then stepA else pure (-2)
  v3 <- if not runBranch then stepB else pure (-3)
  finalCount <- Ref.read ref
  pure (show v1 <> "," <> show v2 <> "," <> show v3 <> "," <> show finalCount)

-- 4. Regex.match inside an ST loop (EffectBind wrapping Just/Nothing branch)
-- and inside a pure Let wrapper.
parseWordST :: String -> Array String
parseWordST input = case Regex.regex "^[a-z]+|^[0-9]+" noFlags of
  Left _ -> []
  Right rx -> ST.run do
    out <- STArray.new
    curRef <- STRef.new input
    goRef <- STRef.new true
    ST.while (STRef.read goRef) do
      s <- STRef.read curRef
      if String.null s then
        void (STRef.write false goRef)
      else do
        found <- case Regex.match rx s of
          Just groups -> case NEA.head groups of
            Just tok -> pure (Just tok)
            Nothing -> pure Nothing
          Nothing -> pure Nothing
        case found of
          Just tok -> do
            void (STArray.push tok out)
            void (STRef.write (String.drop (String.length tok) s) curRef)
          Nothing -> do
            void (STRef.write (String.drop 1 s) curRef)
    STArray.unsafeFreeze out

parseWordLet :: String -> String
parseWordLet s = case Regex.regex "^[a-z]+" noFlags of
  Left _ -> "err"
  Right rx ->
    let
      res = case Regex.match rx s of
        Just groups -> case NEA.head groups of
          Just tok -> "ok:" <> tok
          Nothing -> "empty"
        Nothing -> "none"
    in
      "[" <> res <> "]"

-- 5. DominatedBranchCse: repeated pure small Branch/Update across UncurriedApp args
-- plus shadowing safety.
runPairState :: Fn3 StateRec (StateRec -> String) (StateRec -> String) String
runPairState = mkFn3 \s f g -> f s <> "/" <> g s

exerciseDominatedCse :: StateRec -> String
exerciseDominatedCse st =
  runFn3 runPairState
    (if st.consumed then st { consumed = false } else st)
    (\a ->
      let
        next = if st.consumed then st { consumed = false } else st
      in
        a.label <> ":" <> show next.consumed)
    (\st ->
      -- Shadows outer `st`: MUST NOT be replaced with outer CSE binding!
      let
        shadowed = if st.consumed then st { consumed = false } else st
      in
        "sh:" <> show shadowed.consumed)

-- 6. Header-free TypeArray slice representation across empty, 1..5, nested,
-- mixed ADT/Record/Number/String/Boolean/Tag payloads, and STArray thaw/freeze isolation.
showPayload :: Payload -> String
showPayload = case _ of
  PInt i -> "I:" <> show i
  PNum n ->
    if Number.isNaN n then "N:NaN"
    else if n == 0.0 then if (1.0 / n) < 0.0 then "N:-0.0" else "N:+0.0"
    else if n == Number.infinity then "N:+Inf"
    else if n == (-Number.infinity) then "N:-Inf"
    else "N:" <> show n
  PStr s -> "S:" <> s
  PBool b -> "B:" <> show b
  PTag (Tag t) -> "T:" <> t
  PRec r -> "R:" <> show r.a <> ":" <> r.b <> ":" <> show r.flag

exerciseArrays :: String
exerciseArrays =
  let
    a0 :: Array Payload
    a0 = []
    a1 = [ PInt 7 ]
    a2 = [ PNum (-0.0), PNum Number.nan ]
    a3 = [ PStr "λ", PBool true, PTag (Tag "ok") ]
    a4 = [ PInt 1, PNum Number.infinity, PStr "z", PRec { a: 9, b: "q", flag: false } ]
    a5 = Array.snoc a4 (PNum (-Number.infinity))
    nested :: Array (Array Payload)
    nested = [ a0, a1, a2, a3, a4, a5 ]
    lens = map Array.length nested
    sliced = Array.slice 1 4 a5
    -- STArray thaw + mutate must NOT alias or mutate original frozen `a3`
    mutated = ST.run do
      mut <- STArray.thaw a3
      void (STArray.poke 0 (PStr "mutated") mut)
      void (STArray.push (PInt 99) mut)
      STArray.unsafeFreeze mut
    orig0 = case Array.index a3 0 of
      Just p -> showPayload p
      Nothing -> "missing"
    mut0 = case Array.index mutated 0 of
      Just p -> showPayload p
      Nothing -> "missing"
    concatRes = Array.concat [ a1, a2, sliced ]
  in
    show lens <> "|" <> orig0 <> "|" <> mut0 <> "|"
      <> show (Array.length mutated) <> "|"
      <> String.joinWith "," (map showPayload concatRes)

main :: Effect Unit
main = do
  let stT = { pos: 5, label: "st", consumed: true }
  let stF = { pos: 5, label: "st", consumed: false }
  log ("branch:" <> branchRecordToBoxed true stT <> "|" <> branchRecordToBoxed false stF)
  log ("boxed:" <> String.joinWith "," (boxedOnlyLocalClosures 3 "p:"))
  log ("closed1:" <> exerciseClosedCalls true "alpha" 4.0)
  log ("closed2:" <> exerciseClosedCalls false "beta" (-2.0))
  ref1 <- Ref.new 0
  log <<< ("eff1:" <> _) =<< exerciseEffectSoundness true ref1
  ref2 <- Ref.new 0
  log <<< ("eff2:" <> _) =<< exerciseEffectSoundness false ref2
  log ("regexST:" <> String.joinWith "," (parseWordST "abc-123!def45"))
  log ("regexLet:" <> parseWordLet "hello99" <> "|" <> parseWordLet "99hello")
  log ("cse1:" <> exerciseDominatedCse stT)
  log ("cse2:" <> exerciseDominatedCse stF)
  log ("arrays:" <> exerciseArrays)

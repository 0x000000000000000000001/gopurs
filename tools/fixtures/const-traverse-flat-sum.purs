-- @dependencies: prelude effect console arrays foldable-traversable either maybe tuples identity newtype record integers numbers
-- @inline Main.sumIntConst never
-- @inline Main.xorIntConst never
-- @inline Main.sumNumConst never
-- @inline Main.allBoolConst never
-- @inline Main.anyBoolConst never
-- @inline Main.joinStrConst never
-- @inline Main.unlawfulConst never
-- @inline Main.traverseIdentityMixed never
-- @inline Main.traverseMaybeMixed never
-- @inline Main.traverseEitherMixed never
-- @inline Main.roundtripFlatSum never
-- @inline Main.runLensLoop never
module Main where

import Prelude

import Data.Either (Either(..))
import Data.Identity (Identity(..))
import Data.Int.Bits as Bits
import Data.Maybe (Maybe(..))
import Data.Newtype (class Newtype, unwrap)
import Data.Number as Number
import Data.Symbol (class IsSymbol)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Console (log)
import Prim.Row as Row
import Record as Record
import Type.Proxy (Proxy(..))

-- 1. Lawful custom Const functor + monoid wrappers (multi-type).
newtype WrapConst m a = WrapConst m

instance functorWrapConst :: Functor (WrapConst m) where
  map _ (WrapConst m) = WrapConst m

instance applyWrapConst :: Semigroup m => Apply (WrapConst m) where
  apply (WrapConst a) (WrapConst b) = WrapConst (a <> b)

instance applicativeWrapConst :: Monoid m => Applicative (WrapConst m) where
  pure _ = WrapConst mempty

newtype SumInt = SumInt Int

instance semigroupSumInt :: Semigroup SumInt where
  append (SumInt a) (SumInt b) = SumInt (a + b)

instance monoidSumInt :: Monoid SumInt where
  mempty = SumInt 0

newtype XorInt = XorInt Int

instance semigroupXorInt :: Semigroup XorInt where
  append (XorInt a) (XorInt b) = XorInt (Bits.xor a b)

instance monoidXorInt :: Monoid XorInt where
  mempty = XorInt 0

newtype SumNum = SumNum Number

instance semigroupSumNum :: Semigroup SumNum where
  append (SumNum a) (SumNum b) = SumNum (a + b)

instance monoidSumNum :: Monoid SumNum where
  mempty = SumNum 0.0

newtype AllBool = AllBool Boolean

instance semigroupAllBool :: Semigroup AllBool where
  append (AllBool a) (AllBool b) = AllBool (a && b)

instance monoidAllBool :: Monoid AllBool where
  mempty = AllBool true

newtype AnyBool = AnyBool Boolean

instance semigroupAnyBool :: Semigroup AnyBool where
  append (AnyBool a) (AnyBool b) = AnyBool (a || b)

instance monoidAnyBool :: Monoid AnyBool where
  mempty = AnyBool false

-- Unlawful functor: map alters the carried Int, so ArrayTraverseConst must NOT fuse it as lawful Const.
newtype MutatingConst a = MutatingConst Int

instance functorMutatingConst :: Functor MutatingConst where
  map _ (MutatingConst n) = MutatingConst (n + 100)

instance applyMutatingConst :: Apply MutatingConst where
  apply (MutatingConst a) (MutatingConst b) = MutatingConst (a + b)

instance applicativeMutatingConst :: Applicative MutatingConst where
  pure _ = MutatingConst 0

-- 2. Custom flat sum ADTs (0/1/2 fields, mixed scalar payloads) + newtype inside closed records.
newtype ScaleId = ScaleId Int

derive instance newtypeScaleId :: Newtype ScaleId _

data MetricTag
  = Idle
  | Scale Int
  | Dual Int Number

data NoteKind
  = Blank
  | Flag Boolean String

type Reading =
  { id :: ScaleId
  , count :: Int
  , value :: Number
  , tag :: Maybe MetricTag
  , note :: NoteKind
  , alt :: Either Int Number
  }

type Sensor =
  { label :: String
  , active :: Boolean
  , primary :: Either String Reading
  , readings :: Array Reading
  }

-- 3. Higher-kinded newtype + IsSymbol Record lens helper.
newtype TaggedFn r a b = TaggedFn (a -> r)

propLens
  :: forall @l r1 r2 a b
   . IsSymbol l
  => Row.Cons l a r1 r2
  => (a -> b)
  -> { | r2 }
  -> { | r2 }
propLens _ r = r

overProp
  :: forall l r1 r2 a
   . IsSymbol l
  => Row.Cons l a r1 r2
  => Proxy l
  -> (a -> a)
  -> { | r2 }
  -> { | r2 }
overProp p f rec = Record.set p (f (Record.get p rec)) rec

sumIntConst :: Array Reading -> Int
sumIntConst xs = case traverse (\r -> WrapConst (SumInt r.count)) xs of
  WrapConst (SumInt n) -> n

xorIntConst :: Array Reading -> Int
xorIntConst xs = case traverse (\r -> WrapConst (XorInt r.count)) xs of
  WrapConst (XorInt n) -> n

sumNumConst :: Array Reading -> Number
sumNumConst xs = case traverse (\r -> WrapConst (SumNum r.value)) xs of
  WrapConst (SumNum n) -> n

allBoolConst :: Array Reading -> Boolean
allBoolConst xs = case traverse (\r -> WrapConst (AllBool (r.count >= 0))) xs of
  WrapConst (AllBool b) -> b

anyBoolConst :: Array Reading -> Boolean
anyBoolConst xs = case traverse (\r -> WrapConst (AnyBool (r.count == 7))) xs of
  WrapConst (AnyBool b) -> b

joinStrConst :: Array Reading -> String
joinStrConst xs = case traverse (\r -> WrapConst (case r.note of
  Blank -> "-"
  Flag b s -> (if b then "+" else "!") <> s)) xs of
  WrapConst s -> s

unlawfulConst :: Array Int -> Int
unlawfulConst xs = case traverse (\n -> MutatingConst n) xs of
  MutatingConst n -> n

traverseIdentityMixed :: Array Reading -> Array Reading
traverseIdentityMixed xs = unwrap (traverse (\r -> Identity (r { count = r.count + 1, value = r.value + 0.5 })) xs)

traverseMaybeMixed :: Int -> Array Reading -> Maybe (Array Reading)
traverseMaybeMixed limit xs =
  traverse
    (\r ->
      if r.count == limit then Nothing
      else Just (r { count = r.count + 2, value = r.value + 0.25 }))
    xs

traverseEitherMixed :: Int -> Array Reading -> Either String (Array Reading)
traverseEitherMixed bad xs =
  traverse
    (\r ->
      if r.count == bad then Left ("bad:" <> show r.count)
      else Right (r { count = r.count + 3 }))
    xs

-- Polymorphic roundtrip forces boxing and unboxing of flat sums and closed records.
polyBox :: forall a. a -> Tuple a Int
polyBox x = Tuple x 1

roundtripFlatSum :: Sensor -> String
roundtripFlatSum s =
  let
    Tuple s' _ = polyBox s
    pStr = case s'.primary of
      Left msg -> "L:" <> msg
      Right r ->
        let
          Tuple r' _ = polyBox r
          tStr = case r'.tag of
            Nothing -> "N"
            Just Idle -> "Idle"
            Just (Scale k) -> "S:" <> show k
            Just (Dual k v) -> "D:" <> show k <> ":" <> show v
          nStr = case r'.note of
            Blank -> "B"
            Flag b txt -> "F:" <> show b <> ":" <> txt
          aStr = case r'.alt of
            Left k -> "AL:" <> show k
            Right v -> "AR:" <> show v
        in
          "R:" <> show (unwrap r'.id) <> ":" <> show r'.count <> ":" <> tStr <> ":" <> nStr <> ":" <> aStr
  in
    s'.label <> "|" <> show s'.active <> "|" <> pStr

-- Boxed multi-constructor sum ADT carrying flat-sum ADT fields (exercises
-- structFieldGoTypeOf + MultiReturn unpacking of Maybe FlatSumAdt into boxed constructors).
data BoxedCarrier
  = HoldTag MetricTag
  | HoldNote NoteKind Int
  | EmptyCarrier

pickTag :: Int -> Maybe MetricTag
pickTag n
  | n == 0 = Just Idle
  | n == 1 = Just (Scale 9)
  | n == 2 = Just (Dual 4 1.5)
  | otherwise = Nothing

wrapCarrier :: Int -> NoteKind -> BoxedCarrier
wrapCarrier n note = case pickTag n of
  Just t -> HoldTag t
  Nothing -> if n < 0 then EmptyCarrier else HoldNote note n

showCarrier :: BoxedCarrier -> String
showCarrier = case _ of
  HoldTag Idle -> "T:Idle"
  HoldTag (Scale k) -> "T:S:" <> show k
  HoldTag (Dual k v) -> "T:D:" <> show k <> ":" <> formatNum v
  HoldNote Blank n -> "N:B:" <> show n
  HoldNote (Flag b s) n -> "N:F:" <> show b <> ":" <> s <> ":" <> show n
  EmptyCarrier -> "Empty"

-- Multi-constructor boxed sum ADT (>16 ctors or mixed payload/nullary) traversed via
-- Maybe: exercises ArrayTraverse.emitInlineMaybeLoop never narrowing distinct constructors
-- into the first branch's TypeStructPointer!
data MixedBoxedSum
  = MbInt
  | MbFloat
  | MbStr
  | MbBool
  | MbPayload (Array Int)

classifyMixed :: Int -> Maybe MixedBoxedSum
classifyMixed = case _ of
  0 -> Just MbInt
  1 -> Just MbFloat
  2 -> Just MbStr
  3 -> Just MbBool
  4 -> Just (MbPayload [ 1, 2 ])
  _ -> Nothing

showMixedSum :: MixedBoxedSum -> String
showMixedSum = case _ of
  MbInt -> "I"
  MbFloat -> "F"
  MbStr -> "S"
  MbBool -> "B"
  MbPayload xs -> "P:" <> show xs

runLensLoop :: Int -> Sensor -> Sensor
runLensLoop steps initSensor = go 0 initSensor
  where
  go i st
    | i >= steps = st
    | otherwise =
        let
          st1 = overProp (Proxy :: Proxy "active") not st
          st2 = st1
            { readings = unwrap (traverse (\r -> Identity (r { count = r.count + 1 })) st1.readings) }
          mb = traverse
            (\r ->
              if (Bits.and i 1) == 1 && r.count == 10 then Nothing
              else Just (r { value = r.value + 0.25 }))
            st2.readings
          st3 = case mb of
            Nothing -> st2
            Just rs -> st2 { readings = rs }
        in
          go (i + 1) st3

formatNum :: Number -> String
formatNum x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (-Number.infinity) = "-Inf"
  | x == 0.0 && (1.0 / x) < 0.0 = "-0.0"
  | otherwise = show x

mkReading :: Int -> Number -> Maybe MetricTag -> NoteKind -> Either Int Number -> Reading
mkReading c v t n a = { id: ScaleId (c + 10), count: c, value: v, tag: t, note: n, alt: a }

main :: Effect Unit
main = do
  let
    r1 = mkReading 2147483647 1.0e16 (Just (Scale 5)) (Flag true "a") (Left 9)
    r2 = mkReading 1 1.0 (Just (Dual 3 2.5)) Blank (Right (-0.0))
    r3 = mkReading 7 (-1.0e16) (Just Idle) (Flag false "b") (Right 4.25)
    r4 = mkReading (-2) 0.5 Nothing (Flag true "c") (Left (-4))
    arr = [ r1, r2, r3, r4 ]
    arrEdge = [ mkReading 2 (-0.0) Nothing Blank (Right Number.nan), mkReading 3 Number.nan (Just Idle) Blank (Right Number.infinity) ]

  log ("sumInt=" <> show (sumIntConst arr))
  log ("xorInt=" <> show (xorIntConst arr))
  log ("sumNum=" <> formatNum (sumNumConst arr))
  log ("sumNumNegZero=" <> formatNum (sumNumConst [ mkReading 0 (-0.0) Nothing Blank (Left 0) ]))
  log ("sumNumNaN=" <> formatNum (sumNumConst arrEdge))
  log ("allBool1=" <> show (allBoolConst [ r1, r2, r3 ]) <> ",allBool2=" <> show (allBoolConst arr))
  log ("anyBool1=" <> show (anyBoolConst arr) <> ",anyBool2=" <> show (anyBoolConst [ r1, r2, r4 ]))
  log ("joinStr=" <> joinStrConst arr)
  log ("unlawful=" <> show (unlawfulConst [ 1, 2, 3 ]))

  let
    idOut = traverseIdentityMixed [ r2, r4 ]
    mbOk = traverseMaybeMixed 999 [ r2, r4 ]
    mbFail = traverseMaybeMixed 1 [ r2, r4 ]
    mbEmpty = traverseMaybeMixed 1 []
    eiOk = traverseEitherMixed 999 [ r2, r4 ]
    eiFail = traverseEitherMixed (-2) [ r2, r4 ]
  log ("idOut=" <> show (map _.count idOut) <> "|" <> show (map (_.value >>> formatNum) idOut))
  log ("mbOk=" <> show (map (map _.count) mbOk) <> "|mbFail=" <> show (map (map _.count) mbFail) <> "|mbEmpty=" <> show (map (map _.count) mbEmpty))
  log ("eiOk=" <> show (map (map _.count) eiOk) <> "|eiFail=" <> show (map (map _.count) eiFail))

  let
    s1 = { label: "s1", active: true, primary: Right r2, readings: [ mkReading 8 1.0 (Just (Scale 1)) Blank (Left 1), mkReading 3 (-0.5) Nothing (Flag true "z") (Right 2.0) ] }
    s2 = { label: "s2", active: false, primary: Left "offline", readings: [] }
    s3 = { label: "s3", active: true, primary: Right r3, readings: [] }
  log ("rt1=" <> roundtripFlatSum s1)
  log ("rt2=" <> roundtripFlatSum s2)
  log ("rt3=" <> roundtripFlatSum s3)

  let
    loopOut = runLensLoop 6 s1
  -- Verify loopOut result AND that caller's s1.readings was NOT mutated!
  log ("loopOut=" <> show loopOut.active <> "|" <> show (map _.count loopOut.readings) <> "|" <> show (map (_.value >>> formatNum) loopOut.readings))
  log ("callerUnchanged=" <> show (map _.count s1.readings) <> "|" <> show (map (_.value >>> formatNum) s1.readings))
  log ("carriers=" <> showCarrier (wrapCarrier 0 Blank) <> "|" <> showCarrier (wrapCarrier 1 Blank) <> "|" <> showCarrier (wrapCarrier 2 Blank) <> "|" <> showCarrier (wrapCarrier 5 (Flag true "ok")) <> "|" <> showCarrier (wrapCarrier (-1) Blank))
  log ("mixedTraverseOk=" <> show (map (map showMixedSum) (traverse classifyMixed [ 0, 1, 2, 3, 4 ])))
  log ("mixedTraverseFail=" <> show (map (map showMixedSum) (traverse classifyMixed [ 0, 99, 2 ])))

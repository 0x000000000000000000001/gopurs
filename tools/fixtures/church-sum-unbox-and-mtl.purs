-- @dependencies: prelude effect console arrays foldable-traversable strings numbers record tuples maybe either
module Main where

import Prelude

import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Number as Number
import Data.String.CodeUnits as SCU
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Console (log)
import Record.Builder as Builder
import Type.Proxy (Proxy(..))

-- ============================================================================
-- 1. Closed-row Church sum defunctionalization (multi-type + open-world fallback)
-- ============================================================================

newtype Tag = Tag Int

data Shape
  = Circle Number
  | Rect Int Int

type MixedRow r =
  ( i :: Int -> r
  , n :: Number -> r
  , s :: String -> r
  , b :: Boolean -> r
  , rec :: { count :: Int, weight :: Number, label :: String } -> r
  , tup :: Tuple Int String -> r
  , mb :: Maybe Number -> r
  , ei :: Either String Int -> r
  , adt :: Shape -> r
  , nt :: Tag -> r
  )

newtype MixedEvent = MixedEvent (forall r. Record (MixedRow r) -> r)

evInt :: Int -> MixedEvent
evInt x = MixedEvent \h -> h.i x

evNum :: Number -> MixedEvent
evNum x = MixedEvent \h -> h.n x

evStr :: String -> MixedEvent
evStr x = MixedEvent \h -> h.s x

evBool :: Boolean -> MixedEvent
evBool x = MixedEvent \h -> h.b x

evRec :: { count :: Int, weight :: Number, label :: String } -> MixedEvent
evRec x = MixedEvent \h -> h.rec x

evTup :: Tuple Int String -> MixedEvent
evTup x = MixedEvent \h -> h.tup x

evMb :: Maybe Number -> MixedEvent
evMb x = MixedEvent \h -> h.mb x

evEi :: Either String Int -> MixedEvent
evEi x = MixedEvent \h -> h.ei x

evAdt :: Shape -> MixedEvent
evAdt x = MixedEvent \h -> h.adt x

evNt :: Tag -> MixedEvent
evNt x = MixedEvent \h -> h.nt x

-- Open-world tag-0 fallback: not a direct injection (`\h -> h.k payload`).
evDynamicFallback :: Boolean -> Int -> String -> MixedEvent
evDynamicFallback chooseInt x s = MixedEvent \h ->
  if chooseInt then h.i (x + 1) else h.s (s <> "!")

-- Opaque polymorphic identity boundary (boxes/unboxes ChurchSum through Value).
opaqueId :: forall a. a -> a
opaqueId x = x

-- Dynamic handler elimination (non-literal handler record).
applyDynamic :: forall r. Record (MixedRow r) -> MixedEvent -> r
applyDynamic handlers (MixedEvent ev) = ev handlers

classifyNumber :: Number -> String
classifyNumber x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == negate Number.infinity = "-Inf"
  | x == 0.0 = if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  | otherwise = show x

describeEvent :: MixedEvent -> String
describeEvent (MixedEvent ev) = ev
  { i: \x -> "i:" <> show x
  , n: \x -> "n:" <> classifyNumber x
  , s: \x -> "s:" <> x <> "(" <> show (SCU.length x) <> ")"
  , b: \x -> "b:" <> show x
  , rec: \r -> "rec:" <> show r.count <> ":" <> classifyNumber r.weight <> ":" <> r.label
  , tup: \(Tuple a b) -> "tup:" <> show a <> ":" <> b
  , mb: \m -> case m of
      Nothing -> "mb:Nothing"
      Just v -> "mb:Just(" <> classifyNumber v <> ")"
  , ei: \e -> case e of
      Left msg -> "ei:Left(" <> msg <> ")"
      Right v -> "ei:Right(" <> show v <> ")"
  , adt: \sh -> case sh of
      Circle r -> "adt:Circle(" <> classifyNumber r <> ")"
      Rect w h -> "adt:Rect(" <> show w <> "," <> show h <> ")"
  , nt: \(Tag t) -> "nt:" <> show t
  }

-- Non-lambda handler expression in literal elimination (CBV pre-evaluation check).
scoreWithComputedHandler :: Int -> MixedEvent -> Int
scoreWithComputedHandler offset (MixedEvent ev) =
  let
    mkIntHandler k = \x -> x + k
  in
    ev
      { i: mkIntHandler offset
      , n: \x -> if Number.isNaN x then -99 else if x == 0.0 && (1.0 / x) < 0.0 then -1 else 7
      , s: \x -> SCU.length x
      , b: \x -> if x then 1 else 0
      , rec: \r -> r.count + SCU.length r.label
      , tup: \(Tuple a b) -> a + SCU.length b
      , mb: \m -> case m of
          Nothing -> 0
          Just v -> if Number.isNaN v then -5 else 3
      , ei: \e -> case e of
          Left msg -> SCU.length msg
          Right v -> v
      , adt: \sh -> case sh of
          Circle _ -> 11
          Rect w h -> w * h
      , nt: \(Tag t) -> t * 2
      }

sumEvents :: Array MixedEvent -> Int
sumEvents events =
  foldl (\acc ev -> acc + scoreWithComputedHandler 100 ev) 0 events

-- ============================================================================
-- 2. LetRecProductUnbox across Int/Number/String/Boolean/Record/Tuple + fail-closed escape
-- ============================================================================

runProductLoop :: Int -> { sumI :: Int, sumN :: Number, tag :: String, flip :: Boolean }
runProductLoop limit =
  let
    go :: Int -> Tuple { a :: Int, x :: Number } (Tuple String Boolean) -> { sumI :: Int, sumN :: Number, tag :: String, flip :: Boolean }
    go idx (Tuple st (Tuple s fl)) =
      if idx >= limit then
        { sumI: st.a, sumN: st.x, tag: s, flip: fl }
      else
        let
          nextX =
            if idx == 1 then st.x + (-0.0)
            else st.x + (if fl then 0.25 else -0.125)
          nextS = if idx < 3 then s <> (if fl then "T" else "F") else s
        in
          go (idx + 1) (Tuple { a: st.a + idx, x: nextX } (Tuple nextS (not fl)))
  in
    go 0 (Tuple { a: 0, x: 0.0 } (Tuple "" true))

-- Non-associative float accumulation and NaN propagation through unboxed product loop.
runFloatEdgeLoop :: Int -> Number -> Number
runFloatEdgeLoop limit initX =
  let
    go :: Int -> Tuple Number Boolean -> Number
    go idx (Tuple acc flag) =
      if idx >= limit then acc
      else
        let step = if flag then 1.0e16 else -1.0e16
        in go (idx + 1) (Tuple ((acc + step) + 1.0) (not flag))
  in
    go 0 (Tuple initX true)

-- Fail-closed escaping product loop (returns a closure capturing the Tuple state).
runEscapingLoop :: Int -> Unit -> Tuple Int String
runEscapingLoop limit =
  let
    go :: Int -> Tuple Int String -> (Unit -> Tuple Int String)
    go idx st@(Tuple k s) =
      if idx >= limit then \_ -> st
      else go (idx + 1) (Tuple (k + idx) (s <> "x"))
  in
    go 0 (Tuple 1 "")

-- Parameterized ProductCtor carrying recursive container fields (like CatQueue):
-- must stay specialized without unboxing into Any leaves (zero Rebox_* in loop).
data Chain a
  = ChainNil
  | ChainCons a (Chain a)

data QueuePair a = QueuePair (Chain a) (Chain a)

emptyQueuePair :: forall a. QueuePair a
emptyQueuePair = QueuePair ChainNil ChainNil

snocQueuePair :: forall a. QueuePair a -> a -> QueuePair a
snocQueuePair (QueuePair f r) x = QueuePair f (ChainCons x r)

runQueuePairLoop :: Int -> QueuePair { pos :: Int, score :: Number, tag :: String, ok :: Boolean }
runQueuePairLoop limit =
  let
    go i acc =
      if i >= limit then acc
      else
        let
          score = if i == 1 then negate 0.0 else if i == 3 then 0.0 / 0.0 else 1.25
          nextAcc = snocQueuePair acc { pos: i, score, tag: "t" <> show i, ok: i < 2 }
        in
          go (i + 1) (if i == 2 then acc else nextAcc)
  in
    go 0 emptyQueuePair

chainSummary :: Chain { pos :: Int, score :: Number, tag :: String, ok :: Boolean } -> String
chainSummary = go ""
  where
  go acc ChainNil = acc
  go acc (ChainCons r rest) =
    let entry = show r.pos <> ":" <> classifyNumber r.score <> ":" <> r.tag <> ":" <> show r.ok
    in go (if acc == "" then entry else acc <> "," <> entry) rest

-- Custom monomorphic ProductCtor passed via Let bindings: all leaves are concrete, so it still unboxes.
data Point2D = Point2D Int Number

runPointLetLoop :: Int -> Point2D
runPointLetLoop limit =
  let
    go i p@(Point2D a x) =
      if i >= limit then p
      else
        let next = Point2D (a + i) (x + 0.5)
        in go (i + 1) next
    p0 = Point2D 0 0.0
  in
    go 0 p0

-- ============================================================================
-- 3. Multi-constraint tagless MTL + Record.Builder materialized bare LitRecord
-- ============================================================================

class Monad m <= AskCfg m where
  askCfg :: m { step :: Int, scale :: Number, prefix :: String }

class Monad m <= StateCnt m where
  getCnt :: m Int
  putCnt :: Int -> m Unit

class Monad m <= TellFlag m where
  toggleFlag :: m Boolean

newtype AppM a = AppM
  ( { step :: Int, scale :: Number, prefix :: String }
    -> { cnt :: Int, flag :: Boolean }
    -> Tuple a { cnt :: Int, flag :: Boolean }
  )

runAppM
  :: forall a
   . AppM a
  -> { step :: Int, scale :: Number, prefix :: String }
  -> { cnt :: Int, flag :: Boolean }
  -> Tuple a { cnt :: Int, flag :: Boolean }
runAppM (AppM f) = f

instance functorAppM :: Functor AppM where
  map f (AppM g) = AppM \cfg st -> case g cfg st of
    Tuple a st' -> Tuple (f a) st'

instance applyAppM :: Apply AppM where
  apply (AppM ff) (AppM fa) = AppM \cfg st -> case ff cfg st of
    Tuple f st1 -> case fa cfg st1 of
      Tuple a st2 -> Tuple (f a) st2

instance applicativeAppM :: Applicative AppM where
  pure a = AppM \_ st -> Tuple a st

instance bindAppM :: Bind AppM where
  bind (AppM fa) k = AppM \cfg st -> case fa cfg st of
    Tuple a st1 -> runAppM (k a) cfg st1

instance monadAppM :: Monad AppM

instance askCfgAppM :: AskCfg AppM where
  askCfg = AppM \cfg st -> Tuple cfg st

instance stateCntAppM :: StateCnt AppM where
  getCnt = AppM \_ st -> Tuple st.cnt st
  putCnt n = AppM \_ st -> Tuple unit (st { cnt = n })

instance tellFlagAppM :: TellFlag AppM where
  toggleFlag = AppM \_ st -> Tuple (not st.flag) (st { flag = not st.flag })

taglessStep :: forall m. AskCfg m => StateCnt m => TellFlag m => Int -> m String
taglessStep idx = do
  cfg <- askCfg
  c <- getCnt
  fl <- toggleFlag
  let nextC = c + cfg.step + idx
  putCnt nextC
  pure (cfg.prefix <> show nextC <> ":" <> show fl)

taglessLoop :: forall m. AskCfg m => StateCnt m => TellFlag m => Int -> String -> m String
taglessLoop n lastStr
  | n <= 0 = pure lastStr
  | otherwise = do
      s <- taglessStep n
      taglessLoop (n - 1) s

buildMixedRecord :: Int -> Number -> String -> Boolean -> Maybe Int -> { a :: Int, b :: Number, c :: String, d :: Boolean, e :: Maybe Int, len :: Int }
buildMixedRecord a b c d e =
  let
    bldr =
      Builder.insert (Proxy :: Proxy "a") a
        >>> Builder.insert (Proxy :: Proxy "b") b
        >>> Builder.insert (Proxy :: Proxy "c") c
        >>> Builder.insert (Proxy :: Proxy "d") d
        >>> Builder.insert (Proxy :: Proxy "e") e
        >>> Builder.insert (Proxy :: Proxy "len") (SCU.length "a😀b" + SCU.length c)
  in
    Builder.build bldr {}

-- ============================================================================
-- 4. Linear loop slices + labelled rollback merge + linear field-temp promotion
-- ============================================================================

type Item = { base :: Int, tax :: Number, tag :: String }
type Order =
  { items :: Array Item
  , primary :: Either Int { base :: Int, score :: Number, ok :: Boolean }
  , meta :: { count :: Int }
  }

runLinearOrderLoop :: Int -> Int -> Order -> Int -> Int
runLinearOrderLoop i n ord acc
  | i >= n = acc
  | otherwise =
      let
        nextMeta = ord.meta { count = ord.meta.count + 1 }
        nextPrimary = case ord.primary of
          Right p -> Right (p { base = p.base + i + 1, score = p.score + 0.5, ok = not p.ok })
          Left err -> Left err
        ord1 = ord
          { items = map (\it -> it { base = it.base + 1 }) ord.items
          , meta = nextMeta
          , primary = nextPrimary
          }
        mbItems = traverse
          (\it ->
            if (i `mod` 3 == 2) && (it.base `mod` 2 == 0) then Nothing
            else Just (it { tax = it.tax + 0.25 }))
          ord1.items
        ord2 = fromMaybe ord1 (map (\xs -> ord1 { items = xs }) mbItems)
        itemBaseSum = foldl (\s it -> s + it.base) 0 ord2.items
        primVal = case ord2.primary of
          Right p -> p.base
          Left e -> e
      in
        runLinearOrderLoop (i + 1) n ord2 (acc + itemBaseSum + primVal + ord2.meta.count)

runLinearOrderReturn :: Int -> Int -> Order -> Order
runLinearOrderReturn i n ord
  | i >= n = ord
  | otherwise =
      let
        ord1 = ord { items = map (\it -> it { base = it.base + 1 }) ord.items, meta = ord.meta { count = ord.meta.count + 1 } }
        mbItems = traverse
          (\it ->
            if (i `mod` 3 == 2) && (it.base `mod` 2 == 0) then Nothing
            else Just (it { tax = it.tax + 0.25 }))
          ord1.items
        ord2 = fromMaybe ord1 (map (\xs -> ord1 { items = xs }) mbItems)
      in
        runLinearOrderReturn (i + 1) n ord2

main :: Effect Unit
main = do
  let
    negZero = negate 0.0
    nanVal = 0.0 / 0.0
    events :: Array MixedEvent
    events =
      [ evInt 42
      , evNum 1.5
      , evNum negZero
      , evNum nanVal
      , evNum Number.infinity
      , evNum (negate Number.infinity)
      , evStr ""
      , evStr "hello"
      , evStr "a😀b"
      , evBool true
      , evBool false
      , evRec { count: 7, weight: negZero, label: "ok" }
      , evTup (Tuple 9 "pair")
      , evMb Nothing
      , evMb (Just nanVal)
      , evMb (Just 2.5)
      , evEi (Left "err")
      , evEi (Right 88)
      , evAdt (Circle 3.25)
      , evAdt (Rect 4 5)
      , evNt (Tag 13)
      , evDynamicFallback true 50 "no"
      , evDynamicFallback false 50 "yes"
      ]
    routed = map opaqueId events
    described = map describeEvent routed
    dynDescribed = map (applyDynamic
      { i: \x -> "D:" <> show x
      , n: \x -> "D:" <> classifyNumber x
      , s: \x -> "D:" <> x
      , b: \x -> "D:" <> show x
      , rec: \r -> "D:" <> r.label
      , tup: \(Tuple a _) -> "D:" <> show a
      , mb: \m -> case m of
          Nothing -> "D:N"
          Just v -> "D:J:" <> classifyNumber v
      , ei: \e -> case e of
          Left m -> "D:L:" <> m
          Right v -> "D:R:" <> show v
      , adt: \sh -> case sh of
          Circle _ -> "D:C"
          Rect w h -> "D:Rect:" <> show (w + h)
      , nt: \(Tag t) -> "D:T:" <> show t
      }) routed

  log ("CHURCH_DESC=" <> Array.intercalate "|" described)
  log ("CHURCH_DYN=" <> Array.intercalate "|" dynDescribed)
  log ("CHURCH_SUM=" <> show (sumEvents routed))

  let
    pRes = runProductLoop 8
    fEdge1 = runFloatEdgeLoop 4 0.0
    fEdgeNan = runFloatEdgeLoop 2 nanVal
    fEdgeNeg0 = runFloatEdgeLoop 0 negZero
    escRes = runEscapingLoop 4 unit
    qpRes = runQueuePairLoop 5
    ptRes = runPointLetLoop 6
  log ("UNBOX_PROD=" <> show pRes.sumI <> "|" <> classifyNumber pRes.sumN <> "|" <> pRes.tag <> "|" <> show pRes.flip)
  log ("UNBOX_FLOAT=" <> classifyNumber fEdge1 <> "|" <> classifyNumber fEdgeNan <> "|" <> classifyNumber fEdgeNeg0)
  log ("UNBOX_ESC=" <> case escRes of Tuple k s -> show k <> "|" <> s)
  log ("UNBOX_QP=" <> case qpRes of QueuePair f r -> chainSummary f <> "|" <> chainSummary r)
  log ("UNBOX_PT=" <> case ptRes of Point2D a x -> show a <> "|" <> classifyNumber x)

  let
    Tuple mtlStr mtlSt = runAppM (taglessLoop 5 "init") { step: 3, scale: 1.5, prefix: "m:" } { cnt: 10, flag: false }
    built = buildMixedRecord 7 negZero "😀" true (Just 99)
    built2 = buildMixedRecord (-2) nanVal "" false Nothing
  log ("MTL=" <> mtlStr <> "|" <> show mtlSt.cnt <> "|" <> show mtlSt.flag)
  log ("BUILDER1=" <> show built.a <> "|" <> classifyNumber built.b <> "|" <> built.c <> "|" <> show built.d <> "|" <> show built.e <> "|" <> show built.len)
  log ("BUILDER2=" <> show built2.a <> "|" <> classifyNumber built2.b <> "|" <> built2.c <> "|" <> show built2.d <> "|" <> show built2.e <> "|" <> show built2.len)

  let
    origItems :: Array Item
    origItems =
      [ { base: 1, tax: 1.0, tag: "a" }
      , { base: 2, tax: 2.0, tag: "b" }
      , { base: 3, tax: negZero, tag: "c" }
      ]
    origOrderRight :: Order
    origOrderRight = { items: origItems, primary: Right { base: 10, score: 0.0, ok: true }, meta: { count: 0 } }
    origOrderLeft :: Order
    origOrderLeft = { items: origItems, primary: Left (-7), meta: { count: 5 } }
    accR = runLinearOrderLoop 0 6 origOrderRight 0
    finR = runLinearOrderReturn 0 6 origOrderRight
    accL = runLinearOrderLoop 0 4 origOrderLeft 0
    finL = runLinearOrderReturn 0 4 origOrderLeft
    origBaseSum = foldl (\s it -> s + it.base) 0 origItems
    origTaxStr = Array.intercalate "," (map (\it -> classifyNumber it.tax) origItems)
    finRTaxStr = Array.intercalate "," (map (\it -> classifyNumber it.tax) finR.items)
  log ("LIN_RIGHT=" <> show accR <> "|" <> show finR.meta.count <> "|" <> finRTaxStr)
  log ("LIN_LEFT=" <> show accL <> "|" <> show finL.meta.count)
  log ("LIN_ORIG_IMMUTABLE=" <> show origBaseSum <> "|" <> origTaxStr)

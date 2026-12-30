import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const compilerBundle = process.env.GOPURS_TEST_BUNDLE || join(root, "bin/gopurs.js");

const float32Purs = `module Data.Float32
  ( Float32
  , fromNumber
  , toNumber
  , fromInt
  , add
  , sub
  , mul
  , div
  , negate
  , eq
  , notEq
  , lt
  , lte
  , gt
  , gte
  , sqrt
  , abs
  , min
  , max
  , clamp
  , floor
  , ceil
  , round
  , sin
  , cos
  , floorToInt
  ) where

import Prelude (class CommutativeRing, class DivisionRing, class Eq, class EuclideanRing, class Ord, class Ring, class Semiring, class Show, Ordering(..), show)

foreign import data Float32 :: Type

foreign import fromNumber :: Number -> Float32
foreign import toNumber :: Float32 -> Number
foreign import fromInt :: Int -> Float32
foreign import add :: Float32 -> Float32 -> Float32
foreign import sub :: Float32 -> Float32 -> Float32
foreign import mul :: Float32 -> Float32 -> Float32
foreign import div :: Float32 -> Float32 -> Float32
foreign import negate :: Float32 -> Float32
foreign import eq :: Float32 -> Float32 -> Boolean
foreign import notEq :: Float32 -> Float32 -> Boolean
foreign import lt :: Float32 -> Float32 -> Boolean
foreign import lte :: Float32 -> Float32 -> Boolean
foreign import gt :: Float32 -> Float32 -> Boolean
foreign import gte :: Float32 -> Float32 -> Boolean
foreign import sqrt :: Float32 -> Float32
foreign import abs :: Float32 -> Float32
foreign import min :: Float32 -> Float32 -> Float32
foreign import max :: Float32 -> Float32 -> Float32
foreign import clamp :: Float32 -> Float32 -> Float32 -> Float32
foreign import floor :: Float32 -> Float32
foreign import ceil :: Float32 -> Float32
foreign import round :: Float32 -> Float32
foreign import sin :: Float32 -> Float32
foreign import cos :: Float32 -> Float32
foreign import floorToInt :: Float32 -> Int

instance eqFloat32 :: Eq Float32 where
  eq = eq

instance ordFloat32 :: Ord Float32 where
  compare a b = if lt a b then LT else if gt a b then GT else EQ

instance semiringFloat32 :: Semiring Float32 where
  add = add
  zero = fromInt 0
  mul = mul
  one = fromInt 1

instance ringFloat32 :: Ring Float32 where
  sub = sub

instance commutativeRingFloat32 :: CommutativeRing Float32

instance euclideanRingFloat32 :: EuclideanRing Float32 where
  degree _ = 1
  div = div
  mod _ _ = fromInt 0

instance divisionRingFloat32 :: DivisionRing Float32 where
  recip x = div (fromInt 1) x

instance showFloat32 :: Show Float32 where
  show x = show (toNumber x)
`;

const float32Go = `package purescript

import "math"

func Data_Float32_FromNumber(x float64) float32 { return float32(x) }
func Data_Float32_ToNumber(x float32) float64   { return float64(x) }
func Data_Float32_FromInt(n int) float32        { return float32(int32(n)) }
func Data_Float32_Add(a float32, b float32) float32 { return float32(a + b) }
func Data_Float32_Sub(a float32, b float32) float32 { return float32(a - b) }
func Data_Float32_Mul(a float32, b float32) float32 { return float32(a * b) }
func Data_Float32_Div(a float32, b float32) float32 { return float32(a / b) }
func Data_Float32_Negate(x float32) float32         { return -x }
func Data_Float32_Eq(a float32, b float32) bool    { return a == b }
func Data_Float32_NotEq(a float32, b float32) bool { return a != b }
func Data_Float32_Lt(a float32, b float32) bool    { return a < b }
func Data_Float32_Lte(a float32, b float32) bool   { return a <= b }
func Data_Float32_Gt(a float32, b float32) bool    { return a > b }
func Data_Float32_Gte(a float32, b float32) bool   { return a >= b }
func Data_Float32_Sqrt(x float32) float32  { return float32(math.Sqrt(float64(x))) }
func Data_Float32_Abs(x float32) float32   { return float32(math.Abs(float64(x))) }
func Data_Float32_Min(a, b float32) float32 { return float32(math.Min(float64(a), float64(b))) }
func Data_Float32_Max(a, b float32) float32 { return float32(math.Max(float64(a), float64(b))) }
func Data_Float32_Clamp(x, lo, hi float32) float32 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
func Data_Float32_Floor(x float32) float32  { return float32(math.Floor(float64(x))) }
func Data_Float32_Ceil(x float32) float32   { return float32(math.Ceil(float64(x))) }
func Data_Float32_Round(x float32) float32  { return float32(math.Round(float64(x))) }
func Data_Float32_Sin(x float32) float32    { return float32(math.Sin(float64(x))) }
func Data_Float32_Cos(x float32) float32    { return float32(math.Cos(float64(x))) }
func Data_Float32_FloorToInt(x float32) int { return int(int32(math.Floor(float64(x)))) }
`;

const phase18Source = `-- @dependencies: arrays console effect foldable-traversable integers maybe numbers prelude st strings
-- @inline Main.stLoopsCheck never
-- @inline Main.parSTMap never
-- @inline Main.unsafeThawSTMap never
-- @inline Main.f32NonFma never
-- @inline Main.parF32Map never
-- @inline Main.fjIntTree never
-- @inline Main.fjRecTree never
-- @inline Main.buildBinTree never
-- @inline Main.zipBinTree never
-- @inline Main.sumBinTree never
module Main where

import Prelude
import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Float32 as F32
import Data.Int (toNumber)
import Data.Int.Bits ((.^.), (.&.), zshr)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)

newtype Score = Score Int

data BinTree
  = BLeaf Int
  | BNode BinTree BinTree

-- Pass 18-A: ST.for / ST.while / ST.until / ST.foreach lowered to native Go loops
stLoopsCheck :: Int -> Int
stLoopsCheck seed = ST.run do
  buf <- STArray.new
  ST.for 0 24 \\i -> do
    void $ STArray.push (i * 3 + seed) buf
  accRef <- STRef.new 0
  idxRef <- STRef.new 0
  ST.while (map (_ < 24) (STRef.read idxRef)) do
    idx <- STRef.read idxRef
    v <- fromMaybe 0 <$> STArray.peek idx buf
    void $ STRef.modify (_ + v) accRef
    void $ STRef.modify (_ + 1) idxRef
  frozen <- STArray.unsafeFreeze buf
  ST.foreach frozen \\x -> do
    void $ STRef.modify (_ + (x .&. 7)) accRef
  STRef.read accRef

-- Pass 18-A: heavy self-contained ST.run inside map(range) unlocks minLen=32
heavySTWork :: Int -> Int
heavySTWork seed = ST.run do
  arr <- STArray.new
  ST.for 0 64 \\i -> do
    void $ STArray.push ((seed + i) * 17) arr
  acc <- STRef.new 0
  ST.for 0 40 \\_ -> do
    ST.for 0 64 \\i -> do
      v <- fromMaybe 0 <$> STArray.peek i arr
      let nv = (v .^. (zshr v 7)) + i
      void $ STArray.poke i nv arr
      void $ STRef.modify (_ + (nv .&. 255)) acc
  STRef.read acc

parSTMap :: Int -> Array Int
parSTMap n = map heavySTWork (Array.range 0 (n - 1))

-- Pass 18-A safety: unsafeThaw MUST NOT be auto-parallelized
unsafeThawSTMap :: Array Int -> Array Int
unsafeThawSTMap xs = map (\\i -> ST.run do
  m <- STArray.unsafeThaw xs
  v <- fromMaybe 0 <$> STArray.peek i m
  pure (v + i)
) (Array.range 0 (Array.length xs - 1))

-- Pass 18-B: native unboxed Data.Float32 (arithmetic, non-FMA, IEEE-754 edges, Record, Maybe, Array)
type Vec2F = { x :: F32.Float32, y :: F32.Float32 }

f32NonFma :: F32.Float32 -> F32.Float32 -> F32.Float32 -> F32.Float32
f32NonFma a b c = F32.add (F32.mul a b) c

f32Step :: Vec2F -> Vec2F
f32Step v =
  let
    nx = F32.sub (F32.mul v.x v.x) (F32.mul v.y v.y)
    ny = F32.add (F32.mul (F32.fromInt 2) (F32.mul v.x v.y)) (F32.fromNumber 0.25)
  in
    { x: F32.clamp nx (F32.fromInt (-10)) (F32.fromInt 10)
    , y: F32.clamp ny (F32.fromInt (-10)) (F32.fromInt 10)
    }

f32Kernel :: Int -> F32.Float32
f32Kernel seed = go 48 { x: F32.fromNumber (toNumber seed * 0.001), y: F32.fromNumber 0.125 }
  where
  go 0 v = F32.sqrt (F32.abs (F32.add v.x v.y))
  go n v = go (n - 1) (f32Step v)

parF32Map :: Int -> Array F32.Float32
parF32Map n = map f32Kernel (Array.range 0 (n - 1))

f32MaybeCheck :: Maybe F32.Float32 -> F32.Float32
f32MaybeCheck m = case m of
  Nothing -> F32.fromInt 0
  Just x -> F32.add x (F32.fromNumber 0.5)

f64BitTag :: Number -> String
f64BitTag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (0.0 - Number.infinity) = "-Inf"
  | x == 0.0 = if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  | otherwise = show x

-- Pass 18-C: ForkJoinRec across Int, Number, Record, ADT + root depth guards
fjIntTree :: Int -> Int -> Int
fjIntTree d s
  | d <= 0 = (s .^. (zshr s 5)) + 1
  | otherwise =
      let
        a = fjIntTree (d - 1) (s * 3 + 1)
        b = fjIntTree (d - 1) (s * 3 + 2)
      in
        a .^. b

fjRecTree :: Int -> Int -> { sum :: Int, tag :: Boolean, score :: Score }
fjRecTree d s
  | d <= 0 = { sum: s .&. 255, tag: (s .&. 1) == 0, score: Score (s .&. 15) }
  | otherwise =
      let
        a = fjRecTree (d - 1) (s * 5 + 1)
        b = fjRecTree (d - 1) (s * 5 + 3)
        Score sa = a.score
        Score sb = b.score
      in
        { sum: a.sum + b.sum, tag: a.tag /= b.tag, score: Score (sa + sb) }

buildBinTree :: Int -> Int -> BinTree
buildBinTree d s
  | d <= 0 = BLeaf ((s * 1103515245 + 12345) .&. 1023)
  | otherwise = BNode (buildBinTree (d - 1) (s * 2 + 1)) (buildBinTree (d - 1) (s * 2 + 2))

-- 2-scrutinee exhaustive ADT match (tests hasClosedProductTags + AdtSpineGuard)
zipBinTree :: BinTree -> BinTree -> BinTree
zipBinTree a b = case a, b of
  BLeaf x, BLeaf y -> BLeaf (x + y)
  BLeaf x, BNode _ _ -> BLeaf x
  BNode _ _, BLeaf y -> BLeaf y
  BNode al ar, BNode bl br -> BNode (zipBinTree al bl) (zipBinTree ar br)

sumBinTree :: BinTree -> { total :: Int, count :: Int, weight :: Number }
sumBinTree t = case t of
  BLeaf v -> { total: v, count: 1, weight: toNumber v * 0.25 }
  BNode l r ->
    let
      a = sumBinTree l
      b = sumBinTree r
    in
      { total: a.total + b.total, count: a.count + b.count, weight: a.weight + b.weight }

main :: Effect Unit
main = do
  -- 18-A
  log $ "stLoops=" <> show (stLoopsCheck 7)
  let stSmall = parSTMap 16
  let stPar = parSTMap 64
  let stUnsafe = unsafeThawSTMap (Array.range 0 63)
  log $ "stSmall=" <> show (Array.length stSmall) <> ":" <> show (Array.foldl (+) 0 stSmall)
  log $ "stPar=" <> show (Array.length stPar) <> ":" <> show (Array.foldl (+) 0 stPar)
  log $ "stUnsafe=" <> show (Array.length stUnsafe) <> ":" <> show (Array.foldl (+) 0 stUnsafe)

  -- 18-B: IEEE-754 binary32 edge values and non-FMA rounding
  let fNan = F32.fromNumber Number.nan
  let fNegZ = F32.fromNumber (-0.0)
  let fPosInf = F32.fromNumber Number.infinity
  let fNegInf = F32.fromNumber (0.0 - Number.infinity)
  -- Non-FMA test: 1.0000001f * 1.0000001f - 1.0000002f differs between FMA and non-FMA
  let nfA = F32.fromNumber 1.0000001192092896
  let nfB = F32.fromNumber 1.0000001192092896
  let nfC = F32.negate (F32.fromNumber 1.0000002384185791)
  let nonFmaRes = f32NonFma nfA nfB nfC
  let f32Arr = parF32Map 512
  let f32Sum = Array.foldl (\\acc x -> acc + F32.floorToInt (F32.mul x (F32.fromInt 1000))) 0 f32Arr
  let f32Mb = f32MaybeCheck (Just (F32.fromNumber 1.25))
  log $ "f32Edges=" <> f64BitTag (F32.toNumber fNan)
    <> "," <> f64BitTag (F32.toNumber fNegZ)
    <> "," <> f64BitTag (F32.toNumber fPosInf)
    <> "," <> f64BitTag (F32.toNumber fNegInf)
    <> "," <> show (F32.toNumber nonFmaRes)
    <> "," <> show (F32.toNumber f32Mb)
    <> "," <> show f32Sum

  -- 18-C: deep parallel fork-join
  let fjI = fjIntTree 16 1
  let fjR = fjRecTree 16 3
  let Score fjScore = fjR.score
  let t1 = buildBinTree 16 1
  let t2 = buildBinTree 16 2
  let tz = zipBinTree t1 t2
  let ts = sumBinTree tz
  log $ "fjDeep=" <> show fjI <> ":" <> show fjR.sum <> ":" <> show fjR.tag <> ":" <> show fjScore <> ":" <> show ts.total <> ":" <> show ts.count <> ":" <> show ts.weight
`;

const shallowGuardSource = `-- @dependencies: console effect integers prelude
module Main where

import Prelude
import Data.Int.Bits ((.^.), zshr)
import Effect (Effect)
import Effect.Console (log)

data BinTree
  = BLeaf Int
  | BNode BinTree BinTree

buildTree :: Int -> Int -> BinTree
buildTree d s
  | d <= 0 = BLeaf (s .^. (zshr s 3))
  | otherwise = BNode (buildTree (d - 1) (s * 2 + 1)) (buildTree (d - 1) (s * 2 + 2))

sumTree :: BinTree -> Int
sumTree t = case t of
  BLeaf v -> v
  BNode l r -> sumTree l + sumTree r

main :: Effect Unit
main = do
  let t = buildTree 12 7
  log $ "shallow=" <> show (sumTree t)
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("Phase 18 gopurs: ST loops, ST.run AutoPar + unsafeThaw guard, unboxed Float32, ForkJoinRec -race, shallow guard, and linux/amd64 cross-build", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    GOPURS_GO_PACKAGES: "0",
  };

  // 1) Full Phase 18 multi-type matrix
  const srcPath = join(ws, "Phase18Scaling.purs");
  writeFileSync(srcPath, phase18Source);
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  mkdirSync(join(fx.directory, "src/Data"), { recursive: true });
  writeFileSync(join(fx.directory, "src/Data/Float32.purs"), float32Purs);
  writeFileSync(join(fx.directory, "src/Data/Float32.go"), float32Go);
  emitTypedCorefn(root, fx.directory, env);

  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // Pass 18-A assertions: native ST loops + pure ST.run AutoPar + unsafeThaw rejection
  const stLoopsBody = fnSnippet(goCode, "Call_Main_stLoopsCheck");
  assert.doesNotMatch(
    stLoopsBody,
    /Control_Monad_ST_Internal_(for|while|until|foreach)/,
    "stLoopsCheck should lower ST.for/while/until/foreach directly to Go for loops",
  );
  const parSTBody = fnSnippet(goCode, "Call_Main_parSTMap");
  assert.match(parSTBody, /ParForRanges\(/, "parSTMap should emit ParForRanges for pure self-contained ST.run");
  assert.doesNotMatch(
    fnSnippet(goCode, "Call_Main_unsafeThawSTMap"),
    /ParForRanges\(/,
    "unsafeThawSTMap MUST NOT be auto-parallelized",
  );

  // Pass 18-B assertions: native unboxed float32 + explicit rounding (no ARM64 FMA drift)
  const nonFmaBody = fnSnippet(goCode, "Call_Main_f32NonFma");
  assert.match(nonFmaBody, /float32\(/, "f32NonFma should wrap FP32 binary ops in explicit float32(...)");
  assert.doesNotMatch(nonFmaBody, /Data_Float32_Add|Data_Float32_Mul/, "f32NonFma should inline native float32 ops");
  assert.match(fnSnippet(goCode, "Call_Main_parF32Map"), /ParForRanges\(/, "parF32Map should emit ParForRanges");

  // Pass 18-C assertions: ForkJoinRec emitted for Int, Record, and branching ADT recursion
  for (const fn of [
    "Call_Main_fjIntTree",
    "Call_Main_fjRecTree",
    "Call_Main_buildBinTree",
    "Call_Main_zipBinTree",
    "Call_Main_sumBinTree",
  ]) {
    assert.ok(goCode.includes(`func ${fn}___fj_par(`), `expected ForkJoinRec ___fj_par for ${fn}`);
    assert.ok(goCode.includes(`func ${fn}___fj_seq`), `expected ForkJoinRec ___fj_seq for ${fn}`);
  }
  assert.match(goCode, /ParJoinRec2\(/, "expected ParJoinRec2 in ForkJoinRec ___fj_par workers");

  // Build & run under Go race detector (-race) and verify bit-exact parity with GOPURS_NO_AUTO_PAR=1
  const binPath = join(fx.directory, "app_race");
  const goBuildRace = spawnSync("go", ["build", "-race", "-o", binPath, "./main"], {
    cwd: join(fx.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(goBuildRace.status, 0, `go build -race failed:\n${goBuildRace.stdout}\n${goBuildRace.stderr}`);

  const runSeq = spawnSync(binPath, [], {
    env: { ...env, GOPURS_NO_AUTO_PAR: "1" },
    encoding: "utf8",
  });
  assert.equal(runSeq.status, 0, `seq run failed:\n${runSeq.stderr}`);

  const runPar = spawnSync(binPath, [], {
    env: { ...env, GOPURS_ROUTE_TRACE: "1" },
    encoding: "utf8",
  });
  assert.equal(runPar.status, 0, `par -race run failed:\n${runPar.stderr}`);

  assert.equal(runPar.stdout, runSeq.stdout, "parallel -race output must match sequential output bit-for-bit");
  assert.match(runPar.stdout, /f32Edges=NaN,-0\.0,\+Inf,-Inf,0\.0,1\.75,/);
  assert.match(runPar.stderr, /\[gopurs-route\] map-range len=64 min_len=32 -> cpu-par\(workers=\d+\)/);
  assert.doesNotMatch(runPar.stderr, /map-range len=16.*cpu-par/);
  assert.match(runPar.stderr, /\[gopurs-route\] tier=cpu-fj op=fork-join-rec workers=\d+/);

  // Cross-compilation check: CGO_ENABLED=0 GOOS=linux GOARCH=amd64
  const linuxBin = join(fx.directory, "app_linux_amd64");
  const goBuildLinux = spawnSync("go", ["build", "-o", linuxBin, "./main"], {
    cwd: join(fx.directory, "output"),
    env: { ...env, CGO_ENABLED: "0", GOOS: "linux", GOARCH: "amd64" },
    encoding: "utf8",
  });
  assert.equal(
    goBuildLinux.status,
    0,
    `linux/amd64 cross-build failed:\n${goBuildLinux.stdout}\n${goBuildLinux.stderr}`,
  );

  // 2) Shallow depth guard silence (depth = 12 < 15 must emit ZERO [gopurs-route] lines)
  const shallowPath = join(ws, "ShallowGuard.purs");
  writeFileSync(shallowPath, shallowGuardSource);
  const fxShallow = prepareFixture(root, ws, shallowPath, 1, corePackages(root));
  emitTypedCorefn(root, fxShallow.directory, env);

  const compileShallow = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fxShallow.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compileShallow.status, 0, `gopurs shallow failed:\n${compileShallow.stdout}\n${compileShallow.stderr}`);

  const shallowBin = join(fxShallow.directory, "app_shallow");
  const buildShallow = spawnSync("go", ["build", "-race", "-o", shallowBin, "./main"], {
    cwd: join(fxShallow.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(
    buildShallow.status,
    0,
    `shallow go build -race failed:\n${buildShallow.stdout}\n${buildShallow.stderr}`,
  );

  const runShallow = spawnSync(shallowBin, [], {
    env: { ...env, GOPURS_ROUTE_TRACE: "1" },
    encoding: "utf8",
  });
  assert.equal(runShallow.status, 0, `shallow run failed:\n${runShallow.stderr}`);
  assert.doesNotMatch(runShallow.stderr, /\[gopurs-route\]/, "shallow depth=12 tree MUST NOT trigger parallel routing");
});

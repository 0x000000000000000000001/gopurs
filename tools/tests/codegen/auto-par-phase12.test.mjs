import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const compilerBundle = process.env.GOPURS_TEST_BUNDLE || join(root, "bin/gopurs.js");

const phase12Source = `-- @dependencies: aff arrays console effect foldable-traversable integers maybe numbers parallel prelude strings
-- @inline Main.rangeMapAsc never
-- @inline Main.rangeMapDesc never
-- @inline Main.rangeMapIdx never
-- @inline Main.rangeStencil never
-- @inline Main.heavyZipInt never
-- @inline Main.heavyZipNum never
-- @inline Main.heavyZipRec never
-- @inline Main.lightZipInt never
-- @inline Main.pureParTraverse never
-- @inline Main.pureForkJoin2 never
-- @inline Main.pureForkJoin4 never
-- @inline Main.effectfulForkJoin2 never
module Main where

import Prelude
import Control.Parallel (parTraverse, parallel, sequential)
import Data.Array as Array
import Data.FunctorWithIndex (mapWithIndex)
import Data.Int (toNumber)
import Data.Int.Bits ((.^.), (.&.), zshr)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Number as Number
import Effect (Effect)
import Effect.Aff (Aff, launchAff_)
import Effect.Class (liftEffect)
import Effect.Console (log)

bitmix :: Int -> Int
bitmix x0 = go 24 x0
  where
  go :: Int -> Int -> Int
  go 0 x = x
  go n x =
    let
      a = x .^. (zshr x 16)
      b = a * 268435459
      c = b .^. (zshr b 15)
      d = c * 134217731
      e = d .^. (zshr d 16)
    in
      go (n - 1) e

f64Step :: Number -> Number
f64Step x0 = go 16 x0
  where
  go :: Int -> Number -> Number
  go 0 x = x
  go n x = go (n - 1) (x * 1.0001 + 0.5 - x * 0.00005)

-- Zero-alloc map (range lo hi) (ascending, descending, and mapWithIndex)
rangeMapAsc :: Int -> Int -> Array Int
rangeMapAsc lo hi = map bitmix (Array.range lo hi)

rangeMapDesc :: Int -> Int -> Array Int
rangeMapDesc lo hi = map bitmix (Array.range lo hi)

rangeMapIdx :: Int -> Int -> Array Int
rangeMapIdx lo hi = mapWithIndex (\\i v -> bitmix (v + i * 3)) (Array.range lo hi)

-- Read-only Array capture inside map (range lo hi) with OOB indexing & length
rangeStencil :: Array Int -> Array Int
rangeStencil grid =
  let n = Array.length grid
  in map (\\i ->
    let
      l = fromMaybe 0 (Array.index grid (i - 1))
      c = fromMaybe 0 (Array.index grid i)
      r = fromMaybe 0 (Array.index grid (i + 1))
      oob = fromMaybe 7 (Array.index grid (i + n))
    in bitmix (l + c + r + oob)
  ) (Array.range 0 (n - 1))

-- Parallel zipWith (heavy Int, heavy Number with IEEE-754 edges, Record) vs light zipWith
heavyZipInt :: Array Int -> Array Int -> Array Int
heavyZipInt xs ys = Array.zipWith (\\a b -> bitmix (a + b)) xs ys

heavyZipNum :: Array Number -> Array Number -> Array Number
heavyZipNum xs ys = Array.zipWith (\\a b -> if Number.isNaN a || a == 0.0 || not (Number.isFinite a) then a else f64Step (a + b)) xs ys

heavyZipRec :: Array { x :: Int } -> Array { y :: Int } -> Array { s :: Int }
heavyZipRec xs ys = Array.zipWith (\\a b -> { s: bitmix (a.x + b.y) }) xs ys

lightZipInt :: Array Int -> Array Int -> Array Int
lightZipInt xs ys = Array.zipWith (+) xs ys

-- Pure Control.Parallel parTraverse on Array & 2-way / 4-way Applicative fork-join
pureParTraverse :: Array Int -> Aff (Array Int)
pureParTraverse xs = parTraverse (\\x -> pure (bitmix x)) xs

pureForkJoin2 :: Int -> Int -> Aff Int
pureForkJoin2 a b = sequential (add <$> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range a (a + 1023))))) <*> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range b (b + 1023))))))

pureForkJoin4 :: Int -> Aff Int
pureForkJoin4 base =
  sequential (comb4
    <$> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range base (base + 511)))))
    <*> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range (base + 512) (base + 1023)))))
    <*> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range (base + 1024) (base + 1535)))))
    <*> parallel (pure (Array.foldl (+) 0 (map bitmix (Array.range (base + 1536) (base + 2047))))))
  where
  comb4 a b c d = a + b + c + d

-- Effectful Aff branch MUST NOT be rewritten to pure ParJoin2
effectfulForkJoin2 :: Int -> Aff Int
effectfulForkJoin2 x = sequential (add <$> parallel (liftEffect (pure (bitmix x))) <*> parallel (pure (bitmix (x + 1))))

f64BitTag :: Number -> String
f64BitTag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (0.0 - Number.infinity) = "-Inf"
  | x == 0.0 = if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  | otherwise = show x

main :: Effect Unit
main = launchAff_ do
  let asc = rangeMapAsc 0 4095
  let desc = rangeMapDesc 4095 0
  let single = rangeMapAsc (-7) (-7)
  let ridx = rangeMapIdx (-50) 4045
  let sten = rangeStencil (Array.range 0 4095)

  let xs = Array.range 0 4095
  let ys = Array.range 100 3099
  let zUnequal = heavyZipInt xs ys
  let zAlias = heavyZipInt xs xs
  let zLight = lightZipInt xs ys
  let edgeNums = Array.concat [ [ Number.nan, -0.0, 0.0, Number.infinity, 0.0 - Number.infinity ], map toNumber (Array.range 0 4095) ]
  let zNum = heavyZipNum edgeNums edgeNums
  let zRec = heavyZipRec (map (\\i -> { x: i }) xs) (map (\\i -> { y: i * 2 }) ys)

  pt <- pureParTraverse xs
  fj2 <- pureForkJoin2 0 1024
  fj4 <- pureForkJoin4 0
  eff2 <- effectfulForkJoin2 42

  liftEffect do
    log $ "asc=" <> show (Array.length asc) <> ":" <> show (Array.foldl (+) 0 asc)
    log $ "desc=" <> show (Array.length desc) <> ":" <> show (Array.foldl (+) 0 desc)
    log $ "single=" <> show (Array.length single) <> ":" <> show (fromMaybe 0 (Array.index single 0))
    log $ "ridx=" <> show (Array.length ridx) <> ":" <> show (Array.foldl (+) 0 ridx)
    log $ "sten=" <> show (Array.length sten) <> ":" <> show (Array.foldl (+) 0 sten)
    log $ "zUnequal=" <> show (Array.length zUnequal) <> ":" <> show (Array.foldl (+) 0 zUnequal)
    log $ "zAlias=" <> show (Array.length zAlias) <> ":" <> show (Array.foldl (+) 0 zAlias)
    log $ "zLight=" <> show (Array.length zLight) <> ":" <> show (Array.foldl (+) 0 zLight)
    log $ "zNumEdges=" <> f64BitTag (fromMaybe 9.0 (Array.index zNum 0))
      <> "," <> f64BitTag (fromMaybe 9.0 (Array.index zNum 1))
      <> "," <> f64BitTag (fromMaybe 9.0 (Array.index zNum 3))
      <> "," <> f64BitTag (fromMaybe 9.0 (Array.index zNum 4))
      <> "," <> show (fromMaybe 9.0 (Array.index zNum 4099))
    log $ "zRec=" <> show (Array.length zRec) <> ":" <> show (Array.foldl (\\acc r -> acc + r.s) 0 zRec)
    log $ "parTraverse=" <> show (Array.length pt) <> ":" <> show (Array.foldl (+) 0 pt)
    log $ "fj2=" <> show fj2
    log $ "fj4=" <> show fj4
    log $ "eff2=" <> show eff2
`;

const lightStableSource = `-- @dependencies: arrays console effect foldable-traversable prelude
module Main where

import Prelude
import Data.Array as Array
import Effect (Effect)
import Effect.Console (log)

main :: Effect Unit
main = do
  let xs = map (_ + 1) (Array.range 0 99)
  let ys = Array.zipWith (+) xs xs
  log $ show (Array.foldl (+) 0 ys)
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("Phase 12.1A gopurs: zero-alloc map(range), RO caps, zipWith, Control.Parallel, -race, and runtime pruning", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    GOPURS_GO_PACKAGES: "0",
  };

  // 1) Full Phase 12.1A matrix
  const srcPath = join(ws, "Phase12Par.purs");
  writeFileSync(srcPath, phase12Source);
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, env);

  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // Zero-alloc map (range): MUST emit ParForRanges and MUST NOT allocate Data_Array.Range
  for (const fn of [
    "Call_Main_rangeMapAsc",
    "Call_Main_rangeMapDesc",
    "Call_Main_rangeMapIdx",
    "Call_Main_rangeStencil",
  ]) {
    const body = fnSnippet(goCode, fn);
    assert.match(body, /ParForRanges\(/, `${fn} should emit ParForRanges`);
    assert.doesNotMatch(body, /Data_Array_range|Call_Data_Array_range/, `${fn} must not allocate Array.range`);
  }

  // Parallel zipWith vs light zipWith
  for (const fn of ["Call_Main_heavyZipInt", "Call_Main_heavyZipNum", "Call_Main_heavyZipRec"]) {
    const body = fnSnippet(goCode, fn);
    assert.match(body, /ParForRanges\(/, `${fn} should emit ParForRanges`);
  }
  assert.doesNotMatch(fnSnippet(goCode, "Call_Main_lightZipInt"), /ParForRanges\(/, "lightZipInt must stay sequential");

  // Pure Control.Parallel lowering vs effectful Aff untouched
  assert.match(
    fnSnippet(goCode, "Call_Main_pureParTraverse"),
    /ParAffThunk\(/,
    "pureParTraverse should use ParAffThunk",
  );
  assert.match(
    fnSnippet(goCode, "Call_Main_pureParTraverse"),
    /ParForRanges\(/,
    "pureParTraverse should parallelize array map",
  );
  assert.match(
    fnSnippet(goCode, "Call_Main_pureForkJoin2"),
    /ParJoin2Values\(/,
    "pureForkJoin2 should use ParJoin2Values",
  );
  assert.match(fnSnippet(goCode, "Call_Main_pureForkJoin4"), /ParJoinN\(/, "pureForkJoin4 should use ParJoinN");
  assert.doesNotMatch(
    fnSnippet(goCode, "Call_Main_effectfulForkJoin2"),
    /ParJoin2|ParJoinN|ParAffThunk/,
    "effectfulForkJoin2 must remain untouched on Effect.Aff",
  );

  // Build and run with Go race detector (-race): parallel vs GOPURS_NO_AUTO_PAR=1 bit-exact parity
  const binPath = join(fx.directory, "app");
  const goBuild = spawnSync("go", ["build", "-race", "-o", binPath, "./main"], {
    cwd: join(fx.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(goBuild.status, 0, `go build -race failed:\n${goBuild.stdout}\n${goBuild.stderr}`);

  const runSeq = spawnSync(binPath, [], {
    env: { ...env, GOPURS_NO_AUTO_PAR: "1" },
    encoding: "utf8",
  });
  assert.equal(runSeq.status, 0, `seq run failed:\n${runSeq.stderr}`);

  const runPar = spawnSync(binPath, [], {
    env: { ...env, GOPURS_ROUTE_TRACE: "1" },
    encoding: "utf8",
  });
  assert.equal(runPar.status, 0, `par run failed:\n${runPar.stderr}`);

  assert.equal(runPar.stdout, runSeq.stdout, "parallel output must match sequential output bit-for-bit");
  assert.match(runPar.stdout, /zNumEdges=NaN,-0\.0,\+Inf,-Inf,/);
  assert.match(runPar.stdout, /zUnequal=3000:/);
  assert.match(runPar.stderr, /\[gopurs-route\] map-range len=4096 min_len=\d+ -> cpu-par\(workers=\d+\)/);
  assert.match(runPar.stderr, /\[gopurs-route\] zipWith len=3000 min_len=\d+ -> cpu-par\(workers=\d+\)/);

  // 2) Light/Stable project: verify zero auto-par references in generated Go code
  const lightPath = join(ws, "LightStable.purs");
  writeFileSync(lightPath, lightStableSource);
  const fxLight = prepareFixture(root, ws, lightPath, 1, corePackages(root));
  emitTypedCorefn(root, fxLight.directory, env);

  const compileLight = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fxLight.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compileLight.status, 0, `gopurs light failed:\n${compileLight.stdout}\n${compileLight.stderr}`);

  const lightMainGo = readFileSync(join(fxLight.directory, "output/purescript/Main.go"), "utf8");
  assert.doesNotMatch(lightMainGo, /ParForRanges|ParJoin2|ParJoinN|ParAffThunk/);
});

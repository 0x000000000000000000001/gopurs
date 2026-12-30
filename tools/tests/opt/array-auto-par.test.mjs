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

const multiTypeSource = `-- @dependencies: arrays console effect foldable-traversable integers maybe newtype numbers partial prelude strings
-- @inline Main.lightMap never
-- @inline Main.lightFilter never
-- @inline Main.higherOrderMap never
-- @inline Main.partialMap never
-- @inline Main.nonAssocNumberFold never
-- @inline Main.nonAssocIntMulFold never
-- @inline Main.heavyIntMap never
-- @inline Main.heavyMapWithIndex never
-- @inline Main.heavyFilter never
-- @inline Main.heavyFoldAdd never
-- @inline Main.heavyFoldXor never
-- @inline Main.heavyNumberMap never
-- @inline Main.heavyBoolMap never
-- @inline Main.heavyStringMap never
-- @inline Main.heavyRecordMap never
-- @inline Main.heavyAdtMap never
-- @inline Main.heavyNewtypeMap never
-- @inline Main.nestedMatrixMap never
module Main where

import Prelude
import Data.Array as Array
import Data.FunctorWithIndex (mapWithIndex)
import Data.Int (toNumber)
import Data.Int.Bits ((.^.), (.&.), (.|.), zshr)
import Data.Maybe (Maybe(..))
import Data.Newtype (class Newtype, over, unwrap)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)
import Partial.Unsafe (unsafeCrashWith)

newtype Score = Score Int
derive instance Newtype Score _

data Shape
  = Circle Int
  | Rect Int Int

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

-- Light callbacks MUST NOT parallelize (0 bytes diff on light/Stable paths)
lightMap :: Array Int -> Array Int
lightMap xs = map (_ + 1) xs

lightFilter :: Array Int -> Array Int
lightFilter xs = Array.filter (\\x -> (x \`mod\` 2) == 0) xs

-- Unknown higher-order callback MUST NOT parallelize
higherOrderMap :: (Int -> Int) -> Array Int -> Array Int
higherOrderMap f xs = map (\\x -> f x) xs

-- Partial / crashing callback MUST NOT parallelize
partialMap :: Array Int -> Array Int
partialMap xs = map (\\x -> if x < 0 then unsafeCrashWith "neg" else bitmix x) xs

-- Non-associative Number fold MUST NOT parallelize
nonAssocNumberFold :: Array Number -> Number
nonAssocNumberFold xs = Array.foldl (\\acc x -> acc + f64Step x - f64Step x + x) 0.0 xs

-- Int multiplication fold MUST NOT parallelize (JS float64 rounding before ToInt32)
nonAssocIntMulFold :: Array Int -> Int
nonAssocIntMulFold xs = Array.foldl (\\acc x -> acc * (bitmix x .|. 1)) 1 xs

-- Heavy pure multi-type operations that SHOULD parallelize
heavyIntMap :: Array Int -> Array Int
heavyIntMap xs = map bitmix xs

heavyMapWithIndex :: Array Int -> Array Int
heavyMapWithIndex xs = mapWithIndex (\\i x -> bitmix (x + i)) xs

heavyFilter :: Array Int -> Array Int
heavyFilter xs = Array.filter (\\x -> (bitmix x .&. 3) == 0) xs

heavyFoldAdd :: Array Int -> Int
heavyFoldAdd xs = Array.foldl (\\acc x -> acc + bitmix x) 12345 xs

heavyFoldXor :: Array Int -> Int
heavyFoldXor xs = Array.foldl (\\acc x -> acc .^. bitmix x) 777 xs

heavyNumberMap :: Array Number -> Array Number
heavyNumberMap xs = map f64Step xs

heavyBoolMap :: Array Int -> Array Boolean
heavyBoolMap xs = map (\\x -> (bitmix x .&. 1) == 0) xs

heavyStringMap :: Array Int -> Array String
heavyStringMap xs = map (\\x -> show (bitmix x)) xs

heavyRecordMap :: Array { a :: Int, b :: Int } -> Array { a :: Int, b :: Int }
heavyRecordMap xs = map (\\r -> { a: bitmix r.a, b: bitmix (r.a + r.b) }) xs

heavyAdtMap :: Array Shape -> Array Int
heavyAdtMap xs = map (\\s -> case s of
  Circle r -> bitmix r
  Rect w h -> bitmix (w + h)) xs

heavyNewtypeMap :: Array Score -> Array Score
heavyNewtypeMap xs = map (over Score bitmix) xs

nestedMatrixMap :: Array (Array Int) -> Array (Array Int)
nestedMatrixMap xss = map (\\row -> map bitmix row) xss

f64BitTag :: Number -> String
f64BitTag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (0.0 - Number.infinity) = "-Inf"
  | x == 0.0 = if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  | otherwise = show x

main :: Effect Unit
main = do
  let small = Array.range 0 99
  let big = Array.range 0 4095
  let edgeInts = Array.concat [ [ 2147483647, -2147483648, -1, 0, 1 ], big ]

  -- Light + rejected witnesses
  log $ "lightMap=" <> show (Array.foldl (+) 0 (lightMap big))
  log $ "lightFilter=" <> show (Array.length (lightFilter big))
  log $ "higherOrder=" <> show (Array.foldl (+) 0 (higherOrderMap bitmix small))
  log $ "partialSafe=" <> show (Array.foldl (+) 0 (partialMap small))

  -- Non-associative IEEE-754 fold witness: [1e16, 1.0 x 4000, -1e16] -> 0.0 left-to-right
  let nonAssocArr = Array.concat [ [ 1.0e16 ], Array.replicate 4000 1.0, [ -1.0e16 ] ]
  log $ "nonAssocNum=" <> show (nonAssocNumberFold nonAssocArr)
  log $ "nonAssocMul=" <> show (nonAssocIntMulFold (Array.take 32 edgeInts))

  -- Small (stays 1core) vs Big (dispatches to cpu-par)
  log $ "smallMap=" <> show (Array.foldl (+) 0 (heavyIntMap small))
  log $ "bigMap=" <> show (Array.foldl (+) 0 (heavyIntMap edgeInts))
  log $ "bigMapIdx=" <> show (Array.foldl (+) 0 (heavyMapWithIndex big))
  let filt = heavyFilter big
  log $ "bigFilter=" <> show (Array.length filt) <> ":" <> show (Array.foldl (\\a x -> a * 31 + x) 0 filt)
  log $ "bigFoldAdd=" <> show (heavyFoldAdd edgeInts)
  log $ "bigFoldXor=" <> show (heavyFoldXor edgeInts)

  -- IEEE-754 Number edge cases (NaN, -0.0, +Inf, -Inf) preserved under parallel map
  let edgeNums = Array.concat [ [ Number.nan, -0.0, 0.0, Number.infinity, 0.0 - Number.infinity ], map toNumber big ]
  let mappedNums = heavyNumberMap edgeNums
  let negZeroPreserved = map (\\x -> if Number.isNaN x || x == 0.0 || not (Number.isFinite x) then x else f64Step x) edgeNums
  log $ "numEdge0=" <> f64BitTag (Array.index mappedNums 0 # maybeZero)
  log $ "numEdge1=" <> f64BitTag (Array.index negZeroPreserved 1 # maybeZero)
  log $ "numEdge3=" <> f64BitTag (Array.index negZeroPreserved 3 # maybeZero)
  log $ "numEdge4=" <> f64BitTag (Array.index negZeroPreserved 4 # maybeZero)
  log $ "numInfSub=" <> f64BitTag (Array.index mappedNums 3 # maybeZero)
  log $ "numLast=" <> show (Array.index mappedNums 4100 # maybeZero)

  -- Boolean, String, Record, ADT, Newtype, Nested
  log $ "boolTrue=" <> show (Array.length (Array.filter identity (heavyBoolMap big)))
  let strs = heavyStringMap big
  log $ "strCheck=" <> show (Array.length strs) <> ":" <> (Array.index strs 1234 # maybeEmpty)
  let recs = heavyRecordMap (map (\\i -> { a: i, b: i * 3 }) big)
  log $ "recSum=" <> show (Array.foldl (\\acc r -> acc + r.a + r.b) 0 recs)
  let adts = heavyAdtMap (map (\\i -> if (i .&. 1) == 0 then Circle i else Rect i (i + 1)) big)
  log $ "adtSum=" <> show (Array.foldl (+) 0 adts)
  let scores = heavyNewtypeMap (map Score big)
  log $ "newtypeSum=" <> show (Array.foldl (\\acc s -> acc + unwrap s) 0 scores)
  let mat = nestedMatrixMap (map (\\r -> Array.range (r * 8) (r * 8 + 7)) (Array.range 0 511))
  log $ "nestedSum=" <> show (Array.foldl (\\acc row -> acc + Array.foldl (+) 0 row) 0 mat)
  where
  maybeZero = case _ of
    Nothing -> 999.0
    Just v -> v
  maybeEmpty = case _ of
    Nothing -> ""
    Just v -> v
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("gopurs AutoPar: multi-type parity, IEEE-754 invariants, safety rejections, and -race", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const srcPath = join(ws, "AutoParMultiType.purs");
  writeFileSync(srcPath, multiTypeSource);
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    GOPURS_GO_PACKAGES: "0",
  };
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, env);

  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // Safety rejections MUST stay strictly sequential
  for (const seqFn of [
    "Call_Main_lightMap",
    "Call_Main_lightFilter",
    "Call_Main_higherOrderMap",
    "Call_Main_partialMap",
    "Call_Main_nonAssocNumberFold",
    "Call_Main_nonAssocIntMulFold",
  ]) {
    const body = fnSnippet(goCode, seqFn);
    assert.equal(
      /ParForRanges|ParFilterChunks|ParFoldInt64/.test(body),
      false,
      `${seqFn} must stay strictly sequential`,
    );
  }

  // Heavy pure multi-type operations MUST emit parallel helpers
  for (const parFn of [
    "Call_Main_heavyIntMap",
    "Call_Main_heavyMapWithIndex",
    "Call_Main_heavyFilter",
    "Call_Main_heavyFoldAdd",
    "Call_Main_heavyFoldXor",
    "Call_Main_heavyNumberMap",
    "Call_Main_heavyBoolMap",
    "Call_Main_heavyStringMap",
    "Call_Main_heavyRecordMap",
    "Call_Main_heavyAdtMap",
    "Call_Main_heavyNewtypeMap",
    "Call_Main_nestedMatrixMap",
  ]) {
    const body = fnSnippet(goCode, parFn);
    assert.equal(
      /ParForRanges|ParFilterChunks|ParFoldInt64/.test(body),
      true,
      `${parFn} should emit adaptive parallel routing`,
    );
  }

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

  // 100% bit-exact parity across ALL types, edge cases, and orderings
  assert.equal(runPar.stdout, runSeq.stdout, "parallel output must match sequential output bit-for-bit");

  // Explicit semantic assertions
  assert.match(runPar.stdout, /nonAssocNum=0\.0\n/);
  assert.match(runPar.stdout, /numEdge0=NaN\n/);
  assert.match(runPar.stdout, /numEdge1=-0\.0\n/);
  assert.match(runPar.stdout, /numEdge3=\+Inf\n/);
  assert.match(runPar.stdout, /numEdge4=-Inf\n/);
  assert.match(runPar.stdout, /numInfSub=NaN\n/);

  // Adaptive routing confirms small arrays take the inline 1-core fast path without entering ParForRanges,
  // medium folds under min_len fall back to 1core at runtime, and large arrays dispatch to cpu-par
  assert.match(fnSnippet(goCode, "Call_Main_heavyIntMap"), /if \(len\([^)]+\)\) >= \(\d+\) \{[\s\S]*ParForRanges/);
  assert.doesNotMatch(runPar.stderr, /\[gopurs-route\] map len=100\b/);
  assert.match(runPar.stderr, /\[gopurs-route\] foldl-add len=512 min_len=\d+ -> 1core/);
  assert.match(runPar.stderr, /\[gopurs-route\] map len=4101 min_len=\d+ -> cpu-par\(workers=\d+\)/);
  assert.match(runPar.stderr, /\[gopurs-route\] filter len=4096 min_len=\d+ -> cpu-par\(workers=\d+\)/);
  assert.match(runPar.stderr, /\[gopurs-route\] foldl-add len=4101 min_len=\d+ -> cpu-par\(workers=\d+\)/);
  assert.match(runPar.stderr, /\[gopurs-route\] foldl-xor len=4101 min_len=\d+ -> cpu-par\(workers=\d+\)/);
});

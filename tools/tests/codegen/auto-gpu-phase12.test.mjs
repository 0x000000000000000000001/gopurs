import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const compilerBundle = process.env.GOPURS_TEST_BUNDLE || join(root, "bin/gopurs.js");
const gpuBridgeDylib = resolve(root, "../gpu-bridge/target/release/libgopurs_gpu.dylib");

const gpuTestSource = `-- @dependencies: arrays console effect foldable-traversable integers maybe numbers prelude strings
-- @inline Main.gpuRangeInt never
-- @inline Main.gpuRangeRec never
-- @inline Main.gpuRangeCap never
-- @inline Main.gpuFoldRec never
-- @inline Main.cpuOnlyNumberMap never
-- @inline Main.lightIntMap never
module Main where

import Prelude
import Data.Array as Array
import Data.FunctorWithIndex (mapWithIndex)
import Data.Int (toNumber)
import Data.Int.Bits ((.^.), (.&.), zshr)
import Data.Maybe (fromMaybe)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)

mixStep :: Int -> Int
mixStep x0 = go 20 x0
  where
  go :: Int -> Int -> Int
  go 0 x = x
  go n x =
    let
      a = x .^. (zshr x 16)
      b = (a .&. 65535) * 4093 + (zshr a 16) * 257
      c = b .^. (zshr b 13)
    in
      go (n - 1) c

-- 1) map (range) returning scalar Int (with scalar capture)
gpuRangeInt :: Int -> Int -> Array Int
gpuRangeInt seed n = map (\\i -> mixStep (i + seed)) (Array.range 0 (n - 1))

-- 2) map (range) returning flat Int Record
gpuRangeRec :: Int -> Int -> Array { a :: Int, b :: Int }
gpuRangeRec seed n = map (\\i -> let h = mixStep (i + seed) in { a: h, b: mixStep (h + 1) }) (Array.range 0 (n - 1))

-- 3) map (range) with read-only Array Int capture + OOB indexing
gpuRangeCap :: Array Int -> Array Int
gpuRangeCap grid =
  let n = Array.length grid
  in map (\\i ->
    let
      l = fromMaybe 0 (Array.index grid (i - 1))
      c = fromMaybe 0 (Array.index grid i)
      r = fromMaybe 0 (Array.index grid (i + 1))
    in mixStep (l + c + r)
  ) (Array.range 0 (n - 1))

-- 4) foldl (range) returning flat Int Record (associative Int addition)
gpuFoldRec :: Int -> Int -> { s0 :: Int, s1 :: Int }
gpuFoldRec seed n =
  Array.foldl
    (\\acc i ->
      let h = mixStep (i + seed)
      in { s0: acc.s0 + h, s1: acc.s1 + (h .^. seed) })
    { s0: 0, s1: 0 }
    (Array.range 0 (n - 1))

-- 5) Heavy Float64 Number map MUST NEVER emit GPU calls (IEEE-754 exact on CPU)
cpuOnlyNumberMap :: Array Number -> Array Number
cpuOnlyNumberMap xs = map (\\x -> if Number.isNaN x || x == 0.0 || not (Number.isFinite x) then x else go 24 x) xs
  where
  go 0 v = v
  go k v = go (k - 1) (v * 1.0001 + 0.25 - v * 0.00005)

-- 6) Light Int map MUST NEVER emit GPU calls
lightIntMap :: Array Int -> Array Int
lightIntMap xs = map (_ + 1) xs

f64Tag :: Number -> String
f64Tag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (0.0 - Number.infinity) = "-Inf"
  | x == 0.0 = if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  | otherwise = show x

main :: Effect Unit
main = do
  let n = 65536
  let rInt = gpuRangeInt 17 n
  let rRec = gpuRangeRec 31 n
  let rCap = gpuRangeCap rInt
  let fRec = gpuFoldRec 42 n
  let nums = Array.concat [ [ Number.nan, -0.0, 0.0, Number.infinity, 0.0 - Number.infinity ], map toNumber (Array.range 0 2047) ]
  let rNum = cpuOnlyNumberMap nums
  let rLight = lightIntMap rInt

  log $ "rInt=" <> show (Array.foldl (+) 0 rInt)
  log $ "rRec=" <> show (Array.foldl (\\acc r -> acc + r.a + r.b) 0 rRec)
  log $ "rCap=" <> show (Array.foldl (+) 0 rCap)
  log $ "fRec=" <> show fRec.s0 <> ":" <> show fRec.s1
  log $ "rNum=" <> f64Tag (fromMaybe 9.0 (Array.index rNum 0))
    <> "," <> f64Tag (fromMaybe 9.0 (Array.index rNum 1))
    <> "," <> f64Tag (fromMaybe 9.0 (Array.index rNum 3))
    <> "," <> f64Tag (fromMaybe 9.0 (Array.index rNum 4))
    <> "," <> show (fromMaybe 9.0 (Array.index rNum 2050))
  log $ "rLight=" <> show (Array.foldl (+) 0 rLight)
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("Phase 12.1B gopurs: zero-CGo Tier-3 GPU WGSL codegen, live Metal parity, --no-gpu zero-leak, and silent fallback", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    CGO_ENABLED: "0",
    GOPURS_GO_PACKAGES: "0",
  };
  const srcPath = join(ws, "Phase12Gpu.purs");
  writeFileSync(srcPath, gpuTestSource);

  // 1) Default 3-tier build
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, env);
  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");
  assert.match(fnSnippet(goCode, "Call_Main_gpuRangeInt"), /GpuTryMapRangeI64\(/);
  assert.match(fnSnippet(goCode, "Call_Main_gpuRangeRec"), /GpuTryMapRangeWords\(/);
  assert.match(fnSnippet(goCode, "Call_Main_gpuRangeCap"), /GpuTryMapRangeI64\(/);
  assert.match(fnSnippet(goCode, "Call_Main_gpuFoldRec"), /GpuTryFoldRange\(/);
  assert.doesNotMatch(fnSnippet(goCode, "Call_Main_cpuOnlyNumberMap"), /GpuTry/);
  assert.doesNotMatch(fnSnippet(goCode, "Call_Main_lightIntMap"), /GpuTry/);
  assert.equal(existsSync(join(fx.directory, "output/gopurs_runtime/gpu_darwin.go")), true);

  // Build pure zero-CGo binary + verify Linux cross-compile stub builds cleanly
  const binPath = join(fx.directory, "app_gpu");
  const goBuild = spawnSync("go", ["build", "-o", binPath, "./main"], {
    cwd: join(fx.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(goBuild.status, 0, `CGO_ENABLED=0 go build failed:\n${goBuild.stdout}\n${goBuild.stderr}`);

  const linuxCheck = spawnSync("go", ["build", "-o", join(fx.directory, "app_linux"), "./main"], {
    cwd: join(fx.directory, "output"),
    env: { ...env, GOOS: "linux", GOARCH: "amd64", CGO_ENABLED: "0" },
    encoding: "utf8",
  });
  assert.equal(linuxCheck.status, 0, `linux/amd64 CGO_ENABLED=0 cross-build failed:\n${linuxCheck.stderr}`);

  // Run 1c vs 14c vs missing-dylib fallback vs live Metal GPU
  const run1c = spawnSync(binPath, [], {
    env: { ...env, GOPURS_NO_AUTO_PAR: "1", GOPURS_NO_GPU: "1" },
    encoding: "utf8",
  });
  assert.equal(run1c.status, 0, run1c.stderr);

  const run14c = spawnSync(binPath, [], {
    env: { ...env, GOPURS_NO_GPU: "1" },
    encoding: "utf8",
  });
  assert.equal(run14c.status, 0, run14c.stderr);
  assert.equal(run14c.stdout, run1c.stdout, "14c CPU must match 1c bit-for-bit");

  const runMissing = spawnSync(binPath, [], {
    env: { ...env, GOPURS_GPU_LIB: "/nonexistent/libgopurs_gpu.dylib" },
    encoding: "utf8",
  });
  assert.equal(runMissing.status, 0, runMissing.stderr);
  assert.equal(runMissing.stdout, run1c.stdout, "missing dylib must silently fall back with bit-exact parity");

  if (process.platform === "darwin" && process.arch === "arm64" && existsSync(gpuBridgeDylib)) {
    const runGpu = spawnSync(binPath, [], {
      env: { ...env, GOPURS_GPU_LIB: gpuBridgeDylib, GOPURS_ROUTE_TRACE: "1" },
      encoding: "utf8",
    });
    assert.equal(runGpu.status, 0, `live Metal GPU run failed:\n${runGpu.stderr}`);
    assert.equal(runGpu.stdout, run1c.stdout, "Metal GPU output must match 1c bit-for-bit");
    assert.match(runGpu.stdout, /rNum=NaN,-0\.0,\+Inf,-Inf,/);
    assert.match(runGpu.stderr, /\[gopurs-route\] tier=gpu-wgsl op=map-range/);
    assert.match(runGpu.stderr, /\[gopurs-route\] tier=gpu-wgsl op=foldl-range/);
  }

  // 2) --no-gpu flag emits 0 GpuTry calls and 0 gpu_*.{go,s} companion files
  const fxNoGpu = prepareFixture(root, ws, srcPath, 1, corePackages(root));
  emitTypedCorefn(root, fxNoGpu.directory, env);
  const compileNoGpu = spawnSync("node", [compilerBundle, "--main", "Main", "--no-gpu"], {
    cwd: fxNoGpu.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compileNoGpu.status, 0, `gopurs --no-gpu failed:\n${compileNoGpu.stderr}`);
  const noGpuCode = readFileSync(join(fxNoGpu.directory, "output/purescript/Main.go"), "utf8");
  assert.doesNotMatch(noGpuCode, /GpuTry/);
  assert.equal(existsSync(join(fxNoGpu.directory, "output/gopurs_runtime/gpu_darwin.go")), false);
  assert.equal(existsSync(join(fxNoGpu.directory, "output/gopurs_runtime/gpu_stub.go")), false);
});

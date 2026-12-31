import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));

function goFiles(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    if (entry.name.startsWith(".")) return [];
    const full = join(directory, entry.name);
    if (entry.isDirectory()) return goFiles(full);
    return entry.name.endsWith(".go") ? [full] : [];
  });
}

function allGoSource(directory) {
  return goFiles(directory)
    .sort()
    .map((p) => readFileSync(p, "utf8"))
    .join("\n");
}

function hashGoTree(directory) {
  const files = {};
  const visit = (cur, prefix = "") => {
    for (const entry of readdirSync(cur, { withFileTypes: true })) {
      if (entry.name.startsWith(".")) continue;
      const full = join(cur, entry.name);
      const rel = prefix + entry.name;
      if (entry.isDirectory()) visit(full, rel + "/");
      else if (rel.endsWith(".go") || rel.endsWith(".s")) {
        files[rel] = createHash("sha256").update(readFileSync(full)).digest("hex");
      }
    }
  };
  visit(directory);
  return files;
}

const promoLibSource = `module PromoLib (inlineGate, inlinedHelper) where

import Prelude

-- Private recursive helper not exported by PromoLib.
-- PBO inlining of inlineGate exposes a direct cross-module call to privateRec,
-- which Post-PBO Purlog.Demand must keep and promote across Go packages.
privateRec :: Int -> Int -> Int
privateRec n acc =
  if n <= 0 then acc
  else privateRec (n - 1) (acc + n)

inlineGate :: Int -> Int
inlineGate n = privateRec n 0

-- Small exported helper fully inlined across modules by PBO and pruned post-PBO.
inlinedHelper :: Int -> Int
inlinedHelper x = x * 3 + 7
`;

const wakeLibSource = `module WakeLib (condGate, dormantRec) where

import Prelude

fastInlined :: Int -> Int
fastInlined x = x * 2 + 1

-- Non-inlined top-level recursive helper that starts reachable pre-PBO (via condGate)
-- but becomes dead post-PBO when condGate is called with false, then wakes up
-- when Main is edited to pass true.
dormantRec :: Int -> Int -> Int
dormantRec k acc =
  if k <= 0 then acc
  else dormantRec (k - 1) (acc + k * k)

condGate :: Boolean -> Int -> Int
condGate flag n =
  if flag then dormantRec n 0 else fastInlined n
`;

const typesLibSource = `module TypesLib
  ( Tag(..)
  , Wrapped(..)
  , describeTag
  , unwrapAdd
  , fmtRecord
  , classifyNum
  , flipBool
  ) where

import Prelude

data Tag
  = EmptyTag
  | PairTag Int String

newtype Wrapped = Wrapped Int

describeTag :: Tag -> String
describeTag = case _ of
  EmptyTag -> "empty"
  PairTag n s -> s <> ":" <> show n

unwrapAdd :: Wrapped -> Int -> Int
unwrapAdd (Wrapped a) b = a + b

fmtRecord :: { label :: String, count :: Int, ok :: Boolean } -> String
fmtRecord r = r.label <> "/" <> show r.count <> "/" <> (if r.ok then "T" else "F")

classifyNum :: Number -> String
classifyNum x =
  if x /= x then "NaN"
  else if x == 0.0 then
    if (1.0 / x) < 0.0 then "-0.0" else "+0.0"
  else if (x / x) /= (x / x) then
    if x < 0.0 then "-Inf" else "+Inf"
  else show x

flipBool :: Boolean -> Boolean
flipBool b = not b
`;

const makeMainSource = (wakeFlag) => `module Main where

import Prelude
import Effect (Effect)
import Effect.Console (log)
import PromoLib (inlineGate, inlinedHelper)
import WakeLib (condGate)
import TypesLib (Tag(..), Wrapped(..), classifyNum, describeTag, flipBool, fmtRecord, unwrapAdd)

main :: Effect Unit
main = do
  let promoVal = inlineGate 10
  let inlVal = inlinedHelper 5
  let wakeVal = condGate ${wakeFlag ? "true" : "false"} 6
  let nNan = 0.0 / 0.0
  let nNegZero = -0.0
  let nPosZero = 0.0
  let nPosInf = 1.0 / 0.0
  let nNegInf = -1.0 / 0.0
  let nFin = 3.25
  let t0 = describeTag EmptyTag
  let t1 = describeTag (PairTag 42 "hi-é")
  let wv = unwrapAdd (Wrapped 19) 23
  let rv = fmtRecord { label: "rec", count: promoVal, ok: flipBool false }
  log ("promo=" <> show promoVal <> " inl=" <> show inlVal <> " wake=" <> show wakeVal)
  log ("nums=" <> classifyNum nNan <> "," <> classifyNum nNegZero <> "," <> classifyNum nPosZero <> "," <> classifyNum nPosInf <> "," <> classifyNum nNegInf <> "," <> classifyNum nFin)
  log ("types=" <> t0 <> "|" <> t1 <> "|" <> show wv <> "|" <> rv)
`;

const expectedOutput = (wakeFlag) =>
  [
    `promo=55 inl=22 wake=${wakeFlag ? 91 : 13}`,
    "nums=NaN,-0.0,+0.0,+Inf,-Inf,3.25",
    "types=empty|hi-é:42|42|rec/55/T",
  ].join("\n");

const modes = [
  { name: "js", GOPURS_JS: "1", jobs: "1", pipeline: "0" },
  { name: "js-parallel", GOPURS_JS: "1", jobs: "2", pipeline: "1" },
  { name: "native-parallel", GOPURS_JS: "0", jobs: "2", pipeline: "1" },
].filter((m) => !process.env.GOPURS_TEST_MODES || process.env.GOPURS_TEST_MODES.split(",").includes(m.name));

test("Post-PBO Purlog.Demand prunes inlined bindings, promotes privates, preserves multi-type semantics, and wakes cached modules soundly", async (t) => {
  const workspace = createWorkspace();
  let allPassed = false;
  t.after(() => {
    if (allPassed && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1") {
      rmSync(workspace, { recursive: true, force: true });
    }
  });

  const srcSeed = join(workspace, "seed-src");
  mkdirSync(srcSeed, { recursive: true });
  writeFileSync(join(srcSeed, "Main.purs"), makeMainSource(false));
  const referenceTrees = new Map();

  for (const [modeIdx, mode] of modes.entries()) {
    for (const goPackages of [0, 1]) {
      const subName = `${mode.name}-packages-${goPackages}`;
      await t.test(subName, () => {
        const fixture = prepareFixture(
          root,
          workspace,
          join(srcSeed, "Main.purs"),
          modeIdx * 2 + goPackages,
          corePackages(root),
        );
        const dir = fixture.directory;
        const output = join(dir, "output");
        writeFileSync(join(dir, "src/PromoLib.purs"), promoLibSource);
        writeFileSync(join(dir, "src/WakeLib.purs"), wakeLibSource);
        writeFileSync(join(dir, "src/TypesLib.purs"), typesLibSource);
        writeFileSync(join(dir, "src/Main.purs"), makeMainSource(false));

        const env = {
          ...process.env,
          GOWORK: "off",
          GOMAXPROCS: "2",
          GOPURS_JS: mode.GOPURS_JS,
          GOPURS_RUST: "0",
          GOPURS_DAEMON: "0",
          GOPURS_RESIDENT: "0",
          GOPURS_BUILD_MANIFEST: "1",
          GOPURS_GO_PACKAGES: String(goPackages),
          GOPURS_PREPARE_JOBS: mode.jobs,
          GOPURS_PBO_JOBS: mode.jobs,
          GOPURS_EMIT_JOBS: mode.jobs,
          GOPURS_PIPELINE: mode.pipeline,
          GOPURS_VERBOSE: "1",
          PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
        };
        for (const k of [
          "GOPURS_ALLOC_PROFILE",
          "GOPURS_FORCE_BUILD",
          "GOPURS_COMPILER_SNAPSHOT",
          "GOPURS_NO_POST_PBO_DEMAND",
          "PPROF",
        ]) {
          delete env[k];
        }

        const compiler = process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs");
        const runCompiler = (args, extraEnv = {}) => {
          const res = spawnSync(compiler, args, {
            cwd: dir,
            env: { ...env, ...extraEnv },
            encoding: "utf8",
            timeout: 180000,
            maxBuffer: 32 * 1024 * 1024,
          });
          assert.ifError(res.error);
          assert.equal(res.status, 0, `${res.stdout}\n${res.stderr}`);
          return res;
        };
        const buildAndRun = (binName) => {
          const bin = join(workspace, `${subName}-${binName}`);
          const b = spawnSync("go", ["build", "-trimpath", "-o", bin, "./Main/main/main.go"], {
            cwd: output,
            env,
            encoding: "utf8",
            timeout: 180000,
          });
          assert.ifError(b.error);
          assert.equal(b.status, 0, `${b.stdout}\n${b.stderr}`);
          const r = spawnSync(bin, [], { cwd: output, env, encoding: "utf8", timeout: 30000 });
          assert.ifError(r.error);
          assert.equal(r.status, 0, `${r.stdout}\n${r.stderr}`);
          return r.stdout.trim();
        };

        // Compile frontend TAST once for Step 1 (wakeFlag = false).
        emitTypedCorefn(root, dir, env, { fetch: true });

        // 1A. Baseline with GOPURS_NO_POST_PBO_DEMAND=1 preserves PBO-inlined helpers and dormantRec.
        const disabled = runCompiler(["--release", "--main", "Main"], { GOPURS_NO_POST_PBO_DEMAND: "1" });
        assert.doesNotMatch(disabled.stderr, /purlog post-pbo demand:/);
        if (goPackages === 0) {
          const disabledGo = allGoSource(output);
          assert.match(disabledGo, /PromoLib_inlinedHelper\b/, "kill-switch preserves inlined helper");
          assert.match(disabledGo, /WakeLib_dormantRec\b/, "kill-switch preserves dormant recursive helper");
        }
        assert.equal(buildAndRun("disabled"), expectedOutput(false));

        // 1B. Release with Post-PBO ON prunes cross-module inlined helpers and dormantRec,
        //     promotes privateRec across Go packages, and preserves exact multi-type execution.
        const step1 = runCompiler(["--release", "--main", "Main"]);
        const demandMatch = step1.stderr.match(/\[gopurs\] purlog post-pbo demand: live=(\d+)\/(\d+) dead=(\d+)/);
        assert(demandMatch, `expected post-pbo demand summary in stderr:\n${step1.stderr}`);
        assert(Number(demandMatch[3]) > 0, `expected dead > 0 post-pbo declarations, got: ${demandMatch[0]}`);
        const step1Go = allGoSource(output);
        assert.doesNotMatch(step1Go, /func (?:Call|Get)_PromoLib_inlinedHelper\b/, "inlined helper pruned post-PBO");
        assert.doesNotMatch(step1Go, /func (?:Call|Get)_PromoLib_inlineGate\b/, "inlined gate pruned post-PBO");
        assert.doesNotMatch(step1Go, /func (?:Call|Get)_WakeLib_dormantRec\b/, "dormantRec pruned post-PBO in Step 1");
        assert.match(step1Go, /Call_PromoLib_privateRec\b/, "promoted private binding retained and emitted");
        assert.equal(buildAndRun("step1"), expectedOutput(false));
        const step1Tree = hashGoTree(output);
        const step1Key = `step1-pkg-${goPackages}`;
        if (referenceTrees.has(step1Key)) {
          assert.deepEqual(step1Tree, referenceTrees.get(step1Key), `${subName}: step1 JS vs native parity`);
        } else {
          referenceTrees.set(step1Key, step1Tree);
        }

        // 2. Incremental wake-up on the SAME output dir: edit ONLY Main.purs (false -> true).
        writeFileSync(join(dir, "src/Main.purs"), makeMainSource(true));
        emitTypedCorefn(root, dir, env, { fetch: false });
        const step2 = runCompiler(["--release", "--main", "Main"]);
        assert.match(step2.stderr, /\[gopurs\] purlog post-pbo wakeup:/, "cached WakeLib woke up on demand growth");
        const step2Go = allGoSource(output);
        assert.match(step2Go, /WakeLib_dormantRec\b/, "woken dormantRec is emitted in Step 2");
        assert.equal(buildAndRun("step2"), expectedOutput(true));
        const step2Tree = hashGoTree(output);
        const step2Key = `step2-pkg-${goPackages}`;
        if (referenceTrees.has(step2Key)) {
          assert.deepEqual(step2Tree, referenceTrees.get(step2Key), `${subName}: step2 JS vs native parity`);
        } else {
          referenceTrees.set(step2Key, step2Tree);
        }

        // 3. No-op rebuild hits whole-build cache with zero optimization or emission.
        const step3 = runCompiler(["--release", "--main", "Main"]);
        assert.match(step3.stderr, /cache hit:.*0 modules optimized\/emitted/);

        // 4. Clean --force rebuild produces byte-identical Go output to incremental wake-up.
        runCompiler(["--release", "--main", "Main", "--force"]);
        assert.deepEqual(step2Tree, hashGoTree(output), "incremental wake-up Go output matches clean --force build");
        assert.equal(buildAndRun("step2-force"), expectedOutput(true));

        // 5. --dev profile never runs Post-PBO demand.
        const devRes = runCompiler(["--dev", "--main", "Main"]);
        assert.doesNotMatch(devRes.stderr, /purlog post-pbo demand:/);
        assert.equal(buildAndRun("dev"), expectedOutput(true));
      });
    }
  }
  allPassed = true;
});

test("Post-PBO incremental shared-utility literal edit preserves early cutoff, lazy fallback, and phantom-row materialization parity", async (t) => {
  const workspace = createWorkspace();
  let allPassed = false;
  t.after(() => {
    if (allPassed && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1") {
      rmSync(workspace, { recursive: true, force: true });
    }
  });

  const makeSharedUtil = (tag, extraArity = false) => `module SharedUtil (formatTag, unusedTag) where

import Prelude

-- Recursive body prevents cross-module PBO inlining so editing the string
-- literal keeps 1.json/2.json unchanged and exercises stubbedDynamic early cutoff.
repeatSep :: Int -> String -> String -> String
repeatSep n acc s =
  if n <= 0 then acc
  else repeatSep (n - 1) (acc <> s) s

formatTag :: String -> Int -> String
formatTag label n =
  repeatSep n "" (${extraArity ? `label <> ":" <> ` : ""}"${tag}") <> ":" <> label <> ":" <> show n

unusedTag :: String -> String
unusedTag s = "dead:" <> s
`;

  const phantomCacheSource = `module PhantomCache (FakeRun(..), class CacheRow, runCache, runWith, unwrapRun, readCache) where

import Prelude
import SharedUtil (formatTag)

newtype FakeRun (r :: Row Type) a = FakeRun a

class CacheRow (r :: Row Type) where
  runCache :: FakeRun r Int -> Int

instance cacheRowStd :: CacheRow ( cache :: Int, trace :: String ) where
  runCache (FakeRun n) = n + 100

unwrapRun :: FakeRun ( cache :: Int, trace :: String ) Int -> Int
unwrapRun (FakeRun n) = n * 2

runWith :: forall r a. (FakeRun r a -> Int) -> FakeRun r a -> Int
runWith f x = f x

readCache :: forall r. CacheRow r => FakeRun r Int -> String
readCache x = formatTag "cache" 2 <> "=" <> show (runCache x)
`;

  const readerASource = `module ReaderA (renderA) where

import Prelude
import SharedUtil (formatTag)
import TypesLib (Tag(..), Wrapped(..), describeTag, unwrapAdd)

renderA :: Int -> String
renderA n = formatTag "A" 2 <> "|" <> describeTag (PairTag (unwrapAdd (Wrapped n) 5) "ok")
`;

  const readerBSource = `module ReaderB (renderB) where

import Prelude
import SharedUtil (formatTag)
import PhantomCache (FakeRun(..), readCache, runWith, unwrapRun)
import TypesLib (classifyNum, flipBool, fmtRecord)

cacheInput :: FakeRun ( cache :: Int, trace :: String ) Int
cacheInput = FakeRun 11

renderB :: String
renderB =
  formatTag "B" 1
    <> "|" <> readCache cacheInput
    <> "|" <> show (runWith unwrapRun cacheInput)
    <> "|" <> classifyNum (-0.0)
    <> "|" <> fmtRecord { label: "r", count: 3, ok: flipBool false }
`;

  const tier2ASource = `module Tier2A (wrapA) where

import Prelude
import ReaderA (renderA)

wrapA :: Int -> String
wrapA n = "T2A[" <> renderA n <> "]"
`;

  const tier2BSource = `module Tier2B (wrapB) where

import Prelude
import ReaderB (renderB)

wrapB :: String
wrapB = "T2B[" <> renderB <> "]"
`;

  const mainSource = `module Main where

import Prelude
import Effect (Effect)
import Effect.Console (log)
import Tier2A (wrapA)
import Tier2B (wrapB)

main :: Effect Unit
main = do
  log (wrapA 7)
  log wrapB
`;

  const expectedOut = (tag, extra = false) => {
    const rep = (label, n) => (extra ? `${label}:${tag}` : tag).repeat(n);
    return [
      `T2A[${rep("A", 2)}:A:2|ok:12]`,
      `T2B[${rep("B", 1)}:B:1|${rep("cache", 2)}:cache:2=111|22|-0.0|r/3/T]`,
    ].join("\n");
  };

  const srcSeed = join(workspace, "seed-shared");
  mkdirSync(srcSeed, { recursive: true });
  writeFileSync(join(srcSeed, "Main.purs"), mainSource);

  const sharedModes = modes.filter((m) => m.jobs !== "1");
  for (const [modeIdx, mode] of sharedModes.entries()) {
    await t.test(`${mode.name}-shared-cutoff`, () => {
      const fixture = prepareFixture(root, workspace, join(srcSeed, "Main.purs"), modeIdx, corePackages(root));
      const dir = fixture.directory;
      const output = join(dir, "output");
      writeFileSync(join(dir, "src/TypesLib.purs"), typesLibSource);
      writeFileSync(join(dir, "src/SharedUtil.purs"), makeSharedUtil("v1", false));
      writeFileSync(join(dir, "src/PhantomCache.purs"), phantomCacheSource);
      writeFileSync(join(dir, "src/ReaderA.purs"), readerASource);
      writeFileSync(join(dir, "src/ReaderB.purs"), readerBSource);
      writeFileSync(join(dir, "src/Tier2A.purs"), tier2ASource);
      writeFileSync(join(dir, "src/Tier2B.purs"), tier2BSource);
      writeFileSync(join(dir, "src/Main.purs"), mainSource);

      const env = {
        ...process.env,
        GOWORK: "off",
        GOMAXPROCS: "2",
        GOPURS_JS: mode.GOPURS_JS,
        GOPURS_RUST: "0",
        GOPURS_DAEMON: "0",
        GOPURS_RESIDENT: "0",
        GOPURS_BUILD_MANIFEST: "1",
        GOPURS_GO_PACKAGES: "1",
        GOPURS_PREPARE_JOBS: mode.jobs,
        GOPURS_PBO_JOBS: mode.jobs,
        GOPURS_EMIT_JOBS: mode.jobs,
        GOPURS_PIPELINE: mode.pipeline,
        GOPURS_VERBOSE: "1",
        PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
      };
      for (const k of [
        "GOPURS_ALLOC_PROFILE",
        "GOPURS_FORCE_BUILD",
        "GOPURS_COMPILER_SNAPSHOT",
        "GOPURS_NO_POST_PBO_DEMAND",
        "PPROF",
      ]) {
        delete env[k];
      }

      const compiler = process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs");
      const runCompiler = (args) => {
        const res = spawnSync(compiler, args, {
          cwd: dir,
          env,
          encoding: "utf8",
          timeout: 180000,
          maxBuffer: 32 * 1024 * 1024,
        });
        assert.ifError(res.error);
        assert.equal(res.status, 0, `${res.stdout}\n${res.stderr}`);
        return res;
      };
      const buildAndRun = (binName) => {
        const bin = join(workspace, `${mode.name}-shared-${binName}`);
        const b = spawnSync("go", ["build", "-trimpath", "-o", bin, "./Main/main/main.go"], {
          cwd: output,
          env,
          encoding: "utf8",
          timeout: 180000,
        });
        assert.ifError(b.error);
        assert.equal(b.status, 0, `${b.stdout}\n${b.stderr}`);
        const r = spawnSync(bin, [], { cwd: output, env, encoding: "utf8", timeout: 30000 });
        assert.ifError(r.error);
        assert.equal(r.status, 0, `${r.stdout}\n${r.stderr}`);
        return r.stdout.trim();
      };

      // 1. Cold build
      emitTypedCorefn(root, dir, env, { fetch: true });
      runCompiler(["--release", "--main", "Main"]);
      assert.equal(buildAndRun("cold"), expectedOut("v1", false));

      // 2. Shared-utility literal edit: must preserve early cutoff with zero
      //    full fallback, zero post-pbo wakeups, zero materialized downstream readers,
      //    and emitted === 1.
      writeFileSync(join(dir, "src/SharedUtil.purs"), makeSharedUtil("v2", false));
      emitTypedCorefn(root, dir, env, { fetch: false });
      const incLit = runCompiler(["--release", "--main", "Main"]);
      assert.doesNotMatch(incLit.stderr, /\[gopurs\] full fallback:/, "zero full fallback on shared literal edit");
      assert.doesNotMatch(incLit.stderr, /reader preparation changed:/, "zero phantom-row preparation mismatch");
      assert.doesNotMatch(incLit.stderr, /\[gopurs\] purlog post-pbo wakeup:/, "zero spurious post-pbo wakeups");
      const litStats = incLit.stderr.match(
        /module cache: optimized=(\d+), reused=(\d+), emitted=(\d+), restored=(\d+)/,
      );
      assert(litStats, `expected module cache stats in stderr:\n${incLit.stderr}`);
      // SharedUtil + at most its 3 direct callers re-optimize; Tier2A/Tier2B/Main stay
      // reused via stubbedDynamic early cutoff and ONLY SharedUtil is re-emitted.
      assert.ok(Number(litStats[1]) >= 1 && Number(litStats[1]) <= 4, `expected optimized in 1..4, got ${litStats[0]}`);
      assert.equal(Number(litStats[3]), 1, `expected emitted=1, got ${litStats[0]}`);
      const readerMatch = incLit.stderr.match(/prepare PBO readers: (\d+) modules/);
      assert(readerMatch, `expected prepare PBO readers metric in stderr:\n${incLit.stderr}`);
      // Only direct PBO-reoptimized readers (<= 3) materialize; Tier2A, Tier2B, and Main
      // must NOT be eagerly materialized by solveAndWake.
      assert.ok(
        Number(readerMatch[1]) <= 3,
        `expected <= 3 materialized readers (no stubbedDynamic Tier2/Main wakeups), got ${readerMatch[0]}`,
      );
      assert.equal(buildAndRun("inc-lit"), expectedOut("v2", false));
      const incLitTree = hashGoTree(output);

      // 3. Structural body edit in SharedUtil (changes 1.json PBO export, forcing
      //    downstream reader validation and lazy CoreFn materialization on PhantomCache)
      //    must succeed with zero full fallback and byte-identical Go to --force.
      writeFileSync(join(dir, "src/SharedUtil.purs"), makeSharedUtil("v3", true));
      emitTypedCorefn(root, dir, env, { fetch: false });
      const incStruct = runCompiler(["--release", "--main", "Main"]);
      assert.doesNotMatch(
        incStruct.stderr,
        /\[gopurs\] full fallback:/,
        "zero full fallback on shared structural edit",
      );
      assert.doesNotMatch(
        incStruct.stderr,
        /reader preparation changed:/,
        "zero phantom-row mismatch on materialization",
      );
      assert.equal(buildAndRun("inc-struct"), expectedOut("v3", true));
      const incStructTree = hashGoTree(output);

      // 4. Clean --force matches incremental output identically.
      runCompiler(["--release", "--main", "Main", "--force"]);
      assert.deepEqual(incStructTree, hashGoTree(output), "incremental shared edit matches clean --force build");
      assert.notDeepEqual(incLitTree, incStructTree);
    });
  }
  allPassed = true;
});

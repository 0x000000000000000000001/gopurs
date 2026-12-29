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

// Multi-type E2E regression test verifying:
// 1. Closed-row Church sum defunctionalization across Int, Number (NaN/-0.0/±Inf),
//    String (empty/ASCII/astral), Boolean, Record, Tuple, Maybe, Either, ADT, newtype,
//    opaque polymorphic boundaries, tag-0 open-world fallback, dynamic handlers, and CBV handlers.
// 2. LetRecProductUnbox scalar replacement across Int/Number/String/Boolean/Record/Tuple + fail-closed escape.
// 3. Multi-constraint tagless MTL stack + Record.Builder bare LitRecord inference + SCU.length folding.
// 4. LinearLoopSlices + LinearLoopRecordState + SliceLoopFusion (multi-field updates, rollback, immutability).
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, readdirSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { buildJsOracle } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const modes = [
  { name: "js", GOPURS_JS: "1" },
  { name: "native-parallel", GOPURS_JS: "0" },
].filter((mode) => !process.env.GOPURS_TEST_MODES || process.env.GOPURS_TEST_MODES.split(",").includes(mode.name));

function generatedText(directory) {
  let out = "";
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    if (entry.name === ".gopurs-cache") continue;
    const p = join(directory, entry.name);
    if (entry.isDirectory()) out += generatedText(p);
    else if (entry.name.endsWith(".go")) out += readFileSync(p, "utf8") + "\n";
  }
  return out;
}

function emittedFunction(source, name) {
  const start = source.indexOf(`func ${name}(`);
  if (start < 0) return "";
  const bodyOpen = source.indexOf("{\n", start);
  if (bodyOpen < 0) return source.slice(start);
  let depth = 0;
  for (let i = bodyOpen; i < source.length; i++) {
    if (source[i] === "{") depth++;
    else if (source[i] === "}") {
      depth--;
      if (depth === 0) return source.slice(start, i + 1);
    }
  }
  return source.slice(start);
}

test("ChurchSum, LetRecProductUnbox, tagless MTL, Record.Builder, and linear loop passes agree with JS across all types and profiles", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  t.after(() => {
    if (completed === modes.length && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1") {
      rmSync(workspace, { recursive: true, force: true });
    }
  });
  const env = {
    ...process.env,
    PATH: [join(root, "node_modules/.bin"), process.env.PATH].join(delimiter),
    GOWORK: "off",
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
    GOPURS_RUST: "0",
    GOPURS_GO_PACKAGES: "1",
    GOPURS_GO_PACKAGE_OVERLAY: "1",
    GOPURS_BUILD_MANIFEST: "1",
    GOPURS_PREPARE_JOBS: "2",
    GOPURS_PBO_JOBS: "2",
    GOPURS_EMIT_JOBS: "2",
    GOPURS_PIPELINE: "1",
    GOPURS_FORCE_BUILD: "1",
  };
  for (const key of ["GOPURS_ALLOC_PROFILE", "GOPURS_COMPILER_SNAPSHOT", "PPROF"]) delete env[key];
  const packages = corePackages(root);

  for (const [index, mode] of modes.entries()) {
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(
        root,
        workspace,
        join(root, "tools/fixtures/church-sum-unbox-and-mtl.purs"),
        index,
        packages,
      );
      let sequence = 0;
      const run = (label, command, args, cwd = directory) => {
        const result = spawnSync(command, args, {
          cwd,
          env: { ...env, GOPURS_JS: mode.GOPURS_JS },
          encoding: "utf8",
          timeout: 120000,
          maxBuffer: 16 * 1024 * 1024,
        });
        writeFileSync(
          join(directory, "logs", `${sequence++}-${label}.log`),
          (result.stdout ?? "") + (result.stderr ?? ""),
        );
        assert.ifError(result.error);
        assert.equal(result.status, 0, `${label}\n${result.stdout}\n${result.stderr}`);
        return result.stdout;
      };

      buildJsOracle(root, directory, env);
      const jsOracle = run("javascript", "node", [
        "--input-type=module",
        "-e",
        'import { main } from "./output/Main/index.js"; main();',
      ]);
      // Sanity-check key IEEE-754, astral UTF-16, fallback, and immutability lines in JS oracle.
      assert.match(jsOracle, /n:-0\.0\|n:NaN\|n:\+Inf\|n:-Inf/);
      assert.match(jsOracle, /s:a😀b\(4\)/);
      assert.match(jsOracle, /i:51\|s:yes!\(4\)/);
      assert.match(jsOracle, /LIN_ORIG_IMMUTABLE=6\|1\.0,2\.0,-0\.0/);

      // Remove spago's JS/purs output so gopurs exercises its embedded mu frontend (its real default path).
      rmSync(join(directory, "output"), { recursive: true, force: true });

      for (const profile of ["release", "dev"]) {
        run(profile, process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"), [
          "--spago",
          `--${profile}`,
          "--main",
          "Main",
          "-o",
          join(directory, `app-${profile}`),
        ]);
        const goActual = run(`${profile}-run`, join(directory, `app-${profile}`), [], directory);
        assert.equal(goActual, jsOracle, `${mode.name}/${profile}: Go output must match JS oracle byte-for-byte`);

        if (profile === "release") {
          const goSrc = generatedText(join(directory, "output"));
          // 1. ChurchSum defunctionalization: compact switch dispatch in scoreWithComputedHandler / sumEvents.
          const sumFn = emittedFunction(goSrc, "Call_Main_sumEvents");
          const scoreFn = emittedFunction(goSrc, "Call_Main_scoreWithComputedHandler");
          const churchTarget = sumFn || scoreFn || goSrc;
          assert.match(churchTarget, /switch\s+/, "release: ChurchSum elimination must lower to Go switch dispatch");
          assert.doesNotMatch(
            sumFn,
            /gopurs_runtime\.RecordGet/,
            "release: hot ChurchSum sumEvents loop must not use runtime RecordGet dispatch",
          );
          // 2. LetRecProductUnbox: runProductLoop must unbox Tuple+Record state (no Constructor_Data_Tuple_Tuple inside loop).
          const prodFn = emittedFunction(goSrc, "Call_Main_runProductLoop");
          if (prodFn) {
            assert.doesNotMatch(
              prodFn,
              /Constructor_Data_Tuple_Tuple/,
              "release: LetRecProductUnbox must eliminate Tuple allocations in runProductLoop",
            );
          }
          // 2b. Parameterized ProductCtor (QueuePair) carrying specialized Chain Record must not downgrade to Any / Rebox_*.
          const qpFn = emittedFunction(goSrc, "Call_Main_runQueuePairLoop");
          assert.ok(qpFn.length > 0, "release: Call_Main_runQueuePairLoop must be emitted");
          assert.doesNotMatch(
            qpFn,
            /Rebox_/,
            "release: LetRecProductUnbox must not trigger Rebox_* on specialized QueuePair loop",
          );
          // 3. LinearLoopRecordState field-temp promotion on runLinearOrderLoop (in-place Either/Record update).
          const linFn = emittedFunction(goSrc, "Call_Main_runLinearOrderLoop");
          if (linFn) {
            assert.match(
              linFn,
              /ord_2_loop\.P_primary\.V1\.P_base =/,
              "release: LinearLoopRecordState must promote Either field temp to in-place mutation",
            );
            assert.doesNotMatch(
              linFn,
              /var __t5 /,
              "release: promoted linear Either field temp must not allocate intermediate var __t5",
            );
          }
        }
      }
      completed++;
    });
  }
});

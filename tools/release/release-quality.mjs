#!/usr/bin/env node
import {
  copyFileSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  statfsSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, relative } from "node:path";
import { isDeepStrictEqual } from "node:util";
import { CommandRunner } from "../lib/process.mjs";
import { ensureDirectory, writeJsonAtomic } from "../lib/fs.mjs";
import { fail, showUsage } from "../lib/cli.mjs";
import { info, step } from "../lib/log.mjs";
import { repoRoot } from "../lib/repo.mjs";
import { parseOptions, selectFixtures } from "../harness/test-selection.mjs";
import { corePackages, prepareFixture } from "../harness/test-workspace.mjs";
import {
  fixtureBatches,
  fixtureWorkers,
  nodeWorkers,
  QualityGoCache,
  readFixtureReport,
  runFixtureWaves,
  runNodeWaves,
} from "./release-quality-resources.mjs";
import {
  emissionGateName,
  packageGateName,
  qualityIdentity,
  qualityOptions,
  shardBatches,
} from "./release-quality-report.mjs";
import {
  collectModuleEvidence,
  moduleGateName,
  moduleInventory,
  verifyModuleInputs,
} from "./release-quality-modules.mjs";
import { listTestFiles, QUICK_TEST_FILES } from "../ci/gates.mjs";

const root = repoRoot(import.meta.url);
if (process.argv.includes("--help")) {
  showUsage(
    "Usage: node tools/release/release-quality.mjs [--full [--phase core|fixtures --shard INDEX --shard-count COUNT]] [--report DIRECTORY]\nRequires a fresh JS/native build and locked libraries. Core/all phases also require GOPURS_NATIVE_OUTPUT from --keep-workspace. --full without --phase runs the entire campaign. Partial phases never claim full qualification.",
  );
}
const { full, phase, shard, report: reportOption } = qualityOptions(process.argv.slice(2));
let report = reportOption;
if (!existsSync(join(root, "bin/gopurs-native")))
  throw new Error("Build the native compiler before running release quality gates");
if (
  phase !== "fixtures" &&
  !existsSync(join(process.env.GOPURS_NATIVE_OUTPUT ?? "/missing-native-output", "purescript"))
) {
  throw new Error(
    "Release quality requires GOPURS_NATIVE_OUTPUT from build:native -- --keep-workspace, so native tests cannot silently skip",
  );
}
const identity = qualityIdentity(root);
report ??= mkdtempSync(join(tmpdir(), "gopurs-quality-"));
ensureDirectory(report);
if (existsSync(join(report, "quality.json"))) throw new Error(`Quality report already exists: ${report}`);
const workspaces = join(report, "workspaces");
ensureDirectory(workspaces);
const cache = new QualityGoCache();
const workers = fixtureWorkers();
const nodeTestWorkers = nodeWorkers();
const results = [],
  cacheTrims = [];
let sequence = 0,
  status = "running",
  failure,
  fixtureCount,
  fixturePreparation,
  spagoInitialized = false,
  moduleCount;
const baseEnv = {
  ...process.env,
  GOWORK: "off",
  GOPURS_GO_PACKAGES: "0",
  GOPURS_TEST_RUST: "0",
  GOPURS_TEST_MODES: "js,native-sequential,native-parallel",
  GOMAXPROCS: "2",
  GOGC: "100",
  GOMEMLIMIT: "4GiB",
  UPDATE_SNAPSHOTS: "0",
  TMPDIR: workspaces,
  TMP: workspaces,
  TEMP: workspaces,
};
delete baseEnv.GOPURS_COMPILER_SNAPSHOT;
// Host-parity tests must select this checkout's launcher, then switch hosts.
// A caller's direct native executable would bypass their GOPURS_JS setting.
delete baseEnv.GOPURS_TEST_COMPILER;
const fixtureEnv = {
  GOPURS_JS: "0",
  GOPURS_RUST: "0",
  GOPURS_TEST_COMPILER: join(root, "bin/gopurs-native"),
  GOPURS_PREPARE_JOBS: "1",
  GOPURS_PBO_JOBS: "1",
  GOPURS_EMIT_JOBS: "2",
  GOFLAGS: "-trimpath",
};
function save() {
  const file = join(report, "quality.json");
  writeJsonAtomic(file, {
    schema: 1,
    requestedFull: full,
    full: full && phase === "all",
    phase,
    shard,
    identity,
    status,
    error: failure,
    nodeWorkers: nodeTestWorkers,
    fixtureWorkers: workers,
    fixturePreparation,
    fixtures:
      fixtureCount === undefined
        ? undefined
        : {
            selectedPerProfile: fixtureCount,
            passed: Object.fromEntries(
              ["release", "dev"].map((profile) => [
                profile,
                results.reduce(
                  (count, gate) =>
                    count + (gate.passed && gate.fixtures?.profile === profile ? gate.fixtures.passed : 0),
                  0,
                ),
              ]),
            ),
          },
    modules:
      moduleCount === undefined
        ? undefined
        : {
            selectedPerProfile: moduleCount,
            passed: Object.fromEntries(
              ["release", "dev"].map((profile) => [
                profile,
                results.reduce(
                  (count, gate) =>
                    count + (gate.passed && gate.modules?.profile === profile ? gate.modules.report.targets.length : 0),
                  0,
                ),
              ]),
            ),
          },
    goCache: { path: cache.path, limitBytes: cache.limitBytes, trims: cacheTrims },
    gates: [...results].sort((a, b) => a.index - b.index),
  });
}
function trimCache() {
  cacheTrims.push(cache.trim());
  save();
}
async function run(name, command, args, cwd = root, extraEnv = {}, verify, { index = ++sequence } = {}) {
  const log = join(report, `${String(index).padStart(3, "0")}-${name.replace(/[^a-zA-Z0-9_-]+/g, "-")}.log`);
  step("release quality", `${name}: ${log}`);
  const started = Date.now();
  const runner = new CommandRunner();
  const gate = { index, name, command: [command, ...args], log, passed: false };
  try {
    await cache.withProcess(async () => {
      const result = await runner.run(command, args, { cwd, log, env: cache.environment({ ...baseEnv, ...extraEnv }) });
      Object.assign(gate, { exitCode: result.code, signal: result.signal });
      runner.checkInterrupted();
      if (result.code !== 0) throw new Error(`${name} failed: ${result.signal ?? result.code}; see ${log}`);
      if (verify) Object.assign(gate, verify(log));
      gate.passed = true;
    });
  } catch (error) {
    gate.error = error.message;
    throw error;
  } finally {
    runner.dispose();
    gate.milliseconds = Date.now() - started;
    results.push(gate);
    save();
  }
}
async function runSingle(...args) {
  try {
    await run(...args);
  } finally {
    trimCache();
  }
}

async function initializeFixtureDependencies(target) {
  const log = join(report, "fixture-preparation.log");
  const started = Date.now(),
    runner = new CommandRunner();
  let workspace;
  fixturePreparation = { command: ["spago", "fetch"], target: relative(root, target), log, passed: false };
  save();
  try {
    workspace = mkdtempSync(join(workspaces, "spago-initialize-"));
    const { directory } = prepareFixture(root, workspace, target, 0, corePackages(root));
    const temporary = join(directory, "tmp");
    ensureDirectory(temporary);
    info(`Initialize shared Spago dependencies before fixture waves: ${log}`);
    const result = await runner.run("spago", ["fetch"], {
      cwd: directory,
      log,
      env: { ...baseEnv, ...fixtureEnv, TMPDIR: temporary, TMP: temporary, TEMP: temporary },
    });
    Object.assign(fixturePreparation, { exitCode: result.code, signal: result.signal });
    runner.checkInterrupted();
    if (result.code !== 0) {
      process.stderr.write(readFileSync(log, "utf8"));
      throw new Error(`Spago fixture preparation failed: ${result.signal ?? result.code}; see ${log}`);
    }
    fixturePreparation.passed = true;
    spagoInitialized = true;
  } catch (error) {
    fixturePreparation.error = error.message;
    throw error;
  } finally {
    runner.dispose();
    if (workspace) rmSync(workspace, { recursive: true, force: true });
    fixturePreparation.milliseconds = Date.now() - started;
    save();
  }
}

info(`Release quality evidence: ${report}`);
save();
try {
  const tests = full ? listTestFiles(join(root, "tools/tests")) : QUICK_TEST_FILES;
  // node --test isolates files in child processes too. Bounded waves bound the
  // shared private Go cache between wave boundaries while reporting every
  // failing Node file in one run instead of stopping on the first failure.
  if (phase !== "fixtures") {
    if (nodeTestWorkers > 1 && tests.length > 1) {
      const { selected } = selectFixtures(root, parseOptions(["--all"], { env: { UPDATE_SNAPSHOTS: "0" } }));
      if (selected.length) await initializeFixtureDependencies(selected[0]);
    }
    info(`Node test selection: ${tests.length} files, ${nodeTestWorkers} concurrent workers.`);
    const nodeTasks = tests.map((name) => ({ name, index: ++sequence }));
    await runNodeWaves(
      nodeTasks,
      nodeTestWorkers,
      async (task) => {
        const testTmp = mkdtempSync(join(workspaces, "node-tmp-"));
        let passed = false;
        try {
          await run(
            `Node ${task.name}`,
            process.execPath,
            ["--test", "--test-concurrency=1", `tools/tests/${task.name}`],
            root,
            { TMPDIR: testTmp, TMP: testTmp, TEMP: testTmp },
            undefined,
            { index: task.index },
          );
          passed = true;
        } finally {
          if (passed) rmSync(testTmp, { recursive: true, force: true });
        }
      },
      trimCache,
    );
    for (const module of ["build-cache", "c1c", "ffi-gen"])
      await runSingle(
        `Go ${module}${full ? " (race)" : ""}`,
        "go",
        ["test", ...(full ? ["-race"] : []), "-count=1", "./..."],
        join(root, "tools", module),
      );
  }
  if (full && phase !== "fixtures") {
    const nativeOutput = process.env.GOPURS_NATIVE_OUTPUT;
    const purescriptDir = join(nativeOutput, "purescript");
    const monolithic = existsSync(join(purescriptDir, "Gopurs_Codegen_Emission.go"));
    if (monolithic) {
      const emissionTest = join(purescriptDir, "emission_native_test.go");
      writeFileSync(emissionTest, readFileSync(join(root, "tools/tests/codegen/emission-native_test.go")), {
        flag: "wx",
      });
      try {
        // Match the bounded functional-probe profile; preserve race detection
        // and the runtime deadline. The release bootstrap remains optimized.
        await runSingle(
          emissionGateName,
          "go",
          [
            "test",
            "-race",
            "-gcflags=gopurs/output/purescript=-N -l",
            "-count=1",
            "-run",
            "^TestPipelineNative",
            "-timeout",
            "30s",
            "./purescript",
          ],
          nativeOutput,
        );
      } finally {
        rmSync(emissionTest, { force: true });
      }
    } else {
      const findSymbols = (regex) => {
        const matches = [];
        for (const entry of readdirSync(purescriptDir, { withFileTypes: true })) {
          if (!entry.isDirectory()) continue;
          const file = join(purescriptDir, entry.name, "0_gopurs_package.go");
          if (!existsSync(file)) continue;
          const source = readFileSync(file, "utf8");
          for (const match of source.matchAll(new RegExp(regex.source, "g"))) {
            matches.push({ pkg: `gopurs/output/purescript/${entry.name}`, match, source });
          }
        }
        return matches;
      };
      const findSymbol = (regex) => findSymbols(regex)[0] ?? null;
      const functionBody = (sym) => {
        if (!sym) return "";
        const start = sym.match.index ?? 0;
        const next = sym.source.indexOf("\nfunc ", start + 1);
        return sym.source.slice(start, next >= 0 ? next : undefined);
      };
      const aff = findSymbol(/\btype AffFn\s*=/);
      const setEmpty = findSymbol(/\bfunc (Get_Data_Set_empty)\(/);
      const forkAff = findSymbol(/\bfunc ((?:Get|Call)_Effect_Aff_forkAff(?:__\d+)?)\(/);
      const createEmits = findSymbols(
        /\bfunc ((?:Get|Call)_Gopurs_Codegen_Emission_createPipelinedEmitter(?:__\d+)?)\(/,
      );
      const withEmits = findSymbols(/\bfunc ((?:Get|Call)_Gopurs_Codegen_Emission_withEmitter(?:__\d+)?)\(/);
      const payloadTypes = findSymbols(/\btype (GRec_Gopurs_Codegen_Emission_\d+) = struct\{\s*P_backendMod\b/);
      const entryTypes = findSymbols(
        /\btype (GRec_Gopurs_Codegen_Emission_\d+) = struct\{\s*P_imports [^\n]+\n\s*P_name string\n\s*P_value (GRec_Gopurs_Codegen_Emission_\d+)\b/,
      );
      let withEmit = withEmits[0] ?? null;
      let createEmit = createEmits[0] ?? null;
      for (const w of withEmits) {
        const body = functionBody(w);
        const matchingCreate = createEmits.find((c) => body.includes(`${c.match[1]}(`));
        if (matchingCreate) {
          withEmit = w;
          createEmit = matchingCreate;
          break;
        }
      }
      let payloadType = payloadTypes[0] ?? null;
      if (createEmit) {
        const createBody = functionBody(createEmit);
        const matchingEntry = entryTypes.find((e) => createBody.includes(e.match[1]));
        if (matchingEntry) {
          const matchingPayload = payloadTypes.find((p) => p.match[1] === matchingEntry.match[2]);
          if (matchingPayload) payloadType = matchingPayload;
        }
      }
      if (!aff || !setEmpty || !forkAff || !createEmit || !withEmit) {
        throw new Error("Bootstrap split packages are missing required Gopurs.Codegen.Emission / Effect.Aff symbols");
      }
      const probeDir = mkdtempSync(join(workspaces, "emission-native-probe-"));
      try {
        const upstreamMod = existsSync(join(nativeOutput, "go.mod"))
          ? readFileSync(join(nativeOutput, "go.mod"), "utf8")
          : "";
        const upstreamGoLine = upstreamMod.match(/^\s*go\s+\S+/m)?.[0]?.trim() ?? "go 1.22";
        const extraRequires = upstreamMod
          .split("\n")
          .filter((line) => /^\s*require\s+/.test(line))
          .join("\n");
        writeFileSync(
          join(probeDir, "go.mod"),
          `module emissionprobe\n\n${upstreamGoLine}\n\nrequire gopurs/output v0.0.0\n${extraRequires}\nreplace gopurs/output => ${JSON.stringify(nativeOutput)}\n`,
        );
        if (existsSync(join(nativeOutput, "go.sum"))) {
          writeFileSync(join(probeDir, "go.sum"), readFileSync(join(nativeOutput, "go.sum")));
        }
        const testSource = readFileSync(join(root, "tools/tests/codegen/emission-native_test.go"), "utf8").replace(
          /^package purescript\b/m,
          "package emissionprobe",
        );
        writeFileSync(join(probeDir, "emission_native_test.go"), testSource);
        const createName = createEmit.match[1];
        const withName = withEmit.match[1];
        const forkName = forkAff.match[1];
        const monoPayload = !createName.startsWith("Get_") && payloadType;
        const payloadId = monoPayload ? payloadType.match[1].replace("GRec_", "") : "";
        const wrapEntry = monoPayload
          ? `func wrapEntry(entry rt.Value) rt.Value {
\tvar payload payloadpkg.GRec_${payloadId}
\tpayload.P_coreFnModule.P_name = strconv.FormatInt(rt.RecordGet(entry, "value").IntVal, 10)
\treturn rt.RecordDict3("imports", "name", "value", rt.RecordGet(entry, "imports"), rt.RecordGet(entry, "name"), payloadpkg.BoxRec_${payloadId}(payload))
}
func wrapEmit(emit rt.Value) rt.Value {
\treturn rt.Func(func(batch rt.Value) rt.Value {
\t\tn := rt.ArrayLength(batch)
\t\titems := make([]rt.Value, n)
\t\tfor i := 0; i < n; i++ {
\t\t\tid, _ := strconv.ParseInt(payloadpkg.UnboxRec_${payloadId}(rt.ArrayAccess(batch, i)).P_coreFnModule.P_name, 10, 64)
\t\t\titems[i] = rt.Int(id)
\t\t}
\t\treturn rt.Apply(emit, rt.Array(items))
\t})
}
func wrapEmitter(eff rt.Value) rt.Value {
\treturn rt.Func(func(u rt.Value) rt.Value {
\t\tem := rt.Apply(eff, u)
\t\trawEnqueue := rt.RecordGet(em, "enqueue")
\t\treturn rt.RecordDict3("cancel", "enqueue", "finish",
\t\t\trt.RecordGet(em, "cancel"),
\t\t\trt.Func(func(entry rt.Value) rt.Value { return rt.Apply(rawEnqueue, wrapEntry(entry)) }),
\t\t\trt.RecordGet(em, "finish"))
\t})
}`
          : "";
        const createBody = createName.startsWith("Get_")
          ? `return createpkg.${createName}()`
          : monoPayload
            ? `return rt.Func2(func(jobs, emit rt.Value) rt.Value { return wrapEmitter(createpkg.${createName}(jobs.IntVal, wrapEmit(emit))) })`
            : `return rt.Func2(func(jobs, emit rt.Value) rt.Value { return createpkg.${createName}(jobs.IntVal, emit) })`;
        const withBody = withName.startsWith("Get_")
          ? `return withpkg.${withName}()`
          : monoPayload
            ? `return rt.Func3(func(opts, emit, prod rt.Value) rt.Value {
\twrappedProd := rt.Func(func(rawEnqueue rt.Value) rt.Value {
\t\treturn rt.Apply(prod, rt.Func(func(entry rt.Value) rt.Value { return rt.Apply(rawEnqueue, wrapEntry(entry)) }))
\t})
\treturn withpkg.${withName}(struct{ P_jobs int64; P_pipelined bool }{P_jobs: rt.RecordGet(opts, "jobs").IntVal, P_pipelined: rt.RecordGet(opts, "pipelined").IntVal != 0}, wrapEmit(emit), wrappedProd)
})`
            : `return rt.Func3(func(opts, emit, prod rt.Value) rt.Value { return withpkg.${withName}(struct{ P_jobs int64; P_pipelined bool }{P_jobs: rt.RecordGet(opts, "jobs").IntVal, P_pipelined: rt.RecordGet(opts, "pipelined").IntVal != 0}, emit, prod) })`;
        const forkBody = forkName.startsWith("Get_")
          ? `return forkpkg.${forkName}()`
          : `return rt.Func(forkpkg.${forkName})`;
        writeFileSync(
          join(probeDir, "shims_test.go"),
          `package emissionprobe
import (
\t"context"
\t"fmt"
${monoPayload ? '\t"strconv"\n' : ""}\taffpkg "${aff.pkg}"
\tcreatepkg "${createEmit.pkg}"
\tforkpkg "${forkAff.pkg}"
${monoPayload ? `\tpayloadpkg "${payloadType.pkg}"\n` : ""}\tsetpkg "${setEmpty.pkg}"
\twithpkg "${withEmit.pkg}"
\trt "gopurs/output/gopurs_runtime"
)
type AffFn = affpkg.AffFn
${wrapEntry}
func Get_Data_Set_empty() rt.Value { return setpkg.Get_Data_Set_empty() }
func Get_Effect_Aff_forkAff() rt.Value { ${forkBody} }
func Get_Gopurs_Codegen_Emission_createPipelinedEmitter() rt.Value { ${createBody} }
func Get_Gopurs_Codegen_Emission_withEmitter() rt.Value { ${withBody} }
func runAffSync(aff AffFn, ctx context.Context) (result any, failure error) {
\tdefer func() {
\t\tif recovered := recover(); recovered != nil {
\t\t\tresult = nil
\t\t\tif err, ok := recovered.(error); ok { failure = err } else { failure = fmt.Errorf("%v", recovered) }
\t\t}
\t}()
\tcurrent := aff
\tvar stack []func(any) AffFn
\tfor {
\t\tval, err := current(ctx)
\t\tif err != nil { return nil, err }
\t\tif node, ok := val.(affpkg.AffBindNode); ok {
\t\t\tstack = append(stack, node.K)
\t\t\tcurrent = node.Aff.(AffFn)
\t\t} else if len(stack) > 0 {
\t\t\tk := stack[len(stack)-1]
\t\t\tstack = stack[:len(stack)-1]
\t\t\tcurrent = k(val)
\t\t} else { return val, nil }
\t}
}
`,
        );
        await runSingle(
          emissionGateName,
          "go",
          [
            "test",
            "-race",
            `-gcflags=${createEmit.pkg}=-N -l`,
            "-count=1",
            "-run",
            "^TestPipelineNative",
            "-timeout",
            "30s",
            ".",
          ],
          probeDir,
        );
      } finally {
        rmSync(probeDir, { recursive: true, force: true });
      }
    }
    const modules = moduleInventory(root);
    verifyModuleInputs(root, modules);
    moduleCount = modules.length;
    save();
    for (const profile of ["release", "dev"]) {
      // Keep the complete module inventory, but trim the private Go cache
      // between libraries instead of accumulating an entire campaign's cache.
      for (const library of modules)
        await runSingle(
          moduleGateName(profile, library.name),
          "bash",
          ["bin/modtest", library.name, ...(profile === "dev" ? ["--dev"] : [])],
          root,
          fixtureEnv,
          (log) => ({ modules: collectModuleEvidence(log, root, profile, [library], report) }),
        );
    }
    verifyModuleInputs(root, modules);
  }
  if (full && phase !== "core") {
    const { selected, skipped } = selectFixtures(root, parseOptions(["--all"], { env: { UPDATE_SNAPSHOTS: "0" } }));
    if (skipped.length) throw new Error("Release quality requires every fixture, without exclusions");
    fixtureCount = selected.length;
    save();
    info(`Full fixture selection: ${selected.length} per profile, ${workers} concurrent batches of at most 5.`);
    const batches = fixtureBatches(selected).map((batch, batchIndex) => ({ ...batch, batchIndex }));
    const assignedBatches = shard ? shardBatches(batches, shard) : batches;
    // Spago's cold shared registry must be initialized before concurrent clients.
    // Fetch does not compile; the unchanged gates still test every fixture.
    if (!spagoInitialized && assignedBatches.length) await initializeFixtureDependencies(assignedBatches[0].targets[0]);
    ensureDirectory(join(report, "fixture-reports"));
    await runFixtureWaves(
      assignedBatches,
      workers,
      (batch) => {
        const name = `${batch.profile} fixtures ${batch.start + 1}-${batch.start + batch.targets.length}`;
        return run(
          name,
          "bash",
          ["bin/test", ...batch.targets, "--keep-going", ...(batch.profile === "dev" ? ["--dev"] : [])],
          root,
          fixtureEnv,
          (log) => {
            const evidence = readFixtureReport(log, root, batch);
            const file = `fixture-reports/${String(batch.batchIndex + 1).padStart(3, "0")}-${batch.profile}-${batch.start + 1}-${batch.start + batch.targets.length}.json`;
            copyFileSync(evidence.file, join(report, file));
            return {
              fixtures: {
                ...evidence,
                file,
                batchIndex: batch.batchIndex,
                targets: batch.targets.map((target) => relative(root, target)),
              },
            };
          },
        );
      },
      trimCache,
      (wave) => {
        const disk = statfsSync(workspaces);
        const required = (3 + wave.length * 0.75) * 1024 ** 3;
        if (disk.bavail * disk.bsize < required)
          throw new Error(
            `Fixture wave needs ${(required / 1024 ** 3).toFixed(2)} GiB free; reports retained at ${report}`,
          );
      },
    );
  } else if (!full) {
    await runSingle(
      "Representative executable fixtures",
      "bash",
      ["bin/test", "FFIIntegerReturns", "TCO", "ThunkFusion", "Int32Loops", "StringEdgeCases"],
      root,
      fixtureEnv,
    );
  }
  if (phase !== "fixtures") await runSingle(packageGateName, "npm", ["run", "test:package"]);
  if (!isDeepStrictEqual(qualityIdentity(root), identity))
    throw new Error("Source or compiler identity changed during quality gates");
  status = "passed";
  info(
    `Release quality: ${results.length} gates passed (${full ? (phase === "all" ? "full" : `partial ${phase}`) : "quick"}).`,
  );
} catch (error) {
  status = "failed";
  failure = error.message;
  fail(error.message, error.exitCode ?? 1);
} finally {
  cache.dispose();
  save();
  info(`Retained quality logs and reports: ${report}`);
}

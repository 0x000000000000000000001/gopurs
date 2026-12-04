// After npm run build:native: npm run test:cli
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { corePackages, createWorkspace, prepareFixture } from "./test-workspace.mjs";
import { findTypedCompiler } from "./build/native-workspace.mjs";

const root = fileURLToPath(new URL("../", import.meta.url));
const launcher = join(root, "bin/gopurs");
const testRust = process.env.GOPURS_TEST_RUST === "1";
const rustCandidate = process.env.GOPURS_TEST_RUST_BINARY;
const environment = {
  ...process.env,
  PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
  GOWORK: "off",
  GOPURS_GO_PACKAGES: "0",
};
// An inherited profile path could turn an otherwise successful build into an
// unrelated failure. Each case below explicitly selects compiler concurrency.
delete environment.GOPURS_ALLOC_PROFILE;

function run(command, args, cwd, env = environment) {
  const result = spawnSync(command, args, {
    cwd, env, encoding: "utf8", timeout: 30_000, maxBuffer: 4 * 1024 * 1024,
  });
  assert.ifError(result.error);
  assert.equal(result.signal, null, result.stdout + result.stderr);
  return result;
}

function generatedFiles(output, directory = output, files = {}) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) generatedFiles(output, path, files);
    else if (entry.name.endsWith(".go") || entry.name === "go.mod") {
      files[path.slice(output.length + 1)] = readFileSync(path);
    }
  }
  return files;
}

test("CLI reports failures and preserves successful output across backends", async t => {
  assert.ok(existsSync(join(root, "bin/gopurs-native")), "run npm run build:native first");
  if (testRust) assert.ok(existsSync(rustCandidate ?? join(root, "bin/gopurs-rust")), "run npm run build:rust first");
  const workspace = createWorkspace();
  t.after(() => rmSync(workspace, { recursive: true, force: true }));
  // npm's frontend builds the JS host but need not emit TAST. Select the same
  // typed compiler as the native bootstrap, including an explicit GOPURS_PURS.
  const typedBin = join(workspace, "typed-bin");
  mkdirSync(typedBin);
  symlinkSync(findTypedCompiler(root, process.env.GOPURS_PURS), join(typedBin, "purs"));
  const fixtureEnvironment = { ...environment, PATH: typedBin + delimiter + environment.PATH };
  const fixture = prepareFixture(root, workspace,
    join(root, "tests/passing/FFIIntegerReturns.purs"), 0, corePackages(root));
  const output = join(fixture.directory, "output");
  const ffiPath = join(fixture.directory, "src/Main.go");
  const originalFfi = readFileSync(ffiPath, "utf8");
  const compiled = run("spago", ["build", "-q"], fixture.directory, fixtureEnvironment);
  assert.equal(compiled.status, 0, compiled.stdout + compiled.stderr);
  assert.ok(Array.isArray(JSON.parse(readFileSync(join(output, "Main/corefn.json"), "utf8")).typeTable),
    "the fixture requires the TAST-capable purs fork");
  const inputs = join(workspace, "tast-output");
  cpSync(output, inputs, { recursive: true });

  function reset() {
    rmSync(output, { recursive: true, force: true });
    cpSync(inputs, output, { recursive: true });
    writeFileSync(ffiPath, originalFfi);
  }

  let reference;
  for (const mode of [
    { name: "JS", js: "1", jobs: "1", pipeline: "0" },
    { name: "native sequential", js: "0", jobs: "1", pipeline: "0" },
    { name: "native parallel", js: "0", jobs: "8", pipeline: "1" },
    ...(testRust ? [
      { name: "Rust sequential", js: "0", rust: "1", jobs: "1", pipeline: "0" },
      { name: "Rust parallel", js: "0", rust: "1", jobs: "8", pipeline: "1" },
    ] : []),
  ]) {
    const env = {
      ...environment,
      GOPURS_JS: mode.js,
      GOPURS_RUST: mode.rust ?? "0",
      GOPURS_JOBS: mode.jobs,
      GOPURS_PBO_JOBS: mode.jobs,
      GOPURS_PREPARE_JOBS: mode.jobs,
      GOPURS_EMIT_JOBS: mode.jobs,
      GOPURS_PIPELINE: mode.pipeline,
    };
    const compile = (args = ["--main", "Main"]) => run(mode.rust && rustCandidate ? rustCandidate : launcher, args, fixture.directory, env);

    await t.test(`${mode.name}: success exits zero with byte-identical Go`, () => {
      reset();
      const result = compile();
      assert.equal(result.status, 0, result.stdout + result.stderr);
      assert.ok(result.stderr.includes(`[gopurs] workers: prepare=${mode.jobs}, pbo=${mode.jobs}, emit=${mode.jobs}, pipeline=${mode.pipeline === "1"}`), result.stderr);
      assert.doesNotMatch(result.stderr, /\(failed\)|\[gopurs\] error:/);
      assert.ok(existsSync(join(output, "main/main.go")));
      assert.ok(existsSync(join(output, "purescript/Main_ffi.go")));
      const files = generatedFiles(output);
      if (reference) assert.deepEqual(files, reference);
      else {
        reference = files;
        const execute = run("go", ["run", "./main/main.go"], output);
        assert.equal(execute.status, 0, execute.stdout + execute.stderr);
        assert.match(execute.stdout, /Done/);
      }
    });

    for (const scenario of [
      {
        name: "TAST loading",
        args: ["--from-corefn", "--main", "Main"],
        prepare: () => rmSync(output, { recursive: true }),
        diagnostic: /output/,
        phase: "cache lookup + freeze",
      },
      {
        name: "upstream CoreFn mixed with typed modules",
        prepare: () => {
          const path = join(output, "Main/corefn.json");
          const module = JSON.parse(readFileSync(path, "utf8"));
          for (const field of ["typeTable", "dataDecls", "classDecls"]) delete module[field];
          writeFileSync(path, JSON.stringify(module));
        },
        diagnostic: /module Main \(.*corefn\.json\).*TAST/,
        phase: "cache lookup + freeze",
      },
      {
        name: "runtime write",
        prepare: () => mkdirSync(join(output, "gopurs_runtime/runtime.go"), { recursive: true }),
        diagnostic: /gopurs_runtime\/runtime\.go/,
        phase: "cache publish",
      },
      {
        name: "module write with optimizer workers",
        prepare: () => mkdirSync(join(output, "purescript/Control_Bind.go"), { recursive: true }),
        diagnostic: /Control_Bind\.go/,
        phase: "cache publish",
      },
      {
        name: "invalid FFI",
        prepare: () => writeFileSync(ffiPath, "func Broken("),
        diagnostic: /FFI error in module Main \(.*Main\.go\)/,
        phase: "optimize + emit",
      },
      {
        name: "missing FFI file",
        prepare: () => rmSync(ffiPath),
        diagnostic: /FFI error in module Main \(.*Main\.go\): missing Go implementation/,
        phase: "FFI validation",
      },
      {
        name: "missing FFI binding",
        prepare: () => writeFileSync(ffiPath, originalFfi.replace("func ReturnInt64(", "func UnusedReturnInt64(")),
        diagnostic: /FFI error in module Main \(.*Main\.go\): missing Go implementation for returnInt64/,
        phase: "FFI validation",
      },
      {
        name: "entry point write",
        prepare: () => mkdirSync(join(output, "main/main.go"), { recursive: true }),
        diagnostic: /main\/main\.go/,
        phase: "cache publish",
      },
    ]) {
      await t.test(`${mode.name}: ${scenario.name} exits one with the original diagnostic`, () => {
        reset();
        scenario.prepare();
        const result = compile(scenario.args);
        assert.equal(result.status, 1, result.stdout + result.stderr);
        assert.equal(result.stdout, "", "diagnostics belong on stderr");
        const errors = result.stderr.split("\n").filter(line => line.startsWith("[gopurs] error: "));
        assert.equal(errors.length, 1, result.stderr);
        assert.match(errors[0], scenario.diagnostic);
        assert.ok(result.stderr.includes(`[gopurs] ${scenario.phase}:`), result.stderr);
        assert.ok(result.stderr.includes("(failed)"), result.stderr);
        assert.doesNotMatch(result.stderr, /deadlock|panic:/);
        if (scenario.name === "upstream CoreFn mixed with typed modules") {
          assert.match(result.stderr, /typed.*purs/);
          assert.doesNotMatch(result.stderr, /optimize \+ emit|full fallback/);
          assert.ok(!existsSync(join(output, "main/main.go")));
        }
      });
    }

    await t.test(`${mode.name}: batch generation preserves missing bindings without selecting an executable`, () => {
      reset();
      rmSync(ffiPath);
      const result = compile([]);
      assert.equal(result.status, 0, result.stdout + result.stderr);
      assert.ok(existsSync(join(output, "main/main.go")));
      assert.match(readFileSync(join(output, "purescript/Main_ffi.go"), "utf8"), /FFI not implemented/);
    });
  }

  await t.test("the minimal quickstart needs no Go library overrides", () => {
    rmSync(output, { recursive: true, force: true });
    rmSync(ffiPath, { force: true });
    rmSync(join(fixture.directory, "src/Main.js"), { force: true });
    writeFileSync(join(fixture.directory, "src/Main.purs"),
      "module Main where\nimport Prelude\nimport Effect (Effect)\nmain :: Effect Unit\nmain = pure unit\n");
    writeFileSync(join(fixture.directory, "spago.yaml"),
      "package:\n  name: minimal\n  dependencies: [prelude, effect]\nworkspace:\n  packageSet:\n    registry: 77.10.1\n");
    const frontend = run("spago", ["build", "-q"], fixture.directory, fixtureEnvironment);
    assert.equal(frontend.status, 0, frontend.stdout + frontend.stderr);
    const minimalInputs = join(workspace, "minimal-inputs");
    cpSync(output, minimalInputs, { recursive: true });
    for (const js of ["1", "0"]) {
      rmSync(output, { recursive: true, force: true });
      cpSync(minimalInputs, output, { recursive: true });
      const result = run(launcher, ["--main", "Main"], fixture.directory,
        { ...environment, GOPURS_JS: js, GOPURS_RUST: "0" });
      assert.equal(result.status, 0, result.stdout + result.stderr);
      const execute = run("go", ["run", "./main/main.go"], output);
      assert.equal(execute.status, 0, execute.stdout + execute.stderr);
      assert.equal(execute.stdout, "");
    }
  });
});

test("batch missing-FFI annotations are canonical across compiler hosts", t => {
  const selected = process.env.GOPURS_TEST_MODES?.split(",") ?? ["js", "native-sequential", "native-parallel"];
  const modes = [
    { name: "js", js: "1", jobs: "1", pipeline: "0" },
    { name: "native-sequential", js: "0", jobs: "1", pipeline: "0" },
    { name: "native-parallel", js: "0", jobs: "8", pipeline: "1" },
  ].filter(mode => selected.includes(mode.name));
  assert.ok(selected.length > 0 && new Set(selected).size === selected.length);
  assert.equal(modes.length, selected.length, "unknown host mode");
  if (modes.some(mode => mode.js === "0")) {
    assert.ok(existsSync(join(root, "bin/gopurs-native")), "run npm run build:native first");
  }
  const workspace = createWorkspace();
  t.after(() => rmSync(workspace, { recursive: true, force: true }));
  const sourceDirectory = 'src/entrée λ & <> " \\ \\u0026 \\u003c \\u003e \\u2028 \\u2029 \u2028 \u2029';
  const source = sourceDirectory + "/Missing.purs";
  mkdirSync(join(workspace, sourceDirectory), { recursive: true });
  writeFileSync(join(workspace, source), "module Missing where\nforeign import missing :: String -> String\n");
  const frontend = run(findTypedCompiler(root, process.env.GOPURS_PURS),
    ["compile", "--codegen", "corefn", source], workspace);
  assert.equal(frontend.status, 0, frontend.stdout + frontend.stderr);
  const output = join(workspace, "output"), inputs = join(workspace, "tast");
  cpSync(output, inputs, { recursive: true });
  const expected = {
    binding: "_Gopurs_Missing_Missing", module: "Missing",
    path: sourceDirectory + "/Missing.go", symbol: "missing",
  };
  const prefix = "//gopurs:missing-ffi-v1:";
  const expectedLine = prefix + JSON.stringify(expected).replace(/[&<>\u2028\u2029]/gu,
    char => "\\u" + char.charCodeAt(0).toString(16).padStart(4, "0"));
  let reference;
  for (const mode of modes) {
    rmSync(output, { recursive: true, force: true });
    cpSync(inputs, output, { recursive: true });
    const result = run(launcher, [], workspace, {
      ...environment, GOPURS_JS: mode.js, GOPURS_RUST: "0", GOPURS_DAEMON: "0", GOPURS_RESIDENT: "0",
      GOPURS_JOBS: mode.jobs, GOPURS_PREPARE_JOBS: mode.jobs, GOPURS_PBO_JOBS: mode.jobs,
      GOPURS_EMIT_JOBS: mode.jobs, GOPURS_PIPELINE: mode.pipeline,
    });
    assert.equal(result.status, 0, `${mode.name}: ${result.stdout}${result.stderr}`);
    const lines = readFileSync(join(output, "purescript/Missing_ffi.go"), "utf8")
      .split("\n").filter(line => line.startsWith(prefix));
    assert.deepEqual(lines, [expectedLine], mode.name);
    assert.deepEqual(JSON.parse(lines[0].slice(prefix.length)), expected, "metadata strings survive JSON encoding");
    const files = generatedFiles(output);
    if (reference) assert.deepEqual(files, reference, mode.name);
    else reference = files;
  }
});

import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { checkConventions } from "../../checks/check-conventions.mjs";

function makeMiniRepo(t) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-conventions-test-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const put = (rel, content) => {
    const full = join(dir, rel);
    mkdirSync(dirname(full), { recursive: true });
    writeFileSync(full, content, "utf8");
  };
  put(
    "tools/checks/conventions-baseline.json",
    JSON.stringify({ schema: 1, module_limit: 20, function_limit: 10, modules: {}, functions: {} }, null, 2) + "\n",
  );
  put("src/Gopurs/Ast/Sample.purs", "module Gopurs.Ast.Sample where\n\nanswer :: Int\nanswer = 42\n");
  put("src/Gopurs/Host/Bridge.purs", "module Gopurs.Host.Bridge where\n\nforeign import ping :: Int -> Int\n");
  put("src/Gopurs/Host/Bridge.js", "export const ping = (x) => x;\n");
  put("src/Gopurs/Host/Bridge.go", "package host\nfunc Ping(x int64) int64 { return x }\n");
  put("src/Gopurs/Host/Bridge.rs", "pub fn ping(x: i64) -> i64 { x }\n");
  put("README.md", "# Sample\n\nClean prose without forbidden punctuation.\n");
  return { dir, put };
}

test("check-conventions passes on clean gopurs checkout", () => {
  const result = checkConventions({ sourceOnly: true });
  assert.deepEqual(result.errors, []);
  assert.ok(result.modulesChecked > 200);
  assert.ok(result.ffiModules >= 15);
});

test("check-conventions catches module size, function size, FFI parity, layer, symlink, wave, and em-dash violations", (t) => {
  const { dir, put } = makeMiniRepo(t);
  assert.deepEqual(checkConventions({ root: dir }).errors, []);

  // 1. Module size + function size violation
  const bigFn = [
    "big :: Int -> Int",
    "big x =",
    ...Array.from({ length: 22 }, (_, i) => `  let v${i} = x + ${i}`),
    "  in v21",
  ].join("\n");
  put("src/Gopurs/Opt/Big.purs", `module Gopurs.Opt.Big where\n\n${bigFn}\n`);

  // 2. Layer boundary violation (Opt importing Driver)
  put(
    "src/Gopurs/Opt/BadLayer.purs",
    "module Gopurs.Opt.BadLayer where\nimport Gopurs.Driver.Config (CompilerConfig)\n\nx :: Int\nx = 1\n",
  );

  // 3. Missing Rust FFI companion
  put("src/Gopurs/Host/MissingRs.purs", "module Gopurs.Host.MissingRs where\nforeign import f :: Int -> Int\n");
  put("src/Gopurs/Host/MissingRs.js", "export const f = x => x;\n");
  put("src/Gopurs/Host/MissingRs.go", "package h\nfunc F(x int64) int64 { return x }\n");

  // 4. Orphaned FFI file
  put("src/Gopurs/Host/Orphan.go", "package h\n");

  // 5. Wave-numbered filename
  put("tools/wave1-probe.mjs", "export const ok = true;\n");

  // 6. Symlink under tools/
  symlinkSync(join(dir, "README.md"), join(dir, "tools/link.md"));

  // 7. Em-dash in docs
  put("README.md", "# Sample\n\nDisallowed em-dash \u2014 here.\n");

  const result = checkConventions({ root: dir });
  const rules = new Set(result.errors.map((e) => e.rule));
  for (const expected of [
    "module-size",
    "function-size",
    "layer-import",
    "ffi-parity",
    "filename",
    "symlink",
    "em-dash",
  ]) {
    assert.ok(rules.has(expected), `expected rule ${expected} in ${JSON.stringify(result.errors)}`);
  }
});

test("check-conventions tracks triple-quoted strings, nested block comments, report/test em-dashes, and --source-only", (t) => {
  const { dir, put } = makeMiniRepo(t);

  // 1. Triple-quoted multiline string with col-0 embedded code (exceeds function limit 10,
  // and contains col-0 `import Main` and `foreign import` that must NOT trigger false errors).
  const tripleBody = [
    "module Gopurs.Runtime.Embedded where",
    "",
    "embeddedCode :: String",
    "embeddedCode =",
    '  """package embedded',
    "import Main",
    "foreign import notReal :: Int -> Int",
    ...Array.from({ length: 10 }, (_, i) => `func helper${i}() {}`),
    '"""',
    "",
  ].join("\n");
  put("src/Gopurs/Runtime/Embedded.purs", tripleBody);

  // 2. Nested block comments containing `foreign import` and `import Main` must be ignored.
  put(
    "src/Gopurs/Ast/NestedComment.purs",
    [
      "module Gopurs.Ast.NestedComment where",
      "{- outer comment",
      "  {- inner nested comment -}",
      "  foreign import phantom :: Int -> Int",
      "  import Main",
      "-}",
      "ok :: Int",
      "ok = 1",
      "",
    ].join("\n"),
  );

  // 3. Em-dashes in root reports, root shell scripts, tools/tests/, and runtime/*_test.go
  put("SUMMARY.md", "# Summary\n\nBad em-dash \u2014 in report.\n");
  put("CACHE_RACE_REPORT.md", "# Report\n\nBad em-dash \u2014 here.\n");
  put("bench.sh", "#!/usr/bin/env bash\n# Bad em-dash \u2014 in script\n");
  put("tools/tests/sample.test.mjs", "// Bad em-dash \u2014 in test\n");
  put("runtime/sample_test.go", "package gopurs_runtime\n// Bad em-dash \u2014 in runtime test\n");

  // 4. Fresh-clone generated Runtime/Source.purs with no generated companions
  put("src/Gopurs/Runtime/Source.purs", "module Gopurs.Runtime.Source where\nforeign import runtimeGoCode :: String\n");

  const resSourceOnly = checkConventions({ root: dir, sourceOnly: true });
  // Must detect oversized embeddedCode (13 lines > limit 10)
  assert.ok(
    resSourceOnly.errors.some(
      (e) =>
        e.file === "src/Gopurs/Runtime/Embedded.purs" &&
        e.rule === "function-size" &&
        e.message.includes("embeddedCode"),
    ),
    `expected function-size error for triple-quoted embeddedCode, got ${JSON.stringify(resSourceOnly.errors)}`,
  );
  // Must NOT report false ffi-parity or layer-import for triple-quoted or nested-commented code
  assert.equal(
    resSourceOnly.errors.filter((e) => e.file === "src/Gopurs/Runtime/Embedded.purs" && e.rule !== "function-size")
      .length,
    0,
    `unexpected false positives in Embedded.purs: ${JSON.stringify(resSourceOnly.errors)}`,
  );
  assert.equal(
    resSourceOnly.errors.filter((e) => e.file === "src/Gopurs/Ast/NestedComment.purs").length,
    0,
    `unexpected false positives in NestedComment.purs: ${JSON.stringify(resSourceOnly.errors)}`,
  );
  // Must NOT report ffi-parity for unbuilt Runtime/Source.purs under --source-only
  assert.equal(
    resSourceOnly.errors.filter((e) => e.file === "src/Gopurs/Runtime/Source.purs").length,
    0,
    `--source-only should defer absent generated Runtime/Source companions: ${JSON.stringify(resSourceOnly.errors)}`,
  );
  // Must catch em-dashes in all 5 newly covered locations
  const emDashFiles = new Set(resSourceOnly.errors.filter((e) => e.rule === "em-dash").map((e) => e.file));
  for (const expectedFile of [
    "SUMMARY.md",
    "CACHE_RACE_REPORT.md",
    "bench.sh",
    "tools/tests/sample.test.mjs",
    "runtime/sample_test.go",
  ]) {
    assert.ok(emDashFiles.has(expectedFile), `expected em-dash error for ${expectedFile}, got ${[...emDashFiles]}`);
  }

  // Without --source-only, missing Runtime/Source.{js,go,rs} MUST be flagged.
  const resFull = checkConventions({ root: dir, sourceOnly: false });
  assert.equal(
    resFull.errors.filter((e) => e.file === "src/Gopurs/Runtime/Source.purs" && e.rule === "ffi-parity").length,
    3,
  );

  // Even with --source-only, partial generation (e.g. only .js present) MUST be flagged.
  put("src/Gopurs/Runtime/Source.js", 'export const runtimeGoCode = "";\n');
  const resPartial = checkConventions({ root: dir, sourceOnly: true });
  assert.equal(
    resPartial.errors.filter((e) => e.file === "src/Gopurs/Runtime/Source.purs" && e.rule === "ffi-parity").length,
    2,
  );
});

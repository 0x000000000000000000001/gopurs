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

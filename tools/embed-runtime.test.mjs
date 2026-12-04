import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, utimesSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { test } from "node:test";
import { runtimeGoCode } from "../src/Gopurs/Runtime/Source.js";

const rustContents = text => text.match(/purust_string_from_utf8\(r(#+)"([\s\S]*)"\1\)/)[2];

test("all embedded runtimes equal the canonical Go source", () => {
  const source = readFileSync(new URL("../runtime/runtime.go", import.meta.url), "utf8");
  assert.equal(runtimeGoCode, source);
  const native = readFileSync(new URL("../src/Gopurs/Runtime/Source.go", import.meta.url), "utf8");
  assert.equal(JSON.parse(native.match(/^var RuntimeGoCode = (.*)$/m)[1]), source);
  assert.equal(rustContents(readFileSync(new URL("../src/Gopurs/Runtime/Source.rs", import.meta.url), "utf8")), source);
});

test("embedding resolves from the script, preserves unchanged timestamps and needs no runtime I/O", async t => {
  const directory = mkdtempSync(join(tmpdir(), "gopurs-embed-runtime-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  for (const name of ["tools/build", "runtime", "src/Gopurs/Runtime"]) mkdirSync(join(directory, name), { recursive: true });
  writeFileSync(join(directory, "package.json"), '{"type":"module"}\n');
  cpSync(new URL("./build/embed-runtime.mjs", import.meta.url), join(directory, "tools/build/embed-runtime.mjs"));
  const canonical = readFileSync(new URL("../runtime/runtime.go", import.meta.url), "utf8");
  const runtime = join(directory, "runtime/runtime.go");
  writeFileSync(runtime, canonical);
  for (const simd of ["simd_asm.go", "simd_generic.go", "simd_arm64.s", "simd_amd64.s"]) {
    cpSync(new URL(`../runtime/${simd}`, import.meta.url), join(directory, `runtime/${simd}`));
  }
  const run = () => execFileSync(process.execPath, [join(directory, "tools/build/embed-runtime.mjs")], {
    cwd: join(directory, "src"), stdio: "pipe",
  });
  run();
  const generated = ["js", "go", "rs"].map(extension => join(directory, `src/Gopurs/Runtime/Source.${extension}`));
  for (const path of generated) utimesSync(path, 1, 1);
  run();
  for (const path of generated) assert.equal(statSync(path).mtimeMs, 1000);
  const changed = canonical + "\n// embedded quote: \" ; slash: \\\n// Rust delimiter: \"###\n";
  writeFileSync(runtime, changed);
  run();
  for (const path of generated) assert.notEqual(statSync(path).mtimeMs, 1000);
  rmSync(join(directory, "runtime"), { recursive: true });
  assert.equal((await import(pathToFileURL(generated[0]).href)).runtimeGoCode, changed);
  assert.equal(JSON.parse(readFileSync(generated[1], "utf8").match(/^var RuntimeGoCode = (.*)$/m)[1]), changed);
  assert.equal(rustContents(readFileSync(generated[2], "utf8")), changed);
});

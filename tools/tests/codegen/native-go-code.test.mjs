// Run after a native bootstrap:
// GOPURS_NATIVE_OUTPUT=/path/to/bootstrap/output node --test tools/native-go-code.test.mjs
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";
import { referencedImports } from "../../../output/Gopurs.Ast.GoCode/index.js";

const nativeOutput = process.env.GOPURS_NATIVE_OUTPUT;
const boundaryCases = [
  ["/", []],
  ["math.Abs(1)/", ["math"]],
  ["math", []],
  ["math.", ["math"]],
  ["/*", []],
  ["/* math.Abs*", []],
  ["// unsafe.Pointer", []],
  ['"math.Abs', []],
  ['"math.Abs\\', []],
  ["'\\", []],
  ["`unsafe.Pointer", []],
  ["@math.Abs; [sync.Once{}; /unsafe.Pointer(nil)", ["math", "sync", "unsafe"]],
  ["0math.Abs; _math.Abs; Zmath.Abs; amath.Abs; math0.Abs; math_.Abs", []],
  ["\x7Fmath.Abs; \x80unsafe.Pointer(nil)", ["math"]],
  ["math .Abs; math\n.Abs; math/* x */.Abs", []],
  ["9math.Abs; :math.Abs; Zsync.Once; [sync.Once; zunsafe.Pointer; {unsafe.Pointer", ["math", "sync", "unsafe"]],
  ["_math.Abs; `sync.Once`; gopurs_runtime0.Value; gopurs_runtime_.Value", []],
];

test("Go import scanning handles lookahead and escapes at the end of input", () => {
  for (const [source, expected] of boundaryCases) {
    assert.deepEqual(referencedImports(source), expected, JSON.stringify(source));
  }
});

test(
  "native Go import scanning matches JavaScript at boundaries and uses bounded stack (unoptimized Go)",
  {
    skip: nativeOutput ? false : "requires GOPURS_NATIVE_OUTPUT from a native bootstrap",
  },
  (t) => {
    const cases = [
      ["", []],
      ...boundaryCases,
      [
        "math.Abs(1); unsafe.Pointer(nil); sync.Once{}; gopurs_runtime.Value{}",
        ["gopurs/output/gopurs_runtime", "math", "sync", "unsafe"],
      ],
      ['"math.Abs sync.Once"; `unsafe.Pointer`; /* gopurs_runtime.Value */', []],
      ['"escaped \\" math.Abs"; // unsafe.Pointer\nsync.Once{}', ["sync"]],
      ["ÿmath.Abs(1); ≠unsafe.Pointer(nil); ·sync.Once{}; 😀gopurs_runtime.Value{}", []],
      ["x ".repeat(1000) + "math.Abs(1)", ["math"]],
      ["x; ".repeat(10_000) + "unsafe.Pointer(nil)", ["unsafe"]],
      ['/* 😀 math.Abs */ "ÿ unsafe.Pointer"; '.repeat(1000) + "sync.Once{}", ["sync"]],
      ['"' + "x".repeat(40_000), []],
      ["/*" + "x".repeat(40_000), []],
      ["// " + "x".repeat(40_000), []],
      ["x".repeat(40_000) + ".Abs(1)", []],
    ];
    const outputRoot = resolve(nativeOutput);
    const purescriptDir = join(outputRoot, "purescript");
    let pkgImport = "gopurs/output/purescript";
    let fnName = "Call_Gopurs_Ast_GoCode_referencedImports";
    let hasFfi = false;
    const findSymbol = (dir, importPath) => {
      for (const name of readdirSync(dir)) {
        if (!name.endsWith(".go")) continue;
        const text = readFileSync(join(dir, name), "utf8");
        if (text.includes("func Call_Gopurs_Ast_GoCode_referencedImportsPS(")) {
          pkgImport = importPath;
          fnName = "Call_Gopurs_Ast_GoCode_referencedImportsPS";
          hasFfi = text.includes("func Gopurs_Ast_GoCode_ReferencedImportsImpl_nativeWorker(");
          return true;
        }
        if (text.includes("func Call_Gopurs_Ast_GoCode_referencedImports(")) {
          pkgImport = importPath;
          fnName = "Call_Gopurs_Ast_GoCode_referencedImports";
          return true;
        }
      }
      return false;
    };
    if (!findSymbol(purescriptDir, "gopurs/output/purescript")) {
      let found = false;
      for (const entry of readdirSync(purescriptDir, { withFileTypes: true })) {
        if (
          entry.isDirectory() &&
          findSymbol(join(purescriptDir, entry.name), `gopurs/output/purescript/${entry.name}`)
        ) {
          found = true;
          break;
        }
      }
      assert.ok(found, "bootstrap must include Gopurs.Ast.GoCode referencedImports");
    }
    const directory = mkdtempSync(join(tmpdir(), "gopurs-native-go-code-"));
    t.after(() => rmSync(directory, { recursive: true, force: true }));
    const upstreamMod = existsSync(join(outputRoot, "go.mod")) ? readFileSync(join(outputRoot, "go.mod"), "utf8") : "";
    const upstreamGoLine = upstreamMod.match(/^\s*go\s+\S+/m)?.[0]?.trim() ?? "go 1.22";
    const extraRequires = upstreamMod
      .split("\n")
      .filter((line) => /^\s*require\s+/.test(line))
      .join("\n");
    writeFileSync(
      join(directory, "go.mod"),
      `module scannerprobe

${upstreamGoLine}

require gopurs/output v0.0.0
${extraRequires}
replace gopurs/output => ${JSON.stringify(outputRoot)}
`,
    );
    if (existsSync(join(outputRoot, "go.sum"))) {
      writeFileSync(join(directory, "go.sum"), readFileSync(join(outputRoot, "go.sum")));
    }
    writeFileSync(
      join(directory, "main.go"),
      `package main
import (
    "encoding/json"
    "os"
    "reflect"
    "runtime/debug"
    ${hasFfi ? 'rt "gopurs/output/gopurs_runtime"\n    ' : ""}gocode "${pkgImport}"
)
func main() {
    // A two-kilobyte identifier sequence exhausted this budget before the fix.
    // Avoid relying on a machine's memory or on Go's default 1 GiB stack limit.
    debug.SetMaxStack(1 << 20)
    sources := []string{${cases.map(([source]) => JSON.stringify(source)).join(",\n")}}
    results := make([][]string, 0, len(sources))
    for _, source := range sources {
        imports := gocode.${fnName}(source)
        if imports == nil { imports = []string{} }
        ${
          hasFfi
            ? `ffi := rt.UnboxStringArray(gocode.Gopurs_Ast_GoCode_ReferencedImportsImpl_nativeWorker(gocode.Get_Gopurs_Ast_GoCode_referencedImportsPS(), source))
        if ffi == nil { ffi = []string{} }
        if !reflect.DeepEqual(ffi, imports) { panic("FFI scanner mismatch: " + source) }
        `
            : "_ = reflect.DeepEqual\n        "
        }results = append(results, imports)
    }
    json.NewEncoder(os.Stdout).Encode(results)
}
`,
    );
    // This functional probe imports the bootstrapped GoCode package. Reduce
    // compilation memory by disabling optimizations for that package;
    // release bootstrap binaries remain optimized. The scanner's execution
    // and stack limits are unchanged.
    const executable = join(directory, "scannerprobe");
    const build = spawnSync("go", ["build", "-trimpath", `-gcflags=${pkgImport}=-N -l`, "-o", executable, "."], {
      cwd: directory,
      encoding: "utf8",
      timeout: 900_000,
      env: { ...process.env, GOWORK: "off" },
      maxBuffer: 1024 * 1024,
    });
    assert.ifError(build.error);
    assert.equal(build.status, 0, build.stdout + build.stderr);
    const result = spawnSync(executable, [], {
      cwd: directory,
      encoding: "utf8",
      timeout: 60_000,
      env: { ...process.env, GOWORK: "off" },
      maxBuffer: 1024 * 1024,
    });
    assert.ifError(result.error);
    assert.equal(result.status, 0, result.stderr);
    const nativeResults = JSON.parse(result.stdout);
    const jsResults = cases.map(([source]) => referencedImports(source));
    assert.deepEqual(
      jsResults,
      cases.map(([, expected]) => expected),
    );
    assert.deepEqual(nativeResults, jsResults);
  },
);

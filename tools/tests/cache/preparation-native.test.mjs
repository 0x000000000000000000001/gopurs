// GOPURS_NATIVE_OUTPUT=/path/to/bootstrap/output node --test tools/preparation-native.test.mjs
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

const nativeOutput = process.env.GOPURS_NATIVE_OUTPUT;

test(
  "native preparation defers work, overlaps bounded workers, and preserves result order (unoptimized Go, race)",
  {
    skip: nativeOutput ? false : "requires GOPURS_NATIVE_OUTPUT from a native bootstrap",
  },
  (t) => {
    const output = resolve(nativeOutput);
    const purescriptDir = join(output, "purescript");
    const monolithic = existsSync(join(purescriptDir, "Gopurs_Driver_Preparation.go"));
    const directory = mkdtempSync(join(tmpdir(), "gopurs-preparation-native-"));
    t.after(() => rmSync(directory, { recursive: true, force: true }));
    const executable = join(directory, "preparation.test");
    let buildCwd = output;
    let buildArgs;
    if (monolithic) {
      // Materialize the actual test source for Go's test discovery. This is a
      // retained, generated bootstrap; never overwrite an existing file.
      const nativeTest = join(purescriptDir, "preparation_native_test.go");
      writeFileSync(nativeTest, readFileSync(new URL("./preparation-native_test.go", import.meta.url)), { flag: "wx" });
      t.after(() => rmSync(nativeTest, { force: true }));
      buildArgs = ["test", "-race", "-gcflags=gopurs/output/purescript=-N -l", "-c", "-o", executable, "./purescript"];
    } else {
      const findPkg = (pattern) => {
        for (const entry of readdirSync(purescriptDir, { withFileTypes: true })) {
          if (!entry.isDirectory()) continue;
          const file = join(purescriptDir, entry.name, "0_gopurs_package.go");
          if (existsSync(file) && pattern.test(readFileSync(file, "utf8")))
            return `gopurs/output/purescript/${entry.name}`;
        }
        return null;
      };
      const prepPkg = findPkg(/\bfunc Get_Gopurs_Driver_Preparation_runPreparationJobs\(/);
      const affPkg = findPkg(/\btype AffFn\s*=/);
      assert.ok(prepPkg, "bootstrap must include Gopurs.Driver.Preparation");
      assert.ok(affPkg, "bootstrap must include Effect.Aff");
      const upstreamMod = existsSync(join(output, "go.mod")) ? readFileSync(join(output, "go.mod"), "utf8") : "";
      const upstreamGoLine = upstreamMod.match(/^\s*go\s+\S+/m)?.[0]?.trim() ?? "go 1.22";
      const extraRequires = upstreamMod
        .split("\n")
        .filter((line) => /^\s*require\s+/.test(line))
        .join("\n");
      writeFileSync(
        join(directory, "go.mod"),
        `module prepprobe\n\n${upstreamGoLine}\n\nrequire gopurs/output v0.0.0\n${extraRequires}\nreplace gopurs/output => ${JSON.stringify(output)}\n`,
      );
      if (existsSync(join(output, "go.sum"))) {
        writeFileSync(join(directory, "go.sum"), readFileSync(join(output, "go.sum")));
      }
      const source = readFileSync(new URL("./preparation-native_test.go", import.meta.url), "utf8").replace(
        /^package purescript\b/m,
        "package prepprobe",
      );
      writeFileSync(join(directory, "preparation_native_test.go"), source);
      writeFileSync(
        join(directory, "shims_test.go"),
        `package prepprobe
import (
\t"context"
\t"fmt"
\taffpkg "${affPkg}"
\tpreppkg "${prepPkg}"
\trt "gopurs/output/gopurs_runtime"
)
type AffFn = affpkg.AffFn
func Get_Gopurs_Driver_Preparation_runPreparationJobs() rt.Value { return preppkg.Get_Gopurs_Driver_Preparation_runPreparationJobs() }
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
      buildCwd = directory;
      buildArgs = ["test", "-race", `-gcflags=${prepPkg}=-N -l`, "-c", "-o", executable, "."];
    }
    const build = spawnSync("go", buildArgs, {
      cwd: buildCwd,
      encoding: "utf8",
      timeout: 900_000,
      env: { ...process.env, GOWORK: "off" },
      maxBuffer: 1024 * 1024,
    });
    assert.ifError(build.error);
    assert.equal(build.status, 0, build.stdout + build.stderr);
    const result = spawnSync(
      executable,
      ["-test.count=1", "-test.timeout=30s", "-test.run=^TestPreparationNative", "-test.v"],
      {
        cwd: output,
        encoding: "utf8",
        timeout: 60_000,
        env: { ...process.env, GOWORK: "off" },
        maxBuffer: 1024 * 1024,
      },
    );
    assert.ifError(result.error);
    assert.equal(result.status, 0, result.stdout + result.stderr);
    assert.ok(!(result.stdout + result.stderr).includes("[no test files]"), result.stdout + result.stderr);
    for (const name of [
      "TestPreparationNativeDefersAndReruns",
      "TestPreparationNativeParallelBoundAndOrder",
      "TestPreparationNativeParallelBoundAndOrder/jobs=3",
      "TestPreparationNativeParallelBoundAndOrder/jobs-clamped-to-8",
      "TestPreparationNativeSequential",
      "TestPreparationNativeSequential/jobs=-2",
      "TestPreparationNativeSequential/jobs=0",
      "TestPreparationNativeSequential/jobs=1",
    ]) {
      assert.ok(
        result.stdout.includes(`--- PASS: ${name} (`),
        `expected native test did not pass: ${name}\n${result.stdout}${result.stderr}`,
      );
    }
    t.diagnostic(result.stdout.trim());
  },
);

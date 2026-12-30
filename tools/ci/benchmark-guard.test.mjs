import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { buildGuardArgs, defaultBaselinePath, validateBaseline } from "./benchmark-guard.mjs";

test("tools/ci/polypurs-baseline.json satisfies the strict CI guardrail baseline contract", () => {
  const baseline = JSON.parse(readFileSync(defaultBaselinePath, "utf8"));
  validateBaseline(baseline);
  assert.equal(Object.keys(baseline.allocations).length, 150);
  assert.equal(Object.keys(baseline.macro40_c_ratios.per_case).length, 40);
  assert.ok(baseline.code_size.total_bytes > 100_000);
});

test("validateBaseline rejects missing pin, corrupted SHA, or incomplete allocations", () => {
  const valid = JSON.parse(readFileSync(defaultBaselinePath, "utf8"));
  assert.throws(() => validateBaseline({ ...valid, polypurs: { url: valid.polypurs.url, rev: "not-a-sha" } }));
  assert.throws(() => validateBaseline({ ...valid, allocations: { only_one: { bytes_per_op: 0, allocs_per_op: 0 } } }));
  assert.throws(() => validateBaseline({ ...valid, code_size: { total_bytes: 0, max_file_bytes: 100 } }));
});

test("buildGuardArgs wires compiler, optional A/B base compiler, --ab-on-alert, baseline, and reporting paths", () => {
  const args = buildGuardArgs({
    polypursDir: "/tmp/polypurs",
    compiler: "/tmp/head/gopurs-native",
    baseCompiler: "/tmp/base/gopurs-native",
    abOnAlert: true,
    libRoot: "/tmp/libs",
    baseline: "/tmp/baseline.json",
    runs: 3,
    skipDevRun: true,
    warnOnly: false,
    report: "/tmp/report.json",
    markdown: "/tmp/summary.md",
  });
  assert.deepEqual(args, [
    "/tmp/polypurs/bin/benchmark/ci_guard.py",
    "--backend",
    "go",
    "--compiler",
    "/tmp/head/gopurs-native",
    "--base-compiler",
    "/tmp/base/gopurs-native",
    "--ab-on-alert",
    "--lib-root",
    "/tmp/libs",
    "--baseline",
    "/tmp/baseline.json",
    "--runs",
    "3",
    "--skip-dev-run",
    "--report",
    "/tmp/report.json",
    "--markdown",
    "/tmp/summary.md",
  ]);
});

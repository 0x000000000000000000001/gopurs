#!/usr/bin/env node
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
export const defaultBaselinePath = join(root, "tools/ci/altbak-baseline.json");

export function validateBaseline(baseline) {
  assert.equal(baseline?.schema, 1, "altbak-baseline.json: expected schema 1");
  assert.match(
    baseline.altbak?.url ?? "",
    /^https:\/\/github\.com\/[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+(?:\.git)?$/,
    "altbak-baseline.json: invalid altbak repository URL",
  );
  assert.match(
    baseline.altbak?.rev ?? "",
    /^[a-f0-9]{40}$/,
    "altbak-baseline.json: expected 40-char altbak commit SHA",
  );
  assert.ok(
    Number.isSafeInteger(baseline.code_size?.total_bytes) && baseline.code_size.total_bytes > 0,
    "altbak-baseline.json: positive code_size.total_bytes required",
  );
  assert.ok(
    Number.isSafeInteger(baseline.code_size?.max_file_bytes) && baseline.code_size.max_file_bytes > 0,
    "altbak-baseline.json: positive code_size.max_file_bytes required",
  );
  const allocEntries = Object.entries(baseline.allocations ?? {});
  assert.ok(
    allocEntries.length >= 143,
    `altbak-baseline.json: expected >= 143 allocation entries, got ${allocEntries.length}`,
  );
  for (const [label, stats] of allocEntries) {
    assert.ok(
      Number.isSafeInteger(stats?.bytes_per_op) && stats.bytes_per_op >= 0,
      `altbak-baseline.json: invalid bytes_per_op for ${label}`,
    );
    assert.ok(
      Number.isSafeInteger(stats?.allocs_per_op) && stats.allocs_per_op >= 0,
      `altbak-baseline.json: invalid allocs_per_op for ${label}`,
    );
  }
  const c40 = baseline.macro40_c_ratios;
  assert.ok(
    c40 && c40.G_over_C > 0 && c40.mu_over_C > 0 && c40.Q4_over_C > 0,
    "altbak-baseline.json: invalid macro40_c_ratios",
  );
  assert.equal(Object.keys(c40.per_case ?? {}).length, 40, "altbak-baseline.json: expected 40 macro40 C ratio cases");
  const t = baseline.thresholds ?? {};
  for (const key of [
    "alloc_case_fail_ratio",
    "alloc_total_fail_ratio",
    "code_size_fail_ratio",
    "compile_release_backend_max_s",
    "compile_release_total_max_s",
    "compile_warm_backend_max_s",
    "compile_dev_backend_max_s",
    "compile_dev_total_max_s",
    "c_ratio_geomean_fail_factor",
    "ab_runtime_geomean_fail_ratio",
  ]) {
    assert.ok(
      typeof t[key] === "number" && Number.isFinite(t[key]) && t[key] > 0,
      `altbak-baseline.json: invalid threshold ${key}`,
    );
  }
  return baseline;
}

export function buildGuardArgs(options) {
  const args = [
    join(options.altbakDir, "bin/benchmark/ci_guard.py"),
    "--backend",
    "go",
    "--compiler",
    options.compiler,
  ];
  if (options.baseCompiler) args.push("--base-compiler", options.baseCompiler);
  if (options.libRoot) args.push("--lib-root", options.libRoot);
  if (options.spagoCache) args.push("--spago-cache", options.spagoCache);
  if (options.baseline) args.push("--baseline", options.baseline);
  if (options.runs != null) args.push("--runs", String(options.runs));
  if (options.skipDevRun) args.push("--skip-dev-run");
  if (options.skipCRef) args.push("--skip-c-ref");
  if (options.warnOnly) args.push("--warn-only");
  if (options.report) args.push("--report", options.report);
  if (options.markdown) args.push("--markdown", options.markdown);
  if (options.writeBaseline) args.push("--write-baseline", options.writeBaseline);
  return args;
}

export function findLocalAltbak(repoRoot = root) {
  const parent = dirname(dirname(repoRoot));
  for (const name of ["altbak.pub-gopurs", "altbak.pub"]) {
    const candidate = join(parent, name);
    if (existsSync(join(candidate, "bin/benchmark/ci_guard.py"))) return candidate;
  }
  return null;
}

function clonePinnedAltbak(pin, destination) {
  rmSync(destination, { recursive: true, force: true });
  mkdirSync(destination, { recursive: true });
  const git = (args) => execFileSync("git", ["-C", destination, ...args], { stdio: "inherit" });
  git(["init", "-q"]);
  git(["remote", "add", "origin", pin.url]);
  git(["fetch", "--depth", "1", "origin", pin.rev]);
  git(["checkout", "-q", "FETCH_HEAD"]);
  const actual = execFileSync("git", ["-C", destination, "rev-parse", "HEAD"], { encoding: "utf8" }).trim();
  assert.equal(actual, pin.rev, `Cloned altbak.pub revision ${actual} != pinned ${pin.rev}`);
  return destination;
}

function parseCli(argv) {
  const opts = {
    compiler: join(root, "bin/gopurs-native"),
    baseCompiler: null,
    altbakDir: null,
    cloneAltbak: null,
    libRoot: dirname(root),
    spagoCache: null,
    baseline: defaultBaselinePath,
    runs: 2,
    skipDevRun: false,
    skipCRef: false,
    warnOnly: false,
    report: null,
    markdown: null,
    writeBaseline: null,
  };
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--help" || arg === "-h") {
      console.log(
        "Usage: node tools/ci/benchmark-guard.mjs [options]\n" +
          "  --compiler <path>        Candidate gopurs binary (default: bin/gopurs-native)\n" +
          "  --base-compiler <path>   Optional base gopurs binary for same-runner A/B comparison\n" +
          "  --altbak <dir>           Existing altbak.pub checkout containing bin/benchmark/ci_guard.py\n" +
          "  --clone-altbak <dir>     Clone the pinned altbak.pub revision from altbak-baseline.json into <dir>\n" +
          "  --lib-root <dir>         Directory containing gopurs-* libraries (default: parent of gopurs)\n" +
          "  --spago-cache <dir>      Optional directory containing a pre-populated .spago/p cache\n" +
          "  --baseline <path>        Baseline JSON (default: tools/ci/altbak-baseline.json)\n" +
          "  --runs <n>               Number of benchmark suite runs (default: 2)\n" +
          "  --skip-dev-run           Compile --dev benchmark suite without executing it\n" +
          "  --skip-c-ref             Skip same-runner C11 macro40 reference\n" +
          "  --warn-only              Report regressions without failing exit status\n" +
          "  --report <path>          Write JSON report\n" +
          "  --markdown <path>        Append Markdown summary (e.g. $GITHUB_STEP_SUMMARY)\n" +
          "  --write-baseline <path>  Write fresh baseline JSON from this run",
      );
      process.exit(0);
    } else if (arg === "--compiler") opts.compiler = resolve(argv[++i]);
    else if (arg === "--base-compiler") opts.baseCompiler = argv[++i] ? resolve(argv[i]) : null;
    else if (arg === "--altbak") opts.altbakDir = resolve(argv[++i]);
    else if (arg === "--clone-altbak") opts.cloneAltbak = resolve(argv[++i]);
    else if (arg === "--lib-root") opts.libRoot = resolve(argv[++i]);
    else if (arg === "--spago-cache") opts.spagoCache = resolve(argv[++i]);
    else if (arg === "--baseline") opts.baseline = resolve(argv[++i]);
    else if (arg === "--runs") opts.runs = Number.parseInt(argv[++i], 10);
    else if (arg === "--skip-dev-run") opts.skipDevRun = true;
    else if (arg === "--skip-c-ref") opts.skipCRef = true;
    else if (arg === "--warn-only") opts.warnOnly = true;
    else if (arg === "--report") opts.report = resolve(argv[++i]);
    else if (arg === "--markdown") opts.markdown = resolve(argv[++i]);
    else if (arg === "--write-baseline") opts.writeBaseline = resolve(argv[++i]);
    else throw new Error(`Unknown option: ${arg}`);
  }
  return opts;
}

function main() {
  const opts = parseCli(process.argv.slice(2));
  const baseline = validateBaseline(JSON.parse(readFileSync(opts.baseline, "utf8")));
  if (!existsSync(opts.compiler)) {
    throw new Error(`Candidate compiler binary not found: ${opts.compiler}`);
  }
  if (opts.baseCompiler && !existsSync(opts.baseCompiler)) {
    throw new Error(`Base compiler binary not found: ${opts.baseCompiler}`);
  }

  let altbakDir = opts.altbakDir;
  if (!altbakDir && opts.cloneAltbak) {
    altbakDir = clonePinnedAltbak(baseline.altbak, opts.cloneAltbak);
  }
  if (!altbakDir) {
    altbakDir = findLocalAltbak(root);
  }
  if (!altbakDir || !existsSync(join(altbakDir, "bin/benchmark/ci_guard.py"))) {
    throw new Error(
      "Could not locate altbak.pub with bin/benchmark/ci_guard.py; pass --altbak <dir> or --clone-altbak <dir>",
    );
  }

  const guardArgs = buildGuardArgs({ ...opts, altbakDir });
  const env = {
    ...process.env,
    PATH: `${join(root, "node_modules/.bin")}:${process.env.PATH ?? ""}`,
  };
  const result = spawnSync("python3", guardArgs, { stdio: "inherit", env });
  if (result.error) throw result.error;
  process.exit(result.status ?? 1);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main();

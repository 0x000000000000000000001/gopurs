import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { test } from "node:test";

const incrementalDefaults = { GOPURS_GO_PACKAGES: "1", GOPURS_GO_PACKAGE_OVERLAY: "1", GOPURS_BUILD_MANIFEST: "1" };
const daemonKeys = ["GOPURS_DAEMON", "GOPURS_DAEMON_SERVER", "GOPURS_RESIDENT"];

// Execute the real launcher with instrumented hosts and deterministic memory
// detection. The contracts concern the environment actually passed to exec.
function fixture(t) {
  const root = mkdtempSync(join(tmpdir(), "gopurs-launcher-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const bin = join(root, "bin"),
    tools = join(root, "tools");
  mkdirSync(bin);
  mkdirSync(tools);
  copyFileSync(new URL("../../../bin/gopurs", import.meta.url), join(bin, "gopurs"));
  const keys = [
    "GOPURS_JOBS",
    "GOPURS_PREPARE_JOBS",
    "GOPURS_PBO_JOBS",
    "GOPURS_EMIT_JOBS",
    "GOPURS_PIPELINE",
    "GOGC",
    "GOMEMLIMIT",
    "GOMAXPROCS",
    ...Object.keys(incrementalDefaults),
    ...daemonKeys,
  ];
  for (const [host, path] of [
    ["go", join(bin, "gopurs-native")],
    ["js", join(tools, "node")],
  ]) {
    writeFileSync(
      path,
      `#!${process.execPath}\nconsole.log(JSON.stringify({host:${JSON.stringify(host)},args:process.argv.slice(2),env:Object.fromEntries(${JSON.stringify(keys)}.filter(k=>process.env[k]!==undefined).map(k=>[k,process.env[k]]))}));\nprocess.exit(Number(process.env.TEST_EXIT ?? 0));\n`,
      { mode: 0o755 },
    );
  }
  writeFileSync(join(tools, "sysctl"), '#!/bin/sh\nprintf "%s\\n" "$TEST_MEMORY_BYTES"\n', { mode: 0o755 });
  const base = { ...process.env, PATH: tools + delimiter + process.env.PATH, TEST_MEMORY_BYTES: String(48 * 2 ** 30) };
  for (const key of Object.keys(base)) if (/^(GOPURS_|GOGC$|GOMEMLIMIT$|GOMAXPROCS$)/.test(key)) delete base[key];
  return {
    root,
    run(host, extra = {}, args = ["--main", "Main", "argument with spaces"]) {
      const env = { ...base, GOPURS_JS: host === "js" ? "1" : "0", ...extra };
      const result = spawnSync("/bin/bash", [join(bin, "gopurs"), ...args], {
        cwd: root,
        env,
        encoding: "utf8",
        timeout: 10000,
      });
      assert.ifError(result.error);
      return { ...result, value: result.stdout ? JSON.parse(result.stdout) : null };
    },
  };
}

test("all hosts receive automatic worker limits; automatic GC settings belong only to Go", (t) => {
  const f = fixture(t);
  for (const host of ["go", "js"]) {
    const result = f.run(host);
    assert.equal(result.status, 0, result.stderr);
    assert.equal(result.value.host, host);
    assert.deepEqual(result.value.env, {
      GOPURS_PREPARE_JOBS: "8",
      GOPURS_PBO_JOBS: "8",
      ...(host === "go" ? { GOGC: "800", GOMEMLIMIT: "16GiB", ...incrementalDefaults } : {}),
    });
    assert.deepEqual(result.value.args, [
      ...(host === "js" ? ["--stack-size=65536", join(f.root, "bin/gopurs.js")] : []),
      "--main",
      "Main",
      "argument with spaces",
    ]);
  }
});

test("automatic parallelism and Go memory limits respect their exact RAM boundaries", (t) => {
  const f = fixture(t);
  for (const host of ["go", "js"])
    for (const bytes of [32 * 2 ** 30 - 1, 32 * 2 ** 30, 48 * 2 ** 30 - 1, 48 * 2 ** 30, 64 * 2 ** 30]) {
      const gib = bytes / 2 ** 30;
      const result = f.run(host, { TEST_MEMORY_BYTES: String(bytes) });
      assert.equal(result.status, 0, result.stderr);
      assert.equal(result.value.env.GOPURS_PBO_JOBS, gib >= 32 ? "8" : undefined);
      assert.equal(result.value.env.GOPURS_PREPARE_JOBS, gib >= 32 ? "8" : undefined);
      assert.equal(result.value.env.GOGC, gib >= 32 && host === "go" ? "800" : undefined);
      assert.equal(result.value.env.GOMEMLIMIT, host !== "go" || gib < 32 ? undefined : gib < 48 ? "10GiB" : "16GiB");
      assert.equal(result.value.env.GOMAXPROCS, undefined);
      for (const [key, value] of Object.entries(incrementalDefaults)) {
        assert.equal(result.value.env[key], host === "go" ? value : undefined, `${host}, ${gib} GiB: ${key}`);
      }
    }
});

test("native incremental defaults also apply without host selectors", (t) => {
  const f = fixture(t);
  const result = f.run("go", { GOPURS_JS: undefined, TEST_MEMORY_BYTES: String(16 * 2 ** 30) });
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.value.host, "go");
  assert.deepEqual(result.value.env, incrementalDefaults);
});

test("explicit incremental settings, including individual opt-outs, survive every host selection", (t) => {
  const f = fixture(t);
  const disabled = Object.fromEntries(Object.keys(incrementalDefaults).map((key) => [key, "0"]));
  const policies = [incrementalDefaults, disabled, ...Object.keys(incrementalDefaults).map((key) => ({ [key]: "0" }))];
  for (const host of ["go", "js"])
    for (const policy of policies) {
      const result = f.run(host, policy);
      assert.equal(result.status, 0, result.stderr);
      const expected = { ...(host === "go" ? incrementalDefaults : {}), ...policy };
      for (const key of Object.keys(incrementalDefaults))
        assert.equal(result.value.env[key], expected[key], `${host}: ${key}`);
    }
});

test("ordinary builds do not enable or start a daemon", (t) => {
  const f = fixture(t);
  for (const host of ["go", "js"]) {
    const result = f.run(host);
    assert.equal(result.status, 0, result.stderr);
    for (const key of daemonKeys) assert.equal(result.value.env[key], undefined, `${host}: ${key}`);
    assert.equal(existsSync(join(f.root, ".gopurs-daemon")), false);
  }
});

test("explicit worker limits and pipeline switches survive every host selection", (t) => {
  const f = fixture(t);
  const settings = {
    GOPURS_JOBS: "5",
    GOPURS_PREPARE_JOBS: "3",
    GOPURS_PBO_JOBS: "1",
    GOPURS_EMIT_JOBS: "4",
    GOPURS_PIPELINE: "0",
    GOMAXPROCS: "5",
  };
  for (const host of ["go", "js"]) {
    const result = f.run(host, settings);
    assert.equal(result.status, 0, result.stderr);
    for (const [key, value] of Object.entries(settings)) assert.equal(result.value.env[key], value);
  }
});

test("explicit GC policies are preserved without disabling automatic parallelism", (t) => {
  const f = fixture(t);
  for (const host of ["go", "js"])
    for (const gib of [32, 48])
      for (const policy of [{ GOGC: "100" }, { GOMEMLIMIT: "2GiB" }, { GOGC: "50", GOMEMLIMIT: "3GiB" }]) {
        const result = f.run(host, { ...policy, TEST_MEMORY_BYTES: String(gib * 2 ** 30) });
        assert.equal(result.status, 0, result.stderr);
        assert.deepEqual(result.value.env, {
          GOPURS_PREPARE_JOBS: "8",
          GOPURS_PBO_JOBS: "8",
          ...policy,
          ...(host === "go" ? incrementalDefaults : {}),
        });
      }
});

test("host exit status is forwarded", (t) => {
  const f = fixture(t);
  for (const host of ["go", "js"]) assert.equal(f.run(host, { TEST_EXIT: "23" }).status, 23);
});

test("missing native executable falls back to the JS host with a notice", (t) => {
  const f = fixture(t);
  rmSync(join(f.root, "bin/gopurs-native"));
  const fallback = f.run("go", { GOPURS_JS: undefined });
  assert.equal(fallback.status, 0, fallback.stderr);
  assert.equal(fallback.value.host, "js");
  assert.match(fallback.stderr, /Native compiler not found; using the JavaScript host/);
});

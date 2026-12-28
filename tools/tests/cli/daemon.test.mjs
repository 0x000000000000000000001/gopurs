import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  utimesSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const ROOT = resolve(fileURLToPath(new URL("../../..", import.meta.url)));
const GOPURS_NATIVE = process.env.GOPURS_DAEMON_TEST_BIN || join(ROOT, "bin", "gopurs-native");
const GOPURS_JS = join(ROOT, "bin", "gopurs.js");

function runNative(args, cwd, extraEnv = {}) {
  const env = { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local", ...extraEnv };
  if (extraEnv.GOPURS_DAEMON === undefined) delete env.GOPURS_DAEMON;
  if (extraEnv.GOPURS_DAEMON_SOCKET === undefined) delete env.GOPURS_DAEMON_SOCKET;
  if (extraEnv.GOPURS_DAEMON_IDLE_SECS === undefined) delete env.GOPURS_DAEMON_IDLE_SECS;
  if (extraEnv.CI === undefined) delete env.CI;
  return spawnSync(GOPURS_NATIVE, args, {
    cwd,
    encoding: "utf8",
    timeout: 90_000,
    env,
  });
}

function collectEmittedFiles(dir, prefix = "") {
  const out = new Map();
  if (!existsSync(dir)) return out;
  for (const ent of readdirSync(dir, { withFileTypes: true })) {
    if (ent.name.startsWith(".")) continue;
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    const full = join(dir, ent.name);
    if (ent.isDirectory()) {
      for (const [k, v] of collectEmittedFiles(full, rel)) out.set(k, v);
    } else if (ent.isFile()) {
      out.set(rel, readFileSync(full));
    }
  }
  return out;
}

function collectGoMtimes(dir, prefix = "") {
  const out = new Map();
  if (!existsSync(dir)) return out;
  for (const ent of readdirSync(dir, { withFileTypes: true })) {
    if (ent.name.startsWith(".")) continue;
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    const full = join(dir, ent.name);
    if (ent.isDirectory()) {
      for (const [k, v] of collectGoMtimes(full, rel)) out.set(k, v);
    } else if (ent.isFile() && ent.name.endsWith(".go")) {
      out.set(rel, statSync(full).mtimeNs ?? statSync(full).mtimeMs);
    }
  }
  return out;
}

function assertOutputParity(dirA, dirB, label) {
  const mapA = collectEmittedFiles(dirA);
  const mapB = collectEmittedFiles(dirB);
  const keysA = [...mapA.keys()].sort();
  const keysB = [...mapB.keys()].sort();
  assert.deepEqual(keysA, keysB, `${label}: emitted file list mismatch`);
  for (const k of keysA) {
    assert.ok(mapA.get(k).equals(mapB.get(k)), `${label}: byte mismatch in ${k}`);
  }
}

function writeSource(filePath, content, bumpSec = 0) {
  writeFileSync(filePath, content, "utf8");
  if (bumpSec > 0) {
    const t = Date.now() / 1000 + bumpSec;
    utimesSync(filePath, t, t);
  }
}

function createFixtureProject(baseDir) {
  mkdirSync(join(baseDir, "src"), { recursive: true });
  writeSource(join(baseDir, "spago.yaml"), "package:\n  name: daemon-fixture\n  dependencies: []\n");

  writeSource(
    join(baseDir, "src", "NativeFfi.go"),
    [
      "package nativeffi",
      "",
      'import ("fmt"; "math"; "strconv")',
      "",
      'func TagValue(s string) string { return "[ffi:" + s + "]" }',
      "func PrintLine(s string) { fmt.Println(s) }",
      "func SeqEffect(a func(), b func()) { a(); b() }",
      "func ShowInt(n int64) string { return strconv.FormatInt(n, 10) }",
      'func ShowBool(b bool) string { if b { return "true" }; return "false" }',
      "func ShowNum(x float64) string {",
      '  if math.IsNaN(x) { return "NaN" }',
      '  if math.IsInf(x, 1) { return "+Inf" }',
      '  if math.IsInf(x, -1) { return "-Inf" }',
      '  if x == 0 && math.Signbit(x) { return "-0.0" }',
      "  return strconv.FormatFloat(x, 'f', 1, 64)",
      "}",
      "func ConcatStr(a, b string) string { return a + b }",
      "func DivNum(a, b float64) float64 { return a / b }",
      "func NegNum(a float64) float64 { return -a }",
      "func GtNum(a, b float64) bool { return a > b }",
      "func EqNum(a, b float64) bool { return a == b }",
      "",
    ].join("\n"),
  );

  writeSource(
    join(baseDir, "src", "NativeFfi.purs"),
    [
      "module NativeFfi",
      "  ( Effect",
      "  , Unit(..)",
      "  , tagValue",
      "  , printLine",
      "  , seqEffect",
      "  , showInt",
      "  , showBool",
      "  , showNum",
      "  , concatStr",
      "  , divNum",
      "  , negNum",
      "  , gtNum",
      "  , eqNum",
      "  ) where",
      "",
      "foreign import data Effect :: Type -> Type",
      "data Unit = Unit",
      "foreign import tagValue :: String -> String",
      "foreign import printLine :: String -> Effect Unit",
      "foreign import seqEffect :: Effect Unit -> Effect Unit -> Effect Unit",
      "foreign import showInt :: Int -> String",
      "foreign import showBool :: Boolean -> String",
      "foreign import showNum :: Number -> String",
      "foreign import concatStr :: String -> String -> String",
      "foreign import divNum :: Number -> Number -> Number",
      "foreign import negNum :: Number -> Number",
      "foreign import gtNum :: Number -> Number -> Boolean",
      "foreign import eqNum :: Number -> Number -> Boolean",
      "",
    ].join("\n"),
  );

  writeSource(
    join(baseDir, "src", "Util.purs"),
    [
      "module Util (Payload(..), Wrap(..), renderPayload) where",
      "import NativeFfi (concatStr, showBool, showInt, showNum, tagValue)",
      "newtype Wrap = Wrap Int",
      "data Payload = PNum Number | PRec { label :: String, ok :: Boolean, count :: Wrap }",
      "renderPayload :: Payload -> String",
      "renderPayload (PNum x) = tagValue (showNum x)",
      "renderPayload (PRec r) = case r.count of",
      '  Wrap n -> tagValue (concatStr r.label (concatStr ":" (concatStr (showBool r.ok) (concatStr ":" (showInt n)))))',
      "",
    ].join("\n"),
  );

  writeSource(
    join(baseDir, "src", "App.purs"),
    [
      "module App (main) where",
      "import NativeFfi (Effect, Unit, concatStr, divNum, eqNum, gtNum, negNum, printLine, seqEffect, showBool)",
      "import Util (Payload(..), Wrap(..), renderPayload)",
      "negZero :: Number",
      "negZero = negNum 0.0",
      "posInf :: Number",
      "posInf = divNum 1.0 0.0",
      "nanVal :: Number",
      "nanVal = divNum 0.0 0.0",
      "main :: Effect Unit",
      "main = seqEffect",
      '  (printLine (renderPayload (PRec { label: "v1", ok: true, count: Wrap 42 })))',
      '  (printLine (concatStr (renderPayload (PNum negZero)) (concatStr "|" (concatStr (showBool (gtNum posInf 100.0)) (concatStr "|" (showBool (eqNum nanVal nanVal)))))))',
      "",
    ].join("\n"),
  );
}

test(
  "gopurs persistent daemon lifecycle, mtime preservation, invalidation, and byte-exact parity",
  { skip: !existsSync(GOPURS_NATIVE) },
  () => {
    const work = mkdtempSync(join(tmpdir(), "gopurs-daemon-test-"));
    const sock = join(work, "d.sock");
    const autoSock = join(work, "auto.sock");
    try {
      createFixtureProject(work);

      // 1. Lifecycle: status (stopped) -> start -> start (idempotent) -> status (running)
      const st0 = runNative(["daemon", "status", "--socket", sock], work);
      assert.notEqual(st0.status, 0, "status before start must exit non-zero");

      const start1 = runNative(["daemon", "start", "--socket", sock], work);
      assert.equal(start1.status, 0, start1.stderr);
      assert.match(start1.stdout, /started/);

      const start2 = runNative(["daemon", "start", "--socket", sock], work);
      assert.equal(start2.status, 0, start2.stderr);
      assert.match(start2.stdout, /already running/);

      const st1 = runNative(["daemon", "status", "--socket", sock], work);
      assert.equal(st1.status, 0, st1.stderr);
      assert.match(st1.stdout, /running/);

      // 2. Initial dev build + Go binary via daemon vs cold CLI byte-exact parity
      const dOut = join(work, "out-daemon");
      const cOut = join(work, "out-cold");
      const dBin = join(work, "app-daemon");
      const cBin = join(work, "app-cold");
      const b1 = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(b1.status, 0, b1.stderr);
      const c1 = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(c1.status, 0, c1.stderr);
      assertOutputParity(dOut, cOut, "initial dev build");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "[ffi:v1:true:42]\n[ffi:-0.0]|true|false\n");
      assert.equal(execFileSync(cBin, { encoding: "utf8" }), "[ffi:v1:true:42]\n[ffi:-0.0]|true|false\n");

      // 3. No-op build via daemon must stay byte-identical and preserve .go & binary mtimes
      const mtimesBeforeNoop = collectGoMtimes(dOut);
      const binMtimeBeforeNoop = statSync(dBin).mtimeMs;
      const bNoop = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bNoop.status, 0, bNoop.stderr);
      assertOutputParity(dOut, cOut, "dev no-op");
      assert.deepEqual(collectGoMtimes(dOut), mtimesBeforeNoop, "no-op must preserve all .go mtimes");
      assert.equal(statSync(dBin).mtimeMs, binMtimeBeforeNoop, "no-op must preserve binary mtime");

      // 4. Literal 1-file edit in App.purs: byte parity + unchanged runtime.go mtime preserved
      const runtimeMtimeBeforeEdit = statSync(join(dOut, "gopurs_runtime", "runtime.go")).mtimeMs;
      const mainPath = join(work, "src", "App.purs");
      writeSource(mainPath, readFileSync(mainPath, "utf8").replace('"v1"', '"v2"'), 2);
      const bEdit = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bEdit.status, 0, bEdit.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cEdit = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cEdit.status, 0, cEdit.stderr);
      assertOutputParity(dOut, cOut, "1-file literal edit");
      assert.equal(
        statSync(join(dOut, "gopurs_runtime", "runtime.go")).mtimeMs,
        runtimeMtimeBeforeEdit,
        "1-file edit must preserve unchanged runtime.go mtime",
      );
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "[ffi:v2:true:42]\n[ffi:-0.0]|true|false\n");

      // 5. FFI .go edit invalidation
      const ffiPath = join(work, "src", "NativeFfi.go");
      writeSource(ffiPath, readFileSync(ffiPath, "utf8").replace('"[ffi:" + s + "]"', '"<ffi:" + s + ">"'), 4);
      const bFfi = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bFfi.status, 0, bFfi.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cFfi = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cFfi.status, 0, cFfi.stderr);
      assertOutputParity(dOut, cOut, "FFI .go edit");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "<ffi:v2:true:42>\n<ffi:-0.0>|true|false\n");

      // 6. Structural interface change in Util.purs
      const utilPath = join(work, "src", "Util.purs");
      const origUtil = readFileSync(utilPath, "utf8");
      writeSource(
        utilPath,
        origUtil
          .replace(
            "module Util (Payload(..), Wrap(..), renderPayload)",
            "module Util (Payload(..), Wrap(..), renderPayload, extraTag)",
          )
          .replace(
            "renderPayload (PNum x) = tagValue (showNum x)",
            'extraTag :: String\nextraTag = "E"\nrenderPayload (PNum x) = tagValue (concatStr (showNum x) extraTag)',
          ),
        5,
      );
      const bStruct = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bStruct.status, 0, bStruct.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cStruct = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cStruct.status, 0, cStruct.stderr);
      assertOutputParity(dOut, cOut, "structural interface change in Util.purs");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "<ffi:v2:true:42>\n<ffi:-0.0E>|true|false\n");

      // 7. Adding a brand-new module Extra.purs
      const extraPath = join(work, "src", "Extra.purs");
      const mainBeforeExtra = readFileSync(mainPath, "utf8");
      writeSource(extraPath, 'module Extra (suffix) where\nsuffix :: String\nsuffix = "!"\n', 6);
      writeSource(
        mainPath,
        mainBeforeExtra
          .replace("import Util", "import Extra (suffix)\nimport Util")
          .replace('"v2"', 'concatStr "v2" suffix'),
        6,
      );
      const bAdd = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bAdd.status, 0, bAdd.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cAdd = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cAdd.status, 0, cAdd.stderr);
      assertOutputParity(dOut, cOut, "adding new module Extra.purs");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "<ffi:v2!:true:42>\n<ffi:-0.0E>|true|false\n");

      // 8. Deleting module Extra.purs and removing its import
      rmSync(extraPath, { force: true });
      writeSource(mainPath, mainBeforeExtra, 7);
      const bDel = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bDel.status, 0, bDel.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cDel = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cDel.status, 0, cDel.stderr);
      assertOutputParity(dOut, cOut, "deleting module Extra.purs");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "<ffi:v2:true:42>\n<ffi:-0.0E>|true|false\n");

      // 9. Type error propagation + clean recovery
      const curUtil = readFileSync(utilPath, "utf8");
      writeSource(utilPath, curUtil + '\nbad :: Int\nbad = "not-an-int"\n', 8);
      const bErr = runNative(["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-q"], work);
      assert.notEqual(bErr.status, 0, "type error must fail via daemon");
      assert.ok(bErr.stderr.length > 0, "type error must emit diagnostics on stderr");
      writeSource(utilPath, curUtil, 10);
      const bRec = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bRec.status, 0, bRec.stderr);
      assertOutputParity(dOut, cOut, "recovery after type error");

      // 10. Mode switch --dev -> --release -> --release no-op -> --dev in the SAME output dir
      const bRel = runNative(
        ["--daemon", "--socket", sock, "--release", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bRel.status, 0, bRel.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cRel = runNative(
        ["--no-daemon", "--release", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cRel.status, 0, cRel.stderr);
      assertOutputParity(dOut, cOut, "switch to --release");

      const bRelNoop = runNative(
        ["--daemon", "--socket", sock, "--release", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bRelNoop.status, 0, bRelNoop.stderr);
      assertOutputParity(dOut, cOut, "--release no-op");

      const bBackDev = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bBackDev.status, 0, bBackDev.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cBackDev = runNative(
        ["--no-daemon", "--dev", "--force", "--main", "App", "--output", cOut, "-o", cBin, "-q"],
        work,
      );
      assert.equal(cBackDev.status, 0, cBackDev.stderr);
      assertOutputParity(dOut, cOut, "switch back to --dev");

      // 10b. Env-var toggle (GOPURS_GO_PACKAGES=0 monolithic vs default packages)
      const monoDOut = join(work, "out-mono-daemon");
      const monoCOut = join(work, "out-mono-cold");
      const bMono = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", monoDOut, "-q"],
        work,
        { GOPURS_GO_PACKAGES: "0" },
      );
      assert.equal(bMono.status, 0, bMono.stderr);
      const cMono = runNative(["--no-daemon", "--dev", "--force", "--main", "App", "--output", monoCOut, "-q"], work, {
        GOPURS_GO_PACKAGES: "0",
      });
      assert.equal(cMono.status, 0, cMono.stderr);
      assertOutputParity(monoDOut, monoCOut, "GOPURS_GO_PACKAGES=0 env forwarding");

      // 11. External rm -rf output and external binary deletion recovery
      rmSync(dOut, { recursive: true, force: true });
      rmSync(dBin, { force: true });
      const bClean = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bClean.status, 0, bClean.stderr);
      assertOutputParity(dOut, cOut, "recovery after external rm -rf output");
      assert.ok(existsSync(dBin), "output binary must be rebuilt after rm -rf");

      rmSync(dBin, { force: true });
      const bBinRec = runNative(
        ["--daemon", "--socket", sock, "--dev", "--main", "App", "--output", dOut, "-o", dBin, "-q"],
        work,
      );
      assert.equal(bBinRec.status, 0, bBinRec.stderr);
      assert.ok(existsSync(dBin), "output binary must be rebuilt when externally deleted");

      // 12. Stop explicit daemon
      const stop1 = runNative(["daemon", "stop", "--socket", sock], work);
      assert.equal(stop1.status, 0, stop1.stderr);
      assert.ok(!existsSync(sock), "socket must be unlinked after stop");

      // 13. Auto-start on --daemon without prior daemon start
      const autoOut = join(work, "out-auto");
      const bAuto = runNative(
        ["--daemon", "--socket", autoSock, "--dev", "--main", "App", "--output", autoOut, "-q"],
        work,
      );
      assert.equal(bAuto.status, 0, bAuto.stderr);
      assertOutputParity(autoOut, cOut, "auto-started daemon build");
      const stAuto = runNative(["daemon", "status", "--socket", autoSock], work);
      assert.equal(stAuto.status, 0, stAuto.stderr);
      const stopAuto = runNative(["daemon", "stop", "--socket", autoSock], work);
      assert.equal(stopAuto.status, 0, stopAuto.stderr);
      assert.ok(!existsSync(autoSock), "auto-started socket must be unlinked after stop");

      // 14. GOPURS_DAEMON=1 opt-in env var (and --no-daemon / CI=true suppression)
      const envSock = join(work, "env.sock");
      try {
        const envOut = join(work, "out-env");
        const bEnv = runNative(["--socket", envSock, "--dev", "--main", "App", "--output", envOut, "-q"], work, {
          GOPURS_DAEMON: "1",
          CI: "",
        });
        assert.equal(bEnv.status, 0, bEnv.stderr);
        assertOutputParity(envOut, cOut, "GOPURS_DAEMON=1 auto-start");
        const stEnv = runNative(["daemon", "status", "--socket", envSock], work);
        assert.equal(stEnv.status, 0, stEnv.stderr);
        const stopEnv = runNative(["daemon", "stop", "--socket", envSock], work);
        assert.equal(stopEnv.status, 0, stopEnv.stderr);

        const noDaemonOut = join(work, "out-nodaemon");
        const bNoDaemon = runNative(
          ["--no-daemon", "--socket", envSock, "--dev", "--main", "App", "--output", noDaemonOut, "-q"],
          work,
          { GOPURS_DAEMON: "1", CI: "" },
        );
        assert.equal(bNoDaemon.status, 0, bNoDaemon.stderr);
        assert.ok(!existsSync(envSock), "--no-daemon must not start daemon");

        const ciOut = join(work, "out-ci");
        const bCi = runNative(["--socket", envSock, "--dev", "--main", "App", "--output", ciOut, "-q"], work, {
          GOPURS_DAEMON: "1",
          CI: "true",
        });
        assert.equal(bCi.status, 0, bCi.stderr);
        assert.ok(!existsSync(envSock), "CI=true must not auto-start daemon via GOPURS_DAEMON=1");
      } finally {
        runNative(["daemon", "stop", "--socket", envSock], work);
      }

      // 15. LRU workspace cap (max 4 workspaces in memory)
      const lruSock = join(work, "lru.sock");
      try {
        const sLru = runNative(["daemon", "start", "--socket", lruSock], work);
        assert.equal(sLru.status, 0, sLru.stderr);
        for (let i = 1; i <= 5; i++) {
          const outDir = join(work, `out-lru-${i}`);
          const r = runNative(
            ["--daemon", "--socket", lruSock, "--dev", "--main", "App", "--output", outDir, "-q"],
            work,
          );
          assert.equal(r.status, 0, r.stderr);
        }
        const stLru = runNative(["daemon", "status", "--socket", lruSock], work);
        assert.equal(stLru.status, 0, stLru.stderr);
        const wsMatch = stLru.stdout.match(/workspaces=(\d+)/);
        assert.ok(wsMatch, `expected workspaces=N in status: ${stLru.stdout}`);
        assert.ok(Number(wsMatch[1]) <= 4, `expected LRU cap <= 4 workspaces, got ${wsMatch[1]}`);
      } finally {
        runNative(["daemon", "stop", "--socket", lruSock], work);
      }

      // 16. Idle auto-shutdown (GOPURS_DAEMON_IDLE_SECS=1)
      const idleSock = join(work, "idle.sock");
      try {
        const sIdle = runNative(["daemon", "start", "--socket", idleSock], work, {
          GOPURS_DAEMON_IDLE_SECS: "1",
        });
        assert.equal(sIdle.status, 0, sIdle.stderr);
        const stRunning = runNative(["daemon", "status", "--socket", idleSock], work);
        assert.equal(stRunning.status, 0, stRunning.stderr);
        const deadline = Date.now() + 5_000;
        while (existsSync(idleSock) && Date.now() < deadline) {
          Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 100);
        }
        assert.ok(!existsSync(idleSock), "idle daemon must auto-exit and unlink socket after GOPURS_DAEMON_IDLE_SECS");
        const stGone = runNative(["daemon", "status", "--socket", idleSock], work);
        assert.notEqual(stGone.status, 0, "status after idle auto-shutdown must exit non-zero");
      } finally {
        runNative(["daemon", "stop", "--socket", idleSock], work);
      }

      // 17. Conflicting daemon flags fail explicitly
      const conflictNoDaemon = runNative(["--daemon", "--no-daemon", "--main", "App"], work);
      assert.notEqual(conflictNoDaemon.status, 0);
      assert.match(conflictNoDaemon.stderr, /--daemon or --no-daemon/);

      const conflictWatch = runNative(["--daemon", "--watch", "--main", "App"], work);
      assert.notEqual(conflictWatch.status, 0);
      assert.match(conflictWatch.stderr, /--daemon cannot be combined with --watch/);

      // 18. JS host graceful local fallback for --daemon
      if (existsSync(GOPURS_JS)) {
        const jsWatchConflict = spawnSync(process.execPath, [GOPURS_JS, "--daemon", "--watch", "--main", "App"], {
          cwd: work,
          encoding: "utf8",
          timeout: 30_000,
          env: { ...process.env, GOWORK: "off" },
        });
        assert.notEqual(jsWatchConflict.status, 0);
        assert.match(jsWatchConflict.stderr, /--daemon cannot be combined with --watch/);

        const jsOut = join(work, "out-js-fallback");
        const jsSock = join(work, "js-never.sock");
        const jsRes = spawnSync(
          process.execPath,
          [GOPURS_JS, "--daemon", "--socket", jsSock, "--dev", "--main", "App", "--output", jsOut, "-q"],
          { cwd: work, encoding: "utf8", timeout: 60_000, env: { ...process.env, GOWORK: "off" } },
        );
        assert.equal(jsRes.status, 0, jsRes.stderr);
        assert.ok(!existsSync(jsSock), "JS host must fall back locally without creating socket");
      }
    } finally {
      runNative(["daemon", "stop", "--socket", sock], work);
      runNative(["daemon", "stop", "--socket", autoSock], work);
      rmSync(work, { recursive: true, force: true });
    }
  },
);

test(
  "gopurs daemon invalidates nested new dirs, newly imported pruned modules, and wiped output",
  { skip: !existsSync(GOPURS_NATIVE) },
  () => {
    const work = mkdtempSync(join(tmpdir(), "gopurs-daemon-inval-"));
    const sock = join(work, "inval.sock");
    try {
      mkdirSync(join(work, "src", "App"), { recursive: true });
      writeSource(join(work, "spago.yaml"), "package:\n  name: daemon-inval-fixture\n  dependencies: []\n");
      writeSource(
        join(work, "src", "App", "Io.go"),
        [
          "package io",
          'import "fmt"',
          "func PrintLine(s string) { fmt.Println(s) }",
          "func ConcatStr(a, b string) string { return a + b }",
          "",
        ].join("\n"),
      );
      writeSource(
        join(work, "src", "App", "Io.purs"),
        [
          "module App.Io (Effect, Unit(..), printLine, concatStr) where",
          "foreign import data Effect :: Type -> Type",
          "data Unit = Unit",
          "foreign import printLine :: String -> Effect Unit",
          "foreign import concatStr :: String -> String -> String",
          "",
        ].join("\n"),
      );
      writeSource(
        join(work, "src", "App", "Dormant.purs"),
        ["module App.Dormant (label) where", "label :: String", 'label = "dormant-v1"', ""].join("\n"),
      );
      writeSource(
        join(work, "src", "App", "Main.purs"),
        [
          "module App.Main (main) where",
          "import App.Io (Effect, Unit, printLine)",
          "main :: Effect Unit",
          'main = printLine "base"',
          "",
        ].join("\n"),
      );

      const dOut = join(work, "out-daemon");
      const cOut = join(work, "out-cold");
      const dBin = join(work, "app-daemon");
      const cBin = join(work, "app-cold");
      const baseFlags = [
        "--daemon",
        "--socket",
        sock,
        "--dev",
        "--main",
        "App.Main",
        "--output",
        dOut,
        "-o",
        dBin,
        "-q",
      ];
      const coldFlags = ["--no-daemon", "--dev", "--force", "--main", "App.Main", "--output", cOut, "-o", cBin, "-q"];

      const b0 = runNative(baseFlags, work);
      assert.equal(b0.status, 0, b0.stderr);
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "base\n");

      // 1. Import an already-existing pruned dormant module, then edit it.
      writeSource(
        join(work, "src", "App", "Main.purs"),
        [
          "module App.Main (main) where",
          "import App.Io (Effect, Unit, printLine)",
          "import App.Dormant (label)",
          "main :: Effect Unit",
          "main = printLine label",
          "",
        ].join("\n"),
        2,
      );
      const b1 = runNative(baseFlags, work);
      assert.equal(b1.status, 0, b1.stderr);
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "dormant-v1\n");

      writeSource(
        join(work, "src", "App", "Dormant.purs"),
        ["module App.Dormant (label) where", "label :: String", 'label = "dormant-v2"', ""].join("\n"),
        4,
      );
      const b2 = runNative(baseFlags, work);
      assert.equal(b2.status, 0, b2.stderr);
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "dormant-v2\n");

      // 2. Create a brand-new sibling nested directory under src/ (no direct .purs in src/).
      mkdirSync(join(work, "src", "Feature", "Deep"), { recursive: true });
      writeSource(
        join(work, "src", "Feature", "Deep", "Helper.purs"),
        ["module Feature.Deep.Helper (msg) where", "msg :: String", 'msg = "nested-v1"', ""].join("\n"),
        6,
      );
      writeSource(
        join(work, "src", "App", "Main.purs"),
        [
          "module App.Main (main) where",
          "import App.Io (Effect, Unit, concatStr, printLine)",
          "import App.Dormant (label)",
          "import Feature.Deep.Helper (msg)",
          "main :: Effect Unit",
          'main = printLine (concatStr label (concatStr ":" msg))',
          "",
        ].join("\n"),
        8,
      );
      const b3 = runNative(baseFlags, work);
      assert.equal(b3.status, 0, b3.stderr);
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "dormant-v2:nested-v1\n");

      writeSource(
        join(work, "src", "Feature", "Deep", "Helper.purs"),
        ["module Feature.Deep.Helper (msg) where", "msg :: String", 'msg = "nested-v2"', ""].join("\n"),
        10,
      );
      const b4 = runNative(baseFlags, work);
      assert.equal(b4.status, 0, b4.stderr);
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "dormant-v2:nested-v2\n");

      // 3. Wipe output/ while daemon stays warm and verify byte-exact rebuild parity.
      rmSync(dOut, { recursive: true, force: true });
      const bWiped = runNative(baseFlags, work);
      assert.equal(bWiped.status, 0, bWiped.stderr);
      rmSync(cOut, { recursive: true, force: true });
      const cWiped = runNative(coldFlags, work);
      assert.equal(cWiped.status, 0, cWiped.stderr);
      assertOutputParity(dOut, cOut, "wiped output rebuild");
      assert.equal(execFileSync(dBin, { encoding: "utf8" }), "dormant-v2:nested-v2\n");
    } finally {
      runNative(["daemon", "stop", "--socket", sock], work);
      rmSync(work, { recursive: true, force: true });
    }
  },
);

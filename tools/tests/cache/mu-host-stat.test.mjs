import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, statSync, utimesSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { statFilesPar as jsStatFilesPar } from "../../../src/Gopurs/Frontend/MuHost.js";
import { runGo, temporaryDirectory } from "../../lib/go.mjs";

const muHostGoPath = new URL("../../../src/Gopurs/Frontend/MuHost.go", import.meta.url);
const muHostRsPath = new URL("../../../src/Gopurs/Frontend/MuHost.rs", import.meta.url);

test("MuHost.statFilesPar invalidates same-size same-mtime edits and matches across JS and Go hosts", (t) => {
  const dir = temporaryDirectory(t, "gopurs-muhost-stat-");
  const modDir = join(dir, "probe");
  mkdirSync(join(modDir, "muhost"), { recursive: true });
  writeFileSync(join(modDir, "go.mod"), "module statprobe\n\ngo 1.22\n");
  writeFileSync(
    join(modDir, "muhost/muhost.go"),
    readFileSync(muHostGoPath, "utf8").replace("package Gopurs_Frontend_MuHost", "package muhost"),
  );
  writeFileSync(
    join(modDir, "main.go"),
    `package main
import (
	"encoding/json"
	"fmt"
	"os"
	"statprobe/muhost"
)
func main() {
	res := muhost.StatFilesPar(os.Args[1:])
	b, err := json.Marshal(res)
	if err != nil { panic(err) }
	fmt.Println(string(b))
}
`,
  );
  const goBin = join(dir, "statprobe");
  runGo(modDir, ["build", "-o", goBin, "."]);
  const runGoProbe = (paths, extraEnv = {}) =>
    JSON.parse(execFileSync(goBin, paths, { encoding: "utf8", env: { ...process.env, ...extraEnv } }));

  const target = join(dir, "Left.purs");
  writeFileSync(target, "leftEval p = score p + 13\n");
  // Set an older fixed mtime so the file is outside the 2-second coarse window.
  const fixedTime = new Date(Date.now() - 10_000);
  utimesSync(target, fixedTime, fixedTime);

  const missing = join(dir, "Missing.purs");
  const jsBefore = jsStatFilesPar([target, missing])();
  const goBefore = runGoProbe([target, missing]);

  assert.equal(jsBefore[0].exists, true);
  assert.equal(jsBefore[1].exists, false);
  assert.equal(goBefore[0].Exists, true);
  assert.equal(goBefore[1].Exists, false);
  assert.equal(
    goBefore[0].MtimeNs,
    jsBefore[0].mtimeNs,
    "JS and Go hosts must produce identical opaque stat tokens for the same file",
  );
  assert.match(jsBefore[0].mtimeNs, /^\d+:\d+:\d+:\d+$/);

  // Overwrite with identical byte length ("13" -> "15") and reset exact mtime.
  const oldStat = statSync(target);
  writeFileSync(target, "leftEval p = score p + 15\n");
  utimesSync(target, oldStat.atime, oldStat.mtime);
  assert.equal(statSync(target).size, oldStat.size);
  assert.equal(statSync(target).mtimeMs, oldStat.mtimeMs);

  const jsAfter = jsStatFilesPar([target])();
  const goAfter = runGoProbe([target]);
  assert.equal(goAfter[0].MtimeNs, jsAfter[0].mtimeNs, "JS and Go tokens must still match after rewrite");
  assert.notEqual(
    jsAfter[0].mtimeNs,
    jsBefore[0].mtimeNs,
    "same-size same-mtime edit must invalidate MuHost stat token via kernel ctime",
  );

  // GOPURS_DISABLE_STAT_CACHE=1 forces content-hashed tokens on both hosts.
  const expectedSha = "sha256:" + createHash("sha256").update(readFileSync(target)).digest("hex");
  const prevDisable = process.env.GOPURS_DISABLE_STAT_CACHE;
  process.env.GOPURS_DISABLE_STAT_CACHE = "1";
  try {
    const jsHashed = jsStatFilesPar([target])();
    const goHashed = runGoProbe([target], { GOPURS_DISABLE_STAT_CACHE: "1" });
    assert.equal(jsHashed[0].mtimeNs, expectedSha);
    assert.equal(goHashed[0].MtimeNs, expectedSha);
  } finally {
    if (prevDisable === undefined) delete process.env.GOPURS_DISABLE_STAT_CACHE;
    else process.env.GOPURS_DISABLE_STAT_CACHE = prevDisable;
  }

  // Verify MuHost.rs implements the matching ctime + ino + dev + sha256 fallback contract.
  const rsSource = readFileSync(muHostRsPath, "utf8");
  assert.match(rsSource, /fn stat_file_token\(/);
  assert.match(rsSource, /GOPURS_DISABLE_STAT_CACHE/);
  assert.match(rsSource, /info\.ctime\(\)/);
  assert.match(rsSource, /info\.ino\(\)/);
  assert.match(rsSource, /info\.dev\(\)/);
});

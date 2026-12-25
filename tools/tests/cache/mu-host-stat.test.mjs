import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  mkdirSync,
  readFileSync,
  statSync,
  symlinkSync,
  utimesSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { test } from "node:test";
import { statFilesPar as jsStatFilesPar } from "../../../src/Gopurs/Frontend/MuHost.js";
import { runGo, temporaryDirectory } from "../../lib/go.mjs";

const muHostJsPath = new URL("../../../src/Gopurs/Frontend/MuHost.js", import.meta.url);
const muHostGoPath = new URL("../../../src/Gopurs/Frontend/MuHost.go", import.meta.url);
const muHostRsPath = new URL("../../../src/Gopurs/Frontend/MuHost.rs", import.meta.url);

// Extract a top-level brace-delimited Rust item verbatim from MuHost.rs so the
// rustc probe executes the exact source definitions rather than regex matches.
function extractRustItem(source, signaturePrefix) {
  const start = source.indexOf(signaturePrefix);
  assert.notEqual(start, -1, `Could not find "${signaturePrefix}" in MuHost.rs`);
  const openBrace = source.indexOf("{", start);
  assert.notEqual(openBrace, -1, `Could not find opening brace for "${signaturePrefix}"`);
  let depth = 0;
  let inString = false;
  let inLineComment = false;
  for (let i = openBrace; i < source.length; i += 1) {
    const ch = source[i];
    if (inLineComment) {
      if (ch === "\n") inLineComment = false;
      continue;
    }
    if (inString) {
      if (ch === "\\") {
        i += 1;
      } else if (ch === '"') {
        inString = false;
      }
      continue;
    }
    if (ch === "/" && source[i + 1] === "/") {
      inLineComment = true;
      i += 1;
      continue;
    }
    if (ch === '"') {
      inString = true;
      continue;
    }
    if (ch === "{") depth += 1;
    else if (ch === "}") {
      depth -= 1;
      if (depth === 0) return source.slice(start, i + 1);
    }
  }
  throw new Error(`Unterminated Rust item "${signaturePrefix}" in MuHost.rs`);
}

function buildRustProbe(dir, rsSource) {
  const rustcCheck = spawnSync("rustc", ["--version"], { encoding: "utf8" });
  if (rustcCheck.status !== 0) return null;

  const statItemDef = extractRustItem(rsSource, "pub struct StatItem {");
  const coarseFnDef = extractRustItem(rsSource, "fn is_coarse_racily_clean(");
  const statTokenDef = extractRustItem(rsSource, "fn stat_file_token(");
  const statParDef = extractRustItem(rsSource, "pub fn statFilesPar(");
  const fileStampDef = extractRustItem(rsSource, "fn file_stamp_token(");

  const probeSource = `
// Parse-check the entire MuHost.rs file with the real rustc parser so any
// syntax error anywhere in MuHost.rs fails this test immediately.
#[cfg(any())]
#[allow(dead_code, non_snake_case, unused_imports)]
mod muhost_full_syntax_check {
${rsSource}
}

use std::sync::Mutex;
use std::time::UNIX_EPOCH;

// Minimal pure-std SHA-256 and hex helpers matching sha2::Sha256 + hex::encode.
struct Sha256;
impl Sha256 {
    fn digest(data: &[u8]) -> [u8; 32] {
        const K: [u32; 64] = [
            0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
            0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
            0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
            0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
            0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
            0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
            0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
            0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
        ];
        let mut h: [u32; 8] = [
            0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
            0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
        ];
        let bit_len = (data.len() as u64) * 8;
        let mut msg = data.to_vec();
        msg.push(0x80);
        while msg.len() % 64 != 56 {
            msg.push(0);
        }
        msg.extend_from_slice(&bit_len.to_be_bytes());
        for chunk in msg.chunks_exact(64) {
            let mut w = [0u32; 64];
            for i in 0..16 {
                w[i] = u32::from_be_bytes([chunk[4 * i], chunk[4 * i + 1], chunk[4 * i + 2], chunk[4 * i + 3]]);
            }
            for i in 16..64 {
                let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
                let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
                w[i] = w[i - 16].wrapping_add(s0).wrapping_add(w[i - 7]).wrapping_add(s1);
            }
            let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh] = h;
            for i in 0..64 {
                let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
                let ch = (e & f) ^ ((!e) & g);
                let t1 = hh.wrapping_add(s1).wrapping_add(ch).wrapping_add(K[i]).wrapping_add(w[i]);
                let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
                let maj = (a & b) ^ (a & c) ^ (b & c);
                let t2 = s0.wrapping_add(maj);
                hh = g; g = f; f = e; e = d.wrapping_add(t1);
                d = c; c = b; b = a; a = t1.wrapping_add(t2);
            }
            h[0] = h[0].wrapping_add(a); h[1] = h[1].wrapping_add(b);
            h[2] = h[2].wrapping_add(c); h[3] = h[3].wrapping_add(d);
            h[4] = h[4].wrapping_add(e); h[5] = h[5].wrapping_add(f);
            h[6] = h[6].wrapping_add(g); h[7] = h[7].wrapping_add(hh);
        }
        let mut out = [0u8; 32];
        for (i, word) in h.iter().enumerate() {
            out[4 * i..4 * i + 4].copy_from_slice(&word.to_be_bytes());
        }
        out
    }
}

mod hex {
    pub fn encode(bytes: impl AsRef<[u8]>) -> String {
        const HEX: &[u8; 16] = b"0123456789abcdef";
        let b = bytes.as_ref();
        let mut s = String::with_capacity(b.len() * 2);
        for &x in b {
            s.push(HEX[(x >> 4) as usize] as char);
            s.push(HEX[(x & 0x0f) as usize] as char);
        }
        s
    }
}

fn parallel_for<F: Fn(usize) + Sync>(n: usize, _seq_threshold: usize, f: F) {
    for i in 0..n {
        f(i);
    }
}

#[allow(non_snake_case)]
${statItemDef}

${coarseFnDef}

${statTokenDef}

#[allow(non_snake_case)]
${statParDef}

${fileStampDef}

fn json_escape(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for ch in s.chars() {
        match ch {
            '"' => out.push_str("\\\\\\""),
            '\\\\' => out.push_str("\\\\\\\\"),
            '\\n' => out.push_str("\\\\n"),
            '\\r' => out.push_str("\\\\r"),
            '\\t' => out.push_str("\\\\t"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    if args.is_empty() {
        panic!("expected mode argument");
    }
    match args[0].as_str() {
        "stat" => {
            let items = statFilesPar(&args[1..]);
            print!("[");
            for (idx, it) in items.iter().enumerate() {
                if idx > 0 { print!(","); }
                print!(
                    "{{\\"path\\":{},\\"exists\\":{},\\"mtimeNs\\":{},\\"size\\":{}}}",
                    json_escape(&it.path),
                    it.exists,
                    json_escape(&it.mtimeNs),
                    it.size
                );
            }
            println!("]");
        }
        "stamp" => {
            println!("{}", file_stamp_token(&args[1]));
        }
        "coarse" => {
            let mtime_ns: i64 = args[1].parse().unwrap();
            let ctime_ns: i64 = args[2].parse().unwrap();
            let now_ns: i128 = args[3].parse().unwrap();
            println!("{}", is_coarse_racily_clean(mtime_ns, ctime_ns, now_ns));
        }
        other => panic!("unknown mode: {other}"),
    }
}
`;

  const rsProbeFile = join(dir, "muhost_probe.rs");
  const rsProbeBin = join(dir, "muhost_probe_rs");
  writeFileSync(rsProbeFile, probeSource, "utf8");
  const buildRes = spawnSync("rustc", ["--edition", "2024", "-O", "-o", rsProbeBin, rsProbeFile], {
    encoding: "utf8",
  });
  if (buildRes.status !== 0) {
    throw new Error(`rustc probe failed to compile MuHost.rs:\n${buildRes.stderr}`);
  }
  return rsProbeBin;
}

test("MuHost.statFilesPar, coarse guard, and sibling caches have 3-way Go/JS/Rust parity", async (t) => {
  const dir = temporaryDirectory(t, "gopurs-muhost-stat-");

  // 1. Build Go probe exposing StatFilesPar, isCoarseRacilyClean, fileStampToken, and RunGoBuild.
  const modDir = join(dir, "go-probe");
  mkdirSync(join(modDir, "muhost"), { recursive: true });
  writeFileSync(join(modDir, "go.mod"), "module statprobe\n\ngo 1.22\n");
  writeFileSync(
    join(modDir, "muhost/muhost.go"),
    readFileSync(muHostGoPath, "utf8")
      .replace("package Gopurs_Frontend_MuHost", "package muhost")
      .concat(
        `\nfunc ExportedIsCoarseRacilyClean(mtimeNs, ctimeNs, nowNs int64) bool { return isCoarseRacilyClean(mtimeNs, ctimeNs, nowNs) }\n` +
          `func ExportedFileStampToken(path string) string { return fileStampToken(path) }\n`,
      ),
  );
  writeFileSync(
    join(modDir, "main.go"),
    `package main
import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"statprobe/muhost"
)
func main() {
	switch os.Args[1] {
	case "stat":
		res := muhost.StatFilesPar(os.Args[2:])
		b, err := json.Marshal(res)
		if err != nil { panic(err) }
		fmt.Println(string(b))
	case "stamp":
		fmt.Println(muhost.ExportedFileStampToken(os.Args[2]))
	case "coarse":
		m, _ := strconv.ParseInt(os.Args[2], 10, 64)
		c, _ := strconv.ParseInt(os.Args[3], 10, 64)
		n, _ := strconv.ParseInt(os.Args[4], 10, 64)
		fmt.Println(muhost.ExportedIsCoarseRacilyClean(m, c, n))
	case "gobuild":
		res := muhost.RunGoBuild(os.Args[2], os.Args[3], false)
		b, err := json.Marshal(res)
		if err != nil { panic(err) }
		fmt.Println(string(b))
	default:
		panic("unknown mode: " + os.Args[1])
	}
}
`,
  );
  const goBin = join(dir, "statprobe-go");
  runGo(modDir, ["build", "-o", goBin, "."]);
  const runGoProbe = (args, extraEnv = {}) =>
    execFileSync(goBin, args, { encoding: "utf8", env: { ...process.env, ...extraEnv } }).trim();

  // 2. Load JS coarse-guard helper without adding extra FFI exports to MuHost.js.
  const jsProbePath = join(dir, "muhost-probe.mjs");
  writeFileSync(
    jsProbePath,
    readFileSync(muHostJsPath, "utf8") + "\nexport { isCoarseRacilyClean as __testIsCoarseRacilyClean };\n",
  );
  const jsProbeMod = await import(pathToFileURL(jsProbePath).href);

  // 3. Build real Rust probe from MuHost.rs when rustc is available.
  const rsSource = readFileSync(muHostRsPath, "utf8");
  const rsBin = buildRustProbe(dir, rsSource);
  assert.ok(rsBin, "rustc must be available to verify MuHost.rs compilation and parity");
  const runRsProbe = (args, extraEnv = {}) =>
    execFileSync(rsBin, args, { encoding: "utf8", env: { ...process.env, ...extraEnv } }).trim();

  const normalizeGo = (items) =>
    items.map((it) => ({ path: it.Path, exists: it.Exists, mtimeNs: it.MtimeNs, size: it.Size }));

  const statAllThree = (paths, extraEnv = {}) => {
    const prevDisable = process.env.GOPURS_DISABLE_STAT_CACHE;
    if ("GOPURS_DISABLE_STAT_CACHE" in extraEnv) {
      process.env.GOPURS_DISABLE_STAT_CACHE = extraEnv.GOPURS_DISABLE_STAT_CACHE;
    }
    let js;
    try {
      js = jsStatFilesPar(paths)();
    } finally {
      if (prevDisable === undefined) delete process.env.GOPURS_DISABLE_STAT_CACHE;
      else process.env.GOPURS_DISABLE_STAT_CACHE = prevDisable;
    }
    const go = normalizeGo(JSON.parse(runGoProbe(["stat", ...paths], extraEnv)));
    const rs = JSON.parse(runRsProbe(["stat", ...paths], extraEnv));
    assert.deepEqual(go, js, "Go and JS StatFilesPar results must match identically");
    assert.deepEqual(rs, js, "Rust and JS StatFilesPar results must match identically");
    return js;
  };

  // --- Core same-size same-mtime invalidation across JS, Go, and Rust ---
  const target = join(dir, "Left.purs");
  writeFileSync(target, "leftEval p = score p + 13\n");
  const fixedSec = Math.floor(Date.now() / 1000) - 60;
  utimesSync(target, fixedSec, fixedSec);

  const missing = join(dir, "Missing.purs");
  const before = statAllThree([target, missing]);
  assert.equal(before[0].exists, true);
  assert.equal(before[1].exists, false);
  assert.equal(before[1].mtimeNs, "");
  assert.match(before[0].mtimeNs, /^-?\d+:-?\d+:\d+:\d+$/);

  const goStampBefore = runGoProbe(["stamp", target]);
  const rsStampBefore = runRsProbe(["stamp", target]);
  assert.equal(goStampBefore, rsStampBefore, "Go and Rust fileStampToken must match");
  assert.equal(goStampBefore, `${before[0].size}:${before[0].mtimeNs}`);

  // Overwrite with identical byte length ("13" -> "15") and exact same nanosecond mtime.
  const oldBigStat = statSync(target, { bigint: true });
  writeFileSync(target, "leftEval p = score p + 15\n");
  utimesSync(target, fixedSec, fixedSec);
  const newBigStat = statSync(target, { bigint: true });
  assert.equal(newBigStat.size, oldBigStat.size);
  assert.equal(newBigStat.mtimeNs, oldBigStat.mtimeNs);

  const after = statAllThree([target]);
  assert.notEqual(
    after[0].mtimeNs,
    before[0].mtimeNs,
    "same-size same-mtime edit must invalidate MuHost stat token via kernel ctime",
  );
  const goStampAfter = runGoProbe(["stamp", target]);
  const rsStampAfter = runRsProbe(["stamp", target]);
  assert.equal(goStampAfter, rsStampAfter);
  assert.notEqual(goStampAfter, goStampBefore, "fileStampToken must invalidate on same-size same-mtime edit");

  // --- GOPURS_DISABLE_STAT_CACHE=1 across all 3 hosts and fileStampToken ---
  const expectedSha = "sha256:" + createHash("sha256").update(readFileSync(target)).digest("hex");
  const hashed = statAllThree([target], { GOPURS_DISABLE_STAT_CACHE: "1" });
  assert.equal(hashed[0].mtimeNs, expectedSha);
  assert.equal(
    runGoProbe(["stamp", target], { GOPURS_DISABLE_STAT_CACHE: "1" }),
    `${after[0].size}:${expectedSha}`,
  );
  assert.equal(
    runRsProbe(["stamp", target], { GOPURS_DISABLE_STAT_CACHE: "1" }),
    `${after[0].size}:${expectedSha}`,
  );

  // --- Edge cases: pre-1970 negative mtime, empty, Unicode+NUL, symlink, dir, chmod 000 ---
  const pre1970 = join(dir, "pre1970.purs");
  writeFileSync(pre1970, "pre1970\n");
  utimesSync(pre1970, new Date(-500), new Date(-500));

  const emptyFile = join(dir, "empty.purs");
  writeFileSync(emptyFile, "");
  utimesSync(emptyFile, fixedSec, fixedSec);

  const binaryFile = join(dir, "unicode-nul.bin");
  writeFileSync(binaryFile, Buffer.from([0x68, 0xc3, 0xa9, 0x00, 0xf0, 0x9f, 0x9a, 0x80, 0xff]));
  utimesSync(binaryFile, fixedSec, fixedSec);

  const linkFile = join(dir, "link.purs");
  symlinkSync(target, linkFile);

  const subDir = join(dir, "subdir");
  mkdirSync(subDir);

  const unreadable = join(dir, "unreadable.purs");
  writeFileSync(unreadable, "secret\n");
  utimesSync(unreadable, fixedSec, fixedSec);
  chmodSync(unreadable, 0o000);
  t.after(() => {
    try {
      chmodSync(unreadable, 0o644);
    } catch {}
  });

  const edgePaths = [pre1970, emptyFile, binaryFile, linkFile, subDir, unreadable, missing];
  const edgeNormal = statAllThree(edgePaths);
  assert.ok(edgeNormal[0].mtimeNs.startsWith("-500000000:"), `expected negative pre-1970 mtime: ${edgeNormal[0].mtimeNs}`);
  assert.equal(edgeNormal[1].size, 0);
  assert.equal(edgeNormal[3].mtimeNs, after[0].mtimeNs, "symlink token must follow target");

  const edgeHashed = statAllThree(edgePaths, { GOPURS_DISABLE_STAT_CACHE: "1" });
  assert.equal(
    edgeHashed[1].mtimeNs,
    "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  );
  assert.equal(
    edgeHashed[2].mtimeNs,
    "sha256:" + createHash("sha256").update(readFileSync(binaryFile)).digest("hex"),
  );
  assert.equal(edgeHashed[4].mtimeNs, "", "directory read under hash mode returns empty token cleanly");
  assert.equal(edgeHashed[5].mtimeNs, "", "unreadable chmod-000 file under hash mode returns empty token cleanly");

  // --- Coarse-granularity 2-second racily-clean guard (ctime AND mtime) across all 3 hosts ---
  const nowSec = BigInt(Math.floor(Date.now() / 1000)) * 1_000_000_000n;
  const oldSec = nowSec - 10_000_000_000n;
  const futureSec = nowSec + 5_000_000_000n;
  const coarseCases = [
    // Preserved older mtime with fresh coarse ctime (git checkout / rsync -t / utimesSync on 1s FS)
    { label: "old-mtime-fresh-ctime", m: oldSec, c: nowSec, now: nowSec, want: true },
    // Fresh coarse mtime with old coarse ctime
    { label: "fresh-mtime-old-ctime", m: nowSec, c: oldSec, now: nowSec, want: true },
    // Future coarse ctime (clock skew)
    { label: "old-mtime-future-ctime", m: oldSec, c: futureSec, now: nowSec, want: true },
    // Both coarse timestamps well outside 2s window
    { label: "both-old-coarse", m: oldSec, c: oldSec, now: nowSec, want: false },
    // Pre-1970 negative mtime with old coarse ctime (no overflow)
    { label: "pre1970-mtime-old-ctime", m: -500_000_000n, c: oldSec, now: nowSec, want: false },
    // Sub-millisecond ctime indicates high-resolution filesystem
    { label: "subms-ctime", m: oldSec, c: nowSec + 123n, now: nowSec, want: false },
  ];
  for (const tc of coarseCases) {
    const jsGot = jsProbeMod.__testIsCoarseRacilyClean(tc.m, tc.c, tc.now);
    const goGot = runGoProbe(["coarse", String(tc.m), String(tc.c), String(tc.now)]) === "true";
    const rsGot = runRsProbe(["coarse", String(tc.m), String(tc.c), String(tc.now)]) === "true";
    assert.equal(jsGot, tc.want, `JS coarse guard failed for ${tc.label}`);
    assert.equal(goGot, tc.want, `Go coarse guard failed for ${tc.label}`);
    assert.equal(rsGot, tc.want, `Rust coarse guard failed for ${tc.label}`);
  }

  // --- RunGoBuild goBuildStamp invalidates on same-size same-mtime binary replacement ---
  const goOutDir = join(dir, "go-out");
  mkdirSync(join(goOutDir, "main"), { recursive: true });
  mkdirSync(join(goOutDir, ".gopurs-cache"), { recursive: true });
  writeFileSync(join(goOutDir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(goOutDir, "main/main.go"), 'package main\nimport "fmt"\nfunc main() { fmt.Println("ok-bin") }\n');
  writeFileSync(join(goOutDir, ".gopurs-cache/outputs-digest-v1"), "a".repeat(64) + "\n");
  const outBin = join(dir, "built-app");

  const runGoProbeWithStderr = (args, extraEnv = {}) => {
    const res = spawnSync(goBin, args, { encoding: "utf8", env: { ...process.env, ...extraEnv } });
    assert.equal(res.status, 0, `go probe failed: ${res.stderr}`);
    return { stdout: res.stdout.trim(), stderr: res.stderr };
  };

  const build1 = runGoProbeWithStderr(["gobuild", goOutDir, outBin]);
  assert.equal(JSON.parse(build1.stdout).Ok, true, `initial RunGoBuild failed: ${build1.stdout}`);
  assert.equal(execFileSync(outBin, [], { encoding: "utf8" }).trim(), "ok-bin");

  // Re-stamp built binary with a whole-second mtime and verify RunGoBuild hits
  // the cached binary when go-build-stamp-v1.json matches the stat token.
  const stampPath = join(goOutDir, ".gopurs-cache/go-build-stamp-v1.json");
  const stampJson = JSON.parse(readFileSync(stampPath, "utf8"));
  assert.ok(typeof stampJson.t === "string" && stampJson.t.includes(":"), "go-build-stamp must record statFileToken");
  const binSize = statSync(outBin).size;
  const binMtimeSec = Math.floor(Date.now() / 1000) - 60;
  utimesSync(outBin, binMtimeSec, binMtimeSec);
  const binTok = statAllThree([outBin])[0].mtimeNs;
  writeFileSync(stampPath, JSON.stringify({ ...stampJson, s: binSize, t: binTok }));

  const buildHit = runGoProbeWithStderr(["gobuild", goOutDir, outBin]);
  assert.equal(JSON.parse(buildHit.stdout).Ok, true);
  assert.match(buildHit.stderr, /\(cached binary\)/, "matching stat token should hit cached binary");

  // Overwrite outBin in-place with identical byte size and restore exact mtime;
  // also change main/main.go (keeping outputs-digest-v1 constant) so go build
  // emits a new executable if and only if RunGoBuild invalidates its stamp.
  writeFileSync(join(goOutDir, "main/main.go"), 'package main\nimport "fmt"\nfunc main() { fmt.Println("rebuilt") }\n');
  const tamperedBin = Buffer.from(readFileSync(outBin));
  const markerIdx = tamperedBin.indexOf(Buffer.from("ok-bin"));
  assert.ok(markerIdx >= 0, "expected ok-bin payload in built Go binary");
  Buffer.from("no-bin").copy(tamperedBin, markerIdx);
  writeFileSync(outBin, tamperedBin);
  utimesSync(outBin, binMtimeSec, binMtimeSec);
  assert.equal(statSync(outBin).size, binSize);
  assert.equal(statSync(outBin, { bigint: true }).mtimeNs, BigInt(binMtimeSec) * 1_000_000_000n);

  // RunGoBuild MUST detect the ctime change (not hit cached binary) and rebuild.
  const build2 = runGoProbeWithStderr(["gobuild", goOutDir, outBin]);
  assert.equal(JSON.parse(build2.stdout).Ok, true, `rebuild after same-mtime tamper failed: ${build2.stdout}`);
  assert.doesNotMatch(build2.stderr, /\(cached binary\)/, "same-size same-mtime tamper must invalidate goBuildStamp");
  assert.equal(
    execFileSync(outBin, [], { encoding: "utf8" }).trim(),
    "rebuilt",
    "RunGoBuild failed to rebuild binary after same-size same-mtime overwrite",
  );
});

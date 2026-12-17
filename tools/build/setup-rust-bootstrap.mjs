#!/usr/bin/env node
// Fetch the pinned purust compiler and purust-* Rust FFI libraries needed by
// tools/build/build-native-rust.sh in CI and reproducible source builds.
import { execFile } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { join, resolve } from "node:path";
import { promisify } from "node:util";
import { fileURLToPath } from "node:url";

const execFileAsync = promisify(execFile);
const ROOT = fileURLToPath(new URL("../../", import.meta.url));
const SHA_RE = /^[a-f0-9]{40}$/;
const URL_RE = /^https:\/\/github\.com\/[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+(?:\.git)?$/;

function parseArgs(argv) {
  const opts = {
    purustDir: "",
    libsDir: "",
    all: false,
    jobs: 8,
  };
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--help" || arg === "-h") {
      console.log(
        "Usage: node tools/build/setup-rust-bootstrap.mjs --purust-dir <dir> --libs-dir <dir> [--all] [--jobs <n>]",
      );
      process.exit(0);
    } else if (arg === "--purust-dir" && argv[i + 1]) {
      opts.purustDir = resolve(argv[++i]);
    } else if (arg === "--libs-dir" && argv[i + 1]) {
      opts.libsDir = resolve(argv[++i]);
    } else if (arg === "--all") {
      opts.all = true;
    } else if (arg === "--jobs" && argv[i + 1]) {
      opts.jobs = Math.max(1, Number.parseInt(argv[++i], 10) || 8);
    } else {
      throw new Error(`Unknown or incomplete option: ${arg}`);
    }
  }
  if (!opts.purustDir || !opts.libsDir) {
    throw new Error("--purust-dir and --libs-dir are required");
  }
  return opts;
}

async function git(args, cwd) {
  const { stdout } = await execFileAsync("git", args, { cwd, maxBuffer: 16 * 1024 * 1024 });
  return stdout.trim();
}

async function fetchPinnedRepo(label, { url, rev }, dest) {
  if (!URL_RE.test(url ?? "") || !SHA_RE.test(rev ?? "")) {
    throw new Error(`Invalid source pin for ${label}: ${JSON.stringify({ url, rev })}`);
  }
  if (existsSync(join(dest, ".git"))) {
    const actual = await git(["rev-parse", "HEAD"], dest);
    const dirty = await git(["status", "--porcelain"], dest);
    if (actual === rev && !dirty) return false;
    rmSync(dest, { recursive: true, force: true });
  }
  mkdirSync(dest, { recursive: true });
  await git(["init", "-q"], dest);
  await git(["remote", "add", "origin", url], dest);
  await git(["fetch", "--depth", "1", "origin", rev], dest);
  await git(["checkout", "-q", "FETCH_HEAD"], dest);
  const actual = await git(["rev-parse", "HEAD"], dest);
  if (actual !== rev) {
    throw new Error(`Checked out ${label} at ${actual}, expected ${rev}`);
  }
  return true;
}

const opts = parseArgs(process.argv.slice(2));
const manifest = JSON.parse(readFileSync(join(ROOT, "bootstrap-sources.json"), "utf8"));
const purustPin = manifest.rustHost?.purust;
if (!purustPin) {
  throw new Error("bootstrap-sources.json is missing rustHost.purust pin");
}

const fetchedPurust = await fetchPinnedRepo("purust", purustPin, opts.purustDir);
console.log(`[rust-bootstrap] purust ${purustPin.rev.slice(0, 12)} (${fetchedPurust ? "cloned" : "cached"})`);

const purustJs = join(opts.purustDir, "bin/purust.js");
if (!existsSync(purustJs)) {
  throw new Error(`Pinned purust checkout is missing bin/purust.js: ${purustJs}`);
}

const purustManifest = JSON.parse(readFileSync(join(opts.purustDir, "bootstrap-sources.json"), "utf8"));
const allLibraries = Object.entries(purustManifest.libraries ?? {});
if (allLibraries.length === 0) {
  throw new Error("Pinned purust bootstrap-sources.json declares no libraries");
}

let selected = allLibraries;
if (!opts.all) {
  const lock = JSON.parse(readFileSync(join(ROOT, "spago.lock"), "utf8"));
  const needed = new Set(Object.keys(lock.packages ?? {}));
  selected = allLibraries.filter(([name]) => needed.has(name));
}

mkdirSync(opts.libsDir, { recursive: true });
let nextIndex = 0;
let cloned = 0;

async function worker() {
  while (nextIndex < selected.length) {
    const idx = nextIndex++;
    const [name, pin] = selected[idx];
    const targetDir = join(opts.libsDir, `purust-${name}`);
    if (await fetchPinnedRepo(`purust-${name}`, pin, targetDir)) cloned++;
  }
}

await Promise.all(Array.from({ length: Math.min(opts.jobs, Math.max(1, selected.length)) }, () => worker()));
console.log(
  `[rust-bootstrap] prepared ${selected.length} purust-* libraries (${cloned} cloned, ${selected.length - cloned} cached) in ${opts.libsDir}`,
);

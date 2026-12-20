import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { findOfficialCompiler } from "../release/official-compiler.mjs";

/**
 * Compile PureScript to JavaScript (`output/<Module>/index.js`) using stock official
 * `purs` + `spago` for JS semantic oracle tests.
 */
export function buildJsOracle(root, directory, env = process.env, { offline = true, timeout = 120_000 } = {}) {
  const officialBin = mkdtempSync(join(tmpdir(), "gopurs-official-purs-"));
  try {
    symlinkSync(findOfficialCompiler(root), join(officialBin, "purs"));
    const spagoTmp = join(officialBin, "tmp");
    mkdirSync(spagoTmp);
    const cleanEnv = {
      ...env,
      PATH: [officialBin, join(root, "node_modules/.bin"), env.PATH ?? process.env.PATH ?? ""].join(delimiter),
      TMPDIR: spagoTmp,
      GOWORK: "off",
    };
    const buildArgs = ["build", "-q", ...(offline ? ["--offline"] : [])];
    const built = spawnSync("spago", buildArgs, {
      cwd: directory,
      env: cleanEnv,
      encoding: "utf8",
      timeout,
      maxBuffer: 16 * 1024 * 1024,
    });
    assert.ifError(built.error);
    assert.equal(built.status, 0, `spago build (JS oracle) failed:\n${built.stdout ?? ""}${built.stderr ?? ""}`);
  } finally {
    rmSync(officialBin, { recursive: true, force: true });
  }
}

/**
 * Emit typed CoreFn (`<Module>/corefn.json`) into `<directory>/<outputDir>` using
 * gopurs's embedded mu frontend. Preserves mtimes of unchanged `corefn.json` files
 * across repeated invocations and prunes stale modules when `pruneStale` is true.
 */
export function emitTypedCorefn(
  root,
  directory,
  env = process.env,
  {
    main = null,
    sources = null,
    fetch = true,
    offline = env?.GOPURS_OFFLINE === "1",
    pruneStale = true,
    outputDir = "output",
    compiler = null,
    timeout = 120_000,
  } = {},
) {
  const cleanEnv = {
    ...env,
    PATH: [join(root, "node_modules/.bin"), env.PATH ?? process.env.PATH ?? ""].join(delimiter),
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
    GOWORK: "off",
  };
  if (!sources && fetch && existsSync(join(directory, "spago.yaml"))) {
    const spagoTmp = mkdtempSync(join(tmpdir(), "gopurs-spago-fetch-"));
    try {
      const fetchArgs = ["fetch", ...(offline ? ["--offline"] : [])];
      const fetched = spawnSync("spago", fetchArgs, {
        cwd: directory,
        env: { ...cleanEnv, TMPDIR: spagoTmp },
        encoding: "utf8",
        timeout,
        maxBuffer: 16 * 1024 * 1024,
      });
      assert.ifError(fetched.error);
      assert.equal(fetched.status, 0, `spago fetch failed:\n${fetched.stdout ?? ""}${fetched.stderr ?? ""}`);
    } finally {
      rmSync(spagoTmp, { recursive: true, force: true });
    }
  }
  const staging = mkdtempSync(join(tmpdir(), "gopurs-mu-tcorefn-"));
  try {
    const driver = compiler ?? join(root, "bin/gopurs");
    const args = [
      ...(sources ? sources.flatMap((src) => ["--sources", src]) : ["--spago"]),
      "--emit-tcorefn",
      "--dev",
      "--force",
      ...(main ? ["--main", main] : []),
      "--output",
      staging,
    ];
    const compiled = spawnSync(driver, args, {
      cwd: directory,
      env: {
        ...cleanEnv,
        GOPURS_GO_PACKAGES: "0",
        GOPURS_PBO_JOBS: "1",
        GOPURS_PREPARE_JOBS: "1",
        GOPURS_EMIT_JOBS: "2",
      },
      encoding: "utf8",
      timeout,
      maxBuffer: 16 * 1024 * 1024,
    });
    assert.ifError(compiled.error);
    assert.equal(compiled.status, 0, `gopurs --emit-tcorefn failed:\n${compiled.stdout ?? ""}${compiled.stderr ?? ""}`);
    const dest = join(directory, outputDir);
    mkdirSync(dest, { recursive: true });
    const produced = new Set();
    for (const entry of readdirSync(staging, { withFileTypes: true })) {
      if (!entry.isDirectory()) continue;
      const corefn = join(staging, entry.name, "corefn.json");
      if (!existsSync(corefn)) continue;
      produced.add(entry.name);
      const nextBytes = readFileSync(corefn);
      const modDest = join(dest, entry.name);
      mkdirSync(modDest, { recursive: true });
      const destFile = join(modDest, "corefn.json");
      if (!existsSync(destFile) || !readFileSync(destFile).equals(nextBytes)) {
        writeFileSync(destFile, nextBytes);
      }
    }
    if (pruneStale) {
      for (const entry of readdirSync(dest, { withFileTypes: true })) {
        if (!entry.isDirectory() || produced.has(entry.name)) continue;
        const stale = join(dest, entry.name, "corefn.json");
        if (existsSync(stale)) rmSync(stale, { force: true });
      }
    }
  } finally {
    rmSync(staging, { recursive: true, force: true });
  }
}

/**
 * Prepare a test fixture's frontend output: optionally compile JS via official stock
 * `purs` (`jsOracle: true`), then emit typed CoreFn via embedded `mu`.
 */
export function buildFixtureFrontend(
  root,
  directory,
  env = process.env,
  { offline = true, jsOracle = true, ...opts } = {},
) {
  if (jsOracle) {
    buildJsOracle(root, directory, env, { offline, timeout: opts.timeout });
  }
  emitTypedCorefn(root, directory, env, { fetch: !jsOracle, offline, ...opts });
}

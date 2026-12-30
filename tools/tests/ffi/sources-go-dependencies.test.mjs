import assert from "node:assert/strict";
import { existsSync, mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { ensureGoDependencies } from "../../../output/Gopurs.Frontend.MuHost/index.js";

test("ensureGoDependencies discovers ancestor go-dependencies.json for symlinked --sources FFI files", (t) => {
  const root = mkdtempSync(join(tmpdir(), "gopurs-sources-godeps-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));

  const pkgDir = join(root, "gopurs-regex-pkg");
  const pkgSrc = join(pkgDir, "src/Data/String");
  mkdirSync(pkgSrc, { recursive: true });
  writeFileSync(
    join(pkgDir, "go-dependencies.json"),
    JSON.stringify({ schema: 1, require: { "example.test/regex-lib": "v1.2.3" } }),
  );
  writeFileSync(join(pkgSrc, "Regex.purs"), "module Data.String.Regex where\n");
  writeFileSync(join(pkgSrc, "Regex.go"), 'package Data_String_Regex\nimport "example.test/regex-lib"\n');
  writeFileSync(join(pkgSrc, "Plain.purs"), "module Data.String.Plain where\n");
  writeFileSync(join(pkgSrc, "Plain.go"), "package Data_String_Plain\n");

  const stageSrc = join(root, "staged/Data/String");
  mkdirSync(stageSrc, { recursive: true });
  const stagedRegexPurs = join(stageSrc, "Regex.purs");
  const stagedPlainPurs = join(stageSrc, "Plain.purs");
  symlinkSync(join(pkgSrc, "Regex.purs"), stagedRegexPurs);
  symlinkSync(join(pkgSrc, "Regex.go"), join(stageSrc, "Regex.go"));
  symlinkSync(join(pkgSrc, "Plain.purs"), stagedPlainPurs);
  symlinkSync(join(pkgSrc, "Plain.go"), join(stageSrc, "Plain.go"));

  // 1. Conflicting pin in output/go.mod proves the manifest was discovered through the symlink
  //    even when pkgDirs is empty (--sources mode).
  const outConflict = join(root, "out-conflict");
  mkdirSync(outConflict, { recursive: true });
  writeFileSync(
    join(outConflict, "go.mod"),
    "module gopurs/output\n\ngo 1.24.0\n\nrequire example.test/regex-lib v0.9.0\n",
  );
  const conflictRes = ensureGoDependencies(outConflict)([])([stagedRegexPurs])();
  assert.equal(conflictRes.ok, false);
  assert.match(conflictRes.error, /example\.test\/regex-lib.*pins v0\.9\.0.*requires v1\.2\.3/);

  // 2. Exact matching pin in output/go.mod succeeds offline without running `go get`.
  const outMatch = join(root, "out-match");
  mkdirSync(outMatch, { recursive: true });
  writeFileSync(
    join(outMatch, "go.mod"),
    "module gopurs/output\n\ngo 1.24.0\n\nrequire example.test/regex-lib v1.2.3\n",
  );
  const matchRes = ensureGoDependencies(outMatch)([])([stagedRegexPurs])();
  assert.deepEqual(matchRes, { ok: true, error: "" });

  // 3. Unreferenced module from the same package skips `go get` and writes a clean minimal go.mod.
  const outUnused = join(root, "out-unused");
  const unusedRes = ensureGoDependencies(outUnused)([])([stagedPlainPurs])();
  assert.deepEqual(unusedRes, { ok: true, error: "" });
  assert.equal(existsSync(join(outUnused, "go.mod")), true);

  // 4. Ancestor walk stops at a package root boundary (spago.yaml) and does not leak parent manifests.
  const parentWithManifest = join(root, "outer-with-manifest");
  const innerPkg = join(parentWithManifest, "inner-pkg");
  const innerSrc = join(innerPkg, "src");
  mkdirSync(innerSrc, { recursive: true });
  writeFileSync(
    join(parentWithManifest, "go-dependencies.json"),
    JSON.stringify({ schema: 1, require: { "example.test/leaked": "v9.9.9" } }),
  );
  writeFileSync(join(innerPkg, "spago.yaml"), "package:\n  name: inner\n");
  const innerPurs = join(innerSrc, "Main.purs");
  writeFileSync(innerPurs, "module Main where\n");
  writeFileSync(join(innerSrc, "Main.go"), 'package Main\nimport "example.test/leaked"\n');

  const outBounded = join(root, "out-bounded");
  mkdirSync(outBounded, { recursive: true });
  writeFileSync(
    join(outBounded, "go.mod"),
    "module gopurs/output\n\ngo 1.24.0\n\nrequire example.test/leaked v1.0.0\n",
  );
  const boundedRes = ensureGoDependencies(outBounded)([])([innerPurs])();
  assert.deepEqual(boundedRes, { ok: true, error: "" });
});

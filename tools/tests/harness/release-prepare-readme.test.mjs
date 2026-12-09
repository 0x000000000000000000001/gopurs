import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { packNpmArchive, renderNpmReadme } from "../../release/release-prepare.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const sha256 = (file) => createHash("sha256").update(readFileSync(file)).digest("hex");

test("renderNpmReadme points to GitHub with absolute URLs and no relative images", () => {
  const releaseReadme = renderNpmReadme("1.2.3");
  assert.match(releaseReadme, /https:\/\/github\.com\/0x000000000000000000001\/gopurs#readme/);
  assert.match(releaseReadme, /GOPURS_VERSION=1\.2\.3 sh/);
  assert.match(releaseReadme, /npm install --save-dev --ignore-scripts gopurs@1\.2\.3/);
  assert.match(releaseReadme, /\/blob\/v1\.2\.3\/docs\/quickstart\.md/);
  assert.match(releaseReadme, /\/releases\/tag\/v1\.2\.3/);
  assert.doesNotMatch(releaseReadme, /<picture|<img|docs\/assets\/|assets\//);
  assert.doesNotMatch(releaseReadme, /—/);

  const previewReadme = renderNpmReadme("1.2.3", { preview: true });
  assert.match(previewReadme, /\/blob\/main\/docs\/quickstart\.md/);
  assert.match(previewReadme, /\/releases\/latest/);
});

test("packNpmArchive injects the npm README without mutating root README.md and stays deterministic", (t) => {
  const work = mkdtempSync(join(tmpdir(), "gopurs-npm-readme-test-"));
  t.after(() => rmSync(work, { recursive: true, force: true }));

  const outA = join(work, "a");
  const outB = join(work, "b");
  mkdirSync(outA);
  mkdirSync(outB);

  const version = JSON.parse(readFileSync(join(root, "package.json"), "utf8")).version;
  const rootReadmeBefore = readFileSync(join(root, "README.md"), "utf8");

  const archiveA = packNpmArchive({ root, outDir: outA, version });
  const archiveB = packNpmArchive({ root, outDir: outB, version });

  assert.equal(readFileSync(join(root, "README.md"), "utf8"), rootReadmeBefore, "root README.md must stay untouched");

  const tgzA = join(outA, archiveA.filename);
  const tgzB = join(outB, archiveB.filename);
  assert.equal(sha256(tgzA), sha256(tgzB), "packed npm archives must be byte-for-byte identical");

  const packedReadme = execFileSync("tar", ["-xOzf", tgzA, "package/README.md"], { encoding: "utf8" });
  assert.equal(packedReadme, renderNpmReadme(version));
  assert.notEqual(packedReadme, rootReadmeBefore);
});

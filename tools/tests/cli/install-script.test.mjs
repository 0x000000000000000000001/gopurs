import assert from "node:assert/strict";
import { execFile, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import http from "node:http";
import { arch, platform, tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const runAsync = (cmd, args, opts = {}) =>
  new Promise((resolve) => {
    execFile(cmd, args, { encoding: "utf8", ...opts }, (error, stdout, stderr) => {
      resolve({ status: error ? (typeof error.code === "number" ? error.code : 1) : 0, stdout, stderr });
    });
  });

const script = fileURLToPath(new URL("../../../install.sh", import.meta.url));
const target = `${platform()}-${{ x64: "amd64", arm64: "arm64" }[arch()] ?? arch()}`;
const sha256 = (bytes) => createHash("sha256").update(bytes).digest("hex");

test("install.sh --help exits zero with usage", () => {
  const res = spawnSync("sh", [script, "--help"], { encoding: "utf8" });
  assert.equal(res.status, 0, res.stderr);
  assert.match(res.stdout, /Install gopurs/);
  assert.match(res.stdout, /--version/);
  assert.match(res.stdout, /--dir/);
});

test("install.sh --from-file installs an executable binary cleanly", (t) => {
  const work = mkdtempSync(join(tmpdir(), "gopurs-install-local-"));
  t.after(() => rmSync(work, { recursive: true, force: true }));
  const src = join(work, "fake-gopurs");
  const destDir = join(work, "bin");
  writeFileSync(src, "#!/bin/sh\necho 'gopurs 9.9.9'\n", { mode: 0o644 });

  const res = spawnSync("sh", [script, "--from-file", src, "--dir", destDir], {
    encoding: "utf8",
    env: { ...process.env, PATH: "/usr/bin:/bin" },
  });
  assert.equal(res.status, 0, res.stderr);
  const installed = join(destDir, "gopurs");
  assert.ok(existsSync(installed));
  assert.equal(statSync(installed).mode & 0o111, 0o111);
  assert.match(res.stdout, /Add .* to your PATH/);
  const run = spawnSync(installed, ["--version"], { encoding: "utf8" });
  assert.equal(run.stdout.trim(), "gopurs 9.9.9");
});

test("install.sh downloads latest release, verifies SHA-256, and rejects tampering", async (t) => {
  if (!["darwin-arm64", "linux-amd64", "linux-arm64"].includes(target)) {
    t.skip(`unsupported target ${target}`);
    return;
  }
  const work = mkdtempSync(join(tmpdir(), "gopurs-install-http-"));
  t.after(() => rmSync(work, { recursive: true, force: true }));

  const version = "0.3.0";
  const assetName = `gopurs-${version}-${target}`;
  const sumsName = `${assetName}-SHA256SUMS`;
  const payload = Buffer.from("#!/bin/sh\necho 'gopurs 0.3.0'\n", "utf8");
  let tampered = false;

  const server = http.createServer((req, res) => {
    if (req.url === "/releases/latest") {
      res.writeHead(302, { Location: `/releases/tag/v${version}` });
      res.end();
      return;
    }
    if (req.url === `/releases/tag/v${version}`) {
      res.writeHead(200, { "Content-Type": "text/plain" });
      res.end("ok");
      return;
    }
    if (req.url === `/releases/download/v${version}/${assetName}`) {
      res.writeHead(200, { "Content-Type": "application/octet-stream" });
      res.end(tampered ? Buffer.from("corrupted binary") : payload);
      return;
    }
    if (req.url === `/releases/download/v${version}/${sumsName}`) {
      res.writeHead(200, { "Content-Type": "text/plain" });
      res.end(`${sha256(payload)}  ${assetName}\n`);
      return;
    }
    res.writeHead(404);
    res.end("not found");
  });

  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => server.close());
  const { port } = server.address();
  const baseUrl = `http://127.0.0.1:${port}`;

  // 1. Happy path: resolves /releases/latest redirect, downloads binary + SHA256SUMS, verifies, installs.
  const destOk = join(work, "ok-bin");
  const okRes = await runAsync("sh", [script, "--base-url", baseUrl, "--dir", destOk]);
  assert.equal(okRes.status, 0, okRes.stdout + okRes.stderr);
  assert.match(okRes.stdout, /Verified SHA-256 checksum/);
  assert.match(okRes.stdout, /Installed gopurs 0\.3\.0/);
  assert.deepEqual(readFileSync(join(destOk, "gopurs")), payload);

  // 2. Tampered binary must fail checksum verification without installing anything.
  tampered = true;
  const destBad = join(work, "bad-bin");
  mkdirSync(destBad, { recursive: true });
  const badRes = await runAsync("sh", [script, "--base-url", baseUrl, "--version", `v${version}`, "--dir", destBad]);
  assert.equal(badRes.status, 1);
  assert.match(badRes.stderr, /SHA-256 mismatch/);
  assert.equal(existsSync(join(destBad, "gopurs")), false);
});

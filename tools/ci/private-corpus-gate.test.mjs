import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { parseArgs, runPrivateCorpusGate, selectLatestArtifact } from "./private-corpus-gate.mjs";

const scriptPath = fileURLToPath(new URL("./private-corpus-gate.mjs", import.meta.url));
const SHA = "a".repeat(40);

function jsonResponse(status, body) {
  return {
    ok: status >= 200 && status < 300,
    status,
    async json() {
      return body;
    },
  };
}

test("--help prints usage and exits 0", () => {
  const res = spawnSync(process.execPath, [scriptPath, "--help"], { encoding: "utf8" });
  assert.equal(res.status, 0, res.stderr);
  assert.match(res.stdout, /Usage:/);
});

test("dispatch skips cleanly when credentials are missing and gate is optional", async () => {
  const logs = [];
  const opts = parseArgs(["--backend", "gopurs", "--repo", "org/gopurs", "--sha", SHA], {});
  const result = await runPrivateCorpusGate(opts, {
    env: {},
    fetchImpl: async () => {
      throw new Error("fetch must not be called when skipped");
    },
    log: (msg) => logs.push(msg),
  });
  assert.deepEqual(result, { ok: true, skipped: true, state: "unconfigured" });
  assert.match(logs.join("\n"), /skipping private-corpus\/gopurs/i);
});

test("dispatch fails when REQUIRE_PRIVATE_CORPUS=true and credentials are missing", async () => {
  const opts = parseArgs(["--backend", "gopurs", "--repo", "org/gopurs", "--sha", SHA, "--require"], {});
  await assert.rejects(() => runPrivateCorpusGate(opts, { env: {}, log: () => {} }), /REQUIRE_PRIVATE_CORPUS=true/);
});

test("dispatch resolves latest artifact attempt, ignores stale status, and waits for fresh success", async () => {
  let now = Date.parse("2026-12-23T10:00:00Z");
  const requests = [];
  const logs = [];
  let statusPolls = 0;

  const fetchImpl = async (url, init = {}) => {
    requests.push({ url, method: init.method || "GET", body: init.body ? JSON.parse(init.body) : null });
    if (url.includes("/actions/runs/99/artifacts")) {
      return jsonResponse(200, {
        artifacts: [
          { name: "candidate-linux-amd64-attempt-1", expired: false, workflow_run: { head_sha: SHA } },
          { name: "candidate-linux-amd64-attempt-2", expired: false, workflow_run: { head_sha: SHA } },
          { name: "candidate-linux-amd64-attempt-3", expired: true, workflow_run: { head_sha: SHA } },
        ],
      });
    }
    if (url.endsWith("/dispatches")) {
      return jsonResponse(204, null);
    }
    if (url.includes(`/commits/${SHA}/statuses`)) {
      statusPolls++;
      if (statusPolls === 1) {
        return jsonResponse(200, [
          {
            context: "private-corpus/gopurs",
            state: "failure",
            description: "Stale prior failure",
            updated_at: "2026-12-23T09:50:00Z",
          },
          {
            context: "private-corpus/gopurs",
            state: "pending",
            description: "Private corpus validation in progress",
            updated_at: "2026-12-23T10:00:05Z",
          },
        ]);
      }
      return jsonResponse(200, [
        {
          context: "private-corpus/gopurs",
          state: "success",
          description: "Private corpus validation passed",
          updated_at: "2026-12-23T10:01:00Z",
        },
      ]);
    }
    throw new Error(`Unexpected URL: ${url}`);
  };

  const opts = parseArgs(
    [
      "--backend",
      "gopurs",
      "--repo",
      "org/gopurs",
      "--sha",
      SHA,
      "--ref",
      "refs/tags/v1.8.0",
      "--run-id",
      "99",
      "--run-attempt",
      "3",
      "--artifact-prefix",
      "candidate-linux-amd64",
      "--asset-pattern",
      "gopurs-*-linux-amd64",
      "--timeout-seconds",
      "120",
      "--poll-seconds",
      "10",
    ],
    {},
  );
  const result = await runPrivateCorpusGate(opts, {
    env: {
      PRIVATE_CORPUS_TOKEN: "secret-pat",
      PRIVATE_CORPUS_REPO: "org/hidden-corpus",
      GH_TOKEN: "gh-tok",
    },
    fetchImpl,
    sleepImpl: async (ms) => {
      now += ms;
    },
    nowImpl: () => now,
    log: (msg) => logs.push(msg),
  });

  assert.deepEqual(result, { ok: true, skipped: false, state: "success" });
  const dispatchReq = requests.find((r) => r.method === "POST");
  assert.equal(dispatchReq.body.event_type, "backend-validation");
  assert.equal(dispatchReq.body.client_payload.artifact_name, "candidate-linux-amd64-attempt-2");
  assert.equal(dispatchReq.body.client_payload.asset_pattern, "gopurs-*-linux-amd64");
  assert.ok(!logs.join("\n").includes("hidden-corpus"), "private repo name must never appear in logs");
});

test("dispatch fails cleanly without leaking private repository name on HTTP error or failure status", async () => {
  const opts = parseArgs(["--backend", "gopurs", "--repo", "org/gopurs", "--sha", SHA], {});
  await assert.rejects(
    () =>
      runPrivateCorpusGate(opts, {
        env: { PRIVATE_CORPUS_TOKEN: "tok", PRIVATE_CORPUS_REPO: "org/secret-repo" },
        fetchImpl: async () => jsonResponse(404, { message: "org/secret-repo not found" }),
        log: () => {},
      }),
    (err) => {
      assert.match(err.message, /HTTP 404/);
      assert.ok(!err.message.includes("secret-repo"), "error must not leak private repo name");
      return true;
    },
  );

  const now = Date.parse("2026-12-23T10:00:00Z");
  await assert.rejects(
    () =>
      runPrivateCorpusGate(opts, {
        env: { PRIVATE_CORPUS_TOKEN: "tok", PRIVATE_CORPUS_REPO: "org/secret-repo" },
        fetchImpl: async (url, init = {}) => {
          if (init.method === "POST") return jsonResponse(204, null);
          return jsonResponse(200, [
            {
              context: "private-corpus/gopurs",
              state: "failure",
              description: "Private corpus validation failed",
              updated_at: "2026-12-23T10:00:10Z",
            },
          ]);
        },
        nowImpl: () => now,
        log: () => {},
      }),
    /validation failed/,
  );
});

test("verify mode enforces success when configured or when any status exists, and skips when unconfigured", async () => {
  const opts = parseArgs(["--mode", "verify", "--backend", "gopurs", "--repo", "org/gopurs", "--sha", SHA], {});

  const skipped = await runPrivateCorpusGate(opts, {
    env: {},
    fetchImpl: async () => jsonResponse(200, []),
    log: () => {},
  });
  assert.deepEqual(skipped, { ok: true, skipped: true, state: "unconfigured" });

  await assert.rejects(
    () =>
      runPrivateCorpusGate(opts, {
        env: { PRIVATE_CORPUS_TOKEN: "tok", PRIVATE_CORPUS_REPO: "org/secret" },
        fetchImpl: async () => jsonResponse(200, []),
        log: () => {},
      }),
    /Missing required private-corpus\/gopurs/,
  );

  await assert.rejects(
    () =>
      runPrivateCorpusGate(opts, {
        env: {},
        fetchImpl: async () =>
          jsonResponse(200, [
            { context: "private-corpus/gopurs", state: "failure", updated_at: "2026-12-23T10:00:00Z" },
          ]),
        log: () => {},
      }),
    /reported failure/,
  );

  const passed = await runPrivateCorpusGate(opts, {
    env: { PRIVATE_CORPUS_TOKEN: "tok", PRIVATE_CORPUS_REPO: "org/secret" },
    fetchImpl: async () =>
      jsonResponse(200, [{ context: "private-corpus/gopurs", state: "success", updated_at: "2026-12-23T10:00:00Z" }]),
    log: () => {},
  });
  assert.deepEqual(passed, { ok: true, skipped: false, state: "success" });
});

test("selectLatestArtifact respects maxAttempt, expiry, and head_sha", () => {
  const best = selectLatestArtifact(
    [
      { name: "candidate-linux-amd64-attempt-1", expired: false, head_sha: SHA },
      { name: "candidate-linux-amd64-attempt-2", expired: false, head_sha: "b".repeat(40) },
      { name: "candidate-linux-amd64-attempt-3", expired: false, head_sha: SHA },
      { name: "candidate-linux-amd64-attempt-4", expired: false, head_sha: SHA },
    ],
    { prefix: "candidate-linux-amd64", sha: SHA, maxAttempt: 3 },
  );
  assert.deepEqual(best, { attempt: 3, name: "candidate-linux-amd64-attempt-3" });
});

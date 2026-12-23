#!/usr/bin/env node
// Dispatch and await (or verify) a confidential external private-corpus
// validation workflow via GitHub repository_dispatch and sanitized commit
// statuses (`private-corpus/<backend>`). Never log secrets, private repository
// names, or external URLs.
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

const VALID_BACKENDS = ["gopurs", "purust", "phpurs", "purjs"];
const VALID_MODES = ["dispatch", "verify"];
const API_HEADERS = {
  Accept: "application/vnd.github+json",
  "X-GitHub-Api-Version": "2022-11-28",
};

export function usage() {
  return `Usage: node tools/ci/private-corpus-gate.mjs --backend <name> [options]

Options:
  --mode <dispatch|verify>   Dispatch and wait, or verify an existing success status (default: dispatch)
  --backend <name>           Backend name (${VALID_BACKENDS.join(", ")})
  --repo <owner/repo>        Public callback repository (default: GITHUB_REPOSITORY)
  --sha <commit>             Commit SHA to validate or verify (default: GITHUB_SHA)
  --ref <git-ref>            Git ref being validated (default: GITHUB_REF)
  --run-id <id>              Triggering workflow run ID (default: GITHUB_RUN_ID)
  --run-attempt <n>          Maximum run attempt for artifact prefix lookup (default: GITHUB_RUN_ATTEMPT)
  --artifact <name>          Exact workflow artifact name containing the linux-amd64 binary
  --artifact-prefix <prefix> Resolve the latest <prefix>-attempt-<n> artifact for this run
  --asset-pattern <glob>     Filename glob of the linux-amd64 binary inside the artifact
  --timeout-seconds <n>      Polling timeout in seconds (default: 3000)
  --poll-seconds <n>         Polling interval in seconds (default: 20)
  --require                  Fail instead of skipping when credentials are not configured
  --api-base <url>           GitHub API base URL (default: GITHUB_API_URL or https://api.github.com)
  --help                     Show this help message`;
}

export function parseArgs(argv, env = process.env) {
  const opts = {
    help: false,
    mode: "dispatch",
    backend: "",
    repo: env.GITHUB_REPOSITORY || "",
    sha: env.GITHUB_SHA || "",
    ref: env.GITHUB_REF || "",
    runId: env.GITHUB_RUN_ID || "",
    runAttempt: Number.parseInt(env.GITHUB_RUN_ATTEMPT || "1", 10) || 1,
    artifact: "",
    artifactPrefix: "",
    assetPattern: "",
    timeoutSeconds: 3000,
    pollSeconds: 20,
    require: env.REQUIRE_PRIVATE_CORPUS === "true",
    apiBase: (env.GITHUB_API_URL || "https://api.github.com").replace(/\/+$/, ""),
  };
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--help" || arg === "-h") {
      opts.help = true;
      return opts;
    } else if (arg === "--mode" && argv[i + 1]) {
      opts.mode = argv[++i];
    } else if (arg === "--backend" && argv[i + 1]) {
      opts.backend = argv[++i];
    } else if (arg === "--repo" && argv[i + 1]) {
      opts.repo = argv[++i];
    } else if (arg === "--sha" && argv[i + 1]) {
      opts.sha = argv[++i];
    } else if (arg === "--ref" && argv[i + 1]) {
      opts.ref = argv[++i];
    } else if (arg === "--run-id" && argv[i + 1]) {
      opts.runId = argv[++i];
    } else if (arg === "--run-attempt" && argv[i + 1]) {
      opts.runAttempt = Number.parseInt(argv[++i], 10);
    } else if (arg === "--artifact" && argv[i + 1]) {
      opts.artifact = argv[++i];
    } else if (arg === "--artifact-prefix" && argv[i + 1]) {
      opts.artifactPrefix = argv[++i];
    } else if (arg === "--asset-pattern" && argv[i + 1]) {
      opts.assetPattern = argv[++i];
    } else if (arg === "--timeout-seconds" && argv[i + 1]) {
      opts.timeoutSeconds = Number.parseInt(argv[++i], 10);
    } else if (arg === "--poll-seconds" && argv[i + 1]) {
      opts.pollSeconds = Number.parseInt(argv[++i], 10);
    } else if (arg === "--require") {
      opts.require = true;
    } else if (arg === "--api-base" && argv[i + 1]) {
      opts.apiBase = argv[++i].replace(/\/+$/, "");
    } else {
      throw new Error(`Unknown or incomplete option: ${arg}`);
    }
  }
  if (!VALID_MODES.includes(opts.mode)) {
    throw new Error(`--mode must be one of ${VALID_MODES.join(", ")}`);
  }
  if (!VALID_BACKENDS.includes(opts.backend)) {
    throw new Error(`--backend must be one of ${VALID_BACKENDS.join(", ")}`);
  }
  if (!Number.isFinite(opts.timeoutSeconds) || opts.timeoutSeconds <= 0) {
    throw new Error("--timeout-seconds must be a positive integer");
  }
  if (!Number.isFinite(opts.pollSeconds) || opts.pollSeconds <= 0) {
    throw new Error("--poll-seconds must be a positive integer");
  }
  return opts;
}

export function selectLatestArtifact(artifacts, { prefix, sha, maxAttempt }) {
  const escaped = prefix.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const pattern = new RegExp(`^${escaped}-attempt-([1-9][0-9]*)$`);
  let best = null;
  for (const item of artifacts) {
    if (!item || item.expired) continue;
    const itemSha = item.head_sha ?? item.workflow_run?.head_sha;
    if (sha && itemSha && itemSha !== sha) continue;
    const match = pattern.exec(item.name ?? "");
    if (!match) continue;
    const attempt = Number(match[1]);
    if (attempt <= maxAttempt && (!best || attempt > best.attempt)) {
      best = { attempt, name: item.name };
    }
  }
  return best;
}

function authHeaders(token) {
  return token ? { ...API_HEADERS, Authorization: `Bearer ${token}` } : { ...API_HEADERS };
}

export async function resolveArtifactName({
  apiBase,
  repo,
  runId,
  sha,
  maxAttempt,
  artifact,
  artifactPrefix,
  githubToken,
  fetchImpl = fetch,
}) {
  if (artifact) return artifact;
  if (!artifactPrefix || !runId || !repo) return "";
  const artifacts = [];
  for (let page = 1; page <= 20; page++) {
    const url = `${apiBase}/repos/${repo}/actions/runs/${runId}/artifacts?per_page=100&page=${page}`;
    const res = await fetchImpl(url, { headers: authHeaders(githubToken) });
    if (!res.ok) {
      throw new Error(`Failed to list workflow artifacts (HTTP ${res.status})`);
    }
    const payload = await res.json();
    const batch = Array.isArray(payload?.artifacts) ? payload.artifacts : [];
    artifacts.push(...batch);
    if (batch.length < 100) break;
  }
  const best = selectLatestArtifact(artifacts, { prefix: artifactPrefix, sha, maxAttempt });
  if (!best) {
    throw new Error(
      `No non-expired artifact matching ${artifactPrefix}-attempt-* found for run ${runId} (attempt <= ${maxAttempt})`,
    );
  }
  return best.name;
}

export function findLatestStatus(statuses, { context, sinceMs = null }) {
  let latest = null;
  for (let i = 0; i < statuses.length; i++) {
    const item = statuses[i];
    if (!item || item.context !== context) continue;
    const ts = Date.parse(item.updated_at || item.created_at || "");
    if (!Number.isFinite(ts)) continue;
    if (sinceMs !== null && ts < sinceMs) continue;
    if (!latest || ts > latest.ts) {
      latest = { ts, item };
    }
  }
  return latest ? latest.item : null;
}

async function fetchCommitStatuses({ apiBase, repo, sha, githubToken, fetchImpl }) {
  const url = `${apiBase}/repos/${repo}/commits/${sha}/statuses?per_page=100`;
  const res = await fetchImpl(url, { headers: authHeaders(githubToken) });
  if (!res.ok) {
    throw new Error(`Failed to read commit statuses for ${sha.slice(0, 12)} (HTTP ${res.status})`);
  }
  const data = await res.json();
  return Array.isArray(data) ? data : [];
}

const defaultSleep = (ms) => new Promise((resolvePromise) => setTimeout(resolvePromise, ms));

export async function runPrivateCorpusGate(
  opts,
  { env = process.env, fetchImpl = fetch, sleepImpl = defaultSleep, nowImpl = Date.now, log = console.log } = {},
) {
  if (!opts.repo || !opts.sha) {
    throw new Error("--repo (or GITHUB_REPOSITORY) and --sha (or GITHUB_SHA) are required");
  }
  const context = `private-corpus/${opts.backend}`;
  const privateToken = (env.PRIVATE_CORPUS_TOKEN || "").trim();
  const privateRepo = (env.PRIVATE_CORPUS_REPO || "").trim();
  const githubToken = (env.GH_TOKEN || env.GITHUB_TOKEN || "").trim();
  const configured = Boolean(privateToken && privateRepo);

  if (opts.mode === "verify") {
    const statuses = await fetchCommitStatuses({
      apiBase: opts.apiBase,
      repo: opts.repo,
      sha: opts.sha,
      githubToken,
      fetchImpl,
    });
    const latest = findLatestStatus(statuses, { context });
    if (latest) {
      if (latest.state === "success") {
        log(`[private-corpus-gate] PASS: ${context} succeeded for ${opts.sha.slice(0, 12)}.`);
        return { ok: true, skipped: false, state: "success" };
      }
      throw new Error(`Private corpus check ${context} reported ${latest.state} (expected success)`);
    }
    if (opts.require || configured) {
      throw new Error(`Missing required ${context} success status for ${opts.sha.slice(0, 12)}`);
    }
    log(`[private-corpus-gate] No ${context} status and gate is not configured; skipping verification.`);
    return { ok: true, skipped: true, state: "unconfigured" };
  }

  if (!configured) {
    if (opts.require) {
      throw new Error(
        "Private corpus gate is required (REQUIRE_PRIVATE_CORPUS=true) but credentials are not configured",
      );
    }
    log(
      `[private-corpus-gate] Credentials not configured; skipping ${context} (configure secrets to enable, or REQUIRE_PRIVATE_CORPUS=true to enforce).`,
    );
    return { ok: true, skipped: true, state: "unconfigured" };
  }

  const artifactName = await resolveArtifactName({
    apiBase: opts.apiBase,
    repo: opts.repo,
    runId: opts.runId,
    sha: opts.sha,
    maxAttempt: opts.runAttempt,
    artifact: opts.artifact,
    artifactPrefix: opts.artifactPrefix,
    githubToken,
    fetchImpl,
  });

  const dispatchedAtMs = nowImpl() - 2000;
  const dispatchRes = await fetchImpl(`${opts.apiBase}/repos/${privateRepo}/dispatches`, {
    method: "POST",
    headers: {
      ...authHeaders(privateToken),
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      event_type: "backend-validation",
      client_payload: {
        backend: opts.backend,
        callback_repo: opts.repo,
        sha: opts.sha,
        ref: opts.ref,
        run_id: opts.runId,
        artifact_name: artifactName,
        asset_pattern: opts.assetPattern,
      },
    }),
  });
  if (!dispatchRes.ok) {
    // Deliberately omit the target repository and response body from public logs.
    throw new Error(`Failed to dispatch private corpus validation (HTTP ${dispatchRes.status})`);
  }

  log(
    `[private-corpus-gate] Dispatched ${context} for ${opts.sha.slice(0, 12)}; polling up to ${opts.timeoutSeconds}s...`,
  );

  const deadlineMs = nowImpl() + opts.timeoutSeconds * 1000;
  const pollMs = opts.pollSeconds * 1000;
  let lastLogged = "";

  while (true) {
    const statuses = await fetchCommitStatuses({
      apiBase: opts.apiBase,
      repo: opts.repo,
      sha: opts.sha,
      githubToken,
      fetchImpl,
    });
    const latest = findLatestStatus(statuses, { context, sinceMs: dispatchedAtMs });
    if (latest) {
      const summary = `${latest.state}:${latest.description || ""}`;
      if (summary !== lastLogged) {
        log(`[private-corpus-gate] ${context}: ${latest.state}${latest.description ? ` (${latest.description})` : ""}`);
        lastLogged = summary;
      }
      if (latest.state === "success") {
        return { ok: true, skipped: false, state: "success" };
      }
      if (latest.state === "failure" || latest.state === "error") {
        throw new Error(`Private corpus validation failed (${context}: ${latest.state})`);
      }
    }
    const remaining = deadlineMs - nowImpl();
    if (remaining <= 0) {
      throw new Error(`Timed out after ${opts.timeoutSeconds}s waiting for ${context}`);
    }
    await sleepImpl(Math.min(pollMs, remaining));
  }
}

async function main() {
  const opts = parseArgs(process.argv.slice(2), process.env);
  if (opts.help) {
    console.log(usage());
    return;
  }
  await runPrivateCorpusGate(opts);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((error) => {
    console.error(`[private-corpus-gate] ERROR: ${error.message}`);
    process.exit(1);
  });
}

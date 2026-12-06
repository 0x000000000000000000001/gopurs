#!/usr/bin/env node
// Interactive-start, unattended-finish end-to-end release runner for gopurs.
// Phase 1 (~30 s): checks prerequisites + signing key, selects version & changelog, confirms once.
// Phase 2 (autonomous, under caffeinate -i on macOS): bumps, validates, pushes, pre-qualifies,
// tags, waits for the signed draft release, and optionally dispatches publish.yml.
import { execFileSync, spawn } from "node:child_process";
import { appendFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline/promises";
import { pathToFileURL } from "node:url";
import { fail, showUsage } from "../lib/cli.mjs";
import { info, step } from "../lib/log.mjs";
import { CommandRunner, Interrupted } from "../lib/process.mjs";
import { repoRoot } from "../lib/repo.mjs";

const VERSION_PATTERN = /^(\d+)\.(\d+)\.(\d+)(?:-rc\.(\d+))?$/;
const NIX_STEP_PATTERN = /Check the Nix packages|Install the pinned Nix runner/i;
const DEFAULT_NIX_HANG_MINUTES = 40;
const DEFAULT_POLL_SECONDS = 60;
const MAX_NIX_RETRIES = 2;
const MAX_DRAFT_RETRIES = 1;
const RELEASE_FILES = [
  "package.json",
  "package-lock.json",
  "CHANGELOG.md",
  "README.md",
  "docs/quickstart.md",
  "docs/migration.md",
  "docs/publication-scope.md",
];

const USAGE = `Usage: npm run release -- [options]
       node tools/release/release-flow.mjs [options]

End-to-end overnight release flow for gopurs:
  Phase 1 (interactive, ~30 s): checks prerequisites, dry-run tests Git signing,
  chooses the next SemVer version, pre-fills CHANGELOG.md, and asks for one confirmation.
  Phase 2 (autonomous, under caffeinate -i on macOS): bumps version, runs local gates,
  commits on edge, fast-forwards main, pre-qualifies full 3-platform CI on main,
  pushes signed tag vX.Y.Z, waits for the draft GitHub Release, and optionally runs publish.yml.

Options:
  --version <spec>          Bump (+patch, +minor, +major, +rc) or explicit X.Y.Z[-rc.N]
  --draft-only              Stop after the signed GitHub Draft Release is created (default)
  --publish                 Also dispatch publish.yml after the draft release is ready
  --resume                  Idempotently resume from the current Git and GitHub state
  --dry-run                 Run read-only checks and print the planned steps without mutating
  --yes                     Skip the final confirmation prompt
  --log-dir <dir>           Directory for persistent run logs (default: ~/.gopurs/release-logs)
  --nix-hang-minutes <min>  Cancel & rerun a Nix step stuck longer than this (default: 40)
  --poll-seconds <sec>      Polling interval for GitHub Actions runs (default: 60)
  -h, --help                Show this help`;

export function parseVersion(raw) {
  if (typeof raw !== "string") throw new Error(`Invalid version: ${String(raw)}`);
  const trimmed = raw.trim().replace(/^v/, "");
  const match = VERSION_PATTERN.exec(trimmed);
  if (!match) {
    throw new Error(`Unsupported gopurs release version "${raw}" (expected X.Y.Z or X.Y.Z-rc.N)`);
  }
  const major = Number(match[1]);
  const minor = Number(match[2]);
  const patch = Number(match[3]);
  const rc = match[4] === undefined ? null : Number(match[4]);
  if (rc !== null && rc < 1) {
    throw new Error(`Release candidate number must be >= 1: "${raw}"`);
  }
  return { major, minor, patch, rc, raw: trimmed };
}

export function formatVersion({ major, minor, patch, rc }) {
  return rc === null ? `${major}.${minor}.${patch}` : `${major}.${minor}.${patch}-rc.${rc}`;
}

export function compareVersions(leftRaw, rightRaw) {
  const left = typeof leftRaw === "string" ? parseVersion(leftRaw) : leftRaw;
  const right = typeof rightRaw === "string" ? parseVersion(rightRaw) : rightRaw;
  for (const key of ["major", "minor", "patch"]) {
    if (left[key] !== right[key]) return left[key] < right[key] ? -1 : 1;
  }
  if (left.rc === right.rc) return 0;
  if (left.rc === null) return 1;
  if (right.rc === null) return -1;
  return left.rc < right.rc ? -1 : 1;
}

export function bumpVersion(currentRaw, spec, { allowSame = false } = {}) {
  const current = parseVersion(currentRaw);
  const trimmed = String(spec ?? "").trim();
  let next;
  if (trimmed === "+patch") {
    next =
      current.rc !== null
        ? { major: current.major, minor: current.minor, patch: current.patch, rc: null }
        : { major: current.major, minor: current.minor, patch: current.patch + 1, rc: null };
  } else if (trimmed === "+minor") {
    next = { major: current.major, minor: current.minor + 1, patch: 0, rc: null };
  } else if (trimmed === "+major") {
    next = { major: current.major + 1, minor: 0, patch: 0, rc: null };
  } else if (trimmed === "+rc") {
    next =
      current.rc !== null
        ? { major: current.major, minor: current.minor, patch: current.patch, rc: current.rc + 1 }
        : { major: current.major, minor: current.minor, patch: current.patch + 1, rc: 1 };
  } else {
    next = parseVersion(trimmed);
    const cmp = compareVersions(next, current);
    if (cmp < 0 || (cmp === 0 && !allowSame)) {
      throw new Error(`Target version ${next.raw} must be greater than current version ${current.raw}`);
    }
  }
  return formatVersion(next);
}

export function formatGitHubPin(url, rev) {
  const match = /^https:\/\/github\.com\/([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?$/.exec(String(url ?? ""));
  if (!match || !/^[a-f0-9]{40}$/.test(String(rev ?? ""))) return null;
  return `${match[1]}@${rev}`;
}

export function extractSourcePins(root) {
  const pins = [];
  const bootstrapPath = join(root, "bootstrap-sources.json");
  if (existsSync(bootstrapPath)) {
    const sources = JSON.parse(readFileSync(bootstrapPath, "utf8"));
    const tast = formatGitHubPin(sources.compiler?.url, sources.compiler?.rev);
    if (tast) pins.push({ label: "purs-tast", value: tast });
    const optimizer = formatGitHubPin(sources.optimizer?.url, sources.optimizer?.rev);
    if (optimizer) pins.push({ label: "purescript-backend-optimizer", value: optimizer });
  }
  const spagoPath = join(root, "spago.yaml");
  if (existsSync(spagoPath)) {
    const spago = readFileSync(spagoPath, "utf8");
    const muBlock = /^\s+mu:\s*\n(?:\s+git:\s*(\S+)\s*\n\s+ref:\s*([a-f0-9]{40}))/m.exec(spago);
    if (muBlock) {
      const muPin = formatGitHubPin(muBlock[1], muBlock[2]);
      if (muPin) {
        const tastIndex = pins.findIndex((item) => item.label === "purs-tast");
        pins.splice(tastIndex >= 0 ? tastIndex + 1 : 0, 0, { label: "mu", value: muPin });
      }
    }
  }
  return pins;
}

export function categorizeCommits(commits) {
  const added = [];
  const fixed = [];
  const changed = [];
  for (const commit of commits) {
    const subject = String(commit.subject ?? "").trim();
    if (!subject || /^release:\s*prepare\b/i.test(subject)) continue;
    const entry = `${subject} (\`${commit.hash}\`)`;
    if (/^feat(?:\([^)]*\))?:/i.test(subject)) added.push(entry);
    else if (/^fix(?:\([^)]*\))?:/i.test(subject)) fixed.push(entry);
    else changed.push(entry);
  }
  return { added, fixed, changed };
}

export function renderChangelogSection({ version, previousVersion, commits = [], pins = [] }) {
  parseVersion(version);
  const { added, fixed, changed } = categorizeCommits(commits);
  const lines = [
    `## [${version}]`,
    "",
    previousVersion ? `Release \`${version}\` on top of \`${previousVersion}\`.` : `Release \`${version}\`.`,
    "",
  ];
  const emitGroup = (heading, items) => {
    if (!items.length) return;
    lines.push(`### ${heading}`, "");
    for (const item of items) lines.push(`- ${item}`);
    lines.push("");
  };
  emitGroup("Added", added);
  emitGroup("Fixed", fixed);
  emitGroup("Changed", changed);
  if (!added.length && !fixed.length && !changed.length) {
    lines.push("### Changed", "", "- Maintenance release.", "");
  }
  lines.push("### Source Pins & Compatibility", "");
  if (pins.length) {
    lines.push("- Source pins:");
    for (const pin of pins) lines.push(`  - \`${pin.label}\`: \`${pin.value}\``);
  }
  lines.push("- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+ reference toolchain).");
  return lines.join("\n").trimEnd() + "\n";
}

export function hasChangelogSection(changelogText, version) {
  const heading = `## [${version}]`;
  return changelogText.split(/\r?\n/).some((line) => line === heading || line.startsWith(heading + " "));
}

export function insertChangelogSection(changelogText, version, sectionMarkdown) {
  parseVersion(version);
  if (hasChangelogSection(changelogText, version)) {
    throw new Error(`CHANGELOG.md already contains a section for ${version}`);
  }
  const normalizedSection = sectionMarkdown.replace(/\r\n/g, "\n").trim();
  const firstLine = normalizedSection.split("\n")[0] ?? "";
  const heading = `## [${version}]`;
  if (firstLine !== heading && !firstLine.startsWith(heading + " ")) {
    throw new Error(`Changelog section must start with "${heading}"`);
  }
  const eol = changelogText.includes("\r\n") ? "\r\n" : "\n";
  const lines = changelogText.replace(/\r\n/g, "\n").split("\n");
  const unreleasedIndex = lines.findIndex((line) => line.trim() === "## [Unreleased]");
  if (unreleasedIndex === -1) {
    throw new Error('CHANGELOG.md is missing the "## [Unreleased]" heading');
  }
  let insertAt = unreleasedIndex + 1;
  while (insertAt < lines.length && lines[insertAt].trim() === "") insertAt++;
  const before = lines.slice(0, unreleasedIndex + 1);
  const after = lines.slice(insertAt);
  const combined = [...before, "", ...normalizedSection.split("\n"), ...(after.length ? ["", ...after] : [""])];
  return combined.join(eol);
}

export function detectStuckNixJob(jobs, nowMs, thresholdMs = DEFAULT_NIX_HANG_MINUTES * 60_000) {
  if (!Array.isArray(jobs)) return null;
  for (const job of jobs) {
    if (job.status !== "in_progress") continue;
    for (const jobStep of job.steps ?? []) {
      if (jobStep.status !== "in_progress") continue;
      if (!NIX_STEP_PATTERN.test(String(jobStep.name ?? ""))) continue;
      const startedMs = Date.parse(jobStep.started_at);
      if (!Number.isFinite(startedMs)) continue;
      const elapsedMs = nowMs - startedMs;
      if (elapsedMs > thresholdMs) {
        return {
          jobId: job.id,
          jobName: job.name,
          stepName: jobStep.name,
          elapsedMs,
        };
      }
    }
  }
  return null;
}

export function isOnlyDraftPropagationFailure(jobs) {
  if (!Array.isArray(jobs) || jobs.length === 0) return false;
  const failed = jobs.filter((job) => job.conclusion === "failure");
  return failed.length === 1 && failed[0].name === "Prepare the GitHub release for review";
}

function isRunActive(run) {
  return Boolean(run && ["queued", "in_progress", "waiting", "pending", "requested"].includes(run.status));
}

function isRunSuccess(run) {
  return Boolean(run && run.status === "completed" && run.conclusion === "success");
}

// Pure idempotent release planner derived from real Git and GitHub observations.
export function deriveResumePlan(snapshot) {
  const version = parseVersion(snapshot.version).raw;
  const tag = `v${version}`;
  const mode = snapshot.mode === "publish" ? "publish" : "draft-only";
  const steps = [];
  let blockedReason = null;

  const commitMatchesTag = (sha) => Boolean(sha && snapshot.mainSha && sha === snapshot.mainSha);
  if (snapshot.remoteTagSha && snapshot.mainSha && snapshot.remoteTagSha !== snapshot.mainSha) {
    blockedReason = `Remote tag ${tag} already points to ${snapshot.remoteTagSha.slice(0, 8)}, not main (${snapshot.mainSha.slice(0, 8)}). Never move pushed tags.`;
  } else if (snapshot.localTagSha && snapshot.mainSha && snapshot.localTagSha !== snapshot.mainSha) {
    blockedReason = `Local tag ${tag} points to ${snapshot.localTagSha.slice(0, 8)}, not main (${snapshot.mainSha.slice(0, 8)}).`;
  }

  const prepareDone =
    snapshot.edgeVersion === version && Boolean(snapshot.hasChangelogHeading) && Boolean(snapshot.workingTreeClean);
  steps.push({
    id: "prepare_commit",
    label: `Prepare ${version} (bump, changelog, local gates, commit on edge)`,
    status: prepareDone ? "done" : blockedReason ? "blocked" : "todo",
    detail: prepareDone ? `edge is clean at ${version}` : `current edge version: ${snapshot.edgeVersion ?? "unknown"}`,
  });

  const branchesSynced =
    prepareDone &&
    Boolean(snapshot.edgeSha) &&
    snapshot.edgeSha === snapshot.mainSha &&
    snapshot.originEdgeSha === snapshot.edgeSha &&
    snapshot.originMainSha === snapshot.mainSha;
  steps.push({
    id: "push_branches",
    label: "Fast-forward main to edge and push origin edge main",
    status: branchesSynced ? "done" : blockedReason ? "blocked" : "todo",
    detail: branchesSynced ? `edge/main/origin synced at ${snapshot.mainSha.slice(0, 8)}` : "sync & push needed",
  });

  const remoteTagReady = branchesSynced && commitMatchesTag(snapshot.remoteTagSha);
  let prequalStatus = "todo";
  let prequalDetail = "dispatch full 3-platform CI on main";
  if (remoteTagReady) {
    prequalStatus = "done";
    prequalDetail = `tag ${tag} already pushed on ${snapshot.mainSha.slice(0, 8)}`;
  } else if (branchesSynced && isRunSuccess(snapshot.prequalRun)) {
    prequalStatus = "done";
    prequalDetail = `pre-qualification run ${snapshot.prequalRun.id} succeeded`;
  } else if (branchesSynced && isRunActive(snapshot.prequalRun)) {
    prequalStatus = "in_progress";
    prequalDetail = `attaching to active run ${snapshot.prequalRun.id}`;
  } else if (blockedReason) {
    prequalStatus = "blocked";
    prequalDetail = blockedReason;
  } else if (branchesSynced && snapshot.prequalRun?.status === "completed") {
    prequalDetail = `previous run ${snapshot.prequalRun.id} ended with ${snapshot.prequalRun.conclusion}; will dispatch fresh`;
  }
  steps.push({
    id: "prequalify_main",
    label: "Pre-qualify main across all 3 platforms (ci.yml full=true)",
    status: prequalStatus,
    detail: prequalDetail,
  });

  const localTagReady = branchesSynced && commitMatchesTag(snapshot.localTagSha);
  let tagStatus = "todo";
  let tagDetail = `create, verify, and push signed tag ${tag}`;
  if (blockedReason) {
    tagStatus = "blocked";
    tagDetail = blockedReason;
  } else if (localTagReady && remoteTagReady) {
    tagStatus = "done";
    tagDetail = `signed tag ${tag} verified on origin (${snapshot.mainSha.slice(0, 8)})`;
  } else if (localTagReady && !remoteTagReady) {
    tagDetail = `local tag ${tag} exists; verify and push to origin`;
  }
  steps.push({
    id: "tag_and_push",
    label: `Create, verify, and push signed tag ${tag}`,
    status: tagStatus,
    detail: tagDetail,
  });

  const draftReady =
    remoteTagReady &&
    Boolean(snapshot.githubRelease) &&
    (!snapshot.githubRelease.isDraft || (isRunSuccess(snapshot.tagCiRun) && snapshot.githubRelease.assetCount > 0));
  let tagCiStatus = "todo";
  let tagCiDetail = `wait for ${tag} CI run and draft release`;
  if (blockedReason) {
    tagCiStatus = "blocked";
    tagCiDetail = blockedReason;
  } else if (draftReady) {
    tagCiStatus = "done";
    tagCiDetail = snapshot.githubRelease.isDraft
      ? `draft release ${tag} ready (${snapshot.githubRelease.assetCount} assets)`
      : `release ${tag} already published`;
  } else if (remoteTagReady && isRunActive(snapshot.tagCiRun)) {
    tagCiStatus = "in_progress";
    tagCiDetail = `attaching to active tag CI run ${snapshot.tagCiRun.id}`;
  } else if (
    remoteTagReady &&
    snapshot.tagCiRun?.status === "completed" &&
    snapshot.tagCiRun?.conclusion !== "success"
  ) {
    tagCiDetail = `tag CI run ${snapshot.tagCiRun.id} ended with ${snapshot.tagCiRun.conclusion}; will rerun --failed`;
  }
  steps.push({
    id: "qualify_tag_draft",
    label: `Qualify ${tag} CI and prepare GitHub Draft Release`,
    status: tagCiStatus,
    detail: tagCiDetail,
  });

  if (mode === "publish") {
    const publishDone =
      remoteTagReady &&
      Boolean(snapshot.githubRelease) &&
      !snapshot.githubRelease.isDraft &&
      isRunSuccess(snapshot.publishRun);
    let publishStatus = "todo";
    let publishDetail = `dispatch publish.yml for ${tag}`;
    if (blockedReason) {
      publishStatus = "blocked";
      publishDetail = blockedReason;
    } else if (publishDone) {
      publishStatus = "done";
      publishDetail = `publish.yml run ${snapshot.publishRun.id} succeeded and GitHub Release is public`;
    } else if (remoteTagReady && isRunActive(snapshot.publishRun)) {
      publishStatus = "in_progress";
      publishDetail = `attaching to active publish.yml run ${snapshot.publishRun.id}`;
    } else if (snapshot.githubRelease && !snapshot.githubRelease.isDraft) {
      publishStatus = "done";
      publishDetail = `GitHub Release ${tag} is already published`;
    }
    steps.push({
      id: "publish_release",
      label: `Publish ${tag} via publish.yml (npm + GitHub Release)`,
      status: publishStatus,
      detail: publishDetail,
    });
  }

  return { version, tag, mode, blockedReason, steps };
}

export function parseArgs(argv) {
  const options = {
    version: null,
    mode: null,
    resume: false,
    dryRun: false,
    yes: false,
    logDir: join(homedir(), ".gopurs", "release-logs"),
    nixHangMinutes: DEFAULT_NIX_HANG_MINUTES,
    pollSeconds: DEFAULT_POLL_SECONDS,
    help: false,
  };
  for (let index = 0; index < argv.length; index++) {
    const arg = argv[index];
    if (arg === "-h" || arg === "--help") options.help = true;
    else if (arg === "--dry-run") options.dryRun = true;
    else if (arg === "--resume") options.resume = true;
    else if (arg === "--yes" || arg === "-y") options.yes = true;
    else if (arg === "--draft-only") {
      if (options.mode === "publish") throw new Error("Cannot combine --draft-only and --publish");
      options.mode = "draft-only";
    } else if (arg === "--publish") {
      if (options.mode === "draft-only") throw new Error("Cannot combine --draft-only and --publish");
      options.mode = "publish";
    } else if (arg === "--version" && argv[index + 1]) {
      options.version = argv[++index];
    } else if (arg === "--log-dir" && argv[index + 1]) {
      options.logDir = resolve(argv[++index]);
    } else if (arg === "--nix-hang-minutes" && argv[index + 1]) {
      const parsed = Number(argv[++index]);
      if (!Number.isFinite(parsed) || parsed <= 0) throw new Error("--nix-hang-minutes must be a positive number");
      options.nixHangMinutes = parsed;
    } else if (arg === "--poll-seconds" && argv[index + 1]) {
      const parsed = Number(argv[++index]);
      if (!Number.isFinite(parsed) || parsed <= 0) throw new Error("--poll-seconds must be a positive number");
      options.pollSeconds = parsed;
    } else {
      throw new Error(`Unknown or incomplete option: ${arg}`);
    }
  }
  return options;
}

class ReleaseLogger {
  constructor(logPath) {
    this.logPath = logPath;
    if (logPath) {
      mkdirSync(resolve(logPath, ".."), { recursive: true });
      writeFileSync(logPath, `# gopurs release log started at ${new Date().toISOString()}\n`, "utf8");
    }
  }

  write(line) {
    const stamped = `[${new Date().toISOString()}] ${line}`;
    info(stamped);
    if (this.logPath) appendFileSync(this.logPath, stamped + "\n", "utf8");
  }
}

function execText(command, args, { cwd, env = process.env, allowFailure = false } = {}) {
  try {
    return {
      ok: true,
      stdout: execFileSync(command, args, {
        cwd,
        env,
        encoding: "utf8",
        stdio: ["ignore", "pipe", "pipe"],
        maxBuffer: 32 * 1024 * 1024,
      }).trim(),
      stderr: "",
    };
  } catch (error) {
    if (!allowFailure) {
      const stderr = String(error.stderr ?? "").trim();
      const stdout = String(error.stdout ?? "").trim();
      throw new Error(`${command} ${args.join(" ")} failed: ${stderr || stdout || error.message}`);
    }
    return {
      ok: false,
      stdout: String(error.stdout ?? "").trim(),
      stderr: String(error.stderr ?? "").trim(),
    };
  }
}

function ghJson(args, { cwd, allowFailure = false } = {}) {
  const result = execText("gh", args, { cwd, allowFailure });
  if (!result.ok) return null;
  if (!result.stdout) return null;
  return JSON.parse(result.stdout);
}

function getRepoSlug(root) {
  const remote = execText("git", ["remote", "get-url", "origin"], { cwd: root }).stdout;
  const match = /github\.com[:/]([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?$/.exec(remote);
  if (!match) throw new Error(`Cannot determine GitHub repository slug from origin URL: ${remote}`);
  return match[1];
}

function dryRunGitSigning(root) {
  const probeDir = mkdtempSync(join(tmpdir(), "gopurs-sign-probe-"));
  try {
    const name = execText("git", ["config", "user.name"], { cwd: root }).stdout;
    const email = execText("git", ["config", "user.email"], { cwd: root }).stdout;
    execText("git", ["init", "-q"], { cwd: probeDir });
    execText("git", ["config", "user.name", name], { cwd: probeDir });
    execText("git", ["config", "user.email", email], { cwd: probeDir });
    for (const key of [
      "user.signingkey",
      "gpg.format",
      "gpg.program",
      "gpg.ssh.program",
      "gpg.ssh.allowedsignersfile",
      "gpg.ssh.defaultkeycommand",
    ]) {
      const value = execText("git", ["config", "--get", key], { cwd: root, allowFailure: true }).stdout;
      if (value) execText("git", ["config", key, value], { cwd: probeDir });
    }
    execText("git", ["commit", "--allow-empty", "--no-gpg-sign", "-q", "-m", "signing probe"], { cwd: probeDir });
    execText("git", ["tag", "-s", "release-sign-probe", "-m", "gopurs signing probe"], { cwd: probeDir });
    const verified = execText("git", ["verify-tag", "release-sign-probe"], { cwd: probeDir, allowFailure: true });
    if (!verified.ok) {
      throw new Error(`git verify-tag failed in signing probe: ${verified.stderr || verified.stdout}`);
    }
  } finally {
    rmSync(probeDir, { recursive: true, force: true });
  }
}

function readPackageVersionAt(root, ref = null) {
  const raw = ref
    ? execText("git", ["show", `${ref}:package.json`], { cwd: root }).stdout
    : readFileSync(join(root, "package.json"), "utf8");
  return JSON.parse(raw).version;
}

function resolveTagCommit(root, tag, remote = false) {
  if (!remote) {
    const res = execText("git", ["rev-parse", "--verify", "-q", `refs/tags/${tag}^{commit}`], {
      cwd: root,
      allowFailure: true,
    });
    return res.ok && res.stdout ? res.stdout : null;
  }
  const ls = execText("git", ["ls-remote", "--tags", "origin", `refs/tags/${tag}`, `refs/tags/${tag}^{}`], {
    cwd: root,
    allowFailure: true,
  });
  if (!ls.ok || !ls.stdout) return null;
  const lines = ls.stdout.split(/\r?\n/).filter(Boolean);
  const peeled = lines.find((line) => line.endsWith(`refs/tags/${tag}^{}`));
  const direct = lines.find((line) => line.endsWith(`refs/tags/${tag}`));
  return (peeled ?? direct ?? "").split(/\s+/)[0] || null;
}

function getLatestTag(root) {
  const res = execText("git", ["describe", "--tags", "--abbrev=0", "--match", "v*"], {
    cwd: root,
    allowFailure: true,
  });
  return res.ok && res.stdout ? res.stdout : null;
}

function getCommitsSince(root, sinceRef) {
  const range = sinceRef ? `${sinceRef}..HEAD` : "HEAD";
  const res = execText("git", ["log", "--pretty=format:%h%x09%s", range], { cwd: root, allowFailure: true });
  if (!res.ok || !res.stdout) return [];
  return res.stdout
    .split(/\r?\n/)
    .filter(Boolean)
    .map((line) => {
      const tab = line.indexOf("\t");
      return { hash: line.slice(0, tab), subject: line.slice(tab + 1) };
    });
}

function listWorkflowRuns(root, repo, workflowFile, { branch, event } = {}) {
  const params = new URLSearchParams({ per_page: "20" });
  if (branch) params.set("branch", branch);
  if (event) params.set("event", event);
  const payload = ghJson(["api", `repos/${repo}/actions/workflows/${workflowFile}/runs?${params.toString()}`], {
    cwd: root,
    allowFailure: true,
  });
  return payload?.workflow_runs ?? [];
}

function getRunJobs(root, repo, runId) {
  const pages = ghJson(["api", "--paginate", "--slurp", `repos/${repo}/actions/runs/${runId}/jobs?per_page=100`], {
    cwd: root,
    allowFailure: true,
  });
  if (!Array.isArray(pages)) return [];
  return pages.flatMap((page) => page.jobs ?? []);
}

function getGitHubRelease(root, tag) {
  const rel = ghJson(["release", "view", tag, "--json", "tagName,name,isDraft,url,assets"], {
    cwd: root,
    allowFailure: true,
  });
  if (!rel) return null;
  return {
    tagName: rel.tagName,
    name: rel.name,
    isDraft: Boolean(rel.isDraft),
    url: rel.url,
    assetCount: Array.isArray(rel.assets) ? rel.assets.length : 0,
  };
}

function observeSnapshot(root, repo, version, mode) {
  const tag = `v${version}`;
  const statusOut = execText("git", ["status", "--porcelain", "--untracked-files=all"], { cwd: root }).stdout;
  const edgeVersion = readPackageVersionAt(root);
  const changelog = readFileSync(join(root, "CHANGELOG.md"), "utf8");
  const edgeSha = execText("git", ["rev-parse", "refs/heads/edge"], { cwd: root, allowFailure: true }).stdout || null;
  const mainSha = execText("git", ["rev-parse", "refs/heads/main"], { cwd: root, allowFailure: true }).stdout || null;
  const originEdgeSha =
    execText("git", ["rev-parse", "refs/remotes/origin/edge"], { cwd: root, allowFailure: true }).stdout || null;
  const originMainSha =
    execText("git", ["rev-parse", "refs/remotes/origin/main"], { cwd: root, allowFailure: true }).stdout || null;
  const localTagSha = resolveTagCommit(root, tag, false);
  const remoteTagSha = resolveTagCommit(root, tag, true);

  let prequalRun = null;
  let tagCiRun = null;
  let publishRun = null;
  if (mainSha) {
    const mainDispatches = listWorkflowRuns(root, repo, "ci.yml", { branch: "main", event: "workflow_dispatch" });
    const matchedPrequal = mainDispatches.find((run) => run.head_sha === mainSha);
    if (matchedPrequal) {
      prequalRun = {
        id: matchedPrequal.id,
        status: matchedPrequal.status,
        conclusion: matchedPrequal.conclusion,
        url: matchedPrequal.html_url,
      };
    }
    const tagRuns = listWorkflowRuns(root, repo, "ci.yml", { branch: tag, event: "push" });
    const matchedTag = tagRuns.find((run) => run.head_sha === mainSha);
    if (matchedTag) {
      tagCiRun = {
        id: matchedTag.id,
        status: matchedTag.status,
        conclusion: matchedTag.conclusion,
        url: matchedTag.html_url,
      };
    }
    const pubRuns = listWorkflowRuns(root, repo, "publish.yml", { branch: tag, event: "workflow_dispatch" });
    const matchedPub = pubRuns.find((run) => run.head_sha === mainSha);
    if (matchedPub) {
      publishRun = {
        id: matchedPub.id,
        status: matchedPub.status,
        conclusion: matchedPub.conclusion,
        url: matchedPub.html_url,
      };
    }
  }
  const githubRelease = getGitHubRelease(root, tag);
  return {
    version,
    mode,
    edgeVersion,
    hasChangelogHeading: hasChangelogSection(changelog, version),
    workingTreeClean: statusOut === "",
    edgeSha,
    mainSha,
    originEdgeSha,
    originMainSha,
    localTagSha,
    remoteTagSha,
    prequalRun,
    tagCiRun,
    githubRelease,
    publishRun,
  };
}

function checkPrerequisites(root, { resume }) {
  step("prereq", "Checking Git, GitHub CLI, and signing prerequisites");
  const branch = execText("git", ["symbolic-ref", "--short", "HEAD"], { cwd: root, allowFailure: true }).stdout;
  if (branch !== "edge") {
    throw new Error(`Expected current branch to be "edge" (got "${branch || "detached HEAD"}")`);
  }
  info("  ✓ current branch is edge");

  const dirty = execText("git", ["status", "--porcelain", "--untracked-files=all"], { cwd: root }).stdout;
  if (dirty !== "") {
    throw new Error("Working tree is not clean; commit or stash local changes before running release");
  }
  info("  ✓ working tree is clean");

  execText("git", ["fetch", "--prune", "--tags", "origin"], { cwd: root });
  info("  ✓ fetched origin");

  const edgeBehind = Number(execText("git", ["rev-list", "--count", "edge..origin/edge"], { cwd: root }).stdout);
  if (edgeBehind > 0) {
    throw new Error(`Local edge is behind origin/edge by ${edgeBehind} commit(s); pull first`);
  }
  const mainBehind = Number(execText("git", ["rev-list", "--count", "main..origin/main"], { cwd: root }).stdout);
  const mainAhead = Number(execText("git", ["rev-list", "--count", "origin/main..main"], { cwd: root }).stdout);
  if (mainBehind > 0 || mainAhead > 0) {
    throw new Error(`Local main is not synced with origin/main (ahead=${mainAhead}, behind=${mainBehind})`);
  }
  const ffCheck = execText("git", ["merge-base", "--is-ancestor", "main", "edge"], { cwd: root, allowFailure: true });
  if (!ffCheck.ok) {
    throw new Error("main cannot be fast-forwarded to edge (branches have diverged)");
  }
  info("  ✓ main is synced with origin/main and fast-forwardable from edge");

  const auth = execText("gh", ["auth", "status"], { cwd: root, allowFailure: true });
  if (!auth.ok) {
    throw new Error(`gh auth status failed; run "gh auth login" first.\n${auth.stderr || auth.stdout}`);
  }
  info("  ✓ gh CLI is authenticated");

  const needsSigningProbe = !resume || !resolveTagCommit(root, `v${readPackageVersionAt(root)}`, true);
  if (needsSigningProbe) {
    dryRunGitSigning(root);
    info("  ✓ Git signing key unlocked and verified (dry-run tag signed & verified)");
  } else {
    info("  ✓ skipping signing probe (tag already pushed on origin)");
  }
}

async function editSectionInteractively(rl, version, initialSection) {
  let section = initialSection;
  for (;;) {
    info("\n--- Proposed CHANGELOG.md section ---");
    info(section.trimEnd());
    info("--- End of proposed section ---");
    const choice = (await rl.question("CHANGELOG notes: [a]ccept, [e]dit in $EDITOR, [q]uit [a]: "))
      .trim()
      .toLowerCase();
    if (choice === "" || choice === "a" || choice === "accept") return section;
    if (choice === "q" || choice === "quit") throw new Error("Release cancelled by user");
    if (choice === "e" || choice === "edit") {
      const editor = process.env.VISUAL || process.env.EDITOR || "vi";
      const dir = mkdtempSync(join(tmpdir(), "gopurs-changelog-"));
      const file = join(dir, `CHANGELOG-${version}.md`);
      try {
        writeFileSync(file, section, "utf8");
        execFileSync(editor, [file], { stdio: "inherit" });
        const edited = readFileSync(file, "utf8");
        const firstLine = edited.replace(/\r\n/g, "\n").trim().split("\n")[0] ?? "";
        if (firstLine !== `## [${version}]` && !firstLine.startsWith(`## [${version}] `)) {
          info(`Warning: section must begin with "## [${version}]". Please re-edit.`);
          continue;
        }
        section = edited.trimEnd() + "\n";
      } finally {
        rmSync(dir, { recursive: true, force: true });
      }
      continue;
    }
    info("Please enter a, e, or q.");
  }
}

async function sleep(ms) {
  await new Promise((resolvePromise) => setTimeout(resolvePromise, ms));
}

async function waitForNewRun(root, repo, workflowFile, { branch, event, headSha, afterMs, logger }) {
  const deadline = Date.now() + 3 * 60_000;
  while (Date.now() < deadline) {
    const runs = listWorkflowRuns(root, repo, workflowFile, { branch, event });
    const match = runs.find((run) => run.head_sha === headSha && Date.parse(run.created_at) >= afterMs - 10_000);
    if (match) return { id: match.id, url: match.html_url };
    await sleep(5_000);
  }
  logger.write(`Timed out waiting for ${workflowFile} run on ${branch} (${headSha.slice(0, 8)})`);
  throw new Error(`Could not find newly triggered ${workflowFile} run for ${branch}`);
}

async function waitUntilCompleted(root, repo, runId, timeoutMs = 5 * 60_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const run = ghJson(["api", `repos/${repo}/actions/runs/${runId}`], { cwd: root, allowFailure: true });
    if (run?.status === "completed") return run;
    await sleep(10_000);
  }
  throw new Error(`Run ${runId} did not reach completed state after cancel`);
}

async function watchWorkflowRun(
  root,
  repo,
  runId,
  { label, pollSeconds, nixHangMinutes, allowDraftRetry = false, logger },
) {
  let nixRetries = 0;
  let draftRetries = 0;
  const thresholdMs = nixHangMinutes * 60_000;
  const runUrl = `https://github.com/${repo}/actions/runs/${runId}`;
  logger.write(`Watching ${label}: ${runUrl}`);

  for (;;) {
    const run = ghJson(["api", `repos/${repo}/actions/runs/${runId}`], { cwd: root, allowFailure: true });
    if (!run) {
      logger.write(`Transient GitHub API read failure for run ${runId}; retrying next poll`);
      await sleep(pollSeconds * 1000);
      continue;
    }
    const jobs = getRunJobs(root, repo, runId);
    const doneCount = jobs.filter((job) => job.status === "completed" && job.conclusion === "success").length;
    const failedJobs = jobs.filter((job) => job.status === "completed" && job.conclusion === "failure");
    const activeJobs = jobs.filter((job) => job.status === "in_progress").map((job) => job.name);

    logger.write(
      `[${label}] run=${runId} attempt=${run.run_attempt} status=${run.status} conclusion=${run.conclusion ?? "-"} ok=${doneCount}/${jobs.length} active=[${activeJobs.slice(0, 4).join(", ")}${activeJobs.length > 4 ? ", ..." : ""}]`,
    );

    if (run.status === "completed") {
      if (run.conclusion === "success") {
        logger.write(`[${label}] succeeded: ${runUrl}`);
        return { id: runId, url: runUrl, attempt: run.run_attempt };
      }
      if (allowDraftRetry && draftRetries < MAX_DRAFT_RETRIES && isOnlyDraftPropagationFailure(jobs)) {
        draftRetries++;
        logger.write(
          `[${label}] only "Prepare the GitHub release for review" failed (draft API propagation race); running gh run rerun ${runId} --failed (retry ${draftRetries}/${MAX_DRAFT_RETRIES})`,
        );
        execText("gh", ["run", "rerun", String(runId), "--failed"], { cwd: root });
        await sleep(15_000);
        continue;
      }
      const failedNames = failedJobs.map((job) => job.name).join(", ") || "unknown";
      throw new Error(`${label} failed (run ${runUrl}, conclusion=${run.conclusion}, failed jobs: ${failedNames})`);
    }

    const stuck = detectStuckNixJob(jobs, Date.now(), thresholdMs);
    if (stuck) {
      const mins = Math.round(stuck.elapsedMs / 60_000);
      if (nixRetries >= MAX_NIX_RETRIES) {
        throw new Error(
          `${label}: Nix hang detected on "${stuck.jobName}" / "${stuck.stepName}" (${mins} min) and max retries (${MAX_NIX_RETRIES}) exhausted (${runUrl})`,
        );
      }
      nixRetries++;
      logger.write(
        `[${label}] Nix hang guard triggered: "${stuck.jobName}" stuck on "${stuck.stepName}" for ${mins} min (> ${nixHangMinutes} min). Cancelling & rerunning --failed (${nixRetries}/${MAX_NIX_RETRIES})...`,
      );
      execText("gh", ["run", "cancel", String(runId)], { cwd: root, allowFailure: true });
      await waitUntilCompleted(root, repo, runId);
      execText("gh", ["run", "rerun", String(runId), "--failed"], { cwd: root });
      await sleep(15_000);
      continue;
    }

    await sleep(pollSeconds * 1000);
  }
}

function startCaffeinate(logger) {
  if (process.platform !== "darwin") return null;
  try {
    const child = spawn("caffeinate", ["-i", "-w", String(process.pid)], {
      stdio: "ignore",
      detached: true,
    });
    child.unref();
    logger.write(`macOS caffeinate -i active (pid=${child.pid}, watching pid=${process.pid})`);
    return child;
  } catch (error) {
    logger.write(`Warning: could not launch caffeinate -i: ${error.message}`);
    return null;
  }
}

async function runChecked(runner, logger, command, args, cwd) {
  logger.write(`$ ${command} ${args.join(" ")}`);
  const status = await runner.run(command, args, { cwd });
  if (status.code !== 0) {
    throw new Error(`${command} ${args.join(" ")} exited with code ${status.code}`);
  }
}

function printPlan(plan) {
  step("plan", `Release plan for ${plan.tag} (mode: ${plan.mode})`);
  for (const item of plan.steps) {
    const badge =
      item.status === "done"
        ? "DONE"
        : item.status === "in_progress"
          ? "WAIT"
          : item.status === "blocked"
            ? "BLOCKED"
            : "TODO";
    info(`  [${badge.padEnd(7)}] ${item.label}`);
    info(`            ${item.detail}`);
  }
}

async function main(argv) {
  const options = parseArgs(argv);
  if (options.help) showUsage(USAGE);

  const root = repoRoot(import.meta.url);
  const repo = getRepoSlug(root);
  checkPrerequisites(root, { resume: options.resume });

  const currentVersion = readPackageVersionAt(root);
  const latestTag = getLatestTag(root);
  const commits = getCommitsSince(root, latestTag);
  const pins = extractSourcePins(root);
  const interactive = Boolean(process.stdin.isTTY && process.stdout.isTTY);
  const rl = interactive ? createInterface({ input: process.stdin, output: process.stdout }) : null;

  let targetVersion;
  let mode = options.mode;
  let changelogSection = null;

  try {
    step("config", `Current package.json version: ${currentVersion} (last tag: ${latestTag ?? "none"})`);
    if (options.resume) {
      targetVersion = options.version
        ? bumpVersion(currentVersion, options.version, { allowSame: true })
        : currentVersion;
      info(`  Resuming for version ${targetVersion}`);
    } else if (options.version) {
      targetVersion = bumpVersion(currentVersion, options.version);
    } else {
      if (!rl) throw new Error("--version is required in non-interactive mode");
      const preview = {
        "+patch": bumpVersion(currentVersion, "+patch"),
        "+minor": bumpVersion(currentVersion, "+minor"),
        "+major": bumpVersion(currentVersion, "+major"),
        "+rc": bumpVersion(currentVersion, "+rc"),
      };
      info(
        `  Bump choices: +patch (${preview["+patch"]}), +minor (${preview["+minor"]}), +major (${preview["+major"]}), +rc (${preview["+rc"]}), or explicit X.Y.Z[-rc.N]`,
      );
      const answer = (await rl.question("Next version [+patch]: ")).trim() || "+patch";
      targetVersion = bumpVersion(currentVersion, answer);
    }

    const tag = `v${targetVersion}`;
    if (!options.resume) {
      if (resolveTagCommit(root, tag, false) || resolveTagCommit(root, tag, true)) {
        throw new Error(`Tag ${tag} already exists; choose a newer version or pass --resume`);
      }
    }

    if (!mode) {
      if (!rl) {
        mode = "draft-only";
      } else {
        const modeAnswer = (await rl.question("Finish mode: [1] --draft-only (default), [2] --publish [1]: "))
          .trim()
          .toLowerCase();
        mode = modeAnswer === "2" || modeAnswer === "publish" || modeAnswer === "--publish" ? "publish" : "draft-only";
      }
    }

    const snapshot = observeSnapshot(root, repo, targetVersion, mode);
    const plan = deriveResumePlan(snapshot);
    if (plan.blockedReason) throw new Error(plan.blockedReason);

    const prepareStep = plan.steps.find((item) => item.id === "prepare_commit");
    if (prepareStep?.status === "todo") {
      const initialSection = renderChangelogSection({
        version: targetVersion,
        previousVersion: latestTag ? latestTag.replace(/^v/, "") : currentVersion,
        commits,
        pins,
      });
      changelogSection =
        rl && !options.yes ? await editSectionInteractively(rl, targetVersion, initialSection) : initialSection;
    }

    printPlan(plan);

    const stamp = new Date().toISOString().replace(/[:.]/g, "-");
    const logPath = join(options.logDir, `release-${tag}-${stamp}.log`);
    const summaryPath = join(options.logDir, `release-${tag}-${stamp}.json`);
    info(`\nLog file: ${logPath}`);

    if (options.dryRun) {
      info("\n[dry-run] No files, Git refs, or GitHub workflows were modified.");
      return;
    }

    if (!options.yes) {
      if (!rl) throw new Error("Pass --yes to run without interactive confirmation");
      const confirm = (await rl.question(`\nStart unattended release for ${tag} (${mode})? [y/N]: `))
        .trim()
        .toLowerCase();
      if (confirm !== "y" && confirm !== "yes") {
        info("Cancelled.");
        return;
      }
    }
  } finally {
    rl?.close();
  }

  // Phase 2: 100% autonomous execution (zero prompts)
  const tag = `v${targetVersion}`;
  const stamp = new Date().toISOString().replace(/[:.]/g, "-");
  const logPath = join(options.logDir, `release-${tag}-${stamp}.log`);
  const summaryPath = join(options.logDir, `release-${tag}-${stamp}.json`);
  const logger = new ReleaseLogger(logPath);
  const runner = new CommandRunner();
  const startedAt = Date.now();
  const summary = {
    version: targetVersion,
    tag,
    mode,
    repository: repo,
    startedAt: new Date(startedAt).toISOString(),
    status: "in_progress",
    runs: {},
    release: null,
    logPath,
  };
  const caffeinate = startCaffeinate(logger);

  try {
    let snapshot = observeSnapshot(root, repo, targetVersion, mode);
    let plan = deriveResumePlan(snapshot);
    if (plan.blockedReason) throw new Error(plan.blockedReason);

    const statusOf = (id) => plan.steps.find((item) => item.id === id)?.status;

    if (statusOf("prepare_commit") === "todo") {
      step("release", `Preparing ${targetVersion} on edge`);
      await runChecked(runner, logger, "npm", ["version", targetVersion, "--no-git-tag-version"], root);
      const changelogPath = join(root, "CHANGELOG.md");
      const updatedChangelog = insertChangelogSection(
        readFileSync(changelogPath, "utf8"),
        targetVersion,
        changelogSection,
      );
      writeFileSync(changelogPath, updatedChangelog, "utf8");
      logger.write(`Updated CHANGELOG.md with ## [${targetVersion}]`);

      await runChecked(runner, logger, "npm", ["run", "build"], root);
      await runChecked(runner, logger, "npm", ["run", "check:docs"], root);
      await runChecked(runner, logger, "npm", ["run", "format:check"], root);
      await runChecked(runner, logger, "npm", ["run", "test:package"], root);

      execText("git", ["add", "--", ...RELEASE_FILES], { cwd: root });
      execText("git", ["commit", "-m", `release: prepare ${targetVersion}`], { cwd: root });
      logger.write(`Committed release: prepare ${targetVersion} on edge`);
    }

    snapshot = observeSnapshot(root, repo, targetVersion, mode);
    plan = deriveResumePlan(snapshot);

    if (statusOf("push_branches") === "todo") {
      step("release", "Fast-forwarding main and pushing edge + main");
      execText("git", ["checkout", "main"], { cwd: root });
      try {
        execText("git", ["merge", "--ff-only", "edge"], { cwd: root });
      } finally {
        execText("git", ["checkout", "edge"], { cwd: root });
      }
      await runChecked(runner, logger, "git", ["push", "origin", "edge", "main"], root);
      execText("git", ["fetch", "--prune", "origin"], { cwd: root });
    }

    snapshot = observeSnapshot(root, repo, targetVersion, mode);
    plan = deriveResumePlan(snapshot);
    summary.commit = snapshot.mainSha;

    if (statusOf("prequalify_main") !== "done") {
      step("release", "Pre-qualifying main across all 3 platforms (ci.yml full=true)");
      let runId = snapshot.prequalRun && isRunActive(snapshot.prequalRun) ? snapshot.prequalRun.id : null;
      if (!runId) {
        const dispatchedAt = Date.now();
        execText("gh", ["workflow", "run", "ci.yml", "--ref", "main", "-f", "full=true"], { cwd: root });
        const found = await waitForNewRun(root, repo, "ci.yml", {
          branch: "main",
          event: "workflow_dispatch",
          headSha: snapshot.mainSha,
          afterMs: dispatchedAt,
          logger,
        });
        runId = found.id;
      }
      summary.runs.prequal = await watchWorkflowRun(root, repo, runId, {
        label: "prequalify-main",
        pollSeconds: options.pollSeconds,
        nixHangMinutes: options.nixHangMinutes,
        logger,
      });
    } else if (snapshot.prequalRun) {
      summary.runs.prequal = snapshot.prequalRun;
    }

    snapshot = observeSnapshot(root, repo, targetVersion, mode);
    plan = deriveResumePlan(snapshot);

    if (statusOf("tag_and_push") !== "done") {
      step("release", `Creating, verifying, and pushing signed tag ${tag}`);
      if (!resolveTagCommit(root, tag, false)) {
        execText("git", ["tag", "-s", tag, "-m", `gopurs ${targetVersion}`, "main"], { cwd: root });
      }
      execText("git", ["verify-tag", tag], { cwd: root });
      if (!resolveTagCommit(root, tag, true)) {
        await runChecked(runner, logger, "git", ["push", "origin", tag], root);
      }
      const refObj = ghJson(["api", `repos/${repo}/git/ref/tags/${tag}`], { cwd: root });
      const tagObj = ghJson(["api", `repos/${repo}/git/tags/${refObj.object.sha}`], { cwd: root });
      if (tagObj?.verification?.verified !== true) {
        throw new Error(`GitHub did not mark signed tag ${tag} as verified`);
      }
      logger.write(
        `Tag ${tag} pushed and GitHub-verified (${tagObj.sha.slice(0, 8)} -> ${snapshot.mainSha.slice(0, 8)})`,
      );
    }

    snapshot = observeSnapshot(root, repo, targetVersion, mode);
    plan = deriveResumePlan(snapshot);

    if (statusOf("qualify_tag_draft") !== "done") {
      step("release", `Qualifying ${tag} CI and creating draft GitHub Release`);
      let runId = snapshot.tagCiRun?.id ?? null;
      if (runId && snapshot.tagCiRun.status === "completed" && snapshot.tagCiRun.conclusion !== "success") {
        logger.write(`Resuming failed tag CI run ${runId} via gh run rerun --failed`);
        execText("gh", ["run", "rerun", String(runId), "--failed"], { cwd: root });
        await sleep(15_000);
      } else if (!runId) {
        const found = await waitForNewRun(root, repo, "ci.yml", {
          branch: tag,
          event: "push",
          headSha: snapshot.mainSha,
          afterMs: Date.now() - 5 * 60_000,
          logger,
        });
        runId = found.id;
      }
      summary.runs.tagCi = await watchWorkflowRun(root, repo, runId, {
        label: `tag-ci-${tag}`,
        pollSeconds: options.pollSeconds,
        nixHangMinutes: options.nixHangMinutes,
        allowDraftRetry: true,
        logger,
      });
      const release = getGitHubRelease(root, tag);
      if (!release || release.assetCount === 0) {
        throw new Error(`Expected GitHub release ${tag} with assets after CI success`);
      }
      summary.release = release;
      logger.write(`Draft GitHub Release ${tag} verified (${release.assetCount} assets): ${release.url}`);
    } else {
      summary.runs.tagCi = snapshot.tagCiRun;
      summary.release = snapshot.githubRelease;
    }

    if (mode === "publish") {
      snapshot = observeSnapshot(root, repo, targetVersion, mode);
      plan = deriveResumePlan(snapshot);
      if (statusOf("publish_release") !== "done") {
        step("release", `Dispatching publish.yml for ${tag}`);
        let runId = snapshot.publishRun && isRunActive(snapshot.publishRun) ? snapshot.publishRun.id : null;
        if (!runId) {
          const dispatchedAt = Date.now();
          execText("gh", ["workflow", "run", "publish.yml", "--ref", tag, "-f", `tag=${tag}`], { cwd: root });
          const found = await waitForNewRun(root, repo, "publish.yml", {
            branch: tag,
            event: "workflow_dispatch",
            headSha: snapshot.mainSha,
            afterMs: dispatchedAt,
            logger,
          });
          runId = found.id;
        }
        summary.runs.publish = await watchWorkflowRun(root, repo, runId, {
          label: `publish-${tag}`,
          pollSeconds: options.pollSeconds,
          nixHangMinutes: options.nixHangMinutes,
          logger,
        });
        summary.release = getGitHubRelease(root, tag);
      } else {
        summary.runs.publish = snapshot.publishRun;
        summary.release = snapshot.githubRelease;
      }
    }

    summary.status = "succeeded";
    summary.finishedAt = new Date().toISOString();
    summary.elapsedMinutes = Math.round(((Date.now() - startedAt) / 60_000) * 10) / 10;
    writeFileSync(summaryPath, JSON.stringify(summary, null, 2) + "\n", "utf8");

    step("done", `Release ${tag} completed (${mode}) in ${summary.elapsedMinutes} min`);
    info(`  Commit:   ${summary.commit}`);
    if (summary.runs.prequal?.url) info(`  Prequal:  ${summary.runs.prequal.url}`);
    if (summary.runs.tagCi?.url) info(`  Tag CI:   ${summary.runs.tagCi.url}`);
    if (summary.runs.publish?.url) info(`  Publish:  ${summary.runs.publish.url}`);
    if (summary.release?.url) {
      info(
        `  Release:  ${summary.release.url} (${summary.release.isDraft ? "draft" : "published"}, ${summary.release.assetCount} assets)`,
      );
    }
    info(`  Summary:  ${summaryPath}`);
    info(`  Log:      ${logPath}`);
  } catch (error) {
    summary.status = "failed";
    summary.error = error instanceof Error ? error.message : String(error);
    summary.finishedAt = new Date().toISOString();
    summary.elapsedMinutes = Math.round(((Date.now() - startedAt) / 60_000) * 10) / 10;
    writeFileSync(summaryPath, JSON.stringify(summary, null, 2) + "\n", "utf8");
    logger.write(`FAILED: ${summary.error}`);
    logger.write(`Resume with: npm run release -- --resume --version ${targetVersion} --${mode}`);
    throw error;
  } finally {
    runner.dispose();
    if (caffeinate?.pid) {
      try {
        process.kill(caffeinate.pid, "SIGTERM");
      } catch {
        // caffeinate already exited
      }
    }
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  main(process.argv.slice(2)).catch((error) => {
    if (error instanceof Interrupted) {
      fail(error.message, error.exitCode);
      return;
    }
    fail(`[release] ${error instanceof Error ? error.message : String(error)}`);
  });
}

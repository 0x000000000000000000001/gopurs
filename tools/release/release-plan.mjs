// Pure release planning, CI failure/hang detection, and CLI argument parsing for gopurs releases.
import { homedir } from "node:os";
import { join, resolve } from "node:path";
import { parseVersion } from "./release-version.mjs";

const NIX_STEP_PATTERN = /Check the Nix packages|Install the pinned Nix runner/i;

export const DEFAULT_NIX_HANG_MINUTES = 40;
export const DEFAULT_POLL_SECONDS = 60;
export const MAX_NIX_RETRIES = 2;
export const MAX_DRAFT_RETRIES = 1;
export const RELEASE_FILES = [
  "package.json",
  "package-lock.json",
  "CHANGELOG.md",
  "README.md",
  "docs/quickstart.md",
  "docs/migration.md",
  "docs/publication-scope.md",
];

export const USAGE = `Usage: npm run release -- [options]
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

export function isRunActive(run) {
  return Boolean(run && ["queued", "in_progress", "waiting", "pending", "requested"].includes(run.status));
}

export function isRunSuccess(run) {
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

// Git and GitHub CLI wrappers, release state observation, prerequisite checks, and workflow watching.
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { info, step } from "../lib/log.mjs";
import { hasChangelogSection } from "./release-version.mjs";
import {
  detectStuckNixJob,
  isOnlyDraftPropagationFailure,
  MAX_DRAFT_RETRIES,
  MAX_NIX_RETRIES,
} from "./release-plan.mjs";

export function execText(command, args, { cwd, env = process.env, allowFailure = false } = {}) {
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

export function ghJson(args, { cwd, allowFailure = false } = {}) {
  const result = execText("gh", args, { cwd, allowFailure });
  if (!result.ok) return null;
  if (!result.stdout) return null;
  return JSON.parse(result.stdout);
}

export function getRepoSlug(root) {
  const remote = execText("git", ["remote", "get-url", "origin"], { cwd: root }).stdout;
  const match = /github\.com[:/]([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?$/.exec(remote);
  if (!match) throw new Error(`Cannot determine GitHub repository slug from origin URL: ${remote}`);
  return match[1];
}

export function dryRunGitSigning(root) {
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

export function readPackageVersionAt(root, ref = null) {
  const raw = ref
    ? execText("git", ["show", `${ref}:package.json`], { cwd: root }).stdout
    : readFileSync(join(root, "package.json"), "utf8");
  return JSON.parse(raw).version;
}

export function resolveTagCommit(root, tag, remote = false) {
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

export function getLatestTag(root) {
  const res = execText("git", ["describe", "--tags", "--abbrev=0", "--match", "v*"], {
    cwd: root,
    allowFailure: true,
  });
  return res.ok && res.stdout ? res.stdout : null;
}

export function getCommitsSince(root, sinceRef) {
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

export function listWorkflowRuns(root, repo, workflowFile, { branch, event } = {}) {
  const params = new URLSearchParams({ per_page: "20" });
  if (branch) params.set("branch", branch);
  if (event) params.set("event", event);
  const payload = ghJson(["api", `repos/${repo}/actions/workflows/${workflowFile}/runs?${params.toString()}`], {
    cwd: root,
    allowFailure: true,
  });
  return payload?.workflow_runs ?? [];
}

export function getRunJobs(root, repo, runId) {
  const pages = ghJson(["api", "--paginate", "--slurp", `repos/${repo}/actions/runs/${runId}/jobs?per_page=100`], {
    cwd: root,
    allowFailure: true,
  });
  if (!Array.isArray(pages)) return [];
  return pages.flatMap((page) => page.jobs ?? []);
}

export function getGitHubRelease(root, tag) {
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

export function observeSnapshot(root, repo, version, mode) {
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

  const findMatchingRun = (workflowFile, filter) => {
    const match = listWorkflowRuns(root, repo, workflowFile, filter).find((run) => run.head_sha === mainSha);
    return match ? { id: match.id, status: match.status, conclusion: match.conclusion, url: match.html_url } : null;
  };
  let prequalRun = null;
  let tagCiRun = null;
  let publishRun = null;
  if (mainSha) {
    prequalRun = findMatchingRun("ci.yml", { branch: "main", event: "workflow_dispatch" });
    tagCiRun = findMatchingRun("ci.yml", { branch: tag, event: "push" });
    publishRun = findMatchingRun("publish.yml", { branch: tag, event: "workflow_dispatch" });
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

export function checkPrerequisites(root, { resume }) {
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

export async function editSectionInteractively(rl, version, initialSection) {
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

export async function sleep(ms) {
  await new Promise((resolvePromise) => setTimeout(resolvePromise, ms));
}

export async function waitForNewRun(root, repo, workflowFile, { branch, event, headSha, afterMs, logger }) {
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

export async function waitUntilCompleted(root, repo, runId, timeoutMs = 5 * 60_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const run = ghJson(["api", `repos/${repo}/actions/runs/${runId}`], { cwd: root, allowFailure: true });
    if (run?.status === "completed") return run;
    await sleep(10_000);
  }
  throw new Error(`Run ${runId} did not reach completed state after cancel`);
}

export async function watchWorkflowRun(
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

export function startCaffeinate(logger) {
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

export async function runChecked(runner, logger, command, args, cwd) {
  logger.write(`$ ${command} ${args.join(" ")}`);
  const status = await runner.run(command, args, { cwd });
  if (status.code !== 0) {
    throw new Error(`${command} ${args.join(" ")} exited with code ${status.code}`);
  }
}

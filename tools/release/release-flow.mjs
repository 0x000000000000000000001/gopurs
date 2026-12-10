#!/usr/bin/env node
// Interactive-start, unattended-finish end-to-end release runner for gopurs.
// Phase 1 (~30 s): checks prerequisites + signing key, selects version & changelog, confirms once.
// Phase 2 (autonomous, under caffeinate -i on macOS): bumps, validates, pushes, pre-qualifies,
// tags, waits for the signed draft release, and optionally dispatches publish.yml.
import { appendFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline/promises";
import { pathToFileURL } from "node:url";
import { fail, showUsage } from "../lib/cli.mjs";
import { info, step } from "../lib/log.mjs";
import { CommandRunner, Interrupted } from "../lib/process.mjs";
import { repoRoot } from "../lib/repo.mjs";
import { bumpVersion, extractSourcePins, insertChangelogSection, renderChangelogSection } from "./release-version.mjs";
import { deriveResumePlan, isRunActive, parseArgs, RELEASE_FILES, USAGE } from "./release-plan.mjs";
import {
  checkPrerequisites,
  editSectionInteractively,
  execText,
  getCommitsSince,
  getGitHubRelease,
  getLatestTag,
  getRepoSlug,
  ghJson,
  observeSnapshot,
  readPackageVersionAt,
  resolveTagCommit,
  runChecked,
  sleep,
  startCaffeinate,
  waitForNewRun,
  watchWorkflowRun,
} from "./release-github.mjs";

export {
  bumpVersion,
  categorizeCommits,
  compareVersions,
  extractSourcePins,
  formatGitHubPin,
  formatVersion,
  hasChangelogSection,
  insertChangelogSection,
  parseVersion,
  renderChangelogSection,
} from "./release-version.mjs";
export { deriveResumePlan, detectStuckNixJob, isOnlyDraftPropagationFailure, parseArgs } from "./release-plan.mjs";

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

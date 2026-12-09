import assert from "node:assert/strict";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import {
  bumpVersion,
  categorizeCommits,
  compareVersions,
  deriveResumePlan,
  detectStuckNixJob,
  extractSourcePins,
  hasChangelogSection,
  insertChangelogSection,
  isOnlyDraftPropagationFailure,
  parseArgs,
  parseVersion,
  renderChangelogSection,
} from "../../release/release-flow.mjs";
import { repoRoot } from "../../lib/repo.mjs";

const SHA_A = "a".repeat(40);
const SHA_B = "b".repeat(40);

test("SemVer parsing, comparison, and bump calculations cover stable and rc transitions", () => {
  assert.deepEqual(parseVersion("1.1.2"), { major: 1, minor: 1, patch: 2, rc: null, raw: "1.1.2" });
  assert.deepEqual(parseVersion("v1.2.0-rc.3"), { major: 1, minor: 2, patch: 0, rc: 3, raw: "1.2.0-rc.3" });
  assert.throws(() => parseVersion("1.2"));
  assert.throws(() => parseVersion("1.2.3-beta.1"));
  assert.throws(() => parseVersion("1.2.3-rc.0"));

  assert.equal(compareVersions("1.1.2", "1.1.2"), 0);
  assert.equal(compareVersions("1.1.2", "1.2.0-rc.1"), -1);
  assert.equal(compareVersions("1.2.0-rc.2", "1.2.0-rc.10"), -1);
  assert.equal(compareVersions("1.2.0-rc.10", "1.2.0"), -1);
  assert.equal(compareVersions("1.2.0", "1.2.0-rc.1"), 1);

  assert.equal(bumpVersion("1.1.2", "+patch"), "1.1.3");
  assert.equal(bumpVersion("1.1.2", "+minor"), "1.2.0");
  assert.equal(bumpVersion("1.1.2", "+major"), "2.0.0");
  assert.equal(bumpVersion("1.1.2", "+rc"), "1.1.3-rc.1");

  assert.equal(bumpVersion("1.2.0-rc.1", "+rc"), "1.2.0-rc.2");
  assert.equal(bumpVersion("1.2.0-rc.2", "+patch"), "1.2.0");
  assert.equal(bumpVersion("1.2.0-rc.2", "+minor"), "1.3.0");
  assert.equal(bumpVersion("1.2.0-rc.2", "+major"), "2.0.0");

  assert.equal(bumpVersion("1.1.2", "1.5.0"), "1.5.0");
  assert.equal(bumpVersion("1.1.2", "v1.5.0-rc.1"), "1.5.0-rc.1");
  assert.throws(() => bumpVersion("1.1.2", "1.1.2"), /must be greater/);
  assert.throws(() => bumpVersion("1.1.2", "1.1.1"), /must be greater/);
  assert.equal(bumpVersion("1.1.2", "1.1.2", { allowSame: true }), "1.1.2");
});

test("changelog rendering, pin extraction, and insertion keep Keep-a-Changelog structure intact", (t) => {
  const pins = extractSourcePins(repoRoot(import.meta.url));
  assert.deepEqual(
    pins.map((pin) => pin.label),
    ["purs-tast", "mu", "purescript-backend-optimizer"],
  );
  for (const pin of pins) assert.match(pin.value, /^[^/\s]+\/[^@\s]+@[a-f0-9]{40}$/);

  const tempDir = mkdtempSync(join(tmpdir(), "gopurs-release-pins-"));
  t.after(() => rmSync(tempDir, { recursive: true, force: true }));
  writeFileSync(
    join(tempDir, "bootstrap-sources.json"),
    JSON.stringify({
      compiler: { url: "https://github.com/org/purescript.git", rev: SHA_A },
      optimizer: { url: "https://github.com/org/pbo.git", rev: SHA_B },
    }),
  );
  writeFileSync(
    join(tempDir, "spago.yaml"),
    `workspace:\n  extraPackages:\n    mu:\n      git: https://github.com/org/mu.git\n      ref: ${SHA_A}\n`,
  );
  assert.deepEqual(extractSourcePins(tempDir), [
    { label: "purs-tast", value: `org/purescript@${SHA_A}` },
    { label: "mu", value: `org/mu@${SHA_A}` },
    { label: "purescript-backend-optimizer", value: `org/pbo@${SHA_B}` },
  ]);

  const groups = categorizeCommits([
    { hash: "11111111", subject: "feat(cli): add release runner" },
    { hash: "22222222", subject: "fix(ci): handle skipped placeholders" },
    { hash: "33333333", subject: "perf: inline ptr memo cache" },
    { hash: "44444444", subject: "release: prepare 1.1.2" },
  ]);
  assert.equal(groups.added.length, 1);
  assert.equal(groups.fixed.length, 1);
  assert.equal(groups.changed.length, 1);

  const section = renderChangelogSection({
    version: "1.1.3",
    previousVersion: "1.1.2",
    commits: [
      { hash: "11111111", subject: "feat(cli): add release runner" },
      { hash: "22222222", subject: "fix(ci): handle skipped placeholders" },
    ],
    pins: extractSourcePins(tempDir),
  });
  assert.ok(section.startsWith("## [1.1.3]\n"));
  assert.match(section, /### Added\n\n- feat\(cli\): add release runner \(`11111111`\)/);
  assert.match(section, /### Fixed\n\n- fix\(ci\): handle skipped placeholders \(`22222222`\)/);
  assert.match(section, /`mu`: `org\/mu@/);

  const baseChangelog = "# Changelog\n\n## [Unreleased]\n\n## [1.1.2]\n\nOld notes.\n";
  const updated = insertChangelogSection(baseChangelog, "1.1.3", section);
  assert.equal(hasChangelogSection(updated, "1.1.3"), true);
  assert.ok(updated.indexOf("## [Unreleased]") < updated.indexOf("## [1.1.3]"));
  assert.ok(updated.indexOf("## [1.1.3]") < updated.indexOf("## [1.1.2]"));
  assert.throws(() => insertChangelogSection(updated, "1.1.3", section), /already contains/);
  assert.throws(() => insertChangelogSection(baseChangelog, "1.1.3", "## [9.9.9]\nWrong\n"), /must start with/);
  assert.throws(() => insertChangelogSection("# Changelog\n\n## [1.1.2]\n", "1.1.3", section), /Unreleased/);
});

test("Nix hang guard triggers only on Nix steps exceeding threshold and draft retry matches only draft job", () => {
  const now = Date.parse("2026-12-05T12:00:00Z");
  const thresholdMs = 40 * 60_000;

  assert.equal(
    detectStuckNixJob(
      [
        {
          id: 1,
          name: "build and test (linux-amd64)",
          status: "in_progress",
          steps: [
            {
              name: "Check the Nix packages and TAST application",
              status: "in_progress",
              started_at: "2026-12-05T11:25:00Z",
            },
          ],
        },
        {
          id: 2,
          name: "build and test (darwin-arm64)",
          status: "in_progress",
          steps: [
            {
              name: "Run compiler, race, cache and fixture gates",
              status: "in_progress",
              started_at: "2026-12-05T10:00:00Z",
            },
          ],
        },
      ],
      now,
      thresholdMs,
    ),
    null,
  );

  const stuck = detectStuckNixJob(
    [
      {
        id: 1,
        name: "build and test (linux-amd64)",
        status: "in_progress",
        steps: [
          {
            name: "Check the Nix packages and TAST application",
            status: "in_progress",
            started_at: "2026-12-05T11:15:00Z",
          },
        ],
      },
    ],
    now,
    thresholdMs,
  );
  assert.equal(stuck?.jobId, 1);
  assert.equal(stuck?.jobName, "build and test (linux-amd64)");
  assert.equal(stuck?.elapsedMs, 45 * 60_000);

  assert.equal(
    isOnlyDraftPropagationFailure([
      { name: "build and test (linux-amd64)", conclusion: "success" },
      { name: "Prepare the GitHub release for review", conclusion: "failure" },
    ]),
    true,
  );
  assert.equal(
    isOnlyDraftPropagationFailure([
      { name: "fixtures (linux-arm64, shard 0)", conclusion: "failure" },
      { name: "Prepare the GitHub release for review", conclusion: "skipped" },
    ]),
    false,
  );
});

function baseSnapshot(overrides = {}) {
  return {
    version: "1.1.3",
    mode: "draft-only",
    edgeVersion: "1.1.2",
    hasChangelogHeading: false,
    workingTreeClean: true,
    edgeSha: SHA_A,
    mainSha: SHA_A,
    originEdgeSha: SHA_A,
    originMainSha: SHA_A,
    localTagSha: null,
    remoteTagSha: null,
    prequalRun: null,
    tagCiRun: null,
    githubRelease: null,
    publishRun: null,
    ...overrides,
  };
}

const statuses = (plan) => Object.fromEntries(plan.steps.map((item) => [item.id, item.status]));

test("deriveResumePlan idempotently resumes across every release stage and blocks immutable tag conflicts", () => {
  const fresh = deriveResumePlan(baseSnapshot());
  assert.equal(fresh.blockedReason, null);
  assert.deepEqual(statuses(fresh), {
    prepare_commit: "todo",
    push_branches: "todo",
    prequalify_main: "todo",
    tag_and_push: "todo",
    qualify_tag_draft: "todo",
  });

  const committedLocally = deriveResumePlan(
    baseSnapshot({
      edgeVersion: "1.1.3",
      hasChangelogHeading: true,
      edgeSha: SHA_B,
      mainSha: SHA_A,
      originEdgeSha: SHA_A,
      originMainSha: SHA_A,
    }),
  );
  assert.deepEqual(statuses(committedLocally), {
    prepare_commit: "done",
    push_branches: "todo",
    prequalify_main: "todo",
    tag_and_push: "todo",
    qualify_tag_draft: "todo",
  });

  const prequalRunning = deriveResumePlan(
    baseSnapshot({
      edgeVersion: "1.1.3",
      hasChangelogHeading: true,
      edgeSha: SHA_B,
      mainSha: SHA_B,
      originEdgeSha: SHA_B,
      originMainSha: SHA_B,
      prequalRun: { id: 101, status: "in_progress", conclusion: null },
    }),
  );
  assert.deepEqual(statuses(prequalRunning), {
    prepare_commit: "done",
    push_branches: "done",
    prequalify_main: "in_progress",
    tag_and_push: "todo",
    qualify_tag_draft: "todo",
  });

  const draftReadyPublish = deriveResumePlan(
    baseSnapshot({
      mode: "publish",
      edgeVersion: "1.1.3",
      hasChangelogHeading: true,
      edgeSha: SHA_B,
      mainSha: SHA_B,
      originEdgeSha: SHA_B,
      originMainSha: SHA_B,
      localTagSha: SHA_B,
      remoteTagSha: SHA_B,
      tagCiRun: { id: 202, status: "completed", conclusion: "success" },
      githubRelease: { isDraft: true, assetCount: 45, url: "https://example.invalid/release" },
    }),
  );
  assert.deepEqual(statuses(draftReadyPublish), {
    prepare_commit: "done",
    push_branches: "done",
    prequalify_main: "done",
    tag_and_push: "done",
    qualify_tag_draft: "done",
    publish_release: "todo",
  });

  const published = deriveResumePlan(
    baseSnapshot({
      mode: "publish",
      edgeVersion: "1.1.3",
      hasChangelogHeading: true,
      edgeSha: SHA_B,
      mainSha: SHA_B,
      originEdgeSha: SHA_B,
      originMainSha: SHA_B,
      localTagSha: SHA_B,
      remoteTagSha: SHA_B,
      tagCiRun: { id: 202, status: "completed", conclusion: "success" },
      githubRelease: { isDraft: false, assetCount: 45, url: "https://example.invalid/release" },
      publishRun: { id: 303, status: "completed", conclusion: "success" },
    }),
  );
  assert.ok(published.steps.every((item) => item.status === "done"));

  const movedTagConflict = deriveResumePlan(
    baseSnapshot({
      edgeVersion: "1.1.3",
      hasChangelogHeading: true,
      edgeSha: SHA_B,
      mainSha: SHA_B,
      originEdgeSha: SHA_B,
      originMainSha: SHA_B,
      remoteTagSha: SHA_A,
    }),
  );
  assert.match(movedTagConflict.blockedReason ?? "", /Never move pushed tags/);
  assert.equal(statuses(movedTagConflict).tag_and_push, "blocked");
});

test("parseArgs validates flags and rejects conflicting modes", () => {
  const parsed = parseArgs([
    "--version",
    "+minor",
    "--publish",
    "--dry-run",
    "--resume",
    "--yes",
    "--nix-hang-minutes",
    "35",
    "--poll-seconds",
    "30",
  ]);
  assert.equal(parsed.version, "+minor");
  assert.equal(parsed.mode, "publish");
  assert.equal(parsed.dryRun, true);
  assert.equal(parsed.resume, true);
  assert.equal(parsed.yes, true);
  assert.equal(parsed.nixHangMinutes, 35);
  assert.equal(parsed.pollSeconds, 30);

  assert.throws(() => parseArgs(["--draft-only", "--publish"]), /Cannot combine/);
  assert.throws(() => parseArgs(["--nix-hang-minutes", "0"]), /positive number/);
  assert.throws(() => parseArgs(["--unknown"]), /Unknown/);
});

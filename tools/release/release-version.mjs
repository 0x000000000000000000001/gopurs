// SemVer parsing/bumping, GitHub source pin extraction, and CHANGELOG.md helpers for gopurs releases.
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

const VERSION_PATTERN = /^(\d+)\.(\d+)\.(\d+)(?:-rc\.(\d+))?$/;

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

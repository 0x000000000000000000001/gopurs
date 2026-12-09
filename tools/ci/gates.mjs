import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const testsDirectory = fileURLToPath(new URL("../tests/", import.meta.url));

/**
 * Recursively list every `*.test.mjs` file under `directory`, returning sorted
 * POSIX paths relative to `directory` (e.g. `runtime/simd-kernels.test.mjs`).
 */
export function listTestFiles(directory, prefix = "") {
  const found = [];
  for (const entry of readdirSync(directory, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const rel = prefix ? `${prefix}/${entry.name}` : entry.name;
    if (entry.isDirectory()) {
      found.push(...listTestFiles(join(directory, entry.name), rel));
    } else if (entry.isFile() && entry.name.endsWith(".test.mjs")) {
      found.push(rel);
    }
  }
  return found.sort();
}

// Heavy multi-workspace campaigns stay in --full.
// Every other tools/tests/**/*.test.mjs file (excluding *-e2e.test.mjs) automatically
// runs in quick CI so new fast unit and contract tests stay aligned with --full.
export const FULL_ONLY_TESTS = Object.freeze([
  "cli/dev-specialization",
  "cache/driver-context-cache",
  "cache/driver-package-consumers",
  "cache/driver-packages",
  "cache/driver-source-cache",
  "opt/list-filter",
]);

export const ARCH_SENSITIVE_TESTS = Object.freeze([
  "runtime/divmod-peephole",
  "runtime/simd-kernels",
  "runtime/runtime-contracts",
]);

export const ARCH_SENSITIVE_TEST_FILES = Object.freeze(ARCH_SENSITIVE_TESTS.map((name) => `${name}.test.mjs`));

const fullOnlyFiles = new Set(FULL_ONLY_TESTS.map((name) => `${name}.test.mjs`));
for (const name of [...fullOnlyFiles, ...ARCH_SENSITIVE_TEST_FILES]) {
  if (!existsSync(join(testsDirectory, name))) {
    throw new Error(`Declared CI gate test is missing: tools/tests/${name}`);
  }
}

export const ALL_TEST_FILES = Object.freeze(listTestFiles(testsDirectory));

export const QUICK_TEST_FILES = Object.freeze(
  ALL_TEST_FILES.filter((name) => !name.endsWith("-e2e.test.mjs") && !fullOnlyFiles.has(name)),
);

export const QUICK_TESTS = Object.freeze(QUICK_TEST_FILES.map((name) => name.slice(0, -".test.mjs".length)));
export const NODE_GATES = Object.freeze(QUICK_TEST_FILES.map((name) => `Node ${name}`));

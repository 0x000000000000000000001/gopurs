import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const toolsDirectory = fileURLToPath(new URL("../", import.meta.url));

// Heavy multi-workspace campaigns and optional-host suites stay in --full.
// Every other tools/*.test.mjs file (excluding *-e2e.test.mjs) automatically
// runs in quick CI so new fast unit and contract tests stay aligned with --full.
export const FULL_ONLY_TESTS = Object.freeze([
  "dev-specialization",
  "driver-context-cache",
  "driver-package-consumers",
  "driver-packages",
  "driver-source-cache",
  "list-filter",
  "rust-host",
]);

export const ARCH_SENSITIVE_TESTS = Object.freeze(["divmod-peephole", "simd-kernels", "runtime-contracts"]);

export const ARCH_SENSITIVE_TEST_FILES = Object.freeze(ARCH_SENSITIVE_TESTS.map((name) => `${name}.test.mjs`));

const fullOnlyFiles = new Set(FULL_ONLY_TESTS.map((name) => `${name}.test.mjs`));
for (const name of [...fullOnlyFiles, ...ARCH_SENSITIVE_TEST_FILES]) {
  if (!existsSync(join(toolsDirectory, name))) {
    throw new Error(`Declared CI gate test is missing: tools/${name}`);
  }
}

export const QUICK_TEST_FILES = Object.freeze(
  readdirSync(toolsDirectory)
    .filter((name) => name.endsWith(".test.mjs") && !name.endsWith("-e2e.test.mjs") && !fullOnlyFiles.has(name))
    .sort(),
);

export const QUICK_TESTS = Object.freeze(QUICK_TEST_FILES.map((name) => name.slice(0, -".test.mjs".length)));
export const NODE_GATES = Object.freeze(QUICK_TEST_FILES.map((name) => `Node ${name}`));

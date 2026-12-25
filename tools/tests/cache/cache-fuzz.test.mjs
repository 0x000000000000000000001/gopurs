import assert from "node:assert/strict";
import { existsSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { test } from "node:test";
import { runFuzzCampaign } from "../cache-fuzz.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));

test("seeded incremental cache fuzzer maintains strict SHA-256 and runtime parity", () => {
  const hasLocalCompiler = existsSync(join(root, "bin/gopurs-native")) || existsSync(join(root, "bin/gopurs.js"));
  // Local builds include the canonical case-order directory creation fix for
  // Main/ vs main/ on case-insensitive filesystems; when running against an
  // older read-only fallback binary on macOS, default to AppMain unless overridden.
  const entryName =
    process.env.GOPURS_CACHE_FUZZ_ENTRY || (hasLocalCompiler || process.platform !== "darwin" ? "Main" : "AppMain");
  const steps = Number(process.env.GOPURS_CACHE_FUZZ_STEPS || 10);
  const summary = runFuzzCampaign({
    seed: 1,
    seeds: 1,
    steps,
    jobs: 2,
    entryName,
    quiet: true,
    minimize: false,
  });
  assert.equal(summary.totalEditSteps, steps);
  assert.equal(summary.sessions.length, 1);
  assert.equal(summary.sessions[0].passed, true);
  assert.ok(
    Object.keys(summary.opCounts).length >= 5,
    `expected diverse edit operators: ${JSON.stringify(summary.opCounts)}`,
  );
});

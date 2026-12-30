import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

import {
  largeWorkspaceArenaThreshold,
  releaseProcessArena,
  shouldReleaseProcessArena,
} from "../../../output/Gopurs.Frontend.MuHost/index.js";

const ROOT = resolve(fileURLToPath(new URL("../../..", import.meta.url)));

test("large-workspace process arena threshold only triggers at >= 250 modules with multi-threaded PBO", () => {
  assert.equal(largeWorkspaceArenaThreshold, 250);

  const moduleCounts = [0, 1, 100, 249, 250, 251, 3000];
  const workerCounts = [0, 1, 2, 4, 8];

  for (const modules of moduleCounts) {
    for (const jobs of workerCounts) {
      const expected = modules >= 250 && jobs > 1;
      assert.equal(
        shouldReleaseProcessArena(modules)(jobs),
        expected,
        `shouldReleaseProcessArena(${modules})(${jobs}) should be ${expected}`,
      );
    }
  }
});

test("releaseProcessArena is a safe idempotent no-op on the JS host", () => {
  assert.equal(typeof releaseProcessArena, "function");
  assert.doesNotThrow(() => {
    releaseProcessArena();
    releaseProcessArena();
  });
});

test("releaseProcessArena maintains 3-way host FFI parity and PURUST_PHASE_ARENA=1 override", () => {
  const pursSrc = readFileSync(join(ROOT, "src/Gopurs/Frontend/MuHost.purs"), "utf8");
  const jsSrc = readFileSync(join(ROOT, "src/Gopurs/Frontend/MuHost.js"), "utf8");
  const goSrc = readFileSync(join(ROOT, "src/Gopurs/Frontend/MuHost.go"), "utf8");
  const rsSrc = readFileSync(join(ROOT, "src/Gopurs/Frontend/MuHost.rs"), "utf8");

  assert.match(pursSrc, /foreign import releaseProcessArena :: Effect Unit/);
  assert.match(jsSrc, /export const releaseProcessArena = \(\) => \{\};/);
  assert.match(goSrc, /func ReleaseProcessArena\(\) \{\}/);
  assert.match(rsSrc, /pub fn releaseProcessArena\(\)/);
  assert.match(rsSrc, /PURUST_PHASE_ARENA/);
  assert.match(rsSrc, /perceus_ptr::PhaseArena::exit_process\(\)/);
});

test("both autonomous mu frontend and precompiled cache sessions guard large workspaces", () => {
  const compileSrc = readFileSync(join(ROOT, "src/Gopurs/Frontend/Compile.purs"), "utf8");
  const cacheSrc = readFileSync(join(ROOT, "src/Gopurs/Driver/Cache.purs"), "utf8");

  assert.match(compileSrc, /Host\.shouldReleaseProcessArena \(Set\.size keepSet\) config\.optimizerJobs/);
  assert.match(compileSrc, /Host\.shouldReleaseProcessArena \(Array\.length files\) config\.optimizerJobs/);
  assert.match(compileSrc, /Host\.releaseProcessArena/);
  assert.match(cacheSrc, /MuHost\.shouldReleaseProcessArena session\.count config\.optimizerJobs/);
  assert.match(cacheSrc, /MuHost\.releaseProcessArena/);
});

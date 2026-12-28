import assert from "node:assert/strict";
import { mkdtempSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import {
  initialProjectState,
  replaySequence,
  resolveCompiler,
  resolveLibraryRoot,
  runFuzzCampaign,
  syncDirectoryFiles,
} from "../cache-fuzz.mjs";

test("syncDirectoryFiles preserves exact nanosecond mtimeNs and byte size on first same-mtime edit", (t) => {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-fuzz-sync-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));

  syncDirectoryFiles(dir, { "Fuzz/Left.purs": "leftEval n = n + 13\n" });
  const before = statSync(join(dir, "Fuzz/Left.purs"), { bigint: true });
  assert.equal(before.mtimeNs % 1_000_000_000n, 0n, "baseline mtime should be whole-second quantized");

  // First same-mtime edit must preserve exact nanosecond mtimeNs AND size.
  syncDirectoryFiles(dir, { "Fuzz/Left.purs": "leftEval n = n + 15\n" }, new Set(["Fuzz/Left.purs"]));
  const after = statSync(join(dir, "Fuzz/Left.purs"), { bigint: true });
  assert.equal(after.mtimeNs, before.mtimeNs, "first same-mtime edit must keep exact nanosecond mtimeNs");
  assert.equal(after.size, before.size, "same-mtime edit must keep exact byte size");

  // Size-changing same-mtime edit must be rejected explicitly rather than silently drifting.
  assert.throws(
    () => syncDirectoryFiles(dir, { "Fuzz/Left.purs": "leftEval n = n + 150\n" }, new Set(["Fuzz/Left.purs"])),
    /changed byte length/,
  );
  // Relocating out of nested FFI subdir cleans empty parent dirs.
  writeFileSync(join(dir, "Fuzz/Foreign.go"), "package fuzz\n");
  syncDirectoryFiles(dir, { "Fuzz/Left.purs": "leftEval n = n + 15\n" });
});

test("replaySequence verifies APFS Main<->AltMain case transitions, same-mtime edits, absolute nested --ffi, overlays, edge literals, and error recovery", () => {
  const resolved = resolveCompiler(null, "native");
  const libRoot = resolveLibraryRoot(null);
  const opts = { host: resolved.host, jobs: 2 };

  const clone = (s) => JSON.parse(JSON.stringify(s));

  // State 0: Start on --main AltMain with absolute --ffi and nested Fuzz/Foreign.go + surrogate/IEEE-754 literals.
  const s0 = initialProjectState(1, "mixed", "Main", true);
  s0.flags.mainEntry = "AltMain";
  s0.ffiLocation = "ffiDirAbsNested";
  s0.edgeLiteralVariant = 2; // lone surrogates + -0.0 / +/-Inf / NaN

  // State 1: Transition AltMain -> Main (must canonicalize main/ -> Main/ on APFS) + switch to edge variant 3.
  const s1 = clone(s0);
  s1.rev = 1;
  s1.flags.mainEntry = "Main";
  s1.edgeLiteralVariant = 3;

  // State 2 (dev profile): Same-size same-mtime edit on Fuzz/Left.purs private body
  // (leftPrivateAdd: 5 -> 9, identical 1-digit byte length) with goPackageOverlay=true
  // so c1c_overlay activates and replaySequence MUST accept it via verifyOverlayStep.
  const devBase = clone(s1);
  devBase.flags.profile = "dev";
  const devEdit = clone(devBase);
  devEdit.rev = 2;
  devEdit.leftPrivateAdd = 9;
  devEdit.preserveMtimeFiles = ["Fuzz/Left.purs"];

  const overlayReplay = replaySequence(resolved.compiler, libRoot, [devBase, devEdit], opts);
  assert.equal(
    overlayReplay.failed,
    false,
    `replaySequence failed on active c1c_overlay + same-mtime step: ${JSON.stringify(overlayReplay)}`,
  );
  assert.equal(
    overlayReplay.overlayActive,
    true,
    "expected c1c_overlay to activate on single-module dev edit and be verified by replaySequence",
  );

  // Release-profile same-size same-mtime exported body edit on Fuzz/Left.purs (1 -> 7).
  const s2 = clone(s1);
  s2.rev = 2;
  s2.leftExportedBias = 7;
  s2.preserveMtimeFiles = ["Fuzz/Left.purs"];

  // State 3: Inject a compile error on Fuzz/Types.purs (reachable from AltMain), assert
  // rejection + recovery, AND transition Main -> AltMain (must canonicalize Main/ -> main/
  // on APFS) while relocating FFI to relative --ffi.
  const s3 = clone(s2);
  s3.rev = 3;
  s3.preserveMtimeFiles = [];
  s3.compileErrorInject = { kind: "type_error", file: "Fuzz/Types.purs" };
  s3.flags.mainEntry = "AltMain";
  s3.ffiLocation = "ffiDirRel";
  s3.edgeLiteralVariant = 0;

  const fullReplay = replaySequence(resolved.compiler, libRoot, [s0, s1, s2, s3], opts);
  assert.equal(fullReplay.failed, false, `directed replaySequence failed: ${JSON.stringify(fullReplay)}`);
});

test("seeded incremental cache fuzzer maintains strict SHA-256 and runtime parity on worktree compiler", () => {
  const entryName = process.env.GOPURS_CACHE_FUZZ_ENTRY || "Main";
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

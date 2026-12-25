import assert from "node:assert/strict";
import { cpSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { runGo, temporaryDirectory } from "../../lib/go.mjs";

const CONCURRENCY_TESTS = [
  "TestConcurrencyEventLoopShutdownAndRetainRaces",
  "TestConcurrencyEffectFnAffParallelForksAndCancellationRaces",
  "TestConcurrencyAVarStyleCallbackContention",
  "TestConcurrencyLazyCellForcingAndPanicRecovery",
  "TestConcurrencyLazyStepChainsAndPanicRetry",
  "TestConcurrencySTRefIsolationAndEffectRefContention",
  "TestConcurrencyPersistentOrdMapAndSharedCaches",
  "TestConcurrencyAutoParAndForkJoinStress",
];

test("runtime concurrency stress tests pass cleanly under go test -race -count=10", (t) => {
  const directory = temporaryDirectory(t, "gopurs-runtime-concurrency-race-");
  cpSync(new URL("../../../runtime/", import.meta.url), join(directory, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  const result = runGo(directory, [
    "test",
    "-race",
    "-json",
    "-count=10",
    "-timeout=90s",
    "-run",
    "^TestConcurrency",
    "./gopurs_runtime",
  ]);
  const counts = new Map();
  for (const line of result.stdout.trim().split("\n")) {
    if (!line) continue;
    const event = JSON.parse(line);
    if (event.Action === "pass" && event.Test) {
      counts.set(event.Test, (counts.get(event.Test) ?? 0) + 1);
    }
  }
  for (const name of CONCURRENCY_TESTS) {
    assert.equal(counts.get(name), 10, `${name}: expected 10 -race passes, got ${counts.get(name) ?? 0}`);
  }
});

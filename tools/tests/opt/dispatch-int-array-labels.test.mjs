import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { buildFixtureFrontend } from "../../harness/test-mu.mjs";
import { corePackages, prepareFixture } from "../../harness/test-workspace.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const compiler = join(root, "bin/gopurs");

const fixtureSource = `-- @dependencies: prelude effect console arrays st partial
module Main where

import Prelude
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST as STArray
import Effect (Effect)
import Effect.Console (log)

-- Boxed Int arrays from STArray.unsafeFreeze flow into 4-way scalar slice
-- dispatch (u8 / i32 / i64 / box). Predicates and mappers containing branches
-- emit end_branch_N labels that must be freshened per slice arm so Go never
-- reports duplicate labels in the same function scope.
checkFrozen :: Array Int -> { anyHit :: Boolean, allOk :: Boolean, kept :: Array Int, mapped :: Array Int, nubbed :: Array Int }
checkFrozen xs = ST.run do
  st <- STArray.new
  _ <- STArray.pushAll xs st
  frozen <- STArray.unsafeFreeze st
  let
    anyHit = Array.any (\\x -> if (x / 2) * 2 == x then x == 4 else false) frozen
    allOk = Array.all (\\x -> if x < 0 then false else if x > 100 then false else true) frozen
    kept = Array.filter (\\x -> if x == 0 then false else x /= 3) frozen
    mapped = map (\\x -> if x < 2 then x + 10 else if x == 4 then 40 else x) frozen
    nubbed = Array.nubByEq (\\a b -> if (a / 2) * 2 == a then a == b else false) xs
  pure { anyHit, allOk, kept, mapped, nubbed }

main :: Effect Unit
main = do
  let r1 = checkFrozen [ 1, 2, 3, 4, 2, 4 ]
  let r2 = checkFrozen [ 1, 3, 5 ]
  log (show r1.anyHit <> "|" <> show r1.allOk <> "|" <> show r1.kept <> "|" <> show r1.mapped <> "|" <> show r1.nubbed)
  log (show r2.anyHit <> "|" <> show r2.allOk <> "|" <> show r2.kept <> "|" <> show r2.mapped <> "|" <> show r2.nubbed)
`;

test("dispatchIntArrayLoop freshens Go branch labels across u8, i32, i64 and boxed arms", () => {
  const workspace = mkdtempSync(join(tmpdir(), "gopurs-dispatch-labels-"));
  let passed = false;
  try {
    const sourcePath = join(workspace, "DispatchLabels.purs");
    writeFileSync(sourcePath, fixtureSource);
    const fixture = prepareFixture(root, workspace, sourcePath, 0, corePackages(root));
    const project = fixture.directory;
    const output = join(project, "output");
    const env = {
      ...process.env,
      GOWORK: "off",
      GOMAXPROCS: "2",
      GOPURS_JS: "1",
      GOPURS_GO_PACKAGES: "0",
      GOPURS_PBO_JOBS: "1",
      GOPURS_PREPARE_JOBS: "1",
      GOPURS_EMIT_JOBS: "1",
      PATH: join(root, "node_modules/.bin") + ":" + process.env.PATH,
    };
    buildFixtureFrontend(root, project, env, { jsOracle: false });
    const gen = spawnSync(compiler, ["--main", "Main", "--force"], { cwd: project, env, encoding: "utf8" });
    assert.ifError(gen.error);
    assert.equal(gen.status, 0, (gen.stdout ?? "") + (gen.stderr ?? ""));

    const goCode = readFileSync(join(output, "purescript/Main.go"), "utf8");
    assert.match(goCode, /BorrowByteSlice/, "expected 4-way scalar Int slice dispatch");
    assert.match(goCode, /end_branch_\d+_u8:/, "expected freshened u8 branch label");
    assert.match(goCode, /end_branch_\d+_i32:/, "expected freshened i32 branch label");
    assert.match(goCode, /end_branch_\d+_i64:/, "expected freshened i64 branch label");
    assert.match(goCode, /end_branch_\d+_box:/, "expected freshened box branch label");

    const run = spawnSync("go", ["run", "./main"], { cwd: output, env, encoding: "utf8" });
    assert.ifError(run.error);
    assert.equal(run.status, 0, (run.stdout ?? "") + (run.stderr ?? ""));
    assert.equal(
      run.stdout.trim(),
      ["true|true|[1,2,4,2,4]|[11,2,3,40,2,40]|[1,2,3,4]", "false|true|[1,5]|[11,3,5]|[1,3,5]"].join("\n"),
    );
    passed = true;
  } finally {
    if (passed) rmSync(workspace, { recursive: true, force: true });
  }
});

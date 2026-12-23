import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const modes = [
  { name: "js", GOPURS_JS: "1" },
  { name: "native-parallel", GOPURS_JS: "0" },
].filter((mode) => !process.env.GOPURS_TEST_MODES || process.env.GOPURS_TEST_MODES.split(",").includes(mode.name));

const fixtureSource = `module Main where

import Prelude
import Data.Function.Uncurried (Fn2, Fn5, mkFn2, mkFn5, runFn2, runFn5)
import Effect (Effect)
import Effect.Console (log)

data Box a = Empty | Full a

newtype Tag = Tag String

-- 1. Top-level zero-arg uncurried function: safe to lift to Call_Main_topPair.
topPair :: Fn2 Int Number String
topPair = mkFn2 \\n x -> show n <> ":" <> show x

-- 2. Top-level curried worker directly returning a capturing mkFn2 across
-- Int, Number, String, Boolean, Record, ADT, and newtype payloads.
makeCombiner :: String -> Boolean -> { scale :: Number, offset :: Int } -> Fn2 (Box Int) Tag String
makeCombiner prefix invert cfg = mkFn2 \\box (Tag t) ->
  let
    v = case box of
      Empty -> cfg.offset
      Full k -> if invert then cfg.offset - k else cfg.offset + k
  in
    prefix <> "|" <> t <> "|" <> show v <> "|" <> show cfg.scale

-- 3. Top-level curried worker with an intermediate partial-application binding
-- (triggers inlinePartialWorker) returning a capturing mkFn5 (mirrors
-- Parsing.Combinators.between under --dev).
betweenLike :: forall a b c. (Int -> a -> Int) -> (Int -> b -> Int) -> (Int -> c -> Int) -> Fn5 Int a b c Boolean Int
betweenLike fOpen fClose fMid =
  let
    keepFirst = const (\\x -> x)
  in
    mkFn5 \\s a b c flag ->
      let
        s1 = fOpen s a
        s2 = fMid s1 c
        s3 = fClose s2 b
      in
        if flag then keepFirst s3 s1 else s3 + 1

main :: Effect Unit
main = do
  let
    c1 = makeCombiner "ok" false { scale: 1.5, offset: 10 }
    c2 = makeCombiner "inv" true { scale: 0.25, offset: 10 }
    fn5 = betweenLike (\\s a -> s + a) (\\s b -> s * b) (\\s c -> s + c)
  log (runFn2 topPair 7 2.5)
  log (runFn2 c1 (Full 4) (Tag "a"))
  log (runFn2 c2 (Full 4) (Tag "b"))
  log (runFn2 c2 Empty (Tag "e"))
  log (show (runFn5 fn5 2 3 4 5 true))
  log (show (runFn5 fn5 2 3 4 5 false))
`;

const expectedStdout = ["7:2.5", "ok|a|14|1.5", "inv|b|6|0.25", "inv|e|10|0.25", "5", "41", ""].join("\n");

test("uncurried abstractions inside workers never collide with or leak outer captures", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  t.after(() => {
    if (completed === modes.length && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1")
      rmSync(workspace, { recursive: true, force: true });
  });
  const env = {
    ...process.env,
    PATH: [join(root, "node_modules/.bin"), process.env.PATH].join(delimiter),
    GOWORK: "off",
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
    GOPURS_RUST: "0",
    GOPURS_GO_PACKAGE_OVERLAY: "1",
    GOPURS_BUILD_MANIFEST: "1",
    GOPURS_PREPARE_JOBS: "2",
    GOPURS_PBO_JOBS: "2",
    GOPURS_EMIT_JOBS: "2",
    GOPURS_PIPELINE: "1",
    GOPURS_FORCE_BUILD: "1",
  };
  for (const key of ["GOPURS_ALLOC_PROFILE", "GOPURS_COMPILER_SNAPSHOT", "PPROF"]) delete env[key];
  const packages = corePackages(root);
  const fixturePath = join(workspace, "UncurriedAbsInWorker.purs");
  writeFileSync(fixturePath, fixtureSource);

  for (const [index, mode] of modes.entries()) {
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(root, workspace, fixturePath, index, packages);
      let sequence = 0;
      const run = (label, command, args, cwd = directory, extraEnv = {}) => {
        const result = spawnSync(command, args, {
          cwd,
          env: { ...env, GOPURS_JS: mode.GOPURS_JS, ...extraEnv },
          encoding: "utf8",
          timeout: 120000,
          maxBuffer: 16 * 1024 * 1024,
        });
        writeFileSync(
          join(directory, "logs", `${sequence++}-${label}.log`),
          (result.stdout ?? "") + (result.stderr ?? ""),
        );
        assert.ifError(result.error);
        assert.equal(result.status, 0, `${label}\n${result.stdout}\n${result.stderr}`);
        return result.stdout;
      };

      for (const layout of ["1", "0"]) {
        for (const profile of ["release", "dev"]) {
          run(
            `compile-${profile}-pkg${layout}`,
            process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"),
            ["--spago", `--${profile}`, "--main", "Main"],
            directory,
            { GOPURS_GO_PACKAGES: layout },
          );
          assert.equal(
            run(`run-${profile}-pkg${layout}`, "go", ["run", "./main"], join(directory, "output")),
            expectedStdout,
          );
        }
      }
      completed++;
    });
  }
});

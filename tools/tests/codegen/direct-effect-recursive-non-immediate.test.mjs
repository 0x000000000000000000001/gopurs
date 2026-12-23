import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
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
import Effect (Effect)
import Effect.Console (log)
import Effect.Ref as Ref

data Step a = More a (Step a) | Stop

data Event = Line String | Done

-- Opaque callback driver (mirrors Node.ReadLine.question): invokes the
-- Effect-producing callback from an array of queued events without inlining.
foreign import driveEvents :: Array String -> (String -> Effect Unit) -> Effect Unit

-- 1. Single hoisted recursive Effect worker (with captures) whose body makes a
-- non-immediate recursive call inside a callback branch, while the outer do-block
-- calls it in immediate Effect position.
collectLines :: Array String -> String -> Effect String
collectLines inputs sep = do
  outRef <- Ref.new ""
  let
    go :: String -> Step String -> Effect Unit
    go prefix acc = driveEvents inputs \\line -> do
      if line == "." then
        Ref.write (prefix <> ":" <> render acc) outRef
      else
        go prefix (More line acc)
  go sep Stop
  Ref.read outRef
  where
  render :: Step String -> String
  render Stop = ""
  render (More h Stop) = h
  render (More h t) = render t <> sep <> h

-- 2. Single recursive Effect worker with Record + Int + Number + Boolean payload
-- and non-immediate branch call (0 captures and captured variants).
runRecordSteps :: Boolean -> Int -> Number -> Effect { n :: Int, x :: Number, tag :: String }
runRecordSteps flag limit scale = do
  ref <- Ref.new { n: 0, x: 0.0, tag: "" }
  let
    step :: { n :: Int, x :: Number, flag :: Boolean } -> Effect Unit
    step st = do
      let
        eff :: Effect Unit
        eff =
          if st.n >= limit then
            Ref.write { n: st.n, x: st.x, tag: if st.flag then "on" else "off" } ref
          else
            step { n: st.n + 1, x: st.x + scale, flag: not st.flag }
      eff
  step { n: 0, x: 0.0, flag }
  Ref.read ref

-- 3. Single non-hoisted recursive Effect worker (>10 captures prevents hoisting
-- so both Exec_local_ and Call_local_ stay local closures whose var declarations
-- must precede their func assignments).
runManyCaps :: Int -> Effect Int
runManyCaps base = do
  ref <- Ref.new 0
  let
    c0 = base + 1
    c1 = base + 2
    c2 = base + 3
    c3 = base + 4
    c4 = base + 5
    c5 = base + 6
    c6 = base + 7
    c7 = base + 8
    c8 = base + 9
    c9 = base + 10
    c10 = base + 11
    go :: Int -> Int -> Effect Unit
    go k acc = do
      let
        next :: Effect Unit
        next =
          if k <= 0 then
            Ref.write (acc + c0 + c1 + c2 + c3 + c4 + c5 + c6 + c7 + c8 + c9 + c10) ref
          else
            go (k - 1) (acc + k)
      next
  go 4 0
  Ref.read ref

-- 4. Mutually recursive Effect workers where peer bodies make non-immediate
-- cross-calls through a thunk binding while the outer block invokes ping
-- immediately.
runMutual :: String -> Int -> Effect String
runMutual label start = do
  ref <- Ref.new ""
  let
    ping :: Int -> String -> Effect Unit
    ping k s = do
      let
        action :: Effect Unit
        action =
          if k <= 0 then Ref.write (label <> ":" <> s) ref
          else pong (k - 1) (s <> "P")
      action

    pong :: Int -> String -> Effect Unit
    pong k s = do
      let
        action :: Effect Unit
        action =
          if k <= 0 then Ref.write (label <> ":" <> s) ref
          else ping (k - 1) (s <> "Q")
      action
  ping start ""
  Ref.read ref

main :: Effect Unit
main = do
  s1 <- collectLines [ "alpha", "beta", "." ] "|"
  r2 <- runRecordSteps true 3 0.5
  n3 <- runManyCaps 1
  s4 <- runMutual "m" 5
  log s1
  log (show r2.n <> "," <> show r2.x <> "," <> r2.tag)
  log (show n3)
  log s4
`;

// Stateful across recursive calls so each callback invocation advances to the next line.
const fixtureFfiGo = `package Main

var queueIdx = 0

func DriveEvents(events []string, cb func(string) func()) func() {
\treturn func() {
\t\tif queueIdx < len(events) {
\t\t\tev := events[queueIdx]
\t\t\tqueueIdx++
\t\t\tcb(ev)()
\t\t}
\t}
}
`;

const expectedStdout = ["|:alpha|beta", "3,1.5,off", "87", "m:PQPQP", ""].join("\n");

test("recursive direct-effect workers resolve non-immediate Call_ references cleanly across hoisted, local, and mutual shapes", async (t) => {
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
  const fixturePath = join(workspace, "DirectEffectRecursiveNonImmediate.purs");
  writeFileSync(fixturePath, fixtureSource);

  for (const [index, mode] of modes.entries()) {
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(root, workspace, fixturePath, index, packages);
      writeFileSync(join(directory, "src", "Main.go"), fixtureFfiGo);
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
          const generated = join(directory, "output/purescript");
          const mainGo = readdirSync(generated, { recursive: true })
            .filter((name) => name.endsWith(".go") && name.includes("Main"))
            .map((name) => readFileSync(join(generated, name), "utf8"))
            .join("\n");
          assert.doesNotMatch(
            mainGo,
            /Apply\d*\(go__go_\d+_\d+_\d+/,
            `${profile} pkg=${layout}: hoisted Exec_ must not reference undeclared local go__go_*`,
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

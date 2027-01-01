// Typeclass dictionary StructGetters must box every unboxed field representation
// (nullable-pointer ADTs, tagged ADTs, enums, records with nested ADTs, typed
// slices, primitives, and newtypes) identically to the JS backend.
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { buildFixtureFrontend } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const modes = [
  { name: "js", GOPURS_JS: "1" },
  { name: "native-parallel", GOPURS_JS: "0" },
].filter((mode) => !process.env.GOPURS_TEST_MODES || process.env.GOPURS_TEST_MODES.split(",").includes(mode.name));

test("typeclass dictionary StructGetters box all unboxed field types in Release and Dev", async (t) => {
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
    GOPURS_GO_PACKAGES: "1",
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
  for (const [index, mode] of modes.entries())
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(
        root,
        workspace,
        join(root, "tools/fixtures/dict-struct-getter-boxing.purs"),
        index,
        packages,
      );
      let sequence = 0;
      const run = (label, command, args, cwd = directory) => {
        const result = spawnSync(command, args, {
          cwd,
          env: { ...env, GOPURS_JS: mode.GOPURS_JS },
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
      buildFixtureFrontend(root, directory, env);
      const reference = run("javascript", "node", [
        "--input-type=module",
        "-e",
        'import { main } from "./output/Main/index.js"; main();',
      ]);
      assert.match(reference, /alpha\|count=7\|.*\|pres=Required\|meta=Alpha field\/false\/Nothing/);
      assert.match(
        reference,
        /beta\|count=-3\|.*\|pres=Optional\(int:42,default-42\)\|meta=Beta field\/true\/Just\[x,y,z\]/,
      );
      assert.match(
        reference,
        /gamma\|count=0\|.*\|pres=Optional\(just:fallback,none\)\|meta=Gamma field\/false\/Just\[\]/,
      );
      for (const profile of ["release", "dev"]) {
        run(profile, process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"), [`--${profile}`, "--main", "Main"]);
        assert.equal(run(`${profile}-go`, "go", ["run", "./main"], join(directory, "output")), reference);
      }
      completed++;
    });
});

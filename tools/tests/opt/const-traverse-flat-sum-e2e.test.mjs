// End-to-end multi-type regression test for ArrayTraverseConst, ArrayTraverse
// (Identity/Maybe/Either), FlatSumAdts, unboxed Either/Maybe in closed records,
// IsSymbol Record ops, and LinearLoopSlices/LinearLoopRecordState.
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, readdirSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { findTypedCompiler } from "../../build/native-workspace.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const modes = [
  { name: "js", GOPURS_JS: "1" },
  { name: "native-parallel", GOPURS_JS: "0" },
].filter((mode) => !process.env.GOPURS_TEST_MODES || process.env.GOPURS_TEST_MODES.split(",").includes(mode.name));

function emittedWorker(directory, name) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    if (entry.name === ".gopurs-cache") continue;
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      const found = emittedWorker(path, name);
      if (found) return found;
      continue;
    }
    if (!entry.name.endsWith(".go")) continue;
    const source = readFileSync(path, "utf8");
    const start = source.indexOf(`func ${name}(`);
    if (start >= 0) {
      let depth = 0;
      let opened = false;
      for (let i = start; i < source.length; i++) {
        if (source[i] === "{") {
          depth++;
          opened = true;
        } else if (source[i] === "}") {
          depth--;
          if (opened && depth === 0) return source.slice(start, i + 1);
        }
      }
      return source.slice(start);
    }
  }
  return "";
}

test("Const/Identity/Maybe/Either traversals, FlatSumAdts, unboxed record sums, and lens loops match JS oracle across all types", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  t.after(() => {
    if (completed === modes.length && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1") {
      rmSync(workspace, { recursive: true, force: true });
    }
  });
  const typedBin = join(workspace, "typed-bin");
  mkdirSync(typedBin);
  symlinkSync(findTypedCompiler(root, process.env.GOPURS_PURS), join(typedBin, "purs"));
  const env = {
    ...process.env,
    PATH: [typedBin, join(root, "node_modules/.bin"), process.env.PATH].join(delimiter),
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

  for (const [index, mode] of modes.entries()) {
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(
        root,
        workspace,
        join(root, "tools/fixtures/const-traverse-flat-sum.purs"),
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
        return result.stdout.trim();
      };

      run("frontend", "spago", ["build", "-q", "--offline"]);
      const jsOracle = run("javascript", "node", [
        "--input-type=module",
        "-e",
        'import { main } from "./output/Main/index.js"; main();',
      ]);

      // Sanity-check key semantic assertions against the JS oracle itself.
      assert.ok(jsOracle.includes("sumInt=-2147483643"), `expected Int32 wrap-around in oracle:\n${jsOracle}`);
      assert.ok(jsOracle.includes("sumNumNaN=NaN"), `expected NaN propagation in oracle:\n${jsOracle}`);
      assert.ok(jsOracle.includes("callerUnchanged=[8,3]"), `expected immutable caller slice in oracle:\n${jsOracle}`);

      if (process.env.GOPURS_TEST_FRONTEND_ONLY !== "1") {
        const gopursBin = join(root, "bin/gopurs");
        run("gopurs-release", gopursBin, ["--spago", "--main", "Main", "-o", "app"]);
        const goOut = run("go-run", join(directory, "app"), []);
        assert.equal(goOut, jsOracle, `Go output must match JS oracle bit-for-bit (${mode.name})`);

        // Verify key general optimizations fired in generated Go:
        const outDir = join(directory, "output");
        const sumIntGo = emittedWorker(outDir, "Call_Main_sumIntConst");
        assert.ok(sumIntGo.includes("int32("), `sumIntConst should use int32 accumulator:\n${sumIntGo}`);
        assert.ok(
          !sumIntGo.includes("traverseArrayImpl") && !sumIntGo.includes("Call_Data_Traversable_traverse"),
          `sumIntConst must fuse Const traversal:\n${sumIntGo}`,
        );

        const xorIntGo = emittedWorker(outDir, "Call_Main_xorIntConst");
        assert.ok(
          xorIntGo.includes("int32(") && !xorIntGo.includes("traverseArrayImpl"),
          `xorIntConst must fuse Const bit-xor traversal:\n${xorIntGo}`,
        );

        const allBoolGo = emittedWorker(outDir, "Call_Main_allBoolConst");
        assert.ok(
          !allBoolGo.includes("traverseArrayImpl") && !allBoolGo.includes("Call_Data_Traversable_traverse"),
          `allBoolConst must fuse Const bool-and traversal:\n${allBoolGo}`,
        );

        const anyBoolGo = emittedWorker(outDir, "Call_Main_anyBoolConst");
        assert.ok(
          !anyBoolGo.includes("traverseArrayImpl") && !anyBoolGo.includes("Call_Data_Traversable_traverse"),
          `anyBoolConst must fuse Const bool-or traversal:\n${anyBoolGo}`,
        );

        const idGo = emittedWorker(outDir, "Call_Main_traverseIdentityMixed");
        assert.ok(!idGo.includes("traverseArrayImpl"), `traverseIdentityMixed must lower Identity traversal:\n${idGo}`);

        const mbGo = emittedWorker(outDir, "Call_Main_traverseMaybeMixed");
        assert.ok(!mbGo.includes("traverseArrayImpl"), `traverseMaybeMixed must lower Maybe traversal:\n${mbGo}`);

        const eiGo = emittedWorker(outDir, "Call_Main_traverseEitherMixed");
        assert.ok(!eiGo.includes("traverseArrayImpl"), `traverseEitherMixed must lower Either traversal:\n${eiGo}`);

        const unlawfulGo = emittedWorker(outDir, "Call_Main_unlawfulConst") || emittedWorker(outDir, "Get_Main_main");
        assert.ok(unlawfulGo.length > 0, "unlawfulConst binding emitted");
        assert.ok(
          unlawfulGo.includes("Get_Main_applicativeMutatingConst"),
          `unlawfulConst must fail closed and retain generic applicativeMutatingConst traversal:\n${unlawfulGo}`,
        );

        // Also test --dev profile matches JS oracle bit-for-bit.
        run("gopurs-dev", gopursBin, ["--spago", "--dev", "--main", "Main", "-o", "app-dev"]);
        const devOut = run("go-run-dev", join(directory, "app-dev"), []);
        assert.equal(devOut, jsOracle, `Go --dev output must match JS oracle bit-for-bit (${mode.name})`);
      }
      completed++;
    });
  }
});

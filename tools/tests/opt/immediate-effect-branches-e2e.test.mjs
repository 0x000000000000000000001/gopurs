import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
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

function emittedFunction(source, name) {
  const match = new RegExp(`(?:^|\\n)(func ${name}\\()`).exec(source);
  if (!match) return "";
  const start = match.index + (match[0].startsWith("\n") ? 1 : 0);
  let i = start + match[1].length - 1,
    parens = 0;
  for (; i < source.length; i++) {
    if (source[i] === "(") parens++;
    else if (source[i] === ")") {
      parens--;
      if (parens === 0) {
        i++;
        break;
      }
    }
  }
  const skipBrace = (pos) => {
    let depth = 0,
      str = false,
      raw = false,
      rune = false,
      line = false,
      block = false;
    for (let j = pos; j < source.length; j++) {
      const c = source[j],
        n = source[j + 1];
      if (line) {
        if (c === "\n") line = false;
        continue;
      }
      if (block) {
        if (c === "*" && n === "/") {
          block = false;
          j++;
        }
        continue;
      }
      if (str) {
        if (c === "\\") {
          j++;
          continue;
        }
        if (c === '"') str = false;
        continue;
      }
      if (raw) {
        if (c === "`") raw = false;
        continue;
      }
      if (rune) {
        if (c === "\\") {
          j++;
          continue;
        }
        if (c === "'") rune = false;
        continue;
      }
      if (c === "/" && n === "/") {
        line = true;
        j++;
        continue;
      }
      if (c === "/" && n === "*") {
        block = true;
        j++;
        continue;
      }
      if (c === '"') {
        str = true;
        continue;
      }
      if (c === "`") {
        raw = true;
        continue;
      }
      if (c === "'") {
        rune = true;
        continue;
      }
      if (c === "{") depth++;
      else if (c === "}") {
        depth--;
        if (depth === 0) return j + 1;
      }
    }
    return source.length;
  };
  while (i < source.length) {
    if (source[i] === "{") {
      const before = source.slice(start, i);
      if (/(?:struct|interface)\s*$/.test(before)) {
        i = skipBrace(i);
        continue;
      }
      return source.slice(start, skipBrace(i));
    }
    i++;
  }
  return "";
}

test("immediate effect branches preserve source traces, saved actions, nested effects and thrown conditions", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  console.log(`Immediate effect branches workspace: ${workspace}`);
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
        join(root, "tools/fixtures/immediate-effect-branches/Main.purs"),
        index,
        packages,
      );
      let sequence = 0;
      const run = (label, command, args, cwd = directory) => {
        console.log(`${mode.name}: ${label}`);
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
      const expected = run("javascript", "node", [
        "--input-type=module",
        "-e",
        'import { main } from "./output/Main/index.js"; main();',
      ]);
      assert.match(expected, /true\nX\n/, "a throwing condition leaves only its own trace");
      assert.match(expected, /false\nXFZEZ\n/, "a nonthrowing false condition constructs and executes the fallback");
      for (const profile of ["release", "dev"]) {
        run(profile, process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"), [`--${profile}`, "--main", "Main"]);
        const generated = join(directory, "output/purescript");
        const source = readdirSync(generated, { recursive: true })
          .filter((name) => name.endsWith(".go"))
          .map((name) => readFileSync(join(generated, name), "utf8"))
          .join("\n");
        const callers = Object.fromEntries(
          ["choose", "nested", "makeSaved", "returned", "failing"].map((name) => [
            name,
            emittedFunction(source, `Get_Main_${name}`) +
              emittedFunction(source, `Call_Main_${name}`) +
              emittedFunction(source, `Exec_Main_${name}`),
          ]),
        );
        assert.ok(callers.choose.length > 0);
        // Inspect the actual source worker: a selected pure branch should assign
        // its result (unboxed or boxed); direct Exec_ workers allocate zero closures,
        // while Call_ wrappers keep only the single outer saved action closure.
        assert.match(callers.choose, /(?:return|=)\s*(?:(?:r|r_|gopurs_runtime)\.Int\()?\s*int64\(7\)?\)?/);
        const chooseExec = emittedFunction(source, "Exec_Main_choose");
        const chooseWorker = emittedFunction(source, "Call_Main_choose");
        if (chooseExec) {
          assert.equal(
            (chooseExec.match(/\.Func\(/g) ?? []).length,
            0,
            "direct Exec_ choose worker allocates zero closures",
          );
        } else {
          assert.equal(
            (chooseWorker.match(/\.Func\(/g) ?? []).length,
            1,
            "only the saved outer action remains a closure",
          );
        }
        writeFileSync(join(directory, "logs", `${profile}-callers.json`), JSON.stringify(callers, null, 2) + "\n");
        assert.equal(run(`${profile}-go`, "go", ["run", "./main"], join(directory, "output")), expected);
      }
      completed++;
    });
});

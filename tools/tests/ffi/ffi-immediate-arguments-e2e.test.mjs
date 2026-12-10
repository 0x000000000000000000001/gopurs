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
const expected = [
  "42",
  "42",
  "retained!",
  "7",
  "8",
  "11",
  "12",
  "21",
  "[2,4]",
  "17",
  "7",
  "23",
  "23",
  "FE".repeat(12) + "FFEEE",
  "",
].join("\n");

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

test("cached FFI arguments preserve repeated effects, captures, structured values and saved actions", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  console.log(`Immediate FFI argument workspace: ${workspace}`);
  t.after(() => {
    if (completed === modes.length && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1")
      rmSync(workspace, { recursive: true, force: true });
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
  for (const [index, mode] of modes.entries())
    await t.test(mode.name, () => {
      const { directory } = prepareFixture(
        root,
        workspace,
        join(root, "tools/fixtures/ffi-immediate-arguments.purs"),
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
      run("frontend", "spago", ["build", "-q", "--offline"]);
      assert.equal(
        run("javascript", "node", [
          "--input-type=module",
          "-e",
          'import { main } from "./output/Main/index.js"; main();',
        ]),
        expected,
      );
      for (const profile of ["release", "dev"]) {
        run(profile, process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"), [`--${profile}`, "--main", "Main"]);
        const generated = join(directory, "output/purescript");
        const source = readdirSync(generated, { recursive: true })
          .filter((name) => name.endsWith(".go"))
          .map((name) => readFileSync(join(generated, name), "utf8"))
          .join("\n");
        assert.ok(
          /func Get___gopurs_ffi_argument_Main_\d+\(\) interface\{\}/.test(source),
          `${profile}: scalar interface cache emitted`,
        );
        assert.ok(
          /__ffi_effect_arg_\d+\s*:=\s*(?:Get___gopurs_ffi_argument_Main_\d+\(\)|interface\{\}\()/.test(source),
          `${profile}: direct polymorphic interface arguments emitted`,
        );
        const callers = Object.fromEntries(
          ["literalInt", "literalText", "changing", "changingWithContinuation", "nested"].map((name) => {
            let body = emittedFunction(source, `Get_Main_${name}`) + emittedFunction(source, `Call_Main_${name}`);
            for (const match of body.matchAll(/\b(Cap[12]_Main_\d+)\b/g)) {
              body += "\n" + emittedFunction(source, match[1]);
            }
            return [name, body];
          }),
        );
        for (const name of ["literalInt", "literalText", "changingWithContinuation", "nested"]) {
          const caller = callers[name];
          assert.match(caller, /Main_Identity\(/, `${profile}: ${name} must invoke the direct immediate FFI factory`);
          assert.doesNotMatch(caller, /Get_Main_identity\(/, `${profile}: ${name} must bypass the boxed wrapper`);
        }
        // PBO turns this final bind/pure into a terminal action invocation,
        // outside the adjacent EffectBind specialization checked above.
        assert.match(callers.changing, /Get_Main_identity\(\)/, `${profile}: terminal action retains its generic path`);
        writeFileSync(join(directory, "logs", `${profile}-callers.json`), JSON.stringify(callers, null, 2) + "\n");
        assert.equal(run(`${profile}-go`, "go", ["run", "./main"], join(directory, "output")), expected);
      }
      completed++;
    });
});

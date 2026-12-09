// Check observable results against a source-level oracle in both compiler hosts.
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, readdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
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
  [-2147483648, 2147483647, 3, 6],
  [2147483641, -2147483648, 3, 6],
  [2147483634, -2147483646, 3, 6],
  [2147483606, -2147483628, 3, 6],
  [2147483599, -2147483628, 3, 6],
  [2147483592, -2147483627, 3, 6],
  [2147483424, -2147483555, 3, 6],
  [2147476648, -2147480646, 3, 6],
  [-2147483648, 2147483647, 3, 6],
  [20, 7, 3, 6],
  [-19, 6, 3, 6],
  3,
  [2, 3, 3, 6],
];

const parse = (stdout) =>
  stdout
    .trim()
    .split("\n")
    .map((line) => JSON.parse(line));

function sliceGoFunc(source, name) {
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
      if (/(?:struct|interface)\s*$/.test(source.slice(start, i))) {
        i = skipBrace(i);
        continue;
      }
      return source.slice(start, skipBrace(i));
    }
    i++;
  }
  return "";
}

function emittedWorker(directory, name) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    if (entry.name === ".gopurs-cache") continue;
    const path = join(directory, entry.name);
    const found = entry.isDirectory()
      ? emittedWorker(path, name)
      : entry.name.endsWith(".go")
        ? sliceGoFunc(readFileSync(path, "utf8"), name)
        : "";
    if (found) return found;
  }
  return "";
}

test("record recurrences preserve immutable fields, overflow and sequenced effects", async (t) => {
  assert.ok(modes.length > 0);
  const workspace = createWorkspace();
  let completed = 0;
  console.log(`Record recurrence fixture workspace: ${workspace}`);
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
        join(root, "tools/fixtures/record-affine-loops.purs"),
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
      assert.deepEqual(
        parse(
          run("javascript", "node", [
            "--input-type=module",
            "-e",
            'import { main } from "./output/Main/index.js"; main();',
          ]),
        ),
        expected,
      );
      for (const profile of ["release", "dev"]) {
        run(profile, process.env.GOPURS_TEST_COMPILER ?? join(root, "bin/gopurs"), [`--${profile}`, "--main", "Main"]);
        if (profile === "release") {
          const worker = emittedWorker(join(directory, "output"), "Call_Main_advance");
          assert.match(
            worker,
            /if .*2147483647/,
            `${profile}: the guarded fast-path recurrence must actually be emitted`,
          );
          assert.match(
            worker,
            /int32\(/,
            `${profile}: remainder record recurrence must specialize into the int32 scalar-replaced loop`,
          );
          assert.match(worker, /advance:\s*for/, `${profile}: original fallback remains`);
        }
        const actual = parse(run(`${profile}-go`, "go", ["run", "./main"], join(directory, "output")));
        assert.deepEqual(actual, expected, `${profile}: values, preserved source records and sequenced effects`);
      }
      completed++;
    });
  }
});

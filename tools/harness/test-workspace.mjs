import { execFileSync } from "node:child_process";
import {
  cpSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  realpathSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { ensureDirectory } from "../lib/fs.mjs";
import { assembleRuntimeSource, runtimeCoreFiles } from "../lib/runtime-source.mjs";
import { tmpdir } from "node:os";
import { basename, dirname, join, resolve } from "node:path";
import { isLibraryCheckout } from "./test-selection.mjs";
import { prepareLibraryGoDependencies } from "../library-go-dependencies.mjs";

function libraryRoot(root) {
  return resolve(process.env.GOPURS_LIBRARY_ROOT || dirname(root));
}

function libraryPath(root, name) {
  return join(libraryRoot(root), "gopurs-" + name);
}

export function corePackages(root) {
  // bin/pkg remains the shared list used by bin/setup and the test runner.
  const names = execFileSync(
    "bash",
    ["-c", 'source "$1"; printf "%s\\n" "${CORE_PACKAGES[@]}"', "pkg", join(root, "bin/pkg")],
    { encoding: "utf8" },
  )
    .trim()
    .split(/\s+/);
  for (const name of names) {
    if (!statSync(libraryPath(root, name), { throwIfNoEntry: false })?.isDirectory()) {
      throw new Error(`Missing library checkout: gopurs-${name}. Run ./bin/setup first.`);
    }
  }
  return names;
}

export function createWorkspace() {
  return mkdtempSync(join(tmpdir(), "gopurs-tests-"));
}

export function prepareFixture(root, workspace, file, index, packages) {
  const content = readFileSync(file, "utf8");
  const declared = [...content.matchAll(/^-- @dependencies: (.*)$/gm)]
    .map((match) => match[1])
    .join(" ")
    .trim();
  const dependencies = declared ? declared.split(/\s+/) : packages;
  if (!dependencies.every((name) => /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(name)))
    throw new Error(`Invalid @dependencies in ${file}`);
  // Explicit fixture dependencies can include native libraries outside the
  // bootstrap's core set. Use their local FFI instead of the registry's JS-only
  // package, while retaining the registry for dependencies without a checkout.
  const overrides = [
    ...new Set([
      ...packages,
      ...dependencies.filter((name) => existsSync(join(libraryPath(root, name), "spago.yaml"))),
    ]),
  ];

  const name = basename(file, ".purs");
  const directory = join(workspace, `${index}-${name}`);
  const source = join(directory, "src");
  ensureDirectory(source);
  ensureDirectory(join(directory, "logs"));
  // A fresh source/output directory replaces timestamp edits and module-name
  // cleanup. No files from tests/runner are read, modified, or removed.
  cpSync(file, join(source, "Main.purs"));
  for (const extension of ["go", "js"]) {
    const companion = file.slice(0, -5) + "." + extension;
    if (existsSync(companion)) cpSync(companion, join(source, "Main." + extension));
  }
  const companionDirectory = file.slice(0, -5);
  if (statSync(companionDirectory, { throwIfNoEntry: false })?.isDirectory())
    cpSync(companionDirectory, source, { recursive: true });

  const config =
    "package:\n  name: runner\n  dependencies:\n" +
    dependencies.map((name) => `    - ${name}\n`).join("") +
    "workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n" +
    overrides.map((name) => `    ${name}:\n      path: ${JSON.stringify(libraryPath(root, name))}\n`).join("");
  writeFileSync(join(directory, "spago.yaml"), config);
  // Explicit preparation belongs to the repository test harness. The compiler
  // itself never installs dependencies on behalf of applications.
  prepareLibraryGoDependencies(
    join(directory, "output"),
    overrides.map((name) => libraryPath(root, name)),
  );
  return { name, directory, snapshotFfi: /^-- @snapshot-ffi\r?$/m.test(content) };
}

// Library runners assume sibling-relative paths and can clean their siblings.
// Give each target its own complete source family; never symlink a library back
// to a live checkout. Relative config symlinks stay relative inside the copy.
export function prepareModule(root, directory, name, { dev = false } = {}) {
  const packages = join(directory, "packages");
  ensureDirectory(packages);
  const generated = new Set([
    ".git",
    ".spago",
    ".cache",
    ".purmeta",
    "node_modules",
    "output",
    ".stack-work",
    ".pulp-cache",
  ]);
  const parent = libraryRoot(root);
  for (const sibling of readdirSync(parent)) {
    const source = join(parent, sibling);
    if (!isLibraryCheckout(source)) continue;
    cpSync(realpathSync(source), join(packages, sibling), {
      recursive: true,
      verbatimSymlinks: true,
      filter: (path) => !generated.has(basename(path)),
    });
  }
  // Library scripts can remove output after prepareModule returns. Prepare Go
  // dependencies at their compiler invocation, after that cleanup, using only
  // the isolated library copies. -c remains handled by the outer runner.
  const compiler = join(packages, "gopurs");
  {
    ensureDirectory(join(compiler, "bin"));
    const runtimeDir = join(root, "runtime");
    const coreRuntimeFiles = existsSync(runtimeDir) ? runtimeCoreFiles(runtimeDir) : [];
    const synthesizeRuntime = coreRuntimeFiles.length > 0;
    const toolsDir = join(root, "tools");
    const harnessWorkspace = join(toolsDir, "harness/test-workspace.mjs");
    const synthesizeTools =
      existsSync(toolsDir) && existsSync(harnessWorkspace) && !existsSync(join(toolsDir, "test-workspace.mjs"));
    for (const entry of readdirSync(root)) {
      if (entry === "bin") continue;
      if (entry === "runtime" && synthesizeRuntime) continue;
      if (entry === "tools" && synthesizeTools) continue;
      symlinkSync(join(root, entry), join(compiler, entry));
    }
    if (synthesizeRuntime) {
      // Pinned sibling library test suites either copy ../gopurs/runtime/runtime.go
      // as a single standalone file or copy all non-test *.go/*.s files from
      // ../gopurs/runtime. Materialize runtime.go from the modular core sources
      // and omit those core source files so compiler/runtime remains a valid Go package.
      const coreRuntimeSet = new Set(coreRuntimeFiles);
      ensureDirectory(join(compiler, "runtime"));
      for (const entry of readdirSync(runtimeDir)) {
        if (entry !== "runtime.go" && !coreRuntimeSet.has(entry)) {
          symlinkSync(join(runtimeDir, entry), join(compiler, "runtime", entry));
        }
      }
      writeFileSync(join(compiler, "runtime/runtime.go"), assembleRuntimeSource(runtimeDir));
    }
    if (synthesizeTools) {
      ensureDirectory(join(compiler, "tools"));
      for (const entry of readdirSync(toolsDir)) {
        if (entry !== "test-workspace.mjs") symlinkSync(join(toolsDir, entry), join(compiler, "tools", entry));
      }
      writeFileSync(join(compiler, "tools/test-workspace.mjs"), `export * from ${JSON.stringify(harnessWorkspace)};\n`);
    }
    for (const entry of readdirSync(join(root, "bin"))) {
      if (entry !== "gopurs") symlinkSync(join(root, "bin", entry), join(compiler, "bin", entry));
    }
    const launcher = join(root, "bin/gopurs").replace(/'/g, "'\\''");
    const prepare = join(root, "tools/library-go-dependencies.mjs").replace(/'/g, "'\\''");
    const dependencyPorts = new Set([join(packages, name)]);
    // Library configs explicitly list their local overrides. Follow those
    // paths in the isolated family, including overrides of overrides, rather
    // than installing dependencies of every unrelated sibling checkout.
    for (const port of dependencyPorts) {
      const config = join(port, "spago.yaml");
      if (!existsSync(config)) continue;
      for (const match of readFileSync(config, "utf8").matchAll(/^\s+path:\s*["']?([^"'\r\n]+?)["']?\s*$/gm)) {
        const dependency = resolve(port, match[1]);
        if (dependency.startsWith(packages + "/") && existsSync(dependency)) dependencyPorts.add(dependency);
      }
    }
    const portArguments = [...dependencyPorts].map((port) => `'${port.replace(/'/g, "'\\''")}'`).join(" ");
    writeFileSync(
      join(compiler, "bin/gopurs"),
      `#!/usr/bin/env bash\nset -e\nnode '${prepare}' output ${portArguments}\n${dev ? "echo '[gopurs] Build mode: DEV (--dev).' >&2\n" : ""}exec '${launcher}' ${dev ? "--dev " : ""}"$@"\n`,
      { mode: 0o755 },
    );
  }
  return join(packages, name);
}

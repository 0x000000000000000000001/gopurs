#!/usr/bin/env node
// Emit gopurs's own PureScript sources to Go using the freshly built native
// compiler so Go-level probes (preparation-native, native-go-code,
// TestPipelineNative) can run with `go test -race` without requiring a separate
// full Go compiler bootstrap.
import { execFileSync } from "node:child_process";
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  rmSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { nativeWorkspaceConfig, prepareNativeGoLibraries } from "./native-workspace.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const args = process.argv.slice(2);
let compiler = join(root, "bin/gopurs-native");
let workspace = "";
let keepWorkspace = true;
let verifyBuild = false;

for (let i = 0; i < args.length; i++) {
  const arg = args[i];
  if (arg === "--help" || arg === "-h") {
    console.log(
      "Usage: node tools/build/emit-go-probe-output.mjs [--compiler <path>] [--workspace <dir>] [--verify-build]",
    );
    process.exit(0);
  } else if (arg === "--compiler" && args[i + 1]) {
    compiler = resolve(args[++i]);
  } else if (arg === "--workspace" && args[i + 1]) {
    workspace = resolve(args[++i]);
  } else if (arg === "--keep-workspace") {
    keepWorkspace = true;
  } else if (arg === "--verify-build") {
    verifyBuild = true;
  } else {
    throw new Error(`Unknown or incomplete option: ${arg}`);
  }
}

if (!existsSync(compiler)) {
  throw new Error(`Native compiler not found: ${compiler}`);
}

const spagoCache = resolve(process.env.GOPURS_SPAGO_CACHE || join(root, ".spago"));
if (!existsSync(spagoCache)) {
  throw new Error(`Missing .spago dependency cache: ${spagoCache}`);
}

if (workspace) {
  rmSync(workspace, { recursive: true, force: true });
  mkdirSync(workspace, { recursive: true });
} else {
  workspace = mkdtempSync(join(tmpdir(), "gopurs-native-probe-"));
}

const output = join(workspace, "output");
mkdirSync(output, { recursive: true });
symlinkSync(join(root, "src"), join(workspace, "src"), "dir");
const workspaceSpago = join(workspace, ".spago");
mkdirSync(workspaceSpago, { recursive: true });
if (existsSync(join(spagoCache, "p"))) {
  symlinkSync(join(spagoCache, "p"), join(workspaceSpago, "p"), "dir");
}
copyFileSync(join(root, "spago.lock"), join(workspace, "spago.lock"));

const libraryRoot = prepareNativeGoLibraries(root, workspace);
writeFileSync(join(workspace, "spago.yaml"), nativeWorkspaceConfig(root, { libraryRoot }));

console.log(`Native bootstrap workspace: ${workspace}`);

execFileSync(process.execPath, [join(root, "tools/build/prepare-native-output.mjs"), output], {
  cwd: root,
  stdio: "inherit",
});

const emitEnv = {
  ...process.env,
  GOWORK: "off",
  GOTOOLCHAIN: "local",
  GOPURS_DAEMON: "0",
  GOPURS_GO_PACKAGES: process.env.GOPURS_GO_PACKAGES ?? "1",
  GOPURS_GO_PACKAGE_OVERLAY: process.env.GOPURS_GO_PACKAGE_OVERLAY ?? "1",
  GOPURS_BUILD_MANIFEST: "1",
};
execFileSync(compiler, ["--spago", "--main", "Main"], {
  cwd: workspace,
  env: emitEnv,
  stdio: "inherit",
});

const dependencyPorts = readdirSync(libraryRoot)
  .sort()
  .filter((name) => name.startsWith("gopurs-"))
  .map((name) => join(libraryRoot, name))
  .filter((directory) => statSync(directory, { throwIfNoEntry: false })?.isDirectory())
  .filter(
    (directory) =>
      statSync(join(directory, "spago.yaml"), { throwIfNoEntry: false })?.isFile() &&
      statSync(join(directory, "go-dependencies.json"), { throwIfNoEntry: false })?.isFile(),
  );
if (dependencyPorts.length) {
  execFileSync(process.execPath, [join(root, "tools/library-go-dependencies.mjs"), output, ...dependencyPorts], {
    cwd: root,
    env: { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local" },
    stdio: "inherit",
  });
}

if (!existsSync(join(output, "purescript"))) {
  throw new Error(`Expected emitted Go packages under ${join(output, "purescript")}`);
}

if (verifyBuild) {
  const probeBinary = join(workspace, "gopurs-self-probe");
  const goEnv = {
    ...process.env,
    GOWORK: "off",
    GOTOOLCHAIN: "local",
  };
  console.log("Verifying full Go build of self-compiled compiler corpus...");
  execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", probeBinary, "./main"], {
    cwd: output,
    env: goEnv,
    stdio: "inherit",
  });
  execFileSync(probeBinary, ["--version"], {
    cwd: workspace,
    env: goEnv,
    stdio: "inherit",
  });
  rmSync(probeBinary, { force: true });
}

if (!keepWorkspace) {
  rmSync(workspace, { recursive: true, force: true });
}

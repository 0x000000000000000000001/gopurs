import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { CommandRunner, Interrupted } from "../lib/process.mjs";
import {
  findTypedCompiler,
  nativeWorkspaceConfig,
  nodeWorkspaceConfig,
  prepareNativeGoLibraries,
  verifyTypedOutput,
} from "./native-workspace.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const args = process.argv.slice(2);
if (args.includes("--help")) {
  console.log(
    "Usage: npm run build:native -- [--keep-workspace] [--self-host] [--fixed-point] [--legacy]\nBuild a native gopurs compiler (embedding mu + PBO). By default, when bin/gopurs-native exists, runs the autonomous self-hosted Go bootstrap (zero purs fork, zero Node/Spago). Pass --fixed-point for a 2-stage Stage 1 == Stage 2 verification, or --legacy (or GOPURS_PURS) for the historical Node+typed-purs bootstrap.\nGOPURS_PBO_DIR selects a local backend optimizer checkout.\nGOPURS_MU_DIR selects a local mu frontend checkout.\nGOPURS_LIBRARY_ROOT selects development library sources.\nGOPURS_BOOTSTRAP_WORKSPACE=/path/to/dir reuses a persistent bootstrap workspace.",
  );
  process.exit(0);
}
const allowedFlags = new Set(["--keep-workspace", "--self-host", "--fixed-point", "--legacy"]);
if (args.some((arg) => !allowedFlags.has(arg))) {
  console.error(`Unknown option: ${args.find((arg) => !allowedFlags.has(arg))}`);
  process.exit(1);
}

// Stage on the destination filesystem so the final rename replaces the binary
// atomically. A failed build or copy must leave the previous compiler usable.
function publishNativeBinary(binary, destination) {
  const staging = mkdtempSync(join(dirname(destination), ".gopurs-native-"));
  try {
    const stagedBinary = join(staging, "gopurs-native");
    copyFileSync(binary, stagedBinary);
    chmodSync(stagedBinary, 0o755);
    renameSync(stagedBinary, destination);
  } finally {
    rmSync(staging, { recursive: true, force: true });
  }
}

async function buildNative({ keepWorkspace, selfHost, fixedPoint, legacy }) {
  const commands = new CommandRunner();
  const existingNative = join(root, "bin/gopurs-native");
  const selfHostedScript = join(root, "tools/build/bootstrap-selfhosted.sh");
  const useAutonomousSelfHost =
    !legacy && !process.env.GOPURS_PURS && existsSync(existingNative) && existsSync(selfHostedScript);

  if (useAutonomousSelfHost) {
    try {
      // Refresh embedded Go runtime source before self-compiling if runtime files changed.
      const rtStatus = await commands.run(process.execPath, [join(root, "tools/build/embed-runtime.mjs")], {
        cwd: root,
        stream: true,
      });
      if (rtStatus.code !== 0) throw new Error(`embed-runtime failed (exit ${rtStatus.code})`);

      const bootArgs = [selfHostedScript, "--install"];
      if (!fixedPoint) bootArgs.push("--once");
      if (keepWorkspace) bootArgs.push("--keep-workspace");
      const bootEnv = { ...process.env };
      if (process.env.GOPURS_BOOTSTRAP_WORKSPACE) {
        bootEnv.GOPURS_SELFHOST_WORK = process.env.GOPURS_BOOTSTRAP_WORKSPACE;
      }
      const status = await commands.run("bash", bootArgs, {
        cwd: root,
        env: bootEnv,
        stream: true,
      });
      commands.checkInterrupted();
      if (status.code !== 0)
        throw new Error(`self-hosted bootstrap failed (${status.signal ?? "exit " + status.code})`);
      return;
    } catch (error) {
      console.error(`Native autonomous bootstrap failed: ${error.message}`);
      const interruption = commands.signal ? new Interrupted(commands.signal) : null;
      process.exitCode = interruption?.exitCode ?? 1;
      return;
    } finally {
      commands.dispose();
    }
  }

  const environment = {
    ...process.env,
    PATH: [join(root, "node_modules/.bin"), dirname(process.execPath), process.env.PATH ?? ""].join(delimiter),
    GOWORK: "off",
  };
  const persistentWorkspace = process.env.GOPURS_BOOTSTRAP_WORKSPACE || "";
  const useNativeHost =
    (selfHost || process.env.GOPURS_BOOTSTRAP_HOST === "native") && existsSync(join(root, "bin/gopurs-native"));
  let workspace;
  let stage = "prepare";

  async function runStage(label, command, commandArgs, { cwd, env = environment }) {
    commands.checkInterrupted();
    stage = label;
    const log = join(workspace, `${label}.log`);
    const started = Date.now();
    console.log(`[${label}] ${command} ${commandArgs.join(" ")}\n  log: ${log}`);
    // Keep stage logs, and expose their progress while a CI build is running.
    const status = await commands.run(command, commandArgs, { cwd, env, log, stream: process.env.CI === "true" });
    if (commands.signal || status.code !== 0) process.stderr.write(readFileSync(log, "utf8"));
    commands.checkInterrupted();
    if (status.code !== 0) throw new Error(`${label} failed (${status.signal ?? "exit " + status.code})`);
    console.log(`[${label}] finished in ${((Date.now() - started) / 1000).toFixed(1)} s`);
  }

  try {
    for (const tool of ["purs", "spago"]) {
      if (!existsSync(join(root, "node_modules/.bin", tool))) {
        throw new Error(`Missing local ${tool}; install the compiler's npm dependencies first`);
      }
    }
    const compiler = findTypedCompiler(root, process.env.GOPURS_PURS);
    // Record the workspace before populating it, so setup failures retain its path.
    if (persistentWorkspace) {
      workspace = persistentWorkspace;
      mkdirSync(workspace, { recursive: true });
      rmSync(join(workspace, ".spago", "bootstrap-libraries"), { recursive: true, force: true });
      rmSync(join(workspace, "typed-bin"), { recursive: true, force: true });
      rmSync(join(workspace, "src"), { recursive: true, force: true });
    } else {
      workspace = mkdtempSync(join(tmpdir(), "gopurs-native-build-"));
    }
    const libraryRoot = prepareNativeGoLibraries(root, workspace);
    const config = nativeWorkspaceConfig(root, { libraryRoot });
    writeFileSync(join(workspace, "spago.yaml"), config);
    symlinkSync(join(root, "src"), join(workspace, "src"), "dir");
    const typedBin = join(workspace, "typed-bin");
    mkdirSync(typedBin);
    symlinkSync(compiler, join(typedBin, "purs"));
    const typedEnvironment = { ...environment, PATH: typedBin + delimiter + environment.PATH };
    const output = join(workspace, "output");
    console.log(`Native bootstrap workspace: ${workspace}`);
    console.log(`TAST compiler: ${compiler}`);

    if (useNativeHost) {
      await runStage("node-runtime", "npm", ["run", "build:runtime"], { cwd: root });
    } else if (process.env.GOPURS_PBO_DIR) {
      // Spago excludes .spago from workspace discovery, so this JS package
      // cannot become a duplicate package in the parent TAST build.
      const nodeWorkspace = join(workspace, ".spago", "node-bootstrap");
      mkdirSync(nodeWorkspace, { recursive: true });
      writeFileSync(join(nodeWorkspace, "spago.yaml"), nodeWorkspaceConfig(root));
      symlinkSync(join(root, "src"), join(nodeWorkspace, "src"), "dir");
      symlinkSync(join(root, "node_modules"), join(nodeWorkspace, "node_modules"), "dir");
      await runStage("node-runtime", "npm", ["run", "build:runtime"], { cwd: root });
      await runStage("node-backend", "spago", ["build"], { cwd: nodeWorkspace });
      // Keep the normal bundle location: its FFI locates tools relative to it.
      await runStage(
        "node-bundle",
        "spago",
        [
          "bundle",
          "--module",
          "Main",
          "--platform",
          "node",
          "--outfile",
          join(root, "bin/gopurs.js"),
          "--bundle-type",
          "app",
        ],
        { cwd: nodeWorkspace },
      );
    } else {
      await runStage("node-backend", "npm", ["run", "build"], { cwd: root });
    }
    await runStage("typed-corefn", "spago", ["build"], { cwd: workspace, env: typedEnvironment });
    stage = "verify-tast";
    const { modules, types } = verifyTypedOutput(output, compiler);
    const verification = `Verified TAST from ${compiler}: ${modules} modules, ${types} types\n`;
    writeFileSync(join(workspace, "verify-tast.log"), verification);
    console.log(verification.trimEnd());

    await runStage("native-parser", process.execPath, [join(root, "tools/build/prepare-native-output.mjs"), output], {
      cwd: root,
    });
    const generateEnv = {
      ...environment,
      GOPURS_GO_PACKAGES: environment.GOPURS_GO_PACKAGES ?? "1",
      GOPURS_GO_PACKAGE_OVERLAY: environment.GOPURS_GO_PACKAGE_OVERLAY ?? "1",
      GOPURS_EMIT_PPROF: environment.GOPURS_EMIT_PPROF ?? "1",
    };
    if (useNativeHost) {
      await runStage("generate-go", join(root, "bin/gopurs"), ["--main", "Main"], { cwd: workspace, env: generateEnv });
    } else {
      const nodeHeapFlag = /--max-old-space-size(?:=|\s)/.test(generateEnv.NODE_OPTIONS ?? "")
        ? []
        : ["--max-old-space-size=4096"];
      await runStage(
        "generate-go",
        process.execPath,
        [...nodeHeapFlag, "--stack-size=65536", join(root, "bin/gopurs.js"), "--main", "Main"],
        { cwd: workspace, env: generateEnv },
      );
    }
    // Use the same effective library root as the TAST workspace: pinned
    // snapshots by default, development ports only when explicitly selected.
    // Run after generation so its go.mod cannot overwrite the prepared pins.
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
      await runStage(
        "go-dependencies",
        process.execPath,
        [join(root, "tools/library-go-dependencies.mjs"), output, ...dependencyPorts],
        { cwd: root },
      );
    }
    const binary = join(workspace, "gopurs-native");
    await runStage("go-build", "go", ["build", "-trimpath", "-ldflags=-s -w", "-o", binary, "./main"], { cwd: output });

    commands.checkInterrupted();
    stage = "publish binary";
    const destination = join(root, "bin/gopurs-native");
    publishNativeBinary(binary, destination);
    console.log(`Built ${destination}`);
    if (keepWorkspace || persistentWorkspace) console.log(`Workspace retained: ${workspace}`);
    else rmSync(workspace, { recursive: true, force: true });
  } catch (error) {
    console.error(`Native bootstrap failed during ${stage}: ${error.message}`);
    if (workspace) console.error(`Workspace and logs retained: ${workspace}`);
    const interruption = commands.signal ? new Interrupted(commands.signal) : null;
    process.exitCode = interruption?.exitCode ?? 1;
  } finally {
    commands.dispose();
  }
}

await buildNative({
  keepWorkspace: args.includes("--keep-workspace"),
  selfHost: args.includes("--self-host"),
  fixedPoint: args.includes("--fixed-point"),
  legacy: args.includes("--legacy"),
});

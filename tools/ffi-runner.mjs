/* gopurs-ffi-worker-v1 */
import { readFileSync } from "node:fs";
import { isMainThread, workerData } from "node:worker_threads";
import "./wasm_exec.js";

function dispatch(content, prefix, sourcePrefix) {
  const response =
    prefix === "--optimize-generated-source"
      ? globalThis.optimizeGeneratedSource(sourcePrefix, content)
      : prefix === "--share-record-shapes"
        ? globalThis.shareRecordShapes(sourcePrefix, content)
        : prefix === "--package-source"
          ? globalThis.packageGoSource(content)
          : prefix === "--bind-source"
            ? globalThis.bindGoSource(content)
            : prefix === undefined
              ? globalThis.parseFFI(content)
              : globalThis.parseFFI(content, prefix);
  if (!response || typeof response.json !== "string" || typeof response.error !== "string") {
    throw new Error("Invalid Go FFI parser response; rebuild with npm run build:ffi");
  }
  if (response.error) {
    throw new Error(`Go FFI parse failed: ${response.error}`);
  }
  return response.json + (["--share-record-shapes", "--optimize-generated-source"].includes(prefix) ? "" : "\n");
}

async function initWasm(onFailure) {
  const go = new globalThis.Go();
  const wasmBuffer = readFileSync(new URL("./ffi_gen.wasm", import.meta.url));
  const result = await WebAssembly.instantiate(wasmBuffer, go.importObject);
  // The Go main registers parseFFI, then waits for calls indefinitely.
  // Observe startup failures without waiting for the runtime to finish.
  go.run(result.instance).catch(onFailure);
}

async function runCli() {
  await initWasm(fail);
  const content = readFileSync(0, "utf8");
  const output = dispatch(content, process.argv[2], process.argv[3]);
  process.stdout.write(output, () => process.exit(0));
}

async function runWorker() {
  const { port, ctrl } = workerData;
  const signal = (code) => {
    Atomics.store(ctrl, 0, code);
    Atomics.notify(ctrl, 0, 1);
  };
  try {
    await initWasm((error) => {
      port.postMessage({ error: error?.message || String(error) });
      signal(2);
    });
    port.on("message", ({ content, prefix, sourcePrefix }) => {
      try {
        port.postMessage({ ok: dispatch(content, prefix, sourcePrefix) });
      } catch (error) {
        port.postMessage({ error: error?.message || String(error) });
      }
      signal(1);
    });
    signal(1);
  } catch (error) {
    port.postMessage({ error: error?.message || String(error) });
    signal(2);
  }
}

function fail(error) {
  // Go may still be waiting; an exitCode alone would leave it alive.
  process.stderr.write(`FFI runner: ${error.message}\n`, () => process.exit(1));
}

if (!isMainThread && workerData?.port && workerData?.ctrl) {
  runWorker();
} else {
  runCli().catch(fail);
}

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

const WASM_RECYCLE_BYTES = 256 * 1024 * 1024;
const WASM_RECYCLE_CALLS = 64;

let wasmModule = null;
let activeGo = null;
let activeMem = null;
let activeCalls = 0;

function releaseActiveWasm() {
  if (!activeGo) return;
  activeGo.exited = true;
  if (activeGo._scheduledTimeouts) {
    for (const timeout of activeGo._scheduledTimeouts.values()) clearTimeout(timeout);
    activeGo._scheduledTimeouts.clear();
  }
  activeGo._inst = null;
  activeGo.mem = null;
  activeGo._values = null;
  activeGo._ids = null;
  activeGo = null;
  activeMem = null;
  activeCalls = 0;
}

async function ensureWasm(onFailure, forceReset = false) {
  if (!wasmModule) {
    const wasmBuffer = readFileSync(new URL("./ffi_gen.wasm", import.meta.url));
    wasmModule = await WebAssembly.compile(wasmBuffer);
  }
  const overBudget = activeMem && activeMem.buffer.byteLength >= WASM_RECYCLE_BYTES;
  if (!forceReset && activeGo && !activeGo.exited && activeCalls < WASM_RECYCLE_CALLS && !overBudget) {
    return;
  }
  releaseActiveWasm();
  const go = new globalThis.Go();
  const instance = await WebAssembly.instantiate(wasmModule, go.importObject);
  activeGo = go;
  activeMem = instance.exports.mem;
  activeCalls = 0;
  // The Go main registers parseFFI, then waits for calls indefinitely.
  // Observe startup failures without waiting for the runtime to finish.
  go.run(instance).catch(onFailure);
}

async function runCli() {
  await ensureWasm(fail);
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
  const onFatal = (error) => {
    releaseActiveWasm();
    port.postMessage({ error: error?.message || String(error) });
    signal(2);
  };
  try {
    await ensureWasm(onFatal);
    port.on("message", async ({ content, prefix, sourcePrefix }) => {
      try {
        const isWholeProgram = prefix === "--package-source" || prefix === "--bind-source";
        await ensureWasm(onFatal, isWholeProgram && activeCalls > 0);
        const ok = dispatch(content, prefix, sourcePrefix);
        activeCalls += 1;
        if (isWholeProgram || (activeMem && activeMem.buffer.byteLength >= WASM_RECYCLE_BYTES)) {
          releaseActiveWasm();
        }
        port.postMessage({ ok });
      } catch (error) {
        releaseActiveWasm();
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

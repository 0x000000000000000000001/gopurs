import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// Builds libgopurs_go_helpers.a (Go c-archive) wrapping the exact existing
// tools/ffi-gen, tools/build-cache, and tools/c1c Go helper packages so the
// Rust-hosted gopurs binary links them in-process with zero drift.
const outDir = resolve(process.argv[2] || "");
if (!outDir || process.argv.length !== 3) {
  throw new Error("Usage: node tools/build/prepare-go-carchive.mjs <work-dir>");
}

const buildCache = [
  "contract.go",
  "contract_wire.go",
  "store.go",
  "store_digests.go",
  "store_observe.go",
  "store_snapshot.go",
  "profiles.go",
  "session.go",
  "session_ffi.go",
  "session_runtime.go",
  "session_mem.go",
  "inputpack.go",
  "compiler.go",
  "modules.go",
  "modules_prior.go",
  "capsules.go",
  "packages.go",
  "packages_plan.go",
  "packages_plan_layout.go",
  "overlay.go",
  "overlay_decls.go",
  "overlay_prepare.go",
  "overlay_sections.go",
  "packs.go",
  "statcache_darwin.go",
  "statcache_linux.go",
  "statcache_other.go",
];

const c1c = [
  "manifest.go",
  "overlay.go",
  "qualify.go",
  "rewrite.go",
  "partition.go",
  "literals.go",
  "missing_ffi.go",
  "runtime_prune.go",
  "runtime_prune_graph.go",
];

const ffiGen = [
  "parser.go",
  "types.go",
  "native_api.go",
  "record_shapes.go",
  "native_local_functions.go",
  "native_callback_workers.go",
  "bindings.go",
  "packages.go",
  "packages_plan.go",
  "packages_render.go",
  "packages_fast.go",
  "packages_fast_helpers.go",
  "packages_fast_scope.go",
  "packages_fast_scope_stmt.go",
  "workspace.go",
];

const modRoot = join(outDir, "go_helpers_mod");
const modName = "gopurs_go_helpers";

const groups = [
  {
    directory: "ffi-gen",
    packageName: "gopurs_ffi_parser",
    destination: "gopurs_ffi_parser",
    sourcePackage: "main",
    files: ffiGen,
  },
  {
    directory: "build-cache",
    packageName: "gopurs_build_cache",
    destination: "gopurs_build_cache",
    sourcePackage: "main",
    files: buildCache,
    replace: [['"gopurs/c1c"', `"${modName}/gopurs_c1c"`]],
  },
  { directory: "c1c", packageName: "c1c", destination: "gopurs_c1c", sourcePackage: "c1c", files: c1c },
];

mkdirSync(modRoot, { recursive: true });
writeFileSync(join(modRoot, "go.mod"), `module ${modName}\n\ngo 1.24.0\n`);

for (const group of groups) {
  const srcDir = fileURLToPath(new URL(`../${group.directory}/`, import.meta.url));
  const dstDir = join(modRoot, group.destination);
  mkdirSync(dstDir, { recursive: true });
  for (const name of group.files) {
    const src = readFileSync(join(srcDir, name), "utf8");
    const decl = new RegExp(`^package ${group.sourcePackage}\\n`, "m");
    if (!decl.test(src)) throw new Error(`Unexpected package in ${group.directory}/${name}`);
    let rewritten = src.replace(decl, `package ${group.packageName}\n`);
    for (const [from, to] of group.replace ?? []) rewritten = rewritten.split(from).join(to);
    writeFileSync(join(dstDir, name), rewritten);
  }
}

const mainGo = `package main

/*
#include <stdlib.h>
#include <stdint.h>
#include <stddef.h>

typedef void (*gopurs_on_miss_cb)(void* ctx, const uint8_t* data, size_t len);
static inline void gopurs_call_on_miss(gopurs_on_miss_cb cb, void* ctx, const uint8_t* data, size_t len) {
    if (cb != NULL) {
        cb(ctx, data, len);
    }
}
*/
import "C"
import (
	"encoding/json"
	"os"
	"unsafe"

	bc "${modName}/gopurs_build_cache"
	fp "${modName}/gopurs_ffi_parser"
)

func goStr(ptr *C.uint8_t, n C.size_t) string {
	if ptr == nil || n == 0 {
		return ""
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(ptr)), C.int(n))
}

func setOut(s string, outPtr **C.uint8_t, outLen *C.size_t) {
	if len(s) == 0 {
		*outPtr = nil
		*outLen = 0
		return
	}
	p := C.CBytes([]byte(s))
	*outPtr = (*C.uint8_t)(p)
	*outLen = C.size_t(len(s))
}

//export gopurs_go_free
func gopurs_go_free(ptr unsafe.Pointer) {
	if ptr != nil {
		C.free(ptr)
	}
}

//export gopurs_go_setenv
func gopurs_go_setenv(k *C.uint8_t, kLen C.size_t, v *C.uint8_t, vLen C.size_t) {
	_ = os.Setenv(goStr(k, kLen), goStr(v, vLen))
}

//export gopurs_go_unsetenv
func gopurs_go_unsetenv(k *C.uint8_t, kLen C.size_t) {
	_ = os.Unsetenv(goStr(k, kLen))
}

//export gopurs_go_set_args
func gopurs_go_set_args(argsJson *C.uint8_t, argsLen C.size_t) {
	var args []string
	if err := json.Unmarshal([]byte(goStr(argsJson, argsLen)), &args); err == nil && len(args) > 0 {
		os.Args = args
	}
}

//export gopurs_ffi_extract
func gopurs_ffi_extract(content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.Extract(goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_prepare
func gopurs_ffi_prepare(prefix *C.uint8_t, pLen C.size_t, content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.Prepare(goStr(prefix, pLen), goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_bind
func gopurs_ffi_bind(content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.Bind(goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_packages
func gopurs_ffi_packages(content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.Packages(goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_package_files
func gopurs_ffi_package_files(content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.PackageFiles(goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_share_record_shapes
func gopurs_ffi_share_record_shapes(prefix *C.uint8_t, pLen C.size_t, content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.ShareRecordShapes(goStr(prefix, pLen), goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_ffi_optimize_generated_source
func gopurs_ffi_optimize_generated_source(prefix *C.uint8_t, pLen C.size_t, content *C.uint8_t, cLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) C.int32_t {
	res, err := fp.OptimizeGeneratedSource(goStr(prefix, pLen), goStr(content, cLen))
	if err != nil {
		setOut(err.Error(), outPtr, outLen)
		return 1
	}
	setOut(res, outPtr, outLen)
	return 0
}

//export gopurs_bc_freeze_native_compiler
func gopurs_bc_freeze_native_compiler(errPtr **C.uint8_t, errLen *C.size_t) C.int32_t {
	if err := bc.FreezeNativeCompiler(); err != nil {
		setOut(err.Error(), errPtr, errLen)
		return 1
	}
	*errPtr = nil
	*errLen = 0
	return 0
}

//export gopurs_bc_release_compiler_snapshot
func gopurs_bc_release_compiler_snapshot() {
	bc.ReleaseCompilerSnapshot()
}

//export gopurs_bc_exchange
func gopurs_bc_exchange(req *C.uint8_t, reqLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) {
	setOut(bc.Exchange(goStr(req, reqLen)), outPtr, outLen)
}

//export gopurs_bc_session_exchange
func gopurs_bc_session_exchange(req *C.uint8_t, reqLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) {
	setOut(bc.SessionExchange(goStr(req, reqLen)), outPtr, outLen)
}

//export gopurs_bc_session_exchange_on_miss
func gopurs_bc_session_exchange_on_miss(
	req *C.uint8_t,
	reqLen C.size_t,
	cb C.gopurs_on_miss_cb,
	ctx unsafe.Pointer,
	outPtr **C.uint8_t,
	outLen *C.size_t,
) {
	onMiss := func(msg string) {
		if cb == nil {
			return
		}
		if len(msg) == 0 {
			C.gopurs_call_on_miss(cb, ctx, nil, 0)
			return
		}
		p := C.CBytes([]byte(msg))
		C.gopurs_call_on_miss(cb, ctx, (*C.uint8_t)(p), C.size_t(len(msg)))
		C.free(p)
	}
	setOut(bc.SessionExchangeOnMiss(goStr(req, reqLen), onMiss), outPtr, outLen)
}

//export gopurs_bc_write_staged_file
func gopurs_bc_write_staged_file(
	stage *C.uint8_t,
	stageLen C.size_t,
	rel *C.uint8_t,
	relLen C.size_t,
	content *C.uint8_t,
	contentLen C.size_t,
) C.int32_t {
	if bc.WriteStagedFile(goStr(stage, stageLen), goStr(rel, relLen), goStr(content, contentLen)) {
		return 1
	}
	return 0
}

//export gopurs_bc_has_direct_frozen_inputs
func gopurs_bc_has_direct_frozen_inputs(stage *C.uint8_t, stageLen C.size_t) C.int32_t {
	if bc.HasDirectFrozenInputs(goStr(stage, stageLen)) {
		return 1
	}
	return 0
}

//export gopurs_bc_read_frozen_input
func gopurs_bc_read_frozen_input(
	stage *C.uint8_t,
	stageLen C.size_t,
	name *C.uint8_t,
	nameLen C.size_t,
	outPtr **C.uint8_t,
	outLen *C.size_t,
) {
	setOut(bc.ReadFrozenInput(goStr(stage, stageLen), goStr(name, nameLen)), outPtr, outLen)
}

//export gopurs_bc_has_shared_input
func gopurs_bc_has_shared_input(
	output *C.uint8_t,
	outputLen C.size_t,
	sha *C.uint8_t,
	shaLen C.size_t,
) C.int32_t {
	if bc.HasSharedInput(goStr(output, outputLen), goStr(sha, shaLen)) {
		return 1
	}
	return 0
}

//export gopurs_bc_read_shared_input
func gopurs_bc_read_shared_input(
	output *C.uint8_t,
	outputLen C.size_t,
	sha *C.uint8_t,
	shaLen C.size_t,
	outPtr **C.uint8_t,
	outLen *C.size_t,
) {
	setOut(bc.ReadSharedInput(goStr(output, outputLen), goStr(sha, shaLen)), outPtr, outLen)
}

//export gopurs_bc_read_snapshot_stamp
func gopurs_bc_read_snapshot_stamp(path *C.uint8_t, pathLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) {
	setOut(bc.ReadSnapshotStamp(goStr(path, pathLen)), outPtr, outLen)
}

//export gopurs_bc_read_proof_envelope_hash
func gopurs_bc_read_proof_envelope_hash(path *C.uint8_t, pathLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) {
	setOut(bc.ReadProofEnvelopeHash(goStr(path, pathLen)), outPtr, outLen)
}

type prunePayload struct {
	Root     string   \`json:"root"\`
	FfiDir   string   \`json:"ffi_dir"\`
	Names    []string \`json:"names"\`
	Paths    []string \`json:"paths"\`
	DepsCsvs []string \`json:"deps_csvs"\`
}

//export gopurs_bc_prune_reachable_modules
func gopurs_bc_prune_reachable_modules(payload *C.uint8_t, payloadLen C.size_t, outPtr **C.uint8_t, outLen *C.size_t) {
	var p prunePayload
	if err := json.Unmarshal([]byte(goStr(payload, payloadLen)), &p); err != nil {
		setOut("", outPtr, outLen)
		return
	}
	setOut(bc.PruneReachableModules(p.Root, p.FfiDir, p.Names, p.Paths, p.DepsCsvs), outPtr, outLen)
}

func main() {}
`;

writeFileSync(join(modRoot, "main.go"), mainGo);

const archivePath = join(outDir, "libgopurs_go_helpers.a");
execFileSync("go", ["build", "-trimpath", "-buildmode=c-archive", "-o", archivePath, "."], {
  cwd: modRoot,
  env: { ...process.env, CGO_ENABLED: "1", GOWORK: "off", GOTOOLCHAIN: "local" },
  stdio: "inherit",
});
console.log(`Built ${archivePath}`);

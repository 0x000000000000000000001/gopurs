# Architecture overview

gopurs is a self-hosted, autonomous PureScript-to-Go compiler. It embeds the
[mu](https://github.com/0x000000000000000000001/mu) typed PureScript frontend,
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer) (PBO),
and Go codegen in a single native binary.
It preserves full type information from frontend to codegen to emit unboxed Go
representations, optimize calls and loops, and generate adapters for ordinary
Go foreign functions.

Read this for the overall flow. When changing the compiler, use the
[architecture reference](internals/architecture.md) and [module map](internals/module-map.md).

## Terminology

The phase names describe what happens to the program: **frontend (`mu`)**
parses, typechecks, and lowers `.purs` sources to in-memory typed IR
(`tcorefn`); **prepare** derives ADT, class, record, and specialization
metadata; **specialize** monomorphizes generic code for concrete call sites;
**rewrite** applies Go-specific IR passes; **emit** generates Go ASTs and
prints source files; **publish** commits the content-verified cache and
generated Go packages.

Two other distinctions matter when reading the implementation. A **worker** is
a generated Go function, while a **job** is a unit of parallel compiler work.
A **host** runs the compiler (native Go or JS); the
**runtime** (`gopurs_runtime`) supports the generated Go application.

The [module map](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/internals/module-map.md)
lists every module's current name, source path, and direct dependencies.

## Repository layout

```text
src/
├── Main.purs                  # CLI entry point (shared by native Go and JS hosts)
└── Gopurs/
    ├── Driver.purs, Driver/   # Pipeline orchestration, config, build, output, prepare, tree-shake
    ├── Frontend/              # Embedded mu frontend, Spago discovery, in-memory TAST bridge, --watch
    ├── Cache/                 # BuildCache bridge, GW2 wire codec, TypeMemo, header preload
    ├── Metadata/              # ADT, class, constructor, global-type, rebox and record layouts
    ├── Codegen/               # Core codegen, expression/binding/worker emitters, monomorphization
    ├── Ast/                   # Go AST, Go types/symbols/imports/conversions, printer
    ├── Intrinsics/            # Native array, foldable, list, map, numeric, object, record, string ops
    ├── Opt/                   # Optimization passes: Loops/, Fusion/, Linear/, Calls/, Effects/, Records/
    ├── DecoderSchemas/        # Streaming JSON decoder specialization
    ├── FfiBridge/             # Ordinary Go FFI parser bridge, validation, effect/value adapters
    ├── Host/                  # Diagnostics, metrics, snapshot isolation, file watcher, resident host
    └── Runtime/               # Embedded runtime and SIMD assembly sources (generated from runtime/)

runtime/                       # Modular Go runtime package (21 domain files + SIMD kernels + tests)
tools/
├── build/                     # Native bootstrap, runtime embedding, FFI WASM build, library setup
├── build-cache/               # Go persistent cache, overlay, package partitioner, session server
├── c1c/                       # Go package rewrite and AST runtime pruning
├── checks/                    # Docs, package surface, output identity, checksum, chart checks
├── ci/                        # CI policy, gates, benchmark guard, release receipts/inputs
├── ffi-gen/                   # Go AST parser for ordinary Go FFI (compiled to native & WASM)
├── harness/                   # Fixture runner, snapshots, Go source inspection helpers
├── lib/                       # Shared Node ESM helpers (process, fs, go, runtime assembly)
├── release/                   # Release flow, quality campaigns, smoke tests, provenance, SBOM
└── tests/                     # 234 unit/contract/e2e tests in 7 folders:
                               # cli/, cache/, ffi/, runtime/, codegen/, opt/, harness/
```

## Hosts and driver

The compiler is written in PureScript (including its embedded `mu` frontend and
PBO optimizer) and can run on two hosts:

- **Standalone native Go binary (`gopurs` / `bin/gopurs-native`):** self-hosted
  Go executable, the primary autonomous distribution (zero Node.js, zero
  `purs` fork, zero wrapper script).
- **`bin/gopurs.js`:** optional JavaScript/Node bundle shipped on npm and Nix.

Both hosts execute the same driver, frontend, optimizer, and Go backend,
producing identical Go applications.

## Input: in-memory `tcorefn` (and optional `--from-corefn`)

By default, gopurs compiles `.purs` sources directly using its embedded `mu`
frontend (`SpagoSources` + `Frontend.Compile` + `Frontend.MuBridge`). The
type-preserving IR (`tcorefn`) passes directly in memory from `mu` to PBO with
zero `corefn.json` disk serialization on the hot path:

```text
.purs + .go FFI ──▶ [ gopurs: mu ──▶ in-memory tcorefn ──▶ PBO ──▶ Go codegen ] ──▶ output/*.go ──▶ go build ──▶ native binary
```

`tcorefn` retains full type information: `typeTable`, `dataDecls` (exact ADT
memory layouts), `classDecls` (type-class dictionary shapes), node `ann.type`
annotations, ordered row types, `ConstrainedType`, and call-site `TypeApp`
instantiations.

For interoperability with external tools:

- Pass `--emit-tcorefn` to write `output/<Module>/corefn.json` alongside the
  in-memory pipeline.
- Pass `--from-corefn` to consume pre-generated `output/<Module>/corefn.json`
  from an external TAST producer (standalone `mu`, the typed `purs` fork, or a
  compatible [`iris`](https://github.com/purefunctor/purescript-iris) frontend). Ordinary CoreFn from stock `purs` lacks TAST
  metadata arrays and is rejected before Go generation.

## Pipeline

1. **Discover & typecheck (`mu`).** Discovers workspace and transitive
   dependency `.purs` files from `spago.lock`/`spago.yaml` (or `--sources`),
   pre-prunes unreachable modules when `--main` is given, runs incremental
   parse/typecheck in memory via `output/.mu-cache`, and converts compiled
   modules directly into PBO's typed CoreFn representation (`MuBridge`).
   In parallel, resolves pinned Go modules declared in reachable library
   `go-dependencies.json` manifests and optionally prewarms `GOCACHE` when
   `-o` / `--build` is requested.
2. **Prepare.** Inventories input digests, tree-shakes unreachable declarations
   for `--main`, and collects constructors, class members, global types, FFI
   candidates, and shared record/container layouts.
3. **Specialize.** Specializes supported higher-rank and type-class call sites
   (skipped in `--dev`) and propagates transitive specialization requirements.
4. **Optimize and rewrite.** Runs PBO to convergence, then applies Go-specific
   rewrite passes (calls, tail recursion, arrays, folds, lists, maps, strings,
   records, streaming JSON decoders, affine/Int32 loops, ST regions, immediate
   FFI effects).
5. **Emit.** Selects unboxed native Go representations wherever types allow
   (falling back to tagged `Value` otherwise), adapts ordinary Go FFI
   implementations, and formats Go source files.
6. **Partition, publish, and build.** Validates reachable FFI bindings (when
   `--main` is given), partitions modules into balanced Go packages with exact
   `go/ast` runtime pruning, commits the content-verified cache and `output/`,
   and invokes `go build` when `-o` / `--build` is specified.

The exact pass order and metadata provenance are documented in
[architecture.md](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/internals/architecture.md).

## Generated output

| Path | Contents |
| --- | --- |
| `output/go.mod` | Module definition for the generated application (and resolved library Go deps). |
| `output/gopurs_runtime/runtime.go` | Embedded Go runtime, pruned to only symbols used by the program. |
| `output/purescript/...` | Generated application packages, modules, and FFI bridges. |
| `output/<Module>/main/main.go` | Per-target entry point. |
| `output/main/main.go` | Shared entry point for the selected target. |

Pass `-o <binary>` (or `--build`) to have `gopurs` build the final Go
executable directly (including overlapping dependency prewarm and `0 ms`
cached-binary skips when nothing changed), or omit it and invoke `go build`
from `output/` yourself:

```bash
gopurs --main Main -o hello        # One-command build
# or:
gopurs --main Main && (cd output && go build -o ../hello ./main)
```

## Runtime and FFI

Generated Go uses `gopurs_runtime` for boxed `Value`s, closures, records,
arrays, and the Aff event loop. Known types use native Go primitives and
structs directly.

The FFI bridge adapts ordinary Go declarations to PureScript imports. Native
hosts invoke the Go AST parser directly in process; the optional JS host runs
the same parser compiled to WebAssembly (`tools/ffi_gen.wasm`). See
[Writing Go FFI](ffi-idiomatic.md) for supported signatures, effects, and
resource ownership.

With `--main`, gopurs rejects reachable missing Go implementations before
publishing output. Foreign functions require a Go implementation; there is no
JavaScript fallback.

## Caches

Two persistent disk caches power fast incremental builds (with no background
daemon):

- `output/.mu-cache`: `mu` frontend externs, fast Spago scope, and compact
  source packs.
- `output/.gopurs-cache` (and `output/.gopurs-cache/profiles/dev` for `--dev`):
  content-verified preparation proofs, `GW2` binary module caches, package
  overlays, and the `go build` output stamp.

Caches are internal optimizations, not stable file formats. Pass `--force` to
recompute everything from scratch.

## Boundaries

- `mu` and `purescript-backend-optimizer` are compiled directly into `gopurs`
  (zero runtime dependency on external `purs`, `iris`, or Node.js).
- The `gopurs-*` Go library ports are separate packages referenced via
  `spago.yaml`.
- The Go toolchain (`go`) compiles and links the generated Go output into the
  final native binary.
- Performance results depend on the corpus, cache state, host, and toolchain;
  see the [benchmark protocol](benchmark-protocol.md).

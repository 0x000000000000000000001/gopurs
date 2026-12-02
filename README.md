# 🐹 gopurs

<img height="160" alt="gopurs" src="https://github.com/user-attachments/assets/b013e7c3-fac6-4ee8-9d4c-f39ac8c2c921" />

**Compile PureScript applications to fast, native Go executables.** gopurs uses a
type-preserving PureScript IR (`tcorefn`) and whole-program optimization to emit
unboxed, statically typed Go code that approaches hand-written C at runtime while
compiling **4–11× faster** than the Node.js compiler host. Your PureScript code
can call any Go library through the foreign function interface (FFI).

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@0.1.1`.
<!-- gopurs:source-version:end -->

The supported targets are Linux amd64, Linux arm64 and macOS arm64.
Consult the [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md) for qualification evidence.

## Performance at a glance

All numbers below come from the reproducible [altbak.pub benchmark suite](https://github.com/0x000000000000000000001/altbak.pub)
measured on an Apple M4 Pro (macOS arm64, Go 1.27, Node 24 / V8).

### Runtime performance (generated Go binaries)

- **C-level throughput on 106 PureScript benchmarks:** **`22.34 ms`** total vs **`23.33 ms`** for hand-written C (`clang -O3`, **`0.96x /C`**, geometric mean **`1.20x /C`**; on the 100 stable benchmarks, **`21.52 ms`** = **`0.92x /C`**, **`G/C = 1.04x`**).
- **11× faster than V8 JavaScript:** **`22.34 ms`** vs **`250.63 ms`** for official `purs` → JS/V8 (**`0.089x /JS`** total, **`Q₂/JS = 0.042x`** — ~24× faster at the median), **7.4× faster** than `purs-backend-es` + V8 (`166.18 ms`), and **2.8× faster** than hand-written imperative JS FFI (`62.86 ms`).
- **True multicore parallelism & native rewrites:** **21.8× faster** than Node/V8 on the multicore `Parallelism` workload (`655.9 ms` vs `14.28 s`), **5.5× faster** running the self-hosted `gopurs` compiler (`8.28 s` vs `45.75 s`), and **3× faster** than PHP (`0.13 ms` vs `0.40 ms`) as a FrankenPHP Go extension (`symfony/expression-language`).

| Suite ([altbak.pub](https://github.com/0x000000000000000000001/altbak.pub)) | PureScript → **gopurs** (Release) | Reference baseline | Speedup |
| --- | ---: | ---: | ---: |
| [100 stable micro-benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go) | **21.52 ms** | 23.33 ms (C `-O3`) | **1.08× faster** (`0.92x /C`, `G = 1.04x`) |
| [All 106 micro-benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go) | **22.34 ms** | 250.63 ms (`purs` → V8 JS) | **11.2× faster** (`Q₂ = 0.042x`, `G = 0.016x`) |
| [All 106 micro-benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go) | **22.34 ms** (106/106) | 30.47 ms (`googoo`, 103/106) / 5,027 ms (`psgo`) | **1.36×** vs `googoo` · **225×** vs `psgo` |
| [Multicore `Parallelism`](https://github.com/0x000000000000000000001/altbak.pub#extended-results) | **655.9 ms** | 14,275 ms (Node/V8) | **21.8× faster** (`0.046x /JS`) |
| [Self-hosted compiler (`gopurs-aff`)](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results) | **8.28 s** | 45.75 s (Node/V8) | **5.5× faster** (`0.18x /JS`) |
| [FrankenPHP ext (`expression-language`)](https://github.com/0x000000000000000000001/altbak.pub#rewrite-benchmark-results) | **0.13 ms** | 0.40 ms (PHP / Zend) | **3.0× faster** (`0.33x /PHP`) |

### Compilation speed (self-hosted native compiler)

gopurs compiles itself to a standalone native Go binary (`bin/gopurs-native`) with
content-addressed incremental caches, `--dev` iteration mode, and exact Go AST runtime pruning:

- **4.4× to 10.9× faster than the JS compiler host:** across **51 real PureScript repositories** (`b8x` with 2,707 modules + 50 `gopurs-*` libraries, byte-identical output verified 51/51), cold backend compilation drops from **`371.20 s`** (Node/JS) to **`84.55 s`** (Go Release, **`0.23x /JS`**) and **`33.97 s`** (Go `--dev`, **`0.09x /JS`**).
- **Faster end-to-end than `purs → JS` on a 2,711-module production app (`b8x`):** paired with the Rust [iris](https://github.com/purefunctor/purescript-iris) frontend, `iris + gopurs --dev + go build -N -l` builds a standalone native arm64 executable in **`19.79 s` cold** (vs **`26.23 s`** for unoptimized `purs → JS`, **`0.75x /JS`**) and **`7.68 s`** on a shared-utility cascade edit (vs **`19.61 s`** for `purs → JS`, **`0.39x /JS`**) — **`32.40 s` total** (`0.67x /JS`). Full PBO-optimized Release takes **`35.56 s` cold** (`1.36x /JS`) where `purs-backend-es` on Node runs out of memory past 16 GiB at ~150 s.
- **Within `1.21x` of single-process Rust (`googoo`) in one-shot disk mode:** on the common `altbak.pub` corpus (`App` & `AppAll`, `GOPURS_DAEMON=0`), `iris + gopurs --dev + go build -N -l` totals **`5.90 s`** vs **`4.86 s`** for `googoo` (**`1.21x`**, `G = 1.21x`, and **`0.98x`** on `AppAll` structural incremental edits) while supporting 100% of PureScript and Go FFI libraries.

| Compilation benchmark ([altbak.pub](https://github.com/0x000000000000000000001/altbak.pub#compilation-times)) | Baseline | **gopurs** (Release) | **gopurs `--dev`** |
| --- | ---: | ---: | ---: |
| [51 projects cold backend](https://github.com/0x000000000000000000001/altbak.pub#-to-go) (`b8x` + 50 `gopurs-*`) | 371.20 s (JS host) | **84.55 s** (`0.23x`, `4.4×` faster) | **33.97 s** (`0.09x`, `10.9×` faster) |
| [`b8x` 2,711 modules end-to-end](https://github.com/0x000000000000000000001/altbak.pub#-to-anything) — Cold (`iris` + Go) | 26.23 s (`purs → JS`) | **35.56 s** (`1.36x`) | **19.79 s** (**`0.75x`**, faster than JS) |
| [`b8x` 2,711 modules end-to-end](https://github.com/0x000000000000000000001/altbak.pub#-to-anything) — 4-scenario total (`iris` + Go) | 48.17 s (`purs → JS`) | **64.86 s** (`1.35x`) | **32.40 s** (**`0.67x`**, 33% faster than JS) |
| [`altbak.pub` `App` & `AppAll` end-to-end](https://github.com/0x000000000000000000001/altbak.pub#focus-on-gopurs--googoo-where-compilation-works-on-both-sides) — 6-scenario total (`GOPURS_DAEMON=0`) | 4.86 s (`googoo`) | **7.73 s** (`1.59x`, `G = 1.41x`) | **5.90 s** (**`1.21x`**, `G = 1.21x`) |

### Why gopurs is fast

- **Type-preserving IR (`tcorefn`):** unlike standard PureScript CoreFn, types are not erased — gopurs receives complete ADT layouts (`dataDecls`), type-class dictionaries (`classDecls`), row order, and call-site type instantiations (`TypeApp`), emitting unboxed Go primitives, native structs, and direct specialized calls instead of boxed closures.
- **Whole-program optimization & pruning:** combines `purescript-backend-optimizer` (inlining, monomorphization, specialization, fusion) with `--main` module/declaration tree-shaking and exact `go/ast` pruning of `gopurs_runtime` (`-72%` to `-96%` runtime lines).
- **Fast incremental Go builds:** compact binary cache codecs (`GW2`), stat-based input hashing, balanced Go package coalescing, and a `--dev` profile (`go build -gcflags=all="-N -l"`) tailored for rapid iteration.

## Getting started

**[Build your first Hello World](docs/quickstart.md)**. Start in an empty
directory and follow the guide until your executable prints `Hello from gopurs`.
It includes the project files and the Go port of `console` used by the example.

You'll need the [typed PureScript compiler fork](https://github.com/0x000000000000000000001/purescript)
(or the Rust [iris](https://github.com/purefunctor/purescript-iris) frontend)
because gopurs uses the type information it emits. The quickstart shows how to
get that compiler, Spago, Node.js and Go together in a Nix shell, and lists the
versions for a manual setup.

### Compile an existing application

Follow the [JavaScript migration walkthrough](docs/migration.md#from-a-javascript-project)
to select the typed frontend, configure library ports and add Go implementations
of your application's FFI. The walkthrough includes a check of the emitted
type information and comparison with the application's JavaScript output.

Once those steps are complete, build from your Spago project directory.
This example assumes your entry module is `Main`.

<!-- gopurs:install:start -->
```bash
npm install --save-dev --ignore-scripts gopurs@0.1.1
spago build                 # Compile PureScript with the typed fork
npx gopurs --main Main      # Generate Go source and go.mod in output/
(cd output && go build -o app ./main && ./app)
```
<!-- gopurs:install:end -->

## What gopurs provides

- **Go library support.** The quickstart uses `gopurs-console` to implement
  `Effect.Console.log` in Go. For your own foreign functions, see the
  [Go FFI guide](docs/ffi-idiomatic.md). Existing ports and their
  revisions are listed in the [source manifest](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json).
- **Typed Go generation.** The backend uses PureScript type information when
  generating records, constructors, type-class dictionaries and specialized functions.
- **Build profiles.** Release is the default. Use `--dev` to spend less time
  optimizing while you iterate. Both profiles support incremental builds.

## Find the right guide

| I want to… | Read |
| --- | --- |
| Build my first application | [Hello World quickstart](docs/quickstart.md) |
| Write a Go implementation for a foreign import | [Go FFI guide](docs/ffi-idiomatic.md) |
| Explore HTTP, JSON and SQLite together | [Task list API example](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/task-list-api/README.md) |
| Set up the pinned toolchain | [Nix guide](docs/nix.md#typed-frontend-and-development-shell) |
| Use compiler flags or select a compiler host | [CLI reference](docs/cli.md) |
| Check whether a project will work with gopurs | [Known limitations](docs/limitations.md) and [migration guide](docs/migration.md) |
| Diagnose a build or runtime error | [Troubleshooting](docs/troubleshooting.md) |
| Understand how the compiler works | [Architecture overview](docs/architecture-overview.md) |

The [documentation index](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/README.md)
groups the remaining guides by application development, compiler internals and
release maintenance.

## Development and testing

To work on gopurs itself, clone the repository and build the JavaScript compiler.

```bash
git clone https://github.com/0x000000000000000000001/gopurs.git
cd gopurs
npm ci
```

`npm ci` builds `bin/gopurs.js`. The [bootstrap guide](docs/bootstrap.md)
covers the native Go and experimental Rust compiler hosts. All three hosts
generate Go applications. See [contributing](CONTRIBUTING.md) and
[testing and validation](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/testing.md#choose-a-targeted-check) for development work.

### Develop one library locally

The [library development guide](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/development.md#libraries) covers
checkout layout, Go overrides, lockfiles and isolated test runs.

## Benchmarks

Full benchmark tables, hardware details, and archived raw JSON samples are published in the
[altbak.pub README](https://github.com/0x000000000000000000001/altbak.pub#go)
([compilation times](https://github.com/0x000000000000000000001/altbak.pub#compilation-times),
[application benchmarks](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results)).
The [benchmark protocol](docs/benchmark-protocol.md) explains how to measure compiler time
and generated-program performance separately.

## Credits and license

gopurs builds on [Arista's purescript-backend-optimizer](https://github.com/aristanetworks/purescript-backend-optimizer)
and draws inspiration from Andy Arvanitis's
[purescript-native](https://github.com/andyarvanitis/purescript-native).
The [development log](https://discourse.purescript.org/t/leveraging-a-blazing-fast-runtime-a-new-go-backend-for-purescript/5841)
records the earlier design work.

Released under the [MIT license](LICENSE). Third-party attributions are in
[NOTICE](NOTICE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
See also the [security policy](SECURITY.md) and [code of conduct](CODE_OF_CONDUCT.md).

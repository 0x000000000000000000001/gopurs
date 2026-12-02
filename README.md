# 🐹 gopurs

<img height="160" alt="gopurs" src="https://github.com/user-attachments/assets/b013e7c3-fac6-4ee8-9d4c-f39ac8c2c921" />

**Compile PureScript to native Go executables — near C speed at runtime, faster than `purs → JS` to build.**
gopurs uses a type-preserving IR (`tcorefn`) to emit unboxed, statically typed Go code and lets PureScript call Go libraries directly through FFI.

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@0.1.1`.
<!-- gopurs:source-version:end -->

Supported targets: Linux amd64, Linux arm64 and macOS arm64.
See the [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md) for qualification evidence.

## Performance

Measured on Apple M4 Pro (macOS arm64, Go 1.27, Node 24 / V8) — full tables in [altbak.pub](https://github.com/0x000000000000000000001/altbak.pub).

### Runtime

```mermaid
xychart-beta
    title "106 PureScript benchmarks — Total runtime (ms, lower is better)"
    x-axis ["gopurs", "C (-O3)", "googoo*", "JS FFI", "purs-backend-es", "purs (JS)"]
    y-axis "ms" 0 --> 260
    bar [22.34, 23.33, 30.47, 62.86, 166.18, 250.63]
```

<sub>*`googoo` compiles 103/106 benchmarks; `gopurs` passes 106/106 (`0.96x /C`, `11.2×` faster than `purs → JS`). See full tables: [106 micro-benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go) · [multicore `Parallelism` (`21.8× /JS`)](https://github.com/0x000000000000000000001/altbak.pub#extended-results) · [applications (`5.5×` self-hosted)](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results) · [FrankenPHP rewrite (`3.0× /PHP`)](https://github.com/0x000000000000000000001/altbak.pub#rewrite-benchmark-results).</sub>

### Compilation speed

```mermaid
xychart-beta
    title "b8x (2,711 modules) — End-to-end compile time, 4 scenarios (s, lower is better)"
    x-axis ["iris + gopurs --dev", "purs (JS)", "iris + gopurs", "purs + gopurs --dev", "purs + gopurs"]
    y-axis "s" 0 --> 130
    bar [32.40, 48.17, 64.86, 81.17, 120.91]
```

<sub>`b8x` (`Test.Main`, one-shot disk `GOPURS_DAEMON=0`, cold + 3 incremental edits; `purs-backend-es` OOMs past 16 GiB at ~150 s). See full tables: [`b8x` JS vs Go](https://github.com/0x000000000000000000001/altbak.pub#focus-on-b8x-js-vs-go-end-to-end-compilation-2711-modules-testmain) · [51 projects cold backend (`4.4×–10.9×` vs JS host)](https://github.com/0x000000000000000000001/altbak.pub#-to-go).</sub>

```mermaid
xychart-beta
    title "altbak.pub (App & AppAll) — End-to-end compile time vs googoo, 6 scenarios (s, lower is better)"
    x-axis ["googoo", "iris + gopurs --dev", "iris + gopurs"]
    y-axis "s" 0 --> 9
    bar [4.86, 5.90, 7.73]
```

<sub>One-shot disk (`GOPURS_DAEMON=0`), cold + incremental (`1.21x` total in `--dev`, `0.98x` on `AppAll` structural incremental). See full table: [`gopurs` & `googoo` head-to-head](https://github.com/0x000000000000000000001/altbak.pub#focus-on-gopurs--googoo-where-compilation-works-on-both-sides).</sub>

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

- **Typed Go generation.** Uses `tcorefn` type information (ADT layouts, type-class shapes, call-site instantiations) to emit unboxed Go structs, primitives and specialized calls.
- **Whole-program optimization & pruning.** Combines `purescript-backend-optimizer` with `--main` tree-shaking and exact `go/ast` pruning of `gopurs_runtime`.
- **Fast profiles & Go FFI.** Release is the default; `--dev` (`go build -N -l`) speeds up iteration with incremental binary caches (`GW2`). See the [Go FFI guide](docs/ffi-idiomatic.md) and [source manifest](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json).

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

Full benchmark tables, hardware details and archived samples live in the
[altbak.pub README](https://github.com/0x000000000000000000001/altbak.pub#go)
([compilation times](https://github.com/0x000000000000000000001/altbak.pub#compilation-times),
[application benchmarks](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results)).
See the [benchmark protocol](docs/benchmark-protocol.md) for measurement details.

## Credits and license

gopurs builds on [Arista's purescript-backend-optimizer](https://github.com/aristanetworks/purescript-backend-optimizer)
and draws inspiration from Andy Arvanitis's
[purescript-native](https://github.com/andyarvanitis/purescript-native).
The [development log](https://discourse.purescript.org/t/leveraging-a-blazing-fast-runtime-a-new-go-backend-for-purescript/5841)
records the earlier design work.

Released under the [MIT license](LICENSE). Third-party attributions are in
[NOTICE](NOTICE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
See also the [security policy](SECURITY.md) and [code of conduct](CODE_OF_CONDUCT.md).

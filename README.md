<p align="center">
  <img src="assets/gopurs-logo-badge.png" alt="gopurs logo" height="80" />
</p>

<h1 align="center">🐹<br>gopurs</h1>

<p align="center">
  Compile PureScript to <strong>native Go executables</strong>. <strong>Near C speed</strong> at runtime, <strong>faster than <code>purs → JS</code></strong> to build.
</p>

---

gopurs is a self-hosted, autonomous PureScript-to-Go compiler: it embeds the [mu](https://github.com/0x000000000000000000001/mu) typed frontend and `purescript-backend-optimizer` in a single binary, passing a type-preserving IR (`tcorefn`) directly in memory to emit unboxed, statically typed Go code and letting PureScript call Go libraries directly through FFI.

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@0.2.2`.
<!-- gopurs:source-version:end -->

Supported targets: Linux amd64, Linux arm64 and macOS arm64.
See the [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md) for qualification evidence.

## Performance

Lower is better. Measured on Apple M4 Pro (macOS arm64, Go 1.27, Node 24 / V8). Full results in [altbak.pub](https://github.com/0x000000000000000000001/altbak.pub).

### Runtime

**11× faster than `purs` JS. On par with hand-written C (`-O3`).**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-light.svg">
  <img alt="Runtime comparison: gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-light.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-ratio-c-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-ratio-c-light.svg">
  <img alt="Runtime comparison ratio vs C (-O3): gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-ratio-c-light.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-ratio-js-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-ratio-js-light.svg">
  <img alt="Runtime comparison ratio vs purs JS: gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-ratio-js-light.svg">
</picture>

<sub>Source table: [N benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go)<br>Related tables: [Parallelism](https://github.com/0x000000000000000000001/altbak.pub#extended-results) · [Applications](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results) · [Rewrites](https://github.com/0x000000000000000000001/altbak.pub#rewrite-benchmark-results)</sub>

### Compilation

**Faster end-to-end than `purs → JS` as you know it, in both `--dev` (opt-in) and release. (Even with its additional AOT compilation steps, compared to JIT JS backends.)**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-light.svg">
  <img alt="End-to-end b8x compilation: PS to IR (mu), JS (iris, purs), and Go (gopurs) (lower is better)" src="docs/assets/bench-b8x-light.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-ratio-js-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-ratio-js-light.svg">
  <img alt="End-to-end b8x compilation ratio vs purs JS: PS to IR (mu), JS (iris, purs), and Go (gopurs) (lower is better)" src="docs/assets/bench-b8x-ratio-js-light.svg">
</picture>

<sub>Source table: [`b8x` JS vs Go](https://github.com/0x000000000000000000001/altbak.pub#focus-on-b8x-js-vs-go-end-to-end-compilation-2711-modules-testmain)<br>Related table: [N projects cold (vs JS host)](https://github.com/0x000000000000000000001/altbak.pub#-to-go)</sub>

**Written in PureScript (self-compiled to Go). Faster in `--dev` and on par in release with [`googoo`](https://github.com/i-am-the-slime/iris-go-backend), which is written in Rust.**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-googoo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-googoo-light.svg">
  <img alt="Go backend compilation: googoo vs gopurs (lower is better)" src="docs/assets/bench-googoo-light.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-googoo-ratio-googoo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-googoo-ratio-googoo-light.svg">
  <img alt="Go backend compilation ratio vs googoo: googoo vs gopurs (lower is better)" src="docs/assets/bench-googoo-ratio-googoo-light.svg">
</picture>

<sub>Source table: [`gopurs` & `googoo`](https://github.com/0x000000000000000000001/altbak.pub#focus-on-gopurs--googoo-where-compilation-works-on-both-sides)</sub>

## Getting started

**[Build your first Hello World](docs/quickstart.md)**. Start in an empty
directory and follow the guide until your executable prints `Hello from gopurs`.
It includes the project files and the Go port of `console` used by the example.

gopurs compiles Spago projects directly from `.purs` sources using its embedded
[mu](https://github.com/0x000000000000000000001/mu) frontend (no `purs` fork or
`iris` required; Go is the only target toolchain needed, and `--from-corefn`
remains supported for external `tcorefn` producers). Upstream `purs` can be used
untouched for IDE/LSP tooling.

### Compile an existing application

Follow the [JavaScript migration walkthrough](docs/migration.md#from-a-javascript-project)
to configure library ports and add Go implementations of your application's FFI.
The walkthrough includes comparison with the application's JavaScript output.

Once those steps are complete, build directly from your Spago project directory.
This example assumes your entry module is `Main`.

<!-- gopurs:install:start -->
```bash
npm install --save-dev --ignore-scripts gopurs@0.2.2
npx gopurs --main Main      # Compile PureScript directly to Go in output/
(cd output && go build -o app ./main && ./app)
```
<!-- gopurs:install:end -->

## What gopurs provides

- **Autonomous single-binary pipeline.** Embeds the [mu](https://github.com/0x000000000000000000001/mu) typed frontend, `purescript-backend-optimizer`, and Go codegen in one native binary — zero `corefn.json` roundtrip on the hot path, zero Haskell/`purs` fork required (optional `--emit-tcorefn` / `--from-corefn` for external JSON workflows).
- **Typed Go generation.** Uses full in-memory `tcorefn` type information (ADT layouts, type-class shapes, call-site instantiations) to emit unboxed Go structs, primitives and specialized calls, plus `--main` tree-shaking and exact `go/ast` pruning of `gopurs_runtime`.
- **Fast profiles & Go FFI.** Release is the default; `--dev` (`go build -N -l`) and `--watch` speed up iteration with unified incremental binary caches (`GW2`). See the [Go FFI guide](docs/ffi-idiomatic.md) and [source manifest](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json).

## Find the right guide

| I want to… | Read |
| --- | --- |
| Build my first application | [Hello World quickstart](docs/quickstart.md) |
| Write a Go implementation for a foreign import | [Go FFI guide](docs/ffi-idiomatic.md) |
| Browse minimal examples (with and without FFI) | [Hello World](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-world/README.md) and [Hello FFI](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-ffi/README.md) ([all examples](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/README.md)) |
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

## Credits and license

gopurs builds on [Arista's purescript-backend-optimizer](https://github.com/aristanetworks/purescript-backend-optimizer)
and draws inspiration from Andy Arvanitis's
[purescript-native](https://github.com/andyarvanitis/purescript-native).
The [development log](https://discourse.purescript.org/t/leveraging-a-blazing-fast-runtime-a-new-go-backend-for-purescript/5841)
records the earlier design work.

Released under the [MIT license](LICENSE). Third-party attributions are in
[NOTICE](NOTICE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
See also the [security policy](SECURITY.md) and [code of conduct](CODE_OF_CONDUCT.md).

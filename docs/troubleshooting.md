# Troubleshooting and FAQ

Start with the failing phase printed to stderr (`mu frontend`,
`FFI validation`, `optimize + emit`, or `go build`). The sections below match
common error messages, followed by the [FAQ](#faq).

## `no spago.yaml, --sources, or pre-generated output/ found`

You ran `gopurs` in a directory with no `spago.yaml`, no `--sources` glob, and
no pre-generated `output/`.

- To start a fresh project: `gopurs init hello && cd hello && gopurs --main Main -o hello`
- To compile standalone files without `spago.yaml`:
  `gopurs --sources "src/**/*.purs" --main Main -o app`
- To inspect all options: `gopurs --help`

## `missing Go implementation for ...`

With `--main <Module>`, `gopurs` checks all reachable Go FFI bindings before
publishing output. The diagnostic identifies the PureScript module, foreign
symbol, and expected `.go` source file.

- **Application foreign import:** add the capitalized Go function in the
  companion `.go` file beside the `.purs` file (or in a `--ffi` directory). See
  the [Go FFI guide](ffi-idiomatic.md).
- **Library foreign import:** override that package in
  `workspace.extraPackages` with its `gopurs-*` Go port (including transitive
  dependencies such as `prelude` when sorting strings calls `ordStringImpl`; see
  the [Libraries guide](libraries.md) for all pinned ports).
  Functions implemented by compiler intrinsics and unreachable foreign imports
  do not need a port.

Without `--main`, `gopurs` runs in batch mode and leaves missing bindings as
runtime stubs (`FFI not implemented: <name>`). Always pass `--main` when
building an application executable.

## `FFI not implemented: log` (or another symbol at runtime)

A reachable foreign declaration had no Go implementation (typically encountered
when compiling without `--main` or via a dynamic call inside Go FFI).

- For `Effect.Console.log`, add the `gopurs-console` override in `spago.yaml`
  (see the [quickstart](quickstart.md#3-add-purescript-libraries)).
- Stock PureScript packages ship JavaScript FFI (`.js`), which is not reused on
  Go. Check transitive dependencies as well as direct ones, and compile with
  `--main <Module>` to catch missing bindings at compile time.

## `gopurs` picked up stale `output/*/corefn.json`

When `spago.yaml` is present, `gopurs` automatically ignores upstream non-TAST
`corefn.json` files (such as those written by `purs ide` or JS `spago build`)
and compiles with embedded `mu`. However, if `output/` contains stale **TAST**
`corefn.json` files from an earlier typed `purs` build (with no
`output/.mu-cache` yet), or if you run `gopurs` without `spago.yaml` or with
`--from-corefn`, `gopurs` reads `output/*/corefn.json` instead.

Fix: pass `--spago` explicitly (or `--output <dir>` to isolate Go builds), or
move/remove the old `output/` directory:

```bash
mv output output-backup
gopurs --main Main -o app
```

If you had custom entries in `output/go.mod` / `output/go.sum`, copy those back
into `output/` before running `gopurs`.

## `mu frontend failed` or missing dependency modules

In autonomous mode, `gopurs` discovers sources from `spago.lock` + `spago.yaml`
(or `workspace.extraPackages.*.path` when no `spago.lock` exists).

- If you added a registry or `git:` dependency to `spago.yaml`, run
  `spago fetch` (or `spago install`) once so `.spago/` and `spago.lock` are up
  to date; `gopurs` does not fetch PureScript registry packages over the
  network itself.
- If you do not want to use Spago at all, clone the needed `gopurs-*` ports
  locally and point `workspace.extraPackages.<name>.path` at them (see
  [Quickstart Option A](quickstart.md#option-a-pure-standalone-still-zero-nodejs-and-zero-spago)).
- Pass `--spago-test` if your entry point lives under `test/`.
- Pass `--spago-package <name>` in a multi-package Spago workspace.

## `go: go.mod file not found` or `go build` fails

- Easiest path: let `gopurs` invoke `go build` directly by passing `-o app` or
  `--build`:
  ```bash
  gopurs --main Main -o app
  ```
- If you invoke `go build` manually, run it from inside `output/`:
  ```bash
  (cd output && go build -o ../app ./main)
  ```
- If a library port depends on external Go modules (declared in its
  `go-dependencies.json`), autonomous `gopurs` fetches them automatically via
  `go get`. Ensure `go` has network access (or a populated `GOMODCACHE`) on the
  first build. If you hit a version conflict with an existing `output/go.mod`,
  reconcile the pinned version in `output/go.mod` explicitly.

## A cache error survives a rebuild

The incremental caches (`output/.mu-cache` and `output/.gopurs-cache`) are
optimizations, not a stable compatibility surface. Force a clean rebuild:

```bash
gopurs --force --main Main -o app
```

If a cache issue still persists after upgrading `gopurs`, clear the cache
directories (preserving `output/go.mod` and `output/go.sum`) and rebuild:

```bash
rm -rf output/.mu-cache output/.gopurs-cache
gopurs --main Main -o app
```

If you toggle `GOPURS_GO_PACKAGES`, `GOPURS_GO_PACKAGE_OVERLAY`, or
`GOPURS_BUILD_MANIFEST`, keep the chosen setting across builds.

## The build is slow or uses too much memory

- Use `--dev` (and `--watch`) for local iteration; reserve release (default) for
  production binaries and runtime benchmarks.
- Always pass `--main <Module>` so unreachable modules and declarations are
  pruned before optimization and codegen.
- On memory-constrained machines, lower `GOPURS_PREPARE_JOBS`,
  `GOPURS_PBO_JOBS`, and `GOPURS_EMIT_JOBS`, or set an explicit `GOMEMLIMIT`
  (for example `GOMEMLIMIT=4GiB`).

## `--from-corefn` mode: `requires TAST metadata arrays`

This applies only when using `--from-corefn` with an external compiler. Stock
`purs` does not emit the `typeTable`, `dataDecls`, and `classDecls` arrays
required by `gopurs`. Either omit `--from-corefn` to use the embedded `mu`
frontend (recommended), or generate `output/*/corefn.json` with a TAST-capable
producer (standalone `mu`, the pinned typed `purs` fork, or a compatible `iris`
frontend).

## `--ffi` path is rejected

The shared argument parser does not support spaces in `--ffi` argument values.
Move the FFI directory to a path without spaces.

## Source checkout: `Native compiler not found; using the JavaScript host`

In a source checkout (using `./bin/gopurs`), `bin/gopurs-native` is not tracked
in Git. Install a release binary with `install.sh` or build the native host
locally (see [bootstrap.md](bootstrap.md)).

## FAQ

### Do I need Node.js, npm, `purs`, or `iris` to use gopurs?

**No.** The standalone `gopurs` binary embeds the
[mu](https://github.com/0x000000000000000000001/mu) PureScript frontend,
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer),
and Go codegen. **Go `1.27+` is the only
required toolchain.** You can optionally use [Spago](https://github.com/purescript/spago) (`spago fetch`) to manage
PureScript Registry dependencies and keep upstream `purs` untouched for
IDE/LSP tooling ([`purescript-language-server`](https://github.com/nwolverson/purescript-language-server)).

### Does gopurs build the final Go binary?

**Yes**, when you pass `-o <path>` (or `--build`). Without `-o`/`--build`,
`gopurs` writes the complete Go project under `output/` so you can inspect it,
run `go test`, or pass custom `go build` flags yourself.

### Is gopurs production-ready?

gopurs is in **public beta (`1.x`)**. The supported surface and known trade-offs
are documented in [publication-scope.md](publication-scope.md) and
[limitations.md](limitations.md). Validate generated Go behavior and library
coverage with your application's test suite.

### Can I use stock PureScript libraries?

Pure PureScript libraries (no `foreign import`, or only unused/intrinsic
foreign imports) work out of the box. Libraries with JavaScript FFI need their
corresponding `gopurs-*` Go port listed in `workspace.extraPackages` (see the
[Libraries guide](libraries.md) and
[`bootstrap-sources.json`](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json)).

### Does gopurs support Windows, Intel Macs, or 32-bit targets?

Not yet. Supported Tier 1 targets are `linux/amd64`, `linux/arm64`, and
`darwin/arm64` (Apple Silicon). See
[supported platforms](publication-scope.md#supported-platforms-and-toolchains).

### Are benchmark numbers guarantees?

No. Published timings reflect a specific corpus, machine, and protocol; see the
[benchmark protocol](benchmark-protocol.md) and the official
[altbak.pub](https://github.com/0x000000000000000000001/altbak.pub#go)
baselines.

### Where do I report a security issue?

Follow [SECURITY.md](../SECURITY.md). Do not open a public issue for a
vulnerability.

# Command-line reference

`gopurs` is a standalone, autonomous PureScript-to-Go compiler. It embeds the
[mu](https://github.com/0x000000000000000000001/mu) typed PureScript frontend,
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer),
and Go codegen in a single native executable.

By default, running `gopurs` in a workspace with `spago.yaml` compiles `.purs`
sources directly in memory (with zero `corefn.json` disk roundtrip), resolves
any pinned Go module dependencies from `go-dependencies.json`, and writes the
generated Go project (`go.mod`, `gopurs_runtime`, packages, entry points) under
`output/` (or the directory passed to `--output <dir>`). Pass `-o <path>` (or
`--build`) to also compile the final native Go executable in one command.

For external typed-CoreFn workflows, `--from-corefn` reads pre-generated
`<output>/<Module>/corefn.json` files instead of invoking `mu`.

## Synopsis

```text
gopurs [options]
gopurs init [dir] [--force]
gopurs daemon <start|stop|status> [--socket <path>]
```

Run `gopurs` from the project root (the directory containing `spago.yaml`, your
`--sources` globs, or pre-generated `output/`). The current working directory is
the workspace boundary.

## Subcommands

### `gopurs init [dir] [--force]`

Scaffolds a minimal, zero-dependency PureScript + Go starter project in `dir`
(defaults to the current directory, deriving the package name from `dir` or the
current directory's name): `spago.yaml`, `src/Main.purs`, `src/Main.go`, and
`.gitignore`. Refuses to overwrite existing files unless `--force` is passed.

### `gopurs daemon <start|stop|status> [--socket <path>]`

Manages the optional persistent Unix-socket build daemon (`gopurs-native` on
Unix). The daemon is strictly opt-in: ordinary `gopurs` invocations never start
or connect to a background process.

When enabled via `--daemon` or `GOPURS_DAEMON=1` (ignored when `CI=true` or
`--no-daemon` is passed), the daemon auto-starts detached on first use and keeps
the resolved Spago workspace, `.purs` and FFI `.go` file stats, `mu` interfaces,
prepared PBO caches, and backend modules warm in memory (up to 4 workspaces,
LRU-evicted). Unchanged generated `.go` files keep their `mtime` so incremental
`go build` stays warm too, while emitted outputs remain byte-for-byte identical
to a cold CLI build.

- **Socket path:** `/tmp/gopurs-daemon-<uid>-<hash>.sock`, keyed on the
  compiler binary's canonical path, size, and `mtime` (overridable via
  `--socket <path>` or `GOPURS_DAEMON_SOCKET`).
- **Idle shutdown:** exits automatically and removes its socket after 30 minutes
  of inactivity by default (configurable via `GOPURS_DAEMON_IDLE_SECS`; set `0`
  to disable), as well as on `SIGINT` / `SIGTERM`.
- **Fallback:** on environments without Unix sockets (or when using the JS host
  `bin/gopurs.js`), `--daemon` falls back transparently to a normal in-process
  build.

## Options

### Common build options

| Option | Behavior |
| --- | --- |
| `--main Module` | Select the entry module explicitly. Enables declaration tree-shaking, module reachability pruning, and upfront missing-FFI validation. Without it, every loaded module exporting `main` is discovered. |
| `--output directory` | Build and cache directory for generated Go files, `.mu-cache`, and `.gopurs-cache`; default `output`. Useful for hybrid JS + Go repositories or isolated parallel builds. Accepts `--output dir` or `--output=dir`. |
| `-o path`, `--out path` | Also run `go build` to produce the final native executable at `path` (overlaps Go dependency prewarming with PureScript compilation and skips linking when outputs are unchanged). |
| `--build` | Shorthand for `-o <output>/app`. |
| `--dev` | Fast development profile: skips monomorphization/cross-module inlining, builds Go with `-gcflags=all=-N -l -ldflags=-s -w`. Keeps separate incremental caches; see [build profiles](#build-profiles). |
| `--release` | Optimized release profile. This is the default. |
| `--daemon` | Opt-in persistent Unix-socket build daemon (auto-starts on demand, keeps workspace discovery and compiler caches warm in RAM, falls back locally if unavailable). Mutually exclusive with `--no-daemon` and `--watch`. |
| `--no-daemon` | Force an in-process build (overrides `GOPURS_DAEMON=1`, mutually exclusive with `--daemon`); also suppresses the interactive daemon tip. |
| `--socket path` | Override the Unix socket path for `--daemon` or `gopurs daemon <start\|stop\|status>` (accepts `--socket path` or `--socket=path`). |
| `--watch` | Explicit foreground watch mode (no background daemon). Keeps prepared caches, backend modules, and FFI digests warm in RAM, rebuilds incrementally on source changes, and exits cleanly on `Ctrl+C`. |
| `--ffi directory` | Add an additional FFI lookup directory for `.go` files. Paths containing spaces are not supported by the shared argument parser. |
| `--force` | Bypass incremental caches and recompute preparation, optimization, and emission. Also available as `GOPURS_FORCE_BUILD=1`. |
| `--rewrite-limit number` | Set the optimizer rewrite budget; default `10000`. |

`--dev` and `--release` are mutually exclusive. Passing both is an error.

### Frontend and input options

| Option | Behavior |
| --- | --- |
| `--spago` | Explicitly enable Spago workspace discovery from `spago.yaml` / `spago.lock` via embedded `mu`. Enabled automatically whenever `spago.yaml` exists and no legacy `output/*/corefn.json` is present. |
| `--spago-test` | Implies `--spago` and includes `test/**/*.purs` plus test dependencies from `spago.lock`. |
| `--spago-package name` | Select a single package in a multi-package `spago.lock` workspace. |
| `--sources glob` | Compile explicit `.purs` file globs with embedded `mu` without requiring `spago.yaml` (repeatable). |
| `--from-corefn` | Skip embedded `mu` and read pre-generated typed TAST (`<output>/<Module>/corefn.json`) produced by an external compiler (`purs` TAST fork, standalone `mu`, or [`iris`](https://github.com/purefunctor/purescript-iris)). |
| `--emit-tcorefn` | In embedded `mu` mode, also write `<output>/<Module>/corefn.json` to disk alongside the in-memory IR. Also activated by `--codegen tcorefn` / `--codegen corefn`. |
| `--json-errors` | Emit `mu` frontend errors and warnings in PureScript-compatible JSON format on stdout. |
| `--censor-codes codes` | Suppress comma-separated warning codes from `mu` (repeatable; merged with `package.build.censorProjectWarnings` in `spago.yaml`). |
| `--strict` | Fail compilation if any uncensored frontend warnings are emitted. |

### Information and logging options

| Option | Behavior |
| --- | --- |
| `--verbose` | Print detailed internal sub-phase, preparation, and cache diagnostics on stderr. Also available as `GOPURS_VERBOSE=1`. |
| `-q`, `--quiet` | Suppress progress and timing diagnostics on stderr (only compiler errors, warnings, and `--json-errors` output remain). Also available as `GOPURS_QUIET=1`. |
| `-v`, `-V`, `--version` | Print `gopurs <version>` to stdout and exit `0`. |
| `-h`, `--help` | Print command-line usage summary to stdout and exit `0`. |

`--verbose` and `--quiet` are mutually exclusive. Passing both is an error.

The shared optimizer parser also recognizes `--bundle`, but it does not change
gopurs output behavior and is not part of the supported interface.

## Source discovery rules

1. If `--from-corefn` is passed, `gopurs` reads `<output>/*/corefn.json`
   (`output/` by default, or the directory given to `--output`).
2. If `--spago`, `--spago-test`, or `--sources` is passed, `gopurs` runs the
   embedded `mu` frontend directly in memory.
3. Otherwise, if `spago.yaml` exists in the current directory and `<output>/`
   does not contain external typed TAST `<output>/*/corefn.json` files (or
   already has `<output>/.mu-cache`), autonomous `--spago` mode is selected
   automatically. Upstream `corefn.json` files written by `purs ide` /
   `purescript-language-server` are ignored automatically so IDE/LSP coexists
   cleanly in `output/` (or pass `--output <dir>` to keep build artifacts
   completely separate).
   - When `spago.lock` exists, `gopurs` reads the exact workspace and transitive
     dependency graph from `spago.lock` (plus any local `path:` overrides in
     `spago.yaml`) without invoking the `spago` CLI.
   - When only `spago.yaml` exists (no `spago.lock`), `gopurs` discovers
     `src/**/*.purs` (and `test/**/*.purs` with `--spago-test`) plus
     `src/**/*.purs` inside each local `workspace.extraPackages.<pkg>.path`.
4. Otherwise, if `<output>/` exists, `gopurs` falls back to reading
   `<output>/*/corefn.json`. If neither `spago.yaml`, `--sources`, nor
   `<output>/` exists, `gopurs` exits `1` with guidance to run `gopurs init` or
   `gopurs --help`.

## Exit status and errors

- `0`: command or compilation succeeded.
- `1`: the frontend, driver, or `go build` raised an error.

After cleanup, the original error is written once to stderr with the prefix
`[gopurs] error:`. Progress and timing diagnostics also go to stderr.

## Compiler hosts

A compiler **host** is the executable that runs gopurs. All hosts run the same
compiler pipeline and emit identical Go applications.

- **Standalone native Go binary (`gopurs` from GitHub Releases / `bin/gopurs-native`):**
  the primary autonomous distribution. Requires no Node.js and no wrapper script;
  it automatically applies the native multi-package layout, build manifest,
  worker parallelism, and Go GC defaults unless overridden via environment
  variables.
- **Source-checkout launcher (`bin/gopurs`):** selects a host in this order:
  1. `GOPURS_JS=1`: `bin/gopurs.js` through Node.js `24.8.0`.
  2. `bin/gopurs-native` when it exists.
  3. Otherwise falls back to `bin/gopurs.js` and prints a notice.

## Environment variables

The standalone native binary chooses sensible defaults for ordinary builds out
of the box. Set worker counts or layout switches explicitly when tuning resource
use or reproducing a benchmark; use the
[timing diagnostics](#timing-and-worker-diagnostics) to see effective settings.

### Supported build controls

| Variable | Range / default | Effect |
| --- | --- | --- |
| `GOPURS_JOBS` | 1–64; host default | TAST loading and decoding workers (`--from-corefn` mode). |
| `GOPURS_PREPARE_JOBS` | 1–8; native auto (8 on ≥32 GiB RAM, else 2–4) | Preparation workers, including transitive specialization. |
| `GOPURS_PBO_JOBS` | 1–64; native auto (8 on ≥32 GiB RAM, else 2–4) | Optimizer workers. |
| `GOPURS_EMIT_JOBS` | 1–64; default 8 | Go emission workers. |
| `GOPURS_PIPELINE` | `0` or `1`; default `1` | Overlap emission with preparation/optimization. |
| `GOPURS_GO_PACKAGES` | `0` or `1`; native default `1` | Select the balanced multi-package Go layout (`1`) or monolithic layout (`0`). |
| `GOPURS_GO_PACKAGE_OVERLAY` | `0` or `1`; native default `1` | Use the Go package overlay path. |
| `GOPURS_BUILD_MANIFEST` | `0` or `1`; native default `1` | Publish and reuse the persistent incremental build manifest. |
| `GOPURS_NO_PRUNE` | `0` or `1`; default `0` | Disable `--main` reachability pruning and declaration tree-shaking. |
| `GOPURS_FORCE_BUILD` | `0` or `1`; default `0` | Same effect as `--force`. |
| `GOPURS_DAEMON` | `0` or `1`; default `0` | Enable `--daemon` automatically for builds (ignored when `CI=true`, `--no-daemon`, `--watch`, or `--from-corefn` is active). |
| `GOPURS_DAEMON_IDLE_SECS` | Non-negative integer; default `1800` (30 min) | Idle timeout in seconds before the daemon auto-exits and removes its socket (`0` disables auto-shutdown). |
| `GOPURS_DAEMON_SOCKET` | Unix socket path; unset by default | Default socket path when `--socket` is not passed. |
| `GOPURS_ALLOC_PROFILE` | Output file path; unset by default | Write a native Go allocation profile and force measured passes. Unsupported by JS. Experimental; unset to disable (`0` is a filename). |

On the standalone native Go binary (and via `bin/gopurs`), `GOPURS_GO_PACKAGES`,
`GOPURS_GO_PACKAGE_OVERLAY`, and `GOPURS_BUILD_MANIFEST` default to `1`. Any
explicit value (including `0`) is preserved. Keep the chosen package layout
across builds; switching between `0` and `1` triggers a regeneration.

### Experimental controls

The legacy resident trigger mode is not part of the public compatibility contract:

- `GOPURS_RESIDENT`
- `GOPURS_RESIDENT_TRIGGER`
- `GOPURS_RESIDENT_STATUS`

Prefer `--daemon` (persistent opt-in build daemon) or `--watch` (foreground file
watcher) for interactive incremental builds. The same experimental
classification applies to `GOPURS_EMIT_PPROF` and test-only variables documented
in the build guides.

### Caller environment

`GOGC`, `GOMEMLIMIT`, and `GOMAXPROCS` are ordinary Go runtime settings. The
native binary sets `GOGC=800` and a soft `GOMEMLIMIT` (10 GiB on 32–47 GiB RAM,
16 GiB on ≥48 GiB RAM) when neither variable is set by the caller. An explicit
`GOGC` or `GOMEMLIMIT` preserves the caller's entire GC policy. They govern only
the compiler process and are not exported to the generated application.

## Examples

```bash
# Scaffold and run a starter project
gopurs init hello && cd hello
gopurs --main Main -o hello && ./hello

# Release build of a Spago project to ./app
gopurs --main Main -o app

# Fast dev iteration with persistent opt-in daemon (auto-starts on first call)
gopurs --daemon --dev --main Main -o app
gopurs daemon status
gopurs daemon stop

# Fast dev iteration with foreground file watcher
gopurs --dev --watch --main Main -o app

# Compile and build the test suite
gopurs --dev --spago-test --main Test.Main -o test-runner && ./test-runner

# Compile standalone .purs globs with no spago.yaml
gopurs --sources "src/**/*.purs" --main Main -o app

# Generate Go under output/ without invoking go build
gopurs --main Main
(cd output && go build -o ../app ./main && ../app)

# Recompute everything from scratch
gopurs --force --main Main -o app

# Legacy external-frontend workflow (reads output/*/corefn.json)
gopurs --from-corefn --main Main
```

See the [cache guide](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/internals/build-cache.md)
for cache layout and concurrent builds, and the
[compatibility policy](publication-scope.md) for stability commitments.

## Build profiles

The default profile is `release`. Pass `--dev` to reduce compilation work during
development. Passing both `--dev` and `--release` is an error; neither flag
overrides the other.

- **Release (default):** enables full monomorphization, cross-module inlining,
  loop/array/record specialization, and standard optimized `go build`.
- **Dev (`--dev`):** keeps polymorphic functions generic instead of
  monomorphizing them, skips automatic inlining of ordinary imported functions,
  and when `-o` / `--build` is used invokes `go build` with
  `-gcflags="all=-N -l" -ldflags="-s -w"` (preserving Go panic stack traces via
  `.gopclntab` while cutting compile and link time). Local simplification,
  explicit inlining directives, dictionary resolution, typed normalization,
  ordinary native workers, and tail-call optimization remain enabled.

When you omit `-o` / `--build` and compile `output/` manually in dev mode, you
can pass the same Go flags explicitly:

```bash
(cd output && go build -gcflags='gopurs/output/...=-N -l' -ldflags='-s -w' -o ../app ./main)
```

### Profiles in test runners

Inside a compiler development checkout, the test runners accept `-d` / `--dev`:

```bash
./bin/test -d FFIIntegerReturns
./bin/modtest -d prelude
```

Fixtures compare generated Go against saved snapshots, then compile and execute
it. Each invocation checks one layout and profile:

| Layout | Release snapshots | Dev snapshots |
| --- | --- | --- |
| Legacy (`GOPURS_GO_PACKAGES=0`, the fixture default) | `tests/passing-snapshots` | `tests/passing-snapshots-dev` |
| Packages (`GOPURS_GO_PACKAGES=1`) | `tests/passing-package-snapshots` | `tests/passing-package-snapshots-dev` |

`--update-snapshots` (or `UPDATE_SNAPSHOTS=1`) updates only the selected profile
after successful Go compilation and execution. For both test runners, `-c`
rebuilds the selected compiler host.

### Caches when switching profiles

Both profiles maintain persistent disk caches with no daemon required:

- Frontend (`mu`) incremental cache: `output/.mu-cache`
- Release backend cache: `output/.gopurs-cache`
- Dev backend cache: `output/.gopurs-cache/profiles/dev`

Their reusable state coexists cleanly. Because both profiles publish into the
same `output/` Go tree under a shared write lock, switching profiles restores
the cached files for the selected profile automatically. When `-o` / `--build`
is active and no generated `.go`, `go.mod`, or `go.sum` file changed, `gopurs`
skips `go build` altogether (`go build: 0 ms (cached binary)`).

## Timing and worker diagnostics

By default, every invocation reports concise high-level phase summaries and
`[gopurs] backend total: … ms` on stderr, including:

- `[gopurs] workers: prepare=…, pbo=…, emit=…, pipeline=…`: resolved worker
  concurrency and emission pipeline state.
- `[gopurs] mu frontend: … ms`: embedded `mu` parse/typecheck/in-memory IR
  generation (autonomous mode).
- `prepare delta`, `optimize + emit`, `FFI validation`, `Go packages` /
  `entry points`, `cache publish`.
- `[gopurs] go build: … ms`: final Go compilation & link (when `-o` / `--build`
  is used).

Pass `--verbose` (or `GOPURS_VERBOSE=1`) to include granular internal sub-phase
and cache telemetry, or `-q` / `--quiet` (or `GOPURS_QUIET=1`) to suppress
progress and timing lines entirely.

Timings use a monotonic clock and cover the current invocation. Failed phases
report elapsed time with `(failed)` (even for sub-phases omitted in concise
mode) and rethrow the original error. For repeatable benchmark measurements,
follow the [benchmark protocol](benchmark-protocol.md) and compare against the
official [polypurs](https://github.com/0x000000000000000000001/polypurs#go)
baselines.

### Native compiler memory defaults

On machines with ≥32 GiB RAM, the standalone native binary (and `bin/gopurs`)
selects `GOGC=800` with a soft `GOMEMLIMIT` of 10 GiB (32–47 GiB RAM) or 16 GiB
(≥48 GiB RAM) unless `GOGC` or `GOMEMLIMIT` is explicitly set by the caller.
This target is a soft GC guideline for the compiler process only and does not
configure the generated application.

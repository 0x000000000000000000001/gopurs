# Quickstart

Go from zero to a native Go executable compiled from PureScript in under a
minute, **without Node.js, without a `purs` fork, without `iris`, and without
Spago**.

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@1.9.1`.
<!-- gopurs:source-version:end -->

## Prerequisites

Only two tools are needed:

- **Go `1.27+`** on `PATH` ([go.dev/dl](https://go.dev/dl/)): used by `gopurs`
  (`go build`) to compile the generated Go code and FFI into a standalone
  native executable (no Go installation is needed to run the built binary).
- **`gopurs`** (single standalone native binary embedding the
  [mu](https://github.com/0x000000000000000000001/mu) PureScript frontend,
  [`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer),
  and Go codegen).
- **Git** (optional, only if you clone Go library ports manually).

Supported targets: **Linux amd64**, **Linux arm64**, and **macOS arm64 (Apple
Silicon)**. See [supported platforms](publication-scope.md#supported-platforms-and-toolchains)
for details.

## 1. Install gopurs

The installer detects your OS/architecture, downloads the release binary and
its `SHA256SUMS`, verifies the SHA-256 checksum, and installs (or updates)
`gopurs` into `~/.local/bin`:

<!-- gopurs:install:start -->
```bash
# Latest published release
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | sh

# Or pin v1.9.1
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | GOPURS_VERSION=1.9.1 sh

gopurs --version
```
<!-- gopurs:install:end -->

If `~/.local/bin` is not yet on your `PATH`, add `export PATH="$HOME/.local/bin:$PATH"`
(or pass `--dir /usr/local/bin` to `install.sh`).

For manual installation without `install.sh`, download `gopurs-<version>-<target>`
and `gopurs-<version>-<target>-SHA256SUMS` from the
[GitHub releases](https://github.com/0x000000000000000000001/gopurs/releases/latest),
verify with `shasum -a 256 -c` (or `sha256sum -c`), `chmod +x`, and move it
onto your `PATH` as `gopurs`. For an unreleased checkout, see
[building from source](bootstrap.md#clean-source-installation).

## 2. Build and run your first executable (30 seconds)

Scaffold a minimal, zero-dependency PureScript + Go project and compile it
straight into a native binary:

```bash
gopurs init hello
cd hello
gopurs --main Main -o hello
./hello
```

Output:

```text
Hello from gopurs!
fib(35) = 9227465
```

Inspect what `gopurs init` created:

- `spago.yaml`: minimal workspace manifest so `gopurs` auto-discovers `src/**/*.purs`.
- `src/Main.purs`: a PureScript ADT (`data Greeting = Hello String`), a
  tail-recursive `fib` loop compiled to unboxed Go, and three value `foreign import`s
  (`addInt`, `subInt`, `printReport`).
- `src/Main.go`: plain Go functions (`AddInt`, `SubInt`, `PrintReport`) with
  zero `gopurs_runtime` imports.

### Fast development loop

During development, pass `--dev --watch` to keep incremental caches warm in
memory and rebuild automatically whenever you save a `.purs` or `.go` file:

```bash
gopurs --dev --watch --main Main -o hello
```

Press `Ctrl+C` to stop cleanly. Release is the default profile; omit `--dev`
when building production binaries.

If you want to inspect the generated Go project or run `go test` / `go build`
yourself, omit `-o`: `gopurs --main Main` writes the complete Go project
(including `go.mod` and `gopurs_runtime`) under `output/`:

```bash
gopurs --main Main
(cd output && go build -o ../hello ./main)
./hello
```

## 3. Add PureScript libraries

PureScript libraries whose modules use JavaScript FFI (such as `prelude`,
`effect`, and `console`) need their corresponding `gopurs-*` Go port (see the
[Libraries guide](libraries.md) for all 52 ports and copy-pasteable
`extraPackages` snippets, or [`bootstrap-sources.json`](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json)).
Pure PureScript packages (with no JavaScript FFI) work directly from the
PureScript Registry with no override. There are two ways to wire FFI ports up:

### Option A: Pure standalone (still zero Node.js and zero Spago)

Place the pinned Go library ports next to your application directory:

```text
workspace/
├── gopurs-prelude/
├── gopurs-effect/
├── gopurs-console/
└── hello/
```

Clone the pinned revisions for this release:

<!-- gopurs:libraries:start -->
```bash
cd ..
git clone https://github.com/0x000000000000000000001/gopurs-prelude.git
git -C gopurs-prelude checkout --detach 0e1a4c232ab4640f0ba004dc6026daa9ebaee4e0
git clone https://github.com/0x000000000000000000001/gopurs-effect.git
git -C gopurs-effect checkout --detach 13ac74b17d6b7951c197108203f5478b0a3f5b00
git clone https://github.com/0x000000000000000000001/gopurs-console.git
git -C gopurs-console checkout --detach 11a83f655258911dc2df6af6df1b7eaf3c64f883
cd hello
```
<!-- gopurs:libraries:end -->

Update `hello/spago.yaml`:

```yaml
package:
  name: hello
  dependencies:
    - prelude
    - effect
    - console

workspace:
  extraPackages:
    prelude:
      path: ../gopurs-prelude
    effect:
      path: ../gopurs-effect
    console:
      path: ../gopurs-console
```

Replace `hello/src/Main.purs` (and remove `src/Main.go`, since `Effect.Console.log`
now comes from `gopurs-console`):

```purescript
module Main where

import Prelude
import Effect (Effect)
import Effect.Console (log)

main :: Effect Unit
main = log "Hello from gopurs"
```

Compile and run with the exact same single command:

```bash
rm -f src/Main.go
gopurs --main Main -o hello && ./hello
```

```text
Hello from gopurs
```

> **Note on transitive dependencies without `spago.lock`:** `prelude`, `effect`,
> and `console` have no external PureScript dependencies, so cloning just those
> three works standalone. If you add a port that depends on pure PureScript
> packages (such as `maybe`, `either`, or `tuples`) without a `spago.lock`, you
> must also clone and list those pure dependencies under
> `workspace.extraPackages.*.path`. For larger dependency graphs, use Option B
> below so `spago fetch` resolves pure Registry packages automatically.

### Option B: Standard Spago workspace (PureScript Registry + `gopurs-*` ports)

If your project pulls packages from the PureScript Registry alongside `gopurs-*`
overrides, declare them in `spago.yaml` using the pinned revisions from the
[Libraries guide](libraries.md):

<!-- gopurs:libraries-spago:start -->
```yaml
package:
  name: hello
  dependencies:
    - prelude
    - effect
    - console

workspace:
  packageSet:
    registry: 77.10.1
  extraPackages:
    prelude:
      git: https://github.com/0x000000000000000000001/gopurs-prelude.git
      ref: 0e1a4c232ab4640f0ba004dc6026daa9ebaee4e0
    effect:
      git: https://github.com/0x000000000000000000001/gopurs-effect.git
      ref: 13ac74b17d6b7951c197108203f5478b0a3f5b00
    console:
      git: https://github.com/0x000000000000000000001/gopurs-console.git
      ref: 11a83f655258911dc2df6af6df1b7eaf3c64f883
```
<!-- gopurs:libraries-spago:end -->

Populate `.spago/` and `spago.lock` once with `spago fetch` (or `spago install`).
You do **not** need a `purs` fork or `spago build`: once `spago.lock` exists,
`gopurs --main Main -o hello` reads `spago.lock` directly, compiles all modules
in memory with its embedded `mu` frontend, fetches any pinned Go modules from
`go-dependencies.json`, emits Go, and builds the executable.

Upstream `purs` can remain installed untouched for IDE/LSP tooling
([`purescript-language-server`](https://github.com/nwolverson/purescript-language-server)).

## Minimal check without FFI

To verify the compiler without any `console` or custom Go FFI, remove `console`
from `spago.yaml`, keep `prelude` and `effect`, and use:

```purescript
module Main where

import Prelude
import Effect (Effect)

main :: Effect Unit
main = pure unit
```

Then run `gopurs --main Main -o hello && ./hello` (exits `0` with no output).
You can also compile standalone `.purs` files without a `spago.yaml` at all
using `--sources`:

```bash
gopurs --sources "src/**/*.purs" --main Main -o hello && ./hello
```

## Next steps

- Browse all 52 `gopurs-*` Go library ports and copy-pasteable `extraPackages`
  snippets: [Libraries guide](libraries.md)
- Write ordinary Go FFI (errors, `context.Context`, structs, callbacks, `Aff`):
  [Go FFI guide](ffi-idiomatic.md)
- Port an existing JavaScript PureScript application:
  [Migration walkthrough](migration.md#from-a-javascript-project)
- Explore complete runnable examples (including checked-in generated Go):
  [Hello World](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-world/README.md),
  [Hello FFI](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-ffi/README.md),
  and [Task list API](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/task-list-api/README.md)
- Look up every flag and environment setting: [CLI reference](cli.md)

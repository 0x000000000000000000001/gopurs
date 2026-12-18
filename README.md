<p align="center">
  <img src="assets/gopurs-logo-badge.png" alt="gopurs logo" height="80" />
</p>

<h1 align="center">🐹<br>gopurs</h1>

<p align="center">
  Compile PureScript to <strong>Go</strong> and <strong>native executables</strong>.
</p>

<p align="center">
  <strong>Near-C speed</strong> at runtime, <strong>blazing-fast</strong> compilation builds, from a <strong>single binary</strong>.
</p>

<p align="center">
  <strong>Zero Node.js · Zero <a href="https://github.com/purescript/purescript"><code>purs</code></a> · Just Go</strong>
</p>

---

`gopurs` is an **autonomous native binary** (compiled to Rust by [purust](https://github.com/0x000000000000000000001/purust)) embedding the [mu](https://github.com/0x000000000000000000001/mu) micro-compiler,
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer), and Go codegen.
It emits Go source code and invokes your **Go 1.27+** toolchain (`go build`) to produce standalone native binaries (which run with zero dependencies).
Targets **Linux amd64**, **Linux arm64**, and **macOS arm64**.

![gopurs single-binary pipeline: PureScript source through gopurs and go build into a standalone native binary, with zero Node.js and zero purs](docs/assets/gopurs-funnel.png)

## Try it and delete it (no global install)

Install in a temporary folder without touching `~/.local/bin` or your `PATH`:

```bash
mkdir -p /tmp/gopurs-try && cd /tmp/gopurs-try
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | GOPURS_INSTALL_DIR="$PWD" sh
./gopurs init hello && cd hello
```

Compile:

```bash
../gopurs --main Main -o hello
```

Run:

```bash
./hello
```

Clean up everything afterwards:

```bash
cd ~ && rm -rf /tmp/gopurs-try
```

## Quick start

Install `gopurs` globally:

```bash
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | sh
```

Start a new project:

```bash
gopurs init hello && cd hello
gopurs --main Main -o hello && ./hello
```

Or in an existing [Spago](https://github.com/purescript/spago) project:

```bash
spago fetch                              # Once, to populate .spago/ and spago.lock
gopurs --main Main -o app && ./app       # Release build (default)
gopurs --dev --watch --main Main -o app  # Fast incremental dev loop
```

Keep your existing PureScript IDE/LSP setup (see [Editor and LSP](#editor-and-lsp)).

<details>
<summary>Pin a version, download manually, or use Nix / npm</summary>

<!-- gopurs:install:start -->
Pin a specific version (`1.7.0`; `install.sh` verifies SHA-256 automatically):

```bash
# Installer script
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | GOPURS_VERSION=1.7.0 sh

# Optional npm package (JS host on Node.js 24.8.0, for Spago/npm workspaces)
npm install --save-dev --save-exact --ignore-scripts gopurs@1.7.0

# Nix flake (see docs/nix.md)
nix run github:0x000000000000000000001/gopurs/v1.7.0 -- --version

# Source checkout
git clone https://github.com/0x000000000000000000001/gopurs.git && cd gopurs && git checkout v1.7.0
```

- **Manual binary:** download `gopurs-1.7.0-<target>` and its `-SHA256SUMS` from [release `v1.7.0`](https://github.com/0x000000000000000000001/gopurs/releases/tag/v1.7.0) (or [all releases](https://github.com/0x000000000000000000001/gopurs/releases)), verify, `chmod +x`, and place on `PATH` as `gopurs`.
<!-- gopurs:install:end -->

- **Adding PureScript libraries (`prelude`, `effect`, `console`, `aff`, ...):** see the [Libraries guide](docs/libraries.md) and [Quickstart](docs/quickstart.md#3-add-purescript-libraries).
- **Nix guide:** see [docs/nix.md](docs/nix.md) for development shells and `nix build`.

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@1.7.0`.
<!-- gopurs:source-version:end -->

</details>

## Performance

Lower is better. Measured on Apple M4 Pro (macOS arm64, Go 1.27, Node 24 / V8). Full results in [altbak.pub](https://github.com/0x000000000000000000001/altbak.pub) · [Quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/archive/quality-0.1.0.md).

### Runtime

**Far faster** than `purs` JS, and **on par with hand-written C (`-O3`)**.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-dark.svg?v=c472fee7">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-light.svg?v=3d73e2a5">
  <img alt="Runtime comparison: gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-light.svg?v=3d73e2a5">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-ratio-c-dark.svg?v=fea477a3">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-ratio-c-light.svg?v=bdb48740">
  <img alt="Runtime comparison ratio vs C (-O3): gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-ratio-c-light.svg?v=bdb48740">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-runtime-ratio-js-dark.svg?v=5358602e">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-runtime-ratio-js-light.svg?v=469a4b0e">
  <img alt="Runtime comparison ratio vs purs JS: gopurs vs C, googoo, and JavaScript (lower is better)" src="docs/assets/bench-runtime-ratio-js-light.svg?v=469a4b0e">
</picture>

<sub>Source table: [151 benchmarks](https://github.com/0x000000000000000000001/altbak.pub#go)<br>Related tables: [Parallelism](https://github.com/0x000000000000000000001/altbak.pub#extended-results) · [Applications](https://github.com/0x000000000000000000001/altbak.pub#application-benchmark-results) · [Rewrites](https://github.com/0x000000000000000000001/altbak.pub#rewrite-benchmark-results)</sub>

### Compilation

**Faster** than [Iris](https://github.com/purefunctor/purescript-iris) in `--dev`, and **faster end-to-end** than `purs → JS` in both `--dev` and release (even with full AOT native compilation compared to JIT JS backends; cold + incremental rebuilds on [`b8x`](https://github.com/0x000000000000000000001/b8x.pub)).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-dark.svg?v=b8cdb808">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-light.svg?v=14cd660a">
  <img alt="End-to-end b8x compilation: PS to IR (mu), JS (iris, purs), and Go (gopurs) (lower is better)" src="docs/assets/bench-b8x-light.svg?v=14cd660a">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-ratio-js-dark.svg?v=394a4da0">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-ratio-js-light.svg?v=545018d5">
  <img alt="End-to-end b8x compilation ratio vs purs JS: PS to IR (mu), JS (iris, purs), and Go (gopurs) (lower is better)" src="docs/assets/bench-b8x-ratio-js-light.svg?v=545018d5">
</picture>

**Incremental rebuilds** (single-file edits): **far faster** than both [Iris](https://github.com/purefunctor/purescript-iris) and `purs → JS` across all three scenarios.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-inc-literal-dark.svg?v=41b1f15c">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-inc-literal-light.svg?v=9463309a">
  <img alt="Incremental b8x compilation (entry literal edit in Test.Main across 2,711 modules): PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)" src="docs/assets/bench-b8x-inc-literal-light.svg?v=9463309a">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-inc-structural-dark.svg?v=b91b3a57">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-inc-structural-light.svg?v=c4679c7a">
  <img alt="Incremental b8x compilation (entry structural export edit in Test.Main across 2,711 modules): PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)" src="docs/assets/bench-b8x-inc-structural-light.svg?v=c4679c7a">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-b8x-inc-shared-dark.svg?v=4080eb81">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-b8x-inc-shared-light.svg?v=8eeff535">
  <img alt="Incremental b8x compilation (shared utility edit in Util.Json.String across 2,711 modules): PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)" src="docs/assets/bench-b8x-inc-shared-light.svg?v=8eeff535">
</picture>

<sub>Source table: [`b8x` JS vs Go vs PHP vs Rust](https://github.com/0x000000000000000000001/altbak.pub#focus-on-b8x-js-vs-go-vs-php-vs-rust-end-to-end-compilation-2711-modules-testmain)<br>Related table: [N projects cold (vs JS host)](https://github.com/0x000000000000000000001/altbak.pub#-to-go)</sub>

Written in PureScript (compiled to Rust by [purust](https://github.com/0x000000000000000000001/purust)): **faster** in both `--dev` and release than [`googoo`](https://github.com/i-am-the-slime/iris-go-backend), which is written in Rust.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-googoo-dark.svg?v=e8ce72a4">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-googoo-light.svg?v=9008640a">
  <img alt="Go backend compilation: googoo vs gopurs (lower is better)" src="docs/assets/bench-googoo-light.svg?v=9008640a">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/bench-googoo-ratio-googoo-dark.svg?v=385e4ba2">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/bench-googoo-ratio-googoo-light.svg?v=0a29ad1b">
  <img alt="Go backend compilation ratio vs googoo: googoo vs gopurs (lower is better)" src="docs/assets/bench-googoo-ratio-googoo-light.svg?v=0a29ad1b">
</picture>

<sub>Source table: [`gopurs` & `googoo`](https://github.com/0x000000000000000000001/altbak.pub#focus-on-gopurs--googoo-where-compilation-works-on-both-sides)</sub>

## Using PureScript libraries (`gopurs-*`)

- **Pure PureScript libraries** (no JavaScript FFI) work directly from the PureScript Registry with no override.
- **Libraries with JavaScript FFI** (`prelude`, `effect`, `console`, `arrays`, `strings`, `aff`, `argonaut-core`, `node-*`, ...) use their official `gopurs-*` Go port under `workspace.extraPackages` in `spago.yaml`, then `spago fetch` once (or local `path:` checkouts with zero Spago).
- Compiling with `--main <Module>` reports any missing Go FFI bindings upfront before building. See the **[Libraries guide](docs/libraries.md)** for all 52 pinned ports and a copy-pasteable `extraPackages` snippet.

## Why gopurs?

Compiling PureScript to JavaScript remains essential for the web, but server, CLI, and systems workloads shouldn't have to pay for JS ecosystem friction: weak tooling DX, slower runtimes, or npm supply-chain exposure. `gopurs` brings PureScript's type system to native Go without giving up iteration speed:

- **Near-C runtime speed**: far faster than `purs` JS and on par with hand-written C (`-O3`) across the full benchmark suite.
- **True multicore parallelism behind `Aff`**: `forkAff` and `ParAff` (`gopurs-aff`) run on real Go goroutines with `context.Context` cancellation, while shared state primitives (`Effect.Ref`, `AVar`, `Data.Lazy`) stay **data-race-free** (`go test -race`). The same PureScript async code scales across CPU cores instead of JavaScript's single-threaded event loop ([Parallelism results](https://github.com/0x000000000000000000001/altbak.pub#extended-results)).
- **Faster than [Iris](https://github.com/purefunctor/purescript-iris) in `--dev`**: faster end-to-end than `purs → JS` in both `--dev` and release, even with AOT native compilation.
- **Standalone portability**: ship self-contained native binaries with zero runtime dependencies.
- **Ergonomic, idiomatic Go FFI**: bind ordinary Go functions, `error` returns, `context.Context`, and structs directly, with no runtime boilerplate.
- **Zero Node.js, zero npm, zero `purs`**: just `gopurs` and Go `1.27+`.
- **Thoroughly tested (`v1.7.0`)**: validated by a self-hosted bootstrap, the upstream PureScript fixture suite, Go `-race` and FFI/codegen suites, `gopurs-*` library ports, CI benchmark guardrails, and runnable example apps ([Quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/archive/quality-0.1.0.md) · [Publication scope](docs/publication-scope.md)).

![gopurs true multicore parallelism: same PureScript Aff running on single-threaded JS event loop vs multicore Go goroutines verified data-race-free](docs/assets/gopurs-parallel.png)

## Idiomatic Go FFI

Implement a PureScript `foreign import` with an ordinary Go function in a `.go` file beside your `.purs` module, with **zero `gopurs_runtime` imports**.

Following Go's standard export convention, capitalize each `foreign import` name in Go to expose it to PureScript, and leave internal Go helpers lowercase:

```purescript
-- src/Greet.purs
import Effect (Effect)
import Effect.Aff (Aff)
import Effect.Aff.Compat (EffectFnAff, fromEffectFnAff)

foreign import greet :: String -> String
foreign import firstOr :: forall a. a -> Array a -> a
foreign import logLine :: String -> Effect Unit
foreign import runCmdImpl :: String -> EffectFnAff String

runCmd :: String -> Aff String
runCmd cmd = fromEffectFnAff (runCmdImpl cmd)
```

```go
// src/Greet.go
package greet

import (
    "context"
    "fmt"
    "os/exec"
)

func Greet(name string) string { return "Hello from " + name }

func FirstOr[T any](fallback T, xs []T) T {
    if len(xs) == 0 { return fallback }
    return xs[0]
}

func LogLine(msg string) { fmt.Println(msg) } // gopurs wraps this as a lazy Effect automatically

func RunCmdImpl(ctx context.Context, cmd string) (string, error) {
    // Runs in a goroutine; if Aff cancels the fiber, ctx is canceled and the
    // running command is killed automatically (via its internal <-ctx.Done()).
    out, err := exec.CommandContext(ctx, cmd).Output()
    return string(out), err
}
```

Compare with the JavaScript FFI equivalent for the **exact same `src/Greet.purs`**:

```js
// src/Greet.js
import { execFile } from "node:child_process";

export const greet = name => "Hello from " + name;

export const firstOr = fallback => xs => xs.length === 0 ? fallback : xs[0];

export const logLine = msg => () => { console.log(msg); };

export const runCmdImpl = cmd => (onError, onSuccess) => {
    const ac = new AbortController();
    execFile(cmd, { signal: ac.signal }, (err, out) =>
        err ? onError(err) : onSuccess(out));
    return (_err, _onCancelErr, onCancelOk) => { ac.abort(); onCancelOk(); };
};
```

**How `gopurs` bridges the types automatically:**

- **Pure functions** stay unboxed and direct.
- **Polymorphic functions** (`forall a.`) map straight to **Go generics** (`[T any]`), with no `gopurs_runtime` import.
- **`Effect`** runs lazily with no `func()` thunk.
- **`EffectFnAff`** (lifted into `Aff` via `fromEffectFnAff`) runs in a **goroutine**, maps Go's `(T, error)` to `Aff`, and wires an optional leading **`context.Context`** directly into `Aff` cancellation.

**Built for multi-backend PureScript.** Because `Effect` and `EffectFnAff` are standard PureScript contracts, each backend maps them to its own native async and cancellation model: `() =>` thunks, callbacks, and a manual `AbortController` canceler in JS, versus goroutines and `context.Context` in Go.

Your `.go` and `.js` files can live side by side next to the exact same `.purs` module, and your `.go` file remains standard Go you can test with **`go test`**. See the [Go FFI guide](docs/ffi-idiomatic.md) and [Hello FFI](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-ffi/README.md).

## Guides

| I want to… | Read |
| --- | --- |
| Build my first app (zero-dep and with libraries) | [Quickstart](docs/quickstart.md) |
| Use PureScript libraries (`gopurs-*` ports & `extraPackages`) | [Libraries guide](docs/libraries.md) |
| Migrate an existing JS PureScript project | [Migration guide](docs/migration.md#from-a-javascript-project) |
| Call Go libraries from PureScript | [Go FFI guide](docs/ffi-idiomatic.md) |
| Browse runnable examples | [Hello World](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-world/README.md) · [Hello FFI](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/hello-ffi/README.md) · [Task list API](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/task-list-api/README.md) ([all](https://github.com/0x000000000000000000001/gopurs/blob/main/examples/README.md)) |
| Look up CLI flags, `--output`, `--watch`, `-o`, or env vars | [CLI reference](docs/cli.md) |
| Check limitations or diagnose an error | [Limitations](docs/limitations.md) · [Troubleshooting & FAQ](docs/troubleshooting.md) |
| Understand the compiler internals | [Architecture overview](docs/architecture-overview.md) · [All docs](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/README.md) |

## Editor and LSP

`gopurs` does not replace your editor's LSP. Keep using [`purescript-language-server`](https://github.com/nwolverson/purescript-language-server) (`purs ide`) or `purescript-analyzer` (`iris`) in VS Code, Cursor, Neovim, Emacs, Helix, or Zed.

- **Go-only FFI projects (no `.js` files):** set `"purescript.codegenTargets": ["corefn"]` in your editor's LSP settings (for example `.vscode/settings.json`). This stops `purs ide` from requiring `.js` FFI modules; `gopurs` ignores upstream non-TAST `corefn.json` files automatically so both tools coexist cleanly in `output/` (or pass `--output <dir>` to isolate generated Go and caches in a separate build directory).
- **Build loop while editing:** run `gopurs --dev --watch --main Main -o app` in a terminal, or wire `gopurs` directly as your LSP build command (`gopurs` emits `purs`-compatible `--json-errors` diagnostics):

```json
{
  "purescript.codegenTargets": ["corefn"],
  "purescript.buildCommand": "gopurs --dev --json-errors --main Main -o app"
}
```

## Development

```bash
git clone https://github.com/0x000000000000000000001/gopurs.git && cd gopurs
# git checkout <tag-or-commit>                      # Optional: pin a specific version
npm run build:native                                # Native binary (compiled to Rust via purust)
bash tools/build/bootstrap-selfhosted.sh --install  # Alternative self-hosted native Go (2-stage fixed point)
npm ci                                              # Or build the JS host (bin/gopurs.js)
npm run check:bench-guard                           # Verify compile-time, code-size, alloc & runtime guardrails
```

Contributions are very welcome (**AI-assisted contributions accepted**). See [bootstrap](docs/bootstrap.md), [contributing](CONTRIBUTING.md), [testing](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/testing.md#choose-a-targeted-check), [local library dev](docs/development.md#libraries), and [source manifest](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json).

## Credits and license

Built on [mu](https://github.com/0x000000000000000000001/mu) and [Arista's purescript-backend-optimizer](https://github.com/aristanetworks/purescript-backend-optimizer), inspired by [purescript-native](https://github.com/andyarvanitis/purescript-native) ([dev log](https://discourse.purescript.org/t/leveraging-a-blazing-fast-runtime-a-new-go-backend-for-purescript/5841)).

[MIT license](LICENSE) · [NOTICE](NOTICE) · [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) · [SECURITY.md](SECURITY.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

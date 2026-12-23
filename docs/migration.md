# Migration and compatibility

For an existing PureScript application, start with
[From a JavaScript project](#from-a-javascript-project). If the application
already uses gopurs and you are changing compiler versions, see
[Upgrading gopurs](#migrating-from-a-local-edge-build).

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@1.8.0`.
<!-- gopurs:source-version:end -->

## From a JavaScript project

Because `gopurs` embeds the [mu](https://github.com/0x000000000000000000001/mu) PureScript frontend, you do **not** need to
replace your upstream `purs` installation, install a Haskell fork, or install
[`iris`](https://github.com/purefunctor/purescript-iris). Keep upstream `purs` untouched for IDE/LSP ([`purescript-language-server`](https://github.com/nwolverson/purescript-language-server))
and JavaScript builds.

Migration has four steps:

1. Record the JavaScript output (or test transcript) as a reference.
2. Install the standalone `gopurs` binary.
3. Add Go library port overrides (`gopurs-*`) and companion `.go` files for your
   application's own foreign imports.
4. Build directly with `gopurs --main Main -o app` and compare against your
   reference output.

### 1. Record your JavaScript baseline

Start with a working Spago application. The following example uses package set
`77.10.1` and dependencies `prelude`, `effect`, `console`, `arrays`, and
`strings`. Its `src/Main.purs` is:

```purescript
module Main where

import Prelude
import Data.Array as Array
import Data.String.Common (joinWith, toUpper)
import Effect (Effect)
import Effect.Console (log)

foreign import prefix :: String -> String

main :: Effect Unit
main = do
  let names = Array.sort [ "beta", "alpha", "gamma" ]
  let loud = map toUpper names
  log $ prefix $ joinWith " / " loud
  log $ "entries=" <> show (Array.length names)
```

The existing `src/Main.js` supplies its JavaScript FFI:

```javascript
export const prefix = value => "report: " + value;
```

With your existing upstream PureScript toolchain, save the reference output:

```bash
spago build
node --input-type=module -e 'import { main } from "./output/Main/index.js"; main();' > expected.txt
```

`expected.txt` contains `report: ALPHA / BETA / GAMMA` followed by `entries=3`.
For a larger project, use your existing test suite as the baseline.

### 2. Install gopurs

Install the standalone native binary (only Go `1.27+` is needed alongside it):

<!-- gopurs:install:start -->
```bash
curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | GOPURS_VERSION=1.8.0 sh
gopurs --version
```
<!-- gopurs:install:end -->

### 3. Configure the Go library ports

Add `extraPackages` overrides for libraries whose JavaScript FFI your
application reaches inside the `workspace` section of `spago.yaml` (see the
[Libraries guide](libraries.md) for all 52 pinned ports and a copy-pasteable
`extraPackages` block):

<!-- gopurs:libraries:start -->
These revisions come from the [source manifest for `v1.8.0`](https://github.com/0x000000000000000000001/gopurs/blob/v1.8.0/bootstrap-sources.json).

```yaml
  extraPackages:
    prelude:
      git: https://github.com/0x000000000000000000001/gopurs-prelude.git
      ref: 0e1a4c232ab4640f0ba004dc6026daa9ebaee4e0
    console:
      git: https://github.com/0x000000000000000000001/gopurs-console.git
      ref: 11a83f655258911dc2df6af6df1b7eaf3c64f883
    arrays:
      git: https://github.com/0x000000000000000000001/gopurs-arrays.git
      ref: 720a909dcd1b1fd4eb66006f45cc9bb499637ff4
    strings:
      git: https://github.com/0x000000000000000000001/gopurs-strings.git
      ref: a6b50760b7f03eda6e566fbff5cd823eeb9f9c8f
```
<!-- gopurs:libraries:end -->

Then refresh your `.spago/` cache and `spago.lock` once:

```bash
spago fetch
```

Configure overrides at the workspace level and include transitive dependencies
whose FFI is reachable (for example, sorting strings calls `prelude`'s
`ordStringImpl`). You do **not** need to guess which ports are missing: when
you compile with `--main Main`, `gopurs` validates reachability upfront and
reports every missing Go FFI binding with its module, symbol, and expected
`.go` path.

Pure PureScript libraries (those with no `foreign import`s, or whose foreign
imports are never reached) work directly from the PureScript Registry with no
override required.

### 4. Port the application's foreign functions

Save the Go implementation of `prefix` right beside `src/Main.purs` as
`src/Main.go`:

```go
package main

func Prefix(value string) string {
	return "report: " + value
}
```

Keep `src/Main.js` beside `src/Main.go` if you want to keep targeting JavaScript
as well: `gopurs` reads `.go`, while upstream `purs` reads `.js`.

When porting other `.js` foreign modules, **flatten curried parameters** and
**drop the trailing `() =>` effect thunk**. `gopurs` generates the lazy and
async bridges from the PureScript signature:

| PureScript import | Typical `.js` FFI | Idiomatic `.go` FFI |
| --- | --- | --- |
| `Int -> Int -> Int` | `a => b => a + b` | `func Add(a, b int64) int64` |
| `String -> Int -> Effect String` | `tag => n => () => ...` | `func Format(tag string, n int64) string` |
| `String -> EffectFnAff String` | `url => (onErr, onOk) => { ... return canceler; }` | `func Fetch(ctx context.Context, url string) (string, error)` |

See the [Go FFI guide](ffi-idiomatic.md) for signatures, `Effect`, `EffectFnAff`,
cancellation, structs, callbacks, and error handling.

### 5. Compile with gopurs and compare

Compile directly from `.purs` to a native Go executable and compare against the
JavaScript baseline. `gopurs` ignores upstream non-TAST `output/*/corefn.json`
files automatically so it coexists cleanly with `spago build` / `purs ide` in
`output/` (or pass `--output build-go` to keep generated Go and caches in a
separate directory):

```bash
gopurs --main Main -o app
./app > actual.txt
diff -u expected.txt actual.txt
```

`gopurs` automatically:

1. Reads `spago.lock` and `spago.yaml` to discover all workspace and dependency
   `.purs` sources.
2. Compiles them in memory via its embedded `mu` frontend.
3. Reads any `go-dependencies.json` manifests from reachable Go library ports
   (such as `regexp2` for `gopurs-strings`) and populates `output/go.mod` /
   `output/go.sum` automatically.
4. Optimizes with PBO, emits typed Go packages under `output/`, and runs
   `go build` to produce `./app`.

An empty `diff` confirms identical behavior. For fast iteration going forward:

```bash
gopurs --dev --watch --main Main -o app
```

### Curried record-helper signatures

For a polymorphic record helper that copies or forwards map entries, declare
the Go arguments together. The current validator can reject a curried Go
function whose eventual result is an open-row record, reporting an unsupported
record-to-struct conversion. For example, replace:

```go
func MergeImpl(left map[string]any) func(map[string]any) map[string]any
```

with:

```go
func MergeImpl(left map[string]any, right map[string]any) map[string]any
```

Keep the PureScript declaration and the map-copy behavior unchanged. Map
entries in this polymorphic helper remain opaque values; this is not a general
conversion of open records into Go structs.

## Current baseline

The `1.x` public beta defines the public compatibility contract. See
[publication-scope.md](publication-scope.md) for compatibility commitments and
supported platforms.

## Version policy

- Patch releases (`1.y.z`) do not intentionally break documented CLI behavior,
  exit status, error prefix, or documented entry points.
- Minor releases (`1.y.0`) may refine generated layout, internal caches, FFI
  internals, experimental flags, and defaults.
- The version source is `package.json` (also reported by `gopurs --version`);
  [`CHANGELOG.md`](../CHANGELOG.md) records user-visible changes.

## Migrating from a local edge build

When upgrading `gopurs` between versions or moving from a local checkout to a
release tag:

1. Install the target `gopurs` version (`gopurs --version`).
2. Align any `gopurs-*` library pins with that release's
   [`bootstrap-sources.json`](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json).
3. Run `gopurs --force --main <Module> -o app` (or remove `output/.gopurs-cache`
   and `output/.mu-cache` for a completely clean rebuild while keeping any
   custom `output/go.mod` / `output/go.sum`).

If you use the optional `--from-corefn` external-frontend path, also ensure
your external `tcorefn` producer matches the release and regenerate
`output/*/corefn.json` cleanly before invoking `gopurs --from-corefn`.

## Generated output

Treat generated Go under `output/` as a build artifact:

- Do not edit it by hand; regenerate it.
- Do not rely on exact filenames, identifiers, or package partitioning beyond
  the documented entry points (`output/main/main.go` and
  `output/<Module>/main/main.go`).
- Keep `output/go.mod` and `output/go.sum` under the normal Go workflow when
  adding custom application Go dependencies; `gopurs` preserves existing
  requirements, replacements, and `go.sum` entries.

## Library ports

The `gopurs-*` libraries are separate packages. A compiler release does not
automatically replace JavaScript FFI in stock PureScript libraries. Use the
library revisions listed in the [Libraries guide](libraries.md) and the
release's `bootstrap-sources.json`. With `--main`, `gopurs` reports missing Go
FFI upfront before publishing output; always run your application's tests to
exercise FFI behavior.

## Toolchain pins

Record these when reporting a bug or reproducing a build:

- `gopurs --version` (and source commit if built from source);
- `go version`;
- `spago.lock` / `gopurs-*` library revisions;
- any non-default `GOPURS_*` environment variables.

## Removing experimental settings

`gopurs` accepts experimental daemon, resident, Rust, and profiling settings.
They are not required for ordinary builds. When upgrading:

- unset `GOPURS_DAEMON`, `GOPURS_RESIDENT`, and related variables (use
  `--watch` instead);
- prefer the default `release` profile for production and `--dev` for local
  iteration;
- remove stale `.gopurs-daemon` directories if present.

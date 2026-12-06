# 👋 Hello World (pure PureScript, no custom FFI)

**One PureScript module. Zero custom Go files. Native Go executable.**

This minimal example prints a greeting and computes `2 + 2` in pure PureScript
using only the standard `prelude`, `effect` and `console` library ports, with no
application `.go` FFI code required.

Want to call your own Go functions from PureScript? See
[Hello FFI](../hello-ffi/README.md).

## Build and run

The checked-in [output/](output/) is a complete Go project generated from this
example with the release profile (with zero external Go dependencies). Build and
run it with Go alone, from the gopurs repository root:

```sh
cd examples/hello-world
mkdir -p .build
(cd output && go build -mod=readonly -o ../.build/hello-world ./main)
./.build/hello-world
```

```text
Hello from gopurs
2 + 2 = 4
```

To recompile directly from PureScript with the standalone `gopurs` binary (no
Node.js, `purs` fork, or Spago needed, assuming `gopurs-prelude`,
`gopurs-effect`, and `gopurs-console` are cloned next to `gopurs`):

```sh
cd examples/hello-world
gopurs \
  --sources "src/**/*.purs" \
  --sources "../../../gopurs-prelude/src/**/*.purs" \
  --sources "../../../gopurs-effect/src/**/*.purs" \
  --sources "../../../gopurs-console/src/**/*.purs" \
  --main Main -o .build/hello-world
./.build/hello-world
```

To run the repository's isolated snapshot-refresh and verification script
(requires Node.js and sibling library ports):

```sh
cd examples/hello-world
node tools/build.mjs
./.build/hello-world
```

## Read the code

Everything lives in [src/Main.purs](src/Main.purs):

```purescript
module Main where

import Prelude

import Effect (Effect)
import Effect.Console (log)

plus :: Int -> Int -> Int
plus a b = a + b

main :: Effect Unit
main = do
  log "Hello from gopurs"
  log ("2 + 2 = " <> show (plus 2 2))
```

### Follow the generated Go

Compare [src/Main.purs](src/Main.purs) with [output/purescript/Main.go](output/purescript/Main.go):

- `plus` compiles to an unboxed `func Call_Main_plus(a_0 int64, b_1 int64) int64`.
- In release mode, `plus 2 2` is constant-folded directly to `int64(4)` inside `Get_Main_main`.
- [output/main/main.go](output/main/main.go) invokes `purescript.Get_Main_main()`.
- [output/go.mod](output/go.mod) has no third-party Go dependencies.

If you also want to test a minimal project without `console`, see the
[quickstart's minimal check](../../docs/quickstart.md#minimal-check-without-ffi).

## Verify

From this example directory:

```sh
node tools/build.mjs --race
node --test test/hello.test.mjs
```

Use `node tools/build.mjs --dev --race` for the development profile, or
`GOPURS_JS=0 node tools/build.mjs` to exercise a freshly rebuilt native compiler
host.

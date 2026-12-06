# 🔌 Hello FFI (PureScript + ordinary Go FFI)

**PureScript calls ordinary Go functions — no runtime imports, no `console` port needed.**

This minimal example prints the same output as [Hello World](../hello-world/README.md)
(`Hello from gopurs` and `2 + 2 = 4`), but implements string formatting, `2 + 2`
addition and `fmt.Println` directly in Go using [gopurs's ordinary Go FFI](../../docs/ffi-idiomatic.md).

## Build and run

The checked-in [output/](output/) is a complete Go project generated from this
example with the release profile (with zero external Go dependencies). Build and
run it with Go alone, from the gopurs repository root:

```sh
cd examples/hello-ffi
mkdir -p .build
(cd output && go build -mod=readonly -o ../.build/hello-ffi ./main)
./.build/hello-ffi
```

```text
Hello from gopurs
2 + 2 = 4
```

To recompile directly from PureScript with the standalone `gopurs` binary (no
Node.js, `purs` fork, or Spago needed — assuming `gopurs-prelude` and
`gopurs-effect` are cloned next to `gopurs`):

```sh
cd examples/hello-ffi
gopurs \
  --sources "src/**/*.purs" \
  --sources "../../../gopurs-prelude/src/**/*.purs" \
  --sources "../../../gopurs-effect/src/**/*.purs" \
  --main Main -o .build/hello-ffi
./.build/hello-ffi
```

To run the repository's isolated snapshot-refresh and verification script
(requires Node.js and sibling library ports):

```sh
cd examples/hello-ffi
node tools/build.mjs
./.build/hello-ffi
```

## Read the code

Declare the foreign functions in [src/Main.purs](src/Main.purs):

```purescript
module Main where

import Prelude

import Effect (Effect)

foreign import greet :: String -> String
foreign import addInts :: Int -> Int -> Int
foreign import printLine :: String -> Effect Unit

main :: Effect Unit
main = do
  printLine (greet "gopurs")
  printLine ("2 + 2 = " <> show (addInts 2 2))
```

Write their ordinary Go implementations beside it in [src/Main.go](src/Main.go)
(capitalizing each foreign name, with no `gopurs_runtime` import):

```go
package helloffi

import "fmt"

func Greet(name string) string {
	return "Hello from " + name
}

func AddInts(a, b int64) int64 {
	return a + b
}

func PrintLine(message string) {
	fmt.Println(message)
}
```

| PureScript import | Go implementation | Behavior |
| --- | --- | --- |
| `greet :: String -> String` | `func Greet(name string) string` | Pure function |
| `addInts :: Int -> Int -> Int` | `func AddInts(a, b int64) int64` | Pure arithmetic (`2 + 2`) |
| `printLine :: String -> Effect Unit` | `func PrintLine(message string)` | Runs when the `Effect` executes |

[src/Main.js](src/Main.js) is kept as an optional companion JavaScript foreign
module (for JS builds or default `purs ide` without
`"purescript.codegenTargets": ["corefn"]`; `gopurs` itself does not need `.js`
files). [src/Main_test.go](src/Main_test.go) tests the Go functions directly
with standard `go test`.

### Follow the generated Go

Compare [src/Main.purs](src/Main.purs) and [src/Main.go](src/Main.go) with the
generated files:

- [output/purescript/Main.go](output/purescript/Main.go) calls `Main_Greet("gopurs")` and `Main_AddInts(int64(2), int64(2))` directly without boxing.
- [output/purescript/Main_ffi.go](output/purescript/Main_ffi.go) keeps the handwritten Go functions and adds the generated FFI adapters.
- [output/main/main.go](output/main/main.go) invokes `purescript.Get_Main_main()`.

## Verify

From this example directory:

```sh
node tools/build.mjs --race
node --test test/hello-ffi.test.mjs
go test -race -count=1 ./src
```

Use `node tools/build.mjs --dev --race` for the development profile, or
`GOPURS_JS=0 node tools/build.mjs` to exercise a freshly rebuilt native compiler
host.

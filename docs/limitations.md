# Known limitations

Check these limits before choosing gopurs for an application. While gopurs is
now a standalone, autonomous PureScript-to-Go compiler (embedding the
[mu](https://github.com/0x000000000000000000001/mu) frontend,
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer),
and Go codegen in one binary with only Go required), targeting
Go still differs from targeting JavaScript in FFI, library coverage, and
platform support.

gopurs is currently in public beta (`1.x`). Its compatibility policy is in
[publication-scope.md](publication-scope.md).

## Go target vs JavaScript target

- gopurs compiles PureScript to Go, not JavaScript. Existing JavaScript FFI
  modules (`.js`) are not executed or reused on Go.
- gopurs reads `spago.yaml` and `spago.lock` directly, but does not itself
  fetch PureScript Registry packages over the network. Use local `path:`
  overrides for pure standalone builds, or run `spago fetch` once when pulling
  packages from the PureScript Registry.
- Upstream `purs` is not needed to compile with gopurs, and remains untouched
  for IDE/LSP tooling (`purescript-language-server`). In `--from-corefn` mode,
  stock `purs` output is still rejected because it omits `typeTable`,
  `dataDecls`, and `classDecls`.

## FFI and library coverage

- Foreign declarations that are not implemented by compiler intrinsics need
  Go bindings (`.go` companion files or `--ffi` directories). With `--main`,
  gopurs rejects reachable missing bindings before publishing output.
- Batch generation without `--main` and dynamic calls inside native Go FFI
  can still reach runtime stubs that fail with `FFI not implemented: <name>`.
  Always compile applications with `--main` and test their foreign calls; see
  [troubleshooting](troubleshooting.md).
- The `gopurs-*` library ports are separate distributions. Their versions and
  licenses are not implied by the compiler version.
- The FFI parser supports the documented ordinary Go signatures (see
  [Go FFI guide](ffi-idiomatic.md)), not arbitrary JavaScript FFI shapes.
- A curried Go implementation returning an open-row record through
  `map[string]any` can be rejected by the structured-result validator. Declare
  its arguments together in one Go function; see the
  [migration note](migration.md#curried-record-helper-signatures). This limit
  does not make open rows convertible to arbitrary Go structs.
- `--ffi` paths containing spaces are not supported by the shared argument
  parser.

### Planned Go FFI extensions

Two ergonomics improvements are currently outside the supported FFI surface:

- **`//go:embed` in FFI `.go` files:** embedded assets beside `.purs` modules
  are not yet copied, isolated per module, or tracked as incremental build-cache
  inputs.
- **Function fields (`func(...)`) inside Go structs mapped to closed records:**
  `Gopurs.FfiBridge.Structured` does not yet bridge callback-typed struct fields
  (such as handler records `{ onOpen, onMessage }`) directly into Go structs.

## Generated code and representation

- Native representations coexist with a tagged `Value` runtime. General
  unboxing, complete specialization, and optimal representation for every type
  are not promised.
- Generated identifiers, file layout beyond the documented entry points, Go
  package partitioning, and import layout can change in a minor release.
- The `gopurs_runtime` API and the FFI calling conventions (ABI) are internal
  interfaces used by generated code. They are not a public library API.
- `--dev` deliberately trades runtime performance for faster builds and is not
  the production profile.

## Platform and toolchain limits

- Supported Tier 1 targets are `linux/arm64`, `linux/amd64`, and
  `darwin/arm64` (Apple Silicon).
- Intel Macs (`darwin/amd64`), Windows, and 32-bit targets are outside the
  supported host matrix.
- **Go `1.27.0+`** is the supported reference toolchain for compiling generated
  Go applications. Older Go toolchains are not validated.
- Node.js `24.8.0` is **not** required for the standalone native binary; it is
  only required if you explicitly choose the optional npm JavaScript host
  (`bin/gopurs.js`) or run the Node-based compiler test suites.

## Experimental modes

The following are not production compatibility contracts:

- daemon/resident modes (`GOPURS_DAEMON`, `GOPURS_RESIDENT`); use `--watch`
  instead;
- incremental cache formats (`output/.mu-cache`, `output/.gopurs-cache`) and
  package overlays;
- allocation profiling (`GOPURS_ALLOC_PROFILE`);
- `--bundle`, which the shared argument parser recognizes but ignores.

## Performance

- Published timings are measurements of a specific corpus, host, and protocol,
  not guarantees.
- Results vary with cache state, worker limits, memory limits, and toolchain.
- See the [benchmark protocol](benchmark-protocol.md) and
  [altbak.pub](https://github.com/0x000000000000000000001/altbak.pub#go) for
  methodology and official baselines.

## Support

- Only the latest minor line receives fixes; there is no LTS branch during the
  public beta.
- While in beta, non-core surfaces and internal formats may still evolve across
  minor releases; see [publication-scope.md](publication-scope.md).

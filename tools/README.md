# Tools

The scripts in this directory build, test, measure and release gopurs. They are
plain Node ESM unless noted. `*.test.mjs` files stay at the top level so that
`node --test tools/*.test.mjs` remains the canonical test entry point.

For commands to run, start with the [testing guide](../docs/testing.md),
[compiler bootstrap](../docs/bootstrap.md) or
[release quickstart](../docs/release-quickstart.md). Use this catalog to find
the scripts behind those procedures and the helpers to reuse when changing them.

## Shared helpers

| Script | Purpose |
| --- | --- |
| `lib/process.mjs` | child processes, process groups, signals and logs |
| `lib/fs.mjs` | JSON reads, atomic JSON writes and directory creation |
| `lib/repo.mjs` | repository-root discovery |
| `lib/cli.mjs` | usage and failure output |
| `lib/log.mjs` | step and info output |
| `lib/go.mjs` | temporary Go modules, files and commands for tests |
| `codegen-metadata.mjs` | TAST metadata fixtures shared by codegen tests |

## Test harness

| Script | Purpose |
| --- | --- |
| `test-runner.mjs` | fixture runner behind `bin/test` |
| `test-snapshots.mjs` | snapshot comparison and update |
| `test-selection.mjs` | fixture selection and exclusions |
| `test-compiler.mjs`, `test-go.mjs`, `test-process.mjs` | compilation, Go build and process phases |
| `test-campaign.mjs` | long multi-fixture campaigns |
| `test-workspace.mjs` | fixture workspaces and module copies |
| `test-native-pbo.mjs` | manual native-PBO differential campaign |
| `modtest-runner.mjs` | library-module runner behind `bin/modtest` |
| `*.test.mjs` | unit and contract tests (`node --test tools/*.test.mjs`) |

## CI helpers

| Script | Purpose |
| --- | --- |
| `ci/fixture-environment.mjs` | export and import the CI fixture environment |
| `ci/gates.mjs` | single source for the quick release-quality test list |
| `ci/policy.mjs` | select the CI scope |
| `ci/receipt.mjs` | validate qualification receipts |
| `ci/release-draft.mjs` | prepare GitHub release drafts |
| `ci/release-finalized.mjs` | finalize a release |
| `ci/release-inputs.mjs` | verify release inputs and provenance |
| `ci/release-recovery.mjs` | verify the restricted RC20 recovery inputs and retained qualification artifacts |

## Build and bootstrap

| Script | Purpose |
| --- | --- |
| `build/build-native.mjs` | build the Go-hosted compiler |
| `build/build-rust.mjs` | build the Rust-hosted compiler |
| `build/build-ffi.mjs` | rebuild the FFI parser WASM |
| `build/embed-runtime.mjs` | embed `runtime/runtime.go` into the three hosts |
| `build/prepare-native-output.mjs`, `build/native-workspace.mjs` | prepare a native test workspace |
| `setup-libraries.mjs` | fetch and pin the sibling Go library checkouts |
| `library-go-dependencies.mjs` | collect and link Go dependencies declared by pinned libraries |
| `go-packages.mjs` | package-layout experiments and transport |

## Cache and storage

| Path | Purpose |
| --- | --- |
| `build-cache.mjs` | driver for the native build-cache helper |
| `cache-context-runtime.mjs` | audited runtime-variant catalog for cache-context tests |
| `cache-source-variants.mjs` | source-edit variants for cache tests |
| `build-cache/` | Go storage protocol, sessions and overlays |
| `c1c/` | package partition and rewrite helpers |
| `build-cache-fixtures/` | protocol fixtures |
| `driver-*.test.mjs`, `cache-*.test.mjs` | cache contracts |

## FFI

| Path | Purpose |
| --- | --- |
| `ffi-gen/` | Go parser for foreign declarations |
| `ffi-runner.mjs` | WASM/JS runner for the parser |
| `ffi_gen.wasm`, `wasm_exec.js` | generated parser artefact and its runtime |
| `native-ffi/` | native FFI workspace |

## Measurement and release

| Script | Purpose |
| --- | --- |
| `preparation-source-variants.mjs`, `preparation-transition-oracles.mjs` | preparation contract helpers used by tests |
| `build/pgo.mjs` | profile-guided optimization for the Rust host |
| `release/release-prepare.mjs` | package existing compiler artifacts and record their inputs |
| `release/release-smoke.mjs` | install the prepared package and execute a fresh application |
| `release/release-quality.mjs` | run the qualification checks and retain their reports |
| `release/official-compiler.mjs` | select the stock frontend for the release JavaScript oracle without using PATH |
| `release/release-benchmark.mjs` | release benchmark campaign |
| `release/release-quality-modules.mjs` | module inventory and evidence |
| `release/release-quality-report.mjs` | quality report merge and identity |
| `release/release-quality-resources.mjs` | fixture batches, waves and Go cache |
| `release/release-npm-provenance.mjs` | npm provenance generation and verification |
| `release/release-sbom.mjs` | deterministic SBOM serial numbers |
| `check-package.mjs`, `bootstrap-checksums.mjs` | package contents and artefact checks |
| `gen-readme-charts.mjs` | generate README performance SVG charts from `altbak.pub` tables |

## Guardrails

`check-docs.mjs` verifies relative links, packaged files and module-map coverage.
Before building a fresh checkout, use `node tools/check-docs.mjs --source-only`:
it defers only the generated `bin/gopurs.js` package check. Links, module coverage
and all packaged source files remain checked. Run the default command after the
build to check the complete package surface.

`sync-docs.mjs` generates the marked version and dependency blocks in the user
guides from `package.json` and `bootstrap-sources.json`. `npm run docs:sync`
updates them; `npm run docs:check` checks them without writing. The `npm version`
hook updates and stages these documents before npm creates its version commit.
CI checks the real documentation before choosing its build scope, and release
packaging rejects stale blocks. Historical results remain outside generation.

`check-output-identity.mjs` compares two output trees, or a tree against a
manifest, without parsing the generated Go:

```bash
node tools/check-output-identity.mjs diff <baseline-output> <current-output>
node tools/check-output-identity.mjs snapshot <output> <manifest.json>
node tools/check-output-identity.mjs compare <output> <manifest.json>
```

Use it to check that a rename or move preserves generated files.

## Generated versus handwritten files

| File | Origin |
| --- | --- |
| `bin/gopurs.js` | Spago/esbuild bundle, generated by `npm run build` |
| `src/Gopurs/Runtime/Source.{js,go,rs}` | generated by `build/embed-runtime.mjs` from `runtime/runtime.go` |
| `tools/ffi_gen.wasm` | generated by `build/build-ffi.mjs` from `tools/ffi-gen` |
| `tools/wasm_exec.js` | vendored Go WASM runtime |
| `src/Gopurs/*.{js,go,rs}` (except Runtime) | handwritten FFI, one per `.purs` module |
| `tests/passing-snapshots*/*.go` | generated golden output |

Handwritten FFI must stay in sync with the `foreign import` declarations of its
`.purs` module. Apart from the runtime companions listed above, the `.js`, `.go`
and `.rs` host implementations are maintained manually; they are not generated
from PureScript.

## Conventions

- Resolve the repository root from `import.meta.url`, not from `process.cwd()`.
- Keep test files flat; put helpers in subdirectories.
- Do not write outside a temporary directory in tests; clean up with
  `t.after(...)`.
- A script that changes compiler behaviour needs a matching fixture or contract
  test; a script that only moves files needs the identity check.
- Run `npm run format` after editing a non-test tool; `npm run format:check`
  verifies the result. Tests stay outside the formatter scope.

# Tools

The scripts in this directory build, test, measure and release gopurs. They are
plain Node ESM unless noted. Unit, contract and end-to-end tests live under
`tools/tests/` grouped by domain (`cli/`, `cache/`, `ffi/`, `runtime/`,
`codegen/`, `opt/`, `harness/`), so `node --test tools/tests/**/*.test.mjs` is
the canonical test entry point.

For commands to run, start with the [testing guide](../docs/testing.md),
[compiler bootstrap](../docs/bootstrap.md) or
[release quickstart](../docs/release-quickstart.md). Use this catalog to find
the scripts behind those procedures and the helpers to reuse when changing them.

## Shared helpers

| Script                          | Purpose                                                             |
| ------------------------------- | ------------------------------------------------------------------- |
| `lib/process.mjs`               | child processes, process groups, signals and logs                   |
| `lib/fs.mjs`                    | JSON reads, atomic JSON writes and directory creation               |
| `lib/repo.mjs`                  | repository-root discovery                                           |
| `lib/cli.mjs`                   | usage and failure output                                            |
| `lib/log.mjs`                   | step and info output                                                |
| `lib/go.mjs`                    | temporary Go modules, files and commands for tests                  |
| `lib/runtime-source.mjs`        | canonical deterministic assembly of modular `runtime/*.go` sources  |
| `harness/codegen-metadata.mjs`  | TAST metadata fixtures shared by codegen tests                      |
| `harness/go-source-inspect.mjs` | Go function slicing and emitted-worker inspection helpers for tests |

## Test harness

| Script                                                                         | Purpose                                                                                                               |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------- |
| `harness/test-runner.mjs`                                                      | fixture runner behind `bin/test`                                                                                      |
| `harness/test-snapshots.mjs`                                                   | snapshot comparison and update                                                                                        |
| `harness/test-selection.mjs`                                                   | fixture selection and exclusions                                                                                      |
| `harness/test-compiler.mjs`, `harness/test-go.mjs`, `harness/test-process.mjs` | compilation, Go build and process phases                                                                              |
| `harness/test-campaign.mjs`                                                    | long multi-fixture campaigns                                                                                          |
| `harness/test-workspace.mjs`                                                   | fixture workspaces and module copies                                                                                  |
| `harness/test-mu.mjs`                                                          | embedded `mu` typed CoreFn emission and stock `purs` JS-oracle helper for tests                                       |
| `harness/modtest-runner.mjs`                                                   | library-module runner behind `bin/modtest`                                                                            |
| `tests/**/*.test.mjs`                                                          | unit, contract and e2e tests grouped by domain (`cli/`, `cache/`, `ffi/`, `runtime/`, `codegen/`, `opt/`, `harness/`) |

## CI helpers

| Script                       | Purpose                                                                         |
| ---------------------------- | ------------------------------------------------------------------------------- |
| `ci/benchmark-guard.mjs`     | run the `polypurs` compile-time, code-size, allocation and runtime CI guardrail |
| `ci/fixture-environment.mjs` | export and import the CI fixture environment                                    |
| `ci/gates.mjs`               | single source for the quick release-quality test list                           |
| `ci/policy.mjs`              | select the CI scope                                                             |
| `ci/private-corpus-gate.mjs` | dispatch, await or verify the confidential private-corpus commit status gate    |
| `ci/receipt.mjs`             | validate qualification receipts                                                 |
| `ci/release-draft.mjs`       | prepare GitHub release drafts                                                   |
| `ci/release-finalized.mjs`   | finalize a release                                                              |
| `ci/release-inputs.mjs`      | verify release inputs and provenance                                            |

## Build and bootstrap

| Script                                                          | Purpose                                                                            |
| --------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `build/bootstrap-selfhosted.sh`                                 | pure-Go 2-stage fixed-point self-hosted bootstrap (`mu + PBO + gopurs`)            |
| `build/build-native.mjs`                                        | build the Go-hosted native compiler                                                |
| `build/build-native-rust.sh`                                    | build the Rust-hosted native compiler linked with Go `c-archive` helpers           |
| `build/build-ffi.mjs`                                           | rebuild the FFI parser WASM                                                        |
| `build/embed-runtime.mjs`                                       | assemble and embed `runtime/*.go` into the Go and JS hosts                         |
| `build/emit-go-probe-output.mjs`                                | emit compiler CoreFn/Go probe output for Rust-hosted bootstrap checks              |
| `build/prepare-go-carchive.mjs`                                 | build `libgopurs_go_helpers.a` (`-buildmode=c-archive`) for the Rust-hosted binary |
| `build/prepare-native-output.mjs`, `build/native-workspace.mjs` | prepare a native test workspace                                                    |
| `build/setup-libraries.mjs`                                     | fetch and pin the sibling Go library checkouts                                     |
| `build/setup-rust-bootstrap.mjs`                                | fetch and pin `purust` and `purust-*` libraries for Rust-hosted bootstrap          |
| `library-go-dependencies.mjs`                                   | collect and link Go dependencies declared by pinned libraries                      |
| `go-packages.mjs`                                               | package-layout experiments and transport                                           |

## Cache and storage

| Path                                | Purpose                                                                            |
| ----------------------------------- | ---------------------------------------------------------------------------------- |
| `build-cache.mjs`                   | driver for the native build-cache helper                                           |
| `harness/cache-source-variants.mjs` | source-edit variants for cache tests                                               |
| `build-cache/`                      | Go storage protocol, sessions and overlays                                         |
| `c1c/`                              | package partition and rewrite helpers                                              |
| `build-cache-fixtures/`             | protocol fixtures                                                                  |
| `tests/cache-fuzz.mjs`              | seeded randomized incremental cache invalidation fuzzer (SHA-256 + runtime parity) |
| `tests/cache/*.test.mjs`            | cache, preparation and persistence contracts                                       |

## FFI

| Path                           | Purpose                                   |
| ------------------------------ | ----------------------------------------- |
| `ffi-gen/`                     | Go parser for foreign declarations        |
| `ffi-runner.mjs`               | WASM/JS runner for the parser             |
| `ffi_gen.wasm`, `wasm_exec.js` | generated parser artefact and its runtime |
| `tests/ffi/native-ffi/`        | native FFI test probes                    |

## Measurement and release

| Script                                                                                  | Purpose                                                                               |
| --------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `harness/preparation-source-variants.mjs`, `harness/preparation-transition-oracles.mjs` | preparation contract helpers used by tests                                            |
| `release/release-flow.mjs`                                                              | interactive-start, unattended overnight release CLI (`npm run release`)               |
| `release/release-version.mjs`                                                           | SemVer parsing/bumping, source pin extraction and changelog rendering                 |
| `release/release-plan.mjs`                                                              | release CLI argument parsing, resume planning and CI hang/failure detection           |
| `release/release-github.mjs`                                                            | Git/`gh` wrappers, release state snapshots, prerequisite checks and workflow watching |
| `release/release-prepare.mjs`                                                           | package existing compiler artifacts and record their inputs                           |
| `release/release-smoke.mjs`                                                             | install the prepared package and execute a fresh application                          |
| `release/release-quality.mjs`                                                           | run the qualification checks and retain their reports                                 |
| `release/official-compiler.mjs`                                                         | select the stock frontend for the release JavaScript oracle without using PATH        |
| `release/release-benchmark.mjs`                                                         | release benchmark campaign                                                            |
| `release/release-quality-modules.mjs`                                                   | module inventory and evidence                                                         |
| `release/release-quality-report.mjs`                                                    | quality report merge and identity                                                     |
| `release/release-quality-resources.mjs`                                                 | fixture batches, waves and Go cache                                                   |
| `release/release-npm-provenance.mjs`                                                    | npm provenance generation and verification                                            |
| `release/release-sbom.mjs`                                                              | deterministic SBOM serial numbers                                                     |
| `checks/check-package.mjs`, `checks/bootstrap-checksums.mjs`                            | package contents and artefact checks                                                  |
| `checks/check-conventions.mjs`                                                          | maintainability, size-ceiling, FFI parity, and layer-boundary conventions check       |
| `checks/gen-readme-charts.mjs`                                                          | generate README performance SVG charts from `polypurs` tables                         |

## Guardrails

`checks/check-docs.mjs` verifies relative links, packaged files and module-map coverage.
Before building a fresh checkout, use `node tools/checks/check-docs.mjs --source-only`:
it defers only the generated `bin/gopurs.js` package check. Links, module coverage
and all packaged source files remain checked. Run the default command after the
build to check the complete package surface.

`checks/sync-docs.mjs` generates the marked version and dependency blocks in the user
guides from `package.json` and `bootstrap-sources.json`. `npm run docs:sync`
updates them; `npm run docs:check` checks them without writing. The `npm version`
hook updates and stages these documents before npm creates its version commit.
CI checks the real documentation before choosing its build scope, and release
packaging rejects stale blocks. Historical results remain outside generation.

`checks/check-output-identity.mjs` compares two output trees, or a tree against a
manifest, without parsing the generated Go:

```bash
node tools/checks/check-output-identity.mjs diff <baseline-output> <current-output>
node tools/checks/check-output-identity.mjs snapshot <output> <manifest.json>
node tools/checks/check-output-identity.mjs compare <output> <manifest.json>
```

Use it to check that a rename or move preserves generated files.

## Generated versus handwritten files

| File                                          | Origin                                                     |
| --------------------------------------------- | ---------------------------------------------------------- |
| `bin/gopurs.js`                               | Spago/esbuild bundle, generated by `npm run build`         |
| `src/Gopurs/Runtime/Source.{js,go}`           | generated by `build/embed-runtime.mjs` from `runtime/*.go` |
| `tools/ffi_gen.wasm`                          | generated by `build/build-ffi.mjs` from `tools/ffi-gen`    |
| `tools/wasm_exec.js`                          | vendored Go WASM runtime                                   |
| `src/Gopurs/**/*.{js,go}` (except `Runtime/`) | handwritten FFI, one per `.purs` module                    |
| `tests/passing-snapshots*/*.go`               | generated golden output                                    |

Handwritten FFI must stay in sync with the `foreign import` declarations of its
`.purs` module. Apart from the runtime companions listed above, the `.js` and
`.go` host implementations are maintained manually; they are not generated from
PureScript.

## Conventions

- Resolve the repository root from `import.meta.url`, not from `process.cwd()`.
- Keep unit/contract/e2e tests in `tools/tests/`; put reusable helpers in `tools/lib/` or `tools/harness/`.
- Do not write outside a temporary directory in tests; clean up with
  `t.after(...)`.
- A script that changes compiler behaviour needs a matching fixture or contract
  test; a script that only moves files needs the identity check.
- Run `npm run format` after editing any tool or test script; `npm run format:check`
  verifies the result across `tools/` including `tools/tests/**/*.test.mjs`.

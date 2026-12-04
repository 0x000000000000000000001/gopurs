# Publication scope and compatibility policy

This page defines which interfaces, platforms and toolchains a release promises
to support. For installation, follow the [quickstart](quickstart.md). For a
practical overview of compatibility gaps, read the [known limitations](limitations.md).

The [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md) records the checks actually performed.
The [release procedure](release.md) defines the checks required for publication.

## Release identity

<!-- gopurs:identity:start -->
| Item | Source of truth |
| --- | --- |
| Package | `gopurs` |
| Documentation target | `1.0.0-rc.1`, the version in this checkout |
| Published release | [Latest GitHub release](https://github.com/0x000000000000000000001/gopurs/releases/latest) |
| npm channels | [Current registry state](https://www.npmjs.com/package/gopurs?activeTab=versions) |
| Source version | [`package.json`](../package.json) |
| Versioning | [Semantic Versioning 2.0.0](https://semver.org/) |
| Version tag | `v1.0.0-rc.1`; release tags are annotated and signed |
<!-- gopurs:identity:end -->

The documentation target identifies these sources. It does not establish that
the version has been published or qualified. Use the release page and the
guides at its tag when installing a published version.

Consult the live [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md)
for qualification and publication status. The
[historical release checklist](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/release-checklist.md) retains the preparation state.

During `0.y.z`, a minor release may change or remove documented behavior. Patch
releases do not intentionally break the compatibility commitments below.
`1.0.0` is reserved for the point where the CLI, generated-project contract and
input-format policy are stable enough to make those commitments across minor
releases.

Pre-releases use `-rc.N`. A release candidate is published through the same
artifact and installation path as the final release.
The registry's `latest` and `next` channels can change independently of this
checkout. Their names alone do not establish qualification. Publication,
rollback and consumer checks are retained in the dated
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

## Compatibility commitments for `0.x`

The following surfaces are supported and will not change intentionally in a
patch release:

- The command name `gopurs` (standalone native binary and `bin/gopurs` launcher).
- The `gopurs init [dir] [--force]` project scaffolder.
- The documented compiler options: `--main`, `-o`/`--out`, `--build`, `--dev`,
  `--release`, `--watch`, `--sources`, `--spago`, `--spago-test`,
  `--spago-package`, `--ffi`, `--force`, `--from-corefn`, `--emit-tcorefn`,
  `--json-errors`, `--censor-codes`, `--strict`, `--rewrite-limit`,
  `-v`/`-V`/`--version`, and `-h`/`--help`.
- Exit status `0` for a successful invocation and `1` for a frontend, driver, or
  `go build` error.
- The error contract on stderr: a single original message prefixed with
  `[gopurs] error:` after cleanup.
- The documented generated-project entry points:
  `output/<Module>/main/main.go`, the shared `output/main/main.go`, and
  building them with `-o <path>`, `--build`, or `go build ./main`.
- The standalone native Go compiler binaries supplied as GitHub Release
  artifacts (and installed by `install.sh`), as well as the optional npm
  JavaScript host (`gopurs` / `bin/gopurs.js`) and Nix package. Each
  distribution must pass its installation and application checks before
  publication.
- The documented `release` and `dev` profile names and the rule that passing
  both is an error.

Improvements to generated code, diagnostics, performance, and the exact set of
emitted files are allowed in patch releases. The commands documented in the
README remain valid.

## Experimental or internal surfaces

The following are not compatibility commitments for `0.1.x`:

- The exact generated file layout beyond the documented entry points, Go
  package partitioning, identifiers, import layout and emitted comments.
- The TAST/`tcorefn` schema and its compatibility with any compiler other than
  the typed fork revision pinned for the release.
- Incremental caches and state, including `output/.gopurs-cache`,
  `.gopurs-daemon`, build manifests, overlays and package caches.
- The daemon and resident modes (`GOPURS_DAEMON`, `GOPURS_RESIDENT`).
- The Rust compiler host (`GOPURS_RUST=1`) and Rust PGO. They are supported for
  development but are not required for a production installation.
- The FFI ABI, the `gopurs_runtime` Go API, closure lifetime rules and other
  interfaces used by generated code.
- Optimizer behavior, generated-code performance and benchmark results.
- `--output` and `--bundle`, which the shared argument parser recognizes but
  which do not currently change gopurs output behavior.
- Environment tuning knobs such as `GOPURS_JOBS`, `GOPURS_EMIT_JOBS`,
  `GOPURS_PBO_JOBS`, `GOPURS_PREPARE_JOBS`, `GOPURS_GO_PACKAGES`,
  `GOPURS_GO_PACKAGE_OVERLAY`, `GOPURS_BUILD_MANIFEST`,
  `GOPURS_FORCE_BUILD` and `GOPURS_ALLOC_PROFILE`. Their documented meaning is
  supported, but names, defaults and interaction may change in a minor release.

The `gopurs-*` library ports are separate distributions. Each repository's
version, license and compatibility policy governs its package.

## Supported platforms and toolchains

The target matrix is:

| Target | Compiler | Generated Go applications | Release status |
| --- | --- | --- | --- |
| `linux/arm64` | Tier 1 | Tier 1 | Release-blocking |
| `linux/amd64` | Tier 1 | Tier 1 | Release-blocking |
| `darwin/arm64` | Tier 1 | Tier 1 | Release-blocking |
| Windows | Not supported | Not supported | Out of scope for `0.x` |
| 32-bit targets | Not supported | Not supported | Out of scope for `0.x` |

Release-blocking means that the platform must pass the
[release checks](release.md). It is not a claim that those checks have already
passed.

Toolchain reference:

| Tool | Required for standalone `gopurs`? | Supported reference | Notes |
| --- | --- | --- | --- |
| Go | **Yes** | `1.27.0+` | Compiles generated Go into native executables |
| PureScript frontend (`mu`) | **Embedded** | Bundled inside `gopurs` | Zero external `purs` fork or `iris` required |
| Spago (applications) | Optional | `1.0.x` | Optional `spago fetch` for PureScript Registry packages |
| Node.js | Optional | `24.8.0` | Only needed for the optional npm JS host (`bin/gopurs.js`) and compiler tests |
| External typed `purs` fork | Optional | Pinned in `bootstrap-sources.json` | Only needed for legacy `--from-corefn` workflows or legacy JS bootstrap |

Generated `go.mod` files declare Go 1.22. That declaration is not a support
claim for older toolchains: only the reference Go version is validated for
`0.1.1`. The initial CI validated the Nix packages, application checks and
development shell on `aarch64-linux`, `x86_64-linux` and `aarch64-darwin`.
The [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md) records 0.1.1 publication and its CI
qualification, together with the historical RC14 public consumer checks. The development shell is a
development environment, not a production artifact.

## Licensing and attribution

`gopurs` is distributed under the MIT License. See [`LICENSE`](../LICENSE).

Third-party components in the compiler distribution:

| Component | License | Distribution |
| --- | --- | --- |
| PureScript compiler fork | BSD-3-Clause | Build input and source dependency; not vendored in this repository |
| `purescript-backend-optimizer` fork | MIT | Bundled into the compiler |
| Go `wasm_exec.js` | BSD-3-Clause | Checked in at `tools/wasm_exec.js` |
| Go runtime in `tools/ffi_gen.wasm` | BSD-3-Clause | Checked-in WebAssembly parser |
| PureScript registry packages | MIT, BSD-3-Clause, Apache-2.0 | Bundled into `bin/gopurs.js` |

The detailed inventory and license texts are in
[`THIRD_PARTY_NOTICES.md`](../THIRD_PARTY_NOTICES.md). The short attribution
summary is in [`NOTICE`](../NOTICE).

The `gopurs-*` library ports are separate distributions and retain the licenses
of their upstream PureScript packages. For example, `gopurs-prelude` is
BSD-3-Clause and `gopurs-aff` is Apache-2.0. Their own `LICENSE` files govern.

A new runtime dependency must not be added without updating
`THIRD_PARTY_NOTICES.md` and the package metadata in the same change.

## Support and deprecation

- During `0.x`, only the latest minor line receives fixes. There is no LTS
  promise before `1.0.0`.
- Security fixes may be released outside the normal cadence.
- A public surface is deprecated in the changelog and documentation before
  removal when a compatible migration exists. Removal may be immediate when
  keeping the old behavior would be unsafe.
- Support requests and defect reports use the repository issue tracker.
  Security reports follow [`SECURITY.md`](../SECURITY.md).
- `gopurs` compiles PureScript to Go using its embedded `mu` frontend; libraries
  with JavaScript FFI require their corresponding `gopurs-*` Go ports.

## Evidence required before publication

- CI results for every release-blocking target.
- A fresh-checkout installation that uses only published artifacts.
- A regenerated third-party inventory that matches the release bundle.
- A release candidate installed and exercised through the documented npm path.
- A changelog entry that states the compatibility impact of the release.

## Publication history

### Historical publication context through RC20

The final `v0.1.1` publication and its successful CI run are recorded in the
[dated quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md#011-publication--13-november-2026).
The following paragraphs retain the earlier candidate history.

On 5 November 2026, RC14 was published as a [GitHub prerelease](https://github.com/0x000000000000000000001/gopurs/releases/tag/v0.1.0-rc.14)
and on npm `next`. Its qualification and consumer checks are recorded in the
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).
RC15–RC20 introduced the ordinary Go FFI and updated frontend and library
pins. Their failed or partial qualifications retain their original scope in
the [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md). Version `0.1.1` uses the RC20 compiler
and completed its bounded fixture and package recovery before publication.

For the first npm publication, the registry also assigned `latest` to RC7 and
refused its removal. This was explicitly accepted and documented in the
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md). At RC18 preparation on 12 November 2026,
unqualified `npm install gopurs` selected RC7; that alias does not establish a
stable-release compatibility claim.

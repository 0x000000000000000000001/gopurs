# Bootstrap chain

This document records how the `gopurs` compiler is built from a clean source
checkout, which inputs are trusted, and which artifacts a release must publish.
It covers the compiler distribution; it does not cover application builds.

| You want to… | Follow |
| --- | --- |
| Install gopurs to build an application | [Application quickstart](quickstart.md) |
| Self-host the native Go compiler (zero Node, zero `purs`) | [Native bootstrap](#native-bootstrap) |
| Build the JS host from source (`npm ci`) | [Clean source installation](#clean-source-installation) |

A compiler **host** is the executable that runs gopurs: native Go or JavaScript.
Both generate Go applications. **Bootstrapping** builds a compiler host
using an already available compiler and toolchain.

These pins describe the current checkout. Consult the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/archive/quality-0.1.0.md)
for qualification and publication status.

## Pinned inputs

| Input | Authoritative file in this checkout |
| --- | --- |
| Node.js | [`.nvmrc`](https://github.com/0x000000000000000000001/gopurs/blob/main/.nvmrc) |
| npm build tools: upstream PureScript, Spago, esbuild | [`package.json`](../package.json) and [`package-lock.json`](https://github.com/0x000000000000000000001/gopurs/blob/main/package-lock.json) |
| PureScript package set, optimizer, `st` and `unsafe-coerce` | [`spago.yaml`](https://github.com/0x000000000000000000001/gopurs/blob/main/spago.yaml) and [`spago.lock`](https://github.com/0x000000000000000000001/gopurs/blob/main/spago.lock) |
| Go toolchain | [`nix/toolchains.nix`](https://github.com/0x000000000000000000001/gopurs/blob/main/nix/toolchains.nix) |
| `mu` frontend, optimizer, `purust`, Go library and support revisions | [`bootstrap-sources.json`](https://github.com/0x000000000000000000001/gopurs/blob/main/bootstrap-sources.json) |
| Nix dependency closure | [`flake.lock`](https://github.com/0x000000000000000000001/gopurs/blob/main/flake.lock) |

The npm and Spago lockfiles and `bootstrap-sources.json` are authoritative for
a source installation. A lockfile change requires regenerating the third-party
inventory; see
[`THIRD_PARTY_NOTICES.md`](../THIRD_PARTY_NOTICES.md).

## Artifacts

| Artifact | Built by | Required |
| --- | --- | --- |
| `bin/gopurs.js` | `npm ci` → `npm run build` | Yes |
| `tools/ffi_gen.wasm` | Checked in; `npm run build:ffi` with Go 1.27.5 | Yes |
| `tools/wasm_exec.js` | Checked in with the FFI parser | Yes |
| `bin/gopurs-native` | `npm run build:native` | Native self-hosted compiler |

`bin/gopurs.js` is the initial JavaScript bootstrap root. It is built from the
checked-in PureScript sources (including the embedded `mu` frontend and PBO
optimizer) and the pinned npm/Spago dependencies; no prebuilt compiler binary
is used to produce it. Once a seed `bin/gopurs-native` binary is present (from
a release or prior build), the Go native host self-hosts purely in Go via its
embedded `mu` frontend (see [Native bootstrap](#native-bootstrap)); without a
seed binary, it bootstraps from `bin/gopurs.js` and the Go toolchain (or via
Rust with `npm run build:native`).

The source install does not require a prebuilt native compiler. If
`bin/gopurs-native` is absent, the launcher falls back to the JavaScript host
and prints a notice. Run `npm run build:native` to build the native host.

The npm tarball is restricted by the `files` allowlist in `package.json` to the
launcher, the JavaScript bundle, the runtime helpers needed by that bundle, the
public documentation, and the license and community files. Tests, generated
snapshots, private benchmark evidence, source trees and platform-specific
native binaries are excluded. `npm run test:package` fails if the surface grows
beyond the expected file or size budget.

## Clean source installation

```bash
git clone https://github.com/0x000000000000000000001/gopurs.git
cd gopurs
npm ci
```

`npm ci` installs the locked dependencies and runs the `prepare` script
(`npm run build`). It builds the runtime, compiles the compiler with the pinned
Spago/PureScript toolchain, and writes `bin/gopurs.js`.

To install into an application without building the backend there:

```bash
npm pack --ignore-scripts
# In the application directory, use the archive printed by npm pack:
npm install --save-dev --ignore-scripts /absolute/path/to/the-generated-archive.tgz
```

The archive contains the autonomous JavaScript compiler bundle (with embedded
`mu`) and the FFI parser artifacts. It does not contain the Go library ports.

## Upstream PureScript tooling

The upstream `purescript` (`0.15.16`) npm package in this repository's
development dependencies builds the JavaScript host bundle (`bin/gopurs.js`)
and serves as the JavaScript semantic oracle in compiler tests. Ordinary
application builds and native bootstraps use the embedded `mu` frontend and do
not require any external `purs` fork. Earlier installation instructions that
referenced `purescript-npm` or a Haskell `purs` fork are obsolete. When using a
published gopurs release, follow the quickstart at that release tag so the
library revisions match the backend.

## Native bootstrap

### Rust native host (`npm run build:native`, default)

Release builds compile `gopurs` (embedding `mu` + PBO) to a standalone native
binary via `purust` + Cargo (`tools/build/build-native-rust.sh`) without any
external Haskell `purs`:

```bash
npm run build:native
```

### Autonomous self-hosted Go bootstrap

Once a seed `bin/gopurs-native` binary is present (from a GitHub release or a
prior build), `gopurs` compiles itself purely in Go (**zero Haskell/`purs`,
zero Node.js, zero `spago`, zero `corefn.json` on disk**):

```bash
# 2-stage fixed-point bootstrap (verifies Stage 1 == Stage 2 generated Go, 0 bytes diff)
bash tools/build/bootstrap-selfhosted.sh --install

# Faster 1-stage rebuild during iteration (also used by `npm run build:native:go`)
bash tools/build/bootstrap-selfhosted.sh --once --install
```

`npm run build:native:go` automatically refreshes embedded runtime sources and
runs this autonomous self-hosted bootstrap whenever `bin/gopurs-native` exists
(pass `-- --fixed-point` for the 2-stage verification, or `-- --from-js` for
the cold JS-seeded path below).

### Cold JS-seeded Go bootstrap

To bootstrap the Go native host from scratch without an existing
`bin/gopurs-native` seed binary:

```bash
./bin/setup --locked --all
npm run build:native:go -- --from-js
```

This path builds `bin/gopurs.js` using the locked npm/Spago toolchain, fetches
PureScript dependencies with `spago fetch`, invokes `bin/gopurs.js --spago --main Main`
(using the embedded `mu` frontend in-memory), and runs `go build -trimpath` for
the native executable. It retains a failed workspace and logs; a successful
workspace is removed unless `--keep-workspace` is passed.

`bin/setup` clones the manifest's exact commits, including the published Go
QuickCheck adaptation. Existing development checkouts are preserved. For a
release, `--locked` first checks every existing checkout's commit and working
tree and rejects mismatches before cloning anything. It never resets local
work. Set `GOPURS_LIBRARY_ROOT` to an empty directory to install a separate
release library family; use the same value for the native build.

The native path resolves the optimizer and `mu` frontend from the pinned Spago
checkouts. Local development checkouts are selected only through explicit
`GOPURS_PBO_DIR` and `GOPURS_MU_DIR`.
The Go bootstrap exports each library and support revision from
`bootstrap-sources.json` into its temporary workspace using the local Git
objects. Newer branches and uncommitted changes in sibling libraries remain
untouched. An explicit `GOPURS_LIBRARY_ROOT` selects those development sources
instead; they must match the compiler's runtime and FFI conventions.
The Go Argonaut codecs adaptation is part of the source release, including its
MIT license and tests, and takes precedence over an unversioned sibling copy.

The native PBO implementation cache retains immutable modules in memory for
one build; it does not use the JavaScript host's disk spill or memory budget.
This is separate from the driver's persistent incremental cache.

## Checksums

Generate checksums for the artifacts present in the checkout:

```bash
npm run checksums
```

The output is a sorted, machine-readable list of `sha256  path` lines. CI
uploads one `bootstrap-checksums.txt` per platform. A release must publish the
checksums together with:

- the source tag and commit;
- the npm tarball;
- the JavaScript bundle and FFI parser artifacts;
- the native compiler for each release-blocking platform, when built.

Use `node tools/checks/bootstrap-checksums.mjs --require-all` for a release that
includes the native compiler. The flag fails if `bin/gopurs-native` is missing.

## Reproducibility and input checks

Build from a fresh checkout using the committed package, Spago and Nix locks.
Use `npm ci` to select the pinned stock compiler for the backend's JavaScript
bundle; an unpinned global `purs` can produce different output. Applications,
tests and native bootstraps all use the embedded `mu` frontend without any
external PureScript compiler fork.

The native build uses `-trimpath`. Its pinned `mu` frontend, optimizer, library
sources and Go toolchain must match the recorded release provenance.

`./bin/setup --locked --all` installs the exact library and support revisions
from `bootstrap-sources.json`. The Argonaut codec adaptation is a separate
pinned support checkout, described above. Local sibling checkouts are not a
substitute for verifying the manifest-selected inputs.

Run the bootstrap orchestration checks with:

```bash
node --test tools/tests/cli/bootstrap-inputs.test.mjs tools/tests/cli/build-native.test.mjs
```

These cover pinned installation, refusal to overwrite changed inputs, optimizer
and codec selection, build failures and cancellation. They do not replace a
complete compiler build. For a release, repeat the clean build from its tag and
compare artifact checksums as described in [release.md](release.md). The
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/archive/quality-0.1.0.md) states the scope of the published candidate's
checks.

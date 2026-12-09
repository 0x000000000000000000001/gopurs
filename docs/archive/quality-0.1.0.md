# Quality-gate status (0.1.x / 0.2.x / 1.x)

This record retains dated qualification and publication observations for the
sources and artifacts named in each entry. Historical npm channels and failures
describe the state observed at that date. For the checks required of a new
candidate, see the [release procedure](../release.md).

## 1.1.0 / 1.1.1 / 1.1.2 autonomous self-hosted releases (December 2026)

Public beta `1.x` releases of autonomous, self-hosted `gopurs` (embedding
`mu@462b6a14210344e310354cb4e5c9e0c745190f26` and
`purescript-backend-optimizer@d30686d99a91e60c3adafc476d2e43dba1d1ec44`, with
`purs-tast@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080` retained as the optional
`--from-corefn` reference):

- **`1.1.0`**: promoted the autonomous single-binary pipeline (`mu` + PBO + Go
  codegen, `-o`/`--build`, `--watch`, `gopurs init`, `install.sh`, pure-Go
  2-stage fixed-point bootstrap) from `1.0.0-rc.1`, removed the obsolete Rust
  host, and shipped inlined-predicate list filter lowering, floated `LetRec`
  list fusion, constructor monomorphization, and boxed-only sum allocation fixes.
  Local validation recorded in [CHANGELOG.md](../../CHANGELOG.md#110) covered:
  - 2-stage fixed-point self-hosted bootstrap (`0`-byte diff, zero
    `corefn.json` files on disk);
  - all 215+ Node unit/contract/e2e test suites and Go `-race` suites;
  - all 822 Release + Dev compiler fixtures (411 fixtures × 2 profiles);
  - all 51 pinned `gopurs-*` Go library suites;
  - all 3 example projects (including `-race` HTTP cancellation);
  - Nix build + smoke and strict-`PATH` standalone DX checks.
- **`1.1.1` and `1.1.2`**: patch releases with identical compiler, runtime, and
  source pins to `1.1.0`, hardening CI rerun recovery (`release-inputs.mjs`,
  `release-finalized.mjs`) and disabling flaky Nix installer diagnostic
  telemetry in GitHub Actions workflows. Tier 1 targets remain `linux/amd64`,
  `linux/arm64`, and `darwin/arm64` (Go 1.27+ reference toolchain).

## 0.2.2 pre-tag qualification (4 December 2026)

Following green Linux amd64 quick CI on `main`
([run 47278346197](https://github.com/0x000000000000000000001/gopurs/actions/runs/47278346197)),
signed tag `v0.2.1` (`37c94437c355510993aa8e89f3e725046584fe6a`,
[run 47278352634](https://github.com/0x000000000000000000001/gopurs/actions/runs/47278352634))
exposed two Linux-specific full-gate defects (`v0.2.1` remains immutable and
unpublished):

- **`linux-amd64` (`tools/decoder-stream-e2e.test.mjs`)**: Go 1.27's unmemoized
  `cmd/internal/obj.(*writer).contentHash` blew up in `O(2^D)` on 34 nested
  unboxed local closures in `Get_Main_main()` (`>180 s` timeout). Capping nested
  unboxed local closures at `maxNestedNativeLocalFunctions = 4` in
  `tools/ffi-gen/native_local_functions.go` (rebuilt into `tools/ffi_gen.wasm`
  and `bin/gopurs-native`, with `TestNativeLocalFunctionsDepthCap` and refreshed
  `tests/passing-snapshots/DerivingTraversable.go`) reduced `GOARCH=amd64`
  `decoder-stream-e2e.test.mjs` to `22.6 s` (`8.7 s` native-parallel).
- **`linux-arm64` (`tools/divmod-peephole.test.mjs`, `tools/simd-kernels.test.mjs`)**:
  Guarded Rosetta `GOARCH=amd64` execution behind macOS arm64 Rosetta detection
  while retaining `GOARCH=amd64` cross-compilation on `linux-arm64`.

Local pre-tag verification for `0.2.2` passed:
- **24/24** `tools/*-e2e.test.mjs` suites under `GOARCH=amd64` (`1m20s`).
- `tools/ffi-gen` Go `-race` (including `TestNativeLocalFunctionsDepthCap` in
  `0.41 s`), `driver-package-consumers` (`18/18`), `DerivingTraversable`
  Release/Dev snapshots, transport/cache/CI suites (`101/101`), `format:check`,
  `check:docs` and `test:package`.

Full 3-platform signed-tag CI (`linux-amd64`, `linux-arm64`, `darwin-arm64`)
and public npm / GitHub release publication remain pending the signed `v0.2.2`
tag.

## 0.2.1 pre-tag qualification (4 December 2026)

Following green Linux amd64 quick CI on `main`
([run 47268016730](https://github.com/0x000000000000000000001/gopurs/actions/runs/47268016730),
`28m42s` on commit `3a6064fe383eba2d097fcec57f90045a22b10ab1`), signed tag
`v0.2.0` (`e7783ba99c5531b58abcbf863987e79785f5c32a`,
[run 47271588168](https://github.com/0x000000000000000000001/gopurs/actions/runs/47271588168))
stopped on Linux during full-gate test `014` (`tools/array-range-fold.test.mjs`)
because `tools/array-range-fold.test.mjs` and `tools/list-fusion.test.mjs` read
`output/Main/main.go` instead of `output/main/main.go` (passing on
case-insensitive macOS APFS but failing with `ENOENT` on case-sensitive Linux).
Tag `v0.2.0` remains immutable and unpublished.

Version `0.2.1` fixes those two test paths with unchanged compiler, runtime,
benchmark and library sources, and adds complete local full-core verification:

- **All `tools/*.test.mjs` suites**: **214/214** passed locally; **213/213**
  suites passed with temporary workspaces mounted on a **case-sensitive APFS**
  volume (with `driver-package-consumers.test.mjs` separately verified on real
  case-sensitive Linux ext4 in run `47268016730` due to its `>8 GiB` free-space
  assertion).
- **Go `-race` & native emission cancellation probe**: `tools/build-cache`,
  `tools/c1c`, `tools/ffi-gen` and `TestPipelineNative` (`emissionprobe`,
  `1.75 s`) all passed with `-race`.

Full 3-platform signed-tag CI (`linux-amd64`, `linux-arm64`, `darwin-arm64`)
and public npm / GitHub release publication remain pending the signed `v0.2.1`
tag.

## 0.2.0 pre-tag qualification (4 December 2026)

Pre-tag local and Linux amd64 qualification completed on macOS arm64
(Apple M4 Pro, Node.js 24.8.0, Go 1.27.0, pinned TAST frontend
`ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`, PBO
`0e6a8f69db6267dec8c6722050d2e99945bc067e`) for source `f6a65114`:

- **Self-host fixed-point parity**: Stage 1 (JS), Stage 2 (native) and Stage 3
  (native self-host) produced `0` code-line diff across all 589 modules.
- **Compiler, race, docs and packaging suites**: All Node test suites (213+
  suites including `map-filter-with-key.test.mjs`, `driver-package-consumers`
  across JS + native sequential/parallel, `runtime-contracts` optimized +
  `-race`, `native-go-code`, `preparation-native`), Go `-race` suites
  (`build-cache`, `c1c`, `ffi-gen`), native emission cancellation `-race` probe,
  CI policy/guard tests (`74/74`), `format:check`, `check:docs` (45 docs, 67
  packaged files, 172 modules) and `test:package` (70 files) passed.
- **Executable fixtures & snapshots**: All 4/4 fixture shards passed strictly
  (**411/411 Release** and **411/411 Dev**, `822/822` total).
- **Pinned Go libraries**: All **51/51 Release** and **51/51 Dev** (`102/102`
  library gates) passed against exact `bootstrap-sources.json` pins.
- **External application & runtime validation**:
  - `b8x` (2,710 modules compiled with pinned `purs-haskell`): **287/287**
    unit tests passed in Release (`10.91 s`) and **287/287** passed in Dev
    (`10.99 s`, backend Dev generation `5.09 s`).
  - `altbak.pub` Go runtime benchmark (103 non-diagnostic core + WIP cases):
    `4.29 ms` vs `4.07 ms` official README baseline (`1.053×`), confirming zero
    algorithmic regressions (`tailrec/tailRecM-either-10000` `47.0 μs`,
    `map/string-keys-1000` `47.3 μs`).
- **Backend compilation benchmark**: All **51/51 frozen Oct 25 corpora** passed
  with 100% byte-identical JS/Go Release output and exact warm hits (`57.3 s`
  native Release / `21.3 s` native Dev vs RC20 `315.0 s` / `237.9 s`). See the
  [0.2.0 benchmark record](../release-benchmark.md#completed-020-pre-tag-campaign-4-december-2026-utc).
- **Preview packaging & offline smoke**: `release-prepare.mjs --preview`,
  `SHA256SUMS` (10/10) and `release-smoke.mjs` (both JS and native hosts) passed.
- **Linux amd64 CI pre-check**: On `edge` (`d18c76e9`), `plan`, `nix flake check`,
  `npm ci`, `format:check`, `build:native`, `release-quality`, `release-prepare`
  and `release-smoke` all passed on Linux amd64 (stopping only at
  `npm publish --dry-run` because `package.json` had not yet been bumped from
  `0.1.1` to `0.2.0`).

Full 3-platform signed-tag CI (`linux-amd64`, `linux-arm64`, `darwin-arm64`)
and public npm / GitHub release publication remain pending the signed `v0.2.0`
tag.

## 0.1.1 publication (13 November 2026)

The [GitHub release for `v0.1.1`](https://github.com/0x000000000000000000001/gopurs/releases/tag/v0.1.1)
was published on 13 November 2026 at 22:05:36 UTC as a final release.
[CI run 43492895269](https://github.com/0x000000000000000000001/gopurs/actions/runs/43492895269)
completed successfully for source `7ca02a9072ee76e8173eeb9f286d60157acb3bd3`.
Both states were checked through the GitHub API on 14 November 2026.

The linked preparation history retains the observations made before publication,
including the RC20 recovery scope. Qualification applies to the named release
sources and artifacts; subsequent branch changes require their own checks.

### Qualification provenance

The final package reuses the compiler from signed RC20 source
`2202368d4b19849fdc365afacaffa4a617b0ea43`. RC20's three platform build/core
jobs passed, while its fixture shards stopped on obsolete snapshots. The
bounded recovery completed the affected or missing fixtures and checked the
final packages while retaining each original source and artifact identity.
See the [recovery contract](../release.md#bounded-rc20-to-011-qualification).

The intervening `v0.1.0` workflow failed during artifact acquisition because
of a cyclic module import in the recovery command. Version `0.1.1` corrected
that release-control error without changing the RC20 compiler, runtime or
pins. The failed tag remains unchanged and unpublished.

The [RC20 benchmark](https://github.com/0x000000000000000000001/gopurs/blob/v1.0.0-rc.1/docs/release-benchmark.md#completed-rc20-campaign--13-november-2026-utc)
retains its original compiler and measurement identity. Local installed-artifact
b8x execution passed 287 application tests with the RC20 artifact; that result
is separate from a public final-package installation.

The [detailed preparation history](https://github.com/0x000000000000000000001/gopurs/blob/e691356fe2f0e22bab0d97b4aa08ddd8676e1eed/docs/quality-0.1.0.md)
retains the RC15–RC20 failures, targeted checks, recovery receipts and pending
gates as observed at each dated step. Those earlier observations do not
override the successful 0.1.1 CI and publication recorded above.

## RC14 qualification and artifact review (5 November 2026)

The exact signed tag `v0.1.0-rc.14` was qualified at commit
`efcbf91bdd120ec1a33e915abd769c1d853b366e`, tree
`96a7d7e8e216e96fc099a1dd379d70772350f46a`, annotated tag object
`b7c80719ffed431f457cdbf4ba742070fae1d906`.
[Run 42001425870](https://github.com/0x000000000000000000001/gopurs/actions/runs/42001425870)
completed successfully in attempt 2.

| Platform | Gates | Fixtures Release / Dev | Libraries Release / Dev |
| --- | --- | --- | --- |
| Linux amd64 | 371 | 401 / 401 | 51 / 51 |
| Linux arm64 | 371 | 401 / 401 | 51 / 51 |
| macOS arm64 | 371 | 401 / 401 | 51 / 51 |

All three builds, twelve fixture shards, three signed finalizations and the
scope job are original successful attempt-1 producers. The only retried job
prepared the GitHub draft. Its first execution created the draft but could not
find it immediately afterwards; the precise remote visibility cause is not
established. The explicitly authorized retry reused the same draft and original
artifacts. No build, test or signature operation was repeated.

The full audit retained 25 original CI artifacts, 306 library JSON reports and
306 nonempty library logs. Repository frontend-cache imports were skipped on
all three builders; normal Nix substitutions remained available. Clean source
installation, first application build and the Nix application checks passed on
all three platforms. This does not replace installation from the public npm
package after publication.

The draft review verified all 45 assets and passed 16 cryptographic checks,
including npm provenance. The same npm archive bytes were produced on all
three platforms. Its SHA-256 is
`fba16760fb889d822b64c12bbeea9cfcea3d03969a0bb68c8adaf29d66eea845`.
Licenses, notices and the allowed package surface were reviewed. A targeted
scan of the exact assets, all 59 npm archive members and seven decoded signed
payloads found no configured secret or private-path patterns; this supplements
source and file-list review, rather than proving absence of arbitrary unknown
secrets. The explicit verification procedure remains in
[the release guide](../release.md).

Retained audit identities:

- Full CI audit: `edf245c9b8122ceb44e2743cc3e31d6f4d9cdccd8223e875e1b6b7216e7e395d`.
- Draft verification: `620d999e7255ff347e56d400b429dbe16776e9adc2e26692a9467f1bde1dd67e`.

The signed archive still contains obsolete active RC2, RC9 and RC10 installation
examples. This missed the pre-tag documentation requirement in the release
procedure. The post-tag documentation cleanup is a separate source change.
The operator explicitly accepted this deviation and authorized publication
with an erratum giving the RC14 commands. That erratum has been applied and
verified on the now-public GitHub prerelease, with all 45 asset identities
unchanged. The signed archive and tag remain unchanged. The corrected source
documentation is a separate commit and is linked from the public erratum.

### Public publication and consumer checks

The exact archive was published as `gopurs@0.1.0-rc.14`. Its downloaded bytes,
npm integrity and registry provenance matched the reviewed candidate.
[Publication run 42085073187](https://github.com/0x000000000000000000001/gopurs/actions/runs/42085073187)
succeeded, including JavaScript and native public-archive smoke tests. The
[GitHub prerelease](https://github.com/0x000000000000000000001/gopurs/releases/tag/v0.1.0-rc.14)
contains the same 45 reviewed assets and the documentation erratum.

On Linux arm64, a fresh public npm installation completed the documented Hello
with new npm, Spago and Go caches: PureScript compilation, Go generation, Go
build and exact output `Hello from gopurs`. The prepared prerequisites were
Node.js 24.8.0, Go 1.27.0, Spago 1.0.3 and the pinned TAST frontend; this test
does not claim to install those prerequisites on an empty operating system.
The unchanged YAML, PureScript example and console pin came from the packaged
guide; the RC14 installation command follows the public erratum.

The retained b8x source snapshot (3,242 files, 2,707 TAST modules) also passed
all 17 compilation stages and linked 12 executables with the public RC14
artifacts. No b8x executable or service was run; this establishes compilation
and linking only.

### Actual public rollback and restoration

The authorized exercise moved the real npm `next` channel from RC14 to RC7,
then restored RC14. Each phase installed `gopurs@next` in a separate empty
project with new npm, Spago and Go caches, verified the selected version and
lockfile integrity against its verified public archive, and produced exactly
`Hello from gopurs`. Complete dist-tag snapshots matched before and after
each installation and after each Hello execution.

| Phase | `next` | `latest` | Fresh channel installation and Hello |
| --- | --- | --- | --- |
| Fallback | `0.1.0-rc.7` | `0.1.0-rc.7` | Passed |
| Restored | `0.1.0-rc.14` | `0.1.0-rc.7` | Passed |

RC7 is validated as a fallback for this unchanged Hello consumer only. It does
not contain later library fixes and is not a blanket fallback for applications
that depend on them. Git tags and release assets were unchanged; no version
was deprecated or unpublished. Channel guards checked for concurrent changes
before each mutation; they are observations, not an atomic registry transaction.

The retained evidence includes public acquisition and provenance receipts,
original publication workflow artifacts, consumer reports and logs, both
channel-transition receipts, fresh lockfiles and source/toolchain hashes. No
stable release or new performance result is claimed.

## Earlier candidates

The [full qualification history](https://github.com/0x000000000000000000001/gopurs/blob/7589ec34aed08ec3b7dfc52014a4253b007b2fdc/docs/quality-0.1.0.md)
records earlier candidates, failed attempts and targeted library checks. Those
dated records remain in Git rather than in the current release guide.

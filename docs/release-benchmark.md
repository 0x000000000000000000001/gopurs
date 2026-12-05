# Release backend benchmark

**Maintainer guide for measuring compiler performance.** Follow the procedure
below; dated campaign results are retained at the end. For application runtime
benchmarks, use [the benchmark protocol](benchmark-protocol.md).

`tools/release/release-benchmark.mjs` compares the release JavaScript host, native
Release host and native Dev host on the frozen 25 October 2026 corpus. It does
not regenerate TAST, rebuild a compiler, compile a final application or measure
application execution. The primary metric is the driver's internal
`backend total`; process wall time is retained as a separate raw measurement.

The reference is the **Go compilation table in the altbak.pub README**, checked
against its
[25 October report](https://github.com/0x000000000000000000001/altbak.pub/blob/main/docs/benchmark-results/2026-10-25-gopurs-compilation-refresh.md)
and JSON. Its 51 corpora total **812,478 ms JS Release**, **332,715 ms native
Release**, and **265,633 ms native Dev**, summing the per-corpus cold medians.
Rust values in that historical report are estimates and are not used here.
There is no historical warm-cache baseline in that table.

For a new measurement, start at [Before a measurement](#before-a-measurement),
run the [functional pilot](#functional-pilot), then the [full campaign](#full-campaign).
The RC20 results below are a dated record, not qualification of the current
checkout.

## Before a measurement

You need the built JavaScript and native candidate hosts, an altbak.pub checkout,
the frozen corpus archive described below, and a new output directory with
enough free space. Replace the example paths with those locations. The public
JSON/CSV files let readers inspect results; they do not include the private
b8x source inputs needed to rerun the full campaign.

Finish other builds, tests, Nix work and benchmarks on the machine first.
Keep power/thermal conditions stable. The runner records machine information,
timestamps and load averages; those observations do not prove that the machine
was otherwise idle. A validation pilot must not be presented as a performance
measurement.

Build the release candidate first, with JavaScript and native binaries produced
from the same source. `prepare` freezes its npm distribution files and native
executable, source/runtime/lockfile hashes, and the benchmark runner hash. It
also copies the archive's Go module cache into its own directory. Archive
inputs and historical results are never used as writable workspaces.

The compiler's source checkout needs the release tools and normal package
allowlist. The frozen corpus archive contains `cases/*/definition.json`,
`library-corpus/packages`, b8x's case inputs, and `go-mod-cache`. No original
temporary Go export cache is required.

## Functional pilot

Prepare a small corpus without starting any compiler:

```bash
node tools/release/release-benchmark.mjs prepare \
  --archive /path/to/.gopurs-evidence/compilation-readme-20261025 \
  --altbak /path/to/altbak.pub \
  --out /tmp/gopurs-benchmark-pilot \
  --cases gopurs-assert --pilot
```

Run the functional pilot:

```bash
node tools/release/release-benchmark.mjs run --out /tmp/gopurs-benchmark-pilot
node tools/release/release-benchmark.mjs status --out /tmp/gopurs-benchmark-pilot
```

The pilot checks old TAST compatibility, both executable hosts, cold misses,
warm hits and generated-output equality. Its metadata permanently identifies
it as `pilot-functional-validation`. Use a new directory for the real campaign.
A functional pilot may run while other builds or tests are active when its
only purpose is to validate this machinery. Record that concurrent work with
the pilot evidence, and exclude **all** pilot times from performance
comparisons, including the rounds labelled measured by the runner. Load
averages and successful functional checks do not make those times comparable.
The full 51-corpus performance campaign must wait until other work on the
machine has stopped, as required above.

## Full campaign

```bash
node tools/release/release-benchmark.mjs prepare \
  --archive /path/to/.gopurs-evidence/compilation-readme-20261025 \
  --altbak /path/to/altbak.pub \
  --out /path/with/free/space/gopurs-release-benchmark

node tools/release/release-benchmark.mjs run \
  --out /path/with/free/space/gopurs-release-benchmark
```

Omitting `--cases` prepares all 51 corpus definitions. `--compiler DIR` selects
another candidate checkout; otherwise the checkout containing the script is
used. The official README and reference JSON must agree before preparation.
The frozen definitions, TAST, FFI and their sibling source files are checked
against their existing SHA-256 manifests. b8x retains the original pinned
`go.mod` and `go.sum`; it uses the copied module cache with `GOPROXY=off`.

For each corpus there are four rounds: one warmup and three measured rounds.
Each round rotates the variant order. Each variant gets a **cold → warm pair**,
with a separate process for each invocation:

1. Recreate the output from frozen TAST and remove backend caches. Keep the
   case's immutable source/FFI family in the same private location.
2. Invoke the selected compiler and require an explicit backend cache miss.
3. Invoke the same compiler again, preserving that output and cache. Require
   `inputs and outputs verified; 0 modules optimized/emitted`.
4. Verify input hashes and generated Go/module-file hashes after each process.

This produces 24 invocations per corpus: 6 warmup invocations and 18 measured
invocations. A complete campaign has 1,224 invocations, including 918 measured
samples. Every cold and warm cell uses the median of exactly three successful
samples. Warmups and failed attempts never enter medians.

The first JavaScript cold warmup establishes the current Release output oracle:
the reference set of generated files for comparison within this campaign.
Every other JS/native Release output, cold or warm, must match its per-file
SHA-256 hashes and sizes. Dev establishes its own oracle and must remain stable
across repetitions. Historical generated code is not imposed as an oracle:
the compiler/runtime may legitimately have changed since the baseline. This
campaign verifies generation equality, not application semantics.

All variants explicitly enable Go packages, overlays and build manifests, eight
preparation/PBO/emission workers and pipelining. Native Release/Dev set
`GOGC=off` and `GOMEMLIMIT=16GiB`; `GOMAXPROCS` is unset. JavaScript does not
inherit those Go GC overrides. The exact selected Node and Go binaries and
their hashes are recorded. Daemon/resident modes are disabled.

“Cold” means a cold **backend/output cache**, with warm operating-system caches.
The Go export/compiler cache is shared within the campaign and warmed by the
excluded warmups. It is trimmed only between complete cases if it exceeds
1 GiB; that event is recorded and the next case still runs all its warmups.
The historical campaign likewise warmed Go export work, but retained its shared
cache across all cases. Include any trimming and machine differences when
assessing comparability.

## Progress, interruption and recovery

```bash
node tools/release/release-benchmark.mjs status --out /path/to/campaign
node tools/release/release-benchmark.mjs run --out /path/to/campaign
```

`campaign.json` is updated atomically after each invocation. It contains each
case's state, raw samples, command, selected environment, wall time, phase
timers and output fingerprint. `cases/NAME/attempt-N/` holds logs, individual
records and oracle manifests. `summary.json` is refreshed after each case;
aggregate medians are summed only when all 51 cases have passed.

Completed cases are retained on resume. An interrupted or failed case is
restarted from its first warmup with:

```bash
node tools/release/release-benchmark.mjs run --out /path/to/campaign --retry-failed
```

Its previous attempt and logs remain archived and excluded. `--cases NAME,...`
can select prepared cases for diagnosis; `--keep-going` continues to other
cases after a failure. There is no retry inside a measured cell. Runner,
compiler, toolchain or baseline changes require a new campaign directory.

One private source/output family is kept at a time. Successful case outputs
are deleted after their manifests are saved; the latest failed workspace stays
under `active/` until a retry or another case replaces it. Canonical generated
Go trees are not duplicated per sample. Go dependencies and the frozen compiler
are copied only once. The default free-space floor is 2 GiB, configurable during
preparation with `--min-free-gib`; hitting it stops before another measured
process starts. A PID lock prevents simultaneous runners in the same campaign.

## Reporting

Keep raw samples, failed/interrupted attempts, hashes, machine/configuration and
both baseline documents with the release evidence. Compare the cold medians to
the official 25 October rows under the stated conditions. Present warm medians
as a separate cache-reuse measurement, with no implied historical speedup.
The earlier baseline had its JS and native measurements collected at different
times; this runner interleaves all three variants, which is another protocol
difference to report. Do not infer application runtime gains from these backend
timings or describe unmeasured platforms as validated.

## Completed 0.2.0 pre-tag campaign — 4 December 2026 (UTC)

All **51 frozen 25 October corpora completed** with the locally built `0.2.0`
release-branch compiler from clean commit
`f6a65114` (Stage 2/3 fixed-point self-host parity verified with 0 diff across
589 modules). The JavaScript SHA-256 is
`bbcfc120e443beaff653e0e352164a57055a39b6ac1f4c23834bc1654725e6aa`; the Darwin
arm64 native SHA-256 is
`620becfc8f91388787eabe107d1f4bd60227b2e39c04df1c6e8cbe10112b6f3a`. Measured on
Apple M4 Pro (14 logical CPUs, 48 GiB RAM, macOS arm64, Node.js v24.8.0, Go
1.27.0) with eight workers, native `GOGC=off` and `GOMEMLIMIT=16GiB`,
packages/overlays enabled and daemon disabled.

Across the retained dataset, all **1,224 retained invocations** (918 measured
samples, 306 warmups, 612 cold misses, 612 exact warm hits) passed with
**51/51 byte-identical JS/Go Release output oracles** and **51/51 stable Dev
oracles**. Full disclosures:

- The initial `b8x` attempt (24 invocations) experienced concurrent background
  CPU load (`loadavg` 19.4–31.4) and is preserved in the CSV with
  `retained=false` and excluded from medians; `b8x` was re-measured cleanly at
  low load (`loadavg` 3.84) as attempt 2 (`retained=true`).
- The four non-identical corpora (`gopurs-node-http`, `gopurs-node-net`,
  `gopurs-node-streams`, `gopurs-spec`) apply the exact nine SHA-256-verified
  Go FFI overlays disclosed in `altbak.pub`'s
  [3 December Chantier 16 refresh](https://github.com/0x000000000000000000001/altbak.pub/blob/main/docs/benchmark-results/2026-12-03-gopurs-compilation-refresh-c16.md)
  while keeping all 51 frozen 25 October PureScript and TAST inputs unchanged.

Values below sum per-corpus cold medians in **milliseconds** (warm values have
no historical baseline):

### Primary comparison — 47 historically identical corpora

| Host/profile | Oct 25 2026 | RC20 (`0.1.1`) | Chantier 16 (3 Dec) | `0.2.0` cold | vs RC20 | vs Chantier 16 | `0.2.0` warm |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| JavaScript Release | 718,784 | 749,080 | 327,417 | **312,201** | −58.3% (2.40×) | −4.6% | 12,151 |
| Native Go Release | 296,270 | 282,920 | 66,073 | **54,912** | −80.6% (5.15×) | −16.9% | 1,380 |
| Native Go Dev | 237,978 | 214,609 | 21,570 | **20,019** | −90.7% (10.72×) | −7.2% | 1,313 |

### Context groups (including the 4 disclosed FFI-overlaid corpora)

| Group | JS cold / warm (ms) | Native Go Release cold / warm (ms) | Native Go Dev cold / warm (ms) |
| --- | ---: | ---: | ---: |
| Four FFI-overlaid corpora | 18,923 / 974 | 2,424 / 106 | 1,321 / 105 |
| All 50 `gopurs-*` libraries | 154,278 / 12,621 | 22,725 / 1,213 | 11,628 / 1,205 |
| `b8x` (2,707 modules) | 176,846 / 504 | 34,611 / 273 | 9,712 / 213 |
| **All 51 corpora** | **331,124 / 13,125** | **57,336 / 1,486** | **21,340 / 1,418** |

Against RC20 (`0.1.1`) across all 51 corpora (`842,014 / 315,033 / 237,921 ms`),
`0.2.0` reduces cold backend generation totals by **60.7% JS (2.54×)**,
**81.8% native Go Release (5.49×)** and **91.0% native Go Dev (11.15×)**.
Against the 3 December `altbak.pub` README baseline (`346,826 / 68,812 / 23,032 ms`),
`0.2.0` improves totals by **−4.5% JS**, **−16.7% native Release** and
**−7.3% native Dev**. These are backend generation timings on macOS arm64, not
frontend, `go build` or application runtime results.

The public [JSON samples](benchmark-results/2026-12-04-v0.2.0.json) and
[CSV samples](benchmark-results/2026-12-04-v0.2.0.csv) contain all 1,248
recorded invocations (1,224 retained + 24 explicitly excluded contended `b8x`
attempt-1 runs) with no private source files or local filesystem paths.

## Earlier campaigns

Historical RC20 (`0.1.1`) and earlier benchmark reports and sample tables remain
in [Git history](https://github.com/0x000000000000000000001/gopurs/tree/v1.0.0-rc.1/docs).
Use the procedure above for a new candidate; do not treat older results as its
qualification.

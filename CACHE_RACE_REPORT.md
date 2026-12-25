# gopurs Incremental Cache SHA-256 Fuzzer, `-race` Hardening, and Conventions Report

Date: 2026-12-25
Worktree: `/Users/0x1/Documents/htdocs/blitz-24h/gopurs-cache-fuzz`
Branch: `blitz-24h/gopurs-cache-fuzz`

## 1. Executive Summary

This work hardens three safety surfaces of `gopurs` (Priority 3):

1. **Randomized Incremental Cache Invalidation Fuzzer (`tools/tests/cache-fuzz.mjs`)**: A deterministic seeded fuzzer generating 11-14 module PureScript projects (diamond dependencies, wildcard and aliased selective re-exports, typeclasses, orphan instances, polymorphic specialization relays, native Go FFI, records crossing the compact 5-field threshold, multi-constructor ADTs, `newtype`s, dynamic modules, and alternate entry points) and exercising 28 distinct edit operators. Across **525 verified edit steps (539 incremental vs clean SHA-256 and runtime stdout checks)**, the fuzzer uncovered and helped fix **3 real incremental cache bugs**, including a **silent stale-cache miscompilation** on same-size same-mtime edits.
2. **Go Data-Race Hardening (`go test -race`)**: Audited `runtime/` and all Go tool packages (`tools/build-cache`, `tools/c1c`, `tools/ffi-gen`), added an 8-scenario concurrent stress suite (`runtime/concurrency_race_test.go`, wired via `tools/tests/runtime/concurrency-race.test.mjs` at `-race -count=10`), and fixed **2 real runtime concurrency bugs** (an `EventLoopWait` `sync.WaitGroup` data race / panic and a `LazyCell` post-panic permanent mutex deadlock). Also audited sibling packages `gopurs-aff` and `gopurs-avar` read-only in `/tmp` under `-race`.
3. **Maintainability Guardrail (`tools/checks/check-conventions.mjs`)**: Ported and tailored the structural convention checker from `purust`/`phpurs` to `gopurs`, enforcing module/function size ceilings with a ratcheting debt baseline (`tools/checks/conventions-baseline.json`), 3-way host FFI companion parity (`.purs` <-> `.js`/`.go`/`.rs`), compiler layer import boundaries, zero symlinks in `tools/`, zero `wave<N>*` filenames, and zero em-dashes.

---

## 2. Bugs Discovered and Fixed in `gopurs`

### Bug 1 (Critical): Silent Stale-Cache Miscompilation on Same-Size Same-Mtime Edits (`src/Gopurs/Frontend/MuHost.{go,js,rs}`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 10, Step 32 (`exported_body_same_mtime(Left)`), automatically delta-minimized to 4 states (`steps 26, 27, 31, 32`).
- **Symptom**: Editing `Fuzz/Left.purs` from `+ 13` to `+ 15` (identical 552-byte file size with preserved `mtime`, as produced by `git checkout`, `rsync -t`, archive unpackers, or coarse-tick writes) caused the incremental build to emit stale Go code (`+ int32(13)` in `Fuzz.Facade`) and print **`248`** at runtime while a clean build printed **`250`**.
- **Root Cause**: `mu` treats `StatItem.mtimeNs` strictly as an opaque equality string token (`st.mtimeNs == e.mtimeNs && st.size == e.size`). `MuHost.statFilesPar` across all three hosts (`MuHost.go`, `MuHost.js`, `MuHost.rs`) returned only `mtimeNs`, ignoring kernel-enforced `ctime`, inode (`ino`), device (`dev`), and `GOPURS_DISABLE_STAT_CACHE=1`. Because POSIX kernels always advance `ctime` on every `write()` and `utimes()` call (userland cannot spoof `ctime`), omitting `ctime` allowed same-size same-mtime edits to bypass `mu` invalidation silently.
- **Fix**: Updated `statFilesPar` in all three host implementations (`src/Gopurs/Frontend/MuHost.go`, `src/Gopurs/Frontend/MuHost.js`, `src/Gopurs/Frontend/MuHost.rs`) to emit the portable opaque stat tuple `<mtimeNs>:<ctimeNs>:<ino>:<dev>`, falling back to `"sha256:<hex>"` when `GOPURS_DISABLE_STAT_CACHE=1`, on non-Unix filesystems, or inside a 2-second coarse-granularity racily-clean window (`mtimeNs % 1e6 == 0 && ctimeNs % 1e6 == 0`). Zero extra file reads occur on normal steady-state builds.
- **Regression Test**: `tools/tests/cache/mu-host-stat.test.mjs` verifies 100% identical tokens across JS and Go hosts (plus 3-way Rust `rustc` parity verified empirically: `1798197786107410334:1798197786107410334:630670232:16777232`), invalidation on same-size same-mtime rewrites, and `GOPURS_DISABLE_STAT_CACHE=1` content hashing.

### Bug 2 (High): Non-Deterministic Output Directory Casing Race on Case-Insensitive Filesystems (`tools/build-cache/store_snapshot.go`, `tools/build-cache/store.go`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 1, Step 16 (`main_entry_toggle(main=all)`), automatically delta-minimized to 2 states (`steps 15, 16`).
- **Symptom**: `tools/checks/check-output-identity.mjs diff` failed with 4 differences (`missing main/main.go`, `extra Main/main.go`, `missing main/main/main.go`, `extra Main/main/main.go`) on macOS APFS. Additionally, stale empty `purescript/p_<oldhash>/` directories accumulated across incremental transitions.
- **Root Cause**: `gopurs` emits both `Main/main/main.go` and `main/main.go` for module `Main`. In `store_snapshot.go:writeOutputsSyncedWithData`, `boundedEach` ran `os.MkdirAll(filepath.Dir(path), 0755)` concurrently across goroutines, so `Main/main` and `main` raced to create the top-level directory entry on case-insensitive filesystems.
- **Fix**:
  1. Resolve destinations and create parent directories sequentially in canonical sorted `outputs` order before concurrent file writes in `tools/build-cache/store_snapshot.go`.
  2. Prune empty obsolete subdirectories upward (stopping strictly below `s.root` and never touching `.gopurs-cache`/`.mu-cache` or non-empty user directories) in `tools/build-cache/store.go:pruneEmptyOutputDirs`.
- **Regression Test**: `TestCanonicalCaseDirectoryCreationAndEmptyDirPrune` in `tools/build-cache/store_test.go` (20 iterations under `-race`), plus end-to-end JS-host verification of Seed 1 Steps 0-20 with `entryName=Main` (20/20 strict SHA-256 PASS).

### Bug 3 (Medium): Absolute `--ffi` Paths and Nested `<ffiDir>/<Module>/<Sub>.go` Lookup (`tools/build-cache/session_ffi.go`, `tools/build-cache/store_observe.go`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 1, Step 8 (`ffi_relocate`).
- **Symptom**: Passing an absolute path to `--ffi` or placing dotted module FFI at `<ffiDir>/Fuzz/Foreign.go` failed FFI discovery in `session_ffi.go` and `store_observe.go`, even though `session_mem.go` (`PruneReachableModules`) and `BuildCache.js` (`indexGoFfiDir`) already accepted both.
- **Root Cause**: Both `session_ffi.go:110` and `store_observe.go:506` used `filepath.Join(workspace, ffiDir)` instead of `absolute(workspace, ffiDir)` and omitted `<root>/<relSlash>.go` from candidate paths.
- **Fix**: Switched to `absolute(workspace, ffiDir)` and added `<root>/<relSlash>.go` in both `tools/build-cache/session_ffi.go` and `tools/build-cache/store_observe.go`.
- **Regression Test**: `TestFFIResolverAbsoluteDirAndNestedModulePath` in `tools/build-cache/session_ffi_test.go`.

### Bug 4 (High): `EventLoopWait` `sync.WaitGroup` Reuse Data Race and Panic (`runtime/aff_eventloop.go`)

- **Discovered by**: Empirical `-race` stress probe modeling concurrent `Retain()`/`Release()` waves against `EventLoopWait()`.
- **Symptom**: `WARNING: DATA RACE` followed by `panic: sync: WaitGroup is reused before previous Wait has returned` at `runtime/aff_eventloop.go:69`.
- **Root Cause**: `EventLoop` used a raw global `sync.WaitGroup`; in Go, calling `WaitGroup.Add(1)` concurrently with `WaitGroup.Wait()` when the counter transitions through 0 is a documented data race and runtime panic.
- **Fix**: Replaced the raw `sync.WaitGroup` in `runtime/aff_eventloop.go` with a mutex-guarded counter and lazily allocated broadcast channel (`eventLoopMu`, `eventLoopCount`, `eventLoopDone`). Zero heap allocations occur on uncontended `Retain`/`Release` or when `EventLoopWait()` observes count 0. Re-embedded canonical runtime sources via `node tools/build/embed-runtime.mjs`.
- **Regression Test**: `TestConcurrencyEventLoopShutdownAndRetainRaces` in `runtime/concurrency_race_test.go` (passes 10/10 under `go test -race -count=10`).

### Bug 5 (Medium): Permanent Mutex Deadlock After Panic in `LazyCell.forceSlow` (`runtime/lazy.go`)

- **Discovered by**: Runtime concurrency audit and empirical panic-recovery test.
- **Symptom**: If a `LazyDefer` thunk panics (for example a PureScript exception caught by `try` or `catchError`), `c.mu.Unlock()` was skipped, causing every subsequent `LazyForce` on that value to deadlock forever.
- **Fix**: Changed `c.mu.Unlock()` to `defer c.mu.Unlock()` in `runtime/lazy.go:forceSlow`.
- **Regression Test**: `TestConcurrencyLazyCellForcingAndPanicRecovery` in `runtime/concurrency_race_test.go` (passes 10/10 under `go test -race -count=10`).

---

## 3. Incremental Cache Fuzzing Campaigns (525 Edit Steps Verified)

All campaigns exercised multi-module PureScript graphs with diamonds, re-exports, typeclasses, orphan instances, polymorphic specialization relays, native Go FFI, compact/shape records, ADTs, `newtype`s, dynamic module add/rename/remove, and flag/profile switches (`--dev`/`--release`, `GOPURS_GO_PACKAGES`, `GOPURS_GO_PACKAGE_OVERLAY`, `--main`, `--rewrite-limit`, `--force`).

| Campaign | Host & Mode | Seeds x Steps | Verified Builds | Cache Hits | PBO Reuses | Emit Restores | Overlay Steps | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Fixed build-cache E2E (`Main`) | JS host (worktree `tools/build-cache`) | 1 x 20 | 21 | 0 | N/A | N/A | 0 | 21/21 strict SHA-256 + runtime PASS |
| Full mixed baseline (`AppMain`) | Native (`gopurs-native`) | 6 x 40 | 246 | 0 | N/A | N/A | 0 | 246/246 strict SHA-256 + runtime PASS |
| Selective-reuse probe (`AppMain`) | Native (`gopurs-native`) | 1 x 25 | 26 | 1 | 894 | 589 | 0 | 26/26 strict SHA-256 + runtime PASS |
| Overlay + canonical (`AppMain`) | Native (`gopurs-native`, overlay on) | 2 x 40 | 82 | 9 | 2,546 | 1,423 | 2 | 82/82 manifest/tree SHA-256 + runtime PASS |
| Strict selective-reuse (`AppMain`) | Native (`gopurs-native`, `--no-overlay`) | 4 x 40 | 164 | 33 | 4,367 | 2,947 | 0 | 164/164 strict 0-diff SHA-256 + runtime PASS |
| **Total** | **JS + Native** | **525 edit steps** | **539** | **43** | **7,807+** | **4,959+** | **2** | **539/539 PASS (28/28 edit operators)** |

Note on `GOPURS_GO_PACKAGE_OVERLAY=1`: When a single module changes without changing its exported symbol set, `c1c_overlay` intentionally isolates the edited module into an overlay package (`p_<overlayHash>`) to avoid recompiling unchanged siblings in its bucket. On active overlay steps, `cache-fuzz.mjs` verifies: (a) valid `overlay.json` provenance, (b) zero missing files and zero leaked extra files outside `purescript/<overlay.package>/`, (c) **strict bit-for-bit SHA-256 identity of every module's `prepared`, `callerDemands`, PBO `parts`, and unqualified Go `sources` in the committed build-cache manifest**, (d) identical runtime stdout vs clean build, and (e) clean collapse back to 0-diff full tree SHA-256 identity when overlay is disabled or superseded.

---

## 4. Data-Race Testing Summary (`go test -race`)

### Worktree Packages (All 100% Green Under `-race`)

- `runtime/` (`gopurs_runtime`):
  - `go test -race -count=10 -run ^TestConcurrency ./gopurs_runtime` (via `tools/tests/runtime/concurrency-race.test.mjs`): **80/80 PASS** covering `EventLoop` shutdown/retain races, `EffectFnAff`/`EffectFnAffAcquire` parallel forks and cancel/acquire races, `AVar`-style callback contention, `LazyCell` concurrent forcing and post-panic recovery, `LazyStepCell` deep chains and mid-chain panic retry, `STRef` isolation + `EffectRef` contention, shared persistent `OrdMap`/container/string/closure caches, and `ParForRanges`/`ParFilterChunks`/`ParFoldInt64`/`ParJoin*` stress.
  - Full `runtime/` test suite under `go test -race -count=1 ./gopurs_runtime` (via `tools/tests/runtime/runtime-contracts.test.mjs`): **100% PASS**.
- `tools/build-cache`: `go test -race -count=1 ./...` (**PASS**, including new regression tests).
- `tools/c1c`: `go test -race -count=1 ./...` (**PASS**, including `TestPruneRealRuntimeCompilesAndDropsUnusedSubsystems`).
- `tools/ffi-gen`: `go test -race -count=1 ./...` (**PASS**).

### Read-Only Audit of Sibling Packages (`gopurs-aff` and `gopurs-avar`)

Per workspace isolation rules, sibling repositories under `/Users/0x1/Documents/htdocs/gopurs/` were NOT modified. Copies were probed in `/tmp` against our `runtime/` under `go test -race`:

1. **`gopurs-avar` (`gopurs-avar/src/Effect/AVar.go`)**: **PASS** (10/10 `-race` runs) across 6-goroutine concurrent `_PutVar`/`_TakeVar`/`_ReadVar`/`_TryPutVar`/`_TryTakeVar`/`_TryReadVar`/`_Status`/`_KillVar`/cancellation and re-entrant callback invocations inside `drainVar`.
2. **`gopurs-aff` (`gopurs-aff/src/Effect/Aff.go`)**:
   - `_ParAffApply`, `_ParAffAlt`, and `_MakeAffImpl`: **PASS** (5/5 `-race` runs).
   - **Finding A (Panic + Leak) at `Aff.go:278-308` (`internalRunFiber` / `_KillFiber`)**: Both functions perform an unsynchronized non-blocking `select { case <-nf.Start: default: close(nf.Start) }`. Concurrent `_JoinFiber`/`_RunFiber` + `_KillFiber` reliably triggers `panic: close of closed channel` at `Aff.go:293`. Additionally, if `_KillFiber` closes `nf.Start` first, `internalRunFiber` skips spawning the worker and `nf.Done` is never closed, leaking `_KillFiber`'s waiter goroutine.
     - *Recommended fix in `gopurs-aff`*: Guard fiber start/kill state transition with `nf.mu` (a `started bool` + `killed bool` flag), closing `nf.Start` at most once and closing `nf.Done` immediately with the kill error if killed before starting.
   - **Finding B (Data Race) at `Aff.go:233` & `491` (`_ForkAffNative` / `_KillAll`)**: `_ForkAffNative` calls `sup.Wg.Add(1)` concurrently with `_KillAll` calling `sup.Wg.Wait()`, reliably triggering `WARNING: DATA RACE` under `go test -race`.
     - *Recommended fix in `gopurs-aff`*: Protect `Supervisor` child registration with a `sync.Mutex` + `closed bool` flag (or replace `sup.Wg` with a mutex+channel counter matching our fixed `EventLoop` pattern) so children forked after `_KillAll` begins immediately observe cancellation without racing `WaitGroup.Add` against `Wait`.

---

## 5. `check-conventions.mjs` Evaluation and Implementation

After reviewing `purust/tools/check-conventions.mjs` and `phpurs/tools/check/check-conventions.mjs`, we implemented an aligned, low-risk `tools/checks/check-conventions.mjs` tailored to `gopurs`:

- **Checks**:
  - Module size ceiling (`<= 800` lines; 26 existing oversized modules pinned in `tools/checks/conventions-baseline.json`).
  - Top-level function size ceiling (`<= 120` lines; 95 existing oversized functions pinned in `tools/checks/conventions-baseline.json`).
  - 3-way host FFI companion parity (`.purs` <-> `.js`, `.go`, `.rs`) across all 17 FFI modules under `src/` (with `--source-only` deferring generated `src/Gopurs/Runtime/Source.{js,go,rs}` before `npm run build:runtime`).
  - Compiler layer boundaries (`Gopurs.*` cannot import `Main`; `Gopurs.Runtime.*` is a pure leaf layer; core layers `Ast`/`Codegen`/`DecoderSchemas`/`FfiBridge`/`Intrinsics`/`Metadata`/`Opt` cannot import `Driver` or `Frontend`).
  - Zero symlinks under `tools/`, zero `wave<N>*` filenames under `src/`/`tools/`/`tests/`, and zero em-dashes (`U+2014`) in source, core runtime, non-test tools, and docs.
- **Verification**: Passes with 0 errors and 0 warnings on all 297 PureScript modules in `gopurs` (`npm run check:conventions`), and all violation paths are unit-tested in `tools/tests/harness/check-conventions.test.mjs`.

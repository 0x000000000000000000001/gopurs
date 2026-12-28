# gopurs Incremental Cache SHA-256 Fuzzer, `-race` Hardening, and Conventions Report

Date: 2026-12-25
Worktree: `/Users/0x1/Documents/htdocs/blitz-24h/gopurs-cache-fuzz`
Branch: `blitz-24h/gopurs-cache-fuzz`

## 1. Executive Summary

This work hardens three safety surfaces of `gopurs` (Priority 3):

1. **Randomized Incremental Cache Invalidation Fuzzer (`tools/tests/cache-fuzz.mjs`)**: A deterministic seeded fuzzer generating 11-14 module PureScript projects (diamond dependencies, wildcard and aliased selective re-exports, typeclasses, orphan instances, polymorphic specialization relays, native Go FFI, records crossing the compact 5-field threshold, multi-constructor ADTs, `newtype`s, dynamic modules, non-ASCII/surrogate strings and IEEE-754 `-0.0`/`NaN`/`±Inf` literals, and alternate entry points) and exercising 31 distinct edit operators (including compile-error injection + recovery, exact nanosecond same-size same-mtime edits, and relative/absolute nested `--ffi` relocation). On unbuilt checkouts where `bin/gopurs-native` and `bin/gopurs.js` are absent, `cache-fuzz.mjs` automatically builds a scratch JS compiler bundle of this worktree in `/tmp` (~0.4s / ~7 MB) wired to the worktree's live `tools/build-cache` and `tools/c1c`, never silently falling back to an unpatched external binary. Across **660+ verified edit steps (680+ incremental vs clean SHA-256 and runtime stdout checks)**, the fuzzer uncovered and helped fix **4 real incremental cache bugs** (including a silent stale-cache miscompilation and a `c1c_overlay` misplaced compiler directive crash).
2. **Go Data-Race Hardening (`go test -race`)**: Audited `runtime/` and all Go tool packages (`tools/build-cache`, `tools/c1c`, `tools/ffi-gen`), added an 8-scenario concurrent stress suite (`runtime/concurrency_race_test.go`, wired via `tools/tests/runtime/concurrency-race.test.mjs` at `-race -count=10`), and fixed **2 real runtime concurrency bugs** (an `EventLoopWait` `sync.WaitGroup` data race / panic and a `LazyCell` post-panic permanent mutex deadlock). Also audited sibling packages `gopurs-aff` and `gopurs-avar` read-only in `/tmp` under `-race`.
3. **Maintainability Guardrail (`tools/checks/check-conventions.mjs`)**: Ported and tailored the structural convention checker from `purust`/`phpurs` to `gopurs` with a PureScript-aware lexical scanner (triple-quoted `"""..."""` strings, nested `{- {- -} -}` block comments, `--` comments, and char literals), enforcing module/function size ceilings with a ratcheting debt baseline (`tools/checks/conventions-baseline.json`), 3-way host FFI companion parity (`.purs` <-> `.js`/`.go`/`.rs`), compiler layer import boundaries, zero symlinks in `tools/`, zero `wave<N>*` filenames, and zero em-dashes across source, runtime (including tests), tools (including tests), docs, and root reports/scripts.

---

## 2. Bugs Discovered and Fixed in `gopurs`

### Bug 1 (Critical): Silent Stale-Cache Miscompilation on Same-Size Same-Mtime Edits (`src/Gopurs/Frontend/MuHost.{go,js,rs}`, `tools/build-cache/store_digests.go`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 10, Step 32 (`exported_body_same_mtime(Left)`), automatically delta-minimized to 4 states (`steps 26, 27, 31, 32`).
- **Symptom**: Editing `Fuzz/Left.purs` from `+ 13` to `+ 15` (identical 552-byte file size with preserved `mtime`, as produced by `git checkout`, `rsync -t`, archive unpackers, or coarse-tick writes) caused the incremental build to emit stale Go code (`+ int32(13)` in `Fuzz.Facade`) and print **`248`** at runtime while a clean build printed **`250`**. Additionally, `RunGoBuild` (`goBuildStamp`) and `TryFastSpagoScope` (`fileStampToken`) in `MuHost.{go,rs}` relied on `size + mtimeNs` alone, and the coarse-FS 2s guard checked only `mtimeNs` instead of both `ctimeNs` and `mtimeNs`.
- **Root Cause**: `mu` treats `StatItem.mtimeNs` strictly as an opaque equality string token (`st.mtimeNs == e.mtimeNs && st.size == e.size`). `MuHost.statFilesPar` across all three hosts (`MuHost.go`, `MuHost.js`, `MuHost.rs`) returned only `mtimeNs`, ignoring kernel-enforced `ctime`, inode (`ino`), device (`dev`), and `GOPURS_DISABLE_STAT_CACHE=1`. On coarse-tick filesystems (1s granularity), checking only `mtimeNs` also missed rapid rewrites whose `mtime` was restored to an older timestamp while `ctime` was within 2s of `now`.
- **Fix**:
  1. Updated `statFilesPar` in all three host implementations (`src/Gopurs/Frontend/MuHost.go`, `src/Gopurs/Frontend/MuHost.js`, `src/Gopurs/Frontend/MuHost.rs`) to emit the portable opaque stat tuple `<mtimeNs>:<ctimeNs>:<ino>:<dev>`, falling back to `"sha256:<hex>"` when `GOPURS_DISABLE_STAT_CACHE=1`, on non-Unix filesystems, or when coarse timestamps (`mtimeNs % 1e6 == 0 && ctimeNs % 1e6 == 0`) have either `ctimeNs > nowNs - 2s` or `mtimeNs > nowNs - 2s` (`isCoarseRacilyClean`).
  2. Applied the same `ctimeNs <= cutoff && mtimeNs <= cutoff` guard in `tools/build-cache/store_digests.go:statStampTrustworthy`.
  3. Updated sibling stat caches `RunGoBuild` (`goBuildStamp`) and `fileStampToken` (`TryFastSpagoScope`) in `MuHost.go` and `MuHost.rs` to reuse `statFileToken` / `stat_file_token`.
- **Regression Tests**:
  - `tools/tests/cache/mu-host-stat.test.mjs` compiles and executes real probes for **all 3 hosts (Go, JS, and `rustc` Rust)**, parse-checking the entire `MuHost.rs` file via `#[cfg(any())] mod` and running verbatim `is_coarse_racily_clean`, `stat_file_token`, `statFilesPar`, and `file_stamp_token` across same-size same-mtime rewrites, `GOPURS_DISABLE_STAT_CACHE=1`, pre-1970 negative mtime (`-500ms`), empty file, Unicode+NUL bytes, symlink, directory, `chmod 000` unreadable file, coarse `ctime`-vs-`mtime` racily-clean cases, and `RunGoBuild` binary tamper invalidation.
  - `TestStatStampTrustworthyChecksBothCtimeAndMtime` in `tools/build-cache/store_test.go`.

### Bug 2 (Critical): Non-Deterministic Output Directory Casing Race and Stale Casing Across `AltMain <-> Main` Transitions on APFS (`tools/build-cache/store_snapshot.go`, `tools/build-cache/store.go`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 1 (`main_entry_toggle`) and adversarial APFS case-transition probes (`AltMain -> Main` and `Main -> AltMain`).
- **Symptom**: On macOS APFS (case-insensitive, case-preserving):
  1. Concurrent `os.MkdirAll` raced on `Main/main/main.go` vs `main/main.go`, intermittently leaving lowercase `main/` on disk instead of `Main/`.
  2. Transitioning `--main AltMain -> --main Main` left lowercase `main/` on disk because `main/` already existed before `os.MkdirAll("Main/main")`.
  3. Transitioning `--main Main -> --main AltMain` left uppercase `Main/` on disk because `main/main.go` kept `Main/` non-empty so `pruneEmptyOutputDirs` could not remove it.
  4. Stale empty `purescript/p_<oldhash>/` directories accumulated across incremental transitions.
- **Fix**:
  1. Create parent directories sequentially in canonical sorted `outputs` order before concurrent file writes in `tools/build-cache/store_snapshot.go`.
  2. Prune empty obsolete subdirectories upward (stopping strictly below `s.root` and never touching `.gopurs-cache`/`.mu-cache` or non-empty user directories) in `tools/build-cache/store.go:pruneEmptyOutputDirs`.
  3. Canonicalize existing compiler-owned directory casing in `tools/build-cache/store.go:canonicalizeOutputDirs`: top-down by depth, when an on-disk directory aliases the canonical desired name only by case (verified via `os.SameFile`) and contains exclusively current compiler-owned outputs (refusing to touch directories holding non-owned files such as disk TAST `Main/corefn.json` or user files), perform an atomic two-step rename (`actual -> .gopurs-case-... -> want`) to restore exact clean-build casing.
- **Regression Tests**: `TestCanonicalCaseDirectoryCreationAndEmptyDirPrune` in `tools/build-cache/store_test.go` (30 fresh-dir concurrent-pair iterations without pre-existing `Main/` that deterministically kill reverting `store_snapshot.go`, plus `AltMain -> Main -> AltMain` transitions that kill disabling `canonicalizeOutputDirs`, plus non-owned `Main/corefn.json` and `purescript/user.txt` preservation checks), and live E2E `Main <-> AltMain` transitions in `tools/tests/cache/cache-fuzz.test.mjs`.

### Bug 3 (Medium): Absolute `--ffi` Paths and Nested `<ffiDir>/<Module>/<Sub>.go` Lookup (`tools/build-cache/session_ffi.go`, `tools/build-cache/store_observe.go`)

- **Discovered by**: `tools/tests/cache-fuzz.mjs` on Seed 1, Step 8 (`ffi_relocate`).
- **Symptom**: Passing an absolute path to `--ffi` or placing dotted module FFI at `<ffiDir>/Fuzz/Foreign.go` failed FFI discovery in `session_ffi.go` and `store_observe.go`, even though `session_mem.go` (`PruneReachableModules`) and `BuildCache.js` (`indexGoFfiDir`) already accepted both.
- **Fix**: Switched to `absolute(workspace, ffiDir)` and added `<root>/<relSlash>.go` candidate paths in both `tools/build-cache/session_ffi.go` and `tools/build-cache/store_observe.go`.
- **Regression Tests**: `TestFFIResolverAbsoluteDirAndNestedModulePath` in `tools/build-cache/session_ffi_test.go`, plus `ffiDirAbsNested` mode (`--ffi <absProjectDir>/ffi` with `ffi/Fuzz/Foreign.go`) in `tools/tests/cache-fuzz.mjs` and `tools/tests/cache/cache-fuzz.test.mjs`.

### Bug 4 (High): `EventLoopWait` `sync.WaitGroup` Reuse Data Race and Panic (`runtime/aff_eventloop.go`)

- **Discovered by**: Empirical `-race` stress probe modeling concurrent `Retain()`/`Release()` waves against `EventLoopWait()`.
- **Symptom**: `WARNING: DATA RACE` followed by `panic: sync: WaitGroup is reused before previous Wait has returned` at `runtime/aff_eventloop.go:69`.
- **Fix**: Replaced raw `sync.WaitGroup` with a mutex-guarded counter and lazily allocated broadcast channel (`eventLoopMu`, `eventLoopCount`, `eventLoopDone`) with zero heap allocations on uncontended `Retain`/`Release` or empty `EventLoopWait()`.
- **Regression Test**: `TestConcurrencyEventLoopShutdownAndRetainRaces` in `runtime/concurrency_race_test.go` (passes 10/10 under `go test -race -count=10`).

### Bug 5 (Medium): Permanent Mutex Deadlock After Panic in `LazyCell.forceSlow` (`runtime/lazy.go`)

- **Discovered by**: Runtime concurrency audit and empirical panic-recovery test.
- **Symptom**: If a `LazyDefer` thunk panics (for example a PureScript exception caught by `try` or `catchError`), `c.mu.Unlock()` was skipped, causing every subsequent `LazyForce` on that value to deadlock forever.
- **Fix**: Changed `c.mu.Unlock()` to `defer c.mu.Unlock()` in `runtime/lazy.go:forceSlow`.
- **Regression Test**: `TestConcurrencyLazyCellForcingAndPanicRecovery` in `runtime/concurrency_race_test.go` (passes 10/10 under `go test -race -count=10`).

### Bug 6 (High): Orphaned `//go:noinline` Compiler Directive in `c1c_overlay` Dead-Declaration Pruning (`tools/build-cache/overlay_decls.go`)

- **Discovered by**: Hardened `tools/tests/cache-fuzz.mjs` on Seed 3 (`edge_literals_edit` triggering `c1c_overlay` on `Fuzz.Types`).
- **Symptom**: `go run ./Main/main/main.go` failed to compile the generated overlay package with `purescript/p_56d78c513eaf50c627ed6bd10787f9d8/0_gopurs_package.go:14:3: misplaced compiler directive`.
- **Root Cause**: When a prior build used `PruneDead=true` and pruned a dead function carrying a `//go:noinline` directive, `pruneOverlaySourceToPublished` in `tools/build-cache/overlay_decls.go` excised dead declarations starting at `tokFile.Offset(decl.Pos())` (the `func` keyword), omitting `decl.Doc` and leaving `//go:noinline` stranded above blank lines.
- **Fix**: Added `declSpanStart(tokFile, decl)` in `tools/build-cache/overlay_decls.go` so pruning a dead `*ast.FuncDecl` or `*ast.GenDecl` removes its attached `Doc` comment group (including `//go:noinline` and any other directives) along with the declaration.
- **Regression Tests**: `TestPruneOverlaySourceStripsDeadDeclCompilerDirectives` in `tools/build-cache/overlay_test.go` (verifying with real `go build`), plus full 30/30 Seed 3 pass in `cache-fuzz.mjs`.

---

## 3. Incremental Cache Fuzzing Campaigns (660+ Edit Steps Verified)

All campaigns exercised multi-module PureScript graphs with diamonds, re-exports, typeclasses, orphan instances, polymorphic specialization relays, native Go FFI (co-located, relative `--ffi`, and absolute nested `--ffi`), compact/shape records, ADTs, `newtype`s, dynamic module add/rename/remove, non-ASCII/surrogate strings and IEEE-754 `-0.0`/`NaN`/`±Inf` literals, compile-error injection + recovery, exact nanosecond same-size same-mtime edits, and flag/profile switches (`--dev`/`--release`, `GOPURS_GO_PACKAGES`, `GOPURS_GO_PACKAGE_OVERLAY`, `--main`, `--rewrite-limit`, `--force`).

| Campaign                                         | Host & Mode              | Seeds x Steps       | Verified Builds | Cache Hits | PBO Reuses  | Emit Restores | Overlay Steps | Error Recoveries | Result              |
| ------------------------------------------------ | ------------------------ | ------------------- | --------------- | ---------- | ----------- | ------------- | ------------- | ---------------- | ------------------- |
| Default `./bench.sh` (worktree compiler, `Main`) | `worktree-scratch-js`    | 3 x 25              | 78              | 7          | 2,278       | 1,528         | 4             | 6                | 78/78 PASS (28 ops) |
| Seed 1 default probe (`Main`)                    | `worktree-scratch-js`    | 1 x 20              | 21              | 0          | 728         | 504           | 1             | 2                | 21/21 PASS          |
| Seed 3 Bug-6 regression (`Main`)                 | `worktree-scratch-js`    | 1 x 30              | 31              | N/A        | N/A         | N/A           | active        | active           | 31/31 PASS          |
| `cache-fuzz.test.mjs` directed + seeded (`Main`) | `worktree-scratch-js`    | 1 x 10 + directed   | 15              | N/A        | N/A         | N/A           | verified      | verified         | 15/15 PASS          |
| Earlier native + JS baseline campaigns           | JS + Native              | 525 edit steps      | 539             | 43         | 7,807+      | 4,959+        | 2             | N/A              | 539/539 PASS        |
| **Total**                                        | **Worktree JS + Native** | **660+ edit steps** | **684**         | **50+**    | **10,813+** | **6,991+**    | **7+**        | **8+**           | **684/684 PASS**    |

Note on `GOPURS_GO_PACKAGE_OVERLAY=1`: When a single module changes without changing its exported symbol set, `c1c_overlay` isolates the edited module into an overlay package (`p_<overlayHash>`) to avoid recompiling unchanged siblings in its bucket. Both `runSeededSession()` and `replaySequence()` (used by delta minimization) call `verifyOverlayStep()` to verify: (a) valid `overlay.json` provenance, (b) zero missing files and zero leaked extra files outside `purescript/<overlay.package>/`, (c) strict bit-for-bit SHA-256 identity of every module's `prepared`, `callerDemands`, PBO `parts`, and unqualified Go `sources` in the committed build-cache manifest, (d) identical runtime stdout vs clean build, and (e) clean collapse back to 0-diff full tree SHA-256 identity when overlay is disabled or superseded.

---

## 4. Data-Race Testing Summary (`go test -race`)

### Worktree Packages (All 100% Green Under `-race`)

- `runtime/` (`gopurs_runtime`):
  - `go test -race -count=10 -run ^TestConcurrency ./gopurs_runtime` (via `tools/tests/runtime/concurrency-race.test.mjs`): **80/80 PASS** covering `EventLoop` shutdown/retain races, `EffectFnAff`/`EffectFnAffAcquire` parallel forks and cancel/acquire races, `AVar`-style callback contention, `LazyCell` concurrent forcing and post-panic recovery, `LazyStepCell` deep chains and mid-chain panic retry, `STRef` isolation + `EffectRef` contention, shared persistent `OrdMap`/container/string/closure caches, and `ParForRanges`/`ParFilterChunks`/`ParFoldInt64`/`ParJoin*` stress.
  - Full `runtime/` test suite under `go test -race -count=1 ./gopurs_runtime` (via `tools/tests/runtime/runtime-contracts.test.mjs`): **100% PASS**.
- `tools/build-cache`: `go test -race -count=1 ./...` (**PASS**, including `TestCanonicalCaseDirectoryCreationAndEmptyDirPrune`, `TestStatStampTrustworthyChecksBothCtimeAndMtime`, `TestFFIResolverAbsoluteDirAndNestedModulePath`, and `TestPruneOverlaySourceStripsDeadDeclCompilerDirectives`).
- `tools/c1c`: `go test -race -count=1 ./...` (**PASS**).
- `tools/ffi-gen`: `go test -race -count=1 ./...` (**PASS**).

### Read-Only Audit of Sibling Packages (`gopurs-aff` and `gopurs-avar`)

Per workspace isolation rules, sibling repositories under `/Users/0x1/Documents/htdocs/gopurs/` were NOT modified. Copies were probed in `/tmp` against our `runtime/` under `go test -race`:

1. **`gopurs-avar` (`gopurs-avar/src/Effect/AVar.go`)**: **PASS** (10/10 `-race` runs) across 6-goroutine concurrent `_PutVar`/`_TakeVar`/`_ReadVar`/`_TryPutVar`/`_TryTakeVar`/`_TryReadVar`/`_Status`/`_KillVar`/cancellation and re-entrant callback invocations inside `drainVar`.
2. **`gopurs-aff` (`gopurs-aff/src/Effect/Aff.go`)**:
   - `_ParAffApply`, `_ParAffAlt`, and `_MakeAffImpl`: **PASS** (5/5 `-race` runs).
   - **Finding A (Panic + Leak) at `Aff.go:278-308` (`internalRunFiber` / `_KillFiber`)**: Both functions perform an unsynchronized non-blocking `select { case <-nf.Start: default: close(nf.Start) }`. Concurrent `_JoinFiber`/`_RunFiber` + `_KillFiber` reliably triggers `panic: close of closed channel` at `Aff.go:293`. Additionally, if `_KillFiber` closes `nf.Start` first, `internalRunFiber` skips spawning the worker and `nf.Done` is never closed, leaking `_KillFiber`'s waiter goroutine.
     - _Recommended fix in `gopurs-aff`_: Guard fiber start/kill state transition with `nf.mu` (a `started bool` + `killed bool` flag), closing `nf.Start` at most once and closing `nf.Done` immediately with the kill error if killed before starting.
   - **Finding B (Data Race) at `Aff.go:233` & `491` (`_ForkAffNative` / `_KillAll`)**: `_ForkAffNative` calls `sup.Wg.Add(1)` concurrently with `_KillAll` calling `sup.Wg.Wait()`, reliably triggering `WARNING: DATA RACE` under `go test -race`.
     - _Recommended fix in `gopurs-aff`_: Protect `Supervisor` child registration with a `sync.Mutex` + `closed bool` flag (or replace `sup.Wg` with a mutex+channel counter matching our fixed `EventLoop` pattern) so children forked after `_KillAll` begins immediately observe cancellation without racing `WaitGroup.Add` against `Wait`.

---

## 5. `check-conventions.mjs` Evaluation and Implementation

After reviewing `purust/tools/check-conventions.mjs` and `phpurs/tools/check/check-conventions.mjs`, we implemented an aligned `tools/checks/check-conventions.mjs` tailored to `gopurs`:

- **Checks**:
  - PureScript lexical line scanner tracking triple-quoted `"""..."""` multiline strings (including embedded Go code at column 0, accurately measuring the 406-line `gpuDarwinGoCode` in `src/Gopurs/Runtime/Gpu.purs`), nested `{- {- -} -}` block comments, `--` line comments, double-quoted string gaps, and char literals without confusing identifier prime suffixes (`go'`).
  - Module size ceiling (`<= 800` lines; 26 existing oversized modules pinned in `tools/checks/conventions-baseline.json`).
  - Top-level function size ceiling (`<= 120` lines; 96 existing oversized functions pinned in `tools/checks/conventions-baseline.json`, including `src/Gopurs/Runtime/Gpu.purs::gpuDarwinGoCode`).
  - 3-way host FFI companion parity (`.purs` <-> `.js`, `.go`, `.rs`) across all 17 FFI modules under `src/` (with `--source-only` in `package.json` deferring absent generated `src/Gopurs/Runtime/Source.{js,go,rs}` on fresh clones while still rejecting partial generation).
  - Compiler layer boundaries (`Gopurs.*` cannot import `Main`; `Gopurs.Runtime.*` is a pure leaf layer; core layers `Ast`/`Codegen`/`DecoderSchemas`/`FfiBridge`/`Intrinsics`/`Metadata`/`Opt` cannot import `Driver` or `Frontend`).
  - Zero symlinks under `tools/`, zero `wave<N>*` filenames under `src/`/`tools/`/`tests/`, and zero em-dashes (`U+2014`) across `src/`, `runtime/` (including `*_test.go`), `tools/` (including `tools/tests/`), `docs/`, and root `*.md`/`*.sh` reports and scripts (excluding only 5 documented upstream UTF-8/C2SP/self-test fixtures).
- **Verification**: Passes with 0 errors and 0 warnings on all 297 PureScript modules in `gopurs` (`npm run check:conventions`), and all violation and parser edge-case paths are unit-tested in `tools/tests/harness/check-conventions.test.mjs`.

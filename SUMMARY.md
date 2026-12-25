# Summary: gopurs Incremental Cache SHA-256 Fuzzer, `-race` Hardening, and Conventions

Worktree: `/Users/0x1/Documents/htdocs/blitz-24h/gopurs-cache-fuzz` (branch `blitz-24h/gopurs-cache-fuzz`)

## Key Deliverables

1. **Seeded Incremental Cache SHA-256 Fuzzer (`tools/tests/cache-fuzz.mjs`, `tools/tests/cache/cache-fuzz.test.mjs`)**:
   - Generates multi-module PureScript projects (diamond dependencies, wildcard and aliased selective re-exports, typeclasses, orphan instances, polymorphic specialization relays, native Go FFI, records crossing the 5-field compact threshold, ADTs, `newtype`s, dynamic modules, and alternate entry points).
   - Exercises 28 randomized edit operators (including same-mtime edits, ABI-only Go FFI edits, inline directives, profile/package/overlay/entry/rewrite-limit toggles, module add/rename/remove, and checkpoint reverts) with automatic delta-minimization on failure.
   - Verified across **525 edit steps (539 incremental vs clean SHA-256 + runtime stdout checks)** spanning JS and native hosts, strict `--no-overlay` canonical builds, and active `c1c_overlay` builds.
2. **Real Incremental Cache Bugs Found and Fixed**:
   - **Silent stale-cache miscompilation (`src/Gopurs/Frontend/MuHost.{go,js,rs}`)**: `statFilesPar` returned only `mtimeNs`, letting same-size same-mtime edits bypass `mu` invalidation and produce wrong runtime output (`248` vs `250`). Fixed across JS, Go, and Rust hosts with portable `<mtimeNs>:<ctimeNs>:<ino>:<dev>` tokens plus `"sha256:<hex>"` fallback (`tools/tests/cache/mu-host-stat.test.mjs`).
   - **APFS directory-casing race and empty obsolete dir accumulation (`tools/build-cache/store_snapshot.go`, `tools/build-cache/store.go`)**: Fixed concurrent `os.MkdirAll` racing on `Main/` vs `main/` by pre-creating parent dirs in sorted output order and pruning empty obsolete dirs (`TestCanonicalCaseDirectoryCreationAndEmptyDirPrune`).
   - **Absolute `--ffi` paths and nested `<ffiDir>/<Mod>/<Sub>.go` resolution (`tools/build-cache/session_ffi.go`, `tools/build-cache/store_observe.go`)**: Fixed `filepath.Join` -> `absolute` and added nested path candidates (`TestFFIResolverAbsoluteDirAndNestedModulePath`).
3. **Go Data-Race Hardening (`runtime/`, `tools/tests/runtime/concurrency-race.test.mjs`)**:
   - Fixed `EventLoopWait` `sync.WaitGroup` reuse data race/panic (`runtime/aff_eventloop.go`) using mutex + lazy broadcast channel.
   - Fixed permanent mutex deadlock after panic in `LazyCell.forceSlow` (`runtime/lazy.go`) using `defer c.mu.Unlock()`.
   - Added 8-test concurrent stress suite (`runtime/concurrency_race_test.go`), passing 100% under `go test -race -count=10` (80/80 passes).
   - Audited read-only sibling packages in `/tmp`: `gopurs-avar` passed 10/10 `-race` runs; documented two reproducible concurrency bugs in `gopurs-aff/src/Effect/Aff.go` (fiber start/kill double-close panic and supervisor `WaitGroup` race) with recommended fixes in `CACHE_RACE_REPORT.md`.
4. **Conventions Check (`tools/checks/check-conventions.mjs`, `tools/checks/conventions-baseline.json`, `tools/tests/harness/check-conventions.test.mjs`)**:
   - Enforces module/function size ceilings with debt baseline (26 modules > 800 lines, 95 functions > 120 lines), 3-way FFI parity (17/17 `.js`/`.go`/`.rs`), layer import boundaries, zero symlinks in `tools/`, zero `wave<N>*` names, and zero em-dashes across 297 PureScript modules.
5. **Quiet-Run Script & Detailed Report**:
   - Added executable `bench.sh` for repeatable sequential verification runs and wrote `CACHE_RACE_REPORT.md`.

# Changelog

All notable changes to gopurs are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.9.3]

Patch release on top of `1.9.2` fixing polymorphic typeclass dictionary boxing in `StructGetters`, eliminating quadratic `Rebox_*` downgrades in `LetRecProductUnbox`, and updating the pinned Go stdlib ports (`gopurs-strings`, `gopurs-free`, `gopurs-yoga-json`, `gopurs-spec`).

### Optimizer & Codegen Fixes

- **Polymorphic dictionary `StructGetters` boxing (`Gopurs.Codegen.ModuleDeclarations`, `Gopurs.Codegen.CodeGen`):**
  - Replace the primitive-only `StructGetters` switch with structured Go AST branches delegating every erased dictionary field type through `boxGoExpr` (after erasing generic type parameters via `instantiateGenericGoType`), preserving constructor tags, nullable-pointer ADTs, unboxed records with nested ADTs, typed slices, flat sums, and generic pointer reboxing.
  - Covered by multi-type Release/Dev E2E fixture `tools/fixtures/dict-struct-getter-boxing.purs` (`tools/tests/codegen/dict-struct-getter-boxing.test.mjs`, JS and native-parallel hosts).
- **Recursive product unboxing (`Gopurs.Opt.Loops.LetRecProductUnbox`, `Gopurs.Opt.Loops.LetRecProductUnbox.Types`):**
  - Reject unboxing sites that would downgrade typed `ProductCtor` leaves to `Any` (eliminating O(N^2) `Rebox_*` copy chains in recursive accumulators) and preserve named `Let` identifiers and record types in `rewriteResultProjections` when `returnAsRecord` is active.
  - Covered by `tools/tests/opt/church-sum-letrec-unbox-and-linear-opt.test.mjs` and `tools/tests/opt/church-sum-and-unbox-e2e.test.mjs`.

### Ecosystem Pins & Compatibility

- **Updated library pins:**
  - `gopurs-strings` (`571b1da8f236aba9302a6f15e09c7943bdb90219`): rune-class UTF-8 DFA regex fast path, ECMA-262 `\s`/`\S` RE2 translation, `re2Nullable` guard, O(N) `Split`, and ECMAScript UTF-16 `Trim`/`ToUpper`/`Split`/`JoinWith` parity.
  - `gopurs-free` (`05e7b651f64747cd14ec6df53367b5d7caea4c29`): align `Free` instance names with upstream `purescript-free` v7.1.0.
  - `gopurs-yoga-json` (`7dd52de291978a6c1fa1d12c71ce01b67df8d058`): add `_UnsafeStringify` Go FFI wrapper and align anonymous instance line numbers with `yoga-json` 5.1.0.
  - `gopurs-spec` (`8f48539f4dfa8336aa31243e885be0a4cc68ce83`): align anonymous instance line numbers in `Test.Spec.Tree` and `Test.Spec.Reporter.Base` with upstream `purescript-spec`.
- **Frontend:** `mu` (`f818e5252b31846419d3fddde15cec44327e0b6d`).
- **Optimizer:** `purescript-backend-optimizer` (`fbd303ef210e13de256f7d29a68cc7099b1d741d`).
- **Additional pins:** `purlog` (`ab8023cc7a832726b90942d65002c73085f0842d`), `purust` (`v1.5.0`, `806d8cb0b785941d4de4badd2f5295fcbb1b4bf0`), and `purwgsl-kernel` (`02e55039379c109329509d0278dc1efb75f8a677`, `subdir: kernel`).
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+ reference toolchain).

## [1.9.2]

Patch release on top of `1.9.1` fixing lexical scope tracking across generated Go `switch` blocks in `MultiReturn` and sibling Go AST optimization passes, plus documentation updates.

### Optimizer & Codegen Fixes

- **Raw block brace and switch-case lexical scope tracking (`Gopurs.Ast.Walk`, `Gopurs.Opt.Calls.MultiReturn`, #37):**
  - Add a shared Go-lexer-aware `rawBraceBalance` / `rawBraceDelta` helper in `Gopurs.Ast.Walk` (ignoring braces inside string literals, raw backtick strings, rune literals, and comments) and update `takeBracedGroup` to track raw block headers (`switch ... {`, `if ... {`, `} }`, `} else {`).
  - Fix `MultiReturn.splitLexicalScope` so generated enum and boxed `switch` blocks no longer truncate the lexical scope of multi-return bindings declared before a `switch` (which previously discarded live `___gopurs_mret` slots to `_` and left later references undefined), while keeping sibling `case`/`default` clauses isolated at depth 0.
  - Align `TailReturnPass`, `SliceBce`, `AdtMicroOpts`, `ListProducerFusion`, `CharCodeLoops`, `Int32Loops`, and `ClosureCoalesce` on the shared brace-balance and braced-group helpers.
  - Covered by golden fixture `tests/passing/ValuesAcrossCase.purs` (Release and Dev) and Go-executed unit tests in `tools/tests/opt/multi-return.test.mjs`.

### Documentation

- Clarify in `README.md` and `docs/quickstart.md` that re-running `install.sh` also updates an existing global `gopurs` installation, and link the `polypurs` HTTP Server benchmark table from `README.md`.

### Ecosystem Pins & Compatibility

- **Frontend:** `mu` (`f818e5252b31846419d3fddde15cec44327e0b6d`).
- **Optimizer:** `purescript-backend-optimizer` (`fbd303ef210e13de256f7d29a68cc7099b1d741d`).
- **Additional pins:** `purlog` (`ab8023cc7a832726b90942d65002c73085f0842d`), `purust` (`v1.5.0`, `806d8cb0b785941d4de4badd2f5295fcbb1b4bf0`), and `purwgsl-kernel` (`02e55039379c109329509d0278dc1efb75f8a677`, `subdir: kernel`).
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+ reference toolchain).

## [1.9.1]

Patch release on top of `1.9.0` fixing generic Go `Effect`/`EffectFnAff` FFI return wrapping, normalizing monomorphization instantiations and narrowing incremental `PostPbo` cache wake-ups, and updating the embedded `mu` frontend for instance chains and visible type application (VTA) binder visibility.

### FFI, Frontend & Incremental Cache Fixes

- **Lazy generic Go `Effect`/`EffectFnAff` return wrappers (`Gopurs.FfiBridge.Effects`, `Gopurs.FfiBridge.ImmediateEffects`, `Gopurs.FfiBridge.Render`, #36):**
  - Instantiate generic Go type parameters before validating and rendering `Effect` and `EffectFnAff` FFI wrappers, and recognize type-parameter results as ordinary return values so generic Go effect functions wrap lazily without eager evaluation (covered by `tests/passing/FFIGenericEffects.purs` and `tools/tests/ffi/ffi-generics.test.mjs`).
- **Monomorphization normalization & narrower `PostPbo` wake-up (`Gopurs.Codegen.Monomorphization`, `Gopurs.Driver.Prepare.Persistent.Projected`, `Gopurs.Driver.PostPbo`, `Gopurs.Cache.Modules.Emission`):**
  - Normalize monomorphization instantiations (`normalizeInstantiation`) prior to cold-build rewriting and delta collection so cold builds and lazy projected cache materialization produce identical CoreFn trees and `Wire.hashV2` fingerprints even when static arguments carry phantom row types (e.g., `Run`, `Variant`).
  - Narrow `PostPbo` full-body wake-up to modules downstream of woken declarations and defer lazy CoreFn/backend materialization and `postPboKey` hashing for cached modules until needed (covered by `tools/tests/cache/preparation-persistent.test.mjs` and `tools/tests/opt/post-pbo-demand.test.mjs`).
- **Frontend (`mu` `f818e5252b31846419d3fddde15cec44327e0b6d`, #34, #35):**
  - Bump pinned `mu` from `133e2d6fe90a7ef0463857ecd5c7cc54861bf0f0` to `f818e5252b31846419d3fddde15cec44327e0b6d` for instance chain resolution (#34) and visible type application (VTA) binder visibility (#35), with golden fixture coverage in `tests/passing/InstanceChain.purs` and `tests/passing/VisibleTypeApplications.purs`.

### Ecosystem Pins & Compatibility

- **Frontend:** `mu` (`f818e5252b31846419d3fddde15cec44327e0b6d`).
- **Optimizer:** `purescript-backend-optimizer` (`fbd303ef210e13de256f7d29a68cc7099b1d741d`, preserving top-level `Row` type arguments in `ExprTypeApp`, `ConstrainedType`, and `TypeVar` applications during monomorphization phantom-row erasure).
- **Additional pins:** `purlog` (`ab8023cc7a832726b90942d65002c73085f0842d`), `purust` (`v1.5.0`, `806d8cb0b785941d4de4badd2f5295fcbb1b4bf0`), and `purwgsl-kernel` (`02e55039379c109329509d0278dc1efb75f8a677`, `subdir: kernel`).
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+ reference toolchain).

## [1.9.0]

Minor release on top of `1.8.0` introducing whole-program `Purlog.Demand` tree-shaking and post-PBO pruning with incremental cache wake-up, broad allocation-elimination and loop/container optimization passes (`BoxedHelpers`, `ClosedCallHoist`, `DominatedBranchCse`, `LocalSTArrays`, `LocalSTRefs`, `STStringBuilderFusion`, `STCodePointBuilderFusion`, `SliceBce`, `StepLoopElim`, `ReboxOpt`, `TypeOrdMapStrTree`), the opt-in build daemon and bytes FFI support, incremental cache fuzzing and `-race` hardening, plus updated `mu` and `purescript-backend-optimizer` pins.

### Whole-Program Demand Analysis & Incremental Pruning

- **`Purlog.Demand` pre-mono, post-mono, and post-PBO pipeline (`Gopurs.Analysis.PurlogDemand`, `Gopurs.Driver.PostPbo`, `Gopurs.Driver.Prepare.Persistent.DemandCheck`, `purlog` `v0.1.0`):**
  - Replace the legacy BFS tree-shaker with whole-program semi-naive Datalog demand analysis powered by pinned `purlog` (`ab8023cc7a832726b90942d65002c73085f0842d`), with sound pre-mono and post-mono early-cutoff preservation checks for single-module projected incremental builds.
  - Add a 3-stage post-PBO demand and cache wake-up pipeline for Release `--main` builds backed by shared `PureScript.Backend.Optimizer.PostPboDemand`, persisting unpruned `declRefs` in an optional `postpbo.json` sidecar (`gopurs/post-pbo-v1`) in `tools/build-cache` while retaining unpruned `0..2.json` headers for cross-module inlining (`GOPURS_NO_POST_PBO_DEMAND=1` opt-out; covered by `tools/tests/opt/post-pbo-demand.test.mjs`).

### Allocation Elimination, Loop & Container Optimizations

- **Closures, record reboxing, regex projection, and dominated branch CSE (`Gopurs.Codegen.BoxedHelpers`, `Gopurs.Opt.Calls.ClosedCallHoist`, `Gopurs.Opt.Calls.DominatedBranchCse`, `Gopurs.Intrinsics.RegexMatchProjection`):**
  - Propagate `TypeValue` expectations into composite `Branch`/`Update`/`Let` arguments to eliminate `UnboxRec`/`BoxRec` round-trips, and emit single boxed closures for local non-recursive lambdas with zero direct saturated calls.
  - Hoist lambda-invariant pure closed closure-building calls into deduplicated lazy `sync.Once` module CAFs (`ClosedCallHoist`), hoist pure small duplicated `Branch`/`Update` call arguments (`DominatedBranchCse`), and project `Let`/`EffectBind`-wrapped regex match branches directly onto `matchWholeImpl`.
- **STArray, StringBuilder, CodePointBuilder, BCE, and OrdMap passes (`LocalSTArrays`, `LocalSTRefs`, `PrivateSTRegions`, `STStringBuilderFusion`, `STCodePointBuilderFusion`, `SliceBce`, `StepLoopElim`, `ReboxOpt`, `LinearOrdMapOwned`, `runtime/ordmap_strtree.go`):**
  - Scalarise non-escaping local `STArray` and `STRef` allocations, type and pre-size `PrivateSTRegions` slices with zero-copy terminal `unsafeFreeze`, fuse non-escaping `STArray String`/`CodePoint` pipelines directly onto `StringBuilder` and stack-buffered `CodePointBuilder`, and lower `Data.Array.ST.Partial.peek`/`poke` and curried `Data.Array.index`/`unsafeIndex` directly in `O(1)`.
  - Add sliding-window `SliceBce` bounds-check elimination, SWAR mixed UTF-8 string fast paths, `StepLoopElim` for PBO-inlined `tailRec` loops, `ReboxOpt` dead CAF DCE and `sync.Once` hoisting, iterative slabbed `List` reboxing, flat single-constructor ADTs, `alaF` bool folds, and the compact persistent AVL `TypeOrdMapStrTree` tier.

### Build Daemon, Cache Hardening & Correctness Fixes

- **Persistent daemon, bytes FFI, and cache/concurrency hardening (`Gopurs.Host.Daemon`, `tools/build-cache/`, `tools/tests/cache/cache-fuzz.test.mjs`, `tools/checks/check-conventions.mjs`):**
  - Integrate the opt-in persistent Unix-socket build daemon, native bytes FFI support, and a seeded incremental SHA-256 cache fuzzer alongside `MuHost.statFilesPar` ctime/inode/device/sha256 fallback, APFS directory casing canonicalization, and deterministic output directory/comment pruning in `tools/build-cache`.
  - Harden `EventLoopWait` reuse and `LazyCell` panic unlock under `-race`, align UTF-16 `split`/`toUpper`, ECMAScript `Math.pow`/`round`, `intClampFloat` (`+/-Inf` clamping), normal-return exit codes, and UTF-8 BOM (`U+FEFF`) string literal escaping across all hosts, and add the `check-conventions.mjs` structural guardrail.

### Ecosystem Pins & Compatibility

- **Frontend (`mu` `133e2d6fe90a7ef0463857ecd5c7cc54861bf0f0`):**
  - Escape lone UTF-16 surrogates in Rust `Host.rs` and `Pure.escapeJsonString` (compatible with `purust` `v1.0.0`), make Go host GC/`GOMEMLIMIT` Linux/cgroup-aware, harden `Prim.Row.Union`/`Prim.Row.Nub`, `EscapedSkolem`/`TransitiveExportError`/`TransitiveDctorExportError`, backtick operator precedence, `-0.0` sign bit preservation, and `.mu-cache` source-set invalidation.
- **Optimizer (`purescript-backend-optimizer` `33a0496daf4dc24b0dc29333d7818f88e38a4028`):**
  - Add shared `PostPboDemand` pruning, `Purlog.Iteration` 0-CFA whole-program constant-argument specialization (`WholeProgramCfa`), algebraic reflexive folding, trivial field projection, alpha-equivalent branch fusion, post-inlining identity constructor collapse, and IEEE-754/Int32/Euclidean `intMod`/`EffectBind` soundness fixes.
- **Additional pins:** `purlog` (`ab8023cc7a832726b90942d65002c73085f0842d`), `purust` (`v1.5.0`, `806d8cb0b785941d4de4badd2f5295fcbb1b4bf0`), and `purwgsl-kernel` (`02e55039379c109329509d0278dc1efb75f8a677`, `subdir: kernel`).
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+ reference toolchain).

## [1.8.0]

Minor release on top of `1.7.0` introducing automatic 3-tier adaptive CPU/GPU execution routing (`AutoPar`, `AutoGpu`, `ForkJoinRec`, `ParParallel`), zero-allocation owned array and constant CAF pipelines, codegen and optimizer soundness fixes for recursive direct-effect workers, closure hoisting, and uncurried abstractions inside workers, plus strengthened CI verification.

### Adaptive Parallelism & GPU Routing

- **3-tier CPU/GPU routing (`Gopurs.Intrinsics.ArrayIntrinsics.{AutoPar,AutoGpu,ExplainRouting}`, `Gopurs.Runtime.Gpu`, `runtime/array_par.go`):**
  - Automatically parallelize eligible pure `Data.Array` maps, folds, `ST.run` array loops, and pure `Control.Parallel` `Aff` array traversals (`Gopurs.Intrinsics.ParParallel`) across Go goroutines with `go test -race` safety.
  - Plan eligible Tier-3 WGSL compute kernels via pinned `purwgsl-kernel` (`02e55039379c`, `subdir: kernel`) with zero-CGo runtime dispatch, `--no-gpu` zero-overhead opt-out, `--explain-routing` diagnostics, and automatic CPU fallback.
  - Lower pure divide-and-conquer self-recursive workers to bounded-depth goroutine fork-join (`Gopurs.Opt.Calls.ForkJoinRec`) and support native unboxed `Float32` storage for dense numeric pipelines.

### Array, Record & Compiler Optimizations

- **Zero-allocation array pipelines and constant CAFs (`Gopurs.Opt.Linear.OwnedArrayPipelines`, `Gopurs.Opt.Linear.ConstArrayCafs`):**
  - Reuse uniquely owned slices in place (`__own` companions and local fresh-buffer `updateAt`) while preserving persistent semantics under aliasing.
  - Emit on-demand native typed companions (`___nat`) for same-module constant array and record CAFs, and eliminate intermediate `GoSpineArg` wrapper allocations in `Gopurs.Codegen.CallAnalysis`.

### Codegen & Optimizer Correctness Fixes

- **Recursive direct-effect workers (`Gopurs.Codegen.BindingExprs.Recursive`):**
  - Keep `Call_` bindings and pre-declared local `Exec_local_` variables in scope when recursive `Effect`/`ST` workers make non-immediate recursive calls inside callback or thunk branches (`tools/tests/codegen/direct-effect-recursive-non-immediate.test.mjs`).
- **Closure capture analysis (`Gopurs.Opt.Calls.ClosureCoalesce.Hoist`):**
  - Track `GoRef (LocalReference _)` references in closure capture and non-escaping analyses so hoisted scalar-capture closures never drop referenced local worker variables.
- **Uncurried abstractions inside workers (`Gopurs.Codegen.FunctionExprs`, `Gopurs.Codegen.BindingExprs`):**
  - Restrict top-level `Call_<mod>_<name>` lifting of `UncurriedAbs` (`mkFn2`..`mkFn10`) to true zero-capture top-level bindings (`depth == 0`, empty `bound`, not already in `moduleFunctions`), and reset `depth` and `tcoIdent` in partial constructor/worker inlining (`tools/tests/codegen/uncurried-abs-in-worker.test.mjs`).
- **Immediate effect combinators & host JSON escaping (`Gopurs.Opt.Effects.ImmediateEffectCombinators`, `Gopurs.Frontend.MuHost.{rs,go}`):**
  - Always invoke pure-context action thunks in `voidLeft`, `stWhile`, `stUntil`, and `apply` lowering instead of leaving `Let`-wrapped effect thunks unexecuted (`tools/tests/opt/immediate-effect-combinators.test.mjs`).
  - Escape lone UTF-16 surrogates as `\uXXXX` in the Rust (`&RawString`) and Go (WTF-8) `MuHost` `escapeJsonString` implementations for byte-identical cross-host CoreFn JSON parity.

### CI, Packaging & Ecosystem Pins

- **Frontend (`mu` `514bbc2c653b8738da64820d7c60bd5793c40202`) & Optimizer (`purescript-backend-optimizer` `b3244b25810a4cb96c377eae5949c5d946c5518f`).**
- **Rust bootstrap host (`purust` `v1.0.0`, `bd66c3adb56bbb83d39f763486b4efef34285a8c`) & WGSL kernel library (`purwgsl-kernel`, `02e55039379c109329509d0278dc1efb75f8a677`, `subdir: kernel`).**
- **CI guardrails & Nix shells (`.github/workflows/{ci,publish}.yml`, `flake.nix`, `tools/build/emit-go-probe-output.mjs`, `tools/ci/private-corpus-gate.mjs`):**
  - Verify a full `go build ./main` + `--version` on the 614-module self-compiled compiler corpus in CI (`--verify-build`), expose `purs-official` on `PATH` inside Nix devShells for Spago compatibility, add optional sanitized external validation gating ahead of draft release and publication, and align `polypurs` benchmark guardrails and `docs/internals/module-map.md` (297/297 modules).

## [1.7.0]

Minor release on top of `1.6.0` transitioning the shipped standalone `gopurs` native compiler binary to the Rust-compiled host (built with `purust` and linked in-process with the Go `c-archive` helpers), adding persistent array/HAMT map and string rope/builder runtime optimizations, saturated `ArrayConcat` and `ArrayEquality` codegen intrinsics, CoW/hardlink compiler binary digest caching, updated `mu` and `purescript-backend-optimizer` pins, and 3-platform Rust-hosted CI qualification.

### Rust-Hosted Native Compiler & Build Pipeline

- **Rust native compiler build via `purust` (`Cargo.toml`, `src/**/*.rs`, `tools/build/build-native-rust.sh`, `tools/build/prepare-go-carchive.mjs`, `tools/build/setup-rust-bootstrap.mjs`):**
  - Compile the unified `mu + purescript-backend-optimizer + gopurs` compiler to a standalone native Rust binary while linking the existing `tools/ffi-gen`, `tools/build-cache`, and `tools/c1c` Go helper packages in-process via `go build -trimpath -buildmode=c-archive` (`libgopurs_go_helpers.a`).
  - Switch `npm run build:native` to `tools/build/build-native-rust.sh` (retaining `npm run build:native:go` for the Go self-hosted path), update `tools/build/embed-runtime.mjs` to emit `Source.rs` and `Simd.rs` alongside the JS and Go runtime bundles, and untrack generated `src/Gopurs/Runtime/Source.rs` consistently with `Source.js` and `Source.go`.
  - Wire 3-platform Rust-hosted builds (`linux-amd64`, `linux-arm64`, `darwin-arm64`) into `.github/workflows/ci.yml` with pinned `purust` (`452b964c0b0734d6df9750a32c0dfcaea2aebd30`) and `purust-*` libraries, plus `tools/build/emit-go-probe-output.mjs` so Go `-race` probes (`preparation-native`, `native-go-code`, and `TestPipelineNative`) run directly against Go emitted by the Rust-hosted binary.
  - Enable single-shot batch mode (`MuHost.enableBatchMode`) and fast clean exit (`Main.exitSuccess`) in one-shot compilations, and cache running-executable SHA-256 digests across CoW clones and hardlinks in `tools/build-cache/{compiler,store_digests}.go` to avoid re-hashing the native binary on every build.

### Runtime & Codegen Optimizations

- **Persistent arrays, ordered maps, and string rope/builder runtime (`runtime/array.go`, `runtime/ordmap_{core,oa_int,strshort,tx_int,tx_str}.go`, `runtime/string.go`, `runtime/string_builder.go`, `runtime/value.go`):**
  - Add persistent array, ordered-map, and string rope/builder fast paths with full Go `-race` coverage in `runtime/persistent_map_and_array_test.go`.
- **Saturated array intrinsics & FFI bridge (`src/Gopurs/Intrinsics/ArrayConcat.purs`, `src/Gopurs/Intrinsics/ArrayEquality.purs`, `src/Gopurs/Codegen/CallExprs.purs`, `src/Gopurs/FfiBridge/Values.purs`):**
  - Lower saturated `Data.Semigroup.concatArray` directly to native homogeneous slice appends or `gopurs_runtime.ConcatArrayPair` (preserving specialized `TypeStringArray`/`TypeInt32Array`/`TypeIntArray`/`TypeFloatArray` carriers without boxing into `[]Value`).
  - Expand `ArrayEquality` fast paths for specialized scalar array carriers and lower `[]gopurs_runtime.Value` FFI arguments via `gopurs_runtime.ArrayValues`.

### Ecosystem Pins & Documentation

- **Frontend (`mu` `2b38143ba5d95d2684376741d33b8b290f35f020`):**
  - Add Rust host FFI (`Cargo.toml`, `src/Mu/FFI/Host.rs`, `scripts/build-rust.sh`) and capture-avoiding `CFForAll` substitution fixes in `Mu.Check`, `Mu.CoreFn.Types`, and `Mu.Type.Types`.
- **Optimizer (`purescript-backend-optimizer` `b3244b25810a4cb96c377eae5949c5d946c5518f`):**
  - Update Rust host FFI modules (`BoundedMemo.rs`, `Cache.rs`, `CoreFn/Json*.rs`, `CoreFn/Usage.rs`, `FfiSupport.rs`, `Monomorphize.rs`, `NativeMaps.rs`) with zero semantic changes to the PureScript optimizer passes.
- **Rust bootstrap host (`purust` `452b964c0b0734d6df9750a32c0dfcaea2aebd30`):**
  - Pinned in `bootstrap-sources.json` alongside its pinned `purust-*` FFI library manifest.
- Pinned TAST compiler revision: `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`.
- Updated `README.md` with Rust-hosted `b8x` cold and incremental charts (`docs/assets/bench-b8x-inc-*.svg`), `googoo` comparison charts, and pipeline/parallelism diagrams (`docs/assets/gopurs-funnel.png`, `docs/assets/gopurs-parallel.png`).
- Verified locally on `darwin-arm64` (Go 1.27.5, Rust-hosted `bin/gopurs-native`): `polypurs` `benchmark-guard` (`143/143` oracles PASS, `0` failures, `49/143` zero-allocation cases, `16,461,113 B/op` = `0.99x` baseline, Release cold `2.41 s` backend / `5.64 s` total, Release warm `0.96 s` backend / `1.08 s` total, `--dev` cold `1.27 s` backend / `2.85 s` total, `G/C 2.02x`, `mu/C 2.18x`, `Q4/C 5.17x`), `tools/ci` (`69/69`), `runtime` (`38/38` incl. `simd-kernels` and `persistent_map_and_array_test.go` with `-race`), `test:cli` (`33/33`), `test:profiles`, `test:ffi` (`39/39`), `test:ffi:package`, `ffi-immediate-arguments-e2e`, `test:cache`, `test:cache-codecs`, `test:launcher`, `test:runner` (`92/92`), `test:identity` (`8/8`), `bootstrap-inputs` + `build-native` (`19/19`), `preparation-native` + `native-go-code` (`-race`), `go test -race ./...` across `tools/{build-cache,c1c,ffi-gen}`, `check:docs`, `test:package`, `gen-readme-charts.mjs --check`, `format:check`, and `release-smoke.mjs` (`javascript` and `native` hosts).

## [1.6.0]

Minor release on top of `1.5.0` delivering major end-to-end compile-time improvements in both Release and `--dev` profiles without sacrificing runtime or allocation performance, strict JS/native/parallel PBO cache parity, and updated `purescript-backend-optimizer` and `mu` pins. On the 2,711-module `b8x` compilation benchmark (`Test.Main`, 3-round median), Release total time drops from `28.17 s` (`0.58x JS`) to **`22.29 s` (`0.46x JS`, `-20.9%`)** with backend compilation cut `-42.2%` (`13.77 s` -> `7.96 s`), `--dev` improves to **`9.31 s` (`0.19x JS`)**, self-hosted 597-module backend compilation drops from `57.8 s` to **`32.6 s`**, and `polypurs` `AppWip` (143 benchmarks) passes `benchmark-guard` with zero regressions (`49/143` zero-allocation cases, `16.44 MB/op` total heap allocations, `G/C 1.85x`, `mu/C 1.99x`, `Q4/C 4.63x`, Release cold `3.26 s`, `--dev` cold `1.51 s`).

### Compilation Performance & Codegen

- **Eliminate `O(2^D)` `WithFunctionData` codegen blowup (`Gopurs.Ast.GoFunctions`, `Gopurs.Codegen.FunctionExprs`, `Gopurs.Codegen.EffectExprs`, `Gopurs.Ast.Printer`):**
  - Exclude empty `{}` records from native-record dual emission and share a single `__native_fn_*` / `__native_act_*` implementation across boxed and native entries for non-leaf closures and actions, reducing emitted Go on `b8x` from `20.76 MiB` to `15.45 MiB`.
- **Single-pass Go-AST feature gating and `--dev` fast-path (`Gopurs.Codegen.DeclFeatures`, `Gopurs.Codegen.CodeGen`, `Gopurs.Cache.Modules.Emission`):**
  - Compute a single conservative bitmask over module Go declarations so inapplicable Go-AST passes skip in `O(1)`.
  - Thread `devMode` through `PreparedModule` to skip Release-only Go-AST optimization passes, `RecordConsumer`, `ClosedIndexedFolds`, `CodePointFold`, `RecordReadGroups`, and `Int32Loops.collapseDecls` in `--dev` (`-28%` cumulative `--dev` codegen time, Release output bit-for-bit unchanged).
- **General monomorphization barriers (`Gopurs.Codegen.Monomorphization`):**
  - Exclude parameterized typeclass dictionary factories (`collectDictFactories`), `Data.Generic.Rep.Generic`-constrained helpers (`collectGenericConstrained`), and bindings carrying positive `@inline` directives (default or module-header) from upstream cross-module cloning while preserving full higher-order specialization for profunctor optics, MTL, and streams.
- **Compiler pipeline, optimizer, cache, and Go tooling improvements:**
  - Optimize `tools/c1c`, `tools/build-cache`, and `tools/ffi-gen` (and rebuild `tools/ffi_gen.wasm` with Go 1.27.5), plus `Gopurs.Cache.{TypeMemo,Wire}`, `Gopurs.Metadata.{SharedContainerUsage,SharedRecordLayout}`, and `Gopurs.Codegen.Emission`.
  - Unwrap identity `Data.Ordering` cases in `Gopurs.Intrinsics.MapOps.OrdHelpers` so scalar and tuple `Ord` recognition handles inlined `Data.Tuple.ordTuple` uniformly.
  - Preserve uniquely-declared, non-escaping apply-only local closures in `Gopurs.Opt.Calls.ClosureCoalesce` so direct Go-level unboxing (`native_local_functions.go`) inlines and stack-allocates them without `FuncCapInt*` boxing.
  - Support native non-scalar accumulators in `ListOps.Foldl` and `FoldableOps.FoldM`, tighten `STArrayLoops.SliceParams` ping-pong swap soundness, propagate `MMLet` in `ArrayOps.firstJustType`, and preserve strict GHC `purs` guard syntax in `DirectEffects` and `CallExprs`.

### Frontend (`mu`) & Optimizer (`purescript-backend-optimizer`) Pins

- **PBO (`15eee6b5932724737a50764109f8db8162c08ef8`):**
  - Fix parallel vs sequential `reads.directives` observation parity in `Semantics.addStop`, `Observation.directive`, and `Builder.combinedDirectiveLookup` (verified bit-for-bit across `js`, `native-sequential`, and `native-parallel`).
  - Add monotonic `Analysis.capture`, directed inline-weight budgeting in `Semantics`, `isCheapPartialApp`, `coreForeignArity`, `isPureConstructorOrNewtype`, `TypeSubstitution` / `typeSubst` scoping fixes, and absolute `ffiDir` resolution in `FfiSupport.go`.
  - Remove unsound `SemLet` floating across `SemRef` first arguments in `Semantics.evalApp` (preserving `ST.run` region containment and local producer scoping), align multi-app spine inlining with `shouldInlineExternApp` for small local-`LetRec` helpers, and prevent `shouldInlineLet` from duplicating multi-use non-call effect abstractions (`UncurriedEffectAbs` and `EffectDefer`, preserving callback reference identity across `EventEmitter.on`/`off`).
- **Frontend (`mu` `59d4d522a363f07b1869dabd1fdd9c0f4c054479`):**
  - Subtract right-hand `Prim.Row.Union` fields from the right in `Mu.Type.Entailment` to preserve duplicate-label ordering.
- Pinned TAST compiler revision: `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`.

### Qualification & Documentation

- Refreshed `README.md` charts (`docs/assets/bench-*.svg`, 151 runtime benchmarks and updated `b8x` compilation figures) and `docs/internals/module-map.md` (`289` modules).
- Verified locally on `darwin-arm64` (Go 1.27.5): 2-stage self-hosted fixed-point bootstrap (`0 bytes diff`), `runtime` (38/38 incl. `simd-kernels`), `codegen`, `opt`, `cache`, `ffi`, `harness`, and `cli` test suites, `test:package`, `test:ffi:package`, all 412 Release + 412 `--dev` passing fixtures and 9 Release + 9 `--dev` package fixtures, `go test -race ./...` across `tools/{ffi-gen,build-cache,c1c}`, `check:docs`, `gen-readme-charts.mjs --check`, `format:check`, and `polypurs` `benchmark-guard` (`143/143` oracles PASS, `0` failures, `49/143` zero-allocation cases, `0.99x` total heap allocations vs baseline).

## [1.5.0]

Minor release on top of `1.4.0` adding general-purpose Church-encoded sum unboxing, `let rec` product unboxing, linear loop record-field promotion, autonomous `mu` / PBO / FFI compatibility fixes across all 54 `gopurs-*` libraries, and updated library pins covering the full 54-repository CI and Go FFI overhaul.

### Compiler & Optimizer

- **Church-encoded sum & `let rec` unboxing (`Gopurs.Ast.ChurchSum`, `Gopurs.Codegen.ChurchSumExprs`, `Gopurs.Opt.Loops.LetRecProductUnbox`):**
  - Lower closed Church-encoded sums (open variants, tagless final / MTL interpreters, profunctor optics, existential folds) to compact tagged Go structs with direct switch dispatch.
  - Unbox `let rec` product/record accumulators and promote loop-carried record fields cleanly in `LinearLoopRecordState`, `LinearLoopSlices`, and `SliceLoopFusion`.
- **Frontend (`mu` `61f95749c55d4bbe56d04cb8d2e28e1028e19fbd`) & PBO (`6e9753266cf6058986812f4e69d676be035474f4`):**
  - Generalize built-in `Reflectable` synthesis (`Prim.Boolean`, `Prim.Ordering`, `Prim.Int`), `Prim.Row.Union` field unification, `Prim.Int.{ToString,Add,Mul,Compare}` functional-dependency improvement, local wildcard type signatures, and canonical WTF-8 lone-surrogate handling in `mu`.
  - Fix lexical shadowing in `PureScript.Backend.Optimizer.Monomorphize` (`ExprAbs`, `ExprLet`, `ExprCase` binders), add branch/dict/let passes, preserve materialized `deps` across pending `ExprRewrite` nodes in `PureScript.Backend.Optimizer.Semantics.freeze` and `Convert.toExternImpl`, align curried `Func` unification from the left in `PureScript.Backend.Optimizer.Substitute.unify`, and restore Dev-profile `ExternDict` member resolution heuristics.
- **Autonomous build, FFI, toolchain, and codegen fixes:**
  - Bump the pinned Nix Go toolchain in `nix/toolchains.nix` and `tools/ffi-gen/go.mod` from `1.27.0` to `1.27.5` and rebuild `tools/ffi_gen.wasm` so `go/internal/gcimporter` decodes Go 1.27.5 export data (version 5) on CI and user hosts.
  - Admit inlined `.decodeJson` projections in `Gopurs.DecoderSchemas.Admission` and resolve module-local pure dictionary bindings in `Gopurs.Opt.Fusion.ArrayTraverseConst` for full Haskell `purs` and `mu` parity.
  - Guard `TypeValue` fast paths in `Gopurs.Intrinsics.ArrayEquality` when array operands are typed Go slices.
  - Thread `nextId` across `TypeInt32Array` / fallback branches in `Gopurs.Intrinsics.ArrayIntrinsics.Uncurried` (`emitInlineFoldrLambda`) to prevent duplicate Go `end_branch_N:` labels.
  - Normalize root package paths (`""` -> `"."`) and decode version-range dependency objects in `Gopurs.Frontend.SpagoSources`, and rename internal Go structs/helpers in `Gopurs.Frontend.MuHost` to avoid collisions with `Mu.FFI.Host`.
  - Update runtime/codegen/opt unit tests to accept standard Go `package` declarations across all refactored `gopurs-*` FFI files.

### Libraries & Ecosystem Pins

- Updated `bootstrap-sources.json` (all 51 core libraries plus `support.argonaut-codecs`) and `spago.yaml` (`backend-optimizer`, `mu`, `st`, `unsafe-coerce`) to the refactored library revisions with idiomatic `gofmt`-clean Go FFI, standalone tests, and GitHub Actions CI across all 54 `gopurs-*` repositories.
- Pinned TAST compiler revision: `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`.
- Verified locally on `darwin-arm64`: 2-stage self-hosted fixed-point bootstrap (`0 bytes diff`), `test:runner`, `test:ffi`, `test:cli` (33/33 JS/native byte-identical), runtime/codegen/opt suites, `check:docs`, `format:check`, and `benchmark-guard` (143/143 oracles, 0.99x total heap allocations vs baseline).

## [1.4.0]

Minor release on top of `1.3.0` delivering broad general-purpose codegen,
runtime, SIMD, and interprocedural optimization passes, integrated `polypurs`
CI compile/allocation/runtime guardrails, and a full maintainability overhaul
across `runtime/`, `src/`, `tools/`, `tests/`, and documentation. Across the
146-benchmark suite (`polypurs`, `GOGC=800`, PGO disabled), `gopurs` reaches
**146/146 Stable**, **Total `22.84 ms` (`0.93x C`)**, geometric mean
**`1.17x C`**, median **`1.34x C`**, arithmetic mean **`1.47x C`**, worst-case
`Q4/C` **`5.13x`**, and **`14.0x` faster than `purs` JS (`0.071x /JS`)**, with
`0 bytes diff` across 2-stage self-hosted fixed-point bootstraps.

### Performance

- **Native SIMD kernels & loop vectorization (`Gopurs.Opt.Loops.SimdLoops`,
  `runtime/simd_*.{go,s}`):**
  - Emit native arm64/amd64 assembly SIMD kernels with exact scalar fallbacks
    for counted slice loops (DAXPY, 2D nearest-neighbor argmin, wrapping `int32`
    sum, add-const, and `FillInt64`), including flat `safeIndex` alias tracking.
- **Interprocedural `STArray` & `Int32` specialization
  (`Gopurs.Opt.Linear.STArrayLoops.*`, `Gopurs.Opt.Loops.Int32Loops.*`):**
  - Add dual-tier `[]int32`/`[]int64` `STArray` storage, interprocedural slice
    parameter specialization (`SliceParams`), `AllInt32` hoisting out of loops,
    read-only `STArrayThawInts` aliasing, `STArrayUnsafeFreeze` &
    `GoCachedValue` dual-closure specialization, and IIFE-free `__i32` loop
    lowering with modular arithmetic tree collapsing.
- **Compact `OrdMap`, string, and arena passes
  (`Gopurs.Opt.Linear.LinearOrdMapOwned.*`, `Gopurs.Opt.Linear.InterpreterArena.*`,
  `Gopurs.Opt.Linear.OwnedListLoops.*`, `Gopurs.Opt.Fusion.*`,
  `Gopurs.Opt.Calls.*`):**
  - Add compact bitset dense `Int` maps, 24-byte `TypeOrdMapTinyStrInt`,
    short-string typed and packed `uint64` key tiers, noscan tuple maps,
    zero-copy `OrdMapLookupSlotIntPtr` single-probe lookup+insert fusion, and
    loop-invariant read-only map view hoisting (`ShortStrHoist`).
  - Add `InterpreterArena` with `StepFold` known-tag partial evaluation and
    pooled deep-overflow stack reuse, `LinearRecordState` pointer-mutating
    companions and `GoFor` record-state promotion, `SlabLoops` counted-loop
    exact slab pre-sizing and outer-loop scalar slab reuse, `AdtMicroOpts`
    reflexive `Eq` pointer-identity fast paths and flat-`Maybe` branch collapse,
    `SmallLoopClean`, `ClosureCoalesce` scalar-capture lifting,
    `SliceProducerFusion` stack-backed `___gopurs_into` buffers,
    `StringWriterSpec` streaming `*StringBuilder` companions, `TailDrain` bulk
    subslice/prepend lowering, and interprocedural `AsciiVersion` / `SpanFastScan`
    byte-level string lowering.

### Added

- **CI benchmark & compile-time guardrails (`npm run check:bench-guard` /
  `tools/ci/benchmark-guard.mjs`):** automated CI job and local command checking
  cold/warm Release and `--dev` compile times, incremental cache reuse, emitted
  Go total/max file sizes, deterministic per-case heap allocations, and
  same-runner `macro40` C11 `-O3` runtime ratios with per-host baselines
  (`tools/ci/polypurs-baseline.json`).
- **Disposable quick-try instructions (`README.md`):** added a `Try it and
  delete it (no global install)` section installing into `/tmp/gopurs-try`.

### Changed & Refactored

- **Codebase maintainability overhaul:**
  - Modularized `runtime/` into 46 focused `<960`-line Go/assembly files and
    removed 17 verified zero-caller dead functions.
  - Organized `src/Gopurs/` into cohesive packages, extracted shared
    `Gopurs.Ast.Walk` and `Gopurs.Opt.IrSyntax` combinators (`-4,585` net lines
    of duplicated traversals), decomposed oversized compiler modules and
    mega-functions into 31 focused submodules (shrinking `bin/gopurs.js` to
    `12.7 MB`, cleanly under the `25 MiB` npm package limit), and updated
    `docs/internals/module-map.md` (281 modules).
  - Reorganized `tools/tests/` into 7 domain subdirectories (260 Node suites
    including `tools/ci/`), replaced chronological `wave*`/`wip3*` test names
    with domain names, enforced Prettier formatting across all JS tooling and
    tests, split `tools/release/release-flow.mjs` and 6 large Go tool files in
    `tools/{ffi-gen,c1c,build-cache}/`, and regenerated the README runtime SVG
    charts with 146-benchmark v7 baselines.

### Fixed

- **amd64 SIMD & vet hygiene:** use unaligned `MOVUPD` in amd64
  `argMinDistSq2DFloat64Asm` and fix amd64 `MOVQ` vet warnings.
- **Optimizer soundness & codegen edge cases:** preserve sole-reader blank
  discards in `SmallLoopClean` (`--dev` void poke), fail closed on variadic
  `append(res, xs...)` spread in `SliceProducerFusion`, emit explicit Go block
  braces for fused `JoinWith` loops in `StringWriterSpec`, check enclosing
  return type before sealing inline `GoFor` returns in `LinearOrdMapOwned`, add
  monomorphic `CallerAsciiState` signatures in `AsciiHoist` for self-hosted
  bootstrap, switch `collectInt32FnData` to `O(N)` list accumulation without
  double-traversing `GoRecordUpdateStatic` fallback arms, and update
  `bin/setup` to invoke `tools/build/setup-libraries.mjs`.

### Source Pins & Compatibility

- Source pins:
  - `purs-tast`: `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
  - `mu`: `0x000000000000000000001/mu@b30ef7114fafd6c39be1f984e203472560ad8952`
  - `purescript-backend-optimizer`: `0x000000000000000000001/purescript-backend-optimizer@82e397bb41bd4e6ee8c02c16009fc0ddeadd7471`
  - `gopurs-ordered-collections`: `0x000000000000000000001/gopurs-ordered-collections@118c6d975c0f57ca1101efd129e553bf7247f21d`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain).

## [1.3.0]

Minor release on top of `1.2.0` delivering five waves of general,
semantics-preserving codegen, runtime, and optimizer passes across `gopurs`,
`purescript-backend-optimizer`, `mu`, and `gopurs-ordered-collections`. Across
the expanded 146-benchmark suite (`polypurs`, `GOGC=800`, PGO disabled),
`gopurs` reaches **146/146 Stable**, **Total `24.34 ms` (`0.99x C`)**,
geometric mean **`1.47x C`**, median **`1.47x C`**, and **`13.2x` faster than
JavaScript**, with `0 bytes diff` across 2-stage self-hosted fixed-point
bootstraps.

### Performance

- **Direct native effects & zero-closure control flow (`Gopurs.DirectEffects`,
  `Gopurs.LoopCodegen`, `Gopurs.InlineArrayLoops`, `Gopurs.ValueArrayLoops`):**
  - Emit direct Go-returning `Exec_*` native workers for `Effect`/`ST`
    functions and `Exec_local_*` lifted local bindings, eliminating intermediate
    effect-thunk allocations across nested `do` chains and `whileE`/`forE`
    loops.
  - Add multi-return SSA join-point flattening, single-call TCO inlining,
    tail-return temp elimination, beta-reduction of bare lambdas, top-level
    loop IIFE flattening, and single-closure `IntFnChain` fusion.
  - Generalize `STArray` unboxed `int64` / `int32` loop passes (including
    4x-unrolled `int32` thaw, `STArrayRangeInt`, and in-place record field
    mutation via `STArray`), `ArrayEq` devirtualization, `ValueArrayLoops`, and
    `Array.traverse` fusion for `StateT Identity`.
- **Linear ownership, slabs, and container fusion (`Gopurs.LinearArraySnoc`,
  `Gopurs.LinearStringBuilder`, `Gopurs.LinearOrdMapOwned`,
  `Gopurs.OwnedListLoops`, `Gopurs.ListProducerFusion`, `Gopurs.SlabLoops`,
  `Gopurs.CatamorphismFusion`, `Gopurs.EndoWorkers`):**
  - Hoist bump-allocated slabs across recursive constructor loops, SCC clusters,
    and records/structs with scoped arena reset and `ClosedAdtHoist` for
    constant closed ADT allocations.
  - Fuse linear `Array.snoc` builders, stack-allocated `strings.Builder`
    concatenation loops (`LinearStringBuilder`), `Concat` + `Member` folds,
    `CharCodeLoops` / `StringOps` char-map folds, pure-ASCII companion fast
    paths with cached-ASCII `charAt`, and `List.reverse`-builder `foldl` /
    `OwnedListLoops` / `ListProducerFusion` / `CatamorphismFusion`.
  - Add owned open-addressed `OrdMap` fast paths for `Int`, `String`, and
    `Tuple Int Int` keys (`gopurs-ordered-collections@118c6d9`,
    `Gopurs.LinearOrdMapOwned`), dense/flat `OrdMapIntTx`, compact AoS
    hash-tagged `ordStrOAMap`, unboxed `Map.foldlImpl`, and generic LIFO /
    flag-bitset overlays with nil-base lazy peek.
- **Typed runtime & optimizer improvements (`runtime/runtime.go`,
  `purescript-backend-optimizer@82e397b`, `mu@b30ef71`):**
  - Introduce `TypeTypedArray` (`[]int64`, `[]float64`, `[]string`, `[]bool`)
    for zero-copy typed array boxing/unboxing across FFI boundaries while
    preserving opaque `*[]Value` slices.
  - Add branchless `<4*b` `IntModPos64` fast path, `EndoWorkers` accumulator
    promotion, `Eq` direct workers, and post-inlining PBO/TAST IR recognizers
    maintaining full `mu` vs `purs-tast` optimization parity.

### Fixed

- **32-bit `zshr` semantics (`PureScript PR #4597`):** keep `IntZshr` within
  signed 32-bit `Int` range (`tests/passing/ZeroFillShiftRight.purs`).
- **Typed array & sort compatibility (`runtime/runtime.go`,
  `Gopurs.ArraySort`):**
  - Handle `TypeTypedArray` in `ValueSlice` while preserving opaque `*[]Value`
    fallbacks (`unsafeCoerce`).
  - Align `ArraySort` dynamic sort path with `slices.SortStableFunc` matching
    `gopurs-arrays` `SortByImpl` comparison ordering.
- **Outer type preservation & fold seeds:** preserve concrete outer types
  across inner polymorphic annotations, keep multi-constructor sum seeds boxed
  in inline array folds, and reset lazy LIFO peek across switch cases.
- **Split-package emission test probe (`tools/release/release-quality.mjs`):**
  match monomorphized `Call_Effect_Aff_forkAff__<id>` symbols and inherit the
  upstream `go` version directive from generated `go.mod`.

### Source Pins & Compatibility

- Source pins:
  - `purs-tast`: `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
  - `mu`: `0x000000000000000000001/mu@b30ef7114fafd6c39be1f984e203472560ad8952`
  - `purescript-backend-optimizer`: `0x000000000000000000001/purescript-backend-optimizer@82e397bb41bd4e6ee8c02c16009fc0ddeadd7471`
  - `gopurs-ordered-collections`: `0x000000000000000000001/gopurs-ordered-collections@118c6d975c0f57ca1101efd129e553bf7247f21d`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain).

## [1.2.0]

Minor release on top of `1.1.2` delivering major compilation speedups and
memory reductions on large PureScript codebases (`mu` CSE float gating, PBO
phantom-row erasure, bounded specialization keys, `O(N)` dead-continuation
quoting, and fanout-bucketed Go package coalescing), new CLI flags
(`--output`, `--verbose`, `--quiet`), improved diagnostics and `--watch`
coverage, and an end-to-end unattended release workflow (`npm run release`).

### Added

- **End-to-end unattended release runner (`npm run release` /
  `tools/release/release-flow.mjs`):** interactive-start, autonomous-finish
  release flow under `caffeinate -i` on macOS with Git signing dry-run
  verification (supporting repo-local SSH signing config), SemVer bump &
  Keep-a-Changelog scaffolding, 3-platform CI pre-qualification, Nix hang
  recovery, signed tag creation/verification, draft release propagation retry,
  optional `publish.yml` dispatch (`--publish`), and idempotent `--resume`.
- **CLI output & verbosity flags (`--output <dir>`, `--verbose`, `--quiet` /
  `-q`):**
  - Support `--output <dir>` across autonomous builds, legacy CoreFn runs,
    `--build`, and the daemon launcher (`bin/gopurs`, `Gopurs.Driver.Config`).
  - Gate detailed per-phase compiler metrics behind `--verbose` /
    `GOPURS_VERBOSE=1` and allow silent operation via `--quiet` / `-q` /
    `GOPURS_QUIET=1` (`Gopurs.Host.Metrics`).
- **Actionable FFI & Spago dependency diagnostics:**
  - `tools/c1c/missing_ffi.go` detects unexported matching Go symbols in
    companion FFI files and hints at official `gopurs-*` Go library ports for
    `.spago/` modules.
  - `Gopurs.Frontend.SpagoSources` detects missing `.spago/` registry checkouts
    and missing local package paths upfront with actionable hints, parses
    `spago.yaml` `dependencies` when no `spago.lock` is present, and honors
    `package.build.censorProjectWarnings`.
- **Expanded `--watch` coverage (`Gopurs.Frontend.Watch`):** monitor companion
  `.go` FFI files, `--ffi` directories, and `spago.yaml`/`spago.lock` manifests
  in addition to `.purs` sources.
- **npm README rendering (`tools/release/release-prepare.mjs`):** rewrite
  relative documentation links to absolute GitHub URLs and strip relative image
  references when packing the npm tarball without mutating root `README.md`.

### Performance

- **Eliminated exponential `O(2^N)` PBO dead-continuation quoting
  (`purescript-backend-optimizer@d95845d`):**
  - Quote `SemLet` bodies before bindings in `Semantics.quote` and use a 1-node
    `PrimUndefined` placeholder for unreferenced pure `SemLam`/`SemMkFn`/
    `SemEffect*` bindings during branch distribution (guarded by `mentionsLevel`
    across pending `ExprRewrite` nodes when optimization fuel stops early),
    preventing `O(2^N)` AST blowup on nested `Either`/`Maybe` `do`-blocks while
    preserving contiguous De Bruijn levels.
  - Unwrap `Typed`/`SemTyped` in `isAbs`, `isKnownEffect`,
    `shouldInlineExternAppArg`, and `evalMkFn`.
  - Reduces `Gopurs_Frontend_SpagoSources.go` from `64 MB` to `376 KB`
    (`-99.4%`) and `Mu_Module_Externs.go` from `11 MB` to `586 KB` (`-94.7%`),
    keeping JS-seeded native bootstrap comfortably within the 4 GiB V8 heap.
- **Monomorphization & TAST preparation
  (`purescript-backend-optimizer@d95845d`, `Gopurs.Monomorphization`):**
  - Erase non-record phantom rows (e.g. `Variant`, `Run`, `HalogenM`) from
    specialization keys and instantiations while preserving `Record` rows, open
    row tails, and immutable static argument references.
  - Bound specialization map/cache keys via 96-bit `compactSpecKey` while
    recovering canonical 32-bit suffixes (`specKeySuffix`) for bit-identical Go
    symbol names.
  - Preserve caller callback type annotations across extern evaluation
    (`unwrapNonCallbackExternSpine`) without wrapping ordinary data arguments
    in spurious `Typed` coercions.
  - Add surgical monomorphization barriers for `Control.Semigroupoid.compose`,
    `Control.Semigroupoid.composeFlipped`, and `Data.Symbol.IsSymbol$Dict`.
- **Embedded `mu` CSE float gating (`mu@501355c`):** avoid floating
  function-like and trivial expressions in `Mu.CoreFn.Optimize`, eliminating
  ~74% of redundant `$cse_*` `Get_*` bindings on large apps.
- **Large-project Go package coalescing (`tools/ffi-gen/packages.go`,
  `tools/ffi_gen.wasm`):** bucket ready DAG components by external caller
  fanout (`>12`, `4..12`, `0..3`) and avoid splitting non-mid-shared modules
  that add zero new callers on large projects (`>320` modules), cutting batch
  package counts by >50% and `prep-lits` size by >90% while keeping tight
  incremental rebuild blast radius.

### Fixed

- **Zero-warning compilation (`mu@501355c`, `Gopurs.Frontend.Compile`,
  `Gopurs.SlabLoops`):**
  - Mark `bind`/`discard`/`negate`/`map`/`apply`/`pure` used in `do`/`ado` and
    negated-literal contexts in `Mu.Check.Warnings`, and bind `$pgnext_N` guard
    continuations in `Mu.Syntax.Parser` to eliminate false-positive
    `RedundantPattern` warnings.
  - Filter `.spago/p/` registry dependency warnings by default in
    `Gopurs.Frontend.Compile` (matching Spago) and resolve `ShadowedName`
    warnings in `Gopurs.SlabLoops`.
- **Release publication & provenance resilience (`.github/workflows/publish.yml`,
  `tools/release/release-npm-provenance.mjs`):**
  - Poll npm registry availability for up to 10 minutes before running the
    post-publish `npm pack` offline smoke verification.
  - Accept npm Trusted Publisher OIDC provenance signed by `publish.yml` during
    `verify-published` recovery.

### Source Pins & Compatibility

- Source pins:
  - `purs-tast`: `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
  - `mu`: `0x000000000000000000001/mu@501355c636fcbdde5065417f8fc7f6d10651de00`
  - `purescript-backend-optimizer`: `0x000000000000000000001/purescript-backend-optimizer@d95845df8d5750b009de05b071d5540ce0ec838c`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain).

## [1.1.2]

Patch release on top of `1.1.1` hardening release CI reruns and disabling flaky
Nix installer diagnostic telemetry in GitHub Actions workflows.

### Fixed

- **CI rerun recovery for unexecuted jobs and matrix placeholders
  (`tools/ci/release-inputs.mjs`, `tools/ci/release-finalized.mjs`):**
  - Handle freshly skipped and never-executed cancelled jobs even when GitHub
    records `completed_at` earlier than `created_at`, always recording the
    latest skipped/cancelled state so a newer skip can never fall back to an
    earlier successful attempt.
  - Exclude superseded unexpanded matrix placeholders (`build and test`,
    `fixtures`, `qualify and attest`) from earlier failed or cancelled attempts
    once the current attempt expands the real matrix jobs.
- **CI Nix installer post-hook stability (`.github/workflows/ci.yml`,
  `.github/workflows/publish.yml`):** pass `diagnostic-endpoint: ""` to
  `DeterminateSystems/determinate-nix-action@v3.5.2` to disable flaky
  post-cleanup diagnostic uploads on Node 24 runners.

### Source Pins & Compatibility

- Identical compiler, runtime, and source pins to `1.1.0` and `1.1.1`:
  - `purs-tast`: `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
  - `mu`: `0x000000000000000000001/mu@462b6a14210344e310354cb4e5c9e0c745190f26`
  - `purescript-backend-optimizer`: `0x000000000000000000001/purescript-backend-optimizer@d30686d99a91e60c3adafc476d2e43dba1d1ec44`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain).

## [1.1.1]

Patch release on top of `1.1.0` fixing release CI rerun recovery when GitHub
copies skipped non-producer jobs across workflow attempts.

### Fixed

- **CI targeted rerun recovery (`tools/ci/release-inputs.mjs`):** accept copied
  `skipped` non-producer jobs (such as the quick-only `arch check (linux-arm64)`
  job on full/tag runs) with matching completion metadata during `gh run rerun
  --failed`, while keeping strict success checks on all required build, fixture,
  and finalization producer jobs (`tools/ci/release-inputs.test.mjs`).

### Source Pins & Compatibility

- Identical compiler, runtime, and source pins to `1.1.0`:
  - `purs-tast`: `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
  - `mu`: `0x000000000000000000001/mu@462b6a14210344e310354cb4e5c9e0c745190f26`
  - `purescript-backend-optimizer`: `0x000000000000000000001/purescript-backend-optimizer@d30686d99a91e60c3adafc476d2e43dba1d1ec44`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain).

## [1.1.0]

First stable release of **autonomous, self-hosted `gopurs`** following
`1.0.0-rc.1`: ships the embedded [mu](https://github.com/0x000000000000000000001/mu)
typed PureScript frontend (`462b6a14210344e310354cb4e5c9e0c745190f26`),
[`purescript-backend-optimizer`](https://github.com/0x000000000000000000001/purescript-backend-optimizer)
(`d30686d99a91e60c3adafc476d2e43dba1d1ec44`), and Go codegen inside a single
native executable (only Go required), paired with a repository-wide cleanup,
reorganized docs and test harnesses, and full 3-platform CI fixes.

### Added

- **Autonomous single-binary pipeline & DX** (promoted from `1.0.0-rc.1`):
  - In-memory PureScript compilation via embedded `mu` + PBO + Go codegen
    (`tcorefn` never touches disk on the hot path), automatic `spago.yaml` /
    `spago.lock` workspace discovery, and automatic pinned Go dependency
    resolution from reachable `go-dependencies.json` files.
  - Direct executable builds (`-o <path>` / `--out`, `--build`), incremental
    watch mode (`--watch`), `gopurs init [dir] [--force]`, `-v`/`--version`,
    `-h`/`--help`, and the standalone POSIX installer [`install.sh`](install.sh)
    with SHA-256 verification.
  - Pure-Go 2-stage fixed-point self-hosted bootstrap
    (`tools/bootstrap-selfhosted.sh`, verified 0-byte diff between Stage 1 and
    Stage 2, zero `corefn.json` files on disk).
- **Inlined-predicate list filter lowering:** extend `Gopurs.ListFilter`
  (`workerWith`) and `Gopurs.ModuleWorkers` to lower inlined-predicate
  filter/prepend/reverse loops into zero-closure suffix-sharing forward
  builders, covered by new IR regression tests in
  `tools/tests/list-filter-ir.test.mjs`.
- **Floated `LetRec` list fusion:** extend `Gopurs.ListFusion` to fuse
  producer/consumer chains whose local workers float into `LetRec` bindings.

### Fixed

- **Constructor monomorphization in PBO (`d30686d9`):** pin
  `purescript-backend-optimizer` fix that strips root `ForAll` quantifiers
  before `applyStaticArgs` eta-expansion so specialized constructors instantiate
  their type variables instead of degrading to boxed `r.Value`.
- **`GenericFusion` live `Let` preservation:** preserve peeled `Let` bindings
  still referenced by fused `genericEq`/`genericCompare`/`genericShow`
  arguments or field dictionaries while still dropping dead pure dictionary
  bindings (`tools/tests/generic-fusion.test.mjs`).
- **Boxed-only sum constructor allocation (`ConstructorLayout`):** allocate
  saturated boxed-only multi-constructor sum ADTs (such as
  `Control.Monad.Rec.Class.Step`) directly with erased `Value` payloads instead
  of specializing nested containers only to deep-rebox them on every `tailRec`
  step, eliminating quadratic list reboxing and enabling slab allocation
  (`tools/tests/shared-container-rebox.test.mjs`).
- **`linux-arm64` 4 GiB WASM32 OOM:** compile `tools/ffi_gen.wasm` once in
  `tools/ffi-runner.mjs` and recycle clean WASM instances across call budget
  boundaries, preventing linear-memory exhaustion on ARM64 runners.
- **`darwin-arm64` V8 bootstrap heap cap:** pass `--max-old-space-size=4096`
  for the JS bootstrap seed in `tools/build/build-native.mjs`.
- **Cache test & harness paths:** fix `driver-context-cache.test.mjs`
  `Source.js` version-line parsing, fix `driver-source-cache.test.mjs` harness
  paths, and scope release-only native record/inlining codegen regex checks in
  5 `*-e2e.test.mjs` suites to `--release` while keeping full `--dev` compile,
  execution, and JS oracle checks.
- **Example build staging:** copy `gopurs_runtime/*.s` SIMD assembly files in
  `examples/task-list-api/tools/build.mjs` and refresh standalone checked-in
  `examples/*/output` snapshots.

### Changed & Cleaned Up

- **Repository reorganization:**
  - Move 19 compiler-internal design and optimization documents under
    [`docs/internals/`](docs/internals/).
  - Organize `tools/` test suites and shared test helpers into `tools/tests/`
    and `tools/harness/`.
- **Dead code & legacy host removal:**
  - Remove the obsolete Rust host (`purust`), `tools/native-pbo/`, carchive
    bridges, `docs/pgo.md`, RC20 recovery scripts/CI jobs, and historical FFI
    baseline/RC20 benchmark dumps.
  - Delete unused `Gopurs.Cache.Pool` module along with 8 dead PureScript
    functions and 5 dead Go helper functions; rebuild `tools/ffi_gen.wasm`.
- **CI & snapshots:**
  - Adopt auto-discovered `QUICK_TEST_FILES` and `arch-linux-arm64` quick gate,
    and enforce 3-platform pre-qualification before stable tags.
  - Refresh Release (38), Dev (142), and Dev package (8) fixture snapshots to
    reflect PBO constructor monomorphization, `needsLocalMono` dead local clone
    elimination, `BorrowStringArray`/`BorrowFloatArray`, and Dev record boxing.

### Source Pins & Compatibility

- Typed PureScript frontend (`purs-tast` fallback / reference):
  `0x000000000000000000001/purescript@ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`
- Embedded frontend (`mu`):
  `0x000000000000000000001/mu@462b6a14210344e310354cb4e5c9e0c745190f26`
- Backend optimizer (`purescript-backend-optimizer`):
  `0x000000000000000000001/purescript-backend-optimizer@d30686d99a91e60c3adafc476d2e43dba1d1ec44`
- Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
  reference toolchain). Local validation covers 2-stage fixed-point bootstrap
  (0-byte diff), all 219 Node test files, Go `-race` suites, all 822 Release +
  Dev compiler fixtures, all 3 example projects (including `-race` HTTP
  cancellation), Nix build+smoke, and strict-`PATH` standalone DX checks.
  Qualification status is tracked in the
  [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

## [1.0.0-rc.1]

First release candidate for **autonomous, self-hosted `gopurs` 1.0**: embeds the
[mu](https://github.com/0x000000000000000000001/mu) typed PureScript frontend
(`462b6a14210344e310354cb4e5c9e0c745190f26`),
[`purescript-backend-optimizer`](https://github.com/aristanetworks/purescript-backend-optimizer)
(`4074071ddfd7d786b828f17ed498643427a40040`), and Go codegen into a single
native binary (**zero Node.js, zero `purs` fork, zero `iris`, only Go
required**).

### Added

- **Autonomous single-binary pipeline (`mu` + PBO + Go codegen):** compiles
  PureScript directly from `.purs` sources in memory (`tcorefn` never touches
  disk on the hot path), auto-discovers workspace and transitive dependencies
  from `spago.yaml` and `spago.lock`, and automatically resolves pinned Go
  library modules declared in reachable `go-dependencies.json` files.
- **One-command executable builds & watch loop:** add `-o <path>` / `--out`,
  `--build`, `--watch` (foreground incremental rebuild loop with warm RAM
  caches), `--spago`, `--spago-test`, `--spago-package`, `--sources <glob>`,
  `--emit-tcorefn`, `--from-corefn`, `--json-errors`, `--censor-codes`, and
  `--strict`.
- **Developer experience & standalone distribution:**
  - Add `gopurs init [dir] [--force]` to scaffold a zero-dependency
    PureScript + ordinary Go FFI starter project.
  - Add `-v` / `-V` / `--version` and `-h` / `--help` handlers.
  - Add standalone POSIX installer [`install.sh`](install.sh) with OS/arch
    detection (`darwin-arm64`, `linux-amd64`, `linux-arm64`), SHA-256 checksum
    verification against release `-SHA256SUMS`, atomic install, and PATH/Go
    diagnostics.
  - Bake native multi-package layout, incremental build manifest, worker
    parallelism, and GC defaults directly into the standalone native executable
    (preserving all explicit caller environment overrides).
  - Add pure-Go 2-stage fixed-point self-hosted bootstrap
    (`tools/bootstrap-selfhosted.sh`, verified 0-byte diff between Stage 1 and
    Stage 2, 0 `corefn.json` files on disk).

### Performance

- **End-to-end compilation beats `purs → JS` and `iris → JS` (verified against
  official `polypurs` README baselines, `b8x` 2,711 modules, `Test.Main`,
  287/287 PASS):**
  - `gopurs --dev` 4-scenario total: **9.39 s** (`Cold 7.22 s`, `Lit 0.84 s`,
    `Str 0.39 s`, `Shd 0.93 s`): **0.96×** vs `iris → JS` (`9.80 s`) and
    **0.19×** vs `purs → JS` (`49.0 s`).
  - `gopurs` Release 4-scenario total: **28.17 s** (`Cold 23.56 s`,
    `Lit 1.36 s`, `Str 0.53 s`, `Shd 2.72 s`).
  - `App + AppAll` vs Rust `googoo` (`4.73 s`): **3.84 s** in `--dev`
    (`0.81×`, faster on 6/6 scenarios) and **4.89 s** in Release (`1.03×`).
- Add `go-build-stamp-v1.json` clean `go build` skip (`0 ms (cached binary)`)
  when no emitted Go, `go.mod`, or `go.sum` inputs changed, parallel Go
  dependency prewarming during `--build`/`-o`, `mid1-150KB` Go package
  partitioning, `-ldflags="-s -w"` in `--dev`, zero-copy `BorrowStringArray` /
  `BorrowFloatArray`, `tryReuseHeaderSafeFast`, and `isTrivialNormalDev` in
  PBO.

### Changed

- Rewrite `README.md`, `docs/quickstart.md`, `docs/cli.md`, `docs/migration.md`,
  `docs/troubleshooting.md`, `docs/limitations.md`, `docs/architecture-overview.md`,
  `docs/ffi-idiomatic.md`, `docs/bootstrap.md`, `docs/nix.md`,
  `docs/publication-scope.md`, `docs/module-map.md`, `CONTRIBUTING.md`, and
  `examples/*/README.md` around the autonomous single-binary workflow.
- Pin `mu` (`462b6a14210344e310354cb4e5c9e0c745190f26`) and
  `purescript-backend-optimizer` (`4074071ddfd7d786b828f17ed498643427a40040`)
  by exact Git commit in `spago.yaml`, `spago.lock`, and
  `bootstrap-sources.json`.

Supported Tier 1 targets: Linux amd64, Linux arm64, and macOS arm64 (Go 1.27+
reference toolchain). Qualification status is tracked in the
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

## [0.2.2]

Major performance and compiler-architecture release. Pure functional PureScript
compiled by gopurs reaches parity with idiomatic C11 (`-O3`) on runtime
benchmarks while cutting backend cold compilation times by **5.5×** in native
Release and **11.1×** in native Dev compared to `0.1.1` (RC20). Qualification
and publication status are tracked in the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

### Performance & Code Generation

- **Runtime performance (verified against `polypurs` README baselines)**:
  106-case Go core + WIP suite totals `22.34 ms` (`0.96×` vs idiomatic C11
  `-O3`, `0.089×` / `11.2×` faster than `purs` JS on V8). Candidate verification
  across 103 non-diagnostic cases confirmed zero regressions against the
  official README table (`4.29 ms` vs `4.07 ms` baseline).
- **Backend compilation speed (verified across all 51 frozen Oct 25 corpora)**:
  - 47 historically identical corpora cold medians: **312.2 s JS Release**
    (−58.3% vs RC20 `749.1 s`), **54.9 s native Go Release** (−80.6% / 5.15×
    faster vs RC20 `282.9 s`; −16.9% vs 3 Dec Chantier 16 `66.1 s`), and
    **20.0 s native Go Dev** (−90.7% / 10.7× faster vs RC20 `214.6 s`; −7.2% vs
    Chantier 16 `21.6 s`), with **1.38 s** native Release / **1.31 s** native
    Dev exact warm-cache totals.
  - All 51 corpora (`b8x` + 50 `gopurs-*` libraries): **331.1 s JS Release**,
    **57.3 s native Go Release** (5.49× faster vs RC20 `315.0 s`), **21.3 s
    native Go Dev** (11.15× faster vs RC20 `237.9 s`). `b8x` (2,707 modules)
    compiles in **34.6 s** native Release and **9.7 s** native Dev (**273 ms** /
    **213 ms** warm). See the
    [0.2.0 benchmark campaign](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/release-benchmark.md#completed-020-pre-tag-campaign--4-december-2026-utc).
- Add balanced Go package partitioning, Release overlay emission, compact
  preparation, declaration tree-shaking (`--main`), record alias sharing and PBO
  structural sharing.
- Add specialized codegen passes for arrays, folds, lists, maps, objects,
  strings, records, generics, streaming Argonaut JSON decoders, affine/Int32
  countdown loops, CPS defunctionalization, mutual tail recursion, pure/Effect
  `tailRecM` loops, ST regions and immediate FFI effects.
- Construct annotated `Tuple`, record and boxed composite results directly in
  consumer representations; share literal record keys (1–5 fields) and store
  compact two-`Int` records (`TypeRecord2Int32`) and typed arrays while
  preserving canonical boxed public wrappers.
- Expose native integer callbacks for cached, typed `Effect Int` actions and
  cache immutable scalar literal conversions for polymorphic interface arguments
  of immediately executed foreign effects.
- Evaluate bounded closed recursive integer computations, affine countdowns and
  counted integer translations with exact Int32 overflow guards and preserved
  strict reads.

### Fixed

- Cap nested unboxed local closure depth (`maxNestedNativeLocalFunctions = 4`)
  in `tools/ffi-gen/native_local_functions.go` (and rebuild `tools/ffi_gen.wasm`),
  avoiding Go 1.27's unmemoized `amd64` `cmd/internal/obj.(*writer).contentHash`
  exponential `O(2^D)` compile-time hang on deeply nested `Effect` `do` blocks
  (fixing `decoder-stream-e2e.test.mjs` on `linux-amd64` from >180 s timeout to
  `8.7 s`, with regression test `TestNativeLocalFunctionsDepthCap` and refreshed
  `tests/passing-snapshots/DerivingTraversable.go`).
- Guard Rosetta `GOARCH=amd64` test execution in `tools/divmod-peephole.test.mjs`
  and `tools/simd-kernels.test.mjs` so `linux-arm64` cross-compiles `amd64`
  without attempting to execute `amd64` binaries natively.
- Fix case-sensitive `output/main/main.go` path lookups in
  `tools/array-range-fold.test.mjs` and `tools/list-fusion.test.mjs` for Linux
  full-gate qualification.
- Pin `purescript-backend-optimizer` to
  `0e6a8f69db6267dec8c6722050d2e99945bc067e`:
  - Bind non-trivial branch results with `makeLet` in `RewriteDistBranchesLet`
    to eliminate exponential `O(2^N)` evaluation / duplication in nested let
    distributions.
  - Preserve unused `let` bindings that eagerly evaluate
    `Effect.Unsafe.unsafePerformEffect` (including TAST v3 `TypeApp`-wrapped
    calls), fixing `b8x` Release `UnsafeStash` tests (287/287 Release and Dev).
- Fix `RecordShapeGuard` 2-field record reads to check `TypeRecord2` and
  `TypeRecord2Int32` via `RecordFields2` instead of unsafe `*RecordData2`
  pointer casts.
- Fix `runtime.CoerceToStruct` for typed dictionary structs carrying non-`Value`
  fields (such as `GenericBoundedEnum` with `int64` fields), keeping the
  zero-overhead `TypeConstructor` fast path intact.
- Fix `MapOps.emitFilterWithKey` to reject partial 2-argument unspecialized
  `Data.Map.Internal.filterWithKey` applications in Dev mode while retaining
  2-argument lowering for dictionary-erased `filterWithKey__*` specializations.
- Fix `TailRecPure` to fall back to the TAST type of the initial `seed` when
  PBO unwraps a `Typed` annotation around a `tailRecM` callback lambda.
- Guard `ModuleWorkers` `comparingWrapper` against tree-shaken `Ord` bindings,
  prevent nil-deref on recursive record cells in `FunctionExprs`, replace unsafe
  slice-pointer casts in `Int32Loops`, and add `//go:noinline` on stateless
  closure-returning wrappers to preserve Go inlining budgets across packages.
- Update `tools/release/release-benchmark.mjs` to parse the refreshed
  `polypurs` Go compilation table while preserving historical 25 October 2026
  baseline comparisons.

### Changed

- Keep the typed PureScript frontend pinned to
  `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080` (`0.15.16`; stock `purs` is not a
  substitute).
- Refresh the pinned Go library ports in `bootstrap-sources.json` (all 51/51
  verified in Release and Dev), including `gopurs-argonaut-core` at
  `4d265aa6c75b4ce4a10a01bee05189ae30704c8b` (ES2019 WTF-8 lone surrogate
  round-tripping in native JSON stringify/parser) and `gopurs-spec` at
  `4e1191cb5107c54eb360599a32bdae3bc93c5cf8` (preserving gopurs-generated
  `go.mod` dependency pins in integration tests).

The supported reference remains Node.js 24.8.0 and Go 1.27.0 on Linux amd64,
Linux arm64 and macOS arm64. This is a `0.x` release; the
[compatibility policy](docs/publication-scope.md) and
[limitations](docs/limitations.md) define its scope.

## [0.2.1] (not published)

Signed tag `v0.2.1` (`37c94437c355510993aa8e89f3e725046584fe6a`, commit
`d815d3d297548f4a5fcafaf5199fea8e14120471`) remains available for traceability.
Quick Linux CI on `main` (run `47278346197`) passed, but full-gate tag CI (run
`47278352634`) exposed two Linux-specific defects:
1. On `linux-amd64`, `tools/decoder-stream-e2e.test.mjs` hit a `>180 s`
   `go run` timeout caused by Go 1.27's unmemoized `amd64` `contentHash`
   traversing 34 nested unboxed local closures in `O(2^D)`.
2. On `linux-arm64`, `tools/divmod-peephole.test.mjs` (and
   `tools/simd-kernels.test.mjs`) attempted to execute an `amd64` binary via
   macOS Rosetta (`exec format error`).

No npm package or GitHub release was published. Version `0.2.2` fixes both
issues and resumes full 3-platform qualification.

## [0.2.0] (not published)

Signed tag `v0.2.0` (`e7783ba99c5531b58abcbf863987e79785f5c32a`, commit
`3a6064fe383eba2d097fcec57f90045a22b10ab1`) remains available for traceability.
Quick Linux CI on `main` (run `47268016730`) passed, but full-gate tag CI (run
`47271588168`) stopped on Linux during `tools/array-range-fold.test.mjs` because
`tools/array-range-fold.test.mjs` and `tools/list-fusion.test.mjs` read
`output/Main/main.go` instead of `output/main/main.go` (hidden on
case-insensitive macOS APFS). No npm package or GitHub release was published.
Version `0.2.1` resumes full qualification with those two test paths fixed and
unchanged compiler, runtime and library sources.

## [0.1.1]

First final release, prepared from the RC20 compiler and pinned libraries.
Correct the recovery command's cyclic module import without rebuilding or
changing the qualified compiler.
Qualification and publication are recorded in the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

- Compile the typed PureScript fork's TAST to Go with JavaScript or native
  compiler hosts, Release/Dev profiles and incremental compilation.
- Write ordinary Go FFI for values, records, callbacks, effects and cancellable
  asynchronous operations. The typed frontend is pinned to
  `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`; stock `purs` is not a substitute.
- Include RC20's callback, return-arity and ignored-Unit corrections, and the
  Foreign port's native readers preserving shared/cyclic child values.
- Refresh generated-code references against the preserved TAST types. Keep
  original compiler qualification and benchmark identities when reusing their
  exact bytes; record final packaging and fixture producers separately.

The supported reference is Node.js 24.8.0 and Go 1.27.0 on Linux amd64,
Linux arm64 and macOS arm64. This is a `0.x` release; the
[compatibility policy](docs/publication-scope.md) and
[limitations](docs/limitations.md) define its scope. The
[RC20 benchmark](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/release-benchmark.md#completed-rc20-campaign--13-november-2026-utc)
measures backend generation, not application runtime.

## [0.1.0] (not published)

Signed tag `v0.1.0` remains available for traceability. Its CI stopped before
fixture execution or packaging because the artifact-acquisition command had
a cyclic module import. No npm package or GitHub release was published.
Version `0.1.1` resumes qualification with the corrected command and unchanged
RC20 compiler bytes.

## [0.1.0-rc.20]

Twentieth candidate for `0.1.0`, prepared on 13 November 2026. It corrects
compiler bridge defects exposed during local qualification.
Qualification and publication remain pending in the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

### Fixed

- Convert curried callback values through the native FFI bridge instead of
  assuming that a foreign function is already a boxed runtime value.
- Consume the TAST arguments actually accepted by the Go implementation,
  including arguments of a returned function; preserve a function result when
  Go returns it. Add focused regressions for both bridge cases.
- Preserve the original TAST annotation at zero-argument Go wrappers' ignored
  `Unit` boundary, so `Unit -> Int` with Go `func() any` produces an `Int`
  rather than an extra function. Keep `Fn0` scalar and function results intact.
- Pin the Foreign port's safe readers for native Go strings, booleans, numbers
  and slices. Indexed reads recognize native slices; reading an array or a
  property preserves shared and cyclic native child values.

The frontend and other library pins remain those of RC19. The compiler changes
require a new benchmark and complete validation; the historical RC18 campaign
and its local RC19 equality proof do not qualify this candidate.

## [0.1.0-rc.19]

Nineteenth candidate for `0.1.0`, prepared on 13 November 2026, retaining
RC18's compiler, runtime and dependency pins. Qualification and publication
remain pending in the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

### Fixed

- Include the Aff and Foreign native preflight paths in the isolated library
  cleanup fixture. Stub these preflights consistently with the other library
  runners, preserving the requirement to reach the mock Spago command and the
  neighbor-cache sentinels. Allow the isolated subprocess to start its own
  Node test runner by removing the inherited test-runner context from its
  environment. The real library scripts and native suites remain unchanged;
  this corrects the test setup that stopped RC18 qualification.

## [0.1.0-rc.18]

Eighteenth candidate for `0.1.0`, retaining RC17's compiler and runtime.
Qualification and publication status remain in the live
[quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

### Fixed

- Refresh the Release and Dev `FFIIntegerReturns` snapshots for the ordinary
  FFI array conversion introduced in RC15. The references now use the runtime
  array accessors, matching the generated code already exercised successfully
  by the JavaScript and native hosts. Compiler and runtime behavior are unchanged.
- Select the Go Buffer port in the `node-net` and `node-streams` test
  configurations and generated locks. Their Release and Dev suites pass with
  this dependency selection; the bootstrap manifest pins the reviewed commits.
- Supply Spec's two missing node-child-process value helpers: an undefined
  sentinel distinct from null, and kill-signal dispatch matching the stock
  JavaScript number/string conversion. This supports Spec's test dependency,
  not the complete node-child-process API. Contract checks and the complete
  Release/Dev Spec suites cover the new source pin.
- Record the incomplete historical HTTP benchmark input separately from
  compiler qualification. Its reachable `stdout` foreign binding lacked a Go
  implementation; the current library port already supplies it. Historical
  inputs and measurements remain unchanged.

## [0.1.0-rc.17]

Seventeenth candidate for `0.1.0`, retaining RC16's ordinary Go FFI contract,
dependency pins and frontend build fixes. Qualification and publication status
remain in the [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md).

### Fixed

- Emit missing-FFI annotations with identical JSON key order and string escaping
  on the JavaScript and native compiler hosts. The metadata keeps the same
  schema and decoded values; generated executable code is unchanged. A real
  batch-compilation regression checks byte identity and JSON round-tripping
  across hosts, including Unicode, quotes, backslashes and literal escapes.

## [0.1.0-rc.16]

Sixteenth candidate for `0.1.0`, retaining RC15's ordinary Go FFI, dependency
pins and compatibility scope. The [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md)
tracks qualification and publication.

### Fixed

- Keep the selected typed and stock frontends rooted in Nix throughout CI and
  publication smoke tests, so garbage collection cannot remove them between
  build and execution.
- Correct the test domain in the Nix frontend dependency Foundation 0.0.30:
  integer division properties now exclude quotients that cannot be represented
  by their tested type, as well as division by zero. This prevents the
  reproducible `Int8 (-128) / (-1)` test overflow found during RC15 qualification.
  Foundation implementation code and test configuration are unchanged: Linux
  CI keeps the complete suite enabled; Darwin retains the pinned nixpkgs
  policy and was checked explicitly with the failing seed (6,121 tests).

## [0.1.0-rc.15]

Fifteenth experimental candidate for `0.1.0`. Its qualification and publication
status are recorded in the live [quality record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md)
and [release checklist](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/release-checklist.md).
At preparation on 12 November 2026, RC14 was the published candidate on `next`
and `latest` selected RC7. Local FFI results do not qualify RC15's final artifacts.

### Added

- [Ordinary Go FFI](docs/ffi-idiomatic.md): native `Effect` and `EffectFnAff`
  results, Go errors, optional `context.Context`, typed callbacks, opaque
  handles and closed-record conversion to local Go structs. Generated adapters
  own the runtime integration; handwritten implementations can use Go tooling
  directly. Direct ordinary `Aff`, open-record layout inference and a general
  multi-constructor ADT mapping remain outside this contract.
- Focused parser, runtime race, documented-example, end-to-end and installed
  package regressions, including both compiler hosts, cold/warm caches,
  signature changes, rejection and recovery.

### Fixed

- Keep asynchronous operations lazy and repeatable, arbitrate completion and
  cancellation, and release failed or late acquisitions exactly once before
  ownership transfers. Callbacks retained by a Go service follow that service's
  explicit unsubscribe/close lifetime.
- Convert dynamic `Foreign` data without JSON round-trips; preserve native
  handles, nested containers, null and a distinct undefined marker. Functions
  and algebraic constructors still require an explicit PureScript conversion.
- Diagnose missing TAST metadata before optimization and incompatible expanded
  `EffectFn2`/`EffectFn3` results with frontend, `PATH` and clean-output guidance.
  Require nominal `EffectFnAff` metadata for its ordinary Go ABI; retain valid
  explicit callback implementations. Preserve valid cache state after an FFI
  signature error.
- Validate missing FFI in explicitly selected entry-point scopes, and retain
  the cleanup of build/test tooling and the separately pinned Argonaut codecs
  support checkout already integrated since RC14.

### Changed

- Pin the typed frontend to `ae6a6f644502bafcfa4fa94d8f81a1a1a1ca5080`,
  `gopurs-aff` to `dbe9ff1c574a18352cf9ec861090083b14ca0246`, and
  `gopurs-foreign` to `c79499d6c22fd0637104bec5449434cfb6e31fe4`.
  Rebuild frontend output after switching revisions, preserving application
  `go.mod` and `go.sum`; the `purs` version number alone does not identify the
  required TAST contract. Existing explicit runtime FFI remains supported.

## [0.1.0-rc.14]

Fourteenth candidate for `0.1.0`, with a deterministic spec timeout fixture
following RC13's macOS Dev failure. The exact signed tag passed qualification
on all three supported platforms and its artifacts were reviewed. Published on
npm `next` and as a GitHub prerelease; public Hello, b8x compilation/linking and
the real `next` rollback to RC7 followed by restoration to RC14 passed. `latest`
remains RC7. The embedded documentation deviation and rollback scope are recorded in [the quality report](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md#rc14-qualification-and-artifact-review--5-november-2026).

### Fixed

- Pin `gopurs-spec` at `7bbb30f00bfde95cdb39286662bb5a0f71e3f368`
  ([spec PR #2](https://github.com/0x000000000000000000001/gopurs-spec/pull/2),
  reviewed and merged): replace the 15 ms body delay in the fail-fast timeout
  fixture with cancellable `never`, retaining the 10 ms timeout and golden
  output. Targeted local Dev and Release checks pass under CPU contention;
  they use a development toolchain and do not qualify this candidate.

Compiler/runtime, frontend, optimizer, all other source pins and CI workflows
are unchanged. RC13's tag and results remain unchanged.

## [0.1.0-rc.13]

Thirteenth candidate for `0.1.0`, correcting the CI input selector after RC12.
Compiler/runtime, frontend, optimizer, library pins and test corpus remain
unchanged. Qualification failed in macOS spec Dev: 73 passing, 3 pending and
one failing timeout fixture. Both Linux core jobs and macOS spec Release passed;
fixtures and finalization were skipped. RC13 remains unqualified and unpublished,
and its tag is immutable.

### Fixed

- Accept an aggregate GitHub run status of `queued` when selecting fixture,
  qualification or finalized inputs. Keep requiring the exact successful
  producer jobs, source and artifact identities, and signature checks.
  Pending or failed producers continue to block selection.

## [0.1.0-rc.12]

Twelfth candidate for `0.1.0`, correcting the Nix cache inventory check that
blocked RC11 before Linux quality tests. Compiler/runtime, frontend, optimizer,
library pins and test corpus remain unchanged. Three build/core jobs passed,
but nine fixture shards failed before import because the input selector
rejected the aggregate run status `queued`. The run subsequently completed
with failure. RC12 remains unqualified and unpublished; its signed tag is
immutable.

### Fixed

- Accept the empty `realisations` directory created by Nix 2.28.3 during a
  runtime-path cache export. Continue rejecting nonempty auxiliary directories,
  symlinks and unknown cache entries; no metadata is silently discarded.

## [0.1.0-rc.11]

Eleventh candidate for `0.1.0`, grouping CI recovery and documentation after
RC10's infrastructure failures. Compiler, runtime, TAST/frontend, optimizer
and library pins are unchanged. Both Linux jobs failed at the runtime-cache
export inventory check; RC11 remains unqualified and unpublished.

### Changed

- Reuse the build's exact locked Nix runtime environment in fixture shards,
  with bounded preparation and diagnostics, instead of rebuilding that
  environment in every shard.
- Retain the actual producer attempt for each qualification artifact so a
  targeted retry can reuse successful work from the same run and source.
  Exact compiler and toolchain identities remain required; historical tags
  and their qualification results are unchanged.

## [0.1.0-rc.10]

Tenth candidate for `0.1.0`, carrying the compiler/runtime and platform choices
of RC9 with the corrected spec source pin. Both qualification attempts failed
in environment/bootstrap preparation; the complete retry passed all three
builds and eleven fixture shards but timed out before the remaining shard's
tests. RC10 is unqualified and unpublished; RC7 remains public.

### Fixed

- Pin `gopurs-spec` at `c88da162df5d9ef85d672f5f2e819bb287e9647b`:
  await cancellation of compiler subprocesses and their process groups before
  reusing an integration directory; emit native child `close` only after
  stdout/stderr delivery and `exit`. Include native lifecycle and Aff
  cancellation regressions. Keep fixture source and golden output unchanged.
- Give a whole integration case, including cold compilation, a finite default
  budget of 300 seconds before parsing explicit timeout options. Log each
  preparation/runtime phase so future failures identify the expensive command.

Local corrected-source spec tests pass in Release and Dev (74 passing,
3 pending, all nine integration cases per profile). They use a development
frontend on macOS arm64 and do not replace this candidate's full qualification.

## [0.1.0-rc.9]

Ninth candidate for `0.1.0`, carrying the same compiler, runtime and dependency
pins as RC8. Qualification failed in the macOS spec integration tests; RC9
is unpublished and its tag remains immutable. RC7 remains public.

### Fixed

- Move both the macOS build and fixture jobs to the ARM64 `macos-15` runner.
  GitHub cancelled RC8's macOS job before any steps ran during the macOS 14
  retirement schedule. The new qualification does not establish compatibility
  with macOS 14. Keep the build and fixture runner matrices consistent through
  the CI policy regression test.

## [0.1.0-rc.8]

Eighth candidate for `0.1.0`, prepared from the post-RC7 fixes and reviewed
cleanup. Its macOS job was cancelled before any steps ran because GitHub
retired that runner image; the remaining campaign was cancelled. RC8 is
unqualified and unpublished. Its signed tag remains immutable, and RC7 remains
the published candidate.

The TAST frontend remains pinned to
`105f5752b39cc0f6c99a40064295338bf57ad223`, and the backend optimizer to
`4e7de48ffd6e19480ed3de6bfe8ca8227133be13`. The supported targets remain Linux
amd64/arm64 and macOS arm64. Rust stays experimental, and the documented
compatibility limits still apply. The existing benchmark record predates this
candidate; it does not establish RC8 performance results.

### Fixed

- Keep the original producer job and artifact attempt when GitHub copies a
  completed execution into retry metadata. Require matching execution evidence
  and keep newer failed or pending executions blocking recovery.
- Accept npm's absent-to-empty DSSE `keyid` serialization without changing
  signed payloads, signature bytes or cryptographic verification requirements.
- Pin the node-fs synchronous/asynchronous `chmod` and file stream fixes, the
  native node-streams pipe implementation, and the node-http/event-emitter
  response-body fixes. Preserve the targeted regressions and add the missing
  Go `stdout` adaptation used by the HTTP tests.
- Complete the identified uuid and js-bigints source metadata and attribution
  corrections without changing their library code or existing licenses.

### Changed

- Include all 51 pinned library suites through `bin/modtest` in future full
  release qualification, in Release and Dev profiles. Reuse the native compiler,
  trim the private Go cache between libraries, retain campaign reports and logs,
  and require exact library revisions and complete coverage before finalization.
  Ordinary quick CI and existing release tags keep their current scope.
- Replace external HTTP test endpoints with a local HTTPS fixture, retaining
  certificate verification and refusal tests. Remove the unused `go get`
  resolution of `strcase` from strings-extra.
- Derive the optional quick-CI frontend cache key from its Nix derivation and
  platform. Full candidate qualification continues to bypass this cache.
- Group compiler host services under `Gopurs.Host`, move the embedded runtime
  source under `Gopurs.Runtime.Source`, and document the module map and naming.
  Add output-identity and documentation checks; quick receipts now require all
  24 gates under `linux-quick-v2`. Check test inventories before CI builds.

The next candidate must validate its own exact artifacts, 371 gates per
platform (including 51 libraries and 401 fixtures in each profile), signatures
and installation. Historical RC7 and local post-RC7 results remain supporting
evidence only; they do not close those candidate gates. RC7 reinstallation has
been checked locally, but application suitability and public rollback remain
open in the release checklist.

## [0.1.0-rc.7]

Seventh candidate for `0.1.0`. RC6 was not published: its Linux amd64 core
campaign exposed an intermittent asynchronous emission failure. The macOS and
Linux arm64 core jobs passed; fixture shards did not run. Earlier tags remain
immutable.

### Fixed

- Return pipelined worker failures as explicit results and propagate them at
  dependency joins and producer boundaries. A worker error no longer escapes
  globally while its producer is suspended, including under supervision.
  Failures remain sticky and prevent queued dependent batches from starting.
- Include emission lifecycle regression tests in quick PR qualification.
- Retry signing and draft upload using the exact successful qualification of
  the same immutable tag, preserving the original test and compiler identities.
- Use pinned Node directly for finalization, avoiding a redundant Nix setup,
  and balance Release/Dev batches across the four existing fixture shards.

## [0.1.0-rc.6]

Sixth candidate for `0.1.0`, with the compiler and dependency pins of RC5.
RC5 passed all three core jobs and all twelve fixture shards, but final
attestation failed. It was not published; its signed tag remains immutable.

### Fixed

- Add a reproducible UUID serial number to the CycloneDX dependency inventory,
  required by the GitHub attestation action.
- Recover an existing Rekor entry when the signing service accepted a request
  but its retry returned HTTP 409. Continue to verify the complete signature,
  transparency-log proof, artifact digest and GitHub workflow identity before
  accepting the recovered entry.
- Publish using the CI provenance bundle already verified for the candidate,
  preserving the same attestation for publication recovery.

## [0.1.0-rc.5]

Fifth candidate for `0.1.0`, retaining the compiler, dependencies and feature
scope of RC4. RC4 was not published: all three core jobs and ten fixture shards
passed, but a Linux runner lost communication and two macOS fixtures could not
start Spago (`ENOENT`). The signed RC4 tag remains immutable.

### Changed

- Keep CI development tools reachable through a persistent Nix profile for the
  lifetime of each job. This adds an explicit garbage-collection root instead
  of relying on platform-dependent process inspection. Garbage collection has
  not been established as the cause of the RC4 macOS failure.
- Include the working directory and searched executable paths, with existence
  checks, when a fixture command cannot start. Preserve the original failure;
  do not silently retry or skip it.

## [0.1.0-rc.4]

Fourth candidate for `0.1.0`, retaining the compiler, pinned dependencies,
features and limitations below. RC3 was not published: all three build/core
jobs passed, but fixture qualification failed. A local reproduction exposed a
race while initializing Spago's shared registry cache. The previous signed
candidate tags remain immutable.

### Fixed

- Initialize fixture dependencies once with `spago fetch` before starting
  parallel batches on a fresh runner. Keep fresh fixture workspaces, both build
  profiles, the existing resource limits and all 401 fixtures per profile.
- Preserve Spago diagnostics on a failed fixture by removing its quiet flag.
- Reuse qualified PR results after merge even when GitHub clears the run's PR
  association list, while checking the actual tested tree, parents, receipt,
  repository, run and artifact identity.
- Import cached frontend tools using their complete Nix store paths and verify
  the imported paths before recording success.

### Changed

- Run ordinary PR checks on Linux amd64 and skip heavy builds for documentation
  changes. Tags and explicit full campaigns retain all three supported targets.
- Cache the pinned frontend runtime closure for quick runs; missing or unusable
  cache entries fall back to a fresh build. Full release runs remain independent
  of this cache.
- Align active public installation examples and candidate tables with this
  version, and check tag/package/lockfile/changelog agreement before heavy builds.

## [0.1.0-rc.3]

Third candidate for `0.1.0`, retaining the compiler, pinned dependencies,
features and limitations of the candidates below. RC2 was not published:
its Linux core gates passed, but the checkout action replaced the local
annotated tag with its peeled commit and artifact preparation rejected it.
The signed RC1 and RC2 tags are retained.

### Fixed

- Select release tags explicitly in every CI checkout, preserving their
  annotated objects while retaining the default commit selection for PRs.
- Check source commit and annotated tag identity immediately after checkout.
  Verify that the local tag object matches GitHub's verified signature before
  starting the release build.

## [0.1.0-rc.2]

Second candidate for `0.1.0`, retaining the frontend, bootstrap dependencies,
features and known limitations listed for `0.1.0-rc.1` below. The first candidate
was not published to npm or GitHub Releases: its full macOS gate timed out while
compiling the native scanner test, and both Linux jobs reached their six-hour
limit during the fixture campaign. The signed first-candidate tag is retained.

### Fixed

- Compile the native scanner, preparation and emission functional probes without
  Go optimizations for their large compiler package, keeping the existing memory
  budget, assertions, execution deadlines, scanner stack limit and race checks.
  Release compiler binaries retain their optimized bootstrap profile.
- Include the scanner and preparation probes in the quick CI campaign so their
  compilation and execution are checked before creating another release tag.
- Publish build manifests, FFI digests and global-function sidecars from each
  cache session's private stage. Concurrent builds no longer share a temporary
  sidecar path that another writer can rename, causing an `ENOENT` failure.
- Separate full CI into core checks and four fixture shards per platform,
  reusing the exact candidate compiler. Require complete Release/Dev coverage
  and matching source, compiler and run identities before signing artifacts.
- Upload stable quality logs and reports instead of live generated workspaces,
  avoiding missing-file errors while interrupted processes clean up temporary
  compiler snapshots.

## [0.1.0-rc.1]

First release candidate for `0.1.0`, using the typed PureScript compiler at
`105f5752b39cc0f6c99a40064295338bf57ad223` and the bootstrap libraries pinned in
`bootstrap-sources.json`. The [qualification record](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/quality-0.1.0.md)
distinguishes completed local checks from the remaining tag and public-install
gates. The [benchmark protocol](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/release-benchmark.md) defines the cold and
warm measurements; the historical reference is the official polypurs table.

### Added

- First public release candidate preparation for `0.1.0`.
- PureScript-to-Go backend driven by typed TAST.
- JavaScript, native Go and experimental Rust compiler hosts.
- Content-verified incremental cache and optional Go package layout.
- Go runtime, FFI bridge and event loop.
- Compiler bootstrap documentation, checksums and clean-install checks.
- Publication scope, limitations, migration, CLI, quickstart and troubleshooting
  documentation.
- npm package allowlist and package-surface check.
- CI for Linux arm64/amd64 and macOS arm64.
- Nix packages, apps, development shell and application checks with pinned
  frontend, Node.js and Go toolchains.
- Public, commit-pinned bootstrap library inventory and `bin/setup --locked`.
- Versioned Argonaut codec adaptation for the native bootstrap.

### Fixed

- Go `int32` FFI arguments and results preserve signed integer values through
  scalar, array and callback bridges instead of falling through to pointer
  unboxing.

- The private output-barrier cache test now copies the `c1c` module resolved by
  `build-cache/go.mod`.
- Cache transition tests pin the monolithic layout and disable pack publication
  when they inspect individual cache objects.
- The context-transition check accounts for prepared fingerprints that are
  legitimately reused within a run.

### Known limitations

- The backend remains experimental and is not a drop-in replacement for the
  upstream PureScript compiler.
- The typed compiler fork and Go library ports are separate prerequisites.
- Stock PureScript libraries expose JavaScript FFI and may fail at runtime when
  a foreign declaration is reached.
- Windows, 32-bit targets, daemon/resident modes and the Rust host are outside
  the `0.1.x` production contract.
- Performance figures are measurements, not guarantees.

### Security

- No public security release has been made yet. See `SECURITY.md`.

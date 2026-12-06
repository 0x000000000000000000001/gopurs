# Performance Optimization Plan (`gopurs` & `purescript-backend-optimizer`)

This roadmap tracks runtime performance improvements motivated by the Go Core benchmark suite in [altbak.pub](https://github.com/0x000000000000000000001/altbak.pub#go).

## Guiding Principles

1. **Generality over benchmark specialization (hard rule):**
   - Every optimization in `gopurs`, `purescript-backend-optimizer`, or `mu` must address a **general language, IR, or runtime mechanism** (e.g. pattern-guard lowering preserving TCO/ownership, unboxed monadic calling conventions, stack-returned small ADTs, linear collection mutation, asymmetric map merging).
   - **Never** hardcode benchmark names, fixed field/constructor shapes tailored to one test, or brittle micro-pattern matches that create an illusion of speed on a single benchmark while failing on minor variations.
   - Each new optimization must ship with generalized unit/e2e regressions covering varied types, shapes, aliasing/non-linear fallbacks, Release & `--dev` modes, and JS-vs-native output identity.
2. **Empiricism first:**
   - Never guess where time goes. Before designing a pass, inspect the generated Go and collect CPU + allocation profiles (`go test -bench -cpuprofile -memprofile` / `pprof`).
   - Always evaluate results against the official baselines recorded in `altbak.pub/README.md`, and verify that real workloads (self-hosted `gopurs-native`, `mu`, `b8x`) do not regress in compile time or code size.

---

## Current Baseline (`altbak.pub` Go Core Table — 106 benchmarks)

Reference snapshot from [altbak.pub Go core table](https://github.com/0x000000000000000000001/altbak.pub#go) (Apple M4 Pro, macOS arm64, Go 1.27):

| Subset | `gopurs` Total | `/C` | `μ/C` | `Q₂/C` | `Q₄/C` | `G/C` | `/JS` | `Q₄/JS` |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **Stable (100 benchmarks)** | 21.52 ms | 0.92x | 1.34x | 1.30x | 3.13x | 1.04x | 0.087x | 0.85x |
| **WIP (6 benchmarks)** | 0.82 ms | 18.34x | 22.89x | 16.44x | 73.04x | 14.35x | 0.21x | 0.87x |
| **All (106 benchmarks)** | **22.34 ms** | **0.96x** | **2.56x** | **1.31x** | **73.04x** | **1.20x** | **0.089x** | **0.87x** |

**Key takeaway:** On the 100 `Stable` benchmarks, `gopurs` is already at parity with `clang -O3` C (`G/C = 1.04x`, `0.92x` total). The 6 `WIP` benchmarks alone pull `μ/C` from `1.34x` to `2.56x`, `G/C` from `1.04x` to `1.20x`, and `Q₄/C` from `3.13x` to `73.04x`. Resolving the structural compiler bottlenecks behind these 6 patterns should bring the full 106-benchmark suite to **`G/C ≈ 1.05x`, `μ/C ≈ 1.35x`, `Q₄/C ≈ 3.1x`, `Q₄/JS < 0.85x`**, while directly speeding up `gopurs-native`, `mu`, and `javapurs-native`.

---

## Completed Results (`altbak.pub` Official Go Core + WIP Suite — `GOGC=800`, 2-stage fixed-point `bin/gopurs-native`)

All 6 Priority 1 WIP benchmarks, Finding A (`set/ops-1000` restoration), and Finding B (`mu` vs `purs-tast` parity) have been implemented via general, semantics-preserving passes in `purescript-backend-optimizer` and `gopurs`, verified with generalized positive/negative/aliasing/race regression tests, 103/103 exact output match, and a bit-for-bit identical 2-stage self-hosted fixed point:

| Benchmark | README Release Baseline | **Measured Now** | **Speedup** | `googoo` | **vs `googoo`** | General Mechanism Implemented |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `list/sort-guard-struct-1000` | 375.24 μs | **69.58 μs** | **5.39x** | 378.19 μs | **5.44x faster** | Multi-ctor sum-seed & guard-preserving TCO + slab allocation (`bfccc23d`, `ef785637`) |
| `ast/traverse-state-2000` | 274.55 μs | **42.30 μs** | **6.49x** | 94.28 μs | **2.23x faster** | PBO HO dict-member inlining + `EvalLocal` extern forwarding + `ArrayTraverseState` (`3795310`, `730dec81`) |
| `parser/combinator-expr-100` | 55.23 μs | **25.98 μs** | **2.13x** | 55.36 μs | **2.13x faster** | `StringIsCachedASCII` inline fast path, bare-lambda beta-reduction, single-call inline TCO `LetRec`, `TailReturnPass`, `splitRecWrappers` + `MutualTailRec` rollback (`e667bf9f`) |
| `graph/bfs-topo-500` | 23.45 μs | **18.68 μs** | **1.26x** | 36.03 μs | **1.93x faster** | Effect-ordered slab extraction for records/structs/IIFEs, exact-size 2-pass `List.reverse` helper, inlinable `BorrowIntArray` (`5e815316`) |
| `map/union-with-asymmetric-2000` | 70.56 μs | **49.92 μs** | **1.41x** | 870.96 μs | **17.45x faster** | Compact AoS `ordStrOAMap` + 64-bit hash-tagged slots, SWAR hash/prefix, inline `vr.leaf` union combine, closure-free Hoare introsort (`b41a9c73`) |
| `transformers/writer-tell-1000` | 19.13 μs | **6.84 μs** | **2.80x** | 17.98 μs | **2.63x faster** | `EndoWorkers` product-field & direct difference-list promotion + `SlabLoops.optimizeRecursive` pointer-slab workers (`681d60d8`) |
| **Total (6 WIP)** | **818.16 μs** | **213.30 μs** | **3.84x** | **1,452.80 μs** | **6.81x faster** | Zero regressions across all 97 Stable benchmarks; bonus Stable gains on `generic-eq-ord-show-2000` (1.34x), `number/show-loop-1000` (1.33x), `cp-take-unicode-1500` (1.20x), `set/ops-1000` (restored to 10.03 μs) |

- **Finding A (`set/ops-1000` & `SemTyped` preservation):** PBO `7da5f0a` + `gopurs` `6c561faa` — restored `set/ops-1000` to `10.03 μs`.
- **Finding B (`mu` vs `purs-tast` parity):** PBO `9de6340` + `gopurs` `6a9e103d` — 103/103 exact outputs, 0 parity gaps > 1.15x.

---

## Priority 1 — Structural Bottlenecks Exposed by the 6 WIP Benchmarks (Completed)

### 1. [x] Guarded tail-recursive loops over `Map` / `List` of records (`list/sort-guard-struct-1000`)

- **Result:** `375.24 μs -> 69.58 μs` (**5.39x faster**, `5.44x` faster than `googoo`).
- **Baseline:** `375.24 μs` (**`73.04x /C`**) vs FP Go FFI `36.76 μs` (`7.16x /C`), Imperative Go FFI `27.81 μs` (`5.41x /C`), `googoo` `378.19 μs`.
- **Real-world mirror:** Directly mirrors `PureScript.Backend.Optimizer.CoreFn.Sort.runSort` (topological sort with a pattern-guard fallback on `Map.lookup` + `Map.insert` + `foldr (Cons <<< Right)` pushing dependencies onto a `List` stack).
- **General optimization targets (`gopurs` / `pbo`):**
  - Keep pattern-guard fallbacks (`| Just (Tuple v x) <- ..., pred -> ...`) from defeating tail-call loop lowering, linear `Map`/`List` ownership analysis, or worker unboxing.
  - Eliminate per-iteration boxing/unboxing of structured record payloads inside `Either` / `Tuple` / `List` / `Map` values.
  - Fuse `Array` `foldr` into `List` `Cons` (or general `Array` `foldr` with known function composition) into direct reverse-index loops without intermediate closures.

### 2. [x] Unboxed `State` / `StateT s Identity` across recursive `Traversable` (`ast/traverse-state-2000`)

- **Result:** `274.55 μs -> 42.30 μs` (**6.49x faster**, `2.23x` faster than `googoo`, within `1.13x` of imperative Go FFI `37.38 μs`).
- **Baseline:** `274.55 μs` (**`18.64x /C`**, **`0.87x /JS`**) vs `googoo` `94.28 μs` (`6.40x /C`), FP Go FFI `38.15 μs` (`2.59x /C`), Imperative Go FFI `37.38 μs` (`2.54x /C`).
- **Real-world mirror:** Monadic AST rewriting (`rewrite :: Node -> State Int Node` calling `traverse rewrite syn` over recursive ADTs containing `Array a` and `Array (Tuple a a)`), pervasive across `gopurs`, `pbo`, and `mu`.

### 3. [x] Recursive newtype combinator functions returning small sum/product results (`parser/combinator-expr-100`)

- **Result:** `55.23 μs -> 25.98 μs` (**2.13x faster**, `2.13x` faster than `googoo`).
- **Baseline:** `55.23 μs` (**`22.44x /C`**) vs FP Go FFI `14.08 μs` (`5.72x /C`), Imperative Go FFI `4.37 μs` (`1.77x /C`), `googoo` `55.36 μs`.
- **Real-world mirror:** Recursive-descent parser combinators (`newtype Parser a = Parser (String -> Int -> Either Int (Tuple Int a))` with `bind`, `apply`, `alt`, `pure`).

### 4. [x] Loop-local state records, two-list queues, and linear `Set` updates inside inner folds (`graph/bfs-topo-500`)

- **Result:** `23.45 μs -> 18.68 μs` (**1.26x faster**, `1.93x` faster than `googoo`, `1,035 -> 37` allocs/op).
- **Baseline:** `23.45 μs` (**`14.25x /C`**) vs Imperative Go FFI `1.85 μs` (`1.12x /C`), `googoo` `36.03 μs`.
- **Real-world mirror:** Worklist / BFS traversal maintaining a persistent `Set` and functional queue `{ front :: List a, back :: List a }`, updated via `foldl step { vis, q } nbrs`.

### 5. [x] Asymmetric `Map.unionWith` and linear ownership merges (`map/union-with-asymmetric-2000`)

- **Result:** `70.56 μs -> 49.92 μs` (**1.41x faster**, `17.45x` faster than `googoo`, `-46%` memory: `117 KB -> 63.5 KB/op`; also sped up `map/string-keys-1000`).
- **Baseline:** `70.56 μs` (**`4.26x /C`**) vs FP Go FFI `38.17 μs` (`2.30x /C`), Imperative Go FFI `38.02 μs` (`2.29x /C`), `googoo` `870.96 μs`.
- **Real-world mirror:** Merging small per-module/per-step delta maps into a large accumulated environment map (`Array.foldl (\acc small -> Map.unionWith f acc small) Map.empty deltas`).

### 6. [x] `WriterT w Identity` accumulator unboxing & `Endo` / difference-list deforestation (`transformers/writer-tell-1000`)

- **Result:** `19.13 μs -> 6.84 μs` (**2.80x faster**, `2.63x` faster than `googoo`, beating FP Go FFI `8.86 μs`; `2,046 -> 10` allocs/op).
- **Baseline:** `19.13 μs` (**`4.71x /C`**) vs FP Go FFI `8.86 μs` (`2.18x /C`), Imperative Go FFI `4.20 μs` (`1.03x /C`), `googoo` `17.98 μs`.
- **Real-world mirror:** Recursive tree/AST collection via `WriterT (Endo Function (List a)) Identity Unit` (`tell (Endo (Cons v))`).

---

## Priority 2 — Targeted `Stable` Opportunities (General Wins Only)

Once the 6 WIP bottlenecks are resolved, the remaining highest-leverage general targets in the `Stable` table are:

1. **Polymorphic typeclass dispatch (`typeclass/polymorphic-dispatch-10000` — `21.48 μs`, `3.13x /C`, current Stable `Q₄/C` vs `googoo` `13.41 μs`, Imp Go FFI `6.36 μs`):**
   - Inspect why closed-dictionary specialization / devirtualization leaves overhead compared to direct dispatch.
2. **Ordered `Map` & `List` general overhead (`map/string-keys-1000` `2.89x /C`, `map/composite-key-1000` `2.82x /C`, `list/pipeline-10000` `2.87x /C`, `pure/list-cons-100000` `2.51x /C`):**
   - Re-measure after Priority 1 (#1, #4, #5), then profile remaining comparator/node-allocation hotspots.
3. **Specific spots where `googoo` currently edges ahead of `gopurs`:**
   - `tailrec/tailRecM-effect-10000` (`57.87 μs` vs `40.97 μs`)
   - `either/traverse-either-1000` (`6.65 μs` vs `4.02 μs`)
   - `record/builder-rowops-1000` (`5.84 μs` vs `4.09 μs`)
   - `transformers/reader-state-effect-1000` (`2.32 μs` vs `1.37 μs`)
   - `pure/pattern-match-10000` (`8.28 μs` vs `6.28 μs`)
4. **Total absolute runtime weight (`JSON to Typed AST` — `12.69 ms`, 57% of total, `1.20x /C`):**
   - Already faster than imperative Go FFI (`15.88 ms`), but even a 15–20% general speedup in decoder/ADT allocation shaves ~2 ms off the 22.34 ms total.

---

## Priority 3 — Go FFI Developer Experience (DX) Backlog

1. **`//go:embed` support in Go FFI `.go` files:**
   - Detect `//go:embed` directives in FFI `.go` files (alongside `.purs` modules), validate that patterns remain under the module directory and match at least one file before `go build`.
   - Copy matched files/globs/directories into a per-module isolated subdirectory under `output/purescript/` (e.g. `_embed/<Mod>/...`) and rewrite the corresponding `//go:embed` directives to prevent collisions across modules in the unified `purescript` package, including embedded assets as incremental build-cache inputs.
2. **Function fields (`func(...)`) inside Go structs mapped to closed PureScript records (`Structured.purs`):**
   - Extend `Gopurs.FfiBridge.Structured` (and validation/conversion in `Values.purs`) to accept `TFunc` fields (typed callbacks, `EffectFnN`, pure/curried functions, and `Array` of callbacks) in Go structs mapped to closed PureScript records (e.g. configuration/handler records `{ onOpen, onMessage, onClose }`), with unit + e2e regression tests including negative/incompatible-type cases.

---

## Verification Checklist per Optimization

- [x] Profiled before & after (`pprof` CPU + allocations) on the motivating workload.
- [x] Generality audit: fires on structurally varied inputs (different record/ADT/monad types), with sound fallback on aliasing or dynamic escape.
- [x] Added focused unit + e2e regression tests in `gopurs` (`tools/tests/`, `runtime/*_test.go`).
- [x] Verified Release & `--dev`, JS vs native output identity, `go test -race`, and `npm run check:docs`.
- [x] Benchmarked in `altbak.pub` against official `altbak.pub/README.md` baselines and verified 2-stage fixed-point `bin/gopurs-native` bootstrap (0 bytes diff).

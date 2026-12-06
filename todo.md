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

## Priority 1 — Structural Bottlenecks Exposed by the 6 WIP Benchmarks

### 1. Guarded tail-recursive loops over `Map` / `List` of records (`list/sort-guard-struct-1000`)

- **Baseline:** `375.24 μs` (**`73.04x /C`**) vs FP Go FFI `36.76 μs` (`7.16x /C`), Imperative Go FFI `27.81 μs` (`5.41x /C`), `googoo` `378.19 μs`.
- **Real-world mirror:** Directly mirrors `PureScript.Backend.Optimizer.CoreFn.Sort.runSort` (topological sort with a pattern-guard fallback on `Map.lookup` + `Map.insert` + `foldr (Cons <<< Right)` pushing dependencies onto a `List` stack).
- **Empirical first step:** Inspect generated Go + `pprof` (`alloc_space` / `cpu`) for `Test.ListSortGuardStruct1000`.
- **General optimization targets (`gopurs` / `pbo`):**
  - Keep pattern-guard fallbacks (`| Just (Tuple v x) <- ..., pred -> ...`) from defeating tail-call loop lowering, linear `Map`/`List` ownership analysis, or worker unboxing.
  - Eliminate per-iteration boxing/unboxing of structured record payloads inside `Either` / `Tuple` / `List` / `Map` values.
  - Fuse `Array` `foldr` into `List` `Cons` (or general `Array` `foldr` with known function composition) into direct reverse-index loops without intermediate closures.
- **Generality bar:** Must work for arbitrary guarded tail-recursive loops over any record/ADT payload and any `Map`/`List` operations—not tied to `Either`/`Tuple`/`Boolean` or topological sort.

### 2. Unboxed `State` / `StateT s Identity` across recursive `Traversable` (`ast/traverse-state-2000`)

- **Baseline:** `274.55 μs` (**`18.64x /C`**, **`0.87x /JS`**) vs `googoo` `94.28 μs` (`6.40x /C`), FP Go FFI `38.15 μs` (`2.59x /C`), Imperative Go FFI `37.38 μs` (`2.54x /C`).
- **Real-world mirror:** Monadic AST rewriting (`rewrite :: Node -> State Int Node` calling `traverse rewrite syn` over recursive ADTs containing `Array a` and `Array (Tuple a a)`), pervasive across `gopurs`, `pbo`, and `mu`.
- **Empirical first step:** Inspect generated Go for `rewrite` and `traversableSyntax.traverse`, and check why `StateIdentityOps` / `ArrayTraverse` do not unbox the state thread.
- **General optimization targets (`gopurs` / `pbo`):**
  - Extend `State` / `StateT s Identity` unboxing so recursive workers take the unboxed state parameter directly and return `(Result, State)` (or thread a stack-local state slot) with zero per-node `State` closure or `Tuple` heap allocation.
  - Specialize `Array` `traverse` (and `Applicative` `<$>` / `<*>` chains) under `StateT s Identity` into a direct loop threading the unboxed state.
- **Generality bar:** Must apply to any `StateT s Identity` recursive function and `Traversable` instance over arbitrary state types (unboxed scalars or structs) and container ADTs.

### 3. Recursive newtype combinator functions returning small sum/product results (`parser/combinator-expr-100`)

- **Baseline:** `55.23 μs` (**`22.44x /C`**) vs FP Go FFI `14.08 μs` (`5.72x /C`), Imperative Go FFI `4.37 μs` (`1.77x /C`), `googoo` `55.36 μs`.
- **Real-world mirror:** Recursive-descent parser combinators (`newtype Parser a = Parser (String -> Int -> Either Int (Tuple Int a))` with `bind`, `apply`, `alt`, `pure`).
- **Empirical first step:** Inspect generated Go + `pprof` for `exprP`, `termP`, `atomP`, `natP` to separate closure allocation cost from `Either`/`Tuple` heap boxing cost.
- **General optimization targets (`gopurs` / `pbo`):**
  - Eta-expand / arity-raise newtype-wrapped multi-argument functions (`String -> Int -> R`) across `bind`/`alt`/`apply` combinators so mutually recursive combinator calls dispatch directly without allocating intermediate `Parser` closures per token.
  - Stack-return small closed sum/product results (`Either e (Tuple i a)` / `Maybe (Tuple i a)`) as unboxed Go value structs / multi-returns when they do not escape as polymorphic `Value`.
- **Generality bar:** Must generalize to any arity-N function newtype and any small closed result ADT (parsers, state-with-error `ExceptT e (State s)`, decoders).

### 4. Loop-local state records, two-list queues, and linear `Set` updates inside inner folds (`graph/bfs-topo-500`)

- **Baseline:** `23.45 μs` (**`14.25x /C`**) vs Imperative Go FFI `1.85 μs` (`1.12x /C`), `googoo` `36.03 μs`.
- **Real-world mirror:** Worklist / BFS traversal maintaining a persistent `Set` and functional queue `{ front :: List a, back :: List a }`, updated via `foldl step { vis, q } nbrs`.
- **Empirical first step:** Inspect generated Go + `pprof` for `bfs`, `popQ`, and `foldl step`.
- **General optimization targets (`gopurs` / `pbo`):**
  - Scalar-replace / unbox small loop-carried state records (`{ vis, q }`, `{ front, back }`) and transient `Maybe (Tuple ...)` destructuring results so inner `Array.foldl` updates keep fields in local Go variables.
  - Propagate linear ownership for `Set` (`Map k Unit`) across outer tail-rec loops and inner `Array.foldl` loops so uniquely owned sets update in place instead of cloning paths on every neighbor.
- **Generality bar:** Must apply to any loop-local record accumulator and uniquely owned `Map`/`Set` updated inside nested `foldl` / tail-recursive loops.

### 5. Asymmetric `Map.unionWith` and linear ownership merges (`map/union-with-asymmetric-2000`)

- **Baseline:** `70.56 μs` (**`4.26x /C`**) vs FP Go FFI `38.17 μs` (`2.30x /C`), Imperative Go FFI `38.02 μs` (`2.29x /C`), `googoo` `870.96 μs`.
- **Real-world mirror:** Merging small per-module/per-step delta maps into a large accumulated environment map (`Array.foldl (\acc small -> Map.unionWith f acc small) Map.empty deltas`).
- **Empirical first step:** Inspect generated Go + `pprof` for `Map.unionWith` and check `LinearOrdMapLoops` / `MapOps` admission.
- **General optimization targets (`gopurs` / `gopurs-ordered-collections`):**
  - Admit `Map.unionWith` (and `Map.union`) into linear ownership loops when the accumulator map is uniquely owned, mutating it in place.
  - Add a general size-asymmetric fast path: when `|rhs| << |lhs|` (or vice versa), iterate the smaller map and insert/combine directly into the larger map in `O(m log n)` instead of splitting/traversing the entire larger tree.
- **Generality bar:** Must preserve exact `Data.Map.unionWith` combining argument order (`f leftVal rightVal`) and non-linear persistence semantics whenever the accumulator is aliased.

### 6. `WriterT w Identity` accumulator unboxing & `Endo` / difference-list deforestation (`transformers/writer-tell-1000`)

- **Baseline:** `19.13 μs` (**`4.71x /C`**) vs FP Go FFI `8.86 μs` (`2.18x /C`), Imperative Go FFI `4.20 μs` (`1.03x /C`), `googoo` `17.98 μs`.
- **Real-world mirror:** Recursive tree/AST collection via `WriterT (Endo Function (List a)) Identity Unit` (`tell (Endo (Cons v))`).
- **Empirical first step:** Inspect generated Go + `pprof` for `collect` and `execWriterT`.
- **General optimization targets (`gopurs` / `pbo`):**
  - Unbox `WriterT w Identity a` returns (`Tuple a w`, especially when `a = Unit`) to avoid `Tuple` heap allocations on every recursive bind.
  - Thread `Endo` (`a -> a`) composition chains directly as an accumulator parameter (`collect(node, tail)`) when `WriterT (Endo Function t) Identity` is consumed by `unwrap (execWriterT ...) init`, eliminating the O(N) closure chain.
- **Generality bar:** Must apply to any `WriterT` monoid accumulator (and `Endo Function t` for any `t`) without assuming `BTree` or `List Int`.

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

## Verification Checklist per Optimization

- [ ] Profiled before & after (`pprof` CPU + allocations) on the motivating workload.
- [ ] Generality audit: fires on structurally varied inputs (different record/ADT/monad types), with sound fallback on aliasing or dynamic escape.
- [ ] Added focused unit + e2e regression tests in `gopurs` (`tools/tests/`, `tests/passing/`).
- [ ] Verified Release & `--dev`, JS vs native output identity, `go test -race`, and `npm run check:docs`.
- [ ] Benchmarked in `altbak.pub` against official `altbak.pub/README.md` baselines and checked `gopurs-native` / `b8x` compile time & binary size.

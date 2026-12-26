# `gopurs` Fix Report (`blitz-fix/gopurs`)

- **Worktree:** `/Users/0x1/Documents/htdocs/blitz-24h/fix-gopurs`
- **Branch:** `blitz-fix/gopurs` (branched from `v1.8.0` / `112fbf3a`)
- **Compiler & Oracle Versions:** `gopurs` JS bundle built from this worktree in `/tmp/gopurs-harness/bin/gopurs.js`, Go `1.27.0` (`darwin/arm64`), official oracle `/opt/homebrew/bin/purs` (`0.15.15`) + Node.js `v24.8.0`.
- **Merge Overlap with `blitz-24h/gopurs-cache-fuzz`:** **0 overlapping files** (verified via `comm -12`).

---

## 1. Summary of Commits on `blitz-fix/gopurs`

1. `ab765eaa` `fix(codegen): escape UTF-8 BOM (U+FEFF) in Go string literals across all hosts`
2. `d716b061` `fix(opt): mark dead OrdMap branch carrier temporaries used after Finish rewrite`
3. `19c8e1ae` `fix(opt): prune unused Go labels after BCE fast-path branch folding`
4. `9b515e7e` `fix(codegen): exclude local directEffects helpers from cold-branch outlining`
5. `0f2efe2a` `fix(opt): execute opaque effect nodes with inEffectBlock=true in PrivateSTRegions`
6. `b6090171` `perf(runtime): keep IntArray zero-copy as TypeIntArray to eliminate BorrowIntArray ping-pong`
7. `c610a8fa` `perf(codegen): lower curried Data.Array.index/unsafeIndex directly in O(1)`
8. `45173a59` `perf(codegen): do not outline effectful early exits or mutable-handle fallbacks as cold branches`
9. `421d26c0` `perf(codegen,opt): lower Data.Array.ST.Partial.peek/poke directly and support String STArrays`
10. `78ea2c2b` `fix(runtime,codegen): match ECMAScript Math.pow/round semantics and honor process exit code on normal return`
11. `96c702ec` `fix(runtime,fusion,patches): align UTF-16 split/toUpper runtime and add verified sibling FFI patches`
12. `39b279b9` `test(opt): align string-split-fold empty-separator oracle with UTF-16 code-unit split`
13. `5e3109db` `perf(codegen): propagate STArray element types across replicate/range binds and hoisted local effect workers`
14. `6f44a22e` `docs: add FIX_REPORT.md summarizing all gopurs fixes, benchmarks, patches, and merge notes`
15. *(hardening commit)* `fix(runtime): clamp +/-Inf to 0 in intClampFloat and keep STArrayPushAll(TypeIntArray) unboxed`

---

## 2. Detailed Root Causes, Fixes, and Generated-Code Verification

### 2.1 [P0] Escape UTF-8 BOM (`U+FEFF`) in Go String Literals (`RC-G1`, `purs-symfony-yaml` §1.1)

- **Before:** Compiling `"\x00FEFFhi\x00FEFF"` emitted literal UTF-8 bytes `EF BB BF` inside a double-quoted Go string literal, failing Go compilation in both `--dev` and `--release` with `Main.go:12:137: invalid BOM in the middle of the file`.
- **Root Cause:** `src/Gopurs/Ast/Printer.js`, `src/Gopurs/Ast/Printer.go`, and `src/Gopurs/Ast/Printer.rs` escaped ASCII control bytes and quotes, but left `U+FEFF` unescaped. Go's lexer forbids `U+FEFF` anywhere after byte 0 of a source file.
- **Fix:** Escape `U+FEFF` as `\ufeff` consistently across all three host printers (`Printer.js`, `Printer.go`, `Printer.rs`).
- **Generated Go After:** `"\ufeffhi\ufeff"` (valid Go string literal containing exact UTF-8 BOM bytes).
- **Regression Test:** `tools/tests/ffi/native-ffi.test.mjs` (JS-vs-Go FFI host parity including `-race`), plus end-to-end `RC-G1` check against `/opt/homebrew/bin/purs` JS oracle.

### 2.2 [P0] `OrdMapBeginInt` TCO Fusion Unused Temporary (`purs-cmark` §2b)

- **Before:** Recursive `Map.insert` functions with an if/else carrier temporary failed Go compilation in `--release` with `purescript/Main.go:47:5: declared and not used: __t5`.
- **Root Cause:** In `src/Gopurs/Opt/Linear/LinearOrdMapLoops/Analysis.purs`, `rewriteStmt` replaced `return __tN` with `return __ordTx_acc.Finish()`, eliminating the only read of the bare `var __tN gopurs_runtime.Value` declaration while leaving branch assignments to `__tN` intact.
- **Fix:** Track rewritten carrier variable declarations in `rewriteStmts` and emit `_ = <varName>` after bare `var <varName> <T>` declarations whose variable has no remaining read in the rewritten remainder.
- **Regression Test:** `tools/tests/opt/linear-ordmap-unused-temp.test.mjs` (compiles and runs generated Go with `go run`).

### 2.3 [P0] BCE Loop Cloner Dangling Unused Go Label (`purs-symfony-routing` §1)

- **Before:** `purs-symfony-routing` `--release` failed Go compilation with `purescript/Main.go:119:1: label end_branch_5_f0 defined and not used`.
- **Root Cause:** In `src/Gopurs/Opt/Linear/STArrayLoops/CountedOpt.purs`, `foldKnownJustBranches` simplified `if !v.V1 { __t5 = false; goto end_branch_5 }` to an empty block, leaving `end_branch_5:` unreferenced; `Hoist.purs` then renamed it to `end_branch_5_f0:` in the fast-path clone.
- **Fix:** Added a general `pruneUnusedLabels` pass in `src/Gopurs/Opt/Linear/STArrayLoops/CountedOpt/Analysis.purs` (conservatively scanning label references without descending into closures) invoked after `foldKnownJustBranches` and before `collectDefinedLabels` in `Hoist.purs`.
- **Regression Test:** `tools/tests/opt/starray-bce-unused-label.test.mjs` + full `purs-symfony-routing --release` (363/363 pass, exact parity SHA).

### 2.4 [P0] `resolveColdBranchLocals` Undefined Local Identifier (`purs-csv` §2)

- **Before:** `purs-csv` `--release` failed Go compilation with `undefined: pushOne__3468630271_7_8`.
- **Root Cause:** `ControlExprs.resolveColdBranchLocals` excluded `moduleFunctions`, `liftedLocals`, and `inlineLoops`, but failed to exclude `context.directEffects`. A local `ST` helper lifted to `Exec_*___gopurs_local_*` had no boxed Go local variable declared, yet cold-branch outlining passed its nonexistent variable name as an argument.
- **Fix:** Exclude both `Map.member key context.directEffects` and `Map.member binding.name context.directEffects` in `src/Gopurs/Codegen/ControlExprs.purs`.
- **Regression Test:** `tools/tests/codegen/cold-branch-direct-effects.test.mjs` + full `purs-csv --release` (477/477 pass).

### 2.5 [P0] `PrivateSTRegions` Uninvoked `r.Func` Thunks (`purs-symfony-routing` §8)

- **Before:** An `ST.run` block admitted by `PrivateSTRegions` containing an opaque `UncurriedEffectApp` (such as `STArray.unsafeThaw` / `STArray.pop`) silently returned `[]` instead of `[6,4,2]`, because the generated Go wrapped the action in `gopurs_runtime.Func(...)` without invoking it.
- **Root Cause:** In `src/Gopurs/Opt/Linear/PrivateSTRegions.purs`, the `Opaque expression` arm translated `expression` with `inEffectBlock: false` (wrapping `isEffectNode` expressions into `r.Func`) and then passed the result to `executeIfOpaque`, which assumes `isEffectNode` expressions have already executed directly and skips `r.Apply`.
- **Fix:** When `isEffectNode expression` is true in `Opaque`, translate with `inEffectBlock: true` and return the typed `ExprResult` directly.
- **Generated Go After:** Direct `STArrayUnsafeThaw`, `STArrayLength`, `STArrayPopValueMaybe` calls with zero `r.Func`/`r.Apply` wrappers.
- **Regression Test:** Added 2 tests in `tools/tests/opt/st-region.test.mjs` (all 7 tests pass, including live Go execution).

### 2.6 [Major Perf Cliff] `IntArray` / `BorrowIntArray` `TypeInt32Array` Ping-Pong (`purs-symfony-yaml` §3.3)

- **Before:** `purs-symfony-yaml` `bench-large.yaml` (20 iterations) took **12.94s** (vs 127 ms in `purjs`), spending >95% of CPU time copying and re-boxing `[]int64 -> []int32 -> []int64` on every `BoxRec` / `BorrowIntArray` transition.
- **Root Cause:** `runtime/array.go` `IntArray(v []int64)` compacted slices with `len(v) > 16` into a freshly allocated `[]int32` (`TypeInt32Array`), while `BorrowIntArray` only fast-pathed `TypeIntArray`, falling back to `UnboxIntArray` (`make([]int64, N)` + widen) on every helper call.
- **Fix:** Keep `IntArray(v)` and `IntArrayRaw(v)` O(1) zero-copy as `TypeIntArray` (using `&emptyInt64Slice` for empty slices), and fast-path empty `TypeIntArray`/`TypeInt32Array` in `BorrowIntArray`. `TypeInt32Array` remains supported everywhere for explicit `Int32Array` values and `STArray` int32 backing stores.
- **After:**
  - `runtime/int64_array_and_packed_ordmap_test.go` (`TestIntArrayBorrowZeroCopyNoPingPong`): asserts **0 allocs/op** on `BorrowIntArray(IntArray(xs))` across lengths 0, 16, 17, 1024, and wide int64s.
  - Real `purs-symfony-yaml` (`bench-large.yaml`, 20 iterations): **12.94s -> 0.33s** (~39x-43x speedup, bit-exact `checksum=4431783`, 534/534 unit tests + 124/124 oracle parity pass).

### 2.7 [Major Perf Cliff] Curried `Data.Array.index` / `unsafeIndex` O(N*L) Re-Boxing in `--dev` & Residual `--release` (`purs-cmark` §2, `purs-csv` §3, `purs-symfony-routing` §4)

- **Before:** In `--dev` (and non-inlined `--release`), `Array.unsafeIndex input idx` and `Array.index input idx` called `Call_Data_Array_unsafeIndex(..., r.ArrayValues(r.IntArray(xs)), idx)`, allocating a fresh `[]r.Value` copy of the entire slice on every element read. On `purs-csv --dev stream-stress 10000 4096`, this allocated ~65 GB and hung for >180s.
- **Root Cause:** `src/Gopurs/Intrinsics/ArrayIntrinsics/Index.purs` only intercepted uncurried `Data.Array.indexImpl`, leaving curried `Data.Array.index` and `Data.Array.unsafeIndex` (and uncurried `Data.Array.unsafeIndexImpl`) to fall back to generic boxed FFI dispatch.
- **Fix:** Added `safeIndexCurried` (`Data.Array.index`), `unsafeIndexCurried` (`Data.Array.unsafeIndex`, preserving surplus-argument application for `Array (a -> b)`), and `unsafeIndexUncurried` (`Data.Array.unsafeIndexImpl`) sharing `emitCanonicalSafeIndex` / `unsafeIndex` in `Index.purs`, wired in `ArrayIntrinsics.purs` and `CallExprs.purs`.
- **Generated Go After:** Direct O(1) slice indexing (`xs[idx]` for `[]int64`, `[]float64`, `[]string`, `[]bool`, typed record slices, and `ArrayAccess` for boxed `Value`), zero `ArrayValues(...)` or `Call_Data_Array_(index|unsafeIndex)` in `Csv_Core.go --dev`.
- **Measured Impact:**
  - `purs-csv --dev stream-stress 10000 4096`: **>180s hang -> 0.29s** (>620x speedup, exact digest `5f1c9106`).
  - `purs-cmark --dev --parity spec.json`: **1.94s** (652/652 + 69/69 + 19/19 exact SHA match).
  - Multi-type regression test `tools/tests/runtime/array-curried-index.test.mjs` verified across `Int`, `Number` (`NaN`, `-0.0`, `+/-Inf`), `String`, `Boolean`, `Record`, `ADT`, `newtype`, `Array (Int -> Int)`, and constant bytes/access at lengths 16 vs 16384.

### 2.8 [Perf Cliff] Hot `ST.while` Condition Outlined as Cold Branch (`purs-csv` §5)

- **Before:** `if stopped then pure false else do p <- STRef.read posRef; pure (p < endPos)` inside `ST.while` outlined the 99.99%-hot `else` branch into `//go:noinline Call_*___gopurs_cold_branch_*`, passing `posRef` across a non-inlined call boundary on every iteration.
- **Root Cause:** `ControlExprs.isTrivialStatePassThrough` did not recognize effectful early exits (`EffectPure` of literals/locals/unit/nullary ctors/trivial record updates), and `ControlExprs` allowed outlining fallbacks that perform local mutable-state effects (`PrimEffect`, `Data.Array.ST*`, `Control.Monad.ST.Internal`, `Effect.Ref`) or capture mutable handles (`STRef`, `Effect.Ref.Ref`, `STArray`).
- **Fix:** Extended `isTrivialStatePassThrough` to cover `EffectDefer`/`EffectPure` trivial early exits, added `hasMutableEffectOp` and `isMutableHandleType` guards in `ControlExprs.purs`, while preserving legitimate pure cold-branch outlining (verified by `native-branch-results.test.mjs` and `list-producer-fusion.test.mjs`).
- **Generated Go After:** Zero `___gopurs_cold_branch_*` calls inside `ST.while` conditions in both standalone repro and `purs-csv` `Call_Csv_Core_runDfaTable` (`stream-stress 10000 4096` in `0.02s`).
- **Regression Test:** `tools/tests/codegen/cold-branch-direct-effects.test.mjs`.

### 2.9 [Perf Cliff] `Data.Array.ST.Partial.peek` / `poke` Direct Typed Indexing (`purs-deflate` Bottleneck 1)

- **Before:** `Data.Array.ST.Partial.peekImpl` and `pokeImpl` lowered to boxed `gopurs_runtime.UncurriedApp2(Get_Data_Array_ST_Partial_peekImpl(), ...)` and `UncurriedApp3(Get_Data_Array_ST_Partial_pokeImpl(), ...)`, bypassing `STArray` slice specialization and `STArrayLoops` hoisting.
- **Root Cause:** `src/Gopurs/Intrinsics/ArrayOps/STArray.purs` only matched `Data.Array.ST` (not `Data.Array.ST.Partial`), lacked `String` `STArray` fast paths (`STArrayStrs`), and `EffectExprs.ordinaryBind` / `emitBindSTReplicate` / `BindingExprs.emitNonRecursiveDirectEffect` did not propagate `STArray` element types when `UncurriedEffectApp` lacked a `Typed` wrapper or was captured by a hoisted local worker.
- **Fix:**
  - Added `STArrayThawStrings`, `STArrayReplicateString`, `STArrayPushString`, `STArrayStrs`, `STArrayPeekStringMaybeSlow`, `STArrayPokeStringSlow`, and `STArrayPartialPeek{Int,Float,Bool,String,Typed,Value}Slow` in `runtime/starray_{core,mutate,peek_poke}.go`.
  - Lowered `Data.Array.ST.Partial.peekImpl` / `pokeImpl` (and curried `peek` / `poke`) in `STArray.purs` to the exact `STArrayLoops.Common.matchSliceCond` inline slice fast-path pattern across `Int` (`int32`/`int64`), `Number`, `Boolean`, `String`, `Record` (`STArrayTyped[T]`), `newtype`, and `ADT`/`Value`.
  - Registered the new helpers in `STArrayLoops/{Common,Hoist,SliceParams/Analysis}.purs` so `STArrayLoops` automatically hoists slices, specializes closed arrays to raw `[]int32`/`[]int64`/`[]float64`/`[]bool` slices, and eliminates masked/counted bounds checks.
  - Propagated `STArray` element types in `EffectExprs.purs`, `STArray.purs`, and `BindingExprs.purs`.
- **Generated Go After:** Verified across `Int`, `Number` (`NaN`, `-0.0`, `+/-Inf`), `String` (with aliasing), `Boolean`, `Record` (unboxed struct update), `ADT`, and `newtype` (with `STArray.push` resize fail-closed). In `purs-deflate` (`Codec_Deflate_*.go`): **0** `Get_Data_Array_ST_Partial_(peek|poke)Impl` / `UncurriedApp` calls remain, `STArrayLoops` hoists `__st_h_*` slices out of DEFLATE loops, and all **215/215** tests pass (`DIGEST=5a02fc5c`).
- **Regression Tests:** `runtime/starray_slice_test.go` (`TestSTArrayPartialPeekAndStrings`) and `tools/tests/opt/starray-partial-peek-poke.test.mjs`.

### 2.10 Compiler & Runtime Semantics Fixes for `RC-G2`, `RC-G3`, `RC-G4`, `RC-G7`, and `Node.Process.setExitCode`

Audit of `gopurs` intrinsics and runtime revealed places where `gopurs` itself bypassed sibling FFI packages and diverged from ECMAScript/PureScript semantics:

- **`RC-G3` (`Data.Number.pow`) & `RC-G4` (`Data.Int.round` / `Data.Number.round`):**
  - `src/Gopurs/Intrinsics/NumericOps.purs` lowered `Data.Number.pow` to `math.Pow` (`pow(1, NaN) == 1`, `pow(-1, +/-Inf) == 1`) and `Data.Number.round` / `runtime/primitives.go` `IntRound` to `math.Round` (half away from zero: `-1.5 -> -2`).
  - Added `NumberPow` and `NumberRound` (exact ECMAScript `Math.pow` and `Math.round`, preserving `-0.0` on `[-0.5, -0.0]`, exact at `nextafter(0.5, 0)` and `|x| >= 2^52`) in `runtime/primitives.go`, updated `IntRound` and `NumericOps.purs`.
- **`RC-G2` (`Data.String.Common.toUpper`) & `RC-G7` (`Data.String.Common.split (Pattern "")`):**
  - Updated `runtime/string.go` `StringSplitLength` from `utf8.RuneCountInString` to `CountStringCodeUnits`, added `StringToUpperUnicode` (all 102 unconditional Unicode `SpecialCasing.txt` 1-to-many mappings, preserving WTF-8 lone surrogates) for `StringConcatFold.purs`, and updated `StringSplitFold.purs`'s empty-separator loop to use `StringUnconsCU`.
- **`Node.Process.setExitCode` (`purs-deflate` Bug 3):**
  - Added standalone `runtime/exit_code.go` (`SetProcessExitCode`, `GetProcessExitCode`, `SetProcessExitHook`, `ExitIfProcessExitCodeSet`) so there is zero conflict with `runtime/aff_eventloop.go` on `blitz-24h/gopurs-cache-fuzz`, and invoked `gopurs_runtime.ExitIfProcessExitCodeSet()` at the end of `main()` in `src/Gopurs/Driver/Output.purs` (`renderEntryPoint`).
- **Regression Tests:** `runtime/exit_code_test.go` (`TestNumberPowAndRoundECMAScript`, `TestProcessExitCodeState`, `TestStringSplitLengthAndUpperUnicode`) and `tools/tests/opt/string-split-fold.test.mjs`.

### 2.11 Adversarial Hardening Fixes (`intClampFloat` on `+/-Infinity` & `STArrayPushAll` Boxing Regression)

Adversarial multi-type probing caught two runtime issues, both empirically reproduced and resolved:

- **`RC-G4` (`Data.Int.{round,floor,ceil}` on `+/-Infinity` in `--dev` / non-inlined calls):**
  - **Before:** In `runtime/primitives.go`, `intClampFloat(v float64)` checked `if math.IsNaN(v) { return 0 }` but omitted `|| math.IsInf(v, 0)`. Consequently, direct `Data.Int.{round,floor,ceil}` calls lowered by `NumericOps.emitIntOps` in `--dev` returned `2147483647` / `-2147483648` for `+Infinity` / `-Infinity` instead of `0`, diverging from PureScript's `Data.Int.unsafeClamp` (`not (isFinite x) = 0`), the official `/opt/homebrew/bin/purs` JS oracle, and `--release` (where PBO inlines `unsafeClamp`).
  - **Fix:** Updated `intClampFloat` in `runtime/primitives.go` to check `if math.IsNaN(v) || math.IsInf(v, 0) { return 0 }` (preserving clamping of finite values outside int32 range to `2147483647` / `-2147483648`) and regenerated the embedded runtime.
  - **Verification:** Re-ran the E2E multi-type probe (`Data.Int.{round,floor,ceil,trunc}` direct and higher-order across `NaN`, `+Inf`, `-Inf`, `-0.0`, `+0.0`, fractional halves, int32 boundaries, `+/-1e20`, `+/-MaxFloat64`) against `/opt/homebrew/bin/purs` JS oracle: **0 diff lines** in both `--dev` and `--release`.
- **Perf Regression Exposed by `b6090171` (`STArrayPushAll` boxing on empty `STArray`):**
  - **Before:** Commit `b6090171` changed `IntArray(v)` to keep all `[]int64` slices (including `len > 16`) as `TypeIntArray`. In `runtime/starray_mutate.go`, `STArrayPushAll`'s `case TypeIntArray:` set `if st.Kind == stArrayEmpty { st.Kind = stArrayInt32s }` right before `if st.Kind == stArrayInts`, which then always evaluated false and fell through to `ArrayValues(xs); st.promoteToVals()`, boxing all `IntArray` elements into `[]Value` (`Type=12` `TypeArray` instead of `Type=28` `TypeIntArray`).
  - **Fix:** Fixed `runtime/starray_mutate.go` to set `st.Kind = stArrayInts` for `st.Kind == stArrayEmpty` under `case TypeIntArray:` and regenerated the embedded runtime.
  - **Verification:** Empirically confirmed `STArrayUnsafeFreeze(st)` after `STArrayPushAll(IntArray(make([]int64, 100)), STArrayNew())` returns `Type=28` (`TypeIntArray`) instead of `Type=12` (`TypeArray`), across lengths `0, 1, 16, 17, 100, 1024`, wide int64s, chained `pushAll`, promotion from `stArrayInt32s`, non-aliasing, `StringArray`, and `FloatArray` (`NaN`, `-0.0`, `+/-Inf`).
- **Regression Tests:** Expanded `runtime/exit_code_test.go` (`TestNumberPowAndRoundECMAScript` for `IntRound`/`IntFloor`/`IntCeil` on `NaN`, `+/-Inf`, and finite int32 bounds), added `TestSTArrayPushAllIntArrayStaysUnboxed` in `runtime/starray_slice_test.go`, and added `tools/tests/runtime/int-clamp-and-starray-pushall.test.mjs` (verifying `NumericOps` lowering + embedded runtime parity under `go test -race`).

---

## 3. Verified Sibling FFI Patches (`patches/`)

All 4 sibling FFI patches were empirically verified in `/tmp/ffi-patches/` against the official `/opt/homebrew/bin/purs` JS oracle in both `--release` and `--dev` (`0` diff lines across `RC-G1..G7`, exit status `2` on `Process.setExitCode 2`), and checked with `git apply --check` against clean copies of the upstream repos:

| Patch File | Target Repo | Bugs Addressed |
| --- | --- | --- |
| `patches/gopurs-strings.patch` | `gopurs-strings` (`src/Data/String/Common.go`) | `RC-G1` (`Trim` strips all 25 ECMAScript `WhiteSpace`/`LineTerminator` runes including `U+FEFF`), `RC-G2` (`ToUpper` full 102-entry Unicode 1-to-many `SpecialCasing` with ASCII fast path), `RC-G7` (`Split ""` UTF-16 code units with WTF-8 surrogates + `JoinWith` surrogate pair re-joining) |
| `patches/gopurs-numbers.patch` | `gopurs-numbers` (`src/Data/Number.go`) | `RC-G3` (`Pow` ECMAScript `NaN` for `pow(x, NaN)` and `pow(+/-1, +/-Inf)`), `RC-G4` (`Round` ECMAScript `Math.round`, which also fixes `Data.Int.round` in `--dev`/higher-order calls since `Data.Int.round = unsafeClamp <<< Number.round`) |
| `patches/gopurs-prelude.patch` | `gopurs-prelude` (`src/Data/Show.go`) | `RC-G5` (`ShowCharImpl` escapes `'\''`, `'\\'`, and control chars matching `Data/Show.js`), `RC-G6` (`ShowStringImpl` escapes only `0x00..0x1F`, `0x7F`, `"`, `\\` with decimal escapes and `\&` digit disambiguation, preserving UTF-8/WTF-8 bytes verbatim) |
| `patches/gopurs-node-process.patch` | `gopurs-node-process` (`src/Node/Process.go`) | `purs-deflate` Bug 3 (`SetExitCodeImpl` wires `gopurs_runtime.SetProcessExitHook` + `gopurs_runtime.SetProcessExitCode`) |

*(Note on `gopurs-integers`: `Data.Int.round` is pure PureScript `unsafeClamp <<< Number.round`, and `Data.Int.go` contains no `Round` FFI. `RC-G4` is therefore fixed completely by `gopurs` `runtime/primitives.go` `IntRound`/`NumberRound` + `patches/gopurs-numbers.patch`.)*

---

## 4. End-to-End Verification Matrix

All rewrite verifications were run in isolated `/tmp/e2e-*` copies using this worktree's compiler bundle (`/tmp/gopurs-harness/bin/gopurs.js`), comparing bit-for-bit against `/opt/homebrew/bin/purs` JS oracle:

| Suite / Project | Mode | Result | Notes |
| --- | --- | --- | --- |
| `RC-G1..G7` (with `/tmp/ffi-patches/*`) | `--release` & `--dev` | **100% PASS** (`0` diff vs `purs` JS) | Tested direct & higher-order calls, BOM, `ß`+ligatures, IEEE-754 `pow`/`round`, `show Char`/`String`, UTF-16 `split ""` |
| `Node.Process.setExitCode 2` | `--release` | **PASS** (exit `2` == oracle `2`) | Previously exited `0` |
| `purs-symfony-routing` | `--release` | **363/363 PASS** | Previously failed Go compile (BCE dangling label); exact parity SHA `8765a188...` |
| `purs-symfony-routing` | `--dev` | **363/363 PASS** | Exact parity SHA `8765a188...` |
| `purs-symfony-yaml` | `--release` | **534/534 unit + 124/124 oracle PASS** | `bench-large.yaml` (20 iters): **12.94s -> 0.33s** (~39x-43x faster, `checksum=4431783`) |
| `purs-cmark` | `--release` | **652/652 + 69/69 + 19/19 PASS** | Exact parity hash `260f532-cbc299` & render SHA `e3234082...` |
| `purs-cmark` | `--dev` | **652/652 + 69/69 + 19/19 PASS** | Completed in **1.94s** (no O(N^2) `Array.index` re-boxing hang) |
| `purs-csv` | `--release` | **477/477 + stress PASS** | Previously failed Go compile (`resolveColdBranchLocals`); 0 `cold_branch` in `runDfaTable` `ST.while`; `stream-stress 10000 4096` in **0.02s** |
| `purs-csv` | `--dev` | **477/477 + stress PASS** | `stream-stress 10000 4096`: **>180s hang -> 0.29s** (>620x speedup), 0 `Call_Data_Array_unsafeIndex` in `Csv_Core.go` |
| `purs-deflate` | `--release` | **215/215 PASS** (`DIGEST=5a02fc5c`) | **0** `Get_Data_Array_ST_Partial_(peek|poke)Impl` / `UncurriedApp` calls in `Codec_Deflate_*.go`; hoisted `__st_h_*` slices verified |
| `Data.Int.{round,floor,ceil,trunc}` + `STArray.pushAll` multi-type probe | `--release` & `--dev` | **100% PASS** (`0` diff vs `purs` JS) | Direct & higher-order `NaN`/`+/-Inf`/`-0.0`/int32 bounds, non-associative floats, BOM/astral strings, `Boolean`, `Record`, `ADT`, `newtype`, aliasing, escaping closures |
| Go runtime unit & `-race` suite (`runtime/*.go`) | `go test -race -count=1` | **PASS** (2.72s) | Includes new `+/-Inf` clamp assertions and `TestSTArrayPushAllIntArrayStaysUnboxed` |
| Targeted Node regression suite (11 files, incl. Go `-race`) | Node test runner | **24 / 24 PASS** | Includes new `tools/tests/runtime/int-clamp-and-starray-pushall.test.mjs` |
| `tools/tests/runtime/*.test.mjs` + `tools/tests/codegen/*.test.mjs` | Node test runner + Go `-race` | **321 / 321 runnable PASS** | 27 failed + 1 skipped solely due to isolated worktree layout (`../gopurs-*` sibling checkouts / `bin/gopurs.js` absent in worktree); 0 real failures |
| `tools/tests/opt/*.test.mjs` (unit) + `tools/tests/ffi/*.test.mjs` | Node test runner + Go `-race` | **620 / 620 runnable PASS** | 58 failed solely due to isolated worktree layout (`../gopurs-*` / `node_modules/purescript/purs.bin`); 0 real failures |

---

## 5. Remaining Items & Merge Notes

### Merge Notes
1. **Clean merge with `blitz-24h/gopurs-cache-fuzz`:** Confirmed **0 overlapping files** between `112fbf3a..blitz-fix/gopurs` and `112fbf3a..blitz-24h/gopurs-cache-fuzz`. Merging both branches into `main` will require zero manual conflict resolution.
2. **Post-merge build steps in main `gopurs` checkout:**
   - Run `node tools/build/embed-runtime.mjs` (regenerates `.gitignore`d `src/Gopurs/Runtime/Source.{js,go,rs}` from `runtime/*.go`, picking up both this branch's runtime changes and any `aff_eventloop.go`/`lazy.go` changes from `gopurs-cache-fuzz`).
   - Run `npm run build` / `npm run build:native` to refresh `bin/gopurs.js` and `bin/gopurs-native`.
   - Apply the 4 sibling patches in their respective repos (`git apply <path>/patches/gopurs-<pkg>.patch`):
     - `gopurs-strings` <- `patches/gopurs-strings.patch`
     - `gopurs-numbers` <- `patches/gopurs-numbers.patch`
     - `gopurs-prelude` <- `patches/gopurs-prelude.patch`
     - `gopurs-node-process` <- `patches/gopurs-node-process.patch` (requires the merged `gopurs` runtime containing `SetProcessExitCode`/`SetProcessExitHook`).
   - Re-run the full `gopurs` test suite inside the main checkout (where sibling `../gopurs-*` repos and `node_modules/purescript/purs.bin` exist) to exercise the 47 layout-dependent e2e tests as well.

### Out-of-Scope / Follow-Up Opportunities (Noted for Future Tracks)
- General `STRef` scalarization for loops outside `PrivateSTRegions` (e.g. `purs-csv` `runDfaTable` and `purs-deflate` `crc32Slice`/`findBestMatch`) and top-level constant `Array Int` table hoisting (`crc32Table`, `lengthBase`).
- Preserving `STArray` element types across module-level worker parameter specialization when a polymorphic or unannotated `STArray` is passed into a helper (`purs-deflate` `compressBlock` -> `emitLit`).

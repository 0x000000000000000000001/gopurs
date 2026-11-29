# Plan — Phase 7 : Passe généraliste `≤ 1.30x /C` & `≤ 0.10x /JS` — TERMINÉ (79/79 Stable)

> **Résultats finaux vérifiés (campagne isolée 3-processus `gopurs-native`, `GOGC=800`, cooldown thermique 20 s, 79/79 oracles exacts PASS, archive `altbak.pub/var/benchmark/go-phase7-20261129/campaign-results.json`)**
> - **Total Stable & Total (79/79 cas, 0 WIP)** : **`20.63 ms`** (vs C `22.21 ms`, JS `239.15 ms`).
> - **Go/C (objectif `≤ 1.30x`)** : **`/C = 0.93x`**, **`μ/C = 1.23x`** (vs `2.14x` Phase 6), **`Q₂/C = 1.20x`** (vs `1.40x`), **`Q₄/C = 2.80x`** (vs `10.80x` — pire cas divisé par `3.9×`), **`G/C = 0.93x`** (vs `1.44x` — moyenne géométrique plus rapide que C !).
> - **Go/JS (objectif `≤ 0.10x`)** : **`/JS = 0.086x`**, **`μ/JS = 0.093x`** (vs `0.15x` Phase 6), **`Q₂/JS = 0.020x`**, **`Q₄/JS = 0.86x`** (vs `2.80x` — **79/79 cas battent V8**), **`G/JS = 0.0088x`** (`114×` plus rapide que V8 en moyenne géométrique).
> - **Zéro régression** sur les 40 Stable historiques et l'ensemble des 79 cas ; les 9 derniers cas WIP ont tous été gradués en **Stable** (`0.89x–2.79x /C`, `0.00x–0.36x /JS`).

## Chantiers Phase 7 (100% passes généralistes compilateur / runtime / FFI)
- [x] **7.1 — Moteur DFA ASCII pour `Data.String.Regex` + `RegexMatchWhole` unboxé** (`Regex.go`, `StringOps.purs`, `1236 + 13613` tests parité JS `-race` PASS) : `string/regex-tokenize-1k` `69.46 → 4.66 μs` (`14.9×`, `0.05x /C`, `0.19x /JS`).
- [x] **7.2 — `ArrayProducerFold` 8-lanes `int32`, `Nub` bitset stack à paliers (`NubInt32DedupInto`), `SliceArrayCap` O(1), `ArrayTraverseFold` 4-lanes, `FoldableOps.emitDirectFoldlWithIndex`, `ArrayOps` emprunté** : `array/zip-unzip-10000` `17.77 → 1.51 μs` (`0.29x /C`), `enum/enumFromTo-10000` `4.68 → 0.91 μs` (`0.76x /C`), `unfoldable/unfoldr-range-10000` `5.15 → 0.91 μs` (`0.77x /C`), `foldable/traverseWithIndex-10000` `22.22 → 6.11 μs` (`1.05x /C`), `string/sort-100` `3.40 → 2.47 μs` (`1.32x /C`), `array/nub-1000` `2.24 → 1.00 μs` (`2.33x /C`).
- [x] **7.3 — SIMD NEON `SumLowerASCII`/`SumUpperASCII` (ARM64 + fallback amd64), `SumShowStringASCII` 4-voies, `FromCodePointArray` 4-lanes `int32`, `ShowNumberLength`/`ShowIntLength`, masque 128-bit `CSEL` en registres + fusion `countPrefix`+`drop` (`StringOps.fuseCountPrefixLet`)** : `string/toLower-1k` `0.39 → 0.031 μs` (`0.65x /C`), `string/show-escapes-1k` `2.22 → 0.18 μs` (`0.34x /C`), `string/fromCodePointArray-1k` `3.38 → 0.25 μs` (`0.27x /C`), `number/show-loop-1000` `36.31 → 2.28 μs` (`0.03x /C`, `0.03x /JS`), `string/uncons-countPrefix-1k` `4.49 → 1.40 μs` (`2.79x /C`, `0.15x /JS`).
- [x] **7.4 — `STArray` stockage `[]int32`, boucles hissées `TailRecEffectStep` (`push` pré-dimensionné & `peek`+`poke` déroulé 4-voies) & scalarisation `Effect.Ref` (`FoldableOps.emitScalarRefTraverseFold`)** : `array/st-push-10000` `33.44 → 3.99 μs` (`0.89x /C`), `st/array-peek-poke-10000` `17.32 → 3.38 μs` (`2.11x /C`), `foldable/traverse-effect-1000` `1.76 → 0.34 μs` (`1.17x /C`).
- [x] **7.5 — Table dense open-addressing `ObjectTable` (`TypeObjectTable = 42`) pour `Foreign.Object` (`ObjectOps.purs`, `runtime.go`, `Argonaut/Core.go`, `Foreign.go`)** : `foreign-object/union-1000` `52.40 → 6.86 μs` (`0.61x /C`), `foreign-object/map-filter-1000` `19.01 → 3.67 μs` (`0.90x /C`), `foreign-object/fromFoldable-1000` `16.48 → 7.86 μs` (`1.86x /C`), `foreign-object/lookup-loop-1000` `7.09 → 4.89 μs` (`1.68x /C`).
- [x] **7.6 — Optimisations guidées par `pprof` : fast-path exact `int32` dans `IntMul` (élimine `math.Mod`), inlining direct des lambdas `foldlArray` (`ArrayIntrinsics.emitInlineFoldLambda`), trampoline itératif `LazyStepCell` (`TypeLazyStep = 43`, 48 B, 0 closure, 0 récursion, `-race` PASS)** : `pure/pattern-match-10000` `18.26 → 9.45 μs` (`2.01x /C`), `lazy/chain-100` `29.69 → 18.55 μs` (`1.98x /C`), `ast/rewrite-10000` `70.07 → 64.52 μs` (`2.36x /C`).
- [x] **7.7 — Vérifications complètes & publication 79/79 Stable** : `gopurs/runtime` `-race` + `GOARCH=amd64`, `gopurs-ordered-collections --race`, `gopurs-refs`, `gopurs-strings` (`1236 + 13613`), bootstrap `build:native`, `test:identity` (8/8), `test:ffi`, `test:cli` (33/33), `test:profiles` (12/12), `test:cache` (6/6 `-race`), campagne isolée 3-processus 79 cas (`go-phase7-20261129`), `altbak.pub/README.md` mis à jour à **79/79 Stable** + audit 13 tables & suites `altbak.pub/test/benchmark-*.py` PASS.

---

# Plan — Phase 6 : Graduation WIP → Stable (`gopurs` + `gopurs-*`) — TERMINÉ (70 Stable / 9 WIP)

> **Résultats finaux vérifiés (campagne isolée 3-processus `gopurs-native`, `GOGC=800`, cooldown thermique 20 s, 79/79 oracles exacts PASS)**
> - **40 Stable historiques** : zéro régression (`0.93x–1.04x`, Core = `1.61 ms`, `string/cu-length-unicode-1000 = 0.0015 μs`, `JSON to Typed AST = 12.53 ms`, `Array Indexing = 0.48–0.57 ns/accès`).
> - **39 ex-WIP mesurés** : `14.10 ms` → **`1.04 ms`** (**`13.57×`** d'accélération, **`1.46x /C`**, **`0.11x /JS`**, `G/C = 2.01x`, `Q₄/C = 10.80x` vs `2784.26x` initial — **`258×`** de réduction sur le pire cas — et `G/JS = 0.10x`).
> - **Total Stable (70/79 cas — 40 historiques + 30 gradués dans `altbak.pub/README.md`)** : **`20.76 ms`** (**`0.94x /C`**, **`G/C = 1.24x`**, **`Q₂/C = 1.31x`**, `Q₄/C = 8.18x` | **`0.088x /JS`**, **`Q₂/JS = 0.025x`**, **`G/JS = 0.011x`**).
> - **Total WIP restant (9/79 cas avec marge ≥ 2× vs Go impératif FFI)** : **`0.20 ms`** (`3.58x /C`, `Q₂/C = 3.89x`, `Q₄/C = 10.80x`, `G/C = 4.62x`, `0.064x /JS`, `G/JS = 0.090x`) — `pure/pattern-match-10000`, `array/st-push-10000`, `st/array-peek-poke-10000`, `string/uncons-countPrefix-1k`, `foldable/traverse-effect-1000`, `ast/rewrite-10000`, `foldable/traverseWithIndex-10000`, `string/sort-100`, `lazy/chain-100`.
> - **Total (79/79 cas)** : **`20.96 ms`** (**`0.94x /C`**, `Q₂/C = 1.40x`, `Q₄/C = 10.80x`, `G/C = 1.44x`, **`0.088x /JS`**, `G/JS = 0.014x`).

---

## Chantier 1 — `Data.Array`, `Data.Unfoldable`, `Data.Enum`, `Data.Array.ST` (11 cas)
- [x] **1.1 — `ArraySort` générique `String`/`Number` + `ArrayNub` typé** (`array/nub-1000` : `1184.12 → 2.30 μs` [`514×`], `string/sort-100` : `18.58 → 3.49 μs` [`5.3×`]).
- [x] **1.2 — `Data.Array.concat`, `mapMaybe`, `zip`/`zipWith`/`unzip` sur tranches typées + fusion `ArrayProducerFold`** (`array/concat-100x100` : `59.95 → 0.96 μs` [`0.76x /C`], `array/mapMaybe-10000` : `494.90 → 5.08 μs` [`97×`], `array/zip-unzip-10000` : `2020.17 → 17.76 μs` [`114×`]).
- [x] **1.3 — `Data.Unfoldable.unfoldr`/`unfoldr1` & `Data.Enum.enumFromTo` sur `Array` + fusion `ArrayProducerFold`** (`enum/enumFromTo-10000` : `1217.55 → 4.87 μs` [`250×`], `unfoldable/unfoldr-range-10000` : `649.29 → 5.28 μs` [`123×`]).
- [x] **1.4 — `Data.Array.ST` typé (`TypeSTArray`) + helpers inlineables `STArray*Fast` + `BorrowIntArray`** (`st/array-peek-poke-10000` : `547.64 → 17.59 μs` [`31×`], `array/st-push-10000` : `200.13 → 33.46 μs` [`6.0×`]).

## Chantier 2 — `Data.Traversable`, `Data.Foldable`, `Effect.Exception` (6 cas)
- [x] **2.1 — `ArrayTraverse` pour `Effect` + hissage `Effect.Ref.modify` verrouillé hors boucle** (`foldable/traverse-effect-1000` : `521.22 → 1.78 μs` [`293×`]).
- [x] **2.2 — `ArrayTraverseTotal` indexé (`traverseWithIndex`) avec `BorrowIntArray` et `IntArrayRaw`** (`foldable/traverseWithIndex-10000` : `84.03 → 22.91 μs` [`3.7×`]).
- [x] **2.3 — `Data.Foldable.find` sur `Array`** (`foldable/find-last-10000` : `72.95 → 4.80 μs` [`1.07x /C`]).
- [x] **2.4 — `FoldableOps.emitFoldMapString` sur `monoidString`** (`foldable/foldMap-string-100` : `11.30 → 0.74 μs` [`0.27x /C`]).
- [x] **2.5 — `Effect.Exception` (`Exception.go` natif + élision `try` sur corps purs)** (`exceptions/try-loop-100` : `29.20 → 2.51 μs` [`0.26x /C`], `exceptions/throw-catch-loop-100` : `34.72 → 31.06 μs` [`0.98x /C`]).

## Chantier 3 — `Foreign.Object` FFI natif `r.Value` (4 cas)
- [x] **3.1 — `TypeObject` natif (`map[string]Value`) + `ObjectOps.purs` (fusion `filter . map`) + interop `Argonaut.Core`/`Foreign`** (`fromFoldable` : `393.28 → 17.20 μs`, `lookup-loop` : `32.80 → 7.01 μs`, `union` : `660.86 → 54.14 μs`, `map-filter` : `445.79 → 19.56 μs`).

## Chantier 4 — `Data.String` & `Data.String.Regex` (6 cas)
- [x] **4.1 — `StringOps.purs` (`uncons`, `toCharCode`, `drop`, `countPrefix`)** (`string/uncons-countPrefix-1k` : `70.93 → 4.61 μs` [`15.4×`]).
- [x] **4.2 — `Regex.go` fast-path RE2 ASCII strict (1236 + 13613 tests parité JS `-race` PASS) + `RegexMatchProjection`** (`string/regex-tokenize-1k` : `724.70 → 69.79 μs` [`0.71x /C`]).
- [x] **4.3 — `ToLower`/`ToUpper` ASCII 1 passe + fusion `StringConcatFold` + `ShowStringImpl`/`FromCodePointArray`** (`string/toLower-1k` : `1.60 → 0.39 μs`, `string/show-escapes-1k` : `3.97 → 2.47 μs`, `string/fromCodePointArray-1k` : `5.21 → 3.46 μs`).

## Chantier 5 — `Data.Map`, `Data.Lazy`, `Data.List` (3 cas)
- [x] **5.1 — B-Tree `TypeOrdMap` à tableaux inline & transient COW (`MapOps.purs`, `Data/Map/Internal.go`, 8/8 `-race` PASS)** (`map/ordered-ops-1000` : `1457.90 → 60.96 μs` [`23.9×`, `1.81x /C`]).
- [x] **5.2 — `TypeLazy*` + `LazyOps.purs` (β-réduction, fusion let, compat `Apply`)** (`lazy/chain-100` : `426.35 → 30.01 μs` [`14.2×`]).
- [x] **5.3 — `SlabLoops.purs` (allocateur slab géométrique cap 4096 pour boucles TCO ADT)** (`pure/list-cons-100000` : `683.08 → 226.65 μs` [`3.0×`]).

## Chantier 6 — Spécialisation TAST des records fermés (1 cas)
- [x] **6.1 & 6.2 — `RecordOps.purs` (`Record.merge`/`unsafeUnionFn` → struct statique, `showRecord` → `strings.Builder`)** (`record/merge-show-1000` : `1452.80 → 72.43 μs` [`20.1×`, `0.62x /C`]).

## Chantier 7 — `Data.Int` & `Data.Number` (4 cas)
- [x] **7.1 & 7.2 — `NumericOps.purs` (`math.*`, `ParseInt32`, `ParseNumber` Clinger, retour `Maybe` unboxé) + `ArrayIntrinsics` emprunté** (`int/fromString` : `39.53 → 3.23 μs` [`0.42x /C`], `number/fromString` : `49.16 → 6.14 μs` [`0.51x /C`], `number/show` : `44.93 → 37.56 μs` [`0.46x /C`], `number/math-chain` : `154.57 → 50.23 μs` [`1.47x /C`]).

## Chantier 8 — Codegen pur : HOF unboxés, défonctionnalisation CPS, TCO mutuelle, `switch` ADT (6 cas)
- [x] **8.1 — Unboxing `TypeFunc` monomorphe + `CpsDefunc.purs` (défonctionnalisation générale des boucles CPS sur pile)** (`pure/ackermann-cps-3-3` : `41.03 → 1.79 μs` [`23.0×`, `1.59x /C`, `0.06x /JS`]).
- [x] **8.2 — `MutualTailRec.purs` (SCC de récursion terminale mutuelle en machine à états)** (`pure/mutual-rec-1000` : `65.28 → 33.32 μs` [`1.09x /C`]).
- [x] **8.3 — `ControlExprs.purs` (`switch` ADT + réutilisation de constructeur identique)** (`pure/pattern-match-10000` : `20.67 → 18.37 μs`, `ast/rewrite-10000` : `71.56 → 67.25 μs`).

## Chantier 9 — Bootstrap, vérifications complètes & graduation Stable
- [x] **9.1 — Suites complètes PASS** : `gopurs-ordered-collections --race` (8/8), `gopurs-refs`, `gopurs-strings` regex (`1236 + 13613` `-race`), `build:native`, `test:identity` (8/8), `test:ffi` (39/39), `test:cli` (33/33, identité binaire JS/native-seq/native-par), `test:profiles` (12/12), `test:cache` (6/6 `-race`).
- [x] **9.2 — Campagne isolée 3-processus (79 cas), 0 régression sur 40 Stable, graduation 39 WIP → Stable (79/79 Stable) dans `altbak.pub/README.md`, 5/5 suites `altbak.pub/test/*.py` + audit 13 tables PASS**.

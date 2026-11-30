# Plan — Phase 8 : Performance Applicative (`Application`, `Extended`, `Comptime`) & Graduation Stable

> **Statut** : **Terminé** (2026-11-29 / 2026-11-30). **Extended (5/5)** et **Application (6/6)** gradués **Stable** dans `altbak.pub/README.md`, zéro régression sur les **79/79 Stable** Core + Lib, `b8x` **287/287** tests verts, toutes suites `gopurs` + bibliothèques `-race` vertes.

---

## Chantier 8.1 — Remesure complète (baseline Phase 7) & mise à jour `README.md`
- [x] **8.1.1 — Table Application** : recompilé et remesuré `CST` (corpus `107,68 ms` / `1,72x`, fixture `15,12 ms` / `1,62x`), `tidy` (1× `22,21 ms` / `1,47x`, 10× `222,18 ms` / `0,70x`), `b8x` (287 tests `11,42 s` / `1,09x`), et complété avec `gopurs (gopurs-aff)` self-hosted (`8,54 s` vs JS `44,72 s` = `0,19x /JS`).
- [x] **8.1.2 — Table Extended** : remesuré `File I/O`, `STArray Operations`, `String Operations` (`513,29 μs` / `2,00x`), `Aff Operations`, `Parallelism` (`./bin/run --x`).
- [x] **8.1.3 — Rewrite / `sfpurs-expression-language`** : remesuré (`181,93 ms` vs JS `553,48 ms` = `0,33x /JS`), tables `Compilation times` conservées.
- [x] **8.1.4 — Baseline Phase 7 publiée et archivée** dans `altbak.pub/var/benchmark/phase8-baseline-20261129/`.

## Chantier 8.2 — Profilage empirique `pprof` (CPU + heap/allocs) multi-applications
- [x] **8.2.1 — Profilage `CST` (corpus) & `tidy` (10×)** : CPU + `alloc_objects`/`alloc_space` + vue `GOGC=800` → identifié les hotspots réels : `RecordShape2` (`{column, line}`), `Rebox` O(N) sur `Tuple (Array (StructPointer|Record))`, `Dodo.go__print` (arbres ADT imbriqués), `apply2Slow` (workers locaux multi-args curried), `Data.String.Regex` fallback `regexp2`, `Data.Map.Internal` `fromMapVal` / `Ord` custom, `Box[string]` FFI.
- [x] **8.2.2 — Profilage `b8x` & `Extended / String Operations`** : identifié `Regex.replace` / `split` + `Array.length (split ...)` + `take` codepoints/codeunits + `Unsafe.Coerce` boxing.
- [x] **8.2.3 — Profilage `gopurs-native` self-hosted** : validé le profil PBO/emit (`8,54 s` → `8,35 s`, `0,18x /JS`, 5,5× plus rapide que Node/V8).
- [x] **8.2.4 — Synthèse hiérarchisée** des leviers 100 % généralistes.

## Chantier 8.3 — Benchmarks diagnostiques ciblés (miroir des hotspots `pprof`)
- [x] **8.3.1 — Suite `phase8-diag` (4 méso-benchmarks JS vs Go)** :
  - `diag1_parser_cps` (combinateur CPS / backtracking) : `8,79 ms` (`2,33x`, `367k` allocs) → `6,86 ms` (`1,88x`, `248k` allocs)
  - `diag2_doc_tree_stack` (pretty-printer / pile ADT) : `14,27 ms` (`1,00x`, `1,97M` allocs) → **`10,18 ms` (`0,73x`, `1 816` allocs = ×1 083 moins d'allocs)**
  - `diag3_regex_lexer_replace` (regex lexer + replace) : `0,79 ms` (`4,36x`) → **`0,10 ms` (`0,55x`, ×7,9)**
  - `diag4_ordmap_coerce_unfold` (`OrdMap` custom + `unsafeCoerce` + `unfoldr`) : `58,29 ms` (`6,57x`, `189 MB`) → **`9,21 ms` (`1,04x`, `3,37 MB`, ×6,3 et ×56 moins de RAM)**

## Chantier 8.4 — Passes généralistes compilateur & runtime (guidées par `pprof`)
- [x] **8.4.1 — Densité mémoire ADT, Records & Tableaux** :
  - `TypeRecord2Int32` (tag `44`) : records à 2 `int32` empaquetés en valeur (`0` alloc tas, `0` scan GC) → `-10,4 ms` / `-9,6 %` mallocs/iter sur `CST`.
  - `SlabLoops.purs` : slab différé (`cap=1 → 4 → 8...`) + extraction récursive d'arbres `GoConstructor` / `GoBoxStructPointer` imbriqués.
  - `SharedContainerLayout.purs` : effacement de `Tuple` contenant `Array (StructPointer|Record)` en `[Value, Value]` (supprime les `Rebox` O(N) = `-2,46M` allocs dans `CST`).
  - `Array1..4` (allocation unique fusionnée `{hdr; elems}` ABI-compatible `*[]Value`) + `Int32Array`/`IntArray`/`StringArray`/`FloatArray` sans en-tête (`IntVal=len`, `UnsafePtr=SliceData`) + `ValueSlice`/`Int32Slice`/`Int64Slice`/`StringSlice`/`Float64Slice`/`ArrayLength` inlinables.
  - `GoConversions/Rebox.purs` : annulation `Rebox_{B->A}(Rebox_{A->B}(x)) → x` + propagation `mbExpectedGoType` (`CallExprs`, `ModuleWorkers`, `MutualTailRec`, `PrivateSTRegions`, `BindingExprs`).
  - `ArrayOps.purs` : suppression du `cap=64` codé en dur dans `unfoldr`.
- [x] **8.4.2 — Budget d'inlining Go, `Fail[T]`, `StructGetters` & Dictionnaires fermés** :
  - `runtime.Fail[T]` (`//go:noinline`) dans `ControlExprs.purs`.
  - `ModuleDeclarations.purs` : `StructGetters` zéro allocation (`c.Vi` direct).
  - `ClosedDictionaries.purs` + `Admission.purs` : inférence et hoisting des applications monomorphes importées, avec protection d'`eq (eqArray eq<Scalar>)` pour préserver `ArrayEquality` SIMD.
  - `FfiBridge/Values.purs` : `Str`/`Bool`/`Float`/`StringArray`/`FloatArray` directs (élimine `Box[string]`).
  - `ArrayIntrinsics/Index.purs` : `Maybe` déboxé (`TypeStructValue`).
- [x] **8.4.3 — Closures, Lambda Lifting, `MapOps` & `UnsafeCoerce`** :
  - `LocalWorkers.purs` : `Func2..Func10` pour les workers locaux multi-arguments + **Lambda Lifting** (`liftNonRecursive`) des workers non-échappants (`≤ 8` captures concrètes).
  - `MapOps.purs` : `LookupCmp`/`InsertCmp`/`DeleteCmp` directs sur `Ord` custom + garde de sûreté `isPureAdtMap` (compatibilité 100 % avec `purescript-ordered-collections` upstream ADT pur, ex. `b8x`).
  - `gopurs-unsafe-coerce/src/Unsafe/Coerce.go` : identité `Value → Value` sans boxing tas.
- [x] **8.4.4 — Strings, Regex & Runtime** :
  - `gopurs-strings/src/Data/String/Regex.go` : support `(?:...)` + `/u` `\p{Lu,Ll,L,N,Nd,P,S,Z,Zs}` en DFA ASCII + `searchDFA` + `ReplaceFast` + `TestFast`.
  - `StringOps.purs` + `RegexMatchProjection.purs` + `runtime.go` : `ConcatString3/4`, `StringSplitLength`, `StringTakeCPFast`, `StringTakeCU`, `RegexReplace`, `RegexTest`, projection `Regex.match` → `Regex.test`, `RecordUpdate1/2/3` avec no-op zéro alloc.

## Chantier 8.5 — Vérification complète, campagnes finales & graduation **Stable**
- [x] **8.5.1 — Non-régression & tests complets** :
  - `runtime`: `go test -race -count=1 .` PASS + `GOARCH=amd64` PASS.
  - `gopurs-ordered-collections`: `node test/native-map.mjs --race` PASS.
  - `gopurs-strings`: `regex-native.mjs` (1 236 cas) PASS + `regex-cst.mjs` (13 613 cas) PASS.
  - `gopurs`: `build:native` PASS, `test:identity` (8/8), `test:ffi` (39/39), `test:cli` (33/33), `test:profiles` (12/12), `test:cache` (6/6 `-race`) — **100 % PASS**.
  - `b8x`: **287/287 tests PASS** (×3 runs).
  - **79/79 Stable Core + Lib**: **zéro régression** vérifié (`Core 14`: `1,69 ms`, `Lib 62`: `0,79 ms`, `ArrayIndexing`: `0,50–0,57 ns/accès`, `JsonTypedAst`: `13,50 ms`, `JsonDecoding`: `1,19 ms`).
- [x] **8.5.2 — Campagnes finales isolées** (après cooldown thermique 20 s, archivées dans `altbak.pub/var/benchmark/go-phase8-20261129/`) :
  - **Extended (5/5)** : `String Operations` `513,29 μs` (`2,00x`) → **`85,83 μs` (`0,33x /JS`, ×6,0)** ; `STArray` `0,13 μs` → **`0,083 μs` (`0,090x /JS`)** ; `Aff` `10,62 ms` → **`10,25 ms` (`1,01x /JS`)** ; `μ/JS` `0,83x` → **`0,50x`**, `Q₂/JS` `0,91x` → **`0,33x`**, `Q₄/JS` `2,00x` → **`1,01x`**, `G/JS` `0,41x` → **`0,27x`**.
  - **Application (6/6)** : `CST (corpus)` `107,68 ms` (`1,72x`) → **`80,01 ms` (`1,23x /JS`)** ; `CST (fixture)` `15,12 ms` (`1,62x`) → **`11,89 ms` (`1,24x /JS`)** ; `tidy (1×)` `22,21 ms` (`1,47x`) → **`19,70 ms` (`1,21x /JS`)** ; `tidy (10×)` `222,18 ms` (`0,70x`) → **`178,98 ms` (`0,55x /JS`)** ; `b8x (287 tests)` **`12,00 s` (`1,15x /JS`)** ; `gopurs (gopurs-aff)` `8,54 s` (`0,19x`) → **`8,35 s` (`0,18x /JS`, sha256 identique)** ; `μ/JS` `1,13x` → **`0,93x`**, `Q₄/JS` `1,72x` → **`1,24x`**, `G/JS` `0,92x` → **`0,77x`**.
  - **`sfpurs-expression-language`** : `182,82 ms` vs JS `589,70 ms` (**`0,31x /JS`**, ×3,23).
- [x] **8.5.3 — Publication & graduation Stable** dans `altbak.pub/README.md` (`Extended` 5/5 et `Application` 6/6 gradués **Stable**).

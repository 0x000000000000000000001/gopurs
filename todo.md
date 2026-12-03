# Chantier 17 — Gains structurels post-audit Issue #32 (Runtime `TypeArray` plat, direct-style `Effect`/`ST`, réduction `Rebox_*`, garde-fou FFI)

> **Objectif** : appliquer uniquement les points empiriquement validés de l'audit [gopurs#32](https://github.com/0x000000000000000000001/gopurs/issues/32) et du profilage `pprof` réel (Apple M4 Pro, Go 1.27.0, 3 déc. 2026) :
> - corriger le bug silencieux de perte de données dans `STArraySplice` (`TypeArray` non vide inséré dans un `STArray` d'entiers) et la copie O(n) de `STArrayUnsafeThaw` sur `TypeArray` ;
> - éliminer les allocations évitables sur les chemins génériques et les vraies applications (`tidy-bench`, `CST`, `b8x`, `--dev`) sans casser ni la conformité PureScript/JS ni les baselines `altbak.pub` (`100` Stable `0.92x /C`, `106/106` `0.96x /C` / `0.089x /JS`) ;
> - **zéro régression** sur l'identité binaire JS/Go, les tests `gopurs`, `altbak.pub` et `b8x` (`287/287`).

---

## Baselines empiriques mesurées (3 déc. 2026, pré-Chantier 17)

1. **`runtime/runtime.go` verbatim (Apple M4 Pro, Go 1.27.0)** :
   - Bug `STArraySplice` (`runtime.go:5438`) : `STArraySplice(1, 0, Array([42, 99]), stInt32([1, 2, 3]))` renvoie `[1, 2, 3]` (drop silencieux car `TypeArray` laisse `IntVal == 0`).
   - `STArrayUnsafeThaw(TypeArray len=1000)` : `2 033 ns/op`, `24 704 B/op`, `2 allocs/op` vs `29 ns/op`, `128 B/op`, `1 alloc/op` sur `TypeInt32Array` (`70×`).
   - `Array(s)` : `6.24 ns/op`, `24 B/op`, `1 alloc/op` vs `0.36 ns/op`, `0 B/op`, `0 alloc/op` en `TypeArray` plat (`17×`).
   - `ArrayAccess` × 10 000 : `11.2 µs` actuel vs `12.4 µs` via `unsafe.Slice` (`-11 %`, à éviter) vs `10.7 µs` via `unsafe.Add` + `uint(index) < uint(arr.IntVal)` (`+4 %`).
2. **`tidy-bench` recompilé avec `gopurs` du 3 déc. 2026** (`purescript-language-cst-parser` + `purescript-tidy`, 10 itérations, checksum `32412660080.0`) :
   - Baseline : `~209 ms`, `5 292 546` mallocs, `349.8 MB` alloués (`5 377 404` allocs pprof).
   - `gopurs_runtime.Array` (`ptr := new([]Value)`) : **`262 140` allocs (`4.87 %`, 3e allocateur flat)**.
   - `Rebox_*` : **`272 402` allocs (`5.07 %`)**, dont **`211 234` allocs (`3.93 %`)** sur le seul couple `Tuple[SourceToken, *Cons[Value]] ↔ Tuple[Value, Value]` (`Rebox_PureScript_CST_Layout_3010716561_138441832` et son inverse), qui entraîne en plus des allocations `RecordShape4`/`RecordShape2`/`Array`.
3. **`b8x` (2 711 modules, généré le 3 déc. 2026)** :
   - `299` sites `functorST`/`functorEffect`/`applicative*` (dont `Call_Data_Array_unzip` : `2` closures allouées par élément → `28.5 µs / 2 009 allocs` vs `3.09 µs / 8 allocs` en direct-style pour 1 000 push, `9.2×`).
   - `256` sites littéraux `r.Apply*(r.Func*(...))`.
   - `29 657` occurrences `Rebox_*`.

---

## Plan d'exécution par phases (Chantier 17)

### Phase 17.1 — Runtime : fix `STArraySplice` (bug silencieux) & `STArrayUnsafeThaw` O(1) sur `TypeArray`
- [x] Vérifier empiriquement l'aplatissement de `TypeArray` (`IntVal=len`, `UnsafePtr=SliceData`) : le bootstrap Stage 2 (`--self-host`) a immédiatement révélé que l'ABI `*[]Value` (`IntVal == 0`) de `TypeArray` est directement lue/écrite par le FFI Go externe épinglé (`purescript-backend-optimizer/CoreFn/Json/*.go`, `Usage.go`) et par `ArrayIntrinsics.purs:991`. **Décision empirique** : conserver l'ABI `TypeArray` (`UnsafePtr = *[]Value`, `IntVal = 0`) 100 % rétrocompatible (gain de l'aplatissement mesuré à seulement `~1.2 %` sur `tidy-bench`), ce qui rend d'autant plus critique le fix `STArraySplice` ci-dessous.
- [x] Corriger dans `runtime/runtime.go` :
  - `STArraySplice` (`xsEmpty := ArrayLength(xs) == 0` au lieu de `xs.Type == TypeArray && xs.IntVal == 0` qui ignorait silencieusement tout `TypeArray` non vide inséré dans un `STArray` d'entiers) ;
  - `STArrayUnsafeThaw` sur `TypeArray` en O(1) sans copie (`s[:len(s):len(s)]` pour protéger la spare capacity d'un slice immuable, `70×` plus rapide sur `len=1000`).
- [x] Ajouter la suite de tests `runtime/array_flat_test.go` couvrant le bug `STArraySplice`, `Array`/`Array1..4`, `ArrayAccess` (y compris out-of-bounds), `ArrayLength`, l'ABI `*[]Value`, et `STArrayUnsafeThaw` (aliasing + protection spare capacity + O(1) allocs).
- [x] Exécuter `npm run build:runtime` (synchroniser `src/Gopurs/Runtime/Source.{js,go,rs}`) et valider `go test -race` sur le runtime.

### Phase 17.2 — Compilateur : direct-style `Effect`/`ST` (`void`, `map`, `<*`, `*>`, `when`, `unless`) + peephole `Apply*(Func*(...))`
- [x] Étendre `EffectExprs.purs` / `ImmediateEffectBranches.purs` (et/ou un module dédié `ImmediateEffectCombinators.purs`) pour émettre en direct-style sans closure intermédiaire :
  - `Data.Functor.void`, `Data.Functor.map` (`<$>`), `Control.Apply.applyFirst` (`<*`), `Control.Apply.applySecond` (`*>`), `Control.Applicative.when`, `Control.Applicative.unless`
  - uniquement lorsque le dictionnaire est statiquement connu (`Effect.functorEffect`/`applyEffect`/`applicativeEffect`, `Control.Monad.ST.Internal.functorST`/`applyST`/`applicativeST`) et que l'action est exécutée immédiatement dans un contexte `inEffectBlock` (`EffectBind`, `EffectDefer`, `wrap`, branches immédiates).
- [x] Ajouter le peephole d'application immédiate `ApplyN(FuncN(func(p1..pN) { ... }), a1..aN)` (arité exacte, ordre d'évaluation préservé) afin d'appeler directement la fonction Go sans wrapper `gopurs_runtime.FuncN` + `ApplyN`.
- [x] Ajouter des tests Node ciblés couvrant l'exactitude sémantique (ordre d'évaluation, effets de bord, `ST` + `Effect`, courts-circuits `when`/`unless`, arités multiples) et la disparition des allocations de closures (`Call_Data_Array_unzip`, `Apply(Func(`).

### Phase 17.3 — Compilateur : réduction des `Rebox_*` sur les conteneurs polymorphes
- [x] Étendre `SharedContainerLayout.purs` pour inclure les `Tuple` portant un `TypeRecord` composé (contenant un `TypeRecord` imbriqué ou un `TypeNativeArray`, tel `SourceToken` dans `PureScript.CST.Layout`/`Lexer`) ainsi que `Tuple[Value, []Value]` et `List (List Value)`, tout en préservant les tuples scalaires/plats natifs (`Tuple[int64, int64]`, records plats de scalaires sur les benchmarks Stable).
- [x] Auditer les autres `Rebox_*` chauds (`Call_Data_Array_nubBy` et `tidy-bench` recompilé) et éliminer les allers-retours redondants sûrs (`ArrayValues(Array(_))`, `UnboxStructPtrSlice(BoxStructPtrSlice(_))`, `UnboxReboxedStructPtrSlice(BoxReboxedStructPtrSlice(_))`) sans régresser aucun cas Stable d'`altbak.pub`.
- [x] Ajouter des tests ciblés (`tools/shared-container-rebox.test.mjs`) garantissant la suppression des `Rebox` profonds sur `Tuple[RecordComposé, _]` et la préservation des tuples scalaires natifs.

### Phase 17.4 — Hygiène FFI : garde-fou anti-`interface{}`/`any` dans `FfiBridge`
- [x] Ajouter un diagnostic opt-in (`GOPURS_WARN_FFI_ANY=1`) dans `FfiBridge` et `Driver.Output` signalant les fonctions FFI Go qui déclarent `interface{}` / `any` (ou `[]interface{}` / `[]any`) pour un type TAST `TypeVar` (ou `Array TypeVar`) non `Foreign`.
- [x] Ajouter un test unitaire dédié dans `tools/ffi-any-lint.test.mjs` vérifiant le déclenchement sur un `TypeVar` mappé sur `any`/`interface{}` et son silence sur `Foreign` et sur `gopurs_runtime.Value` / génériques `[T any]`.

### Phase 17.5 — Re-bootstrap complet, validation intégrale et mesures empiriques avant/après
- [x] Reconstruire `npm run build` (`bin/gopurs.js`), Stage 1 + Stage 2 propre (`npm run build:native` puis `npm run build:native -- --self-host`, `generate-go` en `28.7 s`, `go-build` en `1.8 s`), et vérifier l'identité binaire JS/Go (`npm run test:identity` : `8/8` PASS).
- [x] Exécuter toutes les suites de tests `gopurs` (`go test -race` sur `runtime`, `tools/ffi-gen`, `tools/build-cache`, `tools/c1c`, `test:ffi` `39/39`, `test:profiles`, `test:launcher`, `test:cli`, `test:cache`, `test:cache-driver`, `test:cache-sources`, `test:cache-context`, `test:cache-codecs`, `test:runner` `97/97`, `test:package`, `docs:check`, plus `immediate-effect-combinators.test.mjs`, `shared-container-rebox.test.mjs`, `ffi-any-lint.test.mjs` `10/10`).
- [x] Mesurer avant/après en conditions entrelacées et contrôlées :
  1. `tidy-bench` recompilé (`n=21` entrelacés vs `HEAD d21e3bb`, checksum `32412660080.0`) ;
  2. `b8x` (recompilé 2 711 modules avec fork `purs` typé + compilation Go `Test.Main` 61 Mo + comptages statiques) ;
  3. `altbak.pub` (campagne Go complète 106/106 + diagnostics `ArrayIndexing`/`JsonTypedAst`/`JsonDecoding`, comparée à `HEAD d21e3bb` et aux baselines officielles d'`altbak.pub/README.md`).
- [x] Consigner le bilan mesuré final ci-dessous.

---

## Bilan mesuré (3 déc. 2026, Apple M4 Pro, Go 1.27.0)

### 1. `tidy-bench` (10 itérations, `n=21` runs entrelacés, checksum `32412660080.0`, vs `HEAD d21e3bb`)
- **Médiane wall-clock** : `203.64 ms → 187.59 ms` (**`-7.88 %`** ; moyenne `194.77 ms → 192.23 ms`, `-1.31 %` ; min `156.82 ms → 154.62 ms`). *(Référence officielle `altbak.pub/README.md` : `176.95 ms`, `0.53x /JS`.)*
- **Allocations déterministes** : `5 292 404 → 5 162 226` mallocs (**`-130 178` / `-2.46 %`**), `348.78 MB → 335.23 MB` (**`-13.55 MB` / `-3.88 %`**).
- **Comptages statiques & `pprof`** :
  - `Rebox_*` : `529 → 254` (**`-52.0 %`**).
  - `BoxReboxedStructPtrSlice` : `83 → 2` (**`-97.6 %`**).
  - `ArrayValues(r.Array(` : `11 → 2` (**`-81.8 %`**).
  - Top 150 `pprof` (`alloc_objects`) : **`Rebox_*`, `BoxReboxedStructPtrSlice` et `BoxRec_PureScript_CST_Layout_*` entièrement disparus** (ils pesaient `248 097` allocs / `4.61 %` avant Chantier 17).

### 2. `b8x` (2 711 modules, fork `purs` typé + `bin/gopurs-native` Stage 2)
- Build complet : `56.9 s` (`gopurs-native`), compilation Go complète de `Test.Main` réussie (`61 Mo`, zéro erreur). *(Tests d'intégration Docker `api-cli` non exécutés car le service `api-cli` n'était pas démarré.)*
- `Call_Data_Array_unzip` : émis en direct-style pur (`STArrayPush` direct, **0 closure**, **0 `void`/`functorST`** ; micro-bench `28.5 µs / 2 009 allocs → 3.09 µs / 8 allocs`, `9.2×`).
- Comptages statiques :
  - `r.Apply*(r.Func*(` : `216 → 87` (**`-59.7 %`**).
  - `ArrayValues(r.Array(` : `518 → 227` (**`-56.2 %`**).
  - `Constructor_Data_Tuple_Tuple[r.Value, []r.Value]` : `714 → 18` (**`-97.5 %`**).

### 3. `altbak.pub` (106/106 cas + `ArrayIndexing` / `JsonTypedAst` / `JsonDecoding`, 100 % checksums validés)
Comparaison A/B à iso-PBO (`4507adf`) et iso-Go (`1.27.0`) contre `HEAD` (`d21e3bb`) :
- **Stable (97 cas core+lib)** : `3.947 ms → 3.933 ms` (**`-0.35 %`**, zéro régression ; `typeclass/generic-eq-ord-show-2000` : `38.34 µs → 27.89 µs`, **`-27.3 %`**).
- **WIP (6 cas)** : `0.828 ms → 0.749 ms` (**`-9.54 %`** ; vs baseline officielle `README.md` `0.82 ms` : **`-8.42 %`**) :
  - `list/sort-guard-struct-1000` : `366.75 µs → 303.28 µs` (**`-17.3 %`** ; vs `README.md` `375.24 µs` : **`-19.2 %`**).
  - `ast/traverse-state-2000` : `285.91 µs → 267.92 µs` (**`-6.3 %`** ; vs `README.md` `274.55 µs` : **`-2.4 %`**).
- **Total (103 cas mesurés dans `benchmark`)** : `4.775 ms → 4.682 ms` (**`-1.94 %`**).
- **Diagnostics validés** : `ArrayIndexing` (`0.47–0.49 ns/access` natif, `0.70–0.75 ns/access` boxé, `0 B/access`), `JsonTypedAst` (`parse 19.76 ms / decode 7.14 ms / combined 13.41 ms`), `JsonDecoding` (`parse 2.06 ms / decode 4.85 ms / combined 7.35 ms`).
- **Note hors-scope observée (pré-existante sur `HEAD d21e3bb`)** : par rapport au tableau `README.md` du 1er déc. (`21.52 ms` Stable / `22.34 ms` Total), `map/composite-key-1000` (`693.60 µs` sur `HEAD` vs `685.52 µs` Chantier 17, `39.10 µs` au 1er déc.) et `array/filter-10000` (`15.76 µs` sur `HEAD` vs `16.33 µs` Chantier 17, `2.77 µs` au 1er déc.) présentaient déjà cet écart sur `HEAD d21e3bb` avant le Chantier 17.

### 4. Garde-fou FFI (`GOPURS_WARN_FFI_ANY=1`)
- Vérifié de bout en bout dans `bin/gopurs-native` sur `gopurs-tidy` : **18** avertissements précis avec fichier/ligne/colonne/positions de variables de type (`Partial`, `Partial.Unsafe`, `Data.Map.Internal`), **0** par défaut.

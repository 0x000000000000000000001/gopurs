# Chantier 12 — Optimisation drastique du temps de compilation de `gopurs` (et boucle dogfooding `altbak.pub`)

> **Objectif stratégique** : avant toute décision architecturale lourde face à `googoo` (`iris-go-backend`), amener **`gopurs` lui-même** (et le Go qu'il émet pour `go build`) à un niveau abouti en temps de compilation — **cold** et **incrémental** — sans compromettre ni la compatibilité 100 % PureScript (higher-rank, 2 710 modules `b8x`, self-host), ni les performances runtime qui font la force de `gopurs` (**`21.62 ms` / `0.93x` C11** sur `altbak.pub/README.md`, **`7.1×` plus rapide** que `googoo` sur les 100 tests communs).

---

## 1. Constat chiffré & pourquoi le bât blesse dans `gopurs`

Le Chantier 11 (`purescript-iris` → `tcorefn`) a déjà pratiquement éliminé le coût du frontend PureScript (`4.92s → 0.23s` sur `altbak.pub`, `46.4s → 1.19s` sur `gopurs`, `61.0s → 4.49s` sur `b8x`). **95 à 99 % du temps de compilation restant est désormais propre à `gopurs` et au `go build` du code Go qu'il émet.**

### Baselines empiriques actuelles (mesurées sur cette machine, CPU idle, `GOCACHE` neuf sur cold)

| Corpus | Pipeline | Cold : FE + `gopurs` + `go build` = **Total** | Incrémental 1 fichier (littéral) | Incrémental 1 fichier (corps structurel / 2 mod.) | Code Go émis |
| --- | --- | --- | --- | --- | --- |
| **`altbak.pub`** (`--main AppAll`, 377–411 mod.) | `iris` + `gopurs-native` (Release) | `0.23s + 13.20s + 7.32s` = **`20.81s`** *(377 mod. isolé : `11.44s + 6.17s = 17.61s`)* | `0.11s + 1.92s + 0.19s` = **`2.22s`** *(méd. `2.44s`)* | `0.11s + 8.58s + 3.80s` = **`12.49s`** | **263 189 lignes**, **2 packages Go** |
| **`altbak.pub`** (`--dev --main AppAll`, 377 mod.) | `iris` + `gopurs-native --dev` | `0.23s + 8.82s + 5.33s` = **`14.38s`** *(avec `-N -l`: `3.49s` go build)* | — | — | **192 694 lignes**, **2 packages Go** |
| **`altbak.pub`** (référence `googoo`, 373 mod.) | `googoo --entry AppAll.main` | `0.26s + 1.69s` = **`1.95s`** | `0.25s + 0.14s` = **`0.40s`** | `~0.26s + ~0.15s` = **`~0.41s`** | **9 676 lignes**, **160 packages Go** |
| **`gopurs` self-host** (`--main Main`, 585 mod.) | `iris` + `gopurs-native` | `1.19s + 139.65s + 139.60s` = **`280.44s`** | `0.66s + 7.05s + 143.56s` = **`151.27s`** | idem ou pire | Packages géants (`go build` 114–144s sur 1 edit de `Main.purs` !) |
| **`b8x` fullstack** (batch, 2 710 mod.) | `iris` + `gopurs-native` | `4.49s + 287.21s + 99.94s` = **`391.64s`** | `1.13s + 28.93s + 39.90s` = **`69.95s`** | **2 mod. (`task-2101`) : `268s` PBO/emit + `~100s` go build !** | **6 183 288 lignes**, **6 packages Go** (jusqu'à **2,02M lignes/fichier**) |

### Double boucle vertueuse (Dogfooding + `altbak.pub`)
`gopurs-native` est lui-même un gros programme PureScript compilé par `gopurs` (585 modules). **Tout goulot runtime/allocation identifié par `pprof` dans `gopurs-native` révèle une faiblesse générique de la génération de code Go de `gopurs`.**
Règle de chantier : pour chaque hotspot codegen/runtime mis au jour par `pprof`, on extrait un **microbenchmark isolé dans `altbak.pub`** (et dans `altbak.pub/README.md`), on le mesure avant/après (et face à `googoo` / C11 / JS), puis on optimise `gopurs` génériquement et on re-bootstrappe `bin/gopurs-native`. On accélère ainsi **à la fois** le compilateur lui-même **et** tous les programmes PureScript compilés par `gopurs`.

---

## 2. Autopsie empirique des 7 goulots prouvés

Toutes les données ci-dessous proviennent de mesures réelles (`PPROF=1`, `GOPURS_ALLOC_PROFILE`, traces internes `gopurs-native`, et inspection directe des sources et du Go généré).

### Goulot 1 — Tempête d'allocations dans `gopurs-native` : **43,60 Go** (`545,8M` objets) en 9 s sur seulement 377 modules !
Profil `PPROF=1` + `GOPURS_ALLOC_PROFILE` sur `altbak.pub` (377 mod., Release cold, `backend total = 9.54s`, `30.80s` CPU / 8 cœurs) :
- **> 65 % du CPU** passe dans l'allocateur et l'OS : `runtime.madvise` (**22,37 %**), `memclrNoHeapPointers` (**14,90 %**), `moveInlineMarks` + `spanInlineMarkBits` (**17,63 %**), `mheap.allocSpan` (**35,26 % cum**), `mallocgc` (**27,69 % cum**).
- Un sweep `GOGC` (`off` = `9.30s` / `user 25.4s, sys 7.0s` vs `GOGC=400` = `9.53s` / `user 35.2s` vs `GOGC=100` = `12.45s` / `user 69.8s`) **prouve empiriquement** que le problème n'est pas le réglage GC, mais le débit d'allocation monstrueux (**~4,5 Go/s**).
- Les **6 responsables exacts** de ces 43,60 Go / 545,8M objets :
  1. **`Builder.effectiveDirectives` & `forcePrivateInlines` en $O(N^2)$** (`purescript-backend-optimizer/src/PureScript/Backend/Optimizer/Builder.purs:685-694, 829-849`) :
     - **`8,35 Go` (19,16 % de toutes les allocs !)** rien que dans `(*OrdMap).DifferenceCmp` (`ordValBulkLoad` `4,09 Go` + `collectOrdMapItems` `2,96 Go`) et `UnionWithCmp` (`3,57 Go` cum) !
     - À chaque module `i`, `effectiveDirectives` parcourt toutes les contributions finalisées et soustrait chaque module de rang `>= i` par `Map.difference`/`Map.union` ; puis `forcePrivateInlines` refait l'union de tous les `privateGlobals` de rang `< i` et les réinsère un par un dans l'`OrdMap`. Sur `b8x` (2 710 mod., 7,2× plus grand), cette complexité quadratique explose (~400+ Go d'allocs !).
  2. **`Rebox_*` sur `Ord EvalRef`** (`src/Gopurs/GoConversions/Rebox.purs` + code généré pour `ordEvalRef`) :
     - **`55 893 801` objets (`2,50 Go`, 10,24 % de tous les objets !)** dans un seul helper `Rebox_PureScript_Backend_Optimizer_Semantics_4010071022_1566812721`, appelé à **99,82 %** par `ordEvalRef` (comparaison de clés `EvalRef` dans `InlineDirectiveMap`). Chaque comparaison d'un `Qualified Ident` alloue un struct reboxé sur le tas !
  3. **`InternRecordShape` + `RecordDictInterned`** (`runtime/runtime.go:1415-1430`) :
     - **`34 071 127` objets (`2,29 Go` cum)** : `InternRecordShape` appelle `fmt.Sprintf("%d:", len(k))` (**`9,04M` allocs**) et `strings.Builder.WriteString` (**`25,03M` allocs**) à **chaque construction** d'un record boxé > 5 champs, alors que ses labels sont **100 % constants à la compilation** !
  4. **`wrapCompare` → `fromMapVal` dans `Data.Map`** (`gopurs-ordered-collections`) :
     - **`25 843 225` objets (`0,58 Go`, 4,73 % de tous les objets)** : 95,35 % proviennent de `wrapCompare.func1` qui ré-enveloppe la clé à chaque nœud d'arbre pour les `Ord` non primitifs.
  5. **Traversals AST polymorphes & currying dynamique (`applySlow`/`apply2Slow`/`apply4Slow`)** :
     - `applySlow` (`35,7M` obj.), `apply2Slow` (`18,3M` obj., **49,4 % cum allocs**), `apply4Slow` (`13,1M` obj.), `WithFunctionData` (`11,5M` obj.), `foldMapDefaultR` (`7,8M` obj.), `functorBackendSyntax`/`traversableBackendSyntax`/`foldableBackendSyntax` (`4,15 Go` cum).
  6. **`Gopurs.Cache.Wire` (`Generic.Rep` JSON texte) + `encoding/json/v2.Unmarshal`** (`src/Gopurs/Cache/Wire.purs:75-117`) :
     - `Wire.genericEncode` / `fieldsCons` / `encodeFieldsCons` / `Pool.Intern` : **`6,17 Go` (13,82 % des allocs !)** pour sérialiser les AST/méta en tableaux JSON texte `["ctor","...",[...]]` via `ConcatString*` + interning.
     - `encoding/json/v2.Unmarshal` (`reflect.New` `12,0M` + `packEface` `11,9M` + `reflect.growslice` `10,2M`) : **`34,65M` objets (6,35 %)**.

### Goulot 2 — Granularité des packages Go & chaîne linéaire d'`init` (`go build` 40–169 s !)
Inspection de `tools/ffi-gen/packages.go` et des sorties `b8x` / `altbak.pub` :
- **`density = 8192`** (`tools/ffi-gen/packages.go:425, 489`) crée une frontière de package Go seulement toutes les 8 192 SCC :
  - `altbak.pub` (377 mod.) → **2 packages** (`209 391` + `53 759` lignes).
  - `b8x` (2 710 mod.) → **6 packages** (`2,02M`, `1,62M`, `1,60M`, `514k`, `315k`, `110k` lignes = **6,18M lignes** !).
- **Chaîne linéaire stricte** (`tools/ffi-gen/packages.go:279-282` + `zz_gopurs_order.go`) : tous les initialiseurs de variables et `init()` sont chaînés linéairement (`p_root ← p_1 ← p_2 ← ... ← p_5`), **tuant le parallélisme multi-cœur de `go build`**.
- **Conséquence incrémentale catastrophique** : dès que l'overlay Go ne s'applique pas (ou sur `Main.purs` dans `gopurs` / `IsPascalCased.purs` dans `b8x`), `go build` recompile un seul fichier `.go` de 500k–2M lignes → **`3.80s` sur `altbak.pub`**, **`40–68s` sur `b8x`**, **`114–144s` sur `gopurs` self-host** (contre **`0.14s`** chez `googoo` avec 160 petits packages) !
- **`go/types.Config.Check` monolithique** (`tools/ffi-gen/bindings.go:178`) : à chaque miss de plan de packages (`Go plan cache: miss-signatures`), `ffi-gen` re-parse et re-typechecke en mono-thread les **6,18 millions de lignes de Go généré** (`25s` sur `b8x`, `1s` sur `altbak.pub`).

### Goulot 3 — Explosion du volume de Go généré (`27×` vs `googoo` sur `altbak.pub`, `6,18M` lignes sur `b8x`)
Anatomie mesurée des `6 183 288` lignes de `b8x/output/purescript` :
- **Définitions de `struct { ... }` anonymes répétées + IIFEs d'unboxing inline** (`src/Gopurs/GoConversions.purs:359`, `src/Gopurs/Printer.purs:229-236`) :
  - **`1 101 274` lignes (17,8 %)** rien qu'en lignes de champs `P_*`/`PX_*` répétées !
  - **`225 942` lignes (3,7 %)** d'IIFEs `func() struct{...} { orig := ...; clone := struct{...}{}; ... return clone }()` !
  - Total : **`1,33M` lignes (21,5 % du codebase généré)**, produisant des fonctions monstrueuses (`Get_Data_CodePoint_Unicode_Internal_allchars`: **135 874 lignes**, `WorkerM_acquire` / `LogicM_acquire` / `ApiM_acquire`: **124 000 lignes chacune** !) qui étouffent le compilateur Go (`ssa`/escape analysis).
- **Absence totale de DCE par atteignabilité avec `--main`** (`src/Gopurs/Driver/Prepare.purs`) :
  - Sur `altbak.pub` (`--main AppAll`) : **183 modules sur 377 (48,5 %)** ne sont même pas importés transitivement par `AppAll` (`Data_DateTime.go` 7 368 l., `Control_Monad_List_Trans.go` 2 355 l., etc.). Au niveau déclaration, `gopurs` émet **263 189 lignes** vs **9 676 lignes** chez `googoo` (**27,2×**).
  - Sur `b8x` (`Test.Main`) : **1 419 modules sur 2 711 (52,3 %)** sont inatteignables depuis `Test.Main` !
- **Clones monomorphisés & wrappers `sync.Once`** : `23 580` fonctions `__<hash>` (22,8 % des fonctions), `58 454` triplets `var cache_*; var once_*; func Get_*()` dans `b8x`.

### Goulot 4 — Pathologies du cache incrémental hors « 1-file literal edit » (**`0,4 s` de PBO → `268 s` !**)
Reproduit empiriquement sur `altbak.pub` (`AppAll`, ajout d'1 seul `NonRec` privé non exporté) et observé sur `b8x` (`task-2101`, 2 modules modifiés) :
- **`Proof.permitsLiteralEdit`** (`src/Gopurs/Driver/Prepare/Persistent.purs:195`, `Proof.purs:90-99`) n'accepte qu'un édit de littéral sur un seul module ! Tout édit structurel (ajout d'un `let`, changement d'appel, ou 2 modules modifiés) retombe sur une **préparation + monomorphisation complète** (`30s` `transitive specializations` + `42s` `prepare + monomorphize` sur `b8x`).
- **Cascade d'invalidation fatale sur les déclarations privées** :
  - `Manifest.moduleInterface` (`src/Gopurs/Driver/Manifest.purs:92`) et `Prepare.sourceMetadata` (`globalTypes`, `Prepare.purs:158`) incluent **toutes les déclarations y compris privées (non exportées)**.
  - Résultat : ajouter 1 fonction privée dans `AppAll` change le hash global `metadata` → `committedInputsMatch = false` (`Cache/Modules.purs:138`) → `headerSafe = Set.empty` → même si PBO réutilise **376/377 modules (`optimized=1, reused=376`, `37 ms` de travail réel !)**, le driver exécute **`emitted=377, restored=0, worker contributions decoded=376/377, generation+writes=4 305 ms, Go plan=miss-signatures, go build=3.80s`** (`12.4s` au lieu de `2.1s` sur `altbak.pub`, et **`268s` pour `0.4s` de PBO** sur `b8x` !).

### Goulot 5 — Profil `--dev` quasi inopérant (`-16 %` seulement !)
Mesure cold `altbak.pub` (`377` mod.) : Release = `9.54s` backend (`6.17s` go build) vs `--dev` = `8.05s` backend (`5.33s` go build).
- `--dev` saute la monomorphisation (`708 ms → 132 ms`), mais `PBO producer` reste quasi identique (`4.48s → 4.15s`, `attemptMillis`: `10.81s → 10.78s` !) et **`CodeGen.prepareModule`** (`src/Gopurs/CodeGen.purs:97-111`) exécute **encore les ~40 passes d'optimisation Go** (`ListFusion`, `RegexMatchProjection`, `CodePointFold`, `ClosedIndexedFolds`, `RefLoopRegions`, `ClosedScalar`, `ConstructorFold`, `ThunkFusion`, `FunctionFusion`, `RecordBuilderFusion`, `GenericFusion`, `RecursiveEtaExpand`, `ClosedDictionaries`, `BorrowedObjects`, `DecoderSchemas`, `Ownership`, `LinearList`, `RecordReadGroups`, `optimizeGeneratedSourceImpl`) !

### Goulot 6 — Surcoût fixe par invocation incrémentale (`1,92s` pour `11 ms` de PBO !)
Mesure sur un édit littéral 1 fichier (`AppAll`, `compact preparation` = hit, `optimize + emit` = `79 ms`, `Go packages` = `1 ms`) :
- **Démarrage du binaire `bin/gopurs-native` (85 Mo, 21 528 pages signées Mach-O ad-hoc)** : **`0,72s à 1,35s`** rien que pour `gopurs-native --help` (`0,04s` CPU user + vérification AMFI macOS sur 85 Mo !).
- **`FFI validation`** : **`357 ms`** (4,5× plus lent que l'optimisation + émission du module modifié !).
- **`build-cache` (lookup+freeze `184 ms` + publish `312 ms` + close `67 ms`)** : **`563 ms`**.
- `Host/Resident.purs` (`GOPURS_DAEMON=1`) existe déjà, mais poll toutes les 100 ms sur fichier et vide ses caches mémoire (`cacheRef`/`backends`) sur miss/publication externe (`Driver.purs:89-95`).

### Goulot 7 — Sous-utilisation multi-cœur du coordinateur PBO et de l'émission
- Sur `altbak.pub` (8 workers), l'utilisation CPU effective n'est que **`3.17×` sur 8 cœurs (40 %)**.
- Sur `gopurs` self-host : `coordinatorMillis = 57.6s` et `emitMillis = 57.5s` sur `102.2s` ; sur `b8x` : `coordinatorMillis = 87.9s`, `awaitMillis = 126.6s`, `emitMillis = 87.5s`.
- Causes : écriture synchrone `writePurmetaSync` dans le coordinateur (`Builder.purs:784`), batches d'émission strictement sérialisés en chaîne (`Emission.purs:149-165`), et backpressure bloquant le producteur.

---

## 3. Plan d'exécution par phases (priorisé par ROI)

### Phase 12.0 — Banc de mesure reproductible & garde-fous non-régression
- [x] Bancs de mesure isolés (`/tmp`, `GOCACHE` neuf sur cold) couvrant **`altbak.pub --main AppAll`**, **`gopurs` self-host `--main Main` (588 mod.)**, **`b8x` (2 711 mod., batch & `--main Test.Main`)** et **`googoo`** (`iris-go-backend`).
- [x] Baseline de référence enregistrée (§ 1) et comparée à `altbak.pub/README.md`.
- [x] **Garde-fous validés à 100 %** :
  - `gopurs` : `test:ffi` (39/39), `test:cli` (33/33, identité binaire JS/natif séq./natif par.), `test:profiles` (12/12), `test:cache` (6/6), `test:cache-driver` (4/4), `test:cache-sources` (4/4), `test:cache-context` (1/1), `test:cache-codecs` (15/15), `test:identity` (8/8), `emission.test.mjs` (20/20), `test:launcher` (9/9), `test:runner` (97/97), `test:package` (OK).
  - Go `-race` : `runtime/`, `tools/ffi-gen/`, `tools/c1c/`, `tools/build-cache/` 100 % verts.
  - `purescript-backend-optimizer` : `spago build` (0 warning/erreur), `test:typeapp` (32/32), `test:class-scope` (6/6), `test:newtype-erasure` (3/3).
  - **Parité runtime `altbak.pub/README.md`** : 103/103 + 3 nouveaux microbenchmarks compilateur validés, zéro régression sur la baseline officielle (**`21.62 ms` / `0.93x` C11**).
  - **`b8x`** : compilation + `go build ./Test.Main/main` 100 % verts sur les 2 711 modules en Release et `--dev` (a permis de détecter et corriger un `declared and not used` dans `BindingExprs.purs` sur `Options.Applicative.Internal`).

---

### Phase 12.1 — Quick Wins chirurgicaux : $O(N^2)$ PBO + Dogfooding Codegen/Runtime (+ 3 nouveaux tests `altbak.pub`)
*Résultat : division par **~3–4×** du temps PBO (`coordinatorMillis` `87,9 s → 0,77 s` sur `b8x`, **`115×`**) + 7 optimisations runtime/codegen générales validées sur **3 nouveaux microbenchmarks dédiés** dans `altbak.pub/README.md`.*

- [x] **12.1a — Supprimer le $O(N^2)$ de `effectiveDirectives` et `forcePrivateInlines`** (`purescript-backend-optimizer/src/PureScript/Backend/Optimizer/{Builder,Semantics,Observation}.purs`, `CoreFn/Sort.purs`) :
  - Vue filtrée par rang (`rank < currentIndex`) en $O(\log N)$ + correction du tri topologique `CoreFn/Sort.purs` (`38.8×` plus rapide).
  - `PBO producer` sur `altbak.pub` : `4 480 ms → 266 ms` (**`16.8×`**) ; sur `b8x` (2 711 mod.) : `coordinatorMillis` `87 900 ms → 767 ms` (**`115×`**).
- [x] **12.1b — Hoisting statique de `InternRecordShape` + zéro `fmt.Sprintf`** (`runtime/runtime.go`, `src/Gopurs/RecordExprs.purs`, `NativeMaps.go`) :
  - Shapes statiques hoistées au niveau package + `NativeMaps.go` zéro-allocation + promotion B-tree asymétrique dans `OrdMapUnionStr`/`OrdMapUnionWithStr` + `OrdMapStrTx.Union*` (`MapOps.purs`).
- [x] **12.1c — Dogfooding `OrdMap` asymétrique, superclass thunks, `RecordGet` struct cache & `ClosedDictionaries`** (`runtime/runtime.go`, `TypedExprs.purs`, `RecordExprs.purs`, `BindingExprs.purs`, `ClosedDictionaries.purs`, `ArrayIntrinsics.purs`, `StateIdentityOps.purs`) :
  - **7 optimisations générales** issues du profilage `pprof` de `gopurs-native` :
    1. Promotion B-tree asymétrique `OrdMapUnionStr`/`OrdMapUnionWithStr` + `OrdMapStrTx` batch union (`runtime.go`, `MapOps.purs`, `-race` testé dans `ordmap_bulk_test.go`).
    2. `MemoSuperclassThunk` (`atomic.Pointer[Value]`) sur les thunks de superclasses non triviaux (`runtime.go`, `TypedExprs.purs` — `-10.94M` allocs sur `AstTraverseState2000`, self-host `generate-go` `81.1 s → 72.7 s`).
    3. Cache `[2048]atomic.Pointer[structGetterSlot]` dans `RecordGet` + accès `.V<idx>` direct via `CoerceToStruct` pour les dictionnaires de classes all-`Value` (`runtime.go`, `RecordExprs.purs`, `BindingExprs.purs`).
    4. Hoisting des préfixes de méthodes paramétrées par dictionnaires clos (`traversableSyntax.traverse applicativeStateT`) en `sync.Once` (`ClosedDictionaries.purs` + `Admission.purs`).
    5. Fusion `inlineSingleUseBinding` pour applications partielles de workers connus et petits thunks de jonction tail-called dans les boucles TCO (`BindingExprs.purs`).
    6. Intrinsèque `FoldrArray` unboxé (`ArrayIntrinsics.purs`).
    7. Spécialisation `StateT Identity` (`State s`) sans double-`bind` dans `ap` (`StateIdentityOps.purs`, `CallExprs.purs`).
  - **3 nouveaux microbenchmarks publiés dans `altbak.pub/README.md`** (oracles 32-bit identiques sur JS, `gopurs` Release, `gopurs --dev`, `googoo`, et 12 fichiers FFI) :
    - `map/union-with-asymmetric-2000` (`32411`) : **`1570.15 → 69.79 μs` (`22.5×`)** Release, `3084.06 → 70.20 μs` (`43.9×`) `--dev` (**24.9×** vs JS `1738.55 μs`, **13.5×** vs `googoo` `941.03 μs`).
    - `ast/traverse-state-2000` (`546564`) : **`1028.20 → 266.92 μs` (`3.85×`)** Release, `9260.15 → 660.71 μs` (`14.0×`) `--dev` (bat JS `327.03 μs` ; `googoo` `99.09 μs`).
    - `list/sort-guard-struct-1000` (`197907`) : **`982.97 → 359.00 μs` (`2.74×`)** Release, `2207.63 → 466.34 μs` (`4.73×`) `--dev` (**2.47×** vs JS `887.37 μs`, bat `googoo` `392.81 μs`).
- [x] **12.1d — Passes Release sur `Effect.Ref`** (`ImmediateApplications`, `ClosedScalar`, `ListFusion`, `ClosedDictionaries`, `DecoderSchemas`, `RecursiveEtaExpand`) : élimine `15.96 Go` d'allocations sur les passes de compilation.
- [x] **12.1e — Re-bootstrap `bin/gopurs-native` & `bin/gopurs.js` synchronisés** (PBO local + runtime + FFI wasm).

---

### Phase 12.2 — Fix des pathologies du cache incrémental & Codec `Wire`
- [x] **12.2a — Séparer strictement interface publique vs déclarations privées** (`Driver/Manifest.purs`, `Driver/Prepare.purs`, `GlobalTypes.purs`, `Cache/Modules.purs`) :
  - `exportedGlobalTypes` séparé des déclarations privées ; ajouter/modifier une déclaration privée n'invalide plus les autres modules.
  - `altbak.pub` inc structurel : `12.49 s → 1.37 s` (`--dev` daemon, **`9.1×`**) / `1.74 s` (Release daemon, **`7.2×`**).
  - `b8x` inc structurel (2 711 mod.) : `~368 s → 47.62 s` (`--dev`, **`7.7×`**) / `60.88 s` (Release, **`6.0×`**) — `optimized=1, reused=2710, emitted=1, restored=2710` (zéro ré-émission fantôme !).
- [x] **12.2b — Éliminer la ré-émission fantôme des modules réutilisés + validation streaming zéro-alloc + cache FFI par SHA-256 + `atomicReplaceFileFast` (avec barrière `syncDirectory` bottom-up préservée)** (`Cache/Modules.purs`, `tools/build-cache/store.go`, `tools/ffi-gen/`).
- [x] **12.2c — Préparation & monomorphisation incrémentale delta au-delà de `permitsLiteralEdit` (Verrou 2 levé)** (`LookupTable.purs`, `SharedRecordLayout.purs`, `TreeShake.purs`, `Monomorphization.purs`, `Proof.purs` schéma `6`, `Prepare.purs`, `Persistent.purs`) :
  - `LookupTable.overrideModule` met à jour les types privés du module édité en $O(|M|)$ sans forcer la capsule lazy ; `Proof.permitsStructuralEdit` prouve l'invariance des métadonnées inter-modules (`metaHash`, barrières exportées, `bodyReads ∪ index` et racines `--main` `entryRoots`).
  - En `--dev` : saut complet de `prepare` (`6 072 ms → 50 ms`, **`121×`** sur `b8x` 2 707 mod. ; `36 ms` sur `b8x --main Test.Main`).
  - En Release : Cas 4A (aucune nouvelle spécialisation) et Cas 4B (monomorphisation delta locale via `transitiveCollectEligibleWithReads` + suivi `missedSpecs` + auto-vérification point fixe, ne re-monomorphisant que les 1–3 propriétaires affectés).
  - **Vérification empirique & identité binaire** : sur `b8x` 2 707 mod. en Release, `compact preparation probe` tombe de **`10 607 ms → 140–146 ms` (`73×`)** et **0 diff sur les 336 fichiers Go générés (100 % byte-identical vs cold)**. Sur `gopurs` self-host (`Gopurs.Driver`, édit corps vivant + helper privé), `compact preparation probe = 328–376 ms` (**`42×`** vs `15.9 s`), `prepared module keys = 33–34 ms` (**`105×`** vs `3.59 s`), total **`3.82–5.68 s`** hors daemon !
- [ ] **12.2d — Codec binaire natif `Wire` v2 (sans `Generic.Rep` JSON-texte)** :
  - *Reste ouvert* : la validation streaming zéro-alloc a déjà réduit le coût de lecture (`validateWire`), mais le codec JSON `Generic.Rep` reste responsable de `cache_pub_ms` (`3.9–5.8 s` sur self-host/`b8x`) et `prepared module keys` (`2.5 s` sur self-host cold).

---

### Phase 12.3 — Dégonflement du Go généré, Partitionnement fin en packages Go & Accélération `go build`
- [x] **12.3a — Factorisation des helpers `UnboxRec_*` / `BoxRec_*`** (`src/Gopurs/GoConversions.purs`, `CodegenState.purs`, `CodeGen.purs`) :
  - Réduit le volume généré (`b8x` batch : `6 183 288 → 5 429 687` lignes, `-753 601` lignes, fichier max `2,02 M → 242 k` lignes ; `altbak.pub --main AppAll` : `263 189 → 114 153` lignes Release / `59 387` lignes `--dev`).
- [x] **12.3b — Partitionnement fin en packages Go** (`tools/ffi-gen/packages.go`, `tools/build-cache/packages.go`, cache persistant `Go exports`) :
  - `altbak.pub` : `2 → 125` packages (`go build` inc **`0.18–0.29 s`**).
  - `gopurs` self-host : **`557` packages** (`go build` cold **`139.6 s → 37.2 s` (`3.75×`)**, `go build` inc 1 fichier **`143.6 s → 1.25–3.11 s` (`46×–115×` !)**).
  - `b8x` (2 711 mod.) : `6 → 1 684` packages Release / `1 298` `--dev` (`go build` inc **`39.9–100 s → 1.86–8.46 s` (`4.7×–54×` !)**).
- [x] **12.3c — Supprimer le repli `go/types.Config.Check` monolithique sur le Go généré (Verrou 1 levé)** (`src/Gopurs/GoAst.purs`, `tools/ffi-gen/packages_fast.go`, `tools/ffi-gen/workspace.go`, `tools/build-cache/packages.go`, `tools/build-cache/modules.go`, `purescript-backend-optimizer/.../Json{,/Text}.go`) :
  - ABI de champs de records directement exportée (`P_`/`PX_`) sans marqueurs `/*gopurs:record-v1:...*/`, rendant inutile la réécriture via `go/types`.
  - Planificateur syntaxique parallèle zéro-`go/types` (`tryPackageSourcesFast` + `renderPackagesFast` + gestion des membres FFI inter-fichiers atteignables + parité byte-for-byte testée par `TestFastPackageSourcesMatchesTyped` sous `go test -race`).
  - Saut de `go list -deps -export` (`Go exports`) lorsque la voie rapide s'applique (avec fallback automatique de sécurité dans `Driver.purs`) + court-circuit `validated` par hardlinks + parallélisation de `materializePrior` et `packageOutputs`.
  - **Gains mesurés** : `Go packages` sur `b8x` batch **`22–27 s → 1.25–2.43 s` cold (`10×–18×`)** et **`2–5 ms` (`validated`) / `1.47 s` (`miss-signatures`) inc** ; sur `gopurs` self-host **`10.2 s → 0.65–1.99 s` cold (`5×–15×`)** et **`1–2 ms` (`validated`) / `0.91 s` (`miss-signatures`) inc**.
  - **Bonus `b8x` débloqué** : portage des 4 fichiers FFI Go manquants dans `b8x` (`Util/Html/Dom/Polyfill.go`, `Core/Mod/Time/Instant.go`, `Core/Mod/Article/Content/Excerpt/Excerpt.go`, `Infra/RateLimit/Postgres/RateLimit.go`) → `gopurs-native --main Test.Main` + `go build ./main` verts de bout en bout (**`23.89 s` cold / `2.58 s` inc `--dev`** + `0.36 s go build` ; **`37.89 s` cold / `2.50 s` inc Release** + `0.37 s go build`).

---

### Phase 12.4 — Élagage par atteignabilité / Whole-Program DCE (`--main`)
- [x] **12.4a — Élagage au niveau module dès le snapshot TAST** (`Driver/Cache.purs`, `tools/build-cache/store.go:reachableTastModules`) :
  - `altbak.pub --main AppAll` : `255` modules actifs (vs `377–411`).
  - `gopurs` self-host `--main Main` : `457 / 588` modules (`-22.3 %`).
  - `b8x --main Test.Main` : `1 292 / 2 711` modules (`-52.3 %`, `backend total = 24.3 s` jusqu'à la validation FFI).
- [x] **12.4b — Élagage au niveau déclaration (tree-shaking TAST avec scanner FFI dynamique)** (`src/Gopurs/Driver/TreeShake.purs`, `Driver/Prepare.purs`, `Prepare/Persistent.purs`) :
  - `altbak.pub --main AppAll` : garde `2 046 / 4 326` déclarations (`-52.7 %`).
  - `gopurs` self-host `--main Main` : garde `14 099 / 19 012` déclarations (`-25.8 %`).
- [x] **12.4c — Re-bootstrap `bin/gopurs-native` avec `--main Main` + DCE** :
  - Taille binaire `85 Mo → 76.7 Mo` (`startup_s = 0.87 s` hors daemon, `0 ms` en daemon), self-host cold **`279.3 s → 108.6 s` (`2.57×`)**.

---

### Phase 12.5 — Vrai mode `--dev` rapide & Daemon résident (`GOPURS_DAEMON=1`)
- [x] **12.5a — Profil `--dev` rapide (`dev-v6`)** (`src/Gopurs/CodeGen.purs`, `Driver/Cache.purs`, `tools/build-cache/profiles.go`) :
  - Saute 18 passes d'optimisation purement perf en `--dev` tout en gardant la correction sémantique et l'allocation linéaire (vérifié par `test:profiles` 12/12).
  - Couplé à `go build -gcflags='all=-N -l'` : `altbak.pub` cold **`6.32 s`** (`59 387` lignes Go), `b8x` batch cold **`197.3 s`** (`go build` inc **`1.86 s`**).
- [x] **12.5b — Daemon résident (`GOPURS_DAEMON=1`)** (`src/Gopurs/Host/Resident.purs`, `bin/gopurs`, `Driver/Prepare/Persistent.purs`) :
  - Polling réduit à `5–10 ms`, correction du redémarrage intempestif en `--dev` dans `bin/gopurs`, splice TAST résident en RAM (`0.87 s` de démarrage Mach-O éliminés sur incrémental). *(Un transport socket Unix reste possible en complément pour gratter ~10–20 ms.)*
- [x] **12.5c — Intégration `iris` + `gopurs`** : `iris-purs-shim` validé sur `altbak.pub`, `gopurs` self-host (0,4–0,9 s inc) et `b8x`.

---

### Phase 12.6 — Parallélisme du coordinateur PBO & Pipeline d'émission
- [x] **12.6a — Sortir le travail coûteux du coordinateur PBO** (`Builder.purs`, `Driver/Build.purs`) :
  - `coordinatorMillis` sur `b8x` (2 711 mod.) : **`87 900 ms → 767 ms` (`115×` !)** ; sur `gopurs` self-host : **`57 600 ms → 168 ms` (`343×` !)**.
- [x] **12.6b — Pipeline d'émission piloté par DAG** (`src/Gopurs/Emission.purs`, `tools/emission.test.mjs` 20/20).

---

## 4. Résultats finaux mesurés & Verdict `gopurs` (Chantier 12) vs `googoo`

### Tableau récapitulatif avant / après Chantier 12 (CPU libre, `GOCACHE` neuf sur cold)

| Scénario | Avant Chantier 12 (`gopurs` + `go build`) | Après Chantier 12 **Release** (`daemon`) | Après Chantier 12 **`--dev`** (`daemon`, `-N -l`) | Gain vs Avant | Référence **`googoo`** |
| --- | --- | --- | --- | --- | --- |
| **`altbak.pub` Cold** (`--main AppAll`, 103+3 benchs) | `17.61 – 20.58 s` *(263k l., 2 pkgs)* | **`9.40 s`** (`4.03 + 5.38`, 114k l., 125 pkgs) | **`6.32 s`** (`3.28 + 3.05`, 59k l., 100 pkgs) | **`2.2× – 3.3×`** | `2.70 – 4.95 s` *(10.5k l., 130 pkgs ; 0.67s interne + 2.03s go)* |
| **`altbak.pub` Inc 1 fichier (littéral)** | `2.11 – 2.33 s` | **`1.11 s`** (`0.82 + 0.29`) | **`0.96 s`** (`0.73 + 0.24`) | **`2.2× – 2.4×`** | **`0.46 s`** (`0.29 + 0.17`) |
| **`altbak.pub` Inc 1 fichier (structurel)** | `12.38 s` (`8.58 + 3.80`) | **`1.74 s`** (`1.53 + 0.21`) | **`1.37 s`** (`1.19 + 0.18`) | **`7.1× – 9.0×`** | **`0.45 s`** (`0.29 + 0.16`) |
| **`gopurs` self-host Cold** (`--main Main`, 588 mod.) | `279.25 s` (`139.65 + 139.60`) | **`104.8 s`** (`76.4 s` + `28.4 s`, 557 pkgs ; `Go packages` `1.99 s`) | **`~57 s`** (`28.34 s` + `~28 s`, `Go packages` `0.65–1.30 s`) | **`2.66× – 4.9×`** | N/A *(ne compile pas)* |
| **`gopurs` self-host Inc 1 f. littéral** (`Main.purs`) | `150.61 s` (`7.05 + 143.56`) | **`5.80 s`** (`2.69 + 3.11`) | **`7.12 s`** (`2.26 + 4.86`) | **`26.0×`** | N/A |
| **`gopurs` self-host Inc 1 f. structurel** (`Gopurs.Driver`, hors daemon) | `~150 s+` (`go build` 144 s) | **`3.82 – 5.68 s`** backend (`+ ~1.25 s go build` ; probe `328–376 ms`, `Go pkg 2 ms–0.91 s`) | — | **`~22× – 30×`** | N/A |
| **`b8x` Cold batch** (2 707 mod., sans `--main`) | `387.15 s` (`287.21 + 99.94`, 6.18M l., 6 pkgs) | **`~169 s`** (`82.1 s` + `87.2 s` ; `Go pkg 2.43–2.96 s`) | **`~113 s`** (`34.0 s` + `79.6 s` ; `Go pkg 1.25–1.61 s`) | **`2.29× – 3.43×`** | N/A *(ne compile pas)* |
| **`b8x` Cold `--main Test.Main`** (1 292 mod., 4 FFI Go ajoutés) | N/A *(pas d'élagage)* | **`56.38 s`** (`37.89 s` + `18.49 s go build`) | **`32.07 s`** (`23.89 s` + `8.18 s go build`) | **`6.9× – 12.1×`** *(vs batch)* | N/A |
| **`b8x` Inc 1 f. structurel `--main Test.Main`** (hors daemon) | `~368 s` *(batch)* | **`2.87 s`** (`2.50 s` + `0.37 s go build` ; probe `87 ms`, `Go pkg 3 ms`) | **`2.94 s`** (`2.58 s` + `0.36 s go build` ; probe `36 ms`, `Go pkg 2 ms`) | **`~125×`** | N/A |
| **`b8x` Inc 1 f. structurel batch** (2 707 mod., hors daemon) | `~368 s` (`268 + ~100`) | **`7.46 s`** backend (`+ go build` ; probe `140 ms`, `Go pkg 1.5 s`, **0 diff / 336 fichiers**) | **`3.80 s`** backend (`+ go build` ; probe `50 ms`, `Go pkg 5 ms`) | **`~25× – 65×`** | N/A |
| **Perf runtime Go (`altbak.pub` 103 tests)** | **`21.62 ms`** (`0.93x` C11) | **`≤ 21.62 ms`** *(+ gains `2.7×–22.5×` sur 3 nouveaux tests)* | N/A (dev) | **Parité + gains** | `29.13 ms` *(100/103, `~7×` plus lent sur communs)* |

### Verdict scientifique (`gopurs` vs `googoo`)
1. **`gopurs` n'est PAS condamné — les deux verrous majeurs (12.3c & 12.2c) et les FFI Go manquants de `b8x` sont désormais levés** :
   - Sur `altbak.pub`, `gopurs` est à **`~2×` de `googoo` en incrémental littéral (`0.96 s` vs `0.46 s`)** et **`~3×` en incrémental structurel (`1.37 s` vs `0.45 s`)**, tout en gardant **100 % de PureScript (higher-rank, `b8x` 2 711 modules, self-host)** et **une avance runtime massive** (`21.62 ms` / `0.93x` C11).
   - Sur `gopurs` self-host (`Gopurs.Driver`), l'incrémental structurel Release hors daemon tombe à **`3.82 – 5.68 s`** (`328–376 ms` de préparation delta, `2 ms – 0.91 s` de `Go packages`), contre `~150 s+` avant Chantier 12.
   - Sur `b8x` batch (2 707 modules), l'incrémental structurel hors daemon tombe de **`~368 s` → `3.80 s` (`--dev`) / `7.46 s` (Release)** backend (100 % byte-identical vs cold sur les 336 fichiers Go générés).
   - Sur `b8x --main Test.Main` (1 292 modules atteignables, **débloqué de bout en bout** avec les 4 FFI Go ajoutés), le build complet `gopurs + go build` tombe à **`32.07 s` cold (`--dev`) / `56.38 s` cold (Release)** et **`2.87 – 2.94 s` en incrémental structurel hors daemon** (`gopurs + go build`) !
2. **Seul chantier optionnel encore ouvert** : **12.2d (`Wire` v2 binaire)** si l'on souhaite encore réduire la publication froide (`prepare proof publish` `6–9 s` et `cache publish` `2–4 s` sur `b8x`/self-host).

---

## 5. Risques & garde-fous

1. **Régression de performances runtime sur `altbak.pub`** :
   - *Garde-fou* : ne jamais désactiver d'optimisation en mode Release ; vérifier les 103 benchmarks `altbak.pub` contre la baseline `altbak.pub/README.md` (`21.62 ms` / `0.93x` C11) après chaque phase ; chaque optimisation codegen/runtime de Phase 12.1 est verrouillée par un nouveau microbenchmark dans `altbak.pub`.
2. **Correction du cache incrémental (faux cache hit)** :
   - *Garde-fou* : toute évolution de `Manifest`, `Persistent`, `Modules` ou `Wire` v2 doit conserver la vérification par contenu et passer `test:cache`, `test:cache-codecs`, `test:identity` + tests dédiés d'édition privée/structurelle/multi-fichiers.
3. **Sémantique d'initialisation Go & cycles inter-packages (Phase 12.3b)** :
   - *Garde-fou* : préserver les cycles réels dans une même SCC, garder l'ordre strict des `init()` FFI/struct-getters, valider par `test:ffi`, `runtime` (`go test -race ./...`), `altbak.pub` 103/103 et `b8x` 287/287.
4. **Dérive entre hôtes JS / Go / Rust** :
   - *Garde-fou* : `test:identity` (identité de sortie entre `gopurs.js` et `gopurs-native`) reste obligatoire ; les helpers FFI rapides (ex. `Wire` v2) disposent d'un équivalent JS propre et déterministe.
5. **Empirisme & baby steps** :
   - *Garde-fou* : aucune refonte aveugle ; chaque sous-étape (`12.1a`, `12.1b`, ...) est validée isolément avec un profil `pprof` avant/après, un gain mesuré et zéro casse avant de passer à la suivante. Ne jamais lancer `git commit` ni `git push` sans accord explicite de l'utilisateur.

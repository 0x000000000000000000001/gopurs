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
- [x] **12.2d — Codec binaire-ASCII natif `Wire` v2 (`GW2`) & I/O disque parallèle `build-cache`** (`src/Gopurs/Cache/Wire.{purs,go,js}`, `tools/build-cache/{contract,packs,store,session}.go`, `Modules.purs`, `BindingCapsule.purs`, `Build.purs`, `Prepare.purs`, `Proof.purs`, `Persistent.purs`, `Manifest.purs`, `EffectExprs.purs`) :
  - Format compact `GW2\n` (VLQ base-46 ASCII imprimable, chaînes ASCII zéro-copie `'a'`, UTF-16 hex canonique `'h'` uniquement si nécessaire, ZigZag int32, IEEE-754 hex16, table de chaînes/tags internés, DAG strict vérifié sans allocation par `validateWireV2` dans `tools/build-cache/contract.go`).
  - Suppression des 28 instances `Generic.Rep` (`genericEncode`/`genericDecode`) dans `Wire.purs` → codecs directs sur IDs entiers (`Effect Int`), zéro `Argonaut.Json`, zéro `encoding/json/v2`, parité octet-pour-octet JS ↔ Go vérifiée sous `-race` dans `tools/module-codec.test.mjs` (`test:cache-codecs` 16/16), rétrocompatibilité JSON v1 conservée sur `read`/`write`.
  - Parallélisation I/O disque dans `tools/build-cache` : `packWriter.flush()` via `boundedEach` + `atomicReplaceFileFast` + barrière `syncDirectory`, `syncDirectory` bottom-up parallèle par profondeur, `removeAllParallel` pour `abort`/`close`.
  - Correctif codegen latent découvert au self-host (`EffectExprs.purs` : `ordinaryBind` ne propage plus `mbExpectedGoType` sur un appel `Effect` opaque avant `executeIfOpaque`).
  - **Gains mesurés (one-shot disque, sans daemon)** : `cache publish` sur `altbak.pub` **`1 051 ms → 417 ms` (`2.5×`)** Release / **`927 ms → 331 ms` (`2.8×`)** `--dev`, `cache close` inc **`211 ms → 22 ms` (`9.6×`)**, cache `.gopurs-cache` sur disque **`10–14 Mo`** (`altbak.pub`), **`65–119 Mo`** (`b8x --main Test.Main`), **`179 Mo`** (self-host) ; `prepared module keys` sur hôte JS self-host **`17.17 s → 7.44 s` (`2.3×`)**.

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
- [x] **12.3d — Dégonflement du codegen Go, réduction du binaire `gopurs-native` & stabilisation bootstrap** (`runtime/runtime.go`, `GoAst.purs`, `Printer.purs`, `GoImports.purs`, `ModuleDeclarations.purs`, `ModuleWorkers.purs`, `GoConversions.purs`, `NativeAdts.purs`, `Rebox.purs`, `tools/ffi-gen/packages{,_fast}.go`, `tools/build-cache/packages.go`, `bootstrap-sources.json`, `tools/build/build-native.mjs`) :
  - Synchronisation des 29 pins bibliothèques obsolètes dans `bootstrap-sources.json` (`docs:sync` / `docs:check` verts) + amélioration de `build-native.mjs` (`-ldflags=-s -w`, `GOPURS_GO_PACKAGES=1` + overlay, options `--self-host` / `GOPURS_BOOTSTRAP_WORKSPACE`) + fix `skipExports` (`build-cache/packages.go`) sur les companions locaux.
  - Suppression des `sync.Once` + `cache_*` + closures sur les getters `Func..Func10` stateless et les alias `Get_Y()` (**`25 274 → 3 075` `sync.Once`**, `-87.8 %` sur self-host), suppression des closures d'enveloppement `FuncN(Call_X)` quand tous les paramètres/retours sont `Value`, `RegisterValueDict` sans closure pour les dictionnaires all-`Value` (`130 → 10` `StructGetters`), constant-folding du boxing de littéraux `Maybe`/`Tuple`/`Either`, et factorisation des boucles de box/unbox de slices via `BoxStructPtrSlice`/`UnboxStructPtrSlice`/`BoxReboxedStructPtrSlice`/`UnboxReboxedStructPtrSlice`/`MapBoxSlice`.
  - **Gains mesurés sur `gopurs` self-host** : IIFEs `func()` **`56 486 → 23 079` (`-59.1 %`)**, lignes Go générées **`2 429 656 → 2 068 071` (`-14.9 %`, `-361 585` lignes)**, binaire `bin/gopurs-native` **`76.7 Mo (61 Mo non-strippé) → 45 Mo`** (`__gopclntab` `19.7 → 18.0 Mo`), démarrage tiède macOS **`0.87 s → 0.49 s`**, `generate-go` cold self-host **`76.4 s → 45.6–47.6 s`**.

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

> **Note de protocole** : les dernières mesures ci-dessous (après `12.2d` + `12.3d`) sont réalisées en **mode one-shot disque pur (`GOPURS_DAEMON=0`)**, universel (Linux / macOS / Windows, sans aucun processus résident). Sur macOS, chaque invocation one-shot inclut ~`0.49 s` fixes de validation Mach-O/AMFI du binaire `45 Mo` (`user+sys = 0.08 s`) ; sur Linux ou avec `GOPURS_DAEMON=1`, ce coût fixe tombe à `~0.05–0.10 s` / `0 s`.

| Scénario | Avant Chantier 12 (`gopurs` + `go build`) | Après Chantier 12 **Release** *(one-shot disque, sans daemon)* | Après Chantier 12 **`--dev`** *(one-shot disque, sans daemon, `-N -l`)* | Gain vs Avant | Référence **`googoo`** |
| --- | --- | --- | --- | --- | --- |
| **`altbak.pub` Cold** (`--main AppAll`, 103+3 benchs) | `17.61 – 20.58 s` *(263k l., 2 pkgs)* | **`7.39 s`** (`2.96 + 4.43` ; interne `2.18 s`, cache `14 Mo`) | **`4.67 s`** (`2.11 + 2.56` ; interne `1.53 s`, cache `10 Mo`) | **`2.4× – 4.4×`** | `2.70 – 4.95 s` *(10.5k l., 130 pkgs)* |
| **`altbak.pub` Inc 1 fichier (corps/littéral)** | `2.11 – 2.33 s` | **`1.18 s`** (`1.10 + 0.08` ; interne `0.57 s` ; daemon `1.11 s`) | **`1.26 s`** (`1.18 + 0.08` ; interne `0.65 s` ; daemon `0.96 s`) | **`1.9× – 2.4×`** | **`0.46 s`** (`0.29 + 0.17`) |
| **`altbak.pub` Inc 1 fichier (ajout export / structurel)** | `12.38 s` (`8.58 + 3.80`) | **`2.40 s`** (`2.33 + 0.07` ; daemon `1.74 s`) | **`2.05 s`** (`1.98 + 0.06` ; daemon `1.37 s`) | **`5.2× – 9.0×`** | **`0.45 s`** (`0.29 + 0.16`) |
| **`gopurs` self-host Cold** (`--main Main`, 588 mod.) | `279.25 s` (`139.65 + 139.60`) | **`83.9 s`** (`47.6 s` + `36.3 s`, 2.07M l., bin `45 Mo`, cache `179 Mo`) | **`~57 s`** (`28.3 s` + `~28 s`) | **`3.33× – 4.9×`** | N/A *(ne compile pas)* |
| **`gopurs` self-host Inc 1 f.** (`Main.purs`) | `150.61 s` (`7.05 + 143.56`) | **`2.61 s`** (`2.47 + 0.14` ; interne `1.84 s`, `Go pkg 2 ms`) | — | **`57.7×`** | N/A |
| **`gopurs` self-host Inc 1 f. structurel** (`Gopurs.Driver`) | `~150 s+` (`go build` 144 s) | **`3.82 – 5.68 s`** backend (`+ ~1.25 s go build` ; probe `328–376 ms`) | — | **`~22× – 30×`** | N/A |
| **`b8x` Cold batch** (2 707 mod., sans `--main`) | `387.15 s` (`287.21 + 99.94`, 6.18M l., 6 pkgs) | **`~169 s`** (`82.1 s` + `87.2 s` ; `Go pkg 2.43 s`) | **`~113 s`** (`34.0 s` + `79.6 s` ; `Go pkg 1.25 s`) | **`2.29× – 3.43×`** | N/A *(ne compile pas)* |
| **`b8x` Cold `--main Test.Main`** (1 292 mod., 4 FFI Go ajoutés) | N/A *(pas d'élagage)* | **`47.8 – 55.1 s`** (`22.5–29.9 s` + `25.3 s go build`, cache `119 Mo`) | **`22.00 s`** (`13.35 s` + `8.65 s go build`, cache `65 Mo`) | **`7.0× – 17.6×`** *(vs batch)* | N/A |
| **`b8x` Inc 1 f. structurel `--main Test.Main`** | `~368 s` *(batch)* | **`~2.70 s`** (`2.33 s` + `0.37 s go build` ; interne `1.75 s`, `Go pkg 3 ms`) | **`2.81 s`** (`2.44 s` + `0.37 s go build` ; interne `1.92 s`, `Go pkg 3 ms`) | **`~130×`** | N/A |
| **`b8x` Inc 1 f. structurel batch** (2 707 mod.) | `~368 s` (`268 + ~100`) | **`7.46 s`** backend (`+ go build` ; probe `140 ms`, **0 diff / 336 fichiers**) | **`3.80 s`** backend (`+ go build` ; probe `50 ms`, `Go pkg 5 ms`) | **`~25× – 65×`** | N/A |
| **Perf runtime Go (`altbak.pub` 103+3 tests)** | **`21.62 ms`** (`0.93x` C11) | **103/103 verts, parité préservée** *(+ gains `2.7×–22.5×` sur 3 nouveaux tests)* | N/A (dev) | **Parité + gains** | `29.13 ms` *(100/103, `~7×` plus lent sur communs)* |

### Verdict scientifique (`gopurs` vs `googoo`)
1. **Toutes les phases du Chantier 12 (`12.0` → `12.6`, incluant Verrou 1 `12.3c`, Verrou 2 `12.2c`, `Wire` v2 binaire `12.2d` et dégonflement codegen/binaire `12.3d`) sont terminées et validées** :
   - Sur **`altbak.pub`**, en **one-shot disque sans daemon**, `gopurs --dev` cold tombe à **`4.67 s`** (déjà au niveau du haut de fourchette `googoo` `2.70–4.95 s`), l'incrémental 1 fichier à **`1.18–1.26 s`** (dont `0.57–0.65 s` de travail interne + `0.08 s` `go build` + `0.49 s` d'AMFI macOS ; **`0.96 s`** avec daemon), tout en gardant **100 % de PureScript (higher-rank, `b8x` 2 711 modules, self-host)** et **l'avance runtime massive** (`21.62 ms` / `0.93x` C11).
   - Sur **`gopurs` self-host** (588 mod., 2,07 M lignes Go), le cold passe de **`279.3 s` → `83.9 s`** (`3.33×`), le binaire `bin/gopurs-native` de **`85 Mo` → `45 Mo`**, et l'incrémental one-shot disque sur `Main.purs` de **`150.6 s` → `2.61 s`** (`57.7×`).
   - Sur **`b8x --main Test.Main`** (1 292 modules atteignables), le cold `--dev` one-shot disque tombe à **`22.00 s`** (`13.35 s` `gopurs` + `8.65 s` `go build`, cache `65 Mo`) et l'incrémental structurel 1 fichier one-shot disque à **`~2.70–2.81 s`** (`gopurs` + `go build`).
2. **Prochaines pistes éventuelles (hors Chantier 12)** :
   - Synchroniser `src/Gopurs/Cache/Wire.rs` avec l'ABI `GW2` de `Wire.purs` lorsque l'hôte expérimental Rust (`build:rust` / `test:rust`) sera remis à niveau.
   - Si l'on souhaite gratter encore sur le cold `prepare + monomorphize` (`10–12 s` sur self-host/`b8x`), profiler la phase de monomorphisation/résolution TAST en Go.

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

---

# Chantier 13 — Saut end-to-end face à `googoo` (one-shot disque sans daemon)

> **Objectif** : réduire drastiquement l'écart de compilation end-to-end sur la table `altbak.pub#compared-to-googoo-where-its-compilation-works` (`App` et `AppAll`, mode one-shot disque `GOPURS_DAEMON=0`, universel Linux/macOS/Windows) **sans rien sacrifier** à la compatibilité 100 % PureScript (higher-rank, `b8x`, self-host) ni aux performances runtime (`22.34 ms` / `0.96x` C11 sur 106 cas).

### Baseline Chantier 13 (`altbak.pub/README.md`, 2 déc. 2026)

| Scénario (`fe + be + go build`) | `gopurs` Release | `gopurs --dev` (`-N -l`) | `googoo` | Ratio Rel / `--dev` |
| --- | ---: | ---: | ---: | ---: |
| `App` (14 core) — Cold | `4.19 s` (`0.18+1.49+2.51`) | `3.51 s` (`0.18+1.39+1.96`) | `1.82 s` | `2.30x` / `1.92x` |
| `App` — Inc 1 f. (littéral) | `1.39 s` (`0.06+1.12+0.20`) | `1.35 s` (`0.06+1.14+0.16`) | `0.24 s` | `5.79x` / `5.63x` |
| `App` — Inc 1 f. (export structurel) | `1.53 s` (`0.07+1.42+0.05`) | `1.40 s` (`0.07+1.28+0.05`) | `0.17 s` | `9.12x` / `8.33x` |
| `AppAll` (106 total) — Cold | `7.23 s` (`0.20+2.85+4.19`) | `5.07 s` (`0.20+2.20+2.64`) | `2.28 s` | `3.17x` / `2.22x` |
| `AppAll` — Inc 1 f. (littéral) | `1.88 s` (`0.10+1.35+0.43`) | `1.68 s` (`0.10+1.35+0.23`) | `0.47 s` | `3.99x` / `3.57x` |
| `AppAll` — Inc 1 f. (export structurel) | `2.70 s` (`0.11+2.49+0.08`) | `2.14 s` (`0.11+1.95+0.08`) | `0.36 s` | `7.44x` / `5.88x` |
| **Total (6 scénarios)** | **`18.92 s`** (`3.54x`, `μ=5.30x`, `Q₂=4.89x`, `Q₄=9.12x`, `G=4.75x`) | **`15.15 s`** (`2.83x`, `μ=4.59x`, `Q₂=4.60x`, `Q₄=8.33x`, `G=4.02x`) | **`5.34 s`** | — |

### Plan d'exécution par phases (exécuté en intégralité)

- [x] **Phase 13.1 — Supprimer le re-copy 45 Mo + `syscall.Exec` sur inode froid de `FreezeCompiler()`** (`tools/build-cache/compiler.go`) :
  - Détection pure-Go de l'inode exécuté (`SYS_PROC_INFO` `PROC_PIDREGIONPATHINFO` sur macOS, `/proc/self/exe` sur Linux) : quand le binaire installé correspond déjà à l'exécutable en cours, clone APFS `SYS_CLONEFILEAT` sans muter `st_ctime` (zéro invalidation AMFI), skip `syscall.Exec` et pré-hachage SHA-256 en arrière-plan.
  - *Résultat mesuré* : démarrage one-shot **`550–750 ms → ~6 ms`**, `compiler-snapshot.test.mjs` 3/3 verts.
- [x] **Phase 13.2 — Réduire le coût fixe disque de `build-cache` (`lookup + freeze + proof + publish + close`)** (`tools/build-cache/{store,session,inputpack,modules,packages,overlay,overlay_sections,packs}.go`) :
  - Cache de headers TAST indexé par SHA-256 (`tast-headers-v1.json`) + parcours `reachableTastModulesObserved` en une passe ; cache `go-env-v1.json` sûr pour `packageToolchain` (`19 ms → 0.14 ms`) ; digest en mémoire des gros binaires (`19 ms → 0.05 ms`) ; clonage APFS d'arborescence `clonePublishedPackagesTree` (`38–104 ms → 2.1 ms`) ; `writeOutputsSynced` saute les `fsync` sur les sorties inchangées déjà commitées ; `retirePackObjects` compacte au seuil `(4, 64 KiB)` ; `removeAllParallel` étendu à `packages/`, `output/purescript/`, `input/` et `prior/objects-cache/`.
  - *Résultat mesuré* : `AppAll` inc interne `~684 ms → ~258–330 ms`, `cache publish` self-host `3 958 ms → 743 ms` (`5.3×`), `cache close` self-host `1 511 ms → 279 ms` (`5.4×`), `go test -race` + `test:cache` 6/6 verts.
- [x] **Phase 13.3 — Voie rapide `compact preparation` pour les ajouts d'exports non consommés / élagués** (`src/Gopurs/Driver/Prepare/{Proof,Persistent}.purs`, `tools/preparation-persistent.test.mjs`) :
  - Ajout de `localMetaHash` dans `ModuleProof` (`proofSchema = 7`) et `Proof.permitsUnimportedStructuralEdit` + vérification d'invariance d'ordre `sortModules` dans `Persistent.purs` pour les feuilles non importées.
  - *Résultat mesuré* : `AppAll` Release & Dev `inc_structural` passent en `compact preparation: 254 modules proven reusable; emitted=0, restored=255` (**`2.70 s → 0.44 s`**, **`6.1×` plus rapide** ; **`1.28×`** `googoo` !), `preparation-persistent.test.mjs` 32/32 verts.
- [x] **Phase 13.4 — Élagage Go-level exact des `Get_*` / symboles morts sous `--main`** (`tools/ffi-gen/{packages,packages_fast,workspace,packages_test}.go`, `tools/build-cache/{packages,overlay,overlay_sections,overlay_test}.go`) :
  - Ajout de `PruneDead: true` sous `--main` partagé par `tryPackageSourcesFast` et `packageSourcesTyped` (reachability exacte depuis `Entries`, `initializers`, `blank/*`, arêtes + méthodes + `register/*` `init()`, filtrage `init_external`), plus `pruneOverlaySourceToPublished` dans `overlay.go` pour préserver le hit Go overlay.
  - *Résultat mesuré* : `App` Release `19.5k → 6 846 lignes` (`-65 %`, `regexp2` retiré, `go build` `2.51 s → 1.97 s`) ; `AppAll` Release `92k → 42 802 lignes` (`-53.5 %`, `go build` `4.19 s → 2.69 s`) ; `AppAll --dev` `51k → 38 901 lignes` (`go build` `2.64 s → 2.04 s`) ; `bin/gopurs-native` `45.7 Mo → 43 Mo`.
- [x] **Phase 13.5 — Dogfooding `pprof` sur les hotspots restants (`AppAll` cold & self-host)** (`purescript-backend-optimizer/src/PureScript/Backend/Optimizer/Semantics.purs`, `src/Gopurs/Driver/TreeShake.purs`, `src/Gopurs/Cache/Wire.{purs,go,js}`) :
  - `PPROF=1` + `GOPURS_ALLOC_PROFILE=1` a révélé **10.71 Go** d'allocations sur `AppAll` cold (`61 %` CPU dans `runtime.madvise`) et **3 goulots majeurs** :
    1. **Fix PBO générique (`Semantics.purs` `makeLet`)** : `NeutLit` (`LitRecord`/`LitArray`) et `NeutData` avec champs non triviaux ne perdent plus leur `SemLet` — élimine la duplication quadratique de `barriers` (`collectForeignForwarders` / `collectForeignGlobals` / `candidateToShare`) dans la boucle par module de `Monomorphization` (**`-540 Mo`**, `prepare + monomorphize` **`417 ms → 245 ms`**, `let-float-typed.mjs` 4/4 verts).
    2. **`Gopurs.Cache.Wire` (`2.42 Go` / 22.4 % des allocs)** : ajout d'`EncRecord2/3/4` (Go/JS), encodeurs directs sans `RowToList`/`List`/`Tuple` pour `C.Ann`, `SourceSpan`, `SourcePos`, `SourceUsage`, `C.Module`, `DataDecl`, `ClassDecl`, `A.Usage`, `A.BackendAnalysis`, et boucles `STArray` pour `Array` et `EncodeFields` (`prepared module keys` `87 ms → 25–36 ms`, `prepare source proofs` `267 ms → 90–115 ms`, bit-à-bit identique `test:cache-codecs` vert).
    3. **`TreeShake.purs` (`scanFfiGoRoots` $O(N^2) \to O(N)$ + clés `String`)** : remplace `SCU.charAt` en $O(N^2)$ par un scan linéaire `SCU.toCharArray` + maps `OrdMapLookupStr`.
  - *Résultat global profilé Stage 2* : allocations `AppAll` Release cold **`10.71 Go → 5.97 Go` (`-44.3 %`)**, profil plat sans hotspot > 8.2 % (`ordValNode.writable`).
- [x] **Phase 13.6 — Re-bootstrap complet (Stage 1 + Stage 2), validation de toutes les suites et rafraîchissement `altbak.pub/README.md`** :
  - Suites 100 % vertes : Go `-race` (`build-cache`, `ffi-gen`, `c1c`), PBO (`45/45`), `docs:check`, `test:package`, `test:launcher` (`9/9`), `test:ffi` (`39/39`), `test:cache-codecs`, `preparation-persistent` (`32/32`), `test:cache` (`6/6`), `test:cache-driver` (`4/4`), `test:cache-sources` (`4/4`), `test:cache-context` (`1/1`), `test:cli` (`33/33`), `test:profiles` (`12/12`), `test:identity` (`8/8`), `compiler-ffi-bridge` (`1/1`), `test:runner` (`97/97`), `emission` (`20/20`).
  - Parité runtime `altbak.pub` Release : **106/106 valides** (`core+wip = 7.04 ms`, zéro régression vs baseline `22.34 ms` / `0.96x` C11).

### Résultats finaux Chantier 13 (`altbak.pub/README.md`, 4 tours entrelacés, one-shot disque `GOPURS_DAEMON=0`)

| Scénario (`fe + be + go build`) | Avant C13 (Rel / `--dev`) | Après C13 **`gopurs` Release** | Après C13 **`gopurs --dev`** | `googoo` | Ratio Rel / `--dev` vs `googoo` (avant → après) |
| --- | --- | --- | --- | --- | --- |
| `App` (14 core) — Cold | `4.19 s` / `3.51 s` | **`2.84 s`** (`0.17+0.73+1.97`) | **`2.36 s`** (`0.15+0.62+1.58`) | `1.55 s` | `2.30x → 1.83x` / `1.92x → 1.52x` |
| `App` — Inc 1 f. (littéral) | `1.39 s` / `1.35 s` | **`0.49 s`** (`0.06+0.28+0.15`) | **`0.46 s`** (`0.06+0.26+0.14`) | `0.22 s` | `5.79x → 2.25x` / `5.63x → 2.12x` |
| `App` — Inc 1 f. (export struct.) | `1.53 s` / `1.40 s` | **`0.33 s`** (`0.06+0.21+0.05`) | **`0.30 s`** (`0.06+0.19+0.05`) | `0.16 s` | `9.12x → 2.08x` / `8.33x → 1.91x` |
| `AppAll` (106 total) — Cold | `7.23 s` / `5.07 s` | **`4.61 s`** (`0.18+1.76+2.69`) | **`3.51 s`** (`0.17+1.29+2.04`) | `1.94 s` | `3.17x → 2.37x` / `2.22x → 1.81x` |
| `AppAll` — Inc 1 f. (littéral) | `1.88 s` / `1.68 s` | **`0.64 s`** (`0.10+0.35+0.19`) | **`0.63 s`** (`0.10+0.35+0.19`) | `0.42 s` | `3.99x → 1.53x` / `3.57x → 1.50x` |
| `AppAll` — Inc 1 f. (export struct.) | `2.70 s` / `2.14 s` | **`0.44 s`** (`0.10+0.28+0.06`) | **`0.45 s`** (`0.10+0.28+0.06`) | `0.34 s` | `7.44x → 1.28x` / `5.88x → 1.31x` |
| **Total (6 scénarios)** | **`18.92 s`** / **`15.15 s`** | **`9.35 s`** (`-50.6 %`) | **`7.70 s`** (`-49.2 %`) | **`4.63 s`** | **`3.54x → 2.02x`** / **`2.83x → 1.67x`** |
| **Stats `/googoo` (`μ` / `Q₂` / `Q₄` / `G`)** | Rel `5.30 / 4.89 / 9.12 / 4.75x`<br>Dev `4.59 / 4.60 / 8.33 / 4.02x` | **`1.89 / 1.96 / 2.37 / 1.85x`** | **`1.70 / 1.66 / 2.12 / 1.67x`** | — | **Pire cas `Q₄` divisé par `3.9×` !** |

**Table cold 51 projets (`b8x` + 50 `gopurs-*`, `backend total`, identité binaire JS/Go 51/51)** :
- `Total gopurs-*` (50 libs) : JS `181.84 s → 164.72 s`, Go Release **`60.11 s → 46.25 s`** (`-23.1 %`, `G=0.26x` JS), Go `--dev` **`43.97 s → 30.57 s`** (`-30.5 %`, `G=0.20x` JS).
- `Total` (51 projets dont `b8x`) : JS `391.20 s → 364.14 s`, Go Release **`119.21 s → 103.11 s`** (`-13.5 %`, `b8x` `59.10 s → 56.86 s`), Go `--dev` **`67.61 s → 51.99 s`** (`-23.1 %`, `b8x` `23.64 s → 21.42 s`, `0.11x` JS).

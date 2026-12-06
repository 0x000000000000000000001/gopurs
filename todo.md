# Plan : Performance de compilation `gopurs` sur `b8x` (batch complet & `--main`)

## Contexte et baselines officielles (`altbak.pub/README.md`)

Baselines documentées dans `altbak.pub/README.md` (Apple M4 Pro, 14 cœurs, 48 GiB RAM) :

| Scénario | Scope | Frontend | Backend | `go build` | Total |
|---|---|---:|---:|---:|---:|
| **Focus on `b8x` — Release Cold** (4 déc, `p3b`) | `--spago-test --main Test.Main --build` (1 292 mods + DCE) | 2,17 s | 13,77 s | 7,63 s | **23,56 s** |
| **Focus on `b8x` — `--dev` Cold** (4 déc, `p3b`) | `--dev --spago-test --main Test.Main --build` | 2,18 s | 2,40 s | 2,64 s | **7,22 s** |
| **`... to Go` — `b8x` Go Release** (3 déc, `c16`) | Batch complet sans `--main` (2 707 mods, TAST `purs` figé) | *(hors mesure)* | **42,67 s** | *(hors mesure)* | **42,67 s** |
| **`... to Go` — `b8x` Go `--dev`** (3 déc, `c16`) | Batch complet sans `--main` (2 707 mods, TAST `purs` figé) | *(hors mesure)* | **10,91 s** | *(hors mesure)* | **10,91 s** |
| **Baseline actuelle (5 déc, `b8x/bin/build`)** | Batch complet sans `--main` (2 710 mods, `mu` in-memory) | 3,03 s *(inclus)* | **80,15 s** | *(+ `go mod tidy`)* | **> 80,15 s** |

### Diagnostic empirique de l'écart `42,67 s → 80,15 s` (batch complet)

Mesuré directement dans `b8x/run/bak/go/output` :
- **Explosion `$cse_*` dans `mu`** : `5 986 / 12 055` déclarations spécialisées (49,7 %), `7 289 / 30 470` clés (23,9 %), **`17 461 / 68 768` fonctions `Get_*`** (25,4 %) et **`111 MB`** de payloads. Exemple : `Inter.Api.ApiM` passe de 3 déclarations (`purs`) à 371 `Get_*` (`mu`), dont 345 spécialisations de `$cse_*` (`33,97 MB`).
- **Clés de spécialisation géantes & sur-spécialisation `Row`/`Variant` dans `PBO`** : `preparation-literals-v1/` pèse **`332,5 MB`** (dont **`83,04 MB`** pour `Control.Semigroupoid` seul, avec des clés `mangleTypeDefault` jusqu'à **`338 627` octets** répétant `Row_` 1 736 fois). `transitive specializations` passe de `3,13 s` → `13,57 s` (×4,3) et `prepare specialization payloads` de `242 ms` → `2,76 s` (×11,4).
- **Sur-fragmentation Go dans `packages.go`** : **`3 279` packages** (`6 560` fichiers `.go`, 145 MB, médiane 20 décl./pkg, `1 164` packages de `< 10` décl.) vs `1 959` fichiers dans `c16` (×3,3), faisant passer `cache publish` + `cache close` de `1,05 s` → `2,83 s`.
- **`b8x/bin/build`** : relance `go mod tidy` systématiquement (avec accès réseau éventuel) même lorsque `go.mod`/`go.sum` sont inchangés, et n'offre pas d'option `--main` pour compiler un point d'entrée ciblé.

---

## Plan d'action (baby steps mesurés)

### Étape 1 — Corriger l'explosion `$cse_*` dans `mu` (`Mu.Check` / `Mu.CoreFn.Optimize`)
- [x] Auditer l'écart exact `mu` vs `purs` sur `IsSyntheticApp` (`Mu/Check.purs`) et le floating/déduplication CSE (`Mu/CoreFn/Optimize.purs` : `shouldFloatExpr`, `exprCseKey`, `Abs` plurality).
- [x] Corriger `mu` pour ne plus flotter au top-level des applications partielles de type fonctionnel (`CFFunc`/`CFConstrainedType`/`CFForAll` fonctionnel), tout en conservant le floating des dictionnaires paramétrés (`eqArray eqInt`, `eqEither eqInt eqString`).
- [x] Reconstruire `mu` et `gopurs-native` (bootstrap self-hosted) et valider `mu/scripts/test.sh` (35/35 PASS).
- [x] Mesurer l'impact sur `b8x` batch (2 710 mods) et `b8x --main Test.Main` (287/287 tests PASS).
  - *Constat empirique clé* : sur `Test.Main`, `-1,50 s` (`18,01 s → 16,52 s`), `mu` `-28 %`, live decls `-30 %`, payloads `-97,5 MB` sur batch et `$cse_*` `-74 %` (`17 461 → 4 600`), mais la disparition des `$cse_*` démasque +481 appels directs à `Control.Semigroupoid.compose` (`1 319 → 1 800` clones, `91,3 MB`, `attemptMaxMillis = 11,0 s`), faisant monter `PBO producer` (`43,81 s → 52,61 s`). À résoudre directement à l'Étape 2.

### Étape 2 — Éliminer les clés 338 KB et la sur-spécialisation de `Row` fantômes dans `PBO` (`Monomorphize`)
- [x] Auditer `Monomorphize.purs`, `Convert.purs` et ses consommateurs dans `gopurs` pour garantir 0 perte d'unboxing sur les `Record`, primitives, `Array` et dictionnaires.
- [x] Corriger `Convert.purs` (`unwrapNonCallbackExternSpine`) pour préserver `SemTyped` uniquement sur les callbacks (`test:callback-types` 4/4 PASS) sans casser l'unboxing des valeurs (`load TAST + sort` revenu de `8,8 s` → `18–52 ms`).
- [x] Effacer/canoniser les `Row` hors `Record` dans `Monomorphize.purs` (`erasePhantomRows` avec préservation de `Row [] (Just Any)`, `erasePhantomRowsInSubst`, `mangleTypeDefault`) et compacter les `specializationKey` > 192 octets (`compactSpecKey` 96-bit).
- [x] Ajouter 3 barrières chirurgicales dans `Gopurs/Monomorphization.purs` (`Control.Semigroupoid.compose`, `composeFlipped`, `Data.Symbol.IsSymbol$Dict`) — 0 diff `passing-snapshots`, 0 régression `Wire`/`PBO`.
- [x] Reconstruire `gopurs-native` (2 passes), valider `pbo` tests + `gopurs` Go tests + `b8x` 287/287 (Release & `--dev`).
  - *Résultats déterministes* : `prep-lits` **`332,5 MB → 20,70 MB`** (-93,8 %, ×16), `Get_*` **`68 768 → 53 198`** (-22,6 %), `$cse_*` **`17 461 → 4 600`** (-73,7 %), `Test.Main` live decls **`9 402 → 6 550`** (-30,3 %), `pkgs/files` **`3 279/6 560 → 2 717/5 419`** (-17,4 %). *(Mesures temps exacts à re-confirmer à froid sans contention machine à l'étape 4.)*

### Étape 3 — Corriger la sur-fragmentation des packages Go dans `gopurs` (`tools/ffi-gen/packages.go`)
- [x] Analyser pourquoi `planPackagesWithLive` produit 3 279 packages (médiane 20 décl.) sur `b8x` batch : le min-heap alphabétique `ready` faisait alterner en continu `highFanout` (>12), `midShared` (4–12) et `leaf` (0–3), déclenchant `isMidShared || curHasMidShared` à chaque transition.
- [x] Ajuster `anchorQueue` pour grouper les composants prêts par bucket de fanout déterministe (`0 = >12`, `1 = 4..12`, `2 = 0..3`) sur les grands projets (`>320` modules) et ne couper `curHasMidShared` sur un module non-`midShared` que s'il ajoute réellement des appelants (`combined > len(currentPkgCallers)`).
- [x] Ajouter `TestLargeProjectFanoutBucketsPreventFragmentation` dans `tools/ffi-gen/packages_test.go`, valider `go test ./...`, rebuild `tools/ffi_gen.wasm` et `gopurs-native`.
- [x] Mesurer `b8x` batch (`3 279 → 1 425` packages, `6 560 → 2 865` fichiers `-56,3 %`, `<10` décl. `1 164 → 396` `-66 %`, `cache publish` `2,08 s → 1,12 s`, `Go packages` `2,35 s → 1,89 s`) et `Test.Main` (`366 → 281` packages, incrémental 1-fichier `564 ms`).

### Étape 4 — Optimiser le workflow `b8x/bin/build` & validation complète
- [x] Ajouter le support optionnel `-m | --main <Module>` (`--main=<Module>`) dans `b8x/bin/build` (réservé à Go, scopant `-b` au `main.go` ciblé) et éviter le `go mod tidy` inutile via `.gopurs-tidy-stamp` (hash SHA-256 de `go.mod`, `go.sum` et `purescript/init_external/init.go`, avec gestion sûre du sous-ensemble en mode `--main` et override `GOPURS_FORCE_TIDY=1`), + tests unitaires dans `b8x/bin/tests/build.test.mjs` (11/11 PASS ; 35/35 sur `b8x/bin/tests/`).
- [x] Bootstrap self-hosted 2 stages complet de `gopurs-native` (`Stage 1 == Stage 2`, **0 octet de différence**, `56,74 s` Stage 2) + alignement du pin `backend-optimizer` (`bc0038d`) dans `spago.yaml`/`bootstrap-sources.json` et rebuild de `bin/gopurs.js` et `mu/bin/mu`.
- [x] Validation finale complète :
  - `mu/scripts/test.sh` : **35/35 PASS**
  - Suites `gopurs` : `go test -count=1` (`tools/ffi-gen`, `tools/build-cache`, `tools/c1c`) **PASS**, `test:cli` **33/33 PASS** (parité octet-à-octet JS / native séquentiel / native parallèle), `test:profiles` **12/12 PASS**, `test:cache` **6/6 PASS** (`-race`), `test:ffi` **39/39 PASS**
  - `b8x` batch complet (2 710 mods) : Cold Release **`70,18 s`** (`-10,0 s` / `-12,4 %` vs `80,15 s`), Cold `--dev` **`14,66 s`** frontend inclus (**`10,58 s`** pur backend vs baseline `c16` `10,91 s`), `prep-lits` **`19,74 MB`** (`-94,1 %`), packages/fichiers **`1 425 / 2 852`** (`-56,5 %`)
  - `b8x --main Test.Main --build` (1 288 mods) : Release Cold **`22,78 s`** (bat la baseline `altbak.pub/README.md` de `23,56 s`), `--dev` Cold **`6,90 s`** (bat `7,22 s`), incrémental 1-fichier **`0,64 s`** (bat `1,36 s`), incrémental partagé `Util.Json.String` **`2,65 s`** (bat `2,72 s`), **287/287 tests PASS** (Release & `--dev`), `b8x/bin/build --main Test.Main` 2e run **`0,29 s`** (`go mod tidy` sauté)
  - Validation runtime `altbak.pub` Go vs `gopurs HEAD` (`2528f902`) et baselines `altbak.pub/README.md` : **0 régression introduite**, et gain **×7,6** sur `closures/compose-chain-5000` (`137,14 μs → 18,00 μs`, revenu à parité avec `16,82 μs`)
- [x] Mettre à jour ce `todo.md` avec le tableau avant/après mesuré à chaque étape.

---

## Journal des mesures empiriques

| Étape | `b8x` batch Cold Rel (`backend total`) | `prepare + mono` | `optimize + emit` | `prep-lits` MB / `$cse_` `Get_*` | Packages / fichiers Go | `b8x --main Test.Main` Rel Cold (`fe + be + go`) | `b8x --main Test.Main` `--dev` Cold |
|---|---:|---:|---:|---:|---:|---:|---:|
| Baseline (avant) | 80,15 s | 20,74 s | 50,87 s | 332,5 MB / 17 461 | 3 279 / 6 560 | 18,01 s sans `-o` (`2,43 s` fe + `15,58 s` be; 38,03 s avec `-o` GOCACHE froid) | 7,98 s (`2,34 s` fe + `2,75 s` be + `2,88 s` go) |
| Après Étape 1 (`mu` CSE) | 86,39 s *(démasque `compose` ×1 800)* | 18,11 s | 59,66 s | 219,9 MB / 4 600 | 2 798 / 5 598 | 16,52 s sans `-o` (`1,75 s` fe + `14,77 s` be) | 7,59 s (`1,71 s` fe + `2,89 s` be + `2,99 s` go, 287/287 PASS) |
| Après Étape 2 (`PBO` Mono + CSE + 3 barrières) | 69,93 s *(à vide, sans CSE)* / 84,52 s *(load machine 20)* | 15,61 s *(load 20)* | 59,48 s *(load 20)* | **20,70 MB / 4 600** | **2 717 / 5 419** | **22,67 s** *(à vide, 287/287 PASS)* | **7,59–9,05 s** *(287/287 PASS)* |
| Après Étape 3 (`packages.go`) | **72,66 s** *(load machine 15)* | 14,84 s | 50,53 s | **20,70 MB / 4 600** | **1 425 / 2 865** (`-56,3 %`) | **23,82 s** *(load 15, `281` pkgs, inc 1-file `564 ms`)* | — |
| **Après Étape 4 (final, 2 stages)** | **70,18 s** *(batch `--dev`: **14,66 s**, `10,58 s` pur be vs `10,91 s`)* | **13,57 s** (`-34,8 %`) | **49,12 s** | **19,74 MB / 4 600** (`-94,1 %` / `-73,7 %`) | **1 425 / 2 852** (`-56,5 %`, `cache publish` `1,14 s`) | **22,78 s** (`2,08 s` fe + `12,33 s` be + `8,37 s` go; bat `23,56 s`; inc 1-file `0,64 s`, `Util.Json.String` `2,65 s`; 287/287 PASS) | **6,90 s** (`1,98 s` fe + `2,29 s` be + `2,63 s` go; bat `7,22 s`; 287/287 PASS) |

### Validation runtime `altbak.pub` (Go Release, A/B empirique vs `gopurs HEAD` `2528f902` & `altbak.pub/README.md`)

- **0 régression introduite par les Étapes 1–4** (testé sur les 100 benchmarks `pure + library` avec TAST `purs` et `mu`) :
  - `closures/compose-chain-5000` : `137,14 μs` (`HEAD`) → **`18,00 μs`** (**×7,6 plus rapide**, revenu à parité avec la baseline `16,82 μs`)
  - `record/builder-rowops-1000` : `6,17 μs` (`HEAD`) → **`6,01 μs`** (baseline `5,84 μs`)
  - `List Processing` : `0,00205 μs` (`HEAD`) → **`0,00203 μs`** (baseline `0,0020 μs`)
  - `RowToList` : `0,00126 μs` (`HEAD`) → **`0,00126 μs`** (baseline `0,0012 μs`)
  - `Red-Black Tree` : `1 744,20 μs` (`HEAD`) → **`1 672,60 μs`** (baseline `1 636,51 μs`)
  - `map/composite-key-1000` : `41,85 μs` (`HEAD`) → **`41,83 μs`** (baseline `39,10 μs`)
- *Observations préexistantes (hors périmètre de ce plan, pour pistes futures)* :
  - Sous `purs` comme sous `gopurs HEAD` (`2528f902`), `array/sort-descending-10000` (`862 μs` vs `874 μs` HEAD), `array/sortWith-records-2000`, `set/ops-1000`, `graph/bfs-topo-500` et `list/sort-groupby-2000` présentaient déjà un écart face aux anciens chiffres `README.md` (notamment `ArraySort.intComparator` / `ModuleWorkers.comparingOrdTag` ne reconnaissant pas encore `ordIntImpl LT EQ GT` lorsque `Data.Ord.ordInt` est inliné).
  - Sous `mu` (vs `purs`), le hoisting `$dict_*` et la forme `$clause*` de `mu` masquent encore certains intrinsics (`ListOps`, `RecordBuilderRowOps`, `Map*`) — indépendant de la correction CSE Étape 1.

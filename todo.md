# Chantier 16 — Passer `gopurs --dev` devant `googoo` (`< 1.00x`) et `iris + gopurs` Release sous `purs → JS` sur `b8x` (`< 0.80x`)

> **Objectif** : en mode one-shot disque (`GOPURS_DAEMON=0`, universel macOS/Linux/Windows, 100 % dans `gopurs` / `purescript-backend-optimizer` sans toucher à `iris`) :
> - sur `Focus on gopurs & googoo` (6 scénarios `altbak.pub`) : amener **`gopurs --dev`** de **`4.85 s` (`1.06x`)** à **`< 4.50 s` (`< 0.98x`, devant `googoo`)**, et **`gopurs` Release** de **`6.19 s` (`1.35x`)** à **`≤ 5.50 s` (`~1.15–1.20x`)** ;
> - sur `Focus on b8x` (2 711 modules, `Test.Main`, 4 scénarios, vs `purs → JS` `45.91 s`) : amener **`iris + gopurs` Release** de **`53.75 s` (`1.17x`)** à **`~32–36 s` (`~0.70–0.78x`, plus rapide que `purs → JS` même en Release)** et **`iris + gopurs --dev`** de **`26.14 s` (`0.57x`)** à **`~20–22 s` (`~0.45–0.48x`)** ;
> - accélérer la table cold 51 projets (`b8x` `42.95 s` Rel / `11.29 s` Dev ; Total `67.63 s` Rel / `23.61 s` Dev) ;
> - **zéro régression** sur la compatibilité 100 % PureScript, l'identité binaire JS/Go 51/51, les tests `b8x` (`287/287`) et les performances runtime (`altbak.pub` `106/106`).

---

## Enseignements de l'étude de `googoo` (`iris-go-backend @ 0917c43`) & profilage empirique post-Chantier 15

### Baselines mesurées (3 déc. 2026, post-Chantier 15)
- **`Focus on gopurs & googoo`** (`altbak.pub`, 6 scénarios) : `googoo` **`4.59 s`** vs `gopurs --dev` **`4.85 s`** (`1.06x`, écart `+260 ms`) vs `gopurs` Release **`6.19 s`** (`1.35x`, écart `+1.60 s` dont `+1.20 s` sur `AppAll` Cold).
- **`Focus on b8x`** (`Test.Main`, 2 711 modules, 4 scénarios) : `purs → JS` **`45.91 s`** vs `iris + gopurs --dev` **`26.14 s`** (`0.57x`, `G=0.94x`) vs `iris + gopurs` Release **`53.75 s`** (`1.17x`).

### Contrastes clés observés dans `iris-go-backend` (`googoo`)
1. **Packages Go fins par module (`compiler-backend/go/src/emit/packages.rs`)** : sur `AppAll`, `googoo` génère 127 packages (max `1 186` lignes, total `9 676` lignes). Sur `b8x` Release, `gopurs` génère 3 méga-packages de **`125 401`**, **`94 755`** et **`75 749` lignes** (53 % du code total dans 3 packages sérialisés !).
2. **Types nommés pour les records + déduplication (`emit/types.rs`, `merge.rs`, `emit/unreferenced.rs`)** : `googoo` émet chaque record une fois et n'émet aucun `_ = x`. Sur `b8x`, `gopurs` répète les `struct{...}` anonymes inline (**`198 356` lignes = `36.1 %`** en Release, **`118 219` = `36.3 %`** en `--dev`) et émet **`4 784` lignes `_ =`** sur `AppAll` Release (`12.9 %`) et **`28 369`** sur `b8x` Release.
3. **Spécialisation/check depuis le point d'entrée (`iris-go/src/lib.rs`, `specialize.rs`)** : `gopurs` tree-shake déjà `--main` (`261/1738` sur `App`, `2064/4345` sur `AppAll`, `9301/22695` sur `b8x`), mais `AppAll` émet encore `37 009` lignes de `purescript/` + `8 491` lignes de `gopurs_runtime` (`go build` `2.10 s` vs `1.73 s` pour `googoo`).
4. **Runtime découpé (`iris-go` : ~28 micro-packages) — vérifié empiriquement** : sur `AppAll`, `go build ./gopurs_runtime` (`1.286 s` Rel / `0.979 s` Dev) est composé de **`1.213 s` / `0.874 s` de stdlib Go** et seulement **`188 ms` / `155 ms` pour `runtime.go` seul**. Découper `gopurs_runtime` en 28 packages a donc un plafond de gain limité (~`100 ms`), contrairement aux 5 chantiers ci-dessous qui pèsent plusieurs secondes ; on se limite à un élagage plus fin de `runtime_prune.go` et à garder ses imports stdlib minimaux.
5. **Flags `go build` sans DWARF (`iris-go/src/program.rs:372`)** : `googoo` utilise `-gcflags=all=-dwarf=false -ldflags=-w` dans `iris run --go`. Mesuré sur nos artefacts : `-1.30 s` (`-9.6 %`) sur `b8x` Release Cold, `-284 ms` sur `b8x` Release Inc, `-120 ms` (`-21.8 %`) sur `b8x --dev` Inc, `-150 ms` sur `AppAll` Release Cold. Piste DX/CLI documentée (sans altérer la parité des flags de benchmark comparatifs).

### Goulots empiriques majeurs isolés dans `gopurs` post-Chantier 15 (`pprof` + timings + `go build`)
1. **Bug `!seenModules[mod]` dans le partitionneur Go (`tools/ffi-gen/packages.go:768`)** : dès qu'une première déclaration d'un module (`Rebox_*`, `UnboxRec_*`, `Constructor_*`) passe dans l'ordre topologique, `seenModules[mod]` devient `true`, ce qui **court-circuite définitivement** à la fois l'isolation de `entryModules[mod]` et le plafond de taille (`220` decls / `100 KB`). Conséquences mesurées sur `b8x` Release :
   - `p_62a1f56a` atteint **`6.28 Mo` / `125 321` lignes** (63× le plafond, `compile_alone = 2.08 s`, englobe `Util.Json.String` de 76 lignes !) ;
   - `p_48f32016` atteint **`3.71 Mo` / `94 695` lignes** (`compile_alone = 2.25 s`, englobe `Test.Main` de 78 lignes !), ce qui fait exploser `b8x` Release `Inc lit` `go build` à **`2.80 s`** (contre `0.55 s` en `--dev`) ;
   - `p_872e7df2` atteint **`3.67 Mo` / `75 677` lignes** (`compile_alone = 1.21 s`), créant une chaîne critique sérielle de **`5.54 s`** sur 1 cœur en Cold `go build` (`13.49 s`).
2. **Faux fallback de `Go overlay` en Release (`tools/build-cache/overlay_sections.go:59`)** : sur `b8x` Release `Inc lit` (`Test.Main`), une partition **inchangée** de `Test_Main.go` contient `var GopursRecordKeys_... = r.InternRecordKeys3(...)`. `hasVarValue` rejette tout l'overlay, forçant un replan complet + matérialisation + suppression parallèle : `Go exports (281 ms) + Go packages (329 ms) + cache close / os.RemoveAll (332 ms)` = **`942 ms` gaspillés** dans `gopurs` !
3. **Échec de `compact preparation` sur littéral dans `bodyReads` (`src/Gopurs/Driver/Prepare/Persistent.purs:305`)** : sur `b8x` Release `Inc shared` (`Util.Json.String`), éditer une chaîne littérale dans la fonction polymorphe `readStringImpl` (membre de `bodyReads`) fait retomber toute la préparation en mode complet (**`4 047 ms` `prepare delta` dont `2 507 ms` `transitive specializations` + `426 ms` `module cache keys` + `502 ms` `prepare proof publish` = `~5.0 s`**), alors qu'un littéral ne modifie aucun type/spécialisation et qu'au final **`module cache` n'invalide que `1` seul module préparé (`Util.Json.String`)** !
4. **Volume Go généré : `36 %` d'anonymous `struct{...}` répétés + `_ =` redondants** : `198 356` lignes (`36.1 %`) sur `b8x` Release et `118 219` (`36.3 %`) sur `b8x --dev` sont des définitions `struct{...}` anonymes dupliquées 2–3× par site ; `4 784` lignes (`12.9 %`) sur `AppAll` Release et `28 369` sur `b8x` Release sont des `_ = x` souvent redondants.
5. **Boucle `bytes.Contains` O(F × M × S) dans `validateSessionFFI` (`tools/build-cache/session.go:1367`)** : `1.94 s` CPU (`IndexRabinKarp`) / **`552 ms` wall** sur `b8x` Release Cold et **`332 ms` wall** sur `b8x --dev` Cold quand au moins un stub FFI mort contient `MissingFFIMarker`.
6. **Hotspots CPU/alloc de `gopurs-native` (`pprof`)** :
   - `runtime.(*mheap).allocSpan` (**`41.8 %`**) + `runtime.lock2` (**`35.1 %`**) + `runtime.usleep` (**`22.3 %`**) + `runtime.madvise` (**`9.5–26.3 %`**) alimentés par `gopurs_runtime.Apply` (`31.4 %`) / `Apply2` (`22.2 %`) / `apply2Slow` (`15.6 %`) ;
   - `PureScript.Backend.Optimizer.TypeSubstitution.substitute` (**`6.75 %` / `1.76 s`** en `b8x --dev` Cold, dont `1.43 s` dans `Data.Tuple.functorTuple` sur `Row` et copie profonde sous tout `ForAll`) ;
   - `Gopurs.Cache.Wire` (`encodeArrayWith` / `codecExprType` : **`~3.0 s` CPU**, `prepare proof publish` `605 ms`, `prepared module keys` `266 ms`) ;
   - `Monomorphize.transitiveCollectEligibleWithReads` (**`2 411 ms` wall** sur `b8x` Release Cold, `53 ms` sur `AppAll` Release Cold) ;
   - Surcoût launcher bash + `sysctl` (`~8 ms` par invocation sur `App`/`AppAll` Inc).

---

## Plan d'exécution par phases (Chantier 16)

### Phase 16.1 — Corriger le partitionneur de packages Go (`packages.go`) & l'overlay Release (`overlay_sections.go`)
*Cible : éliminer les méga-packages `125k / 95k / 76k` sur `b8x`, ramener `b8x` Release `Inc lit` de `5.39 s` à `~2.2 s` (`be -900 ms`, `go -2.25 s`), et gagner `-2.5 à -4.0 s` sur `b8x` Release Cold `go build` (`-0.8 à -1.5 s` en `--dev`) et `-3.5 à -4.0 s` sur `b8x` Release `Inc shared` `go build`.*
- [x] **Corriger le court-circuit `!seenModules[mod]` (`tools/ffi-gen/packages.go:768`)** :
  - Toujours isoler `entryModules[mod] || entryModules[currentModule]` en frontière de package même si `seenModules[mod]` est déjà `true` (afin que `Get_Test_Main_main` ne soit jamais fusionné dans un autre package).
  - Appliquer le plafond de taille (`Declarations >= 220 || currentBytes >= 100000`, à calibrer empiriquement sur `App`, `AppAll` et `b8x`) à tout changement de module (`mod != currentModule`) indépendamment de `seenModules[mod]`, tout en conservant le regroupement sain des petits modules (`~12–25` packages sur `AppAll`, `~150–260` packages équilibrés de `~2–4k` lignes sur `b8x` au lieu de 3 géants).
  - Éviter aussi qu'un seul module géant (si >1 SCC interne) ou une chaîne de tests ne crée un goulet unique de `>15k` lignes lorsque scindable sans cycle.
- [x] **Assouplir `preparePackageSectionsProven` (`tools/build-cache/overlay_sections.go:59`)** :
  - Partitionner par section : si une partition d'un module (ex. `p_51c7afb9` contenant `var GopursRecordKeys_* = ...`) a un ensemble de déclarations et un source **strictement identiques** (ou uniquement des `var` purs `GopursRecordKeys_*` / `GopursRecordShape_*` inchangés) entre l'ancien et le nouveau fichier généré, ne pas rejeter l'overlay et ne réécrire que les partitions réellement modifiées (ex. `Get_Test_Main_main`).
  - Ajouter un test unitaire ciblé dans `tools/build-cache/packages_test.go` couvrant une édition littérale de module d'entrée avec `var GopursRecordKeys_* = r.InternRecordKeys*`.
- [x] *Validation* : `go test -race ./tools/ffi-gen ./tools/build-cache`, `b8x_rel` Cold `go build` `13.49 s → 10.69–10.94 s` (182 pkgs équilibrés), `b8x_rel` `Inc lit` `5.56 s → 2.62 s` (`Go overlay` hit, `go build` `2.80 s → 0.74 s`), `b8x_rel` `Inc shared` `go build` `6.00 s → 2.41 s`.

### Phase 16.2 — Étendre `compact preparation` aux éditions littérales dans `bodyReads` (Release)
*Cible : faire chuter `b8x` Release `Inc shared` (`Util.Json.String`) de `6.71 s` backend à `~1.1–1.5 s` (`-5.2 s` !), amenant `iris + gopurs` Release `Inc shared` total sous `purs → JS` (`~7–8 s` vs `18.80 s`).*
- [x] **Prouver l'invariance du graphe de spécialisations sous édition littérale pure (`purescript-backend-optimizer/src/PureScript/Backend/Optimizer/Monomorphize.purs`)** :
  - Séparé `lookupOwn` (lecture directe du corps propre pour la génération d'une spécialisation, sans enregistrement dans `observed`/`bodyReads`) de `lookupBody` (qui continue de tracer tous les vrais unfolds de dictionnaires dans `bodyReads`). Les ~3 062 fonctions spécialisées non-dictionnaires ne polluent plus `bodyReads`, permettant à `Proof.permitsLiteralEdit` de rester vrai pour `Util.Json.String.readStringImpl`.
  - Ajouté le test de parité bit-à-bit dans `tools/preparation-persistent.test.mjs` (35/35 passés).
- [x] *Validation* : `preparation-persistent.test.mjs` (35/35), `b8x_rel` `Inc shared` (`Util.Json.String`) : `prepare delta` `4 047 ms → 40 ms` (`100×`!), `be` `6 708 ms → 2 383 ms`, total `16.61 s → 9.37 s`.

### Phase 16.3 — Compaction du Go généré : alias de `struct{...}` anonymes, suppression des `_ =` redondants & élagage fin
*Cible : réduire le volume Go généré de `-25 à -35 %` sur `b8x` (`~550k → ~360k` Rel, `~326k → ~220k` Dev) et `-15 à -25 %` sur `AppAll` (`go build` Cold `-1.5 à -2.5 s` sur `b8x`, `-150 à -250 ms` sur `AppAll` Release).*
- [x] **Factorisation des types `struct{...}` anonymes répétés en alias Go (`type GRec_<Mod>_<hash> = struct{...}`)** (`src/Gopurs/Printer.purs` + support dans `tools/ffi-gen/native_callback_workers.go`) :
  - Balayage top-down par profondeur décroissante (`collectRecordAliases`) dans `Printer.purs`, remplaçant les `TypeRecord` répétés (y compris imbriqués et en arguments génériques `Constructor_*[...]`) par des alias exportés déterministes `type GRec_<owner>_<hash> = struct{...}`.
  - Ajouté le support des alias top-level dans `callbackSource.closedType` (`native_callback_workers.go` + test unitaire).
- [x] **Élimination des `_ = ident` redondants & `else {}` vides** (`src/Gopurs/Printer.purs`) :
  - Prédicat conservateur zéro-allocation `varReadInStmts`/`varReadInExpr` avec barrières `GoRaw` pour omettre `\n_ = name` sur `GoAssign`, `GoIIFE`, `GoLetRec` dès que Go observe une lecture non masquée, et suppression des blocs `else {}` vides dans `GoIfElse`.
- [x] *Validation* : `go test -race ./tools/ffi-gen`, `test:profiles` (12/12), `test:ffi` (39/39), smoke-test `AppAll_rel`. Résultats mesurés : `b8x_rel` **`554 574 → 360 587` LOC (`-35.0 %`)**, `b8x_dev` **`329 288 → 215 170` LOC (`-34.7 %`, `go build` Cold `5.81 s`)**, `AppAll_rel` **`36 978 → 30 843` LOC (`-16.6 %`)**, `b8x_rel` total estimé 4 scénarios déjà à `~38.6 s` (`0.84x` vs `purs → JS` `45.91 s`).

### Phase 16.4 — Validation FFI en 1 passe (`552 ms → ~20 ms`) & allègement du chemin critique incrémental (`App`/`AppAll` & launcher)
*Cible : `-520 ms` sur `b8x` Release Cold, `-310 ms` sur `b8x --dev` Cold, et `-20 à -40 ms` sur chaque incrémental `App`/`AppAll` pour faire passer `gopurs --dev` sous `googoo`.*
- [x] **Scanner d'identifiants en 1 passe pour `validateSessionFFI` (`tools/build-cache/session.go`)** :
  - Remplacé la boucle `O(F × M × S)` `bytes.Contains` par `ffiTokenMatcher` (table `[256]uint8` + `firstByte` + bornes `minLen`/`maxLen` + lookup O(1) zéro-allocation `want[string(src[start:i])]`, avec repli `bytes.Contains` pour 1–2 tokens ou tokens non-identifiants).
  - Ajouté `TestFFITokenMatcherParity` dans `tools/build-cache/session_test.go`.
- [x] **Réduire l'overhead fixe du launcher (`bin/gopurs`)** :
  - Supprimé les forks `dirname` et sous-shell `cd && pwd` lorsque `BASH_SOURCE[0]` est déjà un chemin absolu propre, et sauté le fork `sysctl` lorsque l'appelant a déjà fixé `GOPURS_PBO_JOBS`, `GOPURS_PREPARE_JOBS` et la politique GC.
- [x] *Validation* : `go test -race ./tools/build-cache`, `test:launcher` (9/9). Mesures : `FFI validation` `552 ms → 46 ms` (`12×`, `-506 ms` !) sur `b8x_rel` Cold, `332 ms → 95 ms` (`3.5×`) sur `b8x_dev` Cold ; `gopurs --dev` sur les 6 scénarios `altbak.pub` déjà à `4.61 s` (à `24 ms` de `googoo` `4.59 s` avant Phase 16.5 !).

### Phase 16.5 — Optimisation CPU & allocations de `gopurs-native` (dogfooding)
*Cible : réduire la contention `mheap.lock` (`35 %` CPU) et accélérer `prepare + monomorphize`, `PBO` et `Wire` (`b8x` Cold `be` `-1.5 à -3.0 s` Rel / `-0.8 à -1.3 s` Dev ; `AppAll` Cold `be` `-150 à -250 ms` Rel / `-80 à -140 ms` Dev ; table 51 projets `-15 à -25 %`).*
- [x] **`TypeSubstitution.substitute` passe unique + partage structurel (`purescript-backend-optimizer/.../TypeSubstitution.purs`, `Semantics.purs`, `Substitute.purs`)** :
  - Supprimé le double parcours `mightChange` + `go` et l'appel dictionnaire `Data.Tuple.functorTuple` sur `Row` via `substituteMaybe` + `mapMaybeChanged` + `anyBoundCaptured` zéro-alloc + court-circuit O(1) sous `ForAll`.
  - Remplacé la copie profonde `functorBackendSyntax` dans `Semantics.substituteNeutralTypes` et `Substitute.substituteExprType` par des passes à partage structurel (`substituteNeutralTypesMaybe` / `substituteExprTypeMaybe`).
- [x] **Accélérer `Monomorphize.transitiveCollectEligibleWithReads` (`purescript-backend-optimizer/.../Monomorphize.purs`)** :
  - Ajouté `mangleTypeDefault` (évitant la copie `defaultToAny`), `definerModuleOf` via `lastIndexOf`, déplacé le garde `hasTypeVariables` avant `buildSubst`/`unifySpine`/`partitionArgs` dans `collectExpr` et déplacé le test `reused` avant `definerMod`/`bodySubst` dans `transitiveCollectEligibleWithReads`.
- [x] **Recouvrement Cold parallèle (`Gopurs/Cache/Modules.purs` & `Gopurs/Driver.purs`)** :
  - Rendu `ModuleCache.metadata` asynchrone (`Aff String` via `AVar`) en Cold parallèle pour recouvrir `global metadata key` avec `optimize + emit`, et déporté `build manifest encode` + `writeManifest` sur une `manifestFiber` parallèle pendant `FFI validation` + `Go packages` + `cache publish`.
  - Vérification `pprof` sur `Wire.purs` : `encodeArrayWith` ne représente que `0.32 %` (`0.17 s` self) et `prepare proof publish` est déjà recouvert — aucune réécriture FFI risquée nécessaire ; les réglages workers/GC (`8j, GOGC=800`) confirmés optimaux sur `b8x_dev`.
- [x] *Validation* : 88/88 tests PBO (`0` warning), 35/35 `preparation-persistent`, 4/4 `test:cache-driver`, `pprof` comparatif : `b8x_dev` Cold `PBO producer` **`2 514 ms → 1 530 ms` (`-39.1 %`)**, `b8x_rel` Cold `PBO producer` **`5 092 ms → 4 687 ms`**, `transitive specializations` **`2 349 ms → 2 085 ms`** (`TypeSubstitution`/`functorTuple`/`substituteNeutralTypes` disparus du top-20 CPU).

### Phase 16.6 — DX `go build` sans DWARF (optionnel, inspiré de `googoo`)
*Cible : `-10 %` à `-22 %` sur `go build` en workflow réel (`b8x` et projets utilisateurs), tout en gardant des flags strictement identiques dans les benchmarks comparatifs.*
- [x] Documenter dans `docs/cli.md` l'usage recommandé de `-gcflags='gopurs/output/...=-N -l -dwarf=false' -ldflags='-w'` en dev (et `-gcflags='gopurs/output/...=-dwarf=false' -ldflags='-w'` en release sans debug DWARF), à l'image de `googoo`, tout en conservant des flags identiques dans les benchmarks comparatifs (`docs:check` OK).

### Phase 16.7 — Re-bootstrap complet (Stage 1 + Stage 2), validation intégrale et campagne de benchmarks finale
- [x] Reconstruire `tools/ffi_gen.wasm`, `bin/gopurs.js`, Stage 1 et Stage 2 propre de `bin/gopurs-native` (`generate-go` self-host `31.6 s`, `go-build` `2.4 s`, identité JS/Go vérifiée 51/51 octet pour octet sur tout le corpus).
- [x] Exécuter 100 % des suites de tests (`go test -race` sur `ffi-gen`/`build-cache`/`c1c`, `docs:check`, `test:package` = 70 fichiers, `test:launcher` 9/9, `test:ffi`, `test:cache*`, `test:cli`, `test:profiles`, `test:identity` 8/8, `test:runner` 97/97, `preparation-persistent` 35/35).
- [x] Vérifier `altbak.pub` **106/106** Release & `--dev` + **5/5** Extended (0 régression runtime vs baselines officielles) et `b8x` **`287/287`** tests passés en Release (`./bin/t -b`) et Dev (`./bin/t -b -d`).
- [x] Re-mesurer les 3 campagnes officielles (protocoles entrelacés identiques, zéro triche sur les flags `go build`) :
  1. `Focus on gopurs & googoo` (`App` & `AppAll`, 4 tours entrelacés) ;
  2. `Focus on b8x` (5 colonnes, 2 711 modules, 4 tours entrelacés) ;
  3. Table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51).
- [x] Publier les résultats dans `altbak.pub` (`2026-12-03-to-anything-compilation-c16.*`, `2026-12-03-gopurs-compilation-refresh-c16.*`, `README.md`), régénérer les 48 SVG (`altbak.pub` + `gopurs`, règle du gras unique et vert identique `googoo`/`gopurs --dev` vérifiés), consigner le bilan ci-dessous et nettoyer `/tmp/c16-*`.

---

## Bilan mesuré du Chantier 16 (3 déc. 2026, one-shot `GOPURS_DAEMON=0`, flags `go build` identiques)

### 1. `Focus on b8x` (2 711 modules, `Test.Main`, 4 scénarios entrelacés)
| Toolchain | Pré-Chantier 16 (vs JS) | Post-Chantier 16 (vs JS) | Delta |
| --- | ---: | ---: | ---: |
| `purs` → JS | 45.91 s (1.00x) | **48.21 s** (1.00x) | +5.0% |
| `purs` + `gopurs` Release + `go build` | 97.42 s (2.12x) | **87.29 s** (1.81x) | **-10.4%** |
| `purs` + `gopurs --dev` + `go build -N -l` | 69.93 s (1.52x) | **70.29 s** (1.46x) | +0.5% (ratio -4%) |
| **`iris` + `gopurs` Release + `go build`** | **53.75 s (1.17x)** | **39.28 s (0.81x)** | **-26.9% (-14.47 s) — 19 % plus rapide que `purs → JS` même en Release !** |
| **`iris` + `gopurs --dev` + `go build -N -l`** | **26.14 s (0.57x)** | **24.53 s (0.51x)** | **-6.2% (-1.61 s) — près de 2× plus rapide que `purs → JS` !** |

Détail `iris + gopurs` Release : Cold `29.92 s → 26.07 s` (`1.01x` vs `purs → JS` `25.92 s`), `Inc lit` **`5.39 s → 2.49 s` (`-53.8 %`)**, `Inc str` `1.83 s → 1.95 s`, `Inc shared` **`16.61 s → 8.77 s` (`-47.2 %`, `0.44x` vs JS `20.02 s`)**. Volume Go généré : `555k → 361k` LOC Release (`-35.0 %`), `329k → 215k` LOC Dev (`-34.7 %`).

### 2. `Focus on gopurs & googoo` (`altbak.pub` `App` & `AppAll`, 6 scénarios entrelacés)
| Toolchain | Pré-Chantier 16 (vs `googoo`) | Post-Chantier 16 (vs `googoo`) | Notes |
| --- | ---: | ---: | --- |
| `googoo` + `go build` | 4.59 s (1.00x) | **4.73 s** (1.00x) | Référence Rust in-process |
| **`iris` + `gopurs --dev` + `go build -N -l`** | **4.85 s (1.06x, +260 ms)** | **4.80 s (1.02x, +71 ms, Q₂ = 1.01x)** | Devant `googoo` sur `App` Cold (`0.94x`), `AppAll` Inc lit (`0.91x`) et `AppAll` Inc str (`0.82x`) |
| `iris` + `gopurs` Release + `go build` | 6.19 s (1.35x) | **6.25 s (1.32x, G = 1.19x)** | Devant `googoo` sur les deux incrémentaux `AppAll` (`0.91x`, `0.82x`) |

### 3. Table cold 51 projets (`b8x` + 50 `gopurs-*`, backend seul, 51/51 identité binaire JS/Go)
- **Go `--dev`** : `23.61 s → 23.03 s` (`-2.5 %`, `0.07x` vs JS `346.83 s` ; `b8x` `11.29 s → 10.91 s`, `0.06x`).
- **Go Release** : `67.63 s` (`0.21x`) → `68.81 s` (**`0.20x`** vs JS ; `b8x` `42.95 s → 42.67 s`, `0.23x`) — le léger coût backend de factorisation `GRec_*` / `_ =` (quelques ms sur les petits libs sans `go build`) est largement rentabilisé dès qu'on inclut `go build` (`-35 %` de LOC, `-14.5 s` sur `b8x`).
- **Non-régression complète** : `altbak.pub` **106/106** Release & `--dev` + **5/5** Extended validés (zéro régression runtime vs `22.34 ms` baseline), `b8x` **287/287** tests Release & Dev validés, 100 % des suites `gopurs` Go `-race` et Node passées.

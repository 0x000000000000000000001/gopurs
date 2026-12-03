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
- [ ] **Corriger le court-circuit `!seenModules[mod]` (`tools/ffi-gen/packages.go:768`)** :
  - Toujours isoler `entryModules[mod] || entryModules[currentModule]` en frontière de package même si `seenModules[mod]` est déjà `true` (afin que `Get_Test_Main_main` ne soit jamais fusionné dans un autre package).
  - Appliquer le plafond de taille (`Declarations >= 220 || currentBytes >= 100000`, à calibrer empiriquement sur `App`, `AppAll` et `b8x`) à tout changement de module (`mod != currentModule`) indépendamment de `seenModules[mod]`, tout en conservant le regroupement sain des petits modules (`~12–25` packages sur `AppAll`, `~150–260` packages équilibrés de `~2–4k` lignes sur `b8x` au lieu de 3 géants).
  - Éviter aussi qu'un seul module géant (si >1 SCC interne) ou une chaîne de tests ne crée un goulet unique de `>15k` lignes lorsque scindable sans cycle.
- [ ] **Assouplir `preparePackageSectionsProven` (`tools/build-cache/overlay_sections.go:59`)** :
  - Partitionner par section : si une partition d'un module (ex. `p_51c7afb9` contenant `var GopursRecordKeys_* = ...`) a un ensemble de déclarations et un source **strictement identiques** (ou uniquement des `var` purs `GopursRecordKeys_*` / `GopursRecordShape_*` inchangés) entre l'ancien et le nouveau fichier généré, ne pas rejeter l'overlay et ne réécrire que les partitions réellement modifiées (ex. `Get_Test_Main_main`).
  - Ajouter un test unitaire ciblé dans `tools/build-cache/packages_test.go` couvrant une édition littérale de module d'entrée avec `var GopursRecordKeys_* = r.InternRecordKeys*`.
- [ ] *Validation* : `go test -race ./tools/ffi-gen ./tools/build-cache`, `test:ffi`, `test:cache*`, `test:identity`, mesure avant/après sur `App`, `AppAll` et `b8x` (Cold + Inc lit + Inc shared).

### Phase 16.2 — Étendre `compact preparation` aux éditions littérales dans `bodyReads` (Release)
*Cible : faire chuter `b8x` Release `Inc shared` (`Util.Json.String`) de `6.71 s` backend à `~1.1–1.5 s` (`-5.2 s` !), amenant `iris + gopurs` Release `Inc shared` total sous `purs → JS` (`~7–8 s` vs `18.80 s`).*
- [ ] **Prouver l'invariance du graphe de spécialisations sous édition littérale pure (`src/Gopurs/Driver/Prepare/Proof.purs`, `src/Gopurs/Driver/Prepare/Persistent.purs`)** :
  - Lorsqu'un seul module `M` change et que son `shape` (structure AST hors littéraux : types, imports, exports, bindings, `TypeApp`, références externes, `rawSpecs`, expressions statiques `isStatic` — sachant que `Monomorphize.isStatic` renvoie déjà `false` pour tous les `ExprLit` !) est strictement identique au proof précédent :
    - Vérifier empiriquement/formellement si les spécialisations générées pour les fonctions de `M` vivent exclusivement dans `M` (owner-placed) ou peuvent être injectées dans d'autres modules (via `bodyReads` / `old.payloads`).
    - Re-monomorphiser `M` à la demande (et, le cas échéant, les seuls modules dont le payload de spécialisation lit le corps d'un binding modifié de `M`, tracé par un petit index `bodyReaders` dans `proof.json` ou recalculé depuis les `payloads` concernés), sans recharger ni re-préparer les `1 291` autres modules !
  - Ajouter un test de parité bit-à-bit (`preparation-persistent.test.mjs`) prouvant que le chemin compact Release produit des modules préparés et un code Go **strictement identiques** au fallback complet (`--force`) lors d'une édition littérale d'une fonction polymorphe spécialisée (cas `Util.Json.String.readStringImpl`).
- [ ] *Validation* : `preparation-persistent.test.mjs`, `test:cache*`, parité complète `b8x` Release `Inc shared` vs `--force`.

### Phase 16.3 — Compaction du Go généré : alias de `struct{...}` anonymes, suppression des `_ =` redondants & élagage fin
*Cible : réduire le volume Go généré de `-25 à -35 %` sur `b8x` (`~550k → ~360k` Rel, `~326k → ~220k` Dev) et `-15 à -25 %` sur `AppAll` (`go build` Cold `-1.5 à -2.5 s` sur `b8x`, `-150 à -250 ms` sur `AppAll` Release).*
- [ ] **Factorisation des types `struct{...}` anonymes répétés en alias Go (`type __rec_XXXX = struct{...}`)** (`src/Gopurs/Codegen/` + compatibilité `tools/ffi-gen/packages*.go` & `overlay_sections.go`) :
  - Les alias Go (`type T = struct{...}`) préservent 100 % l'identité structurelle Go entre packages sans aucun cast ni changement FFI/runtime.
  - Tout type `struct{...}` anonyme de ≥2 champs apparaissant ≥2 fois (ou imbriqué) dans un module est émis une seule fois en alias local (ou canonique), remplaçant les recopies de 10–25 lignes à chaque `var`, cast, `Constructor_*[struct{...}]` et littéral.
  - S'assurer que `overlay_sections.go` accepte les alias `type __rec_* = struct{...}` inchangés entre deux éditions.
- [ ] **Élimination des `_ = ident` redondants** (`src/Gopurs/Codegen/` / `GoAst`) :
  - Suivre les identifiants locaux effectivement lus dans le bloc/fonction avant d'émettre `_ = x` (inspiré de `googoo` `emit/unreferenced.rs`), supprimant les ~`4 784` lignes inutiles d'`AppAll` Release et `28 369` lignes de `b8x` Release.
- [ ] **Audit de compacité `AppAll` & `gopurs_runtime`** :
  - Identifier pourquoi `AppAll` Release génère encore `37k` lignes (ex. `Get_Test_ArraySortDescending10000_prepare` à `1 609` lignes, wrappers `Rebox`/`BoxRec`/`UnboxRec` dupliqués entre modules, helpers `runtime.go` non élagués comme `ord*`/`obj*` quand non utilisés) et appliquer les réductions à fort ratio gain/simplicité sans perte runtime.
- [ ] *Validation* : `test:runner` (97/97), `test:profiles`, `test:identity`, `altbak.pub` 106/106 Release & `--dev` (zéro régression runtime), `b8x` `287/287`.

### Phase 16.4 — Validation FFI en 1 passe (`552 ms → ~20 ms`) & allègement du chemin critique incrémental (`App`/`AppAll` & launcher)
*Cible : `-520 ms` sur `b8x` Release Cold, `-310 ms` sur `b8x --dev` Cold, et `-20 à -40 ms` sur chaque incrémental `App`/`AppAll` pour faire passer `gopurs --dev` sous `googoo`.*
- [ ] **Scanner d'identifiants en 1 passe pour `validateSessionFFI` (`tools/build-cache/session.go:1367`)** :
  - Remplacer la boucle `for _, tok := range newTokens { bytes.Contains(genRaw[i], tok) }` (`O(F × M × S)`, `1.94 s` CPU en `IndexRabinKarp`) par un scan unique des tokens identifiants Go `[A-Za-z_][A-Za-z0-9_]*` de `genRaw[i]` testés en `O(1)` contre `want map[string]struct{}` (ou pré-indexation unique des identifiants par fichier si plusieurs tours de frontière).
  - Ajouter un test de parité exacte dans `tools/build-cache/` garantissant zéro faux négatif.
- [ ] **Réduire l'overhead fixe du launcher et de l'incrémental léger** :
  - Éliminer le fork `sysctl -n hw.memsize` à chaque appel dans `bin/gopurs` (ou basculer le réglage `GOGC`/`GOMEMLIMIT`/parallélisme par défaut dans un mini-wrapper/init natif `gopurs-native` via `runtime/debug.SetGCPercent` + `debug.SetMemoryLimit`, afin que `bin/gopurs` puisse `exec` directement sans sous-shells — gain `~8 ms` sur chaque run !).
  - Profiler `cache lookup + freeze` (`14–21 ms` sur `App`/`AppAll`, `72 ms` sur `b8x`) et `cache publish` (`22 ms` / `102 ms`) pour supprimer les lectures/stat/JSON redondants restants.
- [ ] *Validation* : `go test -race ./tools/build-cache`, `test:launcher`, `test:cli`, `test:cache*`.

### Phase 16.5 — Optimisation CPU & allocations de `gopurs-native` (dogfooding)
*Cible : réduire la contention `mheap.lock` (`35 %` CPU) et accélérer `prepare + monomorphize`, `PBO` et `Wire` (`b8x` Cold `be` `-1.5 à -3.0 s` Rel / `-0.8 à -1.3 s` Dev ; `AppAll` Cold `be` `-150 à -250 ms` Rel / `-80 à -140 ms` Dev ; table 51 projets `-15 à -25 %`).*
- [ ] **`TypeSubstitution.substitute` passe unique + partage structurel (`purescript-backend-optimizer/.../TypeSubstitution.purs`)** :
  - Supprimer le double parcours `mightChange` + `go` et l'appel dictionnaire `map (map go) fields` (`Data.Tuple.functorTuple` = `1.43 s` / `5.5 %` de tout `b8x --dev` !).
  - Utiliser une boucle directe avec partage de référence quand aucun enfant n'a changé, et court-circuiter `ForAll vars body` dès que `scoped` (après suppression de `vars`) est vide (zéro appel `freeVariables`, zéro copie).
- [ ] **Accélérer `Monomorphize.transitiveCollectEligibleWithReads` (`2 411 ms` sur `b8x` Release Cold)** :
  - Profiler finement les sous-étapes (`collectInstantiations`, `mangleType`/`specializationKey`, `unify`, `substituteExprType`, `applyStaticArgs`) sur `b8x` pour éliminer les recalculs/allocations dominants (mémoïsation de `mangleType`/`defaultToAny`, hash rapide sans concaténations de chaînes `O(n²)`).
- [ ] **Accélérer `Gopurs.Cache.Wire` (`~3.0 s` CPU, `prepare proof publish` `605 ms`, `prepared module keys` `266 ms`)** :
  - Remplacer les encodeurs génériques à haute allocation (`encodeArrayWith` / `codecExprType`) par un builder de buffer natif (ou pré-dimensionné) zéro-closure, et recouvrement/parallélisation de `prepare proof publish` avec `FFI validation` + `Go packages`.
- [ ] **Réduire `apply2Slow` (`15.6 %` CPU) & la contention `mheap.allocSpan` (`41.8 %` CPU) dans le code généré par `gopurs` pour lui-même** :
  - Profiler les 5 principaux émetteurs de `apply2Slow` (`PBO.Semantics`, `PBO.Convert`, `ClosedDictionaries`, `ConstructorFold`, `Data.Traversable.Accum.Internal`) : corriger les applications partielles / arités qui tombent dans `apply2Slow` (allocation de closure par appel) pour bénéficier à la fois à `gopurs-native` **et** à tous les programmes utilisateurs.
- [ ] *Validation* : tests PBO, re-bootstrap intermédiaire, `pprof` comparatif avant/après sur `AppAll` et `b8x`, identité binaire JS/Go 51/51, `altbak.pub` `106/106` (zéro régression runtime).

### Phase 16.6 — DX `go build` sans DWARF (optionnel, inspiré de `googoo`)
*Cible : `-10 %` à `-22 %` sur `go build` en workflow réel (`b8x` et projets utilisateurs), tout en gardant des flags strictement identiques dans les benchmarks comparatifs.*
- [ ] Documenter et/ou exposer dans `docs/cli.md` (et vérifier si pertinent dans `b8x/bin/_go-run --dev`) l'usage recommandé de `-gcflags=all="-N -l -dwarf=false" -ldflags=-w` en dev (et `-gcflags=all=-dwarf=false -ldflags=-w` en release sans debug DWARF), à l'image de `googoo`.

### Phase 16.7 — Re-bootstrap complet (Stage 1 + Stage 2), validation intégrale et campagne de benchmarks finale
- [ ] Reconstruire `tools/ffi_gen.wasm`, `bin/gopurs.js`, Stage 1 et Stage 2 propre de `bin/gopurs-native` (identité Stage 1/Stage 2 vérifiée).
- [ ] Exécuter 100 % des suites de tests (`go test -race`, `docs:check`, `test:package` ≤ 70 fichiers, `test:launcher`, `test:ffi`, `test:cache*`, `test:cli`, `test:profiles`, `test:identity`, `test:runner`).
- [ ] Vérifier `altbak.pub` **106/106** Release & `--dev` (0 régression runtime vs baselines officielles) et `b8x` **`287/287`** tests passés.
- [ ] Re-mesurer les 3 campagnes officielles (protocoles entrelacés identiques, zéro triche sur les flags `go build`) :
  1. `Focus on gopurs & googoo` (`App` & `AppAll`, 4 tours entrelacés) ;
  2. `Focus on b8x` (5 colonnes, 2 711 modules, 4 tours entrelacés) ;
  3. Table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51).
- [ ] Publier les résultats dans `altbak.pub`, régénérer les SVG (`altbak.pub` + `gopurs`, règle du gras unique conservée), consigner le bilan dans `todo.md` et nettoyer `/tmp/c16-*`.

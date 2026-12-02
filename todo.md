# Chantier 15 — Amener `gopurs --dev` à parité (`~1.0x`) et `gopurs` Release autour de `~1.3x` face à `googoo` (one-shot disque)

> **Objectif** : en mode one-shot disque (`GOPURS_DAEMON=0`, universel macOS/Linux/Windows, 100 % dans `gopurs` / `purescript-backend-optimizer` sans toucher à `iris`) :
> - amener **`gopurs --dev`** de **`1.21x` (Total) / `1.23x` (`μ`) / `1.21x` (`G`)** à **`≤ 1.05x` (cible `~1.00x`)** face à `googoo` ;
> - descendre **`gopurs` Release** de **`1.59x` (Total) / `1.44x` (`μ`) / `1.41x` (`G`)** à **`≤ 1.35x` (cible `~1.25–1.30x`)** face à `googoo` ;
> - accélérer fortement la table cold 51 projets (`b8x` Release `52.63 s` et `Total gopurs-*` `31.92 s` Rel / `16.24 s` Dev) ;
> - **zéro régression** sur la compatibilité 100 % PureScript, l'identité binaire JS/Go 51/51 et les performances runtime (`altbak.pub` 106/106).

## Baseline empirique mesurée (2 déc. 2026, post-Chantier 14)

| Scénario (`fe + be + go build`) | `gopurs` Release | `gopurs --dev` (`-N -l`) | `googoo` | `gopurs/googoo` (Rel / `--dev`) |
| --- | ---: | ---: | ---: | ---: |
| `App` (14 core) — Cold | `2.43 s` (`0.17+0.42+1.84`) | `1.87 s` (`0.16+0.27+1.44`) | `1.63 s` (`0.12+1.51`) | `1.49x` / `1.14x` |
| `App` — Inc 1 f. (littéral) | `0.37 s` (`0.07+0.15+0.15`) | `0.33 s` (`0.07+0.13+0.14`) | `0.23 s` (`0.12+0.11`) | `1.64x` / `1.46x` |
| `App` — Inc 1 f. (export struct.) | `0.26 s` (`0.07+0.14+0.05`) | `0.24 s` (`0.07+0.12+0.05`) | `0.16 s` (`0.12+0.05`) | `1.59x` / `1.45x` |
| `AppAll` (106 total) — Cold | `3.84 s` (`0.18+1.16+2.50`) | `2.68 s` (`0.19+0.65+1.84`) | `2.06 s` (`0.30+1.76`) | `1.87x` / `1.30x` |
| `AppAll` — Inc 1 f. (littéral) | `0.47 s` (`0.10+0.19+0.18`) | `0.45 s` (`0.11+0.17+0.17`) | `0.43 s` (`0.28+0.16`) | `1.09x` / `1.04x` |
| `AppAll` — Inc 1 f. (export struct.) | `0.35 s` (`0.11+0.19+0.05`) | `0.34 s` (`0.11+0.18+0.05`) | `0.34 s` (`0.27+0.07`) | `1.00x` / `0.98x` |
| **Total (6 scénarios)** | **`7.73 s`** (`1.59x`, `μ=1.44x`, `Q₂=1.54x`, `Q₄=1.87x`, `G=1.41x`) | **`5.90 s`** (`1.21x`, `μ=1.23x`, `Q₂=1.22x`, `Q₄=1.46x`, `G=1.21x`) | **`4.86 s`** | — |

### Décomposition empirique des goulots restants
- **Incrémental 1 fichier (`AppAll`: `150–168 ms` interne, `App`: `100–114 ms` interne)** : la compilation utile (`PBO + emit`) ne prend déjà plus que `18–33 ms` ; le reste (`~135 ms`) est dans `prepare proof publish` (`52 ms` en structural / `14 ms` en littéral), `cache publish` (`28–35 ms`), `cache lookup + freeze` (`18–27 ms`), `module cache keys + decode` (`18 ms`), `FFI validation` (`7–9 ms`) et `Go exports` (`7–9 ms`).
- **Volume Go généré & `go build` Cold** : `AppAll` émet **`41 897` lignes** en Release (`go build = 2.50 s`) et **`37 335` lignes** en `--dev` (`go build = 1.84 s`) contre **`10 501` lignes** pour `googoo` (`go build = 1.76 s`). Sur `App`, `--dev` émet même plus de lignes que Release (`7 596` vs `6 652`).
- **Double parsing Go (`go/parser`)** : le code Go généré par `gopurs` est re-parsé par `tools/ffi-gen` / `tools/c1c` pour `Go exports` (`62–68 ms` cold), `packages_fast` et `CollectRuntimeRefs`, puis re-scanné par `optimizeGeneratedSourceImpl` en Release.
- **Coût PBO Release** : `+487 ms` entre `AppAll` Cold Release (`1 088 ms`) et `--dev` (`601 ms`), et facteur `3x` sur `b8x` (`52.63 s` Release vs `17.72 s` `--dev`).

---

## Plan d'exécution par phases

### Phase 15.1 — Vrai delta incrémental (`proof publish`, `cache publish`, `FFI validation`, `Go exports`)
*Cible : `be` incrémental `120–180 ms → ~50–70 ms` (`App` Inc `--dev`: `1.45–1.46x → ~1.05–1.10x` ; `AppAll` Inc `--dev`: `0.98–1.04x → ~0.75–0.85x`).*
- [ ] **Delta `prepare proof publish`** (`src/Gopurs/Driver/Prepare/Persistent.purs`, `Proof.purs`) : sur `inc_structural` (`52 ms`), ne mettre à jour que le fragment/proof du module modifié au lieu de réécrire les tables et projections globales.
- [ ] **Delta `cache publish`** (`tools/build-cache/{session,packs,capsules}.go`) : en incrémental 1 module (`28–35 ms`), n'écrire/append que la capsule du module modifié et un delta d'index sans ré-assembler les packs inchangés.
- [ ] **Court-circuiter `FFI validation` (`7–9 ms`) et `Go exports` (`7–9 ms`)** (`tools/build-cache/{session,packages,modules}.go`, `src/Gopurs/Driver.purs`) : réutiliser les résultats cachés quand aucun digest `.go` FFI ni export Go des modules inchangés n'a bougé.
- [ ] **Alléger `module cache keys` + `module header decode` (`18 ms`)** (`src/Gopurs/Cache/Modules.purs`, `tools/build-cache/capsules.go`) : éviter de décoder/recalculer les headers complets des modules dont le digest d'entrée et le voisinage sont inchangés.
- [ ] *Validation* : `go test -race` (`build-cache`, `ffi-gen`, `c1c`), `preparation-persistent.test.mjs`, `test:cache*`, profils `GOPURS_METRICS=1` sur `App`/`AppAll` incrémentaux.

### Phase 15.2 — Éliminer le double parsing Go (`go/parser`) dans le backend
*Cible : `-60 à -100 ms` sur `AppAll` Cold et gain direct sur les 50 libs `gopurs-*`.*
- [ ] **Émettre les métadonnées Go directement depuis l'émetteur** (`src/Gopurs/Driver/Output.purs`, `src/Gopurs/Codegen/*.purs`, `tools/build-cache/{packages,session}.go`, `tools/ffi-gen/packages_fast.go`, `tools/c1c/runtime_prune.go`) : exporter directement depuis la génération les symboles Go exportés, imports, déclarations et références `gopurs_runtime.*` par module (en RAM / sidecar compact).
- [ ] **Court-circuiter `go/parser` pour les fichiers générés** : n'utiliser `go/parser` que sur les fichiers FFI `.go` écrits à la main ; alimenter `Go exports`, `packages_fast` et `CollectRuntimeRefs` directement depuis les métadonnées de l'émetteur.
- [ ] **Supprimer le re-scan texte post-émission en Release** (`src/Gopurs/Driver/Output.purs`, `tools/c1c`) : intégrer les réécritures simples de `optimizeGeneratedSourceImpl` directement à l'émission pour éviter une passe supplémentaire sur chaque fichier généré.
- [ ] *Validation* : tests de parité exacte métadonnées émetteur vs `go/parser` (oracle sur `altbak.pub` + suite `gopurs`), `go test -race`, `test:ffi`, `test:identity`.

### Phase 15.3 — Élagage des wrappers `Get_*` / `FuncN` morts sous `--main`, découpage des hubs `gopurs_runtime` & compaction `--dev`
*Cible : réduire le volume Go de `37–42k → ~22–28k` lignes sur `AppAll`, gagner `-250 à -500 ms` sur `go build` Cold Release (`2.50 → ~2.0 s`) et `-100 à -250 ms` en `--dev`.*
- [ ] **Analyse d'usage first-class whole-program sous `--main`** (`src/Gopurs/Driver/TreeShake.purs`, `src/Gopurs/Codegen/*.purs`) : tracer quelles fonctions sont effectivement référencées comme valeurs de première classe (`Get_*`, closures, dictionnaires dynamiques, FFI) vs appelées uniquement en direct (`Call_*`) ; ne pas émettre les `Get_*`, `FuncN` wrappers et enregistrements morts.
- [ ] **Auditer et découper les hubs `gopurs_runtime`** (`runtime/go/*.go`, `tools/c1c/runtime_prune.go`) : mesurer les 2–3 symboles racines qui retiennent encore ~3 600–4 500 lignes de `runtime.go` sur `App`/`AppAll` et les scinder proprement pour permettre à `PruneRuntime` d'élaguer plus de fonctions et d'imports stdlib (sans changer l'API publique).
- [ ] **Compaction légère du code généré `--dev`** (`src/Gopurs/Driver/Output.purs`, `src/Gopurs/Codegen/*.purs`) : éliminer les bindings/wrappers locaux morts avant émission pour que `--dev` soit plus petit que Release même sur `App` (`7 596 → < 5 500` lignes) sans réactiver les passes coûteuses de Release.
- [ ] *Validation* : `go test -race`, `test:profiles`, `test:identity`, `test:runner`, `altbak.pub` 106/106 Release & `--dev`, mesure `[GO BUILD SPLIT]` et `wc -l`.

### Phase 15.4 — Accélération PBO Release & `cache publish` / `lookup+freeze` Cold
*Cible : `-250 à -350 ms` sur `AppAll` Cold Release (`be`: `1 088 → ~700–750 ms`) et `-25 à -35 %` sur `b8x` Release (`52.63 s → ~35–40 s`).*
- [ ] **Profiler PBO Release par passe et par module** (`purescript-backend-optimizer`, `pprof` CPU/alloc sur `AppAll` et `b8x`) : identifier les passes/allocations dominantes (`buildInlineMap`, analyse, substitutions répétées) et court-circuiter les passes coûteuses sur les bindings triviaux ou non-inlinables sans altérer le code optimisé chaud.
- [ ] **Pipeliner la sérialisation `GW2` pendant l'émission & streaming `input-store-v1.pack` en Cold** (`src/Gopurs/Driver.purs`, `tools/build-cache/{session,inputpack,packs}.go`) : recouvrir l'écriture des capsules avec la génération et éviter la double lecture/hashing des 17,5 Mo de `corefn.json` lors de la création initiale de `input-store-v1.pack`.
- [ ] *Validation* : identité binaire JS/Go, zéro régression runtime sur `altbak.pub` 106/106 (micro-benchmarks + `JsonTypedAst` / `JsonDecoding` / `ArrayIndexing`), gain mesuré sur `AppAll` Cold Release et `b8x`.

### Phase 15.5 — Re-bootstrap complet (Stage 1 + Stage 2) et validation intégrale
- [ ] Reconstruire `tools/ffi_gen.wasm`, `bin/gopurs.js`, Stage 1 et Stage 2 `bin/gopurs-native`.
- [ ] Exécuter 100 % des suites : Go `-race` (`build-cache`, `ffi-gen`, `c1c`), `docs:check`, `test:package` (≤ 70 fichiers), `test:launcher`, `test:ffi`, `test:cache-codecs`, `compiler-ffi-bridge`, `preparation-persistent`, `test:cache*`, `test:cli`, `test:profiles`, `test:identity`, `test:runner`.
- [ ] Vérifier la parité runtime `altbak.pub` **106/106** Release (zéro régression vs baselines officielles) et `--dev`, ainsi qu'un build complet `b8x`.

### Phase 15.6 — Campagne de benchmark finale et mise à jour `altbak.pub/README.md`
- [ ] Re-mesurer `Focus on gopurs & googoo` (4 tours entrelacés, one-shot disque `GOPURS_DAEMON=0`) avec `gopurs/googoo` et `googoo/gopurs` (`Total`, `μ`, `Q₂`, `Q₄`, `G`).
- [ ] Rafraîchir la table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51) dans `altbak.pub/README.md` et `altbak.pub/docs/benchmark-results/`.
- [ ] Consigner les résultats finaux dans ce `todo.md` et nettoyer tous les répertoires temporaires `/tmp/c15-*`.

---

## Piste ultérieure (hors-scope Chantier 15 / futur Chantier 16)
- **`tcorefn` binaire (ou pipe direct) entre `iris` et `gopurs`** : éliminer l'écriture/relecture disque des 17,5 Mo de JSON `corefn.json` pour faire descendre `gopurs --dev` sous **`0.90x`** et Release autour de **`1.15x`** face à `googoo` en one-shot.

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
- [x] **Delta `prepare proof publish`** (`src/Gopurs/Driver/Prepare/{Persistent,Proof,Projection}.purs`) : overlay `ProjectionDelta` (`proofSchema = 8`, jusqu'à 8 deltas avant compaction) — `AppAll` structural `49 ms → 6–7 ms`.
- [x] **Delta `cache publish`** (`tools/build-cache/{session,store,packs,modules,overlay}.go`) : caches in-memory deep-cloned (`manifestMem`, `packIndexMem`, `dirStatMem`), `dirEvalCache`, `verifySnapshotUnchanged`, retraite inline des objets, `owners-v2.json`, `overlay-names-v1.json`, hardlink `packs/index.json`.
- [x] **Court-circuiter `FFI validation` et `Go exports`** (`tools/c1c/missing_ffi.go`, `tools/build-cache/{session,packages}.go`) : cache `ffi-valid-v1.json` (`8–9 ms → 1 ms`), pré-scan rapide et bypass snapshot.
- [x] **Alléger `module cache keys` + `module header decode`** (`src/Gopurs/BuildCache.{purs,go,js}`, `src/Gopurs/Cache/Modules.purs`, `src/Gopurs/Driver/Prepare/Persistent.purs`) : `computePreparedFingerprints` et `lookupHeaders` synchrones, `ReadSnapshotStamp` / `ReadProofEnvelopeHash` natifs.
- [x] *Validation* : `go test -race` (`build-cache`, `ffi-gen`, `c1c`), `preparation-persistent.test.mjs` (34/34), `test:cache*`.

### Phase 15.2 — Éliminer le double parsing Go (`go/parser`) dans le backend
*Cible : `-60 à -100 ms` sur `AppAll` Cold et gain direct sur les 50 libs `gopurs-*`.*
- [x] **Scanner zéro-AST `go/scanner` pour `CollectRuntimeRefs` + cache disque `runtimeIndex`** (`tools/c1c/runtime_prune.go`, `runtime_prune_test.go`) : `publish.plan+pruneRuntime` sur `AppAll` Cold `18.3 ms → 5.1 ms` avec test oracle de parité scanner vs AST.
- [x] **Validation FFI inversée à la demande + cache stage `memStagePkgSources`** (`tools/build-cache/session.go`) : 0 AST parse si aucun marqueur missing-FFI ; `FFI validation` Cold `24 ms → 11 ms`.
- [x] **Passe unique `sourceSignatureAndImports` + AST partagé `OptimizeGeneratedSource`** (`tools/build-cache/packages.go`, `tools/ffi-gen/{native_local_functions,native_callback_workers,record_shapes}.go`, `src/Gopurs/Driver/Output.purs`) : `Go exports` Cold `14 ms → 8 ms`, court-circuit `shareRecordShapes` sans `RecordDict`.
- [x] *Validation* : tests de parité `TestCollectRuntimeRefsScannerMatchesAST`, `TestRuntimeIndexDiskCacheParity`, `TestSourceSignatureAndImportsParity`, `go test -race`, `test:ffi`, `test:identity`.

### Phase 15.3 — Élagage des wrappers `Get_*` / `FuncN` morts sous `--main`, découpage des hubs `gopurs_runtime` & compaction `--dev`
*Cible : réduire le volume Go et gagner `-250 à -500 ms` sur `go build` Cold Release et `-100 à -250 ms` en `--dev`.*
- [x] **Élagage des wrappers/vars FFI purs sous `--main`** (`tools/ffi-gen/{packages,packages_fast}.go`) : ajout des constructeurs runtime purs manquants et marquage pur des ponts FFI générés (`_Gopurs_*`, `GopursRecordKeys_*`, `GopursRecordShape_*`) — `App --dev` Go LOC `10 951 → 6 411` (`-41%`).
- [x] **Découpage des hubs `gopurs_runtime`** (`runtime/runtime.go`, `src/Gopurs/Runtime/Source.{go,js,rs}`) : suppression totale de `"fmt"` (`rtItoa`), suppression de `"reflect"` et `"sort"` dans `CoerceToStruct` (`coerceRecordIntoStruct` non-générique), extraction de `unboxCompositeSlow` hors de `Unbox[T]`.
- [x] **`main/main.go` allégé sans `os` / `runtime/pprof` par défaut** (`src/Gopurs/Driver/{Config,Cache,Output}.purs`, `Driver.purs`) : opt-in `GOPURS_EMIT_PPROF=1` (activé pour `gopurs-native` lui-même dans `build-native.mjs`), éliminant ~10 packages stdlib (`runtime/pprof`, `compress/gzip`, `bufio`, etc.) de chaque binaire utilisateur (`App --dev` `go build` `1.44 s → 1.18 s`, `App` Release `1.84 s → 1.42 s`, `AppAll` Release `2.50 s → 2.12 s`).
- [x] *Validation* : `go test -race` (`runtime`, `c1c`, `ffi-gen`), `test:profiles`, `test:identity`, `test:runner`, `altbak.pub` 106/106 Release & `--dev`.

### Phase 15.4 — Accélération Cold, sérialisation async `GW2`, métadonnées zéro-alloc & `GOGC=800`
*Cible : accélérer `AppAll` Cold Release et fortement la table 51 projets (`b8x` & `gopurs-*`).*
- [x] **Pipeline `GW2` async borné + `slotSem` élargi** (`src/Gopurs/Emission.purs`, `src/Gopurs/Cache/Modules.purs`, `src/Gopurs/Driver/{Build,}.purs`) : pool borné (4 workers, file max 32) recouvrant la sérialisation `GW2` cold avec `FFI validation` / `Go packages` / `proof publish` (`module cache flush: 0 ms`, `emitMillis` `AppAll` Release `223 ms → 17 ms`).
- [x] **Correction O(N²) `SharedRecordLayout.visibleFields` + `sourceMetadataParallel` work-stealing + pré-filtre `ClosedScalar`** (`src/Gopurs/{SharedRecordLayout,SharedContainerUsage,ClosedScalar}.purs`, `src/Gopurs/Driver/Prepare.purs`) : suppression de ~60 Go de garbage sur `b8x` (`b8x --dev` `17.72 s → 11.29 s`, `b8x` Release `52.63 s → 42.95 s`).
- [x] **Politique GC native par défaut `GOGC=800`** (`bin/gopurs`, `tools/launcher.test.mjs`, `docs/cli.md`) : validé empiriquement plus rapide que `GOGC=off` sur `App`, `AppAll` (`-109 ms` Release) et `b8x` (`-302 ms` Release / `-118 ms` Dev).
- [x] *Validation* : identité binaire JS/Go 51/51, zéro régression runtime sur `altbak.pub` 106/106.

### Phase 15.5 — Re-bootstrap complet (Stage 1 + Stage 2) et validation intégrale
- [x] Reconstruit `tools/ffi_gen.wasm`, `bin/gopurs.js`, Stage 1 (`29.4 s`) et Stage 2 propre (`29.3 s`, `go build 0.5 s`, identité Stage 1/2) de `bin/gopurs-native` (`44 MiB`).
- [x] Exécuté 100 % des suites : Go `-race` (`build-cache`, `ffi-gen`, `c1c`, `runtime`), `docs:check`, `test:package` (70 fichiers), `test:launcher`, `test:ffi`, `test:cache-codecs`, `compiler-ffi-bridge`, `preparation-persistent`, `test:cache*`, `test:cli`, `test:profiles`, `test:identity`, `test:runner` (97/97).
- [x] Vérifié la parité runtime `altbak.pub` **106/106** Release (0 régression vs baselines officielles) et `--dev` (0 divergence), ainsi que les builds complets `b8x` (`Test.Main` Release & `--dev`).

### Phase 15.6 — Campagne de benchmark finale et mise à jour `altbak.pub/README.md`
- [x] Re-mesuré `Focus on gopurs & googoo` (4 tours entrelacés, one-shot disque `GOPURS_DAEMON=0`, comparaison équitable `spago.lock`).
- [x] Rafraîchi la table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51, 612 runs) dans `altbak.pub/README.md`, `altbak.pub/docs/benchmark-results/2026-12-03-gopurs-compilation-refresh.{md,json}` et régénéré tous les graphiques SVG (`altbak.pub` + `gopurs`).
- [x] Consigné les résultats finaux ci-dessous et nettoyé tous les répertoires temporaires `/tmp/c15-*`.

## Résultats finaux vérifiés (3 déc. 2026, post-Chantier 15)

### `Focus on gopurs & googoo` (4 tours entrelacés, one-shot disque `GOPURS_DAEMON=0`)

| Scénario (`fe + be + go build`) | `gopurs` Release | `gopurs --dev` (`-N -l`) | `googoo` | `gopurs/googoo` (Rel / `--dev`) |
| --- | ---: | ---: | ---: | ---: |
| `App` (14 core) — Cold | `1.86 s` (`0.15+0.29+1.42`) | `1.55 s` (`0.15+0.20+1.18`) | `1.56 s` (`0.12+1.44`) | `1.19x` / **`0.99x`** |
| `App` — Inc 1 f. (littéral) | `0.32 s` (`0.06+0.12+0.13`) | `0.28 s` (`0.06+0.11+0.11`) | `0.22 s` (`0.12+0.10`) | `1.45x` / `1.28x` |
| `App` — Inc 1 f. (export struct.) | `0.22 s` (`0.06+0.11+0.04`) | `0.20 s` (`0.06+0.10+0.04`) | `0.16 s` (`0.12+0.04`) | `1.38x` / `1.25x` |
| `AppAll` (106 total) — Cold | `3.12 s` (`0.18+0.82+2.12`) | `2.16 s` (`0.17+0.46+1.52`) | `1.92 s` (`0.26+1.67`) | `1.62x` / `1.13x` |
| `AppAll` — Inc 1 f. (littéral) | `0.39 s` (`0.10+0.14+0.15`) | `0.38 s` (`0.10+0.13+0.14`) | `0.40 s` (`0.25+0.15`) | **`0.97x`** / **`0.94x`** |
| `AppAll` — Inc 1 f. (export struct.) | `0.29 s` (`0.10+0.14+0.05`) | `0.28 s` (`0.10+0.13+0.05`) | `0.33 s` (`0.26+0.07`) | **`0.88x`** / **`0.86x`** |
| **Total (6 scénarios)** | **`6.19 s`** (`1.35x`, `μ=1.25x`, `Q₂=1.29x`, `Q₄=1.62x`, `G=1.22x`) | **`4.85 s`** (`1.06x`, `μ=1.07x`, `Q₂=1.06x`, `Q₄=1.28x`, `G=1.06x`) | **`4.59 s`** | — |

### Table cold 51 projets (corpus figé 25 oct., 51/51 identité binaire JS/Go)

| Agrégat | 2 déc. (C14) | **3 déc. (C15)** | Gain vs C14 |
| --- | ---: | ---: | ---: |
| **`b8x`** Go Release / Go `--dev` / JS Release | `52.63 s` / `17.72 s` / `211.72 s` | **`42.95 s`** / **`11.29 s`** / **`176.28 s`** | **`-18.4%`** / **`-36.3%`** / **`-16.7%`** |
| **`Total gopurs-*`** (50 libs) Go Rel / Dev / JS | `31.92 s` / `16.24 s` / `159.48 s` | **`24.68 s`** / **`12.32 s`** / **`144.08 s`** | **`-22.7%`** / **`-24.1%`** / **`-9.7%`** |
| **Total (51 projets)** Go Rel / Dev / JS | `84.55 s` / `33.97 s` / `371.20 s` | **`67.63 s`** / **`23.61 s`** / **`320.36 s`** | **`-20.0%`** / **`-30.5%`** / **`-13.7%`** |

---

## Piste ultérieure (hors-scope Chantier 15 / futur Chantier 16)
- **`tcorefn` binaire (ou pipe direct) entre `iris` et `gopurs`** : éliminer l'écriture/relecture disque des 17,5 Mo de JSON `corefn.json` pour faire descendre `gopurs --dev` sous **`0.90x`** et Release autour de **`1.15x`** face à `googoo` en one-shot.

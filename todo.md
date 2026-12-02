# Chantier 14 — Passer sous `1.3x` face à `googoo` (one-shot disque sans daemon)

> **Objectif** : faire passer `gopurs --dev` de **`1.67x` (Total) / `1.70x` (`μ`) / `1.67x` (`G`)** à **`≤ 1.30x`** face à `googoo` sur la table `altbak.pub#focus-on-gopurs--googoo-where-compilation-works-on-both-sides` (mode one-shot disque `GOPURS_DAEMON=0`, universel macOS/Linux/Windows), tout en accélérant fortement **Release** (`2.02x → ~1.40–1.50x`) et la table cold 51 projets (`b8x` + `gopurs-*`), **sans aucune régression** sur la compatibilité 100 % PureScript, l'identité binaire JS/Go, ou les performances runtime (`altbak.pub` 106/106).
>
> **Statut : TERMINÉ — objectif largement dépassé (`gopurs --dev` = `1.21x` Total, `μ = 1.23x`, `Q₂ = 1.22x`, `Q₄ = 1.46x`, `G = 1.21x` ; `gopurs` Release = `1.59x` Total, `μ = 1.44x`, `G = 1.41x` ; table 51 projets : `Total --dev` `51.99 s → 33.97 s` `-34.7%` (`0.09x /JS`), `Total Release` `103.11 s → 84.55 s` `-18.0%` (`0.23x /JS`), 51/51 identité binaire JS/Go).**

## Baseline empirique mesurée (2 déc. 2026, post-Chantier 13)

| Scénario (`fe + be + go build`) | `gopurs` Release | `gopurs --dev` (`-N -l`) | `googoo` | Ratio Rel / `--dev` (`gopurs/googoo`) |
| --- | ---: | ---: | ---: | ---: |
| `App` (14 core) — Cold | `2.84 s` (`0.17+0.73+1.97`) | `2.36 s` (`0.15+0.62+1.58`) | `1.55 s` (`0.11+1.44`) | `1.83x` / `1.52x` |
| `App` — Inc 1 f. (littéral) | `0.49 s` (`0.06+0.28+0.15`) | `0.46 s` (`0.06+0.26+0.14`) | `0.22 s` (`0.11+0.10`) | `2.25x` / `2.12x` |
| `App` — Inc 1 f. (export struct.) | `0.33 s` (`0.06+0.21+0.05`) | `0.30 s` (`0.06+0.19+0.05`) | `0.16 s` (`0.11+0.05`) | `2.08x` / `1.91x` |
| `AppAll` (106 total) — Cold | `4.61 s` (`0.18+1.76+2.69`) | `3.51 s` (`0.17+1.29+2.04`) | `1.94 s` (`0.27+1.67`) | `2.37x` / `1.81x` |
| `AppAll` — Inc 1 f. (littéral) | `0.64 s` (`0.10+0.35+0.19`) | `0.63 s` (`0.10+0.35+0.19`) | `0.42 s` (`0.27+0.15`) | `1.53x` / `1.50x` |
| `AppAll` — Inc 1 f. (export struct.) | `0.44 s` (`0.10+0.28+0.06`) | `0.45 s` (`0.10+0.28+0.06`) | `0.34 s` (`0.27+0.08`) | `1.28x` / `1.31x` |
| **Total (6 scénarios)** | **`9.35 s`** (`2.02x`, `μ=1.89x`, `Q₂=1.96x`, `Q₄=2.37x`, `G=1.85x`) | **`7.70 s`** (`1.67x`, `μ=1.70x`, `Q₂=1.66x`, `Q₄=2.12x`, `G=1.67x`) | **`4.63 s`** | — |

---

## Plan d'exécution par phases (100 % réalisé)

### Phase 14.1 — Éliminer les `fsync()` bloquants et le surcoût `cache publish` / `reads publish` / `cache close`
- [x] **Atomic-rename sans `fsync` par défaut dans `tools/build-cache`** (`store.go`, `packs.go`, `session.go`) : renommages atomiques POSIX sans `f.Sync()`/`syncDirectory()` bloquants par défaut (`cacheFsyncEnabled()`), avec opt-in explicite `GOPURS_CACHE_FSYNC=1` et barrières crash/sync préservées (`barriers_test.go`, `crash_test.go`).
- [x] **Paralléliser / compacter `reads publish` et `ffi digests write`** (`tools/build-cache/session.go`, `src/Gopurs/Driver.purs`) : publication concurrente des miroirs `reads-v1/*.json` en Go et suppression du `ModuleCache.publishReads` séquentiel redondant.
- [x] **Alléger `cache close`** (`tools/build-cache/session.go`) : suppression parallèle à 16 workers (`removeAllParallel`) + réduction drastique du staging disque (complétée par le staging en mémoire en 14.4).
- [x] *Validation* : `go test -race ./...` (`build-cache`, `ffi-gen`, `c1c`), `npm run test:cache`, mesures avant/après sur `App`/`AppAll`.

### Phase 14.2 — `lookup + freeze` en 1 passe avec `stat`-cache + `prepare projection fragments` incrémental
- [x] **Cache `stat (dev, ino, size, mtime_ns, ctime_ns) → sha256`** (`tools/build-cache/store.go`, `statcache_{darwin,linux,other}.go`, `statcache_test.go`) : `.gopurs-cache/stat-cache-v1.json` avec index secondaire `(dev, ino)` pour hardlinks zéro-lecture, garde racy-FS, bypass `GOPURS_VERIFY_HASHES=1`, et cache par utilisateur `os.TempDir()/gopurs-toolcache-v1-<uid>.json` (`go env` + digests binaires).
- [x] **Supprimer les triples lectures TAST dans `beginSessionOnMiss`** (`tools/build-cache/session.go`, `inputpack.go`) : magasin d'entrées gelées persistant content-addressed `.gopurs-cache/input-store-v1.{pack,json}` (hardlinké en cold, réutilisé en incrémental sans recopier ni re-hasher les `corefn.json` inchangés).
- [x] **Paralléliser et incrémentaliser `prepare projection fragments` / `LookupTable`** (`src/Gopurs/Cache/LookupTable.purs`, `src/Gopurs/Driver/Prepare/Persistent.purs`) : `materializeWithBase`, parallélisation de `readProjection`, `prepare source interfaces`, `publishCapsule` et du décodage de base.
- [x] *Validation* : `go test -race`, `preparation-persistent.test.mjs`, `test:cache*`.

### Phase 14.3 — Élagage Go-level exact de `gopurs_runtime` sous `--main` (`PruneRuntime`)
- [x] **Implémenter `PruneRuntime` par analyse `go/ast` exacte** (`tools/c1c/runtime_prune.go`, `tools/build-cache/session.go`) : sous `--main`, `CollectRuntimeRefs` + `PruneRuntime` calculent la fermeture transitive exacte des déclarations, méthodes de types conservés (suivi des sélecteurs exportés, méthodes d'interfaces et stdlib Go, repli `reflect`), `init()`, fichiers compagnons SIMD (`simdRefs`/`simdMethods`), et imports stdlib utilisés ; caches disque `runtime-refs-v2.json` et `runtime-pruned-v2.{json,go}`. Réduit `runtime.go` de **-72,1 %** sur `App --dev` (`13 024 → 3 635` lignes) et **-96,4 %** sur une app minimale (`325 KB → 11,6 KB`).
- [x] Garder `runtime.go` complet en mode librairie (sans `--main`) et fournir l'escape hatch `GOPURS_PRUNE_RUNTIME=0`.
- [x] Ajouter les tests unitaires Go (`tools/c1c/runtime_prune_test.go`) couvrant méthodes, interfaces, `init()`, SIMD, FFI et compilation `go build`.
- [x] *Validation* : `go test -race`, `test:ffi`, `test:profiles`, mesures `[GO BUILD SPLIT]` sur `App`/`AppAll` cold (Dev & Release).

### Phase 14.4 — Allègement `be` cold & volume Go `--dev` (`Go exports/packages`, `optimizeGeneratedSource`, `TreeShake`, `Prepare`)
- [x] **Coalescing équilibré des packages Go** (`tools/ffi-gen/packages.go`, `packages_fast.go`) : densité `96 → 384`, `moduleMod` adaptatif, isolation du module d'entrée et plafond de split (`Declarations >= 220 || currentBytes >= 100000`) : `AppAll` passe de `82 → 19` packages (`166 → 40` fichiers) et `App` de `23 → 7` packages (`16` fichiers).
- [x] **Optimiser `Go exports` + `FFI validation` + `planSession` + staging natif en mémoire** (`tools/build-cache/{contract,store,capsules,session,packs,modules,inputpack}.go`, `src/Gopurs/BuildCache.{purs,go,js,rs}`, `src/Gopurs/Cache/Modules.purs`) : `ffi-reach-v2.json` consolidé (remplace 307 fichiers), `owners-v1.json` vérifié par stat, résolution FFI parallèle dans `planSession`, `packGroups = 8`, `WriteStagedFile` en mémoire (`cache close` `AppAll Cold`: `173 ms → 12–15 ms`) et `HasDirectFrozenInputs`/`ReadFrozenInput` (`load TAST + sort`: `27 ms → 10 ms`).
- [x] **Alléger `Prepare` / `TreeShake` / `Output` en cold & `--dev`** (`src/Gopurs/Driver/{Prepare,Prepare/Proof,Prepare/Persistent,TreeShake,Output,Driver}.purs`) :
  - `pruneModulesParallel` (8 workers) + résolution lazy FFI dans `TreeShake` (`AppAll Cold`: `116 ms → 18 ms`).
  - `ModuleProof` paresseux adossé à `input-store-v1.pack` + recouvrement `proofFiber` avant `FFI validation` (`prepare source proofs` `AppAll Cold`: `109 ms → 9–10 ms`).
  - Fast path `--dev` dans `Output.purs` / `Modules.purs` (saute `optimizeGeneratedSourceImpl` / `shareRecordShapes` propres à Release ; Release 100 % inchangé).
- [x] *Validation* : `test:identity`, `test:profiles`, `test:cli`, `test:ffi`, `compiler-ffi-bridge.test.mjs`, parité sémantique complète.

### Phase 14.5 — Re-bootstrap complet (Stage 1 + Stage 2) et validation intégrale
- [x] Reconstruit `tools/ffi_gen.wasm` (`npm run build:ffi`), `bin/gopurs.js` (`npm run build`, 0 warning / 0 error), Stage 1 et Stage 2 `bin/gopurs-native` (`generate-go` 41,3 s, `go build` 13,2 s).
- [x] Exécuté 100 % des suites : Go `-race` (`tools/build-cache`, `tools/ffi-gen`, `tools/c1c`), `docs:check`, `test:package` (70/70 fichiers), `test:launcher` (9/9), `test:ffi`, `test:cache-codecs`, `compiler-ffi-bridge.test.mjs`, `preparation-persistent.test.mjs` (32/32), `test:cache` (6/6), `test:cache-driver` (4/4), `test:cache-sources` (4/4), `test:cache-context`, `test:cli`, `test:profiles`, `test:identity`, `test:runner` (97/97).
- [x] Vérifié la parité runtime `altbak.pub` **106/106** Release (`Core(14) = 1.65 ms`, `Total(103) = 6.54 ms`, zéro régression vs baselines) et `App --dev` (14/14).

### Phase 14.6 — Campagne de benchmark finale et mise à jour `altbak.pub/README.md`
- [x] Re-mesuré la table `Focus on gopurs & googoo` (4 tours entrelacés, one-shot disque `GOPURS_DAEMON=0`) avec `gopurs/googoo` et `googoo/gopurs` (`Total`, `μ`, `Q₂`, `Q₄`, `G`).
- [x] Rafraîchi la table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51) dans `altbak.pub/README.md` et `altbak.pub/docs/benchmark-results/2026-12-02-gopurs-compilation-refresh.{md,json}`.
- [x] Consigné les résultats finaux ci-dessous et nettoyé tous les répertoires temporaires `/tmp/c14-*` et `/tmp/altbak-e2e-go-bench`.

---

## Résultats finaux mesurés (2 déc. 2026, post-Chantier 14)

### 1. End-to-end `Focus on gopurs & googoo` (`altbak.pub`, `GOPURS_DAEMON=0`, 4 tours entrelacés)

| Scénario (`fe + be + go build`) | `gopurs` Release | `gopurs --dev` (`-N -l`) | `googoo` | `gopurs/googoo` (Rel / `--dev`) | Avant → Après (`--dev`) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `App` (14 core) — Cold | `2.43 s` (`0.17+0.42+1.84`) | `1.87 s` (`0.16+0.27+1.44`) | `1.63 s` (`0.12+1.51`) | `1.49x` / **`1.14x`** | `1.52x → 1.14x` |
| `App` — Inc 1 f. (littéral) | `0.37 s` (`0.07+0.15+0.15`) | `0.33 s` (`0.07+0.13+0.14`) | `0.23 s` (`0.12+0.11`) | `1.64x` / **`1.46x`** | `2.12x → 1.46x` |
| `App` — Inc 1 f. (export struct.) | `0.26 s` (`0.07+0.14+0.05`) | `0.24 s` (`0.07+0.12+0.05`) | `0.16 s` (`0.12+0.05`) | `1.59x` / **`1.45x`** | `1.91x → 1.45x` |
| `AppAll` (106 total) — Cold | `3.84 s` (`0.18+1.16+2.50`) | `2.68 s` (`0.19+0.65+1.84`) | `2.06 s` (`0.30+1.76`) | `1.87x` / **`1.30x`** | `1.81x → 1.30x` |
| `AppAll` — Inc 1 f. (littéral) | `0.47 s` (`0.10+0.19+0.18`) | `0.45 s` (`0.11+0.17+0.17`) | `0.43 s` (`0.28+0.16`) | `1.09x` / **`1.04x`** | `1.50x → 1.04x` |
| `AppAll` — Inc 1 f. (export struct.) | `0.35 s` (`0.11+0.19+0.05`) | `0.34 s` (`0.11+0.18+0.05`) | `0.34 s` (`0.27+0.07`) | **`1.00x`** / **`0.98x`** | `1.31x → 0.98x` |
| **Total (6 scénarios)** | **`7.73 s`** (`1.59x`) | **`5.90 s`** (**`1.21x`**) | **`4.86 s`** | `μ=1.44x / 1.23x`, `Q₂=1.54x / 1.22x`, `Q₄=1.87x / 1.46x`, `G=1.41x / 1.21x` | `1.67x → 1.21x` (`μ`: `1.70x → 1.23x`, `G`: `1.67x → 1.21x`) |

### 2. Table cold 51 projets (`b8x` + 50 `gopurs-*`, identité binaire JS/Go 51/51)

| Agrégat | JS Release | Go Release | Go `--dev` | Rust Release (est.) | Delta Go Rel / `--dev` vs post-C13 |
| --- | ---: | ---: | ---: | ---: | ---: |
| **b8x** (2 707 modules) | `211.72 s` | `52.63 s` (`0.25x`) | `17.72 s` (`0.08x`) | `35.69 s` (`0.17x`) | `-7.4%` / `-17.3%` |
| **Total `gopurs-*`** (50 libs) | `159.48 s` | `31.92 s` (`0.20x`, `μ=0.16x`, `G=0.15x`) | `16.24 s` (`0.10x`, `μ=0.10x`, `G=0.10x`) | `25.46 s` (`0.16x`) | **`-31.0%`** / **`-46.9%`** |
| **Total (51 projets)** | `371.20 s` | `84.55 s` (`0.23x`, `μ=0.16x`, `G=0.15x`) | `33.97 s` (`0.09x`, `μ=0.10x`, `G=0.10x`) | `61.15 s` (`0.16x`) | **`-18.0%`** / **`-34.7%`** |

# Plan d'optimisation `gopurs` — Passage sous `iris → JS` (`9.80 s`) — **OBJECTIF ATTEINT (`9.39 s`)**

Baseline officielle de départ ([`2026-12-04-gopurs-dev-perf-p2.json`](../../altbak.pub/docs/benchmark-results/2026-12-04-gopurs-dev-perf-p2.json), `1 warmup + 5 mesures`, `GOPURS_DAEMON=0`, `GOCACHE` vide à chaque Cold) :
- **`b8x --dev` (2 711 modules, `Test.Main`, 287/287 PASS)** : **`10.64 s`** (`Cold 7.71 + Lit 1.06 + Str 0.67 + Shd 1.19`) — écart vs `PS → JS, iris` (`9.80 s`) : **`+0.84 s`**.
- **`b8x` Release** : **`28.55 s`** (`23.33 + 1.49 + 0.89 + 2.84`).
- **`App + AppAll --dev`** : **`3.78 s`** vs Rust `googoo` (`4.73 s`, `0.80×`).
- **`PS → IR, mu` (`b8x`, 4 scénarios)** : **`4.14 s`** ; standalone 5 scénarios : **`4.50 s`**.

Résultat officiel certifié ([`2026-12-04-gopurs-dev-perf-p3b.json`](../../altbak.pub/docs/benchmark-results/2026-12-04-gopurs-dev-perf-p3b.json), `1 warmup + 5 mesures`, `GOPURS_DAEMON=0`, `GOCACHE` vide à chaque Cold) :
- **`b8x --dev` (2 711 modules, `Test.Main`, 287/287 PASS)** : **`9.39 s`** (`Cold 7.22 [2.18 + 2.40 + 2.64] + Lit 0.84 + Str 0.39 + Shd 0.93`) — **`-1.25 s` vs P8 (`-11.7 %`)** et **`-0.41 s` SOUS `PS → JS, iris` (`9.80 s`, `0.96×` d'`iris`, `0.19×` de `purs JS`)**.
- **`b8x` Release** : **`28.17 s`** (`23.56 + 1.36 + 0.53 + 2.72`) — **`-0.38 s` vs P8**.
- **`App + AppAll --dev`** : **`3.84 s`** (`0.81×` vs Rust `googoo` `4.73 s`, plus rapide sur 6/6 scénarios) ; Release : **`4.89 s`** (`1.03×`).
- **`PS → IR, mu`** : standalone 5 scénarios **`4.52 s`**, `b8x` 4 scénarios **`4.16 s`**.

---

## Phase 3A — Gains propres (TERMINÉ)

- [x] **3A.1 — Skip sain de `go build` quand 0 `.go` n'a changé (`inc_str`)** : stamp `go-build-stamp-v1.json` sur digest des sorties + `go.mod`/`go.sum` + profil + taille/mtime du binaire cible (`inc_str`: `0.67 s → 0.39 s` `--dev`, `0.89 s → 0.53 s` Release).
- [x] **3A.2 — Allègement `cache publish` / `cache close` & contention I/O sur le tail `go build`** : delta-publish, parallélisation `removeAllParallel`, ordonnancement non-contentieux avec `go build` (`-p=<P-cores>` Apple Silicon).
- [x] **3A.3 — Réduction du coût fixe incrémental** : fast-path `mu` Inc + `StartGoDepsPrewarm` amélioré (`+fmt/io/os/time`, `-p=8` sur petits projets).

---

## Phase 3B — Profilage empirique & exécution des 3 leviers (TERMINÉ)

### Levier 1 — Granularité Go & Linker `--dev` (`go build` Cold `2.91 s → 2.64 s`, Lit `0.49 → 0.42 s`, Shd `0.56 → 0.51 s`)
- [x] **Sonde empirique `/tmp` (`317 → 2` packages)** : démontre que regrouper grossièrement (`35` ou `2` packages, `mid=0`) **dégrade** le total (`+470` à `+857 ms` sur `inc_shd` à cause de la recompilation `cmd/go` de tous les importeurs directs profondeur 1). En revanche, `mid1-150KB` (`283` packages, suppression des coupes hash aléatoires sur `len(uniqueModules) > 320` en préservant l'isolation `midShared 4..12` et des entrées) améliore Cold (`-201 ms`), Lit (`-30 ms`) et Shd (`-18 ms`).
- [x] **Implémenté** : `mid1-150KB` dans `tools/ffi-gen/packages.go` + `-ldflags="-s -w"` en `--dev` dans `MuHost.go` (traces de panic Go vérifiées 100 % préservées via `.gopclntab`) + reconstruction `tools/ffi_gen.wasm`.

### Levier 2 — PBO `Dev` & émission incrémentale (`Lit 1.06 → 0.84 s`, `Shd 1.19 → 0.93 s`)
- [x] **Profilage CPU/mémoire `gopurs --dev` Cold** : expose `CodeGen.workerInputs` (#1 fonction user flat, appelée **3×** par module en `--dev` et sans déduplication `(owner, name)`), la traversée `withDagEmitter` + `CodeGen.workerOwners` sur 1 291 modules `headerSafe` déjà prouvés réutilisables en incrémental, et `optimize` (`eval`/`quote`) sur les bindings triviaux déjà normaux.
- [x] **Implémenté** :
  - Déduplication `(owner, name)` dans `Gopurs.CodeGen.workerInputs` + réutilisation directe (`3× → 1×` `workerInputs`, `2× → 1×` `globalTypeDemands`) en `devMode` dans `Gopurs.Cache.Modules`.
  - Fast-path `tryReuseHeaderSafeFast` dans `Gopurs.Cache.Modules` / `Gopurs.Driver.Build` court-circuitant `CodeGen.workerOwners` et `withDagEmitter` pour tous les modules `headerSafe` réutilisés.
  - Fast-path `isTrivialNormalDev` dans `purescript-backend-optimizer/src/PureScript/Backend/Optimizer/Convert.purs` (`CtorDef`, littéraux scalaires, identités et accesseurs de méthode triviaux).

### Levier 3 — Allocations `mu` & `BorrowStringArray` (`fe` Cold `2.41 s → 2.18 s`)
- [x] **Profilage `MU_CPUPROF` + `MU_MEMPROF`** : révèle `26.15 Go` d'allocations sur `b8x` causant ~70 % du temps CPU en contention `madvise` / `mheap.lock` / GC, avec `UnboxStringArray` (`1.14 Go`), 7 boucles `Array.snoc` `O(N²)` (`1.38 Go`), `NewPtrMemo` (`379 Mo`), `annotateUsageDecls` immédiatement annulé par `invalidateSourceUsageModule` en mode mémoire `gopurs`, et `Mu.CoreFn.Optimize` / `Mu.Type.Types`.
- [x] **Implémenté** :
  - `BorrowStringArray` / `BorrowFloatArray` zéro-copie dans `Gopurs.GoConversions`, `CallArguments`, `TypedExprs`, `FoldableOps`, `ArrayOps` (en conservant la copie défensive dans `FfiBridge.Values`).
  - `skipSourceUsage` dans `mu` (`Mu.Api`/`Driver`/`Check`/`Optimize`, `false` par défaut pour préserver `55/55 corefn.json`) + court-circuit de `invalidateSourceUsageModule` dans `Gopurs.Driver.Prepare` / `Persistent`.
  - Remplacement des boucles `Array.snoc` par `Mu.Pure.ChunkBuf` dans `Parser`, `Desugar`, `Optimize`, `Usage`, `Check`, `Types` ; `PtrMemo` inline-4 + map lazy `cap=8` ; fast-paths 0/1/2 éléments + `ChunkBuf` dans `applySubstNonEmpty` / `substRigidNonEmpty` ; skip top-level `hasSyntheticAppExpr` + `markAllPlural` / `mergePlurality` zéro-alloc dans `Mu.CoreFn.Optimize` (sortie 100 % bit-à-bit identique).

---

## Certification & Publication (TERMINÉ)

- [x] Point fixe self-hosted 2 étapes (`tools/bootstrap-selfhosted.sh --install`, `0 byte diff`, `0 corefn.json`).
- [x] `tools/ffi_gen.wasm` (`npm run build:ffi`), `bin/gopurs.js` (`npm run build`, `0 warnings/0 errors`, `spago.lock` intact), `tools/build-cache` (`go test -race ./...`), `tools/c1c`, `tools/ffi-gen`.
- [x] Invariant permanent `mu` (`make clean && make build && scripts/test.sh && scripts/bootstrap.sh` : `34/34` PASS, `55/55 corefn.json` identiques bit-à-bit).
- [x] Suites Node `gopurs` (`67/67` PASS : `12/12` profiles, `9/9` launcher, `46/46` CLI/cache/packages).
- [x] `b8x` sous `PATH` strict sans `purs`/`iris`/`spago`/`node` : autonome 2 710 modules sans `--main` (`0 corefn.json`), `Test.Main` `287/287` PASS (`--dev` & Release) + sûreté du skip `go build` + tests FFI Go `-race` + `b8x/bin/tests` `32/32` PASS.
- [x] Archive officielle [`2026-12-04-gopurs-dev-perf-p3b.json`](../../altbak.pub/docs/benchmark-results/2026-12-04-gopurs-dev-perf-p3b.json) + mise à jour `altbak.pub` (`README.md` + 110 SVG) et `gopurs` (`tools/gen-readme-charts.mjs` + 14 SVG, `npm run docs:check` PASS).

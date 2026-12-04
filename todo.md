# Plan d'optimisation `gopurs` — Passage sous `iris → JS` (`9.80 s`) puis cap `7–8 s`

Baseline officielle de départ ([`2026-12-04-gopurs-dev-perf-p2.json`](../../altbak.pub/docs/benchmark-results/2026-12-04-gopurs-dev-perf-p2.json), `1 warmup + 5 mesures`, `GOPURS_DAEMON=0`, `GOCACHE` vide à chaque Cold) :
- **`b8x --dev` (2 711 modules, `Test.Main`, 287/287 PASS)** : **`10.64 s`** (`Cold 7.71 + Lit 1.06 + Str 0.67 + Shd 1.19`) — écart vs `PS → JS, iris` (`9.80 s`) : **`+0.84 s`**.
- **`b8x` Release** : **`28.55 s`** (`23.33 + 1.49 + 0.89 + 2.84`).
- **`App + AppAll --dev`** : **`3.78 s`** vs Rust `googoo` (`4.73 s`, `0.80×`).
- **`PS → IR, mu` (`b8x`, 4 scénarios)** : **`4.14 s`** ; standalone 5 scénarios : **`4.50 s`**.

---

## Phase 3A — Gains propres (EN COURS — objectif : `< 9.80 s` sur `b8x --dev`, sous `iris → JS`)

- [x] **3A.1 — Skip sain de `go build` quand 0 `.go` n'a changé (`inc_str`, cible `-0.17 s`)** :
  - Lors d'un `--build -o <bin>`, calculer un stamp léger des sorties Go publiées (`go-packages` / `main.go` + `go.mod` + flags `--dev`/Release + chemin/taille/mtime du binaire cible).
  - Si `emitted == 0` / plan Go inchangé et le binaire `-o <bin>` correspond déjà au stamp exact, sauter l'invocation `go build` (100 % sain : toute modification d'un `.go`, de `go.mod`, de `runtime.go`, du profil ou suppression/altération du binaire relance `go build`).
- [x] **3A.2 — Alléger `cache publish` (`287 ms` Cold + `3 × 70 ms` Inc) & supprimer la contention I/O sur le tail `go build` (`2.91 s` → `~2.55 s`)** :
  - Profiler `tools/build-cache` sur `publish` Cold & Inc (`current.json`, `owners-v2.json`, copies/renames, staging `reads-v1`, `go-packages`).
  - Éliminer les réécritures globales inutiles sur les incrémentaux 1-module (delta-publish / réutilisation d'objets/index inchangés).
  - Éviter que `cache close` (`246 ms`) et `prev-sources.pack` ne ralentissent `go build` en Cold (`2.91 s` vs `2.55 s` seul) : ordonnancement/allègement des écritures et suppressions de staging.
- [x] **3A.3 — Réduire le coût fixe incrémental (`mu` Inc + `compact preparation probe` + `inc_shared` + `Go exports`)** :
  - Profiler précisément les `~130 ms` de `mu` Inc (`b8x`), les `~50–77 ms` de `compact preparation probe`, les `~30 ms` de `Go exports` et les `~186 ms` de `inc_shared` PBO/coordination.
  - Optimiser le scan incrémental de `mu` (ex. éviter le re-stat/re-lecture coûteuse des packages `.spago/` inchangés ou paralléliser/court-circuiter les lectures inutiles) et le chemin rapide `inc_shared` (105 lecteurs aval d'un module opaque).
- [ ] **3A.4 — Certification complète & publication** :
  - [x] Point fixe self-hosted 2 étapes (`tools/bootstrap-selfhosted.sh --install`, 0 byte diff, 0 `corefn.json`) + `bin/gopurs.js` (`npm run build`, 0 warnings/errors, `spago.lock` intact) + `tools/build-cache` (`go test -race ./...` + `c1c` + `ffi-gen`).
  - [x] Invariant permanent `mu` (`make clean && make build && scripts/test.sh && scripts/bootstrap.sh`, 34/34 PASS, 55/55 `corefn.json` identiques).
  - [x] `b8x` autonome sans `--main` (2 710 modules, 0 `corefn.json`) + `Test.Main` 287/287 PASS (`--dev` & Release sous `PATH` strict sans `purs`/`iris`/`spago`/`node`) + skip `go build` vérifié sain + `b8x` unit tests 32/32 PASS + suites Node `gopurs` (67/67 PASS).
  - [ ] Campagne officielle `1 warmup + 5 mesures` sur machine au calme (`GOPURS_DAEMON=0`, hors charge bureautique/vidéo) + mise à jour `altbak.pub` (`README.md` + 110 SVG + archive JSON) et `gopurs` (`tools/gen-readme-charts.mjs` + 14 SVG + `README.md`, `npm run docs:check` PASS). *(A/B apparié P8 vs P3A mesuré : `10.68 s → 9.68 s` / `-1.00 s` ; mesure ponctuelle au calme : **`9.53 s`** sur `b8x --dev`, sous `iris → JS` `9.80 s`.)*

---

## Phase 3B — Les 3 gros leviers massifs (PLANIFIÉ — NE PAS EXÉCUTER TOUT DE SUITE — cible `~7.0–8.0 s` sur `b8x --dev`)

> **Règle empirique** : chaque levier démarre par une sonde isolée de < 5 min dans `/tmp` avant toute modification durable.

### Levier 1 — Granularité des packages Go en `--dev` (`319` → `~40–60` packages + isolation overlay) (`-0.8 à -1.3 s`)
- **Constat mesuré** : sur `b8x --dev`, `go tool compile` ne consomme que `6.32 s` CPU cumulé (`~0.8 s` sur 14 cœurs) et `link` `0.21 s`, mais `go build` prend `2.55–2.91 s` Cold (et `178–250 ms` de scan driver sur chaque incrémental) à cause de la fragmentation en `319` packages Go (`~30 KB`/pkg en moyenne).
- **Plan** :
  - [ ] Sonde empirique `/tmp` : mesurer `go build` Cold + `inc_lit` + `inc_shd` sur `b8x` en regroupant les 319 packages en ~60, ~32 et ~16 packages (avec isolation overlay du module modifié).
  - [ ] Introduire une politique de groupage dédiée `--dev` dans `tools/ffi-gen/packages.go` / `tools/build-cache/packages.go` (sans dégrader `inc_lit` ni `inc_shd`, tout en conservant le contrat overlay/tests).
  - [ ] Reconstruire `tools/ffi_gen.wasm`, valider les suites `ffi-gen`, `build-cache -race` et `driver-packages`.

### Levier 2 — PBO ultra-léger / court-circuit `Dev` (`optimize + emit` `1.70 s` → `< 1.0 s`) (`-0.6 à -0.9 s`)
- **Constat mesuré** : en `--dev`, `PBO` consomme encore `7.6 s` CPU (`1.50 s` wall Cold) sur 1 292 modules alors que seul le lowering propre (TCO, intrinsèques/opérateurs primitifs, linéarité `dev-loop-state`) est requis.
- **Plan** :
  - [ ] Profiler `PBO` en `--dev` Cold (`cpu.prof` + `alloc.prof`) pour isoler les passes réellement utiles vs superflues.
  - [ ] Ajouter un chemin court dans `purescript-backend-optimizer` (`OptimizationProfile = Dev`) évitant l'évaluation symbolique complète et la reconstruction d'AST sur les bindings non-récursifs simples, tout en préservant TCO, dictionnaires intrinsèques, `dev-loop-state` linéaire et parité 287/287.
  - [ ] Alléger le format / volume des 7 752 fichiers GW2 écrits en Cold `--dev` (ex. pack binaire unique par session au lieu de 6 fichiers par module).

### Levier 3 — Accélération structurelle `mu` (`1.81 s` → `~1.0–1.2 s` Cold ; `PS → IR, mu` → `~3.0 s`) (`-0.6 à -0.9 s`)
- **Constat mesuré** : `mu` atteint `1.81 s` Cold sur `b8x` (1 292 modules atteignables) et `3.50 s` en standalone (2 710 modules + `corefn.json`), toujours limité par les structures persistantes chaudes (`Map Int Type` dans `Unify`/`Check`/`Zonk` et allocations de closures/environnements).
- **Plan** :
  - [ ] Profiler `mu` Cold post-P8 (`cpu.prof` + `alloc.prof`) pour classer les hotspots exacts restants (`Unify`, `Entailment`, `Check`, `Zonk`, `Parser`).
  - [ ] Introduire un stockage mutable local de métavariables/substitutions (slice `[]Type` avec rollback léger via `MuPerfOps` + repli pur 100 % identique dans `Mu.Pure` pour l'invariant `bootstrap/lib`).
  - [ ] Optimiser les parcours chauds de `Entailment` / `Zonk` et valider l'invariant permanent `mu` (`34/34 PASS`, `55/55 corefn.json` bit-for-bit identiques).

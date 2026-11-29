# Plan — Phase 8 : Performance Applicative (`Application`, `Extended`, `Comptime`) & Graduation Stable

> **Objectif** : Mettre à jour les benchmarks applicatifs avec `gopurs-native` Phase 7 (en complétant `Application` avec un scénario représentatif `gopurs` self-hosted tout en conservant les tables `Compilation times`), profiler au `pprof` les vrais goulots sur de grosses bases PureScript (`CST`, `tidy`, `b8x`, `Extended`, `gopurs` self-hosted), extraire quelques tests diagnostiques ciblés pour les angles morts prouvés, appliquer des passes 100 % généralistes, et graduer **Application** & **Extended** en **Stable** (zéro régression sur les 79/79 Stable Core + Lib).

---

## Chantier 8.1 — Remesure complète (baseline Phase 7) & mise à jour `README.md`
- [ ] **8.1.1 — Table Application** : recompiler et remesurer `CST` (corpus + fixture), `tidy` (1× + 10× via `gopurs-tidy`), `b8x` (287 tests) avec `gopurs-native` Phase 7, et compléter la table `Application` avec un scénario représentatif `gopurs` self-hosted (ex. compilation de `gopurs-aff` ou `b8x` en JS vs Go) tout en gardant les tables `Compilation times` dédiées.
- [ ] **8.1.2 — Table Extended** : remesurer `File I/O`, `STArray Operations`, `String Operations`, `Aff Operations`, `Parallelism` (`./bin/run --x`).
- [ ] **8.1.3 — Tables Compilation times (`... to Go`) & Rewrite** : remesurer `gopurs-native` (`bin/benchmark/compilation-refresh/`) et `sfpurs-expression-language` (Rewrite).
- [ ] **8.1.4 — Publier la baseline Phase 7** dans `altbak.pub/README.md` (état réel après Phases 6 & 7 avant toute nouvelle optimisation).

## Chantier 8.2 — Profilage empirique `pprof` (CPU + heap/allocs) multi-applications
- [ ] **8.2.1 — Profiler `CST` (corpus) & `tidy` (10×)** : CPU + `alloc_space`/`alloc_objects` + `-gcflags="-m=2"`.
- [ ] **8.2.2 — Profiler `b8x` (suite de tests) & `Extended / String Operations` (+ `Aff Operations`)**.
- [ ] **8.2.3 — Profiler `gopurs-native` lui-même** (compilation d'une grosse lib comme `gopurs-yoga-json` ou `b8x`) — comparaison directe vs `purust` (`0.41x` → cible `≤ 0.32x /JS`).
- [ ] **8.2.4 — Synthèse des hotspots communs** : hiérarchiser les leviers généralistes par impact mesuré (sans spéculation).

## Chantier 8.3 — Benchmarks diagnostiques ciblés (miroir des hotspots `pprof`)
- [ ] **8.3.1 — Ajouter 3 à 5 tests individuels ciblés** uniquement pour les patterns absents des 79 cas et prouvés chauds par `pprof` (candidats probables : parseur combinator / `StateT` avec backtracking, arbre ADT riche/polymorphe, HOF & records inter-fonctions non-TCO, pretty-printer / string building multi-passes), avec oracles exacts et références C/JS.

## Chantier 8.4 — Passes généralistes compilateur & runtime (guidées par `pprof`)
*(Chantiers exacts priorisés selon les résultats de 8.2 ; pistes principales anticipées)*
- [ ] **8.4.1 — Densité mémoire des ADT récursifs / multi-constructeurs** : réduire le surcoût de `Value` (24 o) et des allocations feuilles sur de gros arbres (pointeurs typés / unboxing des champs scalaires & constructeurs à 1 champ).
- [ ] **8.4.2 — Budget d'inlining Go (`≤ 80`) & suppression des wrappers superflus** : sortir `panic("Failed pattern match")` en helper `//go:noinline`, passer directement `Call_*` à `FuncN` quand la signature correspond, alléger les petits workers chauds.
- [ ] **8.4.3 — Closures, parseurs combinators & appels indirects inter-fonctions** : unboxing/spécialisation des HOF, `StateT`/continuations et passages de records inter-fonctions non-TCO.
- [ ] **8.4.4 — Strings / `Aff` / Runtime** : corriger les goulots remontés sur `Extended / String Operations` (`2.09x /JS`), `Aff Operations`, et le lexer/formatter de `CST`/`tidy`.

## Chantier 8.5 — Vérification complète, campagnes finales & graduation **Stable**
- [ ] **8.5.1 — Non-régression complète** : toutes suites `gopurs` (`runtime -race`, `GOARCH=amd64`, bibliothèques `gopurs-*`, bootstrap `build:native`, `test:{identity,ffi,cli,profiles,cache}`) + vérification zéro régression sur les **79/79 Stable** Core + Lib.
- [ ] **8.5.2 — Campagnes finales isolées** (cooldown thermique, protocoles officiels `altbak.pub`) sur **Application**, **Extended**, et **Compilation times (`... to Go`)**.
- [ ] **8.5.3 — Publication & graduation Stable** dans `altbak.pub/README.md` (`Application` et `Extended` → **Stable**, ratios `< 1.0x /JS`, audit des tables et suites `altbak.pub/test/benchmark-*.py` PASS).

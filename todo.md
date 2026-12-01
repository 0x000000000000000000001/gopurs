# Chantier 11 — Frontend Rust `purescript-iris` → TAST (`corefn.json`)

## Objectif & Architecture cible

Remplacer la 1re brique du pipeline de compilation (le fork Haskell `htdocs/purescript`, lent) par un fork Rust minimal et rebasable de `purescript-iris`, **sans toucher au reste de la chaîne** :

```text
Avant :  purs (Haskell, htdocs/purescript)  ──▶ corefn.json (TAST) ──▶ gopurs-native (Go + PBO) ──▶ Go
Après :  iris (Rust, htdocs/purescript-iris) ──▶ corefn.json (TAST) ──▶ gopurs-native (Go + PBO) ──▶ Go
```

Ce découplage profite directement à tous les backends consommateurs du TAST (`gopurs`, `phpurs`, `javapurs`, `purust`, `sharpurs`), évite le piège historique des backends forkés dans le compilateur, et s'appuie sur le fait déjà mesuré que la frontière `corefn.json` ne coûte que ~422 ms sur `b8x` (2 711 modules).

### Remotes & règle de maintenance du fork
- Dépôt local : `/Users/0x1/Documents/htdocs/purescript-iris`
- `origin` : `https://github.com/0x000000000000000000001/purescript-iris`
- `upstream` : `https://github.com/PureFunctor/purescript-iris`
- **Isolation maximale (rebasable)** : tout l'émetteur TAST vit dans un nouveau crate additif `compiler-backend/tcorefn` (+ un câblage CLI minimal dans `compiler-executable/`). Zéro couplage au backend JS (`compiler-backend/javascript`) ni à son abaissement (`compiler-backend/functional`), même si `compiler-backend/functional/src/convert/evidence.rs` sert de référence de lecture pour la résolution d'évidence d'Iris.

### Contrat normatif de référence (`htdocs/purescript`)
Les deux spécifications officielles du fork Haskell font foi :
- [CORE_FN_TYPES.md](file:///Users/0x1/Documents/htdocs/purescript/CORE_FN_TYPES.md) — `typeTable`, 17 `CoreFnType`, `TypeApp`, `dataDecls`, `classDecls`, `foreignAnnotations`, `PSString` UTF-16.
- [CORE_FN_USAGE.md](file:///Users/0x1/Documents/htdocs/purescript/CORE_FN_USAGE.md) — `bindingUsage` / `variableUse`, `lastLocalUse`, invariants vérifiés par `validateSourceUsageModule`.
- Implémentation Haskell de référence : `htdocs/purescript/src/Language/PureScript/CoreFn/{Ann,Binders,CSE,Desugar,Expr,Laziness,Meta,Module,Optimizer,ToJSON,Usage,Usage/Analysis}.hs` (~3 522 lignes au total).
- Décodeurs consommateurs : `htdocs/purescript-backend-optimizer/src/PureScript/Backend/Optimizer/CoreFn/{Json.purs,Json.go,Usage.purs,Usage.go}`.

### Critères de succès (double exigence)
1. **Parité de contrat & sémantique** : chaque `corefn.json` produit par `iris` passe sans modification `decodeModule` (JS + Go) et `validateSourceUsageModule`, et produit 100 % des oracles attendus.
2. **Parité d'optimisation PBO + `gopurs`** : les performances Go sur `altbak.pub` à partir du TAST `iris` doivent égaler la baseline officielle `altbak.pub/README.md` (produite depuis `htdocs/purescript`), preuve que PBO optimise aussi agressivement la forme CoreFn émise par `iris`.

---

## Phase 11.1 — Setup du fork, baseline & audit empirique frontend

- [ ] Cloner `https://github.com/0x000000000000000000001/purescript-iris` dans `/Users/0x1/Documents/htdocs/purescript-iris`.
- [ ] Ajouter le remote `upstream` sur `https://github.com/PureFunctor/purescript-iris` et vérifier `git fetch upstream` + branche de travail.
- [ ] Valider la baseline upstream : `cargo build --release` et `cargo test`.
- [ ] **Test empirique précoce du typechecker Iris (avant d'écrire l'émetteur)** :
  - Lancer le check frontend d'Iris sur `htdocs/purescript/tests/purs/tast/TastCoverage.purs` et `TypedApplyTCO.purs`.
  - Tester le check frontend d'Iris sur les 3 corpus cibles (`altbak.pub` 411 modules, `gopurs` 586 modules, `b8x` 2 711 modules) pour lister dès J1 les éventuels écarts/bugs frontend d'Iris (typechecker, `spago`, re-exports, `Prim.Row`/`Coercible`, syntaxe).
- [ ] Cartographier les structures exactes exposées par `compiler-frontend/{checking,lowering,resolving,indexing,syntax}` (`checking::core`, `checking::evidence`, `checking::tree`, `checking::interners`, `checking::context`).
- [ ] Créer un outil léger de diff structurel `diff-tast` (dans `tools/` ou `scratch/`) qui compare deux `corefn.json` (`purs` vs `iris`) en résolvant les indices `typeTable` (locaux et instables) et en normalisant les `bindingId` locaux, pour valider chaque étape en cycles courts (< 5 s).

---

## Phase 11.2 — Crate `compiler-backend/tcorefn` : IR CoreFn Rust & sérialisation JSON exacte

- [ ] Créer le crate additif `compiler-backend/tcorefn` et l'enregistrer dans le `Cargo.toml` du workspace.
- [ ] Modéliser l'IR CoreFn + TAST en Rust (`ast.rs`, `types.rs`, `usage.rs`, `meta.rs`) aligné 1-pour-1 sur `CoreFn/{Module,Expr,Binders,Ann,Meta}.hs` :
  - Top-level `Module` : `sourceSpan`, `moduleName` (tableau de segments), `modulePath`, `imports`, `exports`, `reExports` (map `ModuleName -> [Ident]`), `foreign`, `foreignAnnotations`, `decls`, `dataDecls`, `classDecls`, `builtWith`, `comments` (`LineComment` / `BlockComment`, requis pour les directives `@inline` de PBO), `typeTable`.
  - Les 17 variantes `CoreFnType` : `Int`, `Number`, `String`, `Boolean`, `Char`, `Unit`, `Any`, `TypeLevelString`, `Array`, `TypeVar`, `Adt {fqn, args}`, `TypeApp {constructor, args}`, `Func {args, ret}`, `Row {fields: [{label, type}], tail}`, `Record {row}`, `ForAll {vars, body}`, `ConstrainedType {constraints: [{fqn, args}], body}`.
  - `Ann` : `sourceSpan`, `type` (`tid | null`), `meta` (`IsConstructor {constructorType: ProductType|SumType, identifiers}`, `IsNewtype`, `IsTypeClassConstructor`, `IsForeign`, `IsWhere`, `IsSyntheticApp`), `bindingUsage`, `variableUse`.
  - `DataDecl` avec alias de compatibilité (`name`/`typeName`, `vars`/`typeVars`, `constructors[].{name, constructorName, fields, fieldTypes}`) et `ClassDecl` (`name`, `vars`, `superclasses`, `methods`).
  - `Constructor` (`typeName`, `name`, `constructorName`, `fields`) et `ConstructorBinder` (`typeName`, `name`, `constructorName`, `binders`).
- [ ] Implémenter `to_json.rs` avec :
  - `TypeTable` interné, dédupliqué, et **strictement déterministe** (clés/tables stables entre deux builds pour préserver les hash du `build-cache` de `gopurs`).
  - Encodage `PSString` exact (UTF-8 JSON standard, ou tableau d'entiers UTF-16 pour les lone surrogates).
  - Encodage exact des littéraux numériques (`IntLiteral` 32-bit signé y compris `-2147483648`, `NumberLiteral`), `CharLiteral`, `BooleanLiteral`, `ArrayLiteral`, `ObjectLiteral` (tableau de paires `[label, val]`).
- [ ] **Vérification empirique** : tests unitaires Rust sérialisant des modules couvrant les 17 `CoreFnType`, tous les nœuds `Expr`/`Binder`/`Meta`/`Usage`, puis round-trip validé directement par `decodeModule` de PBO (JS + Go) et `FromJSON.hs`.

---

## Phase 11.3 — Conversion `checking` → CoreFn + TAST (`simplifyType`, déclarations, expressions, `Evidence`, `TypeApp`)

- [ ] **Traduction des types (`simplify_type.rs`)** depuis `checking::core` → `CoreFnType` :
  - Primitives (`Prim.Int`, `Number`, `String`, `Boolean`, `Char`, `Array`, `Record`, `Function`, `Data.Unit.Unit`), `TypeLevelString`, `TypeVar` (et noms de skolems/quantificateurs stables).
  - `Adt` vs `TypeApp` (HKT / application sur variable de type).
  - `Func` (arité/ordre aligné sur `Desugar.hs`), `Row` préservant l'ordre exact des labels + `tail` (`null` si fermé), `ForAll` avec `vars` ordonnés, `ConstrainedType` préservé.
  - Expansion des synonymes de types avec garde anti-cycles (newtypes récursifs).
- [ ] **Déclarations de module (`decls.rs`)** :
  - `dataDecls` (ADT + newtypes, ordre exact des constructeurs et champs) + bindings constructeurs (`Constructor` avec `IsConstructor ProductType|SumType` ou `IsNewtype`).
  - `classDecls` (`name`, `vars`, `superclasses`, `methods`) + constructeur de dictionnaire (`IsTypeClassConstructor`) + accesseurs de méthodes et de superclasses respectant les conventions de `purs` pour que le class-member inlining de PBO fonctionne à l'identique.
  - `foreign` + `foreignAnnotations` (type déclaré complet avec `ForAll` et `ConstrainedType`).
  - `imports`, `exports`, `reExports`, `comments` (en particulier les commentaires `@inline` consommés par PBO).
- [ ] **Expressions, Binders & Evidence (`expr.rs`, `binder.rs`, `evidence.rs`)** :
  - Valeurs, groupes `NonRec` / `Rec` (SCC), clauses `where` (`IsWhere`), lambdas (`Abs`), applications (`App`, `IsSyntheticApp`), `Accessor`, `ObjectUpdate` (y compris `copy` + updates imbriqués).
  - Résolution d'évidence (`checking::evidence`) → passage de dictionnaires, instances (paramétrées, superclasses, instances dérivées `Newtype`/`Generic`/`Eq`/`Ord`/`Functor`, `Prim.Row`/`Coercible`/`Symbol`), en s'appuyant sur la logique d'Iris (`compiler-backend/functional/src/convert/evidence.rs`) mais en produisant directement la forme CoreFn de `purs`.
  - **`TypeApp` (TAST v3)** : émettre `Expr::TypeApp { expression, typeArgument }` pour toutes les instanciations polymorphes **explicites (`@T`) ET implicites** introduites par `checking`, avec `ann.type` instancié à chaque étape.
  - **`Case` & `Binder`** : `VarBinder`, `NullBinder`, `LiteralBinder`, `ConstructorBinder` (`IsConstructor` / `IsNewtype`), `NamedBinder`, gardes (`isGuarded` + `expressions`), désucrage `do`/`ado`/sections/opérateurs/punning.
  - Propagation systématique de `ann.type` sur chaque nœud d'expression, binding, binder et import.
- [ ] **Vérification empirique baby-step** :
  - Compiler `TastCoverage.purs` et `TypedApplyTCO.purs` avec `htdocs/purescript` vs `iris`, exécuter `diff-tast`, éliminer chaque écart de type, `TypeApp`, `dataDecls`, `classDecls`, `foreignAnnotations`, `meta`.

---

## Phase 11.4 — Passes CoreFn (`Optimizer`, `CSE` typé, `Laziness`, `Usage`)

Porter les 4 passes purement CoreFn → CoreFn de `htdocs/purescript` dans `compiler-backend/tcorefn/src/passes/` :

- [ ] `optimizer.rs` (réf. `CoreFn/Optimizer.hs`) : `optimizeDataFunctionApply` (`$` / `#`) en traversant les `TypeApp` sans perdre les instanciations ni les annotations de résultat (test de référence : `TypedApplyTCO.purs`).
- [ ] `cse.rs` (réf. `CoreFn/CSE.hs`) : élimination de sous-expressions communes sensible aux types (`ann.type`) pour ne jamais partager deux instanciations de types distincts.
- [ ] `laziness.rs` (réf. `CoreFn/Laziness.hs`) : transformation paresseuse des valeurs/dictionnaires récursifs (instances mutuellement récursives, etc.), indispensable pour préserver la sémantique stricte en Go/JS.
- [ ] `usage.rs` (réf. `CoreFn/Usage/Analysis.hs`, ~376 lignes) : calcul conservatif de `bindingUsage` (`bindingId`, `maxUses`, `hasEscapingUseContext`) et `variableUse` (`bindingId`, `lastLocalUse: true | null`), strictement conforme à `CORE_FN_USAGE.md`.
- [ ] **Vérification empirique** :
  - Porter les cas clés de `htdocs/purescript/tests/TestCoreFn.hs` (unused, single/repeated uses, exclusive branches, failed guards, uses after `case`, captures, recursion, shadowing, nested patterns, aliases) en tests Rust.
  - Faire valider la sortie par `validateSourceUsageModule` (`purescript-backend-optimizer/src/PureScript/Backend/Optimizer/CoreFn/Usage.{purs,go}`).

---

## Phase 11.5 — Intégration CLI, émission incrémentale & compatibilité `spago` / `gopurs`

- [ ] Exposer le backend TAST dans la CLI d'Iris (ex. `iris build --codegen corefn` / sous-commande dédiée) et un mode/shim compatible avec l'invocation `purs compile --codegen corefn -o <output> ...` pour pouvoir brancher `iris` en remplacement direct de `purs` dans `spago`, `altbak.pub`, `gopurs` et `b8x` sans réécrire les outils consommateurs.
- [ ] Vérifier le contrat exact de `modulePath` dans `corefn.json` (chemin relatif/absolu attendu par `gopurs` pour localiser les fichiers FFI `.go` adjacents aux `.purs` et pour les diagnostics).
- [ ] Implémenter l'écriture **incrémentale et atomique** de `output/<Module>/corefn.json` :
  - Ne réécrire le fichier sur disque que si le module a été recompilé et que le contenu diffère (évite d'invalider inutilement les mtimes et le `build-cache` de `gopurs`).
  - Supprimer ou signaler proprement les modules obsolètes selon le comportement attendu par `gopurs`.
- [ ] **Vérification empirique** : vérifier sur un mini-projet avec FFI `.go` que `iris → output/<Module>/corefn.json → gopurs-native` détecte le FFI, compile, exécute, et obtient 100 % de cache hit au 2e build sans modification.

---

## Phase 11.6 — Validation différentielle progressive & benchmarks

Avancer par paliers croissants de complexité, avec vérification scientifique à chaque palier :

### Palier 1 — Suites TAST & `purescript-backend-optimizer`
- [ ] Compiler et valider `htdocs/purescript/tests/purs/tast/TastCoverage.purs` + `TypedApplyTCO.purs` via `iris` → `diff-tast` contre `htdocs/purescript`.
- [ ] Exécuter la suite de tests `purescript-backend-optimizer` (`typeapp`, `class-member-scope`, `newtype-erasure`, `source-usage`, `foreign-annotations`, etc.) sur les `corefn.json` émis par `iris`.

### Palier 2 — `altbak.pub` (411 modules, 103 benchmarks)
- [ ] Compiler tout `altbak.pub` via `iris` → `corefn.json` → `gopurs-native` → Go.
- [ ] Vérifier **100 % des oracles** (zéro divergence fonctionnelle).
- [ ] **Contrôle scientifique de parité de performances** : mesurer les 103 benchmarks Go et comparer à la baseline officielle `altbak.pub/README.md` (produite depuis `htdocs/purescript` : `21.62 ms` / `0.93x` C11).
  - Toute régression significative sur un benchmark indique une divergence de forme CoreFn (`TypeApp`, `IsNewtype`, dictionnaires, `Usage`, `@inline`) qui bloque une passe PBO → isoler le module via `diff-tast`, corriger dans `compiler-backend/tcorefn`, re-mesurer.

### Palier 3 — Bootstrap self-host `gopurs` (586 modules, 401k+ types)
- [ ] Ajouter un sélecteur opt-in (ex. `GOPURS_FRONTEND=iris`) dans le flow de build de `gopurs`.
- [ ] Exécuter le bootstrap complet `build:native` via `iris` → `gopurs-native`.
- [ ] Diff sur le code Go généré (`purs` vs `iris`) et validation de toutes les suites `gopurs` :
  - `test:ffi`, `test:cli`, `test:profiles`, `test:cache`, `test:cache-codecs`, `test:identity`, `gopurs/runtime` (`go test -race ./...`), `gopurs-strings`, `gopurs-ordered-collections`.

### Palier 4 — `b8x` fullstack (2 711 modules, 287 tests) & benchmark temps de compilation
- [ ] Compiler `b8x` complet via `iris` → `corefn.json` → `gopurs-native` et vérifier **287/287 tests**.
- [ ] Mesurer scientifiquement les temps de compilation (cold build + incremental 1-file edit) sur `altbak.pub` (411 mod.), `gopurs` (586 mod.) et `b8x` (2 711 mod.) :
  - Frontend seul : `purs (Haskell)` vs `iris (Rust)`.
  - Pipeline complet : `purs → gopurs-native → go build` vs `iris → gopurs-native → go build`.
- [ ] Documenter les résultats et décider du basculement par défaut (en gardant `purs` comme fallback de comparaison tant que nécessaire).

---

## Risques identifiés & garde-fous

1. **Gaps frontend dans `purescript-iris` upstream** : Iris est plus jeune que `purs` 0.15 ; sur 2 711 modules (`b8x`), certains coins du typechecker (`Prim.Row`, `Coercible`, alias/re-exports, `ado`, instances complexes) peuvent diverger. **Garde-fou** : l'audit empirique de Phase 11.1 les révèle avant d'écrire l'émetteur ; tout correctif frontend doit rester minimal et proprement isolé pour remonter en PR upstream ou rebaser facilement.
2. **Sensibilité de PBO aux conventions de forme CoreFn** : PBO ne dépend pas seulement de la sémantique mais aussi de motifs structurels (`IsNewtype`, `IsTypeClassConstructor`, forme des accesseurs de dictionnaires, commentaires `@inline`, `TypeApp`, `Usage`). **Garde-fou** : le diff structurel `diff-tast` (Phases 11.1–11.4) + la vérification de parité de perfs sur les 103 benchmarks `altbak.pub` (Palier 2).
3. **Dérive du fork** : garder toute la logique dans `compiler-backend/tcorefn` et éviter de modifier `compiler-frontend/*` sauf nécessité avérée, afin que `git rebase upstream/main` reste fluide.

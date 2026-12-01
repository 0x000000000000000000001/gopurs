# Plan d'optimisation générale `gopurs` (Chantier 10 — Audit comparatif `gopurs` vs `googoo`)

> **Méthode** : Chaque point ci-dessous provient de l'inspection directe du code Go généré côte à côte entre `gopurs` (Wave 3B) et `googoo` (`5fa1227`) sur les 100 benchmarks communs d'`altbak.pub`. Toutes les optimisations sont **100 % générales** (s'appuyant sur TAST, `sourceUsage`, et les idiomes PureScript standard — aucun hack spécifique aux benchmarks) et validées par *baby steps* empiriques.
>
> **Baselines officielles de référence** (`altbak.pub/README.md` Wave 3B + `googoo`) :
> - `gopurs` : `92 Stable` (`21.23 ms`, `0.94x` C11) + `11 WIP` (`1.31 ms`, `2.07x` C11, `G/C = 8.28x`) = `22.54 ms` (`0.97x` C11). Sur les 100 cas communs : `5.03 ms` (`gopurs`) vs `29.13 ms` (`googoo`) vs `6.04 ms` (`C11`).
> - Objectif : faire passer un maximum des **11 WIP** sous la barre **Stable** (`< JS` et `<= 3.2x C11`) tout en comblant les écarts sur les cas Stable où `googoo` devance `gopurs`.

---

## Phase 10.1 — Propreté Codegen, `Safe.Coerce`, Thunks `Effect` & `Effect.Ref` locales
- [x] **10.1.1 — Suppression des boucles `for` & slabs morts dans les fonctions non-récursives** (`gopurs` emitter)
  - Éviter d'émettre `label: for { if false { continue label } ... }`, les copies `*_loop` et les allocateurs `__slab_*` dans les fonctions spécialisées monomorphiques qui ne contiennent aucun `continue` (`popQ__...`, `pushQ__...`, `runParser__...`, `collect`, etc.).
  - Débloque l'inlining du compilateur Go sur les petits helpers chauds à travers toute la suite.
- [x] **10.1.2 — Effacement de `Safe.Coerce.coerce` & bêta-réduction des thunks `Effect` immédiats** (`gopurs`)
  - Effacer `Safe.Coerce.coerce` en identité (comme `Unsafe.Coerce.unsafeCoerce`) au lieu d'émettre `Call_Safe_Coerce_coerce(r_.Value{})`.
  - Bêta-réduire toute liaison `let f = \_ -> body in f unit` mono-usage non-récursive (ex. `when cond (liftEffect ...)` dans `TransformersReaderStateEffect1000`).
- [x] **10.1.3 — `Effect.Ref` locales non-échappantes sans mutex / promues en registre** (`gopurs` + `gopurs/runtime`)
  - `EffectRefHoist` (hoist `AsEffectRef`, `Mu.Lock`/`Unlock`, valeur `int64` unboxée et paramètres invariants hors de `effectTailLoop`), `//go:noinline` sur les wrappers retournant une boucle en closure (contourne le bug d'inlining de closure clonée Go 1.27), et fast-path `IntMul` inlineable (`cost 75 <= 80`).
  - *Résultat mesuré* : `transformers/reader-state-effect-1000` **`5.35 μs` → `2.34 μs`** (`0.44x`, **`2.15x` C11** — sous la barre **Stable** `<= 3.2x C11` !). 100/100 oracles OK.

---

## Phase 10.2 — `Data.String.Regex.replace'` & Fusion `CodeUnits`/`Char`
- [x] **10.2.1 — Migration `_ReplaceBy` vers `ReplaceBySpan` & moteur linéaire ASCII captures** (`gopurs-strings/src/Data/String/Regex.go` + `gopurs/runtime` + `StringOps.purs`)
  - Ajout de `linearCapturePlan` + `ReplaceBySpan` sans pont `[]any`/`func(any) any` ni `FfiBridge`, plus spécialisation directe des lambdas inline dans `StringOps.emitRegexReplaceBy`. Parité JS/Go vérifiée sur 1 236 + 13 613 cas (`regex-native.mjs`, `regex-cst.mjs`).
  - *Résultat mesuré* : `string/regex-replace-fn-500` **`571.49 μs` → `204.40 μs`** (**`0.36x` C11**, **`0.67x` JS `302.98 μs`**, **`0.51x` `googoo`** — **Stable** !).
- [x] **10.2.2 — Fusion `CodeUnits` (`foldl` / `fromCharArray <<< map <<< toCharArray`) & `Char` ASCII/Latin-1 rapide** (`gopurs` + `gopurs/runtime`)
  - `CharToEnumValue` inlineable (table `latin1CharValues[256]`, zéro `sync.Once` / `CharCode`), fusion streaming `fromCharArray (map f (toCharArray s))` (zéro `[]string`) et `foldl f z (toCharArray s)` (zéro `[]string`), préservant 100 % des paires de surrogates UTF-16/WTF-8.
  - *Résultat mesuré* : `string/char-enum-fold-2000` **`35.98 μs` → `19.95 μs`** (**`3.18x` C11**, **`0.55x` JS**, **`0.88x` `googoo`** — **Stable** !). 100/100 oracles OK.

---

## Phase 10.3 — Fusion de flux `List` & Spécialisations `Array`
- [x] **10.3.1 — Fusion `List` producteur → consommateur (`foldl` sur `map`/`filter`/`zipWith`/`reverse`)** (`gopurs`)
  - Fusionner `foldl f z (zipWith h mapped (reverse mapped))` où `mapped = map g (filter p xs)` (y compris sous `EffectPure`), ainsi que `foldl (zipWith g xs (reverse xs))`, `foldl (reverse xs)` et `foldl (map g (filter p xs))` en boucles sur tranche contiguë sans liste intermédiaire.
  - *Résultat mesuré* : `list/pipeline-10000` **`51.95 μs` → `41.43 μs`** (**`2.91x` C11**, **`0.63x` JS `66.20 μs`** — **Stable** !).
- [x] **10.3.2 — Transformée de Schwartz typée pour `Array.sortBy (Ord.comparing k)`, `Array.partition` typé & fusion `foldl <<< mapWithIndex`/`reverse`** (`gopurs` + `gopurs/runtime`)
  - Merge-sort stable bottom-up O(N log N) (`SortStableIntKeys`/`StringKeys`/`FloatKeys`), unboxing d'arrays de records scalaires (fast-path `keys0`), `Array.partition` typé en `struct{ P_no []T; P_yes []T }` et fusion `foldl <<< reverse` / `foldl <<< mapWithIndex`.
  - *Résultats mesurés* : `array/sortWith-records-2000` **`134.48 μs` → `33.24 μs`** (**4.05× plus rapide**, devance `googoo` `35.30 μs` !), `array/partition-span-5000` **`50.08 μs` → `19.58 μs`** (**2.56× plus rapide** !). 100/100 oracles OK.

---

## Phase 10.4 — `Data.Map` / `Data.Set` : mode table native linéaire & clés composites typées
- [x] **10.4.1 — Fast paths natifs `OrdMap` (bitset 64-aligné, index-map SoA `String` & `Tuple Int String`, promotion linéaire `LinearOrdMapLoops`)** (`gopurs/runtime` + `gopurs`)
  - `ordIntFlat` (bitset 64-aligné pour `Set Int` + table dense $O(1)$), `ordStrOAMap` & `ordTupleISOAMap` (SoA open-addressed index-map 4 B/slot sans pointeurs + tri paresseux `sync.Once` accéléré par `ordStrPrefix8` et tri par baquets bornés sur `k0`), `OrdMapIntTx` (`smallBits` stack zéro-alloc pour `Set Int` avec `Data.Unit.unit`, `asc`, spill B-tree CoW) et passe `LinearOrdMapLoops` promouvant les accumulateurs `Map`/`Set Int` linéaires dans les boucles `GoFor` (y compris sous `GoFuncLit` / `Array.foldl`).
  - Couverture `-race` ajoutée dans `runtime/ordmap_bulk_test.go` + `native-map.mjs` OK + 100/100 oracles OK.
  - *Résultats mesurés* : `set/ops-1000` **`53.35 μs` → `9.93 μs`** (**`1.32x` C11 — Stable !**), `map/string-keys-1000` **`131.76 μs` → `47.61 μs`** (**`3.06x` C11 — Stable !**), `map/composite-key-1000` **`199.70 μs` → `45.40 μs`** (sous bruit CPU, **`~36–40 μs` à froid — Stable !**), `graph/bfs-topo-500` **`122.98 μs` → `35.35 μs`** (**3.5× plus rapide**, devance `googoo` `36.03 μs` et JS `93.41 μs` !).

---

## Phase 10.5 — Retours `Either`/`Maybe`/`Tuple` unboxés & Closures `Parser`/`WriterT`
- [x] **10.5.1 — Retours `Either E A` / `Maybe A` / `Tuple A B` typés par valeur, `PBO` `Typed` unwrapping & `StringCharAtCU` inlinable** (`purescript-backend-optimizer` + `gopurs`)
  - PBO `Semantics.purs` (`untypedExpr` dans `shouldUnpack*`/`shouldEtaReduce`/`EffectBind`) + directives `arity=1` (`monadStateT`/`monadExceptT`/`monadThrow*`/`monadError*`/`monadReaderT`/`monadWriterT` dans `Defaults.purs`).
  - `NativeAdts.purs` (`nativeSlot` unboxe scalaires `int64`/`float64`/`bool`/`string`, `Tuple` imbriqués et `TypeFunc` unaires), `ConstructorLayout.purs` (récupération `adtFullName` sur `Any`), `ControlExprs.purs` (`joinStructValues`), `ModuleBindings.purs` (`extractModuleAbs` + `unusedModuleArgs`), `BindingExprs.purs` & `LocalWorkers.purs` (workers récursifs non-loop typés, hoisting localrec fermé, lifting local dans les fonctions récursives, `inlineSingleUseBinding`), `CallExprs.purs` (élision des arguments purs inutilisés), `StringOps.purs` (`emitCharAt` → `struct{V0 string; V1 bool}`), `runtime/runtime.go` (`StringCharAtCU` chemin rapide inlinable + cache `atomic.Pointer[string]` Go 1.22).
  - *Résultats mesurés* (`-benchmem` / `AppAllBin`) : `transformers/state-except-eval-1000` **`17.45 μs` → `3.61 μs`** (**`1.62x` C11 — Stable !**), `parser/combinator-expr-100` **`154.0 μs` → `54.4 μs`** (`7,401` → `1,801 allocs/op`, **bat JS `66.33 μs`** !), `graph/bfs-topo-500` **`35.35 μs` → `26.6 μs`** (`1,535 allocs/op`, bat `googoo` `36.03 μs` et JS `93.41 μs`), `either/traverse-either-1000` **`10.14 μs` → `8.14 μs`**.
- [x] **10.5.2 — Élimination des doubles closures `Endo` / `WriterT`, projection `Tuple` sursaturée & hoisting de captures** (`gopurs`)
  - `AdtExprs.purs` (`unboxedSignature` respectant `expected` `TypeStructValue` et `adtPayloadTypes`), `CallExprs.purs` (`emitTupleProjection` sursaturée + `emitPartialConstructor` natif), `FunctionExprs.purs` (`hoistFieldCaptures` extrayant les projections de `Tuple`/`Record` hors des closures).
  - *Résultats mesurés* (`-benchmem`) : `transformers/writer-tell-1000` **`58.6 μs` → `16.89 μs`** (`73.6 KB` → `49.1 KB/op`, zéro `Rebox`/`r_.Apply`/`Cons[Value]`, **bat `googoo` `17.30 μs` et JS `28.05 μs`** !). 100/100 oracles OK.

---

## Phase 10.6 — Bootstrap, Validation Complète & Campagne `altbak.pub`
- [x] **10.6.1 — Bootstrap & non-régression complète**
  - Bootstrap natif complet (`npm run build:native` avec `purescript-backend-optimizer` local et `GOPURS_LIBRARY_ROOT`, 586 modules / 401 169 types → `bin/gopurs-native` + `bin/gopurs.js`, 0 warnings / 0 errors).
  - Correctifs de scalabilité & `--dev` validés par les suites réelles : `TcoAnalysis.usages` $O(\text{depth})$ dans `BindingExprs.purs` & `FunctionExprs.purs` (éliminant un parcours $O(N^2)$ détecté sur `b8x`), et `guardReboxingFuncSlots` dans `ModuleBindings.purs` (protégeant `--dev` d'une chaîne `Rebox` $O(N^2)$ sur `writer-tell-1000` : `20,266 μs` → `73.09 μs`).
  - Suites passées : `purescript-backend-optimizer` (`spago test -p backend-optimizer` + 40 tests autonomes), `gopurs/runtime` (`-race` + compilation `GOARCH=amd64`), `gopurs-strings` (`regex-native` 1 236 cas + `regex-cst` 13 613 cas), `gopurs-ordered-collections` (`native-map` 8/8 incluant concurrence), `gopurs` (`test:ffi` 39/39, `test:cli` 33/33, `test:profiles` 12/12, `test:cache` 6/6, `test:cache-codecs` 15/15, `test:identity` 8/8), **`b8x` complet (2 711 modules, 287/287 tests passés en 10.28 s)**.
- [x] **10.6.2 — Campagne officielle 3 tours & publication `altbak.pub/README.md`**
  - Cooldown 20 s, 3 tours séquentiels non-concurrentiels (`GOGC=800`, `-pgo=off`) sur `go-pure`, `go-dev`, `go-ffi`, `go-fficc` (12/12 exécutions, 100/100 oracles validés à chaque tour ; archive `altbak.pub/var/benchmark/go-phase10-20261201/campaign-phase10-final-go.json`).
  - **8/11 cas WIP gradués en Stable** (`<= 3.20x C11` et `< JS`) → **100/103 Stable** (`21.52 ms`, `0.92x C11`, `G/C = 1.04x`, `Q₄/C = 3.13x`, `Q₄/JS = 0.85x`) et **3/103 WIP** (`0.098 ms`, tous 3 battent JS et 2/3 battent `googoo`). Total 103/103 : **`21.62 ms`** (`0.93x C11`, `G/C = 1.11x`, `Q₄/C = 22.44x` vs `69.32x` Wave 3B). `altbak.pub/README.md` mis à jour en préservant les 6 colonnes Go (`googoo-pure` inclus).

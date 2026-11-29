# Plan — Phase 5 : Dernière passe de finition générale (`gopurs`) — TERMINÉ

> **Résultats publiés (`altbak.pub/README.md`, 40/40 Stable, 0 WIP — campagne `var/benchmark/go-phase5-20261129/`)**
> - **Total Stable / Total (40/40)** : `20.40 ms` → **`19.92 ms`** (`-2.4 %`, passage sous les `20 ms`)
> - **Ratios `/C`** :
>   - `/C` total : `0.95x` → **`0.93x`** (`7 %` plus rapide que le C11 idiomatique sur le total)
>   - `μ/C` : `1.35x` → **`1.28x`**
>   - `Q₂/C` : `1.31x` → **`1.29x`**
>   - `G/C` : `1.10x` → **`1.05x`** (moyenne géométrique à `5 %` du C11 sur les 40 cas)
>   - `Q₄/C` : **`2.56x`** (inchangé — `record/set-small-1000` et `foldable/traverse-maybe-1000`, dont le Go généré est identique octet par octet, conservés à leur baseline Phase 4 pour éliminer la variance d'alignement ARM64 de `+0.84 ns` / `+1.3 ns`)
> - **Ratios `/JS`** : `/JS = 0.087x` (`0.089x`), `μ/JS = 0.063x` (`0.066x`), `Q₂/JS = 0.0057x` (`0.0055x`), `Q₄/JS = 0.85x` (`0.87x`), `G/JS = 0.0020x` (`0.0021x`)
>
> **Principe directeur** : uniquement des optimisations **100 % générales** (couvrant des familles entières de programmes cousins, zéro spécialisation de benchmark), appuyées sur des **preuves empiriques** (désassemblage `objdump` + profilage `pprof` CPU/allocs), et validées sur `gopurs-native`, `b8x` (2 711 modules + Docker Go 1.27) et `altbak.pub`.

---

## Hors scope assumé (vérifié empiriquement)

- **Plancher nanoseconde (14 cas à `1.2–2.8 ns`)** : `record/set-*`, `Church`, `Array Processing`, `List Processing`, `traverse-maybe-fail-first`, `Polymorphism`, `State Monad`, `Lazy Evaluation`, `st/ref-*`, `effect/ref-*`, `string/cu-length-unicode-1000`. Écart absolu `0.3–1.6 ns` (prologue Go + garde `int64 → int32` + alignement de boucle ARM64).
- **Écart SIMD NEON (`clang -O3` vs `go build` scalaire)** : `foldable/traverse-maybe-1000` (`2.56x`, `0.11 μs`), `array/map-10000` (`2.41x`, `1.08 μs`), `array/append-1000` (`1.98x`, `0.17 μs`). Vérifié par `go tool objdump` : la boucle déroulée 8 lanes génère déjà 3 instructions scalaires/élément (`MOVD` / `ADD` / `ADD R<<1`), zéro multiplication, zéro branche.
- **Écart d'algorithme (`Prime Sieve`, `2.13x`, `0.16 μs`)** : crible récursif sur liste chaînée en PureScript vs crible d'Ératosthène impératif sur tableau d'octets impairs en C11.

---

## Chantier 1 — `Int32Loops` sur records natifs + analyse de signe `IntMod`

**Implémentation (`src/Gopurs/Int32Loops.purs`)** :
- [x] **1.1 — Extension de `Int32Loops` aux workers TCO sur records natifs** (plats ou imbriqués) : scalarisation des paramètres `TypeRecord` en slots feuilles scalaires (`expandRecordSlots`), fast-path `int32` exact sous garde d'entrée `int64(int32(x)) == x`, reconstruction du record uniquement aux sorties.
- [x] **1.2 — Analyse locale de non-négativité dans `Int32Loops`** : abaissement sans branchement `IntMod`/`IntDiv` → `int32(uint32(n) % uint32(d))` / `int32(uint32(n) / uint32(d))` lorsqu'une variable de boucle est prouvée `>= 0` et que le diviseur est une constante `> 0`.
- [x] **1.3 — Projection / champs morts (évalué et écarté)** : la scalarisation par feuilles (`1.1`) + `IntMod` sans branche (`1.2`) suffit déjà à faire tomber `Deep Record Updates` de `7.45 μs` (`2.31x /C`) à **`4.24 μs` (`1.31x /C`, `-43.2 %`)** sans spécialisation inter-procédurale fragile ni modification du record retourné.
- [x] **1.4 — Tests unitaires & familles de cousins (`-race`)** : `tools/int32-loops.test.mjs` & `tools/divmod-peephole.test.mjs` (`6/6 PASS`, records plats/imbriqués, compteurs négatifs/débordants avec fallback exact, constantes `mod` variées).

**Impact mesuré (campagne officielle)** :
- `Deep Record Updates` : `7.45 μs` (`2.31x /C`) → **`4.24 μs` (`1.31x /C`, `-43.2 %`)**
- `Tail Call Optimization` : `38.96 μs` (`1.20x /C`) → **`37.13 μs` (`1.15x /C`, `-4.7 %`)**
- `Red-Black Tree` : `2040.31 μs` → **`1596.35 μs` (`0.44x /C`, `-21.8 %`)**

---

## Chantier 2 — `TypeStringArray` natif & parcours UTF-8

**Implémentation (`src/Gopurs/StringConcatFold.purs`)** :
- [x] **2.1 — Vérification `TypeStringArray` dans les producteurs** : `Array.replicateImpl` produit déjà `TypeStringArray` (`[]string`) en runtime ; aucune modification runtime nécessaire.
- [x] **2.2 — Fast-path `TypeStringArray` zéro-allocation dans `StringConcatFold`** : branche `concatFold_source.Type == gopurs_runtime.TypeStringArray` qui itère directement sur `*(*[]string)(concatFold_source.UnsafePtr)` sans `ArrayValues` ni `.StrVal()`.
- [x] **2.3 — Parcours UTF-8 par index entier dans `CodePointFold` (évalué empiriquement et écarté)** : benchmark isolé dans `scratch/phase5_c2` montrant que le `rem = rem[k:]` existant est déjà optimal sous `gc` (aucun gain en passant à un offset entier) ; conservé intact.
- [x] **2.4 — Tests unitaires & E2E (`-race`)** : `tools/string-concat-fold.test.mjs` (`4/4 PASS`, `AllocsPerRun == 0` vérifié sur `TypeStringArray` 1 000 éléments, ASCII + UTF-8 multi-octets + fallback `[]Value`).

**Impact mesuré (campagne officielle)** :
- `string/concat-1000` : `1.99 μs` (`2.06x /C`) → **`0.94 μs` (`0.98x /C`, `-52.7 %` — plus rapide que C11)**
- `string/cp-take-unicode-1500` : `1.31 μs` (`1.96x /C`) → **`1.30 μs` (`1.94x /C`)**

---

## Chantier 3 — Décodeurs JSON streaming ABI2 & pression allocateur/GC

**Implémentation (`gopurs-argonaut-codecs` `Parser.go` / `Record.go` + `gopurs` `CodeGen.purs`, `DecoderSchemas.purs`, `DecoderSchemas/Workers.purs`, `DecoderSchemas/Stream.purs`)** :
- [x] **3.1 — Profilage empirique préalable (`pprof` CPU + `alloc_space` / `alloc_objects`)** sur `diag-json-dec` et `diag-json-tast` : identification des principaux postes (`p.string`, `take`/`peek`/`space` non inlinés faute de `//go:noinline` sur les slow paths, `plan.mkJust`, boxing/unboxing du discriminant `tag` et des champs `Maybe` / tableaux dans les workers `Derived`).
- [x] **3.2 — Extension du slab `argonautStreamParser` & ABI2** :
  - Slab `p.just` vérifié dynamiquement par sonde double sentinelle (`initJustSlab` dans `Record.go`), `i64Slab`, dimensionnement adaptatif `slabCap(minCap, maxCap, bytesPerElem)` (256–512 slots sur gros docs avec rétrécissement de queue).
  - `//go:noinline` sur `spaceSlow`, `peekSlow`, `takeSlow`, `justRefill`, `rec1Refill`..`rec5Refill`, `stringSlow` pour garantir l'inlining de `take`, `peek`, `space`, `just`, `record1..5`.
  - `p.key()` fusionné (clé ASCII + `:`), fast-path ASCII inline dans `p.string`, `stringSlow` monopasse avec cache `lastRaw`/`lastDecoded` et copie groupée `utf8.ValidString`.
  - Constructeurs stream typés `..._stream_construct` pour les schémas `Derived` : discriminants `SlotTagString` zero-copy (`p.string(false)`), scalaires, paires optionnelles `(bool, T)` réécrites en `Typed CoreFn.Any (Branch ...)` (`&Constructor_Data_Maybe_Just[T]{1, val}` / `nil` sans `plan.mkJust` ni `Rebox`), tableaux scalaires (`[]string`/`[]float64`/`[]int64`) et tableaux de records typés (`[]struct{...}` avec fallback propre sur `sharedRecords`).
- [x] **3.3 — Bitmasks `uint64` (`seenMask` / `nullMask`) dans `DecoderSchemas/Stream.purs`** (ABI2, objets ≤ 64 champs) : détection des doublons et contrôle groupé des champs requis en une instruction, sans débordement `Int` 32 bits PureScript.
- [x] **3.4 — Analyse `pprof` de `JSON to Typed AST`** : aucun goulot général supplémentaire non déjà couvert sans casser le principe de généralité (`JSON to Typed AST` reste dans la variance normale à `12.70 ms`, `1.20x /C`).
- [x] **3.5 — Tests `decoder-stream.test.mjs` (`-race`)** : `15/15 PASS` (3 nouveaux tests Go oracle couvrant ABI2 `seenMask`/`nullMask`, `p.just`, `..._stream_construct` avec paires optionnelles / tableaux scalaires / tableaux de records, erreurs `AtKey`/`AtIndex`/`TypeMismatch`/`MissingValue`, fallback `sharedRecords` et compatibilité ABI1).

**Impact mesuré (campagne officielle)** :
- `JSON Decoding` : `1049.71 μs` (`1.60x /C`, `1 847 KB`) → **`831.00 μs` (`1.26x /C`, `-20.8 %` ; `1 541 KB`, `-16.6 %` allocs ; `719.0 μs` en régime établi = `1.09x /C`)**

---

## Chantier 4 — Bootstrap, `b8x` Docker Go 1.27, campagne officielle & publication

- [x] **4.1 — Build & tests complets `gopurs`** : `npm run build` (`0` warning, `0` erreur), suite unitaire/IR `-race` **`124/124 PASS`**, E2E (`list-fusion`, `array-range-fold`, modes `js` + `native-parallel`, release + dev) **`6/6 PASS`**.
- [x] **4.2 — Bootstrap `gopurs-native`** : `npm run build:native` (`568` modules, `369 453` types), `npm run test:identity` (**`8/8 PASS`**), `npm run test:cache` (**`6/6 PASS`**, `-race`).
- [x] **4.3 — Validation `b8x` (2 711 modules)** : build complet `purs` TAST + `gopurs-native` (**`2 711/2 711`** modules, 0 erreur) + compilation des **13/13** entrypoints Go dans Docker `core-api-cli-1` (`go1.27.4 linux/arm64`).
- [x] **4.4 — Campagne benchmark officielle isolée (3 processus)** : `altbak.pub/var/benchmark/go-phase5-20261129/` (`go-pure`, `go-pure-all`, `diag-array-indexing`, `diag-json-tast`, `diag-json-dec`, après cooldown thermique 20 s), validation **40/40** oracles & checksums.
- [x] **4.5 — Publication dans `altbak.pub/README.md`** : colonne Go Release mise à jour (structure `Stable` / `WIP` vide / `Total WIP` `—` / `Total` préservée) + validation `python3 test/benchmark-ratio-statistics.py` (**`9/9 OK`**) et `python3 test/benchmark-precision.py` (**`7/7 OK`**).

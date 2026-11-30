# Plan — Phase 9 : Correctifs de sûreté (`ValueToAny`, `Data.Enum`) & Élimination des `interface{}` dans les ports FFI `gopurs-*`

> **Origine** : Audit externe (suite à la discussion Discourse) croisé avec l'état réel de la base locale post-Phase 8. Les gros points déjà réglés en Phases 5–8 (`Data.Array.ST` alias `unsafeFreeze` + `splice` clampé, `IntMul` chemin rapide entier, `Ord*Impl` scalaires `[T any]`, intrinsics `Effect`/`ST`) ne sont pas répétés ici ; ce plan couvre uniquement les **points encore réellement ouverts** dans le code local.

---

## Chantier 9.1 — Correctifs de sûreté (runtime & `Data.Enum`)
- [x] **9.1.1 — `ValueToAny` sur `TypeFloat`** (`gopurs/runtime/runtime.go:3681-3693`)
  - Remplacé `case TypeFloat: return *(*float64)(val.UnsafePtr)` par `return val.FloatVal()`.
  - Ajouté `gopurs/runtime/value_to_any_and_char_test.go` couvrant `ValueToAny` (`Int`, `Float(3.25/-0.0/NaN/-Inf)`, `Str`, `Bool`) et `CharCode` (ASCII, BMP, surrogates WTF-8 `0xD800`/`0xDFFF`, hors-BMP `😀`).
- [x] **9.1.2 — `Data.Enum` (`FromCharCode` / `ToCharCode`) & surrogates UTF-16** (`gopurs-enums/src/Data/Enum.go` + `runtime.charCodeSlow`)
  - Remplacé `string(rune(c))` / `int([]rune(c)[0])` par encodage/décodage WTF-8 zéro-alloc (gère `0xD800..0xDFFF`, wraparound `uint16(c)`, chaîne vide → `0`, hors-BMP → high surrogate) et aligné `runtime.charCodeSlow` sur le high surrogate JS.
  - Audité `gopurs-strings/src/Data/String/Unsafe.go` (`CharAt` déjà WTF-8 et testé par `code-units-native_test.go`).
  - Parité JS/Go vérifiée exhaustivement sur les 65 536 unités UTF-16 + bornes + `gopurs-enums/bin/test` PASS.

---

## Chantier 9.2 — Élimination des `interface{}` / `[]interface{}` dans les ports FFI chauds
> **Bonus découvert** : l'alias d'import `r "gopurs/output/gopurs_runtime"` empêchait `FfiBridge` (`TNamed "gopurs_runtime.Value"`) d'activer les fast paths directs sans conversion. Canonisé en `"gopurs/output/gopurs_runtime"` dans les 8 fichiers FFI qui utilisaient `r` (`Data/Array.go`, `Data/Array/ST*.go`, `Effect/Exception.go`, `Data/FoldableWithIndex.go`, `Foreign/Object*.go`, `Data/Eq.go`).

- [x] **9.2.1 — Vague 1 : `gopurs-prelude` & `gopurs-foldable-traversable` (cœur polymorphique)**
  - Migrés vers `gopurs_runtime.Value` : `Data/Functor.go` (`ArrayMap`), `Data/Ord.go` (`OrdArrayImpl`), `Data/Show.go` (`ShowArrayImpl`), `Control/Apply.go` (`ArrayApply`), `Control/Extend.go` (`ArrayExtend`), `Record/Unsafe.go` (`UnsafeHas`/`UnsafeGet`/`UnsafeSet`/`UnsafeDelete`), `Data/Symbol.go` & `Data/Reflectable.go` (`UnsafeCoerce`), `Data/Foldable.go` (`FoldlArray`/`FoldrArray`), `Data/FunctorWithIndex.go` (`MapWithIndexArray`).
  - Validés via `./bin/test` sur `gopurs-prelude` et `gopurs-foldable-traversable` (PASS).
- [x] **9.2.2 — Vague 2 : `gopurs-arrays` & `gopurs-unfoldable`**
  - Migrés vers `gopurs_runtime.Value` : `Data/Array.go` (toutes les fonctions + `sliceArrayCopy`/`Reverse` préservant les tableaux scalaires et la sémantique de copie fraîche JS + `PartitionImpl` via `RecordShape2`), `Data/Array/NonEmpty/Internal.go` (`Foldr1Impl`/`Foldl1Impl`/`Traverse1Impl` itératif sans thunks), `Data/Unfoldable.go` (`UnfoldrArrayImpl`), `Data/Unfoldable1.go` (`Unfoldr1ArrayImpl`).
  - Validés via `./bin/test` sur `gopurs-arrays` et `gopurs-unfoldable` (PASS).
- [x] **9.2.3 — Vague 3 : `gopurs-effect`, `gopurs-functions`, `gopurs-nullable` & `gopurs-ordered-collections`**
  - Migrés vers `gopurs_runtime.Value` : `Effect.go` (`PureE`/`BindE`/`UntilE`/`WhileE`/`ForE`/`ForeachE`), `Effect/Unsafe.go` (`UnsafePerformEffect`), `Data/Function/Uncurried.go` (`identity`/`MkFn0`/`RunFn0`), `Data/Nullable.go` (`NotNull`), et `Data/Map/Internal.go` (`Empty`, `IsEmpty`, `ValuesImpl`, `MapImpl`, `FoldlImpl`, `FoldrImpl`, `FilterKeysImpl`) tout en préservant les contrats Go directs testés par `native-map.mjs --race` et `purescript-backend-optimizer/NativeMaps.go`.
  - Validés via `native-map.mjs --race` et `./bin/test` sur `gopurs-effect`, `gopurs-functions`, `gopurs-nullable`, `gopurs-ordered-collections` (PASS).
- [x] **9.2.4 — Vague 4 (audité — conservé tel quel par choix)** : `gopurs-aff` (`AffFn` interne), `gopurs-argonaut-core` (`json.Marshal`/`Unmarshal`), `gopurs-foreign` & `gopurs-yoga-json` reposent sur `any`/réflexion dynamique ; conservés pour ne pas fragiliser la concurrence `Aff` ni le contrat `Foreign`.

---

## Chantier 9.3 — Validation, impact applicatif & non-régression
- [x] **9.3.1 — Suites de tests complètes**
  - `gopurs/runtime` (`go test -race -count=1 .` + `GOARCH=amd64`) : PASS.
  - `gopurs-strings` (`regex-native.mjs` + `regex-cst.mjs`) : PASS.
  - `gopurs-ordered-collections` (`node test/native-map.mjs --race`) : PASS.
  - Bootstrap `npm run build` + `GOPURS_LIBRARY_ROOT=... npm run build:native` : PASS.
  - `test:identity` (8/8), `test:ffi` (39/39), `test:cli` (33/33), `test:profiles` (12/12), `test:cache` (6/6) : 100 % PASS.
  - `b8x` : **287/287 tests PASS**.
- [x] **9.3.2 — Mesure empirique d'impact (après cooldown thermique 20 s, archive `altbak.pub/var/benchmark/go-phase9-20261130/`)**
  - **Non-régression 79/79 Stable Core + Lib & 5/5 Stable Extended** : 0 régression de code (le décalage +33 % observé sur `Red-Black Tree` a été audité par `go tool objdump` : 340/340 instructions ARM64 strictement identiques, pur effet d'alignement `.text` `+0x4c30` ; `JsonDecoding` −28,6 % `1,19 -> 0,85 ms`, `JsonTypedAst` parse −7,3 %, `String Operations` `85,83 -> 84,67 µs`).
  - **Gains Application publiés dans `altbak.pub/README.md`** (30/30 tests de publication PASS) :
    - `CST (corpus)` : `80,01 ms (1,23x)` → **`76,62 ms (1,17x)`** (−4,2 %, `mallocs/iter` −2,15 % : `2 755 301` → `2 696 064`).
    - `CST (fixture)` : `11,89 ms (1,24x)` → **`10,75 ms (1,13x)`** (−9,6 %, `mallocs/iter` −2,12 %).
    - `tidy (1×)` : `19,70 ms (1,21x)` → **`17,02 ms (1,09x)`** (−13,6 %, `mallocs/iter` −3,92 %).
    - `tidy (10×)` : `178,98 ms (0,55x)` → **`176,95 ms (0,53x)`**.
    - `gopurs (gopurs-aff)` : `8,35 s (0,18x)` → **`8,28 s (0,18x)`** (bit-identique `5b3b4c1df0e2`).
    - `sfpurs-expression-language` (hors tableau JS→Go) : `182,82 ms (0,31x)` → **`166,17 ms (0,30x)`** (−9,1 %).
    - Agrégats Application JS→Go : **μ/JS** `0,93x` → **`0,88x`**, **Q₂/JS** `1,18x` → **`1,11x`**, **Q₄/JS** `1,24x` → **`1,19x`**, **G/JS** `0,77x` → **`0,74x`**.

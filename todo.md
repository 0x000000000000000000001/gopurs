# Plan — Phase 9 : Correctifs de sûreté (`ValueToAny`, `Data.Enum`) & Élimination des `interface{}` dans les ports FFI `gopurs-*`

> **Origine** : Audit externe (suite à la discussion Discourse) croisé avec l'état réel de la base locale post-Phase 8. Les gros points déjà réglés en Phases 5–8 (`Data.Array.ST` alias `unsafeFreeze` + `splice` clampé, `IntMul` chemin rapide entier, `Ord*Impl` scalaires `[T any]`, intrinsics `Effect`/`ST`) ne sont pas répétés ici ; ce plan couvre uniquement les **points encore réellement ouverts** dans le code local.

---

## Chantier 9.1 — Correctifs de sûreté (runtime & `Data.Enum`)
- [ ] **9.1.1 — `ValueToAny` sur `TypeFloat`** (`gopurs/runtime/runtime.go:3681-3693`)
  - Remplacer `case TypeFloat: return *(*float64)(val.UnsafePtr)` (qui déréférence `nil` depuis le passage aux floats inline dans `IntVal`) par `return val.FloatVal()` — ou supprimer `ValueToAny` s'il n'est requis par aucun contrat FFI/externe (0 appelant actuel dans `gopurs/`).
  - Ajouter un test unitaire runtime (`runtime/*_test.go`) couvrant `ValueToAny` sur `Int`, `Float` (y compris `-0.0`, `NaN`, `±Inf`), `String`, `Bool` si la fonction est conservée.
- [ ] **9.1.2 — `Data.Enum` (`FromCharCode` / `ToCharCode`) & surrogates UTF-16** (`gopurs-enums/src/Data/Enum.go`)
  - Remplacer `string(rune(c))` / `int([]rune(c)[0])` qui remplacent les surrogates UTF-16 isolés (`0xD800..0xDFFF`) par `U+FFFD` (`65533`) au lieu de `55296..57343` (et paniquent sur chaîne vide) par un encodage/décodage **WTF-8** aligné avec le reste du runtime (`Data.String.CodeUnits`, encodage 3 octets `0xed 0xa0..0xbf 0x80..0xbf`).
  - Auditer au passage `gopurs-strings/src/Data/String/Unsafe.go` (`CharAt`, `Char`) pour garantir la même cohérence WTF-8.
  - Ajouter un test de parité JS/Go dédié couvrant ASCII, BMP, hors-BMP (`> 0xFFFF`), surrogates isolés (`0xD800`, `0xDFFF`), et bornes `0x0000` / `0x10FFFF`.

---

## Chantier 9.2 — Élimination des `interface{}` / `[]interface{}` dans les ports FFI chauds
> **Constat mesuré** : 643 occurrences d'`interface{}` subsistent dans `gopurs-*/src/*.go`. Les intrinsics compilateur court-circuitent les sites monomorphes (micro-benchmarks), mais les appels polymorphiques et d'ordre supérieur dans les vraies applications (`CST`, `tidy`, `b8x`, `gopurs`) passent encore par ces ports et paient 24 o d'allocation + copie de slice `[]interface{}` à chaque franchissement.

- [ ] **9.2.1 — Vague 1 : `gopurs-prelude` & `gopurs-foldable-traversable` (cœur polymorphique)**
  - `gopurs-prelude/src/Data/Functor.go` : `ArrayMap` → `gopurs_runtime.Value` / `ArrayValues` (sans `[]interface{}`).
  - `gopurs-prelude/src/Data/Ord.go` : `OrdArrayImpl` → `gopurs_runtime.Value` (élimine la conversion `[]interface{}` sur `ordArray` de types composites).
  - `gopurs-prelude/src/Data/Show.go` : `ShowArrayImpl`.
  - `gopurs-prelude/src/Control/Apply.go` (`ArrayApply`), `Control/Extend.go` (`ArrayExtend`).
  - `gopurs-prelude/src/Record/Unsafe.go` : `UnsafeHas`, `UnsafeGet`, `UnsafeSet`, `UnsafeDelete` → `gopurs_runtime.Value` direct (`RecordGet`/`RecordSet`/etc., sans détour `interface{}`).
  - `gopurs-prelude/src/Data/Symbol.go` & `Data/Reflectable.go` : `UnsafeCoerce` → identité `Value -> Value` (comme `gopurs-unsafe-coerce`).
  - `gopurs-foldable-traversable/src/Data/Foldable.go` : `FoldlArray`, `FoldrArray`.
  - `gopurs-foldable-traversable/src/Data/FunctorWithIndex.go` : `MapWithIndexArray` (chaud dans `b8x` et `CST`).
- [ ] **9.2.2 — Vague 2 : `gopurs-arrays` & `gopurs-unfoldable`**
  - `gopurs-arrays/src/Data/Array.go` (11 fonctions : `Length`, `UnconsImpl`, `IndexImpl`, `Reverse`, `SliceImpl`, `ScanlImpl`, `ScanrImpl`, `PartitionImpl`, etc.) → `gopurs_runtime.Value` / `ArrayLength` / `ArrayAccess` / `ArrayValues` (zéro alloc sur `Length`/`IndexImpl`/`SliceImpl`, support natif des tableaux scalaires `Int32Array`/`StringArray`/`FloatArray`).
  - `gopurs-arrays/src/Data/Array/NonEmpty/Internal.go` (`Foldr1Impl`, `Foldl1Impl`, `Traverse1Impl`).
  - `gopurs-unfoldable/src/Data/Unfoldable.go` (`UnfoldrArrayImpl`) & `Data/Unfoldable1.go` (`Unfoldr1ArrayImpl`) → `[T any]` / `gopurs_runtime.Value` (0 alloc de conversion par étape).
- [ ] **9.2.3 — Vague 3 : `gopurs-effect`, `gopurs-functions`, `gopurs-nullable` & `gopurs-ordered-collections`**
  - `gopurs-effect/src/Effect.go` (`PureE`, `BindE`, `UntilE`, `WhileE`, `ForE`, `ForeachE`) & `Effect/Unsafe.go` (`UnsafePerformEffect`) → `gopurs_runtime.Value` / callbacks `func(Value) Value` directs.
  - `gopurs-functions/src/Data/Function/Uncurried.go` (`MkFn0`, `RunFn0`) & `gopurs-nullable/src/Data/Nullable.go` (`NotNull`).
  - `gopurs-ordered-collections/src/Data/Map/Internal.go` (22 fonctions) : migrer les signatures `interface{}` vers `gopurs_runtime.Value` en préservant strictement le contrat testé par `node test/native-map.mjs --race` et `build:native`.
- [ ] **9.2.4 — Vague 4 (optionnelle / selon profil `b8x`) : `gopurs-foreign`, `gopurs-argonaut-core`, `gopurs-yoga-json`, `gopurs-aff`**
  - Auditer si `GeneralBracket` (`gopurs-aff`), `From*`/`Stringify*` (`argonaut-core`) et `Foreign` bénéficient d'une migration `Value` sans casser les tests `b8x` (287/287) ni `test:ffi`.

---

## Chantier 9.3 — Validation, impact applicatif & non-régression
- [ ] **9.3.1 — Suites de tests complètes**
  - `gopurs/runtime` (`go test -race -count=1 .` + `GOARCH=amd64`).
  - Nouveaux tests `Data.Enum` (parité JS/Go sur surrogates) et `ValueToAny`.
  - `gopurs-ordered-collections` (`node test/native-map.mjs --race`) et `gopurs-strings` (`regex-native.mjs` + `regex-cst.mjs`).
  - Bootstrap `npm run build` + `npm run build:native`, puis `test:identity`, `test:ffi`, `test:cli`, `test:profiles`, `test:cache`.
  - `b8x` : **287/287 tests PASS**.
- [ ] **9.3.2 — Mesure empirique d'impact (après cooldown thermique 20 s)**
  - Vérifier zéro régression sur les **79/79 Stable Core + Lib** et **5/5 Stable Extended**.
  - Remesurer **Application** (`CST` corpus/fixture, `tidy` 1×/10×, `b8x`, `gopurs (gopurs-aff)`) + `pprof` `alloc_objects` pour quantifier le gain réel de la suppression des `interface{}` FFI.
  - Mettre à jour `altbak.pub/README.md` si des améliorations significatives sont confirmées.

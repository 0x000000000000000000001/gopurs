# Plan : Fallback FFI JS isolé et supprimable pour `gopurs`

## Objectif et principes directeurs

Permettre aux utilisateurs de `gopurs` d'exécuter leurs FFI `.js` existantes (écosystème PureScript accumulé depuis 2013 + paquets `npm`) **sans bloquer la migration**, tout en respectant trois règles strictes :

1. **Fast path natif prioritaire :** dès qu'un `.go` natif existe (`gopurs-*` ou fichier adjacent), il est utilisé sans aucun changement ni surcoût.
2. **Zéro impact sur les projets 100 % Go :** si aucun module du build n'utilise de fallback JS, aucun code runtime JS et aucune dépendance supplémentaire ne sont émis dans le projet Go généré.
3. **100 % isolé et supprimable en un commit :** aucune fuite du concept JS dans `mu`, `purescript-backend-optimizer`, le codegen Go principal ni `runtime/runtime.go`.

## Point d'accroche unique dans `gopurs`

La frontière existe déjà dans `src/Gopurs/Driver/Output.purs` (`renderFfiModule`, branche `Nothing` quand aucun `.go` n'est trouvé).

Surface totale à ajouter (et à effacer le jour où l'on veut tout retirer) :

- `src/Gopurs/JsFfi/` : résolution du `.js` adjacent, génération du `<goName>_ffi.go` synthétique à partir des types TAST, diagnostic de fin de build.
- `runtime/jsffi/` : package Go optionnel `gopurs/output/gopurs_jsffi`, copié uniquement quand au moins 1 module utilise le fallback JS.
- ~10 lignes de câblage :
  - flag CLI `--js-ffi=off|node|embedded` (défaut `off` pendant la mise au point) ;
  - branche fallback dans `src/Gopurs/Driver/Output.purs` quand `ffi == Nothing` ;
  - copie conditionnelle de `runtime/jsffi/` dans `writeRuntime`.

**Test de supprimabilité :** `rm -rf src/Gopurs/JsFfi runtime/jsffi` + retrait des 3 points de câblage = retour à l'état initial sans toucher au reste du compilateur.

## Architecture : 1 interface Go, 2 moteurs derrière

Tous les wrappers générés `<goName>_ffi.go` appellent une unique petite interface Go (`gopurs_jsffi.Bridge`) :

- `LoadModule(modID, absPath string) error`
- `Call(modID, export string, args ...any) (any, error)`
- `CallAsync(ctx, modID, export string, args ...any) (any, error)` (pour `EffectFnAff` et `Promise`)
- `ReleaseHandle(id uint64)`
- `Close() error`

Deux implémentations interchangeables derrière ce contrat :

### Mode 1 (prioritaire) : `--js-ffi=node` (compatibilité JS / npm maximale)

Un worker Node.js (ou Bun) lancé à la demande par le binaire Go, connecté par IPC binaire (stdio ou Unix domain socket avec framing binaire pour transférer `[]byte`/`Buffer` sans surcoût base64).

- **Pourquoi en premier :** ~200 lignes de Go + ~150 lignes de JS, zéro polyfill à maintenir, et **compatibilité quasi 100 %** avec l'écosystème réel (`node:*`, `npm`, `Intl`, Top-Level `await`, `import()` dynamique, ESM/CJS, `xxhash-wasm`, et addons C++ `.node` comme `sharp`, `pg`, `amqplib`, `@aws-sdk/*`, `jsdom`, `mammoth`).
- **Compromis :** requiert `node` sur la machine tant qu'il reste au moins une FFI JS active ; latence IPC (~20 à 50 µs par appel). Dès que les FFI chaudes sont portées en `.go`, le worker disparaît.

### Mode 2 (phase ultérieure) : `--js-ffi=embedded` (binaire unique pur Go, zéro Node.js)

Moteur JS pur Go (`CGO_ENABLED=0`) embarqué dans le binaire généré (`sobek` ou `wazero` + QuickJS-NG Wasm), pour les FFI JS pures du Registry PureScript sans API `node:*` ni addons C++.

- **Usage :** permet un binaire autonome sans Node.js pour les projets dont les FFI JS manquantes ne font que du calcul pur, regex, dates, parsing ou petites libs `npm` pure JS (bundlées au build).
- **Évite le piège des polyfills :** si un `.js` importe `node:*` ou un addon C++, le compilateur avertit clairement et oriente vers `--js-ffi=node` ou un port `.go`.

## Contrat de génération piloté par le TAST

Pour chaque `foreign import name :: Type` d'un module en fallback JS, `Gopurs.JsFfi` génère directement le binding `_Gopurs_<Mod>_<Name>` en utilisant les types complets du TAST :

- [ ] **Primitives :** `Int` (`int64`), `Number` (`float64`), `Boolean` (`bool`), `String` (`string`), `Char` (`rune`).
- [ ] **Collections :** `Array a` (`[]T` / `[]Value`), `Foreign.Object` (`map[string]Value`).
- [ ] **Records :** struct Go typé / `RecordDict` <-> objet JS (noms de champs exacts via le TAST).
- [ ] **Binaire :** `Node.Buffer` / `ArrayBuffer` / `Uint8Array` <-> `[]byte` (transport binaire direct sans base64).
- [ ] **Types opaques (`foreign import data Handle :: Type`) :** table d'IDs `Map<uint64, any>` côté JS + struct `jsffi.Handle{ID uint64}` côté Go. Les pools DB (`pg.Pool`), clients (`S3Client`), `RegExp`, `Date` ou instances npm restent vivants côté JS sans jamais être sérialisés.
- [ ] **Fonctions curriées, `FnN` et callbacks réentrants :**
  - appel currié JS (`fn(a)(b)`) ou non currié (`Fn2`/`Fn3` -> `fn(a, b)`) déduit automatiquement du type TAST ;
  - fonctions PureScript passées en argument à une FFI JS (ex. `Just`, `Nothing`, `Left`, `Right`, prédicats, callbacks) enregistrées par ID côté Go et rappelables de façon réentrante depuis JS.
- [ ] **Effets synchrones (`Effect a`) :** thunk Go `func() T` qui exécute le thunk JS `() => ...` au moment de l'exécution de l'effet.
- [ ] **Asynchrone (`EffectFnAff a` et `Effect (Promise a)`) :**
  - `EffectFnAff` (`(onError, onSuccess) => canceler`) relié directement aux fibers `gopurs-aff`, y compris la propagation de l'annulation (`canceler`) ;
  - `Promise a` (ex. fonctions `async () => ...`) attendu côté worker et résolu/rejeté côté Go.
- [ ] **Concurrence Go (`Aff` / goroutines) :** requêtes multiplexées par `reqID` sur le worker JS mono-thread (mode Node) ou via une goroutine acteur dédiée (mode embarqué), sans data race.

## Cas limites identifiés sur `b8x` (audit empirique)

L'audit des 53 `.js` de `b8x/src` met en évidence 4 cas réels à traiter proprement :

1. **Modules navigateur / DOM morts côté serveur** (`Inter/Ui/**`, `BroadcastChannel`, `Storage/Local`, `Dom.js`, etc.) : chargement **paresseux** (lazy) des modules `.js` côté worker (au premier appel d'un binding du module, pas au démarrage du binaire) pour ne jamais planter sur `window`/`document` si un module UI est dans le graphe de compilation mais jamais appelé par le serveur.
2. **Top-Level `await` et `import()` dynamique** (`Polyfill.js`, `Hash.js`, `Docx.js`, `Unzip.js`, `Encode.js`) : gérés nativement par le chargement ESM `await import(pathToFileURL(...))` du worker Node.js.
3. **Imports relatifs vers d'autres modules PureScript compilés en JS** (`import { isNode } from '../Util.Runtime/index.js'` dans `Path.js`, `Encode.js`, `Http.js`, et `import('../Affjax.Node/index.js')` dans `Http.js`) :
   - détecter explicitement les imports relatifs vers `../<ModulePS>/index.js` lors de l'analyse statique du `.js` ;
   - émettre un diagnostic clair (ou permettre un mapping / shim minimal de constantes simples, et signaler quand un port `.go` est requis comme `Http.js` -> `Affjax`).
4. **Visibilité et traçabilité :** résumé concis en fin de build (`[js-ffi] N modules using JS fallback: ...`) et option `--strict-ffi` / `--js-ffi=off` pour interdire tout fallback en production une fois la migration terminée.

## Jalons d'implémentation

- [ ] **M1 : Squelette isolé et protocole IPC (`--js-ffi=node`)**
  - Créer `runtime/jsffi/` (protocole binaire longueur + MessagePack/CBOR ou binaire maison, multiplexage `reqID`, gestion des handles opaques, cycle de vie propre du process enfant Node sur sortie/signal).
  - Créer `src/Gopurs/JsFfi/` + branche dans `Output.purs` (1 seul point d'entrée).
  - Valider qu'avec `--js-ffi=off`, les binaires générés sont strictement identiques octet par octet.
- [ ] **M2 : Marshalling TAST complet (sync + callbacks + `Effect`)**
  - Primitives, records, arrays, `[]byte`, handles opaques, fonctions curriées/`FnN`, callbacks réentrants (`Just`/`Nothing`/`Left`/`Right`), `Effect`.
  - Suite de fixtures dédiée (dont `Util/Json/TaggedSum.js`, `Util/Cookie/Cookie.js`, `Util/Type/Ulid.js`, `Util/Html/Clean/Render/WpAutop/WpAutop.js`).
- [ ] **M3 : Async (`EffectFnAff` + `Promise` + cancellation) et chargement lazy**
  - Pont `EffectFnAff` <-> `gopurs-aff` avec annulation.
  - Chargement paresseux des modules `.js` + support Top-Level `await`.
  - Valider sur de vraies FFI serveur de `b8x` sans `.go` (`Postgres.js`, `Hash.js`, `Paseto.js`, `Docx.js`, `Watermark.js`).
- [ ] **M4 : Validation sur `b8x` (sans `.go`) et packages Registry**
  - Tester le build et l'exécution de `b8x` `Test.Main` en retirant progressivement les `.go` applicatifs, mesurer la couverture réelle et lister les seuls cas qui demandent un `.go` (ex. imports croisés `../Affjax.Node/index.js`).
  - Tester 10 packages PureScript du Registry sans port `gopurs-*`.
- [ ] **M5 (optionnel) : Mode `--js-ffi=embedded` (binaire unique pur Go)**
  - Implémenter `jsffi.Bridge` sur `sobek` ou `wazero` + QuickJS-NG pour les FFI JS pures (zéro Node.js, `CGO_ENABLED=0`), avec détection statique des imports `node:*` / addons natifs.

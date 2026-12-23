# PureScript libraries (`gopurs-*`)

`gopurs` supports two kinds of PureScript packages:

- **Pure PureScript libraries** (no `foreign import`, or only unused/compiler-intrinsic foreign imports): work out of the box from the standard PureScript Registry with no override.
- **Libraries with JavaScript FFI** (such as `prelude`, `effect`, `console`, `arrays`, `strings`, `aff`, `argonaut-core`, `node-*`): need their corresponding `gopurs-*` Go port declared under `workspace.extraPackages` in `spago.yaml`.

<!-- gopurs:source-version:start -->
For installation, start with the [latest published release](https://github.com/0x000000000000000000001/gopurs/releases/latest)
and the guides at its tag. This guide targets the version in this checkout:
`gopurs@1.8.0`.
<!-- gopurs:source-version:end -->

## How to wire libraries in your project

### Option A: Spago workspace (recommended for real apps)

Add the `gopurs-*` overrides under `workspace.extraPackages` in `spago.yaml` using the pinned revisions below, then run `spago fetch` once to populate `.spago/` and `spago.lock`:

```bash
spago fetch
gopurs --main Main -o app
```

Key points:

- You do **not** need `spago build` or a custom `purs` fork: `gopurs` reads `spago.lock` and compiles all modules in memory with its embedded `mu` frontend.
- Include transitive FFI dependencies in `workspace.extraPackages` (for example, `strings` depends on `prelude` and `arrays`). Spago only fetches `extraPackages` entries that appear in your transitive `dependencies`, so you can safely paste the full block below or only the subset your project reaches.
- You do not need to guess missing ports: compiling with `--main <Module>` validates reachability upfront and reports every missing Go FFI binding with its module, symbol, and expected `.go` path.
- External Go modules required by a port (such as `github.com/dlclark/regexp2` for `gopurs-strings`) are declared in the port's `go-dependencies.json` and wired into `output/go.mod` automatically.

### Option B: Local `path:` checkouts (zero Node.js, zero Spago)

Clone the needed `gopurs-*` repositories beside your project and point `workspace.extraPackages.<name>.path` at them (see [Quickstart Option A](quickstart.md#option-a-pure-standalone-still-zero-nodejs-and-zero-spago)).

> **Note on transitive dependencies without `spago.lock`:** `prelude`, `effect`, and `console` have no external PureScript dependencies, so cloning just those three works standalone. If you add a library that depends on pure PureScript packages (such as `maybe`, `either`, or `tuples`) without a `spago.lock`, you must also clone and list those pure dependencies under `workspace.extraPackages.*.path`. For larger dependency graphs, use Option A (`spago fetch`) so Spago resolves pure Registry packages automatically.

## Available `gopurs-*` ports

<!-- gopurs:libraries-catalog:start -->
Pinned revisions for `v1.8.0` from [`bootstrap-sources.json`](https://github.com/0x000000000000000000001/gopurs/blob/v1.8.0/bootstrap-sources.json) (52 ports):

<details>
<summary>Copy-pasteable <code>workspace.extraPackages</code> snippet (all 52 ports)</summary>

```yaml
workspace:
  packageSet:
    registry: 77.10.1
  extraPackages:
    aff:
      git: https://github.com/0x000000000000000000001/gopurs-aff.git
      ref: 805c9e5f0b9ffc9e2e97c1828fbcddc7cf1ce3cd
    argonaut-codecs:
      git: https://github.com/0x000000000000000000001/gopurs-argonaut-codecs.git
      ref: 1f58c59815897dca7a54ed33424bdd2cb2262ed5
    argonaut-core:
      git: https://github.com/0x000000000000000000001/gopurs-argonaut-core.git
      ref: 724130cb57bca44428d2933b2f522fe765893508
    arrays:
      git: https://github.com/0x000000000000000000001/gopurs-arrays.git
      ref: 720a909dcd1b1fd4eb66006f45cc9bb499637ff4
    assert:
      git: https://github.com/0x000000000000000000001/gopurs-assert.git
      ref: 8ca1f2dee28a1a7ec0a21bbccd99ad6b29ab17e8
    avar:
      git: https://github.com/0x000000000000000000001/gopurs-avar.git
      ref: a7da28127a5e81b8f038601500f79b6ebfd83553
    catenable-lists:
      git: https://github.com/0x000000000000000000001/gopurs-catenable-lists.git
      ref: 96f6ba0b5e860932cd21177e35a37613d527616a
    console:
      git: https://github.com/0x000000000000000000001/gopurs-console.git
      ref: 11a83f655258911dc2df6af6df1b7eaf3c64f883
    datetime:
      git: https://github.com/0x000000000000000000001/gopurs-datetime.git
      ref: b8822b2638a1abe96a44e9be17710ae78a210009
    effect:
      git: https://github.com/0x000000000000000000001/gopurs-effect.git
      ref: 13ac74b17d6b7951c197108203f5478b0a3f5b00
    enums:
      git: https://github.com/0x000000000000000000001/gopurs-enums.git
      ref: 85623289bd10c85171c6c82674aaaef346ac006f
    exceptions:
      git: https://github.com/0x000000000000000000001/gopurs-exceptions.git
      ref: bc180b56f6163a1c096d8831de4a6c5acc04725a
    foldable-traversable:
      git: https://github.com/0x000000000000000000001/gopurs-foldable-traversable.git
      ref: 217c3504f89fcf8a1c63bce5d0aabcd78dd71fb1
    foreign:
      git: https://github.com/0x000000000000000000001/gopurs-foreign.git
      ref: df6ba57626b74f3661ae5ea2029f20934fefc100
    foreign-object:
      git: https://github.com/0x000000000000000000001/gopurs-foreign-object.git
      ref: 396f5a2338d71794567c535b07c7bbdc4fa7e2d6
    free:
      git: https://github.com/0x000000000000000000001/gopurs-free.git
      ref: d1e12fa84e8b7137000bada60aef09a25e9450c9
    functions:
      git: https://github.com/0x000000000000000000001/gopurs-functions.git
      ref: 383f32580d6f70e25aa1b1977afbfc0663f5c074
    integers:
      git: https://github.com/0x000000000000000000001/gopurs-integers.git
      ref: 0797ead091dbdd167d7716ba237b49af3eff002c
    js-bigints:
      git: https://github.com/0x000000000000000000001/gopurs-js-bigints.git
      ref: 87cc1103432809d54036e3f940b05ca51d14697b
    js-date:
      git: https://github.com/0x000000000000000000001/gopurs-js-date.git
      ref: ee11f0952215831ec0be47cac1227d9f7cca9b01
    js-promise:
      git: https://github.com/0x000000000000000000001/gopurs-js-promise.git
      ref: cb3b40d7568ec23a7a428b0ee0924d864b9a3fe8
    js-promise-aff:
      git: https://github.com/0x000000000000000000001/gopurs-js-promise-aff.git
      ref: b275b60e2eb8493db0e9951c215edeee3025e230
    js-uri:
      git: https://github.com/0x000000000000000000001/gopurs-js-uri.git
      ref: 282bd9461b033b7de7c8b45c07f207513f9d7a26
    lazy:
      git: https://github.com/0x000000000000000000001/gopurs-lazy.git
      ref: 0e2bd49eb84ef3609857d9c22b3cb60bed5604ea
    node-buffer:
      git: https://github.com/0x000000000000000000001/gopurs-node-buffer.git
      ref: bc74e0a16c0a13a1525326beb1bb3aeae6007e0a
    node-event-emitter:
      git: https://github.com/0x000000000000000000001/gopurs-node-event-emitter.git
      ref: 10da6278b9f4a4b6e61b817367d69b90a40224f7
    node-fs:
      git: https://github.com/0x000000000000000000001/gopurs-node-fs.git
      ref: bc5b64ec8276fa006af9743fd0ec4dc85228fbc4
    node-http:
      git: https://github.com/0x000000000000000000001/gopurs-node-http.git
      ref: 4b0b14e72282d30c48a13e6c618b0b788b9dfef8
    node-net:
      git: https://github.com/0x000000000000000000001/gopurs-node-net.git
      ref: 96ee9ce679b6464387ac39942f4bed24dceeba6b
    node-path:
      git: https://github.com/0x000000000000000000001/gopurs-node-path.git
      ref: bc938a7bc8127a83540bbe361955e3ff64b45790
    node-process:
      git: https://github.com/0x000000000000000000001/gopurs-node-process.git
      ref: 553d80f204afd3df2a24ab0acc538a5f5c001c4b
    node-streams:
      git: https://github.com/0x000000000000000000001/gopurs-node-streams.git
      ref: da006588dd67e5940990145b87579bc59ec91fa4
    now:
      git: https://github.com/0x000000000000000000001/gopurs-now.git
      ref: b02482e51ef998d1c96e2fc2c10fe04296381e67
    nullable:
      git: https://github.com/0x000000000000000000001/gopurs-nullable.git
      ref: c7c6d111919e6e9616b631763cd3f553ee507147
    numbers:
      git: https://github.com/0x000000000000000000001/gopurs-numbers.git
      ref: f057ff50dcfe426c92f6759bbdd974ec62109012
    ordered-collections:
      git: https://github.com/0x000000000000000000001/gopurs-ordered-collections.git
      ref: 2e298e1b0ccca10e99857ff4f55c70a98fcb3450
    partial:
      git: https://github.com/0x000000000000000000001/gopurs-partial.git
      ref: cfa8f0fa7cff124869594aec356e69ab239db5c8
    prelude:
      git: https://github.com/0x000000000000000000001/gopurs-prelude.git
      ref: 0e1a4c232ab4640f0ba004dc6026daa9ebaee4e0
    quickcheck:
      git: https://github.com/0x000000000000000000001/gopurs-quickcheck.git
      ref: 306daa868187fdbffaeca4150b2152d388a616a8
    random:
      git: https://github.com/0x000000000000000000001/gopurs-random.git
      ref: 6607afa28b81779109f811c3bdc9101731f53161
    record:
      git: https://github.com/0x000000000000000000001/gopurs-record.git
      ref: 660f01d35a1ddb76b3f91bbd5b1f58dcd7cf9182
    refs:
      git: https://github.com/0x000000000000000000001/gopurs-refs.git
      ref: a6646e2690665fdb3f07e80fdaef23a112d55da4
    run:
      git: https://github.com/0x000000000000000000001/gopurs-run.git
      ref: b5353116ee5cb3d62647eba8998a498f1b406a86
    spec:
      git: https://github.com/0x000000000000000000001/gopurs-spec.git
      ref: 65af5f19443ec4586c2ce3749a22c5a4aa3a225c
    st:
      git: https://github.com/0x000000000000000000001/gopurs-st.git
      ref: 5df6ab010cf6c30a1fdb92a458ba3acff48090d0
    strings:
      git: https://github.com/0x000000000000000000001/gopurs-strings.git
      ref: a6b50760b7f03eda6e566fbff5cd823eeb9f9c8f
    strings-extra:
      git: https://github.com/0x000000000000000000001/gopurs-strings-extra.git
      ref: 447838a93161e55bba96e37d986aa07ded0c9881
    unfoldable:
      git: https://github.com/0x000000000000000000001/gopurs-unfoldable.git
      ref: 05d2aeabcd9dcfe8fdf5d25f9811de9c81ddc4ce
    unsafe-coerce:
      git: https://github.com/0x000000000000000000001/gopurs-unsafe-coerce.git
      ref: b84659c1e21d274e7c18c4d1a09e687c914abb36
    uuid:
      git: https://github.com/0x000000000000000000001/gopurs-uuid.git
      ref: 0e3cd4a5829d6d42abb2dfd780f40b0616429b62
    variant:
      git: https://github.com/0x000000000000000000001/gopurs-variant.git
      ref: 06e6b2aa7adb265a2d5cf52fb966fa793389d8af
    yoga-json:
      git: https://github.com/0x000000000000000000001/gopurs-yoga-json.git
      ref: d6ae1cec66d4078adb208785cc02a60fdd9642d6
```

</details>

| Package | Repository | Pinned commit |
| --- | --- | --- |
| `aff` | [gopurs-aff](https://github.com/0x000000000000000000001/gopurs-aff) | `805c9e5f0b9f` |
| `argonaut-codecs` | [gopurs-argonaut-codecs](https://github.com/0x000000000000000000001/gopurs-argonaut-codecs) | `1f58c5981589` |
| `argonaut-core` | [gopurs-argonaut-core](https://github.com/0x000000000000000000001/gopurs-argonaut-core) | `724130cb57bc` |
| `arrays` | [gopurs-arrays](https://github.com/0x000000000000000000001/gopurs-arrays) | `720a909dcd1b` |
| `assert` | [gopurs-assert](https://github.com/0x000000000000000000001/gopurs-assert) | `8ca1f2dee28a` |
| `avar` | [gopurs-avar](https://github.com/0x000000000000000000001/gopurs-avar) | `a7da28127a5e` |
| `catenable-lists` | [gopurs-catenable-lists](https://github.com/0x000000000000000000001/gopurs-catenable-lists) | `96f6ba0b5e86` |
| `console` | [gopurs-console](https://github.com/0x000000000000000000001/gopurs-console) | `11a83f655258` |
| `datetime` | [gopurs-datetime](https://github.com/0x000000000000000000001/gopurs-datetime) | `b8822b2638a1` |
| `effect` | [gopurs-effect](https://github.com/0x000000000000000000001/gopurs-effect) | `13ac74b17d6b` |
| `enums` | [gopurs-enums](https://github.com/0x000000000000000000001/gopurs-enums) | `85623289bd10` |
| `exceptions` | [gopurs-exceptions](https://github.com/0x000000000000000000001/gopurs-exceptions) | `bc180b56f616` |
| `foldable-traversable` | [gopurs-foldable-traversable](https://github.com/0x000000000000000000001/gopurs-foldable-traversable) | `217c3504f89f` |
| `foreign` | [gopurs-foreign](https://github.com/0x000000000000000000001/gopurs-foreign) | `df6ba57626b7` |
| `foreign-object` | [gopurs-foreign-object](https://github.com/0x000000000000000000001/gopurs-foreign-object) | `396f5a2338d7` |
| `free` | [gopurs-free](https://github.com/0x000000000000000000001/gopurs-free) | `d1e12fa84e8b` |
| `functions` | [gopurs-functions](https://github.com/0x000000000000000000001/gopurs-functions) | `383f32580d6f` |
| `integers` | [gopurs-integers](https://github.com/0x000000000000000000001/gopurs-integers) | `0797ead091db` |
| `js-bigints` | [gopurs-js-bigints](https://github.com/0x000000000000000000001/gopurs-js-bigints) | `87cc11034328` |
| `js-date` | [gopurs-js-date](https://github.com/0x000000000000000000001/gopurs-js-date) | `ee11f0952215` |
| `js-promise` | [gopurs-js-promise](https://github.com/0x000000000000000000001/gopurs-js-promise) | `cb3b40d7568e` |
| `js-promise-aff` | [gopurs-js-promise-aff](https://github.com/0x000000000000000000001/gopurs-js-promise-aff) | `b275b60e2eb8` |
| `js-uri` | [gopurs-js-uri](https://github.com/0x000000000000000000001/gopurs-js-uri) | `282bd9461b03` |
| `lazy` | [gopurs-lazy](https://github.com/0x000000000000000000001/gopurs-lazy) | `0e2bd49eb84e` |
| `node-buffer` | [gopurs-node-buffer](https://github.com/0x000000000000000000001/gopurs-node-buffer) | `bc74e0a16c0a` |
| `node-event-emitter` | [gopurs-node-event-emitter](https://github.com/0x000000000000000000001/gopurs-node-event-emitter) | `10da6278b9f4` |
| `node-fs` | [gopurs-node-fs](https://github.com/0x000000000000000000001/gopurs-node-fs) | `bc5b64ec8276` |
| `node-http` | [gopurs-node-http](https://github.com/0x000000000000000000001/gopurs-node-http) | `4b0b14e72282` |
| `node-net` | [gopurs-node-net](https://github.com/0x000000000000000000001/gopurs-node-net) | `96ee9ce679b6` |
| `node-path` | [gopurs-node-path](https://github.com/0x000000000000000000001/gopurs-node-path) | `bc938a7bc812` |
| `node-process` | [gopurs-node-process](https://github.com/0x000000000000000000001/gopurs-node-process) | `553d80f204af` |
| `node-streams` | [gopurs-node-streams](https://github.com/0x000000000000000000001/gopurs-node-streams) | `da006588dd67` |
| `now` | [gopurs-now](https://github.com/0x000000000000000000001/gopurs-now) | `b02482e51ef9` |
| `nullable` | [gopurs-nullable](https://github.com/0x000000000000000000001/gopurs-nullable) | `c7c6d111919e` |
| `numbers` | [gopurs-numbers](https://github.com/0x000000000000000000001/gopurs-numbers) | `f057ff50dcfe` |
| `ordered-collections` | [gopurs-ordered-collections](https://github.com/0x000000000000000000001/gopurs-ordered-collections) | `2e298e1b0ccc` |
| `partial` | [gopurs-partial](https://github.com/0x000000000000000000001/gopurs-partial) | `cfa8f0fa7cff` |
| `prelude` | [gopurs-prelude](https://github.com/0x000000000000000000001/gopurs-prelude) | `0e1a4c232ab4` |
| `quickcheck` | [gopurs-quickcheck](https://github.com/0x000000000000000000001/gopurs-quickcheck) | `306daa868187` |
| `random` | [gopurs-random](https://github.com/0x000000000000000000001/gopurs-random) | `6607afa28b81` |
| `record` | [gopurs-record](https://github.com/0x000000000000000000001/gopurs-record) | `660f01d35a1d` |
| `refs` | [gopurs-refs](https://github.com/0x000000000000000000001/gopurs-refs) | `a6646e269066` |
| `run` | [gopurs-run](https://github.com/0x000000000000000000001/gopurs-run) | `b5353116ee5c` |
| `spec` | [gopurs-spec](https://github.com/0x000000000000000000001/gopurs-spec) | `65af5f19443e` |
| `st` | [gopurs-st](https://github.com/0x000000000000000000001/gopurs-st) | `5df6ab010cf6` |
| `strings` | [gopurs-strings](https://github.com/0x000000000000000000001/gopurs-strings) | `a6b50760b7f0` |
| `strings-extra` | [gopurs-strings-extra](https://github.com/0x000000000000000000001/gopurs-strings-extra) | `447838a93161` |
| `unfoldable` | [gopurs-unfoldable](https://github.com/0x000000000000000000001/gopurs-unfoldable) | `05d2aeabcd9d` |
| `unsafe-coerce` | [gopurs-unsafe-coerce](https://github.com/0x000000000000000000001/gopurs-unsafe-coerce) | `b84659c1e21d` |
| `uuid` | [gopurs-uuid](https://github.com/0x000000000000000000001/gopurs-uuid) | `0e3cd4a5829d` |
| `variant` | [gopurs-variant](https://github.com/0x000000000000000000001/gopurs-variant) | `06e6b2aa7adb` |
| `yoga-json` | [gopurs-yoga-json](https://github.com/0x000000000000000000001/gopurs-yoga-json) | `d6ae1cec66d4` |
<!-- gopurs:libraries-catalog:end -->

## Contributing or testing library ports

To clone and test the `gopurs-*` library family locally against a compiler checkout, see [Development: Libraries](development.md#libraries).

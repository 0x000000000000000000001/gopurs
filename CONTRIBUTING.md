# Contributing

Thanks for helping with gopurs. The project is in public beta (`1.x`); small,
tested changes with clear evidence are preferred over broad refactors.
AI-assisted contributions are welcome as long as they are reviewed, tested, and
backed by concrete verification.

By participating, you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Development setup

Application users only need the standalone `gopurs` binary and Go `1.27+`
([quickstart](docs/quickstart.md)). For compiler development and running the
full repository test suites:

- Go `1.27.0+` (and Git / Bash);
- Node.js `24.8.0` (see `.nvmrc`) for the JavaScript host bundle (`bin/gopurs.js`)
  and Node test runners;
- Optional: the typed PureScript compiler fork (`GOPURS_PURS`) and Spago `1.0.x`
  for legacy `--from-corefn` fixture/snapshot suites.

Install compiler development dependencies and rebuild hosts:

```bash
npm ci                                      # Build bin/gopurs.js
bash tools/bootstrap-selfhosted.sh --install # Self-host bin/gopurs-native (pure Go, 2-stage fixed point)
```

To fetch the pinned `gopurs-*` Go library checkouts next to this repository:

```bash
./bin/setup --core
```

`bin/setup` preserves existing checkouts.

## Checks

Start with the checks that do not need a full library corpus:

```bash
npm run test:ffi
npm run test:launcher
npm run test:package
```

With the typed compiler and library checkouts available, run the broader suites
listed in `package.json` (`test:cli`, `test:profiles`, `test:cache`,
`test:runner`, and the Go tests under `tools/build-cache` and `tools/c1c`).

For compiler changes, compare generated Go on a frozen TAST corpus and run the
relevant fixture suite. A change that alters generated output must update the
corresponding snapshots and explain the intended difference.

## Vocabulary and module map

- [docs/internals/naming.md](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/internals/naming.md) is the normative glossary: one concept, one
  word. Phases are verbs, data are nouns, proofs are adjectives. Read it before
  naming a module, a function or a field.
- [docs/internals/module-map.md](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/internals/module-map.md) is the source of truth for module
  responsibilities, target phases and allowed dependencies. Add or update the
  matching row in the same commit as a module change.
- The target phases are **Driver**, **Prepare**, **Rewrite**, **Emit**,
  **Cache**, **Host** and **Runtime**. Existing modules still include older
  names: `Driver.Prepare` prepares, the rewrite passes transform, `CodeGen`
  emits and `Driver.Output` writes. Name new code after the phase responsible
  for its work; the module map records how existing modules fit those phases.
- A move is a separate pull request from a rename or a behaviour change. Move
  the `.purs` file and its `.go`/`.js` companions together, update every
  import and path, and never update a snapshot to justify a move.
- Generated Go identifiers are a public contract. Do not rename them during
  cleanup.

## Code and documentation

- Follow the style of the surrounding module and keep responsibilities in the
  phase described by the module map.
- Keep public documentation in English. Historical campaign notes may use their
  original language. Use the vocabulary from `docs/internals/naming.md` in normative
  documents and link to `docs/internals/module-map.md` instead of duplicating the module
  list.
- Do not commit generated output, caches, benchmark workspaces, logs or
  platform binaries.
- Do not add a runtime dependency without updating the license inventory.
- Update `CHANGELOG.md` for user-visible behavior.
- Update `docs/publication-scope.md` when a public compatibility commitment
  changes.

## Benchmarks

Read the [benchmark protocol](docs/benchmark-protocol.md) before publishing a
number. Include the host, toolchain, corpus, cache state, worker settings,
sample count and raw data. Do not present a backend-only result as an
application runtime result.

## Pull requests

A pull request should include:

- the problem and the chosen scope;
- the commands and results used to validate it;
- generated-output or snapshot changes;
- compatibility or migration impact;
- documentation and changelog updates when relevant.

Security reports must follow [SECURITY.md](SECURITY.md), not the public issue
tracker.

## License

Contributions are accepted under the repository's MIT License. By submitting a
change, you confirm that you have the right to license it under those terms.

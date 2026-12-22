# Documentation

Choose a guide for your task. These pages describe this checkout; for a published
release, use the documentation at its tag.

## Using gopurs

| Task | Guide |
| --- | --- |
| Install gopurs and build a first application | [Quickstart](quickstart.md) |
| Use PureScript libraries (`gopurs-*` ports & `extraPackages`) | [Libraries](libraries.md) |
| Move an existing JS project to Go | [Migration](migration.md#from-a-javascript-project) |
| Write a Go foreign function | [Go FFI](ffi-idiomatic.md) |
| Browse minimal examples (with and without FFI) | [Hello World](../examples/hello-world/README.md), [Hello FFI](../examples/hello-ffi/README.md) ([all examples](../examples/README.md)) |
| Follow a complete HTTP/JSON/SQLite example | [Task list API](../examples/task-list-api/README.md) |
| Find a command, flag (`--watch`, `-o`, `init`), or setting | [CLI reference](cli.md) |
| Understand automatic 3-tier CPU and zero-CGo GPU routing | [Adaptive CPU and GPU routing](adaptive-routing.md) |
| Fix an error or check support | [Troubleshooting](troubleshooting.md), [limitations](limitations.md) |
| Use Nix (optional reproducible dev shell) | [Nix guide](nix.md) |

## Development and releases

For contributors changing the compiler or its library ports:

| Task | Guide |
| --- | --- |
| Build a compiler host | [Bootstrap](bootstrap.md) |
| Develop a library, FFI or runtime change | [Development](development.md) |
| Choose and run checks | [Testing](testing.md) |
| Measure a change or run CI guardrails | [Benchmark protocol](benchmark-protocol.md), [release benchmark runner](release-benchmark.md), [testing guardrails](testing.md#benchmark-and-compile-guardrails) |
| Publish a version | [Release quickstart](release-quickstart.md) |
| Check publication requirements or recover a release | [Detailed release reference](release.md) |
| Review supported interfaces and source pins | [Publication scope](publication-scope.md), [library source review](library-source-audit.md) |

## Compiler internals

These are **technical references for compiler maintainers**. Start with the
[architecture overview](architecture-overview.md); open a contract page when
changing that part of the implementation.

| Area | Reference |
| --- | --- |
| Pipeline and code locations | [Architecture](internals/architecture.md), [module map](internals/module-map.md), [naming](internals/naming.md) |
| Caching and scheduling | [Build cache](internals/build-cache.md), [parallel preparation](internals/parallel-preparation.md), [parallel emission](internals/parallel-emission.md) |
| Go output and runtime boundary | [Go AST/printer](internals/go-ast-printer.md), [runtime/FFI contracts](internals/runtime-ffi-contracts.md), [closure lifetime](internals/runtime-closures.md) |
| Loops and allocation | [ADT reuse](internals/adt-reuse.md), [array round-trips](internals/array-roundtrip.md), [function fusion](internals/function-fusion.md), [Int32 loops](internals/int32-loops.md) |
| JSON | [Decoders](internals/json-decoder-optimizations.md), [record plans](internals/json-record-plans.md), [traversals](internals/json-traversals.md) |
| Representations | [Record workers](internals/native-record-workers.md), [shared containers](internals/shared-container-layouts.md), [packed strings](internals/packed-strings.md) |

## Historical records

- [Quality record (0.1.0 to 1.x)](archive/quality-0.1.0.md): dated qualification
  evidence and release audit notes (not a guarantee about an untested checkout).
- Older designs, FFI migration baselines, checklists and campaign logs remain in
  [Git history](https://github.com/0x000000000000000000001/gopurs/tree/v1.0.0-rc.1/docs).

## Keeping these guides current

Keep user guides short and task-oriented. Name the audience of technical
references; keep dated evidence distinct from current instructions. Preserve
commands, contracts and proof data when simplifying prose.

Link new pages here and run `npm run check:docs` to check links, anchors, packaged
files and module-map coverage. Use the [polypurs README](https://github.com/0x000000000000000000001/polypurs#go)
as the official performance baseline.

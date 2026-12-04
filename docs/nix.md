# Nix installation and development

> [!NOTE]
> **Nix is optional for application developers.** The standalone `gopurs`
> native binary embeds the `mu` PureScript frontend and PBO optimizer — see the
> [Quickstart](quickstart.md) to install it in one command with only Go
> required. Use this flake when you want a reproducible Nix development shell
> for compiler work, CI parity, or legacy `--from-corefn` workflows.

The flake exposes packages, executable apps, application and development shells,
and checks for `x86_64-linux`, `aarch64-linux` and `aarch64-darwin`. Its inputs are fixed by
`flake.lock`; it does not read a sibling compiler checkout or an existing
gopurs binary.

Intel Macs (`x86_64-darwin`) are not included in this flake or the release
qualification. The supported macOS host is Apple Silicon (`aarch64-darwin`).

| You need… | Use |
| --- | --- |
| The installed JavaScript backend | [Install or run the backend](#install-or-run-the-backend) |
| Tools for a PureScript application | [Application shell](#application-shell) |
| Tools for compiler development | [Development shell](#typed-frontend-and-development-shell) |
| A native gopurs executable | [Native bootstrap](#native-bootstrap) |

## Install or run the backend

From a checkout at the release revision:

```sh
nix build .#gopurs
```

From an application directory containing typed `output/*/corefn.json`, run the
flake by its checkout path:

```sh
nix run /path/to/gopurs -- --main Main
```

The installed `result/bin/gopurs` is the JavaScript compiler host. Its Node
runtime, FFI parser and Go cache/package helpers are included. The helpers are
compiled during the derivation: running gopurs never needs to write into its
read-only installation in `/nix/store`.

The backend consumes typed `output/*/corefn.json` from the fork below. Building
the generated application still requires Go; both shells supply it.

## Application shell

From a checkout containing this shell definition, select the tools needed to
build an application:

```sh
nix develop .#application
```

From your application directory, use the checkout path instead:

```sh
nix develop /path/to/gopurs#application
```

This shell provides the pinned TAST frontend, Spago `1.0.3`, Node.js `24.8.0`,
Go `1.27.0` and Git. Follow the [quickstart](quickstart.md) to install the npm
backend and configure the application. The default `nix develop` shell also
provides editor servers, formatters and compiler development tools.

The application shell reduces the tools needed for an application setup. The
first setup can still build the pinned Haskell frontend and its dependencies
when those store paths are unavailable locally or from a configured substitute.
The frontend's source derivation and pinned dependencies are described below.

## Typed frontend and development shell

These commands build the typed frontend, inspect its version, and enter the
compiler development shell, respectively:

```sh
nix build .#purs-tast
nix run .#purs -- --version
nix develop
```

The shell provides the pinned TAST-capable `purs`, Go `1.27.0`, Node `24.8.0`
and application Spago `1.0.3`. It exports `GOPURS_PURS` to the Nix-built frontend
and disables automatic Go toolchain downloads with `GOTOOLCHAIN=local`.

The TAST frontend is built from the exact source revision in the `purs-tast`
flake input using GHC 9.8.4. Nix locks its Haskell dependency set independently
of the fork's Stack development plan. Its generated Cabal dependency description
is checked in as `nix/purs-tast-package.nix`, so evaluating another platform
does not need to execute a generator for that platform. As with nixpkgs' upstream PureScript
package, the package derivation relaxes Cabal version bounds to use this locked
set. The end-to-end application check verifies that the result emits TAST with
`typeTable`, `dataDecls` and `classDecls` and that gopurs accepts it.

**Foundation test patch.** The dependency override applies a local test-only
patch to Foundation 0.0.30's
[division property](https://hackage.haskell.org/package/foundation-0.0.30/src/tests/Test/Foundation/Number.hs).
RC15's Linux amd64 dependency build failed with seed `5576833819021412192`:
the generator selected `Int8 (-128) / (-1)`, whose quotient `128` cannot be
represented. Replaying the same seed with Nix GHC 9.8.4 on macOS arm64 reproduced
the failure. Both Prelude and Foundation correctly raise arithmetic overflow.

The property already excludes division by zero; the patch also excludes a
quotient that fails an `Integer` round-trip through the tested type. An
exhaustive check of all 65,280 nonzero-divisor Int8 pairs found this single
overflow and no failed equality. The patched suite passed all 6,121 tests with
the failing seed in an explicit local macOS run.

Foundation's implementation, test count and default random seed selection are
unchanged. Both Linux Nix derivations keep the suite enabled. The pre-existing
nixpkgs Darwin override
disables its build-time suite; this patch leaves that separate policy unchanged.
The explicit macOS replay does not replace a candidate's platform qualification.

The backend's own JavaScript build uses upstream PureScript `0.15.16` and Spago
`0.93.45`. These tools are deliberately separate from the application frontend.
Inside the shell, `npm ci` selects the build tools from `package-lock.json`.
The Nix derivation uses the same versions directly and fetches PureScript
dependencies from `spago.lock` before its offline build.

Node and Go are fetched from official release archives with per-platform
SHA-256 values in `nix/toolchains.nix`. They do not float with the default
versions in nixpkgs. The shell also includes the compiler and linker needed
for native builds.

## Checks

```sh
nix flake check -L
```

The checks build the installed backend, verify its error outside a project,
then compile a small PureScript program with the pinned TAST frontend. That
program uses a Go FFI function and runs in both monolithic and Go-package
layouts. This exercises the installed resources and immutable helper caches,
in addition to the frontend schema and generated executable.

The complete compiler fixture suite and the release benchmark gates are
separate checks described in [testing.md](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/testing.md) and
[benchmark-protocol.md](benchmark-protocol.md).

<details>
<summary>CI maintainer reference: frontend cache and fixture environment</summary>

## CI frontend cache

In Nix, a **runtime closure** contains a tool's store path and the dependencies
needed to run it. The cache described here carries that closure for the typed
frontend.

Quick PR and branch builds can restore an Actions cache containing only the
runtime closure of the pinned `purs-tast` tool. A quick push or manual run on
`main` populates it before checking or building gopurs. Manual quick runs can
therefore seed the cache even when a merged PR's qualification was reused.
The exact key includes the runner OS/architecture and the Nix derivation of
`purs-tast`, evaluated without building it or updating the lockfile. Nix derives
this identity from the frontend sources, build recipe and dependencies. Changes
to unrelated Go library pins or gopurs sources no longer invalidate this cache;
changes to frontend build inputs still do. There is no fallback prefix or
cross-platform restoration. The first run with a new key needs a producer on
`main`; a successful PR alone does not populate the cache.

The workflow exports that closure with `nix copy` into a dedicated directory
under `RUNNER_TEMP`. It never archives the complete `/nix` directory, installer
receipts, GHC build dependencies or gopurs outputs. Importing this repository's
Actions cache uses `--no-check-sigs`; its trust comes from the repository's
cache scope rather than a public Nix signing key. PRs only restore; they do not
publish caches for subsequent builds.
Import also checks that the expected frontend store path is available, and
export requires the built frontend to match the identity used for the key.

Identity evaluation is limited to three minutes; if it fails, no cache key is
used. Cache failures fall back to the normal pinned build. Set the repository variable
`GOPURS_NIX_TOOLS_CACHE=false` to disable the optimization. Tags and manual full
campaigns always bypass it and bootstrap the current gopurs source afresh.
No warm-run CI speedup is claimed until a producer and consumer have been
measured. The compiler's functional test caches remain private to each run.

## CI fixture environment transfer

Full campaigns prepare the locked development environment in each platform's
build job. The build exports its already materialized shell profile and
recursive runtime closure for the four fixture shards on that platform. This
is a same-campaign artifact, separate from the optional quick-CI cache above.
It contains tools, not previous fixture results or application caches.

Shards select the environment and candidate from the same successful original
build, verify their GitHub artifact digests and producer identities, then
import the closure. Source, platform and toolchain identities must match. They
enter the saved environment offline with local builds and substitutions
disabled; a missing or invalid closure fails preparation instead of rebuilding
Haskell dependencies. Preparation has explicit time limits and phase logs.
Library sources are still installed from the exact locked revisions, and each
shard executes its assigned Release/Dev fixtures with the tested compiler.

Attempt-qualified artifact names preserve earlier producers during targeted
retries. The final quality report records actual attempts and requires matching
compiler and toolchain identities across the selected build and fixture jobs.
This transfer does not replace the fresh build or Nix application checks on
each platform, nor does it claim a measured CI speedup before a real campaign.

</details>

## Native bootstrap

The native Go compiler is built from source with the same pinned tools:

```sh
nix develop
npm ci
./bin/setup --locked --all
npm run build:native
```

`bootstrap-sources.json` records the library revisions for this workflow.
`bin/setup --locked --all` installs them; it requires network access for the
initial clones. The native bootstrap is not itself a pure Nix derivation.
The npm and native release archives remain separate from the Nix package.

## Updating pins

Update `flake.lock` explicitly and review the resulting versions. When changing
the TAST input, also update the compiler revision in `bootstrap-sources.json`
and the release notes, and regenerate `nix/purs-tast-package.nix` with
`cabal2nix` from that pinned source (keeping `src` as its function argument).
When changing Node or Go, update all three platform
archive hashes, the npm/build toolchain declarations and the release contract,
then rerun the Nix checks on every supported system.

The legacy `nix-shell` entry point uses the same locked flake through
`shell.nix`; it does not define a separate environment.

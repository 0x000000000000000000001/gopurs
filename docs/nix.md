# Nix installation and development

> [!NOTE]
> **Nix is optional for application developers.** The standalone `gopurs`
> native binary embeds the `mu` PureScript frontend and PBO optimizer; see the
> [Quickstart](quickstart.md) to install it in one command with only Go
> required. Use this flake when you want a reproducible Nix package or
> development shell for compiler work and CI parity.

The flake exposes packages, executable apps, application and development shells,
and checks for `x86_64-linux`, `aarch64-linux` and `aarch64-darwin`. Its inputs are fixed by
`flake.lock`; it does not read a sibling compiler checkout or an existing
gopurs binary, and it builds without any Haskell or GHC compiler fork.

Intel Macs (`x86_64-darwin`) are not included in this flake or the release
qualification. The supported macOS host is Apple Silicon (`aarch64-darwin`).

| You need… | Use |
| --- | --- |
| The installed JavaScript compiler host | [Install or run the compiler](#install-or-run-the-backend) |
| Tools for a PureScript application | [Application shell](#application-shell) |
| Tools for compiler development | [Development shell](#development-shell) |
| A native gopurs executable | [Native bootstrap](#native-bootstrap) |

## Install or run the backend

From a checkout at the release revision:

```sh
nix build .#gopurs
```

From an application directory (with `spago.yaml` or `--sources`), run the
flake by its checkout path:

```sh
nix run /path/to/gopurs -- --main Main
```

The installed `result/bin/gopurs` is the autonomous JavaScript compiler host
embedding the pinned `mu` PureScript frontend and PBO optimizer. Its Node
runtime, FFI parser and Go cache/package helpers are included. The helpers are
compiled during the derivation: running gopurs never needs to write into its
read-only installation in `/nix/store`.

Building the generated Go application requires Go; both shells supply it.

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

This shell provides `gopurs` (with embedded `mu`), Spago `1.0.3`, stock
`purs` `0.15.16` (for Spago metadata commands such as `spago fetch`), Node.js
`24.8.0`, Go `1.27.5` and Git, and sets `GOTOOLCHAIN=local`. Follow the
[quickstart](quickstart.md) to configure the application and its Go library
ports. The default `nix develop` shell also provides editor servers, formatters
and compiler development tools.

## Development shell

Enter the compiler development shell with:

```sh
nix develop
```

The shell provides Go `1.27.5`, Node `24.8.0`, Spago `1.0.3`, stock `purs`
`0.15.16`, `purs-tidy`, `purescript-language-server`, `esbuild`, `gopls`, Git,
Python 3 and `nixpkgs-fmt`. It puts stock PureScript `0.15.16` on `PATH` (for
`spago fetch` and editor tooling), exports `GOPURS_OFFICIAL_PURS` pointing at
that same binary (for building the JavaScript host bundle and running
JavaScript semantic oracle tests), and disables automatic Go toolchain downloads
with `GOTOOLCHAIN=local`.

The compiler's own JavaScript host build uses upstream PureScript `0.15.16` and
Spago `0.93.45`. Inside the shell, `npm ci` selects those build tools from
`package-lock.json`. The `packages.gopurs` Nix derivation uses the same
versions directly and fetches PureScript dependencies (including `mu` and
`backend-optimizer`) from `spago.lock` before its offline build.

Node and Go are fetched from official release archives with per-platform
SHA-256 values in `nix/toolchains.nix`. They do not float with the default
versions in nixpkgs. The shell also includes the compiler and linker needed
for native builds.

## Checks

```sh
nix flake check -L
```

The checks build the installed `gopurs` package, verify its error outside a
project, then compile a small PureScript program autonomously through the
embedded `mu` frontend (checking both `--emit-tcorefn` TAST schema fields
`typeTable`, `dataDecls`, `classDecls` and direct in-memory Go compilation).
That program uses a Go FFI function and runs in both monolithic and Go-package
layouts. This exercises the installed resources and immutable helper caches,
in addition to the `mu` frontend and generated executable.

The complete compiler fixture suite and the release benchmark gates are
separate checks described in [testing.md](https://github.com/0x000000000000000000001/gopurs/blob/main/docs/testing.md) and
[benchmark-protocol.md](benchmark-protocol.md).

<details>
<summary>CI maintainer reference: fixture environment transfer</summary>

## CI fixture environment transfer

Full campaigns prepare the locked development environment in each platform's
build job. The build exports its already materialized shell profile and
recursive runtime closure for the four fixture shards on that platform.
It contains tools, not previous fixture results or application caches.

Shards select the environment and candidate from the same successful original
build, verify their GitHub artifact digests and producer identities, then
import the closure. Source, platform and toolchain identities must match. They
enter the saved environment offline with local builds and substitutions
disabled; a missing or invalid closure fails preparation cleanly. Preparation
has explicit time limits and phase logs. Library sources are still installed
from the exact locked revisions, and each shard executes its assigned
Release/Dev fixtures with the tested compiler.

Attempt-qualified artifact names preserve earlier producers during targeted
retries. The final quality report records actual attempts and requires matching
compiler and toolchain identities across the selected build and fixture jobs.
This transfer does not replace the fresh build or Nix application checks on
each platform, nor does it claim a measured CI speedup before a real campaign.

</details>

## Native bootstrap

The native compiler is built from source with the same pinned tools:

```sh
nix develop
npm ci
./bin/setup --locked --all
npm run build:native
```

`bootstrap-sources.json` records the `mu` frontend, optimizer, `purust`, and Go
library revisions for this workflow. `bin/setup --locked --all` installs the
pinned Go libraries; it requires network access for the initial clones. The
native bootstrap is not itself a pure Nix derivation. The npm and native
release archives remain separate from the Nix package.

## Updating pins

Update `flake.lock` explicitly and review the resulting versions. When changing
the `mu` frontend or optimizer revision, update `spago.yaml`, `spago.lock`,
`bootstrap-sources.json`, and the release notes. When changing Node or Go,
update all three platform archive hashes in `nix/toolchains.nix`, the npm/build
toolchain declarations and the release contract, then rerun the Nix checks on
every supported system.

The legacy `nix-shell` entry point uses the same locked flake through
`shell.nix`; it does not define a separate environment.

# Adaptive Multi-Core CPU and Zero-CGo GPU Routing

`gopurs` automatically routes pure, compute-intensive PureScript operations across up to three execution tiers from unmodified standard PureScript (`Data.Array`, `Control.Parallel`, `Effect.Aff`):

1. **Tier 1 (1 CPU core):** small inputs, light kernels, or impure/non-associative operations execute inline with zero goroutine overhead and zero GPU interaction.
2. **Tier 2 (N goroutines):** medium-to-large pure `Data.Array` operations (`map`, `mapWithIndex`, `map f (range lo hi)`, `zipWith`, `filter`, associative 32-bit `Int` `foldl`), `Control.Parallel` N-ary fork-join (`ParJoin2Values`), and `Aff` `parTraverse` split across Go goroutines using pure Go runtime helpers (pruned automatically on applications that do not use them).
3. **Tier 3 (Zero-CGo GPU via `Purwgsl.Kernel`):** large, dense pure `Int` and flat `Int` `Record` kernels (`map`, `mapWithIndex`, `map f (range lo hi)`, and range-map `foldl`) compile to WGSL via `Purwgsl.Kernel` and dispatch over a **zero-CGo** (`CGO_ENABLED=0`) dynamic bridge (`libgopurs_gpu.dylib` on `darwin/arm64` via Plan 9 assembly + `dlopen`, stubbed cleanly on other platforms).

## Zero-CGo Architecture and Silent Fallback

- **Pure Go builds stay pure Go:** generated Go packages compile with `CGO_ENABLED=0`, import zero third-party Go packages, and cross-compile cleanly (for example `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`).
- **Zero leakage on non-GPU projects:** `gpu_darwin.go`, `gpu_darwin_arm64.s`, and `gpu_stub.go` are only written when a program actually contains GPU-eligible kernels and `--no-gpu` is not set.
- **Silent runtime fallback:** if `libgopurs_gpu.dylib` is not installed, `GOPURS_NO_GPU=1` is set, or no compatible GPU adapter is present, Tier 3 kernels fall back silently and bit-exactly to Tier 2 goroutines.
- **Bounded unified memory pools:** the native `wgpu` bridge caps VRAM storage pools (`64 MiB`) and staging readback pools (`32 MiB`).

## Purity and Floating-Point Honesty

- **Inter-module purity summaries:** pure worker eligibility is tracked across module boundaries and persisted in the incremental build cache (with automatic invalidation when a callee changes).
- **Exact `Number` (`f64`) semantics:** `Number` operations never demote to `f32` and never dispatch to Metal GPU; heavy `Number` maps run on Tier 2 multi-core CPU with bit-exact IEEE-754 parity (`NaN`, `-0.0`, `±Inf`), while `Number` folds stay sequential.
- **Associative `Int` reductions:** parallel and GPU reductions activate only on bit-exact associative 32-bit integer operators (`+`, `^`, `.&.`, `.|.`, `min`, `max`).

## CLI Flags

| Flag | Effect |
| :--- | :--- |
| `--explain-routing` | Print per-site `Data.Array` auto-parallelism and GPU routing decisions during compilation. |
| `--no-gpu` | Disable Tier 3 GPU WGSL codegen completely (stay 2-tier CPU, emit zero `gpu_*` files). |

## Runtime Environment Variables

| Variable | Values | Effect |
| :--- | :--- | :--- |
| `GOPURS_ROUTE_TRACE` | `1` / `true` | Emit per-dispatch Tier 2 / Tier 3 routing traces to `stderr`. |
| `GOPURS_NO_GPU` | `1` / `true` | Force Tier 3 GPU sites to fall back to Tier 2 goroutines at runtime (also respected at compile time). |
| `GOPURS_GPU_LIB` | file path | Explicit path to `libgopurs_gpu.dylib` (auto-discovered next to the binary or standard build paths if unset). |
| `GOPURS_NO_AUTO_PAR` | `1` / `true` | Force all Tier 2 goroutine splits onto 1 core at runtime. |
| `GOPURS_THREADS` | integer `>= 1` | Override the worker goroutine count used by Tier 2 `Data.Array` splits. |

## Cross-Backend Companion Tiers (`javapurs` and `sharpurs`)

For JVM and .NET targets, the same conservative purity and threshold discipline applies in 2-tier CPU mode:

- **`javapurs`:** `ForkJoinPool.commonPool()` (`__ParArray.java`, with runtime `<clinit>` deadlock protection), controlled by `JAVAPURS_NO_AUTO_PAR`, `JAVAPURS_THREADS`, and `JAVAPURS_ROUTE_TRACE`.
- **`sharpurs`:** `.NET Parallel.For` with `<ServerGarbageCollection>true</ServerGarbageCollection>` (`SharpursPar`, with runtime `.cctor` deadlock protection), controlled by `SHARPURS_NO_AUTO_PAR`, `SHARPURS_THREADS`, and `SHARPURS_ROUTE_TRACE`.

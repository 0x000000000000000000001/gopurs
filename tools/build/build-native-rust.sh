#!/usr/bin/env bash
# Autonomous Rust native build for gopurs = mu + pbo + gopurs (+ Go c-archive helpers).
# Requires purust (native binary or bin/purust.js + node), cargo/rustc, and go (for c-archive helper packages).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
HTDOCS="$(cd "$ROOT/../.." && pwd)"
PURUST_BIN="${PURUST_BIN:-$HTDOCS/purust/purust/bin/purust}"
LIB_ROOT="${PURUST_LIBRARY_ROOT:-$HTDOCS/purust}"
SPAGO_CACHE="${GOPURS_SPAGO_CACHE:-$ROOT/.spago}"
OUT_BIN="${GOPURS_NATIVE_BIN:-$ROOT/bin/gopurs-native}"
LTO_MODE="${GOPURS_NATIVE_LTO:-thin}"
TARGET="${GOPURS_NATIVE_TARGET:-}"
CARGO_JOBS="${GOPURS_NATIVE_JOBS:-}"
PROFILE_FLAG=""
KEEP_WORKSPACE=0
RUST_ONLY=0
tmp_bin=""
work_created=0

if [[ -n "${GOPURS_NATIVE_WORK:-}" ]]; then
  WORK="$GOPURS_NATIVE_WORK"
else
  WORK="$(mktemp -d "${TMPDIR:-/tmp}/gopurs-rust-native-build.XXXXXX")"
  work_created=1
fi

cleanup() {
  if [[ -n "$tmp_bin" ]]; then
    rm -f "$tmp_bin"
  fi
  if [[ "$work_created" == "1" && "$KEEP_WORKSPACE" != "1" ]]; then
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dev) PROFILE_FLAG="--dev"; shift ;;
    --keep-workspace) KEEP_WORKSPACE=1; shift ;;
    --rust-only) RUST_ONLY=1; KEEP_WORKSPACE=1; shift ;;
    --target)
      [[ $# -ge 2 ]] || { echo "Error: --target requires a value (Rust target triple)" >&2; exit 1; }
      TARGET="$2"; shift 2 ;;
    --output)
      [[ $# -ge 2 ]] || { echo "Error: --output requires a path" >&2; exit 1; }
      OUT_BIN="$2"; shift 2 ;;
    --jobs)
      [[ $# -ge 2 ]] || { echo "Error: --jobs requires a positive integer" >&2; exit 1; }
      CARGO_JOBS="$2"; shift 2 ;;
    -h|--help)
      echo "Usage: build-native-rust.sh [--dev] [--keep-workspace] [--rust-only] [--target <triple>] [--output <path>] [--jobs <n>]"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

resolve_locked_pkg() {
  local pkg="$1"
  node -e '
    const fs = require("node:fs");
    const path = require("node:path");
    const [root, spagoCache, pkg] = process.argv.slice(1);
    const lockPath = path.join(root, "spago.lock");
    if (!fs.existsSync(lockPath)) process.exit(0);
    const lock = JSON.parse(fs.readFileSync(lockPath, "utf8"));
    const entry = lock.packages?.[pkg];
    if (entry?.type === "local" && entry.path) {
      const p = path.resolve(root, entry.path);
      if (fs.existsSync(path.join(p, "spago.yaml"))) process.stdout.write(p);
    } else if (entry?.type === "git" && entry.rev) {
      const base = path.join(spagoCache, "p", pkg, entry.rev);
      const p = entry.subdir ? path.join(base, entry.subdir) : base;
      if (fs.existsSync(path.join(p, "spago.yaml"))) process.stdout.write(p);
    }
  ' "$ROOT" "$SPAGO_CACHE" "$pkg"
}

if [[ -n "${GOPURS_PBO_DIR:-}" ]]; then
  PBO_DIR="$GOPURS_PBO_DIR"
else
  PBO_DIR="$(resolve_locked_pkg backend-optimizer)"
  if [[ -z "$PBO_DIR" && -d "$HTDOCS/purescript-backend-optimizer-purust" ]]; then
    PBO_DIR="$HTDOCS/purescript-backend-optimizer-purust"
  elif [[ -z "$PBO_DIR" ]]; then
    PBO_DIR="$HTDOCS/purescript-backend-optimizer"
  fi
fi

if [[ -n "${GOPURS_MU_DIR:-}" ]]; then
  MU_DIR="$GOPURS_MU_DIR"
else
  MU_DIR="$(resolve_locked_pkg mu)"
  if [[ -z "$MU_DIR" && -d "$HTDOCS/mu-purust" ]]; then
    MU_DIR="$HTDOCS/mu-purust"
  elif [[ -z "$MU_DIR" ]]; then
    MU_DIR="$HTDOCS/mu"
  fi
fi

if [[ -n "${GOPURS_PURWGSL_KERNEL_DIR:-}" ]]; then
  PURWGSL_KERNEL_DIR="$GOPURS_PURWGSL_KERNEL_DIR"
else
  PURWGSL_KERNEL_DIR="$(resolve_locked_pkg purwgsl-kernel)"
  if [[ -z "$PURWGSL_KERNEL_DIR" ]]; then
    PURWGSL_KERNEL_DIR="$HTDOCS/purwgsl/kernel"
  fi
fi

PURLOG_GIT="https://github.com/0x000000000000000000001/purlog.git"
PURLOG_REF="ab8023cc7a832726b90942d65002c73085f0842d"
PURLOG_DIR=""
if [[ -n "${GOPURS_PURLOG_DIR:-}" ]]; then
  PURLOG_DIR="$GOPURS_PURLOG_DIR"
  if [[ ! -f "$PURLOG_DIR/spago.yaml" ]]; then
    echo "Error: purlog checkout not found: $PURLOG_DIR" >&2
    exit 1
  fi
else
  PURLOG_DIR="$(resolve_locked_pkg purlog)"
fi

if [[ ! -f "$PBO_DIR/spago.yaml" ]]; then
  echo "Error: backend-optimizer checkout not found: $PBO_DIR" >&2
  exit 1
fi
if [[ ! -f "$MU_DIR/spago.yaml" ]]; then
  echo "Error: mu checkout not found: $MU_DIR" >&2
  exit 1
fi
if [[ ! -f "$PURWGSL_KERNEL_DIR/spago.yaml" ]]; then
  echo "Error: purwgsl-kernel checkout not found: $PURWGSL_KERNEL_DIR" >&2
  exit 1
fi

PURUST_CMD=()
if [[ "$PURUST_BIN" == *.js ]]; then
  if [[ ! -f "$PURUST_BIN" ]]; then
    echo "Error: purust JS bundle not found: $PURUST_BIN" >&2
    exit 1
  fi
  PURUST_CMD=(node --expose-gc --stack-size=65536 --max-old-space-size=16384 "$PURUST_BIN")
else
  if [[ ! -x "$PURUST_BIN" ]]; then
    echo "Error: purust executable not found: $PURUST_BIN" >&2
    exit 1
  fi
  PURUST_CMD=("$PURUST_BIN")
fi

registry="$(awk '/^[[:space:]]*registry:[[:space:]]*/ { print $2; exit }' "$ROOT/spago.yaml")"
if [[ -z "$registry" ]]; then
  echo "Error: could not read workspace.packageSet.registry from $ROOT/spago.yaml" >&2
  exit 1
fi

node "$ROOT/tools/build/embed-runtime.mjs"

rm -rf "$WORK"
work_created=1
mkdir -p "$WORK/output"
ln -s "$ROOT/src" "$WORK/src"
ln -s "$SPAGO_CACHE" "$WORK/.spago"
cp "$ROOT/spago.lock" "$WORK/spago.lock"
cp "$ROOT/Cargo.toml" "$WORK/Cargo.toml"

purust_lib_count=0
{
  awk '
    /^package:/ { in_pkg = 1 }
    /^workspace:/ { in_pkg = 0 }
    in_pkg {
      if (/^  test:/) { skip_test = 1; next }
      if (/^  [^ ]/) { skip_test = 0 }
      if (!skip_test) print
    }
  ' "$ROOT/spago.yaml"
  echo "workspace:"
  echo "  packageSet:"
  echo "    registry: $registry"
  echo "  extraPackages:"
  echo "    backend-optimizer:"
  echo "      path: \"$PBO_DIR\""
  echo "    mu:"
  echo "      path: \"$MU_DIR\""
  echo "    purwgsl-kernel:"
  echo "      path: \"$PURWGSL_KERNEL_DIR\""
  if [[ -n "$PURLOG_DIR" ]]; then
    echo "    purlog:"
    echo "      path: \"$PURLOG_DIR\""
  else
    echo "    purlog:"
    echo "      git: $PURLOG_GIT"
    echo "      ref: $PURLOG_REF"
  fi
  for d in "$LIB_ROOT"/purust-*; do
    if [[ -d "$d" && -f "$d/spago.yaml" ]]; then
      base="$(basename "$d")"
      pkg="${base#purust-}"
      declared="$(awk '/^[[:space:]]*name:[[:space:]]*/ { gsub(/^["'\'']|["'\'']$/, "", $2); print $2; exit }' "$d/spago.yaml")"
      if [[ "$declared" != "$pkg" && "$declared" != "$base" ]]; then
        continue
      fi
      echo "    $pkg:"
      echo "      path: \"$d\""
      purust_lib_count=$((purust_lib_count + 1))
    fi
  done
} > "$WORK/spago.yaml"

if [[ "$purust_lib_count" -eq 0 ]]; then
  echo "Error: no purust-* libraries found in $LIB_ROOT (set PURUST_LIBRARY_ROOT or run setup-rust-bootstrap.mjs)" >&2
  exit 1
fi

echo "=== Building libgopurs_go_helpers.a (Go c-archive) ==="
node "$ROOT/tools/build/prepare-go-carchive.mjs" "$WORK"

echo "=== Building gopurs-native (mu + pbo + gopurs -> Rust) ==="
echo "  purust: ${PURUST_CMD[*]}"
echo "  pbo:    $PBO_DIR"
echo "  mu:     $MU_DIR"
echo "  kernel: $PURWGSL_KERNEL_DIR"
echo "  purlog: ${PURLOG_DIR:-$PURLOG_GIT@$PURLOG_REF}"
echo "  libs:   $LIB_ROOT ($purust_lib_count purust-* packages)"
flags=(--rust-only --output "$WORK/output" --main Main)
if [[ -n "$PROFILE_FLAG" ]]; then
  flags=("$PROFILE_FLAG" "${flags[@]}")
fi

(
  cd "$WORK"
  "${PURUST_CMD[@]}" "${flags[@]}"
)

cf_count="$(find "$WORK/output" -name 'corefn.json' | wc -l | tr -d ' ')"
if [[ "$cf_count" -ne 0 ]]; then
  echo "FAIL: expected 0 corefn.json files in pure in-memory build (found $cf_count)" >&2
  exit 1
fi

if [[ "$RUST_ONLY" == "1" ]]; then
  echo "=== Emitted Rust workspace at $WORK/output/purust_output ==="
  exit 0
fi

mkdir -p "$(dirname "$OUT_BIN")"
OUT_BIN="$(cd "$(dirname "$OUT_BIN")" && pwd)/$(basename "$OUT_BIN")"
tmp_bin="$(mktemp "$(dirname "$OUT_BIN")/.gopurs-native.XXXXXX")"

CARGO_ARGS=(build --manifest-path "$WORK/output/purust_output/Cargo.toml" --bin purust_output)
BUILT_SUBDIR="release"
if [[ -n "$PROFILE_FLAG" ]]; then
  BUILT_SUBDIR="debug"
else
  CARGO_ARGS+=(--release)
fi
if [[ -n "$CARGO_JOBS" ]]; then
  CARGO_ARGS+=(-j "$CARGO_JOBS")
fi
if [[ -n "$TARGET" ]]; then
  CARGO_ARGS+=(--target "$TARGET")
  BUILT_BIN="$WORK/output/purust_output/target/$TARGET/$BUILT_SUBDIR/purust_output"
else
  BUILT_BIN="$WORK/output/purust_output/target/$BUILT_SUBDIR/purust_output"
fi

LINK_FLAGS="-L native=$WORK -l static=gopurs_go_helpers"
if [[ "$(uname -s)" == "Darwin" ]]; then
  LINK_FLAGS="$LINK_FLAGS -l framework=CoreFoundation -l framework=Security -l resolv"
else
  LINK_FLAGS="$LINK_FLAGS -l pthread -l dl -l m"
fi

RUSTFLAGS="${RUSTFLAGS:+$RUSTFLAGS }$LINK_FLAGS" CARGO_PROFILE_RELEASE_LTO="$LTO_MODE" cargo "${CARGO_ARGS[@]}"
cp "$BUILT_BIN" "$tmp_bin"
if [[ -z "$PROFILE_FLAG" ]] && command -v strip >/dev/null 2>&1; then
  strip "$tmp_bin" || true
fi
chmod 0755 "$tmp_bin"
mv -f "$tmp_bin" "$OUT_BIN"
tmp_bin=""
echo "=== Built $OUT_BIN ($(du -h "$OUT_BIN" | awk '{print $1}')) ==="

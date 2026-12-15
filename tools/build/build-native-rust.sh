#!/usr/bin/env bash
# Autonomous Rust native build for gopurs = mu + pbo + gopurs (+ Go c-archive helpers).
# Requires purust (native binary), cargo/rustc, and go (for c-archive helper packages).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
HTDOCS="$(cd "$ROOT/../.." && pwd)"
PURUST_BIN="${PURUST_BIN:-$HTDOCS/purust/purust/bin/purust}"
if [[ -z "${GOPURS_PBO_DIR:-}" && -d "$HTDOCS/purescript-backend-optimizer-purust" ]]; then
  PBO_DIR="$HTDOCS/purescript-backend-optimizer-purust"
else
  PBO_DIR="${GOPURS_PBO_DIR:-$HTDOCS/purescript-backend-optimizer}"
fi
if [[ -z "${GOPURS_MU_DIR:-}" && -d "$HTDOCS/mu-purust" ]]; then
  MU_DIR="$HTDOCS/mu-purust"
else
  MU_DIR="${GOPURS_MU_DIR:-$HTDOCS/mu}"
fi
LIB_ROOT="${PURUST_LIBRARY_ROOT:-$HTDOCS/purust}"
SPAGO_CACHE="${GOPURS_SPAGO_CACHE:-$ROOT/.spago}"
WORK="${GOPURS_NATIVE_WORK:-/tmp/gopurs-rust-native-build}"
OUT_BIN="${GOPURS_NATIVE_OUTPUT:-$ROOT/bin/gopurs-native}"
LTO_MODE="${GOPURS_NATIVE_LTO:-thin}"
TARGET="${GOPURS_NATIVE_TARGET:-}"
PROFILE_FLAG=""
KEEP_WORKSPACE=0
RUST_ONLY=0
tmp_bin=""
work_created=0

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
    -h|--help)
      echo "Usage: build-native-rust.sh [--dev] [--keep-workspace] [--rust-only] [--target <triple>] [--output <path>]"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [[ ! -x "$PURUST_BIN" ]]; then
  echo "Error: purust executable not found: $PURUST_BIN" >&2
  exit 1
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
  for d in "$LIB_ROOT"/purust-*; do
    if [[ -d "$d" && -f "$d/spago.yaml" ]]; then
      base="$(basename "$d")"
      pkg="${base#purust-}"
      echo "    $pkg:"
      echo "      path: \"$d\""
    fi
  done
} > "$WORK/spago.yaml"

echo "=== Building libgopurs_go_helpers.a (Go c-archive) ==="
node "$ROOT/tools/build/prepare-go-carchive.mjs" "$WORK"

echo "=== Building gopurs-native (mu + pbo + gopurs -> Rust) ==="
flags=(--rust-only --output "$WORK/output" --main Main)
if [[ -n "$PROFILE_FLAG" ]]; then
  flags=("$PROFILE_FLAG" "${flags[@]}")
fi

(
  cd "$WORK"
  "$PURUST_BIN" "${flags[@]}"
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

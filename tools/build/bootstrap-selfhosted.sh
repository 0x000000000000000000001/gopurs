#!/usr/bin/env bash
# Pure self-hosted Go bootstrap for unified `gopurs = mu + pbo + gopurs`.
# ZERO GHC/Haskell (`purs`), ZERO Node.js (`node`), ZERO `spago`, ZERO `corefn.json` on disk.
# Requires only `go` and an existing `bin/gopurs-native` seed binary.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SEED_BIN="${GOPURS_SEED_BIN:-$ROOT/bin/gopurs-native}"
PROFILE_FLAG="${GOPURS_BOOTSTRAP_PROFILE:-}"
WORK="${GOPURS_SELFHOST_WORK:-/tmp/gopurs-selfhosted-bootstrap}"
PBO_DIR="${GOPURS_PBO_DIR:-$(cd "$ROOT/../../purescript-backend-optimizer" && pwd)}"
MU_DIR="${GOPURS_MU_DIR:-$(cd "$ROOT/../../mu" && pwd)}"
SPAGO_CACHE="${GOPURS_SPAGO_CACHE:-$ROOT/.spago}"
PURWGSL_KERNEL_DIR="${GOPURS_PURWGSL_KERNEL_DIR:-}"
if [[ -z "$PURWGSL_KERNEL_DIR" ]]; then
  for cand in "$SPAGO_CACHE"/p/purwgsl-kernel/*/kernel "$ROOT/../../purwgsl/kernel"; do
    if [[ -f "$cand/spago.yaml" ]]; then
      PURWGSL_KERNEL_DIR="$cand"
      break
    fi
  done
fi
if [[ -n "$PURWGSL_KERNEL_DIR" && -d "$PURWGSL_KERNEL_DIR" ]]; then
  PURWGSL_KERNEL_DIR="$(cd "$PURWGSL_KERNEL_DIR" && pwd)"
fi
PURLOG_GIT="https://github.com/0x000000000000000000001/purlog.git"
PURLOG_REF="ab8023cc7a832726b90942d65002c73085f0842d"
PURLOG_LOCK_REV="$(awk '
  /"purlog"[[:space:]]*:[[:space:]]*\{/ { in_p = 1; next }
  in_p && /\}/ { in_p = 0 }
  in_p && /"rev"[[:space:]]*:/ {
    sub(/.*"rev"[[:space:]]*:[[:space:]]*"/, ""); sub(/".*/, ""); print; exit
  }
' "$ROOT/spago.lock" 2>/dev/null || true)"
PURLOG_DIR="${GOPURS_PURLOG_DIR:-}"
if [[ -z "$PURLOG_DIR" ]]; then
  for cand in \
    "$SPAGO_CACHE/p/purlog/${PURLOG_LOCK_REV:-$PURLOG_REF}" \
    "$SPAGO_CACHE/p/purlog/$PURLOG_REF"; do
    if [[ -f "$cand/spago.yaml" ]]; then
      PURLOG_DIR="$cand"
      break
    fi
  done
fi
if [[ -n "$PURLOG_DIR" ]]; then
  if [[ ! -f "$PURLOG_DIR/spago.yaml" ]]; then
    echo "Error: purlog checkout not found: $PURLOG_DIR" >&2
    exit 1
  fi
  PURLOG_DIR="$(cd "$PURLOG_DIR" && pwd)"
fi
LIB_ROOT="${GOPURS_LIBRARY_ROOT:-$(cd "$ROOT/.." && pwd)}"
GOCACHE="${GOCACHE:-/tmp/mu-gocache}"
export GOCACHE

ONCE=0
INSTALL=0
KEEP_WORKSPACE=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --once) ONCE=1; shift ;;
    --install) INSTALL=1; shift ;;
    --dev) PROFILE_FLAG="--dev"; shift ;;
    --keep-workspace) KEEP_WORKSPACE=1; shift ;;
    -h|--help)
      echo "Usage: bootstrap-selfhosted.sh [--once] [--install] [--dev] [--keep-workspace]"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [[ ! -x "$SEED_BIN" ]]; then
  echo "Error: seed binary not executable: $SEED_BIN" >&2
  exit 1
fi
if [[ ! -f "$PURWGSL_KERNEL_DIR/spago.yaml" ]]; then
  echo "Error: purwgsl-kernel checkout not found: $PURWGSL_KERNEL_DIR" >&2
  exit 1
fi

# Verify pure Go-only execution environment (no purs, spago, or node invoked).
prepare_native_go_packages() {
  local out_dir="$1"
  mkdir -p "$out_dir/gopurs_ffi_parser" "$out_dir/gopurs_build_cache" "$out_dir/gopurs_c1c"
  local f
  for f in parser.go types.go native_api.go record_shapes.go native_local_functions.go native_callback_workers.go bindings.go packages.go packages_plan.go packages_render.go packages_fast.go packages_fast_helpers.go packages_fast_scope.go packages_fast_scope_stmt.go workspace.go; do
    sed '1,/^package main$/s/^package main$/package gopurs_ffi_parser/' "$ROOT/tools/ffi-gen/$f" > "$out_dir/gopurs_ffi_parser/$f"
  done
  for f in contract.go contract_wire.go store.go store_digests.go store_observe.go store_snapshot.go profiles.go session.go session_ffi.go session_runtime.go session_mem.go inputpack.go compiler.go modules.go modules_prior.go capsules.go packages.go packages_plan.go packages_plan_layout.go overlay.go overlay_decls.go overlay_prepare.go overlay_sections.go packs.go statcache_darwin.go statcache_linux.go statcache_other.go; do
    sed -e '1,/^package main$/s/^package main$/package gopurs_build_cache/' \
        -e 's|"gopurs/c1c"|"gopurs/output/gopurs_c1c"|g' \
        "$ROOT/tools/build-cache/$f" > "$out_dir/gopurs_build_cache/$f"
  done
  for f in manifest.go overlay.go qualify.go rewrite.go partition.go literals.go missing_ffi.go runtime_prune.go runtime_prune_graph.go; do
    cp "$ROOT/tools/c1c/$f" "$out_dir/gopurs_c1c/$f"
  done
}

prepare_stage_ws() {
  local dir="$1"
  rm -rf "$dir"
  mkdir -p "$dir/output"
  ln -s "$ROOT/src" "$dir/src"
  ln -s "$SPAGO_CACHE" "$dir/.spago"
  cp "$ROOT/spago.lock" "$dir/spago.lock"

  # Build spago.yaml pointing extraPackages at local gopurs-*, pbo, and mu (pure bash, zero Node).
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
    echo "    registry: 77.10.1"
    echo "  extraPackages:"
    echo "    backend-optimizer:"
    echo "      path: \"$PBO_DIR\""
    echo "    mu:"
    echo "      path: \"$MU_DIR\""
    if [[ -d "$PURWGSL_KERNEL_DIR" ]]; then
      echo "    purwgsl-kernel:"
      echo "      path: \"$PURWGSL_KERNEL_DIR\""
    fi
    if [[ -n "$PURLOG_DIR" ]]; then
      echo "    purlog:"
      echo "      path: \"$PURLOG_DIR\""
    else
      echo "    purlog:"
      echo "      git: $PURLOG_GIT"
      echo "      ref: ${PURLOG_LOCK_REV:-$PURLOG_REF}"
    fi
    for d in "$LIB_ROOT"/gopurs-*; do
      if [[ -d "$d" && -f "$d/spago.yaml" ]]; then
        local base pkg
        base="$(basename "$d")"
        pkg="${base#gopurs-}"
        echo "    $pkg:"
        echo "      path: \"$d\""
      fi
    done
  } > "$dir/spago.yaml"

  # Prepare Go native helper packages + go.mod/go.sum (regexp2 from gopurs-strings, zero Node).
  prepare_native_go_packages "$dir/output"
  cat > "$dir/output/go.mod" <<'GOMOD'
module gopurs/output

go 1.24.0

require github.com/dlclark/regexp2 v1.11.5
GOMOD
  if [[ -f "$ROOT/../gopurs-strings/go.sum" ]]; then
    cp "$ROOT/../gopurs-strings/go.sum" "$dir/output/go.sum"
  else
    cat > "$dir/output/go.sum" <<'GOSUM'
github.com/dlclark/regexp2 v1.11.5 h1:Q/sSnsKerHeCkc/jSTNq1oCm7KiVgUMZRDUoRu0JQZQ=
github.com/dlclark/regexp2 v1.11.5/go.mod h1:DHkYz0B9wPfa6wondMfaivmHpzrQ3v9q8cnmRbL6yW8=
GOSUM
  fi
}

run_stage() {
  local label="$1"
  local compiler_bin="$2"
  local ws_dir="$3"
  local out_bin="$4"
  echo "=== $label ==="
  prepare_stage_ws "$ws_dir"
  local flags=(--spago --main Main)
  if [[ -n "$PROFILE_FLAG" ]]; then
    flags=("$PROFILE_FLAG" "${flags[@]}")
  fi
  (
    cd "$ws_dir"
    GOPURS_DAEMON=0 \
    GOPURS_GO_PACKAGES=1 \
    GOPURS_GO_PACKAGE_OVERLAY=1 \
    GOPURS_BUILD_MANIFEST=1 \
    GOPURS_PBO_JOBS=8 \
    GOPURS_PREPARE_JOBS=8 \
    GOGC=800 \
    GOMEMLIMIT=16GiB \
    "$compiler_bin" "${flags[@]}"
  )
  local cf_count
  cf_count="$(find "$ws_dir/output" -name 'corefn.json' | wc -l | tr -d ' ')"
  echo "  corefn.json files on disk: $cf_count"
  if [[ "$cf_count" -ne 0 ]]; then
    echo "FAIL: expected 0 corefn.json files in pure in-memory bootstrap" >&2
    exit 1
  fi
  (
    cd "$ws_dir/output"
    GOWORK=off GOPROXY=off GOTOOLCHAIN=local go build -trimpath -ldflags="-s -w" -o "$out_bin" ./main
  )
  echo "  built $out_bin"
}

publish_binary() {
  local src_bin="$1"
  local dst_bin="$ROOT/bin/gopurs-native"
  local tmp_bin
  tmp_bin="$(mktemp "$ROOT/bin/.gopurs-native.XXXXXX")"
  cp "$src_bin" "$tmp_bin"
  chmod 0755 "$tmp_bin"
  mv -f "$tmp_bin" "$dst_bin"
  echo "  installed $dst_bin"
}

echo "=== Self-Hosted Go Bootstrap: gopurs(mu + pbo + gopurs) ==="
echo "  seed: $SEED_BIN"
echo "  profile: ${PROFILE_FLAG:-release}"
echo "  stages: $([[ "$ONCE" == "1" ]] && echo "1 (--once)" || echo "2 (fixed-point)")"
echo "  workspace: $WORK"

run_stage "Stage 1 (seed -> gopurs-stage1)" "$SEED_BIN" "$WORK/stage1" "$WORK/gopurs-stage1"
FINAL_BIN="$WORK/gopurs-stage1"

if [[ "$ONCE" != "1" ]]; then
  run_stage "Stage 2 (gopurs-stage1 -> gopurs-stage2)" "$WORK/gopurs-stage1" "$WORK/stage2" "$WORK/gopurs-stage2"
  FINAL_BIN="$WORK/gopurs-stage2"

  echo "=== Fixed-point verification (Stage 1 vs Stage 2 generated Go) ==="
  if diff -rq "$WORK/stage1/output/purescript" "$WORK/stage2/output/purescript" && diff -rq "$WORK/stage1/output/main" "$WORK/stage2/output/main"; then
    echo "  [PASS] Fixed point reached: Stage 1 and Stage 2 generated Go are 100% bit-for-bit identical (0 bytes diff)!"
  else
    echo "  [FAIL] Stage 1 and Stage 2 generated Go differ!" >&2
    exit 1
  fi
fi

if [[ "$INSTALL" == "1" ]]; then
  publish_binary "$FINAL_BIN"
  if [[ "$KEEP_WORKSPACE" != "1" ]]; then
    rm -rf "$WORK"
  fi
fi

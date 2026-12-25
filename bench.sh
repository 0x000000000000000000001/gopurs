#!/usr/bin/env bash
# Deterministic verification and quiet-run benchmark script for gopurs safety gates:
#   1. Maintainability conventions check
#   2. Go race detector across runtime/ (-count=10) and Go tool packages
#   3. 3-way Go/JS/Rust MuHost stat-cache parity + build-cache/conventions unit tests
#   4. Randomized incremental cache invalidation fuzzer (SHA-256 + runtime parity)
#      against this worktree's own patched compiler (auto-built in /tmp if unbuilt)
#
# Usage:
#   ./bench.sh                      # 120 edit steps (4 seeds x 30 steps) + -race + conventions
#   SEEDS=6 STEPS=40 ./bench.sh     # 240 edit steps campaign
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

export CARGO_BUILD_JOBS="${CARGO_BUILD_JOBS:-2}"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export RAYON_NUM_THREADS="${RAYON_NUM_THREADS:-2}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-auto}"
export GOWORK="${GOWORK:-off}"

SEEDS="${SEEDS:-4}"
STEPS="${STEPS:-30}"
SEED="${SEED:-1}"
JOBS="${JOBS:-2}"
RACE_COUNT="${RACE_COUNT:-10}"
REPORT="${REPORT:-/tmp/gopurs-cache-fuzz-report.json}"

ENTRY_ARGS=()
if [[ -n "${ENTRY_NAME:-}" ]]; then
  ENTRY_ARGS=(--entry-name "$ENTRY_NAME")
fi

echo "=== 1/4: Maintainability conventions check ==="
node tools/checks/check-conventions.mjs --source-only

echo "=== 2/4: Go -race stress suite on runtime/ (count=${RACE_COUNT}) ==="
TMP_RT="$(mktemp -d "${TMPDIR:-/tmp}/gopurs-bench-rt-XXXXXX")"
trap 'rm -rf "$TMP_RT"' EXIT
cp -R runtime "$TMP_RT/gopurs_runtime"
printf 'module gopurs/output\n\ngo 1.22\n' > "$TMP_RT/go.mod"
(cd "$TMP_RT" && go test -race -count="${RACE_COUNT}" -timeout=120s -run '^TestConcurrency' ./gopurs_runtime)
(cd "$TMP_RT" && go test -race -count=1 -timeout=120s ./gopurs_runtime)

echo "=== 3/4: Go -race suite on tools/{build-cache,c1c,ffi-gen} + stat/conventions tests ==="
for mod in build-cache c1c ffi-gen; do
  echo "--- tools/$mod ---"
  (cd "tools/$mod" && go test -race -count=1 ./...)
done
node --test tools/tests/cache/mu-host-stat.test.mjs tools/tests/harness/check-conventions.test.mjs

echo "=== 4/4: Incremental cache SHA-256 fuzzer (${SEEDS} seeds x ${STEPS} steps = $((SEEDS * STEPS)) edits) ==="
node tools/tests/cache-fuzz.mjs \
  --seed "$SEED" \
  --seeds "$SEEDS" \
  --steps "$STEPS" \
  --jobs "$JOBS" \
  "${ENTRY_ARGS[@]}" \
  --report "$REPORT"

echo "Done. Report written to $REPORT"

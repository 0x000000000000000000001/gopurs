#!/bin/sh
# Standalone installer for gopurs (autonomous PureScript-to-Go compiler).
# Downloads the signed/checksummed native binary from GitHub Releases.
# Requires only POSIX sh + curl (or wget). Zero Node.js, purs, or Nix needed.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/0x000000000000000000001/gopurs/main/install.sh | sh
#   curl -fsSL ... | GOPURS_VERSION=0.2.2 sh
#   sh install.sh [--version <ver>] [--dir <install-dir>] [--from-file <binary>]
set -eu

REPO="0x000000000000000000001/gopurs"
BASE_URL="${GOPURS_RELEASE_BASE_URL:-https://github.com/$REPO}"
INSTALL_DIR="${GOPURS_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${GOPURS_VERSION:-}"
FROM_FILE=""
VERIFY=1

usage() {
  cat <<'EOF'
Install gopurs (standalone native PureScript-to-Go compiler).

Usage:
  install.sh [options]

Options:
  --version <ver>     Install a specific release version (e.g. 0.2.2 or v0.2.2)
  --dir <path>        Destination directory (default: ~/.local/bin)
  --from-file <path>  Install a local pre-downloaded gopurs binary
  --base-url <url>    Override GitHub repository base URL
  --no-verify         Skip SHA-256 checksum verification
  -h, --help          Show this help

Environment variables:
  GOPURS_VERSION            Same as --version
  GOPURS_INSTALL_DIR        Same as --dir
  GOPURS_RELEASE_BASE_URL   Same as --base-url
EOF
}

say() {
  printf '%s\n' "$*"
}

err() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || err "--version requires a value"
      VERSION="$2"
      shift 2
      ;;
    --dir)
      [ "$#" -ge 2 ] || err "--dir requires a path"
      INSTALL_DIR="$2"
      shift 2
      ;;
    --from-file)
      [ "$#" -ge 2 ] || err "--from-file requires a path"
      FROM_FILE="$2"
      shift 2
      ;;
    --base-url)
      [ "$#" -ge 2 ] || err "--base-url requires a URL"
      BASE_URL="$2"
      shift 2
      ;;
    --no-verify)
      VERIFY=0
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      err "unknown option: $1 (run with --help for usage)"
      ;;
  esac
done

detect_target() {
  os="$(uname -s)"
  arch="$(uname -m)"
  case "$os" in
    Darwin) os_id="darwin" ;;
    Linux)  os_id="linux" ;;
    *)
      err "unsupported operating system: $os (supported targets: darwin-arm64, linux-amd64, linux-arm64)"
      ;;
  esac
  case "$arch" in
    arm64|aarch64) arch_id="arm64" ;;
    x86_64|amd64)  arch_id="amd64" ;;
    *)
      err "unsupported CPU architecture: $arch (supported targets: darwin-arm64, linux-amd64, linux-arm64)"
      ;;
  esac
  target="${os_id}-${arch_id}"
  case "$target" in
    darwin-arm64|linux-amd64|linux-arm64) ;;
    *)
      err "unsupported platform: $target (supported targets: darwin-arm64, linux-amd64, linux-arm64)"
      ;;
  esac
  printf '%s' "$target"
}

download() {
  url="$1"
  dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 --retry-delay 1 "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url"
  else
    err "neither curl nor wget is installed"
  fi
}

resolve_latest_version() {
  latest_url="${BASE_URL%/}/releases/latest"
  if command -v curl >/dev/null 2>&1; then
    final_url="$(curl -fsSL -o /dev/null -w '%{url_effective}' "$latest_url")" || err "failed to resolve latest release from $latest_url"
  elif command -v wget >/dev/null 2>&1; then
    final_url="$(wget --server-response --spider "$latest_url" 2>&1 | awk '/^  Location: / { loc=$2 } END { gsub(/\r$/, "", loc); print loc }')" || true
    [ -n "$final_url" ] || err "failed to resolve latest release from $latest_url"
  else
    err "neither curl nor wget is installed"
  fi
  tag="${final_url##*/}"
  case "$tag" in
    v[0-9]*)
      printf '%s' "${tag#v}"
      ;;
    *)
      err "could not determine release version from redirect URL: $final_url (specify --version X.Y.Z explicitly)"
      ;;
  esac
}

compute_sha256() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{ print $1 }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{ print $1 }'
  else
    err "neither sha256sum nor shasum is installed (cannot verify checksum; pass --no-verify to skip)"
  fi
}

install_binary() {
  src="$1"
  mkdir -p "$INSTALL_DIR"
  tmp_dst="${INSTALL_DIR%/}/.gopurs.install.$$"
  cp "$src" "$tmp_dst"
  chmod 0755 "$tmp_dst"
  mv -f "$tmp_dst" "${INSTALL_DIR%/}/gopurs"
}

TMP_DIR=""
cleanup() {
  if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}
trap cleanup EXIT INT TERM

if [ -n "$FROM_FILE" ]; then
  [ -f "$FROM_FILE" ] || err "file not found: $FROM_FILE"
  install_binary "$FROM_FILE"
  say "Installed gopurs from $FROM_FILE to ${INSTALL_DIR%/}/gopurs"
else
  TARGET="$(detect_target)"
  if [ -z "$VERSION" ]; then
    VERSION="$(resolve_latest_version)"
  else
    VERSION="${VERSION#v}"
  fi
  case "$VERSION" in
    ""|*/*|*" "*) err "invalid version: $VERSION" ;;
  esac
  TAG="v${VERSION}"
  ASSET="gopurs-${VERSION}-${TARGET}"
  SUMS="${ASSET}-SHA256SUMS"
  RELEASE_URL="${BASE_URL%/}/releases/download/${TAG}"

  TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/gopurs-install.XXXXXX")"
  say "Downloading gopurs ${VERSION} (${TARGET})..."
  download "${RELEASE_URL}/${ASSET}" "${TMP_DIR}/${ASSET}"

  if [ "$VERIFY" = "1" ]; then
    download "${RELEASE_URL}/${SUMS}" "${TMP_DIR}/${SUMS}"
    expected="$(awk -v asset="$ASSET" '$2 == asset || $2 == "*"asset { print $1; exit }' "${TMP_DIR}/${SUMS}")"
    [ -n "$expected" ] || err "checksum entry for ${ASSET} not found in ${SUMS}"
    actual="$(compute_sha256 "${TMP_DIR}/${ASSET}")"
    if [ "$actual" != "$expected" ]; then
      err "SHA-256 mismatch for ${ASSET} (expected ${expected}, got ${actual})"
    fi
    say "Verified SHA-256 checksum."
  fi

  install_binary "${TMP_DIR}/${ASSET}"
  say "Installed gopurs ${VERSION} to ${INSTALL_DIR%/}/gopurs"
fi

INSTALLED="${INSTALL_DIR%/}/gopurs"
case ":${PATH}:" in
  *":${INSTALL_DIR%/}:"*)
    ;;
  *)
    say ""
    say "Add ${INSTALL_DIR%/} to your PATH:"
    say "  export PATH=\"${INSTALL_DIR%/}:\$PATH\""
    ;;
esac

if ! command -v go >/dev/null 2>&1; then
  say ""
  say "Note: Go is required to compile generated code into native executables."
  say "Install Go from https://go.dev/dl/ (Go 1.27+ recommended)."
fi

say ""
say "Get started:"
say "  gopurs --version"
say "  gopurs init hello && cd hello && gopurs --main Main -o hello && ./hello"

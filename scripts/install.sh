#!/bin/sh
set -eu

REPO="${IZHUOPIAN_REPO:-imlewc/izhuopian-cli}"
DEFAULT_MIRROR="https://top9.cc/cli"
MIRROR="${IZHUOPIAN_MIRROR:-}"
INSTALL_DIR="${IZHUOPIAN_INSTALL_DIR:-}"
SKIP_SKILL="${IZHUOPIAN_SKIP_SKILL:-0}"

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *) echo "Unsupported OS: $(uname -s)" >&2; exit 1 ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
  esac
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo "Neither sha256sum nor shasum found; cannot verify download." >&2
    exit 1
  fi
}

parse_manifest() {
  _manifest_file="$1"
  _platform="$2"
  _flat="$(tr -d '\r\n' < "$_manifest_file")"
  _ver="$(printf '%s' "$_flat" | sed -n 's/.*"latest_version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
  _block="$(printf '%s' "$_flat" | awk -v plat="\"${_platform}\"" '
    {
      idx = index($0, plat)
      if (idx == 0) exit 1
      rest = substr($0, idx)
      bstart = index(rest, "{")
      if (bstart == 0) exit 1
      rest = substr(rest, bstart)
      bend = index(rest, "}")
      if (bend == 0) exit 1
      print substr(rest, 1, bend)
    }
  ')"
  _url="$(printf '%s' "$_block" | sed -n 's/.*"url"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
  _sha="$(printf '%s' "$_block" | sed -n 's/.*"sha256"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
  printf '%s\t%s\t%s\n' "$_ver" "$_url" "$_sha"
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
PLATFORM="${OS}_${ARCH}"

if [ -z "$INSTALL_DIR" ]; then
  if [ -d "$HOME/.local/bin" ] || mkdir -p "$HOME/.local/bin" 2>/dev/null; then
    INSTALL_DIR="$HOME/.local/bin"
  else
    INSTALL_DIR="/usr/local/bin"
  fi
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

MANIFEST_FILE="${TMP_DIR}/manifest.json"
if [ -n "$MIRROR" ]; then
  MANIFEST_URL="${MIRROR%/}/manifest.json"
  echo "Fetching release manifest from ${MANIFEST_URL}..."
  curl -fsSL "$MANIFEST_URL" -o "$MANIFEST_FILE"
else
  PRIMARY_MANIFEST="${DEFAULT_MIRROR}/manifest.json"
  GITHUB_MANIFEST="https://github.com/${REPO}/releases/latest/download/manifest.json"
  echo "Fetching release manifest from ${PRIMARY_MANIFEST}..."
  if ! curl -fsSL --connect-timeout 6 --max-time 15 "$PRIMARY_MANIFEST" -o "$MANIFEST_FILE"; then
    echo "Mirror unreachable, falling back to GitHub Releases..."
    curl -fsSL "$GITHUB_MANIFEST" -o "$MANIFEST_FILE"
  fi
fi

PARSED="$(parse_manifest "$MANIFEST_FILE" "$PLATFORM")"
VERSION="$(printf '%s' "$PARSED" | cut -f1)"
ASSET_URL="$(printf '%s' "$PARSED" | cut -f2)"
EXPECTED_SHA="$(printf '%s' "$PARSED" | cut -f3)"

if [ -z "$VERSION" ] || [ -z "$ASSET_URL" ] || [ -z "$EXPECTED_SHA" ]; then
  echo "Invalid manifest entry for ${PLATFORM}" >&2
  exit 1
fi

ARCHIVE="${TMP_DIR}/izhuopian.tar.gz"
ASSET_BASE="$(basename "$ASSET_URL")"
echo "Downloading izhuopian v${VERSION} (${PLATFORM})..."
if ! curl -fsSL "$ASSET_URL" -o "$ARCHIVE"; then
  if [ -z "$MIRROR" ]; then
    FALLBACK_URL="https://github.com/${REPO}/releases/download/v${VERSION}/${ASSET_BASE}"
    echo "Mirror download failed, falling back to ${FALLBACK_URL}..."
    curl -fsSL "$FALLBACK_URL" -o "$ARCHIVE"
  else
    echo "Download failed from ${ASSET_URL}" >&2
    exit 1
  fi
fi

ACTUAL_SHA="$(sha256_file "$ARCHIVE")"
if [ "$ACTUAL_SHA" != "$EXPECTED_SHA" ]; then
  echo "SHA256 mismatch! expected=${EXPECTED_SHA} actual=${ACTUAL_SHA}" >&2
  exit 1
fi

tar -xzf "$ARCHIVE" -C "$TMP_DIR"
mkdir -p "$INSTALL_DIR"
install -m 0755 "${TMP_DIR}/izhuopian" "${INSTALL_DIR}/izhuopian"
echo "Installed izhuopian v${VERSION} to ${INSTALL_DIR}/izhuopian"

if [ "$SKIP_SKILL" != "1" ]; then
  echo "Installing embedded AI Agent skill..."
  "${INSTALL_DIR}/izhuopian" skill install --output text || true
fi

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "Note: add ${INSTALL_DIR} to your PATH to run izhuopian directly." ;;
esac

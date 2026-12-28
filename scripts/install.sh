#!/bin/sh
set -eu

REPO="${IZHUOPIAN_REPO:-imlewc/izhuopian-cli}"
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

if [ -n "$MIRROR" ]; then
  MANIFEST_URL="${MIRROR%/}/manifest.json"
else
  MANIFEST_URL="https://github.com/${REPO}/releases/latest/download/manifest.json"
fi

echo "Fetching release manifest from ${MANIFEST_URL}..."
curl -fsSL "$MANIFEST_URL" -o "${TMP_DIR}/manifest.json"

PARSED="$(python3 - "${TMP_DIR}/manifest.json" "$PLATFORM" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    m = json.load(f)
asset = m.get("assets", {}).get(sys.argv[2])
if not asset:
    sys.exit(f"No asset found for {sys.argv[2]}")
print(f"{m['latest_version']}\t{asset['url']}\t{asset['sha256']}")
PY
)"

VERSION="$(printf '%s' "$PARSED" | cut -f1)"
ASSET_URL="$(printf '%s' "$PARSED" | cut -f2)"
EXPECTED_SHA="$(printf '%s' "$PARSED" | cut -f3)"

if [ -z "$ASSET_URL" ] || [ -z "$EXPECTED_SHA" ]; then
  echo "Invalid manifest entry for ${PLATFORM}" >&2
  exit 1
fi

ARCHIVE="${TMP_DIR}/izhuopian.tar.gz"
echo "Downloading izhuopian v${VERSION} (${PLATFORM})..."
curl -fsSL "$ASSET_URL" -o "$ARCHIVE"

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
  *) echo "Note: add ${INSTALL_DIR} to your PATH to run \`izhuopian\` directly." ;;
esac

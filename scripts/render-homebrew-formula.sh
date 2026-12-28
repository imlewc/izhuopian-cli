#!/usr/bin/env sh
set -eu

if [ "$#" -ne 2 ]; then
  echo "Usage: $0 <version> <checksums.txt>" >&2
  exit 1
fi

VERSION="${1#v}"
CHECKSUMS_FILE="$2"
REPO="imlewc/izhuopian-cli"

lookup_sha() {
  _name="$1"
  awk -v target="$_name" '{ f=$2; sub(/^\*/, "", f); if (f==target) { print $1; exit } }' "$CHECKSUMS_FILE"
}

SHA_DARWIN_ARM64="$(lookup_sha "izhuopian_${VERSION}_darwin_arm64.tar.gz")"
SHA_DARWIN_AMD64="$(lookup_sha "izhuopian_${VERSION}_darwin_amd64.tar.gz")"
SHA_LINUX_ARM64="$(lookup_sha "izhuopian_${VERSION}_linux_arm64.tar.gz")"
SHA_LINUX_AMD64="$(lookup_sha "izhuopian_${VERSION}_linux_amd64.tar.gz")"

for s in "$SHA_DARWIN_ARM64" "$SHA_DARWIN_AMD64" "$SHA_LINUX_ARM64" "$SHA_LINUX_AMD64"; do
  if [ -z "$s" ]; then
    echo "Missing checksum in $CHECKSUMS_FILE for version $VERSION" >&2
    exit 1
  fi
done

cat <<EOF
class Izhuopian < Formula
  desc "Official CLI & AI Agent Skill for i琢片 (https://top9.cc)"
  homepage "https://github.com/${REPO}"
  version "${VERSION}"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/${REPO}/releases/download/v${VERSION}/izhuopian_${VERSION}_darwin_arm64.tar.gz"
      sha256 "${SHA_DARWIN_ARM64}"
    end
    on_intel do
      url "https://github.com/${REPO}/releases/download/v${VERSION}/izhuopian_${VERSION}_darwin_amd64.tar.gz"
      sha256 "${SHA_DARWIN_AMD64}"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/${REPO}/releases/download/v${VERSION}/izhuopian_${VERSION}_linux_arm64.tar.gz"
      sha256 "${SHA_LINUX_ARM64}"
    end
    on_intel do
      url "https://github.com/${REPO}/releases/download/v${VERSION}/izhuopian_${VERSION}_linux_amd64.tar.gz"
      sha256 "${SHA_LINUX_AMD64}"
    end
  end

  def install
    bin.install "izhuopian"
  end

  def caveats
    <<~EOS
      Run the following commands to finish setup:
        izhuopian skill install   # Install embedded AI Agent Skill
        izhuopian auth login      # Scan WeChat QR code to authenticate
    EOS
  end

  test do
    assert_match "${VERSION}", shell_output("#{bin}/izhuopian --version")
  end
end
EOF

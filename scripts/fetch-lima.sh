#!/usr/bin/env bash
# Downloads the Lima releases used by the integration tests into bin/lima/<version>.
# The official archives are verified against pinned SHA-256 checksums, taken from
# the SHA256SUMS file of each GitHub release. Nothing is installed in the system.
#
# Supported hosts: Linux x86_64 and macOS arm64.
#
# Usage: scripts/fetch-lima.sh <version>...
# Decisions: specs/001-instance-manager/research.md (R18),
# specs/036-macos-support/research.md (R11).
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)

# platform is the suffix of the official archive name for this host.
case "$(uname -s)-$(uname -m)" in
  Linux-x86_64) platform=Linux-x86_64 ;;
  Darwin-arm64) platform=Darwin-arm64 ;;
  *)
    echo "integration tests are only prepared for Linux x86_64 and macOS arm64" >&2
    exit 1
    ;;
esac

checksum() {
  case "$1-$platform" in
    2.0.0-Linux-x86_64) echo e20350addf8b2bfe96baf7fc1619ce69b0f5bfeafc1dac0a651daf3c1092c297 ;;
    2.3.0-Linux-x86_64) echo cc8ba97f1c801b899f7c9eda9919dfc4ce4fa2c140c53e5add15aa2d0a1936f9 ;;
    2.0.0-Darwin-arm64) echo 2a3db0ac1ebb6cd8bc9000f4c1fa14da000d88e2b0f7492a5bcc0397f9723b6a ;;
    2.3.0-Darwin-arm64) echo b7af444bd8f91d3c307477e562f2cf3bd7595d62b9429185e4fa841563578cfc ;;
    *) echo "no pinned checksum for Lima $1 on $platform" >&2; return 1 ;;
  esac
}

# verify checks a SHA-256 with the tool each system ships: sha256sum on Linux
# and shasum on macOS (whose own sha256sum has different options).
verify() {
  case "$platform" in
    Darwin-*) echo "$1  $2" | shasum -a 256 --check --quiet ;;
    *) echo "$1  $2" | sha256sum --check --quiet ;;
  esac
}

for version in "$@"; do
  sha=$(checksum "$version")
  target="$root/bin/lima/$version"
  if [ -x "$target/bin/limactl" ]; then
    continue
  fi

  mkdir -p "$root/bin/lima"
  work=$(mktemp -d "$root/bin/lima/.download.XXXXXX")
  trap 'rm -rf "$work"' EXIT
  archive="lima-$version-$platform.tar.gz"
  echo "Downloading $archive"
  curl -fsSL --proto '=https' --tlsv1.2 -o "$work/$archive" \
    "https://github.com/lima-vm/lima/releases/download/v$version/$archive"
  verify "$sha" "$work/$archive"
  mkdir "$work/tree"
  tar -xzf "$work/$archive" -C "$work/tree" --no-same-owner
  rm -rf "$target"
  mv "$work/tree" "$target"
  rm -rf "$work"
  trap - EXIT
done

#!/usr/bin/env bash
# Downloads the Lima releases used by the integration tests into bin/lima/<version>.
# The official archives are verified against pinned SHA-256 checksums, taken from
# the SHA256SUMS file of each GitHub release. Nothing is installed in the system.
#
# Usage: scripts/fetch-lima.sh <version>...
# Decisions: specs/001-instance-manager/research.md (R18).
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)

checksum() {
  case "$1" in
    2.0.0) echo e20350addf8b2bfe96baf7fc1619ce69b0f5bfeafc1dac0a651daf3c1092c297 ;;
    2.3.0) echo cc8ba97f1c801b899f7c9eda9919dfc4ce4fa2c140c53e5add15aa2d0a1936f9 ;;
    *) echo "no pinned checksum for Lima $1" >&2; return 1 ;;
  esac
}

if [ "$(uname -s)-$(uname -m)" != "Linux-x86_64" ]; then
  echo "integration tests are only prepared for Linux x86_64" >&2
  exit 1
fi

for version in "$@"; do
  sha=$(checksum "$version")
  target="$root/bin/lima/$version"
  if [ -x "$target/bin/limactl" ]; then
    continue
  fi

  mkdir -p "$root/bin/lima"
  work=$(mktemp -d "$root/bin/lima/.download.XXXXXX")
  trap 'rm -rf "$work"' EXIT
  archive="lima-$version-Linux-x86_64.tar.gz"
  echo "Downloading $archive"
  curl -fsSL --proto '=https' --tlsv1.2 -o "$work/$archive" \
    "https://github.com/lima-vm/lima/releases/download/v$version/$archive"
  echo "$sha  $work/$archive" | sha256sum --check --quiet
  mkdir "$work/tree"
  tar -xzf "$work/$archive" -C "$work/tree" --no-same-owner
  rm -rf "$target"
  mv "$work/tree" "$target"
  rm -rf "$work"
  trap - EXIT
done

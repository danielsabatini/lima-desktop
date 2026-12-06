#!/usr/bin/env bash
# Builds the Lima Desktop binary with embedded build metadata without modifying
# tracked source files.
#
# Usage: VERSION=0.1.0 scripts/build-release.sh [output-path]
# Contract: specs/034-release-management/contracts/release.md
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
version=${VERSION:-dev}
output=${1:-"$root/dist/lima-desktop"}

if [ "$version" != "dev" ] && [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "build-release: VERSION must be 'dev' or X.Y.Z (got '$version')" >&2
  exit 1
fi

commit=${COMMIT:-}
if [ -z "$commit" ]; then
  if command -v git >/dev/null 2>&1 && git -C "$root" rev-parse --git-dir >/dev/null 2>&1; then
    commit=$(git -C "$root" rev-parse --short HEAD 2>/dev/null || echo "unknown")
    if [ "$version" = "dev" ] && [ -n "$(git -C "$root" status --porcelain 2>/dev/null)" ]; then
      commit="${commit}-dirty"
    fi
  else
    commit="unknown"
  fi
fi

build_time=${BUILD_TIME:-}
if [ -z "$build_time" ]; then
  if [ -n "${SOURCE_DATE_EPOCH:-}" ]; then
    build_time=$(date -u -d "@$SOURCE_DATE_EPOCH" +"%Y-%m-%dT%H:%M:%SZ")
  else
    build_time=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
  fi
fi

mkdir -p "$(dirname "$output")"
ldflags="-s -w -X lima-desktop/internal/buildinfo.Version=${version} -X lima-desktop/internal/buildinfo.Commit=${commit} -X lima-desktop/internal/buildinfo.BuildTime=${build_time}"

(
  cd "$root"
  CGO_ENABLED=1 go build -trimpath -ldflags "$ldflags" -o "$output" ./cmd/lima-desktop
)
echo "Built $output (version=$version commit=$commit built=$build_time)"

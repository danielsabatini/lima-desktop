#!/usr/bin/env bash
# Extracts the release notes section for X.Y.Z from CHANGELOG.md (Keep a
# Changelog 1.1) and fails if the version is invalid, missing or empty.
#
# Usage: scripts/extract-changelog.sh <X.Y.Z> [changelog-path]
# Contract: specs/034-release-management/contracts/release.md
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: extract-changelog.sh <X.Y.Z> [changelog-path]" >&2
  exit 1
fi

version=$1
root=$(cd "$(dirname "$0")/.." && pwd)
changelog=${2:-"$root/CHANGELOG.md"}

if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "extract-changelog: version must match X.Y.Z without prefix (got '$version')" >&2
  exit 1
fi

if [ ! -f "$changelog" ]; then
  echo "extract-changelog: file not found: $changelog" >&2
  exit 1
fi

notes=$(
  awk -v ver="$version" '
    $0 ~ "^## \\[" ver "\\]([[:space:]]|$)" { found=1; next }
    found && /^## \[/ { exit }
    found { print }
  ' "$changelog"
)

trimmed=$(printf '%s\n' "$notes" | sed '/^[[:space:]]*$/d')
if [ -z "$trimmed" ]; then
  echo "extract-changelog: missing or empty section '## [$version]' in $changelog" >&2
  exit 1
fi

printf '%s\n' "$notes" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}'

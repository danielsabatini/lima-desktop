#!/usr/bin/env bash
# Uploads all release assets to a draft, then publishes only the complete draft.
# Usage: bash scripts/publish-release.sh <owner/repo> <vX.Y.Z> <dist-dir>
# Contract: specs/037-macos-dmg-release/contracts/release.md
set -euo pipefail

fail() {
  echo "publish-release: $*" >&2
  exit 1
}

[ "$#" -eq 3 ] || fail "usage: publish-release.sh <owner/repo> <vX.Y.Z> <dist-dir>"
repo=$1
tag=$2
dist=$(cd -- "$3" && pwd -P)
[[ "$repo" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || fail "invalid repository '$repo'"
[[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] ||
  fail "invalid release tag '$tag'"

version=${tag#v}
linux="lima-desktop_${version}_linux_amd64"
macos="lima-desktop_${version}_darwin_arm64"
assets=(
  "$linux.AppImage"
  "$linux.AppImage.sigstore.json"
  "$linux.spdx.json"
  "$macos.dmg"
  "$macos.dmg.sigstore.json"
  "$macos.spdx.json"
  "SHA256SUMS.txt"
  "SHA256SUMS.txt.sigstore.json"
)
paths=()
for asset in "${assets[@]}"; do
  [ -f "$dist/$asset" ] && [ -s "$dist/$asset" ] || fail "missing or empty asset: $asset"
  paths+=("$dist/$asset")
done
notes="$dist/RELEASE_NOTES.md"
[ -s "$notes" ] || fail "missing or empty release notes"

# List releases with the write-scoped token so drafts are also visible. An API
# error must not be interpreted as permission to proceed.
tags=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[].tag_name')
if grep -Fxq -- "$tag" <<< "$tags"; then
  fail "release or draft '$tag' already exists"
fi

gh release create "$tag" --repo "$repo" --draft --verify-tag \
  --title "Lima Desktop $tag" --notes-file "$notes" "${paths[@]}"

expected=$(
  for asset in "${assets[@]}"; do
    printf '%s\tuploaded\n' "$asset"
  done | LC_ALL=C sort
)
release_status() {
  gh release view "$tag" --repo "$repo" --json isDraft,assets --jq \
    '.isDraft, (.assets | sort_by(.name)[] | [.name, .state] | @tsv)'
}

actual=$(release_status)
[ "$actual" = "true"$'\n'"$expected" ] || fail "draft does not have exactly the expected uploaded assets"

if ! gh release edit "$tag" --repo "$repo" --draft=false --verify-tag; then
  # The server may have published the draft before the response was lost.
  actual=$(release_status) || fail "could not confirm publication of '$tag'"
  [ "$actual" = "false"$'\n'"$expected" ] || fail "could not confirm publication of '$tag'"
fi

#!/usr/bin/env bash
# Packages the signed local application bundle in a read-only macOS disk image.
# Usage: VERSION=0.1.0 bash scripts/package-macos-dmg.sh <app-path> <output-dir>
# Contract: specs/037-macos-dmg-release/contracts/release.md
set -euo pipefail

fail() {
  echo "package-macos-dmg: $*" >&2
  exit 1
}

[ "$(uname -s)-$(uname -m)" = "Darwin-arm64" ] || fail "macOS arm64 only"
[ "$#" -eq 2 ] || fail "usage: package-macos-dmg.sh <app-path> <output-dir>"

version=${VERSION:-dev}
if [ "$version" != "dev" ] && [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  fail "VERSION must be 'dev' or X.Y.Z (got '$version')"
fi

app=$(cd -- "$1" 2>/dev/null && pwd -P) || fail "missing bundle: $1"
stem="lima-desktop_${version}_darwin_arm64"
[ "$(basename "$app")" = "$stem.app" ] || fail "expected a bundle named $stem.app"

mkdir -p -- "$2"
out=$(cd -- "$2" && pwd -P)
image="$out/$stem.dmg"
[ ! -d "$image" ] || fail "image destination is a directory: $image"

# Create the image on the destination filesystem so replacing it is atomic.
work=$(mktemp -d "$out/.macos-dmg.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/volume"
ditto "$app" "$work/volume/Lima Desktop.app"
ln -s /Applications "$work/volume/Applications"
hdiutil create -volname "Lima Desktop" -srcfolder "$work/volume" \
  -format UDZO -fs HFS+ "$work/$stem.dmg"
mv -f -- "$work/$stem.dmg" "$image"
echo "Packaged $image"

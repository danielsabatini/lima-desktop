#!/usr/bin/env bash
# Packages the Lima Desktop binary as a macOS application bundle for Apple
# Silicon, using only tools that come with macOS: swift (icon), sips and iconutil
# (icns), plutil and codesign (ad-hoc signature, which needs no credentials).
# The bundle is for local use: it is neither notarized nor published.
#
# Usage: VERSION=0.1.0 scripts/package-macos-app.sh <binary> <output-dir>
# Output: <output-dir>/lima-desktop_<version>_darwin_arm64.app
# Contract: specs/036-macos-support/contracts/macos.md
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: package-macos-app.sh <binary> <output-dir>" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
binary=$1
output=$2
version=${VERSION:-dev}

if [ "$(uname -s)-$(uname -m)" != "Darwin-arm64" ]; then
  echo "package-macos-app: the application bundle is built on macOS arm64 only" >&2
  exit 1
fi
if [ "$version" != "dev" ] && [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "package-macos-app: VERSION must be 'dev' or X.Y.Z (got '$version')" >&2
  exit 1
fi
if [ ! -x "$binary" ] || [ ! -s "$binary" ]; then
  echo "package-macos-app: missing or non-executable binary: $binary" >&2
  exit 1
fi

# CFBundleVersion must be numeric, so a build without a version is 0.0.0.
bundle_version=$version
if [ "$version" = "dev" ]; then
  bundle_version=0.0.0
fi

app="$output/lima-desktop_${version}_darwin_arm64.app"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp "$binary" "$app/Contents/MacOS/lima-desktop"
chmod 755 "$app/Contents/MacOS/lima-desktop"

# The icon is rendered from the SVG of the application, so there is no second
# copy of it to keep in step. The first run of swift is slow (it warms a cache).
iconset="$work/lima-desktop.iconset"
mkdir -p "$iconset"
swift "$root/scripts/render-icon.swift" "$root/internal/ui/assets/icon.svg" "$work/icon-1024.png" 1024
for size in 16 32 128 256 512; do
  double=$((size * 2))
  sips -z "$size" "$size" "$work/icon-1024.png" --out "$iconset/icon_${size}x${size}.png" >/dev/null
  sips -z "$double" "$double" "$work/icon-1024.png" --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$app/Contents/Resources/lima-desktop.icns"

cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>Lima Desktop</string>
  <key>CFBundleDisplayName</key><string>Lima Desktop</string>
  <key>CFBundleIdentifier</key><string>io.github.danielsabatini.lima-desktop</string>
  <key>CFBundleExecutable</key><string>lima-desktop</string>
  <key>CFBundleIconFile</key><string>lima-desktop</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>${bundle_version}</string>
  <key>CFBundleVersion</key><string>${bundle_version}</string>
  <key>LSMinimumSystemVersion</key><string>13.5</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSPrincipalClass</key><string>NSApplication</string>
</dict>
</plist>
PLIST
plutil -lint "$app/Contents/Info.plist" >/dev/null

# Apple Silicon only runs signed code. An ad-hoc signature needs no credentials
# and does not replace the signature and notarization of a published release.
codesign --force --sign - --timestamp=none "$app" >/dev/null 2>&1
echo "Packaged $app (version=$version)"

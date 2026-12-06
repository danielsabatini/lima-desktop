#!/usr/bin/env bash
# Packages a compiled Linux AMD64 binary of Lima Desktop as a self-contained
# AppImage using a checksum-pinned appimagetool release, and writes SHA256SUMS.txt.
#
# Usage: VERSION=0.1.0 scripts/package-appimage.sh <binary-path> [output-dir]
# Contract: specs/034-release-management/contracts/release.md
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: package-appimage.sh <binary-path> [output-dir]" >&2
  exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
binary=$1
out_dir=${2:-"$root/dist"}
version=${VERSION:-dev}

if [ "$version" != "dev" ] && [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "package-appimage: VERSION must be 'dev' or X.Y.Z (got '$version')" >&2
  exit 1
fi

if [ ! -x "$binary" ]; then
  echo "package-appimage: executable binary not found: $binary" >&2
  exit 1
fi

if [ "$(uname -s)-$(uname -m)" != "Linux-x86_64" ]; then
  echo "package-appimage: Linux x86_64 host required" >&2
  exit 1
fi

icon_src="$root/internal/ui/assets/icon.svg"
if [ ! -f "$icon_src" ]; then
  echo "package-appimage: icon not found: $icon_src" >&2
  exit 1
fi

# Pinned AppImage/appimagetool release 1.9.1 (specs/034-release-management/research.md R4).
appimagetool_version="1.9.1"
appimagetool_sha="ed4ce84f0d9caff66f50bcca6ff6f35aae54ce8135408b3fa33abfc3cb384eb0"

resolve_appimagetool() {
  if [ -n "${APPIMAGETOOL:-}" ]; then
    if [ ! -x "$APPIMAGETOOL" ]; then
      echo "package-appimage: APPIMAGETOOL is not executable: $APPIMAGETOOL" >&2
      exit 1
    fi
    echo "$APPIMAGETOOL"
    return
  fi

  local cached="$root/bin/tools/appimagetool-${appimagetool_version}-x86_64.AppImage"
  if [ -x "$cached" ] && echo "$appimagetool_sha  $cached" | sha256sum --check --quiet 2>/dev/null; then
    echo "$cached"
    return
  fi

  mkdir -p "$root/bin/tools"
  local tmp
  tmp=$(mktemp "$root/bin/tools/.appimagetool.XXXXXX")
  trap 'rm -f "$tmp"' RETURN
  echo "Downloading appimagetool ${appimagetool_version}..." >&2
  curl -fsSL --proto '=https' --tlsv1.2 -o "$tmp" \
    "https://github.com/AppImage/appimagetool/releases/download/${appimagetool_version}/appimagetool-x86_64.AppImage"
  echo "$appimagetool_sha  $tmp" | sha256sum --check --quiet
  chmod 0755 "$tmp"
  mv -f "$tmp" "$cached"
  echo "$cached"
}

tool=$(resolve_appimagetool)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

appdir="$work/LimaDesktop.AppDir"
mkdir -p "$appdir/usr/bin" "$appdir/usr/share/icons/hicolor/scalable/apps"

cp "$binary" "$appdir/usr/bin/lima-desktop"
chmod 0755 "$appdir/usr/bin/lima-desktop"

cp "$icon_src" "$appdir/lima-desktop.svg"
cp "$icon_src" "$appdir/.DirIcon"
cp "$icon_src" "$appdir/usr/share/icons/hicolor/scalable/apps/lima-desktop.svg"
chmod 0644 "$appdir/lima-desktop.svg" "$appdir/.DirIcon" "$appdir/usr/share/icons/hicolor/scalable/apps/lima-desktop.svg"

cat >"$appdir/lima-desktop.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Lima Desktop
Comment=Graphical interface to manage Lima virtual machines
Exec=lima-desktop
Icon=lima-desktop
Terminal=false
Categories=System;
EOF
chmod 0644 "$appdir/lima-desktop.desktop"

cat >"$appdir/AppRun" <<'EOF'
#!/bin/sh
set -eu
HERE=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
exec "$HERE/usr/bin/lima-desktop" "$@"
EOF
chmod 0755 "$appdir/AppRun"

mkdir -p "$out_dir"
artifact_name="lima-desktop_${version}_linux_amd64.AppImage"
artifact_path="$out_dir/$artifact_name"

ARCH=x86_64 "$tool" --appimage-extract-and-run "$appdir" "$artifact_path"
chmod 0755 "$artifact_path"

(
  cd "$out_dir"
  sha256sum "$artifact_name" > SHA256SUMS.txt
)
echo "Packaged $artifact_path"

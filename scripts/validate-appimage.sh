#!/usr/bin/env bash
# Validates a packaged Linux AMD64 AppImage artifact for integrity, checksum,
# architecture, AppDir contents, host-environment safety and --version output
# without requiring FUSE or a graphical display server.
#
# Usage: scripts/validate-appimage.sh <appimage-path> [expected-version]
# Contract: specs/034-release-management/contracts/release.md
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: validate-appimage.sh <appimage-path> [expected-version]" >&2
  exit 1
fi

artifact=$(realpath "$1")
expected_version=${2:-}
dir=$(dirname "$artifact")
name=$(basename "$artifact")

if [ ! -x "$artifact" ] || [ ! -s "$artifact" ]; then
  echo "validate-appimage: missing or non-executable artifact: $artifact" >&2
  exit 1
fi

if [[ ! "$name" =~ ^lima-desktop_(dev|(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*))_linux_amd64\.AppImage$ ]]; then
  echo "validate-appimage: invalid artifact name '$name'" >&2
  exit 1
fi

parsed_version=${BASH_REMATCH[1]}
if [ -z "$expected_version" ]; then
  expected_version="$parsed_version"
elif [ "$expected_version" != "$parsed_version" ]; then
  echo "validate-appimage: filename version '$parsed_version' != expected '$expected_version'" >&2
  exit 1
fi

if [ "${ALLOW_SCRIPT_ARTIFACT_FOR_TEST:-0}" != "1" ]; then
  file_info=$(file -b "$artifact")
  if [[ "$file_info" != *"ELF 64-bit"* ]] || [[ "$file_info" != *"x86-64"* ]]; then
    echo "validate-appimage: unexpected binary architecture: $file_info" >&2
    exit 1
  fi
fi

if [ -f "$dir/SHA256SUMS.txt" ]; then
  (
    cd "$dir"
    grep -F "  $name" SHA256SUMS.txt | sha256sum --check --strict --quiet
  )
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

version_out=$(HOME="$work/home" XDG_RUNTIME_DIR="$work/run" "$artifact" --appimage-extract-and-run --version)
for needle in "Lima Desktop ${expected_version}" "Commit:" "Built:" "Platform: linux/amd64"; do
  if [[ "$version_out" != *"$needle"* ]]; then
    echo "validate-appimage: --version output missing '$needle':"$'\n'"$version_out" >&2
    exit 1
  fi
done

(
  cd "$work"
  "$artifact" --appimage-extract >/dev/null
)

extracted="$work/squashfs-root"
for required in \
  "$extracted/AppRun" \
  "$extracted/lima-desktop.desktop" \
  "$extracted/lima-desktop.svg" \
  "$extracted/.DirIcon" \
  "$extracted/usr/bin/lima-desktop" \
  "$extracted/usr/share/icons/hicolor/scalable/apps/lima-desktop.svg"; do
  if [ ! -e "$required" ]; then
    echo "validate-appimage: missing inside AppDir: $required" >&2
    exit 1
  fi
done

if [ ! -x "$extracted/AppRun" ] || [ ! -x "$extracted/usr/bin/lima-desktop" ]; then
  echo "validate-appimage: AppRun or binary is not executable inside AppDir" >&2
  exit 1
fi

if grep -q 'LD_LIBRARY_PATH' "$extracted/AppRun"; then
  echo "validate-appimage: AppRun must not inject LD_LIBRARY_PATH" >&2
  exit 1
fi

if [ -d "$extracted/usr/lib" ] && find "$extracted/usr/lib" -name '*.so*' -print -quit | grep -q .; then
  echo "validate-appimage: AppDir must not bundle host system shared libraries" >&2
  exit 1
fi

if ! grep -q '^Exec=lima-desktop$' "$extracted/lima-desktop.desktop" || ! grep -q '^Icon=lima-desktop$' "$extracted/lima-desktop.desktop"; then
  echo "validate-appimage: invalid desktop metadata in lima-desktop.desktop" >&2
  exit 1
fi

echo "Validated $name (version=$expected_version)"

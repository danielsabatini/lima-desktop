#!/usr/bin/env bash
# Mounts an image read-only, checks its app bundle, and dismounts it on exit.
# Usage: bash scripts/validate-macos-dmg.sh <dmg-path> [expected-version [reference-executable]]
# Contract: specs/037-macos-dmg-release/contracts/release.md
set -euo pipefail

fail() {
  echo "validate-macos-dmg: $*" >&2
  exit 1
}

[ "$(uname -s)-$(uname -m)" = "Darwin-arm64" ] || fail "macOS arm64 only"
[ "$#" -ge 1 ] && [ "$#" -le 3 ] || fail "usage: validate-macos-dmg.sh <dmg-path> [expected-version [reference-executable]]"

[ -f "$1" ] && [ -s "$1" ] || fail "missing or empty image: $1"
name=$(basename -- "$1")
if [[ ! "$name" =~ ^lima-desktop_(dev|(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*))_darwin_arm64\.dmg$ ]]; then
  fail "invalid image name '$name'"
fi
version=${BASH_REMATCH[1]}
expected_version=${2:-"$version"}
[ "$version" = "$expected_version" ] || fail "filename version '$version' != expected '$expected_version'"
image="$(cd -- "$(dirname -- "$1")" && pwd -P)/$name"
root=$(cd -- "$(dirname -- "$0")" && pwd -P)

work=$(mktemp -d "${TMPDIR:-/tmp}/lima-desktop-dmg.XXXXXX")
work=$(cd -- "$work" && pwd -P)
mount_dir="$work/volume"
mkdir "$mount_dir"

cleanup() {
  local result=$?
  local mounts
  trap - EXIT
  if ! mounts=$(/sbin/mount); then
    fail "could not check mount status; left $work for inspection"
  fi
  if [[ "$mounts" == *" on $mount_dir ("* ]]; then
    if ! hdiutil detach "$mount_dir"; then
      sleep 1
      hdiutil detach "$mount_dir" || hdiutil detach -force "$mount_dir" || true
    fi
    if ! mounts=$(/sbin/mount) || [[ "$mounts" == *" on $mount_dir ("* ]]; then
      fail "could not confirm that $mount_dir was detached"
    fi
  fi
  # Never recursively remove a mount point, even if cleanup was interrupted.
  rmdir "$mount_dir" "$work"
  if [ "$result" -eq 0 ]; then
    echo "Validated $name (version=$version)"
  fi
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

hdiutil attach "$image" -readonly -verify -nobrowse -noautoopen -mountpoint "$mount_dir" ||
  fail "could not mount $image"
volume_info=$(diskutil info -plist "$mount_dir")
[ "$(plutil -extract VolumeName raw -o - - <<< "$volume_info")" = "Lima Desktop" ] ||
  fail "unexpected volume name"
[ "$(plutil -extract WritableVolume raw -o - - <<< "$volume_info")" = "false" ] ||
  fail "volume is not read-only"

app="$mount_dir/Lima Desktop.app"
[ -d "$app" ] && [ ! -L "$app" ] || fail "missing application bundle inside the image"
link="$mount_dir/Applications"
[ -L "$link" ] || fail "missing Applications symlink"
[ "$(readlink "$link")" = "/Applications" ] || fail "Applications symlink must point to /Applications"

bash "$root/validate-macos-app.sh" --inside-dmg "$app" "$version"
if [ "$#" -eq 3 ]; then
  cmp -s -- "$app/Contents/MacOS/lima-desktop" "$3" || fail "mounted executable does not match the reference executable"
fi

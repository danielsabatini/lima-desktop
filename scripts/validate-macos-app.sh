#!/usr/bin/env bash
# Validates the application bundle made by package-macos-app.sh: name, structure,
# property list, architecture, icon, ad-hoc signature and --version output.
#
# Usage: scripts/validate-macos-app.sh <app-path> [expected-version]
# Contract: specs/036-macos-support/contracts/macos.md
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: validate-macos-app.sh <app-path> [expected-version]" >&2
  exit 1
fi

fail() {
  echo "validate-macos-app: $*" >&2
  exit 1
}

app=$(cd "$1" 2>/dev/null && pwd) || fail "missing bundle: $1"
name=$(basename "$app")
expected_version=${2:-}

if [[ ! "$name" =~ ^lima-desktop_(dev|(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*))_darwin_arm64\.app$ ]]; then
  fail "invalid bundle name '$name'"
fi
parsed_version=${BASH_REMATCH[1]}
if [ -z "$expected_version" ]; then
  expected_version=$parsed_version
elif [ "$expected_version" != "$parsed_version" ]; then
  fail "filename version '$parsed_version' != expected '$expected_version'"
fi

executable="$app/Contents/MacOS/lima-desktop"
plist="$app/Contents/Info.plist"
icon="$app/Contents/Resources/lima-desktop.icns"
for required in "$plist" "$executable" "$icon"; do
  [ -s "$required" ] || fail "missing inside the bundle: $required"
done
[ -x "$executable" ] || fail "the executable is not executable"
plutil -lint "$plist" >/dev/null || fail "Info.plist is not valid"

read_plist() {
  plutil -extract "$1" raw -o - "$plist" 2>/dev/null || fail "Info.plist has no $1"
}
bundle_version=$expected_version
if [ "$expected_version" = "dev" ]; then
  bundle_version=0.0.0
fi
[ "$(read_plist CFBundleExecutable)" = "lima-desktop" ] || fail "CFBundleExecutable is not lima-desktop"
[ "$(read_plist CFBundleIdentifier)" = "io.github.danielsabatini.lima-desktop" ] || fail "unexpected CFBundleIdentifier"
[ "$(read_plist CFBundleName)" = "Lima Desktop" ] || fail "unexpected CFBundleName"
[ "$(read_plist CFBundleShortVersionString)" = "$bundle_version" ] || fail "CFBundleShortVersionString is not $bundle_version"
[ "$(read_plist CFBundleVersion)" = "$bundle_version" ] || fail "CFBundleVersion is not $bundle_version"
[ "$(read_plist LSMinimumSystemVersion)" = "13.5" ] || fail "LSMinimumSystemVersion is not 13.5"

if [ "${ALLOW_SCRIPT_ARTIFACT_FOR_TEST:-0}" != "1" ]; then
  file_info=$(file -b "$executable")
  if [[ "$file_info" != *"Mach-O 64-bit"* ]] || [[ "$file_info" != *"arm64"* ]]; then
    fail "unexpected binary architecture: $file_info"
  fi
fi
[[ "$(file -b "$icon")" == *"Mac OS X icon"* ]] || fail "the icon is not an icns file"

codesign --verify --deep --strict "$app" 2>/dev/null || fail "the code signature does not verify"
# The output is read whole: grep -q would close the pipe early, and with
# pipefail that makes codesign look like a failure.
signature=$(codesign -dv "$app" 2>&1 || true)
if [[ "$signature" != *"Signature=adhoc"* ]]; then
  fail "the signature is not ad-hoc: a local bundle needs no credentials"
fi

version_out=$("$executable" --version)
for needle in "Lima Desktop ${expected_version}" "Commit:" "Built:" "Platform: darwin/arm64"; do
  if [[ "$version_out" != *"$needle"* ]]; then
    fail "--version output missing '$needle':"$'\n'"$version_out"
  fi
done
echo "Validated $app"

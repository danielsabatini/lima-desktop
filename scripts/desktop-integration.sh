#!/bin/sh
# Installs or removes, for the current user only, the icon of Lima Desktop and a
# hidden application entry, which Linux desktops use to show the icon of the
# window. It never needs administrator privileges.
#
# Usage: scripts/desktop-integration.sh install|uninstall
# Contract: specs/002-visual-identity/contracts/desktop-integration.md
set -eu
umask 022

fail() {
  echo "desktop-integration: $*" >&2
  exit 1
}

usage="usage: desktop-integration.sh install|uninstall"
[ "$#" -eq 1 ] || fail "$usage"

# The desktop entry is a Linux convention. On macOS the icon and the name come
# from the application bundle, so there is nothing to install or remove.
if [ "$(uname -s)" = "Darwin" ]; then
  echo "desktop-integration: on macOS the icon comes from the application bundle; run 'make package-macos-app'." >&2
  exit 0
fi

# A relative XDG_DATA_HOME is invalid and ignored, as the specification requires.
case "${XDG_DATA_HOME:-}" in
  /*) data=$XDG_DATA_HOME ;;
  *)
    case "${HOME:-}" in
      /*) data=$HOME/.local/share ;;
      *) fail "HOME is not set to an absolute path" ;;
    esac
    ;;
esac

entry=$data/applications/lima-desktop.desktop
icon=$data/icons/hicolor/scalable/apps/lima-desktop.svg
# These lines identify the files written by this script.
entry_mark='X-Lima-Desktop-Managed=true'
icon_mark='<!-- lima-desktop icon -->'

exists() {
  [ -e "$1" ] || [ -L "$1" ]
}

# owned reports that a file was written by this script. Symbolic links never are,
# so that nothing is written or removed through them.
owned() {
  [ -f "$1" ] && [ ! -L "$1" ] && grep -qF -- "$2" "$1"
}

writable() {
  if exists "$1" && ! owned "$1" "$2"; then
    fail "$1 exists and was not installed by Lima Desktop; nothing was changed"
  fi
}

# place moves a complete temporary file over the target.
place() {
  chmod 644 "$1"
  mv -f -- "$1" "$2"
  echo "Installed $2"
}

install_files() {
  source_icon=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)/internal/ui/assets/icon.svg
  [ -f "$source_icon" ] || fail "icon not found: $source_icon"
  # Both are checked before either is written.
  writable "$entry" "$entry_mark"
  writable "$icon" "$icon_mark"

  new_directory=false
  [ -d "$(dirname -- "$icon")" ] || new_directory=true

  mkdir -p -- "$(dirname -- "$entry")" "$(dirname -- "$icon")"

  temporary=$(mktemp "$icon.XXXXXX")
  trap 'rm -f -- "$temporary"' EXIT
  cat -- "$source_icon" >"$temporary"
  place "$temporary" "$icon"

  temporary=$(mktemp "$entry.XXXXXX")
  cat >"$temporary" <<ENTRY
[Desktop Entry]
Type=Application
Name=Lima Desktop
Exec=lima-desktop
Icon=lima-desktop
NoDisplay=true
$entry_mark
ENTRY
  place "$temporary" "$entry"

  # A running desktop does not look into an icon directory created after it
  # started.
  if [ "$new_directory" = true ]; then
    echo "If the task bar shows a generic icon, log out and back in."
  fi
}

remove() {
  if owned "$1" "$2"; then
    rm -f -- "$1"
    echo "Removed $1"
  elif exists "$1"; then
    echo "Kept $1: it was not installed by Lima Desktop"
  fi
}

case "$1" in
  install) install_files ;;
  uninstall)
    remove "$entry" "$entry_mark"
    remove "$icon" "$icon_mark"
    ;;
  *) fail "$usage" ;;
esac

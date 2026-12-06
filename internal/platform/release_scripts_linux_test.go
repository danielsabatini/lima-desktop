package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	buildReleaseScript     = "../../scripts/build-release.sh"
	packageAppImageScript  = "../../scripts/package-appimage.sh"
	validateAppImageScript = "../../scripts/validate-appimage.sh"
	extractChangelogScript = "../../scripts/extract-changelog.sh"
)

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	write(t, path, content)
	//nolint:gosec // G302: test creates executable mock binaries inside t.TempDir().
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func runReleaseScript(t *testing.T, script string, extraEnv []string, args ...string) (string, error) {
	t.Helper()
	//nolint:gosec // G204: test executes versioned repository scripts with test-controlled args.
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}, extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestBuildReleaseRejectsInvalidVersion(t *testing.T) {
	outDir := t.TempDir()
	for _, bad := range []string{"v0.1.0", "0.1", "latest", "01.0.0", "0.1.0-alpha"} {
		out, err := runReleaseScript(t, buildReleaseScript,
			[]string{"VERSION=" + bad}, filepath.Join(outDir, "lima-desktop"))
		if err == nil {
			t.Errorf("VERSION=%q unexpectedly succeeded:\n%s", bad, out)
		}
	}
}

func TestPackageAndValidateAppImageContract(t *testing.T) {
	work := t.TempDir()
	binDir := filepath.Join(work, "bin")
	distDir := filepath.Join(work, "dist")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Fake binary responding to --version like cmd/lima-desktop.
	fakeBin := filepath.Join(binDir, "lima-desktop")
	writeExecutable(t, fakeBin, `#!/bin/sh
if [ "$#" -eq 1 ] && [ "$1" = "--version" ]; then
  printf 'Lima Desktop 0.1.0\nCommit: abc1234\nBuilt: 2026-12-05T18:00:00Z\nPlatform: linux/amd64\n'
  exit 0
fi
exit 1
`)

	// Offline fake appimagetool that verifies AppDir structure and emits a self-extractable fake AppImage.
	fakeTool := filepath.Join(binDir, "appimagetool")
	writeExecutable(t, fakeTool, `#!/bin/sh
set -eu
[ "$1" = "--appimage-extract-and-run" ]
appdir=$2
out=$3
[ -x "$appdir/AppRun" ]
[ -f "$appdir/lima-desktop.desktop" ]
[ -f "$appdir/lima-desktop.svg" ]
[ -f "$appdir/.DirIcon" ]
[ -x "$appdir/usr/bin/lima-desktop" ]
[ -f "$appdir/usr/share/icons/hicolor/scalable/apps/lima-desktop.svg" ]
if grep -q 'LD_LIBRARY_PATH' "$appdir/AppRun"; then
  echo "AppRun must not set LD_LIBRARY_PATH" >&2
  exit 1
fi
archive="$out.tar.gz"
tar -czf "$archive" -C "$(dirname "$appdir")" "$(basename "$appdir")"
cat >"$out" <<'EOF'
#!/bin/sh
set -eu
# ELF 64-bit x86-64 test marker for offline script test
dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
if [ "${1:-}" = "--appimage-extract" ]; then
  rm -rf squashfs-root
  mkdir -p squashfs-root
  tar -xzf "$0.payload.tar.gz" -C squashfs-root --strip-components=1
  exit 0
fi
if [ "${1:-}" = "--appimage-extract-and-run" ]; then
  shift
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  tar -xzf "$0.payload.tar.gz" -C "$tmp" --strip-components=1
  exec "$tmp/AppRun" "$@"
fi
exit 1
EOF
mv "$archive" "$out.payload.tar.gz"
chmod +x "$out"
`)

	out, err := runReleaseScript(t, packageAppImageScript,
		[]string{"VERSION=0.1.0", "APPIMAGETOOL=" + fakeTool}, fakeBin, distDir)
	if err != nil {
		t.Fatalf("package-appimage.sh failed: %v\n%s", err, out)
	}

	artifact := filepath.Join(distDir, "lima-desktop_0.1.0_linux_amd64.AppImage")
	if _, err := os.Stat(artifact); err != nil {
		t.Fatalf("missing artifact %s: %v", artifact, err)
	}
	sums := string(read(t, filepath.Join(distDir, "SHA256SUMS.txt")))
	if !strings.Contains(sums, "lima-desktop_0.1.0_linux_amd64.AppImage") {
		t.Errorf("SHA256SUMS.txt missing artifact name:\n%s", sums)
	}

	valOut, err := runReleaseScript(t, validateAppImageScript,
		[]string{"ALLOW_SCRIPT_ARTIFACT_FOR_TEST=1"}, artifact, "0.1.0")
	if err != nil {
		t.Fatalf("validate-appimage.sh failed: %v\n%s", err, valOut)
	}
}

func TestExtractChangelog(t *testing.T) {
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	write(t, changelog, `# Changelog

## [Unreleased]

### Added

- Something unreleased.

## [0.1.0] - 2026-12-05

### Added

- Initial release for Linux AMD64.

### Fixed

- Sample fix.

## [0.0.1] - 2026-11-30

- Earlier note.
`)

	out, err := runReleaseScript(t, extractChangelogScript, nil, "0.1.0", changelog)
	if err != nil {
		t.Fatalf("extract-changelog.sh failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Initial release for Linux AMD64.") || strings.Contains(out, "Something unreleased.") || strings.Contains(out, "Earlier note.") {
		t.Errorf("extracted wrong section:\n%s", out)
	}

	if badOut, err := runReleaseScript(t, extractChangelogScript, nil, "9.9.9", changelog); err == nil {
		t.Errorf("missing version unexpectedly succeeded:\n%s", badOut)
	}
	if badTag, err := runReleaseScript(t, extractChangelogScript, nil, "v0.1.0", changelog); err == nil {
		t.Errorf("prefixed version unexpectedly succeeded:\n%s", badTag)
	}

	emptySection := filepath.Join(t.TempDir(), "CHANGELOG.md")
	write(t, emptySection, "## [0.1.0]\n\n## [0.0.1]\n- Old\n")
	if emptyOut, err := runReleaseScript(t, extractChangelogScript, nil, "0.1.0", emptySection); err == nil {
		t.Errorf("empty section unexpectedly succeeded:\n%s", emptyOut)
	}
}

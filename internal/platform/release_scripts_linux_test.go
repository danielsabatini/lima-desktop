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
	packageMacOSDMGScript  = "../../scripts/package-macos-dmg.sh"
	validateMacOSDMGScript = "../../scripts/validate-macos-dmg.sh"
	extractChangelogScript = "../../scripts/extract-changelog.sh"
	publishReleaseScript   = "../../scripts/publish-release.sh"
)

func TestMacOSDMGScriptsRefuseLinux(t *testing.T) {
	output := t.TempDir()
	for _, script := range []string{packageMacOSDMGScript, validateMacOSDMGScript} {
		out, err := runReleaseScript(t, script, nil, "test.dmg", output)
		if err == nil || !strings.Contains(out, "macOS arm64 only") {
			t.Errorf("%s: %v, output %q, want refusal on Linux", script, err, out)
		}
	}
	if entries, err := os.ReadDir(output); err != nil || len(entries) != 0 {
		t.Fatalf("refused command changed the output directory: %v, %v", entries, err)
	}
}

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
	for _, version := range []string{"0.1.0", "dev"} {
		t.Run(version, func(t *testing.T) {
			testPackageAndValidateAppImage(t, version)
		})
	}
}

func testPackageAndValidateAppImage(t *testing.T, version string) {
	t.Helper()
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
  printf 'Lima Desktop `+version+`\nCommit: abc1234\nBuilt: 2026-12-05T18:00:00Z\nPlatform: linux/amd64\n'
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
		[]string{"VERSION=" + version, "APPIMAGETOOL=" + fakeTool}, fakeBin, distDir)
	if err != nil {
		t.Fatalf("package-appimage.sh failed: %v\n%s", err, out)
	}

	name := "lima-desktop_" + version + "_linux_amd64.AppImage"
	artifact := filepath.Join(distDir, name)
	if _, err := os.Stat(artifact); err != nil {
		t.Fatalf("missing artifact %s: %v", artifact, err)
	}
	sums := string(read(t, filepath.Join(distDir, "SHA256SUMS.txt")))
	if !strings.Contains(sums, name) {
		t.Errorf("SHA256SUMS.txt missing artifact name:\n%s", sums)
	}

	valOut, err := runReleaseScript(t, validateAppImageScript,
		[]string{"ALLOW_SCRIPT_ARTIFACT_FOR_TEST=1"}, artifact, version)
	if err != nil {
		t.Fatalf("validate-appimage.sh failed: %v\n%s", err, valOut)
	}
}

func TestPublishReleasePromotesOnlyCompleteDraft(t *testing.T) {
	for _, tc := range []struct {
		mode   string
		stages string
		ok     bool
	}{
		{"success", "list create view edit", true},
		{"existing", "list", false},
		{"list-error", "list", false},
		{"upload-error", "list create", false},
		{"missing", "list create view", false},
		{"extra", "list create view", false},
		{"duplicate", "list create view", false},
		{"incomplete", "list create view", false},
		{"draft-promoted-externally", "list create view", false},
		{"edit-response-lost", "list create view edit view", true},
		{"edit-error", "list create view edit view", false},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			testPublishRelease(t, tc.mode, tc.stages, tc.ok)
		})
	}
}

func testPublishRelease(t *testing.T, mode, wantStages string, wantSuccess bool) {
	t.Helper()
	work := t.TempDir()
	logPath := filepath.Join(work, "calls")
	write(t, logPath, "")
	write(t, filepath.Join(work, "RELEASE_NOTES.md"), "Test notes")
	assets := []string{
		"lima-desktop_0.1.0_linux_amd64.AppImage",
		"lima-desktop_0.1.0_linux_amd64.AppImage.sigstore.json",
		"lima-desktop_0.1.0_linux_amd64.spdx.json",
		"lima-desktop_0.1.0_darwin_arm64.dmg",
		"lima-desktop_0.1.0_darwin_arm64.dmg.sigstore.json",
		"lima-desktop_0.1.0_darwin_arm64.spdx.json",
		"SHA256SUMS.txt",
		"SHA256SUMS.txt.sigstore.json",
	}
	for _, name := range assets {
		write(t, filepath.Join(work, name), "test contents")
	}
	writeExecutable(t, filepath.Join(work, "gh"), `#!/usr/bin/env bash
set -euo pipefail
case "$*" in
  'api --paginate repos/test/lima-desktop/releases?per_page=100 --jq .[].tag_name')
    echo list >>"$LOG"
    if [ "$MODE" = existing ]; then echo v0.1.0; fi
    [ "$MODE" != list-error ]
    ;;
  'release create v0.1.0 --repo test/lima-desktop --draft --verify-tag --title Lima Desktop v0.1.0 --notes-file '*)
    echo create >>"$LOG"
    shift 11
    [ "$#" -eq 8 ]
    for asset in "$@"; do printf '%s\n' "$(basename "$asset")"; done >"$LOG.assets"
    [ "$MODE" != upload-error ]
    ;;
  'release view v0.1.0 --repo test/lima-desktop --json isDraft,assets --jq '*)
    echo view >>"$LOG"
    asset_list="$LOG.assets"
    case "$MODE" in
      missing) sed '$d' "$asset_list" >"$LOG.changed"; asset_list="$LOG.changed" ;;
      extra) { cat "$asset_list"; echo extra; } >"$LOG.changed"; asset_list="$LOG.changed" ;;
      duplicate) { sed '$d' "$asset_list"; head -n 1 "$asset_list"; } >"$LOG.changed"; asset_list="$LOG.changed" ;;
    esac
    state=uploaded
    if [ "$MODE" = incomplete ]; then state=new; fi
    is_draft=true
    if [ "$MODE" = draft-promoted-externally ] || [ -f "$LOG.published" ]; then is_draft=false; fi
    echo "$is_draft"
    LC_ALL=C sort "$asset_list" | while IFS= read -r name; do
      printf '%s\t%s\n' "$name" "$state"
    done
    ;;
  'release edit v0.1.0 --repo test/lima-desktop --draft=false --verify-tag')
    echo edit >>"$LOG"
    if [ "$MODE" = edit-error ]; then exit 1; fi
    touch "$LOG.published"
    [ "$MODE" != edit-response-lost ]
    ;;
  *) printf 'Unexpected gh arguments: %s\n' "$*" >&2; exit 1 ;;
esac
`)
	env := []string{"PATH=" + work + ":" + os.Getenv("PATH"), "MODE=" + mode, "LOG=" + logPath}
	out, err := runReleaseScript(t, publishReleaseScript, env, "test/lima-desktop", "v0.1.0", work)
	if (err == nil) != wantSuccess {
		t.Errorf("publish = %v, output %q, want success = %t", err, out, wantSuccess)
	}
	if stages := strings.Join(strings.Fields(string(read(t, logPath))), " "); stages != wantStages {
		t.Errorf("gh calls = %q, want %q\n%s", stages, wantStages, out)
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

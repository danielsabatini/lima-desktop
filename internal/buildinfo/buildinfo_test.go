package buildinfo

import (
	"runtime"
	"strings"
	"testing"
)

func TestCurrentDefaultsToDevelopmentMetadata(t *testing.T) {
	origVersion, origCommit, origTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = origVersion, origCommit, origTime
	})

	Version, Commit, BuildTime = "", "", ""
	got := Current()
	if got.Version != "dev" || got.Commit != "unknown" || got.BuildTime != "unknown" {
		t.Fatalf("Current() = %+v, want dev/unknown/unknown", got)
	}
	if got.OS != runtime.GOOS || got.Arch != runtime.GOARCH {
		t.Errorf("platform = %s/%s, want %s/%s", got.OS, got.Arch, runtime.GOOS, runtime.GOARCH)
	}
	if got.IsRelease() {
		t.Error("dev build should not report IsRelease() = true")
	}
}

func TestInjectedReleaseMetadataAndFormatCLI(t *testing.T) {
	origVersion, origCommit, origTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = origVersion, origCommit, origTime
	})

	Version = "0.1.0"
	Commit = "97008f2"
	BuildTime = "2026-12-05T18:00:00Z"

	got := Current()
	if !got.IsRelease() {
		t.Error("0.1.0 build should report IsRelease() = true")
	}

	formatted := got.FormatCLI()
	want := strings.Join([]string{
		"Lima Desktop 0.1.0",
		"Commit: 97008f2",
		"Built: 2026-12-05T18:00:00Z",
		"Platform: " + runtime.GOOS + "/" + runtime.GOARCH,
	}, "\n") + "\n"
	if formatted != want {
		t.Errorf("FormatCLI() =\n%q\nwant\n%q", formatted, want)
	}
}

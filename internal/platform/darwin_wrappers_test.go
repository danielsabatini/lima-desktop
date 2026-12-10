//go:build darwin && cgo

package platform

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These are the small functions that bind the rules to the real computer. The
// launchers that open a window or replace the process are checked by hand, not
// here, because a test must not open Terminal or Screen Sharing.

func TestLimaInstallDirsOfThisComputer(t *testing.T) {
	dirs := LimaInstallDirs()

	if !slices.Contains(dirs, "/opt/homebrew/bin") || !slices.Contains(dirs, "/usr/local/bin") {
		t.Errorf("LimaInstallDirs() = %v, want the directories of Homebrew", dirs)
	}
}

func TestTerminalRequestDirIsPrivateToTheApplication(t *testing.T) {
	dir, err := terminalRequestDir()

	if err != nil || !filepath.IsAbs(dir) || filepath.Base(dir) != terminalDirName ||
		filepath.Base(filepath.Dir(dir)) != appDirName {
		t.Errorf("terminalRequestDir() = %q, %v, want .../%s/%s", dir, err, appDirName, terminalDirName)
	}
}

func TestScreenSharingComesWithTheSystem(t *testing.T) {
	path, ok := FindViewer()

	if !ok || path != screenSharingApp {
		t.Errorf("FindViewer() = (%q, %t), want Screen Sharing", path, ok)
	}
}

func TestViewerCommandLineOfThisComputer(t *testing.T) {
	if got := ViewerCommandLine("vnc://127.0.0.1:5901"); !strings.HasPrefix(got, "open ") {
		t.Errorf("ViewerCommandLine() = %q, want an open command on macOS", got)
	}
}

func TestClockTicksPerSecond(t *testing.T) {
	// The processor load is counted in ticks of 1/100 s on macOS.
	if got := clockTicksPerSecond(); got != 100 {
		t.Errorf("clockTicksPerSecond() = %d, want 100", got)
	}
}

func TestHostCPUMicrosOfARealTick(t *testing.T) {
	if got := hostCPUMicros(100); got != 1_000_000 {
		t.Errorf("hostCPUMicros(100) = %d, want one second", got)
	}
}

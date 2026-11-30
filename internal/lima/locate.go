package lima

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// executableName is searched in PATH; on Windows exec.LookPath adds ".exe".
const executableName = "limactl"

var (
	// ErrNotInstalled reports that limactl was not found.
	ErrNotInstalled = errors.New("limactl is not installed")
	// ErrNotExecutable reports a limactl file that the user cannot execute.
	ErrNotExecutable = errors.New("limactl cannot be executed")
	// ErrInvalidLimactl reports an unusable LIMACTL environment variable.
	ErrInvalidLimactl = errors.New("LIMACTL points to an invalid path")
)

// Locate returns the limactl executable. The LIMACTL environment variable,
// documented by Lima, takes precedence and must be an absolute path. An invalid
// value is an error: silently using another binary would surprise the user.
func Locate() (string, error) {
	if configured := os.Getenv("LIMACTL"); configured != "" {
		if !filepath.IsAbs(configured) {
			return "", fmt.Errorf("%w: %q is not absolute", ErrInvalidLimactl, configured)
		}
		path, err := exec.LookPath(configured)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidLimactl, err)
		}
		return path, nil
	}

	path, err := exec.LookPath(executableName)
	if err == nil {
		return path, nil
	}
	// LookPath reports a file without execute permission as "not found".
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		candidate := filepath.Join(dir, executableName)
		//nolint:gosec // G703: PATH belongs to the user; the file is only inspected, never read.
		if info, statErr := os.Stat(candidate); statErr == nil && info.Mode().IsRegular() {
			return "", fmt.Errorf("%w: %q", ErrNotExecutable, candidate)
		}
	}
	return "", fmt.Errorf("%w: %w", ErrNotInstalled, err)
}

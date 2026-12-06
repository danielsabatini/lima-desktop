package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// LogDir returns the directory of the application log, following the XDG Base
// Directory Specification. A relative XDG value is invalid and is ignored, as
// the specification requires.
func LogDir() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, appDirName), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find log directory: %w", err)
	}
	return filepath.Join(home, ".local", "state", appDirName), nil
}

// SocketDir returns the directory of the single instance socket. Without
// XDG_RUNTIME_DIR it uses a temporary directory named after the user ID, which
// the caller must validate with EnsurePrivateDir.
func SocketDir() (string, error) {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(dir) {
		return filepath.Join(dir, appDirName), nil
	}
	return filepath.Join(os.TempDir(), appDirName+"-"+strconv.Itoa(os.Getuid())), nil
}

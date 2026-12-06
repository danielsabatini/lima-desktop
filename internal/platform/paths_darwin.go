package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

// LogDir returns the directory of the application log.
func LogDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find log directory: %w", err)
	}
	return filepath.Join(home, "Library", "Logs", appDirName), nil
}

// SocketDir returns the directory of the single instance socket. On macOS the
// temporary directory is already specific to each user.
func SocketDir() (string, error) {
	return filepath.Join(os.TempDir(), appDirName), nil
}

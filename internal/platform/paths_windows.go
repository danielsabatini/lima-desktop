package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

// LogDir returns the directory of the application log, inside %LocalAppData%.
func LogDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find log directory: %w", err)
	}
	return filepath.Join(base, appDirName, "logs"), nil
}

// SocketDir returns the directory of the single instance socket, inside
// %LocalAppData%.
func SocketDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find socket directory: %w", err)
	}
	return filepath.Join(base, appDirName), nil
}

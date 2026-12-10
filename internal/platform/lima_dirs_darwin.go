//go:build darwin

package platform

import (
	"os"
	"path/filepath"
)

// LimaInstallDirs returns the directories, besides PATH, where the official
// installation methods of Lima put limactl on macOS. An application opened from
// the Finder gets the PATH of launchd (/usr/bin:/bin:/usr/sbin:/sbin), which has
// none of them. The list is fixed on purpose: reading the PATH of the login
// shell would run the shell configuration of the user.
func LimaInstallDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return limaInstallDirs(home)
}

// limaInstallDirs builds the list for a home directory. Directories that depend
// on the home are left out when it is unknown.
func limaInstallDirs(home string) []string {
	dirs := []string{
		"/opt/homebrew/bin", // Homebrew on Apple Silicon
		"/usr/local/bin",    // official archive and Homebrew on Intel
		"/opt/local/bin",    // MacPorts
	}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, ".nix-profile", "bin"))
	}
	return append(dirs, "/run/current-system/sw/bin") // nix-darwin
}

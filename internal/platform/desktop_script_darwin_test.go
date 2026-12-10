//go:build darwin

package platform

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const macDesktopScript = "../../scripts/desktop-integration.sh"

// On macOS the icon belongs to the application bundle, and the Linux desktop
// entry means nothing there: the script says so and writes nothing.
func TestDesktopIntegrationDoesNothingOnMacOS(t *testing.T) {
	for _, action := range []string{"install", "uninstall"} {
		t.Run(action, func(t *testing.T) {
			home := t.TempDir()
			//nolint:gosec // G204: the test runs a versioned repository script with a fixed argument.
			cmd := exec.Command("sh", macDesktopScript, action)
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home}

			out, err := cmd.CombinedOutput()

			if err != nil {
				t.Fatalf("%s failed: %v\n%s", action, err, out)
			}
			if !strings.Contains(string(out), "application bundle") || !strings.Contains(string(out), "package-macos-app") {
				t.Errorf("%s output = %q, want the explanation and how to get the icon", action, out)
			}
			if entries, _ := os.ReadDir(home); len(entries) != 0 {
				t.Errorf("%s wrote %d entries in the home directory", action, len(entries))
			}
		})
	}
}

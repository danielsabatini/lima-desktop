// Command lima-desktop is a graphical interface to manage the virtual machines
// of Lima.
package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2/app"

	"lima-desktop/internal/applog"
	"lima-desktop/internal/lima"
	"lima-desktop/internal/platform"
	"lima-desktop/internal/ui"
)

// main only builds the parts of the application and connects them.
func main() {
	// Without a home directory the redaction of home paths is skipped and the
	// log directory may be unavailable; both are reported below.
	home, homeErr := os.UserHomeDir()
	logDir, logDirErr := platform.LogDir()

	redactor := lima.NewRedactor(home, os.Getenv("LIMA_HOME"))
	// An empty directory makes Open fall back to the standard error.
	log := applog.Open(logDir, redactor.Redact)
	defer func() {
		if err := log.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "lima-desktop:", redactor.Redact(err.Error()))
		}
	}()
	if homeErr != nil {
		log.Logger.Warn("home directory unknown", "error", homeErr)
	}
	if logDirErr != nil {
		log.Logger.Warn("log directory unknown", "error", logDirErr)
	}

	log.Logger.Info("application started")
	if path, err := lima.Locate(); err != nil {
		log.Logger.Warn("limactl not available", "error", err)
	} else {
		log.Logger.Info("limactl found", "path", path)
	}

	ui.NewMainWindow(app.New()).ShowAndRun()
	log.Logger.Info("application closed")
}

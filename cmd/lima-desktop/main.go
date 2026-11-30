// Command lima-desktop is a graphical interface to manage the virtual machines
// of Lima.
package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2/app"

	"lima-desktop/internal/applog"
	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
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
	var warnings []string
	if problem := log.Problem(); problem != nil {
		warnings = append(warnings, "Log file unavailable: "+redactor.Redact(problem.Error()))
	}

	log.Logger.Info("application started")
	client := func(env environment.Environment) lima.Client {
		return lima.Client{
			Runner:   lima.ExecRunner{Path: env.LimactlPath},
			Redactor: lima.NewRedactor(home, env.LimaHome),
		}
	}
	window := ui.NewWindow(app.New(), ui.Services{
		Discover: environment.NewDiscoverer(redactor).Discover,
		NewLister: func(env environment.Environment) inventory.ListFunc {
			return client(env).List
		},
		NewActions: func(env environment.Environment) inventory.RunFunc {
			return client(env).Do
		},
		NewGuestOS: func(env environment.Environment) inventory.GuestFunc {
			return client(env).GuestOS
		},
		LogFile:  log.Path,
		Warnings: warnings,
		Logger:   log.Logger,
	})
	window.Start()
	window.ShowAndRun()
	window.Close()
	log.Logger.Info("application closed")
}

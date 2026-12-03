package ui

import (
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	// It fits the smallest window.
	troubleshootHeight = 440
	noFailures         = "No recent failures"
	folderFailure      = "The folder could not be opened. Copy the path above."
)

// troubleshootContent builds the Troubleshoot section content with the log
// location, the diagnostic of a failed operation and the environment check
// (FR-042, FR-043c). operation may be nil; onClose is called before
// re-checking the environment or when Escape closes the dialog.
func (w *Window) troubleshootContent(operation *inventory.Operation, onClose func()) fyne.CanvasObject {
	escape := onClose
	if escape == nil {
		escape = func() {
			// Without a way to close there is nothing to do on Escape.
		}
	}
	content := container.NewVBox(sectionTitle("Log file"))
	if w.services.LogFile == "" {
		content.Add(wrappedLabel("Log file unavailable"))
	} else {
		failure := wrappedLabel(folderFailure)
		failure.Hide()
		open := newKeyButton("Open logs folder", nil, func() {
			if err := w.openURL(folderURL(filepath.Dir(w.services.LogFile))); err != nil {
				w.logger.Warn("open logs folder", "error", err)
				failure.Show()
			}
		}, escape)
		content.Add(pathRow(w.services.LogFile))
		content.Add(container.NewHBox(open))
		content.Add(failure)
	}

	content.Add(sectionTitle("Last failure"))
	if operation == nil {
		content.Add(widget.NewLabel(noFailures))
	} else if operation.Result != nil {
		content.Add(wrappedLabel(resultText(*operation)))
		details := wrappedLabel(diagnosticText(*operation.Result))
		details.TextStyle = fyne.TextStyle{Monospace: true}
		details.Selectable = true
		content.Add(details)
	}

	if len(w.services.Warnings) > 0 {
		content.Add(sectionTitle("Warnings"))
		content.Add(wrappedLabel(strings.Join(w.services.Warnings, "\n")))
	}

	check := newKeyButton("Check environment again", nil, func() {
		if onClose != nil {
			onClose()
		}
		w.discover()
	}, escape)
	if w.busy {
		check.SetText(checkingLabel)
		check.Disable()
	}
	content.Add(widget.NewSeparator())
	content.Add(container.NewHBox(check))
	return content
}

// diagnosticText lists the technical information of a result, already redacted.
func diagnosticText(result inventory.OperationResult) string {
	lines := []string{"Exit code: " + strconv.Itoa(result.Diagnostic.ExitCode)}
	lines = append(lines, result.Diagnostic.Messages...)
	lines = append(lines, result.Diagnostic.InstanceErrors...)
	return strings.Join(lines, "\n")
}

// folderURL builds the file address of a folder on any system.
func folderURL(path string) *url.URL {
	slashed := filepath.ToSlash(path)
	// Windows paths start with a drive letter and need a leading slash.
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return &url.URL{Scheme: "file", Path: slashed}
}

func sectionTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

// showOperationDetails explains an operation that failed or needs attention:
// what happened, what Lima reports now and the diagnostic, already redacted.
func (w *Window) showOperationDetails(operation inventory.Operation, opener fyne.Focusable) {
	content := container.NewVBox()
	if operation.Active() {
		content.Add(wrappedLabel(progressLabel(operation.Action)))
		content.Add(wrappedLabel(slowMessage))
	} else if operation.Result != nil {
		content.Add(wrappedLabel(resultText(operation)))
	}

	// Only an instance has a state; a disk or a network may share its name.
	if operation.Type() == inventory.TargetInstance {
		state, listed := observedState(w.store.Snapshot().Instances)(operation.InstanceName)
		reported := string(state)
		if !listed {
			reported = notAvailable
		}
		content.Add(widget.NewLabel("Lima reports: " + reported))
	}

	if operation.Result != nil {
		content.Add(sectionTitle("Diagnostic"))
		diagnostic := wrappedLabel(diagnosticText(*operation.Result))
		diagnostic.TextStyle = fyne.TextStyle{Monospace: true}
		diagnostic.Selectable = true
		content.Add(diagnostic)
	}

	title := string(operation.Action) + " " + targetLabel(operation)
	area := dialog.NewCustom(title, "Close", container.NewVScroll(content), w.window)
	showDialog(w.window, area, troubleshootHeight, opener, nil)
}

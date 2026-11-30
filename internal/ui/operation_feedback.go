package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	slowMessage = "This is taking longer than usual. Lima is still working."
	// Lima reports Running as soon as the virtual machine process exists.
	earlyRunningMessage = "Lima reports Running before the guest is ready."
)

// progressLabel describes an action while it runs.
func progressLabel(action lima.Action) string {
	switch action {
	case lima.ActionStart:
		return "Starting…"
	case lima.ActionStop:
		return "Stopping…"
	case lima.ActionDelete:
		return "Deleting…"
	default:
		return "Restarting…"
	}
}

// progressText is the progress of an active operation with its elapsed time.
func progressText(operation inventory.Operation, now time.Time) string {
	return progressLabel(operation.Action) + " " + FormatElapsed(operation.Elapsed(now))
}

// resultText describes how an operation ended, naming the action.
func resultText(operation inventory.Operation) string {
	result := operation.Result
	if result.Outcome != inventory.OutcomeFailed {
		return string(operation.Action) + ": " + result.Message
	}
	prefix := "Failed: "
	if operation.State == inventory.StateDiscarded {
		prefix = "Not performed: "
	}
	return prefix + FormatError("Could not "+result.Context, result.Cause, result.SuggestedAction)
}

// resultIcon tells success from the other endings by shape and colour.
func resultIcon(state inventory.State) fyne.Resource {
	if state == inventory.StateSucceeded {
		return theme.NewSuccessThemedResource(theme.ConfirmIcon())
	}
	return theme.NewWarningThemedResource(theme.WarningIcon())
}

// feedbackPanel shows the operation of the selected instance. What the user
// requested is shown apart from what Lima reports.
type feedbackPanel struct {
	progress  *widget.Label
	observed  *widget.Label
	requested *widget.Label
	slow      *widget.Label
	early     *widget.Label
	result    *widget.Label
	icon      *widget.Icon
	outcome   *fyne.Container
	details   *widget.Button
	operation inventory.Operation
	content   *fyne.Container
}

func newFeedbackPanel(onDetails func(inventory.Operation, fyne.Focusable)) *feedbackPanel {
	panel := &feedbackPanel{
		progress:  widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		observed:  captionLabel(""),
		requested: captionLabel(""),
		slow:      wrappedLabel(slowMessage),
		early:     wrappedLabel(earlyRunningMessage),
		result:    wrappedLabel(""),
		icon:      widget.NewIcon(nil),
	}
	panel.slow.Importance = widget.WarningImportance
	panel.slow.SizeName = theme.SizeNameCaptionText
	panel.early.SizeName = theme.SizeNameCaptionText
	panel.details = widget.NewButton("Show details", nil)
	panel.details.OnTapped = func() { onDetails(panel.operation, panel.details) }
	panel.outcome = container.NewBorder(nil, nil,
		container.NewCenter(panel.icon), container.NewCenter(panel.details), panel.result)
	panel.content = tightBox(
		container.NewHBox(panel.progress, panel.observed, panel.requested), panel.early, panel.slow, panel.outcome,
	)
	panel.content.Hide()
	return panel
}

// show describes the latest operation of an instance; found is false if there is
// none.
func (p *feedbackPanel) show(
	instance *lima.Instance, operation inventory.Operation, found bool, now time.Time,
) {
	if instance == nil || !found {
		p.content.Hide()
		return
	}
	p.operation = operation
	active := operation.Active()
	for _, object := range []fyne.CanvasObject{p.progress, p.observed, p.requested} {
		setVisible(object, active)
	}
	setVisible(p.slow, operation.Slow(now))
	setVisible(p.outcome, !active)
	setVisible(p.early, active && operation.Action == lima.ActionStart && instance.State == lima.StateRunning)
	setVisible(p.details, !active && operation.State != inventory.StateSucceeded)

	if active {
		p.progress.SetText(progressText(operation, now))
		p.observed.SetText("Lima reports: " + string(instance.State))
		p.requested.SetText("Requested: " + string(operation.Action))
	} else if operation.Result != nil {
		p.result.SetText(resultText(operation))
		p.icon.SetResource(resultIcon(operation.State))
	}
	p.content.Show()
	p.content.Refresh()
}

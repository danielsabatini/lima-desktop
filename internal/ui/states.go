package ui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	tryAgainLabel   = "Try again"
	exampleCommand  = "limactl start"
	limaUsageURL    = "https://lima-vm.io/docs/usage/"
	checkingMessage = "Checking Lima environment…"
	loadingMessage  = "Loading instances…"
	outdatedMessage = "Lima has not answered recently. The list may not reflect its current state."
)

// loadingView shows that work is in progress.
type loadingView struct {
	message  *widget.Label
	activity *widget.Activity
	content  fyne.CanvasObject
}

func newLoadingView() *loadingView {
	view := &loadingView{message: widget.NewLabel(""), activity: widget.NewActivity()}
	view.message.Alignment = fyne.TextAlignCenter
	view.content = container.NewCenter(container.NewVBox(iconImage(), view.activity, view.message))
	return view
}

// emptyView explains an inventory without instances, which is not an error.
func newEmptyView() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("No Lima instances found", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVScroll(container.NewVBox(
		iconImage(),
		title,
		wrappedLabel("Create one with New instance, or with the Lima command line. For example:"),
		commandRow(exampleCommand),
		documentationLink("Lima documentation", limaUsageURL),
	))
}

// listingProblem describes a listing failure in the single message format.
func listingProblem(err error) string {
	var structured *lima.Error
	if errors.As(err, &structured) {
		return FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	return FormatError("Could not list instances", err.Error(), "")
}

// problemView reports that the inventory could not be obtained. The same view is
// used full size, without data, and as a banner over outdated data.
type problemView struct {
	message *widget.Label
	retry   *widget.Button
	content fyne.CanvasObject
}

func newProblemView(title string, onRetry func()) *problemView {
	view := &problemView{message: wrappedLabel(""), retry: widget.NewButton(tryAgainLabel, onRetry)}
	body := container.NewVBox(view.message, view.retry)
	if title != "" {
		heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		heading.Importance = widget.WarningImportance
		body.Objects = append([]fyne.CanvasObject{heading}, body.Objects...)
	}
	view.content = body
	return view
}

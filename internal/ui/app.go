package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	windowTitle  = "Lima Desktop"
	windowWidth  = 1024
	windowHeight = 640
	// listShare is the initial share of the width taken by the instance list.
	listShare = 0.4
)

// NewMainWindow creates the main window, with the instance list on the left and
// the details on the right. The theme variant follows the operating system, which
// is the default behaviour of Fyne.
func NewMainWindow(app fyne.App) fyne.Window {
	window := app.NewWindow(windowTitle)

	split := container.NewHSplit(
		container.NewCenter(widget.NewLabel("Instance list is not available yet")),
		container.NewCenter(widget.NewLabel("Select an instance to see its details")),
	)
	split.SetOffset(listShare)

	window.SetContent(split)
	window.Resize(fyne.NewSize(windowWidth, windowHeight))
	return window
}

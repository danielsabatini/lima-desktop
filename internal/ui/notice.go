package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// notice is a message above the content that the user can dismiss, for results
// that no longer have a place in the details panel.
type notice struct {
	message *widget.Label
	content *fyne.Container
	// onResize places the surroundings again.
	onResize func()
}

func newNotice(onResize func()) *notice {
	n := &notice{message: wrappedLabel(""), onResize: onResize}
	dismiss := widget.NewButton("Dismiss", func() {
		n.content.Hide()
		n.onResize()
	})
	icon := widget.NewIcon(theme.NewSuccessThemedResource(theme.ConfirmIcon()))
	n.content = container.NewBorder(nil, widget.NewSeparator(), container.NewCenter(icon),
		container.NewCenter(dismiss), n.message)
	n.content.Hide()
	return n
}

func (n *notice) show(message string) {
	n.message.SetText(message)
	n.content.Show()
	n.onResize()
}

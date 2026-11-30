package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	alreadyRunningMessage  = "Lima Desktop is already running"
	alreadyRunningDuration = 10 * time.Second
)

// notice is a banner above the content that the user can dismiss, for messages
// that have no place in the details panel. A new message replaces the previous
// one.
type notice struct {
	message *widget.Label
	icon    *widget.Icon
	content *fyne.Container
	// onResize places the surroundings again.
	onResize func()
	// shown counts the messages, so that a timer only removes its own.
	shown int
}

func newNotice(onResize func()) *notice {
	n := &notice{message: wrappedLabel(""), icon: widget.NewIcon(nil), onResize: onResize}
	dismiss := widget.NewButton("Dismiss", n.hide)
	n.content = container.NewBorder(nil, widget.NewSeparator(), container.NewCenter(n.icon),
		container.NewCenter(dismiss), n.message)
	n.content.Hide()
	return n
}

func (n *notice) show(icon fyne.Resource, message string) {
	n.shown++
	n.icon.SetResource(icon)
	n.message.SetText(message)
	n.content.Show()
	n.onResize()
}

func (n *notice) hide() {
	n.content.Hide()
	n.onResize()
}

func successIcon() fyne.Resource {
	return theme.NewSuccessThemedResource(theme.ConfirmIcon())
}

func warningIcon() fyne.Resource {
	return theme.NewWarningThemedResource(theme.WarningIcon())
}

// FocusRequested brings the window forward because another copy of the
// application was opened. The banner covers the desktops that refuse to move the
// focus (FR-057). It may be called from any goroutine.
func (w *Window) FocusRequested() {
	w.dispatch.onUI(func() {
		if w.ctx.Err() != nil {
			return
		}
		w.window.RequestFocus()
		w.notice.show(theme.InfoIcon(), alreadyRunningMessage)
		message := w.notice.shown
		w.dispatch.schedule(alreadyRunningDuration, func() {
			if w.notice.shown == message {
				w.notice.hide()
			}
		})
	})
}

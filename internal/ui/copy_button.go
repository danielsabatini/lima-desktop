package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	copyLabel   = "Copy"
	copiedLabel = "Copied"
	// copiedDuration is how long the button confirms a copy.
	copiedDuration = 2 * time.Second
)

// scheduleFunc runs f after delay and returns a function that cancels it. Tests
// replace it to control time.
type scheduleFunc func(delay time.Duration, f func()) (stop func() bool)

// scheduleOnUI runs f on the interface goroutine after delay. The timer has its
// own goroutine, hence fyne.Do.
func scheduleOnUI(delay time.Duration, f func()) func() bool {
	return time.AfterFunc(delay, func() { fyne.Do(f) }).Stop
}

// NewCopyButton returns a button that copies the text given by content to the
// clipboard and briefly confirms it.
func NewCopyButton(content func() string) *widget.Button {
	return newCopyButton(fyne.CurrentApp().Clipboard(), content, scheduleOnUI)
}

func newCopyButton(clipboard fyne.Clipboard, content func() string, schedule scheduleFunc) *widget.Button {
	button := widget.NewButtonWithIcon(copyLabel, theme.ContentCopyIcon(), nil)
	var stopReset func() bool
	button.OnTapped = func() {
		clipboard.SetContent(content())
		button.SetText(copiedLabel)

		if stopReset != nil {
			stopReset()
		}
		stopReset = schedule(copiedDuration, func() { button.SetText(copyLabel) })
	}
	return button
}

package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

// fakeScheduler records the delayed function so that the test decides when time
// passes, without sleeping.
type fakeScheduler struct {
	delay   time.Duration
	pending func()
	stopped int
}

func (s *fakeScheduler) schedule(delay time.Duration, f func()) func() bool {
	s.delay, s.pending = delay, f
	return func() bool {
		s.stopped++
		return true
	}
}

func TestCopyButton(t *testing.T) {
	app := test.NewTempApp(t)
	scheduler := &fakeScheduler{}
	content := "first"
	button := newCopyButton(app.Clipboard(), func() string { return content }, scheduler.schedule)

	test.Tap(button)

	if got := app.Clipboard().Content(); got != "first" {
		t.Errorf("clipboard = %q, want %q", got, "first")
	}
	if button.Text != "Copied" || scheduler.delay != 2*time.Second {
		t.Errorf("text = %q, delay = %v, want Copied for 2s", button.Text, scheduler.delay)
	}

	// A second copy restarts the feedback and reads the current content.
	content = "second"
	test.Tap(button)
	if got := app.Clipboard().Content(); got != "second" || scheduler.stopped != 1 {
		t.Errorf("clipboard = %q, stopped = %d", got, scheduler.stopped)
	}

	scheduler.pending()
	if button.Text != "Copy" {
		t.Errorf("text = %q, want it to return to Copy", button.Text)
	}
}

func TestNewCopyButton(t *testing.T) {
	test.NewTempApp(t)

	button := NewCopyButton(func() string { return "" })

	if button.Text != "Copy" {
		t.Errorf("text = %q, want Copy", button.Text)
	}
}

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestNewMainWindow(t *testing.T) {
	app := test.NewTempApp(t)

	window := NewMainWindow(app)
	t.Cleanup(window.Close)

	if got := window.Title(); got != "Lima Desktop" {
		t.Errorf("title = %q, want %q", got, "Lima Desktop")
	}
	if _, ok := window.Content().(*container.Split); !ok {
		t.Errorf("content = %T, want a resizable split", window.Content())
	}
	if size := window.Canvas().Size(); size != fyne.NewSize(1024, 640) {
		t.Errorf("size = %v, want 1024x640", size)
	}
}

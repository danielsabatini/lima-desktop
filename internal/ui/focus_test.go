package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

// markedRows returns the instances whose row shows the focus bar.
func markedRows(window *Window) []string {
	var names []string
	walkWindow(window, func(object fyne.CanvasObject) {
		if row, ok := object.(*instanceRow); ok && row.focusMarked() {
			names = append(names, row.name.Text)
		}
	})
	return names
}

func assertMarked(t *testing.T, window *Window, moment string, want ...string) {
	t.Helper()
	if got := markedRows(window); !slices.Equal(got, want) {
		t.Errorf("%s: marked rows = %v, want %v", moment, got, want)
	}
}

// A bar on the selected row shows that the list has the focus (FR-003).
func TestFocusedListMarksTheSelectedRow(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	list := window.listing.widget
	assertMarked(t, window, "without the focus")

	// Before a selection, the bar is on the row that an arrow would select.
	window.window.Canvas().Focus(list)
	assertMarked(t, window, "focused", "db")

	list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	assertMarked(t, window, "after moving down", "web")

	selectInstance(t, window, "db")
	assertMarked(t, window, "after another selection", "db")

	window.window.Canvas().Unfocus()
	assertMarked(t, window, "after the focus left")
}

// The bar never moves the content of a row.
func TestFocusBarKeepsTheRowLayout(t *testing.T) {
	test.NewTempApp(t)
	row := newInstanceRow(false)
	test.NewTempWindow(t, row).Resize(fyne.NewSize(500, row.MinSize().Height))
	ignore := func(lima.Action, fyne.Focusable) {}
	row.show(sampleInstance("dev", lima.StateStopped), rowState{}, ignore)
	driver := fyne.CurrentApp().Driver()
	before := driver.AbsolutePositionForObject(row.name)

	row.markFocus(true)

	if after := driver.AbsolutePositionForObject(row.name); after != before {
		t.Errorf("the name moved from %v to %v", before, after)
	}
	if row.focusBar.Size().Width != focusBarWidth {
		t.Errorf("bar width = %v", row.focusBar.Size().Width)
	}
}

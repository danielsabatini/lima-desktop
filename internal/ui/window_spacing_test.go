package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The blocks of the main window are a frame gap apart from each other and from
// the edges of their side of the divider (032, FR-014).
func TestMainWindowBlocksAreEvenlySpaced(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")
	driver := fyne.CurrentApp().Driver()
	position := driver.AbsolutePositionForObject
	check := func(name string, got float32) {
		t.Helper()
		if !samePosition(got, frameGap()) {
			t.Errorf("%s = %v, want %v", name, got, frameGap())
		}
	}
	var add *widget.Button
	walk(window.listArea, func(object fyne.CanvasObject) {
		if button, ok := object.(*widget.Button); ok && button.Text == newInstanceLabel {
			add = button
		}
	})
	column, button := window.listColumn, position(add)
	check("left of New instance", button.X-position(column).X)
	check("right of New instance", position(column).X+column.Size().Width-button.X-add.Size().Width)
	check("above New instance", button.Y-position(column).Y)

	// The texts have their own padding, which is part of the visible gap.
	summary := window.listing.summary
	textTop := position(summary).Y + theme.InnerPadding()
	check("above the counts", textTop-button.Y-add.Size().Height)
	textEnd := position(window.listing.total).Y + window.listing.total.Size().Height - theme.InnerPadding()
	check("below the counts", position(window.listStack).Y-textEnd)

	content, tiles, information := window.details.content, window.details.resources, window.details.information
	check("left of the details", position(tiles).X-position(content).X)
	check("right of the details",
		position(content).X+content.Size().Width-position(information).X-information.Size().Width)
	check("below the details",
		position(content).Y+content.Size().Height-position(information).Y-information.Size().Height)
}

func TestTileTextSizes(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")

	var captions, values int
	walk(window.details.resources, func(object fyne.CanvasObject) {
		label, ok := object.(*widget.Label)
		if !ok {
			return
		}
		switch size := theme.Size(label.SizeName); {
		case label.TextStyle.Bold && size == 16:
			values++
		case !label.TextStyle.Bold && size == 10:
			captions++
		default:
			t.Errorf("%q has size %v", label.Text, size)
		}
	})
	if captions != 4 || values != 4 {
		t.Errorf("captions = %d, values = %d", captions, values)
	}
}

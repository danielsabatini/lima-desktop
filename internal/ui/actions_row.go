package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// actionsRow places the actions in one line. Where their names do not all fit,
// the protection buttons show only their icons, so that the line fits the
// smallest window.
type actionsRow struct {
	// named and iconOnly are the widths of each protection button.
	named    map[*widget.Button]float32
	iconOnly map[*widget.Button]float32
	names    map[*widget.Button]string
}

// newActionsRow measures the buttons of the protection.
func newActionsRow(buttons map[lima.Action]*widget.Button) *actionsRow {
	row := &actionsRow{
		named:    map[*widget.Button]float32{},
		iconOnly: map[*widget.Button]float32{},
		names:    map[*widget.Button]string{},
	}
	for _, action := range protectionActions {
		button := buttons[action]
		row.names[button] = string(action)
		row.named[button] = widget.NewButtonWithIcon(string(action), button.Icon, nil).MinSize().Width
		row.iconOnly[button] = widget.NewButtonWithIcon("", button.Icon, nil).MinSize().Width
	}
	return row
}

// Layout shows or hides the names according to the width, and places the buttons.
func (r *actionsRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	compact := size.Width < r.width(objects, r.named)
	for button, name := range r.names {
		if compact {
			name = ""
		}
		if button.Text != name {
			button.SetText(name)
		}
	}
	layout.NewHBoxLayout().Layout(objects, size)
}

// MinSize is the one with the protection reduced to its icon.
func (r *actionsRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := layout.NewHBoxLayout().MinSize(objects).Height
	return fyne.NewSize(r.width(objects, r.iconOnly), height)
}

// width adds up the visible objects, taking the protection widths as given.
func (r *actionsRow) width(objects []fyne.CanvasObject, protection map[*widget.Button]float32) float32 {
	var total float32
	visible := 0
	for _, object := range objects {
		if !object.Visible() {
			continue
		}
		width := object.MinSize().Width
		if button, ok := object.(*widget.Button); ok {
			if fixed, found := protection[button]; found {
				width = fixed
			}
		}
		total += width
		// The spacer takes what remains and needs no padding of its own.
		if _, spacer := object.(layout.SpacerObject); !spacer {
			visible++
		}
	}
	return total + theme.Padding()*float32(max(0, visible-1))
}

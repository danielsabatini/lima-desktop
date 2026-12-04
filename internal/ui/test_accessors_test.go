package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Accessors used only by the tests of this package.

// row returns the line of an operation by its position, the newest being zero.
func (p *activityPanel) row(position int) *activityRow {
	for _, row := range p.byID {
		if row.content == p.operationLines()[position] {
			return row
		}
	}
	return nil
}

// operationLines are the listed lines that are not steps.
func (p *activityPanel) operationLines() []fyne.CanvasObject {
	var lines []fyne.CanvasObject
	for _, object := range p.rows.Objects {
		for _, row := range p.byID {
			if row.content == object {
				lines = append(lines, object)
			}
		}
	}
	return lines
}

func (t *detailTabs) button(tab detailTab) *keyButton {
	return t.buttons[tab]
}

// value returns the text shown for a field.
func (v *detailsView) value(label string) string {
	if field, ok := v.values[label]; ok {
		return field.Text
	}
	return ""
}

func (r *instanceRow) focusMarked() bool {
	return r.focusBar.FillColor != color.Transparent
}

func (s *themeSwitcher) button(choice themeChoice) *widget.Button {
	return s.buttons[choice]
}

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// metricTrigger is a compact, keyboard-accessible clickable caption that opens
// the on-demand history chart modal for a monitoring metric.
type metricTrigger struct {
	widget.BaseWidget
	label      *canvas.Text
	underline  *canvas.Rectangle
	focused    bool
	hovered    bool
	onActivate func(opener fyne.Focusable)
	onEscape   func()
	// sizeName, when set, replaces the default compact caption size so the
	// trigger can act as the title of a usage row.
	sizeName fyne.ThemeSizeName
}

func (t *metricTrigger) textSize() float32 {
	if t.sizeName != "" {
		return theme.Size(t.sizeName)
	}
	return max(9, theme.Size(theme.SizeNameCaptionText)-2)
}

func newMetricTrigger(title string, onActivate func(fyne.Focusable), onEscape func()) *metricTrigger {
	text := canvas.NewText(title+" ›", theme.Color(theme.ColorNamePrimary))
	text.TextSize = max(9, theme.Size(theme.SizeNameCaptionText)-2)
	text.TextStyle = fyne.TextStyle{Bold: true}
	t := &metricTrigger{
		label:      text,
		underline:  canvas.NewRectangle(color.Transparent),
		onActivate: onActivate,
		onEscape:   onEscape,
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *metricTrigger) Tapped(*fyne.PointEvent) {
	t.activate()
}

func (t *metricTrigger) activate() {
	if t.onActivate != nil {
		t.onActivate(t)
	}
}

func (t *metricTrigger) FocusGained() {
	t.focused = true
	t.Refresh()
}

func (t *metricTrigger) FocusLost() {
	t.focused = false
	t.Refresh()
}

func (t *metricTrigger) TypedRune(r rune) {
	if r == ' ' {
		t.activate()
	}
}

func (t *metricTrigger) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		t.activate()
	case fyne.KeyEscape:
		if t.onEscape != nil {
			t.onEscape()
		}
	}
}

func (t *metricTrigger) MouseIn(*desktop.MouseEvent) {
	t.hovered = true
	t.Refresh()
}

func (t *metricTrigger) MouseMoved(*desktop.MouseEvent) {
	// Hover styling depends only on enter/leave, not pointer coordinates.
}

func (t *metricTrigger) MouseOut() {
	t.hovered = false
	t.Refresh()
}

func (t *metricTrigger) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (t *metricTrigger) CreateRenderer() fyne.WidgetRenderer {
	return &metricTriggerRenderer{trigger: t}
}

type metricTriggerRenderer struct {
	trigger *metricTrigger
}

func (r *metricTriggerRenderer) Layout(size fyne.Size) {
	pad := theme.InnerPadding()
	textSize := r.trigger.label.MinSize()
	availW := max(0, size.Width-2*pad)
	r.trigger.label.Move(fyne.NewPos(pad, pad))
	r.trigger.label.Resize(fyne.NewSize(availW, textSize.Height))
	r.trigger.underline.Move(fyne.NewPos(pad, pad+textSize.Height+1))
	r.trigger.underline.Resize(fyne.NewSize(min(textSize.Width, availW), 1.5))
}

func (r *metricTriggerRenderer) MinSize() fyne.Size {
	pad := theme.InnerPadding()
	textSize := r.trigger.label.MinSize()
	return fyne.NewSize(textSize.Width+2*pad, textSize.Height+pad+3)
}

func (r *metricTriggerRenderer) Refresh() {
	r.trigger.label.Color = theme.Color(theme.ColorNamePrimary)
	r.trigger.label.TextSize = r.trigger.textSize()
	if r.trigger.focused || r.trigger.hovered {
		r.trigger.underline.FillColor = theme.Color(theme.ColorNamePrimary)
	} else {
		r.trigger.underline.FillColor = color.Transparent
	}
	r.trigger.label.Refresh()
	r.trigger.underline.Refresh()
}

func (r *metricTriggerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.trigger.label, r.trigger.underline}
}

func (r *metricTriggerRenderer) Destroy() {
	// No external resources.
}

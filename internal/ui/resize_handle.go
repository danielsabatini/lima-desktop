package ui

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	activityOpenPreference   = "activity.open"
	activityHeightPreference = "activity.height"
	// activityReserve is the height always left to the list and the details.
	activityReserve = 250
	// defaultItems is the number of lines visible with the default height, if that
	// leaves detailsReserve to the rest of the window, which the details need to
	// avoid scrolling; otherwise fewestItems are visible.
	defaultItems   = 3
	fewestItems    = 2
	detailsReserve = 370
	resizeStep     = 24
	handleHeight   = 6
	// handleLine is the thickness of the line drawn inside the handle.
	handleLine = 2
)

// restore applies the stored choices. They are external input.
func (p *activityPanel) restore() {
	p.open = p.preferences.Bool(activityOpenPreference)
	stored := p.preferences.Float(activityHeightPreference)
	if !math.IsNaN(stored) && !math.IsInf(stored, 0) && stored > 0 && stored < math.MaxInt16 {
		p.height = float32(stored)
	}
}

// headerHeight is the height of everything above the items.
func (p *activityPanel) headerHeight() float32 {
	return p.top.MinSize().Height + theme.Padding()
}

// itemHeight is the height of the tallest item, the one with details.
func itemHeight() float32 {
	return newActivityRow(nil).content.MinSize().Height
}

// minimumHeight shows one item.
func (p *activityPanel) minimumHeight() float32 {
	return p.headerHeight() + p.item
}

// heightWithin returns the height of the open area in a space of the given
// height: the chosen or default one, within the limits.
func (p *activityPanel) heightWithin(available float32) float32 {
	height := p.height
	if height == 0 {
		items := func(count float32) float32 {
			// Room for the items and the padding between them, but not for another.
			return p.headerHeight() + count*(p.item+theme.Padding())
		}
		if height = items(defaultItems); available-height < detailsReserve {
			height = items(fewestItems)
		}
	}
	return max(min(height, available-activityReserve), p.minimumHeight())
}

// resize changes the height by delta, starting from the one on screen.
func (p *activityPanel) resize(delta float32) {
	p.height = max(p.content.Size().Height+delta, p.minimumHeight())
	p.onResize()
	// The limit of the window applies to what is remembered too.
	p.height = p.content.Size().Height
}

func (p *activityPanel) storeHeight() {
	p.preferences.SetFloat(activityHeightPreference, float64(p.height))
}

// activityLayout places the activity area below the rest of the window. The
// chosen height never makes the window grow.
type activityLayout struct{ panel *activityPanel }

// Layout expects the content above and the panel, in this order.
func (l activityLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	above, panel := objects[0], objects[1]
	height := panel.MinSize().Height
	if l.panel.open {
		height = l.panel.heightWithin(size.Height)
	}
	above.Move(fyne.NewPos(0, 0))
	above.Resize(fyne.NewSize(size.Width, size.Height-height))
	panel.Move(fyne.NewPos(0, size.Height-height))
	panel.Resize(fyne.NewSize(size.Width, height))
}

// MinSize fits the content above and the collapsed panel.
func (l activityLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	above, panel := objects[0].MinSize(), objects[1].MinSize()
	return fyne.NewSize(max(above.Width, panel.Width), above.Height)
}

// resizeHandle is the divider that changes the height of the activity area, by
// dragging or, while it has the focus, with the Up and Down keys.
type resizeHandle struct {
	widget.BaseWidget
	focused  bool
	onResize func(delta float32)
	onDone   func()
}

func newResizeHandle(onResize func(float32), onDone func()) *resizeHandle {
	handle := &resizeHandle{onResize: onResize, onDone: onDone}
	handle.ExtendBaseWidget(handle)
	return handle
}

// Dragged follows the pointer: moving up makes the area taller.
func (h *resizeHandle) Dragged(event *fyne.DragEvent) { h.onResize(-event.Dragged.DY) }

// DragEnd keeps the chosen height.
func (h *resizeHandle) DragEnd() { h.onDone() }

// Cursor shows that the divider moves vertically.
func (h *resizeHandle) Cursor() desktop.Cursor { return desktop.VResizeCursor }

// FocusGained marks the divider.
func (h *resizeHandle) FocusGained() {
	h.focused = true
	h.Refresh()
}

// FocusLost removes the mark.
func (h *resizeHandle) FocusLost() {
	h.focused = false
	h.Refresh()
}

// TypedRune ignores text.
func (h *resizeHandle) TypedRune(rune) {
	// The divider does not take text.
}

// TypedKey resizes with the arrow keys.
func (h *resizeHandle) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyUp:
		h.onResize(resizeStep)
	case fyne.KeyDown:
		h.onResize(-resizeStep)
	default:
		return
	}
	h.onDone()
}

// CreateRenderer draws a line inside a taller area that is easier to grab.
func (h *resizeHandle) CreateRenderer() fyne.WidgetRenderer {
	renderer := &handleRenderer{handle: h, line: canvas.NewRectangle(color.Transparent)}
	renderer.Refresh()
	return renderer
}

type handleRenderer struct {
	handle *resizeHandle
	line   *canvas.Rectangle
}

func (r *handleRenderer) Layout(size fyne.Size) {
	r.line.Move(fyne.NewPos(0, (size.Height-handleLine)/2))
	r.line.Resize(fyne.NewSize(size.Width, handleLine))
}

func (r *handleRenderer) MinSize() fyne.Size { return fyne.NewSize(handleHeight, handleHeight) }

func (r *handleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.line} }

func (r *handleRenderer) Refresh() {
	name := theme.ColorNameSeparator
	if r.handle.focused {
		name = theme.ColorNamePrimary
	}
	r.line.FillColor = theme.ColorForWidget(name, r.handle)
	r.line.Refresh()
}

// Destroy has nothing to release.
func (r *handleRenderer) Destroy() {
	// The renderer holds no resources.
}

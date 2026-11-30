package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const frameRadius = 8

// frame groups related information inside a thin border, whose color follows
// the theme when it changes.
type frame struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

func newFrame(content fyne.CanvasObject) *frame {
	f := &frame{content: content}
	f.ExtendBaseWidget(f)
	return f
}

// CreateRenderer builds the visual content of the frame.
func (f *frame) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	border.StrokeWidth = 1
	border.CornerRadius = frameRadius
	renderer := &frameRenderer{
		frame: f, border: border, objects: []fyne.CanvasObject{border, container.NewPadded(f.content)},
	}
	renderer.Refresh()
	return renderer
}

type frameRenderer struct {
	frame   *frame
	border  *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *frameRenderer) Layout(size fyne.Size) {
	for _, object := range r.objects {
		object.Resize(size)
	}
}

func (r *frameRenderer) MinSize() fyne.Size { return r.objects[1].MinSize() }

func (r *frameRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *frameRenderer) Refresh() {
	r.border.StrokeColor = theme.ColorForWidget(theme.ColorNameSeparator, r.frame)
	r.border.Refresh()
	r.objects[1].Refresh()
}

// Destroy has nothing to release.
func (r *frameRenderer) Destroy() {
	// The renderer holds no resources.
}

// frameGap is the space between two frames, in both directions.
func frameGap() float32 {
	return 2 * theme.Padding()
}

// columns places objects side by side, with equal widths and frameGap between
// them. The grid of the toolkit only offers its own padding.
type columns struct{}

// Layout shares the width among the objects.
func (columns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	count := float32(len(objects))
	if count == 0 {
		return
	}
	width := (size.Width - frameGap()*(count-1)) / count
	for i, object := range objects {
		object.Move(fyne.NewPos(float32(i)*(width+frameGap()), 0))
		object.Resize(fyne.NewSize(width, size.Height))
	}
}

// MinSize fits the largest object in every column.
func (columns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var largest fyne.Size
	for _, object := range objects {
		largest = largest.Max(object.MinSize())
	}
	count := float32(len(objects))
	if count == 0 {
		return largest
	}
	return fyne.NewSize(largest.Width*count+frameGap()*(count-1), largest.Height)
}

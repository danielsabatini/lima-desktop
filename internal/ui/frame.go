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
// thirds gives two thirds of the width to the first object and one to the second,
// so that the second is aligned with the third column of a grid.
type thirds struct{}

func (thirds) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 2 {
		return
	}
	width := (size.Width - theme.Padding()*2) / 3
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(width*2+theme.Padding(), size.Height))
	objects[1].Move(fyne.NewPos(width*2+theme.Padding()*2, 0))
	objects[1].Resize(fyne.NewSize(width, size.Height))
}

func (thirds) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		size.Width += object.MinSize().Width
		size.Height = max(size.Height, object.MinSize().Height)
	}
	return size
}

// rightTwoThirds gives one third of the width to the first object and two to
// the second, aligned with the same three-column grid as thirds.
type rightTwoThirds struct{}

func (rightTwoThirds) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 2 {
		return
	}
	width := (size.Width - theme.Padding()*2) / 3
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(width, size.Height))
	objects[1].Move(fyne.NewPos(width+theme.Padding(), 0))
	objects[1].Resize(fyne.NewSize(width*2+theme.Padding(), size.Height))
}

func (rightTwoThirds) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		size.Width += object.MinSize().Width
		size.Height = max(size.Height, object.MinSize().Height)
	}
	return size
}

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

// wrappingColumns places an even number of objects of equal size in one line,
// or in two when fit finds that one line is too narrow for them.
type wrappingColumns struct {
	wrapped bool
}

// fit chooses the number of lines for a width and tells whether it changed. The
// parent calls it before placing the objects, since the height depends on it.
func (w *wrappingColumns) fit(width float32, objects []fyne.CanvasObject) bool {
	wrapped := width < lineWidth(largestMinSize(objects).Width, len(objects))
	changed := wrapped != w.wrapped
	w.wrapped = wrapped
	return changed
}

// Layout places the objects in the lines chosen by fit.
func (w *wrappingColumns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	height := largestMinSize(objects).Height
	perLine := len(objects)
	if w.wrapped {
		perLine /= 2
	}
	width := (size.Width - frameGap()*float32(perLine-1)) / float32(perLine)
	for i, object := range objects {
		object.Move(fyne.NewPos(float32(i%perLine)*(width+frameGap()), float32(i/perLine)*(height+frameGap())))
		object.Resize(fyne.NewSize(width, height))
	}
}

// MinSize is as narrow as two lines, and as tall as the chosen ones.
func (w *wrappingColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	cell := largestMinSize(objects)
	height := cell.Height
	if w.wrapped {
		height = 2*cell.Height + frameGap()
	}
	return fyne.NewSize(lineWidth(cell.Width, len(objects)/2), height)
}

func largestMinSize(objects []fyne.CanvasObject) fyne.Size {
	var largest fyne.Size
	for _, object := range objects {
		largest = largest.Max(object.MinSize())
	}
	return largest
}

// lineWidth is the width of count objects of the given width side by side.
func lineWidth(width float32, count int) float32 {
	return width*float32(count) + frameGap()*float32(count-1)
}

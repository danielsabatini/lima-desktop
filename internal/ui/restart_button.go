package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// restartSurface draws the theme's yellow background behind an enabled Restart
// button and switches the icon foreground so both light and dark variants keep
// high contrast. When disabled, it stays transparent like every other button.
type restartSurface struct {
	widget.BaseWidget
	button *widget.Button
}

func newRestartSurface(button *widget.Button) *restartSurface {
	surface := &restartSurface{button: button}
	surface.ExtendBaseWidget(surface)
	return surface
}

func (s *restartSurface) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	return &restartSurfaceRenderer{surface: s, bg: bg, objects: []fyne.CanvasObject{bg, s.button}}
}

type restartSurfaceRenderer struct {
	surface *restartSurface
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *restartSurfaceRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.surface.button.Resize(size)
}

func (r *restartSurfaceRenderer) MinSize() fyne.Size {
	return r.surface.button.MinSize()
}

func (r *restartSurfaceRenderer) Refresh() {
	r.bg.CornerRadius = theme.InputRadiusSize()
	if r.surface.button.Disabled() {
		r.bg.FillColor = color.Transparent
		r.surface.button.SetIcon(theme.MediaReplayIcon())
	} else {
		r.bg.FillColor = theme.Color(colorRestart)
		r.surface.button.SetIcon(theme.NewColoredResource(theme.MediaReplayIcon(), colorForegroundOnRestart))
	}
	r.bg.Refresh()
}

func (r *restartSurfaceRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *restartSurfaceRenderer) Destroy() {
	// No resources outside the canvas objects.
}

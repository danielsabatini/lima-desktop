package ui

import (
	_ "embed" // The icon is part of the program.

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// iconSize is the size of the icon inside the window.
const iconSize = 96

// iconContent is the original icon of the application, approved in
// specs/002-visual-identity. It is never changed.
//
//go:embed assets/icon.svg
var iconContent string

// appIcon returns the icon of the application.
func appIcon() fyne.Resource {
	return fyne.NewStaticResource("lima-desktop.svg", []byte(iconContent))
}

// iconImage returns the icon as shown in the window.
func iconImage() *canvas.Image {
	image := canvas.NewImageFromResource(appIcon())
	image.FillMode = canvas.ImageFillContain
	image.SetMinSize(fyne.NewSize(iconSize, iconSize))
	return image
}

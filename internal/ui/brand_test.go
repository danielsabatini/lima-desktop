package ui

import (
	"bytes"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// The embedded icon is the approved one (FR-012, FR-017).
func TestIconIsTheApprovedOne(t *testing.T) {
	approved, err := os.ReadFile("../../specs/002-visual-identity/contracts/icon.svg")
	if err != nil {
		t.Fatal(err)
	}

	icon := appIcon()

	if !bytes.Equal(icon.Content(), approved) || icon.Name() != "lima-desktop.svg" {
		t.Errorf("icon %q differs from the contract", icon.Name())
	}
}

// shownIcons returns the visible images of the application icon.
func shownIcons(window *Window) []*canvas.Image {
	var images []*canvas.Image
	walkWindow(window, func(object fyne.CanvasObject) {
		if image, ok := object.(*canvas.Image); ok && image.Resource != nil && image.Resource.Name() == appIcon().Name() {
			images = append(images, image)
		}
	})
	return images
}

func assertIcon(t *testing.T, window *Window, state string) {
	t.Helper()
	images := shownIcons(window)
	if len(images) != 1 {
		t.Fatalf("%s: icons = %d, want 1", state, len(images))
	}
	if size := images[0].Size(); size.Height != iconSize || images[0].FillMode != canvas.ImageFillContain {
		t.Errorf("%s: icon size = %v, fill = %v", state, size, images[0].FillMode)
	}
}

func TestIconInTheEmptyAndLoadingStates(t *testing.T) {
	empty := openWindow(t, &fakeServices{env: readyEnvironment()})
	empty.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	assertIcon(t, empty, "empty")

	var held []func()
	loading := openWindow(t, &fakeServices{env: readyEnvironment(), held: &held})
	assertIcon(t, loading, "loading")

	if images := shownIcons(openWindow(t, runningAndStopped())); len(images) != 0 {
		t.Errorf("icons with instances = %d, want none", len(images))
	}
}

// iconRecorder is a test application that remembers its icon, which the one of
// the toolkit ignores.
type iconRecorder struct {
	fyne.App
	icon fyne.Resource
}

func (r *iconRecorder) SetIcon(icon fyne.Resource) { r.icon = icon }

func TestApplicationHasTheIcon(t *testing.T) {
	app := &iconRecorder{App: test.NewTempApp(t)}
	fake := runningAndStopped()
	window := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(window.Close)

	if app.icon == nil || app.icon.Name() != appIcon().Name() {
		t.Errorf("application icon = %v", app.icon)
	}
}

package ui

import (
	"context"
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestShellButtonAndLaunch(t *testing.T) {
	fake := runningAndStopped()
	var launched []string
	fake.openShell = func(_ context.Context, _ environment.Environment, name string) error {
		launched = append(launched, name)
		return nil
	}
	window := openWindow(t, fake)
	shell := window.actions.button(lima.ActionShell)
	selectInstance(t, window, "db")
	if !shell.Disabled() {
		t.Fatal("Shell enabled for Stopped instance")
	}
	assertShows(t, window, "Stop, Restart, Shell, Console and Display: Not available while the instance is Stopped")
	test.Tap(window.actions.commands)
	const command = "limactl shell --start=false -- db"
	assertShows(t, window, command)
	copyShellCommand(t, window, command)
	if len(launched) != 0 {
		t.Fatal("copying the CLI command launched a terminal")
	}
	test.Tap(findButton(t, window, "Close"))

	selectInstance(t, window, "web")
	if shell.Disabled() {
		t.Fatal("Shell disabled for Running instance")
	}
	test.Tap(shell)
	if dialogIsOpen(window) || !slices.Equal(launched, []string{"web"}) {
		t.Fatalf("launched = %v; dialog open = %t", launched, dialogIsOpen(window))
	}
	openActivity(window)
	assertShows(t, window, "Terminal launched")
}

func copyShellCommand(t *testing.T, window *Window, command string) {
	t.Helper()
	var copyButton *widget.Button
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		row, ok := object.(*fyne.Container)
		if !ok || len(row.Objects) != 2 {
			return
		}
		label, ok := row.Objects[0].(*widget.Label)
		if ok && label.Text == command {
			walk(row, func(child fyne.CanvasObject) {
				if button, ok := child.(*widget.Button); ok && button.Text == "Copy" {
					copyButton = button
				}
			})
		}
	})
	if copyButton == nil {
		t.Fatal("no Copy button for the Shell command")
	}
	test.Tap(copyButton)
	if copied := fyne.CurrentApp().Clipboard().Content(); copied != command {
		t.Errorf("copied = %q", copied)
	}
}

func TestShellLaunchFailureOffersCLI(t *testing.T) {
	fake := runningAndStopped()
	fake.openShell = func(context.Context, environment.Environment, string) error {
		return errors.New("no supported terminal was found")
	}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionShell))
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "no supported terminal was found", "CLI")
}

func TestShellButtonsFitWindowSizes(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")
	shell := window.actions.button(lima.ActionShell)
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window.window.Resize(size)
		driver := fyne.CurrentApp().Driver()
		previousRight := float32(0)
		for _, button := range []fyne.CanvasObject{shell, window.actions.button(lima.ActionConsole), window.actions.commands} {
			position := driver.AbsolutePositionForObject(button)
			if position.X < previousRight || position.X+button.Size().Width > size.Width {
				t.Errorf("%v: button position %v, width %v", size, position, button.Size().Width)
			}
			previousRight = position.X + button.Size().Width
		}
	}
}

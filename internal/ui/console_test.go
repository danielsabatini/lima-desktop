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

func consoleServices() *fakeServices {
	fake := runningAndStopped()
	fake.instances[1].SerialConsole = true
	return fake
}

func TestConsoleButtonAndLaunch(t *testing.T) {
	fake := consoleServices()
	var launched []lima.Instance
	fake.openConsole = func(_ context.Context, _ environment.Environment, instance lima.Instance) error {
		launched = append(launched, instance)
		return nil
	}
	window := openWindow(t, fake)
	consoleBtn := window.actions.button(lima.ActionConsole)

	selectInstance(t, window, "db")
	if !consoleBtn.Disabled() {
		t.Fatal("Console enabled for Stopped instance")
	}
	assertShows(t, window, "Stop, Restart, Shell, Console and Display: Not available while the instance is Stopped")

	test.Tap(window.actions.commands)
	const command = "socat -,echo=0,icanon=0 unix-connect:/home/user/.lima/db/serial.sock"
	assertShows(t, window, command)
	copyShellCommand(t, window, command)
	if len(launched) != 0 {
		t.Fatal("copying the Console command launched a terminal")
	}
	test.Tap(findButton(t, window, "Close"))

	selectInstance(t, window, "web")
	if consoleBtn.Disabled() {
		t.Fatal("Console disabled for Running QEMU instance with socket")
	}
	test.Tap(consoleBtn)
	if dialogIsOpen(window) || len(launched) != 1 || launched[0].Name != "web" {
		t.Fatalf("launched = %+v; dialog open = %t", launched, dialogIsOpen(window))
	}
	openActivity(window)
	assertShows(t, window, "Console", "Terminal launched")
}

func TestConsoleUnavailableReasons(t *testing.T) {
	t.Run("non-qemu driver", func(t *testing.T) {
		fake := consoleServices()
		fake.instances[1].VMType = "vz"
		window := openWindow(t, fake)
		selectInstance(t, window, "web")
		if !window.actions.button(lima.ActionConsole).Disabled() {
			t.Fatal("Console enabled for vz instance")
		}
		assertShows(t, window, "Console: Serial console is only available for QEMU instances")
	})

	t.Run("missing serial socket", func(t *testing.T) {
		fake := consoleServices()
		fake.instances[1].SerialConsole = false
		window := openWindow(t, fake)
		selectInstance(t, window, "web")
		if !window.actions.button(lima.ActionConsole).Disabled() {
			t.Fatal("Console enabled without serial socket")
		}
		assertShows(t, window, "Console: Serial console is not available for this instance")
	})
}

func TestConsoleLaunchFailureOffersCLI(t *testing.T) {
	fake := consoleServices()
	fake.openConsole = func(context.Context, environment.Environment, lima.Instance) error {
		return errors.New("no supported terminal was found")
	}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionConsole))
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "no supported terminal was found", "CLI")
}

func TestConsoleButtonsFitWindowSizes(t *testing.T) {
	window := openWindow(t, consoleServices())
	selectInstance(t, window, "web")
	buttons := []*widget.Button{
		window.actions.button(lima.ActionShell),
		window.actions.button(lima.ActionConsole),
		window.actions.commands,
	}
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window.window.Resize(size)
		driver := fyne.CurrentApp().Driver()
		previousRight := float32(0)
		var widths []float32
		for _, button := range buttons {
			if button.Text == "" {
				t.Errorf("bottom utility button lost its label")
			}
			pos := driver.AbsolutePositionForObject(button)
			if pos.X < previousRight || pos.X+button.Size().Width > size.Width {
				t.Errorf("%v: button position %v, width %v", size, pos, button.Size().Width)
			}
			previousRight = pos.X + button.Size().Width
			widths = append(widths, button.Size().Width)
		}
		if slices.Max(widths)-slices.Min(widths) > 1 {
			t.Errorf("%v: unequal button widths %v", size, widths)
		}
	}
}

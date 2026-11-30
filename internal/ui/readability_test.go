package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// The reason of an unavailable action must be readable, not drawn as disabled.
func TestUnavailabilityReasonUsesTheNormalTextColour(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")

	for action, control := range window.actions.controls {
		if control.reason.Importance != widget.MediumImportance {
			t.Errorf("%s reason importance = %v", action, control.reason.Importance)
		}
	}
}

func TestWindowHasAMinimumSize(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	got := window.window.Content().MinSize()

	if got.Width < minimumWidth || got.Height < minimumHeight {
		t.Errorf("minimum size = %v, want at least %dx%d", got, minimumWidth, minimumHeight)
	}
	if got.Width > windowWidth || got.Height > windowHeight {
		t.Errorf("minimum size = %v is larger than the initial window", got)
	}
}

// Restarting interrupts the guest as much as stopping does.
func TestInterruptingDialogsWarnAboutProcesses(t *testing.T) {
	for _, action := range []lima.Action{lima.ActionStop, lima.ActionRestart} {
		window := openWindow(t, runningAndStopped())
		selectInstance(t, window, "web")

		test.Tap(window.actions.button(action))

		assertShows(t, window, "Processes running in the guest will be terminated.")
	}
}

func TestStartExplainsAnEarlyRunningState(t *testing.T) {
	const note = "Lima reports Running before the guest is ready."
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	assertHides(t, window, note)

	// Lima reports Running while limactl is still working.
	fake.instances[0].State = lima.StateRunning
	fake.poll(t.Context())

	assertShows(t, window, "Lima reports: Running", note)

	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)
	assertHides(t, window, note)
}

func TestResultNamesTheAction(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	assertShows(t, window, "Start: Succeeded")
}

// A path broken in the middle of a word is hard to read, so it scrolls instead.
func TestLogPathIsNotBroken(t *testing.T) {
	fake := runningAndStopped()
	fake.logFile = "/home/user/.local/state/lima-desktop/lima-desktop.log"
	window := openWindow(t, fake)

	test.Tap(findButton(t, window, "Troubleshoot"))

	var found bool
	walkWindow(window, func(object fyne.CanvasObject) {
		scroll, ok := object.(*container.Scroll)
		if !ok || scroll.Direction != container.ScrollHorizontalOnly {
			return
		}
		if label, ok := scroll.Content.(*widget.Label); ok && label.Text == fake.logFile {
			found = label.Wrapping == fyne.TextWrapOff
		}
	})
	if !found {
		t.Error("the log path is not shown on one line with horizontal scrolling")
	}
}

func TestTroubleshootFitsTheSmallestWindow(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	test.Tap(findButton(t, window, "Troubleshoot"))

	driver := fyne.CurrentApp().Driver()
	position := driver.AbsolutePositionForObject(findButton(t, window, "Close"))
	if bottom := position.Y + findButton(t, window, "Close").Size().Height; bottom > minimumHeight {
		t.Errorf("the Close button ends at %v, below the window", bottom)
	}
}

// A compact row lets more instances be seen at once.
func TestInstanceRowIsCompact(t *testing.T) {
	test.NewTempApp(t)
	line := widget.NewLabel("x").MinSize().Height

	got := newInstanceRow().MinSize().Height

	if got >= 3*line {
		t.Errorf("row height = %v, want less than three spaced lines of %v", got, line)
	}
}

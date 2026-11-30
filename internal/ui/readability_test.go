package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// The reason of an unavailable action must be readable, not drawn as disabled.
func TestUnavailabilityReasonUsesTheNormalTextColour(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")

	if got := window.actions.reasons.Importance; got != widget.MediumImportance {
		t.Errorf("reason importance = %v", got)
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

// A row is reused for other instances and states: the buttons it starts to show
// must be placed, not left where the hidden ones were.
func TestReusedRowPlacesItsButtons(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	selectInstance(t, window, "db")

	// The row that showed "db" now shows "web".
	test.Tap(window.actions.button(lima.ActionDelete))
	var entry *confirmEntry
	walkWindow(window, func(object fyne.CanvasObject) {
		if found, ok := object.(*confirmEntry); ok {
			entry = found
		}
	})
	entry.SetText("db")
	test.Tap(&findFocusable(t, window, "Delete").Button)

	rows := 0
	walkWindow(window, func(object fyne.CanvasObject) {
		if row, ok := object.(*instanceRow); ok {
			rows++
			assertButtonsPlaced(t, row)
		}
	})
	if rows == 0 {
		t.Fatal("no row to check")
	}
}

// The notice takes its own space above the list and gives it back.
func TestNoticeDoesNotCoverTheList(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	driver := fyne.CurrentApp().Driver()
	listTop := func() float32 { return driver.AbsolutePositionForObject(window.listing.widget).Y }
	before := listTop()

	window.showOperation(inventory.Operation{
		InstanceName: "db", Action: lima.ActionDelete, State: inventory.StateSucceeded,
	})

	content := window.notice.content
	if bottom := driver.AbsolutePositionForObject(content).Y + content.Size().Height; listTop() < bottom {
		t.Errorf("the list starts at %v, under the notice that ends at %v", listTop(), bottom)
	}
	test.Tap(findButton(t, window, "Dismiss"))
	if got := listTop(); got != before {
		t.Errorf("the list starts at %v after Dismiss, want %v", got, before)
	}
}

// assertButtonsPlaced checks that the visible buttons start where the buttons
// start and end inside the row.
func assertButtonsPlaced(t *testing.T, row *instanceRow) {
	t.Helper()
	driver := fyne.CurrentApp().Driver()
	edge := driver.AbsolutePositionForObject(row).X + row.Size().Width
	first := true
	for _, button := range row.actions {
		if !button.Visible() {
			continue
		}
		if first && button.Position().X != 0 {
			t.Errorf("%s of %s starts at %v", button.Text, row.name.Text, button.Position().X)
		}
		first = false
		if right := driver.AbsolutePositionForObject(button).X + button.Size().Width; right > edge {
			t.Errorf("%s of %s ends at %v, after the row at %v", button.Text, row.name.Text, right, edge)
		}
	}
}

// The name and the state stand out from the other information (FR-004).
func TestRowHierarchy(t *testing.T) {
	test.NewTempApp(t)
	row := newInstanceRow()

	if !row.name.TextStyle.Bold || row.name.SizeName != "" || row.status.SizeName != "" {
		t.Errorf("name = %+v %q, status size = %q", row.name.TextStyle, row.name.SizeName, row.status.SizeName)
	}
	for _, label := range []*widget.Label{row.machine, row.resources} {
		if label.SizeName != theme.SizeNameCaptionText || label.Importance != widget.MediumImportance {
			t.Errorf("secondary label: size = %q, importance = %v", label.SizeName, label.Importance)
		}
	}
}

func TestFiveInstancesAreVisible(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(windowWidth, windowHeight))

	row := newInstanceRow().MinSize().Height + theme.Padding()

	if got := window.listing.widget.Size().Height / row; got < 5 {
		t.Errorf("visible instances = %.1f, want at least 5", got)
	}
}

// Every dialog fits the smallest window (FR-006).
func TestDialogsFitTheSmallestWindow(t *testing.T) {
	var held []func()
	open := map[string]func(*testing.T, *Window){
		"stop":    func(_ *testing.T, w *Window) { test.Tap(w.actions.button(lima.ActionStop)) },
		"restart": func(_ *testing.T, w *Window) { test.Tap(w.actions.button(lima.ActionRestart)) },
		"delete": func(t *testing.T, w *Window) {
			selectInstance(t, w, "db")
			test.Tap(w.actions.button(lima.ActionDelete))
		},
		"troubleshoot": func(t *testing.T, w *Window) { test.Tap(findButton(t, w, "Troubleshoot")) },
		"quit": func(t *testing.T, w *Window) {
			selectInstance(t, w, "db")
			test.Tap(w.actions.button(lima.ActionStart))
			w.requestClose()
		},
	}
	for name, show := range open {
		t.Run(name, func(t *testing.T) {
			fake := runningAndStopped()
			fake.heldOperations = &held
			window := openWindow(t, fake)
			window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
			selectInstance(t, window, "web")

			show(t, window)

			assertDialogFits(t, window)
		})
	}
}

// assertDialogFits checks that every button of the open dialog is on screen.
func assertDialogFits(t *testing.T, window *Window) {
	t.Helper()
	overlay := window.window.Canvas().Overlays().Top()
	if overlay == nil {
		t.Fatal("no dialog is open")
	}
	driver := fyne.CurrentApp().Driver()
	buttons := 0
	walk(overlay, func(object fyne.CanvasObject) {
		button, ok := object.(*widget.Button)
		if !ok {
			return
		}
		buttons++
		start := driver.AbsolutePositionForObject(button)
		end := start.AddXY(button.Size().Width, button.Size().Height)
		if start.X < 0 || start.Y < 0 || end.X > minimumWidth || end.Y > minimumHeight {
			t.Errorf("%q from %v to %v, outside the window", button.Text, start, end)
		}
	})
	if buttons == 0 {
		t.Error("the dialog has no buttons")
	}
}

// The bar keeps every control on screen when the operation count appears.
func TestEnvironmentBarFitsWithOperations(t *testing.T) {
	for _, width := range []float32{minimumWidth, windowWidth} {
		var held []func()
		fake := runningAndStopped()
		fake.heldOperations = &held
		fake.env.LimaHome = "/home/a-rather-long-user-name/.lima"
		window := openWindow(t, fake)
		window.window.Resize(fyne.NewSize(width, minimumHeight))
		selectInstance(t, window, "db")

		test.Tap(window.actions.button(lima.ActionStart))

		driver := fyne.CurrentApp().Driver()
		refresh := window.bar.refresh
		end := driver.AbsolutePositionForObject(refresh).X + refresh.Size().Width
		if end > width || window.window.Content().MinSize().Width > width {
			t.Errorf("width %v: Refresh ends at %v, the content needs %v",
				width, end, window.window.Content().MinSize().Width)
		}
	}
}

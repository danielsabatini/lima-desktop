package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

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

func TestResultNamesTheAction(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	assertShows(t, window, "db Started")
}

func TestLogPathWrapsWithoutHorizontalScrolling(t *testing.T) {
	fake := runningAndStopped()
	fake.logFile = "/home/user/.local/state/lima-desktop/lima-desktop.log"
	window := openWindow(t, fake)

	test.Tap(window.bar.settings)

	var found bool
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		if scroll, ok := object.(*container.Scroll); ok && scroll.Direction == container.ScrollHorizontalOnly {
			t.Error("Settings has a horizontal scroll container")
		}
		if label, ok := object.(*widget.Label); ok && label.Text == fake.logFile {
			found = label.Wrapping == fyne.TextWrapBreak && label.Selectable
		}
	})
	if !found {
		t.Error("the log path should wrap and be selectable")
	}
}

func TestTroubleshootFitsTheSmallestWindow(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	test.Tap(window.bar.settings)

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

	got := newInstanceRow(false).MinSize().Height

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

	window.notice.show(warningIcon(), "Instance db no longer exists")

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
	for i, item := range row.buttons.Objects {
		if !item.Visible() {
			continue
		}
		if first && item.Position().X != 0 {
			t.Errorf("button %d of %s starts at %v", i, row.name.Text, item.Position().X)
		}
		first = false
		if right := driver.AbsolutePositionForObject(item).X + item.Size().Width; right > edge {
			t.Errorf("button %d of %s ends at %v, after the row at %v", i, row.name.Text, right, edge)
		}
	}
}

// The name stands out from the secondary metadata lines (FR-004).
func TestRowHierarchy(t *testing.T) {
	test.NewTempApp(t)
	row := newInstanceRow(false)

	if !row.name.TextStyle.Bold || row.name.SizeName != "" {
		t.Errorf("name = %+v %q", row.name.TextStyle, row.name.SizeName)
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

	row := newInstanceRow(false).MinSize().Height + theme.Padding()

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
		"settings": func(_ *testing.T, w *Window) { test.Tap(w.bar.settings) },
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
		help := window.bar.help
		end := driver.AbsolutePositionForObject(help).X + help.Size().Width
		if end > width || window.window.Content().MinSize().Width > width {
			t.Errorf("width %v: Help ends at %v, the content needs %v",
				width, end, window.window.Content().MinSize().Width)
		}
	}
}

// Edit with disks and networks, and the Activity area with an operation of a
// network, fit the supported windows in both themes (018 FR-017).
func TestNetworkScreensFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			window := openWindow(t, networkServices())
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			driver := fyne.CurrentApp().Driver()
			inside := func(name string, object fyne.CanvasObject) {
				pos := driver.AbsolutePositionForObject(object)
				if end := pos.Add(object.Size()); pos.X < 0 || end.X > size.Width || end.Y > size.Height {
					t.Errorf("%s %v: %s from %v to %v", choice, size, name, pos, end)
				}
			}

			edit := openEdit(t, window, "db")
			inside("save", edit.confirm)
			inside("cancel", edit.cancel)
			for _, check := range edit.networkChecks {
				if check.MinSize().Width > createDialogWidth {
					t.Errorf("%s %v: %q is wider than the dialog", choice, size, check.Text)
				}
			}
			pressKey(window, fyne.KeyEscape)

			manager := openNetworks(t, window)
			manager.selectNetwork("spare")
			test.Tap(&manager.remove.Button)
			inside("confirm cancel", window.networkConfirm.cancel)
			window.networkConfirm.entry.SetText("spare")
			test.Tap(&window.networkConfirm.confirm.Button)
			openActivity(window)
			assertShows(t, window, "Type", "Network", "spare", "Deleted")
			inside("activity", window.activity.content)
		}
	}
}

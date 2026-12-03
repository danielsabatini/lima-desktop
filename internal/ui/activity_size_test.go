package ui

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func TestActivityChoiceIsRemembered(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	app := fyne.CurrentApp()
	test.Tap(window.activity.toggle)
	if !app.Preferences().Bool(activityOpenPreference) {
		t.Fatal("the choice was not stored")
	}
	window.activity.handle.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	height := window.activity.content.Size().Height

	fake := runningAndStopped()
	again := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(again.Close)
	again.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	again.Start()

	if !again.activity.open || again.activity.content.Size().Height != height {
		t.Errorf("open = %t, height = %v, want %v", again.activity.open, again.activity.content.Size().Height, height)
	}
	assertShows(t, again, noActivity)
	test.Tap(again.activity.toggle)
	if app.Preferences().Bool(activityOpenPreference) {
		t.Error("closing was not stored")
	}
}

// A failure opens the area without changing the choice of the user (FR-015).
func TestFailureDoesNotChangeThePreference(t *testing.T) {
	fake := runningAndStopped()
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "boom"}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	if !window.activity.open || fyne.CurrentApp().Preferences().Bool(activityOpenPreference) {
		t.Errorf("open = %t", window.activity.open)
	}
}

func TestFailureKeepsTheFocusOfADialog(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "boom"}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))
	focused := window.window.Canvas().Focused()

	held[0]()

	if !window.activity.open || !dialogIsOpen(window) || window.window.Canvas().Focused() != focused {
		t.Error("the failure disturbed the dialog")
	}
}

// The default height shows three lines in the initial window and two in the
// smallest, where three would make the details scroll.
func TestActivityDefaultHeight(t *testing.T) {
	for name, test := range map[string]struct {
		size  fyne.Size
		items int
	}{
		"initial":  {fyne.NewSize(windowWidth, windowHeight), defaultItems},
		"smallest": {fyne.NewSize(minimumWidth, minimumHeight), fewestItems},
	} {
		window := openWindow(t, runningAndStopped())
		window.window.Resize(test.size)
		selectInstance(t, window, "db")
		for _, action := range []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionStart, lima.ActionStop} {
			window.perform(action, "db")
		}
		openActivity(window)

		visible := window.activity.scroll.Size().Height
		var wanted float32
		for position := range test.items {
			wanted += window.activity.row(position).content.Size().Height
		}
		next := wanted + window.activity.row(test.items).content.Size().Height
		if visible < wanted || visible >= next {
			t.Errorf("%s: visible height = %v, want room for %d lines (%v) and not another (%v)",
				name, visible, test.items, wanted, next)
		}
		window.Close()
	}
}

func TestActivityResizing(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	openActivity(window)
	panel := window.activity
	height := func() float32 { return panel.content.Size().Height }
	start := height()
	near := func(got, want float32) bool { return math.Abs(float64(got-want)) < 0.5 }

	// Dragging the divider up makes the area taller.
	panel.handle.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -50)})
	panel.handle.DragEnd()
	if !near(height(), start+50) {
		t.Errorf("height after dragging = %v, want %v", height(), start+50)
	}
	if got := fyne.CurrentApp().Preferences().Float(activityHeightPreference); !near(float32(got), height()) {
		t.Errorf("stored height = %v", got)
	}
	panel.handle.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !near(height(), start+50-resizeStep) {
		t.Errorf("height after Down = %v", height())
	}
	// Other keys do nothing.
	panel.handle.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	panel.handle.TypedRune('x')
	if !near(height(), start+50-resizeStep) {
		t.Errorf("height after other keys = %v", height())
	}

	// The limits keep one item and room for the rest of the window.
	panel.handle.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, 5000)})
	if !near(height(), panel.minimumHeight()) {
		t.Errorf("smallest height = %v, want %v", height(), panel.minimumHeight())
	}
	panel.handle.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -5000)})
	if above := window.ready.Size().Height; above < activityReserve-0.5 {
		t.Errorf("room above = %v, want at least %v", above, activityReserve)
	}
	if content := window.window.Content().MinSize(); content.Height > minimumHeight {
		t.Errorf("the window needs %v", content.Height)
	}
}

func TestActivityDividerIsAccessible(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	openActivity(window)
	handle := window.activity.handle

	if handle.Cursor() != desktop.VResizeCursor {
		t.Error("the cursor does not show the resize")
	}
	window.window.Canvas().Focus(handle)
	if !handle.focused {
		t.Error("the divider does not show the focus")
	}
	window.window.Canvas().Unfocus()
	if handle.focused {
		t.Error("the divider keeps the focus mark")
	}
}

// The stored height is external input.
func TestInvalidStoredHeight(t *testing.T) {
	for _, stored := range []float64{math.NaN(), math.Inf(1), -10, 0, 1e9} {
		app := test.NewTempApp(t)
		app.Preferences().SetBool(activityOpenPreference, true)
		app.Preferences().SetFloat(activityHeightPreference, stored)
		fake := runningAndStopped()
		window := newWindow(app, fake.services(), fake.dispatcher())
		window.window.Resize(fyne.NewSize(windowWidth, windowHeight))
		window.Start()

		got := window.activity.content.Size().Height
		if got < window.activity.minimumHeight() || got > windowHeight-activityReserve {
			t.Errorf("stored %v: height = %v", stored, got)
		}
		window.Close()
	}
}

// Everything above the information is on screen with the area collapsed or open,
// in the default height. Only the information may need scrolling (004, FR-028),
// except in the smallest window with the area open (019, FR-008).
func TestDetailsFitWithTheActivity(t *testing.T) {
	fake := runningAndStopped()
	fake.guests = map[string]string{"web": "Debian GNU/Linux 13 (trixie)"}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window.window.Resize(size)
		window.activity.setOpen(false)
		assertDetailsFit(t, window, "collapsed")
		window.activity.setOpen(true)
		if size.Width == minimumWidth {
			assertDetailsScrollALittle(t, window, "open in the smallest window")
			continue
		}
		assertDetailsFit(t, window, "open")
	}
}

// The window starts and shrinks to the approved sizes.
func TestWindowSizes(t *testing.T) {
	if windowWidth != 1024 || windowHeight != 768 || minimumWidth != 800 || minimumHeight != 600 {
		t.Errorf("initial = %dx%d, minimum = %dx%d", windowWidth, windowHeight, minimumWidth, minimumHeight)
	}
}

package ui

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// openActivity opens the activity area as the user does.
func openActivity(window *Window) {
	if !window.activity.open {
		test.Tap(window.activity.toggle)
	}
}

// heldWindow keeps the operations running until the test releases them.
func heldWindow(t *testing.T) (*fakeServices, *Window, *[]func()) {
	t.Helper()
	held := &[]func(){}
	fake := runningAndStopped()
	fake.heldOperations = held
	return fake, openWindow(t, fake), held
}

func TestActivityStartsCollapsedAndEmpty(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	assertShows(t, window, "Activity", noActivity)
	assertHides(t, window, "Type", "Duration")
	openActivity(window)
	assertShows(t, window, "Time", "Type", "Name", "Action", "Status", "Duration", noActivity)
	// Only the header of the area says that there is no activity.
	if count := strings.Count(visibleText(window), noActivity); count != 1 {
		t.Errorf("%q is shown %d times", noActivity, count)
	}
}

// Every operation is listed, whatever is selected (FR-002, SC-002).
func TestActivityListsRunningOperations(t *testing.T) {
	fake, window, _ := heldWindow(t)
	fake.clock = time.Date(2026, 1, 1, 14, 5, 9, 0, time.Local)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)

	assertShows(t, window, "2 operations in progress")
	assertHides(t, window, "Lima reports:")
	openActivity(window)

	assertShows(t, window, "14:05:09", "Starting…", "Stopping…", "00:00")
	assertHides(t, window, "Lima reports:", "Show details")
	selectInstance(t, window, "db")
	assertShows(t, window, "Starting…", "Stopping…")
}

// What is normal while starting is not presented as a problem.
func TestStartingStaysAVerb(t *testing.T) {
	fake, window, _ := heldWindow(t)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	openActivity(window)

	for _, state := range []lima.State{lima.StateStopped, lima.StateBroken, lima.StateRunning} {
		fake.instances[0].State = state
		window.refresh()
		row := window.activity.row(0)
		if row.status.Text != "Starting…" || row.state != inventory.StateRunning || row.details.Visible() {
			t.Errorf("%s: status = %q, state = %v, details = %t",
				state, row.status.Text, row.state, row.details.Visible())
		}
	}
}

// A delay is a warning whose details explain it.
func TestSlowOperationIsAWarningWithDetails(t *testing.T) {
	fake, window, held := heldWindow(t)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	openActivity(window)
	fake.instances[0].State = lima.StateBroken
	window.refresh()

	fake.clock = fake.clock.Add(10 * time.Minute)
	fake.tick(t)

	row := window.activity.row(0)
	if row.status.Text != "Warning" || row.state != inventory.StateUnconfirmed || !row.details.Visible() {
		t.Fatalf("status = %q, state = %v, details = %t", row.status.Text, row.state, row.details.Visible())
	}
	test.Tap(row.details)
	assertShows(t, window, "Start db", slowMessage, "Starting…", "Lima reports: Broken")
	pressKey(window, fyne.KeyEscape)
	if dialogIsOpen(window) || window.window.Canvas().Focused() != row.details {
		t.Error("the details did not close and return the focus")
	}

	// It ends as any other operation.
	fake.instances[0].State = lima.StateStopped
	(*held)[0]()
	if row.status.Text != "Started" || row.details.Visible() {
		t.Errorf("status = %q, details = %t", row.status.Text, row.details.Visible())
	}
}

func TestStatusOfEveryEnding(t *testing.T) {
	done := func(action lima.Action, state inventory.State) inventory.Operation {
		return inventory.Operation{Action: action, State: state, Result: &inventory.OperationResult{}}
	}
	for want, operation := range map[string]inventory.Operation{
		"Started":   done(lima.ActionStart, inventory.StateSucceeded),
		"Stopped":   done(lima.ActionStop, inventory.StateSucceeded),
		"Restarted": done(lima.ActionRestart, inventory.StateSucceeded),
		"Deleted":   done(lima.ActionDelete, inventory.StateSucceeded),
		"Error":     done(lima.ActionStart, inventory.StateFailed),
		"Warning":   done(lima.ActionStop, inventory.StateUnconfirmed),
	} {
		if got := statusText(operation, time.Time{}); got != want {
			t.Errorf("statusText(%s, %s) = %q, want %q", operation.Action, operation.State, got, want)
		}
	}
	if got := statusText(done(lima.ActionStop, inventory.StateDiscarded), time.Time{}); got != "Warning" {
		t.Errorf("not performed = %q", got)
	}
}

// Errors and warnings differ in shape, besides the text.
func TestErrorAndWarningIconsDiffer(t *testing.T) {
	failed, unconfirmed := resultIcon(inventory.StateFailed), resultIcon(inventory.StateUnconfirmed)

	if failed.Name() == unconfirmed.Name() {
		t.Errorf("both icons are %q", failed.Name())
	}
}

// The details panel does not move because of an operation (FR-008, SC-001).
func TestDetailsDoNotMoveDuringAnOperation(t *testing.T) {
	_, window, held := heldWindow(t)
	selectInstance(t, window, "db")
	driver := fyne.CurrentApp().Driver()
	position := func() fyne.Position { return driver.AbsolutePositionForObject(window.details.resources) }
	before := position()

	test.Tap(window.actions.button(lima.ActionStart))
	// The reason of the unavailable actions keeps the same number of lines.
	during := position()
	(*held)[0]()
	after := position()

	if during != before || after != before {
		t.Errorf("resources moved: %v, %v, %v", before, during, after)
	}
}

func TestActivityKeepsEarlierResults(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))

	assertShows(t, window, "db Started")
	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)
	assertShows(t, window, "db Stopped")
	openActivity(window)

	assertShows(t, window, "Started", "Stopped")
	rows := window.activity.rows.Objects
	if len(rows) != 2 || window.activity.row(0).action.Text != "Stop" || window.activity.row(1).action.Text != "Start" {
		t.Errorf("rows = %d, want the newest first", len(rows))
	}
	if window.activity.row(0).details.Visible() {
		t.Error("a successful operation offers a diagnostic")
	}
}

func TestActivityFailureOpensTheAreaAndShowsDetails(t *testing.T) {
	fake := runningAndStopped()
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "boom", SuggestedAction: "Try again"}
	fake.diagnostic = lima.Diagnostic{ExitCode: 1, Messages: []string{"driver exploded"}}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	if !window.activity.open {
		t.Fatal("a failure did not open the area")
	}
	assertShows(t, window, "db Error", "Error")
	assertHides(t, window, "boom")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Start db", "Failed: Could not start instance db: boom. Try again.",
		"Lima reports: Stopped", "Exit code: 1", "driver exploded")
	pressKey(window, fyne.KeyEscape)
	if window.window.Canvas().Focused() != window.activity.row(0).details {
		t.Error("the focus did not return to the item")
	}
}

// The area keeps the 50 latest items (FR-011, SC-004).
func TestActivityShowsFiftyItems(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	for i := range 60 {
		action := lima.ActionStart
		if i%2 == 1 {
			action = lima.ActionStop
		}
		window.perform(action, "db")
	}
	openActivity(window)

	if got := len(window.activity.rows.Objects); got != 50 || len(window.activity.byID) != 50 {
		t.Errorf("rows = %s, known = %d", strconv.Itoa(got), len(window.activity.byID))
	}
}

// A refusal before running is also recorded.
func TestActivityRecordsOperationsNotPerformed(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	fake.err = errors.New("down")

	window.perform(lima.ActionStart, "db")

	assertShows(t, window, "db Warning")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Not performed:")
}

// Every item takes one line, so that two are always whole.
func TestItemsTakeOneLine(t *testing.T) {
	fake := runningAndStopped()
	fake.runErr = &lima.Error{Context: "start instance db", Cause: strings.Repeat("a long cause ", 12)}
	window := openWindow(t, fake)
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	selectInstance(t, window, "db")

	for range 3 {
		test.Tap(window.actions.button(lima.ActionStart))
	}

	visible := window.activity.scroll.Size().Height
	two := window.activity.row(0).content.Size().Height + window.activity.row(1).content.Size().Height
	if visible < two {
		t.Errorf("visible height = %v, the two newest items need %v", visible, two)
	}
	assertDetailsScrollALittle(t, window, "failures in the smallest window")
}

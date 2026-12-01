package ui

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func runningAndStopped() *fakeServices {
	return &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		sampleInstance("db", lima.StateStopped), sampleInstance("web", lima.StateRunning),
	}}
}

// selectInstance selects a row of the list by name.
func selectInstance(t *testing.T, window *Window, name string) {
	t.Helper()
	for i, instance := range window.listing.instances {
		if instance.Name == name {
			window.listing.widget.Select(i)
			return
		}
	}
	t.Fatalf("no instance %q", name)
}

func pressKey(window *Window, key fyne.KeyName) {
	window.window.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: key})
}

func dialogIsOpen(window *Window) bool {
	return window.window.Canvas().Overlays().Top() != nil
}

func TestRowActionsFollowTheState(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	if got := enabledRowActions(t, window, "db"); !slices.Equal(got, []string{"Start"}) {
		t.Errorf("stopped row = %v", got)
	}
	if got := enabledRowActions(t, window, "web"); !slices.Equal(got, []string{"Stop", "Restart"}) {
		t.Errorf("running row = %v", got)
	}
	assertHides(t, window, "Delete")
}

func enabledRowActions(t *testing.T, window *Window, name string) []string {
	t.Helper()
	instanceRow := newInstanceRow()
	for _, instance := range window.listing.instances {
		if instance.Name == name {
			instanceRow.show(instance, window.rowState(instance), func(lima.Action, fyne.Focusable) {})
		}
	}
	var enabled []string
	for i, button := range instanceRow.actions {
		if !button.Visible() || button.Text != "" || button.Icon == nil {
			t.Errorf("row button %s: visible=%t text=%q icon=%v", lifecycleActions[i], button.Visible(), button.Text, button.Icon)
		}
		if !button.Disabled() {
			enabled = append(enabled, string(lifecycleActions[i]))
		}
	}
	return enabled
}

func TestStartRunsWithoutConfirmation(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	if dialogIsOpen(window) || !slices.Equal(fake.ran, []string{"Start db"}) {
		t.Fatalf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
	assertShows(t, window, "db Started")
	if got := window.details.value("Status"); got != "Running" {
		t.Errorf("status = %q, want the observed Running", got)
	}
}

func TestStopAndRestartAskForConfirmation(t *testing.T) {
	for _, tt := range []struct {
		action  lima.Action
		title   string
		command string
	}{
		{lima.ActionStop, "Stop instance web?", "limactl stop web"},
		{lima.ActionRestart, "Restart instance web?", "limactl restart web"},
	} {
		t.Run(string(tt.action), func(t *testing.T) {
			fake := runningAndStopped()
			window := openWindow(t, fake)
			selectInstance(t, window, "web")
			opener := window.actions.button(tt.action)

			test.Tap(opener)
			assertShows(t, window, tt.title, tt.command, "Cancel")
			if tt.action == lima.ActionStop {
				assertShows(t, window, "Processes running in the guest will be terminated.")
			}
			test.Tap(findButton(t, window, "Cancel"))
			assertCancelled(t, window, fake)
			if window.window.Canvas().Focused() != opener {
				t.Error("focus did not return to the button that opened the dialog")
			}

			test.Tap(opener)
			pressKey(window, fyne.KeyEscape)
			assertCancelled(t, window, fake)

			test.Tap(opener)
			pressKey(window, fyne.KeyReturn)
			if dialogIsOpen(window) || !slices.Equal(fake.ran, []string{string(tt.action) + " web"}) {
				t.Fatalf("enter: dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
			}
			assertShows(t, window, "web "+pastTense(tt.action))
		})
	}
}

// assertCancelled checks that the dialog closed without running anything.
func assertCancelled(t *testing.T, window *Window, fake *fakeServices) {
	t.Helper()
	if dialogIsOpen(window) || len(fake.ran) != 0 {
		t.Fatalf("dialog = %t, ran = %v after cancelling", dialogIsOpen(window), fake.ran)
	}
}

func TestUnavailableActionsShowTheReason(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	selectInstance(t, window, "web")

	if !window.actions.button(lima.ActionStart).Disabled() || window.actions.button(lima.ActionStop).Disabled() {
		t.Error("wrong actions enabled for a running instance")
	}
	assertShows(t, window, "Not available while the instance is Running")
}

// While an operation runs, the interface stays usable and separates what was
// requested from what Lima reports.
func TestOperationInProgress(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)

	openActivity(window)
	assertShows(t, window,
		"Stopping… 00:00", "Stopping…", "1 operation in progress",
		"Another operation is in progress for this instance")
	for _, action := range []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart} {
		if !window.actions.button(action).Disabled() {
			t.Errorf("%s is enabled during an operation", action)
		}
	}

	// Elapsed time and the slow warning advance with the clock.
	assertHides(t, window, "Warning")
	fake.clock = fake.clock.Add(61 * time.Second)
	fake.tick(t)
	assertShows(t, window, "Stopping… 01:01", "01:01", "Warning", "Show details")

	// Another instance can be selected, started and refreshed meanwhile.
	selectInstance(t, window, "db")
	test.Tap(findButton(t, window, "Refresh"))
	test.Tap(window.actions.button(lima.ActionStart))
	assertShows(t, window, "2 operations in progress", "Starting… 00:00")

	for _, work := range held {
		work()
	}
	selectInstance(t, window, "web")
	assertShows(t, window, "Stopped", "Started")
	assertHides(t, window, "operation in progress", "operations in progress", "Stopping…", "Warning")
	// The clock stops being refreshed once nothing is running.
	fake.tick(t)
	if fake.pendingTick != nil {
		t.Error("the elapsed time is still being refreshed")
	}
}

func TestOperationFailureShowsDetails(t *testing.T) {
	fake := runningAndStopped()
	fake.runErr = &lima.Error{
		Context: "start instance db", Cause: "boom", SuggestedAction: "Check the diagnostic details and try again",
	}
	fake.diagnostic = lima.Diagnostic{ExitCode: 1, Messages: []string{"qemu failed"}}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	assertShows(t, window, "db Error")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Start db",
		"Failed: Could not start instance db: boom. Check the diagnostic details and try again.",
		"Exit code: 1", "qemu failed")
	pressKey(window, fyne.KeyEscape)
	// The troubleshoot area still shows the latest failure.
	test.Tap(findButton(t, window, "Troubleshoot"))
	assertShows(t, window, "Last failure", "qemu failed")
}

func TestOperationNotPerformedAfterAnExternalChange(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))

	// The instance is stopped from the command line while the dialog is open.
	fake.instances[1].State = lima.StateStopped
	pressKey(window, fyne.KeyReturn)

	if len(fake.ran) != 0 {
		t.Fatalf("ran = %v", fake.ran)
	}
	assertShows(t, window, "web Warning")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window,
		"Not performed: Could not stop instance web: Not available while the instance is Stopped.")
}

func TestTroubleshoot(t *testing.T) {
	fake := runningAndStopped()
	fake.logFile = "/home/user/.local/state/lima-desktop/lima-desktop.log"
	window := openWindow(t, fake)
	var opened []*url.URL
	window.openURL = func(address *url.URL) error {
		opened = append(opened, address)
		return nil
	}

	test.Tap(findButton(t, window, "Troubleshoot"))
	assertShows(t, window, fake.logFile, "No recent failures", "Open logs folder", "Check environment again")

	test.Tap(findButton(t, window, "Open logs folder"))
	if len(opened) != 1 || opened[0].String() != "file:///home/user/.local/state/lima-desktop" {
		t.Errorf("opened = %v", opened)
	}

	window.openURL = func(*url.URL) error { return errors.New("no file manager") }
	test.Tap(findButton(t, window, "Open logs folder"))
	assertShows(t, window, "The folder could not be opened. Copy the path above.")

	test.Tap(findButton(t, window, "Check environment again"))
	if dialogIsOpen(window) || fake.discoveries != 2 {
		t.Errorf("dialog = %t, discoveries = %d", dialogIsOpen(window), fake.discoveries)
	}
}

func TestTroubleshootWithoutALogFile(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	test.Tap(findButton(t, window, "Troubleshoot"))

	assertShows(t, window, "Log file unavailable")
	assertHides(t, window, "Open logs folder")
}

func TestProgressTextOfEveryAction(t *testing.T) {
	got := []string{
		progressLabel(lima.ActionStart), progressLabel(lima.ActionStop), progressLabel(lima.ActionRestart),
	}

	if want := "Starting… Stopping… Restarting…"; strings.Join(got, " ") != want {
		t.Errorf("labels = %v", got)
	}
}

func TestStopDuringAStartWarnsAndMarksInterrupted(t *testing.T) {
	fake := runningAndStopped()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))
	// Lima reports Running soon after starting, while the boot goes on.
	fake.instances[0].State = lima.StateRunning
	fake.poll(context.Background())

	test.Tap(window.actions.button(lima.ActionStop))

	assertShows(t, window, "Stop instance db?",
		"The instance is still starting. Stopping interrupts the start and may take a few minutes",
		"limactl stop db")
	pressKey(window, fyne.KeyReturn)

	if len(*fake.heldOperations) != 2 {
		t.Fatalf("operations = %d, want 2", len(*fake.heldOperations))
	}
	// The start fails because it was stopped.
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "exiting"}
	(*fake.heldOperations)[0]()
	fake.runErr = nil
	(*fake.heldOperations)[1]()

	openActivity(window)
	assertShows(t, window, "Interrupted", "Stopped")
}

func TestForcedShutdownShowsWarning(t *testing.T) {
	fake := runningAndStopped()
	fake.steps = []lima.Step{
		{Key: "powerdown", Text: "Asking the guest to shut down"},
		{Key: "force", Text: "The guest did not respond in 3m0s: Lima is forcing the shutdown", Warning: true},
	}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)

	openActivity(window)
	assertShows(t, window, "Forced", "Show details", "Lima is forcing the shutdown")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Lima forced the shutdown because the guest did not respond")
}

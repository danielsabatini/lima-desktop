package ui

import (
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

	row := func(name string) []string {
		instanceRow := newInstanceRow()
		for _, instance := range window.listing.instances {
			if instance.Name == name {
				instanceRow.show(instance, window.rowState(instance), func(lima.Action, fyne.Focusable) {})
			}
		}
		var labels []string
		for _, button := range instanceRow.actions {
			if button.Visible() {
				labels = append(labels, button.Text)
			}
		}
		return labels
	}

	if got := row("db"); !slices.Equal(got, []string{"Start"}) {
		t.Errorf("stopped row = %v", got)
	}
	if got := row("web"); !slices.Equal(got, []string{"Stop", "Restart"}) {
		t.Errorf("running row = %v", got)
	}
	assertHides(t, window, "Delete")
}

func TestStartRunsWithoutConfirmation(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

	if dialogIsOpen(window) || !slices.Equal(fake.ran, []string{"Start db"}) {
		t.Fatalf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
	assertShows(t, window, "Succeeded")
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
			assertShows(t, window, "Succeeded")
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

func TestShowCLICommandRunsNothing(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	assertHides(t, window, "limactl stop web")

	test.Tap(window.actions.commandToggle(lima.ActionStop))

	assertShows(t, window, "limactl stop web", "Copy", "Hide CLI command")
	if len(fake.ran) != 0 {
		t.Errorf("ran = %v", fake.ran)
	}
	// A refresh keeps it visible; another instance starts hidden.
	test.Tap(findButton(t, window, "Refresh"))
	assertShows(t, window, "limactl stop web")
	selectInstance(t, window, "db")
	assertHides(t, window, "limactl stop")

	selectInstance(t, window, "web")
	test.Tap(window.actions.commandToggle(lima.ActionStop))
	test.Tap(window.actions.commandToggle(lima.ActionStop))
	assertHides(t, window, "limactl stop web")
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

	assertShows(t, window,
		"Stopping… 00:00", "Lima reports: Running", "Requested: Stop", "1 operation in progress",
		"Another operation is in progress for this instance")
	for _, action := range []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart} {
		if !window.actions.button(action).Disabled() {
			t.Errorf("%s is enabled during an operation", action)
		}
	}

	// Elapsed time and the slow warning advance with the clock.
	assertHides(t, window, "longer than usual")
	fake.clock = fake.clock.Add(61 * time.Second)
	fake.tick(t)
	assertShows(t, window, "Stopping… 01:01", "This is taking longer than usual. Lima is still working.")

	// Another instance can be selected, started and refreshed meanwhile.
	selectInstance(t, window, "db")
	assertHides(t, window, "Requested: Stop")
	test.Tap(findButton(t, window, "Refresh"))
	test.Tap(window.actions.button(lima.ActionStart))
	assertShows(t, window, "2 operations in progress", "Starting… 00:00")

	for _, work := range held {
		work()
	}
	selectInstance(t, window, "web")
	assertShows(t, window, "Succeeded")
	assertHides(t, window, "operation in progress", "operations in progress", "Requested:")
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

	assertShows(t, window,
		"Failed: Could not start instance db: boom. Check the diagnostic details and try again.")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Troubleshoot", "Exit code: 1", "qemu failed")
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

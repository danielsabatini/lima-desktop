package ui

import (
	"context"
	"io/fs"
	"log/slog"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

const goneMessage = "Instance db no longer exists"

// removeExternally deletes an instance as the command line would.
func (f *fakeServices) removeExternally(name string) {
	f.instances = slices.DeleteFunc(f.instances, func(i lima.Instance) bool { return i.Name == name })
}

func TestSelectedInstanceDeletedOutside(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	fake.removeExternally("db")
	fake.poll(context.Background())

	assertShows(t, window, goneMessage, "Select an instance to see its details")
	if window.window.Canvas().Focused() != window.listing.widget {
		t.Error("focus did not move to the list")
	}
	test.Tap(findButton(t, window, "Dismiss"))
	fake.poll(context.Background())
	assertHides(t, window, goneMessage)
}

func TestOtherInstancesDeletedOutsideAreNotAnnounced(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	fake.removeExternally("db")
	fake.poll(context.Background())

	assertHides(t, window, "no longer exists")
	if got := window.details.value("Name"); got != "web" {
		t.Errorf("selected = %q", got)
	}
}

// The last instance leaves an empty list, which cannot receive the focus.
func TestLastInstanceDeletedOutside(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	fake.instances = nil
	fake.poll(context.Background())

	assertShows(t, window, goneMessage, "No Lima instances found")
	if window.window.Canvas().Focused() != nil {
		t.Errorf("focus = %v", window.window.Canvas().Focused())
	}
}

// A failed listing proves nothing about the selected instance.
func TestFailedListingIsNotADeletion(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	fake.instances, fake.err = nil, &lima.Error{Context: "list instances", Cause: "boom"}
	fake.poll(context.Background())

	assertHides(t, window, "no longer exists")
	if got := window.details.value("Name"); got != "db" {
		t.Errorf("selected = %q", got)
	}
}

// The focus is not taken from an open dialog.
func TestDeletionOutsideKeepsTheFocusOfADialog(t *testing.T) {
	fake := runningAndStopped()
	window, entry := openDeleteDialog(t, fake)

	fake.removeExternally("db")
	fake.poll(context.Background())

	if window.window.Canvas().Focused() != entry {
		t.Error("the focus left the dialog")
	}
	assertShows(t, window, goneMessage)
}

// The deletion made by the application is announced only as such, even when the
// automatic listing sees it first.
func TestOwnDeletionSeenByThePollingIsNotExternal(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window, entry := openDeleteDialog(t, fake)
	entry.SetText("db")
	test.Tap(findButton(t, window, "Delete"))

	instances := slices.Clone(fake.instances)
	fake.removeExternally("db")
	fake.poll(context.Background())
	assertHides(t, window, "no longer exists")

	// The operation checks the instance before deleting it.
	fake.instances = instances
	held[0]()

	assertShows(t, window, "db Deleted")
	assertHides(t, window, "Instance db was deleted", "no longer exists")
}

const quitMessage = "Operations are still running. Closing Lima Desktop will not stop them."

// closable reports whether the window was closed.
func closable(window *Window) *bool {
	closed := false
	window.window.SetOnClosed(func() { closed = true })
	return &closed
}

func TestClosingWithoutOperationsIsImmediate(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	closed := closable(window)

	window.requestClose()

	if !*closed || len(fake.ran) != 0 {
		t.Errorf("closed = %t, ran = %v", *closed, fake.ran)
	}
}

func TestClosingWithOperationsAsksFirst(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	closed := closable(window)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))

	window.requestClose()
	// A second request does not stack another dialog.
	window.requestClose()

	assertShows(t, window, quitMessage)
	if *closed {
		t.Fatal("closed without confirmation")
	}
	pressKey(window, fyne.KeyEscape)
	if *closed || dialogIsOpen(window) {
		t.Fatalf("Escape: closed = %t, dialog = %t", *closed, dialogIsOpen(window))
	}

	window.requestClose()
	test.Tap(findButton(t, window, "Cancel"))
	if *closed || dialogIsOpen(window) {
		t.Fatalf("Cancel: closed = %t, dialog = %t", *closed, dialogIsOpen(window))
	}

	window.requestClose()
	test.Tap(findButton(t, window, "Quit"))

	if !*closed {
		t.Error("Quit did not close the window")
	}
	// Quitting never acts on the instances (FR-047).
	if len(fake.ran) != 0 {
		t.Errorf("ran = %v", fake.ran)
	}
}

const alreadyRunning = "Lima Desktop is already running"

func TestFocusRequestOfAnotherCopy(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	window.FocusRequested()

	assertShows(t, window, alreadyRunning)
	test.Tap(findButton(t, window, "Dismiss"))
	assertHides(t, window, alreadyRunning)
}

func TestFocusBannerGoesAwayAfterTenSeconds(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)

	window.FocusRequested()

	if fake.delay != 10*time.Second {
		t.Errorf("delay = %v", fake.delay)
	}
	fake.tick(t)
	assertHides(t, window, alreadyRunning)
}

// A banner that replaces a timed one is not removed by the old timer.
func TestOtherNoticeIsNotRemovedByTheTimer(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	window.FocusRequested()
	expired := fake.pendingTick
	selectInstance(t, window, "db")
	fake.removeExternally("db")
	fake.poll(context.Background())

	expired()

	assertShows(t, window, goneMessage)
}

// Lima removed or broken while the application is open repeats the discovery.
func TestLostExecutableRepeatsTheDiscovery(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)

	fake.err = &lima.Error{Context: "list instances", Err: &fs.PathError{Op: "fork/exec", Err: syscall.ENOENT}}
	fake.env = environment.Environment{Readiness: environment.PrerequisiteMissing}
	fake.poll(context.Background())

	if fake.discoveries != 2 || !window.setup.content.Visible() {
		t.Errorf("discoveries = %d, setup visible = %t", fake.discoveries, window.setup.content.Visible())
	}
}

// If the new discovery still finds Lima, the failure is shown without looping.
func TestRediscoveryDoesNotLoop(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	fake.err = &lima.Error{Context: "list instances", Err: &fs.PathError{Op: "fork/exec", Err: syscall.EACCES}}

	fake.poll(context.Background())
	fake.poll(context.Background())
	window.refresh()

	if fake.discoveries != 2 {
		t.Errorf("discoveries = %d, want one repetition", fake.discoveries)
	}
	assertShows(t, window, "Outdated")
}

// Closing the window interrupts a listing, which is not a failure to record.
func TestListingInterruptedByClosingIsNotLogged(t *testing.T) {
	var log strings.Builder
	fake := runningAndStopped()
	fake.logger = slog.New(slog.NewTextHandler(&log, nil))
	window := openWindow(t, fake)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fake.err = &lima.Error{Context: "list instances", Err: context.Canceled}

	fake.poll(ctx)

	if strings.Contains(log.String(), "listing failed") {
		t.Errorf("log = %s", log.String())
	}
	// A real failure is still recorded.
	fake.poll(window.ctx)
	fake.err = nil
	fake.poll(window.ctx)
	fake.err = &lima.Error{Context: "list instances", Cause: "boom"}
	fake.poll(window.ctx)
	if !strings.Contains(log.String(), "boom") {
		t.Errorf("log = %s", log.String())
	}
}

// An outdated list without a known failure still says why (FR-016).
func TestOutdatedWithoutAFailureIsExplained(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)

	fake.clock = fake.clock.Add(time.Minute)
	window.render()

	assertShows(t, window, "Outdated", "Lima has not answered recently.", "Try again")
}

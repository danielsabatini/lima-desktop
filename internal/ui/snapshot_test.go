package ui

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func snapshotServices(tags ...string) *fakeServices {
	fake := editableServices()
	fake.snapshots = tags
	return fake
}

func openSnapshots(t *testing.T, window *Window, name string) *snapshotDialog {
	t.Helper()
	selectInstance(t, window, name)
	test.Tap(window.actions.snapshots)
	if window.snapshotting == nil || !dialogIsOpen(window) {
		t.Fatal("the snapshot dialog is not open")
	}
	return window.snapshotting
}

func ranSnapshots(fake *fakeServices) []string {
	var got []string
	for _, request := range fake.snapshotRequests {
		got = append(got, string(request.Action)+" "+request.Name+" "+request.Tag)
	}
	return got
}

func TestSnapshotsButtonNeedsAStoppedInstance(t *testing.T) {
	window := openWindow(t, snapshotServices())
	selectInstance(t, window, "web")
	if !window.actions.snapshots.Disabled() {
		t.Fatal("Snapshots enabled while Running")
	}
	assertShows(t, window, "Edit, Clone and Snapshots: Not available while the instance is Running")
}

func TestSnapshotsDialogListsAndCloses(t *testing.T) {
	var held []func()
	fake := snapshotServices("clean-install", "before change")
	window := openWindow(t, fake)
	fake.held = &held
	d := openSnapshots(t, window, "db")

	assertShows(t, window, "Snapshots of db", snapshotNote, readingSnapshots, noSnapshotCommand)
	if !d.create.Disabled() {
		t.Error("Create enabled while reading")
	}
	held[len(held)-1]()
	assertShows(t, window, "clean-install", "before change", "Apply", "Delete")
	assertHides(t, window, readingSnapshots, noSnapshots, protectedSnapshotNote)

	d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) || window.snapshotting != nil || len(fake.snapshotRequests) != 0 {
		t.Error("Esc did not close without changes")
	}
}

func TestSnapshotsDialogEmptyAndFailure(t *testing.T) {
	fake := snapshotServices()
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")
	assertShows(t, window, noSnapshots)
	d.close()

	fake.snapshotListErr = &lima.Error{
		Context: "list snapshots of db", Cause: `image type "raw" does not support snapshots`,
	}
	d = openSnapshots(t, window, "db")
	assertShows(t, window, `image type "raw" does not support snapshots`, tryAgainLabel)
	d.name.SetText("s1")
	if !d.create.Disabled() || !d.name.Disabled() {
		t.Error("Create offered without a listing")
	}

	fake.snapshotListErr = nil
	test.Tap(findButton(t, window, tryAgainLabel))
	assertShows(t, window, noSnapshots)
	assertHides(t, window, "does not support snapshots")
}

func TestSnapshotNameValidationAndCommand(t *testing.T) {
	fake := snapshotServices("s1")
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")

	for typed, want := range map[string]string{
		"two words": "Use letters and numbers",
		"123":       "Use letters and numbers",
		"s1":        "A snapshot named s1 already exists.",
	} {
		d.name.SetText(typed)
		assertShows(t, window, want, noSnapshotCommand)
		if !d.create.Disabled() || !d.copy.Disabled() {
			t.Errorf("Create enabled for %q", typed)
		}
		d.submit()
	}
	d.name.SetText("before-upgrade")
	assertShows(t, window, "limactl snapshot create --tag=before-upgrade db")
	d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !dialogIsOpen(window) || len(fake.snapshotRequests) != 0 {
		t.Error("Enter created the snapshot")
	}
}

func TestSnapshotCreateIsTracked(t *testing.T) {
	var log bytes.Buffer
	fake := snapshotServices()
	fake.logger = slog.New(slog.NewTextHandler(&log, nil))
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")
	d.name.SetText("before-upgrade")

	test.Tap(d.create)

	if window.snapshotting != nil {
		t.Error("the dialog stayed open")
	}
	openActivity(window)
	assertShows(t, window, "Create snapshot", "Creating before-upgrade…")
	for _, button := range []interface{ Disabled() bool }{
		window.actions.snapshots, window.actions.edit, window.actions.button(lima.ActionStart),
	} {
		if !button.Disabled() {
			t.Error("an action is offered during a snapshot")
		}
	}

	(*fake.heldOperations)[0]()

	assertShows(t, window, "before-upgrade created", "db before-upgrade created")
	if got := ranSnapshots(fake); !slices.Equal(got, []string{"Create snapshot db before-upgrade"}) {
		t.Errorf("ran = %v", got)
	}
	if !strings.Contains(log.String(), `action="Create snapshot" instance=db snapshot=before-upgrade`) {
		t.Errorf("log = %s", log.String())
	}
}

func TestSnapshotApplyAsksFirst(t *testing.T) {
	fake := snapshotServices("s1")
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")

	test.Tap(d.rows["s1"].apply)
	confirm := window.snapshotConfirm
	if confirm == nil {
		t.Fatal("no confirmation")
	}
	assertShows(t, window, "Apply snapshot s1", "Changes made after it are lost.",
		"limactl snapshot apply --tag=s1 db")
	if window.window.Canvas().Focused() != fyne.Focusable(confirm.cancel) {
		t.Error("Cancel does not have the focus")
	}
	test.Tap(confirm.cancel)
	if window.snapshotConfirm != nil || window.snapshotting == nil || len(fake.snapshotRequests) != 0 {
		t.Fatal("cancelling did not return to the list")
	}

	test.Tap(d.rows["s1"].apply)
	test.Tap(window.snapshotConfirm.confirm)
	if dialogIsOpen(window) || window.snapshotting != nil || window.snapshotConfirm != nil {
		t.Error("the dialogs stayed open")
	}
	openActivity(window)
	assertShows(t, window, "Apply snapshot", "s1 applied")
	if got := ranSnapshots(fake); !slices.Equal(got, []string{"Apply snapshot db s1"}) {
		t.Errorf("ran = %v", got)
	}
}

func TestSnapshotProtectedAndAmbiguous(t *testing.T) {
	fake := snapshotServices("s1")
	fake.instances[0].Protected = true
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")
	assertShows(t, window, protectedSnapshotNote)
	if !d.rows["s1"].apply.Disabled() || !d.rows["s1"].remove.Disabled() {
		t.Error("a protected instance offers Apply or Delete")
	}
	d.name.SetText("s2")
	if d.create.Disabled() {
		t.Error("Create is blocked on a protected instance")
	}
	d.close()

	fake = snapshotServices("twice", "twice", "7", "fine")
	window = openWindow(t, fake)
	d = openSnapshots(t, window, "db")
	assertShows(t, window, ambiguousSnapshotNote)
	for tag, blocked := range map[string]bool{"twice": true, "7": true, "fine": false} {
		if d.rows[tag].apply.Disabled() != blocked || d.rows[tag].remove.Disabled() != blocked {
			t.Errorf("%s: blocked = %t, want %t", tag, d.rows[tag].apply.Disabled(), blocked)
		}
	}
}

func TestSnapshotIsDiscardedWhenItDisappears(t *testing.T) {
	fake := snapshotServices("s1")
	window := openWindow(t, fake)
	d := openSnapshots(t, window, "db")
	test.Tap(d.rows["s1"].apply)
	fake.snapshots = nil

	test.Tap(window.snapshotConfirm.confirm)

	operation, _ := window.tracker.Operation("db")
	if operation.State != inventory.StateDiscarded || len(fake.snapshotRequests) != 0 {
		t.Errorf("operation = %+v, ran = %v", operation, ranSnapshots(fake))
	}
}

func TestSnapshotDelete(t *testing.T) {
	for name, scenario := range map[string]struct {
		keep  bool
		err   error
		state inventory.State
	}{
		"deleted":       {state: inventory.StateSucceeded},
		"not confirmed": {keep: true, state: inventory.StateUnconfirmed},
		"failed":        {err: errors.New("disk busy"), state: inventory.StateFailed},
	} {
		t.Run(name, func(t *testing.T) {
			fake := snapshotServices("s1", "s2")
			fake.snapshotKeep, fake.snapshotErr = scenario.keep, scenario.err
			window := openWindow(t, fake)
			d := openSnapshots(t, window, "db")
			// The time of the window only passes when the test says so: each
			// listing lets the confirmation window expire.
			fake.onSnapshotList = func() { fake.clock = fake.clock.Add(time.Minute) }

			test.Tap(d.rows["s1"].remove)
			assertShows(t, window, "Delete snapshot s1", "This cannot be undone.",
				"limactl snapshot delete --tag=s1 db")
			test.Tap(window.snapshotConfirm.confirm)

			operation, _ := window.tracker.Operation("db")
			if operation.State != scenario.state {
				t.Errorf("operation = %+v %+v", operation, operation.Result)
			}
			if scenario.state == inventory.StateSucceeded && !slices.Equal(fake.snapshots, []string{"s2"}) {
				t.Errorf("snapshots = %v", fake.snapshots)
			}
		})
	}
}

func TestSnapshotDialogsFitWindowSizes(t *testing.T) {
	var many []string
	for i := range 40 {
		many = append(many, "daily-"+strconv.Itoa(i))
	}
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		fake := snapshotServices(many...)
		fake.instances[0].Protected = true
		window := openWindow(t, fake)
		window.window.Resize(size)
		d := openSnapshots(t, window, "db")
		assertFits(t, window, size, d.create, d.closer)
		d.close()

		fake.instances[0].Protected = false
		window.refresh()
		d = openSnapshots(t, window, "db")
		test.Tap(d.rows["daily-0"].remove)
		assertFits(t, window, size, window.snapshotConfirm.cancel, window.snapshotConfirm.confirm)
		window.Close()
	}
}

// assertFits checks that the open dialog and its buttons are inside the window.
func assertFits(t *testing.T, window *Window, size fyne.Size, buttons ...fyne.CanvasObject) {
	t.Helper()
	overlay := window.window.Canvas().Overlays().Top()
	if got := overlay.MinSize(); got.Width > size.Width || got.Height > size.Height {
		t.Errorf("%v: dialog needs %v", size, got)
	}
	for _, button := range buttons {
		position := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
		if position.X < 0 || position.Y < 0 || position.X+button.Size().Width > size.Width ||
			position.Y+button.Size().Height > size.Height {
			t.Errorf("%v: button outside at %v", size, position)
		}
	}
}

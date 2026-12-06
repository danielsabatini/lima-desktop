package ui

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func openClone(t *testing.T, window *Window, name string) *cloneDialog {
	t.Helper()
	selectInstance(t, window, name)
	test.Tap(window.actions.clone)
	if window.cloning == nil || !dialogIsOpen(window) {
		t.Fatal("the clone dialog is not open")
	}
	return window.cloning
}

// ran lists the lifecycle commands and clones requested so far.
func started(fake *fakeServices) []string {
	var got []string
	for _, request := range fake.cloned {
		got = append(got, "Clone "+request.Name+" "+request.NewName)
	}
	return append(got, fake.ran...)
}

func TestCloneDialogShowsSuggestionNotesAndCommand(t *testing.T) {
	window := openWindow(t, editableServices())
	d := openClone(t, window, "db")

	if d.name.Text != "db-copy" || d.start.Checked || d.confirm.Disabled() {
		t.Fatalf("name = %q, start = %t, disabled = %t", d.name.Text, d.start.Checked, d.confirm.Disabled())
	}
	assertShows(t, window, "Clone instance db", copyDiskNote, copyProtectionNote,
		startCloneLabel, "limactl clone db db-copy")
	assertHides(t, window, "free space")
}

func TestCloneDialogCancelsWithoutRunning(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openClone(t, window, "db")

	d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !dialogIsOpen(window) || len(fake.cloned) != 0 {
		t.Fatal("Enter confirmed the clone")
	}
	d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) || window.cloning != nil || len(fake.cloned) != 0 {
		t.Error("Esc did not cancel")
	}
}

func TestCloneDialogCopiesAdditionalDisks(t *testing.T) {
	fake := diskServices()
	fake.instances[0].AdditionalDisks[0].MountPoint = "/srv/cache"
	window := openWindow(t, fake)
	d := openClone(t, window, "db")
	assertShows(t, window, "Additional disks and their data will be copied:", "cache → cache-db-copy | /srv/cache")
	d.name.SetText("lab-3")
	assertShows(t, window, "cache → cache-lab-3", "limactl disk import cache-lab-3")
	if d.confirm.Disabled() {
		t.Fatal("Clone disabled for a valid clone")
	}
	d.submit()
	if len(fake.cloned) != 1 || len(fake.cloned[0].Disks) != 1 || fake.cloned[0].Disks[0].Target != "cache-lab-3" {
		t.Fatalf("cloned = %+v", fake.cloned)
	}
}

func TestCloneRunsTracksAndSelectsTheCopy(t *testing.T) {
	var log bytes.Buffer
	fake := editableServices()
	fake.logger = slog.New(slog.NewTextHandler(&log, nil))
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openClone(t, window, "db")
	d.name.SetText("db-test")
	assertShows(t, window, "limactl clone db db-test")

	test.Tap(d.confirm)
	openActivity(window)
	assertShows(t, window, "Clone", "Cloning…")
	if !window.actions.clone.Disabled() || !window.actions.edit.Disabled() {
		t.Error("the source accepts actions while it is copied")
	}

	watchers, oldWatch, oldEmit := fake.watchers, fake.watchCtx, fake.emit
	(*fake.heldOperations)[0]()

	assertShows(t, window, "Cloned")
	if window.listing.selected != "db-test" {
		t.Errorf("selected = %q", window.listing.selected)
	}
	if !slices.Equal(started(fake), []string{"Clone db db-test"}) {
		t.Errorf("ran = %v", started(fake))
	}
	// A running watch does not see the copy, so it is started again.
	if fake.watchers != watchers+1 || oldWatch.Err() == nil {
		t.Errorf("watch not restarted: %d → %d", watchers, fake.watchers)
	}
	oldEmit(lima.Event{Instance: "db-test", Time: time.Now(), Exiting: true})
	if _, ok := window.phases.Get("db-test"); ok {
		t.Error("the replaced watch still changes the phases")
	}
	if !strings.Contains(log.String(), "action=Clone instance=db target=db-test") {
		t.Errorf("log = %s", log.String())
	}
}

func TestCloneKeepsAnotherSelection(t *testing.T) {
	fake := editableServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openClone(t, window, "db")
	test.Tap(d.confirm)

	selectInstance(t, window, "web")
	(*fake.heldOperations)[0]()
	if window.listing.selected != "web" {
		t.Errorf("selected = %q", window.listing.selected)
	}
}

func TestCloneDisabledWhileRunning(t *testing.T) {
	window := openWindow(t, editableServices())
	selectInstance(t, window, "web")

	if !window.actions.clone.Disabled() {
		t.Fatal("Clone enabled while Running")
	}
	assertShows(t, window, "Edit, Clone and Snapshots: Not available while the instance is Running")
}

func TestCloneNameProblemsDisableConfirm(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openClone(t, window, "db")

	for _, bad := range []struct{ typed, want string }{
		{"", "Name cannot be empty."},
		{"bad name", "Use letters and numbers"},
		{"db", "An instance named db already exists."},
		{"web", "An instance named web already exists."},
	} {
		d.name.SetText(bad.typed)
		assertShows(t, window, bad.want, "Fix the values above to see the command.")
		if !d.confirm.Disabled() || !d.copy.Disabled() {
			t.Errorf("Clone enabled for %q", bad.typed)
		}
		d.submit()
	}
	if len(fake.cloned) != 0 {
		t.Errorf("cloned = %+v", fake.cloned)
	}
}

func TestCloneWarnsAboutProtectionAndSpace(t *testing.T) {
	fake := editableServices()
	fake.instances[0].Protected = true
	fake.sizes = map[string]uint64{fake.instances[0].Dir: 200 << 30}
	window := openWindow(t, fake)
	d := openClone(t, window, "db")

	assertShows(t, window, "db is protected, but the copy is not protected against deletion.",
		"The copy may need about 200 GiB, more than the free space (144 GiB).")
	if d.confirm.Disabled() {
		t.Error("a warning blocked the clone")
	}
}

func TestCloneIsDiscardedWhenTheNameAppears(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openClone(t, window, "db")
	fake.instances = append(fake.instances, sampleInstance("db-copy", lima.StateStopped))

	test.Tap(d.confirm)

	operation, ok := window.tracker.Operation("db")
	if !ok || operation.State != inventory.StateDiscarded ||
		operation.Result.Cause != "an instance with this name already exists" {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}
	if len(fake.cloned) != 0 {
		t.Errorf("cloned = %+v", fake.cloned)
	}
}

func TestStartAfterCloning(t *testing.T) {
	for name, test := range map[string]struct {
		start bool
		err   error
		want  []string
	}{
		"checked":   {start: true, want: []string{"Clone db db-copy", "Start db-copy"}},
		"unchecked": {want: []string{"Clone db db-copy"}},
		"failed":    {start: true, err: errors.New("no space"), want: []string{"Clone db db-copy"}},
	} {
		t.Run(name, func(t *testing.T) {
			fake := editableServices()
			fake.cloneErr = test.err
			window := openWindow(t, fake)
			d := openClone(t, window, "db")
			d.start.SetChecked(test.start)

			d.submit()

			if got := started(fake); !slices.Equal(got, test.want) {
				t.Errorf("ran = %v, want %v", got, test.want)
			}
			if len(window.followUps) != 0 {
				t.Errorf("followUps = %v", window.followUps)
			}
			operation, ok := window.tracker.Operation("db-copy")
			if test.start && test.err == nil && (!ok || operation.State != inventory.StateSucceeded) {
				t.Errorf("start = %+v", operation)
			}
		})
	}
}

func TestCloneDialogFitsWindowSizes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		t.Run(string(choice), func(t *testing.T) {
			for _, size := range []fyne.Size{
				fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
			} {
				checkCloneDialogSize(t, choice, size)
			}
		})
	}
}

func checkCloneDialogSize(t *testing.T, choice themeChoice, size fyne.Size) {
	t.Helper()
	fake := diskServices()
	fake.instances[0].AdditionalDisks = append(fake.instances[0].AdditionalDisks, lima.AdditionalDisk{Name: "data"})
	fake.instances[0].Protected = true
	fake.sizes = map[string]uint64{fake.instances[0].Dir: 200 << 30}
	window := openWindow(t, fake)
	test.Tap(window.bar.theme.button(choice))
	window.window.Resize(size)
	d := openClone(t, window, "db")
	d.reset.SetChecked(true)
	assertShows(t, window, "cache → cache-db-copy", "data → data-db-copy")

	overlay := window.window.Canvas().Overlays().Top()
	if got := overlay.MinSize(); got.Width > size.Width || got.Height > size.Height {
		t.Errorf("%v: dialog needs %v", size, got)
	}
	for _, button := range []fyne.CanvasObject{d.cancel, d.confirm} {
		position := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
		if position.X < 0 || position.Y < 0 || position.X+button.Size().Width > size.Width ||
			position.Y+button.Size().Height > size.Height {
			t.Errorf("%v: button outside at %v", size, position)
		}
	}
	window.Close()
}

func TestCloneResetIdentityIsOptional(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openClone(t, window, "db")

	if d.reset.Checked || d.reset.Disabled() {
		t.Fatalf("reset checked = %t, disabled = %t", d.reset.Checked, d.reset.Disabled())
	}
	assertShows(t, window, resetIdentityLabel, resetIdentityNote)
	assertHides(t, window, "--set", resetLinuxOnlyNote)

	d.reset.SetChecked(true)
	assertShows(t, window, "limactl clone --set '.provision += ",
		"&& rm -f /home/user/.lima/db-copy/ssh.known_hosts")
}

func TestCloneResetSendsANewTokenAndTheCopyDirectory(t *testing.T) {
	fake := editableServices()
	// Nothing exists there: the fake clone does not remove files.
	fake.instances[0].Dir = "/home/user/.lima/db"
	window := openWindow(t, fake)

	var tokens []string
	for _, name := range []string{"first", "second"} {
		d := openClone(t, window, "db")
		d.name.SetText(name)
		d.reset.SetChecked(true)
		d.submit()
		request := fake.cloned[len(fake.cloned)-1]
		if request.CopyDir != "/home/user/.lima/"+name {
			t.Errorf("copy directory = %q", request.CopyDir)
		}
		if _, ok := lima.CloneCommand(request); !ok || request.ResetToken == "" {
			t.Errorf("request = %+v", request)
		}
		tokens = append(tokens, request.ResetToken)
	}
	if tokens[0] == tokens[1] {
		t.Errorf("tokens repeat: %v", tokens)
	}

	d := openClone(t, window, "db")
	d.name.SetText("plain")
	d.submit()
	if request := fake.cloned[len(fake.cloned)-1]; request.ResetToken != "" {
		t.Errorf("unchecked request = %+v", request)
	}
}

func TestCloneResetNeedsALinuxGuest(t *testing.T) {
	for _, system := range []string{"Windows", "FreeBSD", ""} {
		fake := editableServices()
		fake.instances[0].OS = system
		window := openWindow(t, fake)
		d := openClone(t, window, "db")

		if !d.reset.Disabled() {
			t.Errorf("%q: reset is enabled", system)
		}
		assertShows(t, window, resetLinuxOnlyNote)
		assertHides(t, window, resetIdentityNote)
		window.Close()
	}
}

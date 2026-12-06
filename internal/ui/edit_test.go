package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func editableServices() *fakeServices {
	fake := creatingServices()
	mem := int64(4 << 30)
	disk := int64(20 << 30)
	fake.instances[0].Resources = lima.Resources{CPUs: pointer(2), Memory: &mem, Disk: &disk}
	fake.instances[0].MountsKnown = true
	return fake
}

func openEdit(t *testing.T, window *Window, name string) *editDialog {
	t.Helper()
	selectInstance(t, window, name)
	test.Tap(window.actions.edit)
	if window.editing == nil || !dialogIsOpen(window) {
		t.Fatal("the edit dialog is not open")
	}
	return window.editing
}

func TestEditButtonAvailabilityAndLabel(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)

	selectInstance(t, window, "web")
	if !window.actions.edit.Disabled() {
		t.Error("Edit is enabled while Running")
	}
	assertShows(t, window, "Edit, Clone and Snapshots: Not available while the instance is Running", "CLI")
	if window.actions.commands.Text != "CLI" {
		t.Errorf("commands button = %q, want CLI", window.actions.commands.Text)
	}

	// Protected instances can still be edited while Stopped.
	fake.instances[0].Protected = true
	selectInstance(t, window, "db")
	if window.actions.edit.Disabled() {
		t.Error("Edit is disabled on a protected stopped instance")
	}
}

func TestEditDialogStartsWithCurrentValues(t *testing.T) {
	fake := editableServices()
	fake.instances[0].Mounts = []lima.Mount{{Location: "~"}}
	window := openWindow(t, fake)

	d := openEdit(t, window, "db")

	if got := []string{d.cpus.Text, d.memory.Text, d.disk.Text}; !slices.Equal(got, []string{"2", "4", "20"}) {
		t.Errorf("resources = %v", got)
	}
	if !d.share.Checked || !d.confirm.Disabled() || !d.copy.Disabled() {
		t.Errorf("share = %t, save = %t, copy = %t", d.share.Checked, !d.confirm.Disabled(), !d.copy.Disabled())
	}
	assertShows(t, window, "Edit instance", "db · Stopped", "CPUs (1 to 8)", "Memory GiB (1 to 31)", "Disk GiB (20 or more)",
		"The disk can only grow.")
	d.sections.Select(3)
	assertShows(t, window, "Make a change above to see the command.")
}

func TestEditDialogValidatesAndBuildsCommand(t *testing.T) {
	window := openWindow(t, editableServices())
	d := openEdit(t, window, "db")

	// Disk cannot shrink below current 20 GiB.
	d.disk.SetText("19")
	assertShows(t, window, "Disk must be a whole number of GiB, 20 or more.")
	d.sections.Select(3)
	assertShows(t, window, "Fix the values above to see the command.")
	d.sections.Select(0)
	if !d.confirm.Disabled() || !d.copy.Disabled() {
		t.Error("Save enabled with smaller disk")
	}

	// Valid change enables Save and updates command.
	d.disk.SetText("500")
	d.cpus.SetText("4")
	assertShows(t, window, "The disk is larger than the free space (144 GiB).")
	d.sections.Select(3)
	assertShows(t, window, "limactl edit --cpus=4 --disk=500 db")
	d.sections.Select(0)
	if d.confirm.Disabled() || d.copy.Disabled() {
		t.Error("Save disabled with valid changes")
	}

	// Returning to initial values disables Save again.
	d.disk.SetText("20")
	d.cpus.SetText("2")
	d.sections.Select(3)
	assertShows(t, window, "Make a change above to see the command.")
	if !d.confirm.Disabled() {
		t.Error("Save enabled with no changes")
	}
}

func TestEditPreservesOrWarnsOnCustomMounts(t *testing.T) {
	fake := editableServices()
	fake.instances[0].Mounts = []lima.Mount{{Location: "/srv/data", Writable: true}}
	window := openWindow(t, fake)

	d := openEdit(t, window, "db")
	if d.share.Checked {
		t.Error("home sharing checked when only /srv/data is mounted")
	}
	assertHides(t, window, "replaces the custom folders")

	// Changing only CPUs keeps ShareHome nil so custom mounts are preserved.
	d.cpus.SetText("4")
	d.sections.Select(3)
	assertShows(t, window, "limactl edit --cpus=4 db")
	assertHides(t, window, "--mount")

	// Toggling sharing shows the replacement warning and adds --mount-only.
	d.sections.Select(1)
	d.share.SetChecked(true)
	assertShows(t, window, "Changing this replaces the custom folders currently shared with this instance.")
	d.sections.Select(3)
	assertShows(t, window, "limactl edit --cpus=4 --mount-only=/home/user db")
}

func TestEditUnknownMountsDisablesSharing(t *testing.T) {
	fake := editableServices()
	fake.instances[0].MountsKnown = false
	window := openWindow(t, fake)

	d := openEdit(t, window, "db")
	d.sections.Select(1)
	if !d.share.Disabled() {
		t.Error("sharing enabled when MountsKnown is false")
	}
	assertShows(t, window, "Shared folders are unknown for this instance.")
}

func TestEditDiscardsStaleChanges(t *testing.T) {
	for _, example := range []struct {
		name   string
		change func(*editDialog)
		update func(*lima.Instance)
		reason string
	}{
		{"running", func(d *editDialog) { d.cpus.SetText("4") },
			func(i *lima.Instance) { i.State = lima.StateRunning }, "Not available while the instance is Running"},
		{"mounts", func(d *editDialog) { d.share.SetChecked(true) },
			func(i *lima.Instance) { i.Mounts = []lima.Mount{{Location: "/srv/data"}} }, "shared folders changed"},
		{"disk", func(d *editDialog) { d.disk.SetText("25") },
			func(i *lima.Instance) { i.Resources.Disk = pointer(int64(30) << 30) }, "the disk size changed"},
	} {
		t.Run(example.name, func(t *testing.T) {
			fake := editableServices()
			window := openWindow(t, fake)
			d := openEdit(t, window, "db")
			example.change(d)
			example.update(&fake.instances[0])

			test.Tap(d.confirm)

			if len(fake.edited) != 0 {
				t.Fatalf("stale edit executed: %+v", fake.edited)
			}
			openActivity(window)
			test.Tap(findButton(t, window, "Show details"))
			assertShows(t, window, example.reason)
		})
	}
}

func TestEditRunsAndUpdatesDetails(t *testing.T) {
	fake := editableServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.cpus.SetText("4")
	d.memory.SetText("8")
	d.disk.SetText("30")
	d.share.SetChecked(true)

	test.Tap(d.confirm)

	if dialogIsOpen(window) {
		t.Error("dialog stayed open")
	}
	openActivity(window)
	assertShows(t, window, "Edit", "Editing…")

	(*fake.heldOperations)[0]()

	assertShows(t, window, "Edited", "db Edited", "8.0 GiB", "30.0 GiB")
	if len(fake.edited) != 1 || fake.edited[0].CPUs == nil || *fake.edited[0].CPUs != 4 {
		t.Errorf("edited = %+v", fake.edited)
	}
}

func TestEditCancelsAndEnterDoesNotSave(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.cpus.SetText("4")

	d.cpus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !dialogIsOpen(window) || len(fake.edited) != 0 {
		t.Errorf("Enter saved: open=%t edited=%v", dialogIsOpen(window), fake.edited)
	}

	d.cpus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) || len(fake.edited) != 0 {
		t.Errorf("Escape did not cancel: open=%t edited=%v", dialogIsOpen(window), fake.edited)
	}
}

func TestEditDialogFitsWindowSizes(t *testing.T) {
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		fake := editableServices()
		fake.instances[0].Mounts = []lima.Mount{{Location: "/srv/data"}}
		window := openWindow(t, fake)
		window.window.Resize(size)
		d := openEdit(t, window, "db")
		d.sections.Select(1)
		d.share.SetChecked(true)

		driver := fyne.CurrentApp().Driver()
		sharePos := driver.AbsolutePositionForObject(d.share)
		warningPos := driver.AbsolutePositionForObject(d.replaceWarning)
		if warningPos.Y < sharePos.Y+d.share.Size().Height {
			t.Errorf("%v: replacement warning at %v overlaps the sharing checkbox at %v", size, warningPos, sharePos)
		}

		overlay := window.window.Canvas().Overlays().Top()
		if got := overlay.MinSize(); got.Width > size.Width || got.Height > size.Height {
			t.Errorf("%v: dialog needs %v", size, got)
		}
		for _, btn := range []fyne.CanvasObject{d.cancel, d.confirm} {
			pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn)
			if pos.X < 0 || pos.Y < 0 || pos.X+btn.Size().Width > size.Width ||
				pos.Y+btn.Size().Height > size.Height {
				t.Errorf("%v: button outside at %v", size, pos)
			}
		}
		window.Close()
	}
}

func TestEditButtonPositionAndNoTerminalHint(t *testing.T) {
	window := openWindow(t, editableServices())
	selectInstance(t, window, "db")
	driver := fyne.CurrentApp().Driver()
	protectX := driver.AbsolutePositionForObject(window.actions.button(lima.ActionProtect)).X
	editX := driver.AbsolutePositionForObject(window.actions.edit).X
	deleteX := driver.AbsolutePositionForObject(window.actions.button(lima.ActionDelete)).X
	if !(protectX < editX && editX < deleteX) {
		t.Errorf("top bar order: protect=%v edit=%v delete=%v", protectX, editX, deleteX)
	}
	if window.actions.edit.Text != "" || window.actions.edit.Icon == nil {
		t.Errorf("edit button should be icon-only, got text=%q icon=%v", window.actions.edit.Text, window.actions.edit.Icon)
	}
	if strings.Contains(visibleText(window), "limactl edit") {
		t.Error("old limactl edit hint still shown in Instance information")
	}
}

func TestEditDialogRenameFlowAndSelection(t *testing.T) {
	fake := editableServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	if d.name.Text != "db" || d.name.Disabled() {
		t.Fatalf("name = %q, disabled = %t", d.name.Text, d.name.Disabled())
	}

	// Empty, invalid and duplicate names disable Save.
	for _, bad := range []struct{ typed, want string }{
		{"", "Name cannot be empty."},
		{"bad name", "Use letters and numbers"},
		{"web", "already exists"},
	} {
		d.name.SetText(bad.typed)
		assertShows(t, window, bad.want)
		d.sections.Select(3)
		assertShows(t, window, "Fix the values above to see the command.")
		d.sections.Select(0)
		if !d.confirm.Disabled() {
			t.Errorf("Save enabled for %q", bad.typed)
		}
	}

	// Valid new name + CPU change builds limactl rename and tracks Rename.
	d.name.SetText("db-staging")
	d.cpus.SetText("4")
	d.sections.Select(3)
	assertShows(t, window, "limactl rename --cpus=4 db db-staging")
	if d.confirm.Disabled() {
		t.Fatal("Save disabled for valid rename")
	}

	test.Tap(d.confirm)
	openActivity(window)
	assertShows(t, window, "Rename", "Renaming…")

	watchers, oldWatch, oldEmit := fake.watchers, fake.watchCtx, fake.emit
	(*fake.heldOperations)[0]()

	assertShows(t, window, "Renamed", "db Renamed")
	assertHides(t, window, "no longer exists")
	// The watch is started again, so that it follows the renamed directories,
	// and the replaced one can no longer change the phases.
	if fake.watchers != watchers+1 || oldWatch == nil || oldWatch.Err() == nil {
		t.Fatalf("watch not restarted: %d → %d, old cancelled = %v", watchers, fake.watchers, oldWatch)
	}
	oldEmit(lima.Event{Instance: "db-staging", Time: time.Now(), Exiting: true})
	if _, ok := window.phases.Get("db-staging"); ok {
		t.Error("the replaced watch still changes the phases")
	}
	if window.listing.selected != "db-staging" {
		t.Errorf("selected = %q, want db-staging", window.listing.selected)
	}
	if len(fake.edited) != 1 || fake.edited[0].NewName != "db-staging" {
		t.Errorf("edited = %+v", fake.edited)
	}
}

func TestEditDialogProtectedDisablesNameOnly(t *testing.T) {
	fake := editableServices()
	fake.instances[0].Protected = true
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	if !d.name.Disabled() {
		t.Fatal("Name enabled on a protected instance")
	}
	assertShows(t, window, protectedRenameNote)

	// Resources remain editable on protected instances.
	d.cpus.SetText("4")
	d.sections.Select(3)
	assertShows(t, window, "limactl edit --cpus=4 db")
	if d.confirm.Disabled() {
		t.Error("Save disabled when editing resources of a protected instance")
	}
}

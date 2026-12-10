package ui

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const gib = int64(1) << 30

// diskServices has the instances "db" (stopped) and "web" (running), and the
// disks: "data" (free), "logs" (locked by "web"), "old" (locked by the stopped
// "db"), and "cache", which "db" attaches.
func diskServices() *fakeServices {
	fake := editableServices()
	fake.instances[0].AdditionalDisksKnown = true
	fake.instances[0].AdditionalDisks = []lima.AdditionalDisk{{Name: "cache"}}
	fake.disks = []lima.Disk{
		{Name: "data", Size: 2 * gib, Format: "qcow2", Dir: "~/.lima/_disks/data", MountPoint: "/mnt/lima-data"},
		{Name: "logs", Size: gib, Format: "qcow2", Instance: "web", MountPoint: "/mnt/lima-logs"},
		{Name: "old", Size: 3 * gib / 2, Format: "raw", Instance: "db", MountPoint: "/mnt/lima-old"},
		{Name: "cache", Size: gib, Format: "qcow2", MountPoint: "/mnt/lima-cache"},
	}
	return fake
}

func openDisks(t *testing.T, window *Window) *diskDialog {
	t.Helper()
	test.Tap(window.bar.disks)
	if window.disking == nil || !dialogIsOpen(window) {
		t.Fatal("the Disk Manager is not open")
	}
	return window.disking
}

func ranDisks(fake *fakeServices) []string {
	var got []string
	for _, request := range fake.diskRequests {
		entry := string(request.Action) + " " + request.Name
		if request.SizeGiB > 0 {
			entry += fmt.Sprintf(" %02d", request.SizeGiB)
		}
		got = append(got, entry)
	}
	return got
}

func TestDisksOpensListsAndCloses(t *testing.T) {
	var held []func()
	fake := diskServices()
	window := openWindow(t, fake)
	fake.held = &held
	d := openDisks(t, window)

	assertShows(t, window, "Disks", readingDisks)
	if !d.newDisk.Disabled() {
		t.Error("New disk enabled while reading")
	}
	held[len(held)-1]()
	assertShows(t, window, "data", "logs", "old", "cache", "New disk")
	assertHides(t, window, readingDisks)
	if d.newDisk.Disabled() {
		t.Error("New disk disabled after reading")
	}

	// Opening again while it is open does not open a second copy.
	test.Tap(window.bar.disks)
	if window.disking != d {
		t.Error("a second Disk Manager was opened")
	}

	d.closer.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) || window.disking != nil {
		t.Error("Esc did not close")
	}
	if window.window.Canvas().Focused() != window.bar.disks {
		t.Error("the focus did not return to Disks")
	}
	if len(fake.diskRequests) != 0 {
		t.Errorf("closing ran %v", fake.diskRequests)
	}
}

func TestDisksIsNotOfferedWithoutLima(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.list = nil
	test.Tap(window.bar.disks)
	if window.disking != nil {
		t.Error("opened without Lima")
	}
}

func TestDisksEmptyAndFailure(t *testing.T) {
	fake := diskServices()
	fake.disks = nil
	window := openWindow(t, fake)
	d := openDisks(t, window)
	assertShows(t, window, noDisks, selectDiskMessage)
	d.close()

	fake.diskListErr = &lima.Error{Context: "list disks", Cause: "limactl did not answer in time"}
	d = openDisks(t, window)
	assertShows(t, window, "limactl did not answer in time", tryAgainLabel)
	// A failed listing is not the absence of disks.
	assertHides(t, window, noDisks)
	if !d.newDisk.Disabled() {
		t.Error("New disk offered without a listing")
	}

	fake.diskListErr = nil
	fake.disks = []lima.Disk{{Name: "data", Size: gib}}
	test.Tap(findButton(t, window, tryAgainLabel))
	assertShows(t, window, "data")
	assertHides(t, window, "did not answer")
}

func TestDisksRefreshReadsAgain(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)
	before := fake.diskListings

	fake.disks = append(fake.disks, lima.Disk{Name: "fresh", Size: gib})
	test.Tap(&d.refresh.Button)

	assertShows(t, window, "fresh")
	if fake.diskListings != before+1 {
		t.Errorf("listings = %d, want %d", fake.diskListings, before+1)
	}
}

func TestDiskDetails(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)

	d.selectDisk("data")
	assertShows(t, window, "2 GiB", "qcow2", "/mnt/lima-data", "~/.lima/_disks/data", "Unlocked")
	if d.resize.Disabled() || d.unlock.Disabled() == false || d.remove.Disabled() {
		t.Errorf("free disk: resize=%t unlock=%t delete=%t", d.resize.Disabled(), d.unlock.Disabled(), d.remove.Disabled())
	}

	d.selectDisk("logs")
	assertShows(t, window, "In use", "web")
	if !d.resize.Disabled() || !d.unlock.Disabled() || !d.remove.Disabled() {
		t.Error("a disk in use by a running instance offers actions")
	}
	assertShows(t, window, "in use by web")

	d.selectDisk("old")
	assertShows(t, window, "1.5 GiB", "raw", "Locked (orphan)")
	if !d.resize.Disabled() || d.unlock.Disabled() || !d.remove.Disabled() {
		t.Error("an orphan lock should only offer Unlock")
	}

	d.selectDisk("cache")
	assertShows(t, window, "Configured on", "db")
	if !d.remove.Disabled() || d.resize.Disabled() {
		t.Error("an attached disk must not be deleted")
	}
	assertShows(t, window, "Detach it in Edit first")
}

func TestDiskDetailsShowsConfiguredMountPoint(t *testing.T) {
	fake := diskServices()
	fake.disks = append(fake.disks, lima.Disk{Name: "disk1-lab-1-copy", MountPoint: "/mnt/lima-disk1-lab-1-copy"})
	fake.instances[0].AdditionalDisks = []lima.AdditionalDisk{
		{Name: "disk1-lab-1-copy", MountPoint: "/mnt/lima-disk1"},
		{Name: "cache", NotMounted: true},
		{Name: "logs", MountPoint: "/srv/logs"},
	}
	fake.instances[1].AdditionalDisks = []lima.AdditionalDisk{{Name: "logs"}}
	window := openWindow(t, fake)
	d := openDisks(t, window)

	d.selectDisk("disk1-lab-1-copy")
	if d.mount.Text != "/mnt/lima-disk1" {
		t.Errorf("mount point = %q", d.mount.Text)
	}
	d.selectDisk("cache")
	if d.mount.Text != notMountedText {
		t.Errorf("disabled mount = %q", d.mount.Text)
	}
	d.selectDisk("logs")
	if want := "db" + fieldSeparator + "/srv/logs\nweb" + fieldSeparator + "/mnt/lima-logs"; d.mount.Text != want {
		t.Errorf("mount points = %q, want %q", d.mount.Text, want)
	}
	d.selectDisk("data")
	assertShows(t, window, "Default mount point", "/mnt/lima-data")
}

func TestCreatingADisk(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)

	test.Tap(&d.newDisk.Button)
	assertShows(t, window, "New disk", "Size (GiB)", noDiskCommand)
	if !d.createConfirm.Disabled() || d.createSize.Text != "10" {
		t.Errorf("initial form: confirm disabled = %t, size = %q", d.createConfirm.Disabled(), d.createSize.Text)
	}

	for typed, want := range map[string]string{
		"data":    "A disk named data already exists.",
		"-bad":    "Use letters and numbers",
		"a/b":     "Use letters and numbers",
		"two one": "Use letters and numbers",
	} {
		d.createName.SetText(typed)
		assertShows(t, window, want)
		if !d.createConfirm.Disabled() {
			t.Errorf("Create enabled for %q", typed)
		}
		d.submitCreate()
	}
	d.createName.SetText("scratch")
	for _, size := range []string{"0", "", "1.5", "-2", "100001", "10GiB"} {
		d.createSize.SetText(size)
		assertShows(t, window, "Size must be a whole number of GiB")
		if !d.createConfirm.Disabled() {
			t.Errorf("Create enabled for size %q", size)
		}
	}
	d.createSize.SetText("5")
	assertShows(t, window, "limactl disk create scratch --size 5GiB")
	d.createName.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !dialogIsOpen(window) || len(fake.diskRequests) != 0 {
		t.Fatal("Enter created the disk")
	}

	test.Tap(&d.createConfirm.Button)

	if dialogIsOpen(window) || window.disking != nil {
		t.Error("the Disk Manager stayed open after Create")
	}
	if got := ranDisks(fake); !slices.Equal(got, []string{"Create scratch 05"}) {
		t.Fatalf("ran = %v", got)
	}
	openActivity(window)
	assertShows(t, window, "Disk", "scratch", "Create", "Created")
}

func TestCreatingADiskCancelReturnsToTheDetails(t *testing.T) {
	window := openWindow(t, diskServices())
	d := openDisks(t, window)
	d.selectDisk("data")
	test.Tap(&d.newDisk.Button)
	d.createName.SetText("x")
	test.Tap(&d.createCancel.Button)
	assertShows(t, window, "/mnt/lima-data")
	assertHides(t, window, "Size (GiB)")
}

func TestCreateWarnsAboutFreeSpace(t *testing.T) {
	fake := diskServices()
	fake.host.FreeDiskGiB = 20
	window := openWindow(t, fake)
	d := openDisks(t, window)
	test.Tap(&d.newDisk.Button)
	d.createName.SetText("big")
	d.createSize.SetText("50")
	assertShows(t, window, "larger than the free space")
	// It warns without preventing the creation: the disk only grows as it is used.
	if d.createConfirm.Disabled() {
		t.Error("the warning prevented the creation")
	}
}

func TestResizingADisk(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.selectDisk("data")

	test.Tap(&d.resize.Button)
	assertShows(t, window, "Resize disk data", "2 GiB", resizeNote)
	if d.resizeSize.Text != "3" || d.resizeConfirm.Disabled() {
		t.Errorf("initial = %q, disabled = %t", d.resizeSize.Text, d.resizeConfirm.Disabled())
	}
	for _, size := range []string{"2", "1", "0", "", "x", "100001"} {
		d.resizeSize.SetText(size)
		assertShows(t, window, "Size must be a whole number of GiB, 3 or more")
		if !d.resizeConfirm.Disabled() {
			t.Errorf("Resize enabled for %q", size)
		}
	}
	d.resizeSize.SetText("8")
	assertShows(t, window, "limactl disk resize data --size 8GiB")
	d.resizeSize.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(fake.diskRequests) != 0 {
		t.Fatal("Enter resized the disk")
	}

	test.Tap(&d.resizeConfirm.Button)

	if dialogIsOpen(window) || !slices.Equal(ranDisks(fake), []string{"Resize data 08"}) {
		t.Errorf("open = %t, ran = %v", dialogIsOpen(window), ranDisks(fake))
	}
	if fake.disks[0].Size != 8*gib {
		t.Errorf("size = %d", fake.disks[0].Size)
	}
}

func TestResizeMinimumRoundsUpFractions(t *testing.T) {
	fake := diskServices()
	fake.disks = []lima.Disk{{Name: "small", Size: 512 << 20}}
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.selectDisk("small")
	test.Tap(&d.resize.Button)
	assertShows(t, window, "512 MiB")
	if d.resizeSize.Text != "1" {
		t.Errorf("minimum = %q", d.resizeSize.Text)
	}
}

func TestDeletingADiskNeedsItsName(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.selectDisk("data")

	test.Tap(&d.remove.Button)
	c := window.diskConfirm
	if c == nil {
		t.Fatal("no confirmation")
	}
	assertShows(t, window, "Delete disk data?", "This cannot be undone.", "limactl disk delete data")
	assertHides(t, window, "--force")
	if !c.confirm.Disabled() || window.window.Canvas().Focused() != c.entry {
		t.Error("the confirmation should start disabled with the name field focused")
	}
	for _, typed := range []string{"Data", "data ", "dat"} {
		c.entry.SetText(typed)
		if !c.confirm.Disabled() {
			t.Errorf("Delete enabled for %q", typed)
		}
	}
	c.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(fake.diskRequests) != 0 {
		t.Fatal("Enter deleted the disk")
	}

	// Cancelling leaves the Disk Manager as it was.
	c.cancel.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if window.diskConfirm != nil || window.disking != d || len(fake.diskRequests) != 0 {
		t.Fatal("cancel changed something")
	}
	if window.window.Canvas().Focused() != d.remove {
		t.Error("cancelling Delete did not return focus to the disk's Delete button")
	}

	test.Tap(&d.remove.Button)
	c = window.diskConfirm
	c.entry.SetText("data")
	test.Tap(&c.confirm.Button)

	if dialogIsOpen(window) || window.disking != nil || !slices.Equal(ranDisks(fake), []string{"Delete data"}) {
		t.Errorf("open = %t, ran = %v", dialogIsOpen(window), ranDisks(fake))
	}
	if len(fake.disks) != 3 {
		t.Errorf("disks = %v", fake.disks)
	}
}

func TestUnlockingAnOrphanLock(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.selectDisk("old")

	test.Tap(&d.unlock.Button)
	c := window.diskConfirm
	assertShows(t, window, "Unlock disk old?", unlockWarning, "limactl disk unlock old")
	if window.window.Canvas().Focused() != c.cancel {
		t.Error("Cancel should have the focus")
	}
	test.Tap(c.cancel)
	if window.window.Canvas().Focused() != d.unlock {
		t.Error("cancelling Unlock did not return focus to the disk's Unlock button")
	}

	test.Tap(d.unlock)
	c = window.diskConfirm
	test.Tap(&c.confirm.Button)

	if !slices.Equal(ranDisks(fake), []string{"Unlock old"}) || dialogIsOpen(window) {
		t.Errorf("ran = %v", ranDisks(fake))
	}
	if fake.disks[2].Instance != "" {
		t.Error("the lock is still there")
	}
}

// A listing newer than the screen proves that what was offered is no longer true.
func TestDiskActionIsDiscardedWhenTheStateChanged(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.selectDisk("data")
	test.Tap(&d.remove.Button)
	c := window.diskConfirm
	c.entry.SetText("data")
	// Meanwhile, the instance "web" started with the disk.
	fake.disks[0].Instance = "web"

	test.Tap(&c.confirm.Button)

	if len(fake.diskRequests) != 0 {
		t.Fatalf("ran %v on a locked disk", ranDisks(fake))
	}
	openActivity(window)
	assertShows(t, window, "Disk", "Warning")
	operation, ok := window.tracker.LastFailure()
	if !ok || operation.State != inventory.StateDiscarded || !strings.Contains(operation.Result.Message, "in use by web") {
		t.Errorf("operation = %+v, %t", operation, ok)
	}
}

func TestDiskCommandsAreListed(t *testing.T) {
	window := openWindow(t, diskServices())
	d := openDisks(t, window)
	d.selectDisk("data")
	test.Tap(&d.cli.Button)
	assertShows(t, window, "CLI commands for disk data", "limactl disk delete data", "limactl disk resize data --size 3GiB")
	assertHides(t, window, "--force")
	pressKey(window, fyne.KeyEscape)
	if window.window.Canvas().Focused() != d.cli {
		t.Error("closing CLI commands did not return focus to the disk's CLI button")
	}
}

func TestDisksDialogClosesWhenTheEnvironmentChanges(t *testing.T) {
	window := openWindow(t, diskServices())
	openDisks(t, window)
	window.discover()
	if window.disking != nil || dialogIsOpen(window) {
		t.Error("the Disk Manager stayed open")
	}
}

func TestDisksFitTheSmallestWindow(t *testing.T) {
	for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
		fake := diskServices()
		window := openWindow(t, fake)
		window.window.Resize(size)
		d := openDisks(t, window)
		d.selectDisk("data")
		driver := fyne.CurrentApp().Driver()
		for name, button := range map[string]fyne.CanvasObject{
			"resize": &d.resize.Button, "delete": &d.remove.Button, "cli": &d.cli.Button,
			"new": &d.newDisk.Button, "close": &d.closer.Button,
		} {
			pos, buttonSize := driver.AbsolutePositionForObject(button), button.Size()
			if pos.X < 0 || pos.Y < 0 || pos.X+buttonSize.Width > size.Width || pos.Y+buttonSize.Height > size.Height {
				t.Errorf("%v: %s at %v with size %v is outside the window", size, name, pos, buttonSize)
			}
		}
		test.Tap(&d.newDisk.Button)
		for name, button := range map[string]fyne.CanvasObject{"create": &d.createConfirm.Button, "cancel": &d.createCancel.Button} {
			pos, buttonSize := driver.AbsolutePositionForObject(button), button.Size()
			if pos.X+buttonSize.Width > size.Width || pos.Y+buttonSize.Height > size.Height {
				t.Errorf("%v: %s at %v with size %v is outside the window", size, name, pos, buttonSize)
			}
		}
	}
}

func TestDiskOperationsAreLogged(t *testing.T) {
	var out strings.Builder
	fake := diskServices()
	fake.logger = slog.New(slog.NewTextHandler(&out, nil))
	window := openWindow(t, fake)
	d := openDisks(t, window)
	test.Tap(&d.newDisk.Button)
	d.createName.SetText("logged")
	test.Tap(&d.createConfirm.Button)
	if log := out.String(); !strings.Contains(log, "type=disk") || !strings.Contains(log, "logged") ||
		!strings.Contains(log, "action=Create") {
		t.Errorf("log = %s", log)
	}
}

// The Disk Manager, its forms and the Edit dialog with disks fit the supported
// windows in both themes (FR-020).
func TestDiskDialogsFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			window := openWindow(t, diskServices())
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)

			// assertDialogFits measures against the smallest window.
			fits := func() {
				if size.Width == minimumWidth {
					assertDialogFits(t, window)
				}
			}
			d := openDisks(t, window)
			d.selectDisk("old")
			fits()
			test.Tap(&d.newDisk.Button)
			fits()
			d.close()

			// The form of Edit scrolls; its Save and Cancel stay in view.
			e := openEdit(t, window, "db")
			for name, button := range map[string]*keyButton{"save": e.confirm, "cancel": e.cancel} {
				pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
				if end := pos.Add(button.Size()); end.X > size.Width || end.Y > size.Height {
					t.Errorf("%s %v: %s ends at %v", choice, size, name, end)
				}
			}
			pressKey(window, fyne.KeyEscape)
		}
	}
}

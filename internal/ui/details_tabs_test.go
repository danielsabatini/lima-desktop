package ui

import (
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// tabServices has "db" (stopped) with two disks and two shared folders, and
// "web" (running) without any.
func tabServices() *fakeServices {
	fake := runningAndStopped()
	db := &fake.instances[0]
	db.AdditionalDisksKnown, db.MountsKnown = true, true
	db.AdditionalDisks = []lima.AdditionalDisk{
		{Name: "data"}, {Name: "logs", MountPoint: "/srv/logs"}, {Name: "raw", NotMounted: true},
	}
	db.Mounts = []lima.Mount{{Location: "~"}, {Location: "/tmp/lima", Writable: true}}
	web := &fake.instances[1]
	web.AdditionalDisksKnown, web.MountsKnown = true, true
	return fake
}

func openStorage(window *Window) {
	test.Tap(&window.details.tabs.button(tabStorage).Button)
}

func TestDetailsStartOnTheOverview(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")

	assertShows(t, window, "Overview", "Storage (4)", "Guest OS", "Architecture", "Virtualization driver",
		"Guest user", "Deletion protection", "Directory", "Display", "Shell", "Console", "CLI")
	assertHides(t, window, "Additional disks", "Shared folders")
	if window.details.tabs.selected != tabOverview {
		t.Error("the overview is not selected")
	}
	if !window.details.tabs.marks[tabOverview].selected || window.details.tabs.marks[tabStorage].selected {
		t.Error("the mark is not under the current tab")
	}
}

func TestDetailsDisplayValue(t *testing.T) {
	for display, want := range map[string]string{"": "None", "none": "None", "vnc": "VNC", "gtk": "gtk"} {
		if got := formatDisplay(lima.Instance{Display: display}); got != want {
			t.Errorf("formatDisplay(%q) = %q, want %q", display, got, want)
		}
	}
}

// An instance with the vz driver shows its display in a window that Lima opens,
// and "vz" or "default" alone say nothing to the user.
func TestDetailsDisplayValueOfVZ(t *testing.T) {
	for _, test := range []struct{ vmType, display, want string }{
		{"vz", "vz", "Lima window"},
		{"vz", "default", "Lima window"},
		{"vz", "none", "None"},
		{"vz", "", "None"},
		{"vz", "vnc", "VNC"},
		{"qemu", "vnc", "VNC"},
		{"qemu", "vz", "vz"},
	} {
		got := formatDisplay(lima.Instance{VMType: test.vmType, Display: test.display})
		if got != test.want {
			t.Errorf("formatDisplay(%s, %q) = %q, want %q", test.vmType, test.display, got, test.want)
		}
	}
}

func TestStorageTabShowsDisksFoldersAndSnapshots(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")
	openStorage(window)

	assertShows(t, window, "Root disk", "Boot | /", "Snapshots", "Additional disks",
		"data | /mnt/lima-data", "logs | /srv/logs", "raw | Not mounted",
		"Shared folders", "~ | Read only", "/tmp/lima | Read and write", "Shell", "CLI")
	assertHides(t, window, "Guest OS", "Virtualization driver")
	if !window.details.tabs.marks[tabStorage].selected {
		t.Error("the mark did not move")
	}
}

// The tab stays when the selection changes, with the data of the new instance.
func TestStorageTabIsKeptAcrossInstances(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")
	openStorage(window)

	selectInstance(t, window, "web")

	if window.details.tabs.selected != tabStorage {
		t.Fatal("the tab changed with the selection")
	}
	assertShows(t, window, "Additional disks", noneText)
	// The root disk is always there.
	assertShows(t, window, "Storage (1)")
	assertHides(t, window, "data |")
	window.refresh()
	if window.details.tabs.selected != tabStorage {
		t.Error("an update changed the tab")
	}
}

// What Lima did not report is never shown as absent.
func TestStorageTabTellsUnknownFromNone(t *testing.T) {
	fake := tabServices()
	fake.instances[0].AdditionalDisksKnown = false
	fake.instances[0].MountsKnown = false
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	openStorage(window)

	if got := window.details.storage.disks.Text; got != notAvailable {
		t.Errorf("disks = %q", got)
	}
	if got := window.details.storage.folders.Text; got != notAvailable {
		t.Errorf("folders = %q", got)
	}
	assertHides(t, window, "Storage (")
}

func TestDetailsTabsWorkFromTheKeyboard(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")
	storage := window.details.tabs.button(tabStorage)
	window.window.Canvas().Focus(storage)

	storage.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if window.details.tabs.selected != tabStorage {
		t.Fatal("Enter did not select the tab")
	}
	overview := window.details.tabs.button(tabOverview)
	window.window.Canvas().Focus(overview)
	overview.TypedRune(' ')
	overview.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if window.details.tabs.selected != tabOverview {
		t.Error("Space did not select the tab")
	}
}

// The frame has the height of the overview in both tabs, long lists scroll
// inside it, and everything above the information stays on screen (FR-008).
func TestDetailsTabsFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			fake := tabServices()
			for i := range 30 {
				fake.instances[0].AdditionalDisks = append(fake.instances[0].AdditionalDisks,
					lima.AdditionalDisk{Name: "a-disk-with-a-rather-long-name-" + strconv.Itoa(i)})
			}
			window := openWindow(t, fake)
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			selectInstance(t, window, "db")
			window.details.relayout()
			before := window.details.others.MinSize().Height
			assertDetailsFit(t, window, string(choice)+" overview")

			openStorage(window)
			assertDetailsFit(t, window, string(choice)+" storage")
			if after := window.details.others.MinSize().Height; after != before {
				t.Errorf("%s %v: height changed from %v to %v", choice, size, before, after)
			}
		}
	}
}

// The first line of the current tab does not touch the tabs.
func TestDetailsTabsLeaveRoomAboveTheContent(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")
	driver := fyne.CurrentApp().Driver()
	bar, body := window.details.tabs.bar, window.details.tabs.body
	end := driver.AbsolutePositionForObject(bar).Y + bar.Size().Height
	if gap := driver.AbsolutePositionForObject(body).Y - end; gap < 0 {
		t.Errorf("gap = %v", gap)
	}
}

func TestSnapshotsButtonStaysHighlightedOnTheOverview(t *testing.T) {
	fake := snapshotServices("one")
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	if window.details.tabs.selected != tabOverview || window.details.snapshots.Text != "1" {
		t.Fatalf("tab = %v, snapshots = %q", window.details.tabs.selected, window.details.snapshots.Text)
	}
	if window.actions.snapshots.Importance != widget.HighImportance {
		t.Error("the Snapshots button is not highlighted")
	}
}

// The first line has the root disk, the snapshots and the shared folders, and
// the additional disks come below.
func TestStorageTabLayout(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "db")
	openStorage(window)
	driver := fyne.CurrentApp().Driver()
	position := driver.AbsolutePositionForObject
	storage := window.details.storage
	root, snapshots := position(storage.root), position(window.details.snapshots)
	folders, disks := position(storage.folders), position(storage.disks)

	if root.Y != snapshots.Y || root.Y != folders.Y || root.X >= snapshots.X || snapshots.X >= folders.X {
		t.Errorf("first line = %v, %v, %v", root, snapshots, folders)
	}
	if disks.X != root.X || disks.Y <= root.Y {
		t.Errorf("additional disks = %v, root disk = %v", disks, root)
	}
	assertHides(t, window, "64.0 GiB | ", "Boot | 64.0 GiB")
}

// The root disk is named the same whatever Lima reports of its size.
func TestRootDiskTextDoesNotDependOnTheSize(t *testing.T) {
	window := openWindow(t, &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		{Name: "bare", State: lima.StateStopped},
	}})
	selectInstance(t, window, "bare")
	openStorage(window)

	if got := window.details.storage.root.Text; got != "Boot | /" {
		t.Errorf("root disk = %q", got)
	}
}

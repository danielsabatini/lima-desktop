package ui

import (
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

// diskCheck finds the check box of a disk in the Edit dialog.
func diskCheck(t *testing.T, d *editDialog, label string) *keyCheck {
	t.Helper()
	for _, check := range d.diskChecks {
		if check.Text == label {
			return check
		}
	}
	t.Fatalf("no disk check box %q", label)
	return nil
}

func TestEditListsTheDisksOfLima(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)

	assertShows(t, window, "Additional disks", "data", "logs", "old", "cache", diskFormatNote)
	for label, want := range map[string]bool{"data": false, "logs": false, "old": false, "cache": true} {
		if got := diskCheck(t, d, label).Checked; got != want {
			t.Errorf("%s checked = %t", label, got)
		}
	}
	if !d.confirm.Disabled() {
		t.Error("Save enabled without a change")
	}
	if fake.diskListings == 0 {
		t.Error("the disks were not read")
	}
}

func TestEditAttachesAndDetachesDisks(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)

	d.diskChecks[0].SetChecked(!d.diskChecks[0].Checked) // data: attach
	diskCheck(t, d, "cache").SetChecked(false)           // cache: detach

	d.sections.Select(3)
	assertShows(t, window, `--set '.additionalDisks = (.additionalDisks // []) + [{"name": "data"}]'`,
		`--set 'del(.additionalDisks[] | select(. == "cache" or .name == "cache"))'`)
	if d.confirm.Disabled() {
		t.Fatal("Save disabled with changes")
	}
	d.submit()

	if len(fake.edited) != 1 {
		t.Fatalf("edited = %v", fake.edited)
	}
	request := fake.edited[0]
	if !slices.Equal(request.AttachDisks, []string{"data"}) || !slices.Equal(request.DetachDisks, []string{"cache"}) {
		t.Errorf("request = %+v", request)
	}
	// Only what changed is sent: nothing else about the disks.
	if request.CPUs != nil || request.NewName != "" {
		t.Errorf("request = %+v", request)
	}
	if got := window.store.Snapshot().Instances[0].AdditionalDisks; len(got) != 1 || got[0].Name != "data" {
		t.Errorf("disks after = %v", got)
	}
	openActivity(window)
	assertShows(t, window, "Edited")
}

func TestEditCombinesDisksWithOtherChanges(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.name.SetText("db2")
	d.sections.Select(1)
	d.diskChecks[0].SetChecked(true)
	d.sections.Select(3)
	assertShows(t, window, "limactl rename --set")
	d.submit()
	request := fake.edited[0]
	if request.NewName != "db2" || !slices.Equal(request.AttachDisks, []string{"data"}) {
		t.Errorf("request = %+v", request)
	}
}

func TestEditShowsAMissingDiskSoItCanBeDetached(t *testing.T) {
	fake := diskServices()
	fake.instances[0].AdditionalDisks = append(fake.instances[0].AdditionalDisks, lima.AdditionalDisk{Name: "ghost"})
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)

	assertShows(t, window, "ghost (missing)")
	missing := diskCheck(t, d, "ghost (missing)")
	if !missing.Checked {
		t.Error("the missing disk should show as attached")
	}
	missing.SetChecked(false)
	d.submit()
	if request := fake.edited[0]; !slices.Equal(request.DetachDisks, []string{"ghost"}) || len(request.AttachDisks) != 0 {
		t.Errorf("request = %+v", request)
	}
}

// Without a reading of the disks nothing is known to attach or detach: the
// disks of the instance must stay as they are.
func TestEditKeepsTheDisksWhenTheyCannotBeRead(t *testing.T) {
	fake := diskServices()
	fake.diskListErr = &lima.Error{Context: "list disks", Cause: "limactl did not answer in time"}
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)

	assertShows(t, window, diskReadFailure)
	if len(d.diskChecks) != 0 {
		t.Error("check boxes offered without a listing")
	}
	if !d.confirm.Disabled() {
		t.Error("Save enabled without a change")
	}
	d.sections.Select(0)
	d.cpus.SetText("3")
	d.submit()
	if len(fake.edited) != 1 || len(fake.edited[0].AttachDisks) != 0 || len(fake.edited[0].DetachDisks) != 0 {
		t.Errorf("edited = %+v", fake.edited)
	}
}

func TestEditWithoutAnyDisk(t *testing.T) {
	fake := diskServices()
	fake.disks = nil
	fake.instances[0].AdditionalDisks = nil
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)
	assertShows(t, window, noLimaDisks)
}

func TestEditDoesNotTouchDisksWhenLimaDoesNotReportThem(t *testing.T) {
	fake := diskServices()
	fake.instances[0].AdditionalDisksKnown = false
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(1)
	assertShows(t, window, unknownDisksNote)
	for _, check := range d.diskChecks {
		if !check.Disabled() {
			t.Errorf("%s can be changed", check.Text)
		}
	}
}

// A disk deleted after the dialog read it cannot be attached.
func TestEditDiscardsAnAttachOfADeletedDisk(t *testing.T) {
	fake := diskServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.diskChecks[0].SetChecked(true)
	fake.disks = nil

	d.submit()

	if len(fake.edited) != 0 {
		t.Fatalf("attached a deleted disk: %v", fake.edited)
	}
	operation, ok := window.tracker.LastFailure()
	if !ok || !strings.Contains(operation.Result.Message, "no longer exists") {
		t.Errorf("operation = %+v, %t", operation, ok)
	}
}

// The disks are shown by the Storage tab, not among the notes (019 FR-007).
func TestInstanceNotesDoNotListTheDisks(t *testing.T) {
	instance := lima.Instance{
		Name: "db", State: lima.StateStopped, OS: "Linux", AdditionalDisksKnown: true,
		AdditionalDisks: []lima.AdditionalDisk{{Name: "data"}},
	}
	if got := instanceNotes(instance, false); strings.Contains(got, "Additional disks") || strings.Contains(got, "data") {
		t.Errorf("notes = %s", got)
	}
}

// The boot disk is shown with the others and can never be detached.
func TestEditShowsTheRootDisk(t *testing.T) {
	window := openWindow(t, diskServices())
	d := openEdit(t, window, "db")
	d.sections.Select(1)
	assertShows(t, window, disksSectionLabel, "Root disk (boot) | 20.0 GiB", rootDiskNote, "Additional disks")
	if !d.rootDisk.Checked || !d.rootDisk.Disabled() {
		t.Error("the root disk can be detached")
	}
	if slices.Contains(d.diskNames, rootDiskLabel) {
		t.Error("the root disk is offered as an additional disk")
	}
}

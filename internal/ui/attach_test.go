package ui

import (
	"strings"
	"testing"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const longDisk = "longdiskname1"

// sharedServices has "data" attached to "web" only, "cache" attached to both
// instances and a free disk with a long name.
func sharedServices() *fakeServices {
	fake := diskServices()
	fake.instances[1].AdditionalDisks = []lima.AdditionalDisk{{Name: "data"}, {Name: "cache"}}
	fake.disks = append(fake.disks, lima.Disk{Name: longDisk, Size: gib})
	return fake
}

func TestEditDoesNotAttachADiskOfAnotherInstance(t *testing.T) {
	window := openWindow(t, sharedServices())
	d := openEdit(t, window, "db")

	taken := diskCheck(t, d, "data (attached to web)")
	if !taken.Disabled() || taken.Checked {
		t.Errorf("data: disabled = %t, checked = %t", taken.Disabled(), taken.Checked)
	}
	// A disk already shared can only be understood and detached.
	shared := diskCheck(t, d, "cache (also attached to web)")
	if shared.Disabled() || !shared.Checked {
		t.Errorf("cache: disabled = %t, checked = %t", shared.Disabled(), shared.Checked)
	}
	// Lima 2.3.0 accepts long names.
	if diskCheck(t, d, longDisk).Disabled() {
		t.Error("a long name is refused with Lima 2.3.0")
	}
	shared.SetChecked(false)
	d.submit()
	if got := window.store.Snapshot().Instances[0].AdditionalDisks; len(got) != 0 {
		t.Errorf("db disks = %v", got)
	}
}

func TestEditWithOldLimaRefusesLongNames(t *testing.T) {
	fake := sharedServices()
	fake.env.LimaVersion = "v2.2.1"
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	check := diskCheck(t, d, longDisk+" (name too long for Lima before 2.3.0)")
	if !check.Disabled() {
		t.Error("a long name can be attached")
	}
}

func TestEditWithOldLimaCanDetachALongName(t *testing.T) {
	fake := sharedServices()
	fake.env.LimaVersion = "v2.0.0"
	fake.instances[0].AdditionalDisks = []lima.AdditionalDisk{{Name: longDisk}}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	assertShows(t, window, "can format the disk "+longDisk+" at every boot")

	d := openEdit(t, window, "db")
	check := diskCheck(t, d, longDisk+" (name too long for Lima before 2.3.0)")
	if check.Disabled() || !check.Checked {
		t.Fatal("the attached disk cannot be detached")
	}
	check.SetChecked(false)
	d.submit()
	if len(fake.edited) != 1 || len(fake.edited[0].DetachDisks) != 1 {
		t.Errorf("edited = %+v", fake.edited)
	}
}

func TestNotesWarnAboutASharedDisk(t *testing.T) {
	window := openWindow(t, sharedServices())
	selectInstance(t, window, "db")
	assertShows(t, window, "The disk cache is also attached to web")
	assertHides(t, window, "at every boot")
}

func TestNewDiskLimitsTheNameWithOldLima(t *testing.T) {
	fake := diskServices()
	fake.env.LimaVersion = "v2.0.0"
	window := openWindow(t, fake)
	d := openDisks(t, window)
	d.showCreate()

	d.createName.SetText(longDisk)
	assertShows(t, window, "Use 11 characters at most")
	if !d.createConfirm.Disabled() {
		t.Error("Create enabled for a long name")
	}
	d.createName.SetText("short")
	if d.createConfirm.Disabled() {
		t.Error("Create disabled for a short name")
	}
}

func TestCloneIsUnavailableWithAdditionalDisks(t *testing.T) {
	fake := diskServices()
	fake.env.LimaVersion = "v2.0.0"
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	if !window.actions.clone.Disabled() {
		t.Error("Clone enabled with an additional disk")
	}
	if !strings.Contains(window.actions.reasons.Text, inventory.CloneDisksReason) {
		t.Errorf("reasons = %q", window.actions.reasons.Text)
	}
}

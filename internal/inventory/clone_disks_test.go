package inventory

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestCloneReservesItsDiskNames(t *testing.T) {
	h := newHarness()
	fake := clonable(lima.StateStopped)
	request := cloneRequest(fake, fake.copyAs("copy", nil))
	request.CloneDisks = []lima.DiskCopy{{Source: "data", Target: "data-copy"}}
	if _, err := h.tracker.Start(request); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"data", "data-copy"} {
		if !h.tracker.ActiveDisk(name) {
			t.Errorf("%s is not reserved", name)
		}
		if _, err := h.tracker.Start(h.diskRequest(&fakeDisks{}, fake, lima.ActionDelete, name)); !errors.Is(err, ErrOperationInProgress) {
			t.Errorf("Start(delete %s) = %v", name, err)
		}
	}
}

func TestCloneRejectsDisksAddedAfterOpeningTheDialog(t *testing.T) {
	h := newHarness()
	fake := clonable(lima.StateStopped)
	request := cloneRequest(fake, fake.copyAs("copy", nil))
	fake.instances[0].AdditionalDisks = attached("data")
	got := h.perform(t, request)
	if got.State != StateDiscarded || len(fake.ran) != 0 {
		t.Errorf("state = %s; ran %v", got.State, fake.ran)
	}
}

func TestCloneWithDisksNeedsLima230(t *testing.T) {
	instance := knownInstance("dev", "data")
	for version, allowed := range map[string]bool{"v2.3.0": true, "2.4.0": true, "v2.2.1": false, "": false} {
		env := environment.Environment{Readiness: environment.Ready, LimaVersion: version}
		got := CheckAction(env, instance, "", lima.ActionClone)
		if got.Allowed != allowed || (!allowed && got.Reason != CloneDisksReason) {
			t.Errorf("%q: %+v", version, got)
		}
	}
}

func TestCloneDisks(t *testing.T) {
	source := lima.Instance{
		Name: "vm", AdditionalDisksKnown: true,
		AdditionalDisks: []lima.AdditionalDisk{{Name: "data"}, {Name: "opts", MountPoint: "/srv/opts"}},
	}
	disks := []lima.Disk{{Name: "data", Size: 1 << 30}, {Name: "opts", Size: 2 << 30}, {Name: "data-lab-3"}}
	copies, size, problem := CloneDisks(source, "lab-3", disks, []lima.Instance{source})
	want := []lima.DiskCopy{
		{Source: "data", Target: "data-lab-3-2", MountPoint: "/mnt/lima-data"},
		{Source: "opts", Target: "opts-lab-3", MountPoint: "/srv/opts"},
	}
	if problem != "" || !slices.Equal(copies, want) || size != 3<<30 {
		t.Errorf("CloneDisks() = %+v, %d, %q", copies, size, problem)
	}
}

func TestCloneDiskNamesFitTheLimit(t *testing.T) {
	long := strings.Repeat("d", 40)
	newName := strings.Repeat("n", 40)
	source := lima.Instance{Name: "vm", AdditionalDisksKnown: true, AdditionalDisks: []lima.AdditionalDisk{{Name: long}}}
	disks := []lima.Disk{{Name: long}}
	copies, _, problem := CloneDisks(source, newName, disks, nil)
	if problem != "" || len(copies) != 1 {
		t.Fatalf("CloneDisks() = %+v, %q", copies, problem)
	}
	got := copies[0].Target
	if len(got) > 76 || !strings.HasSuffix(got, "-"+newName) || lima.ValidateName(got) != nil {
		t.Errorf("target = %q (%d)", got, len(got))
	}
	// A separator never ends the shortened part.
	source.AdditionalDisks[0].Name = "abc-defg"
	disks[0].Name = "abc-defg"
	copies, _, _ = CloneDisks(source, strings.Repeat("n", 72), disks, nil)
	if got := copies[0].Target; lima.ValidateName(got) != nil || len(got) > 76 {
		t.Errorf("target = %q", got)
	}
	// Nothing of the disk fits.
	if _, _, problem := CloneDisks(source, strings.Repeat("n", 75), disks, nil); problem == "" {
		t.Error("an impossible name was accepted")
	}
}

func TestCloneDisksProblems(t *testing.T) {
	source := knownInstance("vm", "data")
	for name, test := range map[string]struct {
		disks     []lima.Disk
		instances []lima.Instance
		mount     string
		want      string
	}{
		"missing":       {nil, nil, "", "The disk data no longer exists"},
		"shared":        {[]lima.Disk{{Name: "data"}}, []lima.Instance{knownInstance("other", "data")}, "", "also attached to other"},
		"other unknown": {[]lima.Disk{{Name: "data"}}, []lima.Instance{{Name: "other"}}, "", "may be attached to other"},
	} {
		instance := source
		instance.AdditionalDisks = []lima.AdditionalDisk{{Name: "data", MountPoint: test.mount}}
		instances := append([]lima.Instance{instance}, test.instances...)
		_, _, problem := CloneDisks(instance, "lab-3", test.disks, instances)
		if !strings.Contains(problem, test.want) {
			t.Errorf("%s: %q", name, problem)
		}
	}
}

func diskCloneHarness(t *testing.T, change func(*fakeLima, *fakeDisks)) (Operation, *fakeDisks) {
	t.Helper()
	h := newHarness()
	fake := clonable(lima.StateStopped)
	fake.instances[0].AdditionalDisks = attached("data")
	disks := &fakeDisks{disks: []lima.Disk{{Name: "data", Size: 1 << 30}}}
	copies := []lima.DiskCopy{{Source: "data", Target: "data-copy", MountPoint: "/mnt/lima-data"}}
	request := cloneRequest(fake, fake.copyAs("copy", func(copied *lima.Instance) {
		copied.AdditionalDisks = []lima.AdditionalDisk{{Name: "data-copy", MountPoint: "/mnt/lima-data"}}
	}))
	request.Env.LimaVersion = "v2.3.0"
	request.Disks, request.CloneDisks = disks.list, copies
	request.Confirm = ConfirmClone(fake.instances[0], copies...)
	if change != nil {
		change(fake, disks)
	}
	return h.perform(t, request), disks
}

func TestCloneWithDisksSucceeds(t *testing.T) {
	got, _ := diskCloneHarness(t, nil)
	if got.State != StateSucceeded {
		t.Errorf("operation = %+v", got.Result)
	}
}

func TestCloneWithDisksIsRevalidated(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*fakeLima, *fakeDisks)
		want   string
	}{
		"copy name taken": {func(_ *fakeLima, d *fakeDisks) {
			d.disks = append(d.disks, lima.Disk{Name: "data-copy"})
		}, "data-copy already exists"},
		"source gone": {func(_ *fakeLima, d *fakeDisks) { d.disks = nil }, "data no longer exists"},
		"disks changed": {func(f *fakeLima, _ *fakeDisks) {
			f.instances[0].AdditionalDisks = attached("data", "more")
		}, "attached disks changed"},
		"shared meanwhile": {func(f *fakeLima, _ *fakeDisks) {
			f.instances = append(f.instances, knownInstance("other", "data"))
		}, "also attached to other"},
		"unreadable": {func(_ *fakeLima, d *fakeDisks) { d.listErr = errDown }, "down"},
	} {
		got, disks := diskCloneHarness(t, test.change)
		if got.State != StateDiscarded || !strings.Contains(got.Result.Message, test.want) || len(disks.ran) != 0 {
			t.Errorf("%s: state = %s, message = %q", name, got.State, got.Result.Message)
		}
	}
}

// The copy must use its own disks, not those of the source.
func TestCloneWithDisksConfirmsTheCopies(t *testing.T) {
	source := knownInstance("vm", "data")
	copies := []lima.DiskCopy{{Source: "data", Target: "data-copy", MountPoint: "/mnt/lima-data"}}
	confirm := ConfirmClone(source, copies...)
	if confirm(knownInstance("copy", "data"), true) {
		t.Error("a copy that shares the disk was confirmed")
	}
	right := knownInstance("copy", "data-copy")
	right.AdditionalDisks[0].MountPoint = "/mnt/lima-data"
	if !confirm(right, true) {
		t.Error("the right copy was not confirmed")
	}
	if confirm(lima.Instance{Name: "copy"}, true) {
		t.Error("a copy without reported disks was confirmed")
	}
}

func TestFailedCloneWithDisksKeepsTheDiskAdvice(t *testing.T) {
	h := newHarness()
	fake := clonable(lima.StateStopped)
	request := cloneRequest(fake, func() error {
		fake.instances = append(fake.instances, lima.Instance{Name: "copy", State: lima.StateStopped})
		return &lima.Error{Cause: "boom", SuggestedAction: "Delete the copied disk data-copy in Disks before trying again"}
	})
	got := h.perform(t, request)
	if !strings.Contains(got.Result.SuggestedAction, "incomplete instance copy") ||
		!strings.Contains(got.Result.SuggestedAction, "data-copy") {
		t.Errorf("suggestion = %q", got.Result.SuggestedAction)
	}
}

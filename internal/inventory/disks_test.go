package inventory

import (
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestReferencingInstances(t *testing.T) {
	instances := []lima.Instance{
		{Name: "b", AdditionalDisks: []lima.AdditionalDisk{{Name: "data"}, {Name: "x"}}},
		{Name: "a", AdditionalDisks: []lima.AdditionalDisk{{Name: "data", MountPoint: "/srv"}}},
		{Name: "c", AdditionalDisks: []lima.AdditionalDisk{{Name: "other"}}},
		{Name: "d"},
	}
	if got := ReferencingInstances("data", instances); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("ReferencingInstances() = %v", got)
	}
	if got := ReferencingInstances("none", instances); len(got) != 0 {
		t.Errorf("ReferencingInstances(none) = %v", got)
	}
}

func TestMinimumDiskResizeGiB(t *testing.T) {
	const gib = int64(1) << 30
	for size, want := range map[int64]int{
		-5: 1, 0: 1, 512: 1, 512 << 20: 1, gib: 2, gib + 1: 2, 3 * gib / 2: 2, 2 * gib: 3, 10 * gib: 11,
	} {
		if got := MinimumDiskResizeGiB(size); got != want {
			t.Errorf("MinimumDiskResizeGiB(%d) = %d, want %d", size, got, want)
		}
	}
}

func TestCheckDiskName(t *testing.T) {
	existing := []lima.Disk{{Name: "data"}}
	for typed, want := range map[string]string{
		"":                      "",
		"  ":                    "",
		" logs ":                "",
		"data":                  "A disk named data already exists.",
		"-bad":                  invalidDiskName,
		"a/b":                   invalidDiskName,
		"two one":               invalidDiskName,
		"ação":                  invalidDiskName,
		strings.Repeat("a", 77): invalidDiskName,
	} {
		if got := CheckDiskName(typed, existing, "2.3.0"); got != want {
			t.Errorf("CheckDiskName(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestParseDiskSize(t *testing.T) {
	for _, test := range []struct {
		text    string
		minimum int
		want    int
		problem bool
	}{
		{"10", 1, 10, false},
		{" 2 ", 2, 2, false},
		{"1", 1, 1, false},
		{"0", 1, 0, true},
		{"1", 2, 0, true},
		{"", 1, 0, true},
		{"1.5", 1, 0, true},
		{"1GiB", 1, 0, true},
		{"-3", 1, 0, true},
		{"100001", 1, 0, true},
		{"100000", 1, 100000, false},
	} {
		got, problem := ParseDiskSize(test.text, test.minimum)
		if got != test.want || (problem != "") != test.problem {
			t.Errorf("ParseDiskSize(%q, %d) = (%d, %q)", test.text, test.minimum, got, problem)
		}
	}
}

func diskView(instances ...lima.Instance) DiskView {
	return DiskView{Instances: instances, InstancesKnown: true}
}

func TestCheckDiskActionResize(t *testing.T) {
	free := lima.Disk{Name: "data", Size: 1 << 30}
	locked := lima.Disk{Name: "data", Size: 1 << 30, Instance: "dev"}
	check := func(disk lima.Disk, view DiskView) Availability {
		return CheckDiskAction(readyEnv(), disk, view, lima.ActionDiskResize)
	}
	if got := check(free, diskView()); !got.Allowed {
		t.Errorf("free disk: %+v", got)
	}
	// Lima resizes a locked disk without complaint: the application must not.
	if got := check(locked, diskView(lima.Instance{Name: "dev", State: lima.StateRunning})); got.Allowed ||
		!strings.Contains(got.Reason, "dev") {
		t.Errorf("locked disk: %+v", got)
	}
	// Instances are only needed by Delete and Unlock.
	if got := check(free, DiskView{}); !got.Allowed {
		t.Errorf("unknown instances: %+v", got)
	}
	// A size that cannot grow within the limit.
	huge := lima.Disk{Name: "data", Size: int64(lima.MaximumDiskGiB) << 30}
	if got := check(huge, diskView()); got.Allowed {
		t.Errorf("maximum disk: %+v", got)
	}
}

func TestCheckDiskActionDelete(t *testing.T) {
	free := lima.Disk{Name: "data"}
	check := func(disk lima.Disk, view DiskView) Availability {
		return CheckDiskAction(readyEnv(), disk, view, lima.ActionDelete)
	}
	if got := check(free, diskView(lima.Instance{Name: "dev"})); !got.Allowed {
		t.Errorf("unreferenced: %+v", got)
	}
	if got := check(lima.Disk{Name: "data", Instance: "dev"}, diskView()); got.Allowed ||
		!strings.Contains(got.Reason, "dev") {
		t.Errorf("locked: %+v", got)
	}
	// A stopped instance that attaches the disk would fail to start (FR-008).
	stopped := lima.Instance{
		Name: "old", State: lima.StateStopped, AdditionalDisks: []lima.AdditionalDisk{{Name: "data"}},
	}
	got := check(free, diskView(stopped))
	if got.Allowed || !strings.Contains(got.Reason, "old") || !strings.Contains(got.Reason, "Edit") {
		t.Errorf("referenced: %+v", got)
	}
	// Without a reliable list of instances, nothing proves the disk is free.
	if got := check(free, DiskView{}); got.Allowed {
		t.Errorf("unknown instances: %+v", got)
	}
}

func TestCheckDiskActionUnlock(t *testing.T) {
	locked := lima.Disk{Name: "data", Instance: "dev"}
	check := func(disk lima.Disk, view DiskView) Availability {
		return CheckDiskAction(readyEnv(), disk, view, lima.ActionDiskUnlock)
	}
	for state, allowed := range map[lima.State]bool{
		lima.StateStopped: true, lima.StateBroken: true, lima.StateRunning: false,
		lima.StateInstalling: false, lima.StateUnknown: false, lima.StateUninitialized: false,
	} {
		got := check(locked, diskView(lima.Instance{Name: "dev", State: state}))
		if got.Allowed != allowed {
			t.Errorf("instance %s: %+v", state, got)
		}
		if !allowed && !strings.Contains(got.Reason, "dev") {
			t.Errorf("instance %s: reason %q does not name the instance", state, got.Reason)
		}
	}
	// A lock left by an instance that no longer exists.
	if got := check(locked, diskView(lima.Instance{Name: "other"})); !got.Allowed {
		t.Errorf("orphan of a missing instance: %+v", got)
	}
	if got := check(lima.Disk{Name: "data"}, diskView()); got.Allowed {
		t.Errorf("unlocked disk: %+v", got)
	}
	if got := check(locked, DiskView{}); got.Allowed {
		t.Errorf("unknown instances: %+v", got)
	}
	busy := diskView(lima.Instance{Name: "dev", State: lima.StateStopped})
	busy.InstanceActive = true
	if got := check(locked, busy); got.Allowed {
		t.Errorf("instance with an operation: %+v", got)
	}
}

func TestCheckDiskActionCommonRules(t *testing.T) {
	disk := lima.Disk{Name: "data", Instance: "dev"}
	view := diskView(lima.Instance{Name: "dev", State: lima.StateStopped})
	for _, action := range []lima.Action{lima.ActionDiskResize, lima.ActionDelete, lima.ActionDiskUnlock} {
		notReady := environment.Environment{Readiness: environment.LimaMissing}
		if got := CheckDiskAction(notReady, disk, view, action); got.Allowed || got.Reason == "" {
			t.Errorf("%s without Lima: %+v", action, got)
		}
		busy := view
		busy.DiskActive = true
		if got := CheckDiskAction(readyEnv(), disk, busy, action); got.Allowed {
			t.Errorf("%s with an operation on the disk: %+v", action, got)
		}
		invalid := lima.Disk{Name: "--force"}
		if got := CheckDiskAction(readyEnv(), invalid, view, action); got.Allowed {
			t.Errorf("%s with an invalid name: %+v", action, got)
		}
	}
	if got := CheckDiskAction(readyEnv(), disk, view, lima.ActionStart); got.Allowed {
		t.Errorf("not a disk action: %+v", got)
	}
}

func TestStatusOfDisk(t *testing.T) {
	locked := lima.Disk{Name: "data", Instance: "dev"}
	for name, test := range map[string]struct {
		disk lima.Disk
		view DiskView
		want DiskStatus
	}{
		"free":      {lima.Disk{Name: "data"}, diskView(), DiskUnlocked},
		"running":   {locked, diskView(lima.Instance{Name: "dev", State: lima.StateRunning}), DiskInUse},
		"starting":  {locked, diskView(lima.Instance{Name: "dev", State: lima.StateInstalling}), DiskInUse},
		"stopped":   {locked, diskView(lima.Instance{Name: "dev", State: lima.StateStopped}), DiskOrphaned},
		"gone":      {locked, diskView(), DiskOrphaned},
		"not known": {locked, DiskView{}, DiskLocked},
	} {
		if got := StatusOfDisk(test.disk, test.view); got != test.want {
			t.Errorf("%s: %q, want %q", name, got, test.want)
		}
	}
}

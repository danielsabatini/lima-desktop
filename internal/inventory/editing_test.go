package inventory

import (
	"context"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

func ptr[T any](v T) *T { return &v }

func fullInstance(cpus int, memGiB, diskGiB int64, mounts ...lima.Mount) lima.Instance {
	mem := memGiB << 30
	disk := diskGiB << 30
	return lima.Instance{
		Name: "dev", State: lima.StateStopped,
		Resources:   lima.Resources{CPUs: &cpus, Memory: &mem, Disk: &disk},
		MountsKnown: true, Mounts: mounts,
	}
}

func TestEditAvailability(t *testing.T) {
	for _, state := range []lima.State{lima.StateStopped, lima.StateRunning, lima.StateBroken} {
		for _, protected := range []bool{false, true} {
			instance := lima.Instance{Name: "dev", State: state, Protected: protected}
			got := CheckAction(readyEnv(), instance, "", lima.ActionEdit)
			if got.Allowed != (state == lima.StateStopped) {
				t.Errorf("%s protected %t: got %+v", state, protected, got)
			}
		}
	}
	if busy := CheckAction(readyEnv(), lima.Instance{Name: "dev", State: lima.StateStopped}, lima.ActionStart, lima.ActionEdit); busy.Allowed {
		t.Error("Edit allowed during Start")
	}
}

func TestEditDefaultsAndMinimumDisk(t *testing.T) {
	halfGiB := int64(512 << 20)
	oddDisk := int64(7<<30 + 1)
	instance := lima.Instance{
		Name: "dev", State: lima.StateStopped,
		Resources: lima.Resources{CPUs: ptr(3), Memory: &halfGiB, Disk: &oddDisk},
	}

	c, m, d := EditDefaults(instance, HostResources{CPUs: 8, MemoryGiB: 31})
	if c != 3 || m != 1 || d != 8 {
		t.Errorf("defaults = (%d, %d, %d), want (3, 1, 8)", c, m, d)
	}
	small := int64(1 << 30)
	if got := MinimumDisk(&small); got != lima.MinimumDiskGiB {
		t.Errorf("MinimumDisk(1GiB) = %d, want %d", got, lima.MinimumDiskGiB)
	}
}

func TestShareState(t *testing.T) {
	for name, test := range map[string]struct {
		mounts []lima.Mount
		home   bool
		custom bool
	}{
		"none":          {nil, false, false},
		"home only":     {[]lima.Mount{{Location: "~"}}, true, false},
		"home writable": {[]lima.Mount{{Location: "~", Writable: true}}, true, true},
		"other":         {[]lima.Mount{{Location: "/srv"}}, false, true},
		"home + other":  {[]lima.Mount{{Location: "~"}, {Location: "/srv"}}, true, true},
	} {
		home, custom := ShareState(lima.Instance{MountsKnown: true, Mounts: test.mounts})
		if home != test.home || custom != test.custom {
			t.Errorf("%s: got (%t, %t), want (%t, %t)", name, home, custom, test.home, test.custom)
		}
	}
}

func TestParseEditResources(t *testing.T) {
	host := HostResources{CPUs: 8, MemoryGiB: 31, FreeDiskGiB: 144}
	_, _, _, problems := ParseEditResources("9", "0", "19", 20, host)
	if len(problems) != 3 || !strings.Contains(problems[2], "20 or more") {
		t.Errorf("problems = %q", problems)
	}
	c, m, d, problems := ParseEditResources("4", "8", "20", 20, host)
	if len(problems) != 0 || c != 4 || m != 8 || d != 20 {
		t.Errorf("valid = (%d, %d, %d, %q)", c, m, d, problems)
	}
}

func TestBuildEditRequestAndConfirm(t *testing.T) {
	host := HostResources{CPUs: 8, MemoryGiB: 31}
	instance := fullInstance(2, 4, 20, lima.Mount{Location: "~"})

	if _, changed := BuildEditRequest(instance, host, 2, 4, 20, true, "/home/ana"); changed {
		t.Error("unchanged request reported changed")
	}

	req, changed := BuildEditRequest(instance, host, 4, 4, 30, false, "/home/ana")
	if !changed || req.CPUs == nil || *req.CPUs != 4 || req.MemoryGiB != nil ||
		req.DiskGiB == nil || *req.DiskGiB != 30 || req.ShareHome == nil || *req.ShareHome {
		t.Fatalf("req = %+v (%t)", req, changed)
	}

	confirm := ConfirmEdit(req)
	if confirm(instance, true) {
		t.Error("confirmed old instance")
	}
	updated := fullInstance(4, 4, 30)
	if !confirm(updated, true) {
		t.Error("did not confirm updated instance")
	}
	if confirm(updated, false) {
		t.Error("confirmed missing instance")
	}
}

func TestEditOperationConfirmsUpdatedValues(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.instances[0] = fullInstance(2, 4, 20)
	req := lima.EditRequest{Name: "dev", CPUs: ptr(4)}
	request := Request{
		Env: readyEnv(), Action: lima.ActionEdit, Name: "dev", List: fake.list,
		Confirm: ConfirmEdit(req),
		Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
			fake.mu.Lock()
			fake.instances[0] = fullInstance(4, 4, 20)
			fake.mu.Unlock()
			return lima.Diagnostic{}, nil
		},
	}

	got := h.perform(t, request)
	if got.State != StateSucceeded {
		t.Errorf("operation = %+v %+v", got, got.Result)
	}

	// If Lima still reports old values, the edit is Unconfirmed.
	req2 := lima.EditRequest{Name: "dev", CPUs: ptr(8)}
	request.Confirm = ConfirmEdit(req2)
	request.Run = func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
		return lima.Diagnostic{}, nil
	}
	got2 := h.perform(t, request)
	if got2.State != StateUnconfirmed || !strings.Contains(got2.Result.Message, "different settings") {
		t.Errorf("unconfirmed = %+v %+v", got2, got2.Result)
	}
}

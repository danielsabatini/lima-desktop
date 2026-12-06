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

func TestRenameAvailabilityAndNameCheck(t *testing.T) {
	stopped := lima.Instance{Name: "dev", State: lima.StateStopped}
	if !CheckAction(readyEnv(), stopped, "", lima.ActionRename).Allowed {
		t.Error("Rename blocked on stopped unprotected instance")
	}
	stopped.Protected = true
	if got := CheckAction(readyEnv(), stopped, "", lima.ActionRename); got.Allowed || !strings.Contains(got.Reason, "Unprotect") {
		t.Errorf("protected rename = %+v", got)
	}
	running := lima.Instance{Name: "dev", State: lima.StateRunning}
	if CheckAction(readyEnv(), running, "", lima.ActionRename).Allowed {
		t.Error("Rename allowed on Running instance")
	}

	existing := []lima.Instance{{Name: "dev"}, {Name: "web"}}
	if got := CheckEditName("dev", "dev", existing, false); got != "" {
		t.Errorf("unchanged name = %q", got)
	}
	if got := CheckEditName("dev", "  ", existing, false); got != "Name cannot be empty." {
		t.Errorf("empty name = %q", got)
	}
	if got := CheckEditName("dev", "web", existing, false); !strings.Contains(got, "already exists") {
		t.Errorf("duplicate name = %q", got)
	}
	if got := CheckEditName("dev", "staging", existing, true); !strings.Contains(got, "in progress") {
		t.Errorf("busy target name = %q", got)
	}
	if got := CheckEditName("dev", "staging", existing, false); got != "" {
		t.Errorf("valid new name = %q", got)
	}
}

func TestRenameOperationConfirmsAndRejectsConflict(t *testing.T) {
	t.Run("succeeds when old disappears and new appears with updated values", func(t *testing.T) {
		h, fake := newHarness(), newFakeLima(lima.StateStopped)
		fake.instances[0] = fullInstance(2, 4, 20)
		req := lima.EditRequest{Name: "dev", NewName: "staging", CPUs: ptr(4)}
		op := h.perform(t, Request{
			Env: readyEnv(), Action: lima.ActionRename, Name: "dev", TargetName: "staging",
			List: fake.list, Confirm: ConfirmEdit(req),
			Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
				fake.mu.Lock()
				updated := fullInstance(4, 4, 20)
				updated.Name = "staging"
				fake.instances[0] = updated
				fake.mu.Unlock()
				return lima.Diagnostic{}, nil
			},
		})
		if op.State != StateSucceeded || op.TargetName != "staging" {
			t.Errorf("rename op = %+v %+v", op, op.Result)
		}
	})

	t.Run("discards if target already exists at recheck", func(t *testing.T) {
		h, fake := newHarness(), newFakeLima(lima.StateStopped)
		fake.instances = append(fake.instances, lima.Instance{Name: "web", State: lima.StateStopped})
		ran := false
		op := h.perform(t, Request{
			Env: readyEnv(), Action: lima.ActionRename, Name: "dev", TargetName: "web",
			List: fake.list,
			Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
				ran = true
				return lima.Diagnostic{}, nil
			},
		})
		if op.State != StateDiscarded || ran {
			t.Errorf("conflict rename = %+v, ran=%t", op, ran)
		}
	})

	t.Run("unconfirmed if old name still reported", func(t *testing.T) {
		h, fake := newHarness(), newFakeLima(lima.StateStopped)
		op := h.perform(t, Request{
			Env: readyEnv(), Action: lima.ActionRename, Name: "dev", TargetName: "staging",
			List: fake.list,
			Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
				return lima.Diagnostic{}, nil
			},
		})
		if op.State != StateUnconfirmed || !strings.Contains(op.Result.Message, "new name") {
			t.Errorf("unconfirmed rename = %+v %+v", op, op.Result)
		}
	})
}

func attached(names ...string) []lima.AdditionalDisk {
	var disks []lima.AdditionalDisk
	for _, name := range names {
		disks = append(disks, lima.AdditionalDisk{Name: name})
	}
	return disks
}

func TestDiskChanges(t *testing.T) {
	known := func(names ...string) lima.Instance {
		return lima.Instance{Name: "dev", AdditionalDisksKnown: true, AdditionalDisks: attached(names...)}
	}
	for name, test := range map[string]struct {
		instance       lima.Instance
		selected       []string
		attach, detach []string
	}{
		"nothing":       {known("a"), []string{"a"}, nil, nil},
		"attach":        {known("a"), []string{"a", "b"}, []string{"b"}, nil},
		"detach":        {known("a", "b"), []string{"b"}, nil, []string{"a"}},
		"both":          {known("a"), []string{"b"}, []string{"b"}, []string{"a"}},
		"detach all":    {known("a"), nil, nil, []string{"a"}},
		"order kept":    {known(), []string{"z", "b"}, []string{"z", "b"}, nil},
		"unknown disks": {lima.Instance{Name: "dev", AdditionalDisks: attached("a")}, nil, nil, nil},
	} {
		attach, detach := DiskChanges(test.instance, test.selected)
		if !slicesEqual(attach, test.attach) || !slicesEqual(detach, test.detach) {
			t.Errorf("%s: attach = %v, detach = %v", name, attach, detach)
		}
	}
}

func slicesEqual(a, b []string) bool {
	return len(a) == len(b) && (len(a) == 0 || strings.Join(a, "\x00") == strings.Join(b, "\x00"))
}

func TestRecheckEditDisks(t *testing.T) {
	original := lima.Instance{Name: "dev", AdditionalDisksKnown: true, AdditionalDisks: attached("a")}
	request := lima.EditRequest{Name: "dev", AttachDisks: []string{"b"}}
	if err := RecheckEdit(request, original, original); err != nil {
		t.Errorf("unchanged: %v", err)
	}
	for name, current := range map[string]lima.Instance{
		"another disk attached outside": {Name: "dev", AdditionalDisksKnown: true, AdditionalDisks: attached("a", "c")},
		"disk detached outside":         {Name: "dev", AdditionalDisksKnown: true},
		"no longer reported":            {Name: "dev", AdditionalDisks: attached("a")},
	} {
		if err := RecheckEdit(request, original, current); err == nil || !strings.Contains(err.Error(), "reopen Edit") {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	// Without a change of disks, what happens to them does not matter.
	other := lima.EditRequest{Name: "dev", CPUs: ptr(2)}
	if err := RecheckEdit(other, original, lima.Instance{Name: "dev"}); err != nil {
		t.Errorf("no disk change: %v", err)
	}
}

func TestConfirmEditDisks(t *testing.T) {
	request := lima.EditRequest{Name: "dev", AttachDisks: []string{"b"}, DetachDisks: []string{"a"}}
	confirm := ConfirmEdit(request)
	instance := func(names ...string) lima.Instance {
		return lima.Instance{Name: "dev", AdditionalDisksKnown: true, AdditionalDisks: attached(names...)}
	}
	if !confirm(instance("b", "keep"), true) {
		t.Error("the expected disks were not confirmed")
	}
	for name, got := range map[string]lima.Instance{
		"not attached": instance("keep"),
		"still there":  instance("a", "b"),
		"not reported": {Name: "dev", AdditionalDisks: attached("b")},
	} {
		if confirm(got, true) {
			t.Errorf("%s was confirmed", name)
		}
	}
}

func TestRequireDisksBeforeRunning(t *testing.T) {
	h := newHarness()
	fake := newFakeLima(lima.StateStopped)
	fake.instances[0].AdditionalDisksKnown = true
	existing := []lima.Disk{{Name: "present"}}
	for name, test := range map[string]struct {
		disks   DiskListFunc
		want    State
		wantRun bool
	}{
		"exists":  {func(context.Context) ([]lima.Disk, error) { return existing, nil }, StateSucceeded, true},
		"deleted": {func(context.Context) ([]lima.Disk, error) { return nil, nil }, StateDiscarded, false},
		"unread":  {func(context.Context) ([]lima.Disk, error) { return nil, errDown }, StateDiscarded, false},
	} {
		fake.ran = nil
		fake.effect = func(*lima.Instance, lima.Action) {}
		request := h.request(fake, lima.ActionEdit)
		request.Disks, request.RequireDisks = test.disks, []string{"present"}
		request.Confirm = func(lima.Instance, bool) bool { return true }
		got := h.perform(t, request)
		if got.State != test.want || (len(fake.ran) == 1) != test.wantRun {
			t.Errorf("%s: state = %s, ran = %v", name, got.State, fake.ran)
		}
		h.tracker.Forget("dev")
	}
}

func TestNetworkChanges(t *testing.T) {
	known := func(names ...string) lima.Instance { return withNetworks("dev", lima.StateStopped, names...) }
	for name, test := range map[string]struct {
		instance       lima.Instance
		selected       []string
		attach, detach []string
	}{
		"nothing":    {known("a"), []string{"a"}, nil, nil},
		"attach":     {known("a"), []string{"a", "b"}, []string{"b"}, nil},
		"detach":     {known("a", "b"), []string{"b"}, nil, []string{"a"}},
		"repeated":   {known("a", "a"), nil, nil, []string{"a"}},
		"other kind": {lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{{VZNAT: true}}}, nil, nil, nil},
		"unknown":    {lima.Instance{Name: "dev", Networks: connected("a")}, nil, nil, nil},
	} {
		attach, detach := NetworkChanges(test.instance, test.selected)
		if !slicesEqual(attach, test.attach) || !slicesEqual(detach, test.detach) {
			t.Errorf("%s: attach = %v, detach = %v", name, attach, detach)
		}
	}
}

func TestRecheckEditNetworks(t *testing.T) {
	original := withNetworks("dev", lima.StateStopped, "a")
	request := lima.EditRequest{Name: "dev", AttachNetworks: []string{"b"}}
	if err := RecheckEdit(request, original, original); err != nil {
		t.Errorf("unchanged: %v", err)
	}
	for name, current := range map[string]lima.Instance{
		"another one connected outside": withNetworks("dev", lima.StateStopped, "a", "c"),
		"disconnected outside":          withNetworks("dev", lima.StateStopped),
		"no longer reported":            {Name: "dev", Networks: connected("a")},
	} {
		if err := RecheckEdit(request, original, current); err == nil || !strings.Contains(err.Error(), "reopen Edit") {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	other := lima.EditRequest{Name: "dev", CPUs: ptr(2)}
	if err := RecheckEdit(other, original, lima.Instance{Name: "dev"}); err != nil {
		t.Errorf("no network change: %v", err)
	}
}

func TestConfirmEditNetworks(t *testing.T) {
	confirm := ConfirmEdit(lima.EditRequest{Name: "dev", AttachNetworks: []string{"b"}, DetachNetworks: []string{"a"}})
	if !confirm(withNetworks("dev", lima.StateStopped, "b", "keep"), true) {
		t.Error("the expected networks were not confirmed")
	}
	for name, got := range map[string]lima.Instance{
		"not connected": withNetworks("dev", lima.StateStopped, "keep"),
		"still there":   withNetworks("dev", lima.StateStopped, "a", "b"),
		"not reported":  {Name: "dev", Networks: connected("b")},
	} {
		if confirm(got, true) {
			t.Errorf("%s was confirmed", name)
		}
	}
}

package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"lima-desktop/internal/lima"
)

// fakeDisks simulates the disks of Lima and the effect of the commands.
type fakeDisks struct {
	mu      sync.Mutex
	disks   []lima.Disk
	listErr error
	runErr  error
	// size is what a creation or a resize leaves; noEffect makes a command
	// succeed without changing anything.
	size     int64
	noEffect bool
	ran      []string
}

func (f *fakeDisks) list(context.Context) ([]lima.Disk, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.disks), f.listErr
}

func (f *fakeDisks) run(_ context.Context, action lima.Action, name string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran = append(f.ran, string(action)+" "+name)
	if f.runErr != nil {
		return lima.Diagnostic{ExitCode: 1}, f.runErr
	}
	if f.noEffect {
		return lima.Diagnostic{}, nil
	}
	switch action {
	case lima.ActionCreate:
		f.disks = append(f.disks, lima.Disk{Name: name, Size: f.size})
	case lima.ActionDelete:
		f.disks = slices.DeleteFunc(f.disks, func(d lima.Disk) bool { return d.Name == name })
	default:
		for i := range f.disks {
			if f.disks[i].Name != name {
				continue
			}
			if action == lima.ActionDiskResize {
				f.disks[i].Size = f.size
			} else {
				f.disks[i].Instance = ""
			}
		}
	}
	return lima.Diagnostic{}, nil
}

func (h *harness) diskRequest(disks *fakeDisks, lister *fakeLima, action lima.Action, name string) Request {
	return Request{
		Env: readyEnv(), Target: TargetDisk, Action: action, Name: name, List: lister.list,
		Disks: disks.list, DiskSizeGiB: 2, Run: disks.run,
	}
}

// performDisk runs a disk operation and returns how it ended.
func (h *harness) performDisk(t *testing.T, request Request) Operation {
	t.Helper()
	execute, err := h.tracker.Start(request)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	execute(context.Background())
	history := h.tracker.History()
	if len(history) == 0 || history[0].Target != TargetDisk {
		t.Fatalf("history = %+v", history)
	}
	return history[0]
}

func TestDiskOperationsSucceedAfterTheListingShowsThem(t *testing.T) {
	const gib = int64(1) << 30
	for name, test := range map[string]struct {
		action lima.Action
		disks  []lima.Disk
		target string
	}{
		"create": {lima.ActionCreate, nil, "data"},
		"resize": {lima.ActionDiskResize, []lima.Disk{{Name: "data", Size: gib}}, "data"},
		"delete": {lima.ActionDelete, []lima.Disk{{Name: "data", Size: gib}}, "data"},
		"unlock": {lima.ActionDiskUnlock, []lima.Disk{{Name: "data", Size: gib, Instance: "old"}}, "data"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			fake := newFakeLima(lima.StateStopped)
			fake.instances = []lima.Instance{{Name: "old", State: lima.StateStopped}}
			disks := &fakeDisks{disks: test.disks, size: 2 * gib}

			got := h.performDisk(t, h.diskRequest(disks, fake, test.action, test.target))

			if got.State != StateSucceeded || got.Result.Outcome != OutcomeSucceeded ||
				!strings.Contains(got.Result.Context, "disk data") || len(disks.ran) != 1 {
				t.Errorf("operation = %+v, ran = %v", got, disks.ran)
			}
			if got.Type() != TargetDisk {
				t.Errorf("Type() = %q", got.Type())
			}
		})
	}
}

func TestDiskOperationsAreDiscardedWhenTheStateChanged(t *testing.T) {
	const gib = int64(1) << 30
	stopped := []lima.Instance{{Name: "old", State: lima.StateStopped}}
	attachedTo := []lima.Instance{{
		Name: "old", State: lima.StateStopped, AdditionalDisks: []lima.AdditionalDisk{{Name: "data"}},
	}}
	data := lima.Disk{Name: "data", Size: gib}
	locked := lima.Disk{Name: "data", Size: gib, Instance: "old"}
	for name, test := range map[string]struct {
		action    lima.Action
		disks     []lima.Disk
		instances []lima.Instance
		listErr   error
		diskErr   error
		want      string
	}{
		"create exists":       {lima.ActionCreate, []lima.Disk{data}, stopped, nil, nil, "already exists"},
		"create unread":       {lima.ActionCreate, nil, stopped, nil, errDown, "down"},
		"resize gone":         {lima.ActionDiskResize, nil, stopped, nil, nil, "no longer exists"},
		"resize locked":       {lima.ActionDiskResize, []lima.Disk{locked}, stopped, nil, nil, "in use by old"},
		"resize not larger":   {lima.ActionDiskResize, []lima.Disk{{Name: "data", Size: 2 * gib}}, stopped, nil, nil, "changed"},
		"delete gone":         {lima.ActionDelete, nil, stopped, nil, nil, "no longer exists"},
		"delete locked":       {lima.ActionDelete, []lima.Disk{locked}, stopped, nil, nil, "in use by old"},
		"delete attached":     {lima.ActionDelete, []lima.Disk{data}, attachedTo, nil, nil, "Detach it in Edit"},
		"delete no instances": {lima.ActionDelete, []lima.Disk{data}, stopped, errDown, nil, "down"},
		"delete unread":       {lima.ActionDelete, []lima.Disk{data}, stopped, nil, errDown, "down"},
		"unlock unlocked":     {lima.ActionDiskUnlock, []lima.Disk{data}, stopped, nil, nil, "not locked"},
		"unlock running": {
			lima.ActionDiskUnlock, []lima.Disk{locked}, []lima.Instance{{Name: "old", State: lima.StateRunning}},
			nil, nil, "Running",
		},
		"unlock no instances": {lima.ActionDiskUnlock, []lima.Disk{locked}, stopped, errDown, nil, "down"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			fake := newFakeLima(lima.StateStopped)
			fake.instances, fake.listErr = test.instances, test.listErr
			disks := &fakeDisks{disks: test.disks, listErr: test.diskErr, size: 2 * gib}

			got := h.performDisk(t, h.diskRequest(disks, fake, test.action, "data"))

			if got.State != StateDiscarded || len(disks.ran) != 0 {
				t.Fatalf("state = %q, ran = %v", got.State, disks.ran)
			}
			if !strings.Contains(got.Result.Message, test.want) {
				t.Errorf("message = %q, want %q", got.Result.Message, test.want)
			}
		})
	}
}

func TestUnlockIsDiscardedWhileTheInstanceHasAnOperation(t *testing.T) {
	h := newHarness()
	fake := newFakeLima(lima.StateStopped)
	fake.instances = []lima.Instance{{Name: "old", State: lima.StateStopped}}
	disks := &fakeDisks{disks: []lima.Disk{{Name: "data", Instance: "old"}}}
	// "old" is starting: the observed state may not show it yet.
	other := h.request(fake, lima.ActionStart)
	other.Name = "old"
	if _, err := h.tracker.Start(other); err != nil {
		t.Fatal(err)
	}

	got := h.performDisk(t, h.diskRequest(disks, fake, lima.ActionDiskUnlock, "data"))

	if got.State != StateDiscarded || len(disks.ran) != 0 || !strings.Contains(got.Result.Message, "old") {
		t.Errorf("state = %q, message = %q, ran = %v", got.State, got.Result.Message, disks.ran)
	}
}

func TestDiskOperationsWithoutEffectAreUnconfirmed(t *testing.T) {
	const gib = int64(1) << 30
	for name, test := range map[string]struct {
		action lima.Action
		disks  []lima.Disk
		want   string
	}{
		"create": {lima.ActionCreate, nil, "does not list the disk"},
		"resize": {lima.ActionDiskResize, []lima.Disk{{Name: "data", Size: gib}}, "different size"},
		"delete": {lima.ActionDelete, []lima.Disk{{Name: "data", Size: gib}}, "still lists the disk"},
		"unlock": {lima.ActionDiskUnlock, []lima.Disk{{Name: "data", Instance: "old"}}, "still locked"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			fake := newFakeLima(lima.StateStopped)
			fake.instances = []lima.Instance{{Name: "old", State: lima.StateStopped}}
			disks := &fakeDisks{disks: test.disks, noEffect: true}

			got := h.performDisk(t, h.diskRequest(disks, fake, test.action, "data"))

			if got.State != StateUnconfirmed || got.Result.Outcome != OutcomeUnconfirmed ||
				!strings.Contains(got.Result.Message, test.want) {
				t.Errorf("state = %q, message = %q", got.State, got.Result.Message)
			}
		})
	}
}

func TestDiskOperationFailureAndUnreadableConfirmation(t *testing.T) {
	h := newHarness()
	fake := newFakeLima(lima.StateStopped)
	disks := &fakeDisks{runErr: errors.New("no space")}

	got := h.performDisk(t, h.diskRequest(disks, fake, lima.ActionCreate, "data"))

	if got.State != StateFailed || got.Result.Outcome != OutcomeFailed ||
		!strings.Contains(got.Result.Message, "create disk data") {
		t.Errorf("operation = %+v", got)
	}

	// A failed listing proves nothing: the result is not a success.
	h = newHarness()
	disks = &fakeDisks{size: 2 << 30}
	request := h.diskRequest(disks, fake, lima.ActionCreate, "data")
	request.Run = func(ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc) (lima.Diagnostic, error) {
		diagnostic, err := disks.run(ctx, action, name, progress)
		disks.mu.Lock()
		disks.listErr = errDown
		disks.mu.Unlock()
		return diagnostic, err
	}
	if got := h.performDisk(t, request); got.State != StateUnconfirmed ||
		!strings.Contains(got.Result.Message, "could not be confirmed") {
		t.Errorf("state = %q, message = %q", got.State, got.Result.Message)
	}
}

func TestDisksAndInstancesWithTheSameNameDoNotCollide(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	disks := &fakeDisks{disks: []lima.Disk{{Name: "dev", Size: 1 << 30}}}

	instanceRun, err := h.tracker.Start(h.request(fake, lima.ActionStart))
	if err != nil {
		t.Fatal(err)
	}
	// A disk named like the busy instance is free.
	diskRun, err := h.tracker.Start(h.diskRequest(disks, fake, lima.ActionDiskResize, "dev"))
	if err != nil {
		t.Fatalf("Start() on a disk named like an instance: %v", err)
	}
	if !h.tracker.Active("dev") || !h.tracker.ActiveDisk("dev") || h.tracker.ActiveCount() != 2 {
		t.Error("both operations should be active")
	}
	if h.tracker.ActiveAction("dev") != lima.ActionStart {
		t.Errorf("ActiveAction() = %q: a disk operation counts as one of the instance", h.tracker.ActiveAction("dev"))
	}
	// One operation per disk.
	if _, err := h.tracker.Start(h.diskRequest(disks, fake, lima.ActionDelete, "dev")); !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("second disk operation: %v", err)
	}
	// And a disk operation does not occupy the instance.
	if _, err := h.tracker.Start(h.request(fake, lima.ActionStop)); err != nil {
		t.Errorf("Stop while a disk operation runs: %v", err)
	}

	diskRun(context.Background())
	if h.tracker.ActiveDisk("dev") || !h.tracker.Active("dev") {
		t.Error("the end of the disk operation changed the instance")
	}
	_ = instanceRun

	if operation, ok := h.tracker.Operation("dev"); !ok || operation.Type() != TargetInstance {
		t.Errorf("Operation(dev) = %+v, %t", operation, ok)
	}
	if operation, ok := h.tracker.latest("dev", TargetDisk); !ok || operation.Type() != TargetDisk {
		t.Errorf("latest disk operation of dev = %+v, %t", operation, ok)
	}
	// What the application did to a disk says nothing about an instance of that name.
	if _, found := h.tracker.settled["dev"]; found {
		t.Error("a disk operation settled an instance")
	}
	h.tracker.Forget("dev")
	if _, ok := h.tracker.latest("dev", TargetDisk); !ok {
		t.Error("Forget removed a disk operation")
	}
}

func TestDiskOperationsAreNotSlowSoSoon(t *testing.T) {
	for _, action := range []lima.Action{lima.ActionCreate, lima.ActionDelete, lima.ActionDiskResize, lima.ActionDiskUnlock} {
		operation := Operation{Action: action, Target: TargetDisk}
		if got := operation.SlowThreshold(); got != slowStopThreshold {
			t.Errorf("%s: threshold = %v", action, got)
		}
	}
	if (Operation{}).Type() != TargetInstance {
		t.Error("an operation without a target is one of an instance")
	}
}

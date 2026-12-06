package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

func resources(cpus int, memoryGiB, diskGiB int64) lima.Resources {
	memory, disk := memoryGiB<<30, diskGiB<<30
	return lima.Resources{CPUs: &cpus, Memory: &memory, Disk: &disk}
}

func clonable(state lima.State) *fakeLima {
	fake := newFakeLima(state)
	fake.instances[0].Resources = resources(2, 4, 20)
	// A listing of Lima reports the disks of a readable configuration.
	fake.instances[0].AdditionalDisksKnown = true
	return fake
}

// cloneRequest copies "dev" as "copy". run changes what Lima lists.
func cloneRequest(fake *fakeLima, run func() error) Request {
	request := Request{
		Env: readyEnv(), Action: lima.ActionClone, Name: "dev", TargetName: "copy", List: fake.list,
		Confirm: ConfirmClone(fake.instances[0]),
	}
	request.Run = func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fake.ran = append(fake.ran, "Clone dev copy")
		return lima.Diagnostic{}, run()
	}
	return request
}

func (f *fakeLima) copyAs(name string, change func(*lima.Instance)) func() error {
	return func() error {
		copied := f.instances[0]
		copied.Name, copied.Protected = name, false
		if change != nil {
			change(&copied)
		}
		f.instances = append(f.instances, copied)
		return nil
	}
}

func TestCloneAvailability(t *testing.T) {
	for name, test := range map[string]struct {
		state     lima.State
		protected bool
		active    lima.Action
		allowed   bool
	}{
		"stopped":   {state: lima.StateStopped, allowed: true},
		"protected": {state: lima.StateStopped, protected: true, allowed: true},
		"running":   {state: lima.StateRunning},
		"broken":    {state: lima.StateBroken},
		"busy":      {state: lima.StateStopped, active: lima.ActionEdit},
	} {
		instance := lima.Instance{
			Name: "dev", State: test.state, Protected: test.protected, AdditionalDisksKnown: true,
		}
		got := CheckAction(readyEnv(), instance, test.active, lima.ActionClone)
		if got.Allowed != test.allowed || got.Allowed == (got.Reason != "") {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestSuggestCloneName(t *testing.T) {
	instances := []lima.Instance{{Name: "dev"}, {Name: "dev-copy"}}
	busy := func(name string) bool { return name == "dev-copy-2" }
	if got := SuggestCloneName("dev", instances, busy); got != "dev-copy-3" {
		t.Errorf("SuggestCloneName() = %q", got)
	}
	if got := SuggestCloneName(strings.Repeat("a", 200), nil, busy); got != "" {
		t.Errorf("SuggestCloneName(long) = %q", got)
	}
}

func TestCheckCloneName(t *testing.T) {
	instances := []lima.Instance{{Name: "dev"}, {Name: "web"}}
	for typed, want := range map[string]string{
		"":         "Name cannot be empty.",
		"  ":       "Name cannot be empty.",
		"dev":      "An instance named dev already exists.",
		"web":      "An instance named web already exists.",
		"bad name": "Use letters and numbers, separated by single dots, hyphens or underscores.",
		" copy ":   "",
	} {
		if got := CheckCloneName(typed, instances, false); got != want {
			t.Errorf("CheckCloneName(%q) = %q", typed, got)
		}
	}
	if got := CheckCloneName("copy", instances, true); got == "" {
		t.Error("a reserved name was accepted")
	}
}

func TestCloneSpaceWarning(t *testing.T) {
	host := HostResources{FreeDiskGiB: 12}
	if got := CloneSpaceWarning(17<<30+1, true, host); got !=
		"The copy may need about 18 GiB, more than the free space (12 GiB)." {
		t.Errorf("CloneSpaceWarning() = %q", got)
	}
	for name, got := range map[string]string{
		"fits":         CloneSpaceWarning(12<<30, true, host),
		"unknown size": CloneSpaceWarning(100<<30, false, host),
		"unknown free": CloneSpaceWarning(100<<30, true, HostResources{FreeDiskGiB: UnknownDisk}),
	} {
		if got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestCloneOperationConfirms(t *testing.T) {
	h, fake := newHarness(), clonable(lima.StateStopped)
	fake.instances[0].Protected = true
	operation := h.perform(t, cloneRequest(fake, fake.copyAs("copy", nil)))
	if operation.State != StateSucceeded || operation.TargetName != "copy" {
		t.Fatalf("operation = %+v", operation)
	}
	if operation.SlowThreshold() != slowStartThreshold {
		t.Errorf("threshold = %v", operation.SlowThreshold())
	}
}

func TestCloneNeedsSourceAndMatchingCopy(t *testing.T) {
	for name, effect := range map[string]func(*fakeLima) func() error{
		"nothing copied": func(*fakeLima) func() error { return func() error { return nil } },
		"different copy": func(f *fakeLima) func() error {
			return f.copyAs("copy", func(i *lima.Instance) { i.Resources = resources(1, 4, 20) })
		},
		"source gone": func(f *fakeLima) func() error {
			return func() error { f.instances[0].Name = "copy"; return nil }
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, fake := newHarness(), clonable(lima.StateStopped)
			operation := h.perform(t, cloneRequest(fake, effect(fake)))
			if operation.State != StateUnconfirmed ||
				operation.Result.Message != "Completed, but Lima did not confirm the copy" {
				t.Errorf("operation = %+v %+v", operation, operation.Result)
			}
		})
	}
}

func TestCloneIsDiscardedWhenTheTargetAppears(t *testing.T) {
	h, fake := newHarness(), clonable(lima.StateStopped)
	request := cloneRequest(fake, fake.copyAs("copy", nil))
	fake.add("copy", lima.StateStopped)
	operation := h.perform(t, request)
	if operation.State != StateDiscarded || len(fake.ran) != 0 {
		t.Errorf("operation = %+v, ran = %v", operation, fake.ran)
	}
}

func TestFailedCloneSuggestsRemovingTheIncompleteCopy(t *testing.T) {
	h, fake := newHarness(), clonable(lima.StateStopped)
	operation := h.perform(t, cloneRequest(fake, func() error {
		_ = fake.copyAs("copy", nil)()
		return errors.New("no space left on device")
	}))
	if operation.State != StateFailed ||
		operation.Result.SuggestedAction != "Delete the incomplete instance copy before trying again" {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}

	h, fake = newHarness(), clonable(lima.StateStopped)
	operation = h.perform(t, cloneRequest(fake, func() error { return errors.New("refused") }))
	if strings.Contains(operation.Result.SuggestedAction, "incomplete") {
		t.Errorf("suggested = %q", operation.Result.SuggestedAction)
	}
}

func TestCloneReservesTheCopyAndSettlesBothNames(t *testing.T) {
	h, fake := newHarness(), clonable(lima.StateStopped)
	execute, err := h.tracker.Start(cloneRequest(fake, fake.copyAs("copy", nil)))
	if err != nil {
		t.Fatal(err)
	}
	// The copy appears in the list before it is complete.
	if got := h.tracker.ActiveAction("copy"); got != lima.ActionClone || !h.tracker.Active("copy") {
		t.Errorf("ActiveAction(copy) = %q", got)
	}
	for _, name := range []string{"dev", "copy"} {
		request := Request{Env: readyEnv(), Action: lima.ActionStart, Name: name, List: fake.list, Run: fake.run}
		if _, err := h.tracker.Start(request); !errors.Is(err, ErrOperationInProgress) {
			t.Errorf("Start(%s) during a clone = %v", name, err)
		}
	}

	execute(context.Background())
	before := Phase{StartedAt: h.clock.Now().Add(-1)}
	if !h.tracker.stalePhase("dev", before) || !h.tracker.stalePhase("copy", before) {
		t.Error("clone did not settle both names")
	}
	if !slices.Equal(fake.ran, []string{"Clone dev copy"}) {
		t.Errorf("ran = %v", fake.ran)
	}
}

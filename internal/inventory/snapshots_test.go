package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

// fakeSnapshots lists and changes the snapshots of "dev".
type fakeSnapshots struct {
	tags    []string
	listErr error
}

func (f *fakeSnapshots) list(context.Context) ([]string, error) {
	return slices.Clone(f.tags), f.listErr
}

// snapshotRequest runs a snapshot action. run changes what Lima lists.
func snapshotRequest(
	fake *fakeLima, snapshots *fakeSnapshots, action lima.Action, tag string, run func() error,
) Request {
	return Request{
		Env: readyEnv(), Action: action, Name: "dev", List: fake.list,
		Snapshot: tag, Snapshots: snapshots.list,
		Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			fake.ran = append(fake.ran, string(action))
			return lima.Diagnostic{}, run()
		},
	}
}

func TestSnapshotAvailability(t *testing.T) {
	actions := []lima.Action{
		lima.ActionSnapshots, lima.ActionSnapshotCreate, lima.ActionSnapshotApply, lima.ActionSnapshotDelete,
	}
	for _, action := range actions {
		for _, state := range []lima.State{lima.StateStopped, lima.StateRunning, lima.StateBroken} {
			instance := lima.Instance{Name: "dev", State: state}
			if got := CheckAction(readyEnv(), instance, "", action); got.Allowed != (state == lima.StateStopped) {
				t.Errorf("%s while %s: %+v", action, state, got)
			}
		}
		instance := lima.Instance{Name: "dev", State: lima.StateStopped, Protected: true}
		destructive := action == lima.ActionSnapshotApply || action == lima.ActionSnapshotDelete
		if got := CheckAction(readyEnv(), instance, "", action); got.Allowed == destructive {
			t.Errorf("%s protected: %+v", action, got)
		}
		instance.Protected = false
		if got := CheckAction(readyEnv(), instance, lima.ActionEdit, action); got.Allowed {
			t.Errorf("%s while busy: %+v", action, got)
		}
	}
}

func TestCheckSnapshotName(t *testing.T) {
	existing := []string{"s1"}
	for typed, want := range map[string]string{
		"":        "",
		"  ":      "",
		" s2 ":    "",
		"s1":      "A snapshot named s1 already exists.",
		"123":     invalidSnapshotName,
		"two one": invalidSnapshotName,
	} {
		if got := CheckSnapshotName(typed, existing); got != want {
			t.Errorf("CheckSnapshotName(%q) = %q", typed, got)
		}
	}
}

func TestSnapshotAmbiguous(t *testing.T) {
	tags := []string{"s1", "two", "two", "7"}
	for tag, want := range map[string]bool{"s1": false, "two": true, "7": true} {
		if got := SnapshotAmbiguous(tag, tags); got != want {
			t.Errorf("SnapshotAmbiguous(%q) = %t", tag, got)
		}
	}
}

func TestSnapshotOperationsConfirm(t *testing.T) {
	for name, test := range map[string]struct {
		action lima.Action
		before []string
		after  []string
		state  State
		note   string
	}{
		"created": {lima.ActionSnapshotCreate, nil, []string{"s1"}, StateSucceeded, "Succeeded"},
		"not created": {lima.ActionSnapshotCreate, nil, nil, StateUnconfirmed,
			"Completed, but Lima does not list the snapshot"},
		"deleted": {lima.ActionSnapshotDelete, []string{"s1", "s2"}, []string{"s2"}, StateSucceeded, "Succeeded"},
		"not deleted": {lima.ActionSnapshotDelete, []string{"s1"}, []string{"s1"}, StateUnconfirmed,
			"Completed, but Lima still lists the snapshot"},
		// Lima does not tell which snapshot was applied.
		"applied": {lima.ActionSnapshotApply, []string{"s1"}, []string{"s1"}, StateSucceeded, "Succeeded"},
	} {
		t.Run(name, func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(lima.StateStopped)
			snapshots := &fakeSnapshots{tags: test.before}
			operation := h.perform(t, snapshotRequest(fake, snapshots, test.action, "s1", func() error {
				snapshots.tags = test.after
				return nil
			}))
			if operation.State != test.state || operation.Result.Message != test.note ||
				operation.Snapshot != "s1" {
				t.Errorf("operation = %+v %+v", operation, operation.Result)
			}
			if operation.SlowThreshold() != slowStartThreshold {
				t.Errorf("threshold = %v", operation.SlowThreshold())
			}
		})
	}
}

func TestSnapshotConfirmationNeedsAListing(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	snapshots := &fakeSnapshots{tags: []string{"s1"}}
	operation := h.perform(t, snapshotRequest(fake, snapshots, lima.ActionSnapshotDelete, "s1", func() error {
		snapshots.tags, snapshots.listErr = nil, errors.New("unreadable")
		return nil
	}))
	if operation.State != StateUnconfirmed ||
		operation.Result.Message != "Completed, but the state could not be confirmed" {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}
}

func TestSnapshotIsDiscardedBeforeRunning(t *testing.T) {
	for name, test := range map[string]struct {
		action lima.Action
		tags   []string
		change func(*fakeLima, *fakeSnapshots)
		cause  string
	}{
		"create existing": {action: lima.ActionSnapshotCreate, tags: []string{"s1"},
			cause: "a snapshot with this name already exists"},
		"apply missing":  {action: lima.ActionSnapshotApply, cause: "the snapshot no longer exists"},
		"delete missing": {action: lima.ActionSnapshotDelete, cause: "the snapshot no longer exists"},
		"apply repeated": {action: lima.ActionSnapshotApply, tags: []string{"s1", "s1"},
			cause: "more than one snapshot has this name"},
		"listing failed": {action: lima.ActionSnapshotCreate,
			change: func(_ *fakeLima, s *fakeSnapshots) { s.listErr = errors.New("no disk") }, cause: "no disk"},
		"started": {action: lima.ActionSnapshotApply, tags: []string{"s1"},
			change: func(f *fakeLima, _ *fakeSnapshots) { f.instances[0].State = lima.StateRunning },
			cause:  "Not available while the instance is Running"},
		"protected": {action: lima.ActionSnapshotDelete, tags: []string{"s1"},
			change: func(f *fakeLima, _ *fakeSnapshots) { f.instances[0].Protected = true },
			cause:  "Instance is protected against deletion. Use Unprotect first"},
	} {
		t.Run(name, func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(lima.StateStopped)
			snapshots := &fakeSnapshots{tags: test.tags}
			request := snapshotRequest(fake, snapshots, test.action, "s1", func() error { return nil })
			if test.change != nil {
				test.change(fake, snapshots)
			}
			operation := h.perform(t, request)
			if operation.State != StateDiscarded || operation.Result.Cause != test.cause || len(fake.ran) != 0 {
				t.Errorf("operation = %+v %+v, ran = %v", operation, operation.Result, fake.ran)
			}
		})
	}
}

func TestSnapshotKeepsTheInstanceBusy(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	snapshots := &fakeSnapshots{}
	failing := snapshotRequest(fake, snapshots, lima.ActionSnapshotCreate, "s1", func() error {
		return errors.New("no space left on device")
	})
	execute, err := h.tracker.Start(failing)
	if err != nil {
		t.Fatal(err)
	}
	start := Request{Env: readyEnv(), Action: lima.ActionStart, Name: "dev", List: fake.list, Run: fake.run}
	if _, err := h.tracker.Start(start); !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("Start during a snapshot = %v", err)
	}
	execute(context.Background())
	operation, _ := h.tracker.Operation("dev")
	if operation.State != StateFailed ||
		!strings.HasPrefix(operation.Result.Message, "Could not create snapshot of instance dev: ") {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}
}

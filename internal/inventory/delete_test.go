package inventory

import (
	"testing"

	"lima-desktop/internal/lima"
)

func deletingLima() *fakeLima {
	fake := newFakeLima(lima.StateStopped)
	fake.effect = func(instance *lima.Instance, _ lima.Action) { instance.Name = "" }
	return fake
}

// A deletion succeeds when Lima no longer reports the instance.
func TestTrackerDeleteSucceedsWhenTheInstanceIsGone(t *testing.T) {
	h, fake := newHarness(), deletingLima()

	got := h.perform(t, h.request(fake, lima.ActionDelete))

	if got.State != StateSucceeded || got.Result.Message != "Succeeded" {
		t.Errorf("operation = %+v, result = %+v", got, got.Result)
	}
}

func TestTrackerDeleteUnconfirmed(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.effect = func(*lima.Instance, lima.Action) {}

	got := h.perform(t, h.request(fake, lima.ActionDelete))

	if got.State != StateUnconfirmed || got.Result.Message != "Completed, but Lima still reports the instance" {
		t.Errorf("operation = %+v, result = %+v", got, got.Result)
	}
}

// A failed listing is not proof that the instance was deleted.
func TestTrackerDeleteIsNotConfirmedByAFailedListing(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.effect = func(*lima.Instance, lima.Action) {}
	h.onWait = func() { fake.listErr = errDown }
	fake.onRun = func() { fake.listErr = errDown }

	got := h.perform(t, h.request(fake, lima.ActionDelete))

	if got.State != StateUnconfirmed || got.Result.Message != "Completed, but the state could not be confirmed" {
		t.Errorf("operation = %+v, result = %+v", got, got.Result)
	}
}

func TestTrackerOldOperationsAreForgotten(t *testing.T) {
	h, fake := newHarness(), deletingLima()
	h.perform(t, h.request(fake, lima.ActionDelete))

	h.tracker.Forget("dev")

	if _, ok := h.tracker.Operation("dev"); ok {
		t.Error("the operation of a deleted instance was kept")
	}

	execute, err := h.tracker.Start(h.request(newFakeLima(lima.StateStopped), lima.ActionStart))
	if err != nil {
		t.Fatal(err)
	}
	h.tracker.Forget("dev")
	if !h.tracker.Active("dev") {
		t.Error("an active operation was forgotten")
	}
	execute(t.Context())
}

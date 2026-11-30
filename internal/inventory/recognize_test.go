package inventory

import (
	"slices"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestRecognizeStartAfterTwoObservations(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateRunning)
	phases := NewPhases()
	t0 := h.clock.Now().Add(-30 * time.Second)
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0, Step: 1, Total: 5, Description: "SSH connection",
	})

	// One observation is not enough: history arrives together at start-up.
	h.tracker.Reconcile(phases, fake.instances, true)
	if len(h.tracker.History()) != 0 {
		t.Fatalf("recognized after one observation: %+v", h.tracker.History())
	}

	h.tracker.Reconcile(phases, fake.instances, true)
	operation, ok := h.tracker.Operation("dev")
	if !ok || !operation.Recognized || operation.Action != lima.ActionStart ||
		!operation.StartedAt.Equal(t0) || len(operation.Steps) != 1 {
		t.Fatalf("operation = %+v (%t)", operation, ok)
	}

	// Steps arriving later update the recognized operation.
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0.Add(20 * time.Second), Step: 2, Total: 5, Description: "Boot scripts",
	})
	h.tracker.Reconcile(phases, fake.instances, true)
	operation, _ = h.tracker.Operation("dev")
	if len(operation.Steps) != 2 {
		t.Errorf("steps = %+v", operation.Steps)
	}

	// Ready ends the recognized operation.
	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(25 * time.Second), Running: true})
	h.tracker.Reconcile(phases, fake.instances, true)
	operation, _ = h.tracker.Operation("dev")
	if operation.State != StateSucceeded || !operation.Steps[1].FinishedAt.Equal(t0.Add(25*time.Second)) {
		t.Errorf("finished = %+v", operation)
	}
}

func TestRecognizeStopAndDisappearance(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateRunning)
	phases := NewPhases()
	t0 := h.clock.Now()
	phases.Apply(lima.Event{Instance: "dev", Time: t0, Exiting: true})

	h.tracker.Reconcile(phases, fake.instances, true)
	h.tracker.Reconcile(phases, fake.instances, true)
	if operation, _ := h.tracker.Operation("dev"); !operation.Recognized || operation.Action != lima.ActionStop {
		t.Fatalf("operation = %+v", operation)
	}

	// Stopped ends the recognized stop.
	fake.instances[0].State = lima.StateStopped
	h.tracker.Reconcile(phases, fake.instances, true)
	if operation, _ := h.tracker.Operation("dev"); operation.State != StateSucceeded {
		t.Errorf("after stopped: %+v", operation)
	}

	// A second stop followed by deletion ends cleanly.
	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(time.Minute), Running: true})
	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(2 * time.Minute), Exiting: true})
	fake.instances[0].State = lima.StateRunning
	h.tracker.Reconcile(phases, fake.instances, true)
	h.tracker.Reconcile(phases, fake.instances, true)
	h.tracker.Reconcile(phases, nil, true)
	if operation, _ := h.tracker.Operation("dev"); operation.State != StateSucceeded {
		t.Errorf("after disappearance: %+v", operation)
	}
}

func TestDegradedAndBrokenDoNotInventSuccess(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateRunning)
	phases := NewPhases()
	t0 := h.clock.Now()
	phases.Apply(lima.Event{Instance: "dev", Time: t0})
	h.tracker.Reconcile(phases, fake.instances, true)
	h.tracker.Reconcile(phases, fake.instances, true)

	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(time.Minute), Running: true, Degraded: true})
	h.tracker.Reconcile(phases, fake.instances, true)
	if operation, _ := h.tracker.Operation("dev"); operation.State != StateUnconfirmed {
		t.Errorf("degraded = %+v", operation)
	}

	// A boot that never reaches ready and becomes Broken is not recognized.
	phases.Apply(lima.Event{Instance: "broken", Time: t0})
	broken := []lima.Instance{{Name: "broken", State: lima.StateBroken}}
	h.tracker.Reconcile(phases, broken, true)
	h.tracker.Reconcile(phases, broken, true)
	if len(h.tracker.History()) != 1 {
		t.Errorf("broken recognized: %+v", h.tracker.History())
	}
}

func TestOwnOperationsAreNotRecognizedTwice(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	phases := NewPhases()
	execute, err := h.tracker.Start(h.request(fake, lima.ActionStart))
	if err != nil {
		t.Fatal(err)
	}
	phases.Apply(lima.Event{Instance: "dev", Time: h.clock.Now()})
	fake.instances[0].State = lima.StateRunning

	h.tracker.Reconcile(phases, fake.instances, true)
	h.tracker.Reconcile(phases, fake.instances, true)

	if got := h.tracker.History(); len(got) != 1 || got[0].Recognized {
		t.Errorf("history = %+v", got)
	}
	_ = slices.Clone(h.tracker.History())
	_ = execute
}

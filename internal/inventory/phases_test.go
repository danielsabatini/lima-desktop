package inventory

import (
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestPhaseTracksStartReadyAndStop(t *testing.T) {
	t0 := time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC)
	phases := NewPhases()

	// Lima 2.1.0 and 2.2.0 only emit an event without a step before running.
	phases.Apply(lima.Event{Instance: "dev", Time: t0})
	phase, ok := phases.Get("dev")
	if !ok || phase.State != PhaseBooting || !phase.StartedAt.Equal(t0) || len(phase.Steps) != 0 {
		t.Fatalf("after first event: %+v (%t)", phase, ok)
	}

	// Lima 2.3.0 emits numbered steps.
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0.Add(time.Second), Step: 1, Total: 5, Description: "SSH connection",
	})
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0.Add(20 * time.Second), Step: 1, Total: 5, Description: "SSH connection", Done: true,
	})
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0.Add(20 * time.Second), Step: 2, Total: 5, Description: "User session",
	})
	phase, _ = phases.Get("dev")
	if len(phase.Steps) != 2 || phase.Steps[0].FinishedAt.IsZero() || !phase.Steps[1].FinishedAt.IsZero() {
		t.Fatalf("steps = %+v", phase.Steps)
	}

	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(30 * time.Second), Running: true})
	// Port forwarding events arrive after running without setting Running.
	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(35 * time.Second)})
	phase, _ = phases.Get("dev")
	if phase.State != PhaseReady || phase.Steps[1].FinishedAt.IsZero() {
		t.Fatalf("when ready: %+v", phase)
	}

	phases.Apply(lima.Event{Instance: "dev", Time: t0.Add(time.Minute), Exiting: true})
	phase, _ = phases.Get("dev")
	if phase.State != PhaseExiting || !phase.StartedAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("when exiting: %+v", phase)
	}

	// A new boot starts a fresh record.
	phases.Apply(lima.Event{
		Instance: "dev", Time: t0.Add(2 * time.Minute), Step: 1, Total: 5, Description: "SSH connection",
	})
	phase, _ = phases.Get("dev")
	if phase.State != PhaseBooting || !phase.StartedAt.Equal(t0.Add(2*time.Minute)) || len(phase.Steps) != 1 {
		t.Fatalf("second boot: %+v", phase)
	}
}

func TestPhaseRecordsDegraded(t *testing.T) {
	t0 := time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC)
	phases := NewPhases()

	phases.Apply(lima.Event{Instance: "dev", Time: t0, Running: true, Degraded: true})

	phase, ok := phases.Get("dev")
	if !ok || phase.State != PhaseReady || !phase.Degraded {
		t.Errorf("phase = %+v (%t)", phase, ok)
	}
}

package inventory

import (
	"slices"
	"time"

	"lima-desktop/internal/lima"
)

const (
	// recognizeAfter is how many consecutive matching observations are needed
	// before creating a recognized operation, so that history replay settles.
	recognizeAfter = 2
)

// Reconcile aligns recognized operations with the phases from "limactl watch"
// and the latest listing. Call it after each listing. valid reports that the
// listing succeeded.
func (t *Tracker) Reconcile(phases *Phases, instances []lima.Instance, valid bool) {
	if !valid || phases == nil {
		return
	}
	listed := map[string]lima.Instance{}
	for _, instance := range instances {
		listed[instance.Name] = instance
	}

	t.mu.Lock()
	var changed []Operation
	// Finish or update active recognized operations first.
	for id, operation := range t.operations {
		if !operation.Recognized || !operation.Active() {
			continue
		}
		instance, found := listed[operation.InstanceName]
		phase, hasPhase := phases.Get(operation.InstanceName)
		if updated, ok := t.reconcileActive(operation, instance, found, phase, hasPhase); ok {
			t.operations[id] = updated
			t.revise(updated)
			changed = append(changed, updated)
		}
	}
	// Detect new external operations that match the listing twice in a row.
	changed = append(changed, t.detectExternal(phases, listed)...)
	t.mu.Unlock()

	for _, operation := range changed {
		t.onChange(operation)
	}
}

func (t *Tracker) reconcileActive(
	operation Operation, instance lima.Instance, found bool, phase Phase, hasPhase bool,
) (Operation, bool) {
	if operation.Action == lima.ActionStart {
		return t.reconcileStart(operation, instance, found, phase, hasPhase)
	}
	return t.reconcileStop(operation, instance, found, phase, hasPhase)
}

func (t *Tracker) reconcileStart(
	operation Operation, instance lima.Instance, found bool, phase Phase, hasPhase bool,
) (Operation, bool) {
	switch {
	case !found || instance.State == lima.StateStopped:
		state := StateFailed
		message := "Did not finish"
		if operation.Interrupted {
			state = StateInterrupted
			message = "Interrupted"
		}
		return t.closeRecognized(operation, state, t.now(), message, lima.Instance{}), true
	case hasPhase && phase.State == PhaseReady:
		finishedAt := t.phaseEnd(phase)
		if phase.Degraded {
			return t.closeRecognized(operation, StateUnconfirmed, finishedAt,
				"Completed, but Lima reports degraded", instance), true
		}
		operation.Steps = phase.Steps
		return t.closeRecognized(operation, StateSucceeded, finishedAt, "Succeeded", lima.Instance{}), true
	case hasPhase && phase.State == PhaseBooting && !slices.Equal(operation.Steps, phase.Steps):
		operation.Steps = phase.Steps
		return operation, true
	default:
		return operation, false
	}
}

func (t *Tracker) reconcileStop(
	operation Operation, instance lima.Instance, found bool, phase Phase, hasPhase bool,
) (Operation, bool) {
	if !found || instance.State == lima.StateStopped {
		return t.closeRecognized(operation, StateSucceeded, t.now(), "Succeeded", lima.Instance{}), true
	}
	if hasPhase && phase.State == PhaseBooting {
		// Another start began outside the application.
		return t.closeRecognized(operation, StateUnconfirmed, phase.StartedAt,
			"Completed, but Lima reports "+string(instance.State), instance), true
	}
	return operation, false
}

func (t *Tracker) closeRecognized(
	operation Operation, state State, finishedAt time.Time, message string, instance lima.Instance,
) Operation {
	outcome := OutcomeSucceeded
	if state != StateSucceeded {
		outcome = OutcomeUnconfirmed
	}
	what := operation.InstanceName
	if operation.Action == lima.ActionStart {
		what = "start instance " + what
	} else {
		what = "stop instance " + what
	}
	operation.State = state
	operation.FinishedAt = finishedAt
	operation.Steps = slices.Clone(operation.Steps)
	finishStep(operation.Steps, finishedAt)
	operation.Result = &OperationResult{
		Outcome: outcome, Context: what, Message: message,
		Diagnostic: (lima.Diagnostic{}).WithInstance(instance),
	}
	return operation
}

func (t *Tracker) phaseEnd(phase Phase) time.Time {
	if last := len(phase.Steps) - 1; last >= 0 && !phase.Steps[last].FinishedAt.IsZero() {
		return phase.Steps[last].FinishedAt
	}
	return t.now()
}

func (t *Tracker) detectExternal(phases *Phases, listed map[string]lima.Instance) []Operation {
	if t.candidates == nil {
		t.candidates = map[string]candidate{}
	}
	seen := map[string]bool{}
	var started []Operation

	for name, instance := range listed {
		if t.hasActive(name) {
			delete(t.candidates, name)
			continue
		}
		phase, ok := phases.Get(name)
		action, match := matchingExternal(instance, phase, ok)
		if !match || t.stalePhase(name, phase) {
			delete(t.candidates, name)
			continue
		}
		seen[name] = true
		c := t.candidates[name]
		if c.action != action || !c.startedAt.Equal(phase.StartedAt) {
			c = candidate{action: action, startedAt: phase.StartedAt}
		}
		c.count++
		if c.count < recognizeAfter {
			t.candidates[name] = c
			continue
		}
		delete(t.candidates, name)
		started = append(started, t.startRecognized(name, action, phase))
	}
	for name := range t.candidates {
		if !seen[name] {
			delete(t.candidates, name)
		}
	}
	return started
}

func matchingExternal(instance lima.Instance, phase Phase, hasPhase bool) (lima.Action, bool) {
	if !hasPhase || instance.State != lima.StateRunning {
		return "", false
	}
	switch phase.State {
	case PhaseBooting:
		return lima.ActionStart, true
	case PhaseExiting:
		return lima.ActionStop, true
	default:
		return "", false
	}
}

func (t *Tracker) startRecognized(name string, action lima.Action, phase Phase) Operation {
	t.lastID++
	operation := Operation{
		ID:           t.lastID,
		Action:       action,
		InstanceName: name,
		StartedAt:    phase.StartedAt,
		State:        StateRunning,
		Steps:        phase.Steps,
		Recognized:   true,
	}
	t.operations[operation.ID] = operation
	t.record(operation)
	return operation
}

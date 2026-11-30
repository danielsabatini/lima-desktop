package inventory

import (
	"slices"
	"time"

	"lima-desktop/internal/lima"
)

// stepLimit is the number of steps remembered for an operation.
const stepLimit = 50

// Step is a phase of an operation, with the time it took.
type Step struct {
	Key  string
	Text string
	// FinishedAt is zero for the step in progress.
	StartedAt  time.Time
	FinishedAt time.Time
}

// reporter returns what receives the steps of the active operation of a name.
func (t *Tracker) reporter(name string) lima.ProgressFunc {
	operation, _ := t.Operation(name)
	id := operation.ID
	return func(step lima.Step) { t.report(name, id, step) }
}

// report records a step, ending the previous one. Steps that arrive after the
// operation ended are ignored.
func (t *Tracker) report(name string, id uint64, step lima.Step) {
	t.mu.Lock()
	operation := t.operations[name]
	last := len(operation.Steps) - 1
	same := last >= 0 && operation.Steps[last].Key == step.Key
	if operation.ID != id || !operation.Active() || (same && operation.Steps[last].Text == step.Text) {
		t.mu.Unlock()
		return
	}
	// Copies of the operation share the steps, which are never changed in place.
	steps := slices.Clone(operation.Steps)
	if same {
		steps[last].Text = step.Text
	} else {
		now := t.now()
		finishStep(steps, now)
		steps = append(steps, Step{Key: step.Key, Text: step.Text, StartedAt: now})
		steps = steps[max(0, len(steps)-stepLimit):]
	}
	operation.Steps = steps
	t.operations[name] = operation
	t.revise(operation)
	t.mu.Unlock()

	t.onChange(operation)
}

// finishStep ends the step in progress, if there is one.
func finishStep(steps []Step, now time.Time) {
	if last := len(steps) - 1; last >= 0 && steps[last].FinishedAt.IsZero() {
		steps[last].FinishedAt = now
	}
}

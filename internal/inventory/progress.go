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
	Key     string
	Text    string
	Warning bool
	// FinishedAt is zero for the step in progress.
	StartedAt  time.Time
	FinishedAt time.Time
}

// reporter returns what receives the steps of an operation.
func (t *Tracker) reporter(id uint64) lima.ProgressFunc {
	return func(step lima.Step) { t.report(id, step) }
}

// report records a step, ending the previous one. Steps that arrive after the
// operation ended are ignored.
func (t *Tracker) report(id uint64, step lima.Step) {
	t.mu.Lock()
	operation, ok := t.operations[id]
	last := len(operation.Steps) - 1
	same := last >= 0 && operation.Steps[last].Key == step.Key
	if !ok || !operation.Active() || (same && operation.Steps[last].Text == step.Text) {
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
		steps = append(steps, Step{Key: step.Key, Text: step.Text, Warning: step.Warning, StartedAt: now})
		steps = steps[max(0, len(steps)-stepLimit):]
	}
	operation.Steps = steps
	t.operations[id] = operation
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

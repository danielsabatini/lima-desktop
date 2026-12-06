package inventory

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"lima-desktop/internal/lima"
)

// PhaseState is the lifecycle phase observed from "limactl watch".
type PhaseState int

// Possible values of PhaseState.
const (
	PhaseBooting PhaseState = iota + 1
	PhaseReady
	PhaseExiting
)

// Phase is the latest known state of an instance from "limactl watch".
type Phase struct {
	State     PhaseState
	StartedAt time.Time
	Degraded  bool
	Steps     []Step
}

// Phases records the phase of each instance from "limactl watch". It is safe
// for concurrent use.
type Phases struct {
	mu     sync.Mutex
	byName map[string]Phase
}

// NewPhases returns an empty phase table.
func NewPhases() *Phases {
	return &Phases{byName: map[string]Phase{}}
}

// Reset clears the table, for example when Lima changes.
func (p *Phases) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.byName = map[string]Phase{}
}

// Apply updates the phase of event.Instance.
func (p *Phases) Apply(event lima.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()

	phase, known := p.byName[event.Instance]
	switch {
	case event.Exiting:
		finishStep(phase.Steps, event.Time)
		phase.State = PhaseExiting
		phase.StartedAt = event.Time
		phase.Degraded = false
		phase.Steps = nil
	case event.Running:
		finishStep(phase.Steps, event.Time)
		phase.State = PhaseReady
		phase.Degraded = event.Degraded
	case !known || phase.State == PhaseExiting:
		// First event of a new boot.
		phase = Phase{State: PhaseBooting, StartedAt: event.Time}
	}
	if phase.State == PhaseBooting && event.Description != "" && event.Total > 0 {
		phase.Steps = applyPhaseStep(phase.Steps, event)
	}
	p.byName[event.Instance] = phase
}

func applyPhaseStep(steps []Step, event lima.Event) []Step {
	key := fmt.Sprintf("phase %d %s", event.Step, event.Description)
	text := fmt.Sprintf("Step %d of %d: %s", event.Step, event.Total, event.Description)
	steps = slices.Clone(steps)
	if last := len(steps) - 1; last >= 0 && steps[last].Key == key {
		if event.Done && steps[last].FinishedAt.IsZero() {
			steps[last].FinishedAt = event.Time
		}
		return steps
	}
	finishStep(steps, event.Time)
	var finished time.Time
	if event.Done {
		finished = event.Time
	}
	steps = append(steps, Step{Key: key, Text: text, StartedAt: event.Time, FinishedAt: finished})
	return steps[max(0, len(steps)-stepLimit):]
}

// Get returns a copy of the phase of name, if known.
func (p *Phases) Get(name string) (Phase, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	phase, ok := p.byName[name]
	if ok {
		phase.Steps = slices.Clone(phase.Steps)
	}
	return phase, ok
}

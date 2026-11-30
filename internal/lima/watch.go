package lima

import (
	"context"
	"encoding/json"
	"time"
)

// WatchMinimumVersion is the oldest Lima release that offers "limactl watch".
const WatchMinimumVersion = "2.1.0"

// watchRestartDelay is the pause before restarting a failed watch command.
const watchRestartDelay = 5 * time.Second

// Event is one observation of an instance reported by "limactl watch".
type Event struct {
	Instance string
	Time     time.Time
	Running  bool
	Exiting  bool
	Degraded bool
	// Step, Total, Description and Done describe a phase of the boot, when
	// Lima reports it.
	Step        int
	Total       int
	Description string
	Done        bool
}

// Watch follows the events of all instances until ctx is cancelled, restarting
// if limactl exits. It only reports events that can be read safely.
func (c Client) Watch(ctx context.Context, onEvent func(Event)) error {
	return c.watch(ctx, onEvent, sleepContext)
}

func (c Client) watch(ctx context.Context, onEvent func(Event), wait func(context.Context, time.Duration) bool) error {
	for ctx.Err() == nil {
		command := Command{
			Args: []string{"watch", "--json", "--history"},
			OnStdoutLine: func(line []byte) {
				if event, ok := parseEvent(line, c.Redactor); ok {
					onEvent(event)
				}
			},
		}
		_, err := c.Runner.Run(ctx, command)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil && !wait(ctx, watchRestartDelay) {
			return nil
		}
	}
	return nil
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// parseEvent decodes one JSON line from "limactl watch --json". Only the known
// fields are read; invalid lines or names are discarded.
func parseEvent(line []byte, redactor Redactor) (Event, bool) {
	var raw struct {
		Instance string `json:"instance"`
		Event    struct {
			Time   string `json:"time"`
			Status struct {
				Running             bool `json:"running"`
				Exiting             bool `json:"exiting"`
				Degraded            bool `json:"degraded"`
				RequirementProgress *struct {
					Step        int    `json:"step"`
					Total       int    `json:"total"`
					Description string `json:"description"`
					Done        bool   `json:"done"`
				} `json:"requirementProgress"`
			} `json:"status"`
		} `json:"event"`
	}
	if json.Unmarshal(line, &raw) != nil || ValidateName(raw.Instance) != nil {
		return Event{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, raw.Event.Time)
	if err != nil {
		return Event{}, false
	}
	event := Event{
		Instance: raw.Instance,
		Time:     at,
		Running:  raw.Event.Status.Running,
		Exiting:  raw.Event.Status.Exiting,
		Degraded: raw.Event.Status.Degraded,
	}
	if progress := raw.Event.Status.RequirementProgress; progress != nil {
		event.Step = progress.Step
		event.Total = progress.Total
		event.Description = cleanText(progress.Description, redactor)
		event.Done = progress.Done
	}
	return event, true
}

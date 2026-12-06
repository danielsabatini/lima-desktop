package lima

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// WatchMinimumVersion is the oldest Lima release that offers "limactl watch".
const WatchMinimumVersion = "2.1.0"

// watchRestartDelay is the pause before restarting a failed watch command.
const watchRestartDelay = 5 * time.Second

// ansiEscape matches ANSI CSI escape sequences that a compromised guest could
// smuggle into port forwarding fields.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// PortForwardType is the state of a port forwarding event from "limactl watch".
type PortForwardType string

// Possible values of PortForwardType.
const (
	PortForwardForwarding    PortForwardType = "forwarding"
	PortForwardStopping      PortForwardType = "stopping"
	PortForwardFailed        PortForwardType = "failed"
	PortForwardNotForwarding PortForwardType = "not-forwarding"
)

// PortForwardEvent is a port forwarding transition reported by "limactl watch".
// Its strings are untrusted guest/host input: they are sanitized and redacted.
type PortForwardEvent struct {
	Type      PortForwardType
	Protocol  string
	GuestAddr string
	HostAddr  string
	Error     string
}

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
	// PortForward holds a valid port forwarding event, or nil.
	PortForward *PortForwardEvent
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

type rawPortForward struct {
	Type      string `json:"type"`
	Protocol  string `json:"protocol"`
	GuestAddr string `json:"guestAddr"`
	HostAddr  string `json:"hostAddr"`
	Error     string `json:"error"`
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
				PortForward *rawPortForward `json:"portForward"`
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
		Instance:    raw.Instance,
		Time:        at,
		Running:     raw.Event.Status.Running,
		Exiting:     raw.Event.Status.Exiting,
		Degraded:    raw.Event.Status.Degraded,
		PortForward: parsePortForward(raw.Event.Status.PortForward, redactor),
	}
	if progress := raw.Event.Status.RequirementProgress; progress != nil {
		event.Step = progress.Step
		event.Total = progress.Total
		event.Description = cleanText(progress.Description, redactor)
		event.Done = progress.Done
	}
	return event, true
}

// parsePortForward validates and sanitizes a portForward status object. Invalid
// types, protocols or missing addresses are discarded without rejecting the
// enclosing lifecycle event.
func parsePortForward(raw *rawPortForward, redactor Redactor) *PortForwardEvent {
	if raw == nil {
		return nil
	}
	kind := PortForwardType(raw.Type)
	switch kind {
	case PortForwardForwarding, PortForwardStopping, PortForwardFailed, PortForwardNotForwarding:
	default:
		return nil
	}
	switch raw.Protocol {
	case "tcp", "udp", "unix":
	default:
		return nil
	}
	guest := cleanWatchValue(raw.GuestAddr, redactor)
	host := cleanWatchValue(raw.HostAddr, redactor)
	if guest == "" || (kind == PortForwardForwarding && host == "") {
		return nil
	}
	return &PortForwardEvent{
		Type:      kind,
		Protocol:  raw.Protocol,
		GuestAddr: guest,
		HostAddr:  host,
		Error:     cleanWatchText(raw.Error, redactor),
	}
}

// cleanWatchValue strips ANSI escapes and control runes from an address.
func cleanWatchValue(text string, redactor Redactor) string {
	stripped := ansiEscape.ReplaceAllString(redactor.Redact(text), "")
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, stripped)
	cleaned = strings.TrimSpace(cleaned)
	if runes := []rune(cleaned); len(runes) > maxStepRunes {
		cleaned = string(runes[:maxStepRunes-1]) + "…"
	}
	return cleaned
}

// cleanWatchText strips ANSI escapes and turns control runes into spaces for
// human-readable error messages.
func cleanWatchText(text string, redactor Redactor) string {
	return strings.TrimSpace(cleanText(ansiEscape.ReplaceAllString(text, ""), redactor))
}

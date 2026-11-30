package lima

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParseWatchEvent(t *testing.T) {
	redactor := NewRedactor("/home/ana", "")
	for name, line := range map[string]string{
		"header":       "Watching for events...",
		"blank":        "   ",
		"not json":     "{",
		"invalid name": `{"instance":"../x","event":{"time":"2026-11-30T15:00:00Z"}}`,
		"bad time":     `{"instance":"dev","event":{"time":"yesterday"}}`,
	} {
		if _, ok := parseEvent([]byte(line), redactor); ok {
			t.Errorf("%s: accepted", name)
		}
	}

	stepLine := `{"instance":"dev","event":{"time":"2026-11-30T15:00:00Z","status":{` +
		`"requirementProgress":{"step":1,"total":5,"description":"/home/ana/x\t` +
		strings.Repeat("é", 200) + `","done":true},"degraded":true}}}`
	event, ok := parseEvent([]byte(stepLine), redactor)
	if !ok {
		t.Fatal("step event rejected")
	}
	if event.Instance != "dev" || !event.Degraded || event.Step != 1 || event.Total != 5 || !event.Done {
		t.Errorf("event = %+v", event)
	}
	if strings.Contains(event.Description, "/home/ana") || strings.ContainsRune(event.Description, '\t') ||
		len([]rune(event.Description)) > maxStepRunes {
		t.Errorf("description = %q", event.Description)
	}

	endLine := `{"instance":"dev","event":{"time":"2026-11-30T15:01:00Z","status":{"running":true,"exiting":true}}}`
	end, ok := parseEvent([]byte(endLine), redactor)
	if !ok || !end.Running || !end.Exiting {
		t.Errorf("end = %+v, ok = %t", end, ok)
	}
}

type watchRunner struct {
	mu       sync.Mutex
	commands []Command
	outputs  [][]string
	errs     []error
	calls    int
}

func (r *watchRunner) Run(ctx context.Context, command Command) (Result, error) {
	r.mu.Lock()
	i := r.calls
	r.calls++
	r.commands = append(r.commands, command)
	var lines []string
	var err error
	if i < len(r.outputs) {
		lines = r.outputs[i]
	}
	if i < len(r.errs) {
		err = r.errs[i]
	}
	r.mu.Unlock()

	for _, line := range lines {
		command.OnStdoutLine([]byte(line))
	}
	if i >= len(r.errs) && len(r.outputs) <= i {
		<-ctx.Done()
		return Result{}, ctx.Err()
	}
	return Result{}, err
}

func TestClientWatchRestartsAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runner := &watchRunner{
		outputs: [][]string{
			{`{"instance":"dev","event":{"time":"2026-11-30T15:00:00Z","status":{"running":true}}}`},
			{`{"instance":"web","event":{"time":"2026-11-30T15:00:05Z","status":{"exiting":true}}}`},
		},
		errs: []error{&ExitError{Code: 1}},
	}
	var got []string
	var delays []time.Duration
	wait := func(_ context.Context, delay time.Duration) bool {
		delays = append(delays, delay)
		return true
	}

	err := Client{Runner: runner}.watch(ctx, func(event Event) {
		got = append(got, event.Instance)
		if len(got) == 2 {
			cancel()
		}
	}, wait)

	if err != nil {
		t.Fatalf("watch() = %v", err)
	}
	if !slices.Equal(got, []string{"dev", "web"}) || !slices.Equal(delays, []time.Duration{watchRestartDelay}) {
		t.Errorf("got = %v, delays = %v", got, delays)
	}
	if args := runner.commands[0].Args; !slices.Equal(args, []string{"watch", "--json", "--history"}) {
		t.Errorf("args = %q", args)
	}
}

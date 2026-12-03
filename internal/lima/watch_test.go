package lima

import (
	"bytes"
	"context"
	"reflect"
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

func TestParseWatchPortForwardContract(t *testing.T) {
	redactor := NewRedactor("/home/user", "")
	var got []PortForwardEvent
	for line := range bytes.Lines(fixture(t, "v2.3.0", "watch-ports.jsonl")) {
		event, ok := parseEvent(line, redactor)
		if !ok || event.PortForward == nil {
			t.Fatalf("event rejected: %s", line)
		}
		got = append(got, *event.PortForward)
	}
	want := []PortForwardEvent{
		{Type: PortForwardNotForwarding, Protocol: "tcp", GuestAddr: "0.0.0.0:22"},
		{Type: PortForwardForwarding, Protocol: "udp", GuestAddr: "0.0.0.0:5353", HostAddr: "127.0.0.1:5353"},
		{Type: PortForwardForwarding, Protocol: "udp", GuestAddr: "[::]:5353", HostAddr: "127.0.0.1:5353"},
		{Type: PortForwardForwarding, Protocol: "udp", GuestAddr: "[::]:5353", HostAddr: "127.0.0.1:5353"},
		{Type: PortForwardForwarding, Protocol: "tcp", GuestAddr: "0.0.0.0:8080", HostAddr: "127.0.0.1:8080"},
		{Type: PortForwardStopping, Protocol: "tcp", GuestAddr: "0.0.0.0:8080", HostAddr: "127.0.0.1:8080"},
		{
			Type: PortForwardFailed, Protocol: "tcp", GuestAddr: "0.0.0.0:80", HostAddr: "127.0.0.1:80",
			Error: "listen tcp 127.0.0.1:80: bind: permission denied",
		},
		{
			Type: PortForwardForwarding, Protocol: "unix", GuestAddr: "/run/docker.sock",
			HostAddr: "~/.lima/dev/sock/docker.sock",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("port forwards = %+v\nwant %+v", got, want)
	}
}

func TestParseWatchPortForwardSanitizesAndRejectsInvalid(t *testing.T) {
	redactor := NewRedactor("/home/user", "")
	for name, pf := range map[string]string{
		"unknown type":          `{"type":"other","protocol":"tcp","guestAddr":"0.0.0.0:80","hostAddr":"127.0.0.1:80"}`,
		"unknown protocol":      `{"type":"forwarding","protocol":"icmp","guestAddr":"0.0.0.0:80","hostAddr":"127.0.0.1:80"}`,
		"missing guest":         `{"type":"forwarding","protocol":"tcp","hostAddr":"127.0.0.1:80"}`,
		"forwarding no host":    `{"type":"forwarding","protocol":"tcp","guestAddr":"0.0.0.0:80"}`,
		"blank after scrubbing": `{"type":"forwarding","protocol":"tcp","guestAddr":"\u001b[2K\u0007","hostAddr":"127.0.0.1:80"}`,
	} {
		line := `{"instance":"dev","event":{"time":"2026-12-03T19:00:00Z","status":{"running":true,"portForward":` + pf + `}}}`
		event, ok := parseEvent([]byte(line), redactor)
		if !ok {
			t.Fatalf("%s: outer event should still parse", name)
		}
		if event.PortForward != nil {
			t.Errorf("%s: accepted %+v", name, event.PortForward)
		}
	}

	// ANSI escapes, control bytes and the user's home path are stripped/redacted.
	dirty := `{"instance":"dev","event":{"time":"2026-12-03T19:00:00Z","status":{"running":true,"portForward":{` +
		`"type":"failed","protocol":"tcp","guestAddr":"1.2.3.4\u001b[2K:8080\u0007",` +
		`"hostAddr":"127.0.0.1:8080","error":"open /home/user/sock\t\u001b[31mfailed\u001b[0m"}}}}`
	event, ok := parseEvent([]byte(dirty), redactor)
	if !ok || event.PortForward == nil {
		t.Fatalf("dirty event rejected: %+v", event)
	}
	if event.PortForward.GuestAddr != "1.2.3.4:8080" {
		t.Errorf("guestAddr = %q", event.PortForward.GuestAddr)
	}
	if strings.Contains(event.PortForward.Error, "/home/user") || strings.Contains(event.PortForward.Error, "\x1b") ||
		strings.Contains(event.PortForward.Error, "[31m") || !strings.Contains(event.PortForward.Error, "~/sock") {
		t.Errorf("error = %q", event.PortForward.Error)
	}
}

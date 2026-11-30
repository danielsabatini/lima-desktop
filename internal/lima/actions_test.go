package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestClientDoArguments(t *testing.T) {
	for action, verb := range map[Action]string{ActionStart: "start", ActionStop: "stop", ActionRestart: "restart"} {
		t.Run(verb, func(t *testing.T) {
			runner := &fakeRunner{}

			if _, err := (Client{Runner: runner}).Do(context.Background(), action, "dev", nil); err != nil {
				t.Fatalf("Do() error = %v", err)
			}

			command := runner.commands[0]
			// No force, creation or editing flag, and the name after "--".
			if !slices.Equal(command.Args, []string{verb, "--", "dev"}) {
				t.Errorf("args = %q", command.Args)
			}
			// Lifecycle commands outlive the application and have no timeout of ours.
			if !command.Detached || runner.deadline != 0 {
				t.Errorf("detached = %t, deadline = %v", command.Detached, runner.deadline)
			}
		})
	}
}

func TestClientDoRefusesUnsafeInput(t *testing.T) {
	for name, input := range map[string]struct {
		action Action
		name   string
	}{
		"flag as a name": {ActionStop, "--force"},
		"empty name":     {ActionStart, ""},
		"unknown action": {Action("Format"), "dev"},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}

			_, err := Client{Runner: runner}.Do(context.Background(), input.action, input.name, nil)

			var structured *Error
			if !errors.As(err, &structured) || structured.Retryable || len(runner.commands) != 0 {
				t.Errorf("Do() error = %v, commands = %v", err, runner.commands)
			}
		})
	}
}

func TestClientDoFailure(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"expected status Running in /home/ana/x"}`)},
		err:    &ExitError{Code: 1},
	}
	client := Client{Runner: runner, Redactor: NewRedactor("/home/ana", "")}

	diagnostic, err := client.Do(context.Background(), ActionStop, "dev", nil)

	var structured *Error
	if !errors.As(err, &structured) {
		t.Fatalf("Do() error = %v", err)
	}
	if structured.Context != "stop instance dev" || structured.Cause != "expected status Running in ~/x" {
		t.Errorf("error = %+v", structured)
	}
	if structured.SuggestedAction == "" || !structured.Retryable {
		t.Errorf("error = %+v", structured)
	}
	if diagnostic.ExitCode != 1 || !slices.Equal(diagnostic.Messages, []string{"expected status Running in ~/x"}) {
		t.Errorf("diagnostic = %+v", diagnostic)
	}
}

func TestClientDoSuggestsUnprotecting(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(
			`{"level":"fatal","msg":"instance is protected to prohibit accidental removal"}`)},
		err: &ExitError{Code: 1},
	}

	_, err := Client{Runner: runner}.Do(context.Background(), ActionStop, "dev", nil)

	var structured *Error
	if !errors.As(err, &structured) || !strings.Contains(structured.SuggestedAction, "Unprotect") {
		t.Errorf("error = %+v", structured)
	}
}

// The exit code decides success, even if the command printed too much.
func TestClientDoSucceedsWithTooMuchOutput(t *testing.T) {
	runner := &fakeRunner{err: ErrOutputTooLarge}

	if _, err := (Client{Runner: runner}).Do(context.Background(), ActionStart, "dev", nil); err != nil {
		t.Errorf("Do() error = %v", err)
	}
}

func TestCLICommand(t *testing.T) {
	for action, want := range map[Action]string{
		ActionStart: "limactl start dev", ActionStop: "limactl stop dev", ActionRestart: "limactl restart dev",
	} {
		if got, ok := CLICommand(action, "dev"); !ok || got != want {
			t.Errorf("CLICommand(%s) = (%q, %t), want %q", action, got, ok, want)
		}
	}
	// Only validated names are safe to paste into a shell.
	if got, ok := CLICommand(ActionStop, "a; rm -rf /"); ok || got != "" {
		t.Errorf("CLICommand() = (%q, %t) for an unsafe name", got, ok)
	}
	if _, ok := CLICommand(Action("Format"), "dev"); ok {
		t.Error("CLICommand() accepted an unknown action")
	}
}

package lima

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestClientCloneArguments(t *testing.T) {
	runner := &fakeRunner{}
	request := CloneRequest{Name: "dev", NewName: "dev-copy"}
	if _, err := (Client{Runner: runner}).Clone(context.Background(), request, nil); err != nil {
		t.Fatalf("Clone() = %v", err)
	}
	command := runner.commands[0]
	want := []string{"clone", "--", "dev", "dev-copy"}
	if !slices.Equal(command.Args, want) || !command.Detached || runner.deadline != 0 {
		t.Errorf("command = %+v, deadline = %v", command, runner.deadline)
	}
	if got, ok := CloneCommand(request); !ok || got != "limactl clone dev dev-copy" {
		t.Errorf("CloneCommand() = (%q, %t)", got, ok)
	}
}

func TestClientCloneRefusesUnsafeInput(t *testing.T) {
	for name, request := range map[string]CloneRequest{
		"empty source": {NewName: "copy"},
		"empty copy":   {Name: "dev"},
		"same name":    {Name: "dev", NewName: "dev"},
		"flag source":  {Name: "--force", NewName: "copy"},
		"flag copy":    {Name: "dev", NewName: "--start"},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			var structured *Error
			if _, err := (Client{Runner: runner}).Clone(context.Background(), request, nil); !errors.As(err, &structured) {
				t.Fatalf("Clone() = %v", err)
			}
			if len(runner.commands) != 0 {
				t.Errorf("executed %+v", runner.commands)
			}
			if command, ok := CloneCommand(request); ok {
				t.Errorf("CloneCommand() = %q", command)
			}
		})
	}
}

func TestClientCloneFailureKeepsCause(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"cannot clone a running instance"}` + "\n")},
		err:    &ExitError{Code: 1},
	}
	_, err := (Client{Runner: runner}).Clone(context.Background(), CloneRequest{Name: "dev", NewName: "copy"}, nil)
	var structured *Error
	if !errors.As(err, &structured) || structured.Cause != "cannot clone a running instance" {
		t.Errorf("Clone() = %v", err)
	}
}

func TestCloneIsNotAnActionOnDo(t *testing.T) {
	runner := &fakeRunner{}
	if _, err := (Client{Runner: runner}).Do(context.Background(), ActionClone, "dev", nil); err == nil {
		t.Error("Do() accepted Clone")
	}
	if _, ok := CLICommand(ActionClone, "dev"); ok {
		t.Error("CLICommand() built a clone command without a copy name")
	}
	if len(runner.commands) != 0 {
		t.Errorf("executed %+v", runner.commands)
	}
}

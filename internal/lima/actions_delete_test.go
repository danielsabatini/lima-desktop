package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestClientDeleteArguments(t *testing.T) {
	runner := &fakeRunner{}

	if _, err := (Client{Runner: runner}).Do(context.Background(), ActionDelete, "dev", nil); err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	command := runner.commands[0]
	// Never forced (FR-031).
	if !slices.Equal(command.Args, []string{"delete", "--", "dev"}) || !command.Detached {
		t.Errorf("command = %+v", command)
	}
	if got, ok := CLICommand(ActionDelete, "dev"); !ok || got != "limactl delete dev" {
		t.Errorf("CLICommand() = (%q, %t)", got, ok)
	}
}

// Both releases refuse to delete a protected instance with the same words.
func TestClientDeleteOfAProtectedInstance(t *testing.T) {
	for _, quoted := range []string{`\"dev\"`, "`dev`"} {
		runner := &fakeRunner{
			result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"failed to delete instance ` +
				quoted + `: instance is protected to prohibit accidental removal"}`)},
			err: &ExitError{Code: 1},
		}

		_, err := Client{Runner: runner}.Do(context.Background(), ActionDelete, "dev", nil)

		var structured *Error
		if !errors.As(err, &structured) || !strings.Contains(structured.Cause, "instance is protected") ||
			!strings.Contains(structured.SuggestedAction, "Unprotect") {
			t.Errorf("error = %+v", structured)
		}
	}
}

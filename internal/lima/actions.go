package lima

import (
	"context"
	"errors"
	"strings"
)

// Action is a lifecycle operation on an instance.
type Action string

// Actions supported by the application. Forced variants are never used.
const (
	ActionStart   Action = "Start"
	ActionStop    Action = "Stop"
	ActionRestart Action = "Restart"
	ActionDelete  Action = "Delete"
)

// verb returns the limactl subcommand of an action.
func (a Action) verb() (string, bool) {
	switch a {
	case ActionStart, ActionStop, ActionRestart, ActionDelete:
		return strings.ToLower(string(a)), true
	default:
		return "", false
	}
}

// CLICommand returns the command a user can type to perform the action (FR-058).
// ok is false for an unknown action or a name that is not safe to paste into a
// shell.
func CLICommand(action Action, name string) (command string, ok bool) {
	verb, ok := action.verb()
	if !ok || ValidateName(name) != nil {
		return "", false
	}
	return "limactl " + verb + " " + name, true
}

// Do performs an action and waits for limactl to finish. The command is not
// cancelled by ctx and keeps running if the application is closed.
//
// Before calling it with ActionStart, check that the instance exists: Lima
// creates an instance when started with an unknown name.
func (c Client) Do(ctx context.Context, action Action, name string) (Diagnostic, error) {
	verb, ok := action.verb()
	what := strings.ToLower(string(action)) + " instance " + name
	if !ok {
		return Diagnostic{}, &Error{Context: what, Cause: "the action is not supported"}
	}
	if err := ValidateName(name); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}

	// "--" ends the flags, so the name can never be read as one.
	result, err := c.Runner.Run(ctx, Command{Args: []string{verb, "--", name}, Detached: true})
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}

	cause := c.cause(result, err)
	suggestion := "Check the diagnostic details and try again"
	if strings.Contains(cause, "instance is protected") {
		suggestion = "Unprotect it with the Lima CLI"
	}
	return diagnostic, &Error{Context: what, Cause: cause, Retryable: true, SuggestedAction: suggestion, Err: err}
}

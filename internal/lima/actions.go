package lima

import (
	"context"
	"errors"
	"strings"
)

// Action is an operation on an instance.
type Action string

// Actions supported by the application. Forced variants are never used.
const (
	ActionStart   Action = "Start"
	ActionStop    Action = "Stop"
	ActionRestart Action = "Restart"
	ActionDelete  Action = "Delete"
	// ActionProtect and ActionUnprotect turn the protection against deletion on
	// and off.
	ActionProtect   Action = "Protect"
	ActionUnprotect Action = "Unprotect"
	// ActionCreate, ActionEdit, ActionRename and ActionClone are run by
	// Client.Create, Client.Edit and Client.Clone, not by Client.Do.
	ActionCreate  Action = "Create"
	ActionEdit    Action = "Edit"
	ActionRename  Action = "Rename"
	ActionClone   Action = "Clone"
	ActionShell   Action = "Shell"
	ActionConsole Action = "Console"
	// ActionDisplay opens the graphical display of the instance in a viewer.
	ActionDisplay Action = "Display"
	// ActionSnapshots opens the snapshots of an instance. The other three are run
	// by Client.Snapshot.
	ActionSnapshots      Action = "Snapshots"
	ActionSnapshotCreate Action = "Create snapshot"
	ActionSnapshotApply  Action = "Apply snapshot"
	ActionSnapshotDelete Action = "Delete snapshot"
	// ActionDiskResize and ActionDiskUnlock act on a Lima disk, which is not an
	// instance; they are run by Client.Disk, as are ActionCreate and
	// ActionDelete when the target is a disk.
	ActionDiskResize Action = "Resize"
	ActionDiskUnlock Action = "Unlock"
)

// verb returns the limactl subcommand of an action.
func (a Action) verb() (string, bool) {
	switch a {
	case ActionStart, ActionStop, ActionRestart, ActionDelete, ActionProtect, ActionUnprotect:
		return strings.ToLower(string(a)), true
	default:
		return "", false
	}
}

// CLICommand returns the command a user can type to perform the action (FR-058).
// ok is false for an unknown action or a name that is not safe to paste into a
// shell.
func CLICommand(action Action, name string) (command string, ok bool) {
	if action == ActionShell {
		return shellCommand(name)
	}
	verb, ok := action.verb()
	if !ok || ValidateName(name) != nil {
		return "", false
	}
	return "limactl " + verb + " " + name, true
}

// Do performs an action and waits for limactl to finish. The command is not
// cancelled by ctx and keeps running if the application is closed. progress,
// which may be nil, receives the steps reported meanwhile.
//
// Before calling it with ActionStart, check that the instance exists: Lima
// creates an instance when started with an unknown name.
func (c Client) Do(ctx context.Context, action Action, name string, progress ProgressFunc) (Diagnostic, error) {
	verb, ok := action.verb()
	what := strings.ToLower(string(action)) + " instance " + name
	if !ok {
		return Diagnostic{}, &Error{Context: what, Cause: "the action is not supported"}
	}
	if err := ValidateName(name); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}

	// "--" ends the flags, so the name can never be read as one.
	result, err := c.Runner.Run(ctx, c.lifecycle([]string{verb, "--", name}, progress))
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}

	cause := c.cause(result, err)
	suggestion := "Check the diagnostic details and try again"
	if strings.Contains(cause, "instance is protected") {
		suggestion = "Unprotect the instance before trying again"
	}
	return diagnostic, &Error{Context: what, Cause: cause, Retryable: true, SuggestedAction: suggestion, Err: err}
}

// lifecycle builds a command that changes instances, following its progress if
// asked to.
func (c Client) lifecycle(args []string, progress ProgressFunc) Command {
	command := Command{Args: args, Detached: true}
	if progress != nil {
		reader := &progressReader{report: progress, redactor: c.Redactor}
		command.OnStderrLine = reader.line
	}
	return command
}

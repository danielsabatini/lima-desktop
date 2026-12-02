package lima

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode"
)

const (
	// maxSnapshotName limits the names that the application gives.
	maxSnapshotName = 64
	notSnapshot     = "the action is not a snapshot action"
)

var (
	snapshotNamePattern = regexp.MustCompile(`^[A-Za-z0-9]+([._-][A-Za-z0-9]+)*$`)
	snapshotLetter      = regexp.MustCompile(`[A-Za-z]`)
	onlyDigits          = regexp.MustCompile(`^[0-9]+$`)
)

// ValidateSnapshotName checks a name for a new snapshot. A letter is required
// because Lima 2.0.0 takes a number for the identifier of another snapshot.
func ValidateSnapshotName(name string) error {
	if len(name) > maxSnapshotName || !snapshotNamePattern.MatchString(name) || !snapshotLetter.MatchString(name) {
		return errors.New("the snapshot name is not valid")
	}
	return nil
}

// SnapshotAddressable reports whether Lima can be asked to act on an existing
// snapshot, which may have been named outside the application.
func SnapshotAddressable(tag string) bool {
	return tag != "" && !onlyDigits.MatchString(tag) && !strings.ContainsFunc(tag, unicode.IsControl)
}

// snapshotVerb returns the limactl subcommand of a snapshot action.
func snapshotVerb(action Action) (string, bool) {
	switch action {
	case ActionSnapshotCreate:
		return "create", true
	case ActionSnapshotApply:
		return "apply", true
	case ActionSnapshotDelete:
		return "delete", true
	default:
		return "", false
	}
}

// SnapshotRequest creates, applies or deletes a snapshot of a stopped instance.
type SnapshotRequest struct {
	Name   string
	Action Action
	Tag    string
}

func (r SnapshotRequest) validate() (verb string, err error) {
	verb, ok := snapshotVerb(r.Action)
	switch {
	case !ok:
		return "", errors.New(notSnapshot)
	case ValidateName(r.Name) != nil:
		return "", errors.New("the instance name is not valid")
	case r.Action == ActionSnapshotCreate:
		return verb, ValidateSnapshotName(r.Tag)
	case !SnapshotAddressable(r.Tag):
		return "", errors.New("the snapshot cannot be told apart safely by Lima")
	default:
		return verb, nil
	}
}

// SnapshotCommand returns the CLI command of a snapshot action, or false if the
// request is incomplete or unsafe.
func SnapshotCommand(request SnapshotRequest) (string, bool) {
	verb, err := request.validate()
	if err != nil {
		return "", false
	}
	return "limactl snapshot " + verb + " --tag=" + shellQuote(request.Tag) + " " + request.Name, true
}

// Snapshot creates, applies or deletes a snapshot and waits for limactl to
// finish.
func (c Client) Snapshot(ctx context.Context, request SnapshotRequest, progress ProgressFunc) (Diagnostic, error) {
	what := strings.ToLower(string(request.Action)) + " of instance " + request.Name
	verb, err := request.validate()
	if err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	// The name travels with its flag and "--" ends the flags, so neither name can
	// be read as an option.
	args := []string{"snapshot", verb, "--tag=" + request.Tag, "--", request.Name}
	result, err := c.Runner.Run(ctx, c.lifecycle(args, progress))
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}
	return diagnostic, &Error{
		Context: what, Cause: c.cause(result, err), Retryable: true,
		SuggestedAction: "Check the diagnostic details and try again", Err: err,
	}
}

// Snapshots returns the names of the snapshots of an instance, in the order of
// Lima and with repetitions. Lima 2.0.0 cuts a name at its first space.
func (c Client) Snapshots(ctx context.Context, name string) ([]string, error) {
	what := "list snapshots of " + name
	if err := ValidateName(name); err != nil {
		return nil, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}
	output, err := c.query(ctx, what, maxInfoBytes, "snapshot", "list", "--quiet", "--", name)
	if err != nil {
		return nil, err
	}
	var tags []string
	for line := range strings.Lines(string(output)) {
		if tag := strings.TrimRight(line, "\r\n"); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

package lima

import (
	"context"
	"errors"
)

// CloneRequest describes a copy of a stopped instance under a new name.
type CloneRequest struct {
	Name    string
	NewName string
}

func (r CloneRequest) validate() error {
	switch {
	case ValidateName(r.Name) != nil:
		return errors.New("the instance name is not valid")
	case ValidateName(r.NewName) != nil:
		return errors.New("the name of the copy is not valid")
	case r.NewName == r.Name:
		return errors.New("the name of the copy must be different")
	default:
		return nil
	}
}

// CloneCommand returns the CLI command that copies an instance, or false if the
// request is incomplete or unsafe.
func CloneCommand(request CloneRequest) (string, bool) {
	if request.validate() != nil {
		return "", false
	}
	return "limactl clone " + request.Name + " " + request.NewName, true
}

// Clone copies a stopped instance and waits for limactl to finish. The copy is
// never started, nor is the source changed.
func (c Client) Clone(ctx context.Context, request CloneRequest, progress ProgressFunc) (Diagnostic, error) {
	what := "clone instance " + request.Name
	if err := request.validate(); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	// "--" ends the flags so the instance names can never be read as flags.
	args := []string{"clone", "--", request.Name, request.NewName}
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

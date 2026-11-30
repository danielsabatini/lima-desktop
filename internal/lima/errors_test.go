package lima

import (
	"errors"
	"io/fs"
	"testing"
)

func TestError(t *testing.T) {
	var err error = &Error{
		Context:         "list instances",
		Cause:           "limactl did not answer in time",
		Retryable:       true,
		SuggestedAction: "Try again",
		Err:             fs.ErrNotExist,
	}

	if got, want := err.Error(), "list instances: limactl did not answer in time"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Error("errors.Is() = false, want the underlying error to be reachable")
	}
	var structured *Error
	if !errors.As(err, &structured) || !structured.Retryable {
		t.Errorf("errors.As() did not recover the structured error: %#v", structured)
	}
}

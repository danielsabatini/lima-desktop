package inventory

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"syscall"
	"testing"

	"lima-desktop/internal/lima"
)

// listingError wraps a cause as lima.Client.List does.
func listingError(cause error) error {
	return &lima.Error{Context: "list instances", Err: fmt.Errorf("run limactl: %w", cause)}
}

func TestRediscoveryWhenTheExecutableIsLost(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "removed", err: listingError(&fs.PathError{Op: "fork/exec", Err: syscall.ENOENT}), want: true},
		{name: "not executable", err: listingError(&fs.PathError{Op: "fork/exec", Err: syscall.EACCES}), want: true},
		{name: "broken file", err: listingError(&fs.PathError{Op: "fork/exec", Err: syscall.ENOEXEC}), want: true},
		{name: "not found", err: listingError(&exec.Error{Name: "limactl", Err: exec.ErrNotFound}), want: true},
		{name: "limactl failed", err: listingError(&lima.ExitError{Code: 1})},
		{name: "unreadable output", err: listingError(errors.New("invalid"))},
		{name: "success"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rediscovery Rediscovery

			if got := rediscovery.Needed(tt.err); got != tt.want {
				t.Errorf("Needed() = %t, want %t", got, tt.want)
			}
		})
	}
}

// One discovery per loss: a failure that persists must not repeat it at every
// listing.
func TestRediscoveryHappensOnceUntilAListingWorks(t *testing.T) {
	var rediscovery Rediscovery
	lost := listingError(&fs.PathError{Op: "fork/exec", Err: syscall.ENOENT})

	steps := []struct {
		err  error
		want bool
	}{
		{err: lost, want: true},
		{err: lost},
		{err: listingError(&lima.ExitError{Code: 1})},
		{err: lost},
		{},
		{err: lost, want: true},
	}
	for i, step := range steps {
		if got := rediscovery.Needed(step.err); got != step.want {
			t.Errorf("step %d: Needed() = %t, want %t", i, got, step.want)
		}
	}
}

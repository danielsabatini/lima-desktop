package inventory

import (
	"errors"
	"io/fs"
	"os/exec"
)

// Rediscovery decides when the environment must be discovered again because the
// Lima executable was removed or replaced while the application is open
// (research.md R10). It is not safe for concurrent use.
type Rediscovery struct {
	// requested prevents repeating the discovery while the loss persists.
	requested bool
}

// Needed receives the error of the latest listing, nil on success. It reports
// true once for each loss of the executable.
func (r *Rediscovery) Needed(listing error) bool {
	if listing == nil {
		r.requested = false
		return false
	}
	if r.requested || !notExecuted(listing) {
		return false
	}
	r.requested = true
	return true
}

// notExecuted reports that limactl could not be started at all, which is
// different from running and failing.
func notExecuted(err error) bool {
	var pathErr *fs.PathError
	var lookupErr *exec.Error
	return errors.As(err, &pathErr) || errors.As(err, &lookupErr)
}

package lima

import (
	"errors"
	"fmt"
	"regexp"
)

// maxNameLength and namePattern reproduce the identifier rule of Lima
// (pkg/identifiers/validate.go in github.com/lima-vm/lima, itself derived from
// containerd, Apache-2.0). Only the rule is reproduced, not the code.
const maxNameLength = 76

// namePattern accepts alphanumeric groups joined by a single ".", "_" or "-".
// A valid name therefore never starts with "-" and cannot be read as a flag.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9]+(?:[._-][A-Za-z0-9]+)*$`)

// ErrInvalidName reports an instance name that must not be passed to limactl.
var ErrInvalidName = errors.New("invalid instance name")

// ValidateName checks an instance name before it is used in a command.
func ValidateName(name string) error {
	if len(name) > maxNameLength {
		return fmt.Errorf("%w: longer than %d characters", ErrInvalidName, maxNameLength)
	}
	if !namePattern.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	return nil
}

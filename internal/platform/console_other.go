//go:build !linux && !darwin

package platform

import (
	"errors"
	"io"
	"io/fs"
)

func checkSocketOwner(fs.FileInfo) error {
	return errors.New("serial console is not supported on this host")
}

// IsTerminal reports false on hosts where the serial console is not supported.
func IsTerminal(io.Reader) bool {
	return false
}

func enterRawTerminal(io.Reader) func() {
	return func() {
		// Nothing to restore.
	}
}

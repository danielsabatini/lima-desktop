//go:build !unix

package platform

import (
	"context"
	"errors"
)

var errTerminalRequestUnsupported = errors.New("terminal requests are not supported on this host")

func openMacTerminal(context.Context, []string) error {
	return errTerminalRequestUnsupported
}

// RunTerminalRequest is only available on Unix systems.
func RunTerminalRequest(string, func(string) bool) error {
	return errTerminalRequestUnsupported
}

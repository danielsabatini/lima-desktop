//go:build darwin

package platform

import "golang.org/x/sys/unix"

// The ioctl requests that read and write the terminal settings are named
// differently on each Unix system.
const (
	getTermiosRequest = unix.TIOCGETA
	setTermiosRequest = unix.TIOCSETA
)

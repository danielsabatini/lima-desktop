//go:build linux || darwin

package platform

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func checkSocketOwner(info fs.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errorsUnsupportedOwner()
	}
	if int(stat.Uid) != os.Getuid() {
		return fmt.Errorf("%w: serial.sock is owned by user %d", ErrUnsafeDir, stat.Uid)
	}
	return nil
}

func errorsUnsupportedOwner() error {
	return fmt.Errorf("%w: cannot read the owner of serial.sock", ErrUnsafeDir)
}

// IsTerminal reports whether r is backed by a terminal device.
func IsTerminal(r io.Reader) bool {
	file, ok := r.(*os.File)
	if !ok {
		return false
	}
	_, err := unix.IoctlGetTermios(int(file.Fd()), getTermiosRequest)
	return err == nil
}

// enterRawTerminal puts r into raw mode if it is a TTY and returns a function
// that restores the previous terminal settings.
func enterRawTerminal(r io.Reader) func() {
	noop := func() {
		// Not a terminal; nothing to restore.
	}
	file, ok := r.(*os.File)
	if !ok {
		return noop
	}
	fd := int(file.Fd())
	original, err := unix.IoctlGetTermios(fd, getTermiosRequest)
	if err != nil {
		return noop
	}
	raw := *original
	raw.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	raw.Oflag &^= unix.OPOST
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	raw.Cflag &^= unix.CSIZE | unix.PARENB
	raw.Cflag |= unix.CS8
	raw.Cc[unix.VMIN] = 1
	raw.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(fd, setTermiosRequest, &raw); err != nil {
		return noop
	}
	return func() {
		_ = unix.IoctlSetTermios(fd, setTermiosRequest, original)
	}
}

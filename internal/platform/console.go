package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	// serialSocketName is the QEMU serial socket documented by Lima Internals.
	serialSocketName = "serial.sock"
	// consoleDetachKey is Ctrl+] (ASCII GS), matching telnet and virsh console.
	consoleDetachKey byte = 0x1d
	// consoleDialTimeout bounds the connection attempt to the local Unix socket.
	consoleDialTimeout = 5 * time.Second
)

// ValidateSerialSocket checks that dir is a real absolute directory containing
// a non-symlink Unix socket named serial.sock owned by the current user.
func ValidateSerialSocket(dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", errors.New("the instance directory path is not absolute")
	}
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return "", fmt.Errorf("inspect instance directory: %w", err)
	}
	if !dirInfo.IsDir() {
		return "", errors.New("the instance directory is not a regular directory")
	}

	socketPath := filepath.Join(dir, serialSocketName)
	sockInfo, err := os.Lstat(socketPath)
	if err != nil {
		return "", fmt.Errorf("serial console socket is not available: %w", err)
	}
	if sockInfo.Mode()&fs.ModeSocket == 0 {
		return "", errors.New("serial.sock is not a Unix socket")
	}
	if err := checkSocketOwner(sockInfo); err != nil {
		return "", err
	}
	return socketPath, nil
}

// HasSerialSocket reports whether dir contains a usable serial.sock.
func HasSerialSocket(dir string) bool {
	_, err := ValidateSerialSocket(dir)
	return err == nil
}

// RunSerialConsole connects in/out to the QEMU serial.sock of instance name in
// dir until the user presses Ctrl+], the peer closes, or ctx is cancelled.
func RunSerialConsole(ctx context.Context, name, dir string, in io.Reader, out io.Writer) error {
	socketPath, err := ValidateSerialSocket(dir)
	if err != nil {
		return err
	}
	dialer := net.Dialer{Timeout: consoleDialTimeout}
	conn, err := dialer.DialContext(ctx, "unix", socketPath)
	if err != nil {
		return fmt.Errorf("connect to serial console: %w", err)
	}
	defer func() { _ = conn.Close() }()

	restore := enterRawTerminal(in)
	defer restore()

	if _, err := fmt.Fprintf(out, "Connected to serial console of %s. Press Ctrl+] to detach.\r\n", name); err != nil {
		return err
	}
	return bridgeConsole(ctx, conn, in, out)
}

func bridgeConsole(ctx context.Context, conn net.Conn, in io.Reader, out io.Writer) error {
	var copyErr error
	socketDone := make(chan struct{})
	go func() {
		defer close(socketDone)
		_, copyErr = io.Copy(out, conn)
	}()

	detached := make(chan bool, 1)
	go func() {
		detached <- forwardConsoleInput(conn, in)
		_ = conn.Close()
	}()

	var reason string
	var result error
	select {
	case <-socketDone:
		reason = "\r\nConnection closed.\r\n"
		if copyErr != nil && !errors.Is(copyErr, net.ErrClosed) {
			result = copyErr
		}
	case isDetach := <-detached:
		_ = conn.Close()
		<-socketDone
		if isDetach {
			reason = "\r\nDetached.\r\n"
		} else {
			reason = "\r\nConnection closed.\r\n"
		}
	case <-ctx.Done():
		_ = conn.Close()
		<-socketDone
		return ctx.Err()
	}

	_, _ = io.WriteString(out, reason)
	return result
}

// forwardConsoleInput copies bytes from in to conn until EOF, error or Ctrl+].
// It returns true when the detach key was pressed.
func forwardConsoleInput(conn io.Writer, in io.Reader) bool {
	buf := make([]byte, 256)
	for {
		n, err := in.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if idx := bytes.IndexByte(chunk, consoleDetachKey); idx >= 0 {
				if idx > 0 {
					_, _ = conn.Write(chunk[:idx])
				}
				return true
			}
			if _, writeErr := conn.Write(chunk); writeErr != nil {
				return false
			}
		}
		if err != nil {
			return false
		}
	}
}

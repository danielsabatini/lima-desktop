package singleinstance

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"lima-desktop/internal/platform"
)

const (
	socketName = "instance.sock"
	// The protocol has one fixed message and one fixed answer.
	focusMessage = "focus\n"
	focusAnswer  = "ok\n"
	// maxMessageBytes and deadline limit what a client can make the server do.
	maxMessageBytes = 16
	deadline        = time.Second
)

// ErrAlreadyRunning reports that another copy of the application is open. It was
// asked to show its window.
var ErrAlreadyRunning = errors.New("another copy is already running")

// Server is held by the only copy of the application.
type Server struct {
	listener *net.UnixListener
}

// Acquire makes this the only copy of the application, using a socket in dir.
//
// It returns ErrAlreadyRunning if another copy answers there. Any other error
// means that the check is not possible, for example because dir is not private;
// the caller may continue without it.
func Acquire(dir string) (*Server, error) {
	if err := platform.EnsurePrivateDir(dir); err != nil {
		return nil, fmt.Errorf("prepare the socket directory: %w", err)
	}
	address := &net.UnixAddr{Name: filepath.Join(dir, socketName), Net: "unix"}

	info, err := os.Lstat(address.Name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("inspect the socket: %w", err)
	// Only a socket may be removed below.
	case info.Mode()&fs.ModeSocket == 0:
		return nil, fmt.Errorf("%w: %q is not a socket", platform.ErrUnsafeDir, address.Name)
	default:
		if err := askForFocus(address.Name); !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, err
		}
		// Nobody listens: a copy that failed left the socket behind.
		if err := os.Remove(address.Name); err != nil {
			return nil, fmt.Errorf("remove the old socket: %w", err)
		}
	}

	listener, err := net.ListenUnix("unix", address)
	if err != nil {
		return nil, fmt.Errorf("listen on the socket: %w", err)
	}
	// The process umask may let the group connect.
	if err := os.Chmod(address.Name, 0o600); err != nil {
		return nil, errors.Join(fmt.Errorf("restrict the socket: %w", err), listener.Close())
	}
	return &Server{listener: listener}, nil
}

// askForFocus is the client side. It returns ErrAlreadyRunning if the
// connection is accepted, even without an answer, and the failure otherwise.
func askForFocus(path string) error {
	connection, err := net.DialTimeout("unix", path, deadline)
	if err != nil {
		return fmt.Errorf("connect to the socket: %w", err)
	}
	// Nothing depends on how the exchange ends: another copy is listening.
	defer func() { _ = connection.Close() }()

	if err := connection.SetDeadline(time.Now().Add(deadline)); err != nil {
		return ErrAlreadyRunning
	}
	if _, err := io.WriteString(connection, focusMessage); err != nil {
		return ErrAlreadyRunning
	}
	// Waiting for the answer gives the other copy time to read the message.
	_, _ = io.ReadFull(connection, make([]byte, len(focusAnswer)))
	return ErrAlreadyRunning
}

// Serve answers other copies, one at a time, calling onFocus for each valid
// request. It returns after Close.
func (s *Server) Serve(logger *slog.Logger, onFocus func()) {
	for {
		connection, err := s.listener.AcceptUnix()
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				logger.Warn("single instance channel stopped", "error", err)
			}
			return
		}
		answer(connection, logger, onFocus)
	}
}

func answer(connection net.Conn, logger *slog.Logger, onFocus func()) {
	defer func() {
		if err := connection.Close(); err != nil {
			logger.Debug("close single instance connection", "error", err)
		}
	}()
	if err := connection.SetDeadline(time.Now().Add(deadline)); err != nil {
		logger.Warn("single instance connection", "error", err)
		return
	}

	// The content of an invalid message is not logged.
	message, err := bufio.NewReader(io.LimitReader(connection, maxMessageBytes)).ReadString('\n')
	if message != focusMessage {
		logger.Warn("invalid single instance message", "error", err)
		return
	}
	// The request is honoured even if the other copy no longer waits.
	if _, err := io.WriteString(connection, focusAnswer); err != nil {
		logger.Debug("answer single instance request", "error", err)
	}
	onFocus()
}

// Close stops listening and removes the socket.
func (s *Server) Close() error {
	return s.listener.Close()
}

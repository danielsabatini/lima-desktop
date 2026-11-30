//go:build unix

package singleinstance

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/platform"
)

// socketDir returns a directory short enough for the path of a Unix socket.
func socketDir(t *testing.T) string {
	t.Helper()
	base, err := os.MkdirTemp("", "si")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(base); err != nil {
			t.Error(err)
		}
	})
	return filepath.Join(base, "private")
}

// syncBuffer is a log that can be written and read from different goroutines.
type syncBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

type running struct {
	dir     string
	focused chan struct{}
	log     *syncBuffer
	server  *Server
}

// serve acquires the instance and answers until the test ends.
func serve(t *testing.T, dir string) running {
	t.Helper()
	server, err := Acquire(dir)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	r := running{dir: dir, focused: make(chan struct{}, 10), log: &syncBuffer{}, server: server}
	done := make(chan struct{})
	go func() {
		defer close(done)
		server.Serve(slog.New(slog.NewTextHandler(r.log, nil)), func() { r.focused <- struct{}{} })
	}()
	t.Cleanup(func() {
		_ = server.Close()
		<-done
	})
	return r
}

func (r running) dial(t *testing.T) net.Conn {
	t.Helper()
	connection, err := net.Dial("unix", filepath.Join(r.dir, socketName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	if err := connection.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return connection
}

func (r running) assertNotFocused(t *testing.T) {
	t.Helper()
	if len(r.focused) != 0 {
		t.Error("focus was requested")
	}
}

func TestSecondCopyAsksTheFirstForFocus(t *testing.T) {
	first := serve(t, socketDir(t))

	for range 2 {
		server, err := Acquire(first.dir)

		if server != nil || !errors.Is(err, ErrAlreadyRunning) {
			t.Fatalf("Acquire() = (%v, %v)", server, err)
		}
		select {
		case <-first.focused:
		case <-time.After(5 * time.Second):
			t.Fatal("focus was not requested")
		}
	}
}

func TestInvalidMessagesAreClosedWithoutAnswer(t *testing.T) {
	for name, message := range map[string]string{
		"unknown":     "quit\n",
		"no newline":  "focus",
		"extra text":  "focus now\n",
		"too long":    strings.Repeat("x", 64) + "\n",
		"empty":       "\n",
		"wrong case":  "FOCUS\n",
		"leading gap": " focus\n",
	} {
		t.Run(name, func(t *testing.T) {
			first := serve(t, socketDir(t))
			connection := first.dial(t)

			if _, err := connection.Write([]byte(message)); err != nil {
				t.Fatal(err)
			}
			if name == "no newline" {
				if err := connection.(*net.UnixConn).CloseWrite(); err != nil {
					t.Fatal(err)
				}
			}
			// A reset is possible when unread bytes remain.
			answer, _ := io.ReadAll(connection)

			if len(answer) != 0 {
				t.Errorf("answer = %q", answer)
			}
			first.assertNotFocused(t)
			if !strings.Contains(first.log.String(), "invalid single instance message") {
				t.Errorf("log = %q", first.log.String())
			}
		})
	}
}

func TestIdleConnectionIsClosedAndDoesNotBlockOthers(t *testing.T) {
	first := serve(t, socketDir(t))
	idle := first.dial(t)
	start := time.Now()

	answer, err := io.ReadAll(idle)

	if elapsed := time.Since(start); err != nil || len(answer) != 0 || elapsed > 3*time.Second {
		t.Fatalf("idle connection: answer = %q, error = %v, after %v", answer, err, elapsed)
	}
	first.assertNotFocused(t)
	if _, err := Acquire(first.dir); !errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("Acquire() error = %v", err)
	}
}

func TestCloseRemovesTheSocket(t *testing.T) {
	first := serve(t, socketDir(t))

	if err := first.server.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if _, err := os.Lstat(filepath.Join(first.dir, socketName)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Lstat() error = %v, want a removed socket", err)
	}
}

func TestStaleSocketIsReplaced(t *testing.T) {
	dir := socketDir(t)
	if err := platform.EnsurePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	// A socket left behind by a copy that failed.
	old, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(dir, socketName), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	old.SetUnlinkOnClose(false)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	serve(t, dir)

	if _, err := Acquire(dir); !errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("Acquire() error = %v", err)
	}
}

// Anything that is not a socket is never removed.
func TestOtherFilesAreNotRemoved(t *testing.T) {
	for name, prepare := range map[string]func(path string) error{
		"file":          func(path string) error { return os.WriteFile(path, []byte("keep"), 0o600) },
		"symbolic link": func(path string) error { return os.Symlink("/nonexistent", path) },
		"directory":     func(path string) error { return os.Mkdir(path, 0o700) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := socketDir(t)
			if err := platform.EnsurePrivateDir(dir); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, socketName)
			if err := prepare(path); err != nil {
				t.Fatal(err)
			}

			server, err := Acquire(dir)

			if server != nil || !errors.Is(err, platform.ErrUnsafeDir) {
				t.Errorf("Acquire() = (%v, %v)", server, err)
			}
			if _, err := os.Lstat(path); err != nil {
				t.Errorf("the %s was removed: %v", name, err)
			}
		})
	}
}

func TestUnsafeDirectory(t *testing.T) {
	dir := socketDir(t)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: the test needs a directory that others can write.
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}

	server, err := Acquire(dir)

	if server != nil || !errors.Is(err, platform.ErrUnsafeDir) {
		t.Errorf("Acquire() = (%v, %v)", server, err)
	}
}

func TestPathTooLongForASocket(t *testing.T) {
	dir := filepath.Join(socketDir(t), strings.Repeat("d", 120))

	server, err := Acquire(dir)

	if server != nil || err == nil || errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("Acquire() = (%v, %v)", server, err)
	}
}

// The directory already protects the socket; its own permissions do too.
func TestSocketIsOnlyForTheUser(t *testing.T) {
	first := serve(t, socketDir(t))

	info, err := os.Lstat(filepath.Join(first.dir, socketName))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("permissions = %o, want 600", got)
	}
}

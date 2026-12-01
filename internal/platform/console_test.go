package platform

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateSerialSocket(t *testing.T) {
	// Unix socket paths have a short OS limit (~108 bytes), so use MkdirTemp.
	base, err := os.MkdirTemp("", "lima-con")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })

	if _, err := ValidateSerialSocket("relative/dir"); err == nil {
		t.Error("accepted relative directory")
	}
	if _, err := ValidateSerialSocket(filepath.Join(base, "missing")); err == nil {
		t.Error("accepted missing directory")
	}

	dir := filepath.Join(base, "vm")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if HasSerialSocket(dir) {
		t.Error("reported socket before it existed")
	}

	// Regular file named serial.sock must be rejected.
	socketPath := filepath.Join(dir, "serial.sock")
	if err := os.WriteFile(socketPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateSerialSocket(dir); err == nil {
		t.Error("accepted regular file as serial socket")
	}
	_ = os.Remove(socketPath)

	// Real Unix socket in a real directory must be accepted.
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	got, err := ValidateSerialSocket(dir)
	if err != nil || got != socketPath || !HasSerialSocket(dir) {
		t.Fatalf("ValidateSerialSocket() = (%q, %v), has=%t", got, err, HasSerialSocket(dir))
	}

	// Symlink directory must be rejected.
	linkDir := filepath.Join(base, "linkdir")
	if err := os.Symlink(dir, linkDir); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateSerialSocket(linkDir); err == nil {
		t.Error("accepted symlink directory")
	}

	// Symlink socket must be rejected.
	otherDir := filepath.Join(base, "other")
	if err := os.Mkdir(otherDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(socketPath, filepath.Join(otherDir, "serial.sock")); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateSerialSocket(otherDir); err == nil {
		t.Error("accepted symlink serial.sock")
	}
}

func TestRunSerialConsoleDetachesOnCtrlBracket(t *testing.T) {
	base, err := os.MkdirTemp("", "lima-con")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })

	socketPath := filepath.Join(base, "serial.sock")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	received := make(chan string, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.WriteString(conn, "login: ")
		data, _ := io.ReadAll(conn)
		received <- string(data)
	}()

	// Send "root\n", Ctrl+C (must pass through), Ctrl+] (must detach) and ignored trailing bytes.
	input := bytes.NewReader([]byte{'r', 'o', 'o', 't', '\n', 0x03, consoleDetachKey, 'x'})
	var output bytes.Buffer
	if err := RunSerialConsole(context.Background(), "lab-1", base, input, &output); err != nil {
		t.Fatalf("RunSerialConsole() = %v", err)
	}

	gotOut := output.String()
	for _, want := range []string{"Connected to serial console of lab-1", "Ctrl+]", "Detached."} {
		if !strings.Contains(gotOut, want) {
			t.Errorf("output missing %q: %q", want, gotOut)
		}
	}
	if gotIn := <-received; gotIn != "root\n\x03" {
		t.Errorf("guest received %q, want %q", gotIn, "root\n\x03")
	}
}

func TestRunSerialConsoleEndsWhenPeerCloses(t *testing.T) {
	base, err := os.MkdirTemp("", "lima-con")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })

	listener, err := net.Listen("unix", filepath.Join(base, "serial.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		_, _ = io.WriteString(conn, "Power down\r\n")
		_ = conn.Close()
	}()

	inReader, inWriter := io.Pipe()
	defer func() { _ = inWriter.Close() }()

	var output bytes.Buffer
	if err := RunSerialConsole(context.Background(), "lab-1", base, inReader, &output); err != nil {
		t.Fatalf("RunSerialConsole() = %v", err)
	}
	if !strings.Contains(output.String(), "Power down") || !strings.Contains(output.String(), "Connection closed.") {
		t.Errorf("output = %q", output.String())
	}
}

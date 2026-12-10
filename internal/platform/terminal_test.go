package platform

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"
)

func TestTerminalSelection(t *testing.T) {
	ctx := context.Background()
	lookup := func(name string) (string, error) {
		if name == "xdg-terminal-exec" || name == "konsole" {
			return "/bin/" + name, nil
		}
		return "", exec.ErrNotFound
	}
	command := []string{"/path with spaces/limactl", "shell", "--start=false", "--", "web"}
	for _, example := range []struct {
		configured bool
		path       string
		prefix     []string
	}{
		{true, "/bin/xdg-terminal-exec", []string{"--"}},
		{false, "/bin/konsole", []string{"--separate", "-e"}},
	} {
		path, args, err := terminalCommand(ctx, "linux", command, lookup,
			func(context.Context, string) bool { return example.configured })
		if err != nil || path != example.path || !slices.Equal(args, append(example.prefix, command...)) {
			t.Errorf("terminalCommand() = %q, %q, %v", path, args, err)
		}
	}
	missing := func(string) (string, error) { return "", exec.ErrNotFound }
	for _, host := range []string{"linux", "darwin"} {
		_, _, err := terminalCommand(ctx, host, command, missing, nil)
		if err == nil {
			t.Errorf("%s: no error for missing terminal", host)
		}
	}
	gnome := func(name string) (string, error) {
		if name == "gnome-terminal" {
			return "/bin/gnome-terminal", nil
		}
		return missing(name)
	}
	_, args, err := terminalCommand(ctx, "linux", command, gnome, nil)
	if err != nil || !slices.Equal(args, append([]string{"--window", "--"}, command...)) {
		t.Errorf("GNOME arguments = %q, %v", args, err)
	}
}

func TestStartTerminalFailure(t *testing.T) {
	if err := startTerminal(context.Background(), t.TempDir()+"/missing", nil); err == nil {
		t.Error("starting a missing launcher succeeded")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := startTerminal(ctx, "unused", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled launch = %v", err)
	}
}

func TestStartTerminalProcess(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := startTerminal(ctx, executable, []string{"-test.run=^$"}); err != nil {
		t.Fatalf("launch: %v", err)
	}
}

func TestOpenTerminalWithoutLauncher(t *testing.T) {
	// Only Linux looks for a terminal in PATH. macOS asks /usr/bin/open for
	// Terminal, which would open a real window: that path is tested with an
	// injected launcher in terminal_request_test.go.
	if runtime.GOOS == "darwin" {
		t.Skip("macOS does not look for a terminal in PATH")
	}
	t.Setenv("PATH", t.TempDir())
	if err := OpenTerminal(context.Background(), []string{"/usr/bin/limactl"}); err == nil {
		t.Error("opening a terminal with an empty search path succeeded")
	}
}

func TestXDGProbeRejectsUnavailableLauncher(t *testing.T) {
	if xdgTerminalConfigured(context.Background(), t.TempDir()+"/missing") {
		t.Error("an unavailable launcher was treated as configured")
	}
}

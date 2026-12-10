package platform

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"time"
)

// TerminalRequestFlag selects the internal mode that runs a terminal request on
// macOS (see terminal_request.go).
const TerminalRequestFlag = "--terminal-request"

// OpenTerminal starts a terminal for a command and its separate arguments.
// A successful return only means the launcher started.
func OpenTerminal(ctx context.Context, command []string) error {
	if runtime.GOOS == "darwin" {
		return openMacTerminal(ctx, command)
	}
	path, args, err := terminalCommand(ctx, runtime.GOOS, command, exec.LookPath, xdgTerminalConfigured)
	if err != nil {
		return err
	}
	return startTerminal(ctx, path, args)
}

func terminalCommand(
	ctx context.Context, host string, command []string, lookup func(string) (string, error),
	configured func(context.Context, string) bool,
) (string, []string, error) {
	if host != "linux" {
		return "", nil, errors.New("opening a terminal is not supported on this host")
	}
	if path, err := lookup("xdg-terminal-exec"); err == nil && configured(ctx, path) {
		return path, append([]string{"--"}, command...), nil
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	if path, err := lookup("gnome-terminal"); err == nil {
		return path, append([]string{"--window", "--"}, command...), nil
	}
	if path, err := lookup("konsole"); err == nil {
		return path, append([]string{"--separate", "-e"}, command...), nil
	}
	return "", nil, errors.New("no supported terminal was found")
}

func xdgTerminalConfigured(ctx context.Context, path string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, path, "--print-id").Run() == nil
}

func startTerminal(ctx context.Context, path string, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Do not bind the lifetime of the terminal to the window's context.
	//nolint:gosec // G204: resolution and argv are limited to supported launchers and a validated command.
	cmd := exec.Command(path, args...)
	DetachProcess(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		// Reap the launcher. Its later exit can be a normal session exit,
		// a guest failure or simply the handoff to an existing terminal.
		_ = cmd.Wait()
	}()
	return nil
}

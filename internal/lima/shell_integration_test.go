//go:build integration

package lima_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestIntegrationShellDoesNotStart(t *testing.T) {
	runner, version := lima.IntegrationRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	vm := disposable{ctx: ctx, runner: runner, client: lima.Client{Runner: runner}, name: "shell-test"}
	lima.CreateStoppedInstance(t, runner, vm.name)

	args := integrationShellArgs(t, vm)
	//nolint:gosec // G204: the pinned executable and argv come from the shell contract.
	output, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	if version == "2.0.0" {
		if err != nil || len(output) != 0 {
			t.Errorf("shell of stopped VM: %v, %s", err, output)
		}
	} else {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || !strings.Contains(string(output), "is stopped") {
			t.Errorf("shell of stopped VM: %v, %s", err, output)
		}
	}
	assertIntegrationShellState(t, vm, lima.StateStopped)
}

func TestIntegrationShellInteractive(t *testing.T) {
	// This test requires the same disposable QEMU guest as the lifecycle test.
	if os.Getenv(lifecycleEnv) != "1" {
		t.Skipf("%s is not 1", lifecycleEnv)
	}
	runner, _ := lima.IntegrationRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	vm := disposable{ctx: ctx, runner: runner, client: lima.Client{Runner: runner}, name: "shell-test"}
	vm.create(t)
	vm.do(t, lima.ActionStart, lima.StateRunning)
	assertInteractiveShell(t, vm)
	assertIntegrationShellState(t, vm, lima.StateRunning)
	vm.do(t, lima.ActionStop, lima.StateStopped)
}

func integrationShellArgs(t *testing.T, vm disposable) []string {
	t.Helper()
	args, err := (lima.ShellRequest{Name: vm.name, LimaPath: vm.runner.Path}).Args()
	if err != nil {
		t.Fatal(err)
	}
	return args
}

func assertIntegrationShellState(t *testing.T, vm disposable, want lima.State) {
	t.Helper()
	instances, err := vm.client.List(vm.ctx)
	if err != nil || !only(want)(instances) {
		t.Fatalf("List() = (%+v, %v), want %s", instances, err, want)
	}
}

func assertInteractiveShell(t *testing.T, vm disposable) {
	t.Helper()
	args := integrationShellArgs(t, vm)
	if !slices.Equal(args[1:], []string{"shell", "--start=false", "--", "shell-test"}) {
		t.Fatalf("unexpected interactive argv: %q", args)
	}
	ctx, cancel := context.WithTimeout(vm.ctx, 25*time.Second)
	defer cancel()
	// util-linux script supplies a real PTY without adding a Go dependency.
	// Its command string is constant; the executable path is a quoted env var.
	cmd := exec.CommandContext(ctx, "script", "-qefc",
		`exec "$LIMA_TEST_EXECUTABLE" shell --start=false -- shell-test`, "/dev/null")
	cmd.Env = append(cmd.Environ(), "LIMA_TEST_EXECUTABLE="+args[0])
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		// Wait releases the PTY launcher after either exit or cancellation.
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	})
	reader := bufio.NewReader(output)
	writeShellInput(t, input, "uname -s\n")
	waitForShellOutput(t, reader, "Linux")
	writeShellInput(t, input, "printf 'interrupt-%s\\n' ready; sleep 60\n")
	waitForShellOutput(t, reader, "interrupt-ready")
	writeShellInput(t, input, "\x03")
	writeShellInput(t, input, "printf 'after-%s\\n' interrupt\n")
	waitForShellOutput(t, reader, "after-interrupt")
	writeShellInput(t, input, "exit\n")
	if _, err := io.Copy(io.Discard, reader); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("interactive shell did not exit cleanly: %v", err)
	}
}

func writeShellInput(t *testing.T, input io.Writer, text string) {
	t.Helper()
	if _, err := io.WriteString(input, text); err != nil {
		t.Fatal(err)
	}
}

func waitForShellOutput(t *testing.T, output *bufio.Reader, want string) {
	t.Helper()
	for {
		line, err := output.ReadString('\n')
		if strings.Contains(line, want) {
			return
		}
		if err != nil {
			t.Fatalf("output ended waiting for %q: %v", want, err)
		}
	}
}

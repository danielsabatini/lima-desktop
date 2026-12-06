//go:build integration

package lima_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
	"lima-desktop/internal/platform"
)

func TestIntegrationConsoleStoppedHasNoSocket(t *testing.T) {
	runner, _ := lima.IntegrationRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	vm := disposable{ctx: ctx, runner: runner, client: lima.Client{Runner: runner}, name: "console-test"}
	lima.CreateStoppedInstance(t, runner, vm.name)

	instances, err := vm.client.List(ctx)
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	if instances[0].SerialConsole {
		t.Errorf("stopped instance reported SerialConsole=true")
	}
	if _, err := platform.ValidateSerialSocket(instances[0].Dir); err == nil {
		t.Error("ValidateSerialSocket accepted stopped instance")
	}
}

func TestIntegrationConsoleInteractive(t *testing.T) {
	if os.Getenv(lifecycleEnv) != "1" {
		t.Skipf("%s is not 1", lifecycleEnv)
	}
	runner, _ := lima.IntegrationRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	vm := disposable{ctx: ctx, runner: runner, client: lima.Client{Runner: runner}, name: "console-test"}
	vm.create(t)
	vm.do(t, lima.ActionStart, lima.StateRunning)

	instances, err := vm.client.List(ctx)
	if err != nil || len(instances) != 1 || !instances[0].SerialConsole {
		t.Fatalf("running List() = (%+v, %v), want SerialConsole=true", instances, err)
	}

	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	sessionCtx, stopSession := context.WithTimeout(ctx, 20*time.Second)
	defer stopSession()

	done := make(chan error, 1)
	go func() {
		defer func() { _ = outWriter.Close() }()
		done <- platform.RunSerialConsole(sessionCtx, vm.name, instances[0].Dir, inReader, outWriter)
	}()

	reader := startConsoleCapture(outReader)
	reader.waitForPrompt(t, inWriter)

	// Detach cleanly with Ctrl+] (0x1d) without stopping the VM.
	_, _ = inWriter.Write([]byte{0x1d})
	_ = inWriter.Close()

	if err := <-done; err != nil {
		t.Fatalf("RunSerialConsole() = %v", err)
	}
	if got := reader.finish(); !strings.Contains(got, "Detached.") {
		t.Errorf("console output missing Detached: %q", got)
	}

	assertIntegrationShellState(t, vm, lima.StateRunning)
	vm.do(t, lima.ActionStop, lima.StateStopped)
}

type consoleCapture struct {
	mu         sync.Mutex
	buf        bytes.Buffer
	promptSeen chan struct{}
	done       chan struct{}
}

func startConsoleCapture(out io.Reader) *consoleCapture {
	c := &consoleCapture{promptSeen: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(c.done)
		chunk := make([]byte, 256)
		notified := false
		for {
			n, err := out.Read(chunk)
			if n > 0 && c.appendAndCheck(chunk[:n]) && !notified {
				notified = true
				close(c.promptSeen)
			}
			if err != nil {
				return
			}
		}
	}()
	return c
}

func (c *consoleCapture) appendAndCheck(data []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.buf.Write(data)
	return strings.Contains(c.buf.String(), "login:")
}

func (c *consoleCapture) waitForPrompt(t *testing.T, in io.Writer) {
	t.Helper()
	deadline := time.After(12 * time.Second)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, _ = io.WriteString(in, "\r")
		select {
		case <-c.promptSeen:
			return
		case <-ticker.C:
		case <-deadline:
			c.mu.Lock()
			got := c.buf.String()
			c.mu.Unlock()
			t.Fatalf("did not see serial login prompt; got %q", got)
		}
	}
}

func (c *consoleCapture) finish() string {
	<-c.done
	return c.buf.String()
}

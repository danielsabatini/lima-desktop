//go:build unix

package platform

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestDetachProcessStartsAChildInItsOwnGroup(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	DetachProcess(cmd)

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The child is killed on purpose, so the error returned by Wait is expected.
		if err := cmd.Process.Kill(); err != nil {
			t.Error(err)
		}
		_ = cmd.Wait()
	})

	group, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if group != cmd.Process.Pid {
		t.Errorf("process group = %d, want %d (its own)", group, cmd.Process.Pid)
	}
}

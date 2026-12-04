//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

func TestPIDValidationAndBootSessionMismatch(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "real.pid")
	if err := os.WriteFile(outside, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "ha.pid")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, found := readValidatedPIDFiles(dir, "qemu"); found {
		t.Error("symlinked ha.pid should be rejected")
	}

	dir2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir2, "ha.pid"), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir2, "boot-session.tmp"), []byte("00000000-0000-0000-0000-000000000000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sample := ReadHostProcessesSample("", []ProcessTarget{{Name: "stale", Dir: dir2, VMType: "qemu"}})
	if sample.Instances["stale"].FoundAny {
		t.Errorf("stale boot-session should not find processes: %+v", sample.Instances["stale"])
	}
}

func TestReadHostProcessesSampleCurrentProcess(t *testing.T) {
	dir := t.TempDir()
	pidBytes := []byte(strconv.Itoa(os.Getpid()) + "\n")
	if err := os.WriteFile(filepath.Join(dir, "ha.pid"), pidBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "qemu.pid"), pidBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	snap := ReadHostProcessesSample("", []ProcessTarget{{Name: "self", Dir: dir, VMType: "qemu"}})
	if snap.LogicalCPUs != runtime.NumCPU() || !snap.HostCPUKnown || snap.HostCPUTicks == 0 {
		t.Fatalf("host snapshot fields = %+v", snap)
	}
	inst := snap.Instances["self"]
	if !inst.Supported || !inst.FoundAny || !inst.Complete || len(inst.Processes) == 0 || inst.MemoryBytes == 0 {
		t.Fatalf("instance process sample = %+v", inst)
	}
	if inst.MemoryMethod != MemoryMethodPSS && inst.MemoryMethod != MemoryMethodRSS {
		t.Errorf("MemoryMethod = %v, want PSS or RSS", inst.MemoryMethod)
	}
}

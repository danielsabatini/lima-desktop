//go:build darwin && cgo

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// instanceDir writes the files that Lima keeps in the directory of a running
// instance, with the given PID and boot session.
func instanceDir(t *testing.T, pid int, bootSession string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ha.pid"), []byte(strconv.Itoa(pid)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if bootSession != "" {
		if err := os.WriteFile(filepath.Join(dir, "boot-session.tmp"), []byte(bootSession+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func sampleOf(t *testing.T, dir string) (HostProcessSnapshot, InstanceProcessSample) {
	t.Helper()
	snapshot := ReadHostProcessesSample("", []ProcessTarget{{Name: "dev", Dir: dir, VMType: "vz"}})
	return snapshot, snapshot.Instances["dev"]
}

func TestProcessSampleMeasuresTheProcessOfAnInstance(t *testing.T) {
	boot, ok := readHostBootID()
	if !ok {
		t.Fatal("the boot session of the computer is unknown")
	}
	dir := instanceDir(t, os.Getpid(), boot)

	snapshot, sample := sampleOf(t, dir)

	if !snapshot.HostCPUKnown || snapshot.HostCPUTicks == 0 || snapshot.LogicalCPUs <= 0 {
		t.Errorf("host = %+v", snapshot)
	}
	if len(sample.Processes) == 0 || sample.Processes[0].PID != os.Getpid() {
		t.Fatalf("processes = %+v, want this process", sample.Processes)
	}
	// The memory is the footprint that Activity Monitor shows.
	if !sample.MemoryKnown || sample.MemoryBytes < 1<<20 {
		t.Errorf("memory = %d (known %t), want at least 1 MiB for a Go test", sample.MemoryBytes, sample.MemoryKnown)
	}
	if sample.Processes[0].StartTime == 0 || sample.Processes[0].CPUTicks == 0 {
		t.Errorf("process = %+v, want a start time and some CPU time", sample.Processes[0])
	}
}

// The tree of an instance has the helpers that its process starts, so their
// CPU and memory are counted too.
func TestProcessSampleCountsTheChildrenOfTheProcess(t *testing.T) {
	boot, _ := readHostBootID()
	child := exec.Command("/bin/sleep", "30")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	dir := instanceDir(t, os.Getpid(), boot)

	_, sample := sampleOf(t, dir)

	pids := make([]int, 0, len(sample.Processes))
	for _, process := range sample.Processes {
		pids = append(pids, process.PID)
	}
	if !slices.Contains(pids, os.Getpid()) || !slices.Contains(pids, child.Process.Pid) {
		t.Errorf("processes = %v, want this process and its child %d", pids, child.Process.Pid)
	}
}

func TestProcessCPUTimeAdvancesWithWork(t *testing.T) {
	boot, _ := readHostBootID()
	dir := instanceDir(t, os.Getpid(), boot)
	_, first := sampleOf(t, dir)

	deadline := time.Now().Add(400 * time.Millisecond)
	sink := 0
	for time.Now().Before(deadline) {
		sink++
	}
	_, second := sampleOf(t, dir)

	if len(first.Processes) == 0 || len(second.Processes) == 0 {
		t.Fatal("this process was not found")
	}
	if second.Processes[0].CPUTicks <= first.Processes[0].CPUTicks || sink == 0 {
		t.Errorf("CPU time did not advance: %d -> %d", first.Processes[0].CPUTicks, second.Processes[0].CPUTicks)
	}
	if first.Processes[0].StartTime != second.Processes[0].StartTime {
		t.Errorf("the start time changed: %d -> %d", first.Processes[0].StartTime, second.Processes[0].StartTime)
	}
}

// A PID file left by a previous boot may name any process now.
func TestProcessSampleIgnoresAFileFromAnotherBoot(t *testing.T) {
	dir := instanceDir(t, os.Getpid(), "00000000-0000-0000-0000-000000000000")

	_, sample := sampleOf(t, dir)

	if len(sample.Processes) != 0 || sample.MemoryKnown {
		t.Errorf("sample = %+v, want nothing from a stale boot session", sample)
	}
}

func TestProcessSampleIgnoresUnsafeOrMissingFiles(t *testing.T) {
	boot, _ := readHostBootID()
	for name, pid := range map[string]int{
		"process that does not exist": 2147483000,
		"init":                        1,
		"negative":                    -5,
	} {
		_, sample := sampleOf(t, instanceDir(t, pid, boot))
		if len(sample.Processes) != 0 {
			t.Errorf("%s: processes = %+v, want none", name, sample.Processes)
		}
	}
	_, sample := sampleOf(t, t.TempDir())
	if len(sample.Processes) != 0 {
		t.Errorf("no PID files: processes = %+v", sample.Processes)
	}
}

// Without instances there is nothing to attribute, but the computer is still
// measured.
func TestProcessSampleWithoutTargets(t *testing.T) {
	snapshot := ReadHostProcessesSample("", nil)

	if !snapshot.HostCPUKnown || len(snapshot.Instances) != 0 {
		t.Errorf("snapshot = %+v", snapshot)
	}
}

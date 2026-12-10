//go:build darwin && cgo

package platform

import (
	"strings"
	"testing"
	"time"
)

// These tests read the real counters of the computer that runs them, which is
// the only way to know that the calls to the system are right. They compare
// shapes and ranges, never exact values, because the computer is not idle.

func TestReadHostSampleMeasuresTheComputer(t *testing.T) {
	sample := ReadHostSample(t.TempDir())

	if sample.LogicalCPUs <= 0 {
		t.Errorf("LogicalCPUs = %d", sample.LogicalCPUs)
	}
	if !sample.CPUKnown || sample.CPU.Total == 0 || sample.CPU.Idle > sample.CPU.Total {
		t.Errorf("CPU = %+v (known %t), want idle within a non-zero total", sample.CPU, sample.CPUKnown)
	}
	if !sample.MemoryKnown || sample.Memory.Total < 1<<28 || sample.Memory.Available > sample.Memory.Total {
		t.Errorf("Memory = %+v (known %t)", sample.Memory, sample.MemoryKnown)
	}
	if sample.Memory.Available == 0 {
		t.Errorf("no memory is available: %+v", sample.Memory)
	}
	if !sample.StorageKnown || sample.Storage.Total == 0 || sample.Storage.Used > sample.Storage.Total ||
		sample.Storage.Available > sample.Storage.Total {
		t.Errorf("Storage = %+v (known %t)", sample.Storage, sample.StorageKnown)
	}
	if !sample.IOSupported {
		t.Error("IOSupported = false, want true: the counters of disks and networks are read")
	}
}

func TestHostCPUTicksAdvance(t *testing.T) {
	first := ReadHostSample(t.TempDir())
	// Keep a core busy so that the total moves even on an idle computer.
	deadline := time.Now().Add(1200 * time.Millisecond)
	for time.Now().Before(deadline) {
		_ = first.CPU.Total * 3
	}
	second := ReadHostSample(t.TempDir())

	if !first.CPUKnown || !second.CPUKnown {
		t.Fatal("the CPU is unknown")
	}
	if second.CPU.Total <= first.CPU.Total {
		t.Errorf("total ticks did not advance: %d -> %d", first.CPU.Total, second.CPU.Total)
	}
	if second.CPU.Idle < first.CPU.Idle {
		t.Errorf("idle ticks went back: %d -> %d", first.CPU.Idle, second.CPU.Idle)
	}
}

func TestHostNetworkCountersAreCardsAndNeverGoBack(t *testing.T) {
	first := ReadHostSample(t.TempDir())
	second := ReadHostSample(t.TempDir())

	if !first.NetworksKnown {
		t.Fatal("the networks are unknown")
	}
	if len(first.Networks) == 0 {
		t.Skip("this computer has no network card up")
	}
	for name, counters := range first.Networks {
		if !strings.HasPrefix(name, "en") {
			t.Errorf("%q is not a network card", name)
		}
		if later, ok := second.Networks[name]; ok && (later.RXBytes < counters.RXBytes || later.TXBytes < counters.TXBytes) {
			t.Errorf("%s: counters went back: %+v -> %+v", name, counters, later)
		}
	}
}

func TestHostDiskCountersCoverPhysicalDisksOnly(t *testing.T) {
	first := ReadHostSample(t.TempDir())
	second := ReadHostSample(t.TempDir())

	if !first.DisksKnown {
		t.Fatal("the disks are unknown")
	}
	// A virtual machine without a physical disk has none: the list may be empty,
	// but a disk that is listed must have counters that never go back.
	for name, counters := range first.Disks {
		if later, ok := second.Disks[name]; ok && (later.ReadBytes < counters.ReadBytes || later.WriteBytes < counters.WriteBytes) {
			t.Errorf("%s: counters went back: %+v -> %+v", name, counters, later)
		}
		if !hostDeviceName.MatchString(name) {
			t.Errorf("disk name %q does not match the names the application accepts", name)
		}
	}
}

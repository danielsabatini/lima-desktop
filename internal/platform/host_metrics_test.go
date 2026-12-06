package platform

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseHostStat(t *testing.T) {
	content := "cpu  1000 100 300 8000 200 10 20 30 999 888\ncpu0 500 50 150 4000 100 5 10 15 0 0\n"
	got, ok := parseHostStat([]byte(content))
	if !ok {
		t.Fatal("parseHostStat() ok = false, want true")
	}
	// First 8 fields only (guest/guest_nice 999/888 must not be double-counted):
	// 1000 + 100 + 300 + 8000 + 200 + 10 + 20 + 30 = 9660; idle = 8000 + 200 = 8200.
	if got.Total != 9660 || got.Idle != 8200 {
		t.Errorf("parseHostStat() = %+v, want Total=9660 Idle=8200", got)
	}

	// Minimum 4 fields supported.
	got4, ok := parseHostStat([]byte("cpu 100 0 50 850\n"))
	if !ok || got4.Total != 1000 || got4.Idle != 850 {
		t.Errorf("parseHostStat(4 fields) = (%+v, %t)", got4, ok)
	}

	for _, bad := range []string{"", "cpu0 1 2 3 4\n", "cpu 1 2 3\n", "cpu x 2 3 4\n", "cpu 0 0 0 0\n"} {
		if _, ok := parseHostStat([]byte(bad)); ok {
			t.Errorf("parseHostStat(%q) ok = true, want false", bad)
		}
	}
}

func TestParseHostMemory(t *testing.T) {
	// MemAvailable preferred over MemFree+Buffers+Cached.
	mem, ok := parseHostMemory([]byte("MemTotal: 16000 kB\nMemFree: 1000 kB\nMemAvailable: 10000 kB\nBuffers: 500 kB\nCached: 2000 kB\n"))
	if !ok || mem.Total != 16000*1024 || mem.Available != 10000*1024 {
		t.Errorf("parseHostMemory(MemAvailable) = (%+v, %t)", mem, ok)
	}

	// Fallback to MemFree + Buffers + Cached when MemAvailable is absent.
	fallback, ok := parseHostMemory([]byte("MemTotal: 16000 kB\nMemFree: 1000 kB\nBuffers: 500 kB\nCached: 2000 kB\n"))
	if !ok || fallback.Total != 16000*1024 || fallback.Available != 3500*1024 {
		t.Errorf("parseHostMemory(fallback) = (%+v, %t)", fallback, ok)
	}

	for _, bad := range []string{"", "MemFree: 100 kB\n", "MemTotal: 0 kB\nMemAvailable: 0 kB\n", "MemTotal: 100 kB\n"} {
		if _, ok := parseHostMemory([]byte(bad)); ok {
			t.Errorf("parseHostMemory(%q) ok = true, want false", bad)
		}
	}
}

func TestReadHostSample(t *testing.T) {
	dir := t.TempDir()
	sample := ReadHostSample(dir)
	if sample.LogicalCPUs != runtime.NumCPU() || sample.LogicalCPUs <= 0 {
		t.Errorf("LogicalCPUs = %d, want %d", sample.LogicalCPUs, runtime.NumCPU())
	}
	if !sample.CPUKnown || sample.CPU.Total == 0 {
		t.Errorf("CPU = (%+v, %t)", sample.CPU, sample.CPUKnown)
	}
	if !sample.MemoryKnown || sample.Memory.Total < 1<<28 {
		t.Errorf("Memory = (%+v, %t)", sample.Memory, sample.MemoryKnown)
	}
	if !sample.StorageKnown || sample.Storage.Total == 0 {
		t.Errorf("Storage = (%+v, %t)", sample.Storage, sample.StorageKnown)
	}

	// Missing directory resolves via parent; empty path leaves storage unknown.
	missingSample := ReadHostSample(filepath.Join(dir, "not-yet-created"))
	if !missingSample.StorageKnown {
		t.Error("StorageKnown = false for missing subdir of existing parent")
	}
	emptyDir := ReadHostSample("")
	if emptyDir.StorageKnown {
		t.Error("StorageKnown = true for empty path")
	}
}

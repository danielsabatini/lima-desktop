package platform

import (
	"path/filepath"
	"testing"
)

func TestHostMemory(t *testing.T) {
	memory, ok := HostMemory()
	if !ok || memory < 1<<28 {
		t.Errorf("HostMemory() = (%d, %t)", memory, ok)
	}
}

func TestParseMemTotal(t *testing.T) {
	for content, want := range map[string]uint64{
		"MemTotal:       32653312 kB\nMemFree: 1 kB\n": 32653312 * 1024,
		"MemFree: 1 kB\nMemTotal: 2 kB\n":              2048,
		"MemFree: 1 kB\n":                              0,
		"MemTotal: many kB\n":                          0,
		"MemTotal:\n":                                  0,
	} {
		got, ok := parseMemTotal([]byte(content))
		if got != want || ok != (want != 0) {
			t.Errorf("parseMemTotal(%q) = (%d, %t), want %d", content, got, ok, want)
		}
	}
}

func TestFreeSpace(t *testing.T) {
	dir := t.TempDir()
	if free, ok := FreeSpace(dir); !ok || free == 0 {
		t.Errorf("FreeSpace() = (%d, %t)", free, ok)
	}
	// A directory that Lima has not created yet is measured by its parent.
	if _, ok := FreeSpace(filepath.Join(dir, "missing", "deeper")); !ok {
		t.Error("FreeSpace() of a missing directory is unknown")
	}
	if _, ok := FreeSpace(""); ok {
		t.Error("FreeSpace() of no directory is known")
	}
}

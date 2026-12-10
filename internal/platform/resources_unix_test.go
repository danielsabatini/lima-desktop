//go:build linux || darwin

package platform

import (
	"path/filepath"
	"testing"
)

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

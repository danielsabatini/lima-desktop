package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirSize(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	writeSized(t, outside, 4096)
	dir := t.TempDir()
	writeSized(t, filepath.Join(dir, "disk"), 1000)
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeSized(t, filepath.Join(dir, "nested", "log"), 24)
	// A link is not followed, so what it points to is not counted.
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	if size, ok := DirSize(dir); !ok || size != 1024 {
		t.Errorf("DirSize() = (%d, %t), want 1024", size, ok)
	}
}

func TestDirSizeUnknown(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for _, dir := range []string{"", "relative", missing} {
		if size, ok := DirSize(dir); ok {
			t.Errorf("DirSize(%q) = %d, want unknown", dir, size)
		}
	}
}

func writeSized(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
}

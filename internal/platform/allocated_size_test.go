package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAllocatedDirSizeSparseHardlinksAndSymlinks(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, make([]byte, 8192), 0o600); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	// Create a thin/sparse 100 MiB file that allocates zero data blocks.
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	sparse, err := root.Create("diffdisk")
	if err != nil {
		t.Fatal(err)
	}
	if err := sparse.Truncate(100 << 20); err != nil {
		_ = sparse.Close()
		t.Fatal(err)
	}
	if err := sparse.Close(); err != nil {
		t.Fatal(err)
	}

	// Regular file with real blocks.
	realPath := filepath.Join(dir, "cidata.iso")
	if err := os.WriteFile(realPath, make([]byte, 16<<10), 0o600); err != nil {
		t.Fatal(err)
	}
	// Hardlink to realPath must be counted only once.
	if err := os.Link(realPath, filepath.Join(dir, "cidata-link.iso")); err != nil {
		t.Skipf("hard links are not available: %v", err)
	}
	// Symlink to outside must not be followed.
	if err := os.Symlink(outside, filepath.Join(dir, "outside-link")); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}

	got, ok := AllocatedDirSize(dir)
	if !ok {
		t.Fatal("AllocatedDirSize() ok = false, want true")
	}
	if got < 16<<10 {
		t.Errorf("AllocatedDirSize() = %d, want at least %d", got, 16<<10)
	}
	if got >= 1<<20 {
		t.Errorf("AllocatedDirSize() = %d, appears to count apparent sparse size or duplicate hardlink", got)
	}
}

func TestAllocatedDirSizeUnknown(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for _, dir := range []string{"", "relative/path", missing} {
		if got, ok := AllocatedDirSize(dir); ok || got != 0 {
			t.Errorf("AllocatedDirSize(%q) = (%d, %t), want (0, false)", dir, got, ok)
		}
	}
}

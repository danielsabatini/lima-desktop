package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "image.iso")
	if err := os.WriteFile(file, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty.iso")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		path, problem string
		size          int64
	}{
		{file, "", 5},
		{empty, "The file is empty.", 0},
		{dir, "Choose a file, not a folder.", 0},
		{filepath.Join(dir, "missing"), "The file does not exist.", 0},
	} {
		if size, problem := InspectFile(item.path); size != item.size || problem != item.problem {
			t.Errorf("InspectFile(%q) = (%d, %q)", item.path, size, problem)
		}
	}
	link := filepath.Join(dir, "link.iso")
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("cannot create a symbolic link: %v", err)
	}
	if size, problem := InspectFile(link); size != 5 || problem != "" {
		t.Errorf("InspectFile(link) = (%d, %q)", size, problem)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, problem := InspectFile(link); problem != "The file does not exist." {
		t.Errorf("InspectFile(broken link) = %q", problem)
	}
}

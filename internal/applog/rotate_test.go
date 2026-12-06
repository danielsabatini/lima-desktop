package applog

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// readFile returns the content of a file, or "" if it does not exist.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

func openTestFile(t *testing.T, path string, maxSize int64) *rotatingFile {
	t.Helper()
	file, err := openRotatingFile(path, maxSize, 2)
	if err != nil {
		t.Fatalf("openRotatingFile() error = %v", err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	return file
}

func write(t *testing.T, file *rotatingFile, text string) {
	t.Helper()
	if n, err := file.Write([]byte(text)); err != nil || n != len(text) {
		t.Fatalf("Write() = (%d, %v)", n, err)
	}
}

func TestRotatingFileKeepsTwoOlderFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	file := openTestFile(t, path, 10)

	for _, record := range []string{"first----\n", "second---\n", "third----\n", "fourth---\n"} {
		write(t, file, record)
	}

	for name, want := range map[string]string{
		path:        "fourth---\n",
		path + ".1": "third----\n",
		path + ".2": "second---\n",
		path + ".3": "",
	} {
		if got := readFile(t, name); got != want {
			t.Errorf("%s = %q, want %q", filepath.Base(name), got, want)
		}
	}
}

func TestRotatingFileTruncatesAnOversizedRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	file := openTestFile(t, path, 8)

	write(t, file, strings.Repeat("x", 100))

	if got := len(readFile(t, path)); got != 8 {
		t.Errorf("file size = %d, want 8", got)
	}
}

func TestRotatingFileAppendsToAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := openTestFile(t, path, 100)

	write(t, file, "new\n")

	if got := readFile(t, path); got != "old\nnew\n" {
		t.Errorf("content = %q", got)
	}
}

func TestRotatingFileIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions do not apply")
	}
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: the test needs a file that is too open.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}

	openTestFile(t, path, 100)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != fs.FileMode(0o600) {
		t.Errorf("permissions = %o, want 600", got)
	}
}

func TestOpenRotatingFileRejectsASymbolicLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app.log")
	if err := os.Symlink(target, path); err != nil {
		t.Skip("symbolic links are not available:", err)
	}

	if _, err := openRotatingFile(path, 100, 2); err == nil {
		t.Fatal("openRotatingFile() error = nil, want a refusal")
	}
}

func TestRotatingFileIsSafeForConcurrentUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	file := openTestFile(t, path, 50)

	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			if _, err := file.Write([]byte("record\n")); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
}

func TestRotatingFileAfterClose(t *testing.T) {
	file, err := openRotatingFile(filepath.Join(t.TempDir(), "app.log"), 100, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := file.Write([]byte("late")); err == nil {
		t.Error("Write() after Close() error = nil")
	}
	if err := file.Close(); err != nil {
		t.Errorf("second Close() error = %v", err)
	}
}

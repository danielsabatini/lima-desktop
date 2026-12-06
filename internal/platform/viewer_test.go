//go:build linux

package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFindViewer(t *testing.T) {
	look := func(path string, err error) func(string) (string, error) {
		return func(name string) (string, error) {
			if name != "remote-viewer" {
				t.Errorf("looked for %q", name)
			}
			return path, err
		}
	}
	if path, ok := findViewer(look("/usr/bin/remote-viewer", nil)); !ok || path != "/usr/bin/remote-viewer" {
		t.Errorf("findViewer() = (%q, %t)", path, ok)
	}
	if path, ok := findViewer(look("", errors.New("not found"))); ok || path != "" {
		t.Errorf("findViewer() without the program = (%q, %t)", path, ok)
	}
	if path, ok := findViewer(look("relative/remote-viewer", nil)); ok {
		t.Errorf("a relative path was accepted: %q", path)
	}
}

func TestConnectionFileIsPrivateAndHoldsThePassword(t *testing.T) {
	dir, file, err := writeConnectionFile(t.TempDir(), "dev", "127.0.0.1", 5901, "s3cret-Pass9")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	dirInfo, fileInfo := mustStat(t, dir), mustStat(t, file)
	if dirInfo.Mode().Perm() != 0o700 || fileInfo.Mode().Perm() != 0o600 || !fileInfo.Mode().IsRegular() {
		t.Errorf("modes: directory %v, file %v", dirInfo.Mode(), fileInfo.Mode())
	}
	if filepath.Dir(file) != dir {
		t.Errorf("file %q is not in %q", file, dir)
	}
	content, err := os.ReadFile(file) //nolint:gosec // a file of the test
	if err != nil {
		t.Fatal(err)
	}
	want := "[virt-viewer]\ntype=vnc\nhost=127.0.0.1\nport=5901\npassword=s3cret-Pass9\ntitle=dev\ndelete-this-file=1\n"
	if string(content) != want {
		t.Errorf("content = %q", content)
	}
}

func TestConnectionFileRefusesUnsafeValues(t *testing.T) {
	for name, call := range map[string]func() error{
		"remote host": func() error { _, _, err := writeConnectionFile(t.TempDir(), "dev", "10.0.0.1", 5900, "x"); return err },
		"low port":    func() error { _, _, err := writeConnectionFile(t.TempDir(), "dev", "127.0.0.1", 22, "x"); return err },
		"high port":   func() error { _, _, err := writeConnectionFile(t.TempDir(), "dev", "127.0.0.1", 6000, "x"); return err },
		"password nl": func() error {
			_, _, err := writeConnectionFile(t.TempDir(), "dev", "127.0.0.1", 5900, "a\nb")
			return err
		},
		"empty": func() error { _, _, err := writeConnectionFile(t.TempDir(), "dev", "127.0.0.1", 5900, ""); return err },
		"title injection": func() error {
			_, _, err := writeConnectionFile(t.TempDir(), "dev\npassword=x", "127.0.0.1", 5900, "x")
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func mustStat(t *testing.T, path string) fs.FileInfo {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// fakeViewer is a script that records its arguments and the connection file.
func fakeViewer(t *testing.T) (path, record string) {
	t.Helper()
	dir := t.TempDir()
	record = filepath.Join(dir, "record")
	path = filepath.Join(dir, "remote-viewer")
	script := "#!/bin/sh\n{ echo \"args=$*\"; echo \"count=$#\"; cat \"$1\"; stat -c 'mode=%a' \"$1\"; } > " + record + ".tmp\nmv " + record + ".tmp " + record + "\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil { //nolint:gosec // a test script must be executable
		t.Fatal(err)
	}
	return path, record
}

func TestOpenViewerPassesOnlyTheFileAndCleansUp(t *testing.T) {
	path, record := fakeViewer(t)
	runtime := t.TempDir()
	lookup := func(string) (string, error) { return path, nil }

	if err := openViewer(context.Background(), lookup, runtime, "dev", "127.0.0.1", 5900, "s3cret-Pass9"); err != nil {
		t.Fatalf("openViewer() = %v", err)
	}

	var seen string
	for range 100 {
		if content, err := os.ReadFile(record); err == nil { //nolint:gosec // a file of the test
			seen = string(content)
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.Contains(seen, "count=1\n") || strings.Contains(strings.SplitN(seen, "\n", 2)[0], "s3cret") ||
		!strings.Contains(seen, "password=s3cret-Pass9") || !strings.Contains(seen, "mode=600") {
		t.Fatalf("viewer saw:\n%s", seen)
	}
	// The directory goes away when the viewer ends, even if it did not read the file.
	for range 100 {
		if entries, _ := os.ReadDir(runtime); len(entries) == 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("the connection directory was not removed")
}

func TestOpenViewerFailures(t *testing.T) {
	runtime := t.TempDir()
	missing := func(string) (string, error) { return "", errors.New("not found") }
	if err := openViewer(context.Background(), missing, runtime, "dev", "127.0.0.1", 5900, "x"); err == nil {
		t.Error("a missing viewer was accepted")
	}
	broken := func(string) (string, error) { return filepath.Join(t.TempDir(), "absent"), nil }
	if err := openViewer(context.Background(), broken, runtime, "dev", "127.0.0.1", 5900, "x"); err == nil {
		t.Error("a viewer that cannot start was accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path, _ := fakeViewer(t)
	if err := openViewer(ctx, func(string) (string, error) { return path, nil }, runtime, "dev", "127.0.0.1", 5900, "x"); err == nil {
		t.Error("a cancelled context was accepted")
	}
	// Nothing is left behind by the failures.
	if entries, _ := os.ReadDir(runtime); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
}

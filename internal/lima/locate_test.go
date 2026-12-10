package lima

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestLocateFallbackDirs covers the directories searched after PATH, which
// matter for an application opened from the Finder: it does not inherit the PATH
// of the shell, so Lima installed by Homebrew would otherwise not be found.
func TestLocateFallbackDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cases rely on POSIX execute permissions")
	}

	write := func(t *testing.T, dir string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(dir, "limactl")
		if err := os.WriteFile(path, []byte("fake"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}

	pathDir, fallbackDir, plainDir, emptyDir := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	inPath := write(t, pathDir, 0o700)
	inFallback := write(t, fallbackDir, 0o700)
	write(t, plainDir, 0o600)

	tests := []struct {
		name     string
		path     string
		fallback []string
		want     string
		wantErr  error
	}{
		{name: "found in a fallback directory", path: emptyDir, fallback: []string{emptyDir, fallbackDir}, want: inFallback},
		{name: "PATH wins over fallback", path: pathDir, fallback: []string{fallbackDir}, want: inPath},
		{name: "first fallback directory wins", path: emptyDir, fallback: []string{fallbackDir, pathDir}, want: inFallback},
		{name: "not installed anywhere", path: emptyDir, fallback: []string{emptyDir}, wantErr: ErrNotInstalled},
		{name: "fallback file without execute permission", path: emptyDir, fallback: []string{plainDir}, wantErr: ErrNotExecutable},
		{name: "relative fallback directory is ignored", path: emptyDir, fallback: []string{"relative/dir"}, wantErr: ErrNotInstalled},
		{name: "no fallback directories", path: emptyDir, wantErr: ErrNotInstalled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LIMACTL", "")
			t.Setenv("PATH", tt.path)

			got, err := locate(tt.fallback)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("locate() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("locate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLocate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cases rely on POSIX execute permissions")
	}

	// write creates a file with the given permissions and returns its path.
	write := func(t *testing.T, dir string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(dir, "limactl")
		if err := os.WriteFile(path, []byte("fake"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}

	executableDir := t.TempDir()
	executable := write(t, executableDir, 0o700)
	plainDir := t.TempDir()
	plain := write(t, plainDir, 0o600)
	emptyDir := t.TempDir()

	tests := []struct {
		name    string
		limactl string
		path    string
		want    string
		wantErr error
	}{
		{name: "found in PATH", path: executableDir, want: executable},
		{name: "not installed", path: emptyDir, wantErr: ErrNotInstalled},
		{name: "present but not executable", path: plainDir, wantErr: ErrNotExecutable},
		{name: "LIMACTL wins over PATH", limactl: executable, path: emptyDir, want: executable},
		{name: "relative LIMACTL", limactl: "limactl", path: executableDir, wantErr: ErrInvalidLimactl},
		{name: "missing LIMACTL has no fallback", limactl: emptyDir + "/x", path: executableDir, wantErr: ErrInvalidLimactl},
		{name: "LIMACTL not executable", limactl: plain, path: executableDir, wantErr: ErrInvalidLimactl},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LIMACTL", tt.limactl)
			t.Setenv("PATH", tt.path)

			// No fallback directories: the cases cover LIMACTL and PATH, and must
			// not depend on what is installed on the computer.
			got, err := locate(nil)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Locate() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Locate() = %q, want %q", got, tt.want)
			}
		})
	}
}

package lima

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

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

			got, err := Locate()

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Locate() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Locate() = %q, want %q", got, tt.want)
			}
		})
	}
}

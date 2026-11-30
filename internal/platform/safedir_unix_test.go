//go:build unix

package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestEnsurePrivateDir(t *testing.T) {
	// mkdirWithMode creates a directory with exactly the given permissions.
	// Chmod is needed because the process umask changes the mode given to Mkdir.
	mkdirWithMode := func(mode fs.FileMode) func(t *testing.T, path string) {
		return func(t *testing.T, path string) {
			t.Helper()
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
		}
	}

	tests := []struct {
		name    string
		prepare func(t *testing.T, path string)
		wantErr error
	}{
		{name: "creates a missing directory"},
		{name: "accepts an existing private directory", prepare: mkdirWithMode(0o700)},
		{name: "accepts read access for others", prepare: mkdirWithMode(0o755)},
		{name: "rejects group write access", prepare: mkdirWithMode(0o770), wantErr: ErrUnsafeDir},
		{name: "rejects write access for others", prepare: mkdirWithMode(0o707), wantErr: ErrUnsafeDir},
		{
			name: "rejects a symbolic link to a directory",
			prepare: func(t *testing.T, path string) {
				t.Helper()
				if err := os.Symlink(t.TempDir(), path); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: ErrUnsafeDir,
		},
		{
			name: "rejects a regular file",
			prepare: func(t *testing.T, path string) {
				t.Helper()
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: ErrUnsafeDir,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "private")
			if tt.prepare != nil {
				tt.prepare(t, path)
			}

			err := EnsurePrivateDir(path)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("EnsurePrivateDir() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnsurePrivateDirCreatesWithOwnerOnlyAccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parent", "private")

	if err := EnsurePrivateDir(path); err != nil {
		t.Fatalf("EnsurePrivateDir() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Errorf("permissions = %o, want 700", got)
	}
}

func TestEnsurePrivateDirRejectsRelativePath(t *testing.T) {
	err := EnsurePrivateDir("relative/dir")

	if !errors.Is(err, ErrUnsafeDir) {
		t.Fatalf("EnsurePrivateDir() error = %v, want %v", err, ErrUnsafeDir)
	}
}

// Changing the owner of a directory requires root, so the ownership rule is tested directly.
func TestCheckOwnerAndMode(t *testing.T) {
	tests := []struct {
		name    string
		mode    fs.FileMode
		owner   int
		user    int
		wantErr error
	}{
		{name: "own private directory", mode: 0o700, owner: 1000, user: 1000},
		{name: "directory of another user", mode: 0o700, owner: 1001, user: 1000, wantErr: ErrUnsafeDir},
		{name: "directory of root", mode: 0o700, owner: 0, user: 1000, wantErr: ErrUnsafeDir},
		{name: "writable by group", mode: 0o720, owner: 1000, user: 1000, wantErr: ErrUnsafeDir},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkOwnerAndMode(tt.mode, tt.owner, tt.user)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("checkOwnerAndMode() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

//go:build unix

package platform

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// EnsurePrivateDir creates path with owner-only access if it does not exist.
// An existing directory is accepted only if it is a real directory (not a
// symbolic link), belongs to the current user and cannot be written by anyone
// else. Otherwise the returned error wraps ErrUnsafeDir.
//
// The checks matter in shared locations such as /tmp, where another user could
// create the directory first.
func EnsurePrivateDir(path string) error {
	info, err := makeDir(path)
	if err != nil {
		return err
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("%w: cannot read the owner of %q", ErrUnsafeDir, path)
	}
	if err := checkOwnerAndMode(info.Mode(), int(stat.Uid), os.Getuid()); err != nil {
		return fmt.Errorf("check %q: %w", path, err)
	}
	return nil
}

// checkOwnerAndMode holds the access rule apart from the file system, so that
// every case can be tested without special privileges.
func checkOwnerAndMode(mode fs.FileMode, ownerID, userID int) error {
	if ownerID != userID {
		return fmt.Errorf("%w: owned by user %d, not by user %d", ErrUnsafeDir, ownerID, userID)
	}
	// 0o022 selects the write bits of the group and of other users.
	if mode.Perm()&0o022 != 0 {
		return fmt.Errorf("%w: writable by group or others (%o)", ErrUnsafeDir, mode.Perm())
	}
	return nil
}

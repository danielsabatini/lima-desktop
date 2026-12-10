//go:build linux || darwin

package platform

import (
	"errors"
	"io/fs"
	"path/filepath"
	"syscall"
)

// FreeSpace returns the bytes available to the user in the file system of dir, or
// of its closest existing parent. ok is false if it is unknown.
func FreeSpace(dir string) (free uint64, ok bool) {
	if !filepath.IsAbs(dir) {
		return 0, false
	}
	var stats syscall.Statfs_t
	for {
		err := syscall.Statfs(dir, &stats)
		if err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if !errors.Is(err, fs.ErrNotExist) || parent == dir {
			return 0, false
		}
		dir = parent
	}
	if stats.Bsize <= 0 {
		return 0, false
	}
	return stats.Bavail * uint64(stats.Bsize), true
}

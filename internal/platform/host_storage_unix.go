//go:build linux || darwin

package platform

import (
	"errors"
	"io/fs"
	"path/filepath"
	"syscall"
)

// readFilesystemUsage returns the usage of the file system of dir, or of its
// closest existing parent: Lima creates its directory on first use, so it may
// not exist yet.
func readFilesystemUsage(dir string) (FilesystemUsage, bool) {
	if !filepath.IsAbs(dir) {
		return FilesystemUsage{}, false
	}
	var stats syscall.Statfs_t
	for {
		err := syscall.Statfs(dir, &stats)
		if err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if !errors.Is(err, fs.ErrNotExist) || parent == dir {
			return FilesystemUsage{}, false
		}
		dir = parent
	}
	if stats.Bsize <= 0 || stats.Blocks == 0 {
		return FilesystemUsage{}, false
	}
	bsize := uint64(stats.Bsize)
	total := stats.Blocks * bsize
	var used uint64
	if stats.Blocks >= stats.Bfree {
		used = (stats.Blocks - stats.Bfree) * bsize
	}
	available := stats.Bavail * bsize
	return FilesystemUsage{Total: total, Used: used, Available: available}, true
}

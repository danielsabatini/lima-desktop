package platform

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// HostMemory returns the memory of the computer in bytes. ok is false if it is
// unknown.
func HostMemory() (total uint64, ok bool) {
	content, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	return parseMemTotal(content)
}

// parseMemTotal reads the "MemTotal" line of /proc/meminfo, given in KiB.
func parseMemTotal(content []byte) (uint64, bool) {
	for line := range bytes.Lines(content) {
		fields := bytes.Fields(line)
		if len(fields) < 2 || string(fields[0]) != "MemTotal:" {
			continue
		}
		kibibytes, err := strconv.ParseUint(string(fields[1]), 10, 54)
		return kibibytes * 1024, err == nil && kibibytes > 0
	}
	return 0, false
}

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

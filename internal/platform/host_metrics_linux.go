//go:build linux

package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

// ReadHostSample reads CPU ticks, memory, Lima filesystem usage and disk and
// network counters on Linux without elevated privileges or external commands.
func ReadHostSample(limaDir string) HostSample {
	sample := HostSample{LogicalCPUs: runtime.NumCPU()}
	if statContent, err := os.ReadFile("/proc/stat"); err == nil {
		sample.CPU, sample.CPUKnown = parseHostStat(statContent)
	}
	if memContent, err := os.ReadFile("/proc/meminfo"); err == nil {
		sample.Memory, sample.MemoryKnown = parseHostMemory(memContent)
	}
	sample.Storage, sample.StorageKnown = readFilesystemUsage(limaDir)
	readHostIO(&sample)
	return sample
}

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

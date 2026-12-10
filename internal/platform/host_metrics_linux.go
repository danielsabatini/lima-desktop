//go:build linux

package platform

import (
	"os"
	"runtime"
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

//go:build darwin && cgo

package platform

import "runtime"

// ReadHostSample reads CPU ticks, memory, Lima filesystem usage and disk and
// network counters of the computer, with the interfaces of macOS: Mach for the
// processors and the memory, IOKit for the disks and the routing table for the
// network cards. Each field has its own known flag, so a call that fails leaves
// the value unknown and never zero.
func ReadHostSample(limaDir string) HostSample {
	sample := HostSample{LogicalCPUs: runtime.NumCPU()}
	if total, idle, ok := readHostCPUTicks(); ok {
		sample.CPU, sample.CPUKnown = CPUTicks{Total: total, Idle: idle}, true
	}
	if used, ok := readMemoryInUse(); ok {
		if total, known := HostMemory(); known {
			sample.Memory, sample.MemoryKnown = MemoryStats{Total: total, Available: availableMemory(total, used)}, true
		}
	}
	sample.Storage, sample.StorageKnown = readFilesystemUsage(limaDir)
	sample.IOSupported = true
	sample.Networks, sample.NetworksKnown = readNetworkCounters()
	sample.Disks, sample.DisksKnown = readDiskCounters()
	return sample
}

package platform

import (
	"bytes"
	"strconv"
	"strings"
)

// CPUTicks holds cumulative CPU ticks read from /proc/stat.
type CPUTicks struct {
	Total uint64
	Idle  uint64
}

// MemoryStats holds host memory capacity and available memory in bytes.
type MemoryStats struct {
	Total     uint64
	Available uint64
}

// FilesystemUsage holds capacity, used and available space in bytes.
type FilesystemUsage struct {
	Total     uint64
	Used      uint64
	Available uint64
}

// HostSample holds a single read-only host snapshot.
type HostSample struct {
	LogicalCPUs  int
	CPU          CPUTicks
	CPUKnown     bool
	Memory       MemoryStats
	MemoryKnown  bool
	Storage      FilesystemUsage
	StorageKnown bool
	// IOSupported reports that this platform reads disk and network counters.
	IOSupported   bool
	Disks         map[string]HostDiskCounters
	DisksKnown    bool
	Networks      map[string]HostNetCounters
	NetworksKnown bool
}

// parseHostStat parses the aggregate "cpu " line of /proc/stat, summing only
// the first 8 columns (user, nice, system, idle, iowait, irq, softirq, steal)
// because Linux already includes guest and guest_nice in user and nice.
func parseHostStat(content []byte) (CPUTicks, bool) {
	for line := range bytes.Lines(content) {
		fields := strings.Fields(string(line))
		if len(fields) == 0 || fields[0] != "cpu" {
			continue
		}
		if len(fields)-1 < 4 {
			return CPUTicks{}, false
		}
		limit := min(len(fields)-1, 8)
		var values [8]uint64
		var total uint64
		for i := range limit {
			v, err := strconv.ParseUint(fields[1+i], 10, 64)
			if err != nil {
				return CPUTicks{}, false
			}
			values[i] = v
			total += v
		}
		if total == 0 {
			return CPUTicks{}, false
		}
		return CPUTicks{Total: total, Idle: values[3] + values[4]}, true
	}
	return CPUTicks{}, false
}

// parseHostMemory reads MemTotal and MemAvailable from /proc/meminfo, falling
// back to MemFree + Buffers + Cached when MemAvailable is absent.
func parseHostMemory(content []byte) (MemoryStats, bool) {
	values := map[string]uint64{}
	for line := range bytes.Lines(content) {
		fields := strings.Fields(string(line))
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		kb, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			continue
		}
		values[key] = kb * 1024
	}
	total, hasTotal := values["MemTotal"]
	if !hasTotal || total == 0 {
		return MemoryStats{}, false
	}
	avail, hasAvail := values["MemAvailable"]
	if !hasAvail {
		memFree, okFree := values["MemFree"]
		if !okFree {
			return MemoryStats{}, false
		}
		avail = memFree + values["Buffers"] + values["Cached"]
	}
	return MemoryStats{Total: total, Available: avail}, true
}

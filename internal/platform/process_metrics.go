package platform

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
)

// ProcessTarget identifies one Lima instance whose host process tree should be inspected.
type ProcessTarget struct {
	Name   string
	Dir    string
	VMType string
}

// ProcessTick holds immutable identity and cumulative CPU ticks for one host process.
type ProcessTick struct {
	PID       int
	StartTime uint64
	CPUTicks  uint64
}

// ProcessMemoryKind identifies the memory accounting method used for an instance tree.
type ProcessMemoryKind string

// ProcessMemoryKind values distinguishing PSS (no shared-page double counting)
// from RSS fallback and unavailable reads.
const (
	MemoryMethodNone ProcessMemoryKind = "none"
	MemoryMethodPSS  ProcessMemoryKind = "pss"
	MemoryMethodRSS  ProcessMemoryKind = "rss"
)

// InstanceProcessSample holds validated host process counters for one instance.
type InstanceProcessSample struct {
	Supported    bool
	FoundAny     bool
	Complete     bool
	Processes    []ProcessTick
	MemoryBytes  uint64
	MemoryMethod ProcessMemoryKind
	Limitation   string
}

// HostProcessSnapshot holds host total CPU ticks and per-instance process samples
// captured in a single host process scan.
type HostProcessSnapshot struct {
	HostCPUTicks uint64
	HostCPUKnown bool
	LogicalCPUs  int
	Instances    map[string]InstanceProcessSample
}

type procStatEntry struct {
	ppid      int
	cpuTicks  uint64
	startTime uint64
}

func parseProcStatLine(content []byte) (procStatEntry, bool) {
	line := strings.TrimSpace(string(content))
	closeIdx := strings.LastIndexByte(line, ')')
	if closeIdx < 0 || closeIdx+2 >= len(line) {
		return procStatEntry{}, false
	}
	fields := strings.Fields(line[closeIdx+2:])
	if len(fields) < 20 {
		return procStatEntry{}, false
	}
	ppid, err1 := strconv.Atoi(fields[1])
	utime, err2 := strconv.ParseUint(fields[11], 10, 64)
	stime, err3 := strconv.ParseUint(fields[12], 10, 64)
	startTime, err4 := strconv.ParseUint(fields[19], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return procStatEntry{}, false
	}
	return procStatEntry{
		ppid:      ppid,
		cpuTicks:  utime + stime,
		startTime: startTime,
	}, true
}

func parseSmapsRollupPSS(content []byte) (uint64, bool) {
	for line := range bytes.Lines(content) {
		fields := strings.Fields(string(line))
		if len(fields) < 2 || fields[0] != "Pss:" {
			continue
		}
		kb, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			return 0, false
		}
		return kb * 1024, true
	}
	return 0, false
}

func parseStatmRSS(content []byte, pageSize uint64) (uint64, bool) {
	if pageSize == 0 {
		return 0, false
	}
	fields := strings.Fields(string(content))
	if len(fields) < 2 {
		return 0, false
	}
	pages, err := strconv.ParseUint(fields[1], 10, 54)
	if err != nil {
		return 0, false
	}
	return pages * pageSize, true
}

func expandProcessTree(roots []int, table map[int]procStatEntry) []ProcessTick {
	if len(roots) == 0 || len(table) == 0 {
		return nil
	}
	children := make(map[int][]int, len(table))
	for pid, entry := range table {
		children[entry.ppid] = append(children[entry.ppid], pid)
	}

	visited := map[int]bool{}
	queue := make([]int, 0, len(roots))
	for _, root := range roots {
		if _, alive := table[root]; alive && !visited[root] {
			visited[root] = true
			queue = append(queue, root)
		}
	}
	var out []ProcessTick
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		entry := table[pid]
		out = append(out, ProcessTick{PID: pid, StartTime: entry.startTime, CPUTicks: entry.cpuTicks})
		for _, child := range children[pid] {
			if !visited[child] {
				visited[child] = true
				queue = append(queue, child)
			}
		}
	}
	slices.SortFunc(out, func(a, b ProcessTick) int { return a.PID - b.PID })
	return out
}

//go:build linux

package platform

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

const procPrefix = "/proc/"

// ReadHostProcessesSample reads host total CPU ticks and attributes running
// host processes to each target instance using validated Lima PID files and the
// OS process tree of the current user (without name-based heuristics).
func ReadHostProcessesSample(_ string, targets []ProcessTarget) HostProcessSnapshot {
	snap := HostProcessSnapshot{
		LogicalCPUs: runtime.NumCPU(),
		Instances:   make(map[string]InstanceProcessSample, len(targets)),
	}
	if statContent, err := os.ReadFile("/proc/stat"); err == nil {
		if cpu, ok := parseHostStat(statContent); ok {
			snap.HostCPUTicks = cpu.Total
			snap.HostCPUKnown = true
		}
	}
	if len(targets) == 0 {
		return snap
	}

	bootID, hasBootID := readHostBootID()
	table := readUserProcessTable(os.Getuid())
	pageSize := uint64(max(os.Getpagesize(), 0))
	for _, target := range targets {
		snap.Instances[target.Name] = sampleTargetProcesses(target, bootID, hasBootID,
			func(roots []int) InstanceProcessSample { return measureProcessTree(roots, table, pageSize) })
	}
	return snap
}

func readHostBootID() (string, bool) {
	raw, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "", false
	}
	id := strings.TrimSpace(string(raw))
	return id, id != ""
}

func measureProcessTree(roots []int, table map[int]procStatEntry, pageSize uint64) InstanceProcessSample {
	procs := expandProcessTree(roots, table)
	if len(procs) == 0 {
		return InstanceProcessSample{}
	}
	memory, known := readTreeMemory(procs, pageSize)
	return InstanceProcessSample{Processes: procs, MemoryBytes: memory, MemoryKnown: known}
}

// readTreeMemory sums the proportional memory (PSS) of the processes, which
// counts shared pages once, or their resident memory (RSS) where PSS cannot be
// read.
func readTreeMemory(procs []ProcessTick, pageSize uint64) (total uint64, known bool) {
	for _, proc := range procs {
		if pss, ok := readProcessPSS(proc.PID); ok {
			total += pss
			known = true
			continue
		}
		if rss, ok := readProcessRSS(proc.PID, pageSize); ok {
			total += rss
			known = true
		}
	}
	return total, known
}

func readUserProcessTable(uid int) map[int]procStatEntry {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	table := make(map[int]procStatEntry, 64)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 1 {
			continue
		}
		if stat, ok := readOwnedProcStat(pid, uid); ok {
			table[pid] = stat
		}
	}
	return table
}

func readOwnedProcStat(pid, uid int) (procStatEntry, bool) {
	procPath := procPrefix + strconv.Itoa(pid)
	info, err := os.Lstat(procPath)
	if err != nil {
		return procStatEntry{}, false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != uid {
		return procStatEntry{}, false
	}
	raw, err := os.ReadFile(procPath + "/stat") //nolint:gosec // pid is a positive integer directory name under /proc
	if err != nil {
		return procStatEntry{}, false
	}
	return parseProcStatLine(raw)
}

func readProcessPSS(pid int) (uint64, bool) {
	raw, err := os.ReadFile(procPrefix + strconv.Itoa(pid) + "/smaps_rollup")
	if err != nil {
		return 0, false
	}
	return parseSmapsRollupPSS(raw)
}

func readProcessRSS(pid int, pageSize uint64) (uint64, bool) {
	raw, err := os.ReadFile(procPrefix + strconv.Itoa(pid) + "/statm")
	if err != nil {
		return 0, false
	}
	return parseStatmRSS(raw, pageSize)
}

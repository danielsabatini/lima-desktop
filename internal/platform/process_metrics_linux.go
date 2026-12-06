//go:build linux

package platform

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

const (
	maxPIDFileBytes  = 64
	maxBootFileBytes = 128
	procPrefix       = "/proc/"
)

var safeVMTypeName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)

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
		snap.Instances[target.Name] = sampleTargetProcesses(target, bootID, hasBootID, table, pageSize)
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

func sampleTargetProcesses(
	target ProcessTarget,
	bootID string,
	hasBootID bool,
	table map[int]procStatEntry,
	pageSize uint64,
) InstanceProcessSample {
	if !isSafeOwnerDir(target.Dir) {
		return InstanceProcessSample{}
	}
	// PID files written before the current boot may name unrelated processes.
	if hasBootID && bootSessionMismatch(target.Dir, bootID) {
		return InstanceProcessSample{}
	}
	pids, anyFile := readValidatedPIDFiles(target.Dir, target.VMType)
	if !anyFile {
		return InstanceProcessSample{}
	}
	return measureProcessTree(pids, table, pageSize)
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

func isSafeOwnerDir(dir string) bool {
	if !filepath.IsAbs(dir) {
		return false
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Getuid()
}

func bootSessionMismatch(dir, hostBootID string) bool {
	content, err := readOwnedSmallFile(dir, "boot-session.tmp", maxBootFileBytes)
	if err != nil {
		return false
	}
	session := strings.TrimSpace(string(content))
	return session != "" && session != hostBootID
}

func readValidatedPIDFiles(dir, vmType string) (pids []int, anyFound bool) {
	candidates := []string{"ha.pid"}
	if safeVMTypeName.MatchString(vmType) {
		candidates = append(candidates, vmType+".pid")
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, ".drv.pid") && !entry.IsDir() {
				candidates = append(candidates, name)
			}
		}
	}

	seen := map[int]bool{}
	for _, name := range candidates {
		raw, err := readOwnedSmallFile(dir, name, maxPIDFileBytes)
		if err != nil {
			continue
		}
		pid, convErr := strconv.Atoi(strings.TrimSpace(string(raw)))
		if convErr != nil || pid <= 1 {
			continue
		}
		anyFound = true
		if !seen[pid] {
			seen[pid] = true
			pids = append(pids, pid)
		}
	}
	return pids, anyFound
}

func readOwnedSmallFile(dir, name string, limit int64) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, os.ErrInvalid
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Getuid() {
		return nil, os.ErrPermission
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, limit))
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

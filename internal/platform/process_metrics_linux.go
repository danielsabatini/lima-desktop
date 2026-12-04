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
		return InstanceProcessSample{
			Supported:  true,
			Limitation: "Instance directory is unavailable or not owned by the current user.",
		}
	}
	if hasBootID && bootSessionMismatch(target.Dir, bootID) {
		return InstanceProcessSample{
			Supported:  true,
			Limitation: "PID files belong to an earlier host boot.",
		}
	}
	pids, anyFile := readValidatedPIDFiles(target.Dir, target.VMType)
	if !anyFile {
		if target.VMType != "" && target.VMType != "qemu" {
			return InstanceProcessSample{
				Supported:  false,
				Limitation: "Host process attribution is not available for driver " + target.VMType + ".",
			}
		}
		return InstanceProcessSample{
			Supported:  true,
			Limitation: "No validated Lima PID files found for this instance.",
		}
	}
	return measureProcessTree(pids, table, pageSize)
}

func measureProcessTree(roots []int, table map[int]procStatEntry, pageSize uint64) InstanceProcessSample {
	procs := expandProcessTree(roots, table)
	if len(procs) == 0 {
		return InstanceProcessSample{
			Supported:  true,
			Limitation: "Recorded Lima PIDs are no longer active.",
		}
	}
	complete := allRootsAlive(roots, table)
	memTotal, method, memComplete, memNote := readTreeMemory(procs, pageSize)
	complete = complete && memComplete
	if method == MemoryMethodNone {
		return InstanceProcessSample{
			Supported:  true,
			FoundAny:   true,
			Complete:   false,
			Processes:  procs,
			Limitation: memNote,
		}
	}
	limitation := memNote
	if !complete && limitation == "" {
		limitation = "Only part of the instance process tree could be read."
	}
	return InstanceProcessSample{
		Supported:    true,
		FoundAny:     true,
		Complete:     complete,
		Processes:    procs,
		MemoryBytes:  memTotal,
		MemoryMethod: method,
		Limitation:   limitation,
	}
}

func allRootsAlive(roots []int, table map[int]procStatEntry) bool {
	for _, root := range roots {
		if _, alive := table[root]; !alive {
			return false
		}
	}
	return true
}

func readTreeMemory(procs []ProcessTick, pageSize uint64) (total uint64, method ProcessMemoryKind, complete bool, note string) {
	complete = true
	method = MemoryMethodPSS
	readCount := 0
	for _, proc := range procs {
		if pss, ok := readProcessPSS(proc.PID); ok {
			total += pss
			readCount++
			continue
		}
		if rss, ok := readProcessRSS(proc.PID, pageSize); ok {
			total += rss
			readCount++
			method = MemoryMethodRSS
			note = "PSS unavailable; using RSS fallback which may count shared pages."
			continue
		}
		complete = false
	}
	if readCount == 0 {
		return 0, MemoryMethodNone, false, "Process memory files could not be read."
	}
	return total, method, complete, note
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

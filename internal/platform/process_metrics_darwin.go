//go:build darwin && cgo

package platform

import (
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

// hostCPUMicros converts the ticks of the processor load into the microseconds
// the CPU time of processes is counted in.
func hostCPUMicros(ticks uint64) uint64 {
	return ticksToMicros(ticks, clockTicksPerSecond())
}

// ReadHostProcessesSample reads the CPU time of the computer and attributes the
// processes to each instance from the PID files that Lima keeps in its
// directory, never by guessing from process names. CPU time is in microseconds
// for the computer and for the processes, so that their ratio is the share.
func ReadHostProcessesSample(_ string, targets []ProcessTarget) HostProcessSnapshot {
	snap := HostProcessSnapshot{
		LogicalCPUs: runtime.NumCPU(),
		Instances:   make(map[string]InstanceProcessSample, len(targets)),
	}
	if total, _, ok := readHostCPUTicks(); ok {
		if micros := hostCPUMicros(total); micros > 0 {
			snap.HostCPUTicks, snap.HostCPUKnown = micros, true
		}
	}
	if len(targets) == 0 {
		return snap
	}

	bootID, hasBootID := readHostBootID()
	table := readUserProcessTable(os.Getuid())
	measure := func(roots []int) InstanceProcessSample { return measureProcessTree(roots, table) }
	for _, target := range targets {
		snap.Instances[target.Name] = sampleTargetProcesses(target, bootID, hasBootID, measure)
	}
	return snap
}

// readHostBootID returns the identifier of the current boot. Lima writes it to
// boot-session.tmp of each instance, so a PID file from an earlier boot, which
// may name any process now, can be told apart.
func readHostBootID() (string, bool) {
	id, err := unix.Sysctl("kern.bootsessionuuid")
	return id, err == nil && id != ""
}

// readUserProcessTable returns the processes of the user with the identity that
// is used to follow a tree: their parent and the time they started. The start
// time tells a process from a later one that reuses its PID. CPU time is read
// afterwards, only for the processes of a tree.
func readUserProcessTable(uid int) map[int]procStatEntry {
	processes, err := unix.SysctlKinfoProcSlice("kern.proc.uid", uid)
	if err != nil {
		return nil
	}
	table := make(map[int]procStatEntry, len(processes))
	for _, process := range processes {
		pid := int(process.Proc.P_pid)
		if pid <= 1 {
			continue
		}
		start := process.Proc.P_starttime
		table[pid] = procStatEntry{
			ppid:      int(process.Eproc.Ppid),
			startTime: uint64(start.Sec)*microsPerSecond + uint64(start.Usec), //nolint:gosec // G115: a start time is never negative.
		}
	}
	return table
}

// measureProcessTree follows the processes that descend from the roots and adds
// their CPU time and memory. A process that exits between the table and the
// reading is left out, which keeps a half-read counter from being compared with
// a whole one.
func measureProcessTree(roots []int, table map[int]procStatEntry) InstanceProcessSample {
	var sample InstanceProcessSample
	for _, process := range expandProcessTree(roots, table) {
		cpu, footprint, ok := readProcessUsage(process.PID)
		if !ok {
			continue
		}
		process.CPUTicks = cpu
		sample.Processes = append(sample.Processes, process)
		sample.MemoryBytes += footprint
		sample.MemoryKnown = true
	}
	return sample
}

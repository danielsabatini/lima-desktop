package inventory

import "time"

// HostProcessTick holds validated identity and CPU ticks for a single host process.
type HostProcessTick struct {
	PID       int
	StartTime uint64
	CPUTicks  uint64
}

// HostProcessSample holds host process counters for one instance. Without
// validated processes, Processes is empty; MemoryKnown tells whether the
// memory of at least one process could be read.
type HostProcessSample struct {
	Processes   []HostProcessTick
	MemoryBytes uint64
	MemoryKnown bool
}

// HostProcessTarget identifies a running instance for host process attribution.
type HostProcessTarget struct {
	Name   string
	Dir    string
	VMType string
}

// HostProcessSnapshot holds host total CPU ticks and per-instance samples.
type HostProcessSnapshot struct {
	HostCPUTicks uint64
	HostCPUKnown bool
	LogicalCPUs  int
	Instances    map[string]HostProcessSample
}

// InstanceHostConsumption holds the CPUs and memory that the processes of one
// instance use on this computer.
type InstanceHostConsumption struct {
	EquivalentCPUs      float64
	EquivalentCPUsKnown bool
	MemoryBytes         uint64
	MemoryKnown         bool
}

type hostProcBaseline struct {
	valid          bool
	at             time.Time
	hostTotalTicks uint64
	procs          map[int]uint64
	starts         map[int]uint64
}

// ComputeInstanceHostConsumption derives the equivalent CPUs and the memory
// used by an instance from two process snapshots. CPUs stay unknown without a
// valid previous snapshot of the same processes within maxGap.
func ComputeInstanceHostConsumption(
	prev hostProcBaseline,
	curr HostProcessSample,
	currHostTicks uint64,
	hostCPUKnown bool,
	logicalCPUs int,
	now time.Time,
	maxGap time.Duration,
) (consumption InstanceHostConsumption, next hostProcBaseline) {
	if len(curr.Processes) == 0 {
		return InstanceHostConsumption{}, hostProcBaseline{}
	}
	consumption = InstanceHostConsumption{MemoryBytes: curr.MemoryBytes, MemoryKnown: curr.MemoryKnown}
	next = buildProcBaseline(curr, currHostTicks, hostCPUKnown, now)
	if !prev.valid || !hostCPUKnown || currHostTicks <= prev.hostTotalTicks || logicalCPUs <= 0 {
		return consumption, next
	}
	if gap := now.Sub(prev.at); gap <= 0 || gap > maxGap {
		return consumption, next
	}
	deltaProc, ok := diffProcessTicks(prev, curr.Processes)
	if !ok {
		return consumption, next
	}
	share := min(1, float64(deltaProc)/float64(currHostTicks-prev.hostTotalTicks))
	consumption.EquivalentCPUs = share * float64(logicalCPUs)
	consumption.EquivalentCPUsKnown = true
	return consumption, next
}

func buildProcBaseline(curr HostProcessSample, hostTicks uint64, hostKnown bool, now time.Time) hostProcBaseline {
	procs := make(map[int]uint64, len(curr.Processes))
	starts := make(map[int]uint64, len(curr.Processes))
	for _, p := range curr.Processes {
		procs[p.PID] = p.CPUTicks
		starts[p.PID] = p.StartTime
	}
	return hostProcBaseline{
		valid:          hostKnown,
		at:             now,
		hostTotalTicks: hostTicks,
		procs:          procs,
		starts:         starts,
	}
}

// diffProcessTicks sums the CPU ticks of the same processes since prev. A
// process that changed, by PID reuse or a new start time, invalidates the sum.
func diffProcessTicks(prev hostProcBaseline, curr []HostProcessTick) (uint64, bool) {
	if len(curr) != len(prev.procs) {
		return 0, false
	}
	var delta uint64
	for _, p := range curr {
		prevTick, okTick := prev.procs[p.PID]
		prevStart, okStart := prev.starts[p.PID]
		if !okTick || !okStart || prevStart != p.StartTime || p.CPUTicks < prevTick {
			return 0, false
		}
		delta += p.CPUTicks - prevTick
	}
	return delta, true
}

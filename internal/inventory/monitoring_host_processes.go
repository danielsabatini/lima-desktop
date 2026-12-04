package inventory

import (
	"slices"
	"time"
)

// MeasurementAccuracy classifies the reliability of host process resource attribution.
type MeasurementAccuracy string

// MeasurementAccuracy levels ordered from most reliable to unavailable.
const (
	AccuracyUnavailable MeasurementAccuracy = "unavailable"
	AccuracyExact       MeasurementAccuracy = "exact"
	AccuracyPartial     MeasurementAccuracy = "partial"
	AccuracyEstimated   MeasurementAccuracy = "estimated"
)

// HostMemoryKind identifies the accounting method used by the platform layer.
type HostMemoryKind string

// HostMemoryKind values distinguishing PSS from RSS fallback.
const (
	HostMemNone HostMemoryKind = "none"
	HostMemPSS  HostMemoryKind = "pss"
	HostMemRSS  HostMemoryKind = "rss"
)

// HostProcessTick holds validated identity and CPU ticks for a single host process.
type HostProcessTick struct {
	PID       int
	StartTime uint64
	CPUTicks  uint64
}

// HostProcessSample holds host process counters for one instance.
type HostProcessSample struct {
	Supported    bool
	FoundAny     bool
	Complete     bool
	Processes    []HostProcessTick
	MemoryBytes  uint64
	MemoryMethod HostMemoryKind
	Limitation   string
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

// InstanceHostConsumption holds evaluated host CPU and memory consumption for one instance.
type InstanceHostConsumption struct {
	CPUPercent          MetricPercent
	EquivalentCPUs      float64
	EquivalentCPUsKnown bool
	MemoryBytes         uint64
	MemoryKnown         bool
	Accuracy            MeasurementAccuracy
	Limitation          string
}

// AggregatedInstanceConsumption totals host consumption across running instances.
type AggregatedInstanceConsumption struct {
	RunningCount        int
	MeasuredCount       int
	CPUPercent          MetricPercent
	EquivalentCPUs      float64
	EquivalentCPUsKnown bool
	MemoryBytes         uint64
	MemoryKnown         bool
	Accuracy            MeasurementAccuracy
	Limitation          string
}

type hostProcBaseline struct {
	valid          bool
	at             time.Time
	hostTotalTicks uint64
	procs          map[int]uint64
	starts         map[int]uint64
}

// ComputeInstanceHostConsumption derives host CPU %, equivalent CPUs, memory
// usage and accuracy classification from two process snapshots.
func ComputeInstanceHostConsumption(
	prev hostProcBaseline,
	curr HostProcessSample,
	currHostTicks uint64,
	hostCPUKnown bool,
	logicalCPUs int,
	now time.Time,
	maxGap time.Duration,
) (consumption InstanceHostConsumption, next hostProcBaseline, cpuGap bool) {
	if !curr.Supported || !curr.FoundAny {
		return InstanceHostConsumption{
			Accuracy:   AccuracyUnavailable,
			Limitation: curr.Limitation,
		}, hostProcBaseline{}, true
	}

	consumption = InstanceHostConsumption{
		MemoryBytes: curr.MemoryBytes,
		MemoryKnown: curr.MemoryMethod != HostMemNone,
		Accuracy:    classifySampleAccuracy(curr),
		Limitation:  curr.Limitation,
	}
	next = buildProcBaseline(curr, currHostTicks, hostCPUKnown, now)
	if !prev.valid || !hostCPUKnown || currHostTicks <= prev.hostTotalTicks {
		return consumption, next, true
	}
	gap := now.Sub(prev.at)
	if gap <= 0 || gap > maxGap {
		return consumption, next, true
	}
	deltaProc, ok := diffProcessTicks(prev, curr.Processes)
	if !ok {
		return consumption, next, true
	}
	deltaHost := currHostTicks - prev.hostTotalTicks
	pct := max(0, min(100, float64(deltaProc)/float64(deltaHost)*100))
	consumption.CPUPercent = MetricPercent{Value: pct, Known: true}
	if logicalCPUs > 0 {
		consumption.EquivalentCPUs = (pct / 100) * float64(logicalCPUs)
		consumption.EquivalentCPUsKnown = true
	}
	return consumption, next, false
}

func classifySampleAccuracy(curr HostProcessSample) MeasurementAccuracy {
	switch {
	case !curr.Complete:
		return AccuracyPartial
	case curr.MemoryMethod == HostMemRSS:
		return AccuracyEstimated
	default:
		return AccuracyExact
	}
}

func buildProcBaseline(curr HostProcessSample, hostTicks uint64, hostKnown bool, now time.Time) hostProcBaseline {
	procs := make(map[int]uint64, len(curr.Processes))
	starts := make(map[int]uint64, len(curr.Processes))
	for _, p := range curr.Processes {
		procs[p.PID] = p.CPUTicks
		starts[p.PID] = p.StartTime
	}
	return hostProcBaseline{
		valid:          hostKnown && len(curr.Processes) > 0,
		at:             now,
		hostTotalTicks: hostTicks,
		procs:          procs,
		starts:         starts,
	}
}

func diffProcessTicks(prev hostProcBaseline, curr []HostProcessTick) (uint64, bool) {
	if len(curr) == 0 || len(curr) != len(prev.procs) {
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

// BuildAggregatedInstanceConsumption sums host consumption across running
// instances and explicitly marks partial or estimated totals.
func BuildAggregatedInstanceConsumption(
	runningNames []string,
	samples map[string]InstanceHostConsumption,
) AggregatedInstanceConsumption {
	if len(runningNames) == 0 {
		return AggregatedInstanceConsumption{
			CPUPercent:          MetricPercent{Value: 0, Known: true},
			EquivalentCPUsKnown: true,
			MemoryKnown:         true,
			Accuracy:            AccuracyExact,
		}
	}
	acc := aggregateInstanceSamples(runningNames, samples)
	return finalizeAggregatedConsumption(len(runningNames), acc)
}

type aggregationAccumulator struct {
	measured     int
	cpuMeasured  int
	cpuSum       float64
	eqCPUsSum    float64
	eqCPUsAny    bool
	memSum       uint64
	hasPartial   bool
	hasEstimated bool
	firstReason  string
}

func aggregateInstanceSamples(running []string, samples map[string]InstanceHostConsumption) aggregationAccumulator {
	var acc aggregationAccumulator
	for _, name := range running {
		sample, ok := samples[name]
		if !ok || sample.Accuracy == AccuracyUnavailable || !sample.MemoryKnown {
			if acc.firstReason == "" && sample.Limitation != "" {
				acc.firstReason = sample.Limitation
			}
			continue
		}
		acc.measured++
		acc.memSum += sample.MemoryBytes
		if sample.CPUPercent.Known {
			acc.cpuMeasured++
			acc.cpuSum += sample.CPUPercent.Value
			if sample.EquivalentCPUsKnown {
				acc.eqCPUsSum += sample.EquivalentCPUs
				acc.eqCPUsAny = true
			}
		}
		switch sample.Accuracy {
		case AccuracyPartial:
			acc.hasPartial = true
		case AccuracyEstimated:
			acc.hasEstimated = true
		}
	}
	return acc
}

func finalizeAggregatedConsumption(runningCount int, acc aggregationAccumulator) AggregatedInstanceConsumption {
	if acc.measured == 0 {
		limitation := acc.firstReason
		if limitation == "" {
			limitation = "Host process consumption is unavailable for running instances."
		}
		return AggregatedInstanceConsumption{
			RunningCount: runningCount,
			Accuracy:     AccuracyUnavailable,
			Limitation:   limitation,
		}
	}
	out := AggregatedInstanceConsumption{
		RunningCount:  runningCount,
		MeasuredCount: acc.measured,
		MemoryBytes:   acc.memSum,
		MemoryKnown:   true,
	}
	if acc.cpuMeasured > 0 {
		out.CPUPercent = MetricPercent{Value: min(100, acc.cpuSum), Known: true}
		out.EquivalentCPUs = acc.eqCPUsSum
		out.EquivalentCPUsKnown = acc.eqCPUsAny
	}
	switch {
	case acc.measured < runningCount || acc.hasPartial || (acc.cpuMeasured > 0 && acc.cpuMeasured < runningCount):
		out.Accuracy = AccuracyPartial
		out.Limitation = "Only part of the running instances could be measured on the host."
	case acc.hasEstimated:
		out.Accuracy = AccuracyEstimated
		out.Limitation = "Memory includes RSS fallback where PSS was unavailable."
	default:
		out.Accuracy = AccuracyExact
	}
	return out
}

func cloneHostProcessSamples(src map[string]HostProcessSample) map[string]HostProcessSample {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]HostProcessSample, len(src))
	for k, v := range src {
		v.Processes = slices.Clone(v.Processes)
		out[k] = v
	}
	return out
}

package inventory

import (
	"errors"
	"maps"
	"time"
)

// Monitoring timing and history capacity bounds.
const (
	DefaultCollectionInterval   = 5 * time.Second
	MinCollectionInterval       = 2 * time.Second
	MaxCollectionInterval       = 60 * time.Second
	DefaultHistoryRetention     = 15 * time.Minute
	MinHistoryRetention         = 5 * time.Minute
	MaxHistoryRetention         = 60 * time.Minute
	MaxHistoryPoints            = 1800
	MaxTrackedInstanceHistories = 16
)

// StorageActivity holds guest block read/write throughput in bytes per second.
type StorageActivity struct {
	ReadBytesPerSec  float64
	WriteBytesPerSec float64
	Known            bool
}

// NetworkActivity holds guest RX/TX throughput in bits per second and cumulative
// byte counters since interface/guest initialization.
type NetworkActivity struct {
	RXBitsPerSec float64
	TXBitsPerSec float64
	RatesKnown   bool
	TotalRXBytes uint64
	TotalTXBytes uint64
	TotalsKnown  bool
}

// PerVCPUUsage holds normalized utilization for one guest virtual CPU.
type PerVCPUUsage struct {
	Index   int
	Percent MetricPercent
}

// DiskCounters holds cumulative read and write bytes for one block device.
type DiskCounters struct {
	ReadBytes  uint64
	WriteBytes uint64
}

// NetCounters holds cumulative RX and TX bytes for one network interface.
type NetCounters struct {
	RXBytes uint64
	TXBytes uint64
}

// ValidateCollectionInterval validates a collection interval in whole seconds.
func ValidateCollectionInterval(seconds int) error {
	d := time.Duration(seconds) * time.Second
	if d < MinCollectionInterval || d > MaxCollectionInterval {
		return errors.New("collection interval must be between 2 and 60 seconds")
	}
	return nil
}

// ValidateHistoryRetention validates a history retention window in whole minutes.
func ValidateHistoryRetention(minutes int) error {
	d := time.Duration(minutes) * time.Minute
	if d < MinHistoryRetention || d > MaxHistoryRetention {
		return errors.New("history retention must be between 5 and 60 minutes")
	}
	return nil
}

// MaxGapForInterval returns the maximum allowed elapsed time between samples
// before a gap is recorded (at least 30s or 3x the collection interval).
func MaxGapForInterval(interval time.Duration) time.Duration {
	return max(maxSampleGap, 3*interval)
}

// CPUPercentWithGap computes normalized CPU utilization in [0, 100], rejecting
// invalid gaps, counter resets, and gaps exceeding maxGap.
func CPUPercentWithGap(prevTotal, prevIdle, currTotal, currIdle uint64, gap, maxGap time.Duration) MetricPercent {
	if gap <= 0 || gap > maxGap {
		return MetricPercent{}
	}
	if currTotal <= prevTotal || currIdle < prevIdle {
		return MetricPercent{}
	}
	deltaTotal := currTotal - prevTotal
	deltaIdle := currIdle - prevIdle
	if deltaIdle > deltaTotal {
		return MetricPercent{}
	}
	pct := float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
	return MetricPercent{Value: max(0, min(100, pct)), Known: true}
}

// ComputePerVCPU computes normalized utilization for each guest vCPU.
func ComputePerVCPU(prev, curr []CPUTicks, gap, maxGap time.Duration, hasPrev, rebooted bool) []PerVCPUUsage {
	if len(curr) == 0 {
		return nil
	}
	out := make([]PerVCPUUsage, len(curr))
	canDiff := hasPrev && !rebooted && len(prev) == len(curr)
	for i, c := range curr {
		out[i] = PerVCPUUsage{Index: i}
		if canDiff {
			out[i].Percent = CPUPercentWithGap(prev[i].Total, prev[i].Idle, c.Total, c.Idle, gap, maxGap)
		}
	}
	return out
}

// ComputeStorageActivity calculates aggregate read and write byte rates across
// eligible block devices. Device additions, removals, resets or reboots clear
// the rate to unknown to avoid spurious spikes.
func ComputeStorageActivity(
	prev, curr map[string]DiskCounters,
	gap, maxGap time.Duration,
	hasPrev, rebooted bool,
) StorageActivity {
	if !hasPrev || rebooted || gap <= 0 || gap > maxGap || len(curr) == 0 || len(curr) != len(prev) {
		return StorageActivity{}
	}
	var deltaRead, deltaWrite uint64
	for name, cur := range curr {
		old, ok := prev[name]
		if !ok || cur.ReadBytes < old.ReadBytes || cur.WriteBytes < old.WriteBytes {
			return StorageActivity{}
		}
		deltaRead += cur.ReadBytes - old.ReadBytes
		deltaWrite += cur.WriteBytes - old.WriteBytes
	}
	secs := gap.Seconds()
	return StorageActivity{
		ReadBytesPerSec:  float64(deltaRead) / secs,
		WriteBytesPerSec: float64(deltaWrite) / secs,
		Known:            true,
	}
}

// ComputeNetworkActivity calculates aggregate RX/TX bit rates and cumulative
// byte totals across eligible interfaces. Interface set changes or counter
// resets discard only rates while preserving valid cumulative totals.
func ComputeNetworkActivity(
	prev, curr map[string]NetCounters,
	gap, maxGap time.Duration,
	hasPrev, rebooted bool,
) NetworkActivity {
	if len(curr) == 0 {
		return NetworkActivity{}
	}
	var totalRX, totalTX uint64
	for _, cur := range curr {
		totalRX += cur.RXBytes
		totalTX += cur.TXBytes
	}
	activity := NetworkActivity{
		TotalRXBytes: totalRX,
		TotalTXBytes: totalTX,
		TotalsKnown:  true,
	}
	if !hasPrev || rebooted || gap <= 0 || gap > maxGap || len(curr) != len(prev) {
		return activity
	}
	var deltaRX, deltaTX uint64
	for name, cur := range curr {
		old, ok := prev[name]
		if !ok || cur.RXBytes < old.RXBytes || cur.TXBytes < old.TXBytes {
			return activity
		}
		deltaRX += cur.RXBytes - old.RXBytes
		deltaTX += cur.TXBytes - old.TXBytes
	}
	secs := gap.Seconds()
	activity.RXBitsPerSec = float64(deltaRX) * 8 / secs
	activity.TXBitsPerSec = float64(deltaTX) * 8 / secs
	activity.RatesKnown = true
	return activity
}

func cloneDiskCounters(src map[string]DiskCounters) map[string]DiskCounters {
	if len(src) == 0 {
		return nil
	}
	return maps.Clone(src)
}

func cloneNetCounters(src map[string]NetCounters) map[string]NetCounters {
	if len(src) == 0 {
		return nil
	}
	return maps.Clone(src)
}

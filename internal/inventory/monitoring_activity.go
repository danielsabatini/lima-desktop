package inventory

import (
	"errors"
	"maps"
	"time"
)

// Monitoring collection interval bounds.
const (
	DefaultCollectionInterval = 5 * time.Second
	MinCollectionInterval     = 2 * time.Second
	MaxCollectionInterval     = 60 * time.Second
)

// StorageActivity holds guest block read/write throughput in bytes per second.
type StorageActivity struct {
	ReadBytesPerSec  float64
	WriteBytesPerSec float64
	Known            bool
}

// NetworkActivity holds RX/TX throughput in bits per second.
type NetworkActivity struct {
	RXBitsPerSec float64
	TXBitsPerSec float64
	RatesKnown   bool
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

// ComputeNetworkActivity calculates aggregate RX/TX bit rates across eligible
// interfaces. Interface set changes or counter resets leave the rates unknown.
func ComputeNetworkActivity(
	prev, curr map[string]NetCounters,
	gap, maxGap time.Duration,
	hasPrev, rebooted bool,
) NetworkActivity {
	if !hasPrev || rebooted || gap <= 0 || gap > maxGap || len(curr) == 0 || len(curr) != len(prev) {
		return NetworkActivity{}
	}
	var deltaRX, deltaTX uint64
	for name, cur := range curr {
		old, ok := prev[name]
		if !ok || cur.RXBytes < old.RXBytes || cur.TXBytes < old.TXBytes {
			return NetworkActivity{}
		}
		deltaRX += cur.RXBytes - old.RXBytes
		deltaTX += cur.TXBytes - old.TXBytes
	}
	secs := gap.Seconds()
	return NetworkActivity{
		RXBitsPerSec: float64(deltaRX) * 8 / secs,
		TXBitsPerSec: float64(deltaTX) * 8 / secs,
		RatesKnown:   true,
	}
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

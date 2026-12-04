package inventory

import (
	"errors"
	"testing"
	"time"
)

func hostIOSample(read, write, rx, tx uint64) HostSample {
	return HostSample{
		LogicalCPUs: 8,
		IOSupported: true,
		DiskIO:      map[string]DiskCounters{"nvme0n1": {ReadBytes: read, WriteBytes: write}},
		DiskIOKnown: true,
		NetIO:       map[string]NetCounters{"enp4s0": {RXBytes: rx, TXBytes: tx}},
		NetIOKnown:  true,
	}
}

func TestRecordHostComputesIORates(t *testing.T) {
	state := NewMonitorState()
	state.SetHostEnabled(true)
	gen, _ := state.HostTarget()
	t0 := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC)

	// 1st sample: supported but no baseline yet.
	state.RecordHost(gen, hostIOSample(1000, 2000, 3000, 4000), nil, t0)
	snap := state.HostSnapshot()
	if !snap.IOSupported || snap.StorageIO.Known || snap.NetworkIO.RatesKnown {
		t.Fatalf("1st sample = %+v / %+v, want supported and unknown", snap.StorageIO, snap.NetworkIO)
	}

	// 2nd sample 5s later: 10 MiB read, 5 MiB written, 1 MB received, 0.5 MB sent.
	t1 := t0.Add(5 * time.Second)
	state.RecordHost(gen, hostIOSample(1000+10<<20, 2000+5<<20, 3000+1_000_000, 4000+500_000), nil, t1)
	snap = state.HostSnapshot()
	if snap.StorageIO.ReadBytesPerSec != 2<<20 || snap.StorageIO.WriteBytesPerSec != 1<<20 {
		t.Errorf("storage = %+v, want 2 MiB/s read and 1 MiB/s write", snap.StorageIO)
	}
	if snap.NetworkIO.RXBitsPerSec != 1_600_000 || snap.NetworkIO.TXBitsPerSec != 800_000 {
		t.Errorf("network = %+v, want 1.6 Mbps RX and 0.8 Mbps TX", snap.NetworkIO)
	}

	// Counter going backwards: rates become unknown, never negative.
	t2 := t1.Add(5 * time.Second)
	state.RecordHost(gen, hostIOSample(10, 10, 10, 10), nil, t2)
	snap = state.HostSnapshot()
	if snap.StorageIO.Known || snap.NetworkIO.RatesKnown {
		t.Errorf("after reset = %+v / %+v, want unknown", snap.StorageIO, snap.NetworkIO)
	}

	// Device added: unknown for that sample, known again on the next one.
	added := hostIOSample(20, 20, 20, 20)
	added.DiskIO["sda"] = DiskCounters{}
	state.RecordHost(gen, added, nil, t2.Add(5*time.Second))
	if state.HostSnapshot().StorageIO.Known {
		t.Error("storage known right after a disk was added")
	}
	next := hostIOSample(30, 30, 30, 30)
	next.DiskIO["sda"] = DiskCounters{ReadBytes: 5}
	state.RecordHost(gen, next, nil, t2.Add(10*time.Second))
	if !state.HostSnapshot().StorageIO.Known {
		t.Error("storage unknown on the sample after a disk was added")
	}
}

func TestRecordHostIOBaselineResets(t *testing.T) {
	state := NewMonitorState()
	state.SetHostEnabled(true)
	gen, _ := state.HostTarget()
	t0 := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC)
	state.RecordHost(gen, hostIOSample(0, 0, 0, 0), nil, t0)

	// Re-enabling discards the old baseline.
	state.SetHostEnabled(false)
	state.SetHostEnabled(true)
	gen, _ = state.HostTarget()
	state.RecordHost(gen, hostIOSample(100, 100, 100, 100), nil, t0.Add(5*time.Second))
	if snap := state.HostSnapshot(); snap.StorageIO.Known || snap.NetworkIO.RatesKnown {
		t.Errorf("rates after re-enable = %+v / %+v, want unknown", snap.StorageIO, snap.NetworkIO)
	}

	// Unreadable counters clear the baseline; collection errors record gaps.
	state.RecordHost(gen, HostSample{IOSupported: true}, nil, t0.Add(10*time.Second))
	state.RecordHost(gen, hostIOSample(200, 200, 200, 200), nil, t0.Add(15*time.Second))
	if snap := state.HostSnapshot(); snap.StorageIO.Known || snap.NetworkIO.RatesKnown {
		t.Error("rates known right after counters were unreadable")
	}
	state.RecordHost(gen, hostIOSample(300, 300, 300, 300), nil, t0.Add(20*time.Second))
	if !state.HostSnapshot().NetworkIO.RatesKnown {
		t.Fatal("network rate unknown after a new baseline")
	}
	// A collection error keeps the baseline: the next sample still has a rate.
	state.RecordHost(gen, HostSample{}, errors.New("read failed"), t0.Add(25*time.Second))
	state.RecordHost(gen, hostIOSample(400, 400, 400, 400), nil, t0.Add(30*time.Second))
	if !state.HostSnapshot().StorageIO.Known {
		t.Error("storage rate unknown after a transient collection error")
	}

	// Unsupported platforms report no I/O.
	state.RecordHost(gen, HostSample{LogicalCPUs: 8}, nil, t0.Add(35*time.Second))
	if state.HostSnapshot().IOSupported {
		t.Error("IOSupported = true for an unsupported sample")
	}
}

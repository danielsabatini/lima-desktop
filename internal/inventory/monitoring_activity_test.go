package inventory

import (
	"testing"
	"time"
)

func TestValidateCollectionIntervalAndRetention(t *testing.T) {
	for _, valid := range []int{2, 5, 30, 60} {
		if err := ValidateCollectionInterval(valid); err != nil {
			t.Errorf("ValidateCollectionInterval(%d) = %v, want nil", valid, err)
		}
	}
	for _, invalid := range []int{-1, 0, 1, 61, 120} {
		if err := ValidateCollectionInterval(invalid); err == nil {
			t.Errorf("ValidateCollectionInterval(%d) = nil, want error", invalid)
		}
	}

	for _, valid := range []int{5, 15, 45, 60} {
		if err := ValidateHistoryRetention(valid); err != nil {
			t.Errorf("ValidateHistoryRetention(%d) = %v, want nil", valid, err)
		}
	}
	for _, invalid := range []int{-5, 0, 4, 61, 180} {
		if err := ValidateHistoryRetention(invalid); err == nil {
			t.Errorf("ValidateHistoryRetention(%d) = nil, want error", invalid)
		}
	}

	if got := MaxGapForInterval(5 * time.Second); got != 30*time.Second {
		t.Errorf("MaxGapForInterval(5s) = %v, want 30s", got)
	}
	if got := MaxGapForInterval(30 * time.Second); got != 90*time.Second {
		t.Errorf("MaxGapForInterval(30s) = %v, want 90s", got)
	}
}

func TestComputeStorageActivity(t *testing.T) {
	prev := map[string]DiskCounters{
		"vda": {ReadBytes: 1000, WriteBytes: 2000},
		"vdb": {ReadBytes: 500, WriteBytes: 500},
	}
	curr := map[string]DiskCounters{
		"vda": {ReadBytes: 11000, WriteBytes: 7000},
		"vdb": {ReadBytes: 3000, WriteBytes: 3000},
	}

	first := ComputeStorageActivity(nil, curr, 5*time.Second, 30*time.Second, false, false)
	if first.Known {
		t.Fatalf("first sample should not know rates: %+v", first)
	}

	got := ComputeStorageActivity(prev, curr, 5*time.Second, 30*time.Second, true, false)
	if !got.Known || got.ReadBytesPerSec != 2500 || got.WriteBytesPerSec != 1500 {
		t.Errorf("ComputeStorageActivity() = %+v, want R=2500 W=1500", got)
	}

	// Counter reset or device set change returns Known=false.
	resetCurr := map[string]DiskCounters{"vda": {ReadBytes: 100, WriteBytes: 7000}, "vdb": curr["vdb"]}
	if reset := ComputeStorageActivity(prev, resetCurr, 5*time.Second, 30*time.Second, true, false); reset.Known {
		t.Errorf("counter reset should be unknown: %+v", reset)
	}
	changedSet := map[string]DiskCounters{"vda": curr["vda"]}
	if changed := ComputeStorageActivity(prev, changedSet, 5*time.Second, 30*time.Second, true, false); changed.Known {
		t.Errorf("device set change should be unknown: %+v", changed)
	}
	if rebooted := ComputeStorageActivity(prev, curr, 5*time.Second, 30*time.Second, true, true); rebooted.Known {
		t.Errorf("rebooted should be unknown: %+v", rebooted)
	}
}

func TestComputeNetworkActivity(t *testing.T) {
	prev := map[string]NetCounters{
		"eth0":  {RXBytes: 1000, TXBytes: 2000},
		"lima0": {RXBytes: 500, TXBytes: 500},
	}
	curr := map[string]NetCounters{
		"eth0":  {RXBytes: 6000, TXBytes: 4500},
		"lima0": {RXBytes: 1500, TXBytes: 1000},
	}

	// 1st sample has TotalsKnown=true and RatesKnown=false.
	first := ComputeNetworkActivity(nil, curr, 5*time.Second, 30*time.Second, false, false)
	if !first.TotalsKnown || first.RatesKnown || first.TotalRXBytes != 7500 || first.TotalTXBytes != 5500 {
		t.Fatalf("first net sample = %+v", first)
	}

	// 2nd sample: delta RX = 6000 B in 5s = 9600 bps; delta TX = 3000 B in 5s = 4800 bps.
	got := ComputeNetworkActivity(prev, curr, 5*time.Second, 30*time.Second, true, false)
	if !got.RatesKnown || !got.TotalsKnown || got.RXBitsPerSec != 9600 || got.TXBitsPerSec != 4800 {
		t.Errorf("ComputeNetworkActivity() = %+v, want RX=9600 TX=4800", got)
	}

	// Interface added or removed: rates discarded, totals kept.
	added := map[string]NetCounters{"eth0": curr["eth0"], "lima0": curr["lima0"], "lima1": {RXBytes: 100, TXBytes: 50}}
	if res := ComputeNetworkActivity(prev, added, 5*time.Second, 30*time.Second, true, false); res.RatesKnown || !res.TotalsKnown {
		t.Errorf("added interface = %+v, want RatesKnown=false TotalsKnown=true", res)
	}

	// Counter reset on one interface: rates discarded, totals kept.
	reset := map[string]NetCounters{"eth0": {RXBytes: 100, TXBytes: 4500}, "lima0": curr["lima0"]}
	if res := ComputeNetworkActivity(prev, reset, 5*time.Second, 30*time.Second, true, false); res.RatesKnown || !res.TotalsKnown {
		t.Errorf("counter reset = %+v, want RatesKnown=false TotalsKnown=true", res)
	}
}

func TestComputePerVCPU(t *testing.T) {
	prev := []CPUTicks{{Total: 1000, Idle: 800}, {Total: 1000, Idle: 500}}
	curr := []CPUTicks{{Total: 2000, Idle: 1550}, {Total: 2000, Idle: 1000}}

	first := ComputePerVCPU(nil, curr, 5*time.Second, 30*time.Second, false, false)
	if len(first) != 2 || first[0].Percent.Known || first[1].Percent.Known {
		t.Fatalf("first per-vCPU = %+v, want 2 unknown", first)
	}

	got := ComputePerVCPU(prev, curr, 5*time.Second, 30*time.Second, true, false)
	if len(got) != 2 || !got[0].Percent.Known || got[0].Percent.Value != 25 || !got[1].Percent.Known || got[1].Percent.Value != 50 {
		t.Errorf("ComputePerVCPU() = %+v, want [25%%, 50%%]", got)
	}
}

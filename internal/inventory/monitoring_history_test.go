package inventory

import (
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestHistorySeriesRetentionGapAndCap(t *testing.T) {
	var series HistorySeries
	t0 := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	retention := 5 * time.Minute

	series.Append(HistoryPoint{At: t0, Value: 10, Valid: true}, t0, retention)
	series.AppendGap(t0.Add(5*time.Second), retention)
	series.AppendGap(t0.Add(10*time.Second), retention) // consecutive gap coalesced
	series.Append(HistoryPoint{At: t0.Add(15 * time.Second), Value: 40, Valid: true}, t0.Add(15*time.Second), retention)

	if len(series.Points) != 3 || series.Points[1].Valid {
		t.Fatalf("expected 3 points with non-interpolated gap: %+v", series.Points)
	}
	sum := series.Summary()
	if sum.ValidCount != 2 || sum.Min != 10 || sum.Max != 40 || sum.Current != 40 {
		t.Errorf("Summary() = %+v", sum)
	}

	// Advancing past retention expires older points.
	later := t0.Add(6 * time.Minute)
	series.Append(HistoryPoint{At: later, Value: 25, Valid: true}, later, retention)
	if len(series.Points) != 1 || series.Points[0].Value != 25 {
		t.Errorf("expired points remained: %+v", series.Points)
	}

	// Hard cap MaxHistoryPoints is never exceeded even within retention.
	var capped HistorySeries
	longRetention := 60 * time.Minute
	for i := range MaxHistoryPoints + 50 {
		ts := t0.Add(time.Duration(i) * time.Second)
		capped.Append(HistoryPoint{At: ts, Value: float64(i), Valid: true}, ts, longRetention)
	}
	if len(capped.Points) != MaxHistoryPoints {
		t.Errorf("capped length = %d, want %d", len(capped.Points), MaxHistoryPoints)
	}
	if capped.Points[0].Value != 50 {
		t.Errorf("oldest kept value = %v, want 50 (FIFO eviction)", capped.Points[0].Value)
	}
}

func TestHistoryStoreEvictionStopAndDelete(t *testing.T) {
	store := NewHistoryStore()
	t0 := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	retention := 15 * time.Minute

	// Track > MaxTrackedInstanceHistories instances; oldest evicted cleanly.
	for i := range MaxTrackedInstanceHistories + 2 {
		name := string(rune('a'+i)) + "-vm"
		store.RecordInstancePoint(name, ChartGuestCPU, HistoryPoint{At: t0, Value: 15, Valid: true}, retention)
	}
	if got := len(store.instances); got != MaxTrackedInstanceHistories {
		t.Errorf("tracked instances = %d, want cap %d", got, MaxTrackedInstanceHistories)
	}

	// Trim discards entries older than new shorter retention.
	store.RecordHostPoint(ChartHostCPU, HistoryPoint{At: t0, Value: 20, Valid: true}, retention)
	store.RecordHostPoint(ChartHostCPU, HistoryPoint{At: t0.Add(10 * time.Minute), Value: 35, Valid: true}, retention)
	store.TrimAll(t0.Add(10*time.Minute), 5*time.Minute)
	pts := store.HostSeries(ChartHostCPU, t0.Add(10*time.Minute), 5*time.Minute)
	if len(pts) != 1 || pts[0].Value != 35 {
		t.Errorf("after Trim(5m) = %+v, want only 35", pts)
	}

	// Deleting an instance drops its history immediately.
	last := string(rune('a'+MaxTrackedInstanceHistories+1)) + "-vm"
	tRecent := t0.Add(10 * time.Minute)
	store.RecordInstancePoint(last, ChartGuestCPU, HistoryPoint{At: tRecent, Value: 25, Valid: true}, retention)
	if !store.HasInstanceHistory(last, tRecent, retention) {
		t.Fatal("expected retained history before Delete")
	}
	store.DeleteInstance(last)
	if store.HasInstanceHistory(last, tRecent, retention) {
		t.Error("expected history removed after Delete")
	}
}

func TestMonitorStateHistoryIntegrationAndTimingRace(t *testing.T) {
	state := NewMonitorState()
	t0 := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	if err := state.SetTiming(2*time.Second, 5*time.Minute, t0); err != nil {
		t.Fatalf("SetTiming() error = %v", err)
	}
	if err := state.SetTiming(time.Second, 5*time.Minute, t0); err == nil {
		t.Fatal("expected invalid interval error")
	}

	state.SetInstanceEnabled(true)
	web := lima.Instance{Name: "web", State: lima.StateRunning, OS: "Linux", Dir: "/home/u/.lima/web"}
	state.SelectInstance(&web, false)
	_, _, gen, _, _ := state.InstanceTarget()

	sample1 := GuestSample{
		CPUTotal: 1000, CPUIdle: 800, CPUKnown: true,
		PerCPU:      []CPUTicks{{Total: 500, Idle: 400}, {Total: 500, Idle: 400}},
		PerCPUKnown: true,
		MemTotal:    4 << 30, MemAvailable: 3 << 30, MemoryKnown: true,
		DiskIO:      map[string]DiskCounters{"vda": {ReadBytes: 1000, WriteBytes: 2000}},
		DiskIOKnown: true,
		NetIO:       map[string]NetCounters{"eth0": {RXBytes: 1000, TXBytes: 2000}},
		NetIOKnown:  true,
	}
	state.RecordInstance("web", gen, sample1, nil, 1<<30, true, t0)

	sample2 := GuestSample{
		CPUTotal: 2000, CPUIdle: 1400, CPUKnown: true,
		PerCPU:      []CPUTicks{{Total: 1000, Idle: 800}, {Total: 1000, Idle: 600}},
		PerCPUKnown: true,
		MemTotal:    4 << 30, MemAvailable: 2 << 30, MemoryKnown: true,
		DiskIO:      map[string]DiskCounters{"vda": {ReadBytes: 5000, WriteBytes: 6000}},
		DiskIOKnown: true,
		NetIO:       map[string]NetCounters{"eth0": {RXBytes: 3000, TXBytes: 4000}},
		NetIOKnown:  true,
	}
	state.RecordInstance("web", gen, sample2, nil, 1<<30, true, t0.Add(2*time.Second))

	snap := state.InstanceSnapshot()
	if !snap.StorageIO.Known || snap.StorageIO.ReadBytesPerSec != 2000 || !snap.NetworkIO.RatesKnown || snap.NetworkIO.RXBitsPerSec != 8000 {
		t.Fatalf("activity snapshot = %+v", snap)
	}
	if len(snap.PerCPU) != 2 || !snap.PerCPU[0].Percent.Known || snap.PerCPU[0].Percent.Value != 20 || snap.PerCPU[1].Percent.Value != 60 {
		t.Fatalf("per-vCPU = %+v", snap.PerCPU)
	}

	// Stopping retains history marked HistoricalOnly while clearing live current usage.
	state.ObserveInstances([]lima.Instance{{Name: "web", State: lima.StateStopped, OS: "Linux", Dir: "/home/u/.lima/web"}}, true, nil)
	stoppedSnap := state.InstanceSnapshot()
	if stoppedSnap.Status != MonitorNotRunning || !stoppedSnap.HasHistory || stoppedSnap.StorageIO.Known {
		t.Fatalf("stopped snapshot = %+v", stoppedSnap)
	}
	hist := state.HistorySnapshot("web", ChartGuestCPU, t0.Add(3*time.Second))
	if !hist.HistoricalOnly || len(hist.Points) == 0 {
		t.Fatalf("post-stop history view = %+v", hist)
	}

	// Concurrent reads/writes under -race.
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 20 {
				_ = state.HistorySnapshot("web", ChartGuestNetworkIO, t0.Add(time.Duration(j)*time.Second))
				_ = state.SetTiming(5*time.Second, 15*time.Minute, t0.Add(time.Duration(j)*time.Second))
			}
		}()
	}
	wg.Wait()
}

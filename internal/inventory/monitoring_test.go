package inventory

import (
	"errors"
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestCPUPercentCalculations(t *testing.T) {
	tests := []struct {
		name                string
		prevTotal, prevIdle uint64
		currTotal, currIdle uint64
		gap                 time.Duration
		wantKnown           bool
		wantValue           float64
	}{
		{name: "normal 25 percent", prevTotal: 1000, prevIdle: 800, currTotal: 2000, currIdle: 1550, gap: 5 * time.Second, wantKnown: true, wantValue: 25},
		{name: "full utilization clamped", prevTotal: 1000, prevIdle: 500, currTotal: 1500, currIdle: 500, gap: 5 * time.Second, wantKnown: true, wantValue: 100},
		{name: "zero utilization", prevTotal: 1000, prevIdle: 500, currTotal: 1500, currIdle: 1000, gap: 5 * time.Second, wantKnown: true, wantValue: 0},
		{name: "counter reset total decreased", prevTotal: 2000, prevIdle: 1500, currTotal: 500, currIdle: 400, gap: 5 * time.Second, wantKnown: false},
		{name: "counter equal total", prevTotal: 2000, prevIdle: 1500, currTotal: 2000, currIdle: 1500, gap: 5 * time.Second, wantKnown: false},
		{name: "idle decreased", prevTotal: 1000, prevIdle: 800, currTotal: 1500, currIdle: 700, gap: 5 * time.Second, wantKnown: false},
		{name: "idle delta exceeds total delta", prevTotal: 1000, prevIdle: 500, currTotal: 1100, currIdle: 700, gap: 5 * time.Second, wantKnown: false},
		{name: "clock regression", prevTotal: 1000, prevIdle: 800, currTotal: 2000, currIdle: 1500, gap: -time.Second, wantKnown: false},
		{name: "zero time delta", prevTotal: 1000, prevIdle: 800, currTotal: 2000, currIdle: 1500, gap: 0, wantKnown: false},
		{name: "suspend gap over 30s", prevTotal: 1000, prevIdle: 800, currTotal: 2000, currIdle: 1500, gap: 31 * time.Second, wantKnown: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CPUPercentWithGap(tt.prevTotal, tt.prevIdle, tt.currTotal, tt.currIdle, tt.gap, maxSampleGap)
			if got.Known != tt.wantKnown {
				t.Fatalf("Known = %t, want %t", got.Known, tt.wantKnown)
			}
			if tt.wantKnown && (got.Value < tt.wantValue-0.01 || got.Value > tt.wantValue+0.01) {
				t.Errorf("Value = %v, want %v", got.Value, tt.wantValue)
			}
		})
	}
}

func TestMemoryAndStorageCalculations(t *testing.T) {
	mem := ComputeMemoryUsage(1000, 750)
	if !mem.Known || mem.Used != 250 || mem.Available != 750 || mem.Percent != 25 {
		t.Errorf("ComputeMemoryUsage() = %+v", mem)
	}
	if clamped := ComputeMemoryUsage(1000, 1200); !clamped.Known || clamped.Used != 0 || clamped.Available != 1000 {
		t.Errorf("clamped ComputeMemoryUsage() = %+v", clamped)
	}
	if unknown := ComputeMemoryUsage(0, 100); unknown.Known {
		t.Errorf("zero total memory should be unknown: %+v", unknown)
	}

	disk := ComputeStorageUsage(1000, 250, 750)
	if !disk.Known || disk.Percent != 25 {
		t.Errorf("ComputeStorageUsage() = %+v", disk)
	}
	// Reserved root blocks: used+available < total, full for user when available=0.
	full := ComputeStorageUsage(1000, 950, 0)
	if !full.Known || full.Percent != 100 {
		t.Errorf("full storage percent = %+v, want 100", full)
	}
	if unknownDisk := ComputeStorageUsage(0, 0, 0); unknownDisk.Known {
		t.Errorf("zero total storage should be unknown: %+v", unknownDisk)
	}
}

func TestMonitorStateDefaultsAndHostSamples(t *testing.T) {
	state := NewMonitorState()
	if snap := state.HostSnapshot(); snap.Enabled || snap.Status != MonitorDisabled {
		t.Fatalf("initial host = %+v, want disabled", snap)
	}
	if snap := state.InstanceSnapshot(); snap.Enabled || snap.Status != MonitorDisabled {
		t.Fatalf("initial instance = %+v, want disabled", snap)
	}
	if _, ok := state.HostTarget(); ok {
		t.Fatal("HostTarget should be false while disabled")
	}

	state.SetHostEnabled(true)
	gen, ok := state.HostTarget()
	if !ok {
		t.Fatal("HostTarget should be true when enabled")
	}
	if snap := state.HostSnapshot(); !snap.Enabled || snap.Status != MonitorCollecting {
		t.Fatalf("enabled host = %+v, want MonitorCollecting", snap)
	}

	t0 := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	state.RecordHost(gen, HostSample{
		LogicalCPUs: 8,
		CPUTotal:    1000, CPUIdle: 800, CPUKnown: true,
		MemTotal: 16 << 30, MemAvailable: 10 << 30, MemoryKnown: true,
		StorageTotal: 100 << 30, StorageUsed: 40 << 30, StorageAvailable: 55 << 30, StorageKnown: true,
	}, nil, t0)
	snap := state.HostSnapshot()
	if snap.Status != MonitorCurrent || snap.CPUPercent.Known || snap.LogicalCPUs != 8 || !snap.Memory.Known || !snap.Storage.Known {
		t.Fatalf("first host sample = %+v", snap)
	}

	state.RecordHost(gen, HostSample{
		LogicalCPUs: 8,
		CPUTotal:    2000, CPUIdle: 1500, CPUKnown: true,
		MemTotal: 16 << 30, MemAvailable: 10 << 30, MemoryKnown: true,
	}, nil, t0.Add(5*time.Second))
	snap = state.HostSnapshot()
	if snap.Status != MonitorCurrent || !snap.CPUPercent.Known || snap.CPUPercent.Value != 30 {
		t.Fatalf("second host sample = %+v, want 30%% CPU", snap)
	}
}

func TestMonitorStateHostErrorsAndStaleGeneration(t *testing.T) {
	state := NewMonitorState()
	state.SetHostEnabled(true)
	gen, _ := state.HostTarget()
	t0 := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	state.RecordHost(gen, HostSample{LogicalCPUs: 8, CPUTotal: 1000, CPUIdle: 800, CPUKnown: true}, nil, t0)
	state.RecordHost(gen, HostSample{}, errors.New("read failed"), t0.Add(5*time.Second))
	if snap := state.HostSnapshot(); snap.Status != MonitorStale || snap.LastUpdated != t0 || snap.Error != "read failed" {
		t.Fatalf("stale host = %+v", snap)
	}

	// Stale generation is discarded after disable/enable.
	state.SetHostEnabled(false)
	state.SetHostEnabled(true)
	state.RecordHost(gen, HostSample{LogicalCPUs: 8}, nil, t0.Add(10*time.Second))
	if snap := state.HostSnapshot(); snap.Status != MonitorCollecting {
		t.Fatalf("stale generation was not discarded: %+v", snap)
	}

	// Failure without prior sample marks Failed.
	gen2, _ := state.HostTarget()
	state.RecordHost(gen2, HostSample{}, errors.New("boom"), t0.Add(11*time.Second))
	if snap := state.HostSnapshot(); snap.Status != MonitorFailed || snap.Error != "boom" {
		t.Fatalf("failed host = %+v", snap)
	}
}

func TestMonitorStateInstanceEligibility(t *testing.T) {
	state := NewMonitorState()
	state.SetInstanceEnabled(true)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorIdle {
		t.Fatalf("no selection = %+v, want MonitorIdle", snap)
	}

	linuxStopped := lima.Instance{Name: "db", State: lima.StateStopped, OS: "Linux", Dir: "/home/u/.lima/db"}
	windowsRunning := lima.Instance{Name: "win", State: lima.StateRunning, OS: "Windows", Dir: "/home/u/.lima/win"}

	// Stopped instance: no guest collection; a sample is ignored.
	state.SelectInstance(&linuxStopped, false)
	name, gen, wantGuest := state.InstanceTarget()
	if name != "db" || wantGuest {
		t.Fatalf("stopped target = (%q, %t)", name, wantGuest)
	}
	state.RecordInstance("db", gen, GuestSample{MemTotal: 1, MemoryKnown: true}, nil, time.Now())
	if snap := state.InstanceSnapshot(); snap.Status != MonitorNotRunning || snap.Memory.Known {
		t.Fatalf("stopped snapshot = %+v", snap)
	}

	// Non-Linux guest: UnsupportedOS, no guest collection.
	state.SelectInstance(&windowsRunning, false)
	if _, _, wantGuest = state.InstanceTarget(); wantGuest {
		t.Fatal("windows target wants guest collection")
	}
	if snap := state.InstanceSnapshot(); snap.Status != MonitorUnsupportedOS {
		t.Fatalf("windows snapshot = %+v", snap)
	}
}

func TestMonitorStateInstanceRebootStopSwitchAndDelete(t *testing.T) {
	state := NewMonitorState()
	state.SetInstanceEnabled(true)
	linuxRunning := lima.Instance{Name: "web", State: lima.StateRunning, OS: "Linux", Dir: "/home/u/.lima/web"}
	linuxStopped := lima.Instance{Name: "db", State: lima.StateStopped, OS: "Linux", Dir: "/home/u/.lima/db"}

	state.SelectInstance(&linuxRunning, false)
	name, gen, wantGuest := state.InstanceTarget()
	if name != "web" || !wantGuest {
		t.Fatalf("running target = (%q, %t)", name, wantGuest)
	}
	t0 := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	state.RecordInstance("web", gen, GuestSample{
		CPUTotal: 1000, CPUIdle: 800, CPUKnown: true,
		VCPUs: 2, VCPUsKnown: true, UptimeSeconds: 500, UptimeKnown: true,
	}, nil, t0)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorCurrent || snap.CPUPercent.Known || snap.GuestVCPUs != 2 {
		t.Fatalf("first guest sample = %+v", snap)
	}

	state.RecordInstance("web", gen, GuestSample{
		CPUTotal: 2000, CPUIdle: 1400, CPUKnown: true,
		VCPUs: 2, VCPUsKnown: true, UptimeSeconds: 505, UptimeKnown: true,
	}, nil, t0.Add(5*time.Second))
	if snap := state.InstanceSnapshot(); !snap.CPUPercent.Known || snap.CPUPercent.Value != 40 {
		t.Fatalf("second guest sample = %+v, want 40%%", snap)
	}

	// Guest rebooted between polls (uptime dropped): CPU percent resets to unknown.
	state.RecordInstance("web", gen, GuestSample{
		CPUTotal: 300, CPUIdle: 200, CPUKnown: true, UptimeSeconds: 12, UptimeKnown: true,
	}, nil, t0.Add(10*time.Second))
	if snap := state.InstanceSnapshot(); snap.CPUPercent.Known {
		t.Fatalf("post-reboot CPU percent should be unknown: %+v", snap.CPUPercent)
	}

	// Stopping clears guest metrics so old usage is never presented as current.
	state.ObserveInstances([]lima.Instance{{Name: "web", State: lima.StateStopped, OS: "Linux", Dir: "/home/u/.lima/web"}}, true, nil)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorNotRunning || snap.CPUPercent.Known || snap.Memory.Known || !snap.LastUpdated.IsZero() {
		t.Fatalf("stopped instance kept stale guest metrics: %+v", snap)
	}

	// Stale result from old generation after switching instance is discarded.
	state.SelectInstance(&linuxRunning, false)
	_, oldGen, _ := state.InstanceTarget()
	state.SelectInstance(&linuxStopped, false)
	state.RecordInstance("web", oldGen, GuestSample{UptimeSeconds: 9, UptimeKnown: true}, nil, t0.Add(20*time.Second))
	if snap := state.InstanceSnapshot(); snap.InstanceName != "db" || snap.UptimeKnown {
		t.Fatalf("stale instance sample leaked into new selection: %+v", snap)
	}

	// Deletion transitions to MonitorIdle and frees metrics.
	state.ObserveInstances([]lima.Instance{{Name: "web", State: lima.StateRunning, OS: "Linux"}}, true, nil)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorIdle || snap.InstanceName != "" {
		t.Fatalf("deleted instance = %+v, want MonitorIdle", snap)
	}
}

func TestMonitorStateStartingTransition(t *testing.T) {
	state := NewMonitorState()
	state.SetInstanceEnabled(true)
	starting := lima.Instance{Name: "web", State: lima.StateStopped, OS: "Linux", Dir: "/home/u/.lima/web"}
	state.SelectInstance(&starting, true)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorStarting {
		t.Fatalf("starting status = %v, want MonitorStarting", snap.Status)
	}
	if _, _, wantGuest := state.InstanceTarget(); wantGuest {
		t.Fatal("should not collect guest while Starting")
	}

	state.ObserveInstances([]lima.Instance{{Name: "web", State: lima.StateRunning, OS: "Linux", Dir: "/home/u/.lima/web"}}, true, nil)
	if snap := state.InstanceSnapshot(); snap.Status != MonitorCollecting {
		t.Fatalf("running after starting = %v, want MonitorCollecting", snap.Status)
	}
}

func TestMonitorStateConcurrentRace(_ *testing.T) {
	state := NewMonitorState()
	state.SetHostEnabled(true)
	state.SetInstanceEnabled(true)
	inst := lima.Instance{Name: "web", State: lima.StateRunning, OS: "Linux", Dir: "/home/u/.lima/web"}
	state.SelectInstance(&inst, false)

	var wg sync.WaitGroup
	for id := range uint64(4) {
		wg.Add(1)
		go func(id uint64) {
			defer wg.Done()
			now := time.Now()
			for j := range uint64(50) {
				ts := now.Add(time.Duration(j) * time.Second)
				if gen, ok := state.HostTarget(); ok {
					state.RecordHost(gen, HostSample{LogicalCPUs: 4, CPUTotal: 100 * (j + 1), CPUIdle: 50 * (j + 1), CPUKnown: true}, nil, ts)
				}
				if name, gen, _ := state.InstanceTarget(); name != "" {
					state.RecordInstance(name, gen, GuestSample{CPUTotal: 100*(j+1) + id, CPUIdle: 60 * (j + 1), CPUKnown: true}, nil, ts)
				}
				_ = state.HostSnapshot()
				_ = state.InstanceSnapshot()
			}
		}(id)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 25 {
			state.ObserveInstances([]lima.Instance{inst}, true, nil)
			state.NotifyInstanceRestart("web")
		}
	}()
	wg.Wait()
}

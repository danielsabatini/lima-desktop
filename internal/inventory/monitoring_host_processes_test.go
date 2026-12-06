package inventory

import (
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestComputeInstanceHostConsumptionBaselines(t *testing.T) {
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	// No validated processes: nothing is known.
	if none, _ := ComputeInstanceHostConsumption(hostProcBaseline{}, HostProcessSample{}, 1000, true, 8, t0, 30*time.Second); none != (InstanceHostConsumption{}) {
		t.Fatalf("no processes = %+v", none)
	}

	// First sample: memory known, CPUs unknown until a second sample.
	s1 := HostProcessSample{
		Processes:   []HostProcessTick{{PID: 10, StartTime: 1, CPUTicks: 100}, {PID: 11, StartTime: 2, CPUTicks: 50}},
		MemoryBytes: 1 << 30, MemoryKnown: true,
	}
	res1, base1 := ComputeInstanceHostConsumption(hostProcBaseline{}, s1, 1000, true, 8, t0, 30*time.Second)
	if !res1.MemoryKnown || res1.MemoryBytes != 1<<30 || res1.EquivalentCPUsKnown {
		t.Fatalf("first sample = %+v", res1)
	}

	// Second sample: proc delta = 250, host delta = 2000 -> 12.5% of 8 CPUs = 1.0 CPUs.
	s2 := HostProcessSample{
		Processes:   []HostProcessTick{{PID: 10, StartTime: 1, CPUTicks: 300}, {PID: 11, StartTime: 2, CPUTicks: 100}},
		MemoryBytes: 1536 << 20, MemoryKnown: true,
	}
	res2, base2 := ComputeInstanceHostConsumption(base1, s2, 3000, true, 8, t0.Add(5*time.Second), 30*time.Second)
	if !res2.EquivalentCPUsKnown || res2.EquivalentCPUs != 1.0 {
		t.Fatalf("second sample = %+v", res2)
	}

	// PID reuse (StartTime changed) discards the CPU delta.
	reused := s2
	reused.Processes = []HostProcessTick{{PID: 10, StartTime: 99, CPUTicks: 350}, {PID: 11, StartTime: 2, CPUTicks: 120}}
	if res, _ := ComputeInstanceHostConsumption(base2, reused, 4000, true, 8, t0.Add(10*time.Second), 30*time.Second); res.EquivalentCPUsKnown {
		t.Fatalf("reused PID kept the CPU delta: %+v", res)
	}

	// A gap longer than maxGap discards the CPU delta.
	if res, _ := ComputeInstanceHostConsumption(base2, s2, 9000, true, 8, t0.Add(time.Minute), 30*time.Second); res.EquivalentCPUsKnown {
		t.Fatalf("long gap kept the CPU delta: %+v", res)
	}
}

func TestMonitorStateHostProcessesConcurrent(_ *testing.T) {
	state := NewMonitorState()
	state.SetHostEnabled(true)
	hostGen, _ := state.HostTarget()
	win := lima.Instance{Name: "win", State: lima.StateRunning, Resources: lima.Resources{CPUs: ptr(4), Memory: ptr(int64(4 << 30))}}
	sample := HostProcessSample{Processes: []HostProcessTick{{PID: 50, StartTime: 5, CPUTicks: 300}}, MemoryBytes: 1 << 30, MemoryKnown: true}
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup
	for idx := range uint64(3) {
		wg.Add(1)
		go func(idx uint64) {
			defer wg.Done()
			ts := t0.Add(time.Duration(idx+2) * 5 * time.Second) //nolint:gosec // idx is in 0..2
			state.RecordHostProcesses(hostGen, []string{"win"}, map[string]HostProcessSample{"win": sample}, 3000+idx*1000, true, 4, ts)
			_, _ = state.InstanceUsage(win)
		}(idx)
	}
	wg.Wait()
}

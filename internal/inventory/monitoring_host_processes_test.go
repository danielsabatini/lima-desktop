package inventory

import (
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func TestComputeInstanceHostConsumptionAccuracyAndBaselines(t *testing.T) {
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	// Unsupported driver/platform -> Unavailable.
	unavail, _, gap := ComputeInstanceHostConsumption(
		hostProcBaseline{}, HostProcessSample{Supported: false, Limitation: "unsupported"},
		1000, true, 8, t0, 30*time.Second,
	)
	if unavail.Accuracy != AccuracyUnavailable || unavail.MemoryKnown || unavail.CPUPercent.Known || !gap {
		t.Fatalf("unsupported = %+v, gap=%t", unavail, gap)
	}

	// First valid PSS sample -> Exact memory, CPU Not available until 2nd sample.
	s1 := HostProcessSample{
		Supported: true, FoundAny: true, Complete: true,
		Processes:    []HostProcessTick{{PID: 10, StartTime: 1, CPUTicks: 100}, {PID: 11, StartTime: 2, CPUTicks: 50}},
		MemoryBytes:  1 << 30,
		MemoryMethod: HostMemPSS,
	}
	res1, base1, gap1 := ComputeInstanceHostConsumption(hostProcBaseline{}, s1, 1000, true, 8, t0, 30*time.Second)
	if res1.Accuracy != AccuracyExact || !res1.MemoryKnown || res1.MemoryBytes != 1<<30 || res1.CPUPercent.Known || !gap1 {
		t.Fatalf("first sample = %+v, gap=%t", res1, gap1)
	}

	// Second sample: proc delta = 250, host delta = 2000 -> 12.5% of 8 CPUs = 1.0 CPUs.
	s2 := HostProcessSample{
		Supported: true, FoundAny: true, Complete: true,
		Processes:    []HostProcessTick{{PID: 10, StartTime: 1, CPUTicks: 300}, {PID: 11, StartTime: 2, CPUTicks: 100}},
		MemoryBytes:  1536 << 20,
		MemoryMethod: HostMemPSS,
	}
	res2, base2, gap2 := ComputeInstanceHostConsumption(base1, s2, 3000, true, 8, t0.Add(5*time.Second), 30*time.Second)
	if res2.Accuracy != AccuracyExact || !res2.CPUPercent.Known || res2.CPUPercent.Value != 12.5 || res2.EquivalentCPUs != 1.0 || gap2 {
		t.Fatalf("second sample = %+v, gap=%t", res2, gap2)
	}

	// PID reuse (StartTime changed) discards CPU delta and sets gap=true.
	reused := s2
	reused.Processes = []HostProcessTick{{PID: 10, StartTime: 99, CPUTicks: 350}, {PID: 11, StartTime: 2, CPUTicks: 120}}
	resReuse, _, gapReuse := ComputeInstanceHostConsumption(base2, reused, 4000, true, 8, t0.Add(10*time.Second), 30*time.Second)
	if resReuse.CPUPercent.Known || !gapReuse {
		t.Fatalf("reused PID should discard CPU delta: %+v gap=%t", resReuse, gapReuse)
	}

	// RSS fallback -> Estimated; incomplete tree -> Partial.
	rssSample := s2
	rssSample.MemoryMethod = HostMemRSS
	resRSS, _, _ := ComputeInstanceHostConsumption(base2, rssSample, 4000, true, 8, t0.Add(10*time.Second), 30*time.Second)
	if resRSS.Accuracy != AccuracyEstimated {
		t.Errorf("RSS accuracy = %v, want Estimated", resRSS.Accuracy)
	}
	partialSample := s2
	partialSample.Complete = false
	resPartial, _, _ := ComputeInstanceHostConsumption(base2, partialSample, 4000, true, 8, t0.Add(10*time.Second), 30*time.Second)
	if resPartial.Accuracy != AccuracyPartial {
		t.Errorf("incomplete accuracy = %v, want Partial", resPartial.Accuracy)
	}
}

func TestBuildAggregatedInstanceConsumption(t *testing.T) {
	// Zero running instances.
	empty := BuildAggregatedInstanceConsumption(nil, nil)
	if empty.Accuracy != AccuracyExact || empty.RunningCount != 0 || !empty.MemoryKnown || empty.MemoryBytes != 0 {
		t.Fatalf("zero running = %+v", empty)
	}

	// Mixed exact + unavailable -> Partial, never sums missing as complete.
	mixed := BuildAggregatedInstanceConsumption(
		[]string{"web", "db"},
		map[string]InstanceHostConsumption{
			"web": {
				CPUPercent: MetricPercent{Value: 25, Known: true}, EquivalentCPUs: 2, EquivalentCPUsKnown: true,
				MemoryBytes: 2 << 30, MemoryKnown: true, Accuracy: AccuracyExact,
			},
			"db": {Accuracy: AccuracyUnavailable, Limitation: "missing PID"},
		},
	)
	if mixed.Accuracy != AccuracyPartial || mixed.RunningCount != 2 || mixed.MeasuredCount != 1 ||
		mixed.MemoryBytes != 2<<30 || !mixed.CPUPercent.Known || mixed.CPUPercent.Value != 25 {
		t.Fatalf("mixed = %+v", mixed)
	}
}

func TestMonitorStateHostConsumptionLifecycleAndCharts(t *testing.T) {
	state := NewMonitorState()
	state.SetInstanceEnabled(true)
	win := lima.Instance{Name: "win", State: lima.StateRunning, OS: "Windows", VMType: "qemu", Dir: "/home/u/.lima/win"}
	state.SelectInstance(&win, false)

	// Non-Linux running guest must NOT query guest internals, but MUST want host process metrics.
	name, _, gen, wantGuest, _ := state.InstanceTarget()
	hName, _, vmType, hGen, wantProcs := state.InstanceHostTarget()
	if name != "win" || hName != "win" || vmType != "qemu" || wantGuest || !wantProcs || hGen != gen {
		t.Fatalf("win target = (%q, %q, guest=%t, procs=%t)", name, vmType, wantGuest, wantProcs)
	}

	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s1 := HostProcessSample{
		Supported: true, FoundAny: true, Complete: true,
		Processes: []HostProcessTick{{PID: 50, StartTime: 5, CPUTicks: 100}}, MemoryBytes: 4 << 30, MemoryMethod: HostMemPSS,
	}
	s2 := HostProcessSample{
		Supported: true, FoundAny: true, Complete: true,
		Processes: []HostProcessTick{{PID: 50, StartTime: 5, CPUTicks: 300}}, MemoryBytes: 4 << 30, MemoryMethod: HostMemPSS,
	}
	s3 := HostProcessSample{
		Supported: true, FoundAny: true, Complete: true,
		Processes: []HostProcessTick{{PID: 50, StartTime: 5, CPUTicks: 500}}, MemoryBytes: 4 << 30, MemoryMethod: HostMemPSS,
	}
	state.RecordInstanceHostProcesses("win", gen, s1, 1000, true, 4, t0)
	state.RecordInstanceHostProcesses("win", gen, s2, 2000, true, 4, t0.Add(5*time.Second))
	state.RecordInstanceHostProcesses("win", gen, s3, 3000, true, 4, t0.Add(10*time.Second))

	snap := state.InstanceSnapshot()
	if snap.HostConsumption.Accuracy != AccuracyExact || !snap.HostConsumption.CPUPercent.Known || snap.HostConsumption.CPUPercent.Value != 20 {
		t.Fatalf("win HostConsumption = %+v", snap.HostConsumption)
	}
	cpuHist := state.HistorySnapshot("win", ChartInstanceHostCPU, t0.Add(11*time.Second))
	memHist := state.HistorySnapshot("win", ChartInstanceHostMemory, t0.Add(11*time.Second))
	if len(cpuHist.Points) != 2 || len(memHist.Points) != 3 {
		t.Fatalf("host history points = cpu:%d mem:%d", len(cpuHist.Points), len(memHist.Points))
	}

	// Host monitoring aggregation under -race.
	state.SetHostEnabled(true)
	hostGen, _ := state.HostTarget()
	var wg sync.WaitGroup
	for idx := range uint64(3) {
		wg.Add(1)
		go func(idx uint64) {
			defer wg.Done()
			ts := t0.Add(time.Duration(idx+2) * 5 * time.Second) //nolint:gosec // idx is in 0..2
			state.RecordHostProcesses(hostGen, []string{"win"}, map[string]HostProcessSample{"win": s2}, 3000+idx*1000, true, 4, ts)
			_ = state.AggregatedConsumption()
		}(idx)
	}
	wg.Wait()
}

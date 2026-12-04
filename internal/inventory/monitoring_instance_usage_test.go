package inventory

import (
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func usageResources(cpus int, memory, disk int64) lima.Resources {
	return lima.Resources{CPUs: ptr(cpus), Memory: ptr(memory), Disk: ptr(disk)}
}

func TestComputeInstanceUsage(t *testing.T) {
	resources := usageResources(4, 8<<30, 100<<30)
	consumption := InstanceHostConsumption{
		EquivalentCPUs: 1, EquivalentCPUsKnown: true,
		MemoryBytes: 2 << 30, MemoryKnown: true,
	}
	got := ComputeInstanceUsage(resources, consumption, 30<<30, true)
	want := InstanceUsage{
		CPU:     MetricPercent{Value: 25, Known: true},
		Memory:  MetricPercent{Value: 25, Known: true},
		Storage: MetricPercent{Value: 30, Known: true},
	}
	if got != want {
		t.Errorf("usage = %+v, want %+v", got, want)
	}

	// Overhead above the configuration is limited to 100%.
	over := ComputeInstanceUsage(resources, InstanceHostConsumption{
		EquivalentCPUs: 5, EquivalentCPUsKnown: true, MemoryBytes: 9 << 30, MemoryKnown: true,
	}, 200<<30, true)
	if over.CPU.Value != 100 || over.Memory.Value != 100 || over.Storage.Value != 100 {
		t.Errorf("over = %+v, want all limited to 100", over)
	}

	// Unknown measurements or configuration stay unknown.
	if unknown := ComputeInstanceUsage(resources, InstanceHostConsumption{}, 0, false); unknown != (InstanceUsage{}) {
		t.Errorf("unknown measurements = %+v", unknown)
	}
	if unknown := ComputeInstanceUsage(lima.Resources{}, consumption, 1, true); unknown != (InstanceUsage{}) {
		t.Errorf("unknown configuration = %+v", unknown)
	}
	if zero := ComputeInstanceUsage(usageResources(0, 0, 0), consumption, 1, true); zero != (InstanceUsage{}) {
		t.Errorf("zero configuration = %+v", zero)
	}
}

func TestMonitorStateInstanceUsage(t *testing.T) {
	state := NewMonitorState()
	web := lima.Instance{Name: "web", State: lima.StateRunning, Resources: usageResources(8, 4<<30, 64<<30)}
	db := lima.Instance{Name: "db", State: lima.StateStopped, Resources: usageResources(2, 2<<30, 20<<30)}
	if _, ok := state.InstanceUsage(web); ok {
		t.Fatal("usage available while host monitoring is disabled")
	}

	state.SetHostEnabled(true)
	gen, _ := state.HostTarget()
	t0 := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC)
	sample := func(ticks uint64) map[string]HostProcessSample {
		return map[string]HostProcessSample{"web": {
			Supported: true, FoundAny: true, Complete: true,
			Processes:   []HostProcessTick{{PID: 100, StartTime: 1, CPUTicks: ticks}},
			MemoryBytes: 1 << 30, MemoryMethod: HostMemPSS,
		}}
	}
	state.RecordHostProcesses(gen, []string{"web"}, sample(0), 0, true, 8, t0)
	state.RecordInstanceDiskUsage(gen, map[string]uint64{"web": 16 << 30})

	// 1st sample: memory and storage known, CPU waits for a second sample.
	usage, ok := state.InstanceUsage(web)
	if !ok || usage.CPU.Known || usage.Memory.Value != 25 || usage.Storage.Value != 25 {
		t.Fatalf("1st usage = %+v (%t)", usage, ok)
	}

	// 2nd sample: 400 of 800 host ticks over 8 CPUs = 4 CPUs = 50% of 8 vCPUs.
	state.RecordHostProcesses(gen, []string{"web"}, sample(400), 800, true, 8, t0.Add(5*time.Second))
	if usage, _ = state.InstanceUsage(web); !usage.CPU.Known || usage.CPU.Value != 50 {
		t.Errorf("2nd CPU = %+v, want 50%%", usage.CPU)
	}

	// Stopped instances have no usage; a stale generation is ignored.
	if stopped, ok := state.InstanceUsage(db); !ok || stopped != (InstanceUsage{}) {
		t.Errorf("stopped usage = %+v (%t)", stopped, ok)
	}
	state.RecordInstanceDiskUsage(gen+1, map[string]uint64{"web": 64 << 30})
	if usage, _ = state.InstanceUsage(web); usage.Storage.Value != 25 {
		t.Errorf("stale generation changed storage to %v", usage.Storage.Value)
	}

	// Disabling discards the measurements.
	state.SetHostEnabled(false)
	state.SetHostEnabled(true)
	if usage, ok = state.InstanceUsage(web); !ok || usage != (InstanceUsage{}) {
		t.Errorf("usage after re-enable = %+v (%t)", usage, ok)
	}
}

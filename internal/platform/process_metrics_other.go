//go:build !linux

package platform

import "runtime"

// ReadHostProcessesSample returns Unsupported for all targets on non-Linux
// platforms until platform-specific process attribution is validated.
func ReadHostProcessesSample(_ string, targets []ProcessTarget) HostProcessSnapshot {
	snap := HostProcessSnapshot{
		LogicalCPUs: runtime.NumCPU(),
		Instances:   make(map[string]InstanceProcessSample, len(targets)),
	}
	for _, target := range targets {
		snap.Instances[target.Name] = InstanceProcessSample{
			Supported:  false,
			Limitation: "Instance host process attribution is currently supported on Linux only.",
		}
	}
	return snap
}

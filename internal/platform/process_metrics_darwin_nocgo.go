//go:build darwin && !cgo

package platform

import "runtime"

// ReadHostProcessesSample without cgo cannot read the CPU time or the memory of
// a process, so nothing is attributed to an instance. See ReadHostSample.
func ReadHostProcessesSample(_ string, targets []ProcessTarget) HostProcessSnapshot {
	snap := HostProcessSnapshot{
		LogicalCPUs: runtime.NumCPU(),
		Instances:   make(map[string]InstanceProcessSample, len(targets)),
	}
	for _, target := range targets {
		snap.Instances[target.Name] = InstanceProcessSample{}
	}
	return snap
}

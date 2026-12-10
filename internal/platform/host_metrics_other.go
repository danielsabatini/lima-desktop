//go:build !linux && !darwin

package platform

import "runtime"

// ReadHostSample returns LogicalCPUs and marks platform-specific host metrics as
// unknown on non-Linux systems until implemented and validated per platform.
func ReadHostSample(string) HostSample {
	return HostSample{LogicalCPUs: runtime.NumCPU()}
}

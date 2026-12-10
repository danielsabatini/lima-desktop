//go:build darwin && !cgo

package platform

import "runtime"

// ReadHostSample without cgo cannot call Mach or IOKit, so the CPU, the memory
// and the counters stay unknown; the file system is read with plain system
// calls. The application is built with cgo, which Fyne requires, so this only
// serves builds that never run, such as the portable vet of the quality gate.
func ReadHostSample(limaDir string) HostSample {
	sample := HostSample{LogicalCPUs: runtime.NumCPU()}
	sample.Storage, sample.StorageKnown = readFilesystemUsage(limaDir)
	return sample
}

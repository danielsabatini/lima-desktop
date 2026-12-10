//go:build darwin

package platform

import "testing"

func TestHostMemoryDarwin(t *testing.T) {
	memory, ok := HostMemory()
	if !ok || memory < 1<<28 {
		t.Fatalf("HostMemory() = (%d, %t)", memory, ok)
	}
	// Memory is sold in whole mebibytes, so a value that is not a multiple of
	// 1 MiB means the number was read or converted wrongly.
	if memory%(1<<20) != 0 {
		t.Errorf("HostMemory() = %d is not a multiple of 1 MiB", memory)
	}
}

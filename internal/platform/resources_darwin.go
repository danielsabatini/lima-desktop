//go:build darwin

package platform

import "golang.org/x/sys/unix"

// HostMemory returns the memory of the computer in bytes. ok is false if it is
// unknown.
func HostMemory() (total uint64, ok bool) {
	memory, err := unix.SysctlUint64("hw.memsize")
	return memory, err == nil && memory > 0
}

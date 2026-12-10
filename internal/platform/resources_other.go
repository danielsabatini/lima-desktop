//go:build !linux && !darwin

package platform

// HostMemory is not implemented on this system, so the memory is unknown and no
// limit is imposed.
func HostMemory() (total uint64, ok bool) {
	return 0, false
}

// FreeSpace is not implemented on this system, so the space is unknown.
func FreeSpace(string) (free uint64, ok bool) {
	return 0, false
}

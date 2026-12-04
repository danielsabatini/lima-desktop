//go:build !unix

package platform

// AllocatedDirSize is not implemented on this platform.
func AllocatedDirSize(string) (uint64, bool) {
	return 0, false
}

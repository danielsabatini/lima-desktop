//go:build !darwin

package platform

// LimaInstallDirs returns no directory on systems where the PATH of the
// session is enough to find limactl.
func LimaInstallDirs() []string {
	return nil
}

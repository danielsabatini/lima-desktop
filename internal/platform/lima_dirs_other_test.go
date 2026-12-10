//go:build !darwin

package platform

import "testing"

func TestLimaInstallDirsOtherSystems(t *testing.T) {
	// Linux keeps searching only PATH (FR-018): no extra directories.
	if got := LimaInstallDirs(); len(got) != 0 {
		t.Errorf("LimaInstallDirs() = %v, want none", got)
	}
}

//go:build darwin

package platform

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestLimaInstallDirsDarwin(t *testing.T) {
	got := limaInstallDirs("/Users/ana")
	want := []string{
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/opt/local/bin",
		"/Users/ana/.nix-profile/bin",
		"/run/current-system/sw/bin",
	}
	if !slices.Equal(got, want) {
		t.Errorf("limaInstallDirs() = %v, want %v", got, want)
	}
	for _, dir := range got {
		if !filepath.IsAbs(dir) {
			t.Errorf("directory %q is not absolute", dir)
		}
	}
}

func TestLimaInstallDirsWithoutHome(t *testing.T) {
	got := limaInstallDirs("")
	if slices.Contains(got, ".nix-profile/bin") || len(got) != 4 {
		t.Errorf("limaInstallDirs(\"\") = %v, want only the 4 directories that do not depend on the home", got)
	}
	for _, dir := range got {
		if !filepath.IsAbs(dir) {
			t.Errorf("directory %q is not absolute", dir)
		}
	}
}

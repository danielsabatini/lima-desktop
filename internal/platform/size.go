package platform

import (
	"io/fs"
	"path/filepath"
)

// DirSize returns the size in bytes of the regular files under dir. Symbolic
// links are not followed and nothing is changed. ok is false if dir is not
// absolute or cannot be read.
func DirSize(dir string) (size uint64, ok bool) {
	if !filepath.IsAbs(dir) {
		return 0, false
	}
	err := filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += uint64(max(info.Size(), 0))
		return nil
	})
	return size, err == nil
}

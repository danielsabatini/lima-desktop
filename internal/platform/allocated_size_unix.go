//go:build unix

package platform

import (
	"io/fs"
	"path/filepath"
	"syscall"
)

type fileID struct {
	dev uint64
	ino uint64
}

// AllocatedDirSize returns the real disk space in bytes allocated to regular
// files under dir (st_blocks * 512), avoiding overestimation on thin/sparse
// disk images. Symbolic links are not followed and hardlinks are counted once.
func AllocatedDirSize(dir string) (uint64, bool) {
	if !filepath.IsAbs(dir) {
		return 0, false
	}
	var size uint64
	seen := map[fileID]struct{}{}
	err := filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			if raw := info.Size(); raw > 0 {
				size += uint64(raw)
			}
			return nil
		}
		id := fileID{dev: uint64(stat.Dev), ino: stat.Ino}
		if _, duplicate := seen[id]; duplicate {
			return nil
		}
		seen[id] = struct{}{}
		if stat.Blocks > 0 {
			size += uint64(stat.Blocks) * 512
		}
		return nil
	})
	if err != nil {
		return 0, false
	}
	return size, true
}

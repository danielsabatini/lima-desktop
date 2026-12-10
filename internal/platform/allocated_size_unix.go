//go:build unix

package platform

import (
	"io/fs"
	"path/filepath"
	"syscall"
)

// fileID identifies a file on the computer. The device number is kept as it
// comes from the system: its integer type differs between Unix systems (int32
// on macOS, uint64 on Linux), and storing it as any avoids a lossy conversion.
// The dynamic type is the same for every file of a system, so keys compare as
// expected.
type fileID struct {
	dev any
	ino uint64
}

// fileIdentity returns the identity used to count hardlinks only once.
func fileIdentity(stat *syscall.Stat_t) fileID {
	return fileID{dev: stat.Dev, ino: stat.Ino}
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
		id := fileIdentity(stat)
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

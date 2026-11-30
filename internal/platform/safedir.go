package platform

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrUnsafeDir reports a directory that must not hold private application files,
// such as the log file or the single instance socket.
var ErrUnsafeDir = errors.New("unsafe directory")

// makeDir creates path, and any missing parent, and returns information about
// path itself. It uses Lstat so that a symbolic link is reported as a link
// instead of being silently followed.
func makeDir(path string) (fs.FileInfo, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("%w: %q is not an absolute path", ErrUnsafeDir, path)
	}

	mkdirErr := os.MkdirAll(path, 0o700)

	info, err := os.Lstat(path)
	if err != nil {
		// The creation failure explains the problem better than the Lstat failure.
		return nil, fmt.Errorf("create private directory: %w", errors.Join(mkdirErr, err))
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: %q is a symbolic link", ErrUnsafeDir, path)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: %q is not a directory", ErrUnsafeDir, path)
	}
	if mkdirErr != nil {
		return nil, fmt.Errorf("create private directory: %w", mkdirErr)
	}
	return info, nil
}

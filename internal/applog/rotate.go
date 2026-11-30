package applog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

var errClosed = errors.New("log file is closed")

// rotatingFile is an io.Writer that keeps a log file below a maximum size. When
// the next record does not fit, the file is renamed to "name.1", older files
// move up and the oldest one is discarded. It is safe for concurrent use.
type rotatingFile struct {
	path    string
	maxSize int64
	backups int

	// mu protects the fields below.
	mu   sync.Mutex
	file *os.File
	size int64
}

func openRotatingFile(path string, maxSize int64, backups int) (*rotatingFile, error) {
	rotating := &rotatingFile{path: filepath.Clean(path), maxSize: maxSize, backups: backups}
	if err := rotating.open(); err != nil {
		return nil, err
	}
	return rotating, nil
}

// open opens the current file for appending, readable only by its owner.
func (r *rotatingFile) open() error {
	info, err := os.Lstat(r.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("inspect log file: %w", err)
	case !info.Mode().IsRegular():
		return fmt.Errorf("log file %q is not a regular file", r.path)
	}

	file, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	// An existing file keeps its permissions, so they are enforced here.
	if err := file.Chmod(0o600); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		return errors.Join(fmt.Errorf("protect log file: %w", err), file.Close())
	}
	size := int64(0)
	if info != nil {
		size = info.Size()
	}
	r.file, r.size = file, size
	return nil
}

// Write appends one record. A record larger than the maximum size is truncated.
func (r *rotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.file == nil {
		return 0, errClosed
	}
	record := p[:min(int64(len(p)), r.maxSize)]
	if r.size > 0 && r.size+int64(len(record)) > r.maxSize {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := r.file.Write(record)
	r.size += int64(n)
	if err != nil {
		return n, fmt.Errorf("write log file: %w", err)
	}
	// The whole input is reported as consumed, as io.Writer requires.
	return len(p), nil
}

// rotate must be called with mu locked.
func (r *rotatingFile) rotate() error {
	err := r.file.Close()
	r.file = nil
	if err != nil {
		return fmt.Errorf("close log file: %w", err)
	}
	// Rename from the oldest to the newest; os.Rename replaces the destination.
	for i := r.backups; i > 0; i-- {
		from := r.backupName(i - 1)
		if err := os.Rename(from, r.backupName(i)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("rotate log file: %w", err)
		}
	}
	return r.open()
}

// backupName returns the current file for 0 and "path.N" for older files.
func (r *rotatingFile) backupName(n int) string {
	if n == 0 {
		return r.path
	}
	return r.path + "." + strconv.Itoa(n)
}

// Close closes the file. Closing twice is not an error.
func (r *rotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	if err != nil {
		return fmt.Errorf("close log file: %w", err)
	}
	return nil
}

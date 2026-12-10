//go:build unix

package platform

import (
	"syscall"
	"testing"
)

func TestFileIdentity(t *testing.T) {
	// The device number has a different integer type on each Unix system
	// (int32 on macOS, uint64 on Linux). Untyped constants fit every type, so
	// the test needs no conversion.
	deviceSeven := &syscall.Stat_t{Dev: 7, Ino: 42}
	sameFile := &syscall.Stat_t{Dev: 7, Ino: 42}
	otherDevice := &syscall.Stat_t{Dev: 8, Ino: 42}
	otherInode := &syscall.Stat_t{Dev: 7, Ino: 43}

	if fileIdentity(deviceSeven) != fileIdentity(sameFile) {
		t.Error("the same device and inode must give the same identity")
	}
	if fileIdentity(deviceSeven) == fileIdentity(otherDevice) {
		t.Error("the same inode on another device must give another identity")
	}
	if fileIdentity(deviceSeven) == fileIdentity(otherInode) {
		t.Error("another inode on the same device must give another identity")
	}
}

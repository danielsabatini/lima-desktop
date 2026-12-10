//go:build linux || darwin

package platform

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

const (
	maxPIDFileBytes  = 64
	maxBootFileBytes = 128
)

// safeVMTypeName keeps the driver name, which comes from Lima, from building an
// unexpected file name.
var safeVMTypeName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)

// sampleTargetProcesses finds the processes of an instance from the PID files
// that Lima keeps in its directory, and measures them with measure, which is
// what differs between systems. The files are trusted only if the directory
// belongs to the user and was written in the current boot.
func sampleTargetProcesses(
	target ProcessTarget,
	bootID string,
	hasBootID bool,
	measure func(roots []int) InstanceProcessSample,
) InstanceProcessSample {
	if !isSafeOwnerDir(target.Dir) {
		return InstanceProcessSample{}
	}
	// PID files written before the current boot may name unrelated processes.
	if hasBootID && bootSessionMismatch(target.Dir, bootID) {
		return InstanceProcessSample{}
	}
	pids, anyFile := readValidatedPIDFiles(target.Dir, target.VMType)
	if !anyFile {
		return InstanceProcessSample{}
	}
	return measure(pids)
}

func isSafeOwnerDir(dir string) bool {
	if !filepath.IsAbs(dir) {
		return false
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Getuid()
}

func bootSessionMismatch(dir, hostBootID string) bool {
	content, err := readOwnedSmallFile(dir, "boot-session.tmp", maxBootFileBytes)
	if err != nil {
		return false
	}
	session := strings.TrimSpace(string(content))
	return session != "" && session != hostBootID
}

func readValidatedPIDFiles(dir, vmType string) (pids []int, anyFound bool) {
	candidates := []string{"ha.pid"}
	if safeVMTypeName.MatchString(vmType) {
		candidates = append(candidates, vmType+".pid")
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, ".drv.pid") && !entry.IsDir() {
				candidates = append(candidates, name)
			}
		}
	}

	seen := map[int]bool{}
	for _, name := range candidates {
		raw, err := readOwnedSmallFile(dir, name, maxPIDFileBytes)
		if err != nil {
			continue
		}
		pid, convErr := strconv.Atoi(strings.TrimSpace(string(raw)))
		if convErr != nil || pid <= 1 {
			continue
		}
		anyFound = true
		if !seen[pid] {
			seen[pid] = true
			pids = append(pids, pid)
		}
	}
	return pids, anyFound
}

func readOwnedSmallFile(dir, name string, limit int64) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, os.ErrInvalid
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Getuid() {
		return nil, os.ErrPermission
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, limit))
}

package platform

import (
	"bytes"
	"os"
	"strconv"
)

// HostMemory returns the memory of the computer in bytes. ok is false if it is
// unknown.
func HostMemory() (total uint64, ok bool) {
	content, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	return parseMemTotal(content)
}

// parseMemTotal reads the "MemTotal" line of /proc/meminfo, given in KiB.
func parseMemTotal(content []byte) (uint64, bool) {
	for line := range bytes.Lines(content) {
		fields := bytes.Fields(line)
		if len(fields) < 2 || string(fields[0]) != "MemTotal:" {
			continue
		}
		kibibytes, err := strconv.ParseUint(string(fields[1]), 10, 54)
		return kibibytes * 1024, err == nil && kibibytes > 0
	}
	return 0, false
}

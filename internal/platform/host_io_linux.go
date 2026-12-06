//go:build linux

package platform

import (
	"os"
	"path/filepath"
)

// readHostIO reads disk and network counters of physical devices. Virtual
// devices live under /sys/devices/virtual and have no device entry.
func readHostIO(sample *HostSample) {
	sample.IOSupported = true
	if content, err := os.ReadFile("/proc/diskstats"); err == nil {
		sample.Disks = parseHostDiskStats(content, sysfsHasDevice("/sys/block"))
		sample.DisksKnown = len(sample.Disks) > 0
	}
	if content, err := os.ReadFile("/proc/net/dev"); err == nil {
		sample.Networks = parseHostNetDev(content, sysfsHasDevice("/sys/class/net"))
		sample.NetworksKnown = len(sample.Networks) > 0
	}
}

// sysfsHasDevice reports whether dir/<name>/device exists for a safe name.
func sysfsHasDevice(dir string) func(string) bool {
	return func(name string) bool {
		if !hostDeviceName.MatchString(name) {
			return false
		}
		_, err := os.Stat(filepath.Join(dir, name, "device"))
		return err == nil
	}
}

package main

import (
	"maps"
	"testing"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/platform"
)

func TestHostIOCountersConversion(t *testing.T) {
	disks := hostDiskCounters(map[string]platform.HostDiskCounters{"nvme0n1": {ReadBytes: 1, WriteBytes: 2}})
	if want := map[string]inventory.DiskCounters{"nvme0n1": {ReadBytes: 1, WriteBytes: 2}}; !maps.Equal(disks, want) {
		t.Errorf("disks = %+v, want %+v", disks, want)
	}
	networks := hostNetCounters(map[string]platform.HostNetCounters{"enp4s0": {RXBytes: 3, TXBytes: 4}})
	if want := map[string]inventory.NetCounters{"enp4s0": {RXBytes: 3, TXBytes: 4}}; !maps.Equal(networks, want) {
		t.Errorf("networks = %+v, want %+v", networks, want)
	}
	if len(hostDiskCounters(nil)) != 0 || len(hostNetCounters(nil)) != 0 {
		t.Error("nil counters did not convert to empty maps")
	}
}

// A terminal request may only run this program or Lima: the request is a file,
// and the internal mode must not become a way to run anything else.
func TestTerminalProgramAllowed(t *testing.T) {
	const self = "/Applications/Lima Desktop.app/Contents/MacOS/lima-desktop"
	allowed := terminalProgramAllowed(self, "/opt/tools/limactl-custom")

	for program, want := range map[string]bool{
		self:                               true,
		"/opt/homebrew/bin/limactl":        true,
		"/usr/local/bin/limactl":           true,
		"/opt/tools/limactl-custom":        true, // the one LIMACTL or the search found
		"/bin/sh":                          false,
		"/usr/bin/open":                    false,
		"/opt/homebrew/bin/limactl2":       false,
		"/opt/homebrew/bin/limactl/../sh":  false,
		"/opt/homebrew/bin/../bin/limactl": false, // not in its clean form
		"/tmp/lima-desktop":                false,
		"limactl":                          false, // not an absolute path
		"":                                 false,
		self + " --terminal-request extra": false,
	} {
		if got := allowed(program); got != want {
			t.Errorf("allowed(%q) = %t, want %t", program, got, want)
		}
	}
}

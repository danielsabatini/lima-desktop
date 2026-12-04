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

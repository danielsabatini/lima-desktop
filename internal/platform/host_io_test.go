package platform

import (
	"maps"
	"testing"
)

const sampleDiskStats = `   7       0 loop0 11 0 28 1 0 0 0 0 0 2 1 0 0 0 0 0 0
 259       0 nvme0n1 100 0 2048 5 0 0 4096 9 0 10 14 0 0 0 0 0 0
 259       1 nvme0n1p1 50 0 1024 2 0 0 2048 4 0 5 6 0 0 0 0 0 0
 252       0 zram0 9 0 72 0 9 0 72 0 0 0 0 0 0 0 0 0 0
 253       0 dm-0 70 0 900 1 0 0 900 1 0 1 1 0 0 0 0 0 0
   8       0 sda 10 0 notanumber 0 0 0 8 0 0 0 0 0 0 0 0 0 0
   8      16 sdb 1 0 8 0
`

const sampleNetDev = `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 8582686129  694450    0    0    0     0          0         0 8582686129  694450    0    0    0     0       0          0
enp4s0:2445825869 2589117    0    0    0     0          0    135886 2333798856 2020489    0    0    0     0       0          0
docker0: 500 5 0 0 0 0 0 0 600 6 0 0 0 0 0 0
virbr0: 700 7 0 0 0 0 0 0 800 8 0 0 0 0 0 0
wlp2s0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
tun0: 10 1 0 0 0 0 0 0 20 2 0 0 0 0 0 0
bad name: 1 1 0 0 0 0 0 0 1 1 0 0 0 0 0 0
eth1: 1 2 3
`

func allPhysical(string) bool { return true }

// inSysBlock simulates /sys/block entries with a device link: whole disks
// only, never partitions.
func inSysBlock(name string) bool {
	switch name {
	case "nvme0n1", "loop0", "zram0", "dm-0", "sda", "sdb":
		return true
	}
	return false
}

func TestParseHostDiskStats(t *testing.T) {
	got := parseHostDiskStats([]byte(sampleDiskStats), inSysBlock)
	want := map[string]HostDiskCounters{"nvme0n1": {ReadBytes: 2048 * 512, WriteBytes: 4096 * 512}}
	if !maps.Equal(got, want) {
		t.Errorf("disks = %+v, want %+v (partitions, virtual, stacked and malformed lines excluded)", got, want)
	}

	none := parseHostDiskStats([]byte(sampleDiskStats), func(string) bool { return false })
	if len(none) != 0 {
		t.Errorf("disks without physical devices = %+v, want empty", none)
	}
	if empty := parseHostDiskStats(nil, inSysBlock); len(empty) != 0 {
		t.Errorf("disks from empty content = %+v", empty)
	}
}

func TestParseHostNetDev(t *testing.T) {
	got := parseHostNetDev([]byte(sampleNetDev), allPhysical)
	want := map[string]HostNetCounters{
		"enp4s0": {RXBytes: 2445825869, TXBytes: 2333798856},
		"wlp2s0": {RXBytes: 1000, TXBytes: 2000},
	}
	if !maps.Equal(got, want) {
		t.Errorf("networks = %+v, want %+v (loopback, bridges, containers, tunnels and malformed lines excluded)", got, want)
	}

	onlyWired := parseHostNetDev([]byte(sampleNetDev), func(name string) bool { return name == "enp4s0" })
	if len(onlyWired) != 1 {
		t.Errorf("networks with physical filter = %+v, want only enp4s0", onlyWired)
	}
}

func TestHostDeviceNameFilters(t *testing.T) {
	for _, name := range []string{"loop3", "ram0", "zram0", "sr0", "fd0", "nbd1", "dm-2", "md127", "../x"} {
		if eligibleHostDisk(name) {
			t.Errorf("eligibleHostDisk(%q) = true", name)
		}
	}
	for _, name := range []string{"nvme0n1", "sda", "vdb", "mmcblk0"} {
		if !eligibleHostDisk(name) {
			t.Errorf("eligibleHostDisk(%q) = false", name)
		}
	}
	for _, name := range []string{"lo", "br0", "br-1a2b", "virbr0", "tap0", "vnet3", "tun0", "wg0", "veth12", "docker0", "podman0", "../x"} {
		if eligibleHostInterface(name) {
			t.Errorf("eligibleHostInterface(%q) = true", name)
		}
	}
	for _, name := range []string{"enp4s0", "eth0", "wlp2s0", "eno1"} {
		if !eligibleHostInterface(name) {
			t.Errorf("eligibleHostInterface(%q) = false", name)
		}
	}
}

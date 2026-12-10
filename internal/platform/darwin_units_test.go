//go:build darwin

package platform

import "testing"

// The CPU counters of macOS come in different units: the processor load counts
// ticks of 1/100 s, and the time of a process in units of the Mach clock. Both
// are brought to microseconds so that their ratio is the share of the CPU.
func TestTicksToMicros(t *testing.T) {
	for name, test := range map[string]struct {
		ticks, perSecond, want uint64
	}{
		"one second at 100 Hz": {100, 100, 1_000_000},
		"one tick":             {1, 100, 10_000},
		"zero":                 {0, 100, 0},
		"clock rate unknown":   {500, 0, 0},
		"large counter":        {1 << 40, 100, (1 << 40) * 10_000},
	} {
		if got := ticksToMicros(test.ticks, test.perSecond); got != test.want {
			t.Errorf("%s: ticksToMicros(%d, %d) = %d, want %d", name, test.ticks, test.perSecond, got, test.want)
		}
	}
}

func TestMachTimeToMicros(t *testing.T) {
	for name, test := range map[string]struct {
		units, numer, denom, want uint64
	}{
		// Intel Macs count nanoseconds: 1/1.
		"nanoseconds": {2_000_000, 1, 1, 2_000},
		// Apple Silicon counts 24 MHz ticks: 125/3 ns each.
		"apple silicon":    {24_000_000, 125, 3, 1_000_000},
		"zero":             {0, 125, 3, 0},
		"no timebase":      {1000, 0, 0, 0},
		"zero denominator": {1000, 125, 0, 0},
		// A process that ran for years must not overflow the multiplication.
		"huge counter": {1 << 62, 125, 3, (((1 << 62) / 3) * 125) / 1000},
	} {
		if got := machTimeToMicros(test.units, test.numer, test.denom); got != test.want {
			t.Errorf("%s: machTimeToMicros(%d, %d, %d) = %d, want %d", name, test.units, test.numer, test.denom, got, test.want)
		}
	}
}

// Activity Monitor shows Memory Used as App Memory + Wired + Compressed, where
// App Memory is the internal pages that are not purgeable.
func TestMemoryUsedLikeActivityMonitor(t *testing.T) {
	const page = 16384
	for name, test := range map[string]struct {
		internal, purgeable, wired, compressed uint64
		want                                   uint64
	}{
		"typical":               {500_000, 100_000, 200_000, 50_000, (400_000 + 200_000 + 50_000) * page},
		"no purgeable":          {10, 0, 5, 1, 16 * page},
		"purgeable above total": {10, 20, 5, 1, 6 * page},
		"all zero":              {0, 0, 0, 0, 0},
	} {
		got := memoryUsed(test.internal, test.purgeable, test.wired, test.compressed, page)
		if got != test.want {
			t.Errorf("%s: memoryUsed() = %d, want %d", name, got, test.want)
		}
	}
}

func TestAvailableMemory(t *testing.T) {
	for name, test := range map[string]struct{ total, used, want uint64 }{
		"normal":         {16 << 30, 10 << 30, 6 << 30},
		"used above all": {8 << 30, 9 << 30, 0},
		"nothing used":   {8 << 30, 0, 8 << 30},
	} {
		if got := availableMemory(test.total, test.used); got != test.want {
			t.Errorf("%s: availableMemory(%d, %d) = %d, want %d", name, test.total, test.used, got, test.want)
		}
	}
}

// Only the network cards count for the traffic of the computer: the other
// interfaces are tunnels, the loopback and the virtual bridges of the VMs,
// whose traffic would be counted twice.
func TestEligibleDarwinInterface(t *testing.T) {
	for name, want := range map[string]bool{
		"en0": true, "en1": true, "en12": true,
		"lo0": false, "gif0": false, "stf0": false, "utun3": false, "bridge0": false, "bridge100": false,
		"awdl0": false, "llw0": false, "anpi0": false, "ap1": false, "vmenet0": false, "enx": false, "": false, "en": false,
	} {
		if got := eligibleDarwinInterface(name); got != want {
			t.Errorf("eligibleDarwinInterface(%q) = %t, want %t", name, got, want)
		}
	}
}

// A mounted disk image has statistics like a disk but is not a device.
func TestPhysicalInterconnect(t *testing.T) {
	for name, want := range map[string]bool{
		"PCI-Express": true, "USB": true, "SATA": true, "Apple Fabric": true, "SD": true,
		"Virtual Interface": false, "": false,
	} {
		if got := physicalInterconnect(name); got != want {
			t.Errorf("physicalInterconnect(%q) = %t, want %t", name, got, want)
		}
	}
}

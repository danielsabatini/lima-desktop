//go:build darwin

package platform

import (
	"math/bits"
	"regexp"
)

// The counters of macOS come in units that differ from one another and from the
// ones of Linux. The rules that convert and filter them are kept here, apart
// from the calls to the system, so that they are tested without cgo.

// microsPerSecond is the unit the CPU time of processes and of the computer is
// expressed in, so that the ratio between them is the share of the CPU.
const microsPerSecond = 1_000_000

// ticksToMicros converts ticks of 1/perSecond s into microseconds. It returns 0
// when the rate is unknown, which the callers treat as an unknown counter.
func ticksToMicros(ticks, perSecond uint64) uint64 {
	return mulDiv(ticks, microsPerSecond, perSecond)
}

// machTimeToMicros converts a time in units of the Mach clock into
// microseconds. The ratio numer/denom, given by the system, is the number of
// nanoseconds of each unit (125/3 on Apple Silicon, 1/1 on Intel).
func machTimeToMicros(units, numer, denom uint64) uint64 {
	if denom == 0 || numer == 0 {
		return 0
	}
	// A process that runs for years has a counter that overflows a plain
	// multiplication, so the product is kept in 128 bits.
	return mulDiv(units, numer, denom*1000)
}

// mulDiv returns a*b/c without overflowing in the product, or 0 if c is 0 or
// the result does not fit in 64 bits.
func mulDiv(a, b, c uint64) uint64 {
	if c == 0 {
		return 0
	}
	high, low := bits.Mul64(a, b)
	if high >= c {
		return 0
	}
	quotient, _ := bits.Div64(high, low, c)
	return quotient
}

// memoryUsed is the memory that Activity Monitor shows as used: App Memory (the
// internal pages that are not purgeable) plus Wired Memory plus Compressed.
func memoryUsed(internalPages, purgeablePages, wiredPages, compressedPages, pageSize uint64) uint64 {
	app := uint64(0)
	if internalPages > purgeablePages {
		app = internalPages - purgeablePages
	}
	return (app + wiredPages + compressedPages) * pageSize
}

// availableMemory is what is left of the total after the memory in use.
func availableMemory(total, used uint64) uint64 {
	if used >= total {
		return 0
	}
	return total - used
}

// networkCard names the interfaces that are network cards: Wi-Fi, Ethernet and
// Thunderbolt. The others are tunnels, the loopback and the virtual bridges of
// virtual machines, whose traffic would be counted twice.
var networkCard = regexp.MustCompile(`^en[0-9]+$`)

func eligibleDarwinInterface(name string) bool {
	return networkCard.MatchString(name)
}

// physicalInterconnect tells whether the bus a storage device reports belongs
// to a real device: a mounted disk image has statistics like a disk, but its
// interconnect is a virtual interface. An unknown bus is not counted.
func physicalInterconnect(name string) bool {
	return name != "" && name != "Virtual Interface"
}

package platform

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// HostDiskCounters holds cumulative bytes read and written by one whole disk.
type HostDiskCounters struct {
	ReadBytes  uint64
	WriteBytes uint64
}

// HostNetCounters holds cumulative bytes received and transmitted by one
// network interface.
type HostNetCounters struct {
	RXBytes uint64
	TXBytes uint64
}

// diskSectorSize is the fixed unit of the sector fields of /proc/diskstats.
const diskSectorSize = 512

var hostDeviceName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$`)

// virtualDiskPrefixes name block devices without physical I/O of their own or
// whose I/O is already counted on the disk below them.
var virtualDiskPrefixes = []string{"loop", "ram", "zram", "sr", "fd", "nbd", "dm-", "md"}

// virtualInterfacePrefixes name interfaces whose traffic also crosses a
// physical interface: bridges, virtual machines, containers and tunnels.
var virtualInterfacePrefixes = []string{
	"br", "virbr", "tap", "vnet", "tun", "wg", "veth", "docker", "podman", "cni",
	"flannel", "cali", "kube", "nerdctl", "cilium", "lxcbr", "incusbr", "dummy",
	"tunl", "sit", "ip6tnl", "gre",
}

func eligibleHostDisk(name string) bool {
	return hostDeviceName.MatchString(name) && !hasAnyPrefix(name, virtualDiskPrefixes)
}

func eligibleHostInterface(name string) bool {
	return hostDeviceName.MatchString(name) && name != "lo" && !hasAnyPrefix(name, virtualInterfacePrefixes)
}

func hasAnyPrefix(name string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// parseHostDiskStats reads /proc/diskstats, keeping eligible disks for which
// physical reports a whole physical device.
func parseHostDiskStats(content []byte, physical func(string) bool) map[string]HostDiskCounters {
	out := map[string]HostDiskCounters{}
	for line := range bytes.Lines(content) {
		fields := strings.Fields(string(line))
		if len(fields) < 10 || !eligibleHostDisk(fields[2]) || !physical(fields[2]) {
			continue
		}
		read, errRead := strconv.ParseUint(fields[5], 10, 54)
		written, errWritten := strconv.ParseUint(fields[9], 10, 54)
		if errRead != nil || errWritten != nil {
			continue
		}
		out[fields[2]] = HostDiskCounters{ReadBytes: read * diskSectorSize, WriteBytes: written * diskSectorSize}
	}
	return out
}

// parseHostNetDev reads /proc/net/dev, keeping eligible interfaces for which
// physical reports a physical device.
func parseHostNetDev(content []byte, physical func(string) bool) map[string]HostNetCounters {
	out := map[string]HostNetCounters{}
	for line := range bytes.Lines(content) {
		name, rest, found := strings.Cut(string(line), ":")
		name = strings.TrimSpace(name)
		if !found || !eligibleHostInterface(name) || !physical(name) {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 9 {
			continue
		}
		rx, errRX := strconv.ParseUint(fields[0], 10, 64)
		tx, errTX := strconv.ParseUint(fields[8], 10, 64)
		if errRX != nil || errTX != nil {
			continue
		}
		out[name] = HostNetCounters{RXBytes: rx, TXBytes: tx}
	}
	return out
}

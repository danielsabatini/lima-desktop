package lima

import (
	"bytes"
	"context"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	// maxGuestMetricsBytes limits the output of the guest metrics command.
	maxGuestMetricsBytes = 128 << 10

	guestMetricsScript = "printf '===STAT===\\n'\n" +
		"grep '^cpu' /proc/stat 2>/dev/null || true\n" +
		"printf '===MEM===\\n'\n" +
		"cat /proc/meminfo 2>/dev/null || true\n" +
		"printf '===UPTIME===\\n'\n" +
		"cat /proc/uptime 2>/dev/null || true\n" +
		"printf '===ROOTFS===\\n'\n" +
		"LC_ALL=C df -P -k / 2>/dev/null || true\n" +
		"printf '===BLOCK===\\n'\n" +
		"ls -1 /sys/block 2>/dev/null || true\n" +
		"printf '===DISKSTATS===\\n'\n" +
		"cat /proc/diskstats 2>/dev/null || true\n" +
		"printf '===NETDEV===\\n'\n" +
		"cat /proc/net/dev 2>/dev/null || true"
)

var (
	wholeDiskFallback = regexp.MustCompile(`^(vd|sd|hd|xvd)[a-z]+$|^nvme[0-9]+n[0-9]+$|^mmcblk[0-9]+$`)
	safeDeviceName    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$`)
)

// GuestCPUTicks holds cumulative guest CPU ticks from /proc/stat.
type GuestCPUTicks struct {
	Total uint64
	Idle  uint64
}

// GuestMemorySample holds memory counters in bytes from /proc/meminfo.
type GuestMemorySample struct {
	Total     uint64
	Available uint64
}

// GuestStorageSample holds root filesystem size, used and available bytes.
type GuestStorageSample struct {
	Total     uint64
	Used      uint64
	Available uint64
}

// GuestDiskCounters holds cumulative read and write bytes of a block device.
type GuestDiskCounters struct {
	ReadBytes  uint64
	WriteBytes uint64
}

// GuestNetCounters holds cumulative RX and TX bytes of a network interface.
type GuestNetCounters struct {
	RXBytes uint64
	TXBytes uint64
}

// GuestMetricsSample holds a single read-only reading of a running Linux guest.
// Any individual metric may be unavailable (*Known == false) on partial reads.
type GuestMetricsSample struct {
	CPU              GuestCPUTicks
	CPUKnown         bool
	VCPUs            int
	VCPUsKnown       bool
	Memory           GuestMemorySample
	MemoryKnown      bool
	RootStorage      GuestStorageSample
	RootStorageKnown bool
	DiskIO           map[string]GuestDiskCounters
	DiskIOKnown      bool
	NetIO            map[string]GuestNetCounters
	NetIOKnown       bool
	UptimeSeconds    float64
	UptimeKnown      bool
}

// GuestMetrics reads CPU, memory, uptime, root filesystem, disk and network
// counters from a running Linux instance using a single read-only command. It
// never starts a stopped instance.
func (c Client) GuestMetrics(ctx context.Context, name string) (GuestMetricsSample, error) {
	what := "read metrics of instance " + name
	if err := ValidateName(name); err != nil {
		return GuestMetricsSample{}, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}

	output, err := c.query(ctx, what, maxGuestMetricsBytes,
		"shell", "--start=false", "--workdir=/", name, "sh", "-c", guestMetricsScript)
	if err != nil {
		return GuestMetricsSample{}, err
	}
	sample, parseErr := ParseGuestMetrics(output)
	if parseErr != nil {
		return GuestMetricsSample{}, unreadableOutput(what, parseErr)
	}
	return sample, nil
}

// ParseGuestMetrics parses the delimited output produced by guestMetricsScript.
// Partial samples succeed as long as at least one section yields valid data.
func ParseGuestMetrics(output []byte) (GuestMetricsSample, error) {
	sections := splitSections(output)
	var sample GuestMetricsSample

	if statLines, ok := sections["STAT"]; ok {
		stat := parseGuestStat(statLines)
		sample.CPU, sample.CPUKnown = stat.cpu, stat.cpuOK
		sample.VCPUs, sample.VCPUsKnown = stat.vcpus, stat.vcpusOK
	}
	if memLines, ok := sections["MEM"]; ok {
		sample.Memory, sample.MemoryKnown = parseGuestMemory(memLines)
	}
	if uptimeLines, ok := sections["UPTIME"]; ok {
		sample.UptimeSeconds, sample.UptimeKnown = parseGuestUptime(uptimeLines)
	}
	if rootLines, ok := sections["ROOTFS"]; ok {
		sample.RootStorage, sample.RootStorageKnown = parseGuestRootFS(rootLines)
	}
	if diskLines, ok := sections["DISKSTATS"]; ok {
		sample.DiskIO, sample.DiskIOKnown = parseGuestDiskStats(diskLines, sections["BLOCK"])
	}
	if netLines, ok := sections["NETDEV"]; ok {
		sample.NetIO, sample.NetIOKnown = parseGuestNetDev(netLines)
	}

	if !hasAnyGuestMetric(sample) {
		return GuestMetricsSample{}, errors.New("no valid metrics in guest output")
	}
	return sample, nil
}

func hasAnyGuestMetric(sample GuestMetricsSample) bool {
	return sample.CPUKnown || sample.VCPUsKnown || sample.MemoryKnown || sample.RootStorageKnown ||
		sample.DiskIOKnown || sample.NetIOKnown || sample.UptimeKnown
}

func splitSections(output []byte) map[string][]string {
	sections := map[string][]string{}
	current := ""
	for line := range bytes.Lines(output) {
		trimmed := strings.TrimRight(string(line), "\r\n")
		switch trimmed {
		case "===STAT===", "===MEM===", "===UPTIME===", "===ROOTFS===",
			"===BLOCK===", "===DISKSTATS===", "===NETDEV===":
			current = strings.Trim(trimmed, "=")
			if _, exists := sections[current]; !exists {
				sections[current] = nil
			}
		default:
			if current != "" {
				sections[current] = append(sections[current], trimmed)
			}
		}
	}
	return sections
}

type parsedStat struct {
	cpu     GuestCPUTicks
	cpuOK   bool
	vcpus   int
	vcpusOK bool
}

// parseGuestStat reads the aggregate "cpu" line and counts the "cpuN" lines,
// one per vCPU.
func parseGuestStat(lines []string) parsedStat {
	var out parsedStat
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "cpu" && !out.cpuOK {
			if parsed, ok := parseCPUFields(fields[1:]); ok {
				out.cpu, out.cpuOK = parsed, true
			}
			continue
		}
		if strings.HasPrefix(fields[0], "cpu") && isDigits(fields[0][3:]) {
			out.vcpus++
		}
	}
	out.vcpusOK = out.vcpus > 0
	return out
}

func parseCPUFields(fields []string) (GuestCPUTicks, bool) {
	if len(fields) < 4 {
		return GuestCPUTicks{}, false
	}
	limit := min(len(fields), 8)
	var values [8]uint64
	var total uint64
	for i := range limit {
		v, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return GuestCPUTicks{}, false
		}
		values[i] = v
		total += v
	}
	if total == 0 {
		return GuestCPUTicks{}, false
	}
	// idle (index 3) + iowait (index 4).
	idle := values[3] + values[4]
	return GuestCPUTicks{Total: total, Idle: idle}, true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseGuestMemory(lines []string) (GuestMemorySample, bool) {
	values := map[string]uint64{}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		kb, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			continue
		}
		values[key] = kb * 1024
	}
	total, hasTotal := values["MemTotal"]
	if !hasTotal || total == 0 {
		return GuestMemorySample{}, false
	}
	avail, hasAvail := values["MemAvailable"]
	if !hasAvail {
		memFree, okFree := values["MemFree"]
		if !okFree {
			return GuestMemorySample{}, false
		}
		avail = memFree + values["Buffers"] + values["Cached"]
	}
	return GuestMemorySample{Total: total, Available: avail}, true
}

func parseGuestUptime(lines []string) (float64, bool) {
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if secs, ok := parseNonNegativeFloat(fields[0]); ok {
			return secs, true
		}
	}
	return 0, false
}

func parseGuestRootFS(lines []string) (GuestStorageSample, bool) {
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[len(fields)-1] != "/" {
			continue
		}
		blocks, err1 := strconv.ParseUint(fields[len(fields)-5], 10, 54)
		used, err2 := strconv.ParseUint(fields[len(fields)-4], 10, 54)
		avail, err3 := strconv.ParseUint(fields[len(fields)-3], 10, 54)
		if err1 != nil || err2 != nil || err3 != nil || blocks == 0 {
			continue
		}
		return GuestStorageSample{
			Total:     blocks * 1024,
			Used:      used * 1024,
			Available: avail * 1024,
		}, true
	}
	return GuestStorageSample{}, false
}

func parseNonNegativeFloat(text string) (float64, bool) {
	v, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, false
	}
	return v, true
}

func parseBlockDeviceSet(blockLines []string) map[string]bool {
	set := map[string]bool{}
	for _, line := range blockLines {
		name := strings.TrimSpace(line)
		if safeDeviceName.MatchString(name) && !isVirtualOrStackedBlock(name) {
			set[name] = true
		}
	}
	return set
}

func isVirtualOrStackedBlock(name string) bool {
	for _, prefix := range []string{"loop", "ram", "zram", "sr", "fd", "dm-", "md"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func parseGuestDiskStats(lines, blockLines []string) (map[string]GuestDiskCounters, bool) {
	allowed := parseBlockDeviceSet(blockLines)
	useFallback := len(allowed) == 0
	out := map[string]GuestDiskCounters{}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		name := fields[2]
		if !eligibleBlockDevice(name, allowed, useFallback) {
			continue
		}
		readSectors, err1 := strconv.ParseUint(fields[5], 10, 54)
		writeSectors, err2 := strconv.ParseUint(fields[9], 10, 54)
		if err1 != nil || err2 != nil {
			continue
		}
		out[name] = GuestDiskCounters{
			ReadBytes:  readSectors * 512,
			WriteBytes: writeSectors * 512,
		}
	}
	return out, len(out) > 0
}

func eligibleBlockDevice(name string, allowed map[string]bool, useFallback bool) bool {
	if !safeDeviceName.MatchString(name) || isVirtualOrStackedBlock(name) {
		return false
	}
	if useFallback {
		return wholeDiskFallback.MatchString(name)
	}
	return allowed[name]
}

// isExcludedNetInterface filters out loopback, bridges, container veths and
// virtual tunnels so network aggregation avoids double counting.
func isExcludedNetInterface(name string) bool {
	if name == "lo" {
		return true
	}
	for _, prefix := range []string{
		"veth", "docker", "br-", "virbr", "cni", "podman",
		"flannel", "cali", "kube", "nerdctl", "cilium",
		"lxcbr", "incusbr", "dummy", "tunl", "sit", "ip6tnl", "gre",
	} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func parseGuestNetDev(lines []string) (map[string]GuestNetCounters, bool) {
	out := map[string]GuestNetCounters{}
	for _, line := range lines {
		name, rest, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		iface := strings.TrimSpace(name)
		if !safeDeviceName.MatchString(iface) || isExcludedNetInterface(iface) {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 9 {
			continue
		}
		rx, err1 := strconv.ParseUint(fields[0], 10, 64)
		tx, err2 := strconv.ParseUint(fields[8], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		out[iface] = GuestNetCounters{RXBytes: rx, TXBytes: tx}
	}
	return out, len(out) > 0
}

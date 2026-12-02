package inventory

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"lima-desktop/internal/lima"
)

const (
	// UnknownDisk is the free space when it cannot be measured.
	UnknownDisk = -1
	// defaultTemplate, defaultCPUs, defaultMemoryGiB and defaultDiskGiB are the
	// ones of Lima, reduced when the computer is smaller.
	defaultTemplate  = "default"
	defaultCPUs      = 4
	defaultMemoryGiB = 4
	defaultDiskGiB   = 100
)

// HostResources is what the computer has. A limit that is unknown is not imposed.
type HostResources struct {
	// CPUs and MemoryGiB are zero if unknown.
	CPUs      int
	MemoryGiB int
	// FreeDiskGiB is the space in the directory of Lima, or UnknownDisk.
	FreeDiskGiB int
}

// NewHostResources converts measurements in bytes into whole GiB.
func NewHostResources(cpus int, memory uint64, memoryKnown bool, free uint64, freeKnown bool) HostResources {
	host := HostResources{CPUs: cpus, FreeDiskGiB: UnknownDisk}
	if memoryKnown {
		host.MemoryGiB = gibibytes(memory)
	}
	if freeKnown {
		host.FreeDiskGiB = gibibytes(free)
	}
	return host
}

func gibibytes(bytes uint64) int {
	return int(min(bytes>>30, math.MaxInt32))
}

// Defaults returns the initial values of a new instance (FR-011).
func Defaults(host HostResources) lima.CreateRequest {
	request := lima.CreateRequest{
		Template: defaultTemplate, CPUs: defaultCPUs, MemoryGiB: defaultMemoryGiB, DiskGiB: defaultDiskGiB,
	}
	if host.CPUs > 0 {
		request.CPUs = min(defaultCPUs, host.CPUs)
	}
	// Half of the memory is left to the computer.
	if host.MemoryGiB > 0 {
		request.MemoryGiB = max(1, min(defaultMemoryGiB, host.MemoryGiB/2))
	}
	return request
}

// CheckName explains why a name cannot be used for a new instance, or returns ""
// if it can. An empty name is not explained, since nothing was typed yet. active
// tells whether the name has an operation in progress.
func CheckName(name string, instances []lima.Instance, active bool) string {
	switch {
	case name == "":
		return ""
	case lima.ValidateName(name) != nil:
		return "Use letters and numbers, separated by single dots, hyphens or underscores."
	case slices.ContainsFunc(instances, func(i lima.Instance) bool { return i.Name == name }):
		return "An instance named " + name + " already exists."
	case active:
		return "Another operation is in progress for this name."
	default:
		return ""
	}
}

// ParseResources reads the resources typed by the user and explains each one that
// cannot be used (FR-012). The request only holds the resources.
func ParseResources(cpus, memory, disk string, host HostResources) (lima.CreateRequest, []string) {
	var problems []string
	read := func(text string, minimum, maximum int, problem string) int {
		value, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || value < minimum || (maximum > 0 && value > maximum) {
			problems = append(problems, problem)
			return 0
		}
		return value
	}
	limit := func(name, unit string, maximum int) string {
		if maximum > 0 {
			return name + " must be a whole number" + unit + " from 1 to " + strconv.Itoa(maximum) + "."
		}
		return name + " must be a whole number" + unit + ", 1 or more."
	}

	request := lima.CreateRequest{
		CPUs:      read(cpus, 1, host.CPUs, limit("CPUs", "", host.CPUs)),
		MemoryGiB: read(memory, 1, host.MemoryGiB, limit("Memory", " of GiB", host.MemoryGiB)),
		DiskGiB: read(disk, lima.MinimumDiskGiB, lima.MaximumDiskGiB,
			"Disk must be a whole number of GiB, "+strconv.Itoa(lima.MinimumDiskGiB)+" or more."),
	}
	return request, problems
}

// DiskWarning warns about a disk that does not fit in the free space. It does not
// prevent the creation: the disk only grows as it is used (FR-013).
func DiskWarning(diskGiB int, host HostResources) string {
	if host.FreeDiskGiB == UnknownDisk || diskGiB <= host.FreeDiskGiB {
		return ""
	}
	return "The disk is larger than the free space (" + strconv.Itoa(host.FreeDiskGiB) + " GiB)."
}

// CreationSpaceWarning also counts the installation image Lima will copy.
func CreationSpaceWarning(diskGiB int, imageBytes int64, host HostResources) string {
	if imageBytes <= 0 {
		return DiskWarning(diskGiB, host)
	}
	imageGiB := ((imageBytes - 1) >> 30) + 1
	if diskGiB < lima.MinimumDiskGiB || host.FreeDiskGiB == UnknownDisk ||
		int64(diskGiB)+imageGiB <= int64(host.FreeDiskGiB) {
		return ""
	}
	return "The disk (" + strconv.Itoa(diskGiB) + " GiB) and the copy of the image (" +
		strconv.FormatInt(imageGiB, 10) + " GiB) are larger than the free space (" +
		strconv.Itoa(host.FreeDiskGiB) + " GiB)."
}

package inventory

import (
	"strconv"
	"strings"

	"lima-desktop/internal/lima"
)

// suggestionLimit bounds the search for a free name.
const suggestionLimit = 1000

// SuggestCloneName returns the first free name among "<source>-copy",
// "<source>-copy-2" and so on, or "" if none is valid. active tells whether a
// name has an operation in progress.
func SuggestCloneName(source string, instances []lima.Instance, active func(string) bool) string {
	name := source + "-copy"
	for number := 2; number <= suggestionLimit && lima.ValidateName(name) == nil; number++ {
		if CheckName(name, instances, active(name)) == "" {
			return name
		}
		name = source + "-copy-" + strconv.Itoa(number)
	}
	return ""
}

// CheckCloneName explains why a name cannot be used for a copy, or returns "" if
// it can. The name of the source is refused like any name in use.
func CheckCloneName(typed string, instances []lima.Instance, active bool) string {
	trimmed := strings.TrimSpace(typed)
	if trimmed == "" {
		return "Name cannot be empty."
	}
	return CheckName(trimmed, instances, active)
}

// CloneSpaceWarning warns about a copy that may not fit in the free space. size
// is what the source occupies. It does not prevent the copy, which takes less on
// file systems that share data between copies.
func CloneSpaceWarning(size uint64, sizeKnown bool, host HostResources) string {
	if !sizeKnown || size == 0 || host.FreeDiskGiB == UnknownDisk {
		return ""
	}
	needed := gibibytes(size-1) + 1
	if needed <= host.FreeDiskGiB {
		return ""
	}
	return "The copy may need about " + strconv.Itoa(needed) + " GiB, more than the free space (" +
		strconv.Itoa(host.FreeDiskGiB) + " GiB)."
}

// ConfirmClone returns a confirmation check for Tracker that verifies the copy
// has the resources the source had when it was chosen.
func ConfirmClone(source lima.Instance) func(lima.Instance, bool) bool {
	return func(copied lima.Instance, found bool) bool {
		return found && sameResources(source.Resources, copied.Resources)
	}
}

func sameResources(a, b lima.Resources) bool {
	return samePointed(a.CPUs, b.CPUs) && samePointed(a.Memory, b.Memory) && samePointed(a.Disk, b.Disk)
}

func samePointed[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

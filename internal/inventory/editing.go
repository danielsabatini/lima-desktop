package inventory

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"lima-desktop/internal/lima"
)

func wholeGiBRoundedUp(bytes int64) int64 {
	return ((bytes - 1) >> 30) + 1
}

// MinimumDisk returns the smallest disk size in whole GiB that an instance can
// be edited to without shrinking it.
func MinimumDisk(diskBytes *int64) int {
	if diskBytes == nil || *diskBytes <= 0 {
		return lima.MinimumDiskGiB
	}
	gib := wholeGiBRoundedUp(*diskBytes)
	return int(max(int64(lima.MinimumDiskGiB), min(gib, lima.MaximumDiskGiB)))
}

// EditDefaults returns the current resources of an instance in whole numbers,
// falling back to host defaults if any field was not reported.
func EditDefaults(instance lima.Instance, host HostResources) (cpus, memoryGiB, diskGiB int) {
	cpus = 4
	if host.CPUs > 0 {
		cpus = min(cpus, host.CPUs)
	}
	if instance.Resources.CPUs != nil && *instance.Resources.CPUs >= 1 {
		cpus = *instance.Resources.CPUs
	}
	memoryGiB = defaultMemoryForHost(host, 4)
	if instance.Resources.Memory != nil && *instance.Resources.Memory > 0 {
		memoryGiB = int(wholeGiBRoundedUp(*instance.Resources.Memory))
	}
	if instance.Resources.Disk != nil && *instance.Resources.Disk > 0 {
		diskGiB = MinimumDisk(instance.Resources.Disk)
	} else {
		diskGiB = 100
	}
	return cpus, memoryGiB, diskGiB
}

// ShareState reports whether the user's home folder is shared and whether the
// instance has mounts configured outside the application (extra directories or
// writable mounts).
func ShareState(instance lima.Instance) (homeShared, customMounts bool) {
	if !instance.MountsKnown || len(instance.Mounts) == 0 {
		return false, false
	}
	homeShared = slices.ContainsFunc(instance.Mounts, func(m lima.Mount) bool { return m.Location == "~" })
	customMounts = len(instance.Mounts) > 1 || instance.Mounts[0].Location != "~" || instance.Mounts[0].Writable
	return homeShared, customMounts
}

// ParseEditResources validates the values typed in the edit dialog.
func ParseEditResources(cpus, memory, disk string, minDisk int, host HostResources) (c, m, d int, problems []string) {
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

	c = read(cpus, 1, host.CPUs, limit("CPUs", "", host.CPUs))
	m = read(memory, 1, host.MemoryGiB, limit("Memory", " of GiB", host.MemoryGiB))
	d = read(disk, minDisk, lima.MaximumDiskGiB,
		"Disk must be a whole number of GiB, "+strconv.Itoa(minDisk)+" or more.")
	return c, m, d, problems
}

// CheckEditName validates the Name field of the edit dialog. Returning "" means
// the name is valid (either unchanged or an available new name).
func CheckEditName(current, typed string, instances []lima.Instance, targetActive bool) string {
	trimmed := strings.TrimSpace(typed)
	if trimmed == current {
		return ""
	}
	if trimmed == "" {
		return "Name cannot be empty."
	}
	return CheckName(trimmed, instances, targetActive)
}

// BuildEditRequest constructs an EditRequest containing only the fields that
// differ from the current values of the instance.
func BuildEditRequest(
	instance lima.Instance, host HostResources, cpus, memoryGiB, diskGiB int, shareHome bool, home string,
) (lima.EditRequest, bool) {
	curCPUs, curMem, curDisk := EditDefaults(instance, host)
	curShare, _ := ShareState(instance)

	request := lima.EditRequest{Name: instance.Name, Home: home}
	changed := false
	if cpus != curCPUs {
		request.CPUs = &cpus
		changed = true
	}
	if memoryGiB != curMem {
		request.MemoryGiB = &memoryGiB
		changed = true
	}
	if diskGiB != curDisk {
		request.DiskGiB = &diskGiB
		changed = true
	}
	if instance.MountsKnown && shareHome != curShare {
		request.ShareHome = &shareHome
		changed = true
	}
	return request, changed
}

// DiskChanges compares the disks the user wants attached with those the
// configuration of the instance attaches. Only the differences are returned, so
// the other entries and their options are never rewritten. Nothing is returned
// when Lima did not report the disks of the instance.
func DiskChanges(instance lima.Instance, selected []string) (attach, detach []string) {
	if !instance.AdditionalDisksKnown {
		return nil, nil
	}
	return changes(attachedNames(instance), selected)
}

func attachedNames(instance lima.Instance) []string {
	names := make([]string, 0, len(instance.AdditionalDisks))
	for _, disk := range instance.AdditionalDisks {
		names = append(names, disk.Name)
	}
	return names
}

// NetworkChanges compares the networks of Lima the user wants connected with
// those the configuration of the instance connects, as DiskChanges does.
func NetworkChanges(instance lima.Instance, selected []string) (attach, detach []string) {
	if !instance.NetworksKnown {
		return nil, nil
	}
	return changes(networkNames(instance), selected)
}

// changes returns what is selected and not current, and what is current and no
// longer selected.
func changes(current, selected []string) (attach, detach []string) {
	for _, name := range selected {
		if !slices.Contains(current, name) {
			attach = append(attach, name)
		}
	}
	for _, name := range current {
		if !slices.Contains(selected, name) {
			detach = append(detach, name)
		}
	}
	return attach, detach
}

// RecheckEdit protects changes whose safety depends on the latest listing.
func RecheckEdit(request lima.EditRequest, original, current lima.Instance) error {
	if err := recheckDisplay(request, original, current); err != nil {
		return err
	}
	changesDisks := len(request.AttachDisks) > 0 || len(request.DetachDisks) > 0
	if changesDisks && (!current.AdditionalDisksKnown ||
		!slices.Equal(attachedNames(original), attachedNames(current))) {
		return errors.New("the attached disks changed; reopen Edit to review the current disks")
	}
	changesNetworks := len(request.AttachNetworks) > 0 || len(request.DetachNetworks) > 0
	if changesNetworks && (!current.NetworksKnown ||
		!slices.Equal(networkNames(original), networkNames(current))) {
		return errors.New("the networks changed; reopen Edit to review the current networks")
	}
	if request.ShareHome != nil && (!current.MountsKnown || !slices.Equal(original.Mounts, current.Mounts)) {
		return errors.New("shared folders changed; reopen Edit to review the current folders")
	}
	if request.DiskGiB == nil {
		return nil
	}
	if current.Resources.Disk == nil || *current.Resources.Disk <= 0 {
		return errors.New("the current disk size is unavailable")
	}
	if int64(*request.DiskGiB)<<30 < *current.Resources.Disk {
		return errors.New("the disk size changed; reopen Edit to review the current size")
	}
	return nil
}

// ConfirmEdit returns a confirmation check for Tracker that verifies Lima
// reports the edited settings in a new listing.
func ConfirmEdit(request lima.EditRequest) func(lima.Instance, bool) bool {
	return func(instance lima.Instance, found bool) bool {
		return found &&
			(request.CPUs == nil || instance.Resources.CPUs != nil && *instance.Resources.CPUs == *request.CPUs) &&
			matchesGiB(request.MemoryGiB, instance.Resources.Memory) &&
			matchesGiB(request.DiskGiB, instance.Resources.Disk) &&
			matchesHomeSharing(request.ShareHome, instance) &&
			matchesDisplay(request.Display, instance) &&
			matchesDisks(request, instance) &&
			matchesNetworks(request, instance)
	}
}

func matchesGiB(requested *int, observed *int64) bool {
	return requested == nil || observed != nil && *observed == int64(*requested)<<30
}

func matchesHomeSharing(requested *bool, instance lima.Instance) bool {
	switch {
	case requested == nil:
		return true
	case !instance.MountsKnown:
		return false
	case !*requested:
		return len(instance.Mounts) == 0
	default:
		return len(instance.Mounts) == 1 && instance.Mounts[0] == (lima.Mount{Location: "~"})
	}
}

// matchesNetworks reports that every network to connect is connected and every
// network to disconnect is gone.
func matchesNetworks(request lima.EditRequest, instance lima.Instance) bool {
	if len(request.AttachNetworks) == 0 && len(request.DetachNetworks) == 0 {
		return true
	}
	return instance.NetworksKnown &&
		includesAll(networkNames(instance), request.AttachNetworks, request.DetachNetworks)
}

// includesAll reports that names has every one attached and none detached.
func includesAll(names, attached, detached []string) bool {
	return !slices.ContainsFunc(attached, func(name string) bool { return !slices.Contains(names, name) }) &&
		!slices.ContainsFunc(detached, func(name string) bool { return slices.Contains(names, name) })
}

// matchesDisks reports that every disk to attach is attached and every disk to
// detach is gone.
func matchesDisks(request lima.EditRequest, instance lima.Instance) bool {
	if len(request.AttachDisks) == 0 && len(request.DetachDisks) == 0 {
		return true
	}
	return instance.AdditionalDisksKnown &&
		includesAll(attachedNames(instance), request.AttachDisks, request.DetachDisks)
}

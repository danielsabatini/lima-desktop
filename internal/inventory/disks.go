package inventory

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

const invalidDiskName = "Use letters and numbers, separated by single dots, hyphens or underscores (76 at most)."

// diskInUse starts the reasons that name the instance holding a disk.
const diskInUse = "The disk is in use by "

const (
	// maxPortableDiskName is the longest name whose filesystem label, "lima-"
	// and the name, fits the 16 characters of ext4.
	maxPortableDiskName = 11
	// diskLabelFixVersion is the first Lima that does not format at every boot a
	// disk whose label does not match its name.
	diskLabelFixVersion = "2.3.0"
	longDiskName        = "Use 11 characters at most: Lima before " + diskLabelFixVersion +
		" formats a disk with a longer name at every boot."
)

// DiskListFunc returns the disks of Lima, normally from lima.Client.Disks.
type DiskListFunc func(ctx context.Context) ([]lima.Disk, error)

// DiskView is what the rules of a disk need to know besides the disk itself.
type DiskView struct {
	// Instances are the last observed instances. InstancesKnown is false when
	// they could not be listed: nothing is then known about who uses a disk.
	Instances      []lima.Instance
	InstancesKnown bool
	// DiskActive reports an operation in progress on the disk, and
	// InstanceActive one on the instance that holds it locked.
	DiskActive     bool
	InstanceActive bool
}

// ReferencingInstances returns, sorted, the names of the instances whose
// configuration attaches the disk, whatever their state.
func ReferencingInstances(disk string, instances []lima.Instance) []string {
	var names []string
	for _, instance := range instances {
		if slices.ContainsFunc(instance.AdditionalDisks, func(d lima.AdditionalDisk) bool { return d.Name == disk }) {
			names = append(names, instance.Name)
		}
	}
	slices.Sort(names)
	return names
}

// MinimumDiskResizeGiB returns the smallest whole number of GiB that is larger
// than the size in bytes: a disk can only grow.
func MinimumDiskResizeGiB(sizeBytes int64) int {
	if sizeBytes <= 0 {
		return lima.MinimumDiskSizeGiB
	}
	const gib = int64(1) << 30
	if sizeBytes%gib == 0 {
		return int(sizeBytes/gib) + 1
	}
	return int(wholeGiBRoundedUp(sizeBytes))
}

// CheckDiskName explains why a name cannot be used for a new disk, or returns
// "" if it can. An empty name is not explained, since nothing was typed yet.
func CheckDiskName(typed string, existing []lima.Disk, limaVersion string) string {
	name := strings.TrimSpace(typed)
	switch {
	case name == "":
		return ""
	case lima.ValidateName(name) != nil:
		return invalidDiskName
	case DiskNameRisky(name, limaVersion):
		return longDiskName
	case slices.ContainsFunc(existing, func(d lima.Disk) bool { return d.Name == name }):
		return "A disk named " + name + " already exists."
	default:
		return ""
	}
}

// ParseDiskSize reads a size in whole GiB, at least minimum. The problem is
// empty when the size is valid.
func ParseDiskSize(text string, minimum int) (size int, problem string) {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || value < minimum || value > lima.MaximumDiskGiB {
		return 0, "Size must be a whole number of GiB, " + strconv.Itoa(minimum) + " or more (" +
			strconv.Itoa(lima.MaximumDiskGiB) + " at most)."
	}
	return value, ""
}

// CheckDiskAction is the single rule of disk action availability. It covers
// ActionDiskResize, ActionDelete and ActionDiskUnlock, and is pure.
func CheckDiskAction(env environment.Environment, disk lima.Disk, view DiskView, action lima.Action) Availability {
	reason := ""
	switch {
	case env.Readiness != environment.Ready:
		reason = "Lima is not ready"
	case view.DiskActive:
		reason = "Another operation is in progress for this disk"
	case lima.ValidateName(disk.Name) != nil:
		reason = "The disk name is not valid"
	default:
		switch action {
		case lima.ActionDiskResize:
			reason = resizeReason(disk)
		case lima.ActionDelete:
			reason = deleteReason(disk, view)
		case lima.ActionDiskUnlock:
			reason = unlockReason(disk, view)
		default:
			reason = "The action is not a disk action"
		}
	}
	return Availability{Allowed: reason == "", Reason: reason}
}

// resizeReason explains a disk that cannot be resized. Lima resizes a locked
// disk without complaint, which could damage an image that is open.
func resizeReason(disk lima.Disk) string {
	switch {
	case disk.Locked():
		return diskInUse + disk.Instance + ". It can only be resized while unlocked"
	case MinimumDiskResizeGiB(disk.Size) > lima.MaximumDiskGiB:
		return "The disk already has the largest size"
	default:
		return ""
	}
}

// deleteReason explains a disk that cannot be deleted: one that an instance
// holds, or that the configuration of an instance still attaches, which would
// then fail to start.
func deleteReason(disk lima.Disk, view DiskView) string {
	switch {
	case disk.Locked():
		return diskInUse + disk.Instance
	case !view.InstancesKnown:
		return "The instances could not be read, so it is not known whether the disk is attached"
	}
	if names := ReferencingInstances(disk.Name, view.Instances); len(names) > 0 {
		return "The disk is attached to " + strings.Join(names, ", ") + ". Detach it in Edit first"
	}
	return ""
}

// unlockReason explains a disk whose lock must be kept. Lima removes the lock
// without checking the instance, so only a lock left behind is removed: the
// instance that holds it is stopped, broken or gone, and has no operation.
func unlockReason(disk lima.Disk, view DiskView) string {
	switch {
	case !disk.Locked():
		return "The disk is not locked"
	case !view.InstancesKnown:
		return "The instances could not be read, so it is not known whether " + disk.Instance + " is running"
	case view.InstanceActive:
		return "Another operation is in progress for " + disk.Instance
	}
	index := slices.IndexFunc(view.Instances, func(i lima.Instance) bool { return i.Name == disk.Instance })
	if index >= 0 {
		if state := view.Instances[index].State; state != lima.StateStopped && state != lima.StateBroken {
			return diskInUse + disk.Instance + ", which is " + string(state)
		}
	}
	return ""
}

// DiskStatus tells how a disk is held.
type DiskStatus string

// Possible values of DiskStatus.
const (
	DiskUnlocked DiskStatus = "Unlocked"
	// DiskInUse is a disk locked by an instance that is not stopped.
	DiskInUse DiskStatus = "In use"
	// DiskOrphaned is a lock left behind: its instance is stopped, broken or gone.
	DiskOrphaned DiskStatus = "Locked (orphan)"
	// DiskLocked is a lock whose instance could not be checked.
	DiskLocked DiskStatus = "Locked"
)

// StatusOfDisk classifies the lock of a disk against the observed instances.
func StatusOfDisk(disk lima.Disk, view DiskView) DiskStatus {
	switch {
	case !disk.Locked():
		return DiskUnlocked
	case !view.InstancesKnown:
		return DiskLocked
	case unlockReason(disk, DiskView{Instances: view.Instances, InstancesKnown: true}) == "":
		return DiskOrphaned
	default:
		return DiskInUse
	}
}

// DiskNameRisky reports a disk that the guest would format at every boot. An
// unknown version is treated as an old one.
func DiskNameRisky(name, limaVersion string) bool {
	if len(name) <= maxPortableDiskName {
		return false
	}
	fixed, err := lima.AtLeast(limaVersion, diskLabelFixVersion)
	return err != nil || !fixed
}

// AttachedElsewhere returns, sorted, the other instances that attach the disk.
func AttachedElsewhere(disk, instance string, instances []lima.Instance) []string {
	return slices.DeleteFunc(ReferencingInstances(disk, instances), func(name string) bool { return name == instance })
}

// AttachBlock explains why a disk cannot be attached to an instance, or returns
// "". A disk belongs to one instance: an instance whose disks are unknown may
// already have it.
func AttachBlock(disk, instance string, instances []lima.Instance, instancesKnown bool, limaVersion string) string {
	if !instancesKnown {
		return "the instances could not be read"
	}
	if others := AttachedElsewhere(disk, instance, instances); len(others) > 0 {
		return "attached to " + strings.Join(others, ", ")
	}
	var unknown []string
	for _, other := range instances {
		if other.Name != instance && !other.AdditionalDisksKnown {
			unknown = append(unknown, other.Name)
		}
	}
	switch {
	case len(unknown) > 0:
		slices.Sort(unknown)
		return "may be attached to " + strings.Join(unknown, ", ")
	case DiskNameRisky(disk, limaVersion):
		return "name too long for Lima before " + diskLabelFixVersion
	default:
		return ""
	}
}

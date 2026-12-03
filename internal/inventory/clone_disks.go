package inventory

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"lima-desktop/internal/lima"
)

// maxDiskName is the longest name Lima accepts.
const maxDiskName = 76

func cloneDiskNames(copies []lima.DiskCopy) []string {
	var names []string
	for _, disk := range copies {
		names = append(names, disk.Source, disk.Target)
	}
	return names
}

// diskCopiesSupported reports a Lima whose guest keeps a copied disk: earlier
// ones format a disk whose label does not match its name.
func diskCopiesSupported(limaVersion string) bool {
	ok, err := lima.AtLeast(limaVersion, diskLabelFixVersion)
	return err == nil && ok
}

// CloneDisks plans the copies of the additional disks of source for a copy
// named newName: "<disk>-<copy>", with "-2", "-3"... if taken, and the part of
// the disk shortened to fit. size is what the disks occupy at most. A problem
// explains why the clone cannot copy them.
func CloneDisks(
	source lima.Instance, newName string, disks []lima.Disk, instances []lima.Instance,
) (copies []lima.DiskCopy, size int64, problem string) {
	taken := map[string]bool{}
	for _, disk := range disks {
		taken[disk.Name] = true
	}
	for _, instance := range instances {
		for _, disk := range instance.AdditionalDisks {
			taken[disk.Name] = true
		}
	}
	for _, attached := range source.AdditionalDisks {
		subject := "The disk " + attached.Name
		disk, found := findDisk(disks, attached.Name)
		if !found {
			return nil, 0, subject + " no longer exists. Detach it in Edit to clone."
		}
		if disk.Locked() {
			return nil, 0, subject + " is locked by " + disk.Instance + "."
		}
		if reason := sharedReason(attached.Name, source.Name, instances); reason != "" {
			return nil, 0, subject + " is " + reason + ". Detach it in Edit to clone."
		}
		if lima.ValidateName(attached.Name) != nil {
			return nil, 0, "The disk name is not valid."
		}
		target := copyName(attached.Name, newName, taken)
		if target == "" {
			return nil, 0, "The name of the copy is too long to name the copies of its disks."
		}
		taken[target] = true
		copies = append(copies, lima.DiskCopy{Source: attached.Name, Target: target, MountPoint: attached.MountPath()})
		size += min(int64(1<<63-1)-size, max(0, disk.Size))
	}
	return copies, size, ""
}

// sharedReason tells whether another instance attaches, or may attach, a disk.
func sharedReason(disk, instance string, instances []lima.Instance) string {
	if others := AttachedElsewhere(disk, instance, instances); len(others) > 0 {
		return "also attached to " + strings.Join(others, ", ")
	}
	var unknown []string
	for _, other := range instances {
		if other.Name != instance && !other.AdditionalDisksKnown {
			unknown = append(unknown, other.Name)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return "may be attached to " + strings.Join(unknown, ", ")
	}
	return ""
}

// copyName returns the first free name for the copy of a disk, or "" if no
// part of the name of the disk fits.
func copyName(disk, newName string, taken map[string]bool) string {
	for number := 1; number <= suggestionLimit; number++ {
		suffix := "-" + newName
		if number > 1 {
			suffix += "-" + strconv.Itoa(number)
		}
		room := maxDiskName - len(suffix)
		if room < 1 {
			return ""
		}
		part := strings.TrimRight(disk[:min(len(disk), room)], "._-")
		if part == "" {
			return ""
		}
		if name := part + suffix; !taken[name] && lima.ValidateName(name) == nil {
			return name
		}
	}
	return ""
}

// checkCloneDisks verifies against new listings that the disks to copy are
// still those of the source, exist, belong to it alone, and that the names of
// the copies are free.
func checkCloneDisks(ctx context.Context, request Request, source lima.Instance, instances []lima.Instance) error {
	const attachmentsChanged = "the attached disks changed; reopen Clone to review them"
	if !source.AdditionalDisksKnown || len(request.CloneDisks) != len(source.AdditionalDisks) {
		return errors.New(attachmentsChanged)
	}
	if request.Disks == nil {
		return errors.New("the disks cannot be listed")
	}
	disks, err := request.Disks(ctx)
	if err != nil {
		return err
	}
	for i, planned := range request.CloneDisks {
		attached := source.AdditionalDisks[i]
		if attached.Name != planned.Source {
			return errors.New(attachmentsChanged)
		}
		if attached.MountPath() != planned.MountPoint {
			return errors.New("the disk mount point changed; reopen Clone to review it")
		}
		if err := checkCloneDisk(planned, source.Name, disks, instances); err != nil {
			return err
		}
	}
	return nil
}

func checkCloneDisk(planned lima.DiskCopy, source string, disks []lima.Disk, instances []lima.Instance) error {
	subject := "the disk " + planned.Source
	disk, found := findDisk(disks, planned.Source)
	if !found {
		return errors.New(subject + " no longer exists")
	}
	if disk.Locked() {
		return errors.New(subject + " is locked by " + disk.Instance)
	}
	if _, found := findDisk(disks, planned.Target); found {
		return errors.New("a disk named " + planned.Target + " already exists")
	}
	if len(ReferencingInstances(planned.Target, instances)) > 0 {
		return errors.New("the disk name " + planned.Target + " is already referenced by an instance")
	}
	if reason := sharedReason(planned.Source, source, instances); reason != "" {
		return errors.New(subject + " is " + reason)
	}
	return nil
}

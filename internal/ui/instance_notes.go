package ui

import (
	"slices"
	"strings"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// The notes answer what could be doubted while using an instance. Each one states
// something verified about Lima, and none repeats what another screen already
// says at the right moment, such as the confirmations of deletion and quitting.
const (
	notesTitle       = "Good to know"
	noSharingNote    = "No folder of this computer is shared with the instance."
	readNote         = "The instance can read these folders of this computer: "
	writeNote        = "The instance can read and change these folders of this computer: "
	brokenNote       = "Start is accepted while the instance is Broken and may recover it."
	distributionNote = "The Linux distribution is only shown while the instance is running."
	diskNote         = "The disk grows as it is used: the allocated size is its limit."
	allocatedNote    = "CPUs, memory and disk show what is allocated, not what is in use."
	consoleLoginNote = "Lima uses SSH keys by default. To log in through Console, set a password in Shell first."
	forcedStopNote   = "Stopping may take a few minutes: Lima forces it if the guest does not respond."
	resolutionNote   = "Choose the screen resolution in the display settings of the guest."
	noGraphicsNote   = "The guest has no graphics driver: Display shows text only. " +
		"Use a kernel with graphics support (for example, linux-image-amd64 on Debian cloud images)."
)

// experimentalGuests are the systems that Lima documents as experimental, with
// the release that introduced each one. A note names a release when what it
// states differs between the releases the application supports.
var experimentalGuests = []struct{ system, since string }{
	{"Windows", "2.2.0"},
	{"FreeBSD", "2.1.0"},
}

// instanceNotes returns the notes that apply to an instance, one for each line.
// The system of the instance is the one shown to the user.
// noGraphics reports that the guest has no graphics device. The warnings, which
// depend on the other instances, come first.
func instanceNotes(instance lima.Instance, noGraphics bool, warnings ...string) string {
	notes := append(slices.Clone(warnings), sharingNotes(instance)...)
	if instance.State == lima.StateBroken {
		notes = append(notes, brokenNote)
	}
	if instance.State != lima.StateRunning && instance.OS == "Linux" {
		notes = append(notes, distributionNote)
	}
	notes = append(notes, diskNote, allocatedNote)
	if instance.VMType == "qemu" {
		notes = append(notes, consoleLoginNote)
	}
	if noGraphics {
		notes = append(notes, noGraphicsNote)
	}
	if instance.Display == "vnc" {
		notes = append(notes, resolutionNote)
	}
	for _, guest := range experimentalGuests {
		if strings.HasPrefix(instance.OS, guest.system) {
			notes = append(notes,
				guest.system+" guests are experimental in Lima (since version "+guest.since+").", forcedStopNote)
		}
	}
	return notesTitle + "\n• " + strings.Join(notes, "\n• ")
}

// sharingNotes tells which folders of the computer the instance can reach, which
// matters for security. Nothing is said if Lima did not report them.
func sharingNotes(instance lima.Instance) []string {
	if !instance.MountsKnown {
		return nil
	}
	if len(instance.Mounts) == 0 {
		return []string{noSharingNote}
	}
	var read, write []string
	for _, mount := range instance.Mounts {
		if mount.Writable {
			write = append(write, mount.Location)
		} else {
			read = append(read, mount.Location)
		}
	}
	var notes []string
	if len(read) > 0 {
		notes = append(notes, readNote+strings.Join(read, ", ")+".")
	}
	if len(write) > 0 {
		notes = append(notes, writeNote+strings.Join(write, ", ")+".")
	}
	return notes
}

// diskWarnings tells what is unsafe about the additional disks of an instance.
func diskWarnings(instance lima.Instance, instances []lima.Instance, limaVersion string) []string {
	var warnings []string
	for _, disk := range instance.AdditionalDisks {
		if others := inventory.AttachedElsewhere(disk.Name, instance.Name, instances); len(others) > 0 {
			warnings = append(warnings, "The disk "+disk.Name+" is also attached to "+strings.Join(others, ", ")+
				". Detach it in Edit: a disk should belong to one instance.")
		}
		if inventory.DiskNameRisky(disk.Name, limaVersion) {
			warnings = append(warnings, "Lima before 2.3.0 can format the disk "+disk.Name+
				" at every boot, because its name is too long. Do not keep data in it.")
		}
	}
	return warnings
}

package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	noneText           = "None"
	notMountedText     = "Not mounted"
	additionalDisksTab = "Additional disks"
	rootDiskTab        = "Root disk"
	sharedFoldersTab   = "Shared folders"
)

// storageView is the Storage tab: the snapshots, the additional disks and the
// folders of this computer that the instance reaches. It only shows what the
// listing and the reading of snapshots already know.
type storageView struct {
	root, disks, folders *widget.Label
	content              *container.Scroll
	// instance is the one shown, to return to the top when it changes.
	instance string
}

// newStorageView builds the tab around the label of the snapshots, which the
// window fills.
func newStorageView(snapshots *widget.Label) *storageView {
	value := func() *widget.Label {
		label := widget.NewLabel("")
		label.Selectable = true
		label.SizeName = sizeDetailText
		label.TextStyle = fyne.TextStyle{Bold: true}
		label.Wrapping = fyne.TextWrapBreak
		return label
	}
	view := &storageView{root: value(), disks: value(), folders: value()}
	// Three columns, read left to right like the Overview tab.
	view.content = container.NewVScroll(compactBox(
		container.NewGridWithColumns(3,
			tightBox(detailCaptionLabel(rootDiskTab), view.root),
			tightBox(detailCaptionLabel(snapshotsTitle), snapshots),
			layout.NewSpacer(),
		),
		container.New(thirds{},
			tightBox(detailCaptionLabel(additionalDisksTab), view.disks),
			tightBox(detailCaptionLabel(sharedFoldersTab), view.folders),
		),
	))
	return view
}

func (v *storageView) show(instance lima.Instance) {
	setText(v.root, bootDiskText(instance))
	setText(v.disks, disksText(instance))
	setText(v.folders, foldersText(instance))
	if v.instance != instance.Name {
		v.instance = instance.Name
		v.content.ScrollToTop()
	}
	v.content.Refresh()
}

// rootDiskText names the boot disk with its allocated size. It is always
// attached: Lima has no instance without it.
func rootDiskText(instance lima.Instance) string {
	if instance.Resources.Disk == nil {
		return rootDiskLabel
	}
	return rootDiskLabel + fieldSeparator + FormatGiB(instance.Resources.Disk)
}

// storageCount is the number of disks of the instance: the root disk, always
// there, and the additional ones. It is zero, and no number is shown, while the
// additional disks are unknown.
func storageCount(instance lima.Instance) int {
	if !instance.AdditionalDisksKnown {
		return 0
	}
	return 1 + len(instance.AdditionalDisks)
}

// bootDiskText is the root disk in the Storage tab, under its own title.
func bootDiskText(instance lima.Instance) string {
	if instance.Resources.Disk == nil {
		return "Boot" + fieldSeparator + notAvailable
	}
	return "Boot" + fieldSeparator + FormatGiB(instance.Resources.Disk)
}

// disksText writes one line for each additional disk, with where the guest
// mounts it. What Lima did not report is not the same as none.
func disksText(instance lima.Instance) string {
	switch {
	case !instance.AdditionalDisksKnown:
		return notAvailable
	case len(instance.AdditionalDisks) == 0:
		return noneText
	}
	lines := make([]string, 0, len(instance.AdditionalDisks))
	for _, disk := range instance.AdditionalDisks {
		lines = append(lines, disk.Name+fieldSeparator+diskMountText(disk))
	}
	return strings.Join(lines, "\n")
}

func diskMountText(disk lima.AdditionalDisk) string {
	if disk.NotMounted {
		return notMountedText
	}
	return disk.MountPath()
}

// foldersText writes one line for each shared folder, already redacted.
func foldersText(instance lima.Instance) string {
	switch {
	case !instance.MountsKnown:
		return notAvailable
	case len(instance.Mounts) == 0:
		return noneText
	}
	lines := make([]string, 0, len(instance.Mounts))
	for _, mount := range instance.Mounts {
		access := "Read only"
		if mount.Writable {
			access = "Read and write"
		}
		lines = append(lines, mount.Location+fieldSeparator+access)
	}
	return strings.Join(lines, "\n")
}

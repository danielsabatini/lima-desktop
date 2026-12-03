package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	noneText           = "None"
	notMountedText     = "Not mounted"
	additionalDisksTab = "Additional disks"
	sharedFoldersTab   = "Shared folders"
)

// storageView is the Storage tab: the snapshots, the additional disks and the
// folders of this computer that the instance reaches. It only shows what the
// listing and the reading of snapshots already know.
type storageView struct {
	disks, folders *widget.Label
	content        *container.Scroll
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
	view := &storageView{disks: value(), folders: value()}
	// Two columns keep the usual content in view without scrolling.
	view.content = container.NewVScroll(container.NewGridWithColumns(2,
		container.NewVBox(tightBox(captionLabel(additionalDisksTab), view.disks)),
		compactBox(
			tightBox(captionLabel(snapshotsTitle), snapshots),
			tightBox(captionLabel(sharedFoldersTab), view.folders),
		),
	))
	return view
}

func (v *storageView) show(instance lima.Instance) {
	setText(v.disks, disksText(instance))
	setText(v.folders, foldersText(instance))
	if v.instance != instance.Name {
		v.instance = instance.Name
		v.content.ScrollToTop()
	}
	v.content.Refresh()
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
		where := disk.MountPoint
		switch {
		case disk.NotMounted:
			where = notMountedText
		case where == "":
			where = "/mnt/lima-" + disk.Name
		}
		lines = append(lines, disk.Name+fieldSeparator+where)
	}
	return strings.Join(lines, "\n")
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

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	diskDeleteWarning   = "The disk and everything stored in it are removed permanently. " + irreversibleWarning
	typeDiskNameConfirm = "Type the disk name to confirm"
	unlockWarning       = "Emergency recovery: use it only for a lock left behind when an instance was forced to stop. " +
		"Unlocking a disk that is really in use can corrupt its data."
)

// diskConfirmation asks before a disk is deleted or unlocked. It opens above the
// Disk Manager, which stays as it was if the user cancels.
type diskConfirmation struct {
	shown           *dialog.CustomDialog
	entry           *confirmEntry
	cancel, confirm *keyButton
}

func (c *diskConfirmation) close() {
	c.shown.Hide()
}

// confirmDelete asks for the exact name of the disk. Lima is never asked to force
// the deletion.
func (d *diskDialog) confirmDelete(opener fyne.Focusable) {
	disk, found := d.find(d.selected)
	if !found || !d.availability(disk, lima.ActionDelete).Allowed {
		return
	}
	request := lima.DiskRequest{Name: disk.Name, Action: lima.ActionDelete}
	c := d.confirmation("Delete disk "+disk.Name+"?", string(lima.ActionDelete), theme.DeleteIcon(),
		diskDeleteWarning, request, opener, true)
	d.window.window.Canvas().Focus(c.entry)
}

// confirmUnlock explains that only a lock left behind may be removed.
func (d *diskDialog) confirmUnlock(opener fyne.Focusable) {
	disk, found := d.find(d.selected)
	if !found || !d.availability(disk, lima.ActionDiskUnlock).Allowed {
		return
	}
	request := lima.DiskRequest{Name: disk.Name, Action: lima.ActionDiskUnlock}
	c := d.confirmation("Unlock disk "+disk.Name+"?", string(lima.ActionDiskUnlock),
		protectionIcon(lima.ActionProtect), unlockWarning, request, opener, false)
	d.window.window.Canvas().Focus(c.cancel)
}

// confirmation shows the dialog. Cancel is the default choice, and confirming
// closes both dialogs and starts the operation. With typeName the button needs
// the exact name of the disk.
func (d *diskDialog) confirmation(
	title, label string, icon fyne.Resource, warning string, request lima.DiskRequest, opener fyne.Focusable,
	typeName bool,
) *diskConfirmation {
	w := d.window
	if w.diskConfirm != nil {
		return w.diskConfirm
	}
	c := &diskConfirmation{}
	c.cancel = newKeyButton("Cancel", theme.CancelIcon(), c.close, c.close)
	c.confirm = newKeyButton(label, icon, func() {
		if c.entry != nil && c.entry.Text != request.Name {
			return
		}
		c.close()
		d.close()
		w.changeDisk(request)
	}, c.close)
	c.confirm.Importance = widget.DangerImportance

	warn := wrappedLabel(warning)
	warn.Importance = widget.DangerImportance
	body := container.NewVBox(warn)
	if typeName {
		c.entry = newConfirmEntry(c.close)
		c.entry.OnChanged = func(text string) { setEnabled(&c.confirm.Button, text == request.Name) }
		c.confirm.Disable()
		body.Add(wrappedLabel(typeDiskNameConfirm))
		body.Add(c.entry)
	}
	if command, ok := lima.DiskCommand(request); ok {
		body.Add(captionLabel(equivalentCommand))
		body.Add(commandRow(command))
	}
	c.shown = dialog.NewCustomWithoutButtons(title, body, w.window)
	c.shown.SetButtons([]fyne.CanvasObject{c.cancel, c.confirm})
	w.diskConfirm = c
	showSizedDialog(w.window, c.shown, fyne.NewSize(createDialogWidth, 0), opener, nil,
		func() { w.diskConfirm = nil })
	return c
}

// showCommands lists the commands of the selected disk, without running any.
func (d *diskDialog) showCommands(opener fyne.Focusable) {
	disk, found := d.find(d.selected)
	if !found {
		return
	}
	content := container.NewVBox()
	for _, request := range []lima.DiskRequest{
		{Name: disk.Name, Action: lima.ActionDiskResize, SizeGiB: inventory.MinimumDiskResizeGiB(disk.Size)},
		{Name: disk.Name, Action: lima.ActionDiskUnlock},
		{Name: disk.Name, Action: lima.ActionDelete},
	} {
		if command, ok := lima.DiskCommand(request); ok {
			content.Add(sectionTitle(string(request.Action)))
			content.Add(commandRow(command))
		}
	}
	area := dialog.NewCustom(commandsDialogTitle+" for disk "+disk.Name, "Close", container.NewVScroll(content), d.window.window)
	showDialog(d.window.window, area, troubleshootHeight, opener, nil)
}

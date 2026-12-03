package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	networkDeleteWarning   = "The network is removed from Lima. " + irreversibleWarning
	forceNote              = "Lima requires --force to delete any network. It is only offered for a network that no instance uses."
	typeNetworkNameConfirm = "Type the network name to confirm"
	networkListCommand     = "limactl network list"
)

// networkConfirmation asks before a network is deleted. It opens above the
// Network Manager, which stays as it was if the user cancels.
type networkConfirmation struct {
	shown           *dialog.CustomDialog
	entry           *confirmEntry
	cancel, confirm *keyButton
}

func (c *networkConfirmation) close() {
	c.shown.Hide()
}

// confirmDelete asks for the exact name of the network. Cancel is the default
// choice, and confirming closes both dialogs and starts the operation.
func (d *networkDialog) confirmDelete(opener fyne.Focusable) {
	w := d.window
	network, found := d.find(d.selected)
	if !found || w.networkConfirm != nil || !d.availability(network).Allowed {
		return
	}
	request := lima.NetworkRequest{Name: network.Name, Action: lima.ActionDelete}
	command, ok := lima.NetworkCommand(request)
	if !ok {
		return
	}

	c := &networkConfirmation{}
	c.cancel = newKeyButton("Cancel", theme.CancelIcon(), c.close, c.close)
	c.entry = newConfirmEntry(c.close)
	c.confirm = newKeyButton(string(lima.ActionDelete), theme.DeleteIcon(), func() {
		if c.entry.Text != request.Name {
			return
		}
		c.close()
		d.close()
		w.changeNetwork(request)
	}, c.close)
	c.confirm.Importance = widget.DangerImportance
	c.confirm.Disable()
	c.entry.OnChanged = func(text string) { setEnabled(&c.confirm.Button, text == request.Name) }

	warning := wrappedLabel(networkDeleteWarning)
	warning.Importance = widget.DangerImportance
	body := container.NewVBox(warning, wrappedLabel(forceNote), wrappedLabel(typeNetworkNameConfirm), c.entry,
		captionLabel(equivalentCommand), commandRow(command))

	c.shown = dialog.NewCustomWithoutButtons("Delete network "+network.Name+"?", body, w.window)
	c.shown.SetButtons([]fyne.CanvasObject{c.cancel, c.confirm})
	w.networkConfirm = c
	showSizedDialog(w.window, c.shown, fyne.NewSize(createDialogWidth, 0), opener, nil,
		func() { w.networkConfirm = nil })
	w.window.Canvas().Focus(c.entry)
}

// showCommands lists the commands of the selected network, without running any.
func (d *networkDialog) showCommands(opener fyne.Focusable) {
	network, found := d.find(d.selected)
	if !found {
		return
	}
	content := container.NewVBox(sectionTitle("List"), commandRow(networkListCommand))
	if command, ok := lima.NetworkCommand(lima.NetworkRequest{Name: network.Name, Action: lima.ActionDelete}); ok {
		content.Add(sectionTitle(string(lima.ActionDelete)))
		content.Add(commandRow(command))
	}
	area := dialog.NewCustom(commandsDialogTitle+" for network "+network.Name, "Close",
		container.NewVScroll(content), d.window.window)
	showDialog(d.window.window, area, troubleshootHeight, opener, nil)
}

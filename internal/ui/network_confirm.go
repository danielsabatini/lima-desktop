package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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
	shown           *modalDialog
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
	c.cancel = newKeyButton("Cancel", nil, c.close, c.close)
	c.cancel.Importance = widget.LowImportance
	c.entry = newConfirmEntry(c.close)
	c.confirm = newKeyButton(string(lima.ActionDelete), nil, func() {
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
	body := container.NewVBox(warning, wrappedCaption(forceNote), titled(captionLabel(typeNetworkNameConfirm), c.entry),
		captionLabel(equivalentCommand), codeStrip(command))

	title, subtitle := modalTitle("Delete network " + network.Name + "?")
	c.shown = newModal(w.window, title, subtitle, modalScroll(body), nil, widget.DangerImportance,
		func(func()) []fyne.CanvasObject { return []fyne.CanvasObject{c.cancel, c.confirm} })
	w.networkConfirm = c
	showAutoHeightModal(w.window, c.shown, body, modalReadWidth, opener, nil,
		func() { w.networkConfirm = nil })
	w.window.Canvas().Focus(c.entry)
}

// showCommands lists the commands of the selected network, without running any.
func (d *networkDialog) showCommands(opener fyne.Focusable) {
	network, found := d.find(d.selected)
	if !found {
		return
	}
	content := container.NewVBox(sectionTitle("List"), codeStrip(networkListCommand))
	if command, ok := lima.NetworkCommand(lima.NetworkRequest{Name: network.Name, Action: lima.ActionDelete}); ok {
		content.Add(sectionTitle(string(lima.ActionDelete)))
		content.Add(codeStrip(command))
	}
	d.window.showReadingModal(commandsDialogTitle+" for network "+network.Name, "Equivalent limactl network commands", content, opener)
}

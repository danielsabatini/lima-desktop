package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// networkCreateForm is the form of New network, shown in place of the details.
// It creates user-v2 networks, the only ones that need no root. Its buttons stay
// in view while the fields scroll.
type networkCreateForm struct {
	content                    fyne.CanvasObject
	nameProblem, subnetProblem *widget.Label
	// gateway shows the address that Lima gives the gateway; it cannot be
	// changed.
	gateway *widget.Entry
	fields  *fyne.Container
	copy    *widget.Button
}

func (d *networkDialog) newCreateForm() *networkCreateForm {
	form := &networkCreateForm{
		nameProblem:   problemLabel(widget.DangerImportance),
		subnetProblem: problemLabel(widget.DangerImportance),
		gateway:       widget.NewEntry(),
	}
	form.gateway.Disable()
	changed := func(string) { d.updateCreate() }
	entry := func() *confirmEntry {
		field := newConfirmEntry(d.close)
		field.OnChanged = changed
		return field
	}
	d.createName, d.createSubnet = entry(), entry()
	d.createSubnet.SetPlaceHolder("10.0.0.0/24")
	d.createCommand = newCommandLabel()
	form.copy = NewCopyButton(func() string { return d.createCommand.Text })
	d.createCancel = newKeyButton("Cancel", nil, d.showSelection, d.close)
	d.createCancel.Importance = widget.LowImportance
	d.createConfirm = newKeyButton(string(lima.ActionCreate), nil, d.submitCreate, d.close)
	d.createConfirm.Importance = widget.HighImportance

	note := problemLabel(widget.MediumImportance)
	setProblem(note, userV2Description+"\n"+privilegedByCLINote)
	form.fields = container.NewVBox(
		titled(captionLabel("Name"), d.createName), form.nameProblem,
		titled(captionLabel("Subnet (CIDR)"), d.createSubnet), form.subnetProblem,
		titled(captionLabel(gatewayByLimaTitle), form.gateway),
		note,
		commandBox(d.createCommand, form.copy),
	)
	form.content = container.NewBorder(nil,
		container.NewHBox(layout.NewSpacer(), d.createCancel, d.createConfirm), nil, nil, modalScroll(form.fields))
	return form
}

// showCreate opens the form of a new network.
func (d *networkDialog) showCreate() {
	if !d.listed {
		return
	}
	d.setHeader("New user-v2 network", "User-mode network without root privileges")
	d.createName.SetText("")
	d.createSubnet.SetText("")
	d.updateCreate()
	d.showPart(d.create.content)
	d.window.window.Canvas().Focus(d.createName)
}

// createRequest returns the creation asked for and what is wrong with it.
func (d *networkDialog) createRequest() (request lima.NetworkRequest, nameProblem, subnetProblem string, valid bool) {
	name := strings.TrimSpace(d.createName.Text)
	nameProblem = inventory.CheckNetworkName(name, d.networks)
	request = lima.NetworkRequest{Name: name, Action: lima.ActionCreate, Subnet: strings.TrimSpace(d.createSubnet.Text)}
	subnetProblem = inventory.CheckNetworkSubnet(request.Subnet, d.networks)
	_, complete := lima.NetworkCommand(request)
	return request, nameProblem, subnetProblem, d.listed && complete && nameProblem == "" && subnetProblem == ""
}

func (d *networkDialog) updateCreate() {
	request, nameProblem, subnetProblem, valid := d.createRequest()
	form := d.create
	setProblem(form.nameProblem, nameProblem)
	setProblem(form.subnetProblem, subnetProblem)
	gateway := ""
	// Shown only for a subnet that can be used.
	if subnet, err := lima.ParseSubnetCIDR(request.Subnet); err == nil && subnetProblem == "" {
		gateway = lima.UserV2Gateway(subnet).String()
	}
	form.gateway.SetText(gateway)
	command := noNetworkCommand
	switch {
	case valid:
		command, _ = lima.NetworkCommand(request)
	case nameProblem != "" || subnetProblem != "":
		command = incompleteCommand
	}
	d.createCommand.SetText(command)
	setEnabled(&d.createConfirm.Button, valid)
	setEnabled(form.copy, valid)
	form.fields.Refresh()
}

func (d *networkDialog) submitCreate() {
	request, _, _, valid := d.createRequest()
	if !valid {
		return
	}
	d.close()
	d.window.changeNetwork(request)
}

package ui

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	networksDialogTitle = "Networks"

	readingNetworks      = "Reading networks…"
	noNetworks           = "No user-v2 networks yet."
	otherNetworksNote    = "Networks of other modes are managed with the Lima CLI."
	selectNetworkMessage = "Select a network to see its details"
	noNetworkCommand     = "Type a name to see the command."
	networkAttachNote    = "To use it, choose it as the Lima connection in Edit while the instance is stopped."

	defaultNetworkKind = "Default"
	customNetworkKind  = "Custom"
	subnetTitle        = "Subnet"
	gatewayTitle       = "Gateway and DNS"
	gatewayByLimaTitle = "Gateway and DNS (set by Lima)"

	privilegedByCLINote = "Lima Desktop creates and connects user-v2 networks only. The shared, host and bridged " +
		"modes need root privileges set up outside the application (limactl sudoers); use the Lima CLI for them."
)

// userV2Description tells what a user-v2 network does.
const userV2Description = "User-mode network without root privileges. Instances on the same user-v2 network " +
	"reach each other as lima-<instance>.internal. Replaces the default user-mode network."

// managedNetwork reports a network that the application shows and changes: a
// user-v2 one. The others need root and belong to the Lima CLI (research R11).
func managedNetwork(network lima.Network) bool {
	return network.Mode == lima.NetworkModeUserV2
}

// networkDialog is the Network Manager: the networks of Lima on the left and, on
// the right, the details of the selected one or the form of a new one. Like the
// Disk Manager, it reads the networks when it opens and when asked, and
// confirming an action closes it and hands the operation to the Activity area.
type networkDialog struct {
	window *Window
	shown  *dialog.CustomDialog
	closer *keyButton

	newNetwork, refresh *keyButton
	listBox             *fyne.Container
	rows                map[string]*keyButton
	noneLabel, others   *widget.Label
	// column holds the list and its notes, laid out again when they change.
	column *fyne.Container

	// right shows one of its parts at a time.
	right   *fyne.Container
	message *widget.Label
	failure *problemView
	details fyne.CanvasObject
	create  *networkCreateForm

	// networks are all those of Lima, meaningful once the listing succeeded:
	// the hidden ones still count against names and subnets.
	networks []lima.Network
	listed   bool
	selected string

	title, status               *widget.Label
	subnet, gateway, configured *widget.Label
	info                        *widget.Label
	remove, cli, createConfirm  *keyButton
	createCancel                *keyButton
	createName, createSubnet    *confirmEntry
	createCommand               *widget.Label
}

// showNetworks opens the Network Manager.
func (w *Window) showNetworks(opener fyne.Focusable) {
	if w.networking != nil || w.list == nil || w.creator.networks.List == nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	d := &networkDialog{window: w, rows: map[string]*keyButton{}}
	w.networking = d

	d.closer = newKeyButton("Close", theme.CancelIcon(), d.close, d.close)
	d.shown = dialog.NewCustomWithoutButtons(networksDialogTitle, d.newContent(), w.window)
	d.shown.SetButtons([]fyne.CanvasObject{d.closer})
	showSizedDialog(w.window, d.shown, fyne.NewSize(disksDialogWidth, disksDialogHeight), opener, nil,
		func() { w.networking = nil })
	d.load()
}

func (d *networkDialog) newContent() fyne.CanvasObject {
	d.newNetwork = newKeyButton("New network", theme.ContentAddIcon(), d.showCreate, d.close)
	d.newNetwork.Importance = widget.HighImportance
	d.refresh = newKeyButton("", theme.ViewRefreshIcon(), d.load, d.close)
	d.noneLabel = widget.NewLabel(noNetworks)
	d.noneLabel.Hide()
	d.others = wrappedCaption(otherNetworksNote)
	d.others.Hide()
	d.listBox = container.NewVBox()
	d.column = container.NewVBox(d.noneLabel, d.listBox, d.others)
	left := container.NewBorder(
		container.NewBorder(nil, nil, nil, d.refresh, d.newNetwork), nil, nil, nil,
		container.NewVScroll(d.column))
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSize(disksListWidth, 0))
	nav := container.NewBorder(nil, nil, nil, widget.NewSeparator(), container.NewStack(spacer, left))

	d.message = wrappedLabel(readingNetworks)
	d.failure = newProblemView("", d.load)
	d.failure.message.Importance = widget.DangerImportance
	d.details = container.NewVScroll(container.NewPadded(d.newDetails()))
	d.create = d.newCreateForm()
	d.right = container.NewStack(container.NewCenter(d.message), d.failure.content, d.details, d.create.content)
	d.showPart(d.right.Objects[0])
	return container.NewBorder(nil, nil, nav, nil, d.right)
}

// showPart displays one part of the right side and hides the others.
func (d *networkDialog) showPart(part fyne.CanvasObject) {
	for _, other := range d.right.Objects {
		setVisible(other, other == part)
	}
	d.right.Refresh()
}

func (d *networkDialog) showMessage(text string) {
	d.message.SetText(text)
	d.showPart(d.right.Objects[0])
}

func (d *networkDialog) close() {
	if confirm := d.window.networkConfirm; confirm != nil {
		confirm.close()
	}
	d.shown.Hide()
}

// load reads the networks away from the interface. A failed reading shows the
// failure, never an empty list.
func (d *networkDialog) load() {
	w := d.window
	list := w.creator.networks.List
	d.listed = false
	d.showMessage(readingNetworks)
	d.update()
	w.run(func(ctx context.Context) func() {
		networks, err := list(ctx)
		return func() {
			// The dialog may have been closed meanwhile.
			if w.networking == d {
				d.present(networks, err)
			}
		}
	})
}

func (d *networkDialog) present(networks []lima.Network, err error) {
	if err != nil {
		d.fail(err)
		return
	}
	d.networks, d.listed = networks, true
	d.rebuildRows()
	if _, found := d.find(d.selected); !found {
		d.selected = ""
	}
	d.update()
	d.showSelection()
	d.window.window.Canvas().Focus(d.newNetwork)
}

func (d *networkDialog) fail(err error) {
	message := err.Error()
	var structured *lima.Error
	if errors.As(err, &structured) {
		message = FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	d.failure.message.SetText(message)
	d.rebuildRows()
	d.update()
	d.showPart(d.failure.content)
}

// find returns a network that the dialog shows.
func (d *networkDialog) find(name string) (lima.Network, bool) {
	for _, network := range d.networks {
		if network.Name == name && managedNetwork(network) {
			return network, true
		}
	}
	return lima.Network{}, false
}

// view is what the rules need to know about the instances, now.
func (d *networkDialog) view(network lima.Network) inventory.NetworkView {
	w := d.window
	snapshot := w.store.Snapshot()
	return inventory.NetworkView{
		Instances: snapshot.Instances,
		// A listing that failed proves nothing about who uses a network.
		InstancesKnown: snapshot.Loaded && snapshot.Err == nil,
		NetworkActive:  w.tracker.ActiveNetwork(network.Name),
	}
}

func (d *networkDialog) availability(network lima.Network) inventory.Availability {
	return inventory.CheckNetworkAction(d.window.env, network, d.view(network), lima.ActionDelete)
}

// update enables what the state of the dialog allows.
func (d *networkDialog) update() {
	setEnabled(&d.newNetwork.Button, d.listed)
	shown := slices.ContainsFunc(d.networks, managedNetwork)
	setVisible(d.noneLabel, d.listed && !shown)
	setVisible(d.others, d.listed && slices.ContainsFunc(d.networks, func(n lima.Network) bool { return !managedNetwork(n) }))
	d.column.Refresh()
}

func (d *networkDialog) rebuildRows() {
	d.rows = map[string]*keyButton{}
	d.listBox.Objects = nil
	if !d.listed {
		d.listBox.Refresh()
		return
	}
	for _, network := range d.networks {
		if !managedNetwork(network) {
			continue
		}
		name := network.Name
		row := newKeyButton(name, nil, func() { d.selectNetwork(name) }, d.close)
		row.Alignment = widget.ButtonAlignLeading
		row.Importance = widget.LowImportance
		d.rows[name] = row
		summary := captionLabel(network.Subnet())
		summary.Truncation = fyne.TextTruncateEllipsis
		d.listBox.Add(container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()/2), row, summary))
	}
	d.listBox.Refresh()
}

// selectNetwork shows the details of a network.
func (d *networkDialog) selectNetwork(name string) {
	if _, found := d.find(name); !found {
		return
	}
	d.selected = name
	d.showSelection()
}

func (d *networkDialog) showSelection() {
	for name, row := range d.rows {
		row.Importance = widget.LowImportance
		if name == d.selected {
			row.Importance = widget.MediumImportance
		}
		row.Refresh()
	}
	network, found := d.find(d.selected)
	if !found {
		d.showMessage(selectNetworkMessage)
		return
	}
	d.fillDetails(network)
	d.showPart(d.details)
}

func (d *networkDialog) newDetails() fyne.CanvasObject {
	label := func() *widget.Label {
		value := widget.NewLabel("")
		value.Selectable = true
		value.SizeName = sizeDetailText
		value.TextStyle = fyne.TextStyle{Bold: true}
		value.Wrapping = fyne.TextWrapBreak
		return value
	}
	d.title = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	d.title.SizeName = theme.SizeNameHeadingText
	d.title.Truncation = fyne.TextTruncateEllipsis
	d.status = widget.NewLabel("")
	d.subnet, d.gateway, d.configured = label(), label(), label()
	d.info = wrappedLabel("")
	d.info.SizeName = theme.SizeNameCaptionText

	d.remove = newKeyButton(string(lima.ActionDelete), theme.DeleteIcon(), nil, d.close)
	d.remove.OnTapped = func() { d.confirmDelete(&d.remove.Button) }
	d.remove.Importance = widget.DangerImportance
	d.cli = newKeyButton(commandsLabel, theme.ComputerIcon(), nil, d.close)
	d.cli.OnTapped = func() { d.showCommands(&d.cli.Button) }

	field := func(title string, value *widget.Label) fyne.CanvasObject {
		return tightBox(captionLabel(title), value)
	}
	return container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewCenter(d.status), d.title),
		container.NewHBox(d.remove, layout.NewSpacer(), d.cli),
		// Every network shown is user-v2, and its kind is in the title; the
		// netmask is the length of the subnet.
		container.NewGridWithColumns(3, field(subnetTitle, d.subnet), field(gatewayTitle, d.gateway),
			field("Configured on", d.configured)),
		newFrame(container.NewVBox(sectionTitle("Network information"), d.info)),
	)
}

func (d *networkDialog) fillDetails(network lima.Network) {
	kind := customNetworkKind
	if network.BuiltIn() {
		kind = defaultNetworkKind
	}
	d.title.SetText(network.Name)
	d.status.SetText(kind)
	d.subnet.SetText(orNotAvailable(network.Subnet()))
	gateway := ""
	if subnet, err := lima.ParseSubnetCIDR(network.Subnet()); err == nil {
		gateway = lima.UserV2Gateway(subnet).String()
	}
	d.gateway.SetText(orNotAvailable(gateway))
	d.configured.SetText(networkUsersText(network, d.view(network)))

	notes := []string{userV2Description}
	available := d.availability(network)
	setEnabled(&d.remove.Button, available.Allowed)
	if !available.Allowed {
		notes = append(notes, string(lima.ActionDelete)+": "+available.Reason+".")
	}
	setEnabled(&d.cli.Button, lima.ValidateName(network.Name) == nil)
	notes = append(notes, networkAttachNote)
	d.info.SetText(strings.Join(notes, "\n"))
}

// networkUsersText names the instances connected to a network.
func networkUsersText(network lima.Network, view inventory.NetworkView) string {
	if !view.InstancesKnown {
		return notAvailable
	}
	if names := inventory.NetworkInstances(network.Name, view.Instances); len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return noneText
}

// changeNetwork runs a network command as an operation tracked by Activity.
func (w *Window) changeNetwork(request lima.NetworkRequest) {
	networks := w.creator.networks
	if w.list == nil || networks.Run == nil || networks.List == nil {
		return
	}
	w.launch(inventory.Request{
		Env: w.env, Target: inventory.TargetNetwork, Action: request.Action, Name: request.Name, List: w.list,
		Networks: networks.List, Network: request,
		Run: func(ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc) (lima.Diagnostic, error) {
			return networks.Run(ctx, request, progress)
		},
	})
}

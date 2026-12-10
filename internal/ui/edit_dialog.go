package ui

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	saveLabel            = "Save"
	editDialogTitle      = "Edit instance"
	editDialogHeight     = 500
	noChangesCommand     = "Make a change above to see the command."
	protectedRenameNote  = "Protected instances cannot be renamed. Use Unprotect first."
	unknownShareNote     = "Shared folders are unknown for this instance."
	replaceMountsNote    = "Changing this replaces the custom folders currently shared with this instance."
	diskOnlyGrowsLabel   = "The disk can only grow."
	displayNote          = "Open it with Display while the instance runs. The guest needs a desktop and a graphics driver."
	displayNoteVZ        = "Lima opens the window of the display when the instance starts. The guest needs a desktop and a graphics driver."
	additionalDisksLabel = "Additional disks"
	diskFormatNote       = "A new empty disk is formatted as ext4 and mounted at /mnt/lima-<name> by default."
	diskReadFailure      = "The disks could not be read. The disks of the instance stay as they are."
	noLimaDisks          = "No Lima disks yet. Create one in Disks first."
	unknownDisksNote     = "The disks of this instance are unknown, so they cannot be changed here."
	readingEditNetworks  = "Reading networks…"
	networkEditNote      = "Instances on the same user-v2 network reach each other. Other networks are " +
		"connected with the Lima CLI and are only listed here to be disconnected."
	networkReadFailure  = "The networks could not be read. The networks of the instance stay as they are."
	unknownNetworksNote = "The networks of this instance are unknown, so they cannot be changed here."
	disksSectionLabel   = "Disks"
	rootDiskLabel       = "Root disk (boot)"
	rootDiskNote        = "Always attached. Change its size in General."
	limaConnectionLabel = "Lima connection (eth0)"
	limaConnectionNote  = "Used by Lima for SSH and port forwarding. The default user-mode network " +
		"or a user-v2 network."
	additionalNetworksLabel = "Other networks (connected with the Lima CLI)"
)

// editDialog changes name, resources and home sharing of a stopped instance.
type editDialog struct {
	window       *Window
	instance     lima.Instance
	shown        *modalDialog
	sections     *keyList
	form         *fyne.Container
	host         inventory.HostResources
	minDisk      int
	initialShare bool
	customMounts bool
	ready        bool

	name                         *confirmEntry
	nameProblem, nameNote        *widget.Label
	cpus, memory, disk           *confirmEntry
	cpusTitle, memoryTitle       *widget.Label
	diskTitle                    *widget.Label
	resourceProblem, diskWarning *widget.Label
	share                        *keyCheck
	shareReason, replaceWarning  *widget.Label
	// display turns the graphical display of Lima on or off: VNC for QEMU and its
	// own window for vz. displayOffered is false for a driver without one.
	display        *keyCheck
	displayNote    *widget.Label
	displayOffered bool
	// diskChecks are the additional disks, in the order shown. disks are those of
	// Lima, and disksListed tells that they were read: without it nothing is known
	// to attach or detach.
	diskChecks  []*keyCheck
	diskNames   []string
	disksBox    *fyne.Container
	diskProblem *widget.Label
	disks       []lima.Disk
	disksListed bool
	// networkChecks and the rest do for the networks what the above does for
	// the disks.
	networkChecks  []*keyCheck
	networkNames   []string
	networksBox    *fyne.Container
	networkProblem *widget.Label
	networksListed bool
	// primary chooses the network of eth0; primaryNames maps its options to the
	// names of the networks, "" being the default user-mode one.
	primary        *keySelect
	primaryNames   map[string]string
	initialPrimary string
	networkModes   map[string]lima.NetworkMode
	primaryProblem *widget.Label
	// rootDisk shows the boot disk, which is always attached.
	rootDisk        *keyCheck
	command         *widget.Label
	copy            *widget.Button
	confirm, cancel *keyButton
}

// showEdit opens the edit dialog for a stopped instance.
func (w *Window) showEdit(name string, opener fyne.Focusable) {
	if w.editing != nil || w.list == nil || w.creator.edit == nil {
		return
	}
	instances := w.store.Snapshot().Instances
	index := slices.IndexFunc(instances, func(instance lima.Instance) bool { return instance.Name == name })
	if index < 0 || !w.check(instances[index], lima.ActionEdit).Allowed {
		return
	}

	d := &editDialog{window: w, instance: instances[index]}
	w.editing = d

	d.cancel = newKeyButton("Cancel", nil, d.close, d.close)
	d.cancel.Importance = widget.LowImportance
	d.confirm = newKeyButton(saveLabel, nil, d.submit, d.close)
	d.confirm.Importance = widget.HighImportance
	d.confirm.Disable()

	d.form = d.newForm()
	title, subtitle := modalTitle("")
	sections := []modalSection{
		{name: "General", summary: "Name, allocated resources and graphical display"},
		{name: "Storage", summary: "Shared folders, root disk and additional Lima disks"},
		{name: networksTitle, summary: "Lima connection (eth0) and additional networks"},
		{name: "CLI command", summary: "Equivalent command for the pending changes"},
	}
	d.sections = modalSectionList(sections, title, subtitle, d.form, d.close)
	sidebar := modalSidebar(editDialogTitle, d.instance.Name+" · "+string(d.instance.State), settingsSectionWidth, d.sections)
	var footerNote fyne.CanvasObject
	if d.instance.Protected {
		footerNote = wrappedCaption(protectedRenameNote)
	}
	d.shown = buildModal(w.window, modalOptions{
		title: title, subtitle: subtitle, body: d.form, sidebar: sidebar,
		tone: widget.MediumImportance, footerNote: footerNote,
		actions: func(func()) []fyne.CanvasObject { return []fyne.CanvasObject{d.cancel, d.confirm} },
	})
	showSizedDialog(w.window, d.shown, fyne.NewSize(disksDialogWidth, editDialogHeight), opener, nil,
		func() { w.editing = nil })
	d.load()
}

func (d *editDialog) newForm() *fyne.Container {
	changed := func(string) { d.update() }
	field := func() *confirmEntry {
		entry := newConfirmEntry(d.close)
		entry.OnChanged = changed
		return entry
	}
	d.name, d.cpus, d.memory, d.disk = field(), field(), field(), field()
	d.nameProblem = problemLabel(widget.DangerImportance)
	d.nameNote = problemLabel(widget.WarningImportance)
	d.cpusTitle, d.memoryTitle, d.diskTitle = captionLabel(""), captionLabel(""), captionLabel("")
	d.resourceProblem = problemLabel(widget.DangerImportance)
	d.diskWarning = problemLabel(widget.WarningImportance)

	d.share = newKeyCheck("", func(bool) { d.update() }, d.close)
	d.display = newKeyCheck("", func(bool) { d.update() }, d.close)
	d.displayNote = problemLabel(widget.MediumImportance)
	if d.instance.VMType == "vz" {
		setProblem(d.displayNote, displayNoteVZ)
	} else {
		setProblem(d.displayNote, displayNote)
	}
	d.disksBox = container.NewVBox()
	d.diskProblem = problemLabel(widget.WarningImportance)
	d.networksBox = container.NewVBox(captionLabel(readingEditNetworks))
	d.networkProblem = problemLabel(widget.WarningImportance)
	d.primaryProblem = problemLabel(widget.DangerImportance)
	d.rootDisk = newKeyCheck(rootDiskLabel, nil, d.close)
	d.rootDisk.SetChecked(true)
	d.rootDisk.Disable()
	d.shareReason = problemLabel(widget.WarningImportance)
	d.replaceWarning = problemLabel(widget.WarningImportance)
	setProblem(d.replaceWarning, "")

	d.command = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	d.command.Selectable = true
	d.command.Wrapping = fyne.TextWrapBreak
	d.copy = NewCopyButton(func() string { return d.command.Text })

	resources := container.New(columns{},
		titled(d.cpusTitle, d.cpus),
		titled(d.memoryTitle, d.memory),
		titled(d.diskTitle, d.disk))
	general := []fyne.CanvasObject{titled(captionLabel("Name"), d.name), d.nameProblem, d.nameNote,
		resources, captionLabel(diskOnlyGrowsLabel), d.resourceProblem, d.diskWarning}
	if label, offered := inventory.DisplayOption(d.instance); offered {
		d.displayOffered = true
		general = append(general, widget.NewSeparator(), container.NewBorder(nil, nil, nil,
			container.NewCenter(d.display), compactBox(sectionTitle(label), d.displayNote)))
	}
	shareRow := settingRow(shareLabel, "By default the instance cannot access files from this computer", d.share)
	return container.NewStack(
		modalFormPage(general...),
		modalFormPage(shareRow, d.shareReason, d.replaceWarning, widget.NewSeparator(),
			sectionTitle(disksSectionLabel), d.rootDisk, captionLabel(rootDiskNote),
			captionLabel(additionalDisksLabel), d.disksBox, d.diskProblem),
		modalFormPage(d.networksBox, d.networkProblem, d.primaryProblem),
		modalFormPage(captionLabel(equivalentCommand), modalCommandField(d.command, d.copy)),
	)
}

func (d *editDialog) load() {
	w := d.window
	env, host, disks := w.env, w.creator.host, w.creator.disks.List
	networks := w.creator.networks.List
	w.run(func(ctx context.Context) func() {
		measured := host(env)
		// Without a reading of the disks, nothing is known to attach or detach.
		var listed []lima.Disk
		err := errors.New("the disks cannot be listed")
		if disks != nil {
			listed, err = disks(ctx)
		}
		var available []lima.Network
		networkErr := errors.New("the networks cannot be listed")
		if networks != nil {
			available, networkErr = networks(ctx)
		}
		return func() {
			if w.editing == d {
				d.fill(measured)
				d.showNetworks(available, networkErr)
				d.showDisks(listed, err)
			}
		}
	})
}

// showDisks offers the disks of Lima, those the instance attaches checked. A
// disk that the instance attaches and Lima no longer has is shown as missing, so
// that it can be detached.
func (d *editDialog) showDisks(listed []lima.Disk, err error) {
	d.diskChecks, d.diskNames, d.disks, d.disksListed = nil, nil, nil, err == nil
	d.disksBox.Objects = nil
	setProblem(d.diskProblem, "")
	defer func() {
		d.disksBox.Refresh()
		d.update()
	}()
	switch {
	case err != nil:
		setProblem(d.diskProblem, diskReadFailure)
		return
	case !d.instance.AdditionalDisksKnown:
		d.disksListed = false
		setProblem(d.diskProblem, unknownDisksNote)
	}
	d.disks = listed
	attached := map[string]bool{}
	for _, disk := range d.instance.AdditionalDisks {
		attached[disk.Name] = true
	}
	add := func(name, label string) {
		note, blocked := d.diskNote(name, attached[name])
		if note != "" {
			label += " (" + note + ")"
		}
		check := newKeyCheck(label, func(bool) { d.update() }, d.close)
		check.SetChecked(attached[name])
		if blocked || !d.instance.AdditionalDisksKnown {
			check.Disable()
		}
		d.diskChecks = append(d.diskChecks, check)
		d.diskNames = append(d.diskNames, name)
		d.disksBox.Add(check)
	}
	for _, disk := range listed {
		add(disk.Name, disk.Name)
		delete(attached, disk.Name)
	}
	for _, disk := range d.instance.AdditionalDisks {
		if attached[disk.Name] {
			add(disk.Name, disk.Name+" (missing)")
			delete(attached, disk.Name)
		}
	}
	if len(d.diskChecks) == 0 {
		d.disksBox.Add(wrappedLabel(noLimaDisks))
		return
	}
	d.disksBox.Add(captionLabel(diskFormatNote))
}

// showNetworks offers the connection of Lima (eth0), the default user-mode
// network or a user-v2 one, and the other networks the instance has. Without knowing both the networks
// and the instance, nothing is offered, so nothing changes.
func (d *editDialog) showNetworks(listed []lima.Network, err error) {
	d.networkChecks, d.networkNames, d.networksListed = nil, nil, false
	d.primary, d.primaryNames, d.networkModes = nil, nil, nil
	d.networksBox.Objects = nil
	setProblem(d.networkProblem, "")
	defer d.networksBox.Refresh()
	switch {
	case err != nil:
		setProblem(d.networkProblem, networkReadFailure)
		return
	case !d.instance.NetworksKnown:
		setProblem(d.networkProblem, unknownNetworksNote)
		return
	}
	d.networkModes = map[string]lima.NetworkMode{}
	for _, network := range listed {
		d.networkModes[network.Name] = network.Mode
	}
	current, known := inventory.PrimaryNetwork(d.instance, d.networkModes)
	if !known {
		setProblem(d.networkProblem, unknownNetworksNote)
		return
	}
	d.networksListed = true
	d.initialPrimary = current
	d.addPrimary(listed, current)

	// With nothing selected, the changes are all the networks connected.
	_, connected := inventory.NetworkChanges(d.instance, nil)
	// The other networks are connected with the Lima CLI: they are only
	// offered to be disconnected, for example when they keep the instance from
	// starting.
	var others []string
	for _, name := range connected {
		if name != current {
			others = append(others, name)
		}
	}
	if len(others) > 0 {
		d.networksBox.Add(captionLabel(additionalNetworksLabel))
	}
	for _, name := range others {
		label := name
		switch mode, found := d.networkModes[name]; {
		case !found:
			label += " (missing)"
		case mode == lima.NetworkModeUserV2:
			label += " (another user-v2: Lima cannot start with it)"
		default:
			label += " (" + string(mode) + ")"
		}
		check := newKeyCheck(label, func(bool) { d.update() }, d.close)
		check.SetChecked(true)
		if lima.ValidateName(name) != nil {
			check.Disable()
		}
		d.networkChecks = append(d.networkChecks, check)
		d.networkNames = append(d.networkNames, name)
		d.networksBox.Add(check)
	}
	note := captionLabel(networkEditNote)
	note.Wrapping = fyne.TextWrapWord
	d.networksBox.Add(note)
}

// addPrimary offers the networks that can be the connection of Lima: the default
// user-mode one and each user-v2 network.
func (d *editDialog) addPrimary(listed []lima.Network, current string) {
	d.primaryNames = map[string]string{defaultUserModeNetwork: ""}
	options := []string{defaultUserModeNetwork}
	selected := defaultUserModeNetwork
	for _, network := range listed {
		if network.Mode != lima.NetworkModeUserV2 || lima.ValidateName(network.Name) != nil {
			continue
		}
		// Every option is a user-v2 network: only the name and the subnet tell
		// them apart.
		label := network.Name + " (" + network.Subnet() + ")"
		d.primaryNames[label] = network.Name
		options = append(options, label)
		if network.Name == current {
			selected = label
		}
	}
	d.primary = newKeySelect(nil, d.close)
	d.primary.Options = options
	d.primary.SetSelected(selected)
	d.primary.OnChanged = func(string) { d.update() }
	d.networksBox.Add(titled(captionLabel(limaConnectionLabel), d.primary))
	note := captionLabel(limaConnectionNote)
	note.Wrapping = fyne.TextWrapWord
	d.networksBox.Add(note)
}

// selectedPrimary is the user-v2 network chosen for eth0, or "" for the default
// user-mode network.
func (d *editDialog) selectedPrimary() string {
	if d.primary == nil {
		return d.initialPrimary
	}
	return d.primaryNames[d.primary.Selected]
}

// additionalNetworks are the names of the other networks that the user keeps
// connected.
func (d *editDialog) additionalNetworks() []string {
	var names []string
	for i, check := range d.networkChecks {
		if check.Checked {
			names = append(names, d.networkNames[i])
		}
	}
	return names
}

// selectedNetworks are all the networks that the user wants connected.
func (d *editDialog) selectedNetworks() []string {
	names := d.additionalNetworks()
	if primary := d.selectedPrimary(); primary != "" {
		names = append([]string{primary}, names...)
	}
	return names
}

// networkSelectionProblem explains a choice of networks that Lima would not
// follow, or returns "".
func (d *editDialog) networkSelectionProblem() string {
	if !d.networksListed {
		return ""
	}
	return inventory.PrimaryChangeProblem(d.instance, d.networkModes, d.selectedPrimary(), d.additionalNetworks())
}

// diskNote tells what is wrong with a disk, and whether it cannot be checked. A
// disk already attached can always be detached.
func (d *editDialog) diskNote(disk string, attached bool) (note string, blocked bool) {
	w := d.window
	snapshot := w.store.Snapshot()
	known := snapshot.Loaded && snapshot.Err == nil
	reason := inventory.AttachBlock(disk, d.instance.Name, snapshot.Instances, known, w.env.LimaVersion)
	if !attached {
		return reason, reason != ""
	}
	if others := inventory.AttachedElsewhere(disk, d.instance.Name, snapshot.Instances); len(others) > 0 {
		return "also attached to " + strings.Join(others, ", "), false
	}
	if inventory.DiskNameRisky(disk, w.env.LimaVersion) {
		return reason, false
	}
	return "", false
}

// selectedDisks are the names of the disks that the user wants attached.
func (d *editDialog) selectedDisks() []string {
	var names []string
	for i, check := range d.diskChecks {
		if check.Checked {
			names = append(names, d.diskNames[i])
		}
	}
	return names
}

func (d *editDialog) fill(host inventory.HostResources) {
	d.host = host
	d.minDisk = inventory.MinimumDisk(d.instance.Resources.Disk)
	d.rootDisk.SetText(rootDiskText(d.instance))
	cpus, mem, disk := inventory.EditDefaults(d.instance, host)
	d.name.SetText(d.instance.Name)
	if d.instance.Protected {
		d.name.Disable()
		setProblem(d.nameNote, protectedRenameNote)
	}
	d.cpusTitle.SetText("CPUs " + limitText(host.CPUs))
	d.memoryTitle.SetText("Memory GiB " + limitText(host.MemoryGiB))
	d.diskTitle.SetText("Disk GiB (" + strconv.Itoa(d.minDisk) + " or more)")
	d.cpus.SetText(strconv.Itoa(cpus))
	d.memory.SetText(strconv.Itoa(mem))
	d.disk.SetText(strconv.Itoa(disk))

	d.initialShare, d.customMounts = inventory.ShareState(d.instance)
	d.share.SetChecked(d.initialShare)
	d.display.SetChecked(inventory.DisplayChecked(d.instance))
	if inventory.DisplayIsOther(d.instance) && d.displayOffered {
		instead := "VNC"
		if d.instance.VMType == "vz" {
			instead = "the window of Lima"
		}
		setProblem(d.displayNote, "This instance uses another display ("+d.instance.Display+
			"). Check the box to use "+instead+" instead.")
	}
	switch {
	case !d.instance.MountsKnown:
		d.share.Disable()
		setProblem(d.shareReason, unknownShareNote)
	case !lima.Shareable(d.window.services.Home):
		d.share.Disable()
		setProblem(d.shareReason, unshareableHome)
	}
	d.ready = true
	d.update()
	if !d.form.Objects[0].Visible() {
		return
	}
	if d.instance.Protected {
		d.window.window.Canvas().Focus(d.cpus)
	} else {
		d.window.window.Canvas().Focus(d.name)
	}
}

func (d *editDialog) request() (
	request lima.EditRequest, nameProblem string, problems []string, diskGiB int, valid, changed bool,
) {
	newName := strings.TrimSpace(d.name.Text)
	if !d.instance.Protected {
		nameProblem = inventory.CheckEditName(
			d.instance.Name, newName, d.window.store.Snapshot().Instances, d.window.tracker.Active(newName),
		)
	}
	cpus, mem, disk, problems := inventory.ParseEditResources(d.cpus.Text, d.memory.Text, d.disk.Text, d.minDisk, d.host)
	if nameProblem != "" || len(problems) > 0 {
		return lima.EditRequest{}, nameProblem, problems, disk, false, false
	}
	request, changed = inventory.BuildEditRequest(
		d.instance, d.host, cpus, mem, disk, d.share.Checked, d.window.services.Home,
	)
	if !d.instance.Protected && newName != d.instance.Name {
		request.NewName = newName
		changed = true
	}
	if display := inventory.DisplayChange(d.instance, d.display.Checked); display != "" {
		request.Display = display
		changed = true
	}
	if d.disksListed {
		attach, detach := inventory.DiskChanges(d.instance, d.selectedDisks())
		if len(attach)+len(detach) > 0 {
			request.AttachDisks, request.DetachDisks = attach, detach
			changed = true
		}
	}
	if d.networksListed && d.networkSelectionProblem() == "" {
		attach, detach := inventory.NetworkChanges(d.instance, d.selectedNetworks())
		if len(attach)+len(detach) > 0 {
			request.AttachNetworks, request.DetachNetworks = attach, detach
			changed = true
		}
	}
	return request, "", nil, disk, changed && d.networkSelectionProblem() == "", changed
}

func (d *editDialog) update() {
	if !d.ready {
		return
	}
	request, nameProblem, problems, disk, valid, changed := d.request()
	setProblem(d.nameProblem, nameProblem)
	setProblem(d.resourceProblem, strings.Join(problems, "\n"))
	setProblem(d.diskWarning, inventory.DiskWarning(disk, d.host))
	replaceWarning := ""
	if d.customMounts && d.share.Checked != d.initialShare {
		replaceWarning = replaceMountsNote
	}
	setProblem(d.replaceWarning, replaceWarning)
	networkProblem := d.networkSelectionProblem()
	setProblem(d.primaryProblem, networkProblem)

	command := noChangesCommand
	switch {
	case nameProblem != "" || len(problems) > 0 || networkProblem != "":
		command = incompleteCommand
	case changed:
		if formatted, ok := lima.EditCommand(request); ok {
			command = formatted
		} else {
			command = incompleteCommand
			valid = false
		}
	}
	d.command.SetText(command)
	setEnabled(&d.confirm.Button, valid)
	setEnabled(d.copy, valid)
	d.form.Refresh()
}

func (d *editDialog) close() {
	d.shown.Hide()
}

func (d *editDialog) submit() {
	request, _, _, _, valid, _ := d.request()
	if !d.ready || !valid {
		return
	}
	d.close()
	d.window.editInstance(request, d.instance)
}

// editInstance runs limactl edit (or limactl rename when NewName is set) as an
// operation tracked by Activity.
func (w *Window) editInstance(request lima.EditRequest, original lima.Instance) {
	edit := w.creator.edit
	if w.list == nil || edit == nil || w.tracker.Active(request.Name) {
		return
	}
	action := lima.ActionEdit
	if request.NewName != "" {
		action = lima.ActionRename
	}
	w.launch(inventory.Request{
		Env: w.env, Action: action, Name: request.Name, TargetName: request.NewName, List: w.list,
		Confirm: inventory.ConfirmEdit(request),
		Recheck: func(current lima.Instance) error {
			return inventory.RecheckEdit(request, original, current)
		},
		Disks: w.creator.disks.List, RequireDisks: request.AttachDisks,
		Networks: w.creator.networks.List, RequireNetworks: request.AttachNetworks,
		Run: func(
			ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc,
		) (lima.Diagnostic, error) {
			return edit(ctx, request, progress)
		},
	})
}

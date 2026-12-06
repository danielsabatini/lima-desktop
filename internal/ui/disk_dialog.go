package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	disksDialogTitle  = "Disks"
	disksDialogWidth  = 700
	disksDialogHeight = 480
	disksListWidth    = 212

	readingDisks      = "Reading disks…"
	noDisks           = "No disks yet."
	selectDiskMessage = "Select a disk to see its details"
	noDiskCommand     = "Type a name to see the command."
	attachNote        = "Attach a disk to an instance in Edit while the instance is stopped."
)

// diskDialog is the Disk Manager: the disks of Lima on the left and, on the
// right, the details of the selected one or the form of an action. It reads the
// disks when it opens and when asked; it never changes the disks itself:
// confirming an action closes it and hands the operation to the Activity area.
type diskDialog struct {
	window *Window
	shown  *modalDialog
	closer *keyButton

	newDisk, refresh *keyButton
	listBox          *fyne.Container
	rows             map[string]*keyButton
	noneLabel        *widget.Label

	// right shows one of its parts at a time.
	right   *fyne.Container
	message *widget.Label
	failure *problemView
	details *fyne.Container
	create  *diskCreateForm
	resizer *diskResizeForm

	// disks and listed are meaningful once the listing succeeded. host is what
	// the computer has, for the warning about the free space.
	disks    []lima.Disk
	listed   bool
	host     inventory.HostResources
	selected string

	headerTitle, headerSubtitle                *widget.Label
	status, mountCaption                       *widget.Label
	size, format, mount, lockedBy, configured  *widget.Label
	directory, info                            *widget.Label
	resize, unlock, remove, cli                *keyButton
	createName, createSize, resizeSize         *confirmEntry
	createConfirm, createCancel, resizeConfirm *keyButton
	createCommand, resizeCommand               *widget.Label
}

// showDisks opens the Disk Manager.
func (w *Window) showDisks(opener fyne.Focusable) {
	if w.disking != nil || w.list == nil || w.creator.disks.List == nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	d := &diskDialog{window: w, rows: map[string]*keyButton{}}
	w.disking = d

	d.closer = newKeyButton("Close", nil, d.close, d.close)
	d.headerTitle, d.headerSubtitle = modalTitle(disksDialogTitle)
	sidebar := d.newSidebar()
	d.shown = newModal(w.window, d.headerTitle, d.headerSubtitle, d.right, sidebar, widget.MediumImportance,
		func(func()) []fyne.CanvasObject { return []fyne.CanvasObject{d.closer} })
	showSizedDialog(w.window, d.shown, fyne.NewSize(disksDialogWidth, disksDialogHeight), opener, nil,
		func() { w.disking = nil })
	d.load()
}

func (d *diskDialog) setHeader(title, subtitle string) {
	setText(d.headerTitle, title)
	setModalSubtitle(d.headerSubtitle, subtitle)
	if d.shown != nil {
		d.shown.Content.Refresh()
	}
}

func (d *diskDialog) newSidebar() fyne.CanvasObject {
	d.newDisk = newKeyButton("New disk", theme.ContentAddIcon(), d.showCreate, d.close)
	d.newDisk.Importance = widget.HighImportance
	d.refresh = newKeyButton("", theme.ViewRefreshIcon(), d.load, d.close)
	d.noneLabel = widget.NewLabel(noDisks)
	d.noneLabel.Hide()
	d.listBox = container.NewVBox()
	left := container.NewBorder(
		container.NewBorder(nil, nil, nil, d.refresh, d.newDisk), nil, nil, nil,
		container.NewVScroll(container.NewVBox(d.noneLabel, d.listBox)))
	d.message = wrappedLabel(readingDisks)
	d.failure = newProblemView("", d.load)
	d.failure.message.Importance = widget.DangerImportance
	d.details = d.newDetails()
	d.create = d.newCreateForm()
	d.resizer = d.newResizeForm()
	d.right = container.NewStack(
		modalEmptyState(disksIcon(), d.message), d.failure.content, modalScroll(d.details),
		d.create.content, d.resizer.content)
	d.showPart(d.right.Objects[0])
	return modalSidebar(disksDialogTitle, "", disksListWidth, left)
}

// showPart displays one part of the right side and hides the others.
func (d *diskDialog) showPart(part fyne.CanvasObject) {
	for _, other := range d.right.Objects {
		setVisible(other, other == part)
	}
	d.right.Refresh()
}

func (d *diskDialog) showMessage(text string) {
	d.setHeader(disksDialogTitle, "")
	d.message.SetText(text)
	d.showPart(d.right.Objects[0])
}

func (d *diskDialog) close() {
	if confirm := d.window.diskConfirm; confirm != nil {
		confirm.close()
	}
	d.shown.Hide()
}

// load reads the disks away from the interface. Lima is the only source: a
// failed reading shows the failure, never an empty list.
func (d *diskDialog) load() {
	w, env := d.window, d.window.env
	list, host := w.creator.disks.List, w.creator.host
	d.listed = false
	d.showMessage(readingDisks)
	d.update()
	w.run(func(ctx context.Context) func() {
		disks, err := list(ctx)
		measured := inventory.HostResources{FreeDiskGiB: inventory.UnknownDisk}
		if err == nil && host != nil {
			measured = host(env)
		}
		return func() {
			// The dialog may have been closed meanwhile.
			if w.disking == d {
				d.present(disks, err, measured)
			}
		}
	})
}

func (d *diskDialog) present(disks []lima.Disk, err error, host inventory.HostResources) {
	if err != nil {
		d.fail(err)
		return
	}
	d.disks, d.listed, d.host = disks, true, host
	d.rebuildRows()
	if !d.has(d.selected) {
		d.selected = ""
	}
	d.update()
	d.showSelection()
	if !d.newDisk.Disabled() {
		d.window.window.Canvas().Focus(d.newDisk)
	}
}

func (d *diskDialog) fail(err error) {
	message := err.Error()
	var structured *lima.Error
	if errors.As(err, &structured) {
		message = FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	d.failure.message.SetText(message)
	d.rebuildRows()
	d.update()
	d.setHeader(disksDialogTitle, "")
	d.showPart(d.failure.content)
}

func (d *diskDialog) has(name string) bool {
	_, found := d.find(name)
	return found
}

func (d *diskDialog) find(name string) (lima.Disk, bool) {
	for _, disk := range d.disks {
		if disk.Name == name {
			return disk, true
		}
	}
	return lima.Disk{}, false
}

// view is what the rules need to know about the instances, now.
func (d *diskDialog) view(disk lima.Disk) inventory.DiskView {
	w := d.window
	snapshot := w.store.Snapshot()
	return inventory.DiskView{
		Instances: snapshot.Instances,
		// A listing that failed proves nothing about who uses a disk.
		InstancesKnown: snapshot.Loaded && snapshot.Err == nil,
		DiskActive:     w.tracker.ActiveDisk(disk.Name),
		InstanceActive: disk.Locked() && w.tracker.Active(disk.Instance),
	}
}

func (d *diskDialog) availability(disk lima.Disk, action lima.Action) inventory.Availability {
	return inventory.CheckDiskAction(d.window.env, disk, d.view(disk), action)
}

// update enables what the state of the dialog allows.
func (d *diskDialog) update() {
	setEnabled(&d.newDisk.Button, d.listed)
	setEnabled(&d.refresh.Button, true)
	setVisible(d.noneLabel, d.listed && len(d.disks) == 0)
}

func (d *diskDialog) rebuildRows() {
	d.rows = map[string]*keyButton{}
	d.listBox.Objects = nil
	for _, disk := range d.disks {
		name := disk.Name
		row := newKeyButton(name, nil, func() { d.selectDisk(name) }, d.close)
		row.Alignment = widget.ButtonAlignLeading
		row.Importance = widget.LowImportance
		d.rows[name] = row
		summary := captionLabel(FormatDiskSize(disk.Size) + " · " + disk.Format + " · " +
			string(inventory.StatusOfDisk(disk, d.view(disk))))
		summary.Truncation = fyne.TextTruncateEllipsis
		d.listBox.Add(container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()/2), row, summary))
	}
	d.listBox.Refresh()
}

// selectDisk shows the details of a disk.
func (d *diskDialog) selectDisk(name string) {
	if !d.has(name) {
		return
	}
	d.selected = name
	d.showSelection()
}

func (d *diskDialog) showSelection() {
	for name, row := range d.rows {
		row.Importance = widget.LowImportance
		if name == d.selected {
			row.Importance = widget.MediumImportance
		}
		row.Refresh()
	}
	disk, found := d.find(d.selected)
	if !found {
		d.showMessage(selectDiskMessage)
		return
	}
	d.fillDetails(disk)
	d.showPart(d.right.Objects[2])
}

func (d *diskDialog) newDetails() *fyne.Container {
	label := func() *widget.Label {
		value := widget.NewLabel("")
		value.Selectable = true
		value.SizeName = sizeDetailText
		value.TextStyle = fyne.TextStyle{Bold: true}
		value.Wrapping = fyne.TextWrapBreak
		return value
	}
	d.status = label()
	d.mountCaption = captionLabel("Mount point")
	d.size, d.format, d.mount, d.lockedBy, d.configured, d.directory = label(), label(), label(), label(), label(), label()
	d.info = wrappedLabel("")
	d.info.SizeName = theme.SizeNameCaptionText

	d.resize = newKeyButton("Resize", nil, d.showResize, d.close)
	d.unlock = newKeyButton("Unlock", nil, nil, d.close)
	d.unlock.OnTapped = func() { d.confirmUnlock(&d.unlock.Button) }
	d.remove = newKeyButton("Delete", nil, nil, d.close)
	d.remove.OnTapped = func() { d.confirmDelete(&d.remove.Button) }
	d.remove.Importance = widget.DangerImportance
	d.cli = newKeyButton(commandsLabel, nil, nil, d.close)
	d.cli.OnTapped = func() { d.showCommands(&d.cli.Button) }

	field := func(title string, value *widget.Label) fyne.CanvasObject {
		return tightBox(captionLabel(title), value)
	}
	meta := modalTintedBox(compactBox(
		container.NewGridWithColumns(2, field("Virtual size", d.size), field("Format", d.format)),
		container.NewGridWithColumns(2, tightBox(d.mountCaption, d.mount), field("Status", d.status)),
		container.NewGridWithColumns(2, field("Locked by", d.lockedBy), field("Configured on", d.configured)),
		field("Directory", d.directory),
	))
	actions := container.New(layout.NewCustomPaddedHBoxLayout(frameGap()), d.resize, d.unlock, d.cli, d.remove)
	return container.New(layout.NewCustomPaddedVBoxLayout(frameGap()), meta, actions, d.info)
}

func (d *diskDialog) fillDetails(disk lima.Disk) {
	view := d.view(disk)
	statusText := string(inventory.StatusOfDisk(disk, view))
	subtitle := orNotAvailable(disk.Format)
	if configured := configuredOnText(disk, view); configured != noneText && configured != notAvailable {
		subtitle = "Attached to " + configured + " · " + subtitle
	} else {
		subtitle = statusText + " · " + subtitle
	}
	d.setHeader(disk.Name, subtitle)
	d.status.SetText(statusText)
	d.size.SetText(FormatDiskSize(disk.Size))
	d.format.SetText(orNotAvailable(disk.Format))
	if configured := configuredMountText(disk.Name, view); configured != "" {
		d.mountCaption.SetText("Mount point")
		d.mount.SetText(configured)
	} else {
		d.mountCaption.SetText("Default mount point")
		d.mount.SetText(orNotAvailable(disk.MountPoint))
	}
	d.directory.SetText(orNotAvailable(disk.Dir))
	d.lockedBy.SetText(lockedByText(disk, view))
	d.configured.SetText(configuredOnText(disk, view))

	var reasons []string
	for _, action := range []lima.Action{lima.ActionDiskResize, lima.ActionDiskUnlock, lima.ActionDelete} {
		available := d.availability(disk, action)
		button := map[lima.Action]*keyButton{
			lima.ActionDiskResize: d.resize, lima.ActionDiskUnlock: d.unlock, lima.ActionDelete: d.remove,
		}[action]
		setEnabled(&button.Button, available.Allowed)
		if !available.Allowed {
			reasons = append(reasons, string(action)+": "+available.Reason+".")
		}
	}
	setEnabled(&d.cli.Button, lima.ValidateName(disk.Name) == nil)
	d.info.SetText(strings.Join(append(reasons, attachNote), "\n"))
}

func configuredMountText(name string, view inventory.DiskView) string {
	if !view.InstancesKnown {
		return ""
	}
	var entries []string
	var path string
	for _, instance := range view.Instances {
		index := slices.IndexFunc(instance.AdditionalDisks, func(disk lima.AdditionalDisk) bool {
			return disk.Name == name
		})
		if index >= 0 {
			path = diskMountText(instance.AdditionalDisks[index])
			entries = append(entries, instance.Name+fieldSeparator+path)
		}
	}
	if len(entries) <= 1 {
		return path
	}
	slices.Sort(entries)
	return strings.Join(entries, "\n")
}

func lockedByText(disk lima.Disk, view inventory.DiskView) string {
	if !disk.Locked() {
		return "Not locked"
	}
	for _, instance := range view.Instances {
		if instance.Name == disk.Instance {
			return disk.Instance + " (" + string(instance.State) + ")"
		}
	}
	if !view.InstancesKnown {
		return disk.Instance
	}
	return disk.Instance + " (not found)"
}

func configuredOnText(disk lima.Disk, view inventory.DiskView) string {
	if !view.InstancesKnown {
		return notAvailable
	}
	if names := inventory.ReferencingInstances(disk.Name, view.Instances); len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return "None"
}

// changeDisk runs a disk command as an operation tracked by Activity.
func (w *Window) changeDisk(request lima.DiskRequest) {
	disks := w.creator.disks
	if w.list == nil || disks.Run == nil || disks.List == nil {
		return
	}
	w.launch(inventory.Request{
		Env: w.env, Target: inventory.TargetDisk, Action: request.Action, Name: request.Name, List: w.list,
		Disks: disks.List, DiskSizeGiB: request.SizeGiB,
		Run: func(ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc) (lima.Diagnostic, error) {
			return disks.Run(ctx, request, progress)
		},
	})
}

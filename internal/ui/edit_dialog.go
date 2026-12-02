package ui

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	editLabel           = "Edit"
	saveLabel           = "Save"
	editDialogTitle     = "Edit instance "
	editDialogHeight    = 500
	noChangesCommand    = "Make a change above to see the command."
	protectedRenameNote = "Protected instances cannot be renamed. Use Unprotect first."
	unknownShareNote    = "Shared folders are unknown for this instance."
	replaceMountsNote   = "Changing this replaces the custom folders currently shared with this instance."
	diskOnlyGrowsLabel  = "The disk can only grow."
	displayLabel        = "Graphical display (VNC)"
	displayNote         = "Open it with Display while the instance runs. The guest needs a desktop and a graphics driver."
)

// editDialog changes name, resources and home sharing of a stopped instance.
type editDialog struct {
	window       *Window
	instance     lima.Instance
	shown        *dialog.CustomDialog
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
	// display turns the VNC display of Lima on or off.
	display         *keyCheck
	displayNote     *widget.Label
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

	d.cancel = newKeyButton("Cancel", theme.CancelIcon(), d.close, d.close)
	d.confirm = newKeyButton(saveLabel, theme.ConfirmIcon(), d.submit, d.close)
	d.confirm.Importance = widget.HighImportance
	d.confirm.Disable()

	d.form = d.newForm()
	d.shown = dialog.NewCustomWithoutButtons(editDialogTitle+d.instance.Name, container.NewVScroll(d.form), w.window)
	d.shown.SetButtons([]fyne.CanvasObject{d.cancel, d.confirm})
	showSizedDialog(w.window, d.shown, fyne.NewSize(createDialogWidth, editDialogHeight), opener, nil,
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

	d.share = newKeyCheck(shareLabel, func(bool) { d.update() }, d.close)
	d.display = newKeyCheck(displayLabel, func(bool) { d.update() }, d.close)
	d.displayNote = problemLabel(widget.MediumImportance)
	setProblem(d.displayNote, displayNote)
	d.shareReason = problemLabel(widget.WarningImportance)
	d.replaceWarning = problemLabel(widget.WarningImportance)
	setProblem(d.replaceWarning, "")

	d.command = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	d.command.Selectable = true
	d.command.Wrapping = fyne.TextWrapWord
	d.copy = NewCopyButton(func() string { return d.command.Text })

	resources := container.New(columns{},
		titled(d.cpusTitle, d.cpus),
		titled(d.memoryTitle, d.memory),
		titled(d.diskTitle, d.disk))
	return container.NewVBox(
		titled(captionLabel("Name"), d.name),
		d.nameProblem,
		d.nameNote,
		resources,
		captionLabel(diskOnlyGrowsLabel),
		d.resourceProblem,
		d.diskWarning,
		d.share,
		d.shareReason,
		d.replaceWarning,
		d.display,
		d.displayNote,
		titled(captionLabel(equivalentCommand),
			container.NewBorder(nil, nil, nil, container.NewCenter(d.copy), d.command)),
	)
}

func (d *editDialog) load() {
	w := d.window
	env, host := w.env, w.creator.host
	w.run(func(context.Context) func() {
		measured := host(env)
		return func() {
			if w.editing == d {
				d.fill(measured)
			}
		}
	})
}

func (d *editDialog) fill(host inventory.HostResources) {
	d.host = host
	d.minDisk = inventory.MinimumDisk(d.instance.Resources.Disk)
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
	if inventory.DisplayIsOther(d.instance) {
		setProblem(d.displayNote, "This instance uses another display ("+d.instance.Display+
			"). Check the box to use VNC instead.")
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
	return request, "", nil, disk, changed, changed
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

	command := noChangesCommand
	switch {
	case nameProblem != "" || len(problems) > 0:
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
		Run: func(
			ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc,
		) (lima.Diagnostic, error) {
			return edit(ctx, request, progress)
		},
	})
}

package ui

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	defaultDiskGiB = "10"
	resizeNote     = "Resizing grows the virtual disk only. Expand the filesystem inside the guest if needed."
)

// diskCreateForm is the form of New disk, shown in place of the details.
type diskCreateForm struct {
	content                         fyne.CanvasObject
	nameProblem, sizeProblem, space *widget.Label
	copy                            *widget.Button
}

// diskResizeForm is the form of Resize.
type diskResizeForm struct {
	content                       fyne.CanvasObject
	title, current                *widget.Label
	sizeTitle, sizeProblem, space *widget.Label
	copy                          *widget.Button
	minimum                       int
}

func commandBox(command *widget.Label, copyButton *widget.Button) fyne.CanvasObject {
	return titled(captionLabel(equivalentCommand), container.NewBorder(nil, nil, nil, container.NewCenter(copyButton), command))
}

func newCommandLabel() *widget.Label {
	command := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	command.Selectable = true
	command.Wrapping = fyne.TextWrapBreak
	return command
}

func (d *diskDialog) newCreateForm() *diskCreateForm {
	form := &diskCreateForm{
		nameProblem: problemLabel(widget.DangerImportance),
		sizeProblem: problemLabel(widget.DangerImportance),
		space:       problemLabel(widget.WarningImportance),
	}
	changed := func(string) { d.updateCreate() }
	d.createName, d.createSize = newConfirmEntry(d.close), newConfirmEntry(d.close)
	d.createName.OnChanged, d.createSize.OnChanged = changed, changed
	d.createCommand = newCommandLabel()
	form.copy = NewCopyButton(func() string { return d.createCommand.Text })
	d.createCancel = newKeyButton("Cancel", theme.CancelIcon(), d.showSelection, d.close)
	d.createConfirm = newKeyButton("Create", theme.ContentAddIcon(), d.submitCreate, d.close)
	d.createConfirm.Importance = widget.HighImportance
	form.content = container.NewVScroll(container.NewPadded(container.NewVBox(
		sectionTitle("New disk"),
		titled(captionLabel("Name"), d.createName), form.nameProblem,
		titled(captionLabel("Size (GiB)"), d.createSize), form.sizeProblem, form.space,
		commandBox(d.createCommand, form.copy),
		container.NewHBox(d.createCancel, d.createConfirm),
	)))
	return form
}

// showCreate opens the form of a new disk.
func (d *diskDialog) showCreate() {
	if !d.listed {
		return
	}
	d.createName.SetText("")
	d.createSize.SetText(defaultDiskGiB)
	d.updateCreate()
	d.showPart(d.right.Objects[3])
	d.window.window.Canvas().Focus(d.createName)
}

// createRequest returns the creation asked for and what is wrong with it.
func (d *diskDialog) createRequest() (request lima.DiskRequest, nameProblem, sizeProblem string, valid bool) {
	name := strings.TrimSpace(d.createName.Text)
	nameProblem = inventory.CheckDiskName(name, d.disks, d.window.env.LimaVersion)
	size, sizeProblem := inventory.ParseDiskSize(d.createSize.Text, lima.MinimumDiskSizeGiB)
	request = lima.DiskRequest{Name: name, Action: lima.ActionCreate, SizeGiB: size}
	return request, nameProblem, sizeProblem, d.listed && name != "" && nameProblem == "" && sizeProblem == ""
}

func (d *diskDialog) updateCreate() {
	request, nameProblem, sizeProblem, valid := d.createRequest()
	form := d.create
	setProblem(form.nameProblem, nameProblem)
	setProblem(form.sizeProblem, sizeProblem)
	setProblem(form.space, "")
	command := noDiskCommand
	switch {
	case valid:
		if formatted, ok := lima.DiskCommand(request); ok {
			command = formatted
		} else {
			valid = false
		}
		setProblem(form.space, inventory.DiskWarning(request.SizeGiB, d.host))
	case nameProblem != "" || sizeProblem != "":
		command = incompleteCommand
	}
	d.createCommand.SetText(command)
	setEnabled(&d.createConfirm.Button, valid)
	setEnabled(form.copy, valid)
}

func (d *diskDialog) submitCreate() {
	request, _, _, valid := d.createRequest()
	if !valid {
		return
	}
	d.close()
	d.window.changeDisk(request)
}

func (d *diskDialog) newResizeForm() *diskResizeForm {
	form := &diskResizeForm{
		title: sectionTitle(""), current: captionLabel(""), sizeTitle: captionLabel(""),
		sizeProblem: problemLabel(widget.DangerImportance), space: problemLabel(widget.WarningImportance),
	}
	d.resizeSize = newConfirmEntry(d.close)
	d.resizeSize.OnChanged = func(string) { d.updateResize() }
	d.resizeCommand = newCommandLabel()
	form.copy = NewCopyButton(func() string { return d.resizeCommand.Text })
	cancel := newKeyButton("Cancel", theme.CancelIcon(), d.showSelection, d.close)
	d.resizeConfirm = newKeyButton("Resize", theme.ViewFullScreenIcon(), d.submitResize, d.close)
	d.resizeConfirm.Importance = widget.HighImportance
	note := problemLabel(widget.MediumImportance)
	setProblem(note, resizeNote)
	form.content = container.NewVScroll(container.NewPadded(container.NewVBox(
		form.title, form.current,
		titled(form.sizeTitle, d.resizeSize), form.sizeProblem, form.space, note,
		commandBox(d.resizeCommand, form.copy),
		container.NewHBox(cancel, d.resizeConfirm),
	)))
	return form
}

// showResize opens the form of the selected disk.
func (d *diskDialog) showResize() {
	disk, found := d.find(d.selected)
	if !found || !d.availability(disk, lima.ActionDiskResize).Allowed {
		return
	}
	form := d.resizer
	form.minimum = inventory.MinimumDiskResizeGiB(disk.Size)
	form.title.SetText("Resize disk " + disk.Name)
	form.current.SetText("Current size: " + FormatDiskSize(disk.Size))
	form.sizeTitle.SetText("New size (GiB, " + strconv.Itoa(form.minimum) + " or more)")
	d.resizeSize.SetText(strconv.Itoa(form.minimum))
	d.updateResize()
	d.showPart(d.right.Objects[4])
	d.window.window.Canvas().Focus(d.resizeSize)
}

func (d *diskDialog) resizeRequest() (request lima.DiskRequest, problem string, valid bool) {
	size, problem := inventory.ParseDiskSize(d.resizeSize.Text, d.resizer.minimum)
	request = lima.DiskRequest{Name: d.selected, Action: lima.ActionDiskResize, SizeGiB: size}
	disk, found := d.find(d.selected)
	valid = found && problem == "" && d.availability(disk, lima.ActionDiskResize).Allowed
	return request, problem, valid
}

func (d *diskDialog) updateResize() {
	request, problem, valid := d.resizeRequest()
	form := d.resizer
	setProblem(form.sizeProblem, problem)
	setProblem(form.space, "")
	command := incompleteCommand
	if valid {
		if formatted, ok := lima.DiskCommand(request); ok {
			command = formatted
			// Only the growth takes space.
			if disk, found := d.find(d.selected); found {
				setProblem(form.space, inventory.DiskWarning(request.SizeGiB-int(disk.Size>>30), d.host))
			}
		} else {
			valid = false
		}
	}
	d.resizeCommand.SetText(command)
	setEnabled(&d.resizeConfirm.Button, valid)
	setEnabled(form.copy, valid)
}

func (d *diskDialog) submitResize() {
	request, _, valid := d.resizeRequest()
	if !valid {
		return
	}
	d.close()
	d.window.changeDisk(request)
}

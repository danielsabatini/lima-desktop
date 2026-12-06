package ui

import (
	"context"
	"path/filepath"
	"strconv"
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
	newInstanceLabel   = "New instance"
	createLabel        = "Create"
	loadingTemplates   = "Loading templates…"
	preferredTemplate  = "default"
	namePlaceholder    = "<name>"
	nameExample        = "for example: dev"
	shareLabel         = "Share my home folder with the instance (read-only)"
	unshareableHome    = "Your home folder cannot be shared because of its path."
	startLabel         = "Start after creating"
	protectLabel       = "Protect the instance against deletion"
	diskNotice         = "The disk grows as it is used."
	downloadNotice     = "Creating may download a system image from the network."
	incompleteCommand  = "Fix the values above to see the command."
	createDialogWidth  = 600
	createDialogHeight = 680
	equivalentCommand  = "Equivalent command"
	locationLabel      = "Location"
	temporaryName      = "name"
)

// createDialog asks for the data of a new instance. The resources of the computer
// are measured away from the interface when it opens.
type createDialog struct {
	window   *Window
	shown    *modalDialog
	sections *keyList
	// ready reports that the form is filled and may be checked.
	ready    bool
	host     inventory.HostResources
	measured bool

	loading  fyne.CanvasObject
	activity *widget.Activity
	failure  *problemView
	form     *fyne.Container

	template                      *keySelect
	name, cpus, memory, disk      *confirmEntry
	cpusTitle, memoryTitle        *widget.Label
	nameProblem, resourceProblem  *widget.Label
	diskWarning, location, reason *widget.Label
	share, start, protect         *keyCheck
	command                       *widget.Label
	copy                          *widget.Button
	confirm, cancel               *keyButton
	image                         installationImage
}

// showCreation opens the dialog of a new instance.
func (w *Window) showCreation(opener fyne.Focusable) {
	if w.creating != nil || w.list == nil {
		return
	}
	d := &createDialog{window: w}
	w.creating = d

	d.cancel = newKeyButton("Cancel", nil, d.close, d.close)
	d.cancel.Importance = widget.LowImportance
	d.confirm = newKeyButton(createLabel, nil, d.submit, d.close)
	d.confirm.Importance = widget.HighImportance
	d.confirm.Disable()

	d.activity = widget.NewActivity()
	message := widget.NewLabel(loadingTemplates)
	message.Alignment = fyne.TextAlignCenter
	d.loading = container.NewCenter(container.NewVBox(d.activity, message))
	d.failure = newProblemView("", d.load)
	d.form = d.newForm()
	title, subtitle := modalTitle("")
	sections := []modalSection{
		{name: "General", summary: "Choose template, name and allocated resources"},
		{name: "Options", summary: "Folder sharing, startup and deletion protection"},
		{name: "CLI command", summary: "Equivalent command Lima Desktop will run"},
	}
	d.sections = modalSectionList(sections, title, subtitle, d.form, d.close)
	sidebar := modalSidebar(newInstanceLabel, "From a Lima template", settingsSectionWidth, d.sections)

	body := container.NewStack(d.loading, d.failure.content, d.form)
	d.shown = buildModal(w.window, modalOptions{
		title: title, subtitle: subtitle, body: body, sidebar: sidebar,
		tone: widget.MediumImportance, footerNote: wrappedCaption(downloadNotice),
		actions: func(func()) []fyne.CanvasObject { return []fyne.CanvasObject{d.cancel, d.confirm} },
	})
	showSizedDialog(w.window, d.shown, fyne.NewSize(disksDialogWidth, createDialogHeight), opener, nil, func() {
		d.image.stopInspection()
		w.creating = nil
	})
	d.load()
}

// newForm builds the fields, from top to bottom as in the contract.
func (d *createDialog) newForm() *fyne.Container {
	changed := func(string) { d.update() }
	d.template = newKeySelect(d.selectImageTemplate, d.close)
	d.initImage()
	field := func() *confirmEntry {
		entry := newConfirmEntry(d.close)
		entry.OnChanged = changed
		return entry
	}
	d.name, d.cpus, d.memory, d.disk = field(), field(), field(), field()
	d.name.SetPlaceHolder(nameExample)

	d.nameProblem = problemLabel(widget.DangerImportance)
	d.resourceProblem = problemLabel(widget.DangerImportance)
	d.diskWarning = problemLabel(widget.WarningImportance)
	d.reason = problemLabel(widget.WarningImportance)
	d.location = captionLabel("")
	d.location.Truncation = fyne.TextTruncateEllipsis
	d.cpusTitle, d.memoryTitle = captionLabel(""), captionLabel("")

	d.share = newKeyCheck("", func(bool) { d.update() }, d.close)
	d.start = newKeyCheck("", nil, d.close)
	d.start.SetChecked(true)
	d.protect = newKeyCheck("", func(bool) { d.update() }, d.close)

	d.command = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	d.command.Selectable = true
	d.command.Wrapping = fyne.TextWrapBreak
	d.copy = NewCopyButton(func() string { return d.command.Text })

	resources := container.New(columns{},
		titled(d.cpusTitle, d.cpus),
		titled(d.memoryTitle, d.memory),
		titled(captionLabel("Disk GiB ("+strconv.Itoa(lima.MinimumDiskGiB)+" or more)"), d.disk))
	return container.NewStack(
		modalFormPage(titled(captionLabel("Template"), d.template), d.image.section,
			titled(captionLabel("Name"), d.name), d.nameProblem,
			titled(captionLabel(locationLabel), d.location), resources, captionLabel(diskNotice),
			d.resourceProblem, d.diskWarning),
		modalFormPage(
			settingRow(shareLabel, "By default the instance has no access to folders on this computer", d.share),
			d.reason,
			widget.NewSeparator(),
			settingRow(startLabel, "Boot the VM immediately once Lima finishes creating it", d.start),
			widget.NewSeparator(),
			settingRow(protectLabel, "Require unprotecting before the instance can be deleted", d.protect),
		),
		modalFormPage(captionLabel(equivalentCommand), modalCommandField(d.command, d.copy)),
	)
}

// titled puts a title close above a field.
func titled(title *widget.Label, field fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()/2), title, field)
}

// problemLabel explains a field; it is hidden while there is nothing to say.
func problemLabel(importance widget.Importance) *widget.Label {
	label := captionLabel("")
	label.Importance = importance
	label.Wrapping = fyne.TextWrapWord
	label.Hide()
	return label
}

func setProblem(label *widget.Label, text string) {
	setText(label, text)
	setVisible(label, text != "")
}

// load measures the computer and waits for the templates, reading them if needed.
func (d *createDialog) load() {
	d.showPart(d.loading)
	w := d.window
	env, host := w.env, w.creator.host
	w.run(func(context.Context) func() {
		measured := host(env)
		return func() {
			// The dialog may have been closed meanwhile.
			if w.creating == d {
				d.host, d.measured = measured, true
				d.present()
			}
		}
	})
	w.readTemplates()
}

// present fills the form once, when everything it needs is known.
func (d *createDialog) present() {
	if !d.ready && d.measured && d.window.templates != nil {
		d.fill(d.window.templates, d.host)
	}
}

// fail shows why there are no templates, with a way to try again.
func (d *createDialog) fail(err error) {
	d.failure.message.SetText(listingProblem(err))
	d.showPart(d.failure.content)
}

// readTemplates reads the templates away from the interface, once for each
// environment unless it fails, and gives the result to the open dialog.
func (w *Window) readTemplates() {
	list := w.creator.templates
	if list == nil || w.templates != nil || w.readingTemplates {
		return
	}
	w.readingTemplates = true
	environment := w.environments
	w.run(func(ctx context.Context) func() {
		templates, err := list(ctx)
		return func() {
			if environment != w.environments {
				return
			}
			w.readingTemplates = false
			if err != nil {
				w.logger.Warn("template list failed", "error", err)
				if w.creating != nil {
					w.creating.fail(err)
				}
				return
			}
			w.templates = templates
			if w.creating != nil {
				w.creating.present()
			}
		}
	})
}

// showPart displays the progress, the failure or the form.
func (d *createDialog) showPart(part fyne.CanvasObject) {
	for _, other := range []fyne.CanvasObject{d.loading, d.failure.content, d.form} {
		setVisible(other, other == part)
	}
	if part == d.loading {
		d.activity.Start()
	} else {
		d.activity.Stop()
	}
}

// fill shows the form with its initial values.
func (d *createDialog) fill(templates []lima.Template, host inventory.HostResources) {
	d.host = host
	defaults := inventory.Defaults(host)
	d.cpusTitle.SetText("CPUs " + limitText(host.CPUs))
	d.memoryTitle.SetText("Memory GiB " + limitText(host.MemoryGiB))
	d.cpus.SetText(strconv.Itoa(defaults.CPUs))
	d.memory.SetText(strconv.Itoa(defaults.MemoryGiB))
	d.disk.SetText(strconv.Itoa(defaults.DiskGiB))
	names := make([]string, len(templates))
	selected := ""
	if len(templates) != 0 {
		selected = templates[0].Name
	}
	for i, template := range templates {
		names[i] = template.Name
		if template.Name == preferredTemplate {
			selected = preferredTemplate
		}
	}
	d.template.SetOptions(names)
	d.template.SetSelected(selected)
	if !lima.Shareable(d.window.services.Home) {
		d.share.Disable()
		setProblem(d.reason, unshareableHome)
	}
	d.ready = true
	d.showPart(d.form)
	d.update()
	if d.form.Objects[0].Visible() {
		d.window.window.Canvas().Focus(d.name)
	}
}

func limitText(maximum int) string {
	if maximum > 0 {
		return "(1 to " + strconv.Itoa(maximum) + ")"
	}
	return "(1 or more)"
}

// request reads the form. valid reports that it can be created.
func (d *createDialog) request() (request lima.CreateRequest, nameProblem string, problems []string, valid bool) {
	request, problems = inventory.ParseResources(d.cpus.Text, d.memory.Text, d.disk.Text, d.host)
	request.Name, request.Template = d.name.Text, d.template.Selected
	if d.share.Checked {
		request.ShareHome = d.window.services.Home
	}
	nameProblem = inventory.CheckName(request.Name, d.window.store.Snapshot().Instances,
		d.window.tracker.Active(request.Name))
	valid = request.Name != "" && nameProblem == "" && len(problems) == 0 && request.Template != ""
	if d.image.template.LocalImage {
		request.Image = d.image.validPath
		request.ImageArch = d.image.template.Arch
		valid = valid && request.Image != "" && !d.image.checking
	}
	return request, nameProblem, problems, valid
}

// update checks the form and shows what it would do.
func (d *createDialog) update() {
	if !d.ready {
		return
	}
	request, nameProblem, problems, valid := d.request()
	setProblem(d.nameProblem, nameProblem)
	setProblem(d.resourceProblem, strings.Join(problems, "\n"))
	setProblem(d.diskWarning, inventory.CreationSpaceWarning(request.DiskGiB, d.image.size, d.host))

	named := request.Name != "" && nameProblem == ""
	shownName := namePlaceholder
	if named {
		shownName = request.Name
	}
	d.location.SetText(filepath.Join(d.window.env.LimaHome, shownName))

	if !named {
		request.Name = temporaryName
	}
	command, ok := lima.CreateCommand(request, d.window.services.Home)
	switch {
	case !ok:
		command = incompleteCommand
	case !named:
		command = strings.Replace(command, "--name="+temporaryName, "--name="+namePlaceholder, 1)
	}
	if ok && d.protect.Checked {
		command += "\n" + protectCommand(request.Name, named)
	}
	d.command.SetText(command)
	setEnabled(&d.confirm.Button, valid)
	setEnabled(d.copy, valid)
	d.form.Refresh()
}

func (d *createDialog) close() {
	d.shown.Hide()
}

func (d *createDialog) submit() {
	request, _, _, valid := d.request()
	if !d.ready || !valid {
		return
	}
	next := followUp{protect: d.protect.Checked, start: d.start.Checked}
	if request.Image != "" {
		d.checkImage(request.Image, func(result imageInspection) {
			d.applyImageInspection(request.Image, result)
			current, _, _, valid := d.request()
			if valid && current == request && next == (followUp{protect: d.protect.Checked, start: d.start.Checked}) {
				d.finishCreation(request, next)
			}
		})
		return
	}
	d.finishCreation(request, next)
}

func (d *createDialog) finishCreation(request lima.CreateRequest, next followUp) {
	d.close()
	d.window.createInstance(request, next)
}

// protectCommand is the command that protects the instance after creating it.
func protectCommand(name string, named bool) string {
	if command, ok := lima.CLICommand(lima.ActionProtect, name); ok && named {
		return command
	}
	return "limactl protect " + namePlaceholder
}

// followUp is what the user asked to do after a creation or a clone.
type followUp struct {
	protect bool
	start   bool
}

// createInstance creates an instance as one more operation, optionally followed
// by its protection and its start.
func (w *Window) createInstance(request lima.CreateRequest, next followUp) {
	create := w.creator.create
	if w.list == nil || create == nil || w.tracker.Active(request.Name) {
		return
	}
	// Set first: the operation may end before it is returned.
	w.followUps[request.Name] = next
	w.launch(inventory.Request{
		Env: w.env, Action: lima.ActionCreate, Name: request.Name, List: w.list,
		Run: func(
			ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc,
		) (lima.Diagnostic, error) {
			return create(ctx, request, progress)
		},
	})
}

// continueCreation runs the next action the user asked for when creating or
// cloning an instance. Nothing follows one without success (FR-015); the start
// does not depend on the protection.
func (w *Window) continueCreation(operation inventory.Operation) {
	name := operation.InstanceName
	if operation.Action == lima.ActionClone {
		name = operation.TargetName
	}
	next, pending := w.followUps[name]
	created := operation.Action == lima.ActionCreate || operation.Action == lima.ActionClone
	if !pending || operation.Result == nil || (!created && operation.Action != lima.ActionProtect) {
		return
	}
	delete(w.followUps, name)
	switch {
	case created && operation.State != inventory.StateSucceeded:
	case created && next.protect:
		w.followUps[name] = followUp{start: next.start}
		w.perform(lima.ActionProtect, name)
	case next.start:
		w.perform(lima.ActionStart, name)
	}
}

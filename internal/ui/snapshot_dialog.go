package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	snapshotsDialogTitle  = "Snapshots of "
	snapshotDialogHeight  = 540
	createSnapshotLabel   = "Create"
	applySnapshotLabel    = "Apply"
	snapshotNote          = "Snapshots are experimental in Lima. They are kept inside the instance disk and are not a backup."
	newSnapshotTitle      = "New snapshot"
	newSnapshotHint       = "Name of the new snapshot"
	noSnapshotCommand     = "Type a name to see the command."
	readingSnapshots      = "Reading snapshots…"
	noSnapshots           = "No snapshots yet."
	protectedSnapshotNote = "The instance is protected: Apply and Delete need Unprotect first."
	ambiguousSnapshotNote = "Lima cannot tell this snapshot apart safely."
	snapshotsTitle        = "Snapshots"
	snapshotsHidden       = "Shown when stopped"
)

// snapshotDialog lists the snapshots of a stopped instance and starts their
// creation, application and deletion.
type snapshotDialog struct {
	window   *Window
	instance lima.Instance
	shown    *dialog.CustomDialog

	name        *confirmEntry
	nameProblem *widget.Label
	command     *widget.Label
	copy        *widget.Button
	create      *keyButton
	closer      *keyButton
	list        *fyne.Container

	// tags is meaningful only while listed is true.
	tags   []string
	listed bool
	// rows finds the buttons of a snapshot by its name.
	rows map[string]snapshotRow
}

type snapshotRow struct {
	apply, remove *keyButton
}

// showSnapshots opens the snapshots of a stopped instance.
func (w *Window) showSnapshots(name string, opener fyne.Focusable) {
	if w.snapshotting != nil || w.list == nil || w.creator.snapshots.List == nil {
		return
	}
	instances := w.store.Snapshot().Instances
	index := slices.IndexFunc(instances, func(instance lima.Instance) bool { return instance.Name == name })
	if index < 0 || !w.check(instances[index], lima.ActionSnapshots).Allowed {
		return
	}

	d := &snapshotDialog{window: w, instance: instances[index]}
	w.snapshotting = d

	d.closer = newKeyButton("Close", theme.CancelIcon(), d.close, d.close)
	content := d.newContent()
	d.shown = dialog.NewCustomWithoutButtons(snapshotsDialogTitle+name, content, w.window)
	d.shown.SetButtons([]fyne.CanvasObject{d.closer})
	showSizedDialog(w.window, d.shown, fyne.NewSize(createDialogWidth, snapshotDialogHeight), opener, nil,
		func() { w.snapshotting = nil })
	w.window.Canvas().Focus(d.name)
	d.load()
}

func (d *snapshotDialog) newContent() fyne.CanvasObject {
	note := problemLabel(widget.MediumImportance)
	setProblem(note, snapshotNote)

	d.name = newConfirmEntry(d.close)
	d.name.SetPlaceHolder(newSnapshotHint)
	d.nameProblem = problemLabel(widget.DangerImportance)
	d.create = newKeyButton(createSnapshotLabel, theme.ContentAddIcon(), d.submit, d.close)
	d.create.Importance = widget.HighImportance
	d.command = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	d.command.Selectable = true
	d.command.Wrapping = fyne.TextWrapWord
	d.copy = NewCopyButton(func() string { return d.command.Text })
	d.name.OnChanged = func(string) { d.update() }

	protected := problemLabel(widget.WarningImportance)
	if d.instance.Protected {
		setProblem(protected, protectedSnapshotNote)
	}
	d.list = container.NewStack()
	top := container.NewVBox(
		note,
		titled(captionLabel(newSnapshotTitle), container.NewBorder(nil, nil, nil, d.create, d.name)),
		d.nameProblem,
		container.NewBorder(nil, nil, captionLabel(equivalentCommand), d.copy),
		d.command,
		protected,
		widget.NewSeparator(),
	)
	return container.NewBorder(top, nil, nil, nil, d.list)
}

// load reads the snapshots away from the interface.
func (d *snapshotDialog) load() {
	w, name := d.window, d.instance.Name
	list := w.creator.snapshots.List
	d.listed = false
	d.showList(container.NewVBox(widget.NewLabel(readingSnapshots)))
	d.update()
	w.run(func(ctx context.Context) func() {
		tags, err := list(ctx, name)
		return func() {
			// The dialog may have been closed meanwhile.
			if w.snapshotting == d {
				d.present(tags, err)
			}
		}
	})
}

func (d *snapshotDialog) present(tags []string, err error) {
	if err != nil {
		d.fail(err)
		return
	}
	d.window.setSnapshotCount(d.instance.Name, len(tags), nil)
	d.tags, d.listed = tags, true
	d.rows = map[string]snapshotRow{}
	rows := container.NewVBox()
	for _, tag := range tags {
		rows.Add(d.newRow(tag))
	}
	if len(tags) == 0 {
		rows.Add(widget.NewLabel(noSnapshots))
	}
	d.showList(container.NewVScroll(rows))
	d.update()
}

func (d *snapshotDialog) fail(err error) {
	d.window.setSnapshotCount(d.instance.Name, 0, err)
	message := err.Error()
	var structured *lima.Error
	if errors.As(err, &structured) {
		message = FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	view := newProblemView("", d.load)
	view.message.SetText(message)
	view.message.Importance = widget.DangerImportance
	d.showList(container.NewVScroll(view.content))
	d.update()
}

func (d *snapshotDialog) showList(content fyne.CanvasObject) {
	d.list.Objects = []fyne.CanvasObject{content}
	d.list.Refresh()
}

func (d *snapshotDialog) newRow(tag string) fyne.CanvasObject {
	apply := newKeyButton(applySnapshotLabel, theme.HistoryIcon(), nil, d.close)
	apply.OnTapped = func() { d.window.confirmSnapshot(lima.ActionSnapshotApply, d.instance.Name, tag, apply) }
	remove := newKeyButton(string(lima.ActionDelete), theme.DeleteIcon(), nil, d.close)
	remove.OnTapped = func() { d.window.confirmSnapshot(lima.ActionSnapshotDelete, d.instance.Name, tag, remove) }

	text := container.NewVBox(wrappedLabel(tag))
	ambiguous := inventory.SnapshotAmbiguous(tag, d.tags)
	if ambiguous {
		why := problemLabel(widget.WarningImportance)
		setProblem(why, ambiguousSnapshotNote)
		text.Add(why)
	}
	allowed := !ambiguous && d.window.check(d.instance, lima.ActionSnapshotApply).Allowed
	setEnabled(&apply.Button, allowed)
	setEnabled(&remove.Button, allowed)
	d.rows[tag] = snapshotRow{apply: apply, remove: remove}

	// The space on the right keeps the scroll bar away from the buttons.
	buttons := container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.Padding()*3),
		container.NewCenter(container.NewHBox(apply, remove)))
	return container.NewBorder(nil, widget.NewSeparator(), nil, buttons, text)
}

// request returns the creation asked for.
func (d *snapshotDialog) request() lima.SnapshotRequest {
	return lima.SnapshotRequest{
		Name: d.instance.Name, Action: lima.ActionSnapshotCreate, Tag: strings.TrimSpace(d.name.Text),
	}
}

func (d *snapshotDialog) update() {
	problem := ""
	if d.listed {
		problem = inventory.CheckSnapshotName(d.name.Text, d.tags)
	}
	setProblem(d.nameProblem, problem)
	command, valid := lima.SnapshotCommand(d.request())
	valid = valid && d.listed && problem == ""
	if !valid {
		command = noSnapshotCommand
	}
	d.command.SetText(command)
	setEnabled(&d.create.Button, valid)
	setEnabled(d.copy, valid)
	// Without a listing there is nothing to compare a name with.
	if d.listed {
		d.name.Enable()
	} else {
		d.name.Disable()
	}
}

func (d *snapshotDialog) close() {
	if confirm := d.window.snapshotConfirm; confirm != nil {
		confirm.close()
	}
	d.shown.Hide()
}

func (d *snapshotDialog) submit() {
	request := d.request()
	if _, ok := lima.SnapshotCommand(request); !ok || !d.listed ||
		inventory.CheckSnapshotName(request.Tag, d.tags) != "" {
		return
	}
	d.close()
	d.window.changeSnapshot(request)
}

// snapshotConfirmation asks before a snapshot is applied or deleted.
type snapshotConfirmation struct {
	shown           *dialog.CustomDialog
	cancel, confirm *keyButton
}

func (c *snapshotConfirmation) close() {
	c.shown.Hide()
}

// confirmSnapshot explains the consequence of the action, with Cancel as the
// default choice.
func (w *Window) confirmSnapshot(action lima.Action, name, tag string, opener fyne.Focusable) {
	request := lima.SnapshotRequest{Name: name, Action: action, Tag: tag}
	command, ok := lima.SnapshotCommand(request)
	if w.snapshotConfirm != nil || !ok {
		return
	}
	label := applySnapshotLabel
	message := "The disk of " + name + " goes back to this snapshot. Changes made after it are lost."
	if action == lima.ActionSnapshotDelete {
		label = string(lima.ActionDelete)
		message = "The snapshot is removed from " + name + ". This cannot be undone."
	}

	c := &snapshotConfirmation{}
	c.cancel = newKeyButton("Cancel", theme.CancelIcon(), c.close, c.close)
	c.confirm = newKeyButton(label, theme.ConfirmIcon(), func() {
		c.close()
		if w.snapshotting != nil {
			w.snapshotting.close()
		}
		w.changeSnapshot(request)
	}, c.close)
	c.confirm.Importance = widget.DangerImportance

	text := widget.NewLabelWithStyle(command, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	text.Selectable = true
	text.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(wrappedLabel(message),
		container.NewBorder(nil, nil, captionLabel(equivalentCommand),
			NewCopyButton(func() string { return command })),
		text)
	// "Apply snapshot <name>" and "Delete snapshot <name>".
	c.shown = dialog.NewCustomWithoutButtons(string(action)+" "+tag, content, w.window)
	c.shown.SetButtons([]fyne.CanvasObject{c.cancel, c.confirm})
	w.snapshotConfirm = c
	showSizedDialog(w.window, c.shown, fyne.NewSize(createDialogWidth, 0), opener, nil,
		func() { w.snapshotConfirm = nil })
	w.window.Canvas().Focus(c.cancel)
}

// isSnapshotAction reports an action that creates, applies or deletes a snapshot.
func isSnapshotAction(action lima.Action) bool {
	return action == lima.ActionSnapshotCreate || action == lima.ActionSnapshotApply ||
		action == lima.ActionSnapshotDelete
}

// changeSnapshot runs limactl snapshot as an operation tracked by Activity.
func (w *Window) changeSnapshot(request lima.SnapshotRequest) {
	snapshots := w.creator.snapshots
	if w.list == nil || snapshots.Run == nil || snapshots.List == nil || w.tracker.Active(request.Name) {
		return
	}
	w.launch(inventory.Request{
		Env: w.env, Action: request.Action, Name: request.Name, List: w.list,
		Snapshot: request.Tag,
		Snapshots: func(ctx context.Context) ([]string, error) {
			return snapshots.List(ctx, request.Name)
		},
		Run: func(
			ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc,
		) (lima.Diagnostic, error) {
			return snapshots.Run(ctx, request, progress)
		},
	})
}

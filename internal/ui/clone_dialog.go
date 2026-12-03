package ui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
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
	cloneLabel         = "Clone"
	cloneDialogTitle   = "Clone instance "
	cloneDialogHeight  = 500
	startCloneLabel    = "Start after cloning"
	copyDiskNote       = "The copy includes the whole disk, with its snapshots."
	copyProtectionNote = "The copy is not protected against deletion."
	resetIdentityLabel = "Reset guest identity on first start"
	resetIdentityNote  = "New machine ID and SSH host keys. Users, files and credentials are still copied."
	resetLinuxOnlyNote = "Only the identity of Linux guests can be reset."
)

// cloneDialog copies a stopped instance under a new name.
type cloneDialog struct {
	window      *Window
	source      lima.Instance
	shown       *dialog.CustomDialog
	form        *fyne.Container
	disks       []lima.Disk
	disksReady  bool
	diskProblem string
	diskPlan    *widget.Label
	used        uint64
	sizeKnown   bool
	host        inventory.HostResources

	name         *confirmEntry
	nameProblem  *widget.Label
	spaceWarning *widget.Label
	reset, start *keyCheck
	// token tells the identity reset of this clone from earlier ones.
	token           string
	command         *widget.Label
	copy            *widget.Button
	confirm, cancel *keyButton
}

// showClone opens the clone dialog for a stopped instance.
func (w *Window) showClone(name string, opener fyne.Focusable) {
	if w.cloning != nil || w.list == nil || w.creator.clone == nil {
		return
	}
	instances := w.store.Snapshot().Instances
	index := slices.IndexFunc(instances, func(instance lima.Instance) bool { return instance.Name == name })
	if index < 0 || !w.check(instances[index], lima.ActionClone).Allowed {
		return
	}

	d := &cloneDialog{window: w, source: instances[index], token: newResetToken()}
	w.cloning = d

	d.cancel = newKeyButton("Cancel", theme.CancelIcon(), d.close, d.close)
	d.confirm = newKeyButton(cloneLabel, theme.ContentCopyIcon(), d.submit, d.close)
	d.confirm.Importance = widget.HighImportance

	d.form = d.newForm()
	d.name.SetText(inventory.SuggestCloneName(name, instances, w.tracker.Active))
	d.update()
	d.shown = dialog.NewCustomWithoutButtons(cloneDialogTitle+name, container.NewVScroll(d.form), w.window)
	d.shown.SetButtons([]fyne.CanvasObject{d.cancel, d.confirm})
	showSizedDialog(w.window, d.shown, fyne.NewSize(createDialogWidth, cloneDialogHeight), opener, nil,
		func() { w.cloning = nil })
	w.window.Canvas().Focus(d.name)
	d.measure()
}

func (d *cloneDialog) newForm() *fyne.Container {
	d.name = newConfirmEntry(d.close)
	d.nameProblem = problemLabel(widget.DangerImportance)

	diskNote := problemLabel(widget.MediumImportance)
	setProblem(diskNote, copyDiskNote)
	d.diskPlan = problemLabel(widget.MediumImportance)
	protection := problemLabel(widget.MediumImportance)
	text := copyProtectionNote
	if d.source.Protected {
		protection.Importance = widget.WarningImportance
		text = d.source.Name + " is protected, but the copy is not protected against deletion."
	}
	setProblem(protection, text)
	d.spaceWarning = problemLabel(widget.WarningImportance)

	d.reset = newKeyCheck(resetIdentityLabel, func(bool) { d.update() }, d.close)
	resetNote := problemLabel(widget.MediumImportance)
	if d.source.OS == "Linux" {
		setProblem(resetNote, resetIdentityNote)
	} else {
		d.reset.Disable()
		setProblem(resetNote, resetLinuxOnlyNote)
	}
	d.start = newKeyCheck(startCloneLabel, nil, d.close)
	d.command = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	d.command.Selectable = true
	d.command.Wrapping = fyne.TextWrapWord
	d.copy = NewCopyButton(func() string { return d.command.Text })
	d.name.OnChanged = func(string) { d.update() }

	return container.NewVBox(
		titled(captionLabel("Name"), d.name),
		d.nameProblem,
		diskNote,
		d.diskPlan,
		protection,
		d.spaceWarning,
		d.reset,
		resetNote,
		d.start,
		// The button stays beside the title: the command may be long, and the
		// scroll bar must not cover it.
		container.NewBorder(nil, nil, captionLabel(equivalentCommand),
			container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.Padding()*3), d.copy)),
		d.command,
	)
}

// measure compares, away from the interface, what the source occupies with the
// free space.
func (d *cloneDialog) measure() {
	w := d.window
	env, host, size := w.env, w.creator.host, w.services.DirSize
	list := w.creator.disks.List
	needsDisks := len(d.source.AdditionalDisks) > 0
	if !needsDisks && (host == nil || size == nil) {
		return
	}
	dir := d.source.Dir
	w.run(func(ctx context.Context) func() {
		measured := inventory.HostResources{FreeDiskGiB: inventory.UnknownDisk}
		var used uint64
		var known bool
		if host != nil && size != nil {
			measured = host(env)
			used, known = size(dir)
		}
		var disks []lima.Disk
		var problem string
		if needsDisks {
			problem = "The disks could not be listed."
			if list != nil {
				if observed, err := list(ctx); err == nil {
					disks, problem = observed, ""
				}
			}
		}
		return func() {
			if w.cloning == d {
				d.used, d.sizeKnown, d.host = used, known, measured
				d.disks, d.diskProblem, d.disksReady = disks, problem, true
				d.update()
			}
		}
	})
}

// request returns the clone asked for, or the problem of its name.
func (d *cloneDialog) request() (lima.CloneRequest, string, int64) {
	name := strings.TrimSpace(d.name.Text)
	snapshot := d.window.store.Snapshot()
	problem := inventory.CheckCloneName(name, snapshot.Instances, d.window.tracker.Active(name))
	request := lima.CloneRequest{Name: d.source.Name, NewName: name}
	if d.reset.Checked {
		// Lima keeps every instance in a directory with its name.
		request.ResetToken = d.token
		request.CopyDir = filepath.Join(filepath.Dir(d.source.Dir), name)
	}
	if problem != "" || len(d.source.AdditionalDisks) == 0 {
		return request, problem, 0
	}
	switch {
	case !d.disksReady:
		return request, readingDisks, 0
	case d.diskProblem != "":
		return request, d.diskProblem, 0
	case !snapshot.Loaded || snapshot.Err != nil:
		return request, "The instances could not be listed.", 0
	}
	if !filepath.IsAbs(d.window.env.LimaHome) {
		return request, "The Lima home directory is unavailable.", 0
	}
	copies, size, problem := inventory.CloneDisks(d.source, name, d.disks, snapshot.Instances)
	request.Disks, request.DisksDir = copies, filepath.Join(d.window.env.LimaHome, "_disks")
	return request, problem, size
}

func (d *cloneDialog) update() {
	request, problem, diskSize := d.request()
	setProblem(d.nameProblem, problem)
	var plan []string
	for i, disk := range request.Disks {
		plan = append(plan, disk.Source+" → "+disk.Target+fieldSeparator+diskMountText(d.source.AdditionalDisks[i]))
	}
	if len(plan) > 0 {
		plan = append([]string{"Additional disks and their data will be copied:"}, plan...)
	}
	setProblem(d.diskPlan, strings.Join(plan, "\n"))
	used := d.used
	if diskSize > 0 {
		used += min(^uint64(0)-used, uint64(diskSize))
	}
	setProblem(d.spaceWarning, inventory.CloneSpaceWarning(used, d.sizeKnown || diskSize > 0, d.host))
	command, valid := lima.CloneCommand(request)
	valid = valid && problem == ""
	if !valid {
		command = incompleteCommand
	}
	d.command.SetText(command)
	setEnabled(&d.confirm.Button, valid)
	setEnabled(d.copy, valid)
	d.form.Refresh()
}

func (d *cloneDialog) close() {
	d.shown.Hide()
}

func (d *cloneDialog) submit() {
	request, problem, _ := d.request()
	if _, ok := lima.CloneCommand(request); !ok || problem != "" {
		return
	}
	start := d.start.Checked
	d.close()
	d.window.cloneInstance(request, d.source, start)
}

// newResetToken returns 16 random hexadecimal digits.
func newResetToken() string {
	var random [8]byte
	_, _ = rand.Read(random[:]) // It never fails.
	return hex.EncodeToString(random[:])
}

// cloneInstance runs limactl clone as an operation tracked by Activity,
// optionally followed by the start of the copy.
func (w *Window) cloneInstance(request lima.CloneRequest, source lima.Instance, start bool) {
	clone := w.creator.clone
	if w.list == nil || clone == nil || w.tracker.Active(request.Name) || w.tracker.Active(request.NewName) {
		return
	}
	// Set first: the operation may end before it is returned.
	if start {
		w.followUps[request.NewName] = followUp{start: true}
	}
	w.launch(inventory.Request{
		Env: w.env, Action: lima.ActionClone, Name: request.Name, TargetName: request.NewName, List: w.list,
		Disks: w.creator.disks.List, CloneDisks: request.Disks,
		Confirm: inventory.ConfirmClone(source, request.Disks...),
		Recheck: func(current lima.Instance) error {
			if !slices.Equal(source.AdditionalDisks, current.AdditionalDisks) {
				return errors.New("the attached disks changed; reopen Clone to review them")
			}
			return nil
		},
		Run: func(
			ctx context.Context, _ lima.Action, _ string, progress lima.ProgressFunc,
		) (lima.Diagnostic, error) {
			return clone(ctx, request, progress)
		},
	})
}

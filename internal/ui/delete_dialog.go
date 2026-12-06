package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	irreversibleWarning = "This cannot be undone."
	typeNameInstruction = "Type the instance name to confirm"
)

// confirmEntry is the field where the name is typed. Enter does nothing in it, so
// that a deletion needs the Delete button, and Escape cancels.
type confirmEntry struct {
	widget.Entry
	onEscape func()
}

func newConfirmEntry(onEscape func()) *confirmEntry {
	entry := &confirmEntry{onEscape: onEscape}
	entry.ExtendBaseWidget(entry)
	return entry
}

// TypedKey handles a key while the field has the focus.
func (e *confirmEntry) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyEscape:
		e.onEscape()
	case fyne.KeyReturn, fyne.KeyEnter:
	default:
		e.Entry.TypedKey(event)
	}
}

// keyButton is a button that, while focused, is also used with Enter and lets
// Escape cancel the dialog. The button of Fyne only handles the space bar.
type keyButton struct {
	widget.Button
	onEscape func()
}

func newKeyButton(label string, icon fyne.Resource, tapped, onEscape func()) *keyButton {
	button := &keyButton{Button: widget.Button{Text: label, Icon: icon, OnTapped: tapped}, onEscape: onEscape}
	button.ExtendBaseWidget(button)
	return button
}

// TypedKey handles a key while the button has the focus.
func (b *keyButton) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyEscape:
		b.onEscape()
	case fyne.KeyReturn, fyne.KeyEnter:
		if !b.Disabled() {
			b.OnTapped()
		}
	default:
		b.Button.TypedKey(event)
	}
}

// confirmDelete asks the user to type the name of the instance before deleting it
// (FR-032). onConfirm is only called after the Delete button is used with the
// exact name; the comparison is case sensitive and spaces are not removed.
func confirmDelete(window fyne.Window, name string, opener fyne.Focusable, onConfirm func()) {
	var shown *modalDialog
	cancelDialog := func() { shown.Hide() }
	entry := newConfirmEntry(cancelDialog)

	confirm := newKeyButton(string(lima.ActionDelete), nil, func() {
		if entry.Text != name {
			return
		}
		shown.Hide()
		onConfirm()
	}, cancelDialog)
	confirm.Importance = widget.DangerImportance
	confirm.Disable()
	entry.OnChanged = func(text string) { setEnabled(&confirm.Button, text == name) }

	warning := wrappedLabel(irreversibleWarning)
	warning.Importance = widget.DangerImportance
	content := container.NewVBox(warning, titled(captionLabel(typeNameInstruction), entry))
	if command, ok := lima.CLICommand(lima.ActionDelete, name); ok {
		content.Add(captionLabel("Equivalent command"))
		content.Add(codeStrip(command))
	}

	title, subtitle := modalHeader("Delete instance "+name+"?", "This removes the disk and all snapshots permanently")
	shown = newModal(window, title, subtitle, modalScroll(content), nil, widget.DangerImportance,
		func(dismiss func()) []fyne.CanvasObject { return confirmationActions(dismiss, confirm) })
	showAutoHeightModal(window, shown, content, 520, opener, nil)
	window.Canvas().Focus(entry)
}

// keyCheck is a check box that lets Escape cancel the dialog.
type keyCheck struct {
	widget.Check
	onEscape func()
}

func newKeyCheck(label string, changed func(bool), onEscape func()) *keyCheck {
	check := &keyCheck{Check: widget.Check{Text: label, OnChanged: changed}, onEscape: onEscape}
	check.ExtendBaseWidget(check)
	return check
}

// TypedKey handles a key while the check box has the focus.
func (c *keyCheck) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeyEscape {
		c.onEscape()
	}
}

// keySelect is a list of options that lets Escape cancel the dialog.
type keySelect struct {
	widget.Select
	onEscape func()
}

// newKeySelect builds the widget directly: widget.NewSelect translates its
// placeholder, which fails with some locales.
func newKeySelect(changed func(string), onEscape func()) *keySelect {
	list := &keySelect{Select: widget.Select{OnChanged: changed, PlaceHolder: " "}, onEscape: onEscape}
	list.ExtendBaseWidget(list)
	return list
}

// TypedKey handles a key while the list has the focus.
func (s *keySelect) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeyEscape {
		s.onEscape()
		return
	}
	s.Select.TypedKey(event)
}

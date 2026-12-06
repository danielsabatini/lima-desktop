package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	interruptWarning = "Processes running in the guest will be terminated."
	startingStopNote = "The instance is still starting. Stopping interrupts the start and may take " +
		"a few minutes: Lima forces the shutdown if the guest does not respond."
)

// confirmAction asks before an action that interrupts or unprotects an
// instance. onConfirm is only called if the user confirms. opener gets the
// focus back when the dialog closes.
func confirmAction(
	window fyne.Window, action lima.Action, name string, starting bool, opener fyne.Focusable, onConfirm func(),
) {
	// Stop and Restart interrupt the guest.
	warning := interruptWarning
	subtitle := ""
	switch {
	case action == lima.ActionUnprotect:
		warning = unprotectWarning
	case action == lima.ActionStop && starting:
		warning = startingStopNote
		subtitle = "The instance is still starting"
	}
	content := container.NewVBox(wrappedLabel(warning))
	if command, ok := lima.CLICommand(action, name); ok {
		content.Add(captionLabel("Equivalent command"))
		content.Add(codeStrip(command))
	}

	showConfirmation(window, confirmOptions{
		title: string(action) + " instance " + name + "?", subtitle: subtitle,
		action: string(action), body: content, opener: opener, onConfirm: onConfirm,
	})
}

type confirmOptions struct {
	title, subtitle, action string
	body                    fyne.CanvasObject
	opener                  fyne.Focusable
	onConfirm               func()
	onClose                 []func()
}

func showConfirmation(window fyne.Window, opts confirmOptions) {
	title, subtitle := modalHeader(opts.title, opts.subtitle)
	var confirm *keyButton
	shown := newModal(window, title, subtitle, modalScroll(opts.body), nil, widget.WarningImportance, func(dismiss func()) []fyne.CanvasObject {
		confirm = newKeyButton(opts.action, nil, func() {
			dismiss()
			opts.onConfirm()
		}, dismiss)
		confirm.Importance = widget.WarningImportance
		return confirmationActions(dismiss, confirm)
	})
	showAutoHeightModal(window, shown, opts.body, 500, opts.opener, confirm.OnTapped, opts.onClose...)
}

func confirmationActions(dismiss func(), confirm *keyButton) []fyne.CanvasObject {
	cancel := newKeyButton("Cancel", nil, dismiss, dismiss)
	cancel.Importance = widget.LowImportance
	return []fyne.CanvasObject{cancel, confirm}
}

// showSizedDialog shows a dialog that Escape closes and, if onEnter is not nil, Enter
// confirms; Fyne dialogs do not handle these keys. When it closes, the focus
// goes to the control that opened it: a click does not focus a button, so the
// previous focus cannot be relied on.
// A height of zero fits the content. Each of onClose runs when the dialog closes.
func showSizedDialog(
	window fyne.Window, shown *modalDialog, size fyne.Size, opener fyne.Focusable, onEnter func(),
	onClose ...func(),
) {
	canvas := window.Canvas()
	previousKeys := canvas.OnTypedKey()
	// The canvas receives keys only while no widget has the focus.
	canvas.Unfocus()

	shown.SetOnClosed(func() {
		canvas.SetOnTypedKey(previousKeys)
		if opener != nil {
			canvas.Focus(opener)
		}
		for _, closed := range onClose {
			closed()
		}
	})
	if size.Height == 0 {
		size.Height = shown.MinSize().Height
	}
	available := canvas.Size().Subtract(fyne.NewSquareSize(48))
	size = fyne.NewSize(min(size.Width, available.Width), min(size.Height, available.Height))
	// Sized before it is shown, so that it is centred with its final size.
	shown.Resize(size)
	shown.Show()
	canvas.SetOnTypedKey(func(event *fyne.KeyEvent) {
		switch event.Name {
		case fyne.KeyEscape:
			shown.Hide()
		case fyne.KeyReturn, fyne.KeyEnter:
			if onEnter != nil {
				onEnter()
			}
		}
	})
}

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"lima-desktop/internal/lima"
)

const (
	dialogWidth      = 520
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
	switch {
	case action == lima.ActionUnprotect:
		warning = unprotectWarning
	case action == lima.ActionStop && starting:
		warning = startingStopNote
	}
	content := container.NewVBox(wrappedLabel(warning))
	if command, ok := lima.CLICommand(action, name); ok {
		content.Add(wrappedLabel("Equivalent command:"))
		content.Add(commandRow(command))
	}

	title := string(action) + " instance " + name + "?"
	confirmation := dialog.NewCustomConfirm(title, string(action), "Cancel", content, func(confirmed bool) {
		if confirmed {
			onConfirm()
		}
	}, window)
	showDialog(window, confirmation, 0, opener, confirmation.Confirm)
}

// showDialog shows a dialog that Escape closes and, if onEnter is not nil, Enter
// confirms; Fyne dialogs do not handle these keys. When it closes, the focus
// goes to the control that opened it: a click does not focus a button, so the
// previous focus cannot be relied on.
// A height of zero fits the content. Each of onClose runs when the dialog closes.
func showDialog(
	window fyne.Window, shown dialog.Dialog, height float32, opener fyne.Focusable, onEnter func(),
	onClose ...func(),
) {
	showSizedDialog(window, shown, fyne.NewSize(dialogWidth, height), opener, onEnter, onClose...)
}

func showSizedDialog(
	window fyne.Window, shown dialog.Dialog, size fyne.Size, opener fyne.Focusable, onEnter func(),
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

package ui

import "fyne.io/fyne/v2/dialog"

const (
	quitTitle   = "Quit Lima Desktop?"
	quitWarning = "Operations are still running. Closing Lima Desktop will not stop them."
)

// requestClose handles the request to close the window. With operations running
// it warns first (FR-048). Closing never acts on the instances: limactl keeps
// running on its own (FR-047).
func (w *Window) requestClose() {
	if w.tracker.ActiveCount() == 0 {
		w.window.Close()
		return
	}
	if w.quitting {
		return
	}
	w.quitting = true
	confirmation := dialog.NewCustomConfirm(quitTitle, "Quit", "Cancel", wrappedLabel(quitWarning),
		func(confirmed bool) {
			w.quitting = false
			if confirmed {
				w.window.Close()
			}
		}, w.window)
	showDialog(w.window, confirmation, 0, nil, confirmation.Confirm)
}

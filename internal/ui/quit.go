package ui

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
	showConfirmation(w.window, confirmOptions{
		title: quitTitle, subtitle: "Operations are still running", action: "Quit",
		body: wrappedLabel(quitWarning), onConfirm: w.window.Close,
		onClose: []func(){func() { w.quitting = false }},
	})
}

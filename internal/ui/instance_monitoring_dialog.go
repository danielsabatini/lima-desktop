package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const instanceMonitoringDialogTitle = "Instance monitoring"

// showInstanceMonitoring opens the modal Instance monitoring dialog for the
// selected instance, from the monitoring button of the actions.
func (w *Window) showInstanceMonitoring(name string, opener fyne.Focusable) {
	if w.monitoring != nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	instance, ok := w.instanceNamed(name)
	if !ok {
		return
	}
	var area *dialog.CustomDialog
	view := newMonitoringView(func() { w.openMonitoringSettings(area) })
	view.showInstance(instance)
	view.show(w.monitor.InstanceSnapshot())
	w.monitoring = view

	closeDialog := func() { area.Hide() }
	closer := newKeyButton("Close", nil, closeDialog, closeDialog)
	area = dialog.NewCustomWithoutButtons(instanceMonitoringDialogTitle, view.content, w.window)
	area.SetButtons([]fyne.CanvasObject{closer})
	showSizedDialog(w.window, area, fyne.NewSize(settingsDialogWidth, troubleshootHeight), opener, nil, func() {
		if w.monitoring == view {
			w.monitoring = nil
		}
	})
}

// showMonitoring updates the Instance monitoring dialog, when open, with the
// latest snapshot and the current state of its instance.
func (w *Window) showMonitoring(snap inventory.InstanceMonitorSnapshot) {
	if w.monitoring == nil {
		return
	}
	if instance, ok := w.instanceNamed(w.monitoring.title.Text); ok {
		w.monitoring.showInstance(instance)
	}
	w.monitoring.show(snap)
}

func (w *Window) instanceNamed(name string) (lima.Instance, bool) {
	for _, instance := range w.listing.instances {
		if instance.Name == name {
			return instance, true
		}
	}
	return lima.Instance{}, false
}

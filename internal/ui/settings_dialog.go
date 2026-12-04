package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	settingsDialogTitle  = "Settings"
	settingsDialogWidth  = 680
	settingsSectionWidth = 140
)

// settingsSection describes one section in the Settings dialog.
type settingsSection struct {
	name    string
	content func(closeDialog func()) fyne.CanvasObject
}

// showSettings opens the modal Settings dialog with the section list on the
// left and the selected section content on the right. Troubleshoot is the
// initial section and starts selected.
func (w *Window) showSettings(operation *inventory.Operation, opener fyne.Focusable) {
	if w.window.Canvas().Overlays().Top() != nil {
		return
	}
	sections := []settingsSection{
		{
			name: "Troubleshoot",
			content: func(closeDialog func()) fyne.CanvasObject {
				return w.troubleshootContent(operation, closeDialog)
			},
		},
		{
			name: "Monitoring",
			content: func(func()) fyne.CanvasObject {
				return w.monitoringSettingsContent()
			},
		},
	}

	var area *dialog.CustomDialog
	closeDialog := func() { area.Hide() }

	detail := container.NewStack()
	list := newKeyList(
		func() int { return len(sections) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			if label, ok := item.(*widget.Label); ok {
				label.SetText(sections[id].name)
			}
		},
		func(id widget.ListItemID) {
			detail.Objects = []fyne.CanvasObject{
				container.NewVScroll(sections[id].content(closeDialog)),
			}
			detail.Refresh()
		},
		closeDialog,
	)
	list.Select(0)

	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSize(settingsSectionWidth, 0))
	nav := container.NewBorder(nil, nil, nil, widget.NewSeparator(), container.NewStack(spacer, list))
	body := container.NewBorder(nil, nil, nav, nil, detail)

	closer := newKeyButton("Close", nil, closeDialog, closeDialog)
	area = dialog.NewCustomWithoutButtons(settingsDialogTitle, body, w.window)
	area.SetButtons([]fyne.CanvasObject{closer})
	showSizedDialog(w.window, area, fyne.NewSize(settingsDialogWidth, troubleshootHeight), opener, nil, func() {
		w.settingsHostCheck = nil
		w.settingsInstanceCheck = nil
	})
}

func (w *Window) monitoringSettingsContent() fyne.CanvasObject {
	hostCheck := newSyncedCheck("Host monitoring", w.setHostMonitoring)
	hostCheck.setChecked(w.monitor.HostSnapshot().Enabled)
	instanceCheck := newSyncedCheck("Instance monitoring", w.setInstanceMonitoring)
	instanceCheck.setChecked(w.monitor.InstanceSnapshot().Enabled)
	w.settingsHostCheck = hostCheck
	w.settingsInstanceCheck = instanceCheck

	return container.NewVBox(
		sectionTitle("Monitoring"),
		wrappedLabel("Collect local resource usage without agents or elevated privileges every 5 seconds. "+
			"Instance monitoring collects guest metrics only for the currently selected Linux instance."),
		widget.NewSeparator(),
		hostCheck,
		wrappedCaption("Collect CPU, memory and Lima storage usage of this computer."),
		instanceCheck,
		wrappedCaption("Collect live CPU, memory, root filesystem and host disk usage for the selected Linux instance."),
	)
}

// keyList is a section list that lets Escape close the Settings dialog.
type keyList struct {
	widget.List
	onEscape func()
}

func newKeyList(
	length func() int,
	create func() fyne.CanvasObject,
	update func(widget.ListItemID, fyne.CanvasObject),
	selected func(widget.ListItemID),
	onEscape func(),
) *keyList {
	list := &keyList{
		List: widget.List{
			Length:     length,
			CreateItem: create,
			UpdateItem: update,
			OnSelected: selected,
		},
		onEscape: onEscape,
	}
	list.ExtendBaseWidget(list)
	return list
}

// TypedKey handles a key while the section list has the focus.
func (l *keyList) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeyEscape {
		l.onEscape()
		return
	}
	l.List.TypedKey(event)
}

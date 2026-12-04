package ui

import (
	"image/color"
	"strconv"
	"time"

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
			content: func(closeDialog func()) fyne.CanvasObject {
				return w.monitoringSettingsContent(closeDialog)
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
		w.settingsIntervalEntry = nil
		w.settingsRetentionEntry = nil
	})
}

func (w *Window) monitoringSettingsContent(closeDialog func()) fyne.CanvasObject {
	hostCheck := newSyncedCheck("Host monitoring", w.setHostMonitoring)
	hostCheck.setChecked(w.monitor.HostSnapshot().Enabled)
	instanceCheck := newSyncedCheck("Instance monitoring", w.setInstanceMonitoring)
	instanceCheck.setChecked(w.monitor.InstanceSnapshot().Enabled)
	w.settingsHostCheck = hostCheck
	w.settingsInstanceCheck = instanceCheck

	interval, retention := w.monitor.Timing()
	intervalEntry := newConfirmEntry(closeDialog)
	intervalEntry.SetText(strconv.Itoa(max(1, int(interval/time.Second))))
	retentionEntry := newConfirmEntry(closeDialog)
	retentionEntry.SetText(strconv.Itoa(max(1, int(retention/time.Minute))))
	w.settingsIntervalEntry = intervalEntry
	w.settingsRetentionEntry = retentionEntry

	statusLabel := wrappedCaption("")
	applyBtn := newKeyButton("Apply", nil, func() {
		w.applyMonitoringTimingFromSettings(intervalEntry.Text, retentionEntry.Text, statusLabel)
	}, closeDialog)

	timingRow := container.NewGridWithColumns(2,
		tightBox(detailCaptionLabel("Collection interval (seconds)"), intervalEntry, detailCaptionLabel("Allowed: 2 to 60 seconds")),
		tightBox(detailCaptionLabel("History retention (minutes)"), retentionEntry, detailCaptionLabel("Allowed: 5 to 60 minutes")),
	)

	return container.NewVBox(
		sectionTitle("Monitoring"),
		wrappedCaption("Read-only local collection without agents or elevated privileges. Instance monitoring queries only the selected Linux instance."),
		hostCheck.Check,
		wrappedCaption("Collect CPU, memory and Lima storage usage of this computer."),
		instanceCheck.Check,
		wrappedCaption("Collect live CPU, memory, storage and I/O usage for the selected Linux instance."),
		widget.NewSeparator(),
		timingRow,
		container.NewBorder(nil, nil, applyBtn, nil, container.NewCenter(statusLabel)),
	)
}

func (w *Window) applyMonitoringTimingFromSettings(rawInterval, rawRetention string, status *widget.Label) {
	intervalSeconds, err := ParseMonitoringInterval(rawInterval)
	if err != nil {
		status.Importance = widget.WarningImportance
		setText(status, err.Error())
		return
	}
	retentionMinutes, err := ParseMonitoringRetention(rawRetention)
	if err != nil {
		status.Importance = widget.WarningImportance
		setText(status, err.Error())
		return
	}
	if err := w.setMonitoringTiming(intervalSeconds, retentionMinutes); err != nil {
		status.Importance = widget.WarningImportance
		setText(status, err.Error())
		return
	}
	status.Importance = widget.MediumImportance
	setText(status, "Saved")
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

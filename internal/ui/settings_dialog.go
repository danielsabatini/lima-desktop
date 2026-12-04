package ui

import (
	"image/color"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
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

const (
	troubleshootSection = 0
	monitoringSection   = 1
)

// showSettings opens the modal Settings dialog with the section list on the
// left and the selected section content on the right. Troubleshoot is the
// initial section and starts selected.
func (w *Window) showSettings(operation *inventory.Operation, opener fyne.Focusable) {
	w.showSettingsSection(operation, opener, troubleshootSection)
}

// openMonitoringSettings closes the dialog in front, if any, and opens
// Settings on the Monitoring section, where monitoring is enabled.
func (w *Window) openMonitoringSettings(current dialog.Dialog) {
	if current != nil {
		current.Hide()
	}
	w.showSettingsSection(nil, w.bar.settings, monitoringSection)
}

func (w *Window) showSettingsSection(operation *inventory.Operation, opener fyne.Focusable, initial int) {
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
	list.Select(initial)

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
	})
}

func (w *Window) monitoringSettingsContent(closeDialog func()) fyne.CanvasObject {
	hostCheck := newSyncedCheck("Host monitoring", w.setHostMonitoring)
	hostCheck.setChecked(w.monitor.HostSnapshot().Enabled)
	instanceCheck := newSyncedCheck("Instance monitoring", w.setInstanceMonitoring)
	instanceCheck.setChecked(w.monitor.InstanceSnapshot().Enabled)
	w.settingsHostCheck = hostCheck
	w.settingsInstanceCheck = instanceCheck

	interval, _ := w.monitor.Timing()
	intervalEntry := newConfirmEntry(closeDialog)
	intervalEntry.SetText(strconv.Itoa(max(1, int(interval/time.Second))))
	w.settingsIntervalEntry = intervalEntry

	statusLabel := wrappedCaption("")
	var intervalSection *fyne.Container
	applyBtn := newKeyButton("Apply", nil, func() {
		w.applyMonitoringIntervalFromSettings(intervalEntry.Text, statusLabel)
		intervalSection.Refresh()
	}, closeDialog)

	hostGroup := container.New(layout.NewCustomPaddedVBoxLayout(0),
		hostCheck.Check,
		wrappedCaption("Collect CPU, memory and Lima storage usage of this computer."),
	)
	instanceGroup := container.New(layout.NewCustomPaddedVBoxLayout(0),
		instanceCheck.Check,
		wrappedCaption("Collect live CPU, memory, storage and I/O usage of the Linux instance opened from its monitoring button."),
	)

	intervalWidth := canvas.NewRectangle(color.Transparent)
	intervalWidth.SetMinSize(fyne.NewSize(96, 0))
	intervalBox := container.NewStack(intervalWidth, intervalEntry)
	intervalRow := container.NewBorder(nil, nil, container.NewHBox(intervalBox, applyBtn), nil, statusLabel)
	intervalSection = container.New(layout.NewCustomPaddedVBoxLayout(2),
		detailCaptionLabel("Collection interval (seconds)"),
		intervalRow,
		detailCaptionLabel("Allowed: 2 to 60 seconds"),
	)

	pad := theme.Padding()
	return container.New(layout.NewCustomPaddedLayout(0, 0, pad, pad), container.NewVBox(
		sectionTitle("Monitoring"),
		wrappedCaption("Read-only local collection without agents or elevated privileges. These settings apply to every monitoring screen."),
		hostGroup,
		instanceGroup,
		widget.NewSeparator(),
		intervalSection,
	))
}

func (w *Window) applyMonitoringIntervalFromSettings(rawInterval string, status *widget.Label) {
	intervalSeconds, err := ParseMonitoringInterval(rawInterval)
	if err != nil {
		status.Importance = widget.WarningImportance
		setText(status, err.Error())
		return
	}
	if err := w.setMonitoringInterval(intervalSeconds); err != nil {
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

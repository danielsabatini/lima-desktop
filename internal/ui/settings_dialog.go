package ui

import (
	"image/color"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	settingsDialogTitle  = "Settings"
	settingsDialogWidth  = 680
	settingsSectionWidth = 176
)

// settingsSection describes one section in the Settings dialog.
type settingsSection struct {
	name    string
	summary string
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
func (w *Window) openMonitoringSettings(current interface{ Hide() }) {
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
			name:    "Troubleshoot",
			summary: "Logs, diagnostics and environment check",
			content: func(closeDialog func()) fyne.CanvasObject {
				return w.troubleshootContent(operation, closeDialog)
			},
		},
		{
			name:    "Monitoring",
			summary: "Read-only local collection without agents or elevated privileges",
			content: func(closeDialog func()) fyne.CanvasObject {
				return w.monitoringSettingsContent(closeDialog)
			},
		},
	}

	var area *modalDialog
	closeDialog := func() { area.Hide() }

	title, subtitle := modalTitle("")
	subtitle.Show()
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
			setText(title, sections[id].name)
			setModalSubtitle(subtitle, sections[id].summary)
			detail.Objects = []fyne.CanvasObject{
				modalScroll(sections[id].content(closeDialog)),
			}
			detail.Refresh()
		},
		closeDialog,
	)
	list.HideSeparators = true
	list.Select(initial)

	sidebar := modalSidebar(settingsDialogTitle, "", settingsSectionWidth, list)
	area = newModal(w.window, title, subtitle, detail, sidebar, widget.MediumImportance, closeAction)
	showSizedDialog(w.window, area, fyne.NewSize(660, troubleshootHeight), opener, nil, func() {
		w.settingsHostCheck = nil
		w.settingsInstanceCheck = nil
		w.settingsIntervalEntry = nil
	})
}

func (w *Window) monitoringSettingsContent(closeDialog func()) fyne.CanvasObject {
	hostCheck := newSyncedCheck("", w.setHostMonitoring)
	hostCheck.setChecked(w.monitor.HostSnapshot().Enabled)
	instanceCheck := newSyncedCheck("", w.setInstanceMonitoring)
	instanceCheck.setChecked(w.monitor.InstanceSnapshot().Enabled)
	w.settingsHostCheck = hostCheck
	w.settingsInstanceCheck = instanceCheck

	intervalEntry := newConfirmEntry(closeDialog)
	intervalEntry.SetText(strconv.Itoa(max(1, int(w.monitor.Interval()/time.Second))))
	w.settingsIntervalEntry = intervalEntry

	statusLabel := wrappedCaption("")
	var intervalSection *fyne.Container
	applyBtn := newKeyButton("Apply", nil, func() {
		w.applyMonitoringIntervalFromSettings(intervalEntry.Text, statusLabel)
		intervalSection.Refresh()
	}, closeDialog)

	hostGroup := settingRow("Host monitoring",
		"Collect CPU, memory and Lima storage usage of this computer.", hostCheck.Check)
	instanceGroup := settingRow("Instance monitoring",
		"Collect live CPU, memory, storage and I/O usage of the Linux instance opened from its monitoring button.",
		instanceCheck.Check)

	intervalWidth := canvas.NewRectangle(color.Transparent)
	intervalWidth.SetMinSize(fyne.NewSize(96, 0))
	intervalBox := container.NewStack(intervalWidth, intervalEntry)
	intervalRow := settingRow("Collection interval (seconds)", "Allowed: 2 to 60 seconds",
		container.NewHBox(intervalBox, applyBtn))
	intervalSection = container.New(layout.NewCustomPaddedVBoxLayout(2),
		intervalRow,
		statusLabel,
	)

	pad := theme.Padding()
	return container.New(layout.NewCustomPaddedLayout(0, 0, pad, pad), container.NewVBox(
		wrappedCaption("These settings apply to every monitoring screen."),
		hostGroup,
		widget.NewSeparator(),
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

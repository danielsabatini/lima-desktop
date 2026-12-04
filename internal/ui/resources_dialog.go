package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	resourcesDialogTitle       = "Resources"
	hostMonitoringDisabledNote = "Host monitoring is disabled. Enable it in Settings."
)

// resourcesDialog shows the Host overview card: the platform and logical CPUs,
// usage bars for CPU, memory and Lima storage and, where collected, the disk
// and network rates of this computer. While host monitoring is disabled, a
// note below the header takes the place of the metrics and leads to Settings.
type resourcesDialog struct {
	window *Window
	shown  *dialog.CustomDialog
	body   *container.Scroll

	hostSubtitle *widget.Label
	hostError    *widget.Label
	disabled     *fyne.Container
	hostGrid     *fyne.Container

	cpuRow     *usageRow
	memoryRow  *usageRow
	storageRow *usageRow
	hostCPU    *widget.Label

	ioGrid    *fyne.Container
	diskRead  *widget.Label
	diskWrite *widget.Label
	netRX     *widget.Label
	netTX     *widget.Label
}

// showResources opens the modal Resources dialog with the Host overview card.
func (w *Window) showResources(opener fyne.Focusable) {
	if w.resourcing != nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	var area *dialog.CustomDialog
	closeDialog := func() { area.Hide() }

	cpuRow := newUsageRow(newRowTitle("CPU"))
	memRow := newUsageRow(newRowTitle("Memory"))
	storageRow := newUsageRow(newRowTitle("Storage"))
	ioGrid := container.NewVBox(widget.NewSeparator())
	diskRead, diskWrite, netRX, netTX := addRateGrid(ioGrid)

	hostSubtitle := newCardSubtitle(hostPlatformName())

	hostError := wrappedCaption("")
	hostError.Importance = widget.WarningImportance
	hostError.Hide()
	disabled := newDisabledNote(hostMonitoringDisabledNote, func() { w.openMonitoringSettings(area) })
	hostGrid := container.NewVBox(cpuRow.content, memRow.content, storageRow.content, ioGrid)
	hostCard := newFrame(container.NewVBox(
		cardHeader(theme.ComputerIcon(), newCardTitle("Host overview"), hostSubtitle, nil),
		widget.NewSeparator(),
		hostError,
		disabled,
		hostGrid,
	))

	body := container.NewVScroll(container.NewVBox(hostCard))

	d := &resourcesDialog{
		window:       w,
		body:         body,
		hostSubtitle: hostSubtitle,
		hostError:    hostError,
		disabled:     disabled,
		hostGrid:     hostGrid,
		cpuRow:       cpuRow,
		memoryRow:    memRow,
		storageRow:   storageRow,
		hostCPU:      cpuRow.value,
		ioGrid:       ioGrid,
		diskRead:     diskRead,
		diskWrite:    diskWrite,
		netRX:        netRX,
		netTX:        netTX,
	}
	w.resourcing = d
	d.refresh()

	closer := newKeyButton("Close", nil, closeDialog, closeDialog)
	area = dialog.NewCustomWithoutButtons(resourcesDialogTitle, body, w.window)
	area.SetButtons([]fyne.CanvasObject{closer})
	d.shown = area
	showSizedDialog(w.window, area, fyne.NewSize(settingsDialogWidth, troubleshootHeight), opener, nil, func() {
		if w.resourcing == d {
			w.resourcing = nil
		}
	})
}

func (d *resourcesDialog) refresh() {
	d.updateHost(d.window.monitor.HostSnapshot())
	d.hostGrid.Refresh()
	d.body.Refresh()
}

func (d *resourcesDialog) updateHost(snap inventory.HostSnapshot) {
	logical := ""
	if snap.LogicalCPUsKnown && snap.LogicalCPUs > 0 {
		logical = fmt.Sprintf("%d logical CPUs", snap.LogicalCPUs)
	}
	subtitle := hostPlatformName()
	if logical != "" {
		subtitle += " · " + logical
	}
	setText(d.hostSubtitle, subtitle)

	off := snap.Status == inventory.MonitorDisabled
	setVisible(d.disabled, off)
	setVisible(d.hostGrid, !off)
	if off {
		d.hostError.Hide()
		return
	}
	if (snap.Status == inventory.MonitorStale || snap.Status == inventory.MonitorFailed) && snap.Error != "" {
		setText(d.hostError, snap.Error)
		d.hostError.Show()
	} else {
		d.hostError.Hide()
	}

	cpu := notAvailable
	if snap.CPUPercent.Known {
		cpu = FormatPercent(snap.CPUPercent.Value)
	}
	d.cpuRow.show(cpu, logical, usageFraction(snap.CPUPercent.Value), snap.CPUPercent.Known)
	d.memoryRow.show(formatUsedOfTotal(snap.Memory.Used, snap.Memory.Total, snap.Memory.Known),
		formatAvailable(snap.Memory.Available, snap.Memory.Known),
		usageFraction(snap.Memory.Percent), snap.Memory.Known)
	d.storageRow.show(formatUsedOfTotal(snap.Storage.Used, snap.Storage.Total, snap.Storage.Known),
		formatAvailable(snap.Storage.Available, snap.Storage.Known),
		usageFraction(snap.Storage.Percent), snap.Storage.Known)
	d.updateHostIO(snap)
}

// updateHostIO shows the disk and network rates of this computer, or hides
// them where the platform does not collect them.
func (d *resourcesDialog) updateHostIO(snap inventory.HostSnapshot) {
	if !snap.IOSupported {
		d.ioGrid.Hide()
		return
	}
	d.ioGrid.Show()
	read, write := formatStorageRates(snap.StorageIO)
	setText(d.diskRead, read)
	setText(d.diskWrite, write)
	rx, tx := formatNetworkRateParts(snap.NetworkIO)
	setText(d.netRX, rx)
	setText(d.netTX, tx)
}

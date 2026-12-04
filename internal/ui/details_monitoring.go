package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	enableInstanceMonitoringLabel  = "Enable instance monitoring"
	instanceMonitoringDisabledNote = "Instance monitoring is disabled. Enable it above or in Settings to collect live usage for the selected instance."
	instanceMonitoringNotRunning   = "Guest metrics are unavailable while the instance is not running."
	instanceMonitoringStarting     = "Waiting for the instance to finish starting before collecting guest metrics."
	instanceMonitoringLinuxOnly    = "Guest metrics are supported on Linux instances only."
	monitoringCollectingLabel      = "Collecting…"
	monitoringDisabledLabel        = "Disabled"
	monitoringNotRunningLabel      = "Not running"
	monitoringStartingLabel        = "Starting…"
	monitoringUnsupportedOSLabel   = "Linux guests only"
	monitoringFailedLabel          = "Failed"
	monitoringTimeFormat           = "15:04:05"
)

// syncedCheck wraps a native widget.Check so programmatic updates do not fire
// onToggle. Callers place Check directly into containers so Fyne's renderer
// always refreshes the widget present in the canvas tree.
type syncedCheck struct {
	Check   *widget.Check
	syncing bool
}

func newSyncedCheck(label string, onToggle func(bool)) *syncedCheck {
	sc := &syncedCheck{}
	sc.Check = widget.NewCheck(label, func(checked bool) {
		if sc.syncing {
			return
		}
		if onToggle != nil {
			onToggle(checked)
		}
	})
	return sc
}

func (c *syncedCheck) setChecked(checked bool) {
	if c.Check.Checked == checked {
		return
	}
	c.syncing = true
	c.Check.SetChecked(checked)
	c.syncing = false
}

// monitoringView is the Monitoring tab of the instance details panel. It shows
// the overview of the selected instance: usage bars for CPU, memory and the
// root filesystem, a grid of activity rates and the uptime, inside a scroll
// below the toggle that keeps the fixed tab frame height.
type monitoringView struct {
	toggle       *syncedCheck
	status       *widget.Label
	notice       *widget.Label
	disabledNote *widget.Label
	grid         *fyne.Container

	cpuRow    *usageRow
	memoryRow *usageRow
	rootFSRow *usageRow
	cpu       *widget.Label
	memory    *widget.Label
	rootFS    *widget.Label
	diskRead  *widget.Label
	diskWrite *widget.Label
	netRX     *widget.Label
	netTX     *widget.Label
	uptime    *widget.Label

	cpuTrigger    *metricTrigger
	memoryTrigger *metricTrigger
	diskTrigger   *metricTrigger
	netTrigger    *metricTrigger

	scroll   *container.Scroll
	content  *fyne.Container
	instance string
}

func newMonitoringView(onToggle func(bool), onOpenChart func(inventory.ChartMetric, fyne.Focusable)) *monitoringView {
	open := func(metric inventory.ChartMetric) func(fyne.Focusable) {
		return func(opener fyne.Focusable) {
			if onOpenChart != nil {
				onOpenChart(metric, opener)
			}
		}
	}
	cpuTrigger := newRowTrigger("CPU", open(inventory.ChartGuestCPU), nil)
	memTrigger := newRowTrigger("Memory", open(inventory.ChartGuestMemory), nil)
	cpuRow := newUsageRow(cpuTrigger)
	memRow := newUsageRow(memTrigger)
	rootRow := newUsageRow(newRowTitle("Storage"))

	diskTrigger := newMetricTrigger("Disk read", open(inventory.ChartGuestStorageIO), nil)
	netTrigger := newMetricTrigger("Network RX", open(inventory.ChartGuestNetworkIO), nil)
	readTile, diskRead := metricTile(diskTrigger)
	writeTile, diskWrite := metricTile(newMetricTrigger("Disk write", open(inventory.ChartGuestStorageIO), nil))
	rxTile, netRX := metricTile(netTrigger)
	txTile, netTX := metricTile(newMetricTrigger("Network TX", open(inventory.ChartGuestNetworkIO), nil))
	uptimeRow, uptime := keyValueRow("Uptime")

	status := newStatusLabel()
	toggle := newSyncedCheck(enableInstanceMonitoringLabel, onToggle)

	notice := wrappedCaption("")
	notice.Hide()
	disabledNote := wrappedLabel(instanceMonitoringDisabledNote)
	grid := container.NewVBox(
		cpuRow.content,
		memRow.content,
		rootRow.content,
		widget.NewSeparator(),
		container.NewGridWithColumns(2, readTile, writeTile, rxTile, txTile),
		widget.NewSeparator(),
		uptimeRow,
	)

	topBar := container.NewBorder(nil, nil, toggle.Check, container.NewCenter(status))
	scroll := container.NewVScroll(container.NewVBox(notice, disabledNote, grid))
	view := &monitoringView{
		toggle:        toggle,
		status:        status,
		notice:        notice,
		disabledNote:  disabledNote,
		grid:          grid,
		cpuRow:        cpuRow,
		memoryRow:     memRow,
		rootFSRow:     rootRow,
		cpu:           cpuRow.value,
		memory:        memRow.value,
		rootFS:        rootRow.value,
		diskRead:      diskRead,
		diskWrite:     diskWrite,
		netRX:         netRX,
		netTX:         netTX,
		uptime:        uptime,
		cpuTrigger:    cpuTrigger,
		memoryTrigger: memTrigger,
		diskTrigger:   diskTrigger,
		netTrigger:    netTrigger,
		scroll:        scroll,
		content:       container.NewBorder(topBar, nil, nil, nil, scroll),
	}
	view.show(inventory.InstanceMonitorSnapshot{})
	return view
}

func (v *monitoringView) show(snap inventory.InstanceMonitorSnapshot) {
	v.toggle.setChecked(snap.Enabled)
	showStatus(v.status, snap.Status, monitoringStatusText(snap.Status, snap.LastUpdated))

	if snap.Status == inventory.MonitorDisabled {
		v.disabledNote.Show()
		v.grid.Hide()
		v.notice.Hide()
	} else {
		v.disabledNote.Hide()
		v.grid.Show()
		v.showNotice(snap)
	}

	v.cpuRow.show(formatGuestCPU(snap), formatGuestCPUDetail(snap),
		usageFraction(snap.CPUPercent.Value), snap.CPUPercent.Known, false)
	v.memoryRow.show(formatUsedOfTotal(snap.Memory.Used, snap.Memory.Total, snap.Memory.Known),
		formatAvailable(snap.Memory.Available, snap.Memory.Known),
		usageFraction(snap.Memory.Percent), snap.Memory.Known, false)
	v.rootFSRow.show(formatUsedOfTotal(snap.RootStorage.Used, snap.RootStorage.Total, snap.RootStorage.Known),
		formatAvailable(snap.RootStorage.Available, snap.RootStorage.Known),
		usageFraction(snap.RootStorage.Percent), snap.RootStorage.Known, false)

	read, write := formatStorageRates(snap.StorageIO)
	setText(v.diskRead, read)
	setText(v.diskWrite, write)
	rx, tx := formatNetworkRateParts(snap.NetworkIO)
	setText(v.netRX, rx)
	setText(v.netTX, tx)
	setText(v.uptime, formatOptionalUptime(snap.Uptime, snap.UptimeKnown))

	if v.instance != snap.InstanceName {
		v.instance = snap.InstanceName
		v.scroll.ScrollToTop()
	}
	v.grid.Refresh()
	v.content.Refresh()
}

func (v *monitoringView) showNotice(snap inventory.InstanceMonitorSnapshot) {
	var text string
	importance := widget.MediumImportance
	switch snap.Status {
	case inventory.MonitorNotRunning:
		text = instanceMonitoringNotRunning
	case inventory.MonitorStarting:
		text = instanceMonitoringStarting
	case inventory.MonitorUnsupportedOS:
		text = instanceMonitoringLinuxOnly
	case inventory.MonitorStale, inventory.MonitorFailed:
		importance = widget.WarningImportance
		if snap.Error != "" {
			text = snap.Error
		} else {
			text = "Could not collect guest metrics."
		}
	}
	if text == "" {
		v.notice.Hide()
		return
	}
	v.notice.Importance = importance
	setText(v.notice, text)
	v.notice.Show()
}

func monitoringStatusText(status inventory.CollectionStatus, updated time.Time) string {
	switch status {
	case inventory.MonitorDisabled:
		return monitoringDisabledLabel
	case inventory.MonitorNotRunning:
		return monitoringNotRunningLabel
	case inventory.MonitorStarting:
		return monitoringStartingLabel
	case inventory.MonitorUnsupportedOS:
		return monitoringUnsupportedOSLabel
	case inventory.MonitorCollecting:
		return monitoringCollectingLabel
	case inventory.MonitorCurrent:
		if updated.IsZero() {
			return "Current"
		}
		return "Updated " + updated.Local().Format(monitoringTimeFormat)
	case inventory.MonitorStale:
		if updated.IsZero() {
			return "Stale"
		}
		return "Stale (" + updated.Local().Format(monitoringTimeFormat) + ")"
	case inventory.MonitorFailed:
		return monitoringFailedLabel
	default:
		return notAvailable
	}
}

func formatGuestCPU(snap inventory.InstanceMonitorSnapshot) string {
	if !snap.CPUPercent.Known {
		return notAvailable
	}
	return FormatPercent(snap.CPUPercent.Value)
}

// formatGuestCPUDetail names the vCPUs of the guest, the line under the CPU bar.
func formatGuestCPUDetail(snap inventory.InstanceMonitorSnapshot) string {
	if snap.GuestVCPUsKnown && snap.GuestVCPUs > 0 {
		return fmt.Sprintf("%d vCPUs", snap.GuestVCPUs)
	}
	return ""
}

// formatUsedOfTotal is the value of a usage row, such as "6 GiB / 16 GiB".
func formatUsedOfTotal(used, total uint64, known bool) string {
	if !known {
		return notAvailable
	}
	return FormatIECBytes(used) + " / " + FormatIECBytes(total)
}

// formatAvailable is the line under a usage bar, such as "10 GiB available".
func formatAvailable(available uint64, known bool) string {
	if !known {
		return ""
	}
	return FormatIECBytes(available) + " available"
}

// formatStorageRates returns the read and write rates of the guest storage.
func formatStorageRates(activity inventory.StorageActivity) (string, string) {
	if !activity.Known {
		return notAvailable, notAvailable
	}
	return FormatByteRate(activity.ReadBytesPerSec), FormatByteRate(activity.WriteBytesPerSec)
}

// formatNetworkRateParts returns the receive and transmit rates of the guest network.
func formatNetworkRateParts(activity inventory.NetworkActivity) (string, string) {
	if !activity.RatesKnown {
		return notAvailable, notAvailable
	}
	return FormatBitRate(activity.RXBitsPerSec), FormatBitRate(activity.TXBitsPerSec)
}

func formatOptionalUptime(d time.Duration, known bool) string {
	if !known {
		return notAvailable
	}
	return FormatUptime(d)
}

func accuracySuffix(accuracy inventory.MeasurementAccuracy) string {
	switch accuracy {
	case inventory.AccuracyPartial:
		return " (partial)"
	case inventory.AccuracyEstimated:
		return " (estimated)"
	default:
		return ""
	}
}

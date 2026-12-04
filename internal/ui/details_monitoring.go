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

// syncedCheck is a checkbox whose programmatic updates do not trigger onToggle.
type syncedCheck struct {
	*widget.Check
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
	if c.Checked == checked {
		return
	}
	c.syncing = true
	c.SetChecked(checked)
	c.syncing = false
}

// monitoringView is the Monitoring tab of the instance details panel. It shows
// textual, compact metrics for the selected instance while keeping the fixed
// tab frame height.
type monitoringView struct {
	toggle       *syncedCheck
	status       *widget.Label
	notice       *widget.Label
	disabledNote *widget.Label
	grid         *fyne.Container

	cpu        *widget.Label
	load       *widget.Label
	memory     *widget.Label
	swap       *widget.Label
	rootFS     *widget.Label
	diskIO     *widget.Label
	netIO      *widget.Label
	netTotal   *widget.Label
	hostCPU    *widget.Label
	hostMemory *widget.Label
	hostDisk   *widget.Label
	kernel     *widget.Label
	uptime     *widget.Label
	updated    *widget.Label

	cpuTrigger        *metricTrigger
	memoryTrigger     *metricTrigger
	diskTrigger       *metricTrigger
	netTrigger        *metricTrigger
	hostCPUTrigger    *metricTrigger
	hostMemoryTrigger *metricTrigger

	content  *container.Scroll
	instance string
}

func newMonitoringView(onToggle func(bool), onOpenChart func(inventory.ChartMetric, fyne.Focusable)) *monitoringView {
	cell := func(title string) (fyne.CanvasObject, *widget.Label) {
		value := newMonitoringValueLabel()
		return tightBox(detailCaptionLabel(title), value), value
	}
	triggerCell := func(title string, metric inventory.ChartMetric) (fyne.CanvasObject, *metricTrigger, *widget.Label) {
		value := newMonitoringValueLabel()
		trigger := newMetricTrigger(title, func(opener fyne.Focusable) {
			if onOpenChart != nil {
				onOpenChart(metric, opener)
			}
		}, nil)
		return tightBox(trigger, value), trigger, value
	}
	cpuBox, cpuTrigger, cpu := triggerCell("Guest CPU", inventory.ChartGuestCPU)
	loadBox, load := cell("Load average")
	memBox, memTrigger, mem := triggerCell("Guest memory", inventory.ChartGuestMemory)
	swapBox, swap := cell("Swap")
	rootBox, rootFS := cell("Root filesystem")
	diskIOBox, diskTrigger, diskIO := triggerCell("Storage I/O", inventory.ChartGuestStorageIO)
	netIOBox, netTrigger, netIO := triggerCell("Network I/O", inventory.ChartGuestNetworkIO)
	netTotalBox, netTotal := cell("Network total")
	hostCPUBox, hostCPUTrigger, hostCPU := triggerCell("Host CPU", inventory.ChartInstanceHostCPU)
	hostMemBox, hostMemoryTrigger, hostMemory := triggerCell("Host memory", inventory.ChartInstanceHostMemory)
	hostDiskBox, hostDisk := cell("Host disk used")
	kernelBox, kernel := cell("Kernel")
	uptimeBox, uptime := cell("Uptime")
	updatedBox, updated := cell("Last updated")

	status := detailCaptionLabel(monitoringDisabledLabel)
	status.TextStyle = fyne.TextStyle{Bold: true}
	toggle := newSyncedCheck(enableInstanceMonitoringLabel, onToggle)

	notice := wrappedCaption("")
	notice.Hide()
	disabledNote := wrappedLabel(instanceMonitoringDisabledNote)
	grid := compactBox(
		container.NewGridWithColumns(3, cpuBox, loadBox, memBox),
		container.NewGridWithColumns(3, swapBox, rootBox, diskIOBox),
		container.NewGridWithColumns(3, netIOBox, netTotalBox, kernelBox),
		container.NewGridWithColumns(3, hostCPUBox, hostMemBox, hostDiskBox),
		container.NewGridWithColumns(3, uptimeBox, updatedBox, detailCaptionLabel("")),
	)

	rows := compactBox(
		container.NewBorder(nil, nil, toggle, container.NewCenter(status)),
		notice,
		disabledNote,
		grid,
	)
	view := &monitoringView{
		toggle:            toggle,
		status:            status,
		notice:            notice,
		disabledNote:      disabledNote,
		grid:              grid,
		cpu:               cpu,
		load:              load,
		memory:            mem,
		swap:              swap,
		rootFS:            rootFS,
		diskIO:            diskIO,
		netIO:             netIO,
		netTotal:          netTotal,
		hostCPU:           hostCPU,
		hostMemory:        hostMemory,
		hostDisk:          hostDisk,
		kernel:            kernel,
		uptime:            uptime,
		updated:           updated,
		cpuTrigger:        cpuTrigger,
		memoryTrigger:     memTrigger,
		diskTrigger:       diskTrigger,
		netTrigger:        netTrigger,
		hostCPUTrigger:    hostCPUTrigger,
		hostMemoryTrigger: hostMemoryTrigger,
		content:           container.NewVScroll(rows),
	}
	view.show(inventory.InstanceMonitorSnapshot{})
	return view
}

func newMonitoringValueLabel() *widget.Label {
	label := widget.NewLabel(notAvailable)
	label.Selectable = true
	label.SizeName = sizeDetailText
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Wrapping = fyne.TextWrapWord
	return label
}

func (v *monitoringView) show(snap inventory.InstanceMonitorSnapshot) {
	v.toggle.setChecked(snap.Enabled)
	setText(v.status, monitoringStatusText(snap.Status, snap.LastUpdated))

	if snap.Status == inventory.MonitorDisabled {
		v.disabledNote.Show()
		v.grid.Hide()
		v.notice.Hide()
	} else {
		v.disabledNote.Hide()
		v.grid.Show()
		v.showNotice(snap)
	}

	setText(v.cpu, formatGuestCPU(snap))
	setText(v.load, formatLoadAverage(snap.Load, snap.LoadKnown))
	setText(v.memory, formatMemoryUsage(snap.Memory))
	setText(v.swap, formatSwapUsage(snap.Swap))
	setText(v.rootFS, formatStorageUsage(snap.RootStorage))
	setText(v.diskIO, formatStorageActivity(snap.StorageIO))
	setText(v.netIO, formatNetworkRates(snap.NetworkIO))
	setText(v.netTotal, formatNetworkTotals(snap.NetworkIO))
	setText(v.hostCPU, formatInstanceHostCPU(snap.HostConsumption))
	setText(v.hostMemory, formatInstanceHostMemory(snap.HostConsumption))
	setText(v.hostDisk, formatHostDiskFootprint(snap.HostDiskBytes, snap.HostDiskKnown))
	setText(v.kernel, formatOptionalString(snap.Kernel, snap.KernelKnown))
	setText(v.uptime, formatOptionalUptime(snap.Uptime, snap.UptimeKnown))
	setText(v.updated, formatLastUpdated(snap.LastUpdated))

	if v.instance != snap.InstanceName {
		v.instance = snap.InstanceName
		v.content.ScrollToTop()
	}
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
		if snap.HostConsumption.Limitation != "" {
			text += " " + snap.HostConsumption.Limitation
		}
	case inventory.MonitorStale, inventory.MonitorFailed:
		importance = widget.WarningImportance
		if snap.Error != "" {
			text = snap.Error
		} else {
			text = "Could not collect guest metrics."
		}
	case inventory.MonitorCurrent:
		if snap.HostConsumption.Limitation != "" {
			text = snap.HostConsumption.Limitation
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
		if snap.GuestVCPUsKnown && snap.GuestVCPUs > 0 {
			return fmt.Sprintf("%s (%d vCPUs)", notAvailable, snap.GuestVCPUs)
		}
		return notAvailable
	}
	pct := FormatPercent(snap.CPUPercent.Value)
	if snap.GuestVCPUsKnown && snap.GuestVCPUs > 0 {
		return fmt.Sprintf("%s (%d vCPUs)", pct, snap.GuestVCPUs)
	}
	return pct
}

func formatLoadAverage(load inventory.LoadAverage, known bool) string {
	if !known {
		return notAvailable
	}
	return fmt.Sprintf("%.2f, %.2f, %.2f", load.One, load.Five, load.Fifteen)
}

func formatMemoryUsage(mem inventory.MemoryUsage) string {
	if !mem.Known {
		return notAvailable
	}
	return fmt.Sprintf("%s / %s (%s) · %s avail",
		FormatIECBytes(mem.Used),
		FormatIECBytes(mem.Total),
		FormatPercent(mem.Percent),
		FormatIECBytes(mem.Available),
	)
}

func formatSwapUsage(swap inventory.SwapUsage) string {
	if !swap.Known {
		return notAvailable
	}
	if swap.Total == 0 {
		return noneText
	}
	return fmt.Sprintf("%s / %s", FormatIECBytes(swap.Used), FormatIECBytes(swap.Total))
}

func formatStorageUsage(storage inventory.StorageUsage) string {
	if !storage.Known {
		return notAvailable
	}
	return fmt.Sprintf("%s / %s (%s) · %s avail",
		FormatIECBytes(storage.Used),
		FormatIECBytes(storage.Total),
		FormatPercent(storage.Percent),
		FormatIECBytes(storage.Available),
	)
}

func formatHostDiskFootprint(size uint64, known bool) string {
	if !known {
		return notAvailable
	}
	return FormatIECBytes(size) + " (excl. additional disks)"
}

func formatOptionalString(value string, known bool) string {
	if !known || value == "" {
		return notAvailable
	}
	return value
}

func formatOptionalUptime(d time.Duration, known bool) string {
	if !known {
		return notAvailable
	}
	return FormatUptime(d)
}

func formatLastUpdated(t time.Time) string {
	if t.IsZero() {
		return notAvailable
	}
	return t.Local().Format(monitoringTimeFormat)
}

func formatStorageActivity(activity inventory.StorageActivity) string {
	if !activity.Known {
		return notAvailable
	}
	return fmt.Sprintf("R: %s · W: %s",
		FormatByteRate(activity.ReadBytesPerSec),
		FormatByteRate(activity.WriteBytesPerSec),
	)
}

func formatNetworkRates(activity inventory.NetworkActivity) string {
	if !activity.RatesKnown {
		return notAvailable
	}
	return fmt.Sprintf("RX: %s · TX: %s",
		FormatBitRate(activity.RXBitsPerSec),
		FormatBitRate(activity.TXBitsPerSec),
	)
}

func formatNetworkTotals(activity inventory.NetworkActivity) string {
	if !activity.TotalsKnown {
		return notAvailable
	}
	return fmt.Sprintf("RX %s · TX %s (since boot)",
		FormatIECBytes(activity.TotalRXBytes),
		FormatIECBytes(activity.TotalTXBytes),
	)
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

func formatInstanceHostCPU(c inventory.InstanceHostConsumption) string {
	if !c.CPUPercent.Known {
		return notAvailable
	}
	text := FormatPercent(c.CPUPercent.Value) + " of host"
	if c.EquivalentCPUsKnown {
		text += fmt.Sprintf(" · %.1f CPUs", c.EquivalentCPUs)
	}
	if c.Accuracy == inventory.AccuracyPartial {
		text += " (partial)"
	}
	return text
}

func formatInstanceHostMemory(c inventory.InstanceHostConsumption) string {
	if !c.MemoryKnown {
		return notAvailable
	}
	return FormatIECBytes(c.MemoryBytes) + accuracySuffix(c.Accuracy)
}

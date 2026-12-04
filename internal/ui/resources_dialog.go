package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	resourcesDialogTitle       = "Resources"
	enableHostMonitoringLabel  = "Enable host monitoring"
	hostMonitoringDisabledNote = "Host monitoring is disabled. Enable it above or in Settings to inspect live host usage."
	allocationSummaryNote      = "Totals show resources allocated to running instances, not actual consumption."
)

type resourcesDialog struct {
	window *Window
	shown  *dialog.CustomDialog
	body   *container.Scroll

	toggle       *syncedCheck
	status       *widget.Label
	hostSubtitle *widget.Label
	hostError    *widget.Label
	disabledNote *widget.Label
	hostGrid     *fyne.Container

	cpuRow        *usageRow
	memoryRow     *usageRow
	storageRow    *usageRow
	hostCPU       *widget.Label
	cpuTrigger    *metricTrigger
	memoryTrigger *metricTrigger

	instancesUnavailable *widget.Label
	summaryGrid          *fyne.Container
	instancesCount       *widget.Label
	allocatedCPURow      *usageRow
	allocatedMemoryRow   *usageRow
	instancesHostCPU     *widget.Label
	instancesHostMemory  *widget.Label
	measuredInstances    *widget.Label
	summaryNote          *widget.Label
	consumptionNote      *widget.Label
}

// showResources opens the modal Resources dialog: an overview card of this
// computer (when host monitoring is enabled) and a card summarizing what the
// observed instances allocate and consume.
func (w *Window) showResources(opener fyne.Focusable) {
	if w.resourcing != nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	var area *dialog.CustomDialog
	closeDialog := func() { area.Hide() }
	open := func(metric inventory.ChartMetric) func(fyne.Focusable) {
		return func(opener fyne.Focusable) { w.showChart("Host", metric, opener) }
	}

	cpuTrigger := newRowTrigger("CPU", open(inventory.ChartHostCPU), closeDialog)
	memTrigger := newRowTrigger("Memory", open(inventory.ChartHostMemory), closeDialog)
	cpuRow := newUsageRow(cpuTrigger)
	memRow := newUsageRow(memTrigger)
	storageRow := newUsageRow(newRowTitle("Storage"))

	status := newStatusLabel()
	hostSubtitle := newCardSubtitle(hostPlatformName())
	toggle := newSyncedCheck(enableHostMonitoringLabel, w.setHostMonitoring)

	hostError := wrappedCaption("")
	hostError.Importance = widget.WarningImportance
	hostError.Hide()
	disabledNote := wrappedLabel(hostMonitoringDisabledNote)
	hostGrid := container.NewVBox(
		widget.NewSeparator(),
		cpuRow.content,
		memRow.content,
		storageRow.content,
	)
	hostCard := newFrame(container.NewVBox(
		cardHeader(theme.ComputerIcon(), newCardTitle("Host overview"), hostSubtitle, status),
		hostError,
		disabledNote,
		hostGrid,
	))

	allocCPURow := newUsageRow(newRowTitle("Allocated vCPUs"))
	allocMemRow := newUsageRow(newRowTitle("Allocated memory"))
	effCPUTile, instancesHostCPU := metricTile(detailCaptionLabel("Instances host CPU"))
	effMemTile, instancesHostMemory := metricTile(detailCaptionLabel("Instances host memory"))
	measuredRow, measuredInstances := keyValueRow("Measured instances")
	instancesCount := newCardSubtitle("")
	instancesUnavailable := wrappedLabel(notAvailable)
	summaryGrid := container.NewVBox(
		widget.NewSeparator(),
		allocCPURow.content,
		allocMemRow.content,
		widget.NewSeparator(),
		container.NewGridWithColumns(2, effCPUTile, effMemTile),
		measuredRow,
	)
	summaryNote := wrappedCaption(allocationSummaryNote)
	consumptionNote := wrappedCaption("")
	consumptionNote.Hide()
	instancesCard := newFrame(container.NewVBox(
		cardHeader(theme.StorageIcon(), newCardTitle("Instances summary"), instancesCount, widget.NewLabel("")),
		instancesUnavailable,
		summaryGrid,
		summaryNote,
		consumptionNote,
	))

	body := container.NewVScroll(container.NewVBox(toggle.Check, hostCard, instancesCard))

	d := &resourcesDialog{
		window:               w,
		body:                 body,
		toggle:               toggle,
		status:               status,
		hostSubtitle:         hostSubtitle,
		hostError:            hostError,
		disabledNote:         disabledNote,
		hostGrid:             hostGrid,
		cpuRow:               cpuRow,
		memoryRow:            memRow,
		storageRow:           storageRow,
		hostCPU:              cpuRow.value,
		cpuTrigger:           cpuTrigger,
		memoryTrigger:        memTrigger,
		instancesUnavailable: instancesUnavailable,
		summaryGrid:          summaryGrid,
		instancesCount:       instancesCount,
		allocatedCPURow:      allocCPURow,
		allocatedMemoryRow:   allocMemRow,
		instancesHostCPU:     instancesHostCPU,
		instancesHostMemory:  instancesHostMemory,
		measuredInstances:    measuredInstances,
		summaryNote:          summaryNote,
		consumptionNote:      consumptionNote,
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
	hostSnap := d.window.monitor.HostSnapshot()
	d.updateHost(hostSnap)
	d.updateSummary(d.window.allocationSummary(hostSnap), hostSnap.Enabled)
	d.hostGrid.Refresh()
	d.summaryGrid.Refresh()
	d.body.Refresh()
}

func (d *resourcesDialog) updateHost(snap inventory.HostSnapshot) {
	d.toggle.setChecked(snap.Enabled)
	showStatus(d.status, snap.Status, monitoringStatusText(snap.Status, snap.LastUpdated))

	logical := ""
	if snap.LogicalCPUsKnown && snap.LogicalCPUs > 0 {
		logical = fmt.Sprintf("%d logical CPUs", snap.LogicalCPUs)
	}
	subtitle := hostPlatformName()
	if logical != "" {
		subtitle += " · " + logical
	}
	setText(d.hostSubtitle, subtitle)

	if snap.Status == inventory.MonitorDisabled {
		d.disabledNote.Show()
		d.hostGrid.Hide()
		d.hostError.Hide()
		return
	}
	d.disabledNote.Hide()
	d.hostGrid.Show()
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
	d.cpuRow.show(cpu, logical, usageFraction(snap.CPUPercent.Value), snap.CPUPercent.Known, false)
	d.memoryRow.show(formatUsedOfTotal(snap.Memory.Used, snap.Memory.Total, snap.Memory.Known),
		formatAvailable(snap.Memory.Available, snap.Memory.Known),
		usageFraction(snap.Memory.Percent), snap.Memory.Known, false)
	d.storageRow.show(formatUsedOfTotal(snap.Storage.Used, snap.Storage.Total, snap.Storage.Known),
		formatAvailable(snap.Storage.Available, snap.Storage.Known),
		usageFraction(snap.Storage.Percent), snap.Storage.Known, false)
}

func (d *resourcesDialog) updateSummary(summary inventory.AllocationSummary, hostEnabled bool) {
	if !summary.InstancesKnown {
		d.instancesUnavailable.Show()
		d.summaryGrid.Hide()
		d.summaryNote.Hide()
		d.consumptionNote.Hide()
		return
	}
	d.instancesUnavailable.Hide()
	d.summaryGrid.Show()
	d.summaryNote.Show()

	setText(d.instancesCount, fmt.Sprintf("%d total · %d running · %d stopped",
		summary.TotalInstances, summary.RunningInstances, summary.StoppedInstances))
	cpuFraction, memFraction := 0.0, 0.0
	if summary.HostCPUs > 0 {
		cpuFraction = float64(summary.RunningCPUs) / float64(summary.HostCPUs)
	}
	if summary.HostMemory > 0 {
		memFraction = float64(summary.RunningMemory) / float64(summary.HostMemory)
	}
	d.allocatedCPURow.show(formatAllocatedCPUsSummary(summary), "Running instances",
		cpuFraction, summary.HostCPUsKnown, summary.CPUsOvercommitted)
	d.allocatedMemoryRow.show(formatAllocatedMemorySummary(summary), "Running instances",
		memFraction, summary.HostMemoryKnown, summary.MemoryOvercommitted)
	setText(d.instancesHostCPU, formatAggregatedHostCPU(summary.EffectiveConsumption, hostEnabled))
	setText(d.instancesHostMemory, formatAggregatedHostMemory(summary.EffectiveConsumption, hostEnabled))
	setText(d.measuredInstances, formatMeasuredInstancesCount(summary.EffectiveConsumption, summary.RunningInstances, hostEnabled))
	if hostEnabled && summary.EffectiveConsumption.Limitation != "" && summary.RunningInstances > 0 {
		setText(d.consumptionNote, summary.EffectiveConsumption.Limitation)
		d.consumptionNote.Show()
	} else {
		d.consumptionNote.Hide()
	}
}

func formatAggregatedHostCPU(c inventory.AggregatedInstanceConsumption, hostEnabled bool) string {
	if !hostEnabled {
		return monitoringDisabledLabel
	}
	if c.RunningCount == 0 {
		return "0.0% of host · 0.0 CPUs"
	}
	if !c.CPUPercent.Known {
		return notAvailable
	}
	text := FormatPercent(c.CPUPercent.Value) + " of host"
	if c.EquivalentCPUsKnown {
		text += fmt.Sprintf(" · %.1f CPUs", c.EquivalentCPUs)
	}
	return text + accuracySuffix(c.Accuracy)
}

func formatAggregatedHostMemory(c inventory.AggregatedInstanceConsumption, hostEnabled bool) string {
	if !hostEnabled {
		return monitoringDisabledLabel
	}
	if c.RunningCount == 0 {
		return "0 B"
	}
	if !c.MemoryKnown {
		return notAvailable
	}
	return FormatIECBytes(c.MemoryBytes) + accuracySuffix(c.Accuracy)
}

func formatMeasuredInstancesCount(c inventory.AggregatedInstanceConsumption, running int, hostEnabled bool) string {
	if !hostEnabled {
		return monitoringDisabledLabel
	}
	if running == 0 {
		return "0 running"
	}
	return fmt.Sprintf("%d / %d running", c.MeasuredCount, running)
}

func formatAllocatedCPUsSummary(summary inventory.AllocationSummary) string {
	var parts []string
	if summary.HostCPUsKnown {
		parts = append(parts, fmt.Sprintf("%d / %d host CPUs", summary.RunningCPUs, summary.HostCPUs))
	} else {
		parts = append(parts, strconv.Itoa(summary.RunningCPUs))
	}
	if summary.CPUsOvercommitted {
		parts = append(parts, "exceeds host")
	}
	if summary.RunningCPUsPartial {
		parts = append(parts, "partial")
	}
	return strings.Join(parts, " · ")
}

func formatAllocatedMemorySummary(summary inventory.AllocationSummary) string {
	var parts []string
	if summary.HostMemoryKnown {
		parts = append(parts, fmt.Sprintf("%s / %s host",
			FormatIECBytes(summary.RunningMemory), FormatIECBytes(summary.HostMemory)))
	} else {
		parts = append(parts, FormatIECBytes(summary.RunningMemory))
	}
	if summary.MemoryOvercommitted {
		parts = append(parts, "exceeds host")
	}
	if summary.RunningMemoryPartial {
		parts = append(parts, "partial")
	}
	return strings.Join(parts, " · ")
}

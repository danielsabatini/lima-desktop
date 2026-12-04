package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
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

	toggle       *syncedCheck
	status       *widget.Label
	hostError    *widget.Label
	disabledNote *widget.Label
	hostGrid     *fyne.Container

	logicalCPUs   *widget.Label
	hostCPU       *widget.Label
	hostMemory    *widget.Label
	limaStorage   *widget.Label
	lastUpdated   *widget.Label
	cpuTrigger    *metricTrigger
	memoryTrigger *metricTrigger

	instancesUnavailable *widget.Label
	summaryGrid          *fyne.Container
	instancesCount       *widget.Label
	allocatedCPUs        *widget.Label
	allocatedMemory      *widget.Label
	summaryNote          *widget.Label
}

// showResources opens the modal Resources dialog showing host utilization (when
// enabled) and the consolidated allocation summary across observed instances.
func (w *Window) showResources(opener fyne.Focusable) {
	if w.resourcing != nil || w.window.Canvas().Overlays().Top() != nil {
		return
	}
	var area *dialog.CustomDialog
	closeDialog := func() { area.Hide() }

	cell := func(title string) (fyne.CanvasObject, *widget.Label) {
		value := newMonitoringValueLabel()
		return tightBox(detailCaptionLabel(title), value), value
	}
	triggerCell := func(title string, metric inventory.ChartMetric) (fyne.CanvasObject, *metricTrigger, *widget.Label) {
		value := newMonitoringValueLabel()
		trigger := newMetricTrigger(title, func(opener fyne.Focusable) {
			w.showChart("Host", metric, opener)
		}, closeDialog)
		return tightBox(trigger, value), trigger, value
	}

	logicalBox, logicalCPUs := cell("Logical CPUs")
	cpuBox, cpuTrigger, hostCPU := triggerCell("Host CPU", inventory.ChartHostCPU)
	memBox, memTrigger, hostMemory := triggerCell("Host memory", inventory.ChartHostMemory)
	storageBox, limaStorage := cell("Lima storage")
	updatedBox, lastUpdated := cell("Last updated")

	countBox, instancesCount := cell("Instances")
	allocCPUBox, allocatedCPUs := cell("Allocated vCPUs (running)")
	allocMemBox, allocatedMemory := cell("Allocated memory (running)")

	status := detailCaptionLabel(monitoringDisabledLabel)
	status.TextStyle = fyne.TextStyle{Bold: true}
	toggle := newSyncedCheck(enableHostMonitoringLabel, w.setHostMonitoring)

	hostError := wrappedCaption("")
	hostError.Importance = widget.WarningImportance
	hostError.Hide()
	disabledNote := wrappedLabel(hostMonitoringDisabledNote)
	hostGrid := compactBox(
		container.NewGridWithColumns(3, logicalBox, cpuBox, memBox),
		container.NewGridWithColumns(3, storageBox, updatedBox, layout.NewSpacer()),
	)

	instancesUnavailable := wrappedLabel(notAvailable)
	summaryGrid := container.NewGridWithColumns(3, countBox, allocCPUBox, allocMemBox)
	summaryNote := wrappedCaption(allocationSummaryNote)

	body := container.NewVScroll(compactBox(
		container.NewBorder(nil, nil, toggle, container.NewCenter(status)),
		sectionTitle("Host resources"),
		hostError,
		disabledNote,
		hostGrid,
		widget.NewSeparator(),
		sectionTitle("Instances summary"),
		instancesUnavailable,
		summaryGrid,
		summaryNote,
	))

	d := &resourcesDialog{
		window:               w,
		toggle:               toggle,
		status:               status,
		hostError:            hostError,
		disabledNote:         disabledNote,
		hostGrid:             hostGrid,
		logicalCPUs:          logicalCPUs,
		hostCPU:              hostCPU,
		hostMemory:           hostMemory,
		limaStorage:          limaStorage,
		lastUpdated:          lastUpdated,
		cpuTrigger:           cpuTrigger,
		memoryTrigger:        memTrigger,
		instancesUnavailable: instancesUnavailable,
		summaryGrid:          summaryGrid,
		instancesCount:       instancesCount,
		allocatedCPUs:        allocatedCPUs,
		allocatedMemory:      allocatedMemory,
		summaryNote:          summaryNote,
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
	d.updateSummary(d.window.allocationSummary(hostSnap))
}

func (d *resourcesDialog) updateHost(snap inventory.HostSnapshot) {
	d.toggle.setChecked(snap.Enabled)
	setText(d.status, monitoringStatusText(snap.Status, snap.LastUpdated))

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

	if snap.LogicalCPUsKnown && snap.LogicalCPUs > 0 {
		setText(d.logicalCPUs, strconv.Itoa(snap.LogicalCPUs))
	} else {
		setText(d.logicalCPUs, notAvailable)
	}
	if snap.CPUPercent.Known {
		setText(d.hostCPU, FormatPercent(snap.CPUPercent.Value))
	} else {
		setText(d.hostCPU, notAvailable)
	}
	setText(d.hostMemory, formatMemoryUsage(snap.Memory))
	setText(d.limaStorage, formatStorageUsage(snap.Storage))
	setText(d.lastUpdated, formatLastUpdated(snap.LastUpdated))
}

func (d *resourcesDialog) updateSummary(summary inventory.AllocationSummary) {
	if !summary.InstancesKnown {
		d.instancesUnavailable.Show()
		d.summaryGrid.Hide()
		d.summaryNote.Hide()
		return
	}
	d.instancesUnavailable.Hide()
	d.summaryGrid.Show()
	d.summaryNote.Show()

	setText(d.instancesCount, fmt.Sprintf("%d total · %d running · %d stopped",
		summary.TotalInstances, summary.RunningInstances, summary.StoppedInstances))
	setText(d.allocatedCPUs, formatAllocatedCPUsSummary(summary))
	setText(d.allocatedMemory, formatAllocatedMemorySummary(summary))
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

package ui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const chartDialogWidth = 640

type chartMeta struct {
	label          string
	dual           bool
	primaryLabel   string
	secondaryLabel string
	legend         string
	unitKind       chartUnitKind
}

func describeChartMetric(metric inventory.ChartMetric) chartMeta {
	switch metric {
	case inventory.ChartHostCPU:
		return chartMeta{label: "Host CPU", legend: "Solid line: CPU %", unitKind: chartUnitPercent}
	case inventory.ChartHostMemory:
		return chartMeta{label: "Host memory", legend: "Solid line: Memory %", unitKind: chartUnitPercent}
	case inventory.ChartGuestCPU:
		return chartMeta{label: "Guest CPU", legend: "Solid line: CPU %", unitKind: chartUnitPercent}
	case inventory.ChartGuestMemory:
		return chartMeta{label: "Guest memory", legend: "Solid line: Memory %", unitKind: chartUnitPercent}
	case inventory.ChartGuestStorageIO:
		return chartMeta{
			label: "Storage I/O", dual: true,
			primaryLabel: "Read", secondaryLabel: "Write",
			legend:   "Solid line: Read   |   Dashed line: Write",
			unitKind: chartUnitByteRate,
		}
	case inventory.ChartGuestNetworkIO:
		return chartMeta{
			label: "Network I/O", dual: true,
			primaryLabel: "RX", secondaryLabel: "TX",
			legend:   "Solid line: RX   |   Dashed line: TX",
			unitKind: chartUnitBitRate,
		}
	case inventory.ChartInstanceHostCPU:
		return chartMeta{label: "Host CPU", legend: "Solid line: CPU % of host", unitKind: chartUnitPercent}
	case inventory.ChartInstanceHostMemory:
		return chartMeta{label: "Host memory", legend: "Solid line: Host memory (IEC)", unitKind: chartUnitBytes}
	default:
		return chartMeta{label: "Monitoring", unitKind: chartUnitPercent}
	}
}

type chartDialog struct {
	window     *Window
	targetName string
	metric     inventory.ChartMetric
	meta       chartMeta
	shown      *dialog.CustomDialog

	subtitle    *widget.Label
	notice      *widget.Label
	chart       *timeSeriesChart
	summary     *widget.Label
	perCPUTitle *widget.Label
	perCPUValue *widget.Label
}

func (w *Window) showChart(targetName string, metric inventory.ChartMetric, opener fyne.Focusable) {
	if w.charting != nil {
		return
	}
	meta := describeChartMetric(metric)
	title := targetName + " — " + meta.label

	subtitle := wrappedCaption("")
	notice := wrappedCaption("")
	notice.Importance = widget.WarningImportance
	notice.Hide()

	chart := newTimeSeriesChart()
	summary := wrappedLabel(notAvailable)
	summary.SizeName = sizeDetailText
	summary.TextStyle = fyne.TextStyle{Bold: true}
	summary.Selectable = true

	perCPUTitle := sectionTitle("Per-vCPU utilization")
	perCPUValue := wrappedLabel(notAvailable)
	perCPUValue.SizeName = sizeDetailText
	perCPUValue.TextStyle = fyne.TextStyle{Bold: true}
	perCPUValue.Selectable = true
	if metric != inventory.ChartGuestCPU {
		perCPUTitle.Hide()
		perCPUValue.Hide()
	}

	body := container.NewVScroll(container.NewVBox(
		subtitle,
		notice,
		chart,
		summary,
		perCPUTitle,
		perCPUValue,
	))

	d := &chartDialog{
		window:      w,
		targetName:  targetName,
		metric:      metric,
		meta:        meta,
		subtitle:    subtitle,
		notice:      notice,
		chart:       chart,
		summary:     summary,
		perCPUTitle: perCPUTitle,
		perCPUValue: perCPUValue,
	}
	w.charting = d
	d.refresh()

	var area *dialog.CustomDialog
	closeDialog := func() { area.Hide() }
	closer := newKeyButton("Close", nil, closeDialog, closeDialog)
	area = dialog.NewCustomWithoutButtons(title, body, w.window)
	area.SetButtons([]fyne.CanvasObject{closer})
	d.shown = area
	showSizedDialog(w.window, area, fyne.NewSize(chartDialogWidth, troubleshootHeight), opener, nil, func() {
		if w.charting == d {
			w.charting = nil
		}
	})
}

func (d *chartDialog) close() {
	if d.shown != nil {
		d.shown.Hide()
	}
}

func (d *chartDialog) refresh() {
	now := d.window.dispatch.now()
	if now.IsZero() {
		now = time.Now()
	}
	view := d.window.monitor.HistorySnapshot(d.targetName, d.metric, now)

	retentionMins := max(1, int(view.Retention/time.Minute))
	intervalSecs := max(1, int(view.Interval/time.Second))
	sub := fmt.Sprintf("Last %d min · every %d s   |   %s", retentionMins, intervalSecs, d.meta.legend)
	setText(d.subtitle, sub)

	switch {
	case view.HistoricalOnly:
		setText(d.notice, "Instance is not running — showing retained history before stop.")
		d.notice.Show()
	case view.Status == inventory.MonitorDisabled:
		setText(d.notice, "Monitoring is disabled.")
		d.notice.Show()
	case view.Limitation != "" && (d.metric == inventory.ChartInstanceHostCPU || d.metric == inventory.ChartInstanceHostMemory):
		setText(d.notice, view.Limitation)
		d.notice.Show()
	default:
		d.notice.Hide()
	}

	d.chart.SetData(view, d.meta.dual, d.meta.unitKind, now)
	setText(d.summary, formatChartSummary(view, d.meta))

	if d.metric == inventory.ChartGuestCPU {
		setText(d.perCPUValue, formatPerVCPUBreakdown(view.PerCPU))
	}
}

func formatChartSummary(view inventory.HistoryView, meta chartMeta) string {
	series := inventory.HistorySeries{Points: view.Points}
	sum := series.Summary()
	if sum.ValidCount == 0 {
		return "Current: " + notAvailable
	}
	fmtVal := func(v float64) string {
		switch meta.unitKind {
		case chartUnitByteRate:
			return FormatByteRate(v)
		case chartUnitBitRate:
			return FormatBitRate(v)
		case chartUnitBytes:
			return FormatIECBytes(uint64(max(0, v)))
		default:
			return FormatPercent(v)
		}
	}
	currentOrStopped := func(v float64) string {
		if view.HistoricalOnly {
			return monitoringNotRunningLabel
		}
		return fmtVal(v)
	}
	if !meta.dual {
		return fmt.Sprintf("Current: %s   |   Min: %s   |   Max: %s",
			currentOrStopped(sum.Current), fmtVal(sum.Min), fmtVal(sum.Max))
	}
	return fmt.Sprintf("%s — Current: %s · Min: %s · Max: %s\n%s — Current: %s · Min: %s · Max: %s",
		meta.primaryLabel, currentOrStopped(sum.Current), fmtVal(sum.Min), fmtVal(sum.Max),
		meta.secondaryLabel, currentOrStopped(sum.CurrentSecondary), fmtVal(sum.MinSecondary), fmtVal(sum.MaxSecondary),
	)
}

func formatPerVCPUBreakdown(cores []inventory.PerVCPUUsage) string {
	if len(cores) == 0 {
		return notAvailable
	}
	parts := make([]string, 0, len(cores))
	for _, core := range cores {
		val := notAvailable
		if core.Percent.Known {
			val = FormatPercent(core.Percent.Value)
		}
		parts = append(parts, fmt.Sprintf("vCPU %d: %s", core.Index, val))
	}
	return strings.Join(parts, "   ")
}

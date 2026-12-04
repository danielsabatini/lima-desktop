package ui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	enableInstanceMonitoringLabel  = "Enable instance monitoring"
	instanceMonitoringDisabledNote = "Instance monitoring is disabled. Enable it above or in Settings to collect live usage of this instance."
	instanceMonitoringNotRunning   = "Guest metrics are unavailable while the instance is not running."
	instanceMonitoringStarting     = "Waiting for the instance to finish starting before collecting guest metrics."
	instanceMonitoringLinuxOnly    = "Guest metrics are supported on Linux instances only."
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

// monitoringView is the content of the Instance monitoring dialog: the toggle
// and a card with the instance name, its system, driver and vCPUs, its state,
// usage bars for CPU, memory and the root filesystem, the disk and network
// rates and the uptime.
type monitoringView struct {
	toggle       *syncedCheck
	title        *widget.Label
	subtitle     *widget.Label
	state        *widget.Label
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

	scroll   *container.Scroll
	content  fyne.CanvasObject
	instance string
}

func newMonitoringView(onToggle func(bool)) *monitoringView {
	cpuRow := newUsageRow(newRowTitle("CPU"))
	memRow := newUsageRow(newRowTitle("Memory"))
	rootRow := newUsageRow(newRowTitle("Storage"))
	rates := container.NewVBox()
	diskRead, diskWrite, netRX, netTX := addRateGrid(rates)
	uptimeRow, uptime := keyValueRow("Uptime")

	title := newCardTitle("")
	subtitle := newCardSubtitle("")
	state := newStatusLabel()
	toggle := newSyncedCheck(enableInstanceMonitoringLabel, onToggle)

	notice := wrappedCaption("")
	notice.Hide()
	disabledNote := wrappedLabel(instanceMonitoringDisabledNote)
	grid := container.NewVBox(
		cpuRow.content,
		memRow.content,
		rootRow.content,
		widget.NewSeparator(),
		rates,
		widget.NewSeparator(),
		uptimeRow,
	)
	card := newFrame(container.NewVBox(
		cardHeader(theme.StorageIcon(), title, subtitle, state),
		widget.NewSeparator(),
		notice,
		disabledNote,
		grid,
	))
	scroll := container.NewVScroll(container.NewVBox(toggle.Check, card))
	view := &monitoringView{
		toggle:       toggle,
		title:        title,
		subtitle:     subtitle,
		state:        state,
		notice:       notice,
		disabledNote: disabledNote,
		grid:         grid,
		cpuRow:       cpuRow,
		memoryRow:    memRow,
		rootFSRow:    rootRow,
		cpu:          cpuRow.value,
		memory:       memRow.value,
		rootFS:       rootRow.value,
		diskRead:     diskRead,
		diskWrite:    diskWrite,
		netRX:        netRX,
		netTX:        netTX,
		uptime:       uptime,
		scroll:       scroll,
		content:      scroll,
	}
	view.show(inventory.InstanceMonitorSnapshot{})
	return view
}

// showInstance writes the card header: the name, the system, the driver and
// the vCPUs, and the state of the instance.
func (v *monitoringView) showInstance(instance lima.Instance) {
	setText(v.title, instance.Name)
	setText(v.subtitle, formatInstanceOverview(instance))
	importance := widget.MediumImportance
	if instance.State == lima.StateRunning {
		importance = widget.SuccessImportance
	}
	if v.state.Importance != importance {
		v.state.Importance = importance
		v.state.Refresh()
	}
	setText(v.state, string(instance.State))
}

// formatInstanceOverview is the subtitle of the card, such as
// "Linux · QEMU · 4 vCPUs".
func formatInstanceOverview(instance lima.Instance) string {
	var parts []string
	if instance.OS != "" {
		parts = append(parts, instance.OS)
	}
	if instance.VMType != "" {
		parts = append(parts, strings.ToUpper(instance.VMType))
	}
	if cpus := instance.Resources.CPUs; cpus != nil && *cpus > 0 {
		parts = append(parts, fmt.Sprintf("%d vCPUs", *cpus))
	}
	return strings.Join(parts, " · ")
}

func (v *monitoringView) show(snap inventory.InstanceMonitorSnapshot) {
	v.toggle.setChecked(snap.Enabled)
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
	v.scroll.Refresh()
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
